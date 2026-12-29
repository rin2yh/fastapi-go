//go:build !arm64 && !amd64

package p98

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97"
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
	j = Fn2362(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto s
	}
	Fn461(m, d)
	a = m.M
	ay = Fn4137(m)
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
	aF = Fn3169(m, l2, 16998179)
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
	I = 16965734
	J = Fn12685(m, I)
	a = m.M
	if -1 < J {
		goto y
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aH, 16900328)
	a = m.M
	u = aG
z:
	*(*int32)(unsafe.Add(a, uint32(b+2288))) = u
	if u == 0 {
		goto a
	}
	c = Fn2362(m, 116)
	a = m.M
	if c != 0 {
		goto A
	}
	aJ = Fn4137(m)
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
	Fn2144(m, n)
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
	Fn2365(m, aT)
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
	Fn2365(m, aV)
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
	Fn2365(m, aY)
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
	Fn2365(m, a0)
	a = m.M
	Fn2365(m, e)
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
	ad = Fn12685(m, y)
	a = m.M
	if -1 < ad {
		goto F
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a3, 16900328)
	a = m.M
	f = a2
G:
	*(*int32)(unsafe.Add(a, uint32(l8))) = f
	if f == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l9+8)))
	af = Fn1567(m, a5, f)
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
	Fn2144(m, f)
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
	Fn2144(m, o)
	a = m.M
a:
	h = 0
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if ak == 0 {
		goto H
	}
	Fn2365(m, ak)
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
	Fn2144(m, p)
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
	Fn2144(m, q)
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
	Fn2144(m, r)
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
	Fn2144(m, s)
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
	Fn2144(m, t)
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
	Fn2365(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if aw == 0 {
		goto J
	}
	Fn2365(m, aw)
	a = m.M
J:
	ax = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ax == 0 {
		goto K
	}
	Fn2365(m, ax)
	a = m.M
K:
	Fn2365(m, b)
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
	B = 37
M:
	*(*int32)(unsafe.Add(a, uint32(d+2748))) = B
	if l3 == 0 {
		goto o
	}
	az = Fn12685(m, l3)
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
	B = A
	goto M
o:
	D = d
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(d+2692))) = 2
	goto o
v:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = Fn1132(m, aC)
	a = m.M
	return 0
y:
	K = 0
	aI = Fn3050(m, I, J, 1, K, K)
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
	N = Fn2362(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if N == 0 {
		goto p
	}
	aK = Fn2363(m, 1, 36)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if aM != 0 {
		goto O
	}
	Fn2365(m, O)
	a = m.M
p:
	Fn2365(m, c)
	a = m.M
	aQ = Fn4137(m)
	a = m.M
	e = aQ
	goto m
O:
	P = Fn2362(m, 80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c+76))) = 10
	*(*int32)(unsafe.Add(a, uint32(c+72))) = P
	if P == 0 {
		Q = c + 4
		aN = *(*int32)(unsafe.Add(a, uint32(Q)))
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		Fn2365(m, aO)
		a = m.M
		aP = *(*int32)(unsafe.Add(a, uint32(Q)))
		Fn2365(m, aP)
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
	a4 = Fn3050(m, y, ad, 1, ae, ae)
	a = m.M
	f = a4
	goto G
}
func Fn170(m *base.Module, l0 int32) int32 {
	a := m.M
	var aB, b, B, C, d, h, D, E, aC, F, G, H, I, aD, o, aE int32
	var J, i, aF, aG, aH, p, aI, K, aJ, L, N, aK, O, aL, aM, aN int32
	var q, aO, P, aP, Q, R, e, S, T, aQ, j, aR, aS, U, r, aT int32
	var V, aU, aV, f, W, s, t, X, aW, k, aX, aY, aZ, Y, Z, a0 int32
	var aa, a1, ab, a2, ac, a3, ad, a4, a5, a6, u, a7, ae, a8, af, v int32
	var a9, ag, ba, bb, bc, w, bd, ah, be, ai, aj, ak, bf, bg, bh, x int32
	var bi, al, bj, am, an, ao, bk, bl, bm, ap, aq, bn, l, bo, bp, ar int32
	var y, bq, as, br, bs, g, at, z, A, au, bt, n, bu, bv, bw, av int32
	var aw, bx, ax, by, ay, bz, az, c, aA, bA int32
	_, _, _, _ = aT, a0, bq, bx
	aB = m.G0
	b = aB - 16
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		c = o
		goto a
	}
	J = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != aF {
		p = i
		goto k
	}
	aG = Fn64(m, l0)
	a = m.M
	if aG < 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aH
k:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aI+p<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if aJ != 700 {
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
	aK = Fn171(m, l0)
	a = m.M
	if aK == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != aL {
		q = O
		goto o
	}
	aM = Fn64(m, l0)
	a = m.M
	if aM < 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aN
o:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aO+q<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if aP != 4 {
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
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	T = 17050831
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR == e {
		goto s
	}
	aS = Fn4117(m)
	a = m.M
	if aS != 0 {
		goto h
	}
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	r = 0
	aT = Fn89(m, l0, S, r, r, r, -1, T, e)
	a = m.M
h:
	m.G0 = j + 16
	aa = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if ab == aa {
		ac = aa
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = a2
u:
	if ac == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
a:
	aA = l0 + 88
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bA + -1
	m.G0 = b + 16
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aD, 16915269)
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
	aC = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if aC != 0 {
		G = 1
		H = D
		goto w
	}
	Fn3722(m, d)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		c = o
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ad != a4 {
		u = ad
		goto x
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = a6
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(a7+u<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a8 != 700 {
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
	a9 = Fn171(m, l0)
	a = m.M
	if a9 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != ba {
		w = ag
		goto B
	}
	bb = Fn64(m, l0)
	a = m.M
	if bb < 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bc
B:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(bd+w<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	if be != 11 {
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
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ak != bf {
		x = ak
		goto F
	}
	bg = Fn64(m, l0)
	a = m.M
	if bg < 0 {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bh
F:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bi+x<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if bj != 4 {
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
	bk = Fn68(m, ao, 6, l0, 5)
	a = m.M
	if bk == ao {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = 0
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = 16957755
	bn = m.G0
	l = bn - 16
	m.G0 = l
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo == bm {
		goto J
	}
	bp = Fn4117(m)
	a = m.M
	if bp != 0 {
		goto i
	}
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	y = 0
	bq = Fn89(m, l0, ap, y, y, y, -1, aq, b)
	a = m.M
i:
	m.G0 = l + 16
	ax = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(by+88)))
	if ay == ax {
		az = ax
		goto L
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bz
L:
	if az == 0 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+(U+-1)<<2)))
	f = aV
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
	aX = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	aY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f+20)))
	Y = aX + 1
	if Y != 0 {
		goto P
	}
	Z = -1
Q:
	a0 = Fn89(m, l0, S, aY, k, aZ, Z, T, e)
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
	aW = *(*int32)(unsafe.Add(a, uint32(s+2708)))
	k = t - aW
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
	as = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if as != 0 {
		g = as
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+(ar+-1)<<2)))
	g = bs
R:
	at = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if at != -1 {
		goto S
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != au {
		goto T
	}
	n = 0
e:
	bu = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	bv = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(g+20)))
	av = bu + 1
	if av != 0 {
		goto U
	}
	aw = -1
V:
	bx = Fn89(m, l0, ap, bv, n, bw, aw, aq, b)
	a = m.M
	goto i
S:
	n = at + 1
	goto e
T:
	if au == 0 {
		n = A - 0
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z+2708)))
	n = A - bt
	goto e
U:
	aw = av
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
	Fn4734(m, 16797950, 17037819)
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
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aq, 16915269)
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
	Fn3722(m, g)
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
	ay = Fn4805(m)
	a = m.M
	az = Fn3721(m, ay, 1)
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
	s = Fn3509(m, P, 1, aG, aF, aI, aJ, aK)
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
	aM = Fn4117(m)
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
	x = Fn3603(m, 1, aY)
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
	c = Fn4698(m, bc, 36)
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
	e = Fn3603(m, a0+1, a1)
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
	Fn4734(m, 16797950, 17037819)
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
	as = Fn4805(m)
	a = m.M
	at = Fn3721(m, as, 1)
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
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(n+28)))
	az = *(*int32)(unsafe.Add(a, uint32(n+32)))
	Fn198(m, l0, av, aw, ax, ay, az, 16994650, L)
	a = m.M
	aA = Fn4117(m)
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
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aW, 16951008)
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
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aj, 16915269)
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
	Fn3722(m, e)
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
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aI = *(*int32)(unsafe.Add(a, uint32(p+32)))
	Fn198(m, l0, aE, aF, aG, aH, aI, 16904201, N)
	a = m.M
	aJ = Fn4117(m)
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
	a2 = Fn4805(m)
	a = m.M
	a3 = Fn3721(m, a2, 1)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	w = Fn88(m, l0, a7, v, 16886814, v)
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
	a9 = Fn4117(m)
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
	b = Fn4698(m, aU, 36)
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
func Fn306(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, d, f, w, x, au, y, z, A, B, av, C, aw, D, ax int32
	var E, F, e, g, G, H, ay, I, J, K, L, az, aA, N, k, aB int32
	var aC, aD, l, aE, O, aF, P, c, aG, Q, aH, aI, R, S, aJ, T int32
	var aK, n, U, V, W, X, aL, Y, aM, Z, aN, aa, aO, aP, ab, ac int32
	var aQ, aR, aS, ad, ae, o, p, af, aT, aU, aV, aW, aX, aY, aZ, q int32
	var a0, a1, r, ag, a2, a3, a4, a5, a6, a7, ah, a8, ai, a9, ba, aj int32
	var ak, bb, bc, h, bd, i, be, bf, bg, bh, al, am, bi, bj, bk, an int32
	var s, ao, bl, bm, bn, t, bo, bp, bq, ap, b, aq, br, ar, bs, as int32
	var j, at, bt int32
	_ = aL
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto r
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		j = C
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ax == 0 {
		goto i
	}
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, av, 16915269)
	a = m.M
	goto h
r:
	f = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(d+788)))
	x = 8192
	if uint32(w+x) < uint32(f) {
		B = 0
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if au != 0 {
		z = 1
		A = w
		goto u
	}
	Fn3722(m, d)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d+788)))
	z = base.B2i32(uint32(f) <= uint32(y+x))
	A = y
u:
	B = z & base.B2i32(uint32(A+-16384) <= uint32(f))
t:
	m.G0 = f
	if B == 0 {
		goto h
	}
	goto g
c:
	at = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bt + -1
	return j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	j = as
	goto c
e:
	ar = l0 + 88
	bs = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bs + -1
	as = 0
	goto k
i:
	aj = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + 1
	if ak == 4000 {
		goto v
	}
	bb = Fn4805(m)
	a = m.M
	bc = Fn3721(m, bb, 1)
	a = m.M
	if bc == 0 {
		goto w
	}
v:
	Fn95(m, l0)
	a = m.M
w:
	h = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd != 0 {
		b = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != be {
		goto l
	}
	bf = Fn64(m, l0)
	a = m.M
	if -1 < bf {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
m:
	b = 0
a:
	aq = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = br + -1
	if b != 0 {
		j = b
		goto c
	}
	as = b
	goto k
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto e
	}
	N = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != aB {
		l = k
		goto y
	}
	aC = Fn64(m, l0)
	a = m.M
	if aC < 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aD
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aE+l<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if aF != 35 {
		P = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	P = O
A:
	c = P
B:
	if c == 0 {
		goto o
	}
	aG = Fn210(m, l0)
	a = m.M
	if aG == 0 {
		goto o
	}
	Q = 0
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = 16
	S = *(*int32)(unsafe.Add(a, uint32(c+R)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	T = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aK = m.G0
	n = aK - R
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	U = -5
	if S == U {
		goto C
	}
	V = S + 1
D:
	W = -5
	if T == W {
		goto E
	}
	X = T + 1
F:
	aL = Fn89(m, l0, aH, aI, V, aJ, X, 16916553, Q)
	a = m.M
	m.G0 = n + 16
	Y = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if Z == Y {
		aa = Y
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aN
G:
	if aa == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, az, 16915269)
	a = m.M
	goto n
s:
	g = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(e+788)))
	H = 8192
	if uint32(G+H) < uint32(g) {
		L = 0
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ay != 0 {
		J = 1
		K = G
		goto I
	}
	Fn3722(m, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e+788)))
	J = base.B2i32(uint32(g) <= uint32(I+H))
	K = I
I:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(g))
H:
	m.G0 = g
	if L == 0 {
		goto n
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	ai = l0 + 88
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a9 + -1
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba != 0 {
		j = C
		goto c
	}
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	aO = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aO == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto e
	}
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac == 4000 {
		goto J
	}
	aQ = Fn4805(m)
	a = m.M
	aR = Fn3721(m, aQ, 1)
	a = m.M
	if aR == 0 {
		goto K
	}
J:
	Fn95(m, l0)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto b
	}
	ad = l0 + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	o = Fn70(m, l0, 16)
	a = m.M
	if o == 0 {
		goto p
	}
	p = Fn221(m, l0)
	a = m.M
	if p == 0 {
		goto p
	}
	af = 0
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	aU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(p+32)))
	Fn198(m, l0, aT, aU, aV, aW, aX, 16994650, af)
	a = m.M
	aY = Fn4117(m)
	a = m.M
	if aY == af {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	ah = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + -1
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto B
C:
	V = U
	goto D
E:
	X = W
	goto F
p:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto b
	}
	q = Fn70(m, l0, 16)
	a = m.M
	if q == 0 {
		goto d
	}
	a0 = Fn165(m, l0)
	a = m.M
	if a0 == 0 {
		goto d
	}
	a1 = Fn70(m, l0, 22)
	a = m.M
	if a1 == 0 {
		goto d
	}
	r = Fn165(m, l0)
	a = m.M
	if r == 0 {
		goto d
	}
	ag = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	a3 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r+32)))
	Fn198(m, l0, a2, a3, a4, a5, a6, 16904201, ag)
	a = m.M
	a7 = Fn4117(m)
	a = m.M
	if a7 == ag {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	goto b
l:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bh+i<<2)))
	am = 16
	bi = *(*int32)(unsafe.Add(a, uint32(al+am)))
	bj = *(*int32)(unsafe.Add(a, uint32(al+12)))
	bk = Fn70(m, l0, am)
	a = m.M
	if bk == 0 {
		goto q
	}
	an = Fn210(m, l0)
	a = m.M
	if an == 0 {
		goto q
	}
	s = Fn76(m, l0)
	a = m.M
	if s == 0 {
		b = h
		goto a
	}
	ao = 20
	bl = *(*int32)(unsafe.Add(a, uint32(s+ao)))
	bm = *(*int32)(unsafe.Add(a, uint32(s+24)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	t = Fn3509(m, an, 1, bj, bi, bl, bm, bn)
	a = m.M
	if t == 0 {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo == 0 {
		b = t
		goto a
	}
L:
	bp = Fn4117(m)
	a = m.M
	if bp == 0 {
		b = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto m
x:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		b = h
		goto a
	}
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq != 0 {
		b = h
		goto a
	}
	ap = Fn171(m, l0)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto m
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
	Fn4734(m, 16797950, 17037819)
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
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ag, 16915269)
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
	Fn3722(m, e)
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
	L = Fn759(m, at)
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
	O = Fn759(m, aB)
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
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aU, 16847490)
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
	au = Fn12679(m, L, 16917849)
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
	aH = Fn3510(m, P, 1, aC, aD, aE, aF, aG)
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
		aW = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aW, 16847450)
		a = m.M
		h = aV
		goto e
	}
	b = Fn4698(m, aS, 48)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 16838292
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = Fn88(m, l0, a0, aZ, 16867267, i)
	a = m.M
	j = a1
	goto m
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
	Fn4734(m, 16797950, 17037819)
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
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ae, 16915269)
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
	Fn3722(m, c)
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
	Fn4734(m, 16797950, 17037819)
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
	ay = Fn66(m, 1, 32, l0)
	a = m.M
	if ay == 0 {
		goto b
	}
	P = 0
	az = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aD = Fn89(m, l0, az, aA, U, aB, W, 16887032, P)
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
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ar, 16915269)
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
	Fn3722(m, d)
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
func Fn731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, T, U, V, h, W, s, t, u, v, X, l, n, w, Y, i int32
	var x, y, Z, z, j, A, B, C, aa, D, ab, E, o, c, ac, ad int32
	var F, b, p, ae, af, ag, ah, e, G, ai, H, I, J, f, K, L int32
	var N, q, O, aj, r, P, k, Q, R, S, ak, g int32
	d = Fn507(m, l1)
	a = m.M
	if d == 0 {
		goto h
	}
	if d != 0 {
		goto i
	}
	Fn4147(m, 16960771, 714)
	a = m.M
d:
	z = -1
j:
	j = z
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if j != -1 {
		o = j
		goto g
	}
h:
	C = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if D == C {
		E = C
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ab
k:
	if E == 0 {
		goto l
	}
	return 0
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c < o {
		goto m
	}
	if -1 < c {
		goto n
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ad, 16907705)
	a = m.M
	return ac
i:
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&1 == 0 {
		V = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, V, 16951298)
		a = m.M
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(h)) {
		W = *(*int32)(unsafe.Add(a, uint32(d+12)))
		j = W * (1 - h&3)
		goto e
	}
	s = 3
	t = int32(uint32(h) >> (uint(s) % 32))
	u = h & s
	v = t<<2 + d
	X = *(*int32)(unsafe.Add(a, uint32(v+8)))
	l = X
	n = v + 4
	w = t + -1
o:
	if 3 < uint32(l) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	i = Y | l<<30
	x = w + -1
	if 0 < x {
		l = i
		n = n + -4
		w = x
		goto o
	}
	if i < 0 {
		goto p
	}
	j = i * (1 - u)
	goto e
b:
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, Z, 16803312)
	a = m.M
	goto d
p:
	if uint32(u) < 2 {
		goto b
	}
	y = -2147483648
	if i == y {
		z = y
		goto j
	}
	goto b
l:
	o = -1
	goto g
a:
	return g
m:
	r = 0
	P = o - c
	k = Fn679(m, l0, P, r, 48)
	a = m.M
	if k == r {
		g = r
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k+20)))
	R = Q + P
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch S + -43 {
	case 0, 2:
		goto q
	default:
		g = k
		goto a
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn2147(m, 20152128)
	a = m.M
	if b == 0 {
		return 0
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = p
	if -1 < c {
		goto r
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, af, 16907759)
	a = m.M
	f = ae
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = f
	if f != 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		g = p
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		g = p
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
r:
	if c == 0 {
		f = 20268832
		goto c
	}
	if !(uint32(c) < 2147483631) {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ah, 16928966)
		a = m.M
		f = ag
		goto c
	}
	e = Fn2372(m, c+17)
	a = m.M
	if e == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = G + 1
u:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+16))) = uint8(ai)
	I = e
v:
	J = I
w:
	f = J
	goto c
t:
	H = Fn4137(m)
	a = m.M
	if H != 0 {
		I = H
		goto v
	}
	J = 0
	goto w
s:
	N = 16
	q = f + N
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(b+N))) = q
	O = 8
	aj = *(*int32)(unsafe.Add(a, uint32(f+O)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+O))) = c
	if c == 0 {
		return b
	}
	if F == 0 {
		return b
	}
	if c == 0 {
		return b
	}
	base.MemoryCopy(m, q, F, c)
	return b
q:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(S)
	ak = 48
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ak)
	g = k
	goto a
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e, au, z, j, I, A, B, n, av, aw, ax, f, ay, az, aA int32
	var J, aB, b, aC, s, aD, t, aE, K, u, aF, C, k, L, N, O int32
	var P, D, Q, R, S, E, T, U, aG, o, V, aH, aI, W, X, v int32
	var aJ, aK, aL, g, aM, aN, aO, Y, aP, c, aQ, w, aR, x, aS, Z int32
	var y, aT, F, l, aa, ab, ac, ad, G, ae, af, ag, H, ah, ai, aU int32
	var p, aj, aV, aW, aX, ak, q, r, aY, d, aZ, al, am, an, a0, ao int32
	var a1, a2, a3, ap, a4, a5, a6, a7, a8, aq, ar, a9, as, ba, bb, h int32
	var i int32
	_, _, _ = aB, aP, a8
	at = m.G0
	e = at - 16
	m.G0 = e
	if l3 == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = au + l2
g:
	j = 0
	I = Fn4244(m, l1, l2, j, l3, 20154756, j, 2, j, j, e+8)
	a = m.M
	if I == j {
		i = j
		goto a
	}
	A = I
	B = z
i:
	if B != 0 {
		goto j
	}
	ak = 0
k:
	q = 0
	r = ak
l:
	aY = m.G0
	d = aY - 48
	m.G0 = d
	if l0 != 0 {
		goto m
	}
	Fn4147(m, 16960939, 3475)
	a = m.M
	h = 0
b:
	m.G0 = d + 48
	i = h
a:
	m.G0 = e + 16
	return i
h:
	if l1 == 0 {
		z = l2
		goto g
	}
	if 3 <= uint32(l2) {
		z = l2
		goto g
	}
	A = l1
	B = l2
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if n != 0 {
		goto n
	}
	W = 0
o:
	X = 4
	v = *(*int32)(unsafe.Add(a, uint32(A+X)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v+X)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&16 != 0 {
		goto p
	}
	aL = m.G0
	g = aL - 16
	m.G0 = g
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	if v != 20198636 {
		goto q
	}
	Y = 16920033
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(g))) = 16934465
	aP = Fn4103(m, aM, 16847981, g)
	a = m.M
	m.G0 = g + 16
	i = 0
	goto a
n:
	av = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&16 != 0 {
		goto s
	}
	ax = m.G0
	f = ax - 16
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	if n != 20198636 {
		goto t
	}
	J = 16920033
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934465
	aB = Fn4103(m, ay, 16847981, f)
	a = m.M
	m.G0 = f + 16
	i = 0
	goto a
s:
	b = Fn3114(m, n, e+4)
	a = m.M
	if b == 0 {
		goto v
	}
	if b&3 == 0 {
		k = b
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aC != 0 {
		goto w
	}
	V = b - b
x:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V == aH {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aI, 16867040)
	a = m.M
v:
	i = 0
	goto a
t:
	az = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	J = aA
	goto u
y:
	if B == 1 {
		ak = b
		goto k
	}
	W = b
	goto o
d:
	V = o - b
	goto x
c:
	L = k + -5
	N = k + -4
z:
	O = 4
	P = L + O
	D = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = D
		goto z
	}
	S = P
	E = D
A:
	T = 1
	U = S + T
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aG != 0 {
		S = U
		E = E + T
		goto A
	}
	o = U
	goto d
w:
	s = b + 1
	if s&3 == 0 {
		k = s
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aD == 0 {
		o = s
		goto d
	}
	t = b + 2
	if t&3 == 0 {
		k = t
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 0 {
		o = t
		goto d
	}
	K = 3
	u = b + K
	if u&K == 0 {
		k = u
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aF == 0 {
		o = u
		goto d
	}
	C = b + 4
	if C&3 != 0 {
		o = C
		goto d
	}
	k = C
	goto c
p:
	c = Fn3114(m, v, e)
	a = m.M
	if c != 0 {
		goto B
	}
	i = 0
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	Y = aO
	goto r
B:
	if c&3 == 0 {
		l = c
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aQ != 0 {
		goto C
	}
	aj = c - c
D:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj == aV {
		q = c
		r = W
		goto l
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aX, 16867040)
	a = m.M
	i = aW
	goto a
f:
	aj = p - c
	goto D
e:
	aa = l + -5
	ab = l + -4
E:
	ac = 4
	ad = aa + ac
	G = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = G
		goto E
	}
	ag = ad
	H = G
F:
	ah = 1
	ai = ag + ah
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aU != 0 {
		ag = ai
		H = H + ah
		goto F
	}
	p = ai
	goto f
C:
	w = c + 1
	if w&3 == 0 {
		l = w
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aR == 0 {
		p = w
		goto f
	}
	x = c + 2
	if x&3 == 0 {
		l = x
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aS == 0 {
		p = x
		goto f
	}
	Z = 3
	y = c + Z
	if y&Z == 0 {
		l = y
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aT == 0 {
		p = y
		goto f
	}
	F = c + 4
	if F&3 != 0 {
		p = F
		goto f
	}
	l = F
	goto e
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if al&134217728 == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if am != 0 {
		goto H
	}
	an = 0
	a0 = Fn3078(m, r, q)
	a = m.M
	if a0 < an {
		goto I
	}
	ao = 20275416
J:
	h = ao
	goto b
G:
	if al&268435456 == 0 {
		goto K
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, a3, 16948094)
	a = m.M
	h = a2
	goto b
H:
	a1 = Fn3079(m, l0+16, am, r, q)
	a = m.M
	h = a1
	goto b
I:
	ao = an
	goto J
K:
	ap = 0
	a4 = Fn516(m, l0, d+4, ap)
	a = m.M
	if !(-1 < a4) {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = a6
		a7 = *(*int32)(unsafe.Add(a, _consts[8]))
		a8 = Fn4103(m, a7, 16944078, d)
		a = m.M
		h = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq != 0 {
		goto L
	}
	Fn515(m, d+4)
	a = m.M
	ar = 0
	a9 = Fn3078(m, r, q)
	a = m.M
	if a9 < ar {
		goto M
	}
	as = 20275416
N:
	h = as
	goto b
L:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = Fn3079(m, ba, aq, r, q)
	a = m.M
	Fn515(m, d+4)
	a = m.M
	h = bb
	goto b
M:
	as = ar
	goto N
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if aU != 20198044 {
		goto b
	}
	d = Fn2097(m, l1)
	a = m.M
	if d != 0 {
		goto v
	}
	Fn4109(m, l0)
	a = m.M
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	a4 = Fn4108(m, l0, a3, 16927641, b)
	a = m.M
d:
	m.G0 = b + 32
	m.G0 = j
	return 0
u:
	if l3 != 0 {
		goto w
	}
	e = 20309452
h:
	if e != 0 {
		goto x
	}
	m.G0 = j
	return 0
v:
	O = Fn2158(m, l1, d, b+28)
	a = m.M
	if -1 < O {
		goto y
	}
	Fn4109(m, l0)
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
	Fn2144(m, o)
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
	Fn2144(m, d)
	a = m.M
	goto b
y:
	if O == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aW = Fn2184(m, aV)
	a = m.M
	if aW == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	a0 = Fn4108(m, l0, aZ, 16996700, b+16)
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
	Fn2144(m, y)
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
	Fn2144(m, d)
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
	aF = 16799795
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
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	bn = Fn4108(m, l0, bm, 16857192, c+16)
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
	Fn2144(m, e)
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
	Fn2144(m, g)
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
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	if l1 == J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	bv = Fn4108(m, l0, aO, 16878702, f+16)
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
	Fn4147(m, 16960884, 40)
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
	af = *(*int32)(unsafe.Add(a, _consts[11]))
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
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	p = a6 + l3<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	if q == a5 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12]))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13]))) = a8 + -1
	Fn2197(m, q)
	a = m.M
	z = q
	goto o
M:
	Y = Fn4137(m)
	a = m.M
	if Y != 0 {
		k = Y
		goto n
	}
	goto m
p:
	X = Fn4222(m, 20216096, l3)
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
	as = 20225472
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
	n = Fn1790(m, l, D)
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
	bg = Fn1792(m, n, H, G)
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
	Fn2144(m, n)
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
	Fn2144(m, e)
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
	br = Fn12657(m, aI, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, aI)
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
	Fn2144(m, h)
	a = m.M
t:
	K = 0
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	if l1 == K {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l1
	by = Fn4133(m, l0, aR, 16797469, f+48)
	a = m.M
	i = K
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	bw = Fn4108(m, l0, aO, 16878656, f)
	a = m.M
	i = J
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aN
	bz = Fn4133(m, l0, aR, 16797426, f+32)
	a = m.M
	i = K
	goto a
}
func Fn946(m *base.Module, l0 int32) int32 {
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
	n = Fn2165(m, P)
	a = m.M
	if n == l {
		c = l
		goto a
	}
	o = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = Fn2165(m, Q)
	a = m.M
	if p == o {
		c = o
		goto a
	}
	q = -1
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = Fn2165(m, R)
	a = m.M
	if r == q {
		c = q
		goto a
	}
	s = -1
	S = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	t = Fn2165(m, S)
	a = m.M
	if t == s {
		c = s
		goto a
	}
	u = -1
	T = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	v = Fn2165(m, T)
	a = m.M
	if v == u {
		c = u
		goto a
	}
	w = -1
	U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = Fn2165(m, U)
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
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aa)
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	I = 1000003
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	J = ((B^H)*I ^ am) * I
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[16]))))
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
	if F != 0 {
		G = F
		goto l
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))))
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
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	goto b
f:
	N = k
	goto g
}
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn2157(m, l0)
	a = m.M
	if d == 0 {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = Fn4103(m, H, 16791827, b)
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
	Fn2144(m, d)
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
	K = *(*int32)(unsafe.Add(a, _consts[8]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	S = Fn4103(m, K, 16801503, b+32)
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
	e = Fn2157(m, l0)
	a = m.M
	if e == 0 {
		c = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = Fn4103(m, U, 16806899, b+16)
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
	Fn2144(m, e)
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
	l = base.B2i32(f == 20217688)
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
func Fn1133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, d, h, w, x, y, i, j, k, l, e, n, z, o, A int32
	var p, q, f, r, B, b, g, s, t int32
	var u int64
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if d != v {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = 20309452
		h = d + 8
		w = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = w
		x = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = x
		y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = y + -1
		Fn2197(m, d)
		a = m.M
		i = *(*int32)(unsafe.Add(a, _consts[11]))
		j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
		k = j + 4
		l = *(*int32)(unsafe.Add(a, uint32(k)))
		e = d + -8
		*(*int32)(unsafe.Add(a, uint32(l))) = e
		n = d + -4
		z = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = l | z&3
		o = i + 3824
		A = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
		*(*int32)(unsafe.Add(a, uint32(e))) = j
		*(*int32)(unsafe.Add(a, uint32(k))) = e
		return d
	}
	if l0 != 0 {
		goto b
	}
	p = c + 114812
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if 1073741823 < q {
		t = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = q + 1
	return p
a:
	return t
b:
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(r+152)))
	b = m.T0[B].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	if b == f {
		t = f
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = u
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	*(*int64)(unsafe.Add(a, uint32(b+24))) = u
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(g)
	if l1 == g {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 20309452
	return b
}
func Fn1310(m *base.Module, l0 int32, l1 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ac, 16924280)
	a = m.M
	h = ab
a:
	m.G0 = n + 16
	if h == 0 {
		t = d
		goto b
	}
g:
	F = 20181808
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
	c = Fn4221(m, K, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != G))<<3)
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
	Fn2197(m, c)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if aq&4 == 0 {
		goto c
	}
	Fn1893(m, c, F)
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
	R = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ad = Fn4245(m, 16785926, g, 1, 3)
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
func Fn1348(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l0 == 20182860 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	d = 20252432
i:
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 20225472 {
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
	y = Fn3150(m, d)
	a = m.M
	if y == 0 {
		g = w
		goto a
	}
	ae = Fn3114(m, y, b+60)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = ae
	p = af
	f = y
c:
	q = Fn5196(m, o, p, 16802750, d, d, 549)
	a = m.M
	Fn515(m, b+16)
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
	Fn2144(m, f)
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
	r = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2197(m, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k+8))) = 0
	return k
j:
	ao = Fn562(m, d)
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
	if x == 20152128 {
		goto p
	}
	ag = Fn2627(m, x, 20152128)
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
	ai = Fn516(m, d, b+16, z)
	a = m.M
	if ai != 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = Fn740(m, aj, A)
	a = m.M
	if B == 0 {
		Fn515(m, b+16)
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
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	an = Fn4103(m, am, 17044058, b)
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
	Fn2144(m, e)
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
	Fn2144(m, e)
	a = m.M
	return j
n:
	av = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if av != 20225472 {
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
	G = Fn3150(m, l1)
	a = m.M
	if G == 0 {
		i = E
		goto b
	}
	ax = Fn3114(m, G, c+60)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)+60))
	t = ax
	u = ay
	h = G
e:
	v = Fn5196(m, t, u, 16802750, l1, l1, 549)
	a = m.M
	Fn515(m, c+16)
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
	Fn2144(m, h)
	a = m.M
	i = v
b:
	m.G0 = c + 64
	return i
o:
	s = Fn2372(m, 16)
	a = m.M
	if s == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[0]))
		au = Fn1132(m, at)
		a = m.M
		return au
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20182860
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < W {
		k = s
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = W + 1
	k = s
	goto f
t:
	aH = Fn562(m, l1)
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
	if F == 20152128 {
		goto v
	}
	az = Fn2627(m, F, 20152128)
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
	aB = Fn516(m, l1, c+16, H)
	a = m.M
	if aB != 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = Fn740(m, aC, I)
	a = m.M
	if J == 0 {
		Fn515(m, c+16)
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
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = Fn4103(m, aF, 17044058, c)
	a = m.M
	i = H
	goto b
}
func Fn1400(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, q, r, s, d, t, u, v, e, w, x int32
	var i, y, j, z, f, g, A, F, B, G, k, C, h, D, E int32
	l = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	p = l0 + 28
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	s = l0 + 32
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = u
			if u != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	v = l0 + 36
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	y = *(*int32)(unsafe.Add(a, uint32(i+32)))
	j = i + 40
	if uint32(y) <= uint32(j) {
		k = i
	} else {
		z = y
		for {
			f = z + -4
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			A = 1
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			if g&A != 0 {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				B = F + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = B
				if B != 0 {
				} else {
					Fn2144(m, g)
					a = m.M
				}
			}
			if uint32(j) < uint32(f) {
				z = f
				continue
			}
			break
			break
		}
		G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		k = G
	}
	*(*int32)(unsafe.Add(a, uint32(k+32))) = j
	C = k + 20
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = E
			if E != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1415(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = 20309452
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
	Fn4147(m, 16960884, 96)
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
	Fn2144(m, i)
	a = m.M
b:
	return 0
h:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		c = 0
		goto a
	}
	if 20 < uint32(b) {
		goto r
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	f = U + b<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	if g == T {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = W + -1
	Fn2197(m, g)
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
	y = *(*int32)(unsafe.Add(a, _consts[11]))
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
	w = Fn4137(m)
	a = m.M
	if w != 0 {
		d = w
		goto t
	}
	goto e
c:
	v = Fn4222(m, 20216096, b)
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
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, Q, x, i, j, y, z, A, k, B, R, C, l, n, b, o int32
	var p, S, D, T, E, U, F, G, H, V, d, g, q, W, I, X int32
	var h, r, J, K, L, e, s, N, O, Y, t, u, v, w, Z, P int32
	var c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20193232 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if Q&536870912 != 0 {
		goto c
	}
	x = 20193232
	i = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if i != 0 {
		goto f
	}
	j = f
g:
	if j != x {
		goto h
	}
	n = 1
d:
	if n == 0 {
		return 0
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if o == 0 {
		goto i
	}
	p = 0
	if b < p {
		c = p
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S <= b {
		c = p
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	E = o + 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	F = 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E+U<<(uint(F)%32)+b))))
	H = *(*int32)(unsafe.Add(a, uint32(int32(int64(D)+int64(int32(1)<<(uint(T)%32)))+G<<3+20)))
	V = *(*int32)(unsafe.Add(a, uint32(E+G<<(uint(F)%32))))
	t = H + 12
	u = b
	v = V
	w = H
e:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	if l2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
j:
	if l3 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
k:
	P = 1
	if l4 == 0 {
		c = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z
	c = P
a:
	return c
b:
	n = l
	goto d
f:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if A < 1 {
		l = z
		goto b
	}
	k = i + 16
	B = A
l:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R == x {
		goto m
	}
	C = B + -1
	if C == 0 {
		l = z
		goto b
	}
	k = k + 4
	B = C
	goto l
n:
	l = 0
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if y != 0 {
		j = y
		goto g
	}
	goto n
m:
	n = 1
	goto d
i:
	d = 0
	if b < d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	q = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if q <= b {
		c = d
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	I = int32(int64(g)+int64(int32(1)<<(uint(W)%32))) + 20
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if X == 0 {
		goto o
	}
	h = I + b<<3
	r = b
p:
	J = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if J != 0 {
		goto q
	}
	K = r + 1
	if q != K {
		h = h + 8
		r = K
		goto p
	}
	c = d
	goto a
o:
	e = I + b*12
	s = b
r:
	N = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if N != 0 {
		goto s
	}
	O = s + 1
	if q != O {
		e = e + 12
		s = O
		goto r
	}
	c = d
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	t = L + 12
	u = r
	v = J
	w = L
	goto e
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = e
	u = s
	v = N
	w = Y
	goto e
}
func Fn1809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, L, n, o, f, d, b, c, N, p, q, r, s, t, g, O int32
	var u, v, P, w, x, y, z, h, Q, A, B, i, R, C, D, E int32
	var F, j, S, G, H, e, T, I, J, U, K, V, k int32
	l = Fn1778(m, l0, l1, l2)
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
func Fn1906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, I, J, i, r, c, s, t, u, K, j, v, d, w, e, f int32
	var x, g, L, y, N, z, O, k, P, A, B, C, l, n, D, Q int32
	var E, F, o, R, S, p, G, q, H, h, T, U int32
	_ = U
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if b != l1+J {
		h = 0
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	r = i << 2
	c = Fn2362(m, r+(i+3)&508+4)
	a = m.M
	if c == 0 {
		goto c
	}
	s = 1
	t = c + s
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(u)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(K)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j == u {
		goto d
	}
	v = 4
	base.MemoryCopy(m, c+r+v, b+j<<2+v, j)
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d == 0 {
		goto b
	}
	w = d & 3
	if uint32(d) < 4 {
		B = 0
		goto e
	}
	e = 0
f:
	f = c + e
	x = 4
	g = b + e
	L = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = L
	y = 8
	N = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = N
	z = 12
	O = *(*int32)(unsafe.Add(a, uint32(g+z)))
	*(*int32)(unsafe.Add(a, uint32(f+z))) = O
	k = 16
	P = *(*int32)(unsafe.Add(a, uint32(g+k)))
	*(*int32)(unsafe.Add(a, uint32(f+k))) = P
	A = e + k
	if d<<2&1008 != A {
		e = A
		goto f
	}
	if w == 0 {
		goto b
	}
	B = d & 252
e:
	C = B<<2 + 4
	l = b + C
	n = c + C
	D = w
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	E = 4
	F = D + -1
	if F != 0 {
		l = l + E
		n = n + E
		D = F
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = c
	o = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+16)))
	p = l1 + S
	*(*uint8)(unsafe.Add(a, uint32(p+3))) = uint8(o)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G == o {
		h = o
		goto a
	}
	q = 0
	H = G << 2
	if H == q {
		h = q
		goto a
	}
	base.MemoryFill(m, p+4, int32(0), H)
	h = q
a:
	return h
c:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = Fn1132(m, T)
	a = m.M
	return -1
}
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, ad, w, ae, x, af, o, y, ag, d, ah, i, z, ai, A, B int32
	var p, j, f, aj, C, D, E, F, g, ak, al, am, q, an, r, G int32
	var H, ao, I, J, s, ap, e, K, aq, L, ar, N, as, at, au, O int32
	var P, av, aw, Q, R, S, b, T, U, ax, ay, az, aA, V, k, aB int32
	var t, W, c, aC, u, X, l, Y, Z, aa, ab, v, ac, aD, aE, n int32
	_, _, _, _ = aj, as, ay, aB
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ad != 20193444 {
		goto i
	}
	if 1073741823 < h {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
j:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
k:
	ae = Fn1805(m, l0, l1, l3, l2)
	a = m.M
	o = ae
l:
	if o != 0 {
		n = o
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
m:
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ah == i {
		goto n
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	p = z
	j = int32(1) << (uint(z) % 32)
o:
	if 28 < uint32(p) {
		goto p
	}
	f = Fn2362(m, int32(4)<<(uint(p)%32))
	a = m.M
	if f != 0 {
		goto q
	}
p:
	aj = Fn4137(m)
	a = m.M
	e = -1
c:
	m.G0 = d + 16
	if -1 < e {
		goto r
	}
	K = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if L == K {
		N = K
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ar
s:
	if N == 0 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[27]))
		au = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4107(m, au, at, l1)
		a = m.M
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	if P != 0 {
		goto d
	}
	Fn2144(m, l1)
	a = m.M
d:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aA + 88
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = az
	aB = Fn1813(m, l0, l1, l3)
	a = m.M
	if k == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	W = t + 88
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	if c != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = k
e:
	return -1
b:
	return n
i:
	if 1073741823 < h {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
u:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + 1
v:
	af = Fn1806(m, l0, l1, l3, l2)
	a = m.M
	o = af
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	if v != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = b
y:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = b
	ac = l0 + 52
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(aE+e<<2))) = b
	n = 0
	goto b
r:
	av = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+e<<2)))
	if aw == 0 {
		goto z
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		n = Q
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	if S != 0 {
		n = Q
		goto b
	}
	Fn2144(m, l1)
	a = m.M
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	s = Fn1781(m, l0, l1, l3, d+12)
	a = m.M
	if s != -1 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J+16)))
	e = ap
	goto c
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	B = int32(1) << (uint(A) % 32)
	if ai == B {
		J = i
		goto f
	}
	p = A
	j = B
	goto o
q:
	C = 1
	if C < j {
		goto B
	}
	D = C
C:
	E = D << 2
	if E == 0 {
		goto D
	}
	base.MemoryFill(m, f, int32(0), E)
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if F == 0 {
		goto g
	}
	g = F
E:
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	q = Fn1781(m, l0, al, ak, d+8)
	a = m.M
	if q != -1 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(am+16)))
	r = an
G:
	if -1 < r {
		goto H
	}
	Fn2365(m, f)
	a = m.M
	e = -1
	goto c
B:
	D = j
	goto C
g:
	H = l0 + 40
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn2365(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = j
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = I
	J = I
	goto f
F:
	r = q | q>>31
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(f+r<<2))) = g
	G = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if G != 0 {
		g = G
		goto E
	}
	goto g
A:
	e = s | s>>31
	goto c
z:
	b = Fn2362(m, 16)
	a = m.M
	if b != 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	if U != 0 {
		goto h
	}
	Fn2144(m, l1)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = Fn1132(m, ax)
	a = m.M
	goto d
a:
	goto e
t:
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aC == 0 {
		goto I
	}
	u = t + 88
	X = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	Fn1104(m, c, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	if l == X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(t+88))) = k
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = b
	goto y
}
func Fn1960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, y, e, l, z, n, o, h, f, c, A, B, p, q, r int32
	var s, d, C, D, E, i, F, j, t, u, G, v, w, k, H, g int32
	_ = B
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if y == e {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	h = l
	f = int32(1) << (uint(l) % 32)
e:
	if 28 < uint32(h) {
		goto f
	}
	c = Fn2362(m, int32(4)<<(uint(h)%32))
	a = m.M
	if c != 0 {
		goto g
	}
f:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn1132(m, A)
	a = m.M
	g = -1
a:
	m.G0 = b + 16
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = Fn1781(m, l0, l1, l2, b+12)
	a = m.M
	if k != -1 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+16)))
	g = H
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	o = int32(1) << (uint(n) % 32)
	if z == o {
		w = e
		goto b
	}
	h = n
	f = o
	goto e
g:
	p = 1
	if p < f {
		goto i
	}
	q = p
j:
	r = q << 2
	if r == 0 {
		goto k
	}
	base.MemoryFill(m, c, int32(0), r)
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if s == 0 {
		goto c
	}
	d = s
l:
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	i = Fn1781(m, l0, D, C, b+8)
	a = m.M
	if i != -1 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+16)))
	j = F
n:
	if -1 < j {
		goto o
	}
	Fn2365(m, c)
	a = m.M
	g = -1
	goto a
i:
	q = f
	goto j
c:
	u = l0 + 40
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn2365(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = f
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = v
	w = v
	goto b
m:
	j = i | i>>31
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c+j<<2))) = d
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if t != 0 {
		d = t
		goto l
	}
	goto c
h:
	g = k | k>>31
	goto a
}
func Fn2020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	p = Fn2019(m, g, o, l7, l8, l9)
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
	B = Fn2019(m, y, A, l7, l8, l9)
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
	t = Fn2019(m, h, i, l7, l8, l9)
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
	H = Fn2019(m, G, j, l7, l8, l9)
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
func Fn2071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if A == 1 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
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
	k = Fn3064(m, 17029688, d)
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
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = m.T0[P].(func(*base.Module, int32, int32) int32)(m, Q, al)
	a = m.M
	c = am
	goto a
}
func Fn2126(m *base.Module, l0 int32, l1 int32) int32 {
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
	if ap != 20198044 {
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
	L = 20277972
	g = n + 12
	x = Fn1799(m, b, L, g)
	a = m.M
	if x < 1 {
		i = x
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if at != 20187136 {
		i = x
		goto a
	}
	N = Fn4805(m)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = Fn1543(m, N, au)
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
	Fn2144(m, o)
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
	az = Fn850(m, j, d, A, A, A)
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
	Fn2144(m, D)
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
	Fn2144(m, b)
	a = m.M
	w = f
d:
	m.G0 = n + 16
	return w
k:
	K = Fn2167(m, l0, 20277904)
	a = m.M
	if K != 0 {
		b = K
		goto g
	}
	w = 0
	goto d
l:
	al = 0
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = Fn4103(m, aO, 16782876, al)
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
	if E == 20193232 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if aI&536870912 != 0 {
		goto e
	}
	aJ = Fn2627(m, E, 20193232)
	a = m.M
	if aJ != 0 {
		goto e
	}
s:
	Fn4147(m, 16960634, 3817)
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
	Q = Fn1550(m, N, o, L, b)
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
	Fn2144(m, y)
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
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aC = Fn4108(m, j, W, 16878702, c+16)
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
	Fn2144(m, k)
	a = m.M
i:
	C = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	aF = Fn4133(m, j, Z, 16797469, c+48)
	a = m.M
	h = C
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	aD = Fn4108(m, j, W, 16878656, c)
	a = m.M
	h = B
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	aG = Fn4133(m, j, Z, 16797426, c+32)
	a = m.M
	h = C
	goto b
e:
	F = 0
	G = b + 8
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	ad = Fn1558(m, ac)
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
	Fn2144(m, l)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = Fn1558(m, ah)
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
	aL = Fn1785(m, b, e+12, e+8, u, u)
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
	aN = Fn1785(m, b, e+12, e+8, ak, ak)
	a = m.M
	if aN != 0 {
		H = H + 4
		goto C
	}
B:
	v = l
	goto f
}
func Fn2143(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, g, D, ai, E, q, aj, b, F, ak, G, r, al, am, H int32
	var an, I, s, ao, ap, t, J, aq, K, u, ar, as, L, v, N, at int32
	var w, au, av, aw, ax, j, k, l, ay, f, az, n, aA, aB, O, P int32
	var aC, aD, aE, x, Q, aF, y, R, S, T, aG, aH, aI, U, aJ, aK int32
	var e, aL, V, W, aM, aN, aO, aP, aQ, aR, aS, h, z, aT, aU, aV int32
	var X, Y, Z, aW, aX, aY, aZ, a0, a1, aa, o, ab, ac, a2, a3, p int32
	var d, a4, i, ad, ae, a5, A, af, a6, B, a7, C, a8, a9, ag, ba int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, ao, ap, ar, au, av, aw, aO, aS, aY, aZ, a6, a9, ba
	ah = m.G0
	c = ah - 80
	m.G0 = c
	if uint32(l0) < 256 {
		goto a
	}
	if l0 == -842150451 {
		goto a
	}
	if l0 == -572662307 {
		goto a
	}
	if l0 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l0) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(g) < 256 {
		goto a
	}
	if g == -842150451 {
		goto a
	}
	if g == -572662307 {
		goto a
	}
	if g == -33686019 {
		goto a
	}
	if uint32(g) < 4294967040 {
		goto k
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	D = *(*int32)(unsafe.Add(a, _consts[28]))
	ai = m.G0
	E = 16
	q = ai - E
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	aj = Fn12717(m, D, 17056440, c)
	a = m.M
	m.G0 = q + E
	ag = D
l:
	ba = Fn12620(m, ag)
	a = m.M
	m.G0 = c + 80
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	F = c + 64
	ak = m.G0
	G = 16
	r = ak - G
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	al = Fn12717(m, b, 17054771, F)
	a = m.M
	m.G0 = r + G
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = am
	H = c + 48
	an = m.G0
	I = 16
	s = an - I
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = H
	ao = Fn12717(m, b, 17055587, H)
	a = m.M
	m.G0 = s + I
	ap = Fn12620(m, b)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	J = c + 32
	aq = m.G0
	K = 16
	u = aq - K
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	ar = Fn12717(m, b, 17054793, J)
	a = m.M
	m.G0 = u + K
	if t == 0 {
		L = 16986575
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(t+12)))
	L = as
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	v = 16
	N = c + v
	at = m.G0
	w = at - v
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	au = Fn12717(m, b, 17054577, N)
	a = m.M
	m.G0 = w + v
	av = Fn12646(m, 17053026, 18, 1, b)
	a = m.M
	aw = Fn12620(m, b)
	a = m.M
	ax = 0
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	if j != 0 {
		goto n
	}
	k = Fn2358(m, 8)
	a = m.M
	if k == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	l = Fn4820(m, k)
	a = m.M
	Fn2361(m, k)
	a = m.M
	if l == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	f = Fn4780(m, ay, 4)
	a = m.M
	if f == 0 {
		goto o
	}
	az = Fn5115(m)
	a = m.M
	n = f + 16
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aA | 2
	*(*int32)(unsafe.Add(a, uint32(f+108))) = az
	aB = 0
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	if O == aB {
		goto p
	}
	P = O + 16
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aC & -9
p:
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = f
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aE | 8
	*(*int32)(unsafe.Add(a, uint32(f+100))) = aD
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30]))) = Q + -1
	if Q != 1 {
		goto q
	}
	Fn4675(m, x+114852)
	a = m.M
q:
	Fn2361(m, l)
	a = m.M
	y = f
r:
	Fn4273(m, y)
	a = m.M
	R = 1
	S = y
s:
	T = S + 100
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	U = aI + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aH
	aK = m.G0
	e = aK - 16
	m.G0 = e
	aL = Fn6923(m)
	a = m.M
	if aL != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V+788)))
	if uint32(W) <= uint32(e) {
		goto f
	}
	if uint32(e) < uint32(W+-16384) {
		goto f
	}
	aM = Fn3723(m, V, 16799826)
	a = m.M
	if aM != 0 {
		goto b
	}
f:
	Fn12616(m, b)
	a = m.M
	if l0 != 0 {
		goto t
	}
	aN = Fn4272(m)
	a = m.M
	aO = Fn12646(m, 16998195, 5, 1, b)
	a = m.M
	Fn4273(m, aN)
	a = m.M
g:
	aW = Fn12619(m, b)
	a = m.M
	if aW != 0 {
		goto h
	}
b:
	m.G0 = e + 16
	aZ = Fn12620(m, b)
	a = m.M
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = a1 + 88
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ
	if o == a0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
c:
	a2 = 0
	a3 = m.G0
	p = a3 - 16
	m.G0 = p
	d = *(*int32)(unsafe.Add(a, _consts[29]))
	if d == a2 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != a4 {
		goto v
	}
	i = d + 100
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	Fn4760(m, d)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a5 + -1
	A = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	*(*int32)(unsafe.Add(a, _consts[11])) = A
	Fn4763(m, d, 1, A)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if d != af+114856 {
		goto x
	}
	base.MemoryCopy(m, d, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(af+3700))) = d
d:
	m.G0 = p + 16
	B = 10
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == a7 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C == a8 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 1
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(B)
y:
	ag = b
	goto l
o:
	Fn4734(m, 16916036, 16955695)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn5116(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == aF {
		R = ax
		S = j
		goto s
	}
	y = j
	goto r
h:
	aX = *(*int32)(unsafe.Add(a, _consts[31]))
	aY = Fn4141(m, aX)
	a = m.M
	Fn12616(m, b)
	a = m.M
	goto b
t:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < aP) {
		aQ = Fn4272(m)
		a = m.M
		aR = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
		*(*int32)(unsafe.Add(a, uint32(e))) = aR
		aS = Fn12634(m, b, 16997898, e)
		a = m.M
		Fn4273(m, aQ)
		a = m.M
		goto g
	}
	h = Fn2153(m, l0)
	a = m.M
	if h == 0 {
		goto b
	}
	z = Fn3114(m, h, e+12)
	a = m.M
	if z != 0 {
		goto z
	}
	X = 1
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if z == 0 {
		goto b
	}
	if X == 0 {
		goto h
	}
	goto g
z:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = Fn12646(m, z, 1, aT, b)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = base.B2i32(aU == aV)
	goto A
v:
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	Fn4738(m, 16915629, 16901368, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if R != 1 {
		goto d
	}
	a6 = Fn4272(m)
	a = m.M
	goto d
x:
	Fn2361(m, d)
	a = m.M
	goto d
i:
	a9 = Fn12636(m, b, B)
	a = m.M
	goto y
}
func Fn2155(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, j, u, k, N, O, P, e, Q, v, w, p, n, R, x, b int32
	var S, h, y, T, U, z, q, V, l, i, W, c, o, X, r, A int32
	var Y, Z, aa, B, C, s, D, ab, ac, g, f, E, F, ad, ae, t int32
	var af, ag, G, H, I, ah, J, ai, K, aj, d int32
	_, _, _, _, _ = Y, Z, ab, ac, ag
	L = m.G0
	j = L - 16
	m.G0 = j
	if l0 != 0 {
		goto g
	}
	u = 16998968
	k = Fn12685(m, u)
	a = m.M
	if uint32(k) < 2147483631 {
		goto h
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, O, 16900434)
	a = m.M
	n = N
c:
	d = n
a:
	m.G0 = j + 16
	return d
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R != 20154224 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	d = l0
	goto a
h:
	switch k {
	case 0:
		p = 20268832
		goto d
	case 1:
		goto j
	default:
	}
	e = Fn2372(m, k+17)
	a = m.M
	if e != 0 {
		goto k
	}
	Q = Fn4137(m)
	a = m.M
	n = Q
	goto c
d:
	n = p
	goto c
j:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	n = P*24 + 20268852
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = v + 1
l:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = k
	w = k + 1
	if w == 0 {
		p = e
		goto d
	}
	base.MemoryCopy(m, e+16, u, w)
	p = e
	goto d
i:
	b = Fn2628(m, l0, 20277300)
	a = m.M
	if b == 0 {
		goto m
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y+85))))
	if T&8 == S {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(y+28)))
	z = *(*int32)(unsafe.Add(a, uint32(b+U)))
	if z != 0 {
		goto o
	}
n:
	q = 0
	V = Fn850(m, h, b, q, q, q)
	a = m.M
	f = V
p:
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
	if f != 0 {
		goto q
	}
	d = 0
	goto a
m:
	I = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if J == I {
		K = I
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = ai
r:
	if K == 0 {
		goto s
	}
	d = 0
	goto a
o:
	l = 0
	i = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, l, l, l)
	a = m.M
	W = m.G0
	c = W - 64
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto t
	}
	if o == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if X != 0 {
		g = 0
		goto b
	}
u:
	r = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if b == r {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	Y = Fn4108(m, h, A, 16878702, c+16)
	a = m.M
	g = r
b:
	m.G0 = c + 64
	f = g
	goto p
t:
	if o == 0 {
		g = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aa == 0 {
		g = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if b == s {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	ab = Fn4133(m, h, D, 16797469, c+48)
	a = m.M
	g = s
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Z = Fn4108(m, h, A, 16878656, c)
	a = m.M
	g = r
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	ac = Fn4133(m, h, D, 16797426, c+32)
	a = m.M
	g = s
	goto b
q:
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&8 != 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	t = 0
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = Fn4103(m, af, 16973809, j)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		d = t
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		d = t
		goto a
	}
	Fn2144(m, f)
	a = m.M
	d = t
	goto a
s:
	aj = Fn767(m, l0)
	a = m.M
	d = aj
	goto a
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	x = Fn12444(m, l0)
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
	T = *(*int32)(unsafe.Add(a, _consts[33]))
	if T != 0 {
		goto n
	}
	Fn2216(m, 20205384)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	if U != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[35]))
	if V != 0 {
		goto o
	}
	Fn2216(m, 20205344)
	a = m.M
o:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	if X == W {
		goto d
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
	if Z < Y {
		goto c
	}
	aa = 0
	I = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = I + 1
	ab = *(*int32)(unsafe.Add(a, _consts[37]))
	if ab < I {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	Fn2217(m, 17052964, 17059022, b)
	a = m.M
d:
	m.G0 = t + 16
m:
	ac = 0
	aj = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = aj + 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == ac {
		g = f
		goto a
	}
	ad = 0
	ak = *(*int64)(unsafe.Add(a, _consts[40]))
	h = base.I64_extend_i32_u(l0)
	u = ak + h
	*(*int64)(unsafe.Add(a, _consts[40])) = u
	al = *(*int64)(unsafe.Add(a, _consts[41]))
	i = al
p:
	if u <= i {
		goto q
	}
	ae = 0
	j = *(*int64)(unsafe.Add(a, _consts[41]))
	if j == i {
		goto r
	}
	J = j
s:
	*(*int64)(unsafe.Add(a, _consts[41])) = J
	if j != i {
		i = j
		goto p
	}
q:
	af = 0
	am = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[42])) = am + h
	if l2 == af {
		g = f
		goto a
	}
	ag = 0
	an = *(*int64)(unsafe.Add(a, _consts[43]))
	v = an + h
	*(*int64)(unsafe.Add(a, _consts[43])) = v
	ao = *(*int64)(unsafe.Add(a, _consts[44]))
	k = ao
t:
	if v <= k {
		goto u
	}
	ah = 0
	l = *(*int64)(unsafe.Add(a, _consts[44]))
	if l == k {
		goto v
	}
	K = l
w:
	*(*int64)(unsafe.Add(a, _consts[44])) = K
	if l != k {
		k = l
		goto t
	}
u:
	ai = 0
	ap = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, _consts[45])) = ap + h
	g = f
	goto a
f:
	c = l1
	goto g
h:
	o = Fn12444(m, 0)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	q = Fn12444(m, F)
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
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn2314(m, l0, l1, l2, l3, d+12)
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
								z = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
									J = *(*int64)(unsafe.Add(a, _consts[47]))
									*(*int64)(unsafe.Add(a, _consts[47])) = J + base.I64_extend_i32_u(B)
									K = *(*int64)(unsafe.Add(a, _consts[48]))
									*(*int64)(unsafe.Add(a, _consts[48])) = K + 1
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
func Fn2317(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[28]))
	l = *(*int32)(unsafe.Add(a, _consts[49]))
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if q != 0 {
		goto h
	}
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(D)
h:
	if q^1 == 0 {
		c = C
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	if r != 0 {
		goto i
	}
	s = 989
j:
	m.T0[s].(func(*base.Module, int32, int32))(m, p, F)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(G)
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if v != 0 {
		goto m
	}
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(L)
m:
	if v^1 == 0 {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	if w != 0 {
		goto n
	}
	x = 989
o:
	m.T0[x].(func(*base.Module, int32, int32))(m, u, O)
	a = m.M
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(P)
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
func Fn2412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, x, y, i, j, b, k, z, A, l, g, n, o, p, q, B int32
	var C, r, D, E, e, F, h, s, t, c, u, v, w, d int32
	f = 0
	x = Fn2162(m, l1, 20252432, f)
	a = m.M
	switch x + 1 {
	case 0:
		d = f
		goto a
	default:
	case 2:
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		b = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
c:
	k = Fn2162(m, b, 20252432, 0)
	a = m.M
	if k != 0 {
		l = k
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = Fn2162(m, b, z, 5)
	a = m.M
	l = A
f:
	switch l + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r != 20252448 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = Fn531(m, D, b)
	a = m.M
	c = E
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		d = c
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		d = c
		goto a
	}
	w = c
j:
	Fn2144(m, b)
	a = m.M
	d = w
a:
	return d
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn531(m, y, l1)
	a = m.M
	if i != 0 {
		b = i
		goto c
	}
	d = f
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn4116(m, C, 16929394)
	a = m.M
	return B
g:
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		d = g
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o == 0 {
		w = g
		goto j
	}
	d = g
	goto a
i:
	e = Fn532(m, b, r)
	a = m.M
	if e == 0 {
		c = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Fn531(m, F, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		c = h
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		c = h
		goto b
	}
	Fn2144(m, e)
	a = m.M
	c = h
	goto b
}
func Fn2425(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn532(m, N, O)
	a = m.M
	if g == d {
		f = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Fn531(m, P, g)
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
	Fn2144(m, g)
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
	w = Fn2416(m, 20211424, l, h, n)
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
	Fn2144(m, o)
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
	Fn2144(m, h)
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
	Fn2144(m, p)
	a = m.M
	f = d
a:
	m.G0 = c + 16
	return f
i:
	D = 20292644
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
	X = Fn508(m, W, D, i+12)
	a = m.M
	if X != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn4111(m, Y, D)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	K = 16985061
	q = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	j = Fn4648(m, K, q)
	a = m.M
	if j < q {
		k = q
		goto b
	}
	if j != 0 {
		goto o
	}
	k = 20198636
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
		ac = Fn4649(m, b+8, b+4)
		a = m.M
		k = ac
		goto b
	}
	ad = Fn4650(m, b+8, b+4, 0, j)
	a = m.M
	k = ad
	goto b
}
func Fn2534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = 20199428
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ap != 20214992 {
		b = z
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aq != 20214992 {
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
	A = 20150616
	B = *(*int32)(unsafe.Add(a, _consts[57]))
	if 1073741823 < B {
		b = A
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = B + 1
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
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	if l == at {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))) = av + -1
	Fn2197(m, l)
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
	N = *(*int32)(unsafe.Add(a, _consts[11]))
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
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	if p == aC {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56]))) = aE + -1
	Fn2197(m, p)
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
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2144(m, c)
	a = m.M
	b = j
	goto a
b:
	C = 20150632
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < D {
		b = C
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = D + 1
	b = C
	goto a
s:
	c = 0
	goto c
h:
	F = Fn4222(m, 20216096, E)
	a = m.M
	if F != 0 {
		e = F
		goto i
	}
	goto s
r:
	y = Fn2159(m, c, g, l2)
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
	Fn2144(m, c)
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
	Fn2144(m, g)
	a = m.M
	b = y
	goto a
f:
	g = 0
	goto d
m:
	V = Fn4222(m, 20216096, U)
	a = m.M
	if V != 0 {
		f = V
		goto n
	}
	goto f
	goto f
}
func Fn2728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2144(m, b)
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
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = *(*int32)(unsafe.Add(a, uint32(k+180)))
	C = ae + -1
	s = ad + C*28
	D = s + 91548
	if 10 < uint32(C) {
		goto r
	}
	E = s + 97240
s:
	af = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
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
	if v == 20193232 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ah&536870912 != 0 {
		goto b
	}
	ai = Fn2627(m, v, 20193232)
	a = m.M
	if ai != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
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
	Fn2144(m, b)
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
	if aj != 20225472 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if H != -1 {
		R = H
		goto i
	}
y:
	I = Fn2165(m, l2)
	a = m.M
	if I != -1 {
		R = I
		goto i
	}
	f = Fn4125(m)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f+4)))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	if ak == J {
		goto z
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto g
i:
	ao = Fn1781(m, t, l2, R, d+12)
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
	if K != 20193232 {
		goto B
	}
	N = 17036955
	O = J
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	an = Fn4103(m, O, N, d)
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
	Fn2144(m, f)
	a = m.M
	goto c
B:
	al = Fn2627(m, K, 20193232)
	a = m.M
	if al != 0 {
		goto D
	}
	L = 17036996
E:
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	N = L
	O = am
	goto C
D:
	L = 17036955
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
func Fn2755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16966590
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
			g = -1
			h = b + 32
			y = m.G0
			i = 16
			d = y - i
			m.G0 = d
			z = *(*int32)(unsafe.Add(a, _consts[0]))
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
			A = Fn5018(m, z, 16965161, 16984598, h)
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
							Fn2144(m, f)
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
					E = *(*int32)(unsafe.Add(a, _consts[8]))
					F = Fn4103(m, E, 17046244, b+16)
					a = m.M
					c = g
				}
			}
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16966590
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
			w = *(*int32)(unsafe.Add(a, _consts[8]))
			x = Fn4103(m, w, 17047038, b+48)
			a = m.M
			c = -1
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16966590
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
		s = *(*int32)(unsafe.Add(a, _consts[8]))
		t = Fn4103(m, s, 17046949, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 64
	return c
}
func Fn2977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Y = Fn1341(m, l0)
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
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if v == u {
		w = u
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = ae
h:
	af = Fn4118(m, w, ac)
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
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = Fn4103(m, ah, 16975170, c+32)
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
	b = Fn5197(m, Y, am, D, int32(uint32(an)>>1)&E, F)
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
	at = Fn3006(m, l4, b, f)
	a = m.M
	if R < at {
		goto e
	}
	Fn2365(m, b)
	a = m.M
	d = R
	goto a
i:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = 0
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if !(A < aj) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
		*(*int32)(unsafe.Add(a, uint32(c))) = A
		ak = Fn4103(m, z, 16975113, c)
		a = m.M
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	al = Fn4103(m, z, 16975060, c+16)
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
	Fn2365(m, b)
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
	U = T*24 + 20302276
s:
	n = U
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	if n != 0 {
		goto e
	}
	Fn2365(m, b)
	a = m.M
	d = B
	goto a
q:
	h = Fn3042(m, f, 127)
	a = m.M
	if h != 0 {
		goto t
	}
	n = 0
	goto f
r:
	U = T<<5 + 20301252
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
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, p, B, S, g, h, C, i, c, q, D, T, E, U, d, V int32
	var F, G, H, j, r, k, s, I, W, J, X, e, Y, K, L, N int32
	var l, t, n, u, O, Z, P, aa, f, ab, Q, R, v, o, w, ac int32
	var ad, ae, x, y, z, A int32
	_ = ae
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p&32 == 0 {
		goto h
	}
	if p&64 != 0 {
		goto i
	}
	B = 28
j:
	g = l0 + B
k:
	if b < l2 {
		goto l
	}
	y = 0
	z = b
	A = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	return A
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g = S
	goto k
i:
	B = 20
	goto j
l:
	h = l2 - b
	switch int32(uint32(p)>>2)&7 + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	N = 0
	l = N
	t = g + b<<2
	n = N
o:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	O = -1
	if 1114111 < uint32(u) {
		f = O
		goto e
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(u)>>6)&67108862)+uint32(_consts[60]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<8|u&127<<1)+uint32(_consts[61]))))
	if uint32((P+-16)&65535) < 65526 {
		f = O
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[62]))))
	f = aa
e:
	if f < 0 {
		v = l
		o = n
		goto a
	}
	ab = base.I32_div_u_s(f^2147483647, int32(10))
	if ab < l {
		w = n
		goto b
	}
	Q = f + l*10
	R = n + 1
	if h == R {
		x = Q
		goto c
	}
	l = Q
	t = t + 4
	n = R
	goto o
c:
	y = x
	z = l2
	A = h
	goto d
b:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4103(m, ad, 16901717, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + w
	return -1
a:
	y = v
	z = b + o
	A = o
	goto d
n:
	H = 0
	j = H
	r = g + b<<1
	k = H
p:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	I = -1
	if 1114111 < uint32(s) {
		e = I
		goto f
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>6)&67108862)+uint32(_consts[60]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(W<<8|s&127<<1)+uint32(_consts[61]))))
	if uint32((J+-16)&65535) < 65526 {
		e = I
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[62]))))
	e = X
f:
	if e < 0 {
		v = j
		o = k
		goto a
	}
	Y = base.I32_div_u_s(e^2147483647, int32(10))
	if Y < j {
		w = k
		goto b
	}
	K = e + j*10
	L = k + 1
	if h != L {
		j = K
		r = r + 2
		k = L
		goto p
	}
	x = K
	goto c
m:
	C = 0
	i = C
	c = C
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g+b+c))))
	D = -1
	if 1114111 < uint32(q) {
		d = D
		goto g
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>6)&67108862)+uint32(_consts[60]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(T<<8|q&127<<1)+uint32(_consts[61]))))
	if uint32((E+-16)&65535) < 65526 {
		d = D
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(E<<4)+uint32(_consts[62]))))
	d = U
g:
	if d < 0 {
		v = i
		o = c
		goto a
	}
	V = base.I32_div_u_s(d^2147483647, int32(10))
	if V < i {
		w = c
		goto b
	}
	F = d + i*10
	G = c + 1
	if h != G {
		i = F
		c = G
		goto q
	}
	x = F
	goto c
}
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, c, d, o, p, I, q, J, K, f, r, s, e, i, L, N int32
	var t, O, u, P, v, Q, w, g, x, y, z, A, B, R, h, C int32
	var S, T, j, U, k, D, E, V, W, l, X, Y, n, F, G, b int32
	_ = Y
	H = m.G0
	c = H - 16
	m.G0 = c
	d = Fn1648(m, l0)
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
	if p == 20190240 {
		goto f
	}
	if p != 20193232 {
		goto g
	}
f:
	I = Fn1799(m, l1, d, o)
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
	Fn2144(m, d)
	a = m.M
d:
	if f == 0 {
		b = 20198636
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto h
	}
	i = 0
	L = *(*int32)(unsafe.Add(a, _consts[63]))
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if t == i {
		u = i
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = O
i:
	P = Fn4118(m, u, L)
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
	Fn2144(m, g)
	a = m.M
c:
	b = 20198636
	goto a
g:
	q = Fn504(m, l1, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if q != 0 {
		f = 1
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[27]))
	K = Fn4122(m, J)
	a = m.M
	if K == 0 {
		f = -1
		goto b
	}
	Fn4127(m)
	a = m.M
	f = 0
	goto b
h:
	z = 20198636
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
	C = Fn1653(m, e, h+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if S == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, T, 16900847)
	a = m.M
k:
	m.G0 = h + 16
	if uint32(C) < 256 {
		goto l
	}
	j = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, U, 17038141)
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
	Fn2144(m, k)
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
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = Fn4103(m, X, 16848290, c)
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
	Fn2144(m, n)
	a = m.M
	b = l
	goto a
l:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = V
	goto a
}
func Fn3150(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, H, I, r, i, J, K, L, N, s, d, t, O, P, Q int32
	var e, R, u, v, S, T, c, w, x, U, l, n, y, V, j, z int32
	var g, o, p, W, X, Y, b, h, A, f, B, Z, C, aa, k, q int32
	var D, ab, E int32
	_, _ = H, L
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&16 == 0 {
		H = 0
		I = m.G0
		r = 16
		i = I - r
		m.G0 = i
		*(*int32)(unsafe.Add(a, uint32(i))) = 16960939
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = 9518
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		K = *(*int32)(unsafe.Add(a, _consts[7]))
		L = Fn4108(m, J, K, 16879944, i)
		a = m.M
		m.G0 = i + r
		return 0
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if N&64 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		E = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	return l0
d:
	return E
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto k
	}
	c = 20275416
b:
	if c == 0 {
		return 0
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if w&32 == 0 {
		goto l
	}
	if w&64 != 0 {
		goto m
	}
	x = 28
n:
	l = c + x
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n&32 == 0 {
		goto p
	}
	if n&64 != 0 {
		goto q
	}
	y = 28
r:
	j = l0 + y
s:
	if d < 1 {
		goto e
	}
	z = 0
	g = z
	o = z
	p = j
t:
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+o)))
	b = Y
f:
	if 126 < uint32(b) {
		goto w
	}
	q = b
g:
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(q)
	D = g + 1
	if d != D {
		g = D
		o = o + 4
		p = p + 2
		goto t
	}
e:
	E = c
	goto d
k:
	t = 1
	if !(-1 < d) {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, P, 16786371)
		a = m.M
		c = O
		goto b
	}
	if !(uint32(d) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(t))%32)))) {
		Q = Fn4137(m)
		a = m.M
		c = Q
		goto b
	}
	e = Fn2372(m, 20+t*(d+1))
	a = m.M
	if e == 0 {
		R = Fn4137(m)
		a = m.M
		c = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < u {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = u + 1
x:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	v = e + 16
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = S&-256 | 4 | 64 | 32
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e+20+d))) = uint8(T)
	c = e
	goto b
l:
	U = *(*int32)(unsafe.Add(a, uint32(c+28)))
	l = U
	goto o
m:
	x = 20
	goto n
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	j = V
	goto s
q:
	y = 20
	goto r
y:
	ab = 63
	*(*uint16)(unsafe.Add(a, uint32(l+g))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g + 1
	goto e
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	b = X
	goto f
u:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j+g))))
	b = W
	goto f
w:
	if b == 127 {
		goto z
	}
	h = 1
	if 5759 < b {
		goto A
	}
	A = b + -9
	if 23 < uint32(A) {
		goto h
	}
	if int32(1)<<(uint(A)%32)&16252959 == 0 {
		goto h
	}
	f = h
a:
	if f != 0 {
		q = 32
		goto g
	}
z:
	B = -1
	if 1114111 < uint32(b) {
		k = B
		goto i
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<8|b&127<<1)+uint32(_consts[61]))))
	if uint32((C+-16)&65535) < 65526 {
		k = B
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[62]))))
	k = aa
i:
	if k < 0 {
		goto y
	}
	q = k + 48
	goto g
c:
	f = 0
	goto a
h:
	if b == 133 {
		f = h
		goto a
	}
	if b == 160 {
		f = h
		goto a
	}
	goto c
A:
	switch b + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		f = h
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto c
	default:
	}
	if b == 5760 {
		f = h
		goto a
	}
	if b == 12288 {
		f = h
		goto a
	}
	goto c
	goto c
}
func Fn3215(m *base.Module, l0 int32) int32 {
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
	x = l<<5 + 20301252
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
	Fn2144(m, e)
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
	P = Fn4137(m)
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
	x = l*24 + 20302276
	goto o
v:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, W, 16786321)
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
	b = Fn2372(m, h+g*2)
	a = m.M
	if b == 0 {
		Q = Fn4137(m)
		a = m.M
		c = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = D + 1
w:
	Fn2197(m, b)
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
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, v, h, E, w, x, k, al, am, an, e, ao, ap, aq int32
	var F, ar, b, as, o, at, p, au, G, q, av, y, i, H, I, J int32
	var K, z, L, N, O, A, P, Q, aw, l, R, ax, ay, S, T, r int32
	var az, aA, aB, f, aC, aD, aE, U, aF, c, aG, s, aH, t, aI, V int32
	var u, aJ, B, j, W, X, Y, Z, C, aa, ab, ac, D, ad, ae, aK int32
	var n, af, aL, aM, aN, ag, ah, ai, aO, g int32
	_, _ = ar, aF
	aj = m.G0
	d = aj - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	v = ak + l2
f:
	h = 0
	E = Fn4244(m, l1, l2, h, l3, 20226516, h, 2, h, h, d+8)
	a = m.M
	if E == h {
		g = h
		goto a
	}
	w = E
	x = v
h:
	if x != 0 {
		goto i
	}
	ag = 0
j:
	ah = 0
	ai = ag
k:
	aO = Fn3093(m, l0, ai, ah)
	a = m.M
	g = aO
a:
	m.G0 = d + 16
	return g
g:
	if l1 == 0 {
		v = l2
		goto f
	}
	if 3 <= uint32(l2) {
		v = l2
		goto f
	}
	w = l1
	x = l2
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	if k != 0 {
		goto l
	}
	S = 0
m:
	T = 4
	r = *(*int32)(unsafe.Add(a, uint32(w+T)))
	az = *(*int32)(unsafe.Add(a, uint32(r+T)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&16 != 0 {
		goto n
	}
	aB = m.G0
	f = aB - 16
	m.G0 = f
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	if r != 20198636 {
		goto o
	}
	U = 16920033
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934178
	aF = Fn4103(m, aC, 16847981, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto a
l:
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&16 != 0 {
		goto q
	}
	an = m.G0
	e = an - 16
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	if k != 20198636 {
		goto r
	}
	F = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934178
	ar = Fn4103(m, ao, 16847981, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto a
q:
	b = Fn3114(m, k, d+4)
	a = m.M
	if b == 0 {
		goto t
	}
	if b&3 == 0 {
		i = b
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as != 0 {
		goto u
	}
	R = b - b
v:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == ax {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ay, 16867040)
	a = m.M
t:
	g = 0
	goto a
r:
	ap = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	F = aq
	goto s
w:
	if x == 1 {
		ag = b
		goto j
	}
	S = b
	goto m
c:
	R = l - b
	goto v
b:
	H = i + -5
	I = i + -4
x:
	J = 4
	K = H + J
	z = I + J
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = z
		goto x
	}
	O = K
	A = z
y:
	P = 1
	Q = O + P
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aw != 0 {
		O = Q
		A = A + P
		goto y
	}
	l = Q
	goto c
u:
	o = b + 1
	if o&3 == 0 {
		i = o
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 0 {
		l = o
		goto c
	}
	p = b + 2
	if p&3 == 0 {
		i = p
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 0 {
		l = p
		goto c
	}
	G = 3
	q = b + G
	if q&G == 0 {
		i = q
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if av == 0 {
		l = q
		goto c
	}
	y = b + 4
	if y&3 != 0 {
		l = y
		goto c
	}
	i = y
	goto b
n:
	c = Fn3114(m, r, d)
	a = m.M
	if c != 0 {
		goto z
	}
	g = 0
	goto a
o:
	aD = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	U = aE
	goto p
z:
	if c&3 == 0 {
		j = c
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG != 0 {
		goto A
	}
	af = c - c
B:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if af == aL {
		ah = c
		ai = S
		goto k
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aN, 16867040)
	a = m.M
	g = aM
	goto a
e:
	af = n - c
	goto B
d:
	W = j + -5
	X = j + -4
C:
	Y = 4
	Z = W + Y
	C = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = C
		goto C
	}
	ac = Z
	D = C
D:
	ad = 1
	ae = ac + ad
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aK != 0 {
		ac = ae
		D = D + ad
		goto D
	}
	n = ae
	goto e
A:
	s = c + 1
	if s&3 == 0 {
		j = s
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aH == 0 {
		n = s
		goto e
	}
	t = c + 2
	if t&3 == 0 {
		j = t
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aI == 0 {
		n = t
		goto e
	}
	V = 3
	u = c + V
	if u&V == 0 {
		j = u
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aJ == 0 {
		n = u
		goto e
	}
	B = c + 4
	if B&3 != 0 {
		n = B
		goto e
	}
	j = B
	goto d
}
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aO = Fn3034(m, V)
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
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<8|c&127<<1)+uint32(_consts[61]))))
	aF = a0
C:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[65]))))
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
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<8|c&127<<1)+uint32(_consts[61]))))
	af = aW
D:
	ag = af << 4
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[67]))))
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
	am = ai + 17144256 + o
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
	F = ap + ai + 17144256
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
	aU = Fn3029(m, c, N)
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
	aP = Fn3033(m, j)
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
	aS = Fn3034(m, ab)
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
	aN = Fn3034(m, S)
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
	aM = Fn3034(m, P)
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
	aT = Fn3033(m, l)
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
	aR = Fn3034(m, Z)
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
	aQ = Fn3034(m, X)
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
func Fn3288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, i, u, T, f, v, g, k, w, x, b, U, V, y, W, X int32
	var Y, z, Z, aa, ab, A, ac, l, B, n, C, D, c, ad, ae, E int32
	var af, ag, ah, F, ai, aj, ak, G, al, o, H, p, am, an, I, ao int32
	var q, ap, aq, J, ar, r, as, at, K, au, s, L, N, d, av, aw int32
	var O, ax, ay, az, P, aA, aB, aC, Q, aD, t, R, h, S, e int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j&32 == 0 {
		goto c
	}
	if j&64 != 0 {
		goto d
	}
	u = 28
e:
	f = l0 + u
f:
	v = int32(uint32(j)>>2) & 7
	g = 20150632
	switch i {
	case 0:
		e = g
		goto a
	case 1:
		goto g
	default:
	}
	if 1 <= i {
		goto h
	}
	h = 0
b:
	if h != 0 {
		goto i
	}
	S = 20150632
j:
	e = S
a:
	return e
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = T
	goto f
d:
	u = 20
	goto e
k:
	s = f
	L = i
	N = 0
l:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1114111 < uint32(d) {
		O = 0
		goto m
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<8|d&127<<1)+uint32(_consts[61]))))
	O = aw
m:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(O<<4)+uint32(_consts[65]))))
	if int32(uint32(ax)>>7)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(d) {
		P = 0
		goto n
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<8|d&127<<1)+uint32(_consts[61]))))
	P = az
n:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[65]))))
	if int32(uint32(aA)>>6)&1 != 0 {
		e = g
		goto a
	}
	if N != 0 {
		t = 1
		goto o
	}
	if 1114111 < uint32(d) {
		Q = 0
		goto p
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<8|d&127<<1)+uint32(_consts[61]))))
	Q = aC
p:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<4)+uint32(_consts[65]))))
	t = base.B2i32(int32(uint32(aD)>>3)&1 != 0)
o:
	R = L + -1
	if R != 0 {
		s = s + 4
		L = R
		N = t
		goto l
	}
	h = t
	goto b
g:
	switch v + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1114111 < uint32(r) {
		K = 0
		goto s
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>6)&67108862)+uint32(_consts[60]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<8|r&127<<1)+uint32(_consts[61]))))
	K = at
s:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[65]))))
	h = int32(uint32(au)>>3) & 1
	goto b
h:
	switch v + -1 {
	case 0:
		goto t
	case 1:
	default:
		goto k
	}
	n = f
	C = i
	D = 0
u:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 1114111 < uint32(c) {
		E = 0
		goto v
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<8|c&127<<1)+uint32(_consts[61]))))
	E = ae
v:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(E<<4)+uint32(_consts[65]))))
	if int32(uint32(af)>>7)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(c) {
		F = 0
		goto w
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|c&127<<1)+uint32(_consts[61]))))
	F = ah
w:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(F<<4)+uint32(_consts[65]))))
	if int32(uint32(ai)>>6)&1 != 0 {
		e = g
		goto a
	}
	if D != 0 {
		o = 1
		goto x
	}
	if 1114111 < uint32(c) {
		G = 0
		goto y
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<8|c&127<<1)+uint32(_consts[61]))))
	G = ak
y:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[65]))))
	o = base.B2i32(int32(uint32(al)>>3)&1 != 0)
x:
	H = C + -1
	if H != 0 {
		n = n + 2
		C = H
		D = o
		goto u
	}
	h = o
	goto b
t:
	k = f
	w = i
	x = 0
z:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 1114111 < uint32(b) {
		y = 0
		goto A
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<8|b&127<<1)+uint32(_consts[61]))))
	y = V
A:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[65]))))
	if int32(uint32(W)>>7)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(b) {
		z = 0
		goto B
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<8|b&127<<1)+uint32(_consts[61]))))
	z = Y
B:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(z<<4)+uint32(_consts[65]))))
	if int32(uint32(Z)>>6)&1 != 0 {
		e = g
		goto a
	}
	if x != 0 {
		l = 1
		goto C
	}
	if 1114111 < uint32(b) {
		A = 0
		goto D
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<8|b&127<<1)+uint32(_consts[61]))))
	A = ab
D:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[65]))))
	l = base.B2i32(int32(uint32(ac)>>3)&1 != 0)
C:
	B = w + -1
	if B != 0 {
		k = k + 1
		w = B
		x = l
		goto z
	}
	h = l
	goto b
r:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(q) {
		J = 0
		goto E
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>6)&67108862)+uint32(_consts[60]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<8|q&127<<1)+uint32(_consts[61]))))
	J = aq
E:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[65]))))
	h = int32(uint32(ar)>>3) & 1
	goto b
q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(p) {
		I = 0
		goto F
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>6)&67108862)+uint32(_consts[60]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<8|p&127<<1)+uint32(_consts[61]))))
	I = an
F:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(I<<4)+uint32(_consts[65]))))
	h = int32(uint32(ao)>>3) & 1
	goto b
i:
	S = 20150616
	goto j
}
func Fn3289(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 20150632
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
	O = 20150632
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
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<8|d&127<<1)+uint32(_consts[61]))))
	J = ap
n:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[65]))))
	if int32(uint32(aq)>>3)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(d) {
		K = 0
		goto o
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<8|d&127<<1)+uint32(_consts[61]))))
	K = as
o:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[65]))))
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
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<8|d&127<<1)+uint32(_consts[61]))))
	L = av
q:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(L<<4)+uint32(_consts[65]))))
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
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[60]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<8|i&127<<1)+uint32(_consts[61]))))
	G = am
t:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[65]))))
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
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<8|c&127<<1)+uint32(_consts[61]))))
	C = aa
w:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[65]))))
	if int32(uint32(ab)>>3)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(c) {
		D = 0
		goto x
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<8|c&127<<1)+uint32(_consts[61]))))
	D = ad
x:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[65]))))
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
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<8|c&127<<1)+uint32(_consts[61]))))
	E = ag
z:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(E<<4)+uint32(_consts[65]))))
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
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<8|b&127<<1)+uint32(_consts[61]))))
	w = R
B:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[65]))))
	if int32(uint32(S)>>3)&1 != 0 {
		e = g
		goto a
	}
	if 1114111 < uint32(b) {
		x = 0
		goto C
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<8|b&127<<1)+uint32(_consts[61]))))
	x = U
C:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[65]))))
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
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<8|b&127<<1)+uint32(_consts[61]))))
	y = X
E:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[65]))))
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
	O = 20150616
	goto k
}
func Fn3296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, q, U, f, r, i, g, s, l, c, V, W, t, X, u, Y int32
	var Z, v, aa, ab, w, ac, ad, ae, x, af, y, z, n, d, ag, ah int32
	var A, ai, B, aj, ak, C, al, am, D, an, ao, ap, E, aq, F, ar int32
	var as, at, b, o, au, av, G, aw, H, ax, ay, I, az, aA, J, aB int32
	var aC, aD, K, aE, j, L, N, p, e, aF, aG, O, aH, P, aI, aJ int32
	var Q, aK, aL, R, aM, aN, aO, S, aP, T, h int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k&32 == 0 {
		goto h
	}
	if k&64 != 0 {
		goto i
	}
	q = 28
j:
	f = l0 + q
k:
	r = int32(uint32(k)>>2) & 7
	i = 20150632
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch g {
	case 0:
		h = i
		goto a
	case 1:
		goto l
	default:
	}
	if g < 1 {
		goto b
	}
	switch r + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	N = g
	p = f
o:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1114111 < uint32(e) {
		O = 0
		goto p
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[60]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<8|e&127<<1)+uint32(_consts[61]))))
	O = aG
p:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(O<<4)+uint32(_consts[65]))))
	if aH&1 != 0 {
		goto c
	}
	if 1114111 < uint32(e) {
		goto q
	}
	P = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[60]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<8|e&127<<(uint(P)%32))+uint32(_consts[61]))))
	if 65525 < uint32((aJ+-16)&65535) {
		Q = P
		goto r
	}
q:
	Q = 0
r:
	if Q != 0 {
		goto c
	}
	if 1114111 < uint32(e) {
		R = 0
		goto s
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[60]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<8|e&127<<1)+uint32(_consts[61]))))
	R = aL
s:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[65]))))
	if int32(uint32(aM)>>2)&1 != 0 {
		goto c
	}
	if 1114111 < uint32(e) {
		S = 0
		goto t
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[60]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<8|e&127<<1)+uint32(_consts[61]))))
	S = aO
t:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[65]))))
	if int32(uint32(aP)>>11)&1 == 0 {
		h = i
		goto a
	}
c:
	T = N + -1
	if T != 0 {
		N = T
		p = p + 4
		goto o
	}
b:
	h = 20150616
a:
	return h
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = U
	goto k
i:
	q = 20
	goto j
l:
	switch r + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	b = at
g:
	o = 1
	if 1114111 < uint32(b) {
		G = 0
		goto w
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<8|b&127<<1)+uint32(_consts[61]))))
	G = av
w:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[65]))))
	if aw&1 != 0 {
		j = o
		goto d
	}
	if 1114111 < uint32(b) {
		goto x
	}
	H = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<8|b&127<<(uint(H)%32))+uint32(_consts[61]))))
	if 65525 < uint32((ay+-16)&65535) {
		I = H
		goto y
	}
x:
	I = 0
y:
	if I != 0 {
		j = o
		goto d
	}
	if 1114111 < uint32(b) {
		J = 0
		goto z
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<8|b&127<<1)+uint32(_consts[61]))))
	J = aA
z:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[65]))))
	if int32(uint32(aB)>>2)&1 != 0 {
		j = o
		goto d
	}
	if 1114111 < uint32(b) {
		K = 0
		goto A
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[60]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<8|b&127<<1)+uint32(_consts[61]))))
	K = aD
A:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[65]))))
	j = base.B2i32(int32(uint32(aE)>>11)&1 != 0)
d:
	if j != 0 {
		goto B
	}
	L = 20150632
C:
	return L
n:
	z = g
	n = f
D:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 1114111 < uint32(d) {
		A = 0
		goto E
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|d&127<<1)+uint32(_consts[61]))))
	A = ah
E:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[65]))))
	if ai&1 != 0 {
		goto e
	}
	if 1114111 < uint32(d) {
		goto F
	}
	B = 1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<8|d&127<<(uint(B)%32))+uint32(_consts[61]))))
	if 65525 < uint32((ak+-16)&65535) {
		C = B
		goto G
	}
F:
	C = 0
G:
	if C != 0 {
		goto e
	}
	if 1114111 < uint32(d) {
		D = 0
		goto H
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<8|d&127<<1)+uint32(_consts[61]))))
	D = am
H:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[65]))))
	if int32(uint32(an)>>2)&1 != 0 {
		goto e
	}
	if 1114111 < uint32(d) {
		E = 0
		goto I
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[60]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<8|d&127<<1)+uint32(_consts[61]))))
	E = ap
I:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(E<<4)+uint32(_consts[65]))))
	if int32(uint32(aq)>>11)&1 == 0 {
		h = i
		goto a
	}
e:
	F = z + -1
	if F != 0 {
		z = F
		n = n + 2
		goto D
	}
	goto b
m:
	s = g
	l = f
J:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 1114111 < uint32(c) {
		t = 0
		goto K
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<8|c&127<<1)+uint32(_consts[61]))))
	t = W
K:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[65]))))
	if X&1 != 0 {
		goto f
	}
	if 1114111 < uint32(c) {
		goto L
	}
	u = 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<8|c&127<<(uint(u)%32))+uint32(_consts[61]))))
	if 65525 < uint32((Z+-16)&65535) {
		v = u
		goto M
	}
L:
	v = 0
M:
	if v != 0 {
		goto f
	}
	if 1114111 < uint32(c) {
		w = 0
		goto N
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<8|c&127<<1)+uint32(_consts[61]))))
	w = ab
N:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[65]))))
	if int32(uint32(ac)>>2)&1 != 0 {
		goto f
	}
	if 1114111 < uint32(c) {
		x = 0
		goto O
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[60]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<8|c&127<<1)+uint32(_consts[61]))))
	x = ae
O:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[65]))))
	if int32(uint32(af)>>11)&1 == 0 {
		h = i
		goto a
	}
f:
	y = s + -1
	if y != 0 {
		s = y
		l = l + 1
		goto J
	}
	goto b
v:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	b = as
	goto g
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b = ar
	goto g
B:
	L = 20150616
	goto C
}
func Fn3786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if l0 == 20198636 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t != 20189268 {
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
	if l1 == 20198636 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I != 20189268 {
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
	d = Fn507(m, l0)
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
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	g = Fn3052(m, 16943332)
	a = m.M
	if g == al {
		goto d
	}
	Fn4107(m, s, am, g)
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
	Fn2144(m, g)
	a = m.M
d:
	return 0
z:
	x = Fn1656(m, d)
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
	ai = Fn4118(m, A, ah)
	a = m.M
	if ai == ag {
		goto e
	}
	Fn4109(m, y)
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
	Fn2144(m, d)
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
	e = Fn507(m, l1)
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
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	i = Fn3052(m, 16943332)
	a = m.M
	if i == V {
		goto g
	}
	Fn4107(m, H, aw, i)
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
	Y = V
	goto i
C:
	N = Fn1656(m, e)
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
	at = Fn4118(m, Q, as)
	a = m.M
	if at == ar {
		goto h
	}
	Fn4109(m, O)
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
	Fn2144(m, e)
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
func Fn3894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = 20309452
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
	f = Fn3916(m, ak, b, 1)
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
	Fn2144(m, b)
	a = m.M
	o = n
	goto b
h:
	if !(-1 < l3) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(l3) {
		goto s
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	g = ac + l3<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if h == ab {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = ae + -1
	Fn2197(m, h)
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
	C = *(*int32)(unsafe.Add(a, _consts[11]))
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
	A = Fn4137(m)
	a = m.M
	if A != 0 {
		e = A
		goto u
	}
	goto e
d:
	z = Fn4222(m, 20216096, l3)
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
	ar = Fn3828(m, c, aq+1)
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
	an = Fn3914(m, am, f)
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
	Fn2144(m, f)
	a = m.M
g:
	v = an
	goto p
x:
	X = k
	goto y
}
func Fn3934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn1785(m, ae, d+4, d+12, d+8, 0)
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
	if n == 20193232 {
		goto m
	}
	aj = Fn2627(m, n, 20193232)
	a = m.M
	if aj == 0 {
		goto n
	}
m:
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ak, 16792923)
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
	if r == 20213584 {
		goto c
	}
	if r == 20214160 {
		goto c
	}
	an = Fn2627(m, r, 20213584)
	a = m.M
	if an != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ap = Fn2627(m, ao, 20214160)
	a = m.M
	if ap != 0 {
		goto c
	}
	Fn4147(m, 16960608, 3042)
	a = m.M
	I = -1
p:
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	if I < 1 {
		goto q
	}
	J = -1
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if K == 20213584 {
		goto e
	}
	ar = Fn2627(m, K, 20213584)
	a = m.M
	if ar != 0 {
		goto e
	}
	Fn4147(m, 16960608, 3162)
	a = m.M
	c = 0
f:
	if c == 0 {
		e = J
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	S = *(*int32)(unsafe.Add(a, uint32(av+748)))
	aw = 20150632
	w = *(*int32)(unsafe.Add(a, uint32(S+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if ax&32 != 0 {
		goto r
	}
	if w == 20193232 {
		goto s
	}
	ay = Fn2627(m, w, 20193232)
	a = m.M
	if ay == 0 {
		goto t
	}
s:
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, az, 16792923)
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
	Fn2144(m, c)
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
	Fn2144(m, g)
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
	al = Fn1792(m, B, k, l)
	a = m.M
	o = al
	goto d
n:
	Fn4147(m, 16960634, 2799)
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
	Fn2144(m, b)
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
	if t != 20214372 {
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
	if v == 20214372 {
		u = f
		goto i
	}
	i = f
	Q = v
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = 20214372
	R = -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = L + R
	*(*int32)(unsafe.Add(a, uint32(i+4))) = R
	*(*int32)(unsafe.Add(a, uint32(b+28))) = (i-h)>>3 + 1
	c = Q
	goto f
w:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4116(m, au, 16797009)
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
	U = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = U + 1
C:
	aA = Fn1792(m, S, c, aw)
	a = m.M
	x = aA
	goto g
t:
	Fn4147(m, 16960634, 2799)
	a = m.M
	x = -1
	goto g
}
func Fn3965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, k, e, C, l, D, n, o, c, p int32
	var q, r, s, f, g, h, t, E, i, u, F, j, v, d int32
	var G int64
	_ = B
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 20233072 {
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
						Fn2144(m, e)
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
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[68]))))
				if r == c {
					d = c
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(l0+136)))
					if s != 0 {
						f = s
					} else {
						f = 20198636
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
									*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16992585
									i = 16
									u = b + i
									F = m.G0
									j = F - i
									m.G0 = j
									*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
									Fn4120(m, 16981837, u, 0)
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
				C = *(*int32)(unsafe.Add(a, _consts[69]))
				Fn4116(m, C, 16799047)
				a = m.M
				d = -1
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			A = *(*int32)(unsafe.Add(a, _consts[69]))
			B = Fn4103(m, A, 16951631, b)
			a = m.M
			d = -1
		}
	} else {
		y = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, y, 16949937)
		a = m.M
		d = -1
	}
	m.G0 = b + 32
	return d
}
func Fn4035(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2361(m, l0)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if o != 0 {
		goto j
	}
	B = 1
k:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(B)
	if o == 0 {
		goto l
	}
	an = Fn4595(m, 20243960, -1, 0)
	a = m.M
l:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[71]))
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	ap = base.B2i32(h == 1)
	if h == 1 {
		goto o
	}
	F = h
p:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(F)
	if h == 1 {
		goto q
	}
	Fn4611(m, 20243960)
	a = m.M
q:
	if g != 0 {
		b = g
		goto e
	}
i:
	aq = Fn4117(m)
	a = m.M
	if aq != 0 {
		b = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[72]))
	at = Fn4103(m, as, 16945370, e)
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
	Fn2361(m, l0)
	a = m.M
	return -1
b:
	return n
r:
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	if p != 0 {
		goto s
	}
	Fn4734(m, 16797927, 16865884)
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
	Fn2144(m, i)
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
	Fn4610(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(s+20))) = 1758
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
	Fn4611(m, c)
	a = m.M
I:
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = t + 64
	az = Fn12504(m, R)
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
	aD = Fn12508(m, R)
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
	Fn4734(m, 16955572, 16953150)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn4734(m, 16955572, 16953118)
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
	Fn4610(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(x+20))) = 1758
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
	Fn4611(m, d)
	a = m.M
R:
	y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	af = y + 64
	aJ = Fn12504(m, af)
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
	aN = Fn12508(m, af)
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
	Fn2144(m, k)
	a = m.M
	return 0
L:
	aa = v
	goto M
P:
	ae = 0
	goto Q
T:
	Fn4734(m, 16955572, 16953150)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn4734(m, 16955572, 16953118)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4118(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3722(m, e)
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
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	N = 16924155
	O = Fn12685(m, N)
	a = m.M
	if -1 < O {
		goto n
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, au, 16900328)
	a = m.M
	f = at
o:
	if f == 0 {
		goto e
	}
	Fn4107(m, e, as, f)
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
	Fn2144(m, f)
	a = m.M
e:
	g = 0
	aw = m.G0
	S = 16
	u = aw - S
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	Fn4120(m, 16924106, g, g)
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
	Fn2144(m, o)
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
	ay = Fn3721(m, y, 2)
	a = m.M
	if ay == x {
		goto w
	}
	p = y + 88
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	i = Fn3052(m, 16924155)
	a = m.M
	if i == Y {
		goto f
	}
	Fn4107(m, y, aA, i)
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
	Fn2144(m, i)
	a = m.M
f:
	j = 0
	Fn4119(m, 16924106, j)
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
	Fn2144(m, q)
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
	av = Fn3050(m, N, O, 1, P, P)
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
	aI = Fn2627(m, k, d)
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
	aC = Fn4118(m, l0, aB)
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
	D = base.B2i32(l1 == 20217688)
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
func Fn4143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var J, av, o, aw, ax, K, p, ay, L, N, az, aA, O, aB, e, P int32
	var Q, q, aC, R, S, aD, aE, T, aF, f, U, V, aG, r, s, aH int32
	var aI, W, d, X, Y, Z, aa, ab, z, ac, aJ, ad, aK, c, t, aL int32
	var g, ae, aM, A, aN, aO, aP, B, af, ag, aQ, k, C, ah, ai, u int32
	var v, aR, h, aj, aS, D, aT, aU, aV, E, ak, al, aW, l, F, am int32
	var an, w, x, aX, i, ao, aY, G, aZ, a0, a1, H, ap, aq, a2, n int32
	var I, ar, as, y, a3, a4, j, at, au, b int32
	J = 0
	av = m.G0
	o = av - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l2
	aw = *(*int32)(unsafe.Add(a, _consts[73]))
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn589(m, ax, l1, aw)
	a = m.M
	if K < 0 {
		b = J
		goto a
	}
	if K != 0 {
		goto i
	}
	p = 0
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	L = 16863027
	N = Fn12685(m, L)
	a = m.M
	if -1 < N {
		goto j
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aA, 16900328)
	a = m.M
	e = az
k:
	if e == 0 {
		b = p
		goto a
	}
	Fn4107(m, l0, ay, e)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = p
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = p
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = p
a:
	m.G0 = o + 16
	return b
i:
	if l2 != 0 {
		goto l
	}
	q = 0
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	R = 16792425
	S = Fn12685(m, R)
	a = m.M
	if -1 < S {
		goto m
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aE, 16900328)
	a = m.M
	f = aD
n:
	if f == 0 {
		b = q
		goto a
	}
	Fn4107(m, l0, aC, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		b = q
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		b = q
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = q
	goto a
j:
	O = 0
	aB = Fn3050(m, L, N, 1, O, O)
	a = m.M
	e = aB
	goto k
l:
	aG = 0
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	if s == aG {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75]))) = aI + -1
	Fn2197(m, s)
	a = m.M
	d = s
p:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+3836)))
	aa = Z + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	ac = d + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | aJ&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = X
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = X
	ad = Y + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = z
	c = d
q:
	if c == 0 {
		b = J
		goto a
	}
	if l3 != 0 {
		goto r
	}
	t = 20198636
s:
	aL = m.G0
	g = aL - 16
	m.G0 = g
	ae = Fn3052(m, 16922543)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	if ae != 0 {
		goto t
	}
	u = -1
b:
	m.G0 = g + 16
	if u < 0 {
		j = 0
		goto c
	}
	if l4 != 0 {
		goto u
	}
	v = 20198636
v:
	aR = m.G0
	h = aR - 16
	m.G0 = h
	aj = Fn3052(m, 16899350)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aj
	if aj != 0 {
		goto w
	}
	w = -1
d:
	m.G0 = h + 16
	if w < 0 {
		j = 0
		goto c
	}
	if l5 != 0 {
		goto x
	}
	x = 20198636
y:
	aX = m.G0
	i = aX - 16
	m.G0 = i
	ao = Fn3052(m, 16891357)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	if ao != 0 {
		goto z
	}
	y = -1
e:
	m.G0 = i + 16
	if y < 0 {
		j = 0
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = Fn851(m, a3, l1, o+12, 1, c)
	a = m.M
	j = a4
c:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		b = j
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		b = j
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = j
	goto a
m:
	T = 0
	aF = Fn3050(m, R, S, 1, T, T)
	a = m.M
	f = aF
	goto n
o:
	W = Fn4220(m, 20190240)
	a = m.M
	if W != 0 {
		d = W
		goto p
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto q
r:
	t = l3
	goto s
t:
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn3054(m, aM, g+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if aN&32 != 0 {
		goto A
	}
	if A == 20193232 {
		goto B
	}
	aO = Fn2627(m, A, 20193232)
	a = m.M
	if aO == 0 {
		goto C
	}
B:
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aP, 16792923)
	a = m.M
	k = -1
f:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		u = k
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	if ai != 0 {
		u = k
		goto b
	}
	Fn2144(m, C)
	a = m.M
	u = k
	goto b
A:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
D:
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ag + 1
E:
	aQ = Fn1792(m, c, B, t)
	a = m.M
	k = aQ
	goto f
C:
	Fn4147(m, 16960634, 2799)
	a = m.M
	k = -1
	goto f
u:
	v = l4
	goto v
w:
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn3054(m, aS, h+12)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if aT&32 != 0 {
		goto F
	}
	if D == 20193232 {
		goto G
	}
	aU = Fn2627(m, D, 20193232)
	a = m.M
	if aU == 0 {
		goto H
	}
G:
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aV, 16792923)
	a = m.M
	l = -1
g:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		w = l
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	if an != 0 {
		w = l
		goto d
	}
	Fn2144(m, F)
	a = m.M
	w = l
	goto d
F:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
I:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
J:
	aW = Fn1792(m, c, E, v)
	a = m.M
	l = aW
	goto g
H:
	Fn4147(m, 16960634, 2799)
	a = m.M
	l = -1
	goto g
x:
	x = l5
	goto y
z:
	aY = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn3054(m, aY, i+12)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if aZ&32 != 0 {
		goto K
	}
	if G == 20193232 {
		goto L
	}
	a0 = Fn2627(m, G, 20193232)
	a = m.M
	if a0 == 0 {
		goto M
	}
L:
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, a1, 16792923)
	a = m.M
	n = -1
h:
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		y = n
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = as
	if as != 0 {
		y = n
		goto e
	}
	Fn2144(m, I)
	a = m.M
	y = n
	goto e
K:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
N:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
O:
	a2 = Fn1792(m, c, H, x)
	a = m.M
	n = a2
	goto h
M:
	Fn4147(m, 16960634, 2799)
	a = m.M
	n = -1
	goto h
}
func Fn4172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if al != 20189268 {
		goto b
	}
	v = e + 8
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if l1 != 0 {
		goto p
	}
	Fn4147(m, 16960771, 604)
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
	if l1 != 20198636 {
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
	Fn2144(m, l1)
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
	x = Fn507(m, l1)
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
	Fn2144(m, c)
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
	if l1 == 20150616 {
		g = 9
		goto c
	}
	if l1 == 20150632 {
		g = 10
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O != 20225472 {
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
	aj = Fn4171(m, l1, l2, l3, l4)
	a = m.M
	if aj == ai {
		b = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 81
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aj
	goto l
w:
	if O != 20189268 {
		goto g
	}
	Q = e + 12
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if l1 != 0 {
		goto x
	}
	Fn4147(m, 16960771, 604)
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
	S = Fn507(m, l1)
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
	Fn2144(m, d)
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
	Fn2144(m, l1)
	a = m.M
	b = u
	goto a
}
func Fn4180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, e, n, o, p, z, f, A, af, b, B, h, C, ag, D, ah int32
	var q, E, F, r, G, ai, aj, H, I, ak, J, s, K, al, c, t int32
	var am, an, L, ao, N, O, u, P, i, ap, d, Q, v, aq, ar, R int32
	var as, S, T, j, w, at, au, x, U, k, av, aw, ax, V, ay, W int32
	var l, X, az, Y, g, Z, aA, aa, aB, aC, ab, ac, aD, ad, y int32
	var aE, aF, aG, aH, aI int64
	ae = m.G0
	e = ae - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto a
	}
	o = 0
	p = n
e:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = o
	z = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if z != 0 {
		o = o + 1
		p = z
		goto e
	}
	f = n
f:
	A = *(*int32)(unsafe.Add(a, uint32(f+4)))
	af = m.G0
	b = af - 16
	m.G0 = b
	B = l1 + 28
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	C = l1 + 24
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	D = -1
	ah = Fn3828(m, b, A)
	a = m.M
	if ah == D {
		H = D
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(B))) = E
	if E <= h {
		goto h
	}
	F = h
	r = q + h<<2
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = -111
	G = F + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if G < ai {
		F = G
		r = r + 4
		goto i
	}
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int32)(unsafe.Add(a, uint32(q+A<<2))) = aj
	H = 0
g:
	m.G0 = b + 16
	if H != -1 {
		goto j
	}
	y = -1
b:
	m.G0 = e + 16
	return y
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if l == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if X < 1 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Y = X
	g = az
m:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Z+-263) < 3 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Z<<3)+uint32(_consts[76])))
	if aA&8 == 0 {
		goto o
	}
n:
	aa = g + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	aC = *(*int32)(unsafe.Add(a, uint32(l+aB<<2)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC
o:
	ab = g + 24
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac < 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l+ac<<2)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD
p:
	ad = Y + -1
	if ad != 0 {
		Y = ad
		g = g + 44
		goto m
	}
l:
	Fn2365(m, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1+24))) = 0
k:
	y = 0
	goto b
j:
	I = f + 20
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if ak < 1 {
		goto q
	}
	J = 0
	s = J
	K = J
r:
	al = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = al + s
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(t+-263) < 3 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[76])))
	if am&8 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	O = an
s:
	u = 16
	aE = *(*int64)(unsafe.Add(a, uint32(c+u)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aE
	P = 8
	aF = *(*int64)(unsafe.Add(a, uint32(c+P)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aF
	i = -1
	ap = m.G0
	d = ap - u
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	Q = l1 + P
	aG = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	v = l1 + u
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = Fn3828(m, d, aq+1)
	a = m.M
	if ar == i {
		w = i
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = as
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if T == 0 {
		w = i
		goto d
	}
	j = R + S*44
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j+4))) = O
	aH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = aI
	w = 0
d:
	m.G0 = d + 16
	if w == -1 {
		y = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	x = at + au*44
	U = x + -20
	k = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if k == 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(U))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k+44)))
	*(*int32)(unsafe.Add(a, uint32(x+-16))) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k+48))))
	*(*int32)(unsafe.Add(a, uint32(x+-12))) = ax & 1
u:
	V = K + 1
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if V < ay {
		s = s + 32
		K = V
		goto r
	}
q:
	W = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if W != 0 {
		f = W
		goto f
	}
	goto a
c:
	L = 4
	ao = *(*int32)(unsafe.Add(a, uint32(c+24)))
	N = *(*int32)(unsafe.Add(a, uint32(ao+L)))
	*(*int32)(unsafe.Add(a, uint32(c+L))) = N
	O = N
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(U))) = -1
	goto u
}
func Fn4277(m *base.Module, l0 int32) int32 {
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
		H = Fn4595(m, b, -1, 1)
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
	Fn4674(m, b, 1904, b)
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
	Fn4674(m, b, 1904, b)
	a = m.M
d:
	B = 12
	l = l0 + B
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P & -5
	Q = Fn4278(m, d, c+B)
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
	Fn4734(m, 16895877, 16953874)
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
	Fn4734(m, 16895877, 16953874)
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
	U = Fn5115(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	if base.B2i32(U == V) == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[78]))
	if n != W {
		goto b
	}
	X = Fn4278(m, 20244980, c+12)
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
func Fn4296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if u != 20235928 {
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
	if u != 20235716 {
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
func Fn4474(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, g, h, X, Y, u, d, v, w, x, y, z, l, A, Z, B int32
	var aa, e, C, ab, D, n, i, E, o, p, j, q, F, G, r, H int32
	var b, c, s, ac, ad, ae, I, J, af, t, K, L, N, O, P, f int32
	var k, Q, R, S, T, U, V int32
	W = 0
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	if h == W {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75]))) = Y + -1
	Fn2197(m, h)
	a = m.M
	d = h
j:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = d + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	A = d + -4
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | Z&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = v
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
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
	q = Fn3047(m, i, -1)
	a = m.M
	if q == 0 {
		goto a
	}
	F = 20150616
	G = *(*int32)(unsafe.Add(a, _consts[57]))
	if 1073741823 < G {
		b = F
		c = q
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = G + 1
	b = F
	c = q
b:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if ac&32 != 0 {
		goto s
	}
	if s == 20193232 {
		goto t
	}
	ad = Fn2627(m, s, 20193232)
	a = m.M
	if ad == 0 {
		goto u
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ae, 16792923)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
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
	u = Fn4220(m, 20190240)
	a = m.M
	if u != 0 {
		d = u
		goto j
	}
	Fn1777(m, 20193444)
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
	Fn2144(m, e)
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
	Fn2144(m, k)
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
	Fn2144(m, f)
	a = m.M
	goto a
r:
	r = Fn3047(m, i, (j-i)>>2)
	a = m.M
	if r == 0 {
		goto a
	}
	H = Fn3047(m, j+4, -1)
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
	af = Fn1792(m, e, c, b)
	a = m.M
	t = af
	goto c
u:
	Fn4147(m, 16960634, 2799)
	a = m.M
	t = -1
	goto c
}
func Fn4476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn3052(m, l1)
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
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = Fn4103(m, P, 16859141, d)
	a = m.M
	f = u
a:
	m.G0 = d + 48
	return f
k:
	if e != 20198636 {
		goto m
	}
	g = d + 32
	R = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	T = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if T == R {
		goto n
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
o:
	X = *(*int32)(unsafe.Add(a, _consts[80]))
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
	Fn2361(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	n = j
d:
	if n == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = Fn1132(m, ar)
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
	Fn2144(m, e)
	a = m.M
	f = F
	goto a
h:
	L = Fn1799(m, l0, i, q)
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
	Fn2144(m, i)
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
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	af = Fn4103(m, ae, 16859356, d+16)
	a = m.M
	goto e
n:
	U = 0
	V = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(V)
	Fn4754(m, b+64, 20243040)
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
	Fn4690(m, b+24, l2)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	if Y == 0 {
		Fn4717(m, g, b+24, 0)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l2+96)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	Fn4717(m, g, b+24, b+8)
	a = m.M
	goto b
s:
	y = 0
	k = Fn3074(m, e, y)
	a = m.M
	if k == y {
		goto e
	}
	h = d + 32
	ag = 0
	ah = m.G0
	c = ah - 80
	m.G0 = c
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if ai == ag {
		goto t
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = I
u:
	am = *(*int32)(unsafe.Add(a, _consts[80]))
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
	A = Fn2366(m, k)
	a = m.M
	if A != 0 {
		goto w
	}
	l = 1
g:
	Fn2365(m, k)
	a = m.M
	n = l
	goto d
t:
	aj = 0
	ak = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(ak)
	Fn4754(m, c+64, 20243040)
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
	Fn4690(m, c+24, l2)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	if an == 0 {
		Fn4717(m, h, c+24, 0)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l2+96)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	Fn4717(m, h, c+24, c+8)
	a = m.M
	goto c
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn2361(m, aq)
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
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	P = Fn12646(m, 16892525, 4, 1, l0)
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
		r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[81])))
		y = Fn12685(m, r)
		a = m.M
		z = Fn12646(m, r, 1, y, l0)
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
	H = Fn12646(m, 16969824, 22, 1, l0)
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
	A = Fn12646(m, 16892481, 7, 1, l0)
	a = m.M
s:
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = l3
		B = m.G0
		s = 16
		g = B - s
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
		C = Fn12717(m, l0, 16837581, d)
		a = m.M
		m.G0 = g + s
	}
	if l2 == 0 {
		b = c
		goto a
	}
	D = Fn12646(m, 16892525, 4, 1, l0)
	a = m.M
	b = c
	goto a
f:
	G = Fn12636(m, l0, h)
	a = m.M
	goto r
d:
	K = Fn12636(m, l0, j)
	a = m.M
	goto p
e:
	O = Fn12636(m, l0, t)
	a = m.M
	goto q
b:
	S = Fn12636(m, l0, v)
	a = m.M
	goto j
}
func Fn4530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, w, x, y, z, A, B, b, c, C, f, D, g, E, h int32
	var F, i, G, j, H, k, I, l, J, n, K, o, L, p, N, q int32
	var O, r, P, s, Q, t, R, u, S, e int32
	_, _ = z, B
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 20157512 {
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
			A = *(*int32)(unsafe.Add(a, _consts[6]))
			B = Fn4103(m, A, 17038325, d)
			a = m.M
			e = -1
		}
	} else {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[8]))
		z = Fn4103(m, y, 16801168, x)
		a = m.M
		e = -1
	}
	m.G0 = d + 16
	return e
}
func Fn4546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, d, e, x, y, o, b, p, q, r, s, g, t int32
	var z, u, A, f, c, B, C, v, D, w, h, E, F, i int32
	j = l0 + 32
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		c = k
		goto a
	}
	l = 0
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	if e == n {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = y + -1
	Fn2197(m, e)
	a = m.M
	b = e
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	t = b + -4
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | z&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	u = p + 3824
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	f = b
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if f != 0 {
		c = f
		goto a
	}
	return -1
a:
	if l1 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if C&33554432 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
g:
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if D <= h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(E+h<<2))) = l1
	i = 0
c:
	return i >> 31
i:
	f = n
	goto f
d:
	o = Fn4220(m, 20187664)
	a = m.M
	if o == 0 {
		goto i
	}
	b = o
	goto e
b:
	Fn4147(m, 16960581, 569)
	a = m.M
	i = -1
	goto c
h:
	F = Fn1566(m, c, l1)
	a = m.M
	i = F
	goto c
}
func Fn4695(m *base.Module, l0 int32, l1 int32) {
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
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	if H != 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(a, uint32(l0))) = C
		return
	}
	if d == 0 {
		goto i
	}
	I = Fn2345(m, d)
	a = m.M
	if !(-1 < I) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16862215
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16913657
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
i:
	if h < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = h
j:
	if g < 0 {
		goto k
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = base.B2i32(g == J)
k:
	if e < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = e
l:
	if n != 0 {
		goto m
	}
	B = f
n:
	*(*int32)(unsafe.Add(a, _consts[88])) = E
	*(*int32)(unsafe.Add(a, _consts[89])) = n
	*(*int32)(unsafe.Add(a, _consts[90])) = g
	*(*int32)(unsafe.Add(a, _consts[91])) = h
	*(*int32)(unsafe.Add(a, _consts[92])) = F
	*(*int32)(unsafe.Add(a, _consts[93])) = G
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	*(*int32)(unsafe.Add(a, _consts[95])) = e
	*(*int32)(unsafe.Add(a, _consts[96])) = l
	*(*int32)(unsafe.Add(a, _consts[97])) = B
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
	L = Fn12550(m, b, b)
	a = m.M
	i = Fn2367(m, L)
	a = m.M
	if i == b {
		y = b
		goto p
	}
	p = Fn12453(m, 16986634)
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
	O = Fn12550(m, q, 16999572)
	a = m.M
	if O == q {
		goto b
	}
	r = Fn12545(m, 14)
	a = m.M
	if r == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if P == 0 {
		goto c
	}
	j = 17302480
d:
	Y = Fn12550(m, 6, 17063712)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn5223(m)
	a = m.M
	Z = Fn12456(m, 16990529, x, 1)
	a = m.M
	if Z == 0 {
		goto r
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[28]))
	ac = Fn12646(m, 17054971, 51, 1, ab)
	a = m.M
	k = aa
e:
	Fn2361(m, i)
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
	ag = Fn12550(m, 0, 17063712)
	a = m.M
	Fn5223(m)
	a = m.M
	B = A
	goto n
a:
	w = 0
	X = Fn12550(m, w, i)
	a = m.M
	k = w
	goto e
b:
	s = 0
	R = Fn12550(m, s, 16999436)
	a = m.M
	if R == s {
		goto f
	}
	t = Fn12545(m, 14)
	a = m.M
	if t == 0 {
		goto g
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if S == 0 {
		goto g
	}
	j = 17302484
	goto d
c:
	Q = Fn12550(m, 0, 17063712)
	a = m.M
	Fn5223(m)
	a = m.M
	goto b
f:
	u = 0
	U = Fn12550(m, u, 16999574)
	a = m.M
	if U == u {
		goto a
	}
	v = Fn12545(m, 14)
	a = m.M
	if v == 0 {
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V == 0 {
		goto h
	}
	j = 17302488
	goto d
g:
	T = Fn12550(m, 0, 17063712)
	a = m.M
	Fn5223(m)
	a = m.M
	goto f
h:
	W = Fn12550(m, 0, 17063712)
	a = m.M
	Fn5223(m)
	a = m.M
	goto a
r:
	if l == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	ad = *(*int32)(unsafe.Add(a, _consts[28]))
	ae = Fn12634(m, ad, 17302496, c)
	a = m.M
u:
	af = Fn12550(m, 6, 17063712)
	a = m.M
	Fn5223(m)
	a = m.M
	k = 1
	goto e
s:
	z = f
	goto t
}
func Fn4786(m *base.Module, l0 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = Fn4103(m, S, 16855859, b)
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
	Fn4147(m, 16960771, 1591)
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
	n = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if n != 0 {
		goto o
	}
	B = 1
p:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(B)
	if n == 0 {
		goto q
	}
	af = Fn4595(m, 20243960, -1, 0)
	a = m.M
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[71]))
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	ah = base.B2i32(k == 1)
	if k == 1 {
		goto t
	}
	F = k
u:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(F)
	if k == 1 {
		goto f
	}
	G = 20243960
	H = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if H&1 == 0 {
		goto g
	}
	h = H
v:
	if h&2 == 0 {
		goto w
	}
	Fn4674(m, G, 1904, G)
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
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = Fn4103(m, ac, 16980910, b+16)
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
	s = Fn507(m, l0)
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
	Fn2144(m, c)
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
	Y = Fn1664(m, c, g+u, u, l, l, l)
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
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto g
w:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	ai = base.B2i32(d == h&255)
	if d == h&255 {
		goto F
	}
	I = d
G:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(I)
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
	am = *(*int32)(unsafe.Add(a, _consts[72]))
	an = Fn4103(m, am, 16945370, b+32)
	a = m.M
	e = al
	goto a
}
func Fn5165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, g, t, u, v, w, b, x, h, k, y, z, l, i, A, B int32
	var C, D, E, F, G, H, I, J, K, d, L, f, N, n, o, p int32
	var e, c, O, q, j, P, Q, r int32
	_, _, _, _, _, _, _, _ = u, x, y, A, L, N, O, Q
	s = *(*int32)(unsafe.Add(a, _consts[98]))
	g = Fn12481(m, s)
	a = m.M
	if g == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[98]))
		u = Fn12489(m, t, 20150616)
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if h != 0 {
		goto g
	}
	k = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(k)
	if h == 0 {
		goto i
	}
	y = Fn4595(m, 20248784, -1, 0)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, _consts[100]))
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
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	if l == 0 {
		goto b
	}
	i = Fn4335(m, l, l1)
	a = m.M
	if i == 0 {
		goto b
	}
	A = 5748
	B = *(*int32)(unsafe.Add(a, _consts[102]))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[102])) = B - C
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[E].(func(*base.Module, int32, int32))(m, D, i)
	a = m.M
b:
	F = Fn5171(m, 0, b, l2)
	a = m.M
	if -1 < F {
		d = b
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	H = Fn12625(m, G)
	a = m.M
	Fn4723(m, H, 1, 16958818, 16936640, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return r
c:
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	Q = Fn12489(m, P, 0)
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
	f = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	N = base.B2i32(f == 1)
	if f == 1 {
		goto k
	}
	n = f
l:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(n)
	if f == 1 {
		j = d
		goto c
	}
	o = 20248784
	p = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if p&1 == 0 {
		goto f
	}
	e = p
m:
	if e&2 == 0 {
		goto n
	}
	Fn4674(m, o, 1904, o)
	a = m.M
o:
	j = d
	goto c
j:
	I = Fn5171(m, 0, b, l2)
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
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto f
n:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	O = base.B2i32(c == e&255)
	if c == e&255 {
		goto q
	}
	q = c
r:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(q)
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
func Fn5204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, e, x, f, k, g, b, l, y, h, n, z, A, o, B int32
	var C, D, E, d, p, q, F, i, r, s, j, t, u, G, H, v int32
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	if e == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = x
	b = e
c:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 8589934592
	l = 20
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b+l))) = y
	h = b + 24
	n = l0 + 4
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z & 1048575
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	o = int32(uint32(A)>>(uint(l)%32)) & 2047
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + -1075
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1074
e:
	if l1 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if C != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if D == 0 {
		goto g
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = E - l1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	if -1075 < d {
		goto a
	}
	p = -1074
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	if 4294966190 < uint32(d) {
		i = p
		goto h
	}
	q = b + 24
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = F
	i = -1106
h:
	if i == d {
		goto a
	}
	r = b + 24
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	j = i - d
	t = int32(uint32(s) >> (uint(j) % 32))
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = b + 20
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = int32(int64(s<<(uint(32-j)%32)) | int64(int32(uint32(G)>>(uint(j)%32))))
	v = t
i:
	if v != 0 {
		goto j
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 1
j:
	return b
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	if 288 < uint32((f-c+-6224)>>3+4) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = f + 32
	g = f
l:
	*(*int64)(unsafe.Add(a, uint32(g+4))) = 8589934593
	b = g
	goto c
k:
	k = Fn2362(m, 32)
	a = m.M
	if k != 0 {
		g = k
		goto l
	}
	return 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B | 1048576
	goto e
a:
	H = *(*int32)(unsafe.Add(a, uint32(b+24)))
	v = H
	goto i
}
func Fn5224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var al, am, g, an, h, ao, C, i, ap, q, c, D, E, F, G, r int32
	var H, I, J, s, K, L, aq, e, N, ar, O, P, Q, as, j, at int32
	var k, au, R, l, av, t, d, S, T, U, V, u, W, X, Y, v int32
	var Z, aa, aw, f, ab, ac, ad, b, w, x, y, z, ae, af, ag, ah int32
	var n, A, B, ai, aj, ax, o, p, ak int32
	if l4 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[95]))
	if al < 1 {
		goto i
	}
	if l0&3 == 0 {
		c = l0
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if am != 0 {
		goto j
	}
	N = l0 - l0
k:
	ar = Fn3126(m, l0, N, l1, l2, l3, l5)
	a = m.M
	return ar
f:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if l2 == ak {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = (p - b) >> 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 0
e:
	return o
g:
	ax = Fn5220(m, l0, l1, l2, l3, l5)
	a = m.M
	o = ax
	goto e
i:
	O = *(*int32)(unsafe.Add(a, _consts[107]))
	if O != -1 {
		Q = O
		goto m
	}
	P = Fn5222(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[107])) = P
	Q = P
m:
	if Q == 0 {
		goto g
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if as != 0 {
		goto n
	}
	ab = l0 - l0
o:
	switch l5 + -1 {
	case 0:
		goto p
	case 1:
		ac = 0
		goto h
	default:
		o = -3
		goto e
	}
c:
	N = e - l0
	goto k
a:
	D = c + -5
	E = c + -4
q:
	F = 4
	G = D + F
	r = E + F
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = r
		goto q
	}
	J = G
	s = r
r:
	K = 1
	L = J + K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 0 {
		J = L
		s = s + K
		goto r
	}
	e = L
	goto c
j:
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if an == 0 {
		e = g
		goto c
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ao == 0 {
		e = h
		goto c
	}
	C = 3
	i = l0 + C
	if i&C == 0 {
		c = i
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ap == 0 {
		e = i
		goto c
	}
	q = l0 + 4
	if q&3 != 0 {
		e = q
		goto c
	}
	c = q
	goto a
d:
	ab = f - l0
	goto o
b:
	S = d + -5
	T = d + -4
s:
	U = 4
	V = S + U
	u = T + U
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = u
		goto s
	}
	Y = V
	v = u
t:
	Z = 1
	aa = Y + Z
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aw != 0 {
		Y = aa
		v = v + Z
		goto t
	}
	f = aa
	goto d
n:
	j = l0 + 1
	if j&3 == 0 {
		d = j
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if at == 0 {
		f = j
		goto d
	}
	k = l0 + 2
	if k&3 == 0 {
		d = k
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if au == 0 {
		f = k
		goto d
	}
	R = 3
	l = l0 + R
	if l&R == 0 {
		d = l
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if av == 0 {
		f = l
		goto d
	}
	t = l0 + 4
	if t&3 != 0 {
		f = t
		goto d
	}
	d = t
	goto b
h:
	ad = ab + 1
	if uint32(ad) <= 536870911 {
		goto u
	}
	return -1
p:
	ac = 1
	goto h
u:
	b = Fn2358(m, ad<<2)
	a = m.M
	if b == 0 {
		o = -1
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == 0 {
		p = b
		goto f
	}
	if ac != 0 {
		goto v
	}
	x = l0 + 1
	y = b
	z = w
w:
	ae = z & 255
	if base.I32_extend8_s(z) < 0 {
		goto x
	}
	af = ae
y:
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	ag = y + 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ah != 0 {
		x = x + 1
		y = ag
		z = ah
		goto w
	}
	p = ag
	goto f
v:
	n = 0
	A = b
	B = w
z:
	if base.I32_extend8_s(B) < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B & 255
	ai = A + 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1+n))))
	if aj == 0 {
		p = ai
		goto f
	}
	n = n + 1
	A = ai
	B = aj
	goto z
x:
	af = ae | 56320
	goto y
A:
	Fn2361(m, b)
	a = m.M
	if l2 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
B:
	if l3 == 0 {
		o = -2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16862660
	return -2
}
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, y, n, o, p, q, c, z, d, r, A, B, b, g, e, s int32
	var h, i, f, j, k, t, u, v, C, w, l int32
	if l5 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[95]))
	if x < 1 {
		goto d
	}
	y = Fn3128(m, l0, l1, l2, l3, l4, l6)
	a = m.M
	return y
a:
	return l
c:
	if l4 == 0 {
		goto e
	}
	Fn2361(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16862645
	return -2
b:
	C = Fn5228(m, l0, l1, l2, l3, l4, l6)
	a = m.M
	l = C
	goto a
d:
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	if n != -1 {
		p = n
		goto h
	}
	o = Fn5222(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[107])) = o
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
	A = Fn2358(m, r)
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
	B = Fn2362(m, r)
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
	Fn2365(m, b)
	a = m.M
	goto f
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn1132(m, N)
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
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ab, 16907759)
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
	e = Fn743(m, f+g, 0)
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
	u = Fn744(m, e, T)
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
	Fn2144(m, o)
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
	Fn2144(m, q)
	a = m.M
	j = r
	goto a
k:
	if h == 0 {
		goto q
	}
	if b == 1 {
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		d = ac*24 + 20268852
		goto b
	}
q:
	if b == 0 {
		d = 20268832
		goto b
	}
	if !(uint32(b) < 2147483631) {
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ae, 16928966)
		a = m.M
		d = ad
		goto b
	}
	c = Fn2372(m, b+17)
	a = m.M
	if c == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = C + 1
s:
	Fn2197(m, c)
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
	D = Fn4137(m)
	a = m.M
	if D != 0 {
		i = D
		goto t
	}
	p = 0
	goto c
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, af, b, S, ag, g, T, ah, ai, aj, ak, al, am, U, e, an int32
	var y, h, z, A, B, i, V, j, k, c, C, l, D, E, F, n int32
	var W, o, p, G, q, H, I, J, r, X, s, t, K, u, L, N int32
	var O, v, Y, w, x, ao, Z, ap, aq, ar, as, aa, f, P, ab, ac int32
	var at, au, av, d int32
	var ad, ae, Q int64
	_ = av
	R = 0
	af = m.G0
	b = af - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	S = 16
	ag = m.G0
	g = ag - S
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + S
	T = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if ai&T != 0 {
		goto i
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ak, 16924329)
	a = m.M
	U = aj
j:
	m.G0 = g + 16
	if U == 0 {
		d = R
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e == 0 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if an == 0 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h == 0 {
		j = y
		k = h
		goto b
	}
	if h != y&255 {
		j = y
		k = h
		goto b
	}
	z = e + 1
	A = 16795238
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if i == 0 {
		j = B
		k = i
		goto b
	}
	V = 1
	if i == B&255 {
		z = z + V
		A = A + V
		goto k
	}
	j = B
	k = i
b:
	if k-j&255 != 0 {
		c = e
		goto l
	}
f:
	c = 16950264
l:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 0 {
		o = C
		p = l
		goto c
	}
	if l != C&255 {
		o = C
		p = l
		goto c
	}
	D = c + 1
	E = 16950265
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if n == 0 {
		o = F
		p = n
		goto c
	}
	W = 1
	if n == F&255 {
		D = D + W
		E = E + W
		goto m
	}
	o = F
	p = n
c:
	if p-o&255 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ad = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
g:
	if l2 == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ao < 1 {
		goto h
	}
	Z = 32
	ap = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&Z != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ar, 16949892)
	a = m.M
	aa = -1
p:
	if aa < 0 {
		d = 0
		goto a
	}
h:
	f = Fn4488(m, b+32)
	a = m.M
	if f != 0 {
		goto q
	}
	d = 0
a:
	m.G0 = b + 64
	return d
i:
	al = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	am = Fn4230(m, l1, l1+16, al, 16905157, g+12, 0)
	a = m.M
	U = am
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = Fn4103(m, au, 17047238, b)
	a = m.M
	d = at
	goto a
n:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if q == 0 {
		s = G
		t = q
		goto d
	}
	if q != G&255 {
		s = G
		t = q
		goto d
	}
	H = c + 1
	I = 16784251
s:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if r == 0 {
		s = J
		t = r
		goto d
	}
	X = 1
	if r == J&255 {
		H = H + X
		I = I + X
		goto s
	}
	s = J
	t = r
d:
	if t-s&255 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
		ae = 4294967297
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u == 0 {
		w = K
		x = u
		goto e
	}
	if u != K&255 {
		w = K
		x = u
		goto e
	}
	L = c + 1
	N = 16781716
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if v == 0 {
		w = O
		x = v
		goto e
	}
	Y = 1
	if v == O&255 {
		L = L + Y
		N = N + Y
		goto t
	}
	w = O
	x = v
e:
	if x-w&255 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	goto g
o:
	as = Fn4490(m, l2, b+Z, 1)
	a = m.M
	aa = as
	goto p
q:
	P = Fn2138(m, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		d = P
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		d = P
		goto a
	}
	Fn2144(m, f)
	a = m.M
	d = P
	goto a
}
func Fn5335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, c, W, s, j, x, k, t, X, h, y, i, Y, Z, aa, e int32
	var ab, ac, ad, z, ae, A, af, B, u, v, ag, f, o, ah, b, ai int32
	var C, l, aj, ak, D, E, al, F, G, am, an, ao, d, ap, H, I int32
	var aq, J, ar, n, p, K, L, q, N, O, P, r, Q, R, S, T int32
	var as, at, au, U, g int32
	var w int64
	_, _, _, _, _, _ = ae, al, am, an, ao, at
	V = m.G0
	c = V - 48
	m.G0 = c
	if l3 == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = W + l2
f:
	j = 0
	x = Fn4244(m, l1, l2, j, l3, 20433088, 2, 3, j, j, c)
	a = m.M
	if x == j {
		g = j
		goto a
	}
	k = x
	t = s
i:
	X = *(*int32)(unsafe.Add(a, uint32(k+4)))
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	y = 0
	if t == 2 {
		u = y
		v = y
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if i == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&32 != 0 {
		goto j
	}
	aa = m.G0
	e = aa - 16
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != 20198636 {
		goto k
	}
	z = 16920033
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17048709
	*(*int32)(unsafe.Add(a, uint32(e))) = 16959899
	ae = Fn4103(m, ab, 16847981, e)
	a = m.M
	m.G0 = e + 16
	g = 0
a:
	m.G0 = c + 48
	return g
h:
	if l1 == 0 {
		s = l2
		goto f
	}
	if l2&-2 != 2 {
		s = l2
		goto f
	}
	k = l1
	t = l2
	goto i
c:
	ag = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 16864209
	ah = m.G0
	b = ah - 64
	m.G0 = b
	if h != 0 {
		goto m
	}
	ai = Fn4784(m)
	a = m.M
	l = ai
n:
	aj = Fn4770(m, l)
	a = m.M
	if aj == 0 {
		goto o
	}
	if v == 0 {
		d = l
		goto b
	}
	ak = Fn4771(m, l)
	a = m.M
	if ak == 5 {
		d = l
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[112]))
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	al = Fn4103(m, E, 16865946, b)
	a = m.M
	d = D
b:
	m.G0 = b + 64
	if d == 0 {
		g = ag
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	ap = Fn4043(m, f, X, 0, c+24)
	a = m.M
	if -1 < ap {
		goto q
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if I != -5524 {
		goto r
	}
	Fn4127(m)
	a = m.M
	J = 0
s:
	ar = Fn4121(m, f, J)
	a = m.M
	if ar == 0 {
		N = -1
		goto t
	}
	n = Fn4110(m, f)
	a = m.M
	p = Fn1101(m, n)
	a = m.M
	if p != 0 {
		goto u
	}
	q = n
d:
	Fn4100(m, f, q)
	a = m.M
	N = 0
t:
	if -1 < N {
		g = H
		goto a
	}
	O = 0
	P = f + 88
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if r == O {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		goto e
	}
	Fn2144(m, r)
	a = m.M
e:
	g = H
	goto a
g:
	A = 0
	af = *(*int32)(unsafe.Add(a, uint32(k+12)))
	B = Fn2163(m, af)
	a = m.M
	if B < A {
		g = A
		goto a
	}
	u = i
	v = B
	goto c
j:
	if t != 3 {
		goto g
	}
	u = i
	v = 0
	goto c
k:
	ac = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	z = ad
	goto l
m:
	C = Fn4786(m, h)
	a = m.M
	if C != 0 {
		l = C
		goto n
	}
	d = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	ao = Fn4103(m, E, 16981939, b+16)
	a = m.M
	d = D
	goto b
o:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[112]))
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
		am = Fn4103(m, G, 17023206, b+32)
		a = m.M
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	an = Fn4103(m, G, 17023248, b+48)
	a = m.M
	d = F
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	S = c + 24
	T = 0
	as = Fn5336(m, f, d, S, T, u, c+16)
	a = m.M
	at = Fn4035(m, S, T)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as < 0 {
		goto v
	}
	U = 20198636
w:
	g = U
	goto a
r:
	aq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[113])))
	J = aq
	goto s
u:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		q = p
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		q = p
		goto d
	}
	Fn2144(m, n)
	a = m.M
	q = p
	goto d
v:
	U = au
	goto w
}
func Fn5363(m *base.Module, l0 int32, l1 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, _consts[114]))
	at = Fn4595(m, as, -1, 0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	if 134217727 < uint32(E) {
		goto c
	}
	j = Fn2362(m, E<<4)
	a = m.M
	if j == 0 {
		goto c
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[116]))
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
	D = *(*int64)(unsafe.Add(a, _consts[115]))
	v = *(*int32)(unsafe.Add(a, _consts[114]))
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
	Fn4611(m, v)
	a = m.M
m:
	g = base.I32_wrap_i64(D)
	if -1 < g {
		goto n
	}
	Fn4147(m, 16960581, 265)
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
	X = 16898001
	y = 0
	aC = m.G0
	c = aC - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	r = Fn4648(m, X, y)
	a = m.M
	if r < y {
		h = y
		goto b
	}
	if r != 0 {
		goto p
	}
	h = 20198636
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
	Fn2144(m, d)
	a = m.M
	i = z
a:
	Fn2365(m, j)
	a = m.M
	C = i
f:
	m.G0 = f + 16
	return C
c:
	aH = 0
	A = *(*int32)(unsafe.Add(a, _consts[114]))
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
	Fn4611(m, A)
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
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[82])))
	if u == af {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[82]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83]))) = aM + -1
	Fn2197(m, u)
	a = m.M
	e = u
w:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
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
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	if p == K {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83]))) = ay + -1
	Fn2197(m, p)
	a = m.M
	b = p
z:
	if g != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
B:
	R = *(*int32)(unsafe.Add(a, _consts[11]))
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
	L = Fn4220(m, 20187664)
	a = m.M
	if L == 0 {
		Q = K
		goto g
	}
	b = L
	goto z
A:
	N = Fn2363(m, g, 4)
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
	Fn2144(m, b)
	a = m.M
h:
	az = Fn4137(m)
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
		aE = Fn4649(m, c+8, c+4)
		a = m.M
		h = aE
		goto b
	}
	aF = Fn4650(m, c+8, c+4, 0, r)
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
	ag = Fn4220(m, 20187664)
	a = m.M
	if ag == 0 {
		goto C
	}
	e = ag
	goto w
}
func Fn5380(m *base.Module, l0 int32) {
	a := m.M
	var V, W, X, Y, Z, aa, s, n, c, t, ab, ac, ad, u, v, b int32
	var d, w, e, o, p, x, ae, af, ag, ah, y, ai, aj, z, ak, A int32
	var f, B, C, al, am, D, g, E, F, G, an, H, ao, ap, I, aq int32
	var J, h, K, L, ar, as, N, i, O, P, Q, at, j, q, k, au int32
	var R, S, av, r, l, aw, T int32
	var ax, U, ay int64
	_, _, _, _ = Z, ac, au, aw
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[117]))
	if W == V {
		goto f
	}
	if l0 != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn4116(m, X, 16954805)
	a = m.M
	U = -1
i:
	Y = *(*int32)(unsafe.Add(a, _consts[114]))
	Z = Fn4595(m, Y, -1, 0)
	a = m.M
	aa = 0
	s = *(*int32)(unsafe.Add(a, _consts[116]))
	if s == aa {
		goto j
	}
	n = s
k:
	c = *(*int32)(unsafe.Add(a, uint32(n+20)))
	t = c + 4
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	ac = Fn4595(m, ab, -1, 0)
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
	Fn4611(m, q)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S != 0 {
		n = S
		goto k
	}
j:
	av = 0
	r = *(*int32)(unsafe.Add(a, _consts[114]))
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
	Fn4611(m, r)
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
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	af = Fn12625(m, ae)
	a = m.M
	Fn4723(m, af, 1, 16865749, 16928359, -1)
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
	ap = Fn4035(m, p, 1)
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
	Fn2144(m, h)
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
	Fn2144(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	Fn2361(m, b)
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
	aj = Fn4035(m, p, 1)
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
	Fn2144(m, f)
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
	Fn2144(m, g)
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
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = Fn4103(m, D, 16909193, t)
	a = m.M
	d = t
b:
	m.G0 = b + 16
	return d
d:
	c = 0
	k = Fn5526(m, l0, i, j, h, b+12, c)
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
	x = Fn2364(m, G, w<<2)
	a = m.M
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = x
i:
	l = 1
	H = Fn5526(m, l0, i, j, h, b+12, l)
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
	K = Fn1132(m, J)
	a = m.M
	d = c
	goto b
}
func Fn5542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, r, s, ab, i, k, t, u, l, v, w, c, d, x, y int32
	var z, A, B, C, D, ac, ad, f, j, E, F, ae, G, af, g, H int32
	var I, J, ag, n, b, K, o, L, e, N, O, P, Q, R, S, T int32
	var ah, p, U, ai, V, W, X, Y, aj, q, Z, ak int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(l1 < h) {
		aa = *(*int32)(unsafe.Add(a, _consts[53]))
		Fn4116(m, aa, 16929531)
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
	z = Fn2162(m, d, c, 0)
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
	Fn2144(m, d)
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
	Fn2144(m, c)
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
	X = 16929531
	Y = 20162580
n:
	aj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn4116(m, aj, X)
	a = m.M
o:
	q = -1
c:
	Z = q
k:
	return Z
l:
	ak = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn4116(m, ak, 16881473)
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
	P = Fn2162(m, b, e, 0)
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
	Fn2144(m, e)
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
	Fn2144(m, b)
	a = m.M
e:
	if P < 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if H == ah {
		goto s
	}
	X = 16881473
	Y = 20162324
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
func Fn5551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, r, s, ab, i, k, t, u, l, v, w, c, d, x, y int32
	var z, A, B, C, D, ac, ad, f, j, E, F, ae, G, af, g, H int32
	var I, J, ag, n, b, K, o, L, e, N, O, P, Q, R, S, T int32
	var ah, p, U, ai, V, W, X, Y, aj, q, Z, ak int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(l1 < h) {
		aa = *(*int32)(unsafe.Add(a, _consts[53]))
		Fn4116(m, aa, 16929531)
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
	z = Fn2162(m, d, c, 0)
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
	Fn2144(m, d)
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
	Fn2144(m, c)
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
	X = 16929531
	Y = 20162580
n:
	aj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn4116(m, aj, X)
	a = m.M
o:
	q = -1
c:
	Z = q
k:
	return Z
l:
	ak = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn4116(m, ak, 16881473)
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
	P = Fn2162(m, e, b, 0)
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
	Fn2144(m, e)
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
	Fn2144(m, b)
	a = m.M
e:
	if P < 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if H == ah {
		goto s
	}
	X = 16881473
	Y = 20162324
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
func Fn5642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, x, y, i, z, j, A, B, C, D, k, c, l, n, o, d int32
	var p, q, r, e, s, t, u, f, v, h, w, b int32
	g = l0 + 120
	x = Fn2158(m, l1, 20296508, g)
	a = m.M
	if x < 0 {
		goto a
	}
	y = Fn2158(m, l1, 20297508, l0+112)
	a = m.M
	if y < 0 {
		goto a
	}
	i = l0 + 108
	z = Fn2158(m, l1, 20297392, i)
	a = m.M
	if z < 0 {
		goto a
	}
	j = l0 + 116
	A = Fn2158(m, l1, 20297572, j)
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
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16842029)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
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
	Fn2144(m, e)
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
	Fn2144(m, f)
	a = m.M
	b = h
b:
	return b
}
func Fn5679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn2364(m, w, l+2)
	a = m.M
	if e != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn1132(m, x)
	a = m.M
	return -1
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if B != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, C, 16950429)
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
	Fn4116(m, A, 16921336)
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
	b = Fn5693(m, l0, l1, q)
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
	Fn4116(m, E, 16950429)
	a = m.M
	return -1
b:
	return t
l:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b
	F = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	f = Fn2364(m, F, b+1)
	a = m.M
	if f != 0 {
		goto m
	}
	G = Fn4137(m)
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
func Fn5689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2144(m, l)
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
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	if g == ag {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = ai + -1
	Fn2197(m, g)
	a = m.M
	c = g
m:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	n = c + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	D = c + -4
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | aj&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = y
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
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
	k = Fn2364(m, au, Q)
	a = m.M
	if k != 0 {
		goto p
	}
o:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = Fn1132(m, av)
	a = m.M
	return -1
c:
	if 1024 < uint32(l1) {
		goto q
	}
	b = l1<<4 + 20252432
a:
	if b != 0 {
		goto r
	}
	return -1
l:
	x = Fn4220(m, 20190240)
	a = m.M
	if x != 0 {
		c = x
		goto m
	}
	Fn1777(m, 20193444)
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
	if r == 20193232 {
		goto t
	}
	ar = Fn2627(m, r, 20193232)
	a = m.M
	if ar == 0 {
		goto u
	}
t:
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, as, 16792923)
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
	Fn2144(m, b)
	a = m.M
e:
	return s >> 31
q:
	if 1073741823 < uint32(l1) {
		goto v
	}
	al = 0
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	if i == al {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))) = an + -1
	Fn2197(m, i)
	a = m.M
	j = i
x:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = l1
	G = 8
	*(*int32)(unsafe.Add(a, uint32(j+G))) = G
	b = j
	goto a
v:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto y
	}
	ap = Fn4137(m)
	a = m.M
	b = 0
	goto a
w:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		ao = Fn4137(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	F = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = F + 1
z:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = H + 1
A:
	Fn2197(m, d)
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
	at = Fn1792(m, J, b, l2)
	a = m.M
	s = at
	goto d
u:
	Fn4147(m, 16960634, 2799)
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
func Fn5717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = Fn4244(m, l1, l2, k, l3, 20442776, 2, 3, k, k, b+52)
	a = m.M
	if A == k {
		goto a
	}
	l = A
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = Fn5774(m, X, Y, b+48)
	a = m.M
	if Z == 0 {
		goto a
	}
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ab = Fn516(m, aa, b, B)
	a = m.M
	if ab != 0 {
		goto a
	}
	if y+l2 == 2 {
		e = B
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = Fn507(m, ac)
	a = m.M
	if d == 0 {
		goto l
	}
	if d != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, d)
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
	ao = Fn2663(m, an, 20442512)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ap != 0 {
		goto p
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn4116(m, ar, 16947183)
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
	Fn2144(m, i)
	a = m.M
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD == 0 {
		goto r
	}
	Fn515(m, b)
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
		af = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, af, 16951298)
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
	Fn4116(m, aj, 16803312)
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
	ax = Fn4103(m, aw, 17033910, c+32)
	a = m.M
	h = 0
	goto b
x:
	aA = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aB = Fn4103(m, aA, 16871433, c+16)
	a = m.M
	h = 0
	goto b
u:
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(u+e < 1) {
		au = *(*int32)(unsafe.Add(a, uint32(q+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = u
		av = Fn4103(m, au, 16937974, c)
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
	az = Fn5782(m, f, ay+g, q)
	a = m.M
	h = az
	goto b
}
func Fn5927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, f, j, v, p, w, q, x, y, z, A, k, B, C, D, E int32
	var l, F, G, H, g, n, I, J, h, K, r, d, s, i, o, L int32
	var N, O, P, Q, b int32
	var c, e, t float64
	_, _ = G, O
	u = m.G0
	f = u - 16
	m.G0 = f
	c = Fn1341(m, l0)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto f
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if p == j {
		q = j
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = w
g:
	if q != 0 {
		b = j
		goto a
	}
f:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = x
	e = m.T0[l1].(func(*base.Module, float64) float64)(m, c)
	a = m.M
	if base.F64_ne(c, c) != 0 {
		goto h
	}
	if base.F64_ne(e, e) != 0 {
		goto c
	}
h:
	t = base.F64_abs(e)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto d
	}
	if base.F64_ne(t, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	if l2 == 0 {
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, z, 16862776)
	a = m.M
	b = y
a:
	m.G0 = f + 16
	return b
c:
	if l3 == 0 {
		goto i
	}
	i = 0
	o = Fn5197(m, c, 114, i, 2, i)
	a = m.M
	if o == i {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = Fn4103(m, N, l3, f)
	a = m.M
	Fn2365(m, o)
	a = m.M
	b = L
	goto a
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(e)<<1) {
		goto b
	}
	A = 0
	k = *(*int32)(unsafe.Add(a, _consts[119]))
	if k == A {
		goto b
	}
	if k == 68 {
		goto j
	}
	if k != 18 {
		goto k
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, C, 16862517)
	a = m.M
	b = B
	goto a
b:
	H = 0
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if n == H {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = J + -1
	d = n
e:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = e
	s = d
m:
	b = s
	goto a
k:
	l = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = Fn4139(m, F, l, l)
	a = m.M
	b = l
	goto a
j:
	if base.F64_lt(t, float64(1.5)) != 0 {
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, E, 16862776)
	a = m.M
	b = D
	goto a
l:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		K = Fn4137(m)
		a = m.M
		s = K
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < r {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = r + 1
	d = h
	goto e
i:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, Q, 16862517)
	a = m.M
	b = P
	goto a
}
func Fn5966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = Fn4245(m, 16873125, l2, u, u)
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
	if aa != 20182860 {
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
	Fn4147(m, 16960771, 604)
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
	*(*int32)(unsafe.Add(a, _consts[119])) = am
	W = f
p:
	ar = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2197(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = W
	T = e
r:
	c = T
	goto a
j:
	U = Fn1341(m, o)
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
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aq, 17008420)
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
	B = Fn507(m, d)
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
	Fn2144(m, b)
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
	*(*int32)(unsafe.Add(a, _consts[119])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q != 0 {
		goto w
	}
	R = k
x:
	V = Fn12596(m, f, R)
	a = m.M
	if base.F64_ne(base.F64_abs(V), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		W = V
		goto p
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = 68
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ao, 16862776)
	a = m.M
	c = P
	goto a
w:
	R = Q>>31 ^ 2147483647
	goto x
q:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		au = Fn4137(m)
		a = m.M
		T = au
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20182860
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < S {
		e = n
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = S + 1
	e = n
	goto h
}
func Fn6069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, S, aT, T, aU, aV, U, aW, aX, aY int32
	var aZ, a0, E, e, F, V, a1, b, p, g, W, X, Y, q, i, Z int32
	var a2, G, H, aa, ab, ac, ad, r, y, ae, I, af, ag, ah, ai, z int32
	var a3, aj, ak, s, j, a4, al, f, J, am, a5, c, t, h, an, ao int32
	var ap, u, k, aq, a6, K, L, ar, as, at, au, v, A, av, N, aw int32
	var ax, ay, az, B, a7, aA, aB, w, l, a8, aC, x int32
	var n, C, aD, aE, aF, O, aG, aH, P, o, D, aI, aJ, aK, Q, aL int64
	var aM, R int64
	_, _, _, _, _, _ = a1, a3, a4, a5, a7, a8
	aN = m.G0
	d = aN - 48
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&16 == 0 {
		goto h
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aR, 16904423)
	a = m.M
	x = aQ
a:
	m.G0 = d + 48
	return x
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aS+80)))
	if S != 0 {
		goto i
	}
	T = 0
j:
	if T == 0 {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, aV, 16951514)
		a = m.M
		x = aU
		goto a
	}
	U = 0
	aW = Fn516(m, l1, d+4, U)
	a = m.M
	if aW == -1 {
		x = U
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aX < 2 {
		goto k
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4116(m, aZ, 16887575)
	a = m.M
	Fn515(m, d+4)
	a = m.M
	x = aY
	goto a
i:
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	T = base.B2i32(aT != 0)
	goto j
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 < 2049 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, E)
	a = m.M
	e = l0 + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F != 0 {
		goto m
	}
	V = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	if F != 0 {
		a1 = Fn4595(m, e, -1, 1)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	C = base.I64_extend_i32_u(g)
	if uint64(2305843009213693951-n) < uint64(C) {
		goto o
	}
	W = 64
	aD = n & 63
	aE = 0
	X = base.B2i32(aD == aE)
	Y = base.B2i32(n != aE) & X
	if Y != 0 {
		goto p
	}
	q = base.I32_wrap_i64(aD)
q:
	i = W - q
	if uint32(i) < uint32(g) {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto s
	}
	base.MemoryCopy(m, Z+q, p, g)
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	P = n + C
c:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a3 = base.B2i32(z == 1)
	if z == 1 {
		goto t
	}
	aj = z
u:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aj)
	if z == 1 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ak&1 == 0 {
		goto e
	}
	s = ak
v:
	if s&2 == 0 {
		goto w
	}
	Fn4674(m, e, 1904, e)
	a = m.M
d:
	if E != 0 {
		goto x
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn515(m, d+4)
	a = m.M
	x = 20198636
	goto a
l:
	f = l0 + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J != 0 {
		goto y
	}
	am = 1
z:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(am)
	if J != 0 {
		a5 = Fn4595(m, f, -1, 1)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	D = base.I64_extend_i32_u(h)
	if uint64(2305843009213693951-o) < uint64(D) {
		goto A
	}
	an = 64
	aI = o & 63
	aJ = 0
	ao = base.B2i32(aI == aJ)
	ap = base.B2i32(o != aJ) & ao
	if ap != 0 {
		goto B
	}
	u = base.I32_wrap_i64(aI)
C:
	k = an - u
	if uint32(k) < uint32(h) {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto E
	}
	base.MemoryCopy(m, aq+u, t, h)
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	R = o + D
f:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
A:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a7 = base.B2i32(B == 1)
	if B == 1 {
		goto F
	}
	aA = B
G:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aA)
	if B == 1 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aB&1 == 0 {
		goto g
	}
	w = aB
H:
	if w&2 == 0 {
		goto I
	}
	Fn4674(m, f, 1904, f)
	a = m.M
J:
	goto b
m:
	V = F
	goto n
r:
	if q != 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if X^Y != 0 {
		goto L
	}
	Fn8114(m, H, G, 1)
	a = m.M
L:
	aF = C & 63
	if aF == 0 {
		goto M
	}
	aa = base.I32_wrap_i64(aF)
N:
	ab = g - aa
	Fn8114(m, H, p, int32(uint32(ab)>>6))
	a = m.M
	ac = ab & -64
	ad = g - ac
	if ad == 0 {
		goto O
	}
	base.MemoryCopy(m, G, p+ac, ad)
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	P = n + C
	goto c
p:
	q = W
	goto q
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto P
	}
	base.MemoryCopy(m, r+q, p, i)
P:
	O = n + base.I64_extend_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	ae = p + i
	if O == 0 {
		goto Q
	}
	Fn8114(m, y, r, 1)
	a = m.M
Q:
	I = g - i
	aG = base.I64_extend_i32_u(I)
	aH = aG & 63
	if aH == 0 {
		goto R
	}
	af = base.I32_wrap_i64(aH)
S:
	ag = I - af
	Fn8114(m, y, ae, int32(uint32(ag)>>6))
	a = m.M
	ah = ag & -64
	ai = I - ah
	if ai == 0 {
		goto T
	}
	base.MemoryCopy(m, r, ae+ah, ai)
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	P = O + aG
	goto c
M:
	aa = 64
	goto N
R:
	af = 64
	goto S
t:
	aj = 0
	goto u
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	goto e
w:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a4 = base.B2i32(j == s&255)
	if j == s&255 {
		goto V
	}
	al = j
W:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(al)
	if j == s&255 {
		goto d
	}
	if j&1 != 0 {
		s = j
		goto v
	}
	goto U
V:
	al = 0
	goto W
x:
	Fn4781(m, E)
	a = m.M
	goto b
y:
	am = J
	goto z
D:
	if u != 0 {
		goto X
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao^ap != 0 {
		goto Y
	}
	Fn8114(m, L, K, 1)
	a = m.M
Y:
	aK = D & 63
	if aK == 0 {
		goto Z
	}
	ar = base.I32_wrap_i64(aK)
aa:
	as = h - ar
	Fn8114(m, L, t, int32(uint32(as)>>6))
	a = m.M
	at = as & -64
	au = h - at
	if au == 0 {
		goto ab
	}
	base.MemoryCopy(m, K, t+at, au)
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	R = o + D
	goto f
B:
	u = an
	goto C
X:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto ac
	}
	base.MemoryCopy(m, v+u, t, k)
ac:
	Q = o + base.I64_extend_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	av = t + k
	if Q == 0 {
		goto ad
	}
	Fn8114(m, A, v, 1)
	a = m.M
ad:
	N = h - k
	aL = base.I64_extend_i32_u(N)
	aM = aL & 63
	if aM == 0 {
		goto ae
	}
	aw = base.I32_wrap_i64(aM)
af:
	ax = N - aw
	Fn8114(m, A, av, int32(uint32(ax)>>6))
	a = m.M
	ay = ax & -64
	az = N - ay
	if az == 0 {
		goto ag
	}
	base.MemoryCopy(m, v, av+ay, az)
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	R = Q + aL
	goto f
Z:
	ar = 64
	goto aa
ae:
	aw = 64
	goto af
F:
	aA = 0
	goto G
g:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	goto g
I:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a8 = base.B2i32(l == w&255)
	if l == w&255 {
		goto ai
	}
	aC = l
aj:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aC)
	if l == w&255 {
		goto J
	}
	if l&1 != 0 {
		w = l
		goto H
	}
	goto ah
ai:
	aC = 0
	goto aj
}
func Fn6083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, S, aT, T, aU, aV, U, aW, aX, aY int32
	var aZ, a0, E, e, F, V, a1, b, p, g, W, X, Y, q, i, Z int32
	var a2, G, H, aa, ab, ac, ad, r, y, ae, I, af, ag, ah, ai, z int32
	var a3, aj, ak, s, j, a4, al, f, J, am, a5, c, t, h, an, ao int32
	var ap, u, k, aq, a6, K, L, ar, as, at, au, v, A, av, N, aw int32
	var ax, ay, az, B, a7, aA, aB, w, l, a8, aC, x int32
	var n, C, aD, aE, aF, O, aG, aH, P, o, D, aI, aJ, aK, Q, aL int64
	var aM, R int64
	_, _, _, _, _, _ = a1, a3, a4, a5, a7, a8
	aN = m.G0
	d = aN - 48
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&16 == 0 {
		goto h
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aR, 16904423)
	a = m.M
	x = aQ
a:
	m.G0 = d + 48
	return x
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aS+80)))
	if S != 0 {
		goto i
	}
	T = 0
j:
	if T == 0 {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, aV, 16951514)
		a = m.M
		x = aU
		goto a
	}
	U = 0
	aW = Fn516(m, l1, d+4, U)
	a = m.M
	if aW == -1 {
		x = U
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aX < 2 {
		goto k
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4116(m, aZ, 16887575)
	a = m.M
	Fn515(m, d+4)
	a = m.M
	x = aY
	goto a
i:
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	T = base.B2i32(aT != 0)
	goto j
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 < 2049 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, E)
	a = m.M
	e = l0 + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F != 0 {
		goto m
	}
	V = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	if F != 0 {
		a1 = Fn4595(m, e, -1, 1)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	C = base.I64_extend_i32_u(g)
	if uint64(2305843009213693951-n) < uint64(C) {
		goto o
	}
	W = 64
	aD = n & 63
	aE = 0
	X = base.B2i32(aD == aE)
	Y = base.B2i32(n != aE) & X
	if Y != 0 {
		goto p
	}
	q = base.I32_wrap_i64(aD)
q:
	i = W - q
	if uint32(i) < uint32(g) {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto s
	}
	base.MemoryCopy(m, Z+q, p, g)
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	P = n + C
c:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a3 = base.B2i32(z == 1)
	if z == 1 {
		goto t
	}
	aj = z
u:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aj)
	if z == 1 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ak&1 == 0 {
		goto e
	}
	s = ak
v:
	if s&2 == 0 {
		goto w
	}
	Fn4674(m, e, 1904, e)
	a = m.M
d:
	if E != 0 {
		goto x
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn515(m, d+4)
	a = m.M
	x = 20198636
	goto a
l:
	f = l0 + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J != 0 {
		goto y
	}
	am = 1
z:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(am)
	if J != 0 {
		a5 = Fn4595(m, f, -1, 1)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	D = base.I64_extend_i32_u(h)
	if uint64(2305843009213693951-o) < uint64(D) {
		goto A
	}
	an = 64
	aI = o & 63
	aJ = 0
	ao = base.B2i32(aI == aJ)
	ap = base.B2i32(o != aJ) & ao
	if ap != 0 {
		goto B
	}
	u = base.I32_wrap_i64(aI)
C:
	k = an - u
	if uint32(k) < uint32(h) {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto E
	}
	base.MemoryCopy(m, aq+u, t, h)
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	R = o + D
f:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
A:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a7 = base.B2i32(B == 1)
	if B == 1 {
		goto F
	}
	aA = B
G:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aA)
	if B == 1 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aB&1 == 0 {
		goto g
	}
	w = aB
H:
	if w&2 == 0 {
		goto I
	}
	Fn4674(m, f, 1904, f)
	a = m.M
J:
	goto b
m:
	V = F
	goto n
r:
	if q != 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if X^Y != 0 {
		goto L
	}
	Fn8124(m, H, G, 1)
	a = m.M
L:
	aF = C & 63
	if aF == 0 {
		goto M
	}
	aa = base.I32_wrap_i64(aF)
N:
	ab = g - aa
	Fn8124(m, H, p, int32(uint32(ab)>>6))
	a = m.M
	ac = ab & -64
	ad = g - ac
	if ad == 0 {
		goto O
	}
	base.MemoryCopy(m, G, p+ac, ad)
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	P = n + C
	goto c
p:
	q = W
	goto q
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto P
	}
	base.MemoryCopy(m, r+q, p, i)
P:
	O = n + base.I64_extend_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	ae = p + i
	if O == 0 {
		goto Q
	}
	Fn8124(m, y, r, 1)
	a = m.M
Q:
	I = g - i
	aG = base.I64_extend_i32_u(I)
	aH = aG & 63
	if aH == 0 {
		goto R
	}
	af = base.I32_wrap_i64(aH)
S:
	ag = I - af
	Fn8124(m, y, ae, int32(uint32(ag)>>6))
	a = m.M
	ah = ag & -64
	ai = I - ah
	if ai == 0 {
		goto T
	}
	base.MemoryCopy(m, r, ae+ah, ai)
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	P = O + aG
	goto c
M:
	aa = 64
	goto N
R:
	af = 64
	goto S
t:
	aj = 0
	goto u
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	goto e
w:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a4 = base.B2i32(j == s&255)
	if j == s&255 {
		goto V
	}
	al = j
W:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(al)
	if j == s&255 {
		goto d
	}
	if j&1 != 0 {
		s = j
		goto v
	}
	goto U
V:
	al = 0
	goto W
x:
	Fn4781(m, E)
	a = m.M
	goto b
y:
	am = J
	goto z
D:
	if u != 0 {
		goto X
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao^ap != 0 {
		goto Y
	}
	Fn8124(m, L, K, 1)
	a = m.M
Y:
	aK = D & 63
	if aK == 0 {
		goto Z
	}
	ar = base.I32_wrap_i64(aK)
aa:
	as = h - ar
	Fn8124(m, L, t, int32(uint32(as)>>6))
	a = m.M
	at = as & -64
	au = h - at
	if au == 0 {
		goto ab
	}
	base.MemoryCopy(m, K, t+at, au)
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	R = o + D
	goto f
B:
	u = an
	goto C
X:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto ac
	}
	base.MemoryCopy(m, v+u, t, k)
ac:
	Q = o + base.I64_extend_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	av = t + k
	if Q == 0 {
		goto ad
	}
	Fn8124(m, A, v, 1)
	a = m.M
ad:
	N = h - k
	aL = base.I64_extend_i32_u(N)
	aM = aL & 63
	if aM == 0 {
		goto ae
	}
	aw = base.I32_wrap_i64(aM)
af:
	ax = N - aw
	Fn8124(m, A, av, int32(uint32(ax)>>6))
	a = m.M
	ay = ax & -64
	az = N - ay
	if az == 0 {
		goto ag
	}
	base.MemoryCopy(m, v, av+ay, az)
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	R = Q + aL
	goto f
Z:
	ar = 64
	goto aa
ae:
	aw = 64
	goto af
F:
	aA = 0
	goto G
g:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	goto g
I:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a8 = base.B2i32(l == w&255)
	if l == w&255 {
		goto ai
	}
	aC = l
aj:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aC)
	if l == w&255 {
		goto J
	}
	if l&1 != 0 {
		w = l
		goto H
	}
	goto ah
ai:
	aC = 0
	goto aj
}
func Fn6100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, F, p, G, q, H, I, r, J, K, L int32
	var N, O, l, c, n, s, P, Q, R, S, T, j, U, t, u, g int32
	var e, V, v, d, o, w, W, X, Y, Z, aa, k, ab, x, y, h int32
	var f, ac, z, i int32
	_, _, _, _, _, _, _, _ = P, T, U, V, W, aa, ab, ac
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto f
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, E, 16904423)
	a = m.M
	i = D
a:
	m.G0 = b + 48
	return i
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(F+80)))
	if p != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, I, 16951514)
		a = m.M
		i = H
		goto a
	}
	r = 0
	J = Fn516(m, l1, b+4, r)
	a = m.M
	if J == -1 {
		i = r
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K < 2 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4116(m, N, 16887575)
	a = m.M
	Fn515(m, b+4)
	a = m.M
	i = L
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = base.B2i32(G != 0)
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O < 2049 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, l)
	a = m.M
	c = l0 + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto k
	}
	s = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	if n != 0 {
		P = Fn4595(m, c, -1, 1)
		a = m.M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn8153(m, Q, R, S)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = base.B2i32(j == 1)
	if j == 1 {
		goto m
	}
	t = j
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	if j == 1 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u&1 == 0 {
		goto d
	}
	g = u
o:
	if g&2 == 0 {
		goto p
	}
	Fn4674(m, c, 1904, c)
	a = m.M
c:
	if l != 0 {
		goto q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn515(m, b+4)
	a = m.M
	i = 20198636
	goto a
j:
	d = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		goto r
	}
	w = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	if o != 0 {
		W = Fn4595(m, d, -1, 1)
		a = m.M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = Fn8153(m, X, Y, Z)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto t
	}
	x = k
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	if k == 1 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y&1 == 0 {
		goto e
	}
	h = y
v:
	if h&2 == 0 {
		goto w
	}
	Fn4674(m, d, 1904, d)
	a = m.M
x:
	goto b
k:
	s = n
	goto l
m:
	t = 0
	goto n
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto d
p:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = base.B2i32(e == g&255)
	if e == g&255 {
		goto z
	}
	v = e
A:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto o
	}
	goto y
z:
	v = 0
	goto A
q:
	Fn4781(m, l)
	a = m.M
	goto b
r:
	w = o
	goto s
t:
	x = 0
	goto u
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto e
w:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(f == h&255)
	if f == h&255 {
		goto C
	}
	z = f
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if f == h&255 {
		goto x
	}
	if f&1 != 0 {
		h = f
		goto v
	}
	goto B
C:
	z = 0
	goto D
}
func Fn6108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, F, p, G, q, H, I, r, J, K, L int32
	var N, O, l, c, n, s, P, Q, R, S, T, j, U, t, u, g int32
	var e, V, v, d, o, w, W, X, Y, Z, aa, k, ab, x, y, h int32
	var f, ac, z, i int32
	_, _, _, _, _, _, _, _ = P, T, U, V, W, aa, ab, ac
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto f
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, E, 16904423)
	a = m.M
	i = D
a:
	m.G0 = b + 48
	return i
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(F+80)))
	if p != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, I, 16951514)
		a = m.M
		i = H
		goto a
	}
	r = 0
	J = Fn516(m, l1, b+4, r)
	a = m.M
	if J == -1 {
		i = r
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K < 2 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4116(m, N, 16887575)
	a = m.M
	Fn515(m, b+4)
	a = m.M
	i = L
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = base.B2i32(G != 0)
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O < 2049 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, l)
	a = m.M
	c = l0 + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto k
	}
	s = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	if n != 0 {
		P = Fn4595(m, c, -1, 1)
		a = m.M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn8162(m, Q, R, S)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = base.B2i32(j == 1)
	if j == 1 {
		goto m
	}
	t = j
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	if j == 1 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u&1 == 0 {
		goto d
	}
	g = u
o:
	if g&2 == 0 {
		goto p
	}
	Fn4674(m, c, 1904, c)
	a = m.M
c:
	if l != 0 {
		goto q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn515(m, b+4)
	a = m.M
	i = 20198636
	goto a
j:
	d = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		goto r
	}
	w = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	if o != 0 {
		W = Fn4595(m, d, -1, 1)
		a = m.M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = Fn8162(m, X, Y, Z)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto t
	}
	x = k
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	if k == 1 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y&1 == 0 {
		goto e
	}
	h = y
v:
	if h&2 == 0 {
		goto w
	}
	Fn4674(m, d, 1904, d)
	a = m.M
x:
	goto b
k:
	s = n
	goto l
m:
	t = 0
	goto n
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto d
p:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = base.B2i32(e == g&255)
	if e == g&255 {
		goto z
	}
	v = e
A:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto o
	}
	goto y
z:
	v = 0
	goto A
q:
	Fn4781(m, l)
	a = m.M
	goto b
r:
	w = o
	goto s
t:
	x = 0
	goto u
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto e
w:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(f == h&255)
	if f == h&255 {
		goto C
	}
	z = f
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if f == h&255 {
		goto x
	}
	if f&1 != 0 {
		h = f
		goto v
	}
	goto B
C:
	z = 0
	goto D
}
func Fn6123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, F, p, G, q, H, I, r, J, K, L int32
	var N, O, l, c, n, s, P, Q, R, S, T, j, U, t, u, g int32
	var e, V, v, d, o, w, W, X, Y, Z, aa, k, ab, x, y, h int32
	var f, ac, z, i int32
	_, _, _, _, _, _, _, _ = P, T, U, V, W, aa, ab, ac
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto f
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, E, 16904423)
	a = m.M
	i = D
a:
	m.G0 = b + 48
	return i
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(F+80)))
	if p != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, I, 16951514)
		a = m.M
		i = H
		goto a
	}
	r = 0
	J = Fn516(m, l1, b+4, r)
	a = m.M
	if J == -1 {
		i = r
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K < 2 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4116(m, N, 16887575)
	a = m.M
	Fn515(m, b+4)
	a = m.M
	i = L
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = base.B2i32(G != 0)
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O < 2049 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, l)
	a = m.M
	c = l0 + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto k
	}
	s = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	if n != 0 {
		P = Fn4595(m, c, -1, 1)
		a = m.M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn8175(m, Q, R, S)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = base.B2i32(j == 1)
	if j == 1 {
		goto m
	}
	t = j
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	if j == 1 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u&1 == 0 {
		goto d
	}
	g = u
o:
	if g&2 == 0 {
		goto p
	}
	Fn4674(m, c, 1904, c)
	a = m.M
c:
	if l != 0 {
		goto q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn515(m, b+4)
	a = m.M
	i = 20198636
	goto a
j:
	d = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		goto r
	}
	w = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	if o != 0 {
		W = Fn4595(m, d, -1, 1)
		a = m.M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = Fn8175(m, X, Y, Z)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto t
	}
	x = k
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	if k == 1 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y&1 == 0 {
		goto e
	}
	h = y
v:
	if h&2 == 0 {
		goto w
	}
	Fn4674(m, d, 1904, d)
	a = m.M
x:
	goto b
k:
	s = n
	goto l
m:
	t = 0
	goto n
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto d
p:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = base.B2i32(e == g&255)
	if e == g&255 {
		goto z
	}
	v = e
A:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto o
	}
	goto y
z:
	v = 0
	goto A
q:
	Fn4781(m, l)
	a = m.M
	goto b
r:
	w = o
	goto s
t:
	x = 0
	goto u
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto e
w:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(f == h&255)
	if f == h&255 {
		goto C
	}
	z = f
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if f == h&255 {
		goto x
	}
	if f&1 != 0 {
		h = f
		goto v
	}
	goto B
C:
	z = 0
	goto D
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn4244(m, l1, l2, h, l3, 20451960, s, s, h, h, n+12)
	a = m.M
	if t == h {
		e = h
		goto a
	}
	u = t
l:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	c = Fn507(m, T)
	a = m.M
	if c == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, c)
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
	Fn4116(m, ag, 16928939)
	a = m.M
	e = af
	goto a
g:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ae, 16908703)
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
		W = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, W, 16951298)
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
	Fn4116(m, aa, 16803312)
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
		ah = *(*int32)(unsafe.Add(a, _consts[121]))
		e = ah
		goto a
	}
	f = Fn743(m, d, 0)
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
		ak = Fn4595(m, b, -1, 1)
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
	Fn4674(m, b, 1904, b)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(f+260)))
	ao = Fn744(m, f, an)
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
	Fn8177(m, O, N, J, d)
	a = m.M
	goto i
A:
	P = 0
	goto B
k:
	Fn4734(m, 16895877, 16953874)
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
func Fn6131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = Fn4244(m, l1, l2, h, l3, 20452032, A, A, h, h, p+12)
	a = m.M
	if B == h {
		e = h
		goto a
	}
	C = B
m:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	d = Fn507(m, aj)
	a = m.M
	if d == 0 {
		goto n
	}
	if d != 0 {
		goto o
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, d)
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
	Fn4116(m, aw, 16928939)
	a = m.M
	e = av
	goto a
g:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, au, 16908703)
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
		am = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, am, 16951298)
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
	Fn4116(m, aq, 16803312)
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
		ax = *(*int32)(unsafe.Add(a, _consts[122]))
		e = ax
		goto a
	}
	i = Fn2362(m, b)
	a = m.M
	if i == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		az = Fn1132(m, ay)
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
		aA = Fn4595(m, c, -1, 1)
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
	Fn4674(m, c, 1904, c)
	a = m.M
i:
	if b < 1073741823 {
		goto D
	}
	aD = Fn4137(m)
	a = m.M
	z = aD
k:
	Fn2365(m, i)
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
	Fn8177(m, T, S, i, b)
	a = m.M
	goto h
z:
	U = 0
	goto A
j:
	Fn4734(m, 16895877, 16953874)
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
	k = Fn3042(m, b<<1, 127)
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
	aP = *(*int32)(unsafe.Add(a, _consts[123]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i+ag))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(ah)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, _consts[123]))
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
	aG = *(*int32)(unsafe.Add(a, _consts[123]))
	Z = i + v
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	w = 4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(aa)>>(uint(w)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aH)
	ab = 1
	aI = *(*int32)(unsafe.Add(a, _consts[123]))
	ac = 15
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+aa&ac))))
	*(*uint8)(unsafe.Add(a, uint32(g+ab))) = uint8(aJ)
	ad = 2
	aK = *(*int32)(unsafe.Add(a, _consts[123]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(Z+ab))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(ae)>>(uint(w)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(g+ad))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[123]))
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
func Fn6321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = t + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 20198636
	u = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = u + 1
j:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = v
	*(*int64)(unsafe.Add(a, uint32(b+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 20198636
	k = 20
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	if e == w {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = ac + -1
	Fn2197(m, e)
	a = m.M
	c = e
l:
	y = Fn2363(m, k, 4)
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
	Fn2144(m, c)
	a = m.M
b:
	ad = Fn4137(m)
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
	Fn2144(m, o)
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
	Fn2144(m, p)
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
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return h
m:
	C = *(*int32)(unsafe.Add(a, _consts[11]))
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
	x = Fn4220(m, 20187664)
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
	R = 20456968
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
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = Fn4103(m, an, 16923199, f)
	a = m.M
	g = am
f:
	m.G0 = f + 16
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if X == 20198044 {
		goto h
	}
	ap = Fn2627(m, X, 20198044)
	a = m.M
	if ap != 0 {
		goto h
	}
	aq = Fn4136(m)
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
func Fn6355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aS, d, e, T, U, h, aT, i, V, aU, j, aV, v, aW, W, X int32
	var w, Y, Z, aX, x, aY, aa, aZ, a0, a1, a2, k, ab, a3, a4, a5 int32
	var ac, y, l, z, A, ad, ae, af, B, ag, a6, ah, C, D, n, ai int32
	var a7, o, a8, E, a9, aj, ak, F, al, am, ba, G, bb, an, bc, bd int32
	var be, bf, p, ao, bg, bh, bi, ap, bj, bk, aq, bl, b, bm, bn, bo int32
	var ar, bp, f, bq, q, br, as, at, bs, bt, bu, bv, bw, au, H, r int32
	var I, J, av, aw, ax, K, ay, bx, az, L, N, by, bz, bA, bB, bC int32
	var aA, aB, s, bD, bE, c, bF, aC, aD, O, aE, t, aF, aG, P, aH int32
	var Q, aI, aJ, aK, u, aL, bG, aM, bH, R, aN, bI, S, aO, aP, aQ int32
	var aR, bJ, g int32
	_, _, _, _, _, _, _, _, _ = a2, a4, bf, bh, bp, bv, bC, bF, bI
	aS = m.G0
	d = aS - 16
	m.G0 = d
	if l2 == 0 {
		goto e
	}
	if l3 != 1 {
		goto e
	}
	if l4 == 0 {
		h = l2
		goto u
	}
e:
	e = 0
	T = 1
	U = Fn4244(m, l2, l3, e, l4, 20458504, T, T, e, e, d+12)
	a = m.M
	if U == e {
		g = e
		goto a
	}
	h = U
u:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = 20456968
	aU = m.G0
	j = aU - 16
	m.G0 = j
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i+85))))
	if aV&2 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+448)))
	if v == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if aW == V {
		k = v
		goto g
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(i+172)))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if X < 2 {
		goto f
	}
	w = W + 20
	Y = X + -1
w:
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85))))
	if aX&2 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(Z+448)))
	if x == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if aY == V {
		k = x
		goto g
	}
h:
	aa = Y + -1
	if aa != 0 {
		w = w + 4
		Y = aa
		goto w
	}
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = Fn4103(m, a1, 16923199, j)
	a = m.M
	k = a0
g:
	m.G0 = j + 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ab == 20198044 {
		goto i
	}
	a3 = Fn2627(m, ab, 20198044)
	a = m.M
	if a3 != 0 {
		goto i
	}
	a4 = Fn4136(m)
	a = m.M
	ac = 0
x:
	y = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	l = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if y == l {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if z != 0 {
		goto y
	}
	A = y
z:
	if A != l {
		goto A
	}
	D = 1
k:
	if D != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = 20456968
	a7 = m.G0
	o = a7 - 16
	m.G0 = o
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if a8&2 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if E == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if a9 == ai {
		p = E
		goto m
	}
B:
	aj = *(*int32)(unsafe.Add(a, uint32(n+172)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if ak < 2 {
		goto l
	}
	F = aj + 20
	al = ak + -1
C:
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(am+85))))
	if ba&2 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(am+448)))
	if G == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if bb == ai {
		p = G
		goto m
	}
n:
	an = al + -1
	if an != 0 {
		F = F + 4
		al = an
		goto C
	}
l:
	bc = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	bf = Fn4103(m, be, 16923199, o)
	a = m.M
	p = bd
m:
	m.G0 = o + 16
	ao = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ao == 20198044 {
		goto o
	}
	bg = Fn2627(m, ao, 20198044)
	a = m.M
	if bg != 0 {
		goto o
	}
	bh = Fn4136(m)
	a = m.M
	ap = 0
D:
	bj = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = m.G0
	b = bl - 16
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	if aq != 20198636 {
		goto E
	}
	ar = 16920033
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(b))) = 16944856
	bp = Fn4103(m, bm, 16847981, b)
	a = m.M
	m.G0 = b + 16
	g = 0
a:
	m.G0 = d + 16
	return g
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ac = a5
	goto x
j:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	bq = m.G0
	q = bq - 16
	m.G0 = q
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if br&2 != 0 {
		goto G
	}
	at = 16917258
H:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	bv = Fn4103(m, bu, at, q)
	a = m.M
	au = bt
I:
	m.G0 = q + 16
	H = *(*int32)(unsafe.Add(a, uint32(f+4)))
	r = *(*int32)(unsafe.Add(a, uint32(au+52)))
	if H == r {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto J
	}
	J = H
K:
	if J != r {
		goto L
	}
	N = 1
q:
	if N != 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	bC = Fn4103(m, bB, 17051574, d)
	a = m.M
	g = bA
	goto a
b:
	D = C
	goto k
y:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if af < 1 {
		C = ae
		goto b
	}
	B = z + 16
	ag = af
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a6 == l {
		goto N
	}
	ah = ag + -1
	if ah == 0 {
		C = ae
		goto b
	}
	B = B + 4
	ag = ah
	goto M
O:
	C = base.B2i32(l == 20217688)
	goto b
A:
	ad = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if ad != 0 {
		A = ad
		goto z
	}
	goto O
N:
	D = 1
	goto k
o:
	bi = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ap = bi
	goto D
E:
	bn = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	ar = bo
	goto F
P:
	bw = *(*int32)(unsafe.Add(a, uint32(as+12)))
	au = bw
	goto I
G:
	as = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if as != 0 {
		goto P
	}
	at = 16923433
	goto H
p:
	aA = 0
	aB = l0 + 20
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	if s == aA {
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aD = bD
	O = s
	aE = bE
R:
	t = aE + 1
	if t <= aD {
		goto r
	}
	aF = 3
	if t < 9 {
		goto S
	}
	aG = 6
T:
	P = t>>(uint(aF)%32) + t + aG
	if 536870911 < uint32(P) {
		goto s
	}
	aH = 1
	if uint32(aH) < uint32(P) {
		goto U
	}
	Q = aH
V:
	aI = Q << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if aJ == O+16 {
		goto W
	}
	aK = Fn2364(m, aJ, aI)
	a = m.M
	if aK != 0 {
		R = aK
		goto c
	}
s:
	bI = Fn4137(m)
	a = m.M
	S = -1
t:
	if S < 0 {
		g = aA
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
X:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aQ = aP + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(bJ+aR<<2))) = f
	g = 20198636
	goto a
d:
	N = L
	goto q
J:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ax < 1 {
		L = aw
		goto d
	}
	K = I + 16
	ay = ax
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if bx == r {
		goto Z
	}
	az = ay + -1
	if az == 0 {
		L = aw
		goto d
	}
	K = K + 4
	ay = az
	goto Y
aa:
	L = base.B2i32(r == 20217688)
	goto d
L:
	av = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if av != 0 {
		J = av
		goto K
	}
	goto aa
Z:
	N = 1
	goto q
Q:
	c = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB))) = c
	if c == 0 {
		bF = Fn4137(m)
		a = m.M
		S = -1
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = c + 16
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aC
	aD = aC
	O = c
	aE = 0
	goto R
r:
	S = 0
	goto t
S:
	aG = aF
	goto T
U:
	Q = P
	goto V
c:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(aN+12))) = R
	*(*int32)(unsafe.Add(a, uint32(aN+8))) = Q
	goto r
W:
	u = Fn2362(m, aI)
	a = m.M
	if u == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bG = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = bG << 2
	if aM == 0 {
		R = u
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	base.MemoryCopy(m, u, bH, aM)
	R = u
	goto c
}
func Fn6398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, c, u, d, v, w, x, y, h, z, i, e, A, f int32
	var B, C, D, E, F, G, H, I, J, K, L, j, N, O, P, k int32
	var l, Q, n, b, o, R, p, q, S, T, g int32
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if r == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, t, 16952407)
		a = m.M
		return s
	}
	c = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	v = *(*int32)(unsafe.Add(a, uint32(d+72)))
	w = *(*int32)(unsafe.Add(a, uint32(v+36)))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, 17063712, c, 1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if h == c {
		i = c
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = z
d:
	if i != 0 {
		g = c
		goto a
	}
	if x != 0 {
		goto e
	}
	e = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	f = d + 72
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B+24)))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(F+32)))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(J+28)))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	j = 0
	Fn6399(m, d, D, H, L, j)
	a = m.M
	return j
a:
	return g
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	P = *(*int32)(unsafe.Add(a, uint32(d+60)))
	if O != P {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, _consts[124])) = l
	if l != 0 {
		goto b
	}
	Fn2144(m, 20198636)
	a = m.M
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if n != 0 {
		goto g
	}
	b = 20198636
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	return b
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if R != 0 {
		goto i
	}
	return 20198636
g:
	b = n
	goto h
i:
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[124])) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, 20198636)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	T = Fn849(m, S)
	a = m.M
	g = T
	goto a
}
func Fn6413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	if p == 0 {
		c = d
		goto a
	}
	i = b & 255
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[126]))))
	if uint32(i) < uint32(q) {
		c = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[127]))))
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
func Fn6587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a6 = Fn4245(m, 16907695, l2, G, G)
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
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 20198636 {
		goto h
	}
	H = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(d))) = 16907695
	bd = Fn4103(m, ba, 16847981, d)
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
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	if b != 20198636 {
		goto k
	}
	J = 16920033
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16907695
	bk = Fn4103(m, bh, 16847981, e)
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
	if v != 20225472 {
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
	bu = Fn3169(m, c, 16993355)
	a = m.M
	if bu != 0 {
		goto o
	}
	Z = 1
	bv = Fn6584(m, l0, b, Z, 0, Z)
	a = m.M
	if bv != 0 {
		goto p
	}
	bw = m.G0
	r = bw - 16
	m.G0 = r
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if x != 20225472 {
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
	f = Fn3042(m, L, S)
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
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	bt = Fn4103(m, bs, 16783295, q)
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
	bF = Fn3169(m, c, 16993187)
	a = m.M
	if bF != 0 {
		goto H
	}
	z = 1
	bG = Fn6584(m, l0, b, z, z, z)
	a = m.M
	if bG != 0 {
		goto I
	}
	bH = m.G0
	s = bH - 16
	m.G0 = s
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if A != 20225472 {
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
	bE = Fn6585(m, l0, b, 0)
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
	h = Fn3042(m, ab, ah)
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
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	bD = Fn4103(m, bC, 16783295, r)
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
	bQ = Fn3169(m, c, 16992147)
	a = m.M
	if bQ != 0 {
		goto aa
	}
	aC = 0
	bR = Fn6584(m, l0, b, aC, aC, 1)
	a = m.M
	if bR != 0 {
		goto ab
	}
	bS = m.G0
	t = bS - 16
	m.G0 = t
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if C != 20225472 {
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
	bP = Fn6585(m, l0, b, 1)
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
	j = Fn3042(m, ap, av)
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
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	bO = Fn4103(m, bN, 16783295, s)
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
	b1 = Fn3169(m, c, 16991958)
	a = m.M
	if b1 != 0 {
		goto at
	}
	aR = 1
	b2 = Fn6584(m, l0, b, 0, aR, aR)
	a = m.M
	if b2 != 0 {
		goto au
	}
	b3 = m.G0
	u = b3 - 16
	m.G0 = u
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E != 20225472 {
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
	b0 = Fn6586(m, l0, b, 0)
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
	l = Fn3042(m, aE, aK)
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
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	bZ = Fn4103(m, bY, 16783295, t)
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
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cd, 16891292)
	a = m.M
	return cc
au:
	cb = Fn6586(m, l0, b, 1)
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
	o = Fn3042(m, aT, aZ)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ca = Fn4103(m, b9, 16783295, u)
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
func Fn6749(m *base.Module, l0 int32) {
	a := m.M
	var ap, j, aq, ar, as, at, z, au, av, k, l, aw, ax, A, e, B int32
	var C, D, E, F, r, G, ay, H, az, b, I, J, aA, aB, K, aC int32
	var c, aD, s, aE, aF, aG, L, N, aH, t, aI, u, aJ, aK, aL, O int32
	var P, aM, v, n, aN, w, aO, aP, aQ, Q, R, aR, x, aS, f, o int32
	var aT, S, y, T, U, V, W, X, Y, Z, aa, aU, aV, ab, p, ac int32
	var ad, aW, g, ae, af, aX, aY, d, aZ, a0, h, a1, a2, a3, a4, ag int32
	var a5, a6, i, q, ah, ai, aj, ak, al, am, an, ao int32
	ap = m.G0
	j = ap - 16
	m.G0 = j
	aq = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aq != 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+58))))
	if ar&8 == 0 {
		goto c
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	z = at + 88
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	av = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	if l == av {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75]))) = ax + -1
	Fn2197(m, l)
	a = m.M
	e = l
n:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	r = e + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	G = e + -4
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | ay&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = B
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = B
	H = C + 3824
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	b = e
o:
	if b == 0 {
		goto d
	}
	I = 17051825
	J = Fn12685(m, I)
	a = m.M
	if -1 < J {
		goto p
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aB, 16900328)
	a = m.M
	c = aA
q:
	if c == 0 {
		goto b
	}
	aD = 20294200
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if aE&32 != 0 {
		goto r
	}
	if s == 20193232 {
		goto s
	}
	aF = Fn2627(m, s, 20193232)
	a = m.M
	if aF == 0 {
		goto t
	}
s:
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aG, 16792923)
	a = m.M
	t = -1
h:
	if t < 0 {
		goto b
	}
	aI = 20300380
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if aJ&32 != 0 {
		goto u
	}
	if u == 20193232 {
		goto v
	}
	aK = Fn2627(m, u, 20193232)
	a = m.M
	if aK == 0 {
		goto w
	}
v:
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aL, 16792923)
	a = m.M
	v = -1
i:
	if v < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if n == 0 {
		goto x
	}
	aN = 20299452
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if aO&32 != 0 {
		goto y
	}
	if w == 20193232 {
		goto z
	}
	aP = Fn2627(m, w, 20193232)
	a = m.M
	if aP == 0 {
		goto A
	}
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aQ, 16792923)
	a = m.M
	x = -1
j:
	if x < 0 {
		goto b
	}
x:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn2167(m, aS, 20285692)
	a = m.M
	if f == 0 {
		goto b
	}
	o = Fn862(m, f, b)
	a = m.M
	if o != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	aT = m.G0
	S = 16
	y = aT - S
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	Fn4120(m, 16982052, j, 0)
	a = m.M
	m.G0 = y + S
f:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	if c == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aV + 88
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = au
	if p == aU {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	aW = m.G0
	g = aW - 32
	m.G0 = g
	ae = l0 + 58
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af&1 == 0 {
		goto C
	}
	aX = af & 254
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aX)
	aY = Fn4125(m)
	a = m.M
	d = Fn1776(m)
	a = m.M
	if d == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = Fn2619(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a0
	h = Fn3070(m, 16947870, g+16)
	a = m.M
	if h == 0 {
		goto a
	}
	a1 = Fn1807(m, d, 20294200, h)
	a = m.M
	if a1 < 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	a3 = Fn1807(m, d, 20289232, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = Fn1807(m, d, 20290596, l0)
	a = m.M
	if a4 < 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if ag == 0 {
		goto D
	}
	a5 = Fn1807(m, d, 20299452, ag)
	a = m.M
	if a5 < 0 {
		goto a
	}
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = Fn2167(m, a6, 20285692)
	a = m.M
	if i == 0 {
		goto a
	}
	q = Fn862(m, i, d)
	a = m.M
	if q != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	Fn4119(m, 16982052, g)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
a:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	if h == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	Fn4105(m, aY)
	a = m.M
C:
	m.G0 = g + 32
	m.G0 = j + 16
	return
m:
	A = Fn4220(m, 20190240)
	a = m.M
	if A != 0 {
		e = A
		goto n
	}
	Fn1777(m, 20193444)
	a = m.M
	b = 0
	goto o
p:
	K = 0
	aC = Fn3050(m, I, J, 1, K, K)
	a = m.M
	c = aC
	goto q
r:
	L = *(*int32)(unsafe.Add(a, _consts[128]))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = L + 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
G:
	aH = Fn1792(m, b, aD, c)
	a = m.M
	t = aH
	goto h
t:
	Fn4147(m, 16960634, 2799)
	a = m.M
	t = -1
	goto h
u:
	O = *(*int32)(unsafe.Add(a, _consts[129]))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = O + 1
H:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = P + 1
I:
	aM = Fn1792(m, b, aI, l0)
	a = m.M
	v = aM
	goto i
w:
	Fn4147(m, 16960634, 2799)
	a = m.M
	v = -1
	goto i
y:
	Q = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = Q + 1
J:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
K:
	aR = Fn1792(m, b, aN, n)
	a = m.M
	x = aR
	goto j
A:
	Fn4147(m, 16960634, 2799)
	a = m.M
	x = -1
	goto j
B:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
	goto f
E:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
	goto g
}
func Fn6931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, x, y, z, A, B, C, c, g, h, i, D, E, d, j, k int32
	var F, G, l, n, H, I, o, J, K, f, L, N, p, O, P, q int32
	var r, s, t, u, Q, R, e, v, w int32
	_ = P
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	y = Fn5115(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	if base.B2i32(y == z) == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[78]))
	if x == A {
		goto i
	}
h:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	c = Fn3052(m, 16866103)
	a = m.M
	if c == B {
		goto c
	}
	Fn4107(m, b, C, c)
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
	Fn2144(m, c)
	a = m.M
c:
	return 0
i:
	i = -65
	if uint32(i) < uint32(l1+i) {
		goto j
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	d = Fn3052(m, 16929704)
	a = m.M
	if d == D {
		goto d
	}
	Fn4107(m, b, E, d)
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
	Fn2144(m, d)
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
	f = 3498
f:
	L = Fn6924(m, b)
	a = m.M
	if L != 0 {
		u = 0
		goto g
	}
	N = Fn8062(m, l1, f)
	a = m.M
	if N != 1914 {
		goto n
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, _consts[31]))
	P = Fn4139(m, O, p, p)
	a = m.M
	return 0
a:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	e = Fn3052(m, 16800513)
	a = m.M
	if e == Q {
		goto e
	}
	Fn4107(m, b, R, e)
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
	Fn2144(m, e)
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
	if H != 20189268 {
		goto b
	}
	I = Fn2162(m, l2, n, 2)
	a = m.M
	if I != 1 {
		goto b
	}
	f = 1913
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
	if J != 20189268 {
		goto a
	}
	K = Fn2162(m, l2, o, 2)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
o:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131]))) = l2
	if r != 0 {
		goto p
	}
	t = 20198636
q:
	u = t
	goto g
p:
	t = r
	goto q
}
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4244(m, l1, l2, e, l3, 20473860, n, n, e, e, c+8)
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
	x = Fn2163(m, Q)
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
	S = Fn1653(m, p, h+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if T == 0 {
		d = S
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, U, 16791302)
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
	Z = Fn5115(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[77]))
	if base.B2i32(Z == aa) == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, _consts[78]))
	if Y == ab {
		goto m
	}
l:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	f = Fn3052(m, 16866160)
	a = m.M
	if f == ac {
		goto b
	}
	Fn4107(m, i, ad, f)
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
	Fn2144(m, f)
	a = m.M
b:
	b = X
	goto a
m:
	if d == -1 {
		goto h
	}
	ae = Fn4272(m)
	a = m.M
	af = Fn12319(m, d, c+16)
	a = m.M
	Fn4273(m, ae)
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
	ao = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = d
	*(*int32)(unsafe.Add(a, _consts[133])) = q
	ap = Fn1648(m, ao)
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
	G = Fn12311(m, d, 3, j)
	a = m.M
	if F < G {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, _consts[31]))
	ak = Fn4141(m, aj)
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
	al = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2144(m, k)
	a = m.M
c:
	g = Fn3064(m, 16933782, c)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4107(m, i, al, g)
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
	Fn2144(m, g)
	a = m.M
d:
	m.G0 = t + 16
	b = s
	goto a
n:
	ag = *(*int32)(unsafe.Add(a, _consts[31]))
	ah = Fn4141(m, ag)
	a = m.M
	D = -1
	goto o
q:
	r = int32(uint32(G^-1)>>2) & 1
	goto r
}
func Fn6986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, C, k, l, D, E, F, n, G, an, H, o, p, q, I, r int32
	var s, J, K, L, t, N, ao, O, u, v, h, e, i, P, Q, w int32
	var R, ap, g, c, S, T, aq, ar, U, as, at, V, W, X, Y, au int32
	var av, Z, aa, b, ab, ac, ad, ae, aw, f, af, ag, x, y, ah, ai int32
	var z, aj, ak, al, am, A, B, d int32
	_, _ = at, av
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20474960 {
		goto m
	}
	C = 20474960
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto n
	}
	l = j
o:
	if l != C {
		goto p
	}
	p = 1
f:
	if p == 0 {
		return 20199428
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20474960 {
		goto g
	}
	I = 20474960
	r = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if r != 0 {
		goto q
	}
	s = q
r:
	if s != I {
		goto s
	}
	v = 1
h:
	if v != 0 {
		goto g
	}
	return 20199428
c:
	p = o
	goto f
n:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if F < 1 {
		o = E
		goto c
	}
	n = k + 16
	G = F
t:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an == C {
		goto u
	}
	H = G + -1
	if H == 0 {
		o = E
		goto c
	}
	n = n + 4
	G = H
	goto t
v:
	o = 0
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if D != 0 {
		l = D
		goto o
	}
	goto v
u:
	p = 1
	goto f
g:
	h = 0
	e = Fn6983(m, l0)
	a = m.M
	if e == h {
		d = h
		goto a
	}
	i = Fn6983(m, l1)
	a = m.M
	if i != 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		d = h
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	w = 0
	if Q == w {
		A = e
		B = w
		goto d
	}
	d = w
a:
	return d
e:
	v = u
	goto h
q:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if L < 1 {
		u = K
		goto e
	}
	t = r + 16
	N = L
x:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if ao == I {
		goto y
	}
	O = N + -1
	if O == 0 {
		u = K
		goto e
	}
	t = t + 4
	N = O
	goto x
z:
	u = 0
	goto e
s:
	J = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if J != 0 {
		s = J
		goto r
	}
	goto z
y:
	v = 1
	goto h
d:
	Fn2144(m, A)
	a = m.M
	d = B
	goto a
w:
	R = 0
	ap = m.G0
	g = ap - 32
	m.G0 = g
	c = Fn530(m, e, i)
	a = m.M
	if c == R {
		b = R
		goto b
	}
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(c+S)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if aq&S != 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	U = 0
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = Fn4103(m, as, 17026925, g)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		b = U
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		goto i
	}
	b = U
b:
	m.G0 = g + 32
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto k
	}
	Fn2144(m, i)
	a = m.M
k:
	if b == 0 {
		d = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	f = Fn6980(m, aw, 20474960)
	a = m.M
	if f != 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		d = h
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	x = 0
	if ag == x {
		A = b
		B = x
		goto d
	}
	d = x
	goto a
i:
	Fn2144(m, c)
	a = m.M
	b = 0
	goto b
A:
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if X == 2 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	Y = 0
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	av = Fn4103(m, au, 16942320, g+16)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		b = Y
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		b = Y
		goto b
	}
	goto i
B:
	y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
C:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
D:
	z = Fn2574(m, y, f)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		d = z
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		d = z
		goto a
	}
	A = b
	B = z
	goto d
}
func Fn7092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64 {
	a := m.M
	var au, l, N, av, aw, n, O, ax, ay, o, D, P, az, aA, aB, b int32
	var aC, x, Q, aD, aE, aF, aG, R, p, S, aH, aI, q, E, T, aJ int32
	var aK, aL, c, aM, y, U, aN, aO, aP, aQ, V, r, W, aR, aS, s int32
	var F, X, aT, aU, aV, d, aW, z, Y, aX, aY, aZ, a0, Z, t, aa int32
	var a1, a2, u, G, ab, a3, a4, a5, e, a6, A, ac, a7, a8, a9, ba int32
	var ad, v, ae, bb, bc, w, H, af, bd, be, bf int32
	var ag, f, I, bg, bh, bi, ah, B, J, ai, g, bj, bk, bl, aj, i int64
	var ak, al, am, bm, bn, bo, an, C, ao, ap, K, j, bp, bq, br, aq int64
	var k, L, ar, as, at, h int64
	_, _, _, _, _, _ = aw, aE, aO, aY, a8, bf
	au = m.G0
	l = au - 16
	m.G0 = l
	N = -10000
	if uint32(N) < uint32(l0+N) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = Fn4103(m, av, 16956848, l)
	a = m.M
	f = -1
m:
	I = -1
	aB = m.G0
	b = aB - 64
	m.G0 = b
	aC = Fn4894(m, f+-62135683200, b+16)
	a = m.M
	if aC != 0 {
		B = I
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = x + 1900
	if 4294957296 < uint32(x+-8100) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = Fn4103(m, aD, 16956848, b)
	a = m.M
	B = I
g:
	m.G0 = b + 64
	if B == -1 {
		h = I
		goto a
	}
	J = -1
	ai = B - f
	g = f - ai
	aL = m.G0
	c = aL - 64
	m.G0 = c
	aM = Fn4894(m, g+-62135683200, c+16)
	a = m.M
	if aM != 0 {
		i = J
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	U = y + 1900
	if 4294957296 < uint32(y+-8100) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = Fn4103(m, aN, 16956848, c)
	a = m.M
	i = J
h:
	m.G0 = c + 64
	if i == -1 {
		h = J
		goto a
	}
	if i != f {
		goto p
	}
	if l6 != 0 {
		goto q
	}
	ak = -86400
r:
	al = g + ak
	aV = m.G0
	d = aV - 64
	m.G0 = d
	am = -1
	aW = Fn4894(m, al+-62135683200, d+16)
	a = m.M
	if aW != 0 {
		C = am
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Y = z + 1900
	if 4294957296 < uint32(z+-8100) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = Fn4103(m, aX, 16956848, d)
	a = m.M
	C = am
i:
	m.G0 = d + 64
	if C == -1 {
		h = -1
		goto a
	}
	ao = C - al
	if ai != ao {
		ap = ao
		goto j
	}
	h = g
a:
	m.G0 = l + 16
	return h
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[134])))
	if uint32(l1) < 3 {
		o = n
		goto b
	}
	if l0&3 != 0 {
		o = n
		goto b
	}
	O = l0 & 65535
	ax = base.I32_rem_u_s(O, int32(100))
	if ax == 0 {
		goto t
	}
	o = n + 1
b:
	D = l0 + -1
	P = D & 65535
	az = base.I32_div_u_s(P, int32(100))
	aA = base.I32_div_u_s(P, int32(400))
	ag = 60
	f = ((base.I64_extend_i32_s(l2+D*365+int32(uint32(D)>>2)-az+aA+o)*24+base.I64_extend_i32_u(l3))*ag+base.I64_extend_i32_u(l4))*ag + base.I64_extend_i32_u(l5)
	goto m
t:
	ay = base.I32_rem_u_s(O, int32(400))
	if ay != 0 {
		o = n
		goto b
	}
	o = n + 1
	goto b
n:
	bg = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = aG + 1
	p = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[134])))
	if R < 3 {
		q = p
		goto c
	}
	if x&3 != 0 {
		q = p
		goto c
	}
	S = Q & 65535
	aH = base.I32_rem_u_s(S, int32(100))
	if aH == 0 {
		goto u
	}
	q = p + 1
c:
	E = x + 1899
	T = E & 65535
	aJ = base.I32_div_u_s(T, int32(100))
	aK = base.I32_div_u_s(T, int32(400))
	ah = 60
	B = ((base.I64_extend_i32_s(E*365+aF+int32(uint32(E)>>2)-aJ+aK+q)*24+bi)*ah+bh)*ah + bg
	goto g
u:
	aI = base.I32_rem_u_s(S, int32(400))
	if aI != 0 {
		q = p
		goto c
	}
	q = p + 1
	goto c
o:
	bj = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	bk = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	bl = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	V = aQ + 1
	r = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[134])))
	if V < 3 {
		s = r
		goto d
	}
	if y&3 != 0 {
		s = r
		goto d
	}
	W = U & 65535
	aR = base.I32_rem_u_s(W, int32(100))
	if aR == 0 {
		goto v
	}
	s = r + 1
d:
	F = y + 1899
	X = F & 65535
	aT = base.I32_div_u_s(X, int32(100))
	aU = base.I32_div_u_s(X, int32(400))
	aj = 60
	i = ((base.I64_extend_i32_s(F*365+aP+int32(uint32(F)>>2)-aT+aU+s)*24+bl)*aj+bk)*aj + bj
	goto h
v:
	aS = base.I32_rem_u_s(W, int32(400))
	if aS != 0 {
		s = r
		goto d
	}
	s = r + 1
	goto d
j:
	K = -1
	j = f - ap
	a5 = m.G0
	e = a5 - 64
	m.G0 = e
	a6 = Fn4894(m, j+-62135683200, e+16)
	a = m.M
	if a6 != 0 {
		k = K
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ac = A + 1900
	if 4294957296 < uint32(A+-8100) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = Fn4103(m, a7, 16956848, e)
	a = m.M
	k = K
k:
	m.G0 = e + 64
	if k == -1 {
		h = K
		goto a
	}
	bf = base.B2i32(k == f)
	if k == f {
		goto x
	}
	L = g
y:
	if i == f {
		h = L
		goto a
	}
	if k == f {
		h = L
		goto a
	}
	if g < j {
		goto z
	}
	ar = j
A:
	if j < g {
		goto B
	}
	as = j
C:
	if l6 != 0 {
		goto D
	}
	at = as
E:
	h = at
	goto a
p:
	ap = i - g
	goto j
q:
	ak = 86400
	goto r
s:
	bm = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	bn = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	bo = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Z = a0 + 1
	t = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[134])))
	if Z < 3 {
		u = t
		goto e
	}
	if z&3 != 0 {
		u = t
		goto e
	}
	aa = Y & 65535
	a1 = base.I32_rem_u_s(aa, int32(100))
	if a1 == 0 {
		goto F
	}
	u = t + 1
e:
	G = z + 1899
	ab = G & 65535
	a3 = base.I32_div_u_s(ab, int32(100))
	a4 = base.I32_div_u_s(ab, int32(400))
	an = 60
	C = ((base.I64_extend_i32_s(G*365+aZ+int32(uint32(G)>>2)-a3+a4+u)*24+bo)*an+bn)*an + bm
	goto i
F:
	a2 = base.I32_rem_u_s(aa, int32(400))
	if a2 != 0 {
		u = t
		goto e
	}
	u = t + 1
	goto e
w:
	bp = int64(*(*int32)(unsafe.Add(a, uint32(e)+16)))
	bq = int64(*(*int32)(unsafe.Add(a, uint32(e)+20)))
	br = int64(*(*int32)(unsafe.Add(a, uint32(e)+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ad = ba + 1
	v = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[134])))
	if ad < 3 {
		w = v
		goto f
	}
	if A&3 != 0 {
		w = v
		goto f
	}
	ae = ac & 65535
	bb = base.I32_rem_u_s(ae, int32(100))
	if bb == 0 {
		goto G
	}
	w = v + 1
f:
	H = A + 1899
	af = H & 65535
	bd = base.I32_div_u_s(af, int32(100))
	be = base.I32_div_u_s(af, int32(400))
	aq = 60
	k = ((base.I64_extend_i32_s(H*365+a9+int32(uint32(H)>>2)-bd+be+w)*24+br)*aq+bq)*aq + bp
	goto k
G:
	bc = base.I32_rem_u_s(ae, int32(400))
	if bc != 0 {
		w = v
		goto f
	}
	w = v + 1
	goto f
x:
	L = j
	goto y
z:
	ar = g
	goto A
B:
	as = g
	goto C
D:
	at = ar
	goto E
}
func Fn7357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = Fn4245(m, 16915039, l2, p, 1)
	a = m.M
	if U == p {
		c = p
		goto a
	}
i:
	if 1 <= l2 {
		goto j
	}
	q = 20198636
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if W != 0 {
		goto l
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, Y, 17015398)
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
		ab = *(*int32)(unsafe.Add(a, _consts[120]))
		Fn4116(m, ab, 16946906)
		a = m.M
		c = aa
		goto a
	}
	if q != 20198636 {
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
	t = Fn740(m, H, j)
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
	Fn2144(m, v)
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
	i = Fn1653(m, q, h+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ae == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, af, 16900847)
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
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, an, 17015398)
	a = m.M
	c = am
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn4103(m, aj, 16942644, g)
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
	aq = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn4116(m, aq, 16946906)
	a = m.M
	c = ap
	goto a
f:
	if 1029 < uint32(b+5) {
		goto x
	}
	f = b<<4 + 20252432
b:
	c = f
	goto a
c:
	k = -1
	goto e
o:
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, au, 16929141)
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
	at = Fn779(m, D, j)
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
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	if n == av {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13]))) = ax + -1
	Fn2197(m, n)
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
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto E
	}
	az = Fn4137(m)
	a = m.M
	f = 0
	goto b
C:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		ay = Fn4137(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	N = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = N + 1
F:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	o = e
	goto D
E:
	Q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	R = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = R + 1
G:
	Fn2197(m, d)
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
func Fn7376(m *base.Module, l0 int32) {
	a := m.M
	var B, b, C, D, g, h, e, E, i, j, k, l, F, f, G, n int32
	var H, I, J, o, p, q, r, s, t, c, u, v, w, d, x, y int32
	var K, z, A int32
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+28))) = uint8(B)
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		Fn2149(m, l0)
		a = m.M
		g = 0
	} else {
		D = Fn2150(m, l0)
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
		G = *(*int32)(unsafe.Add(a, _consts[11]))
		n = G + 3824
		H = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = H + -1
		I = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = I & 1
		J = *(*int32)(unsafe.Add(a, uint32(l0+116)))
		if J == f {
		} else {
			Fn3367(m, l0)
			a = m.M
		}
		o = l0 + 48
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		if p == 0 {
		} else {
			Fn2365(m, p)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(o))) = 0
		}
		q = l0 + 96
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		if r == 0 {
		} else {
			Fn2361(m, r)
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
					Fn2144(m, c)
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
					Fn2144(m, d)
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7431(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, J, 16801249)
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
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, Y, 16801249)
	a = m.M
	c = X
c:
	if b != 0 {
		goto i
	}
	return c
g:
	p = 20286208
	e = Fn2167(m, n, p)
	a = m.M
	if e == 0 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[54]))
		P = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4107(m, P, O, p)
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
	g = Fn865(m, T, e)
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
	Fn2144(m, e)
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
	Fn2144(m, g)
	a = m.M
	b = i
	goto b
h:
	x = 20286208
	f = Fn2167(m, w, x)
	a = m.M
	if f == 0 {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[54]))
		ab = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4107(m, ab, aa, x)
		a = m.M
		c = Z
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn865(m, ac, f)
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
	Fn2144(m, f)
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
	Fn2144(m, c)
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
	Fn1104(m, d, b)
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
	Fn2144(m, h)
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
	Fn2144(m, d)
	a = m.M
	goto a
}
func Fn7540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, p, q, z, A, B, r, C, ar, D, s, t, as, e int32
	var E, u, F, G, at, au, H, I, d, J, av, v, K, L, aw, N int32
	var ax, g, O, w, P, Q, ay, az, R, S, b, T, aA, U, n, aB int32
	var V, W, X, Y, Z, aC, aa, aD, h, ab, x, ac, ad, aE, aF, ae int32
	var af, f, ag, aG, y, ah, ai, j, o, aH, aj, ak, al, am, an, aI int32
	var ao, aJ, i, ap, aq int32
	c = Fn571(m, l1)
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
	d = Fn4221(m, I, (int32(uint32(u)>>14)&1+base.B2i32(u&24 != E))<<3)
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
	Fn2197(m, d)
	a = m.M
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if av&4 == 0 {
		goto d
	}
	Fn1893(m, d, e)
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
	Fn2144(m, c)
	a = m.M
e:
	return i
f:
	o = j + -8
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if aH == 0 {
		goto q
	}
	Fn2141(m, j, 0, 16860797, 16961392, 1941, 16896913)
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
	b = Fn4221(m, S, (int32(uint32(w)>>14)&1+base.B2i32(w&24 != O))<<3)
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
	Fn2197(m, b)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if aA&4 == 0 {
		goto g
	}
	Fn1893(m, b, g)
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
	s = base.B2i32(l == 20217688)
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
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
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
	f = Fn4221(m, af, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != ab))<<3)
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
	Fn2197(m, f)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if aG&4 == 0 {
		goto h
	}
	Fn1893(m, f, h)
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
	Fn2144(m, b)
	a = m.M
	i = y
	goto a
z:
	V = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn7683(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn7682(m, p, l1)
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
	w = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[60]))))
	x = int32(*(*uint16)(unsafe.Add(b, uint32(w<<8|l1&127<<1)+uint32(_consts[61]))))
	h = x
q:
	i = h << 4
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[135])))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[67]))))
	if y&64 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(b, uint32(j&65535<<2)+uint32(_consts[136])))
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
func Fn7688(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn7682(m, p, l1)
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
	w = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[60]))))
	x = int32(*(*uint16)(unsafe.Add(b, uint32(w<<8|l1&127<<1)+uint32(_consts[61]))))
	h = x
q:
	i = h << 4
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[135])))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[67]))))
	if y&64 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(b, uint32(j&65535<<2)+uint32(_consts[136])))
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
func Fn7689(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn7682(m, p, l1)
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
	w = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[60]))))
	x = int32(*(*uint16)(unsafe.Add(b, uint32(w<<8|l1&127<<1)+uint32(_consts[61]))))
	h = x
q:
	i = h << 4
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[135])))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[67]))))
	if y&64 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(b, uint32(j&65535<<2)+uint32(_consts[136])))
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
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, z, c, A, f, g, B, C, D, E, h, i, F, G int32
	var H, j, I, k, l, n, J, o, b, K, e, L, N, O, P, d int32
	var p, Q, q, R, r, s, S, T, t, u, U, v int32
	_ = E
	if l3 != 0 {
		goto c
	}
	if l4 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if w == 0 {
		goto a
	}
c:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, y, 16805976)
	a = m.M
	return x
a:
	z = m.G0
	c = z - 16
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if A&2 != 0 {
		goto d
	}
	g = 16917258
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = Fn4103(m, D, g, c)
	a = m.M
	h = C
f:
	m.G0 = c + 16
	i = l0 + 144
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	if F == 0 {
		goto g
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, H, 16901036)
	a = m.M
	return G
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if f != 0 {
		h = f
		goto f
	}
	g = 16923433
	goto e
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+144))) = 0
		return 20198636
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+12)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = k
	*(*int64)(unsafe.Add(a, uint32(l0+104))) = -1
	l = l0 + 116
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == k {
		o = j
		goto h
	}
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = J
h:
	b = l0 + 12
	*(*int64)(unsafe.Add(a, uint32(l0+120))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = K + 44
	L = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	switch L + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	P = Fn7665(m, b, e, 1)
	a = m.M
	d = P
b:
	p = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if q == p {
		r = p
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = R
k:
	if r == 0 {
		goto l
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = s
	return s
j:
	O = Fn7664(m, b, e, 1)
	a = m.M
	d = O
	goto b
i:
	N = Fn7663(m, b, e, 1)
	a = m.M
	d = N
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = Fn7666(m, I, S, b, d)
	a = m.M
	t = 0
	if d == t {
		v = t
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = base.B2i32(u == U)
	v = u
m:
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = v
	return T
}
func Fn7751(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, U, ay, az, e, aA, aB, aC, B, aD, aE, t, o, c, aF, f int32
	var V, aG, C, aH, aI, aJ, D, W, X, aK, p, E, Y, Z, u, F int32
	var g, aL, aM, aN, aO, aa, G, aP, h, ab, aQ, H, aR, aS, aT, I int32
	var ac, ad, aU, q, J, ae, af, v, K, i, aV, aW, aX, aY, ag, w int32
	var ah, L, j, aZ, a0, a1, a2, ai, N, a3, k, aj, a4, O, a5, a6 int32
	var a7, P, ak, al, a8, r, Q, am, an, x, l, a9, ba, bb, bc, ao int32
	var bd, ap, be, y, R, bf, bg, z, bh, aq, s, n, bi, ar, as, S int32
	var b int32
	var T, at, au, bj int64
	var av, A, aw, ax float64
	_ = aD
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if U == 20198044 {
		goto f
	}
	ay = Fn2627(m, U, 20198044)
	a = m.M
	if ay != 0 {
		goto f
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	e = 0
p:
	aA = *(*int32)(unsafe.Add(a, _consts[137]))
	if aA != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 1
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if aB != 0 {
		goto q
	}
	aC = 1
	*(*uint8)(unsafe.Add(a, _consts[138])) = uint8(aC)
q:
	B = 20244208
	aD = Fn12477(m, B)
	a = m.M
	aE = Fn12478(m, B, 20130272)
	a = m.M
	if aE != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = B
g:
	t = 0
	o = Fn2642(m, t, 20496140, t, t, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = o
	c = -1
	if o == 0 {
		b = c
		goto a
	}
	aF = m.G0
	f = aF - 16
	m.G0 = f
	V = Fn3052(m, 16926081)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	if V != 0 {
		goto r
	}
	u = -1
b:
	m.G0 = f + 16
	if u < 0 {
		b = c
		goto a
	}
	F = 0
	g = Fn2642(m, F, 20496160, F, l0, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = g
	if g == 0 {
		b = c
		goto a
	}
	aL = Fn2608(m, g)
	a = m.M
	if aL != 0 {
		goto h
	}
	aM = Fn2678(m, g)
	a = m.M
	if 0 <= aM {
		goto h
	}
	aa = -1
s:
	if aa < 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aP = m.G0
	h = aP - 16
	m.G0 = h
	ab = Fn3052(m, 16918323)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	if ab != 0 {
		goto t
	}
	v = -1
c:
	m.G0 = h + 16
	if v < 0 {
		b = c
		goto a
	}
	K = 0
	i = Fn2642(m, K, 20496180, K, l0, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	if i == 0 {
		b = c
		goto a
	}
	aV = Fn2608(m, i)
	a = m.M
	if aV != 0 {
		goto i
	}
	aW = Fn2678(m, i)
	a = m.M
	if 0 <= aW {
		goto i
	}
	ag = -1
u:
	if ag < 0 {
		b = c
		goto a
	}
	w = 0
	ah = Fn2642(m, w, 20496200, w, w, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ah
	if ah == 0 {
		b = c
		goto a
	}
	L = 0
	j = Fn2642(m, L, 20496220, L, l0, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = j
	if j == 0 {
		b = c
		goto a
	}
	aZ = Fn2608(m, j)
	a = m.M
	if aZ != 0 {
		goto j
	}
	a0 = Fn2678(m, j)
	a = m.M
	if 0 <= a0 {
		goto j
	}
	ai = -1
v:
	if ai < 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[69]))
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	aj = Fn3052(m, 16862873)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	if aj != 0 {
		goto w
	}
	x = -1
d:
	m.G0 = k + 16
	if x < 0 {
		b = c
		goto a
	}
	l = Fn2549(m, 20496240, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l == 0 {
		b = c
		goto a
	}
	a9 = Fn2608(m, l)
	a = m.M
	if a9 != 0 {
		goto k
	}
	ba = Fn2678(m, l)
	a = m.M
	if 0 <= ba {
		goto k
	}
	ao = -1
x:
	if ao < 0 {
		b = c
		goto a
	}
	T = 9223372036854775807
	bd = m.G0
	ap = bd - 16
	at = 1000000000
	au = base.I64_div_s(T, at)
	if T-au*at != 0 {
		goto y
	}
	A = base.F64_convert_i64_s(au)
z:
	*(*float64)(unsafe.Add(a, uint32(ap)+8)) = A
	bj = *(*int64)(unsafe.Add(a, _consts[140]))
	aw = base.F64_mul(base.F64_convert_i64_s(bj), float64(1e-06))
	if base.F64_gt(aw, A) != 0 {
		goto A
	}
	ax = aw
B:
	be = 0
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	if R == be {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25]))) = bg + -1
	s = R
l:
	Fn2197(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = base.F64_floor(ax)
	n = s
D:
	bi = Fn4654(m, l0, 16969117, n)
	a = m.M
	if n == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	if bi < 0 {
		b = c
		goto a
	}
	S = d + 24
	*(*int32)(unsafe.Add(a, uint32(d+28))) = S
	*(*int32)(unsafe.Add(a, uint32(S))) = S
	b = 0
a:
	return b
f:
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = az
	goto p
r:
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn3054(m, aG, f+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if aH&32 != 0 {
		goto E
	}
	if C == 20193232 {
		goto F
	}
	aI = Fn2627(m, C, 20193232)
	a = m.M
	if aI == 0 {
		goto G
	}
F:
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aJ, 16792923)
	a = m.M
	p = -1
m:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		u = p
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	if Z != 0 {
		u = p
		goto b
	}
	Fn2144(m, E)
	a = m.M
	u = p
	goto b
E:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
H:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
I:
	aK = Fn1792(m, e, D, o)
	a = m.M
	p = aK
	goto m
G:
	Fn4147(m, 16960634, 2799)
	a = m.M
	p = -1
	goto m
h:
	aN = Fn2619(m, g)
	a = m.M
	aO = Fn4654(m, l0, aN, g)
	a = m.M
	aa = aO
	goto s
t:
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn3054(m, aQ, h+12)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if aR&32 != 0 {
		goto J
	}
	if H == 20193232 {
		goto K
	}
	aS = Fn2627(m, H, 20193232)
	a = m.M
	if aS == 0 {
		goto L
	}
K:
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aT, 16792923)
	a = m.M
	q = -1
n:
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		v = q
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	if af != 0 {
		v = q
		goto c
	}
	Fn2144(m, J)
	a = m.M
	v = q
	goto c
J:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
N:
	aU = Fn1792(m, e, I, G)
	a = m.M
	q = aU
	goto n
L:
	Fn4147(m, 16960634, 2799)
	a = m.M
	q = -1
	goto n
i:
	aX = Fn2619(m, i)
	a = m.M
	aY = Fn4654(m, l0, aX, i)
	a = m.M
	ag = aY
	goto u
j:
	a1 = Fn2619(m, j)
	a = m.M
	a2 = Fn4654(m, l0, a1, j)
	a = m.M
	ai = a2
	goto v
w:
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn3054(m, a4, k+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if a5&32 != 0 {
		goto O
	}
	if O == 20193232 {
		goto P
	}
	a6 = Fn2627(m, O, 20193232)
	a = m.M
	if a6 == 0 {
		goto Q
	}
P:
	a7 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, a7, 16792923)
	a = m.M
	r = -1
o:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		x = r
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = an
	if an != 0 {
		x = r
		goto d
	}
	Fn2144(m, Q)
	a = m.M
	x = r
	goto d
O:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
S:
	a8 = Fn1792(m, e, P, N)
	a = m.M
	r = a8
	goto o
Q:
	Fn4147(m, 16960634, 2799)
	a = m.M
	r = -1
	goto o
k:
	bb = Fn2619(m, l)
	a = m.M
	bc = Fn4654(m, l0, bb, l)
	a = m.M
	ao = bc
	goto x
y:
	av = base.F64_convert_i64_s(T)
	*(*float64)(unsafe.Add(a, uint32(ap)+8)) = av
	A = base.F64_div(av, float64(1e+09))
	goto z
A:
	ax = A
	goto B
C:
	z = Fn2372(m, 16)
	a = m.M
	if z == 0 {
		bh = Fn4137(m)
		a = m.M
		n = bh
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20182860
	aq = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aq {
		s = z
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aq + 1
	s = z
	goto l
}
func Fn8031(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4147(m, 16960771, 763)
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
	aJ = Fn3050(m, af, 10, 1, ag, ag)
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
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[141]))))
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
	e = Fn507(m, l1)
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
	Fn4147(m, 16960771, 763)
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
	Fn2144(m, d)
	a = m.M
f:
	c = E
	goto k
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&1 == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, ao, 16951298)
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
		Fn4116(m, aq, 16791257)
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
	Fn4116(m, as, 16900796)
	a = m.M
	goto a
X:
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if at == 20189268 {
		d = e
		goto d
	}
	au = Fn1647(m, e)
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
	Fn2144(m, e)
	a = m.M
g:
	d = au
	goto d
Y:
	av = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&1 == 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, ax, 16951298)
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
		Fn4116(m, az, 16791257)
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
	Fn4116(m, aB, 16900796)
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
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aL, 16907861)
	a = m.M
	ah = aK
	goto r
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn8833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, e, d, E, F, o, p, c, G, H, q, r, h, s, t, u int32
	var v, I, J, w, i, K, L, N, O, f, x, y, P, Q, R, S int32
	var j, z, T, A, b, U, B, g, k, C, l, n int32
	var V, W, X, Y, Z, aa, ab, ac int64
	D = m.G0
	e = D - 48
	m.G0 = e
	d = Fn507(m, l1)
	a = m.M
	if d != 0 {
		goto g
	}
	c = 0
a:
	if c == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if H&1 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = q + 1
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
k:
	h = Fn12723(m, 8)
	a = m.M
	if h == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 20189268
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	n = v
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = e + 48
	return
l:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = e + 8
	Z = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	n = 1
	goto c
m:
	B = 8
	g = e + B
	k = Fn12722(m, B)
	a = m.M
	if k != 0 {
		goto n
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	j = e + 8
	z = 0
	T = m.G0
	A = 48
	b = T - A
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(z)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(U)
	Fn11411(m, b+36, b+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = Y
	m.G0 = b + A
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	n = 0
	goto c
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	w = J + 88
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	if i == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, _consts[142]))
	if L == 2 {
		goto p
	}
	N = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = N
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	P = *(*int32)(unsafe.Add(a, _consts[142]))
	if P != 2 {
		goto q
	}
	Fn4273(m, y)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = x
	R = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if R == Q {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = f + 16
p:
	S = *(*int32)(unsafe.Add(a, _consts[145]))
	if K != S {
		goto o
	}
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E == 20189268 {
		c = d
		goto a
	}
	F = Fn1647(m, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto f
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	c = F
	goto a
q:
	Fn11406(m, f+4)
	a = m.M
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(C)
	goto d
}
func Fn9138(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var V, g, W, b, X, k, z, Y, c, l, A, B, Z, C, D, n int32
	var o, aa, ab, ac, ad, ae, p, af, E, F, G, f, ag, i, H, ah int32
	var d, q, I, J, ai, K, L, r, s, aj, ak, al, am, an, j, ao int32
	var t, ap, u, N, O, aq, e, v, P, Q, ar, R, S, w, x, as int32
	var at, au, av, aw, y, ax, T, ay, az, aA int32
	var h, U int64
	_, _ = W, ay
	V = m.G0
	g = V - 32
	m.G0 = g
	h = base.I64_reinterpret_f64(l2)
	U = h & 9218868437227405312
	if h&4503599627370495 != 0 {
		goto g
	}
	if U != 9218868437227405312 {
		goto c
	}
	W = base.B2i32(-1 < h)
	if -1 < h {
		goto h
	}
	b = 9
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) <= uint32(X-k) {
		p = k
		goto d
	}
	z = 1
	Y = m.G0
	c = Y - 16
	m.G0 = c
	l = b + k
	if uint32(b) <= uint32(l) {
		goto j
	}
	A = 0
	Fn8633(m, A, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = g + 32
	return
k:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 < uint32(ap-u) {
		y = u
		goto e
	}
	N = 3
	O = 1
	aq = m.G0
	e = aq - 16
	m.G0 = e
	v = N + u
	if uint32(N) <= uint32(v) {
		goto l
	}
	P = 0
	Fn8633(m, P, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = g + 8
	G = Fn9199(m, l2, F)
	a = m.M
	f = G - F
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) <= uint32(ag-i) {
		goto m
	}
	H = 1
	ah = m.G0
	d = ah - 16
	m.G0 = d
	q = f + i
	if uint32(f) <= uint32(q) {
		goto n
	}
	I = 0
	Fn8633(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if U == 9218868437227405312 {
		goto k
	}
	goto c
d:
	if b == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < h {
		goto p
	}
	E = 19580168
q:
	base.MemoryCopy(m, af+p, E, b)
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + b
	goto a
h:
	b = 8
	goto i
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = ae
	goto d
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = 8
	D = B << 1
	if uint32(l) < uint32(D) {
		goto s
	}
	n = l
t:
	if uint32(n) < uint32(C) {
		goto u
	}
	o = n
v:
	Fn8635(m, c+4, B, Z, o, z, z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa != 1 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, ab, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n = D
	goto t
u:
	o = C
	goto v
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	m.G0 = c + 16
	goto r
p:
	E = 19580177
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t + f
	goto a
f:
	if f == 0 {
		t = j
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, ao+j, g+8, f)
	t = j
	goto b
m:
	if G == g+8 {
		t = i
		goto b
	}
	j = i
	goto f
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = an
	goto f
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 8
	L = J << 1
	if uint32(q) < uint32(L) {
		goto y
	}
	r = q
z:
	if uint32(r) < uint32(K) {
		goto A
	}
	s = r
B:
	Fn8635(m, d+4, J, ai, s, H, H)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj != 1 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ak, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	r = L
	goto z
A:
	s = K
	goto B
C:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	m.G0 = d + 16
	goto x
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y + 3
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = ax + y
	ay = 0
	az = int32(*(*uint16)(unsafe.Add(a, _consts[146])))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(az)
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(aA)
	goto a
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = aw
	goto e
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = 8
	S = Q << 1
	if uint32(v) < uint32(S) {
		goto E
	}
	w = v
F:
	if uint32(w) < uint32(R) {
		goto G
	}
	x = w
H:
	Fn8635(m, e+4, Q, ar, x, O, O)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as != 1 {
		goto I
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, at, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	w = S
	goto F
G:
	x = R
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = av
	m.G0 = e + 16
	goto D
}
func Fn9307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, r, h, d, i, e, s, t, f, u, v int32
	var w, x, y, z, g, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch n {
	default:
	case 1:
		goto b
	case 2:
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 20102543, 4)
	a = m.M
	c = r
a:
	m.G0 = b + 48
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 1
	G = Fn9309(m, l1, 19613619, 14, l0+4, 4687, b+32, 4688)
	a = m.M
	c = G
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19613612, 7)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto d
	}
	f = 1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if u != 0 {
		c = f
		goto a
	}
	v = Fn9300(m, b+12, l1)
	a = m.M
	if v != 0 {
		c = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = w
	k = y
e:
	F = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = F
	goto a
d:
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if z != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	A = Fn9300(m, b+12, b+32)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto e
}
func Fn9403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, o, P, Q, R, S, h, p, w, T, x, y, z, A, B int32
	var C, U, q, r, D, E, F, V, W, f, i, G, X, Y, j, k int32
	var Z, aa, g, ab, H, l, I, J, s, t, e, ac, ad, ae, n, af int32
	var K, ag, ah, ai, u, aj, c int32
	var ak, d, v, L, al, am, N int64
	_, _, _ = T, ab, ag
	O = m.G0
	b = O - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[143]))
	if o <= -1 {
		goto d
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = o + 1
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if Q == P {
		goto e
	}
	R = 0
	S = m.G0
	h = S - 16
	m.G0 = h
	p = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if p == 1 {
		goto f
	}
	w = p
g:
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(w)
	if p != 1 {
		goto b
	}
	T = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(x)
	if x == y {
		goto h
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[149]))
	if A == z {
		goto i
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[150]))
	U = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = B
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(B)
	q = z
j:
	r = *(*int32)(unsafe.Add(a, uint32(C+q)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, r)
	a = m.M
c:
	F = q + 4
	if A<<2 != F {
		q = F
		goto j
	}
	if U == 0 {
		goto b
	}
	Fn12725(m, C)
	a = m.M
b:
	m.G0 = h + 16
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = W
k:
	if f == -1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i == f {
		goto m
	}
	G = i
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = G
	if i != f {
		f = i
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if X != -1 {
		goto o
	}
	d = 0
p:
	if 1024 < uint64(d) {
		goto q
	}
	e = base.I32_wrap_i64(d)<<4 + 20252432
a:
	if e == 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ac + -1
	K = e
s:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = ah + -1
	m.G0 = b + 48
	return K
t:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aj = m.G0
	c = aj - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	N = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(N)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(N)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G0
	u = ai - 16
	m.G0 = u
	if o != -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, u+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = R
	goto g
i:
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(V)
	goto b
h:
	Fn10203(m, h+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	ad = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if ad != 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	n = Fn12723(m, 12)
	a = m.M
	if n == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(n))) = am
	Fn8567(m, n, 12, 4657)
	a = m.M
	K = 0
	goto s
m:
	G = f + 1
	goto n
o:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	d = ak
	goto p
q:
	if 1073741823 < uint64(d) {
		goto w
	}
	Y = 0
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if k == Y {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = aa + -1
	Fn2197(m, k)
	a = m.M
	l = k
y:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = base.I32_wrap_i64(d)
	I = 8
	*(*int32)(unsafe.Add(a, uint32(l+I))) = I
	e = l
	goto a
w:
	if uint64(d) < 1152921504606846976 {
		goto z
	}
	J = 3
A:
	s = Fn1646(m, J)
	a = m.M
	if s != 0 {
		goto B
	}
	e = 0
	goto a
x:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		ab = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = H + 1
C:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	l = g
	goto y
B:
	v = d
	t = s + 12
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(v) & 1073741823
	L = int64(uint64(v) >> 30)
	if L != 0 {
		v = L
		t = t + 4
		goto D
	}
	e = s
	goto a
z:
	J = 2
	goto A
v:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, n, B, ap, g, C, aq, ar, as, H, I, i, at, J, K int32
	var au, L, av, N, O, aw, P, Q, R, ax, o, S, T, U, q, r int32
	var s, c, e, ay, f, az, aA, V, W, t, X, Y, Z, D, h, u int32
	var E, F, aB, aC, aD, aa, v, aE, aF, aG, aH, j, ab, ac, aI, aJ int32
	var aK, aL, w, ad, aM, ae, d, aN, k, x, af, y, ag, l, ah, G int32
	var aO, p, z, A, aP, ai, aj, ak, aQ, al, am, an int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8 int64
	_ = aw
	ao = m.G0
	b = ao - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	B = b + 8
	ap = m.G0
	g = ap - 16
	m.G0 = g
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C == 20193232 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if aq&536870912 != 0 {
		goto b
	}
	ar = Fn2627(m, C, 20193232)
	a = m.M
	if ar != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	s = -1
e:
	m.G0 = g + 16
	if s < 0 {
		goto j
	}
	if s == 0 {
		goto k
	}
	c = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = m.G0
	f = ay - 48
	m.G0 = f
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if aA&16 != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < V {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = V + 1
m:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
n:
	t = Fn12722(m, 8)
	a = m.M
	if t == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	F = Y
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.G0 = f + 48
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aB == 0 {
		goto p
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	al = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	m.G0 = b + 96
	return
r:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a8
	al = 0
	goto q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+4)
	ag = 8
	l = l0 + ag
	ah = 16780778
	G = b + ag
	aO = m.G0
	p = aO - 16
	m.G0 = p
	if G&1 == 0 {
		goto s
	}
	z = Fn12722(m, 8)
	a = m.M
	if z == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = int32(uint32(G) >> 1)
	ai = 19578040
	aj = z
u:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ak)
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = aD + 88
	v = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC
	if v == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aF = *(*int32)(unsafe.Add(a, _consts[142]))
	if aF == 2 {
		goto w
	}
	aG = 0
	aH = m.G0
	j = aH - 16
	m.G0 = j
	ab = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = aG
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 95
	aI = *(*int32)(unsafe.Add(a, _consts[142]))
	if aI != 2 {
		goto x
	}
	Fn4273(m, ac)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = ab
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if aK == aJ {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = j + 16
w:
	aL = *(*int32)(unsafe.Add(a, _consts[145]))
	if aE == aL {
		goto r
	}
	w = b + 56
	ad = 0
	aM = m.G0
	ae = 48
	d = aM - ae
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ad)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aN)
	Fn11411(m, d+36, d+47)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = a2
	m.G0 = d + ae
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	y = b + 56
	a3 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	goto a
b:
	as = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if as != 20225472 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if H != -1 {
		R = H
		goto h
	}
z:
	I = Fn2165(m, n)
	a = m.M
	if I != -1 {
		R = I
		goto h
	}
	i = Fn4125(m)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i+4)))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	if at == J {
		goto A
	}
	Fn4105(m, i)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	s = -1
	goto e
h:
	ax = Fn1781(m, l1, n, R, g+12)
	a = m.M
	if ax != -3 {
		goto B
	}
	q = 0
	r = -1
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	s = r
	goto e
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K != 20193232 {
		goto C
	}
	N = 17036955
	O = J
D:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	aw = Fn4103(m, O, N, g)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
C:
	au = Fn2627(m, K, 20193232)
	a = m.M
	if au != 0 {
		goto E
	}
	L = 17036996
F:
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	N = L
	O = av
	goto D
E:
	L = 17036955
	goto F
B:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		S = 0
		q = S
		r = S
		goto d
	}
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		q = o
		r = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
	q = o
	r = T
	goto d
G:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	Z = Fn3114(m, e, f+44)
	a = m.M
	if Z == 0 {
		Fn8616(m, f+8)
		a = m.M
		aR = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
		D = f + 16
		aS = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
		aT = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
		aU = *(*int64)(unsafe.Add(a, uint32(D)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aU
		F = 1
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if h != 0 {
		goto H
	}
	E = 1
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	F = 0
	goto f
H:
	u = Fn12722(m, h)
	a = m.M
	if u == 0 {
		goto G
	}
	if h == 0 {
		E = u
		goto i
	}
	base.MemoryCopy(m, u, Z, h)
	E = u
	goto i
v:
	k = b + 56
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto I
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11406(m, j+4)
	a = m.M
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(af)
	goto y
J:
	Fn8571(m, 4, 12)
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
s:
	Fn8591(m, p+4, ah, G)
	a = m.M
	A = Fn12722(m, 12)
	a = m.M
	if A == 0 {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aP
	a7 = *(*int64)(unsafe.Add(a, uint32(p)+4))
	*(*int64)(unsafe.Add(a, uint32(A))) = a7
	ai = 19578056
	aj = A
	goto u
}
func Fn9528(m *base.Module, l0 int32) {
	a := m.M
	var r, b, e, h, s, t, u, i, j, v, c, f, k, w, x, y int32
	var l, n, z, d, g, o, A, B, C, p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto e
	}
	m.T0[h].(func(*base.Module, int32))(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		Fn12726(m, e)
		a = m.M
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto g
	}
	m.T0[k].(func(*base.Module, int32))(m, f)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		Fn12726(m, f)
		a = m.M
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if z == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if g == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto i
	}
	m.T0[o].(func(*base.Module, int32))(m, g)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 0 {
		goto c
	}
	Fn12726(m, g)
	a = m.M
	return
d:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[143]))
	if !(t < u) {
		Fn8601(m, b)
		a = m.M
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
f:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[143]))
	if !(x < y) {
		Fn8601(m, c)
		a = m.M
		goto b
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
	goto b
c:
	return
h:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[143]))
	if !(B < C) {
		Fn8601(m, d)
		a = m.M
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
}
func Fn9565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, i, D, E, F, G, e, j, o, H, p, q, r, s, t int32
	var u, I, k, l, v, w, x, J, K, d, f, y, L, g, z, N int32
	var O, P, h, Q, A, R, S, T, n, U, c int32
	var V, W, B int64
	_, _ = H, R
	C = m.G0
	b = C - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[143]))
	if i <= -1 {
		goto c
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = i + 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if E == D {
		goto d
	}
	F = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if j == 1 {
		goto e
	}
	o = j
f:
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(o)
	if j != 1 {
		goto a
	}
	H = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(p)
	if p == q {
		goto g
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	if s == r {
		goto h
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[150]))
	I = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = t
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(t)
	k = r
i:
	l = *(*int32)(unsafe.Add(a, uint32(u+k)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	x = k + 4
	if s<<2 != x {
		k = x
		goto i
	}
	if I == 0 {
		goto a
	}
	Fn12725(m, u)
	a = m.M
a:
	m.G0 = e + 16
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = K
j:
	if d == -1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f == d {
		goto l
	}
	y = f
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	if f != d {
		d = f
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == -2147483647 {
		goto n
	}
	g = 20150632
o:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = N + -1
	A = g
q:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = S + -1
	m.G0 = b + 48
	return A
r:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	U = m.G0
	c = U - 32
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
c:
	T = m.G0
	n = T - 16
	m.G0 = n
	if i != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, n+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = F
	goto f
h:
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(J)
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
	O = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if O != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	Fn8567(m, h, 12, 4657)
	a = m.M
	A = 0
	goto q
l:
	y = d + 1
	goto m
n:
	g = 20150616
	goto o
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, d, e, v, j, k, f, l, w, x, g, y, n, o int32
	var p, q, h, r, i, z, A, c int32
	var B, C, s int64
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = u
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	v = base.B2i32(e == d)
	if e == d {
		goto e
	}
	j = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = j
	if v == 0 {
		d = e
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if k == 2 {
		goto g
	}
	if k&1 != 0 {
		goto h
	}
	f = 20150632
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l < 1073741824 {
		h = f
		r = l
		goto a
	}
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = z + -1
j:
	m.G0 = b + 48
	return
k:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	s = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(s)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(s)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	i = h
	goto b
g:
	p = 20198636
	q = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1073741823 < q {
		i = p
		goto b
	}
	h = p
	r = q
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	w = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if w != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = C
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto j
e:
	j = d + 1
	goto f
h:
	f = 20150616
	goto i
}
func Fn9581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, d, e, v, j, k, f, l, w, x, g, y, n, o int32
	var p, q, h, r, i, z, A, c int32
	var B, C, s int64
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = u
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	v = base.B2i32(e == d)
	if e == d {
		goto e
	}
	j = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = j
	if v == 0 {
		d = e
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+51)))
	if k == 2 {
		goto g
	}
	if k&1 != 0 {
		goto h
	}
	f = 20150632
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l < 1073741824 {
		h = f
		r = l
		goto a
	}
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = z + -1
j:
	m.G0 = b + 48
	return
k:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	s = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(s)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(s)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	i = h
	goto b
g:
	p = 20198636
	q = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1073741823 < q {
		i = p
		goto b
	}
	h = p
	r = q
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	w = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if w != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = C
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto j
e:
	j = d + 1
	goto f
h:
	f = 20150616
	goto i
}
func Fn9605(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var V, g, W, b, X, k, z, Y, c, l, A, B, Z, C, D, n int32
	var o, aa, ab, ac, ad, ae, p, af, E, F, G, f, ag, i, H, ah int32
	var d, q, I, J, ai, K, L, r, s, aj, ak, al, am, an, j, ao int32
	var t, ap, u, N, O, aq, e, v, P, Q, ar, R, S, w, x, as int32
	var at, au, av, aw, y, ax, T, ay, az, aA int32
	var h, U int64
	_, _ = W, ay
	V = m.G0
	g = V - 32
	m.G0 = g
	h = base.I64_reinterpret_f64(l2)
	U = h & 9218868437227405312
	if h&4503599627370495 != 0 {
		goto g
	}
	if U != 9218868437227405312 {
		goto c
	}
	W = base.B2i32(-1 < h)
	if -1 < h {
		goto h
	}
	b = 9
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) <= uint32(X-k) {
		p = k
		goto d
	}
	z = 1
	Y = m.G0
	c = Y - 16
	m.G0 = c
	l = b + k
	if uint32(b) <= uint32(l) {
		goto j
	}
	A = 0
	Fn8633(m, A, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = g + 32
	return
k:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 < uint32(ap-u) {
		y = u
		goto e
	}
	N = 3
	O = 1
	aq = m.G0
	e = aq - 16
	m.G0 = e
	v = N + u
	if uint32(N) <= uint32(v) {
		goto l
	}
	P = 0
	Fn8633(m, P, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = g + 8
	G = Fn9199(m, l2, F)
	a = m.M
	f = G - F
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) <= uint32(ag-i) {
		goto m
	}
	H = 1
	ah = m.G0
	d = ah - 16
	m.G0 = d
	q = f + i
	if uint32(f) <= uint32(q) {
		goto n
	}
	I = 0
	Fn8633(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if U == 9218868437227405312 {
		goto k
	}
	goto c
d:
	if b == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < h {
		goto p
	}
	E = 19580168
q:
	base.MemoryCopy(m, af+p, E, b)
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + b
	goto a
h:
	b = 8
	goto i
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = ae
	goto d
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = 8
	D = B << 1
	if uint32(l) < uint32(D) {
		goto s
	}
	n = l
t:
	if uint32(n) < uint32(C) {
		goto u
	}
	o = n
v:
	Fn8635(m, c+4, B, Z, o, z, z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa != 1 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, ab, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n = D
	goto t
u:
	o = C
	goto v
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	m.G0 = c + 16
	goto r
p:
	E = 19580177
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t + f
	goto a
f:
	if f == 0 {
		t = j
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, ao+j, g+8, f)
	t = j
	goto b
m:
	if G == g+8 {
		t = i
		goto b
	}
	j = i
	goto f
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = an
	goto f
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 8
	L = J << 1
	if uint32(q) < uint32(L) {
		goto y
	}
	r = q
z:
	if uint32(r) < uint32(K) {
		goto A
	}
	s = r
B:
	Fn8635(m, d+4, J, ai, s, H, H)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj != 1 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ak, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	r = L
	goto z
A:
	s = K
	goto B
C:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	m.G0 = d + 16
	goto x
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y + 3
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = ax + y
	ay = 0
	az = int32(*(*uint16)(unsafe.Add(a, _consts[146])))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(az)
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(aA)
	goto a
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = aw
	goto e
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = 8
	S = Q << 1
	if uint32(v) < uint32(S) {
		goto E
	}
	w = v
F:
	if uint32(w) < uint32(R) {
		goto G
	}
	x = w
H:
	Fn8635(m, e+4, Q, ar, x, O, O)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as != 1 {
		goto I
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, at, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	w = S
	goto F
G:
	x = R
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = av
	m.G0 = e + 16
	goto D
}
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, D, E, s, F, c, G, H, h, f, I, d, i, t int32
	var u, J, v, w, j, k, K, L, N, O, P, l, Q, R, S, T int32
	var U, n, g, V, e, o, x, y, W, z, A, p, q, X, Y, Z int32
	var aa, ab, r, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak int64
	B = m.G0
	b = B - 80
	m.G0 = b
	Fn9148(m, b+8, l3, l2, l6)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 1 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
h:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 1 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if G == 1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != h {
		l = h
		goto c
	}
	f = 1
	I = m.G0
	d = I - 16
	m.G0 = d
	i = f + h
	if uint32(f) <= uint32(i) {
		goto i
	}
	t = 0
	Fn8633(m, t, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(S)
	Fn9052(m, b+8, c, s, E)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != -1 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U != n {
		r = n
		goto e
	}
	g = 1
	V = m.G0
	e = V - 16
	m.G0 = e
	o = g + n
	if uint32(g) <= uint32(o) {
		goto j
	}
	x = 0
	Fn8633(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = 44
	*(*uint8)(unsafe.Add(a, uint32(Q+l))) = uint8(R)
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = P
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 8
	w = u << 1
	if uint32(i) < uint32(w) {
		goto l
	}
	j = i
m:
	if uint32(j) < uint32(v) {
		goto n
	}
	k = j
o:
	Fn8635(m, d+4, u, J, k, f, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 1 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = w
	goto m
n:
	k = v
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	m.G0 = d + 16
	goto k
f:
	if 4294967293 < uint32(F+-1) {
		goto a
	}
	Fn12726(m, s)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = 58
	*(*uint8)(unsafe.Add(a, uint32(ac+r))) = uint8(ad)
	Fn8996(m, b+8, l5, l4, c, l6)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == -1 {
		goto q
	}
	goto d
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = ab
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 8
	A = y << 1
	if uint32(o) < uint32(A) {
		goto s
	}
	p = o
t:
	if uint32(p) < uint32(z) {
		goto u
	}
	q = p
v:
	Fn8635(m, e+4, y, W, q, g, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X != 1 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p = A
	goto t
u:
	q = z
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	m.G0 = e + 16
	goto r
}
func Fn9619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, D, E, s, F, c, G, H, h, f, I, d, i, t int32
	var u, J, v, w, j, k, K, L, N, O, P, l, Q, R, S, T int32
	var U, n, g, V, e, o, x, y, W, z, A, p, q, X, Y, Z int32
	var aa, ab, r, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak int64
	B = m.G0
	b = B - 80
	m.G0 = b
	Fn9148(m, b+8, l3, l2, l6)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 1 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
h:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 1 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if G == 1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != h {
		l = h
		goto c
	}
	f = 1
	I = m.G0
	d = I - 16
	m.G0 = d
	i = f + h
	if uint32(f) <= uint32(i) {
		goto i
	}
	t = 0
	Fn8633(m, t, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(S)
	Fn9023(m, b+8, c, s, E)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != -1 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U != n {
		r = n
		goto e
	}
	g = 1
	V = m.G0
	e = V - 16
	m.G0 = e
	o = g + n
	if uint32(g) <= uint32(o) {
		goto j
	}
	x = 0
	Fn8633(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = 44
	*(*uint8)(unsafe.Add(a, uint32(Q+l))) = uint8(R)
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = P
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 8
	w = u << 1
	if uint32(i) < uint32(w) {
		goto l
	}
	j = i
m:
	if uint32(j) < uint32(v) {
		goto n
	}
	k = j
o:
	Fn8635(m, d+4, u, J, k, f, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 1 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = w
	goto m
n:
	k = v
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	m.G0 = d + 16
	goto k
f:
	if 4294967293 < uint32(F+-1) {
		goto a
	}
	Fn12726(m, s)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = 58
	*(*uint8)(unsafe.Add(a, uint32(ac+r))) = uint8(ad)
	Fn8994(m, b+8, l5, l4, c, l6)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == -1 {
		goto q
	}
	goto d
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = ab
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 8
	A = y << 1
	if uint32(o) < uint32(A) {
		goto s
	}
	p = o
t:
	if uint32(p) < uint32(z) {
		goto u
	}
	q = p
v:
	Fn8635(m, e+4, y, W, q, g, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X != 1 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p = A
	goto t
u:
	q = z
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	m.G0 = e + 16
	goto r
}
func Fn9656(m *base.Module, l0 int32) {
	a := m.M
	var t, j, u, k, Z, v, w, aa, ab, ac, x, ad, ae, l, af, ag int32
	var ah, ai, g, n, y, aj, z, A, B, C, D, E, ak, o, p, F int32
	var G, H, al, q, I, J, K, c, am, h, an, ao, L, N, O, ap int32
	var i, aq, ar, P, Q, b, R, f, S, T, as, d, U, at, e, au int32
	var r, s, V, W, X, Y, av, aw int32
	_, _ = aj, av
	t = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if j == 0 {
		goto h
	}
	u = -4
	k = l0 + u
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	v = Z & u
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = j + 4
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aa&3 | v
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	x = ac + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + -1
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae & 1
h:
	l = *(*int32)(unsafe.Add(a, _consts[143]))
	if l <= -1 {
		goto i
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = l + 1
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if ag == af {
		goto j
	}
	ah = 0
	ai = m.G0
	g = ai - 16
	m.G0 = g
	n = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if n == 1 {
		goto k
	}
	y = n
l:
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(y)
	if n != 1 {
		goto a
	}
	aj = 0
	z = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	A = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(z)
	if z == A {
		goto m
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[149]))
	if C == B {
		goto n
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[150]))
	ak = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = D
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(D)
	o = B
o:
	p = *(*int32)(unsafe.Add(a, uint32(E+o)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if G != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	H = o + 4
	if C<<2 != H {
		o = H
		goto o
	}
	if ak == 0 {
		goto a
	}
	Fn12725(m, E)
	a = m.M
a:
	m.G0 = g + 16
j:
	q = l0 + 36
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	J = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if J == 0 {
		goto p
	}
	K = J
	c = I + 44
q:
	Fn9357(m, c+-44)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == -1 {
		goto r
	}
	Fn9358(m, c)
	a = m.M
r:
	h = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[143]))
	if an < ao {
		goto s
	}
	Fn8601(m, h)
	a = m.M
b:
	O = K + -1
	if O != 0 {
		K = O
		c = c + 56
		goto q
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if ap == 0 {
		goto t
	}
	Fn12725(m, I)
	a = m.M
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[143]))
	if aq < ar {
		goto u
	}
	Fn8601(m, i)
	a = m.M
c:
	b = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 1
v:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto w
	}
	if b == 20217688 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		s = S
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if T != 0 {
		s = T
		goto d
	}
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765632
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19765652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = aw + -1
	return
w:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	au = m.G0
	r = au - 16
	m.G0 = r
	if l != -1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, r+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = ah
	goto l
n:
	al = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(al)
	goto a
m:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
u:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
x:
	U = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if U != 0 {
		s = U
		goto d
	}
	at = m.G0
	e = at - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(e))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16780778, e+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9806(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, b, k, Q, R, S, T, h, l, u, U, v, w, x, y, z int32
	var A, V, n, o, B, C, D, W, p, c, e, X, f, Y, Z, E int32
	var F, i, G, H, q, I, aa, J, ab, K, ac, ad, L, r, s, ae int32
	var af, N, ag, ah, ai, g, aj, ak, al, am, t, an, d int32
	var ao, j, ap, aq, ar, as, O int64
	_, _ = U, ak
	P = m.G0
	b = P - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[143]))
	if k <= -1 {
		goto d
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = k + 1
	R = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if R == Q {
		goto e
	}
	S = 0
	T = m.G0
	h = T - 16
	m.G0 = h
	l = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if l == 1 {
		goto f
	}
	u = l
g:
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(u)
	if l != 1 {
		goto a
	}
	U = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(v)
	if v == w {
		goto h
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	if y == x {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[150]))
	V = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = z
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(z)
	n = x
j:
	o = *(*int32)(unsafe.Add(a, uint32(A+n)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
c:
	D = n + 4
	if y<<2 != D {
		n = D
		goto j
	}
	if V == 0 {
		goto a
	}
	Fn12725(m, A)
	a = m.M
a:
	m.G0 = h + 16
e:
	p = 16
	c = b + p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	X = m.G0
	f = X - p
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if Z&p != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = E + 1
l:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
m:
	i = Fn12722(m, 8)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c))) = H
o:
	m.G0 = f + 16
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab == 1 {
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[152]))))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	j = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4606))<<(uint(j)%64) | base.I64_extend_i32_u(b+56)
	L = 8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4765))<<(uint(j)%64) | base.I64_extend_i32_u(l0+L)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4766))<<(uint(j)%64) | base.I64_extend_i32_u(l0+60)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4730))<<(uint(j)%64) | base.I64_extend_i32_u(b+L)
	Fn8591(m, b+64, 19595183, b+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if -1 < s {
		goto q
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, af, 16907809)
	a = m.M
	g = ae
b:
	if g != 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
		if aj != 0 {
			Fn12726(m, r)
			a = m.M
		}
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[143]))
		*(*int32)(unsafe.Add(a, _consts[143])) = al + -1
		m.G0 = b + 96
		return g
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	an = m.G0
	d = an - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 64
	O = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(O)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(O)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19595268)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G0
	t = am - 16
	m.G0 = t
	if k != -1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, t+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = S
	goto g
i:
	W = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(W)
	goto a
h:
	Fn10203(m, h+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	I = Fn3114(m, e, f+12)
	a = m.M
	if I == q {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	J = q
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	goto o
s:
	Fn8616(m, b+24)
	a = m.M
	J = 1
	goto t
q:
	if r != 0 {
		N = 0
		ag = Fn3050(m, r, s, 1, N, N)
		a = m.M
		g = ag
		goto b
	}
	if s == 0 {
		g = 20275416
		goto b
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ai, 16907861)
	a = m.M
	g = ah
	goto b
r:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, e, d, n, o, f, g, h, i, j, p, q, r, s, z int32
	var k, t, u, v, c, w, l, A, B, C, D, E int32
	var x, F int64
	y = m.G0
	b = y - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(e) < uint32(l4) {
		goto c
	}
	d = l4
d:
	n = 1
	o = 0
	f = l3
	g = l4
	h = o
	i = o
	j = n
e:
	if g != 0 {
		goto f
	}
	p = d - i
	if uint32(d) < uint32(p) {
		goto g
	}
	q = p
h:
	u = q
	v = j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	x = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4743))<<(uint(x)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4744))<<(uint(x)%64) | base.I64_extend_i32_u(l2)
	Fn8591(m, b+12, 16778238, b+32)
	a = m.M
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	l = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = F
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch B + l {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	m.G0 = b + 48
	return
c:
	d = e
	goto d
n:
	u = d + n - k
	v = t
	goto i
f:
	r = h + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = base.B2i32(s == 10)
	if s == 10 {
		goto o
	}
	k = i
p:
	t = j + z
	if h != e {
		f = f + 1
		g = g + -1
		h = r
		i = k
		j = t
		goto e
	}
	goto n
g:
	q = 0
	goto h
o:
	k = r
	goto p
b:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12726(m, E)
	a = m.M
	goto a
j:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if D != 0 {
		goto b
	}
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, f, p, q, r, D, E, F, s, G, H, t, d, I, J int32
	var u, j, K, L, N, O, g, v, w, P, Q, R, S, k, x, T int32
	var y, b, U, h, l, z, e, A, B, V, i, W, o, n int32
	var X, Y, Z, aa, ab int64
	C = m.G0
	c = C - 64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto e
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if r == p {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if D != 0 {
		t = p
		goto b
	}
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, q, F, 16920368)
	a = m.M
	d = E
c:
	if d != 0 {
		goto g
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	u = J + 88
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	if j == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, _consts[142]))
	if L == 2 {
		goto i
	}
	N = 0
	O = m.G0
	g = O - 16
	m.G0 = g
	v = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = N
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 63
	P = *(*int32)(unsafe.Add(a, _consts[142]))
	if P != 2 {
		goto j
	}
	Fn4273(m, w)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = v
	R = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if R == Q {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = g + 16
i:
	S = *(*int32)(unsafe.Add(a, _consts[145]))
	if K == S {
		goto k
	}
	k = c + 16
	x = 0
	T = m.G0
	y = 48
	b = T - y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(x)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(U)
	Fn11411(m, b+36, b+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aa
	m.G0 = b + y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
l:
	Fn10400(m, c+48, c+16)
	a = m.M
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483608
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	B = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	ab = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ab
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
o:
	m.G0 = c + 64
	return
m:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i < 1073741824 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = W
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto o
b:
	d = t
	goto c
e:
	s = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if s == 20190240 {
		goto q
	}
	if s != 20193232 {
		goto r
	}
q:
	G = Fn1837(m, f)
	a = m.M
	d = G
	goto c
r:
	H = Fn583(m, f, 20292616)
	a = m.M
	t = H
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	h = c + 16
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto s
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, g+4)
	a = m.M
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 1073741823 {
		n = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		n = o
		goto a
	}
	Fn2144(m, d)
	a = m.M
	n = o
	goto a
}
func Fn10420(m *base.Module, l0 int32) {
	a := m.M
	var u, v, h, i, b, j, c, w, x, k, l, d, y, z, n, o int32
	var e, A, B, p, q, f, C, D, r, s, E, g, t, F int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if u == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		Fn12726(m, v)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + -1
	if i != 1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+164)))
		Fn9752(m, b+8)
		a = m.M
		if b == -1 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + -1
			if j != 1 {
			} else {
				Fn12725(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if c == 0 {
	} else {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[143]))
		if w < x {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if d == 0 {
	} else {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[143]))
		if y < z {
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = o
				if o != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
		} else {
			Fn8601(m, d)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if e == 0 {
	} else {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[143]))
		if A < B {
			p = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < p {
			} else {
				q = p + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = q
				if q != 0 {
				} else {
					Fn2144(m, e)
					a = m.M
				}
			}
		} else {
			Fn8601(m, e)
			a = m.M
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if f == 0 {
	} else {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[143]))
		if C < D {
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < r {
			} else {
				s = r + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = s
				if s != 0 {
				} else {
					Fn2144(m, f)
					a = m.M
				}
			}
		} else {
			Fn8601(m, f)
			a = m.M
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if g == 0 {
		} else {
			t = g << 3
			if t+g == -17 {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				Fn12726(m, F-t+-8)
				a = m.M
			}
		}
	}
	return
}
func Fn10608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, i, e, x, y, j, k, l, n, o, z, A, B, C, R int32
	var p, D, E, F, q, c, G, H, S, T, f, U, g, h, r, I int32
	var d, J, V, s, t, u, v, K, w, L, N, W, O, X, Y, Z int32
	var aa int32
	var P, ab, ac int64
	var ad float64
	Q = m.G0
	b = Q - 112
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(i) < uint32(l4) {
		goto g
	}
	e = l4
h:
	x = 1
	y = 0
	j = l3
	k = l4
	l = y
	n = y
	o = x
i:
	if k != 0 {
		goto j
	}
	z = e - n
	if uint32(e) < uint32(z) {
		goto k
	}
	A = z
l:
	E = A
	F = o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	P = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4743))<<(uint(P)%64) | base.I64_extend_i32_u(b+96)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4744))<<(uint(P)%64) | base.I64_extend_i32_u(l2)
	Fn8591(m, b+12, 16778238, b+24)
	a = m.M
	q = Fn12723(m, 72)
	a = m.M
	if q == 0 {
		goto n
	}
	c = b + 96
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G < 0 {
		goto o
	}
	H = 3
p:
	switch H {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	N = b + 24
	Fn10560(m, N, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ac = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ac
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	O = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	base.MemoryCopy(m, q, N, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch X + O {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	m.G0 = b + 112
	return
g:
	e = i
	goto h
z:
	E = e + x - p
	F = D
	goto m
j:
	B = l + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	R = base.B2i32(C == 10)
	if C == 10 {
		goto A
	}
	p = n
B:
	D = o + R
	if l != i {
		j = j + 1
		k = k + -1
		l = B
		n = p
		o = D
		goto i
	}
	goto z
k:
	A = 0
	goto l
A:
	p = B
	goto B
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12726(m, aa)
	a = m.M
	goto b
n:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8633(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
	if L < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	goto a
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
	if 0 <= K {
		goto C
	}
	goto d
u:
	I = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V != I {
		goto F
	}
	t = J
	u = I
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	ad = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ad
	goto a
s:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto G
	}
	r = 4
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(S)
	goto a
o:
	H = G ^ -2147483648
	goto p
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = f << 2
	h = Fn12722(m, g)
	a = m.M
	if h == 0 {
		goto E
	}
	if g == 0 {
		r = h
		goto f
	}
	base.MemoryCopy(m, h, U, g)
	r = h
	goto f
F:
	if d == 0 {
		t = 1
		u = 0
		goto e
	}
	s = Fn12722(m, d)
	a = m.M
	if s == 0 {
		goto D
	}
	if d == 0 {
		goto H
	}
	base.MemoryCopy(m, s, J, d)
H:
	t = s
	u = d
	goto e
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Z != 0 {
		goto c
	}
	goto b
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Y == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn10726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, W, b, B, s, f, j, o, X, C, t, Y, D, Z, c, e int32
	var l, E, aa, ab, F, g, h, i, n, G, H, u, I, J, K, L int32
	var N, O, P, ac, Q, R, S, T, v, k, U, ad, ae, q, p, af int32
	var ag, ah, w, x, ai, aj, ak, d, r, y, al int32
	var V, am, z float64
	var an, ao, ap, aq, ar int64
	_ = al
	A = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	B = b + 8
	s = l1 + l2
	if l2 != 0 {
		goto i
	}
	g = l1
	h = A
	i = 0
a:
	if g == s {
		q = h
		p = i
		goto e
	}
	n = s
j:
	G = -1
	H = n + G
	u = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if G < u {
		v = H
		k = u
		goto k
	}
	I = n + -2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	K = base.I32_extend8_s(J)
	if K < -64 {
		goto l
	}
	S = I
	T = J & 31
m:
	v = S
	k = T<<6 | u&63
k:
	if uint32(k+-9) < 5 {
		goto c
	}
	if k == 32 {
		goto c
	}
	if uint32(k) < 133 {
		goto b
	}
	U = int32(uint32(k) >> 8)
	switch U + -22 {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto o
	case 26:
		goto p
	default:
	}
	if U != 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k&255)+uint32(_consts[154]))))
	if ae&1 == 0 {
		goto b
	}
c:
	if g != v {
		n = v
		goto j
	}
	q = h
	p = i
e:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q - p
	*(*int32)(unsafe.Add(a, uint32(B))) = l1 + p
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10633(m, b+16, af, ag)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ah != 1 {
		goto q
	}
	Fn10201(m, b+36, l1, l2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == -1 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10633(m, b+48, x, ai)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aj == 0 {
		goto s
	}
	if w != 0 {
		Fn12726(m, x)
		a = m.M
	}
r:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto t
	}
	if l2 == 0 {
		y = 1
		goto h
	}
	r = Fn12723(m, l2)
	a = m.M
	if r == 0 {
		goto u
	}
	if l2 == 0 {
		y = r
		goto h
	}
	base.MemoryCopy(m, r, l1, l2)
	y = r
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	al = 0
	an = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
v:
	m.G0 = b + 64
	return
i:
	f = l1
	j = A
w:
	o = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if o <= -1 {
		goto x
	}
	c = f + 1
	e = o & 255
f:
	l = c - f + j
	if uint32(e+-9) < 5 {
		goto d
	}
	if e == 32 {
		goto d
	}
	if uint32(e) < 133 {
		g = c
		h = l
		i = j
		goto a
	}
	E = int32(uint32(e) >> 8)
	switch E + -22 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		g = c
		h = l
		i = j
		goto a
	case 10:
		goto z
	case 26:
		goto A
	default:
	}
	if E != 0 {
		g = c
		h = l
		i = j
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[154]))))
	if aa&1 == 0 {
		g = c
		h = l
		i = j
		goto a
	}
d:
	if c != s {
		f = c
		j = l
		goto w
	}
	F = 0
	q = F
	p = F
	goto e
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	C = X & 63
	t = o & 31
	if !(4294967263 < uint32(o)) {
		c = f + 2
		e = t<<6 | C
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	D = C<<6 | Y&63
	if !(4294967280 <= uint32(o)) {
		c = f + 3
		e = D | t<<12
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	c = f + 4
	e = D<<6 | Z&63 | t<<18&1835008
	goto f
z:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[154]))))
	if ab&2 == 0 {
		g = c
		h = l
		i = j
		goto a
	}
	goto d
A:
	if e != 12288 {
		g = c
		h = l
		i = j
		goto a
	}
	goto d
y:
	if e != 5760 {
		g = c
		h = l
		i = j
		goto a
	}
	goto d
B:
	q = h - g + n
	p = i
	goto e
l:
	L = n + -3
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	O = base.I32_extend8_s(N)
	if O < -64 {
		goto C
	}
	Q = L
	R = N & 15
D:
	S = Q
	T = R<<6 | K&63
	goto m
C:
	P = n + -4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = P
	R = ac&7<<6 | O&63
	goto D
b:
	goto B
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k&255)+uint32(_consts[154]))))
	if ad&2 != 0 {
		goto c
	}
	goto b
p:
	if k == 12288 {
		goto c
	}
	goto b
n:
	if k == 5760 {
		goto c
	}
	goto b
u:
	Fn8571(m, 1, l2)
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
g:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto v
q:
	am = *(*float64)(unsafe.Add(a, uint32(b)+24))
	z = am
	goto g
s:
	V = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		z = V
		goto g
	}
	Fn12726(m, x)
	a = m.M
	z = V
	goto g
}
func Fn10772(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, E, b, i, g, F, G, c, u, o, H, I, J, K, p, L int32
	var N, O, f, e, h, P, Q, v, w, k, R, q, r, S, s, x int32
	var T, U, d, y, z, l, j, V, A, B, W, n, X, C int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, D, ak, al, am int64
	var an, ao, ap, aq, ar int64
	t = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = b + 40
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = m.G0
	c = G - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = Fn597(m, F, c+8)
	a = m.M
	if u < t {
		goto g
	}
	if u != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
b:
	m.G0 = c + 96
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch N {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	O = m.G0
	f = O - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(f))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	D = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(D)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(D)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	p = c + 56
	Y = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = af
	L = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = L
	goto b
k:
	Fn8566(m, c+56)
	a = m.M
	goto c
l:
	Fn8565(m, c+56, o)
	a = m.M
	goto c
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto b
g:
	o = Fn4125(m)
	a = m.M
	if o == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, _consts[142]))
	if I == 2 {
		goto m
	}
	Fn8564(m, c+95)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, _consts[145]))
	if H != J {
		goto l
	}
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 80
	return C
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P != 1 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+28))
	v = Q + 1
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(w) < uint32(v) {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != -1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		n = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
	if l == 1073741823 {
		n = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		n = e
		goto a
	}
	Fn2144(m, e)
	a = m.M
	n = e
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + 1
	C = n
	goto d
j:
	C = 0
	goto d
o:
	k = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if k != 0 {
		goto r
	}
	r = 1
e:
	S = *(*int32)(unsafe.Add(a, uint32(h)+24))
	s = *(*int32)(unsafe.Add(a, uint32(S)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
s:
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = Fn12722(m, 72)
	a = m.M
	if d != 0 {
		y = -1
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = y
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = T
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483622
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
		*(*int32)(unsafe.Add(a, uint32(d))) = y
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
		goto p
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = Fn12722(m, k)
	a = m.M
	if q == 0 {
		goto t
	}
	if k == 0 {
		r = q
		goto e
	}
	base.MemoryCopy(m, q, R, k)
	r = q
	goto e
q:
	j = b + 48
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = an
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W == -1 {
		goto u
	}
	Fn9637(m, i)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ar
	n = 0
	goto a
}
func Fn10773(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, E, b, i, g, F, G, c, u, o, H, I, J, K, p, L int32
	var N, O, f, e, h, P, Q, v, w, k, R, q, r, S, s, x int32
	var T, U, d, y, z, l, j, V, A, B, W, n, X, C int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, D, ak, al, am int64
	var an, ao, ap, aq, ar int64
	t = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = b + 40
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = m.G0
	c = G - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = Fn597(m, F, c+8)
	a = m.M
	if u < t {
		goto g
	}
	if u != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
b:
	m.G0 = c + 96
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch N {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	O = m.G0
	f = O - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = 19766048
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	D = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(D)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(D)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	p = c + 56
	Y = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = af
	L = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = L
	goto b
k:
	Fn8566(m, c+56)
	a = m.M
	goto c
l:
	Fn8565(m, c+56, o)
	a = m.M
	goto c
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto b
g:
	o = Fn4125(m)
	a = m.M
	if o == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, _consts[142]))
	if I == 2 {
		goto m
	}
	Fn8564(m, c+95)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, _consts[145]))
	if H != J {
		goto l
	}
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 80
	return C
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P != 1 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+28))
	v = Q + 1
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(w) < uint32(v) {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != -1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		n = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
	if l == 1073741823 {
		n = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		n = e
		goto a
	}
	Fn2144(m, e)
	a = m.M
	n = e
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + 1
	C = n
	goto d
j:
	C = 0
	goto d
o:
	k = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if k != 0 {
		goto r
	}
	r = 1
e:
	S = *(*int32)(unsafe.Add(a, uint32(h)+24))
	s = *(*int32)(unsafe.Add(a, uint32(S)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
s:
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = Fn12722(m, 72)
	a = m.M
	if d != 0 {
		y = -1
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = y
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = T
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483622
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
		*(*int32)(unsafe.Add(a, uint32(d))) = y
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
		goto p
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = Fn12722(m, k)
	a = m.M
	if q == 0 {
		goto t
	}
	if k == 0 {
		r = q
		goto e
	}
	base.MemoryCopy(m, q, R, k)
	r = q
	goto e
q:
	j = b + 48
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = an
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W == -1 {
		goto u
	}
	Fn9637(m, i)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ar
	n = 0
	goto a
}
func Fn10866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, d, w, x, y, c, g, h, z, i, A, j, B, k int32
	var C, l, D, E, n, f, e, o, p int32
	var F, G, H, I, J, K, q, r, s, t, L, N, O, P int64
	u = m.G0
	b = u - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19599460
	v = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if v == 2 {
		goto b
	}
	d = b + 48
	w = 20539396
	x = 0
	y = m.G0
	c = y - 64
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = x
	h = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = 20539400
	A = *(*int32)(unsafe.Add(a, _consts[160]))
	if A != 2 {
		goto d
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	Fn4273(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[143])) = g
	B = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if B == j {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = c + 64
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D != 1 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t
	L = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = r
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = q
	P = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = P
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
c:
	m.G0 = b + 96
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		goto e
	}
	Fn10252(m, l0, n+8, l2, l3)
	a = m.M
	goto c
d:
	Fn8982(m, c+24, w, c)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if G == 1 {
		H = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
		I = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = I
		J = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
		K = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	C = *(*int32)(unsafe.Add(a, _consts[161]))
	if C != 0 {
		goto f
	}
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	goto a
f:
	l = i
	goto g
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
i:
	p = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483710
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
h:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, A, B, C, D, r, s, t, u, v, E, w, g, F, h, i int32
	var G, H, x, y, ae, I, j, J, k, l, K, L, f, n, N, O int32
	var o, p, af, P, Q, R, S, T, U, V, q, ag, W, ah, X, Y int32
	var Z, ai, b, aj, c, ak, d, al, e int32
	var aa, ab, ac, ad int64
	_ = af
	z = 2
	A = -4
	B = l1<<(uint(z)%32) + A
	C = int32(uint32(l1) >> 1)
	D = l0 + C<<(uint(z)%32)
	r = l0
	s = l2
	t = D
	u = l2 + B
	v = l0 + B
	E = C
	w = D + A
a:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(h) <= uint32(g) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(h) <= uint32(i) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = 12
	x = *(*int32)(unsafe.Add(a, uint32(G+i*H)+8))
	y = *(*int32)(unsafe.Add(a, uint32(G+g*H)+8))
	ae = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto d
	}
	I = i
e:
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(k) <= uint32(j) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(k) <= uint32(l) {
		goto g
	}
	K = s + 4
	L = 2
	f = r + base.B2i32(uint32(y) <= uint32(x))<<(uint(L)%32)
	n = t + ae<<(uint(L)%32)
	N = *(*int32)(unsafe.Add(a, uint32(J)+4))
	O = 12
	o = *(*int32)(unsafe.Add(a, uint32(N+l*O)+8))
	p = *(*int32)(unsafe.Add(a, uint32(N+j*O)+8))
	af = base.B2i32(uint32(o) < uint32(p))
	if uint32(o) < uint32(p) {
		goto h
	}
	P = j
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = P
	Q = -4
	if uint32(o) < uint32(p) {
		goto j
	}
	R = 0
k:
	S = w + R
	if uint32(p) <= uint32(o) {
		goto l
	}
	T = 0
m:
	U = v + T
	V = E + -1
	if V != 0 {
		r = f
		s = K
		t = n
		u = u + Q
		v = U
		E = V
		w = S
		goto a
	}
	q = S + 4
	if l1&1 == 0 {
		Y = f
		Z = n
		goto n
	}
	ag = base.B2i32(uint32(f) < uint32(q))
	if uint32(f) < uint32(q) {
		goto o
	}
	W = n
p:
	ah = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ah
	X = 2
	Y = f + ag<<(uint(X)%32)
	Z = n + base.B2i32(uint32(q) <= uint32(f))<<(uint(X)%32)
n:
	if Y != q {
		goto q
	}
	if Z == U+4 {
		return
	}
q:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G0
	e = al - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ad | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ad | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19620780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G0
	d = ak - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19620764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G0
	c = aj - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	ab = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19620780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = m.G0
	b = ai - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	aa = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19620764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = g
	goto e
h:
	P = l
	goto i
j:
	R = Q
	goto k
l:
	T = -4
	goto m
o:
	W = f
	goto p
}
func Fn11110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, j, k, s, b, G, H, n, t, l, I, J, K, L, N, O int32
	var ai, o, u, P, aj, e, ak, f, al, g, Q, am, h, R, c, v int32
	var S, an, T, w, p, U, V, x, y, z, A, B, C, d, D, q int32
	var E, W, ao, ap, aq, r, X, Y, F, Z, ar, aa, as, ab, at, au int32
	var i int32
	var ac, ad, ae, af, av, aw, ax, ag int64
	ah = m.G0
	j = ah - 32
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(s) <= uint32(k) {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+784))
	if uint32(s) <= uint32(b) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	H = 20
	n = *(*int32)(unsafe.Add(a, uint32(G+b*H)))
	t = *(*int32)(unsafe.Add(a, uint32(G+k*H)))
	if t == 0 {
		R = n
		goto b
	}
	if n == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	if uint32(l) <= uint32(t) {
		Q = t
		goto c
	}
	if uint32(l) <= uint32(n) {
		P = n
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	J = n
	K = t
g:
	L = 9
	N = I + J*L
	O = I + K*L
	ai = *(*int32)(unsafe.Add(a, uint32(O)+1))
	*(*int32)(unsafe.Add(a, uint32(N)+1)) = ai
	o = *(*int32)(unsafe.Add(a, uint32(N)+5))
	u = *(*int32)(unsafe.Add(a, uint32(O)+5))
	if u == 0 {
		R = o
		goto b
	}
	if o == 0 {
		goto a
	}
	if uint32(l) <= uint32(u) {
		Q = u
		goto c
	}
	if uint32(o) < uint32(l) {
		J = o
		K = u
		goto g
	}
	P = o
f:
	aj = m.G0
	e = aj - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ac | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ac | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19622264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = l1 + 436
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(v) <= uint32(b) {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(S+b*20)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = an
j:
	if uint32(w) <= uint32(p) {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(T+p<<3)+4))
	if U != 0 {
		p = U
		goto j
	}
	if uint32(v) <= uint32(k) {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(S+k*20)+8))
	if V == 0 {
		goto m
	}
	y = V
	A = w << 3
	C = T
	D = w
	E = p
	x = y
	z = A
	B = C
	d = D
	q = E
n:
	if uint32(d) <= uint32(x) {
		goto o
	}
	W = x << 3
	ao = *(*int32)(unsafe.Add(a, uint32(B+W)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d != ap {
		r = B
		goto p
	}
	Fn11044(m, l1+472)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	r = aq
p:
	X = r + z
	*(*int32)(unsafe.Add(a, uint32(X))) = ao
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(X+4))) = Y
	F = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	if q == Y {
		goto q
	}
	if uint32(d) < uint32(q) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r+q<<3)+4)) = d
s:
	aa = *(*int32)(unsafe.Add(a, uint32(r+W)+4))
	if aa != 0 {
		y = aa
		A = z + 8
		C = r
		D = F
		E = d
		x = y
		z = A
		B = C
		d = D
		q = E
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = -1
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if as == -1 {
		goto t
	}
	av = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
u:
	m.G0 = j + 32
	return
a:
	Fn8594(m, 19779544, 81, 19622280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if R == 0 {
		goto h
	}
	goto a
c:
	am = m.G0
	h = am - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	af = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = af | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = af | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19622248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G0
	g = al - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ae | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ae | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19623128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G0
	f = ak - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ad | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19623128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8611(m, b, v, 19622748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8611(m, p, w, 19622764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8611(m, k, v, 19622780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ar+b*20)+8)) = d
	goto s
r:
	Fn8611(m, q, F, 19622812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8611(m, x, d, 19622796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(b) < uint32(Z) {
		goto v
	}
	Fn8611(m, b, Z, 19622828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	au = m.G0
	i = au - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	ag = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ag | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ag | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19622232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(ab) <= uint32(b) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(at+b*20)+12)) = 0
	goto u
}
func Fn11231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, w, x, y, z, A, k, l, c, B, d, C, n, D int32
	var e, o, p, q, r, E, F, f, G, s, t, H, g, I, J, K int32
	var u, b, L, N, v, O int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if h != 0 {
		goto c
	}
	i = 65535
d:
	if uint32(i) < uint32(l1) {
		goto e
	}
	j = int32(uint32(l1) >> 6)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(w) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = x + -1
a:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(b) < uint32(N) {
		goto g
	}
	v = l0 + 44
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	return O
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(A) <= uint32(l1) {
		goto i
	}
	if h != 0 {
		goto j
	}
	k = 1020
k:
	l = k + int32(uint32(l1)>>14)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(c) {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = B + -1
	goto a
c:
	i = 4095
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y+j<<1))))
	b = l1&63 + z
	goto a
b:
	b = u + l1&15
	goto a
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = K + -2
	goto a
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d+l<<1))))
	n = int32(uint32(l1)>>9)&31 + C
	if uint32(n) < uint32(c) {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = D + -1
	goto a
j:
	k = 64
	goto k
m:
	e = int32(uint32(l1) >> 4)
	o = e & 31
	p = int32(*(*int16)(unsafe.Add(a, uint32(d+n<<1))))
	q = p & 65535
	if p < 0 {
		goto n
	}
	r = o + q
	if uint32(r) < uint32(c) {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = E + -1
	goto a
n:
	f = q&32767 + (int32(uint32(o)>>3) | e&24)
	if uint32(f) < uint32(c) {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = G + -1
	goto a
o:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+r<<1))))
	u = F
	goto b
p:
	s = e & 7
	t = s + f + 1
	if !(uint32(t) < uint32(c)) {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		b = H + -1
		goto a
	}
	g = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+f<<(uint(g)%32)))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+t<<(uint(g)%32)))))
	u = I<<(uint(s<<(uint(g)%32)+2)%32)&196608 | J
	goto b
g:
	v = L + b
	goto h
}
func Fn11271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, f, n, H, o, I, p, J, q, K, r, L, s, N, t, O int32
	var u, P, k, i, Q, R, v, c, S, e, h, w, b, T, g, x int32
	var U, y, V, z, W, A, X, B, Y, C, Z, D, aa, E, ab, l int32
	var j, ac, ad, F, d int32
	if !(uint32(l3) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0))) = 6
		return
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
	if 9 < uint32((G+-48)&255) {
		goto g
	}
	f = l2 + (l3 ^ -1)
	if f == 0 {
		e = l2
		goto c
	}
	n = l3 + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if 9 < uint32((H+-48)&255) {
		c = n
		goto a
	}
	if f == 1 {
		e = l2
		goto c
	}
	o = l3 + 2
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if 9 < uint32((I+-48)&255) {
		c = o
		goto a
	}
	if f == 2 {
		e = l2
		goto c
	}
	p = l3 + 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
	if 9 < uint32((J+-48)&255) {
		c = p
		goto a
	}
	if f == 3 {
		e = l2
		goto c
	}
	q = l3 + 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	if 9 < uint32((K+-48)&255) {
		c = q
		goto a
	}
	if f == 4 {
		e = l2
		goto c
	}
	r = l3 + 5
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	if 9 < uint32((L+-48)&255) {
		c = r
		goto a
	}
	if f == 5 {
		e = l2
		goto c
	}
	s = l3 + 6
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+s))))
	if 9 < uint32((N+-48)&255) {
		c = s
		goto a
	}
	if f == 6 {
		e = l2
		goto c
	}
	t = l3 + 7
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	if 9 < uint32((O+-48)&255) {
		c = t
		goto a
	}
	if f == 7 {
		e = l2
		goto c
	}
	u = l3 + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	if 10 <= uint32((P+-48)&255) {
		c = u
		goto a
	}
	k = l3 + 9
	if uint32(l2) <= uint32(k) {
		c = k
		goto a
	}
	i = k
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[162]))))
	if R != 1 {
		c = i
		goto a
	}
	v = i + 1
	if l2 != v {
		i = v
		goto h
	}
	e = l2
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	return
i:
	h = c + 1
	if uint32(h) < uint32(l2) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
e:
	return
a:
	if uint32(l2) <= uint32(c) {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if S|32 == 101 {
		goto i
	}
k:
	e = c
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	return
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	switch w + -43 {
	case 0, 2:
		goto l
	default:
	}
	if uint32((w+-48)&255) < 10 {
		b = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto e
f:
	if uint32(b) < uint32(l2) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto e
l:
	b = c + 2
	goto f
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if 9 < uint32((T+-48)&255) {
		goto n
	}
	g = l2 + (b ^ -1)
	if g == 0 {
		goto d
	}
	x = b + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if 9 < uint32((U+-48)&255) {
		d = x
		goto b
	}
	if g == 1 {
		goto d
	}
	y = b + 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	if 9 < uint32((V+-48)&255) {
		d = y
		goto b
	}
	if g == 2 {
		goto d
	}
	z = b + 3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	if 9 < uint32((W+-48)&255) {
		d = z
		goto b
	}
	if g == 3 {
		goto d
	}
	A = b + 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	if 9 < uint32((X+-48)&255) {
		d = A
		goto b
	}
	if g == 4 {
		goto d
	}
	B = b + 5
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	if 9 < uint32((Y+-48)&255) {
		d = B
		goto b
	}
	if g == 5 {
		goto d
	}
	C = b + 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	if 9 < uint32((Z+-48)&255) {
		d = C
		goto b
	}
	if g == 6 {
		goto d
	}
	D = b + 7
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	if 9 < uint32((aa+-48)&255) {
		d = D
		goto b
	}
	if g == 7 {
		goto d
	}
	E = b + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+E))))
	if 10 <= uint32((ab+-48)&255) {
		d = E
		goto b
	}
	l = b + 9
	if uint32(l2) <= uint32(l) {
		d = l
		goto b
	}
	j = l
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[162]))))
	if ad != 1 {
		d = j
		goto b
	}
	F = j + 1
	if l2 != F {
		j = F
		goto o
	}
d:
	d = l2
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto e
}
func Fn11638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, c, g, s, d, e, f, h, i, j, k, t int32
	var l, n, o, p, u, v, w, x, y, z, A, B, C, D int64
	q = m.G0
	b = q - 528
	m.G0 = b
	if l2 != 1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = l1
	i = r
	j = -2147483648
	k = 0
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+469))
	*(*int64)(unsafe.Add(a, uint32(b)+13)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+477))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+485))
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+493))
	*(*int64)(unsafe.Add(a, uint32(b)+37)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+501))
	*(*int64)(unsafe.Add(a, uint32(b)+45)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+509))
	*(*int64)(unsafe.Add(a, uint32(b)+53)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+517))
	*(*int64)(unsafe.Add(a, uint32(b)+61)) = D
	t = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	Fn11624(m, l0, b+8, l2)
	a = m.M
	m.G0 = b + 528
	return
d:
	Fn11121(m, c, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11663(m, b+8, l1, l2)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s&1 == 0 {
		goto e
	}
	e = c
	f = g
a:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	h = e
	i = g
	j = -2147483645
	k = f
	goto c
e:
	if c == 0 {
		e = 0
		f = 1
		goto a
	}
	d = Fn12723(m, c)
	a = m.M
	if d == 0 {
		goto d
	}
	if c == 0 {
		e = c
		f = d
		goto a
	}
	base.MemoryCopy(m, d, g, c)
	e = c
	f = d
	goto a
}
func Fn11705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, d int32
	var e int64
	f = m.G0
	b = f - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch g {
	default:
		r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		s = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(r)
		e = 32
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<(uint(e)%64) | base.I64_extend_i32_u(b+28)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4968))<<(uint(e)%64) | base.I64_extend_i32_u(b+7)
		t = *(*int32)(unsafe.Add(a, uint32(l1)))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		v = Fn8682(m, t, u, 16778074, b+8)
		a = m.M
		d = v
	case 1:
		h = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+28)
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		k = Fn8682(m, i, j, 16778043, b+8)
		a = m.M
		d = k
	case 2:
		l = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+28)
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		p = Fn8682(m, n, o, 16900567, b+8)
		a = m.M
		d = p
	case 3:
		q = *(*int32)(unsafe.Add(a, uint32(c)+4))
		switch q {
		default:
			w = *(*int32)(unsafe.Add(a, uint32(l1)))
			x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			y = *(*int32)(unsafe.Add(a, uint32(x)+12))
			z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19777928, 48)
			a = m.M
			d = z
		case 1:
			A = *(*int32)(unsafe.Add(a, uint32(l1)))
			B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			C = *(*int32)(unsafe.Add(a, uint32(B)+12))
			D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19777976, 46)
			a = m.M
			d = D
		case 2:
			E = *(*int32)(unsafe.Add(a, uint32(c)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+28)
			F = *(*int32)(unsafe.Add(a, uint32(l1)))
			G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			H = Fn8682(m, F, G, 16953696, b+8)
			a = m.M
			d = H
		}
	}
	m.G0 = b + 32
	return d
}
func Fn11713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, c, ab, ac, t, u, ad, ae, e, af, v, p, w int32
	var k, f, g, ag, x, ah, l, y, z, A, B, C, D, E, F, d int32
	var ai, G, H, aj, ak, h, al, I, q, J, n, i, j, am, K, an int32
	var o, L, N, O, P, Q, R, S, T, ao int32
	var ap, aq, r, U, ar, V, s, W, as, X, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE int64
	Y = m.G0
	b = Y - 96
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if Z == 1 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ap^2|aq == 0 {
		goto d
	}
	aa = Fn11714(m, l0, l1+216, l2, l3)
	a = m.M
	if aa == 0 {
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if ab != -1 {
		goto f
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	U = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ac = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn11628(m, b, ac)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+324))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u != 0 {
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	af = *(*int32)(unsafe.Add(a, uint32(c)+348))
	v = af << 1
	if uint32(v) < uint32(e) {
		goto i
	}
	p = v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	V = ar * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(V)>>32)) != 0 {
		goto a
	}
	w = base.I32_wrap_i64(V)
	k = w + p
	if uint32(k) < uint32(w) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) <= uint32(f) {
		F = k
		goto k
	}
	g = k - f
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(g) <= uint32(ag-f) {
		l = f
		goto l
	}
	x = 4
	Fn11525(m, b+28, f, g, x, x)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ah
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 2
	A = y + l<<(uint(z)%32)
	if uint32(g) < uint32(z) {
		D = l
		E = A
		goto m
	}
	B = g<<2 + -4
	if B == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), B)
n:
	C = l + g
	D = C + -1
	E = y + C<<2 + -4
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	W = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	d = b + 48
	ai = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn11628(m, d, ai)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+324))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H != 0 {
		goto o
	}
	h = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	al = *(*int32)(unsafe.Add(a, uint32(c)+348))
	I = al << 1
	if uint32(I) < uint32(h) {
		goto q
	}
	q = I
r:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	as = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	X = as * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(X)>>32)) != 0 {
		goto b
	}
	J = base.I32_wrap_i64(X)
	n = J + q
	if uint32(n) < uint32(J) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(n) <= uint32(i) {
		T = n
		goto s
	}
	j = n - i
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(j) <= uint32(am-i) {
		o = i
		goto t
	}
	K = 4
	Fn11525(m, b+76, i, j, K, K)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o = an
t:
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = 2
	O = L + o<<(uint(N)%32)
	if uint32(j) < uint32(N) {
		R = o
		S = O
		goto u
	}
	P = j<<2 + -4
	if P == 0 {
		goto v
	}
	base.MemoryFill(m, O, int32(0), P)
v:
	Q = o + j
	R = Q + -1
	S = L + Q<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = R + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = aE
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1348)))
	Fn11716(m, c, ao, l1+616, l2, l3)
	a = m.M
e:
	m.G0 = b + 96
	return
c:
	Fn8594(m, 19779544, 81, 19775896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+u<<3+-4)))
	e = ae
	goto h
i:
	p = e
	goto j
a:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+H<<3+-4)))
	h = ak
	goto p
q:
	q = h
	goto r
b:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, p, q, r, s, t, u, v, w, i, d, j, e int32
	var x, y, f, z, A, B, C, D, E, g, F, G, H, I, J, k int32
	var l, K, c int32
	var L int64
	n = m.G0
	b = n - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	switch o {
	default:
	case 1:
		goto b
	case 2:
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 19776690, 2)
	a = m.M
	c = s
a:
	m.G0 = b + 48
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 4
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776695, 7)
	a = m.M
	if x != 0 {
		c = i
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if y&128 != 0 {
		goto d
	}
	f = 1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if z != 0 {
		c = f
		goto a
	}
	A = Fn11728(m, b+12, l1)
	a = m.M
	if A != 0 {
		c = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	k = B
	l = D
e:
	K = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, 19775928, 1)
	a = m.M
	c = K
	goto a
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19776692, 3)
	a = m.M
	c = w
	goto a
d:
	E = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if E != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	F = Fn11728(m, b+12, b+32)
	a = m.M
	if F != 0 {
		c = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 19630309, 2)
	a = m.M
	if J != 0 {
		c = g
		goto a
	}
	k = d
	l = e
	goto e
}
func Fn11804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, V, b, W, X, Y, Z, y, z, aa, A, p, ab, ac, q int32
	var B, i, j, g, l, C, ad, f, r, D, s, E, ae, F, t, u int32
	var af, ag, ah, ai, aj, n, G, H, I, J, K, L, N, O, ak, d int32
	var al, e, am, P, Q, an, ao, v, ap, R, aq, S, T, ar, as, w int32
	var at, U int32
	var h, o, x, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH int64
	c = l1 + 616
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	V = m.G0
	b = V - 96
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != -1 {
		goto f
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	o = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn11715(m, b, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn11715(m, b+48, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aF
f:
	Fn11715(m, l1+628, k)
	a = m.M
	Fn11715(m, l1+676, k)
	a = m.M
	m.G0 = b + 96
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if X == 2 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if Y != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+744)) = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if Z == -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if y == -1 {
		goto i
	}
	z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	A = *(*int32)(unsafe.Add(a, uint32(aa)+324))
	p = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if p == z {
		q = z
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+p<<3+-4)))
	q = ac
j:
	B = q - p<<1
	if uint32(q) < uint32(B) {
		goto k
	}
	i = B
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	if uint32(i) <= uint32(j) {
		O = i
		goto b
	}
	g = i - j
	if uint32(g) <= uint32(y-j) {
		n = j
		goto c
	}
	l = l1 + 600
	C = 4
	ad = m.G0
	f = ad - 16
	m.G0 = f
	r = g + j
	if uint32(g) <= uint32(r) {
		goto m
	}
	D = 0
	Fn8633(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19631636, 43, 19772940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8672(m, 19631636, 43, 19772124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aG^2|aH == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if ak == 2 {
		goto n
	}
	d = l1 + 216
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if am != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + -1
	if Q != 1 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn9792(m, an, ao)
	a = m.M
d:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	Fn11548(m, e+8)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+336))
	Fn11628(m, l1+264, R)
	a = m.M
	Fn11628(m, l1+292, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1 + 408
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 656
	aq = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if aq != 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+232))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + -1
	if T != 1 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+232))
	as = *(*int32)(unsafe.Add(a, uint32(d)+236))
	Fn9792(m, ar, as)
	a = m.M
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = w
	Fn11548(m, e+8)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	U = *(*int32)(unsafe.Add(a, uint32(at)+336))
	Fn11628(m, l1+456, U)
	a = m.M
	Fn11628(m, l1+484, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = w
	m.G0 = e + 16
o:
	return
k:
	i = 0
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+612)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = O
	goto a
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	H = 2
	I = G + n<<(uint(H)%32)
	if uint32(g) < uint32(H) {
		L = I
		N = n
		goto p
	}
	J = g<<2 + -4
	if J == 0 {
		goto q
	}
	base.MemoryFill(m, I, int32(0), J)
q:
	K = n + g
	L = G + K<<2 + -4
	N = K + -1
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = N + 1
	goto b
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	n = aj
	goto c
m:
	s = 4
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = E << 1
	if uint32(r) < uint32(F) {
		goto s
	}
	t = r
t:
	if uint32(t) < uint32(s) {
		goto u
	}
	u = t
v:
	Fn11529(m, f+s, E, ae, u, C, C)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = F
	goto t
u:
	u = s
	goto v
w:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	m.G0 = f + 16
	goto r
}
func Fn11810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, c, ab, ac, t, u, ad, ae, e, af, v, p, w int32
	var k, f, g, ag, x, ah, l, y, z, A, B, C, D, E, F, d int32
	var ai, G, H, aj, ak, h, al, I, q, J, n, i, j, am, K, an int32
	var o, L, N, O, P, Q, R, S, T, ao int32
	var ap, aq, r, U, ar, V, s, W, as, X, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE int64
	Y = m.G0
	b = Y - 96
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if Z == 1 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ap^2|aq == 0 {
		goto d
	}
	aa = Fn11714(m, l0, l1+216, l2, l3)
	a = m.M
	if aa == 0 {
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if ab != -1 {
		goto f
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	U = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ac = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn11628(m, b, ac)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+324))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u != 0 {
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	af = *(*int32)(unsafe.Add(a, uint32(c)+348))
	v = af << 1
	if uint32(v) < uint32(e) {
		goto i
	}
	p = v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	V = ar * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(V)>>32)) != 0 {
		goto a
	}
	w = base.I32_wrap_i64(V)
	k = w + p
	if uint32(k) < uint32(w) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) <= uint32(f) {
		F = k
		goto k
	}
	g = k - f
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(g) <= uint32(ag-f) {
		l = f
		goto l
	}
	x = 4
	Fn11525(m, b+28, f, g, x, x)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ah
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 2
	A = y + l<<(uint(z)%32)
	if uint32(g) < uint32(z) {
		D = l
		E = A
		goto m
	}
	B = g<<2 + -4
	if B == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), B)
n:
	C = l + g
	D = C + -1
	E = y + C<<2 + -4
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	W = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	d = b + 48
	ai = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn11628(m, d, ai)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+324))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H != 0 {
		goto o
	}
	h = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	al = *(*int32)(unsafe.Add(a, uint32(c)+348))
	I = al << 1
	if uint32(I) < uint32(h) {
		goto q
	}
	q = I
r:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	as = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	X = as * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(X)>>32)) != 0 {
		goto b
	}
	J = base.I32_wrap_i64(X)
	n = J + q
	if uint32(n) < uint32(J) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(n) <= uint32(i) {
		T = n
		goto s
	}
	j = n - i
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(j) <= uint32(am-i) {
		o = i
		goto t
	}
	K = 4
	Fn11525(m, b+76, i, j, K, K)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o = an
t:
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = 2
	O = L + o<<(uint(N)%32)
	if uint32(j) < uint32(N) {
		R = o
		S = O
		goto u
	}
	P = j<<2 + -4
	if P == 0 {
		goto v
	}
	base.MemoryFill(m, O, int32(0), P)
v:
	Q = o + j
	R = Q + -1
	S = L + Q<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = R + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = aE
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1348)))
	Fn11716(m, c, ao, l1+616, l2, l3)
	a = m.M
e:
	m.G0 = b + 96
	return
c:
	Fn8594(m, 19779544, 81, 19775896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+u<<3+-4)))
	e = ae
	goto h
i:
	p = e
	goto j
a:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+H<<3+-4)))
	h = ak
	goto p
q:
	q = h
	goto r
b:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, V, b, W, X, Y, Z, y, z, aa, A, p, ab, ac, q int32
	var B, i, j, g, l, C, ad, f, r, D, s, E, ae, F, t, u int32
	var af, ag, ah, ai, aj, n, G, H, I, J, K, L, N, O, ak, d int32
	var al, e, am, P, Q, an, ao, v, ap, R, aq, S, T, ar, as, w int32
	var at, U int32
	var h, o, x, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH int64
	c = l1 + 616
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	V = m.G0
	b = V - 96
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != -1 {
		goto f
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	o = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn11715(m, b, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn11715(m, b+48, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aF
f:
	Fn11715(m, l1+628, k)
	a = m.M
	Fn11715(m, l1+676, k)
	a = m.M
	m.G0 = b + 96
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if X == 2 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if Y != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+744)) = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if Z == -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if y == -1 {
		goto i
	}
	z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	A = *(*int32)(unsafe.Add(a, uint32(aa)+324))
	p = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if p == z {
		q = z
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+p<<3+-4)))
	q = ac
j:
	B = q - p<<1
	if uint32(q) < uint32(B) {
		goto k
	}
	i = B
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	if uint32(i) <= uint32(j) {
		O = i
		goto b
	}
	g = i - j
	if uint32(g) <= uint32(y-j) {
		n = j
		goto c
	}
	l = l1 + 600
	C = 4
	ad = m.G0
	f = ad - 16
	m.G0 = f
	r = g + j
	if uint32(g) <= uint32(r) {
		goto m
	}
	D = 0
	Fn8633(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19631636, 43, 19772940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8672(m, 19631636, 43, 19772124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aG^2|aH == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if ak == 2 {
		goto n
	}
	d = l1 + 216
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if am != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + -1
	if Q != 1 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn9792(m, an, ao)
	a = m.M
d:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	Fn11548(m, e+8)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+336))
	Fn11628(m, l1+264, R)
	a = m.M
	Fn11628(m, l1+292, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1 + 408
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 656
	aq = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if aq != 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+232))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + -1
	if T != 1 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+232))
	as = *(*int32)(unsafe.Add(a, uint32(d)+236))
	Fn9792(m, ar, as)
	a = m.M
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = w
	Fn11548(m, e+8)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	U = *(*int32)(unsafe.Add(a, uint32(at)+336))
	Fn11628(m, l1+456, U)
	a = m.M
	Fn11628(m, l1+484, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = w
	m.G0 = e + 16
o:
	return
k:
	i = 0
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+612)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = O
	goto a
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	H = 2
	I = G + n<<(uint(H)%32)
	if uint32(g) < uint32(H) {
		L = I
		N = n
		goto p
	}
	J = g<<2 + -4
	if J == 0 {
		goto q
	}
	base.MemoryFill(m, I, int32(0), J)
q:
	K = n + g
	L = G + K<<2 + -4
	N = K + -1
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = N + 1
	goto b
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	n = aj
	goto c
m:
	s = 4
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = E << 1
	if uint32(r) < uint32(F) {
		goto s
	}
	t = r
t:
	if uint32(t) < uint32(s) {
		goto u
	}
	u = t
v:
	Fn11529(m, f+s, E, ae, u, C, C)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = F
	goto t
u:
	u = s
	goto v
w:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	m.G0 = f + 16
	goto r
}
func Fn11823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, c, ab, ac, t, u, ad, ae, e, af, v, p, w int32
	var k, f, g, ag, x, ah, l, y, z, A, B, C, D, E, F, d int32
	var ai, G, H, aj, ak, h, al, I, q, J, n, i, j, am, K, an int32
	var o, L, N, O, P, Q, R, S, T, ao int32
	var ap, aq, r, U, ar, V, s, W, as, X, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE int64
	Y = m.G0
	b = Y - 96
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if Z == 1 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ap^2|aq == 0 {
		goto d
	}
	aa = Fn11714(m, l0, l1+216, l2, l3)
	a = m.M
	if aa == 0 {
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if ab != -1 {
		goto f
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	U = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ac = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn11628(m, b, ac)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+324))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u != 0 {
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	af = *(*int32)(unsafe.Add(a, uint32(c)+348))
	v = af << 1
	if uint32(v) < uint32(e) {
		goto i
	}
	p = v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	V = ar * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(V)>>32)) != 0 {
		goto a
	}
	w = base.I32_wrap_i64(V)
	k = w + p
	if uint32(k) < uint32(w) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) <= uint32(f) {
		F = k
		goto k
	}
	g = k - f
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(g) <= uint32(ag-f) {
		l = f
		goto l
	}
	x = 4
	Fn11525(m, b+28, f, g, x, x)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ah
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 2
	A = y + l<<(uint(z)%32)
	if uint32(g) < uint32(z) {
		D = l
		E = A
		goto m
	}
	B = g<<2 + -4
	if B == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), B)
n:
	C = l + g
	D = C + -1
	E = y + C<<2 + -4
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	W = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	d = b + 48
	ai = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn11628(m, d, ai)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+324))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H != 0 {
		goto o
	}
	h = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	al = *(*int32)(unsafe.Add(a, uint32(c)+348))
	I = al << 1
	if uint32(I) < uint32(h) {
		goto q
	}
	q = I
r:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	as = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	X = as * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(X)>>32)) != 0 {
		goto b
	}
	J = base.I32_wrap_i64(X)
	n = J + q
	if uint32(n) < uint32(J) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(n) <= uint32(i) {
		T = n
		goto s
	}
	j = n - i
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(j) <= uint32(am-i) {
		o = i
		goto t
	}
	K = 4
	Fn11525(m, b+76, i, j, K, K)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o = an
t:
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = 2
	O = L + o<<(uint(N)%32)
	if uint32(j) < uint32(N) {
		R = o
		S = O
		goto u
	}
	P = j<<2 + -4
	if P == 0 {
		goto v
	}
	base.MemoryFill(m, O, int32(0), P)
v:
	Q = o + j
	R = Q + -1
	S = L + Q<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = R + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = aE
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1348)))
	Fn11716(m, c, ao, l1+616, l2, l3)
	a = m.M
e:
	m.G0 = b + 96
	return
c:
	Fn8594(m, 19779544, 81, 19775896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+u<<3+-4)))
	e = ae
	goto h
i:
	p = e
	goto j
a:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+H<<3+-4)))
	h = ak
	goto p
q:
	q = h
	goto r
b:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, V, b, W, X, Y, Z, y, z, aa, A, p, ab, ac, q int32
	var B, i, j, g, l, C, ad, f, r, D, s, E, ae, F, t, u int32
	var af, ag, ah, ai, aj, n, G, H, I, J, K, L, N, O, ak, d int32
	var al, e, am, P, Q, an, ao, v, ap, R, aq, S, T, ar, as, w int32
	var at, U int32
	var h, o, x, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH int64
	c = l1 + 616
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	V = m.G0
	b = V - 96
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != -1 {
		goto f
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	o = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn11715(m, b, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn11715(m, b+48, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aF
f:
	Fn11715(m, l1+628, k)
	a = m.M
	Fn11715(m, l1+676, k)
	a = m.M
	m.G0 = b + 96
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if X == 2 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if Y != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+744)) = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if Z == -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if y == -1 {
		goto i
	}
	z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	A = *(*int32)(unsafe.Add(a, uint32(aa)+324))
	p = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if p == z {
		q = z
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+p<<3+-4)))
	q = ac
j:
	B = q - p<<1
	if uint32(q) < uint32(B) {
		goto k
	}
	i = B
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	if uint32(i) <= uint32(j) {
		O = i
		goto b
	}
	g = i - j
	if uint32(g) <= uint32(y-j) {
		n = j
		goto c
	}
	l = l1 + 600
	C = 4
	ad = m.G0
	f = ad - 16
	m.G0 = f
	r = g + j
	if uint32(g) <= uint32(r) {
		goto m
	}
	D = 0
	Fn8633(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19631636, 43, 19772940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8672(m, 19631636, 43, 19772124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aG^2|aH == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if ak == 2 {
		goto n
	}
	d = l1 + 216
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if am != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + -1
	if Q != 1 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn9792(m, an, ao)
	a = m.M
d:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	Fn11548(m, e+8)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+336))
	Fn11628(m, l1+264, R)
	a = m.M
	Fn11628(m, l1+292, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1 + 408
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 656
	aq = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if aq != 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+232))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + -1
	if T != 1 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+232))
	as = *(*int32)(unsafe.Add(a, uint32(d)+236))
	Fn9792(m, ar, as)
	a = m.M
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = w
	Fn11548(m, e+8)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	U = *(*int32)(unsafe.Add(a, uint32(at)+336))
	Fn11628(m, l1+456, U)
	a = m.M
	Fn11628(m, l1+484, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = w
	m.G0 = e + 16
o:
	return
k:
	i = 0
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+612)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = O
	goto a
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	H = 2
	I = G + n<<(uint(H)%32)
	if uint32(g) < uint32(H) {
		L = I
		N = n
		goto p
	}
	J = g<<2 + -4
	if J == 0 {
		goto q
	}
	base.MemoryFill(m, I, int32(0), J)
q:
	K = n + g
	L = G + K<<2 + -4
	N = K + -1
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = N + 1
	goto b
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	n = aj
	goto c
m:
	s = 4
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = E << 1
	if uint32(r) < uint32(F) {
		goto s
	}
	t = r
t:
	if uint32(t) < uint32(s) {
		goto u
	}
	u = t
v:
	Fn11529(m, f+s, E, ae, u, C, C)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = F
	goto t
u:
	u = s
	goto v
w:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	m.G0 = f + 16
	goto r
}
func Fn11893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, c, ab, ac, t, u, ad, ae, e, af, v, p, w int32
	var k, f, g, ag, x, ah, l, y, z, A, B, C, D, E, F, d int32
	var ai, G, H, aj, ak, h, al, I, q, J, n, i, j, am, K, an int32
	var o, L, N, O, P, Q, R, S, T, ao int32
	var ap, aq, r, U, ar, V, s, W, as, X, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE int64
	Y = m.G0
	b = Y - 96
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if Z == 1 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ap^2|aq == 0 {
		goto d
	}
	aa = Fn11714(m, l0, l1+216, l2, l3)
	a = m.M
	if aa == 0 {
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if ab != -1 {
		goto f
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	U = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ac = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn11628(m, b, ac)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+324))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u != 0 {
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	af = *(*int32)(unsafe.Add(a, uint32(c)+348))
	v = af << 1
	if uint32(v) < uint32(e) {
		goto i
	}
	p = v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	V = ar * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(V)>>32)) != 0 {
		goto a
	}
	w = base.I32_wrap_i64(V)
	k = w + p
	if uint32(k) < uint32(w) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) <= uint32(f) {
		F = k
		goto k
	}
	g = k - f
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(g) <= uint32(ag-f) {
		l = f
		goto l
	}
	x = 4
	Fn11525(m, b+28, f, g, x, x)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ah
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 2
	A = y + l<<(uint(z)%32)
	if uint32(g) < uint32(z) {
		D = l
		E = A
		goto m
	}
	B = g<<2 + -4
	if B == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), B)
n:
	C = l + g
	D = C + -1
	E = y + C<<2 + -4
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	W = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	d = b + 48
	ai = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn11628(m, d, ai)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+324))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H != 0 {
		goto o
	}
	h = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	al = *(*int32)(unsafe.Add(a, uint32(c)+348))
	I = al << 1
	if uint32(I) < uint32(h) {
		goto q
	}
	q = I
r:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	as = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	X = as * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(X)>>32)) != 0 {
		goto b
	}
	J = base.I32_wrap_i64(X)
	n = J + q
	if uint32(n) < uint32(J) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(n) <= uint32(i) {
		T = n
		goto s
	}
	j = n - i
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(j) <= uint32(am-i) {
		o = i
		goto t
	}
	K = 4
	Fn11525(m, b+76, i, j, K, K)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o = an
t:
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = 2
	O = L + o<<(uint(N)%32)
	if uint32(j) < uint32(N) {
		R = o
		S = O
		goto u
	}
	P = j<<2 + -4
	if P == 0 {
		goto v
	}
	base.MemoryFill(m, O, int32(0), P)
v:
	Q = o + j
	R = Q + -1
	S = L + Q<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = R + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = aE
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1348)))
	Fn11716(m, c, ao, l1+616, l2, l3)
	a = m.M
e:
	m.G0 = b + 96
	return
c:
	Fn8594(m, 19779544, 81, 19775896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+u<<3+-4)))
	e = ae
	goto h
i:
	p = e
	goto j
a:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+H<<3+-4)))
	h = ak
	goto p
q:
	q = h
	goto r
b:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, n, h, d, i, e, o, p, j, q, g, r, s, t int32
	var k, u, v, w, x, y, z, A, B, C, D, c int32
	var E int64
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == 2 {
		goto e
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
		goto f
	}
	j = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, j)
	a = m.M
	if q != 0 {
		c = j
		goto a
	}
	g = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r != g {
		goto g
	}
	s = Fn8815(m, l1, 19642222, 4)
	a = m.M
	if s == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
b:
	D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = D
	goto a
c:
	C = Fn9216(m, b, 19630309, 2)
	a = m.M
	if C != 0 {
		c = 1
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 20102543, 4)
	a = m.M
	c = B
	goto a
g:
	x = Fn8815(m, l1, 19642217, 5)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
f:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	if u != k {
		goto h
	}
	v = Fn8815(m, b+16, 19642222, 4)
	a = m.M
	if v == 0 {
		goto c
	}
d:
	c = 1
	goto a
h:
	w = Fn8815(m, b+16, 19642217, 5)
	a = m.M
	if w == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn12201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, ae, f, l, n, o, p, q, af, g, G, ag, c, H, ah, I int32
	var J, r, K, s, ai, aj, ak, al, t, L, am, N, u, an, ao, d int32
	var O, ap, P, Q, v, R, w, aq, ar, as, at, au, x, S, y, i int32
	var T, z, A, av, U, aw, e, V, ax, W, X, B, Y, C, ay, az int32
	var aA, aB, aC, D, Z, aD, j, aE, E, aF, aa, ab, aG, aH, aI, aJ int32
	var k, aK, F, aL, ac, ad, aM, aN, aO, aP, b int32
	h = 0
	ae = m.G0
	f = ae - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(n) <= uint32(l) {
		b = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+l))))
	if p == 101 {
		goto b
	}
	if p == 69 {
		goto b
	}
	if p != 46 {
		b = h
		goto a
	}
	q = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af != g {
		goto c
	}
	G = 1
	ag = m.G0
	c = ag - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = H << (uint(G) % 32)
	J = G + g
	if uint32(J) < uint32(I) {
		goto f
	}
	r = J
g:
	K = 8
	if uint32(K) < uint32(r) {
		goto h
	}
	s = K
i:
	Fn12193(m, c+4, H, ah, s)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai != 1 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	return b
b:
	aP = Fn12202(m, l0, l1)
	a = m.M
	b = aP
	goto a
c:
	t = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = 46
	*(*uint8)(unsafe.Add(a, uint32(L+g))) = uint8(am)
	if uint32(n) <= uint32(q) {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o+q))))
	if 9 < uint32((N+-48)&255) {
		goto l
	}
	u = l + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an != t {
		x = L
		goto d
	}
	ao = m.G0
	d = ao - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = O << 1
	Q = g + 2
	if uint32(Q) < uint32(P) {
		goto m
	}
	v = Q
n:
	R = 8
	if uint32(R) < uint32(v) {
		goto o
	}
	w = R
p:
	Fn12193(m, d+4, O, ap, w)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq != 1 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto c
f:
	r = I
	goto g
h:
	s = r
	goto i
j:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	m.G0 = c + 16
	goto r
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = aL + 1
	if uint32(F) < uint32(ac) {
		goto s
	}
	ad = ac
t:
	Fn12196(m, k+8, aK, F, ad)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = Fn12194(m, f+4, aM, aN)
	a = m.M
	m.G0 = k + 16
	b = aO
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 13
	aD = m.G0
	j = aD - 16
	m.G0 = j
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = aF + 1
	if uint32(E) < uint32(aa) {
		goto u
	}
	ab = aa
v:
	Fn12196(m, j+8, aE, E, ab)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = Fn12194(m, f+4, aG, aH)
	a = m.M
	m.G0 = j + 16
	b = aI
	goto a
d:
	S = g + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*uint8)(unsafe.Add(a, uint32(x+t))) = uint8(N)
	if u == n {
		b = h
		goto a
	}
	y = u
	i = S
	T = x
w:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o+y))))
	if uint32((z+-48)&255) < 10 {
		goto x
	}
	if z|32 != 101 {
		b = h
		goto a
	}
	goto b
y:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = au
	goto d
m:
	v = P
	goto n
o:
	w = v
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = at
	m.G0 = d + 16
	goto y
x:
	A = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != av {
		D = T
		goto e
	}
	U = 1
	aw = m.G0
	e = aw - 16
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = V << (uint(U) % 32)
	X = U + i
	if uint32(X) < uint32(W) {
		goto z
	}
	B = X
A:
	Y = 8
	if uint32(Y) < uint32(B) {
		goto B
	}
	C = Y
C:
	Fn12193(m, e+4, V, ax, C)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay != 1 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	*(*uint8)(unsafe.Add(a, uint32(D+i))) = uint8(z)
	if n != A {
		y = A
		i = Z
		T = D
		goto w
	}
	b = h
	goto a
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = aC
	goto e
z:
	B = W
	goto A
B:
	C = B
	goto C
D:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB
	m.G0 = e + 16
	goto E
u:
	ab = E
	goto v
s:
	ad = F
	goto t
}
func Fn12296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, d, l, n, c, p, f, q, z, r, o, s, A, t, u int32
	var B, g, h, e, C, v, D, E, F, w, x, y, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = k - b
	if k == b {
		goto e
	}
	l = l1 + 8
	n = k
	c = b
f:
	p = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if -1 < base.I32_extend8_s(f) {
		g = p
		h = f
		goto a
	}
	q = c + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = z & 63
	o = f & 31
	if 223 < uint32(f) {
		goto g
	}
	g = q
	h = o<<6 | r
a:
	switch h {
	case 0:
		goto h
	default:
	case 9, 10, 13:
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F == 0 {
		goto b
	}
	Fn12284(m, l, 5033, h, g, n)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != x {
		n = x
		c = w
		goto f
	}
e:
	if d != 0 {
		goto j
	}
	y = 0
k:
	i = y
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	return
l:
	Fn11158(m, b, d, 0, e, 20106728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = c + 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = r<<6 | A&63
	if !(240 <= uint32(f)) {
		g = s
		h = t | o<<12
		goto a
	}
	u = c + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	g = u
	h = t<<6 | B&63 | o<<18&1835008
	goto a
d:
	goto l
h:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.T0[E].(func(*base.Module, int32, int32))(m, v, 7)
	a = m.M
	goto b
i:
	e = d + (n ^ -1) + g
	if e == 0 {
		i = b
		j = 0
		goto c
	}
	if uint32(e) < uint32(d) {
		goto m
	}
	if e == d {
		i = b
		j = d
		goto c
	}
	goto d
m:
	C = int32(*(*int8)(unsafe.Add(a, uint32(b+e))))
	if C <= -65 {
		goto d
	}
	i = b
	j = e
	goto c
j:
	y = b
	goto k
}
