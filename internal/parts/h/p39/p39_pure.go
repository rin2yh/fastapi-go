//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38"
	"math"
	"unsafe"
)

func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, I, J, ah, ai, aj, ak, al, am, an, ao, ap, d, q, x, h int32
	var aq, ar, y, as, z, l, at, i, K, r, au, L, N, s, av, O int32
	var aw, P, A, Q, ax, ay, az, aA, aB, aC, aD, e, R, B, C, j int32
	var aE, aF, D, aG, E, n, aH, k, S, t, aI, T, U, u, aJ, V int32
	var aK, W, F, X, aL, aM, aN, aO, aP, aQ, aR, f, G, Y, Z, aa int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, b, ab, o, ac, ad int32
	var ae, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, c, p, be, H int32
	var af, bf, bg, bh, bi, bj, bk, bl, bm, bn, g, v, w int32
	_, _, _, _, _, _ = ar, as, at, aF, aG, aH
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ag + -23 {
	case 0:
		goto n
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
	default:
		w = l1
	}
e:
	return w
p:
	be = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = Fn110(m, l0, be, l2)
	a = m.M
	if H != 0 {
		goto t
	}
	return 0
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = 20
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	if ac != 0 {
		goto u
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, a9, 16889630)
	a = m.M
	p = a8
a:
	return p
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aa = 20
	aS = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if Y != 0 {
		goto v
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aY, 16786829)
	a = m.M
	o = aX
b:
	return o
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(j) < 1073741825 {
		goto w
	}
	aF = Fn4493(m)
	a = m.M
	k = 0
f:
	if k == 0 {
		goto c
	}
	if j < 1 {
		F = k
		goto j
	}
	S = j
	t = 8
x:
	aI = *(*int32)(unsafe.Add(a, uint32(C+t)))
	T = Fn110(m, l0, aI, l2)
	a = m.M
	if T == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+t))) = T
	U = S + -1
	if U != 0 {
		S = U
		t = t + 4
		goto x
	}
	F = k
j:
	X = 20
	aL = *(*int32)(unsafe.Add(a, uint32(l1+X)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	if l2 != 0 {
		goto y
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aR, 16785433)
	a = m.M
	G = aQ
k:
	return G
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	if h == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(h) < 1073741825 {
		goto z
	}
	ar = Fn4493(m)
	a = m.M
	i = 0
g:
	if i == 0 {
		goto d
	}
	if h < 1 {
		A = i
		goto l
	}
	K = h
	r = 8
A:
	au = *(*int32)(unsafe.Add(a, uint32(x+r)))
	L = Fn110(m, l0, au, l2)
	a = m.M
	if L == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i+r))) = L
	N = K + -1
	if N != 0 {
		K = N
		r = r + 4
		goto A
	}
	A = i
l:
	Q = 20
	ax = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	az = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if l2 != 0 {
		goto B
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aD, 16901563)
	a = m.M
	B = aC
m:
	return B
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = 20
	ah = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if I != 0 {
		goto C
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, an, 16898901)
	a = m.M
	q = am
h:
	return q
C:
	if l2 == 0 {
		ao = 0
		ap = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, ap, 16898868)
		a = m.M
		q = ao
		goto h
	}
	d = Fn5197(m, al, 36)
	a = m.M
	if d == 0 {
		q = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 26
	*(*int32)(unsafe.Add(a, uint32(d+32))) = ak
	*(*int32)(unsafe.Add(a, uint32(d+28))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ai
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+4))) = I
	q = d
	goto h
d:
	s = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if O == s {
		P = s
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aw
D:
	if P != 0 {
		w = s
		goto e
	}
	A = s
	goto l
z:
	if h != 0 {
		goto E
	}
	y = 0
F:
	if !(uint32(y) < 4294967284) {
		as = Fn4493(m)
		a = m.M
		i = 0
		goto g
	}
	z = y + 12
	l = Fn5197(m, aq, z)
	a = m.M
	if l != 0 {
		goto G
	}
	at = Fn4493(m)
	a = m.M
	i = 0
	goto g
E:
	y = h<<2 + -4
	goto F
G:
	if z == 0 {
		goto H
	}
	base.MemoryFill(m, l, int32(0), z)
H:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	i = l
	goto g
B:
	e = Fn5197(m, aB, 36)
	a = m.M
	if e == 0 {
		B = 0
		goto m
	}
	R = 28
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e+32))) = aA
	*(*int32)(unsafe.Add(a, uint32(e+R))) = az
	*(*int32)(unsafe.Add(a, uint32(e+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(e+4))) = A
	B = e
	goto m
c:
	u = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if V == u {
		W = u
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aK
I:
	if W != 0 {
		w = u
		goto e
	}
	F = u
	goto j
w:
	if j != 0 {
		goto J
	}
	D = 0
K:
	if !(uint32(D) < 4294967284) {
		aG = Fn4493(m)
		a = m.M
		k = 0
		goto f
	}
	E = D + 12
	n = Fn5197(m, aE, E)
	a = m.M
	if n != 0 {
		goto L
	}
	aH = Fn4493(m)
	a = m.M
	k = 0
	goto f
J:
	D = j<<2 + -4
	goto K
L:
	if E == 0 {
		goto M
	}
	base.MemoryFill(m, n, int32(0), E)
M:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = n + 8
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	k = n
	goto f
y:
	f = Fn5197(m, aP, 36)
	a = m.M
	if f == 0 {
		G = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 27
	*(*int32)(unsafe.Add(a, uint32(f+32))) = aO
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aN
	*(*int32)(unsafe.Add(a, uint32(f+24))) = aM
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aL
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(f+4))) = F
	G = f
	goto k
v:
	if Z == 0 {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, a0, 16786869)
		a = m.M
		o = aZ
		goto b
	}
	if l2 == 0 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, a2, 16786791)
		a = m.M
		o = a1
		goto b
	}
	b = Fn5197(m, aW, 36)
	a = m.M
	if b == 0 {
		o = 0
		goto b
	}
	ab = 24
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aU
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = aT
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aS
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+4))) = Y
	o = b
	goto b
u:
	if ad == 0 {
		ba = 0
		bb = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bb, 16889591)
		a = m.M
		p = ba
		goto a
	}
	if l2 == 0 {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bd, 16889553)
		a = m.M
		p = bc
		goto a
	}
	c = Fn5197(m, a7, 36)
	a = m.M
	if c == 0 {
		p = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	*(*int32)(unsafe.Add(a, uint32(c+32))) = a6
	*(*int32)(unsafe.Add(a, uint32(c+28))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+24))) = a4
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ac
	p = c
	goto a
t:
	af = 20
	bf = *(*int32)(unsafe.Add(a, uint32(l1+af)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if H != 0 {
		goto N
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bl, 16927810)
	a = m.M
	v = bk
i:
	w = v
	goto e
N:
	if l2 == 0 {
		bm = 0
		bn = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bn, 16927774)
		a = m.M
		v = bm
		goto i
	}
	g = Fn5197(m, bj, 36)
	a = m.M
	if g == 0 {
		v = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	*(*int32)(unsafe.Add(a, uint32(g+32))) = bi
	*(*int32)(unsafe.Add(a, uint32(g+28))) = bh
	*(*int32)(unsafe.Add(a, uint32(g+24))) = bg
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bf
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(g+4))) = H
	v = g
	goto i
}
func Fn190(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, f, k, O, P, bk, Q, R, S, T, bl, d, U, bm, V int32
	var c, bn, bo, bp, r, bq, br, bs, bt, W, bu, bv, bw, s, bx, X int32
	var by, Y, Z, bz, aa, ab, bA, bB, bC, t, bD, ac, bE, ad, e, ae int32
	var bF, bG, bH, u, bI, af, bJ, ag, ah, l, bK, bL, ai, aj, bM, ak int32
	var bN, v, al, am, an, ao, bO, ap, bP, aq, bQ, ar, as, bR, at, bS int32
	var bT, bU, w, bV, bW, bX, bY, au, bZ, b0, b1, x, b2, av, b3, aw int32
	var ax, b4, ay, b5, b6, b7, y, b8, az, b9, aA, aB, g, aC, aD, ca int32
	var n, cb, cc, aE, z, cd, aF, ce, cf, h, aG, A, B, aH, cg, o int32
	var ch, ci, cj, aI, aJ, ck, aK, cl, aL, cm, aM, aN, cn, aO, co, cp int32
	var cq, C, cr, cs, ct, cu, aP, cv, cw, cx, D, cy, aQ, cz, aR, aS int32
	var aT, cA, cB, cC, E, cD, aU, cE, aV, aW, cF, aX, aY, cG, cH, cI int32
	var F, cJ, cK, cL, cM, aZ, a0, cN, cO, cP, G, cQ, a1, cR, a2, a3 int32
	var a4, cS, cT, cU, H, cV, a5, cW, a6, a7, i, a8, a9, cX, p, cY int32
	var cZ, ba, I, c0, bb, c1, c2, j, bc, J, K, bd, c3, q, c4, c5 int32
	var c6, be, bf, c7, bg, c8, bh, c9, bi, b, bj, da int32
	_, _, _, _, _ = bO, cd, ck, c0, c7
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto o
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = 0
	U = l0 + 60
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if bm != 0 {
		b = d
		goto a
	}
	V = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != bn {
		r = c
		goto p
	}
	bo = Fn64(m, l0)
	a = m.M
	if bo < 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bp
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+r<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs != 716 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
i:
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if bt == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	b = d
a:
	bj = l0 + 88
	da = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = da + -1
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bl, 16891482)
	a = m.M
	goto h
o:
	k = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(f+788)))
	P = 8192
	if uint32(O+P) < uint32(k) {
		T = 0
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if bk != 0 {
		R = 1
		S = O
		goto t
	}
	Fn4007(m, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f+788)))
	R = base.B2i32(uint32(k) <= uint32(Q+P))
	S = Q
t:
	T = R & base.B2i32(uint32(S+-16384) <= uint32(k))
s:
	m.G0 = k
	if T == 0 {
		goto h
	}
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != bu {
		s = W
		goto u
	}
	bv = Fn64(m, l0)
	a = m.M
	if bv < 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = bw
u:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(bx+s<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	if by != 665 {
		Y = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	Y = X
w:
	Z = Y
x:
	if Z == 0 {
		goto c
	}
	bz = Fn185(m, l0)
	a = m.M
	if bz == 0 {
		goto c
	}
	aa = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if ab != bA {
		t = ab
		goto y
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bC
y:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(bD+t<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bE != aa {
		ad = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ad = ac
A:
	e = ad
B:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae != bF {
		u = ae
		goto C
	}
	bG = Fn64(m, l0)
	a = m.M
	if bG < 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bH
C:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = *(*int32)(unsafe.Add(a, uint32(bI+u<<2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bJ != 11 {
		ag = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	ag = af
E:
	ah = ag
F:
	if ah == 0 {
		goto c
	}
	l = 0
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	bL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ai = 16
	aj = *(*int32)(unsafe.Add(a, uint32(e+ai)))
	bM = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bN = m.G0
	v = bN - ai
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	al = -5
	if aj == al {
		goto G
	}
	am = aj + 1
H:
	an = -5
	if ak == an {
		goto I
	}
	ao = ak + 1
J:
	bO = Fn89(m, l0, bK, bL, am, bM, ao, 16939618, l)
	a = m.M
	m.G0 = v + 16
	ap = 0
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(bP+88)))
	if aq == ap {
		ar = ap
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ar = bQ
K:
	if ar == 0 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = l
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	as = l0 + 60
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	if bR != 0 {
		b = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if at != bS {
		w = at
		goto L
	}
	bT = Fn64(m, l0)
	a = m.M
	if bT < 0 {
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bU
L:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+w<<2)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX != 716 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
j:
	bY = *(*int32)(unsafe.Add(a, uint32(as)))
	if bY == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Z = 0
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ah = 0
	goto F
G:
	am = al
	goto H
I:
	ao = an
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
N:
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != bZ {
		x = au
		goto O
	}
	b0 = Fn64(m, l0)
	a = m.M
	if b0 < 0 {
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = b1
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(b2+x<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b3 != 665 {
		aw = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aw = av
Q:
	ax = aw
R:
	if ax == 0 {
		goto d
	}
	b4 = Fn185(m, l0)
	a = m.M
	if b4 == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ay != b5 {
		y = ay
		goto S
	}
	b6 = Fn64(m, l0)
	a = m.M
	if b6 < 0 {
		goto T
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = b7
S:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = *(*int32)(unsafe.Add(a, uint32(b8+y<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if b9 != 4 {
		aA = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	aA = az
U:
	aB = aA
V:
	if aB == 0 {
		goto d
	}
	g = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = 17030867
	ca = m.G0
	n = ca - 16
	m.G0 = n
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb == g {
		goto W
	}
	cc = Fn4469(m)
	a = m.M
	if cc != 0 {
		goto k
	}
W:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aE != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	z = 0
	cd = Fn89(m, l0, aC, z, z, z, -1, aD, g)
	a = m.M
k:
	m.G0 = n + 16
	aK = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(cl+88)))
	if aL == aK {
		aM = aK
		goto Y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = cm
Y:
	if aM == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	aN = l0 + 60
	cn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cn != 0 {
		b = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	co = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aO != co {
		C = aO
		goto Z
	}
	cp = Fn64(m, l0)
	a = m.M
	if cp < 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = cq
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+C<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct != 716 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
l:
	cu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cu != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aP != cv {
		D = aP
		goto ab
	}
	cw = Fn64(m, l0)
	a = m.M
	if cw < 0 {
		goto ac
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = cx
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy+D<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cz != 665 {
		aR = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aR = aQ
ad:
	aS = aR
ae:
	if aS == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aT != cA {
		E = aT
		goto af
	}
	cB = Fn64(m, l0)
	a = m.M
	if cB < 0 {
		goto ag
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = cC
af:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(cD+E<<2)))
	cE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cE != 7 {
		aV = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	aV = aU
ah:
	aW = aV
ai:
	if aW == 0 {
		goto b
	}
	cF = Fn186(m, l0)
	a = m.M
	if cF == 0 {
		goto b
	}
	aX = 12
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cG = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	if aY != cG {
		F = aY
		goto aj
	}
	cH = Fn64(m, l0)
	a = m.M
	if cH < 0 {
		goto ak
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = cI
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+F<<2)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL != aX {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
m:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cM != 0 {
		goto b
	}
	aZ = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	cN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a0 != cN {
		G = a0
		goto al
	}
	cO = Fn64(m, l0)
	a = m.M
	if cO < 0 {
		goto am
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = cP
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ+G<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cR != aZ {
		a2 = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	a2 = a1
an:
	a3 = a2
ao:
	if a3 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a4 != cS {
		H = a4
		goto ap
	}
	cT = Fn64(m, l0)
	a = m.M
	if cT < 0 {
		goto aq
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = cU
ap:
	cV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cV+H<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cW != 4 {
		a6 = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	a6 = a5
ar:
	a7 = a6
as:
	if a7 == 0 {
		goto b
	}
	i = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	a9 = 17030867
	cX = m.G0
	p = cX - 16
	m.G0 = p
	cY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cY == i {
		goto at
	}
	cZ = Fn4469(m)
	a = m.M
	if cZ != 0 {
		goto n
	}
at:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	I = 0
	c0 = Fn89(m, l0, a8, I, I, I, -1, a9, i)
	a = m.M
n:
	m.G0 = p + 16
	bg = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*int32)(unsafe.Add(a, uint32(c8+88)))
	if bh == bg {
		bi = bg
		goto av
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = c9
av:
	if bi == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = 0
	goto V
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if aF != 0 {
		h = aF
		goto aw
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+(aE+-1)<<2)))
	h = cf
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aG != -1 {
		goto ax
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != aH {
		goto ay
	}
	o = 0
e:
	ch = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	ci = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cj = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aI = ch + 1
	if aI != 0 {
		goto az
	}
	aJ = -1
aA:
	ck = Fn89(m, l0, aC, ci, o, cj, aJ, aD, g)
	a = m.M
	goto k
ax:
	o = aG + 1
	goto e
ay:
	if aH == 0 {
		o = B - 0
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A+2708)))
	o = B - cg
	goto e
az:
	aJ = aI
	goto aA
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = 0
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aW = 0
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a3 = 0
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a7 = 0
	goto as
au:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if bb != 0 {
		j = bb
		goto aB
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+(ba+-1)<<2)))
	j = c2
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if bc != -1 {
		goto aC
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != bd {
		goto aD
	}
	q = 0
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	c5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c6 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	be = c4 + 1
	if be != 0 {
		goto aE
	}
	bf = -1
aF:
	c7 = Fn89(m, l0, a8, c5, q, c6, bf, a9, i)
	a = m.M
	goto n
aC:
	q = bc + 1
	goto f
aD:
	if bd == 0 {
		q = K - 0
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(J+2708)))
	q = K - c3
	goto f
aE:
	bf = be
	goto aF
}
func Fn232(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, c, u, v, f, k, w, x, am, y, z, A, B, an, ao, C int32
	var ap, D, E, aq, ar, as, F, at, au, G, g, av, H, aw, ax, I int32
	var l, J, ay, h, az, aA, K, aB, aC, L, aD, aE, N, aF, O, aG int32
	var P, aH, aI, aJ, n, aK, Q, aL, R, S, o, T, p, aM, q, U int32
	var r, V, W, i, X, aN, Y, aO, aP, aQ, aR, aS, b, Z, j, aT int32
	var aa, aU, ab, aV, ac, aW, ad, aX, aY, ae, aZ, af, s, t, a0, e int32
	var ag, a1, ah, a2, ai, a3, aj, a4, a5, ak, a6, a7, d int32
	al = m.G0
	c = al - 16
	m.G0 = c
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto k
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao == 0 {
		goto l
	}
	C = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + -1
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, an, 16891482)
	a = m.M
	goto d
k:
	k = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(f+788)))
	x = 8192
	if uint32(w+x) < uint32(k) {
		B = 0
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if am != 0 {
		z = 1
		A = w
		goto n
	}
	Fn4007(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f+788)))
	z = base.B2i32(uint32(k) <= uint32(y+x))
	A = y
n:
	B = z & base.B2i32(uint32(A+-16384) <= uint32(k))
m:
	m.G0 = k
	if B == 0 {
		goto d
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	if E != aq {
		F = E
		goto o
	}
	ar = Fn64(m, l0)
	a = m.M
	if ar < 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = as
o:
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+F<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if G == 0 {
		goto e
	}
	g = G
q:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av != 1122 {
		goto r
	}
	H = 8
	aw = *(*int32)(unsafe.Add(a, uint32(g+H)))
	*(*int32)(unsafe.Add(a, uint32(l0+H))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c+D))) = ax
	l = 1
f:
	if l == 0 {
		goto s
	}
	J = l0 + 88
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + -1
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = a7
	goto a
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != az {
		goto g
	}
	aA = Fn64(m, l0)
	a = m.M
	if -1 < aA {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + -1
	d = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = -1
	goto f
e:
	l = 0
	goto f
r:
	I = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if I != 0 {
		g = I
		goto q
	}
	goto e
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		L = l0 + 88
		aD = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(L))) = aD + -1
		d = 0
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aE+h<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(N+16)))
	O = 12
	aG = *(*int32)(unsafe.Add(a, uint32(N+O)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P != aH {
		n = P
		goto u
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aJ
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aK+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aL != 721 {
		R = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	R = Q
w:
	S = R
x:
	if S == 0 {
		goto h
	}
	o = Fn232(m, l0)
	a = m.M
	if o == 0 {
		goto h
	}
	T = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < T {
		i = T
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aM + -4
	U = p
y:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(V+-4) < 3 {
		goto z
	}
	if V != 0 {
		i = r
		goto i
	}
z:
	W = U + -1
	if 0 < W {
		q = q + -4
		U = W
		goto y
	}
	i = r
i:
	if i != 0 {
		goto A
	}
	X = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aN + -1
	d = 0
	goto a
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn5197(m, a0, 16)
	a = m.M
	if e != 0 {
		goto B
	}
C:
	ak = l0 + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6 + -1
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY == 0 {
		goto D
	}
	ae = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + -1
	d = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	S = 0
	goto x
A:
	Y = 20
	aO = *(*int32)(unsafe.Add(a, uint32(i+Y)))
	aP = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	if o != 0 {
		goto E
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aS, 16850416)
	a = m.M
	j = aR
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		t = j
		goto b
	}
F:
	aa = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if ab == aa {
		ac = aa
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aV
G:
	if ac != 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aW
	goto b
E:
	b = Fn5197(m, aQ, 36)
	a = m.M
	if b == 0 {
		j = 0
		goto j
	}
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aO
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aG
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	*(*int32)(unsafe.Add(a, uint32(b+Z))) = 2
	j = b
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + -1
	d = 0
	goto a
D:
	af = Fn260(m, l0)
	a = m.M
	if af != 0 {
		s = af
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	s = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = s
	goto b
B:
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(e+ag))) = t
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ah = a1 + h<<2
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 28
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+ai)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a3
	*(*int32)(unsafe.Add(a, uint32(e))) = 1122
	aj = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(a5+ai))) = e
	goto C
}
func Fn236(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, b, w, x, f, l, y, z, ao, A, B, C, D, ap, aq, E int32
	var ar, F, G, as, at, au, H, av, aw, I, g, ax, J, ay, az, K int32
	var o, L, aA, h, aB, aC, N, aD, aE, O, aF, aG, P, aH, Q, aI int32
	var R, aJ, aK, aL, p, aM, S, aN, T, U, q, V, r, aO, s, W int32
	var t, X, Y, i, Z, aP, aa, ab, aQ, aR, aS, aT, aU, c, n, aV int32
	var j, aW, aX, aY, aZ, k, a0, ac, a1, ad, a2, ae, a3, af, a4, a5 int32
	var ag, a6, ah, u, v, a7, e, ai, a8, aj, a9, ak, ba, al, bb, bc int32
	var am, bd, be, d int32
	an = m.G0
	b = an - 16
	m.G0 = b
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aq == 0 {
		goto m
	}
	E = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + -1
	d = 0
a:
	m.G0 = b + 16
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ap, 16891482)
	a = m.M
	goto d
l:
	l = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(f+788)))
	z = 8192
	if uint32(y+z) < uint32(l) {
		D = 0
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if ao != 0 {
		B = 1
		C = y
		goto o
	}
	Fn4007(m, f)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f+788)))
	B = base.B2i32(uint32(l) <= uint32(A+z))
	C = A
o:
	D = B & base.B2i32(uint32(C+-16384) <= uint32(l))
n:
	m.G0 = l
	if D == 0 {
		goto d
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	F = 12
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	if G != as {
		H = G
		goto p
	}
	at = Fn64(m, l0)
	a = m.M
	if at < 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = au
p:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+H<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if I == 0 {
		goto e
	}
	g = I
r:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if ax != 1143 {
		goto s
	}
	J = 8
	ay = *(*int32)(unsafe.Add(a, uint32(g+J)))
	*(*int32)(unsafe.Add(a, uint32(l0+J))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(b+F))) = az
	o = 1
f:
	if o == 0 {
		goto t
	}
	L = l0 + 88
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + -1
u:
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = be
	goto a
t:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != aB {
		goto g
	}
	aC = Fn64(m, l0)
	a = m.M
	if -1 < aC {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = l0 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aD + -1
	d = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = -1
	goto f
e:
	o = 0
	goto f
s:
	K = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if K != 0 {
		g = K
		goto r
	}
	goto e
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		O = l0 + 88
		aF = *(*int32)(unsafe.Add(a, uint32(O)))
		*(*int32)(unsafe.Add(a, uint32(O))) = aF + -1
		d = 0
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aG+h<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(P+16)))
	Q = 12
	aI = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if R != aJ {
		p = R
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
	S = *(*int32)(unsafe.Add(a, uint32(aM+p<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if aN != 598 {
		T = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	T = S
x:
	U = T
y:
	if U == 0 {
		goto h
	}
	q = Fn237(m, l0)
	a = m.M
	if q == 0 {
		goto h
	}
	V = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+-1 < V {
		i = V
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + aO + -4
	W = r
z:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(X+-4) < 3 {
		goto A
	}
	if X != 0 {
		i = t
		goto i
	}
A:
	Y = W + -1
	if 0 < Y {
		s = s + -4
		W = Y
		goto z
	}
	i = t
i:
	if i != 0 {
		goto B
	}
	Z = l0 + 88
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + -1
	d = 0
	goto a
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn5197(m, a7, 16)
	a = m.M
	if e != 0 {
		goto C
	}
D:
	am = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bd + -1
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 == 0 {
		goto E
	}
	ag = l0 + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + -1
	d = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	U = 0
	goto y
B:
	aa = 5
	ab = 20
	aQ = *(*int32)(unsafe.Add(a, uint32(i+ab)))
	aR = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	if q != 0 {
		goto F
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aU, 16793272)
	a = m.M
	n = aT
j:
	aV = m.G0
	j = aV - 16
	m.G0 = j
	if n != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
k:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if k == 0 {
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 == 0 {
		v = k
		goto b
	}
H:
	ac = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if ad == ac {
		ae = ac
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = a2
I:
	if ae != 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = a3
	goto b
F:
	c = Fn5197(m, aS, 36)
	a = m.M
	if c == 0 {
		n = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 13
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aR
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aQ
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aH
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aI
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	n = c
	goto j
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if aa <= aW {
		k = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 16893187
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aa
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	aZ = Fn88(m, l0, aY, aX, 16842889, j)
	a = m.M
	k = aZ
	goto k
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	af = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + -1
	d = 0
	goto a
E:
	ah = Fn237(m, l0)
	a = m.M
	if ah != 0 {
		u = ah
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	u = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = u
	goto b
C:
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(e+ai))) = v
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	aj = a8 + h<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 28
	ba = *(*int32)(unsafe.Add(a, uint32(a9+ak)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ba
	*(*int32)(unsafe.Add(a, uint32(e))) = 1143
	al = 8
	bb = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	*(*int32)(unsafe.Add(a, uint32(e+al))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(bc+ak))) = e
	goto D
}
func Fn269(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, c, u, v, f, k, w, x, am, y, z, A, B, an, ao, C int32
	var ap, D, E, aq, ar, as, F, at, au, G, g, av, H, aw, ax, I int32
	var l, J, ay, h, az, aA, K, aB, aC, L, aD, aE, N, O, aF, P int32
	var aG, Q, aH, aI, aJ, n, aK, R, aL, S, T, o, U, p, aM, q int32
	var V, r, W, X, i, Y, aN, Z, aO, aP, aQ, aR, aS, b, j, aT int32
	var aa, aU, ab, aV, ac, aW, ad, aX, aY, ae, aZ, af, s, t, a0, e int32
	var ag, a1, ah, a2, ai, a3, aj, a4, a5, ak, a6, a7, d int32
	al = m.G0
	c = al - 16
	m.G0 = c
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto k
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao == 0 {
		goto l
	}
	C = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + -1
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, an, 16891482)
	a = m.M
	goto d
k:
	k = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(f+788)))
	x = 8192
	if uint32(w+x) < uint32(k) {
		B = 0
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if am != 0 {
		z = 1
		A = w
		goto n
	}
	Fn4007(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f+788)))
	z = base.B2i32(uint32(k) <= uint32(y+x))
	A = y
n:
	B = z & base.B2i32(uint32(A+-16384) <= uint32(k))
m:
	m.G0 = k
	if B == 0 {
		goto d
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	if E != aq {
		F = E
		goto o
	}
	ar = Fn64(m, l0)
	a = m.M
	if ar < 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = as
o:
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+F<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if G == 0 {
		goto e
	}
	g = G
q:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av != 1113 {
		goto r
	}
	H = 8
	aw = *(*int32)(unsafe.Add(a, uint32(g+H)))
	*(*int32)(unsafe.Add(a, uint32(l0+H))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c+D))) = ax
	l = 1
f:
	if l == 0 {
		goto s
	}
	J = l0 + 88
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + -1
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = a7
	goto a
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != az {
		goto g
	}
	aA = Fn64(m, l0)
	a = m.M
	if -1 < aA {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + -1
	d = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = -1
	goto f
e:
	l = 0
	goto f
r:
	I = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if I != 0 {
		g = I
		goto q
	}
	goto e
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		L = l0 + 88
		aD = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(L))) = aD + -1
		d = 0
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aE+h<<2)))
	O = 16
	aF = *(*int32)(unsafe.Add(a, uint32(N+O)))
	P = 12
	aG = *(*int32)(unsafe.Add(a, uint32(N+P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	if Q != aH {
		n = Q
		goto u
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aJ
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aK+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if aL != O {
		S = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	S = R
w:
	T = S
x:
	if T == 0 {
		goto h
	}
	o = Fn210(m, l0)
	a = m.M
	if o == 0 {
		goto h
	}
	U = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < U {
		i = U
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aM + -4
	V = p
y:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(W+-4) < 3 {
		goto z
	}
	if W != 0 {
		i = r
		goto i
	}
z:
	X = V + -1
	if 0 < X {
		q = q + -4
		V = X
		goto y
	}
	i = r
i:
	if i != 0 {
		goto A
	}
	Y = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + -1
	d = 0
	goto a
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn5197(m, a0, 16)
	a = m.M
	if e != 0 {
		goto B
	}
C:
	ak = l0 + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6 + -1
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY == 0 {
		goto D
	}
	ae = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + -1
	d = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = 0
	goto x
A:
	Z = 20
	aO = *(*int32)(unsafe.Add(a, uint32(i+Z)))
	aP = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	if o != 0 {
		goto E
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aS, 16927810)
	a = m.M
	j = aR
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		t = j
		goto b
	}
F:
	aa = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if ab == aa {
		ac = aa
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aV
G:
	if ac != 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aW
	goto b
E:
	b = Fn5197(m, aQ, 36)
	a = m.M
	if b == 0 {
		j = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aO
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aG
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
	j = b
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + -1
	d = 0
	goto a
D:
	af = Fn165(m, l0)
	a = m.M
	if af != 0 {
		s = af
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	s = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = s
	goto b
B:
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(e+ag))) = t
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ah = a1 + h<<2
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 28
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+ai)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a3
	*(*int32)(unsafe.Add(a, uint32(e))) = 1113
	aj = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(a5+ai))) = e
	goto C
}
func Fn309(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, d, x, y, aD, z, A, B, C, aE, aF, D, e, f int32
	var E, aG, i, aH, aI, F, aJ, aK, j, G, H, aL, I, aM, J, aN int32
	var K, aO, aP, L, aQ, aR, aS, k, aT, N, aU, O, P, Q, aV, aW int32
	var aX, l, aY, R, aZ, S, g, a0, T, a1, a2, U, V, n, a3, o int32
	var W, a4, X, a5, Y, a6, Z, a7, a8, aa, a9, ba, bb, p, bc, ab int32
	var bd, ac, ad, ae, be, bf, bg, q, bh, af, bi, ag, h, bj, ah, bk int32
	var bl, ai, aj, r, bm, s, ak, bn, al, bo, am, bp, an, bq, br, ao int32
	var bs, bt, bu, t, bv, ap, bw, aq, b, bx, ar, by, bz, as, at, bA int32
	var au, bB, u, av, aw, ax, ay, bC, az, bD, aA, bE, aB, aC, bF int32
	_, _, _, _ = aL, a4, bn, bC
	v = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	if w == 4000 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		goto a
	}
	D = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	f = Fn165(m, l0)
	a = m.M
	if f == 0 {
		goto g
	}
	E = 0
	aG = Fn68(m, E, 5, l0, 11)
	a = m.M
	if aG == E {
		goto g
	}
	i = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = *(*int32)(unsafe.Add(a, uint32(f+20)))
	F = *(*int32)(unsafe.Add(a, uint32(f+32)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aK = m.G0
	j = aK - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	G = -5
	if F+-1 == G {
		goto i
	}
	H = F + i
j:
	aL = Fn89(m, l0, aH, aI, H, aJ, 0, 16780321, i)
	a = m.M
	m.G0 = j + 16
	I = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if J == I {
		K = I
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aN
k:
	if K == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	aC = l0 + 88
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bF + -1
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aE, 16891482)
	a = m.M
	goto f
h:
	d = m.G0
	x = *(*int32)(unsafe.Add(a, uint32(c+788)))
	y = 8192
	if uint32(x+y) < uint32(d) {
		C = 0
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aD != 0 {
		A = 1
		B = x
		goto m
	}
	Fn4007(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c+788)))
	A = base.B2i32(uint32(d) <= uint32(z+y))
	B = z
m:
	C = A & base.B2i32(uint32(B+-16384) <= uint32(d))
l:
	m.G0 = d
	if C == 0 {
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto a
	}
	aP = Fn165(m, l0)
	a = m.M
	if aP == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != aQ {
		k = L
		goto n
	}
	aR = Fn64(m, l0)
	a = m.M
	if aR < 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = aS
n:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aT+k<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if aU != 11 {
		O = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	O = N
p:
	P = O
q:
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != aV {
		l = Q
		goto r
	}
	aW = Fn64(m, l0)
	a = m.M
	if aW < 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aX
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aY+l<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aZ != 16 {
		S = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	S = R
t:
	g = S
u:
	if g == 0 {
		goto b
	}
	a0 = Fn210(m, l0)
	a = m.M
	if a0 == 0 {
		goto b
	}
	T = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	U = 16
	V = *(*int32)(unsafe.Add(a, uint32(g+U)))
	n = -5
	a3 = m.G0
	o = a3 - U
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	if V == n {
		goto v
	}
	W = V + 1
w:
	a4 = Fn89(m, l0, a1, a2, W, n, -5, 16887562, T)
	a = m.M
	m.G0 = o + 16
	X = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if Y == X {
		Z = X
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = a6
x:
	if Z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
i:
	H = G
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		goto a
	}
	a8 = Fn165(m, l0)
	a = m.M
	if a8 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != a9 {
		p = aa
		goto y
	}
	ba = Fn64(m, l0)
	a = m.M
	if ba < 0 {
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = bb
y:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(bc+p<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bd != 11 {
		ac = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	ac = ab
A:
	ad = ac
B:
	if ad == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae != be {
		q = ae
		goto C
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto D
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = bg
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = *(*int32)(unsafe.Add(a, uint32(bh+q<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)))
	if bi != 35 {
		ag = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	ag = af
E:
	h = ag
F:
	if h == 0 {
		goto c
	}
	bj = Fn210(m, l0)
	a = m.M
	if bj == 0 {
		goto c
	}
	ah = 0
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	bl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ai = 16
	aj = *(*int32)(unsafe.Add(a, uint32(h+ai)))
	r = -5
	bm = m.G0
	s = bm - ai
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ah
	if aj == r {
		goto G
	}
	ak = aj + 1
H:
	bn = Fn89(m, l0, bk, bl, ak, r, -5, 16887616, ah)
	a = m.M
	m.G0 = s + 16
	al = 0
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if am == al {
		an = al
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = bp
I:
	if an == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto u
v:
	W = n
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq != 0 {
		goto a
	}
	br = Fn165(m, l0)
	a = m.M
	if br == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != bs {
		t = ao
		goto J
	}
	bt = Fn64(m, l0)
	a = m.M
	if bt < 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bu
J:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bv+t<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bw != 11 {
		aq = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	aq = ap
L:
	b = aq
M:
	if b == 0 {
		goto d
	}
	bx = Fn66(m, 1, 23, l0)
	a = m.M
	if bx == 0 {
		goto d
	}
	ar = 0
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	bz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = 16
	at = *(*int32)(unsafe.Add(a, uint32(b+as)))
	bA = *(*int32)(unsafe.Add(a, uint32(b+20)))
	au = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bB = m.G0
	u = bB - as
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	av = -5
	if at == av {
		goto N
	}
	aw = at + 1
O:
	ax = -5
	if au == ax {
		goto P
	}
	ay = au + 1
Q:
	bC = Fn89(m, l0, by, bz, aw, bA, ay, 17030818, ar)
	a = m.M
	m.G0 = u + 16
	az = 0
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if aA == az {
		aB = az
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bE
R:
	if aB == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = 0
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto F
G:
	ak = r
	goto H
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto M
N:
	aw = av
	goto O
P:
	ay = ax
	goto Q
}
func Fn490(m *base.Module, l0 int32) {
	a := m.M
	var D, ax, b, ay, az, E, aA, F, aB, G, aC, aD, H, aE, I, aF int32
	var J, aG, aH, K, aI, L, aJ, N, aK, aL, O, aM, P, aN, Q, R int32
	var aO, aP, S, n, T, w, U, aQ, o, x, h, aR, V, y, z, aS int32
	var p, aT, W, aU, j, X, Y, k, q, Z, aa, ab, A, ac, aV, aW int32
	var ad, ae, aX, l, aY, aZ, a0, a1, a2, e, r, af, ag, a3, a4, a5 int32
	var a6, a7, i, ah, ai, B, a8, c, s, a9, ba, bb, d, aj, ak, C int32
	var al, am, bc, bd, be, f, g, t, an, ao, u, ap, aq, v, ar, as int32
	var at, au, av, aw int32
	_ = bc
	D = 0
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if E == D {
		F = D
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aA
n:
	aB = Fn4470(m, F, ay)
	a = m.M
	if aB != 0 {
		goto e
	}
	G = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if H == G {
		I = G
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aE
o:
	aF = Fn4470(m, I, aC)
	a = m.M
	if aF != 0 {
		goto e
	}
	J = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if K == J {
		L = J
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aI
p:
	aJ = Fn4470(m, L, aG)
	a = m.M
	if aJ != 0 {
		goto e
	}
	N = 0
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if O == N {
		P = N
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aM
q:
	aN = Fn4470(m, P, aK)
	a = m.M
	if aN == 0 {
		goto b
	}
e:
	Q = b + 28
	R = b + 20
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aP + 88
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	if n != 0 {
		goto r
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = T
	*(*int32)(unsafe.Add(a, uint32(R))) = T
s:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if o == x {
		e = x
		goto a
	}
	if h == 0 {
		e = x
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aR+84)))
	if V&67108864 == 0 {
		goto t
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = Fn4006(m, z, 2)
	a = m.M
	if aS == y {
		goto u
	}
	p = z + 88
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	j = Fn3310(m, 16900528)
	a = m.M
	if j == W {
		goto f
	}
	Fn4458(m, z, aU, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	k = 0
	Fn4471(m, 16900479, k)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if q == k {
		e = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		e = k
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		e = k
		goto a
	}
	Fn2323(m, q)
	a = m.M
	r = 0
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		goto v
	}
	ag = 0
	a3 = Fn2355(m, af, 19711952, l0)
	a = m.M
	if a3 != 0 {
		f = ag
		g = ag
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4452(m, a7, a4, a5, a6)
	a = m.M
b:
	m.G0 = b + 32
	return
r:
	w = *(*int32)(unsafe.Add(a, uint32(n+4)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
w:
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	aQ = Fn1181(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	goto s
a:
	r = e
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if aX&64 != 0 {
		goto x
	}
	l = o
y:
	aY = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+84)))
	if -1 < aZ {
		goto d
	}
	if -1 < V {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if a0&1073741824 == 0 {
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if a1&64 == 0 {
		goto d
	}
	a2 = Fn2866(m, l, h)
	a = m.M
	r = a2
	goto g
u:
	ab = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ab < 1 {
		e = y
		goto a
	}
	A = h + 16
	ac = ab
z:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	aW = Fn4470(m, o, aV)
	a = m.M
	if aW != 0 {
		goto A
	}
	ad = ac + -1
	if ad == 0 {
		e = y
		goto a
	}
	A = A + 4
	ac = ad
	goto z
A:
	r = 1
	goto g
d:
	e = base.B2i32(l == h)
	goto a
x:
	l = ae
	goto y
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto h
	}
	Fn2323(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto i
	}
	Fn2323(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto j
	}
	Fn2323(m, v)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto k
	}
	Fn2323(m, g)
	a = m.M
k:
	if f == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
	goto b
v:
	i = Fn2333(m, af)
	a = m.M
	if i == 0 {
		ah = 0
		f = ah
		g = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19619644
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ai = 17017952
	B = 0
	a8 = m.G0
	c = a8 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	s = Fn5126(m, ai, B)
	a = m.M
	if s < B {
		d = B
		goto l
	}
	if s != 0 {
		goto B
	}
	d = 19619644
l:
	m.G0 = c + 16
	if d == 0 {
		f = 0
		g = i
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
C:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
D:
	C = Fn2800(m, i, d)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto m
	}
	Fn2323(m, d)
	a = m.M
m:
	if C != 0 {
		goto E
	}
	f = 0
	g = i
	goto c
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	if s == 1 {
		ba = Fn5127(m, c+8, c+4)
		a = m.M
		d = ba
		goto l
	}
	bb = Fn5128(m, c+8, c+4, 0, s)
	a = m.M
	d = bb
	goto l
E:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, be, bd, C)
	a = m.M
	f = C
	g = i
	goto c
}
func Fn506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, c, r, s, t, ad, u, ae, g, v, w, j, x, y, af, z int32
	var ag, A, B, ah, ai, C, aj, k, f, D, ak, n, E, F, al, am int32
	var an, ao, G, ap, aq, ar, h, H, I, i, as, J, at, K, au, L int32
	var av, aw, ax, ay, az, aA, N, O, aB, l, d, P, aC, aD, Q, R int32
	var S, T, o, U, aE, V, W, X, aF, e, p, q, Y, Z, aa, ab int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, b int32
	_, _, _, _ = ar, az, aJ, aN
	ac = m.G0
	c = ac - 48
	m.G0 = c
	if l0 == 0 {
		goto l
	}
	if l1 != 0 {
		goto m
	}
l:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if t == r {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ad != 0 {
		b = r
		goto a
	}
n:
	u = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	g = Fn3310(m, 16896653)
	a = m.M
	if g == u {
		goto c
	}
	Fn4458(m, s, ae, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	b = u
a:
	m.G0 = c + 48
	return b
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if x == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y != 0 {
		af = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		b = af
		goto a
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(j+52)))
	if z == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if ag == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if B == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if ah == 0 {
		goto i
	}
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = m.G0
	k = aj - 16
	m.G0 = k
	f = Fn509(m, l1)
	a = m.M
	if f != 0 {
		goto p
	}
	i = -1
d:
	m.G0 = k + 16
	if i == -1 {
		goto q
	}
	as = Fn508(m, l0, i)
	a = m.M
	b = as
	goto a
h:
	aA = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if -1 < aA {
		goto r
	}
	if l0 != 19638356 {
		goto s
	}
	N = 19638356
	O = 0
	aB = m.G0
	l = aB - 16
	m.G0 = l
	d = Fn2864(m, 19600108, O)
	a = m.M
	if d == O {
		goto e
	}
	P = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if aD&P != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	Q = Fn2798(m, 1, l)
	a = m.M
	if Q != 0 {
		o = Q
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	W = 0
u:
	m.G0 = l + 16
	b = W
	goto a
i:
	aw = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	az = Fn4454(m, ay, 17023924, c+32)
	a = m.M
	b = ax
	goto a
q:
	J = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if K == J {
		L = J
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = au
v:
	if L != 0 {
		b = ai
		goto a
	}
	av = Fn508(m, l0, -1)
	a = m.M
	b = av
	goto a
p:
	D = Fn1792(m, f)
	a = m.M
	if D != -1 {
		h = D
		goto j
	}
	ak = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if E == ak {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if F == 0 {
		goto b
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = Fn4470(m, F, am)
	a = m.M
	if an == al {
		goto b
	}
	Fn4460(m, n)
	a = m.M
	if C != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ao&3 == 2 {
		goto x
	}
	G = 2147483647
y:
	h = G
j:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		i = h
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		i = h
		goto d
	}
	Fn2323(m, f)
	a = m.M
	i = h
	goto d
b:
	h = -1
	goto j
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	ar = Fn4459(m, n, C, 16846570, k)
	a = m.M
	goto b
x:
	G = -2147483648
	goto y
r:
	aK = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = Fn4454(m, aM, 16903177, c)
	a = m.M
	b = aL
	goto a
s:
	X = 0
	aF = Fn2340(m, l0, 19699592, c+44)
	a = m.M
	if aF < X {
		b = X
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e == 0 {
		goto k
	}
	if e == 19619644 {
		goto k
	}
	p = Fn903(m, e, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	Fn2323(m, q)
	a = m.M
	b = p
	goto a
f:
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = U + 1
z:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+12))) = o
	*(*int32)(unsafe.Add(a, uint32(d+8))) = N
	aE = Fn892(m, N)
	a = m.M
	if aE != 0 {
		goto A
	}
	V = 0
B:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = V
	W = d
	goto u
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < T {
		o = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + 1
	o = l1
	goto f
A:
	V = 461
	goto B
k:
	if e == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = Fn4454(m, aI, 16903214, c+16)
	a = m.M
	b = aH
	goto a
}
func Fn674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, o, I, J, p, c, K, L, g, h, N, q, r, s, t int32
	var u, v, O, w, f, i, j, k, x, y, z, d, P, Q, l, R int32
	var A, S, B, C, T, U, V, D, E, n, F, W, G, b int32
	_, _ = J, Q
	H = m.G0
	e = H - 16
	m.G0 = e
	o = -1
	if o < l1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn4454(m, I, 16914442, e)
	a = m.M
	b = o
a:
	m.G0 = e + 16
	return b
e:
	p = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == l1 {
		b = p
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if !(K < 1) {
		L = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, L, 16923658)
		a = m.M
		b = -1
		goto a
	}
	if l1 != 0 {
		goto f
	}
	g = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 16
	u = s + t
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = u
	*(*int32)(unsafe.Add(a, uint32(l0+t))) = u
	v = 8
	O = *(*int32)(unsafe.Add(a, uint32(s+v)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = O
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0+v))) = w
	b = w
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = l1 + f
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(k) < uint32(i-j) {
		goto g
	}
	if uint32(l1) < uint32(int32(uint32(k)>>1)) {
		d = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	b = x
	goto a
b:
	if uint32(d) < 2147483631 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = Fn1228(m, P)
	a = m.M
	b = -1
	goto a
g:
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(k), float64(1.125)), base.F64_convert_i32_u(l1)) != 0 {
		d = l1
		goto b
	}
	y = 3
	if uint32(l1) < 9 {
		goto i
	}
	z = 6
j:
	d = int32(uint32(l1)>>(uint(y)%32)) + l1 + z
	goto b
i:
	z = y
	goto j
h:
	if f == j {
		goto k
	}
	if l1 < c {
		goto l
	}
	l = c
m:
	if l == 0 {
		goto n
	}
	base.MemoryCopy(m, j, f, l)
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = R
k:
	A = l0 + 28
	S = Fn816(m, A, d)
	a = m.M
	if -1 < S {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f == B {
		goto c
	}
	if c <= l1 {
		goto c
	}
	C = c - l1
	if C == 0 {
		goto c
	}
	base.MemoryCopy(m, B+l1, i, C)
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(T+U))) = uint8(V)
	b = -1
	goto a
l:
	l = l1
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	E = 16
	n = D + E
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+E))) = n
	F = 8
	W = *(*int32)(unsafe.Add(a, uint32(D+F)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = W
	*(*int32)(unsafe.Add(a, uint32(l0+F))) = l1
	if d == l1 {
		b = p
		goto a
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(n+l1))) = uint8(G)
	b = G
	goto a
}
func Fn742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, V, e, W, p, c, l, X, s, t, u, y, z, A, B, C int32
	var v, g, Y, Z, d, q, aa, ab, ac, ad, h, D, ae, E, F, G int32
	var i, H, I, J, w, K, af, L, ag, ah, f, r, ai, aj, ak, al int32
	var j, N, am, O, P, Q, k, R, S, T, x, U, an, b, ao int32
	var o int64
	n = 0
	V = m.G0
	e = V - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	W = Fn524(m, l1, e, n)
	a = m.M
	if W != 0 {
		b = n
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c < l {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 0
	if l == s {
		v = s
		goto f
	}
	t = p
	u = X
	y = l
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if z != A {
		goto h
	}
	B = 1
	C = y + -1
	if C != 0 {
		t = t + B
		u = u + B
		y = C
		goto g
	}
	v = s
f:
	if v != 0 {
		goto e
	}
	g = c - l
	if -1 < g {
		goto i
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Z, 16883941)
	a = m.M
	b = Y
a:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao == 0 {
		goto j
	}
	Fn519(m, e)
	a = m.M
j:
	m.G0 = e + 48
	return b
e:
	if -1 < c {
		goto k
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ah, 16883941)
	a = m.M
	b = ag
	goto a
h:
	v = z - A
	goto f
i:
	d = Fn2328(m, 19573120)
	a = m.M
	if d == 0 {
		b = n
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = q
	if -1 < g {
		goto l
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ab, 16883995)
	a = m.M
	i = aa
b:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = i
	if i != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		b = q
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		b = q
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = q
	goto a
l:
	if g == 0 {
		i = 19690960
		goto b
	}
	if !(uint32(g) < 2147483631) {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ad, 16905618)
		a = m.M
		i = ac
		goto b
	}
	h = Fn2589(m, g+17)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	D = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = D + 1
o:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(h+g+16))) = uint8(ae)
	F = h
p:
	G = F
q:
	i = G
	goto b
n:
	E = Fn4493(m)
	a = m.M
	if E != 0 {
		F = E
		goto p
	}
	G = 0
	goto q
m:
	J = 16
	w = i + J
	*(*int32)(unsafe.Add(a, uint32(d+20))) = w
	*(*int32)(unsafe.Add(a, uint32(d+J))) = w
	K = 8
	af = *(*int32)(unsafe.Add(a, uint32(i+K)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	*(*int32)(unsafe.Add(a, uint32(d+K))) = g
	if c == l {
		b = d
		goto a
	}
	L = p + l
	if L == 0 {
		b = d
		goto a
	}
	if g == 0 {
		b = d
		goto a
	}
	base.MemoryCopy(m, w, L, g)
	b = d
	goto a
k:
	f = Fn2328(m, 19573120)
	a = m.M
	if f == 0 {
		b = n
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = r
	if -1 < c {
		goto r
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aj, 16883995)
	a = m.M
	k = ai
c:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = k
	if k != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		b = r
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		b = r
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = r
	goto a
r:
	if c == 0 {
		k = 19690960
		goto c
	}
	if !(uint32(c) < 2147483631) {
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, al, 16905618)
		a = m.M
		k = ak
		goto c
	}
	j = Fn2589(m, c+17)
	a = m.M
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19575216
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = N + 1
u:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c+16))) = uint8(am)
	P = j
v:
	Q = P
w:
	k = Q
	goto c
t:
	O = Fn4493(m)
	a = m.M
	if O != 0 {
		P = O
		goto v
	}
	Q = 0
	goto w
s:
	T = 16
	x = k + T
	*(*int32)(unsafe.Add(a, uint32(f+20))) = x
	*(*int32)(unsafe.Add(a, uint32(f+T))) = x
	U = 8
	an = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = an
	*(*int32)(unsafe.Add(a, uint32(f+U))) = c
	if c == 0 {
		goto d
	}
	if p == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, x, p, c)
d:
	b = f
	goto a
}
func Fn743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, U, e, V, o, c, l, W, s, t, u, y, z, A, B, C int32
	var v, g, X, Y, d, q, Z, aa, ab, ac, h, D, ad, E, F, G int32
	var i, H, I, J, w, K, ae, af, ag, f, r, ah, ai, aj, ak, j int32
	var L, al, N, O, P, k, Q, R, S, x, T, am, b, an int32
	var p int64
	n = 0
	U = m.G0
	e = U - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = n
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	V = Fn524(m, l1, e, n)
	a = m.M
	if V != 0 {
		b = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c < l {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 0
	if l == s {
		v = s
		goto f
	}
	t = o + c - l
	u = W
	y = l
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if z != A {
		goto h
	}
	B = 1
	C = y + -1
	if C != 0 {
		t = t + B
		u = u + B
		y = C
		goto g
	}
	v = s
f:
	if v != 0 {
		goto e
	}
	g = c - l
	if -1 < g {
		goto i
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Y, 16883941)
	a = m.M
	b = X
a:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an == 0 {
		goto j
	}
	Fn519(m, e)
	a = m.M
j:
	m.G0 = e + 48
	return b
e:
	if -1 < c {
		goto k
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ag, 16883941)
	a = m.M
	b = af
	goto a
h:
	v = z - A
	goto f
i:
	d = Fn2328(m, 19573120)
	a = m.M
	if d == 0 {
		b = n
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = q
	if -1 < g {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aa, 16883995)
	a = m.M
	i = Z
b:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = i
	if i != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		b = q
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		b = q
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = q
	goto a
l:
	if g == 0 {
		i = 19690960
		goto b
	}
	if !(uint32(g) < 2147483631) {
		ab = 0
		ac = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ac, 16905618)
		a = m.M
		i = ab
		goto b
	}
	h = Fn2589(m, g+17)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	D = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = D + 1
o:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(h+g+16))) = uint8(ad)
	F = h
p:
	G = F
q:
	i = G
	goto b
n:
	E = Fn4493(m)
	a = m.M
	if E != 0 {
		F = E
		goto p
	}
	G = 0
	goto q
m:
	J = 16
	w = i + J
	*(*int32)(unsafe.Add(a, uint32(d+20))) = w
	*(*int32)(unsafe.Add(a, uint32(d+J))) = w
	K = 8
	ae = *(*int32)(unsafe.Add(a, uint32(i+K)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+K))) = g
	if o == 0 {
		b = d
		goto a
	}
	if c == l {
		b = d
		goto a
	}
	if g == 0 {
		b = d
		goto a
	}
	base.MemoryCopy(m, w, o, g)
	b = d
	goto a
k:
	f = Fn2328(m, 19573120)
	a = m.M
	if f == 0 {
		b = n
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = r
	if -1 < c {
		goto r
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ai, 16883995)
	a = m.M
	k = ah
c:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = k
	if k != 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		b = r
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		b = r
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = r
	goto a
r:
	if c == 0 {
		k = 19690960
		goto c
	}
	if !(uint32(c) < 2147483631) {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ak, 16905618)
		a = m.M
		k = aj
		goto c
	}
	j = Fn2589(m, c+17)
	a = m.M
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19575216
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = L + 1
u:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c+16))) = uint8(al)
	O = j
v:
	P = O
w:
	k = P
	goto c
t:
	N = Fn4493(m)
	a = m.M
	if N != 0 {
		O = N
		goto v
	}
	P = 0
	goto w
s:
	S = 16
	x = k + S
	*(*int32)(unsafe.Add(a, uint32(f+20))) = x
	*(*int32)(unsafe.Add(a, uint32(f+S))) = x
	T = 8
	am = *(*int32)(unsafe.Add(a, uint32(k+T)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = am
	*(*int32)(unsafe.Add(a, uint32(f+T))) = c
	if c == 0 {
		goto d
	}
	if o == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, x, o, c)
d:
	b = f
	goto a
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, aA, aB, aC, A, aD, aE, aF, B, aG, aH, aI, C, e, n, aJ int32
	var D, E, h, F, G, i, H, I, J, aK, aL, K, aM, aN, aO, L int32
	var f, o, aP, N, O, j, P, Q, k, R, S, T, aQ, aR, aS, g int32
	var U, V, W, X, aT, p, Y, Z, aU, aa, aV, q, r, s, ab, ac int32
	var ad, ae, af, t, u, ag, ah, b, c, aW, l, ai, aj, aX, ak, aY int32
	var al, v, w, x, am, an, ao, ap, aq, y, d, ar, as, at, au, av int32
	var aw, ax, ay, aZ, z int32
	_ = aW
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&8 == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&8 != 0 {
		goto n
	}
m:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A != 0 {
		goto o
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return z
n:
	if l0 != l1 {
		goto p
	}
	if uint32(l2) < 6 {
		goto q
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn3310(m, 16861263)
	a = m.M
	if g == aQ {
		goto b
	}
	Fn4458(m, aS, aR, g)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	return 0
r:
	if l2&-2 != 2 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15])))
	if aE == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(aF+84)))
	if B&268435456 != 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&16 == 0 {
		K = B
		goto t
	}
s:
	aI = 0
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	e = Fn3310(m, 16878315)
	a = m.M
	if e != 0 {
		goto u
	}
	J = -1
v:
	if J != 0 {
		z = aI
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+84)))
	K = aL
t:
	if K&16777216 != 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+87))))
	if aN&1 == 0 {
		goto c
	}
w:
	aO = 0
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	f = Fn3310(m, 16788109)
	a = m.M
	if f != 0 {
		goto x
	}
	T = -1
y:
	if T != 0 {
		z = aO
		goto a
	}
c:
	return 19620436
o:
	aD = *(*int32)(unsafe.Add(a, uint32(A+8)))
	goto r
u:
	n = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if C != 0 {
		goto z
	}
	D = aJ
A:
	E = 0
	h = Fn3700(m, e, D, 1, E, E)
	a = m.M
	if h != 0 {
		goto B
	}
	i = -1
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	J = i
	goto v
B:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		i = n
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		i = n
		goto d
	}
	Fn2323(m, h)
	a = m.M
	i = n
	goto d
z:
	D = C
	goto A
x:
	o = 0
	aP = *(*int32)(unsafe.Add(a, _consts[17]))
	if L != 0 {
		goto C
	}
	N = aP
D:
	O = 0
	j = Fn3700(m, f, N, 1, O, O)
	a = m.M
	if j != 0 {
		goto E
	}
	k = -1
e:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	T = k
	goto y
E:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		k = o
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		k = o
		goto e
	}
	Fn2323(m, j)
	a = m.M
	k = o
	goto e
C:
	N = L
	goto D
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[18])))
	z = aZ
	goto a
p:
	if l2&-2 != 2 {
		goto F
	}
	W = 0
	X = 8
	aT = *(*int32)(unsafe.Add(a, uint32(l1+X)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	if aT != p {
		u = W
		goto h
	}
	Y = 16
	Z = l0 + Y
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = l1 + Y
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aU != aV {
		u = W
		goto h
	}
	q = 0
	if p == q {
		t = q
		goto i
	}
	r = Z
	s = aa
	ab = p
G:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ac != ad {
		goto H
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		r = r + ae
		s = s + ae
		ab = af
		goto G
	}
	t = q
i:
	u = base.B2i32(t == 0)
h:
	if u^base.B2i32(l2 == 3) != 0 {
		goto I
	}
	ag = 19571624
J:
	return ag
F:
	ah = 8
	b = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	c = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	aW = base.B2i32(b < c)
	if b < c {
		goto K
	}
	l = c
L:
	if l < 1 {
		goto j
	}
	ai = 16
	aj = l0 + ai
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = l1 + ai
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = aX - aY
	if al != 0 {
		d = al
		goto M
	}
	v = 0
	if l == v {
		y = v
		goto k
	}
	w = aj
	x = ak
	am = l
N:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if an != ao {
		goto O
	}
	ap = 1
	aq = am + -1
	if aq != 0 {
		w = w + ap
		x = x + ap
		am = aq
		goto N
	}
	y = v
k:
	d = y
M:
	if d == 0 {
		goto j
	}
	switch l2 {
	default:
	case 1:
		goto P
	case 2, 3:
		goto l
	case 4:
		goto Q
	case 5:
		goto R
	}
	if d < 0 {
		goto S
	}
	ar = 19571624
T:
	return ar
H:
	t = ac - ad
	goto i
I:
	ag = 19571608
	goto J
l:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	switch l2 {
	default:
	case 1:
		goto U
	case 2, 3:
		goto l
	case 4:
		goto V
	case 5:
		goto W
	}
	if b < c {
		goto X
	}
	av = 19571624
Y:
	return av
K:
	l = b
	goto L
O:
	y = an - ao
	goto k
R:
	if -1 < d {
		goto Z
	}
	au = 19571624
aa:
	return au
P:
	if d < 1 {
		goto ab
	}
	at = 19571624
ac:
	return at
Q:
	if 0 < d {
		goto ad
	}
	as = 19571624
ae:
	return as
S:
	ar = 19571608
	goto T
ad:
	as = 19571608
	goto ae
ab:
	at = 19571608
	goto ac
Z:
	au = 19571608
	goto aa
W:
	if b < c {
		goto af
	}
	ay = 19571608
ag:
	return ay
U:
	if c < b {
		goto ah
	}
	ax = 19571608
ai:
	return ax
V:
	if c < b {
		goto aj
	}
	aw = 19571624
ak:
	return aw
X:
	av = 19571608
	goto Y
aj:
	aw = 19571608
	goto ak
ah:
	ax = 19571624
	goto ai
af:
	ay = 19571624
	goto ag
}
func Fn1024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32 {
	a := m.M
	var W, aQ, b, H, aR, I, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var v, a2, w, J, f, X, x, l, K, Y, a3, a4, Z, a5, a6, aa int32
	var ab, ac, ad, ae, L, af, d, n, a7, y, N, g, ag, z, o, O int32
	var ah, a8, a9, ai, ba, bb, aj, ak, al, am, an, P, ao, c, A, bc int32
	var B, Q, h, ap, C, p, R, aq, bd, be, ar, bf, bg, as, at, au int32
	var av, aw, S, ax, j, u, D, bh, E, T, i, ay, F, q, U, az int32
	var bi, bj, aA, bk, bl, aB, aC, aD, aE, aF, V, aG, k, G, bm, aH int32
	var r, s, t, aI, aJ, aK, aL, aM, aN, aO, aP, e int32
	_, _, _, _ = a6, bb, bg, bl
	W = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b+H))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l10
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	aR = m.G0
	I = aR - H
	m.G0 = I
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b
	aT = Fn5582(m, aS, 16940194, 16873606, b)
	a = m.M
	m.G0 = I + H
	if aT < 0 {
		e = W
		goto a
	}
	if -1 < l0 {
		goto o
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aV, 16885167)
	a = m.M
	e = aU
a:
	m.G0 = b + 48
	return e
o:
	if !(-1 < l1) {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, aX, 16885124)
		a = m.M
		e = aW
		goto a
	}
	if !(-1 < l2) {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, aZ, 16885082)
		a = m.M
		e = aY
		goto a
	}
	if !(-1 < l3) {
		a0 = 0
		a1 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, a1, 16885238)
		a = m.M
		e = a0
		goto a
	}
	v = 0
	a2 = m.G0
	w = a2 - 16
	m.G0 = w
	J = *(*int32)(unsafe.Add(a, uint32(l8+8)))
	f = Fn2792(m, J)
	a = m.M
	if f == v {
		d = v
		goto b
	}
	if 1 <= J {
		goto p
	}
	d = f
b:
	m.G0 = w + 16
	if d == 0 {
		e = W
		goto a
	}
	n = 0
	a7 = m.G0
	y = a7 - 16
	m.G0 = y
	N = *(*int32)(unsafe.Add(a, uint32(l9+8)))
	g = Fn2792(m, N)
	a = m.M
	if g == n {
		c = n
		goto c
	}
	if 1 <= N {
		goto q
	}
	c = g
c:
	m.G0 = y + 16
	if c == 0 {
		goto h
	}
	if l16 == 0 {
		goto r
	}
	A = 0
	bc = m.G0
	B = bc - 16
	m.G0 = B
	Q = *(*int32)(unsafe.Add(a, uint32(l16+8)))
	h = Fn2792(m, Q)
	a = m.M
	if h == A {
		j = A
		goto d
	}
	if 1 <= Q {
		goto s
	}
	j = h
d:
	m.G0 = B + 16
	u = j
t:
	if u == 0 {
		goto h
	}
	if l17 == 0 {
		goto u
	}
	D = 0
	bh = m.G0
	E = bh - 16
	m.G0 = E
	T = *(*int32)(unsafe.Add(a, uint32(l17+8)))
	i = Fn2792(m, T)
	a = m.M
	if i == D {
		k = D
		goto e
	}
	if 1 <= T {
		goto v
	}
	k = i
e:
	m.G0 = E + 16
	G = k
w:
	if G != 0 {
		goto x
	}
	r = u
	s = 0
	t = n
i:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	if c == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	if s == 0 {
		e = t
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		e = t
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		e = t
		goto a
	}
	Fn2323(m, s)
	a = m.M
	e = t
	goto a
p:
	X = J
	x = 16
y:
	l = *(*int32)(unsafe.Add(a, uint32(l8+x)))
	K = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if K != 19646544 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		L = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	L = l
k:
	*(*int32)(unsafe.Add(a, uint32(f+x))) = L
	af = X + -1
	if af != 0 {
		X = af
		x = x + 4
		goto y
	}
	d = f
	goto b
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if a3&16 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	Z = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	a6 = Fn4454(m, a5, 17022990, w)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		d = Z
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		d = Z
		goto b
	}
B:
	Fn2323(m, f)
	a = m.M
	d = 0
	goto b
A:
	ac = Fn3320(m, l)
	a = m.M
	if ac != 0 {
		L = ac
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		d = v
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		d = v
		goto b
	}
	goto B
h:
	aH = 0
	r = aH
	s = aH
	t = n
	goto i
q:
	ag = N
	z = 16
C:
	o = *(*int32)(unsafe.Add(a, uint32(l9+z)))
	O = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if O != 19646544 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		P = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	P = o
l:
	*(*int32)(unsafe.Add(a, uint32(g+z))) = P
	ao = ag + -1
	if ao != 0 {
		ag = ao
		z = z + 4
		goto C
	}
	c = g
	goto c
D:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if a8&16 != 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	ai = 0
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = Fn4454(m, ba, 17022990, y)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		c = ai
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		c = ai
		goto c
	}
F:
	Fn2323(m, g)
	a = m.M
	c = 0
	goto c
E:
	al = Fn3320(m, o)
	a = m.M
	if al != 0 {
		P = al
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		c = n
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		c = n
		goto c
	}
	goto F
r:
	u = 19731580
	goto t
s:
	ap = Q
	C = 16
G:
	p = *(*int32)(unsafe.Add(a, uint32(l16+C)))
	R = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if R != 19646544 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		S = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
	S = p
m:
	*(*int32)(unsafe.Add(a, uint32(h+C))) = S
	ax = ap + -1
	if ax != 0 {
		ap = ax
		C = C + 4
		goto G
	}
	j = h
	goto d
H:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if bd&16 != 0 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	ar = 0
	bf = *(*int32)(unsafe.Add(a, _consts[9]))
	bg = Fn4454(m, bf, 17022990, B)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		j = ar
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		j = ar
		goto d
	}
J:
	Fn2323(m, h)
	a = m.M
	j = 0
	goto d
I:
	au = Fn3320(m, p)
	a = m.M
	if au != 0 {
		S = au
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		j = A
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		j = A
		goto d
	}
	goto J
u:
	G = 19731580
	goto w
v:
	ay = T
	F = 16
K:
	q = *(*int32)(unsafe.Add(a, uint32(l17+F)))
	U = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if U != 19646544 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		V = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	V = q
n:
	*(*int32)(unsafe.Add(a, uint32(i+F))) = V
	aG = ay + -1
	if aG != 0 {
		ay = aG
		F = F + 4
		goto K
	}
	k = i
	goto e
L:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if bi&16 != 0 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	aA = 0
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	bl = Fn4454(m, bk, 17022990, E)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		k = aA
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		k = aA
		goto e
	}
N:
	Fn2323(m, i)
	a = m.M
	k = 0
	goto e
M:
	aD = Fn3320(m, q)
	a = m.M
	if aD != 0 {
		V = aD
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		k = D
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		k = D
		goto e
	}
	goto N
x:
	bm = Fn986(m, l0, l1, l2, l3, l4, l5, l6, l7, d, c, u, G, l10, l11, l12, l13, l14, l15)
	a = m.M
	r = u
	s = G
	t = bm
	goto i
}
func Fn1278(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, c, at, F, au, av, aw, G, H, v, w, ax, ay, az, f, I int32
	var aA, aB, J, K, aC, g, L, aD, aE, N, aF, l, x, aG, aH, O int32
	var aI, e, aJ, b, aK, P, Q, y, z, aL, aM, R, aN, h, S, aO int32
	var aP, T, U, aQ, i, V, aR, aS, W, d, X, aT, A, aU, Y, n int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, o, p, Z, aa int32
	var ab, a7, a8, ac, ad, a9, B, ae, ba, af, ag, bb, ah, ai, aj, bc int32
	var bd, ak, al, be, C, am, bf, an, k, bg, bh, ao, bi, bj, j, D int32
	var bk, bl, E, ap, bm, q, bn, bo, r, aq, ar, s, bp, bq, t int32
	var u int64
	_, _, _ = aY, a1, a5
	as = m.G0
	c = as - 96
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = *(*int32)(unsafe.Add(a, uint32(at+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if au != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if av != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	H = Fn9547(m, G, 46)
	a = m.M
	if H != 0 {
		goto m
	}
	v = G
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ax != 1 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	az = m.G0
	f = az - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	I = f + 12
	Fn3245(m, I)
	a = m.M
	aA = Fn3325(m, I, 17017689, c)
	a = m.M
	if -1 < aA {
		goto p
	}
	Fn3249(m, f+12)
	a = m.M
	J = 0
q:
	m.G0 = f + 48
	t = J
b:
	m.G0 = c + 96
	return t
e:
	aF = 0
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	if x == aF {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21]))) = aH + -1
	e = x
s:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 127
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e+32))) = uint8(aJ)
	b = e
t:
	if b == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	Q = Fn9547(m, P, 46)
	a = m.M
	if Q != 0 {
		goto u
	}
	y = P
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if aL != 1 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = y
	R = c + 64
	aN = m.G0
	h = aN - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	S = h + 12
	Fn3245(m, S)
	a = m.M
	aO = Fn3325(m, S, 17017689, R)
	a = m.M
	if -1 < aO {
		goto x
	}
	Fn3249(m, h+12)
	a = m.M
	T = 0
y:
	m.G0 = h + 48
	d = T
z:
	if d == 0 {
		goto a
	}
	X = 0
	aT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = aT + -1
	aU = m.G0
	Y = 16
	n = aU - Y
	m.G0 = n
	aV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&Y != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	aY = Fn4454(m, aX, 16951253, n)
	a = m.M
	o = -1
c:
	m.G0 = n + 16
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < o {
		goto B
	}
	if 1073741823 < p {
		goto a
	}
	Z = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	if b == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto d
	}
	Fn2323(m, r)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, _consts[19]))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	if bp != 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20]))) = b
D:
	t = 0
	goto b
m:
	v = H + 1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	K = c + 16
	aC = m.G0
	g = aC - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	L = g + 12
	Fn3245(m, L)
	a = m.M
	aD = Fn3325(m, L, 16958383, K)
	a = m.M
	if -1 < aD {
		goto E
	}
	Fn3249(m, g+12)
	a = m.M
	N = 0
F:
	m.G0 = g + 48
	t = N
	goto b
p:
	aB = Fn3264(m, f+12)
	a = m.M
	J = aB
	goto q
E:
	aE = Fn3264(m, g+12)
	a = m.M
	N = aE
	goto F
r:
	O = Fn2579(m, 36)
	a = m.M
	if O != 0 {
		e = O
		goto s
	}
	aI = Fn4493(m)
	a = m.M
	b = aI
	goto t
u:
	y = Q + 1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = y
	U = c + 80
	aQ = m.G0
	i = aQ - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	V = i + 12
	Fn3245(m, V)
	a = m.M
	aR = Fn3325(m, V, 16958383, U)
	a = m.M
	if -1 < aR {
		goto G
	}
	Fn3249(m, i+12)
	a = m.M
	W = 0
H:
	m.G0 = i + 48
	d = W
	goto z
x:
	aP = Fn3264(m, h+12)
	a = m.M
	T = aP
	goto y
G:
	aS = Fn3264(m, i+12)
	a = m.M
	W = aS
	goto H
A:
	if !(X <= A) {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		a1 = Fn4454(m, a0, 16788629, aZ)
		a = m.M
		o = -1
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(A <= a2) {
		a3 = 0
		a4 = *(*int32)(unsafe.Add(a, _consts[0]))
		a5 = Fn4454(m, a4, 16789592, a3)
		a = m.M
		o = -1
		goto c
	}
	a6 = Fn3258(m, b, d, X, A)
	a = m.M
	o = a6
	goto c
B:
	if 1073741823 < p {
		goto g
	}
	aa = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ab == 0 {
		goto I
	}
	if F == 0 {
		ac = ab
		goto J
	}
	a7 = Fn3257(m, b, 17032464, 2)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ac = a8
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	ad = c + 48
	a9 = m.G0
	B = a9 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ad
	ae = b + 20
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = Fn3325(m, b, 16958397, ad)
	a = m.M
	if -1 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
K:
	m.G0 = B + 16
	if af < 0 {
		goto a
	}
	ag = l0 + 44
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bb != 0 {
		aj = ag
		goto h
	}
i:
	k = 41
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bg) < uint32(k) {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bh-ao {
		j = ao
		goto j
	}
L:
	bi = Fn3247(m, b, 1, k)
	a = m.M
	if 0 <= bi {
		goto M
	}
	ap = -1
N:
	if ap < 0 {
		goto a
	}
	bm = Fn3264(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	if bn != 0 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21]))) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20]))) = b
P:
	t = bm
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak
	al = c + 32
	be = m.G0
	C = be - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = al
	am = b + 20
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	an = Fn3325(m, b, 16958388, al)
	a = m.M
	if -1 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bf
Q:
	m.G0 = C + 16
	if an < 0 {
		goto a
	}
	goto i
h:
	bc = Fn3257(m, b, 17032464, 2)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bd
	goto k
I:
	ah = l0 + 44
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == 0 {
		goto i
	}
	if F == 0 {
		ak = ai
		goto k
	}
	aj = ah
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bk + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+j<<2))) = k
	E = j
l:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E + 1
	ap = 0
	goto N
M:
	bj = *(*int32)(unsafe.Add(a, uint32(b+20)))
	j = bj
	goto j
S:
	*(*uint16)(unsafe.Add(a, uint32(D+j<<1))) = uint16(k)
	E = j
	goto l
R:
	*(*uint8)(unsafe.Add(a, uint32(D+j))) = uint8(k)
	bl = *(*int32)(unsafe.Add(a, uint32(b+20)))
	E = bl
	goto l
O:
	Fn2582(m, b)
	a = m.M
	goto P
f:
	goto D
C:
	Fn2582(m, b)
	a = m.M
	goto f
}
func Fn1710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bp, i, bq, n, br, bs, ao, ap, b, q, aq, ar, as, r, at, bt int32
	var au, bu, bv, av, aw, bw, I, ax, J, bx, by, bz, s, ay, bA, t int32
	var K, o, L, az, aA, bB, N, O, bC, P, Q, R, bD, bE, bF, u int32
	var aB, bG, v, S, p, T, aC, aD, bH, U, bI, j, aE, aF, aG, c int32
	var w, aH, aI, aJ, x, aK, bJ, aL, bK, aM, bL, y, aN, bM, V, W int32
	var aO, aP, bN, X, Y, Z, bO, k, aQ, aR, d, z, aS, aT, aU, A int32
	var aV, bP, aW, bQ, aX, bR, B, aY, bS, aa, ab, aZ, a0, bT, ac, ad int32
	var ae, bU, l, a1, a2, e, C, a3, a4, a5, D, a6, bV, a7, bW, a8 int32
	var bX, E, a9, bY, af, ag, ba, bb, bZ, ah, ai, aj, b0, g, bc, ak int32
	var f, F, bd, be, bf, G, bg, b1, bh, b2, bi, b3, H, b4, al, am int32
	var b5, b6, bj, bk, bl, b7, bm, bn, bo, an, b8, h int32
	_, _, _, _, _ = bv, bK, bQ, bW, b2
	bp = m.G0
	i = bp - 16
	m.G0 = i
	if l0 != l1 {
		goto v
	}
	bq = Fn1713(m, l0, 2)
	a = m.M
	h = bq
a:
	m.G0 = i + 16
	return h
v:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 19608672 {
		br = Fn1714(m, l0, l1)
		a = m.M
		h = br
		goto a
	}
	if n == 19637168 {
		bs = Fn1714(m, l0, l1)
		a = m.M
		h = bs
		goto a
	}
	if n == 19634640 {
		goto w
	}
	if n != 19635216 {
		goto x
	}
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = ao + ap
	if b != 0 {
		goto y
	}
	h = 0
	goto a
x:
	if n != 19611248 {
		goto z
	}
	bI = m.G0
	j = bI - 16
	m.G0 = j
	aE = 8
	aF = *(*int32)(unsafe.Add(a, uint32(l1+aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	c = aF + aG
	if c != 0 {
		goto A
	}
	X = 0
d:
	m.G0 = j + 16
	h = X
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if q < b {
		goto e
	}
	if q < 33 {
		goto B
	}
	if b < q>>1 {
		goto e
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
f:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	aw = 12
	bw = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	I = i + aw
	ax = 4
	J = *(*int32)(unsafe.Add(a, uint32(l1+ax)))
	if J == 19634640 {
		goto b
	}
	if J == 19635216 {
		goto b
	}
	bx = Fn2866(m, J, 19634640)
	a = m.M
	if bx != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bz = Fn2866(m, by, 19635216)
	a = m.M
	if bz != 0 {
		goto b
	}
	Fn4503(m, 16937459, 3147)
	a = m.M
	N = -1
g:
	if N == 0 {
		goto C
	}
	O = bw + ap<<2
D:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	P = 4
	Q = i + 12
	R = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	if R == 19634640 {
		goto c
	}
	if R == 19635216 {
		goto c
	}
	bD = Fn2866(m, R, 19634640)
	a = m.M
	if bD != 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bF = Fn2866(m, bE, 19635216)
	a = m.M
	if bF != 0 {
		goto c
	}
	Fn4503(m, 16937459, 3147)
	a = m.M
	U = -1
h:
	if U != 0 {
		O = O + P
		goto D
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	h = av
	goto a
e:
	aq = 3
	ar = -4
	as = (b + b>>(uint(aq)%32) + 6) & ar
	if as-b < ao {
		goto E
	}
	r = as
F:
	if 536870911 < uint32(r) {
		goto G
	}
	at = l0 + 12
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	au = Fn2581(m, bt, r<<2)
	a = m.M
	if au != 0 {
		goto H
	}
G:
	if q <= b {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = r
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	goto f
E:
	r = (b + aq) & ar
	goto F
I:
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = Fn1228(m, bu)
	a = m.M
	h = -1
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ay < s {
		az = s
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	t = bA + s<<3
	K = s
K:
	o = *(*int32)(unsafe.Add(a, uint32(t)))
	if o == 0 {
		goto L
	}
	if o != 19635428 {
		goto M
	}
L:
	L = K + 1
	if L <= ay {
		t = t + 8
		K = L
		goto K
	}
	az = L
J:
	*(*int32)(unsafe.Add(a, uint32(I))) = az + 1
	N = 0
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 1
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(i+ax))) = o
	bB = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bB
	N = 1
	goto g
c:
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aB < u {
		aC = u
		goto O
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	v = bG + u<<3
	S = u
P:
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	if p == 0 {
		goto Q
	}
	if p != 19635428 {
		goto R
	}
Q:
	T = S + 1
	if T <= aB {
		v = v + 8
		S = T
		goto P
	}
	aC = T
O:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
	U = 0
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 1
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD + 1
S:
	*(*int32)(unsafe.Add(a, uint32(i+P))) = p
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bH
	U = 1
	goto h
z:
	if n != 19613064 {
		goto T
	}
	Y = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l1+Y)))
	bO = m.G0
	k = bO - 16
	m.G0 = k
	aQ = *(*int32)(unsafe.Add(a, uint32(Z+Y)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	d = aQ + aR
	if d != 0 {
		goto U
	}
	ac = 0
i:
	m.G0 = k + 16
	h = ac
	goto a
A:
	w = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if w < c {
		goto j
	}
	if w < 33 {
		goto V
	}
	if c < w>>1 {
		goto j
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
k:
	aM = 12
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	aN = j + 8
	bM = Fn1938(m, l1, j+aM, j+4, aN, y)
	a = m.M
	if bM == y {
		goto W
	}
	V = bL + aG<<2
X:
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aO {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aP = 4
	bN = Fn1938(m, l1, j+12, j+aP, aN, 0)
	a = m.M
	if bN != 0 {
		V = V + aP
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	X = y
	goto d
j:
	aH = 3
	aI = -4
	aJ = (c + c>>(uint(aH)%32) + 6) & aI
	if aJ-c < aF {
		goto Z
	}
	x = aJ
aa:
	if 536870911 < uint32(x) {
		goto ab
	}
	aK = l0 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = Fn2581(m, bJ, x<<2)
	a = m.M
	if aL != 0 {
		goto ac
	}
ab:
	if w <= c {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto k
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = x
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	goto k
Z:
	x = (c + aH) & aI
	goto aa
ad:
	bK = Fn4493(m)
	a = m.M
	X = -1
	goto d
T:
	if n != 19613664 {
		goto ae
	}
	ad = 8
	ae = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	bU = m.G0
	l = bU - 16
	m.G0 = l
	a1 = *(*int32)(unsafe.Add(a, uint32(ae+ad)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	e = a1 + a2
	if e != 0 {
		goto af
	}
	ah = 0
l:
	m.G0 = l + 16
	h = ah
	goto a
U:
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z < d {
		goto m
	}
	if z < 33 {
		goto ag
	}
	if d < z>>1 {
		goto m
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
n:
	aX = 12
	bR = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	aY = k + 8
	bS = Fn1938(m, Z, k+aX, k+4, aY, B)
	a = m.M
	if bS == B {
		goto ah
	}
	aa = bR + aR<<2
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	a0 = 4
	bT = Fn1938(m, Z, k+12, k+a0, aY, 0)
	a = m.M
	if bT != 0 {
		aa = aa + a0
		goto ai
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	ac = B
	goto i
m:
	aS = 3
	aT = -4
	aU = (d + d>>(uint(aS)%32) + 6) & aT
	if aU-d < aQ {
		goto ak
	}
	A = aU
al:
	if 536870911 < uint32(A) {
		goto am
	}
	aV = l0 + 12
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = Fn2581(m, bP, A<<2)
	a = m.M
	if aW != 0 {
		goto an
	}
am:
	if z <= d {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto n
an:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	goto n
ak:
	A = (d + aS) & aT
	goto al
ao:
	bQ = Fn4493(m)
	a = m.M
	ac = -1
	goto i
ae:
	if n != 19613376 {
		goto ap
	}
	ai = 8
	aj = *(*int32)(unsafe.Add(a, uint32(l1+ai)))
	b0 = m.G0
	g = b0 - 16
	m.G0 = g
	bc = *(*int32)(unsafe.Add(a, uint32(aj+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	f = bc + ak
	if f != 0 {
		goto aq
	}
	an = 0
o:
	m.G0 = g + 16
	h = an
	goto a
af:
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if C < e {
		goto p
	}
	if C < 33 {
		goto ar
	}
	if e < C>>1 {
		goto p
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
q:
	a8 = 12
	bX = *(*int32)(unsafe.Add(a, uint32(l0+a8)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	a9 = l + 8
	bY = Fn1938(m, ae, l+a8, l+4, a9, E)
	a = m.M
	if bY == E {
		goto as
	}
	af = bX + a2<<2
at:
	ag = *(*int32)(unsafe.Add(a, uint32(l+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ba {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba + 1
au:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	bb = 4
	bZ = Fn1938(m, ae, l+12, l+bb, a9, 0)
	a = m.M
	if bZ != 0 {
		af = af + bb
		goto at
	}
as:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	ah = E
	goto l
p:
	a3 = 3
	a4 = -4
	a5 = (e + e>>(uint(a3)%32) + 6) & a4
	if a5-e < a1 {
		goto av
	}
	D = a5
aw:
	if 536870911 < uint32(D) {
		goto ax
	}
	a6 = l0 + 12
	bV = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = Fn2581(m, bV, D<<2)
	a = m.M
	if a7 != 0 {
		goto ay
	}
ax:
	if C <= e {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto q
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	goto q
av:
	D = (e + a3) & a4
	goto aw
az:
	bW = Fn4493(m)
	a = m.M
	ah = -1
	goto l
ap:
	b8 = Fn1717(m, l0, l1)
	a = m.M
	h = b8
	goto a
aq:
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F < f {
		goto r
	}
	if F < 33 {
		goto aA
	}
	if f < F>>1 {
		goto r
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
s:
	bi = 12
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	b4 = Fn1938(m, aj, g+bi, g+8, g+4, H)
	a = m.M
	if b4 == H {
		bm = H
		goto t
	}
	al = ak
	am = b3 + ak<<2
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bj = Fn2799(m, b5, b6)
	a = m.M
	if bj != 0 {
		goto aC
	}
	bn = -1
	bo = al
aD:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bo
	an = bn
	goto o
r:
	bd = 3
	be = -4
	bf = (f + f>>(uint(bd)%32) + 6) & be
	if bf-f < bc {
		goto aE
	}
	G = bf
aF:
	if 536870911 < uint32(G) {
		goto aG
	}
	bg = l0 + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = Fn2581(m, b1, G<<2)
	a = m.M
	if bh != 0 {
		goto aH
	}
aG:
	if F <= f {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto s
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = G
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	goto s
aE:
	G = (f + bd) & be
	goto aF
aI:
	b2 = Fn4493(m)
	a = m.M
	an = -1
	goto o
t:
	bn = bm
	bo = f
	goto aD
u:
	bm = bl
	goto t
aC:
	*(*int32)(unsafe.Add(a, uint32(am))) = bj
	bk = 4
	bl = 0
	b7 = Fn1938(m, aj, g+12, g+8, g+bk, bl)
	a = m.M
	if b7 != 0 {
		al = al + 1
		am = am + bk
		goto aB
	}
	goto u
	goto u
}
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, q, r, O, at, P, f, Q, s, R, t, u, v, au, S, T int32
	var U, d, w, V, W, av, c, aw, ax, ay, az, g, h, aA, aB, X int32
	var e, aC, Y, x, b, Z, aa, i, y, j, ab, ac, z, A, ad, ae int32
	var k, B, l, af, ag, C, D, ah, n, ai, o, aD, aj, E, F, G int32
	var ak, H, p, aE, al, am, aF int32
	var an, ao, aG, ap, aq, I, J, ar, aH, K, L, as int64
	_, _ = ay, aC
	if l1 == 0 {
		return 19674560
	}
	N = l0 + l1 + -1
	if l2 != 0 {
		goto d
	}
	q = l0
e:
	r = 0
	if l3 == r {
		f = 1
		Q = r
		goto f
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	at = base.B2i32(-1 < O)
	if -1 < O {
		goto g
	}
	P = 255
h:
	f = at
	Q = P
f:
	if l2 != 0 {
		goto i
	}
	s = -1
j:
	if l2 != 0 {
		goto k
	}
	R = 1
l:
	if l2 != 0 {
		goto m
	}
	t = N
n:
	u = q
	v = r
o:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Q != au {
		T = v
		goto p
	}
	S = v + 1
	if l1 != S {
		u = u + R
		v = S
		goto o
	}
	T = l1
p:
	U = l1 - T
	d = U + (f^-1)&base.B2i32(uint32(U) < uint32(l1))
	w = 30
	V = base.I32_div_u_s(d, w)
	W = 3
	av = base.I32_div_u_s(((d-V*w)<<(uint(W)%32)+28)&65532, w)
	c = V<<(uint(W)%32) + av
	if c < 536870909 {
		goto q
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ax, 16845704)
	a = m.M
	b = aw
a:
	if b != 0 {
		goto r
	}
	return 0
d:
	q = N
	goto e
g:
	P = 0
	goto h
i:
	s = 1
	goto j
k:
	R = -1
	goto l
m:
	t = l0
	goto n
r:
	if d == 0 {
		goto s
	}
	Z = b + 12
	if f != 0 {
		goto t
	}
	aa = 0
	i = aa
	y = t
	j = aa
	ab = d
	an = 1
	ao = 0
u:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	ap = 255
	aq = an + (aG ^ ap)
	I = aq&ap<<(uint(base.I64_extend_i32_u(j))%64) | ao
	ac = j + 8
	if 30 <= uint32(ac) {
		goto v
	}
	z = i
	A = ac
	J = I
w:
	ad = ab + -1
	if ad != 0 {
		i = z
		y = y + s
		j = A
		ab = ad
		an = int64(uint64(aq) >> 8)
		ao = J
		goto u
	}
	n = z
	ai = A
	as = J
x:
	if ai == 0 {
		o = n
		goto y
	}
	*(*uint32)(unsafe.Add(a, uint32(b+n<<2+12))) = uint32(as)
	o = n + 1
y:
	if o != 0 {
		goto z
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 1
	aD = Fn1803(m, b)
	a = m.M
	return aD
q:
	ay = base.B2i32(1 < uint32(c))
	if 1 < uint32(c) {
		goto b
	}
	az = 0
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if h == az {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = aB + -1
	Fn2386(m, h)
	a = m.M
	x = h
A:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = c<<3 | base.B2i32(c == 0)
	b = x
	goto a
b:
	if 1 < uint32(c) {
		goto B
	}
	X = 1
C:
	e = Fn2589(m, X<<2+12)
	a = m.M
	if e == 0 {
		aC = Fn4493(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = Y + 1
D:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	x = e
	goto A
B:
	X = c
	goto C
z:
	aj = 0
	E = b + 8
	if f != 0 {
		goto E
	}
	F = 2
F:
	*(*int32)(unsafe.Add(a, uint32(E))) = o<<3 | F
	G = o & 536870911
	if G == 0 {
		goto c
	}
	ak = G << 2
	H = F | G<<3
	p = aj
G:
	aE = *(*int32)(unsafe.Add(a, uint32(E+ak+p)))
	if aE != 0 {
		goto H
	}
	al = p + -4
	if ak+al != 0 {
		H = H + -8
		p = al
		goto G
	}
	am = 1
I:
	*(*int32)(unsafe.Add(a, uint32(E))) = am
c:
	aF = Fn1803(m, b)
	a = m.M
	return aF
t:
	ae = 0
	k = ae
	B = t
	l = ae
	af = d
	ar = 0
J:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	K = aH<<(uint(base.I64_extend_i32_u(l))%64) | ar
	ag = l + 8
	if 30 <= uint32(ag) {
		goto K
	}
	C = k
	D = ag
	L = K
L:
	ah = af + -1
	if ah != 0 {
		k = C
		B = B + s
		l = D
		af = ah
		ar = L
		goto J
	}
	n = C
	ai = D
	as = L
	goto x
v:
	*(*int32)(unsafe.Add(a, uint32(Z+i<<2))) = base.I32_wrap_i64(I) & 1073741823
	z = i + 1
	A = j + -22
	J = int64(uint64(I) >> 30)
	goto w
K:
	*(*int32)(unsafe.Add(a, uint32(Z+k<<2))) = base.I32_wrap_i64(K) & 1073741823
	C = k + 1
	D = l + -22
	L = int64(uint64(K) >> 30)
	goto L
E:
	F = aj
	goto F
H:
	if p == 0 {
		goto c
	}
	am = H
	goto I
}
func Fn1815(m *base.Module, l0 int32) int64 {
	a := m.M
	var s, ae, t, af, u, v, ag, ah, ai, w, aj, x, ak, y, z, al int64
	var am, an, A, i int64
	var ao, ap, B, c, aq, ar, as, at, au, C, e, av, D, j, k, E int32
	var F, G, l, H, I, J, K, n, f, L, N, O, b, aw, ax, ay int32
	var az, P, d, aA, aB, aC, Q, g, aD, R, o, p, S, T, U, q int32
	var V, W, X, Y, r, h, Z, aa, ab, ac, ad int32
	_, _, _, _ = ao, as, ay, aC
	s = 0
	if l0 != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
		if au&1 == 0 {
			b = Fn509(m, l0)
			a = m.M
			if b != 0 {
				aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
				ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
				if ax&1 != 0 {
					Q = b + 12
					g = *(*int32)(unsafe.Add(a, uint32(b+8)))
					if 15 < uint32(g) {
						R = 3
						o = int32(uint32(g) >> (uint(R) % 32))
						p = o + -2
						S = (o + -1) & R
						if S != 0 {
							T = o << 2
							aj = int64(*(*uint32)(unsafe.Add(a, uint32(Q+T+-4))))
							U = p
							q = T + b + 4
							V = S
							x = aj
							for {
								W = -1
								X = U + W
								ak = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
								y = x<<30 | ak
								Y = V + W
								if Y != 0 {
									U = X
									q = q + -4
									V = Y
									x = y
									continue
								}
								break
								break
							}
							r = X
							z = y
						} else {
							r = p
							z = s
						}
						if uint32(p) < 3 {
							A = z
						} else {
							h = r<<2 + b + 16
							Z = r + 1
							for {
								aa = h + -16
								ab = Z + -4
								if ab != 0 {
									h = aa
									Z = ab
									continue
								}
								break
								break
							}
							al = int64(*(*uint32)(unsafe.Add(a, uint32(h+-8))))
							am = int64(*(*uint32)(unsafe.Add(a, uint32(h+-12))))
							an = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
							A = al<<60 | am<<30 | an
						}
						i = A * base.I64_extend_i32_s(1-g&3)
					} else {
						aD = *(*int32)(unsafe.Add(a, uint32(Q)))
						i = base.I64_extend_i32_s(aD * (1 - g&3))
					}
				} else {
					ay = 0
					az = m.G0
					P = 16
					d = az - P
					m.G0 = d
					*(*int32)(unsafe.Add(a, uint32(d))) = 16937622
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1682
					aA = *(*int32)(unsafe.Add(a, _consts[1]))
					aB = *(*int32)(unsafe.Add(a, _consts[7]))
					aC = Fn4459(m, aA, aB, 16855515, d)
					a = m.M
					m.G0 = d + P
					i = -1
				}
				ac = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < ac {
				} else {
					ad = ac + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = ad
					if ad != 0 {
					} else {
						Fn2323(m, b)
						a = m.M
					}
				}
				return i
			}
			return -1
		}
		C = l0 + 12
		e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if 15 < uint32(e) {
			D = 3
			j = int32(uint32(e) >> (uint(D) % 32))
			k = j + -2
			E = (j + -1) & D
			if E != 0 {
				F = j << 2
				ae = int64(*(*uint32)(unsafe.Add(a, uint32(C+F+-4))))
				G = k
				l = F + l0 + 4
				H = E
				t = ae
				for {
					I = -1
					J = G + I
					af = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
					u = t<<30 | af
					K = H + I
					if K != 0 {
						G = J
						l = l + -4
						H = K
						t = u
						continue
					}
					break
					break
				}
				n = J
				v = u
			} else {
				n = k
				v = s
			}
			if uint32(k) < 3 {
				w = v
			} else {
				f = n<<2 + l0 + 16
				L = n + 1
				for {
					N = f + -16
					O = L + -4
					if O != 0 {
						f = N
						L = O
						continue
					}
					break
					break
				}
				ag = int64(*(*uint32)(unsafe.Add(a, uint32(f+-8))))
				ah = int64(*(*uint32)(unsafe.Add(a, uint32(f+-12))))
				ai = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
				w = ag<<60 | ah<<30 | ai
			}
			return w * base.I64_extend_i32_s(1-e&3)
		}
		av = *(*int32)(unsafe.Add(a, uint32(C)))
		return base.I64_extend_i32_s(av * (1 - e&3))
	}
	ao = 0
	ap = m.G0
	B = 16
	c = ap - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16937622
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1709
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = Fn4459(m, aq, ar, 16855515, c)
	a = m.M
	m.G0 = c + B
	return -1
}
func Fn1858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, av, G, p, aw, q, f, b, d, r, e, ax, ay, az, aA, j int32
	var k, aB, aC, H, g, aD, I, s, c, J, t, h, K, L, N, u int32
	var O, aE, P, aF, Q, R, v, aG, S, aH, T, w, x, U, V, y int32
	var z, aI, aJ, W, i, X, Y, Z, aa, aK, ab, A, B, ac, l, ad int32
	var n, ae, af, aL, ag, ah, aM, ai, aj, ak, al, am, an, ao, ap, C int32
	var aq, D, ar, as, o, E, aN, at, au int32
	_, _ = az, aD
	F = 8
	av = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	G = 3
	p = int32(uint32(av) >> (uint(G) % 32))
	aw = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	q = int32(uint32(aw) >> (uint(G) % 32))
	if uint32(p) < uint32(q) {
		goto e
	}
	f = l0
	b = q
	d = p
	r = l1
f:
	e = d + 1
	if e < 536870909 {
		goto g
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ay, 16845704)
	a = m.M
	c = ax
b:
	if c == 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	i = 0
c:
	if uint32(d) <= uint32(b) {
		ao = b
		ap = i
		goto i
	}
	X = 1
	Y = b + X
	if (d-b)&X == 0 {
		A = b
		B = i
		goto j
	}
	Z = 12
	aa = b << 2
	aK = *(*int32)(unsafe.Add(a, uint32(f+Z+aa)))
	ab = aK + i
	*(*int32)(unsafe.Add(a, uint32(c+Z+aa))) = ab & 1073741823
	A = Y
	B = int32(uint32(ab) >> 30)
j:
	if d == Y {
		an = B
		goto k
	}
	ac = A<<2 + 16
	l = f + ac
	ad = B
	n = c + ac
	ae = d - A
l:
	af = -4
	aL = *(*int32)(unsafe.Add(a, uint32(l+af)))
	ag = aL + ad
	ah = 1073741823
	*(*int32)(unsafe.Add(a, uint32(n+af))) = ag & ah
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = 30
	aj = aM + int32(uint32(ag)>>(uint(ai)%32))
	*(*int32)(unsafe.Add(a, uint32(n))) = aj & ah
	ak = 8
	al = int32(uint32(aj) >> (uint(ai) % 32))
	am = ae + -2
	if am != 0 {
		l = l + ak
		ad = al
		n = n + ak
		ae = am
		goto l
	}
	an = al
k:
	ao = d
	ap = an
i:
	*(*int32)(unsafe.Add(a, uint32(c+ao<<2+12))) = ap
	C = c + 8
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	D = int32(uint32(aq) >> 3)
	if D == 0 {
		goto a
	}
	ar = 3
	as = D << 2
	o = 0
	E = D<<(uint(ar)%32) | aq&ar
m:
	aN = *(*int32)(unsafe.Add(a, uint32(C+as+o)))
	if aN != 0 {
		goto n
	}
	at = o + -4
	if as+at != 0 {
		o = at
		E = E + -8
		goto m
	}
	au = 1
o:
	*(*int32)(unsafe.Add(a, uint32(C))) = au
a:
	return c
e:
	f = l1
	b = p
	d = q
	r = l0
	goto f
g:
	az = base.B2i32(1 < uint32(e))
	if 1 < uint32(e) {
		goto d
	}
	aA = 0
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if k == aA {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = aC + -1
	Fn2386(m, k)
	a = m.M
	s = k
p:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = e<<3 | base.B2i32(e == 0)
	c = s
	goto b
d:
	if 1 < uint32(e) {
		goto q
	}
	H = 1
r:
	g = Fn2589(m, H<<2+12)
	a = m.M
	if g == 0 {
		aD = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = I + 1
s:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	s = g
	goto p
q:
	H = e
	goto r
h:
	J = 0
	if b == 1 {
		U = J
		V = J
		goto t
	}
	t = 0
	h = t
	K = t
	L = t
u:
	N = c + h
	u = 12
	O = f + h
	aE = *(*int32)(unsafe.Add(a, uint32(O+u)))
	P = r + h
	aF = *(*int32)(unsafe.Add(a, uint32(P+u)))
	Q = aE + K + aF
	R = 1073741823
	*(*int32)(unsafe.Add(a, uint32(N+u))) = Q & R
	v = 16
	aG = *(*int32)(unsafe.Add(a, uint32(O+v)))
	S = 30
	aH = *(*int32)(unsafe.Add(a, uint32(P+v)))
	T = aG + int32(uint32(Q)>>(uint(S)%32)) + aH
	*(*int32)(unsafe.Add(a, uint32(N+v))) = T & R
	w = int32(uint32(T) >> (uint(S) % 32))
	x = L + 2
	if b&536870910 != x {
		h = h + 8
		K = w
		L = x
		goto u
	}
	if b&1 == 0 {
		i = w
		goto c
	}
	U = w
	V = x
t:
	y = 12
	z = V << 2
	aI = *(*int32)(unsafe.Add(a, uint32(f+y+z)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r+y+z)))
	W = aI + U + aJ
	*(*int32)(unsafe.Add(a, uint32(c+y+z))) = W & 1073741823
	i = int32(uint32(W) >> 30)
	goto c
n:
	if o == 0 {
		goto a
	}
	au = E
	goto o
}
func Fn1930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, an, y, z, c, A, ao, ap, B, k, i, aq, ar, as, d, f int32
	var at, C, au, D, E, l, F, G, n, H, I, av, J, K, aw, L int32
	var N, o, p, q, O, P, Q, R, S, r, T, U, j, ax, ay, az int32
	var e, g, aA, V, aB, W, X, s, Y, Z, t, aa, ab, aC, ac, ad int32
	var aD, ae, af, u, v, w, ag, ah, ai, aj, ak, x, al, am, h int32
	_, _ = ao, ap
	b = l0 + 20
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	y = int32(int64(b) + int64(int32(1)<<(uint(an)%32)))
	z = -1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	A = int32(int64(z<<(uint(c)%32)) ^ int64(z))
	ao = base.B2i32(7 < uint32(c))
	ap = base.B2i32(15 < uint32(c))
	B = l2
	k = l2
h:
	i = B & A
	if 7 < uint32(c) {
		goto i
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b+i))))
	d = aq
d:
	if d < 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(y+d<<3)))
	if f == l1 {
		h = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if at != l2 {
		goto b
	}
	C = 8
	au = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	D = *(*int32)(unsafe.Add(a, uint32(f+C)))
	if au != D {
		goto b
	}
	E = 16
	l = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	F = 2
	G = 7
	n = *(*int32)(unsafe.Add(a, uint32(f+E)))
	H = int32(uint32(n)>>(uint(F)%32)) & G
	if int32(uint32(l)>>(uint(F)%32))&G != H {
		goto b
	}
	if n&32 == 0 {
		goto k
	}
	if n&64 != 0 {
		goto l
	}
	I = 28
m:
	J = f + I
n:
	if l&32 == 0 {
		goto o
	}
	if l&64 != 0 {
		goto p
	}
	K = 28
q:
	L = l1 + K
r:
	N = H * D
	o = 0
	if N == o {
		r = o
		goto e
	}
	p = J
	q = L
	O = N
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if P != Q {
		goto t
	}
	R = 1
	S = O + -1
	if S != 0 {
		p = p + R
		q = q + R
		O = S
		goto s
	}
	r = o
e:
	if r != 0 {
		goto b
	}
	h = d
a:
	return h
i:
	if !(15 < uint32(c)) {
		ar = int32(*(*int16)(unsafe.Add(a, uint32(b+i<<1))))
		d = ar
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+i<<2)))
	d = as
	goto d
b:
	U = 5
	j = (int32(uint32(k)>>(uint(U)%32)) + i*U + 1) & A
	if 7 < uint32(c) {
		goto u
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(b+j))))
	e = ax
f:
	if e < 0 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(y+e<<3)))
	if g == l1 {
		h = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aA != l2 {
		goto c
	}
	V = 8
	aB = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	W = *(*int32)(unsafe.Add(a, uint32(g+V)))
	if aB != W {
		goto c
	}
	X = 16
	s = *(*int32)(unsafe.Add(a, uint32(l1+X)))
	Y = 2
	Z = 7
	t = *(*int32)(unsafe.Add(a, uint32(g+X)))
	aa = int32(uint32(t)>>(uint(Y)%32)) & Z
	if int32(uint32(s)>>(uint(Y)%32))&Z != aa {
		goto c
	}
	if t&32 == 0 {
		goto w
	}
	if t&64 != 0 {
		goto x
	}
	ab = 28
y:
	ac = g + ab
z:
	if s&32 == 0 {
		goto A
	}
	if s&64 != 0 {
		goto B
	}
	ad = 28
C:
	ae = l1 + ad
D:
	af = aa * W
	u = 0
	if af == u {
		x = u
		goto g
	}
	v = ac
	w = ae
	ag = af
E:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ah != ai {
		goto F
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		v = v + aj
		w = w + aj
		ag = ak
		goto E
	}
	x = u
g:
	if x == 0 {
		h = e
		goto a
	}
c:
	am = int32(uint32(k) >> 10)
	B = am + j*5 + 1
	k = am
	goto h
j:
	T = -1
	if d == T {
		h = T
		goto a
	}
	goto b
k:
	av = *(*int32)(unsafe.Add(a, uint32(f+28)))
	J = av
	goto n
l:
	I = 20
	goto m
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	L = aw
	goto r
p:
	K = 20
	goto q
t:
	r = P - Q
	goto e
u:
	if !(15 < uint32(c)) {
		ay = int32(*(*int16)(unsafe.Add(a, uint32(b+j<<1))))
		e = ay
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+j<<2)))
	e = az
	goto f
v:
	al = -1
	if e == al {
		h = al
		goto a
	}
	goto c
w:
	aC = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ac = aC
	goto z
x:
	ab = 20
	goto y
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ae = aD
	goto D
B:
	ad = 20
	goto C
F:
	x = ah - ai
	goto g
}
func Fn2076(m *base.Module, l0 int32) int32 {
	a := m.M
	var aW, q, aX, Q, R, aY, p, aZ, r, s, a0, a1, S, g, T, z int32
	var U, V, W, t, a2, a3, A, X, Y, Z, aa, ab, ac, B, ad, a4 int32
	var ae, a5, h, u, af, C, ag, ah, ai, aj, a6, a7, ak, al, a8, a9 int32
	var am, D, E, ba, e, bb, an, v, bc, bd, b, ao, i, be, j, bf int32
	var n, ap, bg, aq, bh, bi, w, F, ar, as, at, au, av, aw, G, ax int32
	var bj, ay, bk, k, az, aA, aB, aC, H, I, aD, aE, aF, aG, bl, bm int32
	var aH, aI, bn, bo, aJ, J, K, bp, f, bq, aK, x, br, bs, c, aL int32
	var L, bt, l, bu, o, aM, bv, aN, bw, bx, y, N, O, aO, aP, aQ int32
	var aR, aS, aT, P, aU, by, aV, bz, d int32
	aW = m.G0
	q = aW - 16
	m.G0 = q
	if l0 == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aX != 19614240 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	d = l0
a:
	m.G0 = q + 16
	return d
i:
	aB = *(*int32)(unsafe.Add(a, _consts[25]))
	aC = 19614240
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	aD = 1
	aE = int32(uint32(I)>>14)&aD + base.B2i32(I&24 != H)
	aF = 3
	aG = aE << (uint(aF) % 32)
	bl = *(*int32)(unsafe.Add(a, _consts[27]))
	bm = *(*int32)(unsafe.Add(a, _consts[28]))
	aH = (bl + bm*aD + aF) & -4
	if I&4 == H {
		J = aH
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[29]))
	bn = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	aJ = bn + bo
	J = aH + aJ<<2 + (aJ+3)&-4 + 4
k:
	K = Fn2589(m, J+aG)
	a = m.M
	if K != 0 {
		goto l
	}
	bp = Fn4493(m)
	a = m.M
	c = bp
m:
	if c == 0 {
		d = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aL
	if aB == aL {
		goto e
	}
	L = 0
	bt = m.G0
	l = bt - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 12
	bu = Fn4627(m, aB, 16795263, L, 1, l)
	a = m.M
	if bu != 0 {
		goto n
	}
	N = -1
f:
	m.G0 = l + 16
	if -1 < N {
		goto e
	}
	O = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		d = O
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		d = O
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = O
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = l0
	R = 1
	aY = m.G0
	p = aY - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	aZ = 0
	r = *(*int32)(unsafe.Add(a, _consts[19]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	if s == aZ {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))) = a1 + -1
	Fn2386(m, s)
	a = m.M
	g = s
p:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	T = R
	z = g + 16
	U = 0
q:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V + 4
	W = 1
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	if U&W != 0 {
		A = W
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+85))))
	A = int32(uint32(a3&64) >> 6)
r:
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
s:
	*(*int32)(unsafe.Add(a, uint32(z))) = t
	Y = T + -1
	if Y != 0 {
		T = Y
		z = z + 4
		U = A
		goto q
	}
	if A == 0 {
		h = g
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = g + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	ad = g + -4
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | a4&3
	ae = Z + 3824
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = B
	h = g
g:
	m.G0 = p + 16
	if h == 0 {
		d = 0
		goto a
	}
	u = 0
	af = 19614240
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = 1
	ah = int32(uint32(C)>>14)&ag + base.B2i32(C&24 != u)
	ai = 3
	aj = ah << (uint(ai) % 32)
	a6 = *(*int32)(unsafe.Add(a, _consts[27]))
	a7 = *(*int32)(unsafe.Add(a, _consts[28]))
	ak = (a6 + a7*ag + ai) & -4
	if C&4 == u {
		D = ak
		goto t
	}
	al = *(*int32)(unsafe.Add(a, _consts[29]))
	a8 = *(*int32)(unsafe.Add(a, uint32(al+16)))
	a9 = *(*int32)(unsafe.Add(a, uint32(al+12)))
	am = a8 + a9
	D = ak + am<<2 + (am+3)&-4 + 4
t:
	E = Fn2589(m, D+aj)
	a = m.M
	if E != 0 {
		goto u
	}
	ba = Fn4493(m)
	a = m.M
	b = ba
v:
	if b == 0 {
		k = u
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	ao = 16
	*(*int64)(unsafe.Add(a, uint32(b+ao))) = 0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
	be = m.G0
	j = be - ao
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 12
	bf = Fn4627(m, h, 16795263, i, 1, j)
	a = m.M
	if bf != 0 {
		goto w
	}
	F = -1
h:
	m.G0 = j + 16
	if -1 < F {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		k = i
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		k = i
		goto b
	}
	Fn2323(m, b)
	a = m.M
	k = i
b:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		d = k
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		d = k
		goto a
	}
	Fn2323(m, h)
	a = m.M
	d = k
	goto a
y:
	h = 0
	goto g
o:
	S = Fn4590(m, 19637168, R)
	a = m.M
	if S != 0 {
		g = S
		goto p
	}
	goto y
u:
	if ah == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
z:
	e = E + aj
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if bb&64 == 0 {
		goto A
	}
	Fn4586(m, e)
	a = m.M
A:
	an = D + -8
	if an == 0 {
		goto B
	}
	base.MemoryFill(m, e+8, int32(0), an)
B:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = af
	v = *(*int32)(unsafe.Add(a, _consts[31]))
	bc = *(*int32)(unsafe.Add(a, _consts[28]))
	if bc != 0 {
		goto C
	}
	if 1073741823 < v {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = v + 1
D:
	Fn2386(m, e)
	a = m.M
E:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bd&4 == 0 {
		goto F
	}
	Fn2054(m, e, af)
	a = m.M
F:
	b = e
	goto v
C:
	if 1073741823 < v {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = v + 1
G:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = u
	goto E
x:
	at = *(*int32)(unsafe.Add(a, _consts[19]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	G = b + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = G
	ax = b + -4
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | bj&3
	ay = at + 3824
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bk + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = G
	k = b
	goto b
w:
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if n == 0 {
		w = i
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ap == 19611248 {
		goto H
	}
	if ap != 19614240 {
		goto I
	}
H:
	bg = Fn1983(m, b, n, 1, 0)
	a = m.M
	w = bg
c:
	F = w
	goto h
I:
	aq = Fn2360(m, n, 19715004)
	a = m.M
	if !(0 <= aq) {
		F = -1
		goto h
	}
	if aq != 0 {
		bh = Fn1983(m, b, n, 1, 0)
		a = m.M
		w = bh
		goto c
	}
	bi = Fn1997(m, b, n, 1)
	a = m.M
	w = bi
	goto c
l:
	if aE == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
J:
	f = K + aG
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if bq&64 == 0 {
		goto K
	}
	Fn4586(m, f)
	a = m.M
K:
	aK = J + -8
	if aK == 0 {
		goto L
	}
	base.MemoryFill(m, f+8, int32(0), aK)
L:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aC
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	br = *(*int32)(unsafe.Add(a, _consts[28]))
	if br != 0 {
		goto M
	}
	if 1073741823 < x {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = x + 1
N:
	Fn2386(m, f)
	a = m.M
O:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bs&4 == 0 {
		goto P
	}
	Fn2054(m, f, aC)
	a = m.M
P:
	c = f
	goto m
M:
	if 1073741823 < x {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = x + 1
Q:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = H
	goto O
e:
	aQ = *(*int32)(unsafe.Add(a, _consts[19]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+3836)))
	aS = aR + 4
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = c + -8
	*(*int32)(unsafe.Add(a, uint32(aT))) = P
	aU = c + -4
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT | by&3
	aV = aQ + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	d = c
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if o == 0 {
		y = L
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aM == 19611248 {
		goto R
	}
	if aM != 19614240 {
		goto S
	}
R:
	bv = Fn1983(m, c, o, 1, 0)
	a = m.M
	y = bv
d:
	N = y
	goto f
S:
	aN = Fn2360(m, o, 19715004)
	a = m.M
	if !(0 <= aN) {
		N = -1
		goto f
	}
	if aN != 0 {
		bw = Fn1983(m, c, o, 1, 0)
		a = m.M
		y = bw
		goto d
	}
	bx = Fn1997(m, c, o, 1)
	a = m.M
	y = bx
	goto d
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, b, aE, c, aF, aG, aH, g, e, h, C, D, E, aI, aJ, p int32
	var F, i, j, G, aK, aL, H, I, J, aM, K, q, L, N, O, P int32
	var Q, R, k, r, l, s, n, aN, S, T, aO, U, V, aP, W, X int32
	var aQ, t, Y, Z, aa, ab, ac, u, ad, v, aR, ae, af, ag, ah, ai int32
	var aS, aj, ak, aT, aU, al, f, aV, am, d, aW, an, aX, aY, w, x int32
	var y, ao, aZ, ap, z, a0, A, a1, aq, ar, a2, as, a3, a4, a5, at int32
	var au, a6, av, a7, a8, a9, ba, bb, aw, ax, ay, az, o, aA, aB, bc int32
	var bd, be, bf, bg, B, aC int32
	var bh, bi, bj, bk, bl int64
	_, _ = aG, bg
	aD = m.G0
	b = aD - 48
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = Fn2579(m, aE<<2)
	a = m.M
	if c != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = Fn1228(m, aF)
	a = m.M
	aC = -1
g:
	m.G0 = b + 48
	return aC
f:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2&-3 != 65 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c+e<<2+-4))) = g
	h = e + -2
	if h < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e&1 != 0 {
		p = h
		goto i
	}
	D = 2
	E = e<<(uint(D)%32) + -4
	aI = *(*int32)(unsafe.Add(a, uint32(C+E)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(c+h<<(uint(D)%32)))) = aI * aJ
	p = e + -3
i:
	if h == 0 {
		goto a
	}
	F = p << 2
	i = C + F
	j = F + c + 4
	G = p + 1
j:
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	H = aK * aL
	*(*int32)(unsafe.Add(a, uint32(j+-4))) = H
	I = -8
	J = j + I
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aM * H
	K = G + -2
	if K != 0 {
		i = i + I
		j = J
		G = K
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ah = 24
	ai = *(*int32)(unsafe.Add(a, uint32(b+ah)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = 64
	ak = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aU = Fn9534(m, ai+base.B2i32(aS == aj), ak+base.B2i32(aT == aj))
	a = m.M
	if aU != 0 {
		goto b
	}
	al = 12
	f = *(*int32)(unsafe.Add(a, uint32(b+al)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1+al)))
	if f != aV {
		goto b
	}
	am = 20
	d = *(*int32)(unsafe.Add(a, uint32(b+am)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1+am)))
	if d != aW {
		goto b
	}
	if d < 1 {
		goto d
	}
	an = 28
	aX = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+an)))
	w = aX
	x = d + -1
	y = aY
k:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao != aZ {
		goto b
	}
	if ao == 0 {
		goto d
	}
	ap = 4
	if x != 0 {
		w = w + ap
		x = x + -1
		y = y + ap
		goto k
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if z == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z+d<<2+-4)))
	if -1 < a0 {
		goto c
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if A == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A+d<<2+-4)))
	if -1 < a1 {
		goto c
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ar = d << 2
	a2 = *(*int32)(unsafe.Add(a, uint32(aq+ar+-4)))
	if a2 != f {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as+ar+-4)))
	if a3 == f {
		aw = z
		ax = f
		ay = d
		az = aq
		o = 0
		aA = A
		aB = as
		goto n
	}
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+d<<2+-4)))
	at = Fn2579(m, f*a5)
	a = m.M
	if at == 0 {
		goto o
	}
	au = 36
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+au)))
	av = 32
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+av)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+au)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+av)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aw = a8
	ax = ba
	ay = bb
	az = a9
	o = at
	aA = a6
	aB = a7
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn2192(m, bc, ay, ax, bd, az, aw, be, aB, aA, o)
	a = m.M
	if o == 0 {
		goto p
	}
	Fn2582(m, o)
	a = m.M
p:
	B = 0
e:
	Fn2582(m, c)
	a = m.M
	aC = B
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q < 2 {
		goto a
	}
	L = q + -1
	N = 3
	O = L & N
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(q+-2) < uint32(N) {
		Z = g
		aa = 1
		goto q
	}
	Q = 0
	R = g
	k = Q
	r = Q
r:
	l = c + k
	s = 4
	n = P + k
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	S = aN * R
	*(*int32)(unsafe.Add(a, uint32(l+s))) = S
	T = 8
	aO = *(*int32)(unsafe.Add(a, uint32(n+s)))
	U = aO * S
	*(*int32)(unsafe.Add(a, uint32(l+T))) = U
	V = 12
	aP = *(*int32)(unsafe.Add(a, uint32(n+T)))
	W = aP * U
	*(*int32)(unsafe.Add(a, uint32(l+V))) = W
	X = 16
	aQ = *(*int32)(unsafe.Add(a, uint32(n+V)))
	t = aQ * W
	*(*int32)(unsafe.Add(a, uint32(l+X))) = t
	Y = r + s
	if L&-4 != Y {
		R = t
		k = k + X
		r = Y
		goto r
	}
	if O == 0 {
		goto a
	}
	Z = t
	aa = r + 5
q:
	ab = aa << 2
	ac = Z
	u = c + ab
	ad = O
	v = ab + P + -4
s:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = aR * ac
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	af = 4
	ag = ad + -1
	if ag != 0 {
		ac = ae
		u = u + af
		ad = ag
		v = v + af
		goto s
	}
	goto a
o:
	bg = Fn4493(m)
	a = m.M
	B = -1
	goto e
b:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bf, 16818274)
	a = m.M
	B = -1
	goto e
}
func Fn2189(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, f, D, E, F, k, d, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, g, U, e, l, V, W, X, Y, Z, aa, n, o int32
	var h, p, q, ab, ac, r, s, b, t, ad, u, ae, af, ag, ah, ai int32
	var aj, ak, al, i, v, w, x, y, z, j, A, am, B, an, c int32
	_, _, _ = E, I, aa
	C = m.G0
	f = C - 16
	m.G0 = f
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D == 19617476 {
		goto f
	}
	E = 0
	F = m.G0
	k = 16
	d = F - k
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937371
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3650
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = Fn4459(m, G, H, 16855515, d)
	a = m.M
	m.G0 = d + k
	c = 0
a:
	m.G0 = f + 16
	return c
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if J&1 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+8))))
	if L&1 == 0 {
		goto h
	}
g:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, O, 16795957)
	a = m.M
	c = N
	goto a
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch P {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4467(m, T, 16925710)
	a = m.M
	c = S
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = g + base.B2i32(U == 64)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == 0 {
		goto b
	}
	if l != 90 {
		goto k
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if V == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if W != 0 {
		goto b
	}
c:
	n = 19616736
	o = 0
	h = *(*int32)(unsafe.Add(a, _consts[35]))
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	if h&4 == o {
		s = p
		goto l
	}
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	ab = *(*int32)(unsafe.Add(a, uint32(q+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = ab + ac
	s = p + r<<2 + (r+3)&-4 + 4
l:
	b = Fn4589(m, s, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != o))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = n
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = t + 1
m:
	Fn2386(m, b)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ad&4 == 0 {
		goto d
	}
	Fn2054(m, b, n)
	a = m.M
d:
	if b != 0 {
		goto n
	}
	c = 0
	goto a
i:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, R, 16779039)
	a = m.M
	c = Q
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[34]))
	aa = Fn4454(m, Z, 16834027, f)
	a = m.M
	c = Y
	goto a
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if X == 0 {
		goto c
	}
	goto b
n:
	u = 20
	*(*int32)(unsafe.Add(a, uint32(b+u))) = e
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+u))))
	if ae&1 != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+8))))
	if ag&1 == 0 {
		goto p
	}
o:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ah, 16795957)
	a = m.M
	i = -1
e:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
q:
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	A = b + -4
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | am&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	B = w + 3824
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	c = b
	goto a
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, aj, 16874523)
		a = m.M
		i = -1
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	i = al
	goto e
}
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bS, D, aE, aF, bT, T, aG, bU, bV, bW, bX, bY, bZ, b0, U, d int32
	var V, b1, W, X, Y, b2, Z, aH, E, i, b3, aI, aa, j, aJ, aK int32
	var aL, b4, F, G, ab, b5, aM, b6, aN, b7, aO, b8, b9, H, I, aP int32
	var ca, cb, aQ, aR, ac, aS, aT, aU, aV, aW, b, k, cc, cd, aX, ce int32
	var cf, cg, aY, o, ch, ci, cj, ck, aZ, cl, cm, s, ad, a0, a1, a2 int32
	var a3, a4, J, c, K, a5, p, ae, a6, cn, co, cp, t, a7, cq, e int32
	var l, a8, a9, ba, bb, L, cr, u, v, bc, bd, be, bf, bg, af, ag int32
	var w, bh, ah, bi, ai, bj, aj, bk, f, bl, bm, ak, al, cs, h, bn int32
	var ct, bo, am, bp, n, bq, br, bs, bt, N, cu, x, y, bu, bv, bw int32
	var bx, by, an, ao, z, bz, ap, aq, bA, bB, ar, g, bC, bD, A, as int32
	var at, bE, bF, au, cv, bG, cw, cx, bH, bI, cy, cz, av, aw, ax, cA int32
	var cB, ay, cC, B, O, bJ, C, az, bK, bL, P, aA, aB, bM, q, Q int32
	var aC, cD, bN, cE, cF, cG, bO, bP, cH, bQ, cI, cJ, r int32
	var cK, aD, cL, R, S, bR, cM int64
	_, _, _, _, _ = bT, bX, bY, bZ, b3
	bS = m.G0
	D = bS - 16
	m.G0 = D
	if l0 == 0 {
		goto q
	}
	if l0 != 17089216 {
		d = l0
		goto r
	}
q:
	aE = 0
	Fn2492(m)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, _consts[39]))
	if aF == 1 {
		goto f
	}
	if aF == 19624704 {
		goto f
	}
	Fn2450(m, 19927864)
	a = m.M
	bT = 0
	T = *(*int32)(unsafe.Add(a, _consts[39]))
	if T != 0 {
		goto s
	}
	aG = 19624704
t:
	*(*int32)(unsafe.Add(a, _consts[39])) = aG
	if T != 0 {
		goto u
	}
	Fn2493(m)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(bU) < 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 1
u:
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = bV
f:
	bW = Fn2494(m)
	a = m.M
	if bW != 0 {
		goto v
	}
	bX = 0
	cK = *(*int64)(unsafe.Add(a, _consts[41]))
	aD = cK + 1
	*(*int64)(unsafe.Add(a, _consts[41])) = aD
	cL = *(*int64)(unsafe.Add(a, _consts[42]))
	R = cL
w:
	if aD <= R {
		goto x
	}
	bY = 0
	S = *(*int64)(unsafe.Add(a, _consts[42]))
	if S == R {
		goto y
	}
	bR = S
z:
	*(*int64)(unsafe.Add(a, _consts[42])) = bR
	if S != R {
		R = S
		goto w
	}
x:
	bZ = 0
	cM = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = cM + 1
	b0 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = b0 + 1
v:
	U = *(*int32)(unsafe.Add(a, _consts[45]))
	if U == 0 {
		r = aE
		goto a
	}
	if U == 17089216 {
		r = aE
		goto a
	}
	d = U
r:
	V = d + 180
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W < 100 {
		goto j
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	Y = d + 184
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2 + W
	Fn2440(m, d, X)
	a = m.M
	Z = d + 4
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aH == X {
		goto k
	}
	E = aH
A:
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	b3 = base.B2i32(i == E)
	if i == E {
		goto B
	}
	aI = i
C:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI
	if i == E {
		goto D
	}
	if i != 0 {
		E = i
		goto A
	}
D:
	if i == 0 {
		goto k
	}
	aa = d + 4
	j = i
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = (j + -1) & -4194304
	aL = aK + int32(uint32(j-aK)>>15)*60
	b4 = *(*int32)(unsafe.Add(a, uint32(aL+128)))
	F = aL - b4
	G = F + 124
	ab = 0
	b5 = Fn2435(m, G, ab, ab)
	a = m.M
	if b5 == ab {
		goto F
	}
	Fn2436(m, G, 0)
	a = m.M
	aM = F + 144
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	*(*int32)(unsafe.Add(a, uint32(aM))) = j
	aN = F + 148
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	aO = b7 + -1
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(aO)
	if aO&65535 != 0 {
		goto G
	}
	Fn2432(m, G)
	a = m.M
g:
	if aJ != 0 {
		j = aJ
		goto E
	}
k:
	ca = *(*int32)(unsafe.Add(a, _consts[46]))
	if ca != 0 {
		goto H
	}
	Fn2428(m, 19627120)
	a = m.M
H:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, _consts[47]))
	aR = 1
	if aR < aQ {
		goto I
	}
	ac = aR
J:
	aS = 1000000
	if ac < aS {
		goto K
	}
	aT = aS
L:
	if cb < aT {
		goto j
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(d+184))) = aU
	Fn2442(m, d, aU)
	a = m.M
j:
	aV = Fn2443(m, d, l1, l3)
	a = m.M
	if aV != 0 {
		b = aV
		goto l
	}
	Fn2442(m, d, 1)
	a = m.M
	aW = Fn2443(m, d, l1, l3)
	a = m.M
	if aW != 0 {
		b = aW
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = l1
	Fn2427(m, 48, 17037442, D)
	a = m.M
	r = 0
a:
	m.G0 = D + 16
	return r
s:
	aG = T
	goto t
y:
	bR = aD
	goto z
B:
	aI = 0
	goto C
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	H = b9
M:
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	I = *(*int32)(unsafe.Add(a, uint32(aa)))
	if I == H {
		goto N
	}
	aP = I
O:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP
	if I != H {
		H = I
		goto M
	}
	goto g
G:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(F+138))))
	if b8&1 == 0 {
		goto g
	}
	Fn2433(m, G)
	a = m.M
	goto g
N:
	aP = j
	goto O
I:
	ac = aQ
	goto J
K:
	aT = ac
	goto L
l:
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if k != 0 {
		goto P
	}
	cc = Fn2438(m, d, l1, l2, 0, l4)
	a = m.M
	o = cc
c:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if ch != ci {
		r = o
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if cj&1 != 0 {
		r = o
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aZ = 73
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if cl&4 != 0 {
		J = aZ
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+32)))
	s = cm + 3
	ad = int32(uint32(s) >> 2)
	if 19 < uint32(s) {
		goto Q
	}
	a0 = 1
	if 7 < uint32(s) {
		goto R
	}
	a1 = a0
S:
	J = a1
h:
	c = *(*int32)(unsafe.Add(a, uint32(b+44)))
	K = ck + J*12
	a5 = K + 712
	p = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if ae == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae+48))) = p
T:
	if p == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(p+52))) = ae
U:
	a6 = K + 716
	cn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if b != cn {
		goto V
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = co
V:
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b != cp {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = p
	t = *(*int32)(unsafe.Add(a, uint32(K+720)))
	if 512 < uint32(t) {
		goto b
	}
	a7 = t + 3
	cq = *(*int32)(unsafe.Add(a, uint32(c+a7&-4+196)))
	if p != 0 {
		goto W
	}
	e = 17089152
X:
	if cq == e {
		goto b
	}
	l = int32(uint32(a7) >> 2)
	if uint32(t) < 5 {
		w = 0
		goto Y
	}
	if 16 < uint32(t) {
		goto Z
	}
	bb = (l + 1) & 14
aa:
	L = K + 700
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(L+8)))
	u = cr + 3
	v = int32(uint32(u) >> 2)
	if 19 < uint32(u) {
		goto ac
	}
	bc = 1
	if 7 < uint32(u) {
		goto ad
	}
	bd = bc
ae:
	af = bd
m:
	if uint32(L) <= uint32(c+712) {
		goto af
	}
	if bb == af {
		L = L + -12
		goto ab
	}
af:
	if uint32(v) < uint32(l) {
		goto ag
	}
	ag = l
ah:
	if uint32(l) < uint32(ag) {
		goto b
	}
	w = ag
Y:
	bh = l - w
	ah = (bh + 1) & 7
	if ah == 0 {
		aj = w
		goto ai
	}
	bi = ah
	ai = w<<2 + c + 196
aj:
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	bj = bi + -1
	if bj != 0 {
		bi = bj
		ai = ai + 4
		goto aj
	}
	aj = w + ah
ai:
	if uint32(bh) < 7 {
		goto b
	}
	bk = l - aj + 1
	f = c + aj<<2
ak:
	*(*int32)(unsafe.Add(a, uint32(f+224))) = e
	*(*int32)(unsafe.Add(a, uint32(f+220))) = e
	*(*int32)(unsafe.Add(a, uint32(f+216))) = e
	*(*int32)(unsafe.Add(a, uint32(f+212))) = e
	*(*int32)(unsafe.Add(a, uint32(f+208))) = e
	*(*int32)(unsafe.Add(a, uint32(f+204))) = e
	*(*int32)(unsafe.Add(a, uint32(f+200))) = e
	*(*int32)(unsafe.Add(a, uint32(f+196))) = e
	bl = bk + -8
	if bl != 0 {
		bk = bl
		f = f + 32
		goto ak
	}
b:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	ak = c + 1604
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = al
	if al == bm {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b
	*(*int32)(unsafe.Add(a, uint32(al+48))) = b
	cs = *(*int32)(unsafe.Add(a, uint32(c+1608)))
	A = cs
d:
	as = base.B2i32(A == 32776)
	at = b + 14
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if as == bE&1 {
		av = at
		aw = as
		ax = bE
		goto n
	}
	bF = at
	au = as
am:
	cv = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bG = cv + 176
	cw = *(*int32)(unsafe.Add(a, uint32(b+32)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	bH = cw * cx
	if au != 0 {
		goto an
	}
	bI = 0 - bH
ao:
	cy = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	av = bF
	aw = au
	ax = cz
n:
	cA = ax&254 | aw
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(cB) < 4 {
		goto e
	}
	ay = b + 40
	cC = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = cC
ap:
	O = *(*int32)(unsafe.Add(a, uint32(ay)))
	if O == B {
		goto aq
	}
	bJ = O
ar:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ
	if O != B {
		B = O
		goto ap
	}
	C = B & -4
	if C == 0 {
		goto e
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	bK = 1
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if bL != 0 {
		goto as
	}
	q = bK
	Q = C
i:
	if uint32(q) <= uint32(az) {
		goto at
	}
	Fn2427(m, 21, 17037722, 0)
	a = m.M
e:
	bO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if bO == 0 {
		goto o
	}
	bP = b + 16
	cH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if cH == 0 {
		goto au
	}
o:
	r = o
	goto a
P:
	if l4 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
av:
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cd
	aX = b + 24
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	cf = ce + 1
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(cf)
	if l2 == 0 {
		o = k
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if cg&1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		o = k
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if aY == 0 {
		o = k
		goto c
	}
	base.MemoryFill(m, k, int32(0), aY)
	o = k
	goto c
Q:
	if 32771 < uint32(s) {
		J = aZ
		goto h
	}
	if uint32(s) < 68 {
		goto aw
	}
	a2 = ad
ax:
	a3 = a2 + -1
	a4 = base.I32_clz(a3)
	J = int32(uint32(a3)>>(uint(29-a4)%32))&3 - a4<<2 + 121
	goto h
R:
	a1 = (ad + a0) & 14
	goto S
aw:
	a2 = (ad + 3) & 60
	goto ax
W:
	e = p
	goto X
Z:
	if uint32(t) < 65 {
		goto ay
	}
	a8 = l
az:
	a9 = a8 + -1
	ba = base.I32_clz(a9)
	bb = int32(uint32(a9)>>(uint(29-ba)%32))&3 - ba<<2 + 121
	goto aa
ay:
	a8 = (l + 3) & 60
	goto az
ac:
	if uint32(u) <= 32771 {
		goto aA
	}
	af = 73
	goto m
ad:
	bd = (v + bc) & 14
	goto ae
aA:
	if uint32(u) < 68 {
		goto aB
	}
	be = v
aC:
	bf = be + -1
	bg = base.I32_clz(bf)
	af = int32(uint32(bf)>>(uint(29-bg)%32))&3 - bg<<2 + 121
	goto m
aB:
	be = (v + 3) & 60
	goto aC
ag:
	ag = v + 1
	goto ah
al:
	*(*int32)(unsafe.Add(a, uint32(c+1600))) = b
	*(*int32)(unsafe.Add(a, uint32(ak))) = b
	h = *(*int32)(unsafe.Add(a, uint32(c+1608)))
	if 512 < uint32(h) {
		A = h
		goto d
	}
	bn = h + 3
	ct = *(*int32)(unsafe.Add(a, uint32(c+bn&-4+196)))
	if ct != b {
		goto aD
	}
	bo = 0
	am = b + 14
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bp&1 != 0 {
		bF = am
		au = bo
		goto am
	}
	av = am
	aw = bo
	ax = bp
	goto n
aD:
	n = int32(uint32(bn) >> 2)
	if uint32(h) < 5 {
		z = 0
		goto aE
	}
	if 16 < uint32(h) {
		goto aF
	}
	bt = (n + 1) & 14
aG:
	N = c + 1588
aH:
	cu = *(*int32)(unsafe.Add(a, uint32(N+8)))
	x = cu + 3
	y = int32(uint32(x) >> 2)
	if 19 < uint32(x) {
		goto aI
	}
	bu = 1
	if 7 < uint32(x) {
		goto aJ
	}
	bv = bu
aK:
	an = bv
p:
	if uint32(N) <= uint32(c+712) {
		goto aL
	}
	if bt == an {
		N = N + -12
		goto aH
	}
aL:
	if uint32(y) < uint32(n) {
		goto aM
	}
	ao = n
aN:
	if uint32(n) < uint32(ao) {
		A = h
		goto d
	}
	z = ao
aE:
	bz = n - z
	ap = (bz + 1) & 7
	if ap == 0 {
		ar = z
		goto aO
	}
	aq = z<<2 + c + 196
	bA = ap
aP:
	*(*int32)(unsafe.Add(a, uint32(aq))) = b
	bB = bA + -1
	if bB != 0 {
		aq = aq + 4
		bA = bB
		goto aP
	}
	ar = z + ap
aO:
	if uint32(bz) < 7 {
		A = h
		goto d
	}
	g = c + ar<<2
	bC = n - ar + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(g+224))) = b
	*(*int32)(unsafe.Add(a, uint32(g+220))) = b
	*(*int32)(unsafe.Add(a, uint32(g+216))) = b
	*(*int32)(unsafe.Add(a, uint32(g+212))) = b
	*(*int32)(unsafe.Add(a, uint32(g+208))) = b
	*(*int32)(unsafe.Add(a, uint32(g+204))) = b
	*(*int32)(unsafe.Add(a, uint32(g+200))) = b
	*(*int32)(unsafe.Add(a, uint32(g+196))) = b
	bD = bC + -8
	if bD != 0 {
		g = g + 32
		bC = bD
		goto aQ
	}
	A = h
	goto d
aF:
	if uint32(h) < 65 {
		goto aR
	}
	bq = n
aS:
	br = bq + -1
	bs = base.I32_clz(br)
	bt = int32(uint32(br)>>(uint(29-bs)%32))&3 - bs<<2 + 121
	goto aG
aR:
	bq = (n + 3) & 60
	goto aS
aI:
	if uint32(x) <= 32771 {
		goto aT
	}
	an = 73
	goto p
aJ:
	bv = (y + bu) & 14
	goto aK
aT:
	if uint32(x) < 68 {
		goto aU
	}
	bw = y
aV:
	bx = bw + -1
	by = base.I32_clz(bx)
	an = int32(uint32(bx)>>(uint(29-by)%32))&3 - by<<2 + 121
	goto p
aU:
	bw = (y + 3) & 60
	goto aV
aM:
	ao = y + 1
	goto aN
an:
	bI = bH
	goto ao
aq:
	bJ = B & 3
	goto ar
as:
	if az == 0 {
		q = bK
		Q = C
		goto i
	}
	P = bL
	aA = 1
aW:
	aB = aA + 1
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if bM == 0 {
		q = aB
		Q = P
		goto i
	}
	if uint32(aA) < uint32(az) {
		P = bM
		aA = aB
		goto aW
	}
	q = aB
	Q = P
	goto i
at:
	aC = b + 24
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if !(uint32(q) <= uint32(cD)) {
		Fn2427(m, 21, 17032978, 0)
		a = m.M
		goto e
	}
	bN = b + 20
	cE = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	*(*int32)(unsafe.Add(a, uint32(bN))) = C
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	cG = cF - q
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(cG)
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO
	bQ = b + 15
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	cJ = cI & 254
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(cJ)
	goto o
}
func Fn2490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, l, bZ, c, t, Y, n, o, u, v, Z, p, b0, w, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aa, ab int32
	var ac, ad, ae, af, ag, ah, x, y, z, A, ai, aj, ak, al, am, an int32
	var e, ao, ap, f, aq, ar, as, at, au, av, aw, g, ax, ay, h, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, B, C, D, aR, aS, aT, aU, aV, aW, aX, aY, E, F, G, aZ int32
	var a0, a1, a2, a3, a4, a5, H, I, J, a6, a7, a8, a9, ba, bb, K int32
	var L, N, bc, bd, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var be, bf, bg, bh, bi, bj, ct, bk, bl, bm, bn, bo, bp, cu, bq, cv int32
	var O, br, P, Q, cw, bs, bt, bu, b, R, cx, bv, bw, cy, bx, by int32
	var d, bz, cz, bA, k, bB, bC, S, cA, bD, bE, cB, cC, cD, cE, j int32
	var cF, bF, cG, bG, cH, cI, i, bH, bI, T, U, bJ, bK, cJ, cK, bL int32
	var bM, V, bN, cL, bO, bP, cM, bQ, bR, bS, cN, cO, bT, bU, bV, bW int32
	var cP, bX, cQ, cR int32
	var cS, W, cT, q, r, bY, cU, X, cV int64
	_, _, _ = cH, cJ, cK
	s = l1
	l = 0
	bZ = m.G0
	c = bZ - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	t = *(*int32)(unsafe.Add(a, uint32(l2+452)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	n = *(*int32)(unsafe.Add(a, uint32(t+4)))
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	if l0 == l {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u == 0 {
		goto k
	}
	if u < 1 {
		goto l
	}
	v = u + -1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	P = v + 1
	Q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	if s == 0 {
		bt = 1024
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2+452)))
	bs = *(*int32)(unsafe.Add(a, uint32(cw)))
	if bs < 1 {
		goto f
	}
	bt = bs
n:
	bu = bt + 1
o:
	b = Fn2449(m, c+8)
	a = m.M
	if b == 0 {
		goto p
	}
	R = b + 124
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	bv = 60
	bw = R + cx*bv
	cy = *(*int32)(unsafe.Add(a, uint32(b+116)))
	bx = R + cy*bv
	if uint32(bx) <= uint32(bw) {
		goto q
	}
	by = b + 80
	d = bw
r:
	bz = d + 32
	cz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cz == 0 {
		goto s
	}
	Fn2436(m, d, 0)
	a = m.M
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	if bA != 0 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2+456)))
	bB = k + 120
	if uint32(bB) < 19620544 {
		goto g
	}
	if 19624704 <= uint32(bB) {
		goto g
	}
	bC = k + 136
	cS = *(*int64)(unsafe.Add(a, uint32(bC)))
	W = cS + -1
	*(*int64)(unsafe.Add(a, uint32(bC))) = W
	S = k + 128
	cT = *(*int64)(unsafe.Add(a, uint32(S)))
	q = cT
u:
	if W <= q {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(S)))
	cA = base.B2i32(r == q)
	if r == q {
		goto v
	}
	bY = r
w:
	*(*int64)(unsafe.Add(a, uint32(S))) = bY
	if cA == 0 {
		q = r
		goto u
	}
c:
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + -1
	cC = Fn2486(m, d, l2)
	a = m.M
	j = cC
a:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = j + cF*60
	if uint32(bF) < uint32(bx) {
		d = bF
		goto r
	}
q:
	cG = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if cG != 0 {
		goto x
	}
	bG = 0
	cH = Fn2520(m, b, l0, bG, bG, l2)
	a = m.M
d:
	bX = bu + -1
	if 1 < uint32(bX) {
		bu = bX
		goto o
	}
p:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if cQ != 1 {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cR+12))) = 0
f:
	m.G0 = c + 32
	return
b:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	P = br
	Q = n
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	P = O + o
	Q = n
	goto e
k:
	if uint32(Y) <= uint32(n) {
		goto b
	}
	if o == 0 {
		goto b
	}
	Z = l0 + 28
	p = l0 + 156
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	w = b0
y:
	if 0 < w {
		bm = w
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	cg = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = b1
	ab = b2
	ac = b3
	ad = b4
	ae = b5
	af = b6
	ag = b7
	ah = b8
	x = b9
	y = ca
	z = cb
	A = cc
	ai = cd
	aj = ce
	ak = cf
	al = cg
	am = -2
A:
	an = ai + x
	e = 16
	ao = base.I32_rotl(aa^an, e)
	ap = ao + ae
	f = 12
	aq = base.I32_rotl(ap^x, f)
	ar = aq + an
	as = al + A
	at = base.I32_rotl(ad^as, e)
	au = at + ah
	av = base.I32_rotl(au^A, f)
	aw = av + as
	g = 8
	ax = base.I32_rotl(aw^at, g)
	ay = ax + au
	h = 7
	az = base.I32_rotl(ay^av, h)
	aA = ar + az
	aB = aj + y
	aC = base.I32_rotl(ab^aB, e)
	aD = aC + af
	aE = base.I32_rotl(aD^y, f)
	aF = aE + aB
	aG = base.I32_rotl(aF^aC, g)
	aH = base.I32_rotl(aA^aG, e)
	aI = ak + z
	aJ = base.I32_rotl(ac^aI, e)
	aK = aJ + ag
	aL = base.I32_rotl(aK^z, f)
	aM = aL + aI
	aN = base.I32_rotl(aM^aJ, g)
	aO = aN + aK
	aP = aH + aO
	aQ = base.I32_rotl(aP^az, f)
	B = aQ + aA
	C = base.I32_rotl(B^aH, g)
	D = C + aP
	aR = base.I32_rotl(D^aQ, h)
	aS = base.I32_rotl(ar^ao, g)
	aT = aS + ap
	aU = base.I32_rotl(aT^aq, h)
	aV = aU + aF
	aW = base.I32_rotl(aV^aN, e)
	aX = aW + ay
	aY = base.I32_rotl(aX^aU, f)
	E = aY + aV
	F = base.I32_rotl(E^aW, g)
	G = F + aX
	aZ = base.I32_rotl(G^aY, h)
	a0 = aG + aD
	a1 = base.I32_rotl(a0^aE, h)
	a2 = a1 + aM
	a3 = base.I32_rotl(a2^ax, e)
	a4 = aT + a3
	a5 = base.I32_rotl(a4^a1, f)
	H = a5 + a2
	I = base.I32_rotl(H^a3, g)
	J = I + a4
	a6 = base.I32_rotl(J^a5, h)
	a7 = base.I32_rotl(aO^aL, h)
	a8 = a7 + aw
	a9 = base.I32_rotl(aS^a8, e)
	ba = a9 + a0
	bb = base.I32_rotl(ba^a7, f)
	K = bb + a8
	L = base.I32_rotl(K^a9, g)
	N = L + ba
	bc = base.I32_rotl(N^bb, h)
	bd = am + 2
	if uint32(bd) < 18 {
		aa = L
		ab = C
		ac = F
		ad = I
		ae = J
		af = N
		ag = D
		ah = G
		x = aZ
		y = a6
		z = bc
		A = aR
		ai = B
		aj = E
		ak = H
		al = K
		am = bd
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = ch + K
	ci = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = ci + H
	cj = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = cj + E
	ck = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = ck + B
	cl = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = cl + aR
	cm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = cm + bc
	cn = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = cn + a6
	co = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = co + aZ
	cp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = cp + G
	cq = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = cq + D
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
	cr = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	*(*int32)(unsafe.Add(a, uint32(l0+132))) = cr + N
	cs = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = cs + J
	be = l0 + 76
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
	*(*int32)(unsafe.Add(a, uint32(l0+140))) = bf + I
	bh = l0 + 80
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = bi + F
	bj = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = bj + C
	ct = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = ct + L
	if bg != 0 {
		goto i
	}
	bk = bi + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bk
	if bk != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = bj + 1
i:
	bl = 16
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	bm = bl
z:
	bn = l0 + 92 + (16-bm)<<2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bo == bp {
		w = bq
		goto y
	}
	cv = base.I32_rem_u_s(bo, o)
	O = cv
	goto h
j:
	if uint32(Y) <= uint32(n) {
		goto b
	}
	if o != 0 {
		O = l
		goto h
	}
	goto b
l:
	v = 132
	goto m
s:
	j = d
	goto a
t:
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cD != 0 {
		j = d
		goto a
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(d+12))))
	if uint32(cE) <= uint32(bA) {
		goto B
	}
	j = d
	goto a
g:
	bD = k + 136
	cU = *(*int64)(unsafe.Add(a, uint32(bD)))
	X = cU + -1
	*(*int64)(unsafe.Add(a, uint32(bD))) = X
	bE = k + 128
	cV = *(*int64)(unsafe.Add(a, uint32(bE)))
	if X <= cV {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(bE))) = X
	goto c
v:
	bY = W
	goto w
B:
	j = d
	goto a
x:
	Fn2489(m, b, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+120))) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if cI == 6 {
		goto C
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bH = i + 8
	bI = 10000
	T = 0
D:
	U = *(*int32)(unsafe.Add(a, uint32(bH)))
	if U != 0 {
		goto E
	}
	bJ = 1
F:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ
	if U == 0 {
		goto G
	}
	bK = T + -1
	if uint32(T) < 2 {
		goto H
	}
	cJ = Fn9168(m)
	a = m.M
I:
	if uint32(bK) < 100 {
		goto J
	}
	bL = 100
K:
	bM = bI + -1
	if bM != 0 {
		bI = bM
		T = bL
		goto D
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
G:
	V = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if V == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V+96))) = b
M:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = V
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bN
	*(*int32)(unsafe.Add(a, uint32(i+20))) = b
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bN
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL + bO
	bP = i + 4
	cM = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = cM + bO
	goto d
C:
	bQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bR < 1 {
		goto N
	}
	bS = bR + -1
O:
	cN = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[49])))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+100)))
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	bU = cO + int32(uint32(bT)>>3)&536870908
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = int32(1) << (uint(bT) % 32)
	*(*int32)(unsafe.Add(a, uint32(bU))) = int32(int64(bV) | int64(bW))
	if bV&bW != 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cP + 1
	goto d
E:
	bJ = U
	goto F
H:
	cK = Fn9187(m, 0)
	a = m.M
	goto I
J:
	bL = bK
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b
	goto M
N:
	bS = 132
	goto O
}
func Fn2497(m *base.Module, l0 int32) {
	a := m.M
	var aw, v, Y, d, Z, aa, e, f, w, i, x, ax, y, j, z, ay int32
	var A, k, B, az, C, l, D, aA, E, n, o, ab, p, F, aB, ac int32
	var G, H, aC, ad, I, J, aD, ae, K, L, aE, af, N, O, ag, b int32
	var c, P, ah, ai, Q, aF, aj, g, aG, ak, q, al, r, R, aH, am int32
	var an, s, S, aI, ao, ap, t, T, aJ, aq, ar, u, U, aK, as, V int32
	var at, aL, aM, W, aN, h, au, aO, av, X int32
	_, _, _, _, _, _ = ax, ay, az, aA, aG, aN
	if l0 == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if aw == 0 {
		goto c
	}
	v = 0
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+712+v*12)))
	if Y == 0 {
		goto l
	}
	d = Y
m:
	Z = d + 48
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = 3
	f = 0
	w = d + 40
n:
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = i & 3
	if x != 1 {
		goto o
	}
	ax = Fn9168(m)
	a = m.M
	y = d + 40
p:
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = j & 3
	if z != 1 {
		goto q
	}
	ay = Fn9168(m)
	a = m.M
	A = d + 40
r:
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	B = k & 3
	if B != 1 {
		goto s
	}
	az = Fn9168(m)
	a = m.M
	C = d + 40
t:
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	D = l & 3
	if D != 1 {
		goto u
	}
	aA = Fn9168(m)
	a = m.M
	E = d + 40
v:
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	o = n & 3
	ab = 1
	p = base.B2i32(o != ab)
	if o == ab {
		b = p
		goto a
	}
	if e == o {
		b = p
		goto a
	}
	if f|base.B2i32(o != 3) == 0 {
		b = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aB = base.B2i32(F == n)
	if F == n {
		goto w
	}
	ac = F
x:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac
	if aB == 0 {
		goto v
	}
	b = p
a:
	if b != 0 {
		goto b
	}
	c = d + 40
	P = 0
y:
	ah = P + -1
	if uint32(P) < 2 {
		goto z
	}
	ai = Fn9226(m)
	a = m.M
	if ai != 0 {
		goto A
	}
d:
	if uint32(ah) < 10 {
		goto B
	}
	ak = 10
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	switch q&3 + -1 {
	case 0:
		goto C
	default:
	case 2:
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == q {
		goto D
	}
	at = V
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if V != q {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(d+24))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = aM + 20
	aN = Fn2486(m, d, W)
	a = m.M
	h = (d + -1) & -4194304
	au = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if au != 0 {
		goto F
	}
	Fn2487(m, h, W)
	a = m.M
f:
	if aa != 0 {
		d = aa
		goto m
	}
l:
	av = v + 1
	if av != 75 {
		v = av
		goto k
	}
c:
	X = 0
	base.MemoryFill(m, l0+196, X, int32(516))
	base.MemoryCopy(m, l0+712, int32(17089928), int32(900))
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = X
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = X
	return
G:
	b = N
	goto a
o:
	N = 1
	if e == x {
		b = N
		goto a
	}
	if f|base.B2i32(x != 3) == 0 {
		b = N
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O == i {
		goto H
	}
	ag = O
I:
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if O != i {
		goto n
	}
	goto G
q:
	K = 1
	if e == z {
		b = K
		goto a
	}
	if f|base.B2i32(z != 3) == 0 {
		b = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	aE = base.B2i32(L == j)
	if L == j {
		goto J
	}
	af = L
K:
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	if aE == 0 {
		goto p
	}
	b = K
	goto a
s:
	I = 1
	if e == B {
		b = I
		goto a
	}
	if f|base.B2i32(B != 3) == 0 {
		b = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	aD = base.B2i32(J == k)
	if J == k {
		goto L
	}
	ae = J
M:
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if aD == 0 {
		goto r
	}
	b = I
	goto a
u:
	G = 1
	if e == D {
		b = G
		goto a
	}
	if f|base.B2i32(D != 3) == 0 {
		b = G
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = base.B2i32(H == l)
	if H == l {
		goto N
	}
	ad = H
O:
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	if aC == 0 {
		goto t
	}
	b = G
	goto a
w:
	ac = n&-4 | e
	goto x
N:
	ad = l&-4 | e
	goto O
L:
	ae = k&-4 | e
	goto M
J:
	af = j&-4 | e
	goto K
H:
	ag = i&-4 | e
	goto I
z:
	Q = 0
	aF = m.G0
	aj = 16
	g = aF - aj
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(Q)
	aG = Fn9178(m, 19551288, Q, g, Q)
	a = m.M
	m.G0 = g + aj
	goto d
A:
	*(*int32)(unsafe.Add(a, _consts[50])) = ai
	goto d
B:
	ak = ah
	goto e
C:
	al = Fn9226(m)
	a = m.M
	if al != 0 {
		goto P
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	switch r&3 + -1 {
	case 0:
		goto Q
	default:
	case 2:
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(R == r)
	if R == r {
		goto R
	}
	am = R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if aH == 0 {
		goto g
	}
	goto b
P:
	*(*int32)(unsafe.Add(a, _consts[50])) = al
	goto g
Q:
	an = Fn9226(m)
	a = m.M
	if an != 0 {
		goto T
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	switch s&3 + -1 {
	case 0:
		goto U
	default:
	case 2:
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = base.B2i32(S == s)
	if S == s {
		goto V
	}
	ao = S
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if aI == 0 {
		goto h
	}
	goto b
R:
	am = r | 3
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[50])) = an
	goto h
U:
	ap = Fn9226(m)
	a = m.M
	if ap != 0 {
		goto X
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	switch t&3 + -1 {
	case 0:
		goto Y
	default:
	case 2:
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = base.B2i32(T == t)
	if T == t {
		goto Z
	}
	aq = T
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aJ == 0 {
		goto i
	}
	goto b
V:
	ao = s | 3
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[50])) = ap
	goto i
Y:
	ar = Fn9226(m)
	a = m.M
	if ar != 0 {
		goto ab
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	switch u&3 + -1 {
	case 0:
		P = ak
		goto y
	default:
	case 2:
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = base.B2i32(U == u)
	if U == u {
		goto ac
	}
	as = U
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if aK == 0 {
		goto j
	}
	goto b
Z:
	aq = t | 3
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[50])) = ar
	goto j
ac:
	as = u | 3
	goto ad
D:
	at = q | 3
	goto E
F:
	aO = *(*int32)(unsafe.Add(a, uint32(h+80)))
	if au == aO {
		Fn2488(m, h, W)
		a = m.M
		goto f
	}
	Fn2489(m, h, 0)
	a = m.M
	goto f
}
func Fn2665(m *base.Module, l0 int32) int32 {
	a := m.M
	var a9, b, E, Z, F, ba, aa, G, bb, u, H, bc, I, ab, bd, ac int32
	var be, o, J, ad, bf, ae, bg, af, ag, bh, g, ah, bi, bj, ai, h int32
	var bk, aj, p, bl, bm, K, bn, L, v, bo, ak, bp, bq, al, br, bs int32
	var i, am, bt, bu, an, ao, w, x, bv, bw, ap, c, aq, ar, as, bx int32
	var at, au, av, aw, ax, N, ay, by, az, bz, f, aA, aB, aC, O, P int32
	var Q, bA, R, S, q, aD, aE, bB, T, aF, bC, aG, e, aH, aI, U int32
	var r, y, V, W, bD, bE, aJ, s, z, bF, aK, aL, aM, aN, aO, j int32
	var aP, aQ, bG, aR, aS, aT, bH, aU, bI, A, d, aV, aW, aX, aY, bJ int32
	var aZ, bK, k, a0, bL, bM, a1, a2, bN, l, a3, bO, bP, a4, B, a5 int32
	var a6, n, bQ, a7, t, bR, bS, X, bT, Y, C, bU, a8, bV, D int32
	_, _ = bp, bV
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	E = Fn5319(m)
	a = m.M
	if E != 0 {
		goto n
	}
	J = 0
o:
	if J == 0 {
		goto p
	}
	ad = 0
	if J < ad {
		D = ad
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = 12
	bg = *(*int32)(unsafe.Add(a, uint32(bf+ae)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	af = 48
	ag = b + af
	bh = m.G0
	g = bh - af
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	ah = g + ae
	Fn3245(m, ah)
	a = m.M
	bi = Fn3325(m, ah, 17019260, ag)
	a = m.M
	if -1 < bi {
		goto q
	}
	Fn3249(m, g+12)
	a = m.M
	ai = 0
r:
	m.G0 = g + 48
	D = ai
g:
	m.G0 = b + 64
	return D
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != 0 {
		goto s
	}
	bk = Fn4477(m)
	a = m.M
	aj = Fn5319(m)
	a = m.M
	if aj == 0 {
		goto a
	}
	p = Fn1956(m, aj, 19698520)
	a = m.M
	if p == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if bm&2 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if K+-1 < 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p+12)))
	L = K<<2 + bn + -4
	v = K
t:
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if bo == l0 {
		goto u
	}
	ak = v + -1
	if ak < 1 {
		goto a
	}
	L = L + -4
	v = ak
	goto t
n:
	Z = Fn1956(m, E, 19698520)
	a = m.M
	if Z != 0 {
		u = Z
		goto v
	}
	F = -1
	ba = Fn4469(m)
	a = m.M
	if ba != 0 {
		o = F
		goto d
	}
	aa = 0
	G = Fn1692(m, aa)
	a = m.M
	if G == aa {
		o = F
		goto d
	}
	bb = Fn1960(m, E, 19698520, G)
	a = m.M
	if bb < 0 {
		o = F
		goto d
	}
	u = G
v:
	H = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if H+-1 < 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u+12)))
	I = H<<2 + bc + -4
	ab = H
x:
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if bd == l0 {
		o = 1
		goto d
	}
	ac = ab + -1
	if 1 <= ac {
		I = I + -4
		ab = ac
		goto x
	}
w:
	be = Fn1701(m, u, l0)
	a = m.M
	o = be >> 31
d:
	J = o
	goto o
q:
	bj = Fn3264(m, g+12)
	a = m.M
	ai = bj
	goto r
s:
	if -1 < h {
		goto y
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	f = 0
h:
	if f != 0 {
		goto z
	}
	n = 0
c:
	bQ = Fn4477(m)
	a = m.M
	a7 = Fn5319(m)
	a = m.M
	if a7 == 0 {
		goto b
	}
	t = Fn1956(m, a7, 19698520)
	a = m.M
	if t == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+87))))
	if bS&2 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if X+-1 < 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t+12)))
	Y = X<<2 + bT + -4
	C = X
A:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bU == l0 {
		goto B
	}
	a8 = C + -1
	if a8 < 1 {
		goto b
	}
	Y = Y + -4
	C = a8
	goto A
C:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = 12
	br = *(*int32)(unsafe.Add(a, uint32(bq+al)))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = m.G0
	i = bs - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	am = i + al
	Fn3245(m, am)
	a = m.M
	bt = Fn3325(m, am, 17019819, b)
	a = m.M
	if -1 < bt {
		goto D
	}
	Fn3249(m, i+12)
	a = m.M
	an = 0
E:
	m.G0 = i + 48
	D = an
	goto g
a:
	Fn4456(m, bk)
	a = m.M
	goto C
u:
	bp = Fn1707(m, p, v+-1, v, 0)
	a = m.M
	goto a
D:
	bu = Fn3264(m, i+12)
	a = m.M
	an = bu
	goto E
z:
	aA = 0
	aB = l0 + 16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC < aA {
		goto i
	}
	O = 0
	P = aA
	Q = aC
F:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	R = O
	S = bA + O<<3
G:
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		goto H
	}
	if q != 19635428 {
		goto I
	}
H:
	aD = R + 1
	if aD <= Q {
		R = aD
		S = S + 8
		goto G
	}
i:
	e = Fn2334(m, f)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	Fn2323(m, f)
	a = m.M
j:
	U = 0
	if e == U {
		n = U
		goto c
	}
	r = 1
	y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	V = y + -1
	if V < y {
		goto J
	}
	W = y
K:
	if -1 < W {
		goto L
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bE, 16906276)
	a = m.M
	d = bD
e:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
k:
	if d == 0 {
		n = U
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aX == 19634640 {
		goto M
	}
	aY = 12
	bJ = *(*int32)(unsafe.Add(a, uint32(aX+aY)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	aZ = b + 32
	bK = m.G0
	k = bK - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aZ
	a0 = k + aY
	Fn3245(m, a0)
	a = m.M
	bL = Fn3325(m, a0, 17003217, aZ)
	a = m.M
	if -1 < bL {
		goto N
	}
	Fn3249(m, k+12)
	a = m.M
	a1 = 0
O:
	m.G0 = k + 48
	B = a1
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		n = B
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		n = B
		goto c
	}
	Fn2323(m, d)
	a = m.M
	n = B
	goto c
y:
	ao = 0
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	if x == ao {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52]))) = bw + -1
	Fn2386(m, x)
	a = m.M
	c = x
R:
	if h != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
T:
	au = *(*int32)(unsafe.Add(a, _consts[19]))
	av = *(*int32)(unsafe.Add(a, uint32(au+3836)))
	aw = av + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = c + -8
	*(*int32)(unsafe.Add(a, uint32(ax))) = N
	ay = c + -4
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax | by&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	az = au + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	*(*int32)(unsafe.Add(a, uint32(aw))) = N
	f = c
	goto h
l:
	f = at
	goto h
Q:
	ap = Fn4588(m, 19608672)
	a = m.M
	if ap == 0 {
		at = ao
		goto l
	}
	c = ap
	goto R
S:
	aq = Fn2580(m, h, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aq
	if aq != 0 {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	bx = Fn4493(m)
	a = m.M
	at = bx
	goto l
I:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		T = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	T = bB
U:
	aF = 1
	bC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(bC+P<<2))) = q
	aG = R + aF
	if aG <= T {
		O = aG
		P = P + aF
		Q = T
		goto F
	}
	goto i
L:
	aJ = 19697544
	if V < r {
		A = aJ
		goto f
	}
	if y <= r {
		A = aJ
		goto f
	}
	s = W - r
	z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if z&64 == 0 {
		goto V
	}
	if z&32 == 0 {
		goto W
	}
	aK = e + 20
X:
	aL = aK + r
	if s != 1 {
		goto Y
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	aN = aM & 255
	if aM < 0 {
		goto Z
	}
	aO = aN*24 + 19724404
aa:
	d = aO
	goto e
J:
	W = V
	goto K
f:
	d = A
	goto e
V:
	aS = e + 28
	aT = int32(uint32(z)>>2) & 7
	if z&32 != 0 {
		aU = aS
		goto ab
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = bH
ab:
	bI = Fn3316(m, aT, aU+aT*r, s)
	a = m.M
	A = bI
	goto f
W:
	bF = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aK = bF
	goto X
Y:
	j = Fn3297(m, s, 127)
	a = m.M
	if j != 0 {
		goto ac
	}
	d = 0
	goto e
Z:
	aO = aN<<5 + 19723380
	goto aa
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if aP&32 == 0 {
		goto ad
	}
	if aP&64 != 0 {
		goto ae
	}
	aQ = 28
af:
	aR = j + aQ
ag:
	if s == 0 {
		A = j
		goto f
	}
	base.MemoryCopy(m, aR, aL, s)
	d = j
	goto e
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aR = bG
	goto ag
ae:
	aQ = 20
	goto af
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	a2 = b + 16
	bN = m.G0
	l = bN - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a2
	a3 = l + 12
	Fn3245(m, a3)
	a = m.M
	bO = Fn3325(m, a3, 16777651, a2)
	a = m.M
	if -1 < bO {
		goto ah
	}
	Fn3249(m, l+12)
	a = m.M
	a4 = 0
ai:
	m.G0 = l + 48
	B = a4
	goto P
N:
	bM = Fn3264(m, k+12)
	a = m.M
	a1 = bM
	goto O
ah:
	bP = Fn3264(m, l+12)
	a = m.M
	a4 = bP
	goto ai
aj:
	D = n
	goto g
b:
	Fn4456(m, bQ)
	a = m.M
	goto aj
B:
	bV = Fn1707(m, t, C+-1, C, 0)
	a = m.M
	goto b
}
func Fn2685(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, j, t, k, l, u, v, w, n, x, I, y, o, p, J int32
	var K, z, g, L, N, O, A, B, C, b, d, P, D, q, r, i int32
	var h, s, E, F, f, G int32
	var Q, R, S, T, U, V, W, X, e int64
	_, _ = J, O
	H = m.G0
	c = H - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19634640 {
		goto c
	}
	t = 19634640
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto e
	}
	l = j
f:
	if l != t {
		goto g
	}
	p = 1
d:
	if p != 0 {
		goto c
	}
	J = 0
	K = m.G0
	z = 16
	g = K - z
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16937459
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3052
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	O = Fn4459(m, L, N, 16855515, g)
	a = m.M
	m.G0 = g + z
	G = -1
h:
	m.G0 = c + 64
	return G
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = l0 + 8
	C = l0 + 20
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	d = l0 + 32
	if b != d {
		D = b
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if P < 1 {
		q = b
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	D = c
i:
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
	*(*int64)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	q = D
j:
	if A < 1 {
		goto k
	}
	r = q
	i = A
l:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		f = i
		goto a
	}
	if h == 19635428 {
		f = i
		goto a
	}
	s = i + -1
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		f = s
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		f = s
		goto a
	}
	Fn2323(m, h)
	a = m.M
	f = s
a:
	if 0 < f {
		r = r + 8
		i = f
		goto l
	}
k:
	if b == d {
		goto m
	}
	Fn2582(m, q)
	a = m.M
m:
	G = 0
	goto h
b:
	p = o
	goto d
e:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if w < 1 {
		o = v
		goto b
	}
	n = k + 16
	x = w
n:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if I == t {
		goto o
	}
	y = x + -1
	if y == 0 {
		o = v
		goto b
	}
	n = n + 4
	x = y
	goto n
p:
	o = 0
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if u != 0 {
		l = u
		goto f
	}
	goto p
o:
	p = 1
	goto d
}
func Fn2715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bj, f, ac, ad, ae, e, g, bk, af, t, u, r, n, v, ag, ah int32
	var i, j, w, bl, b, bm, ai, x, aj, bn, ak, bo, al, y, am, z int32
	var bp, an, ao, A, ap, aq, ar, bq, B, as, br, C, at, au, av, aw int32
	var D, ax, ay, bs, o, E, bt, c, bu, az, F, aA, bv, aB, bw, aC int32
	var G, aD, H, bx, aE, aF, I, aG, aH, aI, by, J, aJ, bz, K, aK int32
	var aL, aM, aN, L, aO, aP, bA, p, aQ, N, O, aR, aS, aT, P, aU int32
	var bB, aV, Q, R, aW, aX, S, T, aY, aZ, a0, U, a1, bC, a2, V int32
	var W, bD, q, a3, bE, a4, X, Y, d, a5, bF, a6, a7, a8, a9, ba int32
	var bb, bc, Z, bd, bG, be, bH, s, k, aa, bf, bg, l, bh, bi, ab int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, h int64
	bj = m.G0
	f = bj - 64
	m.G0 = f
	if l0 != l1 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ad = l0 + 8
	ae = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	g = l0 + 32
	if e != g {
		af = e
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bk < 1 {
		t = e
		goto x
	}
	bI = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bP
	af = f
w:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(ad))) = h
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	t = af
x:
	if ac < 1 {
		goto y
	}
	u = t
	r = ac
z:
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	if n == 0 {
		i = r
		goto b
	}
	if n == 19635428 {
		i = r
		goto b
	}
	v = r + -1
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		i = v
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		i = v
		goto b
	}
	Fn2323(m, n)
	a = m.M
	i = v
b:
	if 0 < i {
		u = u + 8
		r = i
		goto z
	}
y:
	if e == g {
		goto A
	}
	Fn2582(m, t)
	a = m.M
A:
	ab = 19619644
m:
	m.G0 = f + 64
	return ab
v:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j != 19611248 {
		goto B
	}
	w = 0
	bl = m.G0
	b = bl - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	bm = Fn1938(m, l1, b+24, b+20, b+16, b+12)
	a = m.M
	if bm == w {
		o = w
		goto c
	}
	ai = l0 + 12
C:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		ak = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = bn
D:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = Fn2663(m, l0, ak, bo, b+28)
	a = m.M
	if al < 0 {
		goto E
	}
	if al == 0 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = -1
	*(*int32)(unsafe.Add(a, uint32(y+4))) = am
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 19635428
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + am
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	if ao != 0 {
		goto f
	}
	Fn2323(m, z)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay
	if ay != 0 {
		goto n
	}
	Fn2323(m, D)
	a = m.M
n:
	bs = Fn1938(m, l1, b+24, b+20, b+16, b+12)
	a = m.M
	if bs != 0 {
		goto C
	}
	o = 0
c:
	m.G0 = b + 32
	l = o
a:
	bh = 0
	if l < bh {
		goto G
	}
	bi = 19619644
H:
	ab = bi
	goto m
B:
	if j != 19614240 {
		goto I
	}
	E = 0
	bt = m.G0
	c = bt - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	bu = Fn1938(m, l1, c+24, c+20, c+16, c+12)
	a = m.M
	if bu == E {
		p = E
		goto d
	}
	az = l0 + 12
J:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aA {
		aB = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aA + 1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = bv
K:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = Fn2663(m, l0, aB, bw, c+28)
	a = m.M
	if aC < 0 {
		goto L
	}
	if aC == 0 {
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = -1
	*(*int32)(unsafe.Add(a, uint32(G+4))) = aD
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 19635428
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx + aD
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	if aF != 0 {
		goto g
	}
	Fn2323(m, H)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aP
	if aP != 0 {
		goto o
	}
	Fn2323(m, L)
	a = m.M
o:
	bA = Fn1938(m, l1, c+24, c+20, c+16, c+12)
	a = m.M
	if bA != 0 {
		goto J
	}
	p = 0
d:
	m.G0 = c + 32
	l = p
	goto a
h:
	o = -1
	goto c
p:
	Fn2323(m, aw)
	a = m.M
	goto h
F:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = as + 1
N:
	br = Fn2657(m, l0, B, bq)
	a = m.M
	if br == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto h
	}
	au = -1
	av = at + au
	*(*int32)(unsafe.Add(a, uint32(C))) = av
	if av != 0 {
		o = au
		goto c
	}
	aw = C
	goto p
E:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto h
	}
	aq = -1
	ar = ap + aq
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar == 0 {
		aw = A
		goto p
	}
	o = aq
	goto c
I:
	if j == 19634640 {
		goto i
	}
	if j == 19635216 {
		goto i
	}
	aQ = 19634640
	N = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if N != 0 {
		goto O
	}
	O = j
P:
	if O != aQ {
		goto Q
	}
	R = 1
q:
	if R != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aX = 19635216
	S = *(*int32)(unsafe.Add(a, uint32(aW+172)))
	if S != 0 {
		goto R
	}
	T = aW
S:
	if T != aX {
		goto T
	}
	W = 1
r:
	if W == 0 {
		goto U
	}
i:
	bD = Fn2718(m, l0, l1)
	a = m.M
	l = bD
	goto a
j:
	p = -1
	goto d
s:
	Fn2323(m, aN)
	a = m.M
	goto j
M:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ + 1
V:
	bz = Fn2657(m, l0, J, by)
	a = m.M
	if bz == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto j
	}
	aL = -1
	aM = aK + aL
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	if aM != 0 {
		p = aL
		goto d
	}
	aN = K
	goto s
L:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		goto j
	}
	aH = -1
	aI = aG + aH
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	if aI == 0 {
		aN = I
		goto s
	}
	p = aH
	goto d
U:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19634640 {
		X = q
		goto t
	}
	if q == 19635216 {
		X = q
		goto t
	}
	a3 = 19634640
	bE = Fn2866(m, q, a3)
	a = m.M
	if bE != 0 {
		goto W
	}
	a4 = 19635216
X:
	X = a4
t:
	Y = 0
	d = Fn2863(m, X, Y)
	a = m.M
	if d == Y {
		s = Y
		goto e
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(d+96))) = a5
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	if l1 == a5 {
		goto u
	}
	bF = Fn2673(m, d, l1)
	a = m.M
	if bF == 0 {
		goto u
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		s = a6
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		s = a6
		goto e
	}
	Fn2323(m, d)
	a = m.M
	k = 0
Y:
	if k != 0 {
		goto Z
	}
	ab = 0
	goto m
k:
	R = Q
	goto q
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if aT < 1 {
		Q = aS
		goto k
	}
	P = N + 16
	aU = aT
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if bB == aQ {
		goto ab
	}
	aV = aU + -1
	if aV == 0 {
		Q = aS
		goto k
	}
	P = P + 4
	aU = aV
	goto aa
ac:
	Q = 0
	goto k
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(O+128)))
	if aR != 0 {
		O = aR
		goto P
	}
	goto ac
ab:
	R = 1
	goto q
l:
	W = V
	goto r
R:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if a0 < 1 {
		V = aZ
		goto l
	}
	U = S + 16
	a1 = a0
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if bC == aX {
		goto ae
	}
	a2 = a1 + -1
	if a2 == 0 {
		V = aZ
		goto l
	}
	U = U + 4
	a1 = a2
	goto ad
af:
	V = 0
	goto l
T:
	aY = *(*int32)(unsafe.Add(a, uint32(T+128)))
	if aY != 0 {
		T = aY
		goto S
	}
	goto af
ae:
	W = 1
	goto r
Z:
	aa = Fn2718(m, l0, k)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		l = aa
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		l = aa
		goto a
	}
	Fn2323(m, k)
	a = m.M
	l = aa
	goto a
W:
	a4 = a3
	goto X
e:
	k = s
	goto Y
u:
	a9 = *(*int32)(unsafe.Add(a, _consts[19]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+3836)))
	bb = ba + 4
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Z = d + -8
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z
	bd = d + -4
	bG = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc | bG&3
	be = a9 + 3824
	bH = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bH + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z
	s = d
	goto e
G:
	bi = bh
	goto H
}
func Fn2731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, l, aa, w, x, y, n, o, ab, z, p, A, j, B, ac, k int32
	var q, e, C, D, ad, r, E, F, G, s, i, c, d, ae, f, af int32
	var H, I, g, ag, J, ah, K, t, L, N, ai, h, O, P, Q, R int32
	var u, S, T, U, V, v, aj, W, ak, X, Y, b int32
	_, _ = ab, ah
	Z = m.G0
	l = Z - 16
	m.G0 = l
	if l0 != l1 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != 0 {
		goto h
	}
	w = 19571608
i:
	b = w
a:
	m.G0 = l + 16
	return b
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 19634640 {
		goto j
	}
	if x != 19635216 {
		goto k
	}
j:
	y = 12
	n = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	ab = base.B2i32(o < n)
	if o < n {
		goto l
	}
	z = l0
m:
	if o < n {
		goto n
	}
	p = l1
o:
	A = 0
	j = 0
p:
	B = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if j <= B {
		goto q
	}
	b = 19571608
	goto a
h:
	w = 19571624
	goto i
k:
	i = 0
	c = Fn591(m, l1)
	a = m.M
	if c == i {
		b = i
		goto a
	}
r:
	d = Fn592(m, c)
	a = m.M
	if d == 0 {
		goto s
	}
	ae = m.G0
	f = ae - 16
	m.G0 = f
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 19646544 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if H != -1 {
		N = H
		goto c
	}
t:
	I = Fn2347(m, d)
	a = m.M
	if I != -1 {
		N = I
		goto c
	}
	g = Fn4477(m)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(g+4)))
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	if ag == J {
		goto u
	}
	Fn4456(m, g)
	a = m.M
	h = -1
b:
	m.G0 = f + 16
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if -1 < h {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		b = i
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		b = i
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = i
	goto a
l:
	z = l1
	goto m
n:
	p = l0
	goto o
q:
	ac = *(*int32)(unsafe.Add(a, uint32(p+20)))
	k = ac + j<<3
	q = j
w:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		goto x
	}
	if e != 19635428 {
		goto y
	}
x:
	C = q + 1
	if C <= B {
		k = k + 8
		q = C
		goto w
	}
	b = 19571608
	goto a
y:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
z:
	ad = *(*int32)(unsafe.Add(a, uint32(k+4)))
	r = Fn2663(m, z, e, ad, l+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	if r != 0 {
		goto A
	}
	G = A
B:
	if -1 < r {
		goto C
	}
	s = 0
D:
	if r == 0 {
		A = s
		j = q + 1
		goto p
	}
	b = s
	goto a
A:
	G = 19571624
	goto B
C:
	s = G
	goto D
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	v = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if W == v {
		X = v
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = ak
E:
	if X != 0 {
		goto F
	}
	Y = 19571608
G:
	b = Y
	goto a
H:
	u = 19571624
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		b = u
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		b = u
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = u
	goto a
c:
	ai = Fn2663(m, l0, d, N, f+12)
	a = m.M
	h = ai
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	ah = Fn4454(m, J, 17017394, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		h = -1
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		h = t
		goto b
	}
	Fn2323(m, g)
	a = m.M
	h = t
	goto b
v:
	if h == 0 {
		goto r
	}
	goto H
F:
	Y = v
	goto G
}
func Fn2737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, d, at, A, B, j, C, k, l, D, E, F, n, G, au, H int32
	var o, p, q, av, aw, I, ax, J, ay, e, az, K, b, aA, L, aB int32
	var aC, N, g, O, P, aD, Q, R, S, aE, T, h, U, V, r, W int32
	var X, s, Y, Z, aa, ab, t, ac, u, ad, ae, af, v, ag, ah, f int32
	var ai, aF, aj, ak, w, al, i, am, x, aG, y, an, ao, ap, aq, z int32
	var ar, c int32
	_ = aD
	as = m.G0
	d = as - 16
	m.G0 = d
	at = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if at != 19646544 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if A != -1 {
		f = A
		goto b
	}
h:
	B = Fn2347(m, l1)
	a = m.M
	if B != -1 {
		f = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19634640 {
		goto i
	}
	C = 19634640
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto j
	}
	l = j
k:
	if l != C {
		goto l
	}
	p = 1
f:
	if p == 0 {
		goto m
	}
i:
	q = 0
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if I == q {
		J = q
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ax
n:
	ay = Fn4470(m, J, av)
	a = m.M
	if ay != 0 {
		goto o
	}
m:
	e = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	K = az + 88
	b = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	aA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	if aA == L {
		goto p
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	N = aC + 88
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	if g == aB {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	c = e
a:
	m.G0 = d + 16
	return c
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aj = f
	ak = f
q:
	w = aj & ai
	if uint32(ai) < uint32(w+9) {
		goto r
	}
	al = 10
s:
	i = aF + w<<3
	am = al
t:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x != 0 {
		goto u
	}
	z = 0
g:
	if z != 0 {
		goto v
	}
	ar = 19571624
w:
	c = ar
	goto a
o:
	S = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	T = aE + 88
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	if h == S {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	X = r + W<<3
	if uint32(X) < uint32(r) {
		t = q
		goto x
	}
	s = r
	Y = 0
y:
	Z = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aa = (Z^Z<<16^89869747)*-650169129 ^ Y
	ab = s + 8
	if uint32(ab) <= uint32(X) {
		s = ab
		Y = aa
		goto y
	}
	t = aa
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if (ac+W)&1 != 0 {
		goto z
	}
	u = t ^ -444359339
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if (ac-ad)&1 != 0 {
		goto B
	}
	ae = u
C:
	af = 1927868237
	v = ae ^ (ad*af + af)
	ag = (int32(uint32(v)>>25)^int32(uint32(v)>>11)^v)*69069 + 907133923
	if ag == -1 {
		goto D
	}
	ah = ag
E:
	f = ah
	goto b
e:
	p = o
	goto f
j:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if F < 1 {
		o = E
		goto e
	}
	n = k + 16
	G = F
F:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if au == C {
		goto G
	}
	H = G + -1
	if H == 0 {
		o = E
		goto e
	}
	n = n + 4
	G = H
	goto F
H:
	o = 0
	goto e
l:
	D = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if D != 0 {
		l = D
		goto k
	}
	goto H
G:
	p = 1
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	aD = Fn4454(m, L, 17017394, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		c = e
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		c = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = e
	goto a
z:
	u = t
	goto A
B:
	ae = u ^ 1827548628
	goto C
D:
	ah = 590923713
	goto E
I:
	aq = 0
	if y < aq {
		c = aq
		goto a
	}
	z = y
	goto g
r:
	al = 1
	goto s
J:
	ao = 5
	ap = int32(uint32(ak) >> (uint(ao) % 32))
	aj = ap + w*ao + 1
	ak = ap
	goto q
u:
	if x == l1 {
		z = 1
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != f {
		goto K
	}
	y = Fn2344(m, x, l1, 2)
	a = m.M
	if y != 0 {
		goto I
	}
K:
	an = am + -1
	if an != 0 {
		i = i + 8
		am = an
		goto t
	}
	goto J
v:
	ar = 19571608
	goto w
}
func Fn2771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, ae, af, t, d, ag, ah, ai, u, v, w, j, k, f, x, y int32
	var l, z, aj, A, n, B, C, o, b, D, c, E, ak, al, am, g int32
	var p, F, h, G, e, H, I, an, q, J, K, ao, L, N, O, ap int32
	var aq, P, i, Q, ar, R, S, as, r, T, U, at, au, av, V, s int32
	var W, X, aw, Y, ax, ay, Z, az, aa, ab, ac int32
	_, _, _, _ = ae, ai, aj, al
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto e
	}
	ae = 0
	af = m.G0
	t = 16
	d = af - t
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16938058
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 689
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = Fn4459(m, ag, ah, 16855515, d)
	a = m.M
	m.G0 = d + t
b:
	ac = -1
f:
	return ac
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto g
	}
	w = 0
	o = w
	b = w
h:
	D = b - o + 1
	if 107374182 < uint32(D) {
		goto c
	}
	c = Fn2579(m, D*20)
	a = m.M
	if c == 0 {
		goto c
	}
	E = 0
	if E < b {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
j:
	K = 12
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0+K))) = ao
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = 1125
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1126
	L = 20
	N = 4
	*(*int32)(unsafe.Add(a, uint32(l0+L))) = N
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = 19637168
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = 1127
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = 19636288
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = 1128
	O = l0 + 84
	*(*int32)(unsafe.Add(a, uint32(O))) = 16384
	ap = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = (b+(aq^-1))<<2 + L
	P = 0
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i&4096 != 0 {
		r = P
		goto d
	}
	if i&512 != 0 {
		R = i
		goto k
	}
	Q = l0 + 84
	*(*int32)(unsafe.Add(a, uint32(Q))) = i | 256
	Fn2388(m, l0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ar
k:
	if R&4096 != 0 {
		r = P
		goto d
	}
	S = 1
	as = Fn2917(m, l0, S, S)
	a = m.M
	r = as
d:
	if r < 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < T {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T + 1
l:
	U = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if at&2 == U {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, _consts[19]))
	av = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	V = av + -1
	s = au + V*28
	W = s + 91548
	if 10 < uint32(V) {
		goto n
	}
	X = s + 97240
o:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	if aw == l0 {
		goto p
	}
	Y = X
q:
	ax = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	Z = ax
r:
	az = Fn2770(m, l1, Z, b, o)
	a = m.M
	if -1 < az {
		ac = U
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	if ab != 0 {
		goto a
	}
	Fn2323(m, l0)
	a = m.M
a:
	Fn2582(m, c)
	a = m.M
	goto b
g:
	j = 0
	k = u + 8
	f = v
	x = j
	y = j
	l = j
s:
	z = l + 1
	aj = base.B2i32(f == 16922422)
	if f == 16922422 {
		goto t
	}
	A = l
u:
	if f == 16922422 {
		goto v
	}
	n = x
w:
	B = y + 1
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C != 0 {
		k = k + 8
		f = C
		x = n
		y = B
		l = A
		goto s
	}
	o = n
	b = B
	goto h
t:
	A = z
	goto u
v:
	n = z
	goto w
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = am
	p = 16
	F = b
	h = E
x:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 16922422 {
		q = h
		goto y
	}
	e = c + h*20
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	H = 1
	*(*int32)(unsafe.Add(a, uint32(e+12))) = H
	*(*int32)(unsafe.Add(a, uint32(e+8))) = p
	I = 4
	*(*int32)(unsafe.Add(a, uint32(e+I))) = 6
	an = *(*int32)(unsafe.Add(a, uint32(g+I)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = an
	q = h + H
y:
	J = F + -1
	if J != 0 {
		g = g + 8
		p = p + 4
		F = J
		h = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c+q*20))) = 0
	goto j
c:
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	al = Fn1228(m, ak)
	a = m.M
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	Z = ay
	goto r
n:
	X = W
	goto o
p:
	Y = W
	goto q
}
func Fn2961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, aL, j, aM, e, H, I, J, K, r, L, aN, h, N, aO int32
	var aP, O, v, P, Q, aQ, R, S, aR, aS, aT, aU, aV, w, T, U int32
	var aW, o, V, aX, aY, W, aZ, X, a0, Y, a1, Z, s, aa, ab, ac int32
	var a2, x, ad, ae, c, af, f, p, ag, ah, ai, aj, a3, a4, ak, al int32
	var q, y, am, an, a5, t, a6, z, a7, a8, a9, ba, i, bb, k, d int32
	var ao, ap, aq, ar, l, b, n, as, bc, at, au, bd, be, av, bf, A int32
	var aw, ax, ay, g, bg, bh, bi, az, B, aA, aB, bj, aC, aD, C, bk int32
	var bl, D, bm, bn, bo, aE, aF, bp, E, aG, aH, aI, aJ, aK, u int32
	_, _ = aV, ba
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = F & 32
	if F&16 == 0 {
		goto r
	}
	if G == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aL, 16936187)
	a = m.M
	return -1
b:
	as = -1
	if b == 0 {
		u = as
		goto h
	}
	if n != 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = bc
u:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bg&2 == 0 {
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, _consts[19]))
	bi = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	az = bi + -1
	B = bh + az*28
	aA = B + 91548
	if 10 < uint32(az) {
		goto w
	}
	aB = B + 97240
x:
	bj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	if bj == l0 {
		goto y
	}
	aC = aB
z:
	aD = aC + 16
A:
	C = *(*int32)(unsafe.Add(a, uint32(aD)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if bk&64 != 0 {
		goto B
	}
	bl = Fn1998(m, C, g, b, 0, 1)
	a = m.M
	aG = bl
C:
	if n == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	u = aG >> 31
h:
	return u
r:
	if G == 0 {
		goto D
	}
	aN = m.G0
	h = aN - 16
	m.G0 = h
	N = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if N&512 == 0 {
		goto E
	}
	if N&2 == 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, _consts[19]))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	O = aP + -1
	v = aO + O*28
	P = v + 91548
	if 10 < uint32(O) {
		goto G
	}
	Q = v + 97240
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	if aQ == l0 {
		goto I
	}
	R = Q
J:
	S = R + 16
K:
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	aS = Fn1954(m, aR, 19702064, h+12)
	a = m.M
	if aS != 0 {
		goto d
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[54]))
	aV = Fn4454(m, aU, 16943095, aT)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if o != 0 {
		goto L
	}
	V = 0
	aX = *(*int32)(unsafe.Add(a, _consts[54]))
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if W == V {
		X = V
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aZ
M:
	a0 = Fn4470(m, X, aX)
	a = m.M
	if a0 != 0 {
		goto N
	}
	return -1
s:
	j = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn2864(m, 19579924, j)
	a = m.M
	if e == j {
		r = j
		goto e
	}
	Fn2390(m, e)
	a = m.M
	if l0 == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 1
m:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l0
	I = Fn3490(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = I
	if I != 0 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		r = j
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		r = j
		goto e
	}
	Fn2323(m, e)
	a = m.M
	L = 0
P:
	b = L
	n = j
	goto b
e:
	L = r
	goto P
O:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	r = e
	goto e
D:
	a5 = m.G0
	t = a5 - 16
	m.G0 = t
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = a6 & 655
	switch z + -1 {
	case 0:
		i = 287
		goto a
	case 1, 4, 5, 6:
		goto n
	case 2:
		goto Q
	case 3:
		goto R
	case 7:
		goto S
	default:
	}
	switch z + -128 {
	case 0:
		goto T
	case 1:
		goto n
	case 2:
		goto U
	default:
	}
	if z == 642 {
		goto V
	}
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ba = Fn4454(m, a9, 16815080, t)
	a = m.M
	l = a8
c:
	m.G0 = t + 16
	b = l
	n = 0
	goto b
f:
	if c != 0 {
		goto W
	}
	return -1
L:
	x = Fn2236(m, l1, l0, o, 0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		c = x
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		c = x
		goto f
	}
	Fn2323(m, o)
	a = m.M
	c = x
	goto f
E:
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	T = Fn9547(m, w, 46)
	a = m.M
	if T == 0 {
		goto X
	}
	U = Fn3307(m, w, T-w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	if U == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn3486(m, aW, h+12)
	a = m.M
	goto d
F:
	S = l0 + 132
	goto K
G:
	Q = P
	goto H
I:
	R = P
	goto J
X:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19707264
	goto d
N:
	Y = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = a1 + 88
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	if s == Y {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto j
	}
	Fn2323(m, s)
	a = m.M
j:
	ac = 0
	a2 = Fn2236(m, l1, l0, ac, ac)
	a = m.M
	c = a2
	goto f
W:
	af = 0
	f = Fn2864(m, 19606500, af)
	a = m.M
	if f == af {
		goto g
	}
	Fn2390(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if p != c {
		goto Y
	}
	q = f
o:
	y = 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		b = q
		n = y
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		b = q
		n = y
		goto b
	}
	Fn2323(m, c)
	a = m.M
	b = q
	n = y
	goto b
g:
	q = 0
	goto o
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
Z:
	ah = f + 8
	*(*int32)(unsafe.Add(a, uint32(ah))) = c
	if p == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto k
	}
	Fn2323(m, p)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a4 = Fn1597(m, f, a3)
	a = m.M
	if !(a4 <= -1) {
		q = f
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
	goto g
a:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 0
	d = Fn2864(m, 19579712, k)
	a = m.M
	if d == k {
		l = k
		goto c
	}
	Fn2390(m, d)
	a = m.M
	if l0 == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ao {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao + 1
p:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l0
	ap = Fn3490(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ap
	if ap != 0 {
		goto aa
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		l = k
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		l = k
		goto c
	}
	Fn2323(m, d)
	a = m.M
	l = k
	goto c
V:
	i = 293
	goto a
Q:
	i = 292
	goto a
S:
	i = 291
	goto a
R:
	i = 290
	goto a
U:
	i = 289
	goto a
T:
	i = 288
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = i
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	l = d
	goto c
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = Fn9540(m, at)
	a = m.M
	if -1 < au {
		goto ab
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, be, 16876201)
	a = m.M
	A = bd
ac:
	if A != 0 {
		g = A
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		u = as
		goto h
	}
	ax = -1
	ay = aw + ax
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		u = ax
		goto h
	}
	Fn2323(m, b)
	a = m.M
	return -1
ab:
	av = 0
	bf = Fn3308(m, at, au, 1, av, av)
	a = m.M
	A = bf
	goto ac
v:
	aD = l0 + 132
	goto A
w:
	aB = aA
	goto x
y:
	aC = aA
	goto z
B:
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if bm&32 != 0 {
		goto ad
	}
	if D == 19614240 {
		goto ae
	}
	bn = Fn2866(m, D, 19614240)
	a = m.M
	if bn == 0 {
		goto af
	}
ae:
	bo = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bo, 16789825)
	a = m.M
	E = -1
q:
	aG = E
	goto C
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 1
ah:
	bp = Fn1946(m, C, g, b)
	a = m.M
	E = bp
	goto q
af:
	Fn4503(m, 16937485, 2799)
	a = m.M
	E = -1
	goto q
}
func Fn2995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, q, r, g, s, L, t, N, O, P, u, h, v, w, Q int32
	var x, y, i, e, R, S, b, j, T, U, V, z, k, A, B, W int32
	var C, D, f, X, Y, l, Z, aa, ab, n, o, E, F, G, H, ac int32
	var I, J, p, ad, d int32
	K = m.G0
	c = K - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto f
	}
	g = q + 4
	s = r
g:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn2946(m, l0, s, 0, L)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t != 0 {
		g = g + 4
		s = t
		goto g
	}
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if N&2 == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[19]))
	P = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	u = P + -1
	h = O + u*28
	v = h + 91548
	if 10 < uint32(u) {
		goto i
	}
	w = h + 97240
j:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	if Q == l0 {
		goto k
	}
	x = w
l:
	y = x + 20
m:
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if i != 0 {
		goto n
	}
	d = 0
a:
	m.G0 = c + 16
	return d
h:
	y = l0 + 180
	goto m
i:
	w = v
	goto j
k:
	x = v
	goto l
n:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	R = Fn1938(m, i, c+12, e, c+8, e)
	a = m.M
	if R == 0 {
		d = e
		goto a
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if b == 19619644 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j < 1 {
		goto b
	}
	if 1073741823 < uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if T&2 == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, _consts[19]))
	V = *(*int32)(unsafe.Add(a, uint32(b+180)))
	z = V + -1
	k = U + z*28
	A = k + 91548
	if 10 < uint32(z) {
		goto r
	}
	B = k + 97240
s:
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	if W == b {
		goto t
	}
	C = B
u:
	D = C + 16
v:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	if f == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&32 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l == 19614240 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if Z&536870912 != 0 {
		goto d
	}
	aa = Fn2866(m, l, 19614240)
	a = m.M
	if aa != 0 {
		goto d
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	n = -1
w:
	if -1 < n {
		goto x
	}
	o = -1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		d = o
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		d = o
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = o
	goto a
y:
	d = p
	goto a
b:
	p = 0
	ad = Fn1938(m, i, c+12, p, c+8, p)
	a = m.M
	if ad != 0 {
		goto o
	}
	goto y
q:
	D = b + 132
	goto v
r:
	B = A
	goto s
t:
	C = A
	goto u
c:
	ac = Fn2995(m, b, l1, l2)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if 0 <= ac {
		goto b
	}
	d = -1
	goto a
x:
	if n == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
d:
	ab = Fn1989(m, f, l1)
	a = m.M
	n = ab
	goto w
}
func Fn3082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+4)))
	f = base.B2i32(ae == 1184)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if af != 1184 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19703788, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703320
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703320, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703320, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+8)))
	f = base.B2i32(ae == 1185)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if af != 1185 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19702132, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703132
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703132, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703132, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+12)))
	f = base.B2i32(ae == 1186)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if af != 1186 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19702036, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703100
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703100, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703100, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+116)))
	f = base.B2i32(ae == 1194)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+116)))
	if af != 1194 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19700412, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703000
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703000, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703000, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+120)))
	f = base.B2i32(ae == 1195)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+120)))
	if af != 1195 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19703896, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703352
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703352, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703352, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+136)))
	f = base.B2i32(ae == 1196)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+136)))
	if af != 1196 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19701972, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703068
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703068, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703068, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, h, k, T, b, c, o, p, l, i, z, U, A, V, B, C int32
	var W, X, D, Y, E, j, n, F, d, e, Z, G, aa, ab, ac, H int32
	var q, r, I, s, t, ad, J, K, f, g, ae, L, af, N, ag, ah int32
	var O, u, v, P, w, x, ai, Q, R, aj, ak, al, y int32
	_ = al
	S = m.G0
	h = S - 16
	m.G0 = h
	if -1 < l2 {
		b = l2
		goto e
	}
	k = 0
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	if T != 0 {
		k = k + 4
		goto f
	}
	b = (k + 0) >> 2
e:
	if b == 0 {
		goto b
	}
	c = l1 + b<<2
	if uint32(c) <= uint32(l1) {
		A = 0
		goto g
	}
	o = 0
	p = l1
h:
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(l) <= uint32(o) {
		i = o
		goto i
	}
	if 1114111 < uint32(l) {
		goto j
	}
	i = l
i:
	z = p + 4
	if uint32(z) < uint32(c) {
		o = i
		p = z
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(U) < uint32(i) {
		C = i
		goto k
	}
	A = i
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b <= V-B {
		D = B
		goto c
	}
	C = A
k:
	W = Fn3247(m, l0, b, C)
	a = m.M
	if 0 <= W {
		goto l
	}
	y = -1
d:
	m.G0 = h + 16
	return y
m:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1114111
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	al = Fn4454(m, ak, 16943630, h)
	a = m.M
	y = -1
	goto d
b:
	y = 0
	goto d
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Y + D*E
	n = b << 2
	switch E + -1 {
	default:
	case 1:
		goto n
	case 2:
		goto m
	case 3:
		goto o
	}
	F = l1 + n&-16
	if uint32(F) <= uint32(l1) {
		r = l1
		I = j
		goto p
	}
	d = l1
	e = j
q:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Z)
	G = 4
	aa = *(*int32)(unsafe.Add(a, uint32(d+G)))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(ac)
	H = e + G
	q = d + 16
	if uint32(q) < uint32(F) {
		d = q
		e = H
		goto q
	}
	r = q
	I = H
p:
	if uint32(c) <= uint32(r) {
		goto a
	}
	s = r
	t = I
r:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ad)
	J = s + 4
	if uint32(J) < uint32(c) {
		s = J
		t = t + 1
		goto r
	}
a:
	R = l0 + 20
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + b
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	D = X
	goto c
o:
	if n == 0 {
		goto a
	}
	base.MemoryCopy(m, j, l1, n)
	goto a
n:
	K = l1 + n&-16
	if uint32(K) <= uint32(l1) {
		v = l1
		P = j
		goto s
	}
	f = l1
	g = j
t:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ae)
	L = 4
	af = *(*int32)(unsafe.Add(a, uint32(f+L)))
	*(*uint16)(unsafe.Add(a, uint32(g+2))) = uint16(af)
	N = 8
	ag = *(*int32)(unsafe.Add(a, uint32(f+N)))
	*(*uint16)(unsafe.Add(a, uint32(g+L))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(ah)
	O = g + N
	u = f + 16
	if uint32(u) < uint32(K) {
		f = u
		g = O
		goto t
	}
	v = u
	P = O
s:
	if uint32(c) <= uint32(v) {
		goto a
	}
	w = v
	x = P
u:
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ai)
	Q = w + 4
	if uint32(Q) < uint32(c) {
		w = Q
		x = x + 2
		goto u
	}
	goto a
	goto a
}
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, U, V, A, n, o, p, B, C, D, E, F, q, G, W, r int32
	var s, t, H, I, J, K, L, u, N, k, O, X, l, f, P, a int32
	var v, w, x, Q, Y, Z, aa, e, R, ab, y, ac, ad, g, ae, af int32
	var ag, h, ah, ai, aj, ak, i, S, T, c, d, z int32
	j = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	if j&64 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if l2 == U {
		goto h
	}
	return 0
g:
	G = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if G == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if l2 == W {
		goto j
	}
	return 0
h:
	if j&32 == 0 {
		goto k
	}
	A = l0 + 20
l:
	n = 0
	if l2 == n {
		q = n
		goto c
	}
	o = A
	p = l1
	B = l2
m:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if C != D {
		goto n
	}
	E = 1
	F = B + -1
	if F != 0 {
		o = o + E
		p = p + E
		B = F
		goto m
	}
	q = n
c:
	return base.B2i32(q == 0)
k:
	V = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	A = V
	goto l
n:
	q = C - D
	goto c
i:
	N = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if uint32(l2) <= uint32(k) {
		z = N
		goto d
	}
	if uint32(k) < uint32(int32(uint32(l2)>>2)) {
		z = N
		goto d
	}
	O = l0 + 28
	if j&32 != 0 {
		l = O
		goto o
	}
	X = *(*int32)(unsafe.Add(b, uint32(O)))
	l = X
o:
	f = l1 + l2
	P = 1
	if k < P {
		c = l1
		d = P
		goto a
	}
	a = l1
	v = l
	w = l
	x = l
	Q = k
p:
	switch int32(uint32(j)>>2)&7 + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	aa = *(*int32)(unsafe.Add(b, uint32(x)))
	e = aa
e:
	if 127 < uint32(e) {
		goto s
	}
	R = 0
	if f != a {
		goto t
	}
	c = f
	d = R
a:
	z = d & base.B2i32(c == f)
d:
	return z
j:
	r = 0
	if l2 == r {
		u = r
		goto f
	}
	s = G
	t = l1
	H = l2
u:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if I != J {
		goto v
	}
	K = 1
	L = H + -1
	if L != 0 {
		s = s + K
		t = t + K
		H = L
		goto u
	}
	u = r
f:
	return base.B2i32(u == 0)
v:
	u = I - J
	goto f
w:
	c = i
	d = S
	goto a
r:
	Z = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	e = Z
	goto e
q:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	e = Y
	goto e
b:
	S = 1
	T = Q + -1
	if T != 0 {
		a = i
		v = v + S
		w = w + 2
		x = x + 4
		Q = T
		goto p
	}
	goto w
s:
	if 2047 < uint32(e) {
		goto x
	}
	y = 0
	if f-a < 2 {
		c = a
		d = y
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if int32(uint32(e)>>6)|192 != ac {
		c = a
		d = y
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if e&63|128 != ad {
		c = a
		d = y
		goto a
	}
	i = a + 2
	goto b
t:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if e != ab {
		c = a
		d = R
		goto a
	}
	i = a + 1
	goto b
x:
	if 65535 < uint32(e) {
		goto y
	}
	g = 0
	if e&63488 == 55296 {
		c = a
		d = g
		goto a
	}
	if f-a < 3 {
		c = a
		d = g
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if int32(uint32(e)>>12)|224 != ae {
		c = a
		d = g
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if int32(uint32(e)>>6)&63|128 != af {
		c = a
		d = g
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if e&63|128 != ag {
		c = a
		d = g
		goto a
	}
	i = a + 3
	goto b
y:
	h = 0
	if f-a < 4 {
		c = a
		d = h
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if int32(uint32(e)>>18)|240 != ah {
		c = a
		d = h
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if int32(uint32(e)>>12)&63|128 != ai {
		c = a
		d = h
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if int32(uint32(e)>>6)&63|128 != aj {
		c = a
		d = h
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if e&63|128 != ak {
		c = a
		d = h
		goto a
	}
	i = a + 4
	goto b
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, e, d, aU, s, aV, aW, t, u, aX, aY, R, S, D, k, T int32
	var U, v, V, W, w, aZ, a0, E, X, Y, Z, aa, ab, ac, F, ad int32
	var a1, ae, a2, af, g, ag, a3, o, ah, ai, G, aj, ak, al, am, H int32
	var a4, a5, an, a6, i, ao, I, a7, a8, a9, ba, bb, b, bc, x, bd int32
	var y, be, ap, z, bf, J, l, aq, ar, as, at, K, au, av, aw, L int32
	var ax, ay, bg, p, az, bh, bi, N, bj, bk, bl, bm, bn, f, bo, A int32
	var bp, B, bq, aA, C, br, O, n, aB, aC, aD, aE, P, aF, aG, aH int32
	var Q, aI, aJ, bs, q, aK, bt, bu, r, bv, h, bw, aL, aM, aN, bx int32
	var aO, by, bz, bA, aP, bB, bC, bD, bE, bF, aQ, aR, bG, aS, bH, bI int32
	var j, c int32
	_, _, _ = bb, bn, bF
	aT = m.G0
	e = aT - 32
	m.G0 = e
	d = l2 & 2147483647
	if l3 == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if aU == 0 {
		goto g
	}
	s = 0
	if d != 0 {
		goto o
	}
	g = 19731580
h:
	if g == 0 {
		c = s
		goto a
	}
	ag = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = Fn1945(m, l3+16, ag, l1+d<<2, ag, a3)
	a = m.M
	if o != 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		c = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		c = s
		goto a
	}
	Fn2323(m, g)
	a = m.M
	c = s
a:
	m.G0 = e + 32
	return c
g:
	if uint32(d) < 4 {
		goto q
	}
	H = 0
	a4 = Fn4626(m, 16835469, d, H, 3)
	a = m.M
	if a4 == H {
		c = H
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = a5
r:
	ao = 4
	I = *(*int32)(unsafe.Add(a, uint32(l1+ao)))
	a7 = *(*int32)(unsafe.Add(a, uint32(I+ao)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&16 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16880858
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = Fn4454(m, ba, 16951343, e)
	a = m.M
	c = a9
	goto a
o:
	if -1 < d {
		goto t
	}
	Fn4503(m, 16937735, 40)
	a = m.M
i:
	af = 0
u:
	g = af
	goto h
j:
	T = 0
	U = d
	v = T
	V = T
v:
	W = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	if V&W != 0 {
		E = W
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+85))))
	E = int32(uint32(a0&64) >> 6)
w:
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
x:
	*(*int32)(unsafe.Add(a, uint32(k+v+16))) = w
	Y = U + -1
	if Y != 0 {
		U = Y
		v = v + 4
		V = E
		goto v
	}
	if E == 0 {
		af = k
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	F = k + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = F
	ad = k + -4
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | a1&3
	ae = Z + 3824
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = F
	g = k
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	k = D
	goto j
t:
	if 20 < uint32(d) {
		goto y
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[19]))
	t = aW + d<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	if u == aV {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23]))) = aY + -1
	Fn2386(m, u)
	a = m.M
	D = u
	goto k
z:
	S = Fn4493(m)
	a = m.M
	if S != 0 {
		k = S
		goto j
	}
	goto i
l:
	R = Fn4590(m, 19637168, d)
	a = m.M
	if R != 0 {
		D = R
		goto k
	}
	goto i
y:
	if 536870907 < uint32(d) {
		goto z
	}
	goto l
p:
	G = Fn3477(m, l0, g, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto m
	}
	Fn2323(m, g)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		c = G
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		c = G
		goto a
	}
	Fn2323(m, o)
	a = m.M
	c = G
	goto a
q:
	if d == 0 {
		c = 19697544
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 1 {
		i = an
		goto r
	}
	a6 = Fn2333(m, an)
	a = m.M
	c = a6
	goto a
s:
	b = Fn3380(m, I, e+28)
	a = m.M
	if b == 0 {
		goto A
	}
	if b&3 == 0 {
		l = b
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc != 0 {
		goto B
	}
	az = b - b
C:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if az == bh {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bi, 16842662)
	a = m.M
A:
	c = 0
	goto a
D:
	if d != 3 {
		r = 0
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&16 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16807703
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
	bn = Fn4454(m, bm, 16951343, e+16)
	a = m.M
	c = bl
	goto a
d:
	az = p - b
	goto C
c:
	aq = l + -5
	ar = l + -4
F:
	as = 4
	at = aq + as
	K = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = K
		goto F
	}
	aw = at
	L = K
G:
	ax = 1
	ay = aw + ax
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bg != 0 {
		aw = ay
		L = L + ax
		goto G
	}
	p = ay
	goto d
B:
	x = b + 1
	if x&3 == 0 {
		l = x
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bd == 0 {
		p = x
		goto d
	}
	y = b + 2
	if y&3 == 0 {
		l = y
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if be == 0 {
		p = y
		goto d
	}
	ap = 3
	z = b + ap
	if z&ap == 0 {
		l = z
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bf == 0 {
		p = z
		goto d
	}
	J = b + 4
	if J&3 != 0 {
		p = J
		goto d
	}
	l = J
	goto c
n:
	bv = m.G0
	h = bv - 48
	m.G0 = h
	if i != 0 {
		goto H
	}
	Fn4503(m, 16937790, 3475)
	a = m.M
	j = 0
b:
	m.G0 = h + 48
	c = j
	goto a
E:
	f = Fn3380(m, N, e+28)
	a = m.M
	if f == 0 {
		goto I
	}
	if f&3 == 0 {
		n = f
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bo != 0 {
		goto J
	}
	aK = f - f
K:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aK == bt {
		r = f
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bu, 16842662)
	a = m.M
I:
	c = 0
	goto a
f:
	aK = q - f
	goto K
e:
	aB = n + -5
	aC = n + -4
L:
	aD = 4
	aE = aB + aD
	P = aC + aD
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	aG = -2139062144
	if (16843008-aF|aF)&aG == aG {
		aB = aE
		aC = P
		goto L
	}
	aH = aE
	Q = P
M:
	aI = 1
	aJ = aH + aI
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bs != 0 {
		aH = aJ
		Q = Q + aI
		goto M
	}
	q = aJ
	goto f
J:
	A = f + 1
	if A&3 == 0 {
		n = A
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bp == 0 {
		q = A
		goto f
	}
	B = f + 2
	if B&3 == 0 {
		n = B
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bq == 0 {
		q = B
		goto f
	}
	aA = 3
	C = f + aA
	if C&aA == 0 {
		n = C
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if br == 0 {
		q = C
		goto f
	}
	O = f + 4
	if O&3 != 0 {
		q = O
		goto f
	}
	n = O
	goto e
H:
	bw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bw+84)))
	if aL&134217728 == 0 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM != 0 {
		goto O
	}
	aN = 0
	bx = Fn3338(m, b, r)
	a = m.M
	if bx < aN {
		goto P
	}
	aO = 19697544
Q:
	j = aO
	goto b
N:
	if aL&268435456 == 0 {
		goto R
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bA, 16924871)
	a = m.M
	j = bz
	goto b
O:
	by = Fn3339(m, i+16, aM, b, r)
	a = m.M
	j = by
	goto b
P:
	aO = aN
	goto Q
R:
	aP = 0
	bB = Fn524(m, i, h+4, aP)
	a = m.M
	if !(-1 < bB) {
		bC = *(*int32)(unsafe.Add(a, uint32(i+4)))
		bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
		*(*int32)(unsafe.Add(a, uint32(h))) = bD
		bE = *(*int32)(unsafe.Add(a, _consts[9]))
		bF = Fn4454(m, bE, 16920786, h)
		a = m.M
		j = aP
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aQ != 0 {
		goto S
	}
	Fn519(m, h+4)
	a = m.M
	aR = 0
	bG = Fn3338(m, b, r)
	a = m.M
	if bG < aR {
		goto T
	}
	aS = 19697544
U:
	j = aS
	goto b
S:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = Fn3339(m, bH, aQ, b, r)
	a = m.M
	Fn519(m, h+4)
	a = m.M
	j = bI
	goto b
T:
	aS = aR
	goto U
}
func Fn3491(m *base.Module, l0 int32) {
	a := m.M
	var B, b, f, C, D, c, E, F, l, n, o, G, g, H, p, I int32
	var h, q, r, J, s, K, L, t, u, i, v, j, N, k, w, O int32
	var e, x, d, P, Q, y, z, R, A int32
	B = m.G0
	b = B - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 == C {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
	if D&32 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	if c == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 == E {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
	if F&32 != 0 {
		goto h
	}
g:
	Fn1976(m, c)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = 0
a:
	m.G0 = b + 16
	return
b:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	G = Fn1938(m, f, b+12, b+8, b+4, o)
	a = m.M
	if G == 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g+16)))
	p = H & 3
	switch p + -1 {
	default:
	case 1:
		r = p
		goto k
	case 2:
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto d
	}
	if 1073741821 < h {
		goto m
	}
	q = h + 2
n:
	r = q
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = r
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = J + 16
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K & -4
o:
	L = Fn1938(m, f, b+12, b+8, b+4, 0)
	a = m.M
	if L != 0 {
		goto j
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if t < 1 {
		goto p
	}
	u = 0
	i = u
	v = u
	j = t
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	k = *(*int32)(unsafe.Add(a, uint32(N+i)))
	if k == 0 {
		e = j
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	e = O
e:
	x = v + 1
	if x < e {
		i = i + 4
		v = x
		j = e
		goto q
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	if d == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 == P {
		goto s
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
	if Q&32 != 0 {
		goto t
	}
s:
	Fn1976(m, d)
	a = m.M
t:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = 0
r:
	R = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 != R {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	if A == 0 {
		goto a
	}
	Fn4730(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto a
l:
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 == I {
		goto d
	}
	goto o
m:
	q = 1342177280
	goto n
}
func Fn3496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, b, H, ay, az, c, I, aA, i, aB, J, K, aC, aD, l, aE int32
	var L, n, e, N, O, q, P, Q, R, aF, S, w, T, aG, f, g int32
	var U, aH, aI, aJ, aK, aL, aM, aN, V, x, j, aO, W, X, Y, aP int32
	var aQ, aR, aS, aT, Z, aa, ab, aU, aV, aW, aX, aY, aZ, y, z, r int32
	var A, B, C, s, ac, t, u, a0, a1, a2, a3, a4, D, ad, a5, a6 int32
	var ae, a7, a8, a9, af, E, ag, ah, ba, bb, ai, F, aj, bc, k, bd int32
	var ak, al, be, bf, o, bg, am, p, h, an, ao, v, ap, aq, ar, bh int32
	var as, G, at, bi, d, au, av int32
	var bj, bk, bl, bm, aw int64
	_, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aQ, aS, aV, aX, bb, bf, bg, bh
	ax = m.G0
	b = ax - 48
	m.G0 = b
	H = l1 + 8
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn4133(m, b+24, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if az == 0 {
		goto p
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
g:
	m.G0 = b + 48
	return
p:
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 0
	aA = m.G0
	i = aA - 16
	m.G0 = i
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	J = 1
	K = Fn3396(m, aB, i+12, I, I, J, J)
	a = m.M
	if K != -2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 16880458
	aC = *(*int32)(unsafe.Add(a, _consts[63]))
	aD = Fn4454(m, aC, 16834625, i)
	a = m.M
	f = -1
a:
	m.G0 = i + 16
	if -1 < f {
		goto r
	}
	Fn4903(m, l1)
	a = m.M
	ai = 16880734
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16880429
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	bm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	goto g
h:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = 0
	bc = m.G0
	k = bc - 16
	m.G0 = k
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[64])))
	ak = 1
	al = Fn3396(m, bd, k+12, aj, aj, ak, ak)
	a = m.M
	if al != -2 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16880458
	be = *(*int32)(unsafe.Add(a, _consts[63]))
	bf = Fn4454(m, be, 16834625, k)
	a = m.M
	d = -1
b:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	au = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(d) >> (uint(au) % 32))
	av = d >> (uint(au) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av & 16880604
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av & 16880453
	goto g
r:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	U = 1
	if g == 0 {
		x = U
		goto d
	}
	aH = Fn9553(m, g, 17219112)
	a = m.M
	if aH == 0 {
		x = U
		goto d
	}
	aI = Fn9553(m, g, 17219140)
	a = m.M
	if aI != 0 {
		goto u
	}
	j = 2
c:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	W = 0
	X = 1
	Y = Fn3396(m, aO, b+44, W, W, X, X)
	a = m.M
	if Y != -2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16880473
	aP = *(*int32)(unsafe.Add(a, _consts[63]))
	aQ = Fn4454(m, aP, 16834625, b)
	a = m.M
e:
	ai = 16937201
	goto s
q:
	l = -1
	if !(l < K) {
		aE = Fn4493(m)
		a = m.M
		f = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = Fn4105(m, L)
	a = m.M
	Fn2578(m, L)
	a = m.M
	if n == 0 {
		f = l
		goto a
	}
	e = Fn2348(m, n, 16898845)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto i
	}
	Fn2323(m, n)
	a = m.M
i:
	if e == 0 {
		f = l
		goto a
	}
	q = Fn3334(m, e, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	if q == 0 {
		goto w
	}
	R = Fn2583(m, q)
	a = m.M
	if R != 0 {
		goto x
	}
	Fn2582(m, q)
	a = m.M
	aF = Fn4493(m)
	a = m.M
w:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		f = l
		goto a
	}
	w = -1
	T = S + w
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		f = w
		goto a
	}
	Fn2323(m, e)
	a = m.M
	f = w
	goto a
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	Fn2578(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = R
	Fn2582(m, q)
	a = m.M
	f = 0
	goto a
d:
	j = x
	goto c
u:
	aJ = Fn9553(m, g, 17219204)
	a = m.M
	if aJ == 0 {
		j = 3
		goto c
	}
	aK = Fn9553(m, g, 17219236)
	a = m.M
	if aK == 0 {
		j = 4
		goto c
	}
	aL = Fn9553(m, g, 17219264)
	a = m.M
	if aL == 0 {
		j = 5
		goto c
	}
	aM = Fn9553(m, g, 17219332)
	a = m.M
	if aM == 0 {
		j = 6
		goto c
	}
	aN = Fn9553(m, g, 17219388)
	a = m.M
	if aN != 0 {
		goto y
	}
	V = 7
z:
	x = V
	goto d
y:
	V = 8
	goto z
v:
	if !(-1 < Y) {
		aR = *(*int32)(unsafe.Add(a, _consts[1]))
		aS = Fn1228(m, aR)
		a = m.M
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	Z = 0
	aa = 1
	ab = Fn3396(m, aT, b+40, Z, Z, aa, aa)
	a = m.M
	if ab != -2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16807575
	aU = *(*int32)(unsafe.Add(a, _consts[63]))
	aV = Fn4454(m, aU, 16834625, b+16)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2578(m, aY)
	a = m.M
	goto e
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	Fn2578(m, aZ)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = y
	z = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if r == 0 {
		t = z
		u = r
		goto f
	}
	if r != z&255 {
		t = z
		u = r
		goto f
	}
	A = y + 1
	B = 16980460
D:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if s == 0 {
		t = C
		u = s
		goto f
	}
	ac = 1
	if s == C&255 {
		A = A + ac
		B = B + ac
		goto D
	}
	t = C
	u = s
f:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = base.B2i32(u-t&255 == 0)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	Fn2578(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = j
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[57]))
	if c != a2 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	D = Fn2584(m, a3)
	a = m.M
	if D == 0 {
		ag = -1
		goto k
	}
	ad = Fn2584(m, a4)
	a = m.M
	if ad != 0 {
		goto E
	}
	Fn2578(m, D)
	a = m.M
	ah = -1
F:
	if -1 < ah {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = Fn1228(m, ba)
	a = m.M
	goto e
A:
	if -1 < ab {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = Fn1228(m, aW)
	a = m.M
	goto B
k:
	ah = ag
	goto F
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[71]))
	if a5 != 0 {
		goto l
	}
	a6 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[72]))
	if ae == a6 {
		goto l
	}
	Fn2578(m, ae)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = a7
l:
	a8 = *(*int32)(unsafe.Add(a, _consts[73]))
	if a8 != 0 {
		goto m
	}
	a9 = 0
	af = *(*int32)(unsafe.Add(a, _consts[74]))
	if af == a9 {
		goto m
	}
	Fn2578(m, af)
	a = m.M
m:
	E = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = D
	*(*int32)(unsafe.Add(a, _consts[74])) = ad
	*(*int32)(unsafe.Add(a, _consts[71])) = E
	*(*int32)(unsafe.Add(a, _consts[73])) = E
	ag = E
	goto k
t:
	o = -1
	if !(o < al) {
		bg = Fn4493(m)
		a = m.M
		d = o
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	p = Fn4105(m, am)
	a = m.M
	Fn2578(m, am)
	a = m.M
	if p == 0 {
		d = o
		goto b
	}
	h = Fn2348(m, p, 16898845)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto n
	}
	Fn2323(m, p)
	a = m.M
n:
	if h == 0 {
		d = o
		goto b
	}
	v = Fn3334(m, h, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto o
	}
	Fn2323(m, h)
	a = m.M
o:
	if v == 0 {
		goto G
	}
	ar = Fn2583(m, v)
	a = m.M
	if ar != 0 {
		goto H
	}
	Fn2582(m, v)
	a = m.M
	bh = Fn4493(m)
	a = m.M
G:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		d = o
		goto b
	}
	G = -1
	at = as + G
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		d = G
		goto b
	}
	Fn2323(m, h)
	a = m.M
	d = G
	goto b
H:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[64])))
	Fn2578(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[64]))) = ar
	Fn2582(m, v)
	a = m.M
	d = 0
	goto b
}
func Fn3532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aW, c, aX, aY, aZ, e, y, a0, a1, U, V, z, a2, g, W, X int32
	var Y, k, Z, aa, ab, ac, A, ad, ae, B, C, af, a3, ag, ah, d int32
	var l, ai, n, aj, D, ak, al, E, am, an, F, ao, ap, aq, G, ar int32
	var o, h, b, a4, a5, a6, p, as, at, H, I, au, a7, av, J, aw int32
	var ax, a8, ay, K, az, aA, a9, aB, q, ba, i, r, aC, bb, aD, L int32
	var N, aE, bc, aF, O, P, aG, bd, aH, s, t, aI, be, f, bf, j int32
	var aJ, u, aK, v, aL, Q, aM, aN, R, aO, aP, w, aQ, S, aR, aS int32
	var T, aT, x, aU, aV int32
	var bg, bh int64
	aW = m.G0
	c = aW - 16
	m.G0 = c
	switch l0 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = aZ
f:
	y = c + 4
	if 1114111 < uint32(e) {
		U = 0
		goto n
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[75]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<8|e&127<<1)+uint32(_consts[76]))))
	U = a1
n:
	V = U << 4
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[77])))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[78]))))
	if a2&64 == 0 {
		goto o
	}
	g = z >> 24
	if g < 1 {
		goto g
	}
	W = g & 3
	X = z & 65535 << 2
	if uint32(g) < 4 {
		ad = 0
		goto p
	}
	Y = 0
	k = Y
	Z = Y
q:
	aa = y + k
	ab = X + 17119552 + k
	bg = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = bg
	ac = 8
	bh = *(*int64)(unsafe.Add(a, uint32(ab+ac)))
	*(*int64)(unsafe.Add(a, uint32(aa+ac))) = bh
	A = Z + 4
	if g&2147483644 != A {
		k = k + 16
		Z = A
		goto q
	}
	if W == 0 {
		goto g
	}
	ad = A
p:
	ae = ad << 2
	B = ae + X + 17119552
	C = y + ae
	af = W
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	ag = 4
	ah = af + -1
	if ah != 0 {
		B = B + ag
		C = C + ag
		af = ah
		goto r
	}
g:
	d = g
s:
	if 1 <= d {
		goto t
	}
	o = 0
h:
	if l2 < 2 {
		aV = o
		goto i
	}
	h = o
	b = 1
u:
	switch l0 + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+b<<2)))
	p = a6
j:
	as = c + 4
	if p != 931 {
		goto x
	}
	at = -1
	H = b + at
	switch l0 + at {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if H < 0 {
		goto a
	}
	K = b<<2 + l1 + -4
	az = b
A:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	a9 = Fn3288(m, aA)
	a = m.M
	if a9 == 0 {
		q = aA
		goto d
	}
	aB = az + -1
	if aB < 1 {
		goto a
	}
	K = K + -4
	az = aB
	goto A
m:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = aY
	goto f
l:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = aX
	goto f
t:
	if d == 1 {
		ao = 0
		goto B
	}
	l = c + 4
	ai = 0
	n = l3
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(D) < uint32(aj) {
		goto D
	}
	ak = D
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ak
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(E) < uint32(al) {
		goto F
	}
	am = E
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = am
	*(*int32)(unsafe.Add(a, uint32(n+4))) = E
	an = 8
	F = ai + 2
	if d&2147483646 != F {
		l = l + an
		ai = F
		n = n + an
		goto C
	}
	if d&1 == 0 {
		o = d
		goto h
	}
	ao = F
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	aq = ao << 2
	G = *(*int32)(unsafe.Add(a, uint32(c+4+aq)))
	if uint32(G) < uint32(ap) {
		goto H
	}
	ar = G
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar
	*(*int32)(unsafe.Add(a, uint32(l3+aq))) = G
	o = d
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(y))) = z + e
	d = 1
	goto s
D:
	ak = aj
	goto E
F:
	am = al
	goto G
H:
	ar = ap
	goto I
i:
	m.G0 = c + 16
	return aV
J:
	aV = x
	goto i
w:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+b<<1))))
	p = a5
	goto j
v:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	p = a4
	goto j
e:
	aU = b + 1
	if aU != l2 {
		h = x
		b = aU
		goto u
	}
	goto J
k:
	if j < 1 {
		x = h
		goto e
	}
	if j == 1 {
		S = h
		aR = 0
		goto K
	}
	aJ = 0
	u = l3 + h<<2
	aK = aJ
	v = c + 4
L:
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(Q) < uint32(aL) {
		goto M
	}
	aM = Q
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aM
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	R = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(R) < uint32(aN) {
		goto O
	}
	aO = R
P:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aO
	*(*int32)(unsafe.Add(a, uint32(u+4))) = R
	aP = 8
	w = aK + -2
	if aJ-j&2147483646 != w {
		u = u + aP
		aK = w
		v = v + aP
		goto L
	}
	aQ = h - w
	if j&1 == 0 {
		x = aQ
		goto e
	}
	S = aQ
	aR = 0 - w
K:
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	T = *(*int32)(unsafe.Add(a, uint32(c+4+aR<<2)))
	if uint32(T) < uint32(aS) {
		goto Q
	}
	aT = T
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aT
	*(*int32)(unsafe.Add(a, uint32(l3+S<<2))) = T
	x = S + 1
	goto e
x:
	bf = Fn3283(m, p, as)
	a = m.M
	j = bf
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(as))) = f
	j = 1
	goto k
a:
	f = 963
	goto b
d:
	ba = Fn3287(m, q)
	a = m.M
	if ba == 0 {
		goto a
	}
	i = b + 1
	if l2 <= i {
		s = q
		t = i
		goto c
	}
	switch l0 + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	O = b<<2 + l1 + 4
	P = i
U:
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	bd = Fn3288(m, aG)
	a = m.M
	if bd == 0 {
		s = aG
		t = P
		goto c
	}
	aH = P + 1
	if l2 == aH {
		f = 962
		goto b
	}
	O = O + 4
	P = aH
	goto U
V:
	J = b<<1 + l1 + -2
	aw = b
W:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	a8 = Fn3288(m, ax)
	a = m.M
	if a8 == 0 {
		q = ax
		goto d
	}
	ay = aw + -1
	if ay < 1 {
		goto a
	}
	J = J + -2
	aw = ay
	goto W
X:
	I = b
Y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+I))))
	a7 = Fn3288(m, au)
	a = m.M
	if a7 == 0 {
		q = au
		goto d
	}
	av = I + -1
	if av < 1 {
		goto a
	}
	I = av
	goto Y
y:
	if H < 0 {
		goto a
	}
	goto X
z:
	if H < 0 {
		goto a
	}
	goto V
c:
	aI = 962
	if t == l2 {
		f = aI
		goto b
	}
	be = Fn3287(m, s)
	a = m.M
	if be == 0 {
		f = aI
		goto b
	}
	goto a
T:
	L = b<<1 + l1 + 2
	N = i
Z:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bc = Fn3288(m, aE)
	a = m.M
	if bc == 0 {
		s = aE
		t = N
		goto c
	}
	aF = N + 1
	if l2 != aF {
		L = L + 2
		N = aF
		goto Z
	}
	f = 962
	goto b
S:
	r = i
aa:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	bb = Fn3288(m, aC)
	a = m.M
	if bb == 0 {
		s = aC
		t = r
		goto c
	}
	aD = r + 1
	if l2 != aD {
		r = aD
		goto aa
	}
	f = 962
	goto b
M:
	aM = aL
	goto N
O:
	aO = aN
	goto P
Q:
	aT = aS
	goto R
}
func Fn3533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, ah, K, l, u, L, ai, N, v, aj, ak, c, al, am, e, n int32
	var O, w, P, Q, R, x, o, p, q, r, f, an, ao, ap, b, aq int32
	var S, T, ar, as, y, at, au, av, aw, d, z, U, ax, g, s, V int32
	var t, W, h, i, ay, X, az, aA, aB, Y, A, Z, j, k, aC, aa int32
	var aD, ab, aE, aF, ac, B, ad, C, D, E, aG, ae, af, F, G, H int32
	var aH, ag, I int32
	J = 0
	ah = m.G0
	K = 16
	l = ah - K
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	u = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	if u&32 == J {
		goto f
	}
	if u&64 != 0 {
		goto g
	}
	L = 28
h:
	N = l0 + L
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(v) < 178956971 {
		goto j
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ak, 16876393)
	a = m.M
	I = aj
d:
	m.G0 = l + 16
	return I
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	N = ai
	goto i
g:
	L = 20
	goto h
j:
	c = Fn2579(m, v*12)
	a = m.M
	if c == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[1]))
		am = Fn1228(m, al)
		a = m.M
		I = am
		goto d
	}
	e = m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(uint32(u)>>2)&7, N, v, c, l+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if e != 0 {
		goto k
	}
	d = 19697544
a:
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if z&32 == 0 {
		goto l
	}
	if z&64 != 0 {
		goto m
	}
	U = 28
n:
	g = d + U
o:
	s = c + e<<2
	V = 2
	t = e << (uint(V) % 32)
	switch int32(uint32(z)>>(uint(V)%32))&7 + -1 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	W = c + t&-16
	if uint32(c) < uint32(W) {
		goto s
	}
	af = g
	F = c
t:
	if uint32(s) <= uint32(F) {
		goto b
	}
	G = af
	H = F
u:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aH)
	ag = H + 4
	if uint32(ag) < uint32(s) {
		G = G + 1
		H = ag
		goto u
	}
b:
	Fn2582(m, c)
	a = m.M
	I = d
	goto d
k:
	if 128 <= uint32(n) {
		goto v
	}
	O = 1
	o = 20
	p = O
	q = 0
	r = 64
	f = O
c:
	if -1 < e {
		goto w
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ao, 16782917)
	a = m.M
	d = an
	goto a
x:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aw, 16782867)
	a = m.M
	d = av
	goto a
v:
	w = 28
	if !(256 <= uint32(n)) {
		P = 1
		Q = 0
		o = w
		p = P
		q = Q
		r = Q
		f = P
		goto c
	}
	if !(65536 <= uint32(n)) {
		R = 0
		o = w
		p = R
		q = 1
		r = R
		f = 2
		goto c
	}
	if 1114112 <= uint32(n) {
		goto x
	}
	x = 0
	o = w
	p = x
	q = x
	r = x
	f = 4
	goto c
w:
	if !(uint32(e) < uint32(int32(uint32(o^2147483647)>>(uint(base.I32_ctz(f))%32)))) {
		ap = Fn4493(m)
		a = m.M
		d = ap
		goto a
	}
	b = Fn2589(m, o+f*(e+1))
	a = m.M
	if b == 0 {
		aq = Fn4493(m)
		a = m.M
		d = aq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	S = *(*int32)(unsafe.Add(a, _consts[79]))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = S + 1
y:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	T = b + 16
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ar&-256 | f<<2 | r | 32
	if !(127 < uint32(n)) {
		as = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+e))) = uint8(as)
		d = b
		goto a
	}
	y = b + 28
	if p != 0 {
		at = 0
		*(*uint8)(unsafe.Add(a, uint32(y+e))) = uint8(at)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		d = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if q != 0 {
		au = 0
		*(*uint16)(unsafe.Add(a, uint32(y+e<<1))) = uint16(au)
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y+e<<2))) = 0
	d = b
	goto a
l:
	ax = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = ax
	goto o
m:
	U = 20
	goto n
e:
	if uint32(s) <= uint32(C) {
		goto b
	}
	D = ad
	E = C
z:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(aG)
	ae = E + 4
	if uint32(ae) < uint32(s) {
		D = D + 2
		E = ae
		goto z
	}
	goto b
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if t == 0 {
		goto b
	}
	base.MemoryCopy(m, g, c, t)
	goto b
p:
	Z = c + t&-16
	if uint32(c) < uint32(Z) {
		goto A
	}
	ad = g
	C = c
	goto e
s:
	h = g
	i = c
B:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ay)
	X = 4
	az = *(*int32)(unsafe.Add(a, uint32(i+X)))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(aB)
	Y = h + X
	A = i + 16
	if uint32(A) < uint32(W) {
		h = Y
		i = A
		goto B
	}
	af = Y
	F = A
	goto t
A:
	j = g
	k = c
C:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aC)
	aa = 4
	aD = *(*int32)(unsafe.Add(a, uint32(k+aa)))
	*(*uint16)(unsafe.Add(a, uint32(j+2))) = uint16(aD)
	ab = 8
	aE = *(*int32)(unsafe.Add(a, uint32(k+ab)))
	*(*uint16)(unsafe.Add(a, uint32(j+aa))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*uint16)(unsafe.Add(a, uint32(j+6))) = uint16(aF)
	ac = j + ab
	B = k + 16
	if uint32(B) < uint32(Z) {
		j = ac
		k = B
		goto C
	}
	ad = ac
	C = B
	goto e
}
func Fn3605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, j, aB, C, D, E, F, o, p, aC, q, b, aD, k, aE, G int32
	var r, s, H, I, J, t, K, aF, L, u, v, N, O, P, Q, aG int32
	var aH, R, aI, i, S, l, aJ, T, U, f, n, V, W, w, x, X int32
	var Y, Z, aa, ab, h, ac, ad, aK, ae, af, ag, y, z, ah, aL, ai int32
	var aj, aM, ak, aN, al, am, an, aO, aP, aQ, aR, g, c, aS, ao, ap int32
	var aq, A, B, ar, aT, as, at, aU, au, aV, av, aw, ax, aW, aX, aY int32
	var aZ, d, ay, az, e int32
	aA = m.G0
	j = aA - 16
	m.G0 = j
	if l1 != 19619644 {
		goto q
	}
	b = 19619832
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aD != 1 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if aE < 0 {
		goto d
	}
	if k == 19633548 {
		goto d
	}
	if k == 19600108 {
		goto d
	}
	G = 19600108
	r = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if r != 0 {
		goto t
	}
	s = k
u:
	if s != G {
		goto v
	}
	v = 1
g:
	if v != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if N == 19648964 {
		goto d
	}
	if N != 19642872 {
		goto w
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		c = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 1
	c = b
h:
	aS = Fn2347(m, c)
	a = m.M
	if aS != -1 {
		goto x
	}
	Fn4479(m)
	a = m.M
	ao = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		goto y
	}
	aq = 0
	A = Fn1692(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	if A != 0 {
		as = A
		goto i
	}
	d = aq
b:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		e = d
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		e = d
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = d
a:
	m.G0 = j + 16
	return e
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aB != 19648964 {
		b = l1
		goto r
	}
	C = 1
	D = 8
	E = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	F = *(*int32)(unsafe.Add(a, uint32(E+D)))
	if F < C {
		e = C
		goto a
	}
	o = E + 16
	p = F + -1
z:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn3605(m, l0, aC)
	a = m.M
	if q == 0 {
		e = q
		goto a
	}
	if p != 0 {
		o = o + 4
		p = p + -1
		goto z
	}
	e = q
	goto a
s:
	aK = Fn2347(m, b)
	a = m.M
	if aK != -1 {
		goto A
	}
	Fn4479(m)
	a = m.M
	ae = l0 + 8
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		goto B
	}
	ag = 0
	y = Fn1692(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	if y != 0 {
		ai = y
		goto j
	}
	g = ag
c:
	e = g
	goto a
w:
	P = 16995922
	Q = Fn9540(m, P)
	a = m.M
	if -1 < Q {
		goto C
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aH, 16876201)
	a = m.M
	i = aG
D:
	if i != 0 {
		goto E
	}
	e = 0
	goto a
f:
	v = u
	goto g
t:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if J < 1 {
		u = I
		goto f
	}
	t = r + 16
	K = J
F:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if aF == G {
		goto G
	}
	L = K + -1
	if L == 0 {
		u = I
		goto f
	}
	t = t + 4
	K = L
	goto F
H:
	u = 0
	goto f
v:
	H = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if H != 0 {
		s = H
		goto u
	}
	goto H
G:
	v = 1
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	S = 0
	l = Fn3310(m, 16879333)
	a = m.M
	if l != 0 {
		goto I
	}
	f = 0
J:
	if f == 0 {
		h = S
		goto e
	}
	n = Fn2348(m, f, 16872422)
	a = m.M
	if n != 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		h = S
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	w = 0
	if W == w {
		ab = w
		goto k
	}
	h = w
e:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto l
	}
	Fn2323(m, i)
	a = m.M
l:
	if h != 0 {
		c = h
		goto h
	}
	e = 0
	goto a
C:
	R = 0
	aI = Fn3308(m, P, Q, 1, R, R)
	a = m.M
	i = aI
	goto D
I:
	aJ = Fn4799(m, l)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto m
	}
	Fn2323(m, l)
	a = m.M
m:
	f = aJ
	goto J
k:
	Fn2323(m, f)
	a = m.M
	h = ab
	goto e
K:
	x = Fn899(m, n, j+8, 2, 0)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto n
	}
	Fn2323(m, n)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		h = x
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		h = x
		goto e
	}
	ab = x
	goto k
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = Fn1701(m, aQ, b)
	a = m.M
	g = base.B2i32(aR == 0)
	goto c
A:
	ak = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2687(m, aN, b)
	a = m.M
	if al < ak {
		g = ak
		goto c
	}
	am = 1
	if al == am {
		g = am
		goto c
	}
	an = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = Fn2690(m, aO, b)
	a = m.M
	if aP < an {
		g = an
		goto c
	}
	goto o
j:
	aj = 0
	aM = Fn1701(m, ai, b)
	a = m.M
	if aj <= aM {
		goto o
	}
	g = aj
	goto c
B:
	z = Fn597(m, af, b)
	a = m.M
	ah = base.B2i32(-1 < z)
	if z < 0 {
		g = ah
		goto c
	}
	if z == 1 {
		g = ah
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = aL
	goto j
p:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = Fn1701(m, aY, c)
	a = m.M
	d = base.B2i32(aZ == 0)
	goto b
x:
	au = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = Fn2687(m, aV, c)
	a = m.M
	if av < au {
		d = au
		goto b
	}
	aw = 1
	if av == aw {
		d = aw
		goto b
	}
	ax = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = Fn2690(m, aW, c)
	a = m.M
	if aX < ax {
		d = ax
		goto b
	}
	goto p
i:
	at = 0
	aU = Fn1701(m, as, c)
	a = m.M
	if at <= aU {
		goto p
	}
	d = at
	goto b
y:
	B = Fn597(m, ap, c)
	a = m.M
	ar = base.B2i32(-1 < B)
	if B < 0 {
		d = ar
		goto b
	}
	if B == 1 {
		d = ar
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = aT
	goto i
}
func Fn3859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, as, b, i, C, at, o, D, au, av, aw, ax, ay, u, az int32
	var aA, E, aB, aC, v, d, aD, j, aE, aF, F, G, aG, k, aH, aI int32
	var H, I, w, f, J, p, q, aJ, aK, K, c, L, N, O, aL, P int32
	var Q, R, S, T, x, U, aM, V, aN, e, r, W, aO, aP, X, Y int32
	var Z, aQ, aa, ab, ac, s, t, aR, aS, ad, g, ae, af, ag, ah, y int32
	var ai, aT, aj, aU, z, h, aV, aW, ak, al, aX, l, aY, aZ, am, an int32
	var n, ao, ap, aq, ar int32
	_, _ = ax, aB
	if l1 == 0 {
		return 19619644
	}
	A = 16855291
	B = 0
	as = m.G0
	b = as - 112
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(C) <= uint32(b) {
		u = B
		goto e
	}
	if uint32(b) < uint32(C+-16384) {
		u = B
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(b) < uint32(at) {
		goto m
	}
	o = i + 44
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	av = base.I32_div_s(au-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = Fn4459(m, i, aw, 16832682, b+16)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + -1
n:
	u = base.B2i32(D == 0)
e:
	m.G0 = b + 112
	if u != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+672)))
	v = 0
	d = Fn2865(m, aC, v, v)
	a = m.M
	if d == v {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3825(m, l0, aD)
	a = m.M
	if j == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	aF = Fn2355(m, d, aE, j)
	a = m.M
	if aF == -1 {
		n = j
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = Fn3825(m, l0, aG)
	a = m.M
	if k == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+776)))
	aI = Fn2355(m, d, aH, k)
	a = m.M
	if aI == -1 {
		n = k
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if w == 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if -1 < f {
		goto p
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	e = 0
h:
	if e == 0 {
		goto a
	}
	if f < 1 {
		h = e
		goto d
	}
	r = 0
	W = f
q:
	aO = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+r)))
	X = Fn3825(m, l0, aP)
	a = m.M
	if X != 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	return 0
m:
	az = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	aA = base.I32_div_s(az-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	E = b + 32
	aB = Fn9512(m, E, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto a
	}
	Fn2323(m, n)
	a = m.M
	goto a
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	aW = Fn2355(m, d, aV, h)
	a = m.M
	if aW == -1 {
		n = h
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	l = Fn1784(m, aX)
	a = m.M
	if l == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+764)))
	aZ = Fn2355(m, d, aY, l)
	a = m.M
	if aZ == -1 {
		n = l
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	return d
o:
	ab = 0
	ac = 0
	s = *(*int32)(unsafe.Add(a, _consts[19]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	if t == ac {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52]))) = aS + -1
	Fn2386(m, t)
	a = m.M
	g = t
t:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	ae = *(*int32)(unsafe.Add(a, _consts[19]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = g + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	ai = g + -4
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aT&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ab
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ab
	aj = ae + 3824
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	z = g
u:
	if z == 0 {
		goto a
	}
	h = z
	goto d
p:
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	if q == J {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52]))) = aK + -1
	Fn2386(m, q)
	a = m.M
	c = q
w:
	if f != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
y:
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	x = c + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	U = c + -4
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aM&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	V = Q + 3824
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	e = c
	goto h
k:
	e = P
	goto h
v:
	K = Fn4588(m, 19608672)
	a = m.M
	if K == 0 {
		P = J
		goto k
	}
	c = K
	goto w
x:
	L = Fn2580(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = L
	if L != 0 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	aL = Fn4493(m)
	a = m.M
	P = aL
	goto k
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(aQ+r))) = X
	aa = W + -1
	if aa != 0 {
		r = r + 4
		W = aa
		goto q
	}
	h = e
	goto d
z:
	z = ac
	goto u
s:
	ad = Fn4588(m, 19608672)
	a = m.M
	if ad == 0 {
		goto z
	}
	g = ad
	goto t
}
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, c, t, u, e, v, w, f, x, y, g, z, A, h, B int32
	var C, i, D, E, j, F, G, k, H, I, l, J, K, n, L, N int32
	var o, O, P, p, Q, R, q, S, T, r, U, V, b int32
	_ = V
	s = m.G0
	d = 16
	c = s - d
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn614(m, u, l1, t)
	a = m.M
	switch e + 1 {
	case 0:
		b = e
	case 1:
		v = *(*int32)(unsafe.Add(a, uint32(l0+488)))
		w = *(*int32)(unsafe.Add(a, _consts[1]))
		f = Fn614(m, w, l1, v)
		a = m.M
		switch f + 1 {
		case 0:
			b = f
		case 1:
			x = *(*int32)(unsafe.Add(a, uint32(l0+380)))
			y = *(*int32)(unsafe.Add(a, _consts[1]))
			g = Fn614(m, y, l1, x)
			a = m.M
			switch g + 1 {
			case 0:
				b = g
			case 1:
				z = *(*int32)(unsafe.Add(a, uint32(l0+324)))
				A = *(*int32)(unsafe.Add(a, _consts[1]))
				h = Fn614(m, A, l1, z)
				a = m.M
				switch h + 1 {
				case 0:
					b = h
				case 1:
					B = *(*int32)(unsafe.Add(a, uint32(l0+144)))
					C = *(*int32)(unsafe.Add(a, _consts[1]))
					i = Fn614(m, C, l1, B)
					a = m.M
					switch i + 1 {
					case 0:
						b = i
					case 1:
						D = *(*int32)(unsafe.Add(a, uint32(l0+368)))
						E = *(*int32)(unsafe.Add(a, _consts[1]))
						j = Fn614(m, E, l1, D)
						a = m.M
						switch j + 1 {
						case 0:
							b = j
						case 1:
							F = *(*int32)(unsafe.Add(a, uint32(l0+440)))
							G = *(*int32)(unsafe.Add(a, _consts[1]))
							k = Fn614(m, G, l1, F)
							a = m.M
							switch k + 1 {
							case 0:
								b = k
							case 1:
								H = *(*int32)(unsafe.Add(a, uint32(l0+280)))
								I = *(*int32)(unsafe.Add(a, _consts[1]))
								l = Fn614(m, I, l1, H)
								a = m.M
								switch l + 1 {
								case 0:
									b = l
								case 1:
									J = *(*int32)(unsafe.Add(a, uint32(l0+448)))
									K = *(*int32)(unsafe.Add(a, _consts[1]))
									n = Fn614(m, K, l1, J)
									a = m.M
									switch n + 1 {
									case 0:
										b = n
									case 1:
										L = *(*int32)(unsafe.Add(a, uint32(l0+80)))
										N = *(*int32)(unsafe.Add(a, _consts[1]))
										o = Fn614(m, N, l1, L)
										a = m.M
										switch o + 1 {
										case 0:
											b = o
										case 1:
											O = *(*int32)(unsafe.Add(a, uint32(l0+88)))
											P = *(*int32)(unsafe.Add(a, _consts[1]))
											p = Fn614(m, P, l1, O)
											a = m.M
											switch p + 1 {
											case 0:
												b = p
											case 1:
												Q = *(*int32)(unsafe.Add(a, uint32(l0+72)))
												R = *(*int32)(unsafe.Add(a, _consts[1]))
												q = Fn614(m, R, l1, Q)
												a = m.M
												switch q + 1 {
												case 0:
													b = q
												case 1:
													S = *(*int32)(unsafe.Add(a, uint32(l0+172)))
													T = *(*int32)(unsafe.Add(a, _consts[1]))
													r = Fn614(m, T, l1, S)
													a = m.M
													switch r + 1 {
													case 0:
														b = r
													case 1:
														*(*int32)(unsafe.Add(a, uint32(c))) = l1
														U = *(*int32)(unsafe.Add(a, _consts[9]))
														V = Fn4454(m, U, 16958945, c)
														a = m.M
														b = -1
													default:
														*(*int32)(unsafe.Add(a, uint32(l2))) = 13
														b = 0
													}
												default:
													*(*int32)(unsafe.Add(a, uint32(l2))) = 12
													b = 0
												}
											default:
												*(*int32)(unsafe.Add(a, uint32(l2))) = 11
												b = 0
											}
										default:
											*(*int32)(unsafe.Add(a, uint32(l2))) = 10
											b = 0
										}
									default:
										*(*int32)(unsafe.Add(a, uint32(l2))) = 9
										b = 0
									}
								default:
									*(*int32)(unsafe.Add(a, uint32(l2))) = 8
									b = 0
								}
							default:
								*(*int32)(unsafe.Add(a, uint32(l2))) = 7
								b = 0
							}
						default:
							*(*int32)(unsafe.Add(a, uint32(l2))) = 6
							b = 0
						}
					default:
						*(*int32)(unsafe.Add(a, uint32(l2))) = 5
						b = 0
					}
				default:
					*(*int32)(unsafe.Add(a, uint32(l2))) = 4
					b = 0
				}
			default:
				*(*int32)(unsafe.Add(a, uint32(l2))) = 3
				b = 0
			}
		default:
			*(*int32)(unsafe.Add(a, uint32(l2))) = 2
			b = 0
		}
	default:
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		b = 0
	}
	m.G0 = c + 16
	return b
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, j, af, ag, s, ah, h, z, A, ai, c, aj, n, ak int32
	var al, am, an, ao, B, ap, C, aq, ar, D, as, at, t, au, o, E int32
	var F, av, aw, f, G, H, i, I, J, ax, d, ay, p, az, aA, aB int32
	var aC, aD, K, aE, L, aF, aG, N, aH, aI, u, aJ, q, O, P, Q int32
	var aK, aL, R, S, k, T, U, aM, aN, e, V, v, w, W, X, Y int32
	var Z, aa, aO, aP, ab, l, r, ac, x, ad, g int32
	_, _, _, _ = ao, as, aD, aH
	y = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	j = -1
	af = *(*int32)(unsafe.Add(a, uint32(l0+676)))
	ag = Fn2340(m, l1, af, b+12)
	a = m.M
	if ag < y {
		g = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ah, 16867379)
	a = m.M
	g = j
a:
	m.G0 = b + 16
	return g
h:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(z) <= uint32(b) {
		t = s
		goto f
	}
	if uint32(b) < uint32(z+-16384) {
		t = s
		goto f
	}
	A = 16909231
	ai = m.G0
	c = ai - 112
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if uint32(c) < uint32(aj) {
		goto i
	}
	n = h + 44
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak != 0 {
		C = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	al = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	am = base.I32_div_s(al-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = Fn4459(m, h, an, 16832682, c+16)
	a = m.M
	B = -1
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + B
	C = B
j:
	m.G0 = c + 112
	if C != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = at
f:
	au = Fn3831(m, l0, t, b+8, l3)
	a = m.M
	if au != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	av = *(*int32)(unsafe.Add(a, uint32(l0+876)))
	aw = Fn2340(m, l1, av, b+12)
	a = m.M
	if aw < 0 {
		g = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto k
	}
	if f != 19619644 {
		goto l
	}
k:
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aK, 16867333)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		g = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		g = j
		goto a
	}
	x = -1
	ad = ac + x
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		g = x
		goto a
	}
	Fn2323(m, r)
	a = m.M
	g = x
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l+4))) = aL
	g = 0
	goto a
i:
	aq = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	ar = base.I32_div_s(aq-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	D = c + 32
	as = Fn9512(m, D, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(I) <= uint32(b) {
		u = f
		goto g
	}
	if uint32(b) < uint32(I+-16384) {
		u = f
		goto g
	}
	J = 16909231
	ax = m.G0
	d = ax - 112
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(d) < uint32(ay) {
		goto p
	}
	p = i + 44
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		L = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	aA = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	aB = base.I32_div_s(aA-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = Fn4459(m, i, aC, 16832682, d+16)
	a = m.M
	K = -1
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aE + K
	L = K
q:
	m.G0 = d + 112
	if L != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = aI
g:
	aJ = Fn3831(m, l0, u, b+4, l3)
	a = m.M
	if aJ != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto c
	}
	Fn2323(m, q)
	a = m.M
	goto c
p:
	aF = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	aG = base.I32_div_s(aF-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	N = d + 32
	aH = Fn9512(m, N, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = 8
	S = 4
	k = *(*int32)(unsafe.Add(a, uint32(l3+S)))
	T = *(*int32)(unsafe.Add(a, uint32(k+S)))
	U = T + R
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aM) < uint32(U) {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	W = k
	X = T
	Y = U
	Z = aN
s:
	*(*int32)(unsafe.Add(a, uint32(W+4))) = Y
	aa = Z + X
	if aa != 0 {
		goto t
	}
u:
	aO = Fn4493(m)
	a = m.M
	l = aO
v:
	if l != 0 {
		goto o
	}
	goto n
t:
	aP = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if ab == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = ab
w:
	l = aa
	goto v
r:
	e = Fn2579(m, 8208)
	a = m.M
	if e == 0 {
		goto u
	}
	V = 8
	*(*int32)(unsafe.Add(a, uint32(e+V))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 8192
	v = e + 16
	*(*int32)(unsafe.Add(a, uint32(e+12))) = v
	*(*int32)(unsafe.Add(a, uint32(k+V))) = e
	w = (e+23)&-8 - v
	*(*int32)(unsafe.Add(a, uint32(e+4))) = w
	W = e
	X = w
	Y = w + R
	Z = v
	goto s
}
func Fn4084(m *base.Module) int32 {
	a := m.M
	var am, x, y, d, z, an, ao, A, ap, B, aq, ar, g, C, D, h int32
	var as, p, at, E, au, q, F, r, G, av, i, aw, s, H, I, j int32
	var l, J, K, L, t, k, N, O, P, Q, ax, R, b, ay, az, n int32
	var o, aA, aB, S, e, T, U, V, W, X, u, Y, aC, Z, aD, c int32
	var aa, ab, ac, aE, aF, aG, aH, v, aI, aJ, aK, aL, w, ad, ae, af int32
	var aM, aN, aO, aP, ag, ah, ai, aQ, aR, aS, aT, aj, ak, al, aU, aV int32
	var aW, aX, f int32
	_, _, _, _ = aF, aN, aR, aV
	am = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(x+56)))
	if y == am {
		goto q
	}
	d = y
r:
	z = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < z {
		goto s
	}
	if z == 1 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ao & -2
	ap = *(*int32)(unsafe.Add(a, uint32(A+120)))
	if uint32(A+ap<<1+128) <= uint32(an) {
		goto f
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if B != 0 {
		d = B
		goto r
	}
q:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	g = Fn3310(m, 16784559)
	a = m.M
	if g == aq {
		goto c
	}
	Fn4458(m, x, ar, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	return 0
f:
	h = 0
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	p = as & -2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p+24))))
	if at&1 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if E < 1 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(p+76)))
	q = au + 16
	F = E
	r = d + 40
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G&16 == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	i = av & -2
	if i == 0 {
		goto d
	}
	if G&64 == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aw != 19576648 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if s == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H < 1073741824 {
		j = H
		l = s
		goto i
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if O != 0 {
		Q = O
		goto j
	}
	P = Fn4552(m, d)
	a = m.M
	if P != 0 {
		Q = P
		goto j
	}
	b = 0
e:
	if b == 0 {
		f = h
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ay == 19604592 {
		goto u
	}
	return b
a:
	return f
k:
	b = R
	goto e
g:
	K = d + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		k = L
		goto l
	}
	t = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	if t != 0 {
		k = t
		goto l
	}
	b = 0
	goto e
d:
	J = F + -1
	if J != 0 {
		q = q + 1
		F = J
		r = r + 4
		goto t
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l))) = j + 1
	if 1073741822 < j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	if j != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto b
	}
	j = I
	l = i
	goto i
l:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		R = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	b = k
	goto e
j:
	ax = Fn1504(m, Q)
	a = m.M
	R = ax
	goto k
u:
	az = 0
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	if o == az {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))) = aB + -1
	Fn2386(m, o)
	a = m.M
	e = o
w:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[19]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = e + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = u
	Y = e + -4
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aC&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = T
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = T
	Z = U + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	c = e
x:
	if c != 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		f = h
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		f = h
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[82]))
	if ac == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, _consts[83]))
	aF = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, aE)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	m.T0[aH].(func(*base.Module, int32))(m, b)
	a = m.M
	return 0
y:
	if c == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aI&536870912 != 0 {
		goto B
	}
A:
	if v == 19614240 {
		goto C
	}
	aJ = Fn2866(m, v, 19614240)
	a = m.M
	if aJ == 0 {
		goto m
	}
C:
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aK, 16789825)
	a = m.M
	w = -1
n:
	if -1 < w {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[82]))
	if af == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, _consts[83]))
	aN = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, aM)
	a = m.M
E:
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+24)))
	m.T0[aP].(func(*base.Module, int32))(m, c)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		f = h
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		f = h
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	if ai == 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[83]))
	aR = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, aQ)
	a = m.M
F:
	aS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+24)))
	m.T0[aT].(func(*base.Module, int32))(m, b)
	a = m.M
	return 0
v:
	S = Fn4588(m, 19611248)
	a = m.M
	if S != 0 {
		e = S
		goto w
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto x
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, _consts[82]))
	if al == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, _consts[83]))
	aV = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, aU)
	a = m.M
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	m.T0[aX].(func(*base.Module, int32))(m, b)
	a = m.M
p:
	f = c
	goto a
B:
	aL = Fn1983(m, c, b, 1, 0)
	a = m.M
	w = aL
	goto n
m:
	Fn4503(m, 16937485, 4369)
	a = m.M
	w = -1
	goto n
}
func Fn4161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, b, bH, bI, au, bJ, p, bK, bL, av, bM, q, bN, bO, aw, bP int32
	var r, bQ, s, bR, d, ax, t, ay, bS, az, bT, O, aA, aB, P, aC int32
	var bU, bV, aD, bW, Q, u, aE, bX, aF, g, aG, R, bY, bZ, aH, b0 int32
	var aI, aJ, v, S, b1, T, w, aK, b2, aL, h, aM, U, b3, b4, aN int32
	var b5, aO, aP, x, V, b6, W, y, aQ, aR, b7, aS, i, aT, X, b8 int32
	var b9, aU, ca, aV, aW, z, Y, cb, Z, cc, A, aX, cd, aY, j, aZ int32
	var aa, ce, cf, a0, cg, a1, a2, B, ab, ch, ac, a3, a4, ci, a5, k int32
	var a6, ad, ae, cj, ck, a7, cl, a8, a9, C, af, cm, ag, D, ba, cn int32
	var bb, l, bc, ah, co, cp, bd, cq, be, bf, E, ai, cr, F, cs, e int32
	var bg, G, bh, ct, bi, cu, aj, bj, bk, ak, bl, cv, cw, bm, cx, al int32
	var H, am, bn, cy, n, bo, an, cz, cA, bp, cB, bq, br, I, ao, cC int32
	var J, cD, f, bs, K, bt, cE, bu, cF, ap, bv, bw, aq, bx, cG, cH int32
	var by, cI, ar, L, bz, cJ, bA, o, bB, as, cK, cL, bC, cM, bD, bE int32
	var N, at, bF, c int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq int64
	bG = m.G0
	b = bG - 128
	m.G0 = b
	bH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	au = bI + 20
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	p = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = p
	if p == -1 {
		c = -1
	} else {
		bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		bL = *(*int32)(unsafe.Add(a, uint32(bK+28)))
		av = bL + 20
		bM = *(*int32)(unsafe.Add(a, uint32(av)))
		q = bM + 1
		*(*int32)(unsafe.Add(a, uint32(av))) = q
		if q == -1 {
			c = -1
		} else {
			bN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			bO = *(*int32)(unsafe.Add(a, uint32(bN+28)))
			aw = bO + 20
			bP = *(*int32)(unsafe.Add(a, uint32(aw)))
			r = bP + 1
			*(*int32)(unsafe.Add(a, uint32(aw))) = r
			if r == -1 {
				c = -1
			} else {
				bQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				s = *(*int32)(unsafe.Add(a, uint32(bQ+28)))
				bR = m.G0
				d = bR - 16
				m.G0 = d
				ax = s + 28
				t = *(*int32)(unsafe.Add(a, uint32(ax)))
				*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672964
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
				ay = s + 24
				bS = *(*int32)(unsafe.Add(a, uint32(ay)))
				*(*int32)(unsafe.Add(a, uint32(d))) = bS
				az = -1
				bT = Fn4148(m, d, p)
				a = m.M
				if bT == az {
					aD = az
				} else {
					O = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(ay))) = O
					aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(ax))) = aA
					if aA <= t {
					} else {
						aB = t
						P = O + t<<2
						for {
							*(*int32)(unsafe.Add(a, uint32(P))) = -111
							aC = aB + 1
							bU = *(*int32)(unsafe.Add(a, uint32(s+28)))
							if aC < bU {
								aB = aC
								P = P + 4
								continue
							}
							break
							break
						}
					}
					bV = *(*int32)(unsafe.Add(a, uint32(s+16)))
					*(*int32)(unsafe.Add(a, uint32(O+p<<2))) = bV
					aD = 0
				}
				m.G0 = d + 16
				if aD == -1 {
					c = -1
				} else {
					bW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
					Q = *(*int32)(unsafe.Add(a, uint32(bW+28)))
					cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
					cO = *(*int64)(unsafe.Add(a, uint32(l1)))
					*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
					u = -1
					aE = b + 112
					bX = m.G0
					aF = 16
					g = bX - aF
					m.G0 = g
					*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
					aG = Q + 8
					cP = *(*int64)(unsafe.Add(a, uint32(aG)))
					*(*int64)(unsafe.Add(a, uint32(g))) = cP
					R = Q + aF
					bY = *(*int32)(unsafe.Add(a, uint32(R)))
					bZ = Fn4148(m, g, bY+1)
					a = m.M
					if bZ == u {
						S = u
					} else {
						aH = *(*int32)(unsafe.Add(a, uint32(g)))
						*(*int32)(unsafe.Add(a, uint32(aG))) = aH
						b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
						*(*int32)(unsafe.Add(a, uint32(Q+12))) = b0
						aI = *(*int32)(unsafe.Add(a, uint32(R)))
						aJ = aI + 1
						*(*int32)(unsafe.Add(a, uint32(R))) = aJ
						if aJ == 0 {
							S = u
						} else {
							v = aH + aI*44
							*(*int32)(unsafe.Add(a, uint32(v))) = 105
							*(*int32)(unsafe.Add(a, uint32(v+4))) = r
							cQ = *(*int64)(unsafe.Add(a, uint32(aE)))
							*(*int64)(unsafe.Add(a, uint32(v+8))) = cQ
							cR = *(*int64)(unsafe.Add(a, uint32(aE)+8))
							*(*int64)(unsafe.Add(a, uint32(v+16))) = cR
							S = 0
						}
					}
					m.G0 = g + 16
					if S == -1 {
						c = u
					} else {
						b1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						T = *(*int32)(unsafe.Add(a, uint32(b1+28)))
						cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
						cT = *(*int64)(unsafe.Add(a, uint32(l1)))
						*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
						w = -1
						aK = b + 96
						b2 = m.G0
						aL = 16
						h = b2 - aL
						m.G0 = h
						*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
						aM = T + 8
						cU = *(*int64)(unsafe.Add(a, uint32(aM)))
						*(*int64)(unsafe.Add(a, uint32(h))) = cU
						U = T + aL
						b3 = *(*int32)(unsafe.Add(a, uint32(U)))
						b4 = Fn4148(m, h, b3+1)
						a = m.M
						if b4 == w {
							V = w
						} else {
							aN = *(*int32)(unsafe.Add(a, uint32(h)))
							*(*int32)(unsafe.Add(a, uint32(aM))) = aN
							b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
							*(*int32)(unsafe.Add(a, uint32(T+12))) = b5
							aO = *(*int32)(unsafe.Add(a, uint32(U)))
							aP = aO + 1
							*(*int32)(unsafe.Add(a, uint32(U))) = aP
							if aP == 0 {
								V = w
							} else {
								x = aN + aO*44
								*(*int32)(unsafe.Add(a, uint32(x))) = 264
								*(*int32)(unsafe.Add(a, uint32(x+4))) = q
								cV = *(*int64)(unsafe.Add(a, uint32(aK)))
								*(*int64)(unsafe.Add(a, uint32(x+8))) = cV
								cW = *(*int64)(unsafe.Add(a, uint32(aK)+8))
								*(*int64)(unsafe.Add(a, uint32(x+16))) = cW
								V = 0
							}
						}
						m.G0 = h + 16
						if V == -1 {
							c = w
						} else {
							b6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
							W = *(*int32)(unsafe.Add(a, uint32(b6+28)))
							cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
							*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
							cY = *(*int64)(unsafe.Add(a, uint32(l1)))
							*(*int64)(unsafe.Add(a, uint32(b)+80)) = cY
							y = -1
							aQ = 1
							aR = b + 80
							b7 = m.G0
							aS = 16
							i = b7 - aS
							m.G0 = i
							*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
							aT = W + 8
							cZ = *(*int64)(unsafe.Add(a, uint32(aT)))
							*(*int64)(unsafe.Add(a, uint32(i))) = cZ
							X = W + aS
							b8 = *(*int32)(unsafe.Add(a, uint32(X)))
							b9 = Fn4148(m, i, b8+aQ)
							a = m.M
							if b9 == y {
								Y = y
							} else {
								aU = *(*int32)(unsafe.Add(a, uint32(i)))
								*(*int32)(unsafe.Add(a, uint32(aT))) = aU
								ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
								*(*int32)(unsafe.Add(a, uint32(W+12))) = ca
								aV = *(*int32)(unsafe.Add(a, uint32(X)))
								aW = aV + 1
								*(*int32)(unsafe.Add(a, uint32(X))) = aW
								if aW == 0 {
									Y = y
								} else {
									z = aU + aV*44
									*(*int32)(unsafe.Add(a, uint32(z))) = 119
									*(*int32)(unsafe.Add(a, uint32(z+4))) = aQ
									c0 = *(*int64)(unsafe.Add(a, uint32(aR)))
									*(*int64)(unsafe.Add(a, uint32(z+8))) = c0
									c1 = *(*int64)(unsafe.Add(a, uint32(aR)+8))
									*(*int64)(unsafe.Add(a, uint32(z+16))) = c1
									Y = 0
								}
							}
							m.G0 = i + 16
							if Y == -1 {
								c = y
							} else {
								cb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
								Z = *(*int32)(unsafe.Add(a, uint32(cb+28)))
								cc = 0
								c2 = *(*int64)(unsafe.Add(a, _consts[84]))
								*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
								c3 = *(*int64)(unsafe.Add(a, _consts[85]))
								*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
								A = -1
								aX = b + 64
								cd = m.G0
								aY = 16
								j = cd - aY
								m.G0 = j
								*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
								aZ = Z + 8
								c4 = *(*int64)(unsafe.Add(a, uint32(aZ)))
								*(*int64)(unsafe.Add(a, uint32(j))) = c4
								aa = Z + aY
								ce = *(*int32)(unsafe.Add(a, uint32(aa)))
								cf = Fn4148(m, j, ce+1)
								a = m.M
								if cf == A {
									ab = A
								} else {
									a0 = *(*int32)(unsafe.Add(a, uint32(j)))
									*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
									cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
									*(*int32)(unsafe.Add(a, uint32(Z+12))) = cg
									a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
									a2 = a1 + 1
									*(*int32)(unsafe.Add(a, uint32(aa))) = a2
									if a2 == 0 {
										ab = A
									} else {
										B = a0 + a1*44
										*(*int32)(unsafe.Add(a, uint32(B))) = 262
										*(*int32)(unsafe.Add(a, uint32(B+4))) = cc
										c5 = *(*int64)(unsafe.Add(a, uint32(aX)))
										*(*int64)(unsafe.Add(a, uint32(B+8))) = c5
										c6 = *(*int64)(unsafe.Add(a, uint32(aX)+8))
										*(*int64)(unsafe.Add(a, uint32(B+16))) = c6
										ab = 0
									}
								}
								m.G0 = j + 16
								if ab == -1 {
									c = A
								} else {
									ch = *(*int32)(unsafe.Add(a, uint32(l0+48)))
									ac = *(*int32)(unsafe.Add(a, uint32(ch+28)))
									c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
									*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
									c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
									*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
									if l2 != 0 {
										a3 = 3
									} else {
										a3 = 2
									}
									a4 = b + 48
									ci = m.G0
									a5 = 16
									k = ci - a5
									m.G0 = k
									*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
									a6 = ac + 8
									c9 = *(*int64)(unsafe.Add(a, uint32(a6)))
									*(*int64)(unsafe.Add(a, uint32(k))) = c9
									ad = -1
									ae = ac + a5
									cj = *(*int32)(unsafe.Add(a, uint32(ae)))
									ck = Fn4148(m, k, cj+1)
									a = m.M
									if ck == ad {
										af = ad
									} else {
										a7 = *(*int32)(unsafe.Add(a, uint32(k)))
										*(*int32)(unsafe.Add(a, uint32(a6))) = a7
										cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
										*(*int32)(unsafe.Add(a, uint32(ac+12))) = cl
										a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
										a9 = a8 + 1
										*(*int32)(unsafe.Add(a, uint32(ae))) = a9
										if a9 == 0 {
											af = ad
										} else {
											C = a7 + a8*44
											*(*int32)(unsafe.Add(a, uint32(C))) = 128
											*(*int32)(unsafe.Add(a, uint32(C+4))) = a3
											da = *(*int64)(unsafe.Add(a, uint32(a4)))
											*(*int64)(unsafe.Add(a, uint32(C+8))) = da
											db = *(*int64)(unsafe.Add(a, uint32(a4)+8))
											*(*int64)(unsafe.Add(a, uint32(C+16))) = db
											af = 0
										}
									}
									m.G0 = k + 16
									if af == -1 {
										c = -1
									} else {
										cm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
										ag = *(*int32)(unsafe.Add(a, uint32(cm+28)))
										dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
										*(*int64)(unsafe.Add(a, uint32(b)+40)) = dc
										dd = *(*int64)(unsafe.Add(a, uint32(l1)))
										*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd
										D = -1
										ba = b + 32
										cn = m.G0
										bb = 16
										l = cn - bb
										m.G0 = l
										*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
										bc = ag + 8
										de = *(*int64)(unsafe.Add(a, uint32(bc)))
										*(*int64)(unsafe.Add(a, uint32(l))) = de
										ah = ag + bb
										co = *(*int32)(unsafe.Add(a, uint32(ah)))
										cp = Fn4148(m, l, co+1)
										a = m.M
										if cp == D {
											ai = D
										} else {
											bd = *(*int32)(unsafe.Add(a, uint32(l)))
											*(*int32)(unsafe.Add(a, uint32(bc))) = bd
											cq = *(*int32)(unsafe.Add(a, uint32(l)+4))
											*(*int32)(unsafe.Add(a, uint32(ag+12))) = cq
											be = *(*int32)(unsafe.Add(a, uint32(ah)))
											bf = be + 1
											*(*int32)(unsafe.Add(a, uint32(ah))) = bf
											if bf == 0 {
												ai = D
											} else {
												E = bd + be*44
												*(*int32)(unsafe.Add(a, uint32(E))) = 260
												*(*int32)(unsafe.Add(a, uint32(E+4))) = p
												df = *(*int64)(unsafe.Add(a, uint32(ba)))
												*(*int64)(unsafe.Add(a, uint32(E+8))) = df
												dg = *(*int64)(unsafe.Add(a, uint32(ba)+8))
												*(*int64)(unsafe.Add(a, uint32(E+16))) = dg
												ai = 0
											}
										}
										m.G0 = l + 16
										if ai == -1 {
											c = D
										} else {
											cr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
											F = *(*int32)(unsafe.Add(a, uint32(cr+28)))
											cs = m.G0
											e = cs - 16
											m.G0 = e
											bg = F + 28
											G = *(*int32)(unsafe.Add(a, uint32(bg)))
											*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
											*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
											bh = F + 24
											ct = *(*int32)(unsafe.Add(a, uint32(bh)))
											*(*int32)(unsafe.Add(a, uint32(e))) = ct
											bi = -1
											cu = Fn4148(m, e, q)
											a = m.M
											if cu == bi {
												bm = bi
											} else {
												aj = *(*int32)(unsafe.Add(a, uint32(e)))
												*(*int32)(unsafe.Add(a, uint32(bh))) = aj
												bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
												*(*int32)(unsafe.Add(a, uint32(bg))) = bj
												if bj <= G {
												} else {
													bk = G
													ak = aj + G<<2
													for {
														*(*int32)(unsafe.Add(a, uint32(ak))) = -111
														bl = bk + 1
														cv = *(*int32)(unsafe.Add(a, uint32(F+28)))
														if bl < cv {
															bk = bl
															ak = ak + 4
															continue
														}
														break
														break
													}
												}
												cw = *(*int32)(unsafe.Add(a, uint32(F+16)))
												*(*int32)(unsafe.Add(a, uint32(aj+q<<2))) = cw
												bm = 0
											}
											m.G0 = e + 16
											if bm == -1 {
												c = -1
											} else {
												cx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
												al = *(*int32)(unsafe.Add(a, uint32(cx+28)))
												dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
												*(*int64)(unsafe.Add(a, uint32(b)+24)) = dh
												di = *(*int64)(unsafe.Add(a, uint32(l1)))
												*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
												H = -1
												am = 16
												bn = b + am
												cy = m.G0
												n = cy - am
												m.G0 = n
												*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
												bo = al + 8
												dj = *(*int64)(unsafe.Add(a, uint32(bo)))
												*(*int64)(unsafe.Add(a, uint32(n))) = dj
												an = al + am
												cz = *(*int32)(unsafe.Add(a, uint32(an)))
												cA = Fn4148(m, n, cz+1)
												a = m.M
												if cA == H {
													ao = H
												} else {
													bp = *(*int32)(unsafe.Add(a, uint32(n)))
													*(*int32)(unsafe.Add(a, uint32(bo))) = bp
													cB = *(*int32)(unsafe.Add(a, uint32(n)+4))
													*(*int32)(unsafe.Add(a, uint32(al+12))) = cB
													bq = *(*int32)(unsafe.Add(a, uint32(an)))
													br = bq + 1
													*(*int32)(unsafe.Add(a, uint32(an))) = br
													if br == 0 {
														ao = H
													} else {
														I = bp + bq*44
														*(*int32)(unsafe.Add(a, uint32(I))) = 7
														*(*int32)(unsafe.Add(a, uint32(I+4))) = 0
														dk = *(*int64)(unsafe.Add(a, uint32(bn)))
														*(*int64)(unsafe.Add(a, uint32(I+8))) = dk
														dl = *(*int64)(unsafe.Add(a, uint32(bn)+8))
														*(*int64)(unsafe.Add(a, uint32(I+16))) = dl
														ao = 0
													}
												}
												m.G0 = n + 16
												if ao == -1 {
													c = H
												} else {
													cC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
													J = *(*int32)(unsafe.Add(a, uint32(cC+28)))
													cD = m.G0
													f = cD - 16
													m.G0 = f
													bs = J + 28
													K = *(*int32)(unsafe.Add(a, uint32(bs)))
													*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672964
													*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
													bt = J + 24
													cE = *(*int32)(unsafe.Add(a, uint32(bt)))
													*(*int32)(unsafe.Add(a, uint32(f))) = cE
													bu = -1
													cF = Fn4148(m, f, r)
													a = m.M
													if cF == bu {
														by = bu
													} else {
														ap = *(*int32)(unsafe.Add(a, uint32(f)))
														*(*int32)(unsafe.Add(a, uint32(bt))) = ap
														bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
														*(*int32)(unsafe.Add(a, uint32(bs))) = bv
														if bv <= K {
														} else {
															bw = K
															aq = ap + K<<2
															for {
																*(*int32)(unsafe.Add(a, uint32(aq))) = -111
																bx = bw + 1
																cG = *(*int32)(unsafe.Add(a, uint32(J+28)))
																if bx < cG {
																	bw = bx
																	aq = aq + 4
																	continue
																}
																break
																break
															}
														}
														cH = *(*int32)(unsafe.Add(a, uint32(J+16)))
														*(*int32)(unsafe.Add(a, uint32(ap+r<<2))) = cH
														by = 0
													}
													m.G0 = f + 16
													if by == -1 {
														c = -1
													} else {
														cI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
														ar = *(*int32)(unsafe.Add(a, uint32(cI+28)))
														dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
														*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
														dn = *(*int64)(unsafe.Add(a, uint32(l1)))
														*(*int64)(unsafe.Add(a, uint32(b))) = dn
														L = -1
														bz = 0
														cJ = m.G0
														bA = 16
														o = cJ - bA
														m.G0 = o
														*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
														bB = ar + 8
														do = *(*int64)(unsafe.Add(a, uint32(bB)))
														*(*int64)(unsafe.Add(a, uint32(o))) = do
														as = ar + bA
														cK = *(*int32)(unsafe.Add(a, uint32(as)))
														cL = Fn4148(m, o, cK+1)
														a = m.M
														if cL == L {
															at = L
														} else {
															bC = *(*int32)(unsafe.Add(a, uint32(o)))
															*(*int32)(unsafe.Add(a, uint32(bB))) = bC
															cM = *(*int32)(unsafe.Add(a, uint32(o)+4))
															*(*int32)(unsafe.Add(a, uint32(ar+12))) = cM
															bD = *(*int32)(unsafe.Add(a, uint32(as)))
															bE = bD + 1
															*(*int32)(unsafe.Add(a, uint32(as))) = bE
															if bE == 0 {
																at = L
															} else {
																N = bC + bD*44
																*(*int32)(unsafe.Add(a, uint32(N))) = 10
																*(*int32)(unsafe.Add(a, uint32(N+4))) = bz
																dp = *(*int64)(unsafe.Add(a, uint32(b)))
																*(*int64)(unsafe.Add(a, uint32(N+8))) = dp
																dq = *(*int64)(unsafe.Add(a, uint32(b)+8))
																*(*int64)(unsafe.Add(a, uint32(N+16))) = dq
																at = 0
															}
														}
														m.G0 = o + 16
														if at == -1 {
															bF = L
														} else {
															bF = bz
														}
														c = bF
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = b + 128
	return c
}
func Fn4382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, ao, ap, aq, ar, f, C, D, E, l, as, F, G, H, I int32
	var J, K, at, g, au, r, s, L, N, O, d, h, t, n, P, av int32
	var Q, e, u, R, S, aw, v, o, ax, T, w, U, V, ay, W, az int32
	var X, p, x, Y, Z, aa, aA, y, aB, q, i, ab, ac, aC, aD, ad int32
	var ae, af, ag, j, aE, z, k, ah, ai, aj, ak, A, al, aF, aG, am int32
	var aH, aI, aJ, c int32
	var aK, aL, B int64
	_, _ = ax, aJ
	an = m.G0
	b = an - 32
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao != 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if ap == 0 {
		goto o
	}
n:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn3310(m, 16928544)
	a = m.M
	if f == aq {
		goto b
	}
	Fn4458(m, l0, ar, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	c = -1
a:
	m.G0 = b + 32
	return c
o:
	E = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l+3720)))
	F = as + 952
	if F == 0 {
		c = E
		goto a
	}
	G = l + 5524
	if G == 0 {
		c = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
p:
	I = b + 16
	J = 4
	K = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	at = *(*int32)(unsafe.Add(a, uint32(K+84)))
	g = *(*int32)(unsafe.Add(a, uint32(b+24+int32(uint32(at)>>7)&J)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if au == 0 {
		goto e
	}
	r = g + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s != 0 {
		goto q
	}
	L = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(L)
	if s == 0 {
		goto e
	}
	Fn5082(m, r)
	a = m.M
e:
	N = g + 12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto f
	}
	d = O
g:
	h = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if h == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if t == 19619644 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	if n < 1 {
		goto i
	}
	if 1073741824 <= uint32(n) {
		goto h
	}
	if n == 1073741823 {
		goto s
	}
	P = n
t:
	*(*int32)(unsafe.Add(a, uint32(t))) = P
h:
	av = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if av == K {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Q != 0 {
		d = Q
		goto g
	}
f:
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
v:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		goto j
	}
	v = g + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ax = base.B2i32(o == 1)
	if o == 1 {
		goto w
	}
	T = o
x:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(T)
	if o == 1 {
		goto j
	}
	Fn5083(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w|U != 0 {
		goto y
	}
	V = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if W == V {
		X = V
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = az
z:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X == 0 {
		goto A
	}
	if 1073741823 < p {
		goto b
	}
	x = -1
	Y = p + x
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	if Y != 0 {
		c = x
		goto a
	}
	Fn2323(m, l1)
	a = m.M
	c = x
	goto a
q:
	L = s
	goto r
u:
	aK = *(*int64)(unsafe.Add(a, uint32(d+20)))
	*(*int64)(unsafe.Add(a, uint32(I))) = aK
	goto v
i:
	e = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = e
C:
	if e == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
D:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto k
	}
	Fn2323(m, h)
	a = m.M
k:
	Fn2578(m, d)
	a = m.M
	if e != 0 {
		d = e
		goto g
	}
	goto f
s:
	P = 1073741824
	goto t
B:
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	goto C
w:
	T = 0
	goto x
y:
	if w == 0 {
		goto E
	}
	aC = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	ad = aC
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	if af != 0 {
		goto l
	}
	Fn2323(m, l1)
	a = m.M
l:
	if ad == 0 {
		goto G
	}
	ag = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	aE = m.G0
	z = aE - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	k = Fn3324(m, 16939174, b)
	a = m.M
	if k == 0 {
		goto d
	}
	Fn4368(m, l0, j, 0, k)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	m.G0 = z + 16
	aj = -1
	if j == 0 {
		c = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		c = aj
		goto a
	}
	A = -1
	al = ak + A
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		c = A
		goto a
	}
	Fn2323(m, j)
	a = m.M
	c = A
	goto a
A:
	if 1073741823 < p {
		goto m
	}
	Z = p + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	if Z != 0 {
		goto m
	}
	Fn2323(m, l1)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aa == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if aA != 0 {
		goto b
	}
H:
	y = 0
	aB = m.G0
	q = aB - 16
	m.G0 = q
	if l1 != 0 {
		goto I
	}
	i = Fn3310(m, 16939127)
	a = m.M
	if i == 0 {
		goto c
	}
	Fn4368(m, l0, y, 0, i)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	m.G0 = q + 16
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	Fn4373(m, l0, y, y, 16939174, q)
	a = m.M
	goto c
E:
	aD = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	ad = aD
	goto F
G:
	if l != 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn4467(m, aF, 16931478)
	a = m.M
	B = -1
K:
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = B
	if 0 <= B {
		goto L
	}
	am = 16849247
M:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aI, am)
	a = m.M
	aJ = Fn4383(m, l3, aH)
	a = m.M
	goto b
J:
	aL = *(*int64)(unsafe.Add(a, uint32(l+3648)))
	B = aL
	goto K
L:
	aG = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if aG != 0 {
		c = 0
		goto a
	}
	am = 16936034
	goto M
}
func Fn4531(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, v, w, j, x, X, Y, y, z, A, b, Z, aa, B, ab, ac int32
	var C, k, c, e, l, h, D, ad, E, n, F, ae, af, G, ag, ah int32
	var ai, H, I, J, aj, d, K, L, N, O, o, f, p, ak, P, Q int32
	var al, q, r, am, an, ao, ap, R, S, T, aq, s, t, U, u, g int32
	var ar, V, as, at, W int32
	_ = aa
	if l0 != 0 {
		goto d
	}
	A = 0
e:
	b = Fn2579(m, A)
	a = m.M
	if b != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Fn1228(m, Z)
	a = m.M
	return -1
d:
	i = l0
g:
	*(*int32)(unsafe.Add(a, uint32(i+40))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if v != 0 {
		i = v
		goto g
	}
	w = 0
	j = l0
h:
	x = j + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Y = X & 253
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Y)
	y = w + 4
	z = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if z != 0 {
		w = y
		j = z
		goto h
	}
	A = y
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 1
	B = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = ab | 2
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ac)
	C = b + 4
	if uint32(C) <= uint32(b) {
		goto i
	}
	k = C
j:
	c = k + -4
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	l = e + 16
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == 0 {
		d = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if D < 1 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+12)))
	E = ad + D<<5 + -32
	if E == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	F = n + -74
	if 30 < uint32(F) {
		goto k
	}
	if int32(1)<<(uint(F)%32)&1610612743 != 0 {
		d = c
		goto a
	}
k:
	switch n + -257 {
	case 0, 3:
		d = c
		goto a
	case 1, 2:
		goto b
	default:
	}
	if n == 33 {
		d = c
		goto a
	}
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+48))))
	if ae&2 != 0 {
		H = h
		I = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	G = af + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ah = ag | 2
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	H = ai
	I = k
l:
	J = H + 40
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
	d = I
a:
	K = e + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1 <= L {
		goto m
	}
	u = d
n:
	if uint32(b) < uint32(u) {
		k = u
		goto j
	}
	Fn2582(m, b)
	a = m.M
	if l0 != 0 {
		goto c
	}
o:
	return 0
c:
	g = l0
p:
	ar = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if ar != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	V = g + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	at = as & 251
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(at)
q:
	W = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if W != 0 {
		g = W
		goto p
	}
	goto o
i:
	Fn2582(m, b)
	a = m.M
	goto c
m:
	N = 0
	O = N
	o = N
	f = d
	p = L
r:
	ak = *(*int32)(unsafe.Add(a, uint32(e+12)))
	P = ak + o
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 4294967292 < uint32(Q+-266) {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[86])))
	if al&8 == 0 {
		s = f
		t = p
		goto t
	}
s:
	q = *(*int32)(unsafe.Add(a, uint32(P+24)))
	r = q + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if am&2 != 0 {
		R = f
		S = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = an | 2
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	R = f + 4
	S = ap
u:
	T = q + 40
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
	s = R
	t = S
t:
	U = O + 1
	if U < t {
		O = U
		o = o + 32
		f = s
		p = t
		goto r
	}
	u = s
	goto n
}
func Fn4536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, Q, aP, d, v, aQ, w, R, o, x, e, E, p, S, T, aR int32
	var aS, y, z, aT, aU, U, V, F, q, W, X, Y, Z, aa, G, ab int32
	var aV, ac, aW, b, A, ad, ae, B, H, aX, j, C, aY, k, aZ, r int32
	var af, ag, a0, a1, a2, a3, D, ah, a4, s, a5, a6, ai, g, aj, ak int32
	var al, am, an, ao, ap, a7, l, a8, I, a9, ba, J, aq, ar, as, at int32
	var bb, bc, bd, be, K, au, av, aw, ax, t, h, c, ay, az, bf, n int32
	var bg, L, bh, bi, N, aA, aB, aC, aD, bj, bk, bl, bm, O, aE, aF int32
	var aG, aH, u, i, aI, bn, aJ, aK, aL, aM, aN, f int32
	var aO int64
	_ = a1
	P = 0
	Q = l1 + -1
	if Q < P {
		f = P
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = aP + l1<<5
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = base.B2i32(v == 51)
	if v == 51 {
		goto u
	}
	w = v
v:
	if w == 77 {
		goto w
	}
	R = 46
x:
	o = aQ
	x = d + -32
	e = 0
	E = l1
y:
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	if p == 25 {
		aK = o
		aL = e
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if p != R {
		goto m
	}
	if S != 0 {
		goto m
	}
	if o&1 != 0 {
		goto z
	}
	return 0
a:
	return f
u:
	w = 77
	goto v
w:
	R = 44
	goto x
A:
	f = aM
	goto a
l:
	aM = 0
	aN = E + -1
	if aM < aN {
		o = aK
		x = x + -32
		e = aL
		E = aN
		goto y
	}
	goto A
m:
	if o&1 == 0 {
		goto B
	}
	aI = 0
	if p != w {
		f = aI
		goto a
	}
	if S == 1 {
		aJ = e
		goto n
	}
	f = aI
	goto a
z:
	T = -1
	if e != 0 {
		goto C
	}
	b = 19731580
i:
	if b == 0 {
		f = T
		goto a
	}
	if v == 51 {
		goto D
	}
	A = l1
E:
	ad = E + -1
	if A < ad {
		goto F
	}
	ae = A + 1
	B = e
	H = A << 5
G:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = aX + H
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if C == 25 {
		ao = B
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C<<3)+uint32(_consts[86])))
	if aY&2 != 0 {
		goto o
	}
	switch C + -80 {
	case 0, 13:
		goto o
	default:
		an = B
	}
I:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	aO = -1
	*(*int64)(unsafe.Add(a, uint32(j+16))) = aO
	*(*int64)(unsafe.Add(a, uint32(j+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 0
	ao = an
H:
	ap = ae + -1
	if ad < ap {
		ae = ap
		B = ao
		H = H + -32
		goto G
	}
F:
	if w != 77 {
		goto J
	}
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	a8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if a8 != 19610276 {
		goto e
	}
	I = Fn1789(m, b, l+8)
	a = m.M
	if I == -1 {
		goto K
	}
	if 255 < uint32(I) {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a9 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 93
	*(*int32)(unsafe.Add(a, uint32(d+4))) = I
p:
	h = 0
b:
	m.G0 = l + 16
	return h
C:
	if !(-1 < e) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto i
	}
	if 20 < uint32(e) {
		goto L
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[19]))
	y = aS + e<<3
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	if z == aR {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))) = aU + -1
	Fn2386(m, z)
	a = m.M
	F = z
M:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	q = F
N:
	W = e << 2
	if W == 0 {
		goto O
	}
	base.MemoryFill(m, q+16, int32(0), W)
O:
	X = *(*int32)(unsafe.Add(a, _consts[19]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	G = q + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = G
	ab = q + -4
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aV&3
	ac = X + 3824
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	b = q
	goto i
r:
	b = 0
	goto i
P:
	V = Fn4493(m)
	a = m.M
	if V != 0 {
		q = V
		goto N
	}
	goto r
q:
	U = Fn4590(m, 19637168, e)
	a = m.M
	if U != 0 {
		F = U
		goto M
	}
	goto r
L:
	if 536870907 < uint32(e) {
		goto P
	}
	goto q
D:
	A = Q
	goto E
o:
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aZ = m.G0
	r = aZ - 16
	m.G0 = r
	switch C + -80 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	case 13:
		goto S
	}
T:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a6, 16791540)
	a = m.M
	g = a5
d:
	m.G0 = r + 16
	if g != 0 {
		goto U
	}
	aj = -1
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		f = aj
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		f = aj
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
U:
	am = B + -1
	*(*int32)(unsafe.Add(a, uint32(b+16+am<<2))) = g
	an = am
	goto I
V:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		g = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 1
	g = s
	goto d
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	s = *(*int32)(unsafe.Add(a, uint32(a4+k<<2)))
	if s != 0 {
		goto V
	}
	goto T
Q:
	a3 = *(*int32)(unsafe.Add(a, _consts[19]))
	D = *(*int32)(unsafe.Add(a, uint32(a3+k<<2)+uint32(_consts[87])))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		g = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
	g = D
	goto d
S:
	a2 = Fn1784(m, k)
	a = m.M
	g = a2
	goto d
R:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if k < af {
		goto X
	}
	if k < ag {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = Fn4454(m, a0, 17013586, r)
	a = m.M
	g = af
	goto d
J:
	c = Fn2682(m, b)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		goto s
	}
	Fn2323(m, b)
	a = m.M
s:
	if c == 0 {
		f = T
		goto a
	}
	bf = m.G0
	n = bf - 16
	m.G0 = n
	bg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bg != 19610276 {
		goto f
	}
	L = Fn1789(m, c, n+8)
	a = m.M
	if L == -1 {
		goto Y
	}
	if 255 < uint32(L) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bh != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 93
	*(*int32)(unsafe.Add(a, uint32(d+4))) = L
t:
	i = 0
c:
	m.G0 = n + 16
	return i
e:
	if b != 19619644 {
		goto Z
	}
	t = 7
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 80
	*(*int32)(unsafe.Add(a, uint32(d+4))) = t
	goto p
K:
	ba = Fn4469(m)
	a = m.M
	if ba == 0 {
		goto e
	}
	J = -1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		h = J
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		h = J
		goto b
	}
	Fn2323(m, b)
	a = m.M
	h = J
	goto b
Z:
	if b == 19571608 {
		t = 9
		goto g
	}
	if b == 19571624 {
		t = 10
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if as != 19646544 {
		goto aa
	}
	at = 8
	bb = *(*int32)(unsafe.Add(a, uint32(b+at)))
	if bb == 0 {
		t = at
		goto g
	}
j:
	aw = -1
	ax = Fn4534(m, b, l2, l3, l4)
	a = m.M
	if ax == aw {
		h = aw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 81
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ax
	goto p
aa:
	if as != 19610276 {
		goto j
	}
	bc = Fn1789(m, b, l+12)
	a = m.M
	if bc != -1 {
		goto j
	}
	bd = Fn4469(m)
	a = m.M
	if bd != 0 {
		goto ab
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if be != 0 {
		goto j
	}
	t = 11
	goto g
ab:
	K = -1
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		h = K
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		h = K
		goto b
	}
	Fn2323(m, b)
	a = m.M
	h = K
	goto b
f:
	if c != 19619644 {
		goto ac
	}
	u = 7
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 80
	*(*int32)(unsafe.Add(a, uint32(d+4))) = u
	goto t
Y:
	bi = Fn4469(m)
	a = m.M
	if bi == 0 {
		goto f
	}
	N = -1
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		i = N
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		i = N
		goto c
	}
	Fn2323(m, c)
	a = m.M
	i = N
	goto c
ac:
	if c == 19571608 {
		u = 9
		goto h
	}
	if c == 19571624 {
		u = 10
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aC != 19646544 {
		goto ad
	}
	aD = 8
	bj = *(*int32)(unsafe.Add(a, uint32(c+aD)))
	if bj == 0 {
		u = aD
		goto h
	}
k:
	aG = -1
	aH = Fn4534(m, c, l2, l3, l4)
	a = m.M
	if aH == aG {
		i = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 81
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aH
	goto t
ad:
	if aC != 19610276 {
		goto k
	}
	bk = Fn1789(m, c, n+12)
	a = m.M
	if bk != -1 {
		goto k
	}
	bl = Fn4469(m)
	a = m.M
	if bl != 0 {
		goto ae
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bm != 0 {
		goto k
	}
	u = 11
	goto h
ae:
	O = -1
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		i = O
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		i = O
		goto c
	}
	Fn2323(m, c)
	a = m.M
	i = O
	goto c
n:
	aK = o ^ 1
	aL = aJ
	goto l
B:
	bn = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[86])))
	if bn&2 != 0 {
		goto af
	}
	switch p + -80 {
	case 0, 13:
	default:
		f = 0
		goto a
	}
af:
	aJ = e + 1
	goto n
}
func Fn4741(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, O, g, h, P, d, Q, R, i, l, n, o, p, q, S, r int32
	var T, U, s, t, b, u, V, W, X, e, v, w, x, Y, y, Z int32
	var aa, z, A, f, B, C, D, E, ab, ac, j, F, G, H, ad, k int32
	var I, J, K, L, c int32
	_, _ = S, Y
	N = 0
	O = m.G0
	g = O - 16
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = *(*int32)(unsafe.Add(a, uint32(P+3848)))
	if d != 0 {
		goto k
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	i = Fn3310(m, 16820272)
	a = m.M
	if i == Q {
		goto c
	}
	Fn4458(m, h, R, i)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	c = N
a:
	m.G0 = g + 16
	return c
k:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
l:
	p = g + 8
	q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if q == 19611248 {
		goto m
	}
	if q != 19614240 {
		goto n
	}
m:
	S = Fn1954(m, d, l0, p)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto g
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	b = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b != 0 {
		goto o
	}
	c = b
	goto a
n:
	r = Fn506(m, d, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	if r != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[88]))
	U = Fn4474(m, T)
	a = m.M
	if U == 0 {
		goto d
	}
	Fn4479(m)
	a = m.M
	goto d
o:
	if b == 19619644 {
		c = b
		goto a
	}
	u = h + 8
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = Fn4742(m, V, b, l0)
	a = m.M
	if W < 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	e = *(*int32)(unsafe.Add(a, uint32(X+3848)))
	if e == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
q:
	w = g + 12
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if x == 19611248 {
		goto r
	}
	if x != 19614240 {
		goto s
	}
r:
	Y = Fn1954(m, e, l0, w)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if f == b {
		goto t
	}
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if H == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ad != 0 {
		goto h
	}
u:
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		c = k
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		c = k
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = k
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	Fn4743(m, h)
	a = m.M
	c = 0
	goto a
p:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[63]))
	j = Fn3310(m, 16820272)
	a = m.M
	if j == ab {
		goto f
	}
	Fn4458(m, h, ac, j)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	goto b
s:
	y = Fn506(m, e, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	if y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[88]))
	aa = Fn4474(m, Z)
	a = m.M
	if aa == 0 {
		goto e
	}
	Fn4479(m)
	a = m.M
	goto e
t:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(D <= 1073741823) {
		c = b
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		c = b
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = b
	goto a
}
func Fn4803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bq, b, br, ac, bs, ad, bt, e, t, ae, bu, bv, bw, af, bx, o int32
	var by, ag, F, u, bz, ah, bA, ai, G, v, bB, aj, w, bC, ak, g int32
	var al, bD, bE, bF, bG, p, bH, am, bI, q, bJ, H, an, ao, bK, ap int32
	var aq, bL, f, x, ar, bM, bN, bO, as, bP, r, bQ, at, I, y, bR int32
	var au, bS, av, J, z, bT, aw, A, bU, ax, h, ay, bV, s, bW, K int32
	var bX, bY, bZ, az, b0, k, aA, b1, aB, B, aC, aD, b2, b3, aE, C int32
	var aF, aG, b4, aH, aI, aJ, aK, L, aL, b5, N, b6, aM, O, b7, P int32
	var b8, aN, aO, aP int32
	var b9, aQ, Q, D, R, aR, S, aS, T, E, U, aT, V, ca, cb, c int64
	var cc, d, aU, l, aV, aW, aX, aY, cd, ce, aZ, cf, cg, W, a0, a1 int64
	var a2, a3, a4, a5, X, a6, a7, a8, a9, Y, i, ba, n, bb, bc, bd int64
	var be, ch, ci, bf, cj, ck, Z, bg, bh, bi, bj, bk, bl, aa, bm, bn int64
	var bo, bp, ab, j int64
	_, _, _ = bG, b6, b8
	bq = m.G0
	b = bq - 112
	m.G0 = b
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	if br != 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+3872)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	bt = m.G0
	e = bt - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if ac == ad {
		goto s
	}
	if l2 != 0 {
		goto t
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if ae == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bu != 0 {
		g = 0
		goto a
	}
u:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, t, bw, 16896653)
	a = m.M
	g = bv
a:
	m.G0 = e + 16
	aP = g
v:
	m.G0 = b + 112
	return aP
r:
	b9 = *(*int64)(unsafe.Add(a, uint32(l0+3936)))
	al = l0 + 3944
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	if bD == 0 {
		goto w
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[90]))
	bG = Fn9501(m, 17034859, 55, 1, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al))) = bE
w:
	p = l0 + 3928
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bH + 1
	am = b + 104
	bI = m.G0
	q = bI - 16
	m.G0 = q
	bJ = Fn9177(m, 19551284, q)
	a = m.M
	if bJ != 0 {
		goto x
	}
	aQ = 9223372036854775807
	Q = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(Q+9223372036) < 18446744073 {
		goto y
	}
	D = Q>>63 ^ aQ
z:
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	R = base.I64_extend_i32_s(H)
	if H < 1 {
		goto A
	}
	if D <= R^9223372036854775807 {
		goto f
	}
	S = aQ
l:
	*(*int64)(unsafe.Add(a, uint32(am))) = S
B:
	m.G0 = q + 16
	an = l0 + 3936
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0+3872)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	aq = b + 80
	bL = m.G0
	f = bL - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if ao == ap {
		goto C
	}
	if l2 != 0 {
		goto D
	}
C:
	ar = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if ar == 0 {
		goto E
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if bM != 0 {
		h = 0
		goto b
	}
E:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, x, bO, 16896653)
	a = m.M
	h = bN
b:
	m.G0 = f + 16
	ay = b + 96
	bV = m.G0
	s = bV - 16
	m.G0 = s
	bW = Fn9177(m, 19551284, s)
	a = m.M
	if bW != 0 {
		goto F
	}
	aS = 9223372036854775807
	T = *(*int64)(unsafe.Add(a, uint32(s)))
	if uint64(T+9223372036) < 18446744073 {
		goto G
	}
	E = T>>63 ^ aS
H:
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	U = base.I64_extend_i32_s(K)
	if K < 1 {
		goto I
	}
	if E <= U^9223372036854775807 {
		goto g
	}
	V = aS
m:
	*(*int64)(unsafe.Add(a, uint32(ay))) = V
J:
	m.G0 = s + 16
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bX + -1
	ca = *(*int64)(unsafe.Add(a, uint32(b)+96))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	c = ca - cb
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	az = bZ + 88
	b0 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	k = Fn3357(m, l1, 16980459, 16913536)
	a = m.M
	if k != 0 {
		goto e
	}
	aA = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = b1 + 88
	B = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	if B == aA {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto e
	}
	Fn2323(m, B)
	a = m.M
e:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = b3 + 88
	C = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b0
	if C == b2 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto h
	}
	Fn2323(m, C)
	a = m.M
h:
	cc = *(*int64)(unsafe.Add(a, uint32(an)))
	d = c - cc
	switch int32(1) {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	if d < 0 {
		goto N
	}
	a4 = 1000
	a5 = base.I64_div_u_s(d, a4)
	i = a5 + base.I64_extend_i32_u(base.B2i32(d-a5*a4 != 0))
c:
	switch int32(1) {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	if c < 0 {
		goto R
	}
	bk = 1000
	bl = base.I64_div_u_s(c, bk)
	j = bl + base.I64_extend_i32_u(base.B2i32(c-bl*bk != 0))
d:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = b4 << 1
	aI = base.I32_wrap_i64(i)
	aJ = base.I32_wrap_i64(j)
	aK = *(*int32)(unsafe.Add(a, _consts[90]))
	if k != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 17038680
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	L = 16
	aL = b + L
	b5 = m.G0
	N = b5 - L
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aL
	b6 = Fn9572(m, aK, 17033474, aL)
	a = m.M
	m.G0 = N + L
i:
	*(*int64)(unsafe.Add(a, uint32(l0+3936))) = c + b9
	aP = h
	goto v
t:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac | af
	bx = Fn2368(m, t, e+12, l2, e+8)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < bx {
		goto T
	}
	if o&1 != 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto n
	}
	Fn2323(m, o)
	a = m.M
n:
	F = 0
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u&1 != 0 {
		g = F
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		g = F
		goto a
	}
	Fn2323(m, u)
	a = m.M
	g = F
	goto a
T:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	ai = -2
	G = Fn922(m, t, bA&ai, o&ai, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v&1 != 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	aj = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto o
	}
	Fn2323(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w&1 != 0 {
		g = G
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		g = G
		goto a
	}
	Fn2323(m, w)
	a = m.M
	g = G
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	goto B
y:
	D = Q * 1000000000
	goto z
f:
	S = D + R
	goto l
A:
	if H == 0 {
		goto f
	}
	aR = int64(-9223372036854775807 - 1)
	if D < aR-R {
		S = aR
		goto l
	}
	goto f
D:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao | as
	bP = Fn2368(m, x, f+12, l2, f+8)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if -1 < bP {
		goto U
	}
	if r&1 != 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	at = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto p
	}
	Fn2323(m, r)
	a = m.M
p:
	I = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y&1 != 0 {
		h = I
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	au = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		h = I
		goto b
	}
	Fn2323(m, y)
	a = m.M
	h = I
	goto b
U:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	av = -2
	J = Fn922(m, x, bS&av, r&av, aq)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z&1 != 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	aw = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto q
	}
	Fn2323(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A&1 != 0 {
		h = J
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	ax = bU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		h = J
		goto b
	}
	Fn2323(m, A)
	a = m.M
	h = J
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	goto J
G:
	E = T * 1000000000
	goto H
g:
	V = E + U
	goto m
I:
	if K == 0 {
		goto g
	}
	aT = int64(-9223372036854775807 - 1)
	if E < aT-U {
		V = aT
		goto m
	}
	goto g
j:
	i = Y
	goto c
K:
	if d < 0 {
		goto V
	}
	cg = base.I64_div_u_s(d, int64(1000))
	i = cg
	goto c
L:
	if d < 0 {
		goto W
	}
	aY = 1000
	cd = base.I64_div_u_s(d, aY)
	ce = base.I64_rem_u_s(d, aY)
	i = cd + base.I64_extend_i32_u(base.B2i32(ce != 0))
	goto c
M:
	aU = 1000
	l = base.I64_div_s(d, aU)
	aV = d - l*aU
	aW = aV >> 63
	aX = aV ^ aW - aW
	if 500 < uint64(aX) {
		goto X
	}
	if l&1 == 0 {
		Y = l
		goto j
	}
	if aX != 500 {
		Y = l
		goto j
	}
X:
	if !(d < 0) {
		i = l + 1
		goto c
	}
	i = l + -1
	goto c
W:
	aZ = 0
	cf = base.I64_div_u_s(aZ-d, int64(1000))
	i = aZ - cf
	goto c
V:
	W = 0
	a0 = W - d
	a1 = 1000
	a2 = base.I64_div_u_s(a0, a1)
	if a0-a2*a1 != W {
		goto Y
	}
	a3 = W
Z:
	i = a3 - a2
	goto c
Y:
	a3 = -1
	goto Z
N:
	X = 0
	a6 = X - d
	a7 = 1000
	a8 = base.I64_div_u_s(a6, a7)
	if a6-a8*a7 != X {
		goto aa
	}
	a9 = X
ab:
	Y = a9 - a8
	goto j
aa:
	a9 = -1
	goto ab
k:
	j = ab
	goto d
O:
	if c < 0 {
		goto ac
	}
	ck = base.I64_div_u_s(c, int64(1000))
	j = ck
	goto d
P:
	if c < 0 {
		goto ad
	}
	be = 1000
	ch = base.I64_div_u_s(c, be)
	ci = base.I64_rem_u_s(c, be)
	j = ch + base.I64_extend_i32_u(base.B2i32(ci != 0))
	goto d
Q:
	ba = 1000
	n = base.I64_div_s(c, ba)
	bb = c - n*ba
	bc = bb >> 63
	bd = bb ^ bc - bc
	if 500 < uint64(bd) {
		goto ae
	}
	if n&1 == 0 {
		ab = n
		goto k
	}
	if bd != 500 {
		ab = n
		goto k
	}
ae:
	if !(c < 0) {
		j = n + 1
		goto d
	}
	j = n + -1
	goto d
ad:
	bf = 0
	cj = base.I64_div_u_s(bf-c, int64(1000))
	j = bf - cj
	goto d
ac:
	Z = 0
	bg = Z - c
	bh = 1000
	bi = base.I64_div_u_s(bg, bh)
	if bg-bi*bh != Z {
		goto af
	}
	bj = Z
ag:
	j = bj - bi
	goto d
af:
	bj = -1
	goto ag
R:
	aa = 0
	bm = aa - c
	bn = 1000
	bo = base.I64_div_u_s(bm, bn)
	if bm-bo*bn != aa {
		goto ah
	}
	bp = aa
ai:
	ab = bp - bo
	goto k
ah:
	bp = -1
	goto ai
S:
	aM = b + 48
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k + O
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 17038680
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	b7 = m.G0
	P = b7 - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aM
	b8 = Fn9572(m, aK, 17033474, aM)
	a = m.M
	m.G0 = P + O
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
	goto i
}
func Fn4924(m *base.Module) int32 {
	a := m.M
	var o, E, k, l, aJ, aK, F, i, G, H, I, J, p, K, aL, L int32
	var aM, b, n, q, aN, N, aO, aP, O, aQ, c, aR, aS, P, aT, Q int32
	var r, aU, aV, s, R, S, T, U, V, aW, aX, W, aY, d, aZ, a0 int32
	var X, a1, Y, t, a2, a3, u, Z, aa, ab, ac, a4, a5, ad, a6, e int32
	var a7, a8, ae, a9, af, v, ba, bb, w, ag, ah, ai, aj, bc, bd, ak int32
	var be, f, bf, bg, al, bh, am, x, bi, bj, y, an, ao, ap, aq, bk int32
	var bl, ar, bm, g, bn, bo, as, bp, at, z, bq, br, A, au, av, aw int32
	var ax, bs, bt, ay, bu, h, bv, bw, az, bx, aA, B, by, bz, C, aB int32
	var aC, D, aD, aE, aF, aG, aH, aI, j int32
	o = 0
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	if l == E {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52]))) = aK + -1
	Fn2386(m, l)
	a = m.M
	i = l
w:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = i + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	K = i + -4
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | aL&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = o
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o
	L = G + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	b = i
x:
	if b == 0 {
		j = o
		goto b
	}
	n = 17256052
	q = 16783275
y:
	aN = *(*int32)(unsafe.Add(a, uint32(n+-24)))
	if aN == 0 {
		goto z
	}
	N = Fn9540(m, q)
	a = m.M
	if -1 < N {
		goto A
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aP, 16876201)
	a = m.M
	c = aO
B:
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+84)))
	if aS&33554432 == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Q = b + 8
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aT <= r {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = r + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aU+r<<2))) = c
	s = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	if s < 0 {
		goto a
	}
z:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if T != 0 {
		n = n + 36
		q = T
		goto y
	}
	U = 16837874
	V = Fn9540(m, U)
	a = m.M
	if -1 < V {
		goto E
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aX, 16876201)
	a = m.M
	d = aW
F:
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if a0&33554432 == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Y = b + 8
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a1 <= t {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = t + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(a2+t<<2))) = d
	u = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	if u < 0 {
		goto a
	}
	ab = 16905193
	ac = Fn9540(m, ab)
	a = m.M
	if -1 < ac {
		goto I
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, a5, 16876201)
	a = m.M
	e = a4
J:
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+84)))
	if a8&33554432 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = b + 8
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	if a9 <= v {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = v + 1
	ba = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ba+v<<2))) = e
	w = 0
j:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
k:
	if w < 0 {
		goto a
	}
	ai = 16853105
	aj = Fn9540(m, ai)
	a = m.M
	if -1 < aj {
		goto M
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bd, 16876201)
	a = m.M
	f = bc
N:
	if f == 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+84)))
	if bg&33554432 == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
O:
	bh = *(*int32)(unsafe.Add(a, uint32(b+16)))
	am = b + 8
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	if bh <= x {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = x + 1
	bi = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bi+x<<2))) = f
	y = 0
m:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto n
	}
	Fn2323(m, f)
	a = m.M
n:
	if y < 0 {
		goto a
	}
	ap = 16905176
	aq = Fn9540(m, ap)
	a = m.M
	if -1 < aq {
		goto Q
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bl, 16876201)
	a = m.M
	g = bk
R:
	if g == 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+84)))
	if bo&33554432 == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
S:
	bp = *(*int32)(unsafe.Add(a, uint32(b+16)))
	at = b + 8
	z = *(*int32)(unsafe.Add(a, uint32(at)))
	if bp <= z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = z + 1
	bq = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bq+z<<2))) = g
	A = 0
p:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto q
	}
	Fn2323(m, g)
	a = m.M
q:
	if A < 0 {
		goto a
	}
	aw = 16910525
	ax = Fn9540(m, aw)
	a = m.M
	if -1 < ax {
		goto U
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bt, 16876201)
	a = m.M
	h = bs
V:
	if h == 0 {
		goto a
	}
	if h == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+84)))
	if bw&33554432 == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
W:
	bx = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bx <= B {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = B + 1
	by = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(by+B<<2))) = h
	C = 0
s:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto t
	}
	Fn2323(m, h)
	a = m.M
t:
	if C < 0 {
		goto a
	}
	D = Fn2682(m, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		j = D
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE == 0 {
		aI = D
		goto u
	}
	j = D
b:
	return j
Y:
	b = E
	goto x
v:
	F = Fn4588(m, 19608672)
	a = m.M
	if F == 0 {
		goto Y
	}
	i = F
	goto w
u:
	Fn2323(m, b)
	a = m.M
	j = aI
	goto b
a:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		j = 0
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = 0
	if aG != 0 {
		j = aH
		goto b
	}
	aI = aH
	goto u
A:
	O = 0
	aQ = Fn3308(m, q, N, 1, O, O)
	a = m.M
	c = aQ
	goto B
c:
	Fn4503(m, 16937432, 569)
	a = m.M
	s = -1
	goto d
D:
	aV = Fn1700(m, b, c)
	a = m.M
	s = aV
	goto d
E:
	W = 0
	aY = Fn3308(m, U, V, 1, W, W)
	a = m.M
	d = aY
	goto F
f:
	Fn4503(m, 16937432, 569)
	a = m.M
	u = -1
	goto g
H:
	a3 = Fn1700(m, b, d)
	a = m.M
	u = a3
	goto g
I:
	ad = 0
	a6 = Fn3308(m, ab, ac, 1, ad, ad)
	a = m.M
	e = a6
	goto J
i:
	Fn4503(m, 16937432, 569)
	a = m.M
	w = -1
	goto j
L:
	bb = Fn1700(m, b, e)
	a = m.M
	w = bb
	goto j
M:
	ak = 0
	be = Fn3308(m, ai, aj, 1, ak, ak)
	a = m.M
	f = be
	goto N
l:
	Fn4503(m, 16937432, 569)
	a = m.M
	y = -1
	goto m
P:
	bj = Fn1700(m, b, f)
	a = m.M
	y = bj
	goto m
Q:
	ar = 0
	bm = Fn3308(m, ap, aq, 1, ar, ar)
	a = m.M
	g = bm
	goto R
o:
	Fn4503(m, 16937432, 569)
	a = m.M
	A = -1
	goto p
T:
	br = Fn1700(m, b, g)
	a = m.M
	A = br
	goto p
U:
	ay = 0
	bu = Fn3308(m, aw, ax, 1, ay, ay)
	a = m.M
	h = bu
	goto V
r:
	Fn4503(m, 16937432, 569)
	a = m.M
	C = -1
	goto s
X:
	bz = Fn1700(m, b, h)
	a = m.M
	C = bz
	goto s
}
func Fn4949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, d, Q, f, j, R, r, k, e, g, S, s, t, T, U, V int32
	var l, b, u, n, o, p, v, W, X, h, w, x, y, q, z, i int32
	var A, B, Y, C, D, E, F, Z, G, aa, H, I, ab, J, ac, ad int32
	var K, L, N, O, c int32
	P = m.G0
	d = P - 16
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Q & -2
	j = *(*int32)(unsafe.Add(a, uint32(f+112)))
	R = *(*int32)(unsafe.Add(a, uint32(j+76)))
	r = f + 128
	k = l2 - r
	e = k >> 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(R+e))))
	S = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if S != 0 {
		c = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(a, uint32(j+80)))
	if t == 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	l = T
h:
	b = Fn1784(m, k)
	a = m.M
	if b != 0 {
		goto i
	}
	c = -1
a:
	m.G0 = d + 16
	return c
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[91]))))
	l = U | V
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	if l&255 == u {
		goto d
	}
	n = r + k
	o = l
j:
	p = o & 255
	if uint32(p) < 16 {
		goto k
	}
	v = 4
	W = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(v)%32)))+uint32(_consts[92]))))
	h = W + v
l:
	w = base.I32_rotl(int32(-2), h)
	x = Fn4942(m, s, l0, d+8, -2147483646, base.I32_extend8_s(h), 6)
	a = m.M
	if x == 0 {
		goto e
	}
	if -1 < x {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		c = -1
		goto a
	}
	q = -1
	z = y + q
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		O = q
		goto f
	}
	c = q
	goto a
f:
	Fn2323(m, b)
	a = m.M
	c = O
	goto a
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		c = g
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		c = g
		goto a
	}
	O = g
	goto f
k:
	X = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[92]))))
	h = X
	goto l
e:
	K = o & w
	if K&255 != 0 {
		o = K
		goto j
	}
	goto d
m:
	i = *(*int32)(unsafe.Add(a, uint32(f+112)))
	A = *(*int32)(unsafe.Add(a, uint32(i+80)))
	if A == 0 {
		goto n
	}
	B = A + e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = Y & w
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	if C&255 == 0 {
		goto c
	}
b:
	goto e
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if E != 253 {
		H = E
		I = n
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+68)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = F + e*Z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = aa
	I = G
o:
	if H&255 != 237 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i+76)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ab+e))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(J)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[93]))))
	if ac == 0 {
		goto b
	}
	ad = 9
	*(*uint16)(unsafe.Add(a, uint32(n+2))) = uint16(ad)
	goto b
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i+22))))
	if int32(1)<<(uint(h)%32)&D != D {
		goto b
	}
	goto c
	goto c
}
func Fn4958(m *base.Module) int32 {
	a := m.M
	var e, b, D, E, n, c, F, o, p, k, l, G, d, H, q, r int32
	var s, I, f, J, t, u, g, K, v, w, h, L, x, y, i, N int32
	var z, A, B, C, j int32
	e = 0
	b = Fn2267(m, 19659096, 1013)
	a = m.M
	if b == e {
		j = e
		goto b
	}
	D = Fn2354(m, b, 16971428, 19659080)
	a = m.M
	if D != 0 {
		goto a
	}
	E = Fn2354(m, b, 16967902, 19659088)
	a = m.M
	if E != 0 {
		goto a
	}
	n = 0
	c = Fn2315(m, n)
	a = m.M
	if c == n {
		goto a
	}
	F = Fn2354(m, b, 16802715, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	if F != 0 {
		goto a
	}
	k = 0
	l = 17271424
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	d = Fn1784(m, int32(1)<<(uint(k)%32))
	a = m.M
	if d == 0 {
		goto a
	}
	H = Fn2354(m, c, G, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if H != 0 {
		goto a
	}
	s = k + 1
	if s != 19 {
		k = s
		l = l + 4
		goto i
	}
	I = Fn2354(m, c, 16955249, 19674560)
	a = m.M
	if I != 0 {
		goto a
	}
	f = Fn1784(m, 0)
	a = m.M
	J = Fn2354(m, b, 16972819, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	if J != 0 {
		goto a
	}
	g = Fn1784(m, 1)
	a = m.M
	K = Fn2354(m, b, 16972831, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	if K != 0 {
		goto a
	}
	h = Fn1784(m, 2)
	a = m.M
	L = Fn2354(m, b, 16972807, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	if L != 0 {
		goto a
	}
	i = Fn1784(m, 5)
	a = m.M
	N = Fn2354(m, b, 16972794, i)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	if N != 0 {
		goto a
	}
	j = b
b:
	return j
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		j = e
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		j = e
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn5020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, k, B, al, C, j, D, am, E, an, ao, F, G, ap, H int32
	var s, I, l, n, aq, ar, J, g, K, L, N, O, t, P, as, Q int32
	var at, c, R, au, S, u, T, U, av, h, V, W, X, Y, v, aw int32
	var ax, Z, aa, w, ay, d, o, az, aA, aB, p, ab, ac, x, aC, e int32
	var q, aD, aE, aF, r, f, aG, aH, ad, aI, ae, y, aJ, aK, z, af int32
	var ag, ah, aL, A, ai, aj, i int32
	ak = m.G0
	b = ak - 64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if k == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if B < 1 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = B
	j = al
j:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(D+-263) < 3 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[86])))
	if am&8 == 0 {
		goto l
	}
k:
	E = j + 4
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = *(*int32)(unsafe.Add(a, uint32(k+an<<2)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
l:
	F = j + 24
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G < 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+G<<2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
m:
	H = C + -1
	if H != 0 {
		C = H
		j = j + 44
		goto j
	}
i:
	Fn2582(m, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 0
h:
	s = 0
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	if n == I {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52]))) = ar + -1
	Fn2386(m, n)
	a = m.M
	g = n
o:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = g + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = t
	P = g + -4
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | as&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = s
	*(*int32)(unsafe.Add(a, uint32(g+8))) = s
	Q = K + 3824
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	c = g
p:
	if c == 0 {
		i = s
		goto a
	}
	R = l0 + 16
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1 <= au {
		goto q
	}
	i = c
a:
	m.G0 = b + 64
	return i
r:
	c = I
	goto p
n:
	J = Fn4588(m, 19608672)
	a = m.M
	if J == 0 {
		goto r
	}
	g = J
	goto o
q:
	S = 0
	u = S
	T = S
s:
	U = 8
	av = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	h = av + u
	V = *(*int32)(unsafe.Add(a, uint32(h+20)))
	W = *(*int32)(unsafe.Add(a, uint32(h+16)))
	X = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(h+U)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[86]))))
	if aw&1 == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Z = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+52))) = V
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	aa = 17010692
	w = 0
	ay = m.G0
	d = ay - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	o = Fn5126(m, aa, w)
	a = m.M
	if o < w {
		p = w
		goto b
	}
	if o != 0 {
		goto u
	}
	p = 19619644
b:
	m.G0 = d + 16
	f = p
v:
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	if aH&33554432 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
w:
	aI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = c + 8
	y = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aI <= y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = y + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aJ+y<<2))) = f
	z = 0
f:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	if z != 0 {
		goto d
	}
	ah = T + 1
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if ah < aL {
		u = u + 44
		T = ah
		goto s
	}
	i = c
	goto a
d:
	A = 0
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		i = A
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		i = A
		goto a
	}
	Fn2323(m, c)
	a = m.M
	i = A
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	ac = 17010701
	x = 0
	aC = m.G0
	e = aC - ab
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	q = Fn5126(m, ac, x)
	a = m.M
	if q < x {
		r = x
		goto c
	}
	if q != 0 {
		goto y
	}
	r = 19619644
c:
	m.G0 = e + 16
	f = r
	goto v
u:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	if o == 1 {
		aA = Fn5127(m, d+8, d+4)
		a = m.M
		p = aA
		goto b
	}
	aB = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = aB
	goto b
y:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aD
	if q == 1 {
		aE = Fn5127(m, e+8, e+4)
		a = m.M
		r = aE
		goto c
	}
	aF = Fn5128(m, e+8, e+4, 0, q)
	a = m.M
	r = aF
	goto c
e:
	Fn4503(m, 16937432, 569)
	a = m.M
	z = -1
	goto f
x:
	aK = Fn1700(m, c, f)
	a = m.M
	z = aK
	goto f
}
func Fn5206(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	b := m.M
	var t, u, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, l, P, Q, e, aD, R, aE, S, aF, T int64
	var aG, n, g, f, U, V, W, X, Y, c, Z, h, aa, ab, i, ac int64
	var ad, ae, j, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw int64
	var o, p, ax, ay, a, az, d, aH, aI, aJ, aK, aA, aL, aB, aC, aM int32
	var q, r, s int32
	t = l1 ^ 8387220255154660723
	u = l0 ^ 7816392313619706465
	v = l1 ^ 7237128888997146477
	w = l0 ^ 8317987319222330741
	if 8 <= l3 {
		goto g
	}
	O = w
	l = v
	a = l2
	P = t
	Q = u
	az = l3
h:
	d = 0
	e = 0
	switch az + -1 {
	case 0:
		aB = d
		aC = d
		goto a
	case 1:
		aA = d
		goto b
	case 2:
		goto i
	case 3:
		T = e
		goto c
	case 4:
		S = e
		goto d
	case 5:
		R = e
		goto e
	case 6:
		goto j
	default:
		n = e
		q = d
		r = d
		s = d
	}
f:
	g = 255
	f = 16
	U = n | base.I64_extend_i32_u(l3)<<56 | base.I64_extend_i32_u(r)&g<<(uint(f)%64) | base.I64_extend_i32_u(q)&g<<8 | base.I64_extend_i32_u(s)&g
	V = U ^ P
	W = V + Q
	X = base.I64_rotl(V, f) ^ W
	Y = l + O
	c = 32
	Z = X + base.I64_rotl(Y, c)
	h = 13
	aa = base.I64_rotl(l, h) ^ Y
	ab = W + aa
	i = 17
	ac = ab ^ base.I64_rotl(aa, i)
	ad = Z ^ U + ac
	ae = ad ^ base.I64_rotl(ac, h)
	j = 21
	af = base.I64_rotl(X, j) ^ Z
	ag = base.I64_rotl(ab, c) ^ g + af
	ah = ae + ag
	ai = base.I64_rotl(ae, i) ^ ah
	aj = base.I64_rotl(af, f) ^ ag
	ak = base.I64_rotl(ad, c) + aj
	al = ai + ak
	am = base.I64_rotl(ai, h) ^ al
	an = base.I64_rotl(aj, j) ^ ak
	ao = base.I64_rotl(ah, c) + an
	ap = am + ao
	aq = base.I64_rotl(am, i) ^ ap
	ar = base.I64_rotl(an, f) ^ ao
	as = base.I64_rotl(al, c) + ar
	at = base.I64_rotl(aq, h) ^ (aq + as)
	au = base.I64_rotl(ar, j) ^ as
	av = base.I64_rotl(ap, c) + au
	aw = at + av
	return base.I64_rotl(at, i) ^ base.I64_rotl(base.I64_rotl(au, f)^av, j) ^ base.I64_rotl(aw, c) ^ aw
g:
	x = w
	k = v
	o = l2
	y = t
	z = u
	p = l3
k:
	A = *(*int64)(unsafe.Add(b, uint32(o)))
	B = A ^ y
	C = B + z
	D = k + x
	E = base.I64_rotl(k, int64(13)) ^ D
	F = C + E
	G = F ^ base.I64_rotl(E, int64(17))
	H = base.I64_rotl(B, int64(16)) ^ C
	I = 32
	J = H + base.I64_rotl(D, I)
	K = base.I64_rotl(H, int64(21)) ^ J
	L = base.I64_rotl(F, I)
	N = J ^ A
	ax = p + -8
	ay = o + 8
	if 15 < uint32(p) {
		x = N
		k = G
		o = ay
		y = K
		z = L
		p = ax
		goto k
	}
	O = N
	l = G
	a = ay
	P = K
	Q = L
	az = ax
	goto h
a:
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	n = e
	q = aC
	r = aB
	s = aM
	goto f
b:
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	aB = aA
	aC = aL
	goto a
i:
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	aA = aK
	goto b
c:
	aG = int64(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	n = aG<<24 | T
	q = aI
	r = aH
	s = aJ
	goto f
d:
	aF = int64(*(*uint8)(unsafe.Add(b, uint32(a+4))))
	T = aF<<32 | S
	goto c
e:
	aE = int64(*(*uint8)(unsafe.Add(b, uint32(a+5))))
	S = aE<<40 | R
	goto d
j:
	aD = int64(*(*uint8)(unsafe.Add(b, uint32(a+6))))
	R = aD << 48
	goto e
}
func Fn5263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, V, n, W, g, u, h, v, w, x, o, q, b, y, z, A int32
	var B, X, Y, Z, c, p, C, aa, ab, d, i, r, ac, ad, ae, D int32
	var E, F, s, j, af, G, H, e, ag, I, J, K, k, ah, L, N int32
	var O, f, P, Q, R, ai, l, aj, S, T int32
	var U int64
	t = 0
	V = m.G0
	n = V - 16
	m.G0 = n
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn4747(m, W, 19701904)
	a = m.M
	if g == t {
		c = t
		goto b
	}
	u = 0
	h = Fn3643(m, g, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	if h == 0 {
		c = u
		goto b
	}
	x = 0
	o = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if o == 19619644 {
		b = x
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if q < 1 {
		b = x
		goto h
	}
	if 1073741823 < uint32(q) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = q + 1
n:
	b = o
h:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	if b == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = b
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		c = b
		goto b
	}
	Fn2323(m, b)
	a = m.M
	p = b
p:
	if p != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16899881
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16899163
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = n + 16
	return
q:
	C = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if C == 19619052 {
		goto j
	}
	aa = Fn2866(m, C, 19619052)
	a = m.M
	if aa != 0 {
		goto j
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	d = 0
r:
	i = Fn3310(m, 16941341)
	a = m.M
	if i != 0 {
		goto s
	}
	s = -1
t:
	if -1 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16941274
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16899163
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	p = c
	goto p
o:
	X = Fn4469(m)
	a = m.M
	if X != 0 {
		c = 0
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn4467(m, Z, 16899713)
	a = m.M
	c = Y
	goto b
u:
	if s != 0 {
		goto c
	}
	j = Fn3310(m, 16811200)
	a = m.M
	if j != 0 {
		goto v
	}
	e = 0
w:
	if e != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16899291
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16899163
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	ab = *(*int32)(unsafe.Add(a, uint32(p+8)))
	d = ab
	goto r
s:
	r = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if r == 19614240 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if ac&536870912 != 0 {
		goto e
	}
	ad = Fn2866(m, r, 19614240)
	a = m.M
	if ad != 0 {
		goto e
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	D = -1
y:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto k
	}
	Fn2323(m, i)
	a = m.M
k:
	s = D
	goto t
e:
	ae = Fn1989(m, d, i)
	a = m.M
	D = ae
	goto y
c:
	K = n + 12
	k = Fn3310(m, 16942000)
	a = m.M
	if k != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	O = -1
A:
	if -1 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16941935
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16899163
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
x:
	ag = Fn2031(m, d, 16941341, e)
	a = m.M
	if -1 < ag {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16941311
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16899163
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
v:
	af = Fn4799(m, j)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto l
	}
	Fn2323(m, j)
	a = m.M
l:
	e = af
	goto w
C:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
	goto c
B:
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	P = 0
	if f == P {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	if base.B2i32(f != P)&base.B2i32(f != 19619644) != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1+3856)))
	l = Fn2348(m, ai, 16840941)
	a = m.M
	if l != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16840922
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16899163
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
z:
	ah = Fn1954(m, d, k, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto m
	}
	Fn2323(m, k)
	a = m.M
m:
	O = ah
	goto A
d:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto a
D:
	aj = Fn2031(m, d, 16942000, l)
	a = m.M
	if !(-1 < aj) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16941970
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16899163
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
	goto d
}
func Fn5373(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, h, b, x, y, z, r, ak, A, al, B, am, i, an, j int32
	var ao, s, ap, aq, C, f, ar, D, as, k, at, au, av, aw, E, ax int32
	var F, G, ay, H, I, az, aA, J, aB, aC, aD, K, L, t, N, O int32
	var aE, c, aF, d, P, u, Q, R, S, T, e, l, aG, U, v, V int32
	var W, X, aH, aI, n, aJ, Y, Z, g, o, aa, ab, ac, ad, ae, aK int32
	var af, aL, aM, aN, aO, aP, aQ, aR, ag, aS, ah, aT, aU, aV, p, q int32
	var aW, aX, aY, aZ, a0, a1, a2, w int32
	_, _, _, _, _, _, _, _, _, _, _, _ = aw, aJ, aK, aM, aN, aU, aW, aY, aZ, a0, a1, a2
	ai = 0
	aj = m.G0
	h = aj - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == ai {
		goto e
	}
	x = b + 724
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = -1
	r = y + z
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	if r <= z {
		goto f
	}
	ak = 0
	A = *(*int32)(unsafe.Add(a, _consts[94]))
	if r == ak {
		goto g
	}
	if l0 != A {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if al != 0 {
	}
	B = b + 16
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = am & -17
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = i
	*(*int32)(unsafe.Add(a, _consts[19])) = i
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	an = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn4651(m, an, b, i)
	a = m.M
a:
	m.G0 = h + 16
	return
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	ag = 16890179
	aS = m.G0
	ah = aS - 16
	m.G0 = ah
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aT != 0 {
		goto i
	}
	aU = 0
	aV = 1
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(aV)
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	q = Fn9480(m, p)
	a = m.M
	aW = Fn5844(m, q, 17032012, 20)
	a = m.M
	aX = Fn9540(m, ag)
	a = m.M
	aY = Fn5844(m, q, ag, aX)
	a = m.M
	aZ = Fn5844(m, q, 17032206, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = h
	a0 = Fn9572(m, p, 16788511, h)
	a = m.M
	a1 = Fn9492(m, 10, p)
	a = m.M
	a2 = Fn9475(m, p)
	a = m.M
	w = 0
	Fn5228(m, q, w, w, w, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = *(*int32)(unsafe.Add(a, _consts[90]))
	aR = Fn9480(m, aQ)
	a = m.M
	Fn5228(m, aR, 1, 16891842, 17020917, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = *(*int32)(unsafe.Add(a, _consts[90]))
	aP = Fn9480(m, aO)
	a = m.M
	Fn5228(m, aP, 1, 16891842, 17018182, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(b+732)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+728)))
	if ao != 0 {
		goto j
	}
	if j == 0 {
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+732))) = 0
	f = b
c:
	ar = *(*int32)(unsafe.Add(a, uint32(f+120)))
	if ar != 0 {
	}
	D = f + 16
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = as & -17
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f+32))) = k
	*(*int32)(unsafe.Add(a, _consts[19])) = k
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Fn4651(m, at, f, k)
	a = m.M
k:
	if l0 == 0 {
		goto b
	}
	if l0 == A {
		goto b
	}
	if l0 == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if au != 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if av != 0 {
		goto n
	}
	Fn4007(m, l0)
	a = m.M
n:
	Fn4653(m, l0)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = l0
	E = 8
	ax = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	*(*int32)(unsafe.Add(a, _consts[19])) = ax
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	F = l0 + 16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G&E != 0 {
		J = G
		goto o
	}
	ay = 0
	H = *(*int32)(unsafe.Add(a, _consts[96]))
	if H == ay {
		goto p
	}
	I = H + 16
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = az & -9
p:
	*(*int32)(unsafe.Add(a, _consts[96])) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	J = aA | 8
o:
	*(*int32)(unsafe.Add(a, uint32(F))) = J | 16
	aB = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if aB == 0 {
		goto b
	}
	Fn4342(m, l0)
	a = m.M
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b+728)))
	if aC == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == aD {
		goto h
	}
	K = 0
	Fn5280(m, b, K, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b != L+114856 {
		goto q
	}
	base.MemoryCopy(m, b, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(L+3700))) = b
d:
	if j == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	N = t + 114852
	O = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97]))) = O + -1
	if O != 1 {
		goto r
	}
	aE = m.G0
	c = aE - 16
	m.G0 = c
	aF = base.I32_rem_u_s(N, int32(257))
	d = aF << 4
	P = d + 19661040
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	if u != 0 {
		goto s
	}
	Q = 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98]))) = Q
	R = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	if u == 0 {
		goto u
	}
	Fn5060(m, P)
	a = m.M
u:
	S = d + 19661044
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	if T == S {
		goto v
	}
	e = T
w:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e+-80)))
	if aG != N {
		goto x
	}
	U = 4
	v = e + U
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(l+U))) = V
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = l
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	X = 8
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(e+X))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))) = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + X
	*(*int32)(unsafe.Add(a, uint32(W))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
x:
	if l != S {
		e = l
		goto w
	}
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	aJ = base.B2i32(n == 1)
	if n == 1 {
		goto y
	}
	Y = n
z:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98]))) = Y
	if n == 1 {
		goto A
	}
	Fn5061(m, P)
	a = m.M
A:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == c+8 {
		goto B
	}
	g = Z
C:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = 4
	ab = g + aa
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(o+aa))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = o
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	ae = g + -76
	aK = Fn9358(m, ae)
	a = m.M
	af = g + -4
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
	aM = Fn9349(m, g+-52)
	a = m.M
	aN = Fn9362(m, ae)
	a = m.M
	if o != c+8 {
		g = o
		goto C
	}
B:
	m.G0 = c + 16
r:
	Fn2578(m, j)
	a = m.M
	goto a
j:
	s = b + 724
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	Fn5277(m, b)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + -1
	aq = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C == aq {
		goto k
	}
	f = C
	goto c
m:
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2578(m, b)
	a = m.M
	goto d
s:
	Q = u
	goto t
y:
	Y = 0
	goto z
i:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5392(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, a4, l, a5, a6, O, a7, P, a8, Q, a9, ba, D, bb, bc, R int32
	var bd, S, be, bf, bg, bh, bi, T, e, b, U, bj, V, s, W, X int32
	var bk, bl, bm, n, bn, bo, Y, Z, h, aa, bp, ab, E, bq, ac, ad int32
	var ae, af, ag, br, ah, bs, ai, aj, bt, ak, t, al, am, u, an, ao int32
	var v, ap, aq, ar, as, c, at, F, bu, au, w, bv, bw, bx, by, bz int32
	var bA, bB, bC, av, bD, G, aw, bE, ax, x, ay, az, y, bF, H, f int32
	var o, aA, aB, aC, z, aD, aE, aF, aG, I, aH, aI, i, J, aJ, bG int32
	var aK, A, aL, aM, j, bH, d, p, bI, aN, aO, bJ, bK, bL, bM, bN int32
	var bO, bP, q, K, bQ, bR, bS, aP, aQ, aR, bT, bU, bV, k, aS, bW int32
	var aT, B, aU, aV, bX, aW, bY, aX, L, bZ, C, aY, aZ, a0, a1, a2 int32
	var g int32
	var b0, a3, N int64
	_, _, _, _, _, _ = bh, bz, bL, bP, bV, bX
	r = 0
	a4 = m.G0
	l = a4 - 16
	m.G0 = l
	a5 = *(*int32)(unsafe.Add(a, _consts[101]))
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if O == r {
		P = r
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = a7
z:
	a8 = Fn4470(m, P, a5)
	a = m.M
	if a8 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = 1
	g = r
a:
	m.G0 = l + 16
	return g
A:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q != 0 {
		goto B
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[102])))
	if ba != 0 {
		g = r
		goto a
	}
	D = 0
	bb = *(*int32)(unsafe.Add(a, _consts[103]))
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if R == D {
		S = D
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = bd
D:
	be = Fn4470(m, S, bb)
	a = m.M
	if be == 0 {
		g = D
		goto a
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[104]))
	bh = Fn9475(m, bg)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	T = bi + 88
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	b = Fn2349(m, e, 19709052)
	a = m.M
	if b != 0 {
		goto E
	}
	U = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bj + 88
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	if s == U {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	if X != 0 {
		goto f
	}
	Fn2323(m, s)
	a = m.M
f:
	c = e
F:
	at = 19721924
	F = l + 12
	bu = m.G0
	au = 16
	w = bu - au
	m.G0 = w
	bv = *(*int32)(unsafe.Add(a, _consts[105]))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+87))))
	if bw&au != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	bz = Fn4454(m, by, 17030080, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	G = -1
m:
	m.G0 = w + 16
	if -1 < G {
		goto H
	}
	aw = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = bE + 88
	x = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	if x == aw {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto c
	}
	Fn2323(m, x)
	a = m.M
c:
	aW = 0
	bY = m.G0
	aX = 16
	L = bY - aX
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aW
	bZ = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn5580(m, 19721924, bZ, 17038673, aW)
	a = m.M
	m.G0 = L + aX
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if C == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto g
	}
	Fn2323(m, C)
	a = m.M
g:
	if c == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2
	g = a2
	goto a
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	goto C
E:
	bk = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&1 == 0 {
		goto I
	}
	bm = m.G0
	n = bm - 16
	m.G0 = n
	if b != 0 {
		goto J
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	N = -1
n:
	m.G0 = n + 16
	af = base.I32_wrap_i64(N)
	if af != -1 {
		u = af
		goto i
	}
	ag = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(br+88)))
	if ah == ag {
		ai = ag
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bs
K:
	if ai != 0 {
		goto L
	}
	u = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	v = 1
	if e == 0 {
		g = v
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		g = v
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		g = v
		goto a
	}
	Fn2323(m, e)
	a = m.M
	g = v
	goto a
M:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	c = b
	goto F
I:
	if b != 19619644 {
		goto M
	}
	u = 0
	goto i
J:
	bn = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+84)))
	Y = bo & 16777216
	if Y != 0 {
		h = b
		goto q
	}
	Z = Fn509(m, b)
	a = m.M
	if Z != 0 {
		h = Z
		goto q
	}
	N = -1
	goto n
q:
	aa = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(aa) {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_s(bp * (1 - aa&3))
	ac = 0
O:
	if Y != 0 {
		goto j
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
	b0 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if ac != 0 {
		goto P
	}
	a3 = b0
Q:
	N = a3
	goto n
N:
	ab = 8
	E = 1
	bq = Fn1805(m, h, n+ab, ab, E, E, E)
	a = m.M
	ac = int32(uint32(bq) >> 31)
	goto O
P:
	a3 = -1
	goto Q
L:
	aj = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = bt + 88
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	if t == aj {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto k
	}
	Fn2323(m, t)
	a = m.M
k:
	u = -1
	goto i
H:
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if y == 0 {
		goto r
	}
	if y == 19619644 {
		goto r
	}
	if y != 0 {
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bF, 16902401)
	a = m.M
	J = -1
s:
	if -1 < J {
		goto c
	}
	aJ = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = bG + 88
	A = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	if A == aJ {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto l
	}
	Fn2323(m, A)
	a = m.M
l:
	goto c
G:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	av = *(*int32)(unsafe.Add(a, uint32(bC+3840)))
	if av == 0 {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = bA
		goto m
	}
	bD = Fn1954(m, av, at, F)
	a = m.M
	G = bD
	goto m
r:
	j = *(*int32)(unsafe.Add(a, _consts[90]))
	bH = m.G0
	d = bH - 16
	m.G0 = d
	p = -1
	bI = Fn7545(m)
	a = m.M
	if bI != 0 {
		k = p
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+788)))
	if uint32(aO) <= uint32(d) {
		goto t
	}
	if uint32(d) < uint32(aO+-16384) {
		goto t
	}
	bJ = Fn4010(m, aN, 16796815)
	a = m.M
	if bJ != 0 {
		k = p
		goto d
	}
t:
	Fn9471(m, j)
	a = m.M
	if c != 0 {
		goto S
	}
	bK = Fn4657(m)
	a = m.M
	bL = Fn9501(m, 16979013, 5, 1, j)
	a = m.M
	Fn4658(m, bK)
	a = m.M
u:
	bT = Fn9474(m, j)
	a = m.M
	if bT != 0 {
		goto v
	}
	k = 0
d:
	m.G0 = d + 16
	if -1 < k {
		goto e
	}
	aS = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = bW + 88
	B = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	if B == aS {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto e
	}
	Fn2323(m, B)
	a = m.M
e:
	bX = Fn9475(m, j)
	a = m.M
	goto c
R:
	H = -1
	f = Fn2349(m, y, 19724252)
	a = m.M
	if f == 0 {
		i = H
		goto b
	}
	o = Fn2333(m, c)
	a = m.M
	if o != 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		i = H
		goto b
	}
	aB = -1
	aC = aA + aB
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		i = aB
		goto b
	}
	Fn2323(m, f)
	a = m.M
	J = -1
	goto s
b:
	J = i
	goto s
T:
	z = Fn903(m, f, o)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto w
	}
	Fn2323(m, o)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	Fn2323(m, f)
	a = m.M
x:
	if z == 0 {
		i = H
		goto b
	}
	I = 0
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		i = I
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		i = I
		goto b
	}
	Fn2323(m, z)
	a = m.M
	i = I
	goto b
v:
	bU = *(*int32)(unsafe.Add(a, _consts[106]))
	bV = Fn4497(m, bU)
	a = m.M
	Fn9471(m, j)
	a = m.M
	k = p
	goto d
S:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(0 < bM) {
		bN = Fn4657(m)
		a = m.M
		bO = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(d))) = bO
		bP = Fn9489(m, j, 16978716, d)
		a = m.M
		Fn4658(m, bN)
		a = m.M
		goto u
	}
	q = Fn2333(m, c)
	a = m.M
	if q == 0 {
		k = p
		goto d
	}
	K = Fn3380(m, q, d+12)
	a = m.M
	if K != 0 {
		goto U
	}
	aP = 1
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto y
	}
	Fn2323(m, q)
	a = m.M
y:
	if K == 0 {
		k = p
		goto d
	}
	if aP == 0 {
		goto v
	}
	goto u
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = Fn9501(m, K, 1, bQ, j)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = base.B2i32(bR == bS)
	goto V
}
func Fn5430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aq, b, ar, B, as, C, at, h, au, av, D, E, f, F, aw, G int32
	var w, ax, H, I, J, K, ay, L, az, N, O, aA, aB, P, aC, Q int32
	var aD, aE, x, aF, R, aG, S, T, aH, U, aI, V, aJ, aK, k, y int32
	var W, X, Y, aL, i int32
	var aM, Z, l, g, aa, ab, ac, ad int64
	var d, ae, j, n, c, af, o, p, ag, q, ah, ai, z, r, s, t float64
	var aj, u, ak, al, A, am, an, e, aN, ao, ap, v, aO float64
	aq = m.G0
	b = aq - 32
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ar+48)))
	if B != 0 {
		goto o
	}
	C = 0
p:
	if C == 0 {
		goto q
	}
	at = m.G0
	h = at - 16
	m.G0 = h
	if l0 != 0 {
		goto r
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	l = -1
f:
	m.G0 = h + 16
	if l != -1 {
		goto s
	}
	K = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if L == K {
		N = K
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = az
t:
	if N == 0 {
		goto g
	}
	O = 0
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if P == O {
		Q = O
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aC
u:
	aD = Fn4470(m, Q, aA)
	a = m.M
	if aD == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aE, 16800907)
	a = m.M
g:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if R == x {
		S = x
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aG
v:
	if S == 0 {
		goto c
	}
	i = -1
a:
	m.G0 = b + 32
	return i
c:
	i = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
	goto c
q:
	d = Fn1450(m, l0)
	a = m.M
	if base.F64_ne(d, float64(-1)) != 0 {
		goto h
	}
	T = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if U == T {
		V = T
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = aI
w:
	if V == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = -1
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(B+132)))
	C = base.B2i32(as != 0)
	goto p
r:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+84)))
	D = av & 16777216
	if D != 0 {
		f = l0
		goto i
	}
	E = Fn509(m, l0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	l = -1
	goto f
i:
	F = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if 15 < uint32(F) {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(aw * (1 - F&3))
	H = 0
y:
	if D != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	aM = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if H != 0 {
		goto z
	}
	Z = aM
A:
	l = Z
	goto f
x:
	G = 8
	w = 1
	ax = Fn1805(m, f, h+G, G, w, w, w)
	a = m.M
	H = int32(uint32(ax) >> 31)
	goto y
z:
	Z = -1
	goto A
h:
	if base.F64_eq(d, d) == 0 {
		aJ = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
		aK = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, aK, 17008344)
		a = m.M
		i = -1
		goto a
	}
	k = b + 8
	g = base.I64_reinterpret_f64(d)
	y = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	W = y + -1023
	if uint32(y) < 1075 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(k))) = d
	if g&4503599627370495 == 0 {
		goto C
	}
	if W == 1024 {
		ae = d
		goto j
	}
C:
	j = base.F64_reinterpret_i64(g & int64(-9223372036854775807-1))
e:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	n = base.F64_convert_i32_u(l3)
	c = base.F64_mul(j, n)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
	af = *(*float64)(unsafe.Add(a, uint32(b)+8))
	switch l4 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_ge(c, float64(0)) != 0 {
		goto G
	}
	an = base.F64_floor(am)
H:
	e = an
b:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = e
	if base.F64_ge(e, n) == 0 {
		goto I
	}
	ao = base.F64_sub(e, n)
	ap = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = ao
	v = base.F64_add(af, ap)
K:
	if base.F64_ge(v, float64(-9.223372036854776e+18)) == 0 {
		goto L
	}
	if base.F64_lt(v, float64(9.223372036854776e+18)) != 0 {
		goto M
	}
L:
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aL, 16800907)
	a = m.M
	i = -1
	goto a
j:
	j = ae
	goto e
B:
	if !(1022 < uint32(y)) {
		*(*int64)(unsafe.Add(a, uint32(k))) = g & int64(-9223372036854775807-1)
		j = d
		goto e
	}
	aa = base.I64_extend_i32_u(W)
	if g<<(uint(aa)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(k))) = d
		j = base.F64_reinterpret_i64(g & int64(-9223372036854775807-1))
		goto e
	}
	ab = int64(-4503599627370496) >> (uint(aa) % 64) & g
	*(*int64)(unsafe.Add(a, uint32(k))) = ab
	ae = base.F64_sub(d, base.F64_reinterpret_i64(ab))
	goto j
D:
	e = base.F64_floor(c)
	goto b
E:
	e = base.F64_ceil(c)
	goto b
F:
	ac = base.I64_reinterpret_f64(c)
	X = base.I32_wrap_i64(int64(uint64(ac)>>52)) & 2047
	if 1074 < uint32(X) {
		ai = c
		goto k
	}
	if 1021 < uint32(X) {
		goto N
	}
	z = base.F64_mul(c, float64(0))
O:
	if base.F64_ne(base.F64_abs(base.F64_sub(c, z)), float64(0.5)) != 0 {
		e = z
		goto b
	}
	r = base.F64_mul(c, float64(0.5))
	ad = base.I64_reinterpret_f64(r)
	Y = base.I32_wrap_i64(int64(uint64(ad)>>52)) & 2047
	if 1074 < uint32(Y) {
		al = r
		goto l
	}
	if 1021 < uint32(Y) {
		goto P
	}
	A = base.F64_mul(r, float64(0))
Q:
	e = base.F64_add(A, A)
	goto b
k:
	z = ai
	goto O
N:
	o = base.F64_abs(c)
	p = base.F64_sub(base.F64_add(base.F64_add(o, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), o)
	if base.F64_gt(p, float64(0.5)) == 0 {
		goto R
	}
	q = base.F64_add(base.F64_add(o, p), float64(-1))
m:
	if ac < 0 {
		goto S
	}
	ah = q
T:
	ai = ah
	goto k
R:
	ag = base.F64_add(o, p)
	if base.F64_le(p, float64(-0.5)) == 0 {
		q = ag
		goto m
	}
	q = base.F64_add(ag, float64(1))
	goto m
S:
	ah = base.F64_neg(q)
	goto T
l:
	A = al
	goto Q
P:
	s = base.F64_abs(r)
	t = base.F64_sub(base.F64_add(base.F64_add(s, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), s)
	if base.F64_gt(t, float64(0.5)) == 0 {
		goto U
	}
	u = base.F64_add(base.F64_add(s, t), float64(-1))
n:
	if ad < 0 {
		goto V
	}
	ak = u
W:
	al = ak
	goto l
U:
	aj = base.F64_add(s, t)
	if base.F64_le(t, float64(-0.5)) == 0 {
		u = aj
		goto n
	}
	u = base.F64_add(aj, float64(1))
	goto n
V:
	ak = base.F64_neg(u)
	goto W
G:
	an = base.F64_ceil(am)
	goto H
I:
	if base.F64_lt(e, float64(0)) == 0 {
		v = af
		goto K
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ao = base.F64_add(aN, n)
	ap = float64(-1)
	goto J
M:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_trunc_sat_f64_s(v)
	aO = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.I32_trunc_sat_f64_s(aO)
	goto c
}
func Fn5567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, b, p, q, R, r, k, s, t, l, u, v, S, w, x, T int32
	var y, U, n, z, A, V, e, B, W, X, f, Y, Z, aa, C, D int32
	var ab, ac, ad, E, ae, af, ag, ah, ai, aj, F, ak, al, j, am, an int32
	var G, ao, H, I, ap, aq, ar, as, at, au, av, J, aw, ax, K, d int32
	var g, L, ay, az, aA, h, N, O, P, aB, i, o, aC, aD, aE, c int32
	var aF, aG, aH, aI int64
	Q = m.G0
	b = Q - 80
	m.G0 = b
	p = 19699668
	if l2 != p {
		goto f
	}
	z = 1
g:
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	A = b + 32
	V = m.G0
	e = V - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	B = e + 12
	Fn3245(m, B)
	a = m.M
	W = Fn3325(m, B, 16842119, A)
	a = m.M
	if -1 < W {
		goto i
	}
	Fn3249(m, e+12)
	a = m.M
	f = 0
j:
	m.G0 = e + 48
	if f != 0 {
		goto k
	}
	c = 0
a:
	m.G0 = b + 80
	return c
h:
	if l1 != 0 {
		goto l
	}
	c = 1
	goto a
f:
	q = 0
	R = *(*int32)(unsafe.Add(a, _consts[108]))
	r = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if R != r {
		n = q
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[109]))
	s = 2
	t = 7
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	u = int32(uint32(l)>>(uint(s)%32)) & t
	if int32(uint32(k)>>(uint(s)%32))&t != u {
		n = q
		goto c
	}
	if l&32 == 0 {
		goto m
	}
	if l&64 != 0 {
		goto n
	}
	v = 28
o:
	w = l2 + v
p:
	if k&32 == 0 {
		goto q
	}
	if k&64 != 0 {
		goto r
	}
	x = 28
s:
	y = p + x
t:
	U = Fn9530(m, w, y, u*r)
	a = m.M
	n = base.B2i32(U == 0)
c:
	z = n
	goto g
m:
	S = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	w = S
	goto p
n:
	v = 20
	goto o
q:
	T = *(*int32)(unsafe.Add(a, _consts[110]))
	y = T
	goto t
r:
	x = 20
	goto s
k:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, aa, Z, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	E = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l3+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	Fn4518(m, ab, ac, ad+E, ae, af+E)
	a = m.M
	c = Y
	goto a
i:
	X = Fn3264(m, e+12)
	a = m.M
	f = X
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	F = l0 + 4
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak+60))))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	j = 0
	am = Fn5531(m, l0, l2, 6, l3, b+16)
	a = m.M
	if am == j {
		c = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an + 60
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	H = 7
	I = int32(uint32(al)>>(uint(H)%32)) & 1
	ap = ao&65407 | I<<(uint(H)%32)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ap)
	if I == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	av = Fn5532(m, l0, 19699668, 16, au, b)
	a = m.M
	if av == 0 {
		c = j
		goto a
	}
u:
	J = l0 + 4
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(aw+44))) = l4
	ax = Fn5529(m, l0, l1)
	a = m.M
	if ax == 0 {
		c = j
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if g == 0 {
		c = 1
		goto a
	}
	L = g + -1
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&2 != 0 {
		goto v
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	i = -1
b:
	if i < 0 {
		c = K
		goto a
	}
	o = 1
	if g == o {
		c = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+g<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aE
	c = o
	goto a
v:
	if d != 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	h = Fn1703(m, d, 0, aA)
	a = m.M
	if h != 0 {
		goto x
	}
	i = -1
	goto b
e:
	i = N
	goto b
w:
	aB = Fn1708(m, d, L, g, 0)
	a = m.M
	i = aB
	goto b
x:
	N = Fn1708(m, d, L, g, h)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
	i = N
	goto b
}
func Fn5923(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, aY, aZ, a0, e, G, L, d, H, N, I, O, P, J, a1, E int32
	var Q, a2, a3, R, a4, a5, S, a6, a7, a8, a9, h, T, ba, F, U int32
	var bb, bc, V, bd, be, W, bf, bg, bh, bi, i, j, bj, X, Y, k int32
	var bk, Z, aa, l, bl, ab, ac, n, bm, ad, ae, af, o, bn, ag, ah int32
	var p, bo, ai, aj, q, bp, ak, al, c, r, bq, am, an, s, br, ao int32
	var ap, t, bs, aq, ar, u, bt, as, at, v, bu, au, av, aw, w, bv int32
	var ax, ay, az, x, bw, aA, aB, y, bx, aC, aD, z, by, aE, aF, A int32
	var bz, aG, aH, B, bA, aI, aJ, C, bB, aK, aL, D, bC, aM, aN, aO int32
	var aP, bD, bE, aQ, bF, f, bG, aR, aS, aT, aU, bH, bI, aV, bJ, g int32
	var bK, aW, aX, b int32
	_, _, _ = aZ, a8, bh
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K == 19619052 {
		goto z
	}
	aY = Fn2866(m, K, 19619052)
	a = m.M
	if aY != 0 {
		goto z
	}
	aZ = Fn4492(m)
	a = m.M
	e = 0
C:
	G = 0
	L = Fn2882(m, G, 19853412, G, l0, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	d = -1
	if L == 0 {
		b = d
		goto a
	}
	H = 0
	N = Fn2882(m, H, 19853432, H, l0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+4))) = N
	if N == 0 {
		b = d
		goto a
	}
	I = 0
	O = Fn2882(m, I, 19853452, I, l0, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = O
	if O == 0 {
		b = d
		goto a
	}
	P = 0
	J = Fn4508(m, 16838083, P, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = J
	a1 = m.G0
	E = a1 - 16
	m.G0 = E
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q == 19619052 {
		goto A
	}
	a2 = Fn2866(m, Q, 19619052)
	a = m.M
	if a2 != 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a3, 16899825)
	a = m.M
	h = -1
b:
	m.G0 = E + 16
	if h < 0 {
		b = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ba = m.G0
	F = ba - 16
	m.G0 = F
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if U == 19619052 {
		goto B
	}
	bb = Fn2866(m, U, 19619052)
	a = m.M
	if bb != 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bc, 16899825)
	a = m.M
	i = -1
c:
	m.G0 = F + 16
	if i < 0 {
		b = d
		goto a
	}
	j = Fn1784(m, 15)
	a = m.M
	bj = Fn5134(m, l0, 16955401, j)
	a = m.M
	if j == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	if bj < 0 {
		b = d
		goto a
	}
	k = Fn1784(m, 8)
	a = m.M
	bk = Fn5134(m, l0, 16973153, k)
	a = m.M
	if k == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	if bk < 0 {
		b = d
		goto a
	}
	l = Fn1784(m, 8)
	a = m.M
	bl = Fn5134(m, l0, 16965856, l)
	a = m.M
	if l == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto f
	}
	Fn2323(m, l)
	a = m.M
f:
	if bl < 0 {
		b = d
		goto a
	}
	n = Fn1784(m, 16384)
	a = m.M
	bm = Fn5134(m, l0, 16969462, n)
	a = m.M
	if n == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	if bm < 0 {
		b = d
		goto a
	}
	af = 0
	o = Fn1784(m, af)
	a = m.M
	bn = Fn5134(m, l0, 16964049, o)
	a = m.M
	if o == af {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto h
	}
	Fn2323(m, o)
	a = m.M
h:
	if bn < 0 {
		b = d
		goto a
	}
	p = Fn1784(m, 1)
	a = m.M
	bo = Fn5134(m, l0, 16973451, p)
	a = m.M
	if p == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	Fn2323(m, p)
	a = m.M
i:
	if bo < 0 {
		b = d
		goto a
	}
	q = Fn1784(m, 9)
	a = m.M
	bp = Fn5134(m, l0, 16964008, q)
	a = m.M
	if q == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto j
	}
	Fn2323(m, q)
	a = m.M
j:
	if bp < 0 {
		b = d
		goto a
	}
	c = -1
	r = Fn1784(m, c)
	a = m.M
	bq = Fn5134(m, l0, 16964027, r)
	a = m.M
	if r == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto k
	}
	Fn2323(m, r)
	a = m.M
k:
	if bq < 0 {
		b = c
		goto a
	}
	s = Fn1784(m, 1)
	a = m.M
	br = Fn5134(m, l0, 16973214, s)
	a = m.M
	if s == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto l
	}
	Fn2323(m, s)
	a = m.M
l:
	if br < 0 {
		b = c
		goto a
	}
	t = Fn1784(m, 2)
	a = m.M
	bs = Fn5134(m, l0, 16944806, t)
	a = m.M
	if t == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto m
	}
	Fn2323(m, t)
	a = m.M
m:
	if bs < 0 {
		b = c
		goto a
	}
	u = Fn1784(m, 3)
	a = m.M
	bt = Fn5134(m, l0, 16971059, u)
	a = m.M
	if u == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto n
	}
	Fn2323(m, u)
	a = m.M
n:
	if bt < 0 {
		b = c
		goto a
	}
	v = Fn1784(m, 4)
	a = m.M
	bu = Fn5134(m, l0, 16973003, v)
	a = m.M
	if v == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto o
	}
	Fn2323(m, v)
	a = m.M
o:
	if bu < 0 {
		b = c
		goto a
	}
	aw = 0
	w = Fn1784(m, aw)
	a = m.M
	bv = Fn5134(m, l0, 16944891, w)
	a = m.M
	if w == aw {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto p
	}
	Fn2323(m, w)
	a = m.M
p:
	if bv < 0 {
		b = c
		goto a
	}
	az = 0
	x = Fn1784(m, az)
	a = m.M
	bw = Fn5134(m, l0, 16967426, x)
	a = m.M
	if x == az {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto q
	}
	Fn2323(m, x)
	a = m.M
q:
	if bw < 0 {
		b = c
		goto a
	}
	y = Fn1784(m, 1)
	a = m.M
	bx = Fn5134(m, l0, 16967450, y)
	a = m.M
	if y == 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto r
	}
	Fn2323(m, y)
	a = m.M
r:
	if bx < 0 {
		b = c
		goto a
	}
	z = Fn1784(m, 2)
	a = m.M
	by = Fn5134(m, l0, 16967466, z)
	a = m.M
	if z == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto s
	}
	Fn2323(m, z)
	a = m.M
s:
	if by < 0 {
		b = c
		goto a
	}
	A = Fn1784(m, 3)
	a = m.M
	bz = Fn5134(m, l0, 16967437, A)
	a = m.M
	if A == 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto t
	}
	Fn2323(m, A)
	a = m.M
t:
	if bz < 0 {
		b = c
		goto a
	}
	B = Fn1784(m, 4)
	a = m.M
	bA = Fn5134(m, l0, 16967479, B)
	a = m.M
	if B == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto u
	}
	Fn2323(m, B)
	a = m.M
u:
	if bA < 0 {
		b = c
		goto a
	}
	C = Fn1784(m, 5)
	a = m.M
	bB = Fn5134(m, l0, 16966756, C)
	a = m.M
	if C == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto v
	}
	Fn2323(m, C)
	a = m.M
v:
	if bB < 0 {
		b = c
		goto a
	}
	D = Fn1784(m, 6)
	a = m.M
	bC = Fn5134(m, l0, 16956594, D)
	a = m.M
	if D == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto w
	}
	Fn2323(m, D)
	a = m.M
w:
	if bC < 0 {
		b = c
		goto a
	}
	aO = 16983231
	aP = Fn9540(m, aO)
	a = m.M
	if -1 < aP {
		goto D
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bE, 16876201)
	a = m.M
	f = bD
E:
	bG = Fn5134(m, l0, 16964196, f)
	a = m.M
	if f == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto x
	}
	Fn2323(m, f)
	a = m.M
x:
	if bG < 0 {
		b = c
		goto a
	}
	aT = 16983231
	aU = Fn9540(m, aT)
	a = m.M
	if -1 < aU {
		goto F
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bI, 16876201)
	a = m.M
	g = bH
G:
	bK = Fn5134(m, l0, 16964118, g)
	a = m.M
	if g == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto y
	}
	Fn2323(m, g)
	a = m.M
y:
	b = bK >> 31
a:
	return b
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = a0
	goto C
A:
	if J != 0 {
		goto H
	}
	R = -1
	a4 = Fn4469(m)
	a = m.M
	if a4 != 0 {
		h = R
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a5, 16965334)
	a = m.M
	h = R
	goto b
H:
	S = Fn2277(m, l0)
	a = m.M
	if S == 0 {
		a6 = *(*int32)(unsafe.Add(a, _consts[7]))
		a7 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(E))) = a7
		a8 = Fn4454(m, a6, 16940840, E)
		a = m.M
		h = -1
		goto b
	}
	a9 = Fn2031(m, S, 16838532, J)
	a = m.M
	h = a9
	goto b
B:
	if T != 0 {
		goto I
	}
	V = -1
	bd = Fn4469(m)
	a = m.M
	if bd != 0 {
		i = V
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, be, 16965334)
	a = m.M
	i = V
	goto c
I:
	W = Fn2277(m, l0)
	a = m.M
	if W == 0 {
		bf = *(*int32)(unsafe.Add(a, _consts[7]))
		bg = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(F))) = bg
		bh = Fn4454(m, bf, 16940840, F)
		a = m.M
		i = -1
		goto c
	}
	bi = Fn2031(m, W, 16837908, T)
	a = m.M
	i = bi
	goto c
D:
	aQ = 0
	bF = Fn3308(m, aO, aP, 1, aQ, aQ)
	a = m.M
	f = bF
	goto E
F:
	aV = 0
	bJ = Fn3308(m, aT, aU, 1, aV, aV)
	a = m.M
	g = bJ
	goto G
}
func Fn6245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, X, f, Y, Z, t, u, d, o, b, q, v, aa, g, ab, ac int32
	var w, x, c, y, z, A, B, C, ad, ae, af, p, h, ag, i, D int32
	var ah, E, F, G, ai, H, aj, ak, al, am, an, j, I, J, k, K int32
	var L, r, N, O, e, P, Q, R, S, l, T, n, s, U, V int32
	_ = an
	if l2 == 0 {
		W = Fn1784(m, 1)
		a = m.M
		return W
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn509(m, X)
	a = m.M
	if f != 0 {
		goto n
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	if l2 == 1 {
		goto o
	}
	if l2 < 2 {
		n = d
		goto b
	}
	o = 19674560
	b = d
	q = l1 + 4
	v = l2 + -1
p:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	g = Fn509(m, aa)
	a = m.M
	if g != 0 {
		goto q
	}
	c = 0
f:
	if c != 0 {
		goto r
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		n = y
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		n = y
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
o:
	s = Fn574(m, d)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 1073741823 {
		goto s
	}
	return s
b:
	return n
e:
	n = 0
	goto b
n:
	Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Y == 19610276 {
		d = f
		goto d
	}
	Z = Fn1783(m, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	d = Z
	goto d
r:
	if b != o {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		l = o
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		l = o
		goto c
	}
	Fn2323(m, c)
	a = m.M
	l = o
c:
	T = v + -1
	if T != 0 {
		b = l
		q = q + 4
		v = T
		goto p
	}
	n = l
	goto b
q:
	ab = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ab == 19610276 {
		c = g
		goto f
	}
	ac = Fn1783(m, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	c = ac
	goto f
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ad&3 == 1 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ae&3 != 1 {
		goto v
	}
u:
	af = Fn1784(m, 0)
	a = m.M
	e = af
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if e == 0 {
		goto e
	}
	l = e
	goto c
v:
	p = 0
	h = Fn1849(m, b, c)
	a = m.M
	if h == p {
		e = p
		goto a
	}
	ag = m.G0
	i = ag - 16
	m.G0 = i
	D = Fn540(m, b, h, 116)
	a = m.M
	if D != 19620436 {
		j = D
		goto w
	}
	ah = 0
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, _consts[55])) = F
	if F != 0 {
		goto k
	}
	Fn2323(m, 19620436)
	a = m.M
k:
	G = 4
	ai = *(*int32)(unsafe.Add(a, uint32(h+G)))
	H = 12
	aj = *(*int32)(unsafe.Add(a, uint32(ai+H)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+G)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 16984757
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aj
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	an = Fn4454(m, am, 17025835, i)
	a = m.M
	j = ah
w:
	m.G0 = i + 16
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto l
	}
	Fn2323(m, h)
	a = m.M
l:
	if j == 0 {
		e = p
		goto a
	}
	k = Fn548(m, j, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto m
	}
	Fn2323(m, j)
	a = m.M
m:
	if k == 0 {
		e = p
		goto a
	}
	r = Fn574(m, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		e = r
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		e = r
		goto a
	}
	Fn2323(m, k)
	a = m.M
	e = r
	goto a
s:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		return s
	}
	Fn2323(m, d)
	a = m.M
	return s
}
func Fn6302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, d, R, w, p, S, q, k, T, x, U, y, V, W, X, z int32
	var Y, Z, e, aa, c, ab, o, ac, ad, ae, f, A, af, B, ag, C int32
	var ah, h, ai, aj, b, ak, D, r, al, s, l, am, E, an, F, ao int32
	var ap, aq, G, ar, as, g, at, H, I, J, K, i, L, N, n, au int32
	var O, t, u, av, v, P, aw, ax, j int32
	_, _ = aj, ax
	Q = m.G0
	d = Q - 16
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	w = l1 + 92
	p = *(*int32)(unsafe.Add(a, uint32(w)))
	if R-p < l2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = p + l2
	S = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	c = S + p
k:
	if 4 < uint32(l2) {
		goto l
	}
	f = l2
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 1 {
		h = A
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	B = af<<8 | A
	if f == 2 {
		h = B
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	C = ag<<16 | B
	if f == 3 {
		h = C
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	h = ah<<24 | C
f:
	if -1 < h {
		goto m
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2147483647
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = Fn4454(m, ai, 16817059, d)
	a = m.M
	j = -1
c:
	m.G0 = d + 16
	return j
j:
	q = d + 12
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if k <= l2^2147483647 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, T, 17013340)
	a = m.M
	e = -1
a:
	if !(0 <= e) {
		j = -1
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = aa
	goto k
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if x < 0 {
		goto h
	}
	if x <= k {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, U, 16897631)
	a = m.M
	e = -1
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if W != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, X, 16927231)
	a = m.M
	e = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	y = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = y
	if y-k < l2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = k + l2
	V = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(q))) = V + k
	e = l2
	goto a
p:
	z = Fn6311(m, l0, l1, l2)
	a = m.M
	if !(0 <= z) {
		e = -1
		goto a
	}
	if !(uint32(l2) <= uint32(z)) {
		Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, Y, 16927231)
		a = m.M
		e = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l2
	Z = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	e = l2
	goto a
m:
	b = h | h>>31
	ak = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	D = l1 + 92
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if ak-r < b {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = r + b
	al = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	H = al + r
r:
	I = -1
	J = Fn3308(m, H, b, 0, 16806747, 0)
	a = m.M
	if J == 0 {
		j = I
		goto c
	}
	K = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = *(*int32)(unsafe.Add(a, uint32(i+12)))
	N = i + K
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	au = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if n != au {
		v = n
		P = L
		goto s
	}
	O = int32(uint32(n)>>3) + 6
	if uint32(n^2147483647) < uint32(O) {
		goto g
	}
	t = O + n
	if 536870911 < uint32(t) {
		goto g
	}
	u = Fn2581(m, L, t<<2)
	a = m.M
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i+24))) = t
	*(*int32)(unsafe.Add(a, uint32(i+12))) = u
	av = *(*int32)(unsafe.Add(a, uint32(i+8)))
	v = av
	P = u
s:
	*(*int32)(unsafe.Add(a, uint32(N))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(P+v<<2))) = J
	j = 0
	goto c
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ab != 0 {
		goto e
	}
	o = 4
	if l2 == 5 {
		f = o
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if ac != 0 {
		goto e
	}
	if l2 == 6 {
		f = o
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if ad != 0 {
		goto e
	}
	if l2 == 7 {
		f = o
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	if ae != 0 {
		goto e
	}
	f = o
	goto d
q:
	s = d + 12
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if l <= b^2147483647 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, am, 17013340)
	a = m.M
	g = -1
b:
	if !(0 <= g) {
		j = -1
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = at
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if E < 0 {
		goto i
	}
	if E <= l {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, an, 16897631)
	a = m.M
	g = -1
	goto b
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ap != 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, aq, 16927231)
	a = m.M
	g = -1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = F
	if F-l < b {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l + b
	ao = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + l
	g = b
	goto b
v:
	G = Fn6311(m, l0, l1, b)
	a = m.M
	if !(0 <= G) {
		g = -1
		goto b
	}
	if !(uint32(b) <= uint32(G)) {
		ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, ar, 16927231)
		a = m.M
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b
	as = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	g = b
	goto b
g:
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = Fn1228(m, aw)
	a = m.M
	j = I
	goto c
}
func Fn6530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, ah, ai, aj, ak, G, t, al, am, an, ao, H, e, ap, aq, f int32
	var k, ar, as, at, l, au, g, n, I, av, aw, ax, d, ay, az, aA int32
	var aB, aC, aD, aE, o, J, K, b, aF, p, u, aG, aH, L, N, v int32
	var O, aI, P, aJ, Q, h, aK, q, w, aL, aM, R, S, x, T, aN int32
	var U, aO, V, i, aP, r, y, aQ, aR, W, X, z, Y, aS, Z, aT int32
	var aa, j, aU, s, ab, aV, aW, ac, ad, A, ae, aX, af, aY, ag, B int32
	var C, D, E, c int32
	_ = aD
	F = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	ai = *(*int32)(unsafe.Add(a, _consts[111]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+F)))
	if ah != aj {
		goto i
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	t = ak<<8 | G
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	e = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[112])))
	if uint32(H) < 3 {
		f = e
		goto c
	}
	if G&3 != 0 {
		f = e
		goto c
	}
	ap = base.I32_rem_u_s(t, int32(100))
	if ap == 0 {
		goto j
	}
	f = e + 1
c:
	k = t + -1
	ar = base.I32_div_s(k, int32(4))
	as = base.I32_div_s(k, int32(-100))
	at = base.I32_div_s(k, int32(400))
	B = al
	C = am
	D = an
	E = ar + ao + k*365 + as + at + f
d:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(E+-719163)*86400 + base.I64_extend_i32_s(C*60+B+D*3600)
	c = 0
a:
	return c
i:
	l = 0
	au = m.G0
	g = au - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == l {
		goto k
	}
	d = Fn2348(m, l0, 16870296)
	a = m.M
	if d != 0 {
		goto l
	}
	b = 0
b:
	m.G0 = g + 16
	if b != 0 {
		goto m
	}
	return -1
j:
	aq = base.I32_rem_u_s(t, int32(400))
	if aq != 0 {
		f = e
		goto c
	}
	f = e + 1
	goto c
m:
	aF = m.G0
	p = aF - 16
	m.G0 = p
	u = Fn1789(m, b, p+12)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aG == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aH, 16876685)
	a = m.M
n:
	m.G0 = p + 16
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	v = -1
	if u != v {
		goto o
	}
	O = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if P == O {
		Q = O
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aJ
p:
	if Q != 0 {
		c = v
		goto a
	}
o:
	h = Fn2348(m, l0, 16835011)
	a = m.M
	if h == 0 {
		c = v
		goto a
	}
	aK = m.G0
	q = aK - 16
	m.G0 = q
	w = Fn1789(m, h, q+12)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aL == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aM, 16876685)
	a = m.M
q:
	m.G0 = q + 16
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	x = -1
	if w != x {
		goto r
	}
	T = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(aN+88)))
	if U == T {
		V = T
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = aO
s:
	if V != 0 {
		c = x
		goto a
	}
r:
	i = Fn2348(m, l0, 16888861)
	a = m.M
	if i == 0 {
		c = x
		goto a
	}
	aP = m.G0
	r = aP - 16
	m.G0 = r
	y = Fn1789(m, i, r+12)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aQ == 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aR, 16876685)
	a = m.M
t:
	m.G0 = r + 16
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	z = -1
	if y != z {
		goto u
	}
	Y = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if Z == Y {
		aa = Y
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aT
v:
	if aa != 0 {
		c = z
		goto a
	}
u:
	j = Fn2348(m, l0, 16921396)
	a = m.M
	if j == 0 {
		c = z
		goto a
	}
	aU = m.G0
	s = aU - 16
	m.G0 = s
	ab = Fn1789(m, j, s+12)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aW, 16876685)
	a = m.M
w:
	m.G0 = s + 16
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	A = -1
	if ab == A {
		goto x
	}
	B = ab
	C = y
	D = w
	E = u
	goto d
k:
	I = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if I == 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if av != 0 {
		b = 0
		goto b
	}
y:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, n, ax, 16896653)
	a = m.M
	b = aw
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	ay = Fn2373(m, d)
	a = m.M
	if ay != 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = Fn4459(m, n, aC, 16904163, g)
	a = m.M
	o = aB
A:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		b = o
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		b = o
		goto b
	}
	Fn2323(m, d)
	a = m.M
	b = o
	goto b
z:
	aE = Fn910(m, n, d, l, l)
	a = m.M
	o = aE
	goto A
x:
	ae = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if af == ae {
		ag = ae
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aY
B:
	if ag != 0 {
		c = A
		goto a
	}
	B = A
	C = y
	D = w
	E = u
	goto d
}
func Fn6621(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var as, c, at, F, G, au, H, s, I, J, K, t, L, av, x, y int32
	var N, O, u, n, v, aw int32
	var P, Q, R, S, T, U, g, h, i, d, V, W, e, f, z, X float64
	var Y, Z, aa, o, A, ab, p, B, ac, w, ax, ad, ae, af, ag, ah float64
	var j, k, ay, ai, az, aj, ak, aA, q, al, am, l, aB, aC, aD, r float64
	var aE, C, b float64
	var aF, aG, D, an, ao, ap, aq, ar, E int64
	_ = av
	as = m.G0
	c = as - 16
	m.G0 = c
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto i
	}
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto j
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = at
	P = base.F64_copysign(float64(1), l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto k
	}
	if base.F64_eq(P, float64(1)) != 0 {
		goto l
	}
	F = 1
m:
	s = F
b:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l2)<<1) {
		goto n
	}
	R = base.F64_copysign(float64(1), l2)
	if base.F64_eq(l2, float64(0)) != 0 {
		goto o
	}
	if base.F64_eq(R, float64(1)) != 0 {
		goto p
	}
	I = 1
q:
	t = I
c:
	L = s*112 + 17552704 + t<<4
	aF = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
r:
	m.G0 = c + 16
	return
j:
	T = base.F64_abs(l1)
	if base.F64_gt(T, float64(4.4942328371557893e+307)) != 0 {
		goto s
	}
	if base.F64_gt(base.F64_abs(l2), float64(4.4942328371557893e+307)) == 0 {
		goto t
	}
s:
	U = float64(0.5)
	g = base.F64_abs(base.F64_mul(l1, U))
	h = base.F64_abs(base.F64_mul(l2, U))
	av = base.B2i32(uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)))
	if uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)) {
		goto u
	}
	i = h
v:
	D = base.I64_reinterpret_f64(i)
	an = int64(uint64(D) >> 52)
	if an == 2047 {
		ac = i
		goto f
	}
	if uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)) {
		goto w
	}
	d = g
x:
	if base.B2i32(D == 0) == 0 {
		goto y
	}
	w = d
d:
	ax = Fn9440(m, w)
	a = m.M
	am = base.F64_copysign(base.F64_add(ax, float64(1.3862943611198906)), l1)
	l = T
z:
	*(*float64)(unsafe.Add(a, uint32(l0))) = am
	if base.F64_eq(l, l)&base.F64_eq(l2, l2) != 0 {
		goto A
	}
	b = base.F64_add(l2, l)
a:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = b
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = aw
	goto r
i:
	au = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = au
	if base.F64_eq(l1, l1) != 0 {
		goto B
	}
	s = 6
	goto b
k:
	if base.F64_eq(P, float64(1)) != 0 {
		goto C
	}
	G = 2
D:
	s = G
	goto b
l:
	F = 4
	goto m
C:
	G = 3
	goto D
B:
	Q = float64(1)
	if base.F64_eq(base.F64_copysign(Q, l1), Q) != 0 {
		goto E
	}
	H = 0
F:
	s = H
	goto b
E:
	H = 5
	goto F
n:
	if base.F64_eq(l2, l2) != 0 {
		goto G
	}
	t = 6
	goto c
o:
	if base.F64_eq(R, float64(1)) != 0 {
		goto H
	}
	J = 2
I:
	t = J
	goto c
p:
	I = 4
	goto q
H:
	J = 3
	goto I
G:
	S = float64(1)
	if base.F64_eq(base.F64_copysign(S, l2), S) != 0 {
		goto J
	}
	K = 0
K:
	t = K
	goto c
J:
	K = 5
	goto K
t:
	ad = float64(1)
	Fn6618(m, c, base.F64_add(l2, ad), base.F64_neg(l1))
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Fn6618(m, c, base.F64_sub(ad, l2), l1)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(c)))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j = base.F64_sub(base.F64_mul(ae, ah), base.F64_mul(ag, af))
	k = base.F64_abs(j)
	aq = base.I64_reinterpret_f64(j)
	x = base.I32_wrap_i64(int64(uint64(aq)>>52)) & 2047
	if uint32(x) < 1049 {
		goto L
	}
	ay = Fn9440(m, k)
	a = m.M
	q = base.F64_add(ay, float64(0.6931471805599453))
e:
	if aq < 0 {
		goto M
	}
	al = q
N:
	am = al
	l = base.F64_sub(base.F64_mul(ae, ag), base.F64_mul(af, ah))
	goto z
f:
	w = ac
	goto d
u:
	i = g
	goto v
w:
	d = h
	goto x
y:
	ao = base.I64_reinterpret_f64(d)
	ap = int64(uint64(ao) >> 52)
	if ap == 2047 {
		w = d
		goto d
	}
	if !(base.I32_wrap_i64(ap)-base.I32_wrap_i64(an) < 65) {
		w = base.F64_add(g, h)
		goto d
	}
	if uint64(ao) < 6908521828386340864 {
		goto O
	}
	V = float64(1.90109156629516e-211)
	e = base.F64_mul(i, V)
	f = base.F64_mul(d, V)
	z = float64(5.260135901548374e+210)
g:
	X = base.F64_mul(f, f)
	Y = base.F64_mul(e, e)
	Z = float64(1.34217729e+08)
	aa = base.F64_mul(e, Z)
	o = base.F64_add(aa, base.F64_sub(e, aa))
	A = base.F64_sub(e, o)
	ab = base.F64_mul(f, Z)
	p = base.F64_add(ab, base.F64_sub(f, ab))
	B = base.F64_sub(f, p)
	ac = base.F64_mul(z, base.F64_sqrt(base.F64_add(X, base.F64_add(Y, base.F64_add(base.F64_add(base.F64_mul(A, A), base.F64_add(base.F64_mul(base.F64_add(o, o), A), base.F64_sub(base.F64_mul(o, o), Y))), base.F64_add(base.F64_mul(B, B), base.F64_add(base.F64_mul(base.F64_add(p, p), B), base.F64_sub(base.F64_mul(p, p), X))))))))
	goto f
O:
	if 2580562586483294207 < uint64(D) {
		e = i
		f = d
		z = float64(1)
		goto g
	}
	W = float64(5.260135901548374e+210)
	e = base.F64_mul(i, W)
	f = base.F64_mul(d, W)
	z = float64(1.90109156629516e-211)
	goto g
L:
	if !(uint32(x) < 1024) {
		ai = float64(1)
		az = Fn9440(m, base.F64_add(base.F64_add(k, k), base.F64_div(ai, base.F64_add(k, base.F64_sqrt(base.F64_add(base.F64_mul(j, j), ai))))))
		a = m.M
		q = az
		goto e
	}
	if uint32(x) < 997 {
		q = k
		goto e
	}
	aj = base.F64_mul(j, j)
	ak = float64(1)
	aA = Fn9442(m, base.F64_add(k, base.F64_div(aj, base.F64_add(base.F64_sqrt(base.F64_add(aj, ak)), ak))))
	a = m.M
	q = aA
	goto e
M:
	al = base.F64_neg(q)
	goto N
A:
	ar = base.I64_reinterpret_f64(l)
	y = base.I32_wrap_i64(int64(uint64(ar) >> 32))
	N = base.I32_wrap_i64(ar)
	if y+-1072693248|N == 0 {
		aB = Fn9411(m, l2)
		a = m.M
		b = aB
		goto a
	}
	O = int32(uint32(y)>>30) & 2
	E = base.I64_reinterpret_f64(l2)
	u = O | base.I32_wrap_i64(int64(uint64(E)>>63))
	n = base.I32_wrap_i64(int64(uint64(E)>>32)) & 2147483647
	if n|base.I32_wrap_i64(E) != 0 {
		goto P
	}
	switch u {
	default:
		C = l2
	case 2:
		goto Q
	case 3:
		goto R
	}
h:
	b = C
	goto a
S:
	aE = *(*float64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[113])))
	C = aE
	goto h
T:
	if n == 2146435072 {
		goto U
	}
	if uint32(n) <= uint32(v+67108864) {
		goto V
	}
U:
	b = base.F64_copysign(float64(1.5707963267948966), l2)
	goto a
R:
	b = float64(-3.141592653589793)
	goto a
Q:
	b = float64(3.141592653589793)
	goto a
P:
	v = y & 2147483647
	if v|N == 0 {
		b = base.F64_copysign(float64(1.5707963267948966), l2)
		goto a
	}
	if v != 2146435072 {
		goto T
	}
	if n != 2146435072 {
		goto S
	}
	aC = *(*float64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[114])))
	b = aC
	goto a
V:
	if O == 0 {
		goto W
	}
	if uint32(n+67108864) < uint32(v) {
		r = float64(0)
		goto X
	}
W:
	aD = Fn9411(m, base.F64_abs(base.F64_div(l2, l)))
	a = m.M
	r = aD
X:
	switch u {
	default:
		C = r
		goto h
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
	}
	b = base.F64_add(base.F64_add(r, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
Z:
	b = base.F64_sub(float64(3.141592653589793), base.F64_add(r, float64(-1.2246467991473532e-16)))
	goto a
Y:
	b = base.F64_neg(r)
	goto a
}
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, X, r, Y, s, b, Z, t, u, aa, ab, n, v, ac, g, c int32
	var o, h, ad, w, ae, af, ag, x, d, p, i, y, z, A, B, C int32
	var D, E, F, G, j, k, H, l, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, q, V, W, e int32
	f = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if r == f {
		s = f
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = Y
d:
	if s != 0 {
		e = f
		goto a
	}
	b = Fn3339(m, 17574384, 256, l1, 16913575)
	a = m.M
	if b == 0 {
		e = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Z == 256 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ab, 16925218)
	a = m.M
	return aa
a:
	return e
e:
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n&32 == 0 {
		goto f
	}
	if n&64 != 0 {
		goto g
	}
	v = 28
h:
	g = b + v
i:
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	j = -1024
l:
	k = l2 + j
	H = 1024
	l = g + j
	I = *(*int32)(unsafe.Add(a, uint32(l+H)))
	if I == 65533 {
		goto m
	}
	J = I
n:
	*(*int32)(unsafe.Add(a, uint32(k+H))) = J
	K = 1028
	L = *(*int32)(unsafe.Add(a, uint32(l+K)))
	if L == 65533 {
		goto o
	}
	N = L
p:
	*(*int32)(unsafe.Add(a, uint32(k+K))) = N
	O = 1032
	P = *(*int32)(unsafe.Add(a, uint32(l+O)))
	if P == 65533 {
		goto q
	}
	Q = P
r:
	*(*int32)(unsafe.Add(a, uint32(k+O))) = Q
	R = 1036
	S = *(*int32)(unsafe.Add(a, uint32(l+R)))
	if S == 65533 {
		goto s
	}
	T = S
t:
	*(*int32)(unsafe.Add(a, uint32(k+R))) = T
	U = j + 16
	if U != 0 {
		j = U
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2+1032))) = 0
	*(*int64)(unsafe.Add(a, uint32(l2+1024))) = 0
	q = 1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		e = q
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		e = q
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = q
	goto a
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b+28)))
	g = ac
	goto i
g:
	v = 20
	goto h
k:
	d = l2
	p = -512
u:
	i = g + p
	y = int32(*(*uint16)(unsafe.Add(a, uint32(i+512))))
	if y == 65533 {
		goto v
	}
	z = y
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i+514))))
	if A == 65533 {
		goto x
	}
	B = A
y:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = B
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i+516))))
	if C == 65533 {
		goto z
	}
	D = C
A:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = D
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i+518))))
	if E == 65533 {
		goto B
	}
	F = E
C:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = F
	G = p + 8
	if G != 0 {
		d = d + 16
		p = G
		goto u
	}
	goto c
j:
	c = l2
	o = -256
D:
	h = g + o
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+256))))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	w = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+257))))
	*(*int32)(unsafe.Add(a, uint32(c+w))) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h+258))))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h+259))))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ag
	x = o + w
	if x != 0 {
		c = c + 16
		o = x
		goto D
	}
	goto c
v:
	z = -1
	goto w
x:
	B = -1
	goto y
z:
	D = -1
	goto A
B:
	F = -1
	goto C
m:
	J = -1
	goto n
o:
	N = -1
	goto p
q:
	Q = -1
	goto r
s:
	T = -1
	goto t
}
func Fn6937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, b int32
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+72)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+64)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+60)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+56)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+52)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	H = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	J = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	b = 0
a:
	return b
}
func Fn6945(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, J, e, j, K, o, L, N, O, P, Q, p, q, R, S, T int32
	var f, r, k, b, s, t, u, U, v, V, W, l, w, x, y, z int32
	var A, g, n, B, C, c, X, h, D, E, F, G, H, I, d int32
	i = l0 + 24
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+52)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	L = *(*int32)(unsafe.Add(a, uint32(e+20)))
	N = Fn6951(m, K, o, i, o+12, L)
	a = m.M
	p = N
i:
	q = 0
	if p < q {
		d = q
		goto a
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if R != 0 {
		goto j
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, T, 16872562)
	a = m.M
	return S
a:
	return d
h:
	O = *(*int32)(unsafe.Add(a, uint32(e+52)))
	P = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Q = Fn6951(m, O, j, i, j+16, P)
	a = m.M
	p = Q
	goto i
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = l0 + 16
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 1
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b
	u = l0 + 32
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	v = U + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	l = *(*int32)(unsafe.Add(a, uint32(W+v<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if g == 0 {
		d = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
n:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
o:
	c = Fn2800(m, g, n)
	a = m.M
	if c == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h = Fn903(m, X, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	if h == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		d = b
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		d = b
		goto a
	}
	Fn2323(m, h)
	a = m.M
	return b
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	d = 0
	goto a
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bn, h, bo, C, o, ag, D, ah, f, bp, E, bq, v, br, ai, aj int32
	var bs, bt, bu, bv, bw, F, bx, ak, p, G, al, by, b, l, bz, bA int32
	var bB, H, bC, bD, bE, I, am, bF, bG, bH, J, bI, bJ, bK, K, L int32
	var an, N, bL, ao, bM, O, ap, aq, ar, as, at, P, q, au, Q, av int32
	var aw, ax, ay, az, R, r, aA, S, aB, aC, aD, aE, aF, T, s, aG int32
	var U, aH, aI, aJ, aK, aL, V, t, aM, d, W, aN, aO, aP, bN, e int32
	var w, aQ, bO, bP, bQ, aR, bR, u, bS, aS, X, x, bT, aT, bU, aU int32
	var Y, y, bV, aV, z, bW, aW, i, Z, aX, A, B, bX, bY, aY, j int32
	var aZ, a0, a1, a2, aa, a3, bZ, a4, b0, g, a5, a6, ab, ac, a7, a8 int32
	var b1, b2, c, a9, n, ba, bb, bc, bd, b3, b4, be, b5, bf, ad, b6 int32
	var b7, ae, bg, bh, af, bi, bj, bk, bl, bm, k int32
	_ = bv
	bn = m.G0
	h = bn - 32
	m.G0 = h
	if l4 == 0 {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	C = bo + l3
k:
	o = 0
	ag = Fn4625(m, l2, l3, o, l4, 19880588, 1, 2, o, o, h+24)
	a = m.M
	if ag == o {
		k = o
		goto c
	}
	D = ag
	ah = C
z:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	if ah == 1 {
		E = 19619644
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = bp
A:
	bq = m.G0
	v = bq - 16
	m.G0 = v
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if br&2 != 0 {
		goto B
	}
	aj = 16893528
C:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[9]))
	bv = Fn4454(m, bu, aj, v)
	a = m.M
	F = bt
D:
	m.G0 = v + 16
	bx = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bx+84)))
	if ak&268435456 == 0 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	G = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if G&32 == 0 {
		goto F
	}
	if G&64 != 0 {
		goto G
	}
	al = 28
H:
	b = f + al
I:
	l = int32(uint32(G)>>2) & 7
	if p < 3 {
		goto J
	}
	switch l + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	H = bB
l:
	if H != 123 {
		goto h
	}
	switch l + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = bE
m:
	am = 1
	if I == 125 {
		d = am
		goto a
	}
	switch l + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	J = bH
n:
	if J != 42 {
		goto h
	}
	switch l + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	K = bK
o:
	if K == 125 {
		d = am
		goto a
	}
h:
	switch l + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	S = b
	aB = p
	aC = 1
U:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	switch aE + -123 {
	case 0:
		s = aD
		goto d
	default:
	case 2:
		goto V
	}
	if aC == 0 {
		s = aD
		goto d
	}
	aF = aE + -42
	if 50 <= uint32(aF) {
		s = 1
		goto d
	}
	T = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aF))%64)))&T != 0 {
		d = T
		goto a
	}
	s = T
d:
	aG = aB + -1
	if aG != 0 {
		S = S + 4
		aB = aG
		aC = s
		goto U
	}
	d = 0
a:
	W = d
p:
	if E != 19619644 {
		goto W
	}
	if W == 0 {
		goto X
	}
W:
	aN = *(*int32)(unsafe.Add(a, uint32(F+40)))
	aO = *(*int32)(unsafe.Add(a, uint32(F+8)))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	bN = m.G0
	e = bN - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if aO == aP {
		goto Y
	}
	if aN != 0 {
		goto Z
	}
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if aQ == 0 {
		goto aa
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if bO != 0 {
		i = 0
		goto b
	}
aa:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, w, bQ, 16896653)
	a = m.M
	i = bP
b:
	m.G0 = e + 16
	k = i
c:
	m.G0 = h + 32
	return k
y:
	if l2 == 0 {
		C = l3
		goto k
	}
	if 2 <= uint32(l3+-1) {
		C = l3
		goto k
	}
	D = l2
	ah = l3
	goto z
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	F = bw
	goto D
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ai != 0 {
		goto ab
	}
	aj = 16899772
	goto C
E:
	L = 1
	if ak&134217728 == 0 {
		d = L
		goto a
	}
	an = f + 16
	N = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if N < 3 {
		goto ac
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bL != 123 {
		goto i
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	if ao == 125 {
		d = L
		goto a
	}
	if ao != 42 {
		goto i
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f+18))))
	if bM == 125 {
		d = L
		goto a
	}
i:
	O = an
	ap = 1
	aq = N
ad:
	ar = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch as + -123 {
	case 0:
		q = ar
		goto e
	default:
	case 2:
		goto ae
	}
	if ap == 0 {
		q = ar
		goto e
	}
	at = as + -42
	if 50 <= uint32(at&255) {
		q = 1
		goto e
	}
	P = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(at)&255)%64)))&P != 0 {
		d = P
		goto a
	}
	q = P
e:
	au = aq + -1
	if au != 0 {
		O = O + 1
		ap = q
		aq = au
		goto ad
	}
	d = 0
	goto a
F:
	by = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b = by
	goto I
G:
	al = 20
	goto H
J:
	if 1 <= p {
		goto h
	}
	W = 0
	goto p
L:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	H = bA
	goto l
K:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	H = bz
	goto l
N:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	I = bD
	goto m
M:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	I = bC
	goto m
P:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	J = bG
	goto n
O:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	J = bF
	goto n
R:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	K = bJ
	goto o
Q:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	K = bI
	goto o
ac:
	if 1 <= N {
		goto i
	}
	W = 0
	goto p
ae:
	q = 1
	goto e
T:
	U = b
	aH = p
	aI = 1
af:
	aJ = 0
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	switch aK + -123 {
	case 0:
		t = aJ
		goto f
	default:
	case 2:
		goto ag
	}
	if aI == 0 {
		t = aJ
		goto f
	}
	aL = aK + -42
	if 50 <= uint32(aL&65535) {
		t = 1
		goto f
	}
	V = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aL)&65535)%64)))&V != 0 {
		d = V
		goto a
	}
	t = V
f:
	aM = aH + -1
	if aM != 0 {
		U = U + 2
		aH = aM
		aI = t
		goto af
	}
	d = 0
	goto a
S:
	Q = b
	av = p
	aw = l
ah:
	ax = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch ay + -123 {
	case 0:
		r = ax
		goto g
	default:
	case 2:
		goto ai
	}
	if aw == 0 {
		r = ax
		goto g
	}
	az = ay + -42
	if 50 <= uint32(az&255) {
		r = 1
		goto g
	}
	R = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(az)&255)%64)))&R != 0 {
		d = R
		goto a
	}
	r = R
g:
	aA = av + -1
	if aA != 0 {
		Q = Q + 1
		av = aA
		aw = r
		goto ah
	}
	d = 0
	goto a
ai:
	r = 1
	goto g
V:
	s = 1
	goto d
ag:
	t = 1
	goto f
X:
	Z = 0
	aX = 0
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	if B == aX {
		goto aj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52]))) = bY + -1
	Fn2386(m, B)
	a = m.M
	j = B
ak:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[19]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = j + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = aa
	a3 = j + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | bZ&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(j+8))) = Z
	a4 = aZ + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = aa
	g = j
al:
	if g == 0 {
		k = Z
		goto c
	}
	a5 = l0 + 20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 0 {
		goto j
	}
	ab = a6
	ac = 0
	a7 = -1
am:
	a8 = a7 + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if b1 <= a8 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b2+ac)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
an:
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ba + 1
ao:
	bb = Fn2344(m, n, f, 2)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto q
	}
	Fn2323(m, n)
	a = m.M
q:
	if bb == 0 {
		goto r
	}
	if bb < 0 {
		goto ap
	}
	if c == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+84)))
	if b4&33554432 == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bf = g + 8
	ad = *(*int32)(unsafe.Add(a, uint32(bf)))
	if b5 <= ad {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b6+ad<<2))) = c
	ae = 0
t:
	if -1 < ae {
		goto r
	}
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto u
	}
	Fn2323(m, c)
	a = m.M
u:
	af = 0
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		k = af
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		k = af
		goto c
	}
	Fn2323(m, g)
	a = m.M
	k = af
	goto c
Z:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aO | aR
	bR = Fn2368(m, w, e+12, aN, e+8)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < bR {
		goto as
	}
	if u&1 != 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto v
	}
	Fn2323(m, u)
	a = m.M
v:
	X = 0
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x&1 != 0 {
		i = X
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		i = X
		goto b
	}
	Fn2323(m, x)
	a = m.M
	i = X
	goto b
as:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	aU = -2
	Y = Fn922(m, w, bU&aU, u&aU, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&1 != 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto w
	}
	Fn2323(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z&1 != 0 {
		i = Y
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		i = Y
		goto b
	}
	Fn2323(m, z)
	a = m.M
	i = Y
	goto b
at:
	g = aX
	goto al
aj:
	aY = Fn4588(m, 19608672)
	a = m.M
	if aY == 0 {
		goto at
	}
	j = aY
	goto ak
j:
	k = g
	goto c
r:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto x
	}
	Fn2323(m, c)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bm != 0 {
		ab = bm
		ac = ac + 4
		a7 = a8
		goto am
	}
	goto j
s:
	Fn4503(m, 16937432, 569)
	a = m.M
	ae = -1
	goto t
ar:
	b7 = Fn1700(m, g, c)
	a = m.M
	ae = b7
	goto t
}
func Fn6974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aR, j, k, J, K, L, f, N, O, P, aS, aT, aU, Q, R, l int32
	var S, T, aV, aW, aX, aY, n, d, o, U, V, v, W, X, Y, Z int32
	var e, aa, ab, i, b, ac, aZ, p, a0, ad, ae, a1, a2, a3, a4, a5 int32
	var af, ag, w, q, ah, a6, a7, a8, ai, c, aj, x, r, y, z, ak int32
	var al, am, A, an, a9, ao, B, C, ba, bb, bc, bd, ap, s, be, bf int32
	var g, bg, aq, ar, D, as, t, at, au, E, av, F, aw, ax, ay, u int32
	var az, bh, aA, bi, G, aB, bj, H, aC, aD, aE, aF, bk, aG, aH, aI int32
	var aJ, aK, aL, I, aM, aN, aO, aP, aQ, h int32
	_, _, _, _ = a4, bd, bg, bj
	aR = m.G0
	j = aR - 16
	m.G0 = j
	if l2 == 0 {
		goto g
	}
	if l3 != 1 {
		goto g
	}
	if l4 == 0 {
		L = l2
		goto r
	}
g:
	k = 0
	J = 1
	K = Fn4625(m, l2, l3, k, l4, 19880676, J, J, k, k, j+12)
	a = m.M
	if K == k {
		h = k
		goto a
	}
	L = K
r:
	f = *(*int32)(unsafe.Add(a, uint32(L)))
	if f != 0 {
		goto s
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if P == N {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if aS != 0 {
		i = N
		goto b
	}
t:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, O, aU, 16896653)
	a = m.M
	b = aT
d:
	if b != 0 {
		goto u
	}
	h = 0
a:
	m.G0 = j + 16
	return h
u:
	ac = 16
	aZ = m.G0
	p = aZ - ac
	m.G0 = p
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if a0&2 != 0 {
		goto v
	}
	ae = 16893528
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	a4 = Fn4454(m, a3, ae, p)
	a = m.M
	af = a2
x:
	m.G0 = p + 16
	ag = 0
	w = ag
	q = ag
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if a7&2 != 0 {
		goto z
	}
	if q < ah {
		ai = b + ac
		goto h
	}
A:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if aM <= 1073741823 {
		goto B
	}
	h = 19619644
	goto a
b:
	b = i
	goto d
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Q == 19608672 {
		goto C
	}
	if Q != 19637168 {
		goto D
	}
C:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	b = f
	goto d
D:
	l = Fn591(m, f)
	a = m.M
	if l != 0 {
		goto E
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	aW = Fn4473(m, T, aV)
	a = m.M
	if aW == S {
		i = S
		goto b
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, T, aY, 16903949)
	a = m.M
	b = aX
	goto d
E:
	n = 0
	d = Fn1692(m, n)
	a = m.M
	if d == n {
		e = n
		goto c
	}
	o = Fn1709(m, d, l)
	a = m.M
	if o != 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		e = n
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	v = 0
	if V == v {
		Y = v
		Z = d
		goto i
	}
	e = v
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		i = e
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		i = e
		goto b
	}
	Fn2323(m, l)
	a = m.M
	i = e
	goto b
i:
	Fn2323(m, Z)
	a = m.M
	e = Y
	goto c
F:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(W <= 1073741823) {
		e = d
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		e = d
		goto c
	}
	Y = d
	Z = o
	goto i
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	af = a5
	goto x
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ad != 0 {
		goto G
	}
	ae = 16899772
	goto w
j:
	Fn2323(m, aP)
	a = m.M
	h = aQ
	goto a
H:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK <= 1073741823 {
		goto I
	}
	h = 0
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(ai+w)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
J:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if x == r {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if y != 0 {
		goto K
	}
	z = x
L:
	if z != r {
		goto M
	}
	C = 1
m:
	if C != 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	bd = Fn4454(m, bc, 17031177, j)
	a = m.M
N:
	goto H
z:
	if ah <= q {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ai = a8
	goto h
l:
	ap = l0 + 20
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	if s == 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ar = be
	D = s
	as = bf
P:
	t = as + 1
	if t <= ar {
		goto n
	}
	at = 3
	if t < 9 {
		goto Q
	}
	au = 6
R:
	E = t>>(uint(at)%32) + t + au
	if 536870911 < uint32(E) {
		goto o
	}
	av = 1
	if uint32(av) < uint32(E) {
		goto S
	}
	F = av
T:
	aw = F << 2
	ax = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if ax == D+16 {
		goto U
	}
	ay = Fn2581(m, ax, aw)
	a = m.M
	if ay != 0 {
		G = ay
		goto e
	}
o:
	bj = Fn4493(m)
	a = m.M
	H = -1
p:
	if H < 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aE = aD + 4
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF + 1
	bk = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(bk+aF<<2))) = c
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto q
	}
	Fn2323(m, c)
	a = m.M
q:
	w = w + 4
	q = q + 1
	goto y
f:
	C = B
	goto m
K:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if am < 1 {
		B = al
		goto f
	}
	A = y + 16
	an = am
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a9 == r {
		goto X
	}
	ao = an + -1
	if ao == 0 {
		B = al
		goto f
	}
	A = A + 4
	an = ao
	goto W
Y:
	B = base.B2i32(r == 19638760)
	goto f
M:
	ak = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if ak != 0 {
		z = ak
		goto L
	}
	goto Y
X:
	C = 1
	goto m
O:
	g = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap))) = g
	if g == 0 {
		bg = Fn4493(m)
		a = m.M
		H = -1
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+12))) = g + 16
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aq
	ar = aq
	D = g
	as = 0
	goto P
n:
	H = 0
	goto p
Q:
	au = at
	goto R
S:
	F = E
	goto T
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = G
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = F
	goto n
U:
	u = Fn2579(m, aw)
	a = m.M
	if u == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = bh << 2
	if aA == 0 {
		G = u
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(az+12)))
	base.MemoryCopy(m, u, bi, aA)
	G = u
	goto e
I:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	I = 0
	if aL == I {
		aP = c
		aQ = I
		goto j
	}
	h = I
	goto a
B:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = 19619644
	if aN != 0 {
		h = aO
		goto a
	}
	aP = b
	aQ = aO
	goto j
}
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, e, L, N, O, l, n, P, g, o, Q, R, h, S, b, p int32
	var q, f, r, s, T, t, u, v, w, x, y, z, k, U, c, j int32
	var V, W, X, d, A, B, Y, C, D, E, F, G, H, Z, aa, I int32
	var J, i int32
	K = m.G0
	e = K - 32
	m.G0 = e
	if l4 != 0 {
		l = l4
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	N = *(*int32)(unsafe.Add(a, uint32(L+20)))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = O
i:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	n = e + 16
	P = m.G0
	g = P - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	o = g + 12
	Fn3245(m, o)
	a = m.M
	Q = Fn3325(m, o, 16915726, n)
	a = m.M
	if -1 < Q {
		goto j
	}
	Fn3249(m, g+12)
	a = m.M
	h = 0
k:
	m.G0 = g + 48
	if h == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn903(m, S, h)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	if b == 0 {
		goto a
	}
	f = Fn1784(m, l1)
	a = m.M
	if f != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		i = b
		goto b
	}
a:
	m.G0 = e + 32
	return
j:
	R = Fn3264(m, g+12)
	a = m.M
	h = R
	goto k
b:
	Fn2323(m, i)
	a = m.M
	goto a
l:
	T = Fn2354(m, b, 16911565, f)
	a = m.M
	if T != -1 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w == 0 {
		i = f
		goto b
	}
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	z = 17009979
	k = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	j = Fn5126(m, z, k)
	a = m.M
	if j < k {
		d = k
		goto c
	}
	if j != 0 {
		goto n
	}
	d = 19619644
c:
	m.G0 = c + 16
	if d != 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		i = b
		goto b
	}
	goto a
o:
	Y = Fn2354(m, b, 16854975, d)
	a = m.M
	if Y != -1 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F == 0 {
		i = d
		goto b
	}
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	if j == 1 {
		W = Fn5127(m, c+8, c+4)
		a = m.M
		d = W
		goto c
	}
	X = Fn5128(m, c+8, c+4, 0, j)
	a = m.M
	d = X
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, aa, Z, b)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto a
	}
	i = b
	goto b
}
func Fn7044(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, f, q, K, L, N, b, r, c, s, j, t, u, v, d, w int32
	var k, x, y, e, z, l, A, n, B, C, O, D, o, E, P, Q int32
	var p, R, S, T, U, g, h, V, F, G, H, W, i int32
	var I int64
	_, _ = L, S
	J = m.G0
	f = J - 256
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19619052 {
		goto c
	}
	K = Fn2866(m, q, 19619052)
	a = m.M
	if K != 0 {
		goto c
	}
	L = Fn4492(m)
	a = m.M
	b = 0
f:
	r = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = Fn2580(m, r, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	s = -1
	if c == 0 {
		i = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17709200
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 16822337
	*(*int32)(unsafe.Add(a, uint32(c+32))) = j
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 17824736
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 16849970
	*(*int32)(unsafe.Add(a, uint32(c+20))) = j
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 17764064
	t = 12
	*(*int32)(unsafe.Add(a, uint32(c+t))) = 16849987
	u = b + 4
	v = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	d = Fn2580(m, v, 40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+t))) = d
	if d == j {
		i = s
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3079
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 3080
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3081
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = 16822337
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	if k < 1 {
		goto d
	}
	x = k & 7
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(k) < 8 {
		A = 0
		goto g
	}
	e = y
	z = 0
h:
	*(*int32)(unsafe.Add(a, uint32(e+316))) = b
	*(*int32)(unsafe.Add(a, uint32(e+276))) = b
	*(*int32)(unsafe.Add(a, uint32(e+236))) = b
	*(*int32)(unsafe.Add(a, uint32(e+196))) = b
	*(*int32)(unsafe.Add(a, uint32(e+156))) = b
	*(*int32)(unsafe.Add(a, uint32(e+116))) = b
	*(*int32)(unsafe.Add(a, uint32(e+76))) = b
	*(*int32)(unsafe.Add(a, uint32(e+36))) = b
	l = z + 8
	if k&2147483640 != l {
		e = e + 320
		z = l
		goto h
	}
	if x == 0 {
		goto d
	}
	A = l
g:
	n = A*40 + y + 36
	B = x
i:
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	C = B + -1
	if C != 0 {
		n = n + 40
		B = C
		goto i
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1 <= O {
		goto j
	}
	i = 0
a:
	m.G0 = f + 256
	return i
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = N
	goto f
j:
	D = 0
	o = D
	E = D
k:
	P = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryFill(m, f, int32(0), int32(256))
	Q = 24432
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(f))) = 1634557791
	p = P + o
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = Fn9535(m, f|6, R)
	a = m.M
	if p != 0 {
		goto l
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, U, 16840984)
	a = m.M
	h = T
e:
	V = Fn5134(m, l0, f, h)
	a = m.M
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	if V <= -1 {
		i = -1
		goto a
	}
	H = E + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if H < W {
		o = o + 12
		E = H
		goto k
	}
	i = 0
	goto a
l:
	g = Fn4588(m, 19576388)
	a = m.M
	if g == 0 {
		h = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 16850347
	*(*int32)(unsafe.Add(a, uint32(g+8))) = p
	h = g
	goto e
}
func Fn7098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var au, s, t, b, av, aw, Q, ax, ay, e, u, az, aA, v, R, o int32
	var aB, aC, S, aD, aE, f, w, aF, aG, x, T, p, aH, aI, U, aJ int32
	var aK, g, y, aL, aM, z, V, q, aN, aO, W, aP, aQ, h, A, aR int32
	var aS, B, X, c, C, Y, Z, aT, i, aU, aV, aa, aW, aX, j, D int32
	var aY, aZ, E, ab, F, G, ac, ad, H, I, a0, J, ae, af, K, ag int32
	var a1, ah, k, a2, a3, ai, a4, a5, l, L, a6, a7, N, aj, ak, al int32
	var am, r, a8, a9, an, ba, bb, n, O, bc, bd, P, ao, ap, aq, be int32
	var ar, as, at, d int32
	if !(1 <= l3) {
		return 0
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = l3
	t = au
t:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 128 < uint32(b) {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(av) < uint32(b) {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aw-Q {
		e = Q
		goto f
	}
v:
	ax = Fn3247(m, l4, 1, b)
	a = m.M
	if 0 <= ax {
		goto w
	}
	R = -1
x:
	if R < 0 {
		goto b
	}
d:
	ap = 1
	aq = -1
y:
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = be + ap
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	as = 0
	at = s + aq
	if as < at {
		s = at
		t = ar
		goto t
	}
	d = as
a:
	return d
e:
	ap = 2
	aq = -2
	goto y
b:
	d = -4
	goto a
u:
	if 63 < uint32((b+96)&255) {
		goto z
	}
	if b != 160 {
		goto A
	}
	o = 63728
	aB = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aB) < uint32(o) {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	S = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aC-S {
		f = S
		goto g
	}
B:
	aD = Fn3247(m, l4, 1, o)
	a = m.M
	if 0 <= aD {
		goto C
	}
	T = -1
D:
	if 0 <= T {
		goto d
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	az = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch az + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u+e<<2))) = b
	v = e
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = v + 1
	R = 0
	goto x
w:
	ay = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = ay
	goto f
F:
	*(*uint16)(unsafe.Add(a, uint32(u+e<<1))) = uint16(b)
	v = e
	goto h
E:
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(b)
	aA = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	v = aA
	goto h
z:
	if uint32(b) < 253 {
		goto G
	}
	q = b + 63476
	aN = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aN) < uint32(q) {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aO-W {
		h = W
		goto i
	}
H:
	aP = Fn3247(m, l4, 1, q)
	a = m.M
	if 0 <= aP {
		goto I
	}
	X = -1
J:
	if 0 <= X {
		goto d
	}
	goto b
A:
	p = b + 65216
	aH = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aH) < uint32(p) {
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aI-U {
		g = U
		goto j
	}
K:
	aJ = Fn3247(m, l4, 1, p)
	a = m.M
	if 0 <= aJ {
		goto L
	}
	V = -1
M:
	if 0 <= V {
		goto d
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aF + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(w+f<<2))) = o
	x = f
k:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = x + 1
	T = 0
	goto D
C:
	aE = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	f = aE
	goto g
O:
	*(*uint16)(unsafe.Add(a, uint32(w+f<<1))) = uint16(o)
	x = f
	goto k
N:
	*(*uint8)(unsafe.Add(a, uint32(w+f))) = uint8(o)
	aG = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	x = aG
	goto k
j:
	y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aL + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(y+g<<2))) = p
	z = g
l:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = z + 1
	V = 0
	goto M
L:
	aK = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = aK
	goto j
Q:
	*(*uint16)(unsafe.Add(a, uint32(y+g<<1))) = uint16(p)
	z = g
	goto l
P:
	*(*uint8)(unsafe.Add(a, uint32(y+g))) = uint8(p)
	aM = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	z = aM
	goto l
G:
	if s != 1 {
		goto R
	}
	return -2
i:
	A = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aR + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(A+h<<2))) = q
	B = h
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = B + 1
	X = 0
	goto J
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = aQ
	goto i
T:
	*(*uint16)(unsafe.Add(a, uint32(A+h<<1))) = uint16(q)
	B = h
	goto m
S:
	*(*uint8)(unsafe.Add(a, uint32(A+h))) = uint8(q)
	aS = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	B = aS
	goto m
R:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	C = b << 3
	Y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	if Y == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[116]))))
	if uint32(c) < uint32(Z) {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[117]))))
	if uint32(aT) < uint32(c) {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(Y+(c-Z)<<1))))
	if i == 65534 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aU) < uint32(i) {
		goto U
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aV-aa {
		j = aa
		goto n
	}
U:
	aW = Fn3247(m, l4, 1, i)
	a = m.M
	if 0 <= aW {
		goto V
	}
	ab = -1
W:
	if ab < 0 {
		goto b
	}
	goto e
c:
	if uint32(b) < 160 {
		goto X
	}
	if 10 < uint32((b+32)&255) {
		goto Y
	}
X:
	F = 1
	if uint32(c) < 64 {
		d = F
		goto a
	}
	if uint32(c+-253) < 3 {
		d = F
		goto a
	}
	if c == 127 {
		d = F
		goto a
	}
	G = 1
	if uint32(b) < 224 {
		goto Z
	}
	ac = 63
aa:
	if base.I32_extend8_s(c) < 0 {
		goto ab
	}
	ad = -64
ac:
	H = ad + c
	I = 255
	a0 = base.B2i32(93 < uint32(H&I))
	J = ((ac+b)<<1 | a0 + 33) & I << 3
	ae = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[118])))
	if ae == 0 {
		d = G
		goto a
	}
	if 93 < uint32(H&I) {
		goto ad
	}
	af = 33
ae:
	K = (af + H) & 255
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[119]))))
	if uint32(K) < uint32(ag) {
		d = G
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[120]))))
	if uint32(a1) < uint32(K) {
		d = G
		goto a
	}
	ah = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(ae+(K-ag)<<(uint(ah)%32)))))
	if k == 65534 {
		d = ah
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a2) < uint32(k) {
		goto af
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ai = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a3-ai {
		l = ai
		goto o
	}
af:
	a4 = Fn3247(m, l4, 1, k)
	a = m.M
	if 0 <= a4 {
		goto ag
	}
	aj = -1
ah:
	if 0 <= aj {
		goto e
	}
	goto b
n:
	D = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aY + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+j<<2))) = i
	E = j
p:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = E + 1
	ab = 0
	goto W
V:
	aX = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = aX
	goto n
aj:
	*(*uint16)(unsafe.Add(a, uint32(D+j<<1))) = uint16(i)
	E = j
	goto p
ai:
	*(*uint8)(unsafe.Add(a, uint32(D+j))) = uint8(i)
	aZ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	E = aZ
	goto p
Y:
	ak = 1
	if 9 < uint32((b+16)&255) {
		d = ak
		goto a
	}
	al = base.I32_extend8_s(c)
	if al < -3 {
		goto ak
	}
	if 62 < uint32((c+-64)&255) {
		d = ak
		goto a
	}
ak:
	if al < 0 {
		goto al
	}
	am = -64
am:
	r = b*188 + c + am + 12224
	a8 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a8) < uint32(r) {
		goto an
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	an = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a9-an {
		n = an
		goto q
	}
an:
	ba = Fn3247(m, l4, 1, r)
	a = m.M
	if 0 <= ba {
		goto ao
	}
	ao = -1
ap:
	if 0 <= ao {
		goto e
	}
	goto b
Z:
	ac = 127
	goto aa
ab:
	ad = -65
	goto ac
ad:
	af = -61
	goto ae
o:
	L = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch a6 + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(L+l<<2))) = k
	N = l
r:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = N + 1
	aj = 0
	goto ah
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	l = a5
	goto o
ar:
	*(*uint16)(unsafe.Add(a, uint32(L+l<<1))) = uint16(k)
	N = l
	goto r
aq:
	*(*uint8)(unsafe.Add(a, uint32(L+l))) = uint8(k)
	a7 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	N = a7
	goto r
al:
	am = -65
	goto am
q:
	O = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bc + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(O+n<<2))) = r
	P = n
s:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = P + 1
	ao = 0
	goto ap
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bb
	goto q
at:
	*(*uint16)(unsafe.Add(a, uint32(O+n<<1))) = uint16(r)
	P = n
	goto s
as:
	*(*uint8)(unsafe.Add(a, uint32(O+n))) = uint8(r)
	bd = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	P = bd
	goto s
}
func Fn7117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var o, f, g, I, J, K, b, L, h, i, p, q, r, s, N, O int32
	var P, t, Q, R, u, v, w, S, T, j, x, k, y, U, e, d int32
	var z, A, B, V, C, D, l, W, X, E, F, Y, G, H, Z, n int32
	var aa, c int32
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= o {
		goto b
	}
	f = l7
	g = o
f:
	switch l2 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3+g<<2)))
	b = K
c:
	if 127 < uint32(b) {
		goto i
	}
	if 1 <= f {
		goto j
	}
	return -1
a:
	return c
b:
	c = 0
	goto a
h:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l3+g<<1))))
	b = J
	goto c
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g))))
	b = I
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aa + H
	if n < l5 {
		f = f + G
		g = n
		goto f
	}
	goto b
i:
	h = 1
	if 65535 < uint32(b) {
		c = h
		goto a
	}
	if 2 <= f {
		goto k
	}
	return -1
j:
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(b)
	G = -1
	H = 1
	goto d
k:
	i = b + -44032
	if 11171 < uint32(i) {
		goto l
	}
	p = 65535
	q = i & p
	r = 28
	s = base.I32_div_u_s(q, r)
	N = int32(*(*uint8)(unsafe.Add(a, uint32((i-s*r)&p)+uint32(_consts[121]))))
	O = base.I32_rem_u_s(s, int32(21))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[122]))))
	t = P << 5
	Q = base.I32_div_u_s(q, int32(588))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[123]))))
	v = int32(uint32(t|R<<10)>>8) | -128
	w = N | t
m:
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(v)
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(w)
n:
	G = -2
	H = 2
	goto d
o:
	j = int32(uint32(b)>>5) & 134217720
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	if x == 0 {
		c = h
		goto a
	}
	k = b & 255
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[125]))))
	if uint32(k) < uint32(y) {
		c = h
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[126]))))
	if uint32(U) < uint32(k) {
		c = h
		goto a
	}
	e = 1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(x+(k-y)<<(uint(e)%32)))))
	if d == 65535 {
		c = e
		goto a
	}
	if uint32((d+-8448)&65535) < 3072 {
		goto p
	}
	if 13311 < uint32((d+-18944)&65535) {
		c = e
		goto a
	}
	z = d & 255
	if 32 < uint32(z) {
		B = z
		goto e
	}
	c = e
	goto a
l:
	if 50 < uint32(b+-12593) {
		goto o
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[127]))))
	v = int32(uint32(u) >> 8)
	w = u
	goto m
e:
	if 126 < uint32(B) {
		c = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	if uint32(d) < 18944 {
		goto q
	}
	C = 374
r:
	D = C + int32(uint32(d)>>8)
	l = 1
	W = int32(uint32(D) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	E = d + (0-D&l)&94 + 223
	if uint32(E&254) < 78 {
		goto s
	}
	F = 67
t:
	Y = F + E
	*(*uint8)(unsafe.Add(a, uint32(X+l))) = uint8(Y)
	goto n
p:
	A = d & 255
	if uint32(A) < 33 {
		c = e
		goto a
	}
	B = A
	goto e
q:
	C = 401
	goto r
s:
	F = 49
	goto t
}
func Fn7206(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = -1
	if uint32(l0) < 13312 {
		b = c
		goto b
	}
	if uint32(l0) <= 19903 {
		goto c
	}
	if uint32(l0) < 19968 {
		b = c
		goto b
	}
	if 40960 <= uint32(l0) {
		goto d
	}
	a = 18519196
a:
	d = *(*int32)(unsafe.Add(e, uint32(a+8)))
	b = d
b:
	return b
c:
	a = 18519184
	goto a
d:
	if uint32(l0) < 44032 {
		b = c
		goto b
	}
	if !(55204 <= uint32(l0)) {
		a = 18519208
		goto a
	}
	if uint32(l0) < 63744 {
		b = c
		goto b
	}
	if !(64110 <= uint32(l0)) {
		a = 18519220
		goto a
	}
	if uint32(l0) < 64112 {
		b = c
		goto b
	}
	if !(64218 <= uint32(l0)) {
		a = 18519232
		goto a
	}
	if uint32(l0) < 78944 {
		b = c
		goto b
	}
	if !(82939 <= uint32(l0)) {
		a = 18519244
		goto a
	}
	if uint32(l0) < 94208 {
		b = c
		goto b
	}
	if !(100352 <= uint32(l0)) {
		a = 18519256
		goto a
	}
	if uint32(l0) < 101120 {
		b = c
		goto b
	}
	if !(101590 <= uint32(l0)) {
		a = 18519268
		goto a
	}
	if uint32(l0) < 101631 {
		b = c
		goto b
	}
	if l0 == 101631 {
		a = 18519280
		goto a
	}
	if !(101663 <= uint32(l0)) {
		a = 18519292
		goto a
	}
	if uint32(l0) < 110960 {
		b = c
		goto b
	}
	if !(111356 <= uint32(l0)) {
		a = 18519304
		goto a
	}
	if uint32(l0) < 131072 {
		b = c
		goto b
	}
	if !(173792 <= uint32(l0)) {
		a = 18519316
		goto a
	}
	if uint32(l0) < 173824 {
		b = c
		goto b
	}
	if !(177984 <= uint32(l0)) {
		a = 18519328
		goto a
	}
	if !(178206 <= uint32(l0)) {
		a = 18519340
		goto a
	}
	if uint32(l0) < 178208 {
		b = c
		goto b
	}
	if !(183982 <= uint32(l0)) {
		a = 18519352
		goto a
	}
	if uint32(l0) < 183984 {
		b = c
		goto b
	}
	if !(191457 <= uint32(l0)) {
		a = 18519364
		goto a
	}
	if uint32(l0) < 191472 {
		b = c
		goto b
	}
	if !(192094 <= uint32(l0)) {
		a = 18519376
		goto a
	}
	if uint32(l0) < 194560 {
		b = c
		goto b
	}
	if !(195102 <= uint32(l0)) {
		a = 18519388
		goto a
	}
	if uint32(l0) < 196608 {
		b = c
		goto b
	}
	if !(201547 <= uint32(l0)) {
		a = 18519400
		goto a
	}
	if uint32(l0) < 201552 {
		b = c
		goto b
	}
	if !(205744 <= uint32(l0)) {
		a = 18519412
		goto a
	}
	if 210041 < uint32(l0) {
		b = c
		goto b
	}
	a = 18519424
	goto a
}
func Fn7402(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, i, d, A, u, ai, e, aj, ak, al, am, an, ao, ap, aq, B int32
	var ar, as, at, au, av, g, aw, ax, C, v, D, E, ay, F, h, w int32
	var az, G, H, j, I, J, k, K, L, N, aA, l, aB, aC, aD, n int32
	var O, aE, P, aF, Q, aG, R, c, f, x, S, T, aH, aI, aJ, o int32
	var U, aK, aL, V, y, W, X, Y, aM, Z, z, aa, p, aN, q, r int32
	var ab, ac, s, ad, aO, ae, t, af, ag, b int32
	_, _, _ = an, au, aw
	ah = m.G0
	i = ah - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto k
	}
	if d != 19619644 {
		goto l
	}
k:
	A = -1
	u = 19721924
	ai = m.G0
	e = ai - 32
	m.G0 = e
	aj = *(*int32)(unsafe.Add(a, _consts[105]))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	an = Fn4454(m, am, 17030080, e)
	a = m.M
	g = al
f:
	m.G0 = e + 32
	if g == 0 {
		b = A
		goto a
	}
	if g != 19619644 {
		c = g
		goto c
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn4467(m, ax, 16895364)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[128]))
	if 1073741823 < C {
		b = A
		goto a
	}
	v = -1
	D = C + v
	*(*int32)(unsafe.Add(a, _consts[128])) = D
	if D != 0 {
		b = v
		goto a
	}
	Fn2323(m, 19619644)
	a = m.M
	b = v
a:
	m.G0 = i + 16
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	f = Fn920(m, 19711984, i+12, -2147483647, 0)
	a = m.M
	if f != 0 {
		goto n
	}
	x = -1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		b = x
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		b = x
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = x
	goto a
l:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if ay&1 == 0 {
		goto o
	}
	if E != 19571784 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	h = Fn3310(m, 16836346)
	a = m.M
	if h != 0 {
		goto p
	}
	N = -1
q:
	if N == 0 {
		goto g
	}
	b = -1
	goto a
m:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	B = *(*int32)(unsafe.Add(a, uint32(aq+3840)))
	if B == 0 {
		ar = *(*int32)(unsafe.Add(a, _consts[63]))
		Fn4467(m, ar, 16899179)
		a = m.M
		g = ao
		goto f
	}
	as = Fn1954(m, B, u, e+28)
	a = m.M
	if as != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	at = *(*int32)(unsafe.Add(a, _consts[63]))
	au = Fn4454(m, at, 16946412, e+16)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g = av
	goto f
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
	c = d
	goto c
g:
	aA = m.G0
	l = aA - 16
	m.G0 = l
	aB = Fn1789(m, d, l+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aC == 0 {
		n = aB
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aD, 16788227)
	a = m.M
	n = -1
s:
	m.G0 = l + 16
	if n != -1 {
		goto t
	}
	O = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if P == O {
		Q = O
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aF
u:
	if Q == 0 {
		goto h
	}
	b = -1
	goto a
p:
	w = 0
	az = *(*int32)(unsafe.Add(a, _consts[17]))
	if F != 0 {
		goto v
	}
	G = az
w:
	H = 0
	j = Fn3700(m, h, G, 1, H, H)
	a = m.M
	if j != 0 {
		goto x
	}
	k = -1
d:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	N = k
	goto q
x:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		k = w
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		k = w
		goto d
	}
	Fn2323(m, j)
	a = m.M
	k = w
	goto d
v:
	G = F
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = n
	goto a
h:
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aG, 16836265)
	a = m.M
	b = -1
	goto a
t:
	if -1 < n {
		goto y
	}
	goto h
n:
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&1 == 0 {
		y = -1
		goto z
	}
	aJ = m.G0
	o = aJ - 16
	m.G0 = o
	U = Fn1789(m, f, o+12)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aK == 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aL, 16876685)
	a = m.M
A:
	m.G0 = o + 16
	if uint32(U) < 2147483647 {
		goto B
	}
	V = -1
C:
	y = V
z:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto j
	}
	Fn2323(m, f)
	a = m.M
j:
	Y = -1
	if y != Y {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn4467(m, aM, 16836301)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		b = Y
		goto a
	}
	z = -1
	aa = Z + z
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		b = z
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = z
	goto a
B:
	V = U
	goto C
D:
	p = 0
	aN = m.G0
	q = aN - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	r = Fn920(m, 19712252, q+12, -2147483647, p)
	a = m.M
	if r != 0 {
		goto E
	}
	s = -1
e:
	m.G0 = q + 16
	if -1 < s {
		goto b
	}
	ad = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = aO + 88
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if t == ad {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto b
	}
	Fn2323(m, t)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	b = y
	goto a
E:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		s = p
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		s = p
		goto e
	}
	Fn2323(m, r)
	a = m.M
	s = p
	goto e
}
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, d, al, v, e, H, l, n, w, I, f, J, K, L, N, x int32
	var y, am, c, an, ao, ap, o, aq, O, P, Q, R, ar, z, A, S int32
	var as, p, T, U, at, V, q, W, X, B, au, Y, av, Z, g, h int32
	var i, aa, C, r, D, aw, ax, s, ab, ac, ay, E, j, az, t, ad int32
	var ae, u, af, ag, ah, k, F, ai, aA, aB, aC, aD, aE, aF, G, aj int32
	var b int32
	ak = m.G0
	d = ak - 16
	m.G0 = d
	if l3 == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	v = al + l2
e:
	e = 0
	H = Fn4625(m, l1, l2, e, l3, 19889960, e, 2, e, e, d)
	a = m.M
	if H == e {
		b = e
		goto a
	}
	l = H
	n = v
m:
	w = 100
	I = 1
	if n != 0 {
		goto n
	}
	g = I
	h = 0
	i = w
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aa = 0
	C = Fn7402(m, d+12)
	a = m.M
	if C < aa {
		b = aa
		goto a
	}
	r = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if D != 0 {
		goto o
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn4467(m, ax, 16890651)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == aw {
		b = r
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		b = r
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		b = r
		goto a
	}
	Fn2323(m, s)
	a = m.M
	b = r
a:
	m.G0 = d + 16
	return b
l:
	if l1 == 0 {
		v = l2
		goto e
	}
	if 3 <= uint32(l2) {
		v = l2
		goto e
	}
	l = l1
	n = l2
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		K = n
		goto p
	}
	J = n + -1
	if J == 0 {
		g = I
		h = f
		i = w
		goto b
	}
	K = J
p:
	L = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if L != 0 {
		goto q
	}
	y = 1
r:
	am = *(*int32)(unsafe.Add(a, uint32(l+8)))
	c = Fn509(m, am)
	a = m.M
	if c == 0 {
		goto s
	}
	if c != 0 {
		goto t
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	V = -1
u:
	q = V
g:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	if q != -1 {
		g = y
		h = f
		i = q
		goto b
	}
s:
	B = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if Y == B {
		Z = B
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = av
v:
	if Z != 0 {
		b = B
		goto a
	}
	g = y
	h = f
	i = -1
	goto b
q:
	N = 0
	x = Fn2345(m, L)
	a = m.M
	if x < N {
		b = N
		goto a
	}
	if K == 1 {
		g = x
		h = f
		i = w
		goto b
	}
	y = x
	goto r
t:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&1 == 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, ap, 16928100)
		a = m.M
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(o)) {
		aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
		q = aq * (1 - o&3)
		goto g
	}
	O = 3
	P = int32(uint32(o) >> (uint(O) % 32))
	Q = o & O
	R = P<<2 + c
	ar = *(*int32)(unsafe.Add(a, uint32(R+8)))
	z = ar
	A = R + 4
	S = P + -1
w:
	if 3 < uint32(z) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	p = as | z<<30
	T = S + -1
	if 0 < T {
		z = p
		A = A + -4
		S = T
		goto w
	}
	if p < 0 {
		goto x
	}
	q = p * (1 - Q)
	goto g
c:
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, at, 16800745)
	a = m.M
	goto f
x:
	if uint32(Q) < 2 {
		goto c
	}
	U = -2147483648
	if p == U {
		V = U
		goto u
	}
	goto c
o:
	if g == 0 {
		goto y
	}
	ay = Fn5742(m, C, 0, D, i)
	a = m.M
	E = ay
z:
	if E == 0 {
		goto A
	}
	j = 0
	az = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn4467(m, az, E)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == j {
		b = j
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		b = j
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		b = j
		goto a
	}
	Fn2323(m, t)
	a = m.M
	b = j
	goto a
y:
	Fn5741(m, C, D, 1)
	a = m.M
	E = 0
	goto z
A:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	Fn2323(m, u)
	a = m.M
d:
	ah = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	F = k + 12
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if ai&16 == ah {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aA & -17
	Fn4587(m, k)
	a = m.M
B:
	if ai&8 == 0 {
		goto i
	}
	aB = Fn4669(m, k)
	a = m.M
	if 0 <= aB {
		goto i
	}
	G = -1
j:
	if G != 0 {
		goto C
	}
	aj = 19619644
D:
	b = aj
	goto a
i:
	aC = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aD = Fn5362(m)
	a = m.M
	if aD == 0 {
		goto k
	}
	aE = Fn5336(m)
	a = m.M
	if aC != aE {
		goto k
	}
	aF = Fn7546(m, k)
	a = m.M
	if !(0 <= aF) {
		G = -1
		goto j
	}
k:
	G = 0
	goto j
C:
	aj = ah
	goto D
}
func Fn7450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, R, b, S, s, T, U, e, t, u, l, n, V, W, f, X int32
	var v, Y, w, Z, aa, ab, x, y, z, ac, ad, i, ae, af, ag, ah int32
	var g, ai, A, B, C, aj, ak, al, am, h, an, d, D, E, F, ao int32
	var ap, G, o, aq, ar, p, as, at, q, H, I, au, av, J, K, L int32
	var aw, ax, c, ay, j, N, O, k, P, Q int32
	var az, aA, aB, aC, aD, aE, aF int64
	_, _ = ac, ax
	r = 0
	R = m.G0
	b = R - 96
	m.G0 = b
	if l3 == r {
		s = r
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = S
h:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	az = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -2
	if l1 == T {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l3 == 0 {
		l = l1
		goto i
	}
f:
	e = 0
	t = 1
	u = Fn4625(m, l1, l2, e, l3, 19892332, t, t, e, e, b+88)
	a = m.M
	if u == e {
		c = e
		goto a
	}
	l = u
i:
	n = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = Fn7433(m, V, b+24)
	a = m.M
	if W == n {
		c = n
		goto a
	}
	if s+l2 == 1 {
		d = -2
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 19619644 {
		d = -2
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if v != 0 {
		goto j
	}
	w = 0
k:
	if w != 0 {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	y = Fn9547(m, x, 46)
	a = m.M
	if y != 0 {
		goto m
	}
	z = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ac = Fn4454(m, aa, 16826114, b+16)
	a = m.M
	c = Z
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2582(m, ay)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	m.G0 = b + 96
	return c
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if d == -2 {
		goto o
	}
	E = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = 0
	ap = m.G0
	G = 16
	o = ap - G
	m.G0 = o
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	ar = Fn5582(m, aq, 16840300, 16873797, b)
	a = m.M
	m.G0 = o + G
	if ar < 0 {
		c = ao
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, p)
	a = m.M
	if d == -2 {
		goto q
	}
	as = Fn9256(m, d, F)
	a = m.M
	K = as
r:
	if p != 0 {
		goto s
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ae != 19571784 {
		goto t
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	ah = Fn3702(m, ag, 16836346, 1)
	a = m.M
	if ah != 0 {
		h = af
		goto b
	}
t:
	g = Fn509(m, f)
	a = m.M
	if g != 0 {
		goto u
	}
	h = 0
b:
	m.G0 = i + 16
	if h == 0 {
		c = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = an
	goto c
j:
	Y = *(*int32)(unsafe.Add(a, uint32(v+132)))
	w = base.B2i32(Y != 0)
	goto k
m:
	z = y + 1
	goto n
u:
	ai = Fn1789(m, g, i+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if !(C < 1) {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ak, 16866506)
		a = m.M
		h = aj
		goto b
	}
	if !(-1 < C) {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, am, 16866737)
		a = m.M
		h = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	h = 1
	goto b
o:
	E = -1
	goto p
q:
	at = m.G0
	q = at - 16
	m.G0 = q
	H = Fn9258(m, F, q+12, 19949976, 19949980, 1)
	a = m.M
	I = -1
	if H != I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 44
	J = I
w:
	m.G0 = q + 16
	K = J
	goto r
v:
	au = *(*int32)(unsafe.Add(a, _consts[137]))
	av = Fn9246(m, H, au)
	a = m.M
	J = av
	goto w
x:
	if K != 0 {
		goto y
	}
	c = 19619644
	goto a
s:
	Fn5299(m, p)
	a = m.M
	goto x
y:
	L = 0
	aw = *(*int32)(unsafe.Add(a, _consts[106]))
	ax = Fn4495(m, aw, D, L)
	a = m.M
	c = L
	goto a
}
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, R, b, S, s, T, U, e, t, u, l, n, V, W, f, X int32
	var v, Y, w, Z, aa, ab, x, y, z, ac, ad, i, ae, af, ag, ah int32
	var g, ai, A, B, C, aj, ak, al, am, h, an, d, D, E, ao, ap int32
	var F, o, aq, ar, p, G, as, at, q, H, I, au, av, J, K, L int32
	var aw, ax, c, ay, j, N, O, k, P, Q int32
	var az, aA, aB, aC, aD, aE, aF int64
	_, _ = ac, ax
	r = 0
	R = m.G0
	b = R - 96
	m.G0 = b
	if l3 == r {
		s = r
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = S
h:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	az = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -2
	if l1 == T {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l3 == 0 {
		l = l1
		goto i
	}
f:
	e = 0
	t = 1
	u = Fn4625(m, l1, l2, e, l3, 19892492, t, t, e, e, b+88)
	a = m.M
	if u == e {
		c = e
		goto a
	}
	l = u
i:
	n = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = Fn7433(m, V, b+24)
	a = m.M
	if W == n {
		c = n
		goto a
	}
	if s+l2 == 1 {
		d = -2
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 19619644 {
		d = -2
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if v != 0 {
		goto j
	}
	w = 0
k:
	if w != 0 {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	y = Fn9547(m, x, 46)
	a = m.M
	if y != 0 {
		goto m
	}
	z = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ac = Fn4454(m, aa, 16826114, b+16)
	a = m.M
	c = Z
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2582(m, ay)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	m.G0 = b + 96
	return c
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if d == -2 {
		goto o
	}
	E = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	ao = 0
	ap = m.G0
	F = 16
	o = ap - F
	m.G0 = o
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	ar = Fn5582(m, aq, 16884199, 16873797, b)
	a = m.M
	m.G0 = o + F
	if ar < 0 {
		c = ao
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, p)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == -2 {
		goto q
	}
	as = Fn9255(m, d, G)
	a = m.M
	K = as
r:
	if p != 0 {
		goto s
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ae != 19571784 {
		goto t
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	ah = Fn3702(m, ag, 16836346, 1)
	a = m.M
	if ah != 0 {
		h = af
		goto b
	}
t:
	g = Fn509(m, f)
	a = m.M
	if g != 0 {
		goto u
	}
	h = 0
b:
	m.G0 = i + 16
	if h == 0 {
		c = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = an
	goto c
j:
	Y = *(*int32)(unsafe.Add(a, uint32(v+132)))
	w = base.B2i32(Y != 0)
	goto k
m:
	z = y + 1
	goto n
u:
	ai = Fn1789(m, g, i+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if !(C < 1) {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ak, 16866506)
		a = m.M
		h = aj
		goto b
	}
	if !(-1 < C) {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, am, 16866737)
		a = m.M
		h = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	h = 1
	goto b
o:
	E = -1
	goto p
q:
	at = m.G0
	q = at - 16
	m.G0 = q
	H = Fn9258(m, G, q+12, 19949976, 19949980, 1)
	a = m.M
	I = -1
	if H != I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 44
	J = I
w:
	m.G0 = q + 16
	K = J
	goto r
v:
	au = *(*int32)(unsafe.Add(a, _consts[137]))
	av = Fn9245(m, H, au)
	a = m.M
	J = av
	goto w
x:
	if K != 0 {
		goto y
	}
	c = 19619644
	goto a
s:
	Fn5299(m, p)
	a = m.M
	goto x
y:
	L = 0
	aw = *(*int32)(unsafe.Add(a, _consts[106]))
	ax = Fn4495(m, aw, D, L)
	a = m.M
	c = L
	goto a
}
func Fn7454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, R, b, S, s, T, U, e, t, u, l, n, V, W, f, X int32
	var v, Y, w, Z, aa, ab, x, y, z, ac, ad, i, ae, af, ag, ah int32
	var g, ai, A, B, C, aj, ak, al, am, h, an, d, D, E, ao, ap int32
	var F, o, aq, ar, p, G, as, at, q, H, I, au, av, J, K, L int32
	var aw, ax, c, ay, j, N, O, k, P, Q int32
	var az, aA, aB, aC, aD, aE, aF int64
	_, _ = ac, ax
	r = 0
	R = m.G0
	b = R - 96
	m.G0 = b
	if l3 == r {
		s = r
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = S
h:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	az = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -2
	if l1 == T {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l3 == 0 {
		l = l1
		goto i
	}
f:
	e = 0
	t = 1
	u = Fn4625(m, l1, l2, e, l3, 19892568, t, t, e, e, b+88)
	a = m.M
	if u == e {
		c = e
		goto a
	}
	l = u
i:
	n = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = Fn7433(m, V, b+24)
	a = m.M
	if W == n {
		c = n
		goto a
	}
	if s+l2 == 1 {
		d = -2
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 19619644 {
		d = -2
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if v != 0 {
		goto j
	}
	w = 0
k:
	if w != 0 {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	y = Fn9547(m, x, 46)
	a = m.M
	if y != 0 {
		goto m
	}
	z = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ac = Fn4454(m, aa, 16826114, b+16)
	a = m.M
	c = Z
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2582(m, ay)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	m.G0 = b + 96
	return c
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if d == -2 {
		goto o
	}
	E = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	ao = 0
	ap = m.G0
	F = 16
	o = ap - F
	m.G0 = o
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	ar = Fn5582(m, aq, 16884199, 16873797, b)
	a = m.M
	m.G0 = o + F
	if ar < 0 {
		c = ao
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, p)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == -2 {
		goto q
	}
	as = Fn9255(m, d, G)
	a = m.M
	K = as
r:
	if p != 0 {
		goto s
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ae != 19571784 {
		goto t
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	ah = Fn3702(m, ag, 16836346, 1)
	a = m.M
	if ah != 0 {
		h = af
		goto b
	}
t:
	g = Fn509(m, f)
	a = m.M
	if g != 0 {
		goto u
	}
	h = 0
b:
	m.G0 = i + 16
	if h == 0 {
		c = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = an
	goto c
j:
	Y = *(*int32)(unsafe.Add(a, uint32(v+132)))
	w = base.B2i32(Y != 0)
	goto k
m:
	z = y + 1
	goto n
u:
	ai = Fn1789(m, g, i+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if !(C < 1) {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ak, 16866506)
		a = m.M
		h = aj
		goto b
	}
	if !(-1 < C) {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, am, 16866737)
		a = m.M
		h = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	h = 1
	goto b
o:
	E = -1
	goto p
q:
	at = m.G0
	q = at - 16
	m.G0 = q
	H = Fn9258(m, G, q+12, 19949976, 19949980, 1)
	a = m.M
	I = -1
	if H != I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 44
	J = I
w:
	m.G0 = q + 16
	K = J
	goto r
v:
	au = *(*int32)(unsafe.Add(a, _consts[137]))
	av = Fn9245(m, H, au)
	a = m.M
	J = av
	goto w
x:
	if K != 0 {
		goto y
	}
	c = 19619644
	goto a
s:
	Fn5299(m, p)
	a = m.M
	goto x
y:
	L = 0
	aw = *(*int32)(unsafe.Add(a, _consts[106]))
	ax = Fn4495(m, aw, D, L)
	a = m.M
	c = L
	goto a
}
func Fn7481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, ac, b, ad, i, z, A, o, ae, af, j, ag, f, ah, ai, B int32
	var C, d, D, aj, E, p, ak, F, G, H, I, al, J, am, K, an int32
	var L, ao, ap, N, q, aq, ar, r, O, P, s, as, Q, g, t, R int32
	var at, au, av, aw, ax, ay, u, v, az, aA, S, aB, w, T, aC, x int32
	var aD, aE, y, aF, k, aG, aH, aI, aJ, aK, U, V, W, aL, aM, c int32
	var aN, l, X, Y, n, Z, aa int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, ab, e int64
	_, _, _, _ = aA, aH, aJ, aM
	h = 0
	ac = m.G0
	b = ac - 112
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	aO = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	if l1 == h {
		goto e
	}
	if l2 != 2 {
		goto e
	}
	if l3 == 0 {
		o = l1
		goto m
	}
e:
	i = 0
	z = 2
	A = Fn4625(m, l1, l2, i, l3, 19893188, z, z, i, i, b+104)
	a = m.M
	if A == i {
		c = h
		goto a
	}
	o = A
m:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	af = Fn7433(m, ae, b+40)
	a = m.M
	if af == 0 {
		c = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ag = m.G0
	f = ag - 16
	m.G0 = f
	if j != 0 {
		goto n
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	e = -1
f:
	m.G0 = f + 16
	I = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if J == I {
		K = I
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = am
o:
	if K != 0 {
		c = h
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if an&1 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	ao = 0
	ap = m.G0
	N = 16
	q = ap - N
	m.G0 = q
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	ar = Fn5582(m, aq, 16891249, 16864298, b)
	a = m.M
	m.G0 = q + N
	if ar < 0 {
		c = ao
		goto a
	}
q:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, r)
	a = m.M
	if 0 <= e {
		goto r
	}
	P = 28
s:
	*(*int32)(unsafe.Add(a, _consts[50])) = P
	s = -1
t:
	if r != 0 {
		goto u
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn2582(m, aN)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto c
	}
	Fn2323(m, n)
	a = m.M
c:
	m.G0 = b + 112
	return c
n:
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+84)))
	B = ai & 16777216
	if B != 0 {
		d = j
		goto g
	}
	C = Fn509(m, j)
	a = m.M
	if C != 0 {
		d = C
		goto g
	}
	e = -1
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(D) {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_s(aj * (1 - D&3))
	F = 0
w:
	if B != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	aV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if F != 0 {
		goto x
	}
	ab = aV
y:
	e = ab
	goto f
v:
	E = 8
	p = 1
	ak = Fn1805(m, d, f+E, E, p, p, p)
	a = m.M
	F = int32(uint32(ak) >> 31)
	goto w
x:
	ab = -1
	goto y
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	aB = 0
	w = 16
	T = b + w
	aC = m.G0
	x = aC - w
	m.G0 = x
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = T
	aE = Fn5582(m, aD, 16891249, 16866109, T)
	a = m.M
	m.G0 = x + w
	if aE < 0 {
		c = aB
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, y)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = Fn9274(m, aF, 268435456)
	a = m.M
	if k < 0 {
		U = -1
		goto h
	}
	aG = Fn9182(m, k, e)
	a = m.M
	if aG == 0 {
		goto z
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[50]))
	aJ = Fn9191(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = aI
	V = -1
A:
	if y != 0 {
		goto B
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if s != 0 {
		goto C
	}
	c = 19619644
	goto a
r:
	O = Fn9202(m, L, e)
	a = m.M
	if O != 0 {
		P = O
		goto s
	}
	s = 0
	goto t
D:
	if s == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	if as != 27 {
		goto i
	}
	Q = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	t = g + 12
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if R&16 == Q {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = at & -17
	Fn4587(m, g)
	a = m.M
E:
	if R&8 == 0 {
		goto j
	}
	au = Fn4669(m, g)
	a = m.M
	if 0 <= au {
		goto j
	}
	u = -1
k:
	if u == 0 {
		goto q
	}
	c = Q
	goto a
u:
	Fn5299(m, r)
	a = m.M
	goto D
j:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aw = Fn5362(m)
	a = m.M
	if aw == 0 {
		goto l
	}
	ax = Fn5336(m)
	a = m.M
	if av != ax {
		goto l
	}
	ay = Fn7546(m, g)
	a = m.M
	if !(0 <= ay) {
		u = -1
		goto k
	}
l:
	u = 0
	goto k
C:
	v = 0
	az = *(*int32)(unsafe.Add(a, _consts[106]))
	aA = Fn4495(m, az, v, v)
	a = m.M
	c = v
	goto a
h:
	V = U
	goto A
z:
	aK = Fn9191(m, k)
	a = m.M
	U = aK
	goto h
F:
	if V <= -1 {
		goto G
	}
	c = 19619644
	goto a
B:
	Fn5299(m, y)
	a = m.M
	goto F
G:
	W = 0
	aL = *(*int32)(unsafe.Add(a, _consts[106]))
	aM = Fn4495(m, aL, S, W)
	a = m.M
	c = W
	goto a
}
func Fn7605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aM, c, u, aN, o, C, R, S, T, D, E, U, V, W, F, X int32
	var aO, Y, G, H, Z, aP, aa, aQ, ab, l, v, I, ac, aR, w, aS int32
	var aT, aU, aV, aW, aX, J, x, p, ad, ae, K, af, ag, ah, ai, d int32
	var q, aj, ak, f, al, am, aY, y, aZ, a0, a1, an, a2, a3, L, ao int32
	var a4, z, a5, a6, a7, a8, a9, ba, N, A, r, ap, aq, O, ar, as int32
	var at, au, e, av, aw, bb, ax, ay, az, aA, bc, bd, be, bf, bg, b int32
	var i, aB, s, g, aC, aD, bh, bi, P, bj, bk, bl, t, n, aE, B float64
	var h, aF, aG, bm, bn, Q, bo, bp float64
	var j, aH, aI, aJ, k, aK, aL int64
	_ = bg
	aM = m.G0
	c = aM - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if aN&1 == 0 {
		goto p
	}
	o = Fn548(m, l2, l3)
	a = m.M
	if o != 0 {
		goto q
	}
	b = 0
a:
	m.G0 = c + 32
	return b
p:
	if u == 19603868 {
		goto r
	}
	T = 19603868
	D = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if D != 0 {
		goto s
	}
	E = u
t:
	if E != T {
		goto u
	}
	H = 1
h:
	if H == 0 {
		goto v
	}
r:
	i = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(i, float64(-1)) != 0 {
		goto i
	}
	Z = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if aa == Z {
		ab = Z
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aQ
w:
	if ab == 0 {
		goto i
	}
	b = 0
	goto a
q:
	C = Fn547(m, l1, o)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		b = C
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		b = C
		goto a
	}
	Fn2323(m, o)
	a = m.M
	b = C
	goto a
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[9]))
	bg = Fn4454(m, bf, 16834758, c+16)
	a = m.M
	b = be
	goto a
e:
	H = G
	goto h
s:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if W < 1 {
		G = V
		goto e
	}
	F = D + 16
	X = W
x:
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if aO == T {
		goto y
	}
	Y = X + -1
	if Y == 0 {
		G = V
		goto e
	}
	F = F + 4
	X = Y
	goto x
z:
	G = 0
	goto e
u:
	U = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if U != 0 {
		E = U
		goto t
	}
	goto z
y:
	H = 1
	goto h
i:
	l = 0
	v = c + 8
	j = base.I64_reinterpret_f64(i)
	I = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	ac = I + -1023
	if uint32(I) < 1075 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(v))) = i
	if j&4503599627370495 == 0 {
		goto B
	}
	if ac == 1024 {
		aB = i
		goto j
	}
B:
	s = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
f:
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aR = m.G0
	w = aR - 16
	m.G0 = w
	aC = base.F64_abs(g)
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aS = Fn1784(m, base.I32_trunc_sat_f64_s(g))
	a = m.M
	d = aS
b:
	m.G0 = w + 16
	if d == 0 {
		b = l
		goto a
	}
	q = Fn548(m, d, l3)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
k:
	if q == 0 {
		b = l
		goto a
	}
	f = Fn547(m, l1, q)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto l
	}
	Fn2323(m, q)
	a = m.M
l:
	if f == 0 {
		b = l
		goto a
	}
	if base.F64_ne(s, float64(0)) != 0 {
		goto D
	}
	b = f
	goto a
j:
	s = aB
	goto f
A:
	if !(1022 < uint32(I)) {
		*(*int64)(unsafe.Add(a, uint32(v))) = j & int64(-9223372036854775807-1)
		s = i
		goto f
	}
	aH = base.I64_extend_i32_u(ac)
	if j<<(uint(aH)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(v))) = i
		s = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
		goto f
	}
	aI = int64(-4503599627370496) >> (uint(aH) % 64) & j
	*(*int64)(unsafe.Add(a, uint32(v))) = aI
	aB = base.F64_sub(i, base.F64_reinterpret_i64(aI))
	goto j
C:
	if base.F64_ne(aC, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		aT = 0
		aU = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, aU, 16845627)
		a = m.M
		d = aT
		goto b
	}
	if base.F64_eq(g, g) == 0 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, aW, 16845668)
		a = m.M
		d = aV
		goto b
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto E
	}
	aD = g
F:
	bh = Fn9435(m, aD, w+12)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	J = aX + -1
	x = base.I32_div_s(J, int32(30))
	p = Fn1781(m, x+1)
	a = m.M
	if p != 0 {
		goto G
	}
	d = 0
	goto b
E:
	aD = base.F64_neg(g)
	goto F
G:
	if J < -29 {
		goto H
	}
	ad = 2
	bi = Fn9437(m, bh, J-x*30+1)
	a = m.M
	P = bi
	ae = x + ad
	K = x<<(uint(ad)%32) + p + 12
I:
	af = base.I32_trunc_sat_f64_u(P)
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	bj = Fn9437(m, base.F64_sub(P, base.F64_convert_i32_u(af)), 30)
	a = m.M
	ag = ae + -1
	if 1 < ag {
		P = bj
		ae = ag
		K = K + -4
		goto I
	}
H:
	if base.F64_lt(g, float64(0)) == 0 {
		d = p
		goto b
	}
	ah = p + 8
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 2 - ai&3 | ai&-8
	d = p
	goto b
D:
	aY = m.G0
	y = aY - 16
	m.G0 = y
	if l3 != 0 {
		goto J
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	t = float64(-1)
d:
	m.G0 = y + 16
	n = base.F64_mul(s, t)
	k = base.I64_reinterpret_f64(n)
	L = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	ao = L + -1023
	if uint32(L) < 1075 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = n
	if k&4503599627370495 == 0 {
		goto L
	}
	if ao == 1024 {
		aE = n
		goto m
	}
L:
	B = base.F64_reinterpret_i64(k & int64(-9223372036854775807-1))
g:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	a4 = m.G0
	z = a4 - 16
	m.G0 = z
	aF = base.F64_abs(h)
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto M
	}
	a5 = Fn1784(m, base.I32_trunc_sat_f64_s(h))
	a = m.M
	e = a5
c:
	m.G0 = z + 16
	if e != 0 {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		b = l
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		b = l
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = l
	goto a
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&1 == 0 {
		a1 = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, a1, 16928100)
		a = m.M
		t = float64(-1)
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if !(15 < uint32(an)) {
		a2 = *(*int32)(unsafe.Add(a, uint32(l3+12)))
		t = base.F64_convert_i32_s(a2 * (1 - an&3))
		goto d
	}
	bk = Fn1840(m, l3, y+8)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if !(aJ < 1025) {
		a3 = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, a3, 16799542)
		a = m.M
		t = float64(-1)
		goto d
	}
	bl = Fn9437(m, bk, base.I32_wrap_i64(aJ))
	a = m.M
	t = bl
	goto d
m:
	B = aE
	goto g
K:
	if !(1022 < uint32(L)) {
		*(*int64)(unsafe.Add(a, uint32(c))) = k & int64(-9223372036854775807-1)
		B = n
		goto g
	}
	aK = base.I64_extend_i32_u(ao)
	if k<<(uint(aK)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(c))) = n
		B = base.F64_reinterpret_i64(k & int64(-9223372036854775807-1))
		goto g
	}
	aL = int64(-4503599627370496) >> (uint(aK) % 64) & k
	*(*int64)(unsafe.Add(a, uint32(c))) = aL
	aE = base.F64_sub(n, base.F64_reinterpret_i64(aL))
	goto m
N:
	bb = Fn547(m, f, e)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto n
	}
	Fn2323(m, f)
	a = m.M
n:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	bp = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(B, bp)
	b = bb
	goto a
M:
	if base.F64_ne(aF, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		a6 = 0
		a7 = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, a7, 16845627)
		a = m.M
		e = a6
		goto c
	}
	if base.F64_eq(h, h) == 0 {
		a8 = 0
		a9 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, a9, 16845668)
		a = m.M
		e = a8
		goto c
	}
	if base.F64_lt(h, float64(0)) != 0 {
		goto O
	}
	aG = h
P:
	bm = Fn9435(m, aG, z+12)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)+12))
	N = ba + -1
	A = base.I32_div_s(N, int32(30))
	r = Fn1781(m, A+1)
	a = m.M
	if r != 0 {
		goto Q
	}
	e = 0
	goto c
O:
	aG = base.F64_neg(h)
	goto P
Q:
	if N < -29 {
		goto R
	}
	ap = 2
	bn = Fn9437(m, bm, N-A*30+1)
	a = m.M
	Q = bn
	aq = A + ap
	O = A<<(uint(ap)%32) + r + 12
S:
	ar = base.I32_trunc_sat_f64_u(Q)
	*(*int32)(unsafe.Add(a, uint32(O))) = ar
	bo = Fn9437(m, base.F64_sub(Q, base.F64_convert_i32_u(ar)), 30)
	a = m.M
	as = aq + -1
	if 1 < as {
		Q = bo
		aq = as
		O = O + -4
		goto S
	}
R:
	if base.F64_lt(h, float64(0)) == 0 {
		e = r
		goto c
	}
	at = r + 8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 2 - au&3 | au&-8
	e = r
	goto c
}
func Fn7609(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, ak, l, A, B, C, al, b, D, E, am, t, an, u, F, G int32
	var ao, ap, H, I, v, J, K, L, N, O, i, aq, P, Q, w, j int32
	var x, ar, f, as, d, R, S, at, g, e, T, U, V, W, au, n int32
	var o, X, av, y, aw, Y, Z, aa, ab, p, k, q, ac, ad, r, s int32
	var ae, af, ag, ah, c, ai, aj, h int32
	z = 0
	ak = m.G0
	l = ak - 16
	m.G0 = l
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	if A != 0 {
		goto n
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = l + 16
	return h
n:
	B = l + 12
	C = 0
	al = m.G0
	b = al - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = Fn5292(m, A)
	a = m.M
	if D == C {
		goto d
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	am = Fn1954(m, D, 19707652, b+8)
	a = m.M
	if am < E {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto c
	}
	if t == 19619644 {
		goto c
	}
	an = Fn3647(m, t, b+12)
	a = m.M
	if -1 < an {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	if G != 0 {
		goto d
	}
	Fn2323(m, u)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	N = -1
p:
	m.G0 = b + 16
	if N < 0 {
		h = z
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if O != 0 {
		j = O
		goto q
	}
	i = Fn3310(m, 16897147)
	a = m.M
	if i != 0 {
		goto r
	}
	w = 0
s:
	if w == 0 {
		h = z
		goto a
	}
	j = w
q:
	x = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if x != 0 {
		goto t
	}
	h = 0
	goto a
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	N = base.B2i32(L != 0)
	goto p
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao != 19619644 {
		goto e
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	H = *(*int32)(unsafe.Add(a, _consts[128]))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, _consts[128])) = I
	if I != 0 {
		goto e
	}
	Fn2323(m, 19619644)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	if K != 0 {
		goto c
	}
	Fn2323(m, v)
	a = m.M
	goto c
r:
	aq = Fn4799(m, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	w = aq
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = Fn1784(m, ar)
	a = m.M
	if f != 0 {
		goto u
	}
	c = 0
b:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		h = c
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		h = c
		goto a
	}
	Fn2323(m, j)
	a = m.M
	h = c
	goto a
u:
	as = *(*int32)(unsafe.Add(a, uint32(x+28)))
	d = Fn548(m, f, as)
	a = m.M
	if d == 0 {
		aa = f
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto i
	}
	Fn2323(m, f)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g = Fn1784(m, at)
	a = m.M
	if g != 0 {
		goto v
	}
	r = 0
	s = d
w:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		c = r
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		c = r
		goto b
	}
	ag = r
	ah = s
x:
	Fn2323(m, ah)
	a = m.M
	c = ag
	goto b
f:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	if q == 0 {
		c = p
		goto b
	}
	r = p
	s = q
	goto w
h:
	ab = 0
	p = ab
	k = aa
	q = ab
	goto f
v:
	e = Fn547(m, g, d)
	a = m.M
	if e == 0 {
		p = 0
		k = g
		q = d
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto k
	}
	Fn2323(m, g)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(x+8)))
	n = Fn548(m, e, au)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto y
	}
	if 1073741823 < o {
		goto m
	}
	X = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Fn1784(m, av)
	a = m.M
	if y == 0 {
		aa = n
		goto h
	}
	aw = Fn547(m, n, y)
	a = m.M
	p = aw
	k = n
	q = y
	goto f
y:
	if !(o <= 1073741823) {
		c = 0
		goto b
	}
	Y = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	Z = 0
	if Y != 0 {
		c = Z
		goto b
	}
	ag = Z
	ah = e
	goto x
}
func Fn7662(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, b, J, D, E, F, aI, G, aJ, K, aK, aL, L, N, aM, h int32
	var O, aN, aO, P, Q, R, aP, i, S, aQ, aR, T, U, aS, j, V int32
	var aT, aU, W, d, aV, X, k, r, v, aW, H, aX, aY, Y, s, w int32
	var aZ, Z, aa, ab, ac, ad, l, ae, af, a0, ag, ah, ai, a1, aj, a2 int32
	var x, e, ak, al, am, a3, n, an, a4, a5, y, ao, ap, c, o, t int32
	var z, a6, I, a7, a8, aq, u, A, a9, ar, as, at, au, av, p, aw int32
	var ax, ba, ay, az, aA, bb, aB, bc, B, f, aC, aD, bd, q, aE, be int32
	var bf, C, aF, aG, g int32
	aH = m.G0
	b = aH - 96
	m.G0 = b
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	K = 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	L = aJ<<8 | aK<<(uint(K)%32) | aL
	if L == 0 {
		goto j
	}
	N = b + 64
	*(*int32)(unsafe.Add(a, uint32(b+80))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	aM = m.G0
	h = aM - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	O = h + 12
	Fn3245(m, O)
	a = m.M
	aN = Fn3325(m, O, 17016603, N)
	a = m.M
	if -1 < aN {
		goto k
	}
	Fn3249(m, h+12)
	a = m.M
	P = 0
l:
	m.G0 = h + 48
	d = P
g:
	if d != 0 {
		goto m
	}
	g = 0
a:
	m.G0 = b + 96
	return g
j:
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	Q = 48
	R = b + Q
	aP = m.G0
	i = aP - Q
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	S = i + 12
	Fn3245(m, S)
	a = m.M
	aQ = Fn3325(m, S, 17016588, R)
	a = m.M
	if -1 < aQ {
		goto o
	}
	Fn3249(m, i+12)
	a = m.M
	T = 0
p:
	m.G0 = i + 48
	d = T
	goto g
k:
	aO = Fn3264(m, h+12)
	a = m.M
	P = aO
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	U = b + 32
	aS = m.G0
	j = aS - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	V = j + 12
	Fn3245(m, V)
	a = m.M
	aT = Fn3325(m, V, 17016577, U)
	a = m.M
	if -1 < aT {
		goto q
	}
	Fn3249(m, j+12)
	a = m.M
	W = 0
r:
	m.G0 = j + 48
	d = W
	goto g
o:
	aR = Fn3264(m, i+12)
	a = m.M
	T = aR
	goto p
q:
	aU = Fn3264(m, j+12)
	a = m.M
	W = aU
	goto r
m:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aV == 0 {
		c = d
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if X == 19619644 {
		c = d
		goto d
	}
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	v = r + -1
	if v < r {
		goto s
	}
	aW = Fn3457(m, d)
	a = m.M
	e = aW
b:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	if e == 0 {
		g = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	am = b + 16
	a3 = m.G0
	n = a3 - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	an = n + 12
	Fn3245(m, an)
	a = m.M
	a4 = Fn3325(m, an, 17017657, am)
	a = m.M
	if -1 < a4 {
		goto t
	}
	Fn3249(m, n+12)
	a = m.M
	y = 0
u:
	m.G0 = n + 48
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		c = y
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		c = y
		goto d
	}
	Fn2323(m, e)
	a = m.M
	c = y
d:
	if c != 0 {
		goto v
	}
	g = c
	goto a
s:
	if v < r {
		goto w
	}
	H = r
x:
	if !(-1 < H) {
		aX = 0
		aY = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, aY, 16906276)
		a = m.M
		e = aX
		goto b
	}
	Y = 19697544
	if v < k {
		x = Y
		goto e
	}
	if r <= k {
		x = Y
		goto e
	}
	s = H - k
	w = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if w&64 == 0 {
		goto y
	}
	if w&32 == 0 {
		goto z
	}
	Z = d + 20
A:
	aa = Z + k
	if s != 1 {
		goto B
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	ac = ab & 255
	if ab < 0 {
		goto C
	}
	ad = ac*24 + 19724404
D:
	e = ad
	goto b
w:
	H = v
	goto x
e:
	e = x
	goto b
y:
	ah = d + 28
	ai = int32(uint32(w)>>2) & 7
	if w&32 != 0 {
		aj = ah
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = a1
E:
	a2 = Fn3316(m, ai, aj+ai*k, s)
	a = m.M
	x = a2
	goto e
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Z = aZ
	goto A
B:
	l = Fn3297(m, s, 127)
	a = m.M
	if l != 0 {
		goto F
	}
	e = 0
	goto b
C:
	ad = ac<<5 + 19723380
	goto D
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if ae&32 == 0 {
		goto G
	}
	if ae&64 != 0 {
		goto H
	}
	af = 28
I:
	ag = l + af
J:
	if s == 0 {
		x = l
		goto e
	}
	base.MemoryCopy(m, ag, aa, s)
	e = l
	goto b
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ag = a0
	goto J
H:
	af = 20
	goto I
t:
	a5 = Fn3264(m, n+12)
	a = m.M
	y = a5
	goto u
v:
	if J == 0 {
		g = c
		goto a
	}
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	z = t + -1
	if z < t {
		goto K
	}
	a6 = Fn3457(m, c)
	a = m.M
	f = a6
c:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	if f == 0 {
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bd = m.G0
	q = bd - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b
	aE = q + 12
	Fn3245(m, aE)
	a = m.M
	be = Fn3325(m, aE, 17015694, b)
	a = m.M
	if -1 < be {
		goto L
	}
	Fn3249(m, q+12)
	a = m.M
	C = 0
M:
	m.G0 = q + 48
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		g = C
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		g = C
		goto a
	}
	Fn2323(m, f)
	a = m.M
	g = C
	goto a
K:
	if z < t {
		goto N
	}
	I = t
O:
	if !(-1 < I) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, a8, 16906276)
		a = m.M
		f = a7
		goto c
	}
	aq = 19697544
	if z < o {
		B = aq
		goto f
	}
	if t <= o {
		B = aq
		goto f
	}
	u = I - o
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if A&64 == 0 {
		goto P
	}
	if A&32 == 0 {
		goto Q
	}
	ar = c + 20
R:
	as = ar + o
	if u != 1 {
		goto S
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	au = at & 255
	if at < 0 {
		goto T
	}
	av = au*24 + 19724404
U:
	f = av
	goto c
N:
	I = z
	goto O
f:
	f = B
	goto c
P:
	az = c + 28
	aA = int32(uint32(A)>>2) & 7
	if A&32 != 0 {
		aB = az
		goto V
	}
	bb = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = bb
V:
	bc = Fn3316(m, aA, aB+aA*o, u)
	a = m.M
	B = bc
	goto f
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ar = a9
	goto R
S:
	p = Fn3297(m, u, 127)
	a = m.M
	if p != 0 {
		goto W
	}
	f = 0
	goto c
T:
	av = au<<5 + 19723380
	goto U
W:
	aw = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if aw&32 == 0 {
		goto X
	}
	if aw&64 != 0 {
		goto Y
	}
	ax = 28
Z:
	ay = p + ax
aa:
	if u == 0 {
		B = p
		goto f
	}
	base.MemoryCopy(m, ay, as, u)
	f = p
	goto c
X:
	ba = *(*int32)(unsafe.Add(a, uint32(p+28)))
	ay = ba
	goto aa
Y:
	ax = 20
	goto Z
L:
	bf = Fn3264(m, q+12)
	a = m.M
	C = bf
	goto M
}
func Fn8107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, H, g, I, J, K, L, N, O, P, Q, l, R, c, S, T int32
	var n, e, o, p, q, r, s, t, u, U, V, W, f, v, X, w int32
	var h, x, y, Y, Z, z, A, B, aa, C, ab, d, i, D, ac, E int32
	var j, F, G, b int32
	k = 0
	H = m.G0
	g = H - 16
	m.G0 = g
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k < I {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, J, 16798682)
	a = m.M
	b = k
a:
	m.G0 = g + 16
	return b
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != 0 {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, N, 16930704)
		a = m.M
		b = L
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+60)))
	if O != Q {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if l == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l+8)))
	u = int32(uint32(R) >> 31)
i:
	if !(u < 1) {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, V, 16996673)
		a = m.M
		b = U
		goto a
	}
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	*(*uint8)(unsafe.Add(a, uint32(l0+55))) = uint8(aa)
	C = 0
	ab = Fn8092(m, l0)
	a = m.M
	if ab < C {
		b = C
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d != 0 {
		goto k
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i < ac {
		goto l
	}
	Fn4467(m, D, 16798682)
	a = m.M
	b = i
	goto a
g:
	W = m.G0
	f = W - 16
	m.G0 = f
	v = Fn2340(m, l0, 19708364, f+12)
	a = m.M
	if v < 1 {
		z = v
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = Fn2345(m, X)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	if w < 1 {
		z = w
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, Z, 16996673)
	a = m.M
	B = Y
m:
	m.G0 = f + 16
	if B != 0 {
		goto j
	}
	b = 0
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c == 0 {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, T, 16930704)
		a = m.M
		b = S
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
n:
	e = Fn2349(m, c, 19708364)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	if e == 0 {
		b = 0
		goto a
	}
	q = Fn2345(m, e)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	t = 0
	if q < t {
		b = t
		goto a
	}
	u = q
	goto i
b:
	if z != 0 {
		goto o
	}
	A = 19619644
p:
	B = A
	goto m
o:
	A = 0
	goto p
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	j = Fn920(m, 19712252, g+12, -2147483647, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		b = j
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		b = j
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = j
	goto a
l:
	Fn4467(m, D, 16930704)
	a = m.M
	b = i
	goto a
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a8, a9, ba, f, bb, bc, bd, s, be, Q, R, S, T, bf, B, C int32
	var U, bg, t, V, W, bh, X, c, Y, Z, aa, bi, ab, bj, ac, bk int32
	var bl, bm, bn, u, v, bo, bp, ad, ae, D, o, af, ag, ah, ai, aj int32
	var E, ak, bq, al, br, j, am, bs, w, x, bt, bu, an, k, ao, ap int32
	var aq, ar, F, as, bv, at, bw, G, H, d, p, au, av, aw, y, e int32
	var I, ax, bx, by, ay, l, J, az, aA, bz, aB, bA, bB, g, aC, bC int32
	var q, K, aD, aE, L, n, aF, aG, z, aH, aI, aJ, aK, aL, N, r int32
	var aM, aN, h, aO, O, aP, aQ, bD, bE, aR, aS, b, aT, bF, P, aU int32
	var aV, aW, bG, aX, bH, A, bI, aY, aZ, a0, a1, a2, bJ, a3, bK, a4 int32
	var a5, a6, a7, i int32
	if uint32(l2+-1) < 2 {
		goto r
	}
	a8 = Fn4626(m, 16907366, l2, 1, 2)
	a = m.M
	if a8 == 0 {
		goto c
	}
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn509(m, ba)
	a = m.M
	if f == 0 {
		goto t
	}
	if f != 0 {
		goto u
	}
	Fn4503(m, 16937622, 714)
	a = m.M
g:
	X = -1
v:
	c = X
h:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto i
	}
	Fn2323(m, f)
	a = m.M
i:
	if c != -1 {
		goto w
	}
t:
	aa = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if ab == aa {
		ac = aa
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = bj
x:
	if ac == 0 {
		goto j
	}
c:
	i = 0
a:
	return i
k:
	p = Fn591(m, a9)
	a = m.M
	if p != 0 {
		goto y
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		i = au
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		goto d
	}
	i = au
	goto a
s:
	am = 2
	bs = 0
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162])))
	if x == bs {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162]))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[163]))) = bu + -1
	Fn2386(m, x)
	a = m.M
	k = x
A:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	base.MemoryFill(m, k+16, int32(0), int32(8))
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+3836)))
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	F = k + -8
	*(*int32)(unsafe.Add(a, uint32(ar))) = F
	as = k + -4
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | bv&3
	at = ao + 3824
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	G = k
B:
	if G == 0 {
		goto c
	}
	H = am
	d = G
	goto k
C:
	if c != 0 {
		goto D
	}
	j = 19731580
e:
	if j == 0 {
		goto c
	}
	if c != 0 {
		H = c
		d = j
		goto k
	}
	i = j
	goto a
j:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bl, 16884970)
	a = m.M
	return bk
w:
	if -1 < c {
		goto C
	}
	goto j
u:
	bb = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, bd, 16928100)
		a = m.M
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(15 < uint32(s)) {
		be = *(*int32)(unsafe.Add(a, uint32(f+12)))
		c = be * (1 - s&3)
		goto h
	}
	Q = 3
	R = int32(uint32(s) >> (uint(Q) % 32))
	S = s & Q
	T = R<<2 + f
	bf = *(*int32)(unsafe.Add(a, uint32(T+8)))
	B = bf
	C = T + 4
	U = R + -1
E:
	if 3 < uint32(B) {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	t = bg | B<<30
	V = U + -1
	if 0 < V {
		B = t
		C = C + -4
		U = V
		goto E
	}
	if t < 0 {
		goto F
	}
	c = t * (1 - S)
	goto h
f:
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bh, 16800745)
	a = m.M
	goto g
F:
	if uint32(S) < 2 {
		goto f
	}
	W = -2147483648
	if t == W {
		X = W
		goto v
	}
	goto f
D:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		j = 0
		goto e
	}
	if 20 < uint32(c) {
		goto G
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[19]))
	u = bn + c<<3
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	if v == bm {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))) = bp + -1
	Fn2386(m, v)
	a = m.M
	D = v
H:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	o = D
I:
	af = c << 2
	if af == 0 {
		goto J
	}
	base.MemoryFill(m, o+16, int32(0), af)
J:
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	E = o + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	ak = o + -4
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | bq&3
	al = ag + 3824
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = E
	j = o
	goto e
m:
	j = 0
	goto e
K:
	ae = Fn4493(m)
	a = m.M
	if ae != 0 {
		o = ae
		goto I
	}
	goto m
l:
	ad = Fn4590(m, 19637168, c)
	a = m.M
	if ad != 0 {
		D = ad
		goto H
	}
	goto m
G:
	if 536870907 < uint32(c) {
		goto K
	}
	goto l
L:
	G = 0
	goto B
z:
	an = Fn4590(m, 19637168, am)
	a = m.M
	if an != 0 {
		k = an
		goto A
	}
	goto L
d:
	Fn2323(m, d)
	a = m.M
	goto c
y:
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn591(m, p)
	a = m.M
	if e != 0 {
		goto M
	}
	z = 0
N:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto n
	}
	Fn2323(m, p)
	a = m.M
n:
	if z != 0 {
		goto O
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		i = aJ
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL == 0 {
		goto d
	}
	i = aJ
	goto a
M:
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(y+76)))
	if I == ax {
		ay = I
		goto P
	}
	bx = Fn2866(m, I, ax)
	a = m.M
	if bx == 0 {
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ay = by
P:
	l = Fn4588(m, ay)
	a = m.M
	if l != 0 {
		goto R
	}
	n = 0
b:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	z = n
	goto N
p:
	Fn4583(m, L)
	a = m.M
	n = L
	goto b
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(y+80)))
	g = Fn4588(m, bB)
	a = m.M
	if g != 0 {
		goto S
	}
	n = 0
	goto b
R:
	J = *(*int32)(unsafe.Add(a, uint32(e+8)))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = J
	*(*int32)(unsafe.Add(a, uint32(l+16))) = 0
	aA = 12
	bz = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	*(*int32)(unsafe.Add(a, uint32(l+aA))) = bz
	aB = 20
	bA = *(*int32)(unsafe.Add(a, uint32(e+aB)))
	*(*int32)(unsafe.Add(a, uint32(l+aB))) = bA
	L = l
	goto p
S:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	Fn4583(m, g)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(y+76)))
	q = Fn4588(m, bC)
	a = m.M
	if q != 0 {
		goto V
	}
	K = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		n = K
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		n = K
		goto b
	}
	Fn2323(m, g)
	a = m.M
	n = K
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(q+20))) = y
	*(*int64)(unsafe.Add(a, uint32(q+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = g
	L = q
	goto p
O:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = z
	if !(2 <= uint32(H)) {
		return d
	}
	N = d + 20
	r = z
	aM = H + -1
W:
	aN = 4
	h = *(*int32)(unsafe.Add(a, uint32(r+aN)))
	aO = 0
	O = *(*int32)(unsafe.Add(a, uint32(h+84)))
	aP = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if O&aN == aO {
		aS = aP
		goto X
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+444)))
	bD = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	aR = bD + bE
	aS = aP + aR<<2 + (aR+3)&-4 + 4
X:
	b = Fn4589(m, aS, (int32(uint32(O)>>14)&1+base.B2i32(O&24 != aO))<<3)
	a = m.M
	if b == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
Y:
	Fn2386(m, b)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bF&4 == 0 {
		goto q
	}
	Fn2054(m, b, h)
	a = m.M
q:
	if b == 0 {
		goto Z
	}
	P = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = P
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aV
	aW = 12
	bG = *(*int32)(unsafe.Add(a, uint32(r+aW)))
	*(*int32)(unsafe.Add(a, uint32(b+aW))) = bG
	aX = 20
	bH = *(*int32)(unsafe.Add(a, uint32(r+aX)))
	*(*int32)(unsafe.Add(a, uint32(b+aX))) = bH
	A = b + -8
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if bI == aV {
		goto ab
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		i = a5
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		i = a5
		goto a
	}
	goto d
ac:
	return d
ad:
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	a4 = aM + -1
	if a4 != 0 {
		N = N + 4
		r = b
		aM = a4
		goto W
	}
	goto ac
ab:
	aY = *(*int32)(unsafe.Add(a, _consts[19]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+3836)))
	a0 = aZ + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = A
	a2 = b + -4
	bJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 | bJ&3
	a3 = aY + 3824
	bK = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bK + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0))) = A
	goto ad
}
func Fn8175(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, ag, e, d, u, ah, ai, g, h, aj, ak, v, w, p, f, x int32
	var y, z, A, B, q, C, al, D, am, b, an, ao, r, i, E, F int32
	var G, ap, H, aq, I, J, ar, as, K, at, L, au, N, j, O, P int32
	var s, Q, R, S, av, T, k, U, V, W, l, X, Y, t, Z, aa int32
	var aw, ab, n, ac, ad, ae, af, ax, ay, az, aA, c int32
	_ = az
	o = 0
	ag = m.G0
	e = ag - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d < o {
		c = o
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto k
	}
	b = 19731580
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if b == 0 {
		c = o
		goto a
	}
	if d != 0 {
		goto l
	}
	c = b
a:
	m.G0 = e + 16
	return c
k:
	if !(-1 < d) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(d) {
		goto m
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	g = ai + d<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if h == ah {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = ak + -1
	Fn2386(m, h)
	a = m.M
	p = h
n:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	f = p
o:
	x = d << 2
	if x == 0 {
		goto p
	}
	base.MemoryFill(m, f+16, int32(0), x)
p:
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	q = f + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	C = f + -4
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | al&3
	D = y + 3824
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	b = f
	goto b
h:
	b = 0
	goto b
q:
	w = Fn4493(m)
	a = m.M
	if w != 0 {
		f = w
		goto o
	}
	goto h
g:
	v = Fn4590(m, 19637168, d)
	a = m.M
	if v != 0 {
		p = v
		goto n
	}
	goto h
m:
	if 536870907 < uint32(d) {
		goto q
	}
	goto g
l:
	an = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+112)))
	r = b + 16
	i = 0
r:
	E = m.T0[ao].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if E == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	F = i + 1
	if d != F {
		r = r + 4
		i = F
		goto r
	}
	c = b
	goto a
s:
	G = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if H == G {
		I = G
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aq
t:
	if I == 0 {
		goto i
	}
	J = 0
	ar = *(*int32)(unsafe.Add(a, _consts[164]))
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if K == J {
		L = J
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = at
u:
	au = Fn4470(m, L, ar)
	a = m.M
	if au != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
	N = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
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
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		c = s
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		c = s
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = s
	goto a
i:
	if i != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
	W = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	t = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		c = t
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		c = t
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = t
	goto a
v:
	S = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	T = av + 88
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	if k == S {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	goto i
w:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if aw != 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
	ab = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ay, 16875467)
	a = m.M
	c = ax
	goto a
x:
	az = Fn2818(m, e+12, i)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = aA
	goto a
}
func Fn8414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, aJ, b, o, I, J, v, w, K, aK, L, x, aL, N, O, aM int32
	var P, e, y, z, aN, c, A, aO, aP, aQ, Q, R, f, aR, S, T int32
	var aS, U, aT, V, W, aU, X, Y, Z, aV, i, aa, ab, ac, p, q int32
	var B, ad, j, aW, aX, aY, ae, aZ, a0, a1, a2, a3, a4, af, a5, ag int32
	var k, a6, l, a7, ah, ai, g, a8, aj, ak, a9, al, ba, am, an, bb int32
	var ao, C, ap, aq, bc, n, D, ar, bd, E, as, r, at, be, bf, au int32
	var bg, av, F, bh, bi, aw, s, ax, ay, G, az, aA, aB, aC, aD, t int32
	var u, aE, aF, H, aG, aH, bj, d, h int32
	_, _ = aU, bb
	aI = 0
	aJ = m.G0
	b = aJ - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	I = o + 200
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		P = o
		e = J
		goto o
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	K = w + 152
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	L = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	if L == v {
		h = v
		goto b
	}
	x = 0
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, w, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+204))) = N
	if N == x {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(O+200)))
	P = O
	e = aM
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	z = b + 28
	aN = m.G0
	c = aN - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if A == 19614240 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if aO&536870912 != 0 {
		goto d
	}
	aP = Fn2866(m, A, 19614240)
	a = m.M
	if aP != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
h:
	m.G0 = c + 16
	if B < 0 {
		d = aI
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ad != 0 {
		d = ad
		goto a
	}
	j = 0
	aW = Fn8418(m, l0, l1, b+28, b+24)
	a = m.M
	if aW < j {
		d = j
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = 148
	ae = *(*int32)(unsafe.Add(a, uint32(aX+aY)))
	aZ = *(*int32)(unsafe.Add(a, _consts[165]))
	if ae == aZ {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a2 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, a0, a1)
	a = m.M
	if -1 < a2 {
		goto i
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	af = a4 + 88
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a3
	ag = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = *(*int32)(unsafe.Add(a, uint32(P+200)))
	a6 = m.G0
	l = a6 - 16
	m.G0 = l
	a7 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a7 != 19646544 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ah != -1 {
		aq = ah
		goto j
	}
q:
	ai = Fn2347(m, k)
	a = m.M
	if ai != -1 {
		aq = ai
		goto j
	}
	g = Fn4477(m)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	if a8 == aj {
		goto r
	}
	Fn4456(m, g)
	a = m.M
	n = -1
c:
	m.G0 = l + 16
	if !(-1 < n) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		D = 16
		ar = b + D
		bd = m.G0
		E = bd - D
		m.G0 = E
		*(*int32)(unsafe.Add(a, uint32(E)+12)) = ar
		Fn4472(m, 16961194, ar, 0)
		a = m.M
		m.G0 = E + D
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if at == 19634640 {
		goto k
	}
	be = Fn2866(m, at, 19634640)
	a = m.M
	if be != 0 {
		goto k
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	au = -1
s:
	if !(-1 < au) {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		bg = m.G0
		av = 16
		F = bg - av
		m.G0 = F
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = b
		Fn4472(m, 16961246, b, 0)
		a = m.M
		m.G0 = F + av
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = bi + 88
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5
	if s == bh {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto e
	}
	Fn2323(m, s)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA != 0 {
		goto l
	}
	Fn2323(m, G)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		d = j
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		d = j
		goto a
	}
	Fn2323(m, r)
	a = m.M
	d = j
a:
	h = d
b:
	m.G0 = b + 32
	return h
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aH
	if aH != 0 {
		goto m
	}
	Fn2323(m, H)
	a = m.M
m:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = bj
	goto a
p:
	aD = o + 200
	t = *(*int32)(unsafe.Add(a, uint32(aD)))
	if t == 0 {
		h = x
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		h = u
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		h = u
		goto b
	}
	Fn2323(m, t)
	a = m.M
	h = u
	goto b
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aQ != 19646544 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Q != -1 {
		Z = Q
		goto n
	}
t:
	R = Fn2347(m, e)
	a = m.M
	if R != -1 {
		Z = R
		goto n
	}
	f = Fn4477(m)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	if aR == S {
		goto u
	}
	Fn4456(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
	goto h
n:
	aV = Fn1934(m, y, e, Z, c+12)
	a = m.M
	if aV != -3 {
		goto v
	}
	p = 0
	q = -1
g:
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	B = q
	goto h
u:
	T = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if T != 19614240 {
		goto w
	}
	V = 17017318
	W = S
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	aU = Fn4454(m, W, V, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
	goto f
w:
	aS = Fn2866(m, T, 19614240)
	a = m.M
	if aS != 0 {
		goto y
	}
	U = 17017359
z:
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	V = U
	W = aT
	goto x
y:
	U = 17017318
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		aa = 0
		p = aa
		q = aa
		goto g
	}
	ab = 1
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		p = i
		q = ab
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	p = i
	q = ab
	goto g
j:
	bc = Fn1970(m, ag, k, aq)
	a = m.M
	n = bc
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if ak != 19614240 {
		goto A
	}
	am = 17017318
	an = aj
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	bb = Fn4454(m, an, am, l)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		n = -1
		goto c
	}
	C = -1
	ap = ao + C
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		n = C
		goto c
	}
	Fn2323(m, g)
	a = m.M
	n = C
	goto c
A:
	a9 = Fn2866(m, ak, 19614240)
	a = m.M
	if a9 != 0 {
		goto C
	}
	al = 17017359
D:
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	am = al
	an = ba
	goto B
C:
	al = 17017318
	goto D
k:
	bf = Fn2689(m, as, r)
	a = m.M
	au = bf
	goto s
}
func Fn8448(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, b, F, aB, i, aC, aD, aE, u, aF, aG, aH, aI, v, N, O int32
	var aJ, P, w, aK, x, aL, aM, aN, aO, y, Q, R, aP, aQ, z, aR int32
	var S, G, H, j, aS, T, U, k, aT, V, W, l, aU, X, Y, Z int32
	var I, aV, c, A, aW, aX, aY, B, n, aZ, aa, ab, o, a0, ac, ad int32
	var p, a1, ae, af, ag, ah, ai, J, a2, d, C, a3, a4, a5, D, f int32
	var g, a6, aj, ak, al, a7, am, a8, an, q, a9, ao, ap, r, ba, aq int32
	var ar, s, bb, as, at, h, bc, bd, be, bf, au, e int32
	var av, bg, aw, bh, ax, E, ay, K, t, L, az, bi, bj int64
	_, _, _, _, _ = aC, aI, aJ, aO, aP
	aA = m.G0
	b = aA - 96
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aB = m.G0
	i = aB - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	av = 1000000000
	aC = Fn9195(m, 0, av, i+8)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aw = base.I64_div_u_s(bg, av)
	m.G0 = i + 16
	bh = base.I64_rem_s(aw, int64(31557600))
	ax = aw - bh
	aD = 0
	aE = m.G0
	u = aE - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, _consts[50])) = aD
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ax
	aF = Fn9377(m, u+8, b+48)
	a = m.M
	if aF != 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, _consts[50]))
	if aG != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
q:
	aH = *(*int32)(unsafe.Add(a, _consts[106]))
	aI = Fn4497(m, aH)
	a = m.M
p:
	m.G0 = u + 16
	v = b + 38
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		goto r
	}
	O = 17032552
s:
	aJ = Fn9543(m, v, O, 9)
	a = m.M
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+9)) = uint8(P)
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aK = m.G0
	x = aK - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, _consts[50])) = P
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ax + 15778800
	aL = Fn9377(m, x+8, b+48)
	a = m.M
	if aL != 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, _consts[50]))
	if aM != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
u:
	aN = *(*int32)(unsafe.Add(a, _consts[106]))
	aO = Fn4497(m, aN)
	a = m.M
t:
	m.G0 = x + 16
	y = b + 28
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		goto v
	}
	R = 17032552
w:
	aP = Fn9543(m, y, R, 9)
	a = m.M
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+9)) = uint8(aQ)
	if uint64(base.I64_extend_i32_s(w)+-172801) < 18446744073709206015 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 18446744073709206014 < uint64(base.I64_extend_i32_s(z)+-172801) {
		goto y
	}
x:
	aR = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn4467(m, aR, 16793753)
	a = m.M
a:
	e = -1
b:
	m.G0 = b + 96
	return e
r:
	O = N
	goto s
v:
	R = Q
	goto w
y:
	S = 0
	G = S - w
	H = S - z
	if H <= G {
		goto z
	}
	j = Fn1784(m, H)
	a = m.M
	aS = Fn5134(m, l0, 16895240, j)
	a = m.M
	if j == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	if aS < 0 {
		goto a
	}
	k = Fn1784(m, G)
	a = m.M
	aT = Fn5134(m, l0, 16895212, k)
	a = m.M
	if k == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	if aT < 0 {
		goto a
	}
	l = Fn1784(m, base.B2i32(z != w))
	a = m.M
	aU = Fn5134(m, l0, 16793398, l)
	a = m.M
	if l == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
e:
	if aU < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Z = 17003267
	I = 0
	aV = m.G0
	c = aV - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	A = Fn5126(m, Z, I)
	a = m.M
	if A < I {
		B = I
		goto f
	}
	if A != 0 {
		goto A
	}
	B = 19619644
f:
	m.G0 = c + 16
	f = B
B:
	g = -1
	a6 = Fn5134(m, l0, 16897853, f)
	a = m.M
	if f == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	if a6 <= -1 {
		goto a
	}
	al = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(a7+88)))
	if am == al {
		an = al
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = a8
C:
	if an != 0 {
		e = g
		goto b
	}
	q = Fn1784(m, 19551288)
	a = m.M
	a9 = Fn5134(m, l0, 16970861, q)
	a = m.M
	if q == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto h
	}
	Fn2323(m, q)
	a = m.M
h:
	if a9 < 0 {
		e = g
		goto b
	}
	r = Fn1784(m, 19551284)
	a = m.M
	ba = Fn5134(m, l0, 16974171, r)
	a = m.M
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	Fn2323(m, r)
	a = m.M
i:
	if ba < 0 {
		e = g
		goto b
	}
	s = Fn1784(m, 11)
	a = m.M
	bb = Fn5134(m, l0, 16955945, s)
	a = m.M
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	Fn2323(m, s)
	a = m.M
j:
	if bb != 0 {
		e = g
		goto b
	}
	h = Fn2774(m, 19919956, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	if h == 0 {
		e = g
		goto b
	}
	bc = Fn2836(m, h)
	a = m.M
	if bc != 0 {
		goto o
	}
	bd = Fn2928(m, h)
	a = m.M
	if 0 <= bd {
		goto o
	}
	au = -1
D:
	if au != 0 {
		e = g
		goto b
	}
	E = 1000000000
	K = E
	L = E
	ay = K
	t = L
E:
	az = base.I64_rem_u_s(ay, t)
	if az != 0 {
		K = t
		L = az
		ay = K
		t = L
		goto E
	}
	bi = base.I64_div_u_s(E, t)
	*(*int64)(unsafe.Add(a, uint32(F+16))) = bi
	bj = base.I64_div_u_s(E, t)
	*(*int64)(unsafe.Add(a, uint32(F+8))) = bj
	e = 0
	goto b
z:
	n = Fn1784(m, G)
	a = m.M
	aZ = Fn5134(m, l0, 16895240, n)
	a = m.M
	if n == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
k:
	if aZ < 0 {
		goto a
	}
	o = Fn1784(m, H)
	a = m.M
	a0 = Fn5134(m, l0, 16895212, o)
	a = m.M
	if o == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	if a0 < 0 {
		goto a
	}
	p = Fn1784(m, base.B2i32(z != w))
	a = m.M
	a1 = Fn5134(m, l0, 16793398, p)
	a = m.M
	if p == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	if a1 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	ag = 17003267
	ah = 16
	ai = b + ah
	J = 0
	a2 = m.G0
	d = a2 - ah
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	C = Fn5126(m, ag, J)
	a = m.M
	if C < J {
		D = J
		goto n
	}
	if C != 0 {
		goto F
	}
	D = 19619644
n:
	m.G0 = d + 16
	f = D
	goto B
A:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	if A == 1 {
		aX = Fn5127(m, c+8, c+4)
		a = m.M
		B = aX
		goto f
	}
	aY = Fn5128(m, c+8, c+4, 0, A)
	a = m.M
	B = aY
	goto f
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a3
	if C == 1 {
		a4 = Fn5127(m, d+8, d+4)
		a = m.M
		D = a4
		goto n
	}
	a5 = Fn5128(m, d+8, d+4, 0, C)
	a = m.M
	D = a5
	goto n
o:
	be = Fn2857(m, h)
	a = m.M
	bf = Fn5134(m, l0, be, h)
	a = m.M
	au = bf
	goto D
}
func Fn8678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, i, E, W, X, Y, Z, f, aa, r, c, ab, ac, j, k, s int32
	var F, t, u, ad, ae, v, af, G, ag, w, H, I, J, l, K, x int32
	var L, n, y, b, o, ah, p, N, z, d, ai, A, O, aj, B, P int32
	var ak, q, g, al, h, Q, am, an, ao, R, C, ap, aq, ar, S, D int32
	var T, as, U, at, au, av, e int32
	_, _, _ = ac, ak, au
	V = m.G0
	i = V - 16
	m.G0 = i
	E = 4
	W = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&E != 0 {
		goto g
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, Z, 16804330)
	a = m.M
	e = Y
a:
	m.G0 = i + 16
	return e
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[166]))
		e = aa
		goto a
	}
	r = f << 2
	c = Fn2579(m, r)
	a = m.M
	if c == 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[1]))
		ac = Fn1228(m, ab)
		a = m.M
		e = 0
		goto a
	}
	if r == 0 {
		goto h
	}
	base.MemoryFill(m, c, int32(0), r)
h:
	if 0 < f {
		goto i
	}
	Fn2582(m, c)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, _consts[166]))
	e = av
	goto a
i:
	j = 0
	k = j
	s = j
	F = j
	t = j
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1+16+k)))
	if u != 19619644 {
		goto l
	}
	w = t
	H = 0
m:
	I = F + H
	J = 1
	l = I + J
	K = s + J
	if f != K {
		k = k + 4
		s = K
		F = l
		t = w
		goto k
	}
	if l < 1 {
		S = l
		goto e
	}
	x = Fn2579(m, l<<2)
	a = m.M
	if x == 0 {
		goto c
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	n = c
	y = L
	b = x
n:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		h = b
		goto o
	}
	if y < w {
		g = b
		goto b
	}
	if b == 0 {
		g = b
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah != 0 {
		goto p
	}
	p = 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(o+p)))
	*(*int32)(unsafe.Add(a, uint32(b+p))) = N
	if N != 0 {
		p = p + 4
		goto q
	}
	g = b
b:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2582(m, al)
	a = m.M
	h = g
o:
	Q = y + 1
	if f != Q {
		n = n + 4
		y = Q
		b = h
		goto n
	}
	Fn2582(m, c)
	a = m.M
	if h != 0 {
		goto r
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, an, 16813817)
	a = m.M
	e = am
	goto a
e:
	D = c
	T = f
s:
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn2582(m, as)
	a = m.M
	U = T + -1
	if U != 0 {
		D = D + 4
		T = U
		goto s
	}
	Fn2582(m, c)
	a = m.M
	if S == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = Fn1228(m, at)
	a = m.M
	e = 0
	goto a
c:
	S = -1
	goto e
t:
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ar, 16895526)
	a = m.M
	goto c
l:
	ad = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&16 == 0 {
		goto t
	}
	v = Fn3334(m, u, i+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+k))) = v
	if v == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af == 47 {
		goto u
	}
	G = t
v:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = G
	H = ag
	goto m
u:
	G = s
	goto v
p:
	z = -1
	d = Fn9555(m, b)
	a = m.M
	ai = Fn9555(m, o)
	a = m.M
	A = I + 0
	if 4096 < uint32(A) {
		q = z
		goto d
	}
	if uint32(A) <= uint32(d) {
		q = z
		goto d
	}
	if uint32(A-d) <= uint32(ai) {
		q = z
		goto d
	}
	switch d {
	case 0:
		P = b
		goto w
	case 1:
		B = d
		goto f
	default:
	}
	O = b + d<<2
	aj = *(*int32)(unsafe.Add(a, uint32(O+-4)))
	if aj == 47 {
		B = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 47
	B = d + 1
f:
	P = b + B<<2
w:
	ak = Fn9554(m, P, o)
	a = m.M
	q = 0
d:
	if -1 < q {
		g = b
		goto b
	}
	Fn2582(m, b)
	a = m.M
	g = 0
	goto b
r:
	ao = m.G0
	R = 16
	C = ao - R
	m.G0 = C
	ap = Fn5853(m, h, -1, C+12)
	a = m.M
	m.G0 = C + R
	aq = Fn3305(m, ap, -1)
	a = m.M
	Fn2582(m, h)
	a = m.M
	e = aq
	goto a
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d3, b, cq, i, A, cr, cs, ct, cu, v, e, j, d4, d5, cv, B int32
	var d6, f, aM, cw, d7, d8, d9, n, w, aN, ea, eb, cx, cy, cz, cA int32
	var ec, ed, k, o, ee, g, cB, cC, cD, p, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, aO, cE, cF, aP, x, ef, cG, cH, eg, cI, cJ, cK, cL, aQ int32
	var l, cM, y, an, eh, h, cN, cO, cP, q, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aR, cQ, cR, aS, z, ei, cS, cT, ej, cU, cV, cW, cX, aT int32
	var ek, el, cY, aU, em int32
	var aV, en, eo, ep, eq, r, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var cZ, c0, c1, c2, C, D, c3, c4, c5, E, c6, c7, c8, F, G, H int64
	var c9, eM, eN, eO, eP, bh, bi, bj, c, bk, bl, da, bm, bn, bo, db int64
	var bp, dc, bq, dd, de, df, br, bs, bt, bu, bv, dg, dh, di, dj, dk int64
	var bw, bx, by, bz, bA, dl, dm, dn, do, dp, bB, bC, bD, bE, bF, dq int64
	var dr, ds, dt, du, eQ, dv, s, t, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, dw, dx, dy, dz, I, J, dA, dB, dC, K, dD, dE, dF, L int64
	var N, O, dG, fc, fd, fe, ff, b1, b2, b3, d, b4, b5, dH, b6, b7 int64
	var b8, dI, b9, dJ, ca, dK, dL, dM, cb, cc, cd, ce, cf, dN, dO, dP int64
	var dQ, dR, cg, ch, ci, cj, ck, dS, dT, dU, dV, dW, cl, cm, cn, co int64
	var cp, dX, dY, dZ, d0, d1, fg, d2, u int64
	_, _, _ = eb, ed, em
	d3 = m.G0
	b = d3 - 224
	m.G0 = b
	cq = (l0 + -8) & 255
	if 6 <= uint32(cq) {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	en = int64(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[167]))))
	eo = base.I64_rem_u_s(aV, en)
	if aV == 0 {
		goto d
	}
	if eo != 0 {
		goto d
	}
	switch l0 + -8 {
	default:
		v = 136
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	}
o:
	base.MemoryCopy(m, b+16, A, int32(200))
	switch l0 + -8 {
	default:
	case 1:
		e = v
		j = 144
		goto a
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	}
	e = v
	j = 136
a:
	d4 = base.I32_rem_u_s(e, j)
	if e == 0 {
		goto e
	}
	if d4 != 0 {
		goto e
	}
	switch l0 + -8 {
	default:
		cv = 136
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	}
w:
	B = i + e - cv
c:
	d6 = m.G0
	f = d6 - 288
	m.G0 = f
	aM = l0 + -8
	cw = aM & 255
	if 6 <= uint32(cw) {
		goto x
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[167]))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[168]))))
	d9 = base.I32_div_u_s(0*d7, d8)
	n = 0
	w = i
	aN = i
y:
	if uint32(d9) <= uint32(n) {
		goto z
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch aM {
	case 0, 5:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(f))) = 16938329
	ea = *(*int32)(unsafe.Add(a, _consts[90]))
	eb = Fn9489(m, ea, 17035231, f)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938329
	ek = *(*int32)(unsafe.Add(a, _consts[90]))
	el = m.G0
	cY = 16
	aU = el - cY
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b
	em = Fn9572(m, ek, 17035231, b)
	a = m.M
	m.G0 = aU + cY
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[168]))))
	eq = base.I64_rem_u_s(aV, ep)
	v = base.I32_wrap_i64(eq)
	goto o
n:
	base.MemoryCopy(m, b+16, A, int32(200))
	cu = 168
	e = cu
	j = cu
	goto a
m:
	base.MemoryCopy(m, b+16, A, int32(200))
	ct = 72
	e = ct
	j = ct
	goto a
l:
	base.MemoryCopy(m, b+16, A, int32(200))
	cs = 104
	e = cs
	j = cs
	goto a
k:
	base.MemoryCopy(m, b+16, A, int32(200))
	cr = 144
	e = cr
	j = cr
	goto a
r:
	e = v
	j = 168
	goto a
q:
	e = v
	j = 72
	goto a
p:
	e = v
	j = 104
	goto a
e:
	d5 = base.I32_rem_u_s(e, base.I32_wrap_i64(int64(base.Ui64(int64(150256350695560))>>(uint(base.I64_extend_i32_u(l0<<3+-64)&248)%64)))&248)
	cv = d5
	goto w
v:
	B = i + e + -168
	goto c
u:
	B = i + e + -72
	goto c
t:
	B = i + e + -104
	goto c
s:
	B = i + e + -144
	goto c
F:
	Fn8798(m, l0, b+16, B, e)
	a = m.M
	if l0&14 != 12 {
		goto G
	}
	k = b + 16
	if l0 == 13 {
		goto H
	}
	o = 168
I:
	ee = m.G0
	g = ee - 768
	m.G0 = g
	if uint32(l3) < uint32(o) {
		goto J
	}
	cB = base.I32_div_u_s(l3, o)
	cC = 1
	if uint32(cC) < uint32(cB) {
		goto K
	}
	cD = cC
L:
	p = g + 456
	P = b + 208
	Q = b + 168
	R = b + 128
	S = b + 88
	T = b + 200
	U = b + 160
	V = b + 120
	W = b + 80
	X = b + 192
	Y = b + 152
	Z = b + 112
	aa = b + 72
	ab = b + 184
	ac = b + 144
	ad = b + 104
	ae = b + 64
	af = b + 176
	ag = b + 136
	ah = b + 96
	ai = b + 56
	aj = b + 48
	ak = b + 24
	al = b + 32
	am = b + 40
	aO = 0
M:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(p))) = r
	cE = 256
	cF = g + cE
	base.MemoryCopy(m, cF, k, int32(200))
	base.MemoryCopy(m, g+512, cF, cE)
	if o == 0 {
		goto N
	}
	base.MemoryCopy(m, l2+aO*o, g+512, o)
N:
	er = *(*int64)(unsafe.Add(a, uint32(P)))
	es = *(*int64)(unsafe.Add(a, uint32(Q)))
	et = *(*int64)(unsafe.Add(a, uint32(R)))
	eu = *(*int64)(unsafe.Add(a, uint32(S)))
	ev = *(*int64)(unsafe.Add(a, uint32(T)))
	ew = *(*int64)(unsafe.Add(a, uint32(U)))
	ex = *(*int64)(unsafe.Add(a, uint32(V)))
	ey = *(*int64)(unsafe.Add(a, uint32(W)))
	ez = *(*int64)(unsafe.Add(a, uint32(X)))
	eA = *(*int64)(unsafe.Add(a, uint32(Y)))
	eB = *(*int64)(unsafe.Add(a, uint32(Z)))
	eC = *(*int64)(unsafe.Add(a, uint32(aa)))
	eD = *(*int64)(unsafe.Add(a, uint32(ab)))
	eE = *(*int64)(unsafe.Add(a, uint32(ac)))
	eF = *(*int64)(unsafe.Add(a, uint32(ad)))
	eG = *(*int64)(unsafe.Add(a, uint32(ae)))
	eH = *(*int64)(unsafe.Add(a, uint32(af)))
	eI = *(*int64)(unsafe.Add(a, uint32(ag)))
	eJ = *(*int64)(unsafe.Add(a, uint32(ah)))
	eK = *(*int64)(unsafe.Add(a, uint32(ai)))
	eL = *(*int64)(unsafe.Add(a, uint32(k)))
	aW = er
	aX = es
	aY = et
	aZ = eu
	a0 = ev
	a1 = ew
	a2 = ex
	a3 = ey
	a4 = ez
	a5 = eA
	a6 = eB
	a7 = eC
	a8 = eD
	a9 = eE
	ba = eF
	bb = eG
	bc = eH
	bd = eI
	be = eJ
	bf = eK
	bg = eL
	aP = 0
O:
	cZ = *(*int64)(unsafe.Add(a, uint32(aj)))
	c0 = aZ ^ cZ ^ aY ^ aX ^ aW
	c1 = *(*int64)(unsafe.Add(a, uint32(ak)))
	c2 = bb ^ c1 ^ ba ^ a9 ^ a8
	C = 1
	D = c0 ^ base.I64_rotl(c2, C)
	*(*int64)(unsafe.Add(a, uint32(af))) = D ^ bc
	*(*int64)(unsafe.Add(a, uint32(ag))) = D ^ bd
	*(*int64)(unsafe.Add(a, uint32(ah))) = D ^ be
	*(*int64)(unsafe.Add(a, uint32(ai))) = D ^ bf
	*(*int64)(unsafe.Add(a, uint32(k))) = D ^ bg
	c3 = *(*int64)(unsafe.Add(a, uint32(al)))
	c4 = a7 ^ c3 ^ a6 ^ a5 ^ a4
	c5 = bf ^ bg ^ be ^ bd ^ bc
	E = base.I64_rotl(c4, C) ^ c5
	*(*int64)(unsafe.Add(a, uint32(ab))) = E ^ a8
	*(*int64)(unsafe.Add(a, uint32(ac))) = E ^ a9
	*(*int64)(unsafe.Add(a, uint32(ad))) = E ^ ba
	*(*int64)(unsafe.Add(a, uint32(ae))) = E ^ bb
	c6 = E ^ c1
	*(*int64)(unsafe.Add(a, uint32(ak))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(am)))
	c8 = a3 ^ c7 ^ a2 ^ a1 ^ a0
	F = base.I64_rotl(c8, C) ^ c2
	*(*int64)(unsafe.Add(a, uint32(X))) = F ^ a4
	*(*int64)(unsafe.Add(a, uint32(Y))) = F ^ a5
	*(*int64)(unsafe.Add(a, uint32(Z))) = F ^ a6
	*(*int64)(unsafe.Add(a, uint32(aa))) = F ^ a7
	*(*int64)(unsafe.Add(a, uint32(al))) = F ^ c3
	G = base.I64_rotl(c0, C) ^ c4
	*(*int64)(unsafe.Add(a, uint32(T))) = G ^ a0
	*(*int64)(unsafe.Add(a, uint32(U))) = G ^ a1
	*(*int64)(unsafe.Add(a, uint32(V))) = G ^ a2
	*(*int64)(unsafe.Add(a, uint32(W))) = G ^ a3
	*(*int64)(unsafe.Add(a, uint32(am))) = G ^ c7
	H = c8 ^ base.I64_rotl(c5, C)
	*(*int64)(unsafe.Add(a, uint32(aj))) = cZ ^ H
	*(*int64)(unsafe.Add(a, uint32(S))) = H ^ aZ
	*(*int64)(unsafe.Add(a, uint32(R))) = H ^ aY
	*(*int64)(unsafe.Add(a, uint32(Q))) = H ^ aX
	*(*int64)(unsafe.Add(a, uint32(P))) = aW ^ H
	x = -96
	c9 = c6
P:
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	cG = 3
	cH = k + ef<<(uint(cG)%32)
	eM = *(*int64)(unsafe.Add(a, uint32(cH)))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(x)+uint32(_consts[170]))))
	*(*int64)(unsafe.Add(a, uint32(cH))) = base.I64_rotl(c9, eN)
	eg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	cI = k + eg<<(uint(cG)%32)
	eO = *(*int64)(unsafe.Add(a, uint32(cI)))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(x)+uint32(_consts[172]))))
	*(*int64)(unsafe.Add(a, uint32(cI))) = base.I64_rotl(eM, eP)
	cJ = x + 8
	if cJ != 0 {
		x = cJ
		c9 = eO
		goto P
	}
	bh = *(*int64)(unsafe.Add(a, uint32(aj)))
	bi = *(*int64)(unsafe.Add(a, uint32(ak)))
	bj = *(*int64)(unsafe.Add(a, uint32(k)))
	c = -1
	*(*int64)(unsafe.Add(a, uint32(aj))) = bh ^ bi&(bj^c)
	bk = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am))) = bj&(bh^c) ^ bk
	bl = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(al))) = bh&(bk^c) ^ bl
	*(*int64)(unsafe.Add(a, uint32(ak))) = bi ^ bk&(bl^c)
	da = bj ^ bl&(bi^c)
	*(*int64)(unsafe.Add(a, uint32(k))) = da
	bm = *(*int64)(unsafe.Add(a, uint32(aa)))
	bn = *(*int64)(unsafe.Add(a, uint32(ae)))
	bo = *(*int64)(unsafe.Add(a, uint32(ai)))
	db = bm&(bn^c) ^ bo
	*(*int64)(unsafe.Add(a, uint32(ai))) = db
	bp = *(*int64)(unsafe.Add(a, uint32(W)))
	dc = bn ^ bp&(bm^c)
	*(*int64)(unsafe.Add(a, uint32(ae))) = dc
	bq = *(*int64)(unsafe.Add(a, uint32(S)))
	dd = bm ^ bq&(bp^c)
	*(*int64)(unsafe.Add(a, uint32(aa))) = dd
	de = bp ^ bo&(bq^c)
	*(*int64)(unsafe.Add(a, uint32(W))) = de
	df = bq ^ bn&(bo^c)
	*(*int64)(unsafe.Add(a, uint32(S))) = df
	br = *(*int64)(unsafe.Add(a, uint32(Z)))
	bs = *(*int64)(unsafe.Add(a, uint32(V)))
	bt = *(*int64)(unsafe.Add(a, uint32(R)))
	bu = *(*int64)(unsafe.Add(a, uint32(ad)))
	bv = *(*int64)(unsafe.Add(a, uint32(ah)))
	dg = bt ^ bu&(bv^c)
	*(*int64)(unsafe.Add(a, uint32(R))) = dg
	dh = bs ^ bv&(bt^c)
	*(*int64)(unsafe.Add(a, uint32(V))) = dh
	di = br ^ bt&(bs^c)
	*(*int64)(unsafe.Add(a, uint32(Z))) = di
	dj = bu ^ bs&(br^c)
	*(*int64)(unsafe.Add(a, uint32(ad))) = dj
	dk = bv ^ br&(bu^c)
	*(*int64)(unsafe.Add(a, uint32(ah))) = dk
	bw = *(*int64)(unsafe.Add(a, uint32(Y)))
	bx = *(*int64)(unsafe.Add(a, uint32(U)))
	by = *(*int64)(unsafe.Add(a, uint32(Q)))
	bz = *(*int64)(unsafe.Add(a, uint32(ac)))
	bA = *(*int64)(unsafe.Add(a, uint32(ag)))
	dl = by ^ bz&(bA^c)
	*(*int64)(unsafe.Add(a, uint32(Q))) = dl
	dm = bx ^ bA&(by^c)
	*(*int64)(unsafe.Add(a, uint32(U))) = dm
	dn = bw ^ by&(bx^c)
	*(*int64)(unsafe.Add(a, uint32(Y))) = dn
	do = bz ^ bx&(bw^c)
	*(*int64)(unsafe.Add(a, uint32(ac))) = do
	dp = bA ^ bw&(bz^c)
	*(*int64)(unsafe.Add(a, uint32(ag))) = dp
	bB = *(*int64)(unsafe.Add(a, uint32(X)))
	bC = *(*int64)(unsafe.Add(a, uint32(T)))
	bD = *(*int64)(unsafe.Add(a, uint32(P)))
	bE = *(*int64)(unsafe.Add(a, uint32(ab)))
	bF = *(*int64)(unsafe.Add(a, uint32(af)))
	dq = bD ^ bE&(bF^c)
	*(*int64)(unsafe.Add(a, uint32(P))) = dq
	dr = bC ^ bF&(bD^c)
	*(*int64)(unsafe.Add(a, uint32(T))) = dr
	ds = bB ^ bD&(bC^c)
	*(*int64)(unsafe.Add(a, uint32(X))) = ds
	dt = bE ^ bC&(bB^c)
	*(*int64)(unsafe.Add(a, uint32(ab))) = dt
	du = bF ^ bB&(bE^c)
	*(*int64)(unsafe.Add(a, uint32(af))) = du
	eQ = *(*int64)(unsafe.Add(a, uint32(aP<<3)+uint32(_consts[169])))
	dv = eQ ^ da
	*(*int64)(unsafe.Add(a, uint32(k))) = dv
	cK = aP + 1
	if cK != 24 {
		aW = dq
		aX = dl
		aY = dg
		aZ = df
		a0 = dr
		a1 = dm
		a2 = dh
		a3 = de
		a4 = ds
		a5 = dn
		a6 = di
		a7 = dd
		a8 = dt
		a9 = do
		ba = dj
		bb = dc
		bc = du
		bd = dp
		be = dk
		bf = db
		bg = dv
		aP = cK
		goto O
	}
	cL = aO + 1
	if cL != cD {
		aO = cL
		goto M
	}
J:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(g)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+200)) = s
	base.MemoryCopy(m, g, k, int32(200))
	aQ = base.I32_rem_u_s(l3, o)
	if aQ == 0 {
		goto Q
	}
	base.MemoryCopy(m, l2+l3-aQ, g, aQ)
Q:
	m.G0 = g + 768
R:
	m.G0 = b + 224
	return
z:
	m.G0 = f + 288
	goto F
x:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16938329
	ec = *(*int32)(unsafe.Add(a, _consts[90]))
	ed = Fn9489(m, ec, 17035231, f+16)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8797(m, f+32, b+16)
	a = m.M
	n = n + 1
	w = w + 136
	aN = aN + 144
	goto y
S:
	base.MemoryCopy(m, f+32, w, int32(136))
	goto b
f:
	base.MemoryCopy(m, f+32, cA, int32(168))
	goto b
E:
	cA = i + n*168
	goto f
g:
	base.MemoryCopy(m, f+32, cz, int32(72))
	goto b
D:
	cz = i + n*72
	goto g
h:
	base.MemoryCopy(m, f+32, cy, int32(104))
	goto b
C:
	cy = i + n*104
	goto h
i:
	base.MemoryCopy(m, f+32, cx, int32(144))
	goto b
B:
	cx = aN
	goto i
A:
	switch aM {
	default:
		goto S
	case 1:
		cx = i + n*136
		goto i
	case 2:
		goto T
	case 3:
		goto U
	case 4:
	}
	cA = w
	goto f
U:
	cz = w
	goto g
T:
	cy = w
	goto h
G:
	l = b + 16
	cM = (l0 + -8) & 255
	y = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[168]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[173]))))
	eh = m.G0
	h = eh - 768
	m.G0 = h
	if uint32(an) < uint32(y) {
		goto V
	}
	cN = base.I32_div_u_s(an, y)
	cO = 1
	if uint32(cO) < uint32(cN) {
		goto W
	}
	cP = cO
X:
	q = h + 456
	ao = b + 208
	ap = b + 168
	aq = b + 128
	ar = b + 88
	as = b + 200
	at = b + 160
	au = b + 120
	av = b + 80
	aw = b + 192
	ax = b + 152
	ay = b + 112
	az = b + 72
	aA = b + 184
	aB = b + 144
	aC = b + 104
	aD = b + 64
	aE = b + 176
	aF = b + 136
	aG = b + 96
	aH = b + 56
	aI = b + 48
	aJ = b + 24
	aK = b + 32
	aL = b + 40
	aR = 0
Y:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(q))) = t
	cQ = 256
	cR = h + cQ
	base.MemoryCopy(m, cR, l, int32(200))
	base.MemoryCopy(m, h+512, cR, cQ)
	if y == 0 {
		goto Z
	}
	base.MemoryCopy(m, l2+aR*y, h+512, y)
Z:
	eR = *(*int64)(unsafe.Add(a, uint32(ao)))
	eS = *(*int64)(unsafe.Add(a, uint32(ap)))
	eT = *(*int64)(unsafe.Add(a, uint32(aq)))
	eU = *(*int64)(unsafe.Add(a, uint32(ar)))
	eV = *(*int64)(unsafe.Add(a, uint32(as)))
	eW = *(*int64)(unsafe.Add(a, uint32(at)))
	eX = *(*int64)(unsafe.Add(a, uint32(au)))
	eY = *(*int64)(unsafe.Add(a, uint32(av)))
	eZ = *(*int64)(unsafe.Add(a, uint32(aw)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ax)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ay)))
	e2 = *(*int64)(unsafe.Add(a, uint32(az)))
	e3 = *(*int64)(unsafe.Add(a, uint32(aA)))
	e4 = *(*int64)(unsafe.Add(a, uint32(aB)))
	e5 = *(*int64)(unsafe.Add(a, uint32(aC)))
	e6 = *(*int64)(unsafe.Add(a, uint32(aD)))
	e7 = *(*int64)(unsafe.Add(a, uint32(aE)))
	e8 = *(*int64)(unsafe.Add(a, uint32(aF)))
	e9 = *(*int64)(unsafe.Add(a, uint32(aG)))
	fa = *(*int64)(unsafe.Add(a, uint32(aH)))
	fb = *(*int64)(unsafe.Add(a, uint32(l)))
	bG = eR
	bH = eS
	bI = eT
	bJ = eU
	bK = eV
	bL = eW
	bM = eX
	bN = eY
	bO = eZ
	bP = e0
	bQ = e1
	bR = e2
	bS = e3
	bT = e4
	bU = e5
	bV = e6
	bW = e7
	bX = e8
	bY = e9
	bZ = fa
	b0 = fb
	aS = 0
aa:
	dw = *(*int64)(unsafe.Add(a, uint32(aI)))
	dx = bJ ^ dw ^ bI ^ bH ^ bG
	dy = *(*int64)(unsafe.Add(a, uint32(aJ)))
	dz = bV ^ dy ^ bU ^ bT ^ bS
	I = 1
	J = dx ^ base.I64_rotl(dz, I)
	*(*int64)(unsafe.Add(a, uint32(aE))) = J ^ bW
	*(*int64)(unsafe.Add(a, uint32(aF))) = J ^ bX
	*(*int64)(unsafe.Add(a, uint32(aG))) = J ^ bY
	*(*int64)(unsafe.Add(a, uint32(aH))) = J ^ bZ
	*(*int64)(unsafe.Add(a, uint32(l))) = J ^ b0
	dA = *(*int64)(unsafe.Add(a, uint32(aK)))
	dB = bR ^ dA ^ bQ ^ bP ^ bO
	dC = bZ ^ b0 ^ bY ^ bX ^ bW
	K = base.I64_rotl(dB, I) ^ dC
	*(*int64)(unsafe.Add(a, uint32(aA))) = K ^ bS
	*(*int64)(unsafe.Add(a, uint32(aB))) = K ^ bT
	*(*int64)(unsafe.Add(a, uint32(aC))) = K ^ bU
	*(*int64)(unsafe.Add(a, uint32(aD))) = K ^ bV
	dD = K ^ dy
	*(*int64)(unsafe.Add(a, uint32(aJ))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aL)))
	dF = bN ^ dE ^ bM ^ bL ^ bK
	L = base.I64_rotl(dF, I) ^ dz
	*(*int64)(unsafe.Add(a, uint32(aw))) = L ^ bO
	*(*int64)(unsafe.Add(a, uint32(ax))) = L ^ bP
	*(*int64)(unsafe.Add(a, uint32(ay))) = L ^ bQ
	*(*int64)(unsafe.Add(a, uint32(az))) = L ^ bR
	*(*int64)(unsafe.Add(a, uint32(aK))) = L ^ dA
	N = base.I64_rotl(dx, I) ^ dB
	*(*int64)(unsafe.Add(a, uint32(as))) = N ^ bK
	*(*int64)(unsafe.Add(a, uint32(at))) = N ^ bL
	*(*int64)(unsafe.Add(a, uint32(au))) = N ^ bM
	*(*int64)(unsafe.Add(a, uint32(av))) = N ^ bN
	*(*int64)(unsafe.Add(a, uint32(aL))) = N ^ dE
	O = dF ^ base.I64_rotl(dC, I)
	*(*int64)(unsafe.Add(a, uint32(aI))) = dw ^ O
	*(*int64)(unsafe.Add(a, uint32(ar))) = O ^ bJ
	*(*int64)(unsafe.Add(a, uint32(aq))) = O ^ bI
	*(*int64)(unsafe.Add(a, uint32(ap))) = O ^ bH
	*(*int64)(unsafe.Add(a, uint32(ao))) = bG ^ O
	z = -96
	dG = dD
ab:
	ei = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	cS = 3
	cT = l + ei<<(uint(cS)%32)
	fc = *(*int64)(unsafe.Add(a, uint32(cT)))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(z)+uint32(_consts[170]))))
	*(*int64)(unsafe.Add(a, uint32(cT))) = base.I64_rotl(dG, fd)
	ej = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	cU = l + ej<<(uint(cS)%32)
	fe = *(*int64)(unsafe.Add(a, uint32(cU)))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(z)+uint32(_consts[172]))))
	*(*int64)(unsafe.Add(a, uint32(cU))) = base.I64_rotl(fc, ff)
	cV = z + 8
	if cV != 0 {
		z = cV
		dG = fe
		goto ab
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(aI)))
	b2 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l)))
	d = -1
	*(*int64)(unsafe.Add(a, uint32(aI))) = b1 ^ b2&(b3^d)
	b4 = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = b3&(b1^d) ^ b4
	b5 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = b1&(b4^d) ^ b5
	*(*int64)(unsafe.Add(a, uint32(aJ))) = b2 ^ b4&(b5^d)
	dH = b3 ^ b5&(b2^d)
	*(*int64)(unsafe.Add(a, uint32(l))) = dH
	b6 = *(*int64)(unsafe.Add(a, uint32(az)))
	b7 = *(*int64)(unsafe.Add(a, uint32(aD)))
	b8 = *(*int64)(unsafe.Add(a, uint32(aH)))
	dI = b6&(b7^d) ^ b8
	*(*int64)(unsafe.Add(a, uint32(aH))) = dI
	b9 = *(*int64)(unsafe.Add(a, uint32(av)))
	dJ = b7 ^ b9&(b6^d)
	*(*int64)(unsafe.Add(a, uint32(aD))) = dJ
	ca = *(*int64)(unsafe.Add(a, uint32(ar)))
	dK = b6 ^ ca&(b9^d)
	*(*int64)(unsafe.Add(a, uint32(az))) = dK
	dL = b9 ^ b8&(ca^d)
	*(*int64)(unsafe.Add(a, uint32(av))) = dL
	dM = ca ^ b7&(b8^d)
	*(*int64)(unsafe.Add(a, uint32(ar))) = dM
	cb = *(*int64)(unsafe.Add(a, uint32(ay)))
	cc = *(*int64)(unsafe.Add(a, uint32(au)))
	cd = *(*int64)(unsafe.Add(a, uint32(aq)))
	ce = *(*int64)(unsafe.Add(a, uint32(aC)))
	cf = *(*int64)(unsafe.Add(a, uint32(aG)))
	dN = cd ^ ce&(cf^d)
	*(*int64)(unsafe.Add(a, uint32(aq))) = dN
	dO = cc ^ cf&(cd^d)
	*(*int64)(unsafe.Add(a, uint32(au))) = dO
	dP = cb ^ cd&(cc^d)
	*(*int64)(unsafe.Add(a, uint32(ay))) = dP
	dQ = ce ^ cc&(cb^d)
	*(*int64)(unsafe.Add(a, uint32(aC))) = dQ
	dR = cf ^ cb&(ce^d)
	*(*int64)(unsafe.Add(a, uint32(aG))) = dR
	cg = *(*int64)(unsafe.Add(a, uint32(ax)))
	ch = *(*int64)(unsafe.Add(a, uint32(at)))
	ci = *(*int64)(unsafe.Add(a, uint32(ap)))
	cj = *(*int64)(unsafe.Add(a, uint32(aB)))
	ck = *(*int64)(unsafe.Add(a, uint32(aF)))
	dS = ci ^ cj&(ck^d)
	*(*int64)(unsafe.Add(a, uint32(ap))) = dS
	dT = ch ^ ck&(ci^d)
	*(*int64)(unsafe.Add(a, uint32(at))) = dT
	dU = cg ^ ci&(ch^d)
	*(*int64)(unsafe.Add(a, uint32(ax))) = dU
	dV = cj ^ ch&(cg^d)
	*(*int64)(unsafe.Add(a, uint32(aB))) = dV
	dW = ck ^ cg&(cj^d)
	*(*int64)(unsafe.Add(a, uint32(aF))) = dW
	cl = *(*int64)(unsafe.Add(a, uint32(aw)))
	cm = *(*int64)(unsafe.Add(a, uint32(as)))
	cn = *(*int64)(unsafe.Add(a, uint32(ao)))
	co = *(*int64)(unsafe.Add(a, uint32(aA)))
	cp = *(*int64)(unsafe.Add(a, uint32(aE)))
	dX = cn ^ co&(cp^d)
	*(*int64)(unsafe.Add(a, uint32(ao))) = dX
	dY = cm ^ cp&(cn^d)
	*(*int64)(unsafe.Add(a, uint32(as))) = dY
	dZ = cl ^ cn&(cm^d)
	*(*int64)(unsafe.Add(a, uint32(aw))) = dZ
	d0 = co ^ cm&(cl^d)
	*(*int64)(unsafe.Add(a, uint32(aA))) = d0
	d1 = cp ^ cl&(co^d)
	*(*int64)(unsafe.Add(a, uint32(aE))) = d1
	fg = *(*int64)(unsafe.Add(a, uint32(aS<<3)+uint32(_consts[169])))
	d2 = fg ^ dH
	*(*int64)(unsafe.Add(a, uint32(l))) = d2
	cW = aS + 1
	if cW != 24 {
		bG = dX
		bH = dS
		bI = dN
		bJ = dM
		bK = dY
		bL = dT
		bM = dO
		bN = dL
		bO = dZ
		bP = dU
		bQ = dP
		bR = dK
		bS = d0
		bT = dV
		bU = dQ
		bV = dJ
		bW = d1
		bX = dW
		bY = dR
		bZ = dI
		b0 = d2
		aS = cW
		goto aa
	}
	cX = aR + 1
	if cX != cP {
		aR = cX
		goto Y
	}
V:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(h)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+200)) = u
	base.MemoryCopy(m, h, l, int32(200))
	aT = base.I32_rem_u_s(an, y)
	if aT == 0 {
		goto ac
	}
	base.MemoryCopy(m, l2+an-aT, h, aT)
ac:
	m.G0 = h + 768
	goto R
H:
	o = 136
	goto I
K:
	cD = cB
	goto L
W:
	cP = cN
	goto X
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, f, g, d, z, h, e, A, i, b, B, c, C, k, j int32
	var l, n int32
	var o, p, q, r, s, t, u, v, w, D, E, F, G, H, I, J int64
	var K, L, N int64
	x = l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(int32(1)))
	d = Fn9578(m, g)
	a = m.M
	if d == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if z&3 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, d, int32(0), g)
a:
	if d == 0 {
		n = 0
		goto d
	}
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	e = Fn9578(m, h)
	a = m.M
	if e == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4))))
	if A&3 == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), h)
b:
	if e == 0 {
		goto f
	}
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	b = Fn9578(m, i)
	a = m.M
	if b == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if B&3 == 0 {
		goto c
	}
	if i == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), i)
c:
	if b != 0 {
		goto g
	}
	Fn9581(m, e)
	a = m.M
f:
	Fn9581(m, d)
	a = m.M
	return 0
h:
	Fn9581(m, e)
	a = m.M
	Fn9581(m, b)
	a = m.M
	Fn9581(m, d)
	a = m.M
	return 0
d:
	return n
g:
	c = Fn9578(m, 24)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	if f != 0 {
		goto i
	}
	o = 0
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	if f == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, d, l2, f)
e:
	p = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b+120))) = p
	q = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b+112))) = q
	r = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b+104))) = r
	s = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b+96))) = s
	t = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b+88))) = t
	u = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b+80))) = u
	v = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b+72))) = v
	w = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(b+64))) = w
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = 8
	D = *(*int64)(unsafe.Add(a, uint32(k+j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int64)(unsafe.Add(a, uint32(l+j)))
	F = *(*int64)(unsafe.Add(a, uint32(k)))
	G = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = t
	H = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = H ^ u
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b+j))) = I ^ v
	*(*int64)(unsafe.Add(a, uint32(b+56))) = E ^ p
	*(*int64)(unsafe.Add(a, uint32(b+48))) = G ^ q
	*(*int64)(unsafe.Add(a, uint32(b+40))) = D ^ r
	*(*int64)(unsafe.Add(a, uint32(b+32))) = F ^ s
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l0))))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(f)<<8 | J | K<<16 | L<<24 | N<<32 ^ w
	n = c
	goto d
i:
	o = 128
	goto j
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, g, e, l, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, h, n, o, f, b, i, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, j, p, q, c, d int32
	k = 1
	g = l2 - l1
	if !(k <= g) {
		return -1
	}
	e = 0
	l = l0 + 72
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l+r))))
	switch s + -5 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		c = l1
		d = e
	case 17, 19:
		h = k
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
b:
	n = l1 + h
	o = l2 - n
	if 1 <= o {
		goto g
	}
	return -20
f:
	if 4 <= uint32(g) {
		goto h
	}
	return -2
e:
	if 3 <= uint32(g) {
		goto i
	}
	return -2
d:
	if g == 1 {
		return -2
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if u != 0 {
		c = l1
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if w == 0 {
		c = l1
		d = e
		goto a
	}
	h = 2
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if y != 0 {
		c = l1
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if A == 0 {
		c = l1
		d = e
		goto a
	}
	h = 3
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if C != 0 {
		c = l1
		d = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if E == 0 {
		c = l1
		d = e
		goto a
	}
	h = 4
	goto b
g:
	f = 0
	b = n
	i = o
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l+F))))
	switch G + -5 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		c = b
		d = f
		goto a
	case 4, 5, 6, 16, 25, 27, 31:
	case 17, 19, 20, 21, 22:
		j = 1
		goto c
	}
	c = b
	d = 20
	goto a
n:
	return -20
c:
	p = b + j
	q = l2 - p
	if 0 < q {
		b = p
		i = q
		goto j
	}
	goto n
m:
	if 4 <= uint32(i) {
		goto o
	}
	return -2
l:
	if 3 <= uint32(i) {
		goto p
	}
	return -2
k:
	if i == 1 {
		return -2
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if I != 0 {
		c = b
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if K == 0 {
		c = b
		d = f
		goto a
	}
	j = 2
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if N != 0 {
		c = b
		d = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if P == 0 {
		c = b
		d = f
		goto a
	}
	j = 3
	goto c
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if R != 0 {
		c = b
		d = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if T == 0 {
		c = b
		d = f
		goto a
	}
	j = 4
	goto c
}
