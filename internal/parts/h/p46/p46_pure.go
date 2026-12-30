//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45"
	"math"
	"unsafe"
)

func Fn84(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var k, l, z, d, j, ay, A, B, az, C, D, b, E, aA, F, aB int32
	var G, aC, aD, aE, aF, H, I, J, aG, aH, K, aI, u, c, aJ, L int32
	var v, N, aK, aL, O, aM, P, Q, aN, aO, aP, R, aQ, e, g, n int32
	var S, T, U, aR, V, w, W, X, aS, aT, Y, aU, Z, aV, aa, aW int32
	var x, ab, aX, aY, ac, aZ, a0, a1, y, ad, a2, a3, ae, a4, f, a5 int32
	var af, ag, ah, o, ai, aj, h, ak, p, al, am, q, an, ao, r, ap int32
	var aq, s, ar, as, t, at, au, a6, a7, av, aw, ax int32
	var i int64
	_, _ = ay, aD
	if l6 != 0 {
		goto q
	}
	l = 0
r:
	z = 0
	d = Fn460(m)
	a = m.M
	if d == z {
		D = z
		goto k
	}
	j = Fn2579(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto s
	}
	Fn461(m, d)
	a = m.M
	ay = Fn4493(m)
	a = m.M
	b = 0
l:
	if b != 0 {
		goto t
	}
	E = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if F == E {
		G = E
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = aB
u:
	if G == 0 {
		goto v
	}
	Fn490(m, l2)
	a = m.M
	return 0
q:
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	l = int32(uint32(k)>>8)&2 | int32(uint32(k)>>7)&16 | int32(uint32(k)>>17)&32 | int32(uint32(k)>>6)&320
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l & 32
	if l5 != 0 {
		goto c
	}
	if l4 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aE == 0 {
		goto c
	}
	aF = Fn3444(m, l2, 16978997)
	a = m.M
	if aF != 0 {
		goto w
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1
w:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b+2284))) = l2
	I = 16942191
	J = Fn9540(m, I)
	a = m.M
	if -1 < J {
		goto y
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aH, 16876201)
	a = m.M
	u = aG
z:
	*(*int32)(unsafe.Add(a, uint32(b+2288))) = u
	if u == 0 {
		goto a
	}
	c = Fn2579(m, 116)
	a = m.M
	if c != 0 {
		goto A
	}
	aJ = Fn4493(m)
	a = m.M
	e = aJ
m:
	if e == 0 {
		goto a
	}
	g = Fn83(m, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if n == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	U = e + 16
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if aR < 1 {
		goto B
	}
	V = 0
	w = V
	W = V
C:
	X = 4
	aS = *(*int32)(unsafe.Add(a, uint32(e+X)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+w)))
	Fn2582(m, aT)
	a = m.M
	Y = W + 1
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if Y < aU {
		w = w + X
		W = Y
		goto C
	}
B:
	Z = 4
	aV = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	Fn2582(m, aV)
	a = m.M
	aa = e + 80
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aW == 0 {
		goto D
	}
	x = Z
	ab = 0
E:
	aX = *(*int32)(unsafe.Add(a, uint32(e+72)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+x)))
	Fn2582(m, aY)
	a = m.M
	ac = ab + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ac) < uint32(aZ) {
		x = x + 8
		ab = ac
		goto E
	}
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(e+72)))
	Fn2582(m, a0)
	a = m.M
	Fn2582(m, e)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if a1 == 0 {
		h = g
		goto b
	}
	if l8 == 0 {
		h = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if y == 0 {
		h = g
		goto b
	}
	if g == 0 {
		h = g
		goto b
	}
	ad = Fn9540(m, y)
	a = m.M
	if -1 < ad {
		goto F
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a3, 16876201)
	a = m.M
	f = a2
G:
	*(*int32)(unsafe.Add(a, uint32(l8))) = f
	if f == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l9+8)))
	af = Fn1701(m, a5, f)
	a = m.M
	if af < 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	if -1 < af {
		h = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l8)))
	if o == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto a
	}
	Fn2323(m, o)
	a = m.M
a:
	h = 0
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if ak == 0 {
		goto H
	}
	Fn2582(m, ak)
	a = m.M
H:
	p = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if p == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto f
	}
	Fn2323(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if q == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto g
	}
	Fn2323(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if r == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if s == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto i
	}
	Fn2323(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if t == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto j
	}
	Fn2323(m, t)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if a6 != 0 {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if a7 == 0 {
		goto n
	}
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == 0 {
		goto n
	}
	Fn2582(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if aw == 0 {
		goto J
	}
	Fn2582(m, aw)
	a = m.M
J:
	ax = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ax == 0 {
		goto K
	}
	Fn2582(m, ax)
	a = m.M
K:
	Fn2582(m, b)
	a = m.M
	return h
k:
	b = D
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(d+460))) = l5
	*(*int32)(unsafe.Add(a, uint32(d+456))) = l4
	A = 36
	*(*int32)(unsafe.Add(a, uint32(d+A))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = j + 1024
	*(*int32)(unsafe.Add(a, uint32(d+4))) = j
	*(*int32)(unsafe.Add(a, uint32(d+8))) = j
	if l4|l5 != 0 {
		goto L
	}
	B = A
M:
	*(*int32)(unsafe.Add(a, uint32(d+2748))) = B
	if l3 == 0 {
		goto o
	}
	az = Fn9540(m, l3)
	a = m.M
	C = Fn492(m, l3, az, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+2700))) = C
	if C != 0 {
		goto N
	}
	Fn461(m, d)
	a = m.M
	b = 0
	goto l
L:
	B = 35
	goto M
o:
	D = d
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(d+2692))) = 2
	goto o
v:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = Fn1228(m, aC)
	a = m.M
	return 0
y:
	K = 0
	aI = Fn3308(m, I, J, 1, K, K)
	a = m.M
	u = aI
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c+32))) = -1
	*(*int64)(unsafe.Add(a, uint32(c+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+2740))) = int32(uint32(l)>>6) & 1
	L = 4
	v = c + L
	N = Fn2579(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if N == 0 {
		goto p
	}
	aK = Fn2580(m, 1, 36)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if aM != 0 {
		goto O
	}
	Fn2582(m, O)
	a = m.M
p:
	Fn2582(m, c)
	a = m.M
	aQ = Fn4493(m)
	a = m.M
	e = aQ
	goto m
O:
	P = Fn2579(m, 80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c+76))) = 10
	*(*int32)(unsafe.Add(a, uint32(c+72))) = P
	if P == 0 {
		Q = c + 4
		aN = *(*int32)(unsafe.Add(a, uint32(Q)))
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		Fn2582(m, aO)
		a = m.M
		aP = *(*int32)(unsafe.Add(a, uint32(Q)))
		Fn2582(m, aP)
		a = m.M
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l7
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c+8))) = i
	*(*int64)(unsafe.Add(a, uint32(c+44))) = i
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l9
	*(*int64)(unsafe.Add(a, uint32(c+52))) = i
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c+60))) = R
	*(*int64)(unsafe.Add(a, uint32(c+100))) = i
	*(*int32)(unsafe.Add(a, uint32(c+92))) = R
	*(*int64)(unsafe.Add(a, uint32(c+84))) = i
	*(*int32)(unsafe.Add(a, uint32(c+68))) = 15
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l
	*(*int64)(unsafe.Add(a, uint32(c+108))) = i
	e = c
	goto m
F:
	ae = 0
	a4 = Fn3308(m, y, ad, 1, ae, ae)
	a = m.M
	f = a4
	goto G
}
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
	Fn4478(m, b+44, b+40, b+36)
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
	bN = Fn4469(m)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn87(m, l0, bQ, J, bO, J, aG, 16927563, b)
	a = m.M
c:
	Fn462(m, b+4)
	a = m.M
	bR = Fn4469(m)
	a = m.M
	if bR == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4])))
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
	Fn2323(m, s)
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
	Fn2323(m, t)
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
	Fn2323(m, u)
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
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = 16784221
	aY = m.G0
	j = aY - 16
	m.G0 = j
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ == d {
		goto u
	}
	a0 = Fn4469(m)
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
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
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
	bd = Fn89(m, l0, bb, ad, af, ad, 0, 16927563, c)
	a = m.M
	m.G0 = z + 16
	goto a
q:
	O = 0
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if P == O {
		Q = O
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aV
A:
	aW = Fn4470(m, Q, aT)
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
	bA = *(*int32)(unsafe.Add(a, _consts[3]))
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
	bE = Fn89(m, l0, bA, bB, aA, bC, aC, 16781910, av)
	a = m.M
	m.G0 = H + 16
	goto i
w:
	if 1 < uint32(y+-5) {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	if y == 5 {
		goto K
	}
	D = 16791400
L:
	h = 0
	bp = m.G0
	p = bp - 16
	m.G0 = p
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq == h {
		goto M
	}
	br = Fn4469(m)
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
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = 16877155
	be = m.G0
	n = be - 16
	m.G0 = n
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == f {
		goto O
	}
	bg = Fn4469(m)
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
	D = 16791420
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
	Fn4455(m, bU, bV, bW)
	a = m.M
	goto b
}
func Fn170(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b, B, C, d, h, D, E, aD, F, G, H, I, aE, o, aF int32
	var J, i, aG, aH, aI, p, aJ, K, aK, L, N, aL, O, aM, aN, aO int32
	var q, aP, P, aQ, Q, R, e, S, T, aR, j, aS, aT, U, r, aU int32
	var V, aV, aW, f, W, s, t, X, aX, k, aY, aZ, a0, Y, Z, a1 int32
	var aa, a2, ab, a3, ac, a4, ad, a5, a6, a7, u, a8, ae, a9, af, v int32
	var ba, ag, bb, bc, bd, w, be, ah, bf, ai, aj, ak, bg, bh, bi, x int32
	var bj, al, bk, am, an, ao, ap, bl, bm, bn, aq, ar, bo, l, bp, bq int32
	var as, y, br, at, bs, bt, g, au, z, A, av, bu, n, bv, bw, bx int32
	var aw, ax, by, ay, bz, az, bA, aA, c, aB, bB int32
	_, _, _, _ = aU, a1, br, by
	aC = m.G0
	b = aC - 16
	m.G0 = b
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto j
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		c = o
		goto a
	}
	J = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != aG {
		p = i
		goto k
	}
	aH = Fn64(m, l0)
	a = m.M
	if aH < 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aI
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aJ+p<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if aK != 700 {
		L = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	L = K
m:
	N = L
n:
	if N == 0 {
		goto c
	}
	aL = Fn171(m, l0)
	a = m.M
	if aL == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != aM {
		q = O
		goto o
	}
	aN = Fn64(m, l0)
	a = m.M
	if aN < 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aO
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aP+q<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if aQ != 4 {
		Q = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	Q = P
q:
	R = Q
r:
	if R == 0 {
		goto c
	}
	e = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = 17030867
	aR = m.G0
	j = aR - 16
	m.G0 = j
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS == e {
		goto s
	}
	aT = Fn4469(m)
	a = m.M
	if aT != 0 {
		goto h
	}
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	r = 0
	aU = Fn89(m, l0, S, r, r, r, -1, T, e)
	a = m.M
h:
	m.G0 = j + 16
	aa = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if ab == aa {
		ac = aa
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = a3
u:
	if ac == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
a:
	aB = l0 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bB + -1
	m.G0 = b + 16
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aE, 16891482)
	a = m.M
	goto g
j:
	h = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(d+788)))
	E = 8192
	if uint32(D+E) < uint32(h) {
		I = 0
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if aD != 0 {
		G = 1
		H = D
		goto w
	}
	Fn4007(m, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d+788)))
	G = base.B2i32(uint32(h) <= uint32(F+E))
	H = F
w:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(h))
v:
	m.G0 = h
	if I == 0 {
		goto g
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		c = o
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ad != a5 {
		u = ad
		goto x
	}
	a6 = Fn64(m, l0)
	a = m.M
	if a6 < 0 {
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = a7
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(a8+u<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a9 != 700 {
		af = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	af = ae
z:
	v = af
A:
	if v == 0 {
		goto b
	}
	ba = Fn171(m, l0)
	a = m.M
	if ba == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != bb {
		w = ag
		goto B
	}
	bc = Fn64(m, l0)
	a = m.M
	if bc < 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bd
B:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(be+w<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bf != 11 {
		ai = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	ai = ah
D:
	aj = ai
E:
	if aj == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ak != bg {
		x = ak
		goto F
	}
	bh = Fn64(m, l0)
	a = m.M
	if bh < 0 {
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bi
F:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bj+x<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if bk != 4 {
		am = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	am = al
H:
	an = am
I:
	if an == 0 {
		goto b
	}
	ao = 0
	ap = 5
	bl = Fn68(m, ao, ap, l0, ap)
	a = m.M
	if bl == ao {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = 0
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = 16934372
	bo = m.G0
	l = bo - 16
	m.G0 = l
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp == bn {
		goto J
	}
	bq = Fn4469(m)
	a = m.M
	if bq != 0 {
		goto i
	}
J:
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	y = 0
	br = Fn89(m, l0, aq, y, y, y, -1, ar, b)
	a = m.M
i:
	m.G0 = l + 16
	ay = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if az == ay {
		aA = ay
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = bA
L:
	if aA == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto r
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if V != 0 {
		f = V
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+(U+-1)<<2)))
	f = aW
M:
	W = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if W != -1 {
		goto N
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != X {
		goto O
	}
	k = 0
d:
	aY = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	aZ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	Y = aY + 1
	if Y != 0 {
		goto P
	}
	Z = -1
Q:
	a1 = Fn89(m, l0, S, aZ, k, a0, Z, T, e)
	a = m.M
	goto h
N:
	k = W + 1
	goto d
O:
	if X == 0 {
		k = t - 0
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s+2708)))
	k = t - aX
	goto d
P:
	Z = Y
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	c = o
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = 0
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = 0
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = 0
	goto I
K:
	at = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if at != 0 {
		g = at
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+(as+-1)<<2)))
	g = bt
R:
	au = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if au != -1 {
		goto S
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != av {
		goto T
	}
	n = 0
e:
	bv = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	bw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bx = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aw = bv + 1
	if aw != 0 {
		goto U
	}
	ax = -1
V:
	by = Fn89(m, l0, aq, bw, n, bx, ax, ar, b)
	a = m.M
	goto i
S:
	n = au + 1
	goto e
T:
	if av == 0 {
		n = A - 0
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z+2708)))
	n = A - bu
	goto e
U:
	ax = aw
	goto V
}
func Fn202(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, g, k, D, E, ap, F, G, H, I, aq, l, ar, h, as int32
	var at, au, av, J, aw, ax, K, L, ay, az, n, aA, o, aB, aC, aD int32
	var aE, N, O, aF, aG, aH, P, r, Q, aI, aJ, aK, s, aL, aM, aN int32
	var R, b, S, aO, T, U, aP, aQ, aR, t, aS, V, aT, W, X, p int32
	var aU, Y, u, aV, v, Z, w, aa, ab, i, aW, aX, aY, x, aZ, a0 int32
	var a1, e, a2, y, ac, f, z, A, ad, a3, ae, a4, a5, a6, a7, a8 int32
	var af, ag, ah, a9, ai, ba, bb, j, bc, c, aj, q, bd, ak, be, al int32
	var bf, am, bg, an, d, ao, bh int32
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		d = l
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != as {
		goto g
	}
	at = Fn64(m, l0)
	a = m.M
	if -1 < at {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	d = 0
a:
	ao = l0 + 88
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh + -1
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aq, 16891482)
	a = m.M
	goto f
n:
	k = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(g+788)))
	E = 8192
	if uint32(D+E) < uint32(k) {
		I = 0
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if ap != 0 {
		G = 1
		H = D
		goto q
	}
	Fn4007(m, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g+788)))
	G = base.B2i32(uint32(k) <= uint32(F+E))
	H = F
q:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(k))
p:
	m.G0 = k
	if I == 0 {
		goto f
	}
	goto e
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(av+h<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(J+12)))
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto r
	}
	ay = Fn5331(m)
	a = m.M
	az = Fn4006(m, ay, 1)
	a = m.M
	if az == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	n = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		b = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != aB {
		goto h
	}
	aC = Fn64(m, l0)
	a = m.M
	if -1 < aC {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
i:
	b = 0
b:
	S = l0 + 88
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aO + -1
	if b == 0 {
		goto j
	}
	T = 12
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	if U != aP {
		t = U
		goto u
	}
	aQ = Fn64(m, l0)
	a = m.M
	if aQ < 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = aR
u:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aS+t<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if aT != T {
		W = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	W = V
w:
	X = W
x:
	if X == 0 {
		goto j
	}
	p = Fn256(m, l0)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto c
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if au != 0 {
		d = l
		goto a
	}
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		d = l
		goto a
	}
	an = Fn171(m, l0)
	a = m.M
	if an != 0 {
		d = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto c
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aE+o<<2)))
	O = 16
	aF = *(*int32)(unsafe.Add(a, uint32(N+O)))
	aG = *(*int32)(unsafe.Add(a, uint32(N+12)))
	aH = Fn70(m, l0, O)
	a = m.M
	if aH == 0 {
		goto k
	}
	P = Fn210(m, l0)
	a = m.M
	if P == 0 {
		goto k
	}
	r = Fn76(m, l0)
	a = m.M
	if r == 0 {
		b = n
		goto b
	}
	Q = 20
	aI = *(*int32)(unsafe.Add(a, uint32(r+Q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r+24)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	s = Fn3794(m, P, 1, aG, aF, aI, aJ, aK)
	a = m.M
	if s == 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL == 0 {
		b = s
		goto b
	}
z:
	aM = Fn4469(m)
	a = m.M
	if aM == 0 {
		b = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		b = n
		goto b
	}
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		b = n
		goto b
	}
	R = Fn171(m, l0)
	a = m.M
	if R != 0 {
		b = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	X = 0
	goto x
y:
	Y = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u+-1 < Y {
		i = Y
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = u<<2 + aV + -4
	Z = u
A:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aa+-4) < 3 {
		goto B
	}
	if aa != 0 {
		i = w
		goto l
	}
B:
	ab = Z + -1
	if 0 < ab {
		v = v + -4
		Z = ab
		goto A
	}
	i = w
l:
	if i == 0 {
		d = l
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aX = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if p != 0 {
		goto C
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = Fn3888(m, 1, aY)
	a = m.M
	if x != 0 {
		goto D
	}
	j = 0
d:
	if j != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
E:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn5197(m, bc, 36)
	a = m.M
	if c != 0 {
		goto F
	}
	q = 0
G:
	if q == 0 {
		goto H
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd == 0 {
		d = q
		goto a
	}
H:
	ak = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(be+88)))
	if al == ak {
		am = ak
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bf
I:
	if am == 0 {
		d = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn3888(m, a0+1, a1)
	a = m.M
	if e != 0 {
		goto J
	}
	j = 0
	goto d
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b
	j = x
	goto d
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = b
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y < 2 {
		goto m
	}
	if y == 2 {
		ag = 1
		goto K
	}
	ac = y + -1
	f = 4
	z = 0
L:
	A = 4
	ad = e + A
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = p + A
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+f+-4)))
	*(*int32)(unsafe.Add(a, uint32(a3+f))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+f)))
	*(*int32)(unsafe.Add(a, uint32(a6+f+A))) = a8
	af = z + 2
	if ac&-2 != af {
		f = f + 8
		z = af
		goto L
	}
	if ac&1 == 0 {
		goto m
	}
	ag = z + 3
K:
	ah = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	ai = ag << 2
	ba = *(*int32)(unsafe.Add(a, uint32(p+ah)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+ai+-4)))
	*(*int32)(unsafe.Add(a, uint32(a9+ai))) = bb
m:
	j = e
	goto d
F:
	aj = 28
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aW
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = aX
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aw
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	q = c
	goto G
}
func Fn241(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, e, i, z, A, ai, B, C, D, E, aj, ak, f, al, F int32
	var am, an, k, ao, G, ap, aq, ar, H, I, as, at, au, J, K, l int32
	var n, L, av, aw, ax, ay, az, aA, aB, o, aC, aD, p, N, aE, aF int32
	var aG, aH, aI, aJ, O, aK, aL, P, j, Q, aM, aN, aO, q, aP, R int32
	var aQ, S, T, r, U, s, aR, t, V, u, W, X, g, Y, aS, aT int32
	var aU, aV, aW, b, h, aX, Z, aY, aa, aZ, ab, a0, a1, ac, ad, a2 int32
	var a3, ae, a4, af, a5, a6, v, a7, w, a8, a9, d, ag, ba, c, ah int32
	var bb int32
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != al {
		k = 0
		goto m
	}
	F = 0
	am = Fn64(m, l0)
	a = m.M
	if am < F {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	k = an
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(ao+f<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ar == 0 {
		P = k
		goto o
	}
	if k != 0 {
		goto e
	}
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto p
	}
	as = Fn5331(m)
	a = m.M
	at = Fn4006(m, as, 1)
	a = m.M
	if at == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if au != 0 {
		goto b
	}
	J = l0 + 8
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = Fn70(m, l0, 16)
	a = m.M
	if l == 0 {
		goto h
	}
	n = Fn221(m, l0)
	a = m.M
	if n == 0 {
		goto h
	}
	L = 0
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(n+28)))
	az = *(*int32)(unsafe.Add(a, uint32(n+32)))
	Fn198(m, l0, av, aw, ax, ay, az, 16975521, L)
	a = m.M
	aA = Fn4469(m)
	a = m.M
	if aA == L {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	O = l0 + 88
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	P = aL
o:
	j = 0
	if P != 0 {
		c = j
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != aM {
		q = Q
		goto r
	}
	aN = Fn64(m, l0)
	a = m.M
	if aN < 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aO
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aP+q<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aQ != 16 {
		S = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	S = R
t:
	T = S
u:
	if T == 0 {
		goto i
	}
	r = Fn165(m, l0)
	a = m.M
	if r == 0 {
		goto i
	}
	U = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s+-1 < U {
		g = U
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = s<<2 + aR + -4
	V = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(W+-4) < 3 {
		goto w
	}
	if W != 0 {
		g = u
		goto j
	}
w:
	X = V + -1
	if 0 < X {
		t = t + -4
		V = X
		goto v
	}
	g = u
j:
	if g == 0 {
		c = j
		goto a
	}
	Y = 20
	aS = *(*int32)(unsafe.Add(a, uint32(g+Y)))
	aT = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	if r != 0 {
		goto x
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aW, 16927810)
	a = m.M
	h = aV
k:
	if h == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aX == 0 {
		c = h
		goto a
	}
y:
	Z = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if aa == Z {
		ab = Z
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aZ
z:
	if ab == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	c = 0
a:
	ah = l0 + 88
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + -1
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aj, 16891482)
	a = m.M
	goto g
l:
	i = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(e+788)))
	A = 8192
	if uint32(z+A) < uint32(i) {
		E = 0
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ai != 0 {
		C = 1
		D = z
		goto B
	}
	Fn4007(m, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	C = base.B2i32(uint32(i) <= uint32(B+A))
	D = B
B:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(i))
A:
	m.G0 = i
	if E == 0 {
		goto g
	}
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = F
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB != 0 {
		goto b
	}
	o = Fn70(m, l0, 16)
	a = m.M
	if o == 0 {
		goto c
	}
	aC = Fn165(m, l0)
	a = m.M
	if aC == 0 {
		goto c
	}
	aD = Fn70(m, l0, 22)
	a = m.M
	if aD == 0 {
		goto c
	}
	p = Fn165(m, l0)
	a = m.M
	if p == 0 {
		goto c
	}
	N = 0
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aI = *(*int32)(unsafe.Add(a, uint32(p+32)))
	Fn198(m, l0, aE, aF, aG, aH, aI, 16880050, N)
	a = m.M
	aJ = Fn4469(m)
	a = m.M
	if aJ == N {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if a0 == 0 {
		c = j
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		c = j
		goto a
	}
	ac = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	if ad == 4000 {
		goto C
	}
	a2 = Fn5331(m)
	a = m.M
	a3 = Fn4006(m, a2, 1)
	a = m.M
	if a3 == 0 {
		goto D
	}
C:
	Fn95(m, l0)
	a = m.M
D:
	ae = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		d = ae
		goto d
	}
	af = l0 + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	a6 = Fn70(m, l0, 16)
	a = m.M
	if a6 == 0 {
		goto E
	}
	v = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn88(m, l0, a7, v, 16862359, v)
	a = m.M
	if w == v {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		d = w
		goto d
	}
F:
	a9 = Fn4469(m)
	a = m.M
	if a9 == 0 {
		d = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
d:
	ag = l0 + 88
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba + -1
	if d != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = 0
	goto u
x:
	b = Fn5197(m, aU, 36)
	a = m.M
	if b == 0 {
		h = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aT
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aS
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = r
	h = b
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(af))) = a5
	d = ae
	goto d
}
func Fn321(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, e, k, z, A, af, B, C, D, E, ag, l, ah, n, ai int32
	var aj, ak, al, F, am, G, an, H, ao, ap, aq, I, J, ar, K, as int32
	var at, L, au, av, o, p, N, aw, ax, ay, q, az, c, aA, aB, O int32
	var P, aC, aD, Q, aE, aF, aG, aH, R, f, aI, aJ, S, aK, aL, aM int32
	var r, aN, T, aO, U, V, s, W, t, aP, u, X, v, Y, Z, g int32
	var aQ, aR, w, aa, aS, aT, aU, aV, aW, b, h, aX, i, aY, aZ, a0 int32
	var a1, j, a2, ab, a3, ac, a4, ad, d, ae, a5 int32
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ah != 0 {
		d = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != ai {
		goto h
	}
	aj = Fn64(m, l0)
	a = m.M
	if -1 < aj {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
i:
	d = 0
a:
	ae = l0 + 88
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5 + -1
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ag, 16891482)
	a = m.M
	goto g
n:
	k = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(e+788)))
	A = 8192
	if uint32(z+A) < uint32(k) {
		E = 0
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if af != 0 {
		C = 1
		D = z
		goto q
	}
	Fn4007(m, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	C = base.B2i32(uint32(k) <= uint32(B+A))
	D = B
q:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(k))
p:
	m.G0 = k
	if E == 0 {
		goto g
	}
	goto f
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(al+n<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(F+16)))
	G = 12
	an = *(*int32)(unsafe.Add(a, uint32(F+G)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if H != ao {
		I = H
		goto r
	}
	ap = Fn64(m, l0)
	a = m.M
	if ap < 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = aq
r:
	J = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ar+I<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if as != 1 {
		o = J
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = Fn793(m, at)
	a = m.M
	if L != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
j:
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != aw {
		q = N
		goto u
	}
	ax = Fn64(m, l0)
	a = m.M
	if ax < 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = ay
u:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(az+q<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 1 {
		R = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	O = Fn793(m, aB)
	a = m.M
	if O != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
d:
	if f == 0 {
		goto b
	}
	aI = Fn205(m, l0)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aK {
		r = S
		goto x
	}
	aL = Fn64(m, l0)
	a = m.M
	if aL < 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aM
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aN+r<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(T)))
	if aO != 22 {
		U = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	U = T
z:
	V = U
A:
	if V == 0 {
		goto b
	}
	s = Fn165(m, l0)
	a = m.M
	if s == 0 {
		goto b
	}
	W = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t+-1 < W {
		g = W
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = t<<2 + aP + -4
	X = t
B:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(Y+-4) < 3 {
		goto C
	}
	if Y != 0 {
		g = v
		goto l
	}
C:
	Z = X + -1
	if 0 < Z {
		u = u + -4
		X = Z
		goto B
	}
	g = v
l:
	if g == 0 {
		d = l
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aR = *(*int32)(unsafe.Add(a, uint32(g+20)))
	w = Fn110(m, l0, f, 2)
	a = m.M
	if w != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
D:
	aa = 12
	aS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if w != 0 {
		goto E
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aU, 16823007)
	a = m.M
	h = aT
e:
	aX = m.G0
	i = aX - 16
	m.G0 = i
	if h != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
m:
	m.G0 = i + 16
	if j == 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		d = j
		goto a
	}
G:
	ab = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if ac == ab {
		ad = ab
		goto H
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = a4
H:
	if ad == 0 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak != 0 {
		d = l
		goto a
	}
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
	goto j
c:
	p = o
	goto j
t:
	au = Fn9534(m, L, 16894119)
	a = m.M
	if au != 0 {
		o = J
		goto c
	}
	av = Fn74(m, l0)
	a = m.M
	o = av
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto d
k:
	f = R
	goto d
w:
	P = Fn75(m, l0, O)
	a = m.M
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		f = 0
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = 20
	aE = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	aH = Fn3795(m, P, 1, aC, aD, aE, aF, aG)
	a = m.M
	R = aH
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto A
E:
	if s == 0 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aW, 16822967)
		a = m.M
		h = aV
		goto e
	}
	b = Fn5197(m, aS, 48)
	a = m.M
	if b == 0 {
		h = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aR
	*(*int32)(unsafe.Add(a, uint32(b+36))) = am
	*(*int32)(unsafe.Add(a, uint32(b+32))) = an
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
	h = b
	goto e
F:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if aa <= aY {
		j = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = 16813678
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = Fn88(m, l0, a0, aZ, 16842889, i)
	a = m.M
	j = a1
	goto m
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
	Fn5245(m, 16794901, 17018182)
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
	G = Fn793(m, at)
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
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, am, 16891482)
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
	Fn4007(m, c)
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
	v = 19666912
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
	az = Fn3795(m, H, 1, au, av, aw, ax, ay)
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
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aB, 16891482)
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
	Fn4007(m, e)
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
func Fn374(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, c, f, q, r, ad, s, t, u, v, ae, af, w, g, ag int32
	var ah, ai, i, aj, x, ak, y, z, j, al, A, am, B, an, C, D int32
	var ao, E, k, ap, d, h, F, G, aq, H, I, J, K, ar, as, L int32
	var at, au, av, l, aw, N, ax, O, b, ay, P, az, aA, Q, R, aB int32
	var S, aC, n, T, U, V, W, aD, X, aE, Y, aF, Z, aa, aG, e int32
	var aH, ab, ac int32
	_ = aD
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		e = 0
		goto a
	}
	w = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != ag {
		i = g
		goto i
	}
	ah = Fn64(m, l0)
	a = m.M
	if ah < 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ai
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(aj+i<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if ak != 22 {
		y = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	y = x
k:
	z = y
l:
	if z == 0 {
		goto e
	}
	j = Fn165(m, l0)
	a = m.M
	if j == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al == 0 {
		e = j
		goto a
	}
	A = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if B == A {
		C = A
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = an
m:
	if C == 0 {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
n:
	e = 0
a:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ab = e
	ac = aH
o:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ac + -1
	return ab
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ae, 16891482)
	a = m.M
	goto d
h:
	f = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = 8192
	if uint32(q+r) < uint32(f) {
		v = 0
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if ad != 0 {
		t = 1
		u = q
		goto q
	}
	Fn4007(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c+788)))
	t = base.B2i32(uint32(f) <= uint32(s+r))
	u = s
q:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(f))
p:
	m.G0 = f
	if v == 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	D = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ao == D {
		e = D
		goto a
	}
	E = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ap != 0 {
		ab = 0
		ac = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = k + 1
	if k == 4000 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto r
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto l
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != at {
		l = L
		goto s
	}
	au = Fn64(m, l0)
	a = m.M
	if au < 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = av
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aw+l<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if ax != 22 {
		O = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	O = N
u:
	b = O
v:
	if b == 0 {
		goto b
	}
	ay = Fn66(m, 1, 31, l0)
	a = m.M
	if ay == 0 {
		goto b
	}
	P = 0
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = 16
	R = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	aB = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aC = m.G0
	n = aC - Q
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	T = -5
	if R == T {
		goto w
	}
	U = R + 1
x:
	V = -5
	if S == V {
		goto y
	}
	W = S + 1
z:
	aD = Fn89(m, l0, az, aA, U, aB, W, 16862577, P)
	a = m.M
	m.G0 = n + 16
	X = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if Y == X {
		Z = X
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aF
A:
	if Z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	aa = l0 + 88
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + -1
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ar, 16891482)
	a = m.M
	goto g
r:
	h = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(d+788)))
	G = 8192
	if uint32(F+G) < uint32(h) {
		K = 0
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if aq != 0 {
		I = 1
		J = F
		goto C
	}
	Fn4007(m, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d+788)))
	I = base.B2i32(uint32(h) <= uint32(H+G))
	J = H
C:
	K = I & base.B2i32(uint32(J+-16384) <= uint32(h))
B:
	m.G0 = h
	if K == 0 {
		goto g
	}
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto v
w:
	U = T
	goto x
y:
	W = V
	goto z
}
func Fn540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if C != 19620436 {
		f = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < D {
		e = b
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = E
	if E != 0 {
		e = b
		goto c
	}
	Fn2323(m, 19620436)
	a = m.M
	e = b
c:
	if e != 0 {
		goto k
	}
	return 19620436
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
	if y != 19620436 {
		f = y
		goto a
	}
	L = 0
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < z {
		b = L
		goto b
	}
	A = 0
	B = z + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = B
	if B != 0 {
		b = A
		goto b
	}
	Fn2323(m, 19620436)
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
	n = base.B2i32(d == 19638760)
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
	if F != 19620436 {
		f = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	if !(G <= 1073741823) {
		return 19620436
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = H
	if H != 0 {
		f = 19620436
		goto a
	}
	I = 19620436
	Fn2323(m, I)
	a = m.M
	f = I
	goto a
}
func Fn834(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, u, 16876467)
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
	if v != 19575216 {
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
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, x, 16876467)
		a = m.M
		return w
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[0]))
		z = Fn1228(m, y)
		a = m.M
		return z
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = l + 1
h:
	Fn2386(m, c)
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
func Fn889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, aS, L, aT, b, N, aU, d, O, aV, aW, aX, aY, aZ, a0, y int32
	var P, Q, R, S, o, T, U, V, W, a1, a2, a3, a4, a5, a6, p int32
	var q, a7, a8, X, Y, z, k, Z, aa, r, ab, ac, s, a9, ba, A int32
	var ad, ae, af, ag, ah, ai, B, aj, bb, ak, bc, al, e, am, bd, be int32
	var an, l, ao, ap, aq, C, bf, ar, as, at, au, D, t, n, av, E int32
	var F, aw, G, H, ax, ay, bg, az, aA, aB, u, I, aC, aD, v, g int32
	var aE, aF, bh, c, bi, w, bj, bk, bl, bm, bn, aG, bo, aH, bp, bq int32
	var aI, br, bs, h, aJ, aK, aL, aM, aN, bt, f, x, bu, J, aO, bv int32
	var bw, bx, aP, aQ, K, aR, by, bz, i int32
	_, _, _, _, _, _, _, _ = a0, a4, bn, br, bv, bw, by, bz
	j = m.G0
	aS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aS+64)))
	if L != 0 {
		goto u
	}
	aT = m.G0
	b = aT - 32
	m.G0 = b
	N = l1 + 4
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if aU != 19619052 {
		goto b
	}
	d = Fn2268(m, l1)
	a = m.M
	if d != 0 {
		goto v
	}
	Fn4460(m, l0)
	a = m.M
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[10]))
	a4 = Fn4459(m, l0, a3, 16904090, b)
	a = m.M
d:
	m.G0 = b + 32
	m.G0 = j
	return 0
u:
	if l3 != 0 {
		goto w
	}
	e = 19731580
h:
	if e != 0 {
		goto x
	}
	m.G0 = j
	return 0
v:
	O = Fn2340(m, l1, d, b+28)
	a = m.M
	if -1 < O {
		goto y
	}
	Fn4460(m, l0)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
y:
	if O == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aW = Fn2373(m, aV)
	a = m.M
	if aW == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	a0 = Fn4459(m, l0, aZ, 16977571, b+16)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	if Q != 0 {
		goto j
	}
	Fn2323(m, y)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
	goto d
x:
	am = 0
	if l4 != 0 {
		goto z
	}
	v = am
	g = 0
f:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(aE) <= uint32(j) {
		goto k
	}
	if uint32(j) < uint32(aE+-16384) {
		goto k
	}
	aF = 16796784
	bh = m.G0
	c = bh - 112
	m.G0 = c
	bi = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(c) < uint32(bi) {
		goto A
	}
	w = l0 + 44
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if bj != 0 {
		aH = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	bl = base.I32_div_s(bk-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bl
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	bn = Fn4459(m, l0, bm, 16832682, c+16)
	a = m.M
	aG = -1
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bo + aG
	aH = aG
B:
	m.G0 = c + 112
	if aH != 0 {
		h = 0
		goto C
	}
k:
	bs = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, g)
	a = m.M
	h = bs
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	if g == v {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	aN = 0
	bt = m.G0
	f = bt - 64
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if h != 0 {
		goto D
	}
	if x == 0 {
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if bu != 0 {
		i = 0
		goto a
	}
E:
	J = 0
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	if l1 == J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	bv = Fn4459(m, l0, aO, 16854222, f+16)
	a = m.M
	i = J
a:
	m.G0 = f + 64
	m.G0 = j
	return i
w:
	if -1 < l3 {
		goto G
	}
	Fn4503(m, 16937735, 40)
	a = m.M
m:
	al = 0
H:
	e = al
	goto h
n:
	Z = 0
	aa = l3
	r = Z
	ab = Z
I:
	ac = 1
	s = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	if ab&ac != 0 {
		A = ac
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+85))))
	A = int32(uint32(ba&64) >> 6)
J:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
K:
	*(*int32)(unsafe.Add(a, uint32(k+r+16))) = s
	ae = aa + -1
	if ae != 0 {
		aa = ae
		r = r + 4
		ab = A
		goto I
	}
	if A == 0 {
		al = k
		goto H
	}
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	B = k + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	aj = k + -4
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | bb&3
	ak = af + 3824
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bc + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	e = k
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = -1
	k = z
	goto n
G:
	if 20 < uint32(l3) {
		goto L
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[13]))
	p = a6 + l3<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if q == a5 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = a8 + -1
	Fn2386(m, q)
	a = m.M
	z = q
	goto o
M:
	Y = Fn4493(m)
	a = m.M
	if Y != 0 {
		k = Y
		goto n
	}
	goto m
p:
	X = Fn4590(m, 19637168, l3)
	a = m.M
	if X != 0 {
		z = X
		goto o
	}
	goto m
L:
	if 536870907 < uint32(l3) {
		goto M
	}
	goto p
z:
	bd = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if be&32 != 0 {
		v = l4
		g = l4
		goto f
	}
	an = 0
	l = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if l == an {
		v = am
		g = an
		goto f
	}
	ao = l4 + 16
	ap = 1
	if l < ap {
		D = ap
		goto q
	}
	aq = l
	C = ao
N:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	as = 19646544
	at = base.B2i32(ar == as)
	if ar != as {
		D = at
		goto q
	}
	au = aq + -1
	if au != 0 {
		aq = au
		C = C + 4
		goto N
	}
	D = at
q:
	t = 0
	n = Fn1944(m, l, D)
	a = m.M
	if n == t {
		u = t
		goto c
	}
	if l < 1 {
		goto r
	}
	av = 4
	E = ao
	F = l2 + l3<<2
	aw = l
O:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
P:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ay + 1
Q:
	bg = Fn1946(m, n, H, G)
	a = m.M
	if -1 < bg {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		u = t
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		u = t
		goto c
	}
	Fn2323(m, n)
	a = m.M
	I = 0
S:
	if I != 0 {
		v = l4
		g = I
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto s
	}
	Fn2323(m, e)
	a = m.M
s:
	m.G0 = j
	return 0
c:
	I = u
	goto S
r:
	u = n
	goto c
R:
	aB = aw + -1
	if aB != 0 {
		E = E + av
		F = F + av
		aw = aB
		goto O
	}
	goto r
A:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF
	bq = base.I32_div_s(bp-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	aI = c + 32
	br = Fn9512(m, aI, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if x == 0 {
		i = h
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if bx == 0 {
		i = h
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto t
	}
	Fn2323(m, h)
	a = m.M
t:
	K = 0
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	if l1 == K {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l1
	by = Fn4489(m, l0, aR, 16794399, f+48)
	a = m.M
	i = K
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	bw = Fn4459(m, l0, aO, 16854176, f)
	a = m.M
	i = J
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aN
	bz = Fn4489(m, l0, aR, 16794356, f+32)
	a = m.M
	i = K
	goto a
}
func Fn893(m *base.Module, l0 int32, l1 int32) {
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
	if ae != 19619052 {
		goto a
	}
	af = m.G0
	g = af - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 19619052 {
		goto k
	}
	ag = Fn2866(m, s, 19619052)
	a = m.M
	if ag != 0 {
		goto k
	}
	ah = Fn4492(m)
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
	Fn2323(m, h)
	a = m.M
a:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	X = 0
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, l)
	a = m.M
e:
	f = Fn3324(m, 16904090, b)
	a = m.M
	if f == 0 {
		goto f
	}
	Fn4458(m, l0, ay, f)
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
	Fn2323(m, f)
	a = m.M
f:
	m.G0 = q + 16
g:
	m.G0 = b + 32
	return
m:
	z = Fn2340(m, l1, c, b+28)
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
	Fn2323(m, i)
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
	Fn2323(m, k)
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
	Fn2323(m, c)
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
	ak = Fn1954(m, n, 19702160, g+12)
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
	Fn2323(m, d)
	a = m.M
c:
	an = Fn4469(m)
	a = m.M
	if an != 0 {
		c = 0
		goto d
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ap, 16899221)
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
	au = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, j)
	a = m.M
i:
	e = Fn3324(m, 16977571, I)
	a = m.M
	if e == 0 {
		goto j
	}
	Fn4458(m, l0, au, e)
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
	Fn2323(m, e)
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
	Fn2323(m, p)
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
	Fn2323(m, c)
	a = m.M
	goto g
o:
	aq = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+64)))
	F = base.B2i32(ar != 0)
	goto p
}
func Fn994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b0, b, ao, ap, b1, aq, ar, as, b2, s, at, au, b3, t, b4, u int32
	var av, i, c, b5, aw, ax, v, w, ay, az, aA, x, aB, aC, aD, j int32
	var b6, aE, b7, aF, b8, aG, k, y, l, b9, n, z, A, aH, aI, o int32
	var aJ, f, B, aK, C, aL, aM, aN, aO, D, aP, E, aQ, aR, F, aS int32
	var aT, aU, p, ca, aV, G, aW, aX, H, cb, aY, cc, g, aZ, I, a0 int32
	var a1, a2, J, K, a3, a4, a5, L, a6, a7, a8, q, cd, ce, cf, a9 int32
	var ba, d, e, bb, h, bc, bd, be, N, r, O, bf, bg, bh, P, Q int32
	var R, bi, bj, S, T, U, V, W, bk, bl, bm, cg, X, bn, bo, Y int32
	var bp, Z, aa, bq, br, bs, ab, ac, bt, bu, ad, ae, bv, af, bw, bx int32
	var ag, by, bz, bA, bB, bC, bD, ah, ai, bE, bF, bG, bH, bI, bJ, bK int32
	var aj, ak, bL, bM, bN, bO, al, bP, bQ, bR, bS, ch, am, bT, bU, ci int32
	var an, bV, cj, ck, bW, bX, bY, cl, bZ int32
	b0 = m.G0
	b = b0 - 32
	m.G0 = b
	if -1 < l1 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ao
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = ap
	*(*int32)(unsafe.Add(a, uint32(l3))) = ap
i:
	m.G0 = b + 32
	return 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	aq = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	ar = aq + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = 8
	b2 = *(*int32)(unsafe.Add(a, uint32(aq+as)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + b2
	s = b + as
	at = b + 12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au <= l1 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	A = b3
k:
	if A <= l1 {
		goto e
	}
	aH = b + 24
	aI = b + 20
	o = A
l:
	if 1 <= o {
		goto m
	}
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = cc
n:
	aZ = -1
	I = g + aZ
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if aZ < a0 {
		g = I
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	switch int32(uint32(a0)>>3)&15 + -11 {
	case 0:
		q = -1
		goto b
	case 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
	q = 0
b:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g+-2))))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = cf + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	if uint32(ce) < 248 {
		goto q
	}
	ba = -1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	d = b + 24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = 1
	h = e + bb
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bd = b + 12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = be
	*(*int32)(unsafe.Add(a, uint32(bd))) = be + bc<<(uint(bb)%32)&14 + 2
	N = int32(uint32(bc)>>3) & 15
	switch N + -10 {
	case 0, 1, 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 2
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bX = *(*int32)(unsafe.Add(a, uint32(b+20)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bX
	*(*int32)(unsafe.Add(a, uint32(l4))) = bX
	bY = int32(uint32(bW)>>4) | N<<3
	*(*int32)(unsafe.Add(a, uint32(l3))) = bY
	*(*int32)(unsafe.Add(a, uint32(l5))) = bY + bW&15
a:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cl
	goto i
f:
	goto e
j:
	t = b + 24
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(b+28)))
	av = b + 20
	i = au
	c = b4
w:
	if uint32(u) <= uint32(c) {
		goto f
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch int32(uint32(b5)>>3)&15 + -11 {
	case 0:
		j = 1
		goto c
	case 1:
		goto x
	case 2, 3:
		goto y
	default:
	}
	j = 0
c:
	b6 = *(*int32)(unsafe.Add(a, uint32(av)))
	aE = b6 + j
	*(*int32)(unsafe.Add(a, uint32(av))) = aE
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if uint32(b7) < 248 {
		goto z
	}
	aF = -1
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aF
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aG = 1
	k = c + aG
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	y = b8<<(uint(aG)%32)&14 + i + 2
	*(*int32)(unsafe.Add(a, uint32(at))) = y
	if uint32(u) <= uint32(k) {
		z = k
		goto g
	}
	l = k
B:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if b9 <= -1 {
		z = l
		goto g
	}
	n = l + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	if uint32(n) < uint32(u) {
		l = n
		goto B
	}
	z = n
g:
	if y <= l1 {
		i = y
		c = z
		goto w
	}
	A = i
	goto k
x:
	j = 2
	goto c
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	ax = aw & 63
	if aw&64 == 0 {
		x = ax
		goto C
	}
	v = 6
	w = c + 2
	ay = ax
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aA = int32(int64(az&63<<(uint(v)%32)) | int64(ay))
	if az&64 != 0 {
		v = v + 6
		w = w + 1
		ay = aA
		goto D
	}
	x = aA
C:
	aB = 1
	aC = int32(uint32(x) >> (uint(aB) % 32))
	if x&aB != 0 {
		goto E
	}
	aD = aC
F:
	j = aD
	goto c
E:
	aD = 0 - aC
	goto F
z:
	aF = aE
	goto A
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	f = aJ + 1
	B = aJ + -2
G:
	aK = f + -2
	*(*int32)(unsafe.Add(a, uint32(aH))) = aK
	C = -1
	aL = f + C
	aM = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	if C < aM {
		f = aL
		B = B + C
		goto G
	}
	switch int32(uint32(aM)>>3)&15 + -11 {
	case 0:
		p = -1
		goto d
	case 1:
		goto H
	case 2, 3:
		goto I
	default:
	}
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	aV = ca + p
	*(*int32)(unsafe.Add(a, uint32(aI))) = aV
	G = B
J:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	aX = -1
	if aX < aW {
		G = G + aX
		goto J
	}
	H = o - aW<<1&14 + -2
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+-3))))
	if uint32(cb) < 248 {
		goto K
	}
	aY = -1
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aY
	if l1 < H {
		o = H
		goto l
	}
	goto f
H:
	p = -2
	goto d
I:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aO = aN & 63
	if aN&64 == 0 {
		F = aO
		goto M
	}
	D = f
	aP = aO
	E = 6
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aR = int32(int64(aQ&63<<(uint(E)%32)) | int64(aP))
	if aQ&64 != 0 {
		D = D + 1
		aP = aR
		E = E + 6
		goto N
	}
	F = aR
M:
	aS = 1
	aT = int32(uint32(F) >> (uint(aS) % 32))
	if F&aS != 0 {
		goto O
	}
	aU = 0 - aT
P:
	p = aU
	goto d
O:
	aU = aT
	goto P
K:
	aY = aV
	goto L
o:
	q = -2
	goto b
p:
	bZ = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bZ))))
	a2 = a1 & 63
	if a1&64 == bZ {
		L = a2
		goto Q
	}
	J = g + 1
	K = 6
	a3 = a2
R:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	a5 = int32(int64(a4&63<<(uint(K)%32)) | int64(a3))
	if a4&64 != 0 {
		J = J + 1
		K = K + 6
		a3 = a5
		goto R
	}
	L = a5
Q:
	a6 = 1
	a7 = int32(uint32(L) >> (uint(a6) % 32))
	if L&a6 != 0 {
		goto S
	}
	a8 = 0 - a7
T:
	q = a8
	goto b
S:
	a8 = a7
	goto T
q:
	ba = a9
	goto r
s:
	bU = b + 20
	ci = *(*int32)(unsafe.Add(a, uint32(bU)))
	an = N + ci + -10
	*(*int32)(unsafe.Add(a, uint32(b+16))) = an
	*(*int32)(unsafe.Add(a, uint32(bU))) = an
	bV = e + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	*(*int32)(unsafe.Add(a, uint32(l4))) = an
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 3
	*(*int32)(unsafe.Add(a, uint32(l3))) = cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ck
	goto a
t:
	bI = e + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bK = bJ & 63
	if bJ&64 == 0 {
		al = bK
		goto U
	}
	aj = 6
	ak = bI
	bL = bK
V:
	bM = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bO = int32(int64(bN&63<<(uint(aj)%32)) | int64(bL))
	if bN&64 != 0 {
		aj = aj + 6
		ak = bM
		bL = bO
		goto V
	}
	al = bO
U:
	bP = 1
	bQ = int32(uint32(al) >> (uint(bP) % 32))
	if al&bP != 0 {
		goto W
	}
	bR = bQ
X:
	bS = b + 20
	ch = *(*int32)(unsafe.Add(a, uint32(bS)))
	am = bR + ch
	*(*int32)(unsafe.Add(a, uint32(b+16))) = am
	*(*int32)(unsafe.Add(a, uint32(bS))) = am
	*(*int32)(unsafe.Add(a, uint32(l4))) = am
	bT = -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = bT
	*(*int32)(unsafe.Add(a, uint32(l3))) = bT
	goto a
u:
	O = e + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bg = bf & 63
	if bf&64 == 0 {
		S = bg
		T = O
		goto Y
	}
	bh = bg
	P = 6
	Q = O
Z:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = R
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bj = int32(int64(bi&63<<(uint(P)%32)) | int64(bh))
	if bi&64 != 0 {
		bh = bj
		P = P + 6
		Q = R
		goto Z
	}
	S = bj
	T = R
Y:
	U = b + 24
	V = 1
	W = T + V
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	bk = int32(uint32(S) >> (uint(V) % 32))
	if S&V != 0 {
		goto aa
	}
	bl = bk
ab:
	bm = b + 20
	cg = *(*int32)(unsafe.Add(a, uint32(bm)))
	X = bl + cg
	*(*int32)(unsafe.Add(a, uint32(b+16))) = X
	*(*int32)(unsafe.Add(a, uint32(bm))) = X
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bo = bn & 63
	if bn&64 == 0 {
		bs = bo
		ab = W
		goto ac
	}
	Y = 6
	bp = bo
	Z = W
ad:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aa
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	br = int32(int64(bq&63<<(uint(Y)%32)) | int64(bp))
	if bq&64 != 0 {
		Y = Y + 6
		bp = br
		Z = aa
		goto ad
	}
	bs = br
	ab = aa
ac:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = ac
	*(*int32)(unsafe.Add(a, uint32(l4))) = bs + X
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bu = bt & 63
	if bt&64 == 0 {
		ag = ac
		by = bu
		goto ae
	}
	ad = ac
	ae = 6
	bv = bu
af:
	af = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = af
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bx = int32(int64(bw&63<<(uint(ae)%32)) | int64(bv))
	if bw&64 != 0 {
		ad = af
		ae = ae + 6
		bv = bx
		goto af
	}
	ag = af
	by = bx
ae:
	bz = b + 24
	bA = ag + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	*(*int32)(unsafe.Add(a, uint32(l3))) = by + -1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bC = bB & 63
	if bB&64 == 0 {
		bH = bC
		goto ag
	}
	bD = bC
	ah = 6
	ai = bA
ah:
	bE = ai + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bG = int32(int64(bF&63<<(uint(ah)%32)) | int64(bD))
	if bF&64 != 0 {
		bD = bG
		ah = ah + 6
		ai = bE
		goto ah
	}
	bH = bG
ag:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bH + -1
	goto a
v:
	r = -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	*(*int32)(unsafe.Add(a, uint32(l5))) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	goto a
aa:
	bl = 0 - bk
	goto ab
W:
	bR = 0 - bQ
	goto X
}
func Fn1020(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, d, l, P, n, o, Q, p, q, R, r, s, S, t, u, T int32
	var v, w, U, x, V, b, W, X, Y, Z, y, z, A, e, B, f int32
	var g, h, aa, ab, C, D, ac, ad, ae, af, E, ag, ah, i, ai, aj int32
	var ak, j, F, al, G, H, I, am, J, an, K, ao, k, L, N, c int32
	O = m.G0
	d = O - 16
	m.G0 = d
	l = -1
	P = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	n = Fn2347(m, P)
	a = m.M
	if n == l {
		c = l
		goto a
	}
	o = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = Fn2347(m, Q)
	a = m.M
	if p == o {
		c = o
		goto a
	}
	q = -1
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = Fn2347(m, R)
	a = m.M
	if r == q {
		c = q
		goto a
	}
	s = -1
	S = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	t = Fn2347(m, S)
	a = m.M
	if t == s {
		c = s
		goto a
	}
	u = -1
	T = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	v = Fn2347(m, T)
	a = m.M
	if v == u {
		c = u
		goto a
	}
	w = -1
	U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = Fn2347(m, U)
	a = m.M
	if x == w {
		c = w
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = 1000003
	W = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	y = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = ((((((V^(x^(v^(t^(r^(p^(n^20221211)*b)*b)*b)*b)*b)*b)*b^W)*b^X)*b^Y)*b^Z)*b ^ z) * b
	if z < 1 {
		k = A
		goto c
	}
	e = 0
	B = A
d:
	f = d + 14
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0+e<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(g)
	h = g & 255
	if 232 < uint32(h) {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aa)
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	I = 1000003
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	J = ((B^H)*I ^ am) * I
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[18]))))
	K = e + an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if K < ao {
		e = K
		B = J
		goto d
	}
	k = J
c:
	L = -2
	if uint32(k) < uint32(L) {
		goto f
	}
	N = L
g:
	c = N
a:
	m.G0 = d + 16
	return c
e:
	switch g&255 + -253 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		i = h
	}
j:
	if i != 237 {
		j = i
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+76)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+e))))
	j = ak
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))))
	if F != 0 {
		G = F
		goto l
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))))
	G = al
l:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
	goto b
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	E = *(*int32)(unsafe.Add(a, uint32(af+68)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E+e*ag+1))))
	i = ah
	goto j
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	C = 8
	D = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(g)>>(uint(C)%32))<<2+C)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D+17))))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	goto b
f:
	N = k
	goto g
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[10]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	J = Fn4454(m, C, 16798936, b+16)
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
	i = base.B2i32(d == 19638760)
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
	N = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	S = Fn4454(m, N, 16905100, b)
	a = m.M
	c = n
	goto a
}
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, b, r, d, H, I, s, g, t, u, h, f, i, j, v, w int32
	var x, k, y, J, z, l, n, A, K, o, L, N, B, O, C, P int32
	var Q, R, S, p, T, D, e, U, V, E, q, F, c int32
	_, _, _ = I, S, V
	G = m.G0
	b = G - 48
	m.G0 = b
	if l2 != 0 {
		goto e
	}
	r = -1
	d = Fn2339(m, l0)
	a = m.M
	if d == 0 {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = Fn4454(m, H, 16788749, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = r
		goto a
	}
	g = -1
	t = s + g
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = g
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = g
a:
	m.G0 = b + 48
	return c
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(u+4)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto f
	}
	j = h
g:
	if j != f {
		goto h
	}
	n = 1
d:
	if n != 0 {
		goto c
	}
	A = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o == A {
		B = A
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(o+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	B = N << 3 >> 31 & o
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = 12
	P = *(*int32)(unsafe.Add(a, uint32(O+C)))
	Q = *(*int32)(unsafe.Add(a, uint32(u+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+C)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	S = Fn4454(m, K, 16798936, b+32)
	a = m.M
	c = -1
	goto a
c:
	p = 0
	if l3 == p {
		c = p
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if T == 0 {
		c = p
		goto a
	}
	D = -1
	e = Fn2339(m, l0)
	a = m.M
	if e == 0 {
		c = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = Fn4454(m, U, 16804475, b+16)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		c = D
		goto a
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		c = q
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = q
	goto a
b:
	n = l
	goto d
f:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if x < 1 {
		l = w
		goto b
	}
	k = i + 16
	y = x
j:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J == f {
		goto k
	}
	z = y + -1
	if z == 0 {
		l = w
		goto b
	}
	k = k + 4
	y = z
	goto j
l:
	l = base.B2i32(f == 19638760)
	goto b
h:
	v = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if v != 0 {
		j = v
		goto g
	}
	goto l
k:
	n = 1
	goto d
}
func Fn1412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, X, b, Y, n, u, Z, aa, ab, ac, g, ad, i, v, w, e int32
	var f, ae, af, x, ag, ah, ai, aj, ak, al, y, z, o, A, B, C int32
	var p, q, am, an, D, E, h, F, G, r, H, I, ao, ap, J, K int32
	var c, L, aq, N, j, O, k, P, l, Q, ar, R, S, T, U, s int32
	var V, as, W, at, t int32
	d = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == d {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	Y = m.G0
	n = Y - 16
	m.G0 = n
	u = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&u != 0 {
		goto h
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ac, 16900653)
	a = m.M
	h = ab
a:
	m.G0 = n + 16
	if h == 0 {
		t = d
		goto b
	}
g:
	F = 19602816
	G = 0
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	if r&4 == G {
		K = H
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = *(*int32)(unsafe.Add(a, uint32(I+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(I+12)))
	J = ao + ap
	K = H + J<<2 + (J+3)&-4 + 4
i:
	c = Fn4589(m, K, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != G))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = F
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < L {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = L + 1
j:
	Fn2386(m, c)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if aq&4 == 0 {
		goto c
	}
	Fn2054(m, c, F)
	a = m.M
c:
	if c == 0 {
		t = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < N {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
e:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
f:
	ar = 0
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = c + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	V = c + -4
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | as&3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ar
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l
	W = R + 3824
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	t = c
b:
	m.G0 = b + 32
	return t
h:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ad = Fn4626(m, 16782472, g, 1, 3)
	a = m.M
	if ad == 0 {
		h = 0
		goto a
	}
	i = 1
	if g < i {
		h = i
		goto a
	}
	v = g & 3
	if uint32(g) < 4 {
		A = 0
		B = b
		goto l
	}
	w = 0
	e = l1 + 28
	f = b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	x = 4
	ag = *(*int32)(unsafe.Add(a, uint32(f+x)))
	ah = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f+12)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	y = 16
	z = f + y
	o = w + x
	if g&2147483644 != o {
		w = o
		e = e + y
		f = z
		goto m
	}
	if v == 0 {
		h = i
		goto a
	}
	A = o
	B = z
l:
	C = v
	p = A<<2 + l1 + 16
	q = B
n:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	D = 4
	E = C + -1
	if E != 0 {
		C = E
		p = p + D
		q = q + D
		goto n
	}
	h = i
	goto a
}
func Fn1457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, ac, w, ad, b, x, L, y, ae, af, N, ag, O, ah, z, ai int32
	var A, aj, B, ak, al, am, an, o, p, f, q, P, Q, g, ao, e int32
	var C, ap, j, R, S, T, U, V, aq, r, D, ar, as, s, at, au int32
	var W, k, av, E, aw, c, F, X, G, ax, ay, Y, az, Z, aA, H int32
	var aB, I, aC, J, aD, aE, aF, aG, t, u, h, v, aa, ab, i, aH int32
	var K int32
	var l, n int64
	var aI float64
	_, _ = an, aG
	if l0 == 19603868 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	d = 19674560
i:
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 19646544 {
		goto j
	}
	w = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	L = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if L&268435456 == w {
		goto k
	}
	y = Fn3423(m, d)
	a = m.M
	if y == 0 {
		g = w
		goto a
	}
	ae = Fn3380(m, y, b+60)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = ae
	p = af
	f = y
c:
	q = Fn5794(m, o, p, 16800183, d, d, 550)
	a = m.M
	Fn519(m, b+16)
	a = m.M
	if f == 0 {
		g = q
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = q
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = q
		goto a
	}
	Fn2323(m, f)
	a = m.M
	g = q
a:
	m.G0 = b + 64
	e = g
l:
	if e != 0 {
		goto m
	}
	return 0
d:
	return K
g:
	if l1 != 0 {
		goto n
	}
	aq = 0
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	if D == aq {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24]))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25]))) = as + -1
	k = D
f:
	Fn2386(m, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k+8))) = 0
	return k
j:
	ao = Fn578(m, d)
	a = m.M
	e = ao
	goto l
h:
	d = l1
	goto i
k:
	if L&134217728 != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(d+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
		o = d + 16
		p = N
		f = 0
		goto c
	}
	if x == 19573120 {
		goto p
	}
	ag = Fn2866(m, x, 19573120)
	a = m.M
	if ag == 0 {
		goto q
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	ah = *(*int32)(unsafe.Add(a, uint32(d+20)))
	o = ah
	p = O
	f = 0
	goto c
q:
	z = 0
	ai = Fn524(m, d, b+16, z)
	a = m.M
	if ai != 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = Fn770(m, aj, A)
	a = m.M
	if B == 0 {
		Fn519(m, b+16)
		a = m.M
		g = z
		goto a
	}
	o = B + 16
	p = A
	f = B
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = Fn4454(m, am, 17024053, b)
	a = m.M
	g = z
	goto a
m:
	C = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	j = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, C)
	a = m.M
	if j != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		K = C
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		K = C
		goto d
	}
	Fn2323(m, e)
	a = m.M
	return 0
s:
	T = 8
	aI = *(*float64)(unsafe.Add(a, uint32(e+T)))
	*(*float64)(unsafe.Add(a, uint32(j+T))) = aI
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(U <= 1073741823) {
		return j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		return j
	}
	Fn2323(m, e)
	a = m.M
	return j
n:
	av = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if av != 19646544 {
		goto t
	}
	E = 0
	aw = m.G0
	c = aw - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	X = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if X&268435456 == E {
		goto u
	}
	G = Fn3423(m, l1)
	a = m.M
	if G == 0 {
		i = E
		goto b
	}
	ax = Fn3380(m, G, c+60)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)+60))
	t = ax
	u = ay
	h = G
e:
	v = Fn5794(m, t, u, 16800183, l1, l1, 550)
	a = m.M
	Fn519(m, c+16)
	a = m.M
	if h == 0 {
		i = v
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		i = v
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		i = v
		goto b
	}
	Fn2323(m, h)
	a = m.M
	i = v
b:
	m.G0 = c + 64
	return i
o:
	s = Fn2589(m, 16)
	a = m.M
	if s == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[0]))
		au = Fn1228(m, at)
		a = m.M
		return au
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19603868
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < W {
		k = s
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = W + 1
	k = s
	goto f
t:
	aH = Fn578(m, l1)
	a = m.M
	K = aH
	goto d
u:
	if X&134217728 != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
		t = l1 + 16
		u = Y
		h = 0
		goto e
	}
	if F == 19573120 {
		goto v
	}
	az = Fn2866(m, F, 19573120)
	a = m.M
	if az == 0 {
		goto w
	}
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	aA = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	t = aA
	u = Z
	h = 0
	goto e
w:
	H = 0
	aB = Fn524(m, l1, c+16, H)
	a = m.M
	if aB != 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = Fn770(m, aC, I)
	a = m.M
	if J == 0 {
		Fn519(m, c+16)
		a = m.M
		i = H
		goto b
	}
	t = J + 16
	u = I
	h = J
	goto e
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = Fn4454(m, aF, 17024053, c)
	a = m.M
	i = H
	goto b
}
func Fn1535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, s, Q, R, S, t, u, b, T, U, f, g, V, W, v, w int32
	var k, d, x, y, z, A, B, l, C, X, D, Y, c, h, E, e int32
	var F, Z, n, G, H, aa, o, I, p, q, J, ab, r, K, L, N int32
	var i, O, P int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if j != 0 {
		goto f
	}
	b = 1
g:
	if b != 0 {
		goto h
	}
	c = 19731580
a:
	if c != 0 {
		goto i
	}
	return -1
f:
	s = 4
	Q = *(*int32)(unsafe.Add(a, uint32(j+s)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&s != 0 {
		goto j
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	t = -1
k:
	u = t + 1
	if u != 0 {
		b = u
		goto g
	}
	return -1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j+8)))
	t = S
	goto k
i:
	h = b + -1
	if h < 1 {
		goto d
	}
	if b == 2 {
		q = 0
		goto l
	}
	E = l0 + 36
	e = 20
	F = 0
m:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	n = *(*int32)(unsafe.Add(a, uint32(Z+e+-4)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
n:
	H = c + e
	*(*int32)(unsafe.Add(a, uint32(H+-4))) = n
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	o = *(*int32)(unsafe.Add(a, uint32(aa+e)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
o:
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	p = F + 2
	if h&2147483646 != p {
		e = e + 8
		F = p
		goto m
	}
	if h&1 == 0 {
		goto d
	}
	q = p
l:
	J = 16
	ab = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	r = *(*int32)(unsafe.Add(a, uint32(ab+q<<2+J)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c+J+q<<2))) = r
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c+h<<2+16))) = l1
	N = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	return 0
h:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto a
	}
	if 20 < uint32(b) {
		goto r
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	f = U + b<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if g == T {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = W + -1
	Fn2386(m, g)
	a = m.M
	k = g
s:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	d = k
t:
	x = b << 2
	if x == 0 {
		goto u
	}
	base.MemoryFill(m, d+16, int32(0), x)
u:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	l = d + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	C = d + -4
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | X&3
	D = y + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	c = d
	goto a
e:
	c = 0
	goto a
v:
	w = Fn4493(m)
	a = m.M
	if w != 0 {
		d = w
		goto t
	}
	goto e
c:
	v = Fn4590(m, 19637168, b)
	a = m.M
	if v != 0 {
		k = v
		goto s
	}
	goto e
r:
	if 536870907 < uint32(b) {
		goto v
	}
	goto c
	goto c
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if t == 19614240 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aG&536870912 != 0 {
		goto c
	}
	aH = Fn2866(m, t, 19614240)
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
	if F == 19614240 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if aR&536870912 != 0 {
		goto d
	}
	aS = Fn2866(m, F, 19614240)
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
	X = Fn2581(m, aC, k<<2)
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
	aE = Fn1228(m, aD)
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
func Fn1716(m *base.Module, l0 int32, l1 int32) int32 {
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
	if t == 19614240 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aN&536870912 != 0 {
		goto c
	}
	aO = Fn2866(m, t, 19614240)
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
	ar = Fn2800(m, E, F)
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
	Y = Fn2581(m, aJ, k<<2)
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
	aL = Fn1228(m, aK)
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
	if H == 19614240 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if aY&536870912 != 0 {
		goto d
	}
	aZ = Fn2866(m, H, 19614240)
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
func Fn1784(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, e, q, r, c, s, t, i, f, j, k, b, u, v, l int32
	var n, g, h, o int32
	_, _ = t, v
	if !(1029 < uint32(l0+5)) {
		return l0<<4 + 19674560
	}
	if 2147483646 < uint32(l0+1073741823) {
		goto a
	}
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if e == p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = r + -1
	Fn2386(m, e)
	a = m.M
	f = e
c:
	j = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0 ^ j - j
	k = 8
	*(*int32)(unsafe.Add(a, uint32(f+k))) = int32(uint32(l0)>>30)&2 | k
	return f
a:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1228(m, u)
	a = m.M
	return 0
b:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		t = Fn1228(m, s)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = i + 1
e:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	l = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	n = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = n + 1
f:
	Fn2386(m, b)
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
func Fn1812(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, e, q, r, c, s, t, i, f, j, k, b, u, v, l int32
	var n, g, h, o int32
	_, _ = t, v
	if !(1029 < uint32(l0+5)) {
		return l0<<4 + 19674560
	}
	if 2147483646 < uint32(l0+1073741823) {
		goto a
	}
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if e == p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = r + -1
	Fn2386(m, e)
	a = m.M
	f = e
c:
	j = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0 ^ j - j
	k = 8
	*(*int32)(unsafe.Add(a, uint32(f+k))) = int32(uint32(l0)>>30)&2 | k
	return f
a:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1228(m, u)
	a = m.M
	return 0
b:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		t = Fn1228(m, s)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = i + 1
e:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	l = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	n = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = n + 1
f:
	Fn2386(m, b)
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
func Fn1862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, E, F, G, H, l, c, d, n, I, o, J, e, p, f, q int32
	var r, s, h, i, t, K, L, u, v, w, g, x, b, y, z, A int32
	var B, C, D, j int32
	k = 19620436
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
	A = 19571624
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
	D = 19571624
p:
	j = D
	goto a
e:
	if b < 1 {
		goto q
	}
	C = 19571624
r:
	return C
h:
	if 0 < b {
		goto s
	}
	B = 19571624
t:
	return B
g:
	if b != 0 {
		goto u
	}
	z = 19571624
v:
	return z
f:
	if b != 0 {
		goto w
	}
	y = 19571608
x:
	return y
w:
	y = 19571624
	goto x
u:
	z = 19571608
	goto v
j:
	A = 19571608
	goto k
s:
	B = 19571608
	goto t
q:
	C = 19571608
	goto r
o:
	D = 19571608
	goto p
}
func Fn1871(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, e, q, r, c, s, t, i, f, j, k, b, u, v, l int32
	var n, g, h, o int32
	_, _ = t, v
	if !(1029 < uint32(l0+5)) {
		return l0<<4 + 19674560
	}
	if 2147483646 < uint32(l0+1073741823) {
		goto a
	}
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if e == p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = r + -1
	Fn2386(m, e)
	a = m.M
	f = e
c:
	j = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0 ^ j - j
	k = 8
	*(*int32)(unsafe.Add(a, uint32(f+k))) = int32(uint32(l0)>>30)&2 | k
	return f
a:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1228(m, u)
	a = m.M
	return 0
b:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		t = Fn1228(m, s)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = i + 1
e:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	l = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	n = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = n + 1
f:
	Fn2386(m, b)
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
func Fn1966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, L, n, o, f, d, b, c, N, p, q, r, s, t, g, O int32
	var u, v, P, w, x, y, z, h, Q, A, B, i, R, C, D, E int32
	var F, j, S, G, H, e, T, I, J, U, K, V, k int32
	l = Fn1930(m, l0, l1, l2)
	a = m.M
	if l != -1 {
		k = l
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if L < 1 {
			k = -1
		} else {
			n = 8
			*(*int32)(unsafe.Add(a, uint32(l0+n))) = 0
			o = -1
			f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
			d = int32(int64(o<<(uint(f)%32)) ^ int64(o))
			b = l2 & d
			if uint32(f) < uint32(n) {
				i = l0 + 20
				R = int32(*(*int8)(unsafe.Add(a, uint32(i+b))))
				if R < 0 {
					G = b
				} else {
					C = l2
					D = b
					for {
						E = 5
						F = int32(uint32(C) >> (uint(E) % 32))
						j = (F + D*E + 1) & d
						S = int32(*(*int8)(unsafe.Add(a, uint32(i+j))))
						if 0 <= S {
							C = F
							D = j
							continue
						}
						break
						break
					}
					G = j
				}
				H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
				*(*uint8)(unsafe.Add(a, uint32(i+G))) = uint8(H)
				e = H
			} else {
				c = l0 + 20
				if 15 < uint32(f) {
					P = *(*int32)(unsafe.Add(a, uint32(c+b<<2)))
					if P < 0 {
						A = b
					} else {
						w = l2
						x = b
						for {
							y = 5
							z = int32(uint32(w) >> (uint(y) % 32))
							h = (z + x*y + 1) & d
							Q = *(*int32)(unsafe.Add(a, uint32(c+h<<2)))
							if 0 <= Q {
								w = z
								x = h
								continue
							}
							break
							break
						}
						A = h
					}
					B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
					*(*int32)(unsafe.Add(a, uint32(c+A<<2))) = B
					e = B
				} else {
					N = int32(*(*int16)(unsafe.Add(a, uint32(c+b<<1))))
					if N < 0 {
						u = b
					} else {
						p = l2
						q = b
						for {
							r = 5
							s = int32(uint32(p) >> (uint(r) % 32))
							t = 1
							g = (s + q*r + t) & d
							O = int32(*(*int16)(unsafe.Add(a, uint32(c+g<<(uint(t)%32)))))
							if 0 <= O {
								p = s
								q = g
								continue
							}
							break
							break
						}
						u = g
					}
					v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
					*(*uint16)(unsafe.Add(a, uint32(c+u<<1))) = uint16(v)
					e = v
				}
			}
			T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
			I = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < I {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
			}
			*(*int32)(unsafe.Add(a, uint32(int32(int64(l0)+int64(int32(1)<<(uint(T)%32)))+e<<3+20))) = l1
			J = l0 + 12
			U = *(*int32)(unsafe.Add(a, uint32(J)))
			*(*int32)(unsafe.Add(a, uint32(J))) = U + -1
			K = l0 + 16
			V = *(*int32)(unsafe.Add(a, uint32(K)))
			*(*int32)(unsafe.Add(a, uint32(K))) = V + 1
			k = e
		}
	}
	return k
}
func Fn2187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var k, K, g, c, l, n, L, o, p, N, O, q, r, P, h, i int32
	var s, t, Q, R, u, v, S, d, e, w, x, T, y, z, U, A int32
	var B, V, W, C, D, X, f, j, E, F, Y, G, H, Z, aa, I int32
	var J, ab, b int32
	k = 1
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K < k {
		b = k
		goto a
	}
	if l4 != 0 {
		goto b
	}
	if l6 == 0 {
		goto c
	}
	g = l0
	c = l1
	l = 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l6)))
	if n < 0 {
		o = c
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	o = L + n
e:
	p = Fn2186(m, g, o, l7, l8, l9)
	a = m.M
	if p < 1 {
		b = p
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = 1
	r = l + q
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < P {
		g = g + O
		c = c + N
		l = r
		goto d
	}
	b = q
a:
	return b
b:
	if l6 == 0 {
		goto f
	}
	d = l0
	e = l1
	w = 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x < 0 {
		y = d
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	y = T + x
h:
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	if z < 0 {
		A = e
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	A = U + z
i:
	B = Fn2186(m, y, A, l7, l8, l9)
	a = m.M
	if B < 1 {
		b = B
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l5)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = 1
	D = w + C
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < X {
		d = d + W
		e = e + V
		w = D
		goto g
	}
	b = C
	goto a
c:
	h = l0
	i = l1
	s = 0
j:
	t = Fn2186(m, h, i, l7, l8, l9)
	a = m.M
	if t < 1 {
		b = t
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l5)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = 1
	v = s + u
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < S {
		h = h + R
		i = i + Q
		s = v
		goto j
	}
	b = u
	goto a
f:
	f = l0
	j = l1
	E = 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if F < 0 {
		G = f
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	G = Y + F
l:
	H = Fn2186(m, G, j, l7, l8, l9)
	a = m.M
	if H < 1 {
		b = H
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = 1
	J = E + I
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < ab {
		f = f + aa
		j = j + Z
		E = J
		goto k
	}
	b = I
	goto a
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn2339(m, l0)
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
	i = Fn2339(m, l0)
	a = m.M
	if i != 0 {
		goto j
	}
	c = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	g = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, l)
	a = m.M
b:
	h = Fn3324(m, 16804475, s)
	a = m.M
	if h == 0 {
		goto c
	}
	Fn4458(m, e, U, h)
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
	Fn2323(m, h)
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
	Fn2323(m, f)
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
	J = 16796784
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
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = Fn4459(m, e, ad, 16832682, b+16)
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
	W = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, n)
	a = m.M
e:
	k = Fn3324(m, 17010301, d)
	a = m.M
	if k == 0 {
		goto f
	}
	Fn4458(m, e, W, k)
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
	Fn2323(m, k)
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
	Fn2323(m, i)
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
	ai = Fn9512(m, N, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, N)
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
func Fn2240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, d, e, T, f, g, U, r, s, V, p, t, l, u, v int32
	var h, w, x, y, z, A, i, j, W, X, q, B, n, C, D, k int32
	var E, F, G, H, I, J, Y, b, Z, o, aa, ab, ac, ad, ae, K int32
	var af, L, ag, ah, N, ai, O, P, aj, ak, Q, al, am, c int32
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
	f = Fn2339(m, l0)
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
	if A == 1 {
		goto i
	}
	i = Fn2339(m, l0)
	a = m.M
	if i != 0 {
		goto j
	}
	c = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	g = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, l)
	a = m.M
b:
	h = Fn3324(m, 16804475, s)
	a = m.M
	if h == 0 {
		goto c
	}
	Fn4458(m, e, U, h)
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
	Fn2323(m, h)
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
	Fn2323(m, f)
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
	J = 16796784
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
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = Fn4459(m, e, ad, 16832682, b+16)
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
	W = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, n)
	a = m.M
e:
	k = Fn3324(m, 17010213, d)
	a = m.M
	if k == 0 {
		goto f
	}
	Fn4458(m, e, W, k)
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
	Fn2323(m, k)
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
	Fn2323(m, i)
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
	ai = Fn9512(m, N, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, N)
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
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = m.T0[P].(func(*base.Module, int32, int32) int32)(m, Q, al)
	a = m.M
	c = am
	goto a
}
func Fn2303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, n, ap, q, J, K, b, aq, ar, L, g, x, as, at, N, au int32
	var av, o, r, O, P, Q, y, R, S, T, i, z, aw, j, d, U int32
	var ax, ay, V, A, az, p, k, aA, c, s, aB, B, W, aC, aD, aE int32
	var X, Y, C, Z, aF, aG, h, t, D, aa, ab, aH, e, E, aI, aJ int32
	var F, G, ac, ad, l, ae, aK, af, ag, ah, ai, u, aL, H, I, aj int32
	var aM, ak, aN, v, al, aO, aP, f, am, an, w int32
	_, _, _, _, _ = aC, aD, aF, aG, aP
	ao = m.G0
	n = ao - 16
	m.G0 = n
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ap != 19619052 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		b = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	b = q
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if ar&32 == 0 {
		goto l
	}
	L = 19700100
	g = n + 12
	x = Fn1954(m, b, L, g)
	a = m.M
	if x < 1 {
		i = x
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if at != 19608144 {
		i = x
		goto a
	}
	N = Fn5331(m)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = Fn1676(m, N, au)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		goto m
	}
	r = 0
	if o == r {
		i = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		i = r
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		i = r
		goto a
	}
	Fn2323(m, o)
	a = m.M
	z = 0
n:
	if z < 1 {
		goto o
	}
	aw = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(U+85))))
	if ax&8 == aw {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(U+28)))
	V = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	if V != 0 {
		goto q
	}
p:
	A = 0
	az = Fn889(m, j, d, A, A, A)
	a = m.M
	t = az
r:
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		f = t
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	if ab != 0 {
		f = t
		goto c
	}
	Fn2323(m, D)
	a = m.M
	f = t
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		w = f
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		w = f
		goto d
	}
	Fn2323(m, b)
	a = m.M
	w = f
d:
	m.G0 = n + 16
	return w
k:
	K = Fn2349(m, l0, 19700032)
	a = m.M
	if K != 0 {
		b = K
		goto g
	}
	w = 0
	goto d
l:
	al = 0
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	aP = Fn4454(m, aO, 16779323, al)
	a = m.M
	f = al
	goto c
o:
	if z != 0 {
		f = 0
		goto c
	}
	aH = m.G0
	e = aH - 16
	m.G0 = e
	if b == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E == 19614240 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if aI&536870912 != 0 {
		goto e
	}
	aJ = Fn2866(m, E, 19614240)
	a = m.M
	if aJ != 0 {
		goto e
	}
s:
	Fn4503(m, 16937485, 3817)
	a = m.M
	v = 0
f:
	m.G0 = e + 16
	f = v
	goto c
a:
	z = i
	goto n
m:
	Q = Fn1684(m, N, o, L, b)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, y)
	a = m.M
h:
	if Q != 0 {
		goto t
	}
	T = -1
u:
	i = T
	goto a
t:
	T = 1
	goto u
q:
	p = 0
	k = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, p, p, p)
	a = m.M
	aA = m.G0
	c = aA - 64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if k != 0 {
		goto v
	}
	if s == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if aB != 0 {
		h = 0
		goto b
	}
w:
	B = 0
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	if d == B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aC = Fn4459(m, j, W, 16854222, c+16)
	a = m.M
	h = B
b:
	m.G0 = c + 64
	t = h
	goto r
v:
	if s == 0 {
		h = k
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if aE == 0 {
		h = k
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
i:
	C = 0
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	if d == C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	aF = Fn4489(m, j, Z, 16794399, c+48)
	a = m.M
	h = C
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	aD = Fn4459(m, j, W, 16854176, c)
	a = m.M
	h = B
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	aG = Fn4489(m, j, Z, 16794356, c+32)
	a = m.M
	h = C
	goto b
e:
	F = 0
	G = b + 8
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	ad = Fn1692(m, ac)
	a = m.M
	if ad == F {
		v = F
		goto f
	}
	l = ad
	ae = ac
z:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if ae == aK {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = Fn1692(m, ah)
	a = m.M
	if ai != 0 {
		l = ai
		ae = ah
		goto z
	}
	v = F
	goto f
A:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	aL = Fn1938(m, b, e+12, e+8, u, u)
	a = m.M
	if aL == u {
		goto B
	}
	H = 0
C:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(aM+H))) = I
	ak = 0
	aN = Fn1938(m, b, e+12, e+8, ak, ak)
	a = m.M
	if aN != 0 {
		H = H + 4
		goto C
	}
B:
	v = l
	goto f
}
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4587(m, h)
	a = m.M
l:
	if s&8 == 0 {
		goto c
	}
	H = Fn4669(m, h)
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
	u = 16796815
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
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = Fn4459(m, d, S, 16832682, b+16)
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
	Z = Fn9469(m, l1)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa & -49
	if Z == 0 {
		goto f
	}
	Fn9470(m, l1)
	a = m.M
p:
	if l0 != 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, l)
	a = m.M
	ac = Fn9501(m, 16979013, 5, 1, l1)
	a = m.M
	if l != 0 {
		goto r
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return f
c:
	I = *(*int32)(unsafe.Add(a, uint32(h+8)))
	J = Fn5362(m)
	a = m.M
	if J == 0 {
		goto g
	}
	K = Fn5336(m)
	a = m.M
	if I != K {
		goto g
	}
	L = Fn7546(m, h)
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
	X = Fn9512(m, x, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, x)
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
	ap = *(*int32)(unsafe.Add(a, _consts[28]))
	aq = Fn4495(m, ap, D, D)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if ar < 0 {
		goto s
	}
	as = Fn9469(m, l1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at & -49
	if as == 0 {
		goto i
	}
	Fn9470(m, l1)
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
	Fn5281(m, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = m.G0
	y = 16
	o = af - y
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	ag = Fn9572(m, l1, 16978716, c)
	a = m.M
	m.G0 = o + y
	if n != 0 {
		goto w
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto b
r:
	Fn5299(m, l)
	a = m.M
	goto x
v:
	if l2&1 == 0 {
		goto y
	}
	ah = Fn2333(m, l0)
	a = m.M
	e = ah
z:
	if e == 0 {
		f = g
		goto a
	}
	p = Fn3380(m, e, c+12)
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
	Fn2323(m, e)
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
	Fn5299(m, n)
	a = m.M
	goto b
y:
	ai = Fn2334(m, l0)
	a = m.M
	e = ai
	goto z
A:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = Fn9501(m, p, 1, aj, l1)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = base.B2i32(ak == al)
	goto B
u:
	ao = Fn9469(m, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		q = C
		goto j
	}
	Fn9470(m, l1)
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
func Fn2453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, b, N, w, c, n, x, y, o, z, p, A, O, B, P, C int32
	var D, E, F, q, r, Q, s, G, d, e, H, R, S, t, T, U int32
	var V, W, X, Y, Z, aa, I, ab, ac, f, ad, ae, af, ag, ah, ai int32
	var g int32
	var aj, ak, h, u, al, i, j, J, am, an, v, ao, k, l, K, ap int64
	_, _, _, _, _, _ = aa, ad, ae, ag, ah, ai
	L = m.G0
	b = L - 32
	m.G0 = b
	if l0 != 0 {
		goto e
	}
	g = 0
a:
	m.G0 = b + 32
	return g
e:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(N)
	w = 1
	if uint32(w) < uint32(l1) {
		goto f
	}
	c = w
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(n)
	if 1 < uint32(c) {
		goto h
	}
	x = Fn9297(m, l0)
	a = m.M
	if x == -1 {
		goto i
	}
	y = x
j:
	d = y
b:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = d
	if d != 0 {
		goto k
	}
	e = 48
l:
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l2 & l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b+H))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	S = m.G0
	t = S - H
	m.G0 = t
	T = *(*int32)(unsafe.Add(a, _consts[29]))
	if T != 0 {
		goto n
	}
	Fn2428(m, 19626440)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if U != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if V != 0 {
		goto o
	}
	Fn2428(m, 19626400)
	a = m.M
o:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	if X == W {
		goto d
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	if Z < Y {
		goto c
	}
	aa = 0
	I = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = I + 1
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
	if ab < I {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	Fn2429(m, 17032128, 17038268, b)
	a = m.M
d:
	m.G0 = t + 16
m:
	ac = 0
	aj = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[35])) = aj + 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == ac {
		g = f
		goto a
	}
	ad = 0
	ak = *(*int64)(unsafe.Add(a, _consts[36]))
	h = base.I64_extend_i32_u(l0)
	u = ak + h
	*(*int64)(unsafe.Add(a, _consts[36])) = u
	al = *(*int64)(unsafe.Add(a, _consts[37]))
	i = al
p:
	if u <= i {
		goto q
	}
	ae = 0
	j = *(*int64)(unsafe.Add(a, _consts[37]))
	if j == i {
		goto r
	}
	J = j
s:
	*(*int64)(unsafe.Add(a, _consts[37])) = J
	if j != i {
		i = j
		goto p
	}
q:
	af = 0
	am = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = am + h
	if l2 == af {
		g = f
		goto a
	}
	ag = 0
	an = *(*int64)(unsafe.Add(a, _consts[39]))
	v = an + h
	*(*int64)(unsafe.Add(a, _consts[39])) = v
	ao = *(*int64)(unsafe.Add(a, _consts[40]))
	k = ao
t:
	if v <= k {
		goto u
	}
	ah = 0
	l = *(*int64)(unsafe.Add(a, _consts[40]))
	if l == k {
		goto v
	}
	K = l
w:
	*(*int64)(unsafe.Add(a, _consts[40])) = K
	if l != k {
		k = l
		goto t
	}
u:
	ai = 0
	ap = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[41])) = ap + h
	g = f
	goto a
f:
	c = l1
	goto g
h:
	o = Fn9297(m, 0)
	a = m.M
	if 4294967293 < uint32(o+-1) {
		d = n
		goto b
	}
	z = c + -1
	p = z + o
	A = base.I32_popcnt(c)
	if 1 < uint32(A) {
		goto x
	}
	B = p & (0 - c)
y:
	P = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if C != 0 {
		goto z
	}
	D = 4096
A:
	if C != 0 {
		goto B
	}
	E = -4096
C:
	F = (l0 + (o ^ -1) + B + D) & E
	q = Fn9297(m, F)
	a = m.M
	if 4294967293 < uint32(q+-1) {
		d = P
		goto b
	}
	r = z + q
	if 1 < uint32(A) {
		goto D
	}
	s = r & (0 - c)
E:
	if uint32(q+F) < uint32(s+l0) {
		goto F
	}
	G = s
G:
	d = G
	goto b
i:
	y = 0
	goto j
x:
	O = base.I32_rem_u_s(p, c)
	B = p - O
	goto y
z:
	D = 65536
	goto A
B:
	E = -65536
	goto C
D:
	Q = base.I32_rem_u_s(r, c)
	s = r - Q
	goto E
F:
	G = 0
	goto G
k:
	e = 0
	goto l
r:
	J = u
	goto s
v:
	K = v
	goto w
}
func Fn2524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, C, d, f, c, D, p, q, E, r, b, s, F, j, t, u int32
	var g, v, k, w, G, x, y, l, H, h, i, z, n, A, B, I int32
	var o int32
	var J, K int64
	_ = I
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = Fn2526(m, l0, l1, l2, l3, d+12)
	a = m.M
	if f == e {
		o = e
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if c == 0 {
			o = e
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(c)))
			p = 15
			q = D << (uint(p) % 32)
			E = base.I32_div_s(c-f+-124, int32(60))
			r = f + E<<(uint(p)%32)
			b = *(*int32)(unsafe.Add(a, uint32(c+32)))
			if 32767 < uint32(b+-1) {
				g = 0
			} else {
				s = 0
				F = base.I32_rem_u_s(r, b)
				j = b - F
				if uint32(q) < uint32(j+b) {
					t = s
				} else {
					t = j
				}
				if uint32(b) <= uint32(j) {
					u = s
				} else {
					u = t
				}
				g = u
			}
			if uint32(b) < 4 {
				k = g
			} else {
				if 64 < uint32(b) {
					if uint32(b) < 513 {
						v = b
					} else {
						v = 0
					}
					k = g + v
				} else {
					k = g + b*3
				}
			}
			w = (k + 15) & -16
			*(*int32)(unsafe.Add(a, uint32(c+32))) = q - w
			if l1 == 0 {
			} else {
				G = int32(*(*uint8)(unsafe.Add(a, uint32(f+20))))
				if G != 1 {
				} else {
					x = l1 + -1
					y = r + w
					l = x + y
					if l1&x != 0 {
						H = base.I32_rem_u_s(l, l1)
						h = l - H
					} else {
						h = l & (0 - l1)
					}
					i = y + 4
					if uint32(h) <= uint32(i) {
					} else {
						if i == 0 {
						} else {
							if h == i {
							} else {
								z = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
								if z != 0 {
									n = -65536
								} else {
									n = -4096
								}
								if z != 0 {
									A = 65536
								} else {
									A = 4096
								}
								B = h&n - (i+A+-1)&n
								if B < 1 {
								} else {
									I = 0
									J = *(*int64)(unsafe.Add(a, _consts[43]))
									*(*int64)(unsafe.Add(a, _consts[43])) = J + base.I64_extend_i32_u(B)
									K = *(*int64)(unsafe.Add(a, _consts[44]))
									*(*int64)(unsafe.Add(a, _consts[44])) = K + 1
								}
							}
						}
					}
				}
			}
			o = c
		}
	}
	m.G0 = d + 16
	return o
}
func Fn2529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, z, k, l, d, b, n, g, h, i, A, B, o, p, e, C int32
	var q, D, E, F, r, s, G, H, c, I, J, K, t, u, f, v int32
	var L, N, O, w, x, P, Q, y int32
	_, _ = z, N
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		goto a
	}
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	l = *(*int32)(unsafe.Add(a, _consts[46]))
	d = l1 + 12
	b = l1 + 8
	n = l1 + 4
	g = j
	h = l0 + 1
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(i) < uint32(A) {
		c = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(B+i))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == o {
		goto c
	}
	if e == l {
		goto c
	}
	if e != k {
		goto g
	}
c:
	C = 0
	q = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if q != 0 {
		goto h
	}
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(D)
h:
	if q^1 == 0 {
		c = C
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	r = *(*int32)(unsafe.Add(a, _consts[49]))
	if r != 0 {
		goto i
	}
	s = 990
j:
	m.T0[s].(func(*base.Module, int32, int32))(m, p, F)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(G)
	c = E
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 1
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(I+c))) = uint8(g)
	if g&255 != 10 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(J+K))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == t {
		goto d
	}
	if f == l {
		goto d
	}
	if f != k {
		goto l
	}
d:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if v != 0 {
		goto m
	}
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(L)
m:
	if v^1 == 0 {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[48]))
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	if w != 0 {
		goto n
	}
	x = 990
o:
	m.T0[x].(func(*base.Module, int32, int32))(m, u, O)
	a = m.M
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(P)
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if y != 0 {
		g = y
		h = h + 1
		goto f
	}
a:
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[e].(func(*base.Module, int32, int32))(m, p, H)
	a = m.M
	c = 0
	goto b
i:
	s = r
	goto j
l:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[f].(func(*base.Module, int32, int32))(m, u, Q)
	a = m.M
	goto e
n:
	x = w
	goto o
}
func Fn2645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, L, r, c, N, O, g, P, h, s, t, l, u, n, v, w int32
	var o, x, y, z, A, p, B, C, D, Q, R, i, E, F, e, G int32
	var S, T, H, U, I, V, J, W, X, Y, Z, K, q, aa, b, j int32
	var ab, ac, ad, k, f int32
	d = 0
	L = m.G0
	r = 16
	c = L - r
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = Fn548(m, N, O)
	a = m.M
	if g == d {
		f = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Fn547(m, P, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	if h == 0 {
		f = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
h:
	w = Fn2636(m, 19632480, l, h, n)
	a = m.M
	if w != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	if C != 0 {
		f = d
		goto a
	}
	Fn2323(m, p)
	a = m.M
	f = d
a:
	m.G0 = c + 16
	return f
i:
	D = 19714772
	Q = 0
	R = m.G0
	i = R - 16
	m.G0 = i
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(E+56)))
	if F == Q {
		goto j
	}
	e = F
k:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < G {
		goto l
	}
	if G == 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+28)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	H = T & -2
	U = *(*int32)(unsafe.Add(a, uint32(H+120)))
	if uint32(H+U<<1+128) <= uint32(S) {
		goto f
	}
l:
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if I != 0 {
		e = I
		goto k
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(E+8)))
	J = V + 3844
m:
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	X = Fn510(m, W, D, i+12)
	a = m.M
	if X != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4462(m, Y, D)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	K = 16963675
	q = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	j = Fn5126(m, K, q)
	a = m.M
	if j < q {
		k = q
		goto b
	}
	if j != 0 {
		goto o
	}
	k = 19619644
b:
	m.G0 = b + 16
	f = k
	goto a
f:
	J = e + 16
	goto m
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if j == 1 {
		ac = Fn5127(m, b+8, b+4)
		a = m.M
		k = ac
		goto b
	}
	ad = Fn5128(m, b+8, b+4, 0, j)
	a = m.M
	k = ad
	goto b
}
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, d, z, ap, aq, A, B, C, D, r, ar, j, E, as, h, at int32
	var k, l, au, av, F, e, G, s, H, I, J, n, aw, ax, t, K int32
	var L, N, O, P, Q, u, R, ay, S, az, c, T, aA, U, aB, i int32
	var aC, o, p, aD, aE, V, f, W, v, X, Y, Z, q, aF, aG, w int32
	var aa, ab, ac, ad, ae, af, x, ag, aH, ah, aI, g, ai, aj, y, ak int32
	var al, am, an, b int32
	var aJ, aK int64
	ao = m.G0
	d = ao - 32
	m.G0 = d
	z = 19620436
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ap != 19636064 {
		b = z
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aq != 19636064 {
		b = z
		goto a
	}
	if l0 != l1 {
		goto g
	}
	if 5 < uint32(l2) {
		goto b
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		goto b
	}
	A = 19571608
	B = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < B {
		b = A
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = B + 1
	b = A
a:
	m.G0 = d + 32
	return b
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	r = 16
	ar = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aJ
	j = 0
	E = 3
	as = m.G0
	h = as - r
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d + r
	at = 0
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	if l == at {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))) = av + -1
	Fn2386(m, l)
	a = m.M
	e = l
i:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	G = E
	s = e + 16
	H = 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I + 4
	J = 1
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	if H&J != 0 {
		t = J
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+85))))
	t = int32(uint32(ax&64) >> 6)
k:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	L = G + -1
	if L != 0 {
		G = L
		s = s + 4
		H = t
		goto j
	}
	if t == 0 {
		c = e
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	u = e + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	R = e + -4
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | ay&3
	S = N + 3824
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	c = e
c:
	m.G0 = h + 16
	if c == 0 {
		b = j
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	T = 16
	aA = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	U = 3
	aB = m.G0
	i = aB - T
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	aC = 0
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	if p == aC {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))) = aE + -1
	Fn2386(m, p)
	a = m.M
	f = p
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	W = U
	v = f + 16
	X = 0
o:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y + 4
	Z = 1
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X&Z != 0 {
		w = Z
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+85))))
	w = int32(uint32(aG&64) >> 6)
p:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
q:
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	ab = W + -1
	if ab != 0 {
		W = ab
		v = v + 4
		X = w
		goto o
	}
	if w == 0 {
		g = f
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	x = f + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	ag = f + -4
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | aH&3
	ah = ac + 3824
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = x
	g = f
d:
	m.G0 = i + 16
	if g != 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		b = j
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		b = j
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = j
	goto a
b:
	C = 19571624
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < D {
		b = C
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = D + 1
	b = C
	goto a
s:
	c = 0
	goto c
h:
	F = Fn4590(m, 19637168, E)
	a = m.M
	if F != 0 {
		e = F
		goto i
	}
	goto s
r:
	y = Fn2341(m, c, g, l2)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		b = y
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		b = y
		goto a
	}
	Fn2323(m, g)
	a = m.M
	b = y
	goto a
f:
	g = 0
	goto d
m:
	V = Fn4590(m, 19637168, U)
	a = m.M
	if V != 0 {
		f = V
		goto n
	}
	goto f
	goto f
}
func Fn2802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, o, c, J, K, L, N, O, e, f, P, Q, R, i, S int32
	var T, p, q, d, r, s, j, U, t, k, b, u, v, g, w, x int32
	var h, V, W, l, y, z, A, B, C, D, n, E, X, F, Y, G int32
	_, _ = H, L
	if l1 == 0 {
		return 19731580
	}
	if -1 < l1 {
		goto e
	}
	H = 0
	I = m.G0
	o = 16
	c = I - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16937735
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = Fn4459(m, J, K, 16855515, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[13]))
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
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	e = O + l1<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if f == N {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = Q + -1
	Fn2386(m, f)
	a = m.M
	k = f
	goto c
k:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn1228(m, U)
	a = m.M
	if t != 0 {
		b = t
		goto b
	}
	goto a
d:
	R = 19637168
	if -1 < l1 {
		goto l
	}
	Fn4503(m, 16938269, 2056)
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
	S = *(*int32)(unsafe.Add(a, _consts[54]))
	T = *(*int32)(unsafe.Add(a, _consts[55]))
	p = 3
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	d = Fn4589(m, (S+T*l1+p)&-4, (int32(uint32(q)>>14)&1+base.B2i32(q&24 != i))<<(uint(p)%32))
	a = m.M
	if d == i {
		s = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = R
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = r + 1
o:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l1
	s = d
n:
	j = s
	goto m
}
func Fn2890(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, f, n, c, e, g, h, o, p, q, r, s, i, t, u int32
	var v, w, j, x, y, z, A, k, B, C, D, E, d int32
	_, _, _, _ = s, w, A, E
	l = m.G0
	b = l - 64
	m.G0 = b
	f = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	if n != 136 {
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
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = Fn4454(m, r, 17013749, b+48)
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
		v = *(*int32)(unsafe.Add(a, _consts[10]))
		w = Fn4454(m, v, 17014712, b)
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
		z = *(*int32)(unsafe.Add(a, _consts[10]))
		A = Fn4454(m, z, 17014784, b+16)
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
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = Fn4454(m, D, 17014852, b+32)
	a = m.M
	d = C
	goto a
}
func Fn2979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, aa, i, c, y, b, o, z, p, j, q, ab, A, r, B, k int32
	var ac, ad, ae, C, s, D, E, af, F, G, t, u, ag, d, v, ah int32
	var ai, aj, H, I, f, ak, J, K, al, L, am, N, O, an, P, Q int32
	var R, ao, h, S, T, U, l, n, w, ap, V, aq, W, x, ar, X int32
	var as, Y, Z, e int32
	_ = an
	g = 0
	aa = m.G0
	i = aa - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l1+172)))
	if c == g {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y < 1073741824 {
		goto j
	}
	b = c | 1
k:
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	z = 1
	if z < o {
		goto l
	}
	p = z
m:
	if p == 1 {
		goto e
	}
	j = c + 20
	q = 1
n:
	ab = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if l0 == ab {
		goto o
	}
	A = q + 1
	if p == A {
		goto e
	}
	j = j + 4
	q = A
	goto n
a:
	m.G0 = i + 16
	return e
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	b = c
	goto k
f:
	Fn2323(m, b)
	a = m.M
	e = Z
	goto a
e:
	if b&1 != 0 {
		e = g
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		e = g
		goto a
	}
	Z = g
	goto f
l:
	p = o
	goto m
o:
	r = j
	B = q
p:
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if ac&2 == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = *(*int32)(unsafe.Add(a, uint32(k+180)))
	C = ae + -1
	s = ad + C*28
	D = s + 91548
	if 10 < uint32(C) {
		goto r
	}
	E = s + 97240
s:
	af = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	if af == k {
		goto t
	}
	F = E
u:
	G = F + 16
v:
	t = *(*int32)(unsafe.Add(a, uint32(G)))
	u = i + 12
	ag = m.G0
	d = ag - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if v == 19614240 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ah&536870912 != 0 {
		goto b
	}
	ai = Fn2866(m, v, 19614240)
	a = m.M
	if ai != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
g:
	m.G0 = d + 16
	if w == 0 {
		goto w
	}
	if b&1 != 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	V = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = aq
	goto a
x:
	x = 0
	if b&1 != 0 {
		e = x
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	X = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		e = x
		goto a
	}
	Z = x
	goto f
q:
	G = k + 132
	goto v
r:
	E = D
	goto s
t:
	F = D
	goto u
w:
	W = B + 1
	if W < o {
		r = r + 4
		B = W
		goto p
	}
	goto x
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aj != 19646544 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if H != -1 {
		R = H
		goto i
	}
y:
	I = Fn2347(m, l2)
	a = m.M
	if I != -1 {
		R = I
		goto i
	}
	f = Fn4477(m)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f+4)))
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if ak == J {
		goto z
	}
	Fn4456(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto g
i:
	ao = Fn1934(m, t, l2, R, d+12)
	a = m.M
	if ao != -3 {
		goto A
	}
	l = 0
	n = -1
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	w = n
	goto g
z:
	K = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if K != 19614240 {
		goto B
	}
	N = 17017318
	O = J
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	an = Fn4454(m, O, N, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
	goto c
B:
	al = Fn2866(m, K, 19614240)
	a = m.M
	if al != 0 {
		goto D
	}
	L = 17017359
E:
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	N = L
	O = am
	goto C
D:
	L = 17017318
	goto E
A:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		S = 0
		l = S
		n = S
		goto d
	}
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		l = h
		n = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	l = h
	n = T
	goto d
}
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, x, g, h, y, i, d, z, A int32
	var j, B, k, C, D, E, F, e, l, f, n, o, p, c int32
	_, _, _ = t, x, F
	q = m.G0
	b = q - 64
	m.G0 = b
	if l1 != 0 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
		if u&1 == 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16943047
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
			g = -1
			h = b + 32
			y = m.G0
			i = 16
			d = y - i
			m.G0 = d
			z = *(*int32)(unsafe.Add(a, _consts[0]))
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
			A = Fn5582(m, z, 16941618, 16963158, h)
			a = m.M
			m.G0 = d + i
			if A < 0 {
				c = g
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
				if B&16 != 0 {
					e = 0
					l = l0 + 440
					f = *(*int32)(unsafe.Add(a, uint32(l)))
					n = *(*int32)(unsafe.Add(a, uint32(l1)))
					if 1073741823 < n {
					} else {
						*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
					}
					*(*int32)(unsafe.Add(a, uint32(l))) = l1
					o = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < o {
						c = e
					} else {
						p = o + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = p
						if p != 0 {
							c = e
						} else {
							Fn2323(m, f)
							a = m.M
							c = e
						}
					}
				} else {
					k = 12
					C = *(*int32)(unsafe.Add(a, uint32(j+k)))
					D = *(*int32)(unsafe.Add(a, uint32(l0+k)))
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
					E = *(*int32)(unsafe.Add(a, _consts[10]))
					F = Fn4454(m, E, 17026280, b+16)
					a = m.M
					c = g
				}
			}
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16943047
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
			w = *(*int32)(unsafe.Add(a, _consts[10]))
			x = Fn4454(m, w, 17027074, b+48)
			a = m.M
			c = -1
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16943047
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
		s = *(*int32)(unsafe.Add(a, _consts[10]))
		t = Fn4454(m, s, 17026985, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 64
	return c
}
func Fn3026(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn2060(m, l0, l1)
	a = m.M
	l = K
c:
	m.G0 = b + 32
	return l
m:
	q = 19700032
	j = b + 28
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	e = *(*int32)(unsafe.Add(a, uint32(c+192)))
	f = w + (e^2462504)&4095*12
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	if L != e {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	if N != q {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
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
	Fn2323(m, d)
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
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = Fn4454(m, ac, 16806275, b)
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
	P = *(*int32)(unsafe.Add(a, _consts[62]))
	if P != 19646544 {
		g = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[63]))
	if 100 < Q {
		g = e
		goto b
	}
	R = Fn2851(m, w, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c+192)))
	g = S
b:
	T = Fn2871(m, c, q, j)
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
	U = *(*int32)(unsafe.Add(a, _consts[62]))
	if U != 19646544 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[63]))
	if 100 < V {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))) = W & -2
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))) = q
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	if A != 0 {
		goto a
	}
	Fn2323(m, s)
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
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = Fn4454(m, ah, 16806275, b+16)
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
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = Fn4454(m, V, 17025033, l)
	a = m.M
	e = -1
a:
	m.G0 = l + 16
	q = e
d:
	m.G0 = b + 32
	return q
o:
	v = 19700032
	o = b + 28
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	f = *(*int32)(unsafe.Add(a, uint32(c+192)))
	g = F + (f^2462504)&4095*12
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	if ab != f {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	if ac != v {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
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
	Fn2323(m, d)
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
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = Fn4454(m, aq, 16806275, b)
	a = m.M
	q = -1
	goto d
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+84))))
	if Y&16 != 0 {
		Z = Fn2066(m, l0, l1)
		a = m.M
		e = Z
		goto a
	}
	u = Fn2363(m, l0)
	a = m.M
	if u == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4467(m, aa, 16940812)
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
	Fn2323(m, n)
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
	ae = *(*int32)(unsafe.Add(a, _consts[62]))
	if ae != 19646544 {
		h = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[63]))
	if 100 < af {
		h = f
		goto c
	}
	ag = Fn2851(m, F, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c+192)))
	h = ah
c:
	ai = Fn2871(m, c, v, o)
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
	aj = *(*int32)(unsafe.Add(a, _consts[62]))
	if aj != 19646544 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	if 100 < ak {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61]))) = al & -2
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	H = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = H + 1
u:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))) = v
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	if J != 0 {
		goto b
	}
	Fn2323(m, x)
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
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = Fn4454(m, av, 16806275, b+16)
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
func Fn3228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, c, r, aa, s, ab, t, i, u, ac, ad, v, ae, w, af, x int32
	var ag, ah, ai, y, aj, z, A, ak, al, B, am, C, D, E, an, F int32
	var b, ao, j, ap, k, aq, G, l, ar, o, e, H, I, J, K, p int32
	var L, N, O, q, P, Q, as, g, f, R, at, S, T, U, h, V int32
	var W, au, X, n, d int32
	var Y float64
	_, _, _ = ai, ak, al
	Z = m.G0
	c = Z - 48
	m.G0 = c
	Y = Fn1450(m, l0)
	a = m.M
	if base.F64_ne(Y, float64(-1)) != 0 {
		goto d
	}
	r = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if s == r {
		t = r
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = ab
g:
	if t == 0 {
		goto d
	}
	i = -1
	u = 0
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if v == u {
		w = u
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = ae
h:
	af = Fn4470(m, w, ac)
	a = m.M
	if af == 0 {
		d = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	if x == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = Fn4454(m, ah, 16952509, c+32)
	a = m.M
	d = i
a:
	m.G0 = c + 48
	return d
d:
	B = -1
	am = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	C = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if C < 0 {
		goto j
	}
	D = C
k:
	E = 4
	an = *(*int32)(unsafe.Add(a, uint32(l2+E)))
	F = 0
	b = Fn5795(m, Y, am, D, int32(uint32(an)>>1)&E, F)
	a = m.M
	if b == F {
		d = B
		goto a
	}
	if b&3 == 0 {
		e = b
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 0 {
		goto l
	}
	f = b - b
m:
	if l4 == 0 {
		goto n
	}
	R = -1
	at = Fn3257(m, l4, b, f)
	a = m.M
	if R < at {
		goto e
	}
	Fn2582(m, b)
	a = m.M
	d = R
	goto a
i:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = 0
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if !(A < aj) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
		*(*int32)(unsafe.Add(a, uint32(c))) = A
		ak = Fn4454(m, z, 16952452, c)
		a = m.M
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	al = Fn4454(m, z, 16952399, c+16)
	a = m.M
	d = i
	goto a
j:
	D = 6
	goto k
c:
	f = g - b
	goto m
b:
	H = e + -5
	I = e + -4
o:
	J = 4
	K = H + J
	p = I + J
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = p
		goto o
	}
	O = K
	q = p
p:
	P = 1
	Q = O + P
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as != 0 {
		O = Q
		q = q + P
		goto p
	}
	g = Q
	goto c
l:
	j = b + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ap == 0 {
		g = j
		goto c
	}
	k = b + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aq == 0 {
		g = k
		goto c
	}
	G = 3
	l = b + G
	if l&G == 0 {
		e = l
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ar == 0 {
		g = l
		goto c
	}
	o = b + 4
	if o&3 != 0 {
		g = o
		goto c
	}
	e = o
	goto b
e:
	Fn2582(m, b)
	a = m.M
	d = 0
	goto a
n:
	if f != 1 {
		goto q
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	T = S & 255
	if S < 0 {
		goto r
	}
	U = T*24 + 19724404
s:
	n = U
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	if n != 0 {
		goto e
	}
	Fn2582(m, b)
	a = m.M
	d = B
	goto a
q:
	h = Fn3297(m, f, 127)
	a = m.M
	if h != 0 {
		goto t
	}
	n = 0
	goto f
r:
	U = T<<5 + 19723380
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if V&32 == 0 {
		goto u
	}
	if V&64 != 0 {
		goto v
	}
	W = 28
w:
	X = h + W
x:
	if f == 0 {
		goto y
	}
	base.MemoryCopy(m, X, b, f)
y:
	n = h
	goto f
u:
	au = *(*int32)(unsafe.Add(a, uint32(h+28)))
	X = au
	goto x
v:
	W = 20
	goto w
}
func Fn3418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, c, d, o, p, I, q, J, K, f, r, s, e, i, L, N int32
	var t, O, u, P, v, Q, w, g, x, y, z, A, B, R, h, C int32
	var S, T, j, U, k, D, E, V, W, l, X, Y, n, F, G, b int32
	_ = Y
	H = m.G0
	c = H - 16
	m.G0 = c
	d = Fn1784(m, l0)
	a = m.M
	if d != 0 {
		goto e
	}
	b = 0
a:
	m.G0 = c + 16
	return b
e:
	o = c + 12
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 19611248 {
		goto f
	}
	if p != 19614240 {
		goto g
	}
f:
	I = Fn1954(m, l1, d, o)
	a = m.M
	f = I
b:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if f == 0 {
		b = 19619644
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto h
	}
	i = 0
	L = *(*int32)(unsafe.Add(a, _consts[66]))
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if t == i {
		u = i
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = O
i:
	P = Fn4470(m, u, L)
	a = m.M
	if P == 0 {
		b = i
		goto a
	}
	v = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Q + 88
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if g == v {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	b = 19619644
	goto a
g:
	q = Fn506(m, l1, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if q != 0 {
		f = 1
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[65]))
	K = Fn4474(m, J)
	a = m.M
	if K == 0 {
		f = -1
		goto b
	}
	Fn4479(m)
	a = m.M
	f = 0
	goto b
h:
	z = 19619644
	if e == z {
		b = z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if B&16777216 == 0 {
		goto j
	}
	R = m.G0
	h = R - 16
	m.G0 = h
	C = Fn1789(m, e, h+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if S == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, T, 16876685)
	a = m.M
k:
	m.G0 = h + 16
	if uint32(C) < 256 {
		goto l
	}
	j = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, U, 17018504)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		b = j
		goto a
	}
	Fn2323(m, k)
	a = m.M
	b = j
	goto a
j:
	if B&134217728 != 0 {
		b = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	l = 0
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = Fn4454(m, X, 16823712, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		b = l
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		b = l
		goto a
	}
	Fn2323(m, n)
	a = m.M
	b = l
	goto a
l:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = V
	goto a
}
func Fn3494(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, e, v, f, J, s, w, K, k, L, N, O, d, l, x, y int32
	var z, t, A, B, C, u, h, n, o, p, g, P, b, Q, D, E int32
	var R, S, T, U, V, W, c, i, F, X, G, Y, q, H, I, j int32
	r = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == r {
		j = r
		goto b
	}
	v = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	J = *(*int32)(unsafe.Add(a, uint32(e+v)))
	if J <= f {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if s&32 == 0 {
		goto e
	}
	if s&64 != 0 {
		goto f
	}
	w = 28
g:
	k = e + w
h:
	switch int32(uint32(s)>>2)&7 + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+f<<2)))
	d = O
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	if 255 < uint32(d) {
		goto l
	}
	l = d
m:
	if uint32(l) < 128 {
		goto n
	}
	x = l<<5 + 19723380
o:
	return x
b:
	return j
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = q
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		j = q
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		j = q
		goto b
	}
	Fn2323(m, e)
	a = m.M
	j = q
	goto b
e:
	K = *(*int32)(unsafe.Add(a, uint32(e+28)))
	k = K
	goto h
f:
	w = 20
	goto g
l:
	y = 1
	if 128 <= uint32(d) {
		goto p
	}
	z = 1
	h = 20
	n = z
	o = 0
	p = 64
	g = z
c:
	if uint32(y) < uint32(int32(uint32(h^2147483647)>>(uint(base.I32_ctz(g))%32))) {
		goto q
	}
	P = Fn4493(m)
	a = m.M
	c = P
a:
	if c == 0 {
		j = r
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if i&28 != 8 {
		goto r
	}
	if i&32 == 0 {
		goto s
	}
	if i&64 != 0 {
		goto t
	}
	F = 28
u:
	*(*uint16)(unsafe.Add(a, uint32(c+F))) = uint16(d)
	return c
j:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k+f<<1))))
	d = N
	goto k
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+f))))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	l = L
	goto m
n:
	x = l*24 + 19724404
	goto o
v:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, W, 16782867)
	a = m.M
	c = V
	goto a
p:
	t = 28
	if !(256 <= uint32(d)) {
		A = 1
		B = 0
		h = t
		n = A
		o = B
		p = B
		g = A
		goto c
	}
	if !(65536 <= uint32(d)) {
		C = 0
		h = t
		n = C
		o = 1
		p = C
		g = 2
		goto c
	}
	if 1114112 <= uint32(d) {
		goto v
	}
	u = 0
	h = t
	n = u
	o = u
	p = u
	g = 4
	goto c
q:
	b = Fn2589(m, h+g*2)
	a = m.M
	if b == 0 {
		Q = Fn4493(m)
		a = m.M
		c = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	D = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = D + 1
w:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = y
	E = b + 16
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = R&-256 | g<<2 | p | 32
	if !(127 < uint32(d)) {
		S = 0
		*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(S)
		c = b
		goto a
	}
	if n != 0 {
		T = 0
		*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(T)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if o != 0 {
		U = 0
		*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(U)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	c = b
	goto a
r:
	if i&32 == 0 {
		goto x
	}
	if i&64 != 0 {
		goto y
	}
	G = 28
z:
	*(*int32)(unsafe.Add(a, uint32(c+G))) = d
	return c
s:
	X = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(d)
	return c
t:
	F = 20
	goto u
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	return c
y:
	G = 20
	goto z
}
func Fn3537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aI, d, t, f, b, L, aJ, aK, aL, c, N, O, u, v, P, aM int32
	var Q, w, R, S, aN, T, x, U, V, aO, W, j, aP, g, k, X int32
	var aQ, Y, y, z, Z, aR, aa, A, B, ab, aS, ac, l, n, ad, aT int32
	var e, aU, ae, C, aV, aW, af, ag, D, aX, h, ah, ai, aj, o, ak int32
	var al, am, an, E, ao, ap, F, G, aq, aY, ar, as, at, i, au, p int32
	var q, av, aw, H, ax, ay, I, az, aA, r, aB, J, aC, aD, K, aE int32
	var s, aZ, a0, aF, a1, aG, aH int32
	var a2, a3 int64
	aI = m.G0
	d = aI - 16
	m.G0 = d
	if 1 <= l2 {
		goto j
	}
	aH = 0
k:
	m.G0 = d + 16
	return aH
j:
	t = 0
	f = t
	b = t
	L = t
l:
	switch l0 + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1+b<<2)))
	c = aL
e:
	if L == 0 {
		goto o
	}
	N = d + 4
	if c != 931 {
		goto p
	}
	O = -1
	u = b + O
	switch l0 + O {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if u < 0 {
		goto a
	}
	x = b<<2 + l1 + -4
	U = b
s:
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = Fn3288(m, V)
	a = m.M
	if aO == 0 {
		j = V
		goto d
	}
	W = U + -1
	if W < 1 {
		goto a
	}
	x = x + -4
	U = W
	goto s
t:
	aH = s
	goto k
n:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l1+b<<1))))
	c = aK
	goto e
m:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	c = aJ
	goto e
f:
	if i < 1 {
		s = f
		goto g
	}
	if i == 1 {
		J = f
		aC = 0
		goto u
	}
	au = 0
	p = l3 + f<<2
	q = d + 4
	av = au
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l4)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(H) < uint32(aw) {
		goto w
	}
	ax = H
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(I) < uint32(ay) {
		goto y
	}
	az = I
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	*(*int32)(unsafe.Add(a, uint32(p+4))) = I
	aA = 8
	r = av + -2
	if au-i&2147483646 != r {
		p = p + aA
		q = q + aA
		av = r
		goto v
	}
	aB = f - r
	if i&1 == 0 {
		s = aB
		goto g
	}
	J = aB
	aC = 0 - r
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = *(*int32)(unsafe.Add(a, uint32(d+4+aC<<2)))
	if uint32(K) < uint32(aD) {
		goto A
	}
	aE = K
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aE
	*(*int32)(unsafe.Add(a, uint32(l3+J<<2))) = K
	s = J + 1
g:
	if 1114111 < uint32(c) {
		aF = 0
		goto C
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[68]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<8|c&127<<1)+uint32(_consts[69]))))
	aF = a0
C:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[70]))))
	aG = b + 1
	if aG != l2 {
		f = s
		b = aG
		L = int32(uint32(a1)>>13) & 1
		goto l
	}
	goto t
o:
	C = d + 4
	if 1114111 < uint32(c) {
		af = 0
		goto D
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[68]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<8|c&127<<1)+uint32(_consts[69]))))
	af = aW
D:
	ag = af << 4
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[71])))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[72]))))
	if aX&64 == 0 {
		goto E
	}
	h = D >> 24
	if h < 1 {
		goto h
	}
	ah = h & 3
	ai = D & 65535 << 2
	if uint32(h) < 4 {
		ao = 0
		goto F
	}
	aj = 0
	o = aj
	ak = aj
G:
	al = C + o
	am = ai + 17119552 + o
	a2 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(al))) = a2
	an = 8
	a3 = *(*int64)(unsafe.Add(a, uint32(am+an)))
	*(*int64)(unsafe.Add(a, uint32(al+an))) = a3
	E = ak + 4
	if h&2147483644 != E {
		o = o + 16
		ak = E
		goto G
	}
	if ah == 0 {
		goto h
	}
	ao = E
F:
	ap = ao << 2
	F = ap + ai + 17119552
	G = C + ap
	aq = ah
H:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	ar = 4
	as = aq + -1
	if as != 0 {
		F = F + ar
		G = G + ar
		aq = as
		goto H
	}
h:
	at = h
I:
	i = at
	goto f
i:
	i = ae
	goto f
p:
	aU = Fn3283(m, c, N)
	a = m.M
	ae = aU
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	ae = 1
	goto i
a:
	e = 963
	goto b
d:
	aP = Fn3287(m, j)
	a = m.M
	if aP == 0 {
		goto a
	}
	g = b + 1
	if l2 <= g {
		l = j
		n = g
		goto c
	}
	switch l0 + -1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	A = b<<2 + l1 + 4
	B = g
L:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = Fn3288(m, ab)
	a = m.M
	if aS == 0 {
		l = ab
		n = B
		goto c
	}
	ac = B + 1
	if l2 == ac {
		e = 962
		goto b
	}
	A = A + 4
	B = ac
	goto L
M:
	w = b<<1 + l1 + -2
	R = b
N:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aN = Fn3288(m, S)
	a = m.M
	if aN == 0 {
		j = S
		goto d
	}
	T = R + -1
	if T < 1 {
		goto a
	}
	w = w + -2
	R = T
	goto N
O:
	v = b
P:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+v))))
	aM = Fn3288(m, P)
	a = m.M
	if aM == 0 {
		j = P
		goto d
	}
	Q = v + -1
	if Q < 1 {
		goto a
	}
	v = Q
	goto P
q:
	if u < 0 {
		goto a
	}
	goto O
r:
	if u < 0 {
		goto a
	}
	goto M
c:
	ad = 962
	if n == l2 {
		e = ad
		goto b
	}
	aT = Fn3287(m, l)
	a = m.M
	if aT == 0 {
		e = ad
		goto b
	}
	goto a
K:
	y = b<<1 + l1 + 2
	z = g
Q:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aR = Fn3288(m, Z)
	a = m.M
	if aR == 0 {
		l = Z
		n = z
		goto c
	}
	aa = z + 1
	if l2 != aa {
		y = y + 2
		z = aa
		goto Q
	}
	e = 962
	goto b
J:
	k = g
R:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	aQ = Fn3288(m, X)
	a = m.M
	if aQ == 0 {
		l = X
		n = k
		goto c
	}
	Y = k + 1
	if l2 != Y {
		k = Y
		goto R
	}
	e = 962
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(C))) = D + c
	at = 1
	goto I
w:
	ax = aw
	goto x
y:
	az = ay
	goto z
A:
	aE = aD
	goto B
}
func Fn3569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, h, s, P, f, t, g, l, u, v, b, Q, R, w, S, T int32
	var U, x, V, W, X, y, Y, n, z, o, A, B, c, Z, aa, C int32
	var ab, ac, ad, D, ae, af, ag, E, ah, p, F, ai, aj, ak, i, al int32
	var am, G, an, q, H, I, d, ao, ap, J, aq, ar, as, K, at, au int32
	var av, L, aw, r, N, j, O, e int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k&32 == 0 {
		goto d
	}
	if k&64 != 0 {
		goto e
	}
	s = 28
f:
	f = l0 + s
g:
	t = int32(uint32(k)>>2) & 7
	g = 19571624
	switch h {
	case 0:
		e = g
		goto a
	case 1:
		goto h
	default:
	}
	if 1 <= h {
		goto i
	}
	j = 0
b:
	if j != 0 {
		goto j
	}
	O = 19571624
k:
	e = O
a:
	return e
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = P
	goto g
e:
	s = 20
	goto f
l:
	q = f
	H = h
	I = 0
m:
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1114111 < uint32(d) {
		J = 0
		goto n
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[68]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<8|d&127<<1)+uint32(_consts[69]))))
	J = ap
n:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[70]))))
	if int32(uint32(aq)>>3)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(d) {
		K = 0
		goto o
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[68]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<8|d&127<<1)+uint32(_consts[69]))))
	K = as
o:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[70]))))
	if int32(uint32(at)>>6)&1 != 0 {
		e = g
		goto a
	}
	if I != 0 {
		r = 1
		goto p
	}
	if 1114111 < uint32(d) {
		L = 0
		goto q
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[68]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<8|d&127<<1)+uint32(_consts[69]))))
	L = av
q:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(L<<4)+uint32(_consts[70]))))
	r = base.B2i32(int32(uint32(aw)>>7)&1 != 0)
p:
	N = H + -1
	if N != 0 {
		q = q + 4
		H = N
		I = r
		goto m
	}
	j = r
	goto b
h:
	switch t + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	i = ak
c:
	if 1114111 < uint32(i) {
		G = 0
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[68]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<8|i&127<<1)+uint32(_consts[69]))))
	G = am
t:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[70]))))
	j = base.B2i32(int32(uint32(an)>>7)&1 != 0)
	goto b
i:
	switch t + -1 {
	case 0:
		goto u
	case 1:
	default:
		goto l
	}
	o = f
	A = h
	B = 0
v:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if 1114111 < uint32(c) {
		C = 0
		goto w
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[68]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<8|c&127<<1)+uint32(_consts[69]))))
	C = aa
w:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[70]))))
	if int32(uint32(ab)>>3)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(c) {
		D = 0
		goto x
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[68]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<8|c&127<<1)+uint32(_consts[69]))))
	D = ad
x:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[70]))))
	if int32(uint32(ae)>>6)&1 != 0 {
		e = g
		goto a
	}
	if B != 0 {
		p = 1
		goto y
	}
	if 1114111 < uint32(c) {
		E = 0
		goto z
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[68]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<8|c&127<<1)+uint32(_consts[69]))))
	E = ag
z:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(E<<4)+uint32(_consts[70]))))
	p = base.B2i32(int32(uint32(ah)>>7)&1 != 0)
y:
	F = A + -1
	if F != 0 {
		o = o + 2
		A = F
		B = p
		goto v
	}
	j = p
	goto b
u:
	l = f
	u = h
	v = 0
A:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 1114111 < uint32(b) {
		w = 0
		goto B
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[68]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<8|b&127<<1)+uint32(_consts[69]))))
	w = R
B:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[70]))))
	if int32(uint32(S)>>3)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(b) {
		x = 0
		goto C
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[68]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<8|b&127<<1)+uint32(_consts[69]))))
	x = U
C:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[70]))))
	if int32(uint32(V)>>6)&1 != 0 {
		e = g
		goto a
	}
	if v != 0 {
		n = 1
		goto D
	}
	if 1114111 < uint32(b) {
		y = 0
		goto E
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[68]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<8|b&127<<1)+uint32(_consts[69]))))
	y = X
E:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[70]))))
	n = base.B2i32(int32(uint32(Y)>>7)&1 != 0)
D:
	z = u + -1
	if z != 0 {
		l = l + 1
		u = z
		v = n
		goto A
	}
	j = n
	goto b
s:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	i = aj
	goto c
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	i = ai
	goto c
j:
	O = 19571608
	goto k
}
func Fn3637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn2349(m, b, c)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn2341(m, b, c, l2)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn547(m, b, c)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 4)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn548(m, b, c)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 12)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17031056
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, G, H, o, j, p, b, q, g, k, r, I, s, t int32
	var u, l, v, c, J, w, d, x, K, y, z, A, L, B, N, O int32
	var P, Q, R, h, C, D, E, F, e int32
	_ = R
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	x = Fn540(m, b, c, w)
	a = m.M
	if x != 19620436 {
		h = x
		goto n
	}
	K = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = z
	if z != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	A = 4
	L = *(*int32)(unsafe.Add(a, uint32(c+A)))
	B = 12
	N = *(*int32)(unsafe.Add(a, uint32(L+B)))
	O = *(*int32)(unsafe.Add(a, uint32(b+A)))
	P = *(*int32)(unsafe.Add(a, uint32(O+B)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17021101
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = Fn4454(m, Q, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	I = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, I, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 44)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16980149
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 48)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16979947
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 52)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17031053
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 56)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16943628
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 60)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16777680
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn567(m, b, c)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 80, 4, 16980130)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn568(m, b, c)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 88, 12, 16980143)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 96, 44, 16980122)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 100, 48, 16980115)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 104, 52, 16980140)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 108, 56, 16980109)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 112, 60, 16980072)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 116)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16984757
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 120)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16984865
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 124, 116, 16980126)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 128, 120, 16980127)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, i, F, G, o, j, p, b, q, g, k, r, H, s, t int32
	var u, l, v, c, I, d, w, J, x, y, z, K, A, L, N, O int32
	var P, Q, h, B, C, D, E, e int32
	_ = Q
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19649712 {
		goto j
	}
	if n != 19649924 {
		goto k
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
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
	if q == 19649712 {
		goto l
	}
	if q != 19649924 {
		goto m
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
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
	w = Fn540(m, b, c, 136)
	a = m.M
	if w != 19620436 {
		h = w
		goto n
	}
	J = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+A)))
	N = *(*int32)(unsafe.Add(a, uint32(b+z)))
	O = *(*int32)(unsafe.Add(a, uint32(N+A)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16975358
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4454(m, P, 17025835, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, G, 16801931)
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
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, H, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn557(m, b, c, 140, 136, 16980112)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, g, z, A, n, h, o, b, p, f, i, q, B, r, s int32
	var t, j, u, c, k, v, w, x, y, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19649712 {
		goto i
	}
	if l != 19649924 {
		goto j
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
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
	if p == 19649712 {
		goto k
	}
	if p != 19649924 {
		goto l
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 19619644 {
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
	k = Fn506(m, b, c)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, A, 16801931)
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
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, B, 16801931)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn3852(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	if v == 19611248 {
		goto r
	}
	if v != 19614240 {
		goto i
	}
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 19611248 {
		goto s
	}
	if w != 19614240 {
		goto i
	}
s:
	Z = m.G0
	c = Z - 16
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aa != 19646544 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if x != -1 {
		q = x
		goto j
	}
t:
	y = Fn2347(m, l2)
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
	Fn5245(m, 16794901, 17018182)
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
	if aG != 19608144 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if U != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = b + 12
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if I == 19611248 {
		goto w
	}
	if I != 19614240 {
		goto x
	}
w:
	ap = Fn1954(m, l0, l2, H)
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
	if N == 19611248 {
		goto y
	}
	if N != 19614240 {
		goto z
	}
y:
	as = Fn1954(m, l1, l2, L)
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
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ab = Fn1934(m, l0, l2, q, c+8)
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
	ac = Fn1934(m, l1, l2, q, c+12)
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
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	ah = m.G0
	h = ah - 16
	m.G0 = h
	if l2 == ag {
		goto g
	}
	G = Fn3381(m, l2)
	a = m.M
	if G == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	ai = Fn4459(m, E, F, 16928797, h)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	if F != aj {
		goto g
	}
	i = Fn4477(m)
	a = m.M
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[74]))
	am = Fn4470(m, i, al)
	a = m.M
	if am == ak {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if an != 0 {
		goto o
	}
	ao = Fn2355(m, i, 19717060, l2)
	a = m.M
o:
	Fn4456(m, i)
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
	J = Fn506(m, l0, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	if J != 0 {
		j = 1
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[65]))
	ar = Fn4474(m, aq)
	a = m.M
	if ar == 0 {
		j = -1
		goto d
	}
	Fn4479(m)
	a = m.M
	j = 0
	goto d
z:
	O = Fn506(m, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	if O != 0 {
		k = 1
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[65]))
	au = Fn4474(m, at)
	a = m.M
	if au == 0 {
		k = -1
		goto f
	}
	Fn4479(m)
	a = m.M
	k = 0
	goto f
A:
	av = 0
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	aw = m.G0
	l = aw - 16
	m.G0 = l
	if l2 == av {
		goto h
	}
	S = Fn3381(m, l2)
	a = m.M
	if S == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	ax = Fn4459(m, Q, R, 16928797, l)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[74]))
	if R != ay {
		goto h
	}
	n = Fn4477(m)
	a = m.M
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[74]))
	aB = Fn4470(m, n, aA)
	a = m.M
	if aB == az {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n+36)))
	if aC != 0 {
		goto p
	}
	aD = Fn2355(m, n, 19717060, l2)
	a = m.M
p:
	Fn4456(m, n)
	a = m.M
h:
	m.G0 = l + 16
	goto e
l:
	u = Fn1684(m, U, t, l2, o)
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
	Fn2323(m, p)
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
func Fn4097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, s, t, u, ac, v, ad, ae, w, d, x, af, y, z, A, ag int32
	var ah, ai, aj, B, f, C, D, b, E, ak, al, am, g, F, G, j int32
	var H, I, J, an, K, ao, ap, L, e, N, aq, O, P, Q, ar, as int32
	var at, au, R, h, S, T, c, U, av, V, aw, i, W, X, Y, k int32
	var o, Z, aa, l, p, q, n, ab, ax int32
	_ = ax
	r = 0
	if l2 < r {
		Y = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2147483647
	if l0 == 19619644 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t != 19610276 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(u) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = ac * (1 - u&3)
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
r:
	if l1 == 19619644 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I != 19610276 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 15 < uint32(J) {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	k = an * (1 - J&3)
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
s:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if -1 < o {
		goto t
	}
	Z = o + l2
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	if -1 < Z {
		goto l
	}
	aa = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aa
l:
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if -1 < l {
		goto v
	}
	p = l + l2
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	if -1 < p {
		n = p
		goto m
	}
	q = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	n = q
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab < n {
		goto x
	}
y:
	return 1
i:
	return Y
j:
	v = *(*int32)(unsafe.Add(a, uint32(t+48)))
	if v == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v+132)))
	if ad == 0 {
		goto n
	}
	ae = m.G0
	w = ae - 16
	m.G0 = w
	d = Fn509(m, l0)
	a = m.M
	if d != 0 {
		goto z
	}
	b = -1
c:
	m.G0 = w + 16
	if b != -1 {
		j = b
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if E == 0 {
		j = b
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ak == 0 {
		j = b
		goto a
	}
	return 0
n:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	g = Fn3310(m, 16920040)
	a = m.M
	if g == al {
		goto d
	}
	Fn4458(m, s, am, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	return 0
z:
	x = Fn1792(m, d)
	a = m.M
	if x != -1 {
		f = x
		goto o
	}
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if z == af {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if A == 0 {
		goto e
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = Fn4470(m, A, ah)
	a = m.M
	if ai == ag {
		goto e
	}
	Fn4460(m, y)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj&3 == 2 {
		goto A
	}
	B = 2147483647
B:
	f = B
o:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		b = f
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		b = f
		goto c
	}
	Fn2323(m, d)
	a = m.M
	b = f
	goto c
e:
	f = -1
	goto o
A:
	B = -2147483648
	goto B
k:
	K = *(*int32)(unsafe.Add(a, uint32(I+48)))
	if K == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K+132)))
	if ao == 0 {
		goto p
	}
	ap = m.G0
	L = ap - 16
	m.G0 = L
	e = Fn509(m, l1)
	a = m.M
	if e != 0 {
		goto C
	}
	c = -1
f:
	m.G0 = L + 16
	if c != -1 {
		k = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if U == 0 {
		k = c
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if av == 0 {
		k = c
		goto b
	}
	return 0
p:
	V = 0
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	i = Fn3310(m, 16920040)
	a = m.M
	if i == V {
		goto g
	}
	Fn4458(m, H, aw, i)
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
	Fn2323(m, i)
	a = m.M
g:
	Y = V
	goto i
C:
	N = Fn1792(m, e)
	a = m.M
	if N != -1 {
		h = N
		goto q
	}
	aq = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if P == aq {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if Q == 0 {
		goto h
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = Fn4470(m, Q, as)
	a = m.M
	if at == ar {
		goto h
	}
	Fn4460(m, O)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if au&3 == 2 {
		goto D
	}
	R = 2147483647
E:
	h = R
q:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		c = h
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		c = h
		goto f
	}
	Fn2323(m, e)
	a = m.M
	c = h
	goto f
h:
	h = -1
	goto q
D:
	R = -2147483648
	goto E
t:
	if o < l2 {
		goto l
	}
	aa = 0 + l2
	goto u
v:
	if l < l2 {
		n = l
		goto m
	}
	q = 0 + l2
	goto w
x:
	ax = base.I32_div_s(n+(ab^-1), int32(1))
	goto y
}
func Fn4214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, d, ab, ac, g, h, ad, ae, z, A, p, e, B, C, D, E int32
	var F, q, G, af, H, ag, b, i, I, j, ah, r, J, ai, s, K int32
	var L, t, N, O, aj, u, P, ak, f, al, am, an, Q, R, v, ao int32
	var w, k, ap, S, c, T, x, aq, ar, U, as, V, W, l, y, X int32
	var n, Y, Z, o int32
	var at, au, av, aw, ax int64
	aa = m.G0
	d = aa - 16
	m.G0 = d
	if l3 != 0 {
		goto h
	}
	b = 19731580
a:
	if b != 0 {
		goto i
	}
	o = -1
b:
	m.G0 = d + 16
	return o
i:
	if l3 < 1 {
		goto c
	}
	if l3 == 1 {
		N = 0
		goto j
	}
	i = b + 20
	I = 0
	j = l2 + 12
k:
	ah = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
l:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = r
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(ai)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	L = 8
	t = I + 2
	if l3&2147483646 != t {
		i = i + L
		I = t
		j = j + L
		goto k
	}
	if l3&1 == 0 {
		goto c
	}
	N = t
j:
	O = N << 2
	aj = *(*int32)(unsafe.Add(a, uint32(l2+8+O)))
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+16+O))) = u
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	f = Fn4236(m, ak, b, 1)
	a = m.M
	if f != 0 {
		goto o
	}
	v = -1
p:
	if 0 <= v {
		goto q
	}
	n = -1
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		o = n
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		o = n
		goto b
	}
	Fn2323(m, b)
	a = m.M
	o = n
	goto b
h:
	if !(-1 < l3) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(l3) {
		goto s
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	g = ac + l3<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if h == ab {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = ae + -1
	Fn2386(m, h)
	a = m.M
	p = h
t:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	e = p
u:
	B = l3 << 2
	if B == 0 {
		goto v
	}
	base.MemoryFill(m, e+16, int32(0), B)
v:
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	q = e + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	G = e + -4
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | af&3
	H = C + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	b = e
	goto a
e:
	b = 0
	goto a
w:
	A = Fn4493(m)
	a = m.M
	if A != 0 {
		e = A
		goto u
	}
	goto e
d:
	z = Fn4590(m, 19637168, l3)
	a = m.M
	if z != 0 {
		p = z
		goto t
	}
	goto e
s:
	if 536870907 < uint32(l3) {
		goto w
	}
	goto d
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = au
	k = -1
	ap = m.G0
	S = 16
	c = ap - S
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	T = w + 8
	av = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(c))) = av
	x = w + S
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = Fn4148(m, c, aq+1)
	a = m.M
	if ar == k {
		y = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = as
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	if W == 0 {
		y = k
		goto f
	}
	l = U + V*44
	*(*int32)(unsafe.Add(a, uint32(l))) = 81
	*(*int32)(unsafe.Add(a, uint32(l+4))) = v
	aw = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = ax
	y = 0
f:
	m.G0 = c + 16
	if y == -1 {
		goto x
	}
	X = 0
y:
	n = X
	goto r
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	am = *(*int32)(unsafe.Add(a, uint32(al+728)))
	an = Fn4234(m, am, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	v = an
	goto p
x:
	X = k
	goto y
}
func Fn4254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, d, y, ab, z, ac, A, ad, ae, af, ag, ah, B, k, l, n int32
	var ai, aj, ak, C, D, al, o, E, g, F, G, H, p, am, q, r int32
	var an, ao, ap, aq, I, b, J, K, ar, L, h, N, O, as, s, t int32
	var u, P, f, v, i, Q, R, at, au, c, av, S, aw, w, ax, ay int32
	var az, T, U, aA, x, V, W, X, j, Y, Z, e int32
	aa = m.G0
	d = aa - 16
	m.G0 = d
	y = l0 + 48
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ab + 40
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + -1
	A = l2 + 4
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if ad == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
j:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	af = Fn1938(m, ae, d+4, d+12, d+8, 0)
	a = m.M
	if af == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	B = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if ai&32 != 0 {
		goto l
	}
	if n == 19614240 {
		goto m
	}
	aj = Fn2866(m, n, 19614240)
	a = m.M
	if aj == 0 {
		goto n
	}
m:
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ak, 16789825)
	a = m.M
	o = -1
d:
	if o == 0 {
		goto j
	}
	e = -1
a:
	m.G0 = d + 16
	return e
b:
	H = 0
	p = l2 + 8
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if am == H {
		e = H
		goto a
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if r == 19634640 {
		goto c
	}
	if r == 19635216 {
		goto c
	}
	an = Fn2866(m, r, 19634640)
	a = m.M
	if an != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ap = Fn2866(m, ao, 19635216)
	a = m.M
	if ap != 0 {
		goto c
	}
	Fn4503(m, 16937459, 3042)
	a = m.M
	I = -1
p:
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	if I < 1 {
		goto q
	}
	J = -1
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if K == 19634640 {
		goto e
	}
	ar = Fn2866(m, K, 19634640)
	a = m.M
	if ar != 0 {
		goto e
	}
	Fn4503(m, 16937459, 3162)
	a = m.M
	c = 0
f:
	if c == 0 {
		e = J
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	S = *(*int32)(unsafe.Add(a, uint32(av+748)))
	aw = 19571624
	w = *(*int32)(unsafe.Add(a, uint32(S+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if ax&32 != 0 {
		goto r
	}
	if w == 19614240 {
		goto s
	}
	ay = Fn2866(m, w, 19614240)
	a = m.M
	if ay == 0 {
		goto t
	}
s:
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, az, 16789825)
	a = m.M
	x = -1
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	if x == 0 {
		goto o
	}
	e = J
	goto a
k:
	E = l2 + 4
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
	goto b
l:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
u:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
v:
	al = Fn1946(m, B, k, l)
	a = m.M
	o = al
	goto d
n:
	Fn4503(m, 16937485, 2799)
	a = m.M
	o = -1
	goto d
q:
	X = 0
	if b == X {
		e = X
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = j
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		e = j
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		e = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = j
	goto a
c:
	aq = *(*int32)(unsafe.Add(a, uint32(q+12)))
	I = aq
	goto p
e:
	L = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if L == 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+20)))
	N = *(*int32)(unsafe.Add(a, uint32(b+16)))
	O = 3
	as = *(*int32)(unsafe.Add(a, uint32(b+28)))
	s = h + as&N<<(uint(O)%32)
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto x
	}
	if t != 19635428 {
		i = s
		Q = t
		goto y
	}
x:
	u = s
i:
	P = u + 8
	if uint32(h+N<<(uint(O)%32)) < uint32(P) {
		goto z
	}
	f = P
A:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == 0 {
		u = f
		goto i
	}
	if v == 19635428 {
		u = f
		goto i
	}
	i = f
	Q = v
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = 19635428
	R = -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = L + R
	*(*int32)(unsafe.Add(a, uint32(i+4))) = R
	*(*int32)(unsafe.Add(a, uint32(b+28))) = (i-h)>>3 + 1
	c = Q
	goto f
w:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4467(m, au, 16793901)
	a = m.M
	c = at
	goto f
z:
	f = h
	goto A
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
B:
	U = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = U + 1
C:
	aA = Fn1946(m, S, c, aw)
	a = m.M
	x = aA
	goto g
t:
	Fn4503(m, 16937485, 2799)
	a = m.M
	x = -1
	goto g
}
func Fn4294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, k, e, C, l, D, n, o, c, p int32
	var q, r, s, f, g, h, t, E, i, u, F, j, v, d int32
	var G int64
	_ = B
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 19655200 {
		z = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		if z != 0 {
			k = l0 + 136
			e = *(*int32)(unsafe.Add(a, uint32(k)))
			if e == l1 {
				l = l1 + 8
				D = *(*int32)(unsafe.Add(a, uint32(l)))
				*(*int32)(unsafe.Add(a, uint32(k))) = D
				n = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < n {
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = o
					if o != 0 {
					} else {
						Fn2323(m, e)
						a = m.M
					}
				}
				c = 0
				*(*int32)(unsafe.Add(a, uint32(l1+20))) = c
				*(*int32)(unsafe.Add(a, uint32(l))) = c
				p = l0 + 144
				G = *(*int64)(unsafe.Add(a, uint32(p)))
				*(*int64)(unsafe.Add(a, uint32(p))) = G + 1
				q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[75]))))
				if r == c {
					d = c
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(l0+136)))
					if s != 0 {
						f = s
					} else {
						f = 19619644
					}
					g = q + 5756
					h = r
					for {
						if h&1 == 0 {
						} else {
							t = *(*int32)(unsafe.Add(a, uint32(g)))
							if t == 0 {
							} else {
								E = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 1, f)
								a = m.M
								if -1 < E {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
									*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16973416
									i = 16
									u = b + i
									F = m.G0
									j = F - i
									m.G0 = j
									*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
									Fn4472(m, 16960295, u, 0)
									a = m.M
									m.G0 = j + i
								}
							}
						}
						v = int32(uint32(h)>>1) & 127
						if v != 0 {
							g = g + 4
							h = v
							continue
						}
						break
						break
					}
					d = c
				}
			} else {
				C = *(*int32)(unsafe.Add(a, _consts[76]))
				Fn4467(m, C, 16796036)
				a = m.M
				d = -1
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			A = *(*int32)(unsafe.Add(a, _consts[76]))
			B = Fn4454(m, A, 16928433, b)
			a = m.M
			d = -1
		}
	} else {
		y = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, y, 16926739)
		a = m.M
		d = -1
	}
	m.G0 = b + 32
	return d
}
func Fn4364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn4467(m, C, 16931478)
	a = m.M
	n = -1
h:
	o = n
f:
	*(*int32)(unsafe.Add(a, uint32(l4+16))) = l3
	*(*int64)(unsafe.Add(a, uint32(l4+8))) = o
	d = Fn2576(m, 1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	h = -1
	if d == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = 1502
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&8 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = Fn4454(m, F, 16959418, b)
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
	Fn2323(m, f)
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
	Fn4503(m, 16937540, 1352)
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
		K = *(*int32)(unsafe.Add(a, _consts[10]))
		L = Fn4454(m, K, 16920993, e)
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
	O = Fn9540(m, u)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if O == P {
		i = 0
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Q, 16888779)
	a = m.M
	goto b
}
func Fn4383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, aj, ak, A, al, e, am, o, B, an, C, D, f, E, g, ao int32
	var h, ap, F, aq, ar, as, at, b, p, G, H, I, i, J, K, c int32
	var q, L, r, au, av, N, O, s, P, aw, ax, j, ay, Q, t, R int32
	var az, aA, S, aB, T, aC, aD, U, V, W, k, u, X, Y, Z, d int32
	var v, aa, w, aE, aF, ab, ac, x, ad, aG, aH, l, aI, ae, y, af int32
	var aJ, aK, ag, aL, ah, aM, aN, n int32
	var z, aO int64
	_, _, _, _, _, _, _ = am, an, ao, ap, at, ay, aI
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aj != 0 {
		goto c
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ak != 0 {
		goto c
	}
	if l1 == 0 {
		A = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = A
		return A
	}
a:
	Fn2578(m, l0)
	a = m.M
	return 0
c:
	z = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	al = m.G0
	e = al - 16
	m.G0 = e
	if z < 0 {
		goto i
	}
	am = 920
	o = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if o != 0 {
		goto j
	}
	B = 1
k:
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(B)
	if o == 0 {
		goto l
	}
	an = Fn5057(m, 19666088, -1, 0)
	a = m.M
l:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[78]))
	if D == C {
		g = C
		goto d
	}
	f = D
m:
	aO = *(*int64)(unsafe.Add(a, uint32(f+3648)))
	if z != aO {
		goto n
	}
	g = f
d:
	ao = 920
	h = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	ap = base.B2i32(h == 1)
	if h == 1 {
		goto o
	}
	F = h
p:
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(F)
	if h == 1 {
		goto q
	}
	Fn5083(m, 19666088)
	a = m.M
q:
	if g != 0 {
		b = g
		goto e
	}
i:
	aq = Fn4469(m)
	a = m.M
	if aq != 0 {
		b = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[79]))
	at = Fn4454(m, as, 16922122, e)
	a = m.M
	b = ar
e:
	m.G0 = e + 16
	if b != 0 {
		goto r
	}
	if l1 == 0 {
		n = -1
		goto b
	}
	Fn2578(m, l0)
	a = m.M
	return -1
b:
	return n
r:
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	if p != 0 {
		goto s
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	B = o
	goto k
t:
	g = 0
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(f+3644)))
	if E != 0 {
		f = E
		goto m
	}
	goto t
o:
	F = 0
	goto p
s:
	if l1 == 0 {
		goto u
	}
	if b != p {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if H == 0 {
		goto x
	}
	m.T0[H].(func(*base.Module, int32))(m, G)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
w:
	I = l0 + 4
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto a
	}
	Fn2323(m, i)
	a = m.M
	goto a
u:
	if b != p {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if V == 0 {
		goto A
	}
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
z:
	W = l0 + 4
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	if k != 0 {
		goto B
	}
	return 0
v:
	c = b + 20
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if q != 0 {
		goto C
	}
	L = 1
D:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(L)
	if q == 0 {
		goto E
	}
	Fn5082(m, c)
	a = m.M
E:
	r = b + 24
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if au == av {
		goto F
	}
	N = b + 3640
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = b + 16 + O*12
	*(*int32)(unsafe.Add(a, uint32(s+28))) = 2
	*(*int32)(unsafe.Add(a, uint32(s+24))) = l0
	*(*int32)(unsafe.Add(a, uint32(s+20))) = 1760
	P = 1
	aw = base.I32_rem_s(O+P, int32(300))
	*(*int32)(unsafe.Add(a, uint32(N))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax + P
F:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ay = base.B2i32(j == 1)
	if j == 1 {
		goto G
	}
	Q = j
H:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Q)
	if j == 1 {
		goto I
	}
	Fn5083(m, c)
	a = m.M
I:
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = t + 64
	az = Fn9358(m, R)
	a = m.M
	if az != 0 {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if aA == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if aB != b {
		goto f
	}
	T = S + 12
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aC | 4
f:
	aD = Fn9362(m, R)
	a = m.M
	if aD != 0 {
		goto K
	}
	return 0
C:
	L = q
	goto D
G:
	Q = 0
	goto H
K:
	Fn5245(m, 16932189, 16929899)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn5245(m, 16932189, 16929867)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Z = 0
	d = b + 20
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v != 0 {
		goto L
	}
	aa = 1
M:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aa)
	if v == 0 {
		goto N
	}
	Fn5082(m, d)
	a = m.M
N:
	w = b + 24
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aE == aF {
		goto O
	}
	ab = b + 3640
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = b + 16 + ac*12
	*(*int32)(unsafe.Add(a, uint32(x+28))) = Z
	*(*int32)(unsafe.Add(a, uint32(x+24))) = l0
	*(*int32)(unsafe.Add(a, uint32(x+20))) = 1760
	ad = 1
	aG = base.I32_rem_s(ac+ad, int32(300))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + ad
O:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aI = base.B2i32(l == 1)
	if l == 1 {
		goto P
	}
	ae = l
Q:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ae)
	if l == 1 {
		goto R
	}
	Fn5083(m, d)
	a = m.M
R:
	y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	af = y + 64
	aJ = Fn9358(m, af)
	a = m.M
	if aJ != 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aK == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if aL != b {
		goto g
	}
	ah = ag + 12
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aM | 4
g:
	aN = Fn9362(m, af)
	a = m.M
	if aN != 0 {
		goto T
	}
	n = Z
	goto b
B:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		n = u
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		n = u
		goto b
	}
	Fn2323(m, k)
	a = m.M
	return 0
L:
	aa = v
	goto M
P:
	ae = 0
	goto Q
T:
	Fn5245(m, 16932189, 16929899)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn5245(m, 16932189, 16929867)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, ao, F, t, e, l, G, H, ap, I, J, K, L, n, aq, ar int32
	var as, N, O, at, au, P, av, f, Q, R, g, aw, S, u, o, T int32
	var U, V, v, W, d, w, ax, X, x, y, ay, p, az, Y, aA, i int32
	var Z, aa, j, q, ab, ac, ad, z, ae, aB, aC, af, ag, aD, k, aE int32
	var aF, aG, aH, aI, b, r, ah, ai, aJ, h, aK, aL, aM, aN, A, B int32
	var aj, ak, al, C, am, aO, an, D, E, c int32
	s = 0
	if l0 == s {
		c = s
		goto a
	}
	if l1 == 0 {
		c = s
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(ao+84)))
	if F&67108864 == 0 {
		goto j
	}
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(e+788)))
	H = 16384
	if uint32(G+H) < uint32(l) {
		L = t
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ap != 0 {
		J = 1
		K = G
		goto l
	}
	Fn4007(m, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e+788)))
	J = base.B2i32(uint32(l) <= uint32(I+H))
	K = I
l:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(l))
k:
	m.G0 = l
	if L == 0 {
		goto m
	}
	n = e + 88
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	N = 16900528
	O = Fn9540(m, N)
	a = m.M
	if -1 < O {
		goto n
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, au, 16876201)
	a = m.M
	f = at
o:
	if f == 0 {
		goto e
	}
	Fn4458(m, e, as, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	g = 0
	aw = m.G0
	S = 16
	u = aw - S
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	Fn4472(m, 16900479, g, g)
	a = m.M
	m.G0 = u + S
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if o == 0 {
		c = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		c = g
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		c = g
		goto a
	}
	Fn2323(m, o)
	a = m.M
	return 0
a:
	return c
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aJ&64 != 0 {
		goto p
	}
	h = l0
q:
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+84)))
	if -1 < aL {
		goto c
	}
	if -1 < F {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if aM&1073741824 == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+87))))
	if aN&64 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if A != 0 {
		goto r
	}
	B = h
s:
	if B != l1 {
		goto t
	}
	E = 1
i:
	return E
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if V < 1 {
		c = t
		goto a
	}
	v = l1 + 16
	W = V
u:
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 0
	if l0 == w {
		b = w
		goto b
	}
	if d == 0 {
		b = w
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	X = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if X&67108864 == 0 {
		goto v
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = Fn4006(m, y, 2)
	a = m.M
	if ay == x {
		goto w
	}
	p = y + 88
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	i = Fn3310(m, 16900528)
	a = m.M
	if i == Y {
		goto f
	}
	Fn4458(m, y, aA, i)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	j = 0
	Fn4471(m, 16900479, j)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if q == j {
		b = j
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		b = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		b = j
		goto b
	}
	Fn2323(m, q)
	a = m.M
	r = 0
g:
	if r != 0 {
		goto x
	}
	ah = W + -1
	if ah == 0 {
		c = t
		goto a
	}
	v = v + 4
	W = ah
	goto u
n:
	P = 0
	av = Fn3308(m, N, O, 1, P, P)
	a = m.M
	f = av
	goto o
x:
	return 1
b:
	r = b
	goto g
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if aD&64 != 0 {
		goto y
	}
	k = l0
z:
	aE = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+84)))
	if -1 < aF {
		goto d
	}
	if -1 < X {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if aG&1073741824 == 0 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if aH&64 == 0 {
		goto d
	}
	aI = Fn2866(m, k, d)
	a = m.M
	r = aI
	goto g
w:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad < 1 {
		b = x
		goto b
	}
	z = d + 16
	ae = ad
A:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	aC = Fn4470(m, l0, aB)
	a = m.M
	if aC != 0 {
		goto B
	}
	af = ae + -1
	if af == 0 {
		b = x
		goto b
	}
	z = z + 4
	ae = af
	goto A
B:
	r = 1
	goto g
d:
	b = base.B2i32(k == d)
	goto b
y:
	k = ag
	goto z
c:
	c = base.B2i32(h == l1)
	goto a
p:
	h = ai
	goto q
h:
	E = D
	goto i
r:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if al < 1 {
		D = ak
		goto h
	}
	C = A + 16
	am = al
C:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if aO == l1 {
		goto D
	}
	an = am + -1
	if an == 0 {
		D = ak
		goto h
	}
	C = C + 4
	am = an
	goto C
E:
	D = base.B2i32(l1 == 19638760)
	goto h
t:
	aj = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if aj != 0 {
		B = aj
		goto s
	}
	goto E
D:
	E = 1
	goto i
}
func Fn4499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, O, h, P, Q, p, i, R, q, r, S, T, s, U, e, t int32
	var u, j, V, v, w, W, X, x, Y, f, y, z, Z, k, l, aa int32
	var ab, A, d, B, C, D, E, F, n, G, ac, H, ad, c, I, ae int32
	var J, af, K, ag, ah, ai, g, L, N, b int32
	o = 0
	O = m.G0
	h = O - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	p = Fn617(m, Q, l1, P)
	a = m.M
	if p < 0 {
		b = o
		goto a
	}
	if p != 0 {
		goto c
	}
	i = 0
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	q = 16838686
	r = Fn9540(m, q)
	a = m.M
	if -1 < r {
		goto d
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, T, 16876201)
	a = m.M
	e = S
e:
	if e == 0 {
		b = i
		goto a
	}
	Fn4458(m, l0, R, e)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		b = i
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		b = i
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = i
a:
	m.G0 = h + 16
	return b
c:
	if l2 != 0 {
		goto f
	}
	j = 0
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	v = 16789347
	w = Fn9540(m, v)
	a = m.M
	if -1 < w {
		goto g
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, X, 16876201)
	a = m.M
	f = W
h:
	if f == 0 {
		b = j
		goto a
	}
	Fn4458(m, l0, V, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		b = j
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		b = j
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = j
	goto a
d:
	s = 0
	U = Fn3308(m, q, r, 1, s, s)
	a = m.M
	e = U
	goto e
f:
	Z = 0
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	if l == Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))) = ab + -1
	Fn2386(m, l)
	a = m.M
	d = l
j:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = d + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	G = d + -4
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | ac&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = B
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = B
	H = C + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	c = d
k:
	if c == 0 {
		b = o
		goto a
	}
	if l3 != 0 {
		goto l
	}
	I = 19619644
m:
	ae = Fn2031(m, c, 16898845, I)
	a = m.M
	if ae < 0 {
		g = 0
		goto b
	}
	if l4 != 0 {
		goto n
	}
	J = 19619644
o:
	af = Fn2031(m, c, 16875198, J)
	a = m.M
	if af < 0 {
		g = 0
		goto b
	}
	if l5 != 0 {
		goto p
	}
	K = 19619644
q:
	ag = Fn2031(m, c, 16866944, K)
	a = m.M
	if ag < 0 {
		g = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = Fn890(m, ah, l1, h+12, 1, c)
	a = m.M
	g = ai
b:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		b = g
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		b = g
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = g
	goto a
g:
	x = 0
	Y = Fn3308(m, v, w, 1, x, x)
	a = m.M
	f = Y
	goto h
i:
	A = Fn4588(m, 19611248)
	a = m.M
	if A != 0 {
		d = A
		goto j
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto k
l:
	I = l3
	goto m
n:
	J = l4
	goto o
p:
	K = l5
	goto q
}
func Fn4535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, e, al, v, am, an, w, x, c, h, ao, y, z, A, B, C int32
	var ap, o, p, D, aq, i, E, F, j, G, H, f, ar, I, as, J int32
	var at, K, q, L, N, O, P, au, Q, av, aw, R, S, d, k, ax int32
	var T, U, V, W, X, ay, r, s, Y, az, l, Z, aa, n, ab, ac int32
	var t, ad, aA, ae, aB, af, aC, u, ag, ah, ai, aj, g, b int32
	ak = m.G0
	e = ak - 16
	m.G0 = e
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if al != 19610276 {
		goto b
	}
	v = e + 8
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if l1 != 0 {
		goto p
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	f = -1
k:
	if f == -1 {
		goto q
	}
	if 255 < uint32(f) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 93
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = f
l:
	b = 0
a:
	m.G0 = e + 16
	return b
b:
	if l1 != 19619644 {
		goto r
	}
	g = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 80
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = g
	goto l
q:
	I = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if J == I {
		K = I
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = at
s:
	if K == 0 {
		goto b
	}
	q = -1
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		b = q
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	if N != 0 {
		b = q
		goto a
	}
	Fn2323(m, l1)
	a = m.M
	b = q
	goto a
p:
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+84)))
	w = an & 16777216
	if w != 0 {
		c = l1
		goto m
	}
	x = Fn509(m, l1)
	a = m.M
	if x != 0 {
		c = x
		goto m
	}
	f = -1
	goto k
m:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(h) {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = ao * (1 - h&3)
d:
	if w != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	f = j
	goto k
t:
	y = 3
	z = int32(uint32(h) >> (uint(y) % 32))
	A = h & y
	B = 1 - A
	C = z<<2 + c
	ap = *(*int32)(unsafe.Add(a, uint32(C+8)))
	o = ap
	p = C + 4
	D = z + -1
u:
	if 4 <= uint32(o) {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	i = aq | o<<30
	E = D + -1
	if 0 < E {
		o = i
		p = p + -4
		D = E
		goto u
	}
	if i < 0 {
		goto v
	}
	j = i * B
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(v))) = B
	j = -1
	goto d
v:
	if uint32(A) < 2 {
		goto f
	}
	F = -2147483648
	if i == F {
		j = F
		goto d
	}
	goto f
r:
	if l1 == 19571608 {
		g = 9
		goto c
	}
	if l1 == 19571624 {
		g = 10
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O != 19646544 {
		goto w
	}
	P = 8
	au = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	if au == 0 {
		g = P
		goto c
	}
g:
	ai = -1
	aj = Fn4534(m, l1, l2, l3, l4)
	a = m.M
	if aj == ai {
		b = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 81
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aj
	goto l
w:
	if O != 19610276 {
		goto g
	}
	Q = e + 12
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if l1 != 0 {
		goto x
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	t = -1
n:
	if t != -1 {
		goto g
	}
	ad = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if ae == ad {
		af = ad
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = aB
y:
	if af != 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aC != 0 {
		goto g
	}
	g = 11
	goto c
x:
	av = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+84)))
	R = aw & 16777216
	if R != 0 {
		d = l1
		goto o
	}
	S = Fn509(m, l1)
	a = m.M
	if S != 0 {
		d = S
		goto o
	}
	t = -1
	goto n
o:
	k = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(k) {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = ax * (1 - k&3)
h:
	if R != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	t = n
	goto n
A:
	T = 3
	U = int32(uint32(k) >> (uint(T) % 32))
	V = k & T
	W = 1 - V
	X = U<<2 + d
	ay = *(*int32)(unsafe.Add(a, uint32(X+8)))
	r = ay
	s = X + 4
	Y = U + -1
B:
	if 4 <= uint32(r) {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	l = az | r<<30
	Z = Y + -1
	if 0 < Z {
		r = l
		s = s + -4
		Y = Z
		goto B
	}
	if l < 0 {
		goto C
	}
	n = l * W
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(Q))) = W
	n = -1
	goto h
C:
	if uint32(V) < 2 {
		goto j
	}
	aa = -2147483648
	if l == aa {
		n = aa
		goto h
	}
	goto j
z:
	u = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ag {
		b = u
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	if ah != 0 {
		b = u
		goto a
	}
	Fn2323(m, l1)
	a = m.M
	b = u
	goto a
}
func Fn4663(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, c, n, b, o, q, d, H, r, s, t, I, u, J, p, j int32
	var K, v, w, g, e, L, x, k, N, y, z, h, f, O, A, B int32
	var l, P, Q, R, S, C, T, U, V, W, X, D, Y, Z, E, aa int32
	var F, i int32
	_, _, _, _, _ = H, K, L, N, O
	G = m.G0
	c = G - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = n + 20
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if o != 0 {
		goto f
	}
	q = 1
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	d = n + 16
	if o != 0 {
		H = Fn5057(m, b, -1, 1)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto h
	}
	s = 12
	t = r + s
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I | 4
	u = l0 + s
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J & -5
	p = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = base.B2i32(j == 1)
	if j == 1 {
		goto i
	}
	v = j
j:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	if j == 1 {
		i = p
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w&1 == 0 {
		goto c
	}
	g = w
k:
	if g&2 == 0 {
		goto l
	}
	Fn5157(m, b, 1905, b)
	a = m.M
m:
	i = p
a:
	m.G0 = c + 16
	return i
f:
	q = o
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	N = base.B2i32(k == 1)
	if k == 1 {
		goto n
	}
	y = k
o:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	if k == 1 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z&1 == 0 {
		goto e
	}
	h = z
p:
	if h&2 == 0 {
		goto q
	}
	Fn5157(m, b, 1905, b)
	a = m.M
d:
	B = 12
	l = l0 + B
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P & -5
	Q = Fn4664(m, d, c+B)
	a = m.M
	if Q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R | 4
	i = -1
	goto a
i:
	v = p
	goto j
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto c
l:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	L = base.B2i32(e == g&255)
	if e == g&255 {
		goto t
	}
	x = e
u:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	if e == g&255 {
		goto m
	}
	if e&1 != 0 {
		g = e
		goto k
	}
	goto s
t:
	x = 0
	goto u
n:
	y = 0
	goto o
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto e
q:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	O = base.B2i32(f == h&255)
	if f == h&255 {
		goto w
	}
	A = f
x:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	if f == h&255 {
		goto d
	}
	if f&1 != 0 {
		h = f
		goto p
	}
	goto v
w:
	A = 0
	goto x
r:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S < 1 {
		goto y
	}
	C = l0 + 12
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = T | 4
y:
	U = Fn5698(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	if base.B2i32(U == V) == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	if n != W {
		goto b
	}
	X = Fn4664(m, 19667108, c+12)
	a = m.M
	if X == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	D = l0 + 12
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y | 4
	i = -1
	goto a
b:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	i = F
	goto a
z:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z < 1 {
		goto b
	}
	E = l0 + 12
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aa | 4
	goto b
}
func Fn4683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, f, d, i, b, u, j, g, k, H, l, v, n, o, w int32
	var I, p, c, q, r, x, y, z, J, A, B, K, C, D, E, L int32
	var s, F, G, h int32
	e = l0 + 64
	t = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if !(0 <= t) {
		return 1
	}
	f = l0 + 32
	d = t
d:
	i = d & 255 << 2
	b = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if u != 19658056 {
		goto e
	}
	j = f + i
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	k = g + 1
	H = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if H <= k {
		goto a
	}
	l = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(l+g<<2)))
	if v != 0 {
		goto f
	}
	n = d + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(n)
	o = 2
	*(*int32)(unsafe.Add(a, uint32(j))) = g + o
	w = base.I32_extend8_s(n) << (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(f+w))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l+k<<(uint(o)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+w))) = I
	h = n
b:
	if 0 <= base.I32_extend8_s(h) {
		d = h
		goto d
	}
	return 1
a:
	G = d + -1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(G)
	h = G
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	s = d + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
	F = base.I32_extend8_s(s) << 2
	*(*int32)(unsafe.Add(a, uint32(f+F))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+F))) = x
	h = s
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(E))) = D + 2
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	return 0
e:
	p = f + i
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if u != 19657844 {
		goto h
	}
	if 31 < c {
		goto a
	}
	q = b + c<<2 + 8
	r = c + 1
i:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if x != 0 {
		goto g
	}
	y = r + 1
	if y == 33 {
		goto a
	}
	q = q + 4
	r = y
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	C = l + k<<2
	D = g
	E = j
	goto c
h:
	z = c + 1
	J = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if J <= z {
		goto a
	}
	A = b + 16
	B = 2
	K = *(*int32)(unsafe.Add(a, uint32(A+c<<(uint(B)%32))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	C = A + z<<(uint(B)%32)
	D = c
	E = p
	goto c
}
func Fn4887(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, g, h, X, Y, u, d, v, w, x, y, z, l, A, Z, B int32
	var aa, e, C, ab, D, n, i, E, o, p, j, q, F, G, r, H int32
	var b, c, s, ac, ad, ae, I, J, af, t, K, L, N, O, P, f int32
	var k, Q, R, S, T, U, V int32
	W = 0
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	if h == W {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = Y + -1
	Fn2386(m, h)
	a = m.M
	d = h
j:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = d + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	A = d + -4
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | Z&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = v
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = v
	B = w + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	e = d
k:
	if e == 0 {
		return 0
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if C < 1 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	D = C
	n = ab
m:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	E = i + -4
n:
	o = E + 4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto o
	}
	if p != 61 {
		E = o
		goto n
	}
o:
	if p != 0 {
		goto p
	}
	j = 0
q:
	if j != 0 {
		goto r
	}
	q = Fn3305(m, i, -1)
	a = m.M
	if q == 0 {
		goto a
	}
	F = 19571608
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < G {
		b = F
		c = q
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = G + 1
	b = F
	c = q
b:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if ac&32 != 0 {
		goto s
	}
	if s == 19614240 {
		goto t
	}
	ad = Fn2866(m, s, 19614240)
	a = m.M
	if ad == 0 {
		goto u
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ae, 16789825)
	a = m.M
	t = -1
c:
	if t < 0 {
		f = b
		k = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	P = D + -1
	if P != 0 {
		D = P
		n = n + 4
		goto m
	}
l:
	return e
i:
	u = Fn4588(m, 19611248)
	a = m.M
	if u != 0 {
		d = u
		goto j
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto k
a:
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
	return 0
d:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto h
	}
	Fn2323(m, k)
	a = m.M
h:
	if f == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
	goto a
r:
	r = Fn3305(m, i, (j-i)>>2)
	a = m.M
	if r == 0 {
		goto a
	}
	H = Fn3305(m, j+4, -1)
	a = m.M
	if H != 0 {
		b = H
		c = r
		goto b
	}
	f = 0
	k = r
	goto d
p:
	j = o
	goto q
s:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
w:
	af = Fn1946(m, e, c, b)
	a = m.M
	t = af
	goto c
u:
	Fn4503(m, 16937485, 2799)
	a = m.M
	t = -1
	goto c
}
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, d, q, i, L, r, s, t, e, u, v, N, w, O, x, P int32
	var Q, g, R, S, b, T, U, V, W, X, Y, Z, aa, j, ab, ac int32
	var ad, ae, af, y, k, h, ag, ah, c, ai, aj, ak, al, am, an, ao int32
	var ap, z, A, aq, l, n, ar, as, o, B, C, D, p, E, F, f int32
	var G, at, au, H, I, av, aw, J int64
	_, _, _ = Q, af, as
	K = m.G0
	d = K - 48
	m.G0 = d
	q = d + 32
	i = Fn3310(m, l1)
	a = m.M
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	t = -1
i:
	if t < 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if e != 0 {
		goto k
	}
j:
	u = -1
	v = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if w == v {
		x = v
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = O
l:
	if x != 0 {
		f = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = Fn4454(m, P, 16834735, d)
	a = m.M
	f = u
a:
	m.G0 = d + 48
	return f
k:
	if e != 19619644 {
		goto m
	}
	g = d + 32
	R = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	T = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if T == R {
		goto n
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
o:
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	if X == 0 {
		goto p
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(g))) = H
b:
	m.G0 = b + 80
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if j != 0 {
		n = j
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn2578(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	n = j
d:
	if n == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = Fn1228(m, ar)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = -1
		goto a
	}
	p = -1
	E = D + p
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		f = p
		goto a
	}
	F = p
r:
	Fn2323(m, e)
	a = m.M
	f = F
	goto a
h:
	L = Fn1954(m, l0, i, q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	t = L
	goto i
m:
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&16 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = Fn4454(m, ae, 16834950, d+16)
	a = m.M
	goto e
n:
	U = 0
	V = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(V)
	Fn5269(m, b+64, 19665168)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == U {
		goto o
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g))) = au
	goto b
p:
	Fn5188(m, b+24, l2)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	if Y == 0 {
		Fn5217(m, g, b+24, 0)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l2+96)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	Fn5217(m, g, b+24, b+8)
	a = m.M
	goto b
s:
	y = 0
	k = Fn3334(m, e, y)
	a = m.M
	if k == y {
		goto e
	}
	h = d + 32
	ag = 0
	ah = m.G0
	c = ah - 80
	m.G0 = c
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if ai == ag {
		goto t
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = I
u:
	am = *(*int32)(unsafe.Add(a, _consts[86]))
	if am == 0 {
		goto v
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(h))) = J
c:
	m.G0 = c + 80
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if z != 0 {
		l = z
		goto g
	}
	A = Fn2583(m, k)
	a = m.M
	if A != 0 {
		goto w
	}
	l = 1
g:
	Fn2582(m, k)
	a = m.M
	n = l
	goto d
t:
	aj = 0
	ak = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(ak)
	Fn5269(m, c+64, 19665168)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if al == aj {
		goto u
	}
	av = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(h))) = aw
	goto c
v:
	Fn5188(m, c+24, l2)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	if an == 0 {
		Fn5217(m, h, c+24, 0)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l2+96)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	Fn5217(m, h, c+24, c+8)
	a = m.M
	goto c
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn2578(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	l = 0
	goto g
q:
	o = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = o
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = o
		goto a
	}
	F = o
	goto r
}
func Fn4899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, d, b, e, f, o, c, x, p, q, r, y, z, A, B, s int32
	var g, C, D, h, E, i, F, G, H, j, I, k, J, K, t, L int32
	var l, N, O, P, u, v, Q, n, R, S int32
	_, _, _, _, _, _, _, _, _, _ = z, A, C, D, G, H, K, O, P, S
	w = m.G0
	d = w - 16
	m.G0 = d
	b = l1
a:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 35 {
		goto g
	}
	if e == 125 {
		goto h
	}
	if e == 0 {
		m.G0 = d + 16
		return
	}
i:
	u = base.I32_extend8_s(e)
	v = u & 255
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if v == Q {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == R {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(u)
j:
	b = b + 1
	goto a
h:
	if l2 == 0 {
		goto k
	}
	P = Fn9501(m, 16868112, 4, 1, l0)
	a = m.M
k:
	b = b + 1
	goto a
g:
	f = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	o = f & 255
	if o == 0 {
		goto i
	}
	c = b + 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x != 123 {
		goto l
	}
	p = f + -66
	q = p & 255
	if 49 < uint32(q) {
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(p)&255)%64)))&1 == 0 {
		goto c
	}
	if l2 != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[87])))
		y = Fn9540(m, r)
		a = m.M
		z = Fn9501(m, r, 1, y, l0)
		a = m.M
	}
c:
	b = b + 3
	goto a
l:
	switch o + -68 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	case 12:
		goto o
	}
	j = 35
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j == I {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == J {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(j)
p:
	t = f & 255
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if t == L {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == N {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(f)
q:
	b = c
	goto a
n:
	H = Fn9501(m, 16945936, 22, 1, l0)
	a = m.M
	b = c
	goto a
m:
	h = 58
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if h == E {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == F {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(h)
r:
	b = c
	goto a
o:
	if l2 == 0 {
		goto s
	}
	A = Fn9501(m, 16868068, 7, 1, l0)
	a = m.M
s:
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = l3
		B = m.G0
		s = 16
		g = B - s
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
		C = Fn9572(m, l0, 16812967, d)
		a = m.M
		m.G0 = g + s
	}
	if l2 == 0 {
		b = c
		goto a
	}
	D = Fn9501(m, 16868112, 4, 1, l0)
	a = m.M
	b = c
	goto a
f:
	G = Fn9491(m, l0, h)
	a = m.M
	goto r
d:
	K = Fn9491(m, l0, j)
	a = m.M
	goto p
e:
	O = Fn9491(m, l0, t)
	a = m.M
	goto q
b:
	S = Fn9491(m, l0, v)
	a = m.M
	goto j
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, X, Y, d, aQ, Z, aa, ab, e, aR, f, g, aS, aT, ac, h int32
	var ad, ae, af, i, aU, j, k, a5, ag, l, ah, ai, aj, n, aV, o int32
	var p, ak, q, al, am, an, r, aW, s, t, ao, u, ap, aq, ar, v int32
	var aX, w, x, as, y, at, au, av, z, aY, A, B, aw, C, ax, ay int32
	var az, D, aZ, E, F, aA, G, aB, aC, aD, H, a0, I, J, aE, K int32
	var aF, aG, aH, L, a1, N, O, aI, P, aJ, aK, aL, Q, a2, R, S int32
	var aM, T, aN, aO, aP, U, a3, V, W, b, a6, a4 int32
	c = 17256016
	X = 16783275
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d == 0 {
		f = Y
		g = d
		goto b
	}
	if d != Y&255 {
		f = Y
		g = d
		goto b
	}
	aQ = 1
	Z = l1 + aQ
	aa = X + aQ
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if e == 0 {
		f = ab
		g = e
		goto b
	}
	aR = 1
	if e == ab&255 {
		Z = Z + aR
		aa = aa + aR
		goto n
	}
	f = ab
	g = e
b:
	if g-f&255 == 0 {
		goto o
	}
	aS = c + 36
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		c = aS
		X = aT
		goto m
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h == 0 {
		j = ac
		k = h
		goto c
	}
	if h != ac&255 {
		j = ac
		k = h
		goto c
	}
	ad = l1 + 1
	ae = 16837875
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if i == 0 {
		j = af
		k = i
		goto c
	}
	aU = 1
	if i == af&255 {
		ad = ad + aU
		ae = ae + aU
		goto p
	}
	j = af
	k = i
c:
	if k-j&255 != 0 {
		goto q
	}
	b = 17258656
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + a6
	return b
r:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = a4
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16898316
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	return a4
q:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l == 0 {
		o = ag
		p = l
		goto d
	}
	if l != ag&255 {
		o = ag
		p = l
		goto d
	}
	ah = l1 + 1
	ai = 16905194
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if n == 0 {
		o = aj
		p = n
		goto d
	}
	aV = 1
	if n == aj&255 {
		ah = ah + aV
		ai = ai + aV
		goto s
	}
	o = aj
	p = n
d:
	if p-o&255 != 0 {
		goto t
	}
	b = 17258692
	goto a
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + a5 + 40
	return c
t:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == 0 {
		s = ak
		t = q
		goto e
	}
	if q != ak&255 {
		s = ak
		t = q
		goto e
	}
	al = l1 + 1
	am = 16853106
u:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if r == 0 {
		s = an
		t = r
		goto e
	}
	aW = 1
	if r == an&255 {
		al = al + aW
		am = am + aW
		goto u
	}
	s = an
	t = r
e:
	if t-s&255 == 0 {
		b = 17258728
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 0 {
		w = ao
		x = u
		goto f
	}
	if u != ao&255 {
		w = ao
		x = u
		goto f
	}
	ap = l1 + 1
	aq = 16905177
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if v == 0 {
		w = ar
		x = v
		goto f
	}
	aX = 1
	if v == ar&255 {
		ap = ap + aX
		aq = aq + aX
		goto v
	}
	w = ar
	x = v
f:
	if x-w&255 == 0 {
		b = 17258764
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y == 0 {
		A = as
		B = y
		goto g
	}
	if y != as&255 {
		A = as
		B = y
		goto g
	}
	at = l1 + 1
	au = 16910526
w:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if z == 0 {
		A = av
		B = z
		goto g
	}
	aY = 1
	if z == av&255 {
		at = at + aY
		au = au + aY
		goto w
	}
	A = av
	B = z
g:
	if B-A&255 == 0 {
		b = 17258800
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if C == 0 {
		E = aw
		F = C
		goto h
	}
	if C != aw&255 {
		E = aw
		F = C
		goto h
	}
	ax = l1 + 1
	ay = 16792408
x:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if D == 0 {
		E = az
		F = D
		goto h
	}
	aZ = 1
	if D == az&255 {
		ax = ax + aZ
		ay = ay + aZ
		goto x
	}
	E = az
	F = D
h:
	if F-E&255 == 0 {
		b = 17258836
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 0 {
		I = aA
		J = G
		goto i
	}
	if G != aA&255 {
		I = aA
		J = G
		goto i
	}
	aB = l1 + 1
	aC = 16910461
y:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if H == 0 {
		I = aD
		J = H
		goto i
	}
	a0 = 1
	if H == aD&255 {
		aB = aB + a0
		aC = aC + a0
		goto y
	}
	I = aD
	J = H
i:
	if J-I&255 == 0 {
		b = 17258872
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 0 {
		N = aE
		O = K
		goto j
	}
	if K != aE&255 {
		N = aE
		O = K
		goto j
	}
	aF = l1 + 1
	aG = 16927067
z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if L == 0 {
		N = aH
		O = L
		goto j
	}
	a1 = 1
	if L == aH&255 {
		aF = aF + a1
		aG = aG + a1
		goto z
	}
	N = aH
	O = L
j:
	if O-N&255 == 0 {
		b = 17258908
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P == 0 {
		R = aI
		S = P
		goto k
	}
	if P != aI&255 {
		R = aI
		S = P
		goto k
	}
	aJ = l1 + 1
	aK = 16783198
A:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if Q == 0 {
		R = aL
		S = Q
		goto k
	}
	a2 = 1
	if Q == aL&255 {
		aJ = aJ + a2
		aK = aK + a2
		goto A
	}
	R = aL
	S = Q
k:
	if S-R&255 == 0 {
		b = 17258944
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if T == 0 {
		V = aM
		W = T
		goto l
	}
	if T != aM&255 {
		V = aM
		W = T
		goto l
	}
	aN = l1 + 1
	aO = 16789748
B:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if U == 0 {
		V = aP
		W = U
		goto l
	}
	a3 = 1
	if U == aP&255 {
		aN = aN + a3
		aO = aO + a3
		goto B
	}
	V = aP
	W = U
l:
	if W-V&255 != 0 {
		goto r
	}
	b = 17258980
	goto a
}
func Fn4954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	A = *(*int32)(unsafe.Add(a, uint32(z+l1<<2)+uint32(_consts[98])))
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = Fn4454(m, B, 16891318, d)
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
func Fn4992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, w, x, y, z, A, B, b, c, C, f, D, g, E, h int32
	var F, i, G, j, H, k, I, l, J, n, K, o, L, p, N, q int32
	var O, r, P, s, Q, t, R, u, S, e int32
	_, _ = z, B
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 19578504 {
		if uint32(l0) < 6 {
			b = *(*int32)(unsafe.Add(a, uint32(l1+112)))
			if b != 0 {
				c = int32(1) << (uint(l0) % 32)
				C = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
				if c&C != 0 {
					f = 32768
				} else {
					f = 0
				}
				D = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
				if c&D != 0 {
					g = 16384
				} else {
					g = 0
				}
				E = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
				if c&E != 0 {
					h = 8192
				} else {
					h = 0
				}
				F = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
				if c&F != 0 {
					i = 4096
				} else {
					i = 0
				}
				G = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
				if c&G != 0 {
					j = 2048
				} else {
					j = 0
				}
				H = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
				if c&H != 0 {
					k = 1024
				} else {
					k = 0
				}
				I = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
				if c&I != 0 {
					l = 512
				} else {
					l = 0
				}
				J = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
				if c&J != 0 {
					n = 256
				} else {
					n = 0
				}
				K = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
				if c&K != 0 {
					o = 128
				} else {
					o = 0
				}
				L = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
				if c&L != 0 {
					p = 64
				} else {
					p = 0
				}
				N = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
				if c&N != 0 {
					q = 32
				} else {
					q = 0
				}
				O = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
				if c&O != 0 {
					r = 16
				} else {
					r = 0
				}
				P = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
				if c&P != 0 {
					s = 8
				} else {
					s = 0
				}
				Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
				if c&Q != 0 {
					t = 4
				} else {
					t = 0
				}
				R = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
				if c&R != 0 {
					u = 2
				} else {
					u = 0
				}
				S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				e = f | (g | (h | (i | (j | (k | (l | (n | (o | (p | (q | (r | (s | (t | (u | int32(uint32(S)>>(uint(l0)%32))&1))))))))))))))
			} else {
				e = 0
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = l0
			A = *(*int32)(unsafe.Add(a, _consts[7]))
			B = Fn4454(m, A, 17018688, d)
			a = m.M
			e = -1
		}
	} else {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[10]))
		z = Fn4454(m, y, 16798601, x)
		a = m.M
		e = -1
	}
	m.G0 = d + 16
	return e
}
func Fn5036(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, j, v, b, k, w, x, l, y, z, A, B, C, d, D, n int32
	var E, F, G, H, I, J, c, o, K, L, p, N, O, P, Q, R int32
	var e, q, S, T, U, V, W, f, r, X, Y, Z, aa, ab, ac, g int32
	var s, ad, ae, af, ag, ah, h, t, ai, aj, ak, al, am, an, i int32
	u = 0
	j = -1
	v = 6
	b = Fn2328(m, 19660336)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = u
		*(*int32)(unsafe.Add(a, uint32(b+8))) = 1890
		k = Fn4956(m, v, u, b)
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
					Fn2323(m, k)
					a = m.M
				}
			}
		}
		l = Fn4956(m, v, 1, b)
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
					Fn2323(m, l)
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
				Fn2323(m, b)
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
		d = Fn2328(m, 19660336)
		a = m.M
		if d == 0 {
			i = j
		} else {
			D = 0
			*(*int32)(unsafe.Add(a, uint32(d+12))) = D
			*(*int32)(unsafe.Add(a, uint32(d+8))) = 1891
			n = Fn4956(m, 6, 14, d)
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
						Fn2323(m, n)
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
					Fn2323(m, d)
					a = m.M
				}
			}
			I = 6
			J = 3
			c = Fn2328(m, 19660336)
			a = m.M
			if c != 0 {
				*(*int32)(unsafe.Add(a, uint32(c+12))) = J
				*(*int32)(unsafe.Add(a, uint32(c+8))) = 1892
				o = Fn4956(m, I, 2, c)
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
							Fn2323(m, o)
							a = m.M
						}
					}
				}
				p = Fn4956(m, I, J, c)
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
							Fn2323(m, p)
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
						Fn2323(m, c)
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
				e = Fn2328(m, 19660336)
				a = m.M
				if e == 0 {
					i = j
				} else {
					*(*int32)(unsafe.Add(a, uint32(e+12))) = 3
					*(*int32)(unsafe.Add(a, uint32(e+8))) = 1893
					q = Fn4956(m, 6, 13, e)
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
								Fn2323(m, q)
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
							Fn2323(m, e)
							a = m.M
						}
					}
					W = 4
					f = Fn2328(m, 19660336)
					a = m.M
					if f != 0 {
						*(*int32)(unsafe.Add(a, uint32(f+12))) = W
						*(*int32)(unsafe.Add(a, uint32(f+8))) = 1894
						r = Fn4956(m, 6, W, f)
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
									Fn2323(m, r)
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
								Fn2323(m, f)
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
						g = Fn2328(m, 19660336)
						a = m.M
						if g != 0 {
							*(*int32)(unsafe.Add(a, uint32(g+12))) = ac
							*(*int32)(unsafe.Add(a, uint32(g+8))) = 1894
							s = Fn4956(m, ac, 16, g)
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
										Fn2323(m, s)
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
									Fn2323(m, g)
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
							h = Fn2328(m, 19660336)
							a = m.M
							if h != 0 {
								*(*int32)(unsafe.Add(a, uint32(h+12))) = 5
								*(*int32)(unsafe.Add(a, uint32(h+8))) = 1894
								t = Fn4956(m, 6, 17, h)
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
											Fn2323(m, t)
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
										Fn2323(m, h)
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
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aa, 16990632)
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
	p = Fn4552(m, e)
	a = m.M
	if p != 0 {
		d = p
		goto b
	}
	Fn4479(m)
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
	aA = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, ay, d, az, 19619644)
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
	Fn2323(m, d)
	a = m.M
d:
	if aA != 0 {
		goto n
	}
	T = 19619644
o:
	g = T
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N&64 != 0 {
		goto p
	}
	g = 19619644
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
	aw = Fn4953(m, r, 7, O)
	a = m.M
	if aw != 0 {
		g = 0
		goto a
	}
	g = 19619644
	goto a
n:
	T = 0
	goto o
}
func Fn5158(m *base.Module, l0 int32) {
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if u != 0 {
		goto j
	}
	H = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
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
	Fn5152(m, v)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	f = ap
c:
	if f&1 != 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	aq = base.B2i32(l == f)
	if l == f {
		goto m
	}
	J = l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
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
	N = b + 19661044
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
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
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c + S
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
s:
	if p != N {
		g = p
		goto r
	}
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	av = base.B2i32(q == 1)
	if q == 1 {
		goto t
	}
	T = q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = T
	if q == 1 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if r == h {
		goto x
	}
	V = r
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = V
	if r != h {
		y = r
		goto f
	}
	Fn5155(m, x+4)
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
	az = Fn9359(m, d, 0)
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
	aC = Fn9356(m, A, 1)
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
	Fn9345(m, G, 1, C^128)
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
	Fn5153(m, v)
	a = m.M
	m.G0 = k + 80
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if o == f {
		goto L
	}
	K = o
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = K
	*(*int32)(unsafe.Add(a, uint32(k))) = f & -2
	if o != f {
		L = o
		goto p
	}
N:
	ar = Fn5154(m, v, -1)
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
	Fn5245(m, 16782568, 16930547)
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	ax = base.B2i32(n == h)
	if n == h {
		goto P
	}
	W = n
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = W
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
	Fn9345(m, B, 1, 0)
	a = m.M
	goto g
S:
	ae = i + 1
	goto T
G:
	aF = *(*int32)(unsafe.Add(a, _consts[102]))
	if aF == 19951440 {
		goto U
	}
	aG = Fn9334(m, 19951440)
	a = m.M
U:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, _consts[103]))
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
	*(*int32)(unsafe.Add(a, _consts[104])) = e + -60
W:
	ai = ag << 1 & (t << 29) >> 31 & 2147483647
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	ak = 19951440
	if D == 19951512 {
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
func Fn5175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, b, aI, aJ, c, K, r, L, N, O, s, al, j, k, am, P int32
	var aK, e, aL, l, aM, t, aN, aO, n, u, aP, Q, R, v, S, T int32
	var U, w, an, o, p, ao, V, aQ, d, aR, W, x, ap, X, aS, y int32
	var aT, aU, aV, g, Y, aW, aq, Z, aa, ar, aX, z, aY, as, at, ab int32
	var ac, A, au, aZ, av, aw, ax, a0, a1, B, a2, ay, ad, ae, af, C int32
	var az, a3, aA, aB, aC, a4, i, ag, aD, D, a5, f, a6, ah, ai, E int32
	var aj, a7, F, a8, a9, ba, bb, q, h, bc, G, bd, aE, ak, aF, H int32
	var I, aG, J int32
	_, _, _, _, _, _, _ = aO, aU, aZ, a0, a3, a4, bb
	aH = m.G0
	b = aH - 65568
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aI != 0 {
		goto i
	}
	J = 0
f:
	m.G0 = b + 65568
	return J
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(aJ)))
	K = *(*int32)(unsafe.Add(a, _consts[105]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		j = K
		k = r
		goto g
	}
	if r != K {
		j = K
		k = r
		goto g
	}
	L = c + 4
	N = 17276508
j:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if s == 0 {
		j = O
		k = s
		goto g
	}
	al = 4
	if s == O {
		L = L + al
		N = N + al
		goto j
	}
	j = O
	k = s
g:
	if base.B2i32(j < k)-base.B2i32(k < j) != 0 {
		goto k
	}
	am = b + 49184
	P = 4096
	aK = m.G0
	e = aK - 4128
	m.G0 = e
	aL = Fn9264(m, e+16, P)
	a = m.M
	if aL != 0 {
		goto l
	}
	n = 0
b:
	m.G0 = e + 4128
	if n != 0 {
		goto m
	}
	J = 0
	goto f
c:
	aG = Fn3305(m, H, I)
	a = m.M
	if aG != 0 {
		goto n
	}
	J = -1
	goto f
k:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[106]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == Q {
		o = R
		p = v
		goto h
	}
	if v != R {
		o = R
		p = v
		goto h
	}
	S = c + 4
	T = 17276520
o:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = *(*int32)(unsafe.Add(a, uint32(S)))
	if w == 0 {
		o = U
		p = w
		goto h
	}
	an = 4
	if w == U {
		S = S + an
		T = T + an
		goto o
	}
	o = U
	p = w
h:
	if base.B2i32(o < p)-base.B2i32(p < o) == 0 {
		H = c
		I = Q
		goto c
	}
	ao = 4097
	V = 0
	aQ = m.G0
	d = aQ - 4128
	m.G0 = d
	aR = Fn5825(m, c, d+16, V, V, 1, V, 2)
	a = m.M
	if aR != 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W != 0 {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, _consts[107])) = 28
	g = -1
a:
	m.G0 = d + 4128
	if 1 <= g {
		goto r
	}
	i = c
d:
	ag = b + 49184
	aD = 4096
	D = 0
	a5 = m.G0
	f = a5 - 16
	m.G0 = f
	a6 = Fn5825(m, i, f+8, D, D, 1, D, 2)
	a = m.M
	if a6 != 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah != 0 {
		goto t
	}
s:
	*(*int32)(unsafe.Add(a, _consts[107])) = 28
	q = D
e:
	m.G0 = f + 16
	if q != 0 {
		goto u
	}
	h = i
v:
	bc = Fn9555(m, h)
	a = m.M
	G = h + bc<<2
w:
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if bd == 47 {
		ak = G
		goto x
	}
	aE = G + -4
	if uint32(h) <= uint32(aE) {
		G = aE
		goto w
	}
	ak = 0
x:
	if ak == 0 {
		H = h
		I = Q
		goto c
	}
	aF = (ak - h + 4) >> 2
	H = h
	I = aF - base.B2i32(1 < aF)
	goto c
m:
	u = 0
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b+49184+u)))
	if aP != 0 {
		u = u + 4
		goto y
	}
	H = b + 49184
	I = (u + 0) >> 2
	goto c
l:
	l = 0
	aM = Fn5822(m, e+16, e+4124, e+12, l, l, 2)
	a = m.M
	if aM != 0 {
		n = l
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	if t == 0 {
		n = l
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if !(uint32(aN) < uint32(P)) {
		Fn2578(m, t)
		a = m.M
		n = l
		goto b
	}
	aO = Fn9557(m, am, t, P)
	a = m.M
	Fn2578(m, t)
	a = m.M
	n = am
	goto b
r:
	Y = b + 32784
	*(*int32)(unsafe.Add(a, uint32(Y+g<<2))) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if aW == 47 {
		i = Y
		goto d
	}
	aq = b + 32780
z:
	Z = aq + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		goto A
	}
	if aa != 47 {
		aq = Z
		goto z
	}
A:
	if aa != 0 {
		goto B
	}
	ar = 0
C:
	if ar != 0 {
		goto D
	}
	i = c
	goto d
q:
	x = Fn9276(m, W, d+16, 4096)
	a = m.M
	Fn2578(m, W)
	a = m.M
	if x == -1 {
		g = x
		goto a
	}
	if x == 4096 {
		*(*int32)(unsafe.Add(a, _consts[107])) = 28
		g = -1
		goto a
	}
	ap = d + 16
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+x))) = uint8(X)
	aS = Fn5822(m, ap, d+4124, d+12, X, X, 2)
	a = m.M
	if aS != 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	if y != 0 {
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, _consts[107])) = 28
	g = -1
	goto a
F:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if !(uint32(aT) < uint32(ao)) {
		Fn2578(m, y)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[107])) = 28
		g = -1
		goto a
	}
	aU = Fn9557(m, b+32784, y, ao)
	a = m.M
	Fn2578(m, y)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = aV
	goto a
D:
	aX = Fn9555(m, c)
	a = m.M
	z = c + aX<<2
G:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if aY == 47 {
		at = z
		goto H
	}
	as = z + -4
	if uint32(c) <= uint32(as) {
		z = as
		goto G
	}
	at = 0
H:
	if at == 0 {
		i = Y
		goto d
	}
	ab = c
	ac = 4096
	A = b
I:
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if au != 0 {
		goto J
	}
	aZ = Fn9565(m, A, 0, ac)
	a = m.M
K:
	a1 = Fn9555(m, b)
	a = m.M
	B = b + a1<<2
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a2 == 47 {
		ad = B
		goto M
	}
	ay = B + -4
	if uint32(b) <= uint32(ay) {
		B = ay
		goto L
	}
	ad = 0
M:
	ae = b + 32784
	af = 4096
	C = ad + 4
N:
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if az != 0 {
		goto O
	}
	a3 = Fn9565(m, C, 0, af)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[110]))) = 0
	i = b
	goto d
B:
	ar = Z
	goto C
Q:
	a0 = Fn9565(m, aw, 0, 0)
	a = m.M
	goto K
J:
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	av = 4
	aw = A + av
	ax = ac + -1
	if ax != 0 {
		ab = ab + av
		ac = ax
		A = aw
		goto I
	}
	goto Q
R:
	a4 = Fn9565(m, aB, 0, 0)
	a = m.M
	goto P
O:
	*(*int32)(unsafe.Add(a, uint32(C))) = az
	aA = 4
	aB = C + aA
	aC = af + -1
	if aC != 0 {
		ae = ae + aA
		af = aC
		C = aB
		goto N
	}
	goto R
t:
	ai = 0
	E = Fn9316(m, ah, ai)
	a = m.M
	Fn2578(m, ah)
	a = m.M
	if E == ai {
		q = ai
		goto e
	}
	aj = 0
	a7 = Fn5822(m, E, f+12, f+4, aj, aj, 2)
	a = m.M
	if a7 == aj {
		goto S
	}
	Fn9580(m, E)
	a = m.M
T:
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = 28
	q = a8
	goto e
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(a9) < uint32(aD) {
		goto V
	}
	Fn2578(m, F)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = 28
	q = ba
	goto e
S:
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn9580(m, E)
	a = m.M
	if F != 0 {
		goto U
	}
	goto T
V:
	bb = Fn9557(m, ag, F, aD)
	a = m.M
	Fn2578(m, F)
	a = m.M
	q = ag
	goto e
u:
	h = ag
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	J = 1
	goto f
}
func Fn5194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, l, f, E, n, g, h, F, G, H, I, J, o, b, K int32
	var c, L, i, p, N, q, O, r, P, Q, s, R, t, S, T, u int32
	var U, v, V, W, w, X, j, Y, x, Z, aa, ab, ac, ad, ae, af int32
	var k, y, z, A, ag, B int32
	var C, D int64
	_, _, _, _, _, _, _, _, _ = Q, T, W, X, Y, ac, ae, af, ag
	d = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	if H != 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(a, uint32(l0))) = C
		return
	}
	if d == 0 {
		goto i
	}
	I = Fn2558(m, d)
	a = m.M
	if !(-1 < I) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16837853
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16889887
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
i:
	if h < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = h
j:
	if g < 0 {
		goto k
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = base.B2i32(g == J)
k:
	if e < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = e
l:
	if n != 0 {
		goto m
	}
	B = f
n:
	*(*int32)(unsafe.Add(a, _consts[115])) = E
	*(*int32)(unsafe.Add(a, _consts[116])) = n
	*(*int32)(unsafe.Add(a, _consts[117])) = g
	*(*int32)(unsafe.Add(a, _consts[118])) = h
	*(*int32)(unsafe.Add(a, _consts[119])) = F
	*(*int32)(unsafe.Add(a, _consts[120])) = G
	*(*int32)(unsafe.Add(a, _consts[121])) = d
	*(*int32)(unsafe.Add(a, _consts[122])) = e
	*(*int32)(unsafe.Add(a, _consts[123])) = l
	*(*int32)(unsafe.Add(a, _consts[124])) = B
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	return
m:
	o = 0
	if f == o {
		A = o
		goto o
	}
	b = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	L = Fn9404(m, b, b)
	a = m.M
	i = Fn2584(m, L)
	a = m.M
	if i == b {
		y = b
		goto p
	}
	p = Fn9306(m, 16965623)
	a = m.M
	if p == 0 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if N != 0 {
		goto a
	}
q:
	q = 0
	O = Fn9404(m, q, 16980465)
	a = m.M
	if O == q {
		goto b
	}
	r = Fn9399(m, 14)
	a = m.M
	if r == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if P == 0 {
		goto c
	}
	j = 17278240
d:
	Y = Fn9404(m, 6, 17038680)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn5821(m)
	a = m.M
	Z = Fn9309(m, 16970470, x, 1)
	a = m.M
	if Z == 0 {
		goto r
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = Fn9501(m, 17034142, 51, 1, ab)
	a = m.M
	k = aa
e:
	Fn2578(m, i)
	a = m.M
	y = k
p:
	m.G0 = c + 16
	if y != 0 {
		goto s
	}
	z = b
t:
	A = z
o:
	ag = Fn9404(m, 0, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	B = A
	goto n
a:
	w = 0
	X = Fn9404(m, w, i)
	a = m.M
	k = w
	goto e
b:
	s = 0
	R = Fn9404(m, s, 16980308)
	a = m.M
	if R == s {
		goto f
	}
	t = Fn9399(m, 14)
	a = m.M
	if t == 0 {
		goto g
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if S == 0 {
		goto g
	}
	j = 17278244
	goto d
c:
	Q = Fn9404(m, 0, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	goto b
f:
	u = 0
	U = Fn9404(m, u, 16980467)
	a = m.M
	if U == u {
		goto a
	}
	v = Fn9399(m, 14)
	a = m.M
	if v == 0 {
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V == 0 {
		goto h
	}
	j = 17278248
	goto d
g:
	T = Fn9404(m, 0, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	goto f
h:
	W = Fn9404(m, 0, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	goto a
r:
	if l == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	ad = *(*int32)(unsafe.Add(a, _consts[45]))
	ae = Fn9489(m, ad, 17278256, c)
	a = m.M
u:
	af = Fn9404(m, 6, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	k = 1
	goto e
s:
	z = f
	goto t
}
func Fn5224(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16923968
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864105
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
	Fn4892(m, b+32, l, y)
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
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = Fn4454(m, D, 16838194, C)
	a = m.M
a:
	m.G0 = c + 32
	g = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g & 16863865
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & 16892289
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(g) >> 31)
	goto c
g:
	Fn5225(m, b+32, l1)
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
	Q = *(*int32)(unsafe.Add(a, _consts[84]))
	if P != Q {
		goto e
	}
	Fn5163(m, b+32, l)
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
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	W = Fn4454(m, V, 16838194, U)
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
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	I = Fn4454(m, H, 16906996, G)
	a = m.M
	goto a
m:
	J = Fn9534(m, e, 16929571)
	a = m.M
	if J == 0 {
		K = Fn4493(m)
		a = m.M
		goto a
	}
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[76]))
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if o != L {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
		N = Fn4454(m, n, 16834845, c+16)
		a = m.M
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	O = Fn4454(m, n, 16835002, c)
	a = m.M
	goto a
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[126]))) = ah
	ai = Fn5603(m, l1)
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
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = Fn4454(m, Z, 16906996, Y)
	a = m.M
	goto b
o:
	ab = Fn9534(m, f, 16929571)
	a = m.M
	if ab == 0 {
		ac = Fn4493(m)
		a = m.M
		goto b
	}
	ad = 0
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != ad {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
		ae = Fn4454(m, p, 16834845, d+16)
		a = m.M
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	af = Fn4454(m, p, 16835002, d)
	a = m.M
	goto b
j:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
}
func Fn5305(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, o, b, p, q, P, Q, R, S, T, U, g, V, W, r, s int32
	var c, t, X, u, l, Y, v, w, x, y, Z, z, aa, A, ab, ac int32
	var ad, ae, n, B, af, C, D, i, E, j, ag, k, ah, F, G, H int32
	var h, d, ai, I, J, aj, K, ak, L, al, am, an, e int32
	var ao, N, f, ap int64
	_, _, _, _, _, _, _, _ = T, ad, ae, af, ag, ah, ai, an
	O = m.G0
	o = 48
	b = O - o
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p+o)))
	if q == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(q+132)))
	if P != 0 {
		goto j
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = Fn4454(m, S, 16831349, b)
	a = m.M
	e = R
a:
	m.G0 = b + 48
	return e
j:
	U = m.G0
	g = U - 16
	m.G0 = g
	if l0 != 0 {
		goto k
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	f = -1
c:
	m.G0 = g + 16
	if f != -1 {
		goto l
	}
	y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if z == y {
		A = y
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = aa
m:
	if A == 0 {
		goto d
	}
	e = 0
	goto a
n:
	ae = 920
	n = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if n != 0 {
		goto o
	}
	B = 1
p:
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(B)
	if n == 0 {
		goto q
	}
	af = Fn5057(m, 19666088, -1, 0)
	a = m.M
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[78]))
	if D == C {
		j = C
		goto e
	}
	i = D
r:
	ap = *(*int64)(unsafe.Add(a, uint32(i+3648)))
	if f != ap {
		goto s
	}
	j = i
e:
	ag = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	ah = base.B2i32(k == 1)
	if k == 1 {
		goto t
	}
	F = k
u:
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(F)
	if k == 1 {
		goto f
	}
	G = 19666088
	H = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if H&1 == 0 {
		goto g
	}
	h = H
v:
	if h&2 == 0 {
		goto w
	}
	Fn5157(m, G, 1905, G)
	a = m.M
f:
	if j != 0 {
		e = j
		goto a
	}
	J = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if K == J {
		L = J
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = ak
x:
	if L == 0 {
		goto y
	}
	e = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = Fn4454(m, ac, 16959368, b+16)
	a = m.M
	e = ab
	goto a
l:
	if -1 < f {
		goto n
	}
	goto d
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+84)))
	r = W & 16777216
	if r != 0 {
		c = l0
		goto h
	}
	s = Fn509(m, l0)
	a = m.M
	if s != 0 {
		c = s
		goto h
	}
	f = -1
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(t) {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_s(X * (1 - t&3))
	v = 0
A:
	if r != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	ao = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if v != 0 {
		goto B
	}
	N = ao
C:
	f = N
	goto c
z:
	u = 8
	l = 1
	Y = Fn1805(m, c, g+u, u, l, l, l)
	a = m.M
	v = int32(uint32(Y) >> 31)
	goto A
B:
	N = -1
	goto C
o:
	B = n
	goto p
D:
	j = 0
	goto e
s:
	E = *(*int32)(unsafe.Add(a, uint32(i+3644)))
	if E != 0 {
		i = E
		goto r
	}
	goto D
t:
	F = 0
	goto u
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto g
w:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	ai = base.B2i32(d == h&255)
	if d == h&255 {
		goto F
	}
	I = d
G:
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(I)
	if d == h&255 {
		goto f
	}
	if d&1 != 0 {
		h = d
		goto v
	}
	goto E
F:
	I = 0
	goto G
y:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[79]))
	an = Fn4454(m, am, 16922122, b+32)
	a = m.M
	e = al
	goto a
}
func Fn5399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, E, l, f, n, o, p, h, F, c, i, G, H, I, J int32
	var q, r, d, K, s, L, t, j, u, v, N, e, w, x, y, z int32
	var O, A, g, B, C, D int32
	_ = L
	b = Fn1785(m, l1)
	a = m.M
	if b != 0 {
		goto g
	}
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = E + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if f == k {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	return 1
g:
	p = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	F = m.G0
	c = F - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if i == 19634640 {
		goto b
	}
	if i == 19635216 {
		goto b
	}
	G = Fn2866(m, i, 19634640)
	a = m.M
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+4)))
	I = Fn2866(m, H, 19635216)
	a = m.M
	if I != 0 {
		goto b
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	e = -1
a:
	m.G0 = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	y = 1
	switch e + y {
	case 0:
		goto h
	default:
	case 2:
		D = y
		goto i
	}
	D = 0
i:
	return D
b:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J != 19646544 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if q != -1 {
		v = q
		goto f
	}
j:
	r = Fn2347(m, b)
	a = m.M
	if r != -1 {
		v = r
		goto f
	}
	d = Fn4477(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	if K == s {
		goto k
	}
	Fn4456(m, d)
	a = m.M
	e = -1
	goto a
f:
	N = Fn2663(m, h, b, v, c+12)
	a = m.M
	e = N
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	L = Fn4454(m, s, 17017394, c)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = -1
		goto a
	}
	j = -1
	u = t + j
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = j
	goto a
h:
	z = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	A = O + 88
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if g == z {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	return 1
}
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, g, t, u, v, w, b, x, h, k, y, z, l, i, A, B int32
	var C, D, E, F, G, H, I, J, K, d, L, f, N, n, o, p int32
	var e, c, O, q, j, P, Q, r int32
	_, _, _, _, _, _, _, _ = u, x, y, A, L, N, O, Q
	s = *(*int32)(unsafe.Add(a, _consts[127]))
	g = Fn9335(m, s)
	a = m.M
	if g == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[127]))
		u = Fn9343(m, t, 19571608)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, v, l1, l2)
	a = m.M
	if g != 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	x = 5744
	h = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if h != 0 {
		goto g
	}
	k = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(k)
	if h == 0 {
		goto i
	}
	y = Fn5057(m, 19670912, -1, 0)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	if z == 0 {
		d = b
		goto a
	}
	if l1 == 0 {
		goto j
	}
	if b == l1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[130]))
	if l == 0 {
		goto b
	}
	i = Fn4722(m, l, l1)
	a = m.M
	if i == 0 {
		goto b
	}
	A = 5748
	B = *(*int32)(unsafe.Add(a, _consts[131]))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[131])) = B - C
	D = *(*int32)(unsafe.Add(a, _consts[132]))
	E = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[E].(func(*base.Module, int32, int32))(m, D, i)
	a = m.M
b:
	F = Fn5766(m, 0, b, l2)
	a = m.M
	if -1 < F {
		d = b
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[45]))
	H = Fn9480(m, G)
	a = m.M
	Fn5228(m, H, 1, 16935669, 16913320, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return r
c:
	P = *(*int32)(unsafe.Add(a, _consts[127]))
	Q = Fn9343(m, P, 0)
	a = m.M
	r = j
	goto e
d:
	if g != 0 {
		r = b
		goto e
	}
	j = b
	goto c
g:
	k = h
	goto h
a:
	L = 5744
	f = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	N = base.B2i32(f == 1)
	if f == 1 {
		goto k
	}
	n = f
l:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(n)
	if f == 1 {
		j = d
		goto c
	}
	o = 19670912
	p = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if p&1 == 0 {
		goto f
	}
	e = p
m:
	if e&2 == 0 {
		goto n
	}
	Fn5157(m, o, 1905, o)
	a = m.M
o:
	j = d
	goto c
j:
	I = Fn5766(m, 0, b, l2)
	a = m.M
	if -1 < I {
		d = b
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.T0[K].(func(*base.Module, int32, int32))(m, J, b)
	a = m.M
	d = 0
	goto a
k:
	n = 0
	goto l
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto f
n:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	O = base.B2i32(c == e&255)
	if c == e&255 {
		goto q
	}
	q = c
r:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(q)
	if c == e&255 {
		goto o
	}
	if c&1 != 0 {
		e = c
		goto m
	}
	goto p
q:
	q = 0
	goto r
}
func Fn5768(m *base.Module) {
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if k != 0 {
		goto h
	}
	p = 1
i:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(p)
	if k == 0 {
		goto j
	}
	J = Fn5057(m, 19670912, -1, 0)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, _consts[129]))
	if K != 0 {
		goto k
	}
	L = 5744
	f = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	N = base.B2i32(f == 1)
	if f == 1 {
		goto l
	}
	q = f
m:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(q)
	if f == 1 {
		goto d
	}
	r = 19670912
	s = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if s&1 == 0 {
		goto e
	}
	d = s
n:
	if d&2 == 0 {
		goto o
	}
	Fn5157(m, r, 1905, r)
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
	*(*int32)(unsafe.Add(a, _consts[129])) = u
	P = 19670872
	Q = 968
	l = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if l != 0 {
		goto q
	}
	v = 1
r:
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(v)
	if l == 0 {
		goto s
	}
	Fn5082(m, 19666136)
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	V = base.B2i32(g == 1)
	if g == 1 {
		goto w
	}
	w = g
x:
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(w)
	if g == 1 {
		goto y
	}
	Fn5083(m, 19666136)
	a = m.M
y:
	x = 1
	W = 19670852
	X = 968
	n = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if n != 0 {
		goto z
	}
	y = x
A:
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(y)
	if n == 0 {
		goto B
	}
	Fn5082(m, 19666136)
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	ac = base.B2i32(h == 1)
	if h == 1 {
		goto F
	}
	z = h
G:
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(z)
	if h == 1 {
		goto H
	}
	Fn5083(m, 19666136)
	a = m.M
H:
	ad = 19670892
	ae = 968
	o = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if o != 0 {
		goto I
	}
	A = 1
J:
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(A)
	if o == 0 {
		goto K
	}
	Fn5082(m, 19666136)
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	aj = base.B2i32(i == 1)
	if i == 1 {
		goto O
	}
	B = i
P:
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(B)
	if i == 1 {
		goto Q
	}
	Fn5083(m, 19666136)
	a = m.M
Q:
	ak = *(*int32)(unsafe.Add(a, _consts[127]))
	al = Fn9343(m, ak, 19571608)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4729(m, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn4729(m, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[136]))
	Fn4729(m, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn4729(m, ap)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[131])) = 0
	aq = *(*int32)(unsafe.Add(a, _consts[127]))
	ar = Fn9343(m, aq, 0)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[132]))
	at = 5760
	au = *(*int32)(unsafe.Add(a, _consts[138]))
	av = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[av].(func(*base.Module, int32, int32))(m, as, au)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = C
	aw = 5744
	j = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	ax = base.B2i32(j == 1)
	if j == 1 {
		goto R
	}
	D = j
S:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(D)
	if j == 1 {
		goto f
	}
	E = 19670912
	F = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if F&1 == 0 {
		goto g
	}
	e = F
T:
	if e&2 == 0 {
		goto U
	}
	Fn5157(m, E, 1905, E)
	a = m.M
f:
	H = 0
	az = Fn2411(m, H, H)
	a = m.M
	goto d
l:
	q = 0
	goto m
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	goto e
o:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	O = base.B2i32(b == d&255)
	if b == d&255 {
		goto W
	}
	t = b
X:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(t)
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
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[139])) = T
	aE = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, _consts[141])) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, _consts[142])) = aF
	goto a
u:
	S = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[143])) = S
	aC = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, _consts[144])) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, _consts[145])) = aD
	goto a
t:
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[146])) = R
	aA = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, _consts[147])) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, _consts[148])) = aB
	goto a
w:
	w = 0
	goto x
z:
	y = n
	goto A
E:
	aa = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[139])) = aa
	aK = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, _consts[141])) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[142])) = aL
	goto b
D:
	Z = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[143])) = Z
	aI = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, _consts[144])) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[145])) = aJ
	goto b
C:
	Y = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[146])) = Y
	aG = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, _consts[147])) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[148])) = aH
	goto b
F:
	z = 0
	goto G
I:
	A = o
	goto J
N:
	ah = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ah
	aQ = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, _consts[141])) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[142])) = aR
	goto c
M:
	ag = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[143])) = ag
	aO = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, _consts[144])) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[145])) = aP
	goto c
L:
	af = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[146])) = af
	aM = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, _consts[147])) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[148])) = aN
	goto c
O:
	B = 0
	goto P
R:
	D = C
	goto S
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	goto g
U:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	ay = base.B2i32(c == e&255)
	if c == e&255 {
		goto Z
	}
	G = c
aa:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(G)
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
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, y, n, o, p, q, c, z, d, r, A, B, b, g, e, s int32
	var h, i, f, j, k, t, u, v, C, w, l int32
	if l5 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[122]))
	if x < 1 {
		goto d
	}
	y = Fn3396(m, l0, l1, l2, l3, l4, l6)
	a = m.M
	return y
a:
	return l
c:
	if l4 == 0 {
		goto e
	}
	Fn2578(m, b)
	a = m.M
f:
	if l2 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
g:
	if l3 == 0 {
		l = -2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16838304
	return -2
b:
	C = Fn5827(m, l0, l1, l2, l3, l4, l6)
	a = m.M
	l = C
	goto a
d:
	n = *(*int32)(unsafe.Add(a, _consts[155]))
	if n != -1 {
		p = n
		goto h
	}
	o = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[155])) = o
	p = o
h:
	if p == 0 {
		goto b
	}
	switch l6 + -1 {
	case 0:
		goto i
	case 1:
		q = 1
	default:
		l = -3
		goto a
	}
j:
	c = 0
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	if z != 0 {
		c = c + 4
		goto k
	}
	d = (c + 0) >> 2
	r = d + 1
	if l4 == 0 {
		goto l
	}
	A = Fn2575(m, r)
	a = m.M
	b = A
m:
	if b != 0 {
		goto n
	}
	return -1
i:
	q = 0
	goto j
l:
	B = Fn2579(m, r)
	a = m.M
	b = B
	goto m
n:
	if d == 0 {
		u = b
		goto o
	}
	if q != 0 {
		goto p
	}
	g = l0
	e = 0
q:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 127 < s {
		w = e
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(s)
	h = e + 1
	if d != h {
		g = g + 4
		e = h
		goto q
	}
	t = h
r:
	u = b + t
o:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return v
p:
	i = l0
	f = 0
s:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 128 {
		goto t
	}
	if j&2147483520 != 56448 {
		w = f
		goto c
	}
t:
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(j)
	k = f + 1
	if d != k {
		i = i + 4
		f = k
		goto s
	}
	t = k
	goto r
e:
	Fn2582(m, b)
	a = m.M
	goto f
}
func Fn5877(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, Q, b, u, v, R, S, w, x, T, y, z, U, A, l, V int32
	var W, c, B, C, X, f, D, Y, Z, E, n, aa, i, g, ab, d int32
	var k, ac, o, F, ad, ae, af, G, H, p, I, ag, ah, e, j, q int32
	var J, K, r, L, N, s, ai, O, t, aj, ak, al, am, h int32
	_, _, _, _ = ad, ae, ag, ah
	P = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	u = 8
	v = b + u
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(R+u)))
	w = *(*int32)(unsafe.Add(a, uint32(S+3840)))
	if w != 0 {
		goto f
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	y = x
g:
	if y < 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		h = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	U = m.G0
	A = 16
	l = U - A
	m.G0 = l
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	W = Fn5582(m, V, 16871242, 16963679, b)
	a = m.M
	m.G0 = l + A
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < W {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	s = 0
	ai = m.G0
	O = 16
	t = ai - O
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	aj = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn5580(m, 19721924, aj, 17035366, s)
	a = m.M
	m.G0 = t + O
	ak = Fn5392(m, b+12)
	a = m.M
	if ak == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	h = 1
b:
	m.G0 = b + 16
	return h
f:
	T = Fn2030(m, w, 16942494, v)
	a = m.M
	y = T
	goto g
h:
	X = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if Y&8 == X {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D+28)))
	E = *(*int32)(unsafe.Add(a, uint32(c+Z)))
	if E != 0 {
		goto k
	}
j:
	n = 0
	aa = Fn889(m, f, c, n, n, n)
	a = m.M
	j = aa
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto d
	}
	Fn2323(m, q)
	a = m.M
d:
	if j == 0 {
		goto c
	}
	r = 0
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		h = r
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		h = r
		goto b
	}
	Fn2323(m, j)
	a = m.M
	h = r
	goto b
k:
	i = 0
	g = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, i, i, i)
	a = m.M
	ab = m.G0
	d = ab - 64
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto m
	}
	if k == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ac != 0 {
		e = 0
		goto a
	}
n:
	o = 0
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	if c == o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	ad = Fn4459(m, f, F, 16854222, d+16)
	a = m.M
	e = o
a:
	m.G0 = d + 64
	j = e
	goto l
m:
	if k == 0 {
		e = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if af == 0 {
		e = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	p = 0
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	if c == p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	ag = Fn4489(m, f, I, 16794399, d+48)
	a = m.M
	e = p
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	ae = Fn4459(m, f, F, 16854176, d)
	a = m.M
	e = o
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	ah = Fn4489(m, f, I, 16794356, d+32)
	a = m.M
	e = p
	goto a
i:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5378(m, am, 1)
	a = m.M
	h = s
	goto b
}
func Fn5880(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, W, b, j, X, Y, s, t, d, u, Z, c, aa, ab, ac, ad int32
	var v, ae, af, ag, w, ah, ai, x, aj, ak, y, al, z, A, B, C int32
	var g, am, k, an, ao, D, ap, e, aq, l, ar, as, at, f, au, E int32
	var F, n, o, av, aw, h, ax, ay, az, aA, aB, aC, aD, aE, aF, G int32
	var p, H, aG, aH, I, aI, aJ, aK, aL, q, aM, i, aN, aO, J int32
	var K, L, aP, aQ, N, aR, aS, aT, aU, aV, aW, O, aX, P, r, Q int64
	var R, S, aY, aZ, a0, a1, a2, a3, a4, a5, a6, T, U, a7, a8, a9 int64
	var ba int64
	V = 0
	W = m.G0
	b = W - 400
	m.G0 = b
	j = b + 24
	X = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if X == V {
		goto e
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(j))) = K
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s != 0 {
		o = s
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b+360))) = 4294967298
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b+396))) = t
	*(*int64)(unsafe.Add(a, uint32(b+372))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b+368))) = t
	L = -1
	*(*int64)(unsafe.Add(a, uint32(b+388))) = L
	*(*int64)(unsafe.Add(a, uint32(b+380))) = L
	d = b + 56
	u = b + 360
	Z = m.G0
	c = Z - 80
	m.G0 = c
	if u != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16965301
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16783280
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
a:
	m.G0 = c + 80
	aX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	z = base.I32_wrap_i64(P)
	if z != 0 {
		o = z
		goto b
	}
	A = 0
	B = 268
	base.MemoryFill(m, b+80, A, B)
	r = -1
	*(*int64)(unsafe.Add(a, uint32(b+84))) = r
	C = -1
	*(*int32)(unsafe.Add(a, uint32(b+76))) = C
	Q = 8589934591
	*(*int64)(unsafe.Add(a, uint32(b+68))) = Q
	*(*int64)(unsafe.Add(a, uint32(b+92))) = r
	*(*int64)(unsafe.Add(a, uint32(b+348))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b+356))) = A
	*(*int32)(unsafe.Add(a, uint32(b+248))) = C
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b+240))) = g
	*(*int64)(unsafe.Add(a, uint32(b+260))) = r
	*(*int64)(unsafe.Add(a, uint32(b+100))) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b+188))) = R
	*(*int32)(unsafe.Add(a, uint32(b+176))) = g
	S = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b+60))) = S
	*(*int64)(unsafe.Add(a, uint32(b+196))) = R
	*(*int64)(unsafe.Add(a, uint32(b+212))) = S
	*(*int32)(unsafe.Add(a, uint32(b+B))) = g
	*(*int32)(unsafe.Add(a, uint32(b+224))) = g
	*(*int32)(unsafe.Add(a, uint32(b+204))) = g
	*(*int32)(unsafe.Add(a, uint32(b+220))) = g
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+140))) = g
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if am == 0 {
		goto h
	}
	k = b + 40
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = 0
	ap = m.G0
	e = ap - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	Fn5221(m, e+16, b+56, e)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aq == D {
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = aZ
j:
	m.G0 = e + 32
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E != 0 {
		n = E
		goto c
	}
	Fn5222(m, b+40, b+56)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	F = base.I32_wrap_i64(T)
	if F != 0 {
		n = F
		goto c
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	n = 0
c:
	Fn4878(m, b+56)
	a = m.M
	o = n
b:
	switch o {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	q = b + 8
	aM = m.G0
	i = aM - 16
	m.G0 = i
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if aN != 2 {
		goto n
	}
	Fn4815(m)
	a = m.M
	Fn5161(m)
	a = m.M
	Fn4876(m)
	a = m.M
	Fn5209(m)
	a = m.M
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ba
	Fn5227(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(Y)
	Fn5269(m, j, 19665168)
	a = m.M
	goto f
g:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aa != 0 {
		goto o
	}
	ab = 0
	ac = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(ac)
	Fn5269(m, c+24, 19665168)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aP
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v != ab {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		aQ = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(d)+4)) = aQ
		ae = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
		goto a
	}
o:
	af = *(*int32)(unsafe.Add(a, _consts[86]))
	if af != 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
		*(*int64)(unsafe.Add(a, uint32(d))) = N
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = 1
	Fn5187(m, c+8, c+24, u)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aR
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ag
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = w
		aS = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(d)+4)) = aS
		ah = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
		goto a
	}
	Fn5193(m, c+8, c+24, l0)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aT
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ai
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = x
		aU = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(d)+4)) = aU
		aj = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		goto a
	}
	Fn5194(m, c+8, c+24)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aV
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ak
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = y
		aW = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(d)+4)) = aW
		al = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	*(*int64)(unsafe.Add(a, _consts[156])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	goto a
h:
	l = b + 40
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	at = m.G0
	f = at - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	Fn5221(m, f+16, b+56, f)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if au == 0 {
		goto p
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = a3
q:
	m.G0 = f + 32
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	goto k
i:
	Fn5178(m, k, e, b+152)
	a = m.M
	goto j
p:
	Fn5178(m, l, f, b+152)
	a = m.M
	goto q
d:
	m.G0 = b + 400
	return J
l:
	aO = Fn5872(m)
	a = m.M
	J = aO
	goto d
m:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[157])) = 19851664
	aw = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn2553(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = av
	h = 0
	ax = *(*int32)(unsafe.Add(a, _consts[159]))
	Fn2553(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[159])) = h
	ay = *(*int32)(unsafe.Add(a, _consts[160]))
	Fn2553(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[160])) = h
	az = *(*int32)(unsafe.Add(a, _consts[161]))
	Fn2553(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[161])) = h
	aA = *(*int32)(unsafe.Add(a, _consts[162]))
	Fn2553(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[162])) = h
	aB = *(*int32)(unsafe.Add(a, _consts[163]))
	Fn2553(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[163])) = h
	aC = *(*int32)(unsafe.Add(a, _consts[164]))
	Fn2553(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[164])) = h
	aD = *(*int32)(unsafe.Add(a, _consts[165]))
	Fn2553(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[165])) = h
	aE = *(*int32)(unsafe.Add(a, _consts[166]))
	Fn2553(m, aE)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[166])) = 0
	aF = *(*int32)(unsafe.Add(a, _consts[167]))
	if aF < 1 {
		goto r
	}
	G = 0
	p = G
	H = G
s:
	aG = *(*int32)(unsafe.Add(a, _consts[168]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+p)))
	Fn2553(m, aH)
	a = m.M
	I = H + 1
	aI = *(*int32)(unsafe.Add(a, _consts[167]))
	if I < aI {
		p = p + 4
		H = I
		goto s
	}
r:
	aJ = *(*int32)(unsafe.Add(a, _consts[168]))
	Fn2553(m, aJ)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[167])) = 0
	Fn5270(m, 19665168)
	a = m.M
	aK = 0
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	J = aL
	goto d
}
func Fn5917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn4626(m, 16982557, l2, 1, 2)
	a = m.M
	if W == 0 {
		e = r
		goto a
	}
g:
	y = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn524(m, X, b+16, y)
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
	B = Fn1806(m, Z, b+12, A, 23)
	a = m.M
	if B < z {
		e = z
		goto a
	}
	if uint32(B) < 5 {
		goto d
	}
	aa = 0
	C = *(*int32)(unsafe.Add(a, _consts[169]))
	f = Fn3310(m, 16906712)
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
	Fn5281(m, u)
	a = m.M
	if 1073741825 <= uint32(g) {
		goto k
	}
	L = t
	N = g
	O = n
l:
	ad = Fn8702(m, L, O, N)
	a = m.M
	if u != 0 {
		goto m
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am == 0 {
		goto n
	}
	Fn519(m, b+16)
	a = m.M
n:
	m.G0 = b + 64
	return e
h:
	s = 0
	ab = *(*int32)(unsafe.Add(a, _consts[170]))
	if C != 0 {
		goto o
	}
	D = ab
p:
	E = 0
	k = Fn3700(m, f, D, 1, E, E)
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
	Fn2323(m, f)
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
	Fn2323(m, k)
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
	i = c<<4 + 19674560
b:
	e = i
	goto a
j:
	ae = Fn8702(m, t, n, g)
	a = m.M
	c = ae
	goto f
k:
	K = 1073741824
	ac = Fn8702(m, t, n, K)
	a = m.M
	L = ac
	N = g + -1073741824
	O = n + K
	goto l
u:
	c = ad
	goto f
m:
	Fn5299(m, u)
	a = m.M
	goto u
t:
	if 1073741823 < uint32(c) {
		goto v
	}
	ah = 0
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if p == ah {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = aj + -1
	Fn2386(m, p)
	a = m.M
	q = p
x:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = c
	S = 8
	*(*int32)(unsafe.Add(a, uint32(q+S))) = S
	i = q
	goto b
v:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto y
	}
	al = Fn4493(m)
	a = m.M
	i = 0
	goto b
w:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		ak = Fn4493(m)
		a = m.M
		i = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	R = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < R {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = R + 1
z:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	q = h
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = T + 1
A:
	Fn2386(m, d)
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
func Fn5930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, I, k, J, K, f, L, g, N, O, s, e, l, P, Q, t int32
	var n, R, S, T, u, v, o, w, x, y, U, z, V, A, W, X int32
	var B, h, Y, Z, b, aa, ab, ac, ad, ae, c, C, af, D, i, p int32
	var d, E, q, r, F, G, j int32
	_ = O
	if l2 != 1 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 8
	J = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	f = I + J - K
	L = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	g = *(*int32)(unsafe.Add(a, uint32(L+k)))
	if f <= g^2147483647 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = Fn1228(m, N)
	a = m.M
	return -1
a:
	return j
e:
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	b = Y + Z - h
	if -1 < b {
		goto k
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ab, 16883995)
	a = m.M
	d = aa
b:
	if d != 0 {
		goto l
	}
	return -1
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if X != 0 {
		B = A
		goto e
	}
	return 0
i:
	z = l0 + 8
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if V != 0 {
		B = z
		goto e
	}
	A = z
	goto f
d:
	A = l0 + 8
	goto f
j:
	s = -1
	e = Fn774(m, f+g, 0)
	a = m.M
	if e == 0 {
		j = s
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if l == 0 {
		t = e
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if P == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l+20)))
	n = Q
n:
	if g == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	base.MemoryCopy(m, n, R+16, g)
o:
	if f == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryCopy(m, n+g, S, f)
p:
	T = *(*int32)(unsafe.Add(a, uint32(e+260)))
	u = Fn776(m, e, T)
	a = m.M
	if u == 0 {
		j = s
		goto a
	}
	v = l0 + 64
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	if x != 0 {
		goto h
	}
	Fn2323(m, o)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	y = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U + f
	goto d
g:
	n = t
	goto n
m:
	t = l + 16
	goto g
l:
	E = l0 + 68
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	r = 0
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		j = r
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	if G != 0 {
		j = r
		goto a
	}
	Fn2323(m, q)
	a = m.M
	j = r
	goto a
k:
	if h == 0 {
		goto q
	}
	if b == 1 {
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		d = ac*24 + 19690980
		goto b
	}
q:
	if b == 0 {
		d = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ae, 16905618)
		a = m.M
		d = ad
		goto b
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = C + 1
s:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(af)
	i = c
t:
	if h == 0 {
		p = i
		goto c
	}
	if b == 0 {
		p = i
		goto c
	}
	base.MemoryCopy(m, i+16, h, b)
	d = i
	goto b
c:
	d = p
	goto b
r:
	D = Fn4493(m)
	a = m.M
	if D != 0 {
		i = D
		goto t
	}
	p = 0
	goto c
}
func Fn5981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, ar, f, as, at, E, j, F, G, k, l, H, au, I, av, v int32
	var n, aw, J, g, K, o, p, ax, ay, L, b, N, O, P, az, Q int32
	var R, S, T, U, w, V, aA, W, aB, d, q, x, X, y, aC, c int32
	var r, aD, aE, aF, h, z, Y, Z, aG, i, aH, A, s, aI, aa, ab int32
	var aJ, ac, aK, ad, ae, af, t, u, aL, aM, ag, e, ah, ai, aj, ak int32
	var B, al, aN, am, aO, an, C int32
	var aP, aQ, D, ao, aR, aS, ap int64
	_, _, _ = at, aw, aI
	aq = 0
	ar = m.G0
	f = ar - 16
	m.G0 = f
	as = *(*int32)(unsafe.Add(a, _consts[171]))
	at = Fn5057(m, as, -1, 0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[172]))
	if 134217727 < uint32(E) {
		goto c
	}
	j = Fn2579(m, E<<4)
	a = m.M
	if j == 0 {
		goto c
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[173]))
	if G == F {
		goto i
	}
	k = G
	l = j
j:
	H = 8
	aP = *(*int64)(unsafe.Add(a, uint32(k+H)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aP
	au = *(*int32)(unsafe.Add(a, uint32(k+20)))
	aQ = *(*int64)(unsafe.Add(a, uint32(au+28)))
	*(*int64)(unsafe.Add(a, uint32(l+H))) = aQ
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I != 0 {
		k = I
		l = l + 16
		goto j
	}
i:
	av = 0
	D = *(*int64)(unsafe.Add(a, _consts[172]))
	v = *(*int32)(unsafe.Add(a, _consts[171]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aw = base.B2i32(n == 1)
	if n == 1 {
		goto k
	}
	J = n
l:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(J)
	if n == 1 {
		goto m
	}
	Fn5083(m, v)
	a = m.M
m:
	g = base.I32_wrap_i64(D)
	if -1 < g {
		goto n
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	d = 0
d:
	if d == 0 {
		i = F
		goto a
	}
	if D < 1 {
		goto e
	}
	q = j
	x = 0
	ao = D
o:
	aR = *(*int64)(unsafe.Add(a, uint32(q+8)))
	aS = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aS
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_rotl(aR, int64(32))
	X = 16873680
	y = 0
	aC = m.G0
	c = aC - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	r = Fn5126(m, X, y)
	a = m.M
	if r < y {
		h = y
		goto b
	}
	if r != 0 {
		goto p
	}
	h = 19619644
b:
	m.G0 = c + 16
	if h != 0 {
		goto q
	}
	z = 0
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		i = z
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		i = z
		goto a
	}
	Fn2323(m, d)
	a = m.M
	i = z
a:
	Fn2582(m, j)
	a = m.M
	C = i
f:
	m.G0 = f + 16
	return C
c:
	aH = 0
	A = *(*int32)(unsafe.Add(a, _consts[171]))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aI = base.B2i32(s == 1)
	if s == 1 {
		goto r
	}
	aa = s
s:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aa)
	if s == 1 {
		goto t
	}
	Fn5083(m, A)
	a = m.M
t:
	ab = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if ac == ab {
		ad = ab
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aK
u:
	if ad != 0 {
		C = aq
		goto f
	}
	ae = 0
	af = 0
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	if u == af {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175]))) = aM + -1
	Fn2386(m, u)
	a = m.M
	e = u
w:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3836)))
	aj = ai + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = e + -8
	*(*int32)(unsafe.Add(a, uint32(ak))) = B
	al = e + -4
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | aN&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ae
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ae
	am = ah + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = B
	an = e
x:
	C = an
	goto f
k:
	J = av
	goto l
n:
	K = 0
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	if p == K {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175]))) = ay + -1
	Fn2386(m, p)
	a = m.M
	b = p
z:
	if g != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
B:
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = b + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	V = b + -4
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aA&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	W = R + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	d = b
	goto d
g:
	d = Q
	goto d
y:
	L = Fn4588(m, 19608672)
	a = m.M
	if L == 0 {
		Q = K
		goto g
	}
	b = L
	goto z
A:
	N = Fn2580(m, g, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = N
	if N != 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	az = Fn4493(m)
	a = m.M
	Q = az
	goto g
e:
	i = d
	goto a
q:
	aG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(aG+x))) = h
	ap = ao + -1
	if ap != 0 {
		q = q + 16
		x = x + 4
		ao = ap
		goto o
	}
	goto e
p:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	if r == 1 {
		aE = Fn5127(m, c+8, c+4)
		a = m.M
		h = aE
		goto b
	}
	aF = Fn5128(m, c+8, c+4, 0, r)
	a = m.M
	h = aF
	goto b
r:
	aa = aH
	goto s
C:
	an = af
	goto x
v:
	ag = Fn4588(m, 19608672)
	a = m.M
	if ag == 0 {
		goto C
	}
	e = ag
	goto w
}
func Fn5998(m *base.Module, l0 int32) {
	a := m.M
	var V, W, X, Y, Z, aa, s, n, c, t, ab, ac, ad, u, v, b int32
	var d, w, e, o, p, x, ae, af, ag, ah, y, ai, aj, z, ak, A int32
	var f, B, C, al, am, D, g, E, F, G, an, H, ao, ap, I, aq int32
	var J, h, K, L, ar, as, N, i, O, P, Q, at, j, q, k, au int32
	var R, S, av, r, l, aw, T int32
	var ax, U, ay int64
	_, _, _, _ = Z, ac, au, aw
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[176]))
	if W == V {
		goto f
	}
	if l0 != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn4467(m, X, 16931478)
	a = m.M
	U = -1
i:
	Y = *(*int32)(unsafe.Add(a, _consts[171]))
	Z = Fn5057(m, Y, -1, 0)
	a = m.M
	aa = 0
	s = *(*int32)(unsafe.Add(a, _consts[173]))
	if s == aa {
		goto j
	}
	n = s
k:
	c = *(*int32)(unsafe.Add(a, uint32(n+20)))
	t = c + 4
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	ac = Fn5057(m, ab, -1, 0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ad == 0 {
		goto g
	}
	u = c + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto g
	}
	b = v
	d = 0
l:
	w = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	if ay == U {
		goto m
	}
	j = b
c:
	if e != 0 {
		b = e
		d = j
		goto l
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(t)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	au = base.B2i32(k == 1)
	if k == 1 {
		goto n
	}
	R = k
o:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(R)
	if k == 1 {
		goto p
	}
	Fn5083(m, q)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S != 0 {
		n = S
		goto k
	}
j:
	av = 0
	r = *(*int32)(unsafe.Add(a, _consts[171]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aw = base.B2i32(l == 1)
	if l == 1 {
		goto q
	}
	T = l
r:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(T)
	if l == 1 {
		goto f
	}
	Fn5083(m, r)
	a = m.M
f:
	return
h:
	ax = *(*int64)(unsafe.Add(a, uint32(l0+3648)))
	U = ax
	goto i
m:
	o = b + 8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		j = b
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(x+-2) < 2 {
		goto s
	}
	if x == 1 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, _consts[45]))
	af = Fn9480(m, ae)
	a = m.M
	Fn5228(m, af, 1, 16841446, 16904986, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	H = an + 88
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	ap = Fn4383(m, p, 1)
	a = m.M
	if -1 < ap {
		goto a
	}
	I = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aq + 88
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if h == I {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
a:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	N = as + 88
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	if i == ar {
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
	Fn2323(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	Fn2578(m, b)
	a = m.M
	if d != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
v:
	Q = c + 16
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + -1
	j = d
	goto c
s:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ah + 88
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	aj = Fn4383(m, p, 1)
	a = m.M
	if -1 < aj {
		goto b
	}
	z = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ak + 88
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if f == z {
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
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	D = am + 88
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	if g == al {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	j = b
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e
	goto v
n:
	R = 0
	goto o
q:
	T = av
	goto r
}
func Fn6088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = Fn4626(m, 16781838, l2, 1, 3)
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
	if B != 19610276 {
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
	if L != 19610276 {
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
	W = Fn2344(m, h, ai, 2)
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
	Fn2323(m, h)
	a = m.M
i:
	if W < 1 {
		goto t
	}
	if 1029 < uint32(b+5) {
		goto u
	}
	j = b<<4 + 19674560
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
	F = Fn507(m, k, 0)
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
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, A, an, 16920040)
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
	Q = Fn507(m, l, 0)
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
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, K, as, 16920040)
	a = m.M
	s = ar
	goto h
p:
	V = T
	goto q
c:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aF, 16781097)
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
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	if o == az {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15]))) = aB + -1
	Fn2386(m, o)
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
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto A
	}
	aD = Fn4493(m)
	a = m.M
	j = 0
	goto b
y:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		aC = Fn4493(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = Z + 1
B:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	p = i
	goto z
A:
	ac = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	ad = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ad + 1
C:
	Fn2386(m, f)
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
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = Fn4625(m, l2, l3, g, l4, 19858128, r, r, g, g, e+4)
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
	n = 19619644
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
	x = 16893528
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = Fn4454(m, T, x, j)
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
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, Y, 16883995)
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
	x = 16899772
	goto j
e:
	f = n
	goto a
p:
	ad = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = Fn920(m, ad, e+8, -2147483646, 0)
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
	Fn2323(m, b)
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
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[177]))))
		b = Z*24 + 19690980
		goto b
	}
r:
	if c == 0 {
		b = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ab, 16905618)
		a = m.M
		b = aa
		goto b
	}
	d = Fn2589(m, c+17)
	a = m.M
	if d == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = C + 1
t:
	Fn2386(m, d)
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
	D = Fn4493(m)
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
	Fn2323(m, k)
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
func Fn6142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, e, f, n, A, g, o, p, q, r, B, C, s, t, D int32
	var E, h, i, j, c, k, F, u, v, G, w, x, l, H, y, I int32
	var J, K, d int32
	_, _ = E, K
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l1 != 0 {
		goto f
	}
	q = -1
	r = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if B != 32 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if C == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if s == 3 {
		goto h
	}
	if l1 != 0 {
		goto c
	}
	if s&-2 != 4 {
		goto c
	}
h:
	t = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	E = Fn4454(m, D, 16885485, t)
	a = m.M
	d = t
b:
	m.G0 = b + 16
	return d
d:
	c = 0
	k = Fn6144(m, l0, i, j, h, b+12, c)
	a = m.M
	if k < c {
		d = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if k <= F {
		goto i
	}
	u = k & 2147450880
	if 536838143 < uint32(u) {
		goto e
	}
	v = l0 + 16
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	w = u + 32768
	x = Fn2581(m, G, w<<2)
	a = m.M
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = x
i:
	l = 1
	H = Fn6144(m, l0, i, j, h, b+12, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = H
	y = l0 + 28
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = I + l
	d = l
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if f&32 == 0 {
		goto j
	}
	if f&64 != 0 {
		goto k
	}
	n = 28
l:
	g = l1 + n
m:
	o = int32(uint32(f)>>2) & 7
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if p != 0 {
		h = p
		i = o
		j = g
		goto d
	}
	q = o
	r = g
	goto g
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	g = A
	goto m
k:
	n = 20
	goto l
a:
	h = 0
	i = q
	j = r
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	goto a
e:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn1228(m, J)
	a = m.M
	d = c
	goto b
}
func Fn6160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, r, s, ab, i, k, t, u, l, v, w, c, d, x, y int32
	var z, A, B, C, D, ac, ad, f, j, E, F, ae, G, af, g, H int32
	var I, J, ag, n, b, K, o, L, e, N, O, P, Q, R, S, T int32
	var ah, p, U, ai, V, W, X, Y, aj, q, Z, ak int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(l1 < h) {
		aa = *(*int32)(unsafe.Add(a, _consts[178]))
		Fn4467(m, aa, 16906358)
		a = m.M
		return -1
	}
	r = h >> 1
	if r <= l1 {
		g = l1
		goto f
	}
	s = l0 + 12
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	i = ab
	k = l1
g:
	t = 1
	u = k << (uint(t) % 32)
	l = u | t
	v = u + 2
	if h <= v {
		f = l
		j = i
		goto h
	}
	w = 2
	c = *(*int32)(unsafe.Add(a, uint32(i+v<<(uint(w)%32))))
	d = *(*int32)(unsafe.Add(a, uint32(i+l<<(uint(w)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
j:
	z = Fn2344(m, d, c, 0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	if z < 0 {
		Z = -1
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != ac {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	f = z ^ 1 + l
	j = ad
h:
	E = 2
	F = j + f<<(uint(E)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	G = j + k<<(uint(E)%32)
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	if f < r {
		i = j
		k = f
		goto g
	}
	g = f
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g < H {
		goto m
	}
	X = 16906358
	Y = 19583584
n:
	aj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn4467(m, aj, X)
	a = m.M
o:
	q = -1
c:
	Z = q
k:
	return Z
l:
	ak = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn4467(m, ak, 16857018)
	a = m.M
	return -1
m:
	if !(l1 < g) {
		q = 0
		goto c
	}
	I = l0 + 12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = *(*int32)(unsafe.Add(a, uint32(J+g<<2)))
	n = g
	b = ag
	K = J
p:
	o = (n + -1) >> 1
	L = o << 2
	e = *(*int32)(unsafe.Add(a, uint32(K+L)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
q:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
r:
	P = Fn2344(m, b, e, 0)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if P < 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if H == ah {
		goto s
	}
	X = 16857018
	Y = 19583328
	goto n
t:
	q = 0
	goto c
s:
	if P == 0 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	U = p + L
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	V = p + n<<2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	*(*int32)(unsafe.Add(a, uint32(V))) = ai
	if l1 < o {
		n = o
		b = W
		K = p
		goto p
	}
u:
	goto t
}
func Fn6169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, r, s, ab, i, k, t, u, l, v, w, c, d, x, y int32
	var z, A, B, C, D, ac, ad, f, j, E, F, ae, G, af, g, H int32
	var I, J, ag, n, b, K, o, L, e, N, O, P, Q, R, S, T int32
	var ah, p, U, ai, V, W, X, Y, aj, q, Z, ak int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(l1 < h) {
		aa = *(*int32)(unsafe.Add(a, _consts[178]))
		Fn4467(m, aa, 16906358)
		a = m.M
		return -1
	}
	r = h >> 1
	if r <= l1 {
		g = l1
		goto f
	}
	s = l0 + 12
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	i = ab
	k = l1
g:
	t = 1
	u = k << (uint(t) % 32)
	l = u | t
	v = u + 2
	if h <= v {
		f = l
		j = i
		goto h
	}
	w = 2
	c = *(*int32)(unsafe.Add(a, uint32(i+l<<(uint(w)%32))))
	d = *(*int32)(unsafe.Add(a, uint32(i+v<<(uint(w)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
j:
	z = Fn2344(m, d, c, 0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	if z < 0 {
		Z = -1
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != ac {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	f = z ^ 1 + l
	j = ad
h:
	E = 2
	F = j + f<<(uint(E)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	G = j + k<<(uint(E)%32)
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	if f < r {
		i = j
		k = f
		goto g
	}
	g = f
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g < H {
		goto m
	}
	X = 16906358
	Y = 19583584
n:
	aj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn4467(m, aj, X)
	a = m.M
o:
	q = -1
c:
	Z = q
k:
	return Z
l:
	ak = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn4467(m, ak, 16857018)
	a = m.M
	return -1
m:
	if !(l1 < g) {
		q = 0
		goto c
	}
	I = l0 + 12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = *(*int32)(unsafe.Add(a, uint32(J+g<<2)))
	n = g
	b = ag
	K = J
p:
	o = (n + -1) >> 1
	L = o << 2
	e = *(*int32)(unsafe.Add(a, uint32(K+L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 1
r:
	P = Fn2344(m, e, b, 0)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if P < 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if H == ah {
		goto s
	}
	X = 16857018
	Y = 19583328
	goto n
t:
	q = 0
	goto c
s:
	if P == 0 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	U = p + L
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	V = p + n<<2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	*(*int32)(unsafe.Add(a, uint32(V))) = ai
	if l1 < o {
		n = o
		b = W
		K = p
		goto p
	}
u:
	goto t
}
func Fn6232(m *base.Module, l0 int32) int64 {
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
	aa = Fn889(m, g, d, o, o, o)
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
	Fn4472(m, 16960435, b, 0)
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
	ar = Fn9177(m, 19551284, j)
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
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if d == p {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	ad = Fn4459(m, g, D, 16854222, c+16)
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
	Fn2323(m, h)
	a = m.M
e:
	q = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if d == q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	ag = Fn4489(m, g, G, 16794399, c+48)
	a = m.M
	e = q
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ae = Fn4459(m, g, D, 16854176, c)
	a = m.M
	e = p
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	ah = Fn4489(m, g, G, 16794356, c+32)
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
	K = Fn1806(m, f, l+J, J, 19)
	a = m.M
	if K < 0 {
		s = I
		goto f
	}
	if uint32(K) < 9 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, al, 16801141)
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
	Fn2323(m, f)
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
	Fn4472(m, 16960435, P, 0)
	a = m.M
	m.G0 = u + t
	w = 0
	goto c
w:
	am = Fn5436(m, b+24, f, 0, 1000000000)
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
func Fn6259(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, Y, Z, k, p, d, l, q, r, aa, ab, s, t, c, u, ac int32
	var v, w, x, i, ad, y, z, A, B, C, ae, D, af, E, F, ag int32
	var G, h, e, H, n, I, J, ah, ai, K, L, b, N, aj, O, P int32
	var Q, R, j, ak, S, T, U, V, W, al, X, am, o int32
	var f int64
	_ = Z
	g = Fn2579(m, 128)
	a = m.M
	if g == 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[0]))
		Z = Fn1228(m, Y)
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
	c = Fn4589(m, t, (int32(uint32(l)>>14)&1+base.B2i32(l&24 != k))<<3)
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
	Fn2386(m, c)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if ac&4 == 0 {
		goto b
	}
	Fn2054(m, c, d)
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
	x = Fn2579(m, 32)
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
	Fn2318(m, c, 0, 16836435, 16938269, 1941, 16872583)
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
	b = Fn4589(m, L, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != H))<<3)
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
	Fn2386(m, b)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aj&4 == 0 {
		goto e
	}
	Fn2054(m, b, e)
	a = m.M
e:
	if b != 0 {
		goto m
	}
	Fn2582(m, g)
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
	Fn2323(m, h)
	a = m.M
	return 0
c:
	Fn2582(m, g)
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
	Fn2323(m, c)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn1228(m, ag)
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
	y = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = b
	goto a
o:
	S = *(*int32)(unsafe.Add(a, _consts[13]))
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
func Fn6260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, x, y, i, z, j, A, B, C, D, k, c, l, n, o, d int32
	var p, q, r, e, s, t, u, f, v, h, w, b int32
	g = l0 + 120
	x = Fn2340(m, l1, 19718636, g)
	a = m.M
	if x < 0 {
		goto a
	}
	y = Fn2340(m, l1, 19719636, l0+112)
	a = m.M
	if y < 0 {
		goto a
	}
	i = l0 + 108
	z = Fn2340(m, l1, 19719520, i)
	a = m.M
	if z < 0 {
		goto a
	}
	j = l0 + 116
	A = Fn2340(m, l1, 19719700, j)
	a = m.M
	if A < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C != 0 {
		b = 0
		goto b
	}
f:
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, D, 16817494)
	a = m.M
a:
	k = l0 + 108
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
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
	o = l0 + 112
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	r = l0 + 116
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	u = -1
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		b = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		b = u
		goto b
	}
	h = -1
	w = v + h
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		b = h
		goto b
	}
	Fn2323(m, f)
	a = m.M
	b = h
b:
	return b
}
func Fn6297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, u, c, j, h, k, d, v, w, l, e, x, y, g, z, n int32
	var o, A, p, B, C, q, b, r, D, E, F, f, G, H, s, t int32
	_, _ = y, G
	i = l1 + 88
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	j = l1 + 100
	h = u
c:
	if h <= c {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	d = c
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
	if v != 10 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = d + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	l = d - c
	e = Fn2581(m, w, l+2)
	a = m.M
	if e != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn1228(m, x)
	a = m.M
	return -1
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if B != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, C, 16927231)
	a = m.M
	return -1
a:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o < 0 {
		goto g
	}
	if o <= c {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, A, 16897631)
	a = m.M
	return -1
e:
	n = d + 1
	if n != h {
		d = n
		goto d
	}
	goto a
f:
	g = l + 1
	if g == 0 {
		goto j
	}
	base.MemoryCopy(m, e, k+c, g)
j:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return g
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	p = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	h = p
	goto c
h:
	q = -1
	b = Fn6311(m, l0, l1, q)
	a = m.M
	if b < 0 {
		t = q
		goto b
	}
	if b == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r+b+-1))))
	if D == 10 {
		goto l
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, E, 16927231)
	a = m.M
	return -1
b:
	return t
l:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b
	F = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	f = Fn2581(m, F, b+1)
	a = m.M
	if f != 0 {
		goto m
	}
	G = Fn4493(m)
	a = m.M
	s = -1
n:
	t = s
	goto b
m:
	if b == 0 {
		goto o
	}
	base.MemoryCopy(m, f, r, b)
o:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	s = b
	goto n
}
func Fn6307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, ad, ae, w, af, ag, f, g, ah, ai, x, c, y, z, A, B int32
	var C, n, D, aj, E, ak, o, al, h, i, am, an, e, ao, F, j int32
	var G, d, ap, H, p, q, I, b, J, r, aq, ar, as, K, L, at int32
	var s, N, O, t, P, au, Q, k, av, aw, R, S, T, U, u, V int32
	var l, W, ax, X, Y, Z, aa, ab, ay, v int32
	_, _, _ = ao, ap, aw
	ac = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(ac) <= uint32(l1) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = ad
h:
	V = l1 << 2
	l = *(*int32)(unsafe.Add(a, uint32(u+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < W {
		X = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = W + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = ax
i:
	*(*int32)(unsafe.Add(a, uint32(X+V))) = l2
	if l == 0 {
		goto j
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		v = Y
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		v = Y
		goto b
	}
	Fn2323(m, l)
	a = m.M
	return 0
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(l1) <= uint32(ae<<1) {
		goto k
	}
	w = l0 + 24
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if af != 0 {
		goto c
	}
	ag = 0
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	if g == ag {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))) = ai + -1
	Fn2386(m, g)
	a = m.M
	c = g
m:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	n = c + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	D = c + -4
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | aj&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = y
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = y
	E = z + 3824
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	o = c
n:
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	if o != 0 {
		goto c
	}
	return -1
k:
	t = l1 << 1
	if 536870911 < uint32(t) {
		goto o
	}
	P = l0 + 12
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = l1 << 3
	k = Fn2581(m, au, Q)
	a = m.M
	if k != 0 {
		goto p
	}
o:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = Fn1228(m, av)
	a = m.M
	return -1
c:
	if 1024 < uint32(l1) {
		goto q
	}
	b = l1<<4 + 19674560
a:
	if b != 0 {
		goto r
	}
	return -1
l:
	x = Fn4588(m, 19611248)
	a = m.M
	if x != 0 {
		c = x
		goto m
	}
	Fn1928(m, 19614452)
	a = m.M
	o = 0
	goto n
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	r = *(*int32)(unsafe.Add(a, uint32(J+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if aq&32 != 0 {
		goto s
	}
	if r == 19614240 {
		goto t
	}
	ar = Fn2866(m, r, 19614240)
	a = m.M
	if ar == 0 {
		goto u
	}
t:
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, as, 16789825)
	a = m.M
	s = -1
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	return s >> 31
q:
	if 1073741823 < uint32(l1) {
		goto v
	}
	al = 0
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	if i == al {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = an + -1
	Fn2386(m, i)
	a = m.M
	j = i
x:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = l1
	G = 8
	*(*int32)(unsafe.Add(a, uint32(j+G))) = G
	b = j
	goto a
v:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto y
	}
	ap = Fn4493(m)
	a = m.M
	b = 0
	goto a
w:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		ao = Fn4493(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	F = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = F + 1
z:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = H + 1
A:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	p = l1
	q = d + 12
B:
	*(*int32)(unsafe.Add(a, uint32(q))) = p & 1073741823
	I = int32(uint32(p) >> 30)
	if I != 0 {
		p = I
		q = q + 4
		goto B
	}
	b = d
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
C:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	at = Fn1946(m, J, b, l2)
	a = m.M
	s = at
	goto d
u:
	Fn4503(m, 16937485, 2799)
	a = m.M
	s = -1
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	R = l0 + 16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(t) <= uint32(S) {
		goto f
	}
	T = S << 2
	U = Q - T
	if U == 0 {
		goto f
	}
	base.MemoryFill(m, k+T, int32(0), U)
f:
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	u = k
	goto h
b:
	return v
j:
	ab = l0 + 20
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
	v = 0
	goto b
}
func Fn6315(m *base.Module, l0 int32) int32 {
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
	v = Fn2882(m, o, 19862524, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+64))) = v
	d = -1
	if v == 0 {
		c = d
		goto a
	}
	p = 0
	w = Fn2882(m, p, 19862544, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+68))) = w
	if w == 0 {
		c = d
		goto a
	}
	q = 0
	x = Fn2882(m, q, 19862564, q, l0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+72))) = x
	if x == 0 {
		c = d
		goto a
	}
	r = 0
	y = Fn2882(m, r, 19862584, r, l0, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+56))) = y
	if y == 0 {
		c = d
		goto a
	}
	s = 0
	z = Fn2882(m, s, 19862604, s, l0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+60))) = z
	if z == 0 {
		c = d
		goto a
	}
	h = 19631904
	V = Fn2836(m, h)
	a = m.M
	if V != 0 {
		goto e
	}
	W = Fn2928(m, h)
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
	Z = Fn2836(m, i)
	a = m.M
	if Z != 0 {
		goto f
	}
	aa = Fn2928(m, i)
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
	ad = Fn2836(m, j)
	a = m.M
	if ad != 0 {
		goto g
	}
	ae = Fn2928(m, j)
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
	u = Fn4508(m, 16839347, t, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u == t {
		c = d
		goto a
	}
	D = 0
	E = Fn4508(m, 16839133, u, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = E
	if E == D {
		c = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	F = 0
	G = Fn4508(m, 16839109, ah, F)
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
	if I == 19619052 {
		goto h
	}
	aj = Fn2866(m, I, 19619052)
	a = m.M
	if aj != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ak, 16899825)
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
	if O == 19619052 {
		goto i
	}
	as = Fn2866(m, O, 19619052)
	a = m.M
	if as != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, at, 16899825)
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
	if S == 19619052 {
		goto j
	}
	aB = Fn2866(m, S, 19619052)
	a = m.M
	if aB != 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aC, 16899825)
	a = m.M
	g = -1
d:
	m.G0 = n + 16
	if g < 0 {
		c = d
		goto a
	}
	aJ = Fn6316(m, b)
	a = m.M
	c = aJ
a:
	return c
e:
	X = Fn2857(m, h)
	a = m.M
	Y = Fn5134(m, l0, X, h)
	a = m.M
	A = Y
	goto k
f:
	ab = Fn2857(m, i)
	a = m.M
	ac = Fn5134(m, l0, ab, i)
	a = m.M
	B = ac
	goto l
g:
	af = Fn2857(m, j)
	a = m.M
	ag = Fn5134(m, l0, af, j)
	a = m.M
	C = ag
	goto m
h:
	if H != 0 {
		goto n
	}
	J = -1
	al = Fn4469(m)
	a = m.M
	if al != 0 {
		e = J
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, am, 16965334)
	a = m.M
	e = J
	goto b
n:
	K = Fn2277(m, l0)
	a = m.M
	if K == 0 {
		an = *(*int32)(unsafe.Add(a, _consts[12]))
		ao = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = ao
		ap = Fn4454(m, an, 16940840, k)
		a = m.M
		e = -1
		goto b
	}
	aq = Fn2031(m, K, 16839355, H)
	a = m.M
	e = aq
	goto b
i:
	if N != 0 {
		goto o
	}
	P = -1
	au = Fn4469(m)
	a = m.M
	if au != 0 {
		f = P
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, av, 16965334)
	a = m.M
	f = P
	goto c
o:
	Q = Fn2277(m, l0)
	a = m.M
	if Q == 0 {
		aw = *(*int32)(unsafe.Add(a, _consts[12]))
		ax = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = ax
		ay = Fn4454(m, aw, 16940840, l)
		a = m.M
		f = -1
		goto c
	}
	az = Fn2031(m, Q, 16839141, N)
	a = m.M
	f = az
	goto c
j:
	if R != 0 {
		goto p
	}
	T = -1
	aD = Fn4469(m)
	a = m.M
	if aD != 0 {
		g = T
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aE, 16965334)
	a = m.M
	g = T
	goto d
p:
	U = Fn2277(m, l0)
	a = m.M
	if U == 0 {
		aF = *(*int32)(unsafe.Add(a, _consts[12]))
		aG = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(n))) = aG
		aH = Fn4454(m, aF, 16940840, n)
		a = m.M
		g = -1
		goto d
	}
	aI = Fn2031(m, U, 16839117, R)
	a = m.M
	g = aI
	goto d
}
func Fn6335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var d, c, D, x, e, f, y, E, z, A, B, C, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto b
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if i == 0 {
		goto c
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k == 0 {
		goto d
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n == 0 {
		goto e
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if p == 0 {
		goto f
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if r == 0 {
		goto g
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if t == 0 {
		goto h
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if v == 0 {
		goto i
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
i:
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == d {
		b = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if D == 0 {
		b = d
		goto a
	}
	x = 0
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if e+-1 < x {
		b = x
		goto a
	}
	f = e<<3 + -8
	y = e
j:
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	z = *(*int32)(unsafe.Add(a, uint32(E+f)))
	if z == 0 {
		goto k
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
k:
	B = 0
	C = y + -1
	if B < C {
		f = f + -8
		y = C
		goto j
	}
	b = B
a:
	return b
}
func Fn6337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = Fn4625(m, l2, l3, f, l4, 19863192, r, r, f, f, e+12)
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
	Y = Fn4454(m, V, 17021257, e)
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
		ab = *(*int32)(unsafe.Add(a, _consts[76]))
		Fn4467(m, ab, 16927390)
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
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ae, 16883995)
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
	Fn2323(m, k)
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
	aj = Fn6255(m, u, l0, ac)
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
	aq = Fn817(m, g+12, ap)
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
	i = Fn903(m, ar, h)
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
	Fn2323(m, h)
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
	Fn2323(m, i)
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
	j = 19619644
	goto a
l:
	if c == 0 {
		d = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ag, 16905618)
		a = m.M
		d = af
		goto b
	}
	b = Fn2589(m, c+17)
	a = m.M
	if b == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19575216
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = y + 1
s:
	Fn2386(m, b)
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
	z = Fn4493(m)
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
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn4626(m, 16872673, l2, r, r)
	a = m.M
	if D == 0 {
		f = j
		goto a
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = Fn6392(m, E, F, b+60)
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
	Fn2323(m, d)
	a = m.M
	f = e
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == 0 {
		goto i
	}
	Fn519(m, b+16)
	a = m.M
i:
	m.G0 = b + 64
	return f
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = Fn524(m, I, b+16, 0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J != 0 {
		p = c
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = 19864640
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
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = Fn4454(m, S, 16899538, i)
	a = m.M
	o = R
d:
	m.G0 = i + 16
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[76]))
		Fn4467(m, W, 16923935)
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
		Z = Fn4454(m, Y, 16816918, b)
		a = m.M
		d = c
		e = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = Fn6400(m, c, aa, y)
	a = m.M
	d = c
	e = ab
	goto b
}
func Fn6401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, V, b, W, y, z, k, A, l, X, Y, Z, B, aa, ab, ac int32
	var d, ad, ae, af, n, ag, C, D, E, F, ah, s, t, G, ai, o int32
	var H, I, aj, J, p, K, L, N, ak, O, al, P, e, f, am, c int32
	var an, ao, ap, aq, ar, q, Q, as, at, u, au, av, v, R, g, r int32
	var w, aw, ax, ay, az, aA, aB, h, aC, i, S, T, U, aD int32
	var j int64
	_, _, _ = av, ax, aB
	x = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	if l3 == x {
		y = x
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	y = W
j:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	if l3 != 0 {
		goto e
	}
	if l1 == 0 {
		goto e
	}
	if l2&-2 == 2 {
		l = l1
		goto k
	}
e:
	k = 0
	A = Fn4625(m, l1, l2, k, l3, 19864904, 2, 3, k, k, b+52)
	a = m.M
	if A == k {
		goto a
	}
	l = A
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = Fn6392(m, X, Y, b+48)
	a = m.M
	if Z == 0 {
		goto a
	}
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ab = Fn524(m, aa, b, B)
	a = m.M
	if ab != 0 {
		goto a
	}
	if y+l2 == 2 {
		e = B
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = Fn509(m, ac)
	a = m.M
	if d == 0 {
		goto l
	}
	if d != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
	a = m.M
g:
	J = -1
n:
	p = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if p != -1 {
		e = p
		goto f
	}
l:
	N = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if O == N {
		P = N
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = al
o:
	if P != 0 {
		goto a
	}
	e = -1
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	am = m.G0
	c = am - 48
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ao = Fn2907(m, an, 19864640)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ap != 0 {
		goto p
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn4467(m, ar, 16923935)
	a = m.M
	h = aq
b:
	m.G0 = c + 48
	i = f
	S = h
q:
	if i == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD == 0 {
		goto r
	}
	Fn519(m, b)
	a = m.M
r:
	m.G0 = b + 64
	return S
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = aC
	S = 0
	goto q
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&1 == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, af, 16928100)
		a = m.M
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(n)) {
		ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
		p = ag * (1 - n&3)
		goto h
	}
	C = 3
	D = int32(uint32(n) >> (uint(C) % 32))
	E = n & C
	F = D<<2 + d
	ah = *(*int32)(unsafe.Add(a, uint32(F+8)))
	s = ah
	t = F + 4
	G = D + -1
s:
	if 3 < uint32(s) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	o = ai | s<<30
	H = G + -1
	if 0 < H {
		s = o
		t = t + -4
		G = H
		goto s
	}
	if o < 0 {
		goto t
	}
	p = o * (1 - E)
	goto h
d:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aj, 16800745)
	a = m.M
	goto g
t:
	if uint32(E) < 2 {
		goto d
	}
	I = -2147483648
	if o == I {
		J = I
		goto n
	}
	goto d
p:
	q = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if e < 0 {
		goto u
	}
	Q = 8
	as = *(*int32)(unsafe.Add(a, uint32(f+Q)))
	at = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	g = e
	r = as
	w = at
v:
	if r <= w-g {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r + g
	ax = Fn4454(m, aw, 17014273, c+32)
	a = m.M
	h = 0
	goto b
x:
	aA = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aB = Fn4454(m, aA, 16846893, c+16)
	a = m.M
	h = 0
	goto b
u:
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(u+e < 1) {
		au = *(*int32)(unsafe.Add(a, uint32(q+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = u
		av = Fn4454(m, au, 16914691, c)
		a = m.M
		h = 0
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = v + e
	if R <= -1 {
		goto x
	}
	g = R
	r = u
	w = v
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = Fn6400(m, f, ay+g, q)
	a = m.M
	h = az
	goto b
}
func Fn6584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, g, u, Z, o, aa, v, ab, w, ac, x, y, d, ad, ae, z int32
	var af, ag, A, B, b, h, ah, C, D, E, F, G, ai, p, q, H int32
	var aj, i, I, J, j, K, L, k, r, ak, N, al, O, am, P, Q int32
	var R, an, ao, ap, aq, ar, l, s, as, at, n, au, S, e, T, c int32
	var av, U, f, V, W float64
	var t, X int64
	_ = an
	Y = m.G0
	g = Y - 16
	m.G0 = g
	if l2 == 2 {
		goto e
	}
	u = 2
	Z = Fn4626(m, 16848585, l2, u, u)
	a = m.M
	if Z != 0 {
		goto e
	}
	c = 0
a:
	m.G0 = g + 16
	return c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aa != 19603868 {
		goto j
	}
	av = *(*float64)(unsafe.Add(a, uint32(o+8)))
	f = av
f:
	y = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	ad = *(*int32)(unsafe.Add(a, uint32(d+y)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&1 == 0 {
		goto k
	}
	z = g + 12
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	if d != 0 {
		goto l
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	k = -1
g:
	if k != -1 {
		goto m
	}
	r = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if N == r {
		O = r
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = al
n:
	if O != 0 {
		c = r
		goto a
	}
m:
	t = base.I64_reinterpret_f64(f) & 9223372036854775807
	X = 9218868437227405312
	if base.B2i32(t == 0)|base.B2i32(t == X)|base.B2i32(X < t) == 0 {
		goto o
	}
	am = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = am
	W = f
p:
	ar = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	if s == ar {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25]))) = at + -1
	e = s
h:
	Fn2386(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = W
	T = e
r:
	c = T
	goto a
j:
	U = Fn1450(m, o)
	a = m.M
	if base.F64_ne(U, float64(-1)) != 0 {
		f = U
		goto f
	}
	v = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if w == v {
		x = v
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = ac
s:
	if x == 0 {
		f = float64(-1)
		goto f
	}
	c = 0
	goto a
k:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aq, 16989624)
	a = m.M
	c = ap
	goto a
l:
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+84)))
	A = ag & 16777216
	if A != 0 {
		b = d
		goto i
	}
	B = Fn509(m, d)
	a = m.M
	if B != 0 {
		b = B
		goto i
	}
	k = -1
	goto g
i:
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(h) {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = ah * (1 - h&3)
b:
	if A != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	k = j
	goto g
t:
	C = 3
	D = int32(uint32(h) >> (uint(C) % 32))
	E = h & C
	F = 1 - E
	G = D<<2 + b
	ai = *(*int32)(unsafe.Add(a, uint32(G+8)))
	p = ai
	q = G + 4
	H = D + -1
u:
	if 4 <= uint32(p) {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	i = aj | p<<30
	I = H + -1
	if 0 < I {
		p = i
		q = q + -4
		H = I
		goto u
	}
	if i < 0 {
		goto v
	}
	j = i * F
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(z))) = F
	j = -1
	goto b
v:
	if uint32(E) < 2 {
		goto d
	}
	J = -2147483648
	if i == J {
		j = J
		goto b
	}
	goto d
o:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q != 0 {
		goto w
	}
	R = k
x:
	V = Fn9450(m, f, R)
	a = m.M
	if base.F64_ne(base.F64_abs(V), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		W = V
		goto p
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = 68
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ao, 16838435)
	a = m.M
	c = P
	goto a
w:
	R = Q>>31 ^ 2147483647
	goto x
q:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		au = Fn4493(m)
		a = m.M
		T = au
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19603868
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < S {
		e = n
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = S + 1
	e = n
	goto h
}
func Fn6748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, n, h, s, t, u, T, c, U, V, W, j, X, v, w, x int32
	var y, Y, o, p, z, Z, k, A, B, aa, C, d, D, E, F, ab int32
	var G, ac, H, ad, ae, af, ag, ah, f, q, ai, aj, I, J, b, r int32
	var K, ak, L, N, O, l, al, P, Q, i, g, am, R, an, ao, e int32
	_, _, _ = ak, al, am
	S = m.G0
	n = S - 16
	m.G0 = n
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		u = l1
		goto l
	}
c:
	h = 0
	s = 1
	t = Fn4625(m, l1, l2, h, l3, 19874088, s, s, h, h, n+12)
	a = m.M
	if t == h {
		e = h
		goto a
	}
	u = t
l:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	c = Fn509(m, T)
	a = m.M
	if c == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	C = -1
o:
	d = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	if d != -1 {
		goto p
	}
m:
	F = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if G == F {
		H = F
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ac
q:
	if H == 0 {
		goto g
	}
	e = 0
a:
	m.G0 = n + 16
	return e
r:
	if uint32(d) < 536870912 {
		goto s
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ag, 16905591)
	a = m.M
	e = af
	goto a
g:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ae, 16884995)
	a = m.M
	e = ad
	goto a
p:
	if -1 < d {
		goto r
	}
	goto g
n:
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&1 == 0 {
		W = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, W, 16928100)
		a = m.M
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(j)) {
		X = *(*int32)(unsafe.Add(a, uint32(c+12)))
		d = X * (1 - j&3)
		goto e
	}
	v = 3
	w = int32(uint32(j) >> (uint(v) % 32))
	x = j & v
	y = w<<2 + c
	Y = *(*int32)(unsafe.Add(a, uint32(y+8)))
	o = Y
	p = y + 4
	z = w + -1
t:
	if 3 < uint32(o) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	k = Z | o<<30
	A = z + -1
	if 0 < A {
		o = k
		p = p + -4
		z = A
		goto t
	}
	if k < 0 {
		goto u
	}
	d = k * (1 - x)
	goto e
b:
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aa, 16800745)
	a = m.M
	goto d
u:
	if uint32(x) < 2 {
		goto b
	}
	B = -2147483648
	if k == B {
		C = B
		goto o
	}
	goto b
s:
	if d == 0 {
		ah = *(*int32)(unsafe.Add(a, _consts[179]))
		e = ah
		goto a
	}
	f = Fn774(m, d, 0)
	a = m.M
	if f == 0 {
		e = 0
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if q == 0 {
		I = f
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if ai == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q+20)))
	J = aj
w:
	b = l0 + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r != 0 {
		goto x
	}
	K = 1
y:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
	if r != 0 {
		ak = Fn5057(m, b, -1, 1)
		a = m.M
	}
	L = 12
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O&254 == L {
		goto z
	}
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	al = base.B2i32(l == 1)
	if l == 1 {
		goto A
	}
	P = l
B:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	if l == 1 {
		goto j
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q&1 == 0 {
		goto k
	}
	i = Q
C:
	if i&2 == 0 {
		goto D
	}
	Fn5157(m, b, 1905, b)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(f+260)))
	ao = Fn776(m, f, an)
	a = m.M
	e = ao
	goto a
h:
	J = I
	goto w
v:
	I = q + 16
	goto h
x:
	K = r
	goto y
z:
	if d == 0 {
		goto i
	}
	Fn8804(m, O, N, J, d)
	a = m.M
	goto i
A:
	P = 0
	goto B
k:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto k
D:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	am = base.B2i32(g == i&255)
	if g == i&255 {
		goto F
	}
	R = g
G:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if g == i&255 {
		goto j
	}
	if g&1 != 0 {
		i = g
		goto C
	}
	goto E
F:
	R = 0
	goto G
}
func Fn6749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, p, h, A, B, C, aj, d, ak, al, am, l, an, D, E, F int32
	var G, ao, q, r, H, ap, n, I, J, aq, K, b, L, N, s, ar int32
	var O, as, P, at, au, av, aw, ax, i, ay, az, c, t, Q, aA, R int32
	var S, T, o, aB, U, V, j, f, aC, W, aD, k, X, Y, aE, u int32
	var v, g, aF, aG, Z, aa, w, aH, ab, aI, ac, aJ, ad, aK, ae, aL int32
	var aM, aN, af, x, ag, y, aO, aP, ah, aQ, aR, aS, z, e int32
	_, _, _, _, _ = aA, aB, aC, aF, aO
	ai = m.G0
	p = ai - 16
	m.G0 = p
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		C = l1
		goto m
	}
c:
	h = 0
	A = 1
	B = Fn4625(m, l1, l2, h, l3, 19874160, A, A, h, h, p+12)
	a = m.M
	if B == h {
		e = h
		goto a
	}
	C = B
m:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	d = Fn509(m, aj)
	a = m.M
	if d == 0 {
		goto n
	}
	if d != 0 {
		goto o
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	K = -1
p:
	b = K
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	if b != -1 {
		goto q
	}
n:
	s = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if O == s {
		P = s
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = as
r:
	if P == 0 {
		goto g
	}
	e = s
a:
	m.G0 = p + 16
	return e
s:
	if uint32(b) < 536870912 {
		goto t
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aw, 16905591)
	a = m.M
	e = av
	goto a
g:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, au, 16884995)
	a = m.M
	e = at
	goto a
q:
	if -1 < b {
		goto s
	}
	goto g
o:
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&1 == 0 {
		am = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, am, 16928100)
		a = m.M
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(l)) {
		an = *(*int32)(unsafe.Add(a, uint32(d+12)))
		b = an * (1 - l&3)
		goto e
	}
	D = 3
	E = int32(uint32(l) >> (uint(D) % 32))
	F = l & D
	G = E<<2 + d
	ao = *(*int32)(unsafe.Add(a, uint32(G+8)))
	q = ao
	r = G + 4
	H = E + -1
u:
	if 3 < uint32(q) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	n = ap | q<<30
	I = H + -1
	if 0 < I {
		q = n
		r = r + -4
		H = I
		goto u
	}
	if n < 0 {
		goto v
	}
	b = n * (1 - F)
	goto e
b:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aq, 16800745)
	a = m.M
	goto d
v:
	if uint32(F) < 2 {
		goto b
	}
	J = -2147483648
	if n == J {
		K = J
		goto p
	}
	goto b
t:
	if b == 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[180]))
		e = ax
		goto a
	}
	i = Fn2579(m, b)
	a = m.M
	if i == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		az = Fn1228(m, ay)
		a = m.M
		e = az
		goto a
	}
	c = l0 + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t != 0 {
		goto w
	}
	Q = 1
x:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Q)
	if t != 0 {
		aA = Fn5057(m, c, -1, 1)
		a = m.M
	}
	R = 12
	S = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T&254 == R {
		goto y
	}
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aB = base.B2i32(o == 1)
	if o == 1 {
		goto z
	}
	U = o
A:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(U)
	if o == 1 {
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V&1 == 0 {
		goto j
	}
	j = V
B:
	if j&2 == 0 {
		goto C
	}
	Fn5157(m, c, 1905, c)
	a = m.M
i:
	if b < 1073741823 {
		goto D
	}
	aD = Fn4493(m)
	a = m.M
	z = aD
k:
	Fn2582(m, i)
	a = m.M
	e = z
	goto a
w:
	Q = t
	goto x
y:
	if b == 0 {
		goto h
	}
	Fn8804(m, T, S, i, b)
	a = m.M
	goto h
z:
	U = 0
	goto A
j:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto j
C:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aC = base.B2i32(f == j&255)
	if f == j&255 {
		goto F
	}
	W = f
G:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(W)
	if f == j&255 {
		goto i
	}
	if f&1 != 0 {
		j = f
		goto B
	}
	goto E
F:
	W = 0
	goto G
D:
	k = Fn3297(m, b<<1, 127)
	a = m.M
	if k == 0 {
		z = 0
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if X&32 == 0 {
		goto H
	}
	if X&64 != 0 {
		goto I
	}
	Y = 28
J:
	u = k + Y
K:
	if b < 1 {
		goto l
	}
	if b != 1 {
		goto L
	}
	ag = 0
	y = u
M:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[181]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i+ag))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(ah)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, _consts[181]))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+ah&15))))
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(aS)
l:
	z = k
	goto k
H:
	aE = *(*int32)(unsafe.Add(a, uint32(k+28)))
	u = aE
	goto K
I:
	Y = 20
	goto J
L:
	v = 0
	g = u
N:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[181]))
	Z = i + v
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	w = 4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(aa)>>(uint(w)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aH)
	ab = 1
	aI = *(*int32)(unsafe.Add(a, _consts[181]))
	ac = 15
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+aa&ac))))
	*(*uint8)(unsafe.Add(a, uint32(g+ab))) = uint8(aJ)
	ad = 2
	aK = *(*int32)(unsafe.Add(a, _consts[181]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(Z+ab))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(ae)>>(uint(w)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(g+ad))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[181]))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+ae&ac))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(aN)
	af = g + w
	x = v + ad
	if b&2147483646 != x {
		v = x
		g = af
		goto N
	}
	if b&1 == 0 {
		goto l
	}
	ag = x
	y = af
	goto M
}
func Fn6807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, G, 16803316)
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
		J = Fn5057(m, c, -1, 1)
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
	Fn2323(m, f)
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
	l = Fn8864(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+y))) = l
	if l == 0 {
		N = *(*int32)(unsafe.Add(a, _consts[0]))
		O = Fn1228(m, N)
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
	Fn5157(m, c, 1905, c)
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
	Fn5245(m, 16871547, 16930547)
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
	Fn2323(m, b)
	a = m.M
	h = n
	goto a
}
func Fn6939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, Z, b, aa, t, u, v, k, w, d, e, ab, ac, x, c, y int32
	var z, A, ad, B, C, D, E, F, l, G, ae, H, af, n, o, I int32
	var J, p, K, L, N, O, P, Q, R, ag, f, ah, q, ai, S, T int32
	var r, U, V, aj, s, ak, W, al, am, an, ao, g, X, ap, aq, ar int32
	var Y, h int32
	var i int64
	_, _ = ao, aq
	j = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, l0, j)
	a = m.M
	if b == j {
		h = j
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aa
	t = *(*int32)(unsafe.Add(a, _consts[182]))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = t + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 19619644
	u = *(*int32)(unsafe.Add(a, _consts[182]))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = u + 1
j:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = v
	*(*int64)(unsafe.Add(a, uint32(b+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 19619644
	k = 20
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	if e == w {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175]))) = ac + -1
	Fn2386(m, e)
	a = m.M
	c = e
l:
	y = Fn2580(m, k, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = y
	if y != 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	ad = Fn4493(m)
	a = m.M
	B = ad
n:
	n = B
o:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	if n != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b+16)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
d:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		h = N
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		h = N
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return h
m:
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	G = c + -4
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | ae&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = k
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	H = C + 3824
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	n = c
	goto o
k:
	x = Fn4588(m, 19608672)
	a = m.M
	if x == 0 {
		B = w
		goto n
	}
	c = x
	goto l
p:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b+48))) = i
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Q
	*(*int64)(unsafe.Add(a, uint32(b+56))) = i
	*(*int64)(unsafe.Add(a, uint32(b+64))) = i
	*(*int64)(unsafe.Add(a, uint32(b+70))) = i
	R = 19879096
	ag = m.G0
	f = ag - 16
	m.G0 = f
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if ah&2 == Q {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if q == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if ai == R {
		g = q
		goto f
	}
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	T = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if T < 2 {
		goto e
	}
	r = S + 20
	U = T + -1
r:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(V+85))))
	if aj&2 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(V+448)))
	if s == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if ak == R {
		g = s
		goto f
	}
g:
	W = U + -1
	if W != 0 {
		r = r + 4
		U = W
		goto r
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = Fn4454(m, an, 16899538, f)
	a = m.M
	g = am
f:
	m.G0 = f + 16
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if X == 19619052 {
		goto h
	}
	ap = Fn2866(m, X, 19619052)
	a = m.M
	if ap != 0 {
		goto h
	}
	aq = Fn4492(m)
	a = m.M
	Y = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Y
	h = b
	goto a
h:
	ar = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Y = ar
	goto s
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, f, g, w, x, y, b, z, d, o, h, p, i, q, A, r int32
	var e, B, C, s, j, k, D, t, E, u, v, F, l, G, c int32
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= n {
		goto c
	}
	f = l7
	g = n
f:
	switch l2 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3+g<<2)))
	b = y
d:
	if 127 < uint32(b) {
		goto i
	}
	if 1 <= f {
		goto j
	}
	return -1
a:
	return c
c:
	c = 0
	goto a
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l3+g<<1))))
	b = x
	goto d
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g))))
	b = w
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = F + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	G = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = G + v
	if l < l5 {
		f = f + u
		g = l
		goto f
	}
	goto c
i:
	d = 1
	if 65535 < uint32(b) {
		c = d
		goto a
	}
	if 2 <= f {
		goto k
	}
	return -1
j:
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(b)
	u = -1
	v = 1
	goto e
k:
	o = 161
	switch b + -8212 {
	case 0:
		j = 170
		k = o
		goto b
	case 1:
		goto l
	default:
	}
	if b == 183 {
		goto m
	}
	if b == 12539 {
		c = d
		goto a
	}
	h = int32(uint32(b)>>5) & 134217720
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	if p == 0 {
		c = d
		goto a
	}
	i = b & 255
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[184]))))
	if uint32(i) < uint32(q) {
		c = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[185]))))
	if uint32(A) < uint32(i) {
		c = d
		goto a
	}
	r = 1
	e = int32(*(*int16)(unsafe.Add(a, uint32(p+(i-q)<<(uint(r)%32)))))
	if e == -1 {
		c = r
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l6)))
	C = int32(uint32(e)>>8) | 128
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	if e < 0 {
		goto n
	}
	s = e | -128
o:
	t = s
p:
	E = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(E+1))) = uint8(t)
	u = -2
	v = 2
	goto e
b:
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(k)
	t = j
	goto p
m:
	j = 164
	k = o
	goto b
l:
	j = 68
	k = 168
	goto b
n:
	s = e
	goto o
}
func Fn7205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, a6, c, a7, a8, a9, d, ba, bb, bc, H, bd, I, b, be, bf int32
	var bg, e, bh, bi, bj, J, bk, bl, bm, q, v, K, bn, L, N, O int32
	var P, Q, R, S, f, T, U, bo, V, w, W, bp, X, Y, bq, br int32
	var bs, bt, g, bu, Z, bv, bw, r, x, aa, bx, ab, ac, ad, ae, af int32
	var ag, ah, h, ai, aj, by, ak, y, al, bz, am, an, bA, bB, bC, bD int32
	var i, bE, bF, z, bG, bH, s, A, ao, bI, ap, aq, ar, as, at, au int32
	var av, j, aw, ax, bJ, ay, B, az, bK, aA, aB, bL, bM, bN, bO, k int32
	var bP, bQ, aC, bR, bS, t, C, aD, bT, aE, aF, aG, aH, aI, aJ, aK int32
	var l, aL, aM, bU, aN, D, aO, bV, aP, aQ, bW, bX, bY, bZ, n, b0 int32
	var b1, aR, b2, b3, u, E, aS, b4, aT, aU, aV, aW, aX, aY, aZ, o int32
	var a0, a1, b5, a2, F, a3, b6, a4, a5, b7, b8, b9, ca, p, cb, cc int32
	var cd int32
	_, _, _, _, _, _, _ = bd, bk, bt, bD, bO, bZ, ca
	if l2 == 2 {
		goto f
	}
	G = 2
	a6 = Fn4626(m, 16883931, l2, G, G)
	a = m.M
	if a6 == 0 {
		return 0
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&16 != 0 {
		goto g
	}
	a9 = m.G0
	d = a9 - 16
	m.G0 = d
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	if c != 19619644 {
		goto h
	}
	H = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16883931
	bd = Fn4454(m, ba, 16823403, d)
	a = m.M
	m.G0 = d + 16
	return 0
g:
	I = 4
	b = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	be = *(*int32)(unsafe.Add(a, uint32(b+I)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if bf&16 != 0 {
		goto j
	}
	bg = m.G0
	e = bg - 16
	m.G0 = e
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	if b != 19619644 {
		goto k
	}
	J = 16896318
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(e))) = 16883931
	bk = Fn4454(m, bh, 16823403, e)
	a = m.M
	m.G0 = e + 16
	return 0
h:
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	H = bc
	goto i
j:
	bl = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bl != 0 {
		goto m
	}
	bm = m.G0
	q = bm - 16
	m.G0 = q
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if v != 19646544 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
	g = b
a:
	m.G0 = q + 16
	return g
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	J = bj
	goto l
m:
	bu = Fn3444(m, c, 16974198)
	a = m.M
	if bu != 0 {
		goto o
	}
	Z = 1
	bv = Fn7202(m, l0, b, Z, 0, Z)
	a = m.M
	if bv != 0 {
		goto p
	}
	bw = m.G0
	r = bw - 16
	m.G0 = r
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if x != 19646544 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		i = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 1
	i = b
b:
	m.G0 = r + 16
	return i
n:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if bn&16 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+8)))
	N = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if N&64 != 0 {
		S = 127
		goto s
	}
	O = 2
	P = int32(uint32(N)>>(uint(O)%32)) & 7
	if P == O {
		goto t
	}
	Q = 1114111
u:
	if P == 1 {
		goto v
	}
	R = Q
w:
	S = R
s:
	f = Fn3297(m, L, S)
	a = m.M
	if f != 0 {
		goto x
	}
	g = 0
	goto a
r:
	bq = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	bt = Fn4454(m, bs, 16779759, q)
	a = m.M
	g = br
	goto a
t:
	Q = 65535
	goto u
v:
	R = 255
	goto w
x:
	T = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if T&32 == 0 {
		goto y
	}
	if T&64 != 0 {
		goto z
	}
	U = 28
A:
	V = f + U
B:
	w = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if w&32 == 0 {
		goto C
	}
	if w&64 != 0 {
		goto D
	}
	W = 28
E:
	X = b + W
F:
	Y = int32(uint32(w)>>2) & 7 * L
	if Y != 0 {
		goto G
	}
	g = f
	goto a
y:
	bo = *(*int32)(unsafe.Add(a, uint32(f+28)))
	V = bo
	goto B
z:
	U = 20
	goto A
C:
	bp = *(*int32)(unsafe.Add(a, uint32(b+28)))
	X = bp
	goto F
D:
	W = 20
	goto E
G:
	base.MemoryCopy(m, V, X, Y)
	g = f
	goto a
o:
	bF = Fn3444(m, c, 16974030)
	a = m.M
	if bF != 0 {
		goto H
	}
	z = 1
	bG = Fn7202(m, l0, b, z, z, z)
	a = m.M
	if bG != 0 {
		goto I
	}
	bH = m.G0
	s = bH - 16
	m.G0 = s
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if A != 19646544 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		k = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 1
	k = b
c:
	m.G0 = s + 16
	return k
p:
	bE = Fn7203(m, l0, b, 0)
	a = m.M
	return bE
q:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if bx&16 == 0 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ac&64 != 0 {
		ah = 127
		goto L
	}
	ad = 2
	ae = int32(uint32(ac)>>(uint(ad)%32)) & 7
	if ae == ad {
		goto M
	}
	af = 1114111
N:
	if ae == 1 {
		goto O
	}
	ag = af
P:
	ah = ag
L:
	h = Fn3297(m, ab, ah)
	a = m.M
	if h != 0 {
		goto Q
	}
	i = 0
	goto b
K:
	bA = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bA
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	bD = Fn4454(m, bC, 16779759, r)
	a = m.M
	i = bB
	goto b
M:
	af = 65535
	goto N
O:
	ag = 255
	goto P
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if ai&32 == 0 {
		goto R
	}
	if ai&64 != 0 {
		goto S
	}
	aj = 28
T:
	ak = h + aj
U:
	y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if y&32 == 0 {
		goto V
	}
	if y&64 != 0 {
		goto W
	}
	al = 28
X:
	am = b + al
Y:
	an = int32(uint32(y)>>2) & 7 * ab
	if an != 0 {
		goto Z
	}
	i = h
	goto b
R:
	by = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ak = by
	goto U
S:
	aj = 20
	goto T
V:
	bz = *(*int32)(unsafe.Add(a, uint32(b+28)))
	am = bz
	goto Y
W:
	al = 20
	goto X
Z:
	base.MemoryCopy(m, ak, am, an)
	i = h
	goto b
H:
	bQ = Fn3444(m, c, 16972978)
	a = m.M
	if bQ != 0 {
		goto aa
	}
	aC = 0
	bR = Fn7202(m, l0, b, aC, aC, 1)
	a = m.M
	if bR != 0 {
		goto ab
	}
	bS = m.G0
	t = bS - 16
	m.G0 = t
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if C != 19646544 {
		goto ac
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		n = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 1
	n = b
d:
	m.G0 = t + 16
	return n
I:
	bP = Fn7203(m, l0, b, 1)
	a = m.M
	return bP
J:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if bI&16 == 0 {
		goto ad
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aq&64 != 0 {
		av = 127
		goto ae
	}
	ar = 2
	as = int32(uint32(aq)>>(uint(ar)%32)) & 7
	if as == ar {
		goto af
	}
	at = 1114111
ag:
	if as == 1 {
		goto ah
	}
	au = at
ai:
	av = au
ae:
	j = Fn3297(m, ap, av)
	a = m.M
	if j != 0 {
		goto aj
	}
	k = 0
	goto c
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[10]))
	bO = Fn4454(m, bN, 16779759, s)
	a = m.M
	k = bM
	goto c
af:
	at = 65535
	goto ag
ah:
	au = 255
	goto ai
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if aw&32 == 0 {
		goto ak
	}
	if aw&64 != 0 {
		goto al
	}
	ax = 28
am:
	ay = j + ax
an:
	B = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if B&32 == 0 {
		goto ao
	}
	if B&64 != 0 {
		goto ap
	}
	az = 28
aq:
	aA = b + az
ar:
	aB = int32(uint32(B)>>2) & 7 * ap
	if aB != 0 {
		goto as
	}
	k = j
	goto c
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ay = bJ
	goto an
al:
	ax = 20
	goto am
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aA = bK
	goto ar
ap:
	az = 20
	goto aq
as:
	base.MemoryCopy(m, ay, aA, aB)
	k = j
	goto c
aa:
	b1 = Fn3444(m, c, 16972789)
	a = m.M
	if b1 != 0 {
		goto at
	}
	aR = 1
	b2 = Fn7202(m, l0, b, 0, aR, aR)
	a = m.M
	if b2 != 0 {
		goto au
	}
	b3 = m.G0
	u = b3 - 16
	m.G0 = u
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E != 19646544 {
		goto av
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		p = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 1
	p = b
e:
	m.G0 = u + 16
	return p
ab:
	b0 = Fn7204(m, l0, b, 0)
	a = m.M
	return b0
ac:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if bT&16 == 0 {
		goto aw
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aF&64 != 0 {
		aK = 127
		goto ax
	}
	aG = 2
	aH = int32(uint32(aF)>>(uint(aG)%32)) & 7
	if aH == aG {
		goto ay
	}
	aI = 1114111
az:
	if aH == 1 {
		goto aA
	}
	aJ = aI
aB:
	aK = aJ
ax:
	l = Fn3297(m, aE, aK)
	a = m.M
	if l != 0 {
		goto aC
	}
	n = 0
	goto d
aw:
	bW = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	bZ = Fn4454(m, bY, 16779759, t)
	a = m.M
	n = bX
	goto d
ay:
	aI = 65535
	goto az
aA:
	aJ = 255
	goto aB
aC:
	aL = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if aL&32 == 0 {
		goto aD
	}
	if aL&64 != 0 {
		goto aE
	}
	aM = 28
aF:
	aN = l + aM
aG:
	D = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if D&32 == 0 {
		goto aH
	}
	if D&64 != 0 {
		goto aI
	}
	aO = 28
aJ:
	aP = b + aO
aK:
	aQ = int32(uint32(D)>>2) & 7 * aE
	if aQ != 0 {
		goto aL
	}
	n = l
	goto d
aD:
	bU = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aN = bU
	goto aG
aE:
	aM = 20
	goto aF
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aP = bV
	goto aK
aI:
	aO = 20
	goto aJ
aL:
	base.MemoryCopy(m, aN, aP, aQ)
	n = l
	goto d
at:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cd, 16866879)
	a = m.M
	return cc
au:
	cb = Fn7204(m, l0, b, 1)
	a = m.M
	return cb
av:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if b4&16 == 0 {
		goto aM
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aU&64 != 0 {
		aZ = 127
		goto aN
	}
	aV = 2
	aW = int32(uint32(aU)>>(uint(aV)%32)) & 7
	if aW == aV {
		goto aO
	}
	aX = 1114111
aP:
	if aW == 1 {
		goto aQ
	}
	aY = aX
aR:
	aZ = aY
aN:
	o = Fn3297(m, aT, aZ)
	a = m.M
	if o != 0 {
		goto aS
	}
	p = 0
	goto e
aM:
	b7 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[10]))
	ca = Fn4454(m, b9, 16779759, u)
	a = m.M
	p = b8
	goto e
aO:
	aX = 65535
	goto aP
aQ:
	aY = 255
	goto aR
aS:
	a0 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if a0&32 == 0 {
		goto aT
	}
	if a0&64 != 0 {
		goto aU
	}
	a1 = 28
aV:
	a2 = o + a1
aW:
	F = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if F&32 == 0 {
		goto aX
	}
	if F&64 != 0 {
		goto aY
	}
	a3 = 28
aZ:
	a4 = b + a3
a0:
	a5 = int32(uint32(F)>>2) & 7 * aT
	if a5 != 0 {
		goto a1
	}
	p = o
	goto e
aT:
	b5 = *(*int32)(unsafe.Add(a, uint32(o+28)))
	a2 = b5
	goto aW
aU:
	a1 = 20
	goto aV
aX:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a4 = b6
	goto a0
aY:
	a3 = 20
	goto aZ
a1:
	base.MemoryCopy(m, a2, a4, a5)
	p = o
	goto e
}
func Fn7514(m *base.Module, l0 int32) {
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
	Fn5157(m, b, 1905, b)
	a = m.M
g:
	if y == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, p)
	a = m.M
	ai = Fn9163(m, y)
	a = m.M
	aj = Fn9191(m, ai)
	a = m.M
	if p != 0 {
		goto p
	}
	Fn5245(m, 16932635, 17018182)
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
	F = *(*int32)(unsafe.Add(a, _consts[186]))
	g = Fn3324(m, 16960072, E)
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
	am = *(*int32)(unsafe.Add(a, _consts[187]))
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if N == L {
		O = L
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = ao
r:
	ap = Fn4470(m, O, am)
	a = m.M
	if ap != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = l0
		aq = m.G0
		P = 16
		s = aq - P
		m.G0 = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
		Fn4472(m, 16960017, c, 0)
		a = m.M
		m.G0 = s + P
	}
i:
	Q = l0 + 36
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	Fn2582(m, ar)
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
	Fn2323(m, k)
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
	Fn2323(m, l)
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
	Fn2323(m, n)
	a = m.M
e:
	m.G0 = c + 32
	return
l:
	A = z
	goto m
h:
	Fn5245(m, 16871547, 16930547)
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
	Fn5299(m, p)
	a = m.M
	goto a
q:
	al = *(*int32)(unsafe.Add(a, _consts[170]))
	if F != 0 {
		goto v
	}
	G = al
w:
	i = Fn3700(m, g, G, 1, l0, 0)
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
	Fn2323(m, g)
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
	Fn2323(m, i)
	a = m.M
	e = r
	goto f
v:
	G = F
	goto w
}
func Fn7557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, x, y, z, A, B, C, c, g, h, i, D, E, d, j, k int32
	var F, G, l, n, H, I, o, J, K, f, L, N, p, O, P, q int32
	var r, s, t, u, Q, R, e, v, w int32
	_ = P
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	y = Fn5698(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[83]))
	if base.B2i32(y == z) == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[84]))
	if x == A {
		goto i
	}
h:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	c = Fn3310(m, 16841800)
	a = m.M
	if c == B {
		goto c
	}
	Fn4458(m, b, C, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	return 0
i:
	i = -65
	if uint32(i) < uint32(l1+i) {
		goto j
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	d = Fn3310(m, 16906531)
	a = m.M
	if d == D {
		goto d
	}
	Fn4458(m, b, E, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	return 0
j:
	if l2 != 0 {
		goto k
	}
	l = 0
l:
	if l == 0 {
		goto m
	}
	f = 3500
f:
	L = Fn7546(m, b)
	a = m.M
	if L != 0 {
		u = 0
		goto g
	}
	N = Fn8689(m, l1, f)
	a = m.M
	if N != 1915 {
		goto n
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, _consts[28]))
	P = Fn4495(m, O, p, p)
	a = m.M
	return 0
a:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	e = Fn3310(m, 16797908)
	a = m.M
	if e == Q {
		goto e
	}
	Fn4458(m, b, R, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	return 0
m:
	if l2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if H != 19610276 {
		goto b
	}
	I = Fn2344(m, l2, n, 2)
	a = m.M
	if I != 1 {
		goto b
	}
	f = 1914
	goto f
k:
	F = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+64)))
	l = base.B2i32(G != 0)
	goto l
b:
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if J != 19610276 {
		goto a
	}
	K = Fn2344(m, l2, o, 2)
	a = m.M
	if K != 1 {
		goto a
	}
	f = 0
	goto f
g:
	return u
n:
	q = l1 << 3
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
o:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188]))) = l2
	if r != 0 {
		goto p
	}
	t = 19619644
q:
	u = t
	goto g
p:
	t = r
	goto q
}
func Fn7562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, c, O, u, P, l, e, n, o, v, w, Q, x, p, q, R int32
	var h, S, T, U, d, y, V, z, W, A, X, i, Y, Z, aa, ab int32
	var ac, ad, f, B, C, ae, af, ag, ah, D, E, ai, j, F, G, aj int32
	var ak, r, s, al, am, t, H, k, I, J, g, K, L, an, ao, ap int32
	var b int32
	_, _, _ = ah, ak, an
	N = m.G0
	c = N - 160
	m.G0 = c
	if l3 == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = O + l2
e:
	e = 0
	n = 1
	o = Fn4625(m, l1, l2, e, l3, 19895988, n, n, e, e, c+8)
	a = m.M
	if o == e {
		b = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if l == 1 {
		p = v
		q = n
		goto f
	}
	w = 0
	Q = *(*int32)(unsafe.Add(a, uint32(o+4)))
	x = Fn2345(m, Q)
	a = m.M
	if x < w {
		b = w
		goto a
	}
	p = v
	q = x
f:
	R = m.G0
	h = R - 16
	m.G0 = h
	S = Fn1789(m, p, h+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if T == 0 {
		d = S
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, U, 16788227)
	a = m.M
	d = -1
j:
	m.G0 = h + 16
	if d != -1 {
		goto g
	}
	y = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if z == y {
		A = y
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = W
k:
	if A == 0 {
		goto g
	}
	b = 0
a:
	m.G0 = c + 160
	return b
i:
	if l1 == 0 {
		l = l2
		goto e
	}
	u = 1
	if l2 != u {
		l = l2
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = P
	q = u
	goto f
g:
	X = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Z = Fn5698(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	if base.B2i32(Z == aa) == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, _consts[84]))
	if Y == ab {
		goto m
	}
l:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	f = Fn3310(m, 16841857)
	a = m.M
	if f == ac {
		goto b
	}
	Fn4458(m, i, ad, f)
	a = m.M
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
	b = X
	goto a
m:
	if d == -1 {
		goto h
	}
	ae = Fn4657(m)
	a = m.M
	af = Fn9173(m, d, c+16)
	a = m.M
	Fn4658(m, ae)
	a = m.M
	if af != 0 {
		goto n
	}
	D = 0
o:
	if D == 0 {
		goto p
	}
	b = 0
	goto a
h:
	an = 1700
	ao = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, _consts[189])) = d
	*(*int32)(unsafe.Add(a, _consts[190])) = q
	ap = Fn1784(m, ao)
	a = m.M
	b = ap
	goto a
p:
	E = 0
	ai = m.G0
	j = ai - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	F = -1
	G = Fn9165(m, d, 3, j)
	a = m.M
	if F < G {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, _consts[28]))
	ak = Fn4497(m, aj)
	a = m.M
	r = F
r:
	m.G0 = j + 16
	if r < 0 {
		b = E
		goto a
	}
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = 0
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = m.G0
	t = am - 16
	m.G0 = t
	H = i + 88
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	if k == s {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	g = Fn3324(m, 16910593, c)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4458(m, i, al, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	m.G0 = t + 16
	b = s
	goto a
n:
	ag = *(*int32)(unsafe.Add(a, _consts[28]))
	ah = Fn4497(m, ag)
	a = m.M
	D = -1
	goto o
q:
	r = int32(uint32(G^-1)>>2) & 1
	goto r
}
func Fn7799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = Fn4626(m, 16911119, l2, 1, 3)
	a = m.M
	if S == 0 {
		i = x
		goto c
	}
g:
	y = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = Fn524(m, T, b+16, y)
	a = m.M
	if U != 0 {
		i = y
		goto c
	}
	z = 0
	if l2 < 2 {
		v = z
		o = 19619644
		goto e
	}
	A = 19619644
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
	if o == 19619644 {
		goto j
	}
	O = o
k:
	P = Fn3413(m, ak, al, O, v)
	a = m.M
	if P == 0 {
		i = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	Q = 16866112
	w = 0
	an = m.G0
	d = an - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	p = Fn5126(m, Q, w)
	a = m.M
	if p < w {
		q = w
		goto d
	}
	if p != 0 {
		goto l
	}
	q = 19619644
d:
	m.G0 = d + 16
	i = q
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ar == 0 {
		goto m
	}
	Fn519(m, b+16)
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
	c = Fn3380(m, g, b+12)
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
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ad, 16842662)
	a = m.M
f:
	i = 0
	goto c
n:
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	if g != 19619644 {
		goto q
	}
	N = 16896318
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911119
	ai = Fn4454(m, af, 16823403, e)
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
		ap = Fn5127(m, d+8, d+4)
		a = m.M
		q = ap
		goto d
	}
	aq = Fn5128(m, d+8, d+4, 0, p)
	a = m.M
	q = aq
	goto d
}
func Fn7983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, g, p, U, V, q, W, X, Y, Z, aa, ab, ac, ad, h, i int32
	var ae, af, r, ag, y, ah, z, ai, aj, ak, al, am, an, ao, ap, aq int32
	var b, A, B, C, D, E, s, F, G, j, ar, H, t, u, I, J int32
	var as, v, K, L, at, au, k, av, l, n, aw, ax, e, ay, N, o int32
	var O, P, d, az, Q, R, w, x, S, f, c int32
	_, _, _ = ak, ay, az
	T = m.G0
	g = T - 16
	m.G0 = g
	if uint32(l2) < 2 {
		goto i
	}
	p = 0
	U = Fn4626(m, 16891252, l2, p, 1)
	a = m.M
	if U == p {
		c = p
		goto a
	}
i:
	if 1 <= l2 {
		goto j
	}
	q = 19619644
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if W != 0 {
		goto l
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Y, 16996673)
	a = m.M
	c = X
a:
	m.G0 = g + 16
	return c
j:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = V
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(Z < 1) {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[191]))
		Fn4467(m, ab, 16923658)
		a = m.M
		c = aa
		goto a
	}
	if q != 19619644 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = ac
n:
	A = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B <= b {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b
	if b < 0 {
		goto o
	}
	C = 8
	D = l0 + C
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	s = *(*int32)(unsafe.Add(a, uint32(E+C)))
	if uint32(int32(uint32(s)>>1)) <= uint32(b) {
		goto p
	}
	j = b + 1
g:
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if ar == 1 {
		goto q
	}
	H = 0
	t = Fn770(m, H, j)
	a = m.M
	if t == H {
		goto c
	}
	u = l0 + 8
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I == 0 {
		goto r
	}
	J = 16
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, t+J, as+J, I)
r:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	if L != 0 {
		goto d
	}
	Fn2323(m, v)
	a = m.M
	k = 0
e:
	if -1 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = B
	c = 0
	goto a
m:
	ad = m.G0
	h = ad - 16
	m.G0 = h
	i = Fn1789(m, q, h+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ae == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, af, 16876685)
	a = m.M
s:
	m.G0 = h + 16
	if i != -1 {
		goto t
	}
	r = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if y == r {
		z = r
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = ah
u:
	if z == 0 {
		goto h
	}
	c = r
	goto a
v:
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if al != 0 {
		goto w
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, an, 16996673)
	a = m.M
	c = am
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = Fn4454(m, aj, 16919361, g)
	a = m.M
	c = ai
	goto a
t:
	if -1 < i {
		goto v
	}
	goto h
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ao < 1 {
		b = i
		goto n
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[191]))
	Fn4467(m, aq, 16923658)
	a = m.M
	c = ap
	goto a
f:
	if 1029 < uint32(b+5) {
		goto x
	}
	f = b<<4 + 19674560
b:
	c = f
	goto a
c:
	k = -1
	goto e
o:
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, au, 16905793)
	a = m.M
	goto c
p:
	if !(uint32(s) <= uint32(b)) {
		k = 0
		goto e
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(s), float64(1.125)), base.F64_convert_i32_u(b)) != 0 {
		goto y
	}
	F = 3
	if uint32(b) < 9 {
		goto z
	}
	G = 6
A:
	j = int32(uint32(b)>>(uint(F)%32)) + b + G
	goto g
y:
	j = b + 1
	goto g
z:
	G = F
	goto A
d:
	k = 0
	goto e
q:
	at = Fn816(m, D, j)
	a = m.M
	if at < 0 {
		goto c
	}
	goto d
x:
	if 2147483646 < uint32(b+1073741823) {
		goto B
	}
	av = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if n == av {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = ax + -1
	Fn2386(m, n)
	a = m.M
	o = n
D:
	O = b >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = b ^ O - O
	P = 8
	*(*int32)(unsafe.Add(a, uint32(o+P))) = int32(uint32(b)>>30)&2 | P
	f = o
	goto b
B:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto E
	}
	az = Fn4493(m)
	a = m.M
	f = 0
	goto b
C:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		ay = Fn4493(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = N + 1
F:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	o = e
	goto D
E:
	Q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	R = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = R + 1
G:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	w = d + 12
	x = b ^ Q - Q
H:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	S = int32(uint32(x) >> 30)
	if S != 0 {
		w = w + 4
		x = S
		goto H
	}
	f = d
	goto b
}
func Fn8002(m *base.Module, l0 int32) {
	a := m.M
	var B, b, C, D, g, h, e, E, i, j, k, l, F, f, G, n int32
	var H, I, J, o, p, q, r, s, t, c, u, v, w, d, x, y int32
	var K, z, A int32
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+28))) = uint8(B)
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		Fn2330(m, l0)
		a = m.M
		g = 0
	} else {
		D = Fn2331(m, l0)
		a = m.M
		g = D
	}
	if g < 0 {
	} else {
		h = -4
		e = l0 + h
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		i = E & h
		j = l0 + -8
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(i))) = k
		l = k + 4
		F = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = F&3 | i
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		G = *(*int32)(unsafe.Add(a, _consts[13]))
		n = G + 3824
		H = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = H + -1
		I = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = I & 1
		J = *(*int32)(unsafe.Add(a, uint32(l0+116)))
		if J == f {
		} else {
			Fn3649(m, l0)
			a = m.M
		}
		o = l0 + 48
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		if p == 0 {
		} else {
			Fn2582(m, p)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(o))) = 0
		}
		q = l0 + 96
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		if r == 0 {
		} else {
			Fn2578(m, r)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(q))) = 0
		}
		s = 0
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = s
		t = l0 + 8
		c = *(*int32)(unsafe.Add(a, uint32(t)))
		if c == s {
		} else {
			*(*int32)(unsafe.Add(a, uint32(t))) = 0
			u = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < u {
			} else {
				v = u + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = v
				if v != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
		}
		w = l0 + 112
		d = *(*int32)(unsafe.Add(a, uint32(w)))
		if d == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(w))) = 0
			x = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < x {
			} else {
				y = x + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = y
				if y != 0 {
				} else {
					Fn2323(m, d)
					a = m.M
				}
			}
		}
		K = *(*int32)(unsafe.Add(a, uint32(b+160)))
		m.T0[K].(func(*base.Module, int32))(m, l0)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = A
			if A != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn8057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, I, J, K, o, L, p, e, N, O, P, Q, R, q, S, T int32
	var g, r, s, U, V, t, W, i, u, v, b, w, X, Y, x, f int32
	var Z, aa, ab, ac, j, y, z, c, k, A, d, ad, l, B, h, C int32
	var D, E, F, G, H int32
	_ = N
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != 0 {
		goto g
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, J, 16798682)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	o = K + 88
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	b = L
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w != 0 {
		goto h
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Y, 16798682)
	a = m.M
	c = X
c:
	if b != 0 {
		goto i
	}
	return c
g:
	p = 19708336
	e = Fn2349(m, n, p)
	a = m.M
	if e == 0 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[19]))
		P = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4458(m, P, O, p)
		a = m.M
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[0]))
		q = R + 88
		S = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = Q
		b = S
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn907(m, T, e)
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
	if g == 0 {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[0]))
		t = V + 88
		W = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = U
		b = W
		goto b
	}
	i = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		b = i
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		b = i
		goto b
	}
	Fn2323(m, g)
	a = m.M
	b = i
	goto b
h:
	x = 19708336
	f = Fn2349(m, w, x)
	a = m.M
	if f == 0 {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[19]))
		ab = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4458(m, ab, aa, x)
		a = m.M
		c = Z
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn907(m, ac, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = j
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		c = j
		goto c
	}
	Fn2323(m, f)
	a = m.M
	c = j
	goto c
i:
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	A = k + 88
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b
f:
	if c == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	return 0
a:
	goto f
j:
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad == 0 {
		goto k
	}
	l = k + 88
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	Fn1187(m, d, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	if h == B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(k+88))) = b
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
}
func Fn8166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, p, q, z, A, B, r, C, ar, D, s, t, as, e int32
	var E, u, F, G, at, au, H, I, d, J, av, v, K, L, aw, N int32
	var ax, g, O, w, P, Q, ay, az, R, S, b, T, aA, U, n, aB int32
	var V, W, X, Y, Z, aC, aa, aD, h, ab, x, ac, ad, aE, aF, ae int32
	var af, f, ag, aG, y, ah, ai, j, o, aH, aj, ak, al, am, an, aI int32
	var ao, aJ, i, ap, aq int32
	c = Fn591(m, l1)
	a = m.M
	if c == 0 {
		return 0
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if k == l {
		e = k
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if p != 0 {
		goto j
	}
	q = k
k:
	if q != l {
		goto l
	}
	t = 1
c:
	if t == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = as
i:
	E = 0
	u = *(*int32)(unsafe.Add(a, uint32(e+84)))
	F = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if u&4 == E {
		I = F
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+444)))
	at = *(*int32)(unsafe.Add(a, uint32(G+16)))
	au = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = at + au
	I = F + H<<2 + (H+3)&-4 + 4
n:
	d = Fn4589(m, I, (int32(uint32(u)>>14)&1+base.B2i32(u&24 != E))<<3)
	a = m.M
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
o:
	Fn2386(m, d)
	a = m.M
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if av&4 == 0 {
		goto d
	}
	Fn2054(m, d, e)
	a = m.M
d:
	if d != 0 {
		goto p
	}
	i = 0
a:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	return i
f:
	o = j + -8
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if aH == 0 {
		goto q
	}
	Fn2318(m, j, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	O = 0
	w = *(*int32)(unsafe.Add(a, uint32(g+84)))
	P = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if w&4 == O {
		S = P
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g+444)))
	ay = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	az = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	R = ay + az
	S = P + R<<2 + (R+3)&-4 + 4
r:
	b = Fn4589(m, S, (int32(uint32(w)>>14)&1+base.B2i32(w&24 != O))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
s:
	Fn2386(m, b)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if aA&4 == 0 {
		goto g
	}
	Fn2054(m, b, g)
	a = m.M
g:
	if b != 0 {
		goto t
	}
	i = 0
	goto a
b:
	t = s
	goto c
j:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if B < 1 {
		s = A
		goto b
	}
	r = p + 16
	C = B
u:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if ar == l {
		goto v
	}
	D = C + -1
	if D == 0 {
		s = A
		goto b
	}
	r = r + 4
	C = D
	goto u
w:
	s = base.B2i32(l == 19638760)
	goto b
l:
	z = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if z != 0 {
		q = z
		goto k
	}
	goto w
v:
	t = 1
	goto c
p:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = v
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	L = 12
	aw = *(*int32)(unsafe.Add(a, uint32(c+L)))
	*(*int32)(unsafe.Add(a, uint32(d+L))) = aw
	N = 20
	ax = *(*int32)(unsafe.Add(a, uint32(c+N)))
	*(*int32)(unsafe.Add(a, uint32(d+N))) = ax
	j = d
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	n = b + -8
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if aB == 0 {
		goto z
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	h = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	ab = 0
	x = *(*int32)(unsafe.Add(a, uint32(h+84)))
	ac = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if x&4 == ab {
		af = ac
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h+444)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	ae = aE + aF
	af = ac + ae<<2 + (ae+3)&-4 + 4
B:
	f = Fn4589(m, af, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != ab))<<3)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = h
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
C:
	Fn2386(m, f)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if aG&4 == 0 {
		goto h
	}
	Fn2054(m, f, h)
	a = m.M
h:
	if f != 0 {
		goto D
	}
	y = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		i = y
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		i = y
		goto a
	}
	Fn2323(m, b)
	a = m.M
	i = y
	goto a
z:
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	Z = b + -4
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aC&3
	aa = V + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = n
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = l0
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	j = f
	goto f
E:
	i = j
	goto a
q:
	aj = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = o
	an = j + -4
	aI = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | aI&3
	ao = aj + 3824
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = o
	goto E
}
func Fn8309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, a, c, d, n, o, p, q, r, s, t, u, v, w, x int32
	var h, i, j, y, z, e, A, B, C, k, D, E, l int32
	f = 1
	g = f << (uint(l1) % 32)
	a = l0
	c = f
a:
	d = a + 4
	n = *(*int32)(unsafe.Add(b, uint32(a)))
	switch n {
	case 0:
		goto g
	default:
		l = 0
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 16:
		goto k
	case 21:
		goto l
	case 22:
		goto m
	case 42:
		goto n
	}
o:
	return l
g:
	l = base.B2i32(c == 0)
	goto o
j:
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	if 65535 < uint32(l1) {
		goto b
	}
	k = 8
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a+int32(uint32(l1)>>8)+k))))
	E = *(*int32)(unsafe.Add(b, uint32(a+int32(uint32(D<<(uint(k)%32)|l1&224)>>3)+264)))
	if E&g == 0 {
		goto b
	}
	return c
l:
	a = d
	c = c ^ 1
	goto a
n:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(l1) < uint32(u) {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if uint32(v) < uint32(l1) {
		goto c
	}
	return c
m:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(l1) < uint32(s) {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if uint32(t) < uint32(l1) {
		goto d
	}
	return c
i:
	if 255 < uint32(l1) {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(d+int32(uint32(l1)>>5)<<2)))
	if r&g == 0 {
		goto e
	}
	return c
h:
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = Fn8308(m, p, l1)
	b = m.M
	if q == 0 {
		goto p
	}
	return c
k:
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 == o {
		return c
	}
	a = a + 8
	goto a
p:
	a = a + 8
	goto a
e:
	a = a + 36
	goto a
d:
	a = a + 12
	goto a
c:
	if 1114111 < uint32(l1) {
		h = 0
		goto q
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[68]))))
	x = int32(*(*uint16)(unsafe.Add(b, uint32(w<<8|l1&127<<1)+uint32(_consts[69]))))
	h = x
q:
	i = h << 4
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[192])))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[72]))))
	if y&64 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(b, uint32(j&65535<<2)+uint32(_consts[193])))
	e = z
s:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(e) < uint32(A) {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if uint32(B) < uint32(e) {
		goto f
	}
	return c
r:
	e = j + l1
	goto s
f:
	a = a + 12
	goto a
b:
	a = a + C<<5 + 264
	goto a
}
func Fn8314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, a, c, d, n, o, p, q, r, s, t, u, v, w, x int32
	var h, i, j, y, z, e, A, B, C, k, D, E, l int32
	f = 1
	g = f << (uint(l1) % 32)
	a = l0
	c = f
a:
	d = a + 4
	n = *(*int32)(unsafe.Add(b, uint32(a)))
	switch n {
	case 0:
		goto g
	default:
		l = 0
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 16:
		goto k
	case 21:
		goto l
	case 22:
		goto m
	case 42:
		goto n
	}
o:
	return l
g:
	l = base.B2i32(c == 0)
	goto o
j:
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	if 65535 < uint32(l1) {
		goto b
	}
	k = 8
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a+int32(uint32(l1)>>8)+k))))
	E = *(*int32)(unsafe.Add(b, uint32(a+int32(uint32(D<<(uint(k)%32)|l1&224)>>3)+264)))
	if E&g == 0 {
		goto b
	}
	return c
l:
	a = d
	c = c ^ 1
	goto a
n:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(l1) < uint32(u) {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if uint32(v) < uint32(l1) {
		goto c
	}
	return c
m:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(l1) < uint32(s) {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if uint32(t) < uint32(l1) {
		goto d
	}
	return c
i:
	if 255 < uint32(l1) {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(d+int32(uint32(l1)>>5)<<2)))
	if r&g == 0 {
		goto e
	}
	return c
h:
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = Fn8308(m, p, l1)
	b = m.M
	if q == 0 {
		goto p
	}
	return c
k:
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 == o {
		return c
	}
	a = a + 8
	goto a
p:
	a = a + 8
	goto a
e:
	a = a + 36
	goto a
d:
	a = a + 12
	goto a
c:
	if 1114111 < uint32(l1) {
		h = 0
		goto q
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[68]))))
	x = int32(*(*uint16)(unsafe.Add(b, uint32(w<<8|l1&127<<1)+uint32(_consts[69]))))
	h = x
q:
	i = h << 4
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[192])))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[72]))))
	if y&64 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(b, uint32(j&65535<<2)+uint32(_consts[193])))
	e = z
s:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(e) < uint32(A) {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if uint32(B) < uint32(e) {
		goto f
	}
	return c
r:
	e = j + l1
	goto s
f:
	a = a + 12
	goto a
b:
	a = a + C<<5 + 264
	goto a
}
func Fn8315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, a, c, d, n, o, p, q, r, s, t, u, v, w, x int32
	var h, i, j, y, z, e, A, B, C, k, D, E, l int32
	f = 1
	g = f << (uint(l1) % 32)
	a = l0
	c = f
a:
	d = a + 4
	n = *(*int32)(unsafe.Add(b, uint32(a)))
	switch n {
	case 0:
		goto g
	default:
		l = 0
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 16:
		goto k
	case 21:
		goto l
	case 22:
		goto m
	case 42:
		goto n
	}
o:
	return l
g:
	l = base.B2i32(c == 0)
	goto o
j:
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	if 65535 < uint32(l1) {
		goto b
	}
	k = 8
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a+int32(uint32(l1)>>8)+k))))
	E = *(*int32)(unsafe.Add(b, uint32(a+int32(uint32(D<<(uint(k)%32)|l1&224)>>3)+264)))
	if E&g == 0 {
		goto b
	}
	return c
l:
	a = d
	c = c ^ 1
	goto a
n:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(l1) < uint32(u) {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if uint32(v) < uint32(l1) {
		goto c
	}
	return c
m:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(l1) < uint32(s) {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if uint32(t) < uint32(l1) {
		goto d
	}
	return c
i:
	if 255 < uint32(l1) {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(d+int32(uint32(l1)>>5)<<2)))
	if r&g == 0 {
		goto e
	}
	return c
h:
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = Fn8308(m, p, l1)
	b = m.M
	if q == 0 {
		goto p
	}
	return c
k:
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 == o {
		return c
	}
	a = a + 8
	goto a
p:
	a = a + 8
	goto a
e:
	a = a + 36
	goto a
d:
	a = a + 12
	goto a
c:
	if 1114111 < uint32(l1) {
		h = 0
		goto q
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[68]))))
	x = int32(*(*uint16)(unsafe.Add(b, uint32(w<<8|l1&127<<1)+uint32(_consts[69]))))
	h = x
q:
	i = h << 4
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[192])))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[72]))))
	if y&64 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(b, uint32(j&65535<<2)+uint32(_consts[193])))
	e = z
s:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(e) < uint32(A) {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if uint32(B) < uint32(e) {
		goto f
	}
	return c
r:
	e = j + l1
	goto s
f:
	a = a + 12
	goto a
b:
	a = a + C<<5 + 264
	goto a
}
func Fn8413(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = 19917852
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
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = Fn4454(m, ag, 16899538, i)
	a = m.M
	p = af
f:
	m.G0 = i + 16
	B = *(*int32)(unsafe.Add(a, uint32(p+12)))
	b = Fn8414(m, l0, B)
	a = m.M
	if b != 0 {
		goto n
	}
	c = 0
a:
	m.G0 = g + 16
	return c
n:
	ai = Fn2344(m, l1, 19700032, 2)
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
	q = Fn2343(m, l0, l1, b, 0)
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
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
p:
	r = g + 12
	al = m.G0
	d = al - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s == 19614240 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if am&536870912 != 0 {
		goto b
	}
	an = Fn2866(m, s, 19614240)
	a = m.M
	if an != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
	a = m.M
	c = q
	goto a
r:
	av = Fn2343(m, l0, l1, b, 0)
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
	Fn2323(m, b)
	a = m.M
j:
	c = av
	goto a
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ao != 19646544 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if G != -1 {
		Q = G
		goto k
	}
s:
	H = Fn2347(m, l1)
	a = m.M
	if H != -1 {
		Q = H
		goto k
	}
	e = Fn4477(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	if ap == I {
		goto t
	}
	Fn4456(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
	goto h
k:
	at = Fn1934(m, b, l1, Q, d+12)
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
	if J != 19614240 {
		goto v
	}
	L = 17017318
	N = I
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	as = Fn4454(m, N, L, d)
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
	Fn2323(m, e)
	a = m.M
	goto c
v:
	aq = Fn2866(m, J, 19614240)
	a = m.M
	if aq != 0 {
		goto x
	}
	K = 17017359
y:
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	L = K
	N = ar
	goto w
x:
	K = 17017318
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
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, b, ak, al, am, an, ao, r, f, ap, aq, h, s, i, t, j int32
	var ar, u, v, as, k, w, e, at, au, x, y, d, av, aw, ax, z int32
	var g, ay, az, l, A, n, B, o, aA, C, D, aB, p, E, F, G int32
	var c, aC, aD, aE, q, aF, H, aG, I, aH, J, aI, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, aJ, aK, aL, ah, ai int32
	aj = m.G0
	b = aj - 16
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if al&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	k = -1
c:
	w = k
j:
	c = w
k:
	if c != -1 {
		goto l
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if aE != aC {
	}
m:
	q = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if H == q {
		I = q
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aG
n:
	if I != 0 {
		ai = q
		goto o
	}
	aH = 119
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+6)) = 8247066676092695103
	ae = 116
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ae)
	af = b + 6
	if af == 0 {
		goto q
	}
	ag = 0
	aJ = Fn3308(m, af, 10, 1, ag, ag)
	a = m.M
	ah = aJ
r:
	ai = ah
o:
	m.G0 = b + 16
	return ai
l:
	J = int32(uint32(c)>>12)&15 + -1
	if 11 < uint32(J) {
		K = 63
		goto s
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[194]))))
	K = aI
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(K)
	if c&2 != 0 {
		goto t
	}
	L = 45
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(L)
	if c&4 != 0 {
		goto v
	}
	N = 45
w:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(N)
	if c&16 != 0 {
		goto x
	}
	O = 45
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(O)
	if c&32 != 0 {
		goto z
	}
	P = 45
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(P)
	if c&128 != 0 {
		goto B
	}
	Q = 45
C:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
	if c&256 != 0 {
		goto D
	}
	R = 45
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(R)
	S = c & 8
	if S != 0 {
		goto F
	}
	T = 83
G:
	if S != 0 {
		goto H
	}
	U = 45
I:
	if c&1024 != 0 {
		goto J
	}
	V = U
K:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(V)
	W = c & 64
	if W != 0 {
		goto L
	}
	X = 83
M:
	if W != 0 {
		goto N
	}
	Y = 45
O:
	if c&2048 != 0 {
		goto P
	}
	Z = Y
Q:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(Z)
	aa = c & 1
	if aa != 0 {
		goto R
	}
	ab = 84
S:
	if aa != 0 {
		goto T
	}
	ac = 45
U:
	if c&512 != 0 {
		goto V
	}
	ad = ac
W:
	ae = ad
	goto p
h:
	e = Fn509(m, l1)
	a = m.M
	if e != 0 {
		goto X
	}
	d = 0
d:
	if d == 0 {
		goto m
	}
	if d != 0 {
		goto Y
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	p = -1
e:
	E = p
Z:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	c = E
	goto k
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&1 == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ao, 16928100)
		a = m.M
		goto a
	}
	r = 8
	f = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	if !(uint32(r) < uint32(f&-5)) {
		ap = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		w = ap * (1 - f&3)
		goto j
	}
	if f&3 == 2 {
		aq = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, aq, 16788142)
		a = m.M
		goto a
	}
	h = int32(uint32(f) >> 3)
	s = *(*int32)(unsafe.Add(a, uint32(l1+h<<2+8)))
	if uint32(f) < 16 {
		k = s
		goto c
	}
	i = h<<2 + l1 + 4
	t = h + -1
	j = s
aa:
	if 3 < uint32(j) {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	u = ar | j<<30
	v = t + -1
	if 0 < v {
		i = i + -4
		t = v
		j = u
		goto aa
	}
	k = u
	goto c
ab:
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, as, 16876634)
	a = m.M
	goto a
X:
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if at == 19610276 {
		d = e
		goto d
	}
	au = Fn1783(m, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	d = au
	goto d
Y:
	av = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&1 == 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ax, 16928100)
		a = m.M
		goto b
	}
	z = 8
	g = *(*int32)(unsafe.Add(a, uint32(d+z)))
	if !(uint32(z) < uint32(g&-5)) {
		ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
		E = ay * (1 - g&3)
		goto Z
	}
	if g&3 == 2 {
		az = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, az, 16788142)
		a = m.M
		goto b
	}
	l = int32(uint32(g) >> 3)
	A = *(*int32)(unsafe.Add(a, uint32(d+l<<2+8)))
	if uint32(g) < 16 {
		p = A
		goto e
	}
	n = l<<2 + d + 4
	B = l + -1
	o = A
ac:
	if 3 < uint32(o) {
		goto ad
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	C = aA | o<<30
	D = B + -1
	if 0 < D {
		n = n + -4
		B = D
		o = C
		goto ac
	}
	p = C
	goto e
ad:
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aB, 16876634)
	a = m.M
	goto b
t:
	L = 119
	goto u
v:
	N = 114
	goto w
x:
	O = 119
	goto y
z:
	P = 114
	goto A
B:
	Q = 119
	goto C
D:
	R = 114
	goto E
F:
	T = 115
	goto G
H:
	U = 120
	goto I
J:
	V = T
	goto K
L:
	X = 115
	goto M
N:
	Y = 120
	goto O
P:
	Z = X
	goto Q
R:
	ab = 116
	goto S
T:
	ac = 120
	goto U
V:
	ad = ab
	goto W
q:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aL, 16884097)
	a = m.M
	ah = aK
	goto r
}
func Fn8720(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = -4294967295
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
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = Fn8878(m, i)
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
	S = Fn8878(m, i)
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
	V = Fn8878(m, i)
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
	d = Fn8879(m, l0, b+20, n, 44)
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
	ad = Fn8878(m, c+80)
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
	ag = Fn8878(m, c+80)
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
	u = Fn8879(m, l0, c+60, ai, 8)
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
func Fn9097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var f, q, k, a, c, g, z, A, B, r, C, s, t, D, E, F int32
	var u, G, p, v, H, I, J, w, K, d, e, x, l, n, o, y int32
	var h, i, j int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = base.B2i32(uint32(f) < uint32(l2))
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if uint32(l2) <= uint32(f) {
		l = f
		n = q
		o = k
		goto b
	}
	if uint32(l4) <= uint32(k) {
		l = f
		n = q
		o = k
		goto b
	}
	a = f
	c = k
d:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+g))))
	switch z + -5 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	K = base.I32_extend8_s(g)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(K)
	d = a + 1
	e = c + 2
c:
	x = base.B2i32(uint32(d) < uint32(l2))
	if uint32(l2) <= uint32(d) {
		l = d
		n = x
		o = e
		goto b
	}
	if uint32(e) < uint32(l4) {
		a = d
		c = e
		goto d
	}
	l = d
	n = x
	o = e
b:
	if n != 0 {
		goto h
	}
	y = 0
i:
	h = y
	i = l
	j = o
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = j
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	return h
g:
	if 3 <= l4-c {
		goto j
	}
	h = 2
	i = a
	j = c
	goto a
f:
	if 3 <= l2-a {
		goto k
	}
	h = 1
	i = a
	j = c
	goto a
e:
	if !(2 <= l2-a) {
		h = 1
		i = a
		j = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	B = g&31<<6 | A&63
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(B)
	r = 2
	d = a + r
	e = c + r
	goto c
k:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	s = 63
	t = 2
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a+t))))
	E = C&s<<6 | g<<12 | D&s
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(E)
	d = a + 3
	e = c + t
	goto c
j:
	if !(4 <= l2-a) {
		h = 1
		i = a
		j = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	u = 2
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a+u))))
	p = 63
	v = G & p << 6
	H = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	I = v | H&p | 56320
	*(*uint16)(unsafe.Add(b, uint32(c+u))) = uint16(I)
	J = int32(uint32(g&7<<18|F&p<<12|v+16711680)>>10) | 55296
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(J)
	w = 4
	d = a + w
	e = c + w
	goto c
h:
	y = 2
	goto i
}
func Fn9453(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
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
func Fn9586(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[107])) = 48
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
	N = Fn9578(m, u+G+12)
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
	cy = *(*int32)(unsafe.Add(a, _consts[196]))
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
	cA = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, _consts[197])) = cA & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	c = e
	i = p
b:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa&2 != 0 {
		goto J
	}
	cF = *(*int32)(unsafe.Add(a, _consts[198]))
	if g != cF {
		goto K
	}
	cG = 0
	*(*int32)(unsafe.Add(a, _consts[198])) = c
	cH = *(*int32)(unsafe.Add(a, _consts[199]))
	bI = cH + i
	*(*int32)(unsafe.Add(a, _consts[199])) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bI | 1
	cI = *(*int32)(unsafe.Add(a, _consts[196]))
	if c != cI {
		goto g
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = bJ
	*(*int32)(unsafe.Add(a, _consts[196])) = bJ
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
	cb = *(*int32)(unsafe.Add(a, _consts[196]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, _consts[197])) = cd & base.I32_rotl(int32(-2), int32(uint32(ag)>>3))
	b = d
	h = o
c:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&2 != 0 {
		goto R
	}
	ci = *(*int32)(unsafe.Add(a, _consts[198]))
	if f != ci {
		goto S
	}
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[198])) = b
	ck = *(*int32)(unsafe.Add(a, _consts[199]))
	a8 = ck + h
	*(*int32)(unsafe.Add(a, _consts[199])) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8 | 1
	cl = *(*int32)(unsafe.Add(a, _consts[196]))
	if b != cl {
		goto h
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = a9
	*(*int32)(unsafe.Add(a, _consts[196])) = a9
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
	ce = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[201])))
	if d != ce {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[201]))) = j
	if j != 0 {
		goto n
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[202])) = cg & base.I32_rotl(int32(-2), a6)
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
	*(*int32)(unsafe.Add(a, _consts[200])) = o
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
	bk = av + 19953856
	bl = *(*int32)(unsafe.Add(a, _consts[197]))
	bm = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if bl&bm != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = int32(int64(bl) | int64(bm))
	aw = bk
ac:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[203]))) = b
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
	*(*int32)(unsafe.Add(a, _consts[200])) = T
	goto d
j:
	if U == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bj = bi << 2
	cq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[201])))
	if f != cq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[201]))) = k
	if k != 0 {
		goto q
	}
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[202])) = cs & base.I32_rotl(int32(-2), bi)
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
	ba = *(*int32)(unsafe.Add(a, _consts[196]))
	if f == ba {
		cm = 0
		*(*int32)(unsafe.Add(a, _consts[196])) = b
		cn = *(*int32)(unsafe.Add(a, _consts[200]))
		ah = cn + h
		*(*int32)(unsafe.Add(a, _consts[200])) = ah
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
	cp = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, _consts[197])) = cp & base.I32_rotl(int32(-2), int32(uint32(S)>>3))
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
	bp = *(*int32)(unsafe.Add(a, _consts[202]))
	bq = int32(1) << (uint(I) % 32)
	if bp&bq != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[201]))) = b
	*(*int32)(unsafe.Add(a, _consts[202])) = int32(int64(bp) | int64(bq))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax + 19954120
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[203])))
	aw = cu
	goto ac
ao:
	if I == 31 {
		goto ap
	}
	br = 25 - int32(uint32(I)>>1)
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[201])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[201])))
	if e != cB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[201]))) = l
	if l != 0 {
		goto s
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[202])) = cD & base.I32_rotl(int32(-2), bG)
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
	*(*int32)(unsafe.Add(a, _consts[200])) = p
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
	bU = aK + 19953856
	bV = *(*int32)(unsafe.Add(a, _consts[197]))
	bW = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if bV&bW != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = int32(int64(bV) | int64(bW))
	aL = bU
aC:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[203]))) = c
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
	*(*int32)(unsafe.Add(a, _consts[200])) = ab
	goto a
l:
	if ac == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bT = bS << 2
	cN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[201])))
	if g != cN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[201]))) = n
	if n != 0 {
		goto v
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[202])) = cP & base.I32_rotl(int32(-2), bS)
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
	bK = *(*int32)(unsafe.Add(a, _consts[196]))
	if g == bK {
		cJ = 0
		*(*int32)(unsafe.Add(a, _consts[196])) = c
		cK = *(*int32)(unsafe.Add(a, _consts[200]))
		ak = cK + i
		*(*int32)(unsafe.Add(a, _consts[200])) = ak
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
	cM = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, _consts[197])) = cM & base.I32_rotl(int32(-2), int32(uint32(aa)>>3))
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
	bZ = *(*int32)(unsafe.Add(a, _consts[202]))
	b0 = int32(1) << (uint(K) % 32)
	if bZ&b0 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[201]))) = c
	*(*int32)(unsafe.Add(a, _consts[202])) = int32(int64(bZ) | int64(b0))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM + 19954120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto a
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[203])))
	aL = cR
	goto aC
aO:
	if K == 31 {
		goto aP
	}
	b1 = 25 - int32(uint32(K)>>1)
aQ:
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[201])))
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
