//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98"
	"unsafe"
)

func Fn93(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, aO, c, aP, L, aQ, N, aR, aS, O, aT, aU, P, aV, Q, aW int32
	var aX, d, R, S, aY, j, aZ, a0, T, v, a1, U, a2, a3, e, V int32
	var w, x, W, a4, k, a5, a6, a7, X, Y, a8, y, l, a9, Z, aa int32
	var ab, ac, ad, ba, bb, bc, z, ae, af, bd, f, ag, ah, be, n, bf int32
	var bg, ai, A, bh, aj, bi, bj, g, ak, B, C, al, bk, o, bl, bm int32
	var bn, am, an, bo, ao, D, h, bp, p, bq, br, ap, E, bs, aq, bt int32
	var bu, i, ar, F, G, as, bv, q, bw, bx, by, at, au, bz, av, bA int32
	var bB, aw, ax, bC, ay, bD, H, az, aA, aB, aC, bE, bF, b, bG, bH int32
	var aD, bI, bJ, bK, aE, bL, bM, aF, bN, r, I, J, aG, aH, bO, bP int32
	var bQ, bR, bS, bT, s, aI, aJ, t, aK, aL, u, aM, aN, bU, bV, bW int32
	_, _, _, _, _, _, _, _ = a1, a8, bd, bh, bo, bs, bz, bE
	K = 0
	aO = m.G0
	c = aO - 16
	m.G0 = c
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if L == K {
		N = K
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = aQ
o:
	if N == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+32)))
	switch aS + -10 {
	case 0, 6:
		goto q
	default:
	}
a:
	m.G0 = c + 16
	return
i:
	bF = m.G0
	b = bF - 48
	m.G0 = b
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+456)))
	if bH != 0 {
		goto b
	}
	Fn4126(m, b+44, b+40, b+36)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if aD != 0 {
		aE = aD
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bK = *(*int32)(unsafe.Add(a, uint32(bI+bJ<<2+-4)))
	aE = bK
r:
	bL = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	Fn463(m, b+4)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = Fn451(m, bM, b+4)
	a = m.M
	if aF == 0 {
		goto c
	}
	if aF != 67 {
		goto s
	}
	bN = Fn4117(m)
	a = m.M
	if bN != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(r+480)))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r+I<<2+680)))
	if bL <= J {
		goto c
	}
	aG = -1
	aH = I + aG
	bO = *(*int32)(unsafe.Add(a, uint32(r+aH<<2+1484)))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(r+aH+484))))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn87(m, l0, bQ, J, bO, J, aG, 16950761, b)
	a = m.M
c:
	Fn462(m, b+4)
	a = m.M
	bR = Fn4117(m)
	a = m.M
	if bR == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[2])))
	if 0 < bT {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto b
	}
	Fn2144(m, u)
	a = m.M
b:
	m.G0 = b + 48
	goto a
p:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aX != 0 {
		goto t
	}
	d = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = 16787602
	aY = m.G0
	j = aY - 16
	m.G0 = j
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ == d {
		goto u
	}
	a0 = Fn4117(m)
	a = m.M
	if a0 != 0 {
		goto k
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if T != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	v = 0
	a1 = Fn89(m, l0, R, v, v, v, -1, S, d)
	a = m.M
k:
	m.G0 = j + 16
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != 67 {
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if a9 != 11 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+480)))
	if Z == 0 {
		goto x
	}
	aa = Z + -1
	ab = l + aa<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab+1484)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+684)))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(l+aa+484))))
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = m.G0
	z = bc - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	ae = -5
	if ac == ae {
		goto y
	}
	af = ac + 1
z:
	bd = Fn89(m, l0, bb, ad, af, ad, 0, 16950761, c)
	a = m.M
	m.G0 = z + 16
	goto a
q:
	O = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if P == O {
		Q = O
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aV
A:
	aW = Fn4118(m, Q, aT)
	a = m.M
	if aW != 0 {
		goto i
	}
	goto a
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if U != 0 {
		e = U
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+(T+-1)<<2)))
	e = a3
B:
	V = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if V != -1 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != W {
		goto D
	}
	k = 0
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	X = a5 + 1
	if X != 0 {
		goto E
	}
	Y = -1
F:
	a8 = Fn89(m, l0, R, a6, k, a7, Y, S, d)
	a = m.M
	goto k
C:
	k = V + 1
	goto f
D:
	if W == 0 {
		k = x - 0
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w+2708)))
	k = x - a4
	goto f
E:
	Y = X
	goto F
l:
	av = 0
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aw = 16
	ax = *(*int32)(unsafe.Add(a, uint32(l1+aw)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bD = m.G0
	H = bD - aw
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = av
	az = -5
	if ax == az {
		goto G
	}
	aA = ax + 1
H:
	aB = -5
	if ay == aB {
		goto I
	}
	aC = ay + 1
J:
	bE = Fn89(m, l0, bA, bB, aA, bC, aC, 16785380, av)
	a = m.M
	m.G0 = H + 16
	goto i
w:
	if 1 < uint32(y+-5) {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if y == 5 {
		goto K
	}
	D = 16794458
L:
	h = 0
	bp = m.G0
	p = bp - 16
	m.G0 = p
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq == h {
		goto M
	}
	br = Fn4117(m)
	a = m.M
	if br != 0 {
		goto m
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ap != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	E = 0
	bs = Fn89(m, l0, ao, E, E, E, -1, D, h)
	a = m.M
m:
	m.G0 = p + 16
	goto a
x:
	f = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = 16901317
	be = m.G0
	n = be - 16
	m.G0 = n
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == f {
		goto O
	}
	bg = Fn4117(m)
	a = m.M
	if bg != 0 {
		goto n
	}
O:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ai != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	A = 0
	bh = Fn89(m, l0, ag, A, A, A, -1, ah, f)
	a = m.M
n:
	m.G0 = n + 16
	goto a
y:
	af = ae
	goto z
P:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if aj != 0 {
		g = aj
		goto Q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+(ai+-1)<<2)))
	g = bj
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ak != -1 {
		goto R
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != al {
		goto S
	}
	o = 0
g:
	bl = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	bm = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bn = *(*int32)(unsafe.Add(a, uint32(g+20)))
	am = bl + 1
	if am != 0 {
		goto T
	}
	an = -1
U:
	bo = Fn89(m, l0, ag, bm, o, bn, an, ah, f)
	a = m.M
	goto n
R:
	o = ak + 1
	goto g
S:
	if al == 0 {
		o = C - 0
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B+2708)))
	o = C - bk
	goto g
T:
	an = am
	goto U
K:
	D = 16794478
	goto L
N:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if aq != 0 {
		i = aq
		goto V
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+(ap+-1)<<2)))
	i = bu
V:
	ar = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ar != -1 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != as {
		goto X
	}
	q = 0
h:
	bw = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	bx = *(*int32)(unsafe.Add(a, uint32(i+12)))
	by = *(*int32)(unsafe.Add(a, uint32(i+20)))
	at = bw + 1
	if at != 0 {
		goto Y
	}
	au = -1
Z:
	bz = Fn89(m, l0, ao, bx, q, by, au, D, h)
	a = m.M
	goto m
W:
	q = ar + 1
	goto h
X:
	if as == 0 {
		q = G - 0
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F+2708)))
	q = G - bv
	goto h
Y:
	au = at
	goto Z
G:
	aA = az
	goto H
I:
	aC = aB
	goto J
j:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4104(m, bU, bV, bW)
	a = m.M
	goto b
}
func Fn364(m *base.Module, l0 int32) int32 {
	a := m.M
	var ak, g, w, x, c, h, y, z, al, A, B, C, D, am, E, an int32
	var F, k, ao, ap, aq, l, ar, b, as, at, G, H, au, av, I, aw int32
	var ax, ay, az, J, d, K, L, e, i, N, O, aA, P, Q, R, S int32
	var aB, aC, T, f, U, aD, aE, aF, n, aG, V, aH, W, o, aI, X int32
	var Y, aJ, aK, aL, p, aM, Z, aN, aa, q, aO, ab, aP, aQ, aR, r int32
	var aS, ac, aT, ad, s, aU, ae, aV, aW, aX, t, aY, af, aZ, ag, u int32
	var ah, a0, j, ai, a1, v, aj, a2 int32
	ak = m.G0
	g = ak - 16
	m.G0 = g
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto k
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		v = E
		goto c
	}
	F = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != ao {
		l = k
		goto l
	}
	ap = Fn64(m, l0)
	a = m.M
	if ap < 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aq
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(ar+l<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as != 1 {
		J = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = Fn759(m, at)
	a = m.M
	if G != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
d:
	if d == 0 {
		goto h
	}
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, am, 16915269)
	a = m.M
	goto f
k:
	h = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(c+788)))
	z = 8192
	if uint32(y+z) < uint32(h) {
		D = 0
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if al != 0 {
		B = 1
		C = y
		goto q
	}
	Fn3722(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c+788)))
	B = base.B2i32(uint32(h) <= uint32(A+z))
	C = A
q:
	D = B & base.B2i32(uint32(C+-16384) <= uint32(h))
p:
	m.G0 = h
	if D == 0 {
		goto f
	}
	goto e
c:
	aj = l0 + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 + -1
	m.G0 = g + 16
	return v
a:
	ai = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	v = 20244784
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	v = E
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto d
g:
	d = J
	goto d
n:
	H = Fn75(m, l0, G)
	a = m.M
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+12)))
	av = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = 20
	aw = *(*int32)(unsafe.Add(a, uint32(b+I)))
	ax = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	az = Fn3510(m, H, 1, au, av, aw, ax, ay)
	a = m.M
	J = az
	goto g
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		goto b
	}
	T = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 12
	aD = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	if f != aD {
		n = f
		goto r
	}
	aE = Fn64(m, l0)
	a = m.M
	if aE < 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aF
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aG+n<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if aH != U {
		W = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	W = V
t:
	o = W
u:
	if o != 0 {
		j = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI != 0 {
		goto b
	}
	X = 8
	Y = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Y != aJ {
		p = Y
		goto v
	}
	aK = Fn64(m, l0)
	a = m.M
	if aK < 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aL
v:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM+p<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aN != X {
		aa = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	aa = Z
x:
	q = aa
y:
	if q != 0 {
		j = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != aP {
		r = ab
		goto z
	}
	aQ = Fn64(m, l0)
	a = m.M
	if aQ < 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aR
z:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aS+r<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aT != 13 {
		ad = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ad = ac
B:
	s = ad
C:
	if s != 0 {
		j = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae != aV {
		t = ae
		goto D
	}
	aW = Fn64(m, l0)
	a = m.M
	if aW < 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = aX
D:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = *(*int32)(unsafe.Add(a, uint32(aY+t<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ != 4 {
		ag = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ag = af
F:
	u = ag
G:
	if u != 0 {
		j = u
		goto a
	}
b:
	ah = l0 + 88
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aB, 16915269)
	a = m.M
	goto j
o:
	i = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(e+788)))
	O = 8192
	if uint32(N+O) < uint32(i) {
		S = 0
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if aA != 0 {
		Q = 1
		R = N
		goto I
	}
	Fn3722(m, e)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e+788)))
	Q = base.B2i32(uint32(i) <= uint32(P+O))
	R = P
I:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(i))
H:
	m.G0 = i
	if S == 0 {
		goto j
	}
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = 0
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto G
}
func Fn394(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, c, j, z, A, aB, B, C, D, E, aC, F, aD, G, n int32
	var H, I, J, aE, aF, aG, K, L, aH, o, aI, aJ, N, aK, O, p int32
	var aL, aM, aN, aO, d, aP, P, aQ, aR, aS, aT, aU, aV, Q, aW, e int32
	var aX, R, S, aY, T, U, aZ, a0, a1, q, a2, V, a3, W, X, Y int32
	var a4, a5, a6, r, a7, Z, a8, aa, ab, a9, s, ba, k, ac, f, bb int32
	var ad, bc, ae, bd, af, be, ag, ah, ai, bf, bg, bh, aj, ak, bi, t int32
	var bj, bk, al, bl, am, u, bm, bn, bo, bp, g, bq, an, br, bs, bt int32
	var bu, bv, bw, ao, bx, h, by, ap, aq, ar, bz, as, bA, bB, bC, v int32
	var bD, at, bE, au, av, bF, bG, w, bH, l, aw, i, bI, ax, bJ, ay int32
	var bK, az, b, aA, bL int32
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto p
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		b = F
		goto a
	}
	G = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	H = Fn395(m, l0)
	a = m.M
	if H == 0 {
		goto j
	}
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto q
	}
	aE = Fn4805(m)
	a = m.M
	aF = Fn3721(m, aE, 1)
	a = m.M
	if aF == 0 {
		goto r
	}
q:
	Fn95(m, l0)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		e = 0
		goto b
	}
	K = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	aH = Fn70(m, l0, 22)
	a = m.M
	if aH == 0 {
		goto k
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		e = o
		goto b
	}
	aJ = Fn4117(m)
	a = m.M
	if aJ == 0 {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
s:
	e = 0
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	R = e
	S = aX
t:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = S + -1
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto l
	}
	T = 12
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	if U != aZ {
		q = U
		goto u
	}
	a0 = Fn64(m, l0)
	a = m.M
	if a0 < 0 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = a1
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(a2+q<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a3 != T {
		W = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	W = V
w:
	X = W
x:
	if X == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Y != a4 {
		r = Y
		goto y
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = a6
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(a7+r<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a8 != 57 {
		aa = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	aa = Z
A:
	ab = aa
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 != 0 {
		goto l
	}
	s = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn4698(m, ba, 8)
	a = m.M
	if k == s {
		f = s
		goto m
	}
	ac = Fn118(m, l0, H, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac == 0 {
		f = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = R
	f = k
m:
	if f == 0 {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb == 0 {
		b = f
		goto a
	}
C:
	ad = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if ae == ad {
		af = ad
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = bd
D:
	if af == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	b = 0
a:
	aA = l0 + 88
	bL = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bL + -1
	return b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aC, 16915269)
	a = m.M
	goto i
p:
	j = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(c+788)))
	A = 8192
	if uint32(z+A) < uint32(j) {
		E = 0
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aB != 0 {
		C = 1
		D = z
		goto F
	}
	Fn3722(m, c)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c+788)))
	C = base.B2i32(uint32(j) <= uint32(B+A))
	D = B
F:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(j))
E:
	m.G0 = j
	if E == 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		b = F
		goto a
	}
	ag = Fn395(m, l0)
	a = m.M
	if ag == 0 {
		goto c
	}
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	if ai == 4000 {
		goto G
	}
	bf = Fn4805(m)
	a = m.M
	bg = Fn3721(m, bf, 1)
	a = m.M
	if bg == 0 {
		goto H
	}
G:
	Fn95(m, l0)
	a = m.M
H:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bh != 0 {
		h = 0
		goto d
	}
	aj = l0 + 8
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	bi = Fn70(m, l0, 22)
	a = m.M
	if bi == 0 {
		goto n
	}
	t = Fn165(m, l0)
	a = m.M
	if t == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj == 0 {
		h = t
		goto d
	}
	bk = Fn4117(m)
	a = m.M
	if bk == 0 {
		h = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
I:
	h = 0
d:
	by = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ap = h
	aq = by
J:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aq + -1
	ar = l0 + 60
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bz != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != bA {
		v = as
		goto K
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto L
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bC
K:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(bD+v<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	if bE != 57 {
		au = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	au = at
M:
	av = au
N:
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bF != 0 {
		goto c
	}
	bG = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if bG == 0 {
		goto c
	}
	w = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn4698(m, bH, 8)
	a = m.M
	if l == w {
		i = w
		goto o
	}
	aw = Fn118(m, l0, ag, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw == 0 {
		i = w
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = ap
	i = l
o:
	if i == 0 {
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bI == 0 {
		b = i
		goto a
	}
O:
	ax = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bJ+88)))
	if ay == ax {
		az = ax
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bK
P:
	if az == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aK == N {
		e = N
		goto b
	}
	O = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		R = 0
		S = p
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = p + 1
	if p == 4000 {
		goto Q
	}
	aM = Fn4805(m)
	a = m.M
	aN = Fn3721(m, aM, 1)
	a = m.M
	if aN == 0 {
		goto R
	}
Q:
	Fn95(m, l0)
	a = m.M
R:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto e
	}
	d = Fn70(m, l0, 22)
	a = m.M
	if d == 0 {
		goto e
	}
	aP = Fn66(m, 1, 32, l0)
	a = m.M
	if aP == 0 {
		goto e
	}
	P = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn198(m, l0, aQ, aR, aS, aT, aU, 16887032, P)
	a = m.M
	aV = Fn4117(m)
	a = m.M
	if aV == P {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L
	Q = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW + -1
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	X = 0
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ab = 0
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	al = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bl == al {
		h = al
		goto d
	}
	am = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(am)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bm != 0 {
		ap = 0
		aq = u
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = u + 1
	if u == 4000 {
		goto S
	}
	bn = Fn4805(m)
	a = m.M
	bo = Fn3721(m, bn, 1)
	a = m.M
	if bo == 0 {
		goto T
	}
S:
	Fn95(m, l0)
	a = m.M
T:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp != 0 {
		goto f
	}
	g = Fn70(m, l0, 22)
	a = m.M
	if g == 0 {
		goto f
	}
	bq = Fn66(m, 1, 32, l0)
	a = m.M
	if bq == 0 {
		goto f
	}
	an = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bv = *(*int32)(unsafe.Add(a, uint32(g+24)))
	Fn198(m, l0, br, bs, bt, bu, bv, 16887032, an)
	a = m.M
	bw = Fn4117(m)
	a = m.M
	if bw == an {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak
	ao = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + -1
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = 0
	goto N
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, p, J, h, i, q, r, s, c, j, k, t, u, v, l int32
	var w, K, x, n, o, y, L, z, A, B, b, C, D, E, e, F int32
	var G, H, I, f int32
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if p == g {
		h = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(p+l2)))
	h = J
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == d {
		c = g
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if q == 0 {
		c = g
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+l2)))
	if r == h {
		goto h
	}
	s = r
i:
	c = s
e:
	if h == 0 {
		e = c
		goto c
	}
	if c != 0 {
		goto j
	}
	b = 0
b:
	C = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if C != 20199428 {
		f = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < D {
		e = b
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = E
	if E != 0 {
		e = b
		goto c
	}
	Fn2144(m, 20199428)
	a = m.M
	e = b
c:
	if e != 0 {
		goto k
	}
	return 20199428
h:
	s = 0
	goto i
a:
	return f
j:
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != d {
		goto n
	}
	o = 1
f:
	if o == 0 {
		b = c
		goto b
	}
	y = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if y != 20199428 {
		f = y
		goto a
	}
	L = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < z {
		b = L
		goto b
	}
	A = 0
	B = z + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = B
	if B != 0 {
		b = A
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	b = A
	goto b
d:
	o = n
	goto f
l:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if v < 1 {
		n = u
		goto d
	}
	l = j + 16
	w = v
o:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if K == d {
		goto p
	}
	x = w + -1
	if x == 0 {
		n = u
		goto d
	}
	l = l + 4
	w = x
	goto o
q:
	n = base.B2i32(d == 20217688)
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if t != 0 {
		k = t
		goto m
	}
	goto q
p:
	o = 1
	goto f
k:
	F = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if F != 20199428 {
		f = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if !(G <= 1073741823) {
		return 20199428
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = H
	if H != 0 {
		f = 20199428
		goto a
	}
	I = 20199428
	Fn2144(m, I)
	a = m.M
	f = I
	goto a
}
func Fn795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, h, i, s, t, u, b, v, k, w, x, c, y, z, l, e int32
	var n, o, f, A, d, p, g, q, r int32
	j = 0
	if j < l1 {
		goto f
	}
	h = j
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < 1 {
		goto b
	}
	s = base.I32_div_u_s(int32(2147483647), h)
	if i <= s {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, u, 16900629)
	a = m.M
	return t
f:
	h = l1
	goto g
b:
	b = i * h
	if b != i {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v != 20154224 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		r = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	return l0
d:
	return r
c:
	if !(uint32(b) < 4294967279) {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, x, 16900629)
		a = m.M
		return w
	}
	c = Fn2372(m, b+17)
	a = m.M
	if c == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[0]))
		z = Fn1132(m, y)
		a = m.M
		return z
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = l + 1
h:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	e = c + 16
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(e+b))) = uint8(n)
	if b == n {
		goto a
	}
	o = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 1 {
		goto i
	}
	if b == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	base.MemoryFill(m, e, A, b)
a:
	r = c
	goto d
i:
	if l0 == c {
		goto e
	}
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, e, o, f)
e:
	if b <= f {
		goto a
	}
	d = f
j:
	p = b - d
	if d < p {
		goto k
	}
	g = p
l:
	if g == 0 {
		goto m
	}
	base.MemoryCopy(m, e+d, e, g)
m:
	q = g + d
	if q < b {
		d = q
		goto j
	}
	goto a
k:
	g = d
	goto l
}
func Fn844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ag, ah, ai, s, aj, E, F, G, H, ak, x, y, I, al, t int32
	var J, K, am, L, u, N, O, z, an, P, ao, Q, A, b, ap, R int32
	var v, aq, ar, as, at, au, d, S, av, T, l, B, j, n, o, aw int32
	var ax, U, p, k, ay, az, aA, aB, e, V, aC, W, X, Y, f, Z int32
	var aa, w, aD, aE, aF, aG, aH, g, ab, aI, ac, q, C, h, i, ad int32
	var ae, af, aJ, D, r int32
	_ = aw
	c = Fn507(m, l1)
	a = m.M
	if c == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
	Fn4147(m, 16960771, 714)
	a = m.M
i:
	L = -1
o:
	u = L
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	if u != -1 {
		A = u
		goto p
	}
m:
	z = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if P == z {
		Q = z
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ao
q:
	if Q != 0 {
		r = z
		goto c
	}
	A = -1
p:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b < A {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ap != 20154224 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		D = l0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	D = l0
l:
	r = D
c:
	return r
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&1 == 0 {
		ai = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, ai, 16951298)
		a = m.M
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(s)) {
		aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
		u = aj * (1 - s&3)
		goto j
	}
	E = 3
	F = int32(uint32(s) >> (uint(E) % 32))
	G = s & E
	H = F<<2 + c
	ak = *(*int32)(unsafe.Add(a, uint32(H+8)))
	x = ak
	y = H + 4
	I = F + -1
t:
	if 3 < uint32(x) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	t = al | x<<30
	J = I + -1
	if 0 < J {
		x = t
		y = y + -4
		I = J
		goto t
	}
	if t < 0 {
		goto u
	}
	u = t * (1 - G)
	goto j
e:
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, am, 16803312)
	a = m.M
	goto i
u:
	if uint32(G) < 2 {
		goto e
	}
	K = -2147483648
	if t == K {
		L = K
		goto o
	}
	goto e
r:
	n = 0
	o = A - b
	aw = base.B2i32(n < o)
	if n < o {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ax != 20154224 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		i = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
	i = l0
d:
	ad = i + 16
	ae = ad + o
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	switch af + -43 {
	case 0, 2:
		goto x
	default:
		r = i
		goto c
	}
s:
	v = l0 + 16
	if -1 < b {
		goto y
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ar, 16907759)
	a = m.M
	j = aq
a:
	return j
y:
	if v == 0 {
		goto z
	}
	if b == 1 {
		as = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		j = as*24 + 20268852
		goto a
	}
z:
	if b == 0 {
		j = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, au, 16928966)
		a = m.M
		j = at
		goto a
	}
	d = Fn2372(m, b+17)
	a = m.M
	if d == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = S + 1
B:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(av)
	l = d
C:
	if v == 0 {
		B = l
		goto f
	}
	if b == 0 {
		B = l
		goto f
	}
	base.MemoryCopy(m, l+16, v, b)
	j = l
	goto a
f:
	j = B
	goto a
A:
	T = Fn4137(m)
	a = m.M
	if T != 0 {
		l = T
		goto C
	}
	B = 0
	goto f
w:
	w = l0 + 16
	if -1 < b {
		goto D
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aE, 16907759)
	a = m.M
	h = aD
b:
	if h == 0 {
		r = n
		goto c
	}
	i = h
	goto d
v:
	if n < o {
		goto E
	}
	p = 0
F:
	k = p + b
	if -1 < k {
		goto G
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, az, 16907759)
	a = m.M
	f = ay
g:
	if f == 0 {
		r = n
		goto c
	}
	Z = f + 16
	if p == 0 {
		goto H
	}
	base.MemoryFill(m, Z, int32(48), p)
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aa != 0 {
		goto I
	}
	i = f
	goto d
E:
	p = o
	goto F
G:
	if k == 0 {
		f = 20268832
		goto g
	}
	if !(uint32(k) < 2147483631) {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, aB, 16928966)
		a = m.M
		f = aA
		goto g
	}
	e = Fn2372(m, k+17)
	a = m.M
	if e == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = V + 1
K:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = k
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k+16))) = uint8(aC)
	X = e
L:
	Y = X
M:
	f = Y
	goto g
J:
	W = Fn4137(m)
	a = m.M
	if W != 0 {
		X = W
		goto L
	}
	Y = 0
	goto M
I:
	base.MemoryCopy(m, Z+p, l0+16, aa)
	i = f
	goto d
D:
	if w == 0 {
		goto N
	}
	if b == 1 {
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		h = aF*24 + 20268852
		goto b
	}
N:
	if b == 0 {
		h = 20268832
		goto b
	}
	if !(uint32(b) < 2147483631) {
		aG = 0
		aH = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, aH, 16928966)
		a = m.M
		h = aG
		goto b
	}
	g = Fn2372(m, b+17)
	a = m.M
	if g == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = ab + 1
P:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b+16))) = uint8(aI)
	q = g
Q:
	if w == 0 {
		C = q
		goto h
	}
	if b == 0 {
		C = q
		goto h
	}
	base.MemoryCopy(m, q+16, w, b)
	h = q
	goto b
h:
	h = C
	goto b
O:
	ac = Fn4137(m)
	a = m.M
	if ac != 0 {
		q = ac
		goto Q
	}
	C = 0
	goto h
x:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(af)
	aJ = 48
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aJ)
	D = i
	goto l
}
func Fn854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, r, ae, af, g, s, ag, ah, n, ai, aj, ak, d, al, am int32
	var t, u, an, ao, ap, c, v, w, h, x, y, z, A, B, i, C int32
	var D, E, aq, ar, F, as, at, G, au, H, I, av, o, J, j, K int32
	var L, e, N, O, p, P, Q, R, S, k, T, U, V, W, aw, ax int32
	var X, ay, az, q, Y, l, Z, aa, f, ab, ac int32
	_ = ah
	ad = m.G0
	b = ad - 32
	m.G0 = b
	r = l1 + 4
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if ae != 20198044 {
		goto a
	}
	af = m.G0
	g = af - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 20198044 {
		goto k
	}
	ag = Fn2627(m, s, 20198044)
	a = m.M
	if ag != 0 {
		goto k
	}
	ah = Fn4136(m)
	a = m.M
	c = 0
d:
	m.G0 = g + 16
	if c != 0 {
		goto m
	}
	v = 0
	w = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if h == v {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
a:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	X = 0
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	az = m.G0
	q = az - 16
	m.G0 = q
	Y = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	if l == X {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	f = Fn3064(m, 16927641, b)
	a = m.M
	if f == 0 {
		goto f
	}
	Fn4107(m, l0, ay, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	m.G0 = q + 16
g:
	m.G0 = b + 32
	return
m:
	z = Fn2158(m, l1, c, b+28)
	a = m.M
	if -1 < z {
		goto n
	}
	A = 0
	B = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if i == A {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto h
	}
	Fn2144(m, k)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if n == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&32 == 0 {
		goto c
	}
	ak = Fn1799(m, n, 20280032, g+12)
	a = m.M
	if ak < 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&16 != 0 {
		c = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	an = Fn4117(m)
	a = m.M
	if an != 0 {
		c = 0
		goto d
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ap, 16922882)
	a = m.M
	c = ao
	goto d
n:
	if z == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E != 0 {
		goto o
	}
	F = 0
p:
	if F == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	G = 0
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	H = 16
	I = b + H
	av = m.G0
	o = av - H
	m.G0 = o
	J = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	if j == G {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	e = Fn3064(m, 16996700, I)
	a = m.M
	if e == 0 {
		goto j
	}
	Fn4107(m, l0, au, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	m.G0 = o + 16
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		goto l
	}
	Fn2144(m, p)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
	goto g
o:
	aq = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+64)))
	F = base.B2i32(ar != 0)
	goto p
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, p, e, d, f, g, q, r, s, h, t, B, u, i, j int32
	var k, C, l, D, E, v, F, w, G, H, I, J, x, y, K, L int32
	var n, N, o, O, P, z, Q, R, S, c int32
	_, _ = J, S
	A = m.G0
	b = A - 32
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= 1073741823 {
		goto f
	}
	c = l0
a:
	m.G0 = b + 32
	return c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == d {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto g
	}
	g = e
h:
	if g != d {
		goto i
	}
	j = 1
d:
	if j != 0 {
		goto c
	}
	k = 0
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == k {
		v = k
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+84)))
	v = E << 3 >> 31 & l
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = 12
	G = *(*int32)(unsafe.Add(a, uint32(F+w)))
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	J = Fn4103(m, C, 16801503, b+16)
	a = m.M
	c = k
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	c = l0
	goto a
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(x+16)))
	L = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, K)
	a = m.M
	c = L
	goto a
b:
	j = i
	goto d
g:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if s < 1 {
		i = r
		goto b
	}
	h = f + 16
	t = s
l:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B == d {
		goto m
	}
	u = t + -1
	if u == 0 {
		i = r
		goto b
	}
	h = h + 4
	t = u
	goto l
n:
	i = base.B2i32(d == 20217688)
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if q != 0 {
		g = q
		goto h
	}
	goto n
m:
	j = 1
	goto d
k:
	n = 0
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o == n {
		z = n
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(o+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+84)))
	z = P << 3 >> 31 & o
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	S = Fn4103(m, N, 16928473, b)
	a = m.M
	c = n
	goto a
}
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ai, b, g, aj, ak, v, w, c, x, y, al, am, an, h, ao int32
	var z, A, B, C, ap, q, r, D, aq, i, E, F, ar, G, j, H int32
	var as, I, at, J, K, au, L, k, N, O, P, Q, R, S, T, U int32
	var l, av, n, o, aw, ax, V, W, X, s, Y, Z, e, ay, az, aA int32
	var aB, aa, ab, ac, ad, t, ae, aC, af, aD, p, u, ag, ah, f int32
	d = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if b == d {
		f = d
		goto a
	}
	if l2 == 0 {
		goto l
	}
	g = Fn507(m, l2)
	a = m.M
	if g != 0 {
		goto m
	}
	c = 0
f:
	if c != 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		f = d
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		f = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return f
b:
	S = Fn571(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = S
	if S != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		f = d
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		f = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
l:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = R
	*(*int32)(unsafe.Add(a, uint32(b+8))) = R
	goto b
n:
	if c != 0 {
		goto p
	}
	Fn4147(m, 16960771, 714)
	a = m.M
g:
	G = -1
q:
	j = G
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	if j != -1 {
		goto i
	}
	H = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if I == H {
		J = H
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = at
r:
	if J == 0 {
		goto i
	}
	K = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	L = au + 88
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if k == K {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 2147483647
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aj == 20189268 {
		c = g
		goto f
	}
	ak = Fn1647(m, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto j
	}
	Fn2144(m, g)
	a = m.M
j:
	c = ak
	goto f
p:
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		an = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, an, 16951298)
		a = m.M
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(h)) {
		ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
		j = ao * (1 - h&3)
		goto h
	}
	z = 3
	A = int32(uint32(h) >> (uint(z) % 32))
	B = h & z
	C = A<<2 + c
	ap = *(*int32)(unsafe.Add(a, uint32(C+8)))
	q = ap
	r = C + 4
	D = A + -1
s:
	if 3 < uint32(q) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	i = aq | q<<30
	E = D + -1
	if 0 < E {
		q = i
		r = r + -4
		D = E
		goto s
	}
	if i < 0 {
		goto t
	}
	j = i * (1 - B)
	goto h
e:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ar, 16803312)
	a = m.M
	goto g
t:
	if uint32(B) < 2 {
		goto e
	}
	F = -2147483648
	if i == F {
		G = F
		goto q
	}
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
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
	goto b
o:
	l = 20198636
	av = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	if o == av {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = ax + -1
	Fn2197(m, o)
	a = m.M
	e = o
v:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = l
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+85))))
	if az&64 != 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+85))))
	if aB&64 == 0 {
		p = e
		goto c
	}
w:
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = e + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	ae = e + -4
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aC&3
	af = aa + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = t
	u = e
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	if u != 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		f = d
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		f = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
c:
	u = p
	goto x
u:
	V = Fn4222(m, 20216096, 2)
	a = m.M
	if V != 0 {
		e = V
		goto v
	}
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, _consts[15])) = X
	if X != 0 {
		goto k
	}
	Fn2144(m, l)
	a = m.M
k:
	s = 0
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < Y {
		p = s
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, _consts[15])) = Z
	if Z != 0 {
		p = s
		goto c
	}
	Fn2144(m, l)
	a = m.M
	p = s
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20252448
	f = b
	goto a
}
func Fn1545(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, h, d, aB, n, J, K, aC, c, aD, v, aE, aF, aG, aH, aI int32
	var L, aJ, N, aK, aL, O, aM, aN, i, aO, j, g, aP, P, Q, aQ int32
	var aR, B, R, r, aS, C, S, T, D, U, aT, aU, aV, V, W, aW int32
	var E, s, X, aX, b, aY, aZ, o, Y, a0, a1, w, Z, aa, F, ab int32
	var a2, a3, a4, ac, x, k, ad, ae, af, G, ag, H, ah, ai, a5, aj int32
	var ak, al, am, l, f, an, t, y, a6, I, a7, a8, ao, u, z, a9 int32
	var ap, aq, ar, as, at, p, au, av, ba, aw, ax, ay, bb, az, bc, A int32
	var q, e int32
	_, _ = aI, aM
	aA = m.G0
	h = aA - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aB != 20187136 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(n+788)))
	if uint32(J) <= uint32(h) {
		i = d
		goto e
	}
	if uint32(h) < uint32(J+-16384) {
		i = d
		goto e
	}
	K = 16789235
	aC = m.G0
	c = aC - 112
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if uint32(c) < uint32(aD) {
		goto k
	}
	v = n + 44
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if aE != 0 {
		N = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	aG = base.I32_div_s(aF-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[16]))
	aI = Fn4108(m, n, aH, 16857192, c+16)
	a = m.M
	L = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + L
	N = L
l:
	m.G0 = c + 112
	if N != 0 {
		e = 0
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = aN
e:
	aO = m.G0
	j = aO - 16
	m.G0 = j
	g = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aP != 20187136 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+788)))
	if uint32(Q) <= uint32(j) {
		B = g
		goto f
	}
	if uint32(j) < uint32(Q+-16384) {
		B = g
		goto f
	}
	aQ = Fn3723(m, P, 16789235)
	a = m.M
	if aQ != 0 {
		b = 0
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	B = aR
f:
	R = 0
	r = Fn1545(m, B)
	a = m.M
	if r == R {
		b = R
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	C = Fn3070(m, 16970236, j)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		b = C
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		b = C
		goto b
	}
	Fn2144(m, r)
	a = m.M
	b = C
b:
	m.G0 = j + 16
	if b == 0 {
		e = 0
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	aZ = m.G0
	o = aZ - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	Y = o + 12
	Fn2994(m, Y)
	a = m.M
	a0 = Fn3065(m, Y, 16970236, h)
	a = m.M
	if -1 < a0 {
		goto n
	}
	Fn2998(m, o+12)
	a = m.M
	w = 0
o:
	m.G0 = o + 48
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		e = w
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		e = w
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = w
a:
	m.G0 = h + 16
	return e
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F == 0 {
		goto g
	}
	ab = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(F+ab)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+87))))
	if a3&ab == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if a4 < 1 {
		goto g
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac <= 1073741823 {
		goto q
	}
	e = d
	goto a
k:
	aK = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	aL = base.I32_div_s(aK-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	O = c + 32
	aM = Fn12657(m, O, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if D == 0 {
		goto h
	}
	U = 4
	aT = *(*int32)(unsafe.Add(a, uint32(D+U)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&U == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aV < 1 {
		goto h
	}
r:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V <= 1073741823 {
		goto s
	}
	b = g
	goto b
h:
	W = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	E = Fn3159(m, g, 46, W, aW, 1)
	a = m.M
	if E == -2 {
		b = W
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if -1 < E {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		b = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = X + 1
	b = s
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
	b = g
	goto b
t:
	aX = Fn3181(m, s, 0, E)
	a = m.M
	b = aX
	goto b
n:
	a1 = Fn3011(m, o+12)
	a = m.M
	w = a1
	goto o
g:
	x = 0
	k = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if k < k {
		G = k
		goto i
	}
	if k <= -1 {
		goto u
	}
	G = k
i:
	ag = G - x
	if 1 <= ag {
		goto v
	}
	l = -1
w:
	if l == -2 {
		e = x
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if -1 < l {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
	e = f
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
	e = d
	goto a
u:
	ad = k + k
	ae = 0
	if ae < ad {
		goto y
	}
	af = ae
z:
	G = af
	goto i
y:
	af = ad
	goto z
v:
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ah = int32(uint32(H)>>2) & 7
	if H&32 == 0 {
		goto A
	}
	if H&64 != 0 {
		goto B
	}
	ai = 28
C:
	aj = d + ai
D:
	ak = -1
	al = Fn3112(m, aj+ah*x, ah, ag, 46, 1)
	a = m.M
	if al == ak {
		goto E
	}
	am = al + x
F:
	l = am
	goto w
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aj = a5
	goto D
B:
	ai = 20
	goto C
E:
	am = ak
	goto F
x:
	t = 0
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if l < y {
		goto G
	}
	a6 = Fn3182(m, f)
	a = m.M
	q = a6
c:
	e = q
	goto a
G:
	if l < y {
		goto H
	}
	I = y
I:
	if !(-1 < I) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, a8, 16929449)
		a = m.M
		q = a7
		goto c
	}
	ao = 20275416
	if l < t {
		A = ao
		goto d
	}
	if y <= t {
		A = ao
		goto d
	}
	u = I - t
	z = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if z&64 == 0 {
		goto J
	}
	if z&32 == 0 {
		goto K
	}
	ap = f + 20
L:
	aq = ap + t
	if u != 1 {
		goto M
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	as = ar & 255
	if ar < 0 {
		goto N
	}
	at = as*24 + 20302276
O:
	q = at
	goto c
H:
	I = l
	goto I
d:
	q = A
	goto c
J:
	ax = f + 28
	ay = int32(uint32(z)>>2) & 7
	if z&32 != 0 {
		az = ax
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = bb
P:
	bc = Fn3056(m, ay, az+ay*t, u)
	a = m.M
	A = bc
	goto d
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ap = a9
	goto L
M:
	p = Fn3042(m, u, 127)
	a = m.M
	if p != 0 {
		goto Q
	}
	q = 0
	goto c
N:
	at = as<<5 + 20301252
	goto O
Q:
	au = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if au&32 == 0 {
		goto R
	}
	if au&64 != 0 {
		goto S
	}
	av = 28
T:
	aw = p + av
U:
	if u == 0 {
		A = p
		goto d
	}
	base.MemoryCopy(m, aw, aq, u)
	q = p
	goto c
R:
	ba = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aw = ba
	goto U
S:
	av = 20
	goto T
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, e, Q, R, S, b, j, T, U, V, k, W, aC, X, aD, aE int32
	var Y, aF, Z, aa, ab, ac, l, t, aG, aH, c, u, v, aI, ad, aJ int32
	var ae, aK, af, ag, aL, aM, h, n, w, aN, ah, aO, o, x, ai, aj int32
	var aP, p, y, ak, al, aQ, z, A, B, f, am, an, C, D, ao, E int32
	var ap, aq, F, aR, aS, d, G, H, aT, ar, aU, as, aV, at, au, aW int32
	var aX, i, q, I, aY, av, aZ, r, J, aw, ax, a0, s, K, ay, az int32
	var a1, L, N, O, g, aA, P int32
	_ = aE
	aB = m.G0
	e = aB - 16
	m.G0 = e
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	b = R + S
	if b != 0 {
		goto j
	}
	P = 0
e:
	m.G0 = e + 16
	return P
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if j < b {
		goto f
	}
	if j < 33 {
		goto k
	}
	if b < j>>1 {
		goto f
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
g:
	Y = 12
	aF = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	aa = e + Y
	ab = 4
	ac = e + ab
	l = e + 8
	t = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	if t == 20193232 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aG&536870912 != 0 {
		goto c
	}
	aH = Fn2627(m, t, 20193232)
	a = m.M
	if aH != 0 {
		goto c
	}
	am = 0
l:
	if am == 0 {
		goto m
	}
	an = 2
	C = aF + S<<(uint(an)%32)
n:
	D = *(*int32)(unsafe.Add(a, uint32(e+4+l2<<(uint(an)%32))))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
o:
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	E = 4
	ap = e + 12
	aq = e + E
	F = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	if F == 20193232 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if aR&536870912 != 0 {
		goto d
	}
	aS = Fn2627(m, F, 20193232)
	a = m.M
	if aS != 0 {
		goto d
	}
	aA = 0
p:
	if aA != 0 {
		C = C + E
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	P = Z
	goto e
f:
	T = 3
	U = -4
	V = (b + b>>(uint(T)%32) + 6) & U
	if V-b < R {
		goto q
	}
	k = V
r:
	if 536870911 < uint32(k) {
		goto s
	}
	W = l0 + 12
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	X = Fn2364(m, aC, k<<2)
	a = m.M
	if X != 0 {
		goto t
	}
s:
	if j <= b {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	goto g
q:
	k = (b + T) & U
	goto r
u:
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = Fn1132(m, aD)
	a = m.M
	P = -1
	goto e
c:
	c = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if u == 0 {
		goto v
	}
	v = 0
	if c < v {
		f = v
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aI <= c {
		f = v
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ad+5))))
	ae = u + 4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	af = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aK<<(uint(af)%32)+c))))
	aL = *(*int32)(unsafe.Add(a, uint32(int32(int64(ad)+int64(int32(1)<<(uint(aJ)%32)))+ag<<3+20)))
	aM = *(*int32)(unsafe.Add(a, uint32(ae+ag<<(uint(af)%32))))
	z = c
	A = aM
	B = aL
h:
	*(*int32)(unsafe.Add(a, uint32(aa))) = z + 1
	if ac == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
w:
	if l == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A
x:
	f = 1
a:
	am = f
	goto l
v:
	h = 0
	if c < h {
		f = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	w = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if w <= c {
		f = h
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	ah = int32(int64(n)+int64(int32(1)<<(uint(aN)%32))) + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	if aO == 0 {
		goto y
	}
	o = ah + c<<3
	x = c
z:
	ai = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ai != 0 {
		goto A
	}
	aj = x + 1
	if w != aj {
		o = o + 8
		x = aj
		goto z
	}
	f = h
	goto a
y:
	p = ah + c*12
	y = c
B:
	ak = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ak != 0 {
		goto C
	}
	al = y + 1
	if w != al {
		p = p + 12
		y = al
		goto B
	}
	f = h
	goto a
A:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	z = x
	A = ai
	B = aP
	goto h
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	z = y
	A = ak
	B = aQ
	goto h
d:
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if G == 0 {
		goto D
	}
	H = 0
	if d < H {
		g = H
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aT <= d {
		g = H
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ar+5))))
	as = G + 4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	at = 2
	au = int32(*(*uint8)(unsafe.Add(a, uint32(as+aV<<(uint(at)%32)+d))))
	aW = *(*int32)(unsafe.Add(a, uint32(int32(int64(ar)+int64(int32(1)<<(uint(aU)%32)))+au<<3+20)))
	aX = *(*int32)(unsafe.Add(a, uint32(as+au<<(uint(at)%32))))
	L = d
	N = aX
	O = aW
i:
	*(*int32)(unsafe.Add(a, uint32(ap))) = L + 1
	if aq == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = O
E:
	if l == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N
F:
	g = 1
b:
	aA = g
	goto p
D:
	i = 0
	if d < i {
		g = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	I = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if I <= d {
		g = i
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	av = int32(int64(q)+int64(int32(1)<<(uint(aY)%32))) + 20
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	if aZ == 0 {
		goto G
	}
	r = av + d<<3
	J = d
H:
	aw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aw != 0 {
		goto I
	}
	ax = J + 1
	if I != ax {
		r = r + 8
		J = ax
		goto H
	}
	g = i
	goto b
G:
	s = av + d*12
	K = d
J:
	ay = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ay != 0 {
		goto K
	}
	az = K + 1
	if I != az {
		s = s + 12
		K = az
		goto J
	}
	g = i
	goto b
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	L = J
	N = aw
	O = a0
	goto i
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	L = K
	N = ay
	O = a1
	goto i
}
func Fn1582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, c, S, T, s, b, j, U, V, W, k, X, aJ, Y, aK, aL int32
	var Z, aM, aa, ab, ac, ad, ae, t, aN, aO, d, u, v, aP, af, aQ int32
	var ag, aR, ah, ai, aS, aT, h, l, w, aU, aj, aV, n, x, ak, al int32
	var aW, o, y, am, an, aX, z, A, B, f, ao, C, D, E, F, ap int32
	var aq, ar, G, as, at, au, H, aY, aZ, e, I, J, a0, av, a1, aw int32
	var a2, ax, ay, a3, a4, i, p, K, a5, az, a6, q, L, aA, aB, a7 int32
	var r, N, aC, aD, a8, O, P, Q, g, aE, aF, aG, aH, R int32
	_ = aL
	aI = m.G0
	c = aI - 16
	m.G0 = c
	S = 8
	T = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	b = T + s
	if b != 0 {
		goto k
	}
	R = 0
e:
	m.G0 = c + 16
	return R
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if j < b {
		goto f
	}
	if j < 33 {
		goto l
	}
	if b < j>>1 {
		goto f
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
g:
	Z = 12
	aM = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	ab = c + Z
	ac = c + 8
	ad = 4
	ae = c + ad
	t = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	if t == 20193232 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aN&536870912 != 0 {
		goto c
	}
	aO = Fn2627(m, t, 20193232)
	a = m.M
	if aO != 0 {
		goto c
	}
	ao = 0
m:
	if ao == 0 {
		aF = aa
		goto h
	}
	C = s
	D = aM + s<<2
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ap {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ap + 1
o:
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
p:
	ar = Fn2574(m, E, F)
	a = m.M
	if ar != 0 {
		goto q
	}
	aG = -1
	aH = C
r:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aH
	R = aG
	goto e
f:
	U = 3
	V = -4
	W = (b + b>>(uint(U)%32) + 6) & V
	if W-b < T {
		goto s
	}
	k = W
t:
	if 536870911 < uint32(k) {
		goto u
	}
	X = l0 + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = Fn2364(m, aJ, k<<2)
	a = m.M
	if Y != 0 {
		goto v
	}
u:
	if j <= b {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	goto g
s:
	k = (b + U) & V
	goto t
w:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = Fn1132(m, aK)
	a = m.M
	R = -1
	goto e
h:
	aG = aF
	aH = b
	goto r
c:
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if u == 0 {
		goto x
	}
	v = 0
	if d < v {
		f = v
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aP <= d {
		f = v
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(af+5))))
	ag = u + 4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ah = 2
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ag+aR<<(uint(ah)%32)+d))))
	aS = *(*int32)(unsafe.Add(a, uint32(int32(int64(af)+int64(int32(1)<<(uint(aQ)%32)))+ai<<3+20)))
	aT = *(*int32)(unsafe.Add(a, uint32(ag+ai<<(uint(ah)%32))))
	z = d
	A = aT
	B = aS
i:
	*(*int32)(unsafe.Add(a, uint32(ab))) = z + 1
	if ac == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
y:
	if ae == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
z:
	f = 1
a:
	ao = f
	goto m
x:
	h = 0
	if d < h {
		f = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	w = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if w <= d {
		f = h
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	aj = int32(int64(l)+int64(int32(1)<<(uint(aU)%32))) + 20
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if aV == 0 {
		goto A
	}
	n = aj + d<<3
	x = d
B:
	ak = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ak != 0 {
		goto C
	}
	al = x + 1
	if w != al {
		n = n + 8
		x = al
		goto B
	}
	f = h
	goto a
A:
	o = aj + d*12
	y = d
D:
	am = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if am != 0 {
		goto E
	}
	an = y + 1
	if w != an {
		o = o + 12
		y = an
		goto D
	}
	f = h
	goto a
C:
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	z = x
	A = ak
	B = aW
	goto i
E:
	aX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	z = y
	A = am
	B = aX
	goto i
F:
	aF = 0
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(D))) = ar
	G = 4
	as = c + 12
	at = c + 8
	au = c + G
	H = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	if H == 20193232 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if aY&536870912 != 0 {
		goto d
	}
	aZ = Fn2627(m, H, 20193232)
	a = m.M
	if aZ != 0 {
		goto d
	}
	aE = 0
G:
	if aE != 0 {
		C = C + 1
		D = D + G
		goto n
	}
	goto F
d:
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	I = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if I == 0 {
		goto H
	}
	J = 0
	if e < J {
		g = J
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a0 <= e {
		g = J
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	aw = I + 4
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ax = 2
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw+a2<<(uint(ax)%32)+e))))
	a3 = *(*int32)(unsafe.Add(a, uint32(int32(int64(av)+int64(int32(1)<<(uint(a1)%32)))+ay<<3+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw+ay<<(uint(ax)%32))))
	O = e
	P = a4
	Q = a3
j:
	*(*int32)(unsafe.Add(a, uint32(as))) = O + 1
	if at == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = Q
I:
	if au == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = P
J:
	g = 1
b:
	aE = g
	goto G
H:
	i = 0
	if e < i {
		g = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	K = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if K <= e {
		g = i
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	az = int32(int64(p)+int64(int32(1)<<(uint(a5)%32))) + 20
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	if a6 == 0 {
		goto K
	}
	q = az + e<<3
	L = e
L:
	aA = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aA != 0 {
		goto M
	}
	aB = L + 1
	if K != aB {
		q = q + 8
		L = aB
		goto L
	}
	g = i
	goto b
K:
	r = az + e*12
	N = e
N:
	aC = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aC != 0 {
		goto O
	}
	aD = N + 1
	if K != aD {
		r = r + 12
		N = aD
		goto N
	}
	g = i
	goto b
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	O = L
	P = aA
	Q = a7
	goto j
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	O = N
	P = aC
	Q = a8
	goto j
}
func Fn1648(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, e, q, r, c, s, t, i, f, j, k, b, u, v, l int32
	var n, g, h, o int32
	_, _ = t, v
	if !(1029 < uint32(l0+5)) {
		return l0<<4 + 20252432
	}
	if 2147483646 < uint32(l0+1073741823) {
		goto a
	}
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if e == p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))) = r + -1
	Fn2197(m, e)
	a = m.M
	f = e
c:
	j = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0 ^ j - j
	k = 8
	*(*int32)(unsafe.Add(a, uint32(f+k))) = int32(uint32(l0)>>30)&2 | k
	return f
a:
	b = Fn2372(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1132(m, u)
	a = m.M
	return 0
b:
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		t = Fn1132(m, s)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = i + 1
e:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	l = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20189268
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = n + 1
f:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = int32(uint32(l0)>>30)&2 | 16
	g = b + 12
	h = l0 ^ l - l
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = h & 1073741823
	o = int32(uint32(h) >> 30)
	if o != 0 {
		g = g + 4
		h = o
		goto g
	}
	return b
}
func Fn1670(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, e, q, r, c, s, t, i, f, j, k, b, u, v, l int32
	var n, g, h, o int32
	_, _ = t, v
	if !(1029 < uint32(l0+5)) {
		return l0<<4 + 20252432
	}
	if 2147483646 < uint32(l0+1073741823) {
		goto a
	}
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if e == p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))) = r + -1
	Fn2197(m, e)
	a = m.M
	f = e
c:
	j = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0 ^ j - j
	k = 8
	*(*int32)(unsafe.Add(a, uint32(f+k))) = int32(uint32(l0)>>30)&2 | k
	return f
a:
	b = Fn2372(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1132(m, u)
	a = m.M
	return 0
b:
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		t = Fn1132(m, s)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = i + 1
e:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	l = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20189268
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = n + 1
f:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = int32(uint32(l0)>>30)&2 | 16
	g = b + 12
	h = l0 ^ l - l
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = h & 1073741823
	o = int32(uint32(h) >> 30)
	if o != 0 {
		g = g + 4
		h = o
		goto g
	}
	return b
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, E, F, G, H, l, c, d, n, I, o, J, e, p, f, q int32
	var r, s, h, i, t, K, L, u, v, w, g, x, b, y, z, A int32
	var B, C, D, j int32
	k = 20199428
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&1 == 0 {
		j = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&1 == 0 {
		j = k
		goto a
	}
	if l0 != l1 {
		goto d
	}
	b = 0
b:
	switch l2 {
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
	}
	if b < 0 {
		goto j
	}
	A = 20150632
k:
	return A
a:
	return j
d:
	l = 8
	c = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	if !(15 < uint32(c|d)) {
		n = 12
		I = *(*int32)(unsafe.Add(a, uint32(l1+n)))
		o = 3
		J = *(*int32)(unsafe.Add(a, uint32(l0+n)))
		b = I*(c&o+-1) + J*(1-d&o)
		goto b
	}
	e = 3
	p = d & e
	f = int32(uint32(d) >> (uint(e) % 32))
	q = (c&e+-1)*int32(uint32(c)>>(uint(e)%32)) + (1-p)*f
	if q != 0 {
		b = q
		goto b
	}
	r = 0
	if f == r {
		g = r
		goto c
	}
	s = f<<2 + 8
	h = l0 + s
	i = l1 + s
	t = f + 1
l:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	u = K - L
	if u != 0 {
		g = u
		goto c
	}
	v = -4
	w = t + -1
	if 2 <= w {
		h = h + v
		i = i + v
		t = w
		goto l
	}
	g = 0
c:
	if p == 2 {
		goto m
	}
	x = g
n:
	b = x
	goto b
m:
	x = 0 - g
	goto n
i:
	if -1 < b {
		goto o
	}
	D = 20150632
p:
	j = D
	goto a
e:
	if b < 1 {
		goto q
	}
	C = 20150632
r:
	return C
h:
	if 0 < b {
		goto s
	}
	B = 20150632
t:
	return B
g:
	if b != 0 {
		goto u
	}
	z = 20150632
v:
	return z
f:
	if b != 0 {
		goto w
	}
	y = 20150616
x:
	return y
w:
	y = 20150632
	goto x
u:
	z = 20150616
	goto v
j:
	A = 20150616
	goto k
s:
	B = 20150616
	goto t
q:
	C = 20150616
	goto r
o:
	D = 20150616
	goto p
}
func Fn1724(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, e, q, r, c, s, t, i, f, j, k, b, u, v, l int32
	var n, g, h, o int32
	_, _ = t, v
	if !(1029 < uint32(l0+5)) {
		return l0<<4 + 20252432
	}
	if 2147483646 < uint32(l0+1073741823) {
		goto a
	}
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if e == p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))) = r + -1
	Fn2197(m, e)
	a = m.M
	f = e
c:
	j = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0 ^ j - j
	k = 8
	*(*int32)(unsafe.Add(a, uint32(f+k))) = int32(uint32(l0)>>30)&2 | k
	return f
a:
	b = Fn2372(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1132(m, u)
	a = m.M
	return 0
b:
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		t = Fn1132(m, s)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = i + 1
e:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	l = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20189268
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = n + 1
f:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = int32(uint32(l0)>>30)&2 | 16
	g = b + 12
	h = l0 ^ l - l
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = h & 1073741823
	o = int32(uint32(h) >> 30)
	if o != 0 {
		g = g + 4
		h = o
		goto g
	}
	return b
}
func Fn1792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, L, o, p, N, O, q, b, P, r, Q, R, s, e, t int32
	var u, f, v, g, h, w, x, y, i, z, S, A, j, k, B, T int32
	var C, D, U, E, F, G, H, I, l, J, n, V, W, X, d int32
	_ = U
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if L != 20225472 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if o != -1 {
		n = o
		goto d
	}
g:
	p = Fn2165(m, l1)
	a = m.M
	if p != -1 {
		n = p
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	q = O + 88
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if P == r {
		goto h
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	s = R + 88
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	if e == Q {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		goto e
	}
	Fn2144(m, l1)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		d = -1
		goto b
	}
	l = -1
	J = I + l
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	if J != 0 {
		d = l
		goto b
	}
	Fn2144(m, l2)
	a = m.M
	d = l
b:
	m.G0 = c + 16
	return d
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if V != 20193444 {
		goto i
	}
	W = Fn1805(m, l0, l1, n, l2)
	a = m.M
	d = W
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 20193232 {
		goto j
	}
	C = 17036955
	D = r
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	U = Fn4103(m, D, C, c)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
j:
	v = 20193232
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto l
	}
	h = f
m:
	if h != v {
		goto n
	}
	k = 1
f:
	if k != 0 {
		goto o
	}
	B = 17036996
p:
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	C = B
	D = T
	goto k
c:
	k = j
	goto f
l:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if y < 1 {
		j = x
		goto c
	}
	i = g + 16
	z = y
q:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == v {
		goto r
	}
	A = z + -1
	if A == 0 {
		j = x
		goto c
	}
	i = i + 4
	z = A
	goto q
s:
	j = 0
	goto c
n:
	w = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if w != 0 {
		h = w
		goto m
	}
	goto s
r:
	k = 1
	goto f
o:
	B = 17036955
	goto p
i:
	X = Fn1806(m, l0, l1, n, l2)
	a = m.M
	d = X
	goto b
}
func Fn2070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, d, e, T, f, g, U, r, s, V, p, t, l, u, v int32
	var h, w, x, y, z, A, i, j, W, X, q, B, n, C, D, k int32
	var E, F, G, H, I, J, Y, b, Z, o, aa, ab, ac, ad, ae, K int32
	var af, L, ag, ah, N, ai, O, P, aj, ak, Q, al, c int32
	_, _ = ae, ai
	R = 0
	S = m.G0
	d = S - 32
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if l3 == R {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if T == 0 {
		goto g
	}
	f = Fn2157(m, l0)
	a = m.M
	if f != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = d + 32
	return c
g:
	A = l2 & 2147483647
	if A == 0 {
		goto i
	}
	i = Fn2157(m, l0)
	a = m.M
	if i != 0 {
		goto j
	}
	c = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	g = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	r = 16
	s = d + r
	V = m.G0
	p = V - r
	m.G0 = p
	t = e + 88
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = s
	if l == g {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	h = Fn3064(m, 16806899, s)
	a = m.M
	if h == 0 {
		goto c
	}
	Fn4107(m, e, U, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	m.G0 = p + 16
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = g
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		c = g
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = g
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(e+788)))
	if uint32(I) <= uint32(d) {
		goto d
	}
	if uint32(d) < uint32(I+-16384) {
		goto d
	}
	J = 16799795
	Y = m.G0
	b = Y - 112
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if uint32(b) < uint32(Z) {
		goto k
	}
	o = e + 44
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa != 0 {
		L = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ab = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	ac = base.I32_div_s(ab-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[16]))
	ae = Fn4108(m, e, ad, 16857192, b+16)
	a = m.M
	K = -1
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = af + K
	L = K
l:
	m.G0 = b + 112
	if L == 0 {
		goto d
	}
	c = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	j = 0
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	X = m.G0
	q = X - 16
	m.G0 = q
	B = e + 88
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	if n == j {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	k = Fn3064(m, 17029776, d)
	a = m.M
	if k == 0 {
		goto f
	}
	Fn4107(m, e, W, k)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	m.G0 = q + 16
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		c = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		c = j
		goto a
	}
	Fn2144(m, i)
	a = m.M
	c = j
	goto a
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if P != 0 {
		goto m
	}
	c = 0
	goto a
k:
	ag = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	ah = base.I32_div_s(ag-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	N = b + 32
	ai = Fn12657(m, N, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	if aj&32 != 0 {
		Q = 0
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Q = ak
n:
	al = m.T0[P].(func(*base.Module, int32, int32) int32)(m, Q, 0)
	a = m.M
	c = al
	goto a
}
func Fn2104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, d, p, e, f, q, r, s, g, t, K, u, h, i, L int32
	var N, v, w, x, O, j, P, Q, y, z, A, k, B, C, R, S int32
	var l, T, D, U, V, E, W, F, X, n, G, Y, Z, aa, ab, ac int32
	var H, o, ad, ae, c int32
	var I int64
	_, _, _, _ = N, Q, Z, aa
	J = m.G0
	b = J - 128
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto e
	}
	p = 20198044
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto g
	}
	f = d
h:
	if f != p {
		goto i
	}
	i = 1
f:
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = Fn4103(m, L, 16977124, b+32)
	a = m.M
b:
	c = -1
a:
	m.G0 = b + 128
	return c
e:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if w < v {
		goto c
	}
	x = l0 + 12
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O != 0 {
		goto c
	}
	j = Fn2362(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	if j != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = Fn1132(m, P)
	a = m.M
	goto b
d:
	i = h
	goto f
g:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if s < 1 {
		h = r
		goto d
	}
	g = e + 16
	t = s
k:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K == p {
		goto l
	}
	u = t + -1
	if u == 0 {
		h = r
		goto d
	}
	g = g + 4
	t = u
	goto k
m:
	h = 0
	goto d
i:
	q = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if q != 0 {
		f = q
		goto h
	}
	goto m
l:
	i = 1
	goto f
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if z == 0 {
		c = v
		goto a
	}
	A = 1
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+108))) = k
	*(*int32)(unsafe.Add(a, uint32(b+100))) = A
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	B = b + 44
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	*(*int32)(unsafe.Add(a, uint32(b+40))) = B
	*(*uint8)(unsafe.Add(a, uint32(b+104))) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(b+112))) = uint16(k)
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b+84))) = I
	*(*int64)(unsafe.Add(a, uint32(b+92))) = I
	C = b + 105
	R = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	S = R&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(S)
	l = 0
	T = Fn4953(m, b+40)
	a = m.M
	if T == l {
		c = l
		goto a
	}
n:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	if D == 85 {
		goto o
	}
	if D == 65535 {
		goto b
	}
p:
	ae = Fn4953(m, b+40)
	a = m.M
	if ae != 0 {
		goto n
	}
	c = l
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if y == 0 {
		goto c
	}
	base.MemoryFill(m, j, int32(0), y)
	goto c
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if F == E {
		n = E
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(F+4)))
	n = X
q:
	if V == 0 {
		goto r
	}
	G = -1
	if n != 0 {
		c = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = Fn4103(m, Y, 16878535, b+16)
	a = m.M
	c = G
	goto a
r:
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = m.G0
	H = 16
	o = ac - H
	m.G0 = o
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	Fn4134(m, ad, ab, 16879027, b)
	a = m.M
	m.G0 = o + H
	goto b
	goto b
}
func Fn2151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, r, c, g, h, j, s, G, H, I, J, K, L, k, d int32
	var t, u, N, b, O, i, P, Q, R, S, T, v, U, w, V, W int32
	var x, X, Y, Z, aa, ab, l, ac, ad, n, ae, af, y, o, ag, ah int32
	var ai, e, p, aj, ak, al, z, A, B, am, an, ao, C, q, D, ap int32
	var aq, ar, as, at, au, f int32
	_, _, _, _, _ = T, X, ac, ag, aq
	E = 0
	F = m.G0
	r = 16
	c = F - r
	m.G0 = c
	g = -1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	j = h + 12
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s&r == E {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = G & -17
	Fn4219(m, h)
	a = m.M
l:
	if s&8 == 0 {
		goto c
	}
	H = Fn4282(m, h)
	a = m.M
	if 0 <= H {
		goto c
	}
	k = -1
d:
	if k != 0 {
		f = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(d+788)))
	if uint32(t) <= uint32(c) {
		goto e
	}
	if uint32(c) < uint32(t+-16384) {
		goto e
	}
	u = 16799826
	N = m.G0
	b = N - 112
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if uint32(b) < uint32(O) {
		goto m
	}
	i = d + 44
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P != 0 {
		w = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	R = base.I32_div_s(Q-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	T = Fn4108(m, d, S, 16857192, b+16)
	a = m.M
	v = -1
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + v
	w = v
n:
	m.G0 = b + 112
	if w != 0 {
		f = g
		goto a
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if Y < 0 {
		goto o
	}
	Z = Fn12614(m, l1)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa & -49
	if Z == 0 {
		goto f
	}
	Fn12615(m, l1)
	a = m.M
p:
	if l0 != 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, l)
	a = m.M
	ac = Fn12646(m, 16998195, 5, 1, l1)
	a = m.M
	if l != 0 {
		goto r
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return f
c:
	I = *(*int32)(unsafe.Add(a, uint32(h+8)))
	J = Fn4829(m)
	a = m.M
	if J == 0 {
		goto g
	}
	K = Fn4809(m)
	a = m.M
	if I != K {
		goto g
	}
	L = Fn6924(m, h)
	a = m.M
	if !(0 <= L) {
		k = -1
		goto d
	}
g:
	k = 0
	goto d
m:
	V = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	W = base.I32_div_s(V-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	x = b + 32
	X = Fn12657(m, x, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto p
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab & -49
	goto f
h:
	D = 0
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	aq = Fn4139(m, ap, D, D)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if ar < 0 {
		goto s
	}
	as = Fn12614(m, l1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at & -49
	if as == 0 {
		goto i
	}
	Fn12615(m, l1)
	a = m.M
t:
	f = g
	goto a
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if -1 < am {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = an
j:
	if int32(uint32(q)>>5)&1 != 0 {
		goto h
	}
	f = 0
	goto a
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ad {
		goto v
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = m.G0
	y = 16
	o = af - y
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	ag = Fn12717(m, l1, 16997898, c)
	a = m.M
	m.G0 = o + y
	if n != 0 {
		goto w
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto b
r:
	Fn4781(m, l)
	a = m.M
	goto x
v:
	if l2&1 == 0 {
		goto y
	}
	ah = Fn2152(m, l0)
	a = m.M
	e = ah
z:
	if e == 0 {
		f = g
		goto a
	}
	p = Fn3114(m, e, c+12)
	a = m.M
	if p != 0 {
		goto A
	}
	z = 1
B:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto k
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	if p == 0 {
		f = g
		goto a
	}
	if z == 0 {
		goto h
	}
	goto b
w:
	Fn4781(m, n)
	a = m.M
	goto b
y:
	ai = Fn2153(m, l0)
	a = m.M
	e = ai
	goto z
A:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = Fn12646(m, p, 1, aj, l1)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = base.B2i32(ak == al)
	goto B
u:
	ao = Fn12614(m, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		q = C
		goto j
	}
	Fn12615(m, l1)
	a = m.M
	q = C
	goto j
i:
	goto t
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au & -49
	goto i
}
func Fn2271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, bh, b, bi, k, I, g, h, l, n, J, i, bj, o, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, K, L int32
	var N, O, P, Q, R, S, p, q, r, s, T, U, V, W, X, Y int32
	var c, Z, aa, d, ab, ac, ad, ae, af, ag, ah, e, ai, aj, f, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, t, u, v, aC, aD, aE, aF, aG, aH, aI, aJ, w, x, y, aK int32
	var aL, aM, aN, aO, aP, aQ, z, A, B, aR, aS, aT, aU, aV, aW, C int32
	var D, E, aX, aY, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var aZ, a0, a1, a2, a3, a4, bM, a5, a6, a7, a8, a9, ba, bN, bb, bO int32
	var F, bc, G, H, bd, be, bf, bP, bg, bQ, bR int32
	_ = bP
	j = 0
	bh = m.G0
	b = bh - 32
	m.G0 = b
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bi)
	k = *(*int32)(unsafe.Add(a, uint32(l1+452)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	if l0 == j {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == 0 {
		goto f
	}
	if l < 1 {
		goto g
	}
	n = l + -1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	G = n + 1
	H = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	bd = Fn2237(m, b+8)
	a = m.M
	if bd == 0 {
		goto i
	}
	be = bd
j:
	bf = 0
	bP = Fn2308(m, be, l0, bf, bf, l1)
	a = m.M
	bg = Fn2237(m, b+8)
	a = m.M
	if bg != 0 {
		be = bg
		goto j
	}
i:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if bQ != 1 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bR+12))) = 0
k:
	m.G0 = b + 32
	return
a:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	G = bc
	H = g
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	G = F + h
	H = g
	goto b
f:
	if uint32(I) <= uint32(g) {
		goto a
	}
	if h == 0 {
		goto a
	}
	J = l0 + 28
	i = l0 + 156
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	o = bj
l:
	if 0 < o {
		a7 = o
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bk
	L = bl
	N = bm
	O = bn
	P = bo
	Q = bp
	R = bq
	S = br
	p = bs
	q = bt
	r = bu
	s = bv
	T = bw
	U = bx
	V = by
	W = bz
	X = -2
n:
	Y = T + p
	c = 16
	Z = base.I32_rotl(K^Y, c)
	aa = Z + P
	d = 12
	ab = base.I32_rotl(aa^p, d)
	ac = ab + Y
	ad = W + s
	ae = base.I32_rotl(O^ad, c)
	af = ae + S
	ag = base.I32_rotl(af^s, d)
	ah = ag + ad
	e = 8
	ai = base.I32_rotl(ah^ae, e)
	aj = ai + af
	f = 7
	ak = base.I32_rotl(aj^ag, f)
	al = ac + ak
	am = U + q
	an = base.I32_rotl(L^am, c)
	ao = an + Q
	ap = base.I32_rotl(ao^q, d)
	aq = ap + am
	ar = base.I32_rotl(aq^an, e)
	as = base.I32_rotl(al^ar, c)
	at = V + r
	au = base.I32_rotl(N^at, c)
	av = au + R
	aw = base.I32_rotl(av^r, d)
	ax = aw + at
	ay = base.I32_rotl(ax^au, e)
	az = ay + av
	aA = as + az
	aB = base.I32_rotl(aA^ak, d)
	t = aB + al
	u = base.I32_rotl(t^as, e)
	v = u + aA
	aC = base.I32_rotl(v^aB, f)
	aD = base.I32_rotl(ac^Z, e)
	aE = aD + aa
	aF = base.I32_rotl(aE^ab, f)
	aG = aF + aq
	aH = base.I32_rotl(aG^ay, c)
	aI = aH + aj
	aJ = base.I32_rotl(aI^aF, d)
	w = aJ + aG
	x = base.I32_rotl(w^aH, e)
	y = x + aI
	aK = base.I32_rotl(y^aJ, f)
	aL = ar + ao
	aM = base.I32_rotl(aL^ap, f)
	aN = aM + ax
	aO = base.I32_rotl(aN^ai, c)
	aP = aE + aO
	aQ = base.I32_rotl(aP^aM, d)
	z = aQ + aN
	A = base.I32_rotl(z^aO, e)
	B = A + aP
	aR = base.I32_rotl(B^aQ, f)
	aS = base.I32_rotl(az^aw, f)
	aT = aS + ah
	aU = base.I32_rotl(aD^aT, c)
	aV = aU + aL
	aW = base.I32_rotl(aV^aS, d)
	C = aW + aT
	D = base.I32_rotl(C^aU, e)
	E = D + aV
	aX = base.I32_rotl(E^aW, f)
	aY = X + 2
	if uint32(aY) < 18 {
		K = D
		L = u
		N = x
		O = A
		P = B
		Q = E
		R = v
		S = y
		p = aK
		q = aR
		r = aX
		s = aC
		T = t
		U = w
		V = z
		W = C
		X = aY
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = bA + C
	bB = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = bB + z
	bC = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = bC + w
	bD = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = bD + t
	bE = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = bE + aC
	bF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = bF + aX
	bG = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = bG + aR
	bH = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = bH + aK
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = bI + y
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = bJ + v
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
	bK = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	*(*int32)(unsafe.Add(a, uint32(l0+132))) = bK + E
	bL = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = bL + B
	aZ = l0 + 76
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1
	*(*int32)(unsafe.Add(a, uint32(l0+140))) = a0 + A
	a2 = l0 + 80
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = a3 + x
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = a4 + u
	bM = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = bM + D
	if a1 != 0 {
		goto d
	}
	a5 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a5
	if a5 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = a4 + 1
d:
	a6 = 16
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	a7 = a6
m:
	a8 = l0 + 92 + (16-a7)<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if a9 == ba {
		o = bb
		goto l
	}
	bO = base.I32_rem_u_s(a9, h)
	F = bO
	goto c
e:
	if uint32(I) <= uint32(g) {
		goto a
	}
	if h != 0 {
		F = j
		goto c
	}
	goto a
g:
	n = 132
	goto h
}
func Fn2575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, o, c, J, K, L, N, O, e, f, P, Q, R, i, S int32
	var T, p, q, d, r, s, j, U, t, k, b, u, v, g, w, x int32
	var h, V, W, l, y, z, A, B, C, D, n, E, X, F, Y, G int32
	_, _ = H, L
	if l1 == 0 {
		return 20309452
	}
	if -1 < l1 {
		goto e
	}
	H = 0
	I = m.G0
	o = 16
	c = I - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16960884
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = Fn4108(m, J, K, 16879944, c)
	a = m.M
	m.G0 = c + o
a:
	G = 0
f:
	return G
b:
	u = 0
	v = l1
	g = u
	w = u
g:
	x = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if w&x != 0 {
		l = x
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(h+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+85))))
	l = int32(uint32(W&64) >> 6)
h:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+g+16))) = h
	z = v + -1
	if z != 0 {
		v = z
		g = g + 4
		w = l
		goto g
	}
	if l == 0 {
		G = b
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	n = b + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	E = b + -4
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | X&3
	F = A + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	b = k
	goto b
e:
	if 20 < uint32(l1) {
		goto j
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	e = O + l1<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if f == N {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = Q + -1
	Fn2197(m, f)
	a = m.M
	k = f
	goto c
k:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn1132(m, U)
	a = m.M
	if t != 0 {
		b = t
		goto b
	}
	goto a
d:
	R = 20216096
	if -1 < l1 {
		goto l
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	j = 0
m:
	if j != 0 {
		k = j
		goto c
	}
	goto a
j:
	if 536870907 < uint32(l1) {
		goto k
	}
	goto d
l:
	i = 0
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	p = 3
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	d = Fn4221(m, (S+T*l1+p)&-4, (int32(uint32(q)>>14)&1+base.B2i32(q&24 != i))<<(uint(p)%32))
	a = m.M
	if d == i {
		s = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = R
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = r + 1
o:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l1
	s = d
n:
	j = s
	goto m
}
func Fn2650(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, f, n, c, e, g, h, o, p, q, r, s, i, t, u int32
	var v, w, j, x, y, z, A, k, B, C, D, E, d int32
	_, _, _, _ = s, w, A, E
	l = m.G0
	b = l - 64
	m.G0 = b
	f = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	if n != 135 {
		d = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if g <= c {
		goto b
	}
	h = 12
	o = *(*int32)(unsafe.Add(a, uint32(e+h)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn4103(m, r, 17033386, b+48)
	a = m.M
	d = q
a:
	m.G0 = b + 64
	return d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if !(i+4 <= c) {
		t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		w = Fn4103(m, v, 17034349, b)
		a = m.M
		d = u
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	if !(j+4 <= c) {
		x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[8]))
		A = Fn4103(m, z, 17034421, b+16)
		a = m.M
		d = y
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if k+4 <= c {
		d = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = Fn4103(m, D, 17034489, b+32)
	a = m.M
	d = C
	goto a
}
func Fn2775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, t, u, c, n, o, p, I, J, v, K, q, j, w, e int32
	var f, L, N, h, x, r, O, P, Q, R, S, g, T, U, V, W int32
	var s, y, z, A, i, k, B, d, C, D, X, Y, Z, aa, ab, ac int32
	var ad, E, F, ae, G, af, ag, ah, ai, aj, l int32
	_, _, _ = R, ad, ai
	H = m.G0
	b = H - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if u == 0 {
		goto j
	}
	n = t
	p = u
	c = n
	o = p
k:
	I = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if I == 0 {
		goto l
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if J&2 == 0 {
		goto m
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if v != 0 {
		n = o
		p = v
		c = n
		o = p
		goto k
	}
j:
	K = Fn1899(m, l0, l1)
	a = m.M
	l = K
c:
	m.G0 = b + 32
	return l
m:
	q = 20277904
	j = b + 28
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(c+192)))
	f = w + (e^2534738)&4095*12
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if L != e {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if N != q {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if h != 0 {
		goto n
	}
	r = 1
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = r
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 1 {
		goto g
	}
	if i&1 == 0 {
		goto o
	}
	k = i & -2
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
	d = k
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+140)))
	if Y != 0 {
		goto p
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = Fn4103(m, ac, 16808661, b)
	a = m.M
	l = ab
	goto c
d:
	if e != 0 {
		g = e
		goto b
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+206))))
	if 999 < uint32(O) {
		g = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[30]))
	if P != 20225472 {
		g = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	if 100 < Q {
		g = e
		goto b
	}
	R = Fn2617(m, w, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c+192)))
	g = S
b:
	T = Fn2632(m, c, q, j)
	a = m.M
	if -1 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto f
n:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(x < 1073741824) {
		r = h | 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	r = h
	goto e
q:
	if g == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if U != 20225472 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if 100 < V {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = W & -2
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = q
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, s)
	a = m.M
a:
	goto f
p:
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+E)))
	G = *(*int32)(unsafe.Add(a, uint32(ae+136)))
	if G != 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = Fn4103(m, ah, 16808661, b+16)
	a = m.M
	l = ag
	goto c
o:
	if i == 0 {
		goto g
	}
	d = i
	goto h
s:
	aj = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, F)
	a = m.M
	l = aj
	goto c
}
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b, y, z, c, r, s, t, Q, R, A, S, l, B, T, U int32
	var V, W, X, Y, Z, u, aa, C, n, i, D, E, e, v, o, F int32
	var f, g, ab, ac, j, G, w, ad, ae, af, ag, ah, h, ai, aj, ak int32
	var al, x, H, I, J, k, p, K, d, L, N, am, an, ao, ap, aq int32
	var ar, as, O, at, au, av, aw, ax, q int32
	_, _, _, _ = W, ag, ar, aw
	P = m.G0
	b = P - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+128)))
	if z == 0 {
		goto l
	}
	r = y
	t = z
	c = r
	s = t
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if Q == 0 {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if R&2 == 0 {
		goto o
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if A != 0 {
		r = s
		t = A
		c = r
		s = t
		goto m
	}
l:
	S = m.G0
	l = S - 16
	m.G0 = l
	if l1 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if T&32 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(B+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	W = Fn4103(m, V, 17045038, l)
	a = m.M
	e = -1
a:
	m.G0 = l + 16
	q = e
d:
	m.G0 = b + 32
	return q
o:
	v = 20277904
	o = b + 28
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(c+192)))
	g = F + (f^2534738)&4095*12
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if ab != f {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if ac != v {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	if j != 0 {
		goto p
	}
	w = 1
g:
	*(*int32)(unsafe.Add(a, uint32(o))) = w
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 1 {
		goto i
	}
	if k&1 == 0 {
		goto q
	}
	p = k & -2
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		d = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
	d = p
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+140)))
	if an != 0 {
		goto r
	}
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = Fn4103(m, aq, 16808661, b)
	a = m.M
	q = -1
	goto d
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+84))))
	if Y&16 != 0 {
		Z = Fn1905(m, l0, l1)
		a = m.M
		e = Z
		goto a
	}
	u = Fn2176(m, l0)
	a = m.M
	if u == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, aa, 16964355)
		a = m.M
		e = -1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + 1
s:
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	i = 0
	if n == i {
		e = i
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		e = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		e = i
		goto a
	}
	Fn2144(m, n)
	a = m.M
	e = i
	goto a
f:
	if f != 0 {
		h = f
		goto c
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+206))))
	if 999 < uint32(ad) {
		h = f
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	if ae != 20225472 {
		h = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[31]))
	if 100 < af {
		h = f
		goto c
	}
	ag = Fn2617(m, F, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c+192)))
	h = ah
c:
	ai = Fn2632(m, c, v, o)
	a = m.M
	if -1 < ai {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto h
p:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(G < 1073741824) {
		w = j | 1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	w = j
	goto g
t:
	if h == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[30]))
	if aj != 20225472 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[31]))
	if 100 < ak {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = al & -2
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = H + 1
u:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = v
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	if J != 0 {
		goto b
	}
	Fn2144(m, x)
	a = m.M
b:
	goto h
r:
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	O = *(*int32)(unsafe.Add(a, uint32(as+140)))
	if O != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = Fn4103(m, av, 16808661, b+16)
	a = m.M
	q = -1
	goto d
q:
	if k == 0 {
		goto i
	}
	d = k
	goto j
v:
	ax = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
	a = m.M
	q = ax
	goto d
}
func Fn2937(m *base.Module, l0 int32) {
	a := m.M
	var h, i, f, A, j, k, l, n, o, B, C, p, D, E, g, b int32
	var q, r, c, s, t, d, u, v, e, w, x, F, G, y, z int32
	h = 0
	i = -4
	f = l0 + i
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	j = A & i
	k = l0 + -8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	n = 4
	o = l + n
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B&3 | j
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	p = C + 3824
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + -1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E & 1
	g = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == h {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = r
			if r != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
	} else {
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
	}
	Fn1907(m, l0)
	a = m.M
	Fn3367(m, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+160)))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
	} else {
		z = y + -1
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		if z != 0 {
		} else {
			Fn2144(m, g)
			a = m.M
		}
	}
	return
}
func Fn2947(m *base.Module, l0 int32) {
	a := m.M
	var h, i, f, A, j, k, l, n, o, B, C, p, D, E, g, b int32
	var q, r, c, s, t, d, u, v, e, w, x, F, G, y, z int32
	h = 0
	i = -4
	f = l0 + i
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	j = A & i
	k = l0 + -8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	n = 4
	o = l + n
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B&3 | j
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	p = C + 3824
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + -1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E & 1
	g = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == h {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = r
			if r != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
	} else {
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
	}
	Fn1907(m, l0)
	a = m.M
	Fn3367(m, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+160)))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
	} else {
		z = y + -1
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		if z != 0 {
		} else {
			Fn2144(m, g)
			a = m.M
		}
	}
	return
}
func Fn3357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn2167(m, b, c)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn2159(m, b, c, l2)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn531(m, b, c)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 4)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn532(m, b, c)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 12)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17051453
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, G, H, o, j, p, b, q, g, k, r, I, s, t int32
	var u, l, v, c, J, w, d, x, K, y, z, A, L, B, N, O int32
	var P, Q, R, h, C, D, E, F, e int32
	_ = R
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	J = m.G0
	w = 16
	d = J - w
	m.G0 = d
	x = Fn524(m, b, c, w)
	a = m.M
	if x != 20199428 {
		h = x
		goto n
	}
	K = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = z
	if z != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	A = 4
	L = *(*int32)(unsafe.Add(a, uint32(c+A)))
	B = 12
	N = *(*int32)(unsafe.Add(a, uint32(L+B)))
	O = *(*int32)(unsafe.Add(a, uint32(b+A)))
	P = *(*int32)(unsafe.Add(a, uint32(O+B)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17039941
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	R = Fn4103(m, Q, 17045799, d)
	a = m.M
	h = K
n:
	m.G0 = d + 16
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		e = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	return G
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, I, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 44)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16999290
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 48)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16999051
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 52)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17051450
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 56)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16967171
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 60)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16781250
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn551(m, b, c)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 80, 4, 16999271)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn552(m, b, c)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 88, 12, 16999284)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 96, 44, 16999263)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 100, 48, 16999256)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 104, 52, 16999281)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 108, 56, 16999250)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 112, 60, 16999213)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 116)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 120)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17003707
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 124, 116, 16999267)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 128, 120, 16999268)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20228640 {
		goto j
	}
	if n != 20228852 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto b
	}
	if uint32(i) < 1073741824 {
		j = f
		p = i
		goto c
	}
	b = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20228640 {
		goto l
	}
	if q != 20228852 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1 {
		goto e
	}
	if uint32(k) < 1073741824 {
		l = g
		v = k
		goto f
	}
	c = g
g:
	I = m.G0
	d = I - 16
	m.G0 = d
	w = Fn524(m, b, c, 136)
	a = m.M
	if w != 20199428 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16994487
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = Fn4103(m, P, 17045799, d)
	a = m.M
	h = J
n:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = h
a:
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	b = j
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto d
	}
	j = l0
	p = o
	goto c
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, G, 16804332)
	a = m.M
	return F
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	c = l
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		c = l1
		goto g
	}
	l = l1
	v = u
	goto f
e:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, H, 16804332)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= s {
		e = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn541(m, b, c, 140, 136, 16999253)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20228640 {
		goto i
	}
	if l != 20228852 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 1 {
		goto b
	}
	if uint32(g) < 1073741824 {
		h = e
		o = g
		goto c
	}
	b = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20228640 {
		goto k
	}
	if p != 20228852 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 20198636 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i < 1 {
		goto e
	}
	if uint32(i) < 1073741824 {
		j = f
		u = i
		goto f
	}
	c = f
g:
	k = Fn504(m, b, c)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		d = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	b = h
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = l0
		goto d
	}
	h = l0
	o = n
	goto c
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, A, 16804332)
	a = m.M
	return z
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= t {
		c = l1
		goto g
	}
	j = l1
	u = t
	goto f
e:
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, B, 16804332)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= r {
		d = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn3567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, f, t, g, u, h, v, i, w, j, x, k, y, l, z int32
	var n, A, o, B, p, C, q, D, r, E, b, d, c int32
	switch l1 + -1 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s < 1073741824 {
		b = e
		d = s
		goto a
	}
	c = e
b:
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	c = b
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= E {
		c = r
		goto b
	}
	b = r
	d = E
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D < 1073741824 {
		b = q
		d = D
		goto a
	}
	c = q
	goto b
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C < 1073741824 {
		b = p
		d = C
		goto a
	}
	c = p
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B < 1073741824 {
		b = o
		d = B
		goto a
	}
	c = o
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A < 1073741824 {
		b = n
		d = A
		goto a
	}
	c = n
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0+276)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z < 1073741824 {
		b = l
		d = z
		goto a
	}
	c = l
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0+436)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y < 1073741824 {
		b = k
		d = y
		goto a
	}
	c = k
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x < 1073741824 {
		b = j
		d = x
		goto a
	}
	c = j
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0+140)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w < 1073741824 {
		b = i
		d = w
		goto a
	}
	c = i
	goto b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v < 1073741824 {
		b = h
		d = v
		goto a
	}
	c = h
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0+376)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u < 1073741824 {
		b = g
		d = u
		goto a
	}
	c = g
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+484)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t < 1073741824 {
		b = f
		d = t
		goto a
	}
	c = f
	goto b
}
func Fn3746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, b, d, q, Y, r, s, Z, n, t, h, u, v, f, w, x int32
	var y, z, A, aa, ab, ac, ad, B, C, ae, af, ag, D, E, c, ah int32
	var i, ai, j, F, G, H, aj, ak, o, I, k, J, K, g, L, N int32
	var O, P, Q, al, am, an, ao, R, e, ap, p, S, l, T, U, V int32
	var W int32
	_, _ = ab, am
	X = m.G0
	b = X - 32
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	d = Fn2157(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16880401
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	q = 0
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	r = 16
	s = b + r
	Z = m.G0
	n = Z - r
	m.G0 = n
	t = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	if h == q {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	f = Fn3064(m, 17050188, s)
	a = m.M
	if f == 0 {
		goto d
	}
	Fn4107(m, l0, Y, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	m.G0 = n + 16
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	if A == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[35]))
	ab = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, aa)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	m.T0[ad].(func(*base.Module, int32))(m, d)
	a = m.M
a:
	m.G0 = b + 32
	return
i:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if C != 0 {
		goto k
	}
	ae = Fn4118(m, 0, B)
	a = m.M
	D = ae
l:
	if D == 0 {
		goto a
	}
	E = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ah = m.G0
	i = ah - 16
	m.G0 = i
	ai = Fn2158(m, l2, 20292876, i+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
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
	m.G0 = i + 16
	if ai != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	H = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = m.G0
	o = ak - 16
	m.G0 = o
	I = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	if k == H {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	g = Fn3064(m, 16975499, b)
	a = m.M
	if g == 0 {
		goto g
	}
	Fn4107(m, l0, aj, g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	m.G0 = o + 16
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	if Q == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, _consts[35]))
	am = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, al)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+24)))
	m.T0[ao].(func(*base.Module, int32))(m, c)
	a = m.M
	goto a
k:
	af = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ag = Fn4118(m, af, B)
	a = m.M
	D = ag
	goto l
m:
	if c == 0 {
		goto b
	}
	R = l0 + 88
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	if e != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c
h:
	goto a
b:
	goto h
o:
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap == 0 {
		goto p
	}
	p = l0 + 88
	S = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	Fn1104(m, e, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	if l == S {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = c
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, v, w, Z, c, aa, x, y, q, ab, e, z, g, ac, f int32
	var A, r, d, ad, B, ae, C, af, D, E, ag, F, ah, h, G, ai int32
	var aj, i, ak, al, am, an, ao, H, I, ap, J, aq, ar, j, K, L int32
	var N, as, O, at, au, k, P, Q, av, R, aw, l, S, ax, ay, n int32
	var az, aA, aB, aC, aD, T, s, aE, o, aF, t, aG, U, u, V, p int32
	var aH, W, aI, X int32
	_, _, _, _, _ = ac, ai, ao, ax, aD
	Y = m.G0
	b = Y - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 20190240 {
		goto r
	}
	if v != 20193232 {
		goto i
	}
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 20190240 {
		goto s
	}
	if w != 20193232 {
		goto i
	}
s:
	Z = m.G0
	c = Z - 16
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aa != 20225472 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if x != -1 {
		q = x
		goto j
	}
t:
	y = Fn2165(m, l2)
	a = m.M
	if y != -1 {
		q = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
k:
	d = 0
c:
	m.G0 = c + 16
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ad != 1 {
		o = d
		goto a
	}
	B = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if C == B {
		D = B
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = af
u:
	if D != 0 {
		o = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if E != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
a:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = aF & -2
	if t == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aG != 20187136 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if U != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = b + 12
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if I == 20190240 {
		goto w
	}
	if I != 20193232 {
		goto x
	}
w:
	ap = Fn1799(m, l0, l2, H)
	a = m.M
	j = ap
d:
	if j < 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K != 0 {
		T = l0
		s = K
		goto m
	}
	L = b + 12
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N == 20190240 {
		goto y
	}
	if N != 20193232 {
		goto z
	}
y:
	as = Fn1799(m, l1, l2, L)
	a = m.M
	k = as
f:
	if k < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P != 0 {
		T = l1
		s = P
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q != 0 {
		goto A
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ab = Fn1781(m, l0, l2, q, c+8)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto B
	}
	g = 1
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	switch ab + 3 {
	case 0:
		d = 0
		goto c
	default:
	case 2:
		goto C
	}
	if g != 1 {
		d = l0
		goto c
	}
C:
	ac = Fn1781(m, l1, l2, q, c+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto k
B:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(z < 1073741824) {
		g = e | 1
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	g = e
	goto n
D:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A < 1073741824 {
		goto E
	}
	r = f | 1
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	if r != 1 {
		d = l1
		goto c
	}
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	r = f
	goto F
v:
	ag = 0
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	ah = m.G0
	h = ah - 16
	m.G0 = h
	if l2 == ag {
		goto g
	}
	G = Fn3115(m, l2)
	a = m.M
	if G == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	ai = Fn4108(m, E, F, 16951995, h)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[36]))
	if F != aj {
		goto g
	}
	i = Fn4125(m)
	a = m.M
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[36]))
	am = Fn4118(m, i, al)
	a = m.M
	if am == ak {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if an != 0 {
		goto o
	}
	ao = Fn2171(m, i, 20294932, l2)
	a = m.M
o:
	Fn4105(m, i)
	a = m.M
g:
	m.G0 = h + 16
	o = d
	goto a
m:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(1073741823 < aE) | s
	o = T
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
x:
	J = Fn504(m, l0, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	if J != 0 {
		j = 1
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[37]))
	ar = Fn4122(m, aq)
	a = m.M
	if ar == 0 {
		j = -1
		goto d
	}
	Fn4127(m)
	a = m.M
	j = 0
	goto d
z:
	O = Fn504(m, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	if O != 0 {
		k = 1
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[37]))
	au = Fn4122(m, at)
	a = m.M
	if au == 0 {
		k = -1
		goto f
	}
	Fn4127(m)
	a = m.M
	k = 0
	goto f
A:
	av = 0
	R = *(*int32)(unsafe.Add(a, _consts[36]))
	aw = m.G0
	l = aw - 16
	m.G0 = l
	if l2 == av {
		goto h
	}
	S = Fn3115(m, l2)
	a = m.M
	if S == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	ax = Fn4108(m, Q, R, 16951995, l)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[36]))
	if R != ay {
		goto h
	}
	n = Fn4125(m)
	a = m.M
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[36]))
	aB = Fn4118(m, n, aA)
	a = m.M
	if aB == az {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n+36)))
	if aC != 0 {
		goto p
	}
	aD = Fn2171(m, n, 20294932, l2)
	a = m.M
p:
	Fn4105(m, n)
	a = m.M
h:
	m.G0 = l + 16
	goto e
l:
	u = Fn1550(m, U, t, l2, o)
	a = m.M
	V = 1
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p&V != 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	W = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto q
	}
	Fn2144(m, p)
	a = m.M
q:
	if u == 0 {
		X = V
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	X = base.B2i32(1073741823 < aI) | u
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	goto b
	goto l
}
func Fn4021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, A, n, o int64
	var B, b, p, g, q, C, d, h, D, E, F, G, r, s, H, e int32
	var t, I, J, K, L, u, N, O, P, Q, i, R, S, v, w, x int32
	var f, y, j, z, c int32
	_, _ = G, L
	k = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	l = -1
	p = 8
	*(*int64)(unsafe.Add(a, uint32(l4+p))) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(l4))) = k
	if l1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = l1
d:
	if g == 0 {
		o = l
		goto f
	}
	if g != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, C, 16954805)
	a = m.M
	n = -1
h:
	o = n
f:
	*(*int32)(unsafe.Add(a, uint32(l4+16))) = l3
	*(*int64)(unsafe.Add(a, uint32(l4+8))) = o
	d = Fn2359(m, 1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	h = -1
	if d == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = 1501
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&8 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = Fn4103(m, F, 16980960, b)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if w == 0 {
		goto l
	}
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
k:
	x = l4 + 4
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = h
		goto a
	}
	j = -1
	z = y + j
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		c = j
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = j
a:
	m.G0 = b + 16
	return c
g:
	A = *(*int64)(unsafe.Add(a, uint32(g+3648)))
	n = A
	goto h
i:
	r = b + 12
	s = b + 8
	H = m.G0
	e = H - 16
	m.G0 = e
	if r != 0 {
		goto m
	}
	Fn4147(m, 16960689, 1352)
	a = m.M
b:
	i = -1
c:
	m.G0 = e + 16
	if i <= -1 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	c = 0
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if I&8 == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(t+12)))
		*(*int32)(unsafe.Add(a, uint32(e))) = J
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		L = Fn4103(m, K, 16944285, e)
		a = m.M
		goto b
	}
	u = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	if s != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		*(*int32)(unsafe.Add(a, uint32(s))) = N
		i = 0
		goto c
	}
	O = Fn12685(m, u)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if O == P {
		i = 0
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4116(m, Q, 16912549)
	a = m.M
	goto b
}
func Fn4026(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, X, Y, b, h, f, w, x, y, z, n, g, A, Z, B int32
	var C, o, aa, i, j, ab, ac, D, d, E, F, G, H, I, p, J int32
	var ad, K, ae, q, L, N, r, O, c, af, P, Q, R, S, s, t int32
	var T, U, V, W, k, l, e int32
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = *(*int32)(unsafe.Add(a, uint32(v+4)))
	b = Fn4622(m, X, Y)
	a = m.M
	if b != 0 {
		goto c
	}
	h = Fn4110(m, u)
	a = m.M
	f = Fn3052(m, 16952295)
	a = m.M
	if f == 0 {
		goto d
	}
	Fn4024(m, u, h, 0, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	if b == 0 {
		return 0
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn3780(m, n)
	a = m.M
	if g != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if A == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if Z == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B <= 1073741823 {
		goto j
	}
	return 0
a:
	return e
b:
	Fn2144(m, k)
	a = m.M
	e = l
	goto a
e:
	af = Fn3781(m, n, c, 0)
	a = m.M
	if -1 < af {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= 1073741823 {
		goto l
	}
	return 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	c = g
	goto e
f:
	aa = 0
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	if j == aa {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41]))) = ac + -1
	Fn2197(m, j)
	a = m.M
	d = j
n:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	J = d + -4
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ad&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = E
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = E
	K = F + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	q = d
o:
	if q != 0 {
		c = q
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L <= 1073741823 {
		goto p
	}
	return 0
j:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	o = 0
	if C == o {
		k = b
		l = o
		goto b
	}
	e = o
	goto a
m:
	D = Fn4220(m, 20190240)
	a = m.M
	if D != 0 {
		d = D
		goto n
	}
	Fn1777(m, 20193444)
	a = m.M
	q = 0
	goto o
p:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	r = 0
	if N == r {
		k = b
		l = r
		goto b
	}
	e = r
	goto a
k:
	t = Fn1443(m, b, c, 0)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		e = t
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		e = t
		goto a
	}
	k = c
	l = t
	goto b
l:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	s = 0
	if S == s {
		k = c
		l = s
		goto b
	}
	e = s
	goto a
}
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, h, l, A, i, n, B, e, C, f, D, o int32
	var p, q, d, c, E, r, s, F, G, H, t, u, I, J, K, L int32
	var v, N, O, P, j, Q, R, k, S, g int32
	_, _, _, _, _, _ = z, A, C, D, E, L
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	z = 1924
	h = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if h != 0 {
		goto e
	}
	l = 1
f:
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(l)
	if h != 0 {
		A = Fn4595(m, 20244964, -1, 1)
		a = m.M
	}
	i = 0
	n = Fn4367(m, y, x, i)
	a = m.M
	if n == i {
		e = i
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+12)))
	e = B
g:
	C = 1924
	f = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	D = base.B2i32(f == 1)
	if f == 1 {
		goto h
	}
	o = f
i:
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(o)
	if f == 1 {
		goto b
	}
	p = 20244964
	q = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if q&1 == 0 {
		goto c
	}
	d = q
j:
	if d&2 == 0 {
		goto k
	}
	Fn4674(m, p, 1904, p)
	a = m.M
b:
	if e != 0 {
		goto l
	}
	g = 0
a:
	m.G0 = b + 32
	return g
e:
	l = h
	goto f
h:
	o = 0
	goto i
c:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto c
k:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	E = base.B2i32(c == d&255)
	if c == d&255 {
		goto n
	}
	r = c
o:
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(r)
	if c == d&255 {
		goto b
	}
	if c&1 != 0 {
		d = c
		goto j
	}
	goto m
n:
	r = 0
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	s = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = Fn3114(m, F, s)
	a = m.M
	H = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3864)))
	if u < H {
		goto d
	}
	if u != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	if base.B2i32(I&256 != 0) == 0 {
		goto d
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	L = Fn4103(m, K, 16810184, b+16)
	a = m.M
	g = J
	goto a
d:
	v = Fn4423(m, l0, e, l1)
	a = m.M
	if v == 0 {
		g = s
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		j = 16
		Q = *(*int32)(unsafe.Add(a, uint32(l1+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
		*(*int32)(unsafe.Add(a, uint32(b))) = P
		R = m.G0
		k = R - j
		m.G0 = k
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
		S = *(*int32)(unsafe.Add(a, _consts[46]))
		Fn5038(m, 20299796, S, 17059143, b)
		a = m.M
		m.G0 = k + j
	}
	g = v
	goto a
}
func Fn4513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, d, z, A, B, C, b, f, g, h, c, D, i, E, F, j int32
	var G, k, H, l, I, n, J, o, K, p, L, q, N, r, O, s int32
	var P, t, Q, u, R, v, S, w, T, x, e int32
	_ = C
	y = m.G0
	d = y - 16
	m.G0 = d
	if 5 < l1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(z+l1<<2)+uint32(_consts[47])))
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	B = *(*int32)(unsafe.Add(a, _consts[39]))
	C = Fn4103(m, B, 16915105, d)
	a = m.M
	e = -1
b:
	m.G0 = d + 16
	return e
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if b == 0 {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		e = f
		goto b
	}
	g = 0
	h = 1
	c = h << (uint(l1) % 32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
	if c&D != 0 {
		goto c
	}
	i = g
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c&F != 0 {
		goto e
	}
	j = 0
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if c&G != 0 {
		goto g
	}
	k = 0
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if c&H != 0 {
		goto i
	}
	l = 0
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if c&I != 0 {
		goto k
	}
	n = 0
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if c&J != 0 {
		goto m
	}
	o = 0
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if c&K != 0 {
		goto o
	}
	p = 0
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if c&L != 0 {
		goto q
	}
	q = 0
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if c&N != 0 {
		goto s
	}
	r = 0
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c&O != 0 {
		goto u
	}
	s = 0
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if c&P != 0 {
		goto w
	}
	t = 0
x:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if c&Q != 0 {
		goto y
	}
	u = 0
z:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if c&R != 0 {
		goto A
	}
	v = 0
B:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if c&S != 0 {
		goto C
	}
	w = 0
D:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if c&T != 0 {
		goto E
	}
	x = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i | int32(uint32(E)>>(uint(l1)%32))&1 | j | k | l | n | o | p | q | r | s | t | u | v | w | x
	e = g
	goto b
c:
	i = 2
	goto d
e:
	j = 4
	goto f
g:
	k = 8
	goto h
i:
	l = 16
	goto j
k:
	n = 32
	goto l
m:
	o = 64
	goto n
o:
	p = 128
	goto p
q:
	q = 256
	goto r
s:
	r = 512
	goto t
u:
	s = 1024
	goto v
w:
	t = 2048
	goto x
y:
	u = 4096
	goto z
A:
	v = 8192
	goto B
C:
	w = 16384
	goto D
E:
	x = 32768
	goto F
}
func Fn4543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, v, b, w, x, o, V, e, p, y, z, A, W, B, X, f int32
	var C, q, D, Y, g, Z, E, h, F, i, j, aa, k, G, ab, r int32
	var H, I, s, J, ac, c, K, d, ad, L, ae, N, l, O, P, af int32
	var Q, n, R, S, ag, t, T, u int32
	var ah, ai, aj, ak, al, am, an, ao int64
	_, _, _ = X, Z, aa
	U = m.G0
	v = 16
	b = U - v
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429496729644
	w = l0 + 8
	ah = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	x = -1
	o = l0 + v
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	e = V + 1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e < y {
		goto e
	}
	z = e
f:
	A = z + y
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	B = Fn2363(m, A, W)
	a = m.M
	if B != 0 {
		i = B
		j = A
		goto a
	}
	X = Fn4137(m)
	a = m.M
	k = -1
b:
	if k == -1 {
		u = x
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = ab
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	H = r + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H == 0 {
		u = x
		goto c
	}
	I = r + -1
	if I < l1 {
		N = G
		goto g
	}
	s = r * 44
	J = I
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = ac + s
	K = -44
	d = c + K
	ad = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	ai = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	L = J + -1
	if l1 <= L {
		s = s + K
		J = L
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = ae
g:
	l = N + l1*44
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = ao
	*(*int32)(unsafe.Add(a, uint32(l))) = l2
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l3
	O = l0 + 28
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P < 1 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	Q = P
	n = af
	R = 0
j:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S < l1 {
		t = Q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	t = ag
k:
	T = R + 1
	if T < t {
		Q = t
		n = n + 4
		R = T
		goto j
	}
i:
	u = 0
c:
	m.G0 = b + 16
	return u
l:
	aa = Fn4137(m)
	a = m.M
	k = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b+4))) = j
	k = 0
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if e < f {
		i = p
		j = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	q = C * f
	D = f << 1
	if e < D {
		g = D
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = Y + e
m:
	if -1 < q {
		goto n
	}
	Z = Fn4137(m)
	a = m.M
	k = -1
	goto b
e:
	z = 0
	goto f
n:
	E = g * C
	h = Fn2364(m, p, E)
	a = m.M
	if h == 0 {
		goto l
	}
	F = E - q
	if F == 0 {
		i = h
		j = g
		goto a
	}
	base.MemoryFill(m, h+q, int32(0), F)
	i = h
	j = g
	goto a
}
func Fn4574(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, j, v, b, k, w, x, l, y, z, A, B, C, d, D, n int32
	var E, F, G, H, I, J, c, o, K, L, p, N, O, P, Q, R int32
	var e, q, S, T, U, V, W, f, r, X, Y, Z, aa, ab, ac, g int32
	var s, ad, ae, af, ag, ah, h, t, ai, aj, ak, al, am, an, i int32
	u = 0
	j = -1
	v = 6
	b = Fn2147(m, 20238208)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = u
		*(*int32)(unsafe.Add(a, uint32(b+8))) = 1889
		k = Fn4515(m, v, u, b)
		a = m.M
		if k == 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(k)))
			if 1073741823 < w {
			} else {
				x = w + -1
				*(*int32)(unsafe.Add(a, uint32(k))) = x
				if x != 0 {
				} else {
					Fn2144(m, k)
					a = m.M
				}
			}
		}
		l = Fn4515(m, v, 1, b)
		a = m.M
		if l == 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l)))
			if 1073741823 < y {
			} else {
				z = y + -1
				*(*int32)(unsafe.Add(a, uint32(l))) = z
				if z != 0 {
				} else {
					Fn2144(m, l)
					a = m.M
				}
			}
		}
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = B
			if B != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		C = 0
	} else {
		C = -1
	}
	if C != 0 {
		i = j
	} else {
		d = Fn2147(m, 20238208)
		a = m.M
		if d == 0 {
			i = j
		} else {
			D = 0
			*(*int32)(unsafe.Add(a, uint32(d+12))) = D
			*(*int32)(unsafe.Add(a, uint32(d+8))) = 1890
			n = Fn4515(m, 6, 14, d)
			a = m.M
			if n == D {
			} else {
				E = *(*int32)(unsafe.Add(a, uint32(n)))
				if 1073741823 < E {
				} else {
					F = E + -1
					*(*int32)(unsafe.Add(a, uint32(n))) = F
					if F != 0 {
					} else {
						Fn2144(m, n)
						a = m.M
					}
				}
			}
			G = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < G {
			} else {
				H = G + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = H
				if H != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
			I = 6
			J = 3
			c = Fn2147(m, 20238208)
			a = m.M
			if c != 0 {
				*(*int32)(unsafe.Add(a, uint32(c+12))) = J
				*(*int32)(unsafe.Add(a, uint32(c+8))) = 1891
				o = Fn4515(m, I, 2, c)
				a = m.M
				if o == 0 {
				} else {
					K = *(*int32)(unsafe.Add(a, uint32(o)))
					if 1073741823 < K {
					} else {
						L = K + -1
						*(*int32)(unsafe.Add(a, uint32(o))) = L
						if L != 0 {
						} else {
							Fn2144(m, o)
							a = m.M
						}
					}
				}
				p = Fn4515(m, I, J, c)
				a = m.M
				if p == 0 {
				} else {
					N = *(*int32)(unsafe.Add(a, uint32(p)))
					if 1073741823 < N {
					} else {
						O = N + -1
						*(*int32)(unsafe.Add(a, uint32(p))) = O
						if O != 0 {
						} else {
							Fn2144(m, p)
							a = m.M
						}
					}
				}
				P = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < P {
				} else {
					Q = P + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = Q
					if Q != 0 {
					} else {
						Fn2144(m, c)
						a = m.M
					}
				}
				R = 0
			} else {
				R = -1
			}
			if R != 0 {
				i = j
			} else {
				e = Fn2147(m, 20238208)
				a = m.M
				if e == 0 {
					i = j
				} else {
					*(*int32)(unsafe.Add(a, uint32(e+12))) = 3
					*(*int32)(unsafe.Add(a, uint32(e+8))) = 1892
					q = Fn4515(m, 6, 13, e)
					a = m.M
					if q == 0 {
					} else {
						S = *(*int32)(unsafe.Add(a, uint32(q)))
						if 1073741823 < S {
						} else {
							T = S + -1
							*(*int32)(unsafe.Add(a, uint32(q))) = T
							if T != 0 {
							} else {
								Fn2144(m, q)
								a = m.M
							}
						}
					}
					U = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < U {
					} else {
						V = U + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = V
						if V != 0 {
						} else {
							Fn2144(m, e)
							a = m.M
						}
					}
					W = 4
					f = Fn2147(m, 20238208)
					a = m.M
					if f != 0 {
						*(*int32)(unsafe.Add(a, uint32(f+12))) = W
						*(*int32)(unsafe.Add(a, uint32(f+8))) = 1893
						r = Fn4515(m, 6, W, f)
						a = m.M
						if r == 0 {
						} else {
							X = *(*int32)(unsafe.Add(a, uint32(r)))
							if 1073741823 < X {
							} else {
								Y = X + -1
								*(*int32)(unsafe.Add(a, uint32(r))) = Y
								if Y != 0 {
								} else {
									Fn2144(m, r)
									a = m.M
								}
							}
						}
						Z = *(*int32)(unsafe.Add(a, uint32(f)))
						if 1073741823 < Z {
						} else {
							aa = Z + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = aa
							if aa != 0 {
							} else {
								Fn2144(m, f)
								a = m.M
							}
						}
						ab = 0
					} else {
						ab = -1
					}
					if ab != 0 {
						i = -1
					} else {
						ac = 6
						g = Fn2147(m, 20238208)
						a = m.M
						if g != 0 {
							*(*int32)(unsafe.Add(a, uint32(g+12))) = ac
							*(*int32)(unsafe.Add(a, uint32(g+8))) = 1893
							s = Fn4515(m, ac, 16, g)
							a = m.M
							if s == 0 {
							} else {
								ad = *(*int32)(unsafe.Add(a, uint32(s)))
								if 1073741823 < ad {
								} else {
									ae = ad + -1
									*(*int32)(unsafe.Add(a, uint32(s))) = ae
									if ae != 0 {
									} else {
										Fn2144(m, s)
										a = m.M
									}
								}
							}
							af = *(*int32)(unsafe.Add(a, uint32(g)))
							if 1073741823 < af {
							} else {
								ag = af + -1
								*(*int32)(unsafe.Add(a, uint32(g))) = ag
								if ag != 0 {
								} else {
									Fn2144(m, g)
									a = m.M
								}
							}
							ah = 0
						} else {
							ah = -1
						}
						if ah != 0 {
							i = -1
						} else {
							h = Fn2147(m, 20238208)
							a = m.M
							if h != 0 {
								*(*int32)(unsafe.Add(a, uint32(h+12))) = 5
								*(*int32)(unsafe.Add(a, uint32(h+8))) = 1893
								t = Fn4515(m, 6, 17, h)
								a = m.M
								if t == 0 {
								} else {
									ai = *(*int32)(unsafe.Add(a, uint32(t)))
									if 1073741823 < ai {
									} else {
										aj = ai + -1
										*(*int32)(unsafe.Add(a, uint32(t))) = aj
										if aj != 0 {
										} else {
											Fn2144(m, t)
											a = m.M
										}
									}
								}
								ak = *(*int32)(unsafe.Add(a, uint32(h)))
								if 1073741823 < ak {
								} else {
									al = ak + -1
									*(*int32)(unsafe.Add(a, uint32(h))) = al
									if al != 0 {
									} else {
										Fn2144(m, h)
										a = m.M
									}
								}
								am = 0
							} else {
								am = -1
							}
							if am != 0 {
								an = -1
							} else {
								an = 0
							}
							i = an
						}
					}
				}
			}
		}
	}
	return i
}
func Fn4592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, U, f, V, j, e, k, W, X, l, Y, n, o, p, d, Z int32
	var aa, ab, i, q, ac, ad, ae, r, s, af, t, b, u, v, c, ag int32
	var w, ah, ai, x, aj, y, ak, z, al, A, am, B, an, C, ao, D int32
	var ap, E, aq, F, ar, G, as, H, at, I, au, J, av, K, L, N int32
	var O, aw, P, ax, Q, ay, az, aA, R, S, T, g int32
	h = 0
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(V+56)))
	if j == h {
		d = h
		goto b
	}
	e = j
e:
	k = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < k {
		goto f
	}
	if k == 1 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+28)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	l = X & -2
	Y = *(*int32)(unsafe.Add(a, uint32(l+120)))
	if uint32(l+Y<<1+128) <= uint32(W) {
		goto c
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if n != 0 {
		e = n
		goto e
	}
	d = h
b:
	if d != 0 {
		goto g
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aa, 17009428)
	a = m.M
	g = Z
a:
	m.G0 = f + 16
	return g
g:
	ab = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(i+76)))
	if q == ab {
		goto h
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+25))))
	if ac != 0 {
		goto i
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	r = ae & -2
	s = f + 12
	af = m.G0
	t = af - 16
	m.G0 = t
	b = *(*int32)(unsafe.Add(a, uint32(r+112)))
	if b != 0 {
		goto j
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	L = u
k:
	m.G0 = t + 16
	if -1 < L {
		goto l
	}
	g = 0
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if o != 0 {
		d = o
		goto b
	}
	p = Fn4187(m, e)
	a = m.M
	if p != 0 {
		d = p
		goto b
	}
	Fn4127(m)
	a = m.M
	d = 0
	goto b
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		Q = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	ax = *(*int32)(unsafe.Add(a, uint32(i+76)))
	Q = ax
m:
	ay = *(*int32)(unsafe.Add(a, uint32(i+84)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aA = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, ay, d, az, 20198636)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	if aA != 0 {
		goto n
	}
	T = 20198636
o:
	g = T
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N&64 != 0 {
		goto p
	}
	g = 20198636
	goto a
j:
	v = 0
	c = 128
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if c&ag != 0 {
		goto q
	}
	w = v
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c&ai != 0 {
		goto s
	}
	x = 0
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if c&aj != 0 {
		goto u
	}
	y = 0
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if c&ak != 0 {
		goto w
	}
	z = 0
x:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if c&al != 0 {
		goto y
	}
	A = 0
z:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if c&am != 0 {
		goto A
	}
	B = 0
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if c&an != 0 {
		goto C
	}
	C = 0
D:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if c&ao != 0 {
		goto E
	}
	D = 0
F:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if c&ap != 0 {
		goto G
	}
	E = 0
H:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c&aq != 0 {
		goto I
	}
	F = 0
J:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if c&ar != 0 {
		goto K
	}
	G = 0
L:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if c&as != 0 {
		goto M
	}
	H = 0
N:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if c&at != 0 {
		goto O
	}
	I = 0
P:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if c&au != 0 {
		goto Q
	}
	J = 0
R:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if c&av != 0 {
		goto S
	}
	K = 0
T:
	*(*int32)(unsafe.Add(a, uint32(s))) = w | int32(uint32(ah)>>7)&1 | x | y | z | A | B | C | D | E | F | G | H | I | J | K
	L = v
	goto k
q:
	w = 2
	goto r
s:
	x = 4
	goto t
u:
	y = 8
	goto v
w:
	z = 16
	goto x
y:
	A = 32
	goto z
A:
	B = 64
	goto B
C:
	C = 128
	goto D
E:
	D = 256
	goto F
G:
	E = 512
	goto H
I:
	F = 1024
	goto J
K:
	G = 2048
	goto L
M:
	H = 4096
	goto N
O:
	I = 8192
	goto P
Q:
	J = 16384
	goto R
S:
	K = 32768
	goto T
p:
	O = N & -65
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	aw = Fn4512(m, r, 7, O)
	a = m.M
	if aw != 0 {
		g = 0
		goto a
	}
	g = 20198636
	goto a
n:
	T = 0
	goto o
}
func Fn4599(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, l, e, h, i, n, j, o, p, q, d, r, k, f int32
	var s, t int32
	_, _, _, _ = n, p, q, r
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g&1 == 0 {
		goto a
	}
	b = g
c:
	c = b & -2
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == b {
		goto e
	}
	h = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if e != b {
		f = e
		goto b
	}
	i = c + 4
	n = Fn12504(m, i)
	a = m.M
	j = c + 76
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
	p = Fn12495(m, c+28)
	a = m.M
	q = Fn12508(m, i)
	a = m.M
g:
	return
a:
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	t = Fn12625(m, s)
	a = m.M
	Fn4723(m, t, 1, 16786022, 16953874, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto a
b:
	if f&1 != 0 {
		b = f
		goto c
	}
	goto h
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = base.B2i32(d == b)
	if d == b {
		goto i
	}
	k = d
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if d == b {
		goto g
	}
	f = d
	goto b
e:
	h = l
	goto f
i:
	k = 0
	goto j
}
func Fn4675(m *base.Module, l0 int32) {
	a := m.M
	var am, c, an, b, u, H, I, ao, k, v, ap, f, l, aq, J, o int32
	var K, ar, L, N, O, g, p, as, P, w, Q, R, S, at, au, q int32
	var av, T, U, h, x, aw, r, V, n, ax, W, y, X, e, s, Y int32
	var Z, aa, ab, d, ay, z, ac, az, ad, aA, A, aB, aC, aD, B, i int32
	var ae, t, C, aE, af, aF, aG, ag, aH, ah, ai, aj, D, ak, E, F int32
	var G, j, al int32
	_, _, _, _, _, _ = aq, av, ax, az, aC, aG
	am = m.G0
	c = am - 16
	m.G0 = c
	an = base.I32_rem_u_s(l0, int32(257))
	b = an << 4
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if u != 0 {
		goto j
	}
	H = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = H
	I = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	if u == 0 {
		goto b
	}
	ao = m.G0
	k = ao - 80
	m.G0 = k
	v = k + 4
	Fn4669(m, v)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	f = ap
c:
	if f&1 != 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	aq = base.B2i32(l == f)
	if l == f {
		goto m
	}
	J = l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = J
	if l == f {
		goto o
	}
	L = l
p:
	f = L
	goto c
j:
	H = u
	goto k
b:
	N = b + 20238916
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if O == N {
		goto q
	}
	g = O
r:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g+-80)))
	if as != l0 {
		goto s
	}
	P = 4
	w = g + P
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(p+P))) = Q
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	S = 8
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(g+S))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c + S
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
s:
	if p != N {
		g = p
		goto r
	}
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	av = base.B2i32(q == 1)
	if q == 1 {
		goto t
	}
	T = q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = T
	if q == 1 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if U&1 == 0 {
		goto e
	}
	h = U
v:
	x = h & -2
	if x == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if r == h {
		goto x
	}
	V = r
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = V
	if r != h {
		y = r
		goto f
	}
	Fn4672(m, x+4)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == c+8 {
		goto z
	}
	e = X
A:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = 4
	Z = e + Y
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(s+Y))) = aa
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	d = e + -76
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay&15 != 0 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 0 {
		goto C
	}
	ac = 10
D:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	if z == 0 {
		goto E
	}
B:
	az = Fn12505(m, d, 0)
	a = m.M
E:
	ad = e + -4
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
	A = e + -52
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB != 0 {
		goto F
	}
	aC = Fn12502(m, A, 1)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	C = t & 128
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = t & 15
	if af != 0 {
		goto G
	}
	E = 0
	F = 0
h:
	G = e + -72
H:
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == j {
		goto I
	}
	al = j
J:
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	if j != j {
		goto H
	}
	if af == 0 {
		goto i
	}
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = 0
i:
	if aE != 0 {
		goto K
	}
	if -1 < j {
		goto a
	}
K:
	Fn12491(m, G, 1, C^128)
	a = m.M
a:
	if s != c+8 {
		e = s
		goto A
	}
z:
	m.G0 = c + 16
	return
o:
	Fn4670(m, v)
	a = m.M
	m.G0 = k + 80
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if o == f {
		goto L
	}
	K = o
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = K
	*(*int32)(unsafe.Add(a, uint32(k))) = f & -2
	if o != f {
		L = o
		goto p
	}
N:
	ar = Fn4671(m, v, -1)
	a = m.M
	if ar != 0 {
		goto N
	}
	goto c
m:
	J = f | 1
	goto n
L:
	K = k | 1
	goto M
t:
	T = 0
	goto u
e:
	Fn4734(m, 16786022, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	goto e
f:
	if y&1 != 0 {
		h = y
		goto v
	}
	goto O
w:
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	ax = base.B2i32(n == h)
	if n == h {
		goto P
	}
	W = n
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = W
	if n == h {
		goto d
	}
	y = n
	goto f
x:
	V = aw
	goto y
P:
	W = 0
	goto Q
C:
	ac = z
	goto D
F:
	aD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aD == 0 {
		goto g
	}
	B = e + -44
R:
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if i == i {
		goto S
	}
	ae = i
T:
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	if i != i {
		goto R
	}
	Fn12491(m, B, 1, 0)
	a = m.M
	goto g
S:
	ae = i + 1
	goto T
G:
	aF = *(*int32)(unsafe.Add(a, _consts[51]))
	if aF == 20541328 {
		goto U
	}
	aG = Fn12480(m, 20541328)
	a = m.M
U:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, _consts[52]))
	if ag&1073741823 != aH {
		goto a
	}
	if t&3 != 1 {
		goto V
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ah != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah + -1
		goto a
	}
V:
	if C == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = e + -60
W:
	ai = ag << 1 & (t << 29) >> 31 & 2147483647
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	ak = 20541328
	if D == 20541400 {
		E = ai
		F = ak
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D+-4))) = aj
	E = ai
	F = ak
	goto h
I:
	al = E
	goto J
}
func Fn4721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, j, u, v, w, x, k, h, l, y, z, i, A, c int32
	var B, C, D, E, e, F, G, H, I, J, K, L, n, o, N, O int32
	var P, Q, R, S, d, T, U, V, W, f, X, Y, Z, aa, ab, ac int32
	var ad, p, q, ae, af, ag, ah, ai, g, aj int32
	var ak, al, am, an, ao, ap, r int64
	_, _, _, _, _, _, _, _, _, _ = E, I, K, N, O, W, aa, ac, ae, af
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	j = t + 3720
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(u+900)))
	if v != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16947216
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888596
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 48
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(w+904)))
	if x == 0 {
		goto g
	}
	k = l1 + 8
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	l = h + 4136
	y = *(*int32)(unsafe.Add(a, uint32(h+3720)))
	Fn4479(m, b+32, l, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	i = b + 16
	A = m.G0
	c = A - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B == 1 {
		goto i
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = Fn4103(m, D, 16862535, C)
	a = m.M
a:
	m.G0 = c + 32
	g = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g & 16888374
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & 16916054
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(g) >> 31)
	goto c
g:
	Fn4722(m, b+32, l1)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aj == 0 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
	if P != Q {
		goto e
	}
	Fn4678(m, b+32, l)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R == 0 {
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	S = m.G0
	d = S - 32
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T == 1 {
		goto k
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = Fn4103(m, V, 16862535, U)
	a = m.M
b:
	m.G0 = d + 32
	g = -1
	goto d
i:
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e == 0 {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F != 0 {
		goto m
	}
l:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = Fn4103(m, H, 16930169, G)
	a = m.M
	goto a
m:
	J = Fn12679(m, e, 16952822)
	a = m.M
	if J == 0 {
		K = Fn4137(m)
		a = m.M
		goto a
	}
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if o != L {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
		N = Fn4103(m, n, 16859251, c+16)
		a = m.M
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	O = Fn4103(m, n, 16859377, c)
	a = m.M
	goto a
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[56]))) = ah
	ai = Fn5026(m, l1)
	a = m.M
	g = ai >> 31
	goto d
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if X != 0 {
		goto o
	}
n:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = Fn4103(m, Z, 16930169, Y)
	a = m.M
	goto b
o:
	ab = Fn12679(m, f, 16952822)
	a = m.M
	if ab == 0 {
		ac = Fn4137(m)
		a = m.M
		goto b
	}
	ad = 0
	p = *(*int32)(unsafe.Add(a, _consts[38]))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != ad {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
		ae = Fn4103(m, p, 16859251, d+16)
		a = m.M
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	af = Fn4103(m, p, 16859377, d)
	a = m.M
	goto b
j:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
}
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, g, h, r, s, t, i, l, e, u, v, j, f, w, x int32
	var y, z, c, n, A, o, k, p, B, C, D, b int32
	var E int64
	q = m.G0
	d = q - 16
	m.G0 = d
	g = -1
	h = Fn5172(m)
	a = m.M
	if h == 0 {
		b = g
		goto a
	}
	if l0 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	i = r
d:
	if i != 0 {
		j = i
		goto b
	}
	l = 0
	E = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	e = Fn4339(m, 1776, 1777, l, 2017, d+8)
	a = m.M
	if e == l {
		b = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[57]))
	v = Fn4336(m, u, l0, e)
	a = m.M
	if -1 < v {
		j = e
		goto b
	}
	Fn4343(m, e)
	a = m.M
	b = -1
a:
	m.G0 = d + 16
	return b
c:
	s = *(*int32)(unsafe.Add(a, _consts[57]))
	t = Fn4337(m, s, l0)
	a = m.M
	i = t
	goto d
b:
	f = Fn4337(m, j, l1)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = h
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	x = *(*int32)(unsafe.Add(a, _consts[62]))
	o = x - w
f:
	k = o + l2
	*(*int32)(unsafe.Add(a, _consts[62])) = k
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(k) <= uint32(B) {
		b = p
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = k
	b = p
	goto a
g:
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	D = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[D].(func(*base.Module, int32, int32))(m, C, c)
	a = m.M
	b = n
	goto a
e:
	y = *(*int32)(unsafe.Add(a, _consts[59]))
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	c = m.T0[z].(func(*base.Module, int32, int32) int32)(m, y, 8)
	a = m.M
	if c == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
	n = Fn4336(m, j, l1, c)
	a = m.M
	if n != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[62]))
	o = A
	goto f
}
func Fn5173(m *base.Module) {
	a := m.M
	var I, k, p, J, K, L, f, N, q, r, s, d, b, O, t, u int32
	var P, Q, l, v, R, S, T, U, g, V, w, x, W, X, n, y int32
	var Y, Z, aa, ab, h, ac, z, ad, ae, o, A, af, ag, ah, ai, i int32
	var aj, B, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, C, aw int32
	var j, ax, D, E, F, e, c, ay, G, H, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I, J, L, N, O, P, Q, U, V, W, X, ab, ac, ad, ae, ai
	_, _, _, _, _, _, _, _ = aj, al, ar, at, aw, ax, ay, az
	I = 5744
	k = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if k != 0 {
		goto h
	}
	p = 1
i:
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(p)
	if k == 0 {
		goto j
	}
	J = Fn4595(m, 20248784, -1, 0)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, _consts[66]))
	if K != 0 {
		goto k
	}
	L = 5744
	f = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	N = base.B2i32(f == 1)
	if f == 1 {
		goto l
	}
	q = f
m:
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(q)
	if f == 1 {
		goto d
	}
	r = 20248784
	s = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if s&1 == 0 {
		goto e
	}
	d = s
n:
	if d&2 == 0 {
		goto o
	}
	Fn4674(m, r, 1904, r)
	a = m.M
p:
	return
h:
	p = k
	goto i
d:
	return
k:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = u
	P = 20248744
	Q = 968
	l = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if l != 0 {
		goto q
	}
	v = 1
r:
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(v)
	if l == 0 {
		goto s
	}
	Fn4610(m, 20244008)
	a = m.M
s:
	switch u {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
a:
	U = 968
	g = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	V = base.B2i32(g == 1)
	if g == 1 {
		goto w
	}
	w = g
x:
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(w)
	if g == 1 {
		goto y
	}
	Fn4611(m, 20244008)
	a = m.M
y:
	x = 1
	W = 20248724
	X = 968
	n = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if n != 0 {
		goto z
	}
	y = x
A:
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(y)
	if n == 0 {
		goto B
	}
	Fn4610(m, 20244008)
	a = m.M
B:
	switch x {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
b:
	ab = 968
	h = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	ac = base.B2i32(h == 1)
	if h == 1 {
		goto F
	}
	z = h
G:
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(z)
	if h == 1 {
		goto H
	}
	Fn4611(m, 20244008)
	a = m.M
H:
	ad = 20248764
	ae = 968
	o = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if o != 0 {
		goto I
	}
	A = 1
J:
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(A)
	if o == 0 {
		goto K
	}
	Fn4610(m, 20244008)
	a = m.M
K:
	switch int32(2) {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
c:
	ai = 968
	i = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	aj = base.B2i32(i == 1)
	if i == 1 {
		goto O
	}
	B = i
P:
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(B)
	if i == 1 {
		goto Q
	}
	Fn4611(m, 20244008)
	a = m.M
Q:
	ak = *(*int32)(unsafe.Add(a, _consts[68]))
	al = Fn12489(m, ak, 20150616)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4342(m, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4342(m, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn4342(m, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4342(m, ap)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	aq = *(*int32)(unsafe.Add(a, _consts[68]))
	ar = Fn12489(m, aq, 0)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[59]))
	at = 5760
	au = *(*int32)(unsafe.Add(a, _consts[71]))
	av = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[av].(func(*base.Module, int32, int32))(m, as, au)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = C
	aw = 5744
	j = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	ax = base.B2i32(j == 1)
	if j == 1 {
		goto R
	}
	D = j
S:
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(D)
	if j == 1 {
		goto f
	}
	E = 20248784
	F = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if F&1 == 0 {
		goto g
	}
	e = F
T:
	if e&2 == 0 {
		goto U
	}
	Fn4674(m, E, 1904, E)
	a = m.M
f:
	H = 0
	az = Fn2206(m, H, H)
	a = m.M
	goto d
l:
	q = 0
	goto m
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	goto e
o:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	O = base.B2i32(b == d&255)
	if b == d&255 {
		goto W
	}
	t = b
X:
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(t)
	if b == d&255 {
		goto p
	}
	if b&1 != 0 {
		d = b
		goto n
	}
	goto V
W:
	t = 0
	goto X
q:
	v = l
	goto r
v:
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[72])) = T
	aE = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, _consts[74])) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[75])) = aF
	goto a
u:
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[76])) = S
	aC = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, _consts[77])) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[78])) = aD
	goto a
t:
	R = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[79])) = R
	aA = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, _consts[80])) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[81])) = aB
	goto a
w:
	w = 0
	goto x
z:
	y = n
	goto A
E:
	aa = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[72])) = aa
	aK = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, _consts[74])) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, _consts[75])) = aL
	goto b
D:
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[76])) = Z
	aI = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, _consts[77])) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, _consts[78])) = aJ
	goto b
C:
	Y = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[79])) = Y
	aG = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, _consts[80])) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, _consts[81])) = aH
	goto b
F:
	z = 0
	goto G
I:
	A = o
	goto J
N:
	ah = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[72])) = ah
	aQ = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, _consts[74])) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[75])) = aR
	goto c
M:
	ag = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[76])) = ag
	aO = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, _consts[77])) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[78])) = aP
	goto c
L:
	af = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[79])) = af
	aM = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, _consts[80])) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[81])) = aN
	goto c
O:
	B = 0
	goto P
R:
	D = C
	goto S
g:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	goto g
U:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	ay = base.B2i32(c == e&255)
	if c == e&255 {
		goto Z
	}
	G = c
aa:
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(G)
	if c == e&255 {
		goto f
	}
	if c&1 != 0 {
		e = c
		goto T
	}
	goto Y
Z:
	G = 0
	goto aa
}
func Fn5183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, aw, l, d, ax, t, u, ay, az, O, e, P, Q, R, S, E int32
	var T, aA, U, aB, b, aC, v, w, aD, aE, n, aF, V, x, W, f int32
	var aG, X, F, G, Y, g, Z, aa, o, aH, y, z, aI, aJ, p, aK int32
	var ab, A, ac, h, aL, ad, H, I, ae, i, af, ag, ah, aM, ai, aj int32
	var ak, aN, q, aO, B, C, aP, aQ, r, aR, al, D, am, j, aS, an int32
	var J, K, ao, k, ap, aq, s, aT, aU, ar, aV, as, L, aW, aX, N int32
	var at, au, c int32
	_, _, _, _, _, _ = aF, aG, aK, aL, aR, aS
	av = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	d = 1
	ax = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	if u == ax {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89]))) = az + -1
	Fn2197(m, u)
	a = m.M
	e = u
i:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	base.MemoryFill(m, e+16, int32(0), int32(16))
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	E = e + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = E
	T = e + -4
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aA&3
	U = P + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = E
	b = e
j:
	if b == 0 {
		c = d
		goto a
	}
	if 1024 < uint32(l) {
		goto k
	}
	g = l<<4 + 20252432
b:
	if g != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		c = d
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		c = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 1
a:
	return c
m:
	b = 0
	goto j
h:
	O = Fn4222(m, 20216096, 4)
	a = m.M
	if O != 0 {
		e = O
		goto i
	}
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1024 < uint32(o) {
		goto n
	}
	i = o<<4 + 20252432
c:
	if i != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		c = d
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		c = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 1
k:
	if 1073741823 < uint32(l) {
		goto p
	}
	aC = 0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	if w == aC {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20]))) = aE + -1
	Fn2197(m, w)
	a = m.M
	x = w
r:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = l
	W = 8
	*(*int32)(unsafe.Add(a, uint32(x+W))) = W
	g = x
	goto b
p:
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto s
	}
	aG = Fn4137(m)
	a = m.M
	g = 0
	goto b
q:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		aF = Fn4137(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < V {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = V + 1
t:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	x = n
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < X {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = X + 1
u:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	F = l
	G = f + 12
v:
	*(*int32)(unsafe.Add(a, uint32(G))) = F & 1073741823
	Y = int32(uint32(F) >> 30)
	if Y != 0 {
		F = Y
		G = G + 4
		goto v
	}
	g = f
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = i
	ah = l2 + 4
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = Fn5177(m, aM, aw, av)
	a = m.M
	if ai != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		c = d
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		c = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 1
n:
	if 1073741823 < uint32(o) {
		goto x
	}
	aH = 0
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	if z == aH {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20]))) = aJ + -1
	Fn2197(m, z)
	a = m.M
	A = z
z:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = o
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(A+ac))) = ac
	i = A
	goto c
x:
	h = Fn2372(m, 20)
	a = m.M
	if h != 0 {
		goto A
	}
	aL = Fn4137(m)
	a = m.M
	i = 0
	goto c
y:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		aK = Fn4137(m)
		a = m.M
		i = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = ab + 1
B:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	A = p
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = ad + 1
C:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	H = o
	I = h + 12
D:
	*(*int32)(unsafe.Add(a, uint32(I))) = H & 1073741823
	ae = int32(uint32(H) >> 30)
	if ae != 0 {
		H = ae
		I = I + 4
		goto D
	}
	i = h
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ai
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(aN+6))))
	if 1024 < uint32(q) {
		goto E
	}
	k = q<<4 + 20252432
d:
	if k != 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		c = d
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		c = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	s = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if b == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if aU&33554432 == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 1
G:
	aV = *(*int32)(unsafe.Add(a, uint32(s+16)))
	as = s + 8
	L = *(*int32)(unsafe.Add(a, uint32(as)))
	if aV <= L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = L + 1
	aW = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(aW+L<<2))) = b
	N = 0
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	c = int32(uint32(N) >> 31)
	goto a
E:
	if 1073741823 < uint32(q) {
		goto I
	}
	aO = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	if C == aO {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20]))) = aQ + -1
	Fn2197(m, C)
	a = m.M
	D = C
K:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = q
	am = 8
	*(*int32)(unsafe.Add(a, uint32(D+am))) = am
	k = D
	goto d
I:
	j = Fn2372(m, 20)
	a = m.M
	if j != 0 {
		goto L
	}
	aS = Fn4137(m)
	a = m.M
	k = 0
	goto d
J:
	r = Fn2372(m, 16)
	a = m.M
	if r == 0 {
		aR = Fn4137(m)
		a = m.M
		k = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20189268
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = al + 1
M:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 1
	D = r
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = an + 1
N:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 16
	J = q
	K = j + 12
O:
	*(*int32)(unsafe.Add(a, uint32(K))) = J & 1073741823
	ao = int32(uint32(J) >> 30)
	if ao != 0 {
		J = ao
		K = K + 4
		goto O
	}
	k = j
	goto d
e:
	Fn4147(m, 16960581, 569)
	a = m.M
	N = -1
	goto f
H:
	aX = Fn1566(m, s, b)
	a = m.M
	N = aX
	goto f
}
func Fn5239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, al, b, t, F, am, u, an, ao, v, w, G, H, e, ap, aq int32
	var ar, i, as, at, au, av, I, aw, ax, ay, az, aA, aB, p, J, K int32
	var g, aC, aD, L, aE, N, O, x, l, aF, y, aG, aH, aI, P, aJ int32
	var z, Q, aK, A, c, aL, R, S, T, aM, n, B, U, aN, aO, aP int32
	var aQ, aR, aS, C, aT, aU, V, W, D, X, Y, Z, aV, aW, aX, aY int32
	var aZ, aa, q, o, a0, a1, j, ab, r, a2, ac, d, ad, a3, k, ae int32
	var s, a4, af, f, ag, a5, a6, a7, h int32
	var ah, ai, aj, ak int64
	_, _, _, _ = aK, aW, a6, a7
	E = 0
	al = m.G0
	b = al - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	t = 16
	F = b + t
	am = m.G0
	u = am - t
	m.G0 = u
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = F
	ao = Fn5018(m, an, 16889973, 16897744, F)
	a = m.M
	m.G0 = u + t
	if ao < 0 {
		h = E
		goto c
	}
	v = b + 28
	if l0 != 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	if H != 0 {
		goto h
	}
	Fn2144(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	l = 1
d:
	if l != 0 {
		goto t
	}
	h = 0
c:
	m.G0 = b + 32
	return h
t:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
u:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, y)
	a = m.M
	aG = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	aH = Fn12674(m, 16961944, aG, 4)
	a = m.M
	if aH != 0 {
		goto v
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = 28
	c = aI
w:
	if y != 0 {
		goto x
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = Fn6806(m, l0)
	a = m.M
	if e == 0 {
		l = 0
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&8 == 0 {
		goto y
	}
	g = e
z:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aD = Fn12685(m, g+16)
	a = m.M
	if aC == aD {
		goto A
	}
	L = 0
	aE = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4116(m, aE, 16912549)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		x = L
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		x = L
		goto e
	}
	Fn2144(m, g)
	a = m.M
	l = 0
	goto d
y:
	ar = 0
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	if as == ar {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	av = Fn3092(m, e, at, au)
	a = m.M
	p = av
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	if p != 0 {
		g = p
		goto z
	}
	l = 0
	goto d
B:
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	if I != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
		ax = Fn3093(m, e, I, aw)
		a = m.M
		p = ax
		goto i
	}
	ay = Fn4789(m, i)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ay+76)))
	aA = Fn3094(m, az)
	a = m.M
	aB = Fn3090(m, e, aA, 0)
	a = m.M
	p = aB
	goto i
e:
	l = x
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	x = 131072
	goto e
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, D)
	a = m.M
l:
	if T != 0 {
		goto C
	}
	h = 0
	goto c
D:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[90]))
	V = aT
	W = aU
	goto k
v:
	P = 0
	aJ = Fn12627(m, l1)
	a = m.M
	z = Fn12421(m, aF+16, aJ)
	a = m.M
	if z < P {
		A = P
		goto m
	}
	Q = Fn12608(m, z, l1)
	a = m.M
	if Q != 0 {
		A = Q
		goto m
	}
	aK = Fn12338(m, z)
	a = m.M
	A = 0
m:
	c = A
	goto w
E:
	aL = 0
	R = base.B2i32(c != aL)
	S = *(*int32)(unsafe.Add(a, _consts[90]))
	T = R | base.B2i32(S != 27)
	if T != 0 {
		V = R
		W = S
		goto k
	}
	aM = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	B = n + 12
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U&16 == aM {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aN & -17
	Fn4219(m, n)
	a = m.M
F:
	if U&8 == 0 {
		goto n
	}
	aO = Fn4282(m, n)
	a = m.M
	if 0 <= aO {
		goto n
	}
	C = -1
o:
	if C == 0 {
		goto u
	}
	goto D
x:
	Fn4781(m, y)
	a = m.M
	goto E
n:
	aP = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aQ = Fn4829(m)
	a = m.M
	if aQ == 0 {
		goto p
	}
	aR = Fn4809(m)
	a = m.M
	if aP != aR {
		goto p
	}
	aS = Fn6924(m, n)
	a = m.M
	if !(0 <= aS) {
		C = -1
		goto o
	}
p:
	C = 0
	goto o
C:
	if V == 0 {
		Z = 0
		*(*int32)(unsafe.Add(a, _consts[90])) = W
		aV = *(*int32)(unsafe.Add(a, _consts[21]))
		aW = Fn4139(m, aV, l0, Z)
		a = m.M
		h = Z
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if -1 < aX {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	q = aY
q:
	if -1 < q {
		o = q
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 8
	o = -1
H:
	a0 = 0
	a1 = m.G0
	j = a1 - 32
	m.G0 = j
	switch a0 {
	case 0:
		d = 1
		goto a
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	default:
	case 6, 7, 8:
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 28
f:
	d = -1
a:
	m.G0 = j + 32
	if d < 0 {
		goto r
	}
	ad = d | 1
	if ad != d {
		goto M
	}
	h = c
	goto c
r:
	ag = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[21]))
	a6 = Fn4139(m, a5, ag, ag)
	a = m.M
	a7 = Fn12617(m, c)
	a = m.M
	h = 0
	goto c
G:
	aZ = Fn12614(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aZ == 0 {
		q = aa
		goto q
	}
	Fn12615(m, c)
	a = m.M
	q = aa
	goto q
L:
	*(*int32)(unsafe.Add(a, _consts[90])) = 58
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	a2 = *(*int32)(unsafe.Add(a, 0))
	ac = Fn12347(m, o, a2&4095)
	a = m.M
	if ac != 0 {
		goto N
	}
	d = 0
	goto a
J:
	ab = Fn12346(m, o, j+8)
	a = m.M
	if ab == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = ab
	goto f
I:
	d = 0
	goto a
O:
	ah = *(*int64)(unsafe.Add(a, uint32(j)+16))
	ai = ah & 64
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	if ah&16386 == 0 {
		goto P
	}
	if ai == 0 {
		goto Q
	}
	d = r | 335544320
	goto a
P:
	if ai == 0 {
		goto R
	}
	d = r | 268435456
	goto a
Q:
	d = r | 67108864
	goto a
R:
	d = r | 134217728
	goto a
N:
	*(*int32)(unsafe.Add(a, _consts[90])) = ac
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	a3 = m.G0
	k = a3 - 32
	m.G0 = k
	switch int32(1) {
	case 0:
		f = 2
		goto b
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	default:
	case 6, 7, 8:
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 28
g:
	f = -1
b:
	m.G0 = k + 32
	if f <= -1 {
		goto r
	}
	h = c
	goto c
V:
	*(*int32)(unsafe.Add(a, _consts[90])) = 58
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = Fn12347(m, o, a4&4095)
	a = m.M
	if af != 0 {
		goto W
	}
	f = 0
	goto b
T:
	ae = Fn12346(m, o, k+8)
	a = m.M
	if ae == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = ae
	goto g
S:
	f = 0
	goto b
X:
	aj = *(*int64)(unsafe.Add(a, uint32(k)+16))
	ak = aj & 64
	s = int32(*(*uint16)(unsafe.Add(a, uint32(k)+10)))
	if aj&16386 == 0 {
		goto Y
	}
	if ak == 0 {
		goto Z
	}
	f = s | 335544320
	goto b
Y:
	if ak == 0 {
		goto aa
	}
	f = s | 268435456
	goto b
Z:
	f = s | 67108864
	goto b
aa:
	f = s | 134217728
	goto b
W:
	*(*int32)(unsafe.Add(a, _consts[90])) = af
	goto g
}
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, V, b, W, y, X, Y, z, A, Z, B, aa, C, f, s, ab int32
	var D, E, k, F, G, l, H, I, J, n, t, g, u, K, ac, L int32
	var N, O, ad, ae, c, v, af, P, ag, Q, ah, o, p, ai, aj, h int32
	var ak, R, q, S, d, al, T, w, x, U, i, e, am int32
	var j int64
	_, _ = ak, al
	r = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if uint32(l2+-1) < 2 {
		goto g
	}
	W = Fn4245(m, 17001608, l2, 1, 2)
	a = m.M
	if W == 0 {
		e = r
		goto a
	}
g:
	y = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn516(m, X, b+16, y)
	a = m.M
	if Y != 0 {
		e = y
		goto a
	}
	if l2 < 2 {
		goto d
	}
	z = 0
	A = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	B = Fn1665(m, Z, b+12, A, 23)
	a = m.M
	if B < z {
		e = z
		goto a
	}
	if uint32(B) < 5 {
		goto d
	}
	aa = 0
	C = *(*int32)(unsafe.Add(a, _consts[95]))
	f = Fn3052(m, 16929885)
	a = m.M
	if f != 0 {
		goto h
	}
	J = -1
i:
	if J < 0 {
		e = aa
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g < 5121 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, u)
	a = m.M
	if 1073741825 <= uint32(g) {
		goto k
	}
	L = t
	N = g
	O = n
l:
	ad = Fn8075(m, L, O, N)
	a = m.M
	if u != 0 {
		goto m
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am == 0 {
		goto n
	}
	Fn515(m, b+16)
	a = m.M
n:
	m.G0 = b + 64
	return e
h:
	s = 0
	ab = *(*int32)(unsafe.Add(a, _consts[96]))
	if C != 0 {
		goto o
	}
	D = ab
p:
	E = 0
	k = Fn3416(m, f, D, 1, E, E)
	a = m.M
	if k != 0 {
		goto q
	}
	l = -1
c:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	J = l
	goto i
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		l = s
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		l = s
		goto c
	}
	Fn2144(m, k)
	a = m.M
	l = s
	goto c
o:
	D = C
	goto p
f:
	if c != -1 {
		goto r
	}
	v = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if P == v {
		Q = v
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ag
s:
	if Q != 0 {
		e = v
		goto a
	}
r:
	if 1024 < uint32(c) {
		goto t
	}
	i = c<<4 + 20252432
b:
	e = i
	goto a
j:
	ae = Fn8075(m, t, n, g)
	a = m.M
	c = ae
	goto f
k:
	K = 1073741824
	ac = Fn8075(m, t, n, K)
	a = m.M
	L = ac
	N = g + -1073741824
	O = n + K
	goto l
u:
	c = ad
	goto f
m:
	Fn4781(m, u)
	a = m.M
	goto u
t:
	if 1073741823 < uint32(c) {
		goto v
	}
	ah = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if p == ah {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))) = aj + -1
	Fn2197(m, p)
	a = m.M
	q = p
x:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = c
	S = 8
	*(*int32)(unsafe.Add(a, uint32(q+S))) = S
	i = q
	goto b
v:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto y
	}
	al = Fn4137(m)
	a = m.M
	i = 0
	goto b
w:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		ak = Fn4137(m)
		a = m.M
		i = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < R {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = R + 1
z:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	q = h
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = T + 1
A:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	w = c
	x = d + 12
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = w & 1073741823
	U = int32(uint32(w) >> 30)
	if U != 0 {
		w = U
		x = x + 4
		goto B
	}
	i = d
	goto b
}
func Fn5348(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, D, E, p, F, d, q, r, s, i, G, t, u, k int32
	var e, v, H, I, J, l, w, x, f, y, b, K, g, L, z, N int32
	var j, A, B, C, h int32
	var O, P, Q, R, S, T int64
	_, _ = I, N
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 16810383
	o = Fn12685(m, n)
	a = m.M
	if -1 < o {
		goto h
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, E, 16900328)
	a = m.M
	d = D
i:
	if d == 0 {
		goto j
	}
	q = Fn4353(m, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	if q != 0 {
		e = q
		goto c
	}
j:
	i = Fn3052(m, 16810383)
	a = m.M
	if i != 0 {
		goto k
	}
	k = 0
l:
	if k != 0 {
		e = k
		goto c
	}
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if v == 20198044 {
		goto d
	}
	H = Fn2627(m, v, 20198044)
	a = m.M
	if H != 0 {
		goto d
	}
	I = Fn4136(m)
	a = m.M
	l = 0
m:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	f = 0
	if l == f {
		h = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if y == 0 {
		h = f
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	b = Fn2358(m, 44)
	a = m.M
	if b == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	g = Fn2372(m, 24)
	a = m.M
	if g != 0 {
		goto o
	}
	Fn2361(m, b)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn1132(m, L)
	a = m.M
	if z != 0 {
		j = z
		goto f
	}
	h = f
a:
	return h
h:
	p = 0
	F = Fn3050(m, n, o, 1, p, p)
	a = m.M
	d = F
	goto i
k:
	G = Fn4396(m, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	k = G
	goto l
d:
	J = *(*int32)(unsafe.Add(a, uint32(e+12)))
	l = J
	goto m
f:
	A = Fn2001(m, j, 284)
	a = m.M
	if A != 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		h = f
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		h = f
		goto a
	}
	Fn2144(m, j)
	a = m.M
	return 0
o:
	N = Fn2146(m, g, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	j = g
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 1
	h = A
	goto a
}
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ag, c, q, ah, ai, y, k, z, A, B, C, aj, D, E, ak int32
	var F, G, al, H, am, an, r, I, l, J, K, L, N, ao, O, P int32
	var ap, Q, R, aq, S, ar, as, s, at, g, t, au, T, U, V, u int32
	var av, v, b, aw, ax, ay, h, W, X, Y, az, n, o, aA, aB, i int32
	var aC, Z, p, aa, ab, f, aD, ac, ad, w, x, ae, j, af, aE, aF int32
	var d int32
	_, _ = aC, aD
	e = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	q = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if uint32(l2+-1) < 3 {
		goto n
	}
	ah = Fn4245(m, 16785308, l2, 1, 3)
	a = m.M
	if ah == 0 {
		d = e
		goto a
	}
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		g = q
		goto d
	}
	y = 4
	k = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	z = c + 12
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(k+y)))
	if B != 20189268 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if 15 < uint32(C) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj * (D - C&3)
	r = D
f:
	if r == 0 {
		d = e
		goto a
	}
	if l2 == 2 {
		g = q
		goto d
	}
	I = 8
	l = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	J = c + I
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if L != 20189268 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(N) {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l+12)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ao * (O - N&3)
	s = O
h:
	if s == 0 {
		d = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = at
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < t {
		u = t
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = au + t
	U = 0
	if U < T {
		goto p
	}
	V = U
q:
	u = V
o:
	if -1 < g {
		v = g
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = av + g
r:
	if v <= u {
		goto c
	}
	b = u
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aw <= b {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	h = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if h == 0 {
		d = e
		goto a
	}
	W = Fn2162(m, h, ai, 2)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if W < 1 {
		goto t
	}
	if 1029 < uint32(b+5) {
		goto u
	}
	j = b<<4 + 20252432
b:
	d = j
a:
	m.G0 = c + 16
	return d
e:
	E = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if E == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if ak == 0 {
		goto j
	}
	F = Fn505(m, k, 0)
	a = m.M
	if F != -1 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if G == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if al != 0 {
		H = 0
		goto v
	}
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = F
	H = 1
v:
	r = H
	goto f
j:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, A, an, 16943332)
	a = m.M
	r = am
	goto f
g:
	P = *(*int32)(unsafe.Add(a, uint32(L+48)))
	if P == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(P+132)))
	if ap == 0 {
		goto l
	}
	Q = Fn505(m, l, 0)
	a = m.M
	if Q != -1 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if R == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aq != 0 {
		S = 0
		goto w
	}
m:
	*(*int32)(unsafe.Add(a, uint32(J))) = Q
	S = 1
w:
	s = S
	goto h
l:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, K, as, 16943332)
	a = m.M
	s = ar
	goto h
p:
	V = T
	goto q
c:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4116(m, aF, 16784588)
	a = m.M
	d = aE
	goto a
t:
	if W != 0 {
		d = e
		goto a
	}
	af = b + 1
	if v != af {
		b = af
		goto s
	}
	goto c
u:
	if 2147483646 < uint32(b+1073741823) {
		goto x
	}
	az = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	if o == az {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))) = aB + -1
	Fn2197(m, o)
	a = m.M
	p = o
z:
	aa = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b ^ aa - aa
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(p+ab))) = int32(uint32(b)>>30)&2 | ab
	j = p
	goto b
x:
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto A
	}
	aD = Fn4137(m)
	a = m.M
	j = 0
	goto b
y:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		aC = Fn4137(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = Z + 1
B:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	p = i
	goto z
A:
	ac = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = ad + 1
C:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	w = f + 12
	x = b ^ ac - ac
D:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	ae = int32(uint32(x) >> 30)
	if ae != 0 {
		w = w + 4
		x = ae
		goto D
	}
	j = f
	goto b
}
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, e, g, r, s, t, K, L, u, l, v, N, n, O, P, j int32
	var Q, w, x, R, S, T, U, y, V, o, h, z, W, A, p, B int32
	var c, X, Y, Z, aa, ab, d, C, ac, D, i, q, b, ad, k, E int32
	var F, G, H, I, f int32
	_ = U
	J = m.G0
	e = J - 16
	m.G0 = e
	if l2 == 0 {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	if l4 == 0 {
		t = l2
		goto h
	}
d:
	g = 0
	r = 1
	s = Fn4244(m, l2, l3, g, l4, 20436000, r, r, g, g, e+4)
	a = m.M
	if s == g {
		f = g
		goto a
	}
	t = s
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = L * u
	v = l + 65535
	N = base.I32_div_s(v, int32(65536))
	n = 20198636
	if u == 0 {
		f = n
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	P = m.G0
	j = P - 16
	m.G0 = j
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if Q&2 != 0 {
		goto i
	}
	x = 16917258
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	U = Fn4103(m, T, x, j)
	a = m.M
	y = S
k:
	m.G0 = j + 16
	if v < 65536 {
		f = n
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(y+12)))
	o = 0
	h = 65536
	z = N
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	A = W + h
	p = A + -65536
	if h < l {
		goto m
	}
	B = l
n:
	c = B + o
	if -1 < c {
		goto o
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, Y, 16907759)
	a = m.M
	b = X
b:
	if b != 0 {
		goto p
	}
	f = 0
a:
	m.G0 = e + 16
	return f
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if w != 0 {
		y = w
		goto k
	}
	x = 16923433
	goto j
e:
	f = n
	goto a
p:
	ad = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = Fn873(m, ad, e+8, -2147483646, 0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if k != 0 {
		goto q
	}
	f = 0
	goto a
m:
	B = h
	goto n
o:
	if p == 0 {
		goto r
	}
	if c == 1 {
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[97]))))
		b = Z*24 + 20268852
		goto b
	}
r:
	if c == 0 {
		b = 20268832
		goto b
	}
	if !(uint32(c) < 2147483631) {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, ab, 16928966)
		a = m.M
		b = aa
		goto b
	}
	d = Fn2372(m, c+17)
	a = m.M
	if d == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = C + 1
t:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(ac)
	i = d
u:
	if p == 0 {
		q = i
		goto c
	}
	if c == 0 {
		q = i
		goto c
	}
	base.MemoryCopy(m, i+16, p, c)
	b = i
	goto b
c:
	b = q
	goto b
s:
	D = Fn4137(m)
	a = m.M
	if D != 0 {
		i = D
		goto u
	}
	q = 0
	goto c
q:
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
	I = z + -1
	if I != 0 {
		o = o + -65536
		h = h + 65536
		z = I
		goto l
	}
	goto e
	goto e
}
func Fn5614(m *base.Module, l0 int32) int64 {
	a := m.M
	var V, b, d, A, W, X, g, B, Y, Z, C, o, aa, i, h, ab int32
	var c, k, ac, p, D, ad, ae, af, E, F, q, G, ag, ah, e, f int32
	var ai, aj, H, r, ak, l, I, J, K, al, s, am, L, N, O, an int32
	var t, P, ao, u, Q, ap, R, aq, j, ar, v int32
	var as float64
	var at, au, w, S, x, n, y, T, z, av, U int64
	_, _, _, _ = ad, ae, ag, ah
	V = m.G0
	b = V - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d == 0 {
		goto h
	}
	A = l0 + 24
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
	X = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if Y&8 == X {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B+28)))
	C = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	if C != 0 {
		goto j
	}
i:
	o = 0
	aa = Fn850(m, g, d, o, o, o)
	a = m.M
	f = aa
k:
	if f != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = m.G0
	H = 16
	r = aj - H
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	Fn4120(m, 16981977, b, 0)
	a = m.M
	m.G0 = r + H
	w = 0
c:
	Q = l0 + 24
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + -1
	U = w
m:
	m.G0 = b + 32
	return U
h:
	R = b + 24
	aq = m.G0
	j = aq - 16
	m.G0 = j
	ar = Fn12324(m, 20130272, j)
	a = m.M
	if ar != 0 {
		goto n
	}
	S = 9223372036854775807
	x = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(x+9223372036) < 18446744073 {
		goto o
	}
	n = x>>63 ^ S
p:
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	y = base.I64_extend_i32_s(v)
	if v < 1 {
		goto q
	}
	if n <= y^9223372036854775807 {
		goto b
	}
	z = S
d:
	*(*int64)(unsafe.Add(a, uint32(R))) = z
r:
	m.G0 = j + 16
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = av
	goto m
j:
	i = 0
	h = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, i, i)
	a = m.M
	ab = m.G0
	c = ab - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h != 0 {
		goto s
	}
	if k == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ac != 0 {
		e = 0
		goto a
	}
t:
	p = 0
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == p {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	ad = Fn4108(m, g, D, 16878702, c+16)
	a = m.M
	e = p
a:
	m.G0 = c + 64
	f = e
	goto k
s:
	if k == 0 {
		e = h
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if af == 0 {
		e = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	q = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	ag = Fn4133(m, g, G, 16797469, c+48)
	a = m.M
	e = q
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ae = Fn4108(m, g, D, 16878656, c)
	a = m.M
	e = p
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	ah = Fn4133(m, g, G, 16797426, c+32)
	a = m.M
	e = q
	goto a
l:
	as = *(*float64)(unsafe.Add(a, uint32(l0+32)))
	if base.F64_gt(as, float64(0)) == 0 {
		goto w
	}
	ak = m.G0
	l = ak - 16
	m.G0 = l
	I = -1
	J = 8
	K = Fn1665(m, f, l+J, J, 19)
	a = m.M
	if K < 0 {
		s = I
		goto f
	}
	if uint32(K) < 9 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, al, 16803627)
	a = m.M
	s = I
f:
	m.G0 = l + 16
	L = s
y:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	if -1 < L {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	t = 16
	P = b + t
	ao = m.G0
	u = ao - t
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = P
	Fn4120(m, 16981977, P, 0)
	a = m.M
	m.G0 = u + t
	w = 0
	goto c
w:
	am = Fn4873(m, b+24, f, 0, 1000000000)
	a = m.M
	L = am
	goto y
x:
	at = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = at
	s = 0
	goto f
z:
	au = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = au
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	goto r
o:
	n = x * 1000000000
	goto p
b:
	z = n + y
	goto d
q:
	if v == 0 {
		goto b
	}
	T = int64(-9223372036854775807 - 1)
	if n < T-y {
		z = T
		goto d
	}
	goto b
	goto b
}
func Fn5641(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, Y, Z, k, p, d, l, q, r, aa, ab, s, t, c, u, ac int32
	var v, w, x, i, ad, y, z, A, B, C, ae, D, af, E, F, ag int32
	var G, h, e, H, n, I, J, ah, ai, K, L, b, N, aj, O, P int32
	var Q, R, j, ak, S, T, U, V, W, al, X, am, o int32
	var f int64
	_ = Z
	g = Fn2362(m, 128)
	a = m.M
	if g == 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[0]))
		Z = Fn1132(m, Y)
		a = m.M
		return 0
	}
	k = 0
	base.MemoryFill(m, g, k, int32(128))
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(p+64)))
	l = *(*int32)(unsafe.Add(a, uint32(d+84)))
	q = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if l&4 == k {
		t = q
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+444)))
	aa = *(*int32)(unsafe.Add(a, uint32(r+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = aa + ab
	t = q + s<<2 + (s+3)&-4 + 4
g:
	c = Fn4221(m, t, (int32(uint32(l)>>14)&1+base.B2i32(l&24 != k))<<3)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = d
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
h:
	Fn2197(m, c)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if ac&4 == 0 {
		goto b
	}
	Fn1893(m, c, d)
	a = m.M
b:
	if c == 0 {
		goto c
	}
	v = 8
	*(*int32)(unsafe.Add(a, uint32(c+24))) = v
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c+v))) = w
	x = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = x
	if x == w {
		goto i
	}
	i = c + -8
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad == 0 {
		goto j
	}
	Fn2141(m, c, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(p+60)))
	H = 0
	n = *(*int32)(unsafe.Add(a, uint32(e+84)))
	I = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if n&4 == H {
		L = I
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+444)))
	ah = *(*int32)(unsafe.Add(a, uint32(J+16)))
	ai = *(*int32)(unsafe.Add(a, uint32(J+12)))
	K = ah + ai
	L = I + K<<2 + (K+3)&-4 + 4
k:
	b = Fn4221(m, L, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != H))<<3)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
l:
	Fn2197(m, b)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aj&4 == 0 {
		goto e
	}
	Fn1893(m, b, e)
	a = m.M
e:
	if b != 0 {
		goto m
	}
	Fn2365(m, g)
	a = m.M
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		o = O
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		o = O
		goto a
	}
	Fn2144(m, h)
	a = m.M
	return 0
c:
	Fn2365(m, g)
	a = m.M
	return 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn1132(m, ag)
	a = m.M
	if G != 0 {
		h = G
		goto d
	}
	goto c
n:
	h = c
	goto d
j:
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	C = c + -4
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | ae&3
	D = y + 3824
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	goto n
a:
	return o
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 32
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = h
	R = 0
	base.MemoryFill(m, b+20, R, int32(80))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+104))) = f
	*(*int32)(unsafe.Add(a, uint32(b+100))) = -1
	*(*int64)(unsafe.Add(a, uint32(b+112))) = f
	*(*int64)(unsafe.Add(a, uint32(b+120))) = f
	*(*int64)(unsafe.Add(a, uint32(b+128))) = f
	*(*int64)(unsafe.Add(a, uint32(b+136))) = f
	*(*int64)(unsafe.Add(a, uint32(b+144))) = f
	*(*int64)(unsafe.Add(a, uint32(b+152))) = f
	j = b + -8
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak == R {
		goto o
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = b
	goto a
o:
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	W = b + -4
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | al&3
	X = S + 3824
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	goto p
}
func Fn5697(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, v, d, p, w, q, x, r, y, s, z, h, V, W, X int32
	var Y, A, i, Z, aa, ab, ac, B, j, ad, ae, af, ag, C, t, u int32
	var D, E, ah, F, G, H, ai, k, I, aj, ak, J, al, am, K, an int32
	var ao, ap, aq, e, L, N, ar, l, O, as, at, P, au, av, Q, aw int32
	var ax, ay, az, f, R, aA, n, S, aB, aC, T, aD, aE, U, aF, aG int32
	var aH, aI, g, aJ, c int32
	_, _, _ = ap, ay, aH
	o = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	v = Fn2642(m, o, 20440396, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+64))) = v
	d = -1
	if v == 0 {
		c = d
		goto a
	}
	p = 0
	w = Fn2642(m, p, 20440416, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+68))) = w
	if w == 0 {
		c = d
		goto a
	}
	q = 0
	x = Fn2642(m, q, 20440436, q, l0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+72))) = x
	if x == 0 {
		c = d
		goto a
	}
	r = 0
	y = Fn2642(m, r, 20440456, r, l0, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+56))) = y
	if y == 0 {
		c = d
		goto a
	}
	s = 0
	z = Fn2642(m, s, 20440476, s, l0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+60))) = z
	if z == 0 {
		c = d
		goto a
	}
	h = 20210848
	V = Fn2608(m, h)
	a = m.M
	if V != 0 {
		goto e
	}
	W = Fn2678(m, h)
	a = m.M
	if 0 <= W {
		goto e
	}
	A = -1
k:
	if A < 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+56)))
	Z = Fn2608(m, i)
	a = m.M
	if Z != 0 {
		goto f
	}
	aa = Fn2678(m, i)
	a = m.M
	if 0 <= aa {
		goto f
	}
	B = -1
l:
	if B < 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+60)))
	ad = Fn2608(m, j)
	a = m.M
	if ad != 0 {
		goto g
	}
	ae = Fn2678(m, j)
	a = m.M
	if 0 <= ae {
		goto g
	}
	C = -1
m:
	if C < 0 {
		c = d
		goto a
	}
	t = 0
	u = Fn4149(m, 16863696, t, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u == t {
		c = d
		goto a
	}
	D = 0
	E = Fn4149(m, 16863482, u, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = E
	if E == D {
		c = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	F = 0
	G = Fn4149(m, 16863458, ah, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = G
	if G == F {
		c = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = m.G0
	k = ai - 16
	m.G0 = k
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if I == 20198044 {
		goto h
	}
	aj = Fn2627(m, I, 20198044)
	a = m.M
	if aj != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ak, 16923486)
	a = m.M
	e = -1
b:
	m.G0 = k + 16
	if e < 0 {
		c = d
		goto a
	}
	L = 4
	N = *(*int32)(unsafe.Add(a, uint32(b+L)))
	ar = m.G0
	l = ar - 16
	m.G0 = l
	O = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	if O == 20198044 {
		goto i
	}
	as = Fn2627(m, O, 20198044)
	a = m.M
	if as != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, at, 16923486)
	a = m.M
	f = -1
c:
	m.G0 = l + 16
	if f < 0 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aA = m.G0
	n = aA - 16
	m.G0 = n
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S == 20198044 {
		goto j
	}
	aB = Fn2627(m, S, 20198044)
	a = m.M
	if aB != 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aC, 16923486)
	a = m.M
	g = -1
d:
	m.G0 = n + 16
	if g < 0 {
		c = d
		goto a
	}
	aJ = Fn5698(m, b)
	a = m.M
	c = aJ
a:
	return c
e:
	X = Fn2619(m, h)
	a = m.M
	Y = Fn4654(m, l0, X, h)
	a = m.M
	A = Y
	goto k
f:
	ab = Fn2619(m, i)
	a = m.M
	ac = Fn4654(m, l0, ab, i)
	a = m.M
	B = ac
	goto l
g:
	af = Fn2619(m, j)
	a = m.M
	ag = Fn4654(m, l0, af, j)
	a = m.M
	C = ag
	goto m
h:
	if H != 0 {
		goto n
	}
	J = -1
	al = Fn4117(m)
	a = m.M
	if al != 0 {
		e = J
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, am, 16986391)
	a = m.M
	e = J
	goto b
n:
	K = Fn2105(m, l0)
	a = m.M
	if K == 0 {
		an = *(*int32)(unsafe.Add(a, _consts[9]))
		ao = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = ao
		ap = Fn4103(m, an, 16964383, k)
		a = m.M
		e = -1
		goto b
	}
	aq = Fn1870(m, K, 16863704, H)
	a = m.M
	e = aq
	goto b
i:
	if N != 0 {
		goto o
	}
	P = -1
	au = Fn4117(m)
	a = m.M
	if au != 0 {
		f = P
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, av, 16986391)
	a = m.M
	f = P
	goto c
o:
	Q = Fn2105(m, l0)
	a = m.M
	if Q == 0 {
		aw = *(*int32)(unsafe.Add(a, _consts[9]))
		ax = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = ax
		ay = Fn4103(m, aw, 16964383, l)
		a = m.M
		f = -1
		goto c
	}
	az = Fn1870(m, Q, 16863490, N)
	a = m.M
	f = az
	goto c
j:
	if R != 0 {
		goto p
	}
	T = -1
	aD = Fn4117(m)
	a = m.M
	if aD != 0 {
		g = T
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aE, 16986391)
	a = m.M
	g = T
	goto d
p:
	U = Fn2105(m, l0)
	a = m.M
	if U == 0 {
		aF = *(*int32)(unsafe.Add(a, _consts[9]))
		aG = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(n))) = aG
		aH = Fn4103(m, aF, 16964383, n)
		a = m.M
		g = -1
		goto d
	}
	aI = Fn1870(m, U, 16863466, R)
	a = m.M
	g = aI
	goto d
}
func Fn5719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, e, f, r, s, t, T, u, U, v, V, W, X, Y, w, Z int32
	var aa, ab, ac, x, k, c, ad, ae, af, ag, b, y, ah, z, A, B int32
	var d, C, D, ai, o, E, aj, ak, g, F, G, al, p, l, H, am int32
	var n, an, I, ao, J, K, ap, aq, h, ar, i, L, N, O, P, Q int32
	var q, R, j int32
	_ = Y
	S = m.G0
	e = S - 16
	m.G0 = e
	if l2 == 0 {
		goto e
	}
	if l3 != 1 {
		goto e
	}
	if l4 == 0 {
		t = l2
		goto j
	}
e:
	f = 0
	r = 1
	s = Fn4244(m, l2, l3, f, l4, 20441064, r, r, f, f, e+12)
	a = m.M
	if s == f {
		j = f
		goto a
	}
	t = s
j:
	T = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	u = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if U != 0 {
		goto k
	}
	v = 4
	V = *(*int32)(unsafe.Add(a, uint32(u+v)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	Y = Fn4103(m, V, 17040097, e)
	a = m.M
	j = 0
a:
	m.G0 = e + 16
	return j
k:
	w = l0 + 76
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if Z != 0 {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, ab, 16950588)
		a = m.M
		j = aa
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	x = l0 + 32
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if -1 < c {
		goto l
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ae, 16907759)
	a = m.M
	d = ad
b:
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	if k == 0 {
		o = d
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		o = d
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto m
	}
	Fn2144(m, k)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	o = ai
f:
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = -1
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = E
	aj = Fn5637(m, u, l0, ac)
	a = m.M
	if aj < E {
		goto c
	}
	ak = m.G0
	g = ak - 16
	m.G0 = g
	F = l0 + 32
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	al = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if al == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if p == -1 {
		goto g
	}
	l = G + p
	H = l + 16
	am = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = am - p + -9
	if uint32(n) < 4 {
		goto n
	}
	an = 149
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l+21))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+17))) = n
o:
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = -1
g:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = J
	K = -1
	ap = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aq = Fn780(m, g+12, ap)
	a = m.M
	if aq < J {
		q = K
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		q = K
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = Fn862(m, ar, h)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if i == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	if i != 0 {
		goto p
	}
	Q = -1
q:
	q = Q
h:
	m.G0 = g + 16
	if q < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = 0
	j = 20198636
	goto a
l:
	if c == 0 {
		d = 20268832
		goto b
	}
	if !(uint32(c) < 2147483631) {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, ag, 16928966)
		a = m.M
		d = af
		goto b
	}
	b = Fn2372(m, c+17)
	a = m.M
	if b == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20154224
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = y + 1
s:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c+16))) = uint8(ah)
	A = b
t:
	B = A
u:
	d = B
	goto b
r:
	z = Fn4137(m)
	a = m.M
	if z != 0 {
		A = z
		goto t
	}
	B = 0
	goto u
c:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = R
	j = R
	goto a
n:
	if n == 0 {
		goto v
	}
	base.MemoryCopy(m, H, l+25, n)
v:
	I = l0 + 36
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + -9
	goto o
p:
	Q = 0
	goto q
}
func Fn5781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, C, b, r, D, E, F, G, H, I, J, c, h, s, K, i int32
	var L, k, N, t, u, l, v, w, O, n, P, x, Q, R, S, T int32
	var o, U, V, W, y, X, z, Y, Z, aa, ab, p, q, d, e, A int32
	var B, f, ac int32
	var g int64
	_, _ = T, Z
	j = 0
	C = m.G0
	b = C - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	if l2 == 2 {
		goto f
	}
	r = 2
	D = Fn4245(m, 16897003, l2, r, r)
	a = m.M
	if D == 0 {
		f = j
		goto a
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = Fn5774(m, E, F, b+60)
	a = m.M
	if G != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = H
h:
	q = 0
	if p == q {
		f = q
		goto a
	}
	d = p
	e = q
b:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		f = e
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		f = e
		goto a
	}
	Fn2144(m, d)
	a = m.M
	f = e
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == 0 {
		goto i
	}
	Fn515(m, b+16)
	a = m.M
i:
	m.G0 = b + 64
	return f
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = Fn516(m, I, b+16, 0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J != 0 {
		p = c
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = 20442512
	K = m.G0
	i = K - 16
	m.G0 = i
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if L&2 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h+448)))
	if k == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if N == s {
		o = k
		goto d
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(h+172)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 2 {
		goto c
	}
	l = t + 20
	v = u + -1
k:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if O&2 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(w+448)))
	if n == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if P == s {
		o = n
		goto d
	}
e:
	x = v + -1
	if x != 0 {
		l = l + 4
		v = x
		goto k
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = Fn4103(m, S, 16923199, i)
	a = m.M
	o = R
d:
	m.G0 = i + 16
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, W, 16947183)
		a = m.M
		d = c
		e = V
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+12)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if X != z {
		Y = *(*int32)(unsafe.Add(a, uint32(y+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		Z = Fn4103(m, Y, 16841453, b)
		a = m.M
		d = c
		e = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = Fn5782(m, c, aa, y)
	a = m.M
	d = c
	e = ab
	goto b
}
func Fn5887(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var k, s, b, z, A, d, B, C, e, D, E, c, l, n, o, F int32
	var G, f, g, h, i, j, t, p, H, I, J, u, q, K, r, v int32
	var w, x, y int32
	var L, N, O int64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	s = k << 2
	b = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	if uint32(k) < 3 {
		d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
		if k != 2 {
			e = d
		} else {
			if l1&3 != 0 {
				e = d
			} else {
				B = base.I32_rem_u_s(l1, int32(100))
				if B == 0 {
					C = base.I32_rem_u_s(l1, int32(400))
					if C != 0 {
						e = d
					} else {
						e = d + 1
					}
				} else {
					e = d + 1
				}
			}
		}
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
		f = b
		g = b
		h = e
		i = D
		j = E
	} else {
		if l1&3 != 0 {
			c = b
		} else {
			z = base.I32_rem_u_s(l1, int32(100))
			if z == 0 {
				A = base.I32_rem_u_s(l1, int32(400))
				if A != 0 {
					c = b
				} else {
					c = b + 1
				}
			} else {
				c = b + 1
			}
		}
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[99]))))
		if l1&3 != 0 {
			f = c
			g = b
			h = o
			i = l
			j = n
		} else {
			F = base.I32_rem_u_s(l1, int32(100))
			if F == 0 {
				G = base.I32_rem_u_s(l1, int32(400))
				if G != 0 {
					f = c
					g = b
					h = o
					i = l
					j = n
				} else {
					f = c
					g = b + 1
					h = o
					i = l
					j = n
				}
			} else {
				f = c
				g = b + 1
				h = o
				i = l
				j = n
			}
		}
	}
	t = -1
	p = l1 + t
	H = base.I32_div_s(p, int32(4))
	I = base.I32_div_s(p, int32(-100))
	J = base.I32_div_s(p, int32(400))
	u = p*365 + H + I + J
	q = 7
	K = base.I32_rem_s(u+f+q, q)
	r = base.I32_rem_s(base.I32_extend16_s(base.I32_extend8_s(j)+(K^t)), q)
	if r < 0 {
		v = r + q
	} else {
		v = r
	}
	w = v + i*7
	x = w + -6
	if h&255 < base.I32_extend8_s(x) {
		y = w + -13
	} else {
		y = x
	}
	L = int64(*(*int16)(unsafe.Add(a, uint32(l0+8))))
	N = int64(*(*int8)(unsafe.Add(a, uint32(l0+10))))
	O = int64(*(*int8)(unsafe.Add(a, uint32(l0+11))))
	return base.I64_extend_i32_s(u+base.I32_extend8_s(y)+g+-719163)*86400 + L*3600 + N*60 + O
}
func Fn6189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, F, G, i, H, b, o, I, c, j, p, J, q, r, f, k int32
	var s, t, u, v, w, K, x, y, L, l, N, O, g, P, z, A int32
	var e, d, Q, B, n, C, D, h int32
	var R, S int64
	_, _, _, _ = J, O, P, Q
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if E == 0 {
		goto c
	}
f:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, G, 16805622)
	a = m.M
	return F
c:
	i = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1+152)))
	b = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	if b == i {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = -1
	o = 8
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(I)
	c = l0 + o
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j != 0 {
		goto g
	}
	p = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
	if j != 0 {
		J = Fn4595(m, c, -1, 1)
		a = m.M
	}
	q = 12
	r = b + q
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	v = 16
	R = *(*int64)(unsafe.Add(a, uint32(l0+v)))
	*(*int64)(unsafe.Add(a, uint32(b+v))) = R
	w = 24
	K = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	*(*int32)(unsafe.Add(a, uint32(b+w))) = K
	x = 28
	S = *(*int64)(unsafe.Add(a, uint32(l0+x)))
	*(*int64)(unsafe.Add(a, uint32(b+x))) = S
	y = 36
	L = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	l = Fn8237(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+y))) = l
	if l == 0 {
		N = *(*int32)(unsafe.Add(a, _consts[0]))
		O = Fn1132(m, N)
		a = m.M
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = base.B2i32(g == 1)
	if g == 1 {
		goto j
	}
	z = g
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(z)
	if g == 1 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A&1 == 0 {
		goto e
	}
	e = A
l:
	if e&2 == 0 {
		goto m
	}
	Fn4674(m, c, 1904, c)
	a = m.M
d:
	if l == 0 {
		goto n
	}
	return b
a:
	return h
g:
	p = j
	goto h
j:
	z = 0
	goto k
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto e
m:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = base.B2i32(d == e&255)
	if d == e&255 {
		goto p
	}
	B = d
q:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
	if d == e&255 {
		goto d
	}
	if d&1 != 0 {
		e = d
		goto l
	}
	goto o
p:
	B = 0
	goto q
n:
	n = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		h = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		h = n
		goto a
	}
	Fn2144(m, b)
	a = m.M
	h = n
	goto a
}
func Fn6323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, q, V, r, s, W, X, Y, t, u, i, v, w, Z, x int32
	var aa, y, ab, ac, z, ad, A, j, ae, af, k, l, B, e, f, ag int32
	var ah, C, b, D, E, F, ai, G, H, I, J, K, n, L, aj, N int32
	var ak, g, o, O, P, Q, R, al, S, p, T, U, h int32
	c = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto h
	}
	q = 20198636
	V = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if V == q {
		h = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
a:
	h = 20198636
c:
	return h
h:
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if s != 20154224 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if W != 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if X != 20154224 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Y != 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = Fn779(m, c, t+1)
	a = m.M
	if -1 < u {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	if u < 0 {
		h = 0
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	*(*uint8)(unsafe.Add(a, uint32(Z+t+x))) = uint8(aa)
	goto a
b:
	l = 2
	B = 0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	if f == B {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = ah + -1
	Fn2197(m, f)
	a = m.M
	b = f
l:
	D = Fn2363(m, l, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = D
	if D != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	ai = Fn4137(m)
	a = m.M
	G = ai
n:
	g = G
o:
	if g != 0 {
		goto p
	}
	return 0
j:
	if s != 20187664 {
		goto b
	}
	y = 0
	if l1 == y {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+84)))
	if ac&33554432 == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	A = d + 8
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	if ad <= j {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = j + 1
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ae+j<<2))) = l1
	k = 0
g:
	if 0 <= k {
		goto a
	}
	h = y
	goto c
f:
	Fn4147(m, 16960581, 569)
	a = m.M
	k = -1
	goto g
r:
	af = Fn1566(m, d, l1)
	a = m.M
	k = af
	goto g
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
s:
	P = g + 12
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		S = Q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	S = al
t:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
	goto a
m:
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	n = b + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	L = b + -4
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aj&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	N = H + 3824
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	g = b
	goto o
k:
	C = Fn4220(m, 20187664)
	a = m.M
	if C == 0 {
		G = B
		goto n
	}
	b = C
	goto l
}
func Fn6564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, h, e, w, x, y, b, z, A, B, i, C, j, D, E, F int32
	var d, f, k, G, H, I, l, J, K, L, n, N, o, p, c, O int32
	var P, q, Q, r, s, R, S, t, T, u, g int32
	_, _ = C, F
	v = m.G0
	h = 16
	e = v - h
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&h != 0 {
		goto c
	}
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 != 20198636 {
		goto d
	}
	i = 16920033
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16897555
	C = Fn4103(m, z, 16847981, b)
	a = m.M
	m.G0 = b + 16
	g = 0
b:
	m.G0 = e + 16
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if j == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = Fn4103(m, E, 16941125, e)
	a = m.M
	g = D
	goto b
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+12)))
	i = B
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if f == 0 {
		goto i
	}
	if d&64 != 0 {
		goto j
	}
	n = 28
k:
	o = l1 + n
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1114111 < uint32(p) {
		q = 0
		goto m
	}
	c = p
a:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[102]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<8|c&127<<1)+uint32(_consts[103]))))
	q = P
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q*9)+uint32(_consts[104]))))
	r = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[105])))
	s = Fn12685(m, r)
	a = m.M
	if -1 < s {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, S, 16900328)
	a = m.M
	u = R
o:
	g = u
	goto b
h:
	if f == 0 {
		goto p
	}
	if d&64 != 0 {
		goto q
	}
	l = 28
r:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1+l))))
	c = J
	goto a
g:
	if f == 0 {
		goto s
	}
	if d&64 != 0 {
		goto t
	}
	k = 28
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	c = G
	goto a
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	c = I
	goto a
t:
	k = 20
	goto u
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	c = L
	goto a
q:
	l = 20
	goto r
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = N
	goto l
j:
	n = 20
	goto k
n:
	t = 0
	T = Fn3050(m, r, s, 1, t, t)
	a = m.M
	u = T
	goto o
}
func Fn6565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, h, e, w, x, y, b, z, A, B, i, C, j, D, E, F int32
	var d, f, k, G, H, I, l, J, K, L, n, N, o, p, c, O int32
	var P, q, Q, r, s, R, S, t, T, u, g int32
	_, _ = C, F
	v = m.G0
	h = 16
	e = v - h
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&h != 0 {
		goto c
	}
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 != 20198636 {
		goto d
	}
	i = 16920033
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16897534
	C = Fn4103(m, z, 16847981, b)
	a = m.M
	m.G0 = b + 16
	g = 0
b:
	m.G0 = e + 16
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if j == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = Fn4103(m, E, 16941036, e)
	a = m.M
	g = D
	goto b
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+12)))
	i = B
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if f == 0 {
		goto i
	}
	if d&64 != 0 {
		goto j
	}
	n = 28
k:
	o = l1 + n
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1114111 < uint32(p) {
		q = 0
		goto m
	}
	c = p
a:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[102]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<8|c&127<<1)+uint32(_consts[103]))))
	q = P
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q*9)+uint32(_consts[106]))))
	r = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[107])))
	s = Fn12685(m, r)
	a = m.M
	if -1 < s {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, S, 16900328)
	a = m.M
	u = R
o:
	g = u
	goto b
h:
	if f == 0 {
		goto p
	}
	if d&64 != 0 {
		goto q
	}
	l = 28
r:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1+l))))
	c = J
	goto a
g:
	if f == 0 {
		goto s
	}
	if d&64 != 0 {
		goto t
	}
	k = 28
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	c = G
	goto a
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	c = I
	goto a
t:
	k = 20
	goto u
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	c = L
	goto a
q:
	l = 20
	goto r
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = N
	goto l
j:
	n = 20
	goto k
n:
	t = 0
	T = Fn3050(m, r, s, 1, t, t)
	a = m.M
	u = T
	goto o
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, s, t, u, v, w, x, y, g, h, i, j, e, z, A int32
	var f, B, C, D, b, k, E, F, l, c, G, H, n, o, p, d int32
	if l3 != 0 {
		goto d
	}
	if l4 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if q == 0 {
		goto b
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, s, 16805884)
	a = m.M
	return r
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		v = *(*int32)(unsafe.Add(a, uint32(u+12)))
		w = *(*int32)(unsafe.Add(a, uint32(v+48)))
		Fn4116(m, w, 17016601)
		a = m.M
		return 0
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	switch x + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	C = *(*int32)(unsafe.Add(a, uint32(B+12)))
	D = *(*int32)(unsafe.Add(a, uint32(C+48)))
	Fn4116(m, D, 17004851)
	a = m.M
	return 0
a:
	return d
c:
	G = *(*int32)(unsafe.Add(a, uint32(g+44)))
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, H, G, c)
	a = m.M
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		d = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		d = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b != 0 {
		goto g
	}
	return 20198636
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	g = *(*int32)(unsafe.Add(a, uint32(y+12)))
	h = l0 + 44
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		c = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+44)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if e == 0 {
		goto h
	}
	if e != 20198636 {
		goto i
	}
h:
	z = Fn849(m, j)
	a = m.M
	f = z
j:
	if f != 0 {
		c = f
		goto c
	}
	return 0
i:
	A = Fn862(m, j, e)
	a = m.M
	f = A
	goto j
g:
	k = l0 + 58
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = E & 254
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(F)
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
	d = b
	goto a
}
func Fn6893(m *base.Module, l0 int32) {
	a := m.M
	var ab, ac, c, ad, t, ae, u, af, v, b, o, w, x, y, z, h int32
	var ag, A, B, f, d, ah, C, p, ai, aj, D, E, ak, q, F, g int32
	var al, G, i, r, H, I, e, J, K, j, L, am, an, N, ao, O int32
	var ap, aq, P, s, Q, ar, R, S, k, T, U, V, l, W, X, as int32
	var at, Y, n, Z, aa int32
	_, _, _ = ag, ah, aj
	ab = 0
	ac = m.G0
	c = ac - 32
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	t = ad + 88
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	u = l0 + 73
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(v)
	b = l0 + 72
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if o != 0 {
		goto j
	}
	w = v
k:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	if o != 0 {
		goto a
	}
	x = l0 + 68
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = base.B2i32(h == 1)
	if h == 1 {
		goto l
	}
	A = h
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	if h == 1 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if B&1 == 0 {
		goto h
	}
	f = B
n:
	if f&2 == 0 {
		goto o
	}
	Fn4674(m, b, 1904, b)
	a = m.M
g:
	if y == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, p)
	a = m.M
	ai = Fn12309(m, y)
	a = m.M
	aj = Fn12338(m, ai)
	a = m.M
	if p != 0 {
		goto p
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = o
	goto k
a:
	if af&255 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	D = 16
	E = c + D
	ak = m.G0
	q = ak - D
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	g = Fn3064(m, 16981614, E)
	a = m.M
	if g != 0 {
		goto q
	}
	j = -1
b:
	m.G0 = q + 16
	if j == 0 {
		goto i
	}
	L = 0
	am = *(*int32)(unsafe.Add(a, _consts[109]))
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if N == L {
		O = L
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = ao
r:
	ap = Fn4118(m, O, am)
	a = m.M
	if ap != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = l0
		aq = m.G0
		P = 16
		s = aq - P
		m.G0 = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
		Fn4120(m, 16981559, c, 0)
		a = m.M
		m.G0 = s + P
	}
i:
	Q = l0 + 36
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	Fn2365(m, ar)
	a = m.M
	S = l0 + 60
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	if k == R {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	V = l0 + 64
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = at + 88
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ae
	if n == as {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	m.G0 = c + 32
	return
l:
	A = z
	goto m
h:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto h
o:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ah = base.B2i32(d == f&255)
	if d == f&255 {
		goto t
	}
	C = d
u:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	if d == f&255 {
		goto g
	}
	if d&1 != 0 {
		f = d
		goto n
	}
	goto s
t:
	C = 0
	goto u
p:
	Fn4781(m, p)
	a = m.M
	goto a
q:
	al = *(*int32)(unsafe.Add(a, _consts[96]))
	if F != 0 {
		goto v
	}
	G = al
w:
	i = Fn3416(m, g, G, 1, l0, 0)
	a = m.M
	if i != 0 {
		goto x
	}
	e = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		j = e
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		j = e
		goto b
	}
	Fn2144(m, g)
	a = m.M
	j = e
	goto b
x:
	r = 0
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		e = r
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		e = r
		goto f
	}
	Fn2144(m, i)
	a = m.M
	e = r
	goto f
v:
	G = F
	goto w
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, R, b, S, y, T, U, z, A, g, V, W, c, X, k, Y int32
	var l, Z, B, n, aa, r, f, C, D, E, F, s, G, H, I, t int32
	var J, K, ab, h, L, ac, ad, ae, e, af, ag, ah, N, ai, u, aj int32
	var v, o, ak, al, O, P, am, Q, w, an, d, p, ao, ap, aq, q int32
	var i, ar int32
	var j int64
	_ = ai
	x = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	if uint32(l2+-1) < 3 {
		goto g
	}
	S = Fn4245(m, 16934281, l2, 1, 3)
	a = m.M
	if S == 0 {
		i = x
		goto c
	}
g:
	y = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = Fn516(m, T, b+16, y)
	a = m.M
	if U != 0 {
		i = y
		goto c
	}
	z = 0
	if l2 < 2 {
		v = z
		o = 20198636
		goto e
	}
	A = 20198636
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g != A {
		goto h
	}
	u = 0
i:
	if l2 == 2 {
		v = u
		o = A
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	v = u
	o = aj
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o == 20198636 {
		goto j
	}
	O = o
k:
	P = Fn3142(m, ak, al, O, v)
	a = m.M
	if P == 0 {
		i = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	Q = 16890631
	w = 0
	an = m.G0
	d = an - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	p = Fn4648(m, Q, w)
	a = m.M
	if p < w {
		q = w
		goto d
	}
	if p != 0 {
		goto l
	}
	q = 20198636
d:
	m.G0 = d + 16
	i = q
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ar == 0 {
		goto m
	}
	Fn515(m, b+16)
	a = m.M
m:
	m.G0 = b + 64
	return i
h:
	V = *(*int32)(unsafe.Add(a, uint32(g+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&16 == 0 {
		goto n
	}
	c = Fn3114(m, g, b+12)
	a = m.M
	if c == 0 {
		goto f
	}
	if c&3 == 0 {
		f = c
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X != 0 {
		goto o
	}
	L = c - c
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == ac {
		u = c
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4116(m, ad, 16867040)
	a = m.M
f:
	i = 0
	goto c
n:
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	if g != 20198636 {
		goto q
	}
	N = 16920033
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934281
	ai = Fn4103(m, af, 16847981, e)
	a = m.M
	m.G0 = e + 16
	goto f
b:
	L = h - c
	goto p
a:
	C = f + -5
	D = f + -4
s:
	E = 4
	F = C + E
	s = D + E
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = s
		goto s
	}
	I = F
	t = s
t:
	J = 1
	K = I + J
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ab != 0 {
		I = K
		t = t + J
		goto t
	}
	h = K
	goto b
o:
	k = c + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Y == 0 {
		h = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z == 0 {
		h = l
		goto b
	}
	B = 3
	n = c + B
	if n&B == 0 {
		f = n
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa == 0 {
		h = n
		goto b
	}
	r = c + 4
	if r&3 != 0 {
		h = r
		goto b
	}
	f = r
	goto a
q:
	ag = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	N = ah
	goto r
j:
	O = 0
	goto k
l:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	if p == 1 {
		ap = Fn4649(m, d+8, d+4)
		a = m.M
		q = ap
		goto d
	}
	aq = Fn4650(m, d+8, d+4, 0, p)
	a = m.M
	q = aq
	goto d
}
func Fn7337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, d, R, h, S, T, U, e, V, b, W, s, t, u, i, v int32
	var w, f, X, x, j, k, y, z, Y, l, A, B, Z, aa, g, ab int32
	var C, D, n, o, E, F, ac, p, G, H, I, J, q, K, r, L int32
	var ad, ae, N, O, af, ag, c, P int32
	Q = m.G0
	d = Q - 48
	m.G0 = d
	R = Fn516(m, l1, d+4, 8)
	a = m.M
	if 0 <= R {
		goto h
	}
	P = -1
i:
	m.G0 = d + 48
	return P
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4116(m, S, 17015398)
	a = m.M
	c = -1
a:
	Fn515(m, d+4)
	a = m.M
	P = c
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(T < 1) {
		U = *(*int32)(unsafe.Add(a, _consts[110]))
		Fn4116(m, U, 16946906)
		a = m.M
		c = -1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		c = 0
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = V + e
	W = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(b) <= uint32(W) {
		goto k
	}
	if b < 0 {
		goto l
	}
	s = 8
	t = l0 + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	i = *(*int32)(unsafe.Add(a, uint32(u+s)))
	if uint32(int32(uint32(i)>>1)) <= uint32(b) {
		goto m
	}
	f = b + 1
e:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if X == 1 {
		goto n
	}
	x = 0
	j = Fn740(m, x, f)
	a = m.M
	if j == x {
		goto b
	}
	k = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if y == 0 {
		goto o
	}
	z = 16
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, j+z, Y+z, y)
o:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
	g = 0
d:
	if !(0 <= g) {
		c = -1
		goto a
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = l0 + 16
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	if q <= r {
		N = q
		O = J
		goto p
	}
	L = q - r
	if L == 0 {
		goto q
	}
	base.MemoryFill(m, J+r+16, int32(0), L)
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = ad
	O = ae
p:
	if e == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, O+N+16, af, e)
r:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(b) <= uint32(ag) {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = b
	c = e
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab == 1 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(C) < uint32(b) {
		goto s
	}
	D = C
t:
	n = Fn740(m, 0, D)
	a = m.M
	if n != 0 {
		goto u
	}
	I = -1
v:
	if 0 <= I {
		goto f
	}
	c = -1
	goto a
b:
	g = -1
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aa, 16929141)
	a = m.M
	goto b
m:
	if !(uint32(i) <= uint32(b)) {
		g = 0
		goto d
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(i), float64(1.125)), base.F64_convert_i32_u(b)) != 0 {
		goto w
	}
	v = 3
	if uint32(b) < 9 {
		goto x
	}
	w = 6
y:
	f = int32(uint32(b)>>(uint(v)%32)) + b + w
	goto e
w:
	f = b + 1
	goto e
x:
	w = v
	goto y
c:
	g = 0
	goto d
n:
	Z = Fn779(m, t, f)
	a = m.M
	if Z < 0 {
		goto b
	}
	goto c
s:
	D = b
	goto t
u:
	o = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if E == 0 {
		goto z
	}
	F = 16
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, n+F, ac+F, E)
z:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	if H != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	I = 0
	goto v
}
func Fn7787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, u, g, h, v, Z, i, aa, l, ab, w, x, n, y, z, ac int32
	var o, ad, A, ae, af, ag, ah, p, B, b, ai, C, D, aj, ak, q int32
	var E, F, r, al, d, s, am, an, ao, G, H, e, ap, I, J, aq int32
	var K, ar, L, N, as, O, P, Q, at, f, R, S, T, j, k, t int32
	var U, V, au, av, W, X, c int32
	_, _ = ah, as
	Y = m.G0
	u = 16
	g = Y - u
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = 20495724
	Z = m.G0
	i = Z - u
	m.G0 = i
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if aa&2 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(h+448)))
	if l == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if ab == v {
		p = l
		goto f
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(h+172)))
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if x < 2 {
		goto e
	}
	n = w + 20
	y = x + -1
m:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z+85))))
	if ac&2 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(z+448)))
	if o == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o+44)))
	if ad == v {
		p = o
		goto f
	}
g:
	A = y + -1
	if A != 0 {
		n = n + 4
		y = A
		goto m
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = Fn4103(m, ag, 16923199, i)
	a = m.M
	p = af
f:
	m.G0 = i + 16
	B = *(*int32)(unsafe.Add(a, uint32(p+12)))
	b = Fn7788(m, l0, B)
	a = m.M
	if b != 0 {
		goto n
	}
	c = 0
a:
	m.G0 = g + 16
	return c
n:
	ai = Fn2162(m, l1, 20277904, 2)
	a = m.M
	switch ai + 1 {
	case 0:
		goto o
	default:
	case 2:
		c = b
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if aj == ak {
		goto p
	}
	q = Fn2161(m, l0, l1, b, 0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E <= 1073741823 {
		goto q
	}
	c = q
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(C <= 1073741823) {
		c = 0
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = 0
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
p:
	r = g + 12
	al = m.G0
	d = al - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s == 20193232 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if am&536870912 != 0 {
		goto b
	}
	an = Fn2627(m, s, 20193232)
	a = m.M
	if an != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
h:
	m.G0 = d + 16
	if t == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = au
	goto a
q:
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = q
	goto a
r:
	av = Fn2161(m, l0, l1, b, 0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	c = av
	goto a
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ao != 20225472 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if G != -1 {
		Q = G
		goto k
	}
s:
	H = Fn2165(m, l1)
	a = m.M
	if H != -1 {
		Q = H
		goto k
	}
	e = Fn4125(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	if ap == I {
		goto t
	}
	Fn4105(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
	goto h
k:
	at = Fn1781(m, b, l1, Q, d+12)
	a = m.M
	if at != -3 {
		goto u
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	t = k
	goto h
t:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J != 20193232 {
		goto v
	}
	L = 17036955
	N = I
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	as = Fn4103(m, N, L, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
v:
	aq = Fn2627(m, J, 20193232)
	a = m.M
	if aq != 0 {
		goto x
	}
	K = 17036996
y:
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	L = K
	N = ar
	goto w
x:
	K = 17036955
	goto y
u:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		R = 0
		j = R
		k = R
		goto d
	}
	S = 1
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		j = f
		k = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	j = f
	k = S
	goto d
}
func Fn7880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 0 {
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == l0 {
		goto c
	}
	c = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if h == 0 {
		goto e
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j == 0 {
		goto f
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if l == 0 {
		goto g
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
g:
	if g != l0 {
		c = g
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if o == 0 {
		goto h
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if q == 0 {
		goto i
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if s == 0 {
		goto j
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if u == 0 {
		goto k
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if w == 0 {
		goto l
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if y == 0 {
		goto m
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn7925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, d, e, R, S, j, c, k, l, n, T, o, p, q, r int32
	var s, g, t, U, u, V, b, v, W, w, x, X, Y, y, Z, aa int32
	var z, A, ab, ac, B, ad, ae, C, D, af, ag, E, ah, ai, F, G int32
	var aj, ak, H, al, am, I, J, an, ao, K, ap, aq, L, N, ar, as int32
	var O, at, P, Q, h int32
	f = 12
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	if e == i {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = S + -1
	Fn2197(m, e)
	a = m.M
	c = e
e:
	k = Fn2363(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	if k != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	T = Fn4137(m)
	a = m.M
	o = T
g:
	b = o
h:
	if b == 0 {
		return 0
	}
	v = 0
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	w = Fn3052(m, W)
	a = m.M
	if w == 0 {
		goto a
	}
	x = b + 12
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	Y = *(*int32)(unsafe.Add(a, _consts[112]))
	y = Fn3052(m, Y)
	a = m.M
	if y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = y
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	z = Fn3052(m, aa)
	a = m.M
	if z == 0 {
		goto a
	}
	A = b + 12
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = z
	ac = *(*int32)(unsafe.Add(a, _consts[114]))
	B = Fn3052(m, ac)
	a = m.M
	if B == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = B
	ae = *(*int32)(unsafe.Add(a, _consts[115]))
	C = Fn3052(m, ae)
	a = m.M
	if C == 0 {
		goto a
	}
	D = b + 12
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(af+16))) = C
	ag = *(*int32)(unsafe.Add(a, _consts[116]))
	E = Fn3052(m, ag)
	a = m.M
	if E == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ah+20))) = E
	ai = *(*int32)(unsafe.Add(a, _consts[117]))
	F = Fn3052(m, ai)
	a = m.M
	if F == 0 {
		goto a
	}
	G = b + 12
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(aj+24))) = F
	ak = *(*int32)(unsafe.Add(a, _consts[118]))
	H = Fn3052(m, ak)
	a = m.M
	if H == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(al+28))) = H
	am = *(*int32)(unsafe.Add(a, _consts[119]))
	I = Fn3052(m, am)
	a = m.M
	if I == 0 {
		goto a
	}
	J = b + 12
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(an+32))) = I
	ao = *(*int32)(unsafe.Add(a, _consts[120]))
	K = Fn3052(m, ao)
	a = m.M
	if K == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ap+36))) = K
	aq = *(*int32)(unsafe.Add(a, _consts[121]))
	L = Fn3052(m, aq)
	a = m.M
	if L == 0 {
		goto a
	}
	N = b + 12
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(ar+40))) = L
	as = *(*int32)(unsafe.Add(a, _consts[122]))
	O = Fn3052(m, as)
	a = m.M
	if O == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(at+44))) = O
	h = b
c:
	return h
f:
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	t = c + -4
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | U&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	u = p + 3824
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	b = c
	goto h
d:
	j = Fn4220(m, 20187664)
	a = m.M
	if j == 0 {
		o = i
		goto g
	}
	c = j
	goto e
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		h = v
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		h = v
		goto c
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn8093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, j, e, s, t, k, l, h, f, n, u, v, o, w, x int32
	var b, y, z, g, p, i, c int32
	var q int64
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != l0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 31 < uint32(t+-16180) {
		c = d
		goto a
	}
	if -1 < l1 {
		goto c
	}
	if uint32(l1) < 4294967281 {
		c = d
		goto a
	}
	k = 0
	h = k
	f = k - l1
d:
	if uint32(f+-8) < 8 {
		goto e
	}
	if f != 0 {
		c = d
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if n == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if u != f {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if x == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != l0 {
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(z+-16180) {
		c = d
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p & 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = -4294967295
	i = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	c = g
a:
	return c
c:
	if uint32(l1) < 48 {
		goto i
	}
	l = l1
j:
	h = int32(uint32(l1)>>4) + 5
	f = l
	goto d
i:
	l = l1 & 15
	goto j
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[j].(func(*base.Module, int32, int32))(m, v, n)
	a = m.M
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == o {
		c = d
		goto a
	}
	goto b
	goto b
}
func Fn8104(m *base.Module, l0 int32) {
	a := m.M
	var x, d, e, h, i, y, j, z, A, k, l, b, f, n, o, B int32
	var p, C, D, q, E, c, g, r, s, F, t, G, H, u, v, I int32
	var J, K, w int32
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	e = int32(int64(x) | int64(int32(2)<<(uint(d)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(e)
	if d < 14 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + i
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + i
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(j+z))) = uint8(A)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	l = int32(base.Ui32(int32(2)) >> (uint(16-k) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(l)
	b = k + -13
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = b
	if b < 10 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + o
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n+B))) = uint8(f)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + o
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(p+C))) = uint8(D)
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(q)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	c = E + -9
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = c
	if c != 16 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + s
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(g)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + s
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(t+G))) = uint8(H)
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(u)
	w = u
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = w
g:
	return
a:
	b = d + 3
	f = e
	goto b
c:
	c = b + 7
	g = f
	goto d
e:
	if c < 8 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(v+I))) = uint8(g)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	w = K + -8
	goto f
}
func Fn8195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, K, L, N, O, P, Q, R, S, u, T, U, V, W int64
	var X, b, v, Y, Z, d, w, x, e, p, y, z, A, B, aa, f int32
	var j, C, g, ab, k, ac, ad, ae, q, D, r, E, af, ag, F, ah int32
	var h, l, G, i, ai, n, aj, ak, al, s, H, t, I, am, an, J int32
	var ao int32
	c = 0
	X = m.G0
	b = X - 192
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	u = o & 63
	w = base.I32_wrap_i64(u)
	if u == c {
		goto c
	}
	x = w
d:
	if o != 0 {
		goto e
	}
	e = w
f:
	if e == 0 {
		goto g
	}
	p = e & 63
	if p != 0 {
		goto h
	}
	y = 64
i:
	if e != 0 {
		goto j
	}
	z = p
k:
	base.MemoryCopy(m, b+128, Z+e-z, e)
g:
	A = 1
	B = b + 128
	Fn8190(m, b+64, b, A, Y&A, o, B)
	a = m.M
	aa = m.G0
	f = aa - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	j = base.I32_wrap_i64(int64(64))
	if j == 0 {
		goto a
	}
	C = j & 3
	if uint32(j) < 4 {
		D = 0
		goto l
	}
	g = 0
m:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+g))) = uint8(k)
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ac+g+1))) = uint8(k)
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ad+g+2))) = uint8(k)
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ae+g+3))) = uint8(k)
	q = g + 4
	if j&-4 != q {
		g = q
		goto m
	}
	if C == 0 {
		goto a
	}
	D = q
l:
	r = D
	E = C
n:
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af+r))) = uint8(ag)
	F = E + -1
	if F != 0 {
		r = r + 1
		E = F
		goto n
	}
a:
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	if v == 0 {
		goto o
	}
	base.MemoryCopy(m, l1, b+128, v)
o:
	ah = m.G0
	h = ah - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 128
	l = base.I32_wrap_i64(int64(32))
	if l == 0 {
		goto b
	}
	G = l & 3
	if uint32(l) < 4 {
		H = 0
		goto p
	}
	i = 0
q:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+i))) = uint8(n)
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aj+i+1))) = uint8(n)
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+i+2))) = uint8(n)
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+i+3))) = uint8(n)
	s = i + 4
	if l&-4 != s {
		i = s
		goto q
	}
	if G == 0 {
		goto b
	}
	H = s
p:
	t = H
	I = G
r:
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(am+t))) = uint8(an)
	J = I + -1
	if J != 0 {
		t = t + 1
		I = J
		goto r
	}
b:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	m.G0 = b + 192
	return ao
c:
	x = 64
	goto d
e:
	e = x
	goto f
h:
	y = p
	goto i
j:
	z = y
	goto k
}
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, h, b, i, j, N, O, P, Q, R, S, k, T, w, x, U int32
	var V, W, l, f, n, d, X, o, y, z, Y, Z, aa, c, A, g int32
	var B, p, q, C, ab, D, ac, ad, ae, r, E, F, G, H, af, ag int32
	var ah, s, t, I, ai, u, aj, J, ak, K, v, e int32
	L = m.G0
	h = L - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	i = b + 80
	j = b + 92
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N != 0 {
		goto b
	}
	O = Fn8251(m, i)
	a = m.M
	if O == 0 {
		goto i
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(b+88)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, h+12, l3, j, P)
	a = m.M
	if uint32(R) < 2 {
		goto j
	}
	S = Fn8251(m, i)
	a = m.M
	if S != 0 {
		goto b
	}
i:
	e = 0
a:
	m.G0 = h + 16
	return e
j:
	k = 0
	T = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if T == k {
		e = k
		goto a
	}
	w = b + 92
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if x != U {
		l = x
		goto k
	}
	V = Fn8251(m, i)
	a = m.M
	if V == 0 {
		e = k
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	l = W
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = l + 1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if n == f {
		e = f
		goto a
	}
	d = Fn8252(m, l0, b+20, n, 44)
	a = m.M
	if d == 0 {
		e = f
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if X != 0 {
		goto l
	}
	o = l0
m:
	y = *(*int32)(unsafe.Add(a, uint32(o+516)))
	if y != 0 {
		o = y
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(d+32))) = 0
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d+40))) = o
	*(*int32)(unsafe.Add(a, uint32(d+24))) = z
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y == n {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+96)))
	*(*int32)(unsafe.Add(a, uint32(b+92))) = Z
o:
	e = d
	goto a
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aa
	c = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 0
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+g))))
	if B == 0 {
		goto c
	}
	if B != 58 {
		goto q
	}
	if g == 0 {
		goto d
	}
	p = c + 92
	q = A
	C = g
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if D != ac {
		r = D
		goto e
	}
	ad = Fn8251(m, c+80)
	a = m.M
	if ad != 0 {
		goto s
	}
	v = 0
f:
	if v == 0 {
		e = f
		goto a
	}
	goto o
q:
	g = g + 1
	goto p
g:
	v = K
	goto f
c:
	K = 1
	goto g
d:
	G = c + 92
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	af = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if H != af {
		s = H
		goto h
	}
	ag = Fn8251(m, c+80)
	a = m.M
	if ag != 0 {
		goto t
	}
	v = 0
	goto f
e:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = r + E
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ab)
	F = C + -1
	if F != 0 {
		q = q + E
		C = F
		goto r
	}
	goto d
s:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	r = ae
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(G))) = s + 1
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	I = c + 96
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	u = Fn8252(m, l0, c+60, ai, 8)
	a = m.M
	if u == t {
		K = t
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if aj != J {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+92)))
	*(*int32)(unsafe.Add(a, uint32(c+96))) = ak
v:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = u
	goto c
t:
	ah = *(*int32)(unsafe.Add(a, uint32(c+92)))
	s = ah
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(c+92))) = J
	goto v
}
func Fn8599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, l, n, o, p, q, f, r, s, B, C, t, g, D, E int32
	var F, G, d, u, v, H, I, J, K, h, w, L, x, b, N, y int32
	var e, i, z, j, k int32
	var O, P, Q, R, S, T, U, V int64
	A = m.G0
	c = A - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if l == 0 {
		goto d
	}
	n = 20309452
	o = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l2, n, 0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[127])) = q
	if q != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
a:
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	k = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 48
	return
f:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	t = C + 88
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = B
	if g == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, _consts[128]))
	if E == 2 {
		goto i
	}
	F = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = F
	v = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	H = *(*int32)(unsafe.Add(a, _consts[128]))
	if H != 2 {
		goto j
	}
	Fn4273(m, v)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = u
	J = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if J == I {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 16
i:
	K = *(*int32)(unsafe.Add(a, _consts[131]))
	if D == K {
		goto f
	}
	h = c + 8
	w = 0
	L = m.G0
	x = 48
	b = L - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(w)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(N)
	Fn11411(m, b+36, b+47)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = R
	m.G0 = b + x
k:
	j = c + 8
	S = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	k = 1
	goto b
d:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(f))) = 19765771
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765796
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	k = s
	goto b
h:
	y = 8
	e = c + y
	i = Fn12722(m, y)
	a = m.M
	if i != 0 {
		goto l
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, d+4)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765396
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	goto k
}
func Fn8663(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, p, e, f, g, q, r, F, s, h, i, j, t, u int32
	var v, k, l, w, x, y, z, A, n, B, o, C, D, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == d {
	} else {
		if 8 < uint32(c) {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			s = b
			h = F + b<<2
			for {
				i = s + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
				j = *(*int32)(unsafe.Add(a, uint32(h)))
				t = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < t {
				} else {
					u = t + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = u
					if u != 0 {
					} else {
						Fn2144(m, j)
						a = m.M
					}
				}
				if d != i {
					s = i
					h = h + 4
					continue
				}
				break
				break
			}
		} else {
			p = b
			e = b<<2 + l0 + 4
			for {
				f = p + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
				g = *(*int32)(unsafe.Add(a, uint32(e)))
				q = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < q {
				} else {
					r = q + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = r
					if r != 0 {
					} else {
						Fn2144(m, g)
						a = m.M
					}
				}
				if d != f {
					p = f
					e = e + 4
					continue
				}
				break
				break
			}
		}
	}
	if 8 < uint32(c) {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if A == 0 {
		} else {
			n = z
			B = A
			for {
				o = *(*int32)(unsafe.Add(a, uint32(n)))
				C = *(*int32)(unsafe.Add(a, uint32(o)))
				if 1073741823 < C {
				} else {
					D = C + -1
					*(*int32)(unsafe.Add(a, uint32(o))) = D
					if D != 0 {
					} else {
						Fn2144(m, o)
						a = m.M
					}
				}
				E = B + -1
				if E != 0 {
					n = n + 4
					B = E
					continue
				}
				break
				break
			}
		}
		Fn12726(m, z)
		a = m.M
	} else {
		if c == 0 {
		} else {
			v = c
			k = l0 + 4
			for {
				l = *(*int32)(unsafe.Add(a, uint32(k)))
				w = *(*int32)(unsafe.Add(a, uint32(l)))
				if 1073741823 < w {
				} else {
					x = w + -1
					*(*int32)(unsafe.Add(a, uint32(l))) = x
					if x != 0 {
					} else {
						Fn2144(m, l)
						a = m.M
					}
				}
				y = v + -1
				if y != 0 {
					v = y
					k = k + 4
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn8678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, g, c, o, e, p, h, i, j, q, r, s, t, u int32
	var v, w, x, y, z, A, B, k, C, D, E, F, f, G, H, I int32
	var J, K, L, N, d, O int32
	var P, Q int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n != 0 {
		d = 1
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if o&128 != 0 {
		goto b
	}
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g & e
	if h != 0 {
		goto c
	}
	i = 19630303
d:
	if h != 0 {
		goto e
	}
	j = 3
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, i, j)
	a = m.M
	if s != 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, l1, l2)
	a = m.M
	if w != 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776222, 2)
	a = m.M
	if A != 0 {
		d = e
		goto a
	}
	B = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, c)
	a = m.M
	d = B
a:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	m.G0 = b + 32
	return l0
b:
	k = 1
	if g&k != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630306, 3)
	a = m.M
	if F != 0 {
		d = k
		goto a
	}
g:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	G = Fn9216(m, b, l1, l2)
	a = m.M
	if G != 0 {
		d = f
		goto a
	}
	H = Fn9216(m, b, 19776222, 2)
	a = m.M
	if H != 0 {
		d = f
		goto a
	}
	I = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if I != 0 {
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19630309, 2)
	a = m.M
	d = N
	goto a
c:
	i = 19774836
	goto d
e:
	j = 2
	goto f
}
func Fn8687(m *base.Module, l0 int32) {
	a := m.M
	var q, h, r, i, S, s, t, T, U, V, u, W, X, j, Y, v int32
	var Z, aa, ab, f, k, w, ac, x, y, z, A, B, C, ad, l, n int32
	var D, E, F, ae, af, G, g, H, I, b, J, e, K, L, ag, c int32
	var N, ah, d, ai, o, p, O, P, Q, R, aj, ak int32
	_, _ = ac, aj
	q = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h == 0 {
		goto g
	}
	r = -4
	i = l0 + r
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	s = S & r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	t = h + 4
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = T&3 | s
	U = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	u = V + 3824
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W + -1
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X & 1
g:
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	if j <= -1 {
		goto h
	}
	Y = 0
	v = j + 1
	*(*int32)(unsafe.Add(a, _consts[129])) = v
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if Z == Y {
		G = v
		goto i
	}
	aa = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	k = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if k == 1 {
		goto j
	}
	w = k
k:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(w)
	if k != 1 {
		goto a
	}
	ac = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(x)
	if x == y {
		goto l
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[134]))
	if A == z {
		goto m
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[135]))
	ad = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, _consts[136])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[134])) = B
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(B)
	l = z
n:
	n = *(*int32)(unsafe.Add(a, uint32(C+l)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	F = l + 4
	if A<<2 != F {
		l = F
		goto n
	}
	if ad == 0 {
		goto a
	}
	Fn12725(m, C)
	a = m.M
a:
	m.G0 = f + 16
	af = *(*int32)(unsafe.Add(a, _consts[129]))
	G = af
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < G {
		goto o
	}
	Fn8601(m, g)
	a = m.M
b:
	b = *(*int32)(unsafe.Add(a, _consts[132]))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto q
	}
	if b == 20217688 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K != 0 {
		p = K
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if L != 0 {
		p = L
		goto c
	}
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765632
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = ak + -1
	return
q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = m.G0
	o = ai - 16
	m.G0 = o
	if j != -1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, o+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = aa
	goto k
m:
	ae = 0
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(ae)
	goto a
l:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if N != 0 {
		p = N
		goto c
	}
	ah = m.G0
	d = ah - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8919(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, f, b, e, g, n, h, i, c, o, p, j, z, A, k, q int32
	var l, r, s, t, B, C, u, v, w, x, D, d, E int32
	var F, G, H, I int64
	y = m.G0
	f = y - 16
	m.G0 = f
	b = Fn12723(m, 48)
	a = m.M
	if b == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto f
	}
	g = 0
	u = g
	v = 19767288
	w = g
	x = g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	F = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	m.G0 = f + 16
	return b
b:
	Fn11121(m, c, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = m.G0
	d = D - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19643026
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11121(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = e + 1
	if 1073741822 < uint32(n) {
		goto a
	}
	h = (n<<2 + 4) & -8
	i = e + 9
	c = h + i
	if uint32(c) < uint32(h) {
		goto a
	}
	if 2147483640 < uint32(c) {
		goto a
	}
	if c != 0 {
		goto h
	}
	q = 8
i:
	l = q + h
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto j
	}
	base.MemoryCopy(m, l, r, i)
j:
	s = e<<2 + 4
	if s == 0 {
		goto k
	}
	t = (e ^ -1) << 2
	base.MemoryCopy(m, l+t, r+t, s)
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = e
	v = l
	w = C
	x = B
	goto g
h:
	if 7 < uint32(c) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		p = 28
		goto c
	}
	if uint32(c) <= 4294967224 {
		goto m
	}
	j = 48
d:
	if j != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = z
n:
	if k == 0 {
		goto b
	}
	q = k
	goto i
l:
	A = Fn12723(m, c)
	a = m.M
	k = A
	goto n
c:
	j = p
	goto d
o:
	if o != 0 {
		goto p
	}
	j = 48
	goto d
m:
	o = Fn12731(m, 16, c)
	a = m.M
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = o
	p = 0
	goto c
}
func Fn9228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, i, z, A, c, j, k, B, C, D, E, l int32
	var F, G, H, I, d, e, n, J, h, g, K, L, N, O, P, Q int32
	var o, p, q, R, f, S, r, T, U, V, W, X, s, Y, Z, t int32
	var u, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	_ = w
	v = m.G0
	b = v - 64
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	w = 0
	ac = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	x = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if x == 2 {
		l = 20514676
		goto g
	}
	y = 20514672
	i = b + 4
	z = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = z
	k = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	ad = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	C = *(*int32)(unsafe.Add(a, _consts[138]))
	if C != 2 {
		goto h
	}
	Fn4273(m, k)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = j
	E = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if E == D {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = c + 32
	l = 20514676
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9339(m, b+16, F, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
a:
	m.G0 = b + 64
	return
f:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ab)
	goto a
h:
	Fn8670(m, y, c+8)
	a = m.M
	goto c
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	e = Fn3114(m, d, b+4)
	a = m.M
	if e != 0 {
		goto k
	}
	n = b + 24
	J = m.G0
	h = J - 16
	m.G0 = h
	g = Fn4125(m)
	a = m.M
	if g == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, _consts[128]))
	if L == 2 {
		goto m
	}
	Fn8564(m, h+15)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, _consts[131]))
	if K == N {
		goto n
	}
	Fn8565(m, n, g)
	a = m.M
o:
	m.G0 = h + 16
	ai = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ak
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		goto d
	}
	goto a
j:
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aa)
	goto a
d:
	Fn2144(m, d)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = m.G0
	f = R - 16
	m.G0 = f
	switch q + -7 {
	case 0:
		goto p
	default:
	case 5:
		goto q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	s = 8
	Fn9351(m, l0+s, 17052175, f+s)
	a = m.M
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Y)
b:
	m.G0 = f + 16
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	goto d
n:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8566(m, n)
	a = m.M
	goto o
r:
	Z = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Z)
	goto b
q:
	al = *(*int64)(unsafe.Add(a, uint32(e)))
	am = int64(*(*uint32)(unsafe.Add(a, uint32(e+8))))
	if al^7162257679030446445|(am^1935961711) == 0 {
		goto r
	}
	goto e
p:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	r = e + 3
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if S^946828137|(T^825243192) == 0 {
		U = 0
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(U)
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if V^1868785011|(W^1935961711) != 0 {
		goto e
	}
	X = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(X)
	goto b
}
func Fn9230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, i, y, z, c, j, k, A, B, C, D, l int32
	var E, F, G, H, d, e, n, I, h, g, J, K, L, N, O, P int32
	var o, p, q, Q, f, R, S, T, U, V, W, X, r, Y, Z, s int32
	var t, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak int64
	_ = v
	u = m.G0
	b = u - 64
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	v = 0
	ac = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if w == 2 {
		l = 20514932
		goto g
	}
	x = 20514928
	i = b + 4
	y = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = y
	k = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	if B != 2 {
		goto h
	}
	Fn4273(m, k)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = j
	D = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if D == C {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = c + 32
	l = 20514932
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9339(m, b+16, E, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
a:
	m.G0 = b + 64
	return
f:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ab)
	goto a
h:
	Fn8670(m, x, c+8)
	a = m.M
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	e = Fn3114(m, d, b+4)
	a = m.M
	if e != 0 {
		goto k
	}
	n = b + 24
	I = m.G0
	h = I - 16
	m.G0 = h
	g = Fn4125(m)
	a = m.M
	if g == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, _consts[128]))
	if K == 2 {
		goto m
	}
	Fn8564(m, h+15)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, _consts[131]))
	if J == L {
		goto n
	}
	Fn8565(m, n, g)
	a = m.M
o:
	m.G0 = h + 16
	ai = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ak
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		goto e
	}
	goto a
j:
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aa)
	goto a
e:
	Fn2144(m, d)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = m.G0
	f = Q - 16
	m.G0 = f
	switch q + -3 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	r = 8
	Fn9351(m, l0+r, 17051928, f+r)
	a = m.M
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Y)
c:
	m.G0 = f + 16
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	goto e
n:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8566(m, n)
	a = m.M
	goto o
s:
	Z = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Z)
	goto c
p:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if (W^25960|(X^120))&65535 == 0 {
		goto s
	}
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if T^1702060386|(U^13366) != 0 {
		goto b
	}
	V = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(V)
	goto c
q:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R != 946238581 {
		goto b
	}
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(S)
	goto c
}
func Fn9231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, i, y, z, c, j, k, A, B, C, D, l int32
	var E, F, G, H, d, e, n, I, h, g, J, K, L, N, O, P int32
	var o, p, q, Q, f, R, S, T, U, V, r, W, X, s, t, Y int32
	var Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	_ = v
	u = m.G0
	b = u - 64
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	v = 0
	aa = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	w = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if w == 2 {
		l = 20513556
		goto g
	}
	x = 20513552
	i = b + 4
	y = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = y
	k = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	ab = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	B = *(*int32)(unsafe.Add(a, _consts[142]))
	if B != 2 {
		goto h
	}
	Fn4273(m, k)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = j
	D = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if D == C {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = c + 32
	l = 20513556
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9339(m, b+16, E, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == 0 {
		goto i
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
a:
	m.G0 = b + 64
	return
f:
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Z)
	goto a
h:
	Fn8670(m, x, c+8)
	a = m.M
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	e = Fn3114(m, d, b+4)
	a = m.M
	if e != 0 {
		goto k
	}
	n = b + 24
	I = m.G0
	h = I - 16
	m.G0 = h
	g = Fn4125(m)
	a = m.M
	if g == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, _consts[128]))
	if K == 2 {
		goto m
	}
	Fn8564(m, h+15)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, _consts[131]))
	if J == L {
		goto n
	}
	Fn8565(m, n, g)
	a = m.M
o:
	m.G0 = h + 16
	ag = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ai
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		goto e
	}
	goto a
j:
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Y)
	goto a
e:
	Fn2144(m, d)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = m.G0
	f = Q - 16
	m.G0 = f
	switch q + -4 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	case 5:
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	r = 8
	Fn9351(m, l0+r, 17052087, f+r)
	a = m.M
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(W)
c:
	m.G0 = f + 16
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	goto e
n:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8566(m, n)
	a = m.M
	goto o
s:
	X = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(X)
	goto c
q:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if U^1769108595|(V^1936158313) == 0 {
		goto s
	}
	goto b
r:
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aj^8389750308618530659|(ak^115) != 0 {
		goto b
	}
	T = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(T)
	goto c
p:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R != 1819047278 {
		goto b
	}
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(S)
	goto c
}
func Fn9242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, f, d, h, e, l, n, o, p, q, i, r, s, t, u int32
	var v, g, w, x, j, y, z, A, B, C, b int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19612749, 15)
	a = m.M
	if l != 0 {
		b = f
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if n&128 != 0 {
			v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
			a = m.M
			if v != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				w = Fn9216(m, c, 19597520, 12)
				a = m.M
				if w != 0 {
					b = g
				} else {
					x = Fn9216(m, c, 19776222, 2)
					a = m.M
					if x != 0 {
						b = g
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[143])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))))
						A = Fn9216(m, c, y, z)
						a = m.M
						if A != 0 {
							b = g
						} else {
							B = Fn9216(m, c, 19630309, 2)
							a = m.M
							if B != 0 {
								b = 1
							} else {
								C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
								a = m.M
								b = C
							}
						}
					}
				}
			}
		} else {
			o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
			a = m.M
			if o != 0 {
				b = f
			} else {
				p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19597520, 12)
				a = m.M
				if p != 0 {
					b = f
				} else {
					q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
					a = m.M
					if q != 0 {
						b = f
					} else {
						i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						r = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[145])))
						s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[146]))))
						t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r, s)
						a = m.M
						if t != 0 {
							b = f
						} else {
							u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630533, 2)
							a = m.M
							b = u
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn9243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, f, d, h, e, l, n, o, p, q, i, r, s, t, u int32
	var v, g, w, x, j, y, z, A, B, C, b int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19612133, 15)
	a = m.M
	if l != 0 {
		b = f
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if n&128 != 0 {
			v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
			a = m.M
			if v != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				w = Fn9216(m, c, 19597510, 10)
				a = m.M
				if w != 0 {
					b = g
				} else {
					x = Fn9216(m, c, 19776222, 2)
					a = m.M
					if x != 0 {
						b = g
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[147])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[148]))))
						A = Fn9216(m, c, y, z)
						a = m.M
						if A != 0 {
							b = g
						} else {
							B = Fn9216(m, c, 19630309, 2)
							a = m.M
							if B != 0 {
								b = 1
							} else {
								C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
								a = m.M
								b = C
							}
						}
					}
				}
			}
		} else {
			o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
			a = m.M
			if o != 0 {
				b = f
			} else {
				p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19597510, 10)
				a = m.M
				if p != 0 {
					b = f
				} else {
					q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
					a = m.M
					if q != 0 {
						b = f
					} else {
						i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						r = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[149])))
						s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[150]))))
						t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r, s)
						a = m.M
						if t != 0 {
							b = f
						} else {
							u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630533, 2)
							a = m.M
							b = u
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn9244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, f, d, h, e, l, n, o, p, q, i, r, s, t, u int32
	var v, g, w, x, j, y, z, A, B, C, b int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19611911, 18)
	a = m.M
	if l != 0 {
		b = f
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if n&128 != 0 {
			v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
			a = m.M
			if v != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				w = Fn9216(m, c, 19597497, 13)
				a = m.M
				if w != 0 {
					b = g
				} else {
					x = Fn9216(m, c, 19776222, 2)
					a = m.M
					if x != 0 {
						b = g
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[151])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[152]))))
						A = Fn9216(m, c, y, z)
						a = m.M
						if A != 0 {
							b = g
						} else {
							B = Fn9216(m, c, 19630309, 2)
							a = m.M
							if B != 0 {
								b = 1
							} else {
								C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
								a = m.M
								b = C
							}
						}
					}
				}
			}
		} else {
			o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
			a = m.M
			if o != 0 {
				b = f
			} else {
				p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19597497, 13)
				a = m.M
				if p != 0 {
					b = f
				} else {
					q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
					a = m.M
					if q != 0 {
						b = f
					} else {
						i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						r = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[153])))
						s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[154]))))
						t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r, s)
						a = m.M
						if t != 0 {
							b = f
						} else {
							u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630533, 2)
							a = m.M
							b = u
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn9245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, f, d, h, e, l, n, o, p, q, i, r, s, t, u int32
	var v, g, w, x, j, y, z, A, B, C, b int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19612296, 19)
	a = m.M
	if l != 0 {
		b = f
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if n&128 != 0 {
			v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
			a = m.M
			if v != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				w = Fn9216(m, c, 19597497, 13)
				a = m.M
				if w != 0 {
					b = g
				} else {
					x = Fn9216(m, c, 19776222, 2)
					a = m.M
					if x != 0 {
						b = g
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[155])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[156]))))
						A = Fn9216(m, c, y, z)
						a = m.M
						if A != 0 {
							b = g
						} else {
							B = Fn9216(m, c, 19630309, 2)
							a = m.M
							if B != 0 {
								b = 1
							} else {
								C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
								a = m.M
								b = C
							}
						}
					}
				}
			}
		} else {
			o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
			a = m.M
			if o != 0 {
				b = f
			} else {
				p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19597497, 13)
				a = m.M
				if p != 0 {
					b = f
				} else {
					q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
					a = m.M
					if q != 0 {
						b = f
					} else {
						i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						r = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[157])))
						s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[158]))))
						t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r, s)
						a = m.M
						if t != 0 {
							b = f
						} else {
							u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630533, 2)
							a = m.M
							b = u
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn9246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, f, d, h, e, l, n, o, p, q, i, r, s, t, u int32
	var v, g, w, x, j, y, z, A, B, C, b int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19614704, 14)
	a = m.M
	if l != 0 {
		b = f
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if n&128 != 0 {
			v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
			a = m.M
			if v != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				w = Fn9216(m, c, 19597497, 13)
				a = m.M
				if w != 0 {
					b = g
				} else {
					x = Fn9216(m, c, 19776222, 2)
					a = m.M
					if x != 0 {
						b = g
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[159])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[160]))))
						A = Fn9216(m, c, y, z)
						a = m.M
						if A != 0 {
							b = g
						} else {
							B = Fn9216(m, c, 19630309, 2)
							a = m.M
							if B != 0 {
								b = 1
							} else {
								C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
								a = m.M
								b = C
							}
						}
					}
				}
			}
		} else {
			o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
			a = m.M
			if o != 0 {
				b = f
			} else {
				p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19597497, 13)
				a = m.M
				if p != 0 {
					b = f
				} else {
					q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
					a = m.M
					if q != 0 {
						b = f
					} else {
						i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						r = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[161])))
						s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))))
						t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r, s)
						a = m.M
						if t != 0 {
							b = f
						} else {
							u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630533, 2)
							a = m.M
							b = u
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn9247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, f, d, h, e, l, n, o, p, q, i, r, s, t, u int32
	var v, g, w, x, j, y, z, A, B, C, b int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19616591, 14)
	a = m.M
	if l != 0 {
		b = f
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if n&128 != 0 {
			v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
			a = m.M
			if v != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				w = Fn9216(m, c, 19597497, 13)
				a = m.M
				if w != 0 {
					b = g
				} else {
					x = Fn9216(m, c, 19776222, 2)
					a = m.M
					if x != 0 {
						b = g
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[163])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[164]))))
						A = Fn9216(m, c, y, z)
						a = m.M
						if A != 0 {
							b = g
						} else {
							B = Fn9216(m, c, 19630309, 2)
							a = m.M
							if B != 0 {
								b = 1
							} else {
								C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
								a = m.M
								b = C
							}
						}
					}
				}
			}
		} else {
			o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
			a = m.M
			if o != 0 {
				b = f
			} else {
				p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19597497, 13)
				a = m.M
				if p != 0 {
					b = f
				} else {
					q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
					a = m.M
					if q != 0 {
						b = f
					} else {
						i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						r = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[165])))
						s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[166]))))
						t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r, s)
						a = m.M
						if t != 0 {
							b = f
						} else {
							u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630533, 2)
							a = m.M
							b = u
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn9325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -1 {
		goto b
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	r = Fn9327(m, l1, 19612642, 14, b+28, 4716)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = s
	k = u
d:
	B = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = B
a:
	m.G0 = b + 48
	return c
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 20102543, 4)
	a = m.M
	c = F
	goto a
c:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	w = Fn9327(m, b+28, 19612642, 14, b+44, 4716)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19630309, 2)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn9329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, h, d, i, e, n, o, j, p, g, q, r, k, s int32
	var t, u, v, w, x, y, z, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 2 {
		goto e
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto f
	}
	j = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, j)
	a = m.M
	if p != 0 {
		c = j
		goto a
	}
	g = 1
	if f&g == 0 {
		goto g
	}
	q = Fn8815(m, l1, 19642222, 4)
	a = m.M
	if q == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
b:
	A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = A
	goto a
c:
	z = Fn9216(m, b, 19630309, 2)
	a = m.M
	if z != 0 {
		c = 1
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20102543, 4)
	a = m.M
	c = y
	goto a
g:
	u = Fn8815(m, l1, 19642217, 5)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	goto b
f:
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if r != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	if f&k == 0 {
		goto h
	}
	s = Fn8815(m, b+16, 19642222, 4)
	a = m.M
	if s == 0 {
		goto c
	}
d:
	c = 1
	goto a
h:
	t = Fn8815(m, b+16, 19642217, 5)
	a = m.M
	if t == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn9333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, B, b, o, p, e, f, C, D, E, q, g, h, r, s, i int32
	var t, u, j, v, w, F, x, G, H, y, I, J, K, L, k, N int32
	var c, O int32
	var P, l, Q, z, A, d int64
	_ = F
	n = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	f = 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19631682, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if p == n {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	r = p
	l = (P ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		v = h
		d = l
		goto e
	}
	s = g
	i = h
f:
	t = i + 8
	u = s + -128
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	z = -9187201950435737472
	A = Q & z
	if A == z {
		s = u
		i = t
		goto f
	}
	j = u
	v = t
	d = A ^ -9187201950435737472
e:
	w = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + -16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + -4
	F = Fn9334(m, b, b+8, 4692, b+12, 4711)
	a = m.M
	x = r + -1
	if x != 0 {
		g = j
		h = v
		r = x
		l = (d + -1) & d
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19630315
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19630448
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if H == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	J = *(*int32)(unsafe.Add(a, uint32(y+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19774971, 1)
	a = m.M
	k = L
	goto b
c:
	if q != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, e, x, d, U, k, l, V, W, j, X, y, n, z, A, s int32
	var t, f, B, C, c, u, Y, Z, aa, D, E, ab, v, ac, ad, F int32
	var o, ae, af, ag, ah, g, G, H, ai, aj, ak, al, p, I, am, J int32
	var b, an, K, h, q, L, r, N, O, P, Q int32
	var i, w, R, ao, ap, aq, ar, as, at, au, av, S int64
	_ = X
	T = m.G0
	e = T - 48
	m.G0 = e
	x = 0
	d = Fn3050(m, 19591416, 13, 1, x, x)
	a = m.M
	if d == 0 {
		goto g
	}
	if l2 != 1 {
		goto h
	}
	i = base.I64_extend_i32_u(l3)
	if 1024 < uint64(i) {
		goto i
	}
	f = base.I32_wrap_i64(i)<<4 + 20252432
a:
	if f != 0 {
		c = f
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if Y&32 != 0 {
		goto k
	}
	if u == 20193232 {
		goto l
	}
	Z = Fn2627(m, u, 20193232)
	a = m.M
	if Z == 0 {
		goto m
	}
l:
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aa, 16792923)
	a = m.M
	v = -1
c:
	if -1 < v {
		S = 0
		goto n
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ad + 88
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	if o == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, _consts[128]))
	if af == 2 {
		goto p
	}
	ag = 0
	ah = m.G0
	g = ah - 16
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = ag
	H = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 47
	ai = *(*int32)(unsafe.Add(a, _consts[128]))
	if ai != 2 {
		goto q
	}
	Fn4273(m, H)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = G
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if ak == aj {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = g + 16
p:
	al = *(*int32)(unsafe.Add(a, _consts[131]))
	if ae == al {
		goto j
	}
	p = e + 8
	I = 0
	am = m.G0
	J = 48
	b = am - J
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(I)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(an)
	Fn11411(m, b+36, b+47)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = ar
	m.G0 = b + J
r:
	r = e + 8
	as = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	S = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	m.G0 = e + 48
	return
h:
	B = 20198636
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < C {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = C + 1
	c = B
	goto b
i:
	if 1073741823 < uint64(i) {
		goto s
	}
	U = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	if l == U {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))) = W + -1
	Fn2197(m, l)
	a = m.M
	n = l
u:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = base.I32_wrap_i64(i)
	z = 8
	*(*int32)(unsafe.Add(a, uint32(n+z))) = z
	f = n
	goto a
s:
	if uint64(i) < 1152921504606846976 {
		goto v
	}
	A = 3
w:
	s = Fn1646(m, A)
	a = m.M
	if s != 0 {
		goto x
	}
	f = 0
	goto a
t:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		X = Fn4137(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = y + 1
y:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	n = j
	goto u
x:
	w = i
	t = s + 12
z:
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(w) & 1073741823
	R = int64(uint64(w) >> 30)
	if R != 0 {
		w = R
		t = t + 4
		goto z
	}
	f = s
	goto a
v:
	A = 2
	goto w
k:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
A:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
B:
	ab = Fn1792(m, l1, d, c)
	a = m.M
	v = ab
	goto c
m:
	Fn4147(m, 16960634, 2799)
	a = m.M
	v = -1
	goto c
o:
	K = 8
	h = e + K
	q = Fn12722(m, K)
	a = m.M
	if q != 0 {
		goto C
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11406(m, g+4)
	a = m.M
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(L)
	goto r
}
func Fn9418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, c, p, e, q, r, s, l, t, d, n, J, K, L, u, v int32
	var N, o, O, P, w, h, Q, R, S, T, f, x, y, U, V, W int32
	var X, i, z, Y, A, b, Z, B, g, j, C, k, D, E, F, G int32
	var aa, ab, ac, ad, ae, af, ag, ah, H int64
	I = m.G0
	c = I - 48
	m.G0 = c
	p = 0
	e = Fn3050(m, 20088962, 5, 1, p, p)
	a = m.M
	if e == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q < 1073741824 {
		l = l2
		t = q
		goto a
	}
	d = l2
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if J&32 != 0 {
		goto i
	}
	if n == 20193232 {
		goto j
	}
	K = Fn2627(m, n, 20193232)
	a = m.M
	if K == 0 {
		goto k
	}
j:
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, L, 16792923)
	a = m.M
	o = -1
c:
	if -1 < o {
		H = 0
		goto l
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	w = P + 88
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	if h == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, _consts[128]))
	if R == 2 {
		goto n
	}
	S = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = S
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 47
	U = *(*int32)(unsafe.Add(a, _consts[128]))
	if U != 2 {
		goto o
	}
	Fn4273(m, y)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = x
	W = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if W == V {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 16
n:
	X = *(*int32)(unsafe.Add(a, _consts[131]))
	if Q == X {
		goto p
	}
	i = c + 8
	z = 0
	Y = m.G0
	A = 48
	b = Y - A
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(z)
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(Z)
	Fn11411(m, b+36, b+47)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	m.G0 = b + A
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
q:
	k = c + 8
	ae = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	H = 1
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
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
	m.G0 = c + 48
	return
p:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	d = l
	goto b
h:
	r = 20198636
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < s {
		d = r
		goto b
	}
	l = r
	t = s
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
r:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
s:
	N = Fn1792(m, l1, e, d)
	a = m.M
	o = N
	goto c
k:
	Fn4147(m, 16960634, 2799)
	a = m.M
	o = -1
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	B = 8
	g = c + B
	j = Fn12722(m, B)
	a = m.M
	if j != 0 {
		goto t
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11406(m, f+4)
	a = m.M
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(C)
	goto q
}
func Fn9439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, c, v, w, x, f, y, z, A, B, d, g, C, D int32
	var E, h, i, F, j, k, G, H, l, I, J, K, L, n, o, N int32
	var O, P, Q, p, q, R, S, T, U, r, s, V, W, e int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	_ = v
	t = m.G0
	b = t - 48
	m.G0 = b
	u = m.G0
	c = u - 64
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	v = 0
	X = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 63
	if w == 2 {
		f = 20514932
		goto f
	}
	x = Fn8648(m, 20514928, c+4)
	a = m.M
	f = x
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9339(m, c+16, y, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A == 0 {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
a:
	m.G0 = c + 64
	l = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if I != l {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	e = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 48
	return
e:
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(H)
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	g = Fn3114(m, d, c+4)
	a = m.M
	if g != 0 {
		goto j
	}
	Fn8616(m, c+24)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ae
	C = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i == 0 {
		goto d
	}
	goto a
i:
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(G)
	goto a
d:
	Fn2144(m, d)
	a = m.M
	goto a
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn8701(m, b, g, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch J {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if K == 3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 20504560
	Fn9434(m, 20504564, b+44)
	a = m.M
m:
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[168]))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o < L {
		goto c
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	e = N
	goto b
l:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if T == 3 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 20504552
	Fn9434(m, 20504556, b+44)
	a = m.M
n:
	U = 0
	r = *(*int32)(unsafe.Add(a, _consts[170]))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	if s < U {
		goto c
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	e = V
	goto b
k:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if P == 3 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 20504568
	Fn9434(m, 20504572, b+44)
	a = m.M
o:
	Q = 0
	p = *(*int32)(unsafe.Add(a, _consts[172]))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q < Q {
		goto c
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	e = R
	goto b
}
func Fn9570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, d, e, u, j, f, k, v, w, g, x, l, n, o int32
	var p, h, q, i, y, z, c int32
	var A, B, r int64
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = t
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	u = base.B2i32(e == d)
	if e == d {
		goto e
	}
	j = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = j
	if u == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < 1073741824 {
		h = f
		q = k
		goto a
	}
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = y + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	r = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(r)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	i = h
	goto b
g:
	o = 20198636
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < p {
		i = o
		goto b
	}
	h = o
	q = p
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if v != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
e:
	j = d + 1
	goto f
}
func Fn9571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, d, e, u, j, f, k, v, w, g, x, l, n, o int32
	var p, h, q, i, y, z, c int32
	var A, B, r int64
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = t
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	u = base.B2i32(e == d)
	if e == d {
		goto e
	}
	j = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = j
	if u == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < 1073741824 {
		h = f
		q = k
		goto a
	}
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = y + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	r = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(r)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	i = h
	goto b
g:
	o = 20198636
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < p {
		i = o
		goto b
	}
	h = o
	q = p
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if v != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
e:
	j = d + 1
	goto f
}
func Fn9572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, d, e, u, j, f, k, v, w, g, x, l, n, o int32
	var p, h, q, i, y, z, c int32
	var A, B, r int64
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = t
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	u = base.B2i32(e == d)
	if e == d {
		goto e
	}
	j = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = j
	if u == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < 1073741824 {
		h = f
		q = k
		goto a
	}
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = y + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	r = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(r)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	i = h
	goto b
g:
	o = 20198636
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < p {
		i = o
		goto b
	}
	h = o
	q = p
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if v != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
e:
	j = d + 1
	goto f
}
func Fn9594(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, h, D, E, F, G, e, i, n, H, o, p, q, r, s int32
	var t, I, j, k, u, v, w, J, K, d, f, x, y, z, L, N int32
	var O, g, P, A, Q, R, S, l, T, c int32
	var U, V, B int64
	_, _ = H, Q
	C = m.G0
	b = C - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[129]))
	if h <= -1 {
		goto c
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = h + 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if E == D {
		goto d
	}
	F = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	i = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if i == 1 {
		goto e
	}
	n = i
f:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(n)
	if i != 1 {
		goto a
	}
	H = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(o)
	if o == p {
		goto g
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	if r == q {
		goto h
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[135]))
	I = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, _consts[136])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[134])) = s
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(s)
	j = q
i:
	k = *(*int32)(unsafe.Add(a, uint32(t+j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	w = j + 4
	if r<<2 != w {
		j = w
		goto i
	}
	if I == 0 {
		goto a
	}
	Fn12725(m, t)
	a = m.M
a:
	m.G0 = e + 16
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = K
j:
	if d == -1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == d {
		goto l
	}
	x = f
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	if f != d {
		d = f
		goto j
	}
	y = 0
	z = Fn3050(m, 19594012, 14, 1, y, y)
	a = m.M
	if z == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L + -1
	A = z
o:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = R + -1
	m.G0 = b + 48
	return A
p:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	B = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(B)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(B)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G0
	l = S - 16
	m.G0 = l
	if h != -1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, l+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = F
	goto f
h:
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(J)
	goto a
g:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	N = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if N != 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	Fn8567(m, g, 12, 4657)
	a = m.M
	A = 0
	goto o
l:
	x = d + 1
	goto m
r:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, c, h, i, q, f, e, r, s, t, j, d, g, u, b, k int32
	var v, l, w, x, y, n, o, z int32
	var A, B, C, D, E int64
	p = m.G0
	c = p - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	h = Fn3114(m, l1, c+44)
	a = m.M
	if h != 0 {
		goto b
	}
	i = c + 8
	q = m.G0
	f = q - 16
	m.G0 = f
	e = Fn4125(m)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = *(*int32)(unsafe.Add(a, _consts[128]))
	if s == 2 {
		goto d
	}
	Fn8564(m, f+15)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, _consts[131]))
	if r == t {
		goto e
	}
	Fn8565(m, i, e)
	a = m.M
f:
	m.G0 = f + 16
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	k = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	v = 0
	A = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	if u == v {
		goto a
	}
	if g == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto j
	}
	m.T0[l].(func(*base.Module, int32))(m, g)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 0 {
		Fn12726(m, g)
		a = m.M
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
k:
	m.G0 = c + 48
	return
h:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto k
e:
	Fn8570(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8566(m, i)
	a = m.M
	goto f
i:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	if !(x < y) {
		Fn8601(m, d)
		a = m.M
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
}
func Fn9670(m *base.Module, l0 int32) {
	a := m.M
	var q, h, r, i, U, s, t, V, W, X, u, Y, Z, j, aa, ab int32
	var ac, ad, e, k, v, ae, w, x, y, z, A, B, af, l, n, C int32
	var D, E, ag, ah, o, F, G, H, b, ai, aj, ak, f, al, am, I int32
	var J, K, an, g, ao, ap, L, N, O, d, P, Q, R, S, T, aq int32
	var ar, as, p, at, c int32
	_, _ = ae, aq
	q = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h == 0 {
		goto h
	}
	r = -4
	i = l0 + r
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	s = U & r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	t = h + 4
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V&3 | s
	W = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	u = X + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + -1
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z & 1
h:
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	if j <= -1 {
		goto i
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = j + 1
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if ab == aa {
		goto j
	}
	ac = 0
	ad = m.G0
	e = ad - 16
	m.G0 = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if k == 1 {
		goto k
	}
	v = k
l:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(v)
	if k != 1 {
		goto b
	}
	ae = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(w)
	if w == x {
		goto m
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[134]))
	if z == y {
		goto n
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[135]))
	af = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, _consts[136])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[134])) = A
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(A)
	l = y
o:
	n = *(*int32)(unsafe.Add(a, uint32(B+l)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	E = l + 4
	if z<<2 != E {
		l = E
		goto o
	}
	if af == 0 {
		goto b
	}
	Fn12725(m, B)
	a = m.M
b:
	m.G0 = e + 16
j:
	Fn9357(m, l0+8)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ah == -1 {
		goto e
	}
	o = l0 + 52
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if G == 0 {
		goto p
	}
	H = G
	b = F
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ai {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
a:
	K = H + -1
	if K != 0 {
		H = K
		b = b + 16
		goto q
	}
p:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if an == 0 {
		goto e
	}
	Fn12725(m, F)
	a = m.M
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[129]))
	if ao < ap {
		goto t
	}
	Fn8601(m, g)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, _consts[178]))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = O + 1
u:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if P == 0 {
		goto w
	}
	m.T0[P].(func(*base.Module, int32))(m, l0)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, _consts[178]))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[178])) = T
	if T != 0 {
		goto g
	}
	Fn2144(m, 20217688)
	a = m.M
g:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = ar + -1
	return
w:
	at = m.G0
	c = at - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	as = m.G0
	p = as - 16
	m.G0 = p
	if j != -1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	v = ac
	goto l
n:
	ag = 0
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(ag)
	goto b
m:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[129]))
	if al < am {
		goto y
	}
	Fn8601(m, f)
	a = m.M
	goto a
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aj == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn12725(m, ak)
	a = m.M
	goto a
y:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
t:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
x:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, f, d, h, e, l, n, o, p, q, i, r, s, t, u int32
	var v, g, w, x, j, y, z, A, B, C, b int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19618550, 12)
	a = m.M
	if l != 0 {
		b = f
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if n&128 != 0 {
			v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
			a = m.M
			if v != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				w = Fn9216(m, c, 19618562, 3)
				a = m.M
				if w != 0 {
					b = g
				} else {
					x = Fn9216(m, c, 19776222, 2)
					a = m.M
					if x != 0 {
						b = g
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[179])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[180]))))
						A = Fn9216(m, c, y, z)
						a = m.M
						if A != 0 {
							b = g
						} else {
							B = Fn9216(m, c, 19630309, 2)
							a = m.M
							if B != 0 {
								b = 1
							} else {
								C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
								a = m.M
								b = C
							}
						}
					}
				}
			}
		} else {
			o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
			a = m.M
			if o != 0 {
				b = f
			} else {
				p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19618562, 3)
				a = m.M
				if p != 0 {
					b = f
				} else {
					q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
					a = m.M
					if q != 0 {
						b = f
					} else {
						i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						r = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[181])))
						s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[182]))))
						t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r, s)
						a = m.M
						if t != 0 {
							b = f
						} else {
							u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630533, 2)
							a = m.M
							b = u
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn9937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, h, f, d, i, e, n, o, p, q, r, j, s, t, u int32
	var v, w, g, x, y, k, z, A, B, C, D, b int32
	l = m.G0
	c = l - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19618550, 12)
	a = m.M
	if n != 0 {
		b = f
	} else {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if o&128 != 0 {
			w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
			a = m.M
			if w != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				x = Fn9216(m, c, 19618562, 3)
				a = m.M
				if x != 0 {
					b = g
				} else {
					y = Fn9216(m, c, 19776222, 2)
					a = m.M
					if y != 0 {
						b = g
					} else {
						k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
						z = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[183])))
						A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[184]))))
						B = Fn9216(m, c, z, A)
						a = m.M
						if B != 0 {
							b = g
						} else {
							C = Fn9216(m, c, 19630309, 2)
							a = m.M
							if C != 0 {
								b = 1
							} else {
								D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
								a = m.M
								b = D
							}
						}
					}
				}
			}
		} else {
			p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
			a = m.M
			if p != 0 {
				b = f
			} else {
				q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19618562, 3)
				a = m.M
				if q != 0 {
					b = f
				} else {
					r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
					a = m.M
					if r != 0 {
						b = f
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
						s = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[185])))
						t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[186]))))
						u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s, t)
						a = m.M
						if u != 0 {
							b = f
						} else {
							v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630533, 2)
							a = m.M
							b = v
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn9946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, b, o, e, f, B, C, D, p, g, h, q, r, i, s int32
	var t, j, u, v, E, w, F, G, x, H, I, J, K, k, L, c int32
	var N int32
	var O, l, P, y, z, d int64
	_ = E
	n = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19631682, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if o == n {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	q = o
	l = (O ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -128
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	y = -9187201950435737472
	z = P & y
	if z == y {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = z ^ -9187201950435737472
e:
	v = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + -16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + -4
	E = Fn9334(m, b, b+8, 4692, b+12, 4711)
	a = m.M
	w = q + -1
	if w != 0 {
		g = j
		h = u
		q = w
		l = (d + -1) & d
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19630315
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19630448
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if G == 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int32)(unsafe.Add(a, uint32(x+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 19774971, 1)
	a = m.M
	k = K
	goto b
c:
	if p != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn9949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, b, o, e, f, B, C, D, p, g, h, q, r, i, s int32
	var t, j, u, v, E, w, F, G, x, H, I, J, K, k, L, c int32
	var N int32
	var O, l, P, y, z, d int64
	_ = E
	n = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19631682, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if o == n {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	q = o
	l = (O ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -128
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	y = -9187201950435737472
	z = P & y
	if z == y {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = z ^ -9187201950435737472
e:
	v = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + -16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + -8
	E = Fn9334(m, b, b+8, 4875, b+12, 4711)
	a = m.M
	w = q + -1
	if w != 0 {
		g = j
		h = u
		q = w
		l = (d + -1) & d
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19630315
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19630448
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if G == 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int32)(unsafe.Add(a, uint32(x+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 19774971, 1)
	a = m.M
	k = K
	goto b
c:
	if p != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn9975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, b, o, e, f, B, C, D, p, g, h, q, r, i, s int32
	var t, j, u, v, E, w, F, G, x, H, I, J, K, k, L, c int32
	var N int32
	var O, l, P, y, z, d int64
	_ = E
	n = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19631682, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if o == n {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	q = o
	l = (O ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -128
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	y = -9187201950435737472
	z = P & y
	if z == y {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = z ^ -9187201950435737472
e:
	v = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + -16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + -4
	E = Fn9334(m, b, b+8, 4878, b+12, 4711)
	a = m.M
	w = q + -1
	if w != 0 {
		g = j
		h = u
		q = w
		l = (d + -1) & d
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19630315
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19630448
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if G == 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int32)(unsafe.Add(a, uint32(x+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 19774971, 1)
	a = m.M
	k = K
	goto b
c:
	if p != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn9976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, B, b, o, p, e, f, C, D, E, q, g, h, r, s, i int32
	var t, u, j, v, w, F, x, G, H, y, I, J, K, L, k, N int32
	var c, O int32
	var P, l, Q, z, A, d int64
	_ = F
	n = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	f = 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19631682, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if p == n {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	r = p
	l = (P ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		v = h
		d = l
		goto e
	}
	s = g
	i = h
f:
	t = i + 8
	u = s + -256
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	z = -9187201950435737472
	A = Q & z
	if A == z {
		s = u
		i = t
		goto f
	}
	j = u
	v = t
	d = A ^ -9187201950435737472
e:
	w = j - base.I32_wrap_i64(base.I64_ctz(d))<<2&480
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + -32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + -20
	F = Fn9334(m, b, b+8, 4878, b+12, 4879)
	a = m.M
	x = r + -1
	if x != 0 {
		g = j
		h = v
		r = x
		l = (d + -1) & d
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19630315
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19630448
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if H == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	J = *(*int32)(unsafe.Add(a, uint32(y+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19774971, 1)
	a = m.M
	k = L
	goto b
c:
	if q != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn9978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, b, e, B, C, D, o, p, f, g, h, q, r, i, s int32
	var t, j, u, v, E, w, F, G, x, H, I, J, K, k, L, c int32
	var N int32
	var O, l, P, y, z, d int64
	_ = E
	n = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	e = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19631682, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == n {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	g = f
	h = f + 8
	q = p
	l = (O ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -1088
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	y = -9187201950435737472
	z = P & y
	if z == y {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = z ^ -9187201950435737472
e:
	v = j + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*136
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + -136
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + -120
	E = Fn9334(m, b, b+8, 4878, b+12, 4882)
	a = m.M
	w = q + -1
	if w != 0 {
		g = j
		h = u
		q = w
		l = (d + -1) & d
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19630315
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19630448
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if G == 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int32)(unsafe.Add(a, uint32(x+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 19774971, 1)
	a = m.M
	k = K
	goto b
c:
	if o != 0 {
		k = e
		goto b
	}
	goto a
	goto a
}
func Fn9984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, B, b, o, p, e, f, C, D, E, q, g, h, r, s, i int32
	var t, u, j, v, w, F, x, G, H, y, I, J, K, L, k, N int32
	var c, O int32
	var P, l, Q, z, A, d int64
	_ = F
	n = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	f = 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19631682, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if p == n {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	r = p
	l = (P ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		v = h
		d = l
		goto e
	}
	s = g
	i = h
f:
	t = i + 8
	u = s + -1024
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	z = -9187201950435737472
	A = Q & z
	if A == z {
		s = u
		i = t
		goto f
	}
	j = u
	v = t
	d = A ^ -9187201950435737472
e:
	w = j - base.I32_wrap_i64(base.I64_ctz(d))<<4&1920
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + -128
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + -120
	F = Fn9334(m, b, b+8, 4875, b+12, 4882)
	a = m.M
	x = r + -1
	if x != 0 {
		g = j
		h = v
		r = x
		l = (d + -1) & d
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19630315
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19630448
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if H == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	J = *(*int32)(unsafe.Add(a, uint32(y+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19774971, 1)
	a = m.M
	k = L
	goto b
c:
	if q != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn10129(m *base.Module, l0 int32) {
	a := m.M
	var n, o, h, L, i, j, p, q, e, r, s, t, b, u, v, N int32
	var w, O, x, y, k, f, z, A, B, c, C, D, P, E, F, l int32
	var g, G, H, I, d, J, K, Q int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		L = base.I32_div_u_s(o-h, int32(12))
		if o == h {
		} else {
			i = 0
			for {
				j = h + i*12
				p = *(*int32)(unsafe.Add(a, uint32(j)+4))
				q = *(*int32)(unsafe.Add(a, uint32(j)+8))
				if q == 0 {
				} else {
					e = p
					r = q
					for {
						s = *(*int32)(unsafe.Add(a, uint32(e)))
						t = *(*int32)(unsafe.Add(a, uint32(s)))
						*(*int32)(unsafe.Add(a, uint32(s))) = t + -1
						if t != 1 {
						} else {
							b = *(*int32)(unsafe.Add(a, uint32(e)))
							Fn9752(m, b+8)
							a = m.M
							if b == -1 {
							} else {
								u = *(*int32)(unsafe.Add(a, uint32(b)+4))
								*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + -1
								if u != 1 {
								} else {
									Fn12725(m, b)
									a = m.M
								}
							}
						}
						v = r + -1
						if v != 0 {
							e = e + 4
							r = v
							continue
						}
						break
						break
					}
				}
				N = *(*int32)(unsafe.Add(a, uint32(j)))
				if N == 0 {
				} else {
					Fn12726(m, p)
					a = m.M
				}
				w = i + 1
				if w != L {
					i = w
					continue
				}
				break
				break
			}
		}
		O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if O == 0 {
		} else {
			Fn12726(m, n)
			a = m.M
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if y == k {
		} else {
			f = k
			z = int32(uint32(y-k) >> 2)
			for {
				A = *(*int32)(unsafe.Add(a, uint32(f)))
				B = *(*int32)(unsafe.Add(a, uint32(A)))
				*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
				if B != 1 {
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(f)))
					Fn9752(m, c+8)
					a = m.M
					if c == -1 {
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(c)+4))
						*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + -1
						if C != 1 {
						} else {
							Fn12725(m, c)
							a = m.M
						}
					}
				}
				D = z + -1
				if D != 0 {
					f = f + 4
					z = D
					continue
				}
				break
				break
			}
		}
		P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if P == 0 {
		} else {
			Fn12726(m, x)
			a = m.M
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if F == l {
		} else {
			g = l
			G = int32(uint32(F-l) >> 2)
			for {
				H = *(*int32)(unsafe.Add(a, uint32(g)))
				I = *(*int32)(unsafe.Add(a, uint32(H)))
				*(*int32)(unsafe.Add(a, uint32(H))) = I + -1
				if I != 1 {
				} else {
					d = *(*int32)(unsafe.Add(a, uint32(g)))
					Fn9752(m, d+8)
					a = m.M
					if d == -1 {
					} else {
						J = *(*int32)(unsafe.Add(a, uint32(d)+4))
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = J + -1
						if J != 1 {
						} else {
							Fn12725(m, d)
							a = m.M
						}
					}
				}
				K = G + -1
				if K != 0 {
					g = g + 4
					G = K
					continue
				}
				break
				break
			}
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if Q == 0 {
		} else {
			Fn12726(m, E)
			a = m.M
		}
	}
	return
}
func Fn10166(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var f, g int64
	var h, e, i, j, d, k, s, l, n, t, b, o, p, c, q, r int32
	if l2 < 0 {
		goto b
	}
	f = 4294967295
	if uint64(l2) < uint64(f) {
		goto c
	}
	g = f
d:
	h = base.I32_wrap_i64(g)
	if uint32(l3) < 1000000 {
		j = l3
		d = h
		goto e
	}
	e = base.I32_div_u_s(l3, int32(1000000))
	i = e + h
	if uint32(i) < uint32(e) {
		goto a
	}
	j = l3 - e*1000000
	d = i
e:
	if 86399 < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	k = 60
	s = base.I32_rem_u_s(d, k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(s)
	l = 3600
	n = base.I32_div_u_s(d, l)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(n)
	t = base.I32_div_u_s((d-n*l)&65535, k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(t)
	return
f:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
h:
	r = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 43
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19610477
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
b:
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
i:
	p = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19579360
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
c:
	g = l2
	goto d
}
func Fn10370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, n, o, k, p, f, q, r, C, D, s, g, E, F, G int32
	var H, d, t, u, I, J, K, L, h, v, N, w, b, O, x, e int32
	var i, y, j, l, z, A int32
	var P, Q, R, S, T, U, V, W int64
	B = m.G0
	c = B - 48
	m.G0 = c
	n = 20309452
	o = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if o == 0 {
		goto d
	}
	k = 0
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, n, k)
	a = m.M
	if p == k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	l = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	z = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, _consts[127])) = A
	if A != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	m.G0 = c + 48
	return
f:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	s = D + 88
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	if g == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, _consts[128]))
	if F == 2 {
		goto i
	}
	G = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = G
	u = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	I = *(*int32)(unsafe.Add(a, _consts[128]))
	if I != 2 {
		goto j
	}
	Fn4273(m, u)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = t
	K = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if K == J {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 16
i:
	L = *(*int32)(unsafe.Add(a, _consts[131]))
	if E == L {
		goto f
	}
	h = c + 8
	v = 0
	N = m.G0
	w = 48
	b = N - w
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(v)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(O)
	Fn11411(m, b+36, b+47)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = S
	m.G0 = b + w
k:
	j = c + 8
	T = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	l = 1
	goto a
d:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(f))) = 19765771
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	l = r
	goto a
h:
	x = 8
	e = c + x
	i = Fn12722(m, x)
	a = m.M
	if i != 0 {
		goto l
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, d+4)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765396
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	goto k
}
func Fn10528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, d, K, L, N, c, q, r, O, s, P, t, Q, u int32
	var R, v, S, T, w, i, x, y, U, V, f, W, g, h, j, z int32
	var e, A, X, k, l, n, o, B, p, C, D int32
	var Y, Z, aa, ab, ac, ad, E, F, G, H, ae, af, ag, ah, ai int64
	var aj float64
	I = m.G0
	b = I - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19599460
	J = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 127
	if J == 2 {
		goto c
	}
	d = b + 48
	K = 20539396
	L = 0
	N = m.G0
	c = N - 64
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = L
	r = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	s = 20539400
	P = *(*int32)(unsafe.Add(a, _consts[187]))
	if P != 2 {
		goto h
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	Fn4273(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[129])) = q
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if Q == t {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = c + 64
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if S != 1 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = H
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = G
	af = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = E
	ah = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ah
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
d:
	m.G0 = b + 128
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 0 {
		goto i
	}
	Fn10249(m, l0, w+8, l2, l3)
	a = m.M
	goto d
h:
	Fn8982(m, c+24, K, c)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if Z == 1 {
		aa = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	R = *(*int32)(unsafe.Add(a, _consts[188]))
	if R != 0 {
		goto j
	}
	v = u
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	goto b
j:
	v = s
	goto k
i:
	i = Fn12723(m, 72)
	a = m.M
	if i != 0 {
		goto l
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < 0 {
		goto m
	}
	y = 3
n:
	switch y {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	D = b + 48
	Fn10560(m, D, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 2147483710
	base.MemoryCopy(m, i, D, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8633(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	if C < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto a
t:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	if 0 <= B {
		goto v
	}
	goto e
s:
	z = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if X != z {
		goto y
	}
	l = A
	n = z
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	aj = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aj
	goto a
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto z
	}
	j = 4
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(U)
	goto a
m:
	y = x ^ -2147483648
	goto n
z:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = f << 2
	h = Fn12722(m, g)
	a = m.M
	if h == 0 {
		goto x
	}
	if g == 0 {
		j = h
		goto g
	}
	base.MemoryCopy(m, h, W, g)
	j = h
	goto g
y:
	if e == 0 {
		l = 1
		n = 0
		goto f
	}
	k = Fn12722(m, e)
	a = m.M
	if k == 0 {
		goto w
	}
	if e == 0 {
		goto A
	}
	base.MemoryCopy(m, k, A, e)
A:
	l = k
	n = e
	goto f
}
func Fn10641(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, h, D, E, F, G, e, i, n, H, o, p, q, r, s int32
	var t, I, j, k, u, v, w, J, K, d, f, x, y, z, L, N int32
	var O, g, P, A, Q, R, S, l, T, c int32
	var U, V, B int64
	_, _ = H, Q
	C = m.G0
	b = C - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[129]))
	if h <= -1 {
		goto c
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = h + 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if E == D {
		goto d
	}
	F = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	i = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if i == 1 {
		goto e
	}
	n = i
f:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(n)
	if i != 1 {
		goto a
	}
	H = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(o)
	if o == p {
		goto g
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	if r == q {
		goto h
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[135]))
	I = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, _consts[136])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[134])) = s
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(s)
	j = q
i:
	k = *(*int32)(unsafe.Add(a, uint32(t+j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	w = j + 4
	if r<<2 != w {
		j = w
		goto i
	}
	if I == 0 {
		goto a
	}
	Fn12725(m, t)
	a = m.M
a:
	m.G0 = e + 16
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = K
j:
	if d == -1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == d {
		goto l
	}
	x = f
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	if f != d {
		d = f
		goto j
	}
	y = 0
	z = Fn3050(m, 19595148, 20, 1, y, y)
	a = m.M
	if z == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L + -1
	A = z
o:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = R + -1
	m.G0 = b + 48
	return A
p:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	B = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(B)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(B)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G0
	l = S - 16
	m.G0 = l
	if h != -1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, l+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = F
	goto f
h:
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(J)
	goto a
g:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	N = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if N != 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	Fn8567(m, g, 12, 4657)
	a = m.M
	A = 0
	goto o
l:
	x = d + 1
	goto m
r:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, k, e, A, l, f, b, B, n, o, i, p, C, g, q int32
	var D, c, h, r, E, s, t, u, v, w, x, F, d, G, j int32
	_ = y
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = k
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if A != 4909 {
		goto g
	}
	l = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if f != 0 {
		goto i
	}
	n = 0
	o = 4909
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		g = i
		goto b
	}
	if i == 0 {
		p = o
		goto c
	}
	g = i
b:
	if g != 0 {
		j = g
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = D
k:
	if c != -1 {
		goto l
	}
	j = 0
d:
	*(*int32)(unsafe.Add(a, _consts[129])) = z
	return j
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if q != 0 {
		e = q
		goto f
	}
	goto e
c:
	C = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = C
	goto b
m:
	if b == 0 {
		goto e
	}
	p = b
	goto c
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if B&2 != 0 {
		goto m
	}
	n = base.B2i32(b == 0)
	o = b
	goto j
i:
	b = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if b == 4909 {
		l = f
		goto h
	}
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, E, l2)
	a = m.M
	if s != 0 {
		d = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto p
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		d = u
		goto a
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto q
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		d = w
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x != 0 {
		goto r
	}
	d = 0
a:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G + -1
	j = d
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == c {
		goto s
	}
	r = h
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	if h != c {
		c = h
		goto k
	}
	goto o
s:
	r = c + 1
	goto t
r:
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	d = F
	goto a
}
func Fn10648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, d, e, u, j, f, k, v, w, g, x, l, n, o int32
	var p, h, q, i, y, z, c int32
	var A, B, r int64
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = t
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = base.B2i32(e == d)
	if e == d {
		goto e
	}
	j = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j
	if u == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < 1073741824 {
		h = f
		q = k
		goto a
	}
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = y + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	r = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(r)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	i = h
	goto b
g:
	o = 20198636
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < p {
		i = o
		goto b
	}
	h = o
	q = p
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if v != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
e:
	j = d + 1
	goto f
}
func Fn10649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, d, e, u, j, f, k, v, w, g, x, l, n, o int32
	var p, h, q, i, y, z, c int32
	var A, B, r int64
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = t
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = base.B2i32(e == d)
	if e == d {
		goto e
	}
	j = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j
	if u == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < 1073741824 {
		h = f
		q = k
		goto a
	}
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = y + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	r = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(r)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	i = h
	goto b
g:
	o = 20198636
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < p {
		i = o
		goto b
	}
	h = o
	q = p
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if v != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
e:
	j = d + 1
	goto f
}
func Fn10650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, d, e, u, j, f, k, v, w, g, x, l, n, o int32
	var p, h, q, i, y, z, c int32
	var A, B, r int64
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = t
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = base.B2i32(e == d)
	if e == d {
		goto e
	}
	j = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j
	if u == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < 1073741824 {
		h = f
		q = k
		goto a
	}
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = y + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	r = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(r)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	i = h
	goto b
g:
	o = 20198636
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < p {
		i = o
		goto b
	}
	h = o
	q = p
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if v != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
e:
	j = d + 1
	goto f
}
func Fn10842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, c, b, f, g, q, h, e, i, d, r, s int32
	var t, j, k, l, n, o int64
	_ = q
	p = m.G0
	c = p - 48
	m.G0 = c
	if l1 != 1 {
		goto b
	}
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	g = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	q = 0
	j = *(*int64)(unsafe.Add(a, _consts[189]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = c + 48
	return
c:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		d = e
		goto e
	}
	i = e + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	d = i
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if r != 2 {
		goto f
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(s)
f:
	if !(d < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	if d != 0 {
		goto a
	}
	Fn2144(m, l2)
	a = m.M
	goto a
}
func Fn10994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, w, ai, g, x, aj, ak, al, B, C, i, am, D, E, an int32
	var F, ao, G, H, ap, I, J, K, aq, l, L, N, O, n, o, p int32
	var e, ar, as, P, q, at, au, av, aw, j, Q, R, ax, ay, az, aA int32
	var r, S, aB, T, c, aC, k, s, U, t, V, d, aD, f, aE, aF int32
	var W, X, u, Y, Z, aa, y, h, v, z, A, aG, aH, ab, ac, ad int32
	var ae int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, af, aV, aW int64
	var aX, aY, ag int64
	_ = ap
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	w = b + 48
	ai = m.G0
	g = ai - 16
	m.G0 = g
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 20193232 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if aj&536870912 != 0 {
		goto b
	}
	ak = Fn2627(m, x, 20193232)
	a = m.M
	if ak != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	p = -1
e:
	m.G0 = g + 16
	if p < 0 {
		goto j
	}
	if p == 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e != 20198636 {
		goto l
	}
	ab = -1
	af = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	ac = 0
	ag = af
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	m.G0 = b + 96
	return
o:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ac = 1
	ag = aY
	goto n
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -8589934592
	goto a
l:
	V = 48
	d = b + V
	aD = m.G0
	f = aD - V
	m.G0 = f
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+87)))
	if aF&16 != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[194]))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = W + 1
r:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
s:
	u = Fn12722(m, 8)
	a = m.M
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Y)
	A = Z
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	m.G0 = f + 48
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aG != 0 {
		goto p
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = aH
	af = aU
	goto m
j:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	P = as + 88
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ar
	if q == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, _consts[128]))
	if au == 2 {
		goto v
	}
	av = 0
	aw = m.G0
	j = aw - 16
	m.G0 = j
	Q = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = av
	R = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 95
	ax = *(*int32)(unsafe.Add(a, _consts[128]))
	if ax != 2 {
		goto w
	}
	Fn4273(m, R)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = Q
	az = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if az == ay {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = j + 16
v:
	aA = *(*int32)(unsafe.Add(a, _consts[131]))
	if at == aA {
		goto o
	}
	r = b + 16
	S = 0
	aB = m.G0
	T = 48
	c = aB - T
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(S)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aC)
	Fn11411(m, c+36, c+47)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = aL
	m.G0 = c + T
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	t = b + 16
	aM = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	goto a
b:
	al = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if al != 20225472 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if B != -1 {
		K = B
		goto h
	}
y:
	C = Fn2165(m, l2)
	a = m.M
	if C != -1 {
		K = C
		goto h
	}
	i = Fn4125(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i+4)))
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	if am == D {
		goto z
	}
	Fn4105(m, i)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	p = -1
	goto e
h:
	aq = Fn1781(m, l1, l2, K, g+12)
	a = m.M
	if aq != -3 {
		goto A
	}
	n = 0
	o = -1
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	p = o
	goto e
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if E != 20193232 {
		goto B
	}
	G = 17036955
	H = D
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	ap = Fn4103(m, H, G, g)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
B:
	an = Fn2627(m, E, 20193232)
	a = m.M
	if an != 0 {
		goto D
	}
	F = 17036996
E:
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	G = F
	H = ao
	goto C
D:
	F = 17036955
	goto E
A:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l == 0 {
		L = 0
		n = L
		o = L
		goto d
	}
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		n = l
		o = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	n = l
	o = N
	goto d
u:
	k = b + 16
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto F
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11406(m, j+4)
	a = m.M
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(U)
	goto x
G:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	aa = Fn3114(m, e, f+44)
	a = m.M
	if aa == 0 {
		Fn8616(m, f+8)
		a = m.M
		aQ = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aQ
		y = f + 16
		aR = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = aR
		aS = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = aS
		aT = *(*int64)(unsafe.Add(a, uint32(y)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aT
		A = 1
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if h != 0 {
		goto H
	}
	z = 1
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	A = 0
	goto f
H:
	v = Fn12722(m, h)
	a = m.M
	if v == 0 {
		goto G
	}
	if h == 0 {
		z = v
		goto i
	}
	base.MemoryCopy(m, v, aa, h)
	z = v
	goto i
}
func Fn11107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, B, T, C, o, j, D, E, p, q, r, s, t, u, v, b int32
	var w, k, x, F, U, V, W, i, y, G, X, H, z, Y, Z, aa int32
	var ab, ac, l, I, J, A, K, ad, c, ae, d, af, e, ag, L, ah int32
	var f, ai, g, aj, h int32
	var N, O, P, Q, R, S int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) <= uint32(l3) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B+l3*20)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = T
e:
	if uint32(o) <= uint32(j) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+j<<3)+4))
	if D != 0 {
		j = D
		goto e
	}
	if uint32(n) <= uint32(l2) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(B+l2*20)+8))
	if E == 0 {
		goto a
	}
	p = l1 + 36
	r = E
	t = o << 3
	v = C
	w = o
	x = j
	q = r
	s = t
	u = v
	b = w
	k = x
h:
	if uint32(b) <= uint32(q) {
		goto i
	}
	F = q << 3
	U = *(*int32)(unsafe.Add(a, uint32(u+F)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b != V {
		l = u
		goto b
	}
	W = m.G0
	i = W - 16
	m.G0 = i
	y = 4
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = G << 1
	if uint32(y) < uint32(H) {
		goto j
	}
	z = y
k:
	Fn11030(m, i+y, G, X, z, 4, 8)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Y != 1 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, Z, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G0
	h = aj - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l3
	S = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = S | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = S | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19622748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G0
	g = ai - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	R = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = R | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19622764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G0
	f = ah - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	Q = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19622780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(l+F)+4))
	if L != 0 {
		r = L
		t = s + 8
		v = l
		w = A
		x = b
		q = r
		s = t
		u = v
		b = w
		k = x
		goto h
	}
	goto a
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(ag+l3*20)+8)) = b
	goto c
n:
	af = m.G0
	e = af - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	P = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = P | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19622812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ae = m.G0
	d = ae - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	O = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19622796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = l + s
	*(*int32)(unsafe.Add(a, uint32(I))) = U
	J = 0
	*(*int32)(unsafe.Add(a, uint32(I+4))) = J
	A = b + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = A
	if k == J {
		goto o
	}
	if uint32(b) < uint32(k) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l+k<<3)+4)) = b
	goto c
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	l = ac
	goto b
j:
	z = H
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ab
	m.G0 = i + 16
	goto p
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l3) < uint32(K) {
		goto m
	}
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	N = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19622828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, n, J, K, L, N, i, o, t, O, u, v, w, x, y int32
	var z, P, p, q, A, B, C, Q, R, g, j, D, k, d, S, T int32
	var U, V, W, e, E, X, F, h, r, f, Y, Z, aa, l, ab, G int32
	var ac, ad, ae, s, af, c int32
	var ag, ah, H int64
	_, _ = O, ac
	I = m.G0
	b = I - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[129]))
	if n <= -1 {
		goto e
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = n + 1
	K = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if K == J {
		goto f
	}
	L = 0
	N = m.G0
	i = N - 16
	m.G0 = i
	o = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if o == 1 {
		goto g
	}
	t = o
h:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(t)
	if o != 1 {
		goto b
	}
	O = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(u)
	if u == v {
		goto i
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[134]))
	if x == w {
		goto j
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[135]))
	P = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, _consts[136])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[134])) = y
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(y)
	p = w
k:
	q = *(*int32)(unsafe.Add(a, uint32(z+p)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	if B != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	C = p + 4
	if x<<2 != C {
		p = C
		goto k
	}
	if P == 0 {
		goto b
	}
	Fn12725(m, z)
	a = m.M
b:
	m.G0 = i + 16
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = R
l:
	if g == -1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == g {
		goto n
	}
	D = j
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	if j != g {
		g = j
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if -1 < d {
		goto p
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, T, 16907759)
	a = m.M
	f = S
a:
	if f == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y + -1
	G = f
r:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = ad + -1
	m.G0 = b + 48
	return G
s:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	af = m.G0
	c = af - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	H = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(H)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(H)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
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
e:
	ae = m.G0
	s = ae - 16
	m.G0 = s
	if n != -1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, s+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = L
	goto h
j:
	Q = 0
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(Q)
	goto b
i:
	Fn10203(m, i+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	Z = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if Z != 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	l = Fn12723(m, 12)
	a = m.M
	if l == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ah
	Fn8567(m, l, 12, 4657)
	a = m.M
	G = 0
	goto r
n:
	D = g + 1
	goto o
p:
	if k == 0 {
		goto v
	}
	if d == 1 {
		U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		f = U*24 + 20268852
		goto a
	}
v:
	if d == 0 {
		f = 20268832
		goto a
	}
	if !(uint32(d) < 2147483631) {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, W, 16928966)
		a = m.M
		f = V
		goto a
	}
	e = Fn2372(m, d+17)
	a = m.M
	if e == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = E + 1
x:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d+16))) = uint8(X)
	h = e
y:
	if k == 0 {
		r = h
		goto c
	}
	if d == 0 {
		r = h
		goto c
	}
	base.MemoryCopy(m, h+16, k, d)
	f = h
	goto a
c:
	f = r
	goto a
w:
	F = Fn4137(m)
	a = m.M
	if F != 0 {
		h = F
		goto y
	}
	r = 0
	goto c
u:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, c, n, N, O, h, P, d, y, Q, R, S, T, z, U, V int32
	var W, X, Y, Z, A, o, i, aa, e, B, ab, ac, ad, ae, C, af int32
	var ag, ah, ai, aj, ak, s, l, t, j, al, f, D, am, an, ao, ap int32
	var E, aq, ar, as, at, F, au, av, k, u, v, aw, g, G, ax, ay int32
	var az, aA, H, aB, aC, aD, aE, I, aF, aG, J, w, x, aH, b, aI int32
	var p, q int32
	var aJ, aK, aL, aM, r, K int64
	L = m.G0
	c = L - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+354)))
	if N != 1 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+355)))
	if O != 0 {
		goto l
	}
k:
	h = c + 20
	P = m.G0
	d = P - 32
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(y)+354)))
	if Q != 0 {
		goto m
	}
	Fn11517(m, h, l1, l2, l3, l4, l5)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R == 0 {
		goto f
	}
a:
	m.G0 = d + 32
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Y == 0 {
		goto g
	}
n:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = aI
	q = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = c + 32
	return
o:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+348))
	if ak == 1 {
		goto p
	}
	s = A << 3
	l = Fn12723(m, s)
	a = m.M
	if l == 0 {
		goto q
	}
	t = s + -4
	if t == 0 {
		goto r
	}
	base.MemoryFill(m, l, int32(0), t)
r:
	*(*int32)(unsafe.Add(a, uint32(t+l))) = 0
	j = c + 20
	al = m.G0
	f = al - 32
	m.G0 = f
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+354)))
	if am != 0 {
		goto s
	}
	Fn11517(m, j, l1, l2, l3, l, o)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if an == 0 {
		goto h
	}
c:
	m.G0 = f + 32
	F = l5 << 2
	if F == 0 {
		goto t
	}
	base.MemoryCopy(m, l4, l, F)
t:
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn12726(m, l)
	a = m.M
	p = av
	q = au
	goto b
g:
	p = l1
	q = 0
	goto b
l:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+324))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	o = A << 1
	if uint32(l5) < uint32(o) {
		goto o
	}
	i = c + 20
	aa = m.G0
	e = aa - 32
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B)+354)))
	if ab != 0 {
		goto u
	}
	Fn11517(m, i, l1, l2, l3, l4, l5)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if ac == 0 {
		goto i
	}
d:
	m.G0 = e + 32
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj != 0 {
		goto n
	}
	goto g
v:
	if S&1 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	Fn11516(m, d+4, l3, U, z, z, d+16)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 2 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	Fn8600(m, 20105300, 43, d+16, 19769396, 19770144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto a
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y)+355)))
	Fn11517(m, h, l1, l2, l3, l4, l5)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T != 0 {
		goto v
	}
	goto f
w:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(h))) = aJ
	goto a
x:
	if ad&1 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	Fn11516(m, e+4, l3, af, C, C, e+16)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag != 2 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	Fn8600(m, 20105300, 43, e+16, 19769396, 19770144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto d
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B)+355)))
	Fn11517(m, i, l1, l2, l3, l4, l5)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae != 0 {
		goto x
	}
	goto i
y:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	aK = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(i))) = aK
	goto d
z:
	J = 0
	w = 2
	x = 19770128
	aH = m.G0
	b = aH - 32
	m.G0 = b
	if uint32(w) < uint32(l5) {
		goto A
	}
	r = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(J) <= uint32(l5) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8571(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	k = c + 20
	u = c + 12
	v = 2
	aw = m.G0
	g = aw - 32
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G)+354)))
	if ax != 0 {
		goto C
	}
	Fn11517(m, k, l1, l2, l3, u, v)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if ay == 0 {
		goto j
	}
e:
	m.G0 = g + 32
	if 3 <= uint32(l5) {
		goto z
	}
	I = l5 << 2
	if I == 0 {
		goto D
	}
	base.MemoryCopy(m, l4, c+12, I)
D:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = aG
	q = aF
	goto b
E:
	if ao&1 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	Fn11516(m, f+4, l3, aq, E, E, f+16)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar != 2 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = as
	Fn8600(m, 20105300, 43, f+16, 19769396, 19770144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto c
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+355)))
	Fn11517(m, j, l1, l2, l3, l, o)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if ap != 0 {
		goto E
	}
	goto h
F:
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at
	aL = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(j))) = aL
	goto c
G:
	if az&1 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	Fn11516(m, g+4, l3, aB, H, H, g+16)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aC != 2 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
	Fn8600(m, 20105300, 43, g+16, 19769396, 19770144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto e
C:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(G)+355)))
	Fn11517(m, k, l1, l2, l3, u, v)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if aA != 0 {
		goto G
	}
	goto j
H:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aE
	aM = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(k))) = aM
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	K = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, d, f, e, o, p, q, g, h, r, i, j, s, c int32
	var k int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	l = m.G0
	b = l - 80
	m.G0 = b
	Fn11918(m, b+16, l1, 0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n == -2 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
a:
	m.G0 = b + 80
	return
c:
	Fn8594(m, 19771780, 115, 19771840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = 0
	j = 16
	s = m.G0
	c = s - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 20089660
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + j
	k = 19630168
	Fn9160(m, i, c+8, k, c+12, k, i, b, 19771856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if o == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11919(m, b+16, q, d, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != -2 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	goto a
}
func Fn11983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, B, b, e, C, D, E, o, p, f, g, h, q, r, i, s int32
	var t, j, u, v, w, F, x, G, H, y, I, J, K, L, k, N int32
	var c, O int32
	var P, l, Q, z, A, d int64
	_ = F
	n = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	e = 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19631682, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == n {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	g = f
	h = f + 8
	q = p
	l = (P ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -96
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	z = -9187201950435737472
	A = Q & z
	if A == z {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = A ^ -9187201950435737472
e:
	v = 12
	w = j + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + -12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + -4
	F = Fn9334(m, b, b+8, 5008, b+v, 5009)
	a = m.M
	x = q + -1
	if x != 0 {
		g = j
		h = u
		q = x
		l = (d + -1) & d
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19630315
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19630448
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if H == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	J = *(*int32)(unsafe.Add(a, uint32(y+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19774971, 1)
	a = m.M
	k = L
	goto b
c:
	if o != 0 {
		k = e
		goto b
	}
	goto a
	goto a
}
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, l, n, g, o, p, h, q, r, e, s, f, t, u int32
	var v, i, w, x, j, y, z, A, B, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	l = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 39)
	a = m.M
	if l == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 16
	return c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11160(m, b, n, 1, 0)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if uint32(g) < 129 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, o)
	a = m.M
	if p != 0 {
		goto b
	}
f:
	e = 1
	s = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 39)
	a = m.M
	if s != 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	t = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, 20089803, 3)
	a = m.M
	if t != 0 {
		c = e
		goto a
	}
	u = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 39)
	a = m.M
	if u != 0 {
		c = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn11160(m, b, v, 1, 0)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if uint32(i) < 129 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, w)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 39)
	a = m.M
	if z == 0 {
		goto i
	}
	c = 1
	goto a
b:
	c = 1
	goto a
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+h, g-h)
	a = m.M
	if r == 0 {
		goto f
	}
	goto b
c:
	c = 1
	goto a
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	y = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+j, i-j)
	a = m.M
	if y == 0 {
		goto h
	}
	goto c
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A != 1 {
		c = 0
		goto a
	}
	B = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, 20089806, 12)
	a = m.M
	c = B
	goto a
}
func Fn12226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, c, Z, B, aa, C, p, b, d, q, D, ab, ac, ad, ae, E int32
	var r, af, j, ag, k, ah, F, l, ai, s, f, G, H, I, J, t int32
	var K, L, N, u, O, P, aj, h, g, ak, al, n, Q, am, e, v int32
	var R, S, an, T, w, U, x, ao, ap, aq, ar, as, at, V, o, i int32
	var W, au, av, y, z, X, A int32
	Y = m.G0
	c = Y - 16
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	C = 512
	p = Fn12723(m, C)
	a = m.M
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 512
	b = p
	d = C
j:
	q = *(*int32)(unsafe.Add(a, _consts[195]))
	if b != 0 {
		goto k
	}
	D = Fn12683(m, q)
	a = m.M
	if D != 0 {
		E = D
		goto d
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = 48
	r = ab
e:
	if r == 0 {
		goto l
	}
	if b&3 == 0 {
		f = b
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if af != 0 {
		goto m
	}
	g = b - b
n:
	if uint32(d) <= uint32(g) {
		o = b
		i = d
		goto c
	}
	if g != 0 {
		goto o
	}
	Fn12726(m, b)
	a = m.M
	o = 1
	i = 0
c:
	W = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	au = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, B, 20104107, 17)
	a = m.M
	if au != 0 {
		goto f
	}
	if aa&1 != 0 {
		goto p
	}
	av = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, B, 20104124, 88)
	a = m.M
	if av != 0 {
		goto f
	}
p:
	y = 0
	if y < i {
		X = y
		goto g
	}
	A = y
h:
	m.G0 = c + 16
	return A
i:
	Fn8571(m, 1, 512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if d != 0 {
		Fn12726(m, b)
		a = m.M
	}
	o = b
	i = -1
	goto c
o:
	V = Fn12728(m, b, g)
	a = m.M
	if V == 0 {
		goto r
	}
	o = V
	i = g
	goto c
l:
	ak = *(*int32)(unsafe.Add(a, _consts[196]))
	if ak == 20103312 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[196])) = 20103312
s:
	al = *(*int32)(unsafe.Add(a, _consts[90]))
	if al != 68 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	n = c + 4
	Q = 1
	am = m.G0
	e = am - 16
	m.G0 = e
	v = Q + d
	if uint32(Q) <= uint32(v) {
		goto t
	}
	R = 0
	Fn8633(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = E
	goto e
k:
	ac = Fn12685(m, q)
	a = m.M
	if !(uint32(ac+1) <= uint32(d)) {
		ad = 0
		*(*int32)(unsafe.Add(a, _consts[90])) = 68
		r = ad
		goto e
	}
	ae = Fn12681(m, b, q)
	a = m.M
	E = ae
	goto d
b:
	g = h - b
	goto n
a:
	G = f + -5
	H = f + -4
u:
	I = 4
	J = G + I
	t = H + I
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = t
		goto u
	}
	N = J
	u = t
v:
	O = 1
	P = N + O
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aj != 0 {
		N = P
		u = u + O
		goto v
	}
	h = P
	goto b
m:
	j = b + 1
	if j&3 == 0 {
		f = j
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag == 0 {
		h = j
		goto b
	}
	k = b + 2
	if k&3 == 0 {
		f = k
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		h = k
		goto b
	}
	F = 3
	l = b + F
	if l&F == 0 {
		f = l
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai == 0 {
		h = l
		goto b
	}
	s = b + 4
	if s&3 != 0 {
		h = s
		goto b
	}
	f = s
	goto a
w:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = as
	d = at
	goto j
t:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = S << 1
	if uint32(v) < uint32(T) {
		goto x
	}
	w = v
y:
	U = 8
	if uint32(U) < uint32(w) {
		goto z
	}
	x = U
A:
	Fn12224(m, e+4, S, an, x)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao != 1 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, ap, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	w = T
	goto y
z:
	x = w
	goto A
B:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ar
	m.G0 = e + 16
	goto w
r:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn12726(m, o)
	a = m.M
	A = X
	goto h
f:
	z = 1
	if i < z {
		A = z
		goto h
	}
	X = z
	goto g
}
func Fn12232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, y, b, i, l, z, n, o, A, B, C, d, p, f, j, q int32
	var g, h, D, E, F, r, G, k int32
	var e, s, t, u, v, w, x int64
	c = l1
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(c) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
		d = 1
	} else {
		i = c&63 | -128
		l = int32(uint32(c) >> 6)
		if 2048 <= uint32(c) {
			n = int32(uint32(c) >> 12)
			o = l&63 | -128
			if 65535 < uint32(c) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(o)
				B = n&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(B)
				C = int32(uint32(c)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
				d = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(o)
				A = n | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(A)
				d = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
			z = l | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
			d = 2
		}
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f)+8))
	s = 4294967295
	if uint64(e) < uint64(s) {
		t = e
	} else {
		t = s
	}
	q = j - base.I32_wrap_i64(t)
	if uint32(j) < uint32(q) {
		g = p
	} else {
		g = q
	}
	if uint32(d) < uint32(g) {
		h = d
	} else {
		h = g
	}
	if h == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(f)))
		u = base.I64_extend_i32_u(j)
		if uint64(e) < uint64(u) {
			v = e
		} else {
			v = u
		}
		base.MemoryCopy(m, D+base.I32_wrap_i64(v), b+12, h)
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e + base.I64_extend_i32_u(h)
	if uint32(d) <= uint32(g) {
		k = p
	} else {
		E = 0
		w = *(*int64)(unsafe.Add(a, _consts[197]))
		x = 255
		if w&x == x {
			k = E
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			if F != 3 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				G = *(*int32)(unsafe.Add(a, uint32(r)+12))
				m.T0[G].(func(*base.Module, int32))(m, r)
				a = m.M
			}
			*(*int64)(unsafe.Add(a, uint32(l0))) = w
			k = 1
		}
	}
	m.G0 = b + 16
	return k
}
func Fn12276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, t, b, j, o, f, u, p, k, v, q, w, h, i, c, g int32
	var x, r, l, y, s, z, d, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = l0
	j = t
e:
	o = base.B2i32(b == l0+l1)
	if b == l0+l1 {
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if f <= -1 {
		goto f
	}
	h = b + 1
	i = f & 255
b:
	if j == n {
		goto a
	}
	c = j
g:
	g = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if g <= -1 {
		goto h
	}
	d = c + 1
	e = g & 255
c:
	if 13 < uint32(e) {
		goto d
	}
	if int32(1)<<(uint(e)%32)&9728 == 0 {
		goto d
	}
	if d != n {
		c = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return o
a:
	return o
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	p = u & 63
	k = f & 31
	if !(4294967263 < uint32(f)) {
		h = b + 2
		i = k<<6 | p
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	q = p<<6 | v&63
	if !(4294967280 <= uint32(f)) {
		h = b + 3
		i = q | k<<12
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	h = b + 4
	i = q<<6 | w&63 | k<<18&1835008
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	if e == i {
		b = h
		j = d
		goto e
	}
	goto a
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = x & 63
	l = g & 31
	if !(4294967263 < uint32(g)) {
		d = c + 2
		e = l<<6 | r
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	s = r<<6 | y&63
	if !(4294967280 <= uint32(g)) {
		d = c + 3
		e = s | l<<12
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	d = c + 4
	e = s<<6 | z&63 | l<<18&1835008
	goto c
}
func Fn12316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, e, f, g, h, i, j, k, l, d, n, x, o, p, q int32
	var r, s, y, z, A, t, u, v, c int32
	var B int64
	w = m.G0
	b = w - 176
	m.G0 = b
	e = -1
	switch l1 + e {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 28
	c = e
a:
	m.G0 = b + 176
	return c
d:
	q = Fn12346(m, l0, b+80)
	a = m.M
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = q
	c = -1
	goto a
c:
	f = b + 80
	g = 0
	base.MemoryFill(m, f, g, int32(96))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(h)
	i = Fn12371(m, f, b+16, 2, b+12)
	a = m.M
	if i != g {
		*(*int32)(unsafe.Add(a, _consts[90])) = i
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto b
	}
	l = k
	d = b + 32
f:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d+-8))))
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = n
	c = -1
	goto a
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	c = p
	goto a
h:
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(B)
	c = 0
	goto a
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+-6))))
	if x == 1 {
		goto h
	}
	o = l + -1
	if o == 0 {
		goto b
	}
	l = o
	d = d + 32
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	r = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2 + r
	s = 0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+82)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto i
	}
	t = s
j:
	u = y&65531 | t
	*(*uint16)(unsafe.Add(a, uint32(b)+82)) = uint16(u)
	v = Fn12347(m, l0, u)
	a = m.M
	if v == 0 {
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = v
	c = -1
	goto a
i:
	t = r
	goto j
}
func Fn12599(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var j, w, x, k, f int32
	var e, l int64
	var n, b, g, d, o, a, h, c, p, q, r, s, t, i, u, v float64
	j = 0
	e = base.I64_reinterpret_f64(l0)
	w = base.B2i32(uint64(e&9223372002495037440) < 4604249089280835585)
	if w == j {
		x = base.B2i32(-1 < e)
		if -1 < e {
			n = l1
		} else {
			n = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), n))
		g = float64(0)
		k = x
	} else {
		b = l0
		g = l1
		k = j
	}
	d = base.F64_mul(b, b)
	o = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	h = base.F64_add(base.F64_mul(o, float64(0.3333333333333341)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), g)), g))
	c = base.F64_add(b, h)
	if uint64(e&9223372002495037440) < 4604249089280835585 {
		if l2 == 0 {
			v = c
		} else {
			t = base.F64_div(float64(-1), c)
			l = -4294967296
			i = base.F64_reinterpret_i64(base.I64_reinterpret_f64(t) & l)
			u = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & l)
			v = base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(i, base.F64_sub(h, base.F64_sub(u, b))), base.F64_add(base.F64_mul(i, u), float64(1)))), i)
		}
		return v
	}
	f = 1
	p = base.F64_convert_i32_s(f - l2<<(uint(f)%32))
	q = base.F64_add(b, base.F64_sub(h, base.F64_div(base.F64_mul(c, c), base.F64_add(c, p))))
	r = base.F64_sub(p, base.F64_add(q, q))
	if k&f != 0 {
		s = r
	} else {
		s = base.F64_neg(r)
	}
	return s
}
func Fn12717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, S, b, T, U, V, W, X, Y, k, c, l, w, x, g, y int32
	var z, d, A, n, B, C, h, D, i, E, F, Z, aa, G, ab, o int32
	var H, I, J, p, ac, K, L, ad, q, r, j, ae, af, ag, N, O int32
	var P, s, t, e, Q, R, u int32
	var f int64
	_, _ = Y, af
	v = 0
	S = m.G0
	b = S - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	T = Fn12718(m, v, l1, b+200, b+80, b+160)
	a = m.M
	if v <= T {
		goto c
	}
	u = -1
b:
	m.G0 = b + 208
	return u
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= U {
		goto d
	}
	E = 1
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F & -33
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	o = aa
g:
	H = -1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = I + H | I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J&8 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J | 32
	K = -1
i:
	if K != 0 {
		q = H
		r = o
		goto j
	}
	L = o
k:
	ad = Fn12718(m, l0, l1, b+200, b+80, b+160)
	a = m.M
	q = ad
	r = L
j:
	if r == 0 {
		O = q
		goto l
	}
	j = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if ag != 0 {
		goto m
	}
	N = -1
n:
	O = N
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P | F&32
	if P&32 != 0 {
		goto o
	}
	s = O
p:
	if E != 0 {
		u = s
		goto b
	}
	t = l0 + 68
q:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == e {
		goto r
	}
	Q = e
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	if e != e {
		goto q
	}
	if e&1073741824 == 0 {
		goto t
	}
	R = 1
	Fn12491(m, t, R, R)
	a = m.M
t:
	u = s
	goto b
d:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[51]))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if W == 20541328 {
		goto u
	}
	Y = Fn12480(m, 20541328)
	a = m.M
u:
	k = *(*int32)(unsafe.Add(a, _consts[52]))
	if X&-1073741825 == k {
		i = V
		goto a
	}
	c = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto v
	}
	w = k
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 1
	if l == 0 {
		i = x
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = k | 1073741824
	if g != 0 {
		goto x
	}
	z = y
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if g == 0 {
		i = x
		goto a
	}
	d = g
z:
	if d&1073741824 != 0 {
		C = d
		goto A
	}
	A = d | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == d {
		goto B
	}
	B = n
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if n != d {
		goto D
	}
	C = A
A:
	Fn12492(m, c, C, 1)
	a = m.M
D:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto E
	}
	D = y
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if h != 0 {
		d = h
		goto z
	}
	i = 1
a:
	E = base.B2i32(i == 0)
	goto e
v:
	w = l
	goto w
x:
	z = g
	goto y
B:
	B = A
	goto C
E:
	D = h
	goto F
f:
	G = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		L = G
		goto k
	}
	o = G
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p + ac
	K = 0
	goto i
m:
	N = q
	goto n
o:
	s = -1
	goto p
r:
	Q = 0
	goto s
}
func Fn12731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, L, af, u, b5, G, N, q, al, aP, aQ, aR, aS, aT, t, H int32
	var am, b6, b7, O, aU, aV, b8, b9, f, ca, aW, ag, o, d, cb, v int32
	var an, cc, cd, P, aX, aY, aZ, a0, a1, w, Q, ao, R, a2, a3, a4 int32
	var a5, j, a6, a7, ce, cf, cg, ch, ap, aq, b, h, S, ci, cj, ck int32
	var a8, cl, a9, ba, cm, cn, ah, T, x, ar, co, cp, U, bb, bc, bd int32
	var be, bf, y, V, as, W, bg, bh, k, bi, bj, cq, cr, cs, ct, at int32
	var au, r, av, bk, bl, bm, cu, aw, bn, bo, I, ax, bp, bq, br, cv int32
	var ay, z, cw, bs, bt, bu, A, az, aA, aB, J, ai, bv, cx, g, bw int32
	var aj, p, e, cy, B, aC, cz, cA, X, bx, by, bz, bA, bB, C, Y int32
	var aD, Z, bC, bD, bE, bF, l, bG, bH, cB, cC, cD, cE, aE, aF, c int32
	var i, aa, cF, cG, cH, bI, cI, bJ, bK, cJ, cK, ak, ab, D, aG, cL int32
	var cM, ac, bL, bM, bN, bO, bP, E, ad, aH, ae, bQ, bR, n, bS, bT int32
	var cN, cO, cP, cQ, aI, aJ, s, aK, bU, bV, bW, cR, aL, bX, bY, K int32
	var aM, bZ, b0, b1, cS, aN, F, cT, b2, b3, b4 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cc, cf, cj, cm, co, cr, cz, cC, cG, cJ, cL, cO
	aO = 16
	if uint32(aO) < uint32(l0) {
		goto x
	}
	L = aO
y:
	if L&(L+-1) != 0 {
		goto z
	}
	u = L
A:
	if uint32(l1) < uint32(-64-u) {
		goto B
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = 48
	return b5
z:
	af = 32
C:
	if uint32(af) < uint32(L) {
		af = af << 1
		goto C
	}
	u = af
	goto A
x:
	L = l0
	goto y
B:
	if uint32(l1) < 11 {
		goto D
	}
	G = (l1 + 19) & -16
E:
	N = Fn12723(m, u+G+12)
	a = m.M
	if N == 0 {
		return 0
	}
	q = N + -8
	if (u+-1)&N != 0 {
		goto F
	}
	A = q
m:
	az = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if az&3 == 0 {
		goto a
	}
	aA = az & -8
	if uint32(aA) <= uint32(G+16) {
		goto a
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G | az&aB | 2
	J = A + G
	ai = aA - G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai | 3
	bv = A + aA
	cx = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cx | aB
	g = J + ai
	bw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bw&aB != 0 {
		c = J
		i = ai
		goto b
	}
	if bw&2 == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	p = aj + ai
	e = J - aj
	cy = *(*int32)(unsafe.Add(a, _consts[198]))
	if e == cy {
		goto G
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 255 < uint32(aj) {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != aC {
		goto I
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[199])) = cA & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	c = e
	i = p
b:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa&2 != 0 {
		goto J
	}
	cF = *(*int32)(unsafe.Add(a, _consts[200]))
	if g != cF {
		goto K
	}
	cG = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = c
	cH = *(*int32)(unsafe.Add(a, _consts[201]))
	bI = cH + i
	*(*int32)(unsafe.Add(a, _consts[201])) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bI | 1
	cI = *(*int32)(unsafe.Add(a, _consts[198]))
	if c != cI {
		goto g
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[202])) = bJ
	*(*int32)(unsafe.Add(a, _consts[198])) = bJ
a:
	return A + 8
D:
	G = 16
	goto E
F:
	al = N + -4
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	aQ = -8
	aR = 0
	aS = (N+u+-1)&(aR-u) + aQ
	if 15 < uint32(aS-q) {
		goto L
	}
	aT = u
M:
	t = aS + aT
	H = t - q
	am = aP&aQ - H
	if aP&3 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = am
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b6 + H
	A = t
	goto m
L:
	aT = aR
	goto M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = 1
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = am | b7&O | aU
	aV = t + am
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = b8 | O
	b9 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = H | b9&O | aU
	f = q + H
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ca | O
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aW&O != 0 {
		b = q
		h = H
		goto c
	}
	if aW&2 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	o = ag + H
	d = q - ag
	cb = *(*int32)(unsafe.Add(a, _consts[198]))
	if d == cb {
		goto O
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(ag) {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != an {
		goto Q
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[199])) = cd & base.I32_rotl(int32(-2), int32(uint32(ag)>>3))
	b = d
	h = o
c:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&2 != 0 {
		goto R
	}
	ci = *(*int32)(unsafe.Add(a, _consts[200]))
	if f != ci {
		goto S
	}
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = b
	ck = *(*int32)(unsafe.Add(a, _consts[201]))
	a8 = ck + h
	*(*int32)(unsafe.Add(a, _consts[201])) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8 | 1
	cl = *(*int32)(unsafe.Add(a, _consts[198]))
	if b != cl {
		goto h
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[202])) = a9
	*(*int32)(unsafe.Add(a, _consts[198])) = a9
d:
	A = t
	goto m
h:
	goto d
i:
	if P == 0 {
		b = d
		h = o
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a7 = a6 << 2
	ce = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[203])))
	if d != ce {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[203]))) = j
	if j != 0 {
		goto n
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, _consts[204])) = cg & base.I32_rotl(int32(-2), a6)
	b = d
	h = o
	goto c
U:
	j = 0
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = v
	b = d
	h = o
	goto c
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = 3
	if a4&a5 != a5 {
		b = d
		h = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a4 & -2
	*(*int32)(unsafe.Add(a, _consts[202])) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o | 1
	goto d
P:
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if v != d {
		aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aX)+12)) = v
		*(*int32)(unsafe.Add(a, uint32(v)+8)) = aX
		j = v
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aY == 0 {
		goto V
	}
	a0 = aY
	a1 = d + 20
W:
	Q = a0
	R = a1
	w = Q
	ao = R
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if a2 != 0 {
		Q = a2
		R = w + 20
		w = Q
		ao = R
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a3 != 0 {
		Q = a3
		R = w + 16
		w = Q
		ao = R
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	j = w
	goto i
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aZ == 0 {
		goto U
	}
	a0 = aZ
	a1 = d + 16
	goto W
n:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = j
X:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aq == 0 {
		b = d
		h = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = j
	b = d
	h = o
	goto c
T:
	ch = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if ch != d {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = j
Z:
	if j == 0 {
		b = d
		h = o
		goto c
	}
	goto n
Y:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = j
	goto Z
p:
	if 255 < uint32(r) {
		goto aa
	}
	av = r & 248
	bk = av + 20543744
	bl = *(*int32)(unsafe.Add(a, _consts[199]))
	bm = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if bl&bm != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[199])) = int32(int64(bl) | int64(bm))
	aw = bk
ac:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[205]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b+T))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T | 1
	if b != ba {
		r = T
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[202])) = T
	goto d
j:
	if U == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bj = bi << 2
	cq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[203])))
	if f != cq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[203]))) = k
	if k != 0 {
		goto q
	}
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, _consts[204])) = cs & base.I32_rotl(int32(-2), bi)
	goto e
ae:
	k = 0
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S & -2
	*(*int32)(unsafe.Add(a, uint32(b+h))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h | 1
	r = h
	goto p
S:
	ba = *(*int32)(unsafe.Add(a, _consts[198]))
	if f == ba {
		cm = 0
		*(*int32)(unsafe.Add(a, _consts[198])) = b
		cn = *(*int32)(unsafe.Add(a, _consts[202]))
		ah = cn + h
		*(*int32)(unsafe.Add(a, _consts[202])) = ah
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah | 1
		*(*int32)(unsafe.Add(a, uint32(b+ah))) = ah
		goto d
	}
	T = S&-8 + h
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 255 < uint32(S) {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x != ar {
		goto ag
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[199])) = cp & base.I32_rotl(int32(-2), int32(uint32(S)>>3))
	goto e
af:
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if x == f {
		goto ah
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bb
	k = x
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
	goto e
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bc == 0 {
		goto ai
	}
	be = bc
	bf = f + 20
aj:
	V = be
	W = bf
	y = V
	as = W
r:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bg != 0 {
		V = bg
		W = y + 20
		y = V
		as = W
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bh != 0 {
		V = bh
		W = y + 16
		y = V
		as = W
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	k = y
	goto j
ai:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bd == 0 {
		goto ae
	}
	be = bd
	bf = f + 16
	goto aj
q:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = U
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if at == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = k
ak:
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if au == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = k
	goto e
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ct != f {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = k
am:
	if k == 0 {
		goto e
	}
	goto q
al:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = k
	goto am
aa:
	if 16777215 < uint32(r) {
		I = 31
		goto an
	}
	bn = base.I32_clz(int32(uint32(r) >> 8))
	bo = 1
	I = int32(uint32(r)>>(uint(38-bn)%32))&bo | bn<<(uint(bo)%32) ^ 62
an:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ax = I << 2
	bp = *(*int32)(unsafe.Add(a, _consts[204]))
	bq = int32(1) << (uint(I) % 32)
	if bp&bq != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[203]))) = b
	*(*int32)(unsafe.Add(a, _consts[204])) = int32(int64(bp) | int64(bq))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax + 20544008
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[205])))
	aw = cu
	goto ac
ao:
	if I == 31 {
		goto ap
	}
	br = 25 - int32(uint32(I)>>1)
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[203])))
	ay = r << (uint(br) % 32)
	z = cv
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cw&-8 == r {
		goto as
	}
	bs = z + int32(uint32(ay)>>29)&4
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if bt != 0 {
		ay = ay << 1
		z = bt
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bs+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto d
ap:
	br = 0
	goto aq
as:
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	goto h
g:
	goto a
k:
	if X == 0 {
		c = e
		i = p
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bH = bG << 2
	cB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[203])))
	if e != cB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[203]))) = l
	if l != 0 {
		goto s
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, _consts[204])) = cD & base.I32_rotl(int32(-2), bG)
	c = e
	i = p
	goto b
au:
	l = 0
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = B
	c = e
	i = p
	goto b
G:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bF = 3
	if bE&bF != bF {
		c = e
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bE & -2
	*(*int32)(unsafe.Add(a, _consts[202])) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p | 1
	goto a
H:
	X = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if B != e {
		bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bx)+12)) = B
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = bx
		l = B
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if by == 0 {
		goto av
	}
	bA = by
	bB = e + 20
aw:
	Y = bA
	Z = bB
	C = Y
	aD = Z
t:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bC != 0 {
		Y = bC
		Z = C + 20
		C = Y
		aD = Z
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bD != 0 {
		Y = bD
		Z = C + 16
		C = Y
		aD = Z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	l = C
	goto k
av:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bz == 0 {
		goto au
	}
	bA = bz
	bB = e + 16
	goto aw
s:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = X
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aE == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = l
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aF == 0 {
		c = e
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = l
	c = e
	i = p
	goto b
at:
	cE = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if cE != e {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = l
az:
	if l == 0 {
		c = e
		i = p
		goto b
	}
	goto s
ay:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = l
	goto az
u:
	if 255 < uint32(s) {
		goto aA
	}
	aK = s & 248
	bU = aK + 20543744
	bV = *(*int32)(unsafe.Add(a, _consts[199]))
	bW = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if bV&bW != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[199])) = int32(int64(bV) | int64(bW))
	aL = bU
aC:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[205]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab | 1
	if c != bK {
		s = ab
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[202])) = ab
	goto a
l:
	if ac == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bT = bS << 2
	cN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[203])))
	if g != cN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[203]))) = n
	if n != 0 {
		goto v
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, _consts[204])) = cP & base.I32_rotl(int32(-2), bS)
	goto f
aE:
	n = 0
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa & -2
	*(*int32)(unsafe.Add(a, uint32(c+i))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	s = i
	goto u
K:
	bK = *(*int32)(unsafe.Add(a, _consts[198]))
	if g == bK {
		cJ = 0
		*(*int32)(unsafe.Add(a, _consts[198])) = c
		cK = *(*int32)(unsafe.Add(a, _consts[202]))
		ak = cK + i
		*(*int32)(unsafe.Add(a, _consts[202])) = ak
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak | 1
		*(*int32)(unsafe.Add(a, uint32(c+ak))) = ak
		goto a
	}
	ab = aa&-8 + i
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 255 < uint32(aa) {
		goto aF
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D != aG {
		goto aG
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[199])) = cM & base.I32_rotl(int32(-2), int32(uint32(aa)>>3))
	goto f
aF:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if D == g {
		goto aH
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bL
	n = D
	goto l
aG:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = D
	goto f
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bM == 0 {
		goto aI
	}
	bO = bM
	bP = g + 20
aJ:
	ad = bO
	ae = bP
	E = ad
	aH = ae
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bQ != 0 {
		ad = bQ
		ae = E + 20
		E = ad
		aH = ae
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bR != 0 {
		ad = bR
		ae = E + 16
		E = ad
		aH = ae
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	n = E
	goto l
aI:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bN == 0 {
		goto aE
	}
	bO = bN
	bP = g + 16
	goto aJ
v:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aI == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = n
aK:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aJ == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = n
	goto f
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if cQ != g {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = n
aM:
	if n == 0 {
		goto f
	}
	goto v
aL:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = n
	goto aM
aA:
	if 16777215 < uint32(s) {
		K = 31
		goto aN
	}
	bX = base.I32_clz(int32(uint32(s) >> 8))
	bY = 1
	K = int32(uint32(s)>>(uint(38-bX)%32))&bY | bX<<(uint(bY)%32) ^ 62
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aM = K << 2
	bZ = *(*int32)(unsafe.Add(a, _consts[204]))
	b0 = int32(1) << (uint(K) % 32)
	if bZ&b0 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[203]))) = c
	*(*int32)(unsafe.Add(a, _consts[204])) = int32(int64(bZ) | int64(b0))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM + 20544008
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto a
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[205])))
	aL = cR
	goto aC
aO:
	if K == 31 {
		goto aP
	}
	b1 = 25 - int32(uint32(K)>>1)
aQ:
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[203])))
	aN = s << (uint(b1) % 32)
	F = cS
aR:
	cT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cT&-8 == s {
		goto aS
	}
	b2 = F + int32(uint32(aN)>>29)&4
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if b3 != 0 {
		aN = aN << 1
		F = b3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b2+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto a
aP:
	b1 = 0
	goto aQ
aS:
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	goto g
}
