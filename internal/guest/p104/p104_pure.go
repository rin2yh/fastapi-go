//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103"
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
	z = Fn492(m, 16999566, 5, d)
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
	*(*int32)(unsafe.Add(a, uint32(d+2748))) = 47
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
	b = Fn2362(m, 116)
	a = m.M
	if b != 0 {
		goto u
	}
	ax = Fn4137(m)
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
	Fn2144(m, j)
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
	Fn2365(m, aI)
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
	Fn2365(m, aK)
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
	Fn2365(m, aN)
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
	Fn2365(m, aP)
	a = m.M
	Fn2365(m, e)
	a = m.M
	ab = aF
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c+2700)))
	if ac == 0 {
		goto A
	}
	Fn2365(m, ac)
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
	Fn2144(m, k)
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
	Fn2144(m, l)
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
	Fn2144(m, n)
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
	Fn2144(m, o)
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
	Fn2144(m, p)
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
	Fn2365(m, an)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c+2736)))
	if ao == 0 {
		goto C
	}
	Fn2365(m, ao)
	a = m.M
C:
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ap == 0 {
		goto D
	}
	Fn2365(m, ap)
	a = m.M
D:
	Fn2365(m, c)
	a = m.M
	return ab
s:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = Fn1132(m, at)
	a = m.M
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b+32))) = -1
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+2740))) = int32(uint32(i)>>6) & 1
	J = 4
	t = b + J
	K = Fn2362(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	if K == 0 {
		goto n
	}
	ay = Fn2363(m, 1, 36)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if aA != 0 {
		goto E
	}
	Fn2365(m, L)
	a = m.M
n:
	Fn2365(m, b)
	a = m.M
	aE = Fn4137(m)
	a = m.M
	e = aE
	goto l
E:
	N = Fn2362(m, 80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+76))) = 10
	*(*int32)(unsafe.Add(a, uint32(b+72))) = N
	if N == 0 {
		O = b + 4
		aB = *(*int32)(unsafe.Add(a, uint32(O)))
		aC = *(*int32)(unsafe.Add(a, uint32(aB)))
		Fn2365(m, aC)
		a = m.M
		aD = *(*int32)(unsafe.Add(a, uint32(O)))
		Fn2365(m, aD)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, ak, 16915269)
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
	Fn3722(m, f)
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
	aK = Fn89(m, l0, aH, aG, ab, aF, ad, 16858568, e)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, as, 16915269)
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
	Fn3722(m, d)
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
	w = Fn3442(m, v, aI)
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
	if aG != 20225472 {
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
	k = Fn4698(m, aT, 8)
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
	if aK != 20225472 {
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
	aQ = Fn3504(m, g, O, L, X, Y, aP)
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
func Fn324(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, d, f, p, q, L, r, s, t, u, N, g, O, h, P int32
	var Q, R, S, v, T, w, U, x, V, W, X, i, Y, y, Z, z int32
	var A, aa, ab, B, j, ac, k, C, l, D, E, e, F, ad, ae, af int32
	var b, G, ag, H, ah, I, ai, J, c, K, aj int32
	n = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o == 4000 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto h
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if O != 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != P {
		goto d
	}
	Q = Fn64(m, l0)
	a = m.M
	if -1 < Q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	c = 0
a:
	K = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + -1
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, N, 16915269)
	a = m.M
	goto c
h:
	f = m.G0
	p = *(*int32)(unsafe.Add(a, uint32(d+788)))
	q = 8192
	if uint32(p+q) < uint32(f) {
		u = 0
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if L != 0 {
		s = 1
		t = p
		goto k
	}
	Fn3722(m, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d+788)))
	s = base.B2i32(uint32(f) <= uint32(r+q))
	t = r
k:
	u = s & base.B2i32(uint32(t+-16384) <= uint32(f))
j:
	m.G0 = f
	if u == 0 {
		goto c
	}
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(S+h<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(v+16)))
	w = 12
	U = *(*int32)(unsafe.Add(a, uint32(v+w)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if x != V {
		i = x
		goto l
	}
	W = Fn64(m, l0)
	a = m.M
	if W < 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = X
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(Y+i<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if Z != 522 {
		z = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	z = y
n:
	A = z
o:
	if A == 0 {
		goto f
	}
	aa = Fn192(m, l0)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab != 0 {
		goto f
	}
	B = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j+-1 < B {
		e = B
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = j<<2 + ac + -4
	C = j
p:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(D+-4) < 3 {
		goto q
	}
	if D != 0 {
		e = l
		goto g
	}
q:
	E = C + -1
	if 0 < E {
		k = k + -4
		C = E
		goto p
	}
	e = l
g:
	if e == 0 {
		c = g
		goto a
	}
	F = 20
	ad = *(*int32)(unsafe.Add(a, uint32(e+F)))
	ae = *(*int32)(unsafe.Add(a, uint32(e+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	b = Fn4698(m, af, 48)
	a = m.M
	if b == 0 {
		goto r
	}
	G = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+36))) = T
	*(*int32)(unsafe.Add(a, uint32(b+32))) = U
	*(*int32)(unsafe.Add(a, uint32(b+G))) = aa
r:
	if b == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag == 0 {
		c = b
		goto a
	}
s:
	H = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if I == H {
		J = H
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ai
t:
	if J == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		c = g
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto o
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
	Fn4734(m, 16797950, 17037819)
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
	P = 16842495
	ax = m.G0
	g = ax - 16
	m.G0 = g
	ay = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ay == d {
		goto p
	}
	az = Fn4117(m)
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
	Fn4116(m, ak, 16915269)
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
	Fn3722(m, c)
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
	aT = Fn89(m, l0, aQ, aR, ae, s, -5, 17042476, j)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, I, 16915269)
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
	Fn3722(m, d)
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
	R = Fn66(m, x, 34, l0)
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
	Fn4116(m, X, 16912146)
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
	b = Fn4698(m, V, 36)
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
	b = Fn2362(m, K)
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
	ae = Fn1132(m, ad)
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
	W = Fn2364(m, b, y)
	a = m.M
	if W != 0 {
		X = W
		goto f
	}
	Fn2365(m, b)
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
	Fn2365(m, g)
	a = m.M
e:
	b = Fn2362(m, 6)
	a = m.M
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3+32))) = 15
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = Fn1132(m, i)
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
func Fn506(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3052(m, 16920368)
	a = m.M
	if d == n {
		goto b
	}
	Fn4107(m, k, w, d)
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
	Fn2144(m, d)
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
		D = Fn4103(m, C, 16935381, b+16)
		a = m.M
		c = B
		goto a
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = Fn4103(m, G, 16900919, b)
	a = m.M
	c = F
	goto a
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn3052(m, 16920368)
	a = m.M
	if c == u {
		goto a
	}
	Fn4107(m, i, v, c)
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
	Fn2144(m, c)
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
		B = Fn4103(m, A, 16935381, b+16)
		a = m.M
		goto a
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = Fn4103(m, D, 16792974, b)
	a = m.M
	goto a
}
func Fn513(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3052(m, 16920368)
	a = m.M
	if c == u {
		goto a
	}
	Fn4107(m, i, v, c)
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
	Fn2144(m, c)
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
		B = Fn4103(m, A, 16935381, b+16)
		a = m.M
		goto a
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = Fn4103(m, D, 16879674, b)
	a = m.M
	goto a
}
func Fn587(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = Fn2158(m, l0, 20277432, c+12)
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
	Fn2144(m, aa)
	a = m.M
	b = Z
	goto a
j:
	al = m.G0
	i = al - 16
	m.G0 = i
	am = Fn2158(m, l1, 20277132, i+12)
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
	Fn2144(m, d)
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
	Fn4115(m, S, ar, 16888133)
	a = m.M
	h = aq
b:
	m.G0 = i + 16
	if h == 0 {
		b = y
		goto a
	}
	as = Fn2158(m, l0, 20277432, c+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		b = as
		goto a
	}
	w = Fn591(m, W, l1)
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
	o = base.B2i32(l1 == 20217688)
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
	t = base.B2i32(l1 == 20217688)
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
	Fn2144(m, d)
	a = m.M
	h = v
	goto b
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn515(m, b)
	a = m.M
	D = C
n:
	m.G0 = b + 48
	return D
e:
	H = Fn516(m, l2, b, 0)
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
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn4244(m, l1, l2, c, l3, 20152808, c, 2, c, c, k+8)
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
	X = Fn5199(m, V, W, h, i, 0)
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
	b = Fn507(m, J)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, b)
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
		Fn4116(m, N, 16951298)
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
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, R, 16803312)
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
func Fn750(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, v, d, w, p, e, x, y, z, f, j, A, B, q, C, c int32
	var r, g, D, E, s, b, k, F, G, l, H, I, h, t, u, i int32
	var J, K, L, N, n int32
	_ = C
	o = 0
	v = m.G0
	d = v - 48
	m.G0 = d
	w = Fn516(m, l0, d+4, 284)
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
	Fn4116(m, y, 17003519)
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
	I = Fn2004(m, l, d+4, H, 67)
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
	Fn2144(m, h)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	if J != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))) = b
d:
	Fn515(m, d+4)
	a = m.M
	n = p
b:
	m.G0 = d + 48
	return n
h:
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	if j == z {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = B + -1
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
	r = Fn740(m, 0, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+256))) = r
	if r != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if D != 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = c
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
	q = Fn2362(m, 272)
	a = m.M
	if q != 0 {
		c = q
		goto m
	}
	C = Fn4137(m)
	a = m.M
	goto g
o:
	Fn2365(m, c)
	a = m.M
	goto g
i:
	l = k + 16
	goto e
k:
	Fn2365(m, b)
	a = m.M
	goto d
j:
	Fn515(m, d+4)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b+260)))
	N = Fn744(m, b, L)
	a = m.M
	n = N
	goto b
}
func Fn862(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn850(m, e, l0, n, 1, 0)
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
	Fn2144(m, h)
	a = m.M
b:
	f = Fn3064(m, 16878702, b)
	a = m.M
	if f == 0 {
		goto c
	}
	Fn4107(m, e, E, f)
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
	Fn2144(m, f)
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
	Fn2144(m, c)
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
	Fn4134(m, e, I, 16797469, x)
	a = m.M
	m.G0 = l + k
	d = H
	goto a
}
func Fn930(m *base.Module, l0 int32) int32 {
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
func Fn937(m *base.Module, l0 int32) int32 {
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
	d = Fn2362(m, 16)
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
	ac = Fn1132(m, ab)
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
	b = 20309452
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
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(c) {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	g = S + c<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if h == R {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = U + -1
	Fn2197(m, h)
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
	z = *(*int32)(unsafe.Add(a, _consts[11]))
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
	x = Fn4137(m)
	a = m.M
	if x != 0 {
		e = x
		goto p
	}
	goto e
b:
	w = Fn4222(m, 20216096, c)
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
func Fn938(m *base.Module, l0 int32) int32 {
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
	d = Fn2362(m, 16)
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
	ac = Fn1132(m, ab)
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
	b = 20309452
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
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(c) {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	g = S + c<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if h == R {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = U + -1
	Fn2197(m, h)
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
	z = *(*int32)(unsafe.Add(a, _consts[11]))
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
	x = Fn4137(m)
	a = m.M
	if x != 0 {
		e = x
		goto p
	}
	goto e
b:
	w = Fn4222(m, 20216096, c)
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
func Fn939(m *base.Module, l0 int32) int32 {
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
	d = Fn2362(m, 16)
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
	ac = Fn1132(m, ab)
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
	b = 20309452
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
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(c) {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	g = S + c<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if h == R {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = U + -1
	Fn2197(m, h)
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
	z = *(*int32)(unsafe.Add(a, _consts[11]))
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
	x = Fn4137(m)
	a = m.M
	if x != 0 {
		e = x
		goto p
	}
	goto e
b:
	w = Fn4222(m, 20216096, c)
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
func Fn978(m *base.Module, l0 int32) int32 {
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
	o = Fn5197(m, K, 114, d, d, d)
	a = m.M
	if o == d {
		goto d
	}
	g = 17063712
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
	Fn2994(m, w)
	a = m.M
	G = Fn3065(m, w, 16856808, b)
	a = m.M
	if -1 < G {
		goto f
	}
	Fn2998(m, c+12)
	a = m.M
	x = 0
g:
	m.G0 = c + 48
	j = i
	k = s
	l = x
b:
	Fn2365(m, j)
	a = m.M
	Fn2365(m, k)
	a = m.M
	m.G0 = b + 16
	return l
h:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn1132(m, I)
	a = m.M
	y = 0
	j = y
	k = f
	l = y
	goto b
i:
	L = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	h = 0
	r = Fn5197(m, L, 114, h, 1, h)
	a = m.M
	if r == h {
		goto h
	}
	i = r
	s = f
	t = f
	u = 17041891
	v = 17041889
	goto e
c:
	q = 0
	j = q
	k = q
	l = p
	goto b
a:
	e = 0
	f = Fn5197(m, n, 114, e, e, e)
	a = m.M
	if f != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = Fn1132(m, D)
	a = m.M
	p = e
	goto c
d:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Fn1132(m, B)
	a = m.M
	p = 0
	goto c
f:
	H = Fn3011(m, c+12)
	a = m.M
	x = H
	goto g
}
func Fn1020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2157(m, l0)
	a = m.M
	if n == 0 {
		i = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = Fn4103(m, ap, 16791827, c)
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
	Fn2144(m, n)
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
	e = 20309452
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
	ac = Fn1791(m, l3+16, ab, l1+u<<2, ab, aJ)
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
	Fn2144(m, e)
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
	Fn2144(m, g)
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
	ar = Fn2627(m, G, H)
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	az = Fn4103(m, as, 16801503, c+32)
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
	Fn4147(m, 16960884, 40)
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
	U = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	o = aB + d<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if p == aA {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = aD + -1
	Fn2197(m, p)
	a = m.M
	x = p
	goto j
v:
	N = Fn4137(m)
	a = m.M
	if N != 0 {
		j = N
		goto i
	}
	goto h
k:
	L = Fn4222(m, 20216096, d)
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
	af = 16799795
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
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	aQ = Fn4108(m, h, aP, 16857192, b+16)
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
	aU = Fn12657(m, ai, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, ai)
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
func Fn1108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, aj, p, j, q, r, z, A, B, s, C, ak, D, t, u, e int32
	var E, al, am, F, an, ao, ap, aq, ar, G, H, I, J, v, K, as int32
	var L, at, au, h, N, O, P, av, Q, w, R, aw, k, f, S, T int32
	var ax, b, ay, l, az, aA, aB, aC, aD, U, aE, V, aF, aG, W, aH int32
	var d, aI, X, Y, aJ, i, x, Z, aa, ab, aK, ac, y, ad, aL, aM int32
	var ae, af, aN, ag, aO, ah, n, g, ai, o int32
	_, _ = aD, aH
	c = m.G0
	if l0 == 20198636 {
		m.G0 = c
		return 0
	}
	aj = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, _consts[17]))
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
	e = Fn1649(m, l0)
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
	T = 16846508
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
	aC = *(*int32)(unsafe.Add(a, _consts[16]))
	aD = Fn4108(m, f, aC, 16857192, b+16)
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
	t = base.B2i32(j == 20217688)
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
	if E == 20213584 {
		goto x
	}
	al = Fn2627(m, E, 20213584)
	a = m.M
	if al == 0 {
		goto y
	}
x:
	am = Fn2470(m, l1, e)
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
	Fn2144(m, e)
	a = m.M
	m.G0 = c
	return h
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F == 20214160 {
		goto z
	}
	an = Fn2627(m, F, 20214160)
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
	if ap != 20214160 {
		goto f
	}
	aq = Fn4225(m, l1)
	a = m.M
	if aq != 0 {
		goto f
	}
	ar = Fn4225(m, e)
	a = m.M
	if ar == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[11]))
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
	au = Fn2470(m, l1, e)
	a = m.M
	h = au
	goto j
k:
	Fn4147(m, 16960608, 3121)
	a = m.M
	h = -1
	goto j
A:
	m.G0 = c
	return 0
d:
	d = m.G0
	if k != 20198636 {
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
	aH = Fn12657(m, W, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aI = 0
	X = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	if X == Y {
		goto l
	}
	aJ = Fn2627(m, X, Y)
	a = m.M
	if aJ != 0 {
		goto l
	}
	i = Fn1667(m, k)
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
	aN = Fn3723(m, ae, 16846508)
	a = m.M
	if aN == 0 {
		goto g
	}
	m.G0 = d
	g = -1
	goto a
C:
	x = Fn2469(m, l1, i)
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
	Fn2144(m, i)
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
	aO = Fn1108(m, aM, l1)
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
func Fn1151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, d, r, s, t, h, i, e, j, u, k, v, w, f, l int32
	var n, g, o, p, x, y, c int32
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	d = 20198636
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
	t = Fn1785(m, l1, b+4, b+12, b+8, 0)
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
	w = Fn2171(m, l0, v, k)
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
	Fn2144(m, f)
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
	Fn2144(m, g)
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
	Fn4116(m, y, 16782850)
	a = m.M
	c = x
	goto a
}
func Fn1172(m *base.Module, l0 int32) int32 {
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
	C = Fn12692(m, B, 46)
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
	Fn2994(m, E)
	a = m.M
	V = Fn3065(m, E, 17036829, b)
	a = m.M
	if -1 < V {
		goto k
	}
	Fn2998(m, f+12)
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
	Fn2144(m, e)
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
	Fn4115(m, t, P, 16920368)
	a = m.M
	c = O
f:
	if c == 0 {
		goto o
	}
	o = Fn2153(m, c)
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
	Fn2144(m, c)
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
	R = Fn2153(m, Q)
	a = m.M
	j = R
	goto c
a:
	c = i
	goto f
m:
	h = 0
	d = Fn1558(m, h)
	a = m.M
	if d == h {
		i = h
		goto a
	}
	k = Fn1575(m, d, r)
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
	Fn2144(m, d)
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
	Fn2144(m, k)
	a = m.M
g:
	i = d
	goto a
i:
	D = C + 1
	goto j
k:
	W = Fn3011(m, f+12)
	a = m.M
	l = W
	goto l
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1189(m *base.Module, l0 int32) int32 {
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
	h = 20198636
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if l != 0 {
		goto f
	}
	i = 20198636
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
	Fn2994(m, p)
	a = m.M
	A = Fn3065(m, p, 16983200, o)
	a = m.M
	if -1 < A {
		goto i
	}
	Fn2998(m, c+12)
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
	Fn2994(m, w)
	a = m.M
	G = Fn3065(m, w, 16978884, b)
	a = m.M
	if -1 < G {
		goto k
	}
	Fn2998(m, e+12)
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
	Fn2994(m, s)
	a = m.M
	D = Fn3065(m, s, 16983846, r)
	a = m.M
	if -1 < D {
		goto m
	}
	Fn2998(m, d+12)
	a = m.M
	t = 0
n:
	m.G0 = d + 48
	f = t
	goto a
i:
	B = Fn3011(m, c+12)
	a = m.M
	q = B
	goto j
m:
	E = Fn3011(m, d+12)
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
	N = Fn2152(m, j)
	a = m.M
	f = N
	goto a
k:
	H = Fn3011(m, e+12)
	a = m.M
	x = H
	goto l
p:
	K = *(*int32)(unsafe.Add(a, uint32(j+16)))
	L = Fn2152(m, K)
	a = m.M
	f = L
	goto a
o:
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	f = J
	goto a
}
func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1255(m *base.Module, l0 int32) {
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
	if P != 20180992 {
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
	i = Fn862(m, r, l0)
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
	Fn4120(m, 16981643, t, 0)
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
	Fn2144(m, l)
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
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	f = Fn3430(m, ab, 20283736, x)
	a = m.M
	if f == Z {
		g = x
		goto c
	}
	j = Fn862(m, f, l0)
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
	Fn2144(m, f)
	a = m.M
f:
	if j != 0 {
		goto i
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	ae = Fn4122(m, ad)
	a = m.M
	g = base.B2i32(ae == ac)
c:
	af = Fn4117(m)
	a = m.M
	if af == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	Fn4119(m, 16982927, c+32)
	a = m.M
j:
	if g == 0 {
		goto g
	}
	C = 16
	ag = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = Fn3428(m, l0, ah, c, 16949110, c+C)
	a = m.M
	if -1 < ai {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	Fn4119(m, 16982927, c)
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
	Fn2144(m, i)
	a = m.M
	b = h
	goto a
e:
	k = Fn1256(m, l0, l0)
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
	Fn4120(m, 16981691, d, 0)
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
	Fn2144(m, j)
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
	Fn2144(m, k)
	a = m.M
	b = e
	goto a
}
func Fn1372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, j, g, s, k, t, l, u, e, h, v, w, f, x, y, n int32
	var c, b, i, o, p, d int32
	var q float64
	if l0 != 20182860 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r != 20182860 {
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
	q = Fn1341(m, l1)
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
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if h == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = w + -1
	c = h
c:
	Fn2197(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = q
	b = c
g:
	if l0 != 20182860 {
		goto h
	}
	return b
f:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		y = Fn1132(m, x)
		a = m.M
		b = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20182860
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < n {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = n + 1
	c = f
	goto c
h:
	if b == 0 {
		return b
	}
	i = Fn862(m, l0, b)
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
	Fn2144(m, b)
	a = m.M
	d = i
	goto a
}
func Fn1406(m *base.Module, l0 int32, l1 int32) int32 {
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
	if K != 20155656 {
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
	T = Fn1395(m, l0)
	a = m.M
	return T
c:
	w = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if w != 0 {
		i = w
		goto f
	}
	N = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	if g == N {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = P + -1
	Fn2197(m, g)
	a = m.M
	b = g
i:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	D = b + -4
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | Q&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = y
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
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
	Fn2144(m, e)
	a = m.M
	L = Fn1395(m, l0)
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
	x = Fn4220(m, 20190240)
	a = m.M
	if x != 0 {
		b = x
		goto i
	}
	Fn1777(m, 20193444)
	a = m.M
	h = 0
	goto j
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4116(m, U, 16807216)
	a = m.M
	e = T
a:
	m.G0 = b + 16
	return e
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 2 {
		f = 20198636
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = V
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	u = Fn1414(m, t, c, 1, b+12)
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
	if o == 20193232 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if X&536870912 != 0 {
		goto c
	}
	Y = Fn2627(m, o, 20193232)
	a = m.M
	if Y != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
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
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	ag = Fn4103(m, af, 16952024, b)
	a = m.M
b:
	q = 0
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if K == q {
		L = q
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aj
m:
	ak = Fn4118(m, L, ah)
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
	Fn2144(m, l)
	a = m.M
d:
	r = 0
	am = Fn1413(m, l0, c, f)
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
	if Z != 20225472 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if v != -1 {
		E = v
		goto h
	}
o:
	w = Fn2165(m, c)
	a = m.M
	if w != -1 {
		E = w
		goto h
	}
	g = Fn4125(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(g+4)))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if aa == x {
		goto p
	}
	Fn4105(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
	goto g
h:
	ae = Fn1781(m, i, c, E, d+12)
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
	if y != 20193232 {
		goto r
	}
	A = 17036955
	B = x
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	ad = Fn4103(m, B, A, d)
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
	Fn2144(m, g)
	a = m.M
	goto e
r:
	ab = Fn2627(m, y, 20193232)
	a = m.M
	if ab != 0 {
		goto t
	}
	z = 17036996
u:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	A = z
	B = ac
	goto s
t:
	z = 17036955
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
func Fn1502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, e, b, T, f, U, q, r, d, V, s, t, W, u, X, v int32
	var w, Y, x, k, y, z, Z, g, A, aa, ab, B, ac, C, ad, D int32
	var ae, E, i, F, G, af, ag, l, H, I, n, J, K, L, N, o int32
	var p, ah, ai, aj, O, P, ak, h, Q, R, j, c int32
	_, _ = Y, ag
	S = m.G0
	e = S - 16
	m.G0 = e
	b = Fn1899(m, l0, 0)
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
	if U != 20225472 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if q != -1 {
		z = q
		goto e
	}
i:
	r = Fn2165(m, l1)
	a = m.M
	if r != -1 {
		z = r
		goto e
	}
	d = Fn4125(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if V == s {
		goto j
	}
	Fn4105(m, d)
	a = m.M
	g = -1
b:
	m.G0 = f + 16
	if -1 < g {
		goto k
	}
	A = 0
	aa = *(*int32)(unsafe.Add(a, _consts[25]))
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if B == A {
		C = A
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = ac
l:
	ad = Fn4118(m, C, aa)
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
	Fn2144(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	af = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = Fn4103(m, af, 17049626, e)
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
	Fn2144(m, b)
	a = m.M
	c = j
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if ah&32 != 0 {
		goto n
	}
	if p == 20193232 {
		goto o
	}
	ai = Fn2627(m, p, 20193232)
	a = m.M
	if ai == 0 {
		goto p
	}
o:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aj, 16792923)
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
	Z = Fn1813(m, b, l1, z)
	a = m.M
	g = Z
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if t != 20193232 {
		goto r
	}
	v = 17036955
	w = s
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	Y = Fn4103(m, w, v, f)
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
	Fn2144(m, d)
	a = m.M
	g = k
	goto b
r:
	W = Fn2627(m, t, 20193232)
	a = m.M
	if W != 0 {
		goto t
	}
	u = 17036996
u:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	v = u
	w = X
	goto s
t:
	u = 17036955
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
	ak = Fn1792(m, b, l1, l2)
	a = m.M
	h = ak
	goto f
p:
	Fn4147(m, 16960634, 2799)
	a = m.M
	h = -1
	goto f
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, K, t, u, v, L, b, N, l, O, P, Q, R, S, w int32
	var T, x, U, V, y, W, X, j, z, g, o, Y, A, B, Z, aa int32
	var p, q, k, ab, d, C, D, ac, r, E, F, h, c, ad, e, G int32
	var H, ae, s, I, J, i int32
	_, _ = S, W
	f = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	K = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if K == 20187136 {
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
	v = 16789204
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
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	S = Fn4108(m, l0, R, 16857192, b+16)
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
	if Y == 20187136 {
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
	e = Fn3750(m, l0, c, ad)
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
	Fn2144(m, c)
	a = m.M
e:
	if e == 0 {
		i = z
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ae == 20187136 {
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
	W = Fn12657(m, y, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, y)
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
	Z = Fn3723(m, l0, 16789204)
	a = m.M
	if Z != 0 {
		h = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j+12)))
	p = aa
f:
	q = 0
	k = Fn1547(m, l0, l1, p)
	a = m.M
	if k == q {
		h = q
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j+16)))
	d = Fn3750(m, l0, k, ab)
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
	Fn2144(m, k)
	a = m.M
g:
	if d == 0 {
		h = q
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac == 20187136 {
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
	r = Fn1544(m, l0, d, 0)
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
	Fn2144(m, d)
	a = m.M
	h = r
	goto b
n:
	s = Fn1544(m, l0, e, 0)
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
	Fn2144(m, e)
	a = m.M
	i = s
	goto a
}
func Fn1558(m *base.Module, l0 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(d))) = 16960581
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 265
		E = *(*int32)(unsafe.Add(a, _consts[1]))
		F = *(*int32)(unsafe.Add(a, _consts[9]))
		G = Fn4108(m, E, F, 16879944, d)
		a = m.M
		m.G0 = d + i
		return 0
	}
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if f == j {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = I + -1
	Fn2197(m, f)
	a = m.M
	b = f
e:
	if l0 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
g:
	w = *(*int32)(unsafe.Add(a, _consts[11]))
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
	k = 20187664
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	if g&4 == l {
		q = n
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	J = *(*int32)(unsafe.Add(a, uint32(o+16)))
	K = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = J + K
	q = n + p<<2 + (p+3)&-4 + 4
h:
	c = Fn4221(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = r + 1
i:
	Fn2197(m, c)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if L&4 == 0 {
		goto b
	}
	Fn1893(m, c, k)
	a = m.M
b:
	if c == 0 {
		v = j
		goto a
	}
	b = c
	goto e
f:
	s = Fn2363(m, l0, 4)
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
	Fn2144(m, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = Fn1132(m, N)
	a = m.M
	v = O
	goto a
}
func Fn1597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, g, Y, Z, u, v, k, w, x, aa, ab, y, z, c, A int32
	var ac, d, ad, B, C, D, E, l, F, ae, G, af, H, h, i, ag int32
	var ah, I, b, J, K, L, ai, N, O, P, Q, R, n, S, aj, T int32
	var ak, e, al, o, U, p, q, j, V, r, W, X, s int32
	if l1 != 0 {
		goto g
	}
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == t {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = Z + -1
	Fn2197(m, g)
	a = m.M
	d = g
i:
	ad = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn4147(m, 16960581, 265)
	a = m.M
	e = 0
b:
	if e != 0 {
		goto k
	}
	return 0
h:
	u = 20187664
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[28]))
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	if k&4 == v {
		z = w
		goto l
	}
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	aa = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = aa + ab
	z = w + y<<2 + (y+3)&-4 + 4
l:
	c = Fn4221(m, z, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != v))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = u
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < A {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = A + 1
m:
	Fn2197(m, c)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ac&4 == 0 {
		goto c
	}
	Fn1893(m, c, u)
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
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if i == H {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32]))) = ah + -1
	Fn2197(m, i)
	a = m.M
	b = i
p:
	if l1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
r:
	O = *(*int32)(unsafe.Add(a, _consts[11]))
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
	I = Fn4220(m, 20187664)
	a = m.M
	if I == 0 {
		N = H
		goto e
	}
	b = I
	goto p
q:
	J = Fn2363(m, l1, 4)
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
	Fn2144(m, b)
	a = m.M
f:
	ai = Fn4137(m)
	a = m.M
	N = ai
	goto e
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16788568
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = Fn4103(m, I, 16806973, e)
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
	K = Fn4245(m, 16788568, h, i, 1)
	a = m.M
	if K == i {
		d = i
		goto a
	}
f:
	c = 0
	b = Fn2624(m, l0, c)
	a = m.M
	if b == c {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if L&64 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2144(m, f)
	a = m.M
b:
	C = z + -1
	if 0 < C {
		z = C
		n = n + -4
		goto j
	}
i:
	Fn2365(m, k)
	a = m.M
h:
	if v == 0 {
		return b
	}
	P = Fn1576(m, b, v)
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
	Fn2144(m, b)
	a = m.M
	d = c
	goto a
}
func Fn1673(m *base.Module, l0 int32, l1 int32) int64 {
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
		*(*int32)(unsafe.Add(a, uint32(c))) = 16960771
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1748
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, _consts[9]))
		A = Fn4108(m, y, z, 16879944, c)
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
	k = Fn507(m, l0)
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
	Fn2144(m, b)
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
func Fn1688(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn3052(m, 16900213)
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
	Fn4116(m, F, 16907809)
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
	Fn2144(m, c)
	a = m.M
	f = g
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	m.G0 = h + 16
	return
h:
	D = Fn4396(m, i)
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
	Fn2144(m, i)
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
	e = Fn2166(m, c, 16901493)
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
	Fn2144(m, d)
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
	Fn2144(m, c)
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
		G = Fn3050(m, l0, n, 1, q, q)
		a = m.M
		d = G
		goto c
	}
	if n == 0 {
		d = 20275416
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, I, 16907861)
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
	Fn4115(m, k, O, 16920368)
	a = m.M
	b = N
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	P = Fn2184(m, e)
	a = m.M
	if P != 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	U = Fn4108(m, k, T, 16927714, j)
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
	Fn2144(m, e)
	a = m.M
	b = l
	goto b
p:
	V = Fn868(m, k, e, 16985065, h)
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
	Fn2144(m, b)
	a = m.M
g:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Z, 16791098)
	a = m.M
	f = Y
	goto a
}
func Fn1694(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4147(m, 16960939, 9518)
	a = m.M
	b = 0
c:
	if b == 0 {
		h = q
		goto a
	}
	A = Fn3114(m, b, c+8)
	a = m.M
	e = Fn1686(m, A, c+12, l1)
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
	aa = Fn4103(m, Z, 16979875, c)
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
	f = Fn3042(m, j, 127)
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
	V = Fn3014(m, d)
	a = m.M
	if V != 0 {
		p = 32
		goto i
	}
A:
	x = Fn3019(m, d)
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
	Fn2144(m, b)
	a = m.M
	h = e
	goto a
e:
	Fn2144(m, I)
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
	Fn2144(m, b)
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
func Fn1716(m *base.Module, l0 int32) int32 {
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
func Fn1721(m *base.Module) int32 {
	a := m.M
	var i, y, c, z, n, A, B, C, D, E, j, f, F, o, G, H int32
	var I, J, K, k, p, d, q, b, L, g, h, N, O, e, P, Q int32
	var r, l, s, t, R, u, S, v, w, x int32
	_, _, _ = E, K, Q
	i = 20516072
	y = m.G0
	c = y - 32
	m.G0 = c
	z = Fn2608(m, i)
	a = m.M
	n = Fn1801(m, z, 20294820)
	a = m.M
	if n != 0 {
		goto d
	}
	A = Fn4117(m)
	a = m.M
	if A != 0 {
		b = 0
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = Fn4103(m, D, 16858998, c)
	a = m.M
	b = C
a:
	m.G0 = c + 32
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 20252912
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 20252496
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if h == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = O + -1
	Fn2197(m, h)
	a = m.M
	l = h
f:
	*(*int64)(unsafe.Add(a, uint32(l+8))) = 18468359372808
	s = l
g:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = s
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 20262672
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
	f = Fn1656(m, n)
	a = m.M
	if f < j {
		b = j
		goto a
	}
	F = Fn2608(m, i)
	a = m.M
	o = Fn1801(m, F, 20294852)
	a = m.M
	if o != 0 {
		goto j
	}
	G = Fn4117(m)
	a = m.M
	if G != 0 {
		b = j
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = Fn4103(m, J, 16858998, c+16)
	a = m.M
	b = I
	goto a
j:
	k = 0
	p = Fn1656(m, o)
	a = m.M
	if p < k {
		b = k
		goto a
	}
	d = Fn4222(m, i, f)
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
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[1]))
		Q = Fn1132(m, P)
		a = m.M
		s = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	r = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = r + 1
k:
	Fn2197(m, e)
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
	Fn2144(m, b)
	a = m.M
c:
	return 0
}
func Fn1817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, d, h, i, e, f, j, k, c, q, l, r, s, g, n, o int32
	var b int32
	p = m.G0
	d = p - 16
	m.G0 = d
	h = -1
	i = Fn2165(m, l1)
	a = m.M
	if i == h {
		b = h
	} else {
		e = Fn1781(m, l0, l1, i, d+12)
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
						Fn1789(m, k, 1, l0, l1, l3)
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
						Fn2144(m, f)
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
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn1830(m, l0, B, base.B2i32(ae != 0))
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
	if l == 20193232 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if ag&536870912 != 0 {
		goto c
	}
	ah = Fn2627(m, l, 20193232)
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
	Fn2144(m, l0)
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
	ar = Fn1806(m, l0, w, aq, l2)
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
func Fn1861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1879(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 6438
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = Fn4108(m, N, O, 16879944, d)
	a = m.M
	m.G0 = d + o
	f = 0
a:
	m.G0 = c + 16
	return f
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20193232 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if Q&536870912 != 0 {
		goto c
	}
	p = 20193232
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
		X = Fn4103(m, W, 17046066, c)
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
	b = Fn4221(m, A, (int32(uint32(l)>>14)&1+base.B2i32(l&24 != w))<<3)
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
	Fn2197(m, b)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if aa&4 == 0 {
		goto e
	}
	Fn1893(m, b, l1)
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
	D = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	if i == ar {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))) = at + -1
	Fn2197(m, i)
	a = m.M
	b = i
o:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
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
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aj
	ap = ak + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	*(*int32)(unsafe.Add(a, uint32(am))) = z
	A = b
h:
	aN = Fn1897(m, A, l3, l4)
	a = m.M
	return aN
m:
	aC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = aC + aD
	x = s << 2
	f = Fn2362(m, x+(s+3)&-4+4)
	a = m.M
	if f != 0 {
		goto p
	}
	aE = Fn4137(m)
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
	D = 20190240
	E = 0
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	if v&4 == E {
		I = F
		goto q
	}
	G = *(*int32)(unsafe.Add(a, _consts[37]))
	au = *(*int32)(unsafe.Add(a, uint32(G+16)))
	av = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = au + av
	I = F + H<<2 + (H+3)&-4 + 4
q:
	e = Fn4221(m, I, (int32(uint32(v)>>14)&1+base.B2i32(v&24 != E))<<3)
	a = m.M
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = D
	J = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = J + 1
r:
	Fn2197(m, e)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aw&4 == 0 {
		goto j
	}
	Fn1893(m, e, D)
	a = m.M
j:
	if e != 0 {
		b = e
		goto o
	}
	K = 20193444
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	if w < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = w + -1
	if w != 1 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	L = int32(1) << (uint(ax) % 32)
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if ay == 0 {
		goto s
	}
	if j < 1 {
		goto b
	}
	k = int32(int64(L) + int64(int32(20193468)))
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
	Fn2144(m, l)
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
	Fn2144(m, n)
	a = m.M
d:
	S = N + -1
	if S != 0 {
		k = k + 8
		N = S
		goto t
	}
b:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if az != 3 {
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aA != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	if 79 < uint32(Z) {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, _consts[39])) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44]))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45]))) = K
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
a:
	goto u
s:
	if j < 1 {
		goto b
	}
	o = int32(int64(L) + int64(int32(20193472)))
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
	Fn2144(m, p)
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
	Fn2144(m, q)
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
	Fn2365(m, K)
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
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	if u == aF {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24]))) = aH + -1
	Fn2197(m, u)
	a = m.M
	c = u
y:
	aI = 0
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ac = Fn4220(m, 20190240)
	a = m.M
	if ac != 0 {
		c = ac
		goto y
	}
	Fn1777(m, d)
	a = m.M
	Fn2365(m, f)
	a = m.M
	g = 0
	goto i
}
func Fn1988(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4115(m, w, T, 16920368)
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
	Fn2144(m, j)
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
	Fn2144(m, k)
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
	d = Fn1558(m, f)
	a = m.M
	if d == f {
		g = f
		goto a
	}
	h = Fn1575(m, d, u)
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
	Fn2144(m, d)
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
	Fn2144(m, h)
	a = m.M
h:
	g = d
	goto a
l:
	G = 20292644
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
	ab = Fn508(m, aa, G, l+12)
	a = m.M
	if ab != 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4111(m, ac, G)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	O = 17037768
	r = 0
	ae = m.G0
	c = ae - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	n = Fn4648(m, O, r)
	a = m.M
	if n < r {
		o = r
		goto d
	}
	if n != 0 {
		goto t
	}
	o = 20198636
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
		ag = Fn4649(m, c+8, c+4)
		a = m.M
		o = ag
		goto d
	}
	ah = Fn4650(m, c+8, c+4, 0, n)
	a = m.M
	o = ah
	goto d
}
func Fn2084(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g == 20198044 {
		goto c
	}
	p = 20198044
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
	w = Fn12685(m, v)
	a = m.M
	if -1 < w {
		goto j
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, O, 16900328)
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
	b = Fn2167(m, C, 20280564)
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
	Fn4116(m, T, 16800849)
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
	P = Fn3050(m, v, w, 1, x, x)
	a = m.M
	y = P
	goto k
l:
	C = A
	goto m
e:
	Fn2144(m, b)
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
	Fn2994(m, F)
	a = m.M
	X = Fn3065(m, F, 16857142, d)
	a = m.M
	if -1 < X {
		goto r
	}
	Fn2998(m, e+12)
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
	Y = Fn3011(m, e+12)
	a = m.M
	f = Y
	goto s
}
func Fn2120(m *base.Module, l0 int32) {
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
	A = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H == 0 {
		goto g
	}
	Fn3367(m, l0)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		goto i
	}
	Fn2365(m, v)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+160)))
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	m.G0 = b + 16
	return
j:
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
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
	G = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn5038(m, 20299796, G, 17056147, b)
	a = m.M
	m.G0 = g + p
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(n+8)))
	goto j
}
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, p, q, r, s, t, u, f, g, d, h, c, v, i int32
	var e, j, k, w, b int32
	var x, y, z, A int64
	_ = q
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	if n != 0 {
		goto c
	}
	Fn2216(m, 20205644)
	a = m.M
c:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	if p < o {
		b = l
		goto a
	}
	q = 0
	x = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, _consts[50])) = x + 1
	y = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[51])) = y + base.I64_extend_i32_u(l1)
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	if r != 0 {
		goto d
	}
	Fn2216(m, 20205444)
	a = m.M
d:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	if t == s {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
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
	z = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = z + base.I64_extend_i32_u(k)
	A = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[56])) = A + 1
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
func Fn2414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, l, F, G, H, I, J, K, L, N, h, i, j, k, n, O int32
	var e, o, P, p, q, r, Q, s, R, S, T, U, V, c, t, u int32
	var W, f, v, X, w, x, y, Y, z, Z, aa, ab, ac, ad, d, ae int32
	var g, A, B, C, D, b int32
	_, _ = V, ad
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = Fn2162(m, E, 20252432, 4)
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
	K = Fn2162(m, l1, J, 1)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = Fn2162(m, L, l1, 0)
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
	o = Fn524(m, l1, n, 4)
	a = m.M
	if o != 20199428 {
		c = o
		goto g
	}
	P = 0
	p = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = q
	if q != 0 {
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
b:
	r = 4
	Q = *(*int32)(unsafe.Add(a, uint32(n+r)))
	s = 12
	R = *(*int32)(unsafe.Add(a, uint32(Q+s)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	T = *(*int32)(unsafe.Add(a, uint32(S+s)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = Fn4103(m, U, 17045799, e)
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
	G = Fn2162(m, F, l1, 1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = Fn2162(m, l1, H, 0)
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
	v = Fn524(m, c, u, 12)
	a = m.M
	if v != 20199428 {
		d = v
		goto i
	}
	X = 0
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, 20199428)
	a = m.M
c:
	y = 4
	Y = *(*int32)(unsafe.Add(a, uint32(u+y)))
	z = 12
	Z = *(*int32)(unsafe.Add(a, uint32(Y+z)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+y)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+z)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 17051453
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = Fn4103(m, ac, 17045799, f)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
	a = m.M
	b = g
	goto a
j:
	ae = Fn2162(m, d, 20252432, 2)
	a = m.M
	g = ae
	goto k
}
func Fn2524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, d, e, B, C, h, i, f, j, k, D, E, l, n, c, o int32
	var F, b, p, q, r, s, t, g, u, G, v, H, w, x, y, z int32
	A = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if e == A {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))) = C + -1
	Fn2197(m, e)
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
	q = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2144(m, l0)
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
	Fn2144(m, l1)
	a = m.M
b:
	return 0
d:
	h = 20214992
	i = 0
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	j = *(*int32)(unsafe.Add(a, _consts[61]))
	if f&4 == i {
		n = j
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	D = *(*int32)(unsafe.Add(a, uint32(k+16)))
	E = *(*int32)(unsafe.Add(a, uint32(k+12)))
	l = D + E
	n = j + l<<2 + (l+3)&-4 + 4
h:
	c = Fn4221(m, n, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != i))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = o + 1
i:
	Fn2197(m, c)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if F&4 == 0 {
		goto c
	}
	Fn1893(m, c, h)
	a = m.M
c:
	if c == 0 {
		goto g
	}
	b = c
	goto e
}
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = Fn4245(m, 16785308, l2, 1, 3)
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
	if D != 20189268 {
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
	if O != 20189268 {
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
	Y = Fn2162(m, au, ai, 2)
	a = m.M
	if Y < 1 {
		goto w
	}
	if 1029 < uint32(b+5) {
		goto x
	}
	h = b<<4 + 20252432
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
	H = Fn505(m, j, 0)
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
	Fn4115(m, C, an, 16943332)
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
	S = Fn505(m, k, 0)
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
	Fn4115(m, N, as, 16943332)
	a = m.M
	u = ar
	goto g
h:
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aA, 16924219)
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
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if q == av {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = ax + -1
	Fn2197(m, q)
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
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto D
	}
	az = Fn4137(m)
	a = m.M
	h = 0
	goto b
B:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		ay = Fn4137(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	Z = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = Z + 1
E:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	r = g
	goto C
D:
	ac = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	ad = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = ad + 1
F:
	Fn2197(m, e)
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
func Fn2640(m *base.Module, l0 int32, l1 int32) int32 {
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
	if c == 20217688 {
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
	Fn4116(m, B, 16842600)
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
	if b == 20217688 {
		d = c
		goto a
	}
	goto b
	goto b
}
func Fn2731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	am = Fn2161(m, l0, l4, S, S)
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
	Fn2144(m, c)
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
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = *(*int32)(unsafe.Add(a, uint32(k+180)))
	A = ab + -1
	q = aa + A*28
	B = q + 91548
	if 10 < uint32(A) {
		goto t
	}
	C = q + 97240
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	if ac == k {
		goto v
	}
	D = C
w:
	E = D + 16
x:
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	ae = Fn1799(m, ad, l4, i+12)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
	a = m.M
	d = s
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	u = 0
	h = Fn859(m, 20220880, f+8, 2, u)
	a = m.M
	if h == u {
		d = u
		goto a
	}
	T = 0
	v = Fn2161(m, h, l4, T, T)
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
	Fn2144(m, h)
	a = m.M
	d = v
	goto a
}
func Fn2879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if J == 20216096 {
		goto i
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, L, 16924280)
	a = m.M
	f = K
a:
	m.G0 = c + 16
	return f
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l != 1 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 1
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[8]))
		P = Fn4103(m, O, 16937850, c)
		a = m.M
		f = N
		goto a
	}
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = m.G0
	g = Q - n
	m.G0 = g
	d = Fn507(m, o)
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
	f = 20198636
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
	q = Fn1656(m, d)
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
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = Fn4118(m, s, T)
	a = m.M
	if U == S {
		goto b
	}
	Fn4109(m, i)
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
	Fn2144(m, d)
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
	Y = Fn4108(m, i, p, 16871016, g)
	a = m.M
	goto b
q:
	t = -2147483648
	goto r
}
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn2152(m, l1)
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
	ad = Fn2980(m, l1, l2, l3, l4, c+8, N, 62)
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
	ae = Fn2987(m, l1, c+8, l0)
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
	Fn2144(m, b)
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
	Fn3044(m, ab, F, b, G, d)
	a = m.M
	H = l0 + 20
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + d
	I = G
	goto f
e:
	E = -1
	Z = Fn2996(m, l0, d, h)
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
	O = 17044872
C:
	ai = Fn4103(m, ah, O, c)
	a = m.M
	e = L
	goto a
B:
	O = 17044927
	goto C
}
func Fn3119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn3052(m, 16885718)
	a = m.M
	if c == r {
		goto a
	}
	Fn4107(m, t, s, c)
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
	Fn2144(m, c)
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
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn4116(m, v, 16929449)
	a = m.M
	return -1
f:
	if f != 20225472 {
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
	Fn4116(m, y, 16950517)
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
	Fn4116(m, z, 16929681)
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
func Fn3259(m *base.Module, l0 int32, l1 int32) int32 {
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
			Fn4116(m, v, 16900267)
			a = m.M
			f = u
		}
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = p
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[8]))
		s = Fn4103(m, r, 16855450, d)
		a = m.M
		f = q
	}
	m.G0 = d + 16
	return f
}
func Fn3335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, d, l, D, E, n, o, g, p, h, q, e, F, i, r int32
	var s, G, H, I, t, u, j, v, w, J, K, L, x, y, z, b int32
	var c, A, B, f int32
	k = 20199428
	if uint32(l2+-4) < 4294967294 {
		f = k
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C != 20227892 {
		f = k
		goto b
	}
	d = 1
	l = 12
	D = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = Fn2162(m, D, E, 2)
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
	t = Fn577(m, G, I)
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
	x = Fn577(m, J, L)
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
	B = 20150632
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
	B = 20150616
	goto l
}
func Fn3336(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == s {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))) = S + -1
	Fn2197(m, j)
	a = m.M
	e = j
e:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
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
	c = Fn2624(m, 20213584, g)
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
	A = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2144(m, f)
	a = m.M
	d = g
a:
	m.G0 = b + 16
	return d
i:
	f = s
	goto f
d:
	t = Fn4220(m, 20187664)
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
	Y = Fn3325(m, b, l0)
	a = m.M
	if Y == I {
		goto j
	}
	Z = Fn3325(m, b, l1)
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
	Fn2144(m, q)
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
	Fn2144(m, r)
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
	Fn2144(m, k)
	a = m.M
	d = h
	goto a
k:
	aa = Fn3326(m, b)
	a = m.M
	d = aa
	goto a
}
func Fn3568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, y, b, d, n, z, g, o, A, B, C, D, E, i, F int32
	var G, p, H, I, j, c, J, e, K, L, q, r, N, f, O, P int32
	var s, t, h, u, v, w, x int32
	_, _ = D, H
	if l1 == 0 {
		return 20198636
	}
	k = 16879720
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
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	D = Fn4108(m, d, C, 16857192, b+16)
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
	c = Fn2626(m, I, j, j)
	a = m.M
	if c == j {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn3540(m, l0, J)
	a = m.M
	if e == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+676)))
	L = Fn2171(m, c, K, e)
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
	Fn2144(m, e)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn3540(m, l0, N)
	a = m.M
	if f == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+876)))
	P = Fn2171(m, c, O, f)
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
	Fn2144(m, f)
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
	H = Fn12657(m, p, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, p)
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
	Fn2144(m, c)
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
	Fn2144(m, h)
	a = m.M
	goto b
d:
	goto b
	goto b
}
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = Fn4244(m, l1, l2, h, l3, 20231932, 1, 5, h, h, l)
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
	Q = Fn4398(m, H, e, f, g, d)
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
	K = Fn1653(m, I, k+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L == 0 {
		q = K
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, N, 16791302)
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
func Fn3807(m *base.Module, l0 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[67]))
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
	n = *(*int32)(unsafe.Add(a, _consts[68]))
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 16801820
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	aH = Fn4103(m, aG, 16797031, g)
	a = m.M
	i = -1
a:
	m.G0 = g + 32
	if i < 0 {
		k = aB
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	al = 17030149
	I = 0
	aO = m.G0
	c = aO - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	o = Fn4648(m, al, I)
	a = m.M
	if o < I {
		p = I
		goto e
	}
	if o != 0 {
		goto w
	}
	p = 20198636
e:
	m.G0 = c + 16
	k = p
b:
	m.G0 = b + 48
	return k
u:
	aS = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 16801820
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = Fn4103(m, aV, 16797031, h)
	a = m.M
	j = -1
c:
	m.G0 = h + 32
	if j < 0 {
		k = aS
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	ay = 17030149
	az = 16
	aA = b + az
	T = 0
	a3 = m.G0
	d = a3 - az
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	r = Fn4648(m, ay, T)
	a = m.M
	if r < T {
		s = T
		goto f
	}
	if r != 0 {
		goto D
	}
	s = 20198636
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
	x = base.B2i32(l == 20217688)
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
	D = base.B2i32(n == 20217688)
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
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = 16902900
		aK = *(*int32)(unsafe.Add(a, _consts[8]))
		aL = Fn4103(m, aK, 16859100, g+16)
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
	Fn2144(m, e)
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
		aQ = Fn4649(m, c+8, c+4)
		a = m.M
		p = aQ
		goto e
	}
	aR = Fn4650(m, c+8, c+4, 0, o)
	a = m.M
	p = aR
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = Fn4103(m, a8, 16897213, b+32)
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
	O = base.B2i32(q == 20217688)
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
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(h)+20)) = 16841824
		aZ = *(*int32)(unsafe.Add(a, _consts[8]))
		a0 = Fn4103(m, aZ, 16859100, h+16)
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
	Fn2144(m, f)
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
		a5 = Fn4649(m, d+8, d+4)
		a = m.M
		s = a5
		goto f
	}
	a6 = Fn4650(m, d+8, d+4, 0, r)
	a = m.M
	s = a6
	goto f
}
func Fn3932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aw = Fn1799(m, h, l1, d+12)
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
	y = Fn1670(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	if y == 0 {
		b = W
		goto a
	}
	Z = -1
	ax = Fn1807(m, h, l1, y)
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
	if t == 20193232 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if ak&536870912 != 0 {
		goto e
	}
	al = Fn2627(m, t, 20193232)
	a = m.M
	if al != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
l:
	m.G0 = c + 16
	if u == -1 {
		goto s
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if g != 20150616 {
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
	Fn2144(m, g)
	a = m.M
	goto b
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if am != 20225472 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if F != -1 {
		P = F
		goto m
	}
v:
	G = Fn2165(m, l1)
	a = m.M
	if G != -1 {
		P = G
		goto m
	}
	e = Fn4125(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if an == H {
		goto w
	}
	Fn4105(m, e)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto l
m:
	ar = Fn1781(m, r, l1, P, c+12)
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
	if I != 20193232 {
		goto y
	}
	K = 17036955
	L = H
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	aq = Fn4103(m, L, K, c)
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
	Fn2144(m, e)
	a = m.M
	goto f
y:
	ao = Fn2627(m, I, 20193232)
	a = m.M
	if ao != 0 {
		goto A
	}
	J = 17036996
B:
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	K = J
	L = ap
	goto z
A:
	J = 17036955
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
	Fn2144(m, ae)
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
	ay = Fn1654(m, X)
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
func Fn3973(m *base.Module, l0 int32) {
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
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	l = w + 3824
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + -1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y & 1
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z == f {
	} else {
		Fn3367(m, l0)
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
				Fn2144(m, b)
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
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if 254 < uint32(t) {
		B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		C = *(*int32)(unsafe.Add(a, uint32(B+160)))
		m.T0[C].(func(*base.Module, int32))(m, l0)
		a = m.M
		return
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = l0
	return
}
func Fn4000(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	if f == j {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))) = E + -1
	Fn2197(m, f)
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
	t = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2144(m, b)
	a = m.M
a:
	return z
d:
	k = 20233072
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	if g&4 == l {
		q = n
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	F = *(*int32)(unsafe.Add(a, uint32(o+16)))
	G = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = F + G
	q = n + p<<2 + (p+3)&-4 + 4
h:
	d = Fn4221(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = r + 1
i:
	Fn2197(m, d)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if H&4 == 0 {
		goto b
	}
	Fn1893(m, d, k)
	a = m.M
b:
	if d == 0 {
		z = j
		goto g
	}
	c = d
	goto e
}
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, h, b, l, c, n, o, D, E, p, F, d, i, q, e, G int32
	var H, j, r, s, t, u, v, k, w, I, J, K, L, N, O, x int32
	var f, y, z, A, B, g int32
	_ = L
	C = m.G0
	h = C - 16
	m.G0 = h
	b = Fn4625(m, l1, 6, 1)
	a = m.M
	if b != 0 {
		goto f
	}
	l = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = 16952328
	o = Fn12685(m, n)
	a = m.M
	if -1 < o {
		goto g
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, E, 16900328)
	a = m.M
	d = D
h:
	if d == 0 {
		goto b
	}
	i = Fn4110(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q != -5524 {
		goto i
	}
	Fn4127(m)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	j = H
c:
	Fn4107(m, l0, j, d)
	a = m.M
	Fn4130(m, l0, i)
	a = m.M
	if c == 0 {
		goto k
	}
	r = Fn4110(m, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
l:
	Fn1102(m, r, c)
	a = m.M
	Fn4100(m, l0, r)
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
	Fn2144(m, d)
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
	Fn2144(m, B)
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
	L = Fn4103(m, K, 16980960, h)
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
	F = Fn3050(m, n, o, 1, p, p)
	a = m.M
	d = F
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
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
	Fn4100(m, l0, i)
	a = m.M
	j = e
	goto c
m:
	N = Fn4021(m, l0, b, 8, 1756, l2)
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
func Fn4087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, c, d, k, l, n, o, e, b, f, g, p, q, r, s int32
	var h int64
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	if l1 != i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+3720)))
	c = j + 952
	if c == 0 {
		goto c
	}
	Fn4079(m, c)
	a = m.M
b:
	d = l1 + 5524
	if d != 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4836(m, l, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16914032
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795683
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
c:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4836(m, s, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16914143
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795683
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[78]))) = 0
	Fn4079(m, d)
	a = m.M
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	e = Fn4149(m, 16863733, o, n)
	a = m.M
	if e != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76])))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76]))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4836(m, q, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16914084
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795683
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76]))) = e
	return
}
func Fn4199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, h, i, ad, ae, D, c, E, F, G, H, k, I, af, J int32
	var ag, b, j, K, l, d, ah, ai, L, aj, N, n, ak, al, o, O int32
	var p, P, q, e, am, an, Q, ao, R, r, ap, aq, s, S, t, T int32
	var u, f, ar, as, U, at, V, v, au, av, w, W, x, X, y, g int32
	var aw, ax, Y, ay, Z, z, az, aA, A, aa, ab, ac int32
	B = 0
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if i == C {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32]))) = ae + -1
	Fn2197(m, i)
	a = m.M
	c = i
l:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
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
	D = Fn4220(m, 20187664)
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
	Fn2144(m, b)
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
	Fn4147(m, 16960581, 569)
	a = m.M
	o = -1
	goto d
s:
	al = Fn1566(m, b, d)
	a = m.M
	o = al
	goto d
e:
	Fn4147(m, 16960581, 569)
	a = m.M
	s = -1
	goto f
x:
	aq = Fn1566(m, b, e)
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
	Fn4147(m, 16960581, 569)
	a = m.M
	w = -1
	goto h
E:
	av = Fn1566(m, b, f)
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
	Fn4147(m, 16960581, 569)
	a = m.M
	A = -1
	goto j
I:
	aA = Fn1566(m, b, g)
	a = m.M
	A = aA
	goto j
}
func Fn4225(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if e&64 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if c == 0 {
		goto b
	}
	f = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if f == 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+-8)))
	if g != 0 {
		d = 1
		goto c
	}
a:
	d = 0
c:
	return d
}
func Fn4246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn4116(m, A, 16924280)
	a = m.M
	e = z
a:
	m.G0 = g + 16
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = Fn4245(m, l1, d, l2, l3)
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
func Fn4288(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, E, i, F, G, l, n, d, o, p, b, q, r, s, t, u int32
	var v, j, w, H, x, I, y, z, e, A, k, f, B, J, g, C int32
	var h, D, K int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		goto d
	}
	h = 20309480
a:
	D = 12
	K = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	*(*int32)(unsafe.Add(a, uint32(h+D))) = K
	return h
d:
	E = 20235928
	if -1 < c {
		goto e
	}
	Fn4147(m, 16961392, 2056)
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
	s = *(*int32)(unsafe.Add(a, _consts[11]))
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
	F = *(*int32)(unsafe.Add(a, _consts[79]))
	G = *(*int32)(unsafe.Add(a, _consts[80]))
	l = 3
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	d = Fn4221(m, (F+G*c+l)&-4, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != i))<<(uint(l)%32))
	a = m.M
	if d == i {
		p = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = E
	o = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = o + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	p = d
h:
	b = p
	goto f
}
func Fn4463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, e, f, j, c, d, g, h, k int32
	var i int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 2147483647 {
		if -1 < l2 {
			e = Fn2366(m, l3)
			a = m.M
			if e != 0 {
				f = 4
				j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
				c = Fn2360(m, j, b<<2+f)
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
				Fn2361(m, e)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16789779
				*(*int32)(unsafe.Add(a, uint32(l0))) = 1
				return
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16789779
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17003438
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16789779
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16789779
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn4650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = 20309452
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
	H = Fn4649(m, l0, l1)
	a = m.M
	if H != 0 {
		goto x
	}
	h = 0 - o
	c = Fn2567(m, h)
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
	aM = Fn4125(m)
	a = m.M
	J = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, aM)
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
	Fn2144(m, c)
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
	Fn4116(m, aO, 16802958)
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
	Fn2144(m, b)
	a = m.M
	goto a
v:
	d = Fn2567(m, l3)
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
	aQ = Fn4125(m)
	a = m.M
	aq = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, aQ)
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
	Fn2144(m, d)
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
	Fn4116(m, aS, 16802958)
	a = m.M
J:
	return 0
g:
	return ao
u:
	if !(-1 < l3) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(l3) {
		goto K
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
	f = aH + l3<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if g == aG {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = aJ + -1
	Fn2197(m, g)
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
	B = *(*int32)(unsafe.Add(a, _consts[11]))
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
	z = Fn4137(m)
	a = m.M
	if z != 0 {
		e = z
		goto M
	}
	goto q
p:
	y = Fn4222(m, 20216096, l3)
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
	Fn4116(m, aP, 16802958)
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
	aN = Fn4125(m)
	a = m.M
	i = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, aN)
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
	Fn2144(m, i)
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
	aR = Fn4125(m)
	a = m.M
	j = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, aR)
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
	Fn2144(m, j)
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
func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, s, G, ai, j, t, aj, d, k, ak, H, n, I, al, J int32
	var K, L, e, am, N, O, P, Q, an, o, ao, R, u, ap, v, S int32
	var f, p, aq, T, U, g, w, ar, q, V, l, as, W, x, c, at int32
	var y, X, au, Y, av, z, aw, ax, ay, A, h, Z, r, B, az, aa int32
	var aA, aB, ab, aC, ac, ad, ae, C, af, D, E, F, i, ag int32
	_, _, _, _, _, _ = ak, aq, as, au, ax, aB
	ah = base.I32_rem_u_s(l0, int32(257))
	b = ah << 4
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if s != 0 {
		goto k
	}
	G = 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = G
	if s == 0 {
		goto b
	}
	ai = m.G0
	j = ai - 80
	m.G0 = j
	t = j + 4
	Fn4669(m, t)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	d = aj
c:
	if d&1 != 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	ak = base.B2i32(k == d)
	if k == d {
		goto n
	}
	H = k
o:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = H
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
	K = b + 20238916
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
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	R = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = R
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	aq = base.B2i32(p == 1)
	if p == 1 {
		goto t
	}
	T = p
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = T
	if p == 1 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if q == g {
		goto x
	}
	V = q
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = V
	if q != g {
		x = q
		goto g
	}
	Fn4672(m, w+4)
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
	au = Fn12505(m, c, 0)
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
	ax = Fn12502(m, z, 1)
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
	Fn12491(m, F, 1, B^128)
	a = m.M
a:
	return
p:
	Fn4670(m, t)
	a = m.M
	m.G0 = j + 80
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if n == d {
		goto J
	}
	I = n
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = I
	*(*int32)(unsafe.Add(a, uint32(j))) = d & -2
	if n != d {
		J = n
		goto q
	}
L:
	al = Fn4671(m, t, -1)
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
	Fn4734(m, 16786022, 16953874)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	as = base.B2i32(l == g)
	if l == g {
		goto N
	}
	W = l
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = W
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
	Fn12491(m, A, 1, 0)
	a = m.M
	goto h
Q:
	Z = h + 1
	goto R
E:
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	if aA == 20541328 {
		goto S
	}
	aB = Fn12480(m, 20541328)
	a = m.M
S:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, _consts[86]))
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
	*(*int32)(unsafe.Add(a, _consts[87])) = f + 24
U:
	ad = ab << 1 & (r << 29) >> 31 & 2147483647
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	af = 20541328
	if C == 20541400 {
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
func Fn4690(m *base.Module, l0 int32, l1 int32) {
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
func Fn4820(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, h, B, k, o, C, p, b, q, D, i, E, r, s, t, e int32
	var c, F, u, f, l, v, G, j, H, w, x, y, g, d, I, z int32
	var A int32
	var J, K int64
	_, _, _, _, _, _, _, _ = B, C, D, E, F, G, H, I
	n = 0
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = Fn2358(m, 4)
	a = m.M
	if h == n {
		A = n
		goto b
	}
	B = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if k != 0 {
		goto g
	}
	o = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(o)
	if k == 0 {
		goto i
	}
	C = Fn4595(m, 20243960, -1, 0)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, _consts[89]))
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	E = base.B2i32(i == 1)
	if i == 1 {
		goto l
	}
	r = i
m:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(r)
	if i == 1 {
		goto a
	}
	s = 20243960
	t = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if t&1 == 0 {
		goto d
	}
	e = t
n:
	if e&2 == 0 {
		goto o
	}
	Fn4674(m, s, 1904, s)
	a = m.M
a:
	Fn2361(m, h)
	a = m.M
	return 0
b:
	return A
g:
	o = k
	goto h
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if f == -1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if l == f {
		goto q
	}
	v = l
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = v
	if l != f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
p:
	G = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	H = base.B2i32(j == 1)
	if j == 1 {
		goto s
	}
	w = j
t:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(w)
	if j == 1 {
		goto e
	}
	x = 20243960
	y = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if y&1 == 0 {
		goto f
	}
	g = y
u:
	if g&2 == 0 {
		goto v
	}
	Fn4674(m, x, 1904, x)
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
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto d
o:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	F = base.B2i32(c == e&255)
	if c == e&255 {
		goto x
	}
	u = c
y:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(u)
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
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto f
v:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	I = base.B2i32(d == g&255)
	if d == g&255 {
		goto A
	}
	z = d
B:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(z)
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
func Fn5195(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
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
	*(*int32)(unsafe.Add(a, _consts[91])) = u
	ab = Fn5202(m, l0, b+44)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[92]))))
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
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	if q != 48 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn1132(m, S)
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[92]))))
	if P != 97 {
		e = l0
		f = h
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[92]))))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[92]))))
	if A != 110 {
		e = l0
		f = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[92]))))
	if C != 102 {
		e = l0
		f = h
		goto a
	}
	d = c + 3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[92]))))
	if E != 105 {
		g = d
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[92]))))
	if G != 110 {
		g = d
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[92]))))
	if I != 105 {
		g = d
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[92]))))
	if K != 116 {
		g = d
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[92]))))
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
	W = Fn4103(m, V, 17045176, b)
	a = m.M
	n = float64(-1)
	goto e
f:
	if l == l0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		X = *(*int32)(unsafe.Add(a, _consts[5]))
		Y = Fn4103(m, X, 17045176, b+16)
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
	Z = Fn4103(m, l2, 17045130, b+32)
	a = m.M
	goto d
}
func Fn5291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = Fn4245(m, 17001546, l2, 1, 2)
	a = m.M
	if P == 0 {
		h = u
		goto a
	}
g:
	v = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Fn516(m, Q, b+16, v)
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
	y = Fn1665(m, S, b+12, x, 23)
	a = m.M
	if y < w {
		h = w
		goto a
	}
	if uint32(y) < 5 {
		goto d
	}
	T = 0
	z = *(*int32)(unsafe.Add(a, _consts[93]))
	e = Fn3052(m, 16929885)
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
	Fn4764(m, r)
	a = m.M
	V = Fn8072(m, I, H, q)
	a = m.M
	if r != 0 {
		goto k
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == 0 {
		goto l
	}
	Fn515(m, b+16)
	a = m.M
l:
	m.G0 = b + 64
	return h
h:
	p = 0
	U = *(*int32)(unsafe.Add(a, _consts[19]))
	if z != 0 {
		goto m
	}
	A = U
n:
	B = 0
	j = Fn3416(m, e, A, 1, B, B)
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
	Fn2144(m, e)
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
	Fn2144(m, j)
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
	g = c<<4 + 20252432
b:
	h = g
	goto a
j:
	W = Fn8072(m, I, H, q)
	a = m.M
	c = W
	goto f
q:
	c = V
	goto f
k:
	Fn4781(m, r)
	a = m.M
	goto q
p:
	if 1073741823 < uint32(c) {
		goto r
	}
	X = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if n == X {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = Z + -1
	Fn2197(m, n)
	a = m.M
	o = n
t:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c
	K = 8
	*(*int32)(unsafe.Add(a, uint32(o+K))) = K
	g = o
	goto b
r:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto u
	}
	ab = Fn4137(m)
	a = m.M
	g = 0
	goto b
s:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		aa = Fn4137(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	J = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = J + 1
v:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	o = f
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	L = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = L + 1
w:
	Fn2197(m, d)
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
func Fn5355(m *base.Module, l0 int32) {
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
	Fn4734(m, 16797950, 17037819)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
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
	Fn2144(m, e)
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
	Fn2144(m, f)
	a = m.M
e:
	return
f:
	x = Fn4018(m, h, g)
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
	Fn2144(m, b)
	a = m.M
	goto a
	goto f
}
func Fn5360(m *base.Module, l0 int64) int32 {
	a := m.M
	var I, J, K, d, L, n, c, N, o, e, O, t, u, v, w, f int32
	var p, x, b, q, g, P, y, h, Q, R, z, r, i, S, A, T int32
	var U, V, s, j, W, B, X, C, k, D, E, F, G, H, Y, Z int32
	var aa int32
	var ab, ac, ad, l int64
	_, _, _, _, _, _, _ = J, O, P, R, S, V, W
	I = *(*int32)(unsafe.Add(a, _consts[94]))
	J = Fn4595(m, I, -1, 0)
	a = m.M
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[95]))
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
	ad = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, _consts[96])) = ad + -1
	x = f + 20
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	Fn2361(m, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[94]))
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
	Fn4611(m, q)
	a = m.M
i:
	h = b + 4
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = Fn4595(m, Q, -1, 0)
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
	Fn4611(m, r)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T < 1 {
		goto m
	}
n:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = Fn4595(m, U, -1, 0)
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
	Fn4611(m, s)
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
	Y = Fn4125(m)
	a = m.M
	Z = Fn4047(m, H)
	a = m.M
	if -1 < Z {
		goto u
	}
	Fn4127(m)
	a = m.M
u:
	Fn4105(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
t:
	Fn2361(m, k)
	a = m.M
	if E != 0 {
		k = E
		goto s
	}
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn5122(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	Fn2361(m, b)
	a = m.M
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	f = c
	goto b
c:
	*(*int32)(unsafe.Add(a, _consts[95])) = w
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
	o = *(*int32)(unsafe.Add(a, _consts[94]))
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
	Fn4611(m, o)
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
func Fn5515(m *base.Module, l0 int32) int32 {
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
	v = 20198636
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1073741823 < w {
		c = v
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = w + 1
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
	Fn2144(m, c)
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
	Fn4116(m, Q, 16908232)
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
	Fn4116(m, X, 16944782)
	a = m.M
	p = W
i:
	b = p
	goto a
r:
	V = Fn3058(m, e, d)
	a = m.M
	b = V
	goto a
q:
	U = Fn3057(m, e, d)
	a = m.M
	b = U
	goto a
p:
	switch d {
	case 0:
		p = 20275416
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
	f = Fn3042(m, d, o)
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
	z = y*24 + 20302276
z:
	b = z
	goto a
y:
	z = y<<5 + 20301252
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
	F = Fn562(m, b)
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
	Fn2144(m, b)
	a = m.M
k:
	if F == 0 {
		s = k
		goto h
	}
	j = F
	goto c
e:
	Fn4147(m, 16960581, 569)
	a = m.M
	r = -1
	goto f
m:
	ae = Fn1566(m, i, c)
	a = m.M
	r = ae
	goto f
}
func Fn5598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, d, v, w, e, x, y, z, A int64
	var c, f, g, B, h, i, j, C, k, l, D, E, F, b, n, G int32
	var o, p, q, H, r, s, I int32
	t = Fn5614(m, l0)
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
			b = Fn5617(m, F+44, l2)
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
func Fn5668(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	if f == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = O + -1
	Fn2197(m, f)
	a = m.M
	c = f
h:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	y = c + -4
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | P&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = t
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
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
	b = Fn1649(m, l1)
	a = m.M
	if b == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	i = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if i == 20193232 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if R&536870912 != 0 {
		goto b
	}
	S = Fn2627(m, i, 20193232)
	a = m.M
	if S != 0 {
		goto b
	}
	Fn4147(m, 16960634, 5251)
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
	X = Fn4103(m, W, 16875348, d)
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
	Fn2144(m, b)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0+68))) = -1
	n = 0
c:
	m.G0 = d + 16
	return n
g:
	s = Fn4220(m, 20190240)
	a = m.M
	if s != 0 {
		c = s
		goto h
	}
	Fn1777(m, 20193444)
	a = m.M
	h = 0
	goto i
k:
	if j != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	Y = 20198636
	k = *(*int32)(unsafe.Add(a, uint32(B+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if Z&32 != 0 {
		goto m
	}
	if k == 20193232 {
		goto n
	}
	aa = Fn2627(m, k, 20193232)
	a = m.M
	if aa == 0 {
		goto o
	}
n:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ab, 16792923)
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
	Fn2144(m, b)
	a = m.M
e:
	if l != 0 {
		goto a
	}
	n = 1
	goto c
b:
	T = Fn1831(m, A, b)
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
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = D + 1
q:
	ac = Fn1792(m, B, b, Y)
	a = m.M
	l = ac
	goto d
o:
	Fn4147(m, 16960634, 2799)
	a = m.M
	l = -1
	goto d
}
func Fn5744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, N, d, O, l, P, x, y, n, z, A, Q, o, R, B, S int32
	var T, U, V, p, W, q, C, r, s, X, e, D, Y, Z, aa, ab int32
	var ac, f, ad, g, E, ae, af, ag, ah, ai, h, F, aj, ak, t, u int32
	var al, i, G, am, an, ao, ap, aq, j, v, ar, b, H, c, I, as int32
	var at, J, K, k int32
	var L int64
	_, _, _, _, _ = V, ac, ai, aq, at
	w = 20441608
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
	V = Fn4103(m, U, 16923199, d)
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
	if Y == 20216096 {
		goto o
	}
	Fn4147(m, 16961155, 2967)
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
	I = Fn2363(m, 8, 4)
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
	if am == 20190240 {
		goto r
	}
	Fn4147(m, 16961155, 2949)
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
	if ae == 20216096 {
		goto s
	}
	Fn4147(m, 16961155, 2967)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16912476
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = Fn4103(m, ab, 16806393, e)
	a = m.M
	f = aa
	goto d
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if af == 0 {
		h = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16912476
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = Fn4103(m, ah, 16806393, g)
	a = m.M
	h = ag
	goto f
r:
	an = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if an == 0 {
		j = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 16912476
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = Fn4103(m, ap, 16806929, i)
	a = m.M
	j = ao
	goto e
b:
	return k
q:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	at = Fn1132(m, as)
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
	Fn2144(m, b)
	a = m.M
	k = c
	goto b
}
func Fn5952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aw = Fn4245(m, 16943136, l2, I, I)
	a = m.M
	if aw == 0 {
		return 0
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ax != 20182860 {
		goto m
	}
	aO = *(*float64)(unsafe.Add(a, uint32(r+8)))
	b = aO
b:
	N = 4
	s = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	aA = *(*int32)(unsafe.Add(a, uint32(s+N)))
	if aA != 20182860 {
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
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if t == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = aF + -1
	f = t
e:
	Fn2197(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = b
	S = f
p:
	return S
m:
	ah = Fn1341(m, r)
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
	ai = Fn1341(m, s)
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
	*(*int32)(unsafe.Add(a, _consts[91])) = aH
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
	*(*int32)(unsafe.Add(a, _consts[91])) = 18
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aJ, 16862517)
	a = m.M
	return aI
o:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		aG = Fn4137(m)
		a = m.M
		S = aG
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20182860
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < R {
		f = j
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = R + 1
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
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	if y == aK {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))) = aM + -1
	g = y
k:
	Fn2197(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = d
	ag = g
L:
	return ag
K:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		aN = Fn4137(m)
		a = m.M
		ag = aN
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20182860
	af = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < af {
		g = p
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = af + 1
	g = p
	goto k
}
func Fn6029(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	if H == an {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22]))) = aq + -1
	o = H
i:
	Fn2197(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = float64(3.141592653589793)
	e = o
q:
	as = Fn4654(m, l0, 16897848, e)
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
	Fn2144(m, e)
	a = m.M
b:
	if as < 0 {
		c = d
		goto a
	}
	at = 0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	if I == at {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))) = av + -1
	p = I
j:
	Fn2197(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = float64(2.718281828459045)
	f = p
s:
	ax = Fn4654(m, l0, 16936906, f)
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
	Fn2144(m, f)
	a = m.M
c:
	if ax < 0 {
		c = d
		goto a
	}
	ay = 0
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	if J == ay {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22]))) = aA + -1
	q = J
k:
	Fn2197(m, q)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q+8))) = float64(6.283185307179586)
	g = q
u:
	aC = Fn4654(m, l0, 16786988, g)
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
	Fn2144(m, g)
	a = m.M
d:
	if aC < 0 {
		c = d
		goto a
	}
	aD = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	K = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	if K == aD {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22]))) = aF + -1
	r = K
l:
	Fn2197(m, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r+8))) = math.Float64frombits(uint64(0x7ff0000000000000))
	h = r
w:
	aH = Fn4654(m, l0, 16905829, h)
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
	Fn2144(m, h)
	a = m.M
e:
	if aH < 0 {
		c = d
		goto a
	}
	aI = 0
	aX = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	ab = b + 16
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	L = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100])))
	if L == aI {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101]))) = aK + -1
	i = L
m:
	Fn2197(m, i)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = a0
	j = i
y:
	aM = Fn4654(m, l0, 16897603, j)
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
	Fn2144(m, j)
	a = m.M
f:
	if aM < 0 {
		c = d
		goto a
	}
	aN = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	N = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20])))
	if N == aN {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22]))) = aP + -1
	s = N
n:
	Fn2197(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = math.Float64frombits(uint64(0x7ff8000000000000))
	k = s
A:
	aR = Fn4654(m, l0, 16890331, k)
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
	Fn2144(m, k)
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
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	if O == aS {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101]))) = aU + -1
	l = O
o:
	Fn2197(m, l)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = a2
	n = l
C:
	aW = Fn4654(m, l0, 16897598, n)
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
	Fn2144(m, n)
	a = m.M
h:
	c = aW >> 31
a:
	m.G0 = b + 48
	return c
p:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		ar = Fn4137(m)
		a = m.M
		e = ar
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20182860
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < P {
		o = u
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = P + 1
	o = u
	goto i
r:
	w = Fn2372(m, 16)
	a = m.M
	if w == 0 {
		aw = Fn4137(m)
		a = m.M
		f = aw
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20182860
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < S {
		p = w
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = S + 1
	p = w
	goto j
t:
	y = Fn2372(m, 16)
	a = m.M
	if y == 0 {
		aB = Fn4137(m)
		a = m.M
		g = aB
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20182860
	V = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < V {
		q = y
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = V + 1
	q = y
	goto k
v:
	A = Fn2372(m, 16)
	a = m.M
	if A == 0 {
		aG = Fn4137(m)
		a = m.M
		h = aG
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20182860
	Y = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < Y {
		r = A
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = Y + 1
	r = A
	goto l
x:
	C = Fn2372(m, 24)
	a = m.M
	if C == 0 {
		aL = Fn4137(m)
		a = m.M
		j = aL
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 20158236
	ac = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < ac {
		i = C
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = ac + 1
	i = C
	goto m
z:
	E = Fn2372(m, 16)
	a = m.M
	if E == 0 {
		aQ = Fn4137(m)
		a = m.M
		k = aQ
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 20182860
	af = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < af {
		s = E
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = af + 1
	s = E
	goto n
B:
	G = Fn2372(m, 24)
	a = m.M
	if G == 0 {
		aV = Fn4137(m)
		a = m.M
		n = aV
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20158236
	ai = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < ai {
		l = G
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = ai + 1
	l = G
	goto o
}
func Fn6105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn4116(m, ac, 16805622)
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
	h = Fn4221(m, C, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != y))<<3)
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
	Fn2197(m, h)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if ah&4 == 0 {
		goto b
	}
	Fn1893(m, h, e)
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
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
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
	i = Fn4221(m, I, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != E))<<3)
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
	Fn2197(m, i)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if ak&4 == 0 {
		goto d
	}
	Fn1893(m, i, f)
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
		ao = Fn4595(m, d, -1, 1)
		a = m.M
	}
	T = 12
	ap = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	*(*int32)(unsafe.Add(a, uint32(b+T))) = ap
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	av = *(*int64)(unsafe.Add(a, uint32(v)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	o = Fn12727(m, 128, 1)
	a = m.M
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, o, aq, int32(128))
	U = 8
	c = Fn12727(m, U, U)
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
	k = Fn12722(m, 16)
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
		as = Fn1132(m, ar)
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
	Fn4674(m, d, 1904, d)
	a = m.M
g:
	if p == 0 {
		goto z
	}
	return b
n:
	L = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn12725(m, o)
	a = m.M
	goto e
t:
	Fn12725(m, c)
	a = m.M
	goto f
v:
	V = 0
	goto w
h:
	Fn4734(m, 16895877, 16953874)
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
	Fn2144(m, b)
	a = m.M
i:
	return 0
}
func Fn6116(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, E, F, G, d, n, e, c, H, I, J, K, u, o, f, L int32
	var N, O, P, v, p, g, Q, R, S, T, w, q, h, U, V, W int32
	var X, x, r, i, Y, Z, aa, ab, y, s, j, ac, ad, ae, af, z int32
	var k, ag, A, B, l, ah, C, D, b int32
	_ = F
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 20198044 {
		goto d
	}
	E = Fn2627(m, t, 20198044)
	a = m.M
	if E != 0 {
		goto d
	}
	F = Fn4136(m)
	a = m.M
	d = 0
k:
	n = 0
	e = Fn2642(m, n, 20450964, n, l0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	c = -1
	if e == 0 {
		b = c
		goto a
	}
	H = Fn2608(m, e)
	a = m.M
	if H != 0 {
		goto e
	}
	I = Fn2678(m, e)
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
	f = Fn2642(m, o, 20450984, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	if f == 0 {
		b = c
		goto a
	}
	L = Fn2608(m, f)
	a = m.M
	if L != 0 {
		goto f
	}
	N = Fn2678(m, f)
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
	g = Fn2642(m, p, 20451004, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	if g == 0 {
		b = c
		goto a
	}
	Q = Fn2608(m, g)
	a = m.M
	if Q != 0 {
		goto g
	}
	R = Fn2678(m, g)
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
	h = Fn2642(m, q, 20451024, q, l0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = h
	if h == 0 {
		b = c
		goto a
	}
	U = Fn2608(m, h)
	a = m.M
	if U != 0 {
		goto h
	}
	V = Fn2678(m, h)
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
	i = Fn2642(m, r, 20451044, r, l0, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+16))) = i
	if i == 0 {
		b = c
		goto a
	}
	Y = Fn2608(m, i)
	a = m.M
	if Y != 0 {
		goto i
	}
	Z = Fn2678(m, i)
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
	j = Fn2642(m, s, 20451064, s, l0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = j
	if j == 0 {
		b = c
		goto a
	}
	ac = Fn2608(m, j)
	a = m.M
	if ac != 0 {
		goto j
	}
	ad = Fn2678(m, j)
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
	k = Fn3052(m, 16986938)
	a = m.M
	ag = Fn4654(m, l0, 16881155, k)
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
	Fn2144(m, k)
	a = m.M
b:
	if ag < 0 {
		b = c
		goto a
	}
	l = Fn1648(m, 2048)
	a = m.M
	ah = Fn4654(m, l0, 16989834, l)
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
	Fn2144(m, l)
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
	J = Fn2619(m, e)
	a = m.M
	K = Fn4654(m, l0, J, e)
	a = m.M
	u = K
	goto l
f:
	O = Fn2619(m, f)
	a = m.M
	P = Fn4654(m, l0, O, f)
	a = m.M
	v = P
	goto m
g:
	S = Fn2619(m, g)
	a = m.M
	T = Fn4654(m, l0, S, g)
	a = m.M
	w = T
	goto n
h:
	W = Fn2619(m, h)
	a = m.M
	X = Fn4654(m, l0, W, h)
	a = m.M
	x = X
	goto o
i:
	aa = Fn2619(m, i)
	a = m.M
	ab = Fn4654(m, l0, aa, i)
	a = m.M
	y = ab
	goto p
j:
	ae = Fn2619(m, j)
	a = m.M
	af = Fn4654(m, l0, ae, j)
	a = m.M
	z = af
	goto q
}
func Fn6250(m *base.Module, l0 int32) int32 {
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
	D = 16893950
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
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	aq = Fn4108(m, i, ap, 16857192, b+16)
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
	e = 20309452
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
	aE = Fn3723(m, U, 16893950)
	a = m.M
	if aE != 0 {
		h = 0
		goto b
	}
g:
	W = 0
	X = n + 12
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	j = Fn2567(m, aF)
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
	aa = Fn6250(m, aH+x)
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
	Fn2144(m, j)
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
	Fn2144(m, e)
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
	au = Fn12657(m, G, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if !(-1 < g) {
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto c
	}
	if 20 < uint32(g) {
		goto r
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	p = aw + g<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if q == av {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = ay + -1
	Fn2197(m, q)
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
	L = *(*int32)(unsafe.Add(a, _consts[11]))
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
	J = Fn4137(m)
	a = m.M
	if J != 0 {
		l = J
		goto t
	}
	goto j
i:
	I = Fn4222(m, 20216096, g)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2865
	ai = 17037773
	B = 0
	aN = m.G0
	c = aN - ah
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	r = Fn4648(m, ai, B)
	a = m.M
	if r < B {
		s = B
		goto d
	}
	if r != 0 {
		goto w
	}
	s = 20198636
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2865
	aK = Fn4647(m, 17037773, f)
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
		aP = Fn4649(m, c+8, c+4)
		a = m.M
		s = aP
		goto d
	}
	aQ = Fn4650(m, c+8, c+4, 0, r)
	a = m.M
	s = aQ
	goto d
}
func Fn6312(m *base.Module, l0 int32) {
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
		E = *(*int32)(unsafe.Add(a, _consts[11]))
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
						Fn2144(m, c)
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
	Fn2365(m, I)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn6334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = Fn4103(m, aa, 17051574, b)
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
	j = Fn873(m, aj, b+8, -2147483646, i)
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
	K = Fn2364(m, J, I)
	a = m.M
	if K != 0 {
		u = K
		goto b
	}
g:
	ah = Fn4137(m)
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
	p = base.B2i32(e == 20217688)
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
	c = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	if c == 0 {
		ae = Fn4137(m)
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
	h = Fn2362(m, I)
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
	Fn2144(m, j)
	a = m.M
	d = i
	goto a
}
func Fn6338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4116(m, A, 16912732)
	a = m.M
	c = -1
a:
	m.G0 = f + 16
	return c
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 20193232 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if B&536870912 != 0 {
		goto c
	}
	o = 20193232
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
		E = Fn4103(m, D, 16973229, f)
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
	Fn2144(m, d)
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
	b = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	if b == 0 {
		G = *(*int32)(unsafe.Add(a, _consts[1]))
		H = Fn1132(m, G)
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
func Fn6411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	if l == 0 {
		c = f
		goto a
	}
	h = b & 255
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))))
	if uint32(h) < uint32(n) {
		c = f
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))))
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
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	if l == 0 {
		c = g
		goto a
	}
	i = b & 255
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))))
	if uint32(i) < uint32(n) {
		c = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))))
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
func Fn6506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	if l == 0 {
		c = f
		goto a
	}
	h = b & 255
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[110]))))
	if uint32(h) < uint32(n) {
		c = f
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))))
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
func Fn6568(m *base.Module, l0 int32, l1 int32) int32 {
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
				K = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[112]))))
				L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<8|c&127<<1)+uint32(_consts[113]))))
				p = L
			}
			N = int32(*(*uint8)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[114]))))
			if N&1 != 0 {
				q = 20150616
			} else {
				q = 20150632
			}
			g = q
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = j
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[8]))
			B = Fn4103(m, A, 16940719, e)
			a = m.M
			g = z
		}
	} else {
		u = m.G0
		b = u - 16
		m.G0 = b
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		if l1 != 20198636 {
			w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			x = *(*int32)(unsafe.Add(a, uint32(w+12)))
			i = x
		} else {
			i = 16920033
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(b))) = 16789824
		y = Fn4103(m, v, 16847981, b)
		a = m.M
		m.G0 = b + 16
		g = 0
	}
	m.G0 = e + 16
	return g
}
func Fn6569(m *base.Module, l0 int32, l1 int32) int32 {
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
				K = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[112]))))
				L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<8|c&127<<1)+uint32(_consts[113]))))
				p = L
			}
			N = int32(*(*uint16)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[115]))))
			if int32(uint32(N)>>9)&1 != 0 {
				q = 20150616
			} else {
				q = 20150632
			}
			g = q
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = j
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[8]))
			B = Fn4103(m, A, 16941379, e)
			a = m.M
			g = z
		}
	} else {
		u = m.G0
		b = u - 16
		m.G0 = b
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		if l1 != 20198636 {
			w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			x = *(*int32)(unsafe.Add(a, uint32(w+12)))
			i = x
		} else {
			i = 16920033
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(b))) = 16909434
		y = Fn4103(m, v, 16847981, b)
		a = m.M
		m.G0 = b + 16
		g = 0
	}
	m.G0 = e + 16
	return g
}
func Fn6651(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4116(m, N, 16924329)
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
	*(*int32)(unsafe.Add(a, _consts[91])) = 50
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
	P = Fn4230(m, l1, l1+16, O, 16789903, h+12, 0)
	a = m.M
	q = P
	goto h
i:
	if uint32(k) < 1025 {
		goto m
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn4116(m, aa, 16929776)
	a = m.M
	d = Z
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = Fn1648(m, X)
	a = m.M
	d = Y
	goto a
j:
	if S != 3 {
		goto n
	}
	U = Fn12346(m, Q, e)
	a = m.M
	if U == 0 {
		goto o
	}
	t = 8
p:
	*(*int32)(unsafe.Add(a, _consts[91])) = t
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[91])) = 50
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
	c = Fn743(m, k, 0)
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
	*(*int32)(unsafe.Add(a, _consts[91])) = 50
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
	Fn2144(m, i)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if ai != 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = c
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	al = m.T0[ak].(func(*base.Module) int32)(m)
	a = m.M
	d = al
	goto a
y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = Fn744(m, c, am)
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
	ah = Fn12346(m, ab, f)
	a = m.M
	if ah == 0 {
		goto C
	}
	B = 8
D:
	*(*int32)(unsafe.Add(a, _consts[91])) = B
	goto e
B:
	*(*int32)(unsafe.Add(a, _consts[91])) = 50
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
	Fn2365(m, c)
	a = m.M
	goto f
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn4244(m, l1, l2, d, l3, 20464428, r, r, d, d, c+4)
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
	B = 20198636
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
	h = Fn873(m, 20283900, c+8, -2147483646, p)
	a = m.M
	if h == p {
		b = p
		goto a
	}
	q = 20198636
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
	Fn2144(m, h)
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
	n = base.B2i32(f == 20217688)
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
func Fn6676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn4244(m, l1, l2, d, l3, 20464572, r, r, d, d, c+4)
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
	B = 20198636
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
	g = Fn873(m, 20288228, c+8, -2147483646, p)
	a = m.M
	if g == p {
		b = p
		goto a
	}
	q = 20198636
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
	Fn2144(m, g)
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
	l = base.B2i32(f == 20217688)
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
func Fn6771(m *base.Module, l0 int32) {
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
		W = Fn1569(m, d, e, x)
		a = m.M
		b = W
	} else {
		Fn4147(m, 16960581, 768)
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
		Fn4120(m, 16838091, l, l)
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
				if B == 20198636 {
					C = 0
				} else {
					C = B
				}
				aa = *(*int32)(unsafe.Add(a, _consts[1]))
				f = Fn860(m, aa, A, Z, C)
				a = m.M
				if f != 0 {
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
				} else {
					*(*int32)(unsafe.Add(a, uint32(c))) = A
					ab = m.G0
					D = 16
					k = ab - D
					m.G0 = k
					*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
					Fn4120(m, 16982294, c, 0)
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
				Fn2144(m, b)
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
								Fn2144(m, g)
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
			Fn2365(m, p)
			a = m.M
		} else {
		}
	} else {
		Fn4147(m, 16960581, 1574)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = Fn4245(m, 16913634, l2, F, F)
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
	ak = Fn1653(m, ai, n+12)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if al == 0 {
		o = ak
		goto o
	}
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, am, 16791302)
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
	aq = Fn516(m, ap, c, v)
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
	Fn4147(m, 16960771, 1591)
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
	Fn4764(m, x)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = m.G0
	d = aA - 48
	m.G0 = d
	if -1 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = 28
	b = -1
f:
	m.G0 = d + 48
	if x != 0 {
		goto v
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aV == 0 {
		goto w
	}
	Fn515(m, c)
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
	K = Fn507(m, p)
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
	Fn2144(m, e)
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
	av = Fn1664(m, e, h+N, N, w, w, w)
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
	k = b<<4 + 20252432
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
	aM = *(*int32)(unsafe.Add(a, _consts[116]))
	aN = Fn4139(m, aM, W, W)
	a = m.M
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ay
	y = Fn12354(m, o, d+40, 1, t, d+36)
	a = m.M
	if y == 0 {
		goto D
	}
	if y != 76 {
		z = y
		goto j
	}
	aB = Fn12346(m, o, d+8)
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
	*(*int32)(unsafe.Add(a, _consts[91])) = z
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
	aE = *(*int32)(unsafe.Add(a, _consts[91]))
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
	Fn4219(m, i)
	a = m.M
H:
	if V&8 == 0 {
		goto k
	}
	aH = Fn4282(m, i)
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
	Fn4781(m, x)
	a = m.M
	goto G
k:
	aI = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aJ = Fn4829(m)
	a = m.M
	if aJ == 0 {
		goto m
	}
	aK = Fn4809(m)
	a = m.M
	if aI != aK {
		goto m
	}
	aL = Fn6924(m, i)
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
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	if r == aQ {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = aS + -1
	Fn2197(m, r)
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
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto L
	}
	aU = Fn4137(m)
	a = m.M
	k = 0
	goto b
J:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		aT = Fn4137(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	Z = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = Z + 1
M:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	s = j
	goto K
L:
	ac = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	ad = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = ad + 1
N:
	Fn2197(m, f)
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
func Fn6925(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[118]))
	if l == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if A != 20189268 {
		goto b
	}
	B = Fn2162(m, c, l, 2)
	a = m.M
	if B == 1 {
		b = 0
		goto a
	}
b:
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[119]))
	if n == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C != 20189268 {
		goto c
	}
	D = Fn2162(m, c, n, 2)
	a = m.M
	if D == 1 {
		b = 0
		goto a
	}
c:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120]))) = o
	*(*int32)(unsafe.Add(a, _consts[121])) = o
	E = *(*int32)(unsafe.Add(a, _consts[122]))
	p = E + 12
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F | 2
	e = 0
	q = *(*int32)(unsafe.Add(a, _consts[123]))
	if q == -1 {
		b = e
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(g)
e:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = G
	h = Fn12336(m, q, d+15, 1)
	a = m.M
	if -1 < h {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[91]))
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
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	I = *(*int32)(unsafe.Add(a, _consts[124]))
	if I != 0 {
		goto i
	}
	if s == 6 {
		b = e
		goto a
	}
i:
	t = 20244984
	i = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if i != 0 {
		goto j
	}
	u = 1
k:
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(u)
	if i == 0 {
		goto l
	}
	Fn4610(m, t)
	a = m.M
l:
	J = 20244988
	K = *(*int32)(unsafe.Add(a, _consts[126]))
	L = *(*int32)(unsafe.Add(a, _consts[127]))
	if K == L {
		goto m
	}
	N = 20248604
	v = *(*int32)(unsafe.Add(a, _consts[128]))
	j = v * 12
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130]))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131]))) = 3497
	w = 1
	O = base.I32_rem_s(v+w, int32(300))
	*(*int32)(unsafe.Add(a, _consts[128])) = O
	P = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = P + w
m:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	Q = base.B2i32(f == 1)
	if f == 1 {
		goto n
	}
	x = f
o:
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(x)
	if f == 1 {
		goto p
	}
	Fn4611(m, t)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, _consts[122]))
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
func Fn6956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = Fn4103(m, v, 16958502, d)
	a = m.M
	h = u
a:
	m.G0 = d + 16
	return h
d:
	if f|b|g != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[132]))
	if l4 == x {
		h = 20475268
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
func Fn6978(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if w != 0 {
		d = w
		goto h
	}
	l = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = l
	if l != 0 {
		d = l
		goto h
	}
	Fn4127(m)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	d = W
h:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = 20285524
	o = b + 8
	X = m.G0
	c = X - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if p == 20193232 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if Y&536870912 != 0 {
		goto c
	}
	Z = Fn2627(m, p, 20193232)
	a = m.M
	if Z != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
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
	if f == 20198636 {
		goto a
	}
	r = b + 12
	if f != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	Fn4147(m, 16960798, 983)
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
	Fn2144(m, u)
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
	if aj != 20198636 {
		goto d
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	P = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, _consts[97])) = Q
	if Q != 0 {
		goto d
	}
	Fn2144(m, 20198636)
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
	Fn2144(m, v)
	a = m.M
	goto a
c:
	aa = *(*int32)(unsafe.Add(a, _consts[134]))
	if aa != 20225472 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, _consts[135]))
	if x != -1 {
		G = x
		goto k
	}
p:
	y = Fn2165(m, n)
	a = m.M
	if y != -1 {
		G = y
		goto k
	}
	e = Fn4125(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if ab == z {
		goto q
	}
	Fn4105(m, e)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	q = -1
	goto i
k:
	af = Fn1781(m, d, n, G, c+12)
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
	if A != 20193232 {
		goto s
	}
	C = 17036955
	D = z
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	ae = Fn4103(m, D, C, c)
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
	Fn2144(m, e)
	a = m.M
	goto e
s:
	ac = Fn2627(m, A, 20193232)
	a = m.M
	if ac != 0 {
		goto u
	}
	B = 17036996
v:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	C = B
	D = ad
	goto t
u:
	B = 17036955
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
	if K == 20228184 {
		goto g
	}
	ag = Fn2627(m, K, 20228184)
	a = m.M
	if ag != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if L == 20228640 {
		goto g
	}
	if L != 20228852 {
		ah = 0
		*(*int32)(unsafe.Add(a, uint32(r))) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, ai, 16906034)
		a = m.M
		t = -1
		goto j
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if j == 20198636 {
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
func Fn6985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, w, i, j, x, y, z, k, A, Y, B, l, n, o, C, p int32
	var q, D, E, F, r, G, Z, H, s, t, g, b, d, I, J, u int32
	var aa, e, K, ab, L, N, O, ac, P, ad, ae, af, ag, ah, f, Q int32
	var R, S, T, v, U, V, W, X, c int32
	_ = ah
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 20474960 {
		goto k
	}
	w = 20474960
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
		return 20199428
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 20474960 {
		goto e
	}
	C = 20474960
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
	return 20199428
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
	b = Fn6983(m, l0)
	a = m.M
	if b == g {
		c = g
		goto a
	}
	d = Fn6983(m, l1)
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
	Fn2144(m, W)
	a = m.M
	c = X
	goto a
u:
	aa = m.G0
	e = aa - 16
	m.G0 = e
	K = Fn524(m, b, d, 12)
	a = m.M
	if K != 20199428 {
		f = K
		goto y
	}
	ab = 0
	L = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = N
	if N != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	O = 4
	ac = *(*int32)(unsafe.Add(a, uint32(d+O)))
	P = 12
	ad = *(*int32)(unsafe.Add(a, uint32(ac+P)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+O)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+P)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 17051453
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = Fn4103(m, ag, 17045799, e)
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
	Fn2144(m, b)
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
	Fn2144(m, d)
	a = m.M
j:
	if f == 0 {
		c = g
		goto a
	}
	v = Fn6980(m, f, 20474960)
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
func Fn7049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4244(m, l1, l2, g, l3, 20477012, l, l, g, g, b+44)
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
	if h != 20198636 {
		goto f
	}
	p = 16920033
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17042684
	*(*int32)(unsafe.Add(a, uint32(e))) = 16920824
	B = Fn4103(m, y, 16847981, e)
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
	r = 16897930
	j = 0
	F = m.G0
	c = F - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	i = Fn4648(m, r, j)
	a = m.M
	if i < j {
		d = j
		goto b
	}
	if i != 0 {
		goto h
	}
	d = 20198636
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
	k = Fn7017(m, l0, h, d, 20198636)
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
	Fn2144(m, d)
	a = m.M
	f = k
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if i == 1 {
		H = Fn4649(m, c+8, c+4)
		a = m.M
		d = H
		goto b
	}
	I = Fn4650(m, c+8, c+4, 0, i)
	a = m.M
	d = I
	goto b
}
func Fn7082(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[93]))
	c = Fn3052(m, 17021412)
	a = m.M
	if c != 0 {
		i = 0
		K = *(*int32)(unsafe.Add(a, _consts[19]))
		if l != 0 {
			n = l
		} else {
			n = K
		}
		o = 0
		f = Fn3416(m, c, n, 1, o, o)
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
					Fn2144(m, f)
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
				Fn2144(m, c)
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
		L = Fn4867(m, l1, b+40, b+36, 1000000, 2)
		a = m.M
		if L != -1 {
			u = *(*int32)(unsafe.Add(a, uint32(b)+36))
			v = 0
			X = *(*int64)(unsafe.Add(a, uint32(b)+40))
			N = m.G0
			h = N - 16
			m.G0 = h
			*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
			O = Fn12520(m, h+8, b+48)
			a = m.M
			if O != 0 {
				w = v
			} else {
				P = *(*int32)(unsafe.Add(a, _consts[91]))
				if P != 0 {
				} else {
					*(*int32)(unsafe.Add(a, _consts[91])) = 28
				}
				Q = *(*int32)(unsafe.Add(a, _consts[116]))
				R = Fn4141(m, Q)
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
				if l0 != 20477916 {
					*(*int32)(unsafe.Add(a, uint32(b+28))) = 20198636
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
					d = Fn4651(m, 16984605, b)
					a = m.M
					if d != 0 {
						W = Fn861(m, l0, d, 0)
						a = m.M
						F = *(*int32)(unsafe.Add(a, uint32(d)))
						if 1073741823 < F {
						} else {
							G = F + -1
							*(*int32)(unsafe.Add(a, uint32(d))) = G
							if G != 0 {
							} else {
								Fn2144(m, d)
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
					U = Fn6954(m, A, z, D, C, B, j, u, 20198636, 0, 20477916)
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
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn4244(m, k, d, l2, e, 20479060, 1, 2, e, e, j+8)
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
	if n == 20474960 {
		E = w
		goto d
	}
	x = 20474960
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
	N = *(*int32)(unsafe.Add(a, _consts[136]))
	O = m.G0
	b = O - 16
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if t != 20198636 {
		goto l
	}
	D = 16920033
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17042591
	*(*int32)(unsafe.Add(a, uint32(b))) = 16918970
	S = Fn4103(m, P, 16847981, b)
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
	if h != 20198636 {
		goto n
	}
	G = 16920033
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17048390
	*(*int32)(unsafe.Add(a, uint32(c))) = 16918970
	Z = Fn4103(m, W, 16847981, c)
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
	aa = Fn7058(m, E, H)
	a = m.M
	i = aa
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	G = Y
	goto o
}
func Fn7146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn4245(m, 16934086, l2, 1, 2)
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
	if i != 20198636 {
		goto h
	}
	w = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934086
	V = Fn4103(m, S, 16847981, e)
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
	if j == 20198636 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3114(m, j, d+12)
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
	Fn4116(m, ae, 16867040)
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
	K = Fn3092(m, i, 0, u)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16890631
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn4648(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 20198636
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 20198636 {
		goto o
	}
	J = 16920033
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934086
	aj = Fn4103(m, ag, 16847981, f)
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
		an = Fn4649(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn4650(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn4245(m, 16934099, l2, 1, 2)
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
	if i != 20198636 {
		goto h
	}
	w = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934099
	V = Fn4103(m, S, 16847981, e)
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
	if j == 20198636 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3114(m, j, d+12)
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
	Fn4116(m, ae, 16867040)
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
	K = Fn3122(m, i, u)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16890631
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn4648(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 20198636
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 20198636 {
		goto o
	}
	J = 16920033
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934099
	aj = Fn4103(m, ag, 16847981, f)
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
		an = Fn4649(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn4650(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = Fn4245(m, 16933996, l2, 1, 2)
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
	if i != 20198636 {
		goto h
	}
	v = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16933996
	T = Fn4103(m, Q, 16847981, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	if l2 < 2 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20198636 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(j+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&16 == 0 {
		goto j
	}
	b = Fn3114(m, j, d+12)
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
	Fn4116(m, ac, 16867040)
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
	I = Fn3134(m, i)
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
	if j != 20198636 {
		goto o
	}
	H = 16920033
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16933996
	ah = Fn4103(m, ae, 16847981, f)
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
	J = 16890631
	u = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	p = Fn4648(m, J, u)
	a = m.M
	if p < u {
		q = u
		goto e
	}
	if p != 0 {
		goto s
	}
	q = 20198636
e:
	m.G0 = c + 16
	h = q
	goto a
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	if p == 1 {
		al = Fn4649(m, c+8, c+4)
		a = m.M
		q = al
		goto e
	}
	am = Fn4650(m, c+8, c+4, 0, p)
	a = m.M
	q = am
	goto e
}
func Fn7166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = Fn4245(m, 16933992, l2, 1, 2)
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
	if i != 20198636 {
		goto h
	}
	v = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16933992
	T = Fn4103(m, Q, 16847981, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	if l2 < 2 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20198636 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(j+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&16 == 0 {
		goto j
	}
	b = Fn3114(m, j, d+12)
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
	Fn4116(m, ac, 16867040)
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
	I = Fn3137(m, i)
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
	if j != 20198636 {
		goto o
	}
	H = 16920033
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16933992
	ah = Fn4103(m, ae, 16847981, f)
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
	J = 16890631
	u = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	p = Fn4648(m, J, u)
	a = m.M
	if p < u {
		q = u
		goto e
	}
	if p != 0 {
		goto s
	}
	q = 20198636
e:
	m.G0 = c + 16
	h = q
	goto a
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	if p == 1 {
		al = Fn4649(m, c+8, c+4)
		a = m.M
		q = al
		goto e
	}
	am = Fn4650(m, c+8, c+4, 0, p)
	a = m.M
	q = am
	goto e
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = Fn4245(m, 16934140, l2, 1, 2)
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
	if d != 20198636 {
		goto i
	}
	y = 16920033
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934140
	Y = Fn4103(m, V, 16847981, f)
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
	if j == 20198636 {
		v = 0
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&16 == 0 {
		goto k
	}
	b = Fn3114(m, j, e+12)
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
	Fn4116(m, ah, 16867040)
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
	ap = Fn4136(m)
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
	P = 16890631
	x = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	q = Fn4648(m, P, x)
	a = m.M
	if q < x {
		r = x
		goto e
	}
	if q != 0 {
		goto p
	}
	r = 20198636
e:
	m.G0 = c + 16
	i = r
	goto a
k:
	ai = m.G0
	g = ai - 16
	m.G0 = g
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 20198636 {
		goto q
	}
	L = 16920033
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(g))) = 16934140
	am = Fn4103(m, aj, 16847981, g)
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
	as = Fn740(m, O, ar)
	a = m.M
	p = as
	goto g
u:
	at = Fn3099(m, d, v, 256)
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
		ax = Fn4649(m, c+8, c+4)
		a = m.M
		r = ax
		goto e
	}
	ay = Fn4650(m, c+8, c+4, 0, q)
	a = m.M
	r = ay
	goto e
}
func Fn7170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Q = Fn4245(m, 16933979, l2, 1, 2)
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
	if d != 20198636 {
		goto i
	}
	x = 16920033
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(f))) = 16933979
	X = Fn4103(m, U, 16847981, f)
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
	if j == 20198636 {
		v = 0
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&16 == 0 {
		goto k
	}
	b = Fn3114(m, j, e+12)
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
	Fn4116(m, ag, 16867040)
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
	ao = Fn4136(m)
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
	O = 16890631
	w = 0
	au = m.G0
	c = au - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	q = Fn4648(m, O, w)
	a = m.M
	if q < w {
		r = w
		goto e
	}
	if q != 0 {
		goto p
	}
	r = 20198636
e:
	m.G0 = c + 16
	i = r
	goto a
k:
	ah = m.G0
	g = ah - 16
	m.G0 = g
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 20198636 {
		goto q
	}
	K = 16920033
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(g))) = 16933979
	al = Fn4103(m, ai, 16847981, g)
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
	ar = Fn740(m, N, aq)
	a = m.M
	p = ar
	goto g
u:
	as = Fn3099(m, d, v, 128)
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
		aw = Fn4649(m, c+8, c+4)
		a = m.M
		r = aw
		goto e
	}
	ax = Fn4650(m, c+8, c+4, 0, q)
	a = m.M
	r = ax
	goto e
}
func Fn7182(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = Fn4245(m, 16865123, q, r, r)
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
	if O == 20190240 {
		goto k
	}
	Fn4147(m, 16961155, 2949)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16865123
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = Fn4103(m, R, 16806929, c)
	a = m.M
	d = Q
	goto b
e:
	U = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	b = Fn507(m, U)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, b)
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
		Fn4116(m, X, 16951298)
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
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ab, 16803312)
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
func Fn7348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = Fn4245(m, 17002051, l2, o, 1)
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
	if p == 20198636 {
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
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	w = Fn505(m, p, I)
	a = m.M
	if w != -1 {
		goto i
	}
	J = Fn4117(m)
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
	Fn4116(m, Q, 17015398)
	a = m.M
	e = P
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = Fn4103(m, N, 17044222, j)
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
	Fn4116(m, V, 16907759)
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
	e = 20268832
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
		f = W*24 + 20268852
		goto b
	}
s:
	if b == 0 {
		f = 20268832
		goto b
	}
	if !(uint32(b) < 2147483631) {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, Y, 16928966)
		a = m.M
		f = X
		goto b
	}
	d = Fn2372(m, b+17)
	a = m.M
	if d == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	B = *(*int32)(unsafe.Add(a, _consts[137]))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = B + 1
u:
	Fn2197(m, d)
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
	C = Fn4137(m)
	a = m.M
	if C != 0 {
		i = C
		goto v
	}
	t = 0
	goto e
}
func Fn7352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = Fn4245(m, 16956163, l2, o, 1)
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
	if p == 20198636 {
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
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	w = Fn505(m, p, I)
	a = m.M
	if w != -1 {
		goto i
	}
	J = Fn4117(m)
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
	Fn4116(m, Q, 17015398)
	a = m.M
	e = P
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = Fn4103(m, N, 17044222, j)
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
	Fn4116(m, V, 16907759)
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
	e = 20268832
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
		f = W*24 + 20268852
		goto b
	}
s:
	if b == 0 {
		f = 20268832
		goto b
	}
	if !(uint32(b) < 2147483631) {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, Y, 16928966)
		a = m.M
		f = X
		goto b
	}
	d = Fn2372(m, b+17)
	a = m.M
	if d == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	B = *(*int32)(unsafe.Add(a, _consts[137]))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = B + 1
u:
	Fn2197(m, d)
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
	C = Fn4137(m)
	a = m.M
	if C != 0 {
		i = C
		goto v
	}
	t = 0
	goto e
}
func Fn7602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, Z, f, aa, n, ab, w, x, o, y, z, ac, p, ad, A, ae int32
	var af, ag, ah, q, ai, B, C, aj, ak, al, g, D, am, an, ao, ap int32
	var aq, h, E, F, ar, as, d, r, at, b, G, H, I, i, j, k int32
	var au, av, J, K, L, s, N, O, c, aw, ax, ay, az, P, Q, R int32
	var S, t, T, aA, U, aB, l, u, V, W, X, Y, e int32
	_, _ = ah, aq
	v = 20489836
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
	ah = Fn4103(m, ag, 16923199, f)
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
	ar = Fn4245(m, 16915485, E, F, F)
	a = m.M
	if ar == 0 {
		goto a
	}
o:
	as = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	d = Fn571(m, as)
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
	if am == 20190240 {
		goto q
	}
	Fn4147(m, 16961155, 2949)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 16915485
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = Fn4103(m, ap, 16806929, g)
	a = m.M
	h = ao
	goto e
j:
	Fn2144(m, Y)
	a = m.M
	goto a
p:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = I
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	i = 20198636
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	if k == I {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))) = av + -1
	Fn2197(m, k)
	a = m.M
	c = k
s:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	aw = *(*int32)(unsafe.Add(a, _consts[140]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+85))))
	if ax&64 != 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, _consts[140]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+85))))
	if az&64 == 0 {
		l = c
		goto c
	}
t:
	P = *(*int32)(unsafe.Add(a, _consts[11]))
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
	J = Fn4222(m, 20216096, 2)
	a = m.M
	if J != 0 {
		c = J
		goto s
	}
	K = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, _consts[97])) = L
	if L != 0 {
		goto k
	}
	Fn2144(m, i)
	a = m.M
k:
	s = 0
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1073741823 < N {
		l = s
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, _consts[97])) = O
	if O != 0 {
		l = s
		goto c
	}
	Fn2144(m, i)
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
func Fn7642(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7653(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if f == 20198636 {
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
	if ax != 20154224 {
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
	Fn515(m, c+8)
	a = m.M
	n = x
	goto a
l:
	y = 0
	ap = Fn516(m, f, q, y)
	a = m.M
	if ap == y {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = Fn4103(m, as, 17044730, r)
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
	Fn4116(m, av, 16986343)
	a = m.M
	Fn515(m, q)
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
	Fn4116(m, aH, 16907759)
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
	az = Fn3182(m, b)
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
	aB = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn4116(m, aB, 16929449)
	a = m.M
	k = aA
	goto c
z:
	T = 20275416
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
	Y = X*24 + 20302276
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
	aF = Fn3056(m, ad, ae+ad*d, o)
	a = m.M
	v = aF
	goto e
B:
	aC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	U = aC
	goto C
D:
	j = Fn3042(m, o, 127)
	a = m.M
	if j != 0 {
		goto H
	}
	k = 0
	goto c
E:
	Y = X<<5 + 20301252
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
		l = aI*24 + 20268852
		goto b
	}
M:
	if e == 0 {
		l = 20268832
		goto b
	}
	if !(uint32(e) < 2147483631) {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, aK, 16928966)
		a = m.M
		l = aJ
		goto b
	}
	h = Fn2372(m, e+17)
	a = m.M
	if h == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	af = *(*int32)(unsafe.Add(a, _consts[137]))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = af + 1
O:
	Fn2197(m, h)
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
	ag = Fn4137(m)
	a = m.M
	if ag != 0 {
		p = ag
		goto P
	}
	A = 0
	goto g
}
func Fn7743(m *base.Module, l0 int32, l1 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[141]))
	if ac != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 1
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if ad != 0 {
		goto j
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(ae)
j:
	r = 20244208
	af = Fn12477(m, r)
	a = m.M
	ag = Fn12478(m, r, 20130272)
	a = m.M
	if ag != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = r
c:
	ah = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ah
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	m.G0 = k + 16
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = ai + 24
	s = 20243960
k:
	aj = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if t != 0 {
		goto l
	}
	A = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(A)
	if t == 0 {
		goto n
	}
	ak = Fn4595(m, s, -1, 0)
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
	n = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	as = base.B2i32(n == 1)
	if n == 1 {
		goto r
	}
	G = n
s:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(G)
	if n == 1 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if H&1 == 0 {
		goto e
	}
	j = H
t:
	if j&2 == 0 {
		goto u
	}
	Fn4674(m, s, 1904, s)
	a = m.M
d:
	if b != 0 {
		goto v
	}
	return 20198636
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
		an = Fn4595(m, c, -1, 1)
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
	Fn4674(m, c, 1904, c)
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
	Fn4734(m, 16895877, 16953874)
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
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto e
u:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	at = base.B2i32(g == j&255)
	if g == j&255 {
		goto I
	}
	I = g
J:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(I)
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
	Fn4610(m, d)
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
	Fn4611(m, d)
	a = m.M
P:
	if 2 < uint32(av) {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, _consts[144]))
	Fn4116(m, aw, 16948596)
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
	x = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if x != 0 {
		goto S
	}
	V = 1
T:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(V)
	if x == 0 {
		goto U
	}
	aH = Fn4595(m, 20243960, -1, 0)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	aJ = base.B2i32(q == 1)
	if q == 1 {
		goto W
	}
	aa = q
X:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(aa)
	if q == 1 {
		goto Y
	}
	Fn4611(m, 20243960)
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
	aN = Fn5113(m, aM)
	a = m.M
	if aN == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, _consts[47]))
	aP = Fn12646(m, 17055761, 39, 1, aO)
	a = m.M
h:
	Fn2361(m, b)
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
	ax = Fn4600(m, L)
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
	Fn4610(m, d)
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
	Fn4611(m, d)
	a = m.M
ae:
	aT = Fn5114(m)
	a = m.M
	if aS != aT {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, _consts[144]))
	Fn4116(m, az, 16955777)
	a = m.M
	h = -1
	goto a
b:
	aC = Fn4603(m, L, -1, 1)
	a = m.M
	if aC != 0 {
		goto ag
	}
	aD = Fn4279(m)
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
	aA = Fn4710(m)
	a = m.M
	if aA == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn4116(m, aB, 16876697)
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
	aF = Fn4604(m, Q, 4154, b)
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
func Fn7832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, L, N, p, f, g, O, P, q, d, r, s, t, u, j, v int32
	var Q, w, R, c, x, S, T, U, V, y, k, z, A, W, B, X int32
	var C, D, b, l, Y, Z, E, aa, F, n, ab, ac, o, h, G, H int32
	var I, J, K, i int32
	e = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+104)))
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == p {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = P + -1
	Fn2197(m, g)
	a = m.M
	d = g
i:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	r = *(*int32)(unsafe.Add(a, _consts[11]))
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
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	y = V + -1
	k = U + y*28
	z = k + 91548
	if 10 < uint32(y) {
		goto k
	}
	A = k + 97240
l:
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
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
	Fn2144(m, b)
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
	Fn2144(m, c)
	a = m.M
	return 0
u:
	c = p
	goto j
h:
	q = Fn4220(m, 20187664)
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
	Fn4147(m, 16960581, 569)
	a = m.M
	o = -1
	goto f
s:
	ac = Fn1566(m, c, b)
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
	Fn2144(m, b)
	a = m.M
	goto b
}
func Fn8246(m *base.Module, l0 int32) {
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
					K = *(*int32)(unsafe.Add(a, _consts[47]))
					L = Fn12634(m, K, 17058643, b)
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
			U = *(*int32)(unsafe.Add(a, _consts[47]))
			V = Fn12634(m, U, 17058643, c)
			a = m.M
			m.G0 = c + B
		}
		W = *(*int32)(unsafe.Add(a, uint32(w+20)))
		m.T0[W].(func(*base.Module, int32))(m, z)
		a = m.M
	}
	return
}
func Fn8344(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(b+36))) = 16990337
		*(*int32)(unsafe.Add(a, uint32(b+32))) = v
		*(*int32)(unsafe.Add(a, uint32(b+20))) = 17063712
		if t != 0 {
			h = 17051453
		} else {
			h = 17051450
		}
		*(*int32)(unsafe.Add(a, uint32(b+28))) = h
		i = g + -1
		j = base.B2i32(f == 1) & base.B2i32(10 < i)
		if j != 0 {
			k = 17052474
		} else {
			k = 17063712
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
		w = *(*int32)(unsafe.Add(a, _consts[47]))
		x = m.G0
		o = 16
		d = x - o
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		y = Fn12717(m, w, 17058760, b)
		a = m.M
		m.G0 = d + o
	}
	p = c + 620
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z + -1
	m.G0 = b + 48
	return
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4523
	return 49
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4523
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 45
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
	goto a
}
func Fn8482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[146]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	af = *(*int32)(unsafe.Add(a, uint32(ae<<5|int32(uint32(z)>>3)&28)+uint32(_consts[147])))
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[148]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	at = *(*int32)(unsafe.Add(a, uint32(as<<5|int32(uint32(R)>>3)&28)+uint32(_consts[147])))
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
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[146]))))
	aa = 3
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<5|int32(uint32(z)>>(uint(aa)%32))&28)+uint32(_consts[147])))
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[148]))))
	R = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g+R))))
	av = *(*int32)(unsafe.Add(a, uint32(au<<5|int32(uint32(S)>>3)&28)+uint32(_consts[147])))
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
func Fn8606(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, c, l, R, S, T, U, g, n, s, V, t, u, v, w, x int32
	var y, W, o, p, z, A, B, X, C, Y, Z, aa, D, h, ab, ac int32
	var ad, ae, d, E, F, af, ag, ah, ai, i, G, aj, H, b, ak, I int32
	var e, j, J, al, q, K, am, an, L, k, N, O, ao, f, ap, aq int32
	var P, ar, as, at, r int32
	var au, av, aw, ax int64
	_, _ = V, ar
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[149]))
	if l <= -1 {
		goto e
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = l + 1
	S = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if S == R {
		goto f
	}
	T = 0
	U = m.G0
	g = U - 16
	m.G0 = g
	n = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if n == 1 {
		goto g
	}
	s = n
h:
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(s)
	if n != 1 {
		goto b
	}
	V = 0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(t)
	if t == u {
		goto i
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[152]))
	if w == v {
		goto j
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[153]))
	W = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[154])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[152])) = x
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(x)
	o = v
k:
	p = *(*int32)(unsafe.Add(a, uint32(y+o)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	if A != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	B = o + 4
	if w<<2 != B {
		o = B
		goto k
	}
	if W == 0 {
		goto b
	}
	Fn12725(m, y)
	a = m.M
b:
	m.G0 = g + 16
f:
	C = 0
	Y = Fn8891(m, l0, 4609)
	a = m.M
	if Y == C {
		P = C
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aa + 88
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	if h == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[155]))
	if ac == 2 {
		goto n
	}
	ad = 0
	ae = m.G0
	d = ae - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = ad
	F = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	af = *(*int32)(unsafe.Add(a, _consts[155]))
	if af != 2 {
		goto o
	}
	Fn4273(m, F)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = E
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if ah == ag {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = d + 16
n:
	ai = *(*int32)(unsafe.Add(a, _consts[156]))
	if ab == ai {
		goto p
	}
	i = c + 8
	G = 0
	aj = m.G0
	H = 48
	b = aj - H
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(G)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ak)
	Fn11411(m, b+36, b+47)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = ax
	m.G0 = b + H
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if al != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K != 0 {
		goto s
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	L = an + 88
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	if k == am {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
a:
	P = -1
l:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = as + -1
	m.G0 = c + 48
	return P
p:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G0
	r = at - 16
	m.G0 = r
	if l != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, r+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = T
	goto h
j:
	X = 0
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(X)
	goto b
i:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	I = 8
	e = c + I
	j = Fn12722(m, I)
	a = m.M
	if j != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11406(m, d+4)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(J)
	goto q
s:
	ap = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Fn8567(m, K, ap, aq)
	a = m.M
	goto a
r:
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16780778, f+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, c, i, v, b, w, d, I, j, x, y, z, J, k, f, l int32
	var n, A, K, B, e, L, o, C, D, E, N, p, g, q, O, P int32
	var h, r, F, s, t, u int32
	var G int64
	H = m.G0
	c = H - 16
	m.G0 = c
	i = 1
	v = 4
	G = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) == 0 {
		goto i
	}
	s = 0
	t = i
	u = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(G)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		s = 0
		t = i
		u = v
		goto e
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = 4
	if uint32(w) < uint32(l4) {
		goto l
	}
	d = w
m:
	if d != 16 {
		goto n
	}
	I = Fn12723(m, b)
	a = m.M
	k = I
o:
	if k != 0 {
		goto p
	}
	l = 48
f:
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	A = l5 * l1
	if A == 0 {
		goto q
	}
	base.MemoryCopy(m, n, l2, A)
q:
	Fn12726(m, l2)
	a = m.M
	r = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	F = 0
r:
	s = b
	t = F
	u = 8
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	F = i
	goto r
d:
	if h != 0 {
		r = h
		goto g
	}
	goto a
j:
	if b != 0 {
		goto s
	}
	r = l4
	goto g
k:
	K = Fn12728(m, l2, b)
	a = m.M
	h = K
	goto d
l:
	d = l4
	goto m
b:
	l = f
	goto f
n:
	j = 28
	if d&3 != 0 {
		f = j
		goto b
	}
	x = int32(uint32(d) >> 2)
	if x == 0 {
		f = j
		goto b
	}
	if 1 < uint32(base.I32_popcnt(x)) {
		f = j
		goto b
	}
	if !(uint32(b) <= uint32(-64-d)) {
		l = 48
		goto f
	}
	y = 16
	if uint32(y) < uint32(d) {
		goto t
	}
	z = y
u:
	J = Fn12731(m, z, b)
	a = m.M
	k = J
	goto o
t:
	z = d
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	f = 0
	goto b
s:
	if uint32(l4) <= uint32(b) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = 4
	if uint32(B) < uint32(l4) {
		goto w
	}
	e = B
x:
	if e != 16 {
		goto y
	}
	L = Fn12723(m, b)
	a = m.M
	p = L
z:
	if p != 0 {
		goto A
	}
	q = 48
h:
	if q != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = O
	goto d
v:
	P = Fn12723(m, b)
	a = m.M
	h = P
	goto d
w:
	e = l4
	goto x
c:
	q = g
	goto h
y:
	o = 28
	if e&3 != 0 {
		g = o
		goto c
	}
	C = int32(uint32(e) >> 2)
	if C == 0 {
		g = o
		goto c
	}
	if 1 < uint32(base.I32_popcnt(C)) {
		g = o
		goto c
	}
	if !(uint32(b) <= uint32(-64-e)) {
		q = 48
		goto h
	}
	D = 16
	if uint32(D) < uint32(e) {
		goto B
	}
	E = D
C:
	N = Fn12731(m, E, b)
	a = m.M
	p = N
	goto z
B:
	E = e
	goto C
A:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	g = 0
	goto c
}
func Fn8644(m *base.Module) int32 {
	a := m.M
	var p, b, g, c, q, f, h, i, j, k, l, n, r, d int32
	var e, s, t, u, v, w, x, y, z, o int64
	_ = q
	p = m.G0
	b = p - 80
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	g = m.Wasi_snapshot_preview1.Random_get(m, b+8, int32(64))
	a = m.M
	if g != 0 {
		j = 0
		k = j - g
		if k < j {
			l = k
		} else {
			l = 65538
		}
		if g < 65536 {
			n = l
		} else {
			n = 65538
		}
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
		r = m.G0
		d = r - 32
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25
		*(*int32)(unsafe.Add(a, uint32(d))) = 19759664
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19759648
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 76
		o = 32
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(o)%64) | base.I64_extend_i32_u(d+8)
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(o)%64) | base.I64_extend_i32_u(d)
		Fn8594(m, 16780435, d+16, 19759692)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = Fn12723(m, 64)
		a = m.M
		if c == 0 {
			Fn11121(m, 64, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			s = *(*int64)(unsafe.Add(a, uint32(b)+64))
			*(*int64)(unsafe.Add(a, uint32(c)+56)) = s
			t = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
			u = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
			v = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
			w = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
			x = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
			y = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
			z = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(c))) = z
			q = 0
			f = *(*int32)(unsafe.Add(a, _consts[157]))
			if f != 0 {
				h = f
			} else {
				h = c
			}
			*(*int32)(unsafe.Add(a, _consts[157])) = h
			if f != 0 {
				Fn12726(m, c)
				a = m.M
				i = f
			} else {
				i = c
			}
			m.G0 = b + 80
			return i
		}
	}
}
func Fn8708(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, u, v, j, w, e, x, y, z, c, k, l, A, n, B int32
	var o, C, p, D, q, E, F, r, h, i, g, f, G, d int32
	var H, I, J, K, L, N, O, P, Q, R, s int64
	t = m.G0
	b = t - 96
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	f = 0
a:
	m.G0 = b + 96
	return f
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	G = m.G0
	d = G - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	s = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(s)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(s)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19582296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	j = *(*int32)(unsafe.Add(a, uint32(v+112)))
	if !(base.B2i32(j != 0)&base.B2i32(j != 50) <= 0) {
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19582288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19759534
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if w != 2 {
		goto e
	}
	r = 20539684
f:
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g {
		f = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g + 1
	if g == 1073741823 {
		f = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	if g != 0 {
		f = h
		goto a
	}
	Fn2144(m, i)
	a = m.M
	f = h
	goto a
e:
	e = b + 48
	x = 20539680
	y = 0
	z = m.G0
	c = z - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = y
	l = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	n = 20539684
	B = *(*int32)(unsafe.Add(a, _consts[158]))
	if B != 2 {
		goto g
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	Fn4273(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[149])) = k
	C = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if C == o {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = c + 64
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if E != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = F
	goto f
g:
	Fn9145(m, c+24, x, c)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if I == 1 {
		J = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = J
		K = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = K
		L = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = L
		N = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = N
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	D = *(*int32)(unsafe.Add(a, _consts[159]))
	if D != 0 {
		goto h
	}
	q = p
i:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	goto b
h:
	q = n
	goto i
}
func Fn8851(m *base.Module, l0 int32) int64 {
	e := m.M
	var d, k, l, f, a, c, n, b, g, o, p int32
	var h, i, j int64
	d = int32(*(*uint16)(unsafe.Add(e, uint32(l0))))
	k = base.I32_rem_u_s(d, int32(100))
	if k == 0 {
		l = base.I32_rem_u_s(d, int32(400))
		f = l
	} else {
		f = d & 3
	}
	a = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+3)))
	c = base.B2i32(f == 0)
	n = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+2)))
	switch n + -1 {
	case 0:
		b = a
	case 1:
		b = a + 31
	case 2:
		b = c + a + 59
	case 3:
		b = c + a + 90
	case 4:
		b = c + a + 120
	case 5:
		b = c + a + 151
	case 6:
		b = c + a + 181
	case 7:
		b = c + a + 212
	case 8:
		b = c + a + 243
	case 9:
		b = c + a + 273
	case 10:
		b = c + a + 304
	default:
		b = c + a + 334
	}
	h = base.I64_extend_i32_u(d)
	if d != 0 {
		i = h + -1
		g = base.I32_wrap_i64(i) & 65535
		o = base.I32_div_u_s(g, int32(100))
		p = base.I32_div_u_s(g, int32(400))
		j = int64(uint64(i)>>2) - base.I64_extend_i32_u(o) + base.I64_extend_i32_u(p) + 1
	} else {
		j = 0
	}
	return (h*365+base.I64_extend_i32_u(b+-1)&65535+j)*86400 + -62167219200
}
func Fn8955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, c, l, j, C, D, E, n, o, F, k, G, H, p, f, I int32
	var J, K, L, d, q, r, N, O, P, Q, g, s, R, t, b, S int32
	var u, e, h, v, i, w, x, y, z int32
	var T, U, V, W, X, Y, Z, aa, A int64
	B = m.G0
	c = B - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if C&32 != 0 {
		goto f
	}
	if j == 20193232 {
		goto g
	}
	D = Fn2627(m, j, 20193232)
	a = m.M
	if D == 0 {
		goto h
	}
g:
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, E, 16792923)
	a = m.M
	k = -1
a:
	if -1 < k {
		A = 0
		goto i
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	p = H + 88
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if f == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, _consts[155]))
	if J == 2 {
		goto k
	}
	K = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = K
	r = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	N = *(*int32)(unsafe.Add(a, _consts[155]))
	if N != 2 {
		goto l
	}
	Fn4273(m, r)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = q
	P = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if P == O {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
k:
	Q = *(*int32)(unsafe.Add(a, _consts[156]))
	if I == Q {
		goto m
	}
	g = c + 8
	s = 0
	R = m.G0
	t = 48
	b = R - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(s)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(S)
	Fn11411(m, b+36, b+47)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = W
	m.G0 = b + t
n:
	i = c + 8
	X = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	A = 1
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, l3)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, l2)
	a = m.M
d:
	m.G0 = c + 48
	return
m:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 1
o:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o + 1
p:
	F = Fn1792(m, l1, l2, l3)
	a = m.M
	k = F
	goto a
h:
	Fn4147(m, 16960634, 2799)
	a = m.M
	k = -1
	goto a
j:
	u = 8
	e = c + u
	h = Fn12722(m, u)
	a = m.M
	if h != 0 {
		goto q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11406(m, d+4)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(v)
	goto n
}
func Fn8960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, c, v, l, w, x, n, h, y, z, A, B, d, o, p, C int32
	var D, E, F, i, q, G, r, b, H, s, e, j, t, k, I, J int32
	var f, g, K, L int32
	var N, O, P, Q, R, S, T, U int64
	u = m.G0
	c = u - 48
	m.G0 = c
	if l3&255 == 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn586(m, v, l2, l1)
	a = m.M
	if -1 < l {
		goto d
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	n = x + 88
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	if h == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = *(*int32)(unsafe.Add(a, _consts[155]))
	if z == 2 {
		goto f
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = A
	p = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	C = *(*int32)(unsafe.Add(a, _consts[155]))
	if C != 2 {
		goto g
	}
	Fn4273(m, p)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = o
	E = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if E == D {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
f:
	F = *(*int32)(unsafe.Add(a, _consts[156]))
	if y == F {
		goto h
	}
	i = c + 8
	q = 0
	G = m.G0
	r = 48
	b = G - r
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn11411(m, b+36, b+47)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = Q
	m.G0 = b + r
i:
	k = c + 8
	R = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
a:
	m.G0 = c + 48
	return
h:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < 1073741824 {
		goto j
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(f == l1))
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(l == 1))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	goto a
e:
	s = 8
	e = c + s
	j = Fn12722(m, s)
	a = m.M
	if j != 0 {
		goto k
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, d+4)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
	goto i
j:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(f == l1))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
	if g == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
}
func Fn8969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, j, s, t, u, k, v, w, e, l, f, n, g, o, p int32
	var q, x, c, y, z, d, A, h, i int32
	r = m.G0
	b = r - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		goto c
	}
	h = l1
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 16
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s != t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == -1 {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	v = Fn1785(m, j, l1+4, b+8, b+12, k)
	a = m.M
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = w + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		h = f
		i = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	h = f
	i = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	z = m.G0
	d = z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19590479
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590536
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	h = l1
	i = q
	goto a
}
func Fn8992(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, k, l, x, y, z, n, f, A, B, C, D, d, o, p int32
	var E, F, G, H, I, q, g, r, J, s, b, K, e, h, t, i int32
	var j, u, v int32
	var L, N, O, P, Q, R, S, T int64
	w = m.G0
	c = w - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	x = Fn2158(m, l1, l2, c+12)
	a = m.M
	switch x {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	n = z + 88
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if f == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, _consts[155]))
	if B == 2 {
		goto i
	}
	C = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = C
	p = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 63
	E = *(*int32)(unsafe.Add(a, _consts[155]))
	if E != 2 {
		goto j
	}
	Fn4273(m, p)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = o
	G = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if G == F {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
i:
	H = *(*int32)(unsafe.Add(a, _consts[156]))
	if A != H {
		goto k
	}
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, l2)
	a = m.M
c:
	m.G0 = c + 64
	return
d:
	i = c + 24
	Q = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	j = 1
	goto a
h:
	e = c + 24
	h = Fn12722(m, 8)
	a = m.M
	if h != 0 {
		goto l
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = c + 24
	r = 0
	J = m.G0
	s = 48
	b = J - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(K)
	Fn11411(m, b+36, b+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	m.G0 = b + s
	goto d
f:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	j = q
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	j = l
	goto a
j:
	Fn11406(m, d+4)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
	goto d
}
func Fn9410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, d, n, c, k, D, E, F, o, p, G, l, H, I, q, g int32
	var J, K, L, N, e, r, s, O, P, Q, R, h, t, S, u, b int32
	var T, v, f, i, w, j, x, y, z, A int32
	var U, V, W, X, Y, Z, aa, ab, B int64
	C = m.G0
	d = C - 48
	m.G0 = d
	n = 0
	c = Fn3050(m, 19580707, 3, 1, n, n)
	a = m.M
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if D&32 != 0 {
		goto f
	}
	if k == 20193232 {
		goto g
	}
	E = Fn2627(m, k, 20193232)
	a = m.M
	if E == 0 {
		goto h
	}
g:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, F, 16792923)
	a = m.M
	l = -1
a:
	if -1 < l {
		B = 0
		goto i
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	q = I + 88
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if g == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, _consts[155]))
	if K == 2 {
		goto k
	}
	L = 0
	N = m.G0
	e = N - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = L
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 47
	O = *(*int32)(unsafe.Add(a, _consts[155]))
	if O != 2 {
		goto l
	}
	Fn4273(m, s)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = r
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if Q == P {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = e + 16
k:
	R = *(*int32)(unsafe.Add(a, _consts[156]))
	if J == R {
		goto m
	}
	h = d + 8
	t = 0
	S = m.G0
	u = 48
	b = S - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(T)
	Fn11411(m, b+36, b+47)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = X
	m.G0 = b + u
n:
	j = d + 8
	Y = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	B = 1
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, l2)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	m.G0 = d + 48
	return
m:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
o:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
p:
	G = Fn1792(m, l1, c, l2)
	a = m.M
	l = G
	goto a
h:
	Fn4147(m, 16960634, 2799)
	a = m.M
	l = -1
	goto a
j:
	v = 8
	f = d + v
	i = Fn12722(m, v)
	a = m.M
	if i != 0 {
		goto q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11406(m, e+4)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765396
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	goto n
}
func Fn9523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, l, f, B, n, h, o, c, C, d, D, E, F, G, p int32
	var q, H, I, i, J, j, r, e, s, t, K, L, N, O, P, Q int32
	var R, S, u, T, v, g, w, x int32
	var y, U, k, z, V, W, X, Y, Z, aa, ab, ac int64
	A = m.G0
	b = A - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = 32
	l = 12
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4630))<<(uint(y)%64) | base.I64_extend_i32_u(b+l)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(y)%64) | base.I64_extend_i32_u(b+4)
	Fn8591(m, b+52, 16777372, b+64)
	a = m.M
	f = Fn12723(m, l)
	a = m.M
	if f != 0 {
		goto e
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	U = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(n)
	o = 16
	c = b + o
	C = m.G0
	d = C - o
	m.G0 = d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
	if D != h {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = E
	G = Fn4272(m)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(p)
	if p == q {
		goto f
	}
	Fn4273(m, G)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = F
	I = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if I == H {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	i = *(*int32)(unsafe.Add(a, _consts[160]))
	if 2 < uint32(i) {
		goto h
	}
	J = Fn11390(m, i)
	a = m.M
	e = J
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + -1
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if s != 1 {
		goto j
	}
	Fn11391(m, e)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	if k == z {
		goto k
	}
g:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	K = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = t
	L = Fn4272(m)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if N == 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	Fn11404(m, b+44, d+8)
	a = m.M
l:
	Fn4273(m, L)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = K
	P = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if P == O {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Q != 1 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R != 0 {
		goto c
	}
	m.G0 = d + 16
	V = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	S = Fn10264(m, b+64)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b+40)))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(u+32))) = uint8(T)
	v = u + 28
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	if g == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
a:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 96
	return
c:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11405(m, d, d+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10203(m, d+8, 17063712, 20103702, 20103736)
	a = m.M
	goto d
h:
	j = i + -8
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	if r <= -1 {
		goto d
	}
	e = j
	goto i
}
func Fn9591(m *base.Module, l0 int32) {
	a := m.M
	var p, g, q, h, N, r, s, O, P, Q, t, R, S, i, T, U int32
	var V, W, f, j, u, X, v, w, x, y, z, A, Y, k, l, B int32
	var C, D, Z, b, E, e, F, G, aa, c, H, ab, d, ac, n, o int32
	var I, J, K, L, ad, ae int32
	_, _ = X, ad
	p = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		goto f
	}
	q = -4
	h = l0 + q
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	r = N & q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	s = g + 4
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = O&3 | r
	P = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	t = Q + 3824
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R + -1
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S & 1
f:
	i = *(*int32)(unsafe.Add(a, _consts[149]))
	if i <= -1 {
		goto g
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = i + 1
	U = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if U == T {
		goto h
	}
	V = 0
	W = m.G0
	f = W - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if j == 1 {
		goto i
	}
	u = j
j:
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(u)
	if j != 1 {
		goto a
	}
	X = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(v)
	if v == w {
		goto k
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[152]))
	if y == x {
		goto l
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[153]))
	Y = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[154])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[152])) = z
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(z)
	k = x
m:
	l = *(*int32)(unsafe.Add(a, uint32(A+k)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	D = k + 4
	if y<<2 != D {
		k = D
		goto m
	}
	if Y == 0 {
		goto a
	}
	Fn12725(m, A)
	a = m.M
a:
	m.G0 = f + 16
h:
	b = *(*int32)(unsafe.Add(a, _consts[161]))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto o
	}
	if b == 20217688 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		o = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if G != 0 {
		o = G
		goto b
	}
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765632
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = ae + -1
	return
o:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = m.G0
	n = ac - 16
	m.G0 = n
	if i != -1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, n+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = V
	goto j
l:
	Z = 0
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(Z)
	goto a
k:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if H != 0 {
		o = H
		goto b
	}
	ab = m.G0
	d = ab - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, c, i, R, S, j, v, T, k, w, U, V, l, n int32
	var W, o, x, X, p, y, z, e, Y, Z, q, g, A, B, C, aa int32
	var ab, ac, D, r, s, E, F, ad, ae, af, ag, G, ah, ai, aj, ak int32
	var h, al, am, H, t, an, f, I, ao, J, ap, K, L, N, aq, ar int32
	var as, at, au, av, d int32
	var u, aw, ax, O int64
	P = m.G0
	b = P - 64
	m.G0 = b
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q == 1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = c + 12
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if R == 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(S-j) {
		k = j
		goto f
	}
	v = 1
	Fn8631(m, c, j, 2, v, v)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = T
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = 2604
	*(*uint16)(unsafe.Add(a, uint32(w+k))) = uint16(U)
	p = k + 2
	y = w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if z == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Z
	g = p
	A = y
	B = z
h:
	if uint32(e) <= uint32(q-g) {
		D = q
		r = g
		s = A
		goto i
	}
	C = 1
	Fn8631(m, c, g, e, C, C)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = ab
	r = ac
	s = aa
i:
	if e == 0 {
		goto j
	}
	base.MemoryCopy(m, s+r, Y, e)
j:
	E = r + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	F = B + -1
	if F != 0 {
		q = D
		g = E
		A = s
		B = F
		goto h
	}
a:
	ad = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ae == 255 {
		goto k
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	af = Fn9132(m, b+24, b+44)
	a = m.M
	if af != 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	if u&255 != 3 {
		goto m
	}
	G = base.I32_wrap_i64(int64(uint64(u) >> 32))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.T0[ah].(func(*base.Module, int32))(m, G)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
b:
	m.G0 = b + 64
	return
l:
	av = m.G0
	d = av - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	O = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(O)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(O)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V != l {
		o = l
		goto n
	}
	n = 1
	Fn8631(m, c, l, n, n, n)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = W
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = 10
	*(*uint8)(unsafe.Add(a, uint32(x+o))) = uint8(X)
	p = o + 1
	y = x
	goto g
k:
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aj)
	ak = m.G0
	h = ak - 16
	m.G0 = h
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if al != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(a, uint32(am)+180))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(an)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
p:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	ao = Fn8694(m, H, t, h+12)
	a = m.M
	J = ao & 255
	if J != 39 {
		K = J
		goto q
	}
	ap = Fn8695(m, H, t)
	a = m.M
	K = ap & 255
q:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9074(m, l0, K, aq, c, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = as + 1
	m.G0 = h + 16
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at != -1 {
		goto b
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(au)
	goto b
o:
	Fn9144(m, 19581200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, E, c, h, d, F, G, q, i, H, I, J, K, e, r, s int32
	var L, N, O, P, j, t, Q, u, b, R, v, f, k, w, x, y int32
	var S, l, T, g, z, n, U, V, W, o, A, B, C, D int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	p = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	h = Fn1648(m, p)
	a = m.M
	if h == p {
		goto e
	}
	d = Fn2159(m, l1, h, 0)
	a = m.M
	if d != 0 {
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	q = G + 88
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	if i == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	if I == 2 {
		goto g
	}
	J = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = J
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 47
	L = *(*int32)(unsafe.Add(a, _consts[155]))
	if L != 2 {
		goto h
	}
	Fn4273(m, s)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = r
	O = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if O == N {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
g:
	P = *(*int32)(unsafe.Add(a, _consts[156]))
	if H == P {
		goto i
	}
	j = c + 8
	t = 0
	Q = m.G0
	u = 48
	b = Q - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(R)
	Fn11411(m, b+36, b+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aa
	m.G0 = b + u
b:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	if d != 0 {
		goto j
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	l = c + 8
	ab = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
a:
	m.G0 = c + 48
	return
i:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = 8
	f = c + v
	k = Fn12722(m, v)
	a = m.M
	if k != 0 {
		goto k
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11406(m, e+4)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	goto b
j:
	T = m.G0
	g = T - 48
	m.G0 = g
	z = Fn2163(m, d)
	a = m.M
	if -1 < z {
		goto l
	}
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, _consts[155]))
	if V == 2 {
		goto n
	}
	Fn8564(m, g+47)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, _consts[156]))
	if U == W {
		goto o
	}
	Fn8565(m, g+8, n)
	a = m.M
p:
	o = g + 8
	af = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	B = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	m.G0 = g + 48
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
o:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(z != A))
	B = A
	goto q
m:
	Fn8566(m, g+8)
	a = m.M
	goto p
}
func Fn9662(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, f, d, l, n, e, o, g, h, i, p, c int32
	var q, r, j int64
	k = m.G0
	b = k - 48
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
b:
	d = Fn12723(m, 8)
	a = m.M
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	g = 19765972
	h = d
d:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	m.G0 = b + 48
	return
e:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = m.G0
	c = p - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	j = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(j)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(j)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	l = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if l != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	e = Fn12723(m, 12)
	a = m.M
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	g = 19765380
	h = e
	goto d
}
func Fn9721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, g, E, F, G, H, e, h, o, I, p, q, r, s, t int32
	var u, J, i, j, v, w, x, K, L, N, y, O, P, k, z, Q int32
	var R, S, A, f, B, C, T, U, V, d, W, l, X, Y, Z, n int32
	var aa, c, ab int32
	_, _ = I, X
	D = m.G0
	b = D - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[149]))
	if g <= -1 {
		goto e
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = g + 1
	F = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if F == E {
		goto f
	}
	G = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if h == 1 {
		goto g
	}
	o = h
h:
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(o)
	if h != 1 {
		goto a
	}
	I = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(p)
	if p == q {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[152]))
	if s == r {
		goto j
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[153]))
	J = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[154])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[152])) = t
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(t)
	i = r
k:
	j = *(*int32)(unsafe.Add(a, uint32(u+i)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	x = i + 4
	if s<<2 != x {
		i = x
		goto k
	}
	if J == 0 {
		goto a
	}
	Fn12725(m, u)
	a = m.M
a:
	m.G0 = e + 16
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8626(m, b+8, 19595656, l1, l2, l3, b+4, 1)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N == 0 {
		goto m
	}
	y = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9722(m, b+8, y, O, y)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != 1 {
		goto n
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q != 1 {
		goto o
	}
	if z != 0 {
		goto p
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	A = S + 88
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	if f == R {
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
	l = 0
d:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = Y + -1
	m.G0 = b + 48
	return l
m:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19759420
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G0
	n = Z - 16
	m.G0 = n
	if g != -1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, n+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = G
	goto h
j:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(K)
	goto a
i:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = W
	goto d
o:
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(k+4)))
	U = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn8567(m, z, T, U)
	a = m.M
	l = 0
	goto d
q:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, g, E, F, G, H, e, h, n, I, o, p, q, r, s int32
	var t, J, i, j, u, v, w, K, L, N, x, O, k, y, P, Q int32
	var z, f, A, B, R, d, S, T, C, U, V, W, l, X, c, Y int32
	_, _ = I, U
	D = m.G0
	b = D - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[149]))
	if g <= -1 {
		goto d
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = g + 1
	F = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if F == E {
		goto e
	}
	G = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if h == 1 {
		goto f
	}
	n = h
g:
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(n)
	if h != 1 {
		goto b
	}
	I = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(o)
	if o == p {
		goto h
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[152]))
	if r == q {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[153]))
	J = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[154])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[152])) = s
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(s)
	i = q
j:
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	w = i + 4
	if r<<2 != w {
		i = w
		goto j
	}
	if J == 0 {
		goto b
	}
	Fn12725(m, t)
	a = m.M
b:
	m.G0 = e + 16
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8626(m, b+8, 19595452, l1, l2, l3, b+4, 1)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1073741823 < x {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = x + 1
m:
	C = 20198636
n:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = V + -1
	m.G0 = b + 48
	return C
l:
	X = m.G0
	c = X - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19759420
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G0
	l = W - 16
	m.G0 = l
	if g != -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, l+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = G
	goto g
i:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(K)
	goto b
h:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if y != 0 {
		goto q
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Q + 88
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	if f == P {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	C = 0
	goto n
q:
	S = *(*int32)(unsafe.Add(a, uint32(k+4)))
	T = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn8567(m, y, S, T)
	a = m.M
	goto a
p:
	R = m.G0
	d = R - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, h, d, i, e, l, n, f, o, p, q, g, r, s int32
	var t, u, v, w, x, c int32
	var y int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == -1 {
		goto c
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if l != 0 {
		c = h
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	f = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
	p = Fn9884(m, l0, l1)
	a = m.M
	if p == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20102543, 4)
	a = m.M
	c = x
	goto a
b:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = t
	goto a
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	r = Fn9884(m, l0, b+16)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9216(m, b, 19630309, 2)
	a = m.M
	if s != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn9994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, l, j, d, g, f, n, o, h, p, q, r, s, t int32
	var i, u, v, w, x, y, z, A, B, C, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == -1 {
		goto c
	}
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if n != 0 {
		c = j
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	h = 1
	p = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, h)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = Fn9162(m, q, r, d, g)
	a = m.M
	if s == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 20102543, 4)
	a = m.M
	c = C
	goto a
b:
	y = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = y
	goto a
d:
	t = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if t != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = Fn9162(m, u, v, b, 19630584)
	a = m.M
	if w != 0 {
		c = i
		goto a
	}
	x = Fn9216(m, b, 19630309, 2)
	a = m.M
	if x != 0 {
		c = i
		goto a
	}
	goto b
	goto b
}
func Fn10077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, d, P, i, j, Q, R, h, S, v, k, w, x, q, r, c int32
	var s, T, U, V, y, z, W, t, X, Y, A, l, Z, aa, ab, ac int32
	var e, B, C, ad, ae, af, ag, n, D, ah, E, b, ai, F, f, o int32
	var G, p, H, I, J, K int32
	var g, u, L, aj, ak, al, am, an, ao, ap, aq, N int64
	_ = S
	O = m.G0
	d = O - 48
	m.G0 = d
	g = base.I64_extend_i32_u(l3)
	if 1024 < uint64(g) {
		goto f
	}
	c = base.I32_wrap_i64(g)<<4 + 20252432
a:
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if T&32 != 0 {
		goto h
	}
	if s == 20193232 {
		goto i
	}
	U = Fn2627(m, s, 20193232)
	a = m.M
	if U == 0 {
		goto j
	}
i:
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, V, 16792923)
	a = m.M
	t = -1
b:
	if -1 < t {
		N = 0
		goto k
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	A = Y + 88
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = X
	if l == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, _consts[155]))
	if aa == 2 {
		goto m
	}
	ab = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = ab
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 47
	ad = *(*int32)(unsafe.Add(a, _consts[155]))
	if ad != 2 {
		goto n
	}
	Fn4273(m, C)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = B
	af = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if af == ae {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
m:
	ag = *(*int32)(unsafe.Add(a, _consts[156]))
	if Z == ag {
		goto o
	}
	n = d + 8
	D = 0
	ah = m.G0
	E = 48
	b = ah - E
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(D)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ai)
	Fn11411(m, b+36, b+47)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = am
	m.G0 = b + E
p:
	p = d + 8
	an = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	N = 1
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	if K != 0 {
		goto e
	}
	Fn2144(m, l2)
	a = m.M
e:
	m.G0 = d + 48
	return
o:
	Fn8570(m, l)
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
f:
	if 1073741823 < uint64(g) {
		goto q
	}
	P = 0
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	if j == P {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = R + -1
	Fn2197(m, j)
	a = m.M
	k = j
s:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = base.I32_wrap_i64(g)
	w = 8
	*(*int32)(unsafe.Add(a, uint32(k+w))) = w
	c = k
	goto a
q:
	if uint64(g) < 1152921504606846976 {
		goto t
	}
	x = 3
u:
	q = Fn1646(m, x)
	a = m.M
	if q != 0 {
		goto v
	}
	c = 0
	goto a
r:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		S = Fn4137(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = v + 1
w:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	k = h
	goto s
v:
	u = g
	r = q + 12
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = base.I32_wrap_i64(u) & 1073741823
	L = int64(uint64(u) >> 30)
	if L != 0 {
		u = L
		r = r + 4
		goto x
	}
	c = q
	goto a
t:
	x = 2
	goto u
h:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + 1
y:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
z:
	W = Fn1792(m, l1, l2, c)
	a = m.M
	t = W
	goto b
j:
	Fn4147(m, 16960634, 2799)
	a = m.M
	t = -1
	goto b
l:
	F = 8
	f = d + F
	o = Fn12722(m, F)
	a = m.M
	if o != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11406(m, e+4)
	a = m.M
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19765396
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
	goto p
}
func Fn10103(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, E, c, h, d, F, G, q, i, H, I, J, K, e, r, s int32
	var L, N, O, P, j, t, Q, u, b, R, v, f, k, w, x, y int32
	var S, l, T, g, z, n, U, V, W, o, A, B, C, D int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	p = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	h = Fn1648(m, p)
	a = m.M
	if h == p {
		goto e
	}
	d = Fn2159(m, l1, h, 4)
	a = m.M
	if d != 0 {
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	q = G + 88
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	if i == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	if I == 2 {
		goto g
	}
	J = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = J
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 47
	L = *(*int32)(unsafe.Add(a, _consts[155]))
	if L != 2 {
		goto h
	}
	Fn4273(m, s)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = r
	O = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if O == N {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
g:
	P = *(*int32)(unsafe.Add(a, _consts[156]))
	if H == P {
		goto i
	}
	j = c + 8
	t = 0
	Q = m.G0
	u = 48
	b = Q - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(R)
	Fn11411(m, b+36, b+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aa
	m.G0 = b + u
b:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	if d != 0 {
		goto j
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	l = c + 8
	ab = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
a:
	m.G0 = c + 48
	return
i:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = 8
	f = c + v
	k = Fn12722(m, v)
	a = m.M
	if k != 0 {
		goto k
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11406(m, e+4)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	goto b
j:
	T = m.G0
	g = T - 48
	m.G0 = g
	z = Fn2163(m, d)
	a = m.M
	if -1 < z {
		goto l
	}
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, _consts[155]))
	if V == 2 {
		goto n
	}
	Fn8564(m, g+47)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, _consts[156]))
	if U == W {
		goto o
	}
	Fn8565(m, g+8, n)
	a = m.M
p:
	o = g + 8
	af = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	B = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	m.G0 = g + 48
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
o:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(z != A))
	B = A
	goto q
m:
	Fn8566(m, g+8)
	a = m.M
	goto p
}
func Fn10209(m *base.Module) {
	d := m.M
	var av, f, g, aw, i, p, ax, ay int32
	var q, a, b, c, r, s, t, u, v, w, x, y, e, z, A, B int64
	var C, D, E, F, j, h, G, H, I, J, K, L, N, O, k, P int64
	var Q, R, S, T, U, V, W, l, X, Y, Z, aa, ab, ac, ad, ae int64
	var n, af, ag, ah, ai, aj, ak, al, am, o, an, ao, ap, aq, ar, as int64
	var at, au, az, aA, aB, aC, aD, aE int64
	_, _ = aw, ax
	av = m.G0
	f = av - 64
	m.G0 = f
	g = f + 8
	q = base.I64_extend_i32_u(f + 56)
	a = 3193202383
	b = 32
	c = 887688300
	r = base.I64_rotl(q*a, b) ^ q*c
	s = base.I64_extend_i32_u(base.I32_wrap_i64(r) ^ 4894)
	t = int64(uint64(r) >> (uint(b) % 64))
	u = s*c ^ t*a ^ base.I64_rotl(s*a^t*c, b)
	v = base.I64_extend_i32_u(base.I32_wrap_i64(u) ^ 20539552)
	w = int64(uint64(u) >> (uint(b) % 64))
	x = v*c ^ w*a ^ base.I64_rotl(v*a^w*c, b)
	y = int64(uint64(x) >> (uint(b) % 64))
	e = 4294967295
	z = x & e
	A = y*a ^ z*c ^ base.I64_rotl(y*c^z*a, b)
	B = int64(uint64(A) >> (uint(b) % 64))
	C = A & e
	D = B*a ^ C*c ^ base.I64_rotl(B*c^C*a, b)
	E = int64(uint64(D) >> (uint(b) % 64))
	F = D & e
	j = E*a ^ F*c ^ base.I64_rotl(E*c^F*a, b)
	h = -9223372034707292159
	*(*int64)(unsafe.Add(d, uint32(g))) = j | h
	G = int64(uint64(j) >> (uint(b) % 64))
	H = j & e
	I = G*a ^ H*c ^ base.I64_rotl(G*c^H*a, b)
	J = int64(uint64(I) >> (uint(b) % 64))
	K = I & e
	L = J*a ^ K*c ^ base.I64_rotl(J*c^K*a, b)
	N = int64(uint64(L) >> (uint(b) % 64))
	O = L & e
	k = N*a ^ O*c ^ base.I64_rotl(N*c^O*a, b)
	*(*int64)(unsafe.Add(d, uint32(g)+8)) = k | h
	P = int64(uint64(k) >> (uint(b) % 64))
	Q = k & e
	R = P*a ^ Q*c ^ base.I64_rotl(P*c^Q*a, b)
	S = int64(uint64(R) >> (uint(b) % 64))
	T = R & e
	U = S*a ^ T*c ^ base.I64_rotl(S*c^T*a, b)
	V = int64(uint64(U) >> (uint(b) % 64))
	W = U & e
	l = V*a ^ W*c ^ base.I64_rotl(V*c^W*a, b)
	*(*int64)(unsafe.Add(d, uint32(g)+16)) = l | h
	X = int64(uint64(l) >> (uint(b) % 64))
	Y = l & e
	Z = X*a ^ Y*c ^ base.I64_rotl(X*c^Y*a, b)
	aa = int64(uint64(Z) >> (uint(b) % 64))
	ab = Z & e
	ac = aa*a ^ ab*c ^ base.I64_rotl(aa*c^ab*a, b)
	ad = int64(uint64(ac) >> (uint(b) % 64))
	ae = ac & e
	n = ad*a ^ ae*c ^ base.I64_rotl(ad*c^ae*a, b)
	*(*int64)(unsafe.Add(d, uint32(g)+24)) = n | h
	af = int64(uint64(n) >> (uint(b) % 64))
	ag = n & e
	ah = af*a ^ ag*c ^ base.I64_rotl(af*c^ag*a, b)
	ai = int64(uint64(ah) >> (uint(b) % 64))
	aj = ah & e
	ak = ai*a ^ aj*c ^ base.I64_rotl(ai*c^aj*a, b)
	al = int64(uint64(ak) >> (uint(b) % 64))
	am = ak & e
	o = al*a ^ am*c ^ base.I64_rotl(al*c^am*a, b)
	*(*int64)(unsafe.Add(d, uint32(g)+32)) = o | h
	an = int64(uint64(o) >> (uint(b) % 64))
	ao = o & e
	ap = an*a ^ ao*c ^ base.I64_rotl(an*c^ao*a, b)
	aq = int64(uint64(ap) >> (uint(b) % 64))
	ar = ap & e
	as = aq*a ^ ar*c ^ base.I64_rotl(aq*c^ar*a, b)
	at = int64(uint64(as) >> (uint(b) % 64))
	au = as & e
	*(*int64)(unsafe.Add(d, uint32(g)+40)) = at*a ^ au*c ^ base.I64_rotl(at*c^au*a, b) | h
a:
	aw = 0
	i = int32(*(*uint8)(unsafe.Add(d, _consts[162])))
	if i != 0 {
		goto b
	}
	p = 1
c:
	*(*uint8)(unsafe.Add(d, _consts[162])) = uint8(p)
	if i == 0 {
		goto d
	}
	if i != 2 {
		goto a
	}
e:
	m.G0 = f + 64
	return
d:
	ax = 0
	az = *(*int64)(unsafe.Add(d, uint32(f)+48))
	*(*int64)(unsafe.Add(d, _consts[163])) = az
	aA = *(*int64)(unsafe.Add(d, uint32(f)+40))
	*(*int64)(unsafe.Add(d, _consts[164])) = aA
	aB = *(*int64)(unsafe.Add(d, uint32(f)+32))
	*(*int64)(unsafe.Add(d, _consts[165])) = aB
	aC = *(*int64)(unsafe.Add(d, uint32(f)+24))
	*(*int64)(unsafe.Add(d, _consts[166])) = aC
	aD = *(*int64)(unsafe.Add(d, uint32(f)+16))
	*(*int64)(unsafe.Add(d, _consts[167])) = aD
	aE = *(*int64)(unsafe.Add(d, uint32(f)+8))
	*(*int64)(unsafe.Add(d, _consts[168])) = aE
	ay = 2
	*(*uint8)(unsafe.Add(d, _consts[162])) = uint8(ay)
	goto e
b:
	p = i
	goto c
}
func Fn10264(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, b, D, n, E, F, G, o, p, H, I, g, J, h, q int32
	var f, r, s, K, L, N, O, P, Q, R, S, T, i, j, t, U int32
	var d, c, u, V, v, w, W, e, k, x, X, Y, Z, y, z int32
	var l, A int64
	_ = V
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if B == 3 {
		goto h
	}
	C = m.G0
	b = C - 16
	m.G0 = b
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	if D != n {
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = E
	G = Fn4272(m)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	if o == p {
		goto i
	}
	Fn4273(m, G)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = F
	I = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if I == H {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	if 2 < uint32(g) {
		goto k
	}
	J = Fn11390(m, g)
	a = m.M
	f = J
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + -1
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if r != 1 {
		goto m
	}
	Fn11391(m, f)
	a = m.M
m:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	if l == A {
		goto n
	}
j:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	K = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = s
	L = Fn4272(m)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if N == 3 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Fn11404(m, l0+28, b+8)
	a = m.M
o:
	Fn4273(m, L)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = K
	P = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if P == O {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q != 1 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 0 {
		goto d
	}
	m.G0 = b + 16
	i = l0 + 24
q:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		d = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	d = U
r:
	c = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if c == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
e:
	if c == 0 {
		goto b
	}
	V = Fn1100(m, d, c)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		goto t
	}
	m.T0[x].(func(*base.Module, int32))(m, k)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X == 0 {
		goto a
	}
	Fn12726(m, k)
	a = m.M
	return d
f:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S != 1 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if T != 0 {
		goto f
	}
	i = l0 + 24
	goto q
d:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11405(m, b, b+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10203(m, b+8, 17063712, 20103702, 20103736)
	a = m.M
	goto g
k:
	h = g + -8
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	if q <= -1 {
		goto g
	}
	f = h
	goto l
a:
	return d
s:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[149]))
	if !(Y < Z) {
		Fn8601(m, e)
		a = m.M
		return d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
}
func Fn10294(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, b, d, e, n, f int32
	var o, g, h, i, j, k int64
	_ = n
	l = m.G0
	c = l - 48
	m.G0 = c
	if l1 == 20198636 {
		goto a
	}
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	n = 0
	g = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = c + 48
	return
b:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1073741824 <= f {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = f + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto d
}
func Fn10360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, n, e, f, g, h, o, c int32
	var p, q, i int64
	j = m.G0
	b = j - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 8
	k = Fn9156(m, b+16, b+44)
	a = m.M
	if k != 0 {
		o = m.G0
		c = o - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
		i = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(i)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(i)%64) | base.I64_extend_i32_u(c)
		Fn8594(m, 16780435, c+16, 20089916)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
		p = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
		d = Fn12723(m, 12)
		a = m.M
		if d == 0 {
			Fn11121(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
			q = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(d))) = q
			e = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
			f = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			g = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(l2))) = h
				if h != 0 {
				} else {
					Fn2144(m, l2)
					a = m.M
				}
			}
			m.G0 = b + 64
			return
		}
	}
}
func Fn10395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, E, c, h, d, F, G, q, i, H, I, J, K, e, r, s int32
	var L, N, O, P, j, t, Q, u, b, R, v, f, k, w, x, y int32
	var S, l, T, g, z, n, U, V, W, o, A, B, C, D int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	p = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	h = Fn1648(m, p)
	a = m.M
	if h == p {
		goto e
	}
	d = Fn2159(m, l1, h, 2)
	a = m.M
	if d != 0 {
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	q = G + 88
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	if i == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	if I == 2 {
		goto g
	}
	J = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = J
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 47
	L = *(*int32)(unsafe.Add(a, _consts[155]))
	if L != 2 {
		goto h
	}
	Fn4273(m, s)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = r
	O = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if O == N {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
g:
	P = *(*int32)(unsafe.Add(a, _consts[156]))
	if H == P {
		goto i
	}
	j = c + 8
	t = 0
	Q = m.G0
	u = 48
	b = Q - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(R)
	Fn11411(m, b+36, b+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aa
	m.G0 = b + u
b:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	if d != 0 {
		goto j
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	l = c + 8
	ab = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
a:
	m.G0 = c + 48
	return
i:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = 8
	f = c + v
	k = Fn12722(m, v)
	a = m.M
	if k != 0 {
		goto k
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11406(m, e+4)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	goto b
j:
	T = m.G0
	g = T - 48
	m.G0 = g
	z = Fn2163(m, d)
	a = m.M
	if -1 < z {
		goto l
	}
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, _consts[155]))
	if V == 2 {
		goto n
	}
	Fn8564(m, g+47)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, _consts[156]))
	if U == W {
		goto o
	}
	Fn8565(m, g+8, n)
	a = m.M
p:
	o = g + 8
	af = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	B = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	m.G0 = g + 48
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
o:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(z != A))
	B = A
	goto q
m:
	Fn8566(m, g+8)
	a = m.M
	goto p
}
func Fn10749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, e, C, D, t, u, f, E, h, l, F, G, b, d, v, w int32
	var H, I, i, J, j, k, n, x, g, y, K, o, p, q, r, z int32
	var s, A, c int32
	var L, N, O int64
	var P float64
	B = m.G0
	e = B - 32
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != 1 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(u) < uint32(t) {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
h:
	m.G0 = e + 32
	return
i:
	Fn11121(m, 72, 8)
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
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto k
	}
	l = 1
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = e + 16
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v < 0 {
		goto l
	}
	w = 3
m:
	switch w {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	Fn10560(m, e, e+16)
	a = m.M
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = Fn12723(m, f)
	a = m.M
	if h == 0 {
		goto j
	}
	if f == 0 {
		l = h
		goto b
	}
	base.MemoryCopy(m, h, E, f)
	l = h
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	goto a
c:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8633(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8633(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
	if A < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	goto a
s:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
	if 0 <= z {
		goto u
	}
	goto c
r:
	x = -1
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != x {
		goto x
	}
	p = y
	q = x
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = P
	goto a
p:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto y
	}
	n = 4
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(H)
	goto a
l:
	w = v ^ -2147483648
	goto m
y:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = i << 2
	k = Fn12722(m, j)
	a = m.M
	if k == 0 {
		goto w
	}
	if j == 0 {
		n = k
		goto e
	}
	base.MemoryCopy(m, k, J, j)
	n = k
	goto e
x:
	if g == 0 {
		p = 1
		q = 0
		goto d
	}
	o = Fn12722(m, g)
	a = m.M
	if o == 0 {
		goto v
	}
	if g == 0 {
		goto z
	}
	base.MemoryCopy(m, o, y, g)
z:
	p = o
	q = g
	goto d
}
func Fn10823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, f, I, c, J, d, o, K, h, L, N, O, i, p, q int32
	var r, s, P, Q, j, k, R, S, t, e, u, v, w, x, l, y int32
	var T, z, U, g, n, A, B int32
	var V, W, X, Y, C, Z, D, E, F, G, aa, ab, ac, ad int64
	H = m.G0
	b = H - 80
	m.G0 = b
	f = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = m.G0
	d = J - 48
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
d:
	K = Fn1807(m, I, c, l3)
	a = m.M
	if -1 < K {
		C = 0
		goto e
	}
	h = Fn4125(m)
	a = m.M
	if h == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, _consts[155]))
	if N == 2 {
		goto g
	}
	Fn8564(m, d+47)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, _consts[156]))
	if L == O {
		goto h
	}
	Fn8565(m, d+8, h)
	a = m.M
i:
	i = d + 8
	V = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Y
	C = 1
e:
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if q != 0 {
		goto a
	}
	Fn2144(m, l3)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	m.G0 = d + 48
	Z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if Z != 1 {
		goto j
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = G
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = F
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = E
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ad
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
k:
	m.G0 = b + 80
	return
h:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8566(m, d+8)
	a = m.M
	goto i
l:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Q = 0
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	if k == Q {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))) = S + -1
	Fn2197(m, k)
	a = m.M
	e = k
n:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	base.MemoryFill(m, e+16, int32(0), int32(8))
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	y = e + -4
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | T&3
	z = u + 3824
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	g = e
o:
	if g == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto k
c:
	g = 0
	goto o
m:
	t = Fn4222(m, 20216096, 2)
	a = m.M
	if t != 0 {
		e = t
		goto n
	}
	goto c
	goto c
}
func Fn10825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, c, t, q, S, d, r, T, U, V, u, v, e, W, w, x int32
	var X, y, Y, z, A, Z, B, C, D, aa, h, E, F, G, i, j int32
	var k, H, ab, ac, I, l, ad, ae, af, ag, f, J, K, ah, ai, aj int32
	var ak, al, n, L, am, N, b, an, g, o, O, p, s, P, Q int32
	var ao, ap, aq, ar, as, at, au, av int64
	_ = Z
	R = m.G0
	c = R - 64
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = c + 12
	S = m.G0
	d = S - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r == 20193232 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if T&536870912 != 0 {
		goto a
	}
	U = Fn2627(m, r, 20193232)
	a = m.M
	if U != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	k = -1
d:
	m.G0 = d + 16
	if k < 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	s = H
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	if Q != 0 {
		goto f
	}
	Fn2144(m, l2)
	a = m.M
f:
	m.G0 = c + 64
	return
g:
	p = c + 24
	as = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	s = 1
	goto e
m:
	g = c + 24
	o = Fn12722(m, 8)
	a = m.M
	if o != 0 {
		goto n
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = c + 24
	L = 0
	am = m.G0
	N = 48
	b = am - N
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(L)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(an)
	Fn11411(m, b+36, b+47)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = ar
	m.G0 = b + N
	goto g
l:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	s = 0
	goto e
k:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	I = ac + 88
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	if l == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = *(*int32)(unsafe.Add(a, _consts[155]))
	if ae == 2 {
		goto p
	}
	af = 0
	ag = m.G0
	f = ag - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = af
	K = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 63
	ah = *(*int32)(unsafe.Add(a, _consts[155]))
	if ah != 2 {
		goto q
	}
	Fn4273(m, K)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = J
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if aj == ai {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = f + 16
p:
	ak = *(*int32)(unsafe.Add(a, _consts[156]))
	if ad != ak {
		goto o
	}
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if V != 20225472 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if u != -1 {
		D = u
		goto i
	}
r:
	v = Fn2165(m, l2)
	a = m.M
	if v != -1 {
		D = v
		goto i
	}
	e = Fn4125(m)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	if W == w {
		goto s
	}
	Fn4105(m, e)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	k = -1
	goto d
i:
	aa = Fn1781(m, l1, l2, D, d+12)
	a = m.M
	if aa != -3 {
		goto t
	}
	i = 0
	j = -1
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	k = j
	goto d
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x != 20193232 {
		goto u
	}
	z = 17036955
	A = w
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	Z = Fn4103(m, A, z, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
u:
	X = Fn2627(m, x, 20193232)
	a = m.M
	if X != 0 {
		goto w
	}
	y = 17036996
x:
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = y
	A = Y
	goto v
w:
	y = 17036955
	goto x
t:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		E = 0
		i = E
		j = E
		goto c
	}
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		i = h
		j = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	i = h
	j = F
	goto c
q:
	Fn11406(m, f+4)
	a = m.M
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19765396
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(O)
	goto g
}
func Fn10826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, c, j, y, z, A, k, f, B, C, D, E, d, l, n, F int32
	var G, H, I, g, o, J, p, b, K, q, e, h, r, i, s, t int32
	var u, v int32
	var L, N, O, P, Q, R, S, T, w int64
	x = m.G0
	c = x - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
d:
	y = Fn2180(m, l1, l2, l3, 0)
	a = m.M
	if y != -1 {
		w = 0
		goto e
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	k = A + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if f == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, _consts[155]))
	if C == 2 {
		goto g
	}
	D = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = D
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	F = *(*int32)(unsafe.Add(a, _consts[155]))
	if F != 2 {
		goto h
	}
	Fn4273(m, n)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = l
	H = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if H == G {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
g:
	I = *(*int32)(unsafe.Add(a, _consts[156]))
	if B == I {
		goto i
	}
	g = c + 8
	o = 0
	J = m.G0
	p = 48
	b = J - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(K)
	Fn11411(m, b+36, b+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	m.G0 = b + p
j:
	i = c + 8
	Q = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	w = 1
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	if t != 0 {
		goto b
	}
	Fn2144(m, l3)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, l2)
	a = m.M
c:
	m.G0 = c + 48
	return
i:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = 8
	e = c + q
	h = Fn12722(m, q)
	a = m.M
	if h != 0 {
		goto k
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11406(m, d+4)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto j
}
func Fn11157(m *base.Module, l0 int32) int64 {
	d := m.M
	var i, j, k, t, l, n, u, g, o, p, v, b, c int64
	var f, a, e, q, h, r, s, w, x int32
	i = 0
	f = *(*int32)(unsafe.Add(d, uint32(l0)))
	if f == 0 {
		c = i
		goto a
	}
	a = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if a < 0 {
		c = i
		goto a
	}
	if 18 < uint32(a) {
		c = -1
		goto a
	}
	if a != 0 {
		goto d
	}
	b = 0
c:
	if uint32(f) <= uint32(a) {
		c = b
		goto a
	}
	r = l0 + a
	s = int32(*(*uint8)(unsafe.Add(d, uint32(r)+8)))
	if a+1 != f {
		goto e
	}
	if s&255 == 5 {
		goto f
	}
e:
	if 4 < uint32(s&255) {
		goto b
	}
	c = b
a:
	return c
d:
	if a != 1 {
		goto g
	}
	o = 0
	h = 0
h:
	p = o * 10
	if uint32(f) <= uint32(h) {
		b = p
		goto c
	}
	v = int64(*(*uint8)(unsafe.Add(d, uint32(l0+8+h))))
	b = p + v
	goto c
g:
	j = 0
	e = 0
i:
	k = j * 10
	if uint32(f) <= uint32(e) {
		l = k
		goto j
	}
	t = int64(*(*uint8)(unsafe.Add(d, uint32(l0+e+8))))
	l = k + t
j:
	n = l * 10
	if uint32(f) <= uint32(e+1) {
		g = n
		goto k
	}
	u = int64(*(*uint8)(unsafe.Add(d, uint32(l0+e+9))))
	g = n + u
k:
	q = e + 2
	if q != a&30 {
		j = g
		e = q
		goto i
	}
	if a&1 == 0 {
		b = g
		goto c
	}
	o = g
	h = e + 2
	goto h
b:
	c = b + 1
	goto a
f:
	w = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+776)))
	if w != 0 {
		goto b
	}
	if a == 0 {
		c = b
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(d, uint32(r+7))))
	if x&1 == 0 {
		c = b
		goto a
	}
	goto b
	goto b
}
func Fn11201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var a, i, e, g, f, j, k, o, p, q, l, n, r, s, t, h int32
	var b, c int32
	a = 0
	if uint32(l3) < uint32(l2) {
		goto c
	}
	b = a
	c = a
a:
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(d, uint32(l0))) = b
	return
c:
	i = 1
	e = l3 + i
	g = int32(*(*int16)(unsafe.Add(d, uint32(l1+l3<<(uint(i)%32)))))
	if -1 < g {
		goto d
	}
	f = g & 32767
	if uint32(f) < 16384 {
		goto e
	}
	if f != 32767 {
		goto f
	}
	if uint32(e) < uint32(l2) {
		goto g
	}
	b = a
	c = f
	goto a
b:
	b = 3
	c = h
	goto a
h:
	h = (int32(uint32(g&65472)>>6) + -1) & 65535
	goto b
e:
	b = 2
	c = f
	goto a
d:
	if uint32(g) < 16448 {
		goto h
	}
	if uint32(g) < 32704 {
		goto i
	}
	if uint32(e) < uint32(l2) {
		goto j
	}
	b = a
	c = a
	goto a
f:
	if uint32(l2) <= uint32(e) {
		b = a
		c = f
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<1))))
	b = 2
	c = f<<16 | q + -1073741824
	goto a
g:
	j = l3 + 2
	if uint32(l2) <= uint32(j) {
		b = a
		c = f
		goto a
	}
	k = 1
	o = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<(uint(k)%32)))))
	p = int32(*(*uint16)(unsafe.Add(d, uint32(l1+j<<(uint(k)%32)))))
	b = 2
	c = o<<16 | p
	goto a
i:
	if uint32(l2) <= uint32(e) {
		b = a
		c = a
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<1))))
	h = (g&32704+-16448)&65472<<10 | t
	goto b
j:
	l = l3 + 2
	if uint32(l2) <= uint32(l) {
		b = a
		c = a
		goto a
	}
	n = 1
	r = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<(uint(n)%32)))))
	s = int32(*(*uint16)(unsafe.Add(d, uint32(l1+l<<(uint(n)%32)))))
	h = r<<16 | s
	goto b
}
func Fn11209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, g, h, b, t, c, u, i, v, d, j, k, l, n, w int32
	var x, e, y, o, p, z, f, A, B, q int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if r != 0 {
		goto b
	}
	g = 1020
c:
	h = int32(uint32(l1)>>14) + g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < uint32(b) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	return t + -1
a:
	return q + l1&15
e:
	f = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+e<<(uint(f)%32)))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+p<<(uint(f)%32)))))
	q = A<<(uint(o<<(uint(f)%32)+2)%32)&196608 | B
	goto a
f:
	Fn8594(m, 19757968, 187, 19758064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) <= uint32(l1) {
		goto f
	}
	g = 64
	goto c
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+h<<1))))
	i = int32(uint32(l1)>>9)&31 + u
	if !(uint32(i) < uint32(b)) {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		return v + -1
	}
	d = int32(uint32(l1) >> 4)
	j = d & 31
	k = int32(*(*int16)(unsafe.Add(a, uint32(c+i<<1))))
	l = k & 65535
	if k < 0 {
		goto g
	}
	n = j + l
	if uint32(n) < uint32(b) {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	return w + -1
g:
	e = int32(uint32(j)>>3) | d&24 + l&32767
	if uint32(e) < uint32(b) {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	return y + -1
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+n<<1))))
	q = x
	goto a
i:
	o = d & 7
	p = o + e + 1
	if uint32(p) < uint32(b) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	return z + -1
}
func Fn11300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, g, d, k, e, l, c, n, h, f, i int32
	var o, p, q, r, s, t, u, v int64
	j = m.G0
	b = j - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn11299(m, b+24, g, d, k, l2, 0)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 1 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
a:
	m.G0 = b + 48
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	if uint32(d) <= uint32(e) {
		f = e
		goto b
	}
	c = e
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	switch n + -9 {
	case 0, 1, 4, 23:
		goto f
	default:
	case 49:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	i = c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
g:
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c + 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	i = f
	goto h
c:
	f = d
	goto b
f:
	h = c + 1
	if d != h {
		c = h
		goto e
	}
	goto c
	goto c
}
func Fn11339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, c, i, v, b, w, d, I, j, x, y, z, J, k, f, l int32
	var n, A, K, B, e, L, o, C, D, E, N, p, g, q, O, P int32
	var h, r, F, s, t, u int32
	var G int64
	H = m.G0
	c = H - 16
	m.G0 = c
	i = 1
	v = 4
	G = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) == 0 {
		goto i
	}
	s = 0
	t = i
	u = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(G)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		s = 0
		t = i
		u = v
		goto e
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = 4
	if uint32(w) < uint32(l4) {
		goto l
	}
	d = w
m:
	if d != 16 {
		goto n
	}
	I = Fn12723(m, b)
	a = m.M
	k = I
o:
	if k != 0 {
		goto p
	}
	l = 48
f:
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	A = l5 * l1
	if A == 0 {
		goto q
	}
	base.MemoryCopy(m, n, l2, A)
q:
	Fn12726(m, l2)
	a = m.M
	r = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	F = 0
r:
	s = b
	t = F
	u = 8
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	F = i
	goto r
d:
	if h != 0 {
		r = h
		goto g
	}
	goto a
j:
	if b != 0 {
		goto s
	}
	r = l4
	goto g
k:
	K = Fn12728(m, l2, b)
	a = m.M
	h = K
	goto d
l:
	d = l4
	goto m
b:
	l = f
	goto f
n:
	j = 28
	if d&3 != 0 {
		f = j
		goto b
	}
	x = int32(uint32(d) >> 2)
	if x == 0 {
		f = j
		goto b
	}
	if 1 < uint32(base.I32_popcnt(x)) {
		f = j
		goto b
	}
	if !(uint32(b) <= uint32(-64-d)) {
		l = 48
		goto f
	}
	y = 16
	if uint32(y) < uint32(d) {
		goto t
	}
	z = y
u:
	J = Fn12731(m, z, b)
	a = m.M
	k = J
	goto o
t:
	z = d
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	f = 0
	goto b
s:
	if uint32(l4) <= uint32(b) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = 4
	if uint32(B) < uint32(l4) {
		goto w
	}
	e = B
x:
	if e != 16 {
		goto y
	}
	L = Fn12723(m, b)
	a = m.M
	p = L
z:
	if p != 0 {
		goto A
	}
	q = 48
h:
	if q != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = O
	goto d
v:
	P = Fn12723(m, b)
	a = m.M
	h = P
	goto d
w:
	e = l4
	goto x
c:
	q = g
	goto h
y:
	o = 28
	if e&3 != 0 {
		g = o
		goto c
	}
	C = int32(uint32(e) >> 2)
	if C == 0 {
		g = o
		goto c
	}
	if 1 < uint32(base.I32_popcnt(C)) {
		g = o
		goto c
	}
	if !(uint32(b) <= uint32(-64-e)) {
		q = 48
		goto h
	}
	D = 16
	if uint32(D) < uint32(e) {
		goto B
	}
	E = D
C:
	N = Fn12731(m, E, b)
	a = m.M
	p = N
	goto z
B:
	E = e
	goto C
A:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	g = 0
	goto c
}
func Fn11362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, B, f, C, g, O, P, i, Q, R, d, j, D, S, T int32
	var k, l, U, n, E, V, W, o, p, X, q, F, Y, r, Z, aa int32
	var ab, ac, s, G, h, ad, e, t, H, ae, af, u, v, ag, w, I int32
	var ah, ai, x, y, aj, z, J, ak, A, al, am, an, ao, K, L, ap int32
	var c int32
	var aq int64
	N = m.G0
	b = N - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	B = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(C)+12))
	O = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19761496, 4)
	a = m.M
	if O != 0 {
		c = B
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto d
	}
	i = 1
	Q = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, i)
	a = m.M
	if Q != 0 {
		c = i
		goto a
	}
	R = m.G0
	d = R - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D&33554432 != 0 {
		goto e
	}
	if D&67108864 != 0 {
		goto f
	}
	S = Fn8900(m, j, l1)
	a = m.M
	r = S
b:
	m.G0 = d + 16
	if r != 0 {
		c = i
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	K = Z
	L = ab
g:
	ap = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, K, 19775928, 1)
	a = m.M
	c = ap
a:
	m.G0 = b + 48
	return c
d:
	ac = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if ac != 0 {
		c = B
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	G = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + G
	h = b + 32
	ad = m.G0
	e = ad - G
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if H&33554432 != 0 {
		goto h
	}
	if H&67108864 != 0 {
		goto i
	}
	ae = Fn8900(m, t, h)
	a = m.M
	A = ae
c:
	m.G0 = e + 16
	if A != 0 {
		c = s
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 19630309, 2)
	a = m.M
	if ao != 0 {
		c = s
		goto a
	}
	K = f
	L = g
	goto g
f:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 9
	p = W
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+o+-2))) = uint8(X)
	q = o + -1
	F = int32(uint32(p) >> 4)
	if F != 0 {
		o = q
		p = F
		goto j
	}
	Y = Fn9165(m, l1, 1, 20106596, 2, d+8+q+-1, 9-q)
	a = m.M
	r = Y
	goto b
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 9
	l = T
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[174]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+k+-2))) = uint8(U)
	n = k + -1
	E = int32(uint32(l) >> 4)
	if E != 0 {
		k = n
		l = E
		goto k
	}
	V = Fn9165(m, l1, 1, 20106596, 2, d+8+n+-1, 9-n)
	a = m.M
	r = V
	goto b
i:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	x = 9
	y = ai
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+x+-2))) = uint8(aj)
	z = x + -1
	J = int32(uint32(y) >> 4)
	if J != 0 {
		x = z
		y = J
		goto l
	}
	ak = Fn9165(m, h, 1, 20106596, 2, e+8+z+-1, 9-z)
	a = m.M
	A = ak
	goto c
h:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 9
	v = af
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[174]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+u+-2))) = uint8(ag)
	w = u + -1
	I = int32(uint32(v) >> 4)
	if I != 0 {
		u = w
		v = I
		goto m
	}
	ah = Fn9165(m, h, 1, 20106596, 2, e+8+w+-1, 9-w)
	a = m.M
	A = ah
	goto c
}
func Fn11412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, c, i, v, b, w, d, I, j, x, y, z, J, k, f, l int32
	var n, A, K, B, e, L, o, C, D, E, N, p, g, q, O, P int32
	var h, r, F, s, t, u int32
	var G int64
	H = m.G0
	c = H - 16
	m.G0 = c
	i = 1
	v = 4
	G = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) == 0 {
		goto i
	}
	s = 0
	t = i
	u = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(G)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		s = 0
		t = i
		u = v
		goto e
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = 4
	if uint32(w) < uint32(l4) {
		goto l
	}
	d = w
m:
	if d != 16 {
		goto n
	}
	I = Fn12723(m, b)
	a = m.M
	k = I
o:
	if k != 0 {
		goto p
	}
	l = 48
f:
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	A = l5 * l1
	if A == 0 {
		goto q
	}
	base.MemoryCopy(m, n, l2, A)
q:
	Fn12726(m, l2)
	a = m.M
	r = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	F = 0
r:
	s = b
	t = F
	u = 8
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	F = i
	goto r
d:
	if h != 0 {
		r = h
		goto g
	}
	goto a
j:
	if b != 0 {
		goto s
	}
	r = l4
	goto g
k:
	K = Fn12728(m, l2, b)
	a = m.M
	h = K
	goto d
l:
	d = l4
	goto m
b:
	l = f
	goto f
n:
	j = 28
	if d&3 != 0 {
		f = j
		goto b
	}
	x = int32(uint32(d) >> 2)
	if x == 0 {
		f = j
		goto b
	}
	if 1 < uint32(base.I32_popcnt(x)) {
		f = j
		goto b
	}
	if !(uint32(b) <= uint32(-64-d)) {
		l = 48
		goto f
	}
	y = 16
	if uint32(y) < uint32(d) {
		goto t
	}
	z = y
u:
	J = Fn12731(m, z, b)
	a = m.M
	k = J
	goto o
t:
	z = d
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	f = 0
	goto b
s:
	if uint32(l4) <= uint32(b) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = 4
	if uint32(B) < uint32(l4) {
		goto w
	}
	e = B
x:
	if e != 16 {
		goto y
	}
	L = Fn12723(m, b)
	a = m.M
	p = L
z:
	if p != 0 {
		goto A
	}
	q = 48
h:
	if q != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = O
	goto d
v:
	P = Fn12723(m, b)
	a = m.M
	h = P
	goto d
w:
	e = l4
	goto x
c:
	q = g
	goto h
y:
	o = 28
	if e&3 != 0 {
		g = o
		goto c
	}
	C = int32(uint32(e) >> 2)
	if C == 0 {
		g = o
		goto c
	}
	if 1 < uint32(base.I32_popcnt(C)) {
		g = o
		goto c
	}
	if !(uint32(b) <= uint32(-64-e)) {
		q = 48
		goto h
	}
	D = 16
	if uint32(D) < uint32(e) {
		goto B
	}
	E = D
C:
	N = Fn12731(m, E, b)
	a = m.M
	p = N
	goto z
B:
	E = e
	goto C
A:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	g = 0
	goto c
}
func Fn11484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, d, h, e, s, y, i, j, z, t, b, l, u, v, f, g int32
	var n, w, x, o, p, q, r, A, c, B int32
	k = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e == k {
		b = k
		goto a
	}
	s = e << 2
	y = *(*int32)(unsafe.Add(a, uint32(d+s+-4)))
	if y == 0 {
		goto d
	}
	b = e
a:
	if uint32(b) < uint32(int32(uint32(h)>>2)) {
		goto e
	}
	f = h
	g = d
b:
	n = 1
	if l1&255 == n {
		goto f
	}
	if b != 0 {
		goto g
	}
	w = 1
h:
	o = f
	p = g
	q = b
	r = w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(r)
	return
d:
	i = s
	j = e & 1073741823
i:
	if i == 0 {
		b = k
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+-4+i)))
	if z == 0 {
		i = i + -4
		j = j + -1
		goto i
	}
	if uint32(j) < uint32(e) {
		goto j
	}
	t = e
k:
	b = t
	goto a
j:
	t = j
	goto k
l:
	Fn8571(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19771872
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(h) < uint32(b) {
		goto m
	}
	l = 0
	if h == l {
		f = l
		g = d
		goto b
	}
	if b == 0 {
		Fn12726(m, d)
		a = m.M
		f = l
		g = 4
		goto b
	}
	u = b << 2
	v = Fn12728(m, d, u)
	a = m.M
	if v == 0 {
		goto l
	}
	f = b
	g = v
	goto b
f:
	if uint32(f) < 4 {
		o = f
		p = g
		q = 0
		r = n
		goto c
	}
	Fn12726(m, g)
	a = m.M
	x = 0
	o = x
	p = 4
	q = x
	r = n
	goto c
g:
	w = l1
	goto h
}
func Fn11527(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, n, z, e, o, A, f, p, B, g, q, C, h, r, D int32
	var i, s, E, j, t, u, F, k, v, G, l, w, H, x, y, I int32
	var J, b int32
	if 255 < uint32(l0) {
		goto b
	}
	c = 1
	if uint32((l0+-97)&255) < 26 {
		b = c
		goto a
	}
	if l0 == 95 {
		b = c
		goto a
	}
	if uint32((l0+-48)&255) < 10 {
		b = c
		goto a
	}
	if uint32(l0+-65) < 26 {
		b = c
		goto a
	}
b:
	if uint32(l0) < 63744 {
		goto c
	}
	d = 398
d:
	n = d + 199
	z = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[176])))
	if uint32(l0) < uint32(z) {
		goto e
	}
	e = n
f:
	o = e + 99
	A = *(*int32)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[176])))
	if uint32(l0) < uint32(A) {
		goto g
	}
	f = o
h:
	p = f + 50
	B = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[176])))
	if uint32(l0) < uint32(B) {
		goto i
	}
	g = p
j:
	q = g + 25
	C = *(*int32)(unsafe.Add(a, uint32(q<<3)+uint32(_consts[176])))
	if uint32(l0) < uint32(C) {
		goto k
	}
	h = q
l:
	r = h + 12
	D = *(*int32)(unsafe.Add(a, uint32(r<<3)+uint32(_consts[176])))
	if uint32(l0) < uint32(D) {
		goto m
	}
	i = r
n:
	s = i + 6
	E = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[176])))
	if uint32(l0) < uint32(E) {
		goto o
	}
	j = s
p:
	t = 3
	u = j + t
	F = *(*int32)(unsafe.Add(a, uint32(u<<(uint(t)%32))+uint32(_consts[176])))
	if uint32(l0) < uint32(F) {
		goto q
	}
	k = u
r:
	v = k + 2
	G = *(*int32)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[176])))
	if uint32(l0) < uint32(G) {
		goto s
	}
	l = v
t:
	w = l + 1
	H = *(*int32)(unsafe.Add(a, uint32(w<<3)+uint32(_consts[176])))
	if uint32(l0) < uint32(H) {
		goto u
	}
	x = w
v:
	y = x << 3
	I = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176])))
	J = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177])))
	b = base.B2i32(uint32(I) <= uint32(l0)) & base.B2i32(uint32(l0) <= uint32(J))
a:
	return b
c:
	d = 0
	goto d
e:
	e = d
	goto f
g:
	f = e
	goto h
i:
	g = f
	goto j
k:
	h = g
	goto l
m:
	i = h
	goto n
o:
	j = i
	goto p
q:
	k = j
	goto r
s:
	l = k
	goto t
u:
	x = l
	goto v
}
func Fn11598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, r, e, f, s, t, g, h, u, i, v, j, k, C, d int32
	var l, w, D, x, n, y, E, F, G, H, I, J, o, z, p, A int32
	var q, c, K int32
	var L int64
	B = m.G0
	b = B - 16
	m.G0 = b
	if 67108863 < uint32(l0) {
		goto a
	}
	r = 1
	if uint32(r) < uint32(l0) {
		goto f
	}
	e = r
g:
	f = e << 6
	if 2147483585 <= uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(16))) {
		t = 28
		goto b
	}
	if uint32(f) <= 4294967168 {
		goto h
	}
	g = 48
c:
	if g != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto d
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = u
	v = h
	j = 12
	k = e
i:
	if i != k {
		o = v
		z = k
		goto e
	}
	C = m.G0
	d = C - 16
	m.G0 = d
	l = 4
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = w << 1
	if uint32(l) < uint32(x) {
		goto j
	}
	n = l
k:
	y = 64
	Fn11529(m, d+l, w, D, n, y, y)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E != 1 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, F, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11121(m, 776, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8571(m, 64, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = l0
	goto g
b:
	g = t
	goto c
n:
	if s != 0 {
		goto o
	}
	g = 48
	goto c
h:
	s = Fn12731(m, 64, f)
	a = m.M
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	t = 0
	goto b
p:
	c = Fn12723(m, 776)
	a = m.M
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+756)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+764)) = L
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = K
	m.G0 = b + 16
	return c
e:
	p = o + j
	A = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int64)(unsafe.Add(a, uint32(p+-8))) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(p+-12))) = uint8(A)
	q = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if e != q {
		i = q
		v = o
		j = j + 64
		k = z
		goto i
	}
	goto p
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	o = I
	z = J
	goto e
j:
	n = x
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	m.G0 = d + 16
	goto q
}
func Fn11600(m *base.Module, l0 int32) {
	a := m.M
	var av, B, C, D, b, aw, E, F, G, k, ax, H, ay, az, aA, aB int32
	var aC, t, aD, I, aE, u, aF, J, K, L, l, aG, N, aH, f, aI int32
	var O, aJ, aK, aL, aM, aN, d, aO, P, Q, R, n, aP, S, aQ, aR int32
	var aS, aT, aU, v, aV, T, aW, w, aX, U, V, W, o, aY, X, aZ int32
	var g, a0, Y, a1, e, a2, Z, aa, ab, p, a3, ac, a4, a5, a6, a7 int32
	var a8, x, a9, ad, ba, y, bb, ae, af, ag, q, bc, ah, bd, h, be int32
	var ai, aj, ak, c, bf, al, am, an, r, bg, ao, bh, bi, bj, bk, bl int32
	var z, bm, ap, bn, A, bo, aq, ar, as, s, bp, at, bq, i, br, au int32
	var bs, j int32
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch av {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	}
f:
	return
a:
	Fn12726(m, j)
	a = m.M
	goto f
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aj == 0 {
		goto u
	}
	ak = aj
	c = ai
v:
	Fn11599(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bf {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	}
g:
	br = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn12726(m, br)
	a = m.M
	au = ak + -1
	if au != 0 {
		ak = au
		c = c + 28
		goto v
	}
u:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bs == 0 {
		goto f
	}
	j = ai
	goto a
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Y == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a1 != 0 {
		Fn12726(m, Y)
		a = m.M
	}
C:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn11599(m, e)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch a2 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	}
h:
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn12726(m, be)
	a = m.M
	j = e
	goto a
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11599(m, d)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aO {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn12726(m, a0)
	a = m.M
	j = d
	goto a
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = aN
	goto a
o:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = aL
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto P
	}
	D = C
	b = B
Q:
	Fn11599(m, b)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aw {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	}
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Fn12726(m, aI)
	a = m.M
	O = D + -1
	if O != 0 {
		D = O
		b = b + 28
		goto Q
	}
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aJ == 0 {
		goto f
	}
	j = B
	goto a
b:
	Fn12725(m, f)
	a = m.M
	goto j
V:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		goto X
	}
	L = K
	l = J
Y:
	Fn11599(m, l)
	a = m.M
	Fn11600(m, l)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l+24)))
	Fn12725(m, aG)
	a = m.M
	N = L + -1
	if N != 0 {
		L = N
		l = l + 28
		goto Y
	}
X:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aH == 0 {
		goto j
	}
	f = J
	goto b
U:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aE == 0 {
		goto k
	}
	Fn12725(m, I)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11599(m, u)
	a = m.M
	Fn11600(m, u)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(u)+24))
	Fn12725(m, aF)
	a = m.M
	f = u
	goto b
T:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11599(m, t)
	a = m.M
	Fn11600(m, t)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(t)+24))
	Fn12725(m, aD)
	a = m.M
	f = t
	goto b
S:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aB == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aC
	goto b
R:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = aA
	goto b
W:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == 0 {
		goto Z
	}
	G = F
	k = E
aa:
	Fn11599(m, k)
	a = m.M
	Fn11600(m, k)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(k+24)))
	Fn12725(m, ax)
	a = m.M
	H = G + -1
	if H != 0 {
		G = H
		k = k + 28
		goto aa
	}
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay == 0 {
		goto j
	}
	f = E
	goto b
c:
	Fn12725(m, g)
	a = m.M
	goto i
N:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V == 0 {
		goto ab
	}
	W = V
	o = U
ac:
	Fn11599(m, o)
	a = m.M
	Fn11600(m, o)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(o+24)))
	Fn12725(m, aY)
	a = m.M
	X = W + -1
	if X != 0 {
		W = X
		o = o + 28
		goto ac
	}
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aZ == 0 {
		goto i
	}
	g = U
	goto c
M:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aW == 0 {
		goto l
	}
	Fn12725(m, T)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11599(m, w)
	a = m.M
	Fn11600(m, w)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(w)+24))
	Fn12725(m, aX)
	a = m.M
	g = w
	goto c
L:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn11599(m, v)
	a = m.M
	Fn11600(m, v)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(v)+24))
	Fn12725(m, aV)
	a = m.M
	g = v
	goto c
K:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = aU
	goto c
J:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aS
	goto c
O:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q == 0 {
		goto ad
	}
	R = Q
	n = P
ae:
	Fn11599(m, n)
	a = m.M
	Fn11600(m, n)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(n+24)))
	Fn12725(m, aP)
	a = m.M
	S = R + -1
	if S != 0 {
		R = S
		n = n + 28
		goto ae
	}
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ == 0 {
		goto i
	}
	g = P
	goto c
d:
	Fn12725(m, h)
	a = m.M
	goto h
H:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af == 0 {
		goto af
	}
	ag = af
	q = ae
ag:
	Fn11599(m, q)
	a = m.M
	Fn11600(m, q)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(q+24)))
	Fn12725(m, bc)
	a = m.M
	ah = ag + -1
	if ah != 0 {
		ag = ah
		q = q + 28
		goto ag
	}
af:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bd == 0 {
		goto h
	}
	h = ae
	goto d
G:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ba == 0 {
		goto m
	}
	Fn12725(m, ad)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn11599(m, y)
	a = m.M
	Fn11600(m, y)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(y)+24))
	Fn12725(m, bb)
	a = m.M
	h = y
	goto d
F:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11599(m, x)
	a = m.M
	Fn11600(m, x)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	Fn12725(m, a9)
	a = m.M
	h = x
	goto d
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = a8
	goto d
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = a6
	goto d
I:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa == 0 {
		goto ah
	}
	ab = aa
	p = Z
ai:
	Fn11599(m, p)
	a = m.M
	Fn11600(m, p)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	Fn12725(m, a3)
	a = m.M
	ac = ab + -1
	if ac != 0 {
		ab = ac
		p = p + 28
		goto ai
	}
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a4 == 0 {
		goto h
	}
	h = Z
	goto d
e:
	Fn12725(m, i)
	a = m.M
	goto g
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar == 0 {
		goto aj
	}
	as = ar
	s = aq
ak:
	Fn11599(m, s)
	a = m.M
	Fn11600(m, s)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(s+24)))
	Fn12725(m, bp)
	a = m.M
	at = as + -1
	if at != 0 {
		as = at
		s = s + 28
		goto ak
	}
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bq == 0 {
		goto g
	}
	i = aq
	goto e
z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bn == 0 {
		goto n
	}
	Fn12725(m, ap)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn11599(m, A)
	a = m.M
	Fn11600(m, A)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(A)+24))
	Fn12725(m, bo)
	a = m.M
	i = A
	goto e
y:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11599(m, z)
	a = m.M
	Fn11600(m, z)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(z)+24))
	Fn12725(m, bm)
	a = m.M
	i = z
	goto e
x:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = bl
	goto e
w:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bi == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bj
	goto e
B:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am == 0 {
		goto al
	}
	an = am
	r = al
am:
	Fn11599(m, r)
	a = m.M
	Fn11600(m, r)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r+24)))
	Fn12725(m, bg)
	a = m.M
	ao = an + -1
	if ao != 0 {
		an = ao
		r = r + 28
		goto am
	}
al:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bh == 0 {
		goto g
	}
	i = al
	goto e
}
func Fn11700(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, l, n, o, g, p, q, r, h, b, s, t, c, u, v int32
	var w, x, y, i, z, A, B, j, C, d, D, E, e, F, G, H int32
	var I, J int32
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1696))
	l = *(*int32)(unsafe.Add(a, uint32(k)+92))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1324)))
	if n == 2 {
		h = f
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+1312))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
		p = *(*int32)(unsafe.Add(a, uint32(g)+8))
		q = *(*int32)(unsafe.Add(a, uint32(g)+28))
		r = m.T0[q].(func(*base.Module, int32) int32)(m, o+(p+-1)&-8+8)
		a = m.M
		h = r
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1704))
	if b == 0 {
		i = f
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)+336))
		t = *(*int32)(unsafe.Add(a, uint32(b)+348))
		c = *(*int32)(unsafe.Add(a, uint32(b)+324))
		u = *(*int32)(unsafe.Add(a, uint32(c)+16))
		v = *(*int32)(unsafe.Add(a, uint32(c)+28))
		w = *(*int32)(unsafe.Add(a, uint32(c)+40))
		x = *(*int32)(unsafe.Add(a, uint32(c)+44))
		y = *(*int32)(unsafe.Add(a, uint32(b)+320))
		i = s*20 + t<<2 + u<<3 + v<<5 + w*12 + x + y + 392
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if z != -1 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+1412))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
		j = A<<2 + B<<3
	} else {
		j = 0
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if C != 1 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+1700))
		D = *(*int32)(unsafe.Add(a, uint32(d)+336))
		E = *(*int32)(unsafe.Add(a, uint32(d)+348))
		e = *(*int32)(unsafe.Add(a, uint32(d)+324))
		F = *(*int32)(unsafe.Add(a, uint32(e)+16))
		G = *(*int32)(unsafe.Add(a, uint32(e)+28))
		H = *(*int32)(unsafe.Add(a, uint32(e)+40))
		I = *(*int32)(unsafe.Add(a, uint32(e)+44))
		J = *(*int32)(unsafe.Add(a, uint32(d)+320))
		return l*52 + h + D*20 + E<<2 + F<<3 + G<<5 + H*12 + I + J + i + j + 444
	}
	Fn8594(m, 19779544, 81, 19773804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, d, i, e, n, j, o, g, p, q, r, h, s int32
	var t, u, v, w, x, y, c int32
	var z int64
	k = m.G0
	b = k - 32
	m.G0 = b
	f = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != f {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	j = l0 + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	g = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if p != 0 {
		c = g
		goto a
	}
	q = Fn11734(m, j, l1)
	a = m.M
	if q == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20102543, 4)
	a = m.M
	c = y
	goto a
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = u
	goto a
d:
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	s = Fn11734(m, j, b+16)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	t = Fn9216(m, b, 19630309, 2)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn11763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, d, i, e, n, j, o, g, p, q, r, h, s int32
	var t, u, v, w, x, y, c int32
	var z int64
	k = m.G0
	b = k - 32
	m.G0 = b
	f = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != f {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	j = l0 + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	g = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if p != 0 {
		c = g
		goto a
	}
	q = Fn11764(m, j, l1)
	a = m.M
	if q == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20102543, 4)
	a = m.M
	c = y
	goto a
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = u
	goto a
d:
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	s = Fn11764(m, j, b+16)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	t = Fn9216(m, b, 19630309, 2)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn11771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, h, d, i, e, l, n, f, o, p, q, g, r, s int32
	var t, u, v, w, x, c int32
	var y int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == -1 {
		goto c
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if l != 0 {
		c = h
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	f = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
	p = Fn11772(m, l0, l1)
	a = m.M
	if p == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20102543, 4)
	a = m.M
	c = x
	goto a
b:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = t
	goto a
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	r = Fn11772(m, l0, b+16)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9216(m, b, 19630309, 2)
	a = m.M
	if s != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, d, k, v, l, w, x, y, z, n, A, o, f, g, B, b int32
	var C, p, h, D, c, E, e, F int32
	var i, q, r, G, j, s, t int64
	u = m.G0
	d = u - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	Fn11031(m, d, l1, l2, l5, l4)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 1 {
		p = 0
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = G
	p = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = d + 32
	return
f:
	E = m.G0
	e = E - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = 19766632
	D = m.G0
	c = D - 32
	m.G0 = c
	if uint32(l3) < uint32(l4) {
		goto g
	}
	if uint32(l3) < uint32(l5) {
		goto h
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto a
d:
	f = 0
	g = 19766648
	B = m.G0
	b = B - 32
	m.G0 = b
	if uint32(l3) < uint32(f) {
		goto k
	}
	if uint32(l3) < uint32(l5) {
		goto l
	}
	i = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(f) <= uint32(l5) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(l5) < uint32(l4) {
		goto b
	}
	if uint32(l3) < uint32(l5) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if !(uint32(v) <= uint32(l5-l4)) {
		Fn11031(m, d, l1, l2, l5, l4)
		a = m.M
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32))(m, d+16, k+(w+-1)&-8+8, l2+l4, l2+l5)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y != 1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	n = z - l2
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = A - l2
	if uint32(o) < uint32(n) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	r = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	q = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	t = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, b, J, f, K, i, ak, al, k, am, an, c, l, L, g, N int32
	var O, P, ao, n, o, Q, ap, p, R, aq, ar, q, r, S, as, s int32
	var T, at, au, t, u, U, av, v, V, aw, w, ax, ay, az, aA, x int32
	var W, j, aB, d, y, X, h, Y, Z, aa, aC, z, A, ab, aD, B int32
	var ac, aE, aF, C, D, ad, aG, E, ae, aH, aI, F, G, af, aJ, H int32
	var ag, aK, I, aL, aM, aN, aO, ah, ai, aP, e int32
	var aQ int64
	aj = m.G0
	b = aj - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	J = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ak = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19776250, 6)
	a = m.M
	if ak != 0 {
		e = J
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if al&128 != 0 {
		goto d
	}
	k = 1
	am = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, k)
	a = m.M
	if am != 0 {
		e = k
		goto a
	}
	an = m.G0
	c = an - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto e
	}
	if L&67108864 != 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(g) < 10 {
		n = 3
		o = g
		goto g
	}
	N = 1
	O = 100
	P = base.I32_div_u_s(g, O)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32((g-P*O)&255<<(uint(N)%32))+uint32(_consts[178]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ao)
	n = N
	o = P
g:
	if g == 0 {
		goto h
	}
	if o == 0 {
		p = n
		goto i
	}
h:
	Q = n + -1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[179]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+Q))) = uint8(ap)
	p = Q
i:
	R = 1
	aq = Fn9165(m, l1, R, R, 0, c+11+p, p^3)
	a = m.M
	w = aq
b:
	m.G0 = c + 16
	if w != 0 {
		e = k
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ah = ax
	ai = az
j:
	aP = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19775928, 1)
	a = m.M
	e = aP
a:
	m.G0 = b + 48
	return e
d:
	aA = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if aA != 0 {
		e = J
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	W = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + W
	j = b + 32
	aB = m.G0
	d = aB - W
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if X&33554432 != 0 {
		goto k
	}
	if X&67108864 != 0 {
		goto l
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(h) < 10 {
		z = 3
		A = h
		goto m
	}
	Y = 1
	Z = 100
	aa = base.I32_div_u_s(h, Z)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32((h-aa*Z)&255<<(uint(Y)%32))+uint32(_consts[178]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aC)
	z = Y
	A = aa
m:
	if h == 0 {
		goto n
	}
	if A == 0 {
		B = z
		goto o
	}
n:
	ab = z + -1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[179]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+ab))) = uint8(aD)
	B = ab
o:
	ac = 1
	aE = Fn9165(m, j, ac, ac, 0, d+11+B, B^3)
	a = m.M
	I = aE
c:
	m.G0 = d + 16
	if I != 0 {
		e = x
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aL, 19630309, 2)
	a = m.M
	if aO != 0 {
		e = x
		goto a
	}
	ah = f
	ai = i
	goto j
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	t = 3
	u = au
p:
	U = 15
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u&U)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+t+-2))) = uint8(av)
	v = t + -1
	V = int32(uint32(u)>>4) & U
	if V != 0 {
		t = v
		u = V
		goto p
	}
	aw = Fn9165(m, l1, 1, 20106596, 2, c+14+v+-1, 3-v)
	a = m.M
	w = aw
	goto b
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = 3
	r = ar
q:
	S = 15
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r&S)+uint32(_consts[174]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+q+-2))) = uint8(as)
	s = q + -1
	T = int32(uint32(r)>>4) & S
	if T != 0 {
		q = s
		r = T
		goto q
	}
	at = Fn9165(m, l1, 1, 20106596, 2, c+9+s+-1, 3-s)
	a = m.M
	w = at
	goto b
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	F = 3
	G = aI
r:
	af = 15
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G&af)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+F+-2))) = uint8(aJ)
	H = F + -1
	ag = int32(uint32(G)>>4) & af
	if ag != 0 {
		F = H
		G = ag
		goto r
	}
	aK = Fn9165(m, j, 1, 20106596, 2, d+14+H+-1, 3-H)
	a = m.M
	I = aK
	goto c
k:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	C = 3
	D = aF
s:
	ad = 15
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D&ad)+uint32(_consts[174]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+C+-2))) = uint8(aG)
	E = C + -1
	ae = int32(uint32(D)>>4) & ad
	if ae != 0 {
		C = E
		D = ae
		goto s
	}
	aH = Fn9165(m, j, 1, 20106596, 2, d+9+E+-1, 3-E)
	a = m.M
	I = aH
	goto c
}
func Fn11981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, i, d, f, e, l, n, g, o, p, q, r, s, h int32
	var t, u, v, w, x, y, z, A, B, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if l != 0 {
		c = i
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	g = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if o != 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = Fn9162(m, p+8, q, d, f)
	a = m.M
	if r == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 20102543, 4)
	a = m.M
	c = B
	goto a
b:
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = x
	goto a
d:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if s != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	v = Fn9162(m, t+8, u, b, 19630584)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	w = Fn9216(m, b, 19630309, 2)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn12161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, d, f, q, r, h, k, l, s, i, e, t, j, u, n int32
	var o, v, g, w, c, x int32
	var y, z, A, B, C, D int64
	p = m.G0
	b = p - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 2147483647 <= uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+44))
	r = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h = q * 152
b:
	if h == 0 {
		goto c
	}
	k = h + -152
	l = r + k
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s == -2 {
		h = k
		goto b
	}
	i = l + 88
	y = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto d
	}
	n = f
	o = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	m.G0 = b + 32
	return
f:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 59
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19779796
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19779828
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G0
	g = v - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(4938))<<32 | base.I64_extend_i32_u(g+15)
	Fn8594(m, 16780778, g, 19779780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = Fn12723(m, e)
	a = m.M
	if j == 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
	base.MemoryCopy(m, j, t, e)
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	n = u + -1
	o = j
	goto e
}
func Fn12256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, g, o, p, h, d, q, e, A, c, i, r, s int32
	var B, t, j, u, k, C, D, E, F, l, G, n, H, v, I, f int32
	var J int32
	var w, K, L int64
	_ = H
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if h&1 == g {
		goto d
	}
	d = int32(uint32(h) >> 1)
	if d == 0 {
		n = g
		goto a
	}
	q = 16
	e = b + q
	A = m.G0
	c = A - q
	m.G0 = c
	i = d + 0
	if uint32(d) <= uint32(i) {
		goto e
	}
	r = 0
	Fn8633(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	f = Fn12723(m, 12)
	a = m.M
	if f != 0 {
		goto f
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	goto b
d:
	H = Fn8682(m, b+16, 20103560, p, h)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n + d
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		n = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, G+l, p, d)
	n = l
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = s << 1
	if uint32(i) < uint32(t) {
		goto h
	}
	j = i
i:
	u = 8
	if uint32(u) < uint32(j) {
		goto j
	}
	k = u
k:
	Fn12224(m, c+4, s, B, k)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, D, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = t
	goto i
j:
	k = j
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	m.G0 = c + 16
	goto g
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20104952
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 32
	return
}
func Fn12443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, d, ai, aj, h, B, ak, al, C, i, am, an, ao, ap, D, e int32
	var aq, E, F, ar, j, s, k, G, H, b, as, o, at, p, au, I int32
	var q, av, t, f, J, K, L, N, u, O, P, Q, v, R, S, aw int32
	var l, c, T, w, x, y, U, V, W, X, Y, z, r, ax, Z, aa int32
	var ay, ab, ac, az, n, g, ad, ae, A, af, ag int32
	ah = m.G0
	d = ah - 16
	m.G0 = d
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if ai&1 != 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if aj&1 != 0 {
		goto d
	}
	h = 3
i:
	B = Fn12352(m, h, d+8)
	a = m.M
	if B == 0 {
		goto j
	}
	if B != 8 {
		goto e
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, _consts[180])) = uint8(ak)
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
	F = *(*int32)(unsafe.Add(a, _consts[181]))
	if F == E {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, _consts[182]))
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
	*(*int32)(unsafe.Add(a, _consts[91])) = 44
	return -1
h:
	Fn12315(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn12315(m, 71)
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
	i = Fn12722(m, C+1)
	a = m.M
	if i == 0 {
		goto h
	}
	am = Fn12353(m, h, i, C)
	a = m.M
	if am != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(i+an))) = uint8(ao)
	ap = Fn12441(m, h, i)
	a = m.M
	Fn12725(m, i)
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
	ag = 17022416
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
func Fn12524(m *base.Module, l0 int64, l1 int32) int64 {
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
func Fn12568(m *base.Module, l0 float64) float64 {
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
				g = Fn12569(m, b, l0)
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
func Fn12605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = *(*int32)(unsafe.Add(b, _consts[183]))
	if e != 0 {
		g = e
		goto c
	}
	f = 20540192
	*(*int32)(unsafe.Add(b, _consts[183])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[91])) = 25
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
	*(*int32)(unsafe.Add(b, _consts[91])) = 25
	goto f
}
func Fn12694(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn12678(m, l0, h)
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
	aj = Fn12696(m, b, l1)
	a = m.M
	d = aj
	goto a
p:
	Z = f + -3
	goto q
}
