//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91"
	"math"
	"unsafe"
)

func Fn100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, y, q, z, k, A, B, C, D, af, E, F, ag, G, r, s int32
	var H, I, J, ah, K, g, ai, aj, t, ak, u, b, al, h, L, am int32
	var N, c, an, v, i, O, P, w, d, ao, l, n, Q, R, e, S int32
	var T, U, ap, V, W, aq, ar, as, at, au, o, X, x, Y, Z, av int32
	var aa, aw, ax, p, ab, ay, ac, f, az, ad, ae int32
	_, _, _, _, _ = aj, ak, al, an, az
	if l1 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q = 0
	if j == 1 {
		H = q
		I = q
		goto g
	}
	z = 0
	k = y
	A = z
	B = z
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D == C {
		E = C
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	E = af
i:
	F = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if F != 0 {
		goto j
	}
	G = 0
k:
	r = G + (E + A)
	s = B + 2
	if j&2147483646 != s {
		k = k + 8
		A = r
		B = s
		goto h
	}
	if j&1 == 0 {
		g = r
		goto l
	}
	H = r
	I = s
g:
	J = *(*int32)(unsafe.Add(a, uint32(y+I<<2)))
	if J == 0 {
		K = q
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ah
m:
	g = K + H
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(g) < 1073741825 {
		goto n
	}
	aj = Fn4137(m)
	a = m.M
	h = 0
a:
	if h != 0 {
		i = h
		goto c
	}
	return 0
d:
	return ae
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ac = 12
	f = Fn4698(m, ay, ac)
	a = m.M
	if f != 0 {
		goto o
	}
	az = Fn4137(m)
	a = m.M
	ad = 0
p:
	ae = ad
	goto d
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 <= O {
		goto q
	}
	return i
f:
	L = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = 12
	c = Fn4698(m, am, N)
	a = m.M
	if c != 0 {
		goto r
	}
	an = Fn4137(m)
	a = m.M
	v = 0
s:
	if v == 0 {
		ae = L
		goto d
	}
	i = v
	goto c
j:
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ag
	goto k
n:
	if g != 0 {
		goto t
	}
	t = 0
u:
	if !(uint32(t) < 4294967284) {
		ak = Fn4137(m)
		a = m.M
		h = 0
		goto a
	}
	u = t + 12
	b = Fn4698(m, ai, u)
	a = m.M
	if b != 0 {
		goto v
	}
	al = Fn4137(m)
	a = m.M
	h = 0
	goto a
t:
	t = g<<2 + -4
	goto u
v:
	if u == 0 {
		goto w
	}
	base.MemoryFill(m, b, int32(0), u)
w:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b
	goto a
r:
	base.MemoryFill(m, c, int32(0), N)
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	v = c
	goto s
q:
	P = 0
	w = P
	d = P
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = *(*int32)(unsafe.Add(a, uint32(ao+w<<2)))
	if l == 0 {
		p = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < 1 {
		p = d
		goto b
	}
	if n == 1 {
		x = d
		Y = 0
		goto y
	}
	Q = d << 2
	R = 0
	e = 4
	S = R
z:
	T = 4
	U = i + T
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	V = -4
	W = l + T
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+e+V)))
	*(*int32)(unsafe.Add(a, uint32(ap+Q+e+V))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	au = *(*int32)(unsafe.Add(a, uint32(at+e)))
	*(*int32)(unsafe.Add(a, uint32(as+Q+e))) = au
	o = S + -2
	if R-n&2147483646 != o {
		e = e + 8
		S = o
		goto z
	}
	X = d - o
	if n&1 == 0 {
		p = X
		goto b
	}
	x = X
	Y = 0 - o
y:
	Z = 4
	av = *(*int32)(unsafe.Add(a, uint32(i+Z)))
	aa = 2
	aw = *(*int32)(unsafe.Add(a, uint32(l+Z)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+Y<<(uint(aa)%32))))
	*(*int32)(unsafe.Add(a, uint32(av+x<<(uint(aa)%32)))) = ax
	p = x + 1
b:
	ab = w + 1
	if ab != O {
		w = ab
		d = p
		goto x
	}
	return i
o:
	base.MemoryFill(m, f, int32(0), ac)
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ad = f
	goto p
}
func Fn208(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, b, g, C, D, aO, E, F, G, H, aP, aQ, I, c, aR int32
	var aS, aT, n, aU, J, aV, K, L, N, aW, aX, aY, o, aZ, O, a0 int32
	var P, h, a1, a2, Q, a3, R, a4, S, T, a5, U, p, d, i, V int32
	var W, a6, X, Y, Z, aa, a7, a8, ab, a9, ba, bb, q, bc, ac, bd int32
	var ad, ae, af, be, bf, bg, r, bh, ag, bi, ah, ai, aj, bj, bk, bl int32
	var s, bm, ak, bn, al, am, an, bo, bp, bq, t, br, ao, bs, ap, aq int32
	var ar, bt, bu, bv, u, bw, as, bx, at, au, e, av, aw, by, j, bz int32
	var bA, ax, v, bB, ay, bC, bD, f, az, w, x, aA, bE, k, bF, bG int32
	var bH, aB, aC, bI, aD, bJ, aE, bK, aF, aG, bL, aH, bM, bN, aI, aJ int32
	var bO, bP, bQ, y, bR, aK, bS, aL, z, l, bT, aM, aN int32
	_, _ = bB, bI
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		goto b
	}
	I = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != aR {
		n = c
		goto m
	}
	aS = Fn64(m, l0)
	a = m.M
	if aS < 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aT
m:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aU+n<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if aV != 4 {
		K = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	K = J
o:
	L = K
p:
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != aW {
		o = N
		goto q
	}
	aX = Fn64(m, l0)
	a = m.M
	if aX < 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = aY
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aZ+o<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a0 != 57 {
		P = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	P = O
s:
	h = P
t:
	if h == 0 {
		goto c
	}
	a1 = Fn66(m, 1, 18, l0)
	a = m.M
	if a1 == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		l = h
		goto d
	}
	Q = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if R == Q {
		S = Q
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = a4
u:
	if S == 0 {
		l = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	l = 0
d:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aM = l
	aN = bT
v:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aN + -1
	return aM
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aP, 16915269)
	a = m.M
	goto g
l:
	g = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(b+788)))
	D = 8192
	if uint32(C+D) < uint32(g) {
		H = 0
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if aO != 0 {
		F = 1
		G = C
		goto x
	}
	Fn3722(m, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b+788)))
	F = base.B2i32(uint32(g) <= uint32(E+D))
	G = E
x:
	H = F & base.B2i32(uint32(G+-16384) <= uint32(g))
w:
	m.G0 = g
	if H == 0 {
		goto g
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if a5 == 0 {
		aI = T
		goto h
	}
	U = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	if T != 0 {
		aM = 0
		aN = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = p + 1
	if p == 4000 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto y
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto t
h:
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aJ != bO {
		y = aJ
		goto z
	}
	bP = Fn64(m, l0)
	a = m.M
	if bP < 0 {
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = bQ
z:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(bR+y<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bS != 57 {
		aL = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	aL = aK
B:
	z = aL
C:
	if z != 0 {
		l = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto b
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != a9 {
		q = ab
		goto D
	}
	ba = Fn64(m, l0)
	a = m.M
	if ba < 0 {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = bb
D:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(bc+q<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bd != 57 {
		ad = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	ad = ac
F:
	ae = ad
G:
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != be {
		r = af
		goto H
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bg
H:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(bh+r<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bi != 4 {
		ah = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ah = ag
J:
	ai = ah
K:
	if ai == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj != bj {
		s = aj
		goto L
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto M
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = bl
L:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bm+s<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bn != 57 {
		al = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	al = ak
N:
	am = al
O:
	if am == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if an != bo {
		t = an
		goto P
	}
	bp = Fn64(m, l0)
	a = m.M
	if bp < 0 {
		goto Q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bq
P:
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(br+t<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bs != 4 {
		ap = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ap = ao
R:
	aq = ap
S:
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != bt {
		u = ar
		goto T
	}
	bu = Fn64(m, l0)
	a = m.M
	if bu < 0 {
		goto U
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bv
T:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bw+u<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	if bx != 5 {
		at = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	at = as
V:
	au = at
W:
	if au == 0 {
		goto a
	}
	e = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = 16906102
	by = m.G0
	j = by - 16
	m.G0 = j
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz == e {
		goto X
	}
	bA = Fn4117(m)
	a = m.M
	if bA != 0 {
		goto k
	}
X:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	v = 0
	bB = Fn89(m, l0, av, v, v, v, -1, aw, e)
	a = m.M
k:
	m.G0 = j + 16
	aD = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*int32)(unsafe.Add(a, uint32(bJ+88)))
	if aE == aD {
		aF = aD
		goto Z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = bK
Z:
	if aF == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	aG = l0 + 88
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL + -1
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	bN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aI = bN
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a7, 16915269)
	a = m.M
	goto j
y:
	i = m.G0
	V = *(*int32)(unsafe.Add(a, uint32(d+788)))
	W = 8192
	if uint32(V+W) < uint32(i) {
		aa = 0
		goto ac
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if a6 != 0 {
		Y = 1
		Z = V
		goto ad
	}
	Fn3722(m, d)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d+788)))
	Y = base.B2i32(uint32(i) <= uint32(X+W))
	Z = X
ad:
	aa = Y & base.B2i32(uint32(Z+-16384) <= uint32(i))
ac:
	m.G0 = i
	if aa == 0 {
		goto j
	}
	goto i
aa:
	aH = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bM + -1
	goto ab
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ae = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ai = 0
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = 0
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto W
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ay != 0 {
		f = ay
		goto ae
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+(ax+-1)<<2)))
	f = bD
ae:
	az = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if az != -1 {
		goto af
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != aA {
		goto ag
	}
	k = 0
e:
	bF = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	bG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aB = bF + 1
	if aB != 0 {
		goto ah
	}
	aC = -1
ai:
	bI = Fn89(m, l0, av, bG, k, bH, aC, aw, e)
	a = m.M
	goto k
af:
	k = az + 1
	goto e
ag:
	if aA == 0 {
		k = x - 0
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w+2708)))
	k = x - bE
	goto e
ah:
	aC = aB
	goto ai
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto C
}
func Fn352(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, D, h, n, E, F, aA, G, H, I, J, aB, i, aC, o, aD int32
	var aE, aF, aG, K, L, N, p, O, aH, aI, aJ, q, aK, P, aL, Q int32
	var R, S, aM, aN, aO, r, aP, e, aQ, aR, T, U, aS, aT, V, aU int32
	var aV, aW, aX, W, j, X, aY, Y, s, aZ, t, Z, u, aa, ab, k int32
	var ac, ad, a0, a1, a2, a3, a4, a5, a6, c, f, a7, ae, a8, af, a9 int32
	var ag, ba, v, ah, bb, bc, bd, w, be, ai, bf, aj, ak, x, al, bg int32
	var bh, bi, y, bj, am, bk, an, ao, ap, bl, aq, z, bm, A, ar, B int32
	var as, at, l, au, bn, bo, bp, bq, br, bs, bt, d, av, g, bu, aw int32
	var bv, ax, bw, ay, b, az, bx int32
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto m
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		b = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != aD {
		goto i
	}
	aE = Fn64(m, l0)
	a = m.M
	if -1 < aE {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = i
a:
	az = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx + -1
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aB, 16915269)
	a = m.M
	goto h
m:
	n = m.G0
	E = *(*int32)(unsafe.Add(a, uint32(h+788)))
	F = 8192
	if uint32(E+F) < uint32(n) {
		J = 0
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aA != 0 {
		H = 1
		I = E
		goto p
	}
	Fn3722(m, h)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = base.B2i32(uint32(n) <= uint32(G+F))
	I = G
p:
	J = H & base.B2i32(uint32(I+-16384) <= uint32(n))
o:
	m.G0 = n
	if J == 0 {
		goto h
	}
	goto g
i:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aG+o<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(K+16)))
	N = *(*int32)(unsafe.Add(a, uint32(K+12)))
	p = Fn264(m, l0)
	a = m.M
	if p == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != aH {
		q = O
		goto q
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aJ
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aK+q<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if aL != 23 {
		Q = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	Q = P
s:
	R = Q
t:
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aM {
		r = S
		goto u
	}
	aN = Fn64(m, l0)
	a = m.M
	if aN < 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aO
u:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(aP+r<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ != 1 {
		W = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	T = Fn759(m, aR)
	a = m.M
	if T != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
d:
	if j == 0 {
		goto c
	}
	X = 0
	aY = Fn66(m, X, 22, l0)
	a = m.M
	if aY == X {
		goto c
	}
	Y = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s+-1 < Y {
		k = Y
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = s<<2 + aZ + -4
	Z = s
x:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aa+-4) < 3 {
		goto y
	}
	if aa != 0 {
		k = u
		goto k
	}
y:
	ab = Z + -1
	if 0 < ab {
		t = t + -4
		Z = ab
		goto x
	}
	k = u
k:
	if k != 0 {
		goto z
	}
	b = 0
	goto a
n:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		b = i
		goto a
	}
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba != 0 {
		b = i
		goto a
	}
	v = Fn264(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ah != bb {
		w = ah
		goto A
	}
	bc = Fn64(m, l0)
	a = m.M
	if bc < 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bd
A:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(be+w<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bf != 9 {
		aj = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	aj = ai
C:
	ak = aj
D:
	if ak == 0 {
		goto b
	}
	x = Fn239(m, l0)
	a = m.M
	if x == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al != bg {
		y = al
		goto E
	}
	bh = Fn64(m, l0)
	a = m.M
	if bh < 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = bi
E:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bj+y<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	if bk != 10 {
		an = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	an = am
G:
	ao = an
H:
	if ao == 0 {
		goto b
	}
	ap = 0
	bl = Fn66(m, ap, 22, l0)
	a = m.M
	if bl == ap {
		goto b
	}
	aq = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z+-1 < aq {
		l = aq
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = z<<2 + bm + -4
	ar = z
I:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(as+-4) < 3 {
		goto J
	}
	if as != 0 {
		l = B
		goto l
	}
J:
	at = ar + -1
	if 0 < at {
		A = A + -4
		ar = at
		goto I
	}
	l = B
l:
	if l != 0 {
		goto K
	}
	b = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto d
j:
	j = W
	goto d
w:
	U = Fn75(m, l0, T)
	a = m.M
	if U == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		j = 0
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	V = 20
	aU = *(*int32)(unsafe.Add(a, uint32(e+V)))
	aV = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	aX = Fn3510(m, U, 1, aS, aT, aU, aV, aW)
	a = m.M
	W = aX
	goto j
z:
	ac = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ad = 20
	a0 = *(*int32)(unsafe.Add(a, uint32(k+ad)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	if p != 0 {
		goto L
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a4, 16913400)
	a = m.M
	f = a3
e:
	if f == 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		b = f
		goto a
	}
M:
	ae = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if af == ae {
		ag = ae
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = a9
N:
	if ag == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
L:
	if ac == 0 {
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, a6, 16913361)
		a = m.M
		f = a5
		goto e
	}
	c = Fn4698(m, a2, 36)
	a = m.M
	if c == 0 {
		f = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	*(*int32)(unsafe.Add(a, uint32(c+32))) = a1
	*(*int32)(unsafe.Add(a, uint32(c+28))) = a0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = L
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 2
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(c+4))) = p
	f = c
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	b = i
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ao = 0
	goto H
K:
	au = 20
	bn = *(*int32)(unsafe.Add(a, uint32(l+au)))
	bo = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if v != 0 {
		goto O
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, br, 16789993)
	a = m.M
	g = bq
f:
	if g == 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu == 0 {
		b = g
		goto a
	}
P:
	aw = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*int32)(unsafe.Add(a, uint32(bv+88)))
	if ax == aw {
		ay = aw
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = bw
Q:
	if ay == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
O:
	if x == 0 {
		bs = 0
		bt = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, bt, 16790033)
		a = m.M
		g = bs
		goto f
	}
	d = Fn4698(m, bp, 36)
	a = m.M
	if d == 0 {
		g = 0
		goto f
	}
	av = 24
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	*(*int32)(unsafe.Add(a, uint32(d+32))) = bo
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bn
	*(*int32)(unsafe.Add(a, uint32(d+av))) = L
	*(*int32)(unsafe.Add(a, uint32(d+20))) = N
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 2
	*(*int32)(unsafe.Add(a, uint32(d+8))) = x
	*(*int32)(unsafe.Add(a, uint32(d+4))) = v
	g = d
	goto f
}
func Fn361(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, f, i, C, D, av, E, F, G, H, aw, ax, c, ay, az int32
	var aA, aB, I, aC, J, aD, K, aE, aF, aG, n, aH, L, aI, N, O int32
	var o, P, Q, aJ, aK, aL, p, aM, aN, aO, aP, R, S, aQ, aR, aS int32
	var q, aT, T, aU, U, V, aV, W, aW, X, aX, Y, aY, Z, aZ, a0 int32
	var aa, a1, a2, a3, r, a4, ab, a5, ac, ad, ae, s, a6, t, af, u int32
	var ag, ah, g, ai, a7, a8, a9, j, e, ba, bb, aj, ak, bc, k, v int32
	var bd, h, be, bf, al, bg, am, bh, an, bi, bj, ao, ap, bk, bl, w int32
	var bm, aq, ar, bn, bo, bp, x, bq, y, br, bs, bt, z, l, bu, bv int32
	var bw, as, bx, b, at, by, d, au, bz int32
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != ay {
		goto i
	}
	az = Fn64(m, l0)
	a = m.M
	if -1 < az {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	d = 0
c:
	au = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bz + -1
	return d
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aw, 16915269)
	a = m.M
	goto h
l:
	i = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(f+788)))
	D = 8192
	if uint32(C+D) < uint32(i) {
		H = 0
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if av != 0 {
		F = 1
		G = C
		goto o
	}
	Fn3722(m, f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f+788)))
	F = base.B2i32(uint32(i) <= uint32(E+D))
	G = E
o:
	H = F & base.B2i32(uint32(G+-16384) <= uint32(i))
n:
	m.G0 = i
	if H == 0 {
		goto h
	}
	goto g
i:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(aB+c<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(I+16)))
	J = 12
	aD = *(*int32)(unsafe.Add(a, uint32(I+J)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if K != aE {
		n = K
		goto p
	}
	aF = Fn64(m, l0)
	a = m.M
	if aF < 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aG
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aH+n<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if aI != 7 {
		N = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	N = L
r:
	O = N
s:
	if O == 0 {
		goto e
	}
	o = Fn366(m, l0)
	a = m.M
	if o == 0 {
		goto e
	}
	P = 12
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	if Q != aJ {
		p = Q
		goto t
	}
	aK = Fn64(m, l0)
	a = m.M
	if aK < 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aL
t:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+p<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != P {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
j:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto a
	}
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto a
	}
	Z = Fn366(m, l0)
	a = m.M
	if Z == 0 {
		goto w
	}
	aZ = Fn68(m, 0, 6, l0, 12)
	a = m.M
	if aZ != 0 {
		d = Z
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != a1 {
		r = aa
		goto x
	}
	a2 = Fn64(m, l0)
	a = m.M
	if a2 < 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = a3
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(a4+r<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a5 != 16 {
		ac = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ac = ab
z:
	ad = ac
A:
	if ad == 0 {
		goto B
	}
	ae = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s+-1 < ae {
		g = ae
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = s<<2 + a6 + -4
	af = s
C:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ag+-4) < 3 {
		goto D
	}
	if ag != 0 {
		g = u
		goto k
	}
D:
	ah = af + -1
	if 0 < ah {
		t = t + -4
		af = ah
		goto C
	}
	g = u
k:
	if g == 0 {
		goto a
	}
	ai = 20
	a7 = *(*int32)(unsafe.Add(a, uint32(g+ai)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	j = 0
	e = Fn3211(m, 17022690)
	a = m.M
	if e == j {
		k = j
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bb = Fn4699(m, ba, e)
	a = m.M
	if -1 < bb {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		k = j
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		k = j
		goto d
	}
	Fn2144(m, e)
	a = m.M
	v = 0
F:
	if v != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
G:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3603(m, 1, bd)
	a = m.M
	if h == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
H:
	if h == 0 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == 0 {
		d = h
		goto c
	}
I:
	al = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(bg+88)))
	if am == al {
		an = al
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = bh
J:
	if an == 0 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	O = 0
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
v:
	R = 8
	S = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aQ {
		q = S
		goto K
	}
	aR = Fn64(m, l0)
	a = m.M
	if aR < 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aS
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aT+q<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if aU != R {
		U = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	U = T
M:
	V = U
N:
	if V == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV == 0 {
		d = o
		goto c
	}
	W = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if X == W {
		Y = W
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aX
O:
	if Y == 0 {
		d = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto N
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	bi = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bi == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj != 0 {
		goto a
	}
	ao = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	if ap == 4000 {
		goto P
	}
	bk = Fn4805(m)
	a = m.M
	bl = Fn3721(m, bk, 1)
	a = m.M
	if bl == 0 {
		goto Q
	}
P:
	Fn95(m, l0)
	a = m.M
Q:
	w = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bm != 0 {
		b = w
		goto b
	}
	aq = l0 + 8
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	bn = Fn366(m, l0)
	a = m.M
	if bn == 0 {
		goto f
	}
	bo = Fn70(m, l0, 12)
	a = m.M
	if bo == 0 {
		goto f
	}
	bp = Fn70(m, l0, 4)
	a = m.M
	if bp == 0 {
		goto f
	}
	x = 0
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	y = Fn88(m, l0, bq, x, 16842495, x)
	a = m.M
	if y == x {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if br == 0 {
		b = y
		goto b
	}
R:
	bs = Fn4117(m)
	a = m.M
	if bs == 0 {
		b = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
b:
	at = l0 + 88
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = by + -1
	if b != 0 {
		d = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = 0
	goto A
d:
	v = k
	goto F
E:
	bc = Fn3519(m, e, 0, aD, aC, a7, a8, a9)
	a = m.M
	k = bc
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		b = w
		goto b
	}
	z = Fn70(m, l0, 4)
	a = m.M
	if z == 0 {
		goto S
	}
	l = 0
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(z+16)))
	as = -5
	Fn198(m, l0, bu, bv, bw, as, as, 17042476, l)
	a = m.M
	bx = Fn4117(m)
	a = m.M
	if bx == l {
		b = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = l
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ar
	b = w
	goto b
}
func Fn395(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, e, k, x, y, ap, z, A, B, C, aq, f, ar, n, as int32
	var at, au, av, D, aw, E, ax, F, ay, az, aA, o, aB, d, aC, aD int32
	var G, H, aE, aF, I, aG, aH, aI, aJ, J, g, K, L, h, l, N int32
	var O, aK, P, Q, R, S, aL, aM, T, p, aN, aO, aP, q, aQ, U int32
	var aR, V, W, r, aS, X, aT, Y, aU, Z, aV, aa, ab, aW, ac, ad int32
	var aX, aY, ae, af, s, aZ, t, ag, u, ah, ai, i, aj, ak, a0, a1 int32
	var a2, a3, a4, b, j, a5, al, a6, am, a7, an, c, ao, a8 int32
	v = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	if w == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != as {
		goto f
	}
	at = Fn64(m, l0)
	a = m.M
	if -1 < at {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
a:
	ao = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a8 + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aq, 16915269)
	a = m.M
	goto e
o:
	k = m.G0
	x = *(*int32)(unsafe.Add(a, uint32(e+788)))
	y = 8192
	if uint32(x+y) < uint32(k) {
		C = 0
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ap != 0 {
		A = 1
		B = x
		goto r
	}
	Fn3722(m, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e+788)))
	A = base.B2i32(uint32(k) <= uint32(z+y))
	B = z
r:
	C = A & base.B2i32(uint32(B+-16384) <= uint32(k))
q:
	m.G0 = k
	if C == 0 {
		goto e
	}
	goto d
f:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(av+n<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+16)))
	E = 12
	ax = *(*int32)(unsafe.Add(a, uint32(D+E)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	if F != ay {
		o = F
		goto s
	}
	az = Fn64(m, l0)
	a = m.M
	if az < 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = aA
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(aB+o<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC != 1 {
		J = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	aD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	G = Fn759(m, aD)
	a = m.M
	if G != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
b:
	if g == 0 {
		goto c
	}
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if au != 0 {
		c = f
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	c = f
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto b
g:
	g = J
	goto b
u:
	H = Fn75(m, l0, G)
	a = m.M
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = 20
	aG = *(*int32)(unsafe.Add(a, uint32(d+I)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	aJ = Fn3510(m, H, 1, aE, aF, aG, aH, aI)
	a = m.M
	J = aJ
	goto g
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		goto j
	}
	T = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != aN {
		q = p
		goto w
	}
	aO = Fn64(m, l0)
	a = m.M
	if aO < 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aP
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aQ+q<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if aR != 11 {
		V = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	V = U
y:
	W = V
z:
	if W == 0 {
		goto k
	}
	r = Fn165(m, l0)
	a = m.M
	if r == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto A
	}
	X = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + -1
	ae = r
B:
	af = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s+-1 < af {
		i = af
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = s<<2 + aZ + -4
	ag = s
C:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ah+-4) < 3 {
		goto D
	}
	if ah != 0 {
		i = u
		goto l
	}
D:
	ai = ag + -1
	if 0 < ai {
		t = t + -4
		ag = ai
		goto C
	}
	i = u
l:
	if i == 0 {
		c = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ak = 20
	a0 = *(*int32)(unsafe.Add(a, uint32(i+ak)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	if aj != 0 {
		goto E
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a4, 16899985)
	a = m.M
	j = a3
m:
	if j == 0 {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 == 0 {
		c = j
		goto a
	}
F:
	al = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if am == al {
		an = al
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = a7
G:
	if an == 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aL, 16915269)
	a = m.M
	goto i
v:
	l = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(h+788)))
	O = 8192
	if uint32(N+O) < uint32(l) {
		S = 0
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aK != 0 {
		Q = 1
		R = N
		goto I
	}
	Fn3722(m, h)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h+788)))
	Q = base.B2i32(uint32(l) <= uint32(P+O))
	R = P
I:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(l))
H:
	m.G0 = l
	if S == 0 {
		goto i
	}
	goto h
n:
	ad = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + -1
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto c
	}
	ae = ac
	goto B
k:
	*(*int32)(unsafe.Add(a, uint32(T))) = p
	ac = 0
	goto n
j:
	ab = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + -1
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = 0
	goto z
A:
	Y = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if Z == Y {
		aa = Y
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aV
J:
	if aa == 0 {
		ac = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
E:
	b = Fn4698(m, a2, 28)
	a = m.M
	if b == 0 {
		j = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+24))) = a1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ae
	j = b
	goto m
}
func Fn450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, S, c, g, p, q, h, T, i, U, j, V, W, k, d, r int32
	var s, t, u, v, w, x, y, b, z, A, B, C, D, l, E, n int32
	var F, e, G, H, I, J, K, L, N, O, P, Q, R, o int32
	f = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = S - c
	p = g >> (uint(f) % 32)
	if p < l1 {
		goto b
	}
	q = p
c:
	h = q + g
	T = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if h <= T-c {
		o = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if i == 0 {
		j = -1
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	j = U - c
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+2712)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if k < 0 {
		goto e
	}
	d = l0 + k<<6
	r = k + 1
f:
	s = *(*int32)(unsafe.Add(a, uint32(d+2780)))
	if s != 0 {
		goto g
	}
	t = -1
h:
	*(*int32)(unsafe.Add(a, uint32(d+2792))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d+2784)))
	if u != 0 {
		goto i
	}
	v = -1
j:
	*(*int32)(unsafe.Add(a, uint32(d+2796))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d+2800)))
	if w != 0 {
		goto k
	}
	x = -1
l:
	*(*int32)(unsafe.Add(a, uint32(d+2804))) = x
	y = r + -1
	if y != 0 {
		d = d + -64
		r = y
		goto f
	}
e:
	b = Fn2364(m, c, h)
	a = m.M
	if b != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	return 0
a:
	return o
b:
	q = l1
	goto c
g:
	t = s - c
	goto h
i:
	v = u - c
	goto j
k:
	x = w - c
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = b + h
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b + g
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b + (V - c)
	z = 0
	A = W - c
	if A < z {
		goto n
	}
	B = b + A
o:
	*(*int32)(unsafe.Add(a, uint32(l0+2712))) = B
	C = 0
	if j < C {
		goto p
	}
	D = b + j
q:
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = D
	if i != 0 {
		goto r
	}
	l = -1
s:
	if l < 0 {
		goto t
	}
	E = b + l
u:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if n < 0 {
		o = f
		goto a
	}
	F = 1
	e = l0 + n<<6
	G = n + F
v:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(e+2792)))
	if I < H {
		goto w
	}
	J = b + I
x:
	*(*int32)(unsafe.Add(a, uint32(e+2780))) = J
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(e+2796)))
	if L < K {
		goto y
	}
	N = b + L
z:
	*(*int32)(unsafe.Add(a, uint32(e+2784))) = N
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e+2804)))
	if P < O {
		goto A
	}
	Q = b + P
B:
	*(*int32)(unsafe.Add(a, uint32(e+2800))) = Q
	R = G + -1
	if R != 0 {
		e = e + -64
		G = R
		goto v
	}
	o = F
	goto a
n:
	B = z
	goto o
p:
	D = C
	goto q
r:
	l = i - c
	goto s
t:
	E = 0
	goto u
w:
	J = H
	goto x
y:
	N = K
	goto z
A:
	Q = O
	goto B
}
func Fn532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, p, q, Z, r, s, aa, t, u, v, w, x, y, ab, ac int32
	var z, ad, j, d, A, ae, l, B, C, af, ag, ah, ai, D, aj, ak int32
	var al, f, E, F, g, G, am, H, an, I, ao, ap, n, J, K, aq int32
	var ar, L, as, k, e, N, at, o, O, P, au, av, aw, ax, Q, ay int32
	var az, aA, h, R, S, i, T, aB, U, aC, V, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, W, aM, X, aN, aO, aP, aQ, aR, c int32
	_, _, _, _, _ = al, aA, aH, aL, aR
	Y = m.G0
	b = Y - 48
	m.G0 = b
	p = Fn524(m, l0, l1, 8)
	a = m.M
	if p != 20199428 {
		c = p
		goto a
	}
	q = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	r = 52
	s = *(*int32)(unsafe.Add(a, uint32(Z+r)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	t = *(*int32)(unsafe.Add(a, uint32(aa+r)))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = v
	if v != 0 {
		goto f
	}
	Fn2144(m, 20199428)
	a = m.M
f:
	if t == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if w == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+48)))
	if y == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y+132)))
	if ab == 0 {
		goto h
	}
	ac = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = m.G0
	j = ad - 16
	m.G0 = j
	d = Fn507(m, l1)
	a = m.M
	if d != 0 {
		goto m
	}
	g = -1
d:
	m.G0 = j + 16
	if g != -1 {
		goto n
	}
	G = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if H == G {
		I = G
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = an
o:
	if I != 0 {
		c = ac
		goto a
	}
n:
	ao = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	c = ao
a:
	m.G0 = b + 48
	return c
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	X = 12
	aN = *(*int32)(unsafe.Add(a, uint32(aM+X)))
	aO = *(*int32)(unsafe.Add(a, uint32(W+X)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 17022690
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = Fn4103(m, aQ, 17045799, b)
	a = m.M
	c = aP
	goto a
j:
	aI = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = Fn4103(m, aK, 17044820, b+16)
	a = m.M
	c = aJ
	goto a
h:
	aE = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = Fn4103(m, aG, 17044820, b+32)
	a = m.M
	c = aF
	goto a
g:
	if s != 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = ap
	goto i
m:
	A = Fn1656(m, d)
	a = m.M
	if A != -1 {
		f = A
		goto k
	}
	ae = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if B == ae {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if C == 0 {
		goto b
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = Fn4118(m, C, ag)
	a = m.M
	if ah == af {
		goto b
	}
	Fn4109(m, l)
	a = m.M
	if z != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai&3 == 2 {
		goto r
	}
	D = 2147483647
s:
	f = D
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		g = f
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		g = f
		goto d
	}
	Fn2144(m, d)
	a = m.M
	g = f
	goto d
b:
	f = -1
	goto k
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	al = Fn4108(m, l, z, 16871016, j)
	a = m.M
	goto b
r:
	D = -2147483648
	goto s
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if J == 0 {
		W = n
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if K == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K+132)))
	if aq == 0 {
		goto j
	}
	ar = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	as = m.G0
	k = as - 16
	m.G0 = k
	e = Fn507(m, l0)
	a = m.M
	if e != 0 {
		goto t
	}
	i = -1
e:
	m.G0 = k + 16
	if i != -1 {
		goto u
	}
	T = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if U == T {
		V = T
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = aC
v:
	if V != 0 {
		c = ar
		goto a
	}
u:
	aD = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	c = aD
	goto a
t:
	N = Fn1656(m, e)
	a = m.M
	if N != -1 {
		h = N
		goto l
	}
	at = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if O == at {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if P == 0 {
		goto c
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = Fn4118(m, P, av)
	a = m.M
	if aw == au {
		goto c
	}
	Fn4109(m, o)
	a = m.M
	if L != 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ax&3 == 2 {
		goto x
	}
	Q = 2147483647
y:
	h = Q
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = h
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = h
		goto e
	}
	Fn2144(m, e)
	a = m.M
	i = h
	goto e
c:
	h = -1
	goto l
w:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	aA = Fn4108(m, o, L, 16871016, k)
	a = m.M
	goto c
x:
	Q = -2147483648
	goto y
}
func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, ag, r, w, ah, i, x, ai, y, z, aj, c, ak, p, al, am int32
	var an, ao, ap, A, aq, B, ar, as, C, at, D, s, E, au, F, G int32
	var f, H, I, av, d, aw, q, ax, ay, az, aA, aB, J, aC, K, aD int32
	var aE, L, aF, N, O, P, l, Q, R, t, S, T, U, aG, g, aH int32
	var h, V, aI, aJ, W, X, aK, aL, j, Y, aM, aN, aO, aP, aQ, n int32
	var o, Z, aa, aR, aS, ab, u, v, ac, ad, ae, af, e, k int32
	_, _, _, _ = ap, at, aB, aF
	b = m.G0
	ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ag == l2 {
		m.G0 = b
		return 1
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if r == 20217284 {
		g = l2
		goto c
	}
	if r != 20227892 {
		i = l2
		x = r
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(w+4)))
	i = w
	x = ah
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if ai&4 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(y) <= uint32(b) {
		goto d
	}
	if uint32(b) < uint32(y+-16384) {
		goto d
	}
	z = 16966098
	aj = m.G0
	c = aj - 112
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(c) < uint32(ak) {
		goto k
	}
	p = l0 + 44
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if al != 0 {
		B = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	am = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	an = base.I32_div_s(am-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = Fn4108(m, l0, ao, 16857192, c+16)
	a = m.M
	A = -1
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + A
	B = A
l:
	m.G0 = c + 112
	if B == 0 {
		goto d
	}
	m.G0 = b
	return -1
b:
	m.G0 = b
	return k
c:
	aH = m.G0
	h = aH - 16
	m.G0 = h
	V = -1
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+84)))
	if V < aJ {
		goto m
	}
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if X == g {
		e = W
		goto a
	}
	aK = Fn2627(m, X, g)
	a = m.M
	if aK != 0 {
		e = W
		goto a
	}
	aL = Fn2158(m, l1, 20277432, h+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j == 0 {
		e = aL
		goto a
	}
	Y = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == aM {
		n = Y
		o = j
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+84)))
	if -1 < aO {
		n = Y
		o = j
		goto f
	}
	aP = Fn2627(m, j, g)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = aP
	o = aQ
f:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		e = n
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa == 0 {
		ae = n
		af = o
		goto g
	}
	e = n
a:
	m.G0 = h + 16
	k = e
	goto b
j:
	f = Fn2628(m, i, 20279116)
	a = m.M
	if f == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(H) <= uint32(b) {
		goto e
	}
	if uint32(b) < uint32(H+-16384) {
		goto e
	}
	I = 16966098
	av = m.G0
	d = av - 112
	m.G0 = d
	aw = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(d) < uint32(aw) {
		goto o
	}
	q = l0 + 44
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if ax != 0 {
		K = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	az = base.I32_div_s(ay-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	aB = Fn4108(m, l0, aA, 16857192, d+16)
	a = m.M
	J = -1
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + J
	K = J
p:
	m.G0 = d + 112
	if K == 0 {
		goto e
	}
	N = -1
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		k = N
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		k = N
		goto b
	}
	Fn2144(m, f)
	a = m.M
	m.G0 = b
	return -1
d:
	D = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 1 <= D {
		goto q
	}
	m.G0 = b
	return 0
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	as = base.I32_div_s(ar-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	C = c + 32
	at = Fn12657(m, C, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	s = i + 16
	E = D
r:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	F = Fn586(m, l0, l1, au)
	a = m.M
	if F != 0 {
		k = F
		goto b
	}
	G = E + -1
	if G != 0 {
		s = s + 4
		E = G
		goto r
	}
	m.G0 = b
	return 0
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if U == 0 {
		g = i
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if aG == 0 {
		g = i
		goto c
	}
	m.G0 = b
	return -1
e:
	l = Fn862(m, f, l1)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	if l != 0 {
		goto s
	}
	m.G0 = b
	return -1
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	aE = base.I32_div_s(aD-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	L = d + 32
	aF = Fn12657(m, L, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = Fn2163(m, l)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		k = t
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		k = t
		goto b
	}
	Fn2144(m, l)
	a = m.M
	m.G0 = b
	return t
g:
	Fn2144(m, af)
	a = m.M
	e = ae
	goto a
m:
	aR = Fn590(m, g, 16888133)
	a = m.M
	if aR == 0 {
		e = V
		goto a
	}
	aS = Fn2158(m, l1, 20277432, h+12)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ab == 0 {
		e = aS
		goto a
	}
	u = Fn591(m, ab, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		e = u
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		e = u
		goto a
	}
	ae = u
	af = v
	goto g
}
func Fn744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, N, O, P, u, d, g, v, Q, R, S, j, w, x, T, U int32
	var b, y, k, z, A, B, r, C, V, e, W, X, Y, Z, aa, c int32
	var D, ab, E, h, s, f, F, ac, ad, l, G, H, ae, n, af, ag int32
	var o, i, p, I, J, q, ah, ai, K, L int32
	_ = ad
	t = 0
	if l1 < t {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if l1 <= N {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, O, 16907608)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if l == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	ae = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if af != 0 {
		K = ae
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))) = l0
	return 0
k:
	return L
j:
	Fn2365(m, l0)
	a = m.M
	L = K
	goto k
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if p == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	if J != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if ah != 0 {
		K = i
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11]))) = l0
	return i
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	i = o
	goto d
l:
	F = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = Fn4103(m, ac, 16908232, F)
	a = m.M
	if l0 == F {
		L = t
		goto k
	}
	goto a
m:
	if l1 != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if P == 0 {
		i = 20268832
		goto d
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	d = l0 + 256
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if u == 0 {
		goto p
	}
	if l1 == v {
		o = g
		goto e
	}
	Q = Fn644(m, g, l1)
	a = m.M
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	o = R
	goto e
o:
	if u == 0 {
		goto q
	}
	if -1 < l1 {
		goto r
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, U, 16907705)
	a = m.M
	e = T
b:
	i = e
	goto d
p:
	if l1 == v {
		o = g
		goto e
	}
	S = Fn779(m, d, l1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < S {
		o = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
q:
	if -1 < l1 {
		goto s
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, X, 16907759)
	a = m.M
	f = W
c:
	i = f
	goto d
r:
	b = Fn2147(m, 20152128)
	a = m.M
	if b == 0 {
		e = 0
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	k = Fn740(m, y, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	if k != 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z <= 1073741823 {
		goto u
	}
	e = 0
	goto b
t:
	B = 16
	r = k + B
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(b+B))) = r
	C = 8
	V = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = V
	*(*int32)(unsafe.Add(a, uint32(b+C))) = l1
	if l0 == 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	base.MemoryCopy(m, r, l0, l1)
h:
	e = b
	goto b
u:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		e = 0
		goto b
	}
	Fn2144(m, b)
	a = m.M
	e = 0
	goto b
s:
	if l0 == 0 {
		goto v
	}
	if l1 == 1 {
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		f = Y*24 + 20268852
		goto c
	}
v:
	if l1 == 0 {
		f = 20268832
		goto c
	}
	if !(uint32(l1) < 2147483631) {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, aa, 16928966)
		a = m.M
		f = Z
		goto c
	}
	c = Fn2372(m, l1+17)
	a = m.M
	if c == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = D + 1
x:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l1+16))) = uint8(ab)
	h = c
y:
	if l0 == 0 {
		s = h
		goto i
	}
	if l1 == 0 {
		s = h
		goto i
	}
	base.MemoryCopy(m, h+16, l0, l1)
	f = h
	goto c
i:
	f = s
	goto c
w:
	E = Fn4137(m)
	a = m.M
	if E != 0 {
		h = E
		goto y
	}
	s = 0
	goto i
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, t, u, an, a7, ao, ap, b, c, T, l, aq, a8, C, ar, as int32
	var D, a9, E, at, au, F, ba, G, av, aw, ax, H, bb, ay, j, d int32
	var e, bc, U, af, bd, az, aA, aB, ag, ah, V, v, w, W, aC, be int32
	var aD, aE, aF, n, I, aG, o, aH, bf, J, aI, aJ, K, bg, L, aK int32
	var aL, N, bh, O, aM, aN, aO, P, bi, aP, k, f, g, bj, X, ai int32
	var bk, aQ, aR, aS, aj, ak, Y, x, y, Z, aT, bl, aU, aV, aa, bm int32
	var aW, ab, h, bn, bo, bp, bq, br, p, aX, bs, aY, Q, al, z, aZ int32
	var A, a0, ac, bt, bu, a1, q, R, a2, bv, bw, ad, bx, a3, ae, i int32
	var by, bz, bA, bB, bC, r, a4, bD, a5, S, am, B, s int32
	a6 = m.G0
	t = a6 - 48
	m.G0 = t
	if l2 == 20198636 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = 0
	a7 = Fn516(m, l2, t+4, an)
	a = m.M
	if a7 != 0 {
		s = an
		goto c
	}
	ao = l0 + 16
	ap = 0
	b = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if l1 == 1 {
		n = ap
		goto h
	}
	if u < 1 {
		n = ap
		goto h
	}
	T = 0
w:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ao+T))))
	aq = 0
	if c&3 == aq {
		goto p
	}
	if b == 0 {
		goto p
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 != l&255 {
		goto x
	}
	v = c
	w = b
d:
	W = v
	aC = w
y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if be != l&255 {
		goto z
	}
	aE = W
A:
	if aE == 0 {
		n = T
		goto h
	}
	aF = T + 1
	if u != aF {
		T = aF
		goto w
	}
	n = u
h:
	if l1 == 0 {
		aa = u
		goto q
	}
	I = u
B:
	aG = I + -1
	if aG < n {
		aa = I
		goto q
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15+I))))
	aH = 0
	if c&3 == aH {
		goto r
	}
	if b == 0 {
		goto r
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bf != o&255 {
		goto C
	}
	x = c
	y = b
e:
	Z = x
	aT = y
D:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bl != o&255 {
		goto E
	}
	aV = Z
F:
	if aV != 0 {
		I = aG
		goto B
	}
	aa = I
q:
	Fn515(m, t+4)
	a = m.M
	if n != 0 {
		goto i
	}
	if aa != u {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bm != 20154224 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aW <= 1073741823 {
		goto G
	}
	s = l0
c:
	m.G0 = t + 48
	return s
v:
	aZ = l0 + 16
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a0 = 0
	if l1 == 1 {
		q = a0
		goto j
	}
	if A < 1 {
		q = a0
		goto j
	}
	ac = 0
H:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+ac))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[14]))))
	if bu&8 == 0 {
		q = ac
		goto j
	}
	a1 = ac + 1
	if A != a1 {
		ac = a1
		goto H
	}
	q = A
j:
	if l1 == 0 {
		ad = A
		goto s
	}
	R = A
I:
	a2 = R + -1
	if a2 < q {
		ad = R
		goto s
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15+R))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[14]))))
	if bw&8 != 0 {
		R = a2
		goto I
	}
	ad = R
s:
	if q != 0 {
		goto k
	}
	if ad != A {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bx != 20154224 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3 <= 1073741823 {
		goto J
	}
	s = l0
	goto c
l:
	aE = 0
	goto A
a:
	if j == 0 {
		goto l
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bc == l&255 {
		ah = d
		V = e
		goto t
	}
	if uint32(e) < 4 {
		ah = d
		V = e
		goto t
	}
	U = d
	af = e
K:
	bd = *(*int32)(unsafe.Add(a, uint32(U)))
	az = bd ^ l&255*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		v = U
		w = af
		goto d
	}
	aB = U + 4
	ag = af + -4
	if 3 < uint32(ag) {
		U = aB
		af = ag
		goto K
	}
	ah = aB
	V = ag
t:
	if V == 0 {
		goto l
	}
	v = ah
	w = V
	goto d
p:
	j = base.B2i32(b != aq)
	d = c
	e = b
	goto a
x:
	C = b + -1
	ar = 0
	as = base.B2i32(C != ar)
	D = c + 1
	if D&3 == ar {
		j = as
		d = D
		e = C
		goto a
	}
	if C == 0 {
		j = as
		d = D
		e = C
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a9 == l&255 {
		v = D
		w = C
		goto d
	}
	E = b + -2
	at = 0
	au = base.B2i32(E != at)
	F = c + 2
	if F&3 == at {
		j = au
		d = F
		e = E
		goto a
	}
	if E == 0 {
		j = au
		d = F
		e = E
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ba == l&255 {
		v = F
		w = E
		goto d
	}
	G = b + -3
	av = 0
	aw = base.B2i32(G != av)
	ax = 3
	H = c + ax
	if H&ax == av {
		j = aw
		d = H
		e = G
		goto a
	}
	if G == 0 {
		j = aw
		d = H
		e = G
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bb == l&255 {
		v = H
		w = G
		goto d
	}
	ay = b + -4
	j = base.B2i32(ay != 0)
	d = c + 4
	e = ay
	goto a
z:
	aD = aC + -1
	if aD != 0 {
		W = W + 1
		aC = aD
		goto y
	}
	goto l
m:
	aV = 0
	goto F
b:
	if k == 0 {
		goto m
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bj == o&255 {
		ak = f
		Y = g
		goto u
	}
	if uint32(g) < 4 {
		ak = f
		Y = g
		goto u
	}
	X = f
	ai = g
L:
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	aQ = bk ^ o&255*16843009
	aR = -2139062144
	if (16843008-aQ|aQ)&aR != aR {
		x = X
		y = ai
		goto e
	}
	aS = X + 4
	aj = ai + -4
	if 3 < uint32(aj) {
		X = aS
		ai = aj
		goto L
	}
	ak = aS
	Y = aj
u:
	if Y == 0 {
		goto m
	}
	x = ak
	y = Y
	goto e
r:
	k = base.B2i32(b != aH)
	f = c
	g = b
	goto b
C:
	J = b + -1
	aI = 0
	aJ = base.B2i32(J != aI)
	K = c + 1
	if K&3 == aI {
		k = aJ
		f = K
		g = J
		goto b
	}
	if J == 0 {
		k = aJ
		f = K
		g = J
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bg == o&255 {
		x = K
		y = J
		goto e
	}
	L = b + -2
	aK = 0
	aL = base.B2i32(L != aK)
	N = c + 2
	if N&3 == aK {
		k = aL
		f = N
		g = L
		goto b
	}
	if L == 0 {
		k = aL
		f = N
		g = L
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bh == o&255 {
		x = N
		y = L
		goto e
	}
	O = b + -3
	aM = 0
	aN = base.B2i32(O != aM)
	aO = 3
	P = c + aO
	if P&aO == aM {
		k = aN
		f = P
		g = O
		goto b
	}
	if O == 0 {
		k = aN
		f = P
		g = O
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bi == o&255 {
		x = P
		y = O
		goto e
	}
	aP = b + -4
	k = base.B2i32(aP != 0)
	f = c + 4
	g = aP
	goto b
E:
	aU = aT + -1
	if aU != 0 {
		Z = Z + 1
		aT = aU
		goto D
	}
	goto m
i:
	ab = ao + n
	h = aa - n
	if -1 < h {
		goto M
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bo, 16907759)
	a = m.M
	z = bn
f:
	s = z
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW + 1
	s = l0
	goto c
M:
	if ab == 0 {
		goto N
	}
	if h == 1 {
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		z = bp*24 + 20268852
		goto f
	}
N:
	if h == 0 {
		z = 20268832
		goto f
	}
	if !(uint32(h) < 2147483631) {
		bq = 0
		br = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, br, 16928966)
		a = m.M
		z = bq
		goto f
	}
	p = Fn2372(m, h+17)
	a = m.M
	if p == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20154224
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < aX {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aX + 1
P:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(p+8))) = h
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(p+h+16))) = uint8(bs)
	Q = p
Q:
	if ab == 0 {
		al = Q
		goto n
	}
	if h == 0 {
		al = Q
		goto n
	}
	base.MemoryCopy(m, Q+16, ab, h)
	z = Q
	goto f
n:
	z = al
	goto f
O:
	aY = Fn4137(m)
	a = m.M
	if aY != 0 {
		Q = aY
		goto Q
	}
	al = 0
	goto n
k:
	ae = aZ + q
	i = ad - q
	if -1 < i {
		goto R
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bz, 16907759)
	a = m.M
	B = by
g:
	s = B
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + 1
	s = l0
	goto c
R:
	if ae == 0 {
		goto S
	}
	if i == 1 {
		bA = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		B = bA*24 + 20268852
		goto g
	}
S:
	if i == 0 {
		B = 20268832
		goto g
	}
	if !(uint32(i) < 2147483631) {
		bB = 0
		bC = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bC, 16928966)
		a = m.M
		B = bB
		goto g
	}
	r = Fn2372(m, i+17)
	a = m.M
	if r == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20154224
	a4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < a4 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = a4 + 1
U:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = i
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(r+i+16))) = uint8(bD)
	S = r
V:
	if ae == 0 {
		am = S
		goto o
	}
	if i == 0 {
		am = S
		goto o
	}
	base.MemoryCopy(m, S+16, ae, i)
	B = S
	goto g
o:
	B = am
	goto g
T:
	a5 = Fn4137(m)
	a = m.M
	if a5 != 0 {
		S = a5
		goto V
	}
	am = 0
	goto o
}
func Fn1186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, h, d, aP, aQ, aR, aS, aT, x, o, Q, R, S, T, y, U int32
	var aU, V, aV, W, X, aW, p, q, aX, aY, Y, e, Z, aa, ab, ac int32
	var ad, z, ae, aZ, af, a0, ag, b, i, r, a1, A, a2, a3, a4, ah int32
	var ai, a5, B, aj, ak, C, s, a6, D, a7, a8, a9, al, am, ba, E int32
	var an, ao, F, t, bb, G, bc, bd, be, ap, aq, bf, H, ar, as, I int32
	var at, f, J, K, au, av, L, aw, ax, bg, bh, ay, bi, j, bj, u int32
	var v, bk, bl, az, g, aA, N, aB, aC, aD, w, bm, bn, O, aE, aF int32
	var aG, aH, aI, aJ, P, aK, bo, aL, bp, k, aM, aN, l, n, c int32
	aO = m.G0
	h = aO - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if aP != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if aQ != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aR == 0 {
		goto m
	}
d:
	if d == 0 {
		goto n
	}
	if d == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&32 != 0 {
		goto p
	}
o:
	Fn4147(m, 16960634, 4552)
	a = m.M
	X = 0
q:
	b = X
r:
	i = 0
	if b == i {
		c = i
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if r == 0 {
		goto e
	}
	a1 = 20294932
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if a2&32 != 0 {
		goto s
	}
	if A == 20193232 {
		goto t
	}
	a3 = Fn2627(m, A, 20193232)
	a = m.M
	if a3 == 0 {
		goto u
	}
t:
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a4, 16792923)
	a = m.M
	B = -1
f:
	if -1 < B {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		c = i
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	C = 0
	if ak == C {
		l = b
		n = C
		goto b
	}
	c = C
a:
	m.G0 = h + 16
	return c
b:
	Fn2144(m, l)
	a = m.M
	c = n
	goto a
v:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	ay = 3
	bi = m.G0
	j = bi - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	bj = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	if v == bj {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = bl + -1
	Fn2197(m, v)
	a = m.M
	g = v
x:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	aA = ay
	N = g + 16
	aB = 0
y:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aC + 4
	aD = 1
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB&aD != 0 {
		O = aD
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+85))))
	O = int32(uint32(bn&64) >> 6)
z:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
A:
	*(*int32)(unsafe.Add(a, uint32(N))) = w
	aF = aA + -1
	if aF != 0 {
		aA = aF
		N = N + 4
		aB = O
		goto y
	}
	if O == 0 {
		k = g
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+3836)))
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	P = g + -8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = P
	aK = g + -4
	bo = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | bo&3
	aL = aG + 3824
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bp + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = P
	k = g
g:
	m.G0 = j + 16
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		c = k
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		c = k
		goto a
	}
	l = f
	n = k
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
B:
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
C:
	L = Fn2574(m, J, K)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aw {
		c = L
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ax
	if ax != 0 {
		c = L
		goto a
	}
	l = 20198636
	n = L
	goto b
c:
	if f != 20198636 {
		goto v
	}
	goto h
m:
	if d == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
	f = d
	goto c
n:
	aW = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	if q == aW {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = aY + -1
	Fn2197(m, q)
	a = m.M
	e = q
E:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = e + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	ae = e + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aZ&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = Z
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = Z
	af = aa + 3824
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	ag = e
F:
	b = ag
	goto r
p:
	x = 0
	o = Fn1844(m, d, x)
	a = m.M
	if o == x {
		W = x
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	y = o + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = y
	U = o + -4
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aU&3
	V = Q + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = y
	W = o
G:
	X = W
	goto q
D:
	Y = Fn4220(m, 20190240)
	a = m.M
	if Y != 0 {
		e = Y
		goto E
	}
	Fn1777(m, 20193444)
	a = m.M
	ag = 0
	goto F
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if s == 0 {
		goto i
	}
	a6 = 20296452
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if a7&32 != 0 {
		goto H
	}
	if D == 20193232 {
		goto I
	}
	a8 = Fn2627(m, D, 20193232)
	a = m.M
	if a8 == 0 {
		goto J
	}
I:
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a9, 16792923)
	a = m.M
	E = -1
j:
	if -1 < E {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		c = i
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	F = 0
	if ao == F {
		l = b
		n = F
		goto b
	}
	c = F
	goto a
s:
	ah = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = ah + 1
K:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
L:
	a5 = Fn1792(m, b, a1, r)
	a = m.M
	B = a5
	goto f
u:
	Fn4147(m, 16960634, 2799)
	a = m.M
	B = -1
	goto f
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if t == 0 {
		f = b
		goto c
	}
	bb = 20294960
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if bc&32 != 0 {
		goto M
	}
	if G == 20193232 {
		goto N
	}
	bd = Fn2627(m, G, 20193232)
	a = m.M
	if bd == 0 {
		goto O
	}
N:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, be, 16792923)
	a = m.M
	H = -1
k:
	if -1 < H {
		f = b
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		c = i
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	I = 0
	if as == I {
		l = b
		n = I
		goto b
	}
	c = I
	goto a
H:
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = al + 1
P:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
Q:
	ba = Fn1792(m, b, a6, s)
	a = m.M
	E = ba
	goto j
J:
	Fn4147(m, 16960634, 2799)
	a = m.M
	E = -1
	goto j
M:
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = ap + 1
R:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
S:
	bf = Fn1792(m, b, bb, t)
	a = m.M
	H = bf
	goto k
O:
	Fn4147(m, 16960634, 2799)
	a = m.M
	H = -1
	goto k
l:
	k = 0
	goto g
w:
	az = Fn4222(m, 20216096, ay)
	a = m.M
	if az != 0 {
		g = az
		goto x
	}
	goto l
	goto l
}
func Fn1229(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, g, R, D, at, au, av, s, E, aw, ax, S, ay, c, T, az int32
	var t, U, V, u, aA, aB, aC, b, aD, n, aE, aF, W, aG, aH, h int32
	var F, aI, aJ, G, X, aK, aL, o, aM, aN, Y, aO, aP, i, H, aQ int32
	var aR, I, Z, v, aS, aT, d, aU, J, p, aV, aW, aa, aX, aY, j int32
	var K, aZ, a0, L, ab, a1, a2, a3, a4, a5, a6, w, ac, a7, a8, ad int32
	var e, a9, ae, af, x, ba, bb, bc, bd, be, bf, bg, y, ag, bh, bi int32
	var ah, f, bj, ai, aj, ak, bk, q, bl, bm, al, bn, bo, k, N, bp int32
	var bq, O, am, an, br, r, bs, bt, ao, bu, bv, l, P, bw, bx, Q int32
	var ap, by, z, bz, bA, A, aq, ar, B, bB, bC int32
	var C int64
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if g < 429496730 {
		goto A
	}
	R = g
B:
	D = R + 5
	if -1 < D {
		goto C
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, au, 16908126)
	a = m.M
	b = at
b:
	if b == 0 {
		goto g
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if aD != 1 {
		goto D
	}
	n = 42
	aE = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(aE) < uint32(n) {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	W = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < aF-W {
		h = W
		goto h
	}
E:
	aG = Fn2996(m, b, 1, n)
	a = m.M
	if 0 <= aG {
		goto F
	}
	X = -1
G:
	if X < 0 {
		goto a
	}
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = Fn2885(m, b, aK)
	a = m.M
	if aL < 0 {
		goto a
	}
	o = 91
	aM = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(aM) < uint32(o) {
		goto H
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < aN-Y {
		i = Y
		goto i
	}
H:
	aO = Fn2996(m, b, 1, o)
	a = m.M
	if 0 <= aO {
		goto I
	}
	Z = -1
J:
	if Z < 0 {
		goto a
	}
	if g < 1 {
		goto K
	}
	v = 0
L:
	if v == 0 {
		goto M
	}
	aS = Fn3006(m, b, 17053331, 2)
	a = m.M
	if aS < 0 {
		goto a
	}
M:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(aT+v<<2+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aU != 20187664 {
		goto N
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+8)))
	p = 91
	aV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(aV) < uint32(p) {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < aW-aa {
		j = aa
		goto j
	}
O:
	aX = Fn2996(m, b, 1, p)
	a = m.M
	if 0 <= aX {
		goto P
	}
	ab = -1
Q:
	if ab < 0 {
		goto a
	}
	if J < 1 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&2 != 0 {
		goto R
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a4, 16788557)
	a = m.M
	e = a3
k:
	if e == 0 {
		goto a
	}
	a9 = Fn2885(m, b, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	if a9 < 0 {
		goto a
	}
	if J == 1 {
		goto c
	}
	x = 1
S:
	ba = Fn3006(m, b, 17053331, 2)
	a = m.M
	if ba < 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&2 != 0 {
		goto T
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, be, 16788557)
	a = m.M
	f = bd
m:
	if f == 0 {
		goto a
	}
	bj = Fn2885(m, b, f)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	if bj <= -1 {
		goto a
	}
	ak = x + 1
	if J == ak {
		goto c
	}
	x = ak
	goto S
g:
	return 0
A:
	R = g * 5
	goto B
C:
	av = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	if E == av {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24]))) = ax + -1
	c = E
V:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if D == T {
		goto o
	}
	az = Fn2996(m, c, D, 127)
	a = m.M
	if -1 < az {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto d
	}
	Fn2144(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	if aA != 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24]))) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))) = c
	b = 0
	goto b
U:
	S = Fn2362(m, 36)
	a = m.M
	if S != 0 {
		c = S
		goto V
	}
	ay = Fn4137(m)
	a = m.M
	b = ay
	goto b
o:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(aC)
	b = c
	goto b
W:
	Fn2365(m, c)
	a = m.M
	b = 0
	goto b
a:
	if b == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto e
	}
	Fn2144(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	if bB != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23]))) = b
Y:
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch aI + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(F+h<<2))) = n
	G = h
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = G + 1
	X = 0
	goto G
F:
	aH = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = aH
	goto h
aa:
	*(*uint16)(unsafe.Add(a, uint32(F+h<<1))) = uint16(n)
	G = h
	goto q
Z:
	*(*uint8)(unsafe.Add(a, uint32(F+h))) = uint8(n)
	aJ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	G = aJ
	goto q
i:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch aQ + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(H+i<<2))) = o
	I = i
r:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I + 1
	Z = 0
	goto J
I:
	aP = *(*int32)(unsafe.Add(a, uint32(b+20)))
	i = aP
	goto i
ac:
	*(*uint16)(unsafe.Add(a, uint32(H+i<<1))) = uint16(o)
	I = i
	goto r
ab:
	*(*uint8)(unsafe.Add(a, uint32(H+i))) = uint8(o)
	aR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	I = aR
	goto r
f:
	r = 93
	bs = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bs) < uint32(r) {
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bt-ao {
		l = ao
		goto s
	}
ad:
	bu = Fn2996(m, b, 1, r)
	a = m.M
	if 0 <= bu {
		goto ae
	}
	ap = -1
af:
	if ap < 0 {
		goto a
	}
	by = Fn3011(m, b)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	if bz != 0 {
		goto ag
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24]))) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23]))) = b
ah:
	return by
K:
	if g != 0 {
		goto f
	}
	br = Fn3006(m, b, 17040221, 2)
	a = m.M
	if br < 0 {
		goto a
	}
	goto f
t:
	an = v + 1
	if an != g {
		v = an
		goto L
	}
	goto f
c:
	q = 93
	bl = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bl) < uint32(q) {
		goto ai
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+16)))
	al = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bm-al {
		k = al
		goto u
	}
ai:
	bn = Fn2996(m, b, 1, q)
	a = m.M
	if 0 <= bn {
		goto aj
	}
	am = -1
ak:
	if am < 0 {
		goto a
	}
	goto t
N:
	bk = Fn2885(m, b, d)
	a = m.M
	if bk < 0 {
		goto a
	}
	goto t
j:
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch aZ + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(K+j<<2))) = p
	L = j
v:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = L + 1
	ab = 0
	goto Q
P:
	aY = *(*int32)(unsafe.Add(a, uint32(b+20)))
	j = aY
	goto j
am:
	*(*uint16)(unsafe.Add(a, uint32(K+j<<1))) = uint16(p)
	L = j
	goto v
al:
	*(*uint8)(unsafe.Add(a, uint32(K+j))) = uint8(p)
	a0 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = a0
	goto v
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if uint32(a5) <= 0 {
		goto an
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	w = *(*int32)(unsafe.Add(a, uint32(a6+0)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		ad = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
	e = w
	goto k
w:
	e = ad
	goto k
an:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4111(m, a8, 20275600)
	a = m.M
	ad = a7
	goto w
T:
	bf = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if uint32(bf) <= uint32(x) {
		goto ao
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+12)))
	y = *(*int32)(unsafe.Add(a, uint32(bg+x<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		ah = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
	f = y
	goto m
x:
	f = ah
	goto m
ao:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4111(m, bi, 20275600)
	a = m.M
	ah = bh
	goto x
u:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bp + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(N+k<<2))) = q
	O = k
y:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O + 1
	am = 0
	goto ak
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(b+20)))
	k = bo
	goto u
aq:
	*(*uint16)(unsafe.Add(a, uint32(N+k<<1))) = uint16(q)
	O = k
	goto y
ap:
	*(*uint8)(unsafe.Add(a, uint32(N+k))) = uint8(q)
	bq = *(*int32)(unsafe.Add(a, uint32(b+20)))
	O = bq
	goto y
s:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bw + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(P+l<<2))) = r
	Q = l
z:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Q + 1
	ap = 0
	goto af
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(b+20)))
	l = bv
	goto s
as:
	*(*uint16)(unsafe.Add(a, uint32(P+l<<1))) = uint16(r)
	Q = l
	goto z
ar:
	*(*uint8)(unsafe.Add(a, uint32(P+l))) = uint8(r)
	bx = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Q = bx
	goto z
ag:
	Fn2365(m, b)
	a = m.M
	goto ah
p:
	goto Y
X:
	Fn2365(m, b)
	a = m.M
	goto p
}
func Fn1353(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var I, k, r, s, t, h, i, u, l, J, K, v, n, o, w, e int32
	var j, x, y, c, d, b, z, A, B, C, L, N, p int32
	var f, O, D, g, E, P, q, F, G float64
	var H int64
	I = m.G0
	k = I - 16
	m.G0 = k
	if base.F64_ne(l0, float64(0)) != 0 {
		goto g
	}
	r = 0
	c = base.F64_eq(base.F64_copysign(float64(1), l0), float64(-1))
	d = r
	b = r
a:
	z = 0
	A = l1 + base.B2i32(l2 != z)
	if l2 != 0 {
		goto h
	}
	B = 1
i:
	*(*uint8)(unsafe.Add(a, uint32(A+B))) = uint8(b)
	if c != 0 {
		goto j
	}
	C = 0
k:
	L = int32(uint32(b|(d<<10|C)) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(L)
	p = z
b:
	m.G0 = k + 16
	return p
c:
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, N, 16803022)
	a = m.M
	p = v
	goto b
g:
	if base.F64_ne(base.F64_abs(l0), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		c = base.F64_lt(l0, float64(0))
		d = 31
		b = 0
		goto a
	}
	if base.F64_eq(l0, l0) != 0 {
		goto l
	}
	s = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>42)) & 1023
	if s != 0 {
		goto m
	}
	t = 512
n:
	c = base.F64_eq(base.F64_copysign(float64(1), l0), float64(-1))
	d = 31
	b = t
	goto a
l:
	h = base.F64_lt(l0, float64(0))
	if h != 0 {
		goto o
	}
	f = l0
p:
	i = k + 12
	H = base.I64_reinterpret_f64(f)
	u = 2047
	l = base.I32_wrap_i64(int64(uint64(H)>>52)) & u
	if l == u {
		D = f
		goto d
	}
	if l != 0 {
		goto q
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	g = f
e:
	if base.F64_lt(g, float64(0.5)) != 0 {
		goto s
	}
	if base.F64_ge(g, float64(1)) == 0 {
		goto t
	}
s:
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, K, 16929579)
	a = m.M
	p = -1
	goto b
m:
	t = s
	goto n
t:
	v = -1
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = n + v
	if 15 < o {
		goto c
	}
	w = 0
	if o < -25 {
		e = w
		q = float64(0)
		goto f
	}
	E = base.F64_add(g, g)
	if -15 < o {
		goto u
	}
	P = Fn12596(m, E, n+13)
	a = m.M
	e = w
	q = P
f:
	F = base.F64_mul(q, float64(1024))
	j = base.I32_trunc_sat_f64_u(F)
	G = base.F64_sub(F, base.F64_convert_i32_u(j))
	if base.F64_gt(G, float64(0.5)) != 0 {
		goto v
	}
	if j&1 == 0 {
		c = h
		d = e
		b = j
		goto a
	}
	if base.F64_ne(G, float64(0.5)) != 0 {
		c = h
		d = e
		b = j
		goto a
	}
v:
	x = j + 1
	if x&65535 != 1024 {
		c = h
		d = e
		b = x
		goto a
	}
	y = e + 1
	if y == 31 {
		goto c
	}
	c = h
	d = y
	b = 0
	goto a
o:
	f = base.F64_neg(l0)
	goto p
d:
	g = D
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = l + -1022
	D = base.F64_reinterpret_i64(H&-9218868437227405313 | 4602678819172646912)
	goto d
r:
	O = Fn12581(m, base.F64_mul(f, float64(1.8446744073709552e+19)), i)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + -64
	g = O
	goto e
u:
	e = n + 14
	q = base.F64_add(E, float64(-1))
	goto f
h:
	B = -1
	goto i
j:
	C = 32768
	goto k
}
func Fn1424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, ab, d, n, ac, ad, y, i, j, ae, af, z, e, A, B, C int32
	var D, o, E, ag, F, ah, b, G, H, ai, p, q, aj, ak, f, al int32
	var I, am, k, J, K, r, L, c, an, ao, N, ap, O, s, aq, ar int32
	var t, P, Q, u, R, S, T, U, V, as, W, at, v, au, av, h int32
	var aw, ax, X, ay, Y, w, az, aA, x, Z, aa, g int32
	l = 0
	ab = m.G0
	d = ab - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	y = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if j == y {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = af + -1
	Fn2197(m, j)
	a = m.M
	e = j
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	o = e + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	E = e + -4
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | ag&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l
	F = A + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	b = e
p:
	if b == 0 {
		g = l
		goto a
	}
	G = ad & -2
	H = G + 48
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if ai < 1 {
		goto c
	}
	p = 40
	q = 0
q:
	aj = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p)))
	f = ak & -2
	if f == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(G+76)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(al+q+16))))
	if I == 128 {
		goto r
	}
	if I&64 == 0 {
		goto d
	}
r:
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if am != 20155656 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J < 1073741824 {
		r = k
		L = J
		goto e
	}
	c = k
f:
	if c == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+84)))
	if ao&33554432 == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	ap = *(*int32)(unsafe.Add(a, uint32(b+16)))
	O = b + 8
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	if ap <= s {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = s + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aq+s<<2))) = c
	t = 0
h:
	if -1 < t {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	u = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		g = u
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		g = u
		goto a
	}
	Fn2144(m, c)
	a = m.M
	g = u
a:
	m.G0 = d + 16
	return g
v:
	b = y
	goto p
n:
	z = Fn4220(m, 20187664)
	a = m.M
	if z == 0 {
		goto v
	}
	e = z
	goto o
c:
	W = n + 28
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if at == 0 {
		goto j
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
w:
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	av = Fn1785(m, au, d+12, d+8, d+4, 0)
	a = m.M
	if av == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+84)))
	if ax&33554432 == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
x:
	ay = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Y = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ay <= w {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = w + 1
	az = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(az+w<<2))) = h
	x = 0
l:
	if -1 < x {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	g = 0
	goto a
b:
	V = q + 1
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if V < as {
		p = p + 4
		q = V
		goto q
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
	c = r
	goto f
d:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = f
		goto f
	}
	r = f
	L = K
	goto e
u:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
g:
	Fn4147(m, 16960581, 569)
	a = m.M
	t = -1
	goto h
t:
	ar = Fn1566(m, b, c)
	a = m.M
	t = ar
	goto h
j:
	g = b
	goto a
k:
	Fn4147(m, 16960581, 569)
	a = m.M
	x = -1
	goto l
y:
	aA = Fn1566(m, b, h)
	a = m.M
	x = aA
	goto l
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, d, f, g, l, D, E, n, o, p, q, r, F, G, h, b int32
	var s, H, c, t, u, i, v, w, I, J, K, j, x, y, z, L int32
	var A, B, N, C, O, k int32
	_ = E
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 20225472 {
		goto e
	}
	g = 60
f:
	l = Fn2362(m, g+28)
	a = m.M
	if l != 0 {
		h = g
		b = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = Fn1132(m, D)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, l1)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < p {
		k = -1
		goto a
	}
	q = -1
	r = p + q
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	if r != 0 {
		k = q
		goto a
	}
	Fn2144(m, l3)
	a = m.M
	return -1
a:
	return k
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(base.B2i32(e == 20225472))
	H = 771
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(H)
	c = b + 20
	*(*int64)(unsafe.Add(a, uint32(c))) = -1
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 21474836480
	if h == s {
		goto g
	}
	base.MemoryFill(m, b+28, int32(0), h)
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if t != 0 {
		goto h
	}
	w = l2 & 7
i:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+w))) = uint8(I)
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	j = int32(int64(c) + int64(int32(1)<<(uint(K)%32)))
	if e != 20225472 {
		goto j
	}
	x = l1
	y = 4
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	z = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = L + A
	*(*int32)(unsafe.Add(a, uint32(j+y))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = b
	B = b + 16
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = N + A
	C = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = O + -1
	k = 0
	goto a
l:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = G + -1
	h = 40
	b = f
	goto b
e:
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if f != 0 {
		goto l
	}
	g = 40
	goto f
m:
	if 15 < uint32(v) {
		goto n
	}
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(c+i<<1))) = uint16(J)
	goto d
h:
	Fn1789(m, t, 0, l0, l1, l3)
	a = m.M
	u = 7
	i = l2 & u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if uint32(u) < uint32(v) {
		goto m
	}
	w = i
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(c+i<<2))) = 0
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = l1
	x = l2
	y = 8
	goto k
}
func Fn1971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, X, p, k, q, r, d, i, f, s, g, t, Y, u, Z int32
	var v, w, aa, j, x, ab, y, ac, z, ad, ae, l, A, B, af, C int32
	var ag, D, ah, E, ai, e, b, c, F, G, H, I, J, K, L, N int32
	var O, aj, P, ak, Q, R, S, T, n, al, U, am, V, W int32
	h = Fn571(m, l1)
	a = m.M
	if h == 0 {
		return -1
	}
	o = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	p = X + 88
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if k == o {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	if r != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	d = 0
i:
	i = Fn572(m, h)
	a = m.M
	if i == 0 {
		R = d
		goto j
	}
	f = Fn571(m, i)
	a = m.M
	if f != 0 {
		goto k
	}
	s = 0
	e = d
	b = s
	c = s
a:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	if f == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	if c == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	if b == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	O = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if P == O {
		Q = O
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ak
l:
	if Q == 0 {
		d = e
		goto i
	}
	R = e
j:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	if 0 <= R {
		goto m
	}
	return -1
k:
	g = Fn572(m, f)
	a = m.M
	if g != 0 {
		goto n
	}
	t = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if u == t {
		v = t
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = Z
o:
	if v == 0 {
		goto p
	}
	e = d
	b = 0
	c = 0
	goto a
n:
	j = Fn572(m, f)
	a = m.M
	if j != 0 {
		goto q
	}
	x = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if y == x {
		z = x
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = ac
r:
	if z == 0 {
		goto s
	}
	e = d
	b = 0
	c = g
	goto a
p:
	w = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aa, 16896943)
	a = m.M
	e = d
	b = w
	c = w
	goto a
q:
	l = Fn572(m, f)
	a = m.M
	if l == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto h
	}
	Fn2144(m, l)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, af, 17038473)
	a = m.M
	e = d
	b = j
	c = g
	goto a
s:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ae, 16896977)
	a = m.M
	e = d
	b = ad
	c = g
	goto a
t:
	C = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if D == C {
		E = C
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ah
u:
	if E != 0 {
		e = d
		b = j
		c = g
		goto a
	}
	ai = Fn510(m, l0, g, j)
	a = m.M
	e = ai
	b = j
	c = g
	goto a
m:
	n = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if U == n {
		V = n
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = am
v:
	if V != 0 {
		goto w
	}
	W = n
x:
	return W
w:
	W = -1
	goto x
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, b, aj, L, i, q, ak, al, r, N, s, t, am, O, an, P int32
	var e, u, v, c, j, ao, ap, aq, ar, Q, f, R, g, k, S, T int32
	var w, U, V, x, W, y, z, A, X, B, as, Y, l, C, at, au int32
	var D, Z, E, F, av, aa, aw, ab, h, G, n, o, ax, ac, ad, ae int32
	var af, H, I, J, K, ag, ah, p, ay, d int32
	ai = m.G0
	b = ai - 80
	m.G0 = b
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if (aj^-1)&1 == 0 {
		goto g
	}
	d = -1
a:
	m.G0 = b + 80
	return d
g:
	Fn12408(m)
	a = m.M
	L = Fn12678(m, l0, 61)
	a = m.M
	if L != l0 {
		goto h
	}
	u = 0
i:
	if u != 0 {
		n = u
		goto j
	}
	v = 0
	if l0 == v {
		B = v
		goto f
	}
	c = 3
k:
	j = l0 + c
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+-3))))
	if ao == 0 {
		goto l
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j+-2))))
	if ap == 0 {
		goto m
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if aq == 0 {
		goto n
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ar == 0 {
		f = c
		goto b
	}
	Q = c + 4
	if Q != 67 {
		c = Q
		goto k
	}
	g = 64
o:
	if g == 1 {
		z = 0
		goto p
	}
	k = 0
q:
	S = b + k
	T = l0 + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((w+-97)&255) < 26 {
		goto r
	}
	U = w
s:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(U)
	V = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(T+V))))
	if uint32((x+-97)&255) < 26 {
		goto t
	}
	W = x
u:
	*(*uint8)(unsafe.Add(a, uint32(S+V))) = uint8(W)
	y = k + 2
	if g&-2 != y {
		k = y
		goto q
	}
	if g&1 == 0 {
		goto v
	}
	z = y
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z))))
	if uint32((A+-97)&255) < 26 {
		goto w
	}
	X = A
x:
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(X)
v:
	B = g
f:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(b+B))) = uint8(as)
	Fn12408(m)
	a = m.M
	Y = Fn12678(m, b, 61)
	a = m.M
	if Y != b {
		goto y
	}
	G = 0
z:
	if G == 0 {
		d = v
		goto a
	}
	n = G
j:
	if l2 != 0 {
		goto A
	}
	d = 0
	goto a
h:
	i = 0
	q = L - l0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+q))))
	if ak != 0 {
		e = i
		goto c
	}
	al = 0
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	if r == al {
		e = i
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N == 0 {
		e = i
		goto c
	}
	s = N
	t = r + 4
B:
	am = Fn12687(m, l0, s, q)
	a = m.M
	if am != 0 {
		goto C
	}
	O = s + q
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if an == 61 {
		goto D
	}
C:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if P != 0 {
		s = P
		t = t + 4
		goto B
	}
	e = i
c:
	u = e
	goto i
D:
	e = O + 1
	goto c
b:
	R = 0
	if f == R {
		B = R
		goto f
	}
	g = f
	goto o
n:
	f = c + -1
	goto b
m:
	f = c + -2
	goto b
l:
	f = c + -3
	goto b
r:
	U = w + -32
	goto s
t:
	W = x + -32
	goto u
w:
	X = A + -32
	goto x
y:
	l = 0
	C = Y - b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+C))))
	if at != 0 {
		h = l
		goto d
	}
	au = 0
	D = *(*int32)(unsafe.Add(a, _consts[31]))
	if D == au {
		h = l
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if Z == 0 {
		h = l
		goto d
	}
	E = Z
	F = D + 4
E:
	av = Fn12687(m, b, E, C)
	a = m.M
	if av != 0 {
		goto F
	}
	aa = E + C
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aw == 61 {
		goto G
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab != 0 {
		E = ab
		F = F + 4
		goto E
	}
	h = l
d:
	G = h
	goto z
G:
	h = aa + 1
	goto d
A:
	o = 0
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	if ax == 0 {
		goto I
	}
	ac = o + 1
	if l2 != ac {
		o = ac
		goto H
	}
	d = 0
	goto a
I:
	if !(uint32(o) < uint32(l2)) {
		d = 0
		goto a
	}
	ad = 1
	if l1 == 0 {
		d = ad
		goto a
	}
	if l2 == 1 {
		p = l1
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ae&255 == 0 {
		p = l1
		goto e
	}
	af = ae
	H = l1
	I = l2 + -1
	J = n + 1
J:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(af)
	K = H + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ag == 0 {
		p = K
		goto e
	}
	ah = 1
	if uint32(ah) < uint32(I) {
		af = ag
		H = K
		I = I + -1
		J = J + ah
		goto J
	}
	p = K
e:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ay)
	d = ad
	goto a
}
func Fn2401(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, i, d, S, T, s, U, t, V, u, v, W, X, j, b int32
	var Y, Z, w, aa, x, ab, y, z, ac, ad, k, c, ae, af, ag, A int32
	var ah, B, ai, C, aj, D, e, E, f, F, l, n, ak, al, G, g int32
	var H, am, I, o, J, K, h, p, L, q, N, r, O, P int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = m.G0
	i = R - 16
	m.G0 = i
	d = Fn1653(m, Q, i+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if S == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, T, 16900847)
	a = m.M
h:
	m.G0 = i + 16
	if d != -1 {
		goto i
	}
	s = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if t == s {
		u = s
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = V
j:
	if u != 0 {
		goto b
	}
i:
	v = 12
	W = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	X = m.G0
	j = X - 16
	m.G0 = j
	b = Fn1653(m, W, j+v)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Y == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, Z, 16900847)
	a = m.M
k:
	m.G0 = j + 16
	if b != -1 {
		goto l
	}
	w = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if x == w {
		y = w
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = ab
m:
	if y != 0 {
		goto b
	}
l:
	z = 16
	ac = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	ad = m.G0
	k = ad - z
	m.G0 = k
	c = Fn1653(m, ac, k+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, af, 16900847)
	a = m.M
n:
	m.G0 = k + 16
	if c == -1 {
		goto o
	}
	if b <= d {
		goto e
	}
	if c < 1 {
		goto e
	}
	ag = base.I32_div_u_s(b+(d^-1), c)
	e = ag + 1
f:
	E = 0
	if e < E {
		goto c
	}
	if e == 0 {
		f = E
		goto a
	}
	if c < 1 {
		goto p
	}
	if b <= -2147483648-c {
		f = e
		goto a
	}
c:
	h = Fn2147(m, 20212000)
	a = m.M
	if h != 0 {
		goto q
	}
	return 0
g:
	return P
b:
	H = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	I = am + 88
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if o == H {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
d:
	goto c
a:
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	if n == F {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33]))) = al + -1
	Fn2197(m, n)
	a = m.M
	g = n
s:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = f
	*(*int32)(unsafe.Add(a, uint32(g+12))) = c
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	return g
o:
	B = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if C == B {
		D = B
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = aj
t:
	if D != 0 {
		goto b
	}
	if d <= b {
		f = 0
		goto a
	}
	e = d - b
	goto f
e:
	A = 0
	if d <= b {
		f = A
		goto a
	}
	if -1 < c {
		f = A
		goto a
	}
	ah = base.I32_div_u_s(d+(b^-1), 0-c)
	e = ah + 1
	goto f
p:
	if b < c^2147483647 {
		goto c
	}
	f = e
	goto a
r:
	G = Fn2147(m, 20211712)
	a = m.M
	if G == 0 {
		P = F
		goto g
	}
	g = G
	goto s
q:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
u:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
w:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = r
	P = h
	goto g
}
func Fn2551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, bf, h, k, bg, X, b, Y, bh, bi, bj, Z, G, aa, ab, bk int32
	var ac, bl, bm, s, H, bn, j, I, bo, bp, bq, ad, ae, t, l, br int32
	var af, ag, bs, ah, bt, ai, aj, bu, ak, al, am, bv, bw, c, an, bx int32
	var ao, by, ap, bz, bA, bB, bC, n, bD, bE, bF, u, bG, aq, ar, as int32
	var at, bH, J, K, au, bI, v, av, aw, bJ, ax, w, bK, bL, x, y int32
	var bM, bN, ay, az, L, o, aA, aB, z, aC, aD, A, bO, bP, N, aE int32
	var aF, aG, aH, aI, aJ, O, aK, bQ, aL, bR, aM, g, bS, B, C, bT int32
	var bU, aN, i, aO, aP, aQ, aR, aS, P, aT, bV, aU, bW, d, aV, Q int32
	var aW, R, bX, bY, bZ, S, b0, p, aX, b1, T, b2, b3, b4, U, aY int32
	var aZ, b5, r, V, a0, a1, D, a2, a3, a4, a5, a6, b6, a7, a8, a9 int32
	var W, b7, e, E, b8, b9, ca, q, ba, bb, bc, bd, be, f int32
	_, _, _ = bu, bv, bC
	F = 0
	bf = m.G0
	h = bf - 32
	m.G0 = h
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(k+16)))
	X = int32(uint32(bg+-16) >> 2)
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = X + b
	if Y < F {
		f = F
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if bh&2 == 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	bj = *(*int32)(unsafe.Add(a, uint32(k+180)))
	Z = bj + -1
	G = bi + Z*28
	aa = G + 91548
	if 10 < uint32(Z) {
		goto v
	}
	ab = G + 97240
w:
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	if bk == k {
		goto x
	}
	ac = ab
y:
	bl = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	s = bl
z:
	H = 20294892
	bn = m.G0
	j = bn - 16
	m.G0 = j
	I = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if I == 20193232 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if bo&536870912 != 0 {
		goto c
	}
	bp = Fn2627(m, I, 20193232)
	a = m.M
	if bp != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	c = 0
b:
	m.G0 = j + 16
	if c != 0 {
		goto A
	}
	an = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if ao == an {
		ap = an
		goto B
	}
	by = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = by
B:
	if ap != 0 {
		f = F
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 20294892
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bz
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	bC = Fn4103(m, bB, 16858998, h)
	a = m.M
	f = bA
a:
	m.G0 = h + 32
	return f
A:
	n = 0
	if c != 0 {
		goto C
	}
	Fn4147(m, 16960771, 714)
	a = m.M
g:
	ax = -1
D:
	w = ax
h:
	if w < 0 {
		f = n
		goto a
	}
	if b != 0 {
		goto E
	}
	g = 20309452
i:
	if g == 0 {
		f = n
		goto a
	}
	bS = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	if C == bS {
		goto F
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15]))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16]))) = bU + -1
	Fn2197(m, C)
	a = m.M
	i = C
G:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+3836)))
	aR = aQ + 4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = i + -8
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	aT = i + -4
	bV = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS | bV&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = aO
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aO
	aU = aP + 3824
	bW = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bW + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	d = i
H:
	if d == 0 {
		goto j
	}
	if Y <= b {
		goto k
	}
	aV = 20
	Q = b*aV - w*aV
	aW = X
	R = b<<2 + l0 + 16
I:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+120)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	b0 = m.G0
	p = b0 - 16
	m.G0 = p
	aX = Fn3052(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aX
	if aX != 0 {
		goto J
	}
	D = -1
d:
	m.G0 = p + 16
	if D < 0 {
		goto j
	}
	a2 = aW + -1
	if a2 == 0 {
		goto k
	}
	Q = Q + 20
	aW = a2
	R = R + 4
	goto I
u:
	bm = *(*int32)(unsafe.Add(a, uint32(k+132)))
	s = bm
	goto z
v:
	ab = aa
	goto w
x:
	ac = aa
	goto y
c:
	bq = *(*int32)(unsafe.Add(a, _consts[35]))
	if bq != 20225472 {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, _consts[36]))
	if ad != -1 {
		am = ad
		goto l
	}
K:
	ae = Fn2165(m, H)
	a = m.M
	if ae != -1 {
		am = ae
		goto l
	}
	t = 0
	l = Fn4125(m)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l+4)))
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	if br == af {
		goto L
	}
	Fn4105(m, l)
	a = m.M
	c = t
	goto b
l:
	bv = Fn1781(m, s, H, am, j+12)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = bw
	goto b
L:
	ag = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ag != 20193232 {
		goto M
	}
	ai = 17036955
	aj = af
N:
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	bu = Fn4103(m, aj, ai, j)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		c = t
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		c = t
		goto b
	}
	Fn2144(m, l)
	a = m.M
	c = t
	goto b
M:
	bs = Fn2627(m, ag, 20193232)
	a = m.M
	if bs != 0 {
		goto O
	}
	ah = 17036996
P:
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = ah
	aj = bt
	goto N
O:
	ah = 17036955
	goto P
C:
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&1 == 0 {
		bF = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bF, 16951298)
		a = m.M
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(u)) {
		bG = *(*int32)(unsafe.Add(a, uint32(c+12)))
		w = bG * (1 - u&3)
		goto h
	}
	aq = 3
	ar = int32(uint32(u) >> (uint(aq) % 32))
	as = u & aq
	at = ar<<2 + c
	bH = *(*int32)(unsafe.Add(a, uint32(at+8)))
	J = bH
	K = at + 4
	au = ar + -1
Q:
	if 3 < uint32(J) {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	v = bI | J<<30
	av = au + -1
	if 0 < av {
		J = v
		K = K + -4
		au = av
		goto Q
	}
	if v < 0 {
		goto R
	}
	w = v * (1 - as)
	goto h
e:
	bJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bJ, 16803312)
	a = m.M
	goto g
R:
	if uint32(as) < 2 {
		goto e
	}
	aw = -2147483648
	if v == aw {
		ax = aw
		goto D
	}
	goto e
E:
	if -1 < b {
		goto S
	}
	Fn4147(m, 16960884, 40)
	a = m.M
m:
	aM = 0
T:
	g = aM
	goto i
n:
	aA = 0
	aB = b
	z = aA
	aC = aA
U:
	aD = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0+16+z)))
	if aC&aD != 0 {
		N = aD
		goto V
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+85))))
	N = int32(uint32(bP&64) >> 6)
V:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(o+z+16))) = A
	aF = aB + -1
	if aF != 0 {
		aB = aF
		z = z + 4
		aC = N
		goto U
	}
	if N == 0 {
		aM = o
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+3836)))
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	O = o + -8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O
	aK = o + -4
	bQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | bQ&3
	aL = aG + 3824
	bR = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bR + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = O
	g = o
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	o = L
	goto n
S:
	if 20 < uint32(b) {
		goto X
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	x = bL + b<<3
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	if y == bK {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38]))) = bN + -1
	Fn2197(m, y)
	a = m.M
	L = y
	goto o
Y:
	az = Fn4137(m)
	a = m.M
	if az != 0 {
		o = az
		goto n
	}
	goto m
p:
	ay = Fn4222(m, 20216096, b)
	a = m.M
	if ay != 0 {
		L = ay
		goto o
	}
	goto m
X:
	if 536870907 < uint32(b) {
		goto Y
	}
	goto p
q:
	Fn2144(m, d)
	a = m.M
	f = be
	goto a
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = g
	a7 = 17039027
	a8 = 16
	a9 = h + a8
	W = 0
	b7 = m.G0
	e = b7 - a8
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7
	E = Fn4648(m, a7, W)
	a = m.M
	if E < W {
		q = W
		goto f
	}
	if E != 0 {
		goto Z
	}
	q = 20198636
f:
	m.G0 = e + 16
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto r
	}
	Fn2144(m, g)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		f = q
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		f = q
		goto a
	}
	be = q
	goto q
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto s
	}
	Fn2144(m, g)
	a = m.M
s:
	if d == 0 {
		f = n
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		f = n
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 == 0 {
		be = n
		goto q
	}
	f = n
	goto a
F:
	aN = Fn4220(m, 20190240)
	a = m.M
	if aN != 0 {
		i = aN
		goto G
	}
	Fn1777(m, 20193444)
	a = m.M
	d = 0
	goto H
J:
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3054(m, b1, p+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if b2&32 != 0 {
		goto aa
	}
	if T == 20193232 {
		goto ab
	}
	b3 = Fn2627(m, T, 20193232)
	a = m.M
	if b3 == 0 {
		goto ac
	}
ab:
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, b4, 16792923)
	a = m.M
	r = -1
t:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a0 {
		D = r
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a1
	if a1 != 0 {
		D = r
		goto d
	}
	Fn2144(m, V)
	a = m.M
	D = r
	goto d
aa:
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aY + 1
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ + 1
ae:
	b5 = Fn1792(m, d, U, S)
	a = m.M
	r = b5
	goto t
ac:
	Fn4147(m, 16960634, 2799)
	a = m.M
	r = -1
	goto t
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b8
	if E == 1 {
		b9 = Fn4649(m, e+8, e+4)
		a = m.M
		q = b9
		goto f
	}
	ca = Fn4650(m, e+8, e+4, 0, E)
	a = m.M
	q = ca
	goto f
}
func Fn2588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, I, b, d, J, c, o, e, f, p, i, q, j, r, s, k int32
	var t, u, v, l, w, x, y, g, K, z, A, B, C, D, L, E int32
	var N, F, G, H, h int32
	if l0 == 20216096 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	b = 20309452
f:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if c == 0 {
		goto g
	}
	if d < 1 {
		goto b
	}
	if d == 1 {
		t = 0
		goto h
	}
	o = 20
	e = c + o
	f = b + o
	p = 0
i:
	i = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(e+-4))) = i
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	s = 8
	k = p + 2
	if d&2147483646 != k {
		e = e + s
		f = f + s
		p = k
		goto i
	}
	if d&1 == 0 {
		goto b
	}
	t = k
h:
	u = 16
	v = t << 2
	l = *(*int32)(unsafe.Add(a, uint32(b+u+v)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c+u+v))) = l
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	g = c + -8
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K != 0 {
		h = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	D = c + -4
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | L&3
	E = z + 3824
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	return c
a:
	return h
d:
	if l1 != 0 {
		goto m
	}
	return 20309452
e:
	n = Fn570(m, l1)
	a = m.M
	if n != 0 {
		b = n
		goto f
	}
	return 0
m:
	I = Fn570(m, l1)
	a = m.M
	h = I
	goto a
g:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		h = F
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		h = F
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn2679(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, c, o, d, p, e, q, f, r, g, s, h, t, i int32
	var u, j, v, k int32
	var w, x, y, z, A, B, C, D, E, F int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	if l == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
		if b == 0 {
		} else {
			w = *(*int64)(unsafe.Add(a, _consts[41]))
			Fn2680(m, l0, b, 0, base.B2i32(w == 1))
			a = m.M
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
		if n == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
			if c == 0 {
			} else {
				x = *(*int64)(unsafe.Add(a, _consts[43]))
				Fn2680(m, l0, c, 0, base.B2i32(x == 1))
				a = m.M
			}
			o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
			if o == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
				if d == 0 {
				} else {
					y = *(*int64)(unsafe.Add(a, _consts[45]))
					Fn2680(m, l0, d, 0, base.B2i32(y == 1))
					a = m.M
				}
				p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
				if p == 0 {
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
					if e == 0 {
					} else {
						z = *(*int64)(unsafe.Add(a, _consts[47]))
						Fn2680(m, l0, e, 0, base.B2i32(z == 1))
						a = m.M
					}
					q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
					if q == 0 {
					} else {
						f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
						if f == 0 {
						} else {
							A = *(*int64)(unsafe.Add(a, _consts[49]))
							Fn2680(m, l0, f, 0, base.B2i32(A == 1))
							a = m.M
						}
						r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
						if r == 0 {
						} else {
							g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
							if g == 0 {
							} else {
								B = *(*int64)(unsafe.Add(a, _consts[51]))
								Fn2680(m, l0, g, 0, base.B2i32(B == 1))
								a = m.M
							}
							s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
							if s == 0 {
							} else {
								h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
								if h == 0 {
								} else {
									C = *(*int64)(unsafe.Add(a, _consts[53]))
									Fn2680(m, l0, h, 0, base.B2i32(C == 1))
									a = m.M
								}
								t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
								if t == 0 {
								} else {
									i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
									if i == 0 {
									} else {
										D = *(*int64)(unsafe.Add(a, _consts[55]))
										Fn2680(m, l0, i, 0, base.B2i32(D == 1))
										a = m.M
									}
									u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
									if u == 0 {
									} else {
										j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
										if j == 0 {
										} else {
											E = *(*int64)(unsafe.Add(a, _consts[57]))
											Fn2680(m, l0, j, 0, base.B2i32(E == 1))
											a = m.M
										}
										v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
										if v == 0 {
										} else {
											k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58])))
											if k == 0 {
											} else {
												F = *(*int64)(unsafe.Add(a, _consts[59]))
												Fn2680(m, l0, k, 0, base.B2i32(F == 1))
												a = m.M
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
	return
}
func Fn2685(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, c, aB, aC, g, B, aD, aE, C, aF, f, D, aG, aH, E, s int32
	var F, G, aI, H, I, aJ, aK, aL, aM, aN, t, J, K, aO, h, L int32
	var aP, N, o, O, P, aQ, aR, u, Q, R, b, aS, p, S, v, aT int32
	var T, w, U, aU, aV, V, aW, x, n, W, X, i, Y, aX, Z, aY int32
	var j, aa, aZ, a0, ab, ac, ad, a1, ae, y, af, ag, z, ah, ai, a2 int32
	var aj, ak, a3, al, a4, A, am, an, a5, k, ao, a6, a7, q, ap, aq int32
	var ar, a8, as, at, a9, l, au, ba, bb, r, av, aw, ax, d, ay, az int32
	var e int32
	_ = aN
	aA = m.G0
	c = aA - 64
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aB != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aC = m.G0
	g = aC - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	B = g + 12
	Fn2994(m, B)
	a = m.M
	aD = Fn3065(m, B, 16997854, c)
	a = m.M
	if -1 < aD {
		goto j
	}
	Fn2998(m, g+12)
	a = m.M
	C = 0
k:
	m.G0 = g + 48
	e = C
a:
	m.G0 = c + 64
	return e
i:
	aF = m.G0
	f = aF - 16
	m.G0 = f
	D = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if D&512 == 0 {
		goto l
	}
	if D&2 == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	E = aH + -1
	s = aG + E*28
	F = s + 91548
	if 10 < uint32(E) {
		goto n
	}
	G = s + 97240
o:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	if aI == l0 {
		goto p
	}
	H = G
q:
	I = H + 16
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = Fn1799(m, aJ, 20279936, f+12)
	a = m.M
	if aK != 0 {
		goto c
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[60]))
	aN = Fn4103(m, aM, 16966638, aL)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	if h != 0 {
		goto s
	}
	L = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	N = aP + 88
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if o == L {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	b = 0
d:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aS&2 == 0 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+440)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		i = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
	i = p
f:
	if b != 0 {
		goto u
	}
	Y = 12
	aX = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX
	Z = c + 16
	aY = m.G0
	j = aY - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	aa = j + Y
	Fn2994(m, aa)
	a = m.M
	aZ = Fn3065(m, aa, 16999127, Z)
	a = m.M
	if -1 < aZ {
		goto v
	}
	Fn2998(m, j+12)
	a = m.M
	ab = 0
w:
	m.G0 = j + 48
	d = ab
b:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		e = d
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		e = d
		goto a
	}
	Fn2144(m, i)
	a = m.M
	e = d
	goto a
j:
	aE = Fn3011(m, g+12)
	a = m.M
	C = aE
	goto k
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if aR&16 == 0 {
		goto x
	}
	b = h
	goto d
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = Fn12692(m, t, 46)
	a = m.M
	if J == 0 {
		goto y
	}
	K = Fn3049(m, t, J-t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	if K == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3209(m, aO, f+12)
	a = m.M
	goto c
m:
	I = l0 + 132
	goto r
n:
	G = F
	goto o
p:
	H = F
	goto q
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 20285136
	goto c
x:
	u = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		b = u
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		b = u
		goto d
	}
	Fn2144(m, h)
	a = m.M
	b = u
	goto d
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aT = Fn12685(m, v)
	a = m.M
	T = Fn12676(m, v, 46, aT+1)
	a = m.M
	if T != 0 {
		goto z
	}
	w = v
A:
	U = Fn12685(m, w)
	a = m.M
	if -1 < U {
		goto B
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aV, 16900328)
	a = m.M
	x = aU
C:
	if x != 0 {
		i = x
		goto f
	}
	n = 0
	if b == n {
		e = n
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		e = n
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		e = n
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = n
	goto a
z:
	w = T + 1
	goto A
B:
	V = 0
	aW = Fn3050(m, w, U, 1, V, V)
	a = m.M
	x = aW
	goto C
u:
	ac = 20285136
	if b != ac {
		goto D
	}
	am = 1
E:
	if am != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	an = c + 32
	a5 = m.G0
	k = a5 - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	ao = k + 12
	Fn2994(m, ao)
	a = m.M
	a6 = Fn3065(m, ao, 16999150, an)
	a = m.M
	if -1 < a6 {
		goto G
	}
	Fn2998(m, k+12)
	a = m.M
	q = 0
H:
	m.G0 = k + 48
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		d = q
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq == 0 {
		ax = q
		goto g
	}
	d = q
	goto b
v:
	a0 = Fn3011(m, j+12)
	a = m.M
	ab = a0
	goto w
g:
	Fn2144(m, b)
	a = m.M
	d = ax
	goto b
F:
	ar = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a8
	as = 48
	at = c + as
	a9 = m.G0
	l = a9 - as
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = at
	au = l + ar
	Fn2994(m, au)
	a = m.M
	ba = Fn3065(m, au, 16999127, at)
	a = m.M
	if -1 < ba {
		goto I
	}
	Fn2998(m, l+12)
	a = m.M
	r = 0
J:
	m.G0 = l + 48
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		d = r
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		d = r
		goto b
	}
	ax = r
	goto g
D:
	ad = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[61]))
	ae = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if a1 != ae {
		A = ad
		goto h
	}
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	af = 2
	ag = 7
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ah = int32(uint32(z)>>(uint(af)%32)) & ag
	if int32(uint32(y)>>(uint(af)%32))&ag != ah {
		A = ad
		goto h
	}
	if z&32 == 0 {
		goto K
	}
	if z&64 != 0 {
		goto L
	}
	ai = 28
M:
	aj = b + ai
N:
	if y&32 == 0 {
		goto O
	}
	if y&64 != 0 {
		goto P
	}
	ak = 28
Q:
	al = ac + ak
R:
	a4 = Fn12675(m, aj, al, ah*ae)
	a = m.M
	A = base.B2i32(a4 == 0)
h:
	am = A
	goto E
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aj = a2
	goto N
L:
	ai = 20
	goto M
O:
	a3 = *(*int32)(unsafe.Add(a, _consts[63]))
	al = a3
	goto R
P:
	ak = 20
	goto Q
G:
	a7 = Fn3011(m, k+12)
	a = m.M
	q = a7
	goto H
I:
	bb = Fn3011(m, l+12)
	a = m.M
	r = bb
	goto J
}
func Fn2707(m *base.Module, l0 int32) int32 {
	a := m.M
	var az, c, d, aA, f, C, aB, aC, D, r, E, F, aD, G, H, aE int32
	var aF, aG, aH, aI, s, I, J, aJ, g, K, aK, L, n, N, O, aL int32
	var aM, t, P, Q, b, aN, o, R, u, aO, S, v, T, aP, aQ, U int32
	var aR, w, x, V, W, y, h, X, aS, aT, i, Y, aU, aV, Z, aa int32
	var ab, aW, ac, z, ad, ae, A, af, ag, aX, ah, ai, aY, aj, aZ, B int32
	var ak, al, a0, j, am, a1, a2, p, an, ao, ap, a3, aq, a4, k, ar int32
	var a5, a6, q, as, at, au, e, av, aw, ax, ay, l int32
	_ = aI
	az = m.G0
	c = az - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = m.G0
	f = aA - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if C&512 == 0 {
		goto i
	}
	if C&2 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = *(*int32)(unsafe.Add(a, uint32(d+180)))
	D = aC + -1
	r = aB + D*28
	E = r + 91548
	if 10 < uint32(D) {
		goto k
	}
	F = r + 97240
l:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	if aD == d {
		goto m
	}
	G = F
n:
	H = G + 16
o:
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	aF = Fn1799(m, aE, 20279936, f+12)
	a = m.M
	if aF != 0 {
		goto c
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[60]))
	aI = Fn4103(m, aH, 16966638, aG)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	if g != 0 {
		goto p
	}
	K = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	L = aK + 88
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if n == K {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	b = 0
d:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if aN&2 == 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+440)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		h = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
	h = o
f:
	if b != 0 {
		goto r
	}
	X = 12
	aS = *(*int32)(unsafe.Add(a, uint32(d+X)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	aT = m.G0
	i = aT - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	Y = i + X
	Fn2994(m, Y)
	a = m.M
	aU = Fn3065(m, Y, 16997680, c)
	a = m.M
	if -1 < aU {
		goto s
	}
	Fn2998(m, i+12)
	a = m.M
	Z = 0
t:
	m.G0 = i + 48
	e = Z
a:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		l = e
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		l = e
		goto b
	}
	ax = e
	ay = h
u:
	Fn2144(m, ay)
	a = m.M
	l = ax
b:
	m.G0 = c + 48
	return l
p:
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+87))))
	if aM&16 == 0 {
		goto v
	}
	b = g
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(d+12)))
	I = Fn12692(m, s, 46)
	a = m.M
	if I == 0 {
		goto w
	}
	J = Fn3049(m, s, I-s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	if J == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3209(m, aJ, f+12)
	a = m.M
	goto c
j:
	H = d + 132
	goto o
k:
	F = E
	goto l
m:
	G = E
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 20285136
	goto c
v:
	t = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		b = t
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		b = t
		goto d
	}
	Fn2144(m, g)
	a = m.M
	b = t
	goto d
q:
	u = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aO = Fn12685(m, u)
	a = m.M
	S = Fn12676(m, u, 46, aO+1)
	a = m.M
	if S != 0 {
		goto x
	}
	v = u
y:
	T = Fn12685(m, v)
	a = m.M
	if -1 < T {
		goto z
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aQ, 16900328)
	a = m.M
	w = aP
A:
	if w != 0 {
		h = w
		goto f
	}
	x = 0
	if b == x {
		l = x
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		l = x
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	y = 0
	if W == y {
		ax = y
		ay = b
		goto u
	}
	l = y
	goto b
x:
	v = S + 1
	goto y
z:
	U = 0
	aR = Fn3050(m, v, T, 1, U, U)
	a = m.M
	w = aR
	goto A
r:
	aa = 20285136
	if b != aa {
		goto B
	}
	ak = 1
C:
	if ak != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	al = c + 16
	a0 = m.G0
	j = a0 - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = al
	am = j + 12
	Fn2994(m, am)
	a = m.M
	a1 = Fn3065(m, am, 16997800, al)
	a = m.M
	if -1 < a1 {
		goto E
	}
	Fn2998(m, j+12)
	a = m.M
	p = 0
F:
	m.G0 = j + 48
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		e = p
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao == 0 {
		au = p
		goto g
	}
	e = p
	goto a
s:
	aV = Fn3011(m, i+12)
	a = m.M
	Z = aV
	goto t
g:
	Fn2144(m, b)
	a = m.M
	e = au
	goto a
D:
	ap = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(d+ap)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a3
	aq = c + 32
	a4 = m.G0
	k = a4 - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	ar = k + ap
	Fn2994(m, ar)
	a = m.M
	a5 = Fn3065(m, ar, 16997680, aq)
	a = m.M
	if -1 < a5 {
		goto G
	}
	Fn2998(m, k+12)
	a = m.M
	q = 0
H:
	m.G0 = k + 48
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		e = q
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		e = q
		goto a
	}
	au = q
	goto g
B:
	ab = 0
	aW = *(*int32)(unsafe.Add(a, _consts[61]))
	ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aW != ac {
		B = ab
		goto h
	}
	z = *(*int32)(unsafe.Add(a, _consts[62]))
	ad = 2
	ae = 7
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = int32(uint32(A)>>(uint(ad)%32)) & ae
	if int32(uint32(z)>>(uint(ad)%32))&ae != af {
		B = ab
		goto h
	}
	if A&32 == 0 {
		goto I
	}
	if A&64 != 0 {
		goto J
	}
	ag = 28
K:
	ah = b + ag
L:
	if z&32 == 0 {
		goto M
	}
	if z&64 != 0 {
		goto N
	}
	ai = 28
O:
	aj = aa + ai
P:
	aZ = Fn12675(m, ah, aj, af*ac)
	a = m.M
	B = base.B2i32(aZ == 0)
h:
	ak = B
	goto C
I:
	aX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ah = aX
	goto L
J:
	ag = 20
	goto K
M:
	aY = *(*int32)(unsafe.Add(a, _consts[63]))
	aj = aY
	goto P
N:
	ai = 20
	goto O
E:
	a2 = Fn3011(m, j+12)
	a = m.M
	p = a2
	goto F
G:
	a6 = Fn3011(m, k+12)
	a = m.M
	q = a6
	goto H
}
func Fn2771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, g, U, p, V, W, X, Y, Z, q, aa, r, ab, ac, s, h int32
	var t, u, ad, v, w, b, x, ae, i, af, ag, ah, y, z, ai, j int32
	var A, k, B, l, aj, e, n, ak, al, am, an, ao, C, D, d, ap int32
	var E, F, aq, G, ar, H, I, as, J, K, L, at, f, N, O, P int32
	var au, Q, R, o, av, S, aw, c int32
	_, _ = X, as
	T = m.G0
	g = T - 16
	m.G0 = g
	if l1 != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, U, 16913030)
	a = m.M
	c = -1
a:
	m.G0 = g + 16
	return c
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if p&256 != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(g))) = V
		W = *(*int32)(unsafe.Add(a, _consts[6]))
		X = Fn4103(m, W, 17047149, g)
		a = m.M
		c = -1
		goto a
	}
	if l1 == 20198636 {
		r = p
		goto l
	}
	if l1 != 0 {
		goto m
	}
	q = 0
n:
	if q == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	r = aa
l:
	if r&2 == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	s = ac + -1
	h = ab + s*28
	t = h + 91548
	if 10 < uint32(s) {
		goto q
	}
	u = h + 97240
r:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	if ad == l0 {
		goto s
	}
	v = u
t:
	w = v + 16
u:
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	if b == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
d:
	ae = 20276948
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if af&32 != 0 {
		goto v
	}
	if i == 20193232 {
		goto w
	}
	ag = Fn2627(m, i, 20193232)
	a = m.M
	if ag == 0 {
		goto x
	}
w:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ah, 16792923)
	a = m.M
	j = -1
e:
	if -1 < j {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = -1
		goto a
	}
	k = -1
	B = A + k
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		c = k
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = k
	goto a
o:
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aw, 16919525)
	a = m.M
	c = -1
	goto a
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+64)))
	q = base.B2i32(Z != 0)
	goto n
p:
	w = l0 + 132
	goto u
q:
	u = t
	goto r
s:
	v = t
	goto t
y:
	if l1 == 20198636 {
		goto f
	}
	l = 20277024
	aj = m.G0
	e = aj - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if ak&32 != 0 {
		goto z
	}
	if n == 20193232 {
		goto A
	}
	al = Fn2627(m, n, 20193232)
	a = m.M
	if al == 0 {
		goto B
	}
A:
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, am, 16879578)
	a = m.M
	f = -1
b:
	m.G0 = e + 16
	if f != -1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	P = -1
	au = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if au != 0 {
		S = P
		goto h
	}
	c = P
	goto a
v:
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = y + 1
C:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
D:
	ai = Fn1792(m, b, ae, l1)
	a = m.M
	j = ai
	goto e
x:
	Fn4147(m, 16960634, 2799)
	a = m.M
	j = -1
	goto e
h:
	Fn2618(m, l0)
	a = m.M
	c = S
	goto a
f:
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
	o = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if av == o {
		c = o
		goto a
	}
	S = o
	goto h
z:
	an = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if an != 0 {
		goto E
	}
	f = 0
	goto b
B:
	Fn4147(m, 16960634, 3288)
	a = m.M
	f = -1
	goto b
E:
	ao = *(*int32)(unsafe.Add(a, _consts[65]))
	if ao != 20225472 {
		goto F
	}
	C = *(*int32)(unsafe.Add(a, _consts[66]))
	if C != -1 {
		L = C
		goto j
	}
F:
	D = Fn2165(m, l)
	a = m.M
	if D != -1 {
		L = D
		goto j
	}
	d = Fn4125(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if ap == E {
		goto G
	}
	Fn4105(m, d)
	a = m.M
c:
	f = -1
	goto b
j:
	at = Fn1821(m, b, l, L, 0)
	a = m.M
	f = at
	goto b
G:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F != 20193232 {
		goto H
	}
	H = 17036955
	I = E
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	as = Fn4103(m, I, H, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
H:
	aq = Fn2627(m, F, 20193232)
	a = m.M
	if aq != 0 {
		goto J
	}
	G = 17036996
K:
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G
	I = ar
	goto I
J:
	G = 17036955
	goto K
}
func Fn2998(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn3151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var u, l, v, w, e, n, f, x, d, i, y, z, A, o, p, B int32
	var C, g, a, D, Y, j, E, Z, q, aa, F, h, G, H, I, J int32
	var K, L, r, N, O, P, Q, R, s, S, T, t, U, V, c, W int32
	var X, k int32
	_ = aa
	u = 16
	l = *(*int32)(unsafe.Add(b, uint32(l0+u)))
	v = 2
	w = 7
	e = int32(uint32(l)>>(uint(v)%32)) & w
	n = *(*int32)(unsafe.Add(b, uint32(l1+u)))
	f = int32(uint32(n)>>(uint(v)%32)) & w
	if uint32(e) < uint32(f) {
		k = 0
		goto b
	}
	x = 8
	d = *(*int32)(unsafe.Add(b, uint32(l1+x)))
	i = *(*int32)(unsafe.Add(b, uint32(l0+x)))
	if i < l3 {
		o = i
		goto c
	}
	if l3 <= -1 {
		goto e
	}
	o = l3
c:
	p = 0
	B = i + l2
	if p < B {
		goto f
	}
	C = p
g:
	if l2 < 0 {
		goto h
	}
	g = l2
i:
	a = o - g
	if a < d {
		k = p
		goto b
	}
	if l&32 == 0 {
		goto j
	}
	if l&64 != 0 {
		goto k
	}
	D = 28
l:
	j = l0 + D
m:
	if n&32 == 0 {
		goto n
	}
	if n&64 != 0 {
		goto o
	}
	E = 28
p:
	q = l1 + E
q:
	aa = base.B2i32(f == e)
	if f == e {
		h = q
		goto d
	}
	F = Fn3152(m, f, q, d, e)
	b = m.M
	if F != 0 {
		h = F
		goto d
	}
	W = 0
	X = -1
r:
	Fn2365(m, W)
	b = m.M
	k = X
b:
	return k
e:
	y = i + l3
	z = 0
	if z < y {
		goto s
	}
	A = z
t:
	o = A
	goto c
s:
	A = y
	goto t
f:
	C = B
	goto g
h:
	g = C
	goto i
j:
	Y = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	j = Y
	goto m
k:
	D = 20
	goto l
n:
	Z = *(*int32)(unsafe.Add(b, uint32(l1+28)))
	q = Z
	goto q
o:
	E = 20
	goto p
d:
	switch e + -1 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	G = 0
	if a < G {
		c = G
		goto a
	}
	if d != 0 {
		goto x
	}
	H = a + 1
	if H < a {
		goto y
	}
	I = H
z:
	c = I
a:
	if f == e {
		k = c
		goto b
	}
	W = h
	X = c
	goto r
x:
	t = 0
	U = Fn3155(m, j+g, a, h, d, 2147483647, t)
	b = m.M
	if t < U {
		goto A
	}
	V = t
B:
	c = V
	goto a
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	P = 0
	if a < P {
		c = P
		goto a
	}
	if d != 0 {
		goto C
	}
	Q = a + 1
	if Q < a {
		goto D
	}
	R = Q
E:
	c = R
	goto a
u:
	J = 0
	if a < J {
		c = J
		goto a
	}
	if d != 0 {
		goto F
	}
	K = a + 1
	if K < a {
		goto G
	}
	L = K
H:
	c = L
	goto a
y:
	I = 2147483647
	goto z
F:
	r = 0
	N = Fn3153(m, j+g<<1, a, h, d, 2147483647, r)
	b = m.M
	if r < N {
		goto I
	}
	O = r
J:
	c = O
	goto a
G:
	L = 2147483647
	goto H
I:
	O = N
	goto J
C:
	s = 0
	S = Fn3154(m, j+g<<2, a, h, d, 2147483647, s)
	b = m.M
	if s < S {
		goto K
	}
	T = s
L:
	c = T
	goto a
D:
	R = 2147483647
	goto E
K:
	T = S
	goto L
A:
	V = U
	goto B
}
func Fn3310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, n, o, C, p, f, q, r, ae, D, af, ag, E, ah, ai, F int32
	var aj, i, G, c, H, s, I, j, k, ak, t, u, v, w, b, g int32
	var x, J, al, K, am, L, an, N, ao, O, ap, P, aq, y, z, ar int32
	var as, at, au, Q, R, av, S, l, T, aw, U, ax, V, W, d, e int32
	var ay, az, A, X, B, Y, Z, aA, aB, aa, ab, ac, ad int32
	_, _ = au, ay
	if l1 < l2 {
		goto i
	}
	h = l1
j:
	if l1 < l2 {
		goto k
	}
	c = h
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	H = 4
	s = l3 + H
	*(*int32)(unsafe.Add(a, uint32(s))) = l1
	I = 8
	j = l3 + I
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(l5+12))) = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = l0
	*(*int32)(unsafe.Add(a, uint32(l5+H))) = c
	*(*int32)(unsafe.Add(a, uint32(l5+I))) = l2
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak <= k {
		S = -1
		goto b
	}
	t = 0
	u = k
	v = k << 2
	w = k << 1
l:
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	x = g & 32
	switch int32(uint32(g)>>2)&7 + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if x == 0 {
		goto o
	}
	if g&64 != 0 {
		goto p
	}
	O = 28
q:
	P = b + O
r:
	aq = *(*int32)(unsafe.Add(a, uint32(P+v)))
	y = aq
c:
	z = Fn3019(m, y)
	a = m.M
	if 0 <= z {
		goto s
	}
	l = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	if l != -1 {
		goto e
	}
	T = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if U == T {
		V = T
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = ax
t:
	if V == 0 {
		goto e
	}
	return 0
i:
	h = l2
	goto j
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = n & 32
	if n&64 != 0 {
		goto u
	}
	C = 28
v:
	p = l0 + C
	f = l1
	q = l1 << 2
	r = l1 << 1
w:
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if o != 0 {
		F = p
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	F = ai
z:
	aj = *(*int32)(unsafe.Add(a, uint32(F+q)))
	i = aj
f:
	if i == 91 {
		c = f
		goto a
	}
	if i == 46 {
		c = f
		goto a
	}
	G = f + 1
	if h != G {
		f = G
		q = q + 4
		r = r + 2
		goto w
	}
	c = h
	goto a
u:
	C = 20
	goto v
y:
	if o != 0 {
		E = p
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	E = ag
A:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(E+r))))
	i = ah
	goto f
x:
	if o != 0 {
		D = p
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	D = ae
B:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D+f))))
	i = af
	goto f
b:
	l = S
	goto d
C:
	S = Q
	goto b
n:
	if x == 0 {
		goto D
	}
	if g&64 != 0 {
		goto E
	}
	L = 28
F:
	N = b + L
G:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(N+w))))
	y = ao
	goto c
m:
	if x == 0 {
		goto H
	}
	if g&64 != 0 {
		goto I
	}
	J = 28
J:
	K = b + J
K:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(K+u))))
	y = am
	goto c
H:
	al = *(*int32)(unsafe.Add(a, uint32(b+28)))
	K = al
	goto K
I:
	J = 20
	goto J
D:
	an = *(*int32)(unsafe.Add(a, uint32(b+28)))
	N = an
	goto G
E:
	L = 20
	goto F
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
	P = ap
	goto r
p:
	O = 20
	goto q
s:
	ar = base.I32_div_u_s(z^2147483647, int32(10))
	if !(t <= ar) {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[3]))
		au = Fn4103(m, at, 16901717, as)
		a = m.M
		l = -1
		goto d
	}
	Q = z + t*10
	R = u + 1
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if R < av {
		t = Q
		u = R
		v = v + 4
		w = w + 2
		goto l
	}
	goto C
e:
	W = 1
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = base.B2i32(e <= d)
	if e <= d {
		A = W
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(l4)))
	A = base.B2i32(az != -1)
L:
	if l6 == 0 {
		ad = W
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(X == 0)&A != 1 {
		Y = X
		goto M
	}
	if d < e {
		goto N
	}
	B = 1
O:
	*(*int32)(unsafe.Add(a, uint32(l6))) = B
	Y = B
M:
	if A == 0 {
		goto P
	}
	if Y != 2 {
		goto Q
	}
	if d < e {
		goto R
	}
	Z = 16903001
S:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aB, Z)
	a = m.M
	return aA
g:
	return ad
N:
	B = 2
	goto O
h:
	aa = l6 + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + ac
	ad = ac
	goto g
P:
	if e <= d {
		goto h
	}
	return 1
Q:
	if e <= d {
		goto h
	}
	Z = 16886594
	goto S
R:
	return 1
}
func Fn3324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, b, h, ar, F, o, p, G, H, I, q, J, as, K, r, s int32
	var L, i, at, N, t, u, O, P, Q, v, R, au, S, w, x, T int32
	var y, U, k, l, av, aw, V, e, W, X, Y, Z, z, aa, ax, ab int32
	var ay, f, g, d, ac, ad, ae, af, A, ag, az, ah, aA, B, ai, aj int32
	var C, aB, aC, D, ak, al, E, am, an, j, n, ao, ap, aD, c int32
	aq = m.G0
	b = aq - 16
	m.G0 = b
	if l0 == 20198636 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if ar < 0 {
		goto b
	}
	if h == 20212492 {
		goto b
	}
	if h == 20179100 {
		goto b
	}
	F = 20179100
	o = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if o != 0 {
		goto j
	}
	p = h
k:
	if p != F {
		goto l
	}
	s = 1
f:
	if s != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L == 20227892 {
		goto b
	}
	if L == 20221800 {
		goto b
	}
	c = 20199428
a:
	m.G0 = b + 16
	return c
b:
	if l1 == 20198636 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if at < 0 {
		goto c
	}
	if i == 20212492 {
		goto c
	}
	if i == 20179100 {
		goto c
	}
	N = 20179100
	t = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if t != 0 {
		goto m
	}
	u = i
n:
	if u != N {
		goto o
	}
	x = 1
g:
	if x != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if T == 20227892 {
		goto c
	}
	if T == 20221800 {
		goto c
	}
	c = 20199428
	goto a
d:
	s = r
	goto f
j:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if I < 1 {
		r = H
		goto d
	}
	q = o + 16
	J = I
p:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if as == F {
		goto q
	}
	K = J + -1
	if K == 0 {
		r = H
		goto d
	}
	q = q + 4
	J = K
	goto p
r:
	r = 0
	goto d
l:
	G = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if G != 0 {
		p = G
		goto k
	}
	goto r
q:
	s = 1
	goto f
c:
	y = 0
	U = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	if l == U {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = aw + -1
	Fn2197(m, l)
	a = m.M
	e = l
t:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(W+3836)))
	Y = X + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = e + -8
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	aa = e + -4
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | ax&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = y
	*(*int32)(unsafe.Add(a, uint32(e+8))) = y
	ab = W + 3824
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	f = e
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		c = y
		goto a
	}
	g = 0
	d = Fn2624(m, 20213584, g)
	a = m.M
	if d == g {
		B = g
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	A = d + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = d + -4
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | az&3
	ah = ac + 3824
	aA = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	B = d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	if B != 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		c = g
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		c = g
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = g
	goto a
e:
	x = w
	goto g
m:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if Q < 1 {
		w = P
		goto e
	}
	v = t + 16
	R = Q
x:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au == N {
		goto y
	}
	S = R + -1
	if S == 0 {
		w = P
		goto e
	}
	v = v + 4
	R = S
	goto x
z:
	w = 0
	goto e
o:
	O = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if O != 0 {
		u = O
		goto n
	}
	goto z
y:
	x = 1
	goto g
A:
	f = U
	goto u
s:
	V = Fn4220(m, 20187664)
	a = m.M
	if V == 0 {
		goto A
	}
	e = V
	goto t
w:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	aB = Fn3325(m, b, l0)
	a = m.M
	if aB == C {
		goto B
	}
	aC = Fn3325(m, b, l1)
	a = m.M
	if aC != 0 {
		goto C
	}
B:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	if al != 0 {
		goto h
	}
	Fn2144(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	if an != 0 {
		goto i
	}
	Fn2144(m, E)
	a = m.M
i:
	j = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == j {
		c = j
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		c = j
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		c = j
		goto a
	}
	Fn2144(m, n)
	a = m.M
	c = j
	goto a
C:
	aD = Fn3326(m, b)
	a = m.M
	c = aD
	goto a
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, b, l, O, n, q, P, Q, R, t, g, u, e, o, v int32
	var r, w, S, T, f, x, U, y, c, z, A, d, B, C, D, V int32
	var W, X, Y, h, E, F, G, i, s, Z, H, aa, ab, j, I, J int32
	var K, ac, ad, ae, af, k int32
	var p int64
	_, _ = W, ad
	L = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	O = m.G0
	n = O - 16
	m.G0 = n
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20193232 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if P&536870912 != 0 {
		goto c
	}
	Q = Fn2627(m, q, 20193232)
	a = m.M
	if Q != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2698)
	a = m.M
	c = 0
a:
	m.G0 = n + 16
	if c == 0 {
		k = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	d = Fn1442(m, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[68]))
	if D == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	W = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, V)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+24)))
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
d:
	if d == 0 {
		k = z
		goto b
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	if l2 != 0 {
		goto i
	}
	h = l1
j:
	if h == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
e:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F < 1073741824 {
		goto k
	}
	G = d | 1
l:
	i = 0
	s = Fn3727(m, l, G, h, b+32, i, i, i)
	a = m.M
	if s == i {
		j = i
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+8)))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[70])))
	if H != 0 {
		goto m
	}
	aa = Fn3728(m, l, s, 0)
	a = m.M
	j = aa
f:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		k = j
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		k = j
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[68]))
	if K == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[69]))
	ad = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, ac)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	m.T0[af].(func(*base.Module, int32))(m, d)
	a = m.M
	k = j
b:
	m.G0 = b + 64
	return k
c:
	R = *(*int32)(unsafe.Add(a, _consts[67]))
	t = Fn1781(m, l1, 20277264, R, n+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if g == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u < 1073741824 {
		goto p
	}
	e = g | 1
q:
	if t != -3 {
		goto r
	}
	c = 0
	goto a
s:
	r = e & -2
	w = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if w == 20198044 {
		goto t
	}
	S = Fn2627(m, w, 20198044)
	a = m.M
	if S == 0 {
		f = r
		goto u
	}
t:
	T = *(*int32)(unsafe.Add(a, uint32(r+8)))
	f = T
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
v:
	if e&1 != 0 {
		c = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	y = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		c = f
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = f
	goto a
g:
	o = Fn3776(m)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
	c = o
	goto a
r:
	if e != 1 {
		goto s
	}
	goto g
o:
	if t != -3 {
		goto g
	}
	c = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	e = g
	goto q
i:
	h = l2
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	G = d
	goto l
m:
	ab = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l, s, 0)
	a = m.M
	j = ab
	goto f
}
func Fn3730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, b, q, r, O, P, s, c, t, u, v, d, w, e, f, Q int32
	var g, l, R, x, S, y, T, n, z, h, A, U, B, i, C, o int32
	var V, D, E, F, p, W, G, H, j, k, I, X, J, K, Y, L int32
	_ = P
	N = m.G0
	b = N - 48
	m.G0 = b
	if l2 < 11 {
		goto f
	}
	q = Fn2362(m, l2<<2+4)
	a = m.M
	if q == 0 {
		goto g
	}
	r = q + 4
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	c = r
h:
	t = 3
	u = l2 & t
	if uint32(l2+-1) < uint32(t) {
		z = 0
		goto i
	}
	v = 0
	d = v
	w = v
j:
	e = c + d
	f = l1 + d
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = Q & g
	l = 4
	R = *(*int32)(unsafe.Add(a, uint32(f+l)))
	*(*int32)(unsafe.Add(a, uint32(e+l))) = R & g
	x = 8
	S = *(*int32)(unsafe.Add(a, uint32(f+x)))
	*(*int32)(unsafe.Add(a, uint32(e+x))) = S & g
	y = 12
	T = *(*int32)(unsafe.Add(a, uint32(f+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = T & g
	n = w + l
	if l2&-4 != n {
		d = d + 16
		w = n
		goto j
	}
	if u == 0 {
		i = c
		goto a
	}
	z = n
i:
	h = z << 2
	A = u
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = U & -2
	B = A + -1
	if B != 0 {
		h = h + 4
		A = B
		goto k
	}
	i = c
a:
	C = -2
	o = l3 & C
	if o == 0 {
		D = l2
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(o+8)))
	D = l2 - V
l:
	E = Fn859(m, l0&C, i, D|-2147483648, o)
	a = m.M
	F = i + -4
	if F == b {
		p = E
		goto b
	}
	Fn2365(m, F)
	a = m.M
	p = E
b:
	if l3&1 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = W + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, l3)
	a = m.M
c:
	if l2+-1 < 0 {
		goto m
	}
	H = l2
	j = l2<<2 + l1 + -4
n:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if k&I != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	J = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	K = H + -1
	if 0 < K {
		H = K
		j = j + -4
		goto n
	}
m:
	if l0&1 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	if L != 0 {
		goto e
	}
	Fn2144(m, l0)
	a = m.M
e:
	m.G0 = b + 48
	return p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = b | 4
	if l2 < 1 {
		i = s
		goto a
	}
	c = s
	goto h
g:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn1132(m, O)
	a = m.M
	p = 0
	goto b
}
func Fn3797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f, d, aq, ar, l, n, as, at, w, x, q, h, y, z, A int32
	var B, C, r, D, au, E, av, b, F, G, aw, ax, H, ay, s, I int32
	var J, az, aA, c, K, aB, aC, aD, i, L, N, O, P, Q, R, S int32
	var aE, T, U, V, aF, t, aG, W, g, j, aH, X, Y, aI, aJ, Z int32
	var o, aa, ab, u, ac, e, aK, v, ad, p, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, k int32
	ap = m.G0
	f = ap - 16
	m.G0 = f
	if l3 != 0 {
		goto o
	}
	d = 1
p:
	if d != 0 {
		goto q
	}
	b = 20309452
e:
	if b == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	if l3 == 0 {
		goto f
	}
	G = Fn12685(m, l3)
	a = m.M
	if -1 < G {
		goto s
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ax, 16900328)
	a = m.M
	s = aw
t:
	if s != 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J == 0 {
		goto g
	}
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ak {
		k = 0
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	am = 0
	if al != 0 {
		k = am
		goto c
	}
	an = l1
	ao = am
v:
	Fn2144(m, an)
	a = m.M
	k = ao
c:
	m.G0 = f + 16
	return k
o:
	d = 2
	goto p
q:
	if !(-1 < d) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto e
	}
	if 20 < uint32(d) {
		goto w
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	l = ar + d<<3
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	if n == aq {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38]))) = at + -1
	Fn2197(m, n)
	a = m.M
	q = n
x:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	h = q
y:
	y = d << 2
	if y == 0 {
		goto z
	}
	base.MemoryFill(m, h+16, int32(0), y)
z:
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	r = h + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	D = h + -4
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | au&3
	E = z + 3824
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	b = h
	goto e
i:
	b = 0
	goto e
A:
	x = Fn4137(m)
	a = m.M
	if x != 0 {
		h = x
		goto y
	}
	goto i
h:
	w = Fn4222(m, 20216096, d)
	a = m.M
	if w != 0 {
		q = w
		goto x
	}
	goto i
w:
	if 536870907 < uint32(d) {
		goto A
	}
	goto h
g:
	Fn2144(m, b)
	a = m.M
	goto b
f:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn860(m, aA, l1, b, az)
	a = m.M
	if c == 0 {
		goto B
	}
	K = 4
	aB = *(*int32)(unsafe.Add(a, uint32(c+K)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&K == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aD != 2 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
C:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	if Q != 0 {
		goto l
	}
	Fn2144(m, l1)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		k = i
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S == 0 {
		an = c
		ao = i
		goto v
	}
	k = i
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	goto f
s:
	H = 0
	ay = Fn3050(m, l3, G, 1, H, H)
	a = m.M
	s = ay
	goto t
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto b
	}
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 16905009
	V = 0
	aF = m.G0
	t = aF - 16
	m.G0 = t
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	W = aG + 88
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	if g == V {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	j = Fn3064(m, 16952902, f)
	a = m.M
	if j == 0 {
		goto m
	}
	aH = Fn1145(m, g, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto n
	}
	Fn2144(m, j)
	a = m.M
n:
	if aH < 0 {
		goto m
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = aJ + 88
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	if o == aI {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
a:
	m.G0 = t + 16
	goto d
j:
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aE, 17027773)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
m:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = u + 88
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(ac))) = g
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aK == 0 {
		goto D
	}
	v = u + 88
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	Fn1104(m, e, g)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	if p == ad {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(u+88))) = g
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
}
func Fn4101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, d, j, k, l, E, F, h, n, o, c, p, q, r, s, b int32
	var G, e, t, u, v, w, x, y, z, f, A, B, C, D, g int32
	if l1 != 0 {
		goto j
	}
	i = l0 + 88
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if d == j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l == 0 {
		g = d
		goto b
	}
a:
	return
b:
	Fn2144(m, g)
	a = m.M
	goto a
j:
	if l2 != 0 {
		goto k
	}
	E = Fn4102(m, l1, 0)
	a = m.M
	c = E
d:
	if c != 0 {
		b = c
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto g
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if q != 0 {
		goto g
	}
	Fn2144(m, l1)
	a = m.M
g:
	if l3 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	if s == 0 {
		g = l3
		goto b
	}
	goto a
f:
	if l3 == 0 {
		goto c
	}
	G = Fn1100(m, b, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if -1 < G {
		goto l
	}
	if 1073741823 < e {
		goto h
	}
	t = e + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	if t != 0 {
		goto h
	}
	Fn2144(m, l3)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto i
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	if x == 0 {
		g = l1
		goto b
	}
	goto a
k:
	F = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if l1 == F {
		b = l2
		goto f
	}
	h = Fn4102(m, l1, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n {
		c = h
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if o != 0 {
		c = h
		goto d
	}
	Fn2144(m, l2)
	a = m.M
	c = h
	goto d
c:
	z = l0 + 88
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	if f == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if D != 0 {
		goto a
	}
	g = l1
	goto b
l:
	if 1073741823 < e {
		goto c
	}
	y = e + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, l3)
	a = m.M
	goto c
}
func Fn4149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, aF, d, aG, aH, x, K, aI, L, N, aJ, aK, O, aL, j, P int32
	var Q, y, aM, aN, q, r, aO, aP, R, f, S, T, U, V, W, z int32
	var X, aQ, Y, aR, s, k, n, Z, A, aS, aT, aU, B, aa, C, aV int32
	var aW, ab, aX, aY, aZ, e, a0, D, a1, a2, a3, ac, ad, a4, E, o int32
	var h, ae, a5, a6, af, ag, ah, a7, p, a8, t, u, a9, ba, ai, i int32
	var aj, F, ak, al, am, v, bb, bc, G, an, ao, ap, aq, ar, as, H int32
	var at, bd, au, be, w, l, bf, av, I, bg, J, aw, ax, b, c, ay int32
	var az, aA, aB, aC, aD, g int32
	aE = 0
	aF = m.G0
	d = aF - 32
	m.G0 = d
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = Fn12685(m, l0)
	a = m.M
	x = Fn12676(m, l0, 46, aH+1)
	a = m.M
	if x != 0 {
		goto m
	}
	K = 0
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	L = 16809223
	N = Fn12685(m, L)
	a = m.M
	if -1 < N {
		goto n
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aK, 16900328)
	a = m.M
	j = aJ
o:
	if j == 0 {
		g = K
		goto a
	}
	Fn4107(m, aG, aI, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		g = K
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	y = 0
	if Q == y {
		aC = y
		aD = j
		goto f
	}
	g = y
a:
	m.G0 = d + 32
	return g
f:
	Fn2144(m, aD)
	a = m.M
	g = aC
	goto a
m:
	aM = *(*int32)(unsafe.Add(a, _consts[71]))
	if l2 != 0 {
		k = l2
		n = aE
		goto g
	}
	aN = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	if r == aN {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16]))) = aP + -1
	Fn2197(m, r)
	a = m.M
	f = r
q:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	z = f + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	X = f + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aQ&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = S
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = S
	Y = T + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	s = f
r:
	if s != 0 {
		k = s
		n = s
		goto g
	}
	g = 0
	goto a
n:
	O = 0
	aL = Fn3050(m, L, N, 1, O, O)
	a = m.M
	j = aL
	goto o
g:
	Z = 0
	A = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if A == 20193232 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if aS&536870912 != 0 {
		goto c
	}
	aT = Fn2627(m, A, 20193232)
	a = m.M
	if aT != 0 {
		goto c
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	B = -1
s:
	if B < 0 {
		b = Z
		c = Z
		goto b
	}
	if B != 0 {
		o = 0
		goto h
	}
	aa = 0
	C = x - l0
	if -1 < C {
		goto t
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aW, 16907809)
	a = m.M
	e = aV
d:
	if e != 0 {
		goto u
	}
	b = aa
	c = 0
b:
	if n == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	if c == 0 {
		g = b
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		g = b
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		g = b
		goto a
	}
	aC = b
	aD = c
	goto f
p:
	R = Fn4220(m, 20190240)
	a = m.M
	if R != 0 {
		f = R
		goto q
	}
	Fn1777(m, 20193444)
	a = m.M
	s = 0
	goto r
c:
	aU = Fn1831(m, k, 20279936)
	a = m.M
	B = aU
	goto s
h:
	if l1 != 0 {
		goto v
	}
	h = aM
w:
	ae = 4
	a5 = *(*int32)(unsafe.Add(a, uint32(h+ae)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if a6&ae == 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		l = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	l = h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	bf = m.G0
	av = 16
	I = bf - av
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = d
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn868(m, bg, 20217284, 16984683, d)
	a = m.M
	m.G0 = I + av
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		b = J
		c = o
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		b = J
		c = o
		goto b
	}
	Fn2144(m, l)
	a = m.M
	b = J
	c = o
	goto b
u:
	a0 = 20279936
	D = *(*int32)(unsafe.Add(a, uint32(k+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if a1&32 != 0 {
		goto y
	}
	if D == 20193232 {
		goto z
	}
	a2 = Fn2627(m, D, 20193232)
	a = m.M
	if a2 == 0 {
		goto A
	}
z:
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a3, 16792923)
	a = m.M
	E = -1
j:
	if E != 0 {
		b = aa
		c = e
		goto b
	}
	o = e
	goto h
t:
	if l0 != 0 {
		ab = 0
		aX = Fn3050(m, l0, C, 1, ab, ab)
		a = m.M
		e = aX
		goto d
	}
	if C == 0 {
		e = 20275416
		goto d
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aZ, 16907861)
	a = m.M
	e = aY
	goto d
y:
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = ac + 1
B:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
C:
	a4 = Fn1792(m, k, a0, e)
	a = m.M
	E = a4
	goto j
A:
	Fn4147(m, 16960634, 2799)
	a = m.M
	E = -1
	goto j
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	ag = 1
	ah = 16
	a7 = m.G0
	p = a7 - ah
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d + ah
	a8 = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	if u == a8 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74]))) = ba + -1
	Fn2197(m, u)
	a = m.M
	i = u
E:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	aj = ag
	F = i + 16
	ak = 0
F:
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al + 4
	am = 1
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	if ak&am != 0 {
		G = am
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+85))))
	G = int32(uint32(bc&64) >> 6)
G:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	ao = aj + -1
	if ao != 0 {
		aj = ao
		F = F + 4
		ak = G
		goto F
	}
	if G == 0 {
		w = i
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+3836)))
	ar = aq + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = i + -8
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	at = i + -4
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as | bd&3
	au = ap + 3824
	be = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = be + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = H
	w = i
k:
	m.G0 = p + 16
	if w != 0 {
		l = w
		goto i
	}
	b = 0
	c = o
	goto b
v:
	h = l1
	goto w
l:
	w = 0
	goto k
D:
	ai = Fn4222(m, 20216096, ag)
	a = m.M
	if ai != 0 {
		i = ai
		goto E
	}
	goto l
	goto l
}
func Fn4355(m *base.Module, l0 int32) {
	a := m.M
	var aw, g, I, h, ax, ay, az, J, q, r, s, K, L, N, t, O int32
	var aA, P, u, v, c, Q, i, w, x, y, z, d, R, aB, aC, aD int32
	var b, S, T, j, U, A, V, aE, W, aF, X, aG, B, Y, k, Z int32
	var C, aa, aH, ab, aI, ac, aJ, l, ad, ae, e, n, af, D, ag, aK int32
	var ah, aL, ai, aM, E, o, aj, ak, al, F, G, H, am, an, ao, ap int32
	var aq, f, aN, ar, as, at, p, au, av int32
	_ = aN
	aw = m.G0
	g = aw - 16
	m.G0 = g
	I = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if h == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[75])))
	if ay != 0 {
		goto a
	}
	az = 0
	J = *(*int32)(unsafe.Add(a, uint32(h+4)))
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	r = *(*int32)(unsafe.Add(a, uint32(J+172)))
	if r != 0 {
		goto o
	}
	s = J
p:
	if s != q {
		goto q
	}
	v = 1
e:
	c = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if c == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	if c == 0 {
		goto r
	}
	i = az
	w = c
	x = g + 12
	y = 0
s:
	z = w + 8
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	R = 12
	aB = *(*int32)(unsafe.Add(a, uint32(w+R)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+R)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	b = aD & -2
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
t:
	T = b + 80
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 16997462
	A = 0
	V = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if V&64 == A {
		B = A
		goto g
	}
	aE = Fn12685(m, U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aE != W {
		B = A
		goto g
	}
	if V&32 == 0 {
		goto u
	}
	X = j + 20
v:
	aG = Fn12675(m, X, U, W)
	a = m.M
	B = base.B2i32(aG == 0)
g:
	if B == 0 {
		goto w
	}
	if y&1 != 0 {
		goto x
	}
	Y = x
y:
	e = Y
z:
	if v != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+84)))
	af = 16947844
	D = 0
	ag = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if ag&64 == D {
		E = D
		goto i
	}
	aK = Fn12685(m, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aK != ah {
		E = D
		goto i
	}
	if ag&32 == 0 {
		goto A
	}
	ai = n + 20
B:
	aM = Fn12675(m, ai, af, ah)
	a = m.M
	E = base.B2i32(aM == 0)
i:
	if E != 0 {
		goto h
	}
	F = e
	G = z
	H = 1
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	if d != 0 {
		i = F
		w = d
		x = G
		y = H
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao != 0 {
		f = ao
		goto l
	}
r:
	ap = 20198636
	aq = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aq {
		f = ap
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aq + 1
	f = ap
l:
	aN = Fn1100(m, h, f)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	at = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = h
	if p == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
b:
	m.G0 = g + 16
	return
c:
	v = u
	goto e
o:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if N < 1 {
		u = L
		goto c
	}
	t = r + 16
	O = N
C:
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if aA == q {
		goto D
	}
	P = O + -1
	if P == 0 {
		u = L
		goto c
	}
	t = t + 4
	O = P
	goto C
E:
	u = base.B2i32(q == 20217688)
	goto c
q:
	K = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if K != 0 {
		s = K
		goto p
	}
	goto E
D:
	v = 1
	goto e
F:
	F = i
	G = z
	H = 0
	goto j
w:
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	Z = 16998201
	C = 0
	aa = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aa&64 == C {
		l = C
		goto m
	}
	aH = Fn12685(m, Z)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aH != ab {
		l = C
		goto m
	}
	if aa&32 == 0 {
		goto G
	}
	ac = k + 20
H:
	aJ = Fn12675(m, ac, Z, ab)
	a = m.M
	l = base.B2i32(aJ == 0)
m:
	if l == 0 {
		goto F
	}
	if l != 0 {
		goto I
	}
	ad = i
J:
	if y&1 != 0 {
		goto K
	}
	ae = ad
L:
	e = ae
	goto z
u:
	aF = *(*int32)(unsafe.Add(a, uint32(j+28)))
	X = aF
	goto v
x:
	Y = i
	goto y
G:
	aI = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ac = aI
	goto H
I:
	ad = x
	goto J
K:
	ae = i
	goto L
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if o == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
d:
	F = e
	G = e
	H = 1
	goto j
A:
	aL = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ai = aL
	goto B
}
func Fn4473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, ba, bb, g, bc, bd, ak, be, bf, bg, bh, bi, al, s, P, t int32
	var Q, R, S, u, am, v, w, an, bj, bk, h, bl, bm, ao, bn, bo int32
	var bp, bq, br, i, ap, aq, ar, as, at, T, x, U, V, W, y, au int32
	var z, A, bs, bt, bu, bv, c, bw, bx, av, l, by, B, C, bz, bA int32
	var n, bB, aw, D, ax, j, bC, ay, X, Y, az, o, aA, bD, aB, aC int32
	var Z, E, aa, ab, ac, F, aD, G, H, k, aE, bE, aF, ad, I, ae int32
	var af, aG, aH, ag, aI, d, e, bF, aJ, aK, aL, aM, aN, p, J, aO int32
	var aP, aQ, aR, aS, aT, ah, f, bG, bH, K, L, bI, bJ, aU, aV, ai int32
	var q, aW, aX, aY, aZ, a0, aj, a1, bK, a2, bL, b, bM, a3, a4, N int32
	var bN, bO, a5, a6, a7, a8, a9, bP, bQ, bR, r int32
	_, _, _, _ = bh, bq, bB, bC
	if l2 == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if O == 0 {
		goto t
	}
	ba = 0
	bb = m.G0
	g = bb - 16
	m.G0 = g
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(bd+3840)))
	if ak != 0 {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4116(m, be, 16922840)
	a = m.M
	al = ba
v:
	m.G0 = g + 16
	return al
b:
	return r
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = l0 + bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch bw {
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 4, 5, 6, 7, 8, 9:
		goto y
	case 10, 11:
		goto z
	case 12:
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = Fn1648(m, bQ)
	a = m.M
	r = bR
	goto b
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 0 {
		v = P
		w = t
		goto d
	}
	if t != P&255 {
		v = P
		w = t
		goto d
	}
	Q = s + 1
	R = 16934224
B:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if u == 0 {
		v = S
		w = u
		goto d
	}
	am = 1
	if u == S&255 {
		Q = Q + am
		R = R + am
		goto B
	}
	v = S
	w = u
d:
	if w-v&255 != 0 {
		goto C
	}
	an = 16934218
	bj = 0
	bk = m.G0
	h = bk - 16
	m.G0 = h
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(bm+3840)))
	if ao != 0 {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4116(m, bn, 16922840)
	a = m.M
	i = bj
E:
	m.G0 = h + 16
	if i != 0 {
		goto F
	}
	return 0
u:
	bf = Fn1869(m, ak, O, g+12)
	a = m.M
	if bf != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	bg = *(*int32)(unsafe.Add(a, _consts[77]))
	bh = Fn4103(m, bg, 16857043, g)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = bi
	goto v
C:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if x == 0 {
		z = T
		A = x
		goto e
	}
	if x != T&255 {
		z = T
		A = x
		goto e
	}
	U = s + 1
	V = 16807956
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if y == 0 {
		z = W
		A = y
		goto e
	}
	au = 1
	if y == W&255 {
		U = U + au
		V = V + au
		goto H
	}
	z = W
	A = y
e:
	if A-z&255 != 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, _consts[9]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[80])))
	bu = Fn1648(m, bt)
	a = m.M
	return bu
F:
	ap = Fn2163(m, i)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	as = 0
	if ap < as {
		r = as
		goto b
	}
	if ap == 0 {
		goto I
	}
	at = 20150632
J:
	return at
D:
	bo = Fn1869(m, ao, an, h+12)
	a = m.M
	if bo != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	bp = *(*int32)(unsafe.Add(a, _consts[77]))
	bq = Fn4103(m, bp, 16857043, h)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = br
	goto E
I:
	at = 20150616
	goto J
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if E == 0 {
		G = Z
		H = E
		goto f
	}
	if E != Z&255 {
		G = Z
		H = E
		goto f
	}
	aa = aC + 1
	ab = 16834871
L:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if F == 0 {
		G = ac
		H = F
		goto f
	}
	aD = 1
	if F == ac&255 {
		aa = aa + aD
		ab = ab + aD
		goto L
	}
	G = ac
	H = F
f:
	if H-G&255 != 0 {
		goto M
	}
	k = Fn1776(m)
	a = m.M
	if k != 0 {
		goto N
	}
	ah = 0
j:
	return ah
z:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		goto O
	}
	bD = Fn3047(m, aA, -1)
	a = m.M
	return bD
w:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1024 < uint32(l) {
		goto P
	}
	o = l<<4 + 20252432
c:
	return o
x:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx != 0 {
		goto Q
	}
	av = 20150632
R:
	return av
Q:
	av = 20150616
	goto R
P:
	if 1073741823 < uint32(l) {
		goto S
	}
	by = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	if C == by {
		goto T
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37]))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38]))) = bA + -1
	Fn2197(m, C)
	a = m.M
	D = C
U:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = l
	ax = 8
	*(*int32)(unsafe.Add(a, uint32(D+ax))) = ax
	o = D
	goto c
S:
	j = Fn2372(m, 20)
	a = m.M
	if j != 0 {
		goto V
	}
	bC = Fn4137(m)
	a = m.M
	o = 0
	goto c
T:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		bB = Fn4137(m)
		a = m.M
		o = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	aw = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = aw + 1
W:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	D = n
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	ay = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < ay {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = ay + 1
X:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 16
	X = l
	Y = j + 12
Y:
	*(*int32)(unsafe.Add(a, uint32(Y))) = X & 1073741823
	az = int32(uint32(X) >> 30)
	if az != 0 {
		X = az
		Y = Y + 4
		goto Y
	}
	o = j
	goto c
O:
	aB = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aB {
		r = 20198636
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aB + 1
	return 20198636
M:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto Z
	}
	b = 20309452
g:
	if b != 0 {
		goto aa
	}
	return 0
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if aE < 1 {
		goto ab
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	aF = aE
	ad = bE
ac:
	I = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = Fn12697(m, I, 61)
	a = m.M
	if ae != 0 {
		goto ad
	}
	af = Fn3047(m, I, -1)
	a = m.M
	if af == 0 {
		goto a
	}
	aG = 20150616
	aH = *(*int32)(unsafe.Add(a, _consts[83]))
	if 1073741823 < aH {
		d = aG
		e = af
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = aH + 1
	d = aG
	e = af
k:
	bF = Fn1807(m, k, e, d)
	a = m.M
	if bF < 0 {
		p = d
		J = e
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	aN = aF + -1
	if aN != 0 {
		aF = aN
		ad = ad + 4
		goto ac
	}
ab:
	ah = k
	goto j
a:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto o
	}
	Fn2144(m, k)
	a = m.M
o:
	ah = 0
	goto j
l:
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aP
	if aP != 0 {
		goto p
	}
	Fn2144(m, J)
	a = m.M
p:
	if p == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
	goto a
ad:
	ag = Fn3047(m, I, (ae-I)>>2)
	a = m.M
	if ag == 0 {
		goto a
	}
	aI = Fn3047(m, ae+4, -1)
	a = m.M
	if aI != 0 {
		d = aI
		e = ag
		goto k
	}
	p = 0
	J = ag
	goto l
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 <= bM {
		goto ae
	}
	return b
Z:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto g
	}
	if 20 < uint32(f) {
		goto af
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[9]))
	K = bH + f<<3
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37])))
	if L == bG {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37]))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38]))) = bJ + -1
	Fn2197(m, L)
	a = m.M
	ai = L
ag:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = -1
	q = ai
ah:
	aW = f << 2
	if aW == 0 {
		goto ai
	}
	base.MemoryFill(m, q+16, int32(0), aW)
ai:
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+3836)))
	aZ = aY + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	aj = q + -8
	*(*int32)(unsafe.Add(a, uint32(a0))) = aj
	a1 = q + -4
	bK = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 | bK&3
	a2 = aX + 3824
	bL = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bL + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aj
	b = q
	goto g
r:
	b = 0
	goto g
aj:
	aV = Fn4137(m)
	a = m.M
	if aV != 0 {
		q = aV
		goto ah
	}
	goto r
q:
	aU = Fn4222(m, 20216096, f)
	a = m.M
	if aU != 0 {
		ai = aU
		goto ag
	}
	goto r
af:
	if 536870907 < uint32(f) {
		goto aj
	}
	goto q
ae:
	a3 = 0
	a4 = a3
	N = a3
ak:
	bN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+N)))
	a5 = Fn3047(m, bO, -1)
	a = m.M
	if a5 != 0 {
		goto al
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		r = a6
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	if a8 != 0 {
		r = a6
		goto b
	}
	Fn2144(m, b)
	a = m.M
	return 0
s:
	return b
al:
	*(*int32)(unsafe.Add(a, uint32(b+N+16))) = a5
	a9 = a4 + 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9 < bP {
		a4 = a9
		N = N + 4
		goto ak
	}
	goto s
	goto s
}
func Fn4537(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, v, G, H, c, r, y, w, z, aj, ak, I, al, am, an int32
	var ao, J, ap, aq, A, ar, as, at, B, K, au, x, d, L, av, N int32
	var b, O, C, e, aw, f, s, g, P, ax, Q, R, S, T, h, D int32
	var U, i, ay, j, t, k, V, az, W, X, Y, Z, l, aa, ab, n int32
	var aA, o, u, p, ac, aB, ad, ae, af, ag, q, ah, ai int32
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	G = *(*int32)(unsafe.Add(a, uint32(v+F)))
	if G <= E {
		ai = 0
		goto k
	}
	H = v + 112
	c = E
	r = 0
l:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(v+128+c<<1))))
	w = int32(uint32(y) >> 8)
	z = y & 255
	if 232 < uint32(z) {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[84]))))
	x = aj
	d = w
d:
	L = x & 255
	av = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[85]))))
	N = c + av
	b = N + 1
	O = 0
	switch L + -66 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		ah = O
	case 33, 34, 35, 36:
		goto q
	}
r:
	if b < G {
		c = b
		r = ah
		goto l
	}
	ai = O
k:
	return ai
m:
	switch y&255 + -253 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		A = z
	}
u:
	if A != 237 {
		B = A
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+76)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+c))))
	B = at
v:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[86]))))
	if K != 0 {
		x = K
		d = w
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[84]))))
	x = au
	d = w
	goto d
s:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J+c*ap+1))))
	A = aq
	goto u
t:
	ak = *(*int32)(unsafe.Add(a, uint32(v+100)))
	I = *(*int32)(unsafe.Add(a, uint32(ak+w<<2+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I+17))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[84]))))
	x = an
	d = al
	goto d
o:
	ah = r<<8 | d&255
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	aa = 1
	ab = (r*2147483392 - d&255 + b) << (uint(aa) % 32)
	n = 0
	aA = m.G0
	o = aA - 16
	m.G0 = o
	u = Fn1648(m, ab)
	a = m.M
	if u == n {
		q = n
		goto a
	}
	p = Fn1648(m, ab+4)
	a = m.M
	if p == 0 {
		goto e
	}
	ac = Fn1648(m, b<<(uint(aa)%32))
	a = m.M
	if ac == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	aB = Fn2577(m, o+4, 3)
	a = m.M
	q = aB
a:
	m.G0 = o + 16
	return q
q:
	D = 1
	U = N + 2
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = U
	i = 0
	ay = m.G0
	j = ay - 16
	m.G0 = j
	t = Fn1648(m, c<<(uint(D)%32))
	a = m.M
	if t == i {
		l = i
		goto b
	}
	k = Fn1648(m, U<<(uint(D)%32))
	a = m.M
	if k == 0 {
		goto f
	}
	V = Fn1648(m, (r<<8|d&255+b)<<(uint(D)%32))
	a = m.M
	if V == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	az = Fn2577(m, j+4, 3)
	a = m.M
	l = az
b:
	m.G0 = j + 16
	return l
p:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	C = 1
	e = 0
	aw = m.G0
	f = aw - 16
	m.G0 = f
	s = Fn1648(m, c<<(uint(C)%32))
	a = m.M
	if s == e {
		h = e
		goto c
	}
	g = Fn1648(m, b<<(uint(C)%32))
	a = m.M
	if g == 0 {
		goto g
	}
	P = Fn1648(m, (r<<8|d&255+b)<<(uint(C)%32)+4)
	a = m.M
	if P == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	ax = Fn2577(m, f+4, 3)
	a = m.M
	h = ax
c:
	m.G0 = f + 16
	return h
g:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	if R != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	if g == 0 {
		h = e
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		h = e
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		h = e
		goto c
	}
	Fn2144(m, g)
	a = m.M
	h = e
	goto c
f:
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	if X != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
i:
	if k == 0 {
		l = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		l = i
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		l = i
		goto b
	}
	Fn2144(m, k)
	a = m.M
	l = i
	goto b
e:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
j:
	if p == 0 {
		q = n
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		q = n
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		q = n
		goto a
	}
	Fn2144(m, p)
	a = m.M
	q = n
	goto a
}
func Fn4981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, d, A, aw, b, l, f, B, C, D, r, E, s, F, G, ax int32
	var H, I, J, K, h, j, n, ay, t, az, aA, L, k, o, aB, N int32
	var O, P, Q, R, i, S, T, aC, U, V, W, aD, X, aE, p, g int32
	var Y, c, Z, u, aa, aF, ab, aG, ac, aH, v, ad, ae, af, ag, ah int32
	var ai, w, aj, aI, ak, aJ, al, aK, x, aL, aM, aN, am, aO, aP, q int32
	var an, ao, aQ, aR, aS, aT, aU, aV, aW, ap, aX, aY, aq, ar, y, as int32
	var at, au, z, e int32
	var aZ, a0 int64
	av = m.G0
	d = av - 32
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A != 0 {
		b = A
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = aw
i:
	l = 0
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f < f {
		r = f
		goto f
	}
	if f <= -1 {
		goto j
	}
	r = f
f:
	E = r - l
	if 1 <= E {
		goto k
	}
	h = -1
l:
	if h == -1 {
		goto m
	}
	j = 0
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h < n {
		goto n
	}
	ay = Fn3182(m, b)
	a = m.M
	g = ay
b:
	if g != 0 {
		c = g
		goto d
	}
	e = l
a:
	m.G0 = d + 32
	return e
d:
	Z = 17022690
	u = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aa&64 == u {
		v = u
		goto g
	}
	aF = Fn12685(m, Z)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aF != ab {
		v = u
		goto g
	}
	if aa&32 == 0 {
		goto o
	}
	ac = b + 20
p:
	aH = Fn12675(m, ac, Z, ab)
	a = m.M
	v = base.B2i32(aH == 0)
g:
	if v != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = 16
	af = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	ai = 16966298
	w = 0
	aj = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	if aj&64 == w {
		x = w
		goto h
	}
	aI = Fn12685(m, ai)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aI != ak {
		x = w
		goto h
	}
	if aj&32 == 0 {
		goto r
	}
	al = c + 20
s:
	aK = Fn12675(m, al, ai, ak)
	a = m.M
	x = base.B2i32(aK == 0)
h:
	if x == 0 {
		goto t
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aM, 16966257)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = 1
	Fn4157(m, aN, ad, ag+am, af, ah+am)
	a = m.M
	q = aL
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		e = q
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		z = q
		goto e
	}
	e = q
	goto a
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
	c = b
	goto d
j:
	B = f + f
	C = 0
	if C < B {
		goto v
	}
	D = C
w:
	r = D
	goto f
v:
	D = B
	goto w
k:
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	F = int32(uint32(s)>>2) & 7
	if s&32 == 0 {
		goto x
	}
	if s&64 != 0 {
		goto y
	}
	G = 28
z:
	H = b + G
A:
	I = -1
	J = Fn3112(m, H+F*l, F, E, 46, 1)
	a = m.M
	if J == I {
		goto B
	}
	K = J + l
C:
	h = K
	goto l
x:
	ax = *(*int32)(unsafe.Add(a, uint32(b+28)))
	H = ax
	goto A
y:
	G = 20
	goto z
B:
	K = I
	goto C
n:
	if h < n {
		goto D
	}
	t = n
E:
	if !(-1 < t) {
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4116(m, aA, 16929449)
		a = m.M
		g = az
		goto b
	}
	L = 20275416
	if h < j {
		p = L
		goto c
	}
	if n <= j {
		p = L
		goto c
	}
	k = t - j
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if o&64 == 0 {
		goto F
	}
	if o&32 == 0 {
		goto G
	}
	N = b + 20
H:
	O = N + j
	if k != 1 {
		goto I
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	Q = P & 255
	if P < 0 {
		goto J
	}
	R = Q*24 + 20302276
K:
	g = R
	goto b
D:
	t = h
	goto E
c:
	g = p
	goto b
F:
	V = b + 28
	W = int32(uint32(o)>>2) & 7
	if o&32 != 0 {
		X = V
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	X = aD
L:
	aE = Fn3056(m, W, X+W*j, k)
	a = m.M
	p = aE
	goto c
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	N = aB
	goto H
I:
	i = Fn3042(m, k, 127)
	a = m.M
	if i != 0 {
		goto M
	}
	g = 0
	goto b
J:
	R = Q<<5 + 20301252
	goto K
M:
	S = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if S&32 == 0 {
		goto N
	}
	if S&64 != 0 {
		goto O
	}
	T = 28
P:
	U = i + T
Q:
	if k == 0 {
		p = i
		goto c
	}
	base.MemoryCopy(m, U, O, k)
	g = i
	goto b
N:
	aC = *(*int32)(unsafe.Add(a, uint32(i+28)))
	U = aC
	goto Q
O:
	T = 20
	goto P
e:
	Fn2144(m, c)
	a = m.M
	e = z
	goto a
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+40)))
	if aR == 2 {
		goto R
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aT, 16893831)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ap = 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	Fn4157(m, aU, aV, aW+ap, aX, aY+ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		e = aS
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	y = 0
	if ar == y {
		z = y
		goto e
	}
	e = y
	goto a
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ac = aG
	goto p
t:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a0
	aP = Fn4969(m, l0, c, 128, aO, d)
	a = m.M
	q = aP
	goto u
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	al = aJ
	goto s
R:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		e = 1
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	au = 1
	if at != 0 {
		e = au
		goto a
	}
	z = au
	goto e
}
func Fn5034(m *base.Module, l0 int32) int32 {
	a := m.M
	var ba, v, w, bb, bc, aa, c, ab, ac, ad, ae, af, D, ag, bd, ah int32
	var be, b, bf, ai, aj, bg, bh, ak, bi, d, bj, h, al, bk, E, bl int32
	var bm, bn, F, am, an, bo, o, G, ao, ap, x, aq, ar, H, as, at int32
	var au, bp, bq, av, br, I, e, bs, i, aw, bt, J, bu, bv, bw, K int32
	var ax, ay, bx, p, L, az, aA, y, aB, aC, by, j, aD, bz, N, bA int32
	var bB, bC, O, aE, aF, bD, q, P, aG, aH, z, g, bE, k, aI, bF int32
	var Q, bG, bH, bI, R, aJ, aK, bJ, r, S, aL, aM, A, aN, aO, aP int32
	var aQ, bK, bL, aR, bM, f, bN, l, aS, bO, T, bP, bQ, bR, U, aT int32
	var aU, bS, s, V, aV, aW, B, aX, aY, bT, bU, n, aZ, bV, W, bW int32
	var bX, bY, X, a0, a1, bZ, t, Y, a2, a3, C, Z, a4, a5, a6, a7 int32
	var a8, a9, u int32
	ba = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	if w == ba {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))) = bc + -1
	Fn2197(m, w)
	a = m.M
	c = w
v:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	D = c + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = D
	ag = c + -4
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | bd&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ab
	ah = ac + 3824
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = be + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = D
	b = c
w:
	if b == 0 {
		return 0
	}
	bf = 0
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	aj = Fn12685(m, ai)
	a = m.M
	if -1 < aj {
		goto x
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bh, 16900328)
	a = m.M
	d = bg
y:
	if d == 0 {
		goto a
	}
	bj = m.G0
	h = bj - 16
	m.G0 = h
	al = Fn3052(m, 16922543)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = al
	if al != 0 {
		goto z
	}
	x = -1
c:
	m.G0 = h + 16
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if x < 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[88]))
	if H != 0 {
		goto A
	}
	as = 20198636
	at = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < at {
		e = as
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = at + 1
	e = as
j:
	bs = m.G0
	i = bs - 16
	m.G0 = i
	aw = Fn3052(m, 16905413)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aw
	if aw != 0 {
		goto B
	}
	y = -1
d:
	m.G0 = i + 16
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	if y < 0 {
		goto a
	}
	by = m.G0
	j = by - 16
	m.G0 = j
	aD = Fn3052(m, 16887546)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aD
	if aD != 0 {
		goto C
	}
	z = -1
e:
	m.G0 = j + 16
	if z < 0 {
		goto a
	}
	g = Fn1648(m, 51315440)
	a = m.M
	if g == 0 {
		goto a
	}
	bE = m.G0
	k = bE - 16
	m.G0 = k
	aI = Fn3052(m, 16887380)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aI
	if aI != 0 {
		goto D
	}
	A = -1
f:
	m.G0 = k + 16
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	if A < 0 {
		goto a
	}
	aP = 16897732
	aQ = Fn12685(m, aP)
	a = m.M
	if -1 < aQ {
		goto E
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bL, 16900328)
	a = m.M
	f = bK
F:
	if f == 0 {
		goto a
	}
	bN = m.G0
	l = bN - 16
	m.G0 = l
	aS = Fn3052(m, 16899713)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aS
	if aS != 0 {
		goto G
	}
	B = -1
g:
	m.G0 = l + 16
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	if B < 0 {
		goto a
	}
	bT = 20150632
	bU = m.G0
	n = bU - 16
	m.G0 = n
	aZ = Fn3052(m, 16810366)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aZ
	if aZ != 0 {
		goto H
	}
	C = -1
h:
	m.G0 = n + 16
	if C < 0 {
		goto a
	}
	Z = Fn2138(m, b)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a4 {
		u = Z
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if a5 == 0 {
		a9 = Z
		goto n
	}
	u = Z
b:
	return u
u:
	aa = Fn4220(m, 20190240)
	a = m.M
	if aa != 0 {
		c = aa
		goto v
	}
	Fn1777(m, 20193444)
	a = m.M
	b = 0
	goto w
n:
	Fn2144(m, b)
	a = m.M
	u = a9
	goto b
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a6 {
		u = bf
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = 0
	if a7 != 0 {
		u = a8
		goto b
	}
	a9 = a8
	goto n
x:
	ak = 0
	bi = Fn3050(m, ai, aj, 1, ak, ak)
	a = m.M
	d = bi
	goto y
z:
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3054(m, bk, h+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if bl&32 != 0 {
		goto I
	}
	if E == 20193232 {
		goto J
	}
	bm = Fn2627(m, E, 20193232)
	a = m.M
	if bm == 0 {
		goto K
	}
J:
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bn, 16792923)
	a = m.M
	o = -1
o:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		x = o
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	if ap != 0 {
		x = o
		goto c
	}
	Fn2144(m, G)
	a = m.M
	x = o
	goto c
I:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
L:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
M:
	bo = Fn1792(m, b, F, d)
	a = m.M
	o = bo
	goto o
K:
	Fn4147(m, 16960634, 2799)
	a = m.M
	o = -1
	goto o
A:
	au = Fn12685(m, H)
	a = m.M
	if -1 < au {
		goto N
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bq, 16900328)
	a = m.M
	I = bp
O:
	if I == 0 {
		goto a
	}
	e = I
	goto j
N:
	av = 0
	br = Fn3050(m, H, au, 1, av, av)
	a = m.M
	I = br
	goto O
B:
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3054(m, bt, i+12)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if bu&32 != 0 {
		goto P
	}
	if J == 20193232 {
		goto Q
	}
	bv = Fn2627(m, J, 20193232)
	a = m.M
	if bv == 0 {
		goto R
	}
Q:
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bw, 16792923)
	a = m.M
	p = -1
p:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		y = p
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aA
	if aA != 0 {
		y = p
		goto d
	}
	Fn2144(m, L)
	a = m.M
	y = p
	goto d
P:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
S:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
T:
	bx = Fn1792(m, b, K, e)
	a = m.M
	p = bx
	goto p
R:
	Fn4147(m, 16960634, 2799)
	a = m.M
	p = -1
	goto p
C:
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3054(m, bz, j+12)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if bA&32 != 0 {
		goto U
	}
	if N == 20193232 {
		goto V
	}
	bB = Fn2627(m, N, 20193232)
	a = m.M
	if bB == 0 {
		goto W
	}
V:
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bC, 16792923)
	a = m.M
	q = -1
q:
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		z = q
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH != 0 {
		z = q
		goto e
	}
	Fn2144(m, P)
	a = m.M
	z = q
	goto e
U:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF + 1
Y:
	bD = Fn1792(m, b, O, l0)
	a = m.M
	q = bD
	goto q
W:
	Fn4147(m, 16960634, 2799)
	a = m.M
	q = -1
	goto q
D:
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3054(m, bF, k+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if bG&32 != 0 {
		goto Z
	}
	if Q == 20193232 {
		goto aa
	}
	bH = Fn2627(m, Q, 20193232)
	a = m.M
	if bH == 0 {
		goto ab
	}
aa:
	bI = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bI, 16792923)
	a = m.M
	r = -1
r:
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		A = r
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	if aM != 0 {
		A = r
		goto f
	}
	Fn2144(m, S)
	a = m.M
	A = r
	goto f
Z:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
ad:
	bJ = Fn1792(m, b, R, g)
	a = m.M
	r = bJ
	goto r
ab:
	Fn4147(m, 16960634, 2799)
	a = m.M
	r = -1
	goto r
E:
	aR = 0
	bM = Fn3050(m, aP, aQ, 1, aR, aR)
	a = m.M
	f = bM
	goto F
G:
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3054(m, bO, l+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if bP&32 != 0 {
		goto ae
	}
	if T == 20193232 {
		goto af
	}
	bQ = Fn2627(m, T, 20193232)
	a = m.M
	if bQ == 0 {
		goto ag
	}
af:
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bR, 16792923)
	a = m.M
	s = -1
s:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aV {
		B = s
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aW
	if aW != 0 {
		B = s
		goto g
	}
	Fn2144(m, V)
	a = m.M
	B = s
	goto g
ae:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aT {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aT + 1
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
ai:
	bS = Fn1792(m, b, U, f)
	a = m.M
	s = bS
	goto s
ag:
	Fn4147(m, 16960634, 2799)
	a = m.M
	s = -1
	goto s
H:
	bV = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3054(m, bV, n+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if bW&32 != 0 {
		goto aj
	}
	if W == 20193232 {
		goto ak
	}
	bX = Fn2627(m, W, 20193232)
	a = m.M
	if bX == 0 {
		goto al
	}
ak:
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bY, 16792923)
	a = m.M
	t = -1
t:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		C = t
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3
	if a3 != 0 {
		C = t
		goto h
	}
	Fn2144(m, Y)
	a = m.M
	C = t
	goto h
aj:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
am:
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = a1 + 1
an:
	bZ = Fn1792(m, b, X, bT)
	a = m.M
	t = bZ
	goto t
al:
	Fn4147(m, 16960634, 2799)
	a = m.M
	t = -1
	goto t
}
func Fn5338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, c, ad, v, n, A, o, w, B, f, ae, af, ag, g, ah, ai int32
	var aj, C, ak, k, D, l, al, am, an, h, ao, ap, aq, E, ar, F int32
	var as, G, x, y, i, r, at, b, au, H, p, av, aw, I, J, ax int32
	var K, L, ay, az, aA, e, N, aB, j, aC, aD, aE, O, aF, aG, P int32
	var Q, aH, R, aI, q, s, S, T, t, U, V, W, u, X, Y, Z int32
	var aa, aJ, aK, aL, ab, d int32
	var z int64
	_, _, _, _, _, _, _, _ = ak, ar, ax, ay, az, aA, aF, aK
	ac = m.G0
	c = ac - 48
	m.G0 = c
	if l3 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	v = ad + l2
f:
	n = 0
	A = Fn4244(m, l1, l2, n, l3, 20433264, 2, 3, n, n, c)
	a = m.M
	if A == n {
		d = n
		goto a
	}
	o = A
	w = v
i:
	B = 4
	f = *(*int32)(unsafe.Add(a, uint32(o+B)))
	ae = *(*int32)(unsafe.Add(a, uint32(f+B)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 != 0 {
		goto j
	}
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if f != 20198636 {
		goto k
	}
	C = 16920033
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17042573
	*(*int32)(unsafe.Add(a, uint32(g))) = 16901482
	ak = Fn4103(m, ah, 16847981, g)
	a = m.M
	m.G0 = g + 16
	d = 0
a:
	m.G0 = c + 48
	return d
h:
	if l1 == 0 {
		v = l2
		goto f
	}
	if l2&-2 != 2 {
		v = l2
		goto f
	}
	o = l1
	w = l2
	goto i
j:
	k = *(*int32)(unsafe.Add(a, uint32(o)))
	D = 0
	if w == 2 {
		x = D
		y = D
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if l == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&32 != 0 {
		goto m
	}
	an = m.G0
	h = an - 16
	m.G0 = h
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	if l != 20198636 {
		goto n
	}
	E = 16920033
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17048709
	*(*int32)(unsafe.Add(a, uint32(h))) = 16901482
	ar = Fn4103(m, ao, 16847981, h)
	a = m.M
	m.G0 = h + 16
	d = 0
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	C = aj
	goto l
c:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = 16888729
	at = m.G0
	b = at - 64
	m.G0 = b
	if k != 0 {
		goto p
	}
	au = Fn4784(m)
	a = m.M
	p = au
q:
	av = Fn4770(m, p)
	a = m.M
	if av == 0 {
		goto r
	}
	if y == 0 {
		e = p
		goto b
	}
	aw = Fn4771(m, p)
	a = m.M
	if aw == 5 {
		e = p
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[90]))
	if k != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	ax = Fn4103(m, J, 16865946, b)
	a = m.M
	e = I
b:
	m.G0 = b + 64
	if e != 0 {
		goto t
	}
	d = 0
	goto a
g:
	F = 0
	as = *(*int32)(unsafe.Add(a, uint32(o+12)))
	G = Fn2163(m, as)
	a = m.M
	if G < F {
		d = F
		goto a
	}
	x = l
	y = G
	goto c
m:
	if w != 3 {
		goto g
	}
	x = l
	y = 0
	goto c
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	E = aq
	goto o
t:
	N = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if N == 20184656 {
		goto u
	}
	if N != 20157512 {
		goto v
	}
u:
	aB = m.G0
	j = aB - 16
	m.G0 = j
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	if f != 20198636 {
		goto w
	}
	O = 16920033
x:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16902898
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(j))) = 16901468
	aF = Fn4103(m, aC, 16847981, j)
	a = m.M
	m.G0 = j + 16
	d = 0
	goto a
p:
	H = Fn4786(m, k)
	a = m.M
	if H != 0 {
		p = H
		goto q
	}
	e = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	aA = Fn4103(m, J, 16981939, b+16)
	a = m.M
	e = I
	goto b
r:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[90]))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
		ay = Fn4103(m, L, 17023206, b+32)
		a = m.M
		e = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	az = Fn4103(m, L, 17023248, b+48)
	a = m.M
	e = K
	goto b
v:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	aG = Fn4043(m, i, f, 0, c+24)
	a = m.M
	if -1 < aG {
		goto y
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if Q != -5524 {
		goto z
	}
	Fn4127(m)
	a = m.M
	R = 0
A:
	aI = Fn4121(m, i, R)
	a = m.M
	if aI == 0 {
		U = -1
		goto B
	}
	q = Fn4110(m, i)
	a = m.M
	s = Fn1101(m, q)
	a = m.M
	if s != 0 {
		goto C
	}
	t = q
d:
	Fn4100(m, i, t)
	a = m.M
	U = 0
B:
	if -1 < U {
		d = P
		goto a
	}
	V = 0
	W = i + 88
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	if u == V {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
e:
	d = P
	goto a
w:
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	O = aE
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Z = c + 24
	aa = 0
	aJ = Fn5336(m, i, e, Z, aa, x, c+16)
	a = m.M
	aK = Fn4035(m, Z, aa)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aJ < 0 {
		goto D
	}
	ab = 20198636
E:
	d = ab
	goto a
z:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	R = aH
	goto A
C:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		t = s
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		t = s
		goto d
	}
	Fn2144(m, q)
	a = m.M
	t = s
	goto d
D:
	ab = aL
	goto E
}
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var J, w, a8, r, K, a9, s, ba, L, bb, l, N, O, bc, bd, be int32
	var P, bf, bg, e, Q, bh, bi, bj, R, bk, S, bl, T, bm, bn, U int32
	var bo, V, bp, W, bq, br, X, bs, bt, Y, bu, bv, Z, bw, x, bx int32
	var by, n, aa, ab, bz, y, t, ac, bA, u, bB, ad, bC, ae, af, bD int32
	var bE, o, bF, p, ag, ah, ai, aj, ak, z, bG, bH, bI, al, bJ, am int32
	var an, A, ao, ap, bK, bL, bM, aq, bN, bO, c, B, ar, as, bP, bQ int32
	var at, bR, bS, bT, au, bU, av, bV, aw, bW, bX, ax, bY, ay, bZ, az int32
	var b0, b1, aA, b2, b3, aB, b4, b5, aC, b6, C, b7, aD, b8, aE, aF int32
	var D, aG, aH, b9, ca, cb, aI, cc, cd, d, E, aJ, aK, ce, cf, aL int32
	var cg, ch, ci, aM, cj, aN, ck, aO, cl, cm, aP, cn, aQ, co, aR, cp int32
	var cq, aS, cr, cs, aT, ct, cu, aU, cv, F, cw, cx, cy, cz, cA, f int32
	var aV, cB, aW, q, G, b, cC, H, aX, aY, g, aZ, a0, a1, v, i int32
	var cD, cE, cF, cG, h, a2, cH, a3, a4, a5, j, a6, a7, cI, I, k int32
	_, _, _ = bd, bL, ca
	J = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if l4 < 65536 {
		goto x
	}
	if J == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if w == -1 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	r = a8 + w
	K = r + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	s = a9 - w + -9
	if uint32(s) < 4 {
		goto y
	}
	ba = 149
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(r+21))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+17))) = s
z:
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = -1
j:
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = 0
	l = -1
	N = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	O = N + l2
	bc = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if O <= bc {
		goto k
	}
	if N < 1073741823-l2 {
		goto A
	}
	bd = Fn4137(m)
	a = m.M
	x = -1
l:
	if x < 0 {
		k = l
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bx == 0 {
		goto m
	}
	by = m.G0
	n = by - 16
	m.G0 = n
	aa = l0 + 32
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ab
	bz = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bz == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if y == -1 {
		goto n
	}
	t = ab + y
	ac = t + 16
	bA = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	u = bA - y + -9
	if uint32(u) < 4 {
		goto B
	}
	bB = 149
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(t+21))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+17))) = u
C:
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = -1
n:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = ae
	af = -1
	bD = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bE = Fn780(m, n+12, bD)
	a = m.M
	if bE < ae {
		z = af
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o == 0 {
		z = af
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	p = Fn862(m, bF, o)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto p
	}
	Fn2144(m, o)
	a = m.M
p:
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	Fn2144(m, p)
	a = m.M
f:
	if p != 0 {
		goto D
	}
	ak = -1
E:
	z = ak
o:
	m.G0 = n + 16
	if z < 0 {
		k = l
		goto d
	}
	if l5 == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bH = Fn862(m, bG, l5)
	a = m.M
	g = bH
g:
	if g == 0 {
		k = l
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	a1 = l0 + 32
	v = *(*int32)(unsafe.Add(a, uint32(a1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if -1 < i {
		goto G
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cE, 16907759)
	a = m.M
	j = cD
h:
	*(*int32)(unsafe.Add(a, uint32(a1))) = j
	if v == 0 {
		I = j
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		I = j
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto H
	}
	Fn2144(m, v)
	a = m.M
H:
	cI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	I = cI
r:
	if I == 0 {
		k = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = J
	k = 0
d:
	return k
F:
	if -1 < l4 {
		goto J
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cx, 16907759)
	a = m.M
	b = cw
e:
	if b == 0 {
		k = l
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	H = Fn862(m, cC, b)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		g = H
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		g = H
		goto g
	}
	Fn2144(m, b)
	a = m.M
	g = H
	goto g
s:
	return -1
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if b7 != 0 {
		goto K
	}
	aF = 0
	D = l4
L:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aH = aG + D
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if aH <= b9 {
		goto t
	}
	if aG < 1073741823-D {
		goto M
	}
	ca = Fn4137(m)
	a = m.M
	F = -1
u:
	if 0 <= F {
		goto I
	}
	goto s
x:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bI != 0 {
		goto N
	}
	an = 0
	A = l2
O:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ap = ao + A
	bK = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ap <= bK {
		goto v
	}
	if ao < 1073741823-A {
		goto P
	}
	bL = Fn4137(m)
	a = m.M
	C = -1
w:
	if C < 0 {
		goto s
	}
	goto m
y:
	if s == 0 {
		goto Q
	}
	base.MemoryCopy(m, K, r+25, s)
Q:
	L = l0 + 36
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bb + -9
	goto z
k:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	e = bg + 16
	if 7 < l2 {
		goto R
	}
	if l2 < 1 {
		goto a
	}
	Q = l0 + 36
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(e+bh))) = uint8(bi)
	if l2 == 1 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1+R))))
	*(*uint8)(unsafe.Add(a, uint32(e+bj+R))) = uint8(bk)
	if l2 == 2 {
		goto a
	}
	S = l0 + 36
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	*(*uint8)(unsafe.Add(a, uint32(e+bl+T))) = uint8(bm)
	if l2 == 3 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	U = 3
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1+U))))
	*(*uint8)(unsafe.Add(a, uint32(e+bn+U))) = uint8(bo)
	if l2 == 4 {
		goto a
	}
	V = l0 + 36
	bp = *(*int32)(unsafe.Add(a, uint32(V)))
	W = 4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+W))))
	*(*uint8)(unsafe.Add(a, uint32(e+bp+W))) = uint8(bq)
	if l2 == 5 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	X = 5
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+X))))
	*(*uint8)(unsafe.Add(a, uint32(e+br+X))) = uint8(bs)
	if l2 == 6 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	Y = 6
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Y))))
	*(*uint8)(unsafe.Add(a, uint32(e+bt+Y))) = uint8(bu)
a:
	Z = l0 + 36
	bw = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw + l2
	x = l2
	goto l
A:
	be = base.I32_div_s(O, int32(2))
	P = be * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = P
	bf = Fn780(m, l0+32, P)
	a = m.M
	if 0 <= bf {
		goto k
	}
	x = -1
	goto l
R:
	if l2 == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, e+bv, l1, l2)
	goto a
B:
	if u == 0 {
		goto S
	}
	base.MemoryCopy(m, ac, t+25, u)
S:
	ad = l0 + 36
	bC = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC + -9
	goto C
D:
	ak = 0
	goto E
N:
	al = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bJ = base.B2i32(al == -1)
	if al == -1 {
		goto T
	}
	am = l2
U:
	an = bJ
	A = am
	goto O
T:
	am = l2 + 9
	goto U
v:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	c = bO + 16
	if an == 0 {
		goto V
	}
	B = l0 + 36
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = ar
	as = c + ar
	bP = -2
	*(*uint8)(unsafe.Add(a, uint32(as)+8)) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(as))) = -72340172838076674
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ + 9
V:
	if 7 < l2 {
		goto W
	}
	if l2 < 1 {
		goto b
	}
	at = l0 + 36
	bR = *(*int32)(unsafe.Add(a, uint32(at)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c+bR))) = uint8(bS)
	if l2 == 1 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	au = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+au))))
	*(*uint8)(unsafe.Add(a, uint32(c+bT+au))) = uint8(bU)
	if l2 == 2 {
		goto b
	}
	av = l0 + 36
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = 2
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aw))))
	*(*uint8)(unsafe.Add(a, uint32(c+bV+aw))) = uint8(bW)
	if l2 == 3 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = 3
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ax))))
	*(*uint8)(unsafe.Add(a, uint32(c+bX+ax))) = uint8(bY)
	if l2 == 4 {
		goto b
	}
	ay = l0 + 36
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = 4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+az))))
	*(*uint8)(unsafe.Add(a, uint32(c+bZ+az))) = uint8(b0)
	if l2 == 5 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 5
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aA))))
	*(*uint8)(unsafe.Add(a, uint32(c+b1+aA))) = uint8(b2)
	if l2 == 6 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aB = 6
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aB))))
	*(*uint8)(unsafe.Add(a, uint32(c+b3+aB))) = uint8(b4)
b:
	aC = l0 + 36
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = b6 + l2
	C = l2
	goto w
P:
	bM = base.I32_div_s(ap, int32(2))
	aq = bM * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = aq
	bN = Fn780(m, l0+32, aq)
	a = m.M
	if 0 <= bN {
		goto v
	}
	C = -1
	goto w
W:
	if l2 == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, c+b5, l1, l2)
	goto b
K:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	b8 = base.B2i32(aD == -1)
	if aD == -1 {
		goto X
	}
	aE = l4
Y:
	aF = b8
	D = aE
	goto L
X:
	aE = l4 + 9
	goto Y
t:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	d = cd + 16
	if aF == 0 {
		goto Z
	}
	E = l0 + 36
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = aJ
	aK = d + aJ
	ce = -2
	*(*uint8)(unsafe.Add(a, uint32(aK)+8)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(aK))) = -72340172838076674
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cf + 9
Z:
	if 7 < l4 {
		goto aa
	}
	if l4 < 1 {
		goto c
	}
	aL = l0 + 36
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(d+cg))) = uint8(ch)
	if l4 == 1 {
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = 1
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aM))))
	*(*uint8)(unsafe.Add(a, uint32(d+ci+aM))) = uint8(cj)
	if l4 == 2 {
		goto c
	}
	aN = l0 + 36
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aO))))
	*(*uint8)(unsafe.Add(a, uint32(d+ck+aO))) = uint8(cl)
	if l4 == 3 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = 3
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aP))))
	*(*uint8)(unsafe.Add(a, uint32(d+cm+aP))) = uint8(cn)
	if l4 == 4 {
		goto c
	}
	aQ = l0 + 36
	co = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 4
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aR))))
	*(*uint8)(unsafe.Add(a, uint32(d+co+aR))) = uint8(cp)
	if l4 == 5 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = 5
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aS))))
	*(*uint8)(unsafe.Add(a, uint32(d+cq+aS))) = uint8(cr)
	if l4 == 6 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aT = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aT))))
	*(*uint8)(unsafe.Add(a, uint32(d+cs+aT))) = uint8(ct)
c:
	aU = l0 + 36
	cv = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cv + l4
	F = l4
	goto u
M:
	cb = base.I32_div_s(aH, int32(2))
	aI = cb * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = aI
	cc = Fn780(m, l0+32, aI)
	a = m.M
	if 0 <= cc {
		goto t
	}
	F = -1
	goto u
aa:
	if l4 == 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, d+cu, l3, l4)
	goto c
J:
	if l3 == 0 {
		goto ab
	}
	if l4 == 1 {
		cy = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
		b = cy*24 + 20268852
		goto e
	}
ab:
	if l4 == 0 {
		b = 20268832
		goto e
	}
	if !(uint32(l4) < 2147483631) {
		cz = 0
		cA = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, cA, 16928966)
		a = m.M
		b = cz
		goto e
	}
	f = Fn2372(m, l4+17)
	a = m.M
	if f == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aV + 1
ad:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l4
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l4+16))) = uint8(cB)
	q = f
ae:
	if l3 == 0 {
		G = q
		goto i
	}
	if l4 == 0 {
		G = q
		goto i
	}
	base.MemoryCopy(m, q+16, l3, l4)
	b = q
	goto e
i:
	b = G
	goto e
ac:
	aW = Fn4137(m)
	a = m.M
	if aW != 0 {
		q = aW
		goto ae
	}
	G = 0
	goto i
G:
	if i == 0 {
		j = 20268832
		goto h
	}
	if !(uint32(i) < 2147483631) {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, cG, 16928966)
		a = m.M
		j = cF
		goto h
	}
	h = Fn2372(m, i+17)
	a = m.M
	if h == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	a2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < a2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = a2 + 1
ag:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = i
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(h+i+16))) = uint8(cH)
	a4 = h
ah:
	a5 = a4
ai:
	j = a5
	goto h
af:
	a3 = Fn4137(m)
	a = m.M
	if a3 != 0 {
		a4 = a3
		goto ah
	}
	a5 = 0
	goto ai
}
func Fn5685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, n, aa, ab, x, i, ac, ad, ae, y, af, ag, j, k, ah int32
	var ai, z, A, o, g, B, C, D, E, F, p, G, aj, H, ak, b int32
	var I, J, K, L, d, e, N, al, am, O, an, ao, P, l, Q, R int32
	var S, q, r, T, ap, U, V, s, f, W, X, h, aq, Y, t, u int32
	var ar, v, Z, as, at int32
	_ = at
	w = 8
	c = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	n = *(*int32)(unsafe.Add(a, uint32(c+w)))
	if l2 <= n {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ab != 0 {
		goto h
	}
	x = 16785995
i:
	Fn4116(m, aa, x)
	a = m.M
	return -1
g:
	i = n - l2
	ac = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ac <= i {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ae != 0 {
		goto k
	}
	y = 16785995
l:
	Fn4116(m, ad, y)
	a = m.M
	return -1
h:
	x = 16944404
	goto i
j:
	if l2 != 0 {
		goto m
	}
	b = 20309452
a:
	if b == 0 {
		goto b
	}
	if l2 < 1 {
		goto d
	}
	I = l2 & 3
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(l2) < 4 {
		Q = i
		R = 0
		goto n
	}
	K = 2
	L = 0
	d = J + (n<<(uint(K)%32) - l2<<(uint(K)%32))
	e = b + 28
	N = L
o:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e+-12))) = al
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(e+-8))) = am
	O = -4
	an = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(e+O))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	P = 16
	l = N + O
	if L-l2&2147483644 != l {
		d = d + P
		e = e + P
		N = l
		goto o
	}
	if I == 0 {
		goto d
	}
	Q = i - l
	R = 0 - l
n:
	S = 2
	q = J + Q<<(uint(S)%32)
	r = R<<(uint(S)%32) + b + 16
	T = I
p:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	U = 4
	V = T + -1
	if V != 0 {
		q = q + U
		r = r + U
		T = V
		goto p
	}
d:
	s = 8
	*(*int32)(unsafe.Add(a, uint32(c+s))) = i
	f = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	W = *(*int32)(unsafe.Add(a, uint32(f+12)))
	X = f + s
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	aq = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if h != aq {
		v = h
		Z = W
		goto q
	}
	Y = int32(uint32(h)>>3) + 6
	if uint32(h^2147483647) < uint32(Y) {
		goto c
	}
	t = Y + h
	if 536870911 < uint32(t) {
		goto c
	}
	u = Fn2364(m, W, t<<2)
	a = m.M
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = t
	*(*int32)(unsafe.Add(a, uint32(f+12))) = u
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	v = ar
	Z = u
q:
	*(*int32)(unsafe.Add(a, uint32(X))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(Z+v<<2))) = b
	return 0
k:
	y = 16944404
	goto l
b:
	return -1
m:
	if !(-1 < l2) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(l2) {
		goto r
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	j = ag + l2<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	if k == af {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = ai + -1
	Fn2197(m, k)
	a = m.M
	o = k
s:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	g = o
t:
	B = l2 << 2
	if B == 0 {
		goto u
	}
	base.MemoryFill(m, g+16, int32(0), B)
u:
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	p = g + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	G = g + -4
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | aj&3
	H = C + 3824
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	b = g
	goto a
f:
	b = 0
	goto a
v:
	A = Fn4137(m)
	a = m.M
	if A != 0 {
		g = A
		goto t
	}
	goto f
e:
	z = Fn4222(m, 20216096, l2)
	a = m.M
	if z != 0 {
		o = z
		goto s
	}
	goto f
r:
	if 536870907 < uint32(l2) {
		goto v
	}
	goto e
c:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	at = Fn1132(m, as)
	a = m.M
	goto b
	goto b
}
func Fn6036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, aj, b, ak, h, al, am, C, an, ao, ap, D, E, aq, F, ar int32
	var as, at, au, av, f, G, H, aw, ax, ay, n, az, I, aA, J, K int32
	var c, L, N, o, aB, aC, O, P, Q, p, R, i, q, r, j, s int32
	var S, aD, aE, aF, t, u, v, w, aG, x, T, U, y, V, W, X int32
	var Y, z, A, Z, aa, ab, ac, aH, aI, aJ, B, ad, ae, aK, aL, af int32
	var ag, aM, k, ah, ai, l, aN, aO, e, aP int32
	var g int64
	_, _, _, _ = av, ax, aE, aI
	d = 0
	aj = m.G0
	b = aj - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	ak = m.G0
	h = ak - 16
	m.G0 = h
	if l1 != 0 {
		goto n
	}
	Fn515(m, b)
	a = m.M
	f = 1
b:
	m.G0 = h + 16
	if f == 0 {
		e = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 20198044 {
		goto e
	}
	aw = Fn2627(m, H, 20198044)
	a = m.M
	if aw != 0 {
		goto e
	}
	ax = Fn4136(m)
	a = m.M
	n = 0
p:
	if n == 0 {
		e = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn4116(m, az, 16912568)
	a = m.M
	e = d
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP == 0 {
		goto q
	}
	Fn515(m, b)
	a = m.M
q:
	m.G0 = b + 48
	return e
n:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&16 == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if C&64 != 0 {
		goto s
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ao, 16810890)
	a = m.M
	f = an
	goto b
r:
	F = 0
	ar = Fn516(m, l1, b, F)
	a = m.M
	if ar != 0 {
		goto t
	}
	f = 131072
	goto b
s:
	if C&32 == 0 {
		goto u
	}
	D = l1 + 20
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 0
	E = 8
	aq = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	*(*int32)(unsafe.Add(a, uint32(b+E))) = aq
	f = 1
	goto b
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	D = ap
	goto v
t:
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = Fn4103(m, au, 17045398, h)
	a = m.M
	f = F
	goto b
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = aA & 63
	K = J ^ 32
	c = Fn743(m, K, 0)
	a = m.M
	if c == 0 {
		e = d
		goto a
	}
	L = I + 1
	N = G + -1
	o = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if o == 0 {
		O = c
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if aB == 0 {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o+20)))
	P = aC
x:
	if J == 32 {
		Y = L
		z = N
		goto g
	}
	Q = 0
	p = L
	R = Q
	i = Q
	q = K
	r = N
	j = P
y:
	if r < 1 {
		u = 0
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch s + -10 {
	case 0, 3:
		u = 0
		goto c
	default:
	}
	if 190 < uint32((s+-97)&255) {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S == 20198044 {
		goto h
	}
	aD = Fn2627(m, S, 20198044)
	a = m.M
	if aD != 0 {
		goto h
	}
	aE = Fn4136(m)
	a = m.M
	t = 0
A:
	if t == 0 {
		goto i
	}
	af = t
	ag = 16872616
B:
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	Fn4116(m, aM, ag)
	a = m.M
i:
	if c == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if k == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	if aN != 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = c
D:
	e = d
	goto a
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = ay
	goto p
f:
	P = O
	goto x
w:
	O = o + 16
	goto f
g:
	if z < 1 {
		goto k
	}
	A = Y
	Z = z + 1
E:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ab = aa + -10
	if 22 < uint32(ab) {
		goto F
	}
	if int32(1)<<(uint(ab)%32)&4194313 != 0 {
		goto l
	}
F:
	if aa == 96 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ac == 20198044 {
		goto m
	}
	aH = Fn2627(m, ac, 20198044)
	a = m.M
	if aH != 0 {
		goto m
	}
	aI = Fn4136(m)
	a = m.M
	B = 0
G:
	if B == 0 {
		goto i
	}
	af = B
	ag = 16930500
	goto B
H:
	Y = W
	z = X
	goto g
c:
	v = u | R<<6
	if 2 <= i {
		goto I
	}
	T = v
	U = i + 6
	y = q
	V = j
J:
	W = p + 1
	X = r + -1
	if 0 < y {
		p = W
		R = T
		i = U
		q = y
		r = X
		j = V
		goto y
	}
	goto H
z:
	u = s&63 ^ 32
	goto c
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = aF
	goto A
I:
	w = i + -2
	aG = int32(uint32(v) >> (uint(w) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aG)
	x = -1
	T = v & int32(int64(x<<(uint(w)%32))^int64(x))
	U = w
	y = q + x
	V = j + 1
	goto J
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c+260)))
	aL = Fn744(m, c, aK)
	a = m.M
	e = aL
	goto a
l:
	ad = 1
	ae = Z + -1
	if ad < ae {
		A = A + ad
		Z = ae
		goto E
	}
	goto k
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = aJ
	goto G
j:
	goto D
C:
	Fn2365(m, c)
	a = m.M
	goto j
}
func Fn6404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, s, aK, t, aL, L, u, aM, z, l, N, O, P, Q, A, R int32
	var S, T, B, U, V, aN, q, c, aO, aP, aQ, aR, aS, g, W, aT int32
	var X, r, C, b, D, aU, h, E, aV, aW, aX, Y, Z, v, n, aY int32
	var aa, ab, aZ, ac, a0, ad, ae, a1, af, ag, ah, a2, a3, d, ai, F int32
	var a4, aj, a5, ak, al, w, a6, am, an, i, a7, a8, a9, ba, j, ao int32
	var bb, ap, aq, ar, e, as, at, G, au, bc, H, o, f, av, aw, ax int32
	var ay, I, az, J, bd, be, bf, aA, aB, bg, K, aC, aD, aE, aF, aG int32
	var p, aH, aI, x, y, k int32
	_, _ = a1, a2
	if l1&3 == 0 {
		l = l1
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aJ != 0 {
		goto q
	}
	c = l1 - l1
r:
	if -1 < c {
		goto s
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aP, 16907759)
	a = m.M
	b = aO
c:
	if b == 0 {
		return 0
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aU = m.G0
	h = aU - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if E == 20193232 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if aV&536870912 != 0 {
		goto f
	}
	aW = Fn2627(m, E, 20193232)
	a = m.M
	if aW != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	d = 0
d:
	m.G0 = h + 16
	if d == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		p = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	p = d
g:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		k = p
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		k = p
		goto a
	}
	x = b
	y = p
h:
	Fn2144(m, x)
	a = m.M
	k = y
a:
	return k
e:
	c = q - l1
	goto r
b:
	N = l + -5
	O = l + -4
u:
	P = 4
	Q = N + P
	A = O + P
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = A
		goto u
	}
	T = Q
	B = A
v:
	U = 1
	V = T + U
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aN != 0 {
		T = V
		B = B + U
		goto v
	}
	q = V
	goto e
q:
	s = l1 + 1
	if s&3 == 0 {
		l = s
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aK == 0 {
		q = s
		goto e
	}
	t = l1 + 2
	if t&3 == 0 {
		l = t
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aL == 0 {
		q = t
		goto e
	}
	L = 3
	u = l1 + L
	if u&L == 0 {
		l = u
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aM == 0 {
		q = u
		goto e
	}
	z = l1 + 4
	if z&3 != 0 {
		q = z
		goto e
	}
	l = z
	goto b
s:
	if l1 == 0 {
		goto w
	}
	if c == 1 {
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		b = aQ*24 + 20268852
		goto c
	}
w:
	if c == 0 {
		b = 20268832
		goto c
	}
	if !(uint32(c) < 2147483631) {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, aS, 16928966)
		a = m.M
		b = aR
		goto c
	}
	g = Fn2372(m, c+17)
	a = m.M
	if g == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = W + 1
y:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = c
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c+16))) = uint8(aT)
	r = g
z:
	if l1 == 0 {
		C = r
		goto i
	}
	if c == 0 {
		C = r
		goto i
	}
	base.MemoryCopy(m, r+16, l1, c)
	b = r
	goto c
i:
	b = C
	goto c
x:
	X = Fn4137(m)
	a = m.M
	if X != 0 {
		r = X
		goto z
	}
	C = 0
	goto i
t:
	F = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if aj == F {
		ak = F
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a5
A:
	if ak != 0 {
		p = F
		goto g
	}
	al = 0
	if c < 1 {
		an = al
		goto k
	}
	w = al
B:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if a6 == 125 {
		an = w
		goto k
	}
	am = w + 1
	if c != am {
		w = am
		goto B
	}
C:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
D:
	H = c
	o = b
l:
	f = Fn3050(m, o+16, H, 0, 16798100, 0)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto m
	}
	Fn2144(m, o)
	a = m.M
m:
	if f != 0 {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax <= 1073741823 {
		goto F
	}
	return 0
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aX != 20225472 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if Y != -1 {
		ah = Y
		goto n
	}
G:
	Z = Fn2165(m, b)
	a = m.M
	if Z != -1 {
		ah = Z
		goto n
	}
	v = 0
	n = Fn4125(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	if aY == aa {
		goto H
	}
	Fn4105(m, n)
	a = m.M
	d = v
	goto d
n:
	a2 = Fn1781(m, D, b, ah, h+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = a3
	goto d
H:
	ab = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ab != 20193232 {
		goto I
	}
	ad = 17036955
	ae = aa
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	a1 = Fn4103(m, ae, ad, h)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		d = v
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		d = v
		goto d
	}
	Fn2144(m, n)
	a = m.M
	d = v
	goto d
I:
	aZ = Fn2627(m, ab, 20193232)
	a = m.M
	if aZ != 0 {
		goto K
	}
	ac = 17036996
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = ac
	ae = a0
	goto J
K:
	ac = 17036955
	goto L
M:
	bc = 123
	*(*uint8)(unsafe.Add(a, uint32(e+16))) = uint8(bc)
	if c == 0 {
		H = i
		o = e
		goto l
	}
	base.MemoryCopy(m, e+17, l1, c)
	H = i
	o = e
	goto l
k:
	if an == c {
		goto C
	}
	i = c + 1
	if -1 < i {
		goto N
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a8, 16907759)
	a = m.M
	e = a7
j:
	if e != 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		k = 0
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	G = 0
	if at == G {
		x = b
		y = G
		goto h
	}
	k = G
	goto a
N:
	if i == 0 {
		e = 20268832
		goto j
	}
	if !(uint32(i) < 2147483631) {
		a9 = 0
		ba = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, ba, 16928966)
		a = m.M
		e = a9
		goto j
	}
	j = Fn2372(m, c+18)
	a = m.M
	if j == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20154224
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = ao + 1
P:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = i
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(j+i+16))) = uint8(bb)
	aq = j
Q:
	ar = aq
R:
	e = ar
	goto j
O:
	ap = Fn4137(m)
	a = m.M
	if ap != 0 {
		aq = ap
		goto Q
	}
	ar = 0
	goto R
E:
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if bd&32 != 0 {
		goto S
	}
	if J == 20193232 {
		goto T
	}
	be = Fn2627(m, J, 20193232)
	a = m.M
	if be == 0 {
		goto U
	}
T:
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bf, 16792923)
	a = m.M
	K = -1
o:
	if K <= -1 {
		goto V
	}
	p = f
	goto g
F:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	I = 0
	if ay == I {
		x = b
		y = I
		goto h
	}
	k = I
	goto a
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE <= 1073741823 {
		goto W
	}
	return 0
S:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 1
X:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
Y:
	bg = Fn1792(m, az, b, f)
	a = m.M
	K = bg
	goto o
U:
	Fn4147(m, 16960634, 2799)
	a = m.M
	K = -1
	goto o
W:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	aG = 0
	if aF != 0 {
		k = aG
		goto a
	}
	x = f
	y = aG
	goto h
}
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, h, K, b, L, N, O, d, P, Q, R, r, S, s, T, U int32
	var V, g, j, t, W, X, Y, u, Z, aa, ab, v, ac, w, ad, c int32
	var ae, f, k, x, l, n, y, z, A, o, B, af, C, p, q, ag int32
	var D, ah, E, F, ai, G, aj, i, ak, al, H, I, am, e int32
	_, _ = S, V
	J = m.G0
	h = J - 16
	m.G0 = h
	if uint32(l2+-1) < 2 {
		goto e
	}
	K = Fn4245(m, 16894858, l2, 1, 2)
	a = m.M
	if K != 0 {
		goto e
	}
	e = 0
a:
	m.G0 = h + 16
	return e
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&16 != 0 {
		goto i
	}
	O = m.G0
	d = O - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	if b != 20198636 {
		goto j
	}
	r = 16920033
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(d))) = 16894858
	S = Fn4103(m, P, 16847981, d)
	a = m.M
	m.G0 = d + 16
	e = 0
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if s == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = Fn4103(m, U, 16941771, h)
	a = m.M
	e = T
	goto a
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	r = R
	goto k
l:
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	j = g & 32
	switch int32(uint32(g)>>2)&7 + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if j == 0 {
		goto o
	}
	if g&64 != 0 {
		goto p
	}
	v = 28
q:
	w = b + v
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	c = ad
b:
	if l2 < 2 {
		f = 0
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = ae
s:
	if l0 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 20198044 {
		goto c
	}
	x = 20198044
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto t
	}
	n = k
u:
	if n != x {
		goto v
	}
	q = 1
f:
	if q != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	if ah == 0 {
		goto w
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	if E != 255 {
		I = E
		goto g
	}
c:
	F = -1
	if 1114111 < uint32(c) {
		i = F
		goto h
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[92]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<8|c&127<<1)+uint32(_consts[93]))))
	if uint32((G+-16)&65535) < 65526 {
		i = F
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[94]))))
	i = aj
h:
	if -1 < i {
		I = i
		goto g
	}
w:
	if f != 0 {
		goto x
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, al, 16894852)
	a = m.M
	e = ak
	goto a
n:
	if j == 0 {
		goto y
	}
	if g&64 != 0 {
		goto z
	}
	u = 28
A:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	c = Z
	goto b
m:
	if j == 0 {
		goto B
	}
	if g&64 != 0 {
		goto C
	}
	t = 28
D:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	c = W
	goto b
B:
	X = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	c = Y
	goto b
C:
	t = 20
	goto D
y:
	aa = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	c = ab
	goto b
z:
	u = 20
	goto A
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b+28)))
	w = ac
	goto r
p:
	v = 20
	goto q
g:
	am = Fn1648(m, I)
	a = m.M
	e = am
	goto a
d:
	q = p
	goto f
t:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if A < 1 {
		p = z
		goto d
	}
	o = l + 16
	B = A
E:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if af == x {
		goto F
	}
	C = B + -1
	if C == 0 {
		p = z
		goto d
	}
	o = o + 4
	B = C
	goto E
G:
	p = 0
	goto d
v:
	y = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if y != 0 {
		n = y
		goto u
	}
	goto G
F:
	q = 1
	goto f
x:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	e = f
	goto a
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, c, k, S, T, U, V, W, X, g, l, r, s, Y, Z, t int32
	var u, v, w, b, x, f, aa, ab, y, ac, z, n, ad, ae, o, A int32
	var B, p, C, h, i, af, ag, D, d, E, F, G, ah, H, I, J int32
	var K, L, q, N, ai, O, aj, j, P, Q, ak, e int32
	R = m.G0
	c = R - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if k != 0 {
		goto h
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4116(m, T, 16800269)
	a = m.M
	e = S
a:
	m.G0 = c + 16
	return e
h:
	U = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if U == 0 {
		goto i
	}
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	V = Fn873(m, 20285736, c, -2147483645, 0)
	a = m.M
	g = V
k:
	if g == 0 {
		goto b
	}
	l = 20198636
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		e = l
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		e = l
		goto a
	}
	Fn2144(m, g)
	a = m.M
	e = l
	goto a
l:
	ak = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = b
	e = 20198636
	goto a
b:
	e = 0
	goto a
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if Z != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = l2
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < u {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = l3
	e = 20198636
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = Fn873(m, 20285736, c, -2147483645, W)
	a = m.M
	g = X
	goto k
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v + 1
o:
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w + 1
p:
	b = Fn2574(m, l2, l3)
	a = m.M
	if b == 0 {
		goto b
	}
	x = l1 + 20
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
		goto q
	}
	if b == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+84)))
	if ab&33554432 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
r:
	ac = *(*int32)(unsafe.Add(a, uint32(f+16)))
	z = f + 8
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	if ac <= n {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = n + 1
	ad = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(ad+n<<2))) = b
	o = 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if o != 0 {
		goto b
	}
	e = 20198636
	goto a
q:
	p = 1
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	if i == C {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26]))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = ag + -1
	Fn2197(m, i)
	a = m.M
	d = i
u:
	E = Fn2363(m, p, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = E
	if E != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	ah = Fn4137(m)
	a = m.M
	H = ah
w:
	j = H
x:
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	if j != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
d:
	Fn4147(m, 16960581, 569)
	a = m.M
	o = -1
	goto e
s:
	ae = Fn1566(m, f, b)
	a = m.M
	o = ae
	goto e
v:
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	N = d + -4
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | ai&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = p
	*(*int32)(unsafe.Add(a, uint32(d+8))) = p
	O = I + 3824
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	j = d
	goto x
t:
	D = Fn4220(m, 20187664)
	a = m.M
	if D == 0 {
		H = C
		goto w
	}
	d = D
	goto u
}
func Fn6973(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, V, b, l, u, v, w, W, d, x, X, Y, p, y, z, e int32
	var q, A, B, Z, f, C, aa, ab, r, D, E, g, F, G, H, ac int32
	var h, I, ad, ae, s, J, K, i, af, L, N, ag, ah, O, ai, t int32
	var P, Q, n, aj, R, ak, al, j, S, am, an, o, T, U, c int32
	k = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[95]))
	if l == 0 {
		c = k
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != 0 {
		goto f
	}
	e = l
	q = 17063712
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if A != 0 {
		goto h
	}
	g = e
	F = q
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if G != 0 {
		goto j
	}
	i = g
k:
	af = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if af == 0 {
		goto l
	}
	n = i
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = 12
	ak = *(*int32)(unsafe.Add(a, uint32(aj+R)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	al = m.G0
	j = al - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	S = j + R
	Fn2994(m, S)
	a = m.M
	am = Fn3065(m, S, 17036948, b)
	a = m.M
	if -1 < am {
		goto n
	}
	Fn2998(m, j+12)
	a = m.M
	o = 0
o:
	m.G0 = j + 48
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		c = o
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		c = o
		goto a
	}
	Fn2144(m, n)
	a = m.M
	c = o
a:
	m.G0 = b + 64
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	v = 48
	w = b + v
	W = m.G0
	d = W - v
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = d + 12
	Fn2994(m, x)
	a = m.M
	X = Fn3065(m, x, 16956612, w)
	a = m.M
	if -1 < X {
		goto p
	}
	Fn2998(m, d+12)
	a = m.M
	p = 0
q:
	m.G0 = d + 48
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	if p == 0 {
		c = k
		goto a
	}
	e = p
	q = 17053331
	goto g
p:
	Y = Fn3011(m, d+12)
	a = m.M
	p = Y
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	B = b + 32
	Z = m.G0
	f = Z - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	C = f + 12
	Fn2994(m, C)
	a = m.M
	aa = Fn3065(m, C, 16956620, B)
	a = m.M
	if -1 < aa {
		goto r
	}
	Fn2998(m, f+12)
	a = m.M
	r = 0
s:
	m.G0 = f + 48
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	if r == 0 {
		c = k
		goto a
	}
	g = r
	F = 17053331
	goto i
r:
	ab = Fn3011(m, f+12)
	a = m.M
	r = ab
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	H = b + 16
	ac = m.G0
	h = ac - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	I = h + 12
	Fn2994(m, I)
	a = m.M
	ad = Fn3065(m, I, 16956635, H)
	a = m.M
	if -1 < ad {
		goto t
	}
	Fn2998(m, h+12)
	a = m.M
	s = 0
u:
	m.G0 = h + 48
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	if s == 0 {
		c = k
		goto a
	}
	i = s
	goto k
t:
	ae = Fn3011(m, h+12)
	a = m.M
	s = ae
	goto u
l:
	L = 17003559
	N = Fn12685(m, L)
	a = m.M
	if -1 < N {
		goto v
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ah, 16900328)
	a = m.M
	t = ag
w:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
e:
	if t == 0 {
		c = k
		goto a
	}
	n = t
	goto m
v:
	O = 0
	ai = Fn3050(m, L, N, 1, O, O)
	a = m.M
	t = ai
	goto w
n:
	an = Fn3011(m, j+12)
	a = m.M
	o = an
	goto o
}
func Fn7156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, ae, b, af, B, ag, ah, C, D, h, ai, aj, c, ak, k, al int32
	var l, am, E, n, an, t, g, F, G, H, I, u, J, K, L, v int32
	var N, O, ao, i, P, ap, aq, ar, f, as, at, au, Q, av, o, aw int32
	var ax, p, ay, az, aA, q, w, aB, R, aC, S, T, aD, U, aE, V int32
	var W, x, y, aF, X, Y, Z, aa, ab, ac, aG, aH, ad, z, aI, d int32
	var r, aJ, aK, aL, s, e, aM int32
	var j int64
	_ = av
	A = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	if uint32(l2+-1) < 4 {
		goto h
	}
	af = Fn4245(m, 16934247, l2, 1, 4)
	a = m.M
	if af == 0 {
		e = A
		goto a
	}
h:
	B = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = Fn516(m, ag, b+24, B)
	a = m.M
	if ah != 0 {
		e = B
		goto a
	}
	C = 0
	if l2 < 2 {
		x = C
		y = C
		goto d
	}
	D = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 20198636 {
		o = D
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 == 0 {
		goto i
	}
	c = Fn3114(m, h, b+76)
	a = m.M
	if c == 0 {
		goto j
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 0 {
		goto k
	}
	P = c - c
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == ap {
		o = c
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aq, 16867040)
	a = m.M
j:
	e = 0
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM == 0 {
		goto m
	}
	Fn515(m, b+24)
	a = m.M
m:
	m.G0 = b + 80
	return e
g:
	ac = Fn3080(m, Z, aa, ab, b+76, Y)
	a = m.M
	if ac != 0 {
		goto n
	}
	e = 0
	goto a
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = b + 72
	Z = aF
	aa = X
	ab = x
	goto g
f:
	if l2 == 2 {
		x = o
		y = D
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ax = m.G0
	p = ax - 16
	m.G0 = p
	ay = Fn1653(m, aw, p+12)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if az == 0 {
		q = ay
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aA, 16791302)
	a = m.M
	q = -1
o:
	m.G0 = p + 16
	if q != -1 {
		goto p
	}
	w = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if R == w {
		S = w
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aC
q:
	if S != 0 {
		e = w
		goto a
	}
p:
	if uint32(l2) < 4 {
		x = o
		y = q
		goto d
	}
	T = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	U = Fn2163(m, aD)
	a = m.M
	if U < T {
		e = T
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	if U != 0 {
		goto r
	}
	W = b + 72
s:
	Y = W
	Z = aE
	aa = V
	ab = o
	goto g
i:
	ar = m.G0
	f = ar - 16
	m.G0 = f
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 20198636 {
		goto t
	}
	Q = 16920033
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934247
	av = Fn4103(m, as, 16847981, f)
	a = m.M
	m.G0 = f + 16
	e = 0
	goto a
c:
	P = i - c
	goto l
b:
	F = g + -5
	G = g + -4
v:
	H = 4
	I = F + H
	u = G + H
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = u
		goto v
	}
	L = I
	v = u
w:
	N = 1
	O = L + N
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ao != 0 {
		L = O
		v = v + N
		goto w
	}
	i = O
	goto c
k:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am == 0 {
		i = l
		goto c
	}
	E = 3
	n = c + E
	if n&E == 0 {
		g = n
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if an == 0 {
		i = n
		goto c
	}
	t = c + 4
	if t&3 != 0 {
		i = t
		goto c
	}
	g = t
	goto b
t:
	at = *(*int32)(unsafe.Add(a, uint32(h+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	Q = au
	goto u
r:
	W = 0
	goto s
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	ad = 16897868
	z = 0
	aI = m.G0
	d = aI - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	r = Fn4648(m, ad, z)
	a = m.M
	if r < z {
		s = z
		goto e
	}
	if r != 0 {
		goto x
	}
	s = 20198636
e:
	m.G0 = d + 16
	e = s
	goto a
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	if r == 1 {
		aK = Fn4649(m, d+8, d+4)
		a = m.M
		s = aK
		goto e
	}
	aL = Fn4650(m, d+8, d+4, 0, r)
	a = m.M
	s = aL
	goto e
}
func Fn7163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, ae, b, af, B, ag, ah, C, D, h, ai, aj, c, ak, k, al int32
	var l, am, E, n, an, t, g, F, G, H, I, u, J, K, L, v int32
	var N, O, ao, i, P, ap, aq, ar, f, as, at, au, Q, av, o, aw int32
	var ax, p, ay, az, aA, q, w, aB, R, aC, S, T, aD, U, aE, V int32
	var W, x, y, aF, X, Y, Z, aa, ab, ac, aG, aH, ad, z, aI, d int32
	var r, aJ, aK, aL, s, e, aM int32
	var j int64
	_ = av
	A = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	if uint32(l2+-1) < 4 {
		goto h
	}
	af = Fn4245(m, 16934264, l2, 1, 4)
	a = m.M
	if af == 0 {
		e = A
		goto a
	}
h:
	B = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = Fn516(m, ag, b+24, B)
	a = m.M
	if ah != 0 {
		e = B
		goto a
	}
	C = 0
	if l2 < 2 {
		x = C
		y = C
		goto d
	}
	D = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 20198636 {
		o = D
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 == 0 {
		goto i
	}
	c = Fn3114(m, h, b+76)
	a = m.M
	if c == 0 {
		goto j
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 0 {
		goto k
	}
	P = c - c
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == ap {
		o = c
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aq, 16867040)
	a = m.M
j:
	e = 0
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM == 0 {
		goto m
	}
	Fn515(m, b+24)
	a = m.M
m:
	m.G0 = b + 80
	return e
g:
	ac = Fn3081(m, Z, aa, ab, b+76, Y)
	a = m.M
	if ac != 0 {
		goto n
	}
	e = 0
	goto a
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = b + 72
	Z = aF
	aa = X
	ab = x
	goto g
f:
	if l2 == 2 {
		x = o
		y = D
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ax = m.G0
	p = ax - 16
	m.G0 = p
	ay = Fn1653(m, aw, p+12)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if az == 0 {
		q = ay
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aA, 16791302)
	a = m.M
	q = -1
o:
	m.G0 = p + 16
	if q != -1 {
		goto p
	}
	w = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if R == w {
		S = w
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aC
q:
	if S != 0 {
		e = w
		goto a
	}
p:
	if uint32(l2) < 4 {
		x = o
		y = q
		goto d
	}
	T = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	U = Fn2163(m, aD)
	a = m.M
	if U < T {
		e = T
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	if U != 0 {
		goto r
	}
	W = b + 72
s:
	Y = W
	Z = aE
	aa = V
	ab = o
	goto g
i:
	ar = m.G0
	f = ar - 16
	m.G0 = f
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 20198636 {
		goto t
	}
	Q = 16920033
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934264
	av = Fn4103(m, as, 16847981, f)
	a = m.M
	m.G0 = f + 16
	e = 0
	goto a
c:
	P = i - c
	goto l
b:
	F = g + -5
	G = g + -4
v:
	H = 4
	I = F + H
	u = G + H
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = u
		goto v
	}
	L = I
	v = u
w:
	N = 1
	O = L + N
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ao != 0 {
		L = O
		v = v + N
		goto w
	}
	i = O
	goto c
k:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am == 0 {
		i = l
		goto c
	}
	E = 3
	n = c + E
	if n&E == 0 {
		g = n
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if an == 0 {
		i = n
		goto c
	}
	t = c + 4
	if t&3 != 0 {
		i = t
		goto c
	}
	g = t
	goto b
t:
	at = *(*int32)(unsafe.Add(a, uint32(h+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	Q = au
	goto u
r:
	W = 0
	goto s
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	ad = 16897868
	z = 0
	aI = m.G0
	d = aI - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	r = Fn4648(m, ad, z)
	a = m.M
	if r < z {
		s = z
		goto e
	}
	if r != 0 {
		goto x
	}
	s = 20198636
e:
	m.G0 = d + 16
	e = s
	goto a
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	if r == 1 {
		aK = Fn4649(m, d+8, d+4)
		a = m.M
		s = aK
		goto e
	}
	aL = Fn4650(m, d+8, d+4, 0, r)
	a = m.M
	s = aL
	goto e
}
func Fn7261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if f == 0 {
		goto c
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if w == 0 {
		goto k
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if y == 0 {
		goto l
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if A == 0 {
		goto m
	}
	B = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if C == 0 {
		goto n
	}
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, C, l2)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if E == 0 {
		goto o
	}
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, E, l2)
	a = m.M
	if F != 0 {
		b = F
		goto a
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if G == 0 {
		goto p
	}
	H = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, G, l2)
	a = m.M
	if H != 0 {
		b = H
		goto a
	}
p:
	b = 0
a:
	return b
}
func Fn7313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, j, ap, aq, ar, as, at, au, av, aw, H, I, w, x, J, ax int32
	var ay, k, y, K, f, b, d, z, A, L, N, c, O, az, l, P int32
	var Q, n, aA, aB, aC, aD, R, aE, S, o, p, aF, T, aG, U, V int32
	var h, W, aH, aI, B, aJ, C, X, g, q, aK, D, aL, aM, Y, Z int32
	var aa, ab, ac, aN, aO, E, ad, aP, aQ, aR, ae, F, aS, aT, af, aU int32
	var ag, r, ah, ai, s, aj, ak, t, aV, aW, u, al, am, v, aX, aY int32
	var aZ, e int32
	var i, a0, G, an int64
	_ = aR
	ao = m.G0
	j = ao - 16
	m.G0 = j
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < ap {
		goto r
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ar, 16925711)
	a = m.M
	e = aq
a:
	m.G0 = j + 16
	return e
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if as&2 == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		au = *(*int32)(unsafe.Add(a, uint32(at+12)))
		av = *(*int32)(unsafe.Add(a, uint32(au+4)))
		*(*int32)(unsafe.Add(a, uint32(j))) = 16905094
		aw = Fn4103(m, av, 16858519, j)
		a = m.M
		e = aw
		goto a
	}
	H = 8192
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I == 0 {
		f = H
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(I+48)))
	if uint64(i+-2147483647) < 18446744071562067970 {
		f = H
		goto b
	}
	w = base.I32_wrap_i64(i) + 1
	if uint64(i) < 65536 {
		f = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, x)
	a = m.M
	J = 8
	ax = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	ay = m.G0
	k = ay - 16
	m.G0 = k
	y = Fn12359(m, ax, k+J)
	a = m.M
	if y == 0 {
		goto s
	}
	if y == 76 {
		goto t
	}
	K = y
u:
	*(*int32)(unsafe.Add(a, _consts[96])) = K
	G = -1
v:
	m.G0 = k + 16
	if x != 0 {
		goto w
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = Fn743(m, f, 0)
	a = m.M
	if b != 0 {
		goto x
	}
	e = 0
	goto a
s:
	a0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	G = a0
	goto v
t:
	K = 70
	goto u
y:
	if uint64(i) < uint64(G) {
		f = w
		goto b
	}
	an = i - G
	if 2147483645 < uint64(an) {
		f = w
		goto b
	}
	f = base.I32_wrap_i64(an) + 1
	goto b
w:
	Fn4781(m, x)
	a = m.M
	goto y
x:
	d = 0
	z = f
z:
	if d < z {
		q = z
		goto e
	}
	if 65536 < uint32(d) {
		goto A
	}
	A = d + 256
B:
	L = 8192
	if uint32(L) < uint32(A) {
		goto C
	}
	N = L
D:
	c = N + d
	if 0 < c {
		goto E
	}
	O = 0
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, az, 16945171)
	a = m.M
	if b == O {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if l == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if aA != 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))) = b
G:
	e = O
	goto a
H:
	aZ = Fn744(m, b, d)
	a = m.M
	e = aZ
	goto a
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if D == 0 {
		Y = b
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if aL == 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D+20)))
	Z = aM
J:
	aa = q - d
	ab = 2147483647
	if uint32(aa) < uint32(ab) {
		goto K
	}
	ac = ab
l:
	aN = Fn4272(m)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aO
	E = Fn12333(m, aK, Z+d, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn4273(m, aN)
	a = m.M
	if -1 < E {
		goto m
	}
	if ad != 27 {
		goto m
	}
	aP = Fn6923(m)
	a = m.M
	if aP == 0 {
		goto l
	}
	ae = 27
L:
	*(*int32)(unsafe.Add(a, _consts[96])) = ae
	F = -1
M:
	switch F + 1 {
	case 0:
		goto N
	case 1:
		goto n
	default:
	}
	d = F + d
	z = q
	goto z
E:
	aC = *(*int32)(unsafe.Add(a, uint32(b+260)))
	if c <= aC {
		q = c
		goto e
	}
	if -1 < c {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aD, 17003519)
	a = m.M
	g = -1
c:
	if g < 0 {
		e = 0
		goto a
	}
	q = c
	goto e
A:
	A = int32(uint32(d) >> 3)
	goto B
C:
	N = A
	goto D
j:
	goto G
F:
	Fn2365(m, b)
	a = m.M
	goto j
O:
	R = b + 260
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	if c <= aE {
		goto d
	}
	S = 256
	o = b + S
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		T = S
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p+8)))
	T = aF
P:
	if c <= T {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+268)))
	if aG == 0 {
		h = c
		goto Q
	}
	U = int32(uint32(c) >> 2)
	if uint32(U^2147483647) < uint32(c) {
		goto R
	}
	V = U
S:
	h = V + c
Q:
	W = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if p == 0 {
		goto T
	}
	if W == 0 {
		goto U
	}
	aH = Fn643(m, p, h)
	a = m.M
	if aH != 0 {
		g = -1
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	g = 0
	goto c
R:
	V = 0
	goto S
T:
	if W == 0 {
		goto V
	}
	B = Fn640(m, 0, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto W
	}
	g = -1
	goto c
U:
	aI = Fn779(m, o, h)
	a = m.M
	if aI == 0 {
		goto d
	}
	g = -1
	goto c
o:
	base.MemoryCopy(m, X, b, int32(256))
	goto d
V:
	C = Fn740(m, 0, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto X
	}
	g = -1
	goto c
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(B+20)))
	X = aJ
	goto o
X:
	X = C + 16
	goto o
n:
	goto H
N:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[96]))
	if aT != 6 {
		goto Y
	}
	af = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = aU + 88
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	if r == af {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	if 0 < d {
		goto n
	}
	if b == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if s == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	if aV != 0 {
		goto Z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11]))) = b
aa:
	e = 20198636
	goto a
k:
	Z = Y
	goto J
I:
	Y = D + 16
	goto k
K:
	ac = aa
	goto l
m:
	if -1 < E {
		F = E
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[97]))
	aR = Fn4141(m, aQ)
	a = m.M
	ae = ad
	goto L
Y:
	if b == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if u == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto i
	}
	Fn2144(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if aX != 0 {
		goto ab
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11]))) = b
ac:
	e = aS
	goto a
p:
	goto aa
Z:
	Fn2365(m, b)
	a = m.M
	goto p
q:
	goto ac
ab:
	Fn2365(m, b)
	a = m.M
	goto q
}
func Fn7414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, t, c, aE, h, u, v, w, G, x, H, d, aF, b, aG, aH int32
	var aI, i, aJ, I, J, K, L, aK, y, z, N, aL, j, O, P, aM int32
	var Q, k, R, S, T, U, aN, V, aO, W, A, X, l, Y, aP, n int32
	var aQ, B, aR, Z, aa, C, ab, ac, aS, D, aT, ad, aU, aV, aW, aX int32
	var E, ae, F, o, aY, p, e, af, ag, aZ, ah, ai, aj, f, ak, al int32
	var q, am, an, ao, ap, aq, a0, ar, as, a1, at, au, a2, av, aw, ax int32
	var a3, a4, ay, r, az, aA, s, a5, a6, a7, a8, aB, g int32
	var a9, aC int64
	_, _ = aX, a2
	aD = m.G0
	t = aD - 16
	m.G0 = t
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	u = l1 + 16
	v = aE + c
f:
	w = 0
	G = Fn4244(m, u, c, l2, w, 20486704, 1, 2, w, w, t+8)
	a = m.M
	if G != 0 {
		x = G
		H = v
		goto g
	}
	g = -1
a:
	m.G0 = t + 16
	return g
g:
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if H == 1 {
		A = 131072
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x+4)))
	b = Fn507(m, aF)
	a = m.M
	if b == 0 {
		goto q
	}
	if b != 0 {
		goto r
	}
	Fn4147(m, 16960771, 714)
	a = m.M
i:
	Q = -1
s:
	k = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	if k != -1 {
		A = k
		goto h
	}
q:
	T = -1
	U = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(aN+88)))
	if V == U {
		W = U
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aO
t:
	if W != 0 {
		g = T
		goto a
	}
	A = T
h:
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	X = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = 20482280
	aP = m.G0
	n = aP - 16
	m.G0 = n
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if aQ&2 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l+448)))
	if B == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if aR == Y {
		E = B
		goto m
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l+172)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aa < 2 {
		goto l
	}
	C = Z + 20
	ab = aa + -1
v:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if aS&2 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(ac+448)))
	if D == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D+44)))
	if aT == Y {
		E = D
		goto m
	}
n:
	ad = ab + -1
	if ad != 0 {
		C = C + 4
		ab = ad
		goto v
	}
l:
	aU = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	aX = Fn4103(m, aW, 16923199, n)
	a = m.M
	E = aV
m:
	m.G0 = n + 16
	ae = 12
	F = *(*int32)(unsafe.Add(a, uint32(E+ae)))
	o = 0
	aY = m.G0
	p = aY - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	e = Fn873(m, 20302092, p+ae, -2147483647, o)
	a = m.M
	if e == o {
		f = o
		goto b
	}
	if e == 20150616 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	Fn4116(m, aZ, 17015477)
	a = m.M
	f = o
b:
	m.G0 = p + 16
	if f == 0 {
		g = X
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
x:
	al = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	if q == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
c:
	ao = l0 + 104
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 4294967296
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap < aq {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a0, 16908063)
	a = m.M
	s = -1
d:
	if s < 0 {
		g = X
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = aC
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = aC
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(F+36)))
	if a5 != a6 {
		aB = ap
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(F+48)))
	aB = base.B2i32(a7 == a8)
z:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = aB
	g = 0
	goto a
p:
	h = l1 + 16
	if h == 0 {
		u = h
		v = c
		goto f
	}
	if 2 <= uint32(c+-1) {
		u = h
		v = c
		goto f
	}
	x = h
	H = c
	goto g
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&1 == 0 {
		aI = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aI, 16951298)
		a = m.M
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(i)) {
		aJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
		k = aJ * (1 - i&3)
		goto j
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = i & I
	L = J<<2 + b
	aK = *(*int32)(unsafe.Add(a, uint32(L+8)))
	y = aK
	z = L + 4
	N = J + -1
A:
	if 3 < uint32(y) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	j = aL | y<<30
	O = N + -1
	if 0 < O {
		y = j
		z = z + -4
		N = O
		goto A
	}
	if j < 0 {
		goto B
	}
	k = j * (1 - K)
	goto j
e:
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aM, 16803312)
	a = m.M
	goto i
B:
	if uint32(K) < 2 {
		goto e
	}
	P = -2147483648
	if j == P {
		Q = P
		goto s
	}
	goto e
w:
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	if !(ah <= 1073741823) {
		f = 20150616
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, _consts[83])) = ai
	if ai != 0 {
		f = 20150616
		goto b
	}
	aj = 20150616
	Fn2144(m, aj)
	a = m.M
	f = aj
	goto b
y:
	ar = l0 + 48
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		at = aq
		goto C
	}
	Fn2365(m, as)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	at = a1
C:
	au = Fn2362(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = au
	if au == 0 {
		a2 = Fn4137(m)
		a = m.M
		s = -1
		goto d
	}
	av = l0 + 96
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 0 {
		goto D
	}
	Fn5122(m, aw)
	a = m.M
D:
	ax = Fn5121(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = ax
	if ax == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4116(m, a3, 16896606)
		a = m.M
		s = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ay = a4 + -1
	r = ay
E:
	az = 1
	if r&az != 0 {
		r = r >> (uint(az) % 32)
		goto E
	}
	if r != 0 {
		goto F
	}
	aA = ay
G:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = aA
	a9 = Fn7407(m, l0)
	a = m.M
	if a9 != -1 {
		goto H
	}
	Fn4127(m)
	a = m.M
H:
	s = 0
	goto d
F:
	aA = 0
	goto G
}
func Fn7417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, aA, D, aB, aC, E, aD, aE, h, r, F, G, i, H, aF, aG int32
	var aH, I, aI, aJ, aK, f, aL, aM, aN, aO, aP, aQ, aR, J, K, L int32
	var aS, aT, N, O, aU, P, s, Q, aV, t, aW, aX, aY, u, aZ, a0 int32
	var R, a1, g, a2, S, T, v, a3, U, w, a4, a5, j, x, a6, V int32
	var W, X, a7, b, Y, Z, a8, a9, ba, c, d, k, aa, ab, bb, l int32
	var ac, ad, ae, af, bc, ag, ah, bd, be, bf, y, ai, z, o, bg, aj int32
	var ak int32
	var al, bh, bi, am, an, ao, ap, aq, ar, A, as, bj, bk, at, B, bl int64
	var au, bm, av, bn, aw, ax, bo, p, n, q, C, e, ay int64
	_, _, _, _, _ = aP, aS, aZ, bf, bg
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < az {
		goto r
	}
	aA = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aB == aA {
		goto s
	}
	Fn4116(m, D, 16954067)
	a = m.M
	return 0
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aC == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aD == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E+8)))
	i = int32(uint32(aE) >> 31)
d:
	H = 0
	if i < H {
		ak = H
		goto f
	}
	if i == 0 {
		goto g
	}
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aF == 0 {
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if al == -1 {
		goto h
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(al-bh) != 0 {
		goto g
	}
h:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aH, 16925804)
	a = m.M
	return aG
s:
	Fn4116(m, D, 16801249)
	a = m.M
	return 0
f:
	return ak
g:
	I = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	bi = Fn4870(m, 0)
	a = m.M
	aJ = Fn4595(m, aI, bi, 0)
	a = m.M
	if aJ != 0 {
		goto i
	}
	aK = m.G0
	f = aK - 32
	m.G0 = f
	aL = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aM = Fn5115(m)
	a = m.M
	if aL != aM {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[77]))
	aP = Fn4103(m, aO, 16983070, f)
	a = m.M
	s = aN
j:
	m.G0 = f + 32
	if s != 0 {
		goto i
	}
	return 0
u:
	h = Fn2167(m, E, 20286236)
	a = m.M
	if h == 0 {
		return 0
	}
	r = Fn2163(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		i = r
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		i = r
		goto d
	}
	Fn2144(m, h)
	a = m.M
	i = r
	goto d
i:
	Q = l0 + 100
	aV = m.G0
	t = aV - 16
	m.G0 = t
	aW = *(*int32)(unsafe.Add(a, _consts[98]))
	if aW != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if aX != 0 {
		goto w
	}
	aY = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(aY)
w:
	u = 20244208
	aZ = Fn12477(m, u)
	a = m.M
	a0 = Fn12478(m, u, 20130272)
	a = m.M
	if a0 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = u
k:
	R = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = R
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	a1 = m.G0
	g = a1 - 16
	m.G0 = g
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a2 == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if am == -1 {
		goto c
	}
	an = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if an == am {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	ap = 0
	S = l0 + 64
	aq = *(*int64)(unsafe.Add(a, uint32(S)))
	if aq < ap {
		goto x
	}
	ar = aq - ao
y:
	A = ao - an + ar
	if A == 0 {
		goto l
	}
	as = 0
	bj = Fn7388(m, l0, as-A, 1)
	a = m.M
	if as <= bj {
		goto z
	}
	b = 0
a:
	m.G0 = g + 16
	if b == 0 {
		y = I
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if a8 == 0 {
		goto A
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bm != -1 {
		goto B
	}
	av = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a9 == 0 {
		p = av
		goto e
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if bn == -1 {
		p = av
		goto e
	}
B:
	aw = 0
	ax = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if ax < aw {
		p = aw
		goto e
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	p = bo - ax
e:
	ba = m.G0
	c = ba - 32
	m.G0 = c
	n = -1
	d = Fn1669(m, p)
	a = m.M
	if d == 0 {
		e = n
		goto b
	}
	k = Fn1648(m, 1)
	a = m.M
	if k != 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		e = n
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		e = n
		goto b
	}
	Fn2144(m, d)
	a = m.M
	e = n
b:
	m.G0 = c + 32
	ay = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ay
	if e == ay {
		y = I
		goto m
	}
A:
	y = 20198636
m:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai
	z = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bg = base.B2i32(o == 1)
	if o == 1 {
		goto D
	}
	aj = o
E:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aj)
	if o == 1 {
		goto F
	}
	Fn4611(m, z)
	a = m.M
F:
	ak = y
	goto f
v:
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	aR = Fn4735(m, aQ)
	a = m.M
	J = Fn4272(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aR == 0 {
		L = 1
		aS = Fn5125(m, K, L)
		a = m.M
		Fn4273(m, J)
		a = m.M
		s = L
		goto j
	}
	aT = Fn5123(m, K, 1000000, 0)
	a = m.M
	Fn4273(m, J)
	a = m.M
	N = 1
	if aT == N {
		s = N
		goto j
	}
	O = Fn2154(m, l0)
	a = m.M
	if O == 0 {
		P = 16998440
		goto G
	}
	aU = Fn3115(m, O)
	a = m.M
	P = aU
G:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	Fn4738(m, 16782082, 16846685, f+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	b = 20198636
	goto a
l:
	v = l0 + 80
H:
	at = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	B = *(*int64)(unsafe.Add(a, uint32(v)))
	if at <= B {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	U = Fn7389(m, l0, a3+base.I32_wrap_i64(B), base.I32_wrap_i64(at-B))
	a = m.M
	switch U + 2 {
	case 0:
		goto I
	case 1:
		b = 0
		goto a
	default:
	}
	bl = *(*int64)(unsafe.Add(a, uint32(v)))
	au = bl + base.I64_extend_i32_u(U)
	*(*int64)(unsafe.Add(a, uint32(S))) = au
	*(*int64)(unsafe.Add(a, uint32(v))) = au
	X = 0
	a7 = Fn6923(m)
	a = m.M
	if X <= a7 {
		goto H
	}
	b = X
	goto a
x:
	ar = ap
	goto y
z:
	T = l0 + 64
	bk = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(T))) = bk - A
	goto l
I:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16904159
	w = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	a4 = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	a5 = *(*int32)(unsafe.Add(a, _consts[101]))
	j = Fn867(m, a5, 16876901, g)
	a = m.M
	if j == w {
		b = w
		goto a
	}
	x = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4111(m, a6, j)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		b = x
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		b = x
		goto a
	}
	Fn2144(m, j)
	a = m.M
	b = x
	goto a
C:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	l = Fn874(m, bb, 20298564, c+16)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto p
	}
	Fn2144(m, k)
	a = m.M
p:
	if l == 0 {
		e = n
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	q = Fn7260(m, l, bc)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto q
	}
	Fn2144(m, l)
	a = m.M
q:
	C = -1
	if C < q {
		goto J
	}
	bd = Fn4117(m)
	a = m.M
	if bd != 0 {
		e = C
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	be = *(*int32)(unsafe.Add(a, _consts[97]))
	bf = Fn4103(m, be, 16945270, c)
	a = m.M
	e = C
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = q
	e = q
	goto b
D:
	aj = ai
	goto E
}
func Fn7463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, c, B, k, C, l, e, n, o, p, q, r, h, f, s int32
	var t, i, D, E, F, G, u, H, I, v, j, J, w, x, g, y int32
	var z, d int32
	A = m.G0
	b = A - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c != 0 {
		goto f
	}
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B < C {
		goto g
	}
	Fn4116(m, k, 16801249)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = Fn873(m, 20297448, b+12, -2147483647, 0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	if e != 0 {
		goto i
	}
	d = -1
	goto a
g:
	Fn4116(m, k, 16954031)
	a = m.M
	d = -1
	goto a
i:
	p = Fn2163(m, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	switch p + 1 {
	case 0:
		d = p
		goto a
	default:
	case 2:
		goto j
	}
b:
	d = 0
	goto a
j:
	h = l0 + 32
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	i = Fn3794(m, l1, l2, 16871696)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i == 0 {
		d = -1
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+50))))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+51))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if G != 0 {
		goto k
	}
	u = 20150632
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	H = 0
	I = m.G0
	v = 16
	j = I - v
	m.G0 = j
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	w = Fn875(m, J, H, F, b)
	a = m.M
	m.G0 = j + v
	if w == 0 {
		d = -1
		goto a
	}
	x = l0 + 32
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
k:
	u = 20150616
	goto l
}
func Fn7593(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, N, O, P, b, n, o, p, q, r, s, l, t, h, u int32
	var i, v, w, x, y, e, z, f, A, Q, B, C, D, E, F, j int32
	var G, H, k, I, J, K, L, d int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if N != l0 {
		d = g
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b = Fn572(m, P)
	a = m.M
	if b == 0 {
		d = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if n != 20198636 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		l = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	l = b
d:
	t = c + 24
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	u = c + 20
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	if i == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	if h == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
h:
	f = *(*int32)(unsafe.Add(a, uint32(c+20)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
i:
	Q = Fn2162(m, e, f, 2)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	if Q < 1 {
		d = g
		goto a
	}
	F = c + 24
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = c + 20
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if k == G {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		d = j
		goto a
	}
	K = j
	L = k
j:
	Fn2144(m, L)
	a = m.M
	d = K
a:
	return d
g:
	p = Fn862(m, n, b)
	a = m.M
	if p != 0 {
		l = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		d = g
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = 0
	if r != 0 {
		d = s
		goto a
	}
	K = s
	L = b
	goto j
}
func Fn7661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aZ, b, a0, k, y, h, S, l, z, i, T, U, c, a1, a2, a3 int32
	var n, a4, V, W, X, Y, a5, A, B, Z, a6, o, aa, ab, a7, ac int32
	var p, ad, ae, af, a8, ag, a9, ah, C, D, ba, d, bb, bc, bd, q int32
	var be, ai, aj, ak, al, bf, E, F, am, bg, r, an, ao, bh, ap, s int32
	var aq, ar, as, bi, at, bj, au, f, g, bk, t, bl, av, aw, bm, bn int32
	var bo, bp, ax, G, bq, br, e, ay, az, bs, aA, aB, u, aC, aD, bt int32
	var bu, H, bv, v, aE, I, aF, J, aG, aH, bw, w, aI, bx, K, by int32
	var L, bz, bA, bB, bC, N, O, bD, aJ, bE, aK, bF, aL, aM, bG, x int32
	var aN, aO, aP, aQ, aR, bH, P, aS, aT, Q, aU, aV, aW, aX, R, aY int32
	var j int32
	_, _ = bp, bs
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	if l4 == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	y = l3 + a0 + -1
g:
	h = 0
	S = Fn4244(m, l2, l3, h, l4, 20494028, 1, 3, h, h, b)
	a = m.M
	if S == h {
		j = h
		goto a
	}
	l = S
	z = y
r:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	T = 2147483647
	if z != 0 {
		goto s
	}
	f = 0
	g = T
b:
	bk = m.G0
	t = bk - 16
	m.G0 = t
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bl&2 != 0 {
		goto t
	}
	aw = 16917258
u:
	bm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	bp = Fn4103(m, bo, aw, t)
	a = m.M
	ax = bn
v:
	m.G0 = t + 16
	G = 12
	bq = *(*int32)(unsafe.Add(a, uint32(ax+G)))
	br = m.G0
	e = br - 16
	m.G0 = e
	base.MemoryFill(m, b+G, int32(0), int32(132))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if ay&1879048192 != 0 {
		goto w
	}
	az = Fn2362(m, ay<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = az
	if az != 0 {
		goto x
	}
w:
	bs = Fn4137(m)
	a = m.M
c:
	aH = b + 112
	bw = *(*int32)(unsafe.Add(a, uint32(aH)))
	Fn2365(m, bw)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = w
	aI = b + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bx == w {
		K = w
		goto h
	}
	Fn515(m, aI)
	a = m.M
	K = w
h:
	m.G0 = e + 16
	if K == 0 {
		j = 0
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	L = l0 + 44
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	switch bz + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	bC = Fn7665(m, b+12, L, 1)
	a = m.M
	N = bC
i:
	O = 0
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if aJ == O {
		aK = O
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bE
A:
	if aK != 0 {
		aL = O
		goto B
	}
	bF = Fn7666(m, bq, l0, b+12, N)
	a = m.M
	aL = bF
B:
	aM = b + 32
	bG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bG == 0 {
		goto C
	}
	Fn515(m, aM)
	a = m.M
C:
	x = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if x == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
d:
	aP = b + 116
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto D
	}
	Fn2365(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
D:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	aR = b + 112
	bH = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn2365(m, bH)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	aS = b + 132
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	if aT == P {
		goto E
	}
	Q = aT
F:
	aU = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	Fn2365(m, Q)
	a = m.M
	if aU != 0 {
		Q = aU
		goto F
	}
E:
	aV = b + 136
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX
	if aW == aX {
		goto G
	}
	R = aW
H:
	aY = *(*int32)(unsafe.Add(a, uint32(R+20)))
	Fn2365(m, R)
	a = m.M
	if aY != 0 {
		R = aY
		goto H
	}
G:
	j = aL
a:
	m.G0 = b + 144
	return j
q:
	k = l3 + -1
	if l2 == 0 {
		y = k
		goto g
	}
	if uint32(k) < 3 {
		l = l2
		z = k
		goto r
	}
	y = k
	goto g
s:
	U = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if U != 0 {
		goto I
	}
	D = 0
J:
	ba = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = Fn507(m, ba)
	a = m.M
	if d == 0 {
		goto K
	}
	if d != 0 {
		goto L
	}
	Fn4147(m, 16960771, 714)
	a = m.M
j:
	ap = -1
M:
	s = ap
k:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	if s != -1 {
		f = D
		g = s
		goto b
	}
K:
	as = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if at == as {
		au = as
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bj
N:
	if au == 0 {
		goto O
	}
	j = 0
	goto a
I:
	c = Fn507(m, U)
	a = m.M
	if c == 0 {
		goto P
	}
	if c != 0 {
		goto Q
	}
	Fn4147(m, 16960771, 714)
	a = m.M
m:
	ac = -1
R:
	p = ac
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	if p != -1 {
		C = p
		goto p
	}
P:
	af = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ag == af {
		ah = af
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = a9
S:
	if ah == 0 {
		goto T
	}
	j = 0
	goto a
p:
	if z == 1 {
		f = C
		g = T
		goto b
	}
	D = C
	goto J
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&1 == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, a3, 16951298)
		a = m.M
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(n)) {
		a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
		p = a4 * (1 - n&3)
		goto n
	}
	V = 3
	W = int32(uint32(n) >> (uint(V) % 32))
	X = n & V
	Y = W<<2 + c
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	A = a5
	B = Y + 4
	Z = W + -1
U:
	if 3 < uint32(A) {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	o = a6 | A<<30
	aa = Z + -1
	if 0 < aa {
		A = o
		B = B + -4
		Z = aa
		goto U
	}
	if o < 0 {
		goto V
	}
	p = o * (1 - X)
	goto n
e:
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, a7, 16803312)
	a = m.M
	goto m
V:
	if uint32(X) < 2 {
		goto e
	}
	ab = -2147483648
	if o == ab {
		ac = ab
		goto R
	}
	goto e
T:
	C = -1
	goto p
L:
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bd, 16951298)
		a = m.M
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(q)) {
		be = *(*int32)(unsafe.Add(a, uint32(d+12)))
		s = be * (1 - q&3)
		goto k
	}
	ai = 3
	aj = int32(uint32(q) >> (uint(ai) % 32))
	ak = q & ai
	al = aj<<2 + d
	bf = *(*int32)(unsafe.Add(a, uint32(al+8)))
	E = bf
	F = al + 4
	am = aj + -1
W:
	if 3 < uint32(E) {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	r = bg | E<<30
	an = am + -1
	if 0 < an {
		E = r
		F = F + -4
		am = an
		goto W
	}
	if r < 0 {
		goto X
	}
	s = r * (1 - ak)
	goto k
f:
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bh, 16803312)
	a = m.M
	goto j
X:
	if uint32(ak) < 2 {
		goto f
	}
	ao = -2147483648
	if r == ao {
		ap = ao
		goto M
	}
	goto f
O:
	f = D
	g = -1
	goto b
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if av != 0 {
		ax = av
		goto v
	}
	aw = 16923433
	goto u
x:
	aA = b + 32
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	u = Fn7645(m, i, e+12, e+8, e+4, aA)
	a = m.M
	if u == aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 0 {
		goto Y
	}
	if aC == 0 {
		bt = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bt, 16800646)
		a = m.M
		goto c
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aD
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = H
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	bv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(bv)>>7) & 1
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g < v {
		goto aa
	}
	aE = v
ab:
	if g < 0 {
		goto ac
	}
	I = aE
ad:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = u + H*I
	if f < v {
		goto ae
	}
	aF = v
af:
	if f < 0 {
		goto ag
	}
	J = aF
ah:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u + H*J
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = I
	*(*int32)(unsafe.Add(a, uint32(b+76))) = J
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	K = i
	goto h
Y:
	if aC < 1 {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bu, 16800697)
	a = m.M
	goto c
aa:
	aE = g
	goto ab
ac:
	I = 0
	goto ad
ae:
	aF = f
	goto af
ag:
	J = 0
	goto ah
z:
	bB = Fn7664(m, b+12, L, 1)
	a = m.M
	N = bB
	goto i
y:
	bA = Fn7663(m, b+12, L, 1)
	a = m.M
	N = bA
	goto i
}
func Fn7679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aW, A, aX, n, B, k, P, o, C, l, Q, R, c, aY, aZ, a0 int32
	var p, a1, S, T, U, V, a2, D, E, W, a3, q, X, Y, a4, Z int32
	var r, aa, ab, ac, a5, ad, a6, ae, F, G, a7, d, a8, a9, ba, s int32
	var bb, af, ag, ah, ai, bc, H, I, aj, bd, t, ak, al, be, am, u int32
	var an, ao, ap, bf, aq, bg, ar, h, i, bh, v, bi, as, at, bj, bk int32
	var bl, bm, au, bn, e, av, J, aw, ax, bo, bp, ay, az, b, aA, bq int32
	var j, aB, br, f, aC, aD, bs, aE, aF, w, aG, aH, bt, bu, K, bv int32
	var x, aI, L, aJ, N, aK, aL, bw, y, aM, bx, O, aN, aO, aP, z int32
	var by, aQ, aR, aS, aT, aU, bz, aV, bA, g int32
	_, _ = bm, bs
	aW = m.G0
	A = aW - 16
	m.G0 = A
	if l4 == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	B = l3 + aX + -1
f:
	k = 0
	P = Fn4244(m, l2, l3, k, l4, 20494664, 1, 3, k, k, A+4)
	a = m.M
	if P == k {
		g = k
		goto a
	}
	o = P
	C = B
q:
	l = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = 2147483647
	if C != 0 {
		goto r
	}
	h = 0
	i = Q
b:
	bh = m.G0
	v = bh - 16
	m.G0 = v
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bi&2 != 0 {
		goto s
	}
	at = 16917258
t:
	bj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = Fn4103(m, bl, at, v)
	a = m.M
	au = bk
u:
	m.G0 = v + 16
	bn = *(*int32)(unsafe.Add(a, uint32(au+12)))
	e = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	av = 0
	J = *(*int32)(unsafe.Add(a, uint32(e+84)))
	aw = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if J&4 == av {
		az = aw
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+444)))
	bo = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	ay = bo + bp
	az = aw + ay<<2 + (ay+3)&-4 + 4
v:
	b = Fn4221(m, az, (int32(uint32(J)>>14)&1+base.B2i32(J&24 != av))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
w:
	Fn2197(m, b)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if bq&4 == 0 {
		goto g
	}
	Fn1893(m, b, e)
	a = m.M
g:
	if b == 0 {
		g = 0
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b+144))) = j
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	aB = 12
	br = m.G0
	f = br - 16
	m.G0 = f
	base.MemoryFill(m, b+aB, j, int32(132))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+aB)))
	if aC&1879048192 != 0 {
		goto x
	}
	aD = Fn2362(m, aC<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aD
	if aD != 0 {
		goto y
	}
x:
	bs = Fn4137(m)
	a = m.M
c:
	aL = b + 112
	bw = *(*int32)(unsafe.Add(a, uint32(aL)))
	Fn2365(m, bw)
	a = m.M
	y = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = y
	aM = b + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bx == y {
		O = y
		goto h
	}
	Fn515(m, aM)
	a = m.M
	O = y
h:
	m.G0 = f + 16
	if O != 0 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aN {
		g = j
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		g = j
		goto a
	}
	Fn2144(m, b)
	a = m.M
	g = j
a:
	m.G0 = A + 16
	return g
p:
	n = l3 + -1
	if l2 == 0 {
		B = n
		goto f
	}
	if uint32(n) < 3 {
		o = l2
		C = n
		goto q
	}
	B = n
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if R != 0 {
		goto A
	}
	G = 0
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	d = Fn507(m, a7)
	a = m.M
	if d == 0 {
		goto C
	}
	if d != 0 {
		goto D
	}
	Fn4147(m, 16960771, 714)
	a = m.M
i:
	am = -1
E:
	u = am
j:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	if u != -1 {
		h = G
		i = u
		goto b
	}
C:
	ap = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(bf+88)))
	if aq == ap {
		ar = ap
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ar = bg
F:
	if ar == 0 {
		goto G
	}
	g = 0
	goto a
A:
	c = Fn507(m, R)
	a = m.M
	if c == 0 {
		goto H
	}
	if c != 0 {
		goto I
	}
	Fn4147(m, 16960771, 714)
	a = m.M
l:
	Z = -1
J:
	r = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	if r != -1 {
		F = r
		goto o
	}
H:
	ac = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if ad == ac {
		ae = ac
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = a6
K:
	if ae == 0 {
		goto L
	}
	g = 0
	goto a
o:
	if C == 1 {
		h = F
		i = Q
		goto b
	}
	G = F
	goto B
I:
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&1 == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, a0, 16951298)
		a = m.M
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(p)) {
		a1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
		r = a1 * (1 - p&3)
		goto m
	}
	S = 3
	T = int32(uint32(p) >> (uint(S) % 32))
	U = p & S
	V = T<<2 + c
	a2 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	D = a2
	E = V + 4
	W = T + -1
M:
	if 3 < uint32(D) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	q = a3 | D<<30
	X = W + -1
	if 0 < X {
		D = q
		E = E + -4
		W = X
		goto M
	}
	if q < 0 {
		goto N
	}
	r = q * (1 - U)
	goto m
d:
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, a4, 16803312)
	a = m.M
	goto l
N:
	if uint32(U) < 2 {
		goto d
	}
	Y = -2147483648
	if q == Y {
		Z = Y
		goto J
	}
	goto d
L:
	F = -1
	goto o
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if a9&1 == 0 {
		ba = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ba, 16951298)
		a = m.M
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(s)) {
		bb = *(*int32)(unsafe.Add(a, uint32(d+12)))
		u = bb * (1 - s&3)
		goto j
	}
	af = 3
	ag = int32(uint32(s) >> (uint(af) % 32))
	ah = s & af
	ai = ag<<2 + d
	bc = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	H = bc
	I = ai + 4
	aj = ag + -1
O:
	if 3 < uint32(H) {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	t = bd | H<<30
	ak = aj + -1
	if 0 < ak {
		H = t
		I = I + -4
		aj = ak
		goto O
	}
	if t < 0 {
		goto P
	}
	u = t * (1 - ah)
	goto j
e:
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, be, 16803312)
	a = m.M
	goto i
P:
	if uint32(ah) < 2 {
		goto e
	}
	al = -2147483648
	if t == al {
		am = al
		goto E
	}
	goto e
G:
	h = G
	i = -1
	goto b
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if as != 0 {
		au = as
		goto u
	}
	at = 16923433
	goto t
z:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aP {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	z = b + -8
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if by == 0 {
		goto R
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aE = b + 32
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	w = Fn7645(m, l, f+12, f+8, f+4, aE)
	a = m.M
	if w == aF {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aH == 0 {
		goto S
	}
	if aG == 0 {
		bt = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bt, 16800646)
		a = m.M
		goto c
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aH
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = K
	*(*int32)(unsafe.Add(a, uint32(b+16))) = w
	bv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(bv)>>7) & 1
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if i < x {
		goto U
	}
	aI = x
V:
	if i < 0 {
		goto W
	}
	L = aI
X:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = w + K*L
	if h < x {
		goto Y
	}
	aJ = x
Z:
	if h < 0 {
		goto aa
	}
	N = aJ
ab:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w + K*N
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aK + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = L
	*(*int32)(unsafe.Add(a, uint32(b+76))) = N
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	O = l
	goto h
S:
	if aG < 1 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bu, 16800697)
	a = m.M
	goto c
U:
	aI = i
	goto V
W:
	L = 0
	goto X
Y:
	aJ = h
	goto Z
aa:
	N = 0
	goto ab
ad:
	g = b
	goto a
R:
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+3836)))
	aS = aR + 4
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = z
	aU = b + -4
	bz = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT | bz&3
	aV = aQ + 3824
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	*(*int32)(unsafe.Add(a, uint32(aS))) = z
	goto ad
}
func Fn7730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ac, b, f, x, ad, g, y, ae, af, ag, ah, ai, aj, z, A int32
	var ak, al, B, am, an, h, C, D, ao, ap, aq, ar, o, as, at, E int32
	var au, F, p, av, aw, q, ax, G, H, r, I, J, ay, d, K, L int32
	var az, aA, aB, aC, aD, aE, s, N, aF, i, O, P, aG, j, aH, Q int32
	var R, aI, t, S, aJ, u, T, U, V, aK, k, aL, W, X, v, l int32
	var Y, Z, n, w, aa, ab, c int32
	_, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL
	e = 0
	ac = m.G0
	b = ac - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	x = 16
	ad = m.G0
	g = ad - x
	m.G0 = g
	if l1 == e {
		goto b
	}
	y = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&y == 0 {
		goto b
	}
	if l2 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+84)))
	if ah&536870912 == 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + x
	ai = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = Fn4235(m, l1+16, ai, l2, 0, 16955593, 20496112, g+12)
	a = m.M
	z = aj
i:
	m.G0 = g + 16
	if z == 0 {
		c = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A != 0 {
		goto j
	}
	B = 0
k:
	if B != 0 {
		goto l
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, an, 16927849)
	a = m.M
	c = am
a:
	m.G0 = b + 48
	return c
b:
	Fn4147(m, 16961155, 1435)
	a = m.M
	z = 0
	goto i
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h != 0 {
		goto m
	}
	C = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	o = C
e:
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	E = 0
	au = m.G0
	F = 16
	p = au - F
	m.G0 = p
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	aw = Fn5018(m, av, 16955620, 16984614, b)
	a = m.M
	m.G0 = p + F
	if aw < 0 {
		c = E
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q != 20198636 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+20)))
	G = Fn7731(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	if G != 0 {
		goto c
	}
	c = E
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(A+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+64)))
	B = base.B2i32(al != 0)
	goto k
m:
	D = 20198636
	if h == D {
		o = D
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if ao == ap {
		o = h
		goto e
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ar, 16926062)
	a = m.M
	c = aq
	goto a
c:
	r = 20309452
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	az = Fn4824(m, L, 1024)
	a = m.M
	if az != 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4116(m, aA, 16810264)
	a = m.M
	l = -1
d:
	Y = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, _consts[102])) = Z
	if Z != 0 {
		goto f
	}
	Fn2144(m, r)
	a = m.M
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l <= -1 {
		goto p
	}
	c = n
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
	goto c
o:
	aB = *(*int32)(unsafe.Add(a, uint32(L+3724)))
	if aB != 0 {
		aC = *(*int32)(unsafe.Add(a, _consts[103]))
		Fn4116(m, aC, 16876649)
		a = m.M
		l = -1
		goto d
	}
	if K != 0 {
		aD = Fn7728(m, d, I, r, J, K)
		a = m.M
		l = aD
		goto d
	}
	aE = 920
	s = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if s != 0 {
		goto q
	}
	N = 1
r:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(N)
	if s == 0 {
		goto s
	}
	aF = Fn4595(m, 20243960, -1, 0)
	a = m.M
s:
	i = d + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = f + 24
	O = f + 28
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = P
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	aG = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	aH = base.B2i32(j == 1)
	if j == 1 {
		goto t
	}
	Q = j
u:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(Q)
	if j == 1 {
		goto v
	}
	Fn4611(m, 20243960)
	a = m.M
v:
	R = Fn7728(m, d, I, r, J, 0)
	a = m.M
	if -1 < R {
		v = R
		goto g
	}
	aI = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if t != 0 {
		goto w
	}
	S = 1
x:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(S)
	if t == 0 {
		goto y
	}
	aJ = Fn4595(m, 20243960, -1, 0)
	a = m.M
y:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 0 {
		goto z
	}
	T = d + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	*(*int32)(unsafe.Add(a, uint32(u+4))) = U
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = V
	*(*int32)(unsafe.Add(a, uint32(T))) = V
z:
	aK = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	aL = base.B2i32(k == 1)
	if k == 1 {
		goto A
	}
	W = k
B:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(W)
	X = -1
	if k == 1 {
		v = X
		goto g
	}
	Fn4611(m, 20243960)
	a = m.M
	v = X
g:
	l = v
	goto d
q:
	N = s
	goto r
t:
	Q = 0
	goto u
w:
	S = t
	goto x
A:
	W = 0
	goto B
p:
	w = 0
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		c = w
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		c = w
		goto a
	}
	Fn2144(m, n)
	a = m.M
	c = w
	goto a
}
func Fn8035(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, aG, E, F, e, aH, G, H, f, aI, I, J, g, aJ, K int32
	var L, h, aK, N, O, i, aL, P, Q, j, aM, R, S, k, aN, T int32
	var U, l, aO, V, W, n, aP, X, Y, o, aQ, Z, aa, p, aR, ab int32
	var ac, ad, q, aS, ae, af, r, aT, ag, ah, s, aU, ai, aj, t, aV int32
	var ak, al, u, aW, am, an, v, aX, ao, ap, w, aY, aq, ar, x, aZ int32
	var as, at, y, a0, au, av, z, a1, aw, ax, A, a2, ay, az, B, a3 int32
	var aA, aB, C, a4, aC, aD, D, a5, aE, aF, b int32
	c = -1
	d = Fn1648(m, 16)
	a = m.M
	aG = Fn4654(m, l0, 16990333, d)
	a = m.M
	if d == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = F
			if F != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	if aG < 0 {
		b = c
	} else {
		e = Fn1648(m, 1)
		a = m.M
		aH = Fn4654(m, l0, 16987074, e)
		a = m.M
		if e == 0 {
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < G {
			} else {
				H = G + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = H
				if H != 0 {
				} else {
					Fn2144(m, e)
					a = m.M
				}
			}
		}
		if aH < 0 {
			b = c
		} else {
			f = Fn1648(m, 8)
			a = m.M
			aI = Fn4654(m, l0, 16987061, f)
			a = m.M
			if f == 0 {
			} else {
				I = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < I {
				} else {
					J = I + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = J
					if J != 0 {
					} else {
						Fn2144(m, f)
						a = m.M
					}
				}
			}
			if aI < 0 {
				b = c
			} else {
				g = Fn1648(m, 2)
				a = m.M
				aJ = Fn4654(m, l0, 16987040, g)
				a = m.M
				if g == 0 {
				} else {
					K = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < K {
					} else {
						L = K + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = L
						if L != 0 {
						} else {
							Fn2144(m, g)
							a = m.M
						}
					}
				}
				if aJ < 0 {
					b = c
				} else {
					h = Fn1648(m, 4)
					a = m.M
					aK = Fn4654(m, l0, 16986093, h)
					a = m.M
					if h == 0 {
					} else {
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
					if aK < 0 {
						b = c
					} else {
						i = Fn1648(m, 1024)
						a = m.M
						aL = Fn4654(m, l0, 16986103, i)
						a = m.M
						if i == 0 {
						} else {
							P = *(*int32)(unsafe.Add(a, uint32(i)))
							if 1073741823 < P {
							} else {
								Q = P + -1
								*(*int32)(unsafe.Add(a, uint32(i))) = Q
								if Q != 0 {
								} else {
									Fn2144(m, i)
									a = m.M
								}
							}
						}
						if aL < 0 {
							b = c
						} else {
							j = Fn1648(m, 64)
							a = m.M
							aM = Fn4654(m, l0, 16977833, j)
							a = m.M
							if j == 0 {
							} else {
								R = *(*int32)(unsafe.Add(a, uint32(j)))
								if 1073741823 < R {
								} else {
									S = R + -1
									*(*int32)(unsafe.Add(a, uint32(j))) = S
									if S != 0 {
									} else {
										Fn2144(m, j)
										a = m.M
									}
								}
							}
							if aM < 0 {
								b = c
							} else {
								k = Fn1648(m, 128)
								a = m.M
								aN = Fn4654(m, l0, 16971464, k)
								a = m.M
								if k == 0 {
								} else {
									T = *(*int32)(unsafe.Add(a, uint32(k)))
									if 1073741823 < T {
									} else {
										U = T + -1
										*(*int32)(unsafe.Add(a, uint32(k))) = U
										if U != 0 {
										} else {
											Fn2144(m, k)
											a = m.M
										}
									}
								}
								if aN < 0 {
									b = c
								} else {
									l = Fn1648(m, 134)
									a = m.M
									aO = Fn4654(m, l0, 16991791, l)
									a = m.M
									if l == 0 {
									} else {
										V = *(*int32)(unsafe.Add(a, uint32(l)))
										if 1073741823 < V {
										} else {
											W = V + -1
											*(*int32)(unsafe.Add(a, uint32(l))) = W
											if W != 0 {
											} else {
												Fn2144(m, l)
												a = m.M
											}
										}
									}
									if aO < 0 {
										b = c
									} else {
										n = Fn1648(m, 256)
										a = m.M
										aP = Fn4654(m, l0, 16971567, n)
										a = m.M
										if n == 0 {
										} else {
											X = *(*int32)(unsafe.Add(a, uint32(n)))
											if 1073741823 < X {
											} else {
												Y = X + -1
												*(*int32)(unsafe.Add(a, uint32(n))) = Y
												if Y != 0 {
												} else {
													Fn2144(m, n)
													a = m.M
												}
											}
										}
										if aP < 0 {
											b = c
										} else {
											o = Fn1648(m, 512)
											a = m.M
											aQ = Fn4654(m, l0, 16979427, o)
											a = m.M
											if o == 0 {
											} else {
												Z = *(*int32)(unsafe.Add(a, uint32(o)))
												if 1073741823 < Z {
												} else {
													aa = Z + -1
													*(*int32)(unsafe.Add(a, uint32(o))) = aa
													if aa != 0 {
													} else {
														Fn2144(m, o)
														a = m.M
													}
												}
											}
											if aQ < 0 {
												b = c
											} else {
												p = Fn1648(m, 2048)
												a = m.M
												aR = Fn4654(m, l0, 16986603, p)
												a = m.M
												if p == 0 {
												} else {
													ab = *(*int32)(unsafe.Add(a, uint32(p)))
													if 1073741823 < ab {
													} else {
														ac = ab + -1
														*(*int32)(unsafe.Add(a, uint32(p))) = ac
														if ac != 0 {
														} else {
															Fn2144(m, p)
															a = m.M
														}
													}
												}
												if aR < 0 {
													b = c
												} else {
													ad = 0
													q = Fn1648(m, ad)
													a = m.M
													aS = Fn4654(m, l0, 16985208, q)
													a = m.M
													if q == ad {
													} else {
														ae = *(*int32)(unsafe.Add(a, uint32(q)))
														if 1073741823 < ae {
														} else {
															af = ae + -1
															*(*int32)(unsafe.Add(a, uint32(q))) = af
															if af != 0 {
															} else {
																Fn2144(m, q)
																a = m.M
															}
														}
													}
													if aS < 0 {
														b = c
													} else {
														r = Fn1648(m, 1)
														a = m.M
														aT = Fn4654(m, l0, 16977822, r)
														a = m.M
														if r == 0 {
														} else {
															ag = *(*int32)(unsafe.Add(a, uint32(r)))
															if 1073741823 < ag {
															} else {
																ah = ag + -1
																*(*int32)(unsafe.Add(a, uint32(r))) = ah
																if ah != 0 {
																} else {
																	Fn2144(m, r)
																	a = m.M
																}
															}
														}
														if aT < 0 {
															b = c
														} else {
															s = Fn1648(m, 2)
															a = m.M
															aU = Fn4654(m, l0, 16990902, s)
															a = m.M
															if s == 0 {
															} else {
																ai = *(*int32)(unsafe.Add(a, uint32(s)))
																if 1073741823 < ai {
																} else {
																	aj = ai + -1
																	*(*int32)(unsafe.Add(a, uint32(s))) = aj
																	if aj != 0 {
																	} else {
																		Fn2144(m, s)
																		a = m.M
																	}
																}
															}
															if aU < 0 {
																b = c
															} else {
																t = Fn1648(m, 3)
																a = m.M
																aV = Fn4654(m, l0, 16985298, t)
																a = m.M
																if t == 0 {
																} else {
																	ak = *(*int32)(unsafe.Add(a, uint32(t)))
																	if 1073741823 < ak {
																	} else {
																		al = ak + -1
																		*(*int32)(unsafe.Add(a, uint32(t))) = al
																		if al != 0 {
																		} else {
																			Fn2144(m, t)
																			a = m.M
																		}
																	}
																}
																if aV < 0 {
																	b = c
																} else {
																	u = Fn1648(m, 4)
																	a = m.M
																	aW = Fn4654(m, l0, 16978662, u)
																	a = m.M
																	if u == 0 {
																	} else {
																		am = *(*int32)(unsafe.Add(a, uint32(u)))
																		if 1073741823 < am {
																		} else {
																			an = am + -1
																			*(*int32)(unsafe.Add(a, uint32(u))) = an
																			if an != 0 {
																			} else {
																				Fn2144(m, u)
																				a = m.M
																			}
																		}
																	}
																	if aW < 0 {
																		b = c
																	} else {
																		v = Fn1648(m, 5)
																		a = m.M
																		aX = Fn4654(m, l0, 16977890, v)
																		a = m.M
																		if v == 0 {
																		} else {
																			ao = *(*int32)(unsafe.Add(a, uint32(v)))
																			if 1073741823 < ao {
																			} else {
																				ap = ao + -1
																				*(*int32)(unsafe.Add(a, uint32(v))) = ap
																				if ap != 0 {
																				} else {
																					Fn2144(m, v)
																					a = m.M
																				}
																			}
																		}
																		if aX < 0 {
																			b = c
																		} else {
																			w = Fn1648(m, 6)
																			a = m.M
																			aY = Fn4654(m, l0, 16991201, w)
																			a = m.M
																			if w == 0 {
																			} else {
																				aq = *(*int32)(unsafe.Add(a, uint32(w)))
																				if 1073741823 < aq {
																				} else {
																					ar = aq + -1
																					*(*int32)(unsafe.Add(a, uint32(w))) = ar
																					if ar != 0 {
																					} else {
																						Fn2144(m, w)
																						a = m.M
																					}
																				}
																			}
																			if aY < 0 {
																				b = c
																			} else {
																				x = Fn1648(m, 1)
																				a = m.M
																				aZ = Fn4654(m, l0, 16987068, x)
																				a = m.M
																				if x == 0 {
																				} else {
																					as = *(*int32)(unsafe.Add(a, uint32(x)))
																					if 1073741823 < as {
																					} else {
																						at = as + -1
																						*(*int32)(unsafe.Add(a, uint32(x))) = at
																						if at != 0 {
																						} else {
																							Fn2144(m, x)
																							a = m.M
																						}
																					}
																				}
																				if aZ < 0 {
																					b = c
																				} else {
																					y = Fn1648(m, 2)
																					a = m.M
																					a0 = Fn4654(m, l0, 16971953, y)
																					a = m.M
																					if y == 0 {
																					} else {
																						au = *(*int32)(unsafe.Add(a, uint32(y)))
																						if 1073741823 < au {
																						} else {
																							av = au + -1
																							*(*int32)(unsafe.Add(a, uint32(y))) = av
																							if av != 0 {
																							} else {
																								Fn2144(m, y)
																								a = m.M
																							}
																						}
																					}
																					if a0 < 0 {
																						b = c
																					} else {
																						z = Fn1648(m, 3)
																						a = m.M
																						a1 = Fn4654(m, l0, 16971969, z)
																						a = m.M
																						if z == 0 {
																						} else {
																							aw = *(*int32)(unsafe.Add(a, uint32(z)))
																							if 1073741823 < aw {
																							} else {
																								ax = aw + -1
																								*(*int32)(unsafe.Add(a, uint32(z))) = ax
																								if ax != 0 {
																								} else {
																									Fn2144(m, z)
																									a = m.M
																								}
																							}
																						}
																						if a1 < 0 {
																							b = c
																						} else {
																							A = Fn1648(m, 4)
																							a = m.M
																							a2 = Fn4654(m, l0, 16991339, A)
																							a = m.M
																							if A == 0 {
																							} else {
																								ay = *(*int32)(unsafe.Add(a, uint32(A)))
																								if 1073741823 < ay {
																								} else {
																									az = ay + -1
																									*(*int32)(unsafe.Add(a, uint32(A))) = az
																									if az != 0 {
																									} else {
																										Fn2144(m, A)
																										a = m.M
																									}
																								}
																							}
																							if a2 < 0 {
																								b = c
																							} else {
																								B = Fn1648(m, 5)
																								a = m.M
																								a3 = Fn4654(m, l0, 16986612, B)
																								a = m.M
																								if B == 0 {
																								} else {
																									aA = *(*int32)(unsafe.Add(a, uint32(B)))
																									if 1073741823 < aA {
																									} else {
																										aB = aA + -1
																										*(*int32)(unsafe.Add(a, uint32(B))) = aB
																										if aB != 0 {
																										} else {
																											Fn2144(m, B)
																											a = m.M
																										}
																									}
																								}
																								if a3 < 0 {
																									b = c
																								} else {
																									C = Fn1648(m, 12)
																									a = m.M
																									a4 = Fn4654(m, l0, 16989124, C)
																									a = m.M
																									if C == 0 {
																									} else {
																										aC = *(*int32)(unsafe.Add(a, uint32(C)))
																										if 1073741823 < aC {
																										} else {
																											aD = aC + -1
																											*(*int32)(unsafe.Add(a, uint32(C))) = aD
																											if aD != 0 {
																											} else {
																												Fn2144(m, C)
																												a = m.M
																											}
																										}
																									}
																									if a4 < 0 {
																										b = c
																									} else {
																										D = Fn1648(m, 15)
																										a = m.M
																										a5 = Fn4654(m, l0, 16987111, D)
																										a = m.M
																										if D == 0 {
																										} else {
																											aE = *(*int32)(unsafe.Add(a, uint32(D)))
																											if 1073741823 < aE {
																											} else {
																												aF = aE + -1
																												*(*int32)(unsafe.Add(a, uint32(D))) = aF
																												if aF != 0 {
																												} else {
																													Fn2144(m, D)
																													a = m.M
																												}
																											}
																										}
																										b = a5 >> 31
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
	return b
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, f, q, r, g, s, t, u, y, v, w, h, d, e, c int32
	var i, j, k, l, n, o, p int32
	x = m.G0
	b = x - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(b))) = -4942790177982912921
	f = l2 & 63
	q = int32(uint32(l2) >> 6)
	if q == 0 {
	} else {
		r = q
		g = l1
		for {
			Fn8134(m, g, b)
			a = m.M
			s = r + -1
			if s != 0 {
				r = s
				g = g + 64
				continue
			}
			break
			break
		}
	}
	t = 0
	base.MemoryFill(m, b+32, t, int32(128))
	if f == t {
	} else {
		base.MemoryCopy(m, b+32, l1+l2-f, f)
	}
	u = b + 32
	y = 128
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(y)
	if 55 < uint32(f) {
		v = 120
	} else {
		v = 56
	}
	w = int32(uint32(l2) >> 5)
	*(*int64)(unsafe.Add(a, uint32(u+v))) = base.I64_extend_i32_u(int32(uint32(l2)>>21)&255|l2<<27|w&65280|l2<<11&16711680)<<32 | base.I64_extend_i32_u(w&117440512)
	Fn8134(m, b+32, b)
	a = m.M
	if uint32(f) < 56 {
	} else {
		Fn8134(m, b+96, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = 16
	e = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = int32(uint32((h^base.I32_rotr(h, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(h, c)
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((i^base.I32_rotr(i, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(i, c)
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((j^base.I32_rotr(j, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(j, c)
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((k^base.I32_rotr(k, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(k, c)
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((l^base.I32_rotr(l, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(l, c)
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((n^base.I32_rotr(n, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(n, c)
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((o^base.I32_rotr(o, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(o, c)
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((p^base.I32_rotr(p, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(p, c)
	m.G0 = b + 160
	return
}
func Fn8200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, b, t, u, am, e, k, H, f, an, l, ao, ap, aq, v, I int32
	var w, J, ar, as, K, L, N, x, O, P, y, Q, n, R, at, g int32
	var o, S, h, au, p, av, aw, ax, z, T, A, U, ay, az, V, W int32
	var X, B, Y, Z, C, aa, q, ab, aA, i, r, ac, j, aB, s, aC int32
	var aD, aE, D, ad, E, ae, aF, aG, af int32
	var ag, ah, ai, F, c, aj, ak, G, d int64
	al = m.G0
	b = al - 64
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	if 63 < uint32(l2) {
		goto e
	}
	t = 64 - l2
f:
	if t == 0 {
		goto g
	}
	base.MemoryFill(m, b+l2, int32(0), t)
g:
	if l2 == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l3, l2)
h:
	u = 0
	ag = 64
	Fn8190(m, l0, l1, base.B2i32(l4 == u), u, ag, b)
	a = m.M
	am = m.G0
	e = am - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = base.I32_wrap_i64(ag)
	if k == u {
		goto b
	}
	H = k & 3
	if uint32(k) < 4 {
		I = 0
		goto i
	}
	f = 0
j:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(an+f))) = uint8(l)
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+f+1))) = uint8(l)
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+f+2))) = uint8(l)
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(aq+f+3))) = uint8(l)
	v = f + 4
	if k&-4 != v {
		f = v
		goto j
	}
	if H == 0 {
		goto b
	}
	I = v
i:
	w = I
	J = H
k:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+w))) = uint8(as)
	K = J + -1
	if K != 0 {
		w = w + 1
		J = K
		goto k
	}
b:
	if l4 == 0 {
		goto a
	}
	L = int32(uint32(l4) >> 6)
	N = l4 & 63
	x = 0
	O = base.B2i32(N == x) & base.B2i32(L != x)
	P = L - O
	if P == x {
		goto l
	}
	y = l5
	ah = 0
m:
	Q = 0
	ai = 64
	F = ah + ai
	Fn8190(m, l0, l1, Q, Q, F&4294967232+ai, y)
	a = m.M
	if base.I64_extend_i32_u(P)<<6 != F {
		y = y + 64
		ah = F
		goto m
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	if O != 0 {
		goto n
	}
	n = N
o:
	if n == 0 {
		goto p
	}
	base.MemoryCopy(m, b, l5+l4-n, n)
p:
	R = 0
	aj = 64
	Fn8190(m, l0, l1, 1, R, base.I64_extend_i32_u(l4)+aj, b)
	a = m.M
	at = m.G0
	g = at - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	o = base.I32_wrap_i64(aj)
	if o == R {
		goto a
	}
	S = o & 3
	if uint32(o) < 4 {
		T = 0
		goto q
	}
	h = 0
r:
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(au+h))) = uint8(p)
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(av+h+1))) = uint8(p)
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aw+h+2))) = uint8(p)
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(ax+h+3))) = uint8(p)
	z = h + 4
	if o&-4 != z {
		h = z
		goto r
	}
	if S == 0 {
		goto a
	}
	T = z
q:
	A = T
	U = S
s:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+A))) = uint8(az)
	V = U + -1
	if V != 0 {
		A = A + 1
		U = V
		goto s
	}
a:
	m.G0 = b + 64
	return
d:
	W = int32(uint32(l4) >> 6)
	X = l4 & 63
	B = 0
	Y = base.B2i32(X == B) & base.B2i32(W != B)
	Z = W - Y
	if Z == B {
		goto t
	}
	C = l5
	ak = 0
u:
	aa = 0
	G = ak + 64
	Fn8190(m, l0, l1, aa, aa, G&4294967232, C)
	a = m.M
	if base.I64_extend_i32_u(Z)<<6 != G {
		C = C + 64
		ak = G
		goto u
	}
t:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	if Y != 0 {
		goto v
	}
	q = X
w:
	if q == 0 {
		goto x
	}
	base.MemoryCopy(m, b, l5+l4-q, q)
x:
	ab = 0
	Fn8190(m, l0, l1, 1, ab, base.I64_extend_i32_u(l4), b)
	a = m.M
	aA = m.G0
	i = aA - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	r = base.I32_wrap_i64(int64(64))
	if r == ab {
		goto c
	}
	ac = r & 3
	if uint32(r) < 4 {
		ad = 0
		goto y
	}
	j = 0
z:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+j))) = uint8(s)
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aC+j+1))) = uint8(s)
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+j+2))) = uint8(s)
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aE+j+3))) = uint8(s)
	D = j + 4
	if r&-4 != D {
		j = D
		goto z
	}
	if ac == 0 {
		goto c
	}
	ad = D
y:
	E = ad
	ae = ac
A:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+E))) = uint8(aG)
	af = ae + -1
	if af != 0 {
		E = E + 1
		ae = af
		goto A
	}
c:
	goto a
e:
	t = 0
	goto f
n:
	n = 64
	goto o
v:
	q = 64
	goto w
}
func Fn8237(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, j, f, D, i, E, q, F, r, s, t, u, h, c, G int32
	var v, d, g, H, w, I, J, K, e, L, N, O, P, k, Q, x int32
	var R, y, l, S, T, n, z, U, o, V, W, X, A, p, Y int32
	var Z, B int64
	_, _, _ = S, V, Y
	C = m.G0
	b = C - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 14 <= uint32(f) {
		goto e
	}
	if f&14 == 4 {
		i = 128
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))))
	i = D
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 0
	s = 1
	if i != 0 {
		goto g
	}
	h = 0
c:
	c = Fn12723(m, h)
	a = m.M
	if c == 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if G&3 == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), h)
a:
	if c == 0 {
		k = r
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))))
	if v == 0 {
		goto h
	}
	base.MemoryCopy(m, c, E, v)
h:
	d = Fn8228(m, f)
	a = m.M
	if d == 0 {
		goto b
	}
	g = Fn8228(m, f)
	a = m.M
	if g != 0 {
		goto i
	}
	Fn12726(m, d)
	a = m.M
b:
	Fn12726(m, c)
	a = m.M
	k = r
d:
	m.G0 = b + 48
	return k
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961410
	W = *(*int32)(unsafe.Add(a, _consts[105]))
	X = m.G0
	A = 16
	p = X - A
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	Y = Fn12717(m, W, 17054609, b)
	a = m.M
	m.G0 = p + A
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16961410
	T = *(*int32)(unsafe.Add(a, _consts[105]))
	n = 16
	z = b + n
	U = m.G0
	o = U - n
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	V = Fn12717(m, T, 17054609, z)
	a = m.M
	m.G0 = o + n
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 175
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16961410
	Q = *(*int32)(unsafe.Add(a, _consts[105]))
	x = b + 32
	R = m.G0
	y = 16
	l = R - y
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	S = Fn12717(m, Q, 17054609, x)
	a = m.M
	m.G0 = l + y
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(s)
	t = base.I32_wrap_i64(B)
	if uint32(s|i) < 65536 {
		h = t
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(B)>>32)) != 0 {
		goto l
	}
	u = t
m:
	h = u
	goto c
l:
	u = -1
	goto m
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = 4
	I = *(*int32)(unsafe.Add(a, uint32(j+w)))
	Fn8233(m, H, I, d)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = *(*int32)(unsafe.Add(a, uint32(q+w)))
	Fn8233(m, J, K, g)
	a = m.M
	e = Fn12723(m, 24)
	a = m.M
	if e != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(e))) = F
		k = e
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 14 <= uint32(L) {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12726(m, N)
	a = m.M
	Fn12726(m, d)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 14 <= uint32(O) {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn12726(m, P)
	a = m.M
	Fn12726(m, g)
	a = m.M
	goto b
	goto b
}
func Fn8301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, G, k, H, I, J, K, b, l, L, n, N, d, o, O int32
	var P, p, Q, R, S, T, U, V, W, q, e, r, s, f, t, u int32
	var v, w, x, X, g, y, Y, z, Z, h, A, B, aa, C, ab, ac int32
	var ad, i int32
	var ae, D, E, F int64
	_, _ = N, T
	j = l2
	c = 0
	if l0 == c {
		i = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	if G != 0 {
		i = c
		goto a
	}
	if -1 < l1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 41
	return 0
a:
	return i
g:
	k = l0 + 520
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	switch H {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if r == e {
		f = e
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if s == 0 {
		f = e
		goto d
	}
	f = r - s
d:
	if l1 <= f {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 41
	return 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 42
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 36
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 33
	return 0
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	if J != 0 {
		goto c
	}
	K = m.G0
	b = K - 48
	m.G0 = b
	l = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+552))))
	if L == l {
		goto m
	}
	n = 0
	N = Fn12321(m, b+32, n)
	a = m.M
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	D = ae * 2147483647
	d = Fn12453(m, 16988212)
	a = m.M
	if d == n {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	O = Fn12668(m, d, b+32, 10)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[96]))
	if P != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p == d {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 0 {
		goto n
	}
e:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = R
b:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+552))) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(l0+544))) = D
	*(*int64)(unsafe.Add(a, uint32(l0+536))) = 0
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if V == 0 {
		q = l
		goto o
	}
	W = Fn8254(m, l0, 19567712)
	a = m.M
	q = W
o:
	m.G0 = b + 48
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
n:
	if O == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b+16))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 17038379
	S = *(*int32)(unsafe.Add(a, _consts[105]))
	T = Fn12634(m, S, 17058339, b)
	a = m.M
	goto b
k:
	E = base.I64_extend_i32_u(l1)
	t = l0 + 40
	F = *(*int64)(unsafe.Add(a, uint32(t)))
	if !(uint64(E) <= uint64(F^-1)) {
		u = 0
		*(*int32)(unsafe.Add(a, uint32(l0+312))) = u
		*(*int64)(unsafe.Add(a, uint32(l0+304))) = 1
		*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4467
		return u
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+524))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(t))) = F + E
	v = l0 + 24
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(l0+316))) = w
	x = l0 + 28
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	g = X + l1
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = g
	y = Fn8304(m, l0, w, g, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = y
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4467
		Y = *(*int32)(unsafe.Add(a, uint32(l0+308)))
		*(*int32)(unsafe.Add(a, uint32(l0+312))) = Y
		return 0
	}
	z = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch Z {
	case 0, 1:
		goto p
	default:
		h = z
	case 3:
		goto q
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	B = l0 + 316
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	C = l0 + 24
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	ac = *(*int32)(unsafe.Add(a, uint32(A+48)))
	m.T0[ac].(func(*base.Module, int32, int32, int32, int32))(m, A, aa, ab, l0+440)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	i = h
	goto a
q:
	h = 2
	goto f
p:
	if j == 0 {
		h = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+520))) = 2
	return 1
}
func Fn8484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, q, r, s, t, j, u, k, l, n, b, f, e, i, v int32
	var w, x, y, o, z, p, c, d int32
	g = l2 - l1
	if !(2 <= g) {
		return -1
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch h + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto i
	default:
	}
	if h == 0 {
		goto j
	}
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = *(*int32)(unsafe.Add(a, uint32(t<<5|int32(uint32(j)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(u)>>(uint(j)%32))&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
k:
	b = l
	f = n
l:
	e = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch i + -216 {
	case 0, 1, 2, 3:
		goto g
	case 4, 5, 6, 7:
		c = b
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto b
	case 39:
		goto m
	default:
	}
	if i != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+w))))
	switch x + -6 {
	case 0:
		goto n
	case 1:
		goto g
	default:
		c = b
		d = e
		goto a
	case 12:
		goto o
	case 16, 18, 19, 20, 21:
		goto h
	case 23:
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
e:
	if uint32(g) < 4 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
q:
	if g != 2 {
		goto r
	}
	return -2
f:
	k = 2
	l = l1 + k
	n = l2 - l
	if k <= n {
		goto k
	}
	return -1
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r+72))))
	switch s + -6 {
	case 0:
		goto q
	case 1:
		goto e
	default:
		goto c
	case 3, 4, 15, 24:
		c = l1
		d = 22
		goto a
	case 16, 18:
		goto f
	case 23:
		goto d
	}
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(q) <= 253 {
		goto d
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
p:
	return -2
o:
	c = b + 2
	d = 28
	goto a
g:
	if 4 <= uint32(f) {
		c = b
		d = e
		goto a
	}
	return -2
n:
	if f != 2 {
		c = b
		d = e
		goto a
	}
	return -2
s:
	return -1
h:
	p = f + -2
	if 1 < p {
		b = b + 2
		f = p
		goto l
	}
	goto s
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[109]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = *(*int32)(unsafe.Add(a, uint32(y<<5|int32(uint32(o)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(z)>>(uint(o)%32))&1 == 0 {
		c = b
		d = e
		goto a
	}
	goto h
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(v) <= 253 {
		goto b
	}
	c = b
	d = e
	goto a
}
func Fn8541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, o, ah, ai, aj, ak, g, p, B, al, C, D, E, F, G int32
	var H, am, q, r, I, J, K, an, ao, ap, L, h, aq, ar, as, at int32
	var d, N, O, au, av, aw, ax, i, P, ay, Q, c, az, e, j, R int32
	var aA, aB, aC, s, S, t, u, T, U, V, v, W, aD, X, w, x int32
	var Y, Z, k, aE, aF, aG, aa, ab, ac, l, y, aH, aI, ad, n, ae int32
	var af, aJ, aK, aL, f, z, aM, aN, aO, A int32
	var aP, aQ, aR, aS, aT int64
	_, _ = al, aM
	ag = m.G0
	b = ag - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[110]))
	if o <= -1 {
		goto i
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = o + 1
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if ai == ah {
		goto j
	}
	aj = 0
	ak = m.G0
	g = ak - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if p == 1 {
		goto k
	}
	B = p
l:
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(B)
	if p != 1 {
		goto a
	}
	al = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(C)
	if C == D {
		goto m
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[113]))
	if F == E {
		goto n
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[114]))
	am = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, _consts[115])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[113])) = G
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(G)
	q = E
o:
	r = *(*int32)(unsafe.Add(a, uint32(H+q)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	K = q + 4
	if F<<2 != K {
		q = K
		goto o
	}
	if am == 0 {
		goto a
	}
	Fn12725(m, H)
	a = m.M
a:
	m.G0 = g + 16
j:
	if l0 != 0 {
		goto p
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	L = ap + 88
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ao
	if h == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, _consts[116]))
	if ar == 2 {
		goto r
	}
	as = 0
	at = m.G0
	d = at - 16
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = as
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 95
	au = *(*int32)(unsafe.Add(a, _consts[116]))
	if au != 2 {
		goto s
	}
	Fn4273(m, O)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = N
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aw == av {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = d + 16
r:
	ax = *(*int32)(unsafe.Add(a, _consts[117]))
	if aq == ax {
		goto t
	}
	i = b + 56
	P = 0
	ay = m.G0
	Q = 48
	c = ay - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(az)
	Fn11411(m, c+36, c+47)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = aS
	m.G0 = c + Q
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = aA
	ab = aC
	ac = aB
v:
	if ab != 1 {
		goto w
	}
	l = aa
	y = ac
x:
	if y != 0 {
		goto y
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = aI + 88
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = l
	if n == aH {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	z = -1
f:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aN + -1
	m.G0 = b + 96
	return z
z:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aO = m.G0
	A = aO - 16
	m.G0 = A
	if o != -1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, A+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	B = aj
	goto l
n:
	an = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(an)
	goto a
m:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	z = 0
	goto f
w:
	aL = m.G0
	f = aL - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16780778, f+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 20198044 {
		goto g
	}
	S = 20198044
	t = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if t != 0 {
		goto C
	}
	u = s
D:
	if u != S {
		goto E
	}
	x = 1
h:
	if x != 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = Y + 1
F:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 1
G:
	k = Fn12723(m, 8)
	a = m.M
	if k == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 20198044
	*(*int32)(unsafe.Add(a, uint32(k))) = l0
	l = 19765972
	y = k
	goto x
q:
	e = b + 56
	j = Fn12722(m, 8)
	a = m.M
	if j != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11406(m, d+4)
	a = m.M
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(R)
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	m.T0[l1].(func(*base.Module, int32, int32))(m, b+8, b+4)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aT != 1 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = aE
	ab = aG
	ac = aF
	goto v
c:
	x = w
	goto h
C:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if V < 1 {
		w = U
		goto c
	}
	v = t + 16
	W = V
I:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if aD == S {
		goto J
	}
	X = W + -1
	if X == 0 {
		w = U
		goto c
	}
	v = v + 4
	W = X
	goto I
K:
	w = 0
	goto c
E:
	T = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if T != 0 {
		u = T
		goto D
	}
	goto K
J:
	x = 1
	goto h
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn8567(m, y, aJ, aK)
	a = m.M
	z = -1
	goto f
A:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, H, k, e, I, l, f, c, J, n, o, i, p, K, g, q int32
	var L, d, h, r, N, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, O, b, P, j int32
	_ = G
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = k
f:
	I = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if I != 4655 {
		goto g
	}
	l = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if f != 0 {
		goto i
	}
	n = 0
	o = 4655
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
	L = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	d = L
k:
	if d != -1 {
		goto l
	}
	j = 0
d:
	*(*int32)(unsafe.Add(a, _consts[110])) = H
	return j
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if q != 0 {
		e = q
		goto f
	}
	goto e
c:
	K = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = K
	goto b
m:
	if c == 0 {
		goto e
	}
	p = c
	goto c
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if J&2 != 0 {
		goto m
	}
	n = base.B2i32(c == 0)
	o = c
	goto j
i:
	c = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if c == 4655 {
		l = f
		goto h
	}
	goto n
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, N, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if t == 0 {
		goto p
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if v == 0 {
		goto q
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if x == 0 {
		goto r
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if z == 0 {
		goto s
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if B == 0 {
		goto t
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if D == 0 {
		goto u
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
u:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if F != 0 {
		goto v
	}
	b = 0
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = P + -1
	j = b
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if h == d {
		goto w
	}
	r = h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = r
	if h != d {
		d = h
		goto k
	}
	goto o
w:
	r = d + 1
	goto x
v:
	O = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	b = O
	goto a
}
func Fn8956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, af, b, o, p, ag, ah, A, e, B, C, D, E, F, x, G int32
	var ai, H, aj, f, I, g, q, J, ak, h, al, am, K, r, an, ao int32
	var ap, aq, i, L, N, ar, as, at, au, s, O, av, P, c, aw, y int32
	var z, ax, ay, az, Q, R, aA, t, aB, aC, S, u, aD, aE, aF, aG int32
	var j, T, U, aH, aI, aJ, aK, V, aL, W, d, aM, k, v, X, Y int32
	var Z, aa, l, w, ab, n, ac, ad int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	ae = 0
	af = m.G0
	b = af - 128
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if p == ae {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16]))) = ah + -1
	Fn2197(m, p)
	a = m.M
	e = p
j:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	x = e + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = x
	G = e + -4
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | ai&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = B
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = B
	H = C + 3824
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = x
	f = e
k:
	if f == 0 {
		goto l
	}
	if l2 == 0 {
		goto b
	}
	I = b + 16
	g = b + 88
	q = l1
	J = l2 << 2
m:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	h = Fn2167(m, l3, ak)
	a = m.M
	if h != 0 {
		goto n
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	K = am + 88
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	if r == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ao = *(*int32)(unsafe.Add(a, _consts[116]))
	if ao == 2 {
		goto p
	}
	ap = 0
	aq = m.G0
	i = aq - 16
	m.G0 = i
	L = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ap
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 127
	ar = *(*int32)(unsafe.Add(a, _consts[116]))
	if ar != 2 {
		goto q
	}
	Fn4273(m, N)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = L
	at = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if at == as {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = i + 16
p:
	au = *(*int32)(unsafe.Add(a, _consts[117]))
	if an == au {
		goto r
	}
	s = b + 16
	O = 0
	av = m.G0
	P = 48
	c = av - P
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(O)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aw)
	Fn11411(m, c+36, c+47)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = aQ
	m.G0 = c + P
	n = I
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aZ = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	m.G0 = b + 128
	return
s:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = Fn4220(m, 20190240)
	a = m.M
	if A != 0 {
		e = A
		goto j
	}
	Fn1777(m, 20193444)
	a = m.M
	f = 0
	goto k
o:
	l = b + 16
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto t
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if ax&32 != 0 {
		goto u
	}
	if z == 20193232 {
		goto v
	}
	ay = Fn2627(m, z, 20193232)
	a = m.M
	if ay == 0 {
		goto w
	}
v:
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, az, 16792923)
	a = m.M
	t = -1
e:
	if -1 < t {
		goto f
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aC + 88
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aB
	if u == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aE = *(*int32)(unsafe.Add(a, _consts[116]))
	if aE == 2 {
		goto y
	}
	aF = 0
	aG = m.G0
	j = aG - 16
	m.G0 = j
	T = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aF
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 127
	aH = *(*int32)(unsafe.Add(a, _consts[116]))
	if aH != 2 {
		goto z
	}
	Fn4273(m, U)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = T
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aJ == aI {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = j + 16
y:
	aK = *(*int32)(unsafe.Add(a, _consts[117]))
	if aD == aK {
		goto s
	}
	V = 0
	aL = m.G0
	W = 48
	d = aL - W
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(V)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aM)
	Fn11411(m, d+36, d+47)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = aU
	m.G0 = d + W
	aV = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
f:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	if 0 <= t {
		goto A
	}
	n = b + 48
	goto d
q:
	Fn11406(m, i+4)
	a = m.M
	goto c
u:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
B:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
C:
	aA = Fn1792(m, f, y, h)
	a = m.M
	t = aA
	goto e
w:
	Fn4147(m, 16960634, 2799)
	a = m.M
	t = -1
	goto e
x:
	k = b + 48
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto D
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11406(m, j+4)
	a = m.M
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(X)
	goto f
A:
	aa = J + -4
	if aa != 0 {
		q = q + 4
		J = aa
		goto m
	}
	goto b
E:
	n = I
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ab)
	goto E
}
func Fn9344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, c, j, x, aj, e, y, ak, al, am, C, D, f, an, E, F int32
	var ao, G, ap, H, I, aq, J, K, L, ar, k, N, O, P, n, o int32
	var p, Q, g, R, z, as, l, q, r, at, S, T, U, au, av, V int32
	var s, aw, ax, ay, az, h, W, X, aA, aB, aC, aD, t, Y, aE, Z int32
	var b, aF, i, u, aa, v, d, aG, aH, ab, ac, w, ad, ae, aI, A int32
	var af, ag, B, ah int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	_ = aq
	ai = m.G0
	c = ai - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = c + 8
	aj = m.G0
	e = aj - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 20193232 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if ak&536870912 != 0 {
		goto b
	}
	al = Fn2627(m, y, 20193232)
	a = m.M
	if al != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
e:
	m.G0 = e + 16
	if p < 0 {
		goto h
	}
	if p != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Q = 8
	g = l0 + Q
	R = 16780778
	z = c + Q
	as = m.G0
	l = as - 16
	m.G0 = l
	if z&1 == 0 {
		goto j
	}
	q = Fn12722(m, 8)
	a = m.M
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = int32(uint32(z) >> 1)
	S = 19578040
	T = q
l:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
m:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if aH&16 != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[119]))
	if 1073741823 < ab {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = ab + 1
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
q:
	w = Fn12723(m, 8)
	a = m.M
	if w == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aI
r:
	if 1073741823 < B {
		goto a
	}
	ah = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
h:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	V = av + 88
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	if s == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, _consts[116]))
	if ax == 2 {
		goto t
	}
	ay = 0
	az = m.G0
	h = az - 16
	m.G0 = h
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ay
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 63
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	if aA != 2 {
		goto u
	}
	Fn4273(m, X)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = W
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aC == aB {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 16
t:
	aD = *(*int32)(unsafe.Add(a, _consts[117]))
	if aw == aD {
		goto n
	}
	t = c + 24
	Y = 0
	aE = m.G0
	Z = 48
	b = aE - Z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Y)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aF)
	Fn11411(m, b+36, b+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aN
	m.G0 = b + Z
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = c + 24
	aO = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	goto a
b:
	am = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if am != 20225472 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if C != -1 {
		L = C
		goto g
	}
w:
	D = Fn2165(m, j)
	a = m.M
	if D != -1 {
		L = D
		goto g
	}
	f = Fn4125(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if an == E {
		goto x
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
	goto e
g:
	ar = Fn1781(m, l1, j, L, e+12)
	a = m.M
	if ar != -3 {
		goto y
	}
	n = 0
	o = -1
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	p = o
	goto e
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F != 20193232 {
		goto z
	}
	H = 17036955
	I = E
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	aq = Fn4103(m, I, H, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
z:
	ao = Fn2627(m, F, 20193232)
	a = m.M
	if ao != 0 {
		goto B
	}
	G = 17036996
C:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G
	I = ap
	goto A
B:
	G = 17036955
	goto C
y:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		N = 0
		n = N
		o = N
		goto d
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		n = k
		o = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	n = k
	o = O
	goto d
D:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8591(m, l+4, R, z)
	a = m.M
	r = Fn12722(m, 12)
	a = m.M
	if r == 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	aJ = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(r))) = aJ
	S = 19578056
	T = r
	goto l
s:
	i = c + 24
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto E
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11406(m, h+4)
	a = m.M
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
	goto v
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		ag = A
		goto F
	}
	af = A + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	ag = af
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	B = ag
	goto r
}
func Fn9345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, c, j, x, aj, e, y, ak, al, am, C, D, f, an, E, F int32
	var ao, G, ap, H, I, aq, J, K, L, ar, k, N, O, P, n, o int32
	var p, Q, g, R, z, as, l, q, r, at, S, T, U, au, av, V int32
	var s, aw, ax, ay, az, h, W, X, aA, aB, aC, aD, t, Y, aE, Z int32
	var b, aF, i, u, aa, v, d, aG, aH, ab, ac, w, ad, ae, aI, A int32
	var af, ag, B, ah int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	_ = aq
	ai = m.G0
	c = ai - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = c + 8
	aj = m.G0
	e = aj - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 20193232 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if ak&536870912 != 0 {
		goto b
	}
	al = Fn2627(m, y, 20193232)
	a = m.M
	if al != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
e:
	m.G0 = e + 16
	if p < 0 {
		goto h
	}
	if p != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Q = 8
	g = l0 + Q
	R = 16780778
	z = c + Q
	as = m.G0
	l = as - 16
	m.G0 = l
	if z&1 == 0 {
		goto j
	}
	q = Fn12722(m, 8)
	a = m.M
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = int32(uint32(z) >> 1)
	S = 19578040
	T = q
l:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
m:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if aH < 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < ab {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = ab + 1
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
q:
	w = Fn12723(m, 8)
	a = m.M
	if w == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20217284
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aI
r:
	if 1073741823 < B {
		goto a
	}
	ah = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
h:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	V = av + 88
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	if s == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, _consts[116]))
	if ax == 2 {
		goto t
	}
	ay = 0
	az = m.G0
	h = az - 16
	m.G0 = h
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ay
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 63
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	if aA != 2 {
		goto u
	}
	Fn4273(m, X)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = W
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aC == aB {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 16
t:
	aD = *(*int32)(unsafe.Add(a, _consts[117]))
	if aw == aD {
		goto n
	}
	t = c + 24
	Y = 0
	aE = m.G0
	Z = 48
	b = aE - Z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Y)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aF)
	Fn11411(m, b+36, b+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aN
	m.G0 = b + Z
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = c + 24
	aO = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	goto a
b:
	am = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if am != 20225472 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if C != -1 {
		L = C
		goto g
	}
w:
	D = Fn2165(m, j)
	a = m.M
	if D != -1 {
		L = D
		goto g
	}
	f = Fn4125(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if an == E {
		goto x
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
	goto e
g:
	ar = Fn1781(m, l1, j, L, e+12)
	a = m.M
	if ar != -3 {
		goto y
	}
	n = 0
	o = -1
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	p = o
	goto e
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F != 20193232 {
		goto z
	}
	H = 17036955
	I = E
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	aq = Fn4103(m, I, H, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
z:
	ao = Fn2627(m, F, 20193232)
	a = m.M
	if ao != 0 {
		goto B
	}
	G = 17036996
C:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G
	I = ap
	goto A
B:
	G = 17036955
	goto C
y:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		N = 0
		n = N
		o = N
		goto d
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		n = k
		o = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	n = k
	o = O
	goto d
D:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8591(m, l+4, R, z)
	a = m.M
	r = Fn12722(m, 12)
	a = m.M
	if r == 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	aJ = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(r))) = aJ
	S = 19578056
	T = r
	goto l
s:
	i = c + 24
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto E
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11406(m, h+4)
	a = m.M
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
	goto v
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		ag = A
		goto F
	}
	af = A + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	ag = af
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	B = ag
	goto r
}
func Fn9350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, c, j, x, aj, e, y, ak, al, am, C, D, f, an, E, F int32
	var ao, G, ap, H, I, aq, J, K, L, ar, k, N, O, P, n, o int32
	var p, Q, g, R, z, as, l, q, r, at, S, T, U, au, av, V int32
	var s, aw, ax, ay, az, h, W, X, aA, aB, aC, aD, t, Y, aE, Z int32
	var b, aF, i, u, aa, v, d, aG, aH, ab, ac, w, ad, ae, aI, A int32
	var af, ag, B, ah int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	_ = aq
	ai = m.G0
	c = ai - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = c + 8
	aj = m.G0
	e = aj - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 20193232 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if ak&536870912 != 0 {
		goto b
	}
	al = Fn2627(m, y, 20193232)
	a = m.M
	if al != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
e:
	m.G0 = e + 16
	if p < 0 {
		goto h
	}
	if p != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Q = 8
	g = l0 + Q
	R = 16780778
	z = c + Q
	as = m.G0
	l = as - 16
	m.G0 = l
	if z&1 == 0 {
		goto j
	}
	q = Fn12722(m, 8)
	a = m.M
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = int32(uint32(z) >> 1)
	S = 19578040
	T = q
l:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
m:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if aH < 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < ab {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = ab + 1
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
q:
	w = Fn12723(m, 8)
	a = m.M
	if w == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20217284
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aI
r:
	if 1073741823 < B {
		goto a
	}
	ah = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
h:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	V = av + 88
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	if s == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, _consts[116]))
	if ax == 2 {
		goto t
	}
	ay = 0
	az = m.G0
	h = az - 16
	m.G0 = h
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ay
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 63
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	if aA != 2 {
		goto u
	}
	Fn4273(m, X)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = W
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aC == aB {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 16
t:
	aD = *(*int32)(unsafe.Add(a, _consts[117]))
	if aw == aD {
		goto n
	}
	t = c + 24
	Y = 0
	aE = m.G0
	Z = 48
	b = aE - Z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Y)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aF)
	Fn11411(m, b+36, b+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aN
	m.G0 = b + Z
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = c + 24
	aO = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	goto a
b:
	am = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if am != 20225472 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if C != -1 {
		L = C
		goto g
	}
w:
	D = Fn2165(m, j)
	a = m.M
	if D != -1 {
		L = D
		goto g
	}
	f = Fn4125(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if an == E {
		goto x
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
	goto e
g:
	ar = Fn1781(m, l1, j, L, e+12)
	a = m.M
	if ar != -3 {
		goto y
	}
	n = 0
	o = -1
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	p = o
	goto e
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F != 20193232 {
		goto z
	}
	H = 17036955
	I = E
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	aq = Fn4103(m, I, H, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
z:
	ao = Fn2627(m, F, 20193232)
	a = m.M
	if ao != 0 {
		goto B
	}
	G = 17036996
C:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G
	I = ap
	goto A
B:
	G = 17036955
	goto C
y:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		N = 0
		n = N
		o = N
		goto d
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		n = k
		o = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	n = k
	o = O
	goto d
D:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8591(m, l+4, R, z)
	a = m.M
	r = Fn12722(m, 12)
	a = m.M
	if r == 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	aJ = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(r))) = aJ
	S = 19578056
	T = r
	goto l
s:
	i = c + 24
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto E
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11406(m, h+4)
	a = m.M
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
	goto v
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		ag = A
		goto F
	}
	af = A + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	ag = af
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	B = ag
	goto r
}
func Fn9363(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, n, I, J, K, L, g, o, t, N, u, v, w, x, y int32
	var z, O, p, q, A, B, C, P, Q, e, h, D, R, S, T, d int32
	var U, i, r, j, k, V, W, E, X, Y, Z, f, aa, ab, ac, ad int32
	var l, ae, F, af, ag, ah, s, ai, c int32
	var aj, ak, G int64
	_, _ = N, af
	H = m.G0
	b = H - 64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	if n <= -1 {
		goto e
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = n + 1
	J = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if J == I {
		goto f
	}
	K = 0
	L = m.G0
	g = L - 16
	m.G0 = g
	o = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if o == 1 {
		goto g
	}
	t = o
h:
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(t)
	if o != 1 {
		goto a
	}
	N = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(u)
	if u == v {
		goto i
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[113]))
	if x == w {
		goto j
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[114]))
	O = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, _consts[115])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[113])) = y
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(y)
	p = w
k:
	q = *(*int32)(unsafe.Add(a, uint32(z+p)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
c:
	C = p + 4
	if x<<2 != C {
		p = C
		goto k
	}
	if O == 0 {
		goto a
	}
	Fn12725(m, z)
	a = m.M
a:
	m.G0 = g + 16
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = Q
l:
	if e == -1 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if h == e {
		goto n
	}
	D = h
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D
	if h != e {
		e = h
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if R == -1 {
		goto p
	}
	Fn9364(m, b+4, l0+36, 19592828, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = S
	k = T
q:
	if -1 < j {
		goto r
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, W, 16907809)
	a = m.M
	f = V
b:
	if f == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != 0 {
		Fn12726(m, k)
		a = m.M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ab + -1
	F = f
t:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ag + -1
	m.G0 = b + 64
	return F
u:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	G = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(G)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(G)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G0
	s = ah - 16
	m.G0 = s
	if n != -1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, s+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = K
	goto h
j:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(P)
	goto a
i:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ac = Fn8815(m, b+44, 19766285, 24)
	a = m.M
	if ac != 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	l = Fn12723(m, 12)
	a = m.M
	if l == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = ak
	Fn8567(m, l, 12, 4657)
	a = m.M
	F = 0
	goto t
n:
	D = e + 1
	goto o
p:
	d = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if d != 0 {
		goto y
	}
	r = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	j = d
	k = r
	goto q
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	i = Fn12723(m, d)
	a = m.M
	if i == 0 {
		goto w
	}
	if d == 0 {
		r = i
		goto d
	}
	base.MemoryCopy(m, i, U, d)
	r = i
	goto d
r:
	if k != 0 {
		E = 0
		X = Fn3050(m, k, j, 1, E, E)
		a = m.M
		f = X
		goto b
	}
	if j == 0 {
		f = 20275416
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, Z, 16907861)
	a = m.M
	f = Y
	goto b
x:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, ah, k, c, J, K, L, h, l, N, f, O, d, i, n, ai int32
	var y, P, o, p, aj, z, Q, R, S, q, T, U, ak, V, al, r int32
	var W, A, B, g, s, am, C, t, j, e, D, E, F, G, X, Y int32
	var Z, aa, ab, H, ac, u, v, ad, an, ao, ap, ae, af, ag, I, w int32
	var x int32
	b = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if ah == b {
		goto h
	}
	w = b
	x = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(J) < uint32(c) {
		v = b
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(c) < uint32(K) {
		v = b
		goto b
	}
	L = l1 + 20
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(L+h+-1))))
	N = l * 16843009
	f = K
	O = b
i:
	d = k + f
	i = c - f
	if 7 < uint32(i) {
		goto j
	}
	if c == f {
		t = O
		goto c
	}
	n = 0
k:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	if ai == l {
		j = n
		goto d
	}
	y = n + 1
	if i != y {
		n = y
		goto k
	}
	t = y
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	v = t
b:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+37)) = uint8(ad)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if an != ad {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = ao
	I = ap
m:
	w = k + I
	x = ag - I
	goto a
n:
	v = u
	goto b
d:
	e = f + j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	if uint32(e) < uint32(h) {
		u = j
		goto e
	}
	if uint32(J) < uint32(e) {
		u = j
		goto e
	}
	D = e - h
	E = 0
	if h == E {
		H = E
		goto f
	}
	F = k + D
	G = L
	X = h
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Y != Z {
		goto p
	}
	aa = 1
	ab = X + -1
	if ab != 0 {
		F = F + aa
		G = G + aa
		X = ab
		goto o
	}
	H = E
f:
	if H != 0 {
		u = D
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
	w = k + ac
	x = D - ac
	goto a
q:
	j = s + g
	goto d
j:
	P = (d + 3) & -4
	if P == d {
		goto r
	}
	o = P - d
	p = 0
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if aj == l {
		j = p
		goto d
	}
	z = p + 1
	if o != z {
		p = z
		goto s
	}
	Q = i + -8
	if uint32(Q) < uint32(o) {
		B = z
		g = o
		goto g
	}
	R = o
	S = Q
t:
	q = R
u:
	T = 16843008
	U = d + q
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ak ^ N
	al = *(*int32)(unsafe.Add(a, uint32(U+4)))
	r = al ^ N
	W = -2139062144
	if (T-V|V)&(T-r|r)&W != W {
		B = r
		g = q
		goto g
	}
	A = q + 8
	if uint32(A) <= uint32(S) {
		q = A
		goto u
	}
	B = r
	g = A
g:
	if i == g {
		t = B
		goto c
	}
	s = 0
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+g+s))))
	if am == l {
		goto q
	}
	C = s + 1
	if c-g-f != C {
		s = C
		goto v
	}
	t = C
	goto c
r:
	R = 0
	S = i + -8
	goto t
e:
	if uint32(e) <= uint32(c) {
		f = e
		O = u
		goto i
	}
	goto n
p:
	H = Y - Z
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ae == af {
		w = b
		x = v
		goto a
	}
	ag = ae
	I = af
	goto m
}
func Fn9404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, o, Z, aa, ab, ac, g, p, w, ad, x, y, z, A, B int32
	var C, ae, q, r, D, E, F, af, ag, f, h, ah, G, ai, H, I int32
	var i, j, aj, ak, J, d, K, L, N, O, s, P, al, Q, am, t int32
	var an, ao, k, ap, R, aq, ar, S, as, at, au, av, aw, u, l, ax int32
	var ay, T, n, U, V, az, e, aA, aB, W, aC, aD, aE, v, aF, c int32
	var aG, aH, X int64
	_, _ = ad, aC
	Y = m.G0
	b = Y - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[110]))
	if o <= -1 {
		goto h
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = o + 1
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aa == Z {
		goto i
	}
	ab = 0
	ac = m.G0
	g = ac - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if p == 1 {
		goto j
	}
	w = p
k:
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(w)
	if p != 1 {
		goto a
	}
	ad = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(x)
	if x == y {
		goto l
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	if A == z {
		goto m
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[114]))
	ae = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, _consts[115])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[113])) = B
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(B)
	q = z
n:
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
		goto n
	}
	if ae == 0 {
		goto a
	}
	Fn12725(m, C)
	a = m.M
a:
	m.G0 = g + 16
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = ag
o:
	if f == -1 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ah = base.B2i32(h == f)
	if h == f {
		goto q
	}
	G = h
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = G
	if ah == 0 {
		f = h
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ai != -1 {
		goto s
	}
	H = 0
	I = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if j == I {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = ak + -1
	Fn2197(m, j)
	a = m.M
	d = j
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = d + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	P = d + -4
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | al&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = H
	*(*int32)(unsafe.Add(a, uint32(d+8))) = H
	Q = K + 3824
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	t = d
v:
	if t != 0 {
		S = t
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aF = m.G0
	c = aF - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	X = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(X)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(X)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G0
	v = aE - 16
	m.G0 = v
	if o != -1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, v+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = ab
	goto k
m:
	af = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(af)
	goto a
l:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aD + -1
	m.G0 = b + 96
	return W
f:
	W = 0
	goto e
z:
	aA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn8567(m, u, aA, aB)
	a = m.M
	goto f
A:
	az = m.G0
	e = az - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16780778, e+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if u != 0 {
		goto z
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	T = ay + 88
	n = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = l
	if n == ax {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	goto f
B:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at + -1
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if au != 1 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = aw
	l = av
	goto g
d:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = as + -1
	W = S
	goto e
s:
	R = 0
	Fn9405(m, b+8, l0+36, R, R, 1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = ar
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	an = Fn8815(m, b+76, 19766285, 24)
	a = m.M
	if an != 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	aG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	k = Fn12723(m, 12)
	a = m.M
	if k == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ap
	aH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(k))) = aH
	u = k
	l = 19765380
	goto g
q:
	G = f + 1
	goto r
C:
	t = I
	goto v
t:
	J = Fn4220(m, 20187664)
	a = m.M
	if J == 0 {
		goto C
	}
	d = J
	goto u
y:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, c, j, x, aj, e, y, ak, al, am, C, D, f, an, E, F int32
	var ao, G, ap, H, I, aq, J, K, L, ar, k, N, O, P, n, o int32
	var p, Q, g, R, z, as, l, q, r, at, S, T, U, au, av, V int32
	var s, aw, ax, ay, az, h, W, X, aA, aB, aC, aD, t, Y, aE, Z int32
	var b, aF, i, u, aa, v, d, aG, aH, ab, ac, w, ad, ae, aI, A int32
	var af, ag, B, ah int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	_ = aq
	ai = m.G0
	c = ai - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = c + 8
	aj = m.G0
	e = aj - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 20193232 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if ak&536870912 != 0 {
		goto b
	}
	al = Fn2627(m, y, 20193232)
	a = m.M
	if al != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
e:
	m.G0 = e + 16
	if p < 0 {
		goto h
	}
	if p != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Q = 8
	g = l0 + Q
	R = 16780778
	z = c + Q
	as = m.G0
	l = as - 16
	m.G0 = l
	if z&1 == 0 {
		goto j
	}
	q = Fn12722(m, 8)
	a = m.M
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = int32(uint32(z) >> 1)
	S = 19578040
	T = q
l:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
m:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if aH&32 != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	if 1073741823 < ab {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = ab + 1
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
q:
	w = Fn12723(m, 8)
	a = m.M
	if w == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aI
r:
	if 1073741823 < B {
		goto a
	}
	ah = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
h:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	V = av + 88
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	if s == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, _consts[116]))
	if ax == 2 {
		goto t
	}
	ay = 0
	az = m.G0
	h = az - 16
	m.G0 = h
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ay
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 63
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	if aA != 2 {
		goto u
	}
	Fn4273(m, X)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = W
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aC == aB {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 16
t:
	aD = *(*int32)(unsafe.Add(a, _consts[117]))
	if aw == aD {
		goto n
	}
	t = c + 24
	Y = 0
	aE = m.G0
	Z = 48
	b = aE - Z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Y)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aF)
	Fn11411(m, b+36, b+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aN
	m.G0 = b + Z
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = c + 24
	aO = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	goto a
b:
	am = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if am != 20225472 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if C != -1 {
		L = C
		goto g
	}
w:
	D = Fn2165(m, j)
	a = m.M
	if D != -1 {
		L = D
		goto g
	}
	f = Fn4125(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if an == E {
		goto x
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
	goto e
g:
	ar = Fn1781(m, l1, j, L, e+12)
	a = m.M
	if ar != -3 {
		goto y
	}
	n = 0
	o = -1
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	p = o
	goto e
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F != 20193232 {
		goto z
	}
	H = 17036955
	I = E
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	aq = Fn4103(m, I, H, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
z:
	ao = Fn2627(m, F, 20193232)
	a = m.M
	if ao != 0 {
		goto B
	}
	G = 17036996
C:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G
	I = ap
	goto A
B:
	G = 17036955
	goto C
y:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		N = 0
		n = N
		o = N
		goto d
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		n = k
		o = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	n = k
	o = O
	goto d
D:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8591(m, l+4, R, z)
	a = m.M
	r = Fn12722(m, 12)
	a = m.M
	if r == 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	aJ = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(r))) = aJ
	S = 19578056
	T = r
	goto l
s:
	i = c + 24
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto E
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11406(m, h+4)
	a = m.M
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
	goto v
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		ag = A
		goto F
	}
	af = A + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	ag = af
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	B = ag
	goto r
}
func Fn9426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, ah, b, ai, aj, A, ak, al, i, B, C, am, an, ao, ap, y int32
	var D, h, z, E, aq, e, ar, F, p, as, at, au, q, l, n, av int32
	var r, aw, ax, ay, G, az, aA, j, H, I, aB, aC, aD, aE, J, f int32
	var aF, K, aG, c, L, s, aH, t, aI, aJ, aK, aL, u, aM, aN, N int32
	var O, P, aO, Q, aP, aQ, aR, R, aS, aT, k, S, T, aU, aV, aW int32
	var aX, U, g, aY, V, aZ, d, W, v, a0, w, a1, a2, a3, a4, x int32
	var a5, a6, X, Y, Z, a7, o, aa, ab, ac, ad, ae, af int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF int64
	_, _, _ = ag, aw, aP
	ag = 0
	ah = m.G0
	b = ah - 144
	m.G0 = b
	a8 = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a8
	ai = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 143
	if ai == 2 {
		y = 20508100
		goto h
	}
	aj = 20508096
	A = b + 128
	ak = 0
	al = m.G0
	i = al - 32
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ak
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	am = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = am
	a9 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a9
	an = *(*int32)(unsafe.Add(a, _consts[123]))
	if an != 2 {
		goto i
	}
	Fn4273(m, C)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = B
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if ap == ao {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = i + 32
	y = 20508100
h:
	D = 8
	h = b + D
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = 0
	aq = m.G0
	e = aq - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	F = Fn1799(m, z, ar, e+D)
	a = m.M
	if F < E {
		goto j
	}
	if F != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(e+4)
	Fn9433(m, b+16, 16780778, e+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
a:
	m.G0 = e + 64
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av != 1 {
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 144
	return
i:
	Fn8670(m, aj, i+8)
	a = m.M
	goto e
m:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < 1073741824 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	goto a
j:
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+4))
	at = *(*int32)(unsafe.Add(a, _consts[116]))
	if at == 2 {
		goto p
	}
	Fn8564(m, e+63)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, _consts[117]))
	if as == au {
		goto m
	}
	Fn8565(m, e+24, p)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	q = e + 24
	ba = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bd
	goto a
o:
	Fn8566(m, e+24)
	a = m.M
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = 0
	bi = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bi
	ax = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 143
	if ax == 2 {
		J = 20508132
		goto r
	}
	ay = 20508128
	G = b + 8
	az = 0
	aA = m.G0
	j = aA - 32
	m.G0 = j
	H = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = az
	I = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	aB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aB
	bj = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bj
	aC = *(*int32)(unsafe.Add(a, _consts[125]))
	if aC != 2 {
		goto s
	}
	Fn4273(m, I)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = H
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aE == aD {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = j + 32
	J = 20508132
r:
	f = b + 48
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 0
	aG = m.G0
	c = aG - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K
	L = Fn1799(m, z, aF, c+44)
	a = m.M
	if L < K {
		goto t
	}
	if L == 0 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, s)
	a = m.M
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH == 0 {
		goto v
	}
	bk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bn
	N = 1
w:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, s)
	a = m.M
c:
	m.G0 = c + 96
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aO == 0 {
		goto x
	}
	o = b + 48
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bC = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto b
	}
	Fn2144(m, r)
	a = m.M
	goto b
s:
	Fn8670(m, ay, j+8)
	a = m.M
	goto f
z:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aN)
	N = 0
	goto w
u:
	aM = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aM)
	goto c
t:
	t = Fn4125(m)
	a = m.M
	if t == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aJ = *(*int32)(unsafe.Add(a, _consts[116]))
	if aJ == 2 {
		goto B
	}
	Fn8564(m, c+95)
	a = m.M
B:
	aK = *(*int32)(unsafe.Add(a, _consts[117]))
	if aI == aK {
		goto z
	}
	Fn8565(m, c+56, t)
	a = m.M
C:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aL)
	u = c + 56
	bo = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = br
	goto c
A:
	Fn8566(m, c+56)
	a = m.M
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	if Q == 2 {
		goto E
	}
	ac = Q
F:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ac)
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if ae == 2 {
		goto G
	}
	af = ae
H:
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(af)
	goto b
x:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	aP = 0
	bs = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bs
	aQ = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 143
	if aQ == 2 {
		U = 20508116
		goto I
	}
	aR = 20508112
	R = b + 8
	aS = 0
	aT = m.G0
	k = aT - 32
	m.G0 = k
	S = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aS
	T = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = S
	aU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aU
	bt = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bt
	aV = *(*int32)(unsafe.Add(a, _consts[127]))
	if aV != 2 {
		goto J
	}
	Fn4273(m, T)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = S
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aX == aW {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = k + 32
	U = 20508116
I:
	g = b + 88
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 0
	aZ = m.G0
	d = aZ - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = V
	W = Fn1799(m, z, aY, d+44)
	a = m.M
	if W < V {
		goto K
	}
	if W == 0 {
		goto L
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, v)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a0 == 0 {
		goto M
	}
	bu = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bx
	X = 1
N:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto d
	}
	Fn2144(m, v)
	a = m.M
d:
	m.G0 = d + 96
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if a7 == 0 {
		goto D
	}
	o = b + 88
	goto y
J:
	Fn8670(m, aR, k+8)
	a = m.M
	goto g
O:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(a6)
	X = 0
	goto N
L:
	a5 = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a5)
	goto d
K:
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = *(*int32)(unsafe.Add(a, _consts[116]))
	if a2 == 2 {
		goto Q
	}
	Fn8564(m, d+95)
	a = m.M
Q:
	a3 = *(*int32)(unsafe.Add(a, _consts[117]))
	if a1 == a3 {
		goto O
	}
	Fn8565(m, d+56, w)
	a = m.M
R:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a4)
	x = d + 56
	by = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bB
	goto d
P:
	Fn8566(m, d+56)
	a = m.M
	goto R
E:
	ac = 0
	goto F
G:
	af = ad
	goto H
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, c, j, x, aj, e, y, ak, al, am, C, D, f, an, E, F int32
	var ao, G, ap, H, I, aq, J, K, L, ar, k, N, O, P, n, o int32
	var p, Q, g, R, z, as, l, q, r, at, S, T, U, au, av, V int32
	var s, aw, ax, ay, az, h, W, X, aA, aB, aC, aD, t, Y, aE, Z int32
	var b, aF, i, u, aa, v, d, aG, aH, ab, ac, w, ad, ae, aI, A int32
	var af, ag, B, ah int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	_ = aq
	ai = m.G0
	c = ai - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = c + 8
	aj = m.G0
	e = aj - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 20193232 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if ak&536870912 != 0 {
		goto b
	}
	al = Fn2627(m, y, 20193232)
	a = m.M
	if al != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
e:
	m.G0 = e + 16
	if p < 0 {
		goto h
	}
	if p != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Q = 8
	g = l0 + Q
	R = 16780778
	z = c + Q
	as = m.G0
	l = as - 16
	m.G0 = l
	if z&1 == 0 {
		goto j
	}
	q = Fn12722(m, 8)
	a = m.M
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = int32(uint32(z) >> 1)
	S = 19578040
	T = q
l:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
m:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if aH&2 != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[128]))
	if 1073741823 < ab {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = ab + 1
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
q:
	w = Fn12723(m, 8)
	a = m.M
	if w == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20187664
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aI
r:
	if 1073741823 < B {
		goto a
	}
	ah = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
h:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	V = av + 88
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	if s == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, _consts[116]))
	if ax == 2 {
		goto t
	}
	ay = 0
	az = m.G0
	h = az - 16
	m.G0 = h
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ay
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 63
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	if aA != 2 {
		goto u
	}
	Fn4273(m, X)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = W
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aC == aB {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 16
t:
	aD = *(*int32)(unsafe.Add(a, _consts[117]))
	if aw == aD {
		goto n
	}
	t = c + 24
	Y = 0
	aE = m.G0
	Z = 48
	b = aE - Z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Y)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aF)
	Fn11411(m, b+36, b+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aN
	m.G0 = b + Z
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = c + 24
	aO = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	goto a
b:
	am = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if am != 20225472 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if C != -1 {
		L = C
		goto g
	}
w:
	D = Fn2165(m, j)
	a = m.M
	if D != -1 {
		L = D
		goto g
	}
	f = Fn4125(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if an == E {
		goto x
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	p = -1
	goto e
g:
	ar = Fn1781(m, l1, j, L, e+12)
	a = m.M
	if ar != -3 {
		goto y
	}
	n = 0
	o = -1
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	p = o
	goto e
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F != 20193232 {
		goto z
	}
	H = 17036955
	I = E
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	aq = Fn4103(m, I, H, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
z:
	ao = Fn2627(m, F, 20193232)
	a = m.M
	if ao != 0 {
		goto B
	}
	G = 17036996
C:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G
	I = ap
	goto A
B:
	G = 17036955
	goto C
y:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		N = 0
		n = N
		o = N
		goto d
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		n = k
		o = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	n = k
	o = O
	goto d
D:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8591(m, l+4, R, z)
	a = m.M
	r = Fn12722(m, 12)
	a = m.M
	if r == 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	aJ = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(r))) = aJ
	S = 19578056
	T = r
	goto l
s:
	i = c + 24
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto E
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11406(m, h+4)
	a = m.M
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
	goto v
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		ag = A
		goto F
	}
	af = A + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	ag = af
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	B = ag
	goto r
}
func Fn9500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, h, w, x, i, j, e, k, l, n, o, y, z, A, p int32
	var q, B, f, c, C, d, g, r, D, E, F, s, t, G, u int32
	var H, I, J, K, L int64
	v = m.G0
	b = v - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if x&32 != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[121]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = i + 1
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
f:
	e = Fn12723(m, 8)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if o == 0 {
		goto c
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 1 {
		goto h
	}
	f = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	if H == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto j
	}
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != 0 {
		Fn12726(m, g)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
	u = 0
k:
	m.G0 = b + 48
	return u
g:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2144(m, l1)
	a = m.M
	goto b
d:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn9226(m, b, b+44, z, A)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if q != 0 {
		goto b
	}
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = G
	goto k
i:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[110]))
	if !(E < F) {
		Fn8601(m, d)
		a = m.M
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
}
func Fn9548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, d, I, e, h, J, b, q, i, K, r, L, N, O, j, P int32
	var f, s, Q, k, l, R, c, t, n, S, u, T, U, V, g, o int32
	var v, p, W, X, Y, w, Z, aa, ab, x, y, ac, ad int32
	var z, ae, af, ag, ah, ai, aj, ak, al, am, A, B, an, ao, C, ap int64
	var aq, ar, as, at, au, av, aw, ax, D, E, F, G, ay, az int64
	H = m.G0
	d = H - 144
	m.G0 = d
	Fn8690(m, d, l1)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I != 1 {
		goto b
	}
	e = d + 72
	h = d + 8
	J = m.G0
	b = J - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19607546
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	z = 32
	q = 12
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4630))<<(uint(z)%64) | base.I64_extend_i32_u(b+q)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(z)%64) | base.I64_extend_i32_u(b+4)
	Fn8591(m, b+52, 16777372, b+64)
	a = m.M
	i = Fn12722(m, q)
	a = m.M
	if i != 0 {
		goto c
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 144
	return
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ac)
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ad)
	goto a
d:
	A = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	an = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn9551(m, d, l1)
	a = m.M
	f = base.I32_wrap_i64(B)
	s = base.I32_wrap_i64(A)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Q == 0 {
		goto e
	}
	k = d + 112
	l = d + 8
	R = m.G0
	c = R - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19607563
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	C = 32
	t = 12
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(int32(4630))<<(uint(C)%64) | base.I64_extend_i32_u(c+t)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(C)%64) | base.I64_extend_i32_u(c+4)
	Fn8591(m, c+52, 16777372, c+64)
	a = m.M
	n = Fn12722(m, t)
	a = m.M
	if n != 0 {
		goto f
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	ae = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(i))) = ae
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(r)
	L = Fn8991(m, b+16)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	N = Fn10264(m, b+64)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn1102(m, O, N)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	m.G0 = b + 96
	goto d
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(X)
	Y = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Y)
	if s == 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto h
	}
	m.T0[w].(func(*base.Module, int32))(m, j)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z == 0 {
		goto a
	}
	Fn12726(m, j)
	a = m.M
	goto a
i:
	g = l0 + 8
	o = d + 112
	D = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = D
	v = 19607588
	p = 2
	Fn9527(m, g, 19607604, 11, v, p, v, p, d, p)
	a = m.M
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(W)
	Fn9552(m, d)
	a = m.M
	goto a
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	ap = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(n))) = ap
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	T = Fn8991(m, c+16)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = at
	U = Fn10264(m, c+64)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn1102(m, V, U)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = ax
	m.G0 = c + 96
	goto i
g:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[110]))
	if !(aa < ab) {
		Fn8601(m, f)
		a = m.M
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
}
func Fn9561(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, b, l, O, P, Q, R, g, n, u, S, v, w, x, y, z int32
	var A, T, o, p, B, C, D, U, V, e, h, W, E, F, X, Y int32
	var q, r, Z, aa, G, ab, ac, ad, f, ae, af, ag, i, ah, ai, aj int32
	var ak, al, s, j, am, an, H, k, I, J, ao, d, ap, aq, K, ar int32
	var as, at, t, au, c int32
	var av, aw, L int64
	_, _ = S, ar
	N = m.G0
	b = N - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[110]))
	if l <= -1 {
		goto g
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = l + 1
	P = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if P == O {
		goto h
	}
	Q = 0
	R = m.G0
	g = R - 16
	m.G0 = g
	n = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if n == 1 {
		goto i
	}
	u = n
j:
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(u)
	if n != 1 {
		goto a
	}
	S = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(v)
	if v == w {
		goto k
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[113]))
	if y == x {
		goto l
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[114]))
	T = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, _consts[115])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[113])) = z
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(z)
	o = x
m:
	p = *(*int32)(unsafe.Add(a, uint32(A+o)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	D = o + 4
	if y<<2 != D {
		o = D
		goto m
	}
	if T == 0 {
		goto a
	}
	Fn12725(m, A)
	a = m.M
a:
	m.G0 = g + 16
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = V
n:
	if e == -1 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = base.B2i32(h == e)
	if h == e {
		goto p
	}
	E = h
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E
	if W == 0 {
		e = h
		goto n
	}
	F = 8
	Fn9562(m, b+F, l0+F)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X != 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < r {
		goto s
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aa, 16907809)
	a = m.M
	f = Z
b:
	if f == 0 {
		goto t
	}
	if Y != 0 {
		Fn12726(m, q)
		a = m.M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ae + -1
	K = f
u:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = as + -1
	m.G0 = b + 96
	return K
t:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	au = m.G0
	c = au - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	L = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(L)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(L)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G0
	t = at - 16
	m.G0 = t
	if l != -1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, t+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = Q
	goto j
l:
	U = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(U)
	goto a
k:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = 0
	goto u
y:
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(j+12)))
	Fn8567(m, s, ap, aq)
	a = m.M
	goto e
z:
	ao = m.G0
	d = ao - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if s != 0 {
		goto y
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	H = an + 88
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	if k == am {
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
	goto e
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ai + -1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aj != 1 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = al
	j = ak
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	af = Fn8815(m, b+76, 19766285, 24)
	a = m.M
	if af != 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	av = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	i = Fn12723(m, 12)
	a = m.M
	if i == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ah
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i))) = aw
	s = i
	j = 19765380
	goto f
p:
	E = e + 1
	goto q
s:
	if q != 0 {
		G = 0
		ab = Fn3050(m, q, r, 1, G, G)
		a = m.M
		f = ab
		goto b
	}
	if r == 0 {
		f = 20275416
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ad, 16907861)
	a = m.M
	f = ac
	goto b
x:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9563(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, b, l, O, P, Q, R, g, n, u, S, v, w, x, y, z int32
	var A, T, o, p, B, C, D, U, V, e, h, W, E, F, X, Y int32
	var q, r, Z, aa, G, ab, ac, ad, f, ae, af, ag, i, ah, ai, aj int32
	var ak, al, s, j, am, an, H, k, I, J, ao, d, ap, aq, K, ar int32
	var as, at, t, au, c int32
	var av, aw, L int64
	_, _ = S, ar
	N = m.G0
	b = N - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[110]))
	if l <= -1 {
		goto g
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = l + 1
	P = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if P == O {
		goto h
	}
	Q = 0
	R = m.G0
	g = R - 16
	m.G0 = g
	n = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if n == 1 {
		goto i
	}
	u = n
j:
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(u)
	if n != 1 {
		goto a
	}
	S = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(v)
	if v == w {
		goto k
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[113]))
	if y == x {
		goto l
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[114]))
	T = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, _consts[115])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[113])) = z
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(z)
	o = x
m:
	p = *(*int32)(unsafe.Add(a, uint32(A+o)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	D = o + 4
	if y<<2 != D {
		o = D
		goto m
	}
	if T == 0 {
		goto a
	}
	Fn12725(m, A)
	a = m.M
a:
	m.G0 = g + 16
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = V
n:
	if e == -1 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = base.B2i32(h == e)
	if h == e {
		goto p
	}
	E = h
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E
	if W == 0 {
		e = h
		goto n
	}
	F = 8
	Fn9562(m, b+F, l0+F)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X != 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < r {
		goto s
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aa, 16907809)
	a = m.M
	f = Z
b:
	if f == 0 {
		goto t
	}
	if Y != 0 {
		Fn12726(m, q)
		a = m.M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ae + -1
	K = f
u:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = as + -1
	m.G0 = b + 96
	return K
t:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	au = m.G0
	c = au - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	L = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(L)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(L)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G0
	t = at - 16
	m.G0 = t
	if l != -1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, t+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = Q
	goto j
l:
	U = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(U)
	goto a
k:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = 0
	goto u
y:
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(j+12)))
	Fn8567(m, s, ap, aq)
	a = m.M
	goto e
z:
	ao = m.G0
	d = ao - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if s != 0 {
		goto y
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	H = an + 88
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	if k == am {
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
	goto e
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ai + -1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aj != 1 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = al
	j = ak
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	af = Fn8815(m, b+76, 19766285, 24)
	a = m.M
	if af != 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	av = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	i = Fn12723(m, 12)
	a = m.M
	if i == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ah
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i))) = aw
	s = i
	j = 19765380
	goto f
p:
	E = e + 1
	goto q
s:
	if q != 0 {
		G = 0
		ab = Fn3050(m, q, r, 1, G, G)
		a = m.M
		f = ab
		goto b
	}
	if r == 0 {
		f = 20275416
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ad, 16907861)
	a = m.M
	f = ac
	goto b
x:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9798(m *base.Module, l0 int32) {
	a := m.M
	var i, G, j, H, k, l, I, n, J, K, o, L, N, p, b, as int32
	var O, P, c, q, Q, r, R, s, t, S, u, T, U, v, V, W int32
	var w, d, at, X, Y, Z, aa, au, e, x, ab, y, ac, z, A, ad int32
	var B, ae, af, C, ag, ah, ai, aj, av, ak, al, aw int32
	var ax, D, ay, am, an, f, az, E, aA, ao, ap, g, aB, F, aC, aq int64
	var ar, h int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if G == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)))
			ax = *(*int64)(unsafe.Add(a, uint32(j)))
			H = G
			k = j
			l = j + 8
			D = (ax ^ -1) & -9187201950435737472
			for {
				if D != 0 {
					o = k
					L = l
					f = D
				} else {
					I = k
					n = l
					for {
						J = n + 8
						K = I + -1088
						ay = *(*int64)(unsafe.Add(a, uint32(n)))
						am = -9187201950435737472
						an = ay & am
						if an == am {
							I = K
							n = J
							continue
						}
						break
						break
					}
					o = K
					L = J
					f = an ^ -9187201950435737472
				}
				N = 0
				p = o + (N-int32(uint32(base.I32_wrap_i64(base.I64_ctz(f)))>>3))*136
				b = *(*int32)(unsafe.Add(a, uint32(p+-136)))
				as = *(*int32)(unsafe.Add(a, _consts[110]))
				if N < as {
					O = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < O {
					} else {
						P = O + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = P
						if P != 0 {
						} else {
							Fn2144(m, b)
							a = m.M
						}
					}
				} else {
					Fn8601(m, b)
					a = m.M
				}
				c = p + -120
				q = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if q == 0 {
				} else {
					Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if Q == 0 {
					} else {
						r = *(*int32)(unsafe.Add(a, uint32(c)))
						az = *(*int64)(unsafe.Add(a, uint32(r)))
						R = Q
						s = r
						t = r + 8
						E = (az ^ -1) & -9187201950435737472
						for {
							if E != 0 {
								v = s
								V = t
								g = E
							} else {
								S = s
								u = t
								for {
									T = u + 8
									U = S + -1088
									aA = *(*int64)(unsafe.Add(a, uint32(u)))
									ao = -9187201950435737472
									ap = aA & ao
									if ap == ao {
										S = U
										u = T
										continue
									}
									break
									break
								}
								v = U
								V = T
								g = ap ^ -9187201950435737472
							}
							W = 0
							w = v + (W-int32(uint32(base.I32_wrap_i64(base.I64_ctz(g)))>>3))*136
							d = *(*int32)(unsafe.Add(a, uint32(w+-136)))
							at = *(*int32)(unsafe.Add(a, _consts[110]))
							if W < at {
								X = *(*int32)(unsafe.Add(a, uint32(d)))
								if 1073741823 < X {
								} else {
									Y = X + -1
									*(*int32)(unsafe.Add(a, uint32(d))) = Y
									if Y != 0 {
									} else {
										Fn2144(m, d)
										a = m.M
									}
								}
							} else {
								Fn8601(m, d)
								a = m.M
							}
							Fn9798(m, w+-120)
							a = m.M
							Fn9799(m, w+-72)
							a = m.M
							Z = R + -1
							if Z != 0 {
								R = Z
								s = v
								t = V
								E = (g + -1) & g
								continue
							}
							break
							break
						}
					}
					aa = q * 136
					if aa+q == -145 {
					} else {
						au = *(*int32)(unsafe.Add(a, uint32(c)))
						Fn12725(m, au-aa+-136)
						a = m.M
					}
				}
				e = p + -72
				x = *(*int32)(unsafe.Add(a, uint32(e)+4))
				if x == 0 {
				} else {
					ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
					if ab == 0 {
					} else {
						y = *(*int32)(unsafe.Add(a, uint32(e)))
						aB = *(*int64)(unsafe.Add(a, uint32(y)))
						ac = ab
						z = y
						A = y + 8
						F = (aB ^ -1) & -9187201950435737472
						for {
							if F != 0 {
								C = z
								ag = A
								h = F
							} else {
								ad = z
								B = A
								for {
									ae = B + 8
									af = ad + -1024
									aC = *(*int64)(unsafe.Add(a, uint32(B)))
									aq = -9187201950435737472
									ar = aC & aq
									if ar == aq {
										ad = af
										B = ae
										continue
									}
									break
									break
								}
								C = af
								ag = ae
								h = ar ^ -9187201950435737472
							}
							ah = C - base.I32_wrap_i64(base.I64_ctz(h))<<4&1920
							Fn9798(m, ah+-120)
							a = m.M
							Fn9799(m, ah+-72)
							a = m.M
							ai = ac + -1
							if ai != 0 {
								ac = ai
								z = C
								A = ag
								F = (h + -1) & h
								continue
							}
							break
							break
						}
					}
					aj = x << 7
					if aj+x == -137 {
					} else {
						av = *(*int32)(unsafe.Add(a, uint32(e)))
						Fn12725(m, av-aj+-128)
						a = m.M
					}
				}
				ak = H + -1
				if ak != 0 {
					H = ak
					k = o
					l = L
					D = (f + -1) & f
					continue
				}
				break
				break
			}
		}
		al = i * 136
		if al+i == -145 {
		} else {
			aw = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, aw-al+-136)
			a = m.M
		}
	}
	return
}
func Fn9799(m *base.Module, l0 int32) {
	a := m.M
	var h, E, i, F, j, k, G, l, H, I, n, J, K, b, o, L int32
	var p, N, q, r, O, s, P, Q, t, R, S, u, c, ao, T, U int32
	var V, W, ap, d, v, X, w, Y, x, y, Z, z, aa, ab, A, ac int32
	var ad, ae, af, aq, ag, ah, ar int32
	var as, B, at, ai, aj, e, au, C, av, ak, al, f, aw, D, ax, am int64
	var an, g int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if E == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			as = *(*int64)(unsafe.Add(a, uint32(i)))
			F = E
			j = i
			k = i + 8
			B = (as ^ -1) & -9187201950435737472
			for {
				if B != 0 {
					n = j
					J = k
					e = B
				} else {
					G = j
					l = k
					for {
						H = l + 8
						I = G + -1024
						at = *(*int64)(unsafe.Add(a, uint32(l)))
						ai = -9187201950435737472
						aj = at & ai
						if aj == ai {
							G = I
							l = H
							continue
						}
						break
						break
					}
					n = I
					J = H
					e = aj ^ -9187201950435737472
				}
				K = n - base.I32_wrap_i64(base.I64_ctz(e))<<4&1920
				b = K + -120
				o = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if o == 0 {
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(b)+12))
					if L == 0 {
					} else {
						p = *(*int32)(unsafe.Add(a, uint32(b)))
						au = *(*int64)(unsafe.Add(a, uint32(p)))
						N = L
						q = p
						r = p + 8
						C = (au ^ -1) & -9187201950435737472
						for {
							if C != 0 {
								t = q
								R = r
								f = C
							} else {
								O = q
								s = r
								for {
									P = s + 8
									Q = O + -1088
									av = *(*int64)(unsafe.Add(a, uint32(s)))
									ak = -9187201950435737472
									al = av & ak
									if al == ak {
										O = Q
										s = P
										continue
									}
									break
									break
								}
								t = Q
								R = P
								f = al ^ -9187201950435737472
							}
							S = 0
							u = t + (S-int32(uint32(base.I32_wrap_i64(base.I64_ctz(f)))>>3))*136
							c = *(*int32)(unsafe.Add(a, uint32(u+-136)))
							ao = *(*int32)(unsafe.Add(a, _consts[110]))
							if S < ao {
								T = *(*int32)(unsafe.Add(a, uint32(c)))
								if 1073741823 < T {
								} else {
									U = T + -1
									*(*int32)(unsafe.Add(a, uint32(c))) = U
									if U != 0 {
									} else {
										Fn2144(m, c)
										a = m.M
									}
								}
							} else {
								Fn8601(m, c)
								a = m.M
							}
							Fn9798(m, u+-120)
							a = m.M
							Fn9799(m, u+-72)
							a = m.M
							V = N + -1
							if V != 0 {
								N = V
								q = t
								r = R
								C = (f + -1) & f
								continue
							}
							break
							break
						}
					}
					W = o * 136
					if W+o == -145 {
					} else {
						ap = *(*int32)(unsafe.Add(a, uint32(b)))
						Fn12725(m, ap-W+-136)
						a = m.M
					}
				}
				d = K + -72
				v = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if v == 0 {
				} else {
					X = *(*int32)(unsafe.Add(a, uint32(d)+12))
					if X == 0 {
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(d)))
						aw = *(*int64)(unsafe.Add(a, uint32(w)))
						Y = X
						x = w
						y = w + 8
						D = (aw ^ -1) & -9187201950435737472
						for {
							if D != 0 {
								A = x
								ac = y
								g = D
							} else {
								Z = x
								z = y
								for {
									aa = z + 8
									ab = Z + -1024
									ax = *(*int64)(unsafe.Add(a, uint32(z)))
									am = -9187201950435737472
									an = ax & am
									if an == am {
										Z = ab
										z = aa
										continue
									}
									break
									break
								}
								A = ab
								ac = aa
								g = an ^ -9187201950435737472
							}
							ad = A - base.I32_wrap_i64(base.I64_ctz(g))<<4&1920
							Fn9798(m, ad+-120)
							a = m.M
							Fn9799(m, ad+-72)
							a = m.M
							ae = Y + -1
							if ae != 0 {
								Y = ae
								x = A
								y = ac
								D = (g + -1) & g
								continue
							}
							break
							break
						}
					}
					af = v << 7
					if af+v == -137 {
					} else {
						aq = *(*int32)(unsafe.Add(a, uint32(d)))
						Fn12725(m, aq-af+-128)
						a = m.M
					}
				}
				ag = F + -1
				if ag != 0 {
					F = ag
					j = n
					k = J
					B = (e + -1) & e
					continue
				}
				break
				break
			}
		}
		ah = h << 7
		if ah+h == -137 {
		} else {
			ar = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, ar-ah+-128)
			a = m.M
		}
	}
	return
}
func Fn9968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, p, h, q, r, i, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, e, H, I, J, K, L, N, c, j int32
	var O, k, l, n, d, P, Q, R, S, T, U, V, W, X, f int32
	var Y int64
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19776695, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if q != 0 {
		c = 1
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if r&128 != 0 {
			G = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630306, 3)
			a = m.M
			if G != 0 {
				c = 1
			} else {
				Y = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
				H = Fn9216(m, b+16, 19778194, 7)
				a = m.M
				if H != 0 {
					c = e
				} else {
					I = Fn9216(m, b+16, 19776222, 2)
					a = m.M
					if I != 0 {
						c = e
					} else {
						J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						L = Fn9162(m, J, K, b+16, 19630584)
						a = m.M
						if L != 0 {
							c = e
						} else {
							N = Fn9216(m, b+16, 19630309, 2)
							a = m.M
							c = N
						}
					}
				}
			}
		} else {
			i = 1
			s = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630303, 3)
			a = m.M
			if s != 0 {
				c = i
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(l1)))
				u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19778194, 7)
				a = m.M
				if w != 0 {
					c = i
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(l1)))
					y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					z = *(*int32)(unsafe.Add(a, uint32(y)+12))
					A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776222, 2)
					a = m.M
					if A != 0 {
						c = i
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						D = *(*int32)(unsafe.Add(a, uint32(l1)))
						E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						F = Fn9162(m, B, C, D, E)
						a = m.M
						c = F
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	O = Fn8678(m, b+8, 19618522, 6, b+4, 4876)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	n = k | l
	if k != j {
		f = n
	} else {
		if l&1 != 0 {
			f = n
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
	m.G0 = b + 32
	return f & 1
}
func Fn9979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, f, g, i, t, u, v, j, w, k, x, y, z, A, l int32
	var B, C, D, E, F, G, c, n, e, o, p, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, d, q, h, U, V, W, X, r int32
	var Y, Z, aa, ab int64
	s = m.G0
	b = s - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				G = Fn9980(m, g, l1)
				a = m.M
				c = G
			} else {
				k = 1
				x = *(*int32)(unsafe.Add(a, uint32(l1)))
				y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19775650, k)
				a = m.M
				if A != 0 {
					c = k
				} else {
					Y = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b))) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					B = Fn9980(m, g, b+16)
					a = m.M
					if B != 0 {
						c = l
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+16))
						D = *(*int32)(unsafe.Add(a, uint32(b)+20))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						c = F
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			n = 12
			e = g + n
			o = f*n + -12
			p = c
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
							d = 1
						} else {
							P = Fn9980(m, e, l1)
							a = m.M
							d = P
						}
					} else {
						aa = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b))) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						J = Fn9980(m, e, b+16)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
							R = *(*int32)(unsafe.Add(a, uint32(b)+20))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							d = T
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				q = o + -12
				if q != 0 {
					e = e + 12
					o = q
					p = d
					continue
				}
				break
				break
			}
			h = d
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
	m.G0 = b + 32
	return r
}
func Fn9983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, b, L, az, d, h, l, i, N, O, P, n, Q, R, S, T int32
	var U, aA, aB, V, o, f, W, X, Y, Z, aC, p, q, aa, aD, r int32
	var ab, aE, aF, s, t, aG, u, ac, ad, aH, aI, v, w, aJ, x, ae int32
	var af, aK, aL, aM, aN, aO, y, ag, aP, e, j, z, k, ah, ai, aj int32
	var A, ak, al, am, an, ao, aQ, aR, ap, B, g, aq, ar, as, at, aS int32
	var C, D, au, aT, E, av, aU, aV, F, G, aW, H, aw, aX, aY, I int32
	var J, aZ, K, ax, a0, c int32
	ay = m.G0
	b = ay - 16
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto c
	}
	if L&67108864 != 0 {
		goto d
	}
	az = m.G0
	d = az - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(h) < 1000 {
		o = 10
		f = h
		goto e
	}
	l = 10
	i = h
f:
	N = d + 6 + l
	O = -4
	P = 10000
	n = base.I32_div_u_s(i, P)
	Q = i - n*P
	R = 65535
	S = 100
	T = base.I32_div_u_s(Q&R, S)
	U = 1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(N+O))) = uint16(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32((Q-T*S)&R<<(uint(U)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(N+-2))) = uint16(aB)
	V = l + O
	if 9999999 < uint32(i) {
		l = V
		i = n
		goto f
	}
	o = V
	f = n
e:
	if 9 < uint32(f) {
		goto g
	}
	p = f
	q = o
h:
	if h == 0 {
		goto i
	}
	if p == 0 {
		r = q
		goto j
	}
i:
	aa = q + -1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(d+6+aa))) = uint8(aD)
	r = aa
j:
	ab = 1
	aE = Fn9165(m, l1, ab, ab, 0, d+6+r, 10-r)
	a = m.M
	m.G0 = d + 16
	if aE == 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aL, 20105224, 2)
	a = m.M
	if aO == 0 {
		goto k
	}
	c = 1
	goto a
d:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 9
	w = aI
l:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+v+-2))) = uint8(aJ)
	x = v + -1
	ae = int32(uint32(w) >> 4)
	if ae != 0 {
		v = x
		w = ae
		goto l
	}
	af = 1
	aK = Fn9165(m, l1, af, 20106596, 2, b+8+x+-1, 9-x)
	a = m.M
	if aK != 0 {
		c = af
		goto a
	}
	goto b
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 9
	t = aF
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(aG)
	u = s + -1
	ac = int32(uint32(t) >> 4)
	if ac != 0 {
		s = u
		t = ac
		goto m
	}
	ad = 1
	aH = Fn9165(m, l1, ad, 20106596, 2, b+8+u+-1, 9-u)
	a = m.M
	if aH == 0 {
		goto b
	}
	c = ad
	goto a
g:
	W = o + -2
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(f&X, Y)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32((f-Z*Y)&X<<1)+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+W))) = uint16(aC)
	p = Z
	q = W
	goto h
k:
	y = l0 + 4
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag&33554432 != 0 {
		goto n
	}
	if ag&67108864 != 0 {
		goto o
	}
	aP = m.G0
	e = aP - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(j) < 1000 {
		B = 10
		g = j
		goto p
	}
	z = 10
	k = j
q:
	ah = e + 6 + z
	ai = -4
	aj = 10000
	A = base.I32_div_u_s(k, aj)
	ak = k - A*aj
	al = 65535
	am = 100
	an = base.I32_div_u_s(ak&al, am)
	ao = 1
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(an<<(uint(ao)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(ah+ai))) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((ak-an*am)&al<<(uint(ao)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(ah+-2))) = uint16(aR)
	ap = z + ai
	if 9999999 < uint32(k) {
		z = ap
		k = A
		goto q
	}
	B = ap
	g = A
p:
	if 9 < uint32(g) {
		goto r
	}
	C = g
	D = B
s:
	if j == 0 {
		goto t
	}
	if C == 0 {
		E = D
		goto u
	}
t:
	au = D + -1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(e+6+au))) = uint8(aT)
	E = au
u:
	av = 1
	aU = Fn9165(m, l1, av, av, 0, e+6+E, 10-E)
	a = m.M
	m.G0 = e + 16
	c = aU
	goto a
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	I = 9
	J = aY
v:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+I+-2))) = uint8(aZ)
	K = I + -1
	ax = int32(uint32(J) >> 4)
	if ax != 0 {
		I = K
		J = ax
		goto v
	}
	a0 = Fn9165(m, l1, 1, 20106596, 2, b+8+K+-1, 9-K)
	a = m.M
	c = a0
	goto a
n:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	F = 9
	G = aV
w:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+F+-2))) = uint8(aW)
	H = F + -1
	aw = int32(uint32(G) >> 4)
	if aw != 0 {
		F = H
		G = aw
		goto w
	}
	aX = Fn9165(m, l1, 1, 20106596, 2, b+8+H+-1, 9-H)
	a = m.M
	c = aX
	goto a
r:
	aq = B + -2
	ar = 65535
	as = 100
	at = base.I32_div_u_s(g&ar, as)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32((g-at*as)&ar<<1)+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+aq))) = uint16(aS)
	C = at
	D = aq
	goto s
}
func Fn10009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, P, b, Q, R, r, S, T, g, s, t, U, V, W, X, u int32
	var e, Y, v, w, Z, c, x, h, aa, i, ab, ac, ad, ae, j, af int32
	var ag, y, z, A, ah, o, f, ai, B, aj, d, C, k, ak, l, al int32
	var am, an, ao, n, ap, aq, D, E, F, ar, as, p, at, au, G, H int32
	var av, aw, ax, ay, I, J, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, q, K, L, N int64
	_ = O
	O = 0
	P = m.G0
	b = P - 176
	m.G0 = b
	aB = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aB
	Q = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if Q == 2 {
		u = 20506260
		goto g
	}
	R = 20506256
	r = b + 128
	S = 0
	T = m.G0
	g = T - 32
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = S
	t = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	aC = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aC
	V = *(*int32)(unsafe.Add(a, _consts[134]))
	if V != 2 {
		goto h
	}
	Fn4273(m, t)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = s
	X = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if X == W {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = g + 32
	u = 20506260
g:
	e = b + 128
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = 0
	Z = m.G0
	c = Z - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	x = Fn1799(m, Y, v, c+44)
	a = m.M
	if x < w {
		goto i
	}
	if x == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, h)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 0 {
		goto k
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	y = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
a:
	m.G0 = c + 96
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if ah != 1 {
		goto m
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
n:
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	K = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	m.G0 = b + 176
	return
h:
	Fn8670(m, R, g+8)
	a = m.M
	goto c
o:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ag)
	y = 0
	goto l
j:
	af = 512
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(af)
	goto a
i:
	i = Fn4125(m)
	a = m.M
	if i == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[116]))
	if ac == 2 {
		goto q
	}
	Fn8564(m, c+95)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, _consts[117]))
	if ab == ad {
		goto o
	}
	Fn8565(m, c+56, i)
	a = m.M
r:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ae)
	j = c + 56
	aH = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aK
	goto a
p:
	Fn8566(m, c+56)
	a = m.M
	goto r
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if l2 == 0 {
		p = o
		goto e
	}
	if o&255 != 2 {
		p = o
		goto e
	}
	f = b + 88
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = 0
	aj = m.G0
	d = aj - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	C = Fn1799(m, ai, v, d+44)
	a = m.M
	if C < B {
		goto s
	}
	if C == 0 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, k)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ak == 0 {
		goto u
	}
	aP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aS
	D = 1
v:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	m.G0 = d + 96
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ar != 0 {
		goto n
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	p = as
e:
	if p&1 != 0 {
		goto w
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if at == 3 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 20504264
	Fn9434(m, 20504268, b+128)
	a = m.M
x:
	au = 0
	G = *(*int32)(unsafe.Add(a, _consts[138]))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	if H < au {
		goto f
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	aw = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	goto d
y:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aq)
	D = 0
	goto v
t:
	ap = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ap)
	goto b
s:
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, _consts[116]))
	if am == 2 {
		goto A
	}
	Fn8564(m, d+95)
	a = m.M
A:
	an = *(*int32)(unsafe.Add(a, _consts[117]))
	if al == an {
		goto y
	}
	Fn8565(m, d+56, l)
	a = m.M
B:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ao)
	n = d + 56
	aT = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aW
	goto b
z:
	Fn8566(m, d+56)
	a = m.M
	goto B
f:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if ax == 3 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 20504272
	Fn9434(m, 20504276, b+128)
	a = m.M
C:
	ay = 0
	I = *(*int32)(unsafe.Add(a, _consts[136]))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J < ay {
		goto f
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	aA = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	goto d
}
func Fn10055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, P, b, Q, R, r, S, T, g, s, t, U, V, W, X, u int32
	var e, Y, v, w, Z, c, x, h, aa, i, ab, ac, ad, ae, j, af int32
	var ag, y, z, A, ah, o, f, ai, B, aj, d, C, k, ak, l, al int32
	var am, an, ao, n, ap, aq, D, E, F, ar, as, p, at, au, G, H int32
	var av, aw, ax, ay, I, J, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, q, K, L, N int64
	_ = O
	O = 0
	P = m.G0
	b = P - 176
	m.G0 = b
	aB = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aB
	Q = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if Q == 2 {
		u = 20506260
		goto g
	}
	R = 20506256
	r = b + 128
	S = 0
	T = m.G0
	g = T - 32
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = S
	t = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	aC = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aC
	V = *(*int32)(unsafe.Add(a, _consts[134]))
	if V != 2 {
		goto h
	}
	Fn4273(m, t)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = s
	X = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if X == W {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = g + 32
	u = 20506260
g:
	e = b + 128
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = 0
	Z = m.G0
	c = Z - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	x = Fn1799(m, Y, v, c+44)
	a = m.M
	if x < w {
		goto i
	}
	if x == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, h)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 0 {
		goto k
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	y = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
a:
	m.G0 = c + 96
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if ah != 1 {
		goto m
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
n:
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	K = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	m.G0 = b + 176
	return
h:
	Fn8670(m, R, g+8)
	a = m.M
	goto c
o:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ag)
	y = 0
	goto l
j:
	af = 512
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(af)
	goto a
i:
	i = Fn4125(m)
	a = m.M
	if i == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[116]))
	if ac == 2 {
		goto q
	}
	Fn8564(m, c+95)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, _consts[117]))
	if ab == ad {
		goto o
	}
	Fn8565(m, c+56, i)
	a = m.M
r:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ae)
	j = c + 56
	aH = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aK
	goto a
p:
	Fn8566(m, c+56)
	a = m.M
	goto r
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if l2 == 0 {
		p = o
		goto e
	}
	if o&255 != 2 {
		p = o
		goto e
	}
	f = b + 88
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = 0
	aj = m.G0
	d = aj - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	C = Fn1799(m, ai, v, d+44)
	a = m.M
	if C < B {
		goto s
	}
	if C == 0 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, k)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ak == 0 {
		goto u
	}
	aP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aS
	D = 1
v:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	m.G0 = d + 96
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ar != 0 {
		goto n
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	p = as
e:
	if p&1 != 0 {
		goto w
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if at == 3 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 20504360
	Fn9434(m, 20504364, b+128)
	a = m.M
x:
	au = 0
	G = *(*int32)(unsafe.Add(a, _consts[142]))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	if H < au {
		goto f
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	aw = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	goto d
y:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aq)
	D = 0
	goto v
t:
	ap = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ap)
	goto b
s:
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, _consts[116]))
	if am == 2 {
		goto A
	}
	Fn8564(m, d+95)
	a = m.M
A:
	an = *(*int32)(unsafe.Add(a, _consts[117]))
	if al == an {
		goto y
	}
	Fn8565(m, d+56, l)
	a = m.M
B:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ao)
	n = d + 56
	aT = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aW
	goto b
z:
	Fn8566(m, d+56)
	a = m.M
	goto B
f:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if ax == 3 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 20504368
	Fn9434(m, 20504372, b+128)
	a = m.M
C:
	ay = 0
	I = *(*int32)(unsafe.Add(a, _consts[140]))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J < ay {
		goto f
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	aA = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	goto d
}
func Fn10105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, ad, b, ae, af, y, ag, ah, d, z, A, ai, aj, ak, al, B int32
	var j, v, w, am, e, x, an, ao, ap, C, D, f, aq, E, F, ar int32
	var G, as, H, I, at, J, K, L, au, k, N, O, P, o, p, q int32
	var g, av, Q, R, aw, ax, S, r, ay, az, aA, aB, h, T, U, aC int32
	var aD, aE, aF, s, V, aG, W, c, aH, i, t, X, u, l, aI, Y int32
	var n, Z, aa, ab int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	_, _ = ac, at
	ac = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	aJ = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aJ
	ae = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 95
	if ae == 2 {
		B = 20507060
		goto k
	}
	af = 20507056
	y = b + 8
	ag = 0
	ah = m.G0
	d = ah - 32
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ag
	A = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	ai = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	aK = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aK
	aj = *(*int32)(unsafe.Add(a, _consts[144]))
	if aj != 2 {
		goto l
	}
	Fn4273(m, A)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = z
	al = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if al == ak {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = d + 32
	B = 20507060
k:
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	w = b + 8
	am = m.G0
	e = am - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if x == 20193232 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if an&536870912 != 0 {
		goto c
	}
	ao = Fn2627(m, x, 20193232)
	a = m.M
	if ao != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	q = -1
g:
	m.G0 = e + 16
	if q < 0 {
		goto m
	}
	if q == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn9804(m, b+8, b, l2, l3)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av == 0 {
		goto o
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R == 0 {
		goto h
	}
a:
	m.G0 = b + 96
	return
l:
	Fn8670(m, af, d+8)
	a = m.M
	goto f
p:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2144(m, g)
	a = m.M
	goto a
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aI != 42 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + -1
	if Y != 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn9752(m, n+8)
	a = m.M
	if n == -1 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Z + -1
	if Z != 1 {
		goto b
	}
	Fn12725(m, n)
	a = m.M
b:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto a
	}
	goto h
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
m:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	S = ax + 88
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aw
	if r == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, _consts[116]))
	if az == 2 {
		goto s
	}
	aA = 0
	aB = m.G0
	h = aB - 16
	m.G0 = h
	T = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aA
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 95
	aC = *(*int32)(unsafe.Add(a, _consts[116]))
	if aC != 2 {
		goto t
	}
	Fn4273(m, U)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = T
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aE == aD {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = h + 16
s:
	aF = *(*int32)(unsafe.Add(a, _consts[117]))
	if ay == aF {
		goto p
	}
	s = b + 56
	V = 0
	aG = m.G0
	W = 48
	c = aG - W
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(V)
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aH)
	Fn11411(m, c+36, c+47)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = aS
	m.G0 = c + W
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = b + 56
	aT = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	goto a
c:
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ap != 20225472 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if C != -1 {
		L = C
		goto j
	}
v:
	D = Fn2165(m, j)
	a = m.M
	if D != -1 {
		L = D
		goto j
	}
	f = Fn4125(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if aq == E {
		goto w
	}
	Fn4105(m, f)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	q = -1
	goto g
j:
	au = Fn1781(m, v, j, L, e+12)
	a = m.M
	if au != -3 {
		goto x
	}
	o = 0
	p = -1
e:
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	q = p
	goto g
w:
	F = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if F != 20193232 {
		goto y
	}
	H = 17036955
	I = E
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	at = Fn4103(m, I, H, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
y:
	ar = Fn2627(m, F, 20193232)
	a = m.M
	if ar != 0 {
		goto A
	}
	G = 17036996
B:
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G
	I = as
	goto z
A:
	G = 17036955
	goto B
x:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		N = 0
		o = N
		p = N
		goto e
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		o = k
		p = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	o = k
	p = O
	goto e
r:
	i = b + 56
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto C
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11406(m, h+4)
	a = m.M
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(X)
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto b
}
func Fn10219(m *base.Module, l0 int32) {
	a := m.M
	var E, b, e, n, F, f, g, k, h, t, o, d, u, v, p, G int32
	var H, j, w, x, y, q, r, z, s, A, l, I, i, B, C, J int32
	var c int32
	var D int64
	E = m.G0
	b = E - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < 2 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = n
	g = F
	k = base.I32_clz(n)
	h = e
j:
	t = 32 - k
	o = int32(1) << (uint(t) % 32)
	if uint32(o) < uint32(f) {
		goto k
	}
	if f == 0 {
		goto l
	}
	if o == h {
		goto b
	}
	if 134217727 < uint32(f) {
		goto m
	}
	d = int32(12) << (uint(t) % 32)
	if uint32(e) < 2 {
		goto n
	}
	if uint32(h) <= 178956970 {
		goto o
	}
m:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h * 12
	C = 8
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19575720
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + C
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(D)%64) | base.I64_extend_i32_u(c+C)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(D)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
q:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if 178956971 <= uint32(h) {
		goto p
	}
	Fn12726(m, g)
	a = m.M
	goto b
k:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	I = m.G0
	i = I - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = e
	g = l0 + 4
	k = base.I32_clz(e)
	h = 1
	goto j
l:
	if 2 <= uint32(e) {
		goto q
	}
	goto b
a:
	Fn11121(m, d, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
o:
	if 2 < uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		y = 28
		goto d
	}
	if uint32(d) <= 4294967228 {
		goto s
	}
	q = 48
e:
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto a
	}
	z = h * 12
	if uint32(z) < uint32(d) {
		goto t
	}
	s = d
u:
	if s == 0 {
		goto v
	}
	base.MemoryCopy(m, r, g, s)
v:
	Fn12726(m, g)
	a = m.M
	l = r
	goto c
n:
	if 2 < uint32(k) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		v = 28
		goto f
	}
	if uint32(d) <= 4294967228 {
		goto x
	}
	p = 48
g:
	if p != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = G
y:
	if j == 0 {
		goto a
	}
	w = f * 12
	if w == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, g, w)
	l = j
	goto c
w:
	H = Fn12723(m, d)
	a = m.M
	j = H
	goto y
f:
	p = v
	goto g
z:
	if u != 0 {
		goto A
	}
	p = 48
	goto g
x:
	u = Fn12731(m, 16, d)
	a = m.M
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = u
	v = 0
	goto f
r:
	A = Fn12728(m, g, d)
	a = m.M
	if A == 0 {
		goto a
	}
	l = A
	goto c
d:
	q = y
	goto e
B:
	if x != 0 {
		goto C
	}
	q = 48
	goto e
s:
	x = Fn12731(m, 16, d)
	a = m.M
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	y = 0
	goto d
t:
	s = z
	goto u
}
func Fn10468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, f, p, q, d, e, i, H, I, g, r, J, c int32
	var j, s, k, t, K, u, l, n, L, N, O, P, Q, o, v, w int32
	var x, R, y, h, S, T, z, U, A, B, C, D int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	E = m.G0
	b = E - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	Fn10486(m, b+88, b+48)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 2 {
		goto d
	}
	f = Fn12723(m, 288)
	a = m.M
	if f == 0 {
		goto e
	}
	p = 72
	base.MemoryCopy(m, f, b+88, p)
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	d = q
	e = f
	i = p
f:
	Fn10486(m, b+184, b+160)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if H == 2 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d != I {
		o = e
		goto b
	}
	g = b + 76
	r = 1
	J = m.G0
	c = J - 16
	m.G0 = c
	j = r + d
	if uint32(r) <= uint32(j) {
		goto h
	}
	s = 0
	Fn8633(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8571(m, 4, 288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto i
	}
	A = 0
	B = A
	C = 4
	D = A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == -1 {
		B = d
		C = e
		D = x
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	y = d
	h = e + 20
j:
	S = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(h)))
		Fn12726(m, T)
		a = m.M
	}
	z = y + -1
	if z != 0 {
		y = z
		h = h + 72
		goto j
	}
	if x == 0 {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	goto a
b:
	v = 72
	base.MemoryCopy(m, o+i, b+184, v)
	w = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	d = w
	e = o
	i = i + v
	goto f
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Q
	goto b
h:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto l
	}
	l = j
m:
	if uint32(l) < uint32(k) {
		goto n
	}
	n = l
o:
	Fn8635(m, c+k, t, K, n, 4, 72)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l = u
	goto m
n:
	n = k
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	m.G0 = c + 16
	goto k
}
func Fn10509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, x, y, z, P, Q, A, R, B, e, l, n, c, C, D int32
	var S, T, g, U, h, i, o, E, d, F, V, p, q, r, s, G int32
	var t, H, I, W, J, K, X, j, u, Y, Z, k, aa, L, f, v int32
	var w int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, N, am float64
	O = m.G0
	b = O - 96
	m.G0 = b
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if x == 2 {
		goto j
	}
	y = x
k:
	Fn10583(m, b+8, l3, y&1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == -1 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*float64)(unsafe.Add(a, uint32(b)+24))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
b:
	m.G0 = b + 96
	return
j:
	y = l1
	goto k
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch R {
	default:
	case 1:
		goto m
	case 2:
		B = A
		goto d
	}
e:
	N = *(*float64)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l2&1 == 0 {
		goto n
	}
	if l&1 != 0 {
		w = e
		goto c
	}
o:
	X = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	if u == X {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146]))) = Z + -1
	f = u
f:
	Fn2197(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = N
	v = f
q:
	if v != 0 {
		w = v
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(B)
	goto e
m:
	if A&255 != 0 {
		goto e
	}
	B = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto b
n:
	if l&1 != 0 {
		goto r
	}
	if uint64(base.I64_reinterpret_f64(N)<<1) < 18437736874454810624 {
		goto o
	}
s:
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto t
	}
	c = b + 80
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C < 0 {
		goto u
	}
	D = 3
v:
	switch D {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	I = b + 8
	Fn10560(m, I, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	W = 0
	ag = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	base.MemoryCopy(m, n, I, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if l == W {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
r:
	ae = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(ae<<1) <= 18437736874454810623 {
		w = e
		goto c
	}
	goto s
t:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	goto a
g:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8633(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	if H < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	goto a
B:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
	if 0 <= G {
		goto D
	}
	goto g
A:
	E = -1
	d = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if V != E {
		goto G
	}
	q = F
	r = E
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	am = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = am
	goto a
y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g != 0 {
		goto H
	}
	o = 4
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(S)
	goto a
u:
	D = C ^ -2147483648
	goto v
H:
	U = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = g << 2
	i = Fn12722(m, h)
	a = m.M
	if i == 0 {
		goto F
	}
	if h == 0 {
		o = i
		goto i
	}
	base.MemoryCopy(m, i, U, h)
	o = i
	goto i
G:
	if d == 0 {
		q = 1
		r = 0
		goto h
	}
	p = Fn12722(m, d)
	a = m.M
	if p == 0 {
		goto E
	}
	if d == 0 {
		goto I
	}
	base.MemoryCopy(m, p, F, d)
I:
	q = p
	r = d
	goto h
p:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		aa = Fn4137(m)
		a = m.M
		v = aa
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20182860
	L = *(*int32)(unsafe.Add(a, _consts[152]))
	if 1073741823 < L {
		f = k
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = L + 1
	f = k
	goto f
}
func Fn10603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, s, c, O, P, ak, al, i, am, j, k, t, Q, f, R int32
	var an, u, v, w, x, S, y, T, U, ao, z, d, V, W, ap, aq int32
	var l, ar, n, o, A, X, g, Y, as, B, C, D, E, Z, F, aa int32
	var ab, at, G, e, ac, ad, au, av, p, aw, q, r, H, ae, h, af int32
	var ax, I, J, K, L, ag, N, ah, ai int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN float64
	_, _ = ao, at
	aj = m.G0
	b = aj - 96
	m.G0 = b
	if l1 == 2 {
		goto o
	}
	if l3&1 == 0 {
		goto p
	}
	if l1 != 1 {
		goto e
	}
	if l2 != l4 {
		goto q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
d:
	m.G0 = b + 96
	return
r:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11121(m, 72, 8)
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
q:
	G = Fn12723(m, 72)
	a = m.M
	if G == 0 {
		goto r
	}
	e = b + 80
	ac = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ac < 0 {
		goto u
	}
	ad = 3
v:
	switch ad {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
a:
	ai = b + 8
	Fn10560(m, ai, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2147483728
	base.MemoryCopy(m, G, ai, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
p:
	z = Fn12723(m, 72)
	a = m.M
	if z == 0 {
		goto s
	}
	d = b + 80
	V = *(*int32)(unsafe.Add(a, uint32(l5)))
	if V < 0 {
		goto D
	}
	W = 3
E:
	switch W {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
b:
	ab = b + 8
	Fn10560(m, ab, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	at = 0
	aF = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	base.MemoryCopy(m, z, ab, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
o:
	if l3 != 1 {
		goto e
	}
	s = Fn12723(m, 72)
	a = m.M
	if s == 0 {
		goto t
	}
	c = b + 80
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	if O < 0 {
		goto M
	}
	P = 3
N:
	switch P {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
c:
	U = b + 8
	Fn10560(m, U, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	ao = 0
	az = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	base.MemoryCopy(m, s, U, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	goto c
f:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8633(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	y = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
	if T < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	goto c
T:
	x = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	if 0 <= S {
		goto V
	}
	goto f
S:
	Q = -1
	f = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if an != Q {
		goto Y
	}
	v = R
	w = Q
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	aL = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aL
	goto c
Q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	i = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if i != 0 {
		goto Z
	}
	t = 4
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ak)
	goto c
M:
	P = O ^ -2147483648
	goto N
Z:
	am = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	j = i << 2
	k = Fn12722(m, j)
	a = m.M
	if k == 0 {
		goto X
	}
	if j == 0 {
		t = k
		goto h
	}
	base.MemoryCopy(m, k, am, j)
	t = k
	goto h
Y:
	if f == 0 {
		v = 1
		w = 0
		goto g
	}
	u = Fn12722(m, f)
	a = m.M
	if u == 0 {
		goto W
	}
	if f == 0 {
		goto aa
	}
	base.MemoryCopy(m, u, R, f)
aa:
	v = u
	w = f
	goto g
ab:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	goto b
i:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8633(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8633(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	F = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
	if aa < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	goto b
K:
	E = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
	if 0 <= Z {
		goto ab
	}
	goto i
J:
	X = -1
	g = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if as != X {
		goto ae
	}
	C = Y
	D = X
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	aM = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aM
	goto b
H:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if l != 0 {
		goto af
	}
	A = 4
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aE
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ap)
	goto b
D:
	W = V ^ -2147483648
	goto E
af:
	ar = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	n = l << 2
	o = Fn12722(m, n)
	a = m.M
	if o == 0 {
		goto ad
	}
	if n == 0 {
		A = o
		goto k
	}
	base.MemoryCopy(m, o, ar, n)
	A = o
	goto k
ae:
	if g == 0 {
		C = 1
		D = 0
		goto j
	}
	B = Fn12722(m, g)
	a = m.M
	if B == 0 {
		goto ac
	}
	if g == 0 {
		goto ag
	}
	base.MemoryCopy(m, B, Y, g)
ag:
	C = B
	D = g
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	goto a
l:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8633(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	N = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
	if ah < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	goto a
B:
	L = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
	if 0 <= ag {
		goto ah
	}
	goto l
A:
	ae = -1
	h = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if ax != ae {
		goto ak
	}
	J = af
	K = ae
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	aN = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aN
	goto a
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	p = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if p != 0 {
		goto al
	}
	H = 4
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aK
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(au)
	goto a
u:
	ad = ac ^ -2147483648
	goto v
al:
	aw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	q = p << 2
	r = Fn12722(m, q)
	a = m.M
	if r == 0 {
		goto aj
	}
	if q == 0 {
		H = r
		goto n
	}
	base.MemoryCopy(m, r, aw, q)
	H = r
	goto n
ak:
	if h == 0 {
		J = 1
		K = 0
		goto m
	}
	I = Fn12722(m, h)
	a = m.M
	if I == 0 {
		goto ai
	}
	if h == 0 {
		goto am
	}
	base.MemoryCopy(m, I, af, h)
am:
	J = I
	K = h
	goto m
}
func Fn10610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, f, p, q, d, e, i, H, I, g, r, J, c int32
	var j, s, k, t, K, u, l, n, L, N, O, P, Q, o, v, w int32
	var x, R, y, h, S, T, z, U, A, B, C, D int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	E = m.G0
	b = E - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	Fn10611(m, b+88, b+48)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 2 {
		goto d
	}
	f = Fn12723(m, 288)
	a = m.M
	if f == 0 {
		goto e
	}
	p = 72
	base.MemoryCopy(m, f, b+88, p)
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	d = q
	e = f
	i = p
f:
	Fn10611(m, b+184, b+160)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if H == 2 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d != I {
		o = e
		goto b
	}
	g = b + 76
	r = 1
	J = m.G0
	c = J - 16
	m.G0 = c
	j = r + d
	if uint32(r) <= uint32(j) {
		goto h
	}
	s = 0
	Fn8633(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8571(m, 4, 288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto i
	}
	A = 0
	B = A
	C = 4
	D = A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == -1 {
		B = d
		C = e
		D = x
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	y = d
	h = e + 20
j:
	S = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(h)))
		Fn12726(m, T)
		a = m.M
	}
	z = y + -1
	if z != 0 {
		y = z
		h = h + 72
		goto j
	}
	if x == 0 {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	goto a
b:
	v = 72
	base.MemoryCopy(m, o+i, b+184, v)
	w = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	d = w
	e = o
	i = i + v
	goto f
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Q
	goto b
h:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto l
	}
	l = j
m:
	if uint32(l) < uint32(k) {
		goto n
	}
	n = l
o:
	Fn8635(m, c+k, t, K, n, 4, 72)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l = u
	goto m
n:
	n = k
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	m.G0 = c + 16
	goto k
}
func Fn10740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, f, g, V, y, j, k, l, z, n, A, W, B, C, D int32
	var e, E, F, o, X, Y, Z, d, p, G, aa, H, q, ab, ac, ad int32
	var ae, I, af, ag, c, ah, J, K, L, h, i, N, r, O, P, s int32
	var t, u, v int32
	var w, Q, R, ai, aj, ak, x, S, al, am, T, an int64
	U = m.G0
	b = U - 16
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if uint32(l2) < 65536 {
		goto d
	}
	if f == 0 {
		goto a
	}
	w = base.I64_extend_i32_u(l2)
	j = f << 2
	k = j + -4
	if k != 0 {
		goto e
	}
	F = g + j
	S = 0
f:
	al = int64(*(*uint32)(unsafe.Add(a, uint32(F+-4))))
	am = base.I64_rem_u_s(S<<32|al, w)
	T = am
g:
	o = base.I32_wrap_i64(T)
h:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	an = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	if o != 0 {
		goto i
	}
	J = X
	K = 4
j:
	L = J
	h = 0
	i = K
	N = 1
k:
	if V != 0 {
		Fn12726(m, g)
		a = m.M
	}
	r = 1
	if y&255 == r {
		goto l
	}
	s = L
	t = h
	u = N
	v = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	m.G0 = b + 16
	return
a:
	J = 0
	K = 4
	goto j
c:
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19762028
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19599624
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = (int32(uint32(k)>>2) + 1) & 2147483646
	e = g + j + -8
	Q = 0
m:
	R = 32
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(e+4))))
	aj = base.I64_rem_u_s(Q<<(uint(R)%64)|ai, w)
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	x = base.I64_rem_u_s(aj<<(uint(R)%64)|ak, w)
	E = D + -2
	if E != 0 {
		D = E
		e = e + -8
		Q = x
		goto m
	}
	if k&4 != 0 {
		T = x
		goto g
	}
	F = e
	S = x
	goto f
d:
	if f == 0 {
		goto a
	}
	l = f << 2
	z = 0
n:
	n = 16
	A = *(*int32)(unsafe.Add(a, uint32(g+-4+l)))
	W = base.I32_rem_u_s(z<<(uint(n)%32)|int32(uint32(A)>>(uint(n)%32)), l2)
	B = base.I32_rem_u_s(W<<(uint(n)%32)|A&65535, l2)
	C = l + -4
	if C != 0 {
		l = C
		z = B
		goto n
	}
	o = B
	goto h
i:
	Z = m.G0
	d = Z - 16
	m.G0 = d
	p = 4
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = G << 1
	if uint32(p) < uint32(H) {
		goto o
	}
	q = p
p:
	Fn11199(m, d+p, G, aa, q)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab != 1 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	L = 1
	h = af
	i = I
	N = y
	goto k
o:
	q = H
	goto p
q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	m.G0 = d + 16
	goto r
l:
	O = 4
	if !(uint32(O) <= uint32(h)) {
		s = 0
		t = h
		u = r
		v = i
		goto b
	}
	Fn12726(m, i)
	a = m.M
	P = 0
	s = P
	t = P
	u = r
	v = O
	goto b
}
func Fn10759(m *base.Module, l0 int32) {
	a := m.M
	var F, b, t, e, n, G, f, g, k, h, u, o, d, v, w, p int32
	var H, I, j, x, y, z, q, r, A, s, B, l, J, i, C, D int32
	var K, c int32
	var E int64
	F = m.G0
	b = F - 16
	m.G0 = b
	t = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(e) < 2 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	f = G
	g = n
	k = base.I32_clz(n)
	h = e
j:
	u = 32 - k
	o = int32(1) << (uint(u) % 32)
	if uint32(o) < uint32(g) {
		goto k
	}
	if g == 0 {
		goto l
	}
	if o == h {
		goto b
	}
	if 33554431 < uint32(g) {
		goto m
	}
	d = int32(48) << (uint(u) % 32)
	if uint32(e) < 2 {
		goto n
	}
	if uint32(h) <= 44739242 {
		goto o
	}
m:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h * 48
	D = 8
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19575720
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + D
	E = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(c+D)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
q:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	if 44739243 <= uint32(h) {
		goto p
	}
	Fn12726(m, f)
	a = m.M
	goto b
k:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	J = m.G0
	i = J - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = t
	g = e
	k = base.I32_clz(e)
	h = 1
	goto j
l:
	if 2 <= uint32(e) {
		goto q
	}
	goto b
a:
	Fn11121(m, d, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
o:
	if 4 < uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		z = 28
		goto d
	}
	if uint32(d) <= 4294967224 {
		goto s
	}
	q = 48
e:
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto a
	}
	A = h * 48
	if uint32(A) < uint32(d) {
		goto t
	}
	s = d
u:
	if s == 0 {
		goto v
	}
	base.MemoryCopy(m, r, f, s)
v:
	Fn12726(m, f)
	a = m.M
	l = r
	goto c
n:
	if 4 < uint32(k) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		w = 28
		goto f
	}
	if uint32(d) <= 4294967224 {
		goto x
	}
	p = 48
g:
	if p != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = H
y:
	if j == 0 {
		goto a
	}
	x = g * 48
	if x == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, x)
	l = j
	goto c
w:
	I = Fn12723(m, d)
	a = m.M
	j = I
	goto y
f:
	p = w
	goto g
z:
	if v != 0 {
		goto A
	}
	p = 48
	goto g
x:
	v = Fn12731(m, 16, d)
	a = m.M
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = v
	w = 0
	goto f
r:
	B = Fn12728(m, f, d)
	a = m.M
	if B == 0 {
		goto a
	}
	l = B
	goto c
d:
	q = z
	goto e
B:
	if y != 0 {
		goto C
	}
	q = 48
	goto e
s:
	y = Fn12731(m, 16, d)
	a = m.M
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = y
	z = 0
	goto d
t:
	s = A
	goto u
}
func Fn10916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, f, p, q, d, e, i, H, I, g, r, J, c int32
	var j, s, k, t, K, u, l, n, L, N, O, P, Q, o, v, w int32
	var x, R, y, h, S, T, z, U, A, B, C, D int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	E = m.G0
	b = E - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	Fn10917(m, b+88, b+48)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 2 {
		goto d
	}
	f = Fn12723(m, 288)
	a = m.M
	if f == 0 {
		goto e
	}
	p = 72
	base.MemoryCopy(m, f, b+88, p)
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	d = q
	e = f
	i = p
f:
	Fn10917(m, b+184, b+160)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if H == 2 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d != I {
		o = e
		goto b
	}
	g = b + 76
	r = 1
	J = m.G0
	c = J - 16
	m.G0 = c
	j = r + d
	if uint32(r) <= uint32(j) {
		goto h
	}
	s = 0
	Fn8633(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8571(m, 4, 288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto i
	}
	A = 0
	B = A
	C = 4
	D = A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == -1 {
		B = d
		C = e
		D = x
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	y = d
	h = e + 20
j:
	S = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(h)))
		Fn12726(m, T)
		a = m.M
	}
	z = y + -1
	if z != 0 {
		y = z
		h = h + 72
		goto j
	}
	if x == 0 {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	goto a
b:
	v = 72
	base.MemoryCopy(m, o+i, b+184, v)
	w = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	d = w
	e = o
	i = i + v
	goto f
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Q
	goto b
h:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto l
	}
	l = j
m:
	if uint32(l) < uint32(k) {
		goto n
	}
	n = l
o:
	Fn8635(m, c+k, t, K, n, 4, 72)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l = u
	goto m
n:
	n = k
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	m.G0 = c + 16
	goto k
}
func Fn10930(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, g, P, Q, R, S, e, h, q, T, r, s, t, u, v int32
	var w, U, i, j, x, y, z, V, W, X, A, B, C, Y, D, Z int32
	var aa, ab, ac, k, l, ad, ae, E, af, ag, ah, c, n, F, ai, aj int32
	var G, f, H, I, ak, d, al, am, o, an, ao, ap, p int32
	var aq, J, K, L, ar, N, as, at int64
	_, _ = T, an
	O = m.G0
	b = O - 128
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	if g <= -1 {
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = g + 1
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if Q == P {
		goto g
	}
	R = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if h == 1 {
		goto h
	}
	q = h
i:
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(q)
	if h != 1 {
		goto b
	}
	T = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	if r == s {
		goto j
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[113]))
	if u == t {
		goto k
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[114]))
	U = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, _consts[115])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[113])) = v
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(v)
	i = t
l:
	j = *(*int32)(unsafe.Add(a, uint32(w+i)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	z = i + 4
	if u<<2 != z {
		i = z
		goto l
	}
	if U == 0 {
		goto b
	}
	Fn12725(m, w)
	a = m.M
b:
	m.G0 = e + 16
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = l0 + 60
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B != 0 {
		goto m
	}
	C = 0
n:
	Fn9385(m, b+88, W, X, C)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		goto o
	}
	D = l0 + 36
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aq = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	if B == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	J = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4722))<<(uint(J)%64) | base.I64_extend_i32_u(b+60)
	K = base.I64_extend_i32_u(int32(4631)) << (uint(J) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K | base.I64_extend_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K | base.I64_extend_i32_u(b+48)
	Fn8591(m, b+8|4, 16968091, b+64)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn12726(m, ab)
		a = m.M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < l {
		goto r
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ae, 16907809)
	a = m.M
	c = ad
c:
	if c == 0 {
		goto s
	}
	if ac == 0 {
		o = c
		goto e
	}
	Fn12726(m, k)
	a = m.M
	o = c
e:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ao + -1
	m.G0 = b + 128
	return o
s:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G0
	p = ap - 16
	m.G0 = p
	if g != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = R
	goto i
k:
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(V)
	goto b
j:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C = A
	goto n
o:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	as = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	if base.I32_wrap_i64(N) != 1 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F != 0 {
		goto v
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aj + 88
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	if f == ai {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	o = 0
	goto e
p:
	L = base.I64_extend_i32_u(int32(4631)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L | base.I64_extend_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L | base.I64_extend_i32_u(b+48)
	Fn8591(m, b+8|4, 16967280, b+64)
	a = m.M
	goto q
r:
	if k != 0 {
		E = 0
		af = Fn3050(m, k, l, 1, E, E)
		a = m.M
		c = af
		goto c
	}
	if l == 0 {
		c = 20275416
		goto c
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ah, 16907861)
	a = m.M
	c = ag
	goto c
v:
	al = *(*int32)(unsafe.Add(a, uint32(n+4)))
	am = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn8567(m, F, al, am)
	a = m.M
	goto a
u:
	ak = m.G0
	d = ak - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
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
func Fn10973(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, e, c, i, z, l, f, A, n, o, h, p, B, C, q, r int32
	var s, d, D, E, t, F, G, u, H, I, v, J, K, w, b, g int32
	var j, k, x, L, N int32
	y = m.G0
	e = y - 16
	m.G0 = e
	if l2 != 0 {
		goto d
	}
	b = l1
	g = -1
b:
	Fn11197(m, e+4, b, b+l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j == -1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11124(m, l0, k, x)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == -1 {
		goto f
	}
	if j != 0 {
		Fn12726(m, k)
		a = m.M
	}
g:
	if g != -1 {
		Fn12726(m, b)
		a = m.M
	}
a:
	m.G0 = e + 16
	return
h:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 0
	i = l2 + 3
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if z == 43 {
		goto j
	}
	l = c + 1
	if l2 != l {
		c = l
		i = i + 3
		goto i
	}
	b = l1
	g = -1
	goto b
j:
	f = Fn12723(m, l2)
	a = m.M
	if f == 0 {
		goto h
	}
	if l2 == 0 {
		goto k
	}
	base.MemoryCopy(m, f, l1, l2)
k:
	A = 32
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(A)
	n = c + 1
	if n == l2 {
		goto c
	}
	o = f + n
	if (l2+(c^-1))&3 == 0 {
		s = o
		goto l
	}
	h = o
	p = i & 3
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if B != 43 {
		goto n
	}
	C = 32
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(C)
n:
	q = h + 1
	r = p + -1
	if r != 0 {
		h = q
		p = r
		goto m
	}
	s = q
l:
	if uint32(l2-c+-2) < 3 {
		goto c
	}
	d = s
o:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 43 {
		goto p
	}
	E = 32
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
p:
	t = d + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F != 43 {
		goto q
	}
	G = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(G)
q:
	u = d + 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if H != 43 {
		goto r
	}
	I = 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(I)
r:
	v = d + 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if J != 43 {
		goto s
	}
	K = 32
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(K)
s:
	w = d + 4
	if w != f+l2 {
		d = w
		goto o
	}
c:
	b = f
	g = l2
	goto b
e:
	Fn11124(m, l0, b, l2)
	a = m.M
	if g == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == -1 {
		goto t
	}
	Fn12726(m, b)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto a
}
func Fn11019(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, B, c, C, D, am, N, E, o, O, P, Q int32
	var R, p, S, F, G, q, H, T, r, s, an, U, V, t, u, ao int32
	var v, I, W, w, J, X, K, L, Y, ap, Z, aq, aa, ar, ab, as int32
	var at, d, au, e, av, f, aw, g, ax, h, ay, i, az, j, aA, k int32
	var aB, l, aC, n int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	_, _, _, _ = am, an, ao, ap
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(b) <= uint32(x) {
		at = m.G0
		d = at - 32
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
		ac = base.I64_extend_i32_u(int32(4630)) << 32
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac | base.I64_extend_i32_u(d+8)
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac | base.I64_extend_i32_u(d+12)
		Fn8594(m, 16778292, d+16, 19620764)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)))
		if uint32(b) <= uint32(y) {
			au = m.G0
			e = au - 32
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
			ad = base.I64_extend_i32_u(int32(4630)) << 32
			*(*int64)(unsafe.Add(a, uint32(e)+24)) = ad | base.I64_extend_i32_u(e+8)
			*(*int64)(unsafe.Add(a, uint32(e)+16)) = ad | base.I64_extend_i32_u(e+12)
			Fn8594(m, 16778292, e+16, 19620780)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if uint32(b) <= uint32(z) {
				av = m.G0
				f = av - 32
				m.G0 = f
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
				ae = base.I64_extend_i32_u(int32(4630)) << 32
				*(*int64)(unsafe.Add(a, uint32(f)+24)) = ae | base.I64_extend_i32_u(f+8)
				*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae | base.I64_extend_i32_u(f+12)
				Fn8594(m, 16778292, f+16, 19620764)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if uint32(b) <= uint32(A) {
					aw = m.G0
					g = aw - 32
					m.G0 = g
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
					af = base.I64_extend_i32_u(int32(4630)) << 32
					*(*int64)(unsafe.Add(a, uint32(g)+24)) = af | base.I64_extend_i32_u(g+8)
					*(*int64)(unsafe.Add(a, uint32(g)+16)) = af | base.I64_extend_i32_u(g+12)
					Fn8594(m, 16778292, g+16, 19620780)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					B = 12
					c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
					C = *(*int32)(unsafe.Add(a, uint32(c+A*B)+8))
					D = *(*int32)(unsafe.Add(a, uint32(c+z*B)+8))
					am = base.B2i32(uint32(C) < uint32(D))
					if uint32(C) < uint32(D) {
						N = B
					} else {
						N = 8
					}
					E = l0 + N
					o = *(*int32)(unsafe.Add(a, uint32(E)))
					if uint32(b) <= uint32(o) {
						ax = m.G0
						h = ax - 32
						m.G0 = h
						*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
						*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
						ag = base.I64_extend_i32_u(int32(4630)) << 32
						*(*int64)(unsafe.Add(a, uint32(h)+24)) = ag | base.I64_extend_i32_u(h+8)
						*(*int64)(unsafe.Add(a, uint32(h)+16)) = ag | base.I64_extend_i32_u(h+12)
						Fn8594(m, 16778292, h+16, 19620764)
						a = m.M
						base.Wasm_trap_unreachable()
						for {
						}
					} else {
						O = 12
						P = *(*int32)(unsafe.Add(a, uint32(c+y*O)+8))
						Q = *(*int32)(unsafe.Add(a, uint32(c+x*O)+8))
						R = l0 + base.B2i32(uint32(P) < uint32(Q))<<2
						p = *(*int32)(unsafe.Add(a, uint32(R)))
						if uint32(b) <= uint32(p) {
							ay = m.G0
							i = ay - 32
							m.G0 = i
							*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
							*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
							ah = base.I64_extend_i32_u(int32(4630)) << 32
							*(*int64)(unsafe.Add(a, uint32(i)+24)) = ah | base.I64_extend_i32_u(i+8)
							*(*int64)(unsafe.Add(a, uint32(i)+16)) = ah | base.I64_extend_i32_u(i+12)
							Fn8594(m, 16778292, i+16, 19620780)
							a = m.M
							base.Wasm_trap_unreachable()
							for {
							}
						} else {
							if uint32(C) < uint32(D) {
								S = 8
							} else {
								S = 12
							}
							F = l0 + S
							G = *(*int32)(unsafe.Add(a, uint32(F)))
							if uint32(b) <= uint32(G) {
								az = m.G0
								j = az - 32
								m.G0 = j
								*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
								*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
								ai = base.I64_extend_i32_u(int32(4630)) << 32
								*(*int64)(unsafe.Add(a, uint32(j)+24)) = ai | base.I64_extend_i32_u(j+8)
								*(*int64)(unsafe.Add(a, uint32(j)+16)) = ai | base.I64_extend_i32_u(j+12)
								Fn8594(m, 16778292, j+16, 19620764)
								a = m.M
								base.Wasm_trap_unreachable()
								for {
								}
							} else {
								q = l0 + base.B2i32(uint32(Q) <= uint32(P))<<2
								H = *(*int32)(unsafe.Add(a, uint32(q)))
								if uint32(b) <= uint32(H) {
									aA = m.G0
									k = aA - 32
									m.G0 = k
									*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
									*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
									aj = base.I64_extend_i32_u(int32(4630)) << 32
									*(*int64)(unsafe.Add(a, uint32(k)+24)) = aj | base.I64_extend_i32_u(k+8)
									*(*int64)(unsafe.Add(a, uint32(k)+16)) = aj | base.I64_extend_i32_u(k+12)
									Fn8594(m, 16778292, k+16, 19620780)
									a = m.M
									base.Wasm_trap_unreachable()
									for {
									}
								} else {
									T = 12
									r = *(*int32)(unsafe.Add(a, uint32(c+p*T)+8))
									s = *(*int32)(unsafe.Add(a, uint32(c+o*T)+8))
									an = base.B2i32(uint32(r) < uint32(s))
									if uint32(r) < uint32(s) {
										U = q
									} else {
										U = E
									}
									V = 12
									t = *(*int32)(unsafe.Add(a, uint32(c+H*V)+8))
									u = *(*int32)(unsafe.Add(a, uint32(c+G*V)+8))
									ao = base.B2i32(uint32(t) < uint32(u))
									if uint32(t) < uint32(u) {
										v = F
									} else {
										v = U
									}
									I = *(*int32)(unsafe.Add(a, uint32(v)))
									if uint32(b) <= uint32(I) {
										aB = m.G0
										l = aB - 32
										m.G0 = l
										*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
										*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
										ak = base.I64_extend_i32_u(int32(4630)) << 32
										*(*int64)(unsafe.Add(a, uint32(l)+24)) = ak | base.I64_extend_i32_u(l+8)
										*(*int64)(unsafe.Add(a, uint32(l)+16)) = ak | base.I64_extend_i32_u(l+12)
										Fn8594(m, 16778292, l+16, 19620764)
										a = m.M
										base.Wasm_trap_unreachable()
										for {
										}
									} else {
										if uint32(t) < uint32(u) {
											W = E
										} else {
											W = q
										}
										if uint32(r) < uint32(s) {
											w = R
										} else {
											w = W
										}
										J = *(*int32)(unsafe.Add(a, uint32(w)))
										if uint32(b) <= uint32(J) {
											aC = m.G0
											n = aC - 32
											m.G0 = n
											*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
											*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
											al = base.I64_extend_i32_u(int32(4630)) << 32
											*(*int64)(unsafe.Add(a, uint32(n)+24)) = al | base.I64_extend_i32_u(n+8)
											*(*int64)(unsafe.Add(a, uint32(n)+16)) = al | base.I64_extend_i32_u(n+12)
											Fn8594(m, 16778292, n+16, 19620780)
											a = m.M
											base.Wasm_trap_unreachable()
											for {
											}
										} else {
											X = 12
											K = *(*int32)(unsafe.Add(a, uint32(c+I*X)+8))
											L = *(*int32)(unsafe.Add(a, uint32(c+J*X)+8))
											if uint32(r) < uint32(s) {
												Y = o
											} else {
												Y = p
											}
											*(*int32)(unsafe.Add(a, uint32(l1))) = Y
											ap = base.B2i32(uint32(L) < uint32(K))
											if uint32(L) < uint32(K) {
												Z = v
											} else {
												Z = w
											}
											aq = *(*int32)(unsafe.Add(a, uint32(Z)))
											*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aq
											if uint32(L) < uint32(K) {
												aa = w
											} else {
												aa = v
											}
											ar = *(*int32)(unsafe.Add(a, uint32(aa)))
											*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
											if uint32(t) < uint32(u) {
												ab = q
											} else {
												ab = F
											}
											as = *(*int32)(unsafe.Add(a, uint32(ab)))
											*(*int32)(unsafe.Add(a, uint32(l1)+12)) = as
											return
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
func Fn11114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, n, f, i, A, j, g, B, k, o, b, c, p, C, q, D int32
	var r, E, s, F, t, G, u, H, v, I, d, w, l, x, J int32
	var e, h, y int64
	z = m.G0
	n = 256
	f = z - n
	m.G0 = f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[165])))
	j = base.I32_wrap_i64(base.I64_extend_i32_u(n) * base.I64_extend_i32_u(int32(1)))
	g = Fn12723(m, j)
	a = m.M
	if g == 0 {
	} else {
		B = int32(*(*uint8)(unsafe.Add(a, uint32(g+-4))))
		if B&3 == 0 {
		} else {
			if j == 0 {
			} else {
				base.MemoryFill(m, g, int32(0), j)
			}
		}
	}
	if g == 0 {
		Fn8571(m, 1, 256)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
		o = 0
		base.MemoryFill(m, f, o, int32(256))
		b = o
		for {
			c = f + b
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
			p = 7
			C = b + p
			*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(C)
			q = 6
			D = b + q
			*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(D)
			r = 5
			E = b + r
			*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(E)
			s = 4
			F = b + s
			*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(F)
			t = 3
			G = b + t
			*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(G)
			u = 2
			H = b + u
			*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(H)
			v = 1
			I = b + v
			*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(I)
			if b != 248 {
				b = b + 8
				continue
			}
			break
			break
		}
		d = 0
		base.MemoryFill(m, l0, d, int32(326))
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+492)) = e
		h = 17179869184
		*(*int64)(unsafe.Add(a, uint32(l0)+484)) = h
		y = 4
		*(*int64)(unsafe.Add(a, uint32(l0)+476)) = y
		*(*int64)(unsafe.Add(a, uint32(l0)+468)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+460)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+452)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+444)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+436)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+432)) = l1
		w = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+421)) = uint8(w)
		*(*uint8)(unsafe.Add(a, uint32(l0)+420)) = uint8(k)
		*(*uint8)(unsafe.Add(a, uint32(l0)+418)) = uint8(k)
		*(*uint16)(unsafe.Add(a, uint32(l0)+416)) = uint16(d)
		*(*int64)(unsafe.Add(a, uint32(l0)+408)) = 256
		*(*int32)(unsafe.Add(a, uint32(l0)+404)) = g
		l = 256
		*(*int32)(unsafe.Add(a, uint32(l0)+400)) = l
		*(*uint8)(unsafe.Add(a, uint32(l0)+397)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+393)) = 33686017
		*(*uint8)(unsafe.Add(a, uint32(l0)+388)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+384)) = d
		*(*int64)(unsafe.Add(a, uint32(l0)+376)) = -4294967296
		*(*int64)(unsafe.Add(a, uint32(l0)+368)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+360)) = y
		*(*int32)(unsafe.Add(a, uint32(l0)+356)) = A
		*(*int64)(unsafe.Add(a, uint32(l0)+348)) = e
		x = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = x
		*(*uint8)(unsafe.Add(a, uint32(l0)+327)) = uint8(w)
		*(*uint8)(unsafe.Add(a, uint32(l0)+326)) = uint8(k)
		J = int32(base.Ui32(int32(65536)) >> (uint(i<<3) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l0)+392)) = uint8(J)
		base.MemoryCopy(m, l0+508, f, l)
		*(*int64)(unsafe.Add(a, uint32(l0)+768)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+764)) = x
		*(*int64)(unsafe.Add(a, uint32(l0)+776)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+784)) = d
		*(*uint8)(unsafe.Add(a, uint32(l0)+788)) = uint8(i)
		m.G0 = f + l
		return
	}
}
func Fn11115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, F, n, b, i, ag, G, ah, ai, aj, o, u, h, ak, al, g int32
	var H, am, I, J, v, K, w, L, an, ao, ap, aq, ar, p, x, q int32
	var y, N, O, P, r, Q, s, R, S, T, j, z, as, U, k, A int32
	var B, at, au, C, V, W, X, av, l, aw, ax, D, Y, ay, c, az int32
	var d, Z, aA, e, E, aa, aB, f int32
	var ab, ac, ad, ae, af int64
	t = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if t == 0 {
		goto b
	}
	F = l1 + 508
	n = l1 + 460
	b = 0
	i = t
f:
	if uint32(b) < 2 {
		E = i
		goto a
	}
	if uint32(i) <= uint32(b) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	G = b * 20
	ah = *(*int32)(unsafe.Add(a, uint32(ag+G)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(aj) <= uint32(ah) {
		E = i
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+763)))
	u = o + 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+460))
	if uint32(o) < uint32(ak-h) {
		p = h
		goto c
	}
	al = m.G0
	g = al - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = H << 1
	J = u + h
	if uint32(J) < uint32(I) {
		goto h
	}
	v = J
i:
	K = 4
	if uint32(K) < uint32(v) {
		goto j
	}
	w = K
k:
	L = 4
	Fn11030(m, g+4, H, am, w, L, L)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if an != 1 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, ao, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G0
	f = aB - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	af = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = af | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19622360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
a:
	aa = b + 1
	if aa != t {
		b = aa
		i = E
		goto f
	}
	goto b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+464))
	q = u & 3
	if q != 0 {
		goto m
	}
	P = u
	r = p
n:
	if uint32(o) < 3 {
		j = r
		goto o
	}
	Q = P
	s = x + r<<2
	R = r
p:
	ab = 4294967297
	*(*int64)(unsafe.Add(a, uint32(s))) = ab
	*(*int64)(unsafe.Add(a, uint32(s+8))) = ab
	S = R + 4
	T = Q + -4
	if T != 0 {
		Q = T
		s = s + 16
		R = S
		goto p
	}
	j = S
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+468)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(z) <= uint32(b) {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	U = as + G
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	if k == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	if uint32(A) <= uint32(k) {
		Z = k
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B+k*9))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F+at))))
	C = h + au
	if uint32(j) <= uint32(C) {
		Y = C
		goto r
	}
	V = k
	W = C
s:
	X = B + V*9
	av = *(*int32)(unsafe.Add(a, uint32(X)+1))
	*(*int32)(unsafe.Add(a, uint32(x+W<<2))) = av
	l = *(*int32)(unsafe.Add(a, uint32(X)+5))
	if l == 0 {
		goto d
	}
	if uint32(A) <= uint32(l) {
		Z = l
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B+l*9))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F+aw))))
	D = h + ax
	if uint32(D) < uint32(j) {
		V = l
		W = D
		goto s
	}
	Y = D
r:
	ay = m.G0
	c = ay - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19622392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	p = ar
	goto c
h:
	v = I
	goto i
j:
	w = v
	goto k
l:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aq
	m.G0 = g + 16
	goto t
m:
	y = x + p<<2
	N = q
u:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	O = N + -1
	if O != 0 {
		y = y + 4
		N = O
		goto u
	}
	P = o - q + 1
	r = p + q
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = h
	E = z
	goto a
e:
	aA = m.G0
	e = aA - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ae | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ae | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19622376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	az = m.G0
	d = az - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19623128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, t, aa, D, E, ab, u, F, ac, l, ad, b, G, q, H, I int32
	var o, n, J, K, ae, c, af, d, ag, e, ah, f, L, ai, r, aj int32
	var i, v, N, ak, O, w, P, al, am, an, ao, ap, x, Q, y, aq int32
	var g, p, ar, s, as, j, z, R, at, S, A, T, au, av, aw, ax int32
	var ay, B, az, C, aA, aB, h int32
	var U, V, W, X, Y, Z int64
	k = l3
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(t) <= uint32(l2) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = aa + l2*20
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k&255)+72)))
	u = E + ab
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(F) <= uint32(u) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(ac+u<<2))) = l4
f:
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	if l != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = ad
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != ar {
		B = t
		goto b
	}
	s = l1 + 12
	as = m.G0
	j = as - 16
	m.G0 = j
	z = 4
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	S = R << 1
	if uint32(z) < uint32(S) {
		goto j
	}
	A = z
k:
	T = 1
	Fn11030(m, j+z, R, at, A, T, 9)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if au != T {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aB = m.G0
	h = aB - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	Z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Z | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Z | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19622924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != ai {
		x = q
		goto d
	}
	r = l1 + 12
	aj = m.G0
	i = aj - 16
	m.G0 = i
	v = 4
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	O = N << 1
	if uint32(v) < uint32(O) {
		goto n
	}
	w = v
o:
	P = 1
	Fn11030(m, i+v, N, ak, w, P, 9)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if al != P {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ah = m.G0
	f = ah - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	X = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = X | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = X | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19622876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G0
	e = ag - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	W = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = W | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = W | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19622860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G0
	d = af - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	V = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = V | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19622844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(b) <= uint32(l) {
		goto q
	}
	G = k & 255
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = q + l*9
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(G) < uint32(I) {
		p = b
		goto i
	}
	if G == I {
		goto r
	}
	o = l
s:
	n = *(*int32)(unsafe.Add(a, uint32(q+o*9)+5))
	if n != 0 {
		goto t
	}
	L = 0
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(H)+1)) = l4
	goto a
u:
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	U = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19622892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if uint32(k&255) < uint32(K) {
		L = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J)+1)) = l4
	goto a
t:
	if uint32(b) <= uint32(n) {
		goto u
	}
	J = q + n*9
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32(K) < uint32(k&255) {
		o = n
		goto s
	}
	goto v
d:
	Q = b + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Q
	y = x + b*9
	*(*int32)(unsafe.Add(a, uint32(y)+5)) = L
	*(*int32)(unsafe.Add(a, uint32(y)+1)) = l4
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(k)
	if uint32(b) < uint32(o) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x+o*9)+5)) = b
	goto a
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = ap
	goto d
n:
	w = O
	goto o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ao
	m.G0 = i + 16
	goto x
w:
	aq = m.G0
	g = aq - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	Y = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Y | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19622908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = az + p*9
	*(*int32)(unsafe.Add(a, uint32(C)+5)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+1)) = l4
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(k)
	if uint32(B) <= uint32(l2) {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(aA+l2*20))) = p
	goto a
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = ay
	goto b
j:
	A = S
	goto k
l:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ax
	m.G0 = j + 16
	goto y
}
func Fn11154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, s, t, k, n, o, u, Q, v, w, x, h, y, p, b int32
	var q, R, l, z, S, c, T, d, U, e, V, f, A, B, C, D int32
	var E, W, X, r, F, j, G, H, I, Y, Z, J, K, aa int32
	var L, N, O, P int64
	if 1280 <= uint32(l1) {
		goto d
	}
	g = int32(uint32(l1) >> 5)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if i == 0 {
		goto e
	}
	s = 2
	t = -4
	k = i + -1
	n = i<<(uint(s)%32) + l0 + t
	o = (i+g)<<(uint(s)%32) + l0 + t
f:
	if 40 < uint32(i) {
		goto g
	}
	u = g + k
	if 40 <= uint32(u) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	v = -4
	w = -1
	x = k + w
	if x != w {
		k = x
		n = n + v
		o = o + v
		goto f
	}
e:
	h = l1 & 31
	if g == 0 {
		goto a
	}
	y = g << 2
	if y == 0 {
		goto a
	}
	base.MemoryFill(m, l0, int32(0), y)
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b = p + g
	if h != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b
	return l0
b:
	B = g + 1
	if uint32(b) <= uint32(B) {
		goto c
	}
	if p&1 == 0 {
		goto j
	}
	r = b
k:
	if p == 2 {
		goto c
	}
	F = r
	j = r<<2 + l0 + -12
l:
	G = j + 8
	H = j + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(int32(uint32(I)>>(uint(l)%32))) | int64(Y<<(uint(h)%32)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(H))) = int32(int64(int32(uint32(Z)>>(uint(l)%32))) | int64(I<<(uint(h)%32)))
	J = F + -2
	if uint32(B) < uint32(J) {
		F = J
		j = j + -8
		goto l
	}
c:
	K = l0 + g<<2
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aa << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = A
	return l0
g:
	V = m.G0
	f = V - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	P = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = P | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = P | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	U = m.G0
	e = U - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	O = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = O | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = O | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8594(m, 19630552, 59, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = m.G0
	d = T - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	N = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = N | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = N | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = b + -1
	if 39 < uint32(q) {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+q<<2)))
	l = 32 - h
	z = int32(uint32(R) >> (uint(l) % 32))
	if z == 0 {
		A = b
		goto b
	}
	if !(39 < uint32(b)) {
		*(*int32)(unsafe.Add(a, uint32(l0+b<<2))) = z
		A = b + 1
		goto b
	}
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	L = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	C = b + -1
	D = 2
	E = l0 + C<<(uint(D)%32)
	W = *(*int32)(unsafe.Add(a, uint32(l0+b<<(uint(D)%32)+-8)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = int32(int64(int32(uint32(W)>>(uint(l)%32))) | int64(X<<(uint(h)%32)))
	r = C
	goto k
}
func Fn11155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, t, u, v, w, x, L, h, f, y, z, A, B, N, b, c int32
	var C, g, i, O, P, d, j, Q, R, S, p, D, q, k, l, T int32
	var U, e int32
	var E, F, V, r, s, G, H, n, I, J, K int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto a
	}
	t = l1 & 63
	u = t << 1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[166]))))
	w = 2047
	x = v & w
	L = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[167]))))
	h = int32(uint32(v) >> 11)
	f = -1308
e:
	if x-L&w+f == -1308 {
		c = h
		goto b
	}
	y = x + f
	if y == 0 {
		c = h
		goto b
	}
	if 0-o+f == -1308 {
		goto f
	}
	if f == -540 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8+f+1308))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[168]))))
	if z == A&255 {
		f = f + 1
		goto e
	}
	c = h - base.B2i32(uint32(z) < uint32(A&255))
b:
	C = l0 + 7
	g = o
	F = 0
h:
	i = g + -1
	if 769 <= uint32(g) {
		goto i
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(C+g))))
	r = V<<(uint(base.I64_extend_i32_u(t))%64) + F
	s = base.I64_div_u_s(r, int64(10))
	G = r + s*-10
	if uint32(i+c) < 768 {
		goto j
	}
	if G == 0 {
		goto c
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(O)
c:
	if i != 0 {
		g = i
		F = s
		goto h
	}
	if uint64(r) < 10 {
		goto k
	}
	j = c + 7
	n = s
l:
	I = base.I64_div_u_s(n, int64(10))
	J = n + I*-10
	if uint32(j+-8) < 768 {
		goto m
	}
	if J == 0 {
		goto d
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(Q)
d:
	if 10 <= uint64(n) {
		j = j + -1
		n = I
		goto l
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R + c
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = S + c
	D = 768
	if uint32(p) < uint32(D) {
		goto n
	}
	q = D
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if p == 0 {
		goto a
	}
	k = q
p:
	l = k + -1
	if 768 < uint32(k) {
		goto q
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k+7))))
	if T == 0 {
		goto r
	}
a:
	return
g:
	B = 768
	N = m.G0
	b = N - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	E = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19639632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = h + -1
	goto b
j:
	*(*uint8)(unsafe.Add(a, uint32(C+c+g))) = uint8(G)
	goto c
i:
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 768
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	H = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19630624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(J)
	goto d
n:
	q = p
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l != 0 {
		k = l
		goto p
	}
	goto a
q:
	U = m.G0
	e = U - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 768
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	K = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = K | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = K | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19630608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, b, L, az, d, h, l, i, N, O, P, n, Q, R, S, T int32
	var U, aA, aB, V, o, f, W, X, Y, Z, aC, p, q, aa, aD, r int32
	var ab, aE, aF, s, t, aG, u, ac, ad, aH, aI, v, w, aJ, x, ae int32
	var af, aK, aL, aM, aN, aO, y, ag, aP, e, j, z, k, ah, ai, aj int32
	var A, ak, al, am, an, ao, aQ, aR, ap, B, g, aq, ar, as, at, aS int32
	var C, D, au, aT, E, av, aU, aV, F, G, aW, H, aw, aX, aY, I int32
	var J, aZ, K, ax, a0, c int32
	ay = m.G0
	b = ay - 16
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto c
	}
	if L&67108864 != 0 {
		goto d
	}
	az = m.G0
	d = az - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(h) < 1000 {
		o = 10
		f = h
		goto e
	}
	l = 10
	i = h
f:
	N = d + 6 + l
	O = -4
	P = 10000
	n = base.I32_div_u_s(i, P)
	Q = i - n*P
	R = 65535
	S = 100
	T = base.I32_div_u_s(Q&R, S)
	U = 1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(N+O))) = uint16(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32((Q-T*S)&R<<(uint(U)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(N+-2))) = uint16(aB)
	V = l + O
	if 9999999 < uint32(i) {
		l = V
		i = n
		goto f
	}
	o = V
	f = n
e:
	if 9 < uint32(f) {
		goto g
	}
	p = f
	q = o
h:
	if h == 0 {
		goto i
	}
	if p == 0 {
		r = q
		goto j
	}
i:
	aa = q + -1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(d+6+aa))) = uint8(aD)
	r = aa
j:
	ab = 1
	aE = Fn9165(m, l1, ab, ab, 0, d+6+r, 10-r)
	a = m.M
	m.G0 = d + 16
	if aE == 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aL, 20105224, 2)
	a = m.M
	if aO == 0 {
		goto k
	}
	c = 1
	goto a
d:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 9
	w = aI
l:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+v+-2))) = uint8(aJ)
	x = v + -1
	ae = int32(uint32(w) >> 4)
	if ae != 0 {
		v = x
		w = ae
		goto l
	}
	af = 1
	aK = Fn9165(m, l1, af, 20106596, 2, b+8+x+-1, 9-x)
	a = m.M
	if aK != 0 {
		c = af
		goto a
	}
	goto b
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 9
	t = aF
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(aG)
	u = s + -1
	ac = int32(uint32(t) >> 4)
	if ac != 0 {
		s = u
		t = ac
		goto m
	}
	ad = 1
	aH = Fn9165(m, l1, ad, 20106596, 2, b+8+u+-1, 9-u)
	a = m.M
	if aH == 0 {
		goto b
	}
	c = ad
	goto a
g:
	W = o + -2
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(f&X, Y)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32((f-Z*Y)&X<<1)+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+W))) = uint16(aC)
	p = Z
	q = W
	goto h
k:
	y = l0 + 4
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag&33554432 != 0 {
		goto n
	}
	if ag&67108864 != 0 {
		goto o
	}
	aP = m.G0
	e = aP - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(j) < 1000 {
		B = 10
		g = j
		goto p
	}
	z = 10
	k = j
q:
	ah = e + 6 + z
	ai = -4
	aj = 10000
	A = base.I32_div_u_s(k, aj)
	ak = k - A*aj
	al = 65535
	am = 100
	an = base.I32_div_u_s(ak&al, am)
	ao = 1
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(an<<(uint(ao)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(ah+ai))) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((ak-an*am)&al<<(uint(ao)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(ah+-2))) = uint16(aR)
	ap = z + ai
	if 9999999 < uint32(k) {
		z = ap
		k = A
		goto q
	}
	B = ap
	g = A
p:
	if 9 < uint32(g) {
		goto r
	}
	C = g
	D = B
s:
	if j == 0 {
		goto t
	}
	if C == 0 {
		E = D
		goto u
	}
t:
	au = D + -1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(e+6+au))) = uint8(aT)
	E = au
u:
	av = 1
	aU = Fn9165(m, l1, av, av, 0, e+6+E, 10-E)
	a = m.M
	m.G0 = e + 16
	c = aU
	goto a
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	I = 9
	J = aY
v:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+I+-2))) = uint8(aZ)
	K = I + -1
	ax = int32(uint32(J) >> 4)
	if ax != 0 {
		I = K
		J = ax
		goto v
	}
	a0 = Fn9165(m, l1, 1, 20106596, 2, b+8+K+-1, 9-K)
	a = m.M
	c = a0
	goto a
n:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	F = 9
	G = aV
w:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+F+-2))) = uint8(aW)
	H = F + -1
	aw = int32(uint32(G) >> 4)
	if aw != 0 {
		F = H
		G = aw
		goto w
	}
	aX = Fn9165(m, l1, 1, 20106596, 2, b+8+H+-1, 9-H)
	a = m.M
	c = aX
	goto a
r:
	aq = B + -2
	ar = 65535
	as = 100
	at = base.I32_div_u_s(g&ar, as)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32((g-at*as)&ar<<1)+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+aq))) = uint16(aS)
	C = at
	D = aq
	goto s
}
func Fn11186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, d, l, y, z, A, n, o, e, B, i, p, q, C, j, D int32
	var r, s, E, F, G, H, I, b, t, J, k, h, u, v, K, c int32
	var L, N, O, P, Q, R, S, T, U, V, f, W, X, w, g int32
	x = m.G0
	d = x - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, y, l)
	a = m.M
	if A == 0 {
		goto d
	}
	g = 1
a:
	m.G0 = d + 16
	return g
d:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if n == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = o
g:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	switch B {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(i) < 65 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	q = i
k:
	C = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19630672, 64)
	a = m.M
	if C == 0 {
		goto l
	}
	g = 1
	goto a
e:
	g = 0
	goto a
c:
	w = e + 12
	if w != o+n*12 {
		e = w
		goto g
	}
	goto e
h:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	if b != 0 {
		goto m
	}
	J = b | 48
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(J)
	f = 1
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, f)
	a = m.M
	if X == 0 {
		goto c
	}
	g = 1
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, F, G)
	a = m.M
	if I == 0 {
		goto c
	}
	g = 1
	goto a
f:
	E = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19630672, r)
	a = m.M
	if E == 0 {
		goto c
	}
	g = 1
	goto a
j:
	if i == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	r = i
	s = D
	goto f
l:
	j = q + -64
	if 64 < uint32(j) {
		q = j
		goto k
	}
	r = j
	s = p
	goto f
m:
	k = int32(uint32((b+393206)&(b+524188)^(b+916504)&(b+514288)) >> 17)
	h = d + 8 + k
	u = 10
	v = base.I32_div_u_s(b, u)
	K = b - v*u | 48
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
	c = k + 1
	if k == 0 {
		f = c
		goto b
	}
	L = base.I32_rem_u_s(v, int32(10))
	N = L | 48
	*(*uint8)(unsafe.Add(a, uint32(h+-1))) = uint8(N)
	if c == 2 {
		f = c
		goto b
	}
	O = base.I32_div_u_s(b, int32(100))
	P = base.I32_rem_u_s(O, int32(10))
	Q = P | 48
	*(*uint8)(unsafe.Add(a, uint32(h+-2))) = uint8(Q)
	if c == 3 {
		f = c
		goto b
	}
	R = base.I32_div_u_s(b, int32(1000))
	S = base.I32_rem_u_s(R, int32(10))
	T = S | 48
	*(*uint8)(unsafe.Add(a, uint32(h+-3))) = uint8(T)
	if c == 4 {
		f = c
		goto b
	}
	U = base.I32_div_u_s(b, int32(10000))
	V = U | 48
	*(*uint8)(unsafe.Add(a, uint32(h+-4))) = uint8(V)
	f = c
	goto b
}
func Fn11237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, l, H, I, q, ap, aq, r, s, t, J, u, K, L, v, N int32
	var w, e, x, ar, as, O, c, b, at, P, Q, au, av, aw, ax, ay int32
	var az, aA, R, S, f, aB, g, aC, T, aD, y, U, V, W, X, aE int32
	var aF, z, aG, Y, Z, aH, A, aI, aJ, aa, d, aK, h, aL, aM, ab int32
	var i, aN, ac, ad, n, ae, aO, j, af, ag, ah, B, aP, aQ, C, aR int32
	var aS, k, ai, aj, ak, D, aT, aU, aV, al, E, am, aW, an, F, ao int32
	var o, p int32
	_ = aN
	G = 1
	l = int32(uint32(l2&57344) >> 13)
	H = l + l3 + G
	if uint32(H) < uint32(l3) {
		goto d
	}
	if uint32(l5) < uint32(H) {
		goto d
	}
	I = 3
	q = l4 + l3*I
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	r = ap | aq<<16
	s = q + I
	if l2&4096 != 0 {
		u = s
		K = l
		L = r
		goto e
	}
	if l != 0 {
		goto j
	}
	o = 0
	p = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	return
j:
	v = l1 + 4
	N = l1 + 72
	w = 1
	e = s
	x = 0
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	c = ar<<8 | as<<16 | O
	b = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if at != 0 {
		goto l
	}
	P = 65535
m:
	if uint32(P) < uint32(c) {
		goto n
	}
	Q = int32(uint32(c) >> 6)
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(Q) < uint32(au) {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = av + -1
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(h) < uint32(aM) {
		goto p
	}
	ab = b
q:
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	aN = base.B2i32(i&-256 == 55296)
	if i&-256 == 55296 {
		goto r
	}
	ac = 0
s:
	ad = ac | c
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(n) < 18 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if ae != n {
		C = ae
		goto f
	}
	aO = m.G0
	j = aO - 16
	m.G0 = j
	af = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(af) < 18 {
		ah = af
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ag < 0 {
		goto v
	}
	ah = ag
u:
	Fn11242(m, j+8, l1, int32(1)<<(uint(32-base.I32_clz(ah))%32))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if B == -1 {
		goto w
	}
	if B != 0 {
		goto x
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11243(m, l1, u, u+K*3)
	a = m.M
	o = 0
	p = L
	goto b
d:
	t = 0
	J = 65533
	if l2&4096 == t {
		o = t
		p = J
		goto b
	}
	u = G
	K = t
	L = J
	goto e
y:
	o = F
	p = r
	goto b
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ay) <= uint32(c) {
		goto z
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if az != 0 {
		goto A
	}
	R = 1020
B:
	S = int32(uint32(c)>>14) + R
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(S) < uint32(f) {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = aB + -1
a:
	h = d
	goto c
l:
	P = 4095
	goto m
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw+Q<<1))))
	h = O&63 + ax
	goto c
z:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = aK + -2
	goto c
g:
	d = aa + c&15
	goto a
D:
	A = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(g+z<<(uint(A)%32)))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(g+Z<<(uint(A)%32)))))
	aa = aI<<(uint(Y<<(uint(A)%32)+2)%32)&196608 | aJ
	goto g
E:
	Fn8672(m, 19757968, 93, 19758064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aA) <= uint32(c) {
		goto E
	}
	R = 64
	goto B
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(g+S<<1))))
	T = int32(uint32(c)>>9)&31 + aC
	if !(uint32(T) < uint32(f)) {
		aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
		d = aD + -1
		goto a
	}
	y = int32(uint32(c) >> 4)
	U = y & 31
	V = int32(*(*int16)(unsafe.Add(a, uint32(g+T<<1))))
	W = V & 65535
	if V < 0 {
		goto F
	}
	X = U + W
	if uint32(X) < uint32(f) {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = aE + -1
	goto a
F:
	z = int32(uint32(U)>>3) | y&24 + W&32767
	if uint32(z) < uint32(f) {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = aG + -1
	goto a
G:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(g+X<<1))))
	aa = aF
	goto g
H:
	Y = y & 7
	Z = Y + z + 1
	if uint32(Z) < uint32(f) {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = aH + -1
	goto a
p:
	ab = aL + h<<2
	goto q
r:
	ac = i << 24
	goto s
h:
	if i&-256 == 55296 {
		goto I
	}
	an = w
J:
	if i == 2 {
		goto K
	}
	F = an
L:
	ao = e + 3
	if ao != s+l*3 {
		w = w + 1
		e = ao
		x = F
		goto k
	}
	goto y
t:
	if n != 17 {
		al = n
		E = N
		am = v
		goto i
	}
	aS = m.G0
	k = aS - 16
	m.G0 = k
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(ai) < 18 {
		ak = ai
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj < 0 {
		goto N
	}
	ak = aj
M:
	Fn11242(m, k+8, l1, int32(1)<<(uint(32-base.I32_clz(ak))%32))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if D == -1 {
		goto O
	}
	if D != 0 {
		goto P
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aR+C<<2))) = ad
	goto h
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = aQ
	goto f
x:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8571(m, B, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = j + 16
	goto Q
i:
	*(*int32)(unsafe.Add(a, uint32(am+al<<2))) = ad
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aW + 1
	goto h
R:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = aU
	E = v
	am = aV
	goto i
P:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8571(m, D, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = k + 16
	goto R
I:
	an = x
	goto J
K:
	F = x
	goto L
}
func Fn11249(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, b, z, an, ao, ap, aq, o, A, O, ar, P, Q, R, S, T int32
	var U, as, B, C, V, W, X, at, au, i, p, av, Y, j, f, e int32
	var Z, D, d, q, r, s, aa, aw, ax, E, ay, F, ab, ac, az, t int32
	var G, ad, aA, H, aB, I, aC, J, k, u, aD, ae, l, aE, v, aF int32
	var aG, w, aH, af, K, aI, aJ, ag, aK, aL, aM, n, aN, aO, L, x int32
	var aP, aQ, ah, y, ai, aj, aR, aS, ak, aT, aU, aV, N, aW, h int32
	var g, c, aX, aY, al int64
	_, _ = ar, aT
	am = m.G0
	b = am - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	if z <= -1 {
		goto n
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = z + 1
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if ao == an {
		goto o
	}
	ap = 0
	aq = m.G0
	o = aq - 16
	m.G0 = o
	A = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if A == 1 {
		goto p
	}
	O = A
q:
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(O)
	if A != 1 {
		goto e
	}
	ar = 0
	P = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(P)
	if P == Q {
		goto r
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[113]))
	if S == R {
		goto s
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[114]))
	as = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, _consts[115])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[113])) = T
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(T)
	B = R
t:
	C = *(*int32)(unsafe.Add(a, uint32(U+B)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	if W != 0 {
		goto i
	}
	Fn2144(m, C)
	a = m.M
i:
	X = B + 4
	if S<<2 != X {
		B = X
		goto t
	}
	if as == 0 {
		goto e
	}
	Fn12725(m, U)
	a = m.M
e:
	m.G0 = o + 16
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = au
u:
	if i == -1 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = base.B2i32(p == i)
	if p == i {
		goto w
	}
	Y = p
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y
	if av == 0 {
		i = p
		goto u
	}
	j = b + 28
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
		goto j
	}
	Z = e + -7
	if uint32(e) < uint32(Z) {
		goto y
	}
	D = Z
z:
	d = 0
A:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	r = base.I32_extend8_s(q)
	if r < 0 {
		goto B
	}
	if ((f+3)&-4-f-d)&3 != 0 {
		goto C
	}
	if uint32(D) <= uint32(d) {
		k = d
		goto k
	}
	s = d
D:
	aa = f + s
	aw = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if (aw|ax)&-2139062144 != 0 {
		k = s
		goto k
	}
	E = s + 8
	if uint32(E) < uint32(D) {
		s = E
		goto D
	}
	k = E
k:
	if uint32(e) <= uint32(k) {
		l = k
		goto b
	}
	u = k
E:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+u))))
	if aD < 0 {
		l = u
		goto b
	}
	ae = u + 1
	if e != ae {
		u = ae
		goto E
	}
j:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
F:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE != 1 {
		goto G
	}
	v = Fn12723(m, 8)
	a = m.M
	if v != 0 {
		goto H
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aW = m.G0
	h = aW - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 47
	al = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(al)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(al)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aV = m.G0
	N = aV - 16
	m.G0 = N
	if z != -1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, N+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	O = ap
	goto q
s:
	at = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(at)
	goto e
r:
	Fn10203(m, o+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aU + -1
	m.G0 = b + 48
	return ak
m:
	if L != 0 {
		goto L
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = aQ + 88
	y = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	if y == aP {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto c
	}
	Fn2144(m, y)
	a = m.M
c:
	ak = 0
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(v))) = 19760000
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aO + -1
	L = v
	x = 19760016
	goto m
G:
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if -1 < K {
		goto M
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aJ, 16907809)
	a = m.M
	n = aI
f:
	if n == 0 {
		goto N
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + -1
	ak = n
	goto l
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	aF = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if aF != 0 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	aX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	w = Fn12723(m, 12)
	a = m.M
	if w == 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aH
	aY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aY
	L = w
	x = 19765380
	goto m
w:
	Y = i + 1
	goto x
y:
	D = 0
	goto z
b:
	if uint32(l) < uint32(e) {
		d = l
		goto A
	}
	goto j
C:
	l = d + 1
	goto b
B:
	g = 1103806595072
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[169]))))
	switch ay + -2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto F
g:
	l = J + 1
	goto b
d:
	I = d + 2
	if uint32(e) <= uint32(I) {
		c = 0
		goto a
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(f+I))))
	if aC <= -65 {
		J = I
		goto g
	}
	c = 2203318222848
	goto a
R:
	G = int32(*(*int8)(unsafe.Add(a, uint32(f+ac))))
	switch q + -240 {
	case 0:
		goto S
	default:
	case 4:
		goto T
	}
	if 2 < uint32((r+15)&255) {
		c = g
		goto a
	}
	if G < -64 {
		goto h
	}
	c = g
	goto a
U:
	t = int32(*(*int8)(unsafe.Add(a, uint32(f+ab))))
	switch q + -224 {
	case 0:
		goto V
	default:
	case 13:
		goto W
	}
	if uint32((r+31)&255) < 12 {
		goto X
	}
	if r&-2 != -18 {
		c = g
		goto a
	}
	if t < -64 {
		goto d
	}
	c = g
	goto a
Y:
	az = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	if -65 < az {
		c = g
		goto a
	}
	J = F
	goto g
Q:
	ac = d + 1
	if uint32(ac) < uint32(e) {
		goto R
	}
	c = 0
	goto a
P:
	ab = d + 1
	if uint32(ab) < uint32(e) {
		goto U
	}
	c = 0
	goto a
O:
	F = d + 1
	if uint32(F) < uint32(e) {
		goto Y
	}
	c = 0
	goto a
W:
	if -97 < t {
		c = g
		goto a
	}
	goto d
V:
	if t&-32 == -96 {
		goto d
	}
	c = g
	goto a
X:
	if t < -64 {
		goto d
	}
	c = g
	goto a
h:
	ad = d + 2
	if uint32(ad) < uint32(e) {
		goto Z
	}
	c = 0
	goto a
T:
	if -113 < G {
		c = g
		goto a
	}
	goto h
S:
	if uint32((G+112)&255) < 48 {
		goto h
	}
	c = g
	goto a
Z:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f+ad))))
	if !(aA <= -65) {
		c = 2203318222848
		goto a
	}
	H = d + 3
	if uint32(e) <= uint32(H) {
		c = 0
		goto a
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f+H))))
	if aB < -64 {
		J = H
		goto g
	}
	c = 3302829850624
	goto a
N:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if af != 0 {
		ag = 0
		aK = Fn3050(m, af, K, 1, ag, ag)
		a = m.M
		n = aK
		goto f
	}
	if K == 0 {
		n = 20275416
		goto f
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aM, 16907861)
	a = m.M
	n = aL
	goto f
L:
	aR = *(*int32)(unsafe.Add(a, uint32(x+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(x+12)))
	Fn8567(m, L, aR, aS)
	a = m.M
	goto c
K:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, c, p, q, r, s, t, u, h, b, v, e, w, i, j int32
	var k, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var l, N, O, P, Q, f, R, S, T, n, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, d int32
	var af int64
	g = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 19777412, 18)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	t = Fn8678(m, c+8, 19776964, 6, l0, 4983)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if u == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if v&128 != 0 {
		goto c
	}
	e = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h & e
	if i != 0 {
		goto d
	}
	j = 19630303
e:
	if i != 0 {
		goto f
	}
	k = 3
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, j, k)
	a = m.M
	if z != 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19776970, 3)
	a = m.M
	if D != 0 {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19776222, 2)
	a = m.M
	if H != 0 {
		d = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = Fn11755(m, I+16, J, K)
	a = m.M
	if L != 0 {
		d = e
		goto a
	}
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if W&128 != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19630533, 2)
	a = m.M
	d = aa
	goto a
c:
	l = 1
	if h&l != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 19630306, 3)
	a = m.M
	if Q != 0 {
		d = l
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	R = Fn9216(m, c+16, 19776970, 3)
	a = m.M
	if R != 0 {
		d = f
		goto a
	}
	S = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if S != 0 {
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = 16
	U = Fn11755(m, T+n, c+n, 19630584)
	a = m.M
	if U != 0 {
		d = f
		goto a
	}
	V = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if V == 0 {
		goto h
	}
	d = 1
	goto a
d:
	j = 19774836
	goto e
f:
	k = 2
	goto g
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 19774971, 1)
	a = m.M
	d = ae
	goto a
}
func Fn11787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, p, c, q, h, r, s, t, u, v, i, b, w, e, x, j int32
	var k, l, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, n, O, P, Q, R, f, S, T, U, o, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, d int32
	var ag int64
	g = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 6
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19777576, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	u = Fn8678(m, c+8, 19776964, h, l0+4, 4985)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if v == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if w&128 != 0 {
		goto c
	}
	e = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i & e
	if j != 0 {
		goto d
	}
	k = 19630303
e:
	if j != 0 {
		goto f
	}
	l = 3
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, k, l)
	a = m.M
	if A != 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19776970, 3)
	a = m.M
	if E != 0 {
		d = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19776222, 2)
	a = m.M
	if I != 0 {
		d = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = Fn11755(m, J+16, K, L)
	a = m.M
	if N != 0 {
		d = e
		goto a
	}
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if X&128 != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19630533, 2)
	a = m.M
	d = ab
	goto a
c:
	n = 1
	if i&n != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, 19630306, 3)
	a = m.M
	if R != 0 {
		d = n
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	S = Fn9216(m, c+16, 19776970, 3)
	a = m.M
	if S != 0 {
		d = f
		goto a
	}
	T = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if T != 0 {
		d = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 16
	V = Fn11755(m, U+o, c+o, 19630584)
	a = m.M
	if V != 0 {
		d = f
		goto a
	}
	W = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if W == 0 {
		goto h
	}
	d = 1
	goto a
d:
	k = 19774836
	goto e
f:
	l = 2
	goto g
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19774971, 1)
	a = m.M
	d = af
	goto a
}
func Fn11910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, e, K, q, f, L, c, k, r, N, s, l, O, P, Q int32
	var R, t, u, S, T, U, v, w, V, n, W, X, x, g, y, Y int32
	var Z, z, aa, ab, A, ac, ad, ae, af, B, C, D, h, E, ag, ah int32
	var F, ai, i, aj, d, o, G, ak, H, p, al, am, an, ao, ap, j int32
	var I int32
	var aq, ar int64
	J = m.G0
	b = J - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != K {
		goto a
	}
	q = 16
	f = l1 + q
	L = m.G0
	c = L - q
	m.G0 = c
	k = 4
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = r << 1
	if uint32(k) < uint32(s) {
		goto e
	}
	l = k
f:
	Fn11529(m, c+k, r, N, l, 4, 16)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O != 1 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, P, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = 1
	u = e + t
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = u
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(S+e<<4))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != t {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(U+u<<4) <= uint32(v) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
h:
	m.G0 = b + 32
	return
e:
	l = s
	goto f
g:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	m.G0 = c + 16
	goto a
b:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto i
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	n = V + 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(n)
	if n&65535 == n {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11917(m, b, b+12, X)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = x
	y = w
j:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(g+4)))
		Fn12726(m, Z)
		a = m.M
	}
	z = y + -1
	if z != 0 {
		g = g + 20
		y = z
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa != 0 {
		Fn12726(m, x)
		a = m.M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ab
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aq
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if B == C {
		goto k
	}
	h = D
	E = B
l:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(h+4)))
		Fn12726(m, ah)
		a = m.M
	}
	F = E + -1
	if F != 0 {
		h = h + 16
		E = F
		goto l
	}
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if ai != 0 {
		j = D
		goto d
	}
	i = l2 + 20
	aj = m.G0
	d = aj - 16
	m.G0 = d
	o = 4
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = G << 1
	if uint32(o) < uint32(H) {
		goto m
	}
	p = o
n:
	Fn11529(m, d+o, G, ak, p, 4, 16)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 1 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(A)
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11917(m, b, b+12, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad != A {
		ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		Fn12726(m, ae)
		a = m.M
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = af
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ar
	goto c
d:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(j))) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = 1
	goto h
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	j = ap
	goto d
m:
	p = H
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao
	m.G0 = d + 16
	goto p
}
func Fn11918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, w, x, e, j, P, y, z, A, Q, B, R, C, S, T int32
	var k, U, D, i, V, c, l, E, W, F, n, X, Y, Z, aa, ab int32
	var o, ac, p, G, q, H, r, ad, f, I, ae, J, af, ag, K, s int32
	var h, ah, ai, d, t, L, aj, N, u, ak, al, am, an, ao, v, ap int32
	var g int32
	var aq, ar, as, at, au, av, aw, ax, ay, az int64
	O = m.G0
	b = O - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l2 + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(j) <= uint32(x) {
		H = w
		r = j
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = w
	z = j
g:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	Q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	B = Q + A<<4
	aq = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(C)
	if R&1 == C {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k != U {
		goto c
	}
	D = 16
	i = b + D
	V = m.G0
	c = V - D
	m.G0 = c
	l = 4
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = E << 1
	if uint32(l) < uint32(F) {
		goto h
	}
	n = l
i:
	Fn11529(m, c+l, E, W, n, 4, 8)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X != 1 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ap = m.G0
	g = ap - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(g))) = 19771672
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19771704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 80
	return
a:
	if r == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f = ad + r<<4
	I = f + -4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(J)
	if ae&1 == J {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+-2))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+-3))))
	K = f + -8
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	h = f + -16
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != ah {
		goto f
	}
	ai = m.G0
	d = ai - 16
	m.G0 = d
	t = 4
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = L << 1
	if uint32(t) < uint32(N) {
		goto l
	}
	u = t
m:
	Fn11529(m, d+t, L, aj, u, 4, 8)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak != 1 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = p
	r = q
	goto a
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	Fn11919(m, b+16, P, e, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == -2 {
		goto p
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	goto d
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = ab + k<<3
	*(*uint8)(unsafe.Add(a, uint32(o)+5)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k + 1
	goto b
h:
	n = F
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	m.G0 = c + 16
	goto c
p:
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(x) < uint32(q) {
		y = p
		z = q
		goto g
	}
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(K))) = s + 1
	ao = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	v = ao + s<<3
	*(*uint8)(unsafe.Add(a, uint32(v)+5)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	goto e
l:
	u = N
	goto m
n:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = an
	m.G0 = d + 16
	goto f
}
func Fn11978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, f, g, i, s, t, u, j, v, k, w, x, y, z, l int32
	var A, B, C, D, E, F, c, e, n, o, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, p, h, T, U, V, W, q int32
	var X, Y, Z, aa int64
	r = m.G0
	b = r - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if v&128 == 0 {
				F = Fn11983(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					X = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b))) = X
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn11983(m, g, b+16)
					a = m.M
					if A != 0 {
						c = l
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 32
			n = f<<5 + -32
			o = c
			for {
				if o&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn11983(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn11983(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				p = n + -32
				if p != 0 {
					e = e + 32
					n = p
					o = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		q = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		q = W
	}
	m.G0 = b + 32
	return q
}
func Fn12088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a8, b, r, h, a9, ba, bb, ai, bc, aj, ak, al, bd, be, am, an int32
	var p, bf, c, ao, k, ap, aq, ar, bg, s, t, as, bh, u, at, bi int32
	var bj, v, w, au, bk, x, av, bl, bm, y, z, aw, bn, A, ax, bo int32
	var B, bp, bq, br, bs, bt, d, ay, l, az, aA, aB, bu, C, D, aC int32
	var bv, E, aD, bw, bx, F, G, aE, by, H, aF, bz, bA, I, J, aG int32
	var bB, K, aH, bC, L, i, aI, aJ, g, aK, bD, bE, aL, q, bF, e int32
	var aM, n, aN, aO, aP, bG, N, O, aQ, bH, P, aR, bI, bJ, Q, R int32
	var aS, bK, S, aT, bL, bM, T, U, aU, bN, V, aV, bO, W, bP, bQ int32
	var bR, bS, bT, f, aW, o, aX, aY, aZ, bU, X, Y, a0, bV, Z, a1 int32
	var bW, bX, aa, ab, a2, bY, ac, a3, bZ, b0, ad, ae, a4, b1, af, a5 int32
	var b2, ag, b3, b4, b5, b6, j, a6, ah, b7, b8, b9, ca, a7 int32
	var cb, cc, cd int64
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ai = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, a9, 20106744, 1)
	a = m.M
	if r != 0 {
		goto h
	}
	ah = ai
c:
	if ah != 0 {
		a7 = 1
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b7, 20106745, 1)
	a = m.M
	a7 = ca
i:
	m.G0 = b + 32
	return a7
h:
	if ai != 0 {
		i = 1
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bc&128 == 0 {
		goto j
	}
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, ak, 19775650, aj)
	a = m.M
	if be != 0 {
		i = aj
		goto a
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	an = 16
	p = b + an
	bf = m.G0
	c = bf - an
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ao&33554432 != 0 {
		goto k
	}
	if ao&67108864 != 0 {
		goto l
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(k) < 10 {
		s = 3
		t = k
		goto m
	}
	ap = 1
	aq = 100
	ar = base.I32_div_u_s(k, aq)
	bg = int32(*(*uint16)(unsafe.Add(a, uint32((k-ar*aq)&255<<(uint(ap)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bg)
	s = ap
	t = ar
m:
	if k == 0 {
		goto n
	}
	if t == 0 {
		u = s
		goto o
	}
n:
	as = s + -1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+as))) = uint8(bh)
	u = as
o:
	at = 1
	bi = Fn9165(m, p, at, at, 0, c+11+u, u^3)
	a = m.M
	B = bi
d:
	m.G0 = c + 16
	if B != 0 {
		i = am
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, bp, 19630309, 2)
	a = m.M
	i = bs
a:
	if r == 1 {
		ah = i
		goto c
	}
	aI = i
	aJ = r + -1
	g = h + 1
p:
	aK = 1
	if aI&aK != 0 {
		j = aK
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bD&128 == 0 {
		goto q
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	aL = 16
	q = b + aL
	bF = m.G0
	e = bF - aL
	m.G0 = e
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aM&33554432 != 0 {
		goto r
	}
	if aM&67108864 != 0 {
		goto s
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(n) < 10 {
		N = 3
		O = n
		goto t
	}
	aN = 1
	aO = 100
	aP = base.I32_div_u_s(n, aO)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32((n-aP*aO)&255<<(uint(aN)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bG)
	N = aN
	O = aP
t:
	if n == 0 {
		goto u
	}
	if O == 0 {
		P = N
		goto v
	}
u:
	aQ = N + -1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aQ))) = uint8(bH)
	P = aQ
v:
	aR = 1
	bI = Fn9165(m, q, aR, aR, 0, e+11+P, P^3)
	a = m.M
	W = bI
e:
	m.G0 = e + 16
	if W == 0 {
		goto w
	}
	j = 1
b:
	a6 = aJ + -1
	if a6 != 0 {
		aI = j
		aJ = a6
		g = g + 1
		goto p
	}
	ah = j
	goto c
j:
	bt = m.G0
	d = bt - 16
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay&33554432 != 0 {
		goto x
	}
	if ay&67108864 != 0 {
		goto y
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(l) < 10 {
		C = 3
		D = l
		goto z
	}
	az = 1
	aA = 100
	aB = base.I32_div_u_s(l, aA)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32((l-aB*aA)&255<<(uint(az)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bu)
	C = az
	D = aB
z:
	if l == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aC = C + -1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aC))) = uint8(bv)
	E = aC
B:
	aD = 1
	bw = Fn9165(m, l1, aD, aD, 0, d+11+E, E^3)
	a = m.M
	L = bw
f:
	m.G0 = d + 16
	i = L
	goto a
l:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = 3
	z = bm
C:
	aw = 15
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z&aw)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+y+-2))) = uint8(bn)
	A = y + -1
	ax = int32(uint32(z)>>4) & aw
	if ax != 0 {
		y = A
		z = ax
		goto C
	}
	bo = Fn9165(m, p, 1, 20106596, 2, c+14+A+-1, 3-A)
	a = m.M
	B = bo
	goto d
k:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = 3
	w = bj
D:
	au = 15
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(w&au)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+v+-2))) = uint8(bk)
	x = v + -1
	av = int32(uint32(w)>>4) & au
	if av != 0 {
		v = x
		w = av
		goto D
	}
	bl = Fn9165(m, p, 1, 20106596, 2, c+9+x+-1, 3-x)
	a = m.M
	B = bl
	goto d
y:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	I = 3
	J = bA
E:
	aG = 15
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(J&aG)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bB)
	K = I + -1
	aH = int32(uint32(J)>>4) & aG
	if aH != 0 {
		I = K
		J = aH
		goto E
	}
	bC = Fn9165(m, l1, 1, 20106596, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bC
	goto f
x:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	F = 3
	G = bx
F:
	aE = 15
	by = int32(*(*uint8)(unsafe.Add(a, uint32(G&aE)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(by)
	H = F + -1
	aF = int32(uint32(G)>>4) & aE
	if aF != 0 {
		F = H
		G = aF
		goto F
	}
	bz = Fn9165(m, l1, 1, 20106596, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bz
	goto f
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, b3, 19630309, 2)
	a = m.M
	j = b6
	goto b
q:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, bP, 19774836, 2)
	a = m.M
	if bS != 0 {
		j = 1
		goto b
	}
	bT = m.G0
	f = bT - 16
	m.G0 = f
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aW&33554432 != 0 {
		goto G
	}
	if aW&67108864 != 0 {
		goto H
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(o) < 10 {
		X = 3
		Y = o
		goto I
	}
	aX = 1
	aY = 100
	aZ = base.I32_div_u_s(o, aY)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32((o-aZ*aY)&255<<(uint(aX)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bU)
	X = aX
	Y = aZ
I:
	if o == 0 {
		goto J
	}
	if Y == 0 {
		Z = X
		goto K
	}
J:
	a0 = X + -1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a0))) = uint8(bV)
	Z = a0
K:
	a1 = 1
	bW = Fn9165(m, l1, a1, a1, 0, f+11+Z, Z^3)
	a = m.M
	ag = bW
g:
	m.G0 = f + 16
	j = ag
	goto b
s:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	T = 3
	U = bM
L:
	aU = 15
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(U&aU)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+T+-2))) = uint8(bN)
	V = T + -1
	aV = int32(uint32(U)>>4) & aU
	if aV != 0 {
		T = V
		U = aV
		goto L
	}
	bO = Fn9165(m, q, 1, 20106596, 2, e+14+V+-1, 3-V)
	a = m.M
	W = bO
	goto e
r:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Q = 3
	R = bJ
M:
	aS = 15
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(R&aS)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+Q+-2))) = uint8(bK)
	S = Q + -1
	aT = int32(uint32(R)>>4) & aS
	if aT != 0 {
		Q = S
		R = aT
		goto M
	}
	bL = Fn9165(m, q, 1, 20106596, 2, e+9+S+-1, 3-S)
	a = m.M
	W = bL
	goto e
H:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ad = 3
	ae = b0
N:
	a4 = 15
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae&a4)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ad+-2))) = uint8(b1)
	af = ad + -1
	a5 = int32(uint32(ae)>>4) & a4
	if a5 != 0 {
		ad = af
		ae = a5
		goto N
	}
	b2 = Fn9165(m, l1, 1, 20106596, 2, f+14+af+-1, 3-af)
	a = m.M
	ag = b2
	goto g
G:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aa = 3
	ab = bX
O:
	a2 = 15
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ab&a2)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+aa+-2))) = uint8(bY)
	ac = aa + -1
	a3 = int32(uint32(ab)>>4) & a2
	if a3 != 0 {
		aa = ac
		ab = a3
		goto O
	}
	bZ = Fn9165(m, l1, 1, 20106596, 2, f+9+ac+-1, 3-ac)
	a = m.M
	ag = bZ
	goto g
}
func Fn12095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, f, g, r, s, t, i, u, j, v, w, x, y, k, z int32
	var A, B, C, D, E, c, e, l, n, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, d, o, h, S, T, U, V, p int32
	var W, X, Y, Z int64
	q = m.G0
	b = q - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 20106744, 1)
	a = m.M
	if f != 0 {
		if i != 0 {
			c = 1
		} else {
			u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if u&128 == 0 {
				E = Fn12096(m, g, l1)
				a = m.M
				c = E
			} else {
				j = 1
				v = *(*int32)(unsafe.Add(a, uint32(l1)))
				w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19775650, j)
				a = m.M
				if y != 0 {
					c = j
				} else {
					W = *(*int64)(unsafe.Add(a, uint32(l1)))
					k = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
					*(*int64)(unsafe.Add(a, uint32(b))) = W
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					z = Fn12096(m, g, b+16)
					a = m.M
					if z != 0 {
						c = k
					} else {
						A = *(*int32)(unsafe.Add(a, uint32(b)+16))
						B = *(*int32)(unsafe.Add(a, uint32(b)+20))
						C = *(*int32)(unsafe.Add(a, uint32(B)+12))
						D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19630309, 2)
						a = m.M
						c = D
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 2
			l = f<<1 + -2
			n = c
			for {
				if n&1 == 0 {
					F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if F&128 == 0 {
						I = *(*int32)(unsafe.Add(a, uint32(l1)))
						J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						K = *(*int32)(unsafe.Add(a, uint32(J)+12))
						L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19774836, 2)
						a = m.M
						if L != 0 {
							d = 1
						} else {
							N = Fn12096(m, e, l1)
							a = m.M
							d = N
						}
					} else {
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						G = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(G)
						*(*int64)(unsafe.Add(a, uint32(b))) = Y
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						H = Fn12096(m, e, b+16)
						a = m.M
						if H == 0 {
							O = *(*int32)(unsafe.Add(a, uint32(b)+16))
							P = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
							R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, 19630309, 2)
							a = m.M
							d = R
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				o = l + -2
				if o != 0 {
					e = e + 2
					l = o
					n = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = i
	}
	if h != 0 {
		p = 1
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l1)))
		T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		U = *(*int32)(unsafe.Add(a, uint32(T)+12))
		V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 20106745, 1)
		a = m.M
		p = V
	}
	m.G0 = b + 32
	return p
}
func Fn12136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a8, b, r, h, a9, ba, bb, ai, bc, aj, ak, al, bd, be, am, an int32
	var p, bf, c, ao, k, ap, aq, ar, bg, s, t, as, bh, u, at, bi int32
	var bj, v, w, au, bk, x, av, bl, bm, y, z, aw, bn, A, ax, bo int32
	var B, bp, bq, br, bs, bt, d, ay, l, az, aA, aB, bu, C, D, aC int32
	var bv, E, aD, bw, bx, F, G, aE, by, H, aF, bz, bA, I, J, aG int32
	var bB, K, aH, bC, L, i, aI, aJ, g, aK, bD, bE, aL, q, bF, e int32
	var aM, n, aN, aO, aP, bG, N, O, aQ, bH, P, aR, bI, bJ, Q, R int32
	var aS, bK, S, aT, bL, bM, T, U, aU, bN, V, aV, bO, W, bP, bQ int32
	var bR, bS, bT, f, aW, o, aX, aY, aZ, bU, X, Y, a0, bV, Z, a1 int32
	var bW, bX, aa, ab, a2, bY, ac, a3, bZ, b0, ad, ae, a4, b1, af, a5 int32
	var b2, ag, b3, b4, b5, b6, j, a6, ah, b7, b8, b9, ca, a7 int32
	var cb, cc, cd int64
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ai = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, a9, 20106744, 1)
	a = m.M
	if r != 0 {
		goto h
	}
	ah = ai
c:
	if ah != 0 {
		a7 = 1
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b7, 20106745, 1)
	a = m.M
	a7 = ca
i:
	m.G0 = b + 32
	return a7
h:
	if ai != 0 {
		i = 1
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bc&128 == 0 {
		goto j
	}
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, ak, 19775650, aj)
	a = m.M
	if be != 0 {
		i = aj
		goto a
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	an = 16
	p = b + an
	bf = m.G0
	c = bf - an
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ao&33554432 != 0 {
		goto k
	}
	if ao&67108864 != 0 {
		goto l
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(k) < 10 {
		s = 3
		t = k
		goto m
	}
	ap = 1
	aq = 100
	ar = base.I32_div_u_s(k, aq)
	bg = int32(*(*uint16)(unsafe.Add(a, uint32((k-ar*aq)&255<<(uint(ap)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bg)
	s = ap
	t = ar
m:
	if k == 0 {
		goto n
	}
	if t == 0 {
		u = s
		goto o
	}
n:
	as = s + -1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+as))) = uint8(bh)
	u = as
o:
	at = 1
	bi = Fn9165(m, p, at, at, 0, c+11+u, u^3)
	a = m.M
	B = bi
d:
	m.G0 = c + 16
	if B != 0 {
		i = am
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, bp, 19630309, 2)
	a = m.M
	i = bs
a:
	if r == 1 {
		ah = i
		goto c
	}
	aI = i
	aJ = r + -1
	g = h + 1
p:
	aK = 1
	if aI&aK != 0 {
		j = aK
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bD&128 == 0 {
		goto q
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	aL = 16
	q = b + aL
	bF = m.G0
	e = bF - aL
	m.G0 = e
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aM&33554432 != 0 {
		goto r
	}
	if aM&67108864 != 0 {
		goto s
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(n) < 10 {
		N = 3
		O = n
		goto t
	}
	aN = 1
	aO = 100
	aP = base.I32_div_u_s(n, aO)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32((n-aP*aO)&255<<(uint(aN)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bG)
	N = aN
	O = aP
t:
	if n == 0 {
		goto u
	}
	if O == 0 {
		P = N
		goto v
	}
u:
	aQ = N + -1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aQ))) = uint8(bH)
	P = aQ
v:
	aR = 1
	bI = Fn9165(m, q, aR, aR, 0, e+11+P, P^3)
	a = m.M
	W = bI
e:
	m.G0 = e + 16
	if W == 0 {
		goto w
	}
	j = 1
b:
	a6 = aJ + -1
	if a6 != 0 {
		aI = j
		aJ = a6
		g = g + 1
		goto p
	}
	ah = j
	goto c
j:
	bt = m.G0
	d = bt - 16
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay&33554432 != 0 {
		goto x
	}
	if ay&67108864 != 0 {
		goto y
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(l) < 10 {
		C = 3
		D = l
		goto z
	}
	az = 1
	aA = 100
	aB = base.I32_div_u_s(l, aA)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32((l-aB*aA)&255<<(uint(az)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bu)
	C = az
	D = aB
z:
	if l == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aC = C + -1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aC))) = uint8(bv)
	E = aC
B:
	aD = 1
	bw = Fn9165(m, l1, aD, aD, 0, d+11+E, E^3)
	a = m.M
	L = bw
f:
	m.G0 = d + 16
	i = L
	goto a
l:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = 3
	z = bm
C:
	aw = 15
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z&aw)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+y+-2))) = uint8(bn)
	A = y + -1
	ax = int32(uint32(z)>>4) & aw
	if ax != 0 {
		y = A
		z = ax
		goto C
	}
	bo = Fn9165(m, p, 1, 20106596, 2, c+14+A+-1, 3-A)
	a = m.M
	B = bo
	goto d
k:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = 3
	w = bj
D:
	au = 15
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(w&au)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+v+-2))) = uint8(bk)
	x = v + -1
	av = int32(uint32(w)>>4) & au
	if av != 0 {
		v = x
		w = av
		goto D
	}
	bl = Fn9165(m, p, 1, 20106596, 2, c+9+x+-1, 3-x)
	a = m.M
	B = bl
	goto d
y:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	I = 3
	J = bA
E:
	aG = 15
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(J&aG)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bB)
	K = I + -1
	aH = int32(uint32(J)>>4) & aG
	if aH != 0 {
		I = K
		J = aH
		goto E
	}
	bC = Fn9165(m, l1, 1, 20106596, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bC
	goto f
x:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	F = 3
	G = bx
F:
	aE = 15
	by = int32(*(*uint8)(unsafe.Add(a, uint32(G&aE)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(by)
	H = F + -1
	aF = int32(uint32(G)>>4) & aE
	if aF != 0 {
		F = H
		G = aF
		goto F
	}
	bz = Fn9165(m, l1, 1, 20106596, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bz
	goto f
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, b3, 19630309, 2)
	a = m.M
	j = b6
	goto b
q:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, bP, 19774836, 2)
	a = m.M
	if bS != 0 {
		j = 1
		goto b
	}
	bT = m.G0
	f = bT - 16
	m.G0 = f
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aW&33554432 != 0 {
		goto G
	}
	if aW&67108864 != 0 {
		goto H
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(o) < 10 {
		X = 3
		Y = o
		goto I
	}
	aX = 1
	aY = 100
	aZ = base.I32_div_u_s(o, aY)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32((o-aZ*aY)&255<<(uint(aX)%32))+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bU)
	X = aX
	Y = aZ
I:
	if o == 0 {
		goto J
	}
	if Y == 0 {
		Z = X
		goto K
	}
J:
	a0 = X + -1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a0))) = uint8(bV)
	Z = a0
K:
	a1 = 1
	bW = Fn9165(m, l1, a1, a1, 0, f+11+Z, Z^3)
	a = m.M
	ag = bW
g:
	m.G0 = f + 16
	j = ag
	goto b
s:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	T = 3
	U = bM
L:
	aU = 15
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(U&aU)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+T+-2))) = uint8(bN)
	V = T + -1
	aV = int32(uint32(U)>>4) & aU
	if aV != 0 {
		T = V
		U = aV
		goto L
	}
	bO = Fn9165(m, q, 1, 20106596, 2, e+14+V+-1, 3-V)
	a = m.M
	W = bO
	goto e
r:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Q = 3
	R = bJ
M:
	aS = 15
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(R&aS)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+Q+-2))) = uint8(bK)
	S = Q + -1
	aT = int32(uint32(R)>>4) & aS
	if aT != 0 {
		Q = S
		R = aT
		goto M
	}
	bL = Fn9165(m, q, 1, 20106596, 2, e+9+S+-1, 3-S)
	a = m.M
	W = bL
	goto e
H:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ad = 3
	ae = b0
N:
	a4 = 15
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae&a4)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ad+-2))) = uint8(b1)
	af = ad + -1
	a5 = int32(uint32(ae)>>4) & a4
	if a5 != 0 {
		ad = af
		ae = a5
		goto N
	}
	b2 = Fn9165(m, l1, 1, 20106596, 2, f+14+af+-1, 3-af)
	a = m.M
	ag = b2
	goto g
G:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aa = 3
	ab = bX
O:
	a2 = 15
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ab&a2)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+aa+-2))) = uint8(bY)
	ac = aa + -1
	a3 = int32(uint32(ab)>>4) & a2
	if a3 != 0 {
		aa = ac
		ab = a3
		goto O
	}
	bZ = Fn9165(m, l1, 1, 20106596, 2, f+9+ac+-1, 3-ac)
	a = m.M
	ag = bZ
	goto g
}
func Fn12188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, af, k, d, H, I, J, h, l, K, f, L, e, i, n, ag int32
	var x, N, o, p, ah, y, O, P, Q, q, R, S, ai, T, aj, r int32
	var U, z, A, g, s, ak, B, t, j, b, C, D, E, V, W, X int32
	var Y, Z, F, aa, u, ab, al, am, an, ac, ad, ae, G, v, w int32
	c = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if af == c {
		goto h
	}
	v = c
	w = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(H) < uint32(d) {
		u = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) < uint32(I) {
		u = c
		goto b
	}
	J = l1 + 20
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(J+h+-1))))
	K = l * 16843009
	f = I
	L = c
i:
	e = k + f
	i = d - f
	if 7 < uint32(i) {
		goto j
	}
	if d == f {
		t = L
		goto c
	}
	n = 0
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	if ag == l {
		j = n
		goto d
	}
	x = n + 1
	if i != x {
		n = x
		goto k
	}
	t = x
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	u = t
b:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+37)) = uint8(ab)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if al != ab {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = am
	G = an
m:
	v = k + G
	w = ae - G
	goto a
n:
	u = j
	goto b
d:
	b = f + j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	if uint32(b) < uint32(h) {
		goto e
	}
	if uint32(H) < uint32(b) {
		goto e
	}
	C = 0
	if h == C {
		F = C
		goto f
	}
	D = k + (b - h)
	E = J
	V = h
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if W != X {
		goto p
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		D = D + Y
		E = E + Y
		V = Z
		goto o
	}
	F = C
f:
	if F != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	v = k + aa
	w = b - aa
	goto a
q:
	j = s + g
	goto d
j:
	N = (e + 3) & -4
	if N == e {
		goto r
	}
	o = N - e
	p = 0
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+p))))
	if ah == l {
		j = p
		goto d
	}
	y = p + 1
	if o != y {
		p = y
		goto s
	}
	O = i + -8
	if uint32(O) < uint32(o) {
		A = y
		g = o
		goto g
	}
	P = o
	Q = O
t:
	q = P
u:
	R = 16843008
	S = e + q
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	T = ai ^ K
	aj = *(*int32)(unsafe.Add(a, uint32(S+4)))
	r = aj ^ K
	U = -2139062144
	if (R-T|T)&(R-r|r)&U != U {
		A = r
		g = q
		goto g
	}
	z = q + 8
	if uint32(z) <= uint32(Q) {
		q = z
		goto u
	}
	A = r
	g = z
g:
	if i == g {
		t = A
		goto c
	}
	s = 0
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+g+s))))
	if ak == l {
		goto q
	}
	B = s + 1
	if d-g-f != B {
		s = B
		goto v
	}
	t = B
	goto c
r:
	P = 0
	Q = i + -8
	goto t
e:
	if uint32(b) <= uint32(d) {
		f = b
		L = j
		goto i
	}
	goto n
p:
	F = W - X
	goto f
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ac == ad {
		v = c
		w = u
		goto a
	}
	ae = ac
	G = ad
	goto m
}
