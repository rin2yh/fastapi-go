//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49"
	"math"
	"unsafe"
)

func Fn56(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.M
	var a, b, c, d, e, f, g, h, i, j int32
	switch l0 + -33 {
	case 0:
		goto b
	default:
	case 4:
		goto c
	case 5:
		goto d
	case 9:
		goto e
	case 10:
		goto f
	case 12:
		goto g
	case 14:
		goto h
	case 25:
		goto i
	case 27:
		goto j
	case 28:
		goto k
	case 29:
		goto l
	case 31:
		goto m
	case 61:
		goto n
	case 91:
		goto o
	}
a:
	return 55
p:
	j = int32(*(*uint8)(unsafe.Add(k, uint32(i)+uint32(_consts[0]))))
	return j
j:
	i = l1 + -60
	if uint32(i) < 3 {
		goto p
	}
	goto a
o:
	if l1 != 61 {
		goto a
	}
	return 42
n:
	if l1 != 61 {
		goto a
	}
	return 43
m:
	if l1 != 61 {
		goto a
	}
	return 50
l:
	if l1 == 62 {
		goto q
	}
	g = 55
r:
	if l1 == 61 {
		goto s
	}
	h = g
t:
	return h
k:
	if l1 != 61 {
		goto a
	}
	return 27
i:
	if l1 != 61 {
		goto a
	}
	return 53
h:
	if l1 == 61 {
		goto u
	}
	e = 55
v:
	if l1 == 47 {
		goto w
	}
	f = e
x:
	return f
g:
	if l1 == 62 {
		goto y
	}
	c = 55
z:
	if l1 == 61 {
		goto A
	}
	d = c
B:
	return d
f:
	if l1 != 61 {
		goto a
	}
	return 36
e:
	if l1 == 61 {
		goto C
	}
	a = 55
D:
	if l1 == 42 {
		goto E
	}
	b = a
F:
	return b
d:
	if l1 != 61 {
		goto a
	}
	return 41
c:
	if l1 != 61 {
		goto a
	}
	return 40
b:
	if l1 != 61 {
		goto a
	}
	return 28
C:
	a = 38
	goto D
E:
	b = 35
	goto F
y:
	c = 51
	goto z
A:
	d = 37
	goto B
u:
	e = 39
	goto v
w:
	f = 47
	goto x
q:
	g = 34
	goto r
s:
	h = 30
	goto t
}
func Fn85(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, x, h, y, q, d, f, z, A, r, B, aq, i, c, C, ar int32
	var D, as, E, at, au, F, G, H, av, aw, s, I, b, ax, J, t int32
	var K, ay, az, L, aA, N, O, aB, aC, aD, P, aE, e, aF, j, Q int32
	var R, S, aG, T, u, U, V, aH, aI, W, aJ, X, aK, Y, aL, v int32
	var Z, aM, aN, aa, aO, aP, ab, ac, k, ad, ae, l, af, ag, n, ah int32
	var ai, o, aj, ak, p, al, am, aQ, aR, an, ao, ap int32
	var g int64
	_ = au
	w = 0
	x = base.B2i32(l1 == 257)
	if l3 == w {
		B = w
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = int32(uint32(h)>>8)&2 | int32(uint32(h)>>7)&16 | int32(uint32(h)>>17)&32 | int32(uint32(h)>>6)&320
	if h&2048 == 0 {
		B = y
		goto g
	}
	q = 0
	d = Fn460(m)
	a = m.M
	if d == q {
		A = q
		goto h
	}
	f = Fn494(m, l0, x, q, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+2736))) = f
	if f != 0 {
		goto o
	}
	Fn461(m, d)
	a = m.M
	r = 0
i:
	i = y
	c = r
p:
	if c != 0 {
		goto q
	}
	C = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if D == C {
		E = C
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = as
r:
	if E == 0 {
		goto s
	}
	Fn490(m, l2)
	a = m.M
	return 0
g:
	aq = Fn477(m, l0, x, 0)
	a = m.M
	i = B
	c = aq
	goto p
h:
	r = A
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(d+2732))) = f
	*(*int32)(unsafe.Add(a, uint32(d+2728))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+2692))) = 2
	z = Fn492(m, 16980459, 5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+2700))) = z
	if z == 0 {
		Fn461(m, d)
		a = m.M
		r = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	*(*int32)(unsafe.Add(a, uint32(d+2748))) = 46
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	A = d
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = i & 32
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c+2284))) = l2
	if l5 == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < G {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = G + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c+2288))) = l5
	H = 15
	if l3 == 0 {
		s = H
		goto k
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if av&4 == 0 {
		s = H
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	s = aw
k:
	I = 0
	b = Fn2579(m, 116)
	a = m.M
	if b != 0 {
		goto u
	}
	ax = Fn4493(m)
	a = m.M
	e = ax
l:
	if e == 0 {
		ab = I
		goto v
	}
	aF = Fn83(m, e)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if j == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto a
	}
	Fn2323(m, j)
	a = m.M
a:
	S = e + 16
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if aG < 1 {
		goto w
	}
	T = 0
	u = T
	U = T
x:
	V = 4
	aH = *(*int32)(unsafe.Add(a, uint32(e+V)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+u)))
	Fn2582(m, aI)
	a = m.M
	W = U + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if W < aJ {
		u = u + V
		U = W
		goto x
	}
w:
	X = 4
	aK = *(*int32)(unsafe.Add(a, uint32(e+X)))
	Fn2582(m, aK)
	a = m.M
	Y = e + 80
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aL == 0 {
		goto y
	}
	v = X
	Z = 0
z:
	aM = *(*int32)(unsafe.Add(a, uint32(e+72)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+v)))
	Fn2582(m, aN)
	a = m.M
	aa = Z + 1
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(aa) < uint32(aO) {
		v = v + 8
		Z = aa
		goto z
	}
y:
	aP = *(*int32)(unsafe.Add(a, uint32(e+72)))
	Fn2582(m, aP)
	a = m.M
	Fn2582(m, e)
	a = m.M
	ab = aF
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c+2700)))
	if ac == 0 {
		goto A
	}
	Fn2582(m, ac)
	a = m.M
A:
	k = *(*int32)(unsafe.Add(a, uint32(c+2716)))
	if k == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(c+2720)))
	if l == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(c+2724)))
	if n == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(c+2284)))
	if o == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(c+2288)))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(c+2724)))
	if aQ != 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if aR == 0 {
		goto m
	}
B:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == 0 {
		goto m
	}
	Fn2582(m, an)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c+2736)))
	if ao == 0 {
		goto C
	}
	Fn2582(m, ao)
	a = m.M
C:
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ap == 0 {
		goto D
	}
	Fn2582(m, ap)
	a = m.M
D:
	Fn2582(m, c)
	a = m.M
	return ab
s:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = Fn1228(m, at)
	a = m.M
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b+32))) = -1
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+2740))) = int32(uint32(i)>>6) & 1
	J = 4
	t = b + J
	K = Fn2579(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	if K == 0 {
		goto n
	}
	ay = Fn2580(m, 1, 36)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if aA != 0 {
		goto E
	}
	Fn2582(m, L)
	a = m.M
n:
	Fn2582(m, b)
	a = m.M
	aE = Fn4493(m)
	a = m.M
	e = aE
	goto l
E:
	N = Fn2579(m, 80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+76))) = 10
	*(*int32)(unsafe.Add(a, uint32(b+72))) = N
	if N == 0 {
		O = b + 4
		aB = *(*int32)(unsafe.Add(a, uint32(O)))
		aC = *(*int32)(unsafe.Add(a, uint32(aB)))
		Fn2582(m, aC)
		a = m.M
		aD = *(*int32)(unsafe.Add(a, uint32(O)))
		Fn2582(m, aD)
		a = m.M
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = I
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b+8))) = g
	*(*int64)(unsafe.Add(a, uint32(b+44))) = g
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int64)(unsafe.Add(a, uint32(b+52))) = g
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b+60))) = P
	*(*int64)(unsafe.Add(a, uint32(b+100))) = g
	*(*int32)(unsafe.Add(a, uint32(b+92))) = P
	*(*int64)(unsafe.Add(a, uint32(b+84))) = g
	*(*int32)(unsafe.Add(a, uint32(b+68))) = s
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int64)(unsafe.Add(a, uint32(b+108))) = g
	e = b
	goto l
}
func Fn193(m *base.Module, l0 int32) {
	a := m.M
	var ai, e, s, t, f, h, u, v, aj, w, x, y, z, ak, A, al int32
	var B, i, am, an, ao, j, ap, aq, ar, as, C, at, au, av, k, aw int32
	var D, ax, E, F, l, d, g, ay, c, G, H, I, n, J, o, K int32
	var az, L, N, O, p, P, q, Q, aA, R, S, T, aB, aC, U, b int32
	var V, aD, W, aE, X, Y, aF, Z, aG, aH, aI, aJ, r, aa, ab, ac int32
	var ad, aK, ae, aL, af, aM, ag, ah, aN int32
	_ = aK
	ai = m.G0
	e = ai - 16
	m.G0 = e
	s = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	if t == 4000 {
		goto e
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
f:
	A = l0 + 60
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	if al != 0 {
		goto c
	}
	B = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != am {
		j = i
		goto l
	}
	an = Fn64(m, l0)
	a = m.M
	if an < 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = ao
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+j<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 716 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
g:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != at {
		k = C
		goto n
	}
	au = Fn64(m, l0)
	a = m.M
	if au < 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = av
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(aw+k<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if ax != 712 {
		E = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	E = D
p:
	F = E
q:
	if F == 0 {
		goto d
	}
	l = Fn192(m, l0)
	a = m.M
	if l == 0 {
		goto d
	}
	if l == 0 {
		goto a
	}
	d = l
	g = 2
r:
	if g != 1 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ay + -23 {
	case 0, 1, 3:
		goto a
	default:
		b = d
	case 4:
		I = d
		goto h
	case 5:
		O = d
		goto i
	}
b:
	if b != 0 {
		goto t
	}
	V = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if W == V {
		X = V
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aE
u:
	if X == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
j:
	ae = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if af == ae {
		ag = ae
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aM
v:
	if ag == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	ah = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + -1
	m.G0 = e + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ak, 16891482)
	a = m.M
	goto f
k:
	h = m.G0
	u = *(*int32)(unsafe.Add(a, uint32(f+788)))
	v = 8192
	if uint32(u+v) < uint32(h) {
		z = 0
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if aj != 0 {
		x = 1
		y = u
		goto x
	}
	Fn4007(m, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f+788)))
	x = base.B2i32(uint32(h) <= uint32(w+v))
	y = w
x:
	z = x & base.B2i32(uint32(y+-16384) <= uint32(h))
w:
	m.G0 = h
	if z == 0 {
		goto f
	}
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = 0
	goto q
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = Fn142(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	aJ = m.G0
	r = aJ - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	aa = -5
	if Z == aa {
		goto y
	}
	ab = Z + 1
z:
	ac = -5
	if Y == ac {
		goto A
	}
	ad = Y + 1
B:
	aK = Fn89(m, l0, aH, aG, ab, aF, ad, 16834110, e)
	a = m.M
	m.G0 = r + 16
	goto j
a:
	b = 0
	goto b
C:
	if g != 2 {
		b = c
		goto b
	}
	T = 8
	aB = *(*int32)(unsafe.Add(a, uint32(c+T)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+T)))
	if aC != 9 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if U != 0 {
		d = U
		g = 2
		goto r
	}
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if p == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P < 1 {
		goto a
	}
	q = p + 8
	Q = P
D:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	R = Fn145(m, aA, g)
	a = m.M
	if R != 0 {
		b = R
		goto b
	}
	S = Q + -1
	if S == 0 {
		goto a
	}
	q = q + 4
	Q = S
	goto D
h:
	n = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if n == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J < 1 {
		goto a
	}
	o = n + 8
	K = J
E:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	L = Fn145(m, az, g)
	a = m.M
	if L != 0 {
		b = L
		goto b
	}
	N = K + -1
	if N == 0 {
		goto a
	}
	o = o + 4
	K = N
	goto E
s:
	c = d
F:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 25 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if H == 0 {
		goto a
	}
	c = H
	goto F
G:
	switch G + -16 {
	case 0:
		goto C
	default:
		b = c
		goto b
	case 7, 8, 10:
		goto a
	case 11:
		I = c
		goto h
	case 12:
		O = c
		goto i
	}
y:
	ab = aa
	goto z
A:
	ad = ac
	goto B
}
func Fn291(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, d, f, q, r, R, s, t, u, v, S, g, T, h, U int32
	var V, W, X, w, Y, x, Z, y, aa, ab, ac, i, ad, z, ae, A int32
	var B, C, D, af, ag, ah, j, ai, E, aj, F, G, H, k, ak, l int32
	var I, n, J, K, e, L, al, am, an, b, ao, N, ap, O, aq, P int32
	var c, Q, ar int32
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != U {
		goto e
	}
	V = Fn64(m, l0)
	a = m.M
	if -1 < V {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	c = 0
a:
	Q = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + -1
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, S, 16891482)
	a = m.M
	goto d
h:
	f = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(d+788)))
	r = 8192
	if uint32(q+r) < uint32(f) {
		v = 0
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if R != 0 {
		t = 1
		u = q
		goto k
	}
	Fn4007(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d+788)))
	t = base.B2i32(uint32(f) <= uint32(s+r))
	u = s
k:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(f))
j:
	m.G0 = f
	if v == 0 {
		goto d
	}
	goto c
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(X+h<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(w+16)))
	x = 12
	Z = *(*int32)(unsafe.Add(a, uint32(w+x)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if y != aa {
		i = y
		goto l
	}
	ab = Fn64(m, l0)
	a = m.M
	if ab < 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ac
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(ad+i<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if ae != 25 {
		A = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	A = z
n:
	B = A
o:
	if B == 0 {
		goto b
	}
	C = Fn307(m, l0)
	a = m.M
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != af {
		j = D
		goto p
	}
	ag = Fn64(m, l0)
	a = m.M
	if ag < 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = ah
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ai+j<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj != 26 {
		F = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	F = E
r:
	G = F
s:
	if G == 0 {
		goto b
	}
	H = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k+-1 < H {
		e = H
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = k<<2 + ak + -4
	I = k
t:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(J+-4) < 3 {
		goto u
	}
	if J != 0 {
		e = n
		goto g
	}
u:
	K = I + -1
	if 0 < K {
		l = l + -4
		I = K
		goto t
	}
	e = n
g:
	if e == 0 {
		c = g
		goto a
	}
	L = 20
	al = *(*int32)(unsafe.Add(a, uint32(e+L)))
	am = *(*int32)(unsafe.Add(a, uint32(e+24)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	b = Fn5197(m, an, 36)
	a = m.M
	if b == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8
	*(*int32)(unsafe.Add(a, uint32(b+32))) = am
	*(*int32)(unsafe.Add(a, uint32(b+28))) = al
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+4))) = C
v:
	if b == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao == 0 {
		c = b
		goto a
	}
w:
	N = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if O == N {
		P = N
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aq
x:
	if P == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		c = g
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	B = 0
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = 0
	goto s
}
func Fn304(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, D, d, i, E, F, ar, G, H, I, J, as, l, at, n, au int32
	var av, aw, ax, K, L, N, O, P, ay, az, aA, o, aB, Q, aC, R int32
	var p, b, S, q, aD, r, T, s, U, V, e, W, X, Y, aE, f int32
	var Z, t, aa, ab, ac, aF, ad, ae, aG, aH, u, af, ag, v, aI, w int32
	var ah, ai, x, j, y, aJ, aj, ak, aK, aL, al, am, g, aM, aN, aO int32
	var aP, aQ, aR, z, A, aS, aT, k, B, h, aU, an, aV, ao, aW, ap int32
	var c, aq, aX int32
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		c = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != au {
		goto e
	}
	av = Fn64(m, l0)
	a = m.M
	if -1 < av {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	c = 0
a:
	aq = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX + -1
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, as, 16891482)
	a = m.M
	goto d
n:
	i = m.G0
	E = *(*int32)(unsafe.Add(a, uint32(d+788)))
	F = 8192
	if uint32(E+F) < uint32(i) {
		J = 0
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if ar != 0 {
		H = 1
		I = E
		goto q
	}
	Fn4007(m, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d+788)))
	H = base.B2i32(uint32(i) <= uint32(G+F))
	I = G
q:
	J = H & base.B2i32(uint32(I+-16384) <= uint32(i))
p:
	m.G0 = i
	if J == 0 {
		goto d
	}
	goto c
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ax+n<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(K+16)))
	N = 12
	O = *(*int32)(unsafe.Add(a, uint32(K+N)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if P != ay {
		o = P
		goto r
	}
	az = Fn64(m, l0)
	a = m.M
	if az < 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = aA
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aB+o<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aC != 11 {
		R = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	R = Q
t:
	p = R
u:
	if p == 0 {
		goto g
	}
	b = Fn303(m, l0)
	a = m.M
	if b == 0 {
		goto g
	}
	S = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q+-1 < S {
		e = S
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = q<<2 + aD + -4
	T = q
v:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(U+-4) < 3 {
		goto w
	}
	if U != 0 {
		e = s
		goto h
	}
w:
	V = T + -1
	if 0 < V {
		r = r + -4
		T = V
		goto v
	}
	e = s
h:
	if e == 0 {
		c = l
		goto a
	}
	W = 20
	X = *(*int32)(unsafe.Add(a, uint32(e+W)))
	Y = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	if b != 0 {
		goto x
	}
	h = 0
i:
	if h == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		c = h
		goto a
	}
y:
	an = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if ao == an {
		ap = an
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = aW
z:
	if ap == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		c = l
		goto a
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
	goto u
x:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1 <= f {
		goto A
	}
	v = 0
B:
	if v == f {
		g = b
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = Fn3727(m, v, aI)
	a = m.M
	if w != 0 {
		goto C
	}
	h = 0
	goto i
A:
	Z = 0
	t = b + 8
	aa = f
D:
	ab = 1
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aF != 22 {
		u = ab
		goto k
	}
	ad = 4
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae+ad)))
	if aG != 19646544 {
		u = ab
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	u = base.B2i32(aH != 0)
k:
	af = u + Z
	ag = aa + -1
	if ag != 0 {
		Z = af
		t = t + 4
		aa = ag
		goto D
	}
	v = af
	goto B
j:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	switch aM {
	case 0:
		goto b
	case 1:
		goto E
	default:
	}
F:
	aR = Fn140(m, l0, g, O, L, X, Y, aE)
	a = m.M
	z = aR
G:
	A = 0
	if z == A {
		B = A
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p+32)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn5197(m, aT, 8)
	a = m.M
	if k == 0 {
		B = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k+4))) = aS
	B = k
l:
	h = B
	goto i
C:
	if f < 1 {
		goto H
	}
	ah = 8
	ai = f
	x = b + ah
	j = 0
I:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if aJ != 22 {
		goto m
	}
	aj = 4
	ak = *(*int32)(unsafe.Add(a, uint32(y+aj)))
	aK = *(*int32)(unsafe.Add(a, uint32(ak+aj)))
	if aK != 19646544 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if aL == 0 {
		al = j
		goto J
	}
m:
	*(*int32)(unsafe.Add(a, uint32(w+ah+j<<2))) = y
	al = j + 1
J:
	am = ai + -1
	if am != 0 {
		ai = am
		x = x + 4
		j = al
		goto I
	}
H:
	g = w
	goto j
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aQ = Fn3789(m, g, O, L, X, Y, aP)
	a = m.M
	z = aQ
	goto G
E:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 22 {
		goto F
	}
	goto b
	goto b
}
func Fn367(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, c, f, w, x, aj, y, z, A, B, ak, k, al, C, D int32
	var am, E, F, an, ao, ap, l, aq, G, ar, H, I, J, as, at, au int32
	var n, av, K, aw, L, N, d, O, P, ax, g, ay, az, Q, o, aA int32
	var R, aB, aC, e, S, p, q, T, aD, h, aE, aF, aG, U, V, aH int32
	var W, aI, X, aJ, Y, aK, Z, aL, aM, aN, r, aO, aa, aP, ab, i int32
	var j, aQ, aR, ac, ad, s, aS, t, ae, aT, af, aU, ag, aV, ah, b int32
	var ai, aW int32
	_, _, _ = aA, aH, aT
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al != 0 {
		b = k
		goto a
	}
	C = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	am = Fn366(m, l0)
	a = m.M
	if am == 0 {
		goto b
	}
	E = 12
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	if F != an {
		l = F
		goto h
	}
	ao = Fn64(m, l0)
	a = m.M
	if ao < 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = ap
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aq+l<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if ar != E {
		H = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	H = G
j:
	I = H
k:
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J != as {
		n = J
		goto l
	}
	at = Fn64(m, l0)
	a = m.M
	if at < 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = au
l:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(av+n<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if aw != 4 {
		L = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	L = K
n:
	N = L
o:
	if N == 0 {
		goto b
	}
	d = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = 16817960
	ax = m.G0
	g = ax - 16
	m.G0 = g
	ay = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ay == d {
		goto p
	}
	az = Fn4469(m)
	a = m.M
	if az != 0 {
		goto f
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	o = 0
	aA = Fn89(m, l0, O, o, o, o, -1, P, d)
	a = m.M
f:
	m.G0 = g + 16
	W = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if X == W {
		Y = W
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aJ
r:
	if Y == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	ai = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW + -1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ak, 16891482)
	a = m.M
	goto e
g:
	f = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(c+788)))
	x = 8192
	if uint32(w+x) < uint32(f) {
		B = 0
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aj != 0 {
		z = 1
		A = w
		goto t
	}
	Fn4007(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c+788)))
	z = base.B2i32(uint32(f) <= uint32(y+x))
	A = y
t:
	B = z & base.B2i32(uint32(A+-16384) <= uint32(f))
s:
	m.G0 = f
	if B == 0 {
		goto e
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		b = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Z != aL {
		r = Z
		goto u
	}
	aM = Fn64(m, l0)
	a = m.M
	if aM < 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aN
u:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(aO+r<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aP != 4 {
		ab = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ab = aa
w:
	i = ab
x:
	if i == 0 {
		goto y
	}
	j = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ac = 16
	ad = *(*int32)(unsafe.Add(a, uint32(i+ac)))
	s = -5
	aS = m.G0
	t = aS - ac
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	if ad == s {
		goto z
	}
	ae = ad + 1
A:
	aT = Fn89(m, l0, aQ, aR, ae, s, -5, 17022471, j)
	a = m.M
	m.G0 = t + 16
	af = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if ag == af {
		ah = af
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aV
B:
	if ah == 0 {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = j
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto o
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if R != 0 {
		e = R
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+(Q+-1)<<2)))
	e = aC
C:
	S = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if S != -1 {
		goto D
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != T {
		goto E
	}
	h = 0
c:
	aE = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	aF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(e+20)))
	U = aE + 1
	if U != 0 {
		goto F
	}
	V = -1
G:
	aH = Fn89(m, l0, O, aF, h, aG, V, P, d)
	a = m.M
	goto f
D:
	h = S + 1
	goto c
E:
	if T == 0 {
		h = q - 0
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p+2708)))
	h = q - aD
	goto c
F:
	V = U
	goto G
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	b = k
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto x
z:
	ae = s
	goto A
}
func Fn372(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, e, j, s, t, R, u, v, w, x, S, f, T, k, U int32
	var V, W, X, y, Y, z, Z, A, aa, ab, ac, l, ad, d, ae, af int32
	var B, C, ag, ah, D, ai, aj, ak, al, E, g, F, n, am, o, G int32
	var p, H, I, h, J, K, L, an, ao, ap, aq, ar, b, i, as, N int32
	var at, O, au, P, c, Q, av int32
	q = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	if r == 4000 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != U {
		goto e
	}
	V = Fn64(m, l0)
	a = m.M
	if -1 < V {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
a:
	Q = l0 + 88
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + -1
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, S, 16891482)
	a = m.M
	goto d
i:
	j = m.G0
	s = *(*int32)(unsafe.Add(a, uint32(e+788)))
	t = 8192
	if uint32(s+t) < uint32(j) {
		x = 0
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if R != 0 {
		v = 1
		w = s
		goto l
	}
	Fn4007(m, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e+788)))
	v = base.B2i32(uint32(j) <= uint32(u+t))
	w = u
l:
	x = v & base.B2i32(uint32(w+-16384) <= uint32(j))
k:
	m.G0 = j
	if x == 0 {
		goto d
	}
	goto c
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(X+k<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(y+16)))
	z = 12
	Z = *(*int32)(unsafe.Add(a, uint32(y+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	if A != aa {
		l = A
		goto m
	}
	ab = Fn64(m, l0)
	a = m.M
	if ab < 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = ac
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(ad+l<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae != 1 {
		E = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = Fn793(m, af)
	a = m.M
	if B != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
b:
	if g == 0 {
		goto p
	}
	F = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n+-1 < F {
		h = F
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = n<<2 + am + -4
	G = n
q:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(H+-4) < 3 {
		goto r
	}
	if H != 0 {
		h = p
		goto g
	}
r:
	I = G + -1
	if 0 < I {
		o = o + -4
		G = I
		goto q
	}
	h = p
g:
	if h == 0 {
		c = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g+4)))
	K = 0
	L = 20
	an = *(*int32)(unsafe.Add(a, uint32(h+L)))
	ao = *(*int32)(unsafe.Add(a, uint32(h+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	if J != 0 {
		goto s
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ar, 16875858)
	a = m.M
	i = aq
h:
	if i == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as == 0 {
		c = i
		goto a
	}
t:
	N = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if O == N {
		P = N
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = au
u:
	if P == 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		c = f
		goto a
	}
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	c = f
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto b
f:
	g = E
	goto b
o:
	C = Fn75(m, l0, B)
	a = m.M
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	D = 20
	ai = *(*int32)(unsafe.Add(a, uint32(d+D)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	al = Fn3795(m, C, 1, ag, ah, ai, aj, ak)
	a = m.M
	E = al
	goto f
s:
	b = Fn5197(m, ap, 28)
	a = m.M
	if b == 0 {
		i = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+20))) = an
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+8))) = K
	*(*int32)(unsafe.Add(a, uint32(b+4))) = K
	i = b
	goto h
}
func Fn373(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, e, o, L, N, aM, O, P, Q, R, aN, t, aO, S, T int32
	var U, V, aP, aQ, f, aR, u, aS, aT, aU, aV, W, aW, aX, X, v int32
	var aY, w, Y, aZ, a0, a1, x, a2, a3, b, Z, a4, aa, ab, a5, a6 int32
	var a7, ac, ad, a8, y, a9, ba, ae, bb, af, z, bc, bd, be, bf, g int32
	var bg, ag, bh, bi, bj, bk, bl, bm, ah, bn, h, bo, A, ai, aj, ak int32
	var bp, bq, br, B, bs, al, bt, am, an, p, bu, q, ao, i, bv, ap int32
	var bw, aq, bx, ar, by, as, at, bz, bA, j, bB, C, bC, bD, bE, bF int32
	var au, bG, bH, av, D, bI, E, aw, bJ, bK, bL, F, bM, bN, c, ax int32
	var bO, ay, az, bP, bQ, bR, aA, aB, bS, G, bT, bU, aC, bV, aD, H int32
	var bW, bX, bY, bZ, k, b0, aE, b1, b2, b3, b4, b5, b6, aF, b7, l int32
	var b8, I, aG, b9, r, ca, s, aH, n, cb, aI, cc, aJ, cd, aK, d int32
	var aL, ce int32
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto r
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	t = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		d = t
		goto a
	}
	S = l0 + 8
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto s
	}
	aP = Fn5331(m)
	a = m.M
	aQ = Fn4006(m, aP, 1)
	a = m.M
	if aQ == 0 {
		goto t
	}
s:
	Fn95(m, l0)
	a = m.M
t:
	f = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		b = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != aS {
		goto l
	}
	aT = Fn64(m, l0)
	a = m.M
	if -1 < aT {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = f
b:
	Z = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4 + -1
	if b == 0 {
		goto h
	}
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto v
	}
	a5 = Fn5331(m)
	a = m.M
	a6 = Fn4006(m, a5, 1)
	a = m.M
	if a6 == 0 {
		goto w
	}
v:
	Fn95(m, l0)
	a = m.M
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		h = 0
		goto d
	}
	ac = l0 + 8
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	a8 = Fn70(m, l0, 22)
	a = m.M
	if a8 == 0 {
		goto m
	}
	y = Fn165(m, l0)
	a = m.M
	if y == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		h = y
		goto d
	}
	ba = Fn4469(m)
	a = m.M
	if ba == 0 {
		h = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
x:
	h = 0
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	A = h
	ai = bo
y:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ai + -1
	if A == 0 {
		goto h
	}
	aj = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	if ak != bp {
		B = ak
		goto z
	}
	bq = Fn64(m, l0)
	a = m.M
	if bq < 0 {
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = br
z:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bs+B<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if bt != aj {
		am = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	am = al
B:
	an = am
C:
	if an == 0 {
		goto h
	}
	p = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = Fn5197(m, bu, 8)
	a = m.M
	if q == p {
		i = p
		goto n
	}
	ao = Fn118(m, l0, b, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao == 0 {
		i = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = A
	i = q
n:
	if i == 0 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv == 0 {
		d = i
		goto a
	}
D:
	ap = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(bw+88)))
	if aq == ap {
		ar = ap
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ar = bx
E:
	if ar == 0 {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
a:
	aL = l0 + 88
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ce + -1
	return d
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aN, 16891482)
	a = m.M
	goto k
r:
	o = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(e+788)))
	N = 8192
	if uint32(L+N) < uint32(o) {
		R = 0
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if aM != 0 {
		P = 1
		Q = L
		goto G
	}
	Fn4007(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e+788)))
	P = base.B2i32(uint32(o) <= uint32(O+N))
	Q = O
G:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(o))
F:
	m.G0 = o
	if R == 0 {
		goto k
	}
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by != 0 {
		d = t
		goto a
	}
	as = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 1
	if at == 4000 {
		goto H
	}
	bz = Fn5331(m)
	a = m.M
	bA = Fn4006(m, bz, 1)
	a = m.M
	if bA == 0 {
		goto I
	}
H:
	Fn95(m, l0)
	a = m.M
I:
	j = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bB != 0 {
		c = j
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != bC {
		goto o
	}
	bD = Fn64(m, l0)
	a = m.M
	if -1 < bD {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = j
c:
	ax = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bO + -1
	if c == 0 {
		goto i
	}
	ay = l0 + 88
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az + 1
	if az == 4000 {
		goto K
	}
	bP = Fn5331(m)
	a = m.M
	bQ = Fn4006(m, bP, 1)
	a = m.M
	if bQ == 0 {
		goto L
	}
K:
	Fn95(m, l0)
	a = m.M
L:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR != 0 {
		l = 0
		goto e
	}
	aA = l0 + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	bS = Fn70(m, l0, 22)
	a = m.M
	if bS == 0 {
		goto p
	}
	G = Fn165(m, l0)
	a = m.M
	if G == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bT == 0 {
		l = G
		goto e
	}
	bU = Fn4469(m)
	a = m.M
	if bU == 0 {
		l = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
M:
	l = 0
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	I = l
	aG = b8
N:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aG + -1
	if I == 0 {
		goto i
	}
	b9 = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if b9 == 0 {
		goto i
	}
	r = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = Fn5197(m, ca, 8)
	a = m.M
	if s == r {
		n = r
		goto q
	}
	aH = Fn118(m, l0, c, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH == 0 {
		n = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = I
	n = s
q:
	if n == 0 {
		goto O
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb == 0 {
		d = n
		goto a
	}
O:
	aI = 0
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if aJ == aI {
		aK = aI
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = cd
P:
	if aK == 0 {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto a
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(aV+u<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(W+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(W+12)))
	X = Fn74(m, l0)
	a = m.M
	if X == 0 {
		goto Q
	}
	v = Fn76(m, l0)
	a = m.M
	if v == 0 {
		b = f
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(X+4)))
	w = 0
	Y = 20
	aZ = *(*int32)(unsafe.Add(a, uint32(v+Y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	x = Fn3802(m, aY, w, w, aX, aW, aZ, a0, a1)
	a = m.M
	if x == w {
		goto R
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		b = x
		goto b
	}
R:
	a3 = Fn4469(m)
	a = m.M
	if a3 == 0 {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto b
u:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU != 0 {
		b = f
		goto b
	}
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	b = f
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	ae = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bb == ae {
		h = ae
		goto d
	}
	af = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc != 0 {
		A = 0
		ai = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = z + 1
	if z == 4000 {
		goto S
	}
	bd = Fn5331(m)
	a = m.M
	be = Fn4006(m, bd, 1)
	a = m.M
	if be == 0 {
		goto T
	}
S:
	Fn95(m, l0)
	a = m.M
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		goto f
	}
	g = Fn70(m, l0, 22)
	a = m.M
	if g == 0 {
		goto f
	}
	bg = Fn66(m, 1, 31, l0)
	a = m.M
	if bg == 0 {
		goto f
	}
	ag = 0
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	bi = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bl = *(*int32)(unsafe.Add(a, uint32(g+24)))
	Fn198(m, l0, bh, bi, bj, bk, bl, 16862577, ag)
	a = m.M
	bm = Fn4469(m)
	a = m.M
	if bm == ag {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	ah = l0 + 88
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + -1
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = 0
	goto C
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	d = t
	goto a
o:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(bF+C<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(au+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(au+12)))
	av = Fn74(m, l0)
	a = m.M
	if av == 0 {
		goto U
	}
	D = Fn76(m, l0)
	a = m.M
	if D == 0 {
		c = j
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(av+4)))
	E = 0
	aw = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(D+aw)))
	bK = *(*int32)(unsafe.Add(a, uint32(D+24)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	F = Fn3802(m, bI, E, E, bH, bG, bJ, bK, bL)
	a = m.M
	if F == E {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM == 0 {
		c = F
		goto c
	}
V:
	bN = Fn4469(m)
	a = m.M
	if bN == 0 {
		c = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto c
J:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE != 0 {
		c = j
		goto c
	}
	goto o
U:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C
	c = j
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	aC = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bV == aC {
		l = aC
		goto e
	}
	aD = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(aD)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bW != 0 {
		I = 0
		aG = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = H + 1
	if H == 4000 {
		goto W
	}
	bX = Fn5331(m)
	a = m.M
	bY = Fn4006(m, bX, 1)
	a = m.M
	if bY == 0 {
		goto X
	}
W:
	Fn95(m, l0)
	a = m.M
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		goto g
	}
	k = Fn70(m, l0, 22)
	a = m.M
	if k == 0 {
		goto g
	}
	b0 = Fn66(m, 1, 31, l0)
	a = m.M
	if b0 == 0 {
		goto g
	}
	aE = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	b2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	Fn198(m, l0, b1, b2, b3, b4, b5, 16862577, aE)
	a = m.M
	b6 = Fn4469(m)
	a = m.M
	if b6 == aE {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aB
	aF = l0 + 88
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = b7 + -1
	goto M
}
func Fn420(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, e, h, r, s, P, t, u, v, w, Q, f, R, i, S int32
	var T, U, V, x, W, X, y, z, Y, Z, aa, A, ab, j, ac, B int32
	var C, ad, k, ae, af, d, D, ag, E, l, ah, n, F, o, G, H int32
	var g, I, ai, J, aj, ak, al, b, am, K, an, L, ao, N, c, O int32
	var ap int32
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != S {
		goto f
	}
	T = Fn64(m, l0)
	a = m.M
	if -1 < T {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
a:
	O = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, Q, 16891482)
	a = m.M
	goto e
h:
	h = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(e+788)))
	s = 8192
	if uint32(r+s) < uint32(h) {
		w = 0
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if P != 0 {
		u = 1
		v = r
		goto k
	}
	Fn4007(m, e)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e+788)))
	u = base.B2i32(uint32(h) <= uint32(t+s))
	v = t
k:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(h))
j:
	m.G0 = h
	if w == 0 {
		goto e
	}
	goto d
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(V+i<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(x+16)))
	X = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto l
	}
	Y = Fn5331(m)
	a = m.M
	Z = Fn4006(m, Y, 1)
	a = m.M
	if Z == 0 {
		goto m
	}
l:
	Fn95(m, l0)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa != 0 {
		d = 0
		goto b
	}
	A = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	j = 0
	ac = Fn69(m, j, 15, l0, 16943626)
	a = m.M
	if ac == j {
		goto c
	}
	B = Fn74(m, l0)
	a = m.M
	if B == 0 {
		goto c
	}
	C = 0
	ad = Fn66(m, C, 33, l0)
	a = m.M
	if ad == C {
		goto c
	}
	k = Fn110(m, l0, B, 2)
	a = m.M
	if k == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae == 0 {
		d = k
		goto b
	}
n:
	af = Fn4469(m)
	a = m.M
	if af == 0 {
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
b:
	D = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + -1
	if d == 0 {
		goto o
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l+-1 < E {
		g = E
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = l<<2 + ah + -4
	F = l
p:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(G+-4) < 3 {
		goto q
	}
	if G != 0 {
		g = o
		goto g
	}
q:
	H = F + -1
	if 0 < H {
		n = n + -4
		F = H
		goto p
	}
	g = o
g:
	if g == 0 {
		c = f
		goto a
	}
	I = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	J = 20
	aj = *(*int32)(unsafe.Add(a, uint32(g+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(g+24)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	b = Fn5197(m, al, 36)
	a = m.M
	if b == I {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ak
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+24))) = W
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+4))) = I
r:
	if b == 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am == 0 {
		c = b
		goto a
	}
s:
	K = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if L == K {
		N = K
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ao
t:
	if N == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		c = f
		goto a
	}
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	c = f
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	d = j
	goto b
}
func Fn421(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, d, g, q, r, H, s, t, u, v, I, h, J, i, K int32
	var L, N, O, w, P, Q, j, x, R, y, k, S, l, z, n, A int32
	var B, e, C, T, U, V, W, X, b, f, Y, D, Z, E, aa, F int32
	var c, G, ab int32
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != K {
		goto d
	}
	L = Fn64(m, l0)
	a = m.M
	if -1 < L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = h
a:
	G = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + -1
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, I, 16891482)
	a = m.M
	goto c
h:
	g = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(d+788)))
	r = 8192
	if uint32(q+r) < uint32(g) {
		v = 0
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if H != 0 {
		t = 1
		u = q
		goto k
	}
	Fn4007(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d+788)))
	t = base.B2i32(uint32(g) <= uint32(s+r))
	u = s
k:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(g))
j:
	m.G0 = g
	if v == 0 {
		goto c
	}
	goto b
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(O+i<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(w+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(w+12)))
	j = Fn426(m, l0)
	a = m.M
	if j == 0 {
		goto e
	}
	x = 0
	R = Fn66(m, x, 33, l0)
	a = m.M
	if R == x {
		goto e
	}
	y = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k+-1 < y {
		e = y
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = k<<2 + S + -4
	z = k
l:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(A+-4) < 3 {
		goto m
	}
	if A != 0 {
		e = n
		goto f
	}
m:
	B = z + -1
	if 0 < B {
		l = l + -4
		z = B
		goto l
	}
	e = n
f:
	if e != 0 {
		goto n
	}
	c = 0
	goto a
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		c = h
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	c = h
	goto a
n:
	C = 20
	T = *(*int32)(unsafe.Add(a, uint32(e+C)))
	U = *(*int32)(unsafe.Add(a, uint32(e+24)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	if j != 0 {
		goto o
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, X, 16888376)
	a = m.M
	f = W
g:
	if f == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y == 0 {
		c = f
		goto a
	}
p:
	D = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if E == D {
		F = D
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aa
q:
	if F == 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
o:
	b = Fn5197(m, V, 36)
	a = m.M
	if b == 0 {
		f = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+32))) = U
	*(*int32)(unsafe.Add(a, uint32(b+28))) = T
	*(*int32)(unsafe.Add(a, uint32(b+24))) = P
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+4))) = j
	f = b
	goto g
}
func Fn494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, g, Z, h, aa, z, i, ab, p, d, A, B, C, D, q, E int32
	var F, G, r, H, I, ac, e, J, K, b, s, t, u, v, L, N int32
	var O, ad, ae, j, k, l, P, Q, R, w, f, af, x, S, T, U int32
	var V, c, n, ag, o, ah, y, W, X int32
	_ = ae
	if l0&3 == 0 {
		d = l0
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 0 {
		goto h
	}
	J = l0 - l0
i:
	K = J + 2
	b = Fn2579(m, K)
	a = m.M
	if b == 0 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s != 0 {
		goto k
	}
	c = b
	n = 0
c:
	if l1 == 0 {
		o = c
		goto e
	}
	switch n & 255 {
	case 0, 10:
		o = c
		goto e
	default:
	}
	ag = 10
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ag)
	o = c + 1
e:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ah)
	y = o - b + 1
	if uint32(y) < uint32(K) {
		goto l
	}
	return b
f:
	return X
g:
	X = 0
	goto f
m:
	j = l0
	k = b
	l = s
	P = 0
n:
	if P&1 == 0 {
		w = j
		f = l
		goto d
	}
	if l&255 != 10 {
		w = j
		f = l
		goto d
	}
	Q = j + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R != 0 {
		w = Q
		f = R
		goto d
	}
	c = k
	n = 0
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l3+32))) = 15
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = Fn1228(m, ad)
	a = m.M
	goto g
b:
	J = e - l0
	goto i
a:
	A = d + -5
	B = d + -4
o:
	C = 4
	D = A + C
	q = B + C
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = q
		goto o
	}
	G = D
	r = q
p:
	H = 1
	I = G + H
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ac != 0 {
		G = I
		r = r + H
		goto p
	}
	e = I
	goto b
h:
	g = l0 + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aa == 0 {
		e = h
		goto b
	}
	z = 3
	i = l0 + z
	if i&z == 0 {
		d = i
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ab == 0 {
		e = i
		goto b
	}
	p = l0 + 4
	if p&3 != 0 {
		e = p
		goto b
	}
	d = p
	goto a
k:
	if l2 == 0 {
		goto m
	}
	t = l0 + 1
	u = b
	v = s
q:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(v)
	L = 1
	N = u + L
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 0 {
		t = t + L
		u = N
		v = O
		goto q
	}
	c = N
	n = v
	goto c
r:
	c = T
	n = x
	goto c
d:
	af = base.B2i32(f&255 == 13)
	if f&255 == 13 {
		goto s
	}
	x = f
t:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(x)
	S = 1
	T = k + S
	U = w + S
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V != 0 {
		j = U
		k = T
		l = V
		P = af
		goto n
	}
	goto r
s:
	x = 10
	goto t
l:
	if y == 0 {
		return b
	}
	W = Fn2581(m, b, y)
	a = m.M
	if W != 0 {
		X = W
		goto f
	}
	Fn2582(m, b)
	a = m.M
	goto g
}
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, i, j, k, l, n, h int32
	_ = j
	d = 1
	c = m.T0[l0].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3+2692))) = d
	if c == -1 {
		h = d
		goto a
	}
	if c != 239 {
		goto b
	}
	e = m.T0[l0].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	if e == 187 {
		goto c
	}
	m.T0[l1].(func(*base.Module, int32, int32))(m, e, l3)
	a = m.M
	m.T0[l1].(func(*base.Module, int32, int32))(m, 239, l3)
	a = m.M
	return 1
a:
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l3+2700)))
	if g == 0 {
		goto e
	}
	Fn2582(m, g)
	a = m.M
e:
	b = Fn2579(m, 6)
	a = m.M
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3+32))) = 15
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = Fn1228(m, i)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l3+2700))) = b
	h = base.B2i32(b != 0)
	goto a
b:
	m.T0[l1].(func(*base.Module, int32, int32))(m, c, l3)
	a = m.M
	return 1
c:
	f = m.T0[l0].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	if f == 191 {
		goto d
	}
	m.T0[l1].(func(*base.Module, int32, int32))(m, f, l3)
	a = m.M
	m.T0[l1].(func(*base.Module, int32, int32))(m, 187, l3)
	a = m.M
	m.T0[l1].(func(*base.Module, int32, int32))(m, 239, l3)
	a = m.M
	return 1
f:
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(k)
	goto g
}
func Fn508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, j, k, l, v, n, w, d, o, p, e, f, g, q, r int32
	var s, x, h, i, y, t, z, A, B, C, D, E, F, G, H, c int32
	_, _ = D, H
	u = m.G0
	b = u - 32
	m.G0 = b
	if l0 != 0 {
		goto e
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l == j {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if v != 0 {
		c = j
		goto a
	}
f:
	n = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	d = Fn3310(m, 16896653)
	a = m.M
	if d == n {
		goto b
	}
	Fn4458(m, k, w, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	c = n
a:
	m.G0 = b + 32
	return c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if g == 0 {
		goto c
	}
	if -1 < l1 {
		h = l1
		i = g
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		h = l1
		i = g
		goto d
	}
	r = 0
	s = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if s < r {
		c = r
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+12)))
	h = s + l1
	i = x
d:
	y = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	c = y
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if t == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(e+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		D = Fn4454(m, C, 16912317, b+16)
		a = m.M
		c = B
		goto a
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = Fn4454(m, G, 16876757, b)
	a = m.M
	c = F
	goto a
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, i, j, t, u, v, c, k, l, d, e, f, n, o int32
	var w, g, h, x, p, y, z, A, B, C, D, E, q int32
	_, _ = B, E
	r = m.G0
	b = r - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if j == s {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if t != 0 {
		goto a
	}
e:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == u {
		goto a
	}
	Fn4458(m, i, v, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	q = -1
f:
	m.G0 = b + 32
	return q
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if f == 0 {
		goto b
	}
	if -1 < l1 {
		g = l1
		h = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		g = l1
		h = f
		goto c
	}
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if o < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+20)))
	g = o + l1
	h = w
c:
	x = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l2)
	a = m.M
	q = x
	goto f
b:
	p = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if p == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
		A = *(*int32)(unsafe.Add(a, _consts[8]))
		B = Fn4454(m, A, 16912317, b+16)
		a = m.M
		goto a
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = Fn4454(m, D, 16789876, b)
	a = m.M
	goto a
}
func Fn515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, i, j, t, u, v, c, k, l, d, e, f, n, o int32
	var w, g, h, x, p, y, z, A, B, C, D, E, q int32
	_, _ = B, E
	r = m.G0
	b = r - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if j == s {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if t != 0 {
		goto a
	}
e:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == u {
		goto a
	}
	Fn4458(m, i, v, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	q = -1
f:
	m.G0 = b + 32
	return q
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if f == 0 {
		goto b
	}
	if -1 < l1 {
		g = l1
		h = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		g = l1
		h = f
		goto c
	}
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if o < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+20)))
	g = o + l1
	h = w
c:
	x = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, 0)
	a = m.M
	q = x
	goto f
b:
	p = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if p == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
		A = *(*int32)(unsafe.Add(a, _consts[8]))
		B = Fn4454(m, A, 16912317, b+16)
		a = m.M
		goto a
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = Fn4454(m, D, 16855198, b)
	a = m.M
	goto a
}
func Fn615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, c, y, ac, ad, z, j, k, l, A, B, C, n, D, ae, E int32
	var o, p, af, e, F, ag, ah, ai, q, r, G, H, I, s, J, aj int32
	var K, t, u, ak, f, g, L, N, al, i, am, d, O, an, ao, P int32
	var Q, R, S, T, ap, aq, ar, U, v, V, h, as, W, w, x, X int32
	var Y, Z, aa, b int32
	_ = am
	ab = m.G0
	c = ab - 16
	m.G0 = c
	y = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	if y < ad {
		goto j
	}
	z = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == l1 {
		b = z
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto k
	}
	l = j
l:
	if l != l1 {
		goto m
	}
	p = 1
f:
	if p != 0 {
		b = z
		goto a
	}
	af = Fn2340(m, l0, 19699560, c+12)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		b = af
		goto a
	}
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == ag {
		f = F
		g = e
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+84)))
	if -1 < ai {
		f = F
		g = e
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if q != 0 {
		goto n
	}
	r = e
o:
	if r != l1 {
		goto p
	}
	u = 1
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = u
	g = ak
g:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		b = f
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N == 0 {
		Z = f
		aa = g
		goto i
	}
	b = f
a:
	m.G0 = c + 16
	return b
i:
	Fn2323(m, aa)
	a = m.M
	b = Z
	goto a
j:
	al = m.G0
	i = al - 16
	m.G0 = i
	am = Fn2340(m, l1, 19699260, i+12)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d == 0 {
		goto c
	}
	O = 4
	an = *(*int32)(unsafe.Add(a, uint32(d+O)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&O != 0 {
		goto q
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
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if T == R {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ap != 0 {
		h = R
		goto b
	}
r:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, S, ar, 16863687)
	a = m.M
	h = aq
b:
	m.G0 = i + 16
	if h == 0 {
		b = y
		goto a
	}
	as = Fn2340(m, l0, 19699560, c+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		b = as
		goto a
	}
	w = Fn619(m, W, l1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		b = w
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	if Y != 0 {
		b = w
		goto a
	}
	Z = w
	aa = x
	goto i
d:
	p = o
	goto f
k:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if C < 1 {
		o = B
		goto d
	}
	n = k + 16
	D = C
s:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae == l1 {
		goto t
	}
	E = D + -1
	if E == 0 {
		o = B
		goto d
	}
	n = n + 4
	D = E
	goto s
u:
	o = base.B2i32(l1 == 19638760)
	goto d
m:
	A = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if A != 0 {
		l = A
		goto l
	}
	goto u
t:
	p = 1
	goto f
e:
	u = t
	goto h
n:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if I < 1 {
		t = H
		goto e
	}
	s = q + 16
	J = I
v:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if aj == l1 {
		goto w
	}
	K = J + -1
	if K == 0 {
		t = H
		goto e
	}
	s = s + 4
	J = K
	goto v
x:
	t = base.B2i32(l1 == 19638760)
	goto e
p:
	G = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if G != 0 {
		r = G
		goto o
	}
	goto x
w:
	u = 1
	goto h
q:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		h = -1
		goto b
	}
	v = -1
	V = U + v
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		h = v
		goto b
	}
	Fn2323(m, d)
	a = m.M
	h = v
	goto b
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, g, d, h, i, x, j, k, e, l, n, y, o, p, q int32
	var r, s, t, f, u, v, z, w int32
	if l2 < 1 {
		goto a
	}
	if l2 == 1 {
		s = l0
		t = l1
		goto b
	}
	c = l0
	b = l1
	g = l2 & 2147483646
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[10])))
	if h&1 == 0 {
		goto d
	}
	i = 17277984
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+d))))
	j = x
f:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	k = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	l = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[10])))
	if l&k == 0 {
		goto g
	}
	n = 17277984
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+e))))
	o = y
i:
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(o)
	p = 2
	q = c + p
	r = g + -2
	if r != 0 {
		c = q
		b = b + p
		g = r
		goto c
	}
	if l2&1 == 0 {
		goto a
	}
	s = q
	t = b + 2
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[10])))
	if u&1 == 0 {
		goto j
	}
	v = 17277984
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(v+f))))
	w = z
l:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(w)
a:
	return
d:
	if h&2 == 0 {
		j = d
		goto f
	}
	i = 17277728
	goto e
g:
	if l&2 == 0 {
		o = e
		goto i
	}
	n = 17277728
	goto h
j:
	if u&2 == 0 {
		w = f
		goto l
	}
	v = 17277728
	goto k
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, E, b, F, G, H, I, n, o, p, q, r, e, d, s, t int32
	var u, c, v, w, g, h, i, j, x, y, z, A, B, k, C, D int32
	var f int64
	l = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	F = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&8 == l {
		goto e
	}
	n = l2 + 8
	o = l2 + 16
f:
	if l1 < l4 {
		e = l1
		goto b
	}
	if l4 <= -1 {
		goto g
	}
	e = l4
b:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	s = l3 + l1
	t = 0
	if t < s {
		goto h
	}
	u = t
i:
	if l3 < 0 {
		goto j
	}
	c = l3
k:
	if -1 < l5 {
		goto l
	}
	if c <= l1-d {
		g = c
		goto c
	}
a:
	C = 0
m:
	Fn519(m, b)
	a = m.M
	D = C
n:
	m.G0 = b + 48
	return D
e:
	H = Fn524(m, l2, b, 0)
	a = m.M
	if H != 0 {
		D = -1
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	n = b + 8
	o = I
	goto f
g:
	p = l4 + l1
	q = 0
	if q < p {
		goto o
	}
	r = q
p:
	e = r
	goto b
o:
	r = p
	goto p
h:
	u = s
	goto i
j:
	c = u
	goto k
c:
	if e-g < d {
		goto a
	}
	h = 0
	if d == h {
		k = h
		goto d
	}
	i = l0 + g
	j = o
	x = d
q:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if y != z {
		goto r
	}
	A = 1
	B = x + -1
	if B != 0 {
		i = i + A
		j = j + A
		x = B
		goto q
	}
	k = h
d:
	if k != 0 {
		goto a
	}
	C = 1
	goto m
l:
	if l1 < c {
		goto a
	}
	if e-c < d {
		goto a
	}
	v = e - d
	if c < v {
		goto s
	}
	w = c
t:
	g = w
	goto c
s:
	w = v
	goto t
r:
	k = y - z
	goto d
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, k, I, l, c, t, n, o, u, d, J, b, K, L, N, e int32
	var O, v, w, x, y, P, p, q, z, Q, f, A, B, R, C, g int32
	var D, E, r, S, F, T, G, h, i, j, U, V, W, X, Y, s int32
	H = m.G0
	k = H - 16
	m.G0 = k
	if l3 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = I + l2
c:
	c = 0
	t = Fn4625(m, l1, l2, c, l3, 19573800, c, 2, c, c, k+8)
	a = m.M
	if t == c {
		s = c
		goto d
	}
	n = t
	o = l
i:
	if o != 0 {
		goto j
	}
	h = 0
	i = 1
b:
	j = l0 + 24
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = Fn5797(m, V, W, h, i, 0)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + -1
	s = X
d:
	m.G0 = k + 16
	return s
h:
	if l1 == 0 {
		l = l2
		goto c
	}
	if 3 <= uint32(l2) {
		l = l2
		goto c
	}
	n = l1
	o = l2
	goto i
j:
	u = 1
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != u {
		goto k
	}
	if d != 0 {
		h = d
		i = u
		goto b
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b = Fn509(m, J)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	C = -1
n:
	g = C
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	if g != -1 {
		h = d
		i = g
		goto b
	}
l:
	r = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if F == r {
		G = r
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = T
o:
	if G != 0 {
		s = r
		goto d
	}
	h = d
	i = -1
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&1 == 0 {
		N = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, N, 16928100)
		a = m.M
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(e)) {
		O = *(*int32)(unsafe.Add(a, uint32(b+12)))
		g = O * (1 - e&3)
		goto f
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = e & v
	y = w<<2 + b
	P = *(*int32)(unsafe.Add(a, uint32(y+8)))
	p = P
	q = y + 4
	z = w + -1
p:
	if 3 < uint32(p) {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	f = Q | p<<30
	A = z + -1
	if 0 < A {
		p = f
		q = q + -4
		z = A
		goto p
	}
	if f < 0 {
		goto q
	}
	g = f * (1 - x)
	goto f
a:
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, R, 16800745)
	a = m.M
	goto e
q:
	if uint32(x) < 2 {
		goto a
	}
	B = -2147483648
	if f == B {
		C = B
		goto n
	}
	goto a
	goto a
}
func Fn774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, g, j, A, B, k, C, D, b, E, F, c, l, h int32
	var n, o, p, q, r, G, d, H, I, J, K, e, s, L, t, u int32
	var v, f, i, N, O, w int32
	_ = D
	if !(-1 < l0) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, y, 16984571)
		a = m.M
		return x
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if j == z {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = B + -1
	b = j
f:
	*(*int32)(unsafe.Add(a, uint32(b+268))) = l1 ^ 1
	*(*int32)(unsafe.Add(a, uint32(b+264))) = l1
	*(*int64)(unsafe.Add(a, uint32(b+256))) = 0
	if l0 == 0 {
		w = b
		goto g
	}
	if uint32(l0) < 257 {
		goto b
	}
	if l1 == 0 {
		goto h
	}
	if -1 < l0 {
		goto i
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, F, 16883941)
	a = m.M
	d = E
a:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = d
	if d != 0 {
		goto b
	}
j:
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = b
d:
	w = 0
g:
	return w
b:
	*(*int32)(unsafe.Add(a, uint32(b+260))) = l0
	return b
e:
	k = Fn2579(m, 272)
	a = m.M
	if k != 0 {
		b = k
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Fn1228(m, C)
	a = m.M
	goto d
h:
	if -1 < l0 {
		goto l
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, I, 16883995)
	a = m.M
	f = H
c:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = f
	if f != 0 {
		goto b
	}
	goto j
i:
	c = Fn2328(m, 19573120)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l
	h = Fn770(m, l, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+28))) = h
	if h != 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= 1073741823 {
		goto n
	}
	d = 0
	goto a
m:
	p = 16
	q = h + p
	*(*int32)(unsafe.Add(a, uint32(c+20))) = q
	*(*int32)(unsafe.Add(a, uint32(c+p))) = q
	r = 8
	G = *(*int32)(unsafe.Add(a, uint32(h+r)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = G
	*(*int32)(unsafe.Add(a, uint32(c+r))) = l0
	d = c
	goto a
n:
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = 0
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = 0
	goto a
l:
	if l0 == 0 {
		f = 19690960
		goto c
	}
	if !(uint32(l0) < 2147483631) {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, K, 16905618)
		a = m.M
		f = J
		goto c
	}
	e = Fn2589(m, l0+17)
	a = m.M
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = s + 1
p:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l0
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l0+16))) = uint8(L)
	u = e
q:
	v = u
r:
	f = v
	goto c
o:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		u = t
		goto q
	}
	v = 0
	goto r
k:
	Fn2582(m, b)
	a = m.M
	goto d
}
func Fn783(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, v, d, w, p, e, x, y, z, f, j, A, B, q, C, c int32
	var r, g, D, E, s, b, k, F, G, l, H, I, h, t, u, i int32
	var J, K, L, N, n int32
	_ = C
	o = 0
	v = m.G0
	d = v - 48
	m.G0 = d
	w = Fn524(m, l0, d+4, 284)
	a = m.M
	if w < o {
		n = o
		goto b
	}
	p = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < e {
		goto h
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, y, 16984571)
	a = m.M
	b = x
c:
	if b == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if k == 0 {
		l = b
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if F == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(k+20)))
	l = G
e:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = Fn2171(m, l, d+4, H, 67)
	a = m.M
	if -1 < I {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if h == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if J != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = b
d:
	Fn519(m, d+4)
	a = m.M
	n = p
b:
	m.G0 = d + 48
	return n
h:
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	if j == z {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = B + -1
	c = j
m:
	*(*int32)(unsafe.Add(a, uint32(c+268))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+264))) = p
	*(*int64)(unsafe.Add(a, uint32(c+256))) = 0
	if e == 0 {
		s = c
		goto n
	}
	if uint32(e) < 257 {
		goto f
	}
	r = Fn770(m, 0, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+256))) = r
	if r != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if D != 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = c
g:
	s = 0
n:
	b = s
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = e
	b = c
	goto c
l:
	q = Fn2579(m, 272)
	a = m.M
	if q != 0 {
		c = q
		goto m
	}
	C = Fn4493(m)
	a = m.M
	goto g
o:
	Fn2582(m, c)
	a = m.M
	goto g
i:
	l = k + 16
	goto e
k:
	Fn2582(m, b)
	a = m.M
	goto d
j:
	Fn519(m, d+4)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b+260)))
	N = Fn776(m, b, L)
	a = m.M
	n = N
	goto b
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, f, g, C, D, h, e, d, p, q, j, k, r, s, t, u int32
	var v, w, E, b, i, F, l, x, G, H, I, y, z, n, A, J int32
	var K, c, o int32
	_, _, _, _ = G, H, J, K
	B = m.G0
	f = B - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if l4 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if C != 0 {
		goto g
	}
f:
	D = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l3+16, g, 0)
	a = m.M
	o = D
b:
	m.G0 = f + 16
	return o
g:
	h = Fn891(m, l0, l3+16, g, l4, f+12)
	a = m.M
	if h == 0 {
		o = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, h, g|-2147483648, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if p < 1 {
		goto h
	}
	q = p
	j = h + g<<2
i:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	t = q + -1
	if t != 0 {
		q = t
		j = j + 4
		goto i
	}
h:
	Fn2582(m, h+-4)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	w = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if d != 0 {
		goto j
	}
	if i == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if F != 0 {
		c = 0
		goto a
	}
k:
	l = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if l2 == l {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	G = Fn4459(m, l0, x, 16854222, b+16)
	a = m.M
	c = l
a:
	m.G0 = b + 64
	o = c
	goto b
j:
	if i == 0 {
		c = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if I == 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	if l2 == n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	J = Fn4489(m, l0, A, 16794399, b+48)
	a = m.M
	c = n
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	H = Fn4459(m, l0, x, 16854176, b)
	a = m.M
	c = l
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	K = Fn4489(m, l0, A, 16794356, b+32)
	a = m.M
	c = n
	goto a
}
func Fn903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, e, n, o, A, B, p, C, c, g, D, i, E, F int32
	var j, q, h, r, s, f, t, u, G, v, w, H, I, k, x, J int32
	var l, d int32
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = b + 28
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o+85))))
	if A&8 == y {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+28)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if p != 0 {
		goto f
	}
e:
	C = Fn889(m, e, l0, n, 1, 0)
	a = m.M
	d = C
a:
	m.G0 = b + 32
	return d
f:
	c = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, n, -2147483647, 0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if c != 0 {
		goto g
	}
	if g == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if D != 0 {
		d = 0
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = m.G0
	j = F - 16
	m.G0 = j
	q = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	if h == i {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	f = Fn3324(m, 16854222, b)
	a = m.M
	if f == 0 {
		goto c
	}
	Fn4458(m, e, E, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	m.G0 = j + 16
	d = i
	goto a
g:
	if g == 0 {
		d = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if G == 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	k = 16
	x = b + k
	J = m.G0
	l = J - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	Fn4490(m, e, I, 16794399, x)
	a = m.M
	m.G0 = l + k
	d = H
	goto a
}
func Fn993(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, C, l, n, e, f, o, p, q, g, r, s, t, c, u int32
	var D, v, E, w, x, y, F, z, A, h, i, G, B, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) <= uint32(b) {
		k = 0
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch int32(uint32(C)>>3)&15 + -11 {
	case 0:
		c = 1
		goto b
	case 1:
		goto d
	case 2, 3:
		goto e
	default:
	}
	c = 0
b:
	u = l0 + 12
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	v = D + c
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	if uint32(E) < 248 {
		goto f
	}
	y = -1
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = l0 + 16
	A = 1
	h = b + A
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(w))) = x + F<<(uint(A)%32)&14 + 2
	if uint32(d) <= uint32(h) {
		goto c
	}
	i = h
h:
	G = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if G <= -1 {
		goto c
	}
	B = 1
	j = i + B
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	if uint32(d) <= uint32(j) {
		k = B
		goto a
	}
	i = j
	goto h
a:
	return k
d:
	c = 2
	goto b
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	n = l & 63
	if l&64 == 0 {
		g = n
		goto i
	}
	e = 6
	f = b + 2
	o = n
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = int32(int64(p&63<<(uint(e)%32)) | int64(o))
	if p&64 != 0 {
		e = e + 6
		f = f + 1
		o = q
		goto j
	}
	g = q
i:
	r = 1
	s = int32(uint32(g) >> (uint(r) % 32))
	if g&r != 0 {
		goto k
	}
	t = s
l:
	c = t
	goto b
k:
	t = 0 - s
	goto l
f:
	y = v
	goto g
c:
	k = 1
	goto a
}
func Fn1003(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, d, j, f, v, c, R, S, g, h, T, U, w, x, k, e int32
	var y, z, A, B, C, l, D, V, E, W, b, F, G, H, I, n int32
	var o, p, i, X, Y, Z, q, J, aa, K, r, L, N, O, s, P int32
	var t, ab, ac int32
	var Q int64
	_ = ac
	u = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if u != 0 {
		j = u
		goto f
	}
	d = Fn2579(m, 16)
	a = m.M
	if d == 0 {
		goto g
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = d
	j = d
f:
	f = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v < 1073741824 {
		s = f
		P = v
		goto c
	}
	t = f
d:
	return t
g:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = Fn1228(m, ab)
	a = m.M
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
	t = s
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if c != 0 {
		goto i
	}
	b = 19731580
a:
	if b == 0 {
		return 0
	}
	F = l0 + 48
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G < 1 {
		goto j
	}
	H = 16
	I = 0
	n = H
	o = I
	p = G
	i = I
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+o+16))))
	if Y&32 == 0 {
		r = p
		L = i
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	q = *(*int32)(unsafe.Add(a, uint32(Z+n)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		K = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	K = aa
m:
	*(*int32)(unsafe.Add(a, uint32(b+H+i<<2))) = q
	r = K
	L = i + 1
l:
	N = o + 1
	if N < r {
		n = n + 4
		o = N
		p = r
		i = L
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = b
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		t = b
		goto d
	}
	s = b
	P = O
	goto c
i:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(c) {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	g = S + c<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if h == R {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = U + -1
	Fn2386(m, h)
	a = m.M
	k = h
o:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	e = k
p:
	y = c << 2
	if y == 0 {
		goto q
	}
	base.MemoryFill(m, e+16, int32(0), y)
q:
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	D = e + -4
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | V&3
	E = z + 3824
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	b = e
	goto a
e:
	b = 0
	goto a
r:
	x = Fn4493(m)
	a = m.M
	if x != 0 {
		e = x
		goto p
	}
	goto e
b:
	w = Fn4590(m, 19637168, c)
	a = m.M
	if w != 0 {
		k = w
		goto o
	}
	goto e
n:
	if 536870907 < uint32(c) {
		goto r
	}
	goto b
	goto b
}
func Fn1005(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, d, j, f, v, c, R, S, g, h, T, U, w, x, k, e int32
	var y, z, A, B, C, l, D, V, E, W, b, F, G, H, I, n int32
	var o, p, i, X, Y, Z, q, J, aa, K, r, L, N, O, s, P int32
	var t, ab, ac int32
	var Q int64
	_ = ac
	u = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if u != 0 {
		j = u
		goto f
	}
	d = Fn2579(m, 16)
	a = m.M
	if d == 0 {
		goto g
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = d
	j = d
f:
	f = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v < 1073741824 {
		s = f
		P = v
		goto c
	}
	t = f
d:
	return t
g:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = Fn1228(m, ab)
	a = m.M
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
	t = s
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c != 0 {
		goto i
	}
	b = 19731580
a:
	if b == 0 {
		return 0
	}
	F = l0 + 48
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G < 1 {
		goto j
	}
	H = 16
	I = 0
	n = H
	o = I
	p = G
	i = I
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+o+16))))
	if Y&64 == 0 {
		r = p
		L = i
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	q = *(*int32)(unsafe.Add(a, uint32(Z+n)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		K = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	K = aa
m:
	*(*int32)(unsafe.Add(a, uint32(b+H+i<<2))) = q
	r = K
	L = i + 1
l:
	N = o + 1
	if N < r {
		n = n + 4
		o = N
		p = r
		i = L
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = b
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		t = b
		goto d
	}
	s = b
	P = O
	goto c
i:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(c) {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	g = S + c<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if h == R {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = U + -1
	Fn2386(m, h)
	a = m.M
	k = h
o:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	e = k
p:
	y = c << 2
	if y == 0 {
		goto q
	}
	base.MemoryFill(m, e+16, int32(0), y)
q:
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	D = e + -4
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | V&3
	E = z + 3824
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	b = e
	goto a
e:
	b = 0
	goto a
r:
	x = Fn4493(m)
	a = m.M
	if x != 0 {
		e = x
		goto p
	}
	goto e
b:
	w = Fn4590(m, 19637168, c)
	a = m.M
	if w != 0 {
		k = w
		goto o
	}
	goto e
n:
	if 536870907 < uint32(c) {
		goto r
	}
	goto b
	goto b
}
func Fn1007(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, d, j, f, v, c, R, S, g, h, T, U, w, x, k, e int32
	var y, z, A, B, C, l, D, V, E, W, b, F, G, H, I, n int32
	var o, p, i, X, Y, Z, q, J, aa, K, r, L, N, O, s, P int32
	var t, ab, ac int32
	var Q int64
	_ = ac
	u = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if u != 0 {
		j = u
		goto f
	}
	d = Fn2579(m, 16)
	a = m.M
	if d == 0 {
		goto g
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = d
	j = d
f:
	f = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v < 1073741824 {
		s = f
		P = v
		goto c
	}
	t = f
d:
	return t
g:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = Fn1228(m, ab)
	a = m.M
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
	t = s
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if c != 0 {
		goto i
	}
	b = 19731580
a:
	if b == 0 {
		return 0
	}
	F = l0 + 48
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G < 1 {
		goto j
	}
	H = 16
	I = 0
	n = H
	o = I
	p = G
	i = I
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(X+o+16))))
	if -1 < Y {
		r = p
		L = i
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	q = *(*int32)(unsafe.Add(a, uint32(Z+n)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		K = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	K = aa
m:
	*(*int32)(unsafe.Add(a, uint32(b+H+i<<2))) = q
	r = K
	L = i + 1
l:
	N = o + 1
	if N < r {
		n = n + 4
		o = N
		p = r
		i = L
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		t = b
		goto d
	}
	s = b
	P = O
	goto c
i:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(c) {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	g = S + c<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if h == R {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = U + -1
	Fn2386(m, h)
	a = m.M
	k = h
o:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	e = k
p:
	y = c << 2
	if y == 0 {
		goto q
	}
	base.MemoryFill(m, e+16, int32(0), y)
q:
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	D = e + -4
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | V&3
	E = z + 3824
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	b = e
	goto a
e:
	b = 0
	goto a
r:
	x = Fn4493(m)
	a = m.M
	if x != 0 {
		e = x
		goto p
	}
	goto e
b:
	w = Fn4590(m, 19637168, c)
	a = m.M
	if w != 0 {
		k = w
		goto o
	}
	goto e
n:
	if 536870907 < uint32(c) {
		goto r
	}
	goto b
	goto b
}
func Fn1039(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, Y, h, d, Z, aa, i, j, ab, ac, t, u, o, f, v, w int32
	var x, y, z, p, A, ad, B, ae, b, C, k, c, q, D, af, ag int32
	var E, ah, ai, F, G, aj, ak, H, I, J, K, L, N, O, g, P int32
	var Q, al, R, r, S, am, T, U, l, V, W, s, X, e int32
	_ = ai
	n = 0
	Y = m.G0
	h = Y - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto g
	}
	b = 19731580
b:
	if b == 0 {
		e = n
		goto a
	}
	if 1 <= d {
		goto h
	}
	e = b
a:
	m.G0 = h + 16
	return e
g:
	if !(-1 < d) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(d) {
		goto i
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	i = aa + d<<3
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	if j == Z {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17]))) = ac + -1
	Fn2386(m, j)
	a = m.M
	o = j
j:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	f = o
k:
	v = d << 2
	if v == 0 {
		goto l
	}
	base.MemoryFill(m, f+16, int32(0), v)
l:
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	p = f + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	A = f + -4
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | ad&3
	B = w + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	b = f
	goto b
d:
	b = 0
	goto b
m:
	u = Fn4493(m)
	a = m.M
	if u != 0 {
		f = u
		goto k
	}
	goto d
c:
	t = Fn4590(m, 19637168, d)
	a = m.M
	if t != 0 {
		o = t
		goto j
	}
	goto d
i:
	if 536870907 < uint32(d) {
		goto m
	}
	goto c
h:
	C = d
	k = 16
n:
	c = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 19646544 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		s = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	s = c
e:
	*(*int32)(unsafe.Add(a, uint32(b+k))) = s
	X = C + -1
	if X != 0 {
		C = X
		k = k + 4
		goto n
	}
	e = b
	goto a
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if af&16 != 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	E = 0
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = Fn4454(m, ah, 17022990, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		e = E
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		e = E
		goto a
	}
q:
	Fn2323(m, b)
	a = m.M
	e = 0
	goto a
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 != 0 {
		goto r
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	l = 0
f:
	if l != 0 {
		s = l
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		e = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		e = n
		goto a
	}
	goto q
r:
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I&64 != 0 {
		O = 127
		goto s
	}
	J = 2
	K = int32(uint32(I)>>(uint(J)%32)) & 7
	if K == J {
		goto t
	}
	L = 1114111
u:
	if K == 1 {
		goto v
	}
	N = L
w:
	O = N
s:
	g = Fn3297(m, H, O)
	a = m.M
	if g != 0 {
		goto x
	}
	l = 0
	goto f
t:
	L = 65535
	goto u
v:
	N = 255
	goto w
x:
	P = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if P&32 == 0 {
		goto y
	}
	if P&64 != 0 {
		goto z
	}
	Q = 28
A:
	R = g + Q
B:
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if r&32 == 0 {
		goto C
	}
	if r&64 != 0 {
		goto D
	}
	S = 28
E:
	T = c + S
F:
	U = int32(uint32(r)>>2) & 7 * H
	if U == 0 {
		goto G
	}
	base.MemoryCopy(m, R, T, U)
G:
	l = g
	goto f
y:
	al = *(*int32)(unsafe.Add(a, uint32(g+28)))
	R = al
	goto B
z:
	Q = 20
	goto A
C:
	am = *(*int32)(unsafe.Add(a, uint32(c+28)))
	T = am
	goto F
D:
	S = 20
	goto E
}
func Fn1060(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, d, o, g, B, C, e, f, D, E, p, q, h, r, i int32
	var s, t, u, v, F, c, w, G, H, x, I, J, y, j, k, l int32
	var n, z, K, L float64
	_, _, _ = C, E, J
	A = m.G0
	b = A - 16
	m.G0 = b
	n = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	z = float64(1)
	if base.F64_ne(base.F64_copysign(z, n), z) != 0 {
		goto a
	}
	d = 0
	K = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	o = Fn5795(m, K, 114, d, d, d)
	a = m.M
	if o == d {
		goto d
	}
	g = 17038680
	i = o
	s = d
	t = g
	u = g
	v = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	F = m.G0
	c = F - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	w = c + 12
	Fn3245(m, w)
	a = m.M
	G = Fn3325(m, w, 16832298, b)
	a = m.M
	if -1 < G {
		goto f
	}
	Fn3249(m, c+12)
	a = m.M
	x = 0
g:
	m.G0 = c + 48
	j = i
	k = s
	l = x
b:
	Fn2582(m, j)
	a = m.M
	Fn2582(m, k)
	a = m.M
	m.G0 = b + 16
	return l
h:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn1228(m, I)
	a = m.M
	y = 0
	j = y
	k = f
	l = y
	goto b
i:
	L = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	h = 0
	r = Fn5795(m, L, 114, h, 1, h)
	a = m.M
	if r == h {
		goto h
	}
	i = r
	s = f
	t = f
	u = 17021886
	v = 17021884
	goto e
c:
	q = 0
	j = q
	k = q
	l = p
	goto b
a:
	e = 0
	f = Fn5795(m, n, 114, e, e, e)
	a = m.M
	if f != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = Fn1228(m, D)
	a = m.M
	p = e
	goto c
d:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Fn1228(m, B)
	a = m.M
	p = 0
	goto c
f:
	H = Fn3264(m, c+12)
	a = m.M
	x = H
	goto g
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, t, h, u, ao, c, C, n, ap, aq, D, v, E, F, G, H int32
	var ar, I, as, w, at, au, J, av, K, aw, ax, ay, az, i, d, aA int32
	var aB, o, p, aC, aD, L, N, x, j, O, P, q, Q, R, r, aE int32
	var aF, y, S, T, U, V, W, X, z, Y, aG, Z, aH, aa, e, A int32
	var aI, ab, aJ, ac, ad, k, ae, af, aK, b, aL, s, aM, aN, aO, aP int32
	var aQ, ag, aR, ah, aS, aT, ai, aU, aV, aj, aW, aX, f, g, ak, al int32
	var am, an, l int32
	_, _, _, _ = aq, az, aQ, aU
	B = 0
	t = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	u = l2 & 2147483647
	ao = m.G0
	c = ao - 48
	m.G0 = c
	if u != 0 {
		goto m
	}
	C = -1
	n = Fn2339(m, l0)
	a = m.M
	if n == 0 {
		i = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = Fn4454(m, ap, 16788749, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		i = C
		goto a
	}
	v = -1
	E = D + v
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		i = v
		goto a
	}
	Fn2323(m, n)
	a = m.M
	i = v
a:
	m.G0 = c + 48
	if i != 0 {
		l = B
		goto b
	}
	d = u + -1
	if d != 0 {
		goto n
	}
	e = 19731580
e:
	if e == 0 {
		l = B
		goto b
	}
	A = 0
	if l3 == A {
		k = A
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if aI < 1 {
		k = A
		goto c
	}
	ab = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ac = Fn1945(m, l3+16, ab, l1+u<<2, ab, aJ)
	a = m.M
	if ac != 0 {
		k = ac
		goto c
	}
	ad = 0
	f = ad
	g = ad
d:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	if g == 0 {
		l = f
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		l = f
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		l = f
		goto b
	}
	Fn2323(m, g)
	a = m.M
	l = f
b:
	m.G0 = t
	return l
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G == H {
		goto g
	}
	ar = Fn2866(m, G, H)
	a = m.M
	if ar != 0 {
		goto g
	}
	I = 0
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if w == I {
		J = I
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(w+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+84)))
	J = au << 3 >> 31 & w
o:
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = 12
	aw = *(*int32)(unsafe.Add(a, uint32(av+K)))
	ax = *(*int32)(unsafe.Add(a, uint32(F+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+K)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	az = Fn4454(m, as, 16798936, c+32)
	a = m.M
	i = -1
	goto a
g:
	i = 0
	goto a
n:
	if -1 < d {
		goto p
	}
	Fn4503(m, 16937735, 40)
	a = m.M
h:
	aa = 0
q:
	e = aa
	goto e
i:
	O = 0
	P = d
	q = O
	Q = O
r:
	R = 1
	r = *(*int32)(unsafe.Add(a, uint32(l1+4+q)))
	if Q&R != 0 {
		y = R
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+85))))
	y = int32(uint32(aF&64) >> 6)
s:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
t:
	*(*int32)(unsafe.Add(a, uint32(j+q+16))) = r
	T = P + -1
	if T != 0 {
		P = T
		q = q + 4
		Q = y
		goto r
	}
	if y == 0 {
		aa = j
		goto q
	}
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	z = j + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	Y = j + -4
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aG&3
	Z = U + 3824
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	e = j
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	j = x
	goto i
p:
	if 20 < uint32(d) {
		goto u
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	o = aB + d<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if p == aA {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17]))) = aD + -1
	Fn2386(m, p)
	a = m.M
	x = p
	goto j
v:
	N = Fn4493(m)
	a = m.M
	if N != 0 {
		j = N
		goto i
	}
	goto h
k:
	L = Fn4590(m, 19637168, d)
	a = m.M
	if L != 0 {
		x = L
		goto j
	}
	goto h
u:
	if 536870907 < uint32(d) {
		goto v
	}
	goto k
c:
	ae = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(ae) <= uint32(t) {
		goto l
	}
	if uint32(t) < uint32(ae+-16384) {
		goto l
	}
	af = 16796784
	aK = m.G0
	b = aK - 112
	m.G0 = b
	aL = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if uint32(b) < uint32(aL) {
		goto w
	}
	s = h + 44
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if aM != 0 {
		ah = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	aO = base.I32_div_s(aN-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	aQ = Fn4459(m, h, aP, 16832682, b+16)
	a = m.M
	ag = -1
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aR + ag
	ah = ag
x:
	m.G0 = b + 112
	if ah != 0 {
		f = 0
		g = k
		goto d
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aj = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if aj != 0 {
		goto y
	}
	f = 0
	g = k
	goto d
w:
	aS = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	aT = base.I32_div_s(aS-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	ai = b + 32
	aU = Fn9512(m, ai, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, aW, e, k)
	a = m.M
	f = aX
	g = k
	goto d
}
func Fn1128(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, k, l, n, d, o, p, q, e, r, s int32
	var t, f, u, v int32
	g = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	j = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	n = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	q = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = s
			if s != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	t = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, aj, p, j, q, r, z, A, B, s, C, ak, D, t, u, e int32
	var E, al, am, F, an, ao, ap, aq, ar, G, H, I, J, v, K, as int32
	var L, at, au, h, N, O, P, av, Q, w, R, aw, k, f, S, T int32
	var ax, b, ay, l, az, aA, aB, aC, aD, U, aE, V, aF, aG, W, aH int32
	var d, aI, X, Y, aJ, i, x, Z, aa, ab, aK, ac, y, ad, aL, aM int32
	var ae, af, aN, ag, aO, ah, n, g, ai, o int32
	_, _ = aD, aH
	c = m.G0
	if l0 == 19619644 {
		m.G0 = c
		return 0
	}
	aj = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	if p == j {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto n
	}
	r = p
o:
	if r != j {
		goto p
	}
	u = 1
i:
	if u != 0 {
		goto h
	}
	e = Fn1785(m, l0)
	a = m.M
	if e != 0 {
		goto q
	}
	m.G0 = c
	return -1
b:
	m.G0 = c
	return o
h:
	P = l0 + 40
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if Q < 1 {
		o = aj
		goto b
	}
	w = 16
	R = Q
r:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	k = *(*int32)(unsafe.Add(a, uint32(aw+w)))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(f+788)))
	if uint32(S) <= uint32(c) {
		goto d
	}
	if uint32(c) < uint32(S+-16384) {
		goto d
	}
	T = 16821938
	ax = m.G0
	b = ax - 112
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if uint32(b) < uint32(ay) {
		goto s
	}
	l = f + 44
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if az != 0 {
		V = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	aA = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	aB = base.I32_div_s(aA-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[18]))
	aD = Fn4459(m, f, aC, 16832682, b+16)
	a = m.M
	U = -1
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aE + U
	V = U
t:
	m.G0 = b + 112
	if V == 0 {
		goto d
	}
	m.G0 = c
	return -1
e:
	u = t
	goto i
n:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if B < 1 {
		t = A
		goto e
	}
	s = q + 16
	C = B
u:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak == j {
		goto v
	}
	D = C + -1
	if D == 0 {
		t = A
		goto e
	}
	s = s + 4
	C = D
	goto u
w:
	t = base.B2i32(j == 19638760)
	goto e
p:
	z = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if z != 0 {
		r = z
		goto o
	}
	goto w
v:
	u = 1
	goto i
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if E == 19634640 {
		goto x
	}
	al = Fn2866(m, E, 19634640)
	a = m.M
	if al == 0 {
		goto y
	}
x:
	am = Fn2691(m, l1, e)
	a = m.M
	h = am
j:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		o = h
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		o = h
		goto b
	}
	Fn2323(m, e)
	a = m.M
	m.G0 = c
	return h
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F == 19635216 {
		goto z
	}
	an = Fn2866(m, F, 19635216)
	a = m.M
	if an == 0 {
		goto k
	}
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao != 1 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ap != 19635216 {
		goto f
	}
	aq = Fn4594(m, l1)
	a = m.M
	if aq != 0 {
		goto f
	}
	ar = Fn4594(m, e)
	a = m.M
	if ar == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	v = l1 + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	K = l1 + -4
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | as&3
	L = G + 3824
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = v
f:
	au = Fn2691(m, l1, e)
	a = m.M
	h = au
	goto j
k:
	Fn4503(m, 16937459, 3121)
	a = m.M
	h = -1
	goto j
A:
	m.G0 = c
	return 0
d:
	d = m.G0
	if k != 19619644 {
		goto B
	}
	m.G0 = d
	g = 0
a:
	if g <= -1 {
		o = -1
		goto b
	}
	ai = R + -1
	if ai != 0 {
		w = w + 4
		R = ai
		goto r
	}
	goto A
s:
	aF = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	aG = base.I32_div_s(aF-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	W = b + 32
	aH = Fn9512(m, W, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aI = 0
	X = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	if X == Y {
		goto l
	}
	aJ = Fn2866(m, X, Y)
	a = m.M
	if aJ != 0 {
		goto l
	}
	i = Fn1809(m, k)
	a = m.M
	if i != 0 {
		goto C
	}
	m.G0 = d
	g = -1
	goto a
c:
	m.G0 = d
	g = n
	goto a
l:
	ab = k + 40
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	if ac < 1 {
		n = aI
		goto c
	}
	y = 16
	ad = ac
D:
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+y)))
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+788)))
	if uint32(af) <= uint32(d) {
		goto g
	}
	if uint32(d) < uint32(af+-16384) {
		goto g
	}
	aN = Fn4010(m, ae, 16821938)
	a = m.M
	if aN == 0 {
		goto g
	}
	m.G0 = d
	g = -1
	goto a
C:
	x = Fn2690(m, l1, i)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		n = x
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		n = x
		goto c
	}
	Fn2323(m, i)
	a = m.M
	m.G0 = d
	g = x
	goto a
m:
	m.G0 = d
	g = 0
	goto a
g:
	ag = -1
	aO = Fn1193(m, aM, l1)
	a = m.M
	if aO <= ag {
		n = ag
		goto c
	}
	ah = ad + -1
	if ah != 0 {
		y = y + 4
		ad = ah
		goto D
	}
	goto m
	goto m
}
func Fn1247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, d, r, s, t, h, i, e, j, u, k, v, w, f, l int32
	var n, g, o, p, x, y, c int32
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	d = 19619644
	if l1 == d {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&32 == 0 {
		goto d
	}
e:
	t = Fn1938(m, l1, b+4, b+12, b+8, 0)
	a = m.M
	if t == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		k = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = u
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = Fn2355(m, l0, v, k)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	if -1 < w {
		goto e
	}
	c = 0
a:
	m.G0 = b + 16
	return c
d:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, y, 16779297)
	a = m.M
	c = x
	goto a
}
func Fn1268(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, g, p, q, I, J, K, L, r, s, t, u, N, O, P int32
	var h, d, k, v, w, x, y, i, c, o, z, A, Q, R, j, e int32
	var S, B, C, D, T, U, f, E, V, W, l, F, G, n int32
	H = m.G0
	b = H - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if g == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	e = g
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(S+12)))
	C = Fn9547(m, B, 46)
	a = m.M
	if C != 0 {
		goto i
	}
	D = B
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	U = m.G0
	f = U - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	E = f + 12
	Fn3245(m, E)
	a = m.M
	V = Fn3325(m, E, 17017192, b)
	a = m.M
	if -1 < V {
		goto k
	}
	Fn3249(m, f+12)
	a = m.M
	l = 0
l:
	m.G0 = f + 48
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		n = l
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		n = l
		goto b
	}
	Fn2323(m, e)
	a = m.M
	n = l
b:
	m.G0 = b + 16
	return n
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if I != 2 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(q+20)))
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&2 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if r != 0 {
		goto m
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if u == s {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if N != 0 {
		i = s
		goto a
	}
n:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, t, P, 16896653)
	a = m.M
	c = O
f:
	if c == 0 {
		goto o
	}
	o = Fn2334(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		j = o
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		j = o
		goto c
	}
	Fn2323(m, c)
	a = m.M
	j = o
c:
	if j != 0 {
		e = j
		goto d
	}
o:
	n = 0
	goto b
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	R = Fn2334(m, Q)
	a = m.M
	j = R
	goto c
a:
	c = i
	goto f
m:
	h = 0
	d = Fn1692(m, h)
	a = m.M
	if d == h {
		i = h
		goto a
	}
	k = Fn1709(m, d, r)
	a = m.M
	if k != 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		i = h
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		i = h
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = 0
	goto f
p:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	i = d
	goto a
i:
	D = C + 1
	goto j
k:
	W = Fn3264(m, f+12)
	a = m.M
	l = W
	goto l
}
func Fn1270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+44)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1285(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, g, k, h, l, i, n, o, z, c, p, A, B, q, r int32
	var C, d, s, D, E, t, u, v, F, e, w, G, H, x, j, I int32
	var J, K, L, N, f int32
	y = m.G0
	b = y - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if g == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if k != 0 {
		goto d
	}
	h = 19619644
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if l != 0 {
		goto f
	}
	i = 19619644
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	o = b + 32
	z = m.G0
	c = z - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	p = c + 12
	Fn3245(m, p)
	a = m.M
	A = Fn3325(m, p, 16961658, o)
	a = m.M
	if -1 < A {
		goto i
	}
	Fn3249(m, c+12)
	a = m.M
	q = 0
j:
	m.G0 = c + 48
	f = q
a:
	m.G0 = b + 48
	return f
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	F = m.G0
	e = F - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	w = e + 12
	Fn3245(m, w)
	a = m.M
	G = Fn3325(m, w, 16956961, b)
	a = m.M
	if -1 < G {
		goto k
	}
	Fn3249(m, e+12)
	a = m.M
	x = 0
l:
	m.G0 = e + 48
	f = x
	goto a
d:
	h = k
	goto e
f:
	i = l
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	r = b + 16
	C = m.G0
	d = C - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	s = d + 12
	Fn3245(m, s)
	a = m.M
	D = Fn3325(m, s, 16962304, r)
	a = m.M
	if -1 < D {
		goto m
	}
	Fn3249(m, d+12)
	a = m.M
	t = 0
n:
	m.G0 = d + 48
	f = t
	goto a
i:
	B = Fn3264(m, c+12)
	a = m.M
	q = B
	goto j
m:
	E = Fn3264(m, d+12)
	a = m.M
	t = E
	goto n
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = *(*int32)(unsafe.Add(a, uint32(j+8)))
	switch I {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	N = Fn2333(m, j)
	a = m.M
	f = N
	goto a
k:
	H = Fn3264(m, e+12)
	a = m.M
	x = H
	goto l
p:
	K = *(*int32)(unsafe.Add(a, uint32(j+16)))
	L = Fn2333(m, K)
	a = m.M
	f = L
	goto a
o:
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	f = J
	goto a
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+52)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1352(m *base.Module, l0 int32) {
	a := m.M
	var N, d, O, P, r, Q, R, S, s, h, i, n, t, T, o, u int32
	var v, U, V, w, e, W, X, Y, Z, aa, c, x, ab, f, j, y int32
	var z, ac, ad, ae, p, A, B, g, af, C, ag, ah, ai, k, D, aj int32
	var E, ak, F, al, G, q, H, I, b, am, an, J, l, K, L int32
	N = m.G0
	d = N - 32
	m.G0 = d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if O == 5 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if P != 19602000 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if r == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if Q != 0 {
		goto d
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	s = S + 88
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	i = Fn903(m, r, l0)
	a = m.M
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	n = 16
	t = d + n
	T = m.G0
	o = T - n
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	Fn4472(m, 16960101, t, 0)
	a = m.M
	m.G0 = o + n
	b = h
a:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	J = an + 88
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	if l == am {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
b:
	m.G0 = d + 32
	return
d:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	w = V + 88
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	W = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W&-2+24))))
	if X&128 == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if Y != 0 {
		goto e
	}
	Z = 0
	aa = m.G0
	c = aa - 48
	m.G0 = c
	x = 1
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	f = Fn3715(m, ab, 19705864, x)
	a = m.M
	if f == Z {
		g = x
		goto c
	}
	j = Fn903(m, f, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	if j != 0 {
		goto i
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[21]))
	ae = Fn4474(m, ad)
	a = m.M
	g = base.B2i32(ae == ac)
c:
	af = Fn4469(m)
	a = m.M
	if af == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	Fn4471(m, 16961385, c+32)
	a = m.M
j:
	if g == 0 {
		goto g
	}
	C = 16
	ag = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[21]))
	ai = Fn3713(m, l0, ah, c, 16925912, c+C)
	a = m.M
	if -1 < ai {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	Fn4471(m, 16961385, c)
	a = m.M
g:
	m.G0 = c + 48
	b = e
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		b = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		b = h
		goto a
	}
	Fn2323(m, i)
	a = m.M
	b = h
	goto a
e:
	k = Fn1353(m, l0, l0)
	a = m.M
	if k != 0 {
		goto k
	}
	D = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if E == D {
		F = D
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ak
l:
	if F == 0 {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	al = m.G0
	G = 16
	q = al - G
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	Fn4472(m, 16960149, d, 0)
	a = m.M
	m.G0 = q + G
	b = e
	goto a
i:
	p = 0
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		g = p
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		g = p
		goto c
	}
	Fn2323(m, j)
	a = m.M
	g = p
	goto c
k:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		b = e
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		b = e
		goto a
	}
	Fn2323(m, k)
	a = m.M
	b = e
	goto a
}
func Fn1372(m *base.Module, l0 int32) {
	a := m.M
	var D, g, b, E, h, i, j, k, F, l, G, n, H, I, o, c int32
	var p, q, r, d, s, t, J, e, u, K, L, v, w, f, x, N int32
	var y, O, z, P, Q, A, R, S, B, C int32
	D = Fn2331(m, l0)
	a = m.M
	if D != 0 {
		goto a
	}
	g = -4
	b = l0 + g
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	h = E & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F&3 | h
	l = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	n = G + 3824
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + -1
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I & 1
	o = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	r = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J & -2
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if 79 < uint32(u) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = l0
	return
a:
	return
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(L+84)))
	w = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
		goto e
	}
	x = -4
	N = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	y = N & x
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	O = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	z = f + 4
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P&3 | y
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	A = Q + 3824
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R + -1
e:
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	B = S + 3752
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
f:
	Fn2592(m, l0+(v<<17>>31-base.B2i32(v&24 != 0))<<3)
	a = m.M
	goto a
	goto a
}
func Fn1481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, j, g, s, k, t, l, u, e, h, v, w, f, x, y, n int32
	var c, b, i, o, p, d int32
	var q float64
	if l0 != 19603868 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r != 19603868 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		d = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	return l1
a:
	return d
b:
	q = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(q, float64(-1)) != 0 {
		goto d
	}
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if k == g {
		l = g
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = t
e:
	if l != 0 {
		d = g
		goto a
	}
d:
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if h == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = w + -1
	c = h
c:
	Fn2386(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = q
	b = c
g:
	if l0 != 19603868 {
		goto h
	}
	return b
f:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		y = Fn1228(m, x)
		a = m.M
		b = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19603868
	n = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < n {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = n + 1
	c = f
	goto c
h:
	if b == 0 {
		return b
	}
	i = Fn903(m, l0, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		d = i
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		d = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = i
	goto a
}
func Fn1522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, G, k, H, q, I, l, r, n, s, J, c, K, o, t, u int32
	var d, e, L, v, w, N, f, g, O, P, x, b, y, z, A, B int32
	var C, p, D, Q, E, R, h, S, i, F, T int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	k = G & -2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k+24))))
	if H&1 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if q < 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k+76)))
	l = I + 16
	r = q
	n = j + 40
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s&16 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	c = J & -2
	if c == 0 {
		goto b
	}
	if s&64 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if K != 19576648 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if o == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if t < 1073741824 {
		d = t
		e = o
		goto e
	}
a:
	T = Fn1504(m, l0)
	a = m.M
	return T
c:
	w = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if w != 0 {
		i = w
		goto f
	}
	N = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == N {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = P + -1
	Fn2386(m, g)
	a = m.M
	b = g
i:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	D = b + -4
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | Q&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = y
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = y
	E = z + 3824
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	h = b
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(S+20))) = h
	if h != 0 {
		i = h
		goto f
	}
	return 0
b:
	v = r + -1
	if v != 0 {
		l = l + 1
		r = v
		n = n + 4
		goto g
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = d + 1
	if 1073741822 < d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if d != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	L = Fn1504(m, l0)
	a = m.M
	return L
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	d = u
	e = c
	goto e
f:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
k:
	return i
h:
	x = Fn4588(m, 19611248)
	a = m.M
	if x != 0 {
		b = x
		goto i
	}
	Fn1928(m, 19614452)
	a = m.M
	h = 0
	goto j
}
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, b, s, T, U, c, V, f, t, u, i, n, W, d, o, X int32
	var Y, Z, v, w, g, aa, x, y, ab, z, ac, A, B, ad, C, D int32
	var E, ae, h, F, G, H, j, k, p, I, af, ag, J, q, ah, ai int32
	var K, aj, L, ak, N, al, O, l, P, Q, r, am, R, e int32
	_, _ = ad, ag
	S = m.G0
	b = S - 16
	m.G0 = b
	s = -3
	if uint32(s) < uint32(l2+s) {
		goto i
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, U, 16804792)
	a = m.M
	e = T
a:
	m.G0 = b + 16
	return e
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 2 {
		f = 19619644
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = V
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	u = Fn1534(m, t, c, 1, b+12)
	a = m.M
	if u == -2 {
		goto b
	}
	if -1 < u {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if i == 0 {
		goto l
	}
	n = b + 12
	W = m.G0
	d = W - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if o == 19614240 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if X&536870912 != 0 {
		goto c
	}
	Y = Fn2866(m, o, 19614240)
	a = m.M
	if Y != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
g:
	m.G0 = d + 16
	if p < 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != 0 {
		e = I
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	af = *(*int32)(unsafe.Add(a, _consts[29]))
	ag = Fn4454(m, af, 16928826, b)
	a = m.M
b:
	q = 0
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if K == q {
		L = q
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aj
m:
	ak = Fn4470(m, L, ah)
	a = m.M
	if ak == 0 {
		e = q
		goto a
	}
	N = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	O = al + 88
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if l == N {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	r = 0
	am = Fn1533(m, l0, c, f)
	a = m.M
	if am < r {
		e = r
		goto a
	}
	if f == 0 {
		e = r
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
n:
	e = f
	goto a
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J != 0 {
		e = J
		goto a
	}
	goto b
c:
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Z != 19646544 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if v != -1 {
		E = v
		goto h
	}
o:
	w = Fn2347(m, c)
	a = m.M
	if w != -1 {
		E = w
		goto h
	}
	g = Fn4477(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(g+4)))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if aa == x {
		goto p
	}
	Fn4456(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
	goto g
h:
	ae = Fn1934(m, i, c, E, d+12)
	a = m.M
	if ae != -3 {
		goto q
	}
	j = 0
	k = -1
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	p = k
	goto g
p:
	y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if y != 19614240 {
		goto r
	}
	A = 17017318
	B = x
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	ad = Fn4454(m, B, A, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
	goto e
r:
	ab = Fn2866(m, y, 19614240)
	a = m.M
	if ab != 0 {
		goto t
	}
	z = 17017359
u:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	A = z
	B = ac
	goto s
t:
	z = 17017318
	goto u
q:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		F = 0
		j = F
		k = F
		goto f
	}
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		j = h
		k = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	j = h
	k = G
	goto f
}
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, e, b, T, f, U, q, r, d, V, s, t, W, u, X, v int32
	var w, Y, x, k, y, z, Z, g, A, aa, ab, B, ac, C, ad, D int32
	var ae, E, i, F, G, af, ag, l, H, I, n, J, K, L, N, o int32
	var p, ah, ai, aj, O, P, ak, h, Q, R, j, c int32
	_, _ = Y, ag
	S = m.G0
	e = S - 16
	m.G0 = e
	b = Fn2060(m, l0, 0)
	a = m.M
	if b != 0 {
		goto g
	}
	c = -1
a:
	m.G0 = e + 16
	return c
g:
	if l2 != 0 {
		goto h
	}
	T = m.G0
	f = T - 16
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if U != 19646544 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if q != -1 {
		z = q
		goto e
	}
i:
	r = Fn2347(m, l1)
	a = m.M
	if r != -1 {
		z = r
		goto e
	}
	d = Fn4477(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if V == s {
		goto j
	}
	Fn4456(m, d)
	a = m.M
	g = -1
b:
	m.G0 = f + 16
	if -1 < g {
		goto k
	}
	A = 0
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if B == A {
		C = A
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = ac
l:
	ad = Fn4470(m, C, aa)
	a = m.M
	if ad == 0 {
		goto m
	}
	D = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	E = ae + 88
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if i == D {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	ag = Fn4454(m, af, 17029662, e)
	a = m.M
	l = -1
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		c = l
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I == 0 {
		j = l
		goto c
	}
	c = l
	goto a
c:
	Fn2323(m, b)
	a = m.M
	c = j
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if ah&32 != 0 {
		goto n
	}
	if p == 19614240 {
		goto o
	}
	ai = Fn2866(m, p, 19614240)
	a = m.M
	if ai == 0 {
		goto p
	}
o:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aj, 16789825)
	a = m.M
	h = -1
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		c = h
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		c = h
		goto a
	}
	j = h
	goto c
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L <= 1073741823 {
		goto q
	}
	c = 0
	goto a
e:
	Z = Fn1970(m, b, l1, z)
	a = m.M
	g = Z
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if t != 19614240 {
		goto r
	}
	v = 17017318
	w = s
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	Y = Fn4454(m, w, v, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		g = -1
		goto b
	}
	k = -1
	y = x + k
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		g = k
		goto b
	}
	Fn2323(m, d)
	a = m.M
	g = k
	goto b
r:
	W = Fn2866(m, t, 19614240)
	a = m.M
	if W != 0 {
		goto t
	}
	u = 17017359
u:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	v = u
	w = X
	goto s
t:
	u = 17017318
	goto u
m:
	n = -1
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = n
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		j = n
		goto c
	}
	c = n
	goto a
q:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	o = 0
	if N == o {
		j = o
		goto c
	}
	c = o
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 1
v:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
w:
	ak = Fn1946(m, b, l1, l2)
	a = m.M
	h = ak
	goto f
p:
	Fn4503(m, 16937485, 2799)
	a = m.M
	h = -1
	goto f
}
func Fn1681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, K, t, u, v, L, b, N, l, O, P, Q, R, S, w int32
	var T, x, U, V, y, W, X, j, z, g, o, Y, A, B, Z, aa int32
	var p, q, k, ab, d, C, D, ac, r, E, F, h, c, ad, e, G int32
	var H, ae, s, I, J, i int32
	_, _ = S, W
	f = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	K = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if K == 19608144 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 1073741823 {
		goto i
	}
	m.G0 = f
	return l1
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(u) <= uint32(f) {
		j = n
		goto d
	}
	if uint32(f) < uint32(u+-16384) {
		j = n
		goto d
	}
	v = 16786040
	L = m.G0
	b = L - 112
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(b) < uint32(N) {
		goto j
	}
	l = l0 + 44
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O != 0 {
		x = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	Q = base.I32_div_s(P-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	S = Fn4459(m, l0, R, 16832682, b+16)
	a = m.M
	w = -1
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T + w
	x = w
k:
	m.G0 = b + 112
	if x != 0 {
		i = 0
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	j = X
d:
	z = 0
	g = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(j+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if Y == 19608144 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A <= 1073741823 {
		goto m
	}
	m.G0 = g
	c = l1
c:
	if c == 0 {
		i = z
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	e = Fn4048(m, l0, c, ad)
	a = m.M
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
	if e == 0 {
		i = z
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ae == 19608144 {
		goto n
	}
	m.G0 = f
	return e
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	m.G0 = f
	return l1
a:
	m.G0 = f
	return i
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	V = base.I32_div_s(U-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	y = b + 32
	W = Fn9512(m, y, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(B) <= uint32(g) {
		p = o
		goto f
	}
	if uint32(g) < uint32(B+-16384) {
		p = o
		goto f
	}
	Z = Fn4010(m, l0, 16786040)
	a = m.M
	if Z != 0 {
		h = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j+12)))
	p = aa
f:
	q = 0
	k = Fn1681(m, l0, l1, p)
	a = m.M
	if k == q {
		h = q
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j+16)))
	d = Fn4048(m, l0, k, ab)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	if d == 0 {
		h = q
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac == 19608144 {
		goto o
	}
	m.G0 = g
	c = d
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
	m.G0 = g
	c = l1
	goto c
b:
	m.G0 = g
	c = h
	goto c
o:
	r = Fn1678(m, l0, d, 0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		h = r
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		h = r
		goto b
	}
	Fn2323(m, d)
	a = m.M
	h = r
	goto b
n:
	s = Fn1678(m, l0, e, 0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		i = s
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		i = s
		goto a
	}
	Fn2323(m, e)
	a = m.M
	i = s
	goto a
}
func Fn1692(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, D, i, d, E, F, G, j, e, f, H, I, k, l, g, n int32
	var o, J, K, p, q, c, r, L, b, s, t, u, N, O, v, w int32
	var x, y, z, h, A, P, B, Q int32
	_, _ = C, G
	if !(-1 < l0) {
		C = 0
		D = m.G0
		i = 16
		d = D - i
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16937432
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 265
		E = *(*int32)(unsafe.Add(a, _consts[1]))
		F = *(*int32)(unsafe.Add(a, _consts[9]))
		G = Fn4459(m, E, F, 16855515, d)
		a = m.M
		m.G0 = d + i
		return 0
	}
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if f == j {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = I + -1
	Fn2386(m, f)
	a = m.M
	b = f
e:
	if l0 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
g:
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	A = b + -4
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | P&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	B = w + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	return b
a:
	return v
d:
	k = 19608672
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[32]))
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	if g&4 == l {
		q = n
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[34]))
	J = *(*int32)(unsafe.Add(a, uint32(o+16)))
	K = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = J + K
	q = n + p<<2 + (p+3)&-4 + 4
h:
	c = Fn4589(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = r + 1
i:
	Fn2386(m, c)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if L&4 == 0 {
		goto b
	}
	Fn2054(m, c, k)
	a = m.M
b:
	if c == 0 {
		v = j
		goto a
	}
	b = c
	goto e
f:
	s = Fn2580(m, l0, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	if s != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = Fn1228(m, N)
	a = m.M
	v = O
	goto a
}
func Fn1731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, g, Y, Z, u, v, k, w, x, aa, ab, y, z, c, A int32
	var ac, d, ad, B, C, D, E, l, F, ae, G, af, H, h, i, ag int32
	var ah, I, b, J, K, L, ai, N, O, P, Q, R, n, S, aj, T int32
	var ak, e, al, o, U, p, q, j, V, r, W, X, s int32
	if l1 != 0 {
		goto g
	}
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if g == t {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = Z + -1
	Fn2386(m, g)
	a = m.M
	d = g
i:
	ad = 0
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = d + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	F = d + -4
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ae&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ad
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	G = B + 3824
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	return d
a:
	return s
g:
	if -1 < l1 {
		goto j
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	e = 0
b:
	if e != 0 {
		goto k
	}
	return 0
h:
	u = 19608672
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	if k&4 == v {
		z = w
		goto l
	}
	x = *(*int32)(unsafe.Add(a, _consts[34]))
	aa = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = aa + ab
	z = w + y<<2 + (y+3)&-4 + 4
l:
	c = Fn4589(m, z, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != v))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = u
	A = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < A {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = A + 1
m:
	Fn2386(m, c)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if ac&4 == 0 {
		goto c
	}
	Fn2054(m, c, u)
	a = m.M
c:
	if c == 0 {
		s = t
		goto a
	}
	d = c
	goto i
k:
	if l1 < 1 {
		s = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+12)))
	o = l0
	U = l1
	p = al
n:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if q&1 == 0 {
		r = q
		goto d
	}
	j = q & -2
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		r = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	r = j
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	W = 4
	X = U + -1
	if X != 0 {
		o = o + W
		U = X
		p = p + W
		goto n
	}
	s = e
	goto a
j:
	H = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if i == H {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36]))) = ah + -1
	Fn2386(m, i)
	a = m.M
	b = i
p:
	if l1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
r:
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = b + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = n
	S = b + -4
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | aj&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	T = O + 3824
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	e = b
	goto b
e:
	e = N
	goto b
o:
	I = Fn4588(m, 19608672)
	a = m.M
	if I == 0 {
		N = H
		goto e
	}
	b = I
	goto p
q:
	J = Fn2580(m, l1, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = J
	if J != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	ai = Fn4493(m)
	a = m.M
	N = ai
	goto e
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, u, v, w, x, b, k, y, z, A, B, C, c, e, D, E int32
	var l, F, f, n, g, o, h, p, q, i, d, r, s, t, G int32
	_ = C
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19608672 {
		goto g
	}
	if l2 == 0 {
		goto a
	}
	u = 156
	v = *(*int32)(unsafe.Add(a, uint32(j+u)))
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	if v == w {
		goto d
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(e) < 2 {
		l = e
		goto e
	}
	D = Fn4626(m, 16785353, e, 0, 1)
	a = m.M
	if D != 0 {
		goto h
	}
	return -1
d:
	x = m.G0
	b = x - 16
	m.G0 = b
	k = 1
	if l2 == 0 {
		c = k
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if y == 19611248 {
		goto i
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	c = 0
b:
	m.G0 = b + 16
	if c != 0 {
		goto a
	}
	return -1
g:
	if l2 == 0 {
		goto a
	}
	goto d
i:
	z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if z == 0 {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16785353
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn4454(m, B, 16804505, b)
	a = m.M
	c = A
	goto b
e:
	if 1 <= l {
		goto j
	}
	f = 0
k:
	n = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	o = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if h+-1 < p {
		goto m
	}
	q = h
	i = h<<2 + g + -4
n:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	t = q + -1
	if 0 < t {
		q = t
		i = i + -4
		goto n
	}
m:
	Fn2582(m, g)
	a = m.M
l:
	if f == 0 {
		goto f
	}
	G = Fn1710(m, l0, f)
	a = m.M
	if 0 <= G {
		goto f
	}
	return -1
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	l = E
	goto e
j:
	F = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = F
	goto k
f:
	return 0
}
func Fn1741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, e, o, G, H, I, J, g, h, i, K, c, b, L, p, q int32
	var r, s, j, t, N, u, O, v, w, k, x, l, y, z, n, f int32
	var A, B, C, P, D, E, d int32
	_ = J
	if l3 == 0 {
		goto e
	}
	F = m.G0
	e = F - 16
	m.G0 = e
	o = 1
	if l3 == 0 {
		g = o
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if G == 0 {
		g = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16785353
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = Fn4454(m, I, 16804549, e)
	a = m.M
	g = H
c:
	m.G0 = e + 16
	if g == 0 {
		return 0
	}
e:
	h = l2 & 2147483647
	if uint32(h) < 2 {
		goto f
	}
	i = 0
	K = Fn4626(m, 16785353, h, i, 1)
	a = m.M
	if K == i {
		d = i
		goto a
	}
f:
	c = 0
	b = Fn2863(m, l0, c)
	a = m.M
	if b == c {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if L&64 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	t = b + -4
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | N&3
	u = p + 3824
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = j
d:
	if b == 0 {
		d = c
		goto a
	}
	if h != 0 {
		goto g
	}
	return b
a:
	return d
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = b + 12
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	if k == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	x = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if l+-1 < y {
		goto i
	}
	z = l
	n = l<<2 + k + -4
j:
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	C = z + -1
	if 0 < C {
		z = C
		n = n + -4
		goto j
	}
i:
	Fn2582(m, k)
	a = m.M
h:
	if v == 0 {
		return b
	}
	P = Fn1710(m, b, v)
	a = m.M
	if !(P <= -1) {
		return b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		d = c
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto a
}
func Fn1816(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var w, x, i, c, y, z, A, B, C, j, k, b, d, D, l, n int32
	var o, p, q, g, r, s, t, u int32
	var E, h, F, e, v, f int64
	_, _ = w, A
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if l0 == 0 {
		w = 0
		x = m.G0
		i = 16
		c = x - i
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16937622
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1748
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, _consts[9]))
		A = Fn4459(m, y, z, 16855515, c)
		a = m.M
		m.G0 = c + i
		return -1
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+84)))
	j = C & 16777216
	if j != 0 {
		b = l0
		goto d
	}
	k = Fn509(m, l0)
	a = m.M
	if k != 0 {
		b = k
		goto d
	}
	return -1
d:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(d) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = base.I64_extend_i32_s(D * (1 - d&3))
b:
	if j != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	return f
e:
	l = 3
	n = int32(uint32(d) >> (uint(l) % 32))
	o = d & l
	p = 1 - o
	q = n<<2 + b
	E = int64(*(*uint32)(unsafe.Add(a, uint32(q+8))))
	g = q + 4
	r = n + -1
	h = E
f:
	if 17179869184 <= uint64(h) {
		goto a
	}
	F = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	e = h<<30 + F
	s = r + -1
	if 0 < s {
		g = g + -4
		r = s
		h = e
		goto f
	}
	if e < 0 {
		goto g
	}
	f = e * base.I64_extend_i32_s(p)
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	f = -1
	goto b
g:
	if uint32(o) < 2 {
		goto a
	}
	v = int64(-9223372036854775807 - 1)
	if e == v {
		f = v
		goto b
	}
	goto a
	goto a
}
func Fn1833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, C, h, i, D, o, p, c, n, E, F, q, G, H, I, d int32
	var r, s, J, K, j, k, t, L, N, O, e, P, Q, R, S, T int32
	var U, V, l, u, v, b, w, x, y, z, W, X, A, B, Y, Z int32
	var f int32
	_ = U
	g = 0
	C = m.G0
	h = C - 16
	m.G0 = h
	i = Fn3310(m, 16876086)
	a = m.M
	if i != 0 {
		goto h
	}
	c = 0
i:
	if c == 0 {
		f = g
		goto a
	}
	n = l1 - l0
	if -1 < n {
		goto j
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, F, 16884045)
	a = m.M
	d = E
c:
	if d != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		f = g
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		f = g
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = g
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	m.G0 = h + 16
	return
h:
	D = Fn4799(m, i)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	if p != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	c = D
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	J = 0
	K = m.G0
	j = K - 16
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == J {
		goto l
	}
	e = Fn2348(m, c, 16877331)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
b:
	m.G0 = j + 16
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	if b == 0 {
		f = g
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&1 == 0 {
		goto n
	}
	f = b
	goto a
j:
	if l0 != 0 {
		q = 0
		G = Fn3308(m, l0, n, 1, q, q)
		a = m.M
		d = G
		goto c
	}
	if n == 0 {
		d = 19697544
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, I, 16884097)
	a = m.M
	d = H
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if t == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if L != 0 {
		b = 0
		goto b
	}
o:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, k, O, 16896653)
	a = m.M
	b = N
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	P = Fn2373(m, e)
	a = m.M
	if P != 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	U = Fn4459(m, k, T, 16904163, j)
	a = m.M
	l = S
q:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		b = l
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		b = l
		goto b
	}
	Fn2323(m, e)
	a = m.M
	b = l
	goto b
p:
	V = Fn910(m, k, e, 16963679, h)
	a = m.M
	l = V
	goto q
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, Z, 16787983)
	a = m.M
	f = Y
	goto a
}
func Fn1839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, L, r, c, N, O, P, s, j, f, t, u, Q, k, l, v int32
	var R, i, w, g, n, o, S, T, U, d, V, x, p, y, W, z int32
	var b, A, e, B, C, D, X, E, F, G, H, I, J, K, Y, Z int32
	var aa, h int32
	_ = aa
	q = 0
	L = m.G0
	r = 16
	c = L - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&r != 0 {
		goto k
	}
	Fn4503(m, 16937790, 9518)
	a = m.M
	b = 0
c:
	if b == 0 {
		h = q
		goto a
	}
	A = Fn3380(m, b, c+8)
	a = m.M
	e = Fn1831(m, A, c+12, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == 0 {
		goto d
	}
	if e != 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		I = b
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = Fn4454(m, Z, 16958333, c)
	a = m.M
	h = Y
a:
	m.G0 = c + 16
	return h
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if P&64 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		z = l0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	b = l0
	goto c
f:
	b = z
	goto c
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn3297(m, j, 127)
	a = m.M
	if f == 0 {
		b = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if t&32 == 0 {
		goto n
	}
	if t&64 != 0 {
		goto o
	}
	u = 28
p:
	k = f + u
q:
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l&32 == 0 {
		goto r
	}
	if l&64 != 0 {
		goto s
	}
	v = 28
t:
	i = l0 + v
u:
	if j < 1 {
		goto g
	}
	w = 0
	g = w
	n = w
	o = i
v:
	switch int32(uint32(l)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(i+n)))
	d = U
h:
	if 126 < uint32(d) {
		goto y
	}
	p = d
i:
	*(*uint8)(unsafe.Add(a, uint32(k+g))) = uint8(p)
	y = g + 1
	if j != y {
		g = y
		n = n + 4
		o = o + 2
		goto v
	}
g:
	z = f
	goto f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(f+28)))
	k = Q
	goto q
o:
	u = 20
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = R
	goto u
s:
	v = 20
	goto t
z:
	W = 63
	*(*uint16)(unsafe.Add(a, uint32(k+g))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(f+8))) = g + 1
	goto g
x:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	d = T
	goto h
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+g))))
	d = S
	goto h
y:
	if d == 127 {
		goto A
	}
	V = Fn3267(m, d)
	a = m.M
	if V != 0 {
		p = 32
		goto i
	}
A:
	x = Fn3273(m, d)
	a = m.M
	if x < 0 {
		goto z
	}
	p = x + 48
	goto i
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		h = e
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		h = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	h = e
	goto a
e:
	Fn2323(m, I)
	a = m.M
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == A+X {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto b
	}
	I = e
	goto e
}
func Fn1861(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, B, q, c, d, r, f, s, t, C, g, u, h, i, v, e int32
	var w, j, D, E, k, l, n, o, x, y, p, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(b) {
		q = l0 + 12
		c = int32(uint32(b) >> 3)
		d = c + -1
		r = 2
		f = *(*int32)(unsafe.Add(a, uint32(q+d<<(uint(r)%32))))
		if d != 0 {
			s = r
		} else {
			s = 1
		}
		if base.B2i32(d != 0) == c&1 {
			h = d
			i = f
		} else {
			t = c + -2
			C = *(*int32)(unsafe.Add(a, uint32(q+t<<2)))
			g = C + (f<<30&1073741824 | int32(uint32(f)>>1))
			if 2147483646 < uint32(g) {
				u = g + -2147483647
			} else {
				u = g
			}
			h = t
			i = u
		}
		if c == s {
			y = i
		} else {
			v = 2
			e = h<<(uint(v)%32) + l0 + 8
			w = h + v
			j = i
			for {
				D = *(*int32)(unsafe.Add(a, uint32(e+-4)))
				E = *(*int32)(unsafe.Add(a, uint32(e)))
				k = E + (j<<30&1073741824 | int32(uint32(j)>>1))
				if 2147483646 < uint32(k) {
					l = k + -2147483647
				} else {
					l = k
				}
				n = D + (l<<30&1073741824 | int32(uint32(l)>>1))
				if 2147483646 < uint32(n) {
					o = n + -2147483647
				} else {
					o = n
				}
				x = w + -2
				if 2 < x {
					e = e + -8
					w = x
					j = o
					continue
				}
				break
				break
			}
			y = o
		}
		p = y * (1 - b&3)
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		p = B * (1 - b&3)
	}
	z = -2
	if uint32(p) < uint32(z) {
		A = p
	} else {
		A = z
	}
	return A
}
func Fn1866(m *base.Module) int32 {
	a := m.M
	var i, y, c, z, n, A, B, C, D, E, j, f, F, o, G, H int32
	var I, J, K, k, p, d, q, b, L, g, h, N, O, e, P, Q int32
	var r, l, s, t, R, u, S, v, w, x int32
	_, _, _ = E, K, Q
	i = 19926824
	y = m.G0
	c = y - 32
	m.G0 = c
	z = Fn2836(m, i)
	a = m.M
	n = Fn1956(m, z, 19716948)
	a = m.M
	if n != 0 {
		goto d
	}
	A = Fn4469(m)
	a = m.M
	if A != 0 {
		b = 0
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = Fn4454(m, D, 16834592, c)
	a = m.M
	b = C
a:
	m.G0 = c + 32
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 19675040
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 19674624
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if h == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = O + -1
	Fn2386(m, h)
	a = m.M
	l = h
f:
	*(*int64)(unsafe.Add(a, uint32(l+8))) = 18468359372808
	s = l
g:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = s
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 19684800
	t = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if u == t {
		v = t
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = S
h:
	if v != 0 {
		goto i
	}
	return b
d:
	j = 0
	f = Fn1792(m, n)
	a = m.M
	if f < j {
		b = j
		goto a
	}
	F = Fn2836(m, i)
	a = m.M
	o = Fn1956(m, F, 19716980)
	a = m.M
	if o != 0 {
		goto j
	}
	G = Fn4469(m)
	a = m.M
	if G != 0 {
		b = j
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = Fn4454(m, J, 16834592, c+16)
	a = m.M
	b = I
	goto a
j:
	k = 0
	p = Fn1792(m, o)
	a = m.M
	if p < k {
		b = k
		goto a
	}
	d = Fn4590(m, i, f)
	a = m.M
	if d == 0 {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = p
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	if f == 0 {
		goto b
	}
	q = f << 2
	if q == 0 {
		goto b
	}
	base.MemoryFill(m, d+16, int32(0), q)
b:
	b = d
	goto a
e:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[1]))
		Q = Fn1228(m, P)
		a = m.M
		s = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = r + 1
k:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	return 0
}
func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, d, h, i, e, f, j, k, c, q, l, r, s, g, n, o int32
	var b int32
	p = m.G0
	d = p - 16
	m.G0 = d
	h = -1
	i = Fn2347(m, l1)
	a = m.M
	if i == h {
		b = h
	} else {
		e = Fn1934(m, l0, l1, i, d+12)
		a = m.M
		if e != -3 {
			f = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if f == l2 {
				j = *(*int32)(unsafe.Add(a, uint32(l3)))
				if 1073741823 < j {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l3))) = j + 1
				}
				if l2 == l3 {
				} else {
					k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
					if k == 0 {
					} else {
						Fn1942(m, k, 1, l0, l1, l3)
						a = m.M
					}
					c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
					q = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
					if q == 0 {
						s = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
						*(*int32)(unsafe.Add(a, uint32(int32(int64(c)+int64(int32(1)<<(uint(s)%32)))+e*12+28))) = l3
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
						if l == 0 {
							r = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
							*(*int32)(unsafe.Add(a, uint32(int32(int64(c)+int64(int32(1)<<(uint(r)%32)))+e<<3+24))) = l3
						} else {
							*(*int32)(unsafe.Add(a, uint32(l+e<<2+4))) = l3
						}
					}
				}
				g = 1
				n = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < n {
					b = g
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = o
					if o != 0 {
						b = g
					} else {
						Fn2323(m, f)
						a = m.M
						b = g
					}
				}
			} else {
				b = 0
			}
		} else {
			b = -1
		}
	}
	m.G0 = d + 16
	return b
}
func Fn1984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aa, b, k, ab, x, y, z, ac, A, B, ad, ae, af, C, D int32
	var E, F, l, ag, ah, c, n, o, ai, G, aj, H, ak, I, J, K int32
	var al, g, i, p, am, L, an, j, q, N, O, P, h, r, Q, R int32
	var ao, s, t, u, v, ap, S, d, T, w, U, V, aq, ar, W, X int32
	var Y, Z, f int32
	e = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = 8
	ab = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	x = base.I32_div_s(ab*3+1, int32(2))
	if k < x {
		goto f
	}
	y = k
g:
	z = (32 - base.I32_clz(y+-1)) & 255
	ac = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ac+4))))
	if uint32(A) < uint32(z) {
		goto h
	}
	B = A
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+6))))
	af = Fn1988(m, l0, B, base.B2i32(ae != 0))
	a = m.M
	if af != 0 {
		goto j
	}
k:
	C = b + 8
	D = 4
	E = b + D
	F = b + 12
	l = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	if l == 19614240 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if ag&536870912 != 0 {
		goto c
	}
	ah = Fn2866(m, l, 19614240)
	a = m.M
	if ah != 0 {
		goto c
	}
	T = 0
l:
	if T != 0 {
		goto m
	}
	f = l0
b:
	m.G0 = b + 16
	return f
d:
	Fn2323(m, l0)
	a = m.M
	f = e
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Y {
		f = e
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	if Z != 0 {
		f = e
		goto b
	}
	goto d
f:
	y = x
	goto g
h:
	B = z
	goto i
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < W {
		f = e
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	if X != 0 {
		f = e
		goto b
	}
	goto d
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
o:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < V {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 1
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = Fn1962(m, l0, w, aq, l2)
	a = m.M
	if ar == 0 {
		goto k
	}
	goto n
c:
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if n == 0 {
		goto q
	}
	o = 0
	if c < o {
		d = o
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ai <= c {
		d = o
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	H = n + 4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H+ak<<(uint(I)%32)+c))))
	K = *(*int32)(unsafe.Add(a, uint32(int32(int64(G)+int64(int32(1)<<(uint(aj)%32)))+J<<3+20)))
	al = *(*int32)(unsafe.Add(a, uint32(H+J<<(uint(I)%32))))
	s = K + 12
	t = c
	u = al
	v = K
e:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(C))) = t + 1
	if E == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = v
r:
	if F == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = u
s:
	S = 1
	if b == 0 {
		d = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	d = S
a:
	T = d
	goto l
q:
	g = 0
	if c < g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	p = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if p <= c {
		d = g
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	L = int32(int64(i)+int64(int32(1)<<(uint(am)%32))) + 20
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if an == 0 {
		goto t
	}
	j = L + c<<3
	q = c
u:
	N = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if N != 0 {
		goto v
	}
	O = q + 1
	if p != O {
		j = j + 8
		q = O
		goto u
	}
	d = g
	goto a
t:
	h = L + c*12
	r = c
w:
	Q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if Q != 0 {
		goto x
	}
	R = r + 1
	if p != R {
		h = h + 12
		r = R
		goto w
	}
	d = g
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	s = P + 12
	t = q
	u = N
	v = P
	goto e
x:
	ao = *(*int32)(unsafe.Add(a, uint32(h+4)))
	s = h
	t = r
	u = Q
	v = ao
	goto e
}
func Fn1987(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, e, f, p, q, g, r, F, s, h, i, G, H, I, J int32
	var t, j, b, K, L, N, u, v, O, k, w, P, l, x, y, z int32
	var c, A, n, B, C, D, E int32
	_ = L
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19614240 {
		goto a
	}
	o = 19614240
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != o {
		goto f
	}
a:
	h = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	I = base.I32_div_u_s(int32(2)<<(uint(H)%32), int32(3))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if J != 0 {
		goto g
	}
	t = 12
h:
	j = int32(int64(int32(1)<<(uint(G)%32))+int64(I*t)) + 20
	b = Fn2579(m, j)
	a = m.M
	if b != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = Fn1228(m, K)
	a = m.M
	return b
b:
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if q < 1 {
		goto b
	}
	g = e + 16
	r = q
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == o {
		goto a
	}
	s = r + -1
	if s == 0 {
		goto b
	}
	g = g + 4
	r = s
	goto j
f:
	p = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if p != 0 {
		f = p
		goto e
	}
	goto b
i:
	if j == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, b, N, j)
k:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if v < 1 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	k = int32(int64(b) + int64(int32(1)<<(uint(O)%32)))
	w = k + 24
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(P+6))))
	if l != 0 {
		goto m
	}
	x = k + 28
n:
	if l != 0 {
		goto o
	}
	y = w
p:
	if l != 0 {
		goto q
	}
	z = 3
r:
	c = u
	A = v
s:
	n = *(*int32)(unsafe.Add(a, uint32(x+c)))
	if n == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(y+c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
c:
	E = A + -1
	if E != 0 {
		c = c + z<<2
		A = E
		goto s
	}
l:
	return b
g:
	t = 8
	goto h
m:
	x = w
	goto n
o:
	y = k + 20
	goto p
q:
	z = 2
	goto r
}
func Fn1989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, I, n, o, J, K, p, c, L, q, N, O, r, e, s int32
	var t, f, u, g, h, v, w, x, i, y, P, z, j, k, A, Q int32
	var B, C, R, D, l, E, F, G, S, d int32
	_ = R
	H = m.G0
	b = H - 16
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I != 19646544 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if n != -1 {
		F = n
		goto d
	}
f:
	o = Fn2347(m, l1)
	a = m.M
	if o != -1 {
		F = o
		goto d
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	p = K + 88
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if L == q {
		goto g
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	r = O + 88
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	if e == N {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	d = -1
a:
	m.G0 = b + 16
	return d
d:
	G = Fn1934(m, l0, l1, F, b+12)
	a = m.M
	if G == -3 {
		d = -1
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = base.B2i32(G != -1) & base.B2i32(S != 0)
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 19614240 {
		goto h
	}
	B = 17017318
	C = q
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	R = Fn4454(m, C, B, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		d = -1
		goto a
	}
	l = -1
	E = D + l
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = l
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = l
	goto a
h:
	u = 19614240
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto j
	}
	h = f
k:
	if h != u {
		goto l
	}
	k = 1
e:
	if k != 0 {
		goto m
	}
	A = 17017359
n:
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	B = A
	C = Q
	goto i
c:
	k = j
	goto e
j:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if x < 1 {
		j = w
		goto c
	}
	i = g + 16
	y = x
o:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == u {
		goto p
	}
	z = y + -1
	if z == 0 {
		j = w
		goto c
	}
	i = i + 4
	y = z
	goto o
q:
	j = 0
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if v != 0 {
		h = v
		goto k
	}
	goto q
p:
	k = 1
	goto e
m:
	A = 17017318
	goto n
}
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, w, x, f, h, y, i, j, k, z, g, l, n, o, p int32
	var A, e, q, r, s, t, u, v, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if x == 0 {
		goto e
	}
	if c < 1 {
		goto a
	}
	f = 4
	h = c
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = *(*int32)(unsafe.Add(a, uint32(y+f)))
	if i == 0 {
		goto g
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		d = j
		goto b
	}
g:
	k = h + -1
	if k != 0 {
		f = f + 4
		h = k
		goto f
	}
a:
	d = 0
b:
	return d
d:
	if c < 1 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	e = int32(int64(int32(1)<<(uint(A)%32))+int64(b)) + 24
	q = c
h:
	r = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if r == 0 {
		goto c
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		d = s
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == 0 {
		goto c
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		d = u
		goto b
	}
c:
	v = q + -1
	if v != 0 {
		e = e + 12
		q = v
		goto h
	}
	goto a
e:
	if c < 1 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	g = int32(int64(int32(1)<<(uint(z)%32))+int64(b)) + 24
	l = c
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto j
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		d = o
		goto b
	}
j:
	p = l + -1
	if p != 0 {
		g = g + 8
		l = p
		goto i
	}
	goto a
	goto a
}
func Fn2040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, c, K, L, o, d, N, O, P, e, Q, p, g, h, q, r int32
	var s, i, t, R, u, j, k, S, v, T, U, V, W, X, w, l int32
	var x, y, Y, Z, z, A, b, B, aa, C, D, E, F, G, n, H int32
	var ab, I, ac, f int32
	_, _, _ = K, P, X
	J = m.G0
	c = J - 16
	m.G0 = c
	if l0 != 0 {
		goto f
	}
	K = 0
	L = m.G0
	o = 16
	d = L - o
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 6438
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = Fn4459(m, N, O, 16855515, d)
	a = m.M
	m.G0 = d + o
	f = 0
a:
	m.G0 = c + 16
	return f
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19614240 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if Q&536870912 != 0 {
		goto c
	}
	p = 19614240
	g = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if g != 0 {
		goto g
	}
	h = e
h:
	if h != p {
		goto i
	}
	k = 1
d:
	if k == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		v = 12
		T = *(*int32)(unsafe.Add(a, uint32(S+v)))
		U = *(*int32)(unsafe.Add(a, uint32(l1+v)))
		*(*int32)(unsafe.Add(a, uint32(c))) = U
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[8]))
		X = Fn4454(m, W, 17026102, c)
		a = m.M
		f = V
		goto a
	}
c:
	w = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if l&4 == w {
		A = x
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+444)))
	Y = *(*int32)(unsafe.Add(a, uint32(y+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = Y + Z
	A = x + z<<2 + (z+3)&-4 + 4
j:
	b = Fn4589(m, A, (int32(uint32(l)>>14)&1+base.B2i32(l&24 != w))<<3)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < B {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
k:
	Fn2386(m, b)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if aa&4 == 0 {
		goto e
	}
	Fn2054(m, b, l1)
	a = m.M
e:
	if b != 0 {
		goto l
	}
	f = 0
	goto a
b:
	k = j
	goto d
g:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if s < 1 {
		j = r
		goto b
	}
	i = g + 16
	t = s
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R == p {
		goto n
	}
	u = t + -1
	if u == 0 {
		j = r
		goto b
	}
	i = i + 4
	t = u
	goto m
o:
	j = 0
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if q != 0 {
		h = q
		goto h
	}
	goto o
n:
	k = 1
	goto d
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
p:
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = b + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	H = b + -4
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ab&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	I = D + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	f = b
	goto a
}
func Fn2069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, C, aq, d, ar, h, i, as, at, D, E, v, F, G, au, av int32
	var H, I, e, J, aw, K, w, ax, L, j, ay, k, N, l, O, P int32
	var n, Q, R, S, o, T, p, U, V, q, W, X, Y, az, aA, r int32
	var Z, aB, aC, aD, s, x, f, aE, aa, ab, aF, t, u, aG, aH, ac int32
	var c, aI, ad, ae, af, ag, y, ah, aJ, ai, aK, g, b, aj, ak, al int32
	var am, an, z, ao, aL, ap, aM, A, aN int32
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B != 0 {
		A = B
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C+85))))
	if aq&2 == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(C+444)))
	if d != 0 {
		goto m
	}
l:
	ar = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if i == ar {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))) = at + -1
	Fn2386(m, i)
	a = m.M
	b = i
o:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+3836)))
	am = al + 4
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	z = b + -8
	*(*int32)(unsafe.Add(a, uint32(an))) = z
	ao = b + -4
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an | aL&3
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aj
	ap = ak + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	*(*int32)(unsafe.Add(a, uint32(am))) = z
	A = b
h:
	aN = Fn2058(m, A, l3, l4)
	a = m.M
	return aN
m:
	aC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = aC + aD
	x = s << 2
	f = Fn2579(m, x+(s+3)&-4+4)
	a = m.M
	if f != 0 {
		goto p
	}
	aE = Fn4493(m)
	a = m.M
	g = aE
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if g != 0 {
		A = g
		goto h
	}
	return -1
n:
	D = 19611248
	E = 0
	v = *(*int32)(unsafe.Add(a, _consts[40]))
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	if v&4 == E {
		I = F
		goto q
	}
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	au = *(*int32)(unsafe.Add(a, uint32(G+16)))
	av = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = au + av
	I = F + H<<2 + (H+3)&-4 + 4
q:
	e = Fn4589(m, I, (int32(uint32(v)>>14)&1+base.B2i32(v&24 != E))<<3)
	a = m.M
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = D
	J = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = J + 1
r:
	Fn2386(m, e)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if aw&4 == 0 {
		goto j
	}
	Fn2054(m, e, D)
	a = m.M
j:
	if e != 0 {
		b = e
		goto o
	}
	K = 19614452
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	if w < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = w + -1
	if w != 1 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	L = int32(1) << (uint(ax) % 32)
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if ay == 0 {
		goto s
	}
	if j < 1 {
		goto b
	}
	k = int32(int64(L) + int64(int32(19614476)))
	N = j
t:
	l = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	if l == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	S = N + -1
	if S != 0 {
		k = k + 8
		N = S
		goto t
	}
b:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if az != 3 {
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aA != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	if 79 < uint32(Z) {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, _consts[44])) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50]))) = K
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
a:
	goto u
s:
	if j < 1 {
		goto b
	}
	o = int32(int64(L) + int64(int32(19614480)))
	T = j
v:
	p = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if q == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto g
	}
	Fn2323(m, q)
	a = m.M
g:
	Y = T + -1
	if Y != 0 {
		o = o + 12
		T = Y
		goto v
	}
	goto b
e:
	Fn2582(m, K)
	a = m.M
	goto a
p:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(s)
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(f+1))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab < aa {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
w:
	if s == 0 {
		goto k
	}
	if x == 0 {
		goto k
	}
	base.MemoryFill(m, f+4, int32(0), x)
k:
	aF = 0
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	if u == aF {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))) = aH + -1
	Fn2386(m, u)
	a = m.M
	c = u
y:
	aI = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	y = c + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	ah = c + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | aJ&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = f
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aI
	ai = ad + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	g = c
	goto i
x:
	ac = Fn4588(m, 19611248)
	a = m.M
	if ac != 0 {
		c = ac
		goto y
	}
	Fn1928(m, d)
	a = m.M
	Fn2582(m, f)
	a = m.M
	g = 0
	goto i
}
func Fn2154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, p, s, q, t, u, v, w, x, R, S, T, f, d, h int32
	var y, z, A, B, g, i, j, C, D, k, E, F, G, U, V, l int32
	var H, I, e, J, W, X, K, Y, L, Z, N, aa, ab, ac, ad, O int32
	var r, ae, c, n, af, ag, ah, o, P int32
	var ai, aj, ak, al int64
	Q = m.G0
	b = Q - 48
	m.G0 = b
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
f:
	u = b + 16
	if u != 0 {
		goto j
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if x == v {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if R != 0 {
		g = v
		goto a
	}
k:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, w, T, 16896653)
	a = m.M
	i = S
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	if i != 0 {
		goto l
	}
	P = 0
m:
	m.G0 = b + 48
	return P
a:
	i = g
	goto g
j:
	f = 0
	d = Fn1692(m, f)
	a = m.M
	if d == f {
		g = f
		goto a
	}
	h = Fn1709(m, d, u)
	a = m.M
	if h != 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		g = f
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		g = f
		goto a
	}
	Fn2323(m, d)
	a = m.M
	i = 0
	goto g
n:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	g = d
	goto a
l:
	G = 19714772
	U = 0
	V = m.G0
	l = V - 16
	m.G0 = l
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(H+56)))
	if I == U {
		goto o
	}
	e = I
p:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < J {
		goto q
	}
	if J == 1 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+28)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	K = X & -2
	Y = *(*int32)(unsafe.Add(a, uint32(K+120)))
	if uint32(K+Y<<1+128) <= uint32(W) {
		goto i
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if L != 0 {
		e = L
		goto p
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(H+8)))
	N = Z + 3844
r:
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	ab = Fn510(m, aa, G, l+12)
	a = m.M
	if ab != 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4462(m, ac, G)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	O = 17018131
	r = 0
	ae = m.G0
	c = ae - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	n = Fn5126(m, O, r)
	a = m.M
	if n < r {
		o = r
		goto d
	}
	if n != 0 {
		goto t
	}
	o = 19619644
d:
	m.G0 = c + 16
	P = o
	goto m
i:
	N = e + 16
	goto r
t:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	if n == 1 {
		ag = Fn5127(m, c+8, c+4)
		a = m.M
		o = ag
		goto d
	}
	ah = Fn5128(m, c+8, c+4, 0, n)
	a = m.M
	o = ah
	goto d
}
func Fn2255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, d, o, g, p, h, i, q, r, s, j, t, K, u, k, l int32
	var L, v, w, N, O, x, P, y, z, A, B, Q, C, b, R, S int32
	var n, T, D, E, U, V, W, e, F, X, Y, f, G, H, I, c int32
	J = m.G0
	d = J - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if g == 19619052 {
		goto c
	}
	p = 19619052
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto f
	}
	i = g
g:
	if i != p {
		goto h
	}
	l = 1
d:
	if l == 0 {
		goto i
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	w = Fn9540(m, v)
	a = m.M
	if -1 < w {
		goto j
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, O, 16876201)
	a = m.M
	y = N
k:
	c = y
a:
	m.G0 = d + 16
	return c
i:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if Q < z {
		goto l
	}
	C = B
m:
	b = Fn2349(m, C, 19702692)
	a = m.M
	if b == 0 {
		c = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if S&16 != 0 {
		goto n
	}
	n = 0
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, T, 16798282)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = n
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		I = n
		goto e
	}
	c = n
	goto a
b:
	l = k
	goto d
f:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if s < 1 {
		k = r
		goto b
	}
	j = h + 16
	t = s
o:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if K == p {
		goto p
	}
	u = t + -1
	if u == 0 {
		k = r
		goto b
	}
	j = j + 4
	t = u
	goto o
q:
	k = 0
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if q != 0 {
		i = q
		goto g
	}
	goto q
p:
	l = 1
	goto d
j:
	x = 0
	P = Fn3308(m, v, w, 1, x, x)
	a = m.M
	y = P
	goto k
l:
	C = A
	goto m
e:
	Fn2323(m, b)
	a = m.M
	c = I
	goto a
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	W = m.G0
	e = W - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	F = e + 12
	Fn3245(m, F)
	a = m.M
	X = Fn3325(m, F, 16832632, d)
	a = m.M
	if -1 < X {
		goto r
	}
	Fn3249(m, e+12)
	a = m.M
	f = 0
s:
	m.G0 = e + 48
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = f
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		c = f
		goto a
	}
	I = f
	goto e
r:
	Y = Fn3264(m, e+12)
	a = m.M
	f = Y
	goto s
}
func Fn2297(m *base.Module, l0 int32) {
	a := m.M
	var w, b, h, e, i, f, x, j, k, y, z, A, l, B, C, n int32
	var D, E, o, F, p, g, G, H, q, I, J, c, r, s, d, t int32
	var u, v, K, L int32
	w = m.G0
	b = w - 16
	m.G0 = b
	h = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto e
	}
	i = -4
	f = l0 + i
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	j = x & i
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	k = e + 4
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y&3 | j
	z = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	l = A + 3824
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B + -1
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C & 1
e:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != 0 {
		goto f
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H == 0 {
		goto g
	}
	Fn3649(m, l0)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if q == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if I < 1 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J == 0 {
		goto d
	}
h:
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		goto c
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
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		goto i
	}
	Fn2582(m, v)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+160)))
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	m.G0 = b + 16
	return
j:
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
	if E == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	F = m.G0
	p = 16
	g = F - p
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn5620(m, 19721924, G, 17035617, b)
	a = m.M
	m.G0 = g + p
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(n+8)))
	goto j
}
func Fn2306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, c, b, Q, R, h, S, T, s, t, i, n, U, d, o, V int32
	var W, X, u, v, e, Y, w, x, Z, y, aa, z, A, ab, B, C int32
	var D, ac, f, E, F, G, j, k, p, H, q, ad, ae, af, I, J int32
	var ag, r, l, K, L, N, O, ah, g int32
	_, _ = T, ab
	P = m.G0
	c = P - 16
	m.G0 = c
	b = Fn2349(m, l0, 19700032)
	a = m.M
	if b != 0 {
		goto j
	}
	g = 0
b:
	m.G0 = c + 16
	return g
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&32 != 0 {
		goto k
	}
	h = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = Fn4454(m, S, 16779323, h)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		g = h
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		g = h
		goto b
	}
	Fn2323(m, b)
	a = m.M
	g = h
	goto b
k:
	i = 19699040
	n = c + 12
	U = m.G0
	d = U - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if o == 19614240 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if V&536870912 != 0 {
		goto c
	}
	W = Fn2866(m, o, 19614240)
	a = m.M
	if W != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
f:
	m.G0 = d + 16
	if p != 0 {
		goto a
	}
	H = 19619644
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if ad&32 != 0 {
		goto l
	}
	if q == 19614240 {
		goto m
	}
	ae = Fn2866(m, q, 19614240)
	a = m.M
	if ae == 0 {
		goto n
	}
m:
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, af, 16789825)
	a = m.M
	r = -1
g:
	if r != -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto a
	}
	Fn2323(m, l)
	a = m.M
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = ah
	goto b
c:
	X = *(*int32)(unsafe.Add(a, _consts[53]))
	if X != 19646544 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	if u != -1 {
		D = u
		goto i
	}
o:
	v = Fn2347(m, i)
	a = m.M
	if v != -1 {
		D = v
		goto i
	}
	e = Fn4477(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	if Y == w {
		goto p
	}
	Fn4456(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
	goto f
i:
	ac = Fn1934(m, b, i, D, d+12)
	a = m.M
	if ac != -3 {
		goto q
	}
	j = 0
	k = -1
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	p = k
	goto f
p:
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if x != 19614240 {
		goto r
	}
	z = 17017318
	A = w
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ab = Fn4454(m, A, z, d)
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
	goto d
r:
	Z = Fn2866(m, x, 19614240)
	a = m.M
	if Z != 0 {
		goto t
	}
	y = 17017359
u:
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	z = y
	A = aa
	goto s
t:
	y = 17017318
	goto u
q:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		E = 0
		j = E
		k = E
		goto e
	}
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		j = f
		k = F
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	j = f
	k = F
	goto e
l:
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = I + 1
v:
	J = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = J + 1
w:
	ag = Fn1946(m, b, i, H)
	a = m.M
	r = ag
	goto g
n:
	Fn4503(m, 16937485, 2799)
	a = m.M
	r = -1
	goto g
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, p, q, r, s, t, u, f, g, d, h, c, v, i int32
	var e, j, k, w, b int32
	var x, y, z, A int64
	_ = q
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[57]))
	if n != 0 {
		goto c
	}
	Fn2428(m, 19626700)
	a = m.M
c:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[58]))
	if p < o {
		b = l
		goto a
	}
	q = 0
	x = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[59])) = x + 1
	y = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, _consts[60])) = y + base.I64_extend_i32_u(l1)
	r = *(*int32)(unsafe.Add(a, _consts[61]))
	if r != 0 {
		goto d
	}
	Fn2428(m, 19626500)
	a = m.M
d:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	if t == s {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if (u^-1)&1 != 0 {
		goto b
	}
	f = 1
	if l0 == 0 {
		b = f
		goto a
	}
	if l1 == 0 {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if g != 0 {
		goto e
	}
	d = -4096
f:
	if g != 0 {
		goto g
	}
	h = 4096
h:
	return base.B2i32(d&(l0+l1)-(l0+h+-1)&d < 1)
a:
	return b
b:
	c = 0
	if l2 == c {
		b = c
		goto a
	}
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	v = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if i != 0 {
		goto i
	}
	e = -4096
j:
	if i != 0 {
		goto k
	}
	j = 4096
l:
	k = e&(l0+l1) - (l0+j+-1)&e
	if k < 1 {
		b = v
		goto a
	}
	w = 0
	z = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[64])) = z + base.I64_extend_i32_u(k)
	A = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[65])) = A + 1
	b = w
	goto a
e:
	d = -65536
	goto f
g:
	h = 65536
	goto h
i:
	e = -65536
	goto j
k:
	j = 65536
	goto l
}
func Fn2634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, l, F, G, H, I, J, K, L, N, h, i, j, k, n, O int32
	var e, o, P, p, q, r, Q, s, R, S, T, U, V, c, t, u int32
	var W, f, v, X, w, x, y, Y, z, Z, aa, ab, ac, ad, d, ae int32
	var g, A, B, C, D, b int32
	_, _ = V, ad
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = Fn2344(m, E, 19674560, 4)
	a = m.M
	switch l + 1 {
	case 0:
		b = l
		goto a
	default:
	case 2:
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = Fn2344(m, l1, J, 1)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = Fn2344(m, L, l1, 0)
	a = m.M
	h = K
	i = N
f:
	j = -1
	if h == j {
		b = j
		goto a
	}
	if i == -1 {
		b = j
		goto a
	}
	k = 0
	if h == k {
		b = k
		goto a
	}
	if i == 0 {
		b = k
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = m.G0
	e = O - 16
	m.G0 = e
	o = Fn540(m, l1, n, 4)
	a = m.M
	if o != 19620436 {
		c = o
		goto g
	}
	P = 0
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = q
	if q != 0 {
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
b:
	r = 4
	Q = *(*int32)(unsafe.Add(a, uint32(n+r)))
	s = 12
	R = *(*int32)(unsafe.Add(a, uint32(Q+s)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	T = *(*int32)(unsafe.Add(a, uint32(S+s)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = Fn4454(m, U, 17025835, e)
	a = m.M
	c = P
g:
	m.G0 = e + 16
	if c != 0 {
		goto h
	}
	return -1
a:
	return b
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = Fn2344(m, F, l1, 1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = Fn2344(m, l1, H, 0)
	a = m.M
	h = G
	i = I
	goto f
h:
	t = 16
	u = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	W = m.G0
	f = W - t
	m.G0 = f
	v = Fn540(m, c, u, 12)
	a = m.M
	if v != 19620436 {
		d = v
		goto i
	}
	X = 0
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = x
	if x != 0 {
		goto c
	}
	Fn2323(m, 19620436)
	a = m.M
c:
	y = 4
	Y = *(*int32)(unsafe.Add(a, uint32(u+y)))
	z = 12
	Z = *(*int32)(unsafe.Add(a, uint32(Y+z)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+y)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+z)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 17031056
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = Fn4454(m, ac, 17025835, f)
	a = m.M
	d = X
i:
	m.G0 = f + 16
	if d != 0 {
		goto j
	}
	g = -1
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	if d == 0 {
		b = g
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		b = g
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		b = g
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = g
	goto a
j:
	ae = Fn2344(m, d, 19674560, 2)
	a = m.M
	g = ae
	goto k
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, d, e, B, C, h, i, f, j, k, D, E, l, n, c, o int32
	var F, b, p, q, r, s, t, g, u, G, v, H, w, x, y, z int32
	A = 0
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if e == A {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = C + -1
	Fn2386(m, e)
	a = m.M
	b = e
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
f:
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	u = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | G&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = q + 3824
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	return b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	if x != 0 {
		goto a
	}
	Fn2323(m, l0)
	a = m.M
a:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, l1)
	a = m.M
b:
	return 0
d:
	h = 19636064
	i = 0
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	if f&4 == i {
		n = j
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	D = *(*int32)(unsafe.Add(a, uint32(k+16)))
	E = *(*int32)(unsafe.Add(a, uint32(k+12)))
	l = D + E
	n = j + l<<2 + (l+3)&-4 + 4
h:
	c = Fn4589(m, n, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != i))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = o + 1
i:
	Fn2386(m, c)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if F&4 == 0 {
		goto c
	}
	Fn2054(m, c, h)
	a = m.M
c:
	if c == 0 {
		goto g
	}
	b = c
	goto e
}
func Fn2748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, ac, ad, ae, af, ag, g, ah, x, y, z, A, ai, n, o, B int32
	var aj, h, C, D, ak, E, p, q, c, al, am, an, ao, ap, i, aq int32
	var F, G, H, I, ar, r, s, J, as, j, K, L, at, N, f, O int32
	var d, P, au, Q, av, aw, ax, ay, az, k, aA, R, S, T, U, aB int32
	var t, u, V, aC, l, W, X, aD, Y, e, v, Z, aa, aE, aF, ab int32
	var w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b != 19619644 {
		goto k
	}
	q = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 19619644 {
		goto m
	}
	O = q >> 31 & (l1 + -1)
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != 19619644 {
		goto p
	}
	P = -1
	au = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P < au {
		goto q
	}
	Q = P
r:
	v = Q
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	Z = v
t:
	aa = -1
	if l1 < Z {
		w = aa
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 <= aE {
		w = aa
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aF != 0 {
		goto u
	}
	ab = -1
v:
	w = ab
d:
	return w
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&1 == 0 {
		return -1
	}
	if b != 0 {
		goto w
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	E = -1
x:
	p = E
f:
	q = p
	goto l
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&1 == 0 {
		ag = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ag, 16928100)
		a = m.M
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(g)) {
		ah = *(*int32)(unsafe.Add(a, uint32(b+12)))
		p = ah * (1 - g&3)
		goto f
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = g & x
	A = y<<2 + b
	ai = *(*int32)(unsafe.Add(a, uint32(A+8)))
	n = ai
	o = A + 4
	B = y + -1
y:
	if 3 < uint32(n) {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	h = aj | n<<30
	C = B + -1
	if 0 < C {
		n = h
		o = o + -4
		B = C
		goto y
	}
	if h < 0 {
		goto z
	}
	p = h * (1 - z)
	goto f
a:
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ak, 16800745)
	a = m.M
	goto e
z:
	if uint32(z) < 2 {
		goto a
	}
	D = -2147483648
	if h == D {
		E = D
		goto x
	}
	goto a
m:
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		return -1
	}
	if c != 0 {
		goto A
	}
	Fn4503(m, 16937622, 714)
	a = m.M
g:
	N = -1
B:
	f = N
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if -1 < f {
		goto o
	}
	O = f + l1
	goto n
A:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&1 == 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ap, 16928100)
		a = m.M
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(i)) {
		aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
		f = aq * (1 - i&3)
		goto h
	}
	F = 3
	G = int32(uint32(i) >> (uint(F) % 32))
	H = i & F
	I = G<<2 + c
	ar = *(*int32)(unsafe.Add(a, uint32(I+8)))
	r = ar
	s = I + 4
	J = G + -1
C:
	if 3 < uint32(r) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	j = as | r<<30
	K = J + -1
	if 0 < K {
		r = j
		s = s + -4
		J = K
		goto C
	}
	if j < 0 {
		goto D
	}
	f = j * (1 - H)
	goto h
b:
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, at, 16800745)
	a = m.M
	goto g
D:
	if uint32(H) < 2 {
		goto b
	}
	L = -2147483648
	if j == L {
		N = L
		goto B
	}
	goto b
p:
	av = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&1 != 0 {
		goto E
	}
	return -1
q:
	Q = l1
	goto r
E:
	if d != 0 {
		goto F
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	Y = -1
G:
	e = Y
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	if -1 < e {
		Z = e
		goto t
	}
	v = e + l1
	goto s
F:
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&1 == 0 {
		az = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, az, 16928100)
		a = m.M
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(k)) {
		aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
		e = aA * (1 - k&3)
		goto j
	}
	R = 3
	S = int32(uint32(k) >> (uint(R) % 32))
	T = k & R
	U = S<<2 + d
	aB = *(*int32)(unsafe.Add(a, uint32(U+8)))
	t = aB
	u = U + 4
	V = S + -1
H:
	if 3 < uint32(t) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	l = aC | t<<30
	W = V + -1
	if 0 < W {
		t = l
		u = u + -4
		V = W
		goto H
	}
	if l < 0 {
		goto I
	}
	e = l * (1 - T)
	goto j
c:
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aD, 16800745)
	a = m.M
	goto i
I:
	if uint32(T) < 2 {
		goto c
	}
	X = -2147483648
	if l == X {
		Y = X
		goto G
	}
	goto c
u:
	ab = 0
	goto v
}
func Fn2829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, ag, c, s, ah, ai, A, j, B, C, D, E, aj, F, G, ak int32
	var H, I, al, J, am, an, t, K, k, L, N, O, P, ao, Q, R int32
	var ap, S, T, aq, U, ar, as, u, at, d, l, n, v, V, W, o int32
	var X, w, b, x, au, Y, av, p, q, aw, ax, g, ay, Z, r, aa int32
	var ab, e, az, ac, ad, y, z, ae, h, af, aA, f int32
	_, _ = ay, az
	i = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	s = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	if uint32(l2+-1) < 3 {
		goto m
	}
	ah = Fn4626(m, 16781838, l2, 1, 3)
	a = m.M
	if ah == 0 {
		f = i
		goto a
	}
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		d = s
		goto c
	}
	A = 4
	j = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	B = c + 12
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(j+A)))
	if D != 19610276 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(E) {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aj * (F - E&3)
	t = F
e:
	if t == 0 {
		f = i
		goto a
	}
	if l2 == 2 {
		d = s
		goto c
	}
	K = 8
	k = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = c + K
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if O != 19610276 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if 15 < uint32(P) {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ao * (Q - P&3)
	u = Q
g:
	if u == 0 {
		f = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = at
c:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = n + v
	if l < V {
		goto n
	}
	W = l
o:
	if v < 0 {
		goto p
	}
	o = v
q:
	if d < n {
		goto r
	}
	X = n
s:
	if d < 0 {
		goto t
	}
	w = X
u:
	if w <= o {
		goto h
	}
	b = o
	x = o<<2 + l0 + 16
v:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = Fn2344(m, au, ai, 2)
	a = m.M
	if Y < 1 {
		goto w
	}
	if 1029 < uint32(b+5) {
		goto x
	}
	h = b<<4 + 19674560
b:
	f = h
a:
	m.G0 = c + 16
	return f
d:
	G = *(*int32)(unsafe.Add(a, uint32(D+48)))
	if G == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G+132)))
	if ak == 0 {
		goto i
	}
	H = Fn507(m, j, 0)
	a = m.M
	if H != -1 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if I == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if al != 0 {
		J = 0
		goto y
	}
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = H
	J = 1
y:
	t = J
	goto e
i:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, C, an, 16920040)
	a = m.M
	t = am
	goto e
f:
	R = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if R == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(R+132)))
	if ap == 0 {
		goto k
	}
	S = Fn507(m, k, 0)
	a = m.M
	if S != -1 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if T == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aq != 0 {
		U = 0
		goto z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(L))) = S
	U = 1
z:
	u = U
	goto g
k:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, N, as, 16920040)
	a = m.M
	u = ar
	goto g
h:
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aA, 16900592)
	a = m.M
	f = l
	goto a
n:
	W = V
	goto o
p:
	o = W
	goto q
r:
	X = d
	goto s
t:
	w = n + d
	goto u
w:
	if Y != 0 {
		f = l
		goto a
	}
	af = b + 1
	if w != af {
		b = af
		x = x + 4
		goto v
	}
	goto h
x:
	if 2147483646 < uint32(b+1073741823) {
		goto A
	}
	av = 0
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	if q == av {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))) = ax + -1
	Fn2386(m, q)
	a = m.M
	r = q
C:
	aa = b >> 31
	*(*int32)(unsafe.Add(a, uint32(r+12))) = b ^ aa - aa
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(r+ab))) = int32(uint32(b)>>30)&2 | ab
	h = r
	goto b
A:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto D
	}
	az = Fn4493(m)
	a = m.M
	h = 0
	goto b
B:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		ay = Fn4493(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	Z = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = Z + 1
E:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	r = g
	goto C
D:
	ac = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	ad = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = ad + 1
F:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	y = e + 12
	z = b ^ ac - ac
G:
	*(*int32)(unsafe.Add(a, uint32(y))) = z & 1073741823
	ae = int32(uint32(z) >> 30)
	if ae != 0 {
		y = y + 4
		z = ae
		goto G
	}
	h = e
	goto b
}
func Fn2876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, C, c, f, s, k, b, t, l, n, u, D, E, v, F, o int32
	var g, G, d, j, H, p, w, I, J, K, x, y, q, z, L, N int32
	var e, A, O, r, h, P, B int32
	_, _, _, _ = I, J, L, N
	i = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	s = Fn2874(m, l0, l1, c+12, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = k & -2
	if l3 == i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(b == 19619644)
e:
	if b == 0 {
		r = i
		h = k
		goto b
	}
	t = 0
	if base.B2i32(l3 == t)|base.B2i32(b != 19619644) == t {
		r = i
		h = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	if s != 0 {
		goto f
	}
	l = -2147483647
g:
	if s != 0 {
		goto h
	}
	n = c + 8
i:
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if D&8 == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(u+28)))
	v = *(*int32)(unsafe.Add(a, uint32(b+E)))
	if v != 0 {
		goto k
	}
j:
	F = Fn889(m, f, b, n, l&3, 0)
	a = m.M
	A = F
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = A
	h = O
b:
	if h&1 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	B = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	m.G0 = c + 16
	return r
f:
	l = 2
	goto g
h:
	n = c + 4
	goto i
k:
	o = 0
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, n, l, o)
	a = m.M
	G = m.G0
	d = G - 64
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if H != 0 {
		e = 0
		goto a
	}
n:
	p = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	if b == p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	I = Fn4459(m, f, w, 16854222, d+16)
	a = m.M
	e = p
a:
	m.G0 = d + 64
	A = e
	goto l
m:
	if j == 0 {
		e = g
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if K == 0 {
		e = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	q = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if b == q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	L = Fn4489(m, f, z, 16794399, d+48)
	a = m.M
	e = q
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	J = Fn4459(m, f, w, 16854176, d)
	a = m.M
	e = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	N = Fn4489(m, f, z, 16794356, d+32)
	a = m.M
	e = q
	goto a
}
func Fn2880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, x, c, f, o, g, p, y, q, h, r, i, s, j int32
	var t, z, u, k, v, A, B, d, w, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if n < 1 {
		l = l0
		goto c
	}
	b = l0
	e = 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1+16+e<<2)))
	c = *(*int32)(unsafe.Add(a, uint32(x+4)))
	f = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if f == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if o < 1 {
		goto d
	}
	g = f + 16
	p = o
h:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y == c {
		d = b
		goto a
	}
	q = p + -1
	if q == 0 {
		goto d
	}
	g = g + 4
	p = q
	goto h
c:
	return l
i:
	l = d
	goto c
a:
	w = e + 1
	if w != n {
		b = d
		e = w
		goto f
	}
	goto i
d:
	i = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if i == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if s < 1 {
		goto b
	}
	j = i + 16
	t = s
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == b {
		goto e
	}
	u = t + -1
	if u == 0 {
		goto b
	}
	j = j + 4
	t = u
	goto k
g:
	h = b
l:
	if h == c {
		d = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if r != 0 {
		h = r
		goto l
	}
	if c == 19638760 {
		d = b
		goto a
	}
	goto d
e:
	d = c
	goto a
b:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, B, 16818065)
	a = m.M
	l = A
	goto c
j:
	k = c
m:
	if k == b {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if v != 0 {
		k = v
		goto m
	}
	if b == 19638760 {
		d = c
		goto a
	}
	goto b
	goto b
}
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var W, f, g, X, i, e, w, c, l, x, n, j, o, Y, y, p int32
	var z, k, Z, aa, ab, A, q, B, C, ac, D, E, ad, ae, af, F int32
	var ag, G, r, ah, H, ai, I, J, b, K, aj, L, N, s, O, P int32
	var t, ak, Q, al, R, S, am, u, h, T, v, U, V, d int32
	W = m.G0
	f = W - 16
	m.G0 = f
	if l3 == 0 {
		goto c
	}
	g = 0
	X = m.G0
	i = X - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(l3+172)))
	if e == g {
		b = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w < 1073741824 {
		goto h
	}
	c = e | 1
i:
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = 1
	if x < l {
		goto j
	}
	n = x
k:
	if n == 1 {
		goto d
	}
	j = e + 20
	o = 1
l:
	Y = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if l1 == Y {
		goto m
	}
	y = o + 1
	if n == y {
		goto d
	}
	j = j + 4
	o = y
	goto l
a:
	m.G0 = f + 16
	return d
c:
	if l0 == 0 {
		goto n
	}
	S = 0
	am = Fn2343(m, l0, l4, S, S)
	a = m.M
	d = am
	goto a
o:
	t = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if Q == t {
		R = t
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = al
p:
	if R != 0 {
		d = t
		goto a
	}
	goto c
q:
	if b == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l5 == 0 {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K+86))))
	if aj&2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	d = b
	goto a
b:
	m.G0 = i + 16
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	c = e
	goto i
f:
	Fn2323(m, c)
	a = m.M
	b = J
	goto b
d:
	if c&1 != 0 {
		b = g
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = g
		goto b
	}
	J = g
	goto f
j:
	n = l
	goto k
m:
	p = j
	z = o
r:
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if Z&2 == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = *(*int32)(unsafe.Add(a, uint32(k+180)))
	A = ab + -1
	q = aa + A*28
	B = q + 91548
	if 10 < uint32(A) {
		goto t
	}
	C = q + 97240
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	if ac == k {
		goto v
	}
	D = C
w:
	E = D + 16
x:
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	ae = Fn1954(m, ad, l4, i+12)
	a = m.M
	if ae == 0 {
		goto y
	}
	if c&1 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	F = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b = ag
	goto b
z:
	r = 0
	if c&1 != 0 {
		b = r
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		b = r
		goto b
	}
	J = r
	goto f
s:
	E = k + 132
	goto x
t:
	C = B
	goto u
v:
	D = B
	goto w
y:
	G = z + 1
	if G < l {
		p = p + 4
		z = G
		goto r
	}
	goto z
e:
	L = *(*int32)(unsafe.Add(a, uint32(K+136)))
	if L == 0 {
		d = b
		goto a
	}
	if l2 == l3 {
		goto A
	}
	N = l2
B:
	s = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, b, N, l3)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O <= 1073741823 {
		goto C
	}
	d = s
	goto a
A:
	N = 0
	goto B
C:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		d = s
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = s
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	u = 0
	h = Fn899(m, 19641952, f+8, 2, u)
	a = m.M
	if h == u {
		d = u
		goto a
	}
	T = 0
	v = Fn2343(m, h, l4, T, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		d = v
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = v
		goto a
	}
	Fn2323(m, h)
	a = m.M
	d = v
	goto a
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, y, b, z, A, n, B, C, e, o, f, p, d, q, r, s int32
	var t, g, h, u, v, i, w, x, j, k, c int32
	l = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	z = Fn2340(m, l1, l2, b+8)
	a = m.M
	if l <= z {
		goto d
	}
	c = -1
a:
	m.G0 = b + 16
	return c
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		c = l
		goto a
	}
	n = -1
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = Fn2340(m, B, l2, b+12)
	a = m.M
	if n < C {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = n
		goto a
	}
	f = -1
	p = o + f
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p == 0 {
		j = e
		k = f
		goto b
	}
	c = f
	goto a
b:
	Fn2323(m, j)
	a = m.M
	c = k
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r <= 1073741823 {
		goto g
	}
	c = 1
	goto a
f:
	g = Fn2344(m, q, d, 3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		c = g
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		c = g
		goto a
	}
	j = i
	k = g
	goto b
g:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = 1
	if s == 0 {
		j = d
		k = t
		goto b
	}
	c = t
	goto a
}
func Fn3092(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, r, b, c, s, t, u, v, w, i, x, j, y, k, g, l int32
	var z, n, A, o, B, C, D, E, F, e, f, p, q, d int32
	_, _ = w, F
	h = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = Fn2873(m, l0, 19699292, b+28)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == h {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = Fn4454(m, v, 16866031, b+16)
	a = m.M
	d = -1
a:
	m.G0 = b + 32
	return d
d:
	if c != 0 {
		goto e
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if j == i {
		k = i
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = y
f:
	if k != 0 {
		goto c
	}
	g = Fn2873(m, l0, 19701716, 0)
	a = m.M
	if g != 0 {
		goto g
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if n == l {
		o = l
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = A
h:
	if o != 0 {
		goto c
	}
	d = 1
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		d = e
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		d = e
		goto a
	}
	Fn2323(m, f)
	a = m.M
	d = e
	goto a
e:
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C != 19571784 {
		goto i
	}
	D = Fn2345(m, c)
	a = m.M
	e = D
	f = c
	goto b
g:
	B = Fn2345(m, g)
	a = m.M
	e = B
	f = g
	goto b
c:
	d = -1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = Fn4454(m, E, 16952733, b)
	a = m.M
	e = -1
	f = c
	goto b
}
func Fn3130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, c, J, K, L, l, N, O, P, n, o, p, Q, g, d, q int32
	var R, i, r, s, S, T, U, V, t, W, X, Y, e, u, v, b int32
	var w, Z, x, aa, y, ab, z, A, B, h, j, ac, C, ad, D, k int32
	var E, ae, F, af, G, ag, H, f int32
	_, _ = P, Y
	I = m.G0
	c = I - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J == 19637168 {
		goto i
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, L, 16900653)
	a = m.M
	f = K
a:
	m.G0 = c + 16
	return f
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l != 1 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 1
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[8]))
		P = Fn4454(m, O, 16914567, c)
		a = m.M
		f = N
		goto a
	}
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = m.G0
	g = Q - n
	m.G0 = g
	d = Fn509(m, o)
	a = m.M
	if d != 0 {
		goto j
	}
	b = -1
c:
	m.G0 = g + 16
	if b != -1 {
		goto k
	}
	w = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if x == w {
		y = w
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = aa
l:
	if y == 0 {
		goto d
	}
e:
	j = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if C == j {
		D = j
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ad
m:
	if D != 0 {
		f = j
		goto a
	}
	k = -1
f:
	E = 0
	ae = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, E)
	a = m.M
	if ae != -1 {
		goto n
	}
	F = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if G == F {
		H = F
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ag
o:
	if H != 0 {
		f = E
		goto a
	}
n:
	f = 19619644
	goto a
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if z == 0 {
		h = b
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		h = b
		goto g
	}
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if B < 0 {
		goto e
	}
	h = B + b
g:
	if h != -1 {
		k = h
		goto f
	}
	goto e
k:
	if -1 < b {
		k = b
		goto f
	}
	goto d
j:
	q = Fn1792(m, d)
	a = m.M
	if q != -1 {
		e = q
		goto h
	}
	R = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if r == R {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if s == 0 {
		goto b
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = Fn4470(m, s, T)
	a = m.M
	if U == S {
		goto b
	}
	Fn4460(m, i)
	a = m.M
	if p != 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if V&3 == 2 {
		goto q
	}
	t = 2147483647
r:
	e = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		b = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		b = e
		goto c
	}
	Fn2323(m, d)
	a = m.M
	b = e
	goto c
b:
	e = -1
	goto h
p:
	W = *(*int32)(unsafe.Add(a, uint32(o+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	Y = Fn4459(m, i, p, 16846570, g)
	a = m.M
	goto b
q:
	t = -2147483648
	goto r
}
func Fn3240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, c, b, d, i, j, k, l, n, h, Q, R, o, S, T, U int32
	var p, q, r, s, t, u, v, w, x, y, V, z, A, W, X, B int32
	var C, D, Y, E, Z, aa, F, G, ab, H, ac, I, f, J, K, L int32
	var N, ad, g, ae, af, ag, ah, O, ai, e int32
	_ = ai
	P = m.G0
	c = P - 48
	m.G0 = c
	if l3 != l4 {
		goto g
	}
	b = Fn2333(m, l1)
	a = m.M
	if b != 0 {
		goto h
	}
	e = -1
a:
	m.G0 = c + 48
	return e
g:
	L = -1
	N = 0
	ad = Fn3231(m, l1, l2, l3, l4, c+8, N, 62)
	a = m.M
	if ad == N {
		e = L
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch g + -37 {
	case 0, 32, 33, 34, 64, 65, 66, 73:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 67, 68, 69, 70, 71, 72:
		goto b
	default:
	}
	if g != 0 {
		goto b
	}
i:
	ae = Fn3238(m, l1, c+8, l0)
	a = m.M
	e = ae
	goto a
h:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d != 0 {
		goto j
	}
	f = 0
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = f
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = f
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if i&64 != 0 {
		h = 127
		goto k
	}
	j = 2
	k = int32(uint32(i)>>(uint(j)%32)) & 7
	if k == j {
		goto l
	}
	l = 1114111
m:
	if k == 1 {
		goto n
	}
	n = l
o:
	h = n
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Q) < uint32(h) {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d <= R-o {
		F = o
		goto d
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if T != 0 {
		goto e
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(U)
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r&64 != 0 {
		w = 127
		goto r
	}
	s = 2
	t = int32(uint32(r)>>(uint(s)%32)) & 7
	if t == s {
		goto s
	}
	u = 1114111
t:
	if t == 1 {
		goto u
	}
	v = u
v:
	w = v
r:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = w
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if x&32 == 0 {
		goto w
	}
	if x&64 != 0 {
		goto x
	}
	y = 28
y:
	z = b + y
z:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = z
	A = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if W != 0 {
		B = A
		C = A
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+16)))
	B = int32(uint32(X)>>2) & 7
	C = d
A:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = C
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	D = l0 + 20
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + d
	f = 0
	goto c
l:
	l = 65535
	goto m
n:
	n = 255
	goto o
f:
	f = I
	goto c
d:
	G = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3299(m, ab, F, b, G, d)
	a = m.M
	H = l0 + 20
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + d
	I = G
	goto f
e:
	E = -1
	Z = Fn3247(m, l0, d, h)
	a = m.M
	if Z == E {
		I = E
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = aa
	goto d
s:
	u = 65535
	goto t
u:
	v = 255
	goto v
w:
	V = *(*int32)(unsafe.Add(a, uint32(b+28)))
	z = V
	goto z
x:
	y = 20
	goto y
b:
	af = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(g+-33) < 95 {
		goto B
	}
	O = 17024867
C:
	ai = Fn4454(m, ah, O, c)
	a = m.M
	e = L
	goto a
B:
	O = 17024922
	goto C
}
func Fn3246(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, c, g, p, q, h, r, s, b, i, t, d, j, k int32
	var e, u, v, w int32
	var f int64
	if !(-1 < l0) {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, n, 16884362)
		a = m.M
		return l
	}
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	if g == o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = q + -1
	b = g
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 127
	if l0 == i {
		goto b
	}
	t = Fn3247(m, b, l0, 127)
	a = m.M
	if -1 < t {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	if u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))) = b
	return 0
c:
	h = Fn2579(m, 36)
	a = m.M
	if h != 0 {
		b = h
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn1228(m, r)
	a = m.M
	return s
b:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(w)
	return b
e:
	Fn2582(m, b)
	a = m.M
	return 0
}
func Fn3293(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, E, b, F, G, H, c, aj, d, e, I, f, J, K, L, g int32
	var ak, h, i, N, j, O, P, Q, k, al, l, n, R, o, S, T int32
	var U, p, am, q, r, V, s, W, X, Y, t, an, u, v, Z, w int32
	var aa, ab, ac, x, ao, y, z, ad, A, ae, af, ag, B, ap, C, D int32
	var aq, ah int32
	ai = 1
	if l0 == 0 {
		ah = ai
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b == 0 {
		d = E
		e = b
		goto b
	}
	if b != E&255 {
		d = E
		e = b
		goto b
	}
	F = l0 + 1
	G = 16795052
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if c == 0 {
		d = H
		e = c
		goto b
	}
	aj = 1
	if c == H&255 {
		F = F + aj
		G = G + aj
		goto i
	}
	d = H
	e = c
b:
	if e-d&255 == 0 {
		ah = ai
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 0 {
		h = I
		i = f
		goto c
	}
	if f != I&255 {
		h = I
		i = f
		goto c
	}
	J = l0 + 1
	K = 16895009
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if g == 0 {
		h = L
		i = g
		goto c
	}
	ak = 1
	if g == L&255 {
		J = J + ak
		K = K + ak
		goto j
	}
	h = L
	i = g
c:
	if i-h&255 != 0 {
		goto k
	}
	return 2
a:
	return ah
k:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		l = N
		n = j
		goto d
	}
	if j != N&255 {
		l = N
		n = j
		goto d
	}
	O = l0 + 1
	P = 16913576
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if k == 0 {
		l = Q
		n = k
		goto d
	}
	al = 1
	if k == Q&255 {
		O = O + al
		P = P + al
		goto l
	}
	l = Q
	n = k
d:
	if n-l&255 == 0 {
		return 3
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		q = R
		r = o
		goto e
	}
	if o != R&255 {
		q = R
		r = o
		goto e
	}
	S = l0 + 1
	T = 16892376
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if p == 0 {
		q = U
		r = p
		goto e
	}
	am = 1
	if p == U&255 {
		S = S + am
		T = T + am
		goto m
	}
	q = U
	r = p
e:
	if r-q&255 == 0 {
		return 4
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s == 0 {
		u = V
		v = s
		goto f
	}
	if s != V&255 {
		u = V
		v = s
		goto f
	}
	W = l0 + 1
	X = 16913537
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if t == 0 {
		u = Y
		v = t
		goto f
	}
	an = 1
	if t == Y&255 {
		W = W + an
		X = X + an
		goto n
	}
	u = Y
	v = t
f:
	if v-u&255 == 0 {
		return 5
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == 0 {
		y = Z
		z = w
		goto g
	}
	if w != Z&255 {
		y = Z
		z = w
		goto g
	}
	aa = l0 + 1
	ab = 16806748
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if x == 0 {
		y = ac
		z = x
		goto g
	}
	ao = 1
	if x == ac&255 {
		aa = aa + ao
		ab = ab + ao
		goto o
	}
	y = ac
	z = x
g:
	if z-y&255 == 0 {
		return 6
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A == 0 {
		C = ad
		D = A
		goto h
	}
	if A != ad&255 {
		C = ad
		D = A
		goto h
	}
	ae = l0 + 1
	af = 16913554
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if B == 0 {
		C = ag
		D = B
		goto h
	}
	ap = 1
	if B == ag&255 {
		ae = ae + ap
		af = af + ap
		goto p
	}
	C = ag
	D = B
h:
	if D-C&255 != 0 {
		goto q
	}
	aq = 7
r:
	ah = aq
	goto a
q:
	aq = 8
	goto r
}
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, aH, aI, aJ, N, d, O, P, Q, e, au, f, g, R, h, S int32
	var T, U, i, av, j, k, V, l, W, X, Y, n, aw, o, p, q int32
	var ax, ay, Z, r, aa, ab, ac, s, az, t, u, ad, v, ae, af, ag int32
	var w, aA, x, y, ah, z, ai, aj, ak, A, aB, B, C, al, D, am int32
	var an, ao, E, aC, F, G, ap, H, aq, ar, as, I, aD, J, K, aK int32
	var aL, b, aM, aN, at, aO, aE, aP, aQ, aR, c, aF, aG int32
	_ = aR
	if l0|l1 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[84])))
	if aH == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85])))
	if aI == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L+3724)))
	if aJ != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d == 0 {
		f = N
		g = d
		goto c
	}
	if d != N&255 {
		f = N
		g = d
		goto c
	}
	O = l0 + 1
	P = 16980460
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if e == 0 {
		f = Q
		g = e
		goto c
	}
	au = 1
	if e == Q&255 {
		O = O + au
		P = P + au
		goto l
	}
	f = Q
	g = e
c:
	if g-f&255 == 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h == 0 {
		j = R
		k = h
		goto d
	}
	if h != R&255 {
		j = R
		k = h
		goto d
	}
	S = l0 + 1
	T = 16980319
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if i == 0 {
		j = U
		k = i
		goto d
	}
	av = 1
	if i == U&255 {
		S = S + av
		T = T + av
		goto m
	}
	j = U
	k = i
d:
	if k-j&255 == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		o = V
		p = l
		goto e
	}
	if l != V&255 {
		o = V
		p = l
		goto e
	}
	W = l0 + 1
	X = 16873670
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if n == 0 {
		o = Y
		p = n
		goto e
	}
	aw = 1
	if n == Y&255 {
		W = W + aw
		X = X + aw
		goto n
	}
	o = Y
	p = n
e:
	if p-o&255 == 0 {
		goto b
	}
	q = Fn4105(m, l0)
	a = m.M
	if q != 0 {
		goto o
	}
	return -1
a:
	return 0
b:
	if l1 == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r == 0 {
		t = Z
		u = r
		goto f
	}
	if r != Z&255 {
		t = Z
		u = r
		goto f
	}
	aa = l1 + 1
	ab = 16795052
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if s == 0 {
		t = ac
		u = s
		goto f
	}
	az = 1
	if s == ac&255 {
		aa = aa + az
		ab = ab + az
		goto p
	}
	t = ac
	u = s
f:
	if u-t&255 == 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v == 0 {
		x = ad
		y = v
		goto g
	}
	if v != ad&255 {
		x = ad
		y = v
		goto g
	}
	ae = l1 + 1
	af = 16892376
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if w == 0 {
		x = ag
		y = w
		goto g
	}
	aA = 1
	if w == ag&255 {
		ae = ae + aA
		af = af + aA
		goto q
	}
	x = ag
	y = w
g:
	if y-x&255 == 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z == 0 {
		B = ah
		C = z
		goto h
	}
	if z != ah&255 {
		B = ah
		C = z
		goto h
	}
	ai = l1 + 1
	aj = 16913576
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if A == 0 {
		B = ak
		C = A
		goto h
	}
	aB = 1
	if A == ak&255 {
		ai = ai + aB
		aj = aj + aB
		goto r
	}
	B = ak
	C = A
h:
	if C-B&255 == 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 0 {
		F = al
		G = D
		goto i
	}
	if D != al&255 {
		F = al
		G = D
		goto i
	}
	am = l1 + 1
	an = 16895009
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if E == 0 {
		F = ao
		G = E
		goto i
	}
	aC = 1
	if E == ao&255 {
		am = am + aC
		an = an + aC
		goto s
	}
	F = ao
	G = E
i:
	if G-F&255 == 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H == 0 {
		J = ap
		K = H
		goto j
	}
	if H != ap&255 {
		J = ap
		K = H
		goto j
	}
	aq = l1 + 1
	ar = 16806748
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if I == 0 {
		J = as
		K = I
		goto j
	}
	aD = 1
	if I == as&255 {
		aq = aq + aD
		ar = ar + aD
		goto t
	}
	J = as
	K = I
j:
	if K-J&255 == 0 {
		goto a
	}
	aK = 0
	aL = m.G0
	b = aL - 16
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[88])))
	if l1 != 0 {
		goto u
	}
	at = 16795051
v:
	aO = Fn2030(m, aN, at, b+12)
	a = m.M
	if aO < 0 {
		c = aK
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aE != 0 {
		c = aE
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[89]))
	aR = Fn4454(m, aQ, 17023042, b)
	a = m.M
	c = aP
k:
	m.G0 = b + 16
	if c != 0 {
		goto w
	}
	return -1
o:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto b
	}
	Fn2323(m, q)
	a = m.M
	goto b
w:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
u:
	at = l1
	goto v
}
func Fn3386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, q, b, r, s, t, c, g, h, u, v, w, x, y, i int32
	var j, k, l, n, o, z, p, e int32
	d = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if q&16 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b&32 != 0 {
		goto d
	}
c:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn3310(m, 16861263)
	a = m.M
	if c == r {
		goto a
	}
	Fn4458(m, t, s, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	return -1
d:
	if l1 < 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < u {
		goto f
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, v, 16906276)
	a = m.M
	return -1
f:
	if f != 19646544 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 1 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x == -1 {
		goto g
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, y, 16927319)
	a = m.M
	return -1
g:
	i = b & 64
	if i != 0 {
		o = 127
		goto h
	}
	j = 2
	k = int32(uint32(b)>>(uint(j)%32)) & 7
	if k == j {
		goto i
	}
	l = 1114111
j:
	if k == 1 {
		goto k
	}
	n = l
l:
	o = n
h:
	if uint32(d) <= uint32(o) {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, z, 16906508)
	a = m.M
	return -1
i:
	l = 65535
	goto j
k:
	n = 255
	goto l
m:
	if i != 0 {
		goto n
	}
	p = 28
o:
	e = l0 + p
	switch int32(uint32(b)>>2)&7 + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e+l1<<2))) = d
	return 0
n:
	p = 20
	goto o
q:
	*(*uint16)(unsafe.Add(a, uint32(e+l1<<1))) = uint16(d)
	return 0
p:
	*(*uint8)(unsafe.Add(a, uint32(e+l1))) = uint8(d)
	return 0
}
func Fn3441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, j, k, K, l, n, d int32
	var o, p, e, q, r, L, s, t, N, u, v, f, g, h, w, x int32
	var y, z, A, i, c int32
	_, _ = F, J
	B = m.G0
	b = B - 32
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&16 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = Fn4454(m, E, 16951272, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 32
	return c
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
		I = *(*int32)(unsafe.Add(a, _consts[8]))
		J = Fn4454(m, I, 16951307, b+16)
		a = m.M
		c = -1
		goto a
	}
	if l0 == l1 {
		c = 1
		goto a
	}
	j = 0
	k = 8
	K = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	if K != l {
		c = j
		goto a
	}
	n = 16
	d = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	o = 2
	p = 7
	e = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	q = int32(uint32(e)>>(uint(o)%32)) & p
	if int32(uint32(d)>>(uint(o)%32))&p != q {
		c = j
		goto a
	}
	if e&32 == 0 {
		goto d
	}
	if e&64 != 0 {
		goto e
	}
	r = 28
f:
	s = l0 + r
g:
	if d&32 == 0 {
		goto h
	}
	if d&64 != 0 {
		goto i
	}
	t = 28
j:
	u = l1 + t
k:
	v = q * l
	f = 0
	if v == f {
		i = f
		goto b
	}
	g = s
	h = u
	w = v
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x != y {
		goto m
	}
	z = 1
	A = w + -1
	if A != 0 {
		g = g + z
		h = h + z
		w = A
		goto l
	}
	i = f
b:
	c = base.B2i32(i == 0)
	goto a
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = L
	goto g
e:
	r = 20
	goto f
h:
	N = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	u = N
	goto k
i:
	t = 20
	goto j
m:
	i = x - y
	goto b
}
func Fn3453(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, i, r, z, b, A, B, C, d, D, E, s, F, f int32
	var j, G, H, t, I, u, k, l, n, J, K, v, L, w, o, p int32
	var q, N, O, x, P, y, e int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == g {
		e = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = int32(uint32(h)>>2) & 7
	if h&32 == 0 {
		goto d
	}
	if h&64 != 0 {
		goto e
	}
	r = 28
f:
	b = l0 + r
g:
	switch i + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	d = C
c:
	if 1114111 < uint32(d) {
		s = 0
		goto j
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[91]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|d&127<<1)+uint32(_consts[92]))))
	s = E
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[93]))))
	if d == 95 {
		goto k
	}
	if F&1 == 0 {
		e = g
		goto a
	}
k:
	if c < 2 {
		e = 1
		goto a
	}
	switch i + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	o = 1
	p = b + 4
n:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1114111 < uint32(q) {
		x = 0
		goto o
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>6)&67108862)+uint32(_consts[91]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|q&127<<1)+uint32(_consts[92]))))
	x = O
o:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[94]))))
	if int32(uint32(P)>>9)&1 == 0 {
		e = o
		goto a
	}
	y = o + 1
	if c != y {
		o = y
		p = p + 4
		goto n
	}
b:
	e = c
a:
	return e
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = z
	goto g
e:
	r = 20
	goto f
i:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = B
	goto c
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = A
	goto c
m:
	k = 1
	l = b + 2
p:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if 1114111 < uint32(n) {
		v = 0
		goto q
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&67108862)+uint32(_consts[91]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<8|n&127<<1)+uint32(_consts[92]))))
	v = K
q:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(v<<4)+uint32(_consts[94]))))
	if int32(uint32(L)>>9)&1 == 0 {
		e = k
		goto a
	}
	w = k + 1
	if c != w {
		k = w
		l = l + 2
		goto p
	}
	goto b
l:
	f = i
r:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	if 1114111 < uint32(j) {
		t = 0
		goto s
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&67108862)+uint32(_consts[91]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<8|j&127<<1)+uint32(_consts[92]))))
	t = H
s:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[94]))))
	if int32(uint32(I)>>9)&1 == 0 {
		return f
	}
	u = f + 1
	if c != u {
		f = u
		goto r
	}
	goto b
	goto b
}
func Fn3539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, d, h, o, p, q, r, s, t, u, v, b, e, i, w int32
	var x, y, j, z, A, B, k, C, l, D, c, f int32
	_ = s
	n = m.G0
	g = 16
	d = n - g
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if o&g != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if t == 1 {
			b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
			e = b & 32
			switch int32(uint32(b)>>2)&7 + -1 {
			case 0:
				if e == 0 {
					x = *(*int32)(unsafe.Add(a, uint32(l0+28)))
					y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
					c = y
				} else {
					if b&64 != 0 {
						i = 20
					} else {
						i = 28
					}
					w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i))))
					c = w
				}
			case 1:
				if e == 0 {
					A = *(*int32)(unsafe.Add(a, uint32(l0+28)))
					B = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
					c = B
				} else {
					if b&64 != 0 {
						j = 20
					} else {
						j = 28
					}
					z = int32(*(*uint16)(unsafe.Add(a, uint32(l0+j))))
					c = z
				}
			default:
				if e == 0 {
					C = *(*int32)(unsafe.Add(a, uint32(l0+28)))
					l = C
				} else {
					if b&64 != 0 {
						k = 20
					} else {
						k = 28
					}
					l = l0 + k
				}
				D = *(*int32)(unsafe.Add(a, uint32(l)))
				c = D
			}
			*(*int32)(unsafe.Add(a, uint32(l1))) = c
			f = 1
		} else {
			u = 0
			v = *(*int32)(unsafe.Add(a, _consts[8]))
			Fn4467(m, v, 16876140)
			a = m.M
			f = u
		}
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = p
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[8]))
		s = Fn4454(m, r, 16830940, d)
		a = m.M
		f = q
	}
	m.G0 = d + 16
	return f
}
func Fn3615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, d, l, D, E, n, o, g, p, h, q, e, F, i, r int32
	var s, G, H, I, t, u, j, v, w, J, K, L, x, y, z, b int32
	var c, A, B, f int32
	k = 19620436
	if uint32(l2+-4) < 4294967294 {
		f = k
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C != 19648964 {
		f = k
		goto b
	}
	d = 1
	l = 12
	D = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = Fn2344(m, D, E, 2)
	a = m.M
	switch n + d {
	case 0:
		f = 0
		goto b
	case 1:
		b = d
		c = n
		goto a
	default:
	}
	o = 16
	g = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if p == 0 {
		goto f
	}
	h = 0
	if g == h {
		b = d
		c = h
		goto a
	}
	q = 8
	e = *(*int32)(unsafe.Add(a, uint32(p+q)))
	F = *(*int32)(unsafe.Add(a, uint32(g+q)))
	if e != F {
		b = d
		c = h
		goto a
	}
	if e < 1 {
		goto c
	}
	i = 16
	r = e
g:
	s = 16
	G = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	I = *(*int32)(unsafe.Add(a, uint32(H+i)))
	t = Fn597(m, G, I)
	a = m.M
	switch t + 1 {
	case 0:
		goto d
	case 1:
		z = t
		goto e
	default:
	}
	u = r + -1
	if u != 0 {
		i = i + 4
		r = u
		goto g
	}
	j = 16
	v = e
h:
	w = 16
	J = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	K = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	L = *(*int32)(unsafe.Add(a, uint32(K+j)))
	x = Fn597(m, J, L)
	a = m.M
	switch x + 1 {
	case 0:
		goto d
	case 1:
		z = x
		goto e
	default:
	}
	y = v + -1
	if y != 0 {
		j = j + 4
		v = y
		goto h
	}
c:
	b = 0
	c = 1
a:
	if l2 == 2 {
		goto i
	}
	A = b
j:
	if A != 0 {
		goto k
	}
	B = 19571624
l:
	return B
b:
	return f
d:
	f = 0
	goto b
e:
	b = 1
	c = z
	goto a
f:
	if g != 0 {
		b = d
		c = 0
		goto a
	}
	goto c
i:
	A = c
	goto j
k:
	B = 19571608
	goto l
}
func Fn3616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, Q, b, s, i, j, R, S, t, e, u, v, w, x, n, y int32
	var T, z, U, f, g, c, A, B, C, D, o, E, V, F, W, p int32
	var G, H, X, I, Y, Z, q, J, K, r, L, N, h, k, O, P int32
	var aa, d int32
	l = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if j == s {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36]))) = S + -1
	Fn2386(m, j)
	a = m.M
	e = j
e:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	n = e + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	y = e + -4
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | T&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l
	z = u + 3824
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	f = e
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		d = l
		goto a
	}
	g = 0
	c = Fn2863(m, 19634640, g)
	a = m.M
	if c == g {
		p = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	o = c + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	E = c + -4
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | V&3
	F = A + 3824
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	p = c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if p != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		d = g
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		d = g
		goto a
	}
	Fn2323(m, f)
	a = m.M
	d = g
a:
	m.G0 = b + 16
	return d
i:
	f = s
	goto f
d:
	t = Fn4588(m, 19608672)
	a = m.M
	if t == 0 {
		goto i
	}
	e = t
	goto e
h:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(X)
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	Y = Fn3605(m, b, l0)
	a = m.M
	if Y == I {
		goto j
	}
	Z = Fn3605(m, b, l1)
	a = m.M
	if Z != 0 {
		goto k
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto b
	}
	Fn2323(m, q)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto c
	}
	Fn2323(m, r)
	a = m.M
c:
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == h {
		d = h
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		d = h
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		d = h
		goto a
	}
	Fn2323(m, k)
	a = m.M
	d = h
	goto a
k:
	aa = Fn3606(m, b)
	a = m.M
	d = aa
	goto a
}
func Fn3853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, y, b, d, n, z, g, o, A, B, C, D, E, i, F int32
	var G, p, H, I, j, c, J, e, K, L, q, r, N, f, O, P int32
	var s, t, h, u, v, w, x int32
	_, _ = D, H
	if l1 == 0 {
		return 19619644
	}
	k = 16855291
	l = 0
	y = m.G0
	b = y - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(d+788)))
	if uint32(n) <= uint32(b) {
		i = l
		goto c
	}
	if uint32(b) < uint32(n+-16384) {
		i = l
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if uint32(b) < uint32(z) {
		goto h
	}
	g = d + 44
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	A = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	B = base.I32_div_s(A-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	D = Fn4459(m, d, C, 16832682, b+16)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E + -1
i:
	i = base.B2i32(o == 0)
c:
	m.G0 = b + 112
	if i != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+996)))
	j = 0
	c = Fn2865(m, I, j, j)
	a = m.M
	if c == j {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn3825(m, l0, J)
	a = m.M
	if e == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+676)))
	L = Fn2355(m, c, K, e)
	a = m.M
	if L == -1 {
		h = e
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn3825(m, l0, N)
	a = m.M
	if f == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+876)))
	P = Fn2355(m, c, O, f)
	a = m.M
	if P == -1 {
		h = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto g
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	return c
a:
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	G = base.I32_div_s(F-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	p = b + 32
	H = Fn9512(m, p, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
	goto b
d:
	goto b
	goto b
}
func Fn3959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, l, G, t, h, u, b, H, v, w, x, n, c, y, o, p int32
	var i, z, A, B, j, C, I, J, k, K, L, N, q, r, O, D int32
	var P, E, d, e, f, g, Q, s int32
	F = m.G0
	l = F - 32
	m.G0 = l
	if l3 != 0 {
		goto f
	}
	t = 0
g:
	if l3 != 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if uint32(l2+-1) < 5 {
		b = l1
		goto h
	}
b:
	h = 0
	u = Fn4625(m, l1, l2, h, l3, 19653004, 1, 5, h, h, l)
	a = m.M
	if u == h {
		s = h
		goto c
	}
	b = u
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	v = 0
	w = t + l2
	x = w + -1
	if x != 0 {
		goto i
	}
	n = 0
	d = v
	e = n
	f = n
	g = n
a:
	Q = Fn4802(m, H, e, f, g, d)
	a = m.M
	s = Q
c:
	m.G0 = l + 32
	return s
f:
	G = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = G
	goto g
i:
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if c == 0 {
		p = x
		goto d
	}
	y = w + -2
	if y != 0 {
		p = y
		goto d
	}
	o = 0
	d = o
	e = c
	f = o
	g = o
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i == 0 {
		B = p
		goto e
	}
	z = p + -1
	if z != 0 {
		B = z
		goto e
	}
	A = 0
	d = A
	e = c
	f = i
	g = A
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j == 0 {
		goto j
	}
	if uint32(B) < 2 {
		d = v
		e = c
		f = i
		g = j
		goto a
	}
j:
	C = 16
	I = *(*int32)(unsafe.Add(a, uint32(b+C)))
	J = m.G0
	k = J - C
	m.G0 = k
	K = Fn1789(m, I, k+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L == 0 {
		q = K
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, N, 16788227)
	a = m.M
	q = -1
k:
	m.G0 = k + 16
	if q != -1 {
		d = q
		e = c
		f = i
		g = j
		goto a
	}
	r = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if D == r {
		E = r
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = P
l:
	if E != 0 {
		s = r
		goto c
	}
	d = -1
	e = c
	f = i
	g = j
	goto a
}
func Fn3962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, B, C, d, h, i, j, k, l, n, o, p, q, r, s int32
	var D, t, E, u, g, F, G, v, H, w, I, x, J, y, f, z int32
	var A, c int32
	e = 0
	b = Fn591(m, l1)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+112)))
f:
	d = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == 0 {
		goto g
	}
	h = Fn2345(m, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	if -1 < h {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return c
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if t == s {
		u = s
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = E
i:
	if u == 0 {
		c = 19571608
		goto a
	}
	g = 0
	F = *(*int32)(unsafe.Add(a, _consts[95]))
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if v == g {
		w = g
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = H
j:
	I = Fn4470(m, w, F)
	a = m.M
	if I == 0 {
		c = g
		goto a
	}
	x = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	y = J + 88
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if f == x {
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
	c = 19571608
	goto a
e:
	n = 19571624
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = n
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 19571624
h:
	if h != 0 {
		goto f
	}
	goto e
	goto e
}
func Fn3963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, B, C, d, h, i, j, k, l, n, o, p, q, r, s int32
	var D, t, E, u, g, F, G, v, H, w, I, x, J, y, f, z int32
	var A, c int32
	e = 0
	b = Fn591(m, l1)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+112)))
f:
	d = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == 0 {
		goto g
	}
	h = Fn2345(m, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	if -1 < h {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return c
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if t == s {
		u = s
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = E
i:
	if u == 0 {
		c = 19571624
		goto a
	}
	g = 0
	F = *(*int32)(unsafe.Add(a, _consts[95]))
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if v == g {
		w = g
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = H
j:
	I = Fn4470(m, w, F)
	a = m.M
	if I == 0 {
		c = g
		goto a
	}
	x = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	y = J + 88
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if f == x {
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
	c = 19571624
	goto a
e:
	n = 19571608
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = n
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 19571608
h:
	if h == 0 {
		goto f
	}
	goto e
	goto e
}
func Fn4001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ad, z, d, A, ae, q, af, l, B, e, C, f, ag, ah, r int32
	var ai, aj, D, ak, al, E, am, an, F, G, s, H, I, t, J, u int32
	var ao, ap, K, L, n, N, O, P, Q, aq, ar, as, h, g, o, R int32
	var S, T, U, i, b, j, V, W, v, p, X, Y, Z, aa, w, ab int32
	var ac, x, y, c int32
	k = 0
	ad = m.G0
	z = 16
	d = ad - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	A = 1
	ae = m.G0
	q = ae - z
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	af = Fn4626(m, 16924697, l2, A, A)
	a = m.M
	if af != 0 {
		goto h
	}
	n = 0
c:
	m.G0 = q + 16
	if n == 0 {
		c = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != 0 {
		goto i
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if Q == O {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if aq != 0 {
		i = O
		goto b
	}
j:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, P, as, 16896653)
	a = m.M
	b = ar
e:
	if b == 0 {
		c = k
		goto a
	}
	j = Fn2349(m, b, 19721524)
	a = m.M
	if j != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		c = k
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	v = 0
	if W == v {
		x = b
		y = v
		goto d
	}
	c = v
a:
	m.G0 = d + 16
	return c
h:
	l = 1
	if l2 < l {
		n = l
		goto c
	}
	B = l2 & 3
	if uint32(l2) < 4 {
		H = 0
		I = d
		goto l
	}
	e = l1
	C = 0
	f = d
m:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	r = 4
	ai = *(*int32)(unsafe.Add(a, uint32(f+r)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+r)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	D = 8
	ak = *(*int32)(unsafe.Add(a, uint32(f+D)))
	al = *(*int32)(unsafe.Add(a, uint32(e+D)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	E = 12
	am = *(*int32)(unsafe.Add(a, uint32(f+E)))
	an = *(*int32)(unsafe.Add(a, uint32(e+E)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	F = 16
	G = f + F
	s = C + r
	if l2&2147483644 != s {
		e = e + F
		C = s
		f = G
		goto m
	}
	if B == 0 {
		n = l
		goto c
	}
	H = s
	I = G
l:
	t = l1 + H<<2
	J = B
	u = I
n:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	K = 4
	L = J + -1
	if L != 0 {
		t = t + K
		J = L
		u = u + K
		goto n
	}
	n = l
	goto c
b:
	b = i
	goto e
i:
	h = 0
	g = Fn1692(m, h)
	a = m.M
	if g == h {
		i = h
		goto b
	}
	o = Fn1709(m, g, N)
	a = m.M
	if o != 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		i = h
		goto b
	}
	Fn2323(m, g)
	a = m.M
	b = 0
	goto e
o:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	Fn2323(m, o)
	a = m.M
f:
	i = g
	goto b
d:
	Fn2323(m, x)
	a = m.M
	c = y
	goto a
k:
	p = Fn899(m, j, l1+4, l2+-1, l3)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
g:
	if p != 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		c = k
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	w = 0
	if aa == w {
		x = b
		y = w
		goto d
	}
	c = w
	goto a
p:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ab <= 1073741823) {
		c = b
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		c = b
		goto a
	}
	x = p
	y = b
	goto d
}
func Fn4127(m *base.Module, l0 int32) int32 {
	a := m.M
	var aB, aC, b, t, l, u, v, U, V, W, w, X, aD, Y, x, y int32
	var z, n, A, B, Z, aa, ab, C, ac, aE, ad, D, E, F, aF, g int32
	var e, aG, aH, aI, aJ, aK, aL, ae, af, ag, ah, G, ai, H, aj, ak int32
	var i, aM, aN, al, I, aO, c, o, aP, aQ, aR, p, aS, J, q, K int32
	var L, am, an, ao, N, ap, aT, aq, O, P, Q, aU, h, f, aV, aW int32
	var aX, aY, aZ, a0, ar, as, at, au, R, av, S, aw, ax, j, a1, a2 int32
	var ay, az, aA, T, a3, d, r, a4, a5, a6, s, a7, a8, a9, k int32
	_, _, _, _, _ = aH, aL, aW, a0, a9
	aB = 0
	aC = m.G0
	b = aC - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, _consts[96]))
	if t == l {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto o
	}
	v = t
p:
	if v != l {
		goto q
	}
	y = 1
j:
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, _consts[97]))
	if z == n {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if A != 0 {
		goto r
	}
	B = z
s:
	if B != n {
		goto t
	}
	E = 1
k:
	if E == 0 {
		goto u
	}
d:
	F = b + 44
	aF = m.G0
	g = aF - 32
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if e != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16799253
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	aH = Fn4454(m, aG, 16793923, g)
	a = m.M
	i = -1
a:
	m.G0 = g + 32
	if i < 0 {
		k = aB
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	al = 17010674
	I = 0
	aO = m.G0
	c = aO - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	o = Fn5126(m, al, I)
	a = m.M
	if o < I {
		p = I
		goto e
	}
	if o != 0 {
		goto w
	}
	p = 19619644
e:
	m.G0 = c + 16
	k = p
b:
	m.G0 = b + 48
	return k
u:
	aS = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	if J == q {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(J+172)))
	if K != 0 {
		goto y
	}
	L = J
z:
	if L != q {
		goto A
	}
	P = 1
l:
	if P == 0 {
		goto B
	}
x:
	Q = b + 44
	aU = m.G0
	h = aU - 32
	m.G0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if f != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16799253
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = Fn4454(m, aV, 16793923, h)
	a = m.M
	j = -1
c:
	m.G0 = h + 32
	if j < 0 {
		k = aS
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	ay = 17010674
	az = 16
	aA = b + az
	T = 0
	a3 = m.G0
	d = a3 - az
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	r = Fn5126(m, ay, T)
	a = m.M
	if r < T {
		s = T
		goto f
	}
	if r != 0 {
		goto D
	}
	s = 19619644
f:
	m.G0 = d + 16
	k = s
	goto b
g:
	y = x
	goto j
o:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if W < 1 {
		x = V
		goto g
	}
	w = u + 16
	X = W
E:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if aD == l {
		goto F
	}
	Y = X + -1
	if Y == 0 {
		x = V
		goto g
	}
	w = w + 4
	X = Y
	goto E
G:
	x = base.B2i32(l == 19638760)
	goto g
q:
	U = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if U != 0 {
		v = U
		goto p
	}
	goto G
F:
	y = 1
	goto j
h:
	E = D
	goto k
r:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ab < 1 {
		D = aa
		goto h
	}
	C = A + 16
	ac = ab
H:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE == n {
		goto I
	}
	ad = ac + -1
	if ad == 0 {
		D = aa
		goto h
	}
	C = C + 4
	ac = ad
	goto H
J:
	D = base.B2i32(n == 19638760)
	goto h
t:
	Z = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if Z != 0 {
		B = Z
		goto s
	}
	goto J
I:
	E = 1
	goto k
v:
	aI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+84)))
	if aJ&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = 16878777
		aK = *(*int32)(unsafe.Add(a, _consts[8]))
		aL = Fn4454(m, aK, 16834694, g+16)
		a = m.M
		i = -1
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
K:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if F|0 == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ah = 1
	if ah < ag {
		goto L
	}
	G = ah
M:
	if G < af {
		goto N
	}
	ai = af
O:
	if F == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
m:
	H = 0
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		i = H
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		i = H
		goto a
	}
	Fn2323(m, e)
	a = m.M
	i = H
	goto a
L:
	G = ag
	goto M
N:
	ai = G
	goto O
w:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	if o == 1 {
		aQ = Fn5127(m, c+8, c+4)
		a = m.M
		p = aQ
		goto e
	}
	aR = Fn5128(m, c+8, c+4, 0, o)
	a = m.M
	p = aR
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = Fn4454(m, a8, 16872883, b+32)
	a = m.M
	k = a7
	goto b
i:
	P = O
	goto l
y:
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if ao < 1 {
		O = an
		goto i
	}
	N = K + 16
	ap = ao
P:
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if aT == q {
		goto Q
	}
	aq = ap + -1
	if aq == 0 {
		O = an
		goto i
	}
	N = N + 4
	ap = aq
	goto P
R:
	O = base.B2i32(q == 19638760)
	goto i
A:
	am = *(*int32)(unsafe.Add(a, uint32(L+128)))
	if am != 0 {
		L = am
		goto z
	}
	goto R
Q:
	P = 1
	goto l
C:
	aX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+84)))
	if aY&134217728 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(h)+20)) = 16817289
		aZ = *(*int32)(unsafe.Add(a, _consts[8]))
		a0 = Fn4454(m, aZ, 16834694, h+16)
		a = m.M
		j = -1
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
S:
	as = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if Q|0 == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	au = 1
	if au < at {
		goto T
	}
	R = au
U:
	if R < as {
		goto V
	}
	av = as
W:
	if Q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av
n:
	S = 0
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		j = S
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		j = S
		goto c
	}
	Fn2323(m, f)
	a = m.M
	j = S
	goto c
T:
	R = at
	goto U
V:
	av = R
	goto W
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a4
	if r == 1 {
		a5 = Fn5127(m, d+8, d+4)
		a = m.M
		s = a5
		goto f
	}
	a6 = Fn5128(m, d+8, d+4, 0, r)
	a = m.M
	s = a6
	goto f
}
func Fn4217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, b, ao, h, ap, aq, ar, J, K, t, as, u, i, L, at, N int32
	var c, O, v, au, av, P, aw, Q, R, n, w, ax, j, ay, az, aA int32
	var S, T, x, aB, y, k, U, aC, V, d, W, z, aD, aE, X, aF int32
	var Y, Z, o, A, aG, l, aH, aI, aJ, aa, ab, B, aK, C, p, D int32
	var ac, aL, e, ad, E, aM, aN, ae, aO, af, ag, q, F, aP, G, r int32
	var aQ, ah, f, ai, H, aR, aS, aj, aT, ak, al, s, I, am, g int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd int64
	an = m.G0
	b = an - 64
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	h = Fn4236(m, ao, 19619644, 1)
	a = m.M
	if h != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		aq = *(*int32)(unsafe.Add(a, uint32(ap+728)))
		ar = Fn4234(m, aq, h)
		a = m.M
		J = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = K
			if K != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
		t = ar
	} else {
		t = -1
	}
	if 0 <= t {
		as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		u = *(*int32)(unsafe.Add(a, uint32(as+28)))
		aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
		aV = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
		i = -1
		L = b + 48
		at = m.G0
		N = 16
		c = at - N
		m.G0 = c
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
		O = u + 8
		aW = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(c))) = aW
		v = u + N
		au = *(*int32)(unsafe.Add(a, uint32(v)))
		av = Fn4148(m, c, au+1)
		a = m.M
		if av == i {
			w = i
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(O))) = P
			aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
			*(*int32)(unsafe.Add(a, uint32(u+12))) = aw
			Q = *(*int32)(unsafe.Add(a, uint32(v)))
			R = Q + 1
			*(*int32)(unsafe.Add(a, uint32(v))) = R
			if R == 0 {
				w = i
			} else {
				n = P + Q*44
				*(*int32)(unsafe.Add(a, uint32(n))) = 81
				*(*int32)(unsafe.Add(a, uint32(n+4))) = t
				aX = *(*int64)(unsafe.Add(a, uint32(L)))
				*(*int64)(unsafe.Add(a, uint32(n+8))) = aX
				aY = *(*int64)(unsafe.Add(a, uint32(L)+8))
				*(*int64)(unsafe.Add(a, uint32(n+16))) = aY
				w = 0
			}
		}
		m.G0 = c + 16
		if w == -1 {
			g = i
		} else {
			ax = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			j = Fn4236(m, ax, 19619644, 1)
			a = m.M
			if j != 0 {
				ay = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				az = *(*int32)(unsafe.Add(a, uint32(ay+728)))
				aA = Fn4234(m, az, j)
				a = m.M
				S = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < S {
				} else {
					T = S + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = T
					if T != 0 {
					} else {
						Fn2323(m, j)
						a = m.M
					}
				}
				x = aA
			} else {
				x = -1
			}
			if x < 0 {
				g = i
			} else {
				aB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				y = *(*int32)(unsafe.Add(a, uint32(aB+28)))
				aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
				a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
				k = -1
				U = b + 32
				aC = m.G0
				V = 16
				d = aC - V
				m.G0 = d
				*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
				W = y + 8
				a1 = *(*int64)(unsafe.Add(a, uint32(W)))
				*(*int64)(unsafe.Add(a, uint32(d))) = a1
				z = y + V
				aD = *(*int32)(unsafe.Add(a, uint32(z)))
				aE = Fn4148(m, d, aD+1)
				a = m.M
				if aE == k {
					A = k
				} else {
					X = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(W))) = X
					aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(y+12))) = aF
					Y = *(*int32)(unsafe.Add(a, uint32(z)))
					Z = Y + 1
					*(*int32)(unsafe.Add(a, uint32(z))) = Z
					if Z == 0 {
						A = k
					} else {
						o = X + Y*44
						*(*int32)(unsafe.Add(a, uint32(o))) = 81
						*(*int32)(unsafe.Add(a, uint32(o+4))) = x
						a2 = *(*int64)(unsafe.Add(a, uint32(U)))
						*(*int64)(unsafe.Add(a, uint32(o+8))) = a2
						a3 = *(*int64)(unsafe.Add(a, uint32(U)+8))
						*(*int64)(unsafe.Add(a, uint32(o+16))) = a3
						A = 0
					}
				}
				m.G0 = d + 16
				if A == -1 {
					g = k
				} else {
					aG = *(*int32)(unsafe.Add(a, uint32(l0+44)))
					l = Fn4236(m, aG, 19619644, 1)
					a = m.M
					if l != 0 {
						aH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						aI = *(*int32)(unsafe.Add(a, uint32(aH+728)))
						aJ = Fn4234(m, aI, l)
						a = m.M
						aa = *(*int32)(unsafe.Add(a, uint32(l)))
						if 1073741823 < aa {
						} else {
							ab = aa + -1
							*(*int32)(unsafe.Add(a, uint32(l))) = ab
							if ab != 0 {
							} else {
								Fn2323(m, l)
								a = m.M
							}
						}
						B = aJ
					} else {
						B = -1
					}
					if B < 0 {
						g = k
					} else {
						aK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						C = *(*int32)(unsafe.Add(a, uint32(aK+28)))
						a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
						a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
						*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
						p = -1
						D = 16
						ac = b + D
						aL = m.G0
						e = aL - D
						m.G0 = e
						*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
						ad = C + 8
						a6 = *(*int64)(unsafe.Add(a, uint32(ad)))
						*(*int64)(unsafe.Add(a, uint32(e))) = a6
						E = C + D
						aM = *(*int32)(unsafe.Add(a, uint32(E)))
						aN = Fn4148(m, e, aM+1)
						a = m.M
						if aN == p {
							F = p
						} else {
							ae = *(*int32)(unsafe.Add(a, uint32(e)))
							*(*int32)(unsafe.Add(a, uint32(ad))) = ae
							aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
							*(*int32)(unsafe.Add(a, uint32(C+12))) = aO
							af = *(*int32)(unsafe.Add(a, uint32(E)))
							ag = af + 1
							*(*int32)(unsafe.Add(a, uint32(E))) = ag
							if ag == 0 {
								F = p
							} else {
								q = ae + af*44
								*(*int32)(unsafe.Add(a, uint32(q))) = 81
								*(*int32)(unsafe.Add(a, uint32(q+4))) = B
								a7 = *(*int64)(unsafe.Add(a, uint32(ac)))
								*(*int64)(unsafe.Add(a, uint32(q+8))) = a7
								a8 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
								*(*int64)(unsafe.Add(a, uint32(q+16))) = a8
								F = 0
							}
						}
						m.G0 = e + 16
						if F == -1 {
							g = p
						} else {
							aP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
							G = *(*int32)(unsafe.Add(a, uint32(aP+28)))
							a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
							*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
							ba = *(*int64)(unsafe.Add(a, uint32(l1)))
							*(*int64)(unsafe.Add(a, uint32(b))) = ba
							r = -1
							aQ = m.G0
							ah = 16
							f = aQ - ah
							m.G0 = f
							*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
							ai = G + 8
							bb = *(*int64)(unsafe.Add(a, uint32(ai)))
							*(*int64)(unsafe.Add(a, uint32(f))) = bb
							H = G + ah
							aR = *(*int32)(unsafe.Add(a, uint32(H)))
							aS = Fn4148(m, f, aR+1)
							a = m.M
							if aS == r {
								I = r
							} else {
								aj = *(*int32)(unsafe.Add(a, uint32(f)))
								*(*int32)(unsafe.Add(a, uint32(ai))) = aj
								aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
								*(*int32)(unsafe.Add(a, uint32(G+12))) = aT
								ak = *(*int32)(unsafe.Add(a, uint32(H)))
								al = ak + 1
								*(*int32)(unsafe.Add(a, uint32(H))) = al
								if al == 0 {
									I = r
								} else {
									s = aj + ak*44
									*(*int32)(unsafe.Add(a, uint32(s))) = 50
									*(*int32)(unsafe.Add(a, uint32(s+4))) = 3
									bc = *(*int64)(unsafe.Add(a, uint32(b)))
									*(*int64)(unsafe.Add(a, uint32(s+8))) = bc
									bd = *(*int64)(unsafe.Add(a, uint32(b)+8))
									*(*int64)(unsafe.Add(a, uint32(s+16))) = bd
									I = 0
								}
							}
							m.G0 = f + 16
							if I == -1 {
								am = r
							} else {
								am = 0
							}
							g = am
						}
					}
				}
			}
		}
	} else {
		g = -1
	}
	m.G0 = b + 64
	return g
}
func Fn4252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, i, C, j, k, D, ah, q, E, ai, r, s, aj, c, t, ak int32
	var al, am, F, G, e, an, H, I, ao, J, ap, K, L, aq, N, O int32
	var P, ar, f, Q, R, S, l, n, u, g, T, U, as, v, at, V int32
	var au, w, x, h, av, d, W, aw, X, Y, y, Z, ax, z, aa, A int32
	var ab, ay, o, B, ac, ad, ae, af, b, p int32
	_ = aq
	ag = m.G0
	i = ag - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	C = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	k = *(*int32)(unsafe.Add(a, uint32(j+732)))
	D = 1
	switch l2 + C {
	case 0:
		goto n
	case 1:
		w = k
		x = D
		goto c
	case 2:
		goto o
	case 3:
		V = 744
		goto h
	case 4:
		goto p
	default:
		h = k
	}
i:
	av = m.G0
	d = av - 16
	m.G0 = d
	W = -1
	aw = Fn1954(m, h, l1, d+12)
	a = m.M
	if aw < 0 {
		b = W
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+8)))
	y = Fn1812(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	if y == 0 {
		b = W
		goto a
	}
	Z = -1
	ax = Fn1964(m, h, l1, y)
	a = m.M
	if Z < ax {
		o = Y
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		b = Z
		goto a
	}
	A = -1
	ab = aa + A
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	if ab == 0 {
		ae = z
		af = A
		goto k
	}
	b = A
a:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	if b == -1 {
		p = C
		goto d
	}
r:
	p = 0
d:
	m.G0 = i + 16
	return p
s:
	p = -1
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	h = w
	goto i
h:
	au = *(*int32)(unsafe.Add(a, uint32(j+V)))
	w = au
	x = 2
	goto c
p:
	V = 740
	goto h
b:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if at != 0 {
		h = k
		goto i
	}
	goto r
o:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(as+40)))
	if base.B2i32(uint32(v) < 7)&int32(base.Ui32(int32(89))>>(uint(v&255)%32))|base.B2i32(v == 5) != 0 {
		w = k
		x = D
		goto c
	}
	goto b
n:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(ah+40)))
	if base.B2i32(uint32(q) < 7)&int32(base.Ui32(int32(89))>>(uint(q&255)%32))|base.B2i32(q == 5) != 0 {
		E = 0
		*(*int32)(unsafe.Add(a, uint32(l3))) = E
		p = E
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	r = *(*int32)(unsafe.Add(a, uint32(ai+748)))
	s = i + 12
	aj = m.G0
	c = aj - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if t == 19614240 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if ak&536870912 != 0 {
		goto e
	}
	al = Fn2866(m, t, 19614240)
	a = m.M
	if al != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
l:
	m.G0 = c + 16
	if u == -1 {
		goto s
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if g != 19571608 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
u:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
	goto b
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if am != 19646544 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if F != -1 {
		P = F
		goto m
	}
v:
	G = Fn2347(m, l1)
	a = m.M
	if G != -1 {
		P = G
		goto m
	}
	e = Fn4477(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if an == H {
		goto w
	}
	Fn4456(m, e)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto l
m:
	ar = Fn1934(m, r, l1, P, c+12)
	a = m.M
	if ar != -3 {
		goto x
	}
	l = 0
	n = -1
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	u = n
	goto l
w:
	I = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if I != 19614240 {
		goto y
	}
	K = 17017318
	L = H
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	aq = Fn4454(m, L, K, c)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
	goto f
y:
	ao = Fn2866(m, I, 19614240)
	a = m.M
	if ao != 0 {
		goto A
	}
	J = 17017359
B:
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	K = J
	L = ap
	goto z
A:
	J = 17017318
	goto B
x:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		Q = 0
		l = Q
		n = Q
		goto g
	}
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		l = f
		n = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	l = f
	n = R
	goto g
t:
	if g == 0 {
		goto b
	}
	goto u
k:
	Fn2323(m, ae)
	a = m.M
	b = af
	goto a
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac <= 1073741823 {
		goto C
	}
	b = o
	goto a
q:
	ay = Fn1790(m, X)
	a = m.M
	o = ay
	goto j
C:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	if ad != 0 {
		b = o
		goto a
	}
	ae = B
	af = o
	goto k
}
func Fn4303(m *base.Module, l0 int32) {
	a := m.M
	var f, g, e, u, h, i, j, k, v, w, l, x, y, z, n, b int32
	var o, p, q, c, r, s, d, t, A, B, C int32
	f = 0
	g = -4
	e = l0 + g
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	h = u & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	l = w + 3824
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + -1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y & 1
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z == f {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	n = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	q = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	if 254 < uint32(t) {
		B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		C = *(*int32)(unsafe.Add(a, uint32(B+160)))
		m.T0[C].(func(*base.Module, int32))(m, l0)
		a = m.M
		return
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))) = l0
	return
}
func Fn4330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, e, f, D, E, k, l, g, n, o, F, G, p, q int32
	var d, r, H, c, s, t, u, v, w, h, x, I, y, J, z, A int32
	var B int32
	var C int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
c:
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	if f == j {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = E + -1
	Fn2386(m, f)
	a = m.M
	c = f
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c+16))) = C
	*(*int64)(unsafe.Add(a, uint32(c+8))) = C
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 1
f:
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	x = c + -4
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | I&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = b
	y = t + 3824
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	z = c
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return z
d:
	k = 19655200
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[101]))
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	if g&4 == l {
		q = n
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[103]))
	F = *(*int32)(unsafe.Add(a, uint32(o+16)))
	G = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = F + G
	q = n + p<<2 + (p+3)&-4 + 4
h:
	d = Fn4589(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = r + 1
i:
	Fn2386(m, d)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if H&4 == 0 {
		goto b
	}
	Fn2054(m, d, k)
	a = m.M
b:
	if d == 0 {
		z = j
		goto g
	}
	c = d
	goto e
}
func Fn4370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, h, b, l, c, n, o, D, E, p, F, d, i, q, e, G int32
	var H, j, r, s, t, u, v, k, w, I, J, K, L, N, O, x int32
	var f, y, z, A, B, g int32
	_ = L
	C = m.G0
	h = C - 16
	m.G0 = h
	b = Fn5102(m, l1, 6, 1)
	a = m.M
	if b != 0 {
		goto f
	}
	l = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = 16929077
	o = Fn9540(m, n)
	a = m.M
	if -1 < o {
		goto g
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, E, 16876201)
	a = m.M
	d = D
h:
	if d == 0 {
		goto b
	}
	i = Fn4461(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q != -5524 {
		goto i
	}
	Fn4479(m)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	j = H
c:
	Fn4458(m, l0, j, d)
	a = m.M
	Fn4486(m, l0, i)
	a = m.M
	if c == 0 {
		goto k
	}
	r = Fn4461(m, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
l:
	Fn1185(m, r, c)
	a = m.M
	Fn4451(m, l0, r)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		g = -1
		goto a
	}
	k = -1
	w = v + k
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w == 0 {
		A = k
		B = c
		goto d
	}
	g = k
a:
	m.G0 = h + 16
	return g
d:
	Fn2323(m, B)
	a = m.M
	g = A
	goto a
f:
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&8 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = Fn4454(m, K, 16959418, h)
	a = m.M
	f = -1
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		g = f
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		g = f
		goto a
	}
	A = f
	B = b
	goto d
g:
	p = 0
	F = Fn3308(m, n, o, 1, p, p)
	a = m.M
	d = F
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	if e == 0 {
		goto j
	}
	if i == 0 {
		j = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if G != e {
		j = e
		goto c
	}
	Fn4451(m, l0, i)
	a = m.M
	j = e
	goto c
m:
	N = Fn4364(m, l0, b, 8, 1758, l2)
	a = m.M
	if !(0 <= N) {
		f = -1
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O != 0 {
		goto n
	}
	x = -1
o:
	f = x
	goto e
n:
	x = 0
	goto o
}
func Fn4438(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, c, d, k, l, n, o, e, b, f, g, p, q, r, s int32
	var h int64
	i = *(*int32)(unsafe.Add(a, _consts[106]))
	if l1 != i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+3720)))
	c = j + 952
	if c == 0 {
		goto c
	}
	Fn4430(m, c)
	a = m.M
b:
	d = l1 + 5524
	if d != 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, l, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16890262
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792589
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
c:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, s, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16890373
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792589
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[107]))) = 0
	Fn4430(m, d)
	a = m.M
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	e = Fn4508(m, 16839384, o, n)
	a = m.M
	if e != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[105])))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[105]))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, q, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16890314
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792589
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[105]))) = e
	return
}
func Fn4567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, h, i, ad, ae, D, c, E, F, G, H, k, I, af, J int32
	var ag, b, j, K, l, d, ah, ai, L, aj, N, n, ak, al, o, O int32
	var p, P, q, e, am, an, Q, ao, R, r, ap, aq, s, S, t, T int32
	var u, f, ar, as, U, at, V, v, au, av, w, W, x, X, y, g int32
	var aw, ax, Y, ay, Z, z, az, aA, A, aa, ab, ac int32
	B = 0
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if i == C {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36]))) = ae + -1
	Fn2386(m, i)
	a = m.M
	c = i
l:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	k = c + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	I = c + -4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = B
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B
	J = E + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	b = c
m:
	if b == 0 {
		goto a
	}
	j = l0 + 3740
	if l1 != -1 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if j == K {
		goto o
	}
	l = K
p:
	d = l + 8
	if d == b {
		goto q
	}
	if d == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+84)))
	if ai&33554432 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	N = b + 8
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if aj <= n {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = n + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ak+n<<2))) = d
	o = 0
d:
	if o != 0 {
		goto b
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if j != O {
		l = O
		goto p
	}
o:
	p = l0 + 3756
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if p == P {
		goto t
	}
	q = P
u:
	e = q + 8
	if e == b {
		goto v
	}
	if e == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+84)))
	if an&33554432 == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = b + 8
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	if ao <= r {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = r + 1
	ap = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ap+r<<2))) = e
	s = 0
f:
	if s != 0 {
		goto b
	}
v:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if p != S {
		q = S
		goto u
	}
t:
	t = l0 + 3772
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if t != T {
		goto y
	}
	return b
a:
	return 0
z:
	b = C
	goto m
k:
	D = Fn4588(m, 19608672)
	a = m.M
	if D == 0 {
		goto z
	}
	c = D
	goto l
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
n:
	x = j + l1<<4
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if x != X {
		goto A
	}
	return b
c:
	Fn4503(m, 16937432, 569)
	a = m.M
	o = -1
	goto d
s:
	al = Fn1700(m, b, d)
	a = m.M
	o = al
	goto d
e:
	Fn4503(m, 16937432, 569)
	a = m.M
	s = -1
	goto f
x:
	aq = Fn1700(m, b, e)
	a = m.M
	s = aq
	goto f
y:
	u = T
B:
	f = u + 8
	if f == b {
		goto C
	}
	if f == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+84)))
	if as&33554432 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
D:
	at = *(*int32)(unsafe.Add(a, uint32(b+16)))
	V = b + 8
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	if at <= v {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = v + 1
	au = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(au+v<<2))) = f
	w = 0
h:
	if w != 0 {
		goto b
	}
C:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if t != W {
		u = W
		goto B
	}
	return b
g:
	Fn4503(m, 16937432, 569)
	a = m.M
	w = -1
	goto h
E:
	av = Fn1700(m, b, f)
	a = m.M
	w = av
	goto h
A:
	y = X
F:
	g = y + 8
	if g == b {
		goto G
	}
	if g == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+84)))
	if ax&33554432 == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
H:
	ay = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Z = b + 8
	z = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ay <= z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = z + 1
	az = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(az+z<<2))) = g
	A = 0
j:
	if A != 0 {
		goto b
	}
G:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if x != aa {
		y = aa
		goto F
	}
	return b
i:
	Fn4503(m, 16937432, 569)
	a = m.M
	A = -1
	goto j
I:
	aA = Fn1700(m, b, g)
	a = m.M
	A = aA
	goto j
}
func Fn4627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, g, k, x, y, z, A, d, B, f, l, n, b, c, C, D int32
	var o, E, F, G, H, I, J, p, q, h, r, s, t, i, j, K int32
	var L, u, v, e int32
	w = m.G0
	g = w - 16
	m.G0 = g
	k = 4
	x = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if y&k != 0 {
		goto b
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, A, 16900653)
	a = m.M
	e = z
a:
	m.G0 = g + 16
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = Fn4626(m, l1, d, l2, l3)
	a = m.M
	if B == 0 {
		e = 0
		goto a
	}
	f = 1
	if d < f {
		e = f
		goto a
	}
	l = d & 3
	if uint32(d) < 4 {
		r = 0
		s = l4
		goto c
	}
	n = 0
	b = l0 + 28
	c = l4
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b+-12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	o = 4
	E = *(*int32)(unsafe.Add(a, uint32(c+o)))
	F = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	H = *(*int32)(unsafe.Add(a, uint32(b+-4)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	p = 16
	q = c + p
	h = n + o
	if d&2147483644 != h {
		n = h
		b = b + p
		c = q
		goto d
	}
	if l == 0 {
		e = f
		goto a
	}
	r = h
	s = q
c:
	t = l
	i = r<<2 + l0 + 16
	j = s
e:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	u = 4
	v = t + -1
	if v != 0 {
		t = v
		i = i + u
		j = j + u
		goto e
	}
	e = f
	goto a
}
func Fn4675(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, E, i, F, G, l, n, d, o, p, b, q, r, s, t, u int32
	var v, j, w, H, x, I, y, z, e, A, k, f, B, J, g, C int32
	var h, D, K int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		goto d
	}
	h = 19731608
a:
	D = 12
	K = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	*(*int32)(unsafe.Add(a, uint32(h+D))) = K
	return h
d:
	E = 19658056
	if -1 < c {
		goto e
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	b = 0
f:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	if c < 1 {
		goto b
	}
	q = c << 2
	if q == 0 {
		goto b
	}
	base.MemoryFill(m, b+16, int32(0), q)
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = b + -4
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | H&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	x = s + 3824
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = I + y
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z < y {
		h = b
		goto a
	}
	e = 16
	A = r
	k = z
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		g = k
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		g = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = J
c:
	*(*int32)(unsafe.Add(a, uint32(b+e))) = f
	C = A + 1
	if C < g {
		e = e + 4
		A = C
		k = g
		goto g
	}
	h = b
	goto a
e:
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	G = *(*int32)(unsafe.Add(a, _consts[109]))
	l = 3
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	d = Fn4589(m, (F+G*c+l)&-4, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != i))<<(uint(l)%32))
	a = m.M
	if d == i {
		p = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = E
	o = *(*int32)(unsafe.Add(a, _consts[111]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = o + 1
i:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	p = d
h:
	b = p
	goto f
}
func Fn4753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, d, X, u, Y, Z, aa, e, v, w, f, x, y, n, ab, ac int32
	var ad, z, ae, A, af, ag, ah, g, h, ai, aj, ak, al, am, an, ao int32
	var o, B, C, i, j, ap, aq, D, c, E, F, G, H, p, I, ar int32
	var J, as, q, b, at, K, au, av, L, aw, N, r, ax, ay, s, O int32
	var az, aA, P, Q, aB, R, S, aC, aD, T, k, U, V, t, l, aE int32
	var aF int32
	_, _, _, _, _, _, _ = ag, ai, ak, al, am, an, ao
	W = m.G0
	d = W - 16
	m.G0 = d
	if l1 == 0 {
		goto i
	}
	X = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if Y == X {
		goto j
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	e = Fn3310(m, 16802336)
	a = m.M
	if e == Z {
		goto b
	}
	Fn4458(m, u, aa, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	l = -1
c:
	m.G0 = d + 16
	return l
i:
	aE = *(*int32)(unsafe.Add(a, _consts[52]))
	aF = Fn9480(m, aE)
	a = m.M
	Fn5228(m, aF, 1, 16899957, 16965275, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	x = *(*int32)(unsafe.Add(a, uint32(u+8)))
	y = x + 3852
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	if n == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ab <= f {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+f<<2)))
	if l0 != ad {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	z = 16899957
	ae = m.G0
	A = ae - 16
	m.G0 = A
	af = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if af != 0 {
		goto l
	}
	ag = 0
	ah = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(ah)
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	h = Fn9480(m, g)
	a = m.M
	ai = Fn5844(m, h, 17032012, 20)
	a = m.M
	aj = Fn9540(m, z)
	a = m.M
	ak = Fn5844(m, h, z, aj)
	a = m.M
	al = Fn5844(m, h, 17032206, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	am = Fn9572(m, g, 16931629, d)
	a = m.M
	an = Fn9492(m, 10, g)
	a = m.M
	ao = Fn9475(m, g)
	a = m.M
	o = 0
	Fn5228(m, h, o, o, o, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = *(*int32)(unsafe.Add(a, uint32(x+3852)))
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f < at {
		goto m
	}
	K = 19619644
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+84)))
	if av&33554432 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < L {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = L + 1
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	N = b + 8
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if aw <= r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = r + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ax+r<<2))) = K
	s = 0
g:
	if 0 <= s {
		goto a
	}
	l = -1
	goto c
k:
	B = 0
	C = 0
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if j == C {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36]))) = aq + -1
	Fn2386(m, j)
	a = m.M
	c = j
r:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	I = c + -4
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | ar&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = B
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B
	J = E + 3824
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	q = c
s:
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	if q != 0 {
		goto a
	}
	l = -1
	goto c
l:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = C
	goto s
q:
	D = Fn4588(m, 19608672)
	a = m.M
	if D == 0 {
		goto t
	}
	c = D
	goto r
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + 1
u:
	az = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&2 != 0 {
		goto v
	}
	if l0 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	if Q != 0 {
		goto d
	}
	Fn2323(m, l0)
	a = m.M
d:
	Fn4503(m, 16937432, 480)
	a = m.M
	t = -1
h:
	l = t
	goto c
n:
	Fn4503(m, 16937432, 569)
	a = m.M
	s = -1
	goto g
p:
	ay = Fn1700(m, b, K)
	a = m.M
	s = ay
	goto g
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if uint32(f) < uint32(aB) {
		goto w
	}
	if l0 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, l0)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, aC, 16906114)
	a = m.M
	t = -1
	goto h
w:
	aD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	T = aD + f<<2
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = l0
	if k == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	t = 0
	goto h
}
func Fn4775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, l, d, g, h, y, z, n, i, o, p, q, j, e int32
	var A, r, B, s, t, c, C, D, u, E, f, F, G, k int32
	var v int64
	_ = C
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, _consts[113]))
	if x != 0 {
		F = *(*int32)(unsafe.Add(a, _consts[52]))
		G = Fn9480(m, F)
		a = m.M
		Fn5228(m, G, 1, 16938763, 17020737, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = v
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		l = 2
		d = 0
		for {
			g = l + -1
			h = d + 8
			y = *(*int32)(unsafe.Add(a, uint32(b+d)))
			if y != 0 {
				l = g
				d = h
				continue
			}
			break
			break
		}
		if g == 1 {
			f = 0
		} else {
			k = 0
			z = *(*int32)(unsafe.Add(a, _consts[114]))
			n = k - g
			i = k
			o = d + k
			for {
				p = n + 1
				q = 8
				j = o + q
				e = i + q
				A = *(*int32)(unsafe.Add(a, uint32(z+i)))
				if A != 0 {
					n = p
					i = e
					o = j
					continue
				}
				break
				break
			}
			r = -1
			if 536870910 < uint32(p) {
				f = r
			} else {
				B = *(*int32)(unsafe.Add(a, _consts[115]))
				s = 1
				if uint32(s) < uint32(j) {
					t = j
				} else {
					t = s
				}
				c = Fn9583(m, B, t)
				a = m.M
				if c == 0 {
					f = r
				} else {
					C = 0
					D = *(*int32)(unsafe.Add(a, _consts[115]))
					u = *(*int32)(unsafe.Add(a, _consts[114]))
					if D == u {
					} else {
						if e == 0 {
						} else {
							base.MemoryCopy(m, c, u, e)
						}
					}
					if h == 0 {
					} else {
						base.MemoryCopy(m, c+e+-8, b, h)
					}
					E = 0
					*(*int32)(unsafe.Add(a, _consts[114])) = c
					*(*int32)(unsafe.Add(a, _consts[115])) = c
					f = E
				}
			}
		}
		m.G0 = b + 16
		return f
	}
}
func Fn4784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, f, l, F, g, G, H, I, J, K, L, n, o, N, b int32
	var O, P, d, p, q, r, s, t, Q, u, R, S, v, w, x, y int32
	var T, j, U, V, k, z, h, A, B, e, C, D, i int32
	_, _ = H, Q
	E = m.G0
	c = E - 16
	m.G0 = c
	f = Fn4013(m, l3, l2, l2)
	a = m.M
	if f != 0 {
		goto i
	}
	l = Fn4461(m, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(F+3848)))
	if g == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if G != 19611248 {
		goto k
	}
	H = Fn1979(m, g, l1, 0)
	a = m.M
	Fn4487(m, l)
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
	Fn2323(m, f)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(N+3848)))
	if b != 0 {
		goto m
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[116]))
	d = Fn3310(m, 16820272)
	a = m.M
	if d == O {
		goto a
	}
	Fn4458(m, l0, P, d)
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
	Fn2323(m, d)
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
	U = *(*int32)(unsafe.Add(a, _consts[117]))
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
	Fn2323(m, h)
	a = m.M
c:
	e = Fn3324(m, 16820298, c)
	a = m.M
	if e == 0 {
		goto d
	}
	Fn4458(m, l0, U, e)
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
	Fn2323(m, e)
	a = m.M
d:
	m.G0 = k + 16
	i = j
	goto b
j:
	Fn5245(m, 16795274, 16779219)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = Fn514(m, g, l1)
	a = m.M
	if -1 < I {
		goto g
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[29]))
	L = Fn4473(m, l0, K)
	a = m.M
	if L == J {
		goto g
	}
	Fn4460(m, l0)
	a = m.M
g:
	Fn4487(m, l)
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
	if t == 19611248 {
		goto p
	}
	if t != 19614240 {
		goto q
	}
p:
	Q = Fn1954(m, b, l1, s)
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
	Fn2323(m, b)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		i = x
		goto b
	}
	goto a
q:
	u = Fn506(m, b, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	if u != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	S = Fn4474(m, R)
	a = m.M
	if S == 0 {
		goto e
	}
	Fn4479(m)
	a = m.M
	goto e
}
func Fn4858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, D, j, b, E, l, F, G, g, H, n, h, o, I, p, J int32
	var q, K, L, N, r, s, O, t, P, u, v, Q, R, S, d, w int32
	var T, U, e, V, W, x, y, X, f, Y, z, A, B, k, C, c int32
	i = 0
	D = m.G0
	j = 16
	b = D - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	E = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	l = 4
	F = *(*int32)(unsafe.Add(a, uint32(E+l)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = G + j
	H = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	n = Fn5871(m, F, g, H+j, l1)
	a = m.M
	if n == i {
		h = -1
		o = 0
		I = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, uint32(I+88)))
		if p == o {
			q = o
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(p+4)))
			q = J
		}
		if q != 0 {
			c = h
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0+24)))
			L = *(*int32)(unsafe.Add(a, uint32(K)))
			N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			r = Fn5871(m, L, g, N+16, l1)
			a = m.M
			if r == 0 {
				s = 0
				O = *(*int32)(unsafe.Add(a, _consts[1]))
				t = *(*int32)(unsafe.Add(a, uint32(O+88)))
				if t == s {
					u = s
				} else {
					P = *(*int32)(unsafe.Add(a, uint32(t+4)))
					u = P
				}
				if u != 0 {
					c = h
				} else {
					v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
					Q = *(*int32)(unsafe.Add(a, uint32(v+4)))
					R = *(*int32)(unsafe.Add(a, uint32(v)))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
					*(*int32)(unsafe.Add(a, uint32(b))) = Q
					S = m.G0
					d = S - 48
					m.G0 = d
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
					w = d + 12
					Fn3245(m, w)
					a = m.M
					T = Fn3325(m, w, 17007920, b)
					a = m.M
					if -1 < T {
						U = Fn3264(m, d+12)
						a = m.M
						e = U
					} else {
						Fn3249(m, d+12)
						a = m.M
						e = 0
					}
					m.G0 = d + 48
					if e == 0 {
						c = h
					} else {
						V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
						W = *(*int32)(unsafe.Add(a, uint32(l0)))
						x = 0
						y = *(*int32)(unsafe.Add(a, _consts[1]))
						X = *(*int32)(unsafe.Add(a, _consts[117]))
						f = Fn4499(m, y, X, e, V, W, x)
						a = m.M
						if f == x {
						} else {
							Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
							Fn4458(m, y, Y, f)
							a = m.M
							z = *(*int32)(unsafe.Add(a, uint32(f)))
							if 1073741823 < z {
							} else {
								A = z + -1
								*(*int32)(unsafe.Add(a, uint32(f))) = A
								if A != 0 {
								} else {
									Fn2323(m, f)
									a = m.M
								}
							}
						}
						B = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < B {
							c = h
						} else {
							k = -1
							C = B + k
							*(*int32)(unsafe.Add(a, uint32(e))) = C
							if C != 0 {
								c = k
							} else {
								Fn2323(m, e)
								a = m.M
								c = k
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = r
				c = 1
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l3))) = n
		c = 2
	}
	m.G0 = b + 16
	return c
}
func Fn4872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, e, f, j, c, d, g, h, k int32
	var i int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 2147483647 {
		if -1 < l2 {
			e = Fn2583(m, l3)
			a = m.M
			if e != 0 {
				f = 4
				j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
				c = Fn2577(m, j, b<<2+f)
				a = m.M
				if c != 0 {
					if l2 < b {
						d = l2
					} else {
						d = b
					}
					if b <= l2 {
					} else {
						g = (b - d) << 2
						if g == 0 {
						} else {
							h = c + d<<2
							base.MemoryCopy(m, h+4, h, g)
						}
					}
					i = 0
					*(*int64)(unsafe.Add(a, uint32(l0))) = i
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
					*(*int32)(unsafe.Add(a, uint32(l1+4))) = c
					*(*int32)(unsafe.Add(a, uint32(c+d<<2))) = e
					k = *(*int32)(unsafe.Add(a, uint32(l1)))
					*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
					return
				}
				Fn2578(m, e)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786615
				*(*int32)(unsafe.Add(a, uint32(l0))) = 1
				return
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786615
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16984490
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786615
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786615
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn4918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, E, b, F, e, G, f, H, q, g, I, i, c, r, s, t int32
	var u, j, v, w, x, k, y, z, J, d, A, B, C, K, l, n int32
	var o, D, h int32
	p = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	if l1&3 == p {
		c = l1
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F != 0 {
		goto d
	}
	A = l1 - l1
e:
	B = Fn3394(m, l1, A, b+12, b+8, 0, 1)
	a = m.M
	if B != -2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16838319
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	h = p
c:
	m.G0 = b + 16
	return h
f:
	if -1 < B {
		goto g
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = C
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16835071
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	h = C
	goto c
b:
	A = d - l1
	goto e
a:
	r = c + -5
	s = c + -4
h:
	t = 4
	u = r + t
	j = s + t
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = j
		goto h
	}
	x = u
	k = j
i:
	y = 1
	z = x + y
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J != 0 {
		x = z
		k = k + y
		goto i
	}
	d = z
	goto b
d:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if G == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H == 0 {
		d = f
		goto b
	}
	q = 3
	g = l1 + q
	if g&q == 0 {
		c = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I == 0 {
		d = g
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = K<<2 + 4
	n = Fn9578(m, l)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		Fn2578(m, o)
		a = m.M
		D = 0
		*(*int32)(unsafe.Add(a, uint32(l0+364))) = D
		*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16835071
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
		h = D
		goto c
	}
	if l == 0 {
		goto j
	}
	base.MemoryCopy(m, n, o, l)
j:
	Fn2578(m, o)
	a = m.M
	h = n
	goto c
}
func Fn5128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aG, aH, f, g, aI, aJ, y, z, k, e, A, B, C, D, E int32
	var l, F, aK, G, aL, b, n, o, H, h, c, I, p, aM, J, K int32
	var L, aN, i, N, O, P, Q, R, q, S, T, U, V, W, X, aO int32
	var r, Y, Z, aa, ab, ac, ad, s, ae, af, ag, ah, ai, aj, aP, ak int32
	var al, t, am, an, ao, d, ap, u, aQ, aq, ar, as, aR, j, at, au int32
	var av, aw, ax, v, ay, az, aA, aB, aC, aD, aS, w, aE, aF int32
	x = 0
	if l3 < x {
		ao = x
		goto g
	}
	if l3 != 0 {
		goto u
	}
	b = 19731580
b:
	if b == 0 {
		goto v
	}
	if l3 == 0 {
		goto h
	}
	n = b + 16
	o = 1 - l3
w:
	H = Fn5127(m, l0, l1)
	a = m.M
	if H != 0 {
		goto x
	}
	h = 0 - o
	c = Fn2792(m, h)
	a = m.M
	if h < 1 {
		goto i
	}
	if c == 0 {
		goto y
	}
	I = h
	p = c + 16
z:
	aM = Fn4477(m)
	a = m.M
	J = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, aM)
	a = m.M
	if J == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J
A:
	K = I + -1
	if K != 0 {
		I = K
		p = p + 4
		goto z
	}
i:
	if c == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	T = l2 & 255
	if S == T {
		Z = q
		goto j
	}
	U = q
	V = S
B:
	W = V & 255
	X = W + -32
	if 26 < uint32(X) {
		goto C
	}
	if int32(1)<<(uint(X)%32)&67112961 != 0 {
		goto k
	}
C:
	if W == 9 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aO, 16800391)
	a = m.M
D:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab == 0 {
		goto l
	}
a:
	return 0
l:
	Fn2323(m, b)
	a = m.M
	goto a
v:
	d = Fn2792(m, l3)
	a = m.M
	if l3 < 1 {
		goto m
	}
	if d == 0 {
		goto E
	}
	ap = l3
	u = d + 16
F:
	aQ = Fn4477(m)
	a = m.M
	aq = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, aQ)
	a = m.M
	if aq == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
G:
	ar = ap + -1
	if ar != 0 {
		ap = ar
		u = u + 4
		goto F
	}
m:
	if d == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	az = l2 & 255
	if ay == az {
		aF = v
		goto n
	}
	aA = v
	aB = ay
H:
	aC = aB & 255
	aD = aC + -32
	if 26 < uint32(aD) {
		goto I
	}
	if int32(1)<<(uint(aD)%32)&67112961 != 0 {
		goto o
	}
I:
	if aC == 9 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aS, 16800391)
	a = m.M
J:
	return 0
g:
	return ao
u:
	if !(-1 < l3) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(l3) {
		goto K
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	f = aH + l3<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if g == aG {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = aJ + -1
	Fn2386(m, g)
	a = m.M
	k = g
L:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	e = k
M:
	A = l3 << 2
	if A == 0 {
		goto N
	}
	base.MemoryFill(m, e+16, int32(0), A)
N:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	F = e + -4
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | aK&3
	G = B + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	b = e
	goto b
q:
	b = 0
	goto b
O:
	z = Fn4493(m)
	a = m.M
	if z != 0 {
		e = z
		goto M
	}
	goto q
p:
	y = Fn4590(m, 19637168, l3)
	a = m.M
	if y != 0 {
		k = y
		goto L
	}
	goto q
K:
	if 536870907 < uint32(l3) {
		goto O
	}
	goto p
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	af = l2 & 255
	if ae == af {
		an = s
		goto r
	}
	ag = s
	ah = ae
P:
	ai = ah & 255
	aj = ai + -32
	if 26 < uint32(aj) {
		goto Q
	}
	if int32(1)<<(uint(aj)%32)&67112961 != 0 {
		goto s
	}
Q:
	if ai == 9 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aP, 16800391)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto a
	}
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	ac = 1
	ad = o + ac
	if ad != ac {
		n = n + 4
		o = ad
		goto w
	}
	goto h
y:
	L = h
R:
	aN = Fn4477(m)
	a = m.M
	i = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, aN)
	a = m.M
	if i == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
e:
	P = L + -1
	if P != 0 {
		L = P
		goto R
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + base.B2i32(l2 != 0)
	goto D
S:
	Z = r
	goto j
k:
	r = U + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Y != T {
		U = r
		V = Y
		goto B
	}
	goto S
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = an + base.B2i32(l2 != 0)
	ao = b
	goto g
T:
	an = t
	goto r
s:
	t = ag + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if am != af {
		ag = t
		ah = am
		goto P
	}
	goto T
E:
	as = l3
U:
	aR = Fn4477(m)
	a = m.M
	j = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, aR)
	a = m.M
	if j == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	av = as + -1
	if av != 0 {
		as = av
		goto U
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF + base.B2i32(l2 != 0)
	goto J
t:
	aF = w
	goto n
o:
	w = aA + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aE != az {
		aA = w
		aB = aE
		goto H
	}
	goto t
	goto t
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, s, G, ai, j, t, aj, d, k, ak, H, n, I, al, J int32
	var K, L, e, am, N, O, P, Q, an, o, ao, R, u, ap, v, S int32
	var f, p, aq, T, U, g, w, ar, q, V, l, as, W, x, c, at int32
	var y, X, au, Y, av, z, aw, ax, ay, A, h, Z, r, B, az, aa int32
	var aA, aB, ab, aC, ac, ad, ae, C, af, D, E, F, i, ag int32
	_, _, _, _, _, _ = ak, aq, as, au, ax, aB
	ah = base.I32_rem_u_s(l0, int32(257))
	b = ah << 4
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if s != 0 {
		goto k
	}
	G = 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = G
	if s == 0 {
		goto b
	}
	ai = m.G0
	j = ai - 80
	m.G0 = j
	t = j + 4
	Fn5152(m, t)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	d = aj
c:
	if d&1 != 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	ak = base.B2i32(k == d)
	if k == d {
		goto n
	}
	H = k
o:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = H
	if k == d {
		goto p
	}
	J = k
q:
	d = J
	goto c
k:
	G = s
	goto l
b:
	K = b + 19661044
	L = K
r:
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	if e == K {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+-80)))
	if am != l0 {
		L = e
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = 4
	P = e + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = Q
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(e+8))) = uint8(an)
	o = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	R = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = R
	u = e + -84
	if u == o {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, l2, ap, base.B2i32(R != 0))
	a = m.M
	S = o
	f = u
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	aq = base.B2i32(p == 1)
	if p == 1 {
		goto t
	}
	T = p
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = T
	if p == 1 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if U&1 == 0 {
		goto f
	}
	g = U
v:
	w = g & -2
	if w == 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if q == g {
		goto x
	}
	V = q
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = V
	if q != g {
		x = q
		goto g
	}
	Fn5155(m, w+4)
	a = m.M
e:
	if S != 0 {
		goto a
	}
	c = f + 8
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at&15 != 0 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto A
	}
	X = 10
B:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	if y == 0 {
		goto C
	}
z:
	au = Fn9359(m, c, 0)
	a = m.M
C:
	Y = f + 80
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
	z = f + 32
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if aw != 0 {
		goto D
	}
	ax = Fn9356(m, z, 1)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	B = r & 128
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = r & 15
	if aa != 0 {
		goto E
	}
	D = 0
	E = 0
i:
	F = f + 12
F:
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i == i {
		goto G
	}
	ag = i
H:
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	if i != i {
		goto F
	}
	if aa == 0 {
		goto j
	}
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = 0
j:
	if az != 0 {
		goto I
	}
	if -1 < i {
		goto a
	}
I:
	Fn9345(m, F, 1, B^128)
	a = m.M
a:
	return
p:
	Fn5153(m, t)
	a = m.M
	m.G0 = j + 80
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if n == d {
		goto J
	}
	I = n
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = I
	*(*int32)(unsafe.Add(a, uint32(j))) = d & -2
	if n != d {
		J = n
		goto q
	}
L:
	al = Fn5154(m, t, -1)
	a = m.M
	if al != 0 {
		goto L
	}
	goto c
n:
	H = d | 1
	goto o
J:
	I = j | 1
	goto K
d:
	v = 0
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, l2, v, v)
	a = m.M
	S = 1
	f = v
	goto s
t:
	T = 0
	goto u
f:
	Fn5245(m, 16782568, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto f
g:
	if x&1 != 0 {
		g = x
		goto v
	}
	goto M
w:
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	as = base.B2i32(l == g)
	if l == g {
		goto N
	}
	W = l
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = W
	if l == g {
		goto e
	}
	x = l
	goto g
x:
	V = ar
	goto y
N:
	W = 0
	goto O
A:
	X = y
	goto B
D:
	ay = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ay == 0 {
		goto h
	}
	A = f + 40
P:
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	if h == h {
		goto Q
	}
	Z = h
R:
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	if h != h {
		goto P
	}
	Fn9345(m, A, 1, 0)
	a = m.M
	goto h
Q:
	Z = h + 1
	goto R
E:
	aA = *(*int32)(unsafe.Add(a, _consts[120]))
	if aA == 19951440 {
		goto S
	}
	aB = Fn9334(m, 19951440)
	a = m.M
S:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, _consts[121]))
	if ab&1073741823 != aC {
		goto a
	}
	if r&3 != 1 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ac != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac + -1
		goto a
	}
T:
	if B == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = f + 24
U:
	ad = ab << 1 & (r << 29) >> 31 & 2147483647
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	af = 19951440
	if C == 19951512 {
		D = ad
		E = af
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C+-4))) = ae
	D = ad
	E = af
	goto i
G:
	ag = D
	goto H
}
func Fn5188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, g int32
	var h, i int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch j + -2 {
	case 0:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
		b = 0
		*(*int32)(unsafe.Add(a, uint32(l0+36))) = b
		*(*int64)(unsafe.Add(a, uint32(l0+12))) = 4294967297
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
		h = -1
		*(*int64)(unsafe.Add(a, uint32(l0+28))) = h
		*(*int64)(unsafe.Add(a, uint32(l0+20))) = h
	case 1:
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3
		*(*int32)(unsafe.Add(a, uint32(l0+36))) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0+20))) = i
		*(*int64)(unsafe.Add(a, uint32(l0+4))) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(l0+28))) = 1
		*(*int64)(unsafe.Add(a, uint32(l0+12))) = i
	default:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = c
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = c
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = -1
		*(*int64)(unsafe.Add(a, uint32(l0+32))) = 4294967295
		*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if d == -1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == -1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == -1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if g == -1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0+32))) = g
	}
	return
}
func Fn5262(m *base.Module, l0 int32) {
	a := m.M
	var n int64
	var f, F, o, p, c, j, d, g, q, r, k, h, l, s, t, e int32
	var u, v, w, x, y, b, G, i, z, A, B, C, D, E int32
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	f = Fn3310(m, 16811200)
	a = m.M
	if f != 0 {
		goto i
	}
	c = 0
j:
	if c == 0 {
		goto k
	}
	j = 0
	d = Fn3310(m, 16851753)
	a = m.M
	if d == j {
		b = j
		goto a
	}
	g = Fn3310(m, 16865454)
	a = m.M
	if g != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		b = j
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	k = 0
	if r == k {
		y = k
		goto e
	}
	b = k
a:
	if b == 0 {
		goto c
	}
	G = Fn2354(m, c, 16865454, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != -1 {
		goto m
	}
	if 1073741823 < i {
		goto c
	}
	z = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16865434
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16865411
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto b
	}
n:
	Fn2323(m, c)
	a = m.M
	return
b:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16865434
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16865411
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
i:
	F = Fn4799(m, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto f
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	c = F
	goto j
m:
	if 1073741823 < i {
		goto g
	}
	C = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		goto n
	}
	goto b
e:
	Fn2323(m, d)
	a = m.M
	b = y
	goto a
l:
	h = Fn4799(m, d)
	a = m.M
	if h != 0 {
		goto o
	}
	e = 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		b = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		b = e
		goto a
	}
	y = e
	goto e
o:
	l = Fn2349(m, h, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		e = l
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		e = l
		goto d
	}
	Fn2323(m, h)
	a = m.M
	e = l
	goto d
}
func Fn5348(m *base.Module) int32 {
	a := m.M
	var ak, j, t, B, k, al, u, C, am, D, e, E, an, l, ao, F int32
	var h, v, G, ap, n, aq, H, I, i, ar, g, as, w, at, au, av int32
	var x, aw, ax, J, o, ay, az, K, L, aA, aB, aC, y, N, O, aD int32
	var b, aE, c, P, z, Q, R, S, T, d, p, aF, U, A, V, W int32
	var X, aG, aH, q, aI, Y, Z, f, r, aa, ab, ac, ad, ae, aJ, af int32
	var aK, aL, aM, aN, s, ag, ah, ai, aO, aP, aQ, aR int32
	var aj, aS int64
	_, _, _, _, _, _, _, _, _, _, _, _ = al, am, an, ao, ap, aq, aw, aI, aJ, aL, aM, aP
	ak = 0
	j = *(*int32)(unsafe.Add(a, _consts[123]))
	if j != 0 {
		goto g
	}
	t = Fn2575(m, 8)
	a = m.M
	if t == 0 {
		goto a
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = aj
	B = 0
	k = Fn2575(m, 4)
	a = m.M
	if k == B {
		I = B
		goto b
	}
	al = 920
	u = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if u != 0 {
		goto h
	}
	C = 1
i:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(C)
	if u == 0 {
		goto j
	}
	am = Fn5057(m, 19666088, -1, 0)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, _consts[125]))
	if D == 0 {
		goto k
	}
	e = D
l:
	aS = *(*int64)(unsafe.Add(a, uint32(e+3648)))
	if aj == aS {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+3644)))
	if E != 0 {
		e = E
		goto l
	}
k:
	an = 920
	l = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	ao = base.B2i32(l == 1)
	if l == 1 {
		goto m
	}
	F = l
n:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(F)
	if l == 1 {
		goto d
	}
	Fn5083(m, 19666088)
	a = m.M
d:
	Fn2578(m, k)
	a = m.M
	i = 0
o:
	Fn2578(m, t)
	a = m.M
	if i == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	g = Fn5298(m, ar, 4)
	a = m.M
	if g == 0 {
		goto p
	}
	as = m.G0
	w = as - 16
	m.G0 = w
	at = *(*int32)(unsafe.Add(a, _consts[126]))
	if at != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = 1
	au = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if au != 0 {
		goto q
	}
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(av)
q:
	x = 19666336
	aw = Fn9331(m, x)
	a = m.M
	ax = Fn9332(m, x, 19551284)
	a = m.M
	if ax != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = x
e:
	J = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	m.G0 = w + 16
	o = g + 16
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay | 2
	*(*int32)(unsafe.Add(a, uint32(g+108))) = J
	az = 0
	K = *(*int32)(unsafe.Add(a, _consts[123]))
	if K == az {
		goto r
	}
	L = K + 16
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aA & -9
r:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = g
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aC | 8
	*(*int32)(unsafe.Add(a, uint32(g+100))) = aB
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	N = y + 114852
	O = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129]))) = O + -1
	if O != 1 {
		goto s
	}
	aD = m.G0
	b = aD - 16
	m.G0 = b
	aE = base.I32_rem_u_s(N, int32(257))
	c = aE << 4
	P = c + 19661040
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	if z != 0 {
		goto t
	}
	Q = 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = Q
	R = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if z == 0 {
		goto v
	}
	Fn5060(m, P)
	a = m.M
v:
	S = c + 19661044
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	if T == S {
		goto w
	}
	d = T
x:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+-80)))
	if aF != N {
		goto y
	}
	U = 4
	A = d + U
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(p+U))) = V
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	X = 8
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b + X
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
y:
	if p != S {
		d = p
		goto x
	}
w:
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	aI = base.B2i32(q == 1)
	if q == 1 {
		goto z
	}
	Y = q
A:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = Y
	if q == 1 {
		goto B
	}
	Fn5061(m, P)
	a = m.M
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == b+8 {
		goto C
	}
	f = Z
D:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = 4
	ab = f + aa
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(r+aa))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = r
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	ae = f + -76
	aJ = Fn9358(m, ae)
	a = m.M
	af = f + -4
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
	aL = Fn9349(m, f+-52)
	a = m.M
	aM = Fn9362(m, ae)
	a = m.M
	if r != b+8 {
		f = r
		goto D
	}
C:
	m.G0 = b + 16
s:
	Fn2578(m, i)
	a = m.M
	s = g
E:
	if s != 0 {
		goto F
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aQ = *(*int32)(unsafe.Add(a, _consts[52]))
	aR = Fn9480(m, aQ)
	a = m.M
	Fn5228(m, aR, 1, 16892271, 16932312, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = Fn9187(m, 9999999)
	a = m.M
	goto a
f:
	ai = ah + 100
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
	return ag
g:
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == aN {
		ag = ak
		ah = j
		goto f
	}
	s = j
	goto E
b:
	i = I
	goto o
h:
	C = u
	goto i
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	if h == -1 {
		goto G
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	if v == h {
		goto H
	}
	G = v
I:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))) = G
	if v != h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e
G:
	ap = 920
	n = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	aq = base.B2i32(n == 1)
	if n == 1 {
		goto J
	}
	H = n
K:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(H)
	if n == 1 {
		goto L
	}
	Fn5083(m, 19666088)
	a = m.M
L:
	if h == -1 {
		goto d
	}
	I = k
	goto b
m:
	F = 0
	goto n
H:
	G = h + 1
	goto I
J:
	H = 0
	goto K
t:
	Q = z
	goto u
z:
	Y = 0
	goto A
M:
	ag = 1
	ah = s
	goto f
F:
	Fn5299(m, s)
	a = m.M
	goto M
}
func Fn5349(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, h, B, k, o, C, p, b, q, D, i, E, r, s, t, e int32
	var c, F, u, f, l, v, G, j, H, w, x, y, g, d, I, z int32
	var A int32
	var J, K int64
	_, _, _, _, _, _, _, _ = B, C, D, E, F, G, H, I
	n = 0
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = Fn2575(m, 4)
	a = m.M
	if h == n {
		A = n
		goto b
	}
	B = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if k != 0 {
		goto g
	}
	o = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(o)
	if k == 0 {
		goto i
	}
	C = Fn5057(m, 19666088, -1, 0)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, _consts[125]))
	if p == 0 {
		goto j
	}
	b = p
k:
	K = *(*int64)(unsafe.Add(a, uint32(b+3648)))
	if J == K {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+3644)))
	if q != 0 {
		b = q
		goto k
	}
j:
	D = 920
	i = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	E = base.B2i32(i == 1)
	if i == 1 {
		goto l
	}
	r = i
m:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(r)
	if i == 1 {
		goto a
	}
	s = 19666088
	t = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if t&1 == 0 {
		goto d
	}
	e = t
n:
	if e&2 == 0 {
		goto o
	}
	Fn5157(m, s, 1905, s)
	a = m.M
a:
	Fn2578(m, h)
	a = m.M
	return 0
b:
	return A
g:
	o = k
	goto h
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if f == -1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if l == f {
		goto q
	}
	v = l
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = v
	if l != f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
p:
	G = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	H = base.B2i32(j == 1)
	if j == 1 {
		goto s
	}
	w = j
t:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(w)
	if j == 1 {
		goto e
	}
	x = 19666088
	y = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if y&1 == 0 {
		goto f
	}
	g = y
u:
	if g&2 == 0 {
		goto v
	}
	Fn5157(m, x, 1905, x)
	a = m.M
e:
	if f == -1 {
		goto a
	}
	A = h
	goto b
l:
	r = 0
	goto m
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto d
o:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	F = base.B2i32(c == e&255)
	if c == e&255 {
		goto x
	}
	u = c
y:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(u)
	if c == e&255 {
		goto a
	}
	if c&1 != 0 {
		e = c
		goto n
	}
	goto w
x:
	u = 0
	goto y
q:
	v = f + 1
	goto r
s:
	w = 0
	goto t
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto f
v:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	I = base.B2i32(d == g&255)
	if d == g&255 {
		goto A
	}
	z = d
B:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(z)
	if d == g&255 {
		goto e
	}
	if d&1 != 0 {
		g = d
		goto u
	}
	goto z
A:
	z = 0
	goto B
}
func Fn5394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, u, k, B, v, af, q, ag, ah, ai, aj, ak, al, am, an, C int32
	var ao, w, ap, aq, D, b, ar, c, l, E, as, at, f, au, av, aw int32
	var ax, x, ay, az, F, aA, aB, aC, aD, aE, aF, aG, aH, G, aI, aJ int32
	var aK, aL, d, n, H, aM, aN, g, aO, aP, aQ, aR, y, aS, aT, I int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, J, a2, K, L, r, a3, e, o int32
	var N, a4, a5, h, a6, a7, a8, a9, z, ba, bb, O, bc, bd, be, bf int32
	var bg, bh, bi, bj, P, bk, bl, bm, Q, R, bn, p, bo, bp, bq, s int32
	var br, S, T, i, bs, U, V, t, W, X, Y, Z, j, bt, bu, bv int32
	var aa, ab, bw, A, ac, ad int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ak, as, au, aw, ax, ay, aA, aB, aC, aF, aG, aH, aI, aK, aM, aO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aR, aS, aU, aV, aW, aZ, a0, a1, a2, a4, a6, a8, a9, ba, bc
	_, _, _, _, _, _, _, _, _ = bd, be, bh, bi, bj, bk, bm, br, bv
	ae = m.G0
	u = 16
	k = ae - u
	m.G0 = k
	B = 19721924
	v = k + 12
	af = m.G0
	q = af - u
	m.G0 = q
	ag = *(*int32)(unsafe.Add(a, _consts[131]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = Fn4454(m, aj, 17030080, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	w = -1
i:
	m.G0 = q + 16
	if -1 < w {
		goto l
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aq + 88
	b = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	ar = m.G0
	c = ar - 80
	m.G0 = c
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
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(l) < 256 {
		goto a
	}
	if l == -842150451 {
		goto a
	}
	if l == -572662307 {
		goto a
	}
	if l == -33686019 {
		goto a
	}
	if uint32(l) < 4294967040 {
		goto m
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	as = Fn9489(m, E, 17035940, c)
	a = m.M
	G = E
n:
	aI = Fn9475(m, G)
	a = m.M
	m.G0 = c + 80
	aJ = *(*int32)(unsafe.Add(a, _consts[52]))
	aK = Fn9501(m, 17033923, 16, 1, aJ)
	a = m.M
	aL = m.G0
	d = aL - 80
	m.G0 = d
	if uint32(b) < 256 {
		goto b
	}
	if b == -842150451 {
		goto b
	}
	if b == -572662307 {
		goto b
	}
	if b == -33686019 {
		goto b
	}
	if 4294967039 < uint32(b) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(n) < 256 {
		goto b
	}
	if n == -842150451 {
		goto b
	}
	if n == -572662307 {
		goto b
	}
	if n == -33686019 {
		goto b
	}
	if uint32(n) < 4294967040 {
		goto o
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	H = *(*int32)(unsafe.Add(a, _consts[52]))
	aM = Fn9489(m, H, 17035940, d)
	a = m.M
	J = H
p:
	a2 = Fn9475(m, J)
	a = m.M
	m.G0 = d + 80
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
	m.G0 = k + 16
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if r != 0 {
		goto q
	}
	a3 = m.G0
	e = a3 - 80
	m.G0 = e
	if uint32(l1) < 256 {
		goto d
	}
	if l1 == -842150451 {
		goto d
	}
	if l1 == -572662307 {
		goto d
	}
	if l1 == -33686019 {
		goto d
	}
	if 4294967039 < uint32(l1) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(o) < 256 {
		goto d
	}
	if o == -842150451 {
		goto d
	}
	if o == -572662307 {
		goto d
	}
	if o == -33686019 {
		goto d
	}
	if uint32(o) < 4294967040 {
		goto r
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	N = *(*int32)(unsafe.Add(a, _consts[52]))
	a4 = Fn9489(m, N, 17035940, e)
	a = m.M
	P = N
s:
	bk = Fn9475(m, P)
	a = m.M
	m.G0 = e + 80
	bl = *(*int32)(unsafe.Add(a, _consts[52]))
	bm = Fn9501(m, 17033923, 16, 1, bl)
	a = m.M
	goto c
k:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, uint32(am+8)))
	C = *(*int32)(unsafe.Add(a, uint32(an+3840)))
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = al
		goto i
	}
	ao = Fn1954(m, C, B, v)
	a = m.M
	w = ao
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	at = 0
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	au = Fn9489(m, f, 17034038, c+64)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = av
	aw = Fn9489(m, f, 17035056, c+48)
	a = m.M
	ax = Fn9475(m, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	ay = Fn9489(m, f, 17034060, c+32)
	a = m.M
	if x == at {
		F = 16965554
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(x+12)))
	F = az
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	aA = Fn9489(m, f, 17033830, c+16)
	a = m.M
	aB = Fn9501(m, 17032190, 18, 1, f)
	a = m.M
	aC = Fn9475(m, f)
	a = m.M
	aD = Fn5348(m)
	a = m.M
	aE = Fn4477(m)
	a = m.M
	aF = Fn2332(m, l1, f, 0)
	a = m.M
	aG = Fn9475(m, f)
	a = m.M
	Fn4456(m, aE)
	a = m.M
	Fn5351(m, aD)
	a = m.M
	aH = Fn9492(m, 10, f)
	a = m.M
	G = f
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b
	aN = 0
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	aO = Fn9489(m, g, 17034038, d+64)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aP
	aQ = Fn9489(m, g, 17035056, d+48)
	a = m.M
	aR = Fn9475(m, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	aS = Fn9489(m, g, 17034060, d+32)
	a = m.M
	if y == aN {
		I = 16965554
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y+12)))
	I = aT
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	aU = Fn9489(m, g, 17033830, d+16)
	a = m.M
	aV = Fn9501(m, 17032190, 18, 1, g)
	a = m.M
	aW = Fn9475(m, g)
	a = m.M
	aX = Fn5348(m)
	a = m.M
	aY = Fn4477(m)
	a = m.M
	aZ = Fn2332(m, b, g, 0)
	a = m.M
	a0 = Fn9475(m, g)
	a = m.M
	Fn4456(m, aY)
	a = m.M
	Fn5351(m, aX)
	a = m.M
	a1 = Fn9492(m, 10, g)
	a = m.M
	J = g
	goto p
q:
	if r != 19619644 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[56])) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, 19619644)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l1
	a5 = 0
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	a6 = Fn9489(m, h, 17034038, e+64)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a7
	a8 = Fn9489(m, h, 17035056, e+48)
	a = m.M
	a9 = Fn9475(m, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	ba = Fn9489(m, h, 17034060, e+32)
	a = m.M
	if z == a5 {
		O = 16965554
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z+12)))
	O = bb
w:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	bc = Fn9489(m, h, 17033830, e+16)
	a = m.M
	bd = Fn9501(m, 17032190, 18, 1, h)
	a = m.M
	be = Fn9475(m, h)
	a = m.M
	bf = Fn5348(m)
	a = m.M
	bg = Fn4477(m)
	a = m.M
	bh = Fn2332(m, l1, h, 0)
	a = m.M
	bi = Fn9475(m, h)
	a = m.M
	Fn4456(m, bg)
	a = m.M
	Fn5351(m, bf)
	a = m.M
	bj = Fn9492(m, 10, h)
	a = m.M
	P = h
	goto s
v:
	bn = m.G0
	p = bn - 16
	m.G0 = p
	if l2 == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	if bp&1073741824 == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bq != 19851308 {
		goto e
	}
	s = Fn1181(m, l1)
	a = m.M
	if s != 0 {
		goto x
	}
	br = Fn1182(m, l1, l2)
	a = m.M
e:
	i = Fn4821(m, 16873147, 16863940)
	a = m.M
	if i == 0 {
		goto f
	}
	bs = Fn2373(m, i)
	a = m.M
	if bs != 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = r
	j = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	if j != 0 {
		goto z
	}
	Fn4479(m)
	a = m.M
z:
	bt = Fn5397(m, p+8, l1)
	a = m.M
	if -1 < bt {
		goto A
	}
	Fn4479(m)
	a = m.M
	Fn2320(m, l1)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[52]))
	bv = Fn9501(m, 17033923, 16, 1, bu)
	a = m.M
A:
	if j == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	bw = Fn1434(m, r)
	a = m.M
	if -1 < bw {
		goto g
	}
	Fn4479(m)
	a = m.M
g:
	m.G0 = p + 16
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	if ad != 0 {
		goto c
	}
	Fn2323(m, A)
	a = m.M
	goto c
x:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, s)
	a = m.M
	goto e
y:
	t = Fn903(m, i, l1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto j
	}
	Fn2323(m, i)
	a = m.M
j:
	if t == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto g
	}
	Fn2323(m, t)
	a = m.M
	goto g
}
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, s, b, t, h, u, v, w, i, j, k, l, n, c, f, g int32
	var o, p, x, d, q, r int32
	if l2 != 0 {
		s = *(*int32)(unsafe.Add(a, _consts[1]))
		b = *(*int32)(unsafe.Add(a, uint32(s+8)))
		t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))))
		h = 3
		u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))))
		v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))))
		w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))))
		i = t<<(uint(h)%32) | u
		j = 9
		k = v<<(uint(h)%32) | w
	} else {
		e = 7
		i = e
		j = e
		k = e
	}
	l = l1 + -1
	if l < 1 {
	} else {
		if l3&384 != 0 {
			n = 2
		} else {
			n = 3
		}
		c = 0
		for {
			f = l0 + c<<1
			g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[136]))))
			if g != 70 {
			} else {
				p = f + 1
				x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
				if x&255 == 0 {
				} else {
					*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(n)
				}
			}
			if o == 0 {
				q = c
			} else {
				switch g + -74 {
				case 0:
					d = k
				default:
					d = j
				case 25, 26, 27, 28:
					d = 21845
				case 54:
					d = i
				}
				*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(d)
				q = c + o
			}
			r = q + 1
			if r < l {
				c = r
				continue
			}
			break
			break
		}
	}
	return
}
func Fn5728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, D, t, E, u, h, F, G, i, c, H, I, J, v, K, w int32
	var x, L, N, O, y, P, ai, Q, z, A, B, aj, ak, d, al, am int32
	var an, R, ao, b, ap, aq, j, ar, as, at, k, S, au, T, av, U int32
	var V, aw, ax, l, ay, az, aA, C, aB, n, W, aC, aD, aE, o, X int32
	var aF, e, Y, Z, p, aa, aG, ab, aH, ac, aI, q, ad, aJ, aK, aL int32
	var r, ae, aM, f, af, ag, s, g int32
	_ = ao
	ah = m.G0
	D = 16
	t = ah - D
	m.G0 = t
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	u = l1 + D
	if u == 0 {
		goto g
	}
	if l2 != 0 {
		goto g
	}
	if E == 4 {
		i = u
		goto q
	}
g:
	h = 0
	F = 4
	G = Fn4625(m, u, E, l2, h, 19851560, F, F, h, h, t)
	a = m.M
	if G == h {
		g = h
		goto a
	}
	i = G
q:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	H = 4
	I = i + H
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	v = *(*int32)(unsafe.Add(a, uint32(J+H)))
	if v == 19605132 {
		b = J
		goto h
	}
	K = 19605132
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto r
	}
	x = v
s:
	if x != K {
		goto t
	}
	A = 1
i:
	B = *(*int32)(unsafe.Add(a, uint32(I)))
	if A != 0 {
		b = B
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[137]))
	ak = m.G0
	d = ak - 16
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	if B != 19619644 {
		goto u
	}
	R = 16896318
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17028321
	*(*int32)(unsafe.Add(a, uint32(d))) = 16873147
	ao = Fn4454(m, al, 16823403, d)
	a = m.M
	m.G0 = d + 16
	g = 0
a:
	m.G0 = t + 16
	return g
h:
	ap = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aq = m.G0
	j = aq - 16
	m.G0 = j
	ar = Fn1789(m, ap, j+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as == 0 {
		k = ar
		goto w
	}
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, at, 16788227)
	a = m.M
	k = -1
w:
	m.G0 = j + 16
	if k != -1 {
		goto j
	}
	S = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if T == S {
		U = S
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = av
x:
	if U == 0 {
		goto j
	}
	g = 0
	goto a
b:
	A = z
	goto i
r:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if O < 1 {
		z = N
		goto b
	}
	y = w + 16
	P = O
y:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai == K {
		goto z
	}
	Q = P + -1
	if Q == 0 {
		z = N
		goto b
	}
	y = y + 4
	P = Q
	goto y
A:
	z = 0
	goto b
t:
	L = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if L != 0 {
		x = L
		goto s
	}
	goto A
z:
	A = 1
	goto i
u:
	am = *(*int32)(unsafe.Add(a, uint32(B+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	R = an
	goto v
j:
	V = 12
	aw = *(*int32)(unsafe.Add(a, uint32(i+V)))
	ax = m.G0
	l = ax - 16
	m.G0 = l
	ay = Fn1789(m, aw, l+V)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if az == 0 {
		C = ay
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aA, 16788227)
	a = m.M
	C = -1
B:
	m.G0 = l + 16
	if C == -1 {
		goto C
	}
	aB = m.G0
	n = aB - 16
	m.G0 = n
	if c == 19619644 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if W == 19851308 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = Fn4454(m, aD, 17026416, n)
	a = m.M
	p = aE
c:
	m.G0 = n + 16
	g = p
	goto a
C:
	aa = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aG+88)))
	if ab == aa {
		ac = aa
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aH
E:
	if ac == 0 {
		goto F
	}
	g = 0
	goto a
G:
	e = Fn4588(m, 19851308)
	a = m.M
	if e != 0 {
		goto H
	}
	p = 0
	goto c
d:
	Fn4503(m, 16938136, 86)
	a = m.M
	p = 0
	goto c
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aF == 19605132 {
		goto G
	}
	goto d
k:
	if b == 0 {
		goto d
	}
	o = 0
	X = 1
	goto l
D:
	if c == 0 {
		goto k
	}
	if b == 0 {
		goto d
	}
	o = c
	X = 0
	goto l
H:
	if X != 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
m:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = o
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = C
	*(*int32)(unsafe.Add(a, uint32(e+16))) = k
	*(*int32)(unsafe.Add(a, uint32(e+12))) = b
	Fn4583(m, e)
	a = m.M
	p = e
	goto c
F:
	aI = m.G0
	q = aI - 16
	m.G0 = q
	if c == 19619644 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ad == 19851308 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = Fn4454(m, aK, 17026416, q)
	a = m.M
	s = aL
e:
	m.G0 = q + 16
	g = s
	goto a
K:
	f = Fn4588(m, 19851308)
	a = m.M
	if f != 0 {
		goto L
	}
	s = 0
	goto e
f:
	Fn4503(m, 16938136, 86)
	a = m.M
	s = 0
	goto e
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aM == 19605132 {
		goto K
	}
	goto f
n:
	if b == 0 {
		goto f
	}
	r = 0
	ae = 1
	goto o
J:
	if c == 0 {
		goto n
	}
	if b == 0 {
		goto f
	}
	r = c
	ae = 0
	goto o
L:
	if ae != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
p:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = r
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+16))) = k
	*(*int32)(unsafe.Add(a, uint32(f+12))) = b
	Fn4583(m, f)
	a = m.M
	s = f
	goto e
}
func Fn5793(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var u, v, b, w, o, k, c, x, y, z, A, B, C, d, D, E int32
	var F, G, H, I, J, K, L, N, p, g, O, P, Q, R, e, q int32
	var S, T, l, U, V, W, X, Y, Z, aa int32
	var ab, h, r, s, f, t, i, j, n float64
	_, _, _, _ = T, W, Y, Z
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[138])) = u
	ab = Fn5800(m, l0, b+44)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w != l0 {
		i = ab
		goto g
	}
	o = b + 44
	h = float64(-1)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = l0 + (base.B2i32(k == 45) | base.B2i32(k == 43))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[139]))))
	switch y + -105 {
	case 0:
		goto h
	default:
		e = l0
		f = h
	case 5:
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	t = f
j:
	i = t
g:
	q = *(*int32)(unsafe.Add(a, _consts[138]))
	if q != 48 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn1228(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
d:
	j = float64(-1)
c:
	if l1 == 0 {
		n = j
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	n = j
e:
	m.G0 = b + 48
	return n
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[139]))))
	if P != 97 {
		e = l0
		f = h
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[139]))))
	if R != 110 {
		e = l0
		f = h
		goto a
	}
	if k == 45 {
		goto l
	}
	s = math.Float64frombits(uint64(0x7ff8000000000000))
m:
	e = c + 3
	f = s
	goto a
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[139]))))
	if A != 110 {
		e = l0
		f = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[139]))))
	if C != 102 {
		e = l0
		f = h
		goto a
	}
	d = c + 3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[139]))))
	if E != 105 {
		g = d
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[139]))))
	if G != 110 {
		g = d
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[139]))))
	if I != 105 {
		g = d
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[139]))))
	if K != 116 {
		g = d
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[139]))))
	if N == 121 {
		goto n
	}
	p = d
o:
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	if k == 45 {
		goto p
	}
	r = math.Float64frombits(uint64(0x7ff0000000000000))
q:
	t = r
	goto j
n:
	p = c + 8
	goto o
p:
	r = math.Float64frombits(uint64(0xfff0000000000000))
	goto q
l:
	s = math.Float64frombits(uint64(0xfff8000000000000))
	goto m
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l1 != 0 {
		goto f
	}
	if l == l0 {
		goto r
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if U == 0 {
		goto f
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = Fn4454(m, V, 17025171, b)
	a = m.M
	n = float64(-1)
	goto e
f:
	if l == l0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		X = *(*int32)(unsafe.Add(a, _consts[5]))
		Y = Fn4454(m, X, 17025171, b+16)
		a = m.M
		goto d
	}
	if q != 68 {
		j = i
		goto c
	}
	if l2 == 0 {
		j = i
		goto c
	}
	if base.F64_ge(base.F64_abs(i), float64(1)) == 0 {
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	Z = Fn4454(m, l2, 17025125, b+32)
	a = m.M
	goto d
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, O, b, P, v, Q, R, w, x, S, y, T, z, e, p, U int32
	var A, B, j, C, D, k, E, F, G, H, I, q, r, V, W, c int32
	var X, l, n, Y, Z, f, aa, J, o, K, d, ab, L, s, t, N int32
	var g, h, ac int32
	var i int64
	_, _ = aa, ab
	u = 0
	O = m.G0
	b = O - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	if uint32(l2+-1) < 2 {
		goto g
	}
	P = Fn4626(m, 16982504, l2, 1, 2)
	a = m.M
	if P == 0 {
		h = u
		goto a
	}
g:
	v = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Fn524(m, Q, b+16, v)
	a = m.M
	if R != 0 {
		h = v
		goto a
	}
	if l2 < 2 {
		goto d
	}
	w = 0
	x = 4
	S = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	y = Fn1806(m, S, b+12, x, 23)
	a = m.M
	if y < w {
		h = w
		goto a
	}
	if uint32(y) < 5 {
		goto d
	}
	T = 0
	z = *(*int32)(unsafe.Add(a, _consts[140]))
	e = Fn3310(m, 16906712)
	a = m.M
	if e != 0 {
		goto h
	}
	G = -1
i:
	if G < 0 {
		h = T
		goto a
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q < 5121 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, r)
	a = m.M
	V = Fn8699(m, I, H, q)
	a = m.M
	if r != 0 {
		goto k
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == 0 {
		goto l
	}
	Fn519(m, b+16)
	a = m.M
l:
	m.G0 = b + 64
	return h
h:
	p = 0
	U = *(*int32)(unsafe.Add(a, _consts[21]))
	if z != 0 {
		goto m
	}
	A = U
n:
	B = 0
	j = Fn3700(m, e, A, 1, B, B)
	a = m.M
	if j != 0 {
		goto o
	}
	k = -1
c:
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
	G = k
	goto i
o:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		k = p
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		k = p
		goto c
	}
	Fn2323(m, j)
	a = m.M
	k = p
	goto c
m:
	A = z
	goto n
f:
	if 1024 < uint32(c) {
		goto p
	}
	g = c<<4 + 19674560
b:
	h = g
	goto a
j:
	W = Fn8699(m, I, H, q)
	a = m.M
	c = W
	goto f
q:
	c = V
	goto f
k:
	Fn5299(m, r)
	a = m.M
	goto q
p:
	if 1073741823 < uint32(c) {
		goto r
	}
	X = 0
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	if n == X {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))) = Z + -1
	Fn2386(m, n)
	a = m.M
	o = n
t:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c
	K = 8
	*(*int32)(unsafe.Add(a, uint32(o+K))) = K
	g = o
	goto b
r:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto u
	}
	ab = Fn4493(m)
	a = m.M
	g = 0
	goto b
s:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		aa = Fn4493(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = J + 1
v:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	o = f
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	L = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = L + 1
w:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	s = c
	t = d + 12
x:
	*(*int32)(unsafe.Add(a, uint32(t))) = s & 1073741823
	N = int32(uint32(s) >> 30)
	if N != 0 {
		s = N
		t = t + 4
		goto x
	}
	g = d
	goto b
}
func Fn5973(m *base.Module, l0 int32) {
	a := m.M
	var g, h, x, b, i, j, k, c, l, n, o, d, p, q, r, e int32
	var s, t, u, f, v, w int32
	_ = x
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto f
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	o = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	r = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	u = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	return
f:
	x = Fn4359(m, h, g)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
	goto f
}
func Fn5978(m *base.Module, l0 int64) int32 {
	a := m.M
	var I, J, K, d, L, n, c, N, o, e, O, t, u, v, w, f int32
	var p, x, b, q, g, P, y, h, Q, R, z, r, i, S, A, T int32
	var U, V, s, j, W, B, X, C, k, D, E, F, G, H, Y, Z int32
	var aa int32
	var ab, ac, ad, l int64
	_, _, _, _, _, _, _ = J, O, P, R, S, V, W
	I = *(*int32)(unsafe.Add(a, _consts[141]))
	J = Fn5057(m, I, -1, 0)
	a = m.M
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	if d == K {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(d+8)))
	if ab == l0 {
		goto d
	}
	n = d
e:
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c+8)))
	if ac == l0 {
		goto f
	}
	n = c
	goto e
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	ad = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, _consts[143])) = ad + -1
	x = f + 20
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	Fn2578(m, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[141]))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = base.B2i32(g == 1)
	if g == 1 {
		goto g
	}
	y = g
h:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(y)
	if g == 1 {
		goto i
	}
	Fn5083(m, q)
	a = m.M
i:
	h = b + 4
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = Fn5057(m, Q, -1, 0)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = z
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	S = base.B2i32(i == 1)
	if i == 1 {
		goto j
	}
	A = i
k:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(A)
	if i == 1 {
		goto l
	}
	Fn5083(m, r)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T < 1 {
		goto m
	}
n:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = Fn5057(m, U, -1, 0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = base.B2i32(j == 1)
	if j == 1 {
		goto o
	}
	B = j
p:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	if j == 1 {
		goto q
	}
	Fn5083(m, s)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < X {
		goto n
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if C == 0 {
		goto r
	}
	k = C
s:
	D = k + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	G = k + 8
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == F {
		goto t
	}
	Y = Fn4477(m)
	a = m.M
	Z = Fn4396(m, H)
	a = m.M
	if -1 < Z {
		goto u
	}
	Fn4479(m)
	a = m.M
u:
	Fn4456(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
t:
	Fn2578(m, k)
	a = m.M
	if E != 0 {
		k = E
		goto s
	}
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn5712(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	Fn2578(m, b)
	a = m.M
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	f = c
	goto b
c:
	*(*int32)(unsafe.Add(a, _consts[142])) = w
	f = v
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if c != d {
		goto v
	}
	v = c
	w = u
	goto c
a:
	N = 0
	o = *(*int32)(unsafe.Add(a, _consts[141]))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	O = base.B2i32(e == 1)
	if e == 1 {
		goto w
	}
	t = e
x:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(t)
	if e == 1 {
		goto y
	}
	Fn5083(m, o)
	a = m.M
y:
	return -14
d:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	v = d
	w = L
	goto c
w:
	t = N
	goto x
g:
	y = p
	goto h
j:
	A = z
	goto k
o:
	B = 0
	goto p
}
func Fn6133(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, t, N, u, O, v, w, k, e, P, Q, x, y, z, l, g int32
	var A, h, B, R, n, S, o, f, C, D, T, E, U, V, W, X int32
	var p, b, Y, Z, F, G, H, j, c, i, aa, ab, I, ac, J, q int32
	var ad, ae, r, K, L, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	t = 12
	N = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	u = *(*int32)(unsafe.Add(a, uint32(N+t)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if O != 1 {
		goto b
	}
	if d != 0 {
		goto b
	}
	if u&-2 != 4 {
		goto b
	}
	v = 19619644
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < w {
		c = v
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = w + 1
	c = v
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+84)))
	if ab&33554432 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
l:
	ac = *(*int32)(unsafe.Add(a, uint32(i+16)))
	J = i + 8
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	if ac <= q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = q + 1
	ad = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(ad+q<<2))) = c
	r = 0
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	s = r >> 31
h:
	return s
b:
	k = -1
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if k < d {
		goto n
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, Q, 16884468)
	a = m.M
	b = P
a:
	if b == 0 {
		s = k
		goto h
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if Y == 1 {
		goto o
	}
	j = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	c = j
	goto d
n:
	switch int32(3) {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, X, 16921526)
	a = m.M
	p = W
i:
	b = p
	goto a
r:
	V = Fn3318(m, e, d)
	a = m.M
	b = V
	goto a
q:
	U = Fn3317(m, e, d)
	a = m.M
	b = U
	goto a
p:
	switch d {
	case 0:
		p = 19697544
		goto i
	case 1:
		goto s
	default:
	}
	l = e + d
	g = e
t:
	A = 127
	if uint32(l) <= uint32(g) {
		o = A
		goto j
	}
	if g&3 == 0 {
		goto u
	}
	n = g
v:
	S = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -1 < S {
		g = n + 1
		goto t
	}
w:
	o = 255
j:
	f = Fn3297(m, d, o)
	a = m.M
	if f != 0 {
		goto x
	}
	b = 0
	goto a
s:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	y = x & 255
	if x < 0 {
		goto y
	}
	z = y*24 + 19724404
z:
	b = z
	goto a
y:
	z = y<<5 + 19723380
	goto z
u:
	h = g
A:
	B = h + 4
	if uint32(l) < uint32(B) {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R&-2139062144 == 0 {
		h = B
		goto A
	}
	goto w
B:
	if h == l {
		o = A
		goto j
	}
	n = h
	goto v
x:
	C = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if C&32 == 0 {
		goto C
	}
	if C&64 != 0 {
		goto D
	}
	D = 28
E:
	E = f + D
F:
	if d == 0 {
		p = f
		goto i
	}
	base.MemoryCopy(m, E, e, d)
	b = f
	goto a
C:
	T = *(*int32)(unsafe.Add(a, uint32(f+28)))
	E = T
	goto F
D:
	D = 20
	goto E
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if Z == 0 {
		j = b
		goto c
	}
	switch u + -2 {
	case 0, 2:
	default:
		j = b
		goto c
	}
	F = Fn578(m, b)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	if F == 0 {
		s = k
		goto h
	}
	j = F
	goto c
e:
	Fn4503(m, 16937432, 569)
	a = m.M
	r = -1
	goto f
m:
	ae = Fn1700(m, i, c)
	a = m.M
	r = ae
	goto f
}
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, d, v, w, e, x, y, z, A int64
	var c, f, g, B, h, i, j, C, k, l, D, E, F, b, n, G int32
	var o, p, q, H, r, s, I int32
	t = Fn6232(m, l0)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = t - u
	v = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if c == 0 {
	} else {
		f = c + 8
		w = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(f))) = w + d
	}
	e = d - v
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = c
	g = l2 + 40
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	h = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		j = l2 + 36
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	} else {
		i = l2 + 16
		x = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(i))) = x + d
	}
	k = l2 + 24
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = y + e
	l = l2 + 32
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	if c == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if E&2 == 0 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(c+20)))
			b = Fn6235(m, F+44, l2)
			a = m.M
			if b == 0 {
			} else {
				n = b + 40
				G = *(*int32)(unsafe.Add(a, uint32(n)))
				o = G + -1
				*(*int32)(unsafe.Add(a, uint32(n))) = o
				if o != 0 {
					q = b + 36
					H = *(*int32)(unsafe.Add(a, uint32(q)))
					*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
				} else {
					p = b + 16
					z = *(*int64)(unsafe.Add(a, uint32(p)))
					*(*int64)(unsafe.Add(a, uint32(p))) = z + d
				}
				r = b + 24
				A = *(*int64)(unsafe.Add(a, uint32(r)))
				*(*int64)(unsafe.Add(a, uint32(r))) = A + e
				s = b + 32
				I = *(*int32)(unsafe.Add(a, uint32(s)))
				*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
			}
		}
	}
	return
}
func Fn6286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, o, p, J, q, r, K, L, e, f, N, O, s, c, t int32
	var u, v, w, x, g, y, P, z, Q, h, b, A, i, R, S, T int32
	var j, U, V, W, X, B, Y, k, Z, aa, ab, C, D, ac, l, E int32
	var F, G, H, n int32
	_ = X
	I = m.G0
	d = I - 16
	m.G0 = d
	o = 1
	p = l0 + 68
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	q = J + o
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q < 50 {
		n = o
		goto c
	}
	r = l0 + 80
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if K != 0 {
		goto f
	}
	L = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if f == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = O + -1
	Fn2386(m, f)
	a = m.M
	c = f
h:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	y = c + -4
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | P&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = t
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = t
	z = u + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	h = c
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	if h == 0 {
		goto a
	}
f:
	b = Fn1785(m, l1)
	a = m.M
	if b == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	i = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if i == 19614240 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if R&536870912 != 0 {
		goto b
	}
	S = Fn2866(m, i, 19614240)
	a = m.M
	if S != 0 {
		goto b
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	j = -1
j:
	if j < 1 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = Fn4454(m, W, 16850849, d)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0+68))) = -1
	n = 0
c:
	m.G0 = d + 16
	return n
g:
	s = Fn4588(m, 19611248)
	a = m.M
	if s != 0 {
		c = s
		goto h
	}
	Fn1928(m, 19614452)
	a = m.M
	h = 0
	goto i
k:
	if j != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	Y = 19619644
	k = *(*int32)(unsafe.Add(a, uint32(B+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if Z&32 != 0 {
		goto m
	}
	if k == 19614240 {
		goto n
	}
	aa = Fn2866(m, k, 19614240)
	a = m.M
	if aa == 0 {
		goto o
	}
n:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ab, 16789825)
	a = m.M
	l = -1
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if l != 0 {
		goto a
	}
	n = 1
	goto c
b:
	T = Fn1989(m, A, b)
	a = m.M
	j = T
	goto j
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
p:
	D = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = D + 1
q:
	ac = Fn1946(m, B, b, Y)
	a = m.M
	l = ac
	goto d
o:
	Fn4503(m, 16937485, 2799)
	a = m.M
	l = -1
	goto d
}
func Fn6362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, N, d, O, l, P, x, y, n, z, A, Q, o, R, B, S int32
	var T, U, V, p, W, q, C, r, s, X, e, D, Y, Z, aa, ab int32
	var ac, f, ad, g, E, ae, af, ag, ah, ai, h, F, aj, ak, t, u int32
	var al, i, G, am, an, ao, ap, aq, j, v, ar, b, H, c, I, as int32
	var at, J, K, k int32
	var L int64
	_, _, _, _, _ = V, ac, ai, aq, at
	w = 19863736
	N = m.G0
	d = N - 16
	m.G0 = d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if O&2 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if l == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if P == w {
		p = l
		goto h
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	y = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if y < 2 {
		goto g
	}
	n = x + 20
	z = y + -1
m:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A+85))))
	if Q&2 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(A+448)))
	if o == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(o+44)))
	if R == w {
		p = o
		goto h
	}
i:
	B = z + -1
	if B != 0 {
		n = n + 4
		z = B
		goto m
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = Fn4454(m, U, 16899538, d)
	a = m.M
	p = T
h:
	m.G0 = d + 16
	W = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = *(*int32)(unsafe.Add(a, uint32(W)))
	if l0 == q {
		goto n
	}
	C = 148
	r = *(*int32)(unsafe.Add(a, uint32(q+C)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	if l1 == 0 {
		t = r
		u = s
		goto c
	}
	if s != r {
		t = r
		u = s
		goto c
	}
	X = m.G0
	e = X - 16
	m.G0 = e
	D = 1
	if l1 == 0 {
		f = D
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Y == 19637168 {
		goto o
	}
	Fn4503(m, 16938006, 2967)
	a = m.M
	f = 0
d:
	m.G0 = e + 16
	if f != 0 {
		goto p
	}
	return 0
a:
	v = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l0, v)
	a = m.M
	if b == v {
		k = v
		goto b
	}
	H = b + 24
	L = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = L
	*(*int64)(unsafe.Add(a, uint32(b+12))) = L
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = c
	I = Fn2580(m, 8, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	if I == c {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 8
	return b
j:
	al = m.G0
	i = al - 16
	m.G0 = i
	G = 1
	if l2 == 0 {
		j = G
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if am == 19611248 {
		goto r
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	j = 0
e:
	m.G0 = i + 16
	if j != 0 {
		goto a
	}
	return 0
k:
	if l2 == 0 {
		goto a
	}
	goto j
c:
	if l2 == 0 {
		goto a
	}
	if u == t {
		goto j
	}
	goto a
p:
	F = 148
	aj = *(*int32)(unsafe.Add(a, uint32(q+F)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	t = aj
	u = ak
	goto c
n:
	if l1 == 0 {
		goto k
	}
	ad = m.G0
	g = ad - 16
	m.G0 = g
	E = 1
	if l1 == 0 {
		h = E
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae == 19637168 {
		goto s
	}
	Fn4503(m, 16938006, 2967)
	a = m.M
	h = 0
f:
	m.G0 = g + 16
	if h != 0 {
		goto k
	}
	return 0
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Z == 0 {
		f = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16888706
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = Fn4454(m, ab, 16804087, e)
	a = m.M
	f = aa
	goto d
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if af == 0 {
		h = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16888706
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = Fn4454(m, ah, 16804087, g)
	a = m.M
	h = ag
	goto f
r:
	an = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if an == 0 {
		j = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 16888706
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = Fn4454(m, ap, 16804505, i)
	a = m.M
	j = ao
	goto e
b:
	return k
q:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	at = Fn1228(m, as)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		k = c
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		k = c
		goto b
	}
	Fn2323(m, b)
	a = m.M
	k = c
	goto b
}
func Fn6480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, c, H, I, J, j, K, k, L, l, n, b, N, O, P, d int32
	var Q, o, p, q, r, R, g, h, s, S, e, t, u, T, v, f int32
	var w, x, y, U, z, V, A, B, C, W, X, D, Y, E, Z, aa int32
	var ab, ac, F, ad, i int32
	_ = ad
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&1 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	j = *(*int32)(unsafe.Add(a, uint32(J+48)))
	if j != 0 {
		goto j
	}
	k = 0
k:
	if k != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, L, 16845731)
	a = m.M
c:
	B = -1
	C = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if D == C {
		E = C
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = Y
m:
	Z = Fn4470(m, E, W)
	a = m.M
	if Z == 0 {
		i = B
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	F = 32 - ab<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(F) % 32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(-2147483648) >> (uint(F) % 32)
	ad = Fn4454(m, aa, 16919480, c)
	a = m.M
	i = B
d:
	m.G0 = c + 16
	return i
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	i = 0
	goto d
b:
	if b != 0 {
		goto n
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	v = -1
o:
	f = v
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if f != -1 {
		goto e
	}
	y = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if z == y {
		A = y
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = V
p:
	if A == 0 {
		goto e
	}
	goto c
l:
	n = Fn509(m, l2)
	a = m.M
	if n == 0 {
		goto c
	}
	b = n
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		b = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
	b = l2
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(j+132)))
	k = base.B2i32(K != 0)
	goto k
n:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&1 == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, P, 16928100)
		a = m.M
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(d)) {
		Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
		f = Q * (1 - d&3)
		goto g
	}
	o = 3
	p = int32(uint32(d) >> (uint(o) % 32))
	q = d & o
	r = p<<2 + b
	R = *(*int32)(unsafe.Add(a, uint32(r+8)))
	g = R
	h = r + 4
	s = p + -1
q:
	if 3 < uint32(g) {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	e = S | g<<30
	t = s + -1
	if 0 < t {
		g = e
		h = h + -4
		s = t
		goto q
	}
	if e < 0 {
		goto r
	}
	f = e * (1 - q)
	goto g
a:
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, T, 16800745)
	a = m.M
	goto f
r:
	if uint32(q) < 2 {
		goto a
	}
	u = -2147483648
	if e == u {
		v = u
		goto o
	}
	goto a
	goto a
}
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, aw, r, ax, J, ay, K, az, L, N, s, aA, O, aB, P, aC int32
	var Q, aD, i, t, aE, aF, j, aG, R, f, S, aH, T, u, U, V int32
	var W, X, v, k, Y, Z, aa, w, l, ab, ac, x, ad, ae, n, aI int32
	var aJ, aK, o, y, aL, aM, p, aN, af, g, ag int32
	var aO, ah, b, aP, ai, c, aj, ak, d float64
	var h, z, e, al, am, an, ao, A, ap, aq, ar, B, C, D, as, at int64
	var E, F, q, G, au, H, av int64
	if l2 == 2 {
		goto l
	}
	I = 2
	aw = Fn4626(m, 16919844, l2, I, I)
	a = m.M
	if aw == 0 {
		return 0
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ax != 19603868 {
		goto m
	}
	aO = *(*float64)(unsafe.Add(a, uint32(r+8)))
	b = aO
b:
	N = 4
	s = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	aA = *(*int32)(unsafe.Add(a, uint32(s+N)))
	if aA != 19603868 {
		goto n
	}
	aP = *(*float64)(unsafe.Add(a, uint32(s+8)))
	c = aP
c:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto d
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	aD = 0
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if t == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = aF + -1
	f = t
e:
	Fn2386(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = b
	S = f
p:
	return S
m:
	ah = Fn1450(m, r)
	a = m.M
	if base.F64_ne(ah, float64(-1)) != 0 {
		b = ah
		goto b
	}
	J = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if K == J {
		L = J
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = az
q:
	if L == 0 {
		b = float64(-1)
		goto b
	}
	return 0
n:
	ai = Fn1450(m, s)
	a = m.M
	if base.F64_ne(ai, float64(-1)) != 0 {
		c = ai
		goto c
	}
	O = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if P == O {
		Q = O
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aC
r:
	if Q == 0 {
		c = float64(-1)
		goto c
	}
	return 0
d:
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = aH
	h = base.I64_reinterpret_f64(c)
	z = h << 1
	if z == 0 {
		goto f
	}
	if base.F64_ne(c, c) != 0 {
		goto f
	}
	e = base.I64_reinterpret_f64(b)
	T = 2047
	u = base.I32_wrap_i64(int64(uint64(e)>>52)) & T
	if u != T {
		goto s
	}
f:
	aj = base.F64_mul(b, c)
	d = base.F64_div(aj, aj)
a:
	if base.F64_ne(b, b)|base.F64_ne(c, c) != 0 {
		goto g
	}
	if base.F64_eq(d, d) != 0 {
		goto g
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = 18
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aJ, 16838176)
	a = m.M
	return aI
o:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aG = Fn4493(m)
		a = m.M
		S = aG
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19603868
	R = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < R {
		f = j
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = R + 1
	f = j
	goto e
s:
	al = e << 1
	if uint64(z) < uint64(al) {
		goto t
	}
	if al == z {
		goto u
	}
	ak = b
v:
	d = ak
	goto a
t:
	U = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	if u != 0 {
		goto w
	}
	V = 0
	am = e << 12
	if am < 0 {
		v = V
		goto x
	}
	an = am
	W = V
y:
	X = W + -1
	ao = an << 1
	if -1 < ao {
		an = ao
		W = X
		goto y
	}
	v = X
x:
	A = e << (uint(base.I64_extend_i32_u(1-v)) % 64)
	k = v
z:
	if U != 0 {
		goto A
	}
	Y = 0
	ap = h << 12
	if ap < 0 {
		w = Y
		goto B
	}
	aq = ap
	Z = Y
C:
	aa = Z + -1
	ar = aq << 1
	if -1 < ar {
		aq = ar
		Z = aa
		goto C
	}
	w = aa
B:
	B = h << (uint(base.I64_extend_i32_u(1-w)) % 64)
	l = w
D:
	if k <= l {
		E = A
		x = k
		goto h
	}
	C = A
	ab = k
E:
	D = C - B
	if D < 0 {
		as = C
		goto i
	}
	if D != 0 {
		as = D
		goto i
	}
	d = base.F64_mul(b, float64(0))
	goto a
u:
	ak = base.F64_mul(b, float64(0))
	goto v
w:
	A = e&4503599627370495 | 4503599627370496
	k = u
	goto z
A:
	B = h&4503599627370495 | 4503599627370496
	l = U
	goto D
h:
	F = E - B
	if F < 0 {
		q = E
		goto j
	}
	if F != 0 {
		q = F
		goto j
	}
	d = base.F64_mul(b, float64(0))
	goto a
F:
	E = at
	x = l
	goto h
i:
	at = as << 1
	ac = ab + -1
	if l < ac {
		C = at
		ab = ac
		goto E
	}
	goto F
j:
	if 4503599627370495 < uint64(q) {
		H = q
		n = x
		goto G
	}
	G = q
	ad = x
H:
	ae = ad + -1
	au = G << 1
	if uint64(G) < 2251799813685248 {
		G = au
		ad = ae
		goto H
	}
	H = au
	n = ae
G:
	if n < 1 {
		goto I
	}
	av = H + -4503599627370496 | base.I64_extend_i32_u(n)<<52
J:
	d = base.F64_reinterpret_i64(av | e&int64(-9223372036854775807-1))
	goto a
I:
	av = int64(uint64(H) >> (uint(base.I64_extend_i32_u(1-n)) % 64))
	goto J
g:
	aK = 0
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	if y == aK {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26]))) = aM + -1
	g = y
k:
	Fn2386(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = d
	ag = g
L:
	return ag
K:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		aN = Fn4493(m)
		a = m.M
		ag = aN
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19603868
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < af {
		g = p
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = af + 1
	g = p
	goto k
}
func Fn6576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, d, h, w, o, x, p, q, i, y, z, A, r, B, C, j int32
	var D, e, k, E, F, G, H, f, l, I, J, g, K, s, c, t int32
	var b int32
	var n, u float64
	_, _ = C, G
	v = m.G0
	d = v - 16
	m.G0 = d
	n = Fn1450(m, l0)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		goto e
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if o == h {
		p = h
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = x
f:
	if p != 0 {
		b = h
		goto a
	}
e:
	q = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = q
	u = m.T0[l1].(func(*base.Module, float64) float64)(m, n)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[138]))
	if i == q {
		goto c
	}
	if i == 68 {
		goto g
	}
	if i != 18 {
		goto h
	}
	if l2 != 0 {
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, z, 16838176)
	a = m.M
	b = y
a:
	m.G0 = d + 16
	return b
c:
	H = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	if l == H {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = J + -1
	c = l
d:
	Fn2386(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = u
	t = c
j:
	b = t
	goto a
b:
	j = 0
	if l2 == j {
		b = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	if D != 18 {
		b = j
		goto a
	}
	e = 0
	k = Fn5795(m, n, 114, e, 2, e)
	a = m.M
	if k == e {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = Fn4454(m, F, l2, d)
	a = m.M
	Fn2582(m, k)
	a = m.M
	b = E
	goto a
h:
	r = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = Fn4495(m, B, r, r)
	a = m.M
	goto b
g:
	if base.F64_lt(base.F64_abs(u), float64(1.5)) != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, A, 16838435)
	a = m.M
	goto b
i:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		K = Fn4493(m)
		a = m.M
		t = K
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19603868
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < s {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = s + 1
	c = g
	goto d
}
func Fn6647(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, ao, b, d, t, H, ap, aq, u, ar, P, o, e, as, Q, R int32
	var at, v, I, au, av, w, aw, S, p, f, ax, T, U, ay, x, J int32
	var az, aA, y, aB, V, q, g, aC, W, X, aD, z, K, aE, aF, A int32
	var aG, Y, r, h, aH, Z, aa, aI, ab, B, L, aJ, aK, C, aL, ac int32
	var i, j, aM, ad, ae, aN, D, N, aO, aP, E, aQ, af, s, k, aR int32
	var ag, ah, aS, F, O, aT, aU, G, aV, ai, l, n, aW, aj, ak, c int32
	var aX, aY, aZ, a0, al, am, a1, a2 int64
	an = 0
	ao = m.G0
	b = ao - 48
	m.G0 = b
	d = -1
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	H = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	if H == an {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26]))) = aq + -1
	o = H
i:
	Fn2386(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = float64(3.141592653589793)
	e = o
q:
	as = Fn5134(m, l0, 16873514, e)
	a = m.M
	if e == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	if as < 0 {
		c = d
		goto a
	}
	at = 0
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	I = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	if I == at {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26]))) = av + -1
	p = I
j:
	Fn2386(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = float64(2.718281828459045)
	f = p
s:
	ax = Fn5134(m, l0, 16913623, f)
	a = m.M
	if f == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	if ax < 0 {
		c = d
		goto a
	}
	ay = 0
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	J = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	if J == ay {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26]))) = aA + -1
	q = J
k:
	Fn2386(m, q)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q+8))) = float64(6.283185307179586)
	g = q
u:
	aC = Fn5134(m, l0, 16783636, g)
	a = m.M
	if g == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	if aC < 0 {
		c = d
		goto a
	}
	aD = 0
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	K = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	if K == aD {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26]))) = aF + -1
	r = K
l:
	Fn2386(m, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r+8))) = math.Float64frombits(uint64(0x7ff0000000000000))
	h = r
w:
	aH = Fn5134(m, l0, 16882045, h)
	a = m.M
	if h == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	if aH < 0 {
		c = d
		goto a
	}
	aI = 0
	aX = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	ab = b + 16
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	L = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146])))
	if L == aI {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147]))) = aK + -1
	i = L
m:
	Fn2386(m, i)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = a0
	j = i
y:
	aM = Fn5134(m, l0, 16873273, j)
	a = m.M
	if j == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	if aM < 0 {
		c = d
		goto a
	}
	aN = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	N = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	if N == aN {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))) = aP + -1
	s = N
n:
	Fn2386(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = math.Float64frombits(uint64(0x7ff8000000000000))
	k = s
A:
	aR = Fn5134(m, l0, 16865812, k)
	a = m.M
	if k == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	if aR < 0 {
		c = d
		goto a
	}
	al = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	aS = 0
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	O = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	if O == aS {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147]))) = aU + -1
	l = O
o:
	Fn2386(m, l)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = a2
	n = l
C:
	aW = Fn5134(m, l0, 16873268, n)
	a = m.M
	if n == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto h
	}
	Fn2323(m, n)
	a = m.M
h:
	c = aW >> 31
a:
	m.G0 = b + 48
	return c
p:
	u = Fn2589(m, 16)
	a = m.M
	if u == 0 {
		ar = Fn4493(m)
		a = m.M
		e = ar
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19603868
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < P {
		o = u
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = P + 1
	o = u
	goto i
r:
	w = Fn2589(m, 16)
	a = m.M
	if w == 0 {
		aw = Fn4493(m)
		a = m.M
		f = aw
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19603868
	S = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < S {
		p = w
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = S + 1
	p = w
	goto j
t:
	y = Fn2589(m, 16)
	a = m.M
	if y == 0 {
		aB = Fn4493(m)
		a = m.M
		g = aB
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19603868
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < V {
		q = y
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = V + 1
	q = y
	goto k
v:
	A = Fn2589(m, 16)
	a = m.M
	if A == 0 {
		aG = Fn4493(m)
		a = m.M
		h = aG
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 19603868
	Y = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < Y {
		r = A
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = Y + 1
	r = A
	goto l
x:
	C = Fn2589(m, 24)
	a = m.M
	if C == 0 {
		aL = Fn4493(m)
		a = m.M
		j = aL
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 19579228
	ac = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < ac {
		i = C
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = ac + 1
	i = C
	goto m
z:
	E = Fn2589(m, 16)
	a = m.M
	if E == 0 {
		aQ = Fn4493(m)
		a = m.M
		k = aQ
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 19603868
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < af {
		s = E
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = af + 1
	s = E
	goto n
B:
	G = Fn2589(m, 24)
	a = m.M
	if G == 0 {
		aV = Fn4493(m)
		a = m.M
		n = aV
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 19579228
	ai = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < ai {
		l = G
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = ai + 1
	l = G
	goto o
}
func Fn6715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, ac, w, ad, ae, x, e, y, s, z, A, af, ag, B, C int32
	var i, D, ah, f, E, t, F, G, ai, aj, H, I, j, J, ak, b int32
	var K, o, al, L, N, O, P, Q, am, R, an, d, u, S, ao, T int32
	var ap, U, v, g, p, c, h, l, q, aq, ar, r, as, V, W, n int32
	var k, at, X, Y, Z int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	_, _, _, _ = ao, ar, as, at
	if l3 != 0 {
		goto j
	}
	if l4 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aa == 0 {
		goto a
	}
j:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ac, 16803316)
	a = m.M
	return ab
a:
	w = 4
	ad = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	x = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	e = *(*int32)(unsafe.Add(a, uint32(x+w)))
	if ad != e {
		goto k
	}
	y = 0
	s = *(*int32)(unsafe.Add(a, uint32(e+84)))
	z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if s&4 == y {
		C = z
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+444)))
	af = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = af + ag
	C = z + B<<2 + (B+3)&-4 + 4
l:
	i = Fn4589(m, C, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != y))<<3)
	a = m.M
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = e
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
m:
	Fn2386(m, i)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if ah&4 == 0 {
		goto b
	}
	Fn2054(m, i, e)
	a = m.M
b:
	if i != 0 {
		b = i
		goto c
	}
	return 0
c:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(K)
	o = b + -8
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if al == K {
		goto n
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	E = 0
	t = *(*int32)(unsafe.Add(a, uint32(f+84)))
	F = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if t&4 == E {
		I = F
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+444)))
	ai = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = ai + aj
	I = F + H<<2 + (H+3)&-4 + 4
o:
	j = Fn4589(m, I, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != E))<<3)
	a = m.M
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
p:
	Fn2386(m, j)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if ak&4 == 0 {
		goto d
	}
	Fn2054(m, j, f)
	a = m.M
d:
	if j != 0 {
		b = j
		goto c
	}
	return 0
q:
	d = l0 + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u != 0 {
		goto r
	}
	S = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(S)
	if u != 0 {
		ao = Fn5057(m, d, -1, 1)
		a = m.M
	}
	T = 12
	ap = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	*(*int32)(unsafe.Add(a, uint32(b+T))) = ap
	U = 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	au = *(*int64)(unsafe.Add(a, uint32(v)+8))
	g = *(*int32)(unsafe.Add(a, uint32(v)+4))
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	c = Fn9582(m, 64, 1)
	a = m.M
	if c == 0 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aC
	h = Fn9582(m, 8, 4)
	a = m.M
	if h == 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aG
	l = Fn9577(m, 16)
	a = m.M
	if l == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	q = l
u:
	*(*int32)(unsafe.Add(a, uint32(b+U))) = q
	if q == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[1]))
		ar = Fn1228(m, aq)
		a = m.M
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	as = base.B2i32(r == 1)
	if r == 1 {
		goto v
	}
	V = r
w:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(V)
	if r == 1 {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if W&1 == 0 {
		goto h
	}
	n = W
x:
	if n&2 == 0 {
		goto y
	}
	Fn5157(m, d, 1905, d)
	a = m.M
g:
	if q == 0 {
		goto z
	}
	return b
n:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = b + -4
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | am&3
	R = L + 3824
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	goto q
r:
	S = u
	goto s
e:
	q = 0
	goto u
f:
	Fn9580(m, c)
	a = m.M
	goto e
t:
	Fn9580(m, h)
	a = m.M
	goto f
v:
	V = 0
	goto w
h:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto h
y:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	at = base.B2i32(k == n&255)
	if k == n&255 {
		goto B
	}
	X = k
C:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(X)
	if k == n&255 {
		goto g
	}
	if k&1 != 0 {
		n = k
		goto x
	}
	goto A
B:
	X = 0
	goto C
z:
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
	return 0
}
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, w, x, e, y, r, z, A, af, ag, B, C int32
	var h, D, ah, f, E, s, F, G, ai, aj, H, I, i, J, ak, b int32
	var K, t, n, al, L, N, O, P, Q, am, R, an, d, u, S, ao int32
	var T, ap, v, aq, g, o, U, c, k, p, ar, as, q, at, V, W int32
	var l, j, au, X, Y, Z int32
	var av, aw, ax, ay, az, aA, aB, aC, aD int64
	_, _, _, _ = ao, as, at, au
	if l3 != 0 {
		goto j
	}
	if l4 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aa == 0 {
		goto a
	}
j:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ac, 16803316)
	a = m.M
	return ab
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	w = 12
	x = *(*int32)(unsafe.Add(a, uint32(ae+w)))
	e = *(*int32)(unsafe.Add(a, uint32(x+w)))
	if ad != e {
		goto k
	}
	y = 0
	r = *(*int32)(unsafe.Add(a, uint32(e+84)))
	z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if r&4 == y {
		C = z
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+444)))
	af = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = af + ag
	C = z + B<<2 + (B+3)&-4 + 4
l:
	h = Fn4589(m, C, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != y))<<3)
	a = m.M
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = e
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
m:
	Fn2386(m, h)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if ah&4 == 0 {
		goto b
	}
	Fn2054(m, h, e)
	a = m.M
b:
	if h != 0 {
		b = h
		goto c
	}
	return 0
c:
	K = b + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(t)
	n = b + -8
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if al == t {
		goto n
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(x+8)))
	E = 0
	s = *(*int32)(unsafe.Add(a, uint32(f+84)))
	F = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if s&4 == E {
		I = F
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+444)))
	ai = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = ai + aj
	I = F + H<<2 + (H+3)&-4 + 4
o:
	i = Fn4589(m, I, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != E))<<3)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
p:
	Fn2386(m, i)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if ak&4 == 0 {
		goto d
	}
	Fn2054(m, i, f)
	a = m.M
d:
	if i != 0 {
		b = i
		goto c
	}
	return 0
q:
	d = l0 + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u != 0 {
		goto r
	}
	S = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(S)
	if u != 0 {
		ao = Fn5057(m, d, -1, 1)
		a = m.M
	}
	T = 12
	ap = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	*(*int32)(unsafe.Add(a, uint32(b+T))) = ap
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	av = *(*int64)(unsafe.Add(a, uint32(v)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	o = Fn9582(m, 128, 1)
	a = m.M
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, o, aq, int32(128))
	U = 8
	c = Fn9582(m, U, U)
	a = m.M
	if c == 0 {
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aD
	k = Fn9577(m, 16)
	a = m.M
	if k == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	p = k
u:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	if p == 0 {
		ar = *(*int32)(unsafe.Add(a, _consts[1]))
		as = Fn1228(m, ar)
		a = m.M
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	at = base.B2i32(q == 1)
	if q == 1 {
		goto v
	}
	V = q
w:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(V)
	if q == 1 {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if W&1 == 0 {
		goto h
	}
	l = W
x:
	if l&2 == 0 {
		goto y
	}
	Fn5157(m, d, 1905, d)
	a = m.M
g:
	if p == 0 {
		goto z
	}
	return b
n:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	Q = b + -4
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | am&3
	R = L + 3824
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	goto q
r:
	S = u
	goto s
e:
	p = 0
	goto u
f:
	Fn9580(m, o)
	a = m.M
	goto e
t:
	Fn9580(m, c)
	a = m.M
	goto f
v:
	V = 0
	goto w
h:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto h
y:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	au = base.B2i32(j == l&255)
	if j == l&255 {
		goto B
	}
	X = j
C:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(X)
	if j == l&255 {
		goto g
	}
	if j&1 != 0 {
		l = j
		goto x
	}
	goto A
B:
	X = 0
	goto C
z:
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
	return 0
}
func Fn6734(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, E, F, G, d, n, e, c, H, I, J, K, u, o, f, L int32
	var N, O, P, v, p, g, Q, R, S, T, w, q, h, U, V, W int32
	var X, x, r, i, Y, Z, aa, ab, y, s, j, ac, ad, ae, af, z int32
	var k, ag, A, B, l, ah, C, D, b int32
	_ = F
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19619052 {
		goto d
	}
	E = Fn2866(m, t, 19619052)
	a = m.M
	if E != 0 {
		goto d
	}
	F = Fn4492(m)
	a = m.M
	d = 0
k:
	n = 0
	e = Fn2882(m, n, 19873092, n, l0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	c = -1
	if e == 0 {
		b = c
		goto a
	}
	H = Fn2836(m, e)
	a = m.M
	if H != 0 {
		goto e
	}
	I = Fn2928(m, e)
	a = m.M
	if 0 <= I {
		goto e
	}
	u = -1
l:
	if u < 0 {
		b = c
		goto a
	}
	o = 0
	f = Fn2882(m, o, 19873112, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	if f == 0 {
		b = c
		goto a
	}
	L = Fn2836(m, f)
	a = m.M
	if L != 0 {
		goto f
	}
	N = Fn2928(m, f)
	a = m.M
	if 0 <= N {
		goto f
	}
	v = -1
m:
	if v < 0 {
		b = c
		goto a
	}
	p = 0
	g = Fn2882(m, p, 19873132, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	if g == 0 {
		b = c
		goto a
	}
	Q = Fn2836(m, g)
	a = m.M
	if Q != 0 {
		goto g
	}
	R = Fn2928(m, g)
	a = m.M
	if 0 <= R {
		goto g
	}
	w = -1
n:
	if w < 0 {
		b = c
		goto a
	}
	q = 0
	h = Fn2882(m, q, 19873152, q, l0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = h
	if h == 0 {
		b = c
		goto a
	}
	U = Fn2836(m, h)
	a = m.M
	if U != 0 {
		goto h
	}
	V = Fn2928(m, h)
	a = m.M
	if 0 <= V {
		goto h
	}
	x = -1
o:
	if x < 0 {
		b = c
		goto a
	}
	r = 0
	i = Fn2882(m, r, 19873172, r, l0, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+16))) = i
	if i == 0 {
		b = c
		goto a
	}
	Y = Fn2836(m, i)
	a = m.M
	if Y != 0 {
		goto i
	}
	Z = Fn2928(m, i)
	a = m.M
	if 0 <= Z {
		goto i
	}
	y = -1
p:
	if y < 0 {
		b = c
		goto a
	}
	s = 0
	j = Fn2882(m, s, 19873192, s, l0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = j
	if j == 0 {
		b = c
		goto a
	}
	ac = Fn2836(m, j)
	a = m.M
	if ac != 0 {
		goto j
	}
	ad = Fn2928(m, j)
	a = m.M
	if 0 <= ad {
		goto j
	}
	z = -1
q:
	if z < 0 {
		b = c
		goto a
	}
	k = Fn3310(m, 16965940)
	a = m.M
	ag = Fn5134(m, l0, 16856700, k)
	a = m.M
	if k == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	if ag < 0 {
		b = c
		goto a
	}
	l = Fn1784(m, 2048)
	a = m.M
	ah = Fn5134(m, l0, 16969488, l)
	a = m.M
	if l == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
c:
	b = ah >> 31
a:
	return b
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = G
	goto k
e:
	J = Fn2857(m, e)
	a = m.M
	K = Fn5134(m, l0, J, e)
	a = m.M
	u = K
	goto l
f:
	O = Fn2857(m, f)
	a = m.M
	P = Fn5134(m, l0, O, f)
	a = m.M
	v = P
	goto m
g:
	S = Fn2857(m, g)
	a = m.M
	T = Fn5134(m, l0, S, g)
	a = m.M
	w = T
	goto n
h:
	W = Fn2857(m, h)
	a = m.M
	X = Fn5134(m, l0, W, h)
	a = m.M
	x = X
	goto o
i:
	aa = Fn2857(m, i)
	a = m.M
	ab = Fn5134(m, l0, aa, i)
	a = m.M
	y = ab
	goto p
j:
	ae = Fn2857(m, j)
	a = m.M
	af = Fn5134(m, l0, ae, j)
	a = m.M
	z = af
	goto q
}
func Fn6868(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, d, i, C, D, ak, b, al, o, am, an, ao, ap, aq, E, ar int32
	var F, as, at, G, au, H, g, av, aw, p, q, ax, ay, I, J, t int32
	var l, K, L, N, O, P, u, Q, az, R, aA, e, aB, S, v, T int32
	var w, aC, n, aD, f, U, V, aE, W, X, aF, j, aG, Y, x, Z int32
	var y, aH, aa, z, ab, ac, ad, aI, aJ, aK, h, A, ae, af, ag, aL int32
	var aM, ah, ai, B, aN, c, r, aO, aP, aQ, s, k int32
	var aR, aS int64
	_, _ = aq, au
	aj = m.G0
	d = aj - 32
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(C) <= uint32(d) {
		goto e
	}
	if uint32(d) < uint32(C+-16384) {
		goto e
	}
	D = 16869537
	ak = m.G0
	b = ak - 112
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(b) < uint32(al) {
		goto k
	}
	o = i + 44
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am != 0 {
		F = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	an = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ao = base.I32_div_s(an-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[18]))
	aq = Fn4459(m, i, ap, 16832682, b+16)
	a = m.M
	E = -1
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + E
	F = E
l:
	m.G0 = b + 112
	if F != 0 {
		k = 0
		goto a
	}
e:
	H = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	if g != 0 {
		goto m
	}
	e = 19731580
c:
	if e == 0 {
		k = 0
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if aB < 1 {
		goto f
	}
	S = 0
	v = S
	T = S
	w = e + 16
n:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = aC + v
	aD = m.G0
	f = aD - 32
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(U+788)))
	if uint32(V) <= uint32(f) {
		goto g
	}
	if uint32(f) < uint32(V+-16384) {
		goto g
	}
	aE = Fn4010(m, U, 16869537)
	a = m.M
	if aE != 0 {
		h = 0
		goto b
	}
g:
	W = 0
	X = n + 12
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	j = Fn2792(m, aF)
	a = m.M
	if j == W {
		h = W
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if aG < 1 {
		goto h
	}
	Y = 0
	x = Y
	Z = Y
	y = j + 16
o:
	aH = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aa = Fn6868(m, aH+x)
	a = m.M
	if aa != 0 {
		goto p
	}
	z = 0
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		h = z
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		h = z
		goto b
	}
	Fn2323(m, j)
	a = m.M
	h = z
b:
	m.G0 = f + 32
	if h != 0 {
		goto q
	}
	A = 0
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		k = A
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		k = A
		goto a
	}
	Fn2323(m, e)
	a = m.M
	k = A
a:
	m.G0 = d + 32
	return k
k:
	as = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	at = base.I32_div_s(as-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	G = b + 32
	au = Fn9512(m, G, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if !(-1 < g) {
		Fn4503(m, 16937735, 40)
		a = m.M
		e = 0
		goto c
	}
	if 20 < uint32(g) {
		goto r
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	p = aw + g<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	if q == av {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))) = ay + -1
	Fn2386(m, q)
	a = m.M
	t = q
s:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	l = t
t:
	K = g << 2
	if K == 0 {
		goto u
	}
	base.MemoryFill(m, l+16, int32(0), K)
u:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	u = l + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	Q = l + -4
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | az&3
	R = L + 3824
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	e = l
	goto c
j:
	e = 0
	goto c
v:
	J = Fn4493(m)
	a = m.M
	if J != 0 {
		l = J
		goto t
	}
	goto j
i:
	I = Fn4590(m, 19637168, g)
	a = m.M
	if I != 0 {
		t = I
		goto s
	}
	goto j
r:
	if 536870907 < uint32(g) {
		goto v
	}
	goto i
f:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	ah = 16
	*(*int32)(unsafe.Add(a, uint32(d+ah))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2867
	ai = 17018136
	B = 0
	aN = m.G0
	c = aN - ah
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	r = Fn5126(m, ai, B)
	a = m.M
	if r < B {
		s = B
		goto d
	}
	if r != 0 {
		goto w
	}
	s = 19619644
d:
	m.G0 = c + 16
	k = s
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	ag = T + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag < aL {
		v = v + 20
		T = ag
		w = w + 4
		goto n
	}
	goto f
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aR = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(f))) = aR
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2867
	aK = Fn5125(m, 17018136, f)
	a = m.M
	h = aK
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	ad = Z + 1
	aI = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ad < aI {
		x = x + 20
		Z = ad
		y = y + 4
		goto o
	}
	goto h
w:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	if r == 1 {
		aP = Fn5127(m, c+8, c+4)
		a = m.M
		s = aP
		goto d
	}
	aQ = Fn5128(m, c+8, c+4, 0, r)
	a = m.M
	s = aQ
	goto d
}
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, f, g, h, i, s, j, k, t, l, u, n, d, e, v int32
	var o, c, p, q, w, x int32
	if l1 == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[116]))
		Fn4467(m, r, 16889115)
		a = m.M
		return -1
	}
	b = l2 - 19876032
	if b != 96 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if f == 0 {
		goto a
	}
	g = l0 + 40
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	s = Fn6824(m, l0, f, h)
	a = m.M
	if i <= s {
		goto a
	}
	return -1
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	o = v + b>>3
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	m.T0[x].(func(*base.Module, int32, int32))(m, w, e)
	a = m.M
	return 0
f:
	l = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if u != 0 {
		goto g
	}
	n = l
h:
	d = l
	e = n
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	d = l1
	e = t
	goto b
a:
	if l1 == 19619644 {
		goto f
	}
	goto d
e:
	if l1 != 19619644 {
		goto d
	}
	j = 0
	d = j
	e = j
	goto b
g:
	n = 2866
	goto h
}
func Fn6930(m *base.Module, l0 int32) {
	a := m.M
	var j, k, f, b, l, g, n, h, B, o, p, C, D, E, q, F int32
	var G, i, r, H, c, s, t, u, I, d, v, w, e, x, y, J int32
	var z, A int32
	j = 0
	k = l0 + 12
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == j {
	} else {
		n = -4
		h = l0 + n
		B = *(*int32)(unsafe.Add(a, uint32(h)))
		o = B & n
		*(*int32)(unsafe.Add(a, uint32(o))) = g
		p = g + 4
		C = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = C&3 | o
		D = 0
		*(*int32)(unsafe.Add(a, uint32(l))) = D
		E = *(*int32)(unsafe.Add(a, _consts[12]))
		q = E + 3824
		F = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = F + -1
		G = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = G & 1
	}
	if f == 0 {
	} else {
		i = f<<3 + -8
		r = f
		for {
			H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			c = *(*int32)(unsafe.Add(a, uint32(H+i)))
			if c == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < s {
				} else {
					t = s + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = t
					if t != 0 {
					} else {
						Fn2323(m, c)
						a = m.M
					}
				}
			}
			u = r + -1
			if u != 0 {
				i = i + -8
				r = u
				continue
			}
			break
			break
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn2582(m, I)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if d == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = y
			if y != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[J].(func(*base.Module, int32))(m, l0)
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
	return
}
func Fn6952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, W, e, k, l, n, w, x, y, o, z, X, A, p, q int32
	var Y, Z, aa, ab, B, f, ac, ad, c, ae, C, D, r, E, g, F int32
	var G, s, H, t, I, J, K, h, L, af, N, ag, u, O, ah, v int32
	var P, Q, R, S, ai, aj, i, j, T, U, d int32
	_, _, _ = ab, ae, ah
	V = m.G0
	b = V - 16
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if W != e {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if k == e {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto j
	}
	n = k
k:
	if n != e {
		goto l
	}
	q = 1
e:
	if q != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = Fn4454(m, aa, 17031177, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	i = 0
	j = Fn920(m, aj, b+8, -2147483646, i)
	a = m.M
	if j != 0 {
		goto m
	}
	d = -1
	goto a
d:
	B = l1 + 20
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	if f == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = ac
	r = f
	E = ad
o:
	g = E + 1
	if g <= D {
		goto f
	}
	F = 3
	if g < 9 {
		goto p
	}
	G = 6
q:
	s = g>>(uint(F)%32) + g + G
	if 536870911 < uint32(s) {
		goto g
	}
	H = 1
	if uint32(H) < uint32(s) {
		goto r
	}
	t = H
s:
	I = t << 2
	J = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if J == r+16 {
		goto t
	}
	K = Fn2581(m, J, I)
	a = m.M
	if K != 0 {
		u = K
		goto b
	}
g:
	ah = Fn4493(m)
	a = m.M
	v = -1
h:
	if 0 <= v {
		goto u
	}
	d = -1
	goto a
c:
	q = p
	goto e
j:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if y < 1 {
		p = x
		goto c
	}
	o = l + 16
	z = y
v:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if X == e {
		goto w
	}
	A = z + -1
	if A == 0 {
		p = x
		goto c
	}
	o = o + 4
	z = A
	goto v
x:
	p = base.B2i32(e == 19638760)
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if w != 0 {
		n = w
		goto k
	}
	goto x
w:
	q = 1
	goto e
u:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	ai = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(ai+S<<2))) = l2
	d = 0
	goto a
n:
	c = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	if c == 0 {
		ae = Fn4493(m)
		a = m.M
		v = -1
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = c + 16
	C = 4
	*(*int32)(unsafe.Add(a, uint32(c+8))) = C
	D = C
	r = c
	E = 0
	goto o
f:
	v = 0
	goto h
p:
	G = F
	goto q
r:
	t = s
	goto s
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(O+12))) = u
	*(*int32)(unsafe.Add(a, uint32(O+8))) = t
	goto f
t:
	h = Fn2579(m, I)
	a = m.M
	if h == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	af = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = af << 2
	if N == 0 {
		u = h
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(L+12)))
	base.MemoryCopy(m, h, ag, N)
	u = h
	goto b
m:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		d = i
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		d = i
		goto a
	}
	Fn2323(m, j)
	a = m.M
	d = i
	goto a
}
func Fn6956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, z, l, n, A, o, p, q, c, r, s, B, d int32
	var C, t, u, e, f, D, v, w, E, g, x, y, F, b int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 0 {
		goto b
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == 0 {
		goto c
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = z & -2
	if l == 0 {
		goto d
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = A & -2
	if o == 0 {
		goto e
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
e:
	q = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c == q {
		b = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		d = c
		goto f
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = B
f:
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if C < 1 {
		b = 0
		goto a
	}
	t = 0
	u = t
	e = d
	f = t
g:
	D = *(*int32)(unsafe.Add(a, uint32(e+12)))
	v = *(*int32)(unsafe.Add(a, uint32(D+f)))
	if v == 0 {
		g = e
		goto h
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = E
h:
	x = 4
	y = u + 1
	F = *(*int32)(unsafe.Add(a, uint32(g+x)))
	if y < F {
		u = y
		e = g
		f = f + x
		goto g
	}
	b = 0
a:
	return b
}
func Fn6998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, f, A, g, B, o, h, i, p, q, r, j, s, C, t, k int32
	var l, D, E, u, n, F, b, G, H, v, d, w, e, x, y, c int32
	_, _ = E, H
	z = m.G0
	f = z - 16
	m.G0 = f
	if l1 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, A, 16888962)
	a = m.M
	c = -1
a:
	m.G0 = f + 16
	return c
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 19614240 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if B&536870912 != 0 {
		goto c
	}
	o = 19614240
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto f
	}
	i = g
g:
	if i != o {
		goto h
	}
	l = 1
d:
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = l1
		D = *(*int32)(unsafe.Add(a, _consts[8]))
		E = Fn4454(m, D, 16950497, f)
		a = m.M
		c = -1
		goto a
	}
c:
	u = l0 + 20
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	if n == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	v = n
	d = F
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	e = 0
	if d == e {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = e
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = e
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = e
	goto a
b:
	l = k
	goto d
f:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if r < 1 {
		k = q
		goto b
	}
	j = h + 16
	s = r
l:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if C == o {
		goto m
	}
	t = s + -1
	if t == 0 {
		k = q
		goto b
	}
	j = j + 4
	s = t
	goto l
n:
	k = 0
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if p != 0 {
		i = p
		goto g
	}
	goto n
m:
	l = 1
	goto d
i:
	b = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	if b == 0 {
		G = *(*int32)(unsafe.Add(a, _consts[1]))
		H = Fn1228(m, G)
		a = m.M
		c = -1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 4
	v = b
	d = 0
	goto j
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, d, e, s, t, u, b, v, f, g, l, h, n, w, o, i int32
	var x, p, y, z, A, q, r, B, j, C, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= k {
		goto b
	}
	d = l7
	e = k
e:
	switch l2 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3+e<<2)))
	b = u
c:
	if 127 < uint32(b) {
		goto h
	}
	if 1 <= d {
		goto i
	}
	return -1
a:
	return c
b:
	c = 0
	goto a
g:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))))
	b = t
	goto c
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	b = s
	goto c
d:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = B + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = C + r
	if j < l5 {
		d = d + q
		e = j
		goto e
	}
	goto b
h:
	f = 1
	if 65535 < uint32(b) {
		c = f
		goto a
	}
	if 2 <= d {
		goto j
	}
	return -1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(b)
	q = -1
	r = 1
	goto d
j:
	g = int32(uint32(b)>>5) & 134217720
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	if l == 0 {
		c = f
		goto a
	}
	h = b & 255
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[152]))))
	if uint32(h) < uint32(n) {
		c = f
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[153]))))
	if uint32(w) < uint32(h) {
		c = f
		goto a
	}
	o = 1
	i = int32(*(*int16)(unsafe.Add(a, uint32(l+(h-n)<<(uint(o)%32)))))
	if i < 0 {
		c = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	p = 128
	y = int32(uint32(i)>>8) | p
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = i | p
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(A)
	q = -2
	r = 2
	goto d
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, e, f, t, u, v, b, w, g, h, l, i, n, x, o, d int32
	var y, p, z, A, q, r, s, B, j, C, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= k {
		goto b
	}
	e = l7
	f = k
e:
	switch l2 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3+f<<2)))
	b = v
c:
	if 127 < uint32(b) {
		goto h
	}
	if 1 <= e {
		goto i
	}
	return -1
a:
	return c
b:
	c = 0
	goto a
g:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l3+f<<1))))
	b = u
	goto c
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3+f))))
	b = t
	goto c
d:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = B + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = C + s
	if j < l5 {
		e = e + r
		f = j
		goto e
	}
	goto b
h:
	g = 1
	if 65535 < uint32(b) {
		c = g
		goto a
	}
	if 2 <= e {
		goto j
	}
	return -1
i:
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(b)
	r = -1
	s = 1
	goto d
j:
	h = int32(uint32(b)>>5) & 134217720
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	if l == 0 {
		c = g
		goto a
	}
	i = b & 255
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[155]))))
	if uint32(i) < uint32(n) {
		c = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[156]))))
	if uint32(x) < uint32(i) {
		c = g
		goto a
	}
	o = 1
	d = int32(*(*int16)(unsafe.Add(a, uint32(l+(i-n)<<(uint(o)%32)))))
	if d == -1 {
		c = o
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l6)))
	p = 128
	z = int32(uint32(d)>>8) | p
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	if d < 0 {
		goto k
	}
	q = d | p
l:
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(q)
	r = -2
	s = 2
	goto d
k:
	q = d
	goto l
}
func Fn7124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, d, e, r, s, t, b, u, f, g, l, h, n, v, o, i int32
	var w, x, y, p, q, z, j, A, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= k {
		goto b
	}
	d = l7
	e = k
e:
	switch l2 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3+e<<2)))
	b = t
c:
	if 127 < uint32(b) {
		goto h
	}
	if 1 <= d {
		goto i
	}
	return -1
a:
	return c
b:
	c = 0
	goto a
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))))
	b = s
	goto c
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	b = r
	goto c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = z + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = A + q
	if j < l5 {
		d = d + p
		e = j
		goto e
	}
	goto b
h:
	f = 1
	if 65535 < uint32(b) {
		c = f
		goto a
	}
	if 2 <= d {
		goto j
	}
	return -1
i:
	u = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(b)
	p = -1
	q = 1
	goto d
j:
	g = int32(uint32(b)>>5) & 134217720
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	if l == 0 {
		c = f
		goto a
	}
	h = b & 255
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
	if uint32(h) < uint32(n) {
		c = f
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[159]))))
	if uint32(v) < uint32(h) {
		c = f
		goto a
	}
	o = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l+(h-n)<<(uint(o)%32)))))
	if i == 65535 {
		c = o
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	x = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(i)
	p = -2
	q = 2
	goto d
}
func Fn7186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, h, e, s, t, u, b, v, w, x, i, y, j, z, A, B int32
	var d, f, k, C, D, E, l, F, G, H, n, I, o, J, c, K int32
	var L, p, N, q, g int32
	_, _ = y, B
	r = m.G0
	h = 16
	e = r - h
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&h != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if j == 1 {
			d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			f = d & 32
			switch int32(uint32(d)>>2)&7 + -1 {
			case 0:
				if f == 0 {
					D = *(*int32)(unsafe.Add(a, uint32(l1+28)))
					E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
					c = E
				} else {
					if d&64 != 0 {
						k = 20
					} else {
						k = 28
					}
					C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
					c = C
				}
			case 1:
				if f == 0 {
					G = *(*int32)(unsafe.Add(a, uint32(l1+28)))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
					c = H
				} else {
					if d&64 != 0 {
						l = 20
					} else {
						l = 28
					}
					F = int32(*(*uint16)(unsafe.Add(a, uint32(l1+l))))
					c = F
				}
			default:
				if f == 0 {
					I = *(*int32)(unsafe.Add(a, uint32(l1+28)))
					o = I
				} else {
					if d&64 != 0 {
						n = 20
					} else {
						n = 28
					}
					o = l1 + n
				}
				J = *(*int32)(unsafe.Add(a, uint32(o)))
				c = J
			}
			if 1114111 < uint32(c) {
				p = 0
			} else {
				K = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[91]))))
				L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<8|c&127<<1)+uint32(_consts[92]))))
				p = L
			}
			N = int32(*(*uint8)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[93]))))
			if N&1 != 0 {
				q = 19571608
			} else {
				q = 19571624
			}
			g = q
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = j
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[8]))
			B = Fn4454(m, A, 16917436, e)
			a = m.M
			g = z
		}
	} else {
		u = m.G0
		b = u - 16
		m.G0 = b
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		if l1 != 19619644 {
			w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			x = *(*int32)(unsafe.Add(a, uint32(w+12)))
			i = x
		} else {
			i = 16896318
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
		*(*int32)(unsafe.Add(a, uint32(b))) = 16786660
		y = Fn4454(m, v, 16823403, b)
		a = m.M
		m.G0 = b + 16
		g = 0
	}
	m.G0 = e + 16
	return g
}
func Fn7187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, h, e, s, t, u, b, v, w, x, i, y, j, z, A, B int32
	var d, f, k, C, D, E, l, F, G, H, n, I, o, J, c, K int32
	var L, p, N, q, g int32
	_, _ = y, B
	r = m.G0
	h = 16
	e = r - h
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&h != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if j == 1 {
			d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			f = d & 32
			switch int32(uint32(d)>>2)&7 + -1 {
			case 0:
				if f == 0 {
					D = *(*int32)(unsafe.Add(a, uint32(l1+28)))
					E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
					c = E
				} else {
					if d&64 != 0 {
						k = 20
					} else {
						k = 28
					}
					C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
					c = C
				}
			case 1:
				if f == 0 {
					G = *(*int32)(unsafe.Add(a, uint32(l1+28)))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
					c = H
				} else {
					if d&64 != 0 {
						l = 20
					} else {
						l = 28
					}
					F = int32(*(*uint16)(unsafe.Add(a, uint32(l1+l))))
					c = F
				}
			default:
				if f == 0 {
					I = *(*int32)(unsafe.Add(a, uint32(l1+28)))
					o = I
				} else {
					if d&64 != 0 {
						n = 20
					} else {
						n = 28
					}
					o = l1 + n
				}
				J = *(*int32)(unsafe.Add(a, uint32(o)))
				c = J
			}
			if 1114111 < uint32(c) {
				p = 0
			} else {
				K = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[91]))))
				L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<8|c&127<<1)+uint32(_consts[92]))))
				p = L
			}
			N = int32(*(*uint16)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[94]))))
			if int32(uint32(N)>>9)&1 != 0 {
				q = 19571608
			} else {
				q = 19571624
			}
			g = q
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = j
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[8]))
			B = Fn4454(m, A, 16918096, e)
			a = m.M
			g = z
		}
	} else {
		u = m.G0
		b = u - 16
		m.G0 = b
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		if l1 != 19619644 {
			w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			x = *(*int32)(unsafe.Add(a, uint32(w+12)))
			i = x
		} else {
			i = 16896318
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
		*(*int32)(unsafe.Add(a, uint32(b))) = 16885726
		y = Fn4454(m, v, 16823403, b)
		a = m.M
		m.G0 = b + 16
		g = 0
	}
	m.G0 = e + 16
	return g
}
func Fn7269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, H, b, I, h, p, J, K, L, N, O, P, q, k, Q, R int32
	var S, r, T, e, U, s, t, u, v, l, w, V, W, X, Y, Z int32
	var aa, c, ab, ac, ad, n, ae, af, x, y, z, ag, f, ah, A, B int32
	var C, D, o, E, i, F, G, j, ai, aj, ak, al, am, an, d int32
	g = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	I = m.G0
	h = I - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	p = 4
	J = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&p != 0 {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, N, 16900702)
	a = m.M
	q = L
h:
	m.G0 = h + 16
	if q == 0 {
		d = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = b + 12
	T = m.G0
	e = T - 32
	m.G0 = e
	if R == 2147483647 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 50
c:
	w = -1
k:
	m.G0 = e + 32
	if -1 < w {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	W = m.T0[V].(func(*base.Module) int32)(m)
	a = m.M
	d = W
a:
	m.G0 = b + 32
	return d
g:
	O = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = Fn4600(m, l1, l1+16, O, 16786739, h+12, 0)
	a = m.M
	q = P
	goto h
i:
	if uint32(k) < 1025 {
		goto m
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[160]))
	Fn4467(m, aa, 16906603)
	a = m.M
	d = Z
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = Fn1784(m, X)
	a = m.M
	d = Y
	goto a
j:
	if S != 3 {
		goto n
	}
	U = Fn9199(m, Q, e)
	a = m.M
	if U == 0 {
		goto o
	}
	t = 8
p:
	*(*int32)(unsafe.Add(a, _consts[138])) = t
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[138])) = 50
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	v = 4
	if uint32(u) < uint32(v) {
		goto r
	}
	l = v
s:
	if l == 0 {
		goto t
	}
	base.MemoryCopy(m, b+16, e+28, l)
t:
	*(*int32)(unsafe.Add(a, uint32(r))) = 4
	w = 0
	goto k
o:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 254 <= uint32((s+-7)&255) {
		goto q
	}
	t = 57
	goto p
r:
	l = u
	goto s
m:
	c = Fn774(m, k, 0)
	a = m.M
	if c == 0 {
		d = g
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if n == 0 {
		x = c
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if ae == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(n+20)))
	y = af
v:
	z = b + 20
	ag = m.G0
	f = ag - 32
	m.G0 = f
	if ac == 2147483647 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 50
e:
	E = -1
x:
	m.G0 = f + 32
	if -1 < E {
		goto y
	}
	if c == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if i == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if ai != 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = c
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	al = m.T0[ak].(func(*base.Module) int32)(m)
	a = m.M
	d = al
	goto a
y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = Fn776(m, c, am)
	a = m.M
	d = an
	goto a
d:
	y = x
	goto v
u:
	x = n + 16
	goto d
w:
	if ad != 3 {
		goto B
	}
	ah = Fn9199(m, ab, f)
	a = m.M
	if ah == 0 {
		goto C
	}
	B = 8
D:
	*(*int32)(unsafe.Add(a, _consts[138])) = B
	goto e
B:
	*(*int32)(unsafe.Add(a, _consts[138])) = 50
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	C = *(*int32)(unsafe.Add(a, uint32(z)))
	D = 4
	if uint32(C) < uint32(D) {
		goto F
	}
	o = D
G:
	if o == 0 {
		goto H
	}
	base.MemoryCopy(m, y, f+28, o)
H:
	*(*int32)(unsafe.Add(a, uint32(z))) = 4
	E = 0
	goto x
C:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 254 <= uint32((A+-7)&255) {
		goto E
	}
	B = 57
	goto D
F:
	o = C
	goto G
f:
	goto A
z:
	Fn2582(m, c)
	a = m.M
	goto f
}
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, d, r, s, t, e, i, u, v, f, j, k, w, x, y int32
	var l, z, I, A, n, o, B, g, J, C, D, E, K, p, h, q int32
	var F, G, b int32
	H = m.G0
	c = H - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		t = l1
		goto e
	}
c:
	d = 0
	r = 1
	s = Fn4625(m, l1, l2, d, l3, 19886556, r, r, d, d, c+4)
	a = m.M
	if s == d {
		b = d
		goto a
	}
	t = s
e:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	i = *(*int32)(unsafe.Add(a, uint32(e+4)))
	u = 12
	v = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	f = *(*int32)(unsafe.Add(a, uint32(v+u)))
	if i == f {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto g
	}
	k = i
h:
	if k != f {
		goto i
	}
	o = 1
d:
	if o == 0 {
		goto j
	}
f:
	B = 19619644
	g = e + 80
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J != 0 {
		b = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 816
	D = C + 820
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e+84))) = E
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	b = B
a:
	m.G0 = c + 16
	return b
j:
	K = *(*int32)(unsafe.Add(a, uint32(v+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	p = 0
	h = Fn920(m, 19706028, c+8, -2147483646, p)
	a = m.M
	if h == p {
		b = p
		goto a
	}
	q = 19619644
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		b = q
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		b = q
		goto a
	}
	Fn2323(m, h)
	a = m.M
	b = q
	goto a
b:
	o = n
	goto d
g:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if y < 1 {
		n = x
		goto b
	}
	l = j + 16
	z = y
k:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if I == f {
		goto l
	}
	A = z + -1
	if A == 0 {
		n = x
		goto b
	}
	l = l + 4
	z = A
	goto k
m:
	n = base.B2i32(f == 19638760)
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if w != 0 {
		k = w
		goto h
	}
	goto m
l:
	o = 1
	goto d
}
func Fn7294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, c, d, r, s, t, e, h, u, v, f, i, j, w, x, y int32
	var k, z, J, A, l, n, B, C, o, D, E, F, K, p, g, q int32
	var G, H, b int32
	I = m.G0
	c = I - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		t = l1
		goto e
	}
c:
	d = 0
	r = 1
	s = Fn4625(m, l1, l2, d, l3, 19886700, r, r, d, d, c+4)
	a = m.M
	if s == d {
		b = d
		goto a
	}
	t = s
e:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	h = *(*int32)(unsafe.Add(a, uint32(e+4)))
	u = 12
	v = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	f = *(*int32)(unsafe.Add(a, uint32(v+u)))
	if h == f {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto g
	}
	j = h
h:
	if j != f {
		goto i
	}
	n = 1
d:
	if n == 0 {
		goto j
	}
f:
	B = 19619644
	C = e + 80
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	if o == 0 {
		b = B
		goto a
	}
	D = e + 84
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(o+4))) = E
	F = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	b = B
a:
	m.G0 = c + 16
	return b
j:
	K = *(*int32)(unsafe.Add(a, uint32(v+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	p = 0
	g = Fn920(m, 19710356, c+8, -2147483646, p)
	a = m.M
	if g == p {
		b = p
		goto a
	}
	q = 19619644
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		b = q
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		b = q
		goto a
	}
	Fn2323(m, g)
	a = m.M
	b = q
	goto a
b:
	n = l
	goto d
g:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y < 1 {
		l = x
		goto b
	}
	k = i + 16
	z = y
k:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J == f {
		goto l
	}
	A = z + -1
	if A == 0 {
		l = x
		goto b
	}
	k = k + 4
	z = A
	goto k
m:
	l = base.B2i32(f == 19638760)
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if w != 0 {
		j = w
		goto h
	}
	goto m
l:
	n = 1
	goto d
}
func Fn7389(m *base.Module, l0 int32) {
	a := m.M
	var s, T, c, t, d, h, U, V, u, e, v, w, x, W, b, X int32
	var y, i, z, Y, j, A, Z, B, C, aa, f, ab, D, k, E, F int32
	var G, ac, l, ad, H, n, I, J, K, o, ae, af, L, p, N, q int32
	var O, r, P, g, Q, R, S int32
	s = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	t = 4
	d = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	h = *(*int32)(unsafe.Add(a, uint32(d+8)))
	U = *(*int32)(unsafe.Add(a, uint32(d+t)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&2 != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d+8)))
		if s < u {
			e = s
		} else {
			e = u
		}
		if h < e {
			x = e
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(d+8)))
			if h < v {
				w = h
			} else {
				w = v
			}
			x = w
		}
		W = Fn1703(m, d, e, x)
		a = m.M
		b = W
	} else {
		Fn4503(m, 16937432, 768)
		a = m.M
		b = 0
	}
	if b == 0 {
		l = 0
		ad = m.G0
		H = 16
		n = ad - H
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
		Fn4472(m, 16813477, l, l)
		a = m.M
		m.G0 = n + H
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if X < 1 {
		} else {
			y = 0
			i = y
			z = y
			for {
				Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
				j = *(*int32)(unsafe.Add(a, uint32(Y+i)))
				A = *(*int32)(unsafe.Add(a, uint32(j+16)))
				Z = *(*int32)(unsafe.Add(a, uint32(j+20)))
				B = *(*int32)(unsafe.Add(a, uint32(j+24)))
				if B == 19619644 {
					C = 0
				} else {
					C = B
				}
				aa = *(*int32)(unsafe.Add(a, _consts[1]))
				f = Fn900(m, aa, A, Z, C)
				a = m.M
				if f != 0 {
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
				} else {
					*(*int32)(unsafe.Add(a, uint32(c))) = A
					ab = m.G0
					D = 16
					k = ab - D
					m.G0 = k
					*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
					Fn4472(m, 16960752, c, 0)
					a = m.M
					m.G0 = k + D
				}
				G = z + 1
				ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
				if G < ac {
					i = i + 4
					z = G
					continue
				}
				break
				break
			}
		}
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = J
			if J != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	K = 4
	o = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	ae = *(*int32)(unsafe.Add(a, uint32(o+K)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&2 != 0 {
		L = o + 12
		p = *(*int32)(unsafe.Add(a, uint32(L)))
		if p != 0 {
			*(*int64)(unsafe.Add(a, uint32(L))) = 0
			N = o + 8
			q = *(*int32)(unsafe.Add(a, uint32(N)))
			O = 0
			*(*int32)(unsafe.Add(a, uint32(N))) = O
			if q+-1 < O {
			} else {
				r = q<<2 + p + -4
				P = q
				for {
					g = *(*int32)(unsafe.Add(a, uint32(r)))
					if g == 0 {
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(g)))
						if 1073741823 < Q {
						} else {
							R = Q + -1
							*(*int32)(unsafe.Add(a, uint32(g))) = R
							if R != 0 {
							} else {
								Fn2323(m, g)
								a = m.M
							}
						}
					}
					S = P + -1
					if 0 < S {
						r = r + -4
						P = S
						continue
					}
					break
					break
				}
			}
			Fn2582(m, p)
			a = m.M
		} else {
		}
	} else {
		Fn4503(m, 16937432, 1574)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn7475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ag, c, F, ah, ai, aj, n, ak, al, am, o, G, an, H, ao int32
	var I, v, ap, aq, p, ar, h, as, at, J, K, e, L, au, N, w int32
	var av, O, P, Q, R, aw, S, ax, T, x, ay, az, aA, d, y, aB int32
	var aC, U, z, aD, b, aE, aF, i, A, V, aG, aH, aI, aJ, aK, aL int32
	var B, W, aM, aN, C, aO, X, aP, Y, aQ, q, r, aR, aS, j, aT int32
	var Z, s, aa, ab, f, aU, ac, ad, D, E, ae, k, g, aV int32
	var l, aW, af, t int64
	_, _, _ = aN, aT, aU
	u = 0
	l = 0
	ag = m.G0
	c = ag - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	if l2 == 3 {
		goto n
	}
	F = 3
	ah = Fn4626(m, 16889864, l2, F, F)
	a = m.M
	if ah == 0 {
		g = u
		goto a
	}
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = m.G0
	n = aj - 16
	m.G0 = n
	ak = Fn1789(m, ai, n+12)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if al == 0 {
		o = ak
		goto o
	}
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, am, 16788227)
	a = m.M
	o = -1
o:
	m.G0 = n + 16
	if o != -1 {
		goto p
	}
	G = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if H == G {
		I = G
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ao
q:
	if I != 0 {
		g = u
		goto a
	}
p:
	v = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = Fn524(m, ap, c, v)
	a = m.M
	if aq != 0 {
		g = v
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ar = m.G0
	h = ar - 16
	m.G0 = h
	if p != 0 {
		goto r
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	t = -1
e:
	m.G0 = h + 16
	R = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if S == R {
		T = R
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = ax
s:
	if T != 0 {
		g = v
		goto a
	}
t:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, x)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = m.G0
	d = aA - 48
	m.G0 = d
	if -1 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 28
	b = -1
f:
	m.G0 = d + 48
	if x != 0 {
		goto v
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aV == 0 {
		goto w
	}
	Fn519(m, c)
	a = m.M
w:
	m.G0 = c + 48
	return g
r:
	as = *(*int32)(unsafe.Add(a, uint32(p+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+84)))
	J = at & 16777216
	if J != 0 {
		e = p
		goto g
	}
	K = Fn509(m, p)
	a = m.M
	if K != 0 {
		e = K
		goto g
	}
	t = -1
	goto e
g:
	L = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(L) {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(au * (1 - L&3))
	O = 0
y:
	if J != 0 {
		goto c
	}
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
c:
	aW = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if O != 0 {
		goto z
	}
	af = aW
A:
	t = af
	goto e
x:
	N = 8
	w = 1
	av = Fn1805(m, e, h+N, N, w, w, w)
	a = m.M
	O = int32(uint32(av) >> 31)
	goto y
z:
	af = -1
	goto A
d:
	if 1029 < uint32(b+5) {
		goto B
	}
	k = b<<4 + 19674560
b:
	g = k
	goto a
h:
	if b != -1 {
		goto d
	}
	C = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if X == C {
		Y = C
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aP
C:
	if Y != 0 {
		g = C
		goto a
	}
	goto d
i:
	if -1 < b {
		goto d
	}
	W = 0
	aM = *(*int32)(unsafe.Add(a, _consts[160]))
	aN = Fn4495(m, aM, W, W)
	a = m.M
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ay
	y = Fn9207(m, o, d+40, 1, t, d+36)
	a = m.M
	if y == 0 {
		goto D
	}
	if y != 76 {
		z = y
		goto j
	}
	aB = Fn9199(m, o, d+8)
	a = m.M
	if aB != 0 {
		z = 76
		goto j
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aC&64 != 0 {
		goto E
	}
	U = 8
F:
	z = U
j:
	*(*int32)(unsafe.Add(a, _consts[138])) = z
	b = -1
	goto f
D:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b = aD
	goto f
E:
	U = 70
	goto F
G:
	if -1 < b {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, _consts[138]))
	if aE != 27 {
		goto i
	}
	aF = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	A = i + 12
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V&16 == aF {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aG & -17
	Fn4587(m, i)
	a = m.M
H:
	if V&8 == 0 {
		goto k
	}
	aH = Fn4669(m, i)
	a = m.M
	if 0 <= aH {
		goto k
	}
	B = -1
l:
	if B == 0 {
		goto t
	}
	goto h
v:
	Fn5299(m, x)
	a = m.M
	goto G
k:
	aI = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aJ = Fn5362(m)
	a = m.M
	if aJ == 0 {
		goto m
	}
	aK = Fn5336(m)
	a = m.M
	if aI != aK {
		goto m
	}
	aL = Fn7546(m, i)
	a = m.M
	if !(0 <= aL) {
		B = -1
		goto l
	}
m:
	B = 0
	goto l
B:
	if 2147483646 < uint32(b+1073741823) {
		goto I
	}
	aQ = 0
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if r == aQ {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17]))) = aS + -1
	Fn2386(m, r)
	a = m.M
	s = r
K:
	aa = b >> 31
	*(*int32)(unsafe.Add(a, uint32(s+12))) = b ^ aa - aa
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(s+ab))) = int32(uint32(b)>>30)&2 | ab
	k = s
	goto b
I:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto L
	}
	aU = Fn4493(m)
	a = m.M
	k = 0
	goto b
J:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aT = Fn4493(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	Z = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = Z + 1
M:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	s = j
	goto K
L:
	ac = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	ad = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = ad + 1
N:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	D = f + 12
	E = b ^ ac - ac
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = E & 1073741823
	ae = int32(uint32(E) >> 30)
	if ae != 0 {
		D = D + 4
		E = ae
		goto O
	}
	k = f
	goto b
}
func Fn7547(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, z, d, k, c, l, A, B, n, C, D, o, E, p, F, e int32
	var q, G, h, H, r, s, I, t, i, u, J, K, L, N, v, j int32
	var w, O, P, f, Q, x, R, y, S, b int32
	_, _, _ = J, N, Q
	g = l0
	z = m.G0
	d = z - 16
	m.G0 = d
	if 4294967232 <= uint32(g+-65) {
		goto d
	}
	b = -1
a:
	m.G0 = d + 16
	return b
d:
	k = g << 3
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[162]))
	if l == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if A != 19610276 {
		goto b
	}
	B = Fn2344(m, c, l, 2)
	a = m.M
	if B == 1 {
		b = 0
		goto a
	}
b:
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	if n == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C != 19610276 {
		goto c
	}
	D = Fn2344(m, c, n, 2)
	a = m.M
	if D == 1 {
		b = 0
		goto a
	}
c:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164]))) = o
	*(*int32)(unsafe.Add(a, _consts[165])) = o
	E = *(*int32)(unsafe.Add(a, _consts[166]))
	p = E + 12
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F | 2
	e = 0
	q = *(*int32)(unsafe.Add(a, _consts[167]))
	if q == -1 {
		b = e
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(g)
e:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = G
	h = Fn9189(m, q, d+15, 1)
	a = m.M
	if -1 < h {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[138]))
	if H == 27 {
		goto e
	}
f:
	if h < 0 {
		goto g
	}
	r = h
h:
	if -1 < r {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[138]))
	I = *(*int32)(unsafe.Add(a, _consts[168]))
	if I != 0 {
		goto i
	}
	if s == 6 {
		b = e
		goto a
	}
i:
	t = 19667112
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if i != 0 {
		goto j
	}
	u = 1
k:
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(u)
	if i == 0 {
		goto l
	}
	Fn5082(m, t)
	a = m.M
l:
	J = 19667116
	K = *(*int32)(unsafe.Add(a, _consts[170]))
	L = *(*int32)(unsafe.Add(a, _consts[171]))
	if K == L {
		goto m
	}
	N = 19670732
	v = *(*int32)(unsafe.Add(a, _consts[172]))
	j = v * 12
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174]))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = 3499
	w = 1
	O = base.I32_rem_s(v+w, int32(300))
	*(*int32)(unsafe.Add(a, _consts[172])) = O
	P = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = P + w
m:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	Q = base.B2i32(f == 1)
	if f == 1 {
		goto n
	}
	x = f
o:
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(x)
	if f == 1 {
		goto p
	}
	Fn5083(m, t)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, _consts[166]))
	y = R + 12
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = S | 4
	b = e
	goto a
g:
	r = -1
	goto h
j:
	u = i
	goto k
n:
	x = 0
	goto o
}
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, d, k, l, n, o, e, i, p, q, r, s, b, f, g, u int32
	var v, w, x, j, y, c, h int32
	_ = w
	t = m.G0
	d = t - 16
	m.G0 = d
	if l3 == 0 {
		b = l0
		f = l1
		g = l2
		goto b
	}
	if uint32(l2) < 1000000 {
		e = l1
		i = l2
		goto c
	}
	k = 1000000
	l = base.I32_div_s(l2, k)
	n = l*-1000000 + l2
	o = n >> 31
	e = l + l1 + o
	i = o&k + n
c:
	if uint32(e) < 86400 {
		b = l0
		f = e
		g = i
		goto b
	}
	p = 86400
	q = base.I32_div_s(e, p)
	r = q*-86400 + e
	s = r >> 31
	b = q + l0 + s
	f = s&p + r
	g = i
b:
	if uint32(b+999999999) < 1999999999 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 999999999
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = Fn4454(m, v, 16935353, d)
	a = m.M
	h = u
a:
	m.G0 = d + 16
	return h
d:
	if f|b|g != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[176]))
	if l4 == x {
		h = 19897396
		goto a
	}
e:
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l4+152)))
	c = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l4, j)
	a = m.M
	if c == j {
		h = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = g
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+12))) = b
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	h = c
	goto a
}
func Fn7598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, b, o, p, e, q, r, c, s, t, u, f, d, v int32
	var y, g, h, i, z, w, A, B, j, x int32
	k = l0 + -1
	l = 146097
	n = base.I32_div_s(k, l)
	b = k - n*l
	o = 36524
	p = base.I32_div_s(b, o)
	e = b - p*o
	q = 1461
	r = base.I32_div_s(e, q)
	c = e - r*q
	s = base.I32_div_s(base.I32_extend16_s(c), int32(365))
	t = base.I32_extend16_s(s) + (r<<2 + (p*100 + n*400))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	if c == 1460 {
		goto c
	}
	if b != 146096 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	return
d:
	u = 365
	f = base.I32_extend16_s(c - s*u)
	d = (f + 50) >> 5
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 2
	y = *(*int32)(unsafe.Add(a, uint32(d<<(uint(v)%32))+uint32(_consts[177])))
	g = y + base.B2i32(v < d)&base.B2i32(uint32(c+-1095) < uint32(u))&(base.B2i32(e < 35064)|base.B2i32(uint32(b+-109572) < 36524))
	if g <= f {
		x = g
		goto e
	}
	h = d + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != 2 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&3 != 0 {
		goto a
	}
	z = base.I32_rem_u_s(i, int32(400))
	w = 29
	A = base.I32_rem_u_s(i, int32(100))
	if A != 0 {
		j = w
		goto b
	}
	if z == 0 {
		j = w
		goto b
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[178])))
	j = B
b:
	x = g - j
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f - x + 1
	return
}
func Fn7604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, b, w, l, W, d, n, o, X, c, p, Y, Z, aa, x, y int32
	var e, ab, z, A, ac, B, ad, C, D, ae, E, F, G, af, g, H int32
	var I, J, h, i, q, f, r, K, ag, L, ah, ai, j, s, k, t int32
	var u, N, O, aj, ak, P, Q, v, R, S, T, U int32
	_ = ae
	V = m.G0
	b = V - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[179])))
	if w != 0 {
		d = w
		goto h
	}
	l = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[179]))) = l
	if l != 0 {
		d = l
		goto h
	}
	Fn4479(m)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[179])))
	d = W
h:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = 19707652
	o = b + 8
	X = m.G0
	c = X - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if p == 19614240 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if Y&536870912 != 0 {
		goto c
	}
	Z = Fn2866(m, p, 19614240)
	a = m.M
	if Z != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	q = -1
i:
	m.G0 = c + 16
	if q < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto a
	}
	if f == 19619644 {
		goto a
	}
	r = b + 12
	if f != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	Fn4503(m, 16937649, 983)
	a = m.M
	t = -1
j:
	if -1 < t {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	if O != 0 {
		goto b
	}
	Fn2323(m, u)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	U = -1
o:
	m.G0 = b + 16
	return U
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	U = base.B2i32(T != 0)
	goto o
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj != 19619644 {
		goto d
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	P = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, _consts[56])) = Q
	if Q != 0 {
		goto d
	}
	Fn2323(m, 19619644)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	if S != 0 {
		goto a
	}
	Fn2323(m, v)
	a = m.M
	goto a
c:
	aa = *(*int32)(unsafe.Add(a, _consts[180]))
	if aa != 19646544 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, _consts[181]))
	if x != -1 {
		G = x
		goto k
	}
p:
	y = Fn2347(m, n)
	a = m.M
	if y != -1 {
		G = y
		goto k
	}
	e = Fn4477(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if ab == z {
		goto q
	}
	Fn4456(m, e)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	q = -1
	goto i
k:
	af = Fn1934(m, d, n, G, c+12)
	a = m.M
	if af != -3 {
		goto r
	}
	h = 0
	i = -1
f:
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	q = i
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if A != 19614240 {
		goto s
	}
	C = 17017318
	D = z
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	ae = Fn4454(m, D, C, c)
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
	goto e
s:
	ac = Fn2866(m, A, 19614240)
	a = m.M
	if ac != 0 {
		goto u
	}
	B = 17017359
v:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	C = B
	D = ad
	goto t
u:
	B = 17017318
	goto v
r:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		H = 0
		h = H
		i = H
		goto f
	}
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		h = g
		i = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	h = g
	i = I
	goto f
m:
	K = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if K == 19649256 {
		goto g
	}
	ag = Fn2866(m, K, 19649256)
	a = m.M
	if ag != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if L == 19649712 {
		goto g
	}
	if L != 19649924 {
		ah = 0
		*(*int32)(unsafe.Add(a, uint32(r))) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ai, 16882270)
		a = m.M
		t = -1
		goto j
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if j == 19619644 {
		k = 0
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s < 1 {
		k = 0
		goto l
	}
	if 1073741823 < uint32(s) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
w:
	k = j
l:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	t = base.B2i32(k != 0)
	goto j
}
func Fn7611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, w, i, j, x, y, z, k, A, Y, B, l, n, o, C, p int32
	var q, D, E, F, r, G, Z, H, s, t, g, b, d, I, J, u int32
	var aa, e, K, ab, L, N, O, ac, P, ad, ae, af, ag, ah, f, Q int32
	var R, S, T, v, U, V, W, X, c int32
	_ = ah
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 19897088 {
		goto k
	}
	w = 19897088
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto l
	}
	j = h
m:
	if j != w {
		goto n
	}
	n = 1
d:
	if n == 0 {
		return 19620436
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 19897088 {
		goto e
	}
	C = 19897088
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto o
	}
	q = o
p:
	if q != C {
		goto q
	}
	t = 1
f:
	if t != 0 {
		goto e
	}
	return 19620436
b:
	n = l
	goto d
l:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if z < 1 {
		l = y
		goto b
	}
	k = i + 16
	A = z
r:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y == w {
		goto s
	}
	B = A + -1
	if B == 0 {
		l = y
		goto b
	}
	k = k + 4
	A = B
	goto r
t:
	l = 0
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if x != 0 {
		j = x
		goto m
	}
	goto t
s:
	n = 1
	goto d
e:
	g = 0
	b = Fn7609(m, l0)
	a = m.M
	if b == g {
		c = g
		goto a
	}
	d = Fn7609(m, l1)
	a = m.M
	if d != 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		c = g
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	u = 0
	if J == u {
		W = b
		X = u
		goto g
	}
	c = u
a:
	return c
c:
	t = s
	goto f
o:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if F < 1 {
		s = E
		goto c
	}
	r = p + 16
	G = F
v:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z == C {
		goto w
	}
	H = G + -1
	if H == 0 {
		s = E
		goto c
	}
	r = r + 4
	G = H
	goto v
x:
	s = 0
	goto c
q:
	D = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if D != 0 {
		q = D
		goto p
	}
	goto x
w:
	t = 1
	goto f
g:
	Fn2323(m, W)
	a = m.M
	c = X
	goto a
u:
	aa = m.G0
	e = aa - 16
	m.G0 = e
	K = Fn540(m, b, d, 12)
	a = m.M
	if K != 19620436 {
		f = K
		goto y
	}
	ab = 0
	L = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = N
	if N != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	O = 4
	ac = *(*int32)(unsafe.Add(a, uint32(d+O)))
	P = 12
	ad = *(*int32)(unsafe.Add(a, uint32(ac+P)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+O)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+P)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 17031056
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = Fn4454(m, ag, 17025835, e)
	a = m.M
	f = ab
y:
	m.G0 = e + 16
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	if f == 0 {
		c = g
		goto a
	}
	v = Fn7606(m, f, 19897088)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		c = v
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		c = v
		goto a
	}
	W = f
	X = v
	goto g
}
func Fn7675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, g, l, n, o, h, v, w, x, e, y, z, A, p, B int32
	var C, D, E, q, r, j, F, c, i, G, H, I, d, k, s, t int32
	var f int32
	_ = B
	u = m.G0
	b = u - 48
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		o = l1
		goto d
	}
c:
	g = 0
	l = 1
	n = Fn4625(m, l1, l2, g, l3, 19899140, l, l, g, g, b+44)
	a = m.M
	if n == g {
		f = g
		goto a
	}
	o = n
d:
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	v = *(*int32)(unsafe.Add(a, uint32(h+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&16 != 0 {
		goto e
	}
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	if h != 19619644 {
		goto f
	}
	p = 16896318
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17022679
	*(*int32)(unsafe.Add(a, uint32(e))) = 16897126
	B = Fn4454(m, y, 16823403, e)
	a = m.M
	m.G0 = e + 16
	f = 0
a:
	m.G0 = b + 48
	return f
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = -1
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	q = 16
	*(*int32)(unsafe.Add(a, uint32(b+q))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294969196
	r = 16873596
	j = 0
	F = m.G0
	c = F - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	i = Fn5126(m, r, j)
	a = m.M
	if i < j {
		d = j
		goto b
	}
	if i != 0 {
		goto h
	}
	d = 19619644
b:
	m.G0 = c + 16
	if d != 0 {
		goto i
	}
	f = 0
	goto a
f:
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+12)))
	p = A
	goto g
i:
	k = Fn7643(m, l0, h, d, 19619644)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		f = k
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		f = k
		goto a
	}
	Fn2323(m, d)
	a = m.M
	f = k
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if i == 1 {
		H = Fn5127(m, c+8, c+4)
		a = m.M
		d = H
		goto b
	}
	I = Fn5128(m, c+8, c+4, 0, i)
	a = m.M
	d = I
	goto b
}
func Fn7708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, b, l, c, i, K, n, o, f, p, q, g, r, s, t int32
	var L, u, v, N, h, O, P, Q, R, w, x, y, j, S, z, T int32
	var A, B, C, D, U, E, V, k, d, W, F, G, H, e int32
	var X int64
	_ = R
	I = 0
	J = m.G0
	b = J - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[140]))
	c = Fn3310(m, 17001968)
	a = m.M
	if c != 0 {
		i = 0
		K = *(*int32)(unsafe.Add(a, _consts[21]))
		if l != 0 {
			n = l
		} else {
			n = K
		}
		o = 0
		f = Fn3700(m, c, n, 1, o, o)
		a = m.M
		if f != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < p {
				g = i
			} else {
				q = p + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = q
				if q != 0 {
					g = i
				} else {
					Fn2323(m, f)
					a = m.M
					g = i
				}
			}
		} else {
			g = -1
		}
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
		t = g
	} else {
		t = -1
	}
	if t != 0 {
		e = I
	} else {
		L = Fn5430(m, l1, b+40, b+36, 1000000, 2)
		a = m.M
		if L != -1 {
			u = *(*int32)(unsafe.Add(a, uint32(b)+36))
			v = 0
			X = *(*int64)(unsafe.Add(a, uint32(b)+40))
			N = m.G0
			h = N - 16
			m.G0 = h
			*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
			O = Fn9374(m, h+8, b+48)
			a = m.M
			if O != 0 {
				w = v
			} else {
				P = *(*int32)(unsafe.Add(a, _consts[138]))
				if P != 0 {
				} else {
					*(*int32)(unsafe.Add(a, _consts[138])) = 28
				}
				Q = *(*int32)(unsafe.Add(a, _consts[160]))
				R = Fn4497(m, Q)
				a = m.M
				w = -1
			}
			m.G0 = h + 16
			if w != 0 {
				e = v
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(b)+48))
				y = 59
				if x < y {
					j = x
				} else {
					j = y
				}
				S = *(*int32)(unsafe.Add(a, uint32(b)+64))
				z = S + 1
				T = *(*int32)(unsafe.Add(a, uint32(b)+68))
				A = T + 1900
				B = *(*int32)(unsafe.Add(a, uint32(b)+52))
				C = *(*int32)(unsafe.Add(a, uint32(b)+56))
				D = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if l0 != 19900044 {
					*(*int32)(unsafe.Add(a, uint32(b+28))) = 19619644
					*(*int32)(unsafe.Add(a, uint32(b+24))) = u
					*(*int32)(unsafe.Add(a, uint32(b+20))) = j
					E = 16
					*(*int32)(unsafe.Add(a, uint32(b+E))) = B
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
					*(*int32)(unsafe.Add(a, uint32(b))) = A
					V = m.G0
					k = V - E
					m.G0 = k
					*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
					d = Fn5130(m, 16963165, b)
					a = m.M
					if d != 0 {
						W = Fn901(m, l0, d, 0)
						a = m.M
						F = *(*int32)(unsafe.Add(a, uint32(d)))
						if 1073741823 < F {
						} else {
							G = F + -1
							*(*int32)(unsafe.Add(a, uint32(d))) = G
							if G != 0 {
							} else {
								Fn2323(m, d)
								a = m.M
							}
						}
						H = W
					} else {
						H = 0
					}
					m.G0 = k + 16
					e = H
				} else {
					U = Fn7580(m, A, z, D, C, B, j, u, 19619644, 0, 19900044)
					a = m.M
					e = U
				}
			}
		} else {
			e = 0
		}
	}
	m.G0 = b + 96
	return e
}
func Fn7741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, j, d, J, f, k, l, e, u, g, v, w, n, x, o, p int32
	var y, z, A, q, B, K, C, r, s, t, L, N, O, b, P, Q int32
	var R, D, S, E, F, h, T, U, V, c, W, X, Y, G, Z, H int32
	var aa, i int32
	_, _ = S, Z
	I = m.G0
	j = I - 16
	m.G0 = j
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	k = l1 + 16
	l = J + d
c:
	e = 0
	u = Fn4625(m, k, d, l2, e, 19901188, 1, 2, e, e, j+8)
	a = m.M
	if u == e {
		i = e
		goto a
	}
	g = u
	v = l
h:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if n == 19897088 {
		E = w
		goto d
	}
	x = 19897088
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto i
	}
	p = n
j:
	if p != x {
		goto k
	}
	s = 1
e:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		E = t
		goto d
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[182]))
	O = m.G0
	b = O - 16
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if t != 19619644 {
		goto l
	}
	D = 16896318
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17022586
	*(*int32)(unsafe.Add(a, uint32(b))) = 16895240
	S = Fn4454(m, P, 16823403, b)
	a = m.M
	m.G0 = b + 16
	i = L
a:
	m.G0 = j + 16
	return i
g:
	f = l1 + 16
	if f == 0 {
		k = f
		l = d
		goto c
	}
	if 2 <= uint32(d+-1) {
		k = f
		l = d
		goto c
	}
	g = f
	v = d
	goto h
d:
	if v == 1 {
		H = 0
		goto f
	}
	F = 4
	h = *(*int32)(unsafe.Add(a, uint32(g+F)))
	T = *(*int32)(unsafe.Add(a, uint32(h+F)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&16 != 0 {
		H = h
		goto f
	}
	V = m.G0
	c = V - 16
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	if h != 19619644 {
		goto n
	}
	G = 16896318
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17028426
	*(*int32)(unsafe.Add(a, uint32(c))) = 16895240
	Z = Fn4454(m, W, 16823403, c)
	a = m.M
	m.G0 = c + 16
	i = 0
	goto a
b:
	s = r
	goto e
i:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if A < 1 {
		r = z
		goto b
	}
	q = o + 16
	B = A
p:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if K == x {
		goto q
	}
	C = B + -1
	if C == 0 {
		r = z
		goto b
	}
	q = q + 4
	B = C
	goto p
r:
	r = 0
	goto b
k:
	y = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if y != 0 {
		p = y
		goto j
	}
	goto r
q:
	s = 1
	goto e
l:
	Q = *(*int32)(unsafe.Add(a, uint32(t+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	D = R
	goto m
f:
	aa = Fn7684(m, E, H)
	a = m.M
	i = aa
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	G = Y
	goto o
}
func Fn7772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, d, O, i, P, Q, R, e, S, T, U, w, V, x, j, W int32
	var X, b, Y, l, Z, n, aa, y, o, ab, r, g, z, A, B, C int32
	var s, D, E, F, t, G, H, ac, k, I, ad, ae, af, f, ag, ah int32
	var ai, J, aj, u, K, ak, L, v, al, c, p, am, an, ao, q, h int32
	_, _ = V, aj
	N = m.G0
	d = N - 16
	m.G0 = d
	if uint32(l2+-1) < 2 {
		goto f
	}
	O = Fn4626(m, 16910897, l2, 1, 2)
	a = m.M
	if O != 0 {
		goto f
	}
	h = 0
a:
	m.G0 = d + 16
	return h
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto g
	}
	R = m.G0
	e = R - 16
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != 19619644 {
		goto h
	}
	w = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910897
	V = Fn4454(m, S, 16823403, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	x = 0
	if l2 < 2 {
		u = x
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19619644 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3380(m, j, d+12)
	a = m.M
	if b == 0 {
		goto k
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 0 {
		goto l
	}
	I = b - b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == ad {
		u = b
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ae, 16842662)
	a = m.M
k:
	h = 0
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	w = U
	goto i
d:
	K = Fn3356(m, i, 0, u)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16866112
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn5126(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 19619644
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 19619644 {
		goto o
	}
	J = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910897
	aj = Fn4454(m, ag, 16823403, f)
	a = m.M
	m.G0 = f + 16
	h = 0
	goto a
c:
	I = k - b
	goto m
b:
	z = g + -5
	A = g + -4
q:
	B = 4
	C = z + B
	s = A + B
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = s
		goto q
	}
	F = C
	t = s
r:
	G = 1
	H = F + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac != 0 {
		F = H
		t = t + G
		goto r
	}
	k = H
	goto c
l:
	l = b + 1
	if l&3 == 0 {
		g = l
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		g = n
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa == 0 {
		k = n
		goto c
	}
	y = 3
	o = b + y
	if o&y == 0 {
		g = o
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		k = o
		goto c
	}
	r = b + 4
	if r&3 != 0 {
		k = r
		goto c
	}
	g = r
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	J = ai
	goto p
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	if p == 1 {
		an = Fn5127(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, d, O, i, P, Q, R, e, S, T, U, w, V, x, j, W int32
	var X, b, Y, l, Z, n, aa, y, o, ab, r, g, z, A, B, C int32
	var s, D, E, F, t, G, H, ac, k, I, ad, ae, af, f, ag, ah int32
	var ai, J, aj, u, K, ak, L, v, al, c, p, am, an, ao, q, h int32
	_, _ = V, aj
	N = m.G0
	d = N - 16
	m.G0 = d
	if uint32(l2+-1) < 2 {
		goto f
	}
	O = Fn4626(m, 16910910, l2, 1, 2)
	a = m.M
	if O != 0 {
		goto f
	}
	h = 0
a:
	m.G0 = d + 16
	return h
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto g
	}
	R = m.G0
	e = R - 16
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != 19619644 {
		goto h
	}
	w = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910910
	V = Fn4454(m, S, 16823403, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	x = 0
	if l2 < 2 {
		u = x
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19619644 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3380(m, j, d+12)
	a = m.M
	if b == 0 {
		goto k
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 0 {
		goto l
	}
	I = b - b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == ad {
		u = b
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ae, 16842662)
	a = m.M
k:
	h = 0
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	w = U
	goto i
d:
	K = Fn3390(m, i, u)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16866112
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn5126(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 19619644
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 19619644 {
		goto o
	}
	J = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910910
	aj = Fn4454(m, ag, 16823403, f)
	a = m.M
	m.G0 = f + 16
	h = 0
	goto a
c:
	I = k - b
	goto m
b:
	z = g + -5
	A = g + -4
q:
	B = 4
	C = z + B
	s = A + B
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = s
		goto q
	}
	F = C
	t = s
r:
	G = 1
	H = F + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac != 0 {
		F = H
		t = t + G
		goto r
	}
	k = H
	goto c
l:
	l = b + 1
	if l&3 == 0 {
		g = l
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		g = n
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa == 0 {
		k = n
		goto c
	}
	y = 3
	o = b + y
	if o&y == 0 {
		g = o
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		k = o
		goto c
	}
	r = b + 4
	if r&3 != 0 {
		k = r
		goto c
	}
	g = r
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	J = ai
	goto p
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	if p == 1 {
		an = Fn5127(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, d, L, i, N, O, P, e, Q, R, S, v, T, j, U, V int32
	var b, W, l, X, n, Y, w, o, Z, r, g, x, y, z, A, s int32
	var B, C, D, t, E, F, aa, k, G, ab, ac, ad, f, ae, af, ag int32
	var H, ah, I, ai, J, u, aj, c, p, ak, al, am, q, h int32
	_, _ = T, ah
	K = m.G0
	d = K - 16
	m.G0 = d
	if uint32(l2+-1) < 2 {
		goto f
	}
	L = Fn4626(m, 16910807, l2, 1, 2)
	a = m.M
	if L != 0 {
		goto f
	}
	h = 0
a:
	m.G0 = d + 16
	return h
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(i+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 != 0 {
		goto g
	}
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != 19619644 {
		goto h
	}
	v = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910807
	T = Fn4454(m, Q, 16823403, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	if l2 < 2 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19619644 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(j+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&16 == 0 {
		goto j
	}
	b = Fn3380(m, j, d+12)
	a = m.M
	if b == 0 {
		goto k
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W != 0 {
		goto l
	}
	G = b - b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G == ab {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ac, 16842662)
	a = m.M
k:
	h = 0
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(i+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	v = S
	goto i
d:
	I = Fn3405(m, i)
	a = m.M
	if I != 0 {
		goto n
	}
	h = 0
	goto a
j:
	ad = m.G0
	f = ad - 16
	m.G0 = f
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 19619644 {
		goto o
	}
	H = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910807
	ah = Fn4454(m, ae, 16823403, f)
	a = m.M
	m.G0 = f + 16
	h = 0
	goto a
c:
	G = k - b
	goto m
b:
	x = g + -5
	y = g + -4
q:
	z = 4
	A = x + z
	s = y + z
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = s
		goto q
	}
	D = A
	t = s
r:
	E = 1
	F = D + E
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa != 0 {
		D = F
		t = t + E
		goto r
	}
	k = F
	goto c
l:
	l = b + 1
	if l&3 == 0 {
		g = l
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if X == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		g = n
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Y == 0 {
		k = n
		goto c
	}
	w = 3
	o = b + w
	if o&w == 0 {
		g = o
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z == 0 {
		k = o
		goto c
	}
	r = b + 4
	if r&3 != 0 {
		k = r
		goto c
	}
	g = r
	goto b
o:
	af = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+12)))
	H = ag
	goto p
n:
	ai = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	J = 16866112
	u = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	p = Fn5126(m, J, u)
	a = m.M
	if p < u {
		q = u
		goto e
	}
	if p != 0 {
		goto s
	}
	q = 19619644
e:
	m.G0 = c + 16
	h = q
	goto a
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	if p == 1 {
		al = Fn5127(m, c+8, c+4)
		a = m.M
		q = al
		goto e
	}
	am = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	q = am
	goto e
}
func Fn7792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, d, L, i, N, O, P, e, Q, R, S, v, T, j, U, V int32
	var b, W, l, X, n, Y, w, o, Z, r, g, x, y, z, A, s int32
	var B, C, D, t, E, F, aa, k, G, ab, ac, ad, f, ae, af, ag int32
	var H, ah, I, ai, J, u, aj, c, p, ak, al, am, q, h int32
	_, _ = T, ah
	K = m.G0
	d = K - 16
	m.G0 = d
	if uint32(l2+-1) < 2 {
		goto f
	}
	L = Fn4626(m, 16910803, l2, 1, 2)
	a = m.M
	if L != 0 {
		goto f
	}
	h = 0
a:
	m.G0 = d + 16
	return h
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(i+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 != 0 {
		goto g
	}
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != 19619644 {
		goto h
	}
	v = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910803
	T = Fn4454(m, Q, 16823403, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	if l2 < 2 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19619644 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(j+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&16 == 0 {
		goto j
	}
	b = Fn3380(m, j, d+12)
	a = m.M
	if b == 0 {
		goto k
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W != 0 {
		goto l
	}
	G = b - b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G == ab {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ac, 16842662)
	a = m.M
k:
	h = 0
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(i+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	v = S
	goto i
d:
	I = Fn3408(m, i)
	a = m.M
	if I != 0 {
		goto n
	}
	h = 0
	goto a
j:
	ad = m.G0
	f = ad - 16
	m.G0 = f
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 19619644 {
		goto o
	}
	H = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910803
	ah = Fn4454(m, ae, 16823403, f)
	a = m.M
	m.G0 = f + 16
	h = 0
	goto a
c:
	G = k - b
	goto m
b:
	x = g + -5
	y = g + -4
q:
	z = 4
	A = x + z
	s = y + z
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = s
		goto q
	}
	D = A
	t = s
r:
	E = 1
	F = D + E
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa != 0 {
		D = F
		t = t + E
		goto r
	}
	k = F
	goto c
l:
	l = b + 1
	if l&3 == 0 {
		g = l
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if X == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		g = n
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Y == 0 {
		k = n
		goto c
	}
	w = 3
	o = b + w
	if o&w == 0 {
		g = o
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z == 0 {
		k = o
		goto c
	}
	r = b + 4
	if r&3 != 0 {
		k = r
		goto c
	}
	g = r
	goto b
o:
	af = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+12)))
	H = ag
	goto p
n:
	ai = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	J = 16866112
	u = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	p = Fn5126(m, J, u)
	a = m.M
	if p < u {
		q = u
		goto e
	}
	if p != 0 {
		goto s
	}
	q = 19619644
e:
	m.G0 = c + 16
	h = q
	goto a
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	if p == 1 {
		al = Fn5127(m, c+8, c+4)
		a = m.M
		q = al
		goto e
	}
	am = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	q = am
	goto e
}
func Fn7794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, e, R, d, S, T, U, f, V, W, X, y, Y, z, j, Z int32
	var aa, b, ab, l, ac, n, ad, A, o, ae, s, h, B, C, D, E int32
	var t, F, G, H, u, I, J, af, k, K, ag, ah, ai, g, aj, ak int32
	var al, L, am, v, an, ao, ap, w, N, aq, O, ar, as, at, p, au int32
	var P, x, av, c, q, aw, ax, ay, r, i int32
	_, _, _ = Y, am, ap
	Q = m.G0
	e = Q - 16
	m.G0 = e
	if uint32(l2+-1) < 2 {
		goto f
	}
	R = Fn4626(m, 16910951, l2, 1, 2)
	a = m.M
	if R != 0 {
		goto f
	}
	i = 0
a:
	m.G0 = e + 16
	return i
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&16 != 0 {
		goto h
	}
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	if d != 19619644 {
		goto i
	}
	y = 16896318
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910951
	Y = Fn4454(m, V, 16823403, f)
	a = m.M
	m.G0 = f + 16
	i = 0
	goto a
h:
	z = 0
	if l2 < 2 {
		v = z
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19619644 {
		v = 0
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&16 == 0 {
		goto k
	}
	b = Fn3380(m, j, e+12)
	a = m.M
	if b == 0 {
		goto l
	}
	if b&3 == 0 {
		h = b
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab != 0 {
		goto m
	}
	K = b - b
n:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K == ag {
		v = b
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ah, 16842662)
	a = m.M
l:
	i = 0
	goto a
i:
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	y = X
	goto j
d:
	an = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&16 != 0 {
		goto o
	}
	ap = Fn4492(m)
	a = m.M
	p = 0
g:
	if p == 0 {
		i = z
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	P = 16866112
	x = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	q = Fn5126(m, P, x)
	a = m.M
	if q < x {
		r = x
		goto e
	}
	if q != 0 {
		goto p
	}
	r = 19619644
e:
	m.G0 = c + 16
	i = r
	goto a
k:
	ai = m.G0
	g = ai - 16
	m.G0 = g
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 19619644 {
		goto q
	}
	L = 16896318
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(g))) = 16910951
	am = Fn4454(m, aj, 16823403, g)
	a = m.M
	m.G0 = g + 16
	i = 0
	goto a
c:
	K = k - b
	goto n
b:
	B = h + -5
	C = h + -4
s:
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto s
	}
	H = E
	u = t
t:
	I = 1
	J = H + I
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if af != 0 {
		H = J
		u = u + I
		goto t
	}
	k = J
	goto c
m:
	l = b + 1
	if l&3 == 0 {
		h = l
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		h = n
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ad == 0 {
		k = n
		goto c
	}
	A = 3
	o = b + A
	if o&A == 0 {
		h = o
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ae == 0 {
		k = o
		goto c
	}
	s = b + 4
	if s&3 != 0 {
		k = s
		goto c
	}
	h = s
	goto b
q:
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	L = al
	goto r
o:
	w = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if w&28 != 4 {
		goto u
	}
	if w&32 == 0 {
		goto v
	}
	if w&64 != 0 {
		goto w
	}
	N = 28
x:
	O = d + N
y:
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	as = Fn770(m, O, ar)
	a = m.M
	p = as
	goto g
u:
	at = Fn3363(m, d, v, 256)
	a = m.M
	p = at
	goto g
v:
	aq = *(*int32)(unsafe.Add(a, uint32(d+28)))
	O = aq
	goto y
w:
	N = 20
	goto x
p:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	if q == 1 {
		ax = Fn5127(m, c+8, c+4)
		a = m.M
		r = ax
		goto e
	}
	ay = Fn5128(m, c+8, c+4, 0, q)
	a = m.M
	r = ay
	goto e
}
func Fn7796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, Q, d, R, S, T, f, U, V, W, x, X, y, j, Y int32
	var Z, b, aa, l, ab, n, ac, z, o, ad, s, h, A, B, C, D int32
	var t, E, F, G, u, H, I, ae, k, J, af, ag, ah, g, ai, aj int32
	var ak, K, al, v, am, an, ao, L, ap, N, aq, ar, as, p, at, O int32
	var w, au, c, q, av, aw, ax, r, i int32
	_, _, _ = X, al, ao
	P = m.G0
	e = P - 16
	m.G0 = e
	if uint32(l2+-1) < 2 {
		goto f
	}
	Q = Fn4626(m, 16910790, l2, 1, 2)
	a = m.M
	if Q != 0 {
		goto f
	}
	i = 0
a:
	m.G0 = e + 16
	return i
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(d+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if S&16 != 0 {
		goto h
	}
	T = m.G0
	f = T - 16
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	if d != 19619644 {
		goto i
	}
	x = 16896318
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910790
	X = Fn4454(m, U, 16823403, f)
	a = m.M
	m.G0 = f + 16
	i = 0
	goto a
h:
	y = 0
	if l2 < 2 {
		v = y
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19619644 {
		v = 0
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&16 == 0 {
		goto k
	}
	b = Fn3380(m, j, e+12)
	a = m.M
	if b == 0 {
		goto l
	}
	if b&3 == 0 {
		h = b
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa != 0 {
		goto m
	}
	J = b - b
n:
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == af {
		v = b
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ag, 16842662)
	a = m.M
l:
	i = 0
	goto a
i:
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	x = W
	goto j
d:
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&16 != 0 {
		goto o
	}
	ao = Fn4492(m)
	a = m.M
	p = 0
g:
	if p == 0 {
		i = y
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	O = 16866112
	w = 0
	au = m.G0
	c = au - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	q = Fn5126(m, O, w)
	a = m.M
	if q < w {
		r = w
		goto e
	}
	if q != 0 {
		goto p
	}
	r = 19619644
e:
	m.G0 = c + 16
	i = r
	goto a
k:
	ah = m.G0
	g = ah - 16
	m.G0 = g
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 19619644 {
		goto q
	}
	K = 16896318
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(g))) = 16910790
	al = Fn4454(m, ai, 16823403, g)
	a = m.M
	m.G0 = g + 16
	i = 0
	goto a
c:
	J = k - b
	goto n
b:
	A = h + -5
	B = h + -4
s:
	C = 4
	D = A + C
	t = B + C
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = t
		goto s
	}
	G = D
	u = t
t:
	H = 1
	I = G + H
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ae != 0 {
		G = I
		u = u + H
		goto t
	}
	k = I
	goto c
m:
	l = b + 1
	if l&3 == 0 {
		h = l
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		h = n
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ac == 0 {
		k = n
		goto c
	}
	z = 3
	o = b + z
	if o&z == 0 {
		h = o
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ad == 0 {
		k = o
		goto c
	}
	s = b + 4
	if s&3 != 0 {
		k = s
		goto c
	}
	h = s
	goto b
q:
	aj = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	K = ak
	goto r
o:
	L = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if L&64 == 0 {
		goto u
	}
	if L&32 == 0 {
		goto v
	}
	N = d + 20
w:
	aq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ar = Fn770(m, N, aq)
	a = m.M
	p = ar
	goto g
u:
	as = Fn3363(m, d, v, 128)
	a = m.M
	p = as
	goto g
v:
	ap = *(*int32)(unsafe.Add(a, uint32(d+28)))
	N = ap
	goto w
p:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	if q == 1 {
		aw = Fn5127(m, c+8, c+4)
		a = m.M
		r = aw
		goto e
	}
	ax = Fn5128(m, c+8, c+4, 0, q)
	a = m.M
	r = ax
	goto e
}
func Fn7808(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, h, i, j, d, k, l, n, e, o, p, q, f, r, s int32
	var t, g, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	j = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			if l != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	n = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = p
			if p != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	q = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = s
			if s != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	t = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = v
			if v != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, N, O, P, i, d, j, b, p, q, r, s, t, Q, R int32
	var S, u, T, v, w, x, e, y, U, z, A, V, W, B, C, D int32
	var E, F, G, X, f, k, Y, H, l, c, n, I, J, g, K, Z int32
	var aa, L int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1 <= h {
		goto f
	}
	e = 0
g:
	if e == h {
		goto c
	}
	y = 0
	U = Fn7847(m, l0, y-e)
	a = m.M
	if U != 0 {
		g = -1
		goto a
	}
	z = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto h
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, W, 16885588)
	a = m.M
	c = V
b:
	n = Fn7847(m, l0, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		g = n
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		g = n
		goto a
	}
	Fn2323(m, c)
	a = m.M
	g = n
a:
	if g == -1 {
		goto i
	}
	K = 19619644
j:
	return K
d:
	return L
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aa, 16885694)
	a = m.M
	L = Z
	goto d
f:
	o = l0 + 28
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = 0
	d = O
	j = P
k:
	b = *(*int32)(unsafe.Add(a, uint32(d+j<<2+4)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
l:
	q = Fn2344(m, b, l1, 2)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	t = 0
	if q < t {
		L = t
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if N != Q {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[90]))
		Fn4467(m, S, 16860992)
		a = m.M
		return R
	}
	if q != 0 {
		e = i
		goto g
	}
	u = j + 1
	if u != 64 {
		v = d
		w = u
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+260)))
	v = T
	w = 0
m:
	x = i + 1
	if h != x {
		i = x
		d = v
		j = w
		goto k
	}
	goto c
h:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	C = l0 + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = 1
	F = D + E
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	G = l0 + 28
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = X + E
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = *(*int32)(unsafe.Add(a, uint32(f+D<<2+4)))
	if F != 64 {
		c = k
		goto b
	}
	if B == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+260)))
	H = l0 + 36
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	if 15 < l {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0+l<<2+40))) = f
p:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = Y
	c = k
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 133143986208
	c = k
	goto b
o:
	Fn2582(m, f)
	a = m.M
	goto p
i:
	K = y
	goto j
}
func Fn7881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, J, n, o, K, L, N, c, p, O, P, Q, R, S, d, q int32
	var r, T, U, b, V, W, X, e, Y, s, t, u, v, Z, i, j int32
	var w, aa, f, x, y, ab, z, g, A, B, C, ac, D, ad, E, F int32
	var k, l, ae, h, G, H int32
	_ = S
	I = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	J = *(*int32)(unsafe.Add(a, uint32(I+12)))
	n = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if l0 == n {
		goto j
	}
	if l2 == 0 {
		goto a
	}
	o = 148
	K = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	L = *(*int32)(unsafe.Add(a, uint32(n+o)))
	if K == L {
		goto d
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if q == 2 {
		goto e
	}
	r = 2
	T = Fn4626(m, 16840774, q, r, r)
	a = m.M
	if T != 0 {
		goto e
	}
	return 0
d:
	N = m.G0
	c = N - 16
	m.G0 = c
	p = 1
	if l2 == 0 {
		d = p
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if O == 19611248 {
		goto k
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	d = 0
b:
	m.G0 = c + 16
	if d != 0 {
		goto a
	}
	return 0
j:
	if l2 == 0 {
		goto a
	}
	goto d
k:
	P = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if P == 0 {
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16840774
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = Fn4454(m, R, 16804505, c)
	a = m.M
	d = Q
	goto b
e:
	U = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	b = Fn509(m, U)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	z = -1
n:
	g = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if g != -1 {
		F = g
		goto i
	}
l:
	C = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if D == C {
		E = C
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ad
o:
	if E == 0 {
		goto p
	}
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	l = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if h == l {
		H = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = F
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
r:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = k
	H = h
q:
	return H
m:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&1 == 0 {
		X = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, X, 16928100)
		a = m.M
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(e)) {
		Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
		g = Y * (1 - e&3)
		goto g
	}
	s = 3
	t = int32(uint32(e) >> (uint(s) % 32))
	u = e & s
	v = t<<2 + b
	Z = *(*int32)(unsafe.Add(a, uint32(v+8)))
	i = Z
	j = v + 4
	w = t + -1
s:
	if 3 < uint32(i) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	f = aa | i<<30
	x = w + -1
	if 0 < x {
		i = f
		j = j + -4
		w = x
		goto s
	}
	if f < 0 {
		goto t
	}
	g = f * (1 - u)
	goto g
c:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ab, 16800745)
	a = m.M
	goto f
t:
	if uint32(u) < 2 {
		goto c
	}
	y = -2147483648
	if f == y {
		z = y
		goto n
	}
	goto c
p:
	F = -1
	goto i
}
func Fn7974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, g, o, E, p, F, j, u, v, G, H, I, w, J, K, L int32
	var N, O, k, c, P, Q, R, l, q, x, r, s, y, b, z, S int32
	var T, A, h, n, U, V, W, X, Y, d, B, Z, C, i, t, f int32
	var e int32
	_ = O
	D = m.G0
	g = D - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	if uint32(l2) < 2 {
		goto h
	}
	o = 0
	E = Fn4626(m, 16983023, l2, o, 1)
	a = m.M
	if E == o {
		e = o
		goto a
	}
h:
	if l2 < 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = m.G0
	j = F - 16
	m.G0 = j
	if p == 19619644 {
		k = 1
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if v == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(v+132)))
	if G == 0 {
		goto g
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	w = Fn507(m, p, I)
	a = m.M
	if w != -1 {
		goto i
	}
	J = Fn4469(m)
	a = m.M
	if J != 0 {
		k = H
		goto d
	}
i:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = w
	k = 1
d:
	m.G0 = j + 16
	if k != 0 {
		goto f
	}
	e = 0
a:
	m.G0 = g + 16
	return e
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		goto j
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, Q, 16996673)
	a = m.M
	e = P
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = Fn4454(m, N, 17024217, j)
	a = m.M
	k = L
	goto d
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = R - l
	x = 0
	if x < q {
		goto k
	}
	r = x
l:
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q < s {
		goto m
	}
	y = s
n:
	if s < 0 {
		goto o
	}
	b = y
p:
	if uint32(b) < 2 {
		goto q
	}
	if l != 0 {
		h = l
		goto c
	}
	z = 0
	S = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b != S {
		h = z
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if T != 0 {
		h = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	e = c
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = h + b
	n = c + h + 16
	if -1 < b {
		goto r
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, V, 16883995)
	a = m.M
	f = U
b:
	e = f
	goto a
q:
	if b != 0 {
		h = l
		goto c
	}
	e = 19690960
	goto a
k:
	r = q
	goto l
m:
	y = r
	goto n
o:
	b = r
	goto p
r:
	if n == 0 {
		goto s
	}
	if b == 1 {
		W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		f = W*24 + 19690980
		goto b
	}
s:
	if b == 0 {
		f = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, Y, 16905618)
		a = m.M
		f = X
		goto b
	}
	d = Fn2589(m, b+17)
	a = m.M
	if d == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = B + 1
u:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(Z)
	i = d
v:
	if n == 0 {
		t = i
		goto e
	}
	if b == 0 {
		t = i
		goto e
	}
	base.MemoryCopy(m, i+16, n, b)
	f = i
	goto b
e:
	f = t
	goto b
t:
	C = Fn4493(m)
	a = m.M
	if C != 0 {
		i = C
		goto v
	}
	t = 0
	goto e
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, g, o, E, p, F, j, u, v, G, H, I, w, J, K, L int32
	var N, O, k, c, P, Q, R, l, q, x, r, s, y, b, z, S int32
	var T, A, h, n, U, V, W, X, Y, d, B, Z, C, i, t, f int32
	var e int32
	_ = O
	D = m.G0
	g = D - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	if uint32(l2) < 2 {
		goto h
	}
	o = 0
	E = Fn4626(m, 16932780, l2, o, 1)
	a = m.M
	if E == o {
		e = o
		goto a
	}
h:
	if l2 < 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = m.G0
	j = F - 16
	m.G0 = j
	if p == 19619644 {
		k = 1
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if v == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(v+132)))
	if G == 0 {
		goto g
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	w = Fn507(m, p, I)
	a = m.M
	if w != -1 {
		goto i
	}
	J = Fn4469(m)
	a = m.M
	if J != 0 {
		k = H
		goto d
	}
i:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = w
	k = 1
d:
	m.G0 = j + 16
	if k != 0 {
		goto f
	}
	e = 0
a:
	m.G0 = g + 16
	return e
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		goto j
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, Q, 16996673)
	a = m.M
	e = P
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = Fn4454(m, N, 17024217, j)
	a = m.M
	k = L
	goto d
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = R - l
	x = 0
	if x < q {
		goto k
	}
	r = x
l:
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q < s {
		goto m
	}
	y = s
n:
	if s < 0 {
		goto o
	}
	b = y
p:
	if uint32(b) < 2 {
		goto q
	}
	if l != 0 {
		h = l
		goto c
	}
	z = 0
	S = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b != S {
		h = z
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if T != 0 {
		h = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	e = c
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = h + b
	n = c + h + 16
	if -1 < b {
		goto r
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, V, 16883995)
	a = m.M
	f = U
b:
	e = f
	goto a
q:
	if b != 0 {
		h = l
		goto c
	}
	e = 19690960
	goto a
k:
	r = q
	goto l
m:
	y = r
	goto n
o:
	b = r
	goto p
r:
	if n == 0 {
		goto s
	}
	if b == 1 {
		W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		f = W*24 + 19690980
		goto b
	}
s:
	if b == 0 {
		f = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, Y, 16905618)
		a = m.M
		f = X
		goto b
	}
	d = Fn2589(m, b+17)
	a = m.M
	if d == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = B + 1
u:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(Z)
	i = d
v:
	if n == 0 {
		t = i
		goto e
	}
	if b == 0 {
		t = i
		goto e
	}
	base.MemoryCopy(m, i+16, n, b)
	f = i
	goto b
e:
	f = t
	goto b
t:
	C = Fn4493(m)
	a = m.M
	if C != 0 {
		i = C
		goto v
	}
	t = 0
	goto e
}
func Fn8003(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, b, T, l, U, V, w, W, x, X, y, Y, z, i, A, B int32
	var Z, aa, C, ab, ac, c, D, ad, ae, E, n, F, o, af, G, p int32
	var ag, j, q, ah, r, H, ai, I, aj, e, s, ak, J, al, am, K int32
	var an, d, L, ao, ap, N, aq, O, f, ar, as, t, at, u, k, au int32
	var P, av, aw, ax, ay, az, aA, g, v, Q, R, h int32
	_, _ = av, aA
	S = m.G0
	b = S - 48
	m.G0 = b
	T = Fn2340(m, l0, 19717060, b+44)
	a = m.M
	if -1 < T {
		goto b
	}
	l = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if w == l {
		x = l
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = W
f:
	X = Fn4470(m, x, U)
	a = m.M
	if X == 0 {
		h = l
		goto c
	}
	y = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Y + 88
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if i == y {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Z != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa+C)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = m.G0
	c = ac - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	D = c + C
	Fn3245(m, D)
	a = m.M
	ad = Fn3325(m, D, 16978154, b)
	a = m.M
	if -1 < ad {
		goto h
	}
	Fn3249(m, c+12)
	a = m.M
	E = 0
i:
	m.G0 = c + 48
	h = E
c:
	m.G0 = b + 48
	return h
g:
	n = Fn5319(m)
	a = m.M
	if n != 0 {
		goto j
	}
	s = 0
k:
	if s != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = 12
	al = *(*int32)(unsafe.Add(a, uint32(ak+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	K = b + 16
	an = m.G0
	d = an - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	L = d + J
	Fn3245(m, L)
	a = m.M
	ao = Fn3325(m, L, 16979769, K)
	a = m.M
	if -1 < ao {
		goto m
	}
	Fn3249(m, d+12)
	a = m.M
	N = 0
n:
	m.G0 = d + 48
	aq = Fn4477(m)
	a = m.M
	O = Fn5319(m)
	a = m.M
	if O == 0 {
		goto a
	}
	f = Fn1956(m, O, 19698520)
	a = m.M
	if f == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&2 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if t+-1 < 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+12)))
	u = t<<2 + at + -4
	k = t
o:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au == l0 {
		goto p
	}
	P = k + -1
	if P < 1 {
		goto a
	}
	u = u + -4
	k = P
	goto o
h:
	ae = Fn3264(m, c+12)
	a = m.M
	E = ae
	goto i
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		h = g
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	if R != 0 {
		h = g
		goto c
	}
	Fn2323(m, v)
	a = m.M
	h = g
	goto c
l:
	if 1 <= s {
		goto q
	}
	g = 0
	goto e
j:
	F = Fn1956(m, n, 19698520)
	a = m.M
	if F != 0 {
		j = F
		goto r
	}
	o = -1
	af = Fn4469(m)
	a = m.M
	if af != 0 {
		e = o
		goto d
	}
	G = 0
	p = Fn1692(m, G)
	a = m.M
	if p == G {
		e = o
		goto d
	}
	ag = Fn1960(m, n, 19698520, p)
	a = m.M
	if ag < 0 {
		e = o
		goto d
	}
	j = p
r:
	q = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if q+-1 < 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j+12)))
	r = q<<2 + ah + -4
	H = q
t:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if ai == l0 {
		e = 1
		goto d
	}
	I = H + -1
	if 1 <= I {
		r = r + -4
		H = I
		goto t
	}
s:
	aj = Fn1701(m, j, l0)
	a = m.M
	e = aj >> 31
d:
	s = e
	goto k
m:
	ap = Fn3264(m, d+12)
	a = m.M
	N = ap
	goto n
u:
	g = N
	goto e
a:
	Fn4456(m, aq)
	a = m.M
	goto u
p:
	av = Fn1707(m, f, k+-1, k, 0)
	a = m.M
	goto a
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[116]))
	aA = Fn4454(m, az, 16941751, b+32)
	a = m.M
	g = ay
	goto e
}
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, Z, f, aa, n, ab, w, x, o, y, z, ac, p, ad, A, ae int32
	var af, ag, ah, q, ai, B, C, aj, ak, al, g, D, am, an, ao, ap int32
	var aq, h, E, F, ar, as, d, r, at, b, G, H, I, i, j, k int32
	var au, av, J, K, L, s, N, O, c, aw, ax, ay, az, P, Q, R int32
	var S, t, T, aA, U, aB, l, u, V, W, X, Y, e int32
	_, _ = ah, aq
	v = 19911964
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aa&2 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if n == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if ab == v {
		q = n
		goto g
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if x < 2 {
		goto f
	}
	o = w + 20
	y = x + -1
m:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z+85))))
	if ac&2 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(z+448)))
	if p == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ad == v {
		q = p
		goto g
	}
h:
	A = y + -1
	if A != 0 {
		o = o + 4
		y = A
		goto m
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = Fn4454(m, ag, 16899538, f)
	a = m.M
	q = af
g:
	m.G0 = f + 16
	ai = *(*int32)(unsafe.Add(a, uint32(q+12)))
	B = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if l0 == B {
		goto n
	}
	if l2 == 0 {
		goto d
	}
	C = 148
	aj = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	ak = *(*int32)(unsafe.Add(a, uint32(B+C)))
	if aj == ak {
		goto i
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if E == 1 {
		goto o
	}
	F = 1
	ar = Fn4626(m, 16891698, E, F, F)
	a = m.M
	if ar == 0 {
		goto a
	}
o:
	as = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	d = Fn591(m, as)
	a = m.M
	if d == 0 {
		goto a
	}
	r = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	if b != 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		e = r
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H == 0 {
		Y = d
		goto j
	}
	e = r
b:
	return e
a:
	e = 0
	goto b
i:
	al = m.G0
	g = al - 16
	m.G0 = g
	D = 1
	if l2 == 0 {
		h = D
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if am == 19611248 {
		goto q
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	h = 0
e:
	m.G0 = g + 16
	if h == 0 {
		goto a
	}
	goto d
n:
	if l2 == 0 {
		goto d
	}
	goto i
q:
	an = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if an == 0 {
		h = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16891698
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = Fn4454(m, ap, 16804505, g)
	a = m.M
	h = ao
	goto e
j:
	Fn2323(m, Y)
	a = m.M
	goto a
p:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = I
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	i = 19619644
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	if k == I {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184]))) = av + -1
	Fn2386(m, k)
	a = m.M
	c = k
s:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	aw = *(*int32)(unsafe.Add(a, _consts[185]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+85))))
	if ax&64 != 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, _consts[185]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+85))))
	if az&64 == 0 {
		l = c
		goto c
	}
t:
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	t = c + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = t
	T = c + -4
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aA&3
	U = P + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	u = c
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	if u == 0 {
		goto v
	}
	return b
c:
	u = l
	goto u
r:
	J = Fn4590(m, 19637168, 2)
	a = m.M
	if J != 0 {
		c = J
		goto s
	}
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, _consts[56])) = L
	if L != 0 {
		goto k
	}
	Fn2323(m, i)
	a = m.M
k:
	s = 0
	N = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < N {
		l = s
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, _consts[56])) = O
	if O != 0 {
		l = s
		goto c
	}
	Fn2323(m, i)
	a = m.M
	l = s
	goto c
v:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		e = V
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		e = V
		goto b
	}
	Y = b
	goto j
}
func Fn8268(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, h, i, j, d, k, l, n, e, o, p, q, f, r, s int32
	var t, g, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	j = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			if l != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	n = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = p
			if p != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	q = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = s
			if s != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	t = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = v
			if v != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8279(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var c, e, b, n, g, i, h, o, p, q, r, j, k, l, s, f int32
	var a int32
	if uint32(l1) <= uint32(l0) {
		goto c
	}
	c = l0
e:
	e = c + 4
	b = -1
	n = *(*int32)(unsafe.Add(d, uint32(c)))
	switch n + -8 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		a = b
	case 8:
		goto i
	case 13:
		f = e
		goto b
	case 14, 34:
		goto j
	}
a:
	return a
c:
	a = 0
	goto a
b:
	if uint32(f) < uint32(l1) {
		c = f
		goto e
	}
	goto c
d:
	f = c + 8
	goto b
f:
	if uint32(l1) <= uint32(e) {
		a = b
		goto a
	}
	s = *(*int32)(unsafe.Add(d, uint32(c+4)))
	if 17 < uint32(s) {
		a = b
		goto a
	}
	goto d
h:
	if uint32(l1) <= uint32(e) {
		a = b
		goto a
	}
	if uint32(l1-c+-8) < 256 {
		a = b
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(c+4)))
	i = 0
k:
	h = c + i
	o = int32(*(*uint8)(unsafe.Add(d, uint32(h+8))))
	if uint32(g) <= uint32(o) {
		a = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(d, uint32(h+9))))
	if uint32(g) <= uint32(p) {
		a = b
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(d, uint32(h+10))))
	if uint32(g) <= uint32(q) {
		a = b
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(d, uint32(h+11))))
	if uint32(g) <= uint32(r) {
		a = b
		goto a
	}
	j = i + 4
	if j != 256 {
		i = j
		goto k
	}
	k = g << 3
	l = c + 264
	if uint32((l1-l)>>2) < uint32(k) {
		a = b
		goto a
	}
	f = l + k<<2
	goto b
g:
	if uint32(l1-e) < 32 {
		a = b
		goto a
	}
	f = c + 36
	goto b
j:
	if uint32(l1) <= uint32(e) {
		a = b
		goto a
	}
	if uint32(l1) <= uint32(c+8) {
		a = b
		goto a
	}
	f = c + 12
	goto b
i:
	if uint32(e) < uint32(l1) {
		goto d
	}
	a = b
	goto a
}
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, c, f, B, C, ai, D, E, F, G, q, aj, H, r, ak, al int32
	var am, I, an, J, K, L, ao, y, ap, aq, ar, as, at, N, au, O int32
	var P, av, i, Q, s, g, R, d, b, aw, ax, ay, S, t, az, z int32
	var aA, aB, T, o, u, aC, U, V, W, X, Y, j, Z, aa, aD, ab int32
	var ac, ad, aE, ae, aF, v, k, w, e, aG, aH, aI, aJ, aK, h, af int32
	var aL, ag, p, A, l, x, aM, n int32
	_ = at
	ah = m.G0
	c = ah - 64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 19619644 {
		goto j
	}
	B = l0 + l1<<3
	C = B + 40
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < ai {
		goto k
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < D {
		n = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D + 1
	n = l2
a:
	m.G0 = c + 64
	return n
k:
	E = c + 60
	F = c + 56
	G = c + 52
	q = c + 8
	aj = m.G0
	H = 16
	r = aj - H
	m.G0 = r
	ak = *(*int32)(unsafe.Add(a, uint32(f+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&H == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	I = f + 16
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(uint32(an)>>2) & 7
	J = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = J
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	if K&32 == J {
		goto m
	}
	if K&64 != 0 {
		goto n
	}
	L = 28
o:
	i = f + L
d:
	m.G0 = r + 16
	if i == 0 {
		n = 0
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B+44)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if Q < s {
		goto p
	}
	g = s
q:
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if R < s {
		goto r
	}
	d = s
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aw == 0 {
		goto t
	}
	if d != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ax != 19575216 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g != ay {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		x = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
	x = b
h:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM == 0 {
		n = x
		goto a
	}
	Fn519(m, c+8)
	a = m.M
	n = x
	goto a
l:
	y = 0
	ap = Fn524(m, f, q, y)
	a = m.M
	if ap == y {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = Fn4454(m, as, 17024725, r)
	a = m.M
	i = y
	goto d
m:
	ao = *(*int32)(unsafe.Add(a, uint32(f+28)))
	i = ao
	goto d
n:
	L = 20
	goto o
u:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = N
	*(*int32)(unsafe.Add(a, uint32(F))) = N
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if O != 0 {
		i = O
		goto d
	}
	P = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, av, 16965260)
	a = m.M
	Fn519(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	i = P
	goto d
p:
	g = Q
	goto q
r:
	d = R
	goto s
f:
	w = i + d
	e = g - d
	if -1 < e {
		goto v
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aH, 16883995)
	a = m.M
	l = aG
b:
	x = l
	goto h
t:
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d != 0 {
		goto i
	}
	if g < t {
		goto i
	}
	az = Fn3457(m, b)
	a = m.M
	k = az
c:
	n = k
	goto a
i:
	if d < 0 {
		goto w
	}
	if g < t {
		goto x
	}
	z = t
y:
	if -1 < z {
		goto z
	}
w:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, aB, 16906276)
	a = m.M
	k = aA
	goto c
z:
	T = 19697544
	if g < d {
		v = T
		goto e
	}
	if t <= d {
		v = T
		goto e
	}
	o = z - d
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if u&64 == 0 {
		goto A
	}
	if u&32 == 0 {
		goto B
	}
	U = b + 20
C:
	V = U + d
	if o != 1 {
		goto D
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	X = W & 255
	if W < 0 {
		goto E
	}
	Y = X*24 + 19724404
F:
	k = Y
	goto c
x:
	z = g
	goto y
e:
	k = v
	goto c
A:
	ac = b + 28
	ad = int32(uint32(u)>>2) & 7
	if u&32 != 0 {
		ae = ac
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = aE
G:
	aF = Fn3316(m, ad, ae+ad*d, o)
	a = m.M
	v = aF
	goto e
B:
	aC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	U = aC
	goto C
D:
	j = Fn3297(m, o, 127)
	a = m.M
	if j != 0 {
		goto H
	}
	k = 0
	goto c
E:
	Y = X<<5 + 19723380
	goto F
H:
	Z = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if Z&32 == 0 {
		goto I
	}
	if Z&64 != 0 {
		goto J
	}
	aa = 28
K:
	ab = j + aa
L:
	if o == 0 {
		v = j
		goto e
	}
	base.MemoryCopy(m, ab, V, o)
	k = j
	goto c
I:
	aD = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ab = aD
	goto L
J:
	aa = 20
	goto K
v:
	if w == 0 {
		goto M
	}
	if e == 1 {
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		l = aI*24 + 19690980
		goto b
	}
M:
	if e == 0 {
		l = 19690960
		goto b
	}
	if !(uint32(e) < 2147483631) {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, aK, 16905618)
		a = m.M
		l = aJ
		goto b
	}
	h = Fn2589(m, e+17)
	a = m.M
	if h == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = af + 1
O:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = e
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e+16))) = uint8(aL)
	p = h
P:
	if w == 0 {
		A = p
		goto g
	}
	if e == 0 {
		A = p
		goto g
	}
	base.MemoryCopy(m, p+16, w, e)
	l = p
	goto b
g:
	l = A
	goto b
N:
	ag = Fn4493(m)
	a = m.M
	if ag != 0 {
		p = ag
		goto P
	}
	A = 0
	goto g
}
func Fn8369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, k, ac, ad, ae, r, af, ag, ah, ai, z, s, aj, t, A, ak int32
	var al, e, am, c, u, B, an, l, ao, C, D, i, f, ap, E, F int32
	var aq, b, ar, n, as, G, H, j, g, at, I, d, v, J, o, au int32
	var K, av, aw, L, ax, w, N, O, p, ay, P, az, aA, aB, aC, aD int32
	var Q, aE, R, aF, S, h, T, U, aG, x, V, aH, y, W, X, Y int32
	var Z, aI, q, aJ, aa, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = af, aj, ak, an, ao, ap, ar, as, at, au, ay, aG, aH, aI, aJ, aP
	ab = m.G0
	k = ab - 16
	m.G0 = k
	ac = *(*int32)(unsafe.Add(a, _consts[126]))
	if ac != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = 1
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if ad != 0 {
		goto j
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(ae)
j:
	r = 19666336
	af = Fn9331(m, r)
	a = m.M
	ag = Fn9332(m, r, 19551284)
	a = m.M
	if ag != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = r
c:
	ah = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ah
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	m.G0 = k + 16
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = ai + 24
	s = 19666088
k:
	aj = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if t != 0 {
		goto l
	}
	A = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(A)
	if t == 0 {
		goto n
	}
	ak = Fn5057(m, s, -1, 0)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	e = al
o:
	if e != z {
		goto p
	}
	b = 0
q:
	ar = 920
	n = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	as = base.B2i32(n == 1)
	if n == 1 {
		goto r
	}
	G = n
s:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(G)
	if n == 1 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if H&1 == 0 {
		goto e
	}
	j = H
t:
	if j&2 == 0 {
		goto u
	}
	Fn5157(m, s, 1905, s)
	a = m.M
d:
	if b != 0 {
		goto v
	}
	return 19619644
w:
	return 0
l:
	A = t
	goto m
x:
	F = e + 32
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
	b = e + -8
	goto q
p:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	c = e + 28
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u != 0 {
		goto y
	}
	B = 1
z:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
	if u != 0 {
		an = Fn5057(m, c, -1, 1)
		a = m.M
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ao = base.B2i32(l == 1)
	if l == 1 {
		goto A
	}
	C = l
B:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	aR = *(*int64)(unsafe.Add(a, uint32(e+8)))
	if l == 1 {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if D&1 == 0 {
		goto g
	}
	i = D
C:
	if i&2 == 0 {
		goto D
	}
	Fn5157(m, c, 1905, c)
	a = m.M
f:
	if aR == aQ {
		e = am
		goto o
	}
	goto x
y:
	B = u
	goto z
A:
	C = 0
	goto B
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto g
D:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ap = base.B2i32(f == i&255)
	if f == i&255 {
		goto F
	}
	E = f
G:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	if f == i&255 {
		goto f
	}
	if f&1 != 0 {
		i = f
		goto C
	}
	goto E
F:
	E = 0
	goto G
r:
	G = 0
	goto s
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto e
u:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	at = base.B2i32(g == j&255)
	if g == j&255 {
		goto I
	}
	I = g
J:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(I)
	if g == j&255 {
		goto d
	}
	if g&1 != 0 {
		j = g
		goto t
	}
	goto H
I:
	I = 0
	goto J
v:
	d = b + 36
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v != 0 {
		goto K
	}
	J = 1
L:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(J)
	if v == 0 {
		goto M
	}
	Fn5082(m, d)
	a = m.M
M:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	au = base.B2i32(o == 1)
	if o == 1 {
		goto N
	}
	K = o
O:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	av = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if o == 1 {
		goto P
	}
	Fn5083(m, d)
	a = m.M
P:
	if 2 < uint32(av) {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn4467(m, aw, 16925398)
	a = m.M
	h = -1
a:
	T = b + 40
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + -1
	if 1 < U {
		goto R
	}
	aG = 920
	x = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if x != 0 {
		goto S
	}
	V = 1
T:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(V)
	if x == 0 {
		goto U
	}
	aH = Fn5057(m, 19666088, -1, 0)
	a = m.M
U:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == 0 {
		goto V
	}
	W = 4
	X = b + W
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = y
	*(*int32)(unsafe.Add(a, uint32(y+W))) = Y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
V:
	aI = 920
	q = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	aJ = base.B2i32(q == 1)
	if q == 1 {
		goto W
	}
	aa = q
X:
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(aa)
	if q == 1 {
		goto Y
	}
	Fn5083(m, 19666088)
	a = m.M
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if aK != 3 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aL == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aN = Fn5696(m, aM)
	a = m.M
	if aN == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, _consts[52]))
	aP = Fn9501(m, 17035191, 39, 1, aO)
	a = m.M
h:
	Fn2578(m, b)
	a = m.M
R:
	if -1 < h {
		goto k
	}
	goto w
K:
	J = v
	goto L
N:
	K = 0
	goto O
Q:
	L = b + 37
	ax = Fn5062(m, L)
	a = m.M
	if ax != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w != 0 {
		goto Z
	}
	N = 1
aa:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(N)
	if w == 0 {
		goto ab
	}
	Fn5082(m, d)
	a = m.M
ab:
	O = b + 36
	p = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ay = base.B2i32(p == 1)
	if p == 1 {
		goto ac
	}
	P = p
ad:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	aS = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if p == 1 {
		goto ae
	}
	Fn5083(m, d)
	a = m.M
ae:
	aT = Fn5697(m)
	a = m.M
	if aS != aT {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn4467(m, az, 16932394)
	a = m.M
	h = -1
	goto a
b:
	aC = Fn5065(m, L, -1, 1)
	a = m.M
	if aC != 0 {
		goto ag
	}
	aD = Fn4666(m)
	a = m.M
	if 0 <= aD {
		goto b
	}
	h = -1
	goto a
Z:
	N = w
	goto aa
ac:
	P = 0
	goto ad
af:
	aA = Fn5210(m)
	a = m.M
	if aA == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[186]))
	Fn4467(m, aB, 16852198)
	a = m.M
	h = -1
	goto a
ah:
	h = S
	goto a
ag:
	Q = b + 38
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aE == 4 {
		h = 0
		goto a
	}
	R = -1
	aF = Fn5066(m, Q, 4156, b)
	a = m.M
	if aF == R {
		goto ai
	}
	S = 0
aj:
	goto ah
ai:
	S = R
	goto aj
S:
	V = x
	goto T
W:
	aa = 0
	goto X
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 4
	goto h
}
func Fn8458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, L, N, p, f, g, O, P, q, d, r, s, t, u, j, v int32
	var Q, w, R, c, x, S, T, U, V, y, k, z, A, W, B, X int32
	var C, D, b, l, Y, Z, E, aa, F, n, ab, ac, o, h, G, H int32
	var I, J, K, i int32
	e = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+104)))
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if g == p {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = P + -1
	Fn2386(m, g)
	a = m.M
	d = g
i:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = d + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	v = d + -4
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | Q&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e
	*(*int32)(unsafe.Add(a, uint32(d+8))) = e
	w = r + 3824
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	c = d
j:
	if N == 0 {
		goto c
	}
	if c == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if -1 < S {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if T&2 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	y = V + -1
	k = U + y*28
	z = k + 91548
	if 10 < uint32(y) {
		goto k
	}
	A = k + 97240
l:
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	if W == l1 {
		goto m
	}
	B = A
n:
	C = B + 24
o:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto c
	}
	b = D
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l < 1 {
		goto b
	}
	if 1073741823 < uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
q:
	if b == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if Z&33554432 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = c + 8
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	if aa <= n {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = n + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(ab+n<<2))) = b
	o = 0
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto t
	}
	if 1073741823 < h {
		goto g
	}
	G = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		i = e
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		i = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
u:
	c = p
	goto j
h:
	q = Fn4588(m, 19608672)
	a = m.M
	if q == 0 {
		goto u
	}
	d = q
	goto i
a:
	return i
c:
	i = c
	goto a
d:
	X = *(*int32)(unsafe.Add(a, uint32(x+104)))
	C = l1 + X
	goto o
k:
	A = z
	goto l
m:
	B = z
	goto n
b:
	K = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if K != 0 {
		b = K
		goto p
	}
	goto c
e:
	Fn4503(m, 16937432, 569)
	a = m.M
	o = -1
	goto f
s:
	ac = Fn1700(m, c, b)
	a = m.M
	o = ac
	goto f
t:
	if 1073741823 < h {
		goto b
	}
	J = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
}
func Fn8471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, j, d, t, u, v, w, k, x, T, y, U, i, b, l, c int32
	var z, g, A, n, B, f, C, D, E, o, F, G, V, W, H, X int32
	var Y, Z, aa, ab, I, J, K, L, p, N, ac, O, ad, ae, h, P int32
	var Q, R, S, q, r, e int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		b = s
		goto d
	}
	j = 0
	d = Fn2863(m, 19634640, j)
	a = m.M
	if d == j {
		i = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	k = d + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	x = d + -4
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | T&3
	y = t + 3824
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	i = d
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i != 0 {
		b = i
		goto d
	}
	return -1
d:
	l = -1
	c = Fn3633(m, 19649256, b, 0)
	a = m.M
	if c == 0 {
		e = l
		goto a
	}
	z = 0
	g = Fn2236(m, 19920776, c, z, z)
	a = m.M
	if g != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = l
		goto a
	}
	n = -1
	B = A + n
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		q = c
		r = n
		goto b
	}
	e = n
a:
	return e
b:
	Fn2323(m, q)
	a = m.M
	e = r
	goto a
j:
	f = Fn3633(m, 19649256, l1, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	if f != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		e = l
		goto a
	}
	o = -1
	F = E + o
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F == 0 {
		q = c
		r = o
		goto b
	}
	e = o
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if G == 19634640 {
		goto l
	}
	V = Fn2866(m, G, 19634640)
	a = m.M
	if V == 0 {
		goto m
	}
l:
	W = Fn2691(m, b, f)
	a = m.M
	h = W
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		e = h
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		e = h
		goto a
	}
	q = f
	r = h
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H == 19635216 {
		goto n
	}
	X = Fn2866(m, H, 19635216)
	a = m.M
	if X == 0 {
		goto h
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y != 1 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Z != 19635216 {
		goto c
	}
	aa = Fn4594(m, b)
	a = m.M
	if aa != 0 {
		goto c
	}
	ab = Fn4594(m, f)
	a = m.M
	if ab == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	N = b + -4
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | ac&3
	O = I + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = p
c:
	ae = Fn2691(m, b, f)
	a = m.M
	h = ae
	goto f
h:
	Fn4503(m, 16937459, 3121)
	a = m.M
	h = -1
	goto f
}
func Fn8637(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, k, l, n, d, o, p, q, e, r, s int32
	var t, f, u, v int32
	g = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	j = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	n = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	q = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = s
			if s != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	t = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	var j int32
	b = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0+120))) = b
	c = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0+112))) = c
	d = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0+104))) = d
	e = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0+96))) = e
	f = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = f
	g = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = g
	h = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = h
	i = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = i
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = d
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = e
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = f
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = g
	j = 8
	*(*int64)(unsafe.Add(a, uint32(l0+j))) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(l1<<(uint(j)%32)&65280|l2&255|16842752) ^ i
	return
}
func Fn8873(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, f, E, n, o, d, p, q, F, r, G, s, g, H int32
	var I, J, t, b, K, L, N, O, h, u, v, w, e, x, y, P int32
	var z, Q, A, i, R, S, T, B, c, U, V, W int32
	var C, D int64
	_, _ = L, V
	j = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
	} else {
		l = k
		f = 0
		for {
			E = *(*int32)(unsafe.Add(a, uint32(l0)))
			n = *(*int32)(unsafe.Add(a, uint32(E+f<<2)))
			if n == 0 {
				h = l
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
				d = o
				for {
					p = *(*int32)(unsafe.Add(a, uint32(d+516)))
					if p != 0 {
						d = p
						continue
					}
					break
					break
				}
				q = d + 592
				F = *(*int32)(unsafe.Add(a, uint32(q)))
				r = n + -8
				G = *(*int32)(unsafe.Add(a, uint32(r)))
				s = G + 8
				g = F - s
				*(*int32)(unsafe.Add(a, uint32(q))) = g
				H = *(*int32)(unsafe.Add(a, uint32(d+600)))
				if uint32(H) < 2 {
				} else {
					I = *(*int32)(unsafe.Add(a, uint32(d+596)))
					J = m.G0
					t = 48
					b = J - t
					m.G0 = b
					C = *(*int64)(unsafe.Add(a, uint32(d+560)))
					*(*int32)(unsafe.Add(a, uint32(b+40))) = 8374
					*(*int32)(unsafe.Add(a, uint32(b+28))) = I
					*(*int32)(unsafe.Add(a, uint32(b+24))) = g
					*(*int32)(unsafe.Add(a, uint32(b+20))) = s
					*(*int32)(unsafe.Add(a, uint32(b+16))) = 45
					*(*float64)(unsafe.Add(a, uint32(b+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(g), base.F32_convert_i64_u(C)))
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
					*(*int32)(unsafe.Add(a, uint32(b))) = d
					K = *(*int32)(unsafe.Add(a, _consts[52]))
					L = Fn9489(m, K, 17037889, b)
					a = m.M
					m.G0 = b + t
				}
				N = *(*int32)(unsafe.Add(a, uint32(o+20)))
				m.T0[N].(func(*base.Module, int32))(m, r)
				a = m.M
				O = *(*int32)(unsafe.Add(a, uint32(j)))
				h = O
			}
			u = f + 1
			if uint32(u) < uint32(h) {
				l = h
				f = u
				continue
			}
			break
			break
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		e = w
		for {
			x = *(*int32)(unsafe.Add(a, uint32(e+516)))
			if x != 0 {
				e = x
				continue
			}
			break
			break
		}
		y = e + 592
		P = *(*int32)(unsafe.Add(a, uint32(y)))
		z = v + -8
		Q = *(*int32)(unsafe.Add(a, uint32(z)))
		A = Q + 8
		i = P - A
		*(*int32)(unsafe.Add(a, uint32(y))) = i
		R = *(*int32)(unsafe.Add(a, uint32(e+600)))
		if uint32(R) < 2 {
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(e+596)))
			T = m.G0
			B = 48
			c = T - B
			m.G0 = c
			D = *(*int64)(unsafe.Add(a, uint32(e+560)))
			*(*int32)(unsafe.Add(a, uint32(c+40))) = 8375
			*(*int32)(unsafe.Add(a, uint32(c+28))) = S
			*(*int32)(unsafe.Add(a, uint32(c+24))) = i
			*(*int32)(unsafe.Add(a, uint32(c+20))) = A
			*(*int32)(unsafe.Add(a, uint32(c+16))) = 45
			*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(i), base.F32_convert_i64_u(D)))
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			U = *(*int32)(unsafe.Add(a, _consts[52]))
			V = Fn9489(m, U, 17037889, c)
			a = m.M
			m.G0 = c + B
		}
		W = *(*int32)(unsafe.Add(a, uint32(w+20)))
		m.T0[W].(func(*base.Module, int32))(m, z)
		a = m.M
	}
	return
}
func Fn8886(m *base.Module, l0 int32) {
	a := m.M
	var j, f, k, l, d, n, o, C, p, D, q, g, E, F, G, r int32
	var b, H, I, J, s, h, t, u, e, v, w, K, x, L, y, i int32
	var N, O, P, z, c, Q, R, S int32
	var A, B int64
	_, _ = I, R
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
	} else {
		f = j
		for {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			d = l
			for {
				n = *(*int32)(unsafe.Add(a, uint32(d+516)))
				if n != 0 {
					d = n
					continue
				}
				break
				break
			}
			o = d + 592
			C = *(*int32)(unsafe.Add(a, uint32(o)))
			p = f + -8
			D = *(*int32)(unsafe.Add(a, uint32(p)))
			q = D + 8
			g = C - q
			*(*int32)(unsafe.Add(a, uint32(o))) = g
			E = *(*int32)(unsafe.Add(a, uint32(d+600)))
			if uint32(E) < 2 {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(d+596)))
				G = m.G0
				r = 48
				b = G - r
				m.G0 = b
				A = *(*int64)(unsafe.Add(a, uint32(d+560)))
				*(*int32)(unsafe.Add(a, uint32(b+40))) = 8437
				*(*int32)(unsafe.Add(a, uint32(b+28))) = F
				*(*int32)(unsafe.Add(a, uint32(b+24))) = g
				*(*int32)(unsafe.Add(a, uint32(b+20))) = q
				*(*int32)(unsafe.Add(a, uint32(b+16))) = 45
				*(*float64)(unsafe.Add(a, uint32(b+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(g), base.F32_convert_i64_u(A)))
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
				*(*int32)(unsafe.Add(a, uint32(b))) = d
				H = *(*int32)(unsafe.Add(a, _consts[52]))
				I = Fn9489(m, H, 17037889, b)
				a = m.M
				m.G0 = b + r
			}
			J = *(*int32)(unsafe.Add(a, uint32(l+20)))
			m.T0[J].(func(*base.Module, int32))(m, p)
			a = m.M
			if k != 0 {
				f = k
				continue
			}
			break
			break
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 0 {
	} else {
		h = s
		for {
			t = *(*int32)(unsafe.Add(a, uint32(h)))
			u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			e = u
			for {
				v = *(*int32)(unsafe.Add(a, uint32(e+516)))
				if v != 0 {
					e = v
					continue
				}
				break
				break
			}
			w = e + 592
			K = *(*int32)(unsafe.Add(a, uint32(w)))
			x = h + -8
			L = *(*int32)(unsafe.Add(a, uint32(x)))
			y = L + 8
			i = K - y
			*(*int32)(unsafe.Add(a, uint32(w))) = i
			N = *(*int32)(unsafe.Add(a, uint32(e+600)))
			if uint32(N) < 2 {
			} else {
				O = *(*int32)(unsafe.Add(a, uint32(e+596)))
				P = m.G0
				z = 48
				c = P - z
				m.G0 = c
				B = *(*int64)(unsafe.Add(a, uint32(e+560)))
				*(*int32)(unsafe.Add(a, uint32(c+40))) = 8443
				*(*int32)(unsafe.Add(a, uint32(c+28))) = O
				*(*int32)(unsafe.Add(a, uint32(c+24))) = i
				*(*int32)(unsafe.Add(a, uint32(c+20))) = y
				*(*int32)(unsafe.Add(a, uint32(c+16))) = 45
				*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(i), base.F32_convert_i64_u(B)))
				*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
				*(*int32)(unsafe.Add(a, uint32(c))) = e
				Q = *(*int32)(unsafe.Add(a, _consts[52]))
				R = Fn9489(m, Q, 17037889, c)
				a = m.M
				m.G0 = c + z
			}
			S = *(*int32)(unsafe.Add(a, uint32(u+20)))
			m.T0[S].(func(*base.Module, int32))(m, x)
			a = m.M
			if t != 0 {
				h = t
				continue
			}
			break
			break
		}
	}
	return
}
func Fn8957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, C, D, E, o, p, b, f, q, g, h, r, i, s, t, u int32
	var j, k, v, F, c, w, G, x, y, z, H, I, l, n, A, B int32
	var d int32
	e = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	o = Fn8976(m, l0, base.B2i32(C != e), D, l1, l2, l3, base.B2i32(E == e), e)
	a = m.M
	if o != 0 {
		d = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if p == 0 {
		goto b
	}
	b = p
c:
	f = b + 4
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = b + 36
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	i = r + 1
	s = h + i
	if q == s {
		goto b
	}
	t = 1
	u = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(-2-r) < uint32(j) {
		d = t
		goto a
	}
	k = j + i
	v = b + 40
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(k) <= uint32(F-h) {
		l = s
		n = j
		A = q
		goto d
	}
	c = Fn8965(m, l0, h, k, 3418)
	a = m.M
	if c == 0 {
		d = t
		goto a
	}
	w = b + 12
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c
e:
	y = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c + (z - x)
f:
	*(*int32)(unsafe.Add(a, uint32(v))) = c + k
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	l = c + i
	n = H
	A = I
d:
	if n == 0 {
		goto g
	}
	base.MemoryCopy(m, l, A, n)
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 0 {
		b = B
		goto c
	}
b:
	d = 0
a:
	return d
}
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, c, e, f, r, s, g, t, u, v, h, i, j, k, l int32
	var n, w, x, o, d, y, p, z int32
	_ = y
	q = m.G0
	b = q - 48
	m.G0 = b
	c = l0
	for {
		e = *(*int32)(unsafe.Add(a, uint32(c+516)))
		if e != 0 {
			c = e
			continue
		}
		break
		break
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+628)))
	if f == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(c+616)))
		s = *(*int32)(unsafe.Add(a, uint32(c+624)))
		g = *(*int32)(unsafe.Add(a, uint32(c+620)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+34))))
		u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		v = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b+44))) = l2
		*(*int32)(unsafe.Add(a, uint32(b+40))) = u
		*(*int32)(unsafe.Add(a, uint32(b+36))) = 16970228
		*(*int32)(unsafe.Add(a, uint32(b+32))) = v
		*(*int32)(unsafe.Add(a, uint32(b+20))) = 17038680
		if t != 0 {
			h = 17031056
		} else {
			h = 17031053
		}
		*(*int32)(unsafe.Add(a, uint32(b+28))) = h
		i = g + -1
		j = base.B2i32(f == 1) & base.B2i32(10 < i)
		if j != 0 {
			k = 17031706
		} else {
			k = 17038680
		}
		*(*int32)(unsafe.Add(a, uint32(b+24))) = k
		l = 16
		if j != 0 {
			n = l
		} else {
			n = i << 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+l))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		w = *(*int32)(unsafe.Add(a, _consts[52]))
		x = m.G0
		o = 16
		d = x - o
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		y = Fn9572(m, w, 17038006, b)
		a = m.M
		m.G0 = d + o
	}
	p = c + 620
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z + -1
	m.G0 = b + 48
	return
}
func Fn8982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, j, b, k, l, n, o, c, d, p, e, q, P, r, s, h int32
	var i, Q int32
	var R, S, T, t, u, v, U, w, x, y, z, A, f, B, C, D int64
	var E, F, G, H, I, J, K, L, N, O int64
	g = l1 + l2
	j = l0 + 32
	b = l0 + 40
	k = l0 + 48
	l = l0 + 8
	n = l0 + 24
	o = l0 + 16
	c = l1
b:
	if uint32(g) <= uint32(c) {
		h = c
		i = 0
		goto a
	}
	d = c
	p = g - c
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	q = base.B2i32(uint32(b) <= uint32(e))
	if uint32(b) <= uint32(e) {
		h = d
		i = q
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + r
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	s = p + -1
	if s != 0 {
		d = d + r
		p = s
		goto c
	}
	h = g
	i = q
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(Q) < uint32(b) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	R = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = R + 8
	S = *(*int64)(unsafe.Add(a, uint32(o)))
	T = *(*int64)(unsafe.Add(a, uint32(n)))
	t = *(*int64)(unsafe.Add(a, uint32(j)))
	u = T ^ t
	v = S + u
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	w = *(*int64)(unsafe.Add(a, uint32(l)))
	x = U + w
	y = 13
	z = x ^ base.I64_rotl(w, y)
	A = v + z
	f = 32
	B = 16
	C = v ^ base.I64_rotl(u, B)
	D = 21
	E = C + base.I64_rotl(x, f)
	F = base.I64_rotl(C, D) ^ E
	G = base.I64_rotl(A, f) + F
	H = 17
	I = A ^ base.I64_rotl(z, H)
	J = E + I
	K = J ^ base.I64_rotl(I, y)
	L = G + K
	*(*int64)(unsafe.Add(a, uint32(l))) = L ^ base.I64_rotl(K, H)
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_rotl(L, f)
	N = G ^ base.I64_rotl(F, B)
	O = N + base.I64_rotl(J, f)
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_rotl(N, D) ^ O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O ^ t
	if i != 0 {
		c = h
		goto b
	}
d:
	return l0
}
func Fn8989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, d, q, J, K, r, s, L, N, O, P, Q, R, t, g, S int32
	var T, u, v, b, h, w, i, j, x, k, y, z, A, l, n, B int32
	var U, e, C, V, D, E, F, W, X, o, p, G, H, f, c int32
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	J = *(*int32)(unsafe.Add(a, uint32(q+4)))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, l1, l2, d+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+312))) = r
	switch K + 2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		t = l1
	case 14:
		goto h
	}
i:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0+340))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4477
	S = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	u = Fn8976(m, l0, g, S, t, l2, l3, base.B2i32(T == 0), g)
	a = m.M
	if u != 0 {
		f = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if v == 0 {
		goto c
	}
	b = v
j:
	h = b + 4
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = b + 36
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(b+24)))
	k = x + 1
	y = j + k
	if w == y {
		goto c
	}
	z = 1
	A = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(-2-x) < uint32(l) {
		f = z
		goto b
	}
	n = l + k
	B = b + 40
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(n) <= uint32(U-j) {
		o = y
		p = l
		G = w
		goto k
	}
	e = Fn8965(m, l0, j, n, 3418)
	a = m.M
	if e == 0 {
		f = z
		goto b
	}
	C = b + 12
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if V != D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e
l:
	E = b + 16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = e + (F - D)
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = e + n
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	o = e + k
	p = W
	G = X
k:
	if p == 0 {
		goto n
	}
	base.MemoryCopy(m, o, G, p)
n:
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		b = H
		goto j
	}
c:
	f = 0
b:
	c = f
a:
	m.G0 = d + 16
	return c
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = R
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	c = 0
	goto a
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if Q == 0 {
		goto e
	}
	c = 6
	goto a
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if P == 0 {
		goto e
	}
	c = 5
	goto a
h:
	s = Fn8956(m, l0, 1, l1, r)
	a = m.M
	if s != 0 {
		c = s
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch L + -1 {
	case 0:
	case 1:
		c = 35
		goto a
	case 2:
		goto o
	default:
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+632))))
	if O == 0 {
		goto d
	}
	c = 23
	goto a
o:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	c = 0
	goto a
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, k, d, e, l, f, g, n, h, i, o, j, p, b int32
	switch l1 + -15 {
	case 0:
		b = 39
		goto a
	default:
	case 6:
		goto c
	case 9:
		goto d
	case 20:
		goto e
	case 21:
		goto f
	case 22:
		goto g
	case 23:
		goto h
	}
	if l1 != 28 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p != 0 {
		goto b
	}
	return 59
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4525
	return 49
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4525
	return 50
g:
	i = l0 + 4
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	j = o + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		b = 48
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 48
e:
	g = l0 + 4
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	h = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		b = 47
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 47
f:
	e = l0 + 4
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		b = 46
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 46
d:
	c = l0 + 4
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		b = 45
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 45
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	b = -1
	goto a
}
func Fn9060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aq, b, K, ar, as, at, au, L, e, o, N, O, P, p, Q int32
	var q, av, c, f, r, R, S, T, s, U, t, g, u, V, W, X int32
	var v, Y, w, h, x, Z, aa, ab, y, ac, i, j, z, ad, ae, af int32
	var A, ag, B, k, C, ah, ai, aj, D, ak, E, l, F, al, am, an int32
	var G, ao, H, ap, I, d, aw, n int32
	_ = as
	J = 0
	aq = m.G0
	b = aq - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l1
	K = b + 16
	base.MemoryFill(m, K, J, int32(128))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+156, l2, b+12, b+143)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if at != l2 {
		n = J
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(L)
	e = L
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+e))))
	if uint32((o+-97)&255) < 26 {
		goto e
	}
	N = o
f:
	O = N & 255
	if O != 0 {
		goto g
	}
	P = 2
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))))
	if uint32((p+-97)&255) < 26 {
		goto i
	}
	Q = p
j:
	if O == Q&255 {
		goto k
	}
	q = 1
l:
	if q == 0 {
		e = e + 1
		goto d
	}
	switch q + -1 {
	default:
	case 1:
		goto m
	}
n:
	c = b + 16
	if c != 0 {
		goto o
	}
	d = 6
a:
	if d != -1 {
		goto p
	}
	n = 0
b:
	m.G0 = b + 160
	return n
e:
	N = o + -32
	goto f
g:
	P = 0
	goto h
i:
	Q = p + -32
	goto j
k:
	q = P
	goto l
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if av == 2 {
		n = l0
		goto b
	}
	goto n
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[193])))
	n = aw
	goto b
o:
	f = 0
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if uint32((r+-97)&255) < 26 {
		goto r
	}
	R = r
s:
	S = R & 255
	if S != 0 {
		goto t
	}
	T = 2
u:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))))
	if uint32((s+-97)&255) < 26 {
		goto v
	}
	U = s
w:
	if S == U&255 {
		goto x
	}
	t = 1
y:
	if t == 0 {
		f = f + 1
		goto q
	}
	switch t + -1 {
	default:
	case 1:
		goto z
	}
	g = 0
A:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	if uint32((u+-97)&255) < 26 {
		goto B
	}
	V = u
C:
	W = V & 255
	if W != 0 {
		goto D
	}
	X = 2
E:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[189]))))
	if uint32((v+-97)&255) < 26 {
		goto F
	}
	Y = v
G:
	if W == Y&255 {
		goto H
	}
	w = 1
I:
	if w == 0 {
		g = g + 1
		goto A
	}
	switch w + -1 {
	default:
	case 1:
		goto J
	}
	h = 0
K:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	if uint32((x+-97)&255) < 26 {
		goto L
	}
	Z = x
M:
	aa = Z & 255
	if aa != 0 {
		goto N
	}
	ab = 2
O:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[190]))))
	if uint32((y+-97)&255) < 26 {
		goto P
	}
	ac = y
Q:
	if aa == ac&255 {
		goto R
	}
	i = 1
S:
	if i == 0 {
		h = h + 1
		goto K
	}
	switch i + -1 {
	default:
	case 1:
		I = i
		goto c
	}
	j = 0
T:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	if uint32((z+-97)&255) < 26 {
		goto U
	}
	ad = z
V:
	ae = ad & 255
	if ae != 0 {
		goto W
	}
	af = 2
X:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[187]))))
	if uint32((A+-97)&255) < 26 {
		goto Y
	}
	ag = A
Z:
	if ae == ag&255 {
		goto aa
	}
	B = 1
ab:
	if B == 0 {
		j = j + 1
		goto T
	}
	switch B + -1 {
	default:
	case 1:
		goto ac
	}
	k = 0
ad:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	if uint32((C+-97)&255) < 26 {
		goto ae
	}
	ah = C
af:
	ai = ah & 255
	if ai != 0 {
		goto ag
	}
	aj = 2
ah:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[191]))))
	if uint32((D+-97)&255) < 26 {
		goto ai
	}
	ak = D
aj:
	if ai == ak&255 {
		goto ak
	}
	E = 1
al:
	if E == 0 {
		k = k + 1
		goto ad
	}
	switch E + -1 {
	default:
	case 1:
		goto am
	}
	l = 0
an:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	if uint32((F+-97)&255) < 26 {
		goto ao
	}
	al = F
ap:
	am = al & 255
	if am != 0 {
		goto aq
	}
	an = 2
ar:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[192]))))
	if uint32((G+-97)&255) < 26 {
		goto as
	}
	ao = G
at:
	if am == ao&255 {
		goto au
	}
	H = 1
av:
	if H == 0 {
		l = l + 1
		goto an
	}
	ap = -1
	switch H + ap {
	default:
		I = ap
	case 1:
		goto aw
	}
c:
	d = I
	goto a
r:
	R = r + -32
	goto s
t:
	T = 0
	goto u
v:
	U = s + -32
	goto w
x:
	t = T
	goto y
z:
	I = 0
	goto c
B:
	V = u + -32
	goto C
D:
	X = 0
	goto E
F:
	Y = v + -32
	goto G
H:
	w = X
	goto I
J:
	d = 1
	goto a
L:
	Z = x + -32
	goto M
N:
	ab = 0
	goto O
P:
	ac = y + -32
	goto Q
R:
	i = ab
	goto S
U:
	ad = z + -32
	goto V
W:
	af = 0
	goto X
Y:
	ag = A + -32
	goto Z
aa:
	B = af
	goto ab
ac:
	d = 3
	goto a
ae:
	ah = C + -32
	goto af
ag:
	aj = 0
	goto ah
ai:
	ak = D + -32
	goto aj
ak:
	E = aj
	goto al
am:
	d = 4
	goto a
ao:
	al = F + -32
	goto ap
aq:
	an = 0
	goto ar
as:
	ao = G + -32
	goto at
au:
	H = an
	goto av
aw:
	d = 5
	goto a
}
func Fn9068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aq, b, K, ar, as, at, au, L, e, o, N, O, P, p, Q int32
	var q, av, c, f, r, R, S, T, s, U, t, g, u, V, W, X int32
	var v, Y, w, h, x, Z, aa, ab, y, ac, i, j, z, ad, ae, af int32
	var A, ag, B, k, C, ah, ai, aj, D, ak, E, l, F, al, am, an int32
	var G, ao, H, ap, I, d, aw, n int32
	_ = as
	J = 0
	aq = m.G0
	b = aq - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l1
	K = b + 16
	base.MemoryFill(m, K, J, int32(128))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+156, l2, b+12, b+143)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if at != l2 {
		n = J
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(L)
	e = L
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+e))))
	if uint32((o+-97)&255) < 26 {
		goto e
	}
	N = o
f:
	O = N & 255
	if O != 0 {
		goto g
	}
	P = 2
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))))
	if uint32((p+-97)&255) < 26 {
		goto i
	}
	Q = p
j:
	if O == Q&255 {
		goto k
	}
	q = 1
l:
	if q == 0 {
		e = e + 1
		goto d
	}
	switch q + -1 {
	default:
	case 1:
		goto m
	}
n:
	c = b + 16
	if c != 0 {
		goto o
	}
	d = 6
a:
	if d != -1 {
		goto p
	}
	n = 0
b:
	m.G0 = b + 160
	return n
e:
	N = o + -32
	goto f
g:
	P = 0
	goto h
i:
	Q = p + -32
	goto j
k:
	q = P
	goto l
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if av == 2 {
		n = l0
		goto b
	}
	goto n
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[194])))
	n = aw
	goto b
o:
	f = 0
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if uint32((r+-97)&255) < 26 {
		goto r
	}
	R = r
s:
	S = R & 255
	if S != 0 {
		goto t
	}
	T = 2
u:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))))
	if uint32((s+-97)&255) < 26 {
		goto v
	}
	U = s
w:
	if S == U&255 {
		goto x
	}
	t = 1
y:
	if t == 0 {
		f = f + 1
		goto q
	}
	switch t + -1 {
	default:
	case 1:
		goto z
	}
	g = 0
A:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	if uint32((u+-97)&255) < 26 {
		goto B
	}
	V = u
C:
	W = V & 255
	if W != 0 {
		goto D
	}
	X = 2
E:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[189]))))
	if uint32((v+-97)&255) < 26 {
		goto F
	}
	Y = v
G:
	if W == Y&255 {
		goto H
	}
	w = 1
I:
	if w == 0 {
		g = g + 1
		goto A
	}
	switch w + -1 {
	default:
	case 1:
		goto J
	}
	h = 0
K:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	if uint32((x+-97)&255) < 26 {
		goto L
	}
	Z = x
M:
	aa = Z & 255
	if aa != 0 {
		goto N
	}
	ab = 2
O:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[190]))))
	if uint32((y+-97)&255) < 26 {
		goto P
	}
	ac = y
Q:
	if aa == ac&255 {
		goto R
	}
	i = 1
S:
	if i == 0 {
		h = h + 1
		goto K
	}
	switch i + -1 {
	default:
	case 1:
		I = i
		goto c
	}
	j = 0
T:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	if uint32((z+-97)&255) < 26 {
		goto U
	}
	ad = z
V:
	ae = ad & 255
	if ae != 0 {
		goto W
	}
	af = 2
X:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[187]))))
	if uint32((A+-97)&255) < 26 {
		goto Y
	}
	ag = A
Z:
	if ae == ag&255 {
		goto aa
	}
	B = 1
ab:
	if B == 0 {
		j = j + 1
		goto T
	}
	switch B + -1 {
	default:
	case 1:
		goto ac
	}
	k = 0
ad:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	if uint32((C+-97)&255) < 26 {
		goto ae
	}
	ah = C
af:
	ai = ah & 255
	if ai != 0 {
		goto ag
	}
	aj = 2
ah:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[191]))))
	if uint32((D+-97)&255) < 26 {
		goto ai
	}
	ak = D
aj:
	if ai == ak&255 {
		goto ak
	}
	E = 1
al:
	if E == 0 {
		k = k + 1
		goto ad
	}
	switch E + -1 {
	default:
	case 1:
		goto am
	}
	l = 0
an:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	if uint32((F+-97)&255) < 26 {
		goto ao
	}
	al = F
ap:
	am = al & 255
	if am != 0 {
		goto aq
	}
	an = 2
ar:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[192]))))
	if uint32((G+-97)&255) < 26 {
		goto as
	}
	ao = G
at:
	if am == ao&255 {
		goto au
	}
	H = 1
av:
	if H == 0 {
		l = l + 1
		goto an
	}
	ap = -1
	switch H + ap {
	default:
		I = ap
	case 1:
		goto aw
	}
c:
	d = I
	goto a
r:
	R = r + -32
	goto s
t:
	T = 0
	goto u
v:
	U = s + -32
	goto w
x:
	t = T
	goto y
z:
	I = 0
	goto c
B:
	V = u + -32
	goto C
D:
	X = 0
	goto E
F:
	Y = v + -32
	goto G
H:
	w = X
	goto I
J:
	d = 1
	goto a
L:
	Z = x + -32
	goto M
N:
	ab = 0
	goto O
P:
	ac = y + -32
	goto Q
R:
	i = ab
	goto S
U:
	ad = z + -32
	goto V
W:
	af = 0
	goto X
Y:
	ag = A + -32
	goto Z
aa:
	B = af
	goto ab
ac:
	d = 3
	goto a
ae:
	ah = C + -32
	goto af
ag:
	aj = 0
	goto ah
ai:
	ak = D + -32
	goto aj
ak:
	E = aj
	goto al
am:
	d = 4
	goto a
ao:
	al = F + -32
	goto ap
aq:
	an = 0
	goto ar
as:
	ao = G + -32
	goto at
au:
	H = an
	goto av
aw:
	d = 5
	goto a
}
func Fn9109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, O, P, Q, v, l, i, f, R, S, w, x, b, p, y, T int32
	var U, V, W, z, n, X, Y, q, Z, g, A, r, aa, B, C, c int32
	var d, h, s, D, E, F, G, e, t, ab, ac, o, H, I, ad, J int32
	var u, K, L, N, j int32
	_ = aa
	k = -1
	if l2-l1 < 2 {
		j = k
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if O != 0 {
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P+72))))
	switch Q + -20 {
	case 0:
		goto l
	default:
	case 2, 4:
		goto m
	case 7:
		goto n
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
o:
	j = 0
c:
	return j
m:
	D = 2
	E = l1 + D
	F = l2 - E
	if F < D {
		j = k
		goto c
	}
	G = l0 + 72
	e = E
	t = F
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if ab != 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(G+ac))))
	if 30 < uint32(o) {
		goto d
	}
	if int32(1)<<(uint(o)%32)&20971520 != 0 {
		goto q
	}
	if int32(1)<<(uint(o)%32)&2098688 != 0 {
		goto g
	}
	if o != 30 {
		goto d
	}
	if uint32(t) < 4 {
		j = k
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	if I != 0 {
		goto r
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G+H))))
	K = ad
s:
	L = K & 255
	if 30 < uint32(L) {
		goto g
	}
	if int32(1)<<(uint(L)%32)&1075840512 != 0 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	return 16
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 33
n:
	v = 2
	l = l1 + v
	i = -1
	if l2-l < v {
		h = i
		goto b
	}
	f = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if R != 0 {
		c = l
		d = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if S != 45 {
		c = l
		d = f
		goto a
	}
	w = l1 + 4
	x = l2 - w
	if x < 2 {
		h = i
		goto b
	}
	b = w
	p = x
t:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch y + -216 {
	case 0, 1, 2, 3:
		goto h
	case 4, 5, 6, 7:
		c = b
		d = f
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto f
	case 39:
		goto u
	default:
	}
	if y != 0 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+U))))
	switch V {
	case 0, 1, 8:
		c = b
		d = f
		goto a
	default:
	case 6:
		goto v
	case 7:
		goto h
	case 27:
		goto w
	}
f:
	g = b + 2
e:
	A = l2 - g
	if 1 < A {
		b = g
		p = A
		goto t
	}
	h = i
b:
	s = h
i:
	return s
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	h = d
	goto b
x:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	aa = base.B2i32(r == 62)
	if r == 62 {
		goto y
	}
	B = q
z:
	if r == 62 {
		goto A
	}
	C = 0
B:
	c = B
	d = C
	goto a
w:
	z = 2
	n = b + z
	if l2-n < z {
		h = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if X != 0 {
		g = n
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Y != 45 {
		g = n
		goto e
	}
	q = b + 4
	if l2-q < 2 {
		h = i
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if Z == 0 {
		goto x
	}
	c = q
	d = f
	goto a
h:
	if 4 <= uint32(p) {
		goto C
	}
	s = -2
	goto i
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(T) <= 253 {
		goto f
	}
	c = b
	d = f
	goto a
v:
	if p == 2 {
		s = -2
		goto i
	}
	g = b + 3
	goto e
C:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if W&252 != 220 {
		c = b
		d = f
		goto a
	}
	g = b + 4
	goto e
y:
	B = b + 6
	goto z
A:
	C = 13
	goto B
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto o
q:
	N = t + -2
	if 1 < N {
		e = e + 2
		t = N
		goto p
	}
	j = k
	goto c
r:
	switch I + 40 {
	case 0, 1, 2, 3:
		J = 7
		goto D
	case 4, 5, 6, 7:
		goto E
	default:
	case 39:
		goto F
	}
G:
	J = 29
D:
	u = J
j:
	K = u
	goto s
F:
	if uint32(base.I32_extend8_s(H)) <= 4294967293 {
		goto G
	}
	u = 0
	goto j
E:
	u = 8
	goto j
}
func Fn9118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, f, x, Z, aa, y, h, p, e, q, ab, ac, ad, ae, z, af int32
	var A, B, l, ag, C, n, ah, D, ai, aj, E, F, i, G, ak, al int32
	var H, I, J, am, K, L, j, N, an, ao, O, P, Q, g, o, r int32
	var ap, aq, ar, as, R, at, S, c, d, b, T, s, U, V, au, W int32
	var t, X, Y, u, v, k int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	if !(2 <= l2-l1) {
		return -1
	}
	w = l0 + 72
	f = l1
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if uint32(x+-216) < 4 {
		goto f
	}
	if x != 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w+Z))))
	switch aa + -2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 4:
		u = 3
		goto g
	case 5:
		goto f
	case 7:
		goto q
	case 8:
		goto r
	case 19:
		goto s
	}
n:
	u = 2
g:
	v = f + u
	if 1 < l2-v {
		f = v
		goto m
	}
	k = v
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return 6
s:
	if f != l1 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 39
q:
	if f != l1 {
		k = f
		goto c
	}
	T = 2
	s = l1 + T
	if T <= l2-s {
		goto t
	}
	return -3
r:
	if f != l1 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 7
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	return 0
p:
	if f != l1 {
		k = f
		goto c
	}
	y = 2
	h = l1 + y
	p = l2 - h
	if y <= p {
		goto u
	}
	b = -1
a:
	return b
f:
	u = 4
	goto g
u:
	e = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	switch q + -216 {
	case 0, 1, 2, 3:
		goto h
	case 4, 5, 6, 7:
		c = h
		d = e
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto v
	default:
	}
	if q != 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ac+72))))
	switch ad + -6 {
	case 0:
		goto w
	case 1:
		goto h
	default:
		c = h
		d = e
	case 13:
		goto x
	case 16, 18:
		goto i
	case 23:
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	b = d
	goto a
y:
	g = A
	o = B
z:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	switch r + -216 {
	case 0, 1, 2, 3:
		goto j
	case 4, 5, 6, 7:
		c = g
		d = e
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto e
	case 39:
		goto A
	default:
	}
	if r != 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aq))))
	switch ar + -6 {
	case 0:
		goto B
	case 1:
		goto j
	default:
		c = g
		d = e
		goto b
	case 12:
		goto C
	case 16, 18, 19, 20, 21:
		goto k
	case 23:
		goto e
	}
x:
	l = l1 + 4
	if 2 <= l2-l {
		goto D
	}
	b = -1
	goto a
h:
	if 4 <= uint32(p) {
		c = h
		d = e
		goto b
	}
	b = -2
	goto a
w:
	if p != 2 {
		c = h
		d = e
		goto b
	}
	b = -2
	goto a
i:
	A = l1 + 4
	B = l2 - A
	if 2 <= B {
		goto y
	}
	b = -1
	goto a
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[195]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	af = *(*int32)(unsafe.Add(a, uint32(ae<<5|int32(uint32(z)>>3)&28)+uint32(_consts[196])))
	if int32(uint32(af)>>(uint(z)%32))&1 == 0 {
		c = h
		d = e
		goto b
	}
	goto i
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(ab) <= 253 {
		goto d
	}
	c = h
	d = e
	goto b
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if ag != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = l
		b = 0
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 120 {
		goto E
	}
	n = l1 + 6
	if 2 <= l2-n {
		goto F
	}
	b = -1
	goto a
E:
	J = l0 + 72
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J+C))))
	if am == 25 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	b = 0
	goto a
F:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if ah != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = n
		b = 0
		goto a
	}
	D = l0 + 72
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D+ai))))
	if aj&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = n
		b = 0
		goto a
	}
	E = l1 + 8
	F = l2 - E
	if !(2 <= F) {
		b = -1
		goto a
	}
	i = E
	G = F
H:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if ak != 0 {
		c = i
		d = e
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(D+al))))
	if uint32(H+-24) < 2 {
		goto I
	}
	if H != 18 {
		c = i
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 2
	b = 10
	goto a
J:
	b = -1
	goto a
I:
	I = G + -2
	if 1 < I {
		i = i + 2
		G = I
		goto H
	}
	goto J
G:
	K = l1 + 6
	L = l2 - K
	if !(2 <= L) {
		b = -1
		goto a
	}
	j = K
	N = L
K:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if an != 0 {
		c = j
		d = e
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(J+ao))))
	if O != 25 {
		goto L
	}
	P = 2
	Q = N + -2
	if P <= Q {
		j = j + P
		N = Q
		goto K
	}
	b = -1
	goto a
L:
	if O != 18 {
		c = j
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + 2
	b = 10
	goto a
C:
	c = g + 2
	d = 9
	goto b
j:
	if 4 <= uint32(o) {
		c = g
		d = e
		goto b
	}
	b = -2
	goto a
B:
	if o != 2 {
		c = g
		d = e
		goto b
	}
	b = -2
	goto a
M:
	b = -1
	goto a
k:
	S = o + -2
	if 1 < S {
		g = g + 2
		o = S
		goto z
	}
	goto M
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[197]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	at = *(*int32)(unsafe.Add(a, uint32(as<<5|int32(uint32(R)>>3)&28)+uint32(_consts[196])))
	if int32(uint32(at)>>(uint(R)%32))&1 == 0 {
		c = g
		d = e
		goto b
	}
	goto k
A:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(ap) <= 253 {
		goto e
	}
	c = g
	d = e
	goto b
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	if V != 0 {
		goto N
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w+U))))
	X = au
O:
	if X == 10 {
		goto P
	}
	Y = s
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = Y
	return 7
N:
	switch V + 40 {
	case 0, 1, 2, 3:
		W = 7
		goto R
	case 4, 5, 6, 7:
		goto S
	default:
	case 39:
		goto T
	}
U:
	W = 29
R:
	t = W
l:
	X = t
	goto O
T:
	if uint32(base.I32_extend8_s(U)) <= 4294967293 {
		goto U
	}
	t = 0
	goto l
S:
	t = 8
	goto l
P:
	Y = l1 + 4
	goto Q
}
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, O, P, Q, v, l, i, f, R, S, w, x, b, q, y, T int32
	var U, V, W, z, n, X, Y, o, Z, g, A, r, aa, B, C, c int32
	var d, h, s, D, E, F, G, e, t, ab, ac, p, H, I, ad, J int32
	var u, K, L, N, j int32
	_ = aa
	k = -1
	if l2-l1 < 2 {
		j = k
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if O != 0 {
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P+72))))
	switch Q + -20 {
	case 0:
		goto l
	default:
	case 2, 4:
		goto m
	case 7:
		goto n
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
o:
	j = 0
c:
	return j
m:
	D = 2
	E = l1 + D
	F = l2 - E
	if F < D {
		j = k
		goto c
	}
	G = l0 + 72
	e = E
	t = F
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ab != 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(G+ac))))
	if 30 < uint32(p) {
		goto d
	}
	if int32(1)<<(uint(p)%32)&20971520 != 0 {
		goto q
	}
	if int32(1)<<(uint(p)%32)&2098688 != 0 {
		goto g
	}
	if p != 30 {
		goto d
	}
	if uint32(t) < 4 {
		j = k
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	if I != 0 {
		goto r
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G+H))))
	K = ad
s:
	L = K & 255
	if 30 < uint32(L) {
		goto g
	}
	if int32(1)<<(uint(L)%32)&1075840512 != 0 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	return 16
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 33
n:
	v = 2
	l = l1 + v
	i = -1
	if l2-l < v {
		h = i
		goto b
	}
	f = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R != 0 {
		c = l
		d = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if S != 45 {
		c = l
		d = f
		goto a
	}
	w = l1 + 4
	x = l2 - w
	if x < 2 {
		h = i
		goto b
	}
	b = w
	q = x
t:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch y + -216 {
	case 0, 1, 2, 3:
		goto h
	case 4, 5, 6, 7:
		c = b
		d = f
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto f
	case 39:
		goto u
	default:
	}
	if y != 0 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+U))))
	switch V {
	case 0, 1, 8:
		c = b
		d = f
		goto a
	default:
	case 6:
		goto v
	case 7:
		goto h
	case 27:
		goto w
	}
f:
	g = b + 2
e:
	A = l2 - g
	if 1 < A {
		b = g
		q = A
		goto t
	}
	h = i
b:
	s = h
i:
	return s
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	h = d
	goto b
x:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aa = base.B2i32(r == 62)
	if r == 62 {
		goto y
	}
	B = o
z:
	if r == 62 {
		goto A
	}
	C = 0
B:
	c = B
	d = C
	goto a
w:
	z = 2
	n = b + z
	if l2-n < z {
		h = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if X != 0 {
		g = n
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if Y != 45 {
		g = n
		goto e
	}
	o = b + 4
	if l2-o < 2 {
		h = i
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z == 0 {
		goto x
	}
	c = o
	d = f
	goto a
h:
	if 4 <= uint32(q) {
		goto C
	}
	s = -2
	goto i
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(T) <= 253 {
		goto f
	}
	c = b
	d = f
	goto a
v:
	if q == 2 {
		s = -2
		goto i
	}
	g = b + 3
	goto e
C:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if W&252 != 220 {
		c = b
		d = f
		goto a
	}
	g = b + 4
	goto e
y:
	B = b + 6
	goto z
A:
	C = 13
	goto B
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto o
q:
	N = t + -2
	if 1 < N {
		e = e + 2
		t = N
		goto p
	}
	j = k
	goto c
r:
	switch I + 40 {
	case 0, 1, 2, 3:
		J = 7
		goto D
	case 4, 5, 6, 7:
		goto E
	default:
	case 39:
		goto F
	}
G:
	J = 29
D:
	u = J
j:
	K = u
	goto s
F:
	if uint32(base.I32_extend8_s(H)) <= 4294967293 {
		goto G
	}
	u = 0
	goto j
E:
	u = 8
	goto j
}
func Fn9146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, f, x, ab, ac, y, h, p, e, q, ad, ae, af, ag, z, ah int32
	var A, B, l, ai, C, n, aj, D, ak, al, E, F, i, G, am, an int32
	var H, I, J, ao, K, L, j, N, ap, aq, O, P, Q, g, o, r int32
	var ar, as, at, au, R, S, av, T, c, d, b, U, s, V, W, aw int32
	var X, t, Y, Z, u, v, k, aa int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	if !(2 <= l2-l1) {
		return -1
	}
	w = l0 + 72
	f = l1
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(x+-216) < 4 {
		goto f
	}
	if x != 0 {
		goto n
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(w+ab))))
	switch ac + -2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 4:
		u = 3
		goto g
	case 5:
		goto f
	case 7:
		goto q
	case 8:
		goto r
	case 19:
		goto s
	}
n:
	u = 2
g:
	v = f + u
	if 1 < l2-v {
		f = v
		goto m
	}
	k = v
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return 6
s:
	if f != l1 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 39
q:
	if f != l1 {
		k = f
		goto c
	}
	U = 2
	s = l1 + U
	if U <= l2-s {
		goto t
	}
	return -3
r:
	if f != l1 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 7
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	return 0
p:
	if f != l1 {
		k = f
		goto c
	}
	y = 2
	h = l1 + y
	p = l2 - h
	if y <= p {
		goto u
	}
	b = -1
a:
	return b
f:
	u = 4
	goto g
u:
	e = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch q + -216 {
	case 0, 1, 2, 3:
		goto h
	case 4, 5, 6, 7:
		c = h
		d = e
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto v
	default:
	}
	if q != 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ae+72))))
	switch af + -6 {
	case 0:
		goto w
	case 1:
		goto h
	default:
		c = h
		d = e
	case 13:
		goto x
	case 16, 18:
		goto i
	case 23:
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	b = d
	goto a
y:
	g = A
	o = B
z:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch r + -216 {
	case 0, 1, 2, 3:
		goto j
	case 4, 5, 6, 7:
		c = g
		d = e
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto e
	case 39:
		goto A
	default:
	}
	if r != 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+as))))
	switch at + -6 {
	case 0:
		goto B
	case 1:
		goto j
	default:
		c = g
		d = e
		goto b
	case 12:
		goto C
	case 16, 18, 19, 20, 21:
		goto k
	case 23:
		goto e
	}
x:
	l = l1 + 4
	if 2 <= l2-l {
		goto D
	}
	b = -1
	goto a
h:
	if 4 <= uint32(p) {
		c = h
		d = e
		goto b
	}
	b = -2
	goto a
w:
	if p != 2 {
		c = h
		d = e
		goto b
	}
	b = -2
	goto a
i:
	A = l1 + 4
	B = l2 - A
	if 2 <= B {
		goto y
	}
	b = -1
	goto a
d:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[195]))))
	aa = 3
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<5|int32(uint32(z)>>(uint(aa)%32))&28)+uint32(_consts[196])))
	if int32(uint32(ah)>>(uint(z)%32))&1 == 0 {
		c = h
		d = e
		goto b
	}
	goto i
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if uint32(ad) <= 253 {
		goto d
	}
	c = h
	d = e
	goto b
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = l
		b = 0
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if C != 120 {
		goto E
	}
	n = l1 + 6
	if 2 <= l2-n {
		goto F
	}
	b = -1
	goto a
E:
	J = l0 + 72
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J+C))))
	if ao == 25 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	b = 0
	goto a
F:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aj != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = n
		b = 0
		goto a
	}
	D = l0 + 72
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D+ak))))
	if al&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = n
		b = 0
		goto a
	}
	E = l1 + 8
	F = l2 - E
	if !(2 <= F) {
		b = -1
		goto a
	}
	i = E
	G = F
H:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if am != 0 {
		c = i
		d = e
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(D+an))))
	if uint32(H+-24) < 2 {
		goto I
	}
	if H != 18 {
		c = i
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 2
	b = 10
	goto a
J:
	b = -1
	goto a
I:
	I = G + -2
	if 1 < I {
		i = i + 2
		G = I
		goto H
	}
	goto J
G:
	K = l1 + 6
	L = l2 - K
	if !(2 <= L) {
		b = -1
		goto a
	}
	j = K
	N = L
K:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ap != 0 {
		c = j
		d = e
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(J+aq))))
	if O != 25 {
		goto L
	}
	P = 2
	Q = N + -2
	if P <= Q {
		j = j + P
		N = Q
		goto K
	}
	b = -1
	goto a
L:
	if O != 18 {
		c = j
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + 2
	b = 10
	goto a
C:
	c = g + 2
	d = 9
	goto b
j:
	if 4 <= uint32(o) {
		c = g
		d = e
		goto b
	}
	b = -2
	goto a
B:
	if o != 2 {
		c = g
		d = e
		goto b
	}
	b = -2
	goto a
M:
	b = -1
	goto a
k:
	T = o + -2
	if 1 < T {
		g = g + 2
		o = T
		goto z
	}
	goto M
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[197]))))
	R = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g+R))))
	av = *(*int32)(unsafe.Add(a, uint32(au<<5|int32(uint32(S)>>3)&28)+uint32(_consts[196])))
	if int32(uint32(av)>>(uint(S)%32))&R == 0 {
		c = g
		d = e
		goto b
	}
	goto k
A:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32(ar) <= 253 {
		goto e
	}
	c = g
	d = e
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if W != 0 {
		goto N
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w+V))))
	Y = aw
O:
	if Y == 10 {
		goto P
	}
	Z = s
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	return 7
N:
	switch W + 40 {
	case 0, 1, 2, 3:
		X = 7
		goto R
	case 4, 5, 6, 7:
		goto S
	default:
	case 39:
		goto T
	}
U:
	X = 29
R:
	t = X
l:
	Y = t
	goto O
T:
	if uint32(base.I32_extend8_s(V)) <= 4294967293 {
		goto U
	}
	t = 0
	goto l
S:
	t = 8
	goto l
P:
	Z = l1 + 4
	goto Q
}
func Fn9296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, d, ai, aj, h, B, ak, al, C, i, am, an, ao, ap, D, e int32
	var aq, E, F, ar, j, s, k, G, H, b, as, o, at, p, au, I int32
	var q, av, t, f, J, K, L, N, u, O, P, Q, v, R, S, aw int32
	var l, c, T, w, x, y, U, V, W, X, Y, z, r, ax, Z, aa int32
	var ay, ab, ac, az, n, g, ad, ae, A, af, ag int32
	ah = m.G0
	d = ah - 16
	m.G0 = d
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	if ai&1 != 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	if aj&1 != 0 {
		goto d
	}
	h = 3
i:
	B = Fn9205(m, h, d+8)
	a = m.M
	if B == 0 {
		goto j
	}
	if B != 8 {
		goto e
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(ak)
d:
	m.G0 = d + 16
	D = l0 + -1
k:
	e = D + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aq == 47 {
		D = e
		goto k
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[199]))
	if F == E {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, _consts[200]))
	j = E
	s = F
	k = -1
m:
	G = 3
	H = ar + s<<(uint(G)%32)
	b = *(*int32)(unsafe.Add(a, uint32(H+-8)))
	if b&G == 0 {
		f = b
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as != 0 {
		goto n
	}
	c = b - b
o:
	if k == -1 {
		goto p
	}
	if uint32(c) <= uint32(j) {
		n = j
		g = k
		goto c
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c != 0 {
		goto q
	}
	if T&255 != 47 {
		goto f
	}
q:
	w = 0
	if c == w {
		z = w
		goto g
	}
	x = e
	y = b
	U = c
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if V != W {
		goto s
	}
	X = 1
	Y = U + -1
	if Y != 0 {
		x = x + X
		y = y + X
		U = Y
		goto r
	}
	z = w
g:
	if z != 0 {
		n = j
		g = k
		goto c
	}
	if c == 0 {
		ab = T
		goto t
	}
	r = c
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+r))))
	if ax != 47 {
		aa = r
		goto v
	}
	Z = r + -1
	if Z != 0 {
		r = Z
		goto u
	}
	aa = 0
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e+aa))))
	ab = ay
t:
	ac = ab & 255
	if ac == 47 {
		goto f
	}
	if ac != 0 {
		n = j
		g = k
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	az = *(*int32)(unsafe.Add(a, uint32(H+-4)))
	n = c
	g = az
c:
	ad = s + -1
	if ad != 0 {
		j = n
		s = ad
		k = g
		goto m
	}
	if g != -1 {
		goto w
	}
l:
	*(*int32)(unsafe.Add(a, _consts[138])) = 44
	return -1
h:
	Fn9169(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9169(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if al != 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = Fn9577(m, C+1)
	a = m.M
	if i == 0 {
		goto h
	}
	am = Fn9206(m, h, i, C)
	a = m.M
	if am != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(i+an))) = uint8(ao)
	ap = Fn9294(m, h, i)
	a = m.M
	Fn9580(m, i)
	a = m.M
	if ap != 0 {
		goto h
	}
x:
	h = h + 1
	goto i
w:
	ae = e + n + -1
y:
	A = ae + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if af == 47 {
		ae = A
		goto y
	}
	if af != 0 {
		goto z
	}
	ag = 17002941
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	return g
b:
	c = l - b
	goto o
a:
	J = f + -5
	K = f + -4
B:
	L = 4
	N = J + L
	u = K + L
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = u
		goto B
	}
	Q = N
	v = u
C:
	R = 1
	S = Q + R
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aw != 0 {
		Q = S
		v = v + R
		goto C
	}
	l = S
	goto b
n:
	o = b + 1
	if o&3 == 0 {
		f = o
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 0 {
		l = o
		goto b
	}
	p = b + 2
	if p&3 == 0 {
		f = p
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 0 {
		l = p
		goto b
	}
	I = 3
	q = b + I
	if q&I == 0 {
		f = q
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if av == 0 {
		l = q
		goto b
	}
	t = b + 4
	if t&3 != 0 {
		l = t
		goto b
	}
	f = t
	goto a
s:
	z = V - W
	goto g
z:
	ag = A
	goto A
}
func Fn9378(m *base.Module, l0 int64, l1 int32) int64 {
	C := m.M
	var d, e, p, q, r, f, s, a, D, t, b, c, g, h, u, v int32
	var w, x, i, y, z, j, k, l int32
	var n, A, B, o int64
	if 136 < uint64(l0+-2) {
		goto e
	}
	d = base.I32_wrap_i64(l0)
	e = (d + -68) >> 2
	if d&3 != 0 {
		goto f
	}
	p = e + -1
	if l1 == 0 {
		f = p
		goto a
	}
	q = p
	r = 1
g:
	*(*int32)(unsafe.Add(C, uint32(l1))) = r
	f = q
a:
	return base.I64_extend_i32_s(d*31536000 + f*86400 + 2087447296)
e:
	n = l0 + -100
	A = 400
	B = base.I64_div_s(n, A)
	o = n - B*A
	s = base.I32_wrap_i64(o)
	if o < 0 {
		goto h
	}
	a = s
i:
	if a != 0 {
		goto j
	}
	g = 1
	h = 0
k:
	u = 0
	if l1 != 0 {
		i = g
		y = h
		z = u
		goto b
	}
	j = g
	k = h
	l = u
c:
	return n*31536000 + base.I64_extend_i32_s(l+(k*24+(base.I32_wrap_i64(o>>63)+base.I32_wrap_i64(B))*97)-j)*86400 + 946771200
f:
	if l1 == 0 {
		f = e
		goto a
	}
	q = e
	r = 0
	goto g
b:
	*(*int32)(unsafe.Add(C, uint32(l1))) = i
	j = i
	k = y
	l = z
	goto c
l:
	v = int32(uint32(b) >> 2)
	w = 0
	x = base.B2i32(b&3 == w)
	if l1 == w {
		j = x
		k = c
		l = v
		goto c
	}
	i = x
	y = c
	z = v
	goto b
j:
	if a < 200 {
		goto m
	}
	if uint32(a) < 300 {
		goto n
	}
	b = a + -300
	c = 3
d:
	if b != 0 {
		goto l
	}
	g = 0
	h = c
	goto k
h:
	a = s + 400
	goto i
m:
	D = base.B2i32(99 < a)
	if 99 < a {
		goto o
	}
	t = a
p:
	b = t
	c = D
	goto d
n:
	b = a + -200
	c = 2
	goto d
o:
	t = a + -100
	goto p
}
func Fn9422(m *base.Module, l0 float64) float64 {
	var d int64
	var e, b int32
	var a, g, c, f float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d) >> 32))
	b = e & 2147483647
	if uint32(b) < 2146435072 {
		if 1072365567 < uint32(b) {
			if 1075314687 < uint32(b) {
				c = float64(1)
			} else {
				g = Fn9423(m, b, l0)
				c = base.F64_sub(float64(1), g)
			}
			if d < 0 {
				f = base.F64_neg(c)
			} else {
				f = c
			}
			return f
		}
		if 1043333119 < uint32(b) {
			a = base.F64_mul(l0, l0)
			return base.F64_add(base.F64_mul(l0, base.F64_div(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-2.3763016656650163e-05)), float64(-0.005770270296489442))), float64(-0.02848174957559851))), float64(-0.3250421072470015))), float64(0.12837916709551256)), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-3.960228278775368e-06)), float64(0.00013249473800432164))), float64(0.005081306281875766))), float64(0.0650222499887673))), float64(0.39791722395915535))), float64(1)))), l0)
		}
		return base.F64_mul(base.F64_add(base.F64_mul(l0, float64(8)), base.F64_mul(l0, float64(1.0270333367641007))), float64(0.125))
	}
	return base.F64_add(base.F64_div(float64(1), l0), base.F64_convert_i32_s(1-int32(uint32(e)>>30)&2))
}
func Fn9459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, g, k, l, n, h, i, o, p, q, c, d, r, s int32
	var t, u, j int32
	a = l1
	if l0 == 0 {
		j = 1
		goto a
	}
	if 127 < uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
a:
	return j
b:
	e = *(*int32)(unsafe.Add(b, _consts[201]))
	if e != 0 {
		g = e
		goto c
	}
	f = 19950300
	*(*int32)(unsafe.Add(b, _consts[201])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[138])) = 25
f:
	j = -1
	goto a
d:
	if 2047 < uint32(a) {
		goto g
	}
	l = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	n = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
	return 2
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
g:
	if uint32(a) < 55296 {
		goto h
	}
	if a&-8192 != 57344 {
		goto i
	}
h:
	h = 63
	i = 128
	o = a&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(o)
	p = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(p)
	q = int32(uint32(a)>>6)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 3
i:
	if !(1048575 < uint32(a+-65536)) {
		c = 63
		d = 128
		r = a&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(r)
		s = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(s)
		t = int32(uint32(a)>>6)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(t)
		u = int32(uint32(a)>>12)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(u)
		return 4
	}
	*(*int32)(unsafe.Add(b, _consts[138])) = 25
	goto f
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, d, i, t, K, L, o, j, N, e, u, v, w, O, k int32
	var x, c, f, p, y, z, P, Q, g, R, A, l, S, B, C, D int32
	var E, T, F, U, q, V, h, G, H, I, W, n, r, X, s int32
	_ = L
	J = m.G0
	b = J - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = i - d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = base.B2i32(i == d)
	if i == d {
		goto e
	}
	o = b
f:
	if i == d {
		goto g
	}
	j = 2
h:
	N = m.G0
	e = N - 16
	m.G0 = e
	u = -1
	if u < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 28
	k = u
a:
	m.G0 = e + 16
	x = t + l2
	if k == x {
		goto b
	}
	c = k
	f = o
	p = j
	y = x
j:
	if -1 < c {
		goto k
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P | 32
	if p == 2 {
		s = z
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = l2 - Q
c:
	m.G0 = b + 16
	return s
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + X
	s = l2
	goto c
e:
	o = b | 8
	goto f
g:
	j = 1
	goto h
i:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = Fn9213(m, K, o, j, e+12)
	a = m.M
	if w != v {
		*(*int32)(unsafe.Add(a, _consts[138])) = w
		k = -1
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = O
	goto a
k:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = base.B2i32(uint32(g) < uint32(c))
	if uint32(g) < uint32(c) {
		goto l
	}
	A = 0
m:
	l = f + A
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(g) < uint32(c) {
		goto n
	}
	B = 0
o:
	C = c - B
	*(*int32)(unsafe.Add(a, uint32(l))) = S + C
	if uint32(g) < uint32(c) {
		goto p
	}
	D = 4
q:
	E = f + D
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = T - C
	F = y - c
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = p - R
	V = m.G0
	h = V - 16
	m.G0 = h
	G = -1
	if G < q {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 28
	n = G
d:
	m.G0 = h + 16
	if F != n {
		c = n
		f = l
		p = q
		y = F
		goto j
	}
	goto b
l:
	A = 8
	goto m
n:
	B = g
	goto o
p:
	D = 12
	goto q
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	I = Fn9213(m, U, l, q, h+12)
	a = m.M
	if I != H {
		*(*int32)(unsafe.Add(a, _consts[138])) = I
		n = -1
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = W
	goto d
}
func Fn9549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, v, aa, b, j, k, w, ab, x, y, z, l, A, B int32
	var n, C, D, E, ac, F, G, ad, H, I, J, o, K, L, p, N int32
	var O, ae, af, P, q, r, Q, ag, R, ah, ai, s, S, t, T, U int32
	var V, e, u, W, X, Y, f, g, Z, aj, d int32
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	i = h & 255
	if i == 0 {
		return l0
	}
	c = 0
	v = Fn9533(m, l0, h)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aa == h&255 {
		goto c
	}
	b = c
d:
	if b == 0 {
		d = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 0 {
		goto e
	}
	return b
a:
	return d
c:
	b = v
	goto d
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if k == 0 {
		d = c
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if w != 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = 8
	y = ab<<(uint(x)%32) | k
	z = i<<(uint(x)%32) | j
	if y != z {
		goto g
	}
	return b
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if E == 0 {
		d = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ac != 0 {
		goto h
	}
	F = 8
	G = 16
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	H = 24
	I = E<<(uint(F)%32) | k<<(uint(G)%32) | ad<<(uint(H)%32)
	J = j<<(uint(G)%32) | i<<(uint(H)%32) | w<<(uint(F)%32)
	if I != J {
		goto i
	}
	return b
g:
	l = b
	A = y
j:
	B = l + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if n == 0 {
		goto k
	}
	C = A<<8&65280 | n
	if C != z {
		l = B
		A = C
		goto j
	}
k:
	if n&255 != 0 {
		goto l
	}
	D = 0
m:
	return D
l:
	D = B
	goto m
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ae == 0 {
		d = c
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if af != 0 {
		goto n
	}
	P = 0
	q = b + 3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	Q = base.B2i32(r != P)
	if r == P {
		f = q
		g = Q
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	R = 16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	s = 8
	S = ag<<(uint(R)%32) | ah<<24 | ai<<(uint(s)%32) | r
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = int32(uint32((t^base.I32_rotr(t, R))&-16711936)>>(uint(s)%32)) ^ base.I32_rotr(t, s)
	if S == T {
		f = q
		g = Q
		goto b
	}
	U = q
	V = S
o:
	e = U + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	W = 0
	X = base.B2i32(u != W)
	if u == W {
		f = e
		g = X
		goto b
	}
	Y = V<<8 | u
	if Y != T {
		U = e
		V = Y
		goto o
	}
	f = e
	g = X
b:
	if g != 0 {
		goto p
	}
	Z = 0
q:
	return Z
i:
	o = b
	K = I
r:
	L = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	if p == 0 {
		goto s
	}
	N = (K | p) << 8
	if N != J {
		o = L
		K = N
		goto r
	}
s:
	if p&255 != 0 {
		goto t
	}
	O = 0
u:
	return O
t:
	O = L
	goto u
n:
	aj = Fn9551(m, b, l1)
	a = m.M
	d = aj
	goto a
p:
	Z = f + -3
	goto q
}
