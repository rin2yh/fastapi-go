//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41"
	"math"
	"unsafe"
)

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
	Fn5245(m, 16794901, 17018182)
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
	a1 = Fn66(m, 1, 17, l0)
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
	Fn4467(m, aP, 16891482)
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
	Fn4007(m, b)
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
	Fn5245(m, 16794901, 17018182)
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
	aw = 16882338
	by = m.G0
	j = by - 16
	m.G0 = j
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz == e {
		goto X
	}
	bA = Fn4469(m)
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
	Fn4467(m, a7, 16891482)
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
	Fn4007(m, d)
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
func Fn279(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, h, n, D, E, as, F, G, H, I, at, au, i, av, J int32
	var aw, ax, r, ay, K, az, aA, aB, aC, L, o, N, aD, aE, aF, s int32
	var aG, e, aH, aI, O, P, aJ, aK, Q, aL, aM, aN, aO, R, j, S int32
	var aP, aQ, aR, t, aS, T, aT, U, V, u, W, v, aU, w, X, x int32
	var Y, Z, k, aV, aa, aW, aX, aY, aZ, a0, d, p, a1, f, a2, ab int32
	var a3, ac, a4, ad, a5, ae, af, a6, a7, a8, l, a9, ag, ba, bb, y int32
	var bc, ah, bd, be, bf, bg, ai, q, bh, aj, z, ak, bi, bj, bk, A int32
	var bl, bm, bn, bo, al, c, am, bp, an, bq, g, br, ao, bs, ap, bt int32
	var aq, b, ar, bu int32
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if au == 0 {
		goto n
	}
	b = 0
a:
	ar = l0 + 88
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + -1
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, at, 16891482)
	a = m.M
	goto g
m:
	n = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(h+788)))
	E = 8192
	if uint32(D+E) < uint32(n) {
		I = 0
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if as != 0 {
		G = 1
		H = D
		goto p
	}
	Fn4007(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = base.B2i32(uint32(n) <= uint32(F+E))
	H = F
p:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(n))
o:
	m.G0 = n
	if I == 0 {
		goto g
	}
	goto f
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != av {
		r = 0
		goto q
	}
	J = 0
	aw = Fn64(m, l0)
	a = m.M
	if aw < J {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	r = ax
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ay+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(K+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(K+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aB == 0 {
		L = r
		goto h
	}
	if r == 0 {
		goto s
	}
	b = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = J
	goto a
h:
	o = 0
	if L != 0 {
		b = o
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != aD {
		s = N
		goto t
	}
	aE = Fn64(m, l0)
	a = m.M
	if aE < 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = aF
t:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(aG+s<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH != 1 {
		R = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	aI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	O = Fn793(m, aI)
	a = m.M
	if O != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
c:
	if j == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aP {
		t = S
		goto w
	}
	aQ = Fn64(m, l0)
	a = m.M
	if aQ < 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = aR
w:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aS+t<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if aT != 22 {
		U = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	U = T
y:
	V = U
z:
	if V == 0 {
		goto d
	}
	u = Fn165(m, l0)
	a = m.M
	if u == 0 {
		goto d
	}
	W = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < W {
		k = W
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + aU + -4
	X = v
A:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(Y+-4) < 3 {
		goto B
	}
	if Y != 0 {
		k = x
		goto j
	}
B:
	Z = X + -1
	if 0 < Z {
		w = w + -4
		X = Z
		goto A
	}
	k = x
j:
	if k == 0 {
		b = o
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aa = 20
	aW = *(*int32)(unsafe.Add(a, uint32(k+aa)))
	aX = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if u != 0 {
		goto C
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, a0, 16919598)
	a = m.M
	p = aZ
k:
	if p != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn5197(m, a1, 8)
	a = m.M
	if f == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 1
E:
	if f == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		b = f
		goto a
	}
F:
	ab = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if ac == ab {
		ad = ab
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = a4
G:
	if ad == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
s:
	Fn281(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	L = aC
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 != 0 {
		b = o
		goto a
	}
	ae = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	if af == 4000 {
		goto H
	}
	a6 = Fn5331(m)
	a = m.M
	a7 = Fn4006(m, a6, 1)
	a = m.M
	if a7 == 0 {
		goto I
	}
H:
	Fn95(m, l0)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != a9 {
		y = 0
		goto J
	}
	ag = 0
	ba = Fn64(m, l0)
	a = m.M
	if ba < ag {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	y = bb
J:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(bc+l<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	be = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bf == 0 {
		ai = y
		goto L
	}
	if y != 0 {
		goto e
	}
	Fn257(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ai = bg
L:
	q = 0
	if ai != 0 {
		c = q
		goto b
	}
	bh = Fn70(m, l0, 16)
	a = m.M
	if bh == 0 {
		goto l
	}
	aj = Fn165(m, l0)
	a = m.M
	if aj == 0 {
		goto l
	}
	z = Fn76(m, l0)
	a = m.M
	if z == 0 {
		c = q
		goto b
	}
	ak = 20
	bi = *(*int32)(unsafe.Add(a, uint32(z+ak)))
	bj = *(*int32)(unsafe.Add(a, uint32(z+24)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	A = Fn3794(m, aj, 1, be, bd, bi, bj, bk)
	a = m.M
	if A == 0 {
		goto M
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bl == 0 {
		c = A
		goto b
	}
M:
	bm = Fn4469(m)
	a = m.M
	if bm == 0 {
		c = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	c = 0
b:
	am = l0 + 88
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bp + -1
	if c == 0 {
		goto N
	}
	an = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, bq, 8)
	a = m.M
	if g == an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g+4))) = an
O:
	if g == 0 {
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if br == 0 {
		b = g
		goto a
	}
P:
	ao = 0
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(bs+88)))
	if ap == ao {
		aq = ao
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bt
Q:
	if aq == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto c
i:
	j = R
	goto c
v:
	P = Fn75(m, l0, O)
	a = m.M
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		j = 0
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	Q = 20
	aL = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	aM = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	aO = Fn3795(m, P, 1, aJ, aK, aL, aM, aN)
	a = m.M
	R = aO
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto z
C:
	d = Fn5197(m, aY, 24)
	a = m.M
	if d == 0 {
		p = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aX
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(d+12))) = az
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aA
	*(*int32)(unsafe.Add(a, uint32(d+4))) = u
	p = d
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	b = o
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = ag
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bn = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bn == 0 {
		c = q
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo != 0 {
		c = q
		goto b
	}
	al = Fn258(m, l0)
	a = m.M
	if al != 0 {
		c = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	goto e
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, aq, 16891482)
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
	Fn4007(m, e)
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
	G = Fn793(m, aD)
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
	Fn5245(m, 16794901, 17018182)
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
	aJ = Fn3795(m, H, 1, aE, aF, aG, aH, aI)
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
	Fn4467(m, a4, 16875858)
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
	Fn4467(m, aL, 16891482)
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
	Fn4007(m, h)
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
	b = Fn5197(m, a2, 28)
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
	b = Fn2581(m, c, h)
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
func Fn548(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn540(m, l0, l1, 8)
	a = m.M
	if p != 19620436 {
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
	Fn2323(m, 19620436)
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
	d = Fn509(m, l1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 17003215
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = Fn4454(m, aQ, 17025835, b)
	a = m.M
	c = aP
	goto a
j:
	aI = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = Fn4454(m, aK, 17024815, b+16)
	a = m.M
	c = aJ
	goto a
h:
	aE = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = Fn4454(m, aG, 17024815, b+32)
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
	A = Fn1792(m, d)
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
	ah = Fn4470(m, C, ag)
	a = m.M
	if ah == af {
		goto b
	}
	Fn4460(m, l)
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
	Fn2323(m, d)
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
	al = Fn4459(m, l, z, 16846570, j)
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
	e = Fn509(m, l0)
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
	N = Fn1792(m, e)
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
	aw = Fn4470(m, P, av)
	a = m.M
	if aw == au {
		goto c
	}
	Fn4460(m, o)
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
	Fn2323(m, e)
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
	aA = Fn4459(m, o, L, 16846570, k)
	a = m.M
	goto c
x:
	Q = -2147483648
	goto y
}
func Fn586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, g, p, q, r, Q, s, R, e, t, u, v, w, h, x, S int32
	var y, T, U, V, W, i, j, X, Y, f, Z, z, k, A, B, d int32
	var aa, C, D, l, n, E, b, ab, F, G, H, I, J, ac, o, K int32
	var L, N, O, ad, ae, af, ag, ah, c int32
	_, _, _ = Z, aa, ah
	P = m.G0
	g = P - 16
	m.G0 = g
	if l0 != 0 {
		goto g
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if r == p {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if Q != 0 {
		c = p
		goto a
	}
h:
	s = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	e = Fn3310(m, 16896653)
	a = m.M
	if e == s {
		goto e
	}
	Fn4458(m, q, R, e)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	c = s
a:
	m.G0 = g + 16
	return c
g:
	v = l0 + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if h == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if x == 0 {
		goto i
	}
	S = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = S
	goto a
b:
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = Fn4454(m, ag, 16927075, g)
	a = m.M
	c = af
	goto a
i:
	y = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if y != 0 {
		T = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		c = T
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if U&32 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if V == 0 {
		goto b
	}
	if 1029 < uint32(l1+5) {
		goto j
	}
	b = l1<<4 + 19674560
c:
	if b == 0 {
		c = 0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(ab+48)))
	if F == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if G == 0 {
		goto d
	}
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if H != 19620436 {
		o = H
		goto k
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = J
	if J != 0 {
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
d:
	ac = Fn540(m, l0, b, 8)
	a = m.M
	o = ac
k:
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
	if o != 19620436 {
		c = o
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = O
	if O != 0 {
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	goto b
j:
	if 2147483646 < uint32(l1+1073741823) {
		goto l
	}
	W = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if j == W {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = Y + -1
	Fn2386(m, j)
	a = m.M
	k = j
n:
	A = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = l1 ^ A - A
	B = 8
	*(*int32)(unsafe.Add(a, uint32(k+B))) = int32(uint32(l1)>>30)&2 | B
	b = k
	goto c
l:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto o
	}
	aa = Fn4493(m)
	a = m.M
	b = 0
	goto c
m:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		Z = Fn4493(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = z + 1
p:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto n
o:
	C = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = D + 1
q:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(l1)>>30)&2 | 16
	l = d + 12
	n = l1 ^ C - C
r:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	E = int32(uint32(n) >> 30)
	if E != 0 {
		l = l + 4
		n = E
		goto r
	}
	b = d
	goto c
}
func Fn675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, A, b, j, B, k, C, l, D, n, E, F, G, H, I, o int32
	var p, J, K, e, L, N, c, O, P, Q, R, f, q, S, r, s int32
	var t, g, u, v, w, h, x, T, y, U, z, V, W, X, d, Y int32
	var Z int32
	_, _ = I, K
	i = 0
	A = m.G0
	b = A - 96
	m.G0 = b
	j = -1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = Fn524(m, l0, b+52, i)
	a = m.M
	if B != 0 {
		goto c
	}
	k = 0
	C = Fn524(m, l1, b+8, k)
	a = m.M
	if C == k {
		goto d
	}
c:
	l = 4
	D = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	n = 12
	E = *(*int32)(unsafe.Add(a, uint32(D+n)))
	F = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	G = *(*int32)(unsafe.Add(a, uint32(F+n)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4454(m, H, 16831523, b)
	a = m.M
	d = i
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == -1 {
		goto e
	}
	Fn519(m, b+52)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z == -1 {
		goto f
	}
	Fn519(m, b+8)
	a = m.M
f:
	m.G0 = b + 96
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if !(o <= 2147483630-p) {
		J = *(*int32)(unsafe.Add(a, _consts[1]))
		K = Fn1228(m, J)
		a = m.M
		d = 0
		goto a
	}
	e = p + o
	if !(-1 < e) {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, N, 16883941)
		a = m.M
		d = L
		goto a
	}
	c = Fn2328(m, 19573120)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 0
	if -1 < e {
		goto g
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, P, 16883995)
	a = m.M
	g = O
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = g
	if g != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto i
	}
	d = 0
	goto a
g:
	if e == 0 {
		g = 19690960
		goto b
	}
	if !(uint32(e) < 2147483631) {
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, R, 16905618)
		a = m.M
		g = Q
		goto b
	}
	f = Fn2589(m, e+17)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = q + 1
k:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e+16))) = uint8(S)
	s = f
l:
	t = s
m:
	g = t
	goto b
j:
	r = Fn4493(m)
	a = m.M
	if r != 0 {
		s = r
		goto l
	}
	t = 0
	goto m
h:
	w = 16
	h = g + w
	*(*int32)(unsafe.Add(a, uint32(c+20))) = h
	*(*int32)(unsafe.Add(a, uint32(c+w))) = h
	x = 8
	T = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = T
	*(*int32)(unsafe.Add(a, uint32(c+x))) = e
	if h == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryCopy(m, h, U, y)
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z == 0 {
		d = c
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, V+W, X, z)
	d = c
	goto a
i:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		d = 0
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = 0
	goto a
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, e, c, V, v, w, b, W, X, Y, Z, i, x, aa, y, z int32
	var A, j, B, q, C, D, r, E, ab, s, F, G, H, I, ac, ad int32
	var ae, af, ag, ah, ai, J, g, n, K, f, t, l, o, h, aj, ak int32
	var al, L, am, an, N, ao, O, ap, P, aq, Q, ar, as, p, at, R int32
	var u, S, T, k, au, d int32
	_, _ = ag, ar
	U = m.G0
	e = U - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	if l3 != l0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if -1 < c {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, V, 16883941)
	a = m.M
	d = -1
a:
	m.G0 = e + 48
	return d
j:
	if l3 != 0 {
		goto l
	}
	H = 0
	J = H
	g = H
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < n {
		goto n
	}
	K = n
o:
	if l1 < 0 {
		goto p
	}
	f = K
q:
	if f < l2 {
		goto r
	}
	t = f
s:
	if t < n {
		goto t
	}
	l = n
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = g + (f - l)
	if -1 < h {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aj < 1 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, ak, 16923658)
	a = m.M
	k = -1
b:
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if au == -1 {
		d = k
		goto a
	}
	Fn519(m, e+4)
	a = m.M
	d = k
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	w = -1
	b = Fn2328(m, 19573120)
	a = m.M
	if b == 0 {
		d = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < c {
		goto x
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, X, 16883995)
	a = m.M
	j = W
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	if j != 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		d = w
		goto a
	}
	q = -1
	C = B + q
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		d = q
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = q
	goto a
x:
	if c == 0 {
		j = 19690960
		goto c
	}
	if !(uint32(c) < 2147483631) {
		Y = 0
		Z = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, Z, 16905618)
		a = m.M
		j = Y
		goto c
	}
	i = Fn2589(m, c+17)
	a = m.M
	if i == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19575216
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < x {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = x + 1
A:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i+c+16))) = uint8(aa)
	z = i
B:
	A = z
C:
	j = A
	goto c
z:
	y = Fn4493(m)
	a = m.M
	if y != 0 {
		z = y
		goto B
	}
	A = 0
	goto C
y:
	D = 16
	r = j + D
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(b+D))) = r
	E = 8
	ab = *(*int32)(unsafe.Add(a, uint32(j+E)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+E))) = c
	if v == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, r, v, c)
d:
	s = Fn692(m, l0, l1, l2, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		d = s
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		d = s
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = s
	goto a
l:
	I = 0
	ac = Fn524(m, l3, e+4, I)
	a = m.M
	if ac != I {
		ad = *(*int32)(unsafe.Add(a, uint32(l3+4)))
		ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
		*(*int32)(unsafe.Add(a, uint32(e))) = ae
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = Fn4454(m, af, 16831553, e)
		a = m.M
		d = -1
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = ah
	g = ai
	goto m
n:
	K = l1
	goto o
p:
	f = 0
	goto q
r:
	t = l2
	goto s
t:
	l = t
	goto u
f:
	if g < 1 {
		goto g
	}
	if g == 0 {
		goto g
	}
	base.MemoryCopy(m, T+f, J, g)
g:
	k = S
	goto b
v:
	if h == 0 {
		u = o
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Q <= 2147483630-h {
		goto D
	}
	ar = Fn4493(m)
	a = m.M
	k = -1
	goto b
w:
	if f != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = o - h
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = Fn674(m, l0, am+h)
	a = m.M
	if -1 < an {
		P = 0
		goto i
	}
	if f != 0 {
		goto F
	}
	N = l0 + 20
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + h
	k = -1
	goto b
E:
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = al - l
	if L == 0 {
		goto h
	}
	base.MemoryCopy(m, o+f+g, o+l, L)
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	S = P
	T = aq
	goto f
F:
	O = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + h
	P = -1
	goto i
e:
	S = 0
	T = u
	goto f
D:
	as = Fn674(m, l0, Q+h)
	a = m.M
	if !(0 <= as) {
		k = -1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = at - (g + f)
	if R == 0 {
		u = p
		goto e
	}
	base.MemoryCopy(m, p+f+g, p+l, R)
	u = p
	goto e
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, s, ao, n, t, i, F, G, H, I, J, ap, K, L, j, u int32
	var N, o, p, aq, ar, O, g, P, Q, R, S, v, T, as, U, at int32
	var b, V, d, k, w, W, au, X, Y, Z, x, av, aa, q, ab, y int32
	var ac, aw, ax, ay, ad, az, ae, z, aA, aB, A, r, e, aC, aD, aE int32
	var aF, aG, h, af, aH, ag, l, B, c, aI, aJ, ah, aK, ai, C, aL int32
	var aM, D, aj, ak, E, al, am, f int32
	an = m.G0
	s = an - 16
	m.G0 = s
	if l3 == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = ao
g:
	i = 0
	F = Fn4625(m, l1, l2, i, l3, 19576192, i, 1, i, i, s+12)
	a = m.M
	if F == i {
		f = i
		goto a
	}
	G = F
	H = t
n:
	I = 0
	if l2 == I-H {
		L = I
		goto o
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	K = Fn2345(m, ap)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	L = K
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = 0
	N = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if p == N {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16]))) = ar + -1
	Fn2386(m, p)
	a = m.M
	g = p
q:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	v = g + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	T = g + -4
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | as&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = u
	*(*int32)(unsafe.Add(a, uint32(g+8))) = u
	U = P + 3824
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	b = g
r:
	if b == 0 {
		f = u
		goto a
	}
	V = 0
	d = V
s:
	if d < j {
		goto t
	}
	f = b
a:
	m.G0 = s + 16
	return f
m:
	n = 0
	if l1 == n {
		t = n
		goto g
	}
	if uint32(l2) < 2 {
		G = l1
		H = n
		goto n
	}
	t = n
	goto g
u:
	b = N
	goto r
p:
	O = Fn4588(m, 19608672)
	a = m.M
	if O == 0 {
		goto u
	}
	g = O
	goto q
v:
	E = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		f = E
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		f = E
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = E
	goto a
t:
	k = 0
	w = l0
w:
	W = w + d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	switch au + -10 {
	case 0:
		goto x
	default:
	case 3:
		goto y
	}
	X = 1
	Y = k + X
	if V-j+d+Y != 0 {
		k = Y
		w = w + X
		goto w
	}
	y = j
	ac = j
z:
	if d != 0 {
		goto c
	}
	if y != j {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aw != 19575216 {
		goto c
	}
	if l0 == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if ay&33554432 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
A:
	az = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ae = b + 8
	z = *(*int32)(unsafe.Add(a, uint32(ae)))
	if az <= z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = z + 1
	aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aA+z<<2))) = l0
	A = 0
i:
	if A != 0 {
		goto d
	}
	f = b
	goto a
e:
	if L != 0 {
		goto C
	}
	ab = d + k
D:
	y = ab
	ac = q
	goto z
x:
	q = d + k + 1
	goto e
y:
	Z = d + k
	x = Z + 1
	if j <= x {
		q = x
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(W+17))))
	if av == 10 {
		goto E
	}
	aa = x
F:
	q = aa
	goto e
E:
	aa = Z + 2
	goto F
C:
	ab = q
	goto D
d:
	goto v
c:
	r = l0 + 16 + d
	e = y - d
	if -1 < e {
		goto G
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aD, 16883995)
	a = m.M
	c = aC
b:
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+84)))
	if aJ&33554432 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
H:
	aK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ai = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aK <= C {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = C + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aL+C<<2))) = c
	D = 0
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	if D == 0 {
		d = ac
		goto s
	}
	goto d
h:
	Fn4503(m, 16937432, 569)
	a = m.M
	A = -1
	goto i
B:
	aB = Fn1700(m, b, l0)
	a = m.M
	A = aB
	goto i
G:
	if r == 0 {
		goto J
	}
	if e == 1 {
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		c = aE*24 + 19690980
		goto b
	}
J:
	if e == 0 {
		c = 19690960
		goto b
	}
	if !(uint32(e) < 2147483631) {
		aF = 0
		aG = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aG, 16905618)
		a = m.M
		c = aF
		goto b
	}
	h = Fn2589(m, e+17)
	a = m.M
	if h == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = af + 1
L:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = e
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e+16))) = uint8(aH)
	l = h
M:
	if r == 0 {
		B = l
		goto f
	}
	if e == 0 {
		B = l
		goto f
	}
	base.MemoryCopy(m, l+16, r, e)
	c = l
	goto b
f:
	c = B
	goto b
K:
	ag = Fn4493(m)
	a = m.M
	if ag != 0 {
		l = ag
		goto M
	}
	B = 0
	goto f
j:
	Fn4503(m, 16937432, 569)
	a = m.M
	D = -1
	goto k
I:
	aM = Fn1700(m, b, c)
	a = m.M
	D = aM
	goto k
}
func Fn1076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, v, w, k, l, x, y, z, n, A, Q, B, o, p, c, C int32
	var D, E, R, F, S, G, q, T, H, U, I, V, i, r, W, X int32
	var j, Y, Z, J, d, b, s, K, L, g int32
	var aa, ab, t, u, ac, e, f, N, O, P float64
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l0 != 19579228 {
		goto d
	}
	if h != 19579228 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	return l1
a:
	return g
d:
	if h == 19579228 {
		goto g
	}
	w = 19579228
	k = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if k != 0 {
		goto h
	}
	l = h
i:
	if l != w {
		goto j
	}
	p = 1
e:
	if p == 0 {
		goto k
	}
g:
	aa = *(*float64)(unsafe.Add(a, uint32(l1+16)))
	ab = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	e = aa
	f = ab
b:
	if base.F64_ne(f, float64(-1)) != 0 {
		O = e
		P = f
		goto l
	}
	N = e
m:
	q = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if H == q {
		I = q
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = U
n:
	if I != 0 {
		g = q
		goto a
	}
	O = N
	P = float64(-1)
l:
	V = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if r == V {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))) = X + -1
	d = r
f:
	Fn2386(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+16))) = O
	*(*float64)(unsafe.Add(a, uint32(d+8))) = P
	b = d
p:
	if l0 != 19579228 {
		goto q
	}
	return b
k:
	c = Fn1056(m, l1)
	a = m.M
	if c == 0 {
		goto r
	}
	t = *(*float64)(unsafe.Add(a, uint32(c+16)))
	u = *(*float64)(unsafe.Add(a, uint32(c+8)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		e = t
		f = u
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		e = t
		f = u
		goto b
	}
	Fn2323(m, c)
	a = m.M
	e = t
	f = u
	goto b
c:
	p = o
	goto e
h:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if z < 1 {
		o = y
		goto c
	}
	n = k + 16
	A = z
s:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if Q == w {
		goto t
	}
	B = A + -1
	if B == 0 {
		o = y
		goto c
	}
	n = n + 4
	A = B
	goto s
u:
	o = 0
	goto c
j:
	x = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if x != 0 {
		l = x
		goto i
	}
	goto u
t:
	p = 1
	goto e
r:
	E = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if F == E {
		G = E
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = S
v:
	if G != 0 {
		N = float64(0)
		goto m
	}
	ac = Fn1450(m, l1)
	a = m.M
	e = float64(0)
	f = ac
	goto b
o:
	j = Fn2589(m, 24)
	a = m.M
	if j == 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[1]))
		Z = Fn1228(m, Y)
		a = m.M
		b = Z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19579228
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < J {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = J + 1
	d = j
	goto f
q:
	if b == 0 {
		return b
	}
	s = Fn903(m, l0, b)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		g = s
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		g = s
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = s
	goto a
}
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, G, c, q, r, H, I, J, e, K, L, s, N, t, O int32
	var P, Q, f, R, g, S, T, u, U, V, W, h, i, j, v, w int32
	var x, k, y, X, z, l, n, o, Y, p, Z, aa, A, ab, B, ac int32
	var ad, ae, C, D, af, ag, E, ah, d int32
	_, _, _ = Q, W, ae
	F = m.G0
	b = F - 48
	m.G0 = b
	if l2 != 0 {
		c = l2
		goto d
	}
	if l1 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = G
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if H < q {
		goto f
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == I {
		s = q
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+84)))
	s = L << 3 >> 31 & e
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = 12
	O = *(*int32)(unsafe.Add(a, uint32(N+t)))
	P = *(*int32)(unsafe.Add(a, uint32(r+t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	Q = Fn4454(m, J, 16982913, b+16)
	a = m.M
	d = 0
a:
	m.G0 = b + 48
	return d
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if i != 0 {
		goto h
	}
	j = c
i:
	if j != h {
		goto j
	}
	n = 1
c:
	if n != 0 {
		goto k
	}
	o = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p == o {
		A = o
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	A = aa << 3 >> 31 & p
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = 12
	ac = *(*int32)(unsafe.Add(a, uint32(ab+B)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+B)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	ae = Fn4454(m, Y, 17025897, b+32)
	a = m.M
	d = o
	goto a
e:
	f = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == f {
		u = f
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(g+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+84)))
	u = T << 3 >> 31 & g
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	W = Fn4454(m, R, 16893985, b)
	a = m.M
	d = f
	goto a
k:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D+9))))
	if af&2 == C {
		E = C
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = ag
n:
	ah = Fn2236(m, D, c, 0, E)
	a = m.M
	d = ah
	goto a
b:
	n = l
	goto c
h:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if x < 1 {
		l = w
		goto b
	}
	k = i + 16
	y = x
o:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == h {
		goto p
	}
	z = y + -1
	if z == 0 {
		l = w
		goto b
	}
	k = k + 4
	y = z
	goto o
q:
	l = base.B2i32(h == 19638760)
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if v != 0 {
		j = v
		goto i
	}
	goto q
p:
	n = 1
	goto c
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, o, j, e, p, q, k, H, I, f, l, r, s, J, n int32
	var K, h, t, u, v, w, L, x, c, y, N, z, O, P, A, Q int32
	var R, S, B, d, i, C, D, E, F, g int32
	_, _ = O, Q
	G = m.G0
	b = G - 32
	m.G0 = b
	if l2 != 0 {
		goto i
	}
	o = 16
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if j != 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if e == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		k = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	k = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
m:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if K&2 == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(n+440)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		x = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	c = h
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == 0 {
		goto g
	}
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	if l2 != 0 {
		goto p
	}
	z = 16842292
q:
	O = Fn4454(m, N, z, b)
	a = m.M
	d = c
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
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
	Fn2323(m, i)
	a = m.M
c:
	if d == 0 {
		goto a
	}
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
a:
	g = -1
b:
	m.G0 = b + 32
	return g
r:
	J = Fn2340(m, q, 19702160, b+24)
	a = m.M
	if J < 0 {
		goto a
	}
	goto m
k:
	if l2 != 0 {
		goto s
	}
	H = Fn903(m, j, l1)
	a = m.M
	f = H
t:
	if f != 0 {
		goto u
	}
	g = -1
	goto b
i:
	o = 12
	goto j
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q != 0 {
		goto r
	}
	k = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	I = Fn899(m, j, b+24, 2, 0)
	a = m.M
	f = I
	goto t
u:
	l = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		g = l
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		g = l
		goto b
	}
	Fn2323(m, f)
	a = m.M
	g = l
	goto b
e:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[20]))
	if l2 != 0 {
		goto v
	}
	B = 16842231
w:
	Fn4467(m, S, B)
	a = m.M
	d = R
	goto h
f:
	c = x
	goto o
n:
	u = *(*int32)(unsafe.Add(a, uint32(n+12)))
	v = Fn9547(m, u, 46)
	a = m.M
	if v != 0 {
		goto x
	}
	w = u
y:
	L = Fn3310(m, w)
	a = m.M
	x = L
	goto f
x:
	w = v + 1
	goto y
g:
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	P = *(*int32)(unsafe.Add(a, _consts[20]))
	if l2 != 0 {
		goto z
	}
	A = 16842255
A:
	Q = Fn4454(m, P, A, b+16)
	a = m.M
	d = c
	goto h
p:
	z = 16840650
	goto q
z:
	A = 16840614
	goto A
v:
	B = 16840591
	goto w
}
func Fn1307(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, G, H, I, h, J, f, d, K, L, N, O, P, Q, R int32
	var S, l, c, p, T, U, V, W, X, o, q, Y, n, Z, aa, ab int32
	var g, r, s, t, ac, i, u, ad, ae, v, w, x, y, af, j, z int32
	var ag, ah, A, e, B, C, D, E, k int32
	_, _, _ = N, S, V
	F = m.G0
	b = F - 64
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if G != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	k = H
a:
	m.G0 = b + 64
	return k
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	h = Fn2333(m, I)
	a = m.M
	if h == 0 {
		k = 0
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	f = Fn2333(m, J)
	a = m.M
	if f != 0 {
		goto g
	}
	e = 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	if f == 0 {
		k = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		k = e
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		k = e
		goto a
	}
	Fn2323(m, f)
	a = m.M
	k = e
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[6]))
		N = Fn4454(m, L, 16793923, b)
		a = m.M
		e = K
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[6]))
		S = Fn4454(m, R, 16834694, b+16)
		a = m.M
		e = Q
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if c < 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if p <= c {
		goto b
	}
	if l < 0 {
		goto b
	}
	if p < l {
		goto b
	}
	if l != c+1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&16 != 0 {
		goto h
	}
	V = Fn4492(m)
	a = m.M
	g = -1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if uint32(g) < 65536 {
		goto i
	}
	r = 16946907
j:
	if uint32(g) < 256 {
		goto k
	}
	s = r
l:
	t = b + 32
	ac = m.G0
	i = ac - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	u = i + 12
	Fn3245(m, u)
	a = m.M
	ad = Fn3325(m, u, s, t)
	a = m.M
	if -1 < ad {
		goto m
	}
	Fn3249(m, i+12)
	a = m.M
	v = 0
n:
	m.G0 = i + 48
	e = v
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	w = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l + w
	x = 48
	y = b + x
	af = m.G0
	j = af - x
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	z = j + 12
	Fn3245(m, z)
	a = m.M
	ag = Fn3325(m, z, 16946683, y)
	a = m.M
	if w < ag {
		goto o
	}
	Fn3249(m, j+12)
	a = m.M
	A = 0
p:
	m.G0 = j + 48
	e = A
	goto c
h:
	if c < 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if c < W {
		goto r
	}
q:
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, X, 16906276)
	a = m.M
	g = -1
	goto d
r:
	o = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if o&32 == 0 {
		goto s
	}
	if o&64 != 0 {
		goto t
	}
	q = 28
u:
	n = d + q
v:
	switch int32(uint32(o)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+c<<2)))
	g = ab
	goto d
s:
	Y = *(*int32)(unsafe.Add(a, uint32(d+28)))
	n = Y
	goto v
t:
	q = 20
	goto u
x:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(n+c<<1))))
	g = aa
	goto d
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	g = Z
	goto d
i:
	r = 16947025
	goto j
k:
	s = 16947143
	goto l
m:
	ae = Fn3264(m, i+12)
	a = m.M
	v = ae
	goto n
o:
	ah = Fn3264(m, j+12)
	a = m.M
	A = ah
	goto p
}
func Fn1325(m *base.Module, l0 int32) int32 {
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
	Fn4467(m, au, 16884362)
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
	aG = Fn3247(m, b, 1, n)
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
	aL = Fn3136(m, b, aK)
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
	aO = Fn3247(m, b, 1, o)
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
	aS = Fn3257(m, b, 17032464, 2)
	a = m.M
	if aS < 0 {
		goto a
	}
M:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(aT+v<<2+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aU != 19608672 {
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
	aX = Fn3247(m, b, 1, p)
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
	Fn4467(m, a4, 16785342)
	a = m.M
	e = a3
k:
	if e == 0 {
		goto a
	}
	a9 = Fn3136(m, b, e)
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
	Fn2323(m, e)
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
	ba = Fn3257(m, b, 17032464, 2)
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
	Fn4467(m, be, 16785342)
	a = m.M
	f = bd
m:
	if f == 0 {
		goto a
	}
	bj = Fn3136(m, b, f)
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
	Fn2323(m, f)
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
	az = Fn3247(m, c, D, 127)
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
	Fn2323(m, t)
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
	S = Fn2579(m, 36)
	a = m.M
	if S != 0 {
		c = S
		goto V
	}
	ay = Fn4493(m)
	a = m.M
	b = ay
	goto b
o:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(aC)
	b = c
	goto b
W:
	Fn2582(m, c)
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
	Fn2323(m, A)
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
	bu = Fn3247(m, b, 1, r)
	a = m.M
	if 0 <= bu {
		goto ae
	}
	ap = -1
af:
	if ap < 0 {
		goto a
	}
	by = Fn3264(m, b)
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
	br = Fn3257(m, b, 17021373, 2)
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
	bn = Fn3247(m, b, 1, q)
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
	bk = Fn3136(m, b, d)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4462(m, a8, 19697728)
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
	bi = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4462(m, bi, 19697728)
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
	Fn2582(m, b)
	a = m.M
	goto ah
p:
	goto Y
X:
	Fn2582(m, b)
	a = m.M
	goto p
}
func Fn1462(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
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
	Fn4467(m, N, 16800455)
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
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, K, 16906406)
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
	P = Fn9450(m, E, n+13)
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
	O = Fn9435(m, base.F64_mul(f, float64(1.8446744073709552e+19)), i)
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
func Fn1480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, j, k, A, B, C, l, D, aa, E, n, o, ab, ac, ad int32
	var e, ae, af, ag, F, ah, ai, G, aj, H, ak, I, J, p, K, q int32
	var r, L, N, O, s, P, al, Q, t, u, am, an, ao, f, ap, aq int32
	var ar, R, as, at, S, au, T, av, U, V, aw, ax, ay, g, v, az int32
	var aA, h, aB, aC, W, d, w int32
	var aD, aE, aF, b, x, aG, aH, aI, c, y, X float64
	var Y, Z int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19603868 {
		goto k
	}
	z = 19603868
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != z {
		goto n
	}
	o = 1
f:
	if o == 0 {
		goto o
	}
k:
	aD = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	x = aD
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 19603868 {
		goto p
	}
	K = 19603868
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != K {
		goto s
	}
	u = 1
h:
	if u == 0 {
		goto t
	}
p:
	aG = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	y = aG
u:
	if base.F64_ne(y, float64(0)) != 0 {
		X = y
		goto i
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, ax, 16851257)
	a = m.M
	return aw
c:
	return w
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&1 == 0 {
		goto v
	}
	ad = m.G0
	e = ad - 16
	m.G0 = e
	if l0 != 0 {
		goto w
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	b = float64(-1)
a:
	m.G0 = e + 16
	if base.F64_ne(b, float64(-1)) != 0 {
		x = b
		goto g
	}
	G = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if H == G {
		I = G
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ak
x:
	if I == 0 {
		x = float64(-1)
		goto g
	}
	return 0
d:
	o = n
	goto f
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C < 1 {
		n = B
		goto d
	}
	l = j + 16
	D = C
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa == z {
		goto z
	}
	E = D + -1
	if E == 0 {
		n = B
		goto d
	}
	l = l + 4
	D = E
	goto y
A:
	n = 0
	goto d
n:
	A = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if A != 0 {
		k = A
		goto m
	}
	goto A
z:
	o = 1
	goto f
v:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < J {
		w = 19620436
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = J + 1
	return 19620436
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&1 == 0 {
		ag = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ag, 16928100)
		a = m.M
		b = float64(-1)
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(F)) {
		ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = base.F64_convert_i32_s(ah * (1 - F&3))
		goto a
	}
	aE = Fn1840(m, l0, e+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(Y < 1025) {
		ai = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, ai, 16799542)
		a = m.M
		b = float64(-1)
		goto a
	}
	aF = Fn9437(m, aE, base.I32_wrap_i64(Y))
	a = m.M
	b = aF
	goto a
i:
	ay = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if v == ay {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = aA + -1
	d = v
j:
	Fn2386(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = base.F64_div(x, X)
	w = d
	goto c
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&1 == 0 {
		goto C
	}
	ao = m.G0
	f = ao - 16
	m.G0 = f
	if l1 != 0 {
		goto D
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	c = float64(-1)
b:
	m.G0 = f + 16
	if base.F64_ne(c, float64(-1)) != 0 {
		y = c
		goto u
	}
	S = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if T == S {
		U = S
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = av
E:
	if U == 0 {
		X = float64(-1)
		goto i
	}
	return 0
e:
	u = t
	goto h
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto e
	}
	s = q + 16
	P = O
F:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al == K {
		goto G
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto e
	}
	s = s + 4
	P = Q
	goto F
H:
	t = 0
	goto e
s:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto r
	}
	goto H
G:
	u = 1
	goto h
C:
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < V {
		w = 19620436
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = V + 1
	return 19620436
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&1 == 0 {
		ar = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ar, 16928100)
		a = m.M
		c = float64(-1)
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(R)) {
		as = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		c = base.F64_convert_i32_s(as * (1 - R&3))
		goto b
	}
	aH = Fn1840(m, l1, f+8)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if !(Z < 1025) {
		at = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, at, 16799542)
		a = m.M
		c = float64(-1)
		goto b
	}
	aI = Fn9437(m, aH, base.I32_wrap_i64(Z))
	a = m.M
	c = aI
	goto b
B:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		aB = *(*int32)(unsafe.Add(a, _consts[1]))
		aC = Fn1228(m, aB)
		a = m.M
		return aC
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < W {
		d = h
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = W + 1
	d = h
	goto j
}
func Fn1532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, O, k, l, n, P, Q, R, o, S, T, p, f, b, q int32
	var r, s, c, d, t, u, v, w, x, U, g, y, z, A, B, C int32
	var D, E, F, G, H, I, J, i, V, K, W, L, N, e int32
	h = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19604592 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if O&536870912 == 0 {
		e = h
		goto a
	}
l:
	if l1 != 0 {
		goto m
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if n == k {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if P != 0 {
		p = k
		goto b
	}
n:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, l, R, 16896653)
	a = m.M
	f = Q
c:
	if f == 0 {
		e = h
		goto a
	}
	b = Fn591(m, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	if b == 0 {
		e = h
		goto a
	}
	s = Fn592(m, b)
	a = m.M
	if s == 0 {
		goto e
	}
	c = s
o:
	d = Fn506(m, l1, c)
	a = m.M
	if d != 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	v = -1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		e = v
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		e = v
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
a:
	return e
b:
	f = p
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 19611248 {
		goto q
	}
	if o != 19614240 {
		goto r
	}
q:
	S = Fn1993(m, l1)
	a = m.M
	f = S
	goto c
r:
	T = Fn610(m, l1, 19715004)
	a = m.M
	p = T
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	i = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if K == i {
		L = i
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = W
s:
	if L != 0 {
		goto t
	}
	N = i
u:
	e = N
	goto a
p:
	U = Fn1533(m, l0, c, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < U {
		goto v
	}
	if 1073741823 < g {
		goto h
	}
	y = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	B = -1
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		e = B
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		e = B
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
v:
	if 1073741823 < g {
		goto j
	}
	E = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
k:
	H = Fn592(m, b)
	a = m.M
	if H != 0 {
		c = H
		goto o
	}
	goto e
t:
	N = -1
	goto u
}
func Fn1533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, aN, y, l, aO, z, A, aP, Q, c, aQ, B, R, S int32
	var T, n, o, U, V, aR, W, aS, X, p, h, q, Y, i, Z, aT int32
	var C, aa, ab, aU, D, ac, E, F, ad, aV, G, ae, af, ag, r, ah int32
	var ai, H, s, aW, aj, ak, al, t, am, an, ao, u, ap, aq, aX, aY int32
	var f, aZ, ar, as, a0, v, w, a1, a2, at, d, au, av, aw, ax, ay int32
	var I, az, a3, aA, a4, x, a5, j, a6, aB, aC, g, a7, aD, aE, a8 int32
	var aF, a9, aG, aH, ba, aI, J, aJ, aK, bb, k, e, K, L, bc, bd int32
	var be, aL, aM, bf, N int32
	_ = ba
	O = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	y = -1
	l = Fn1534(m, b, l1, O, O)
	a = m.M
	if l == -2 {
		e = y
		goto a
	}
	if l < 0 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aO, 16777848)
	a = m.M
	return -1
g:
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if bc&32 != 0 {
		goto p
	}
	if L == 19614240 {
		goto q
	}
	bd = Fn2866(m, L, 19614240)
	a = m.M
	if bd == 0 {
		goto r
	}
q:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, be, 16789825)
	a = m.M
	N = -1
h:
	return N
a:
	return e
n:
	t = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if t != 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = an + 88
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = am
	if u == am {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto d
	}
	Fn2323(m, u)
	a = m.M
d:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[29]))
	f = Fn903(m, aY, l1)
	a = m.M
	if f == aX {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4458(m, an, aZ, f)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	return -1
o:
	z = P + 40 + l<<2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN&-2+76)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aP+l+16))))
	if Q == 128 {
		goto u
	}
	c = A & -2
	if Q&64 == 0 {
		goto i
	}
	if A == 1 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aQ == 19576648 {
		R = c
		goto j
	}
i:
	if l2 != c {
		goto v
	}
	return 0
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ak < 1073741824 {
		goto w
	}
	al = l2 | 1
x:
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	return 0
v:
	if c == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if W != 0 {
		goto y
	}
	p = 1
z:
	h = Fn2792(m, p)
	a = m.M
	if h != 0 {
		goto A
	}
	H = -1
k:
	if H < 0 {
		e = y
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	if s&1 != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto b
	}
	Fn2323(m, s)
	a = m.M
	goto b
B:
	if l2 != B {
		goto b
	}
	return 0
j:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = S + 1
C:
	T = R + 8
	n = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = l2
	o = 0
	if n == o {
		e = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		e = o
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		e = o
		goto a
	}
	Fn2323(m, n)
	a = m.M
	return 0
u:
	B = A & -2
	if B == 0 {
		goto B
	}
	R = B
	goto j
y:
	aS = Fn2793(m, W)
	a = m.M
	X = aS + 1
	if X != 0 {
		p = X
		goto z
	}
	H = -1
	goto k
A:
	q = p + -1
	if q < 1 {
		goto l
	}
	if p == 2 {
		F = 0
		goto D
	}
	Y = b + 36
	i = 20
	Z = 0
E:
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	C = *(*int32)(unsafe.Add(a, uint32(aT+i+-4)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
F:
	ab = h + i
	*(*int32)(unsafe.Add(a, uint32(ab+-4))) = C
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	D = *(*int32)(unsafe.Add(a, uint32(aU+i)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(ab))) = D
	E = Z + 2
	if q&2147483646 != E {
		i = i + 8
		Z = E
		goto E
	}
	if q&1 == 0 {
		goto l
	}
	F = E
D:
	ad = 16
	aV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	G = *(*int32)(unsafe.Add(a, uint32(aV+F<<2+ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
H:
	*(*int32)(unsafe.Add(a, uint32(h+ad+F<<2))) = G
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
I:
	*(*int32)(unsafe.Add(a, uint32(h+q<<2+16))) = c
	ag = b + 36
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	if r == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto f
	}
	Fn2323(m, r)
	a = m.M
f:
	H = 0
	goto k
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + 1
	al = l2
	goto x
s:
	if l2 != 0 {
		K = t
		goto g
	}
	a5 = m.G0
	j = a5 - 16
	m.G0 = j
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if a6 != 19646544 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aB != -1 {
		aK = aB
		goto m
	}
J:
	aC = Fn2347(m, l1)
	a = m.M
	if aC != -1 {
		aK = aC
		goto m
	}
	g = Fn4477(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	if a7 == aD {
		goto K
	}
	Fn4456(m, g)
	a = m.M
	k = -1
c:
	m.G0 = j + 16
	e = k
	goto a
t:
	a0 = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	if w == a0 {
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30]))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31]))) = a2 + -1
	Fn2386(m, w)
	a = m.M
	d = w
M:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+3836)))
	ax = aw + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	I = d + -8
	*(*int32)(unsafe.Add(a, uint32(ay))) = I
	az = d + -4
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay | a3&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = au
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = au
	aA = av + 3824
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = I
	x = d
N:
	if x == 0 {
		e = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = x
	K = x
	goto g
L:
	at = Fn4588(m, 19611248)
	a = m.M
	if at != 0 {
		d = at
		goto M
	}
	Fn1928(m, 19614452)
	a = m.M
	x = 0
	goto N
m:
	bb = Fn1970(m, t, l1, aK)
	a = m.M
	k = bb
	goto c
K:
	aE = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aE != 19614240 {
		goto O
	}
	aG = 17017318
	aH = aD
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	ba = Fn4454(m, aH, aG, j)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		k = -1
		goto c
	}
	J = -1
	aJ = aI + J
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		k = J
		goto c
	}
	Fn2323(m, g)
	a = m.M
	k = J
	goto c
O:
	a8 = Fn2866(m, aE, 19614240)
	a = m.M
	if a8 != 0 {
		goto Q
	}
	aF = 17017359
R:
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = aF
	aH = a9
	goto P
Q:
	aF = 17017318
	goto R
p:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aL {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL + 1
S:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aM + 1
T:
	bf = Fn1946(m, K, l1, l2)
	a = m.M
	N = bf
	goto h
r:
	Fn4503(m, 16937485, 2799)
	a = m.M
	N = -1
	goto h
}
func Fn1544(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if j == y {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))) = af + -1
	Fn2386(m, j)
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
	if am != 19576648 {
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
	Fn2323(m, b)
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
	Fn2323(m, c)
	a = m.M
	g = u
a:
	m.G0 = d + 16
	return g
v:
	b = y
	goto p
n:
	z = Fn4588(m, 19608672)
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
	av = Fn1938(m, au, d+12, d+8, d+4, 0)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
	a = m.M
	goto b
g:
	Fn4503(m, 16937432, 569)
	a = m.M
	t = -1
	goto h
t:
	ar = Fn1700(m, b, c)
	a = m.M
	t = ar
	goto h
j:
	g = b
	goto a
k:
	Fn4503(m, 16937432, 569)
	a = m.M
	x = -1
	goto l
y:
	aA = Fn1700(m, b, h)
	a = m.M
	x = aA
	goto l
}
func Fn1581(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, f, g, v, l, W, X, w, Y, c, Z, aa, n, ab, ac, x int32
	var y, z, h, A, B, ad, ae, i, j, af, ag, C, d, D, E, F int32
	var G, H, o, I, ah, J, ai, e, K, aj, k, L, p, q, r, ak int32
	var al, am, N, O, an, s, P, ao, t, Q, R, S, u, T, U, ap int32
	var b int32
	_ = ac
	V = m.G0
	f = V - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if g != 0 {
		goto e
	}
	v = 19619644
	l = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if l == 0 {
		b = v
		goto a
	}
	if l != 0 {
		goto f
	}
	w = 0
g:
	if w == 0 {
		b = v
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	c = Fn903(m, Y, 19674576)
	a = m.M
	if c != 0 {
		goto h
	}
	b = 0
a:
	m.G0 = f + 16
	return b
e:
	ad = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ad != 19637168 {
		goto b
	}
	ae = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if j == ae {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = ag + -1
	Fn2386(m, j)
	a = m.M
	d = j
j:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = d + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	I = d + -4
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | ah&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = D
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = D
	J = E + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	e = d
k:
	if e != 0 {
		goto l
	}
	b = 0
	goto a
f:
	W = *(*int32)(unsafe.Add(a, uint32(l+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+64)))
	w = base.B2i32(X != 0)
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&32 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	n = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = Fn4454(m, ab, 16950764, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = n
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = n
	goto a
m:
	z = l0 + 56
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	if h == 0 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(A <= 1073741823) {
		b = c
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		b = c
		goto a
	}
	Fn2323(m, h)
	a = m.M
	b = c
	goto a
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	b = ap
	goto a
l:
	K = g + 8
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj < 1 {
		goto c
	}
	k = g + 20
	L = 0
n:
	p = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if ak&32 != 0 {
		goto o
	}
	if r == 19614240 {
		goto p
	}
	al = Fn2866(m, r, 19614240)
	a = m.M
	if al == 0 {
		goto q
	}
p:
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, am, 16789825)
	a = m.M
	s = -1
d:
	if s <= -1 {
		goto r
	}
	P = L + 2
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao <= P {
		goto c
	}
	k = k + 8
	L = P
	goto n
i:
	C = Fn4588(m, 19611248)
	a = m.M
	if C != 0 {
		d = C
		goto j
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto k
c:
	S = l0 + 56
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto b
	}
	Fn2323(m, u)
	a = m.M
	goto b
r:
	t = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		b = t
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		b = t
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = t
	goto a
o:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
s:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
t:
	an = Fn1946(m, e, p, q)
	a = m.M
	s = an
	goto d
q:
	Fn4503(m, 16937485, 2799)
	a = m.M
	s = -1
	goto d
}
func Fn1735(m *base.Module, l0 int32) int32 {
	a := m.M
	var aV, ac, ad, aW, aX, ae, aY, af, G, ag, H, aZ, ah, I, a0, t int32
	var J, a1, K, ai, a2, aj, a3, j, L, ak, al, a4, a5, am, a6, an int32
	var a7, N, a8, a9, ba, u, O, bb, bc, ao, bd, c, ap, be, v, aq int32
	var ar, w, bf, bg, bh, b, k, bi, bj, as, bk, bl, f, P, bm, bn int32
	var Q, at, bo, bp, e, au, bq, br, bs, l, bt, av, aw, x, ax, ay int32
	var bu, az, bv, R, aA, bw, d, aB, n, bx, by, aC, bz, bA, g, S int32
	var bB, bC, T, aD, o, bD, bE, aE, bF, bG, h, U, bH, bI, V, aF int32
	var bJ, bK, bL, p, bM, aG, aH, y, aI, aJ, aK, bN, q, bO, bP, aL int32
	var bQ, bR, i, W, bS, bT, X, aM, bU, aN, r, bV, bW, Y, bX, Z int32
	var z, bY, aO, bZ, b0, A, b1, b2, B, aP, aQ, C, aR, aS, D, b3 int32
	var b4, b5, aT, s, b6, b7, aa, b8, ab, E, b9, aU, ca int32
	var F int64
	_, _ = bZ, ca
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aV != 0 {
		goto C
	}
	ac = 16943884
	ad = Fn9540(m, ac)
	a = m.M
	if -1 < ad {
		goto D
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aX, 16876201)
	a = m.M
	af = aW
E:
	return af
C:
	G = Fn5319(m)
	a = m.M
	if G != 0 {
		goto F
	}
	L = 0
G:
	if L == 0 {
		goto H
	}
	if L < 1 {
		goto m
	}
	ak = 16944286
	al = Fn9540(m, ak)
	a = m.M
	if -1 < al {
		goto I
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a5, 16876201)
	a = m.M
	an = a4
J:
	return an
D:
	ae = 0
	aY = Fn3308(m, ac, ad, 1, ae, ae)
	a = m.M
	af = aY
	goto E
m:
	return 0
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = a7 * 3
	if -1 < N {
		goto K
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, a9, 16884362)
	a = m.M
	b = a8
d:
	if b == 0 {
		goto a
	}
	k = 91
	bi = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bi) < uint32(k) {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	as = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bj-as {
		f = as
		goto n
	}
L:
	bk = Fn3247(m, b, 1, k)
	a = m.M
	if 0 <= bk {
		goto M
	}
	at = -1
N:
	if at < 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bo < 1 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(bp)))
	if e == 0 {
		goto O
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
P:
	if e != 0 {
		goto Q
	}
	bq = Fn3257(m, b, 16979853, 6)
	a = m.M
	x = bq
f:
	if x < 0 {
		B = e
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	az = l0 + 8
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if bv < 2 {
		goto o
	}
	R = 4
	aA = 1
R:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(bw+R)))
	if d == 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
q:
	n = 44
	bx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bx) < uint32(n) {
		goto S
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < by-aC {
		g = aC
		goto r
	}
S:
	bz = Fn3247(m, b, 1, n)
	a = m.M
	if 0 <= bz {
		goto T
	}
	aD = -1
U:
	if aD < 0 {
		goto h
	}
	o = 32
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bD) < uint32(o) {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bE-aE {
		h = aE
		goto s
	}
V:
	bF = Fn3247(m, b, 1, o)
	a = m.M
	if 0 <= bF {
		goto W
	}
	aF = -1
X:
	if aF < 0 {
		goto h
	}
	if d != 0 {
		goto Y
	}
	bJ = Fn3257(m, b, 16979853, 6)
	a = m.M
	y = bJ
i:
	if y < 0 {
		goto h
	}
	if d == 0 {
		goto j
	}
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
	aK = aA + 1
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if aK < bN {
		R = R + 4
		aA = aK
		goto R
	}
o:
	q = 93
	bO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bO) < uint32(q) {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bP-aL {
		i = aL
		goto t
	}
Z:
	bQ = Fn3247(m, b, 1, q)
	a = m.M
	if 0 <= bQ {
		goto aa
	}
	aM = -1
ab:
	if aM < 0 {
		goto a
	}
	bU = Fn4477(m)
	a = m.M
	aN = Fn5319(m)
	a = m.M
	if aN == 0 {
		goto b
	}
	r = Fn1956(m, aN, 19698520)
	a = m.M
	if r == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if bW&2 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if Y+-1 < 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Z = Y<<2 + bX + -4
	z = Y
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bY == l0 {
		goto ad
	}
	aO = z + -1
	if aO < 1 {
		goto b
	}
	Z = Z + -4
	z = aO
	goto ac
F:
	ag = Fn1956(m, G, 19698520)
	a = m.M
	if ag != 0 {
		t = ag
		goto ae
	}
	H = -1
	aZ = Fn4469(m)
	a = m.M
	if aZ != 0 {
		j = H
		goto e
	}
	ah = 0
	I = Fn1692(m, ah)
	a = m.M
	if I == ah {
		j = H
		goto e
	}
	a0 = Fn1960(m, G, 19698520, I)
	a = m.M
	if a0 < 0 {
		j = H
		goto e
	}
	t = I
ae:
	J = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if J+-1 < 0 {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	K = J<<2 + a1 + -4
	ai = J
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a2 == l0 {
		j = 1
		goto e
	}
	aj = ai + -1
	if 1 <= aj {
		K = K + -4
		ai = aj
		goto ag
	}
af:
	a3 = Fn1701(m, t, l0)
	a = m.M
	j = a3 >> 31
e:
	L = j
	goto G
I:
	am = 0
	a6 = Fn3308(m, ak, al, 1, am, am)
	a = m.M
	an = a6
	goto J
a:
	if b == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto k
	}
	Fn2323(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	if b3 != 0 {
		goto ah
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24]))) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))) = b
ai:
	b5 = Fn4477(m)
	a = m.M
	aT = Fn5319(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	s = Fn1956(m, aT, 19698520)
	a = m.M
	if s == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if b7&2 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if aa+-1 < 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	ab = aa<<2 + b8 + -4
	E = aa
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b9 == l0 {
		goto ak
	}
	aU = E + -1
	if aU < 1 {
		goto c
	}
	ab = ab + -4
	E = aU
	goto aj
K:
	ba = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	if O == ba {
		goto al
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24]))) = bc + -1
	c = O
am:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if N == ap {
		goto v
	}
	be = Fn3247(m, c, N, 127)
	a = m.M
	if -1 < be {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto l
	}
	Fn2323(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	if bf != 0 {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24]))) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23]))) = c
	b = 0
	goto d
al:
	ao = Fn2579(m, 36)
	a = m.M
	if ao != 0 {
		c = ao
		goto am
	}
	bd = Fn4493(m)
	a = m.M
	b = bd
	goto d
v:
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(bh)
	b = c
	goto d
an:
	Fn2582(m, c)
	a = m.M
	b = 0
	goto d
n:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bm + -1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(P+f<<2))) = k
	Q = f
w:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Q + 1
	at = 0
	goto N
M:
	bl = *(*int32)(unsafe.Add(a, uint32(b+20)))
	f = bl
	goto n
ap:
	*(*uint16)(unsafe.Add(a, uint32(P+f<<1))) = uint16(k)
	Q = f
	goto w
ao:
	*(*uint8)(unsafe.Add(a, uint32(P+f))) = uint8(k)
	bn = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Q = bn
	goto w
p:
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto a
	}
	Fn2323(m, B)
	a = m.M
	goto a
h:
	if d == 0 {
		goto a
	}
	B = d
	goto p
O:
	bu = Fn3257(m, b, 16979853, 6)
	a = m.M
	if bu < 0 {
		goto a
	}
	goto g
Q:
	br = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if br == 19610276 {
		bs = Fn1829(m, b, e, 10, 0)
		a = m.M
		x = bs
		goto f
	}
	l = Fn2334(m, e)
	a = m.M
	if l == 0 {
		x = -1
		goto f
	}
	bt = Fn3254(m, b, l)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto x
	}
	Fn2323(m, l)
	a = m.M
x:
	x = bt
	goto f
r:
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bB + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(S+g<<2))) = n
	T = g
y:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = T + 1
	aD = 0
	goto U
T:
	bA = *(*int32)(unsafe.Add(a, uint32(b+20)))
	g = bA
	goto r
ar:
	*(*uint16)(unsafe.Add(a, uint32(S+g<<1))) = uint16(n)
	T = g
	goto y
aq:
	*(*uint8)(unsafe.Add(a, uint32(S+g))) = uint8(n)
	bC = *(*int32)(unsafe.Add(a, uint32(b+20)))
	T = bC
	goto y
s:
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bH + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(U+h<<2))) = o
	V = h
z:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V + 1
	aF = 0
	goto X
W:
	bG = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = bG
	goto s
at:
	*(*uint16)(unsafe.Add(a, uint32(U+h<<1))) = uint16(o)
	V = h
	goto z
as:
	*(*uint8)(unsafe.Add(a, uint32(U+h))) = uint8(o)
	bI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	V = bI
	goto z
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bK == 19610276 {
		bL = Fn1829(m, b, d, 10, 0)
		a = m.M
		y = bL
		goto i
	}
	p = Fn2334(m, d)
	a = m.M
	if p == 0 {
		y = -1
		goto i
	}
	bM = Fn3254(m, b, p)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto A
	}
	Fn2323(m, p)
	a = m.M
A:
	y = bM
	goto i
t:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bS + -1 {
	case 0:
		goto au
	case 1:
		goto av
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(W+i<<2))) = q
	X = i
B:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X + 1
	aM = 0
	goto ab
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	i = bR
	goto t
av:
	*(*uint16)(unsafe.Add(a, uint32(W+i<<1))) = uint16(q)
	X = i
	goto B
au:
	*(*uint8)(unsafe.Add(a, uint32(W+i))) = uint8(q)
	bT = *(*int32)(unsafe.Add(a, uint32(b+20)))
	X = bT
	goto B
aw:
	b0 = Fn3264(m, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	if b1 != 0 {
		goto ax
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24]))) = 1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23]))) = b
ay:
	return b0
b:
	Fn4456(m, bU)
	a = m.M
	goto aw
ad:
	bZ = Fn1707(m, r, z+-1, z, 0)
	a = m.M
	goto b
ax:
	Fn2582(m, b)
	a = m.M
	goto ay
u:
	goto ai
ah:
	Fn2582(m, b)
	a = m.M
	goto u
c:
	Fn4456(m, b5)
	a = m.M
	goto m
ak:
	ca = Fn1707(m, s, E+-1, E, 0)
	a = m.M
	goto c
}
func Fn2060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, X, Y, Z, bd, be, aa, bf, ab, bg, bh, bi, bj, p, q, bk int32
	var bl, ac, c, ad, ae, af, ag, ah, L, ai, bm, aj, bn, r, g, bo int32
	var bp, s, N, h, bq, ak, al, br, t, u, bs, bt, am, d, bu, an int32
	var ao, ap, aq, O, ar, bv, as, bw, v, P, n, at, Q, w, bx, by int32
	var au, av, aw, i, bz, bA, ax, ay, bB, f, bC, x, y, bD, bE, az int32
	var aA, R, aB, aC, bF, bG, aD, aE, j, aF, bH, aG, S, bI, aH, z int32
	var bJ, A, aI, B, aJ, aK, C, aL, aM, aN, D, aO, E, aP, aQ, F int32
	var aR, aS, aT, bK, bL, G, aU, bM, aV, bN, bO, H, T, k, bP, aW int32
	var aX, bQ, I, J, bR, bS, aY, e, bT, aZ, a0, a1, a2, U, a3, bU int32
	var a4, bV, o, b, a5, a6, a7, a8, a9, V, ba, bW, bb, bX, l, bc int32
	var W int32
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(K+84)))
	if X&16 == 0 {
		goto s
	}
	Y = l0 + -12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		n = Z
		goto t
	}
	if X&4 == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K+16)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bd+3))))
	if be == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	ab = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ab+3))))
	if bg == 0 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aa+444)))
	bi = Fn2056(m, bh, ab)
	a = m.M
	r = bi
k:
	*(*int32)(unsafe.Add(a, uint32(l0+-12))) = r
	P = r
v:
	if P == 0 {
		goto l
	}
	n = P
t:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		W = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	return n
a:
	return W
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		W = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bc + 1
	return l
m:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[9]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+3836)))
	a8 = a7 + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	V = b + -8
	*(*int32)(unsafe.Add(a, uint32(a9))) = V
	ba = b + -4
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 | bW&3
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(b+28))) = a5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = a5
	bb = a6 + 3824
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = V
	l = b
	goto b
l:
	W = 0
	goto a
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(Q+144)))
	if w != 0 {
		goto w
	}
	i = 0
x:
	if i != 0 {
		goto y
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, bA, 16940812)
	a = m.M
	return bz
j:
	g = *(*int32)(unsafe.Add(a, uint32(K+444)))
	bo = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(g+12)))
	s = bo + bp
	N = s << 2
	h = Fn2579(m, N+(s+3)&-4+4)
	a = m.M
	if h != 0 {
		goto z
	}
	bq = Fn4493(m)
	a = m.M
	v = bq
n:
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	P = v
	goto v
u:
	bj = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	if q == bj {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31]))) = bl + -1
	Fn2386(m, q)
	a = m.M
	c = q
B:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	L = c + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = L
	ai = c + -4
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | bm&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ad
	aj = ae + 3824
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = L
	r = c
	goto k
A:
	ac = Fn4588(m, 19611248)
	a = m.M
	if ac != 0 {
		c = ac
		goto B
	}
	Fn1928(m, 19614452)
	a = m.M
	r = 0
	goto k
z:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(s)
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(h+1))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
C:
	if s == 0 {
		goto o
	}
	if N == 0 {
		goto o
	}
	base.MemoryFill(m, h+4, int32(0), N)
o:
	br = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	if u == br {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31]))) = bt + -1
	Fn2386(m, u)
	a = m.M
	d = u
E:
	bu = 0
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	O = d + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = O
	ar = d + -4
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bv&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = h
	*(*int32)(unsafe.Add(a, uint32(d+24))) = g
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bu
	as = an + 3824
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = O
	v = d
	goto n
D:
	am = Fn4588(m, 19611248)
	a = m.M
	if am != 0 {
		d = am
		goto E
	}
	Fn1928(m, g)
	a = m.M
	Fn2582(m, h)
	a = m.M
	v = 0
	goto n
y:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax != 0 {
		l = ax
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ay+85))))
	if bB&2 == 0 {
		goto F
	}
	f = *(*int32)(unsafe.Add(a, uint32(ay+444)))
	if f != 0 {
		goto G
	}
F:
	bC = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	if y == bC {
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30]))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31]))) = bE + -1
	Fn2386(m, y)
	a = m.M
	b = y
	goto m
w:
	if -1 < w {
		aw = w
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	by = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = au >> 31
	aw = (bx+by*(au^av-av)+3)&-4 + w
I:
	i = l0 + aw
	goto x
G:
	bN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	H = bN + bO
	T = H << 2
	k = Fn2579(m, T+(H+3)&-4+4)
	a = m.M
	if k != 0 {
		goto J
	}
	bP = Fn4493(m)
	a = m.M
	o = bP
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	if o != 0 {
		l = o
		goto b
	}
	goto l
H:
	az = 19611248
	aA = 0
	R = *(*int32)(unsafe.Add(a, _consts[32]))
	aB = *(*int32)(unsafe.Add(a, _consts[33]))
	if R&4 == aA {
		aE = aB
		goto K
	}
	aC = *(*int32)(unsafe.Add(a, _consts[34]))
	bF = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bG = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aD = bF + bG
	aE = aB + aD<<2 + (aD+3)&-4 + 4
K:
	j = Fn4589(m, aE, (int32(uint32(R)>>14)&1+base.B2i32(R&24 != aA))<<3)
	a = m.M
	if j == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = az
	aF = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = aF + 1
L:
	Fn2386(m, j)
	a = m.M
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bH&4 == 0 {
		goto q
	}
	Fn2054(m, j, az)
	a = m.M
q:
	if j != 0 {
		b = j
		goto m
	}
	aG = 19614452
	S = *(*int32)(unsafe.Add(a, _consts[36]))
	if S < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = S + -1
	if S != 1 {
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	aH = int32(1) << (uint(bI) % 32)
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if bJ == 0 {
		goto M
	}
	if z < 1 {
		goto d
	}
	A = int32(int64(aH) + int64(int32(19614476)))
	aI = z
N:
	B = *(*int32)(unsafe.Add(a, uint32(A+-4)))
	if B == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto e
	}
	Fn2323(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	if C == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto f
	}
	Fn2323(m, C)
	a = m.M
f:
	aN = aI + -1
	if aN != 0 {
		A = A + 8
		aI = aN
		goto N
	}
d:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if bK != 3 {
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if bL != 1 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	aU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[41])))
	if 79 < uint32(aU) {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, _consts[36])) = bM
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[41]))) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[42]))) = aG
O:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	return aV
c:
	goto O
M:
	if z < 1 {
		goto d
	}
	D = int32(int64(aH) + int64(int32(19614480)))
	aO = z
P:
	E = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	if E == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto h
	}
	Fn2323(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if F == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto i
	}
	Fn2323(m, F)
	a = m.M
i:
	aT = aO + -1
	if aT != 0 {
		D = D + 12
		aO = aT
		goto P
	}
	goto d
g:
	Fn2582(m, aG)
	a = m.M
	goto c
J:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(H)
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(k+1))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX < aW {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
Q:
	if H == 0 {
		goto r
	}
	if T == 0 {
		goto r
	}
	base.MemoryFill(m, k+4, int32(0), T)
r:
	bQ = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30])))
	if J == bQ {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30]))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31]))) = bS + -1
	Fn2386(m, J)
	a = m.M
	e = J
S:
	bT = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[9]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	U = e + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = U
	a3 = e + -4
	bU = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | bU&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = k
	*(*int32)(unsafe.Add(a, uint32(e+24))) = f
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bT
	a4 = aZ + 3824
	bV = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bV + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = U
	o = e
	goto p
R:
	aY = Fn4588(m, 19611248)
	a = m.M
	if aY != 0 {
		e = aY
		goto S
	}
	Fn1928(m, f)
	a = m.M
	Fn2582(m, k)
	a = m.M
	o = 0
	goto p
}
func Fn2104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, aB, e, I, i, j, J, K, L, k, N, aC, O, l, n, P int32
	var Q, R, o, p, S, T, U, q, V, aD, W, r, s, t, X, u int32
	var v, Y, Z, aa, w, ab, aE, ac, x, y, z, ad, A, B, ae, af int32
	var ag, C, ah, aF, ai, D, E, F, aj, aG, f, g, aH, ak, al, am int32
	var an, h, b, d, ao, ap, aq, ar, as, at, au, av, aw, ax, G, aI int32
	var ay, aJ, az, aA, c int32
	_ = aH
	if l0 != l1 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if H == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aB != 0 {
		c = 19571624
		goto a
	}
n:
	return 19571608
a:
	return c
m:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 19634640 {
		goto b
	}
	if e == 19635216 {
		goto b
	}
	I = 19634640
	i = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if i != 0 {
		goto o
	}
	j = e
p:
	if j != I {
		goto q
	}
	n = 1
g:
	if n != 0 {
		goto b
	}
	P = l1 + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 19635216
	o = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if o != 0 {
		goto r
	}
	p = Q
s:
	if p != R {
		goto t
	}
	s = 1
h:
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	if t == 19613064 {
		goto b
	}
	X = 19613064
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto u
	}
	v = t
v:
	if v != X {
		goto w
	}
	y = 1
i:
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 19613376 {
		goto b
	}
	ad = 19613376
	A = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if A != 0 {
		goto x
	}
	B = z
y:
	if B != ad {
		goto z
	}
	E = 1
j:
	if E != 0 {
		goto b
	}
	am = l1
	an = l0
A:
	h = 0
	b = Fn591(m, am)
	a = m.M
	if b == h {
		c = h
		goto a
	}
B:
	d = Fn592(m, b)
	a = m.M
	if d == 0 {
		goto C
	}
	ao = Fn597(m, an, d)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
k:
	if ao == 0 {
		goto B
	}
	if ao != -1 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		c = h
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		c = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
b:
	F = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aj == F {
		f = F
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	f = aG
E:
	g = Fn501(m, l1)
	a = m.M
	if g == -1 {
		c = F
		goto a
	}
	aH = base.B2i32(f < g)
	if f < g {
		goto F
	}
	ak = l0
G:
	if f < g {
		goto H
	}
	al = l1
I:
	am = al
	an = ak
	goto A
c:
	n = l
	goto g
o:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if L < 1 {
		l = K
		goto c
	}
	k = i + 16
	N = L
J:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if aC == I {
		goto K
	}
	O = N + -1
	if O == 0 {
		l = K
		goto c
	}
	k = k + 4
	N = O
	goto J
L:
	l = 0
	goto c
q:
	J = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if J != 0 {
		j = J
		goto p
	}
	goto L
K:
	n = 1
	goto g
d:
	s = r
	goto h
r:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if U < 1 {
		r = T
		goto d
	}
	q = o + 16
	V = U
M:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if aD == R {
		goto N
	}
	W = V + -1
	if W == 0 {
		r = T
		goto d
	}
	q = q + 4
	V = W
	goto M
O:
	r = 0
	goto d
t:
	S = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if S != 0 {
		p = S
		goto s
	}
	goto O
N:
	s = 1
	goto h
e:
	y = x
	goto i
u:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if aa < 1 {
		x = Z
		goto e
	}
	w = u + 16
	ab = aa
P:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE == X {
		goto Q
	}
	ac = ab + -1
	if ac == 0 {
		x = Z
		goto e
	}
	w = w + 4
	ab = ac
	goto P
R:
	x = 0
	goto e
w:
	Y = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if Y != 0 {
		v = Y
		goto v
	}
	goto R
Q:
	y = 1
	goto i
f:
	E = D
	goto j
x:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ag < 1 {
		D = af
		goto f
	}
	C = A + 16
	ah = ag
S:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == ad {
		goto T
	}
	ai = ah + -1
	if ai == 0 {
		D = af
		goto f
	}
	C = C + 4
	ah = ai
	goto S
U:
	D = 0
	goto f
z:
	ae = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if ae != 0 {
		B = ae
		goto y
	}
	goto U
T:
	E = 1
	goto j
F:
	ak = l1
	goto G
H:
	al = l0
	goto I
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	G = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if ay == G {
		az = G
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = aJ
V:
	if az != 0 {
		goto W
	}
	aA = 19571608
X:
	c = aA
	goto a
D:
	at = 19571624
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		c = at
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		c = at
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 19571624
W:
	aA = G
	goto X
}
func Fn2171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, bS, B, bT, j, bU, am, C, bV, an, bW, D, E, F, ao, ap int32
	var bX, aq, ar, bY, f, as, at, au, av, aw, g, ax, ay, bZ, k, az int32
	var b0, b1, b2, G, H, aA, aB, I, aC, aD, b3, aE, aF, aG, b4, b5 int32
	var J, K, L, aH, aI, b6, aJ, aK, l, b7, N, h, aL, aM, aN, O int32
	var P, Q, aO, aP, b8, aQ, aR, R, S, aS, T, U, aT, b9, aU, aV int32
	var c, e, ca, aW, cb, b, cc, cd, V, W, aX, ce, aY, aZ, cf, a0 int32
	var a1, a2, a3, d, a4, a5, a6, a7, a8, a9, n, o, p, cg, X, ch int32
	var ba, ci, bb, cj, Y, bc, bd, be, Z, aa, ck, bf, bg, ab, bh, bi int32
	var bj, bk, q, r, s, cl, ac, cm, bl, cn, bm, co, ad, bn, bo, bp int32
	var ae, af, cp, bq, br, bs, cq, cr, cs, ct, bt, cu, bu, cv, bv, bw int32
	var cw, cx, t, i, cy, u, bx, by, bz, cz, cA, ag, bA, v, w, bB int32
	var cB, cC, bC, bD, bE, cD, bF, ah, x, bG, bH, bI, y, bJ, z, A int32
	var cE, ai, cF, bK, cG, bL, cH, aj, bM, bN, ak, al, bO, cI, bP, bQ int32
	var cJ int32
	var cK, cL int64
	_ = cd
	bR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 != bR {
		bS = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, bS, 16865466)
		a = m.M
		return -1
	}
	B = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if bT != 0 {
		c = B
		goto a
	}
	switch l3 + -65 {
	case 0:
		goto g
	default:
		c = B
	case 2:
		goto h
	case 5:
		goto i
	}
a:
	e = c
c:
	if e == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, l0, ca, l2)
k:
	return 0
j:
	aW = l1 + 20
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	b = Fn2579(m, cb*12+48)
	a = m.M
	if b != 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = Fn1228(m, cc)
	a = m.M
	return -1
g:
	l = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b7 == 0 {
		c = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if N == 0 {
		c = l
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if h+-1 < 0 {
		c = l
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aM = h<<2 + -4
	aN = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	O = aN
	P = aL + aM
	Q = N + aM
	aO = h
m:
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if aP < 2 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b8 != O {
		goto o
	}
n:
	aQ = -4
	aR = aO + -1
	if 0 < aR {
		O = aP * O
		P = P + aQ
		Q = Q + aQ
		aO = aR
		goto m
	}
	c = l
	goto a
i:
	bY = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bY != 0 {
		goto p
	}
	e = 1
	goto c
h:
	j = 1
	bU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bU == 0 {
		c = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if am == 0 {
		c = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if C+-1 < 0 {
		c = j
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	an = C<<2 + -4
	bW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	D = bW
	E = bV + an
	F = am + an
	ao = C
q:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if ap < 2 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if bX != D {
		e = 0
		goto c
	}
r:
	aq = -4
	ar = ao + -1
	if 0 < ar {
		D = ap * D
		E = E + aq
		F = F + aq
		ao = ar
		goto q
	}
	c = j
	goto a
p:
	f = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if as != 0 {
		goto s
	}
	if f < 2 {
		c = 1
		goto a
	}
	at = f & 3
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = 0
	if uint32(f) < 4 {
		aA = av
		aB = av
		goto t
	}
	aw = 0
	g = au
	ax = aw
	ay = aw
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	k = 1
	az = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(g+az)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	G = ax + base.B2i32(k < bZ) + base.B2i32(k < b0) + base.B2i32(k < b1) + base.B2i32(k < b2)
	H = ay + az
	if f&2147483644 != H {
		g = g + 16
		ax = G
		ay = H
		goto u
	}
	if at == 0 {
		aG = G
		goto v
	}
	aA = G
	aB = H
t:
	I = au + aB<<2
	aC = at
	aD = aA
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	aE = aD + base.B2i32(1 < b3)
	aF = aC + -1
	if aF != 0 {
		I = I + 4
		aC = aF
		aD = aE
		goto w
	}
	aG = aE
v:
	e = base.B2i32(aG < 2)
	goto c
s:
	if !(1 <= f) {
		e = 1
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	J = b5
	K = b4
	L = as
	aH = f
x:
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if aI < 2 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b6 != J {
		c = B
		goto a
	}
y:
	aJ = 4
	aK = aH + -1
	if aK != 0 {
		J = aI * J
		K = K + aJ
		L = L + aJ
		aH = aK
		goto x
	}
	e = 1
	goto c
o:
	R = 1
	if h < R {
		c = R
		goto a
	}
	S = N
	aS = h
	T = aL
	U = aN
z:
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if aT < 2 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if b9 == U {
		goto e
	}
	e = 0
	goto c
A:
	c = R
	goto a
e:
	aU = 4
	aV = aS + -1
	if aV != 0 {
		S = S + aU
		aS = aV
		T = T + aU
		U = aT * U
		goto z
	}
	goto A
l:
	V = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+28))) = V
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
	aX = 8
	ce = *(*int32)(unsafe.Add(a, uint32(l1+aX)))
	*(*int32)(unsafe.Add(a, uint32(b+aX))) = ce
	aY = 12
	cL = *(*int64)(unsafe.Add(a, uint32(l1+aY)))
	*(*int64)(unsafe.Add(a, uint32(b+aY))) = cL
	aZ = 40
	cf = *(*int32)(unsafe.Add(a, uint32(l1+aZ)))
	*(*int32)(unsafe.Add(a, uint32(b+aZ))) = cf
	a0 = 24
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+a0)))
	if a1 != 0 {
		goto B
	}
	a2 = 16974846
C:
	*(*int32)(unsafe.Add(a, uint32(b+a0))) = a2
	a3 = b + 36
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + W<<3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = V + W<<2
	d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	switch d {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if d < 1 {
		goto F
	}
	a4 = d & 3
	a5 = 28
	a6 = *(*int32)(unsafe.Add(a, uint32(b+a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+a5)))
	if uint32(d) < 4 {
		bc = 0
		goto G
	}
	a8 = 0
	a9 = a8
	n = a8
H:
	o = a6 + n
	p = a7 + n
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	X = 4
	ch = *(*int32)(unsafe.Add(a, uint32(p+X)))
	*(*int32)(unsafe.Add(a, uint32(o+X))) = ch
	ba = 8
	ci = *(*int32)(unsafe.Add(a, uint32(p+ba)))
	*(*int32)(unsafe.Add(a, uint32(o+ba))) = ci
	bb = 12
	cj = *(*int32)(unsafe.Add(a, uint32(p+bb)))
	*(*int32)(unsafe.Add(a, uint32(o+bb))) = cj
	Y = a9 + X
	if d&2147483644 != Y {
		a9 = Y
		n = n + 16
		goto H
	}
	if a4 == 0 {
		goto I
	}
	bc = Y
G:
	bd = bc << 2
	be = a4
	Z = a7 + bd
	aa = a6 + bd
J:
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	bf = 4
	bg = be + -1
	if bg != 0 {
		be = bg
		Z = Z + bf
		aa = aa + bf
		goto J
	}
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if ab == 0 {
		goto f
	}
	bh = d & 3
	bi = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if uint32(d) < 4 {
		bn = 0
		goto K
	}
	bj = 0
	bk = bj
	q = bj
L:
	r = bi + q
	s = ab + q
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	ac = 4
	cm = *(*int32)(unsafe.Add(a, uint32(s+ac)))
	*(*int32)(unsafe.Add(a, uint32(r+ac))) = cm
	bl = 8
	cn = *(*int32)(unsafe.Add(a, uint32(s+bl)))
	*(*int32)(unsafe.Add(a, uint32(r+bl))) = cn
	bm = 12
	co = *(*int32)(unsafe.Add(a, uint32(s+bm)))
	*(*int32)(unsafe.Add(a, uint32(r+bm))) = co
	ad = bk + ac
	if d&2147483644 != ad {
		bk = ad
		q = q + 16
		goto L
	}
	if bh == 0 {
		goto b
	}
	bn = ad
K:
	bo = bn << 2
	bp = bh
	ae = ab + bo
	af = bi + bo
M:
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	bq = 4
	br = bp + -1
	if br != 0 {
		bp = br
		ae = ae + bq
		af = af + bq
		goto M
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if ah == 0 {
		goto N
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if x < 1 {
		goto d
	}
	bG = x & 3
	bH = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if uint32(x) < 4 {
		bM = 0
		goto O
	}
	bI = 0
	y = bI
	bJ = bI
P:
	z = bH + y
	A = ah + y
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	ai = 4
	cF = *(*int32)(unsafe.Add(a, uint32(A+ai)))
	*(*int32)(unsafe.Add(a, uint32(z+ai))) = cF
	bK = 8
	cG = *(*int32)(unsafe.Add(a, uint32(A+bK)))
	*(*int32)(unsafe.Add(a, uint32(z+bK))) = cG
	bL = 12
	cH = *(*int32)(unsafe.Add(a, uint32(A+bL)))
	*(*int32)(unsafe.Add(a, uint32(z+bL))) = cH
	aj = bJ + ai
	if x&2147483644 != aj {
		y = y + 16
		bJ = aj
		goto P
	}
	if bG == 0 {
		goto d
	}
	bM = aj
O:
	bN = bM << 2
	ak = ah + bN
	al = bH + bN
	bO = bG
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cI
	bP = 4
	bQ = bO + -1
	if bQ != 0 {
		ak = ak + bP
		al = al + bP
		bO = bQ
		goto Q
	}
d:
	cJ = Fn2172(m, l0, b, l3)
	a = m.M
	Fn2582(m, b)
	a = m.M
	return cJ
B:
	a2 = a1
	goto C
f:
	t = *(*int32)(unsafe.Add(a, uint32(b+32)))
	i = *(*int32)(unsafe.Add(a, uint32(b+20)))
	cy = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(t+i<<2+-4))) = cy
	u = i + -2
	if u < 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if i&1 != 0 {
		ag = u
		goto R
	}
	by = 2
	bz = i<<(uint(by)%32) + -4
	cz = *(*int32)(unsafe.Add(a, uint32(bx+bz)))
	cA = *(*int32)(unsafe.Add(a, uint32(t+bz)))
	*(*int32)(unsafe.Add(a, uint32(t+u<<(uint(by)%32)))) = cz * cA
	ag = i + -3
R:
	if u == 0 {
		goto b
	}
	bA = ag << 2
	v = bx + bA
	w = bA + t + 4
	bB = ag + 1
S:
	cB = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	bC = cB * cC
	*(*int32)(unsafe.Add(a, uint32(w+-4))) = bC
	bD = -8
	bE = w + bD
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = cD * bC
	bF = bB + -2
	if bF != 0 {
		v = v + bD
		w = bE
		bB = bF
		goto S
	}
	goto b
F:
	cx = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if cx != 0 {
		goto b
	}
	goto f
E:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if bs == 0 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cq
U:
	cu = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bt
	bu = 32
	cv = *(*int32)(unsafe.Add(a, uint32(b+bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1+bu)))
	if bv != 0 {
		goto V
	}
	bw = l1 + 12
W:
	cw = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b+28))) = 0
	goto b
T:
	cr = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ct = base.I32_div_s(cr, cs)
	bt = ct
	goto U
V:
	bw = bv
	goto W
N:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	goto d
}
func Fn2452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, N, d, w, x, O, n, o, P, y, z, Q, p, A, R, B int32
	var f, q, C, c, D, S, b, T, E, r, F, U, s, V, W, X int32
	var Y, Z, aa, e, G, ab, g int32
	var H, I, J, ac, ad, h, t, ae, i, j, K, af, ag, u, ah, k int64
	var l, L, ai, aj int64
	_, _, _, _, _, _, _, _ = O, P, V, W, X, Y, Z, aa
	v = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = v
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l1))) = H
	if uint32(l0+-2049) < 4294965248 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[43]))
	if 2048 < uint32(w+l0) {
		goto b
	}
	x = l0 + 15
	if 2048 < uint32(w+x) {
		goto b
	}
	O = 0
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	o = n + x
	*(*int32)(unsafe.Add(a, _consts[43])) = o
	if uint32(o) < 2049 {
		goto f
	}
	P = 0
	y = *(*int32)(unsafe.Add(a, _consts[43]))
	if y == o {
		goto g
	}
	z = y
h:
	*(*int32)(unsafe.Add(a, _consts[43])) = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l1))) = J
i:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if R != 0 {
		goto j
	}
	B = 4096
k:
	f = B
c:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(q)
	C = -1
	if uint32(l0) < uint32(f^C) {
		goto l
	}
	c = l0
m:
	D = d + 14
	S = m.G0
	b = S - 32
	m.G0 = b
	if c != 0 {
		goto n
	}
	e = 0
d:
	m.G0 = b + 32
	if e != 0 {
		goto o
	}
	g = 0
a:
	m.G0 = d + 16
	return g
e:
	if l0 == 0 {
		g = v
		goto a
	}
	if uint32(l0) < 524288 {
		goto i
	}
	if 2097152 <= uint32(l0) {
		goto p
	}
	f = 65536
	goto c
f:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l1+14))) = uint8(Q)
	p = (n+15)&-16 + 19928000
	if l0 == 0 {
		goto q
	}
	base.MemoryFill(m, p, int32(0), l0)
q:
	if p == 0 {
		goto b
	}
	g = p
	goto a
g:
	z = n
	goto h
p:
	if !(8388608 <= uint32(l0)) {
		f = 262144
		goto c
	}
	if uint32(l0) < 33554432 {
		goto r
	}
	A = 4194304
s:
	f = A
	goto c
r:
	A = 1048576
	goto s
j:
	B = 65536
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(G)<<48 | aj<<32 | 1099511627776
	if G != 0 {
		g = e
		goto a
	}
	if l0 == 0 {
		goto t
	}
	base.MemoryFill(m, e, int32(0), l0)
t:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l1+14))) = uint8(ab)
	g = e
	goto a
l:
	c = (l0 + f + C) & (q - f)
	goto m
n:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(T)
	E = 1
	r = Fn2465(m, c, c, E, c, c, d+15, D, b+28)
	a = m.M
	if r == 0 {
		goto u
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn2466(m, 17038268, b)
	a = m.M
u:
	U = 0
	ac = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, _consts[45])) = ac + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == U {
		e = s
		goto d
	}
	V = 0
	ad = *(*int64)(unsafe.Add(a, _consts[46]))
	h = base.I64_extend_i32_u(c)
	t = ad + h
	*(*int64)(unsafe.Add(a, _consts[46])) = t
	ae = *(*int64)(unsafe.Add(a, _consts[47]))
	i = ae
v:
	if t <= i {
		goto w
	}
	W = 0
	j = *(*int64)(unsafe.Add(a, _consts[47]))
	if j == i {
		goto x
	}
	K = j
y:
	*(*int64)(unsafe.Add(a, _consts[47])) = K
	if j != i {
		i = j
		goto v
	}
w:
	X = 0
	af = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, _consts[48])) = af + h
	Y = 0
	ag = *(*int64)(unsafe.Add(a, _consts[49]))
	u = ag + h
	*(*int64)(unsafe.Add(a, _consts[49])) = u
	ah = *(*int64)(unsafe.Add(a, _consts[50]))
	k = ah
z:
	if u <= k {
		goto A
	}
	Z = 0
	l = *(*int64)(unsafe.Add(a, _consts[50]))
	if l == k {
		goto B
	}
	L = l
C:
	*(*int64)(unsafe.Add(a, _consts[50])) = L
	if l != k {
		k = l
		goto z
	}
A:
	aa = 0
	ai = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[51])) = ai + h
	e = s
	goto d
x:
	K = t
	goto y
B:
	L = u
	goto C
}
func Fn2489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, c, j, ac, ad, ae, af, ag, f, ah, x, y, z, ai int32
	var aj, ak, al, A, d, am, an, ao, B, k, g, C, ap, D, E, l int32
	var n, F, G, H, h, o, p, q, I, J, K, L, N, r, O, P int32
	var i, s, Q, t, R, e, S, T, U, aq, u, V, v int32
	var ar, W, X, Y, as, at, au, av, aw, Z, ax, w, ay, az int64
	_, _ = ak, am
	aa = m.G0
	b = aa - 16
	m.G0 = b
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	if ab != 1 {
		goto a
	}
	c = l0 + 32
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	if ar == 0 {
		goto a
	}
	j = l0 + 40
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if af == 0 {
		goto a
	}
b:
	ag = m.G0
	f = ag - 16
	m.G0 = f
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	x = Fn9195(m, ah, 1, f+8)
	a = m.M
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = x
	z = -1
d:
	m.G0 = f + 16
	if z != 0 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = base.I32_div_s(ai, int32(1000000))
	Z = at*1000 + base.I64_extend_i32_s(aj)
f:
	if l1 != 0 {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	if Z < ax {
		goto a
	}
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	ay = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	az = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	B = 0
	k = B
	g = B
h:
	C = g << 2
	ap = *(*int32)(unsafe.Add(a, uint32(b+C)))
	D = int32(uint32(ap) >> (uint(k) % 32))
	if D == 0 {
		goto i
	}
	h = D
	o = g
	p = k & 31
j:
	if h&1 != 0 {
		N = h
		r = p
		goto k
	}
	q = h
	I = p
l:
	J = 1
	K = I + J
	L = int32(uint32(q) >> (uint(J) % 32))
	if q&2 == 0 {
		q = L
		I = K
		goto l
	}
	N = L
	r = K
k:
	O = r + o<<5
	P = N
	i = o
	s = 0
m:
	Q = 0 - s
	t = P
	R = s << 15
n:
	e = Q + -1
	S = R + 32768
	T = int32(uint32(t) >> 1)
	if t&2 != 0 {
		Q = e
		t = T
		R = S
		goto n
	}
	if (r-e)&31 != 0 {
		u = T
		V = i
		goto o
	}
	if 2 < uint32(i) {
		goto p
	}
	U = i + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b+U<<2)))
	u = aq
	V = U
o:
	if u&1 != 0 {
		P = u
		i = V
		s = 0 - e
		goto m
	}
p:
	if e == 0 {
		goto a
	}
	Fn2517(m, l0, l0+O<<15, S)
	a = m.M
	v = O - e
	if uint32(v) < 128 {
		k = v
		g = int32(uint32(v) >> 5)
		goto h
	}
a:
	m.G0 = b + 16
	return
e:
	ak = 0
	al = m.G0
	A = 16
	d = al - A
	m.G0 = d
	am = Fn9177(m, 19551284, d)
	a = m.M
	au = *(*int64)(unsafe.Add(a, _consts[54]))
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, _consts[55]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + A
	aw = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(av-au), float64(1e+09)), base.F64_convert_i32_s(an)), base.F64_convert_i32_s(ao))), int64(1000000))
	Z = aw
	goto f
c:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	W = *(*int64)(unsafe.Add(a, uint32(f)+8))
	X = 1000000000
	Y = base.I64_div_u_s(W, X)
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	as = W - Y*X
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(as)
	z = y
	goto d
i:
	E = g + 1
	if E == 4 {
		goto a
	}
	l = b | 4 + C
	n = E
q:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F != 0 {
		h = F
		o = n
		p = 0
		goto j
	}
	G = 4
	H = n + 1
	if H != G {
		l = l + G
		n = H
		goto q
	}
	goto a
	goto a
}
func Fn2513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, s, t, f, u, k, v, c, l, w, x, y, z, A, n, h int32
	var b, d, B, o, G, C, D, p, e int32
	var g, H, q, I, i, j, E, J, K, r, L, N, O, P int64
	if 524287 < uint32(l1) {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if F != 0 {
		goto h
	}
	s = 4096
i:
	f = s
a:
	u = 2097156
	k = (l1 + f + -1) & (0 - f)
	if 2097152 < uint32(k) {
		goto j
	}
	v = k | 3
k:
	if l2 != 0 {
		goto l
	}
	c = v
m:
	l = int32(uint32(c) >> 2)
	if 19 < uint32(c) {
		goto n
	}
	w = 1
	if 7 < uint32(c) {
		goto o
	}
	x = w
p:
	n = x
b:
	h = Fn2515(m, l0, l0+n*12+712, k, l2)
	a = m.M
	if h == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int64(*(*uint32)(unsafe.Add(a, uint32(h+32))))
	if g == 0 {
		p = b
		goto d
	}
	d = b + 672
	if uint32(d) < 19620544 {
		goto e
	}
	if 19624704 <= uint32(d) {
		goto e
	}
	B = b + 688
	H = *(*int64)(unsafe.Add(a, uint32(B)))
	q = H + g
	*(*int64)(unsafe.Add(a, uint32(B))) = q
	o = b + 680
	I = *(*int64)(unsafe.Add(a, uint32(o)))
	i = I
q:
	if q <= i {
		goto r
	}
	j = *(*int64)(unsafe.Add(a, uint32(o)))
	if j == i {
		goto s
	}
	E = j
t:
	*(*int64)(unsafe.Add(a, uint32(o))) = E
	if j != i {
		i = j
		goto q
	}
r:
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = J + g
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = G
d:
	e = p + 768
	if uint32(e) < 19620544 {
		goto f
	}
	if 19624704 <= uint32(e) {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = O + 1
	return h
g:
	if 2097152 <= uint32(l1) {
		goto u
	}
	f = 65536
	goto a
h:
	s = 65536
	goto i
u:
	if !(8388608 <= uint32(l1)) {
		f = 262144
		goto a
	}
	if uint32(l1) < 33554432 {
		goto v
	}
	t = 4194304
w:
	f = t
	goto a
v:
	t = 1048576
	goto w
j:
	v = u
	goto k
l:
	c = u
	goto m
n:
	if uint32(c) <= 32771 {
		goto x
	}
	n = 73
	goto b
o:
	x = (l + w) & 14
	goto p
x:
	if uint32(c) < 68 {
		goto y
	}
	y = l
z:
	z = y + -1
	A = base.I32_clz(z)
	n = int32(uint32(z)>>(uint(29-A)%32))&3 - A<<2 + 121
	goto b
y:
	y = (l + 3) & 60
	goto z
c:
	return h
e:
	C = b + 688
	K = *(*int64)(unsafe.Add(a, uint32(C)))
	r = K + g
	*(*int64)(unsafe.Add(a, uint32(C))) = r
	D = b + 680
	L = *(*int64)(unsafe.Add(a, uint32(D)))
	if r <= L {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = r
A:
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = N + g
	p = b
	goto d
s:
	E = q
	goto t
f:
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = P + 1
	goto c
}
func Fn2621(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, i, d, S, T, s, U, t, V, u, v, W, X, j, b int32
	var Y, Z, w, aa, x, ab, y, z, ac, ad, k, c, ae, af, ag, A int32
	var ah, B, ai, C, aj, D, e, E, f, F, l, n, ak, al, G, g int32
	var H, am, I, o, J, K, h, p, L, q, N, r, O, P int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = m.G0
	i = R - 16
	m.G0 = i
	d = Fn1789(m, Q, i+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if S == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, T, 16876685)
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
	b = Fn1789(m, W, j+v)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Y == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Z, 16876685)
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
	c = Fn1789(m, ac, k+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, af, 16876685)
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
	h = Fn2328(m, 19633056)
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
	Fn2323(m, o)
	a = m.M
d:
	goto c
a:
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	if n == F {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57]))) = al + -1
	Fn2386(m, n)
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
	G = Fn2328(m, 19632768)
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
func Fn2776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, a3, h, k, a4, Q, b, R, a5, a6, a7, S, D, T, U, a8 int32
	var V, a9, ba, q, E, bb, j, F, bc, bd, be, W, X, r, l, bf int32
	var Y, Z, bg, aa, bh, ab, ac, bi, ad, ae, af, bj, bk, c, ag, bl int32
	var ah, bm, ai, bn, bo, bp, bq, n, br, bs, bt, s, bu, aj, ak, al int32
	var am, bv, G, H, an, bw, t, ao, ap, bx, aq, u, by, bz, v, w int32
	var bA, bB, ar, as, I, o, at, au, x, av, aw, y, bC, bD, J, ax int32
	var ay, az, aA, aB, aC, K, aD, bE, aE, bF, aF, f, bG, z, A, bH int32
	var bI, aG, i, aH, aI, aJ, aK, aL, L, aM, bJ, aN, bK, g, aO, N int32
	var aP, O, bL, bM, bN, bO, bP, aQ, aR, aS, aT, aU, bQ, aV, aW, aX int32
	var P, bR, d, B, bS, bT, bU, p, aY, aZ, a0, a1, a2, e int32
	_, _, _ = bi, bj, bq
	C = 0
	a3 = m.G0
	h = a3 - 32
	m.G0 = h
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	Q = int32(uint32(a4+-16) >> 2)
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = Q + b
	if R < C {
		e = C
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if a5&2 == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[9]))
	a7 = *(*int32)(unsafe.Add(a, uint32(k+180)))
	S = a7 + -1
	D = a6 + S*28
	T = D + 91548
	if 10 < uint32(S) {
		goto t
	}
	U = D + 97240
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	if a8 == k {
		goto v
	}
	V = U
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(V+16)))
	q = a9
x:
	E = 19717020
	bb = m.G0
	j = bb - 16
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if F == 19614240 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if bc&536870912 != 0 {
		goto c
	}
	bd = Fn2866(m, F, 19614240)
	a = m.M
	if bd != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	c = 0
b:
	m.G0 = j + 16
	if c != 0 {
		goto y
	}
	ag = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(bl+88)))
	if ah == ag {
		ai = ag
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bm
z:
	if ai != 0 {
		e = C
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 19717020
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bn
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	bq = Fn4454(m, bp, 16834592, h)
	a = m.M
	e = bo
a:
	m.G0 = h + 32
	return e
y:
	n = 0
	if c != 0 {
		goto A
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	aq = -1
B:
	u = aq
g:
	if u < 0 {
		e = n
		goto a
	}
	if b != 0 {
		goto C
	}
	f = 19731580
h:
	if f == 0 {
		e = n
		goto a
	}
	bG = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	if A == bG {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30]))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31]))) = bI + -1
	Fn2386(m, A)
	a = m.M
	i = A
E:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+3836)))
	aK = aJ + 4
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	L = i + -8
	*(*int32)(unsafe.Add(a, uint32(aL))) = L
	aM = i + -4
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL | bJ&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = aH
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aH
	aN = aI + 3824
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bK + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = L
	g = i
F:
	if g == 0 {
		goto i
	}
	if R <= b {
		goto j
	}
	aO = 20
	N = b*aO - u*aO
	aP = Q
	O = b<<2 + l0 + 16
G:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+120)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+N)))
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	bP = Fn2031(m, g, bN, bO)
	a = m.M
	if bP < 0 {
		goto i
	}
	aQ = aP + -1
	if aQ == 0 {
		goto j
	}
	N = N + 20
	aP = aQ
	O = O + 4
	goto G
s:
	ba = *(*int32)(unsafe.Add(a, uint32(k+132)))
	q = ba
	goto x
t:
	U = T
	goto u
v:
	V = T
	goto w
c:
	be = *(*int32)(unsafe.Add(a, _consts[59]))
	if be != 19646544 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, _consts[60]))
	if W != -1 {
		af = W
		goto k
	}
H:
	X = Fn2347(m, E)
	a = m.M
	if X != -1 {
		af = X
		goto k
	}
	r = 0
	l = Fn4477(m)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	if bf == Y {
		goto I
	}
	Fn4456(m, l)
	a = m.M
	c = r
	goto b
k:
	bj = Fn1934(m, q, E, af, j+12)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = bk
	goto b
I:
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if Z != 19614240 {
		goto J
	}
	ab = 17017318
	ac = Y
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	bi = Fn4454(m, ac, ab, j)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		c = r
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		c = r
		goto b
	}
	Fn2323(m, l)
	a = m.M
	c = r
	goto b
J:
	bg = Fn2866(m, Z, 19614240)
	a = m.M
	if bg != 0 {
		goto L
	}
	aa = 17017359
M:
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = aa
	ac = bh
	goto K
L:
	aa = 17017318
	goto M
A:
	br = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&1 == 0 {
		bt = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bt, 16928100)
		a = m.M
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(s)) {
		bu = *(*int32)(unsafe.Add(a, uint32(c+12)))
		u = bu * (1 - s&3)
		goto g
	}
	aj = 3
	ak = int32(uint32(s) >> (uint(aj) % 32))
	al = s & aj
	am = ak<<2 + c
	bv = *(*int32)(unsafe.Add(a, uint32(am+8)))
	G = bv
	H = am + 4
	an = ak + -1
N:
	if 3 < uint32(G) {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	t = bw | G<<30
	ao = an + -1
	if 0 < ao {
		G = t
		H = H + -4
		an = ao
		goto N
	}
	if t < 0 {
		goto O
	}
	u = t * (1 - al)
	goto g
d:
	bx = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bx, 16800745)
	a = m.M
	goto f
O:
	if uint32(al) < 2 {
		goto d
	}
	ap = -2147483648
	if t == ap {
		aq = ap
		goto B
	}
	goto d
C:
	if -1 < b {
		goto P
	}
	Fn4503(m, 16937735, 40)
	a = m.M
l:
	aF = 0
Q:
	f = aF
	goto h
m:
	at = 0
	au = b
	x = at
	av = at
R:
	aw = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0+16+x)))
	if av&aw != 0 {
		J = aw
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+85))))
	J = int32(uint32(bD&64) >> 6)
S:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(o+x+16))) = y
	ay = au + -1
	if ay != 0 {
		au = ay
		x = x + 4
		av = J
		goto R
	}
	if J == 0 {
		aF = o
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+3836)))
	aB = aA + 4
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	K = o + -8
	*(*int32)(unsafe.Add(a, uint32(aC))) = K
	aD = o + -4
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC | bE&3
	aE = az + 3824
	bF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aA
	*(*int32)(unsafe.Add(a, uint32(aB))) = K
	f = o
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	o = I
	goto m
P:
	if 20 < uint32(b) {
		goto U
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	v = bz + b<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if w == by {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11]))) = bB + -1
	Fn2386(m, w)
	a = m.M
	I = w
	goto n
V:
	as = Fn4493(m)
	a = m.M
	if as != 0 {
		o = as
		goto m
	}
	goto l
o:
	ar = Fn4590(m, 19637168, b)
	a = m.M
	if ar != 0 {
		I = ar
		goto n
	}
	goto l
U:
	if 536870907 < uint32(b) {
		goto V
	}
	goto o
p:
	Fn2323(m, g)
	a = m.M
	e = a2
	goto a
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	aV = 17019409
	aW = 16
	aX = h + aW
	P = 0
	bR = m.G0
	d = bR - aW
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	B = Fn5126(m, aV, P)
	a = m.M
	if B < P {
		p = P
		goto e
	}
	if B != 0 {
		goto W
	}
	p = 19619644
e:
	m.G0 = d + 16
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		e = p
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		e = p
		goto a
	}
	a2 = p
	goto p
i:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto r
	}
	Fn2323(m, f)
	a = m.M
r:
	if g == 0 {
		e = n
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		e = n
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU == 0 {
		a2 = n
		goto p
	}
	e = n
	goto a
D:
	aG = Fn4588(m, 19611248)
	a = m.M
	if aG != 0 {
		i = aG
		goto E
	}
	Fn1928(m, 19614452)
	a = m.M
	g = 0
	goto F
W:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bS
	if B == 1 {
		bT = Fn5127(m, d+8, d+4)
		a = m.M
		p = bT
		goto e
	}
	bU = Fn5128(m, d+8, d+4, 0, B)
	a = m.M
	p = bU
	goto e
}
func Fn2804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, V, e, f, W, X, Y, j, Z, aa, t, u, c, v, w, k int32
	var ab, x, l, y, n, z, A, B, ac, ad, C, d, ae, af, ag, o int32
	var b, D, E, g, F, h, G, i, ah, H, ai, aj, ak, p, I, J int32
	var q, r, K, al, L, N, O, P, Q, R, s, S, am, T, an int32
	_, _ = ac, ag
	if l1 == 0 {
		return 19731580
	}
	if l1 < 0 {
		goto d
	}
	if 20 < uint32(l1) {
		goto e
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	e = V + l1<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if f == U {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = X + -1
	Fn2386(m, f)
	a = m.M
	o = f
f:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	b = o
g:
	D = l1 & 3
	if uint32(l1) < 4 {
		I = 0
		goto h
	}
	E = 0
	g = E
	F = E
i:
	h = b + g
	G = 16
	i = l0 + g
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = ah
	H = 4
	ai = *(*int32)(unsafe.Add(a, uint32(i+H)))
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ak
	p = F + H
	if l1&2147483644 != p {
		g = g + G
		F = p
		goto i
	}
	if D == 0 {
		goto j
	}
	I = p
h:
	J = I << 2
	q = l0 + J
	r = J + b + 16
	K = D
k:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	L = 4
	N = K + -1
	if N != 0 {
		q = q + L
		r = r + L
		K = N
		goto k
	}
j:
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = b + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	S = b + -4
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | am&3
	T = O + 3824
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = s
	return b
d:
	ac = 0
	ad = m.G0
	C = 16
	d = ad - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937735
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = Fn4459(m, ae, af, 16855515, d)
	a = m.M
	m.G0 = d + C
	return 0
b:
	l = l0
	y = l1
l:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, n)
	a = m.M
c:
	B = y + -1
	if B != 0 {
		l = l + 4
		y = B
		goto l
	}
	return 0
m:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	x = Fn1228(m, ab)
	a = m.M
	if x != 0 {
		b = x
		goto g
	}
	goto b
a:
	Y = 19637168
	if -1 < l1 {
		goto n
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	k = 0
o:
	if k != 0 {
		o = k
		goto f
	}
	goto b
e:
	if 536870907 < uint32(l1) {
		goto m
	}
	goto a
n:
	j = 0
	Z = *(*int32)(unsafe.Add(a, _consts[61]))
	aa = *(*int32)(unsafe.Add(a, _consts[62]))
	t = 3
	u = *(*int32)(unsafe.Add(a, _consts[63]))
	c = Fn4589(m, (Z+aa*l1+t)&-4, (int32(uint32(u)>>14)&1+base.B2i32(u&24 != j))<<(uint(t)%32))
	a = m.M
	if c == j {
		w = j
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = Y
	v = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = v + 1
q:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	w = c
p:
	k = w
	goto o
}
func Fn3003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, g, h, N, O, P, Q, i, j, u, v, w, R, x int32
	var k, l, y, n, z, o, S, d, p, q, A, B, T, C, D, E int32
	var r, s, F, G, t, H, I, J, e, f, b int32
	K = m.G0
	c = K - 16
	m.G0 = c
	L = Fn2340(m, l1, 19700032, c+12)
	a = m.M
	if 0 <= L {
		goto h
	}
	b = -1
a:
	m.G0 = c + 16
	return b
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto i
	}
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if N&536870912 != 0 {
		goto k
	}
j:
	if h == 19614240 {
		goto l
	}
	O = Fn2866(m, h, 19614240)
	a = m.M
	if O == 0 {
		goto c
	}
l:
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, P, 16789825)
	a = m.M
	i = -1
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto e
	}
	Fn2323(m, j)
	a = m.M
e:
	if !(0 <= i) {
		b = -1
		goto a
	}
i:
	w = 0
	R = Fn2340(m, l1, 19699260, c+8)
	a = m.M
	if w <= R {
		goto m
	}
	b = -1
	goto a
k:
	Q = Fn1983(m, l0, g, 1, 0)
	a = m.M
	i = Q
	goto d
c:
	Fn4503(m, 16937485, 4369)
	a = m.M
	i = -1
	goto d
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		b = w
		goto a
	}
	k = Fn581(m, x)
	a = m.M
	if k < 0 {
		goto n
	}
	if k == 0 {
		goto f
	}
	o = 0
o:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = Fn508(m, S, o)
	a = m.M
	if d != 0 {
		goto p
	}
	p = -1
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		b = p
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	if B == 0 {
		e = q
		f = p
		goto b
	}
	b = p
	goto a
b:
	Fn2323(m, e)
	a = m.M
	b = f
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H <= 1073741823 {
		goto q
	}
	b = 0
	goto a
n:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		b = -1
		goto a
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z == 0 {
		e = l
		f = n
		goto b
	}
	b = n
	goto a
r:
	r = -1
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		b = r
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	if G == 0 {
		e = s
		f = r
		goto b
	}
	b = r
	goto a
p:
	T = Fn3003(m, l0, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	if T <= -1 {
		goto r
	}
	E = o + 1
	if k == E {
		goto f
	}
	o = E
	goto o
q:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	J = 0
	if I != 0 {
		b = J
		goto a
	}
	e = t
	f = J
	goto b
}
func Fn3016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, c, R, k, B, aZ, S, b, a0, q, a1, r, a2, T, s, a3 int32
	var C, e, U, V, W, X, D, Y, Z, aa, E, ab, ac, a4, l, t int32
	var ad, F, f, G, n, ae, af, ag, ah, u, v, ai, aj, a5, ak, al int32
	var am, a6, g, an, ao, ap, aq, H, h, I, o, ar, as, at, au, w int32
	var x, av, aw, a7, ax, a8, ay, a9, ba, bb, az, J, aA, aB, bc, aC int32
	var aD, K, L, N, bd, d, O, be, bf, bg, aE, aF, i, bh, aG, aH int32
	var bi, aI, bj, aJ, aK, bk, aL, aM, aN, bl, p, aO, aP, aQ, y, z int32
	var P, aR, j, bm, aS, bn, aT, aU, bo, A, bp, aV, bq, br, aW, bs int32
	var aX, Q int32
	_ = bk
	aY = m.G0
	c = aY - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if R&512 != 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if k == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aZ = Fn9540(m, B)
	a = m.M
	S = Fn9531(m, B, 46, aZ+1)
	a = m.M
	if S != 0 {
		goto o
	}
	b = B
p:
	if b&3 == 0 {
		e = b
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a0 != 0 {
		goto q
	}
	t = b - b
r:
	if t != 0 {
		goto s
	}
	ak = 0
t:
	if ak != 0 {
		goto d
	}
	al = 40
	am = k + t
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a6 != al {
		goto d
	}
	g = am
	an = al
u:
	ao = an & 255
	switch ao {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto e
	case 10:
		goto v
	default:
	}
	if ao != 41 {
		goto e
	}
	ap = 17038668
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aq != 0 {
		goto w
	}
	av = ap
	aw = 0
x:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw-a7 != 0 {
		goto e
	}
	ax = g + 6
	if ax != 0 {
		A = ax
		goto y
	}
d:
	A = k
y:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bp != 0 {
		goto z
	}
	Q = 19619644
l:
	m.G0 = c + 16
	return Q
k:
	if R&2 == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	az = bb + -1
	J = ba + az*28
	aA = J + 91548
	if 10 < uint32(az) {
		goto B
	}
	aB = J + 97240
C:
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	if bc == l0 {
		goto D
	}
	aC = aB
E:
	aD = aC + 16
F:
	K = *(*int32)(unsafe.Add(a, uint32(aD)))
	L = 19700160
	N = c + 12
	bd = m.G0
	d = bd - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if O == 19614240 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if be&536870912 != 0 {
		goto f
	}
	bf = Fn2866(m, O, 19614240)
	a = m.M
	if bf != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	P = -1
m:
	m.G0 = d + 16
	if P != 0 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = aR + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19619644
b:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = bo
	goto l
o:
	b = S + 1
	goto p
c:
	t = l - b
	goto r
a:
	U = e + -5
	V = e + -4
I:
	W = 4
	X = U + W
	D = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = D
		goto I
	}
	aa = X
	E = D
J:
	ab = 1
	ac = aa + ab
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a4 != 0 {
		aa = ac
		E = E + ab
		goto J
	}
	l = ac
	goto c
q:
	q = b + 1
	if q&3 == 0 {
		e = q
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a1 == 0 {
		l = q
		goto c
	}
	r = b + 2
	if r&3 == 0 {
		e = r
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a2 == 0 {
		l = r
		goto c
	}
	T = 3
	s = b + T
	if s&T == 0 {
		e = s
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a3 == 0 {
		l = s
		goto c
	}
	C = b + 4
	if C&3 != 0 {
		l = C
		goto c
	}
	e = C
	goto a
s:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad != 0 {
		goto K
	}
	ai = b
	aj = 0
L:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ak = aj - a5
	goto t
K:
	F = k + 1
	f = b
	G = t + -1
	n = ad
M:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n&255 != ae {
		u = f
		v = n
		goto g
	}
	if ae == 0 {
		u = f
		v = n
		goto g
	}
	if G == 0 {
		u = f
		v = n
		goto g
	}
	af = 1
	ag = f + af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah != 0 {
		F = F + af
		f = ag
		G = G + -1
		n = ah
		goto M
	}
	u = ag
	v = 0
g:
	ai = u
	aj = v & 255
	goto L
e:
	ay = g + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	g = ay
	an = a9
	goto u
v:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if a8 == 10 {
		goto d
	}
	goto e
w:
	H = g + 1
	h = ap
	I = 5
	o = aq
N:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o&255 != ar {
		w = h
		x = o
		goto h
	}
	if ar == 0 {
		w = h
		x = o
		goto h
	}
	if I == 0 {
		w = h
		x = o
		goto h
	}
	as = 1
	at = h + as
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if au != 0 {
		H = H + as
		h = at
		I = I + -1
		o = au
		goto N
	}
	w = at
	x = 0
h:
	av = w
	aw = x & 255
	goto x
A:
	aD = l0 + 132
	goto F
B:
	aB = aA
	goto C
D:
	aC = aA
	goto E
G:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(bm+136)))
	if aS == 0 {
		goto b
	}
	bn = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, j, 0, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
	goto b
f:
	bg = *(*int32)(unsafe.Add(a, _consts[66]))
	if bg != 19646544 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, _consts[67]))
	if aE != -1 {
		aN = aE
		goto n
	}
O:
	aF = Fn2347(m, L)
	a = m.M
	if aF != -1 {
		aN = aF
		goto n
	}
	i = Fn4477(m)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	if bh == aG {
		goto P
	}
	Fn4456(m, i)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	P = -1
	goto m
n:
	bl = Fn1934(m, K, L, aN, d+12)
	a = m.M
	if bl != -3 {
		goto Q
	}
	y = 0
	z = -1
j:
	*(*int32)(unsafe.Add(a, uint32(N))) = y
	P = z
	goto m
P:
	aH = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if aH != 19614240 {
		goto R
	}
	aJ = 17017318
	aK = aG
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	bk = Fn4454(m, aK, aJ, d)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
	goto i
R:
	bi = Fn2866(m, aH, 19614240)
	a = m.M
	if bi != 0 {
		goto T
	}
	aI = 17017359
U:
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = aI
	aK = bj
	goto S
T:
	aI = 17017318
	goto U
Q:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		aO = 0
		y = aO
		z = aO
		goto j
	}
	aP = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		y = p
		z = aP
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
	y = p
	z = aP
	goto j
z:
	aV = Fn9540(m, A)
	a = m.M
	if -1 < aV {
		goto V
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, br, 16876201)
	a = m.M
	aX = bq
W:
	Q = aX
	goto l
V:
	aW = 0
	bs = Fn3308(m, A, aV, 1, aW, aW)
	a = m.M
	aX = bs
	goto W
}
func Fn3136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, X, b, s, t, Y, Z, u, aa, v, ab, ac, i, w, j, x int32
	var y, ad, k, z, l, A, B, C, D, E, ae, af, F, ag, d, ah int32
	var ai, G, p, H, aj, I, ak, J, al, q, am, K, an, ao, e, L int32
	var ap, aq, N, ar, as, at, c, n, O, P, o, Q, R, S, au, av int32
	var g, aw, T, U, f, V, W, h int32
	r = 0
	X = m.G0
	b = X - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 != 19635908 {
		goto k
	}
	s = 17000612
	t = Fn9540(m, s)
	a = m.M
	if -1 < t {
		goto l
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Z, 16876201)
	a = m.M
	v = Y
m:
	c = v
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	if c != 0 {
		goto n
	}
	h = -1
b:
	m.G0 = b + 16
	return h
k:
	if l1 != 19619832 {
		goto o
	}
	ab = Fn3257(m, l0, 16896318, 4)
	a = m.M
	h = ab
	goto b
l:
	u = 0
	aa = Fn3308(m, s, t, 1, u, u)
	a = m.M
	v = aa
	goto m
o:
	ac = m.G0
	i = ac - 16
	m.G0 = i
	w = Fn2340(m, l1, 19702472, i+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	m.G0 = i + 16
	if w < 1 {
		C = w
		goto p
	}
	ad = m.G0
	k = ad - 16
	m.G0 = k
	z = Fn2340(m, l1, 19699196, k+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto g
	}
	Fn2323(m, l)
	a = m.M
g:
	m.G0 = k + 16
	if 0 < z {
		goto c
	}
	C = z
p:
	D = 0
	if C < D {
		c = D
		goto a
	}
	E = 0
	ae = Fn2340(m, l1, 19702692, b+12)
	a = m.M
	if ae < E {
		c = E
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 0 {
		goto c
	}
	F = 0
	ag = Fn2340(m, l1, 19702064, b+8)
	a = m.M
	if ag < F {
		c = F
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto c
	}
	if d == 19619644 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if ai&16 == 0 {
		K = d
		goto q
	}
	G = 16811200
	p = 0
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if H&64 == p {
		q = p
		goto i
	}
	aj = Fn9540(m, G)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj != I {
		q = p
		goto i
	}
	if H&32 == 0 {
		goto r
	}
	J = d + 20
s:
	al = Fn9530(m, J, G, I)
	a = m.M
	q = base.B2i32(al == 0)
i:
	if q != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = am
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	ao = m.G0
	e = ao - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	L = e + 12
	Fn3245(m, L)
	a = m.M
	ap = Fn3325(m, L, 16956917, b)
	a = m.M
	if -1 < ap {
		goto u
	}
	Fn3249(m, e+12)
	a = m.M
	N = 0
v:
	m.G0 = e + 48
	c = N
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = Fn2333(m, as)
	a = m.M
	c = at
	goto a
c:
	ar = Fn2334(m, l1)
	a = m.M
	c = ar
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(d+28)))
	J = ak
	goto s
u:
	aq = Fn3264(m, e+12)
	a = m.M
	N = aq
	goto v
n:
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if S != 19646544 {
		goto w
	}
	au = Fn3254(m, l0, c)
	a = m.M
	f = au
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		h = f
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		h = f
		goto b
	}
	Fn2323(m, c)
	a = m.M
	h = f
	goto b
w:
	if S == 19610276 {
		av = Fn1829(m, l0, c, 10, 0)
		a = m.M
		f = av
		goto h
	}
	g = Fn2333(m, c)
	a = m.M
	if g == 0 {
		f = -1
		goto h
	}
	aw = Fn3254(m, l0, g)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto j
	}
	Fn2323(m, g)
	a = m.M
j:
	f = aw
	goto h
}
func Fn3425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	F = Fn3426(m, f, q, d, e)
	b = m.M
	if F != 0 {
		h = F
		goto d
	}
	W = 0
	X = -1
r:
	Fn2582(m, W)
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
	U = Fn3429(m, j+g, a, h, d, 2147483647, t)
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
	N = Fn3427(m, j+g<<1, a, h, d, 2147483647, r)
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
	S = Fn3428(m, j+g<<2, a, h, d, 2147483647, s)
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
func Fn3444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, H, I, J, ar, K, f, as, i, at, j, au, L, k, av, p int32
	var d, N, O, P, Q, q, R, S, T, r, U, V, aw, g, e, ax int32
	var s, t, u, v, W, X, Y, Z, aa, l, ab, ac, ay, b, ad, ae int32
	var n, w, x, af, ag, ah, y, ai, z, A, aj, ak, al, am, B, C int32
	var D, E, an, ao, F, G, ap, c, az, aA, aq, o int32
	_ = ax
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	H = h & 32
	I = int32(uint32(h)>>2) & 7
	if I != 1 {
		goto g
	}
	if H == 0 {
		goto h
	}
	if h&64 != 0 {
		goto i
	}
	J = 28
j:
	K = l0 + J
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1&3 == 0 {
		d = l1
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if as != 0 {
		goto l
	}
	e = l1 - l1
m:
	ax = base.B2i32(uint32(f) < uint32(e))
	if uint32(f) < uint32(e) {
		goto n
	}
	s = e
o:
	t = 0
	if s == t {
		l = t
		goto f
	}
	u = K
	v = l1
	W = s
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if X != Y {
		goto q
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		u = u + Z
		v = v + Z
		W = aa
		goto p
	}
	l = t
f:
	if l == 0 {
		goto r
	}
	return l>>31 | 1
g:
	if H == 0 {
		goto s
	}
	if h&64 != 0 {
		goto t
	}
	ac = 28
u:
	b = l0 + ac
v:
	switch I + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 0 {
		goto y
	}
	c = 0
b:
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if az == c {
		goto z
	}
	return 1
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	K = ar
	goto k
i:
	J = 20
	goto j
r:
	if uint32(f) <= uint32(e) {
		goto A
	}
	return 1
c:
	e = g - l1
	goto m
a:
	N = d + -5
	O = d + -4
B:
	P = 4
	Q = N + P
	q = O + P
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = q
		goto B
	}
	T = Q
	r = q
C:
	U = 1
	V = T + U
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aw != 0 {
		T = V
		r = r + U
		goto C
	}
	g = V
	goto c
l:
	i = l1 + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if at == 0 {
		g = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if au == 0 {
		g = j
		goto c
	}
	L = 3
	k = l1 + L
	if k&L == 0 {
		d = k
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if av == 0 {
		g = k
		goto c
	}
	p = l1 + 4
	if p&3 != 0 {
		g = p
		goto c
	}
	d = p
	goto a
n:
	s = f
	goto o
q:
	l = X - Y
	goto f
A:
	if uint32(f) < uint32(e) {
		goto D
	}
	ab = 0
E:
	return ab
D:
	ab = -1
	goto E
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = ay
	goto v
t:
	ac = 20
	goto u
d:
	return o
e:
	if uint32(G) < uint32(F) {
		goto F
	}
	ap = 1
G:
	return ap
H:
	F = x
	G = w & 255
	goto e
x:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ah != 0 {
		goto I
	}
	c = 0
	goto b
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ad == 0 {
		c = 0
		goto b
	}
	ae = 1
	n = 0
	w = ad
J:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if x == 0 {
		o = ae
		goto d
	}
	if w&255 != x {
		goto H
	}
	af = n + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+ae+n))))
	if ag != 0 {
		n = af
		w = ag
		goto J
	}
	c = af
	goto b
I:
	y = 0
	ai = ah
	z = b + 2
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	if A == 0 {
		o = 1
		goto d
	}
	aj = ai & 65535
	if aj != A {
		F = A
		G = aj
		goto e
	}
	ak = y + 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if al != 0 {
		y = ak
		ai = al
		z = z + 2
		goto K
	}
	c = ak
	goto b
y:
	B = 0
	C = am
	D = b + 4
L:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	if E == 0 {
		o = 1
		goto d
	}
	if C != E {
		F = E
		G = C
		goto e
	}
	an = B + 1
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if ao == 0 {
		c = an
		goto b
	}
	B = an
	C = ao
	D = D + 4
	goto L
F:
	ap = -1
	goto G
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if aA != 0 {
		goto M
	}
	aq = 0
N:
	o = aq
	goto d
M:
	aq = -1
	goto N
}
func Fn3570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, j, v, ac, g, w, h, x, l, y, z, n, b, ad, ae, A int32
	var af, ag, ah, B, ai, aj, ak, C, al, D, o, E, F, G, p, H int32
	var I, q, c, am, an, J, ao, ap, aq, K, ar, as, at, L, au, N int32
	var r, O, P, av, aw, ax, e, ay, az, Q, aA, aB, aC, R, aD, S int32
	var s, T, U, t, d, aE, aF, V, aG, aH, aI, W, aJ, aK, aL, X int32
	var aM, Y, u, Z, aa, i, ab, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k&32 == 0 {
		goto j
	}
	if k&64 != 0 {
		goto k
	}
	v = 28
l:
	g = l0 + v
m:
	w = int32(uint32(k)>>2) & 7
	h = 19571624
	switch j {
	case 0:
		f = h
		goto a
	case 1:
		goto n
	default:
	}
	if 1 <= j {
		goto o
	}
	i = 0
b:
	if i != 0 {
		goto p
	}
	ab = 19571624
q:
	f = ab
a:
	return f
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g = ac
	goto m
k:
	v = 20
	goto l
r:
	S = 0
	s = g
	T = S
	U = j
	t = S
s:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1114111 < uint32(d) {
		V = 0
		goto t
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[68]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<8|d&127<<1)+uint32(_consts[69]))))
	V = aF
t:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(V<<4)+uint32(_consts[70]))))
	if int32(uint32(aG)>>7)&1 != 0 {
		goto u
	}
	if 1114111 < uint32(d) {
		W = 0
		goto v
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[68]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<8|d&127<<1)+uint32(_consts[69]))))
	W = aI
v:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[70]))))
	if int32(uint32(aJ)>>6)&1 == 0 {
		goto w
	}
u:
	if t == 0 {
		goto c
	}
	f = h
	goto a
n:
	switch w + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	e = ax
d:
	if 1114111 < uint32(e) {
		Q = 0
		goto z
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[68]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<8|e&127<<1)+uint32(_consts[69]))))
	Q = az
z:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<4)+uint32(_consts[70]))))
	if int32(uint32(aA)>>6)&1 == 0 {
		goto A
	}
	i = 1
	goto b
o:
	switch w + -1 {
	case 0:
		goto B
	case 1:
	default:
		goto r
	}
	G = 0
	p = g
	H = G
	I = j
	q = G
C:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 1114111 < uint32(c) {
		J = 0
		goto D
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[68]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<8|c&127<<1)+uint32(_consts[69]))))
	J = an
D:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[70]))))
	if int32(uint32(ao)>>7)&1 != 0 {
		goto E
	}
	if 1114111 < uint32(c) {
		K = 0
		goto F
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[68]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<8|c&127<<1)+uint32(_consts[69]))))
	K = aq
F:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[70]))))
	if int32(uint32(ar)>>6)&1 == 0 {
		goto G
	}
E:
	if q == 0 {
		goto e
	}
	f = h
	goto a
B:
	x = 0
	l = g
	y = x
	z = j
	n = x
H:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 1114111 < uint32(b) {
		A = 0
		goto I
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[68]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<8|b&127<<1)+uint32(_consts[69]))))
	A = ae
I:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[70]))))
	if int32(uint32(af)>>7)&1 != 0 {
		goto J
	}
	if 1114111 < uint32(b) {
		B = 0
		goto K
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[68]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|b&127<<1)+uint32(_consts[69]))))
	B = ah
K:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(B<<4)+uint32(_consts[70]))))
	if int32(uint32(ai)>>6)&1 == 0 {
		goto L
	}
J:
	if n == 0 {
		goto f
	}
	f = h
	goto a
g:
	F = z + -1
	if F != 0 {
		l = l + 1
		y = o
		z = F
		n = E
		goto H
	}
	i = o
	goto b
f:
	D = 1
	o = D
	E = D
	goto g
L:
	if 1114111 < uint32(b) {
		C = 0
		goto M
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[68]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<8|b&127<<1)+uint32(_consts[69]))))
	C = ak
M:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[70]))))
	if int32(uint32(al)>>3)&1 == 0 {
		o = y
		E = 0
		goto g
	}
	if n == 0 {
		f = h
		goto a
	}
	goto f
h:
	P = I + -1
	if P != 0 {
		p = p + 2
		H = r
		I = P
		q = O
		goto C
	}
	i = r
	goto b
e:
	N = 1
	r = N
	O = N
	goto h
G:
	if 1114111 < uint32(c) {
		L = 0
		goto N
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[68]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<8|c&127<<1)+uint32(_consts[69]))))
	L = at
N:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(L<<4)+uint32(_consts[70]))))
	if int32(uint32(au)>>3)&1 == 0 {
		r = H
		O = 0
		goto h
	}
	if q == 0 {
		f = h
		goto a
	}
	goto e
y:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	e = aw
	goto d
x:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = av
	goto d
A:
	if 1114111 < uint32(e) {
		R = 0
		goto O
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[68]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<8|e&127<<1)+uint32(_consts[69]))))
	R = aC
O:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[70]))))
	i = base.B2i32(int32(uint32(aD)>>7)&1 != 0)
	goto b
P:
	i = u
	goto b
i:
	aa = U + -1
	if aa != 0 {
		s = s + 4
		T = u
		U = aa
		t = Z
		goto s
	}
	goto P
c:
	Y = 1
	u = Y
	Z = Y
	goto i
w:
	if 1114111 < uint32(d) {
		X = 0
		goto Q
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[68]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<8|d&127<<1)+uint32(_consts[69]))))
	X = aL
Q:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(X<<4)+uint32(_consts[70]))))
	if int32(uint32(aM)>>3)&1 == 0 {
		u = T
		Z = 0
		goto i
	}
	if t == 0 {
		f = h
		goto a
	}
	goto c
p:
	ab = 19571608
	goto q
}
func Fn3590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	z = Fn3273(m, y)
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
		au = Fn4454(m, at, 16877573, as)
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
	Z = 16878878
S:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aB, Z)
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
	Z = 16862139
	goto S
R:
	return 1
}
func Fn3604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, b, h, ar, F, o, p, G, H, I, q, J, as, K, r, s int32
	var L, i, at, N, t, u, O, P, Q, v, R, au, S, w, x, T int32
	var y, U, k, l, av, aw, V, e, W, X, Y, Z, z, aa, ax, ab int32
	var ay, f, g, d, ac, ad, ae, af, A, ag, az, ah, aA, B, ai, aj int32
	var C, aB, aC, D, ak, al, E, am, an, j, n, ao, ap, aD, c int32
	aq = m.G0
	b = aq - 16
	m.G0 = b
	if l0 == 19619644 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if ar < 0 {
		goto b
	}
	if h == 19633548 {
		goto b
	}
	if h == 19600108 {
		goto b
	}
	F = 19600108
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
	if L == 19648964 {
		goto b
	}
	if L == 19642872 {
		goto b
	}
	c = 19620436
a:
	m.G0 = b + 16
	return c
b:
	if l1 == 19619644 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if at < 0 {
		goto c
	}
	if i == 19633548 {
		goto c
	}
	if i == 19600108 {
		goto c
	}
	N = 19600108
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
	if T == 19648964 {
		goto c
	}
	if T == 19642872 {
		goto c
	}
	c = 19620436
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	if l == U {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = aw + -1
	Fn2386(m, l)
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
	d = Fn2863(m, 19634640, g)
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
	Fn2323(m, f)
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
	V = Fn4588(m, 19608672)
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
	aB = Fn3605(m, b, l0)
	a = m.M
	if aB == C {
		goto B
	}
	aC = Fn3605(m, b, l1)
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
	Fn2323(m, D)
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
	Fn2323(m, E)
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
	Fn2323(m, n)
	a = m.M
	c = j
	goto a
C:
	aD = Fn3606(m, b)
	a = m.M
	c = aD
	goto a
}
func Fn3609(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, ad, b, x, j, k, ae, af, y, e, z, A, B, C, p, D int32
	var ag, E, ah, f, g, d, F, G, H, I, q, J, ai, K, aj, r int32
	var L, N, ak, al, O, s, P, am, an, Q, t, R, S, u, T, U int32
	var h, l, V, W, ao, v, X, Y, w, Z, aa, i, n, ab, ac, ap int32
	var c int32
	o = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	x = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if k == x {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = af + -1
	Fn2386(m, k)
	a = m.M
	e = k
h:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	p = e + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	D = e + -4
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | ag&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = o
	*(*int32)(unsafe.Add(a, uint32(e+8))) = o
	E = z + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	f = e
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		c = o
		goto a
	}
	g = 0
	d = Fn2863(m, 19634640, g)
	a = m.M
	if d == g {
		r = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	J = d + -4
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ai&3
	K = F + 3824
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	r = d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if r != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		c = g
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		c = g
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
l:
	f = x
	goto i
g:
	y = Fn4588(m, 19608672)
	a = m.M
	if y == 0 {
		goto l
	}
	e = y
	goto h
k:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al != 19637168 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if O < 1 {
		goto b
	}
	s = l0 + 16
	P = O
n:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	an = Fn3605(m, b, am)
	a = m.M
	if an == 0 {
		goto o
	}
	Q = P + -1
	if Q != 0 {
		s = s + 4
		P = Q
		goto n
	}
b:
	ap = Fn3606(m, b)
	a = m.M
	c = ap
	goto a
m:
	ao = Fn3605(m, b, l0)
	a = m.M
	if ao != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	if Y != 0 {
		goto c
	}
	Fn2323(m, v)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aa
	if aa != 0 {
		goto d
	}
	Fn2323(m, w)
	a = m.M
d:
	i = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == i {
		c = i
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		c = i
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		c = i
		goto a
	}
	Fn2323(m, n)
	a = m.M
	c = i
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto f
	}
	Fn2323(m, u)
	a = m.M
f:
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == h {
		c = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		c = h
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		c = h
		goto a
	}
	Fn2323(m, l)
	a = m.M
	c = h
	goto a
}
func Fn4013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if q == 19614240 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if P&536870912 != 0 {
		goto c
	}
	Q = Fn2866(m, q, 19614240)
	a = m.M
	if Q != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2698)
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
	d = Fn1564(m, b)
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
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	if D == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[73]))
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
	s = Fn4014(m, l, G, h, b+32, i, i, i)
	a = m.M
	if s == i {
		j = i
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+8)))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[74])))
	if H != 0 {
		goto m
	}
	aa = Fn4015(m, l, s, 0)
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
	K = *(*int32)(unsafe.Add(a, _consts[72]))
	if K == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[73]))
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
	R = *(*int32)(unsafe.Add(a, _consts[71]))
	t = Fn1934(m, l1, 19699392, R, n+12)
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
	if w == 19619052 {
		goto t
	}
	S = Fn2866(m, w, 19619052)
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
	Fn2323(m, e)
	a = m.M
	c = f
	goto a
g:
	o = Fn4081(m)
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
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = Fn2579(m, l2<<2+4)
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
	E = Fn899(m, l0&C, i, D|-2147483648, o)
	a = m.M
	F = i + -4
	if F == b {
		p = E
		goto b
	}
	Fn2582(m, F)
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
	Fn2323(m, l3)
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
	Fn2323(m, k)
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
	Fn2323(m, l0)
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
	P = Fn1228(m, O)
	a = m.M
	p = 0
	goto b
}
func Fn4452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2323(m, g)
	a = m.M
	goto a
j:
	if l2 != 0 {
		goto k
	}
	E = Fn4453(m, l1, 0)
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
	Fn2323(m, l1)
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
	G = Fn1183(m, b, l3)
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
	Fn2323(m, l3)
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
	Fn2323(m, b)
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
	h = Fn4453(m, l1, l2)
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
	Fn2323(m, l2)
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
	Fn2323(m, f)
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
	Fn2323(m, l3)
	a = m.M
	goto c
}
func Fn4495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, b, Q, h, R, j, s, w, S, T, U, V, W, X, t int32
	var Y, x, y, Z, aa, z, ab, A, f, k, B, C, ac, c, l, ad int32
	var ae, af, n, D, E, F, u, ag, d, o, ah, ai, aj, p, G, v int32
	var ak, e, q, al, am, an, r, g, H, I, ao, ap, i, J, K, aq int32
	var L, N int32
	O = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	if h == O {
		goto k
	}
	if h != 27 {
		goto l
	}
	R = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	s = j + 12
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if w&16 == R {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S & -17
	Fn4587(m, j)
	a = m.M
m:
	if w&8 == 0 {
		goto e
	}
	T = Fn4669(m, j)
	a = m.M
	if 0 <= T {
		goto e
	}
	t = -1
f:
	if t != 0 {
		goto a
	}
l:
	Y = Fn5862(m, h)
	a = m.M
	f = Y
n:
	if f == 0 {
		goto a
	}
	if l1 == 0 {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	B = 17017959
	C = b + 32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	l = Fn5126(m, B, k)
	a = m.M
	if l < k {
		n = k
		goto b
	}
	if l != 0 {
		goto q
	}
	n = 19619644
b:
	m.G0 = c + 16
	g = n
g:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	if g == 0 {
		goto a
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn900(m, ap, l0, g, ao)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	if i == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn4458(m, Q, aq, i)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto a
	}
	Fn2323(m, i)
	a = m.M
a:
	m.G0 = b + 64
	return 0
k:
	x = 16839811
	y = Fn9540(m, x)
	a = m.M
	if -1 < y {
		goto r
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aa, 16876201)
	a = m.M
	A = Z
s:
	f = A
	goto n
e:
	U = *(*int32)(unsafe.Add(a, uint32(j+8)))
	V = Fn5362(m)
	a = m.M
	if V == 0 {
		goto j
	}
	W = Fn5336(m)
	a = m.M
	if U != W {
		goto j
	}
	X = Fn7546(m, j)
	a = m.M
	if !(0 <= X) {
		t = -1
		goto f
	}
j:
	t = 0
	goto f
r:
	z = 0
	ab = Fn3308(m, x, y, 1, z, z)
	a = m.M
	A = ab
	goto s
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	G = 17017967
	v = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	q = Fn5126(m, G, v)
	a = m.M
	if q < v {
		r = v
		goto c
	}
	if q != 0 {
		goto t
	}
	r = 19619644
c:
	m.G0 = e + 16
	g = r
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	D = 17017972
	E = 16
	F = b + E
	u = 0
	ag = m.G0
	d = ag - E
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	o = Fn5126(m, D, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto u
	}
	p = 19619644
d:
	m.G0 = d + 16
	g = p
	goto g
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	if l == 1 {
		ae = Fn5127(m, c+8, c+4)
		a = m.M
		n = ae
		goto b
	}
	af = Fn5128(m, c+8, c+4, 0, l)
	a = m.M
	n = af
	goto b
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	if o == 1 {
		ai = Fn5127(m, d+8, d+4)
		a = m.M
		p = ai
		goto d
	}
	aj = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = aj
	goto d
t:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	if q == 1 {
		am = Fn5127(m, e+8, e+4)
		a = m.M
		r = am
		goto c
	}
	an = Fn5128(m, e+8, e+4, 0, q)
	a = m.M
	r = an
	goto c
}
func Fn4508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aH = Fn9540(m, l0)
	a = m.M
	x = Fn9531(m, l0, 46, aH+1)
	a = m.M
	if x != 0 {
		goto m
	}
	K = 0
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	L = 16806892
	N = Fn9540(m, L)
	a = m.M
	if -1 < N {
		goto n
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aK, 16876201)
	a = m.M
	j = aJ
o:
	if j == 0 {
		g = K
		goto a
	}
	Fn4458(m, aG, aI, j)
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
	Fn2323(m, aD)
	a = m.M
	g = aC
	goto a
m:
	aM = *(*int32)(unsafe.Add(a, _consts[75]))
	if l2 != 0 {
		k = l2
		n = aE
		goto g
	}
	aN = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	if r == aN {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31]))) = aP + -1
	Fn2386(m, r)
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
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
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
	aL = Fn3308(m, L, N, 1, O, O)
	a = m.M
	j = aL
	goto o
g:
	Z = 0
	A = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if A == 19614240 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if aS&536870912 != 0 {
		goto c
	}
	aT = Fn2866(m, A, 19614240)
	a = m.M
	if aT != 0 {
		goto c
	}
	Fn4503(m, 16937485, 5251)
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
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aW, 16884045)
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
	Fn2323(m, n)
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
	R = Fn4588(m, 19611248)
	a = m.M
	if R != 0 {
		f = R
		goto q
	}
	Fn1928(m, 19614452)
	a = m.M
	s = 0
	goto r
c:
	aU = Fn1989(m, k, 19702064)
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
	J = Fn910(m, bg, 19638356, 16963283, d)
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
	Fn2323(m, l)
	a = m.M
	b = J
	c = o
	goto b
u:
	a0 = 19702064
	D = *(*int32)(unsafe.Add(a, uint32(k+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if a1&32 != 0 {
		goto y
	}
	if D == 19614240 {
		goto z
	}
	a2 = Fn2866(m, D, 19614240)
	a = m.M
	if a2 == 0 {
		goto A
	}
z:
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a3, 16789825)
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
		aX = Fn3308(m, l0, C, 1, ab, ab)
		a = m.M
		e = aX
		goto d
	}
	if C == 0 {
		e = 19697544
		goto d
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aZ, 16884097)
	a = m.M
	e = aY
	goto d
y:
	ac = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = ac + 1
B:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
C:
	a4 = Fn1946(m, k, a0, e)
	a = m.M
	E = a4
	goto j
A:
	Fn4503(m, 16937485, 2799)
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
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77])))
	if u == a8 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78]))) = ba + -1
	Fn2386(m, u)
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
	ai = Fn4590(m, 19637168, ag)
	a = m.M
	if ai != 0 {
		i = ai
		goto E
	}
	goto l
	goto l
}
func Fn4596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, k, H, l, n, g, c, o, I, p, q, r, s, h, d int32
	var t, J, u, v, w, x, i, e, y, K, z, A, B, C, j, f int32
	var D, L, E, F int32
	G = 0
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	k = b + 3732
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	l = b + 3740
	n = l
f:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if l == g {
		goto g
	}
	c = g + 8
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
h:
	I = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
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
	if I != 0 {
		n = g
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b+3732))) = H
	return
g:
	r = b + 3756
	s = r
i:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if r == h {
		goto j
	}
	d = h + 8
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
k:
	J = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	if J != 0 {
		s = h
		goto i
	}
	goto a
j:
	w = b + 3772
	x = w
l:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == i {
		goto m
	}
	e = i + 8
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
n:
	K = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	if K != 0 {
		x = i
		goto l
	}
	goto a
m:
	B = b + 3788
	C = B
o:
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if B == j {
		goto a
	}
	f = j + 8
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
p:
	L = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	if L != 0 {
		C = j
		goto o
	}
	goto a
	goto a
}
func Fn4743(m *base.Module, l0 int32) {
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[79])))
	if ay != 0 {
		goto a
	}
	az = 0
	J = *(*int32)(unsafe.Add(a, uint32(h+4)))
	q = *(*int32)(unsafe.Add(a, _consts[80]))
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
	U = 16978280
	A = 0
	V = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if V&64 == A {
		B = A
		goto g
	}
	aE = Fn9540(m, U)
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
	aG = Fn9530(m, X, U, W)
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
	af = 16924596
	D = 0
	ag = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if ag&64 == D {
		E = D
		goto i
	}
	aK = Fn9540(m, af)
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
	aM = Fn9530(m, ai, af, ah)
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
	Fn2323(m, b)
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
	ap = 19619644
	aq = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < aq {
		f = ap
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = aq + 1
	f = ap
l:
	aN = Fn1183(m, h, f)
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
	Fn2323(m, f)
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
	Fn2323(m, p)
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
	u = base.B2i32(q == 19638760)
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
	Z = 16979019
	C = 0
	aa = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aa&64 == C {
		l = C
		goto m
	}
	aH = Fn9540(m, Z)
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
	aJ = Fn9530(m, ac, Z, ab)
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
	Fn2323(m, o)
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
func Fn4760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aQ, B, H, I, aR, aS, J, K, aT, k, aU, l, aV, L, N, O int32
	var h, e, aW, P, C, Q, R, n, S, T, o, i, aX, U, D, aY int32
	var aZ, V, W, a0, X, Y, a1, a2, Z, p, aa, ab, E, j, a3, a4 int32
	var a5, F, ac, a6, ad, ae, af, f, ag, ah, q, ai, aj, a7, r, ak int32
	var al, a8, a9, s, ba, am, bb, b, bc, t, bd, be, bf, bg, c, bh int32
	var an, bi, u, bj, bk, G, ao, bl, ap, aq, ar, g, as, at, v, au int32
	var av, bm, w, aw, ax, bn, bo, x, bp, ay, az, bq, aA, br, aB, aC int32
	var bs, bt, aD, bu, aE, bv, aF, bw, aG, y, aH, aI, bx, by, bz, d int32
	var bA, aJ, bB, z, bC, bD, A, bE, aK, aL, aM, bF, aN, bG, aO, aP int32
	_, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aU, aV, aW, a5, a9, ba, bk, bo, bp
	aQ = 1924
	B = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if B != 0 {
		goto s
	}
	H = 1
t:
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(H)
	I = 0
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	if B != I {
		aS = Fn5057(m, 19667092, -1, 1)
		a = m.M
	}
	J = 0
	K = Fn4761(m, l1, l0, J)
	a = m.M
	if K == J {
		k = I
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(K+12)))
	k = aT
u:
	aU = 1924
	l = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	aV = base.B2i32(l == 1)
	if l == 1 {
		goto v
	}
	L = l
w:
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(L)
	if l == 1 {
		goto l
	}
	N = 19667092
	O = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if O&1 == 0 {
		goto m
	}
	h = O
x:
	if h&2 == 0 {
		goto y
	}
	Fn5157(m, N, 1905, N)
	a = m.M
l:
	if k == 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(C+8))) = Q
	R = C + 16
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	if n == Q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto b
	}
	Fn2323(m, n)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if o < 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(aR+3852)))
	if i == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aX <= o {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = U + 1
A:
	D = 19619644
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&2 != 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, _consts[65])) = W
	if W != 0 {
		goto n
	}
	Fn2323(m, D)
	a = m.M
n:
	Fn4503(m, 16937432, 480)
	a = m.M
	E = -1
o:
	if E < 0 {
		goto d
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto C
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = B
	goto t
v:
	L = 0
	goto w
m:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto m
y:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	aW = base.B2i32(e == h&255)
	if e == h&255 {
		goto E
	}
	P = e
F:
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(P)
	if e == h&255 {
		goto l
	}
	if e&1 != 0 {
		h = e
		goto x
	}
	goto D
E:
	P = 0
	goto F
p:
	return aP
d:
	aP = -1
	goto p
z:
	aM = 0
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = *(*int32)(unsafe.Add(a, uint32(bF+88)))
	if aN == aM {
		aO = aM
		goto G
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aO = bG
G:
	if aO != 0 {
		goto d
	}
	return 0
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if uint32(o) < uint32(a0) {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, _consts[65])) = Y
	if Y != 0 {
		goto q
	}
	Fn2323(m, D)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, a1, 16906114)
	a = m.M
	E = -1
	goto o
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Z = a2 + o<<2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	if p == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	E = 0
	goto o
I:
	bb = *(*int32)(unsafe.Add(a, _consts[82]))
	b = Fn5298(m, bb, 5)
	a = m.M
	if b == 0 {
		goto r
	}
	bc = Fn5698(m)
	a = m.M
	t = b + 16
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bd | 2
	*(*int32)(unsafe.Add(a, uint32(b+108))) = bc
	be = *(*int32)(unsafe.Add(a, _consts[83]))
	if be != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bf | 8
r:
	if b == 0 {
		goto d
	}
	bg = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == bg {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if bh == 0 {
		goto K
	}
	Fn4341(m, c)
	a = m.M
K:
	an = c + 16
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bi & -17
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = u
	*(*int32)(unsafe.Add(a, _consts[9])) = u
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	bj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4654(m, bj, c, u)
	a = m.M
J:
	if b == 0 {
		goto L
	}
	Fn5299(m, b)
	a = m.M
L:
	bk = 1924
	G = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if G != 0 {
		goto M
	}
	ao = 1
N:
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(ao)
	if G == 0 {
		goto O
	}
	Fn5082(m, 19667092)
	a = m.M
O:
	bl = *(*int32)(unsafe.Add(a, _consts[84]))
	if bl == 0 {
		goto f
	}
	ap = 0
	aq = Fn4761(m, l1, l0, ap)
	a = m.M
	if aq == ap {
		goto f
	}
	ar = aq + 12
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	if g == 0 {
		goto f
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if at == as {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(at)))
	if v == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto g
	}
	Fn2323(m, v)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
P:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	if w == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto h
	}
	Fn2323(m, w)
	a = m.M
h:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bn+16))) = 0
	Fn2578(m, g)
	a = m.M
f:
	bo = 1924
	x = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	bp = base.B2i32(x == 1)
	if x == 1 {
		goto Q
	}
	ay = x
R:
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(ay)
	if x == 1 {
		goto S
	}
	Fn5083(m, 19667092)
	a = m.M
S:
	if b == j {
		aP = 0
		goto p
	}
	az = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if aA == az {
		aB = az
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = br
T:
	if aB == 0 {
		goto a
	}
	aC = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, uint32(bt+88)))
	if aD == aC {
		aE = aC
		goto U
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = bu
U:
	bv = Fn4470(m, aE, bs)
	a = m.M
	if bv == 0 {
		goto V
	}
	aF = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = bw + 88
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	if y == aF {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto a
	}
	Fn2323(m, y)
	a = m.M
a:
	Fn5277(m, b)
	a = m.M
	bz = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == bz {
		goto W
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if bA == 0 {
		goto X
	}
	Fn4341(m, d)
	a = m.M
X:
	aJ = d + 16
	bB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bB & -17
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = z
	*(*int32)(unsafe.Add(a, _consts[9])) = z
	*(*int32)(unsafe.Add(a, _consts[1])) = z
	bC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4654(m, bC, d, z)
	a = m.M
W:
	if j == 0 {
		goto Y
	}
	Fn5299(m, j)
	a = m.M
Y:
	bD = m.G0
	A = bD - 16
	m.G0 = A
	if b == 0 {
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == bE {
		goto aa
	}
	aK = 0
	Fn5280(m, b, aK, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b != aL+114856 {
		goto ab
	}
	base.MemoryCopy(m, b, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(aL+3700))) = b
ac:
	m.G0 = A + 16
	return 0
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a4 = *(*int32)(unsafe.Add(a, _consts[82]))
	if a3 != a4 {
		goto I
	}
	a5 = 1924
	F = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if F != 0 {
		goto ad
	}
	ac = 1
ae:
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(ac)
	if F == 0 {
		goto af
	}
	Fn5082(m, 19667092)
	a = m.M
af:
	a6 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a6 == 0 {
		goto i
	}
	ad = 0
	ae = Fn4761(m, l1, l0, ad)
	a = m.M
	if ae == ad {
		goto i
	}
	af = ae + 12
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	if f == 0 {
		goto i
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ah == ag {
		goto ag
	}
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	if q == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto j
	}
	Fn2323(m, q)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	if r == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto k
	}
	Fn2323(m, r)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(a8+16))) = 0
	Fn2578(m, f)
	a = m.M
i:
	a9 = 1924
	s = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	ba = base.B2i32(s == 1)
	if s == 1 {
		goto ah
	}
	am = s
ai:
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(am)
	if s == 1 {
		goto aj
	}
	Fn5083(m, 19667092)
	a = m.M
aj:
	return 0
ad:
	ac = F
	goto ae
ah:
	am = 0
	goto ai
M:
	ao = G
	goto N
Q:
	ay = 0
	goto R
V:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, by, bx)
	a = m.M
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(A))) = b
	Fn5249(m, 16890179, 16788511, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn5245(m, 16890179, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2578(m, b)
	a = m.M
	goto ac
}
func Fn4794(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, at, E, e, v, F, au, g, av, G, aw, ax, ay, az, aA, b int32
	var H, aB, aC, h, aD, aE, I, aF, aG, aH, aI, aJ, c, J, K, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, n, w, aV, f, x, aW int32
	var aX, aY, L, N, i, aZ, O, P, a0, Q, a1, R, S, a2, T, U int32
	var V, a3, l, W, X, Y, o, p, y, a4, a5, z, a6, a7, a8, Z int32
	var aa, a9, A, q, ba, bb, bc, bd, be, bf, bg, r, B, bh, ab, ac int32
	var bi, bj, bk, ad, ae, af, s, ag, ah, ai, aj, t, C, bl, bm, bn int32
	var ak, al, bo, D, u, am, an, d, ao, ap, aq, ar, as, j int32
	_, _, _ = az, aI, a2
	k = 0
	at = m.G0
	E = 16
	e = at - E
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	F = 16905413
	au = m.G0
	g = au - E
	m.G0 = g
	av = *(*int32)(unsafe.Add(a, uint32(v+8)))
	G = *(*int32)(unsafe.Add(a, uint32(av+3840)))
	if G != 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4467(m, aw, 16899179)
	a = m.M
	b = k
q:
	m.G0 = g + 16
	if b == 0 {
		j = k
		goto c
	}
	H = 16813124
	aB = 0
	aC = m.G0
	h = aC - 16
	m.G0 = h
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	I = *(*int32)(unsafe.Add(a, uint32(aE+3840)))
	if I != 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4467(m, aF, 16899179)
	a = m.M
	c = aB
s:
	m.G0 = h + 16
	if c != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		j = k
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		as = k
		goto h
	}
	j = k
c:
	m.G0 = e + 16
	return j
p:
	ax = Fn2030(m, G, F, g+12)
	a = m.M
	if ax != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	ay = *(*int32)(unsafe.Add(a, _consts[85]))
	az = Fn4454(m, ay, 16832533, g)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = aA
	goto q
h:
	Fn2323(m, b)
	a = m.M
	j = as
	goto c
t:
	aK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+87))))
	if aL&2 != 0 {
		goto v
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4467(m, aN, 16785075)
	a = m.M
	d = aM
a:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		j = d
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		j = d
		goto c
	}
	as = d
	goto h
r:
	aG = Fn2030(m, I, H, h+12)
	a = m.M
	if aG != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	aH = *(*int32)(unsafe.Add(a, _consts[85]))
	aI = Fn4454(m, aH, 16832533, h)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = aJ
	goto s
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&32 == 0 {
		aQ = 0
		aR = *(*int32)(unsafe.Add(a, _consts[85]))
		Fn4467(m, aR, 16795560)
		a = m.M
		d = aQ
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&2 != 0 {
		goto x
	}
	Fn4503(m, 16937432, 333)
	a = m.M
	n = -1
y:
	if n < 0 {
		goto b
	}
	w = e + 12
	aV = m.G0
	f = aV - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if x == 19614240 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if aW&536870912 != 0 {
		goto d
	}
	aX = Fn2866(m, x, 19614240)
	a = m.M
	if aX != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	y = -1
j:
	m.G0 = f + 16
	if y == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = a4
	goto a
b:
	d = 0
	goto a
x:
	aU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = aU
	goto y
z:
	a5 = 19619644
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if a6&32 != 0 {
		goto A
	}
	if z == 19614240 {
		goto B
	}
	a7 = Fn2866(m, z, 19614240)
	a = m.M
	if a7 == 0 {
		goto C
	}
B:
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a8, 16789825)
	a = m.M
	A = -1
k:
	if A != 0 {
		goto b
	}
	if n == 0 {
		goto D
	}
	q = 0
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if bb&2 != 0 {
		goto F
	}
	Fn4503(m, 16937432, 415)
	a = m.M
	r = 0
l:
	if r == 0 {
		goto b
	}
	B = Fn903(m, r, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	if B != 0 {
		t = B
		goto m
	}
	bh = 0
	ab = *(*int32)(unsafe.Add(a, _consts[80]))
	ac = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if ac != 0 {
		goto G
	}
	bi = Fn4470(m, 0, ab)
	a = m.M
	ad = bi
H:
	if ad == 0 {
		d = bh
		goto a
	}
	ae = 0
	af = v + 88
	s = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	if s == ae {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto e
	}
	Fn2323(m, s)
	a = m.M
e:
	ai = q + 1
	if n != ai {
		q = ai
		goto E
	}
D:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aj != 0 {
		t = aj
		goto m
	}
	d = 19619644
	goto a
d:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aY != 19646544 {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != -1 {
		V = L
		goto n
	}
I:
	N = Fn2347(m, l0)
	a = m.M
	if N != -1 {
		V = N
		goto n
	}
	i = Fn4477(m)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	if aZ == O {
		goto J
	}
	Fn4456(m, i)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	y = -1
	goto j
n:
	a3 = Fn1934(m, b, l0, V, f+12)
	a = m.M
	if a3 != -3 {
		goto K
	}
	o = 0
	p = -1
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	y = p
	goto j
J:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if P != 19614240 {
		goto L
	}
	R = 17017318
	S = O
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	a2 = Fn4454(m, S, R, f)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
	goto f
L:
	a0 = Fn2866(m, P, 19614240)
	a = m.M
	if a0 != 0 {
		goto N
	}
	Q = 17017359
O:
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	R = Q
	S = a1
	goto M
N:
	Q = 17017318
	goto O
K:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		W = 0
		o = W
		p = W
		goto g
	}
	X = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		o = l
		p = X
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	o = l
	p = X
	goto g
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = aa + 1
Q:
	a9 = Fn1946(m, b, l0, a5)
	a = m.M
	A = a9
	goto k
C:
	Fn4503(m, 16937485, 2799)
	a = m.M
	A = -1
	goto k
m:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if bl&32 != 0 {
		goto R
	}
	if C == 19614240 {
		goto S
	}
	bm = Fn2866(m, C, 19614240)
	a = m.M
	if bm == 0 {
		goto T
	}
S:
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bn, 16789825)
	a = m.M
	D = -1
o:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < D {
		d = u
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto b
	}
	Fn2323(m, u)
	a = m.M
	goto b
F:
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(uint32(q) < uint32(bc)) {
		bd = 0
		be = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4462(m, be, 19697728)
		a = m.M
		r = bd
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+q<<2)))
	r = bg
	goto l
G:
	bj = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	bk = Fn4470(m, bj, ab)
	a = m.M
	ad = bk
	goto H
R:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
V:
	bo = Fn1946(m, b, l0, t)
	a = m.M
	D = bo
	goto o
T:
	Fn4503(m, 16937485, 2799)
	a = m.M
	D = -1
	goto o
}
func Fn4886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	be = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4467(m, be, 16899179)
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
	bR = Fn1784(m, bQ)
	a = m.M
	r = bR
	goto b
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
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
	R = 16911062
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
	an = 16911056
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
	bn = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4467(m, bn, 16899179)
	a = m.M
	i = bj
E:
	m.G0 = h + 16
	if i != 0 {
		goto F
	}
	return 0
u:
	bf = Fn2030(m, ak, O, g+12)
	a = m.M
	if bf != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	bg = *(*int32)(unsafe.Add(a, _consts[85]))
	bh = Fn4454(m, bg, 16832533, g)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = bi
	goto v
C:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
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
	V = 16805515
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
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[88])))
	bu = Fn1784(m, bt)
	a = m.M
	return bu
F:
	ap = Fn2345(m, i)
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
	Fn2323(m, i)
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
	at = 19571624
J:
	return at
D:
	bo = Fn2030(m, ao, an, h+12)
	a = m.M
	if bo != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	bp = *(*int32)(unsafe.Add(a, _consts[85]))
	bq = Fn4454(m, bp, 16832533, h)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = br
	goto E
I:
	at = 19571608
	goto J
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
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
	ab = 16810249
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
	k = Fn1927(m)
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
	bD = Fn3305(m, aA, -1)
	a = m.M
	return bD
w:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1024 < uint32(l) {
		goto P
	}
	o = l<<4 + 19674560
c:
	return o
x:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx != 0 {
		goto Q
	}
	av = 19571624
R:
	return av
Q:
	av = 19571608
	goto R
P:
	if 1073741823 < uint32(l) {
		goto S
	}
	by = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	if C == by {
		goto T
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10]))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11]))) = bA + -1
	Fn2386(m, C)
	a = m.M
	D = C
U:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = l
	ax = 8
	*(*int32)(unsafe.Add(a, uint32(D+ax))) = ax
	o = D
	goto c
S:
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto V
	}
	bC = Fn4493(m)
	a = m.M
	o = 0
	goto c
T:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		bB = Fn4493(m)
		a = m.M
		o = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = aw + 1
W:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	D = n
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ay {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ay + 1
X:
	Fn2386(m, j)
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
	aB = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < aB {
		r = 19619644
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = aB + 1
	return 19619644
M:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto Z
	}
	b = 19731580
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
	ae = Fn9552(m, I, 61)
	a = m.M
	if ae != 0 {
		goto ad
	}
	af = Fn3305(m, I, -1)
	a = m.M
	if af == 0 {
		goto a
	}
	aG = 19571608
	aH = *(*int32)(unsafe.Add(a, _consts[90]))
	if 1073741823 < aH {
		d = aG
		e = af
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = aH + 1
	d = aG
	e = af
k:
	bF = Fn1964(m, k, e, d)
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
	Fn2323(m, e)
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
	Fn2323(m, d)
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
	Fn2323(m, k)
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
	Fn2323(m, J)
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
	Fn2323(m, p)
	a = m.M
	goto a
ad:
	ag = Fn3305(m, I, (ae-I)>>2)
	a = m.M
	if ag == 0 {
		goto a
	}
	aI = Fn3305(m, ae+4, -1)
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
		Fn4503(m, 16937735, 40)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	if L == bG {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10]))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11]))) = bJ + -1
	Fn2386(m, L)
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
	aV = Fn4493(m)
	a = m.M
	if aV != 0 {
		q = aV
		goto ah
	}
	goto r
q:
	aU = Fn4590(m, 19637168, f)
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
	a5 = Fn3305(m, bO, -1)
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
	Fn2323(m, b)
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
func Fn4999(m *base.Module, l0 int32) int32 {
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[91]))))
	x = aj
	d = w
d:
	L = x & 255
	av = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[92]))))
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[93]))))
	if K != 0 {
		x = K
		d = w
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[91]))))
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[91]))))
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
	u = Fn1784(m, ab)
	a = m.M
	if u == n {
		q = n
		goto a
	}
	p = Fn1784(m, ab+4)
	a = m.M
	if p == 0 {
		goto e
	}
	ac = Fn1784(m, b<<(uint(aa)%32))
	a = m.M
	if ac == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	aB = Fn2804(m, o+4, 3)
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
	t = Fn1784(m, c<<(uint(D)%32))
	a = m.M
	if t == i {
		l = i
		goto b
	}
	k = Fn1784(m, U<<(uint(D)%32))
	a = m.M
	if k == 0 {
		goto f
	}
	V = Fn1784(m, (r<<8|d&255+b)<<(uint(D)%32))
	a = m.M
	if V == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	az = Fn2804(m, j+4, 3)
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
	s = Fn1784(m, c<<(uint(C)%32))
	a = m.M
	if s == e {
		h = e
		goto c
	}
	g = Fn1784(m, b<<(uint(C)%32))
	a = m.M
	if g == 0 {
		goto g
	}
	P = Fn1784(m, (r<<8|d&255+b)<<(uint(C)%32)+4)
	a = m.M
	if P == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	ax = Fn2804(m, f+4, 3)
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
	Fn2323(m, s)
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
	Fn2323(m, g)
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
	Fn2323(m, t)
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
	Fn2323(m, k)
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
	Fn2323(m, u)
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
	Fn2323(m, p)
	a = m.M
	q = n
	goto a
}
func Fn5094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, b, n, aj, ak, al, B, u, v, am, an, ao, w, ap, aq, o int32
	var ar, as, at, p, C, au, D, E, F, G, f, av, aw, ax, c, x int32
	var H, I, J, K, y, L, ay, N, O, az, aA, aB, P, Q, q, R int32
	var S, T, aC, aD, k, r, U, aE, aF, aG, g, aH, aI, aJ, aK, aL int32
	var aM, aN, s, V, W, d, X, aO, t, i, Y, aP, z, Z, aa, aQ int32
	var aR, aS, aT, ab, aU, aV, aW, l, ac, ad, j, ae, af, h, A, aX int32
	var ag, aY, ah, aZ, a0, a1, a2, a3, a4, e int32
	var a5, a6, a7, a8, a9 int64
	_, _, _, _, _ = an, aq, aM, aW, a1
	ai = m.G0
	b = ai - 64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if n == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if l0 <= aj-n {
		goto k
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, al, 16786215)
	a = m.M
	e = ak
a:
	m.G0 = b + 64
	return e
j:
	B = l1 + 20
	u = *(*int32)(unsafe.Add(a, uint32(B)))
	if u != 0 {
		goto l
	}
	v = Fn2579(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	if v != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn1228(m, am)
	a = m.M
	e = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = n + l0
	e = n
	goto a
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ar != 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = Fn9494(m, o, 1, l0, as)
	a = m.M
	h = at
c:
	if h == l0 {
		goto o
	}
	A = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if ag == A {
		ah = A
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aY
p:
	if ah != 0 {
		e = A
		goto a
	}
	if h <= l0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = Fn4454(m, a0, 16928655, b)
	a = m.M
	e = aZ
	goto a
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if l0 <= ao {
		o = u
		goto e
	}
	w = Fn2581(m, u, l0)
	a = m.M
	if w != 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = Fn1228(m, ap)
	a = m.M
	e = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = l0
	o = v
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = l0
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = w
	o = w
	goto e
n:
	p = 0
	C = b + 20
	if C != 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, au, 16890042)
	a = m.M
	G = -1
t:
	if G == -1 {
		e = p
		goto a
	}
	f = b + 20
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av != 0 {
		goto u
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ax, 16965505)
	a = m.M
	q = aw
g:
	if q == 0 {
		e = p
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	S = 16
	T = b + S
	aC = 0
	aD = m.G0
	k = aD - S
	m.G0 = k
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if R == aC {
		goto v
	}
	g = Fn2349(m, R, 19719636)
	a = m.M
	if g != 0 {
		goto w
	}
	d = 0
b:
	m.G0 = k + 16
	if d != 0 {
		goto x
	}
	h = -1
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(b+36))) = p
	D = b + 28
	*(*int32)(unsafe.Add(a, uint32(D))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = p
	E = 1
	*(*int32)(unsafe.Add(a, uint32(b+32))) = E
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = E
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = F
	*(*int32)(unsafe.Add(a, uint32(b+52))) = F
	*(*int32)(unsafe.Add(a, uint32(b+48))) = -1 & D
	G = 0
	goto t
u:
	c = Fn4588(m, 19616524)
	a = m.M
	if c == 0 {
		q = 0
		goto g
	}
	x = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	y = c + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = y
	L = c + -4
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | ay&3
	N = c + 20
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	O = H + 3824
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = y
	a5 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = a9
	aA = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(c+56))) = aA
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	aB = Fn2162(m, c, x)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	q = aB
	goto g
x:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = m.G0
	t = aO - 16
	m.G0 = t
	i = Fn509(m, d)
	a = m.M
	if i != 0 {
		goto y
	}
	j = -1
f:
	m.G0 = t + 16
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		h = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		h = j
		goto c
	}
	Fn2323(m, d)
	a = m.M
	h = j
	goto c
v:
	U = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if U == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if aE != 0 {
		d = 0
		goto b
	}
z:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, r, aG, 16896653)
	a = m.M
	d = aF
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	aH = Fn2373(m, g)
	a = m.M
	if aH != 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = Fn4459(m, r, aL, 16904163, k)
	a = m.M
	s = aK
B:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		d = s
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		d = s
		goto b
	}
	Fn2323(m, g)
	a = m.M
	d = s
	goto b
A:
	aN = Fn910(m, r, g, 16964680, T)
	a = m.M
	s = aN
	goto B
y:
	Y = Fn1792(m, i)
	a = m.M
	if Y != -1 {
		l = Y
		goto i
	}
	aP = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if Z == aP {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aa == 0 {
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	aS = Fn4470(m, aa, aR)
	a = m.M
	if aS == aQ {
		goto d
	}
	Fn4460(m, z)
	a = m.M
	if X != 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT&3 == 2 {
		goto D
	}
	ab = 2147483647
E:
	l = ab
i:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = l
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = l
		goto f
	}
	Fn2323(m, i)
	a = m.M
	j = l
	goto f
d:
	l = -1
	goto i
C:
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	aW = Fn4459(m, z, X, 16846570, t)
	a = m.M
	goto d
D:
	ab = -2147483648
	goto E
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e = a4
	goto a
q:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, a3, 16926666)
	a = m.M
	e = a2
	goto a
}
func Fn5375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, o, b, D, p, aC, d, aD, aE, aF, aG, aH, aI, aJ, aK, E int32
	var aL, q, F, G, H, aM, aN, I, aO, e, J, aP, K, f, L, N int32
	var aQ, r, O, aR, s, aS, aT, aU, t, P, aV, Q, g, R, S, T int32
	var h, U, V, W, u, aW, X, i, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var Y, a5, v, Z, aa, ab, a6, a7, ac, a8, j, ad, a9, ae, k, af int32
	var ag, ba, w, ah, bb, x, bc, bd, be, y, ai, bf, aj, l, ak, al int32
	var am, n, an, ao, ap, aq, ar, z, bg, as, bh, at, A, bi, bj, au int32
	var bk, av, bl, aw, ax, ay, bm, bn, B, bo, bp, az, bq, aA, br, bs int32
	var C, c int32
	_, _ = aH, a1
	aB = m.G0
	o = 16
	b = aB - o
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 64424509440
	D = 19719300
	p = b + 4
	aC = m.G0
	d = aC - o
	m.G0 = d
	aD = *(*int32)(unsafe.Add(a, _consts[95]))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if aE&o != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = Fn4454(m, aG, 17030080, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	q = -1
i:
	m.G0 = d + 16
	if q < 0 {
		c = 0
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 0 {
		h = F
		goto p
	}
	G = 17031740
	H = Fn9540(m, G)
	a = m.M
	if -1 < H {
		goto q
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aN, 16876201)
	a = m.M
	e = aM
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e != 0 {
		r = e
		goto s
	}
	J = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aP + 88
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if f == J {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = aQ
s:
	O = 19719300
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(aR+3840)))
	if s != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4467(m, aS, 16899179)
	a = m.M
	t = -1
j:
	if -1 < t {
		goto b
	}
	P = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aV + 88
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if g == P {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T == 0 {
		goto e
	}
	h = T
p:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	W = 19719324
	u = b + 4
	aW = m.G0
	X = 16
	i = aW - X
	m.G0 = i
	aX = *(*int32)(unsafe.Add(a, _consts[96]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&X != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = Fn4454(m, a0, 17030080, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	v = -1
k:
	m.G0 = i + 16
	if v < 0 {
		c = 0
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z != 0 {
		n = Z
		goto v
	}
	aa = 17032390
	ab = Fn9540(m, aa)
	a = m.M
	if -1 < ab {
		goto w
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a7, 16876201)
	a = m.M
	j = a6
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j != 0 {
		w = j
		goto y
	}
	ad = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = a9 + 88
	k = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if k == ad {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = ba
y:
	ah = 19719324
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(bb+3840)))
	if x != 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4467(m, bc, 16899179)
	a = m.M
	y = -1
l:
	if -1 < y {
		goto c
	}
	ai = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = bf + 88
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	if l == ai {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if am == 0 {
		goto g
	}
	n = am
v:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	if l2 != 0 {
		goto A
	}
	ap = b + 8
B:
	aq = 0
C:
	ar = Fn5377(m, l0, l1, ap)
	a = m.M
	if ar != -1 {
		C = 0
		goto h
	}
	z = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*int32)(unsafe.Add(a, uint32(bg+88)))
	if as == z {
		at = z
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bh
D:
	if at == 0 {
		C = z
		goto h
	}
	A = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if au == A {
		av = A
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = bk
E:
	bl = Fn4470(m, av, bi)
	a = m.M
	if bl == 0 {
		ax = A
		goto m
	}
	aw = aq + 1
	if aw <= 16 {
		ax = aw
		goto m
	}
	c = 0
a:
	m.G0 = b + 16
	return c
o:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	E = *(*int32)(unsafe.Add(a, uint32(aK+3840)))
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = aI
		goto i
	}
	aL = Fn1954(m, E, D, p)
	a = m.M
	q = aL
	goto i
q:
	I = 0
	aO = Fn3308(m, G, H, 1, I, I)
	a = m.M
	e = aO
	goto r
F:
	t = aU
	goto j
t:
	if r == 0 {
		aT = Fn1979(m, s, O, 0)
		a = m.M
		t = aT >> 31
		goto j
	}
	aU = Fn1964(m, s, O, r)
	a = m.M
	goto F
u:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(a4+3840)))
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = a2
		goto k
	}
	a5 = Fn1954(m, Y, W, u)
	a = m.M
	v = a5
	goto k
w:
	ac = 0
	a8 = Fn3308(m, aa, ab, 1, ac, ac)
	a = m.M
	j = a8
	goto x
G:
	y = be
	goto l
z:
	if w == 0 {
		bd = Fn1979(m, x, ah, 0)
		a = m.M
		y = bd >> 31
		goto l
	}
	be = Fn1964(m, x, ah, w)
	a = m.M
	goto G
A:
	ap = l2
	goto B
H:
	c = 19619644
	goto a
h:
	if ar != 11 {
		aq = C
		goto C
	}
	goto H
m:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if ay != 0 {
		goto I
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, bs, 1)
	a = m.M
	C = ax
	goto h
J:
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
	if bn != 0 {
		goto n
	}
	B = 0
	bo = *(*int32)(unsafe.Add(a, _consts[98]))
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if az == B {
		aA = B
		goto K
	}
	bq = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = bq
K:
	br = Fn4470(m, aA, bo)
	a = m.M
	if br != 0 {
		c = B
		goto a
	}
	goto n
I:
	bm = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	goto J
}
func Fn5436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, c, af, v, ag, w, ah, h, ai, aj, x, y, d, z, ak, A int32
	var r, al, B, C, D, E, am, F, an, G, H, I, ao, ap, J, aq int32
	var K, ar, as, at, L, au, N, av, O, aw, P, Q, ax, R, e int32
	var ay, S, g, s, az, aA, T, U, V int64
	var i, b, j, k, W, l, X, Y, t, n, o, p, Z, q, aa, ab float64
	var u, ac, ad, f, aB, aC float64
	ae = m.G0
	c = ae - 16
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = *(*int32)(unsafe.Add(a, uint32(af+48)))
	if v != 0 {
		goto k
	}
	w = 0
l:
	if w == 0 {
		goto m
	}
	ah = m.G0
	h = ah - 16
	m.G0 = h
	if l1 != 0 {
		goto n
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	g = -1
d:
	m.G0 = h + 16
	if g != -1 {
		goto e
	}
	E = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if F == E {
		G = E
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = an
o:
	if G == 0 {
		goto e
	}
	H = -1
	I = 0
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if J == I {
		K = I
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aq
p:
	ar = Fn4470(m, K, ao)
	a = m.M
	if ar == 0 {
		e = H
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, as, 16800950)
	a = m.M
	e = H
a:
	m.G0 = c + 16
	return e
m:
	i = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(i, float64(-1)) != 0 {
		goto q
	}
	L = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if N == L {
		O = L
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = av
r:
	if O != 0 {
		e = -1
		goto a
	}
q:
	if base.F64_eq(i, i) != 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aw, 17008344)
	a = m.M
	e = -1
	goto a
k:
	ag = *(*int32)(unsafe.Add(a, uint32(v+132)))
	w = base.B2i32(ag != 0)
	goto l
e:
	s = base.I64_extend_i32_u(l3)
	az = base.I64_div_u_s(int64(-9223372036854775807-1), s)
	if g < 0-az {
		goto t
	}
	aA = base.I64_div_u_s(int64(9223372036854775807), s)
	if g <= aA {
		goto u
	}
t:
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, at, 16800950)
	a = m.M
	e = -1
	goto a
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	x = aj & 16777216
	if x != 0 {
		d = l1
		goto f
	}
	y = Fn509(m, l1)
	a = m.M
	if y != 0 {
		d = y
		goto f
	}
	g = -1
	goto d
f:
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(ak * (1 - z&3))
	B = 0
w:
	if x != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	ay = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if B != 0 {
		goto x
	}
	S = ay
y:
	g = S
	goto d
v:
	A = 8
	r = 1
	al = Fn1805(m, d, h+A, A, r, r, r)
	a = m.M
	B = int32(uint32(al) >> 31)
	goto w
x:
	S = -1
	goto y
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g * s
	e = 0
	goto a
s:
	*(*float64)(unsafe.Add(a, uint32(c))) = i
	b = base.F64_mul(i, base.F64_convert_i32_u(l3))
	*(*float64)(unsafe.Add(a, uint32(c))) = b
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = b
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(b, float64(0)) != 0 {
		goto C
	}
	ad = base.F64_floor(ac)
D:
	f = ad
b:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(c))) = f
	if base.F64_ge(f, float64(-9.223372036854776e+18)) == 0 {
		goto E
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(aB, float64(9.223372036854776e+18)) != 0 {
		goto F
	}
E:
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ax, 16800950)
	a = m.M
	R = -1
	V = 0
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	e = R
	goto a
z:
	f = base.F64_floor(b)
	goto b
A:
	f = base.F64_ceil(b)
	goto b
B:
	T = base.I64_reinterpret_f64(b)
	P = base.I32_wrap_i64(int64(uint64(T)>>52)) & 2047
	if 1074 < uint32(P) {
		Y = b
		goto g
	}
	if 1021 < uint32(P) {
		goto H
	}
	t = base.F64_mul(b, float64(0))
I:
	if base.F64_ne(base.F64_abs(base.F64_sub(b, t)), float64(0.5)) != 0 {
		f = t
		goto b
	}
	n = base.F64_mul(b, float64(0.5))
	U = base.I64_reinterpret_f64(n)
	Q = base.I32_wrap_i64(int64(uint64(U)>>52)) & 2047
	if 1074 < uint32(Q) {
		ab = n
		goto h
	}
	if 1021 < uint32(Q) {
		goto J
	}
	u = base.F64_mul(n, float64(0))
K:
	f = base.F64_add(u, u)
	goto b
g:
	t = Y
	goto I
H:
	j = base.F64_abs(b)
	k = base.F64_sub(base.F64_add(base.F64_add(j, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), j)
	if base.F64_gt(k, float64(0.5)) == 0 {
		goto L
	}
	l = base.F64_add(base.F64_add(j, k), float64(-1))
i:
	if T < 0 {
		goto M
	}
	X = l
N:
	Y = X
	goto g
L:
	W = base.F64_add(j, k)
	if base.F64_le(k, float64(-0.5)) == 0 {
		l = W
		goto i
	}
	l = base.F64_add(W, float64(1))
	goto i
M:
	X = base.F64_neg(l)
	goto N
h:
	u = ab
	goto K
J:
	o = base.F64_abs(n)
	p = base.F64_sub(base.F64_add(base.F64_add(o, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), o)
	if base.F64_gt(p, float64(0.5)) == 0 {
		goto O
	}
	q = base.F64_add(base.F64_add(o, p), float64(-1))
j:
	if U < 0 {
		goto P
	}
	aa = q
Q:
	ab = aa
	goto h
O:
	Z = base.F64_add(o, p)
	if base.F64_le(p, float64(-0.5)) == 0 {
		q = Z
		goto j
	}
	q = base.F64_add(Z, float64(1))
	goto j
P:
	aa = base.F64_neg(q)
	goto Q
C:
	ad = base.F64_ceil(ac)
	goto D
F:
	aC = *(*float64)(unsafe.Add(a, uint32(c)))
	R = 0
	V = base.I64_trunc_sat_f64_s(aC)
	goto G
}
func Fn5587(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, ao, i, j, p, q, r, E, ap, F, G, aq, w, b, H, ar int32
	var as, at, I, au, av, x, J, s, K, L, k, N, O, aw, g, P int32
	var ax, ay, Q, y, az, l, h, aA, c, t, aB, z, R, aC, aD, aE int32
	var S, T, A, U, aF, aG, e, d, V, W, aH, aI, aJ, u, aK, X int32
	var Y, Z, aa, aL, B, C, ab, aM, v, ac, ad, aN, ae, n, af, ag int32
	var ah, aO, aP, aQ, o, ai, aj, ak, al, aR, am, an, f int32
	_, _, _, _ = aC, aD, aF, aG
	D = 0
	ao = m.G0
	i = ao - 16
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	p = -1
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if r&4096 != 0 {
		w = D
		goto h
	}
	if r&512 != 0 {
		F = r
		goto n
	}
	E = q + 84
	*(*int32)(unsafe.Add(a, uint32(E))) = r | 256
	Fn2388(m, q)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ap
n:
	if F&4096 != 0 {
		w = D
		goto h
	}
	G = 1
	aq = Fn2917(m, q, G, G)
	a = m.M
	w = aq
h:
	if w < 0 {
		f = p
		goto a
	}
	b = Fn2867(m, l0, 19703584)
	a = m.M
	if b != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if H == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ar != 0 {
		f = p
		goto a
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	I = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = m.G0
	x = av - 16
	m.G0 = x
	J = j + 88
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	if s == I {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	if L != 0 {
		goto d
	}
	Fn2323(m, s)
	a = m.M
d:
	k = Fn3324(m, 16942785, i)
	a = m.M
	if k == 0 {
		goto e
	}
	Fn4458(m, j, au, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	m.G0 = x + 16
	f = p
a:
	m.G0 = i + 16
	return f
o:
	aw = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P+85))))
	if ax&8 == aw {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	if Q != 0 {
		goto r
	}
q:
	y = 0
	az = Fn889(m, g, b, y, y, y)
	a = m.M
	d = az
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	if d == 0 {
		f = p
		goto a
	}
	if d != 0 {
		goto t
	}
	Fn4503(m, 16937622, 714)
	a = m.M
j:
	ae = -1
u:
	n = ae
k:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	if n != -1 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if ah == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if aO == 0 {
		goto c
	}
	f = -1
	goto a
r:
	l = 0
	h = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, l, l, l)
	a = m.M
	aA = m.G0
	c = aA - 64
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h != 0 {
		goto w
	}
	if t == 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aB != 0 {
		e = 0
		goto b
	}
x:
	z = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if b == z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	aC = Fn4459(m, g, R, 16854222, c+16)
	a = m.M
	e = z
b:
	m.G0 = c + 64
	d = e
	goto s
w:
	if t == 0 {
		e = h
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aE == 0 {
		e = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto m
	}
	Fn2323(m, h)
	a = m.M
m:
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	if b == A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	aF = Fn4489(m, g, U, 16794399, c+48)
	a = m.M
	e = A
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	aD = Fn4459(m, g, R, 16854176, c)
	a = m.M
	e = z
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	aG = Fn4489(m, g, U, 16794356, c+32)
	a = m.M
	e = A
	goto b
t:
	aH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&1 == 0 {
		aJ = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aJ, 16928100)
		a = m.M
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(u)) {
		aK = *(*int32)(unsafe.Add(a, uint32(d+12)))
		n = aK * (1 - u&3)
		goto k
	}
	X = 3
	Y = int32(uint32(u) >> (uint(X) % 32))
	Z = u & X
	aa = Y<<2 + d
	aL = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	B = aL
	C = aa + 4
	ab = Y + -1
A:
	if 3 < uint32(B) {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	v = aM | B<<30
	ac = ab + -1
	if 0 < ac {
		B = v
		C = C + -4
		ab = ac
		goto A
	}
	if v < 0 {
		goto B
	}
	n = v * (1 - Z)
	goto k
f:
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aN, 16800745)
	a = m.M
	goto j
B:
	if uint32(Z) < 2 {
		goto f
	}
	ad = -2147483648
	if v == ad {
		ae = ad
		goto u
	}
	goto f
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ak != 19638356 {
		goto D
	}
	al = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aR&2 == al {
		an = al
		goto E
	}
D:
	am = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	an = (int32(uint32(am)>>14)&1 + base.B2i32(am&24 != 0)) << 3
E:
	f = an + n
	goto a
c:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	o = Fn3310(m, 16984458)
	a = m.M
	if o == aP {
		goto g
	}
	Fn4458(m, j, aQ, o)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	f = -1
	goto a
v:
	if -1 < n {
		goto C
	}
	goto c
	goto c
}
func Fn5611(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, j, X, Y, p, c, q, r, s, t, u, k, v, Z, w int32
	var aa, b, ab, x, y, ac, ad, z, ae, d, af, A, B, l, C, D int32
	var E, ag, ah, F, ai, n, e, aj, G, H, ak, g, al, I, J, K int32
	var L, am, an, N, ao, f, ap, O, P, aq, o, Q, R, S, T, U int32
	var V, h int32
	W = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if j == W {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = Y + -1
	Fn2386(m, j)
	a = m.M
	c = j
j:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	k = c + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	v = c + -4
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | Z&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = q
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q
	w = r + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	b = c
k:
	if b == 0 {
		return 0
	}
	ab = 0
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	y = Fn9540(m, x)
	a = m.M
	if -1 < y {
		goto l
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ad, 16876201)
	a = m.M
	d = ac
m:
	if d == 0 {
		goto a
	}
	af = Fn2031(m, b, 16898845, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	if af < 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[100]))
	if l != 0 {
		goto n
	}
	C = 19619644
	D = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < D {
		e = C
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = D + 1
	e = C
d:
	aj = Fn2031(m, b, 16881376, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	if aj < 0 {
		goto a
	}
	ak = Fn2031(m, b, 16863041, l0)
	a = m.M
	if ak < 0 {
		goto a
	}
	g = Fn1784(m, 51315440)
	a = m.M
	if g == 0 {
		goto a
	}
	al = Fn2031(m, b, 16862925, g)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	if al < 0 {
		goto a
	}
	K = 16873398
	L = Fn9540(m, K)
	a = m.M
	if -1 < L {
		goto o
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, an, 16876201)
	a = m.M
	f = am
p:
	if f == 0 {
		goto a
	}
	ap = Fn2031(m, b, 16875586, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	if ap < 0 {
		goto a
	}
	aq = Fn2031(m, b, 16808089, 19571624)
	a = m.M
	if aq < 0 {
		goto a
	}
	o = Fn2315(m, b)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		h = o
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R == 0 {
		V = o
		goto h
	}
	h = o
b:
	return h
i:
	p = Fn4588(m, 19611248)
	a = m.M
	if p != 0 {
		c = p
		goto j
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto k
h:
	Fn2323(m, b)
	a = m.M
	h = V
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		h = ab
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = 0
	if T != 0 {
		h = U
		goto b
	}
	V = U
	goto h
l:
	z = 0
	ae = Fn3308(m, x, y, 1, z, z)
	a = m.M
	d = ae
	goto m
n:
	E = Fn9540(m, l)
	a = m.M
	if -1 < E {
		goto q
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ah, 16876201)
	a = m.M
	n = ag
r:
	if n == 0 {
		goto a
	}
	e = n
	goto d
q:
	F = 0
	ai = Fn3308(m, l, E, 1, F, F)
	a = m.M
	n = ai
	goto r
o:
	N = 0
	ao = Fn3308(m, K, L, 1, N, N)
	a = m.M
	f = ao
	goto p
}
func Fn5625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, ao, h, o, A, ap, aq, f, B, ar, p, b, as, at, au, av int32
	var d, e, C, aw, ax, ay, D, E, F, G, u, H, az, I, aA, J int32
	var K, v, aB, q, w, aC, aD, L, aE, aF, aG, i, j, N, k, O int32
	var P, aH, Q, R, aI, aJ, aK, S, l, T, U, aL, V, W, aM, aN int32
	var aO, X, x, Y, Z, aa, ab, r, ac, ad, aP, ae, aQ, y, n, z int32
	var aR, af, ag, s, ah, ai, g, aj, ak, t, al, am, c int32
	an = 0
	ao = m.G0
	h = ao - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	A = 16913298
	ap = *(*int32)(unsafe.Add(a, _consts[101]))
	if ap != 0 {
		f = an
		goto k
	}
	aq = Fn9306(m, 16948434)
	a = m.M
	f = aq
k:
	if f == 0 {
		p = A
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B == 0 {
		p = A
		goto b
	}
	if B != 48 {
		goto l
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ar != 0 {
		p = f
		goto b
	}
	c = 19619644
a:
	m.G0 = h + 16
	return c
b:
	b = Fn2584(m, p)
	a = m.M
	if b != 0 {
		goto m
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if au == as {
		goto n
	}
	av = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	if e == av {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 19731580
	C = e + 8
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))) = aw
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))) = ay + -1
	Fn2386(m, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	u = e + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	H = e + -4
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | az&3
	I = D + 3824
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = u
	v = e
h:
	Fn4451(m, o, v)
	a = m.M
	c = 0
	goto a
l:
	p = f
	goto b
m:
	aB = Fn9540(m, b)
	a = m.M
	q = Fn9531(m, b, 46, aB+1)
	a = m.M
	if q != 0 {
		goto p
	}
	j = 19707264
	N = b
q:
	k = Fn4799(m, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	if k != 0 {
		goto r
	}
	aH = 0
	Q = *(*int32)(unsafe.Add(a, _consts[80]))
	R = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if R != 0 {
		goto s
	}
	aI = Fn4470(m, 0, Q)
	a = m.M
	S = aI
t:
	if S != 0 {
		goto c
	}
	Fn2578(m, b)
	a = m.M
	c = aH
	goto a
n:
	Fn5245(m, 16779107, 16793574)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = d + 114812
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	if 1073741823 < K {
		v = J
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = K + 1
	v = J
	goto h
u:
	Fn2578(m, b)
	a = m.M
	c = 0
	goto a
c:
	aa = 0
	ab = o + 88
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	if r == aa {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto d
	}
	Fn2323(m, r)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	aP = 0
	ae = *(*int32)(unsafe.Add(a, _consts[102]))
	aQ = m.G0
	y = aQ - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	n = Fn3324(m, 17031298, h)
	a = m.M
	if n != 0 {
		goto v
	}
	t = -1
e:
	m.G0 = y + 16
	Fn2578(m, b)
	a = m.M
	al = 0
	if t < al {
		goto w
	}
	am = 19619644
x:
	c = am
	goto a
p:
	if q == b {
		goto c
	}
	w = q - b
	if -1 < w {
		goto y
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aD, 16884045)
	a = m.M
	i = aC
f:
	if i == 0 {
		goto u
	}
	j = i
	N = q + 1
	goto q
y:
	if b != 0 {
		L = 0
		aE = Fn3308(m, b, w, 1, L, L)
		a = m.M
		i = aE
		goto f
	}
	if w == 0 {
		i = 19697544
		goto f
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aG, 16884097)
	a = m.M
	i = aF
	goto f
r:
	l = Fn2348(m, k, N)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	if l != 0 {
		goto z
	}
	aL = 0
	V = *(*int32)(unsafe.Add(a, _consts[20]))
	W = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if W != 0 {
		goto A
	}
	aM = Fn4470(m, 0, V)
	a = m.M
	X = aM
B:
	if X != 0 {
		goto c
	}
	Fn2578(m, b)
	a = m.M
	c = aL
	goto a
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aK = Fn4470(m, aJ, Q)
	a = m.M
	S = aK
	goto t
z:
	Fn2578(m, b)
	a = m.M
	x = Fn899(m, l, l1, l2, l3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		c = x
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		c = x
		goto a
	}
	Fn2323(m, l)
	a = m.M
	c = x
	goto a
A:
	aN = *(*int32)(unsafe.Add(a, uint32(W+4)))
	aO = Fn4470(m, aN, V)
	a = m.M
	X = aO
	goto B
v:
	z = 0
	aR = *(*int32)(unsafe.Add(a, _consts[102]))
	if ae != 0 {
		goto C
	}
	af = aR
D:
	ag = 0
	s = Fn3700(m, n, af, aP, ag, ag)
	a = m.M
	if s != 0 {
		goto E
	}
	g = -1
g:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		t = g
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		t = g
		goto e
	}
	Fn2323(m, n)
	a = m.M
	t = g
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		g = z
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		g = z
		goto g
	}
	Fn2323(m, s)
	a = m.M
	g = z
	goto g
C:
	af = ae
	goto D
w:
	am = al
	goto x
}
func Fn5769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, i, ak, u, H, al, am, an, ao, ap, I, J, j, aq, ar, as int32
	var at, v, au, av, aw, K, L, b, ax, k, ay, l, az, N, n, aA int32
	var w, c, O, P, Q, R, x, S, T, U, y, V, W, aB, e, f int32
	var aC, z, X, A, B, aD, aE, aF, aG, aH, aI, Y, aJ, o, aK, p int32
	var C, D, q, aL, r, E, aM, Z, aN, aO, aP, aQ, aR, aS, aT, aa int32
	var aU, g, s, F, ab, ac, ad, aV, G, aW, aX, aY, aZ, ae, a0, a1 int32
	var a2, a3, a4, t, a5, af, ag, ah, h, d, a6, ai int32
	_, _, _, _, _, _, _, _ = ak, al, aC, aM, aW, a4, a5, a6
	aj = m.G0
	i = aj - 16
	m.G0 = i
	ak = 5744
	u = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if u != 0 {
		goto l
	}
	H = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(H)
	if u == 0 {
		goto n
	}
	al = Fn5057(m, 19670912, -1, 0)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, _consts[107]))
	if am != 0 {
		goto o
	}
p:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = an
	ao = Fn9189(m, l0, 17038575, 65)
	a = m.M
	if -1 < ao {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[53]))
	if ap == 27 {
		goto p
	}
a:
	a4 = 5744
	t = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	a5 = base.B2i32(t == 1)
	if t == 1 {
		goto q
	}
	af = t
r:
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(af)
	if t == 1 {
		goto e
	}
	ag = 19670912
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if ah&1 == 0 {
		goto f
	}
	h = ah
s:
	if h&2 == 0 {
		goto t
	}
	Fn5157(m, ag, 1905, ag)
	a = m.M
e:
	m.G0 = i + 16
	return
l:
	H = u
	goto m
o:
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	if I == 0 {
		goto a
	}
	J = Fn4724(m, I, l1)
	a = m.M
	if J == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if j == 0 {
		goto a
	}
u:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = aq
	ar = Fn9189(m, l0, 17036169, 52)
	a = m.M
	if -1 < ar {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, _consts[53]))
	if as == 27 {
		goto u
	}
v:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if at == 0 {
		goto g
	}
	v = 0
h:
	au = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = au
	av = Fn9189(m, l0, 17031386, 8)
	a = m.M
	if -1 < av {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, _consts[53]))
	if aw == 27 {
		goto h
	}
w:
	K = 3
	L = j + 8 + v<<(uint(K)%32)
	b = *(*int32)(unsafe.Add(a, uint32(L)))
	if b&K == 0 {
		c = b
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ax != 0 {
		goto x
	}
	f = b - b
y:
	aC = base.B2i32(uint32(f) < 501)
	if uint32(f) < 501 {
		goto z
	}
	z = 500
A:
	if z == 0 {
		goto B
	}
	X = z
	A = b
C:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 94 < uint32((B+-32)&255) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(B)
D:
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = aD
	aE = Fn9189(m, l0, i+15, 1)
	a = m.M
	if -1 < aE {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, _consts[53]))
	if aF == 27 {
		goto D
	}
j:
	Z = X + -1
	if Z != 0 {
		X = Z
		A = A + 1
		goto C
	}
B:
	if uint32(f) < 501 {
		goto d
	}
E:
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = aN
	aO = Fn9189(m, l0, 17000612, 3)
	a = m.M
	if -1 < aO {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[53]))
	if aP == 27 {
		goto E
	}
d:
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = aQ
	aR = Fn9189(m, l0, 17031608, 8)
	a = m.M
	if -1 < aR {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, _consts[53]))
	if aS == 27 {
		goto d
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(L+4)))
	aa = 0
	aU = m.G0
	g = aU - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(aa)
	s = aT
	F = aa
G:
	ab = 9
	ac = 10
	ad = base.I32_div_u_s(s, ac)
	aV = s - ad*ac | 48
	*(*uint8)(unsafe.Add(a, uint32(g+5+F+ab))) = uint8(aV)
	G = F + -1
	if uint32(ab) < uint32(s) {
		s = ad
		F = G
		goto G
	}
	aW = Fn5844(m, l0, g+5+G+10, 0-G)
	a = m.M
	m.G0 = g + 16
H:
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = aX
	aY = Fn9189(m, l0, 17038673, 1)
	a = m.M
	if -1 < aY {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[53]))
	if aZ == 27 {
		goto H
	}
I:
	ae = v + 1
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if uint32(ae) < uint32(a0) {
		v = ae
		goto h
	}
g:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = a1
	a2 = Fn9189(m, l0, 17038673, 1)
	a = m.M
	if -1 < a2 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a3 == 27 {
		goto g
	}
J:
	goto a
c:
	f = e - b
	goto y
b:
	O = c + -5
	P = c + -4
K:
	Q = 4
	R = O + Q
	x = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = x
		goto K
	}
	U = R
	y = x
L:
	V = 1
	W = U + V
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aB != 0 {
		U = W
		y = y + V
		goto L
	}
	e = W
	goto c
x:
	k = b + 1
	if k&3 == 0 {
		c = k
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ay == 0 {
		e = k
		goto c
	}
	l = b + 2
	if l&3 == 0 {
		c = l
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az == 0 {
		e = l
		goto c
	}
	N = 3
	n = b + N
	if n&N == 0 {
		c = n
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aA == 0 {
		e = n
		goto c
	}
	w = b + 4
	if w&3 != 0 {
		e = w
		goto c
	}
	c = w
	goto b
z:
	z = f
	goto A
i:
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = aG
	aH = Fn9189(m, l0, 16782030, 2)
	a = m.M
	if -1 < aH {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, _consts[53]))
	if aI == 27 {
		goto i
	}
M:
	Y = 0
	aJ = m.G0
	o = aJ - 16
	m.G0 = o
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(Y)
	aK = *(*int32)(unsafe.Add(a, _consts[109]))
	p = B
	C = o + 15
	D = Y
k:
	q = C + -1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aL)
	r = D + 1
	E = int32(uint32(p) >> 4)
	if E != 0 {
		p = E
		C = q
		D = r
		goto k
	}
	if r < 2 {
		p = E
		C = q
		D = r
		goto k
	}
	aM = Fn5844(m, l0, q, r)
	a = m.M
	m.G0 = o + 16
	goto j
q:
	af = 0
	goto r
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	goto f
t:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	a6 = base.B2i32(d == h&255)
	if d == h&255 {
		goto O
	}
	ai = d
P:
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(ai)
	if d == h&255 {
		goto e
	}
	if d&1 != 0 {
		h = d
		goto s
	}
	goto N
O:
	ai = 0
	goto P
}
func Fn5848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a5, b, ae, D, h, E, F, G, i, af, f, g, a6, ag, H, ah int32
	var a7, a8, a9, ba, ai, I, j, aj, k, ak, al, bb, bc, bd, am, an int32
	var ao, be, ap, aq, c, J, K, L, N, ar, as, at, au, l, O, P int32
	var av, aw, bf, n, o, ax, p, q, bg, Q, R, r, ay, bh, az, aA int32
	var aB, bi, bj, bk, bl, aC, S, aD, bm, bn, bo, bp, aE, T, s, aF int32
	var t, aG, aH, bq, br, bs, aI, aJ, aK, bt, aL, aM, d, U, V, W int32
	var X, aN, aO, aP, aQ, u, Y, Z, aR, aS, bu, v, w, aT, x, y int32
	var bv, aa, ab, z, aU, bw, aV, aW, aX, bx, A, by, aY, B, bz, aZ int32
	var a0, a1, C, ac, a2, a3, ad, a4, e int32
	_, _, _, _ = bh, bi, bw, bx
	a5 = m.G0
	b = a5 - 20512
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, _consts[110]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		f = D
		g = h
		goto d
	}
	if h != D {
		f = D
		g = h
		goto d
	}
	E = l0 + 4
	F = 17480144
p:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		f = G
		g = i
		goto d
	}
	af = 4
	if i == G {
		E = E + af
		F = F + af
		goto p
	}
	f = G
	g = i
d:
	if base.B2i32(f < g)-base.B2i32(g < f) != 0 {
		goto q
	}
o:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = a6
	ag = b + 16400
	H = *(*int32)(unsafe.Add(a, _consts[112]))
	if ag != 0 {
		goto r
	}
	ah = Fn9538(m, H)
	a = m.M
	if ah != 0 {
		ai = ah
		goto k
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	I = a7
l:
	if I == 0 {
		goto e
	}
	j = b + 16400
	aj = b + 20508
	k = b + 16396
	ak = 0
	al = 2
	bb = *(*int32)(unsafe.Add(a, _consts[113]))
	if bb < 1 {
		goto s
	}
	bc = Fn9540(m, j)
	a = m.M
	bd = Fn3394(m, j, bc, aj, k, ak, al)
	a = m.M
	p = bd
f:
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if q == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if uint32(bg) < 4096 {
		goto t
	}
	Fn2578(m, q)
	a = m.M
e:
	e = -1
a:
	m.G0 = b + 20512
	return e
q:
	if ae != 47 {
		goto u
	}
	bk = Fn2583(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	e = 0
	goto a
t:
	Q = q
	R = 4096
	r = b
v:
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ay != 0 {
		goto w
	}
	bh = Fn9565(m, r, 0, R)
	a = m.M
x:
	Fn2578(m, q)
	a = m.M
	bj = Fn2583(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj
	e = 0
	goto a
k:
	I = ai
	goto l
r:
	a8 = Fn9540(m, H)
	a = m.M
	if !(uint32(a8+1) <= 4096) {
		a9 = 0
		*(*int32)(unsafe.Add(a, _consts[53])) = 68
		I = a9
		goto l
	}
	ba = Fn9536(m, ag, H)
	a = m.M
	ai = ba
	goto k
g:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if k == ax {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = (o - c) >> 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = c
	p = 0
	goto f
b:
	p = n
	goto f
z:
	bf = Fn5818(m, j, aj, k, ak, al)
	a = m.M
	n = bf
	goto b
s:
	am = *(*int32)(unsafe.Add(a, _consts[116]))
	if am != -1 {
		ao = am
		goto A
	}
	an = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[116])) = an
	ao = an
A:
	if ao == 0 {
		goto z
	}
	be = Fn9540(m, j)
	a = m.M
	switch int32(1) {
	case 0:
		goto B
	case 1:
		ap = 0
	default:
		n = -3
		goto b
	}
C:
	aq = be + 1
	if uint32(aq) <= 536870911 {
		goto D
	}
	p = -1
	goto f
B:
	ap = 1
	goto C
D:
	c = Fn2575(m, aq<<2)
	a = m.M
	if c == 0 {
		n = -1
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))))
	if J == 0 {
		o = c
		goto g
	}
	if ap != 0 {
		goto E
	}
	K = b + 16401
	L = c
	N = J
F:
	ar = N & 255
	if base.I32_extend8_s(N) < 0 {
		goto G
	}
	as = ar
H:
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	at = L + 4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if au != 0 {
		K = K + 1
		L = at
		N = au
		goto F
	}
	o = at
	goto g
E:
	l = 0
	O = c
	P = J
I:
	if base.I32_extend8_s(P) < 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P & 255
	av = O + 4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+16401+l))))
	if aw == 0 {
		o = av
		goto g
	}
	l = l + 1
	O = av
	P = aw
	goto I
G:
	as = ar | 56320
	goto H
J:
	Fn2578(m, c)
	a = m.M
	if k == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = l
K:
	n = -2
	goto b
L:
	bi = Fn9565(m, aA, 0, 0)
	a = m.M
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	az = 4
	aA = r + az
	aB = R + -1
	if aB != 0 {
		Q = Q + az
		R = aB
		r = aA
		goto v
	}
	goto L
u:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bl
	aC = b + 16400
	S = *(*int32)(unsafe.Add(a, _consts[112]))
	if aC != 0 {
		goto M
	}
	aD = Fn9538(m, S)
	a = m.M
	if aD != 0 {
		aE = aD
		goto m
	}
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	T = bm
n:
	if T == 0 {
		goto h
	}
	s = b + 16400
	aF = b + 20508
	t = b + 16396
	aG = 0
	aH = 2
	bq = *(*int32)(unsafe.Add(a, _consts[113]))
	if bq < 1 {
		goto N
	}
	br = Fn9540(m, s)
	a = m.M
	bs = Fn3394(m, s, br, aF, t, aG, aH)
	a = m.M
	x = bs
i:
	if x != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if y == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if uint32(bv) < 4096 {
		goto O
	}
	Fn2578(m, y)
	a = m.M
h:
	e = -1
	goto a
O:
	aa = y
	ab = 4096
	z = b
P:
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aU != 0 {
		goto Q
	}
	bw = Fn9565(m, z, 0, ab)
	a = m.M
R:
	Fn2578(m, y)
	a = m.M
	A = 0
S:
	by = *(*int32)(unsafe.Add(a, uint32(b+A)))
	if by != 0 {
		A = A + 4
		goto S
	}
	aY = (A + 0) >> 2
	B = 0
T:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if bz != 0 {
		B = B + 4
		goto T
	}
	aZ = (B + 0) >> 2
	a0 = aY + aZ + 2
	if uint32(a0) < 536870912 {
		goto U
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	e = a1
	goto a
m:
	T = aE
	goto n
M:
	bn = Fn9540(m, S)
	a = m.M
	if !(uint32(bn+1) <= 4096) {
		bo = 0
		*(*int32)(unsafe.Add(a, _consts[53])) = 68
		T = bo
		goto n
	}
	bp = Fn9536(m, aC, S)
	a = m.M
	aE = bp
	goto m
j:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if t == aT {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = (w - d) >> 2
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = d
	x = 0
	goto i
c:
	x = v
	goto i
W:
	bu = Fn5818(m, s, aF, t, aG, aH)
	a = m.M
	v = bu
	goto c
N:
	aI = *(*int32)(unsafe.Add(a, _consts[116]))
	if aI != -1 {
		aK = aI
		goto X
	}
	aJ = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[116])) = aJ
	aK = aJ
X:
	if aK == 0 {
		goto W
	}
	bt = Fn9540(m, s)
	a = m.M
	switch int32(1) {
	case 0:
		goto Y
	case 1:
		aL = 0
	default:
		v = -3
		goto c
	}
Z:
	aM = bt + 1
	if uint32(aM) <= 536870911 {
		goto aa
	}
	x = -1
	goto i
Y:
	aL = 1
	goto Z
aa:
	d = Fn2575(m, aM<<2)
	a = m.M
	if d == 0 {
		v = -1
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))))
	if U == 0 {
		w = d
		goto j
	}
	if aL != 0 {
		goto ab
	}
	V = b + 16401
	W = d
	X = U
ac:
	aN = X & 255
	if base.I32_extend8_s(X) < 0 {
		goto ad
	}
	aO = aN
ae:
	*(*int32)(unsafe.Add(a, uint32(W))) = aO
	aP = W + 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aQ != 0 {
		V = V + 1
		W = aP
		X = aQ
		goto ac
	}
	w = aP
	goto j
ab:
	u = 0
	Y = d
	Z = U
af:
	if base.I32_extend8_s(Z) < 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z & 255
	aR = Y + 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+16401+u))))
	if aS == 0 {
		w = aR
		goto j
	}
	u = u + 1
	Y = aR
	Z = aS
	goto af
ad:
	aO = aN | 56320
	goto ae
ag:
	Fn2578(m, d)
	a = m.M
	if t == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = u
ah:
	v = -2
	goto c
ai:
	bx = Fn9565(m, aW, 0, 0)
	a = m.M
	goto R
Q:
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	aV = 4
	aW = z + aV
	aX = ab + -1
	if aX != 0 {
		aa = aa + aV
		ab = aX
		z = aW
		goto P
	}
	goto ai
U:
	C = Fn2575(m, a0<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	if C == 0 {
		e = 0
		goto a
	}
	ac = aY << 2
	if ac == 0 {
		goto aj
	}
	base.MemoryCopy(m, C, b, ac)
aj:
	a2 = C + ac
	*(*int32)(unsafe.Add(a, uint32(a2))) = 47
	a3 = a2 + 4
	ad = aZ << 2
	if ad == 0 {
		goto ak
	}
	base.MemoryCopy(m, a3, l0, ad)
ak:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3+ad))) = a4
	e = a4
	goto a
}
func Fn5871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, q, r, T, s, t, U, k, V, W, X, j, Y, l, Z int32
	var aa, ab, ac, ad, ae, u, n, v, af, ag, ah, ai, w, e, aj, x int32
	var o, ak, al, c, y, am, an, z, ao, f, A, B, ap, p, h, aq int32
	var ar, as, at, C, au, av, aw, ax, ay, az, g, D, E, F, G, H int32
	var I, aA, i, aB, J, K, L, N, O, P, Q, R, d int32
	_, _, _ = W, aa, ai
	S = m.G0
	b = S - 720
	m.G0 = b
	q = 47
	r = Fn9533(m, l2, q)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if T == q {
		goto i
	}
	s = 0
j:
	if s != 0 {
		j = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	t = 16
	U = m.G0
	k = U - t
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b + t
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = Fn9516(m, b+176, 260, 16823242, V)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b+435))) = uint8(X)
	m.G0 = k + 16
	j = b + 176
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Y = m.G0
	l = Y - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = Fn9516(m, b+448, 258, 16823878, Z)
	a = m.M
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b+705))) = uint8(ab)
	m.G0 = l + 16
	if l3 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if -1 < ac {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	n = ad
d:
	if -1 < n {
		v = n
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 8
	v = -1
m:
	af = Fn4657(m)
	a = m.M
	ag = Fn9173(m, v, b+32)
	a = m.M
	Fn4658(m, af)
	a = m.M
	if ag != 0 {
		goto n
	}
	w = 0
o:
	if w != -1 {
		goto c
	}
	d = 0
a:
	m.G0 = b + 720
	return d
i:
	s = r
	goto j
c:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = 16925665
	aj = 0
	x = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aj
	if x != 0 {
		goto p
	}
	o = 16838515
q:
	ak = Fn9540(m, o)
	a = m.M
	al = Fn3293(m, 16895008)
	a = m.M
	c = Fn3371(m, o, ak, al, 1)
	a = m.M
	if c == 0 {
		d = e
		goto a
	}
	y = Fn9540(m, l1)
	a = m.M
	if -1 < y {
		goto r
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, an, 16876201)
	a = m.M
	f = am
s:
	if f != 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = e
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		d = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = e
	goto a
l:
	ae = Fn9469(m, l3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	if ae == 0 {
		n = u
		goto d
	}
	Fn9470(m, l3)
	a = m.M
	n = u
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, _consts[123]))
	ai = Fn4497(m, ah)
	a = m.M
	w = -1
	goto o
p:
	o = x
	goto q
t:
	ap = 0
	p = Fn9540(m, j)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	if aq == ap {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	at = Fn3308(m, j, p, ar, as, 0)
	a = m.M
	g = at
e:
	if g != 0 {
		goto v
	}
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
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		d = e
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		d = e
		goto a
	}
	Fn2323(m, f)
	a = m.M
	d = e
	goto a
r:
	z = 0
	ao = Fn3308(m, l1, y, 1, z, z)
	a = m.M
	f = ao
	goto s
v:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, _consts[80]))
	i = Fn4499(m, I, aA, c, f, g, H)
	a = m.M
	if i == H {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn4458(m, I, aB, i)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		d = e
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		d = e
		goto a
	}
	Fn2323(m, g)
	a = m.M
	d = e
	goto a
u:
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	if C != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
		av = Fn3339(m, j, p, C, au)
		a = m.M
		g = av
		goto e
	}
	aw = Fn5310(m, h)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(aw+76)))
	ay = Fn3358(m, ax)
	a = m.M
	az = Fn3371(m, j, p, ay, 0)
	a = m.M
	g = az
	goto e
}
func Fn6062(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, b, g, e, ac, u, v, w, ad, h, x, ae, af, y, ag, ah int32
	var ai, aj, z, k, l, ak, al, A, c, B, C, D, am, E, F, G int32
	var H, I, o, J, an, K, ao, d, L, ap, N, p, q, aq, ar, O int32
	var as, P, at, r, Q, R, s, au, av, aw, ax, ay, t, i, az, S int32
	var T, U, V, aA, j, W, aB, aC, n, X, Y, Z, aa, aD, aE, f int32
	ab = m.G0
	b = ab - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	v = Fn9547(m, u, 46)
	a = m.M
	if v != 0 {
		goto k
	}
	w = u
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	ad = m.G0
	h = ad - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	x = h + 12
	Fn3245(m, x)
	a = m.M
	ae = Fn3325(m, x, 17021587, b)
	a = m.M
	if -1 < ae {
		goto m
	}
	Fn3249(m, h+12)
	a = m.M
	y = 0
n:
	m.G0 = h + 48
	f = y
a:
	m.G0 = b + 32
	return f
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch ag + -117 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
b:
	if -1 < e {
		goto q
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	d = 0
c:
	if d == 0 {
		goto d
	}
	L = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap < 1 {
		i = d
		goto e
	}
	N = 0
	p = N
	q = N
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	O = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l0, p)
	a = m.M
	if O == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(as+q))) = O
	P = p + 1
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if P < at {
		p = P
		q = q + 4
		goto r
	}
	i = d
e:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(az+12)))
	T = Fn9547(m, S, 46)
	a = m.M
	if T != 0 {
		goto t
	}
	U = S
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	V = b + 16
	aA = m.G0
	j = aA - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	W = j + 12
	Fn3245(m, W)
	a = m.M
	aB = Fn3325(m, W, 17017939, V)
	a = m.M
	if -1 < aB {
		goto v
	}
	Fn3249(m, j+12)
	a = m.M
	n = 0
w:
	m.G0 = j + 48
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		f = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		f = n
		goto a
	}
	Z = n
	aa = i
x:
	Fn2323(m, aa)
	a = m.M
	f = Z
	goto a
k:
	w = v + 1
	goto l
m:
	af = Fn3264(m, h+12)
	a = m.M
	y = af
	goto n
f:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aE, 17021376)
	a = m.M
	f = aD
	goto a
d:
	f = 0
	goto a
g:
	if t != 0 {
		i = t
		goto e
	}
	goto d
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aw != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ay = Fn3305(m, ax, e)
	a = m.M
	t = ay
	goto g
z:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	av = Fn3341(m, au, e<<2, s, b+28, s)
	a = m.M
	t = av
	goto g
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aj == 0 {
		goto y
	}
	goto b
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ah != 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ai == 0 {
		goto z
	}
	goto f
q:
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	if l == z {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = al + -1
	Fn2386(m, l)
	a = m.M
	c = l
B:
	if e != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
D:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	o = c + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	J = c + -4
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | an&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	K = F + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	d = c
	goto c
h:
	d = E
	goto c
A:
	A = Fn4588(m, 19608672)
	a = m.M
	if A == 0 {
		E = z
		goto h
	}
	c = A
	goto B
C:
	B = Fn2580(m, e, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	if B != 0 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	am = Fn4493(m)
	a = m.M
	E = am
	goto h
s:
	r = 0
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		f = r
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R == 0 {
		Z = r
		aa = d
		goto x
	}
	f = r
	goto a
t:
	U = T + 1
	goto u
v:
	aC = Fn3264(m, j+12)
	a = m.M
	n = aC
	goto w
}
func Fn6090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, ac, ad, b, ae, af, ag, k, ah, y, z, A, B, ai, r, s int32
	var C, aj, l, D, E, ak, F, d, G, H, t, al, I, am, J, K int32
	var L, u, an, ao, v, n, N, e, O, ap, aq, o, ar, as, g, P int32
	var h, i, p, at, au, Q, av, w, R, S, aw, c, ax, ay, az, aA int32
	var aB, aC, aD, T, aE, U, V, W, aF, X, x, Y, aG, Z, aH, j int32
	var aa, ab, f int32
	_ = aH
	if uint32(l2) < 2 {
		goto m
	}
	q = 0
	ac = Fn4626(m, 16849342, l2, q, 1)
	a = m.M
	if ac == q {
		f = q
		goto a
	}
m:
	if l2 < 1 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn509(m, ad)
	a = m.M
	if b == 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	F = -1
q:
	d = F
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if d != -1 {
		goto r
	}
o:
	t = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if I == t {
		J = t
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = am
s:
	if J != 0 {
		f = t
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if K == 0 {
		goto c
	}
	v = -1
	n = K
i:
	N = n + v
	if N < 0 {
		goto t
	}
	e = N
	O = n
u:
	if e < O {
		goto v
	}
t:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, aq, 16906253)
	a = m.M
	return ap
a:
	return f
v:
	o = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	g = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if g == o {
		f = o
		goto a
	}
	P = e + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P < h {
		goto w
	}
	i = h
x:
	if e < h {
		goto y
	}
	p = h
z:
	if i == p {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if at < 1 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, au, 16809213)
	a = m.M
B:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		f = o
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		f = o
		goto a
	}
	Fn2323(m, g)
	a = m.M
	return 0
C:
	if -1 < d {
		e = d
		O = u
		goto u
	}
	v = d
	n = u
	goto i
c:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, ao, 16781030)
	a = m.M
	return an
r:
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u != 0 {
		goto C
	}
	goto c
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if L == 0 {
		goto c
	}
	v = -1
	n = L
	goto i
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&1 == 0 {
		ag = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ag, 16928100)
		a = m.M
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(k)) {
		ah = *(*int32)(unsafe.Add(a, uint32(b+12)))
		d = ah * (1 - k&3)
		goto g
	}
	y = 3
	z = int32(uint32(k) >> (uint(y) % 32))
	A = k & y
	B = z<<2 + b
	ai = *(*int32)(unsafe.Add(a, uint32(B+8)))
	r = ai
	s = B + 4
	C = z + -1
D:
	if 3 < uint32(r) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	l = aj | r<<30
	D = C + -1
	if 0 < D {
		r = l
		s = s + -4
		C = D
		goto D
	}
	if l < 0 {
		goto E
	}
	d = l * (1 - A)
	goto g
e:
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ak, 16800745)
	a = m.M
	goto f
E:
	if uint32(A) < 2 {
		goto e
	}
	E = -2147483648
	if l == E {
		F = E
		goto q
	}
	goto e
d:
	f = g
	goto a
w:
	i = P
	goto x
y:
	p = e
	goto z
A:
	Q = i - p
	if Q < 1 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = *(*int32)(unsafe.Add(a, uint32(av+4)))
	R = w * (h - i)
	if R == 0 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, S+w*p, S+w*i, R)
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = aw - Q
	ax = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ax < 1 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, az, 16809213)
	a = m.M
	j = -1
b:
	if j == -1 {
		goto B
	}
	goto d
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aA < c {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c+16 <= aB {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aC != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
		j = 0
		goto b
	}
k:
	if c == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, aD)
		a = m.M
		T = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = T
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		j = T
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = 4
	V = *(*int32)(unsafe.Add(a, uint32(aE+U)))
	W = 7
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if W < aF {
		goto G
	}
	X = 3
H:
	x = c>>(uint(U)%32) + c + X
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(V)*base.I64_extend_i32_u(x))>>32)) != 0 {
		goto l
	}
	Y = x * V
	if Y < 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Z = Fn2581(m, aG, Y)
	a = m.M
	if Z != 0 {
		goto I
	}
l:
	aH = Fn4493(m)
	a = m.M
	j = -1
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = x
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = Z
	j = 0
	goto b
G:
	X = W
	goto H
}
func Fn6149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, am, c, z, an, ao, ap, i, A, f, B, o, C, D, aq, ar int32
	var E, F, b, G, as, p, q, H, at, r, I, au, av, aw, ax, j int32
	var ay, l, J, K, g, h, az, aA, L, aB, aC, aD, aE, aF, aG, N int32
	var O, s, P, Q, R, t, u, aH, aI, S, T, k, U, V, aJ, aK int32
	var aL, W, X, v, aM, aN, Y, w, aO, Z, aa, ab, ac, aP, aQ, ad int32
	var aR, aS, x, ae, af, n, aT, ag, ah, ai, aj, ak, aU, al, aV, d int32
	var y int64
	_ = ao
	e = 0
	am = m.G0
	c = am - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 19619052 {
		goto c
	}
	an = Fn2866(m, z, 19619052)
	a = m.M
	if an != 0 {
		goto c
	}
	ao = Fn4492(m)
	a = m.M
	i = 0
e:
	A = 16
	f = *(*int32)(unsafe.Add(a, uint32(i+A)))
	B = 0
	o = *(*int32)(unsafe.Add(a, uint32(f+84)))
	C = *(*int32)(unsafe.Add(a, uint32(f+A)))
	if o&4 == B {
		F = C
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f+444)))
	aq = *(*int32)(unsafe.Add(a, uint32(D+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(D+12)))
	E = aq + ar
	F = C + E<<2 + (E+3)&-4 + 4
f:
	b = Fn4589(m, F, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != B))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
g:
	Fn2386(m, b)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if as&4 == 0 {
		goto d
	}
	Fn2054(m, b, f)
	a = m.M
d:
	if b == 0 {
		d = e
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = y
	*(*int64)(unsafe.Add(a, uint32(b+16))) = y
	p = b + 8
	*(*int64)(unsafe.Add(a, uint32(p))) = y
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	at = m.G0
	r = at - 16
	m.G0 = r
	I = 4
	au = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if av&I != 0 {
		goto i
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ax, 16900653)
	a = m.M
	k = aw
b:
	m.G0 = r + 16
	if k != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		d = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
a:
	m.G0 = c + 32
	return d
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = ap
	goto e
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aL = Fn2340(m, aJ, aK, p)
	a = m.M
	if -1 < aL {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		d = e
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ay = Fn4626(m, 16841170, j, 1, 2)
	a = m.M
	if ay == 0 {
		k = 0
		goto b
	}
	l = 1
	if j < l {
		k = l
		goto b
	}
	J = j & 3
	if uint32(j) < 4 {
		P = 0
		Q = c
		goto l
	}
	K = 0
	g = l1 + 28
	h = c
m:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	L = 4
	aB = *(*int32)(unsafe.Add(a, uint32(h+L)))
	aC = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	N = 16
	O = h + N
	s = K + L
	if j&2147483644 != s {
		K = s
		g = g + N
		h = O
		goto m
	}
	if J == 0 {
		k = l
		goto b
	}
	P = s
	Q = O
l:
	R = J
	t = P<<2 + l1 + 16
	u = Q
n:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	S = 4
	T = R + -1
	if T != 0 {
		R = T
		t = t + S
		u = u + S
		goto n
	}
	k = l
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v == 0 {
		goto o
	}
	if v != 0 {
		goto p
	}
	Y = 0
q:
	if Y != 0 {
		goto r
	}
o:
	w = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aO, 16920291)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		d = w
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		d = w
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = w
	goto a
r:
	ab = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	if ac == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = Fn890(m, aP, ab, c+28, 1, l2)
	a = m.M
	x = aQ
t:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = x
	if x != 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		d = e
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
p:
	aM = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+64)))
	Y = base.B2i32(aN != 0)
	goto q
s:
	ad = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = Fn890(m, aR, ab, ad, ad, l2)
	a = m.M
	x = aS
	goto t
u:
	n = b + -8
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if aT == 0 {
		goto v
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d = b
	goto a
v:
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	ak = b + -4
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | aU&3
	al = ag + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = n
	goto w
}
func Fn6155(m *base.Module, l0 int32) int32 {
	a := m.M
	var aZ, t, T, a0, a1, a2, c, H, I, u, a3, v, U, a4, a5, V int32
	var a6, a7, W, a8, a9, ba, bb, h, J, K, bc, w, X, bd, be, Y int32
	var bf, bg, Z, bh, bi, bj, bk, i, L, N, bl, x, aa, bm, bn, ab int32
	var bo, bp, ac, bq, br, bs, bt, j, bu, y, z, bv, bw, ad, d, ae int32
	var af, ag, ah, ai, O, aj, bx, ak, by, A, bz, B, al, bA, bB, am int32
	var bC, bD, an, bE, bF, bG, bH, k, ao, l, bI, ap, aq, n, bJ, ar int32
	var as, o, bK, at, au, p, bL, av, aw, q, bM, ax, ay, C, r, bN int32
	var az, aA, bO, aB, bP, s, bQ, D, E, bR, bS, aC, e, aD, P, aE int32
	var aF, aG, F, bT, bU, Q, aH, aI, aJ, aK, aL, aM, R, aN, bV, aO int32
	var bW, f, aP, aQ, aR, aS, bX, g, bY, bZ, b0, b1, aT, aU, aV, b2 int32
	var b3, G, aW, b4, b5, b6, aX, S, aY, b int32
	_, _, _, _, _ = a1, ba, bj, bs, bG
	aZ = m.G0
	t = aZ - 16
	m.G0 = t
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if T == 19619052 {
		goto l
	}
	a0 = Fn2866(m, T, 19619052)
	a = m.M
	if a0 != 0 {
		goto l
	}
	a1 = Fn4492(m)
	a = m.M
	c = 0
s:
	H = 0
	I = Fn2882(m, H, 19858920, H, l0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = I
	u = -1
	a3 = m.G0
	v = a3 - 16
	m.G0 = v
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if U == 19619052 {
		goto m
	}
	a4 = Fn2866(m, U, 19619052)
	a = m.M
	if a4 != 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a5, 16899825)
	a = m.M
	h = -1
b:
	m.G0 = v + 16
	if h < 0 {
		b = u
		goto a
	}
	J = 0
	K = Fn2882(m, J, 19859016, J, l0, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	bc = m.G0
	w = bc - 16
	m.G0 = w
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if X == 19619052 {
		goto n
	}
	bd = Fn2866(m, X, 19619052)
	a = m.M
	if bd != 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, be, 16899825)
	a = m.M
	i = -1
c:
	m.G0 = w + 16
	if i < 0 {
		b = u
		goto a
	}
	L = 0
	N = Fn2882(m, L, 19859096, L, l0, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+16))) = N
	bl = m.G0
	x = bl - 16
	m.G0 = x
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aa == 19619052 {
		goto o
	}
	bm = Fn2866(m, aa, 19619052)
	a = m.M
	if bm != 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bn, 16899825)
	a = m.M
	j = -1
d:
	m.G0 = x + 16
	if j < 0 {
		b = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 131072
	bu = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	if z == bu {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31]))) = bw + -1
	Fn2386(m, z)
	a = m.M
	d = z
u:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	O = d + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = O
	aj = d + -4
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | bx&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ae
	ak = af + 3824
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = by + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = O
	A = d
v:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = A
	bz = m.G0
	B = bz - 16
	m.G0 = B
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al == 19619052 {
		goto p
	}
	bA = Fn2866(m, al, 19619052)
	a = m.M
	if bA != 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bB, 16899825)
	a = m.M
	k = -1
e:
	m.G0 = B + 16
	if k < 0 {
		b = u
		goto a
	}
	ao = 0
	l = Fn1784(m, ao)
	a = m.M
	bI = Fn5134(m, l0, 16966303, l)
	a = m.M
	if l == ao {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto f
	}
	Fn2323(m, l)
	a = m.M
f:
	if bI == -1 {
		b = -1
		goto a
	}
	n = Fn1784(m, 1)
	a = m.M
	bJ = Fn5134(m, l0, 16965613, n)
	a = m.M
	if n == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	if bJ == -1 {
		b = -1
		goto a
	}
	o = Fn1784(m, 2)
	a = m.M
	bK = Fn5134(m, l0, 16974154, o)
	a = m.M
	if o == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto h
	}
	Fn2323(m, o)
	a = m.M
h:
	if bK == -1 {
		b = -1
		goto a
	}
	p = Fn1784(m, 3)
	a = m.M
	bL = Fn5134(m, l0, 16970624, p)
	a = m.M
	if p == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto i
	}
	Fn2323(m, p)
	a = m.M
i:
	if bL == -1 {
		b = -1
		goto a
	}
	q = Fn1784(m, 4)
	a = m.M
	bM = Fn5134(m, l0, 16956189, q)
	a = m.M
	if q == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto j
	}
	Fn2323(m, q)
	a = m.M
j:
	if bM == -1 {
		b = -1
		goto a
	}
	C = -1
	r = Fn1784(m, 5)
	a = m.M
	bN = Fn5134(m, l0, 16965201, r)
	a = m.M
	if r == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto k
	}
	Fn2323(m, r)
	a = m.M
k:
	if bN == -1 {
		b = C
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	aB = 1
	bP = m.G0
	s = bP - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	bQ = 0
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
	if E == bQ {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[77]))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78]))) = bS + -1
	Fn2386(m, E)
	a = m.M
	e = E
x:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	aD = aB
	P = e + 16
	aE = 0
y:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aF + 4
	aG = 1
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aE&aG != 0 {
		Q = aG
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+85))))
	Q = int32(uint32(bU&64) >> 6)
z:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
A:
	*(*int32)(unsafe.Add(a, uint32(P))) = F
	aI = aD + -1
	if aI != 0 {
		aD = aI
		P = P + 4
		aE = Q
		goto y
	}
	if Q == 0 {
		f = e
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	R = e + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = R
	aN = e + -4
	bV = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bV&3
	aO = aJ + 3824
	bW = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bW + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = R
	f = e
q:
	m.G0 = s + 16
	if f == 0 {
		b = C
		goto a
	}
	aP = 0
	aQ = Fn2882(m, aP, 19859116, aP, l0, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		g = aQ
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	Fn2323(m, f)
	a = m.M
C:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bX
B:
	if g == 0 {
		b = C
		goto a
	}
	bY = Fn2836(m, g)
	a = m.M
	if bY != 0 {
		goto r
	}
	bZ = Fn2928(m, g)
	a = m.M
	if 0 <= bZ {
		goto r
	}
	aT = -1
D:
	if aT != 0 {
		b = C
		goto a
	}
	aU = 16889865
	aV = Fn9540(m, aU)
	a = m.M
	if -1 < aV {
		goto E
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b3, 16876201)
	a = m.M
	S = b2
F:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = S
	if S != 0 {
		goto G
	}
	aY = -1
H:
	b = aY
a:
	m.G0 = t + 16
	return b
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = a2
	goto s
m:
	if I != 0 {
		goto I
	}
	V = -1
	a6 = Fn4469(m)
	a = m.M
	if a6 != 0 {
		h = V
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a7, 16965334)
	a = m.M
	h = V
	goto b
I:
	W = Fn2277(m, l0)
	a = m.M
	if W == 0 {
		a8 = *(*int32)(unsafe.Add(a, _consts[8]))
		a9 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(v))) = a9
		ba = Fn4454(m, a8, 16940840, v)
		a = m.M
		h = -1
		goto b
	}
	bb = Fn2031(m, W, 16795825, I)
	a = m.M
	h = bb
	goto b
n:
	if K != 0 {
		goto J
	}
	Y = -1
	bf = Fn4469(m)
	a = m.M
	if bf != 0 {
		i = Y
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bg, 16965334)
	a = m.M
	i = Y
	goto c
J:
	Z = Fn2277(m, l0)
	a = m.M
	if Z == 0 {
		bh = *(*int32)(unsafe.Add(a, _consts[8]))
		bi = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(w))) = bi
		bj = Fn4454(m, bh, 16940840, w)
		a = m.M
		i = -1
		goto c
	}
	bk = Fn2031(m, Z, 16847552, K)
	a = m.M
	i = bk
	goto c
o:
	if N != 0 {
		goto K
	}
	ab = -1
	bo = Fn4469(m)
	a = m.M
	if bo != 0 {
		j = ab
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bp, 16965334)
	a = m.M
	j = ab
	goto d
K:
	ac = Fn2277(m, l0)
	a = m.M
	if ac == 0 {
		bq = *(*int32)(unsafe.Add(a, _consts[8]))
		br = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = br
		bs = Fn4454(m, bq, 16940840, x)
		a = m.M
		j = -1
		goto d
	}
	bt = Fn2031(m, ac, 16841258, N)
	a = m.M
	j = bt
	goto d
t:
	ad = Fn4588(m, 19611248)
	a = m.M
	if ad != 0 {
		d = ad
		goto u
	}
	Fn1928(m, 19614452)
	a = m.M
	A = 0
	goto v
p:
	if A != 0 {
		goto L
	}
	am = -1
	bC = Fn4469(m)
	a = m.M
	if bC != 0 {
		k = am
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bD, 16965334)
	a = m.M
	k = am
	goto e
L:
	an = Fn2277(m, l0)
	a = m.M
	if an == 0 {
		bE = *(*int32)(unsafe.Add(a, _consts[8]))
		bF = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(B))) = bF
		bG = Fn4454(m, bE, 16940840, B)
		a = m.M
		k = -1
		goto e
	}
	bH = Fn2031(m, an, 16806022, A)
	a = m.M
	k = bH
	goto e
M:
	f = 0
	goto q
w:
	aC = Fn4590(m, 19637168, aB)
	a = m.M
	if aC != 0 {
		e = aC
		goto x
	}
	goto M
r:
	b0 = Fn2857(m, g)
	a = m.M
	b1 = Fn5134(m, l0, b0, g)
	a = m.M
	aT = b1
	goto D
E:
	G = 0
	aW = Fn3308(m, aU, aV, 1, G, G)
	a = m.M
	if aW == G {
		aX = G
		goto N
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[9]))
	b6 = Fn3312(m, b5, aW, b4)
	a = m.M
	aX = b6
N:
	S = aX
	goto F
G:
	aY = 0
	goto H
}
func Fn6284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bd = Fn4493(m)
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
	bE = Fn817(m, n+12, bD)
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
	p = Fn903(m, bF, o)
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
	Fn2323(m, o)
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
	Fn2323(m, p)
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
	bH = Fn903(m, bG, l5)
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
	Fn2323(m, g)
	a = m.M
q:
	a1 = l0 + 32
	v = *(*int32)(unsafe.Add(a, uint32(a1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if -1 < i {
		goto G
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cE, 16883995)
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
	Fn2323(m, v)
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
	cx = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cx, 16883995)
	a = m.M
	b = cw
e:
	if b == 0 {
		k = l
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	H = Fn903(m, cC, b)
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
	Fn2323(m, b)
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
	ca = Fn4493(m)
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
	bL = Fn4493(m)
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
	bf = Fn817(m, l0+32, P)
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
	bN = Fn817(m, l0+32, aq)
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
	cc = Fn817(m, l0+32, aI)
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
		b = cy*24 + 19690980
		goto e
	}
ab:
	if l4 == 0 {
		b = 19690960
		goto e
	}
	if !(uint32(l4) < 2147483631) {
		cz = 0
		cA = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, cA, 16905618)
		a = m.M
		b = cz
		goto e
	}
	f = Fn2589(m, l4+17)
	a = m.M
	if f == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aV + 1
ad:
	Fn2386(m, f)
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
	aW = Fn4493(m)
	a = m.M
	if aW != 0 {
		q = aW
		goto ae
	}
	G = 0
	goto i
G:
	if i == 0 {
		j = 19690960
		goto h
	}
	if !(uint32(i) < 2147483631) {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, cG, 16905618)
		a = m.M
		j = cF
		goto h
	}
	h = Fn2589(m, i+17)
	a = m.M
	if h == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	a2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < a2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = a2 + 1
ag:
	Fn2386(m, h)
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
	a3 = Fn4493(m)
	a = m.M
	if a3 != 0 {
		a4 = a3
		goto ah
	}
	a5 = 0
	goto ai
}
func Fn6298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, Q, u, l, R, n, h, S, v, T, w, U, V, W, x int32
	var X, Y, c, Z, i, y, aa, z, ab, A, ac, b, B, ad, ae, af int32
	var C, o, ag, p, j, ah, D, ai, E, aj, ak, al, F, am, an, d int32
	var ao, G, H, ap, q, I, J, f, K, L, k, aq, N, r, s, ar int32
	var O, t, as, at, g int32
	_ = at
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	u = l1 + 92
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	if Q-l < l2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = l + l2
	R = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	i = R + l
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l2 == 1 {
		b = y
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	z = aa<<8 | y
	if l2 == 2 {
		b = z
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	A = ab<<16 | z
	if l2 == 3 {
		b = A
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	b = ac<<24 | A
d:
	B = -1
	if B < b {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, ad, 16787704)
	a = m.M
	g = B
c:
	m.G0 = e + 16
	return g
h:
	n = e + 12
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if h <= l2^2147483647 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, S, 17013340)
	a = m.M
	c = -1
a:
	if !(0 <= c) {
		g = -1
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = Z
	goto i
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if v < 0 {
		goto f
	}
	if v <= h {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, T, 16897631)
	a = m.M
	c = -1
	goto a
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if V != 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, W, 16927231)
	a = m.M
	c = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	w = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = w
	if w-h < l2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = h + l2
	U = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(n))) = U + h
	c = l2
	goto a
m:
	x = Fn6311(m, l0, l1, l2)
	a = m.M
	if !(0 <= x) {
		c = -1
		goto a
	}
	if !(uint32(l2) <= uint32(x)) {
		X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, X, 16927231)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l2
	Y = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	c = l2
	goto a
j:
	if b != 0 {
		goto n
	}
	ae = Fn1784(m, 0)
	a = m.M
	q = ae
o:
	I = -1
	if q == 0 {
		g = I
		goto c
	}
	J = 8
	f = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = *(*int32)(unsafe.Add(a, uint32(f+12)))
	L = f + J
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if k != aq {
		O = K
		t = k
		goto p
	}
	N = int32(uint32(k)>>3) + 6
	if uint32(k^2147483647) < uint32(N) {
		goto e
	}
	r = N + k
	if 536870911 < uint32(r) {
		goto e
	}
	s = Fn2581(m, K, r<<2)
	a = m.M
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = r
	*(*int32)(unsafe.Add(a, uint32(f+12))) = s
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	O = s
	t = ar
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(O+t<<2))) = q
	g = 0
	goto c
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	C = l1 + 92
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	if af-o < b {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = o + b
	ag = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	G = ag + o
r:
	H = 1
	ap = Fn1802(m, G, b, H, H)
	a = m.M
	q = ap
	goto o
q:
	p = e + 8
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if j <= b^2147483647 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, ah, 17013340)
	a = m.M
	d = -1
b:
	if !(0 <= d) {
		g = -1
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = ao
	goto r
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if D < 0 {
		goto g
	}
	if D <= j {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, ai, 16897631)
	a = m.M
	d = -1
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ak != 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, al, 16927231)
	a = m.M
	d = -1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = E
	if E-j < b {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = j + b
	aj = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + j
	d = b
	goto b
u:
	F = Fn6311(m, l0, l1, b)
	a = m.M
	if !(0 <= F) {
		d = -1
		goto b
	}
	if !(uint32(b) <= uint32(F)) {
		am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, am, 16927231)
		a = m.M
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b
	an = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	d = b
	goto b
e:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	at = Fn1228(m, as)
	a = m.M
	g = I
	goto c
}
func Fn6303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = 16782541
i:
	Fn4467(m, aa, x)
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
	y = 16782541
l:
	Fn4467(m, ad, y)
	a = m.M
	return -1
h:
	x = 16921148
	goto i
j:
	if l2 != 0 {
		goto m
	}
	b = 19731580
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
	u = Fn2581(m, W, t<<2)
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
	y = 16921148
	goto l
b:
	return -1
m:
	if !(-1 < l2) {
		Fn4503(m, 16937735, 40)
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if k == af {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))) = ai + -1
	Fn2386(m, k)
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
	A = Fn4493(m)
	a = m.M
	if A != 0 {
		g = A
		goto t
	}
	goto f
e:
	z = Fn4590(m, 19637168, l2)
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
	at = Fn1228(m, as)
	a = m.M
	goto b
	goto b
}
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, d, l, n, B, C, aj, ak, al, D, E, b, o, p, am, e int32
	var q, an, ao, ap, F, G, f, aq, H, I, ar, J, as, K, L, at int32
	var N, O, P, au, g, Q, R, S, h, i, r, s, T, U, t, V int32
	var W, av, u, aw, v, w, ax, ay, az, j, x, y, aA, aB, aC, X int32
	var Y, aD, z, Z, aE, aa, k, ab, ac, ad, ae, aF, A, af, ag, ah int32
	var c int32
	_ = at
	ai = m.G0
	d = ai - 16
	m.G0 = d
	if l1 != 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	n = 1
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		c = n
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		c = n
		goto a
	}
	Fn2323(m, l)
	a = m.M
	c = n
a:
	m.G0 = d + 16
	return c
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&8 == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	D = Fn3342(m, l1+16, al, 16895008)
	a = m.M
	if D != 0 {
		b = D
		goto c
	}
	c = 0
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = d + 12
	am = m.G0
	e = am - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if q == 19614240 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if an&536870912 != 0 {
		goto d
	}
	ao = Fn2866(m, q, 19614240)
	a = m.M
	if ao != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	r = -1
g:
	m.G0 = e + 16
	if -1 < r {
		goto o
	}
	s = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		c = s
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U == 0 {
		ah = s
		goto h
	}
	c = s
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		b = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto c
h:
	Fn2323(m, b)
	a = m.M
	c = ah
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		u = t
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		u = t
		goto i
	}
	Fn2323(m, b)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = av
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	c = 131072
	goto a
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ap != 19646544 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if F != -1 {
		P = F
		goto j
	}
q:
	G = Fn2347(m, b)
	a = m.M
	if G != -1 {
		P = G
		goto j
	}
	f = Fn4477(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if aq == H {
		goto r
	}
	Fn4456(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	r = -1
	goto g
j:
	au = Fn1934(m, o, b, P, e+12)
	a = m.M
	if au != -3 {
		goto s
	}
	h = 0
	i = -1
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	r = i
	goto g
r:
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if I != 19614240 {
		goto t
	}
	K = 17017318
	L = H
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	at = Fn4454(m, L, K, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
	goto e
t:
	ar = Fn2866(m, I, 19614240)
	a = m.M
	if ar != 0 {
		goto v
	}
	J = 17017359
w:
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	K = J
	L = as
	goto u
v:
	J = 17017318
	goto w
s:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		Q = 0
		h = Q
		i = Q
		goto f
	}
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		h = g
		i = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	h = g
	i = R
	goto f
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = Fn903(m, aw, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	if v == 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ax < 100 {
		j = v
		x = w
		goto y
	}
	Fn1976(m, w)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = az
	x = ay
y:
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if aA&32 != 0 {
		goto z
	}
	if y == 19614240 {
		goto A
	}
	aB = Fn2866(m, y, 19614240)
	a = m.M
	if aB == 0 {
		goto B
	}
A:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aC, 16789825)
	a = m.M
	z = -1
k:
	if z != -1 {
		goto b
	}
	Z = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = aE + 88
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	if k == Z {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF
	c = 131072
	goto a
x:
	A = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		c = A
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		c = A
		goto a
	}
	ah = A
	goto h
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 1
C:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
D:
	aD = Fn1946(m, x, b, j)
	a = m.M
	z = aD
	goto k
B:
	Fn4503(m, 16937485, 2799)
	a = m.M
	z = -1
	goto k
}
func Fn6512(m *base.Module, l0 int32) int32 {
	a := m.M
	var a4, r, a5, e, a6, G, A, a7, b, l, H, a8, X, Y, a9, ba int32
	var bb, bc, Z, aa, I, bd, ab, ac, be, bf, bg, bh, B, ad, ae, bi int32
	var bj, bk, n, J, bl, af, ag, bm, bn, ah, bo, bp, bq, c, ai, br int32
	var bs, C, bt, D, aj, bu, bv, ak, bw, bx, al, by, bz, bA, bB, s int32
	var K, g, t, am, an, L, u, N, ao, ap, o, aq, ar, as, at, au int32
	var h, O, i, v, av, aw, P, w, Q, ax, ay, p, az, aA, aB, aC int32
	var aD, j, x, bC, aE, aF, R, bD, aG, aH, aI, bE, E, F, bF, bG int32
	var aJ, f, aK, aL, aM, aN, aO, S, aP, bH, aQ, bI, T, U, k, y int32
	var aR, aS, V, z, W, aT, aU, q, aV, aW, aX, aY, aZ, d, a0, a1 int32
	var a2, a3 int32
	_, _, _, _, _, _ = bb, bh, bk, bl, bp, bA
	a4 = *(*int32)(unsafe.Add(a, _consts[124]))
	if a4 != 0 {
		goto w
	}
	r = 16967149
	a5 = m.G0
	e = a5 - 48
	m.G0 = e
	a6 = Fn9540(m, r)
	a = m.M
	G = a6 + 1
	A = Fn2579(m, G)
	a = m.M
	if A != 0 {
		goto x
	}
	a7 = Fn4493(m)
	a = m.M
	J = a7
y:
	m.G0 = e + 48
	if J == 0 {
		goto z
	}
	bl = 0
	af = *(*int32)(unsafe.Add(a, _consts[124]))
	if af != 0 {
		goto A
	}
	ag = J
B:
	*(*int32)(unsafe.Add(a, _consts[124])) = ag
z:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[124]))
	if bn == bm {
		goto a
	}
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ah == 19619052 {
		goto k
	}
	bo = Fn2866(m, ah, 19619052)
	a = m.M
	if bo != 0 {
		goto k
	}
	bp = Fn4492(m)
	a = m.M
	c = 0
C:
	ai = 0
	br = *(*int32)(unsafe.Add(a, _consts[124]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+16)))
	C = Fn2882(m, ai, 19866676, ai, l0, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto a
	}
	bt = m.G0
	D = bt - 16
	m.G0 = D
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aj == 19619052 {
		goto l
	}
	bu = Fn2866(m, aj, 19619052)
	a = m.M
	if bu != 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bv, 16899825)
	a = m.M
	s = -1
f:
	m.G0 = D + 16
	if s < 0 {
		goto a
	}
	K = 0
	g = Fn3310(m, 16874712)
	a = m.M
	if g == K {
		h = K
		goto b
	}
	t = Fn3310(m, 16901862)
	a = m.M
	if t != 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		h = K
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	L = 0
	if an == L {
		au = L
		goto m
	}
	h = L
b:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	if h == 0 {
		goto a
	}
	O = 0
	i = Fn3310(m, 16851754)
	a = m.M
	if i == O {
		j = O
		goto c
	}
	v = Fn3310(m, 16865454)
	a = m.M
	if v != 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		j = O
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	P = 0
	if aw == P {
		aD = P
		goto n
	}
	j = P
c:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	if j == 0 {
		goto a
	}
	x = Fn3310(m, 16853455)
	a = m.M
	if x != 0 {
		goto F
	}
	R = 0
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = R
	if R == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bD != 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < aG {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = aG + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 19619644
	aH = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < aH {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = aH + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 19619644
	aI = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < aI {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = aI + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 19619644
H:
	bE = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[30])))
	if F == bE {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[30]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31]))) = bG + -1
	Fn2386(m, F)
	a = m.M
	f = F
M:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+3836)))
	aN = aM + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = f + -8
	*(*int32)(unsafe.Add(a, uint32(aO))) = S
	aP = f + -4
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO | bH&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aK
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aK
	aQ = aL + 3824
	bI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bI + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN))) = S
	T = f
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = T
	if T == 0 {
		goto a
	}
	U = 0
	k = Fn3310(m, 16882281)
	a = m.M
	if k == U {
		d = U
		goto d
	}
	y = Fn3310(m, 16779461)
	a = m.M
	if y != 0 {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		d = U
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	V = 0
	if aS == V {
		aZ = V
		goto o
	}
	d = V
d:
	if d != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
a:
	a3 = -1
Q:
	return a3
x:
	if G == 0 {
		goto R
	}
	base.MemoryCopy(m, A, r, G)
R:
	b = 0
	l = A
S:
	if l == 0 {
		goto T
	}
	H = Fn9532(m, l, 46)
	a = m.M
	if H != 0 {
		goto U
	}
	X = 0
V:
	if b != 0 {
		goto W
	}
	Y = Fn4798(m, l)
	a = m.M
	if Y != 0 {
		I = Y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[80]))
	bb = Fn4454(m, ba, 17031252, e+32)
	a = m.M
	n = a9
e:
	Fn2582(m, A)
	a = m.M
	J = n
	goto y
T:
	if b == 0 {
		goto X
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bd != 19576388 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ab == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ac == 0 {
		goto g
	}
	be = Fn9534(m, ac, r)
	a = m.M
	if be == 0 {
		B = ab
		goto Y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[20]))
	bh = Fn4454(m, bg, 16923141, e+16)
	a = m.M
	B = bf
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		n = B
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		n = B
		goto e
	}
	Fn2323(m, b)
	a = m.M
	n = B
	goto e
Z:
	n = 0
	goto e
U:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a8)
	X = H + 1
	goto V
p:
	if I != 0 {
		b = I
		l = X
		goto S
	}
	goto Z
W:
	bc = Fn2348(m, b, l)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto q
	}
	Fn2323(m, b)
	a = m.M
q:
	I = bc
	goto p
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	bk = Fn4454(m, bj, 16923141, e)
	a = m.M
	n = bi
	goto e
A:
	ag = af
	goto B
k:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = bq
	goto C
l:
	if C != 0 {
		goto aa
	}
	ak = -1
	bw = Fn4469(m)
	a = m.M
	if bw != 0 {
		s = ak
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bx, 16965334)
	a = m.M
	s = ak
	goto f
aa:
	al = Fn2277(m, l0)
	a = m.M
	if al == 0 {
		by = *(*int32)(unsafe.Add(a, _consts[8]))
		bz = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(D))) = bz
		bA = Fn4454(m, by, 16940840, D)
		a = m.M
		s = -1
		goto f
	}
	bB = Fn2031(m, al, 16851964, C)
	a = m.M
	s = bB
	goto f
m:
	Fn2323(m, g)
	a = m.M
	h = au
	goto b
D:
	u = Fn4799(m, g)
	a = m.M
	if u != 0 {
		goto ab
	}
	o = 0
h:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto r
	}
	Fn2323(m, t)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		h = o
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		h = o
		goto b
	}
	au = o
	goto m
ab:
	N = Fn2349(m, u, t)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		o = N
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		o = N
		goto h
	}
	Fn2323(m, u)
	a = m.M
	o = N
	goto h
n:
	Fn2323(m, i)
	a = m.M
	j = aD
	goto c
E:
	w = Fn4799(m, i)
	a = m.M
	if w != 0 {
		goto ac
	}
	p = 0
i:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto s
	}
	Fn2323(m, v)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		j = p
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		j = p
		goto c
	}
	aD = p
	goto n
ac:
	Q = Fn2349(m, w, v)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		p = Q
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		p = Q
		goto i
	}
	Fn2323(m, w)
	a = m.M
	p = Q
	goto i
F:
	bC = Fn4799(m, x)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto t
	}
	Fn2323(m, x)
	a = m.M
t:
	R = bC
	goto G
L:
	aJ = Fn4588(m, 19611248)
	a = m.M
	if aJ != 0 {
		f = aJ
		goto M
	}
	Fn1928(m, 19614452)
	a = m.M
	T = 0
	goto N
P:
	a0 = Fn888(m, d)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto u
	}
	Fn2323(m, d)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a0
	if a0 != 0 {
		a3 = 0
		goto Q
	}
	goto a
o:
	Fn2323(m, k)
	a = m.M
	d = aZ
	goto d
O:
	z = Fn4799(m, k)
	a = m.M
	if z != 0 {
		goto ad
	}
	q = 0
j:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto v
	}
	Fn2323(m, y)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		d = q
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		d = q
		goto d
	}
	aZ = q
	goto o
ad:
	W = Fn2349(m, z, y)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		q = W
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		q = W
		goto j
	}
	Fn2323(m, z)
	a = m.M
	q = W
	goto j
}
func Fn6654(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn519(m, b)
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
	if H == 19619052 {
		goto e
	}
	aw = Fn2866(m, H, 19619052)
	a = m.M
	if aw != 0 {
		goto e
	}
	ax = Fn4492(m)
	a = m.M
	n = 0
p:
	if n == 0 {
		e = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn4467(m, az, 16888798)
	a = m.M
	e = d
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP == 0 {
		goto q
	}
	Fn519(m, b)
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
	Fn4467(m, ao, 16808561)
	a = m.M
	f = an
	goto b
r:
	F = 0
	ar = Fn524(m, l1, b, F)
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
	av = Fn4454(m, au, 17025393, h)
	a = m.M
	f = F
	goto b
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = aA & 63
	K = J ^ 32
	c = Fn774(m, K, 0)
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
	if S == 19619052 {
		goto h
	}
	aD = Fn2866(m, S, 19619052)
	a = m.M
	if aD != 0 {
		goto h
	}
	aE = Fn4492(m)
	a = m.M
	t = 0
A:
	if t == 0 {
		goto i
	}
	af = t
	ag = 16848076
B:
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	Fn4467(m, aM, ag)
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
	Fn2323(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	if aN != 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125]))) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126]))) = c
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
	if ac == 19619052 {
		goto m
	}
	aH = Fn2866(m, ac, 19619052)
	a = m.M
	if aH != 0 {
		goto m
	}
	aI = Fn4492(m)
	a = m.M
	B = 0
G:
	if B == 0 {
		goto i
	}
	af = B
	ag = 16907327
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
	aL = Fn776(m, c, aK)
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
	Fn2582(m, c)
	a = m.M
	goto j
}
func Fn6764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, H, I, J, K, L, p, N, q, O, P, r, Q, R, S int32
	var T, U, l, c, n, s, V, t, u, v, W, X, Y, j, Z, w int32
	var x, g, e, aa, y, d, o, z, ab, A, B, C, ac, ad, ae, k int32
	var af, D, E, h, f, ag, F, i int32
	_, _, _, _, _, _, _, _, _, _ = V, X, Y, Z, aa, ab, ad, ae, af, ag
	G = m.G0
	b = G - 48
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&16 == 0 {
		goto f
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, K, 16880272)
	a = m.M
	i = J
a:
	m.G0 = b + 48
	return i
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(L+80)))
	if p != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, P, 16928316)
		a = m.M
		i = O
		goto a
	}
	r = 0
	Q = Fn524(m, l1, b+4, r)
	a = m.M
	if Q == -1 {
		i = r
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R < 2 {
		goto i
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, T, 16863129)
	a = m.M
	Fn519(m, b+4)
	a = m.M
	i = S
	goto a
g:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	q = base.B2i32(N != 0)
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U < 2049 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, l)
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
		V = Fn5057(m, c, -1, 1)
		a = m.M
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if W != 1 {
		goto m
	}
	X = Fn8834(m, t, v, u)
	a = m.M
n:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.B2i32(j == 1)
	if j == 1 {
		goto o
	}
	w = j
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	if j == 1 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x&1 == 0 {
		goto d
	}
	g = x
q:
	if g&2 == 0 {
		goto r
	}
	Fn5157(m, c, 1905, c)
	a = m.M
c:
	if l != 0 {
		goto s
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn519(m, b+4)
	a = m.M
	i = 19619644
	goto a
j:
	d = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		goto t
	}
	z = 1
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if o != 0 {
		ab = Fn5057(m, d, -1, 1)
		a = m.M
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ac != 1 {
		goto v
	}
	ad = Fn8834(m, A, C, B)
	a = m.M
w:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	af = base.B2i32(k == 1)
	if k == 1 {
		goto x
	}
	D = k
y:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	if k == 1 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E&1 == 0 {
		goto e
	}
	h = E
z:
	if h&2 == 0 {
		goto A
	}
	Fn5157(m, d, 1905, d)
	a = m.M
B:
	goto b
k:
	s = n
	goto l
m:
	Y = Fn8821(m, t, v, u)
	a = m.M
	goto n
o:
	w = 0
	goto p
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto d
r:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aa = base.B2i32(e == g&255)
	if e == g&255 {
		goto D
	}
	y = e
E:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto q
	}
	goto C
D:
	y = 0
	goto E
s:
	Fn5299(m, l)
	a = m.M
	goto b
t:
	z = o
	goto u
v:
	ae = Fn8821(m, A, C, B)
	a = m.M
	goto w
x:
	D = 0
	goto y
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto e
A:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ag = base.B2i32(f == h&255)
	if f == h&255 {
		goto G
	}
	F = f
H:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	if f == h&255 {
		goto B
	}
	if f&1 != 0 {
		h = f
		goto z
	}
	goto F
G:
	F = 0
	goto H
}
func Fn6947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, W, j, r, X, t, Y, Z, aa, ab, ac, u, v, w, b, ad int32
	var g, x, ae, d, af, s, y, ag, ah, ai, aj, ak, al, z, A, B int32
	var C, am, an, k, l, D, E, e, F, n, G, H, I, J, c, ao int32
	var o, K, L, h, ap, p, N, O, P, Q, i, R, S, T, U, V int32
	var f int32
	_ = ak
	q = l0 + 24
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if W == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if r != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+52)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(j+20)))
	Z = Fn6951(m, X, t, q, t+12, Y)
	a = m.M
	u = Z
j:
	v = 0
	if u < v {
		f = v
		goto a
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if w == 0 {
		goto k
	}
	b = Fn903(m, w, l1)
	a = m.M
	if b != 0 {
		goto l
	}
	return 0
a:
	return f
i:
	aa = *(*int32)(unsafe.Add(a, uint32(j+52)))
	ab = *(*int32)(unsafe.Add(a, uint32(j+24)))
	ac = Fn6951(m, aa, r, q, r+16, ab)
	a = m.M
	u = ac
	goto j
e:
	Fn2323(m, U)
	a = m.M
	f = V
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R <= 1073741823 {
		goto m
	}
	return 0
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ao == 0 {
		f = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if o == 0 {
		f = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
o:
	h = Fn2800(m, o, c)
	a = m.M
	if h == 0 {
		i = c
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = Fn903(m, ap, h)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	if p == 0 {
		i = c
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		f = c
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q == 0 {
		U = p
		V = c
		goto e
	}
	f = c
	goto a
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < J {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + 1
p:
	c = l1
	goto b
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+76))))
	if ad == 0 {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == 19619644 {
		c = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	ae = m.G0
	d = ae - 16
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, uint32(g+4)))
	s = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if af != s {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if y == s {
		goto g
	}
	ag = Fn2866(m, y, s)
	a = m.M
	if ag != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn4454(m, aj, 17031177, d)
	a = m.M
	e = -1
c:
	m.G0 = d + 16
	if e < 0 {
		i = b
		goto d
	}
	F = l0 + 20
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
r:
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	if n == 0 {
		c = b
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		c = b
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		c = b
		goto b
	}
	Fn2323(m, n)
	a = m.M
	c = b
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(x+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	k = 0
	l = Fn920(m, an, d+8, -2147483646, k)
	a = m.M
	if l != 0 {
		goto s
	}
	e = -1
	goto c
g:
	al = Fn6926(m, g, 1)
	a = m.M
	if !(0 <= al) {
		e = -1
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(g+20)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	am = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(am+C<<2))) = b
	e = 0
	goto c
s:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		e = k
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		e = k
		goto c
	}
	Fn2323(m, l)
	a = m.M
	e = k
	goto c
m:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	T = 0
	if S != 0 {
		f = T
		goto a
	}
	U = i
	V = T
	goto e
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a1, f, a2, y, l, Y, z, Z, e, a3, A, a4, t, a5, aa, ab int32
	var a6, a7, a8, a9, ba, B, bb, ac, n, C, ad, bc, b, j, bd, be int32
	var bf, D, bg, bh, bi, E, ae, bj, bk, bl, F, bm, bn, bo, G, H int32
	var af, I, bp, ag, bq, J, ah, ai, aj, ak, al, K, o, am, L, an int32
	var ao, ap, aq, ar, N, p, as, O, at, au, av, aw, ax, P, q, ay int32
	var Q, az, aA, aB, aC, aD, R, r, aE, c, S, T, aF, aG, aH, aI int32
	var aJ, br, d, u, aK, bs, bt, bu, aL, bv, s, bw, aM, U, v, bx int32
	var aN, by, aO, V, w, bz, aP, x, bA, aQ, g, aR, W, X, aS, bB int32
	var bC, h, aT, k, aU, aV, aW, aX, aY, aZ, a0, i int32
	_ = a9
	a1 = m.G0
	f = a1 - 32
	m.G0 = f
	if l4 == 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	y = a2 + l3
j:
	l = 0
	Y = Fn4625(m, l2, l3, l, l4, 19880432, 1, 2, l, l, f+24)
	a = m.M
	if Y == l {
		i = l
		goto c
	}
	z = Y
	Z = y
w:
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z == 1 {
		A = 19619644
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = a3
x:
	a4 = m.G0
	t = a4 - 16
	m.G0 = t
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if a5&2 != 0 {
		goto y
	}
	ab = 16893528
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = Fn4454(m, a8, ab, t)
	a = m.M
	B = a7
A:
	m.G0 = t + 16
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(bb+84)))
	if ac&268435456 == 0 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	C = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if C&32 == 0 {
		goto C
	}
	if C&64 != 0 {
		goto D
	}
	ad = 28
E:
	b = e + ad
F:
	j = int32(uint32(C)>>2) & 7
	if n < 3 {
		goto G
	}
	switch j + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	D = bf
k:
	if D != 123 {
		goto h
	}
	switch j + -1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = bi
l:
	ae = 1
	if E == 125 {
		c = ae
		goto a
	}
	switch j + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = bl
m:
	if F != 42 {
		goto h
	}
	switch j + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+8)))
	G = bo
n:
	if G == 125 {
		c = ae
		goto a
	}
h:
	switch j + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	O = b
	at = n
	au = 1
R:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	switch aw + -123 {
	case 0:
		q = av
		goto d
	default:
	case 2:
		goto S
	}
	if au == 0 {
		q = av
		goto d
	}
	ax = aw + -42
	if 50 <= uint32(ax) {
		q = 1
		goto d
	}
	P = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(ax))%64)))&P != 0 {
		c = P
		goto a
	}
	q = P
d:
	ay = at + -1
	if ay != 0 {
		O = O + 4
		at = ay
		au = q
		goto R
	}
	c = 0
a:
	S = c
o:
	if A != 19619644 {
		goto p
	}
	if S != 0 {
		goto p
	}
	T = 19619644
	aF = l0 + 20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		i = T
		goto c
	}
	aR = -1
	W = aG
	X = 0
T:
	aS = aR + 1
	bB = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if bB <= aS {
		i = T
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(W+12)))
	h = *(*int32)(unsafe.Add(a, uint32(bC+X)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
U:
	k = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
V:
	aV = Fn2344(m, k, e, 2)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto q
	}
	Fn2323(m, k)
	a = m.M
q:
	if aV <= 0 {
		goto W
	}
	i = h
c:
	m.G0 = f + 32
	return i
v:
	if l2 == 0 {
		y = l3
		goto j
	}
	if 2 <= uint32(l3+-1) {
		y = l3
		goto j
	}
	z = l2
	Z = l3
	goto w
X:
	ba = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	B = ba
	goto A
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if aa != 0 {
		goto X
	}
	ab = 16899772
	goto z
B:
	H = 1
	if ac&134217728 == 0 {
		c = H
		goto a
	}
	af = e + 16
	I = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if I < 3 {
		goto Y
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bp != 123 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if ag == 125 {
		c = H
		goto a
	}
	if ag != 42 {
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	if bq == 125 {
		c = H
		goto a
	}
i:
	J = af
	ah = 1
	ai = I
Z:
	aj = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch ak + -123 {
	case 0:
		o = aj
		goto e
	default:
	case 2:
		goto aa
	}
	if ah == 0 {
		o = aj
		goto e
	}
	al = ak + -42
	if 50 <= uint32(al&255) {
		o = 1
		goto e
	}
	K = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(al)&255)%64)))&K != 0 {
		c = K
		goto a
	}
	o = K
e:
	am = ai + -1
	if am != 0 {
		J = J + 1
		ah = o
		ai = am
		goto Z
	}
	c = 0
	goto a
C:
	bc = *(*int32)(unsafe.Add(a, uint32(e+28)))
	b = bc
	goto F
D:
	ad = 20
	goto E
G:
	if 1 <= n {
		goto h
	}
	S = 0
	goto o
I:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	D = be
	goto k
H:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	D = bd
	goto k
K:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	E = bh
	goto l
J:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	E = bg
	goto l
M:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	F = bk
	goto m
L:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	F = bj
	goto m
O:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	G = bn
	goto n
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	G = bm
	goto n
Y:
	if 1 <= I {
		goto i
	}
	S = 0
	goto o
aa:
	o = 1
	goto e
Q:
	Q = b
	az = n
	aA = 1
ab:
	aB = 0
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	switch aC + -123 {
	case 0:
		r = aB
		goto f
	default:
	case 2:
		goto ac
	}
	if aA == 0 {
		r = aB
		goto f
	}
	aD = aC + -42
	if 50 <= uint32(aD&65535) {
		r = 1
		goto f
	}
	R = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aD)&65535)%64)))&R != 0 {
		c = R
		goto a
	}
	r = R
f:
	aE = az + -1
	if aE != 0 {
		Q = Q + 2
		az = aE
		aA = r
		goto ab
	}
	c = 0
	goto a
P:
	L = b
	an = n
	ao = j
ad:
	ap = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch aq + -123 {
	case 0:
		p = ap
		goto g
	default:
	case 2:
		goto ae
	}
	if ao == 0 {
		p = ap
		goto g
	}
	ar = aq + -42
	if 50 <= uint32(ar&255) {
		p = 1
		goto g
	}
	N = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(ar)&255)%64)))&N != 0 {
		c = N
		goto a
	}
	p = N
g:
	as = an + -1
	if as != 0 {
		L = L + 1
		an = as
		ao = p
		goto ad
	}
	c = 0
	goto a
ae:
	p = 1
	goto g
S:
	q = 1
	goto d
ac:
	r = 1
	goto f
p:
	aH = *(*int32)(unsafe.Add(a, uint32(B+32)))
	aI = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	br = m.G0
	d = br - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if aI == aJ {
		goto af
	}
	if aH != 0 {
		goto ag
	}
af:
	aK = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if aK == 0 {
		goto ah
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if bs != 0 {
		g = 0
		goto b
	}
ah:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, u, bu, 16896653)
	a = m.M
	g = bt
b:
	m.G0 = d + 16
	i = g
	goto c
ag:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI | aL
	bv = Fn2368(m, u, d+12, aH, d+8)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if -1 < bv {
		goto ai
	}
	if s&1 != 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto r
	}
	Fn2323(m, s)
	a = m.M
r:
	U = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v&1 != 0 {
		g = U
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	aN = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		g = U
		goto b
	}
	Fn2323(m, v)
	a = m.M
	g = U
	goto b
ai:
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	aO = -2
	V = Fn922(m, u, by&aO, s&aO, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&1 != 0 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto s
	}
	Fn2323(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x&1 != 0 {
		g = V
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		g = V
		goto b
	}
	Fn2323(m, x)
	a = m.M
	g = V
	goto b
t:
	i = 0
	goto c
W:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto u
	}
	Fn2323(m, h)
	a = m.M
u:
	if aV != 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if a0 == 0 {
		i = T
		goto c
	}
	aR = aS
	W = a0
	X = X + 4
	goto T
	goto t
}
func Fn7112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, k, c, d, B, T, U, C, V, W, e, n, X, Y, o, D int32
	var E, Z, f, aa, ab, ac, F, ad, p, q, ae, l, G, r, j, af int32
	var ag, H, ah, ai, g, s, aj, ak, t, I, u, J, v, al, w, K int32
	var am, L, h, an, ao, N, ap, aq, i, x, ar, as, y, O, z, A int32
	var at, P, Q, R, b int32
	if !(1 <= l3) {
		return 0
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = l3
	c = S
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = base.I32_extend8_s(d)
	if B < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(T) < uint32(d) {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	C = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < U-C {
		e = C
		goto b
	}
m:
	V = Fn3247(m, l4, 1, d)
	a = m.M
	if 0 <= V {
		goto n
	}
	D = -1
o:
	if D < 0 {
		goto p
	}
	z = 1
	A = -1
c:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = at + z
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	Q = 0
	R = k + A
	if Q < R {
		k = R
		c = P
		goto k
	}
	b = Q
a:
	return b
q:
	return -4
l:
	E = -2
	if k == 1 {
		b = E
		goto a
	}
	if B != -92 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if Z != 212 {
		goto d
	}
	if uint32(k) < 8 {
		b = E
		goto a
	}
	f = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if aa != 164 {
		b = f
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ab != 164 {
		b = f
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if ac != 164 {
		b = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if 29 < uint32((F+95)&255) {
		p = 127
		goto r
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[127]))))
	p = ad
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	if q != 212 {
		goto s
	}
	l = 0
e:
	if p == 127 {
		b = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if uint32((G+65)&255) < 21 {
		goto t
	}
	r = 127
u:
	if r == 127 {
		b = f
		goto a
	}
	if l == 127 {
		b = f
		goto a
	}
	j = p*588 + r*28 + l + 44032
	af = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(af) < uint32(j) {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	H = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ag-H {
		g = H
		goto f
	}
v:
	ah = Fn3247(m, l4, 1, j)
	a = m.M
	if 0 <= ah {
		goto w
	}
	I = -1
x:
	if I < 0 {
		goto y
	}
	z = 8
	A = -8
	goto c
p:
	return -4
b:
	n = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	X = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch X + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n+e<<2))) = d
	o = e
g:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = o + 1
	D = 0
	goto o
n:
	W = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = W
	goto b
A:
	*(*uint16)(unsafe.Add(a, uint32(n+e<<1))) = uint16(d)
	o = e
	goto g
z:
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(d)
	Y = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	o = Y
	goto g
d:
	u = d & 127 << 3
	J = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
	if J != 0 {
		goto B
	}
	return 1
s:
	if !(uint32((q+95)&255) <= 29) {
		l = 127
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))))
	l = ae
	goto e
t:
	r = (G + 65345) & 65535
	goto u
y:
	return -4
f:
	s = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aj + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s+g<<2))) = j
	t = g
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = t + 1
	I = 0
	goto x
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = ai
	goto f
D:
	*(*uint16)(unsafe.Add(a, uint32(s+g<<1))) = uint16(j)
	t = g
	goto h
C:
	*(*uint8)(unsafe.Add(a, uint32(s+g))) = uint8(j)
	ak = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	t = ak
	goto h
B:
	v = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	w = al ^ 128
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[130]))))
	if uint32(w) < uint32(K) {
		b = v
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[131]))))
	if uint32(am) < uint32(w) {
		b = v
		goto a
	}
	L = 1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(J+(w-K)<<(uint(L)%32)))))
	if h == 65534 {
		b = L
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(an) < uint32(h) {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	N = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ao-N {
		i = N
		goto i
	}
E:
	ap = Fn3247(m, l4, 1, h)
	a = m.M
	if 0 <= ap {
		goto F
	}
	O = -1
G:
	if O < 0 {
		goto q
	}
	z = 2
	A = -2
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ar + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(x+i<<2))) = h
	y = i
j:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = y + 1
	O = 0
	goto G
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	i = aq
	goto i
I:
	*(*uint16)(unsafe.Add(a, uint32(x+i<<1))) = uint16(h)
	y = i
	goto j
H:
	*(*uint8)(unsafe.Add(a, uint32(x+i))) = uint8(h)
	as = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	y = as
	goto j
}
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var p, d, e, B, C, D, b, E, f, i, q, j, r, F, s, g int32
	var G, t, H, I, J, K, h, L, u, N, O, v, P, w, k, Q int32
	var R, x, S, y, T, z, A, U, V, W, X, Y, l, n, Z, o int32
	var aa, c int32
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= p {
		goto c
	}
	d = l7
	e = p
e:
	switch l2 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3+e<<2)))
	b = D
d:
	if 127 < uint32(b) {
		goto h
	}
	if 1 <= d {
		goto i
	}
	return -1
a:
	return c
c:
	c = 0
	goto a
g:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))))
	b = C
	goto d
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	b = B
	goto d
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aa + n
	if o < l5 {
		d = d + l
		e = o
		goto e
	}
	goto c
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
	E = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(b)
	l = -1
	n = 1
	goto b
j:
	i = int32(uint32(b)>>5) & 134217720
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	if q == 0 {
		c = f
		goto a
	}
	j = b & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[133]))))
	if uint32(j) < uint32(r) {
		c = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[134]))))
	if uint32(F) < uint32(j) {
		c = f
		goto a
	}
	s = 1
	g = int32(*(*int16)(unsafe.Add(a, uint32(q+(j-r)<<(uint(s)%32)))))
	if g == -1 {
		c = s
		goto a
	}
	if !(g < 0) {
		G = *(*int32)(unsafe.Add(a, uint32(l6)))
		t = 128
		H = int32(uint32(g)>>8) | t
		*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
		I = *(*int32)(unsafe.Add(a, uint32(l6)))
		J = g | t
		*(*uint8)(unsafe.Add(a, uint32(I+1))) = uint8(J)
		l = -2
		n = 2
		goto b
	}
	if uint32(d) < 8 {
		c = -1
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	h = 164
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(h)
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = 1
	N = 212
	*(*uint8)(unsafe.Add(a, uint32(L+u))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l6)))
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(O+v))) = uint8(h)
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = 3
	k = b + -44032
	Q = base.I32_div_u_s(k, int32(588))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[135]))))
	*(*uint8)(unsafe.Add(a, uint32(P+w))) = uint8(R)
	x = 4
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	y = S + x
	*(*int32)(unsafe.Add(a, uint32(l6))) = y
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(h)
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	z = 28
	A = base.I32_div_u_s(k, z)
	U = base.I32_rem_u_s(A, int32(21))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(T+u))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(W+v))) = uint8(h)
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k-A*z)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(X+w))) = uint8(Y)
	l = -8
	n = x
	goto b
}
func Fn7145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, at, Q, f, au, g, R, av, aw, ax, ay, az, aA, S, aB, b int32
	var c, T, aC, h, aD, y, aE, U, V, z, W, X, aF, A, aG, Y int32
	var aH, aI, aJ, aK, i, Z, aL, aM, aN, aa, aO, aP, aQ, ab, ac, ad int32
	var ae, d, B, j, C, D, E, k, af, l, n, F, o, G, H, I int32
	var p, ag, q, r, J, s, K, L, N, t, ah, u, v, w, ai, aR int32
	var aS, aj, aT, O, aU, P, ak, aV, al, am, an, ao, ap, aq, ar, as int32
	var e int32
	_, _ = aK, aM
	x = 0
	at = m.G0
	Q = 16
	f = at - Q
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	au = m.G0
	g = au - Q
	m.G0 = g
	if l1 == x {
		goto b
	}
	R = 4
	av = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&R == 0 {
		goto b
	}
	if l2 == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if ay&536870912 == 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	az = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aA = Fn4610(m, l1+16, az, l2, 0, 16847120, 19882996, g+12)
	a = m.M
	S = aA
o:
	m.G0 = g + 16
	if S == 0 {
		e = x
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto p
	}
	e = 0
a:
	m.G0 = f + 16
	return e
b:
	Fn4503(m, 16938006, 1435)
	a = m.M
	S = 0
	goto o
p:
	c = Fn2348(m, l0, 16937230)
	a = m.M
	if c == 0 {
		goto c
	}
	T = 19882228
	aC = m.G0
	h = aC - 16
	m.G0 = h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aD&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if y == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aE == T {
		i = y
		goto i
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V < 2 {
		goto h
	}
	z = U + 20
	W = V + -1
r:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	if aF&2 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(X+448)))
	if A == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if aG == T {
		i = A
		goto i
	}
j:
	Y = W + -1
	if Y != 0 {
		z = z + 4
		W = Y
		goto r
	}
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = Fn4454(m, aJ, 16899538, h)
	a = m.M
	i = aI
i:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 19619052 {
		goto k
	}
	aL = Fn2866(m, Z, 19619052)
	a = m.M
	if aL != 0 {
		goto k
	}
	aM = Fn4492(m)
	a = m.M
	aa = 0
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if aO == aP {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aQ, 16893935)
	a = m.M
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	if c != 0 {
		goto u
	}
	e = 0
	goto a
m:
	Fn2323(m, c)
	a = m.M
	e = as
	goto a
k:
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aa = aN
	goto s
t:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ab
	ac = 8
	ad = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	*(*int32)(unsafe.Add(a, uint32(b+ac))) = ad
	ae = 1
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == ab {
		w = ae
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		l = B
		n = j
		goto e
	}
	if j != B&255 {
		l = B
		n = j
		goto e
	}
	C = d + 1
	D = 16795052
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if k == 0 {
		l = E
		n = k
		goto e
	}
	af = 1
	if k == E&255 {
		C = C + af
		D = D + af
		goto v
	}
	l = E
	n = k
e:
	if n-l&255 == 0 {
		w = ae
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 0 {
		q = F
		r = o
		goto f
	}
	if o != F&255 {
		q = F
		r = o
		goto f
	}
	G = d + 1
	H = 16892376
w:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if p == 0 {
		q = I
		r = p
		goto f
	}
	ag = 1
	if p == I&255 {
		G = G + ag
		H = H + ag
		goto w
	}
	q = I
	r = p
f:
	if r-q&255 != 0 {
		goto x
	}
	w = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	P = ad
y:
	ak = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if ak == 0 {
		goto z
	}
	aV = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, b+12, P)
	a = m.M
	if aV != 0 {
		goto c
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		e = b
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am == 0 {
		as = b
		goto m
	}
	e = b
	goto a
A:
	ai = Fn9540(m, d)
	a = m.M
	if -1 < ai {
		goto B
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aS, 16876201)
	a = m.M
	O = aR
C:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O
	if O == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	P = aU
	goto y
x:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		u = J
		v = s
		goto g
	}
	if s != J&255 {
		u = J
		v = s
		goto g
	}
	K = d + 1
	L = 16913576
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if t == 0 {
		u = N
		v = t
		goto g
	}
	ah = 1
	if t == N&255 {
		K = K + ah
		L = L + ah
		goto D
	}
	u = N
	v = t
g:
	if v-u&255 != 0 {
		goto A
	}
	w = 3
	goto d
B:
	aj = 0
	aT = Fn3308(m, d, ai, 1, aj, aj)
	a = m.M
	O = aT
	goto C
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		e = 0
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	ar = 0
	if aq != 0 {
		e = ar
		goto a
	}
	as = ar
	goto m
}
func Fn7156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, at, Q, f, au, g, R, av, aw, ax, ay, az, aA, S, aB, b int32
	var c, T, aC, h, aD, y, aE, U, V, z, W, X, aF, A, aG, Y int32
	var aH, aI, aJ, aK, i, Z, aL, aM, aN, aa, aO, aP, aQ, ab, ac, ad int32
	var ae, d, B, j, C, D, E, k, af, l, n, F, o, G, H, I int32
	var p, ag, q, r, J, s, K, L, N, t, ah, u, v, w, ai, aR int32
	var aS, aj, aT, O, aU, P, ak, aV, al, am, an, ao, ap, aq, ar, as int32
	var e int32
	_, _ = aK, aM
	x = 0
	at = m.G0
	Q = 16
	f = at - Q
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	au = m.G0
	g = au - Q
	m.G0 = g
	if l1 == x {
		goto b
	}
	R = 4
	av = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&R == 0 {
		goto b
	}
	if l2 == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if ay&536870912 == 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	az = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aA = Fn4610(m, l1+16, az, l2, 0, 16847219, 19882996, g+12)
	a = m.M
	S = aA
o:
	m.G0 = g + 16
	if S == 0 {
		e = x
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto p
	}
	e = 0
a:
	m.G0 = f + 16
	return e
b:
	Fn4503(m, 16938006, 1435)
	a = m.M
	S = 0
	goto o
p:
	c = Fn2348(m, l0, 16937230)
	a = m.M
	if c == 0 {
		goto c
	}
	T = 19882228
	aC = m.G0
	h = aC - 16
	m.G0 = h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aD&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if y == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aE == T {
		i = y
		goto i
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V < 2 {
		goto h
	}
	z = U + 20
	W = V + -1
r:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	if aF&2 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(X+448)))
	if A == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if aG == T {
		i = A
		goto i
	}
j:
	Y = W + -1
	if Y != 0 {
		z = z + 4
		W = Y
		goto r
	}
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = Fn4454(m, aJ, 16899538, h)
	a = m.M
	i = aI
i:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 19619052 {
		goto k
	}
	aL = Fn2866(m, Z, 19619052)
	a = m.M
	if aL != 0 {
		goto k
	}
	aM = Fn4492(m)
	a = m.M
	aa = 0
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if aO == aP {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aQ, 16893935)
	a = m.M
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	if c != 0 {
		goto u
	}
	e = 0
	goto a
m:
	Fn2323(m, c)
	a = m.M
	e = as
	goto a
k:
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aa = aN
	goto s
t:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ab
	ac = 8
	ad = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	*(*int32)(unsafe.Add(a, uint32(b+ac))) = ad
	ae = 1
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == ab {
		w = ae
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		l = B
		n = j
		goto e
	}
	if j != B&255 {
		l = B
		n = j
		goto e
	}
	C = d + 1
	D = 16795052
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if k == 0 {
		l = E
		n = k
		goto e
	}
	af = 1
	if k == E&255 {
		C = C + af
		D = D + af
		goto v
	}
	l = E
	n = k
e:
	if n-l&255 == 0 {
		w = ae
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 0 {
		q = F
		r = o
		goto f
	}
	if o != F&255 {
		q = F
		r = o
		goto f
	}
	G = d + 1
	H = 16892376
w:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if p == 0 {
		q = I
		r = p
		goto f
	}
	ag = 1
	if p == I&255 {
		G = G + ag
		H = H + ag
		goto w
	}
	q = I
	r = p
f:
	if r-q&255 != 0 {
		goto x
	}
	w = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	P = ad
y:
	ak = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if ak == 0 {
		goto z
	}
	aV = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, b+12, P)
	a = m.M
	if aV != 0 {
		goto c
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		e = b
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am == 0 {
		as = b
		goto m
	}
	e = b
	goto a
A:
	ai = Fn9540(m, d)
	a = m.M
	if -1 < ai {
		goto B
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aS, 16876201)
	a = m.M
	O = aR
C:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O
	if O == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	P = aU
	goto y
x:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		u = J
		v = s
		goto g
	}
	if s != J&255 {
		u = J
		v = s
		goto g
	}
	K = d + 1
	L = 16913576
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if t == 0 {
		u = N
		v = t
		goto g
	}
	ah = 1
	if t == N&255 {
		K = K + ah
		L = L + ah
		goto D
	}
	u = N
	v = t
g:
	if v-u&255 != 0 {
		goto A
	}
	w = 3
	goto d
B:
	aj = 0
	aT = Fn3308(m, d, ai, 1, aj, aj)
	a = m.M
	O = aT
	goto C
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		e = 0
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	ar = 0
	if aq != 0 {
		e = ar
		goto a
	}
	as = ar
	goto m
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, f, aA, aB, aC, g, aD, aE, aF, A, aG, B, aH, c, aI, aJ int32
	var aK, j, aL, C, D, E, F, aM, t, u, G, aN, k, H, I, aO int32
	var J, l, K, L, N, aP, O, aQ, P, n, aR, d, aS, aT, aU, o int32
	var aV, Q, R, S, T, aW, v, w, U, aX, p, V, W, aY, X, q int32
	var Y, Z, aa, aZ, ab, a0, ac, h, i, a1, ad, e, ae, x, af, ag int32
	var a2, a3, ah, ai, b, aj, a4, r, ak, al, am, y, an, ao, ap, z int32
	var aq, s, a5, ar, as, at, au, av, a6, aw, a7, ax int32
	var ay int64
	_ = aG
	if uint32(l2+-1) < 3 {
		goto n
	}
	az = Fn4626(m, 16819819, l2, 1, 3)
	a = m.M
	if az == 0 {
		return 0
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&16 != 0 {
		goto o
	}
	aC = m.G0
	g = aC - 16
	m.G0 = g
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	if f != 19619644 {
		goto p
	}
	A = 16896318
q:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(g))) = 16819819
	aG = Fn4454(m, aD, 16823403, g)
	a = m.M
	m.G0 = g + 16
	return 0
o:
	B = 2147483647
	if 2 <= l2 {
		goto r
	}
	h = B
	i = 0
a:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ad = 4
	e = *(*int32)(unsafe.Add(a, uint32(a1+ad)))
	ae = 0
	x = *(*int32)(unsafe.Add(a, uint32(e+84)))
	af = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if x&ad == ae {
		ai = af
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+444)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	ah = a2 + a3
	ai = af + ah<<2 + (ah+3)&-4 + 4
s:
	b = Fn4589(m, ai, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != ae))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
t:
	Fn2386(m, b)
	a = m.M
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if a4&4 == 0 {
		goto d
	}
	Fn2054(m, b, e)
	a = m.M
d:
	if b == 0 {
		ax = 0
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if r < h {
		y = r
		goto f
	}
	if h <= -1 {
		goto u
	}
	y = h
f:
	an = r + i
	ao = 0
	if ao < an {
		goto v
	}
	ap = ao
w:
	if i < 0 {
		goto x
	}
	z = i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = z
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	*(*int32)(unsafe.Add(a, uint32(b+12))) = z
	*(*int64)(unsafe.Add(a, uint32(b+29))) = ay
	s = b + -8
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a5 == 0 {
		goto A
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	A = aF
	goto q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn509(m, aH)
	a = m.M
	if c == 0 {
		goto B
	}
	if c != 0 {
		goto C
	}
	Fn4503(m, 16937622, 714)
	a = m.M
g:
	J = -1
D:
	l = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	if l != -1 {
		n = l
		goto j
	}
B:
	N = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if O == N {
		P = N
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aQ
E:
	if P == 0 {
		goto F
	}
	return 0
j:
	if l2 == 2 {
		h = B
		i = n
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = Fn509(m, aR)
	a = m.M
	if d == 0 {
		goto G
	}
	if d != 0 {
		goto H
	}
	Fn4503(m, 16937622, 714)
	a = m.M
k:
	X = -1
I:
	q = X
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	Fn2323(m, d)
	a = m.M
m:
	if q != -1 {
		h = q
		i = n
		goto a
	}
G:
	aa = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if ab == aa {
		ac = aa
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = a0
J:
	if ac == 0 {
		goto K
	}
	return 0
C:
	aI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&1 == 0 {
		aK = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aK, 16928100)
		a = m.M
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(j)) {
		aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
		l = aL * (1 - j&3)
		goto h
	}
	C = 3
	D = int32(uint32(j) >> (uint(C) % 32))
	E = j & C
	F = D<<2 + c
	aM = *(*int32)(unsafe.Add(a, uint32(F+8)))
	t = aM
	u = F + 4
	G = D + -1
L:
	if 3 < uint32(t) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	k = aN | t<<30
	H = G + -1
	if 0 < H {
		t = k
		u = u + -4
		G = H
		goto L
	}
	if k < 0 {
		goto M
	}
	l = k * (1 - E)
	goto h
b:
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aO, 16800745)
	a = m.M
	goto g
M:
	if uint32(E) < 2 {
		goto b
	}
	I = -2147483648
	if k == I {
		J = I
		goto D
	}
	goto b
F:
	n = -1
	goto j
H:
	aS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&1 == 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aU, 16928100)
		a = m.M
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(o)) {
		aV = *(*int32)(unsafe.Add(a, uint32(d+12)))
		q = aV * (1 - o&3)
		goto l
	}
	Q = 3
	R = int32(uint32(o) >> (uint(Q) % 32))
	S = o & Q
	T = R<<2 + d
	aW = *(*int32)(unsafe.Add(a, uint32(T+8)))
	v = aW
	w = T + 4
	U = R + -1
N:
	if 3 < uint32(v) {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	p = aX | v<<30
	V = U + -1
	if 0 < V {
		v = p
		w = w + -4
		U = V
		goto N
	}
	if p < 0 {
		goto O
	}
	q = p * (1 - S)
	goto l
c:
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aY, 16800745)
	a = m.M
	goto k
O:
	if uint32(S) < 2 {
		goto c
	}
	W = -2147483648
	if p == W {
		X = W
		goto I
	}
	goto c
K:
	h = -1
	i = n
	goto a
e:
	return ax
u:
	ak = r + h
	al = 0
	if al < ak {
		goto P
	}
	am = al
Q:
	y = am
	goto f
P:
	am = ak
	goto Q
v:
	ap = an
	goto w
x:
	z = ap
	goto y
R:
	ax = b
	goto e
A:
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+3836)))
	at = as + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = b + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au | a6&3
	aw = ar + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	goto R
}
func Fn7225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, W, X, Y, w, x, i, y, z, Z, aa, ab, ac int32
	var j, c, k, A, B, o, C, D, E, F, d, G, H, h, b, p int32
	var l, f, I, ad, ae, af, J, e, K, g, L, q, r, ag, N, O int32
	var n, P, ah, Q, R, S, T, U, V int32
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if l0 != 0 {
		goto i
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if v == t {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if W != 0 {
		h = t
		goto a
	}
j:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, u, Y, 16896653)
	a = m.M
	b = X
d:
	if b == 0 {
		return -1
	}
	p = l1 + 4
	l = -1
	f = 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&2 != 0 {
		goto l
	}
	if f < I {
		J = b + 16
		goto e
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	return l + 1
a:
	b = h
	goto d
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if w == 19608672 {
		goto n
	}
	if w != 19637168 {
		goto o
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto d
o:
	i = Fn591(m, l0)
	a = m.M
	if i != 0 {
		goto p
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = Fn4473(m, z, Z)
	a = m.M
	if aa == y {
		h = y
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, z, ac, 16821179)
	a = m.M
	b = ab
	goto d
p:
	j = 0
	c = Fn1692(m, j)
	a = m.M
	if c == j {
		d = j
		goto b
	}
	k = Fn1709(m, c, i)
	a = m.M
	if k != 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = j
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	o = 0
	if B == o {
		E = o
		F = c
		goto g
	}
	d = o
b:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		h = d
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		h = d
		goto a
	}
	Fn2323(m, i)
	a = m.M
	h = d
	goto a
g:
	Fn2323(m, F)
	a = m.M
	d = E
	goto b
q:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(C <= 1073741823) {
		d = c
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		d = c
		goto b
	}
	E = c
	F = k
	goto g
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S <= 1073741823 {
		goto r
	}
	return -1
h:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
	goto c
s:
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ah, P)
	a = m.M
	goto h
e:
	e = *(*int32)(unsafe.Add(a, uint32(J+f<<2)))
	if e == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
t:
	g = Fn1425(m, e)
	a = m.M
	if g == -1 {
		goto h
	}
	if uint32(g) <= 1023 {
		goto u
	}
	P = 17019640
v:
	goto s
l:
	if I <= f {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = af
	goto e
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + L<<2
	if uint32(q) <= uint32(p) {
		goto w
	}
	r = p
x:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if ag == g {
		goto y
	}
	N = r + 4
	if uint32(N) < uint32(q) {
		r = N
		goto x
	}
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
y:
	if f == 1024 {
		P = 17019602
		goto v
	}
	if l < g {
		goto z
	}
	O = l
A:
	n = l2 + f*12
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+4))) = g
	*(*int32)(unsafe.Add(a, uint32(n+20))) = -1
	l = O
	f = f + 1
	goto k
z:
	O = g
	goto A
r:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto B
	}
	Fn2323(m, b)
	a = m.M
B:
	return -1
}
func Fn7263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, al, am, an, D, w, ao, k, ap, aq, n, o, x, E, ar int32
	var as, at, y, F, e, G, au, H, av, I, aw, ax, J, K, ay, az int32
	var L, aA, h, N, O, P, z, aB, c, p, aC, aD, aE, i, Q, R int32
	var q, S, T, U, aF, d, r, aG, aH, aI, s, l, j, aJ, t, u int32
	var aK, aL, V, W, X, A, Y, Z, f, aM, aN, aO, aP, aa, ab, ac int32
	var ad, B, ae, aQ, af, aR, v, ag, C, ah, ai, g int32
	var aj, aS int64
	_, _ = at, ax
	ak = m.G0
	b = ak - 80
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al == 1 {
		goto j
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn4467(m, an, 16780170)
	a = m.M
	g = am
a:
	m.G0 = b + 80
	return g
j:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	D = 32
	aS = *(*int64)(unsafe.Add(a, uint32(l0+D)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	w = 0
	ao = Fn7265(m, l0, w, 3253, b+D, aS)
	a = m.M
	if ao < w {
		g = w
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, _consts[141]))
	if ap != 0 {
		goto g
	}
	aq = m.G0
	n = aq - 32
	m.G0 = n
	o = 0
	x = Fn9165(m, k, 1, o)
	a = m.M
	if x < o {
		goto k
	}
	E = x | 1
	if E == x {
		y = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	ar = Fn9165(m, k, 2, n)
	a = m.M
	if -1 < ar {
		y = o
		goto h
	}
k:
	as = *(*int32)(unsafe.Add(a, _consts[123]))
	at = Fn4497(m, as)
	a = m.M
	y = -1
h:
	m.G0 = n + 32
	if -1 < y {
		goto g
	}
	Fn9293(m)
	a = m.M
	F = Fn9197(m, k)
	a = m.M
	if F != 0 {
		goto l
	}
m:
	g = 0
	goto a
g:
	e = Fn1784(m, k)
	a = m.M
	if e != 0 {
		goto n
	}
	Fn9293(m)
	a = m.M
	G = Fn9197(m, k)
	a = m.M
	if G != 0 {
		goto o
	}
p:
	g = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[53])) = F
	goto m
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if au != 0 {
		goto q
	}
	j = 19619644
r:
	aJ = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	if u == aJ {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143]))) = aL + -1
	Fn2386(m, u)
	a = m.M
	f = u
t:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = j
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	aM = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+85))))
	if aN&64 != 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+85))))
	if aP&64 == 0 {
		v = f
		goto b
	}
u:
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	B = f + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = B
	ae = f + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aQ&3
	af = aa + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	ag = f
v:
	g = ag
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[53])) = G
	goto p
d:
	C = 0
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		g = C
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		g = C
		goto a
	}
	Fn2323(m, e)
	a = m.M
	g = C
	goto a
q:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if H != 1 {
		goto w
	}
	av = Fn9322(m, 1, b+48|4, b+64, 16)
	a = m.M
	if av != 0 {
		goto x
	}
	I = 0
	aw = *(*int32)(unsafe.Add(a, _consts[123]))
	ax = Fn4495(m, aw, I, I)
	a = m.M
	goto d
c:
	if l == 0 {
		goto d
	}
	j = l
	goto r
w:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 48 | 2
	S = 17031087
	T = 16
	U = b + T
	aF = m.G0
	d = aF - T
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	r = Fn5126(m, S, q)
	a = m.M
	if r < q {
		s = q
		goto e
	}
	if r != 0 {
		goto y
	}
	s = 19619644
e:
	m.G0 = d + 16
	l = s
	goto c
x:
	J = b + 64
	K = Fn9540(m, J)
	a = m.M
	if -1 < K {
		goto z
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, az, 16876201)
	a = m.M
	h = ay
A:
	if h == 0 {
		goto d
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	O = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (N<<(uint(O)%32) | int32(uint32(N)>>(uint(O)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	P = 16873797
	z = 0
	aB = m.G0
	c = aB - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	p = Fn5126(m, P, z)
	a = m.M
	if p < z {
		i = z
		goto f
	}
	if p != 0 {
		goto B
	}
	i = 19619644
f:
	m.G0 = c + 16
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		l = i
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		l = i
		goto c
	}
	Fn2323(m, h)
	a = m.M
	l = i
	goto c
z:
	L = 0
	aA = Fn3308(m, J, K, 1, L, L)
	a = m.M
	h = aA
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
	if p == 1 {
		aD = Fn5127(m, c+8, c+4)
		a = m.M
		i = aD
		goto f
	}
	aE = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	i = aE
	goto f
y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	if r == 1 {
		aH = Fn5127(m, d+8, d+4)
		a = m.M
		s = aH
		goto e
	}
	aI = Fn5128(m, d+8, d+4, 0, r)
	a = m.M
	s = aI
	goto e
b:
	ag = v
	goto v
s:
	V = Fn4590(m, 19637168, 2)
	a = m.M
	if V != 0 {
		f = V
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	A = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		v = A
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		v = A
		goto b
	}
	Fn2323(m, j)
	a = m.M
	v = A
	goto b
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var aD, f, r, aE, Q, aF, g, s, R, aG, aH, aI, aJ, aK, aL, t int32
	var S, T, u, aM, h, aN, v, aO, i, aP, w, aQ, aR, x, U, V int32
	var y, aS, j, W, aT, X, Y, aU, z, A, aV, Z, aW, k, B, aa int32
	var aX, aY, aZ, a0, a1, a2, C, a3, ab, l, D, ac, a4, a5, a6, a7 int32
	var a8, a9, E, ba, bb, bc, bd, be, F int32
	var bf, n, ad, G, o, H, ae, p, af, ag, I, q, J, ah, d, ai int64
	var aj, K, L, b, ak, e, al, am, an, ao, bg, bh, ap, bi, bj, N int64
	var aq, ar, as, at, au, av, O, aw, ax, ay, az, P, c, aA, aB, aC int64
	var bk int64
	_, _ = bb, bd
	aD = m.G0
	f = aD - 16
	m.G0 = f
	if 0 < l4 {
		goto z
	}
l:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, r)
	a = m.M
	aE = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	if r != 0 {
		goto A
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = f + 16
	return F
b:
	F = -1
	goto d
m:
	be = *(*int32)(unsafe.Add(a, _consts[144]))
	Fn4467(m, be, 16784465)
	a = m.M
	goto b
c:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bd = m.T0[bc].(func(*base.Module) int32)(m)
	a = m.M
	goto b
z:
	if l1 != 0 {
		goto B
	}
	S = 1
C:
	T = l0 + 8
	u = 1
	n = 0
n:
	if u&1 != 0 {
		goto D
	}
	aM = m.G0
	h = aM - 16
	m.G0 = h
	aN = Fn9177(m, 19551284, h)
	a = m.M
	if aN != 0 {
		p = 0
		goto e
	}
	ad = 9223372036854775807
	G = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(G+9223372036) < 18446744073 {
		goto E
	}
	o = G>>63 ^ ad
F:
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = base.I64_extend_i32_s(v)
	if v < 1 {
		goto G
	}
	if o <= H^9223372036854775807 {
		goto f
	}
	p = ad
e:
	m.G0 = h + 16
	af = n - p
	if -1 < af {
		L = n
		b = af
		goto o
	}
	goto m
H:
	if aE != 0 {
		F = 0
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	if Q != 27 {
		goto I
	}
	aF = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	s = g + 12
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R&16 == aF {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aG & -17
	Fn4587(m, g)
	a = m.M
J:
	if R&8 == 0 {
		goto p
	}
	aH = Fn4669(m, g)
	a = m.M
	if 0 <= aH {
		goto p
	}
	t = -1
q:
	if t == 0 {
		goto l
	}
	goto b
A:
	Fn5299(m, r)
	a = m.M
	goto H
I:
	if Q != 6 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	if 0 < bf {
		goto l
	}
	goto c
p:
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aJ = Fn5362(m)
	a = m.M
	if aJ == 0 {
		goto r
	}
	aK = Fn5336(m)
	a = m.M
	if aI != aK {
		goto r
	}
	aL = Fn7546(m, g)
	a = m.M
	if !(0 <= aL) {
		t = -1
		goto q
	}
r:
	t = 0
	goto q
B:
	S = 2
	goto C
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bb = m.T0[ba].(func(*base.Module) int32)(m)
	a = m.M
	goto b
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if aQ == -1 {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(S)
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aR
	switch int32(1) {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	if b < 0 {
		goto O
	}
	au = 1000000
	av = base.I64_div_u_s(b, au)
	c = av + base.I64_extend_i32_u(base.B2i32(b-av*au != 0))
a:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, x)
	a = m.M
	U = f + 8
	V = 1
	aA = c | c>>63
	aB = 2147483647
	if aA < aB {
		goto P
	}
	aC = aB
Q:
	y = base.I32_wrap_i64(aC)
	aS = m.G0
	j = aS - 16
	m.G0 = j
	if -1 < y {
		goto R
	}
	W = 0
	aT = Fn9291(m, U, V, W, W)
	a = m.M
	z = aT
S:
	m.G0 = j + 16
	if x != 0 {
		goto T
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aO = m.G0
	i = aO - 16
	m.G0 = i
	aP = Fn9177(m, 19551284, i)
	a = m.M
	if aP != 0 {
		d = 0
		goto h
	}
	ag = 9223372036854775807
	I = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(I+9223372036) < 18446744073 {
		goto U
	}
	q = I>>63 ^ ag
V:
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = base.I64_extend_i32_s(w)
	if w < 1 {
		goto W
	}
	if q <= J^9223372036854775807 {
		goto i
	}
	d = ag
h:
	if l4 < 1 {
		goto X
	}
	ai = 9223372036854775807
	if d <= l4^ai {
		goto j
	}
	K = ai
s:
	m.G0 = i + 16
	L = K
	b = l4
	goto o
E:
	o = G * 1000000000
	goto F
f:
	p = o + H
	goto e
G:
	if v == 0 {
		goto f
	}
	ae = int64(-9223372036854775807 - 1)
	if o < ae-H {
		p = ae
		goto e
	}
	goto f
U:
	q = I * 1000000000
	goto V
i:
	d = q + J
	goto h
W:
	if w == 0 {
		goto i
	}
	ah = int64(-9223372036854775807 - 1)
	if q < ah-J {
		d = ah
		goto h
	}
	goto i
j:
	K = d + l4
	goto s
X:
	if l4 == 0 {
		goto j
	}
	aj = int64(-9223372036854775807 - 1)
	if d < aj-l4 {
		K = aj
		goto s
	}
	goto j
Y:
	a3 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a3 != 27 {
		goto K
	}
	ab = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	D = l + 12
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac&16 == ab {
		goto Z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 & -17
	Fn4587(m, l)
	a = m.M
Z:
	if ac&8 == 0 {
		goto t
	}
	a5 = Fn4669(m, l)
	a = m.M
	if 0 <= a5 {
		goto t
	}
	E = -1
u:
	if E == 0 {
		u = ab
		n = L
		goto n
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, A)
	a = m.M
	aV = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	if A != 0 {
		goto aa
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c = P
	goto a
L:
	if b < 0 {
		goto ab
	}
	bj = base.I64_div_u_s(b, int64(1000000))
	c = bj
	goto a
M:
	if b < 0 {
		goto ac
	}
	ao = 1000000
	bg = base.I64_div_u_s(b, ao)
	bh = base.I64_rem_u_s(b, ao)
	c = bg + base.I64_extend_i32_u(base.B2i32(bh != 0))
	goto a
N:
	ak = 1000000
	e = base.I64_div_s(b, ak)
	al = b - e*ak
	am = al >> 63
	an = al ^ am - am
	if 500000 < uint64(an) {
		goto ad
	}
	if e&1 == 0 {
		P = e
		goto k
	}
	if an != 500000 {
		P = e
		goto k
	}
ad:
	if !(b < 0) {
		c = e + 1
		goto a
	}
	c = e + -1
	goto a
ac:
	ap = 0
	bi = base.I64_div_u_s(ap-b, int64(1000000))
	c = ap - bi
	goto a
ab:
	N = 0
	aq = N - b
	ar = 1000000
	as = base.I64_div_u_s(aq, ar)
	if aq-as*ar != N {
		goto ae
	}
	at = N
af:
	c = at - as
	goto a
ae:
	at = -1
	goto af
O:
	O = 0
	aw = O - b
	ax = 1000000
	ay = base.I64_div_u_s(aw, ax)
	if aw-ay*ax != O {
		goto ag
	}
	az = O
ah:
	P = az - ay
	goto k
ag:
	az = -1
	goto ah
P:
	aC = aA
	goto Q
R:
	X = 1000
	Y = base.I32_div_u_s(y, X)
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(Y)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = (y - Y*X) * 1000000
	aU = Fn9291(m, U, V, j, 0)
	a = m.M
	z = aU
	goto S
ai:
	if z < 0 {
		goto Y
	}
	if z == 0 {
		goto m
	}
	goto g
T:
	Fn5299(m, x)
	a = m.M
	goto ai
aj:
	if aV == 0 {
		goto ak
	}
	F = 0
	goto d
aa:
	Fn5299(m, A)
	a = m.M
	goto aj
ak:
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	if Z == 27 {
		goto al
	}
	if Z != 6 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	if 0 < bk {
		u = 0
		n = L
		goto n
	}
	goto c
al:
	aW = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	B = k + 12
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa&16 == aW {
		goto am
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aX & -17
	Fn4587(m, k)
	a = m.M
am:
	if aa&8 == 0 {
		goto v
	}
	aY = Fn4669(m, k)
	a = m.M
	if 0 <= aY {
		goto v
	}
	C = -1
w:
	if C == 0 {
		goto g
	}
	goto b
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a0 = Fn5362(m)
	a = m.M
	if a0 == 0 {
		goto x
	}
	a1 = Fn5336(m)
	a = m.M
	if aZ != a1 {
		goto x
	}
	a2 = Fn7546(m, k)
	a = m.M
	if !(0 <= a2) {
		C = -1
		goto w
	}
x:
	C = 0
	goto w
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	a7 = Fn5362(m)
	a = m.M
	if a7 == 0 {
		goto y
	}
	a8 = Fn5336(m)
	a = m.M
	if a6 != a8 {
		goto y
	}
	a9 = Fn7546(m, l)
	a = m.M
	if !(0 <= a9) {
		E = -1
		goto u
	}
y:
	E = 0
	goto u
}
func Fn7335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, Z, aa, ab, w, x, ac, ad, g, y, ae, h, af, l, ag int32
	var z, A, n, B, C, ah, o, ai, D, aj, ak, al, am, p, an, ao int32
	var i, E, F, ap, aq, d, G, H, I, J, q, K, e, r, L, f int32
	var N, O, P, ar, as, at, Q, j, R, au, k, av, s, aw, S, T int32
	var t, U, V, ax, u, ay, W, az, aA, aB, aC, v, aD, aE, X, c int32
	_, _, _ = ab, am, aC
	Y = m.G0
	b = Y - 16
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
	ab = Fn4454(m, aa, 16923752, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
m:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = w
	*(*uint16)(unsafe.Add(a, uint32(l0+56))) = uint16(w)
	x = l0 + 58
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ad = ac & 252
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ad)
	if l1 != 19619644 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = 19886096
	ae = m.G0
	h = ae - 16
	m.G0 = h
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if af&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+448)))
	if l == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if ag == y {
		p = l
		goto d
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A < 2 {
		goto c
	}
	n = z + 20
	B = A + -1
p:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C+85))))
	if ah&2 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(C+448)))
	if o == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o+44)))
	if ai == y {
		p = o
		goto d
	}
e:
	D = B + -1
	if D != 0 {
		n = n + 4
		B = D
		goto p
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	am = Fn4454(m, al, 16899538, h)
	a = m.M
	p = ak
d:
	m.G0 = h + 16
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(ao+804)))
	if i == an {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E < 1073741824 {
		q = i
		K = E
		goto f
	}
	e = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	r = -1
	L = 0
	f = Fn920(m, 19712832, b+12, -2147483647, L)
	a = m.M
	if f == L {
		c = r
		goto a
	}
	N = Fn2345(m, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	if N < 0 {
		c = r
		goto a
	}
	if N == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	as = *(*int32)(unsafe.Add(a, _consts[145]))
	if as != 0 {
		Q = 1
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(ar+3724)))
	Q = base.B2i32(at != 0)
r:
	if Q != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = 19886096
	au = m.G0
	k = au - 16
	m.G0 = k
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if av&2 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if s == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if aw == R {
		v = s
		goto j
	}
s:
	S = *(*int32)(unsafe.Add(a, uint32(j+172)))
	T = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if T < 2 {
		goto i
	}
	t = S + 20
	U = T + -1
t:
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(V+85))))
	if ax&2 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(V+448)))
	if u == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if ay == R {
		v = u
		goto j
	}
k:
	W = U + -1
	if W != 0 {
		t = t + 4
		U = W
		goto t
	}
i:
	az = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = Fn4454(m, aB, 16899538, k)
	a = m.M
	v = aA
j:
	m.G0 = k + 16
	aD = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+68)))
	X = Fn888(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = X
	if X == 0 {
		c = r
		goto a
	}
h:
	c = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
	e = q
	goto b
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < J {
		e = l1
		goto b
	}
	q = l1
	K = J
	goto f
q:
	F = -1
	ap = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+36)))
	d = Fn888(m, aq)
	a = m.M
	if d == 0 {
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	G = Fn920(m, 19712864, b+8, -2147483647, 0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	if G != 0 {
		e = G
		goto b
	}
	c = F
	goto a
}
func Fn7460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, aq, d, U, ar, as, at, V, g, au, av, B, aw, ax, ay, h int32
	var az, e, aA, W, aB, aC, aD, aE, aF, C, q, aG, X, aH, aI, aJ int32
	var aK, aL, D, Y, i, Z, b, aM, r, E, aN, aO, s, aP, aa, j int32
	var F, ab, ac, G, aQ, t, H, aR, aS, u, aT, ad, k, I, ae, af int32
	var aU, v, J, aV, aW, w, aX, ag, l, K, L, ah, ai, aY, x, N int32
	var aZ, a0, y, a1, aj, n, O, P, ak, al, a2, z, Q, a3, a4, A int32
	var a5, am, o, R, S, an, ao, c int32
	var T, a6, a7, ap, a8, a9, ba, bb int64
	var p float64
	_, _, _, _ = au, ax, aF, aL
	f = 0
	T = 0
	aq = m.G0
	d = aq - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, _consts[53])) = f
	U = l0 + 12
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+40)))
	at = m.G0
	V = 16
	g = at - V
	m.G0 = g
	a6 = Fn8697(m)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(d))) = a6
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	au = Fn9177(m, 19551284, g)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + V
	ap = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i64_s(a7), float64(1e+09)), base.F64_convert_i32_s(av)))
	if ap != -1 {
		goto i
	}
	B = 0
	aw = *(*int32)(unsafe.Add(a, _consts[123]))
	ax = Fn4495(m, aw, B, B)
	a = m.M
	c = B
a:
	m.G0 = d + 32
	return c
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	h = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	az = m.G0
	e = az - 32
	m.G0 = e
	aA = Fn2836(m, h)
	a = m.M
	W = Fn1956(m, aA, 19716948)
	a = m.M
	if W != 0 {
		goto j
	}
	aB = Fn4469(m)
	a = m.M
	if aB != 0 {
		b = 0
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = Fn4454(m, aE, 16834592, e)
	a = m.M
	b = aD
b:
	m.G0 = e + 32
	if b == 0 {
		c = f
		goto a
	}
	p = base.F64_convert_i32_s(as)
	aM = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	if E == aM {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26]))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = aO + -1
	j = E
c:
	Fn2386(m, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j+8))) = base.F64_div(base.F64_convert_i64_s(bb), p)
	F = j
l:
	if F != 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		c = f
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		c = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = f
	goto a
j:
	C = 0
	q = Fn1792(m, W)
	a = m.M
	if q < C {
		b = C
		goto b
	}
	aG = Fn2836(m, h)
	a = m.M
	X = Fn1956(m, aG, 19716980)
	a = m.M
	if X != 0 {
		goto n
	}
	aH = Fn4469(m)
	a = m.M
	if aH != 0 {
		b = C
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = Fn4454(m, aK, 16834592, e+16)
	a = m.M
	b = aJ
	goto b
n:
	D = 0
	Y = Fn1792(m, X)
	a = m.M
	if Y < D {
		b = D
		goto b
	}
	i = Fn4590(m, h, q)
	a = m.M
	if i == 0 {
		b = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	if q == 0 {
		goto d
	}
	Z = q << 2
	if Z == 0 {
		goto d
	}
	base.MemoryFill(m, i+16, int32(0), Z)
d:
	b = i
	goto b
m:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = F
	aQ = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	if H == aQ {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))) = aS + -1
	k = H
e:
	Fn2386(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = base.F64_div(base.F64_convert_i64_s(ba), p)
	I = k
p:
	if I != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		c = G
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		c = G
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = G
	goto a
k:
	s = Fn2589(m, 16)
	a = m.M
	if s == 0 {
		aP = Fn4493(m)
		a = m.M
		F = aP
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19603868
	aa = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aa {
		j = s
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aa + 1
	j = s
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	aU = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	if J == aU {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26]))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27]))) = aW + -1
	l = J
f:
	Fn2386(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = base.F64_div(base.F64_convert_i64_s(a9), p)
	K = l
s:
	if K != 0 {
		goto t
	}
	L = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		c = L
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		c = L
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = L
	goto a
o:
	u = Fn2589(m, 16)
	a = m.M
	if u == 0 {
		aT = Fn4493(m)
		a = m.M
		I = aT
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19603868
	ad = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < ad {
		k = u
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ad + 1
	k = u
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = K
	aY = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	if N == aY {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27]))) = a0 + -1
	n = N
g:
	Fn2386(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = base.F64_div(base.F64_convert_i64_s(a8), p)
	O = n
v:
	if O != 0 {
		goto w
	}
	P = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		c = P
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		c = P
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = P
	goto a
r:
	w = Fn2589(m, 16)
	a = m.M
	if w == 0 {
		aX = Fn4493(m)
		a = m.M
		K = aX
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19603868
	ag = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < ag {
		l = w
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ag + 1
	l = w
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = O
	a2 = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	if Q == a2 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26]))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27]))) = a4 + -1
	o = Q
h:
	Fn2386(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = base.F64_div(base.F64_convert_i64_s(ap), p)
	R = o
y:
	if R != 0 {
		goto z
	}
	S = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		c = S
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		c = S
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = S
	goto a
u:
	y = Fn2589(m, 16)
	a = m.M
	if y == 0 {
		a1 = Fn4493(m)
		a = m.M
		O = a1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19603868
	aj = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aj {
		n = y
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aj + 1
	n = y
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = R
	c = b
	goto a
x:
	A = Fn2589(m, 16)
	a = m.M
	if A == 0 {
		a5 = Fn4493(m)
		a = m.M
		R = a5
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 19603868
	am = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < am {
		o = A
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = am + 1
	o = A
	goto h
}
func Fn7493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, L, b, N, i, s, t, l, O, P, n, d, Q, R, e, u int32
	var v, w, S, T, x, c, U, V, W, y, X, o, z, A, p, B int32
	var q, Y, Z, C, aa, f, ab, ac, D, E, ad, ae, af, ag, ah, ai int32
	var r, aj, F, ak, G, al, g, am, j, H, I, k, J, K int32
	var an, ao, ap, aq, ar, as, at int64
	_, _, _ = ab, ae, ai
	h = 0
	L = m.G0
	b = L - 80
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	an = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	if l1 == h {
		goto f
	}
	if l2 != 2 {
		goto f
	}
	if l3 == 0 {
		l = l1
		goto l
	}
f:
	i = 0
	s = 2
	t = Fn4625(m, l1, l2, i, l3, 19893408, s, s, i, i, b+72)
	a = m.M
	if t == i {
		g = h
		goto a
	}
	l = t
l:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = Fn7433(m, O, b+8)
	a = m.M
	if P == 0 {
		g = h
		goto a
	}
	n = 4
	d = *(*int32)(unsafe.Add(a, uint32(l+n)))
	Q = *(*int32)(unsafe.Add(a, uint32(d+n)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&16 == 0 {
		goto m
	}
	e = Fn2348(m, l0, 16820032)
	a = m.M
	if e != 0 {
		goto n
	}
	p = 0
g:
	if p == 0 {
		g = h
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = B
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if Y&1 == B {
		goto o
	}
	if uint32(q) < 21 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 28
	C = -1
q:
	f = C
r:
	ab = base.B2i32(f != -1)
	if f != -1 {
		goto h
	}
	ac = 0
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	if D == ac {
		goto h
	}
	if D != 28 {
		goto s
	}
	E = 0
	ad = *(*int32)(unsafe.Add(a, _consts[123]))
	ae = Fn4495(m, ad, E, E)
	a = m.M
b:
	r = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if F == r {
		G = r
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ak
t:
	if G != 0 {
		g = r
		goto a
	}
u:
	al = Fn1784(m, f)
	a = m.M
	g = al
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2582(m, am)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	m.G0 = b + 80
	return g
e:
	U = Fn575(m, c)
	a = m.M
	if U != 0 {
		goto v
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, W, 16808859)
	a = m.M
	o = V
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	p = o
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	c = d
	goto e
n:
	u = Fn506(m, e, d)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
k:
	if u != 0 {
		c = u
		goto e
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, T, 16898388)
	a = m.M
	p = S
	goto g
v:
	y = Fn1791(m, c)
	a = m.M
	if y != -1 {
		goto w
	}
	X = Fn4469(m)
	a = m.M
	if X != 0 {
		o = 0
		goto i
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+n))) = y
	o = 1
	goto i
o:
	aa = Fn9390(m, -1, q)
	a = m.M
	f = aa
	goto r
p:
	Z = int32(*(*int16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[154]))))
	C = Z
	goto q
h:
	if f != -1 {
		goto u
	}
	goto b
s:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[123]))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = Fn4495(m, ag, ah, af)
	a = m.M
	goto b
	goto b
}
func Fn7599(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, V, b, l, u, v, w, W, d, x, X, Y, p, y, z, e int32
	var q, A, B, Z, f, C, aa, ab, r, D, E, g, F, G, H, ac int32
	var h, I, ad, ae, s, J, K, i, af, L, N, ag, ah, O, ai, t int32
	var P, Q, n, aj, R, ak, al, j, S, am, an, o, T, U, c int32
	k = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[21]))
	if l == 0 {
		c = k
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != 0 {
		goto f
	}
	e = l
	q = 17038680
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
	Fn3245(m, S)
	a = m.M
	am = Fn3325(m, S, 17017311, b)
	a = m.M
	if -1 < am {
		goto n
	}
	Fn3249(m, j+12)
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
	Fn2323(m, n)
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
	Fn3245(m, x)
	a = m.M
	X = Fn3325(m, x, 16933229, w)
	a = m.M
	if -1 < X {
		goto p
	}
	Fn3249(m, d+12)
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
	Fn2323(m, l)
	a = m.M
b:
	if p == 0 {
		c = k
		goto a
	}
	e = p
	q = 17032464
	goto g
p:
	Y = Fn3264(m, d+12)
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
	Fn3245(m, C)
	a = m.M
	aa = Fn3325(m, C, 16933237, B)
	a = m.M
	if -1 < aa {
		goto r
	}
	Fn3249(m, f+12)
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
	Fn2323(m, e)
	a = m.M
c:
	if r == 0 {
		c = k
		goto a
	}
	g = r
	F = 17032464
	goto i
r:
	ab = Fn3264(m, f+12)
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
	Fn3245(m, I)
	a = m.M
	ad = Fn3325(m, I, 16933252, H)
	a = m.M
	if -1 < ad {
		goto t
	}
	Fn3249(m, h+12)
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
	Fn2323(m, g)
	a = m.M
d:
	if s == 0 {
		c = k
		goto a
	}
	i = s
	goto k
t:
	ae = Fn3264(m, h+12)
	a = m.M
	s = ae
	goto u
l:
	L = 16984755
	N = Fn9540(m, L)
	a = m.M
	if -1 < N {
		goto v
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ah, 16876201)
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
	Fn2323(m, i)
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
	ai = Fn3308(m, L, N, 1, O, O)
	a = m.M
	t = ai
	goto w
n:
	an = Fn3264(m, j+12)
	a = m.M
	o = an
	goto o
}
func Fn7670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, B, C, d, D, E, F, n, G, g, o, H, p, q int32
	var r, e, i, I, J, K, s, L, N, O, j, P, Q, f, t, u int32
	var v, R, k, w, S, l, T, U, h, x, y, V, W, c int32
	_, _ = G, K
	z = m.G0
	b = z - 64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&16 != 0 {
		goto c
	}
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != 19619644 {
		goto d
	}
	n = 16896318
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(d))) = 16800189
	G = Fn4454(m, D, 16823403, d)
	a = m.M
	m.G0 = d + 16
	c = 0
a:
	m.G0 = b + 64
	return c
c:
	g = Fn3380(m, l1, b+60)
	a = m.M
	if g == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H != 84 {
		q = g
		r = o
		goto g
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	q = g + 1
	r = p
g:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	i = Fn7671(m, q, r, b+56, b+52, b+48, b+44, b+40, b+36)
	a = m.M
	if -1 < i {
		goto h
	}
	if i == -6 {
		c = e
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = Fn4454(m, J, 16961908, b)
	a = m.M
	c = I
	goto a
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	n = F
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s != 24 {
		j = s
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if O != 0 {
		goto b
	}
	j = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = Fn7672(m, i, P, Q)
	a = m.M
	if f != 0 {
		goto j
	}
	c = 0
	goto a
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, W, 16981904)
	a = m.M
	c = V
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l0 != 19898828 {
		goto k
	}
	R = Fn7583(m, j, v, u, t, f, 0, 19898828)
	a = m.M
	h = R
l:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		c = h
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		c = h
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = h
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = 16
	w = b + k
	S = m.G0
	l = S - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = Fn910(m, T, l0, 16963168, w)
	a = m.M
	m.G0 = l + k
	h = U
	goto l
}
func Fn7739(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, i, w, c, x, Z, aa, y, z, ab, ac, A, ad, B, p int32
	var ae, C, af, ag, D, j, q, n, r, s, E, k, e, l, o, F int32
	var G, H, I, J, K, L, N, O, t, u, v, P, Q, ah, f, R int32
	var ai, aj, S, T, ak, g, U, al, am, V, an, h, W, ao, ap, X int32
	var d int32
	Y = m.G0
	b = Y - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	d = i
a:
	m.G0 = b + 64
	return d
e:
	if l0 == 19896428 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if x != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if Z != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aa != 0 {
		goto c
	}
f:
	y = 16973934
	z = Fn9540(m, y)
	a = m.M
	if -1 < z {
		goto h
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ac, 16876201)
	a = m.M
	B = ab
i:
	d = B
	goto a
b:
	o = 60
	F = base.I32_div_s(k, o)
	G = -60
	H = F*G + k
	I = 31
	J = H >> (uint(I) % 32)
	K = J + F
	L = base.I32_div_s(K, o)
	N = L*G + K
	O = N >> (uint(I) % 32)
	t = O&o + N
	u = O + L
	v = J&o + H
	if l == 0 {
		goto j
	}
	P = 48
	*(*int32)(unsafe.Add(a, uint32(b+P))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Q = b + 32
	ah = m.G0
	f = ah - P
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	R = f + 12
	Fn3245(m, R)
	a = m.M
	ai = Fn3325(m, R, 16932891, Q)
	a = m.M
	if -1 < ai {
		goto k
	}
	Fn3249(m, f+12)
	a = m.M
	S = 0
l:
	m.G0 = f + 48
	d = S
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(j+16)))
	s = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if 1073741823 < q {
		k = r
		e = n
		l = s
		goto b
	}
	E = q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		k = r
		e = n
		l = s
		goto b
	}
	Fn2323(m, j)
	a = m.M
	k = r
	e = n
	l = s
	goto b
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C < 1073741824 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+20)))
	k = af
	e = 43
	l = ag
	goto b
g:
	if -1 < x {
		goto c
	}
	p = Fn7614(m, c)
	a = m.M
	if p != 0 {
		goto n
	}
	d = 0
	goto a
h:
	A = 0
	ad = Fn3308(m, y, z, 1, A, A)
	a = m.M
	B = ad
	goto i
n:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	j = p
	q = ae
	n = 45
	goto d
m:
	D = C + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	j = c
	q = D
	n = 43
	goto d
j:
	if v == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	T = b + 16
	ak = m.G0
	g = ak - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	U = g + 12
	Fn3245(m, U)
	a = m.M
	al = Fn3325(m, U, 16933148, T)
	a = m.M
	if -1 < al {
		goto p
	}
	Fn3249(m, g+12)
	a = m.M
	V = 0
q:
	m.G0 = g + 48
	d = V
	goto a
k:
	aj = Fn3264(m, f+12)
	a = m.M
	S = aj
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	an = m.G0
	h = an - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	W = h + 12
	Fn3245(m, W)
	a = m.M
	ao = Fn3325(m, W, 16933102, b)
	a = m.M
	if -1 < ao {
		goto r
	}
	Fn3249(m, h+12)
	a = m.M
	X = 0
s:
	m.G0 = h + 48
	d = X
	goto a
p:
	am = Fn3264(m, g+12)
	a = m.M
	V = am
	goto q
r:
	ap = Fn3264(m, h+12)
	a = m.M
	X = ap
	goto s
}
func Fn7782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn4626(m, 16911085, l2, 1, 4)
	a = m.M
	if af == 0 {
		e = A
		goto a
	}
h:
	B = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = Fn524(m, ag, b+24, B)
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
	if h == 19619644 {
		o = D
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 == 0 {
		goto i
	}
	c = Fn3380(m, h, b+76)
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
	Fn4467(m, aq, 16842662)
	a = m.M
j:
	e = 0
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM == 0 {
		goto m
	}
	Fn519(m, b+24)
	a = m.M
m:
	m.G0 = b + 80
	return e
g:
	ac = Fn3340(m, Z, aa, ab, b+76, Y)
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
	ay = Fn1789(m, aw, p+12)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if az == 0 {
		q = ay
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aA, 16788227)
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
	U = Fn2345(m, aD)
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
	if h != 19619644 {
		goto t
	}
	Q = 16896318
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16911085
	av = Fn4454(m, as, 16823403, f)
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
	ad = 16873534
	z = 0
	aI = m.G0
	d = aI - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	r = Fn5126(m, ad, z)
	a = m.M
	if r < z {
		s = z
		goto e
	}
	if r != 0 {
		goto x
	}
	s = 19619644
e:
	m.G0 = d + 16
	e = s
	goto a
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	if r == 1 {
		aK = Fn5127(m, d+8, d+4)
		a = m.M
		s = aK
		goto e
	}
	aL = Fn5128(m, d+8, d+4, 0, r)
	a = m.M
	s = aL
	goto e
}
func Fn7789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn4626(m, 16911102, l2, 1, 4)
	a = m.M
	if af == 0 {
		e = A
		goto a
	}
h:
	B = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = Fn524(m, ag, b+24, B)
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
	if h == 19619644 {
		o = D
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 == 0 {
		goto i
	}
	c = Fn3380(m, h, b+76)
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
	Fn4467(m, aq, 16842662)
	a = m.M
j:
	e = 0
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM == 0 {
		goto m
	}
	Fn519(m, b+24)
	a = m.M
m:
	m.G0 = b + 80
	return e
g:
	ac = Fn3341(m, Z, aa, ab, b+76, Y)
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
	ay = Fn1789(m, aw, p+12)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if az == 0 {
		q = ay
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aA, 16788227)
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
	U = Fn2345(m, aD)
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
	if h != 19619644 {
		goto t
	}
	Q = 16896318
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16911102
	av = Fn4454(m, as, 16823403, f)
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
	ad = 16873534
	z = 0
	aI = m.G0
	d = aI - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	r = Fn5126(m, ad, z)
	a = m.M
	if r < z {
		s = z
		goto e
	}
	if r != 0 {
		goto x
	}
	s = 19619644
e:
	m.G0 = d + 16
	e = s
	goto a
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	if r == 1 {
		aK = Fn5127(m, d+8, d+4)
		a = m.M
		s = aK
		goto e
	}
	aL = Fn5128(m, d+8, d+4, 0, r)
	a = m.M
	s = aL
	goto e
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, ar, b, as, w, at, au, C, D, p, av, aw, E, F, G, H int32
	var I, J, K, ax, L, k, ay, az, c, aA, q, aB, r, aC, N, s int32
	var aD, x, j, O, P, Q, R, y, S, T, U, z, V, W, aE, l int32
	var X, aF, aG, aH, i, aI, aJ, aK, Y, aL, A, Z, aM, aa, aN, ab int32
	var ac, ad, aO, ae, af, ag, ah, ai, aP, e, f, t, aj, aQ, ak, al int32
	var am, aR, an, ao, ap, g, aS, aq, B, aT, d, u, aU, aV, aW, v int32
	var h, aX int32
	var n int64
	_ = aL
	o = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	if uint32(l2+-1) < 3 {
		goto k
	}
	as = Fn4626(m, 16911151, l2, 1, 3)
	a = m.M
	if as == 0 {
		h = o
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(w+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == 0 {
		goto l
	}
	C = Fn3380(m, w, b+60)
	a = m.M
	if C == 0 {
		h = o
		goto a
	}
	D = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D != 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, aw, 16890042)
	a = m.M
	J = -1
n:
	if -1 < J {
		goto f
	}
	h = o
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aX == 0 {
		goto o
	}
	Fn519(m, b+16)
	a = m.M
o:
	m.G0 = b + 64
	return h
f:
	L = 0
	if l2 < 2 {
		ad = L
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k != 19619644 {
		goto p
	}
	A = 0
q:
	if l2 == 2 {
		ad = A
		goto g
	}
	Z = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aa = Fn2345(m, aM)
	a = m.M
	if aa < Z {
		h = Z
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	if aa != 0 {
		goto r
	}
	ac = b + 60
s:
	af = ab
	ag = aN
	ah = ac
	ai = A
t:
	aP = m.G0
	e = aP - 32
	m.G0 = e
	f = Fn3402(m, ag, af, ai, ah, e+28, e+24)
	a = m.M
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if t != -1 {
		goto u
	}
	g = f
b:
	m.G0 = e + 32
	if g != 0 {
		goto v
	}
	h = 0
	goto a
l:
	K = 0
	ax = Fn524(m, w, b+16, K)
	a = m.M
	if ax != 0 {
		h = K
		goto a
	}
	goto f
m:
	if p == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
i:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	F = b + 24
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = G
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = H
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = I & F
	J = I
	goto n
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	af = ae
	ag = aO
	ah = L
	ai = ad
	goto t
p:
	ay = *(*int32)(unsafe.Add(a, uint32(k+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&16 == 0 {
		goto w
	}
	c = Fn3380(m, k, b+60)
	a = m.M
	if c == 0 {
		goto x
	}
	if c&3 == 0 {
		j = c
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA != 0 {
		goto y
	}
	X = c - c
z:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == aF {
		A = c
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aG, 16842662)
	a = m.M
x:
	h = 0
	goto a
w:
	aH = m.G0
	i = aH - 16
	m.G0 = i
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 19619644 {
		goto A
	}
	Y = 16896318
B:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(i))) = 16911151
	aL = Fn4454(m, aI, 16823403, i)
	a = m.M
	m.G0 = i + 16
	h = 0
	goto a
d:
	X = l - c
	goto z
c:
	O = j + -5
	P = j + -4
C:
	Q = 4
	R = O + Q
	y = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = y
		goto C
	}
	U = R
	z = y
D:
	V = 1
	W = U + V
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aE != 0 {
		U = W
		z = z + V
		goto D
	}
	l = W
	goto d
y:
	q = c + 1
	if q&3 == 0 {
		j = q
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aB == 0 {
		l = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		j = r
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aC == 0 {
		l = r
		goto d
	}
	N = 3
	s = c + N
	if s&N == 0 {
		j = s
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aD == 0 {
		l = s
		goto d
	}
	x = c + 4
	if x&3 != 0 {
		l = x
		goto d
	}
	j = x
	goto c
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	Y = aK
	goto B
r:
	ac = 0
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aq = 16866112
	B = 0
	aT = m.G0
	d = aT - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	u = Fn5126(m, aq, B)
	a = m.M
	if u < B {
		v = B
		goto e
	}
	if u != 0 {
		goto E
	}
	v = 19619644
e:
	m.G0 = d + 16
	h = v
	goto a
h:
	g = 0
	goto b
u:
	aj = *(*int32)(unsafe.Add(a, _consts[155]))
	if t < 256 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	aQ = Fn3699(m, aj, 1, 17032219, e)
	a = m.M
	if aQ <= -1 {
		goto G
	}
	g = f
	goto b
j:
	Fn2323(m, f)
	a = m.M
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	aR = Fn3699(m, aj, 1, 17032308, e+16)
	a = m.M
	if aR <= -1 {
		goto H
	}
	g = f
	goto b
G:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		g = ak
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am == 0 {
		goto j
	}
	g = ak
	goto b
H:
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		g = an
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		g = an
		goto b
	}
	goto j
E:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	if u == 1 {
		aV = Fn5127(m, d+8, d+4)
		a = m.M
		v = aV
		goto e
	}
	aW = Fn5128(m, d+8, d+4, 0, u)
	a = m.M
	v = aW
	goto e
}
func Fn7793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, ah, b, ai, s, aj, ak, y, z, l, al, am, A, B, C, D int32
	var E, F, G, an, H, h, ao, ap, c, aq, n, ar, o, as, I, p int32
	var at, t, g, J, K, L, N, u, O, P, Q, v, R, S, au, i int32
	var T, av, aw, ax, f, ay, az, aA, U, aB, w, V, aC, W, aD, X int32
	var Y, Z, aE, aa, ab, ac, ad, ae, af, aF, ag, x, aG, d, q, aH int32
	var aI, aJ, r, e, aK int32
	var j int64
	_ = aB
	k = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	if uint32(l2+-1) < 3 {
		goto h
	}
	ai = Fn4626(m, 16911147, l2, 1, 3)
	a = m.M
	if ai == 0 {
		e = k
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 == 0 {
		goto i
	}
	y = Fn3380(m, s, b+60)
	a = m.M
	if y == 0 {
		e = k
		goto a
	}
	z = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, am, 16890042)
	a = m.M
	F = -1
k:
	if -1 < F {
		goto e
	}
	e = k
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aK == 0 {
		goto l
	}
	Fn519(m, b+16)
	a = m.M
l:
	m.G0 = b + 64
	return e
e:
	H = 0
	if l2 < 2 {
		Z = H
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 19619644 {
		goto m
	}
	w = 0
n:
	if l2 == 2 {
		Z = w
		goto f
	}
	V = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = Fn2345(m, aC)
	a = m.M
	if W < V {
		e = V
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if W != 0 {
		goto o
	}
	Y = b + 60
p:
	ab = X
	ac = aD
	ad = Y
	ae = w
q:
	af = Fn3406(m, ac, ab, ae, ad)
	a = m.M
	if af != 0 {
		goto r
	}
	e = 0
	goto a
i:
	G = 0
	an = Fn524(m, s, b+16, G)
	a = m.M
	if an != 0 {
		e = G
		goto a
	}
	goto e
j:
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
g:
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	B = b + 24
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = C
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = D
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = E & B
	F = E
	goto k
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = aa
	ac = aE
	ad = H
	ae = Z
	goto q
m:
	ao = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&16 == 0 {
		goto s
	}
	c = Fn3380(m, h, b+60)
	a = m.M
	if c == 0 {
		goto t
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq != 0 {
		goto u
	}
	T = c - c
v:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == av {
		w = c
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aw, 16842662)
	a = m.M
t:
	e = 0
	goto a
s:
	ax = m.G0
	f = ax - 16
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 19619644 {
		goto w
	}
	U = 16896318
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16911147
	aB = Fn4454(m, ay, 16823403, f)
	a = m.M
	m.G0 = f + 16
	e = 0
	goto a
c:
	T = i - c
	goto v
b:
	J = g + -5
	K = g + -4
y:
	L = 4
	N = J + L
	u = K + L
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = u
		goto y
	}
	Q = N
	v = u
z:
	R = 1
	S = Q + R
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if au != 0 {
		Q = S
		v = v + R
		goto z
	}
	i = S
	goto c
u:
	n = c + 1
	if n&3 == 0 {
		g = n
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ar == 0 {
		i = n
		goto c
	}
	o = c + 2
	if o&3 == 0 {
		g = o
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if as == 0 {
		i = o
		goto c
	}
	I = 3
	p = c + I
	if p&I == 0 {
		g = p
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if at == 0 {
		i = p
		goto c
	}
	t = c + 4
	if t&3 != 0 {
		i = t
		goto c
	}
	g = t
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	U = aA
	goto x
o:
	Y = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	ag = 16866112
	x = 0
	aG = m.G0
	d = aG - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	q = Fn5126(m, ag, x)
	a = m.M
	if q < x {
		r = x
		goto d
	}
	if q != 0 {
		goto A
	}
	r = 19619644
d:
	m.G0 = d + 16
	e = r
	goto a
A:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	if q == 1 {
		aI = Fn5127(m, d+8, d+4)
		a = m.M
		r = aI
		goto d
	}
	aJ = Fn5128(m, d+8, d+4, 0, q)
	a = m.M
	r = aJ
	goto d
}
func Fn7834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, H, k, l, n, I, J, o, p, q, r, s, b, t, u, v int32
	var e, f, g, w, x, y, z, A, B, K, d, h, L, C, i, D int32
	var E, F, G, N, c int32
	_ = J
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if j == 63 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	v = H
	e = j + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = e
	f = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = g + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(v+e<<2+4))) = l1
	if uint32(w) <= uint32(l2) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	x = l0 + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 1
	A = y + z
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	B = l0 + 28
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = K + z
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(d+y<<2+4)))
	if A != 64 {
		goto b
	}
	if g == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+260)))
	C = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	if 15 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0+i<<2+40))) = d
i:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = L
b:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		c = D
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		c = D
		goto a
	}
	Fn2323(m, h)
	a = m.M
	return 0
a:
	return c
d:
	k = l0 + 36
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto j
	}
	n = Fn2579(m, 264)
	a = m.M
	if n != 0 {
		b = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn1228(m, I)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		c = -1
		goto a
	}
	r = -1
	s = q + r
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if s != 0 {
		c = r
		goto a
	}
	Fn2323(m, l1)
	a = m.M
	return -1
c:
	t = l0 + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(u+260))) = b
	v = b
	e = 0
	goto e
j:
	o = l + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0+o<<2+40)))
	if p != 0 {
		b = p
		goto c
	}
	goto k
f:
	G = l0 + 28
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = N + 1
	c = 0
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 133143986208
	goto b
h:
	Fn2582(m, d)
	a = m.M
	goto i
}
func Fn7846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, V, W, c, X, Y, Z, e, aa, q, r, s, t, ab, j, k int32
	var u, ac, f, v, w, ad, x, g, y, z, A, ae, B, af, C, d int32
	var l, n, ag, ah, b, D, ai, E, F, aj, G, H, ak, I, J, al int32
	var K, L, am, N, O, P, an, ao, Q, R, ap, aq, o, h, S, T int32
	var ar, U, i int32
	if l2 == 2 {
		goto i
	}
	p = 2
	V = Fn4626(m, 16786608, l2, p, p)
	a = m.M
	if V == 0 {
		return 0
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn509(m, W)
	a = m.M
	if c == 0 {
		goto j
	}
	if c != 0 {
		goto k
	}
	Fn4503(m, 16937622, 714)
	a = m.M
c:
	x = -1
l:
	g = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	if g != -1 {
		d = g
		goto f
	}
j:
	A = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if B == A {
		C = A
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = af
m:
	if C == 0 {
		goto n
	}
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l != n {
		goto o
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, ah, 16883649)
	a = m.M
	return ag
k:
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Z, 16928100)
		a = m.M
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(e)) {
		aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
		g = aa * (1 - e&3)
		goto d
	}
	q = 3
	r = int32(uint32(e) >> (uint(q) % 32))
	s = e & q
	t = r<<2 + c
	ab = *(*int32)(unsafe.Add(a, uint32(t+8)))
	j = ab
	k = t + 4
	u = r + -1
p:
	if 3 < uint32(j) {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	f = ac | j<<30
	v = u + -1
	if 0 < v {
		j = f
		k = k + -4
		u = v
		goto p
	}
	if f < 0 {
		goto q
	}
	g = f * (1 - s)
	goto d
a:
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ad, 16800745)
	a = m.M
	goto c
q:
	if uint32(s) < 2 {
		goto a
	}
	w = -2147483648
	if f == w {
		x = w
		goto l
	}
	goto a
n:
	d = -1
	goto f
o:
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d < n {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		E = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	E = ai
s:
	F = 0
	aj = Fn7834(m, l0, b, E)
	a = m.M
	if aj < F {
		goto t
	}
	G = 19619644
u:
	return G
r:
	if d == 0 {
		goto v
	}
	if 0-n < d {
		goto w
	}
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		I = l
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	I = ak
x:
	J = 0
	al = Fn7838(m, l0, b, I)
	a = m.M
	if al < J {
		goto y
	}
	K = 19619644
z:
	return K
t:
	G = F
	goto u
w:
	L = 0
	am = Fn7847(m, l0, L-d)
	a = m.M
	if am != 0 {
		i = L
		goto b
	}
	N = 0
	if d < N {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 1
B:
	P = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ao = Fn7838(m, l0, b, an)
	a = m.M
	if P <= ao {
		h = 19619644
		goto g
	}
	i = P
b:
	return i
y:
	K = J
	goto z
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	ar = Fn7847(m, l0, d)
	a = m.M
	if ar != 0 {
		goto C
	}
	U = 19619644
D:
	i = U
	goto b
A:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 1
E:
	R = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aq = Fn7834(m, l0, b, ap)
	a = m.M
	if aq < R {
		goto F
	}
	o = 19619644
G:
	if o == 0 {
		i = N
		goto b
	}
	h = o
	goto g
F:
	o = R
	goto G
C:
	U = 0
	goto D
}
func Fn7924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, e, z, ag, A, q, B, C, ah, ai, D, h, f, E, g, F int32
	var aj, b, k, G, ak, al, am, H, an, i, ao, I, r, l, ap, J int32
	var aq, K, s, n, ar, L, o, as, N, c, t, at, u, au, av, j int32
	var O, aw, P, Q, v, R, S, w, T, U, V, W, X, Y, Z, aa int32
	var ax, ab, ay, ac, p, ad, x, ae, y, d int32
	af = m.G0
	e = af - 16
	m.G0 = e
	z = Fn2340(m, l0, 19708364, e+12)
	a = m.M
	if z < 1 {
		D = z
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = Fn2345(m, ag)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	if C != 0 {
		goto e
	}
	Fn2323(m, q)
	a = m.M
e:
	if A < 1 {
		D = A
		goto d
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ai, 16996673)
	a = m.M
	d = ah
a:
	m.G0 = e + 16
	return d
d:
	h = 0
	if D != 0 {
		d = h
		goto a
	}
	f = Fn591(m, l1)
	a = m.M
	if f == 0 {
		d = h
		goto a
	}
	E = Fn592(m, f)
	a = m.M
	if E == 0 {
		goto f
	}
	g = E
g:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aj = m.G0
	b = aj - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == F {
		goto p
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 | H
	an = Fn2368(m, k, b+12, 19724252, b+8)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < an {
		goto q
	}
	if i&1 != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	r = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l&1 != 0 {
		c = r
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	J = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		c = r
		goto b
	}
	Fn2323(m, l)
	a = m.M
	c = r
b:
	m.G0 = b + 16
	if c != 0 {
		goto r
	}
	t = 0
	at = m.G0
	u = at - 16
	m.G0 = u
	au = *(*int32)(unsafe.Add(a, _consts[123]))
	av = Fn4474(m, au)
	a = m.M
	if av == t {
		v = t
		goto i
	}
	j = Fn4477(m)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if O == 0 {
		goto j
	}
	aw = Fn1789(m, O, u+12)
	a = m.M
	Fn4479(m)
	a = m.M
	if aw != 27 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	v = 1
i:
	m.G0 = u + 16
	if v != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	w = 0
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		d = w
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U == 0 {
		y = w
		goto c
	}
	d = w
	goto a
c:
	Fn2323(m, f)
	a = m.M
	d = y
	goto a
f:
	aa = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if ab == aa {
		ac = aa
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = ay
s:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		goto t
	}
	if 1073741823 < p {
		d = h
		goto a
	}
	ad = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad == 0 {
		y = h
		goto c
	}
	d = h
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto m
	}
	Fn2323(m, g)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	Fn2323(m, c)
	a = m.M
n:
	Z = Fn592(m, f)
	a = m.M
	if Z != 0 {
		g = Z
		goto g
	}
	goto f
p:
	G = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if G == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ak != 0 {
		c = 0
		goto b
	}
u:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, k, am, 16896653)
	a = m.M
	c = al
	goto b
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	K = -2
	s = Fn922(m, k, aq&K, i&K, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n&1 != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	L = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto o
	}
	Fn2323(m, n)
	a = m.M
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o&1 != 0 {
		c = s
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	N = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		c = s
		goto b
	}
	Fn2323(m, o)
	a = m.M
	c = s
	goto b
j:
	Fn4456(m, j)
	a = m.M
	v = t
	goto i
t:
	x = 19619644
	if 1073741823 < p {
		d = x
		goto a
	}
	ae = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		d = x
		goto a
	}
	y = x
	goto c
}
func Fn7926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, c, x, aw, ax, g, ay, az, aA, p, aB, F, G, H, I, aC int32
	var y, z, J, aD, q, K, L, aE, N, h, O, P, A, aF, Q, aG int32
	var R, aH, aI, aJ, f, S, r, T, U, V, W, X, aK, d, Y, Z int32
	var aa, aL, e, s, ab, aM, aN, aO, ac, aP, n, aQ, ad, B, t, aR int32
	var ae, aS, af, C, u, aT, ag, v, aU, ah, b, ai, aV, w, l, aj int32
	var aW, D, ak, al, aX, aY, aZ, a0, am, a1, a2, a3, o, an, ao, j int32
	var ap, aq, E, a4, ar, a5, as, a6, a7, a8, a9, ba, i, at, au, k int32
	_, _ = a3, a8
	av = m.G0
	c = av - 32
	m.G0 = c
	if uint32(l2) < 2 {
		goto q
	}
	x = 0
	aw = Fn4626(m, 16932780, l2, x, 1)
	a = m.M
	if aw == x {
		k = x
		goto b
	}
q:
	if l2 < 1 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = Fn509(m, ax)
	a = m.M
	if g == 0 {
		goto r
	}
	if g != 0 {
		goto s
	}
	Fn4503(m, 16937622, 714)
	a = m.M
j:
	N = -1
t:
	h = N
k:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	if h != -1 {
		goto u
	}
r:
	A = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if Q == A {
		R = A
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = aG
v:
	if R == 0 {
		goto f
	}
	k = A
b:
	m.G0 = c + 32
	return k
w:
	if -1 < h {
		goto x
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aJ, 16883941)
	a = m.M
	d = aI
c:
	if d == 0 {
		k = 0
		goto b
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	Z = 16
	aa = c + Z
	aL = m.G0
	e = aL - Z
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == Y {
		goto y
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 | ac
	aP = Fn2368(m, s, e+12, 19719636, e+8)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < aP {
		goto z
	}
	if n&1 != 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto m
	}
	Fn2323(m, n)
	a = m.M
m:
	B = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t&1 != 0 {
		b = B
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	ae = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		b = B
		goto a
	}
	Fn2323(m, t)
	a = m.M
	b = B
a:
	m.G0 = e + 16
	if b == 0 {
		i = b
		goto d
	}
	if b == 19619644 {
		i = b
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = m.G0
	w = aV - 16
	m.G0 = w
	l = Fn509(m, b)
	a = m.M
	if l != 0 {
		goto A
	}
	j = -1
g:
	m.G0 = w + 16
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto n
	}
	Fn2323(m, b)
	a = m.M
n:
	if j != -1 {
		goto B
	}
	E = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ar == E {
		as = E
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = a5
C:
	if as == 0 {
		goto h
	}
	i = E
d:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		k = i
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		k = i
		goto b
	}
	Fn2323(m, d)
	a = m.M
	k = i
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	aH = Fn920(m, 19719608, c+28, -2147483647, 0)
	a = m.M
	k = aH
	goto b
u:
	if -1 < h {
		goto w
	}
	goto f
s:
	ay = *(*int32)(unsafe.Add(a, uint32(g+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&1 == 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aA, 16928100)
		a = m.M
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(15 < uint32(p)) {
		aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
		h = aB * (1 - p&3)
		goto k
	}
	F = 3
	G = int32(uint32(p) >> (uint(F) % 32))
	H = p & F
	I = G<<2 + g
	aC = *(*int32)(unsafe.Add(a, uint32(I+8)))
	y = aC
	z = I + 4
	J = G + -1
D:
	if 3 < uint32(y) {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	q = aD | y<<30
	K = J + -1
	if 0 < K {
		y = q
		z = z + -4
		J = K
		goto D
	}
	if q < 0 {
		goto E
	}
	h = q * (1 - H)
	goto k
i:
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aE, 16800745)
	a = m.M
	goto j
E:
	if uint32(H) < 2 {
		goto i
	}
	L = -2147483648
	if q == L {
		N = L
		goto t
	}
	goto i
x:
	f = Fn2328(m, 19573120)
	a = m.M
	if f == 0 {
		d = 0
		goto c
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = S
	r = Fn770(m, S, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+28))) = r
	if r != 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T <= 1073741823 {
		goto G
	}
	d = 0
	goto c
F:
	V = 16
	W = r + V
	*(*int32)(unsafe.Add(a, uint32(f+20))) = W
	*(*int32)(unsafe.Add(a, uint32(f+V))) = W
	X = 8
	aK = *(*int32)(unsafe.Add(a, uint32(r+X)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aK
	*(*int32)(unsafe.Add(a, uint32(f+X))) = h
	d = f
	goto c
G:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		d = 0
		goto c
	}
	Fn2323(m, f)
	a = m.M
	d = 0
	goto c
y:
	ab = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if ab == 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if aM != 0 {
		b = 0
		goto a
	}
H:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, s, aO, 16896653)
	a = m.M
	b = aN
	goto a
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	af = -2
	C = Fn922(m, s, aS&af, n&af, aa)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u&1 != 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto o
	}
	Fn2323(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v&1 != 0 {
		b = C
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		b = C
		goto a
	}
	Fn2323(m, v)
	a = m.M
	b = C
	goto a
A:
	aj = Fn1792(m, l)
	a = m.M
	if aj != -1 {
		o = aj
		goto p
	}
	aW = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if ak == aW {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if al == 0 {
		goto e
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	aZ = Fn4470(m, al, aY)
	a = m.M
	if aZ == aX {
		goto e
	}
	Fn4460(m, D)
	a = m.M
	if ai != 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a0&3 == 2 {
		goto J
	}
	am = 2147483647
K:
	o = am
p:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		j = o
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		j = o
		goto g
	}
	Fn2323(m, l)
	a = m.M
	j = o
	goto g
e:
	o = -1
	goto p
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	a3 = Fn4459(m, D, ai, 16846570, w)
	a = m.M
	goto e
J:
	am = -2147483648
	goto K
L:
	a9 = Fn674(m, d, j)
	a = m.M
	if a9 < 0 {
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	ba = Fn920(m, 19722408, c+28, -2147483647, 0)
	a = m.M
	i = ba
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	a8 = Fn4454(m, a7, 16918933, c)
	a = m.M
	i = a6
	goto d
B:
	if uint32(j) <= uint32(h) {
		goto L
	}
	goto h
	goto h
}
func Fn7939(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4467(m, ar, 16902160)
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
		*(*int32)(unsafe.Add(a, uint32(j))) = 16881004
		aw = Fn4454(m, av, 16834061, j)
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
	Fn5281(m, x)
	a = m.M
	J = 8
	ax = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	ay = m.G0
	k = ay - 16
	m.G0 = k
	y = Fn9212(m, ax, k+J)
	a = m.M
	if y == 0 {
		goto s
	}
	if y == 76 {
		goto t
	}
	K = y
u:
	*(*int32)(unsafe.Add(a, _consts[53])) = K
	G = -1
v:
	m.G0 = k + 16
	if x != 0 {
		goto w
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = Fn774(m, f, 0)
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
	Fn5299(m, x)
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
	Fn4467(m, az, 16921923)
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
	Fn2323(m, l)
	a = m.M
f:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	if aA != 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125]))) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126]))) = b
G:
	e = O
	goto a
H:
	aZ = Fn776(m, b, d)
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
	aN = Fn4657(m)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = aO
	E = Fn9186(m, aK, Z+d, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn4658(m, aN)
	a = m.M
	if -1 < E {
		goto m
	}
	if ad != 27 {
		goto m
	}
	aP = Fn7545(m)
	a = m.M
	if aP == 0 {
		goto l
	}
	ae = 27
L:
	*(*int32)(unsafe.Add(a, _consts[53])) = ae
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
	Fn4467(m, aD, 16984571)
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
	Fn2582(m, b)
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
	aH = Fn673(m, p, h)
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
	B = Fn670(m, 0, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto W
	}
	g = -1
	goto c
U:
	aI = Fn816(m, o, h)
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
	C = Fn770(m, 0, h)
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
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn2323(m, r)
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
	Fn2323(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	if aV != 0 {
		goto Z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125]))) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126]))) = b
aa:
	e = 19619644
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
	aQ = *(*int32)(unsafe.Add(a, _consts[123]))
	aR = Fn4497(m, aQ)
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
	Fn2323(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	if aX != 0 {
		goto ab
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126]))) = b
ac:
	e = aS
	goto a
p:
	goto aa
Z:
	Fn2582(m, b)
	a = m.M
	goto p
q:
	goto ac
ab:
	Fn2582(m, b)
	a = m.M
	goto q
}
func Fn8008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, u, c, aB, i, v, w, x, G, y, H, d, aC, b, aD, aE int32
	var aF, j, aG, I, J, K, L, aH, z, A, N, aI, k, O, P, aJ int32
	var Q, l, R, S, T, U, aK, V, aL, W, e, X, n, Y, aM, o int32
	var aN, B, aO, Z, aa, C, ab, ac, aP, D, aQ, ad, aR, aS, aT, aU int32
	var E, ae, F, p, aV, q, f, af, ag, aW, ah, ai, aj, g, ak, r int32
	var al, am, an, ao, aX, ap, aq, aY, ar, as, aZ, at, au, av, a0, a1 int32
	var aw, s, ax, ay, t, a2, a3, a4, a5, az, h int32
	var a6 int64
	_, _ = aU, aZ
	aA = m.G0
	u = aA - 16
	m.G0 = u
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	v = l1 + 16
	w = aB + c
f:
	x = 0
	G = Fn4625(m, v, c, l2, x, 19908316, 1, 2, x, x, u+8)
	a = m.M
	if G != 0 {
		y = G
		H = w
		goto g
	}
	h = -1
a:
	m.G0 = u + 16
	return h
g:
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if H == 1 {
		e = 131072
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y+4)))
	b = Fn509(m, aC)
	a = m.M
	if b == 0 {
		goto q
	}
	if b != 0 {
		goto r
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	Q = -1
s:
	l = Q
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
	Fn2323(m, b)
	a = m.M
k:
	if l != -1 {
		e = l
		goto h
	}
q:
	T = -1
	U = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if V == U {
		W = U
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aL
t:
	if W != 0 {
		h = T
		goto a
	}
	e = T
h:
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	X = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = 19904408
	aM = m.G0
	o = aM - 16
	m.G0 = o
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if aN&2 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if B == 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if aO == Y {
		E = B
		goto m
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(n+172)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aa < 2 {
		goto l
	}
	C = Z + 20
	ab = aa + -1
v:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if aP&2 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(ac+448)))
	if D == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D+44)))
	if aQ == Y {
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
	aR = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = Fn4454(m, aT, 16899538, o)
	a = m.M
	E = aS
m:
	m.G0 = o + 16
	ae = 12
	F = *(*int32)(unsafe.Add(a, uint32(E+ae)))
	p = 0
	aV = m.G0
	q = aV - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	f = Fn920(m, 19719576, q+ae, -2147483647, p)
	a = m.M
	if f == p {
		g = p
		goto b
	}
	if f == 19571608 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto o
	}
	Fn2323(m, f)
	a = m.M
o:
	aW = *(*int32)(unsafe.Add(a, uint32(F+4)))
	Fn4467(m, aW, 16996857)
	a = m.M
	g = p
b:
	m.G0 = q + 16
	if g == 0 {
		h = X
		goto a
	}
	ak = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
x:
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	if r == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto c
	}
	Fn2323(m, r)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = e
	ao = 0
	if ao < e {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aX, 16884299)
	a = m.M
	t = -1
d:
	if t < 0 {
		h = X
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(F+32)))
	if a2 != a3 {
		az = ao
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(F+48)))
	az = base.B2i32(a4 == a5)
z:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = az
	h = 0
	goto a
p:
	i = l1 + 16
	if i == 0 {
		v = i
		w = c
		goto f
	}
	if 2 <= uint32(c+-1) {
		v = i
		w = c
		goto f
	}
	y = i
	H = c
	goto g
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if aE&1 == 0 {
		aF = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aF, 16928100)
		a = m.M
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		aG = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = aG * (1 - j&3)
		goto j
	}
	I = 3
	J = int32(uint32(j) >> (uint(I) % 32))
	K = j & I
	L = J<<2 + b
	aH = *(*int32)(unsafe.Add(a, uint32(L+8)))
	z = aH
	A = L + 4
	N = J + -1
A:
	if 3 < uint32(z) {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	k = aI | z<<30
	O = N + -1
	if 0 < O {
		z = k
		A = A + -4
		N = O
		goto A
	}
	if k < 0 {
		goto B
	}
	l = k * (1 - K)
	goto j
e:
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aJ, 16800745)
	a = m.M
	goto i
B:
	if uint32(K) < 2 {
		goto e
	}
	P = -2147483648
	if k == P {
		Q = P
		goto s
	}
	goto e
w:
	ah = *(*int32)(unsafe.Add(a, _consts[90]))
	if !(ah <= 1073741823) {
		g = 19571608
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, _consts[90])) = ai
	if ai != 0 {
		g = 19571608
		goto b
	}
	aj = 19571608
	Fn2323(m, aj)
	a = m.M
	g = aj
	goto b
y:
	ap = l0 + 48
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 0 {
		ar = e
		goto C
	}
	Fn2582(m, aq)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ar = aY
C:
	as = Fn2579(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap))) = as
	if as == 0 {
		aZ = Fn4493(m)
		a = m.M
		t = -1
		goto d
	}
	at = l0 + 96
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto D
	}
	Fn5712(m, au)
	a = m.M
D:
	av = Fn5711(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at))) = av
	if av == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[85]))
		Fn4467(m, a0, 16872276)
		a = m.M
		t = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aw = a1 + -1
	s = aw
E:
	ax = 1
	if s&ax != 0 {
		s = s >> (uint(ax) % 32)
		goto E
	}
	if s != 0 {
		goto F
	}
	ay = aw
G:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ay
	a6 = Fn8033(m, l0)
	a = m.M
	if a6 != -1 {
		goto H
	}
	Fn4479(m)
	a = m.M
H:
	t = 0
	goto d
F:
	ay = 0
	goto G
}
func Fn8089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4467(m, k, 16798682)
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
	e = Fn920(m, 19719576, b+12, -2147483647, 0)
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
	Fn2323(m, c)
	a = m.M
d:
	if e != 0 {
		goto i
	}
	d = -1
	goto a
g:
	Fn4467(m, k, 16930704)
	a = m.M
	d = -1
	goto a
i:
	p = Fn2345(m, e)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
	a = m.M
c:
	i = Fn4108(m, l1, l2, 16847156)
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
	u = 19571624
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
	w = Fn922(m, J, H, F, b)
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
	Fn2323(m, g)
	a = m.M
	goto b
k:
	u = 19571608
	goto l
}
func Fn8108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, as, at, au, av, aw, d, ax, ay, F, j, G, H, I, J, K int32
	var L, N, az, aA, aB, k, e, x, O, aC, P, y, Q, R, c, S int32
	var T, U, aD, V, p, W, X, q, aE, r, s, Y, Z, t, aF, u int32
	var f, z, aa, aG, ab, A, ac, ad, l, aH, aI, ae, n, aJ, v, g int32
	var B, af, aK, ag, C, ah, ai, b, D, aj, h, aL, E, ak, w, al int32
	var am, an, ao, o, ap, aq, i int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(0 < ar) {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, at, 16798682)
		a = m.M
		return as
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != 0 {
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, aw, 16930704)
		a = m.M
		return av
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ay, 16930704)
		a = m.M
		return ax
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
l:
	j = Fn2349(m, d, 19708364)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if j == 0 {
		return 0
	}
	I = Fn2345(m, j)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	L = 0
	if I < L {
		i = L
		goto a
	}
	N = 19619644
	if I != 0 {
		i = N
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if az != 0 {
		i = N
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if aA == 0 {
		goto c
	}
	aB = m.G0
	k = aB - 16
	m.G0 = k
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e != 0 {
		goto m
	}
	x = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x < aC {
		goto n
	}
	Fn4467(m, O, 16798682)
	a = m.M
	c = x
d:
	m.G0 = k + 16
	if c == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	q = 0
	aE = m.G0
	r = aE - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l0
	s = Fn920(m, 19712252, r+12, -2147483647, q)
	a = m.M
	if s != 0 {
		goto p
	}
	t = -1
g:
	m.G0 = r + 16
	if t < 0 {
		goto q
	}
	aF = m.G0
	u = aF - 16
	m.G0 = u
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f != 0 {
		goto r
	}
	z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z < aG {
		goto s
	}
	Fn4467(m, aa, 16798682)
	a = m.M
	l = z
e:
	m.G0 = u + 16
	return l
a:
	return i
o:
	U = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aD + 88
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	if p == U {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto h
	}
	Fn2323(m, p)
	a = m.M
h:
	goto c
m:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
t:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	y = Fn920(m, 19704672, k+8, -2147483646, 0)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		c = y
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		c = y
		goto d
	}
	Fn2323(m, e)
	a = m.M
	c = y
	goto d
n:
	Fn4467(m, O, 16930704)
	a = m.M
	c = x
	goto d
q:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = aI + 88
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH
	aJ = m.G0
	v = aJ - 16
	m.G0 = v
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g != 0 {
		goto u
	}
	B = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B < aK {
		goto v
	}
	Fn4467(m, af, 16798682)
	a = m.M
	b = B
f:
	m.G0 = v + 16
	if n != 0 {
		goto w
	}
	return b
p:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		t = q
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		t = q
		goto g
	}
	Fn2323(m, s)
	a = m.M
	t = q
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	A = Fn920(m, 19708336, u+12, -2147483647, 0)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		l = A
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		l = A
		goto e
	}
	Fn2323(m, f)
	a = m.M
	l = A
	goto e
s:
	Fn4467(m, aa, 16930704)
	a = m.M
	l = z
	goto e
u:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = g
	C = Fn920(m, 19708336, v+12, -2147483647, 0)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		b = C
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		b = C
		goto f
	}
	Fn2323(m, g)
	a = m.M
	b = C
	goto f
v:
	Fn4467(m, af, 16930704)
	a = m.M
	b = B
	goto f
w:
	if n == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = D + 88
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	if h != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
k:
	o = 0
	if b == o {
		i = o
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		i = o
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		i = o
		goto a
	}
	Fn2323(m, b)
	a = m.M
	i = o
	goto a
b:
	goto k
z:
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL == 0 {
		goto A
	}
	E = D + 88
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	Fn1187(m, h, n)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	if w == ak {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto b
	}
	Fn2323(m, w)
	a = m.M
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(D+88))) = n
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
	goto b
}
func Fn8138(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, an, e, ao, ap, aq, ar, as, F, at, G, au, c, H, I, q int32
	var f, s, av, J, K, l, L, aw, t, ax, ay, N, O, P, Q, az int32
	var R, S, T, n, U, aA, aB, aC, u, v, w, aD, x, i, V, aE int32
	var aF, y, aG, aH, W, X, Y, Z, aa, r, aI, ab, aJ, aK, aL, g int32
	var ac, aM, b, aN, aO, ad, ae, af, z, o, ag, p, ah, aP, A, aQ int32
	var B, j, ai, aj, aR, ak, aS, aT, aU, aV, C, h, D, k, aW, al int32
	var am, d int32
	_, _ = ax, aH
	E = 0
	an = m.G0
	e = an - 16
	m.G0 = e
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if E < ao {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ap, 16798682)
	a = m.M
	d = E
a:
	m.G0 = e + 16
	return d
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if aq != 0 {
		ar = 0
		as = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, as, 16902160)
		a = m.M
		d = ar
		goto a
	}
	F = l0 + 24
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if at == 1 {
		n = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	G = l0 + 28
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	c = Fn3265(m, au)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = -1
	if c == H {
		n = I
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = q + 1
	if f < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(s)>>1)) <= uint32(f) {
		goto l
	}
	l = q + 2
f:
	if 1073741823 < uint32(l) {
		goto e
	}
	L = l0 + 8
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	t = Fn2581(m, aw, l<<2)
	a = m.M
	if t != 0 {
		goto m
	}
	ax = Fn4493(m)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		n = I
		goto c
	}
	O = -1
	P = N + O
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		n = O
		goto c
	}
	Fn2323(m, c)
	a = m.M
	U = -1
o:
	if U < 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+52)))
	if aA != aC {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	v = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < u {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, _consts[21]))
	D = aD
r:
	if D == 0 {
		goto d
	}
	k = D
s:
	aW = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aW == 0 {
		goto t
	}
	d = k
	goto a
d:
	d = 0
	goto a
c:
	U = n
	goto o
g:
	az = Fn3321(m, c, Q, q, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	if az != 0 {
		goto u
	}
	T = -1
v:
	n = T
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l
	Q = t
	goto g
e:
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ay, 16905793)
	a = m.M
	goto n
l:
	if !(uint32(s) <= uint32(f)) {
		av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Q = av
		goto g
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(s), float64(1.125)), base.F64_convert_i32_u(f)) != 0 {
		goto w
	}
	J = 3
	if uint32(f) < 9 {
		goto x
	}
	K = 6
y:
	l = int32(uint32(f)>>(uint(J)%32)) + f + K
	goto f
w:
	l = q + 2
	goto f
x:
	K = J
	goto y
u:
	T = 0
	goto v
q:
	Y = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	aa = 2
	r = Z + u<<(uint(aa)%32)
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l0+35))))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l0+34))))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	g = Z + w<<(uint(aa)%32)
	ac = Fn8063(m, aJ, aK, aL, 4, g, r, e+Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac < ab {
		goto z
	}
	b = ac
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + b
	if -1 < b {
		goto B
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aO, 16884468)
	a = m.M
	h = aN
b:
	D = h
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	x = 0
	i = Fn920(m, 19719700, e+12, -2147483647, x)
	a = m.M
	if i == x {
		d = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if aE&16 != 0 {
		k = i
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	y = 0
	aG = *(*int32)(unsafe.Add(a, _consts[123]))
	aH = Fn4454(m, aG, 17023640, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = y
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		d = y
		goto a
	}
	Fn2323(m, i)
	a = m.M
	d = y
	goto a
z:
	b = u - w
	goto A
B:
	switch int32(3) {
	case 0:
		goto C
	case 1:
		goto D
	default:
	case 3:
		goto E
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aV, 16921526)
	a = m.M
	C = aU
i:
	h = C
	goto b
E:
	aT = Fn3318(m, g, b)
	a = m.M
	h = aT
	goto b
D:
	aS = Fn3317(m, g, b)
	a = m.M
	h = aS
	goto b
C:
	switch b {
	case 0:
		C = 19697544
		goto i
	case 1:
		goto F
	default:
	}
	z = g + b
	o = g
G:
	ag = 127
	if uint32(z) <= uint32(o) {
		B = ag
		goto j
	}
	if o&3 == 0 {
		goto H
	}
	A = o
I:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if -1 < aQ {
		o = A + 1
		goto G
	}
J:
	B = 255
j:
	j = Fn3297(m, b, B)
	a = m.M
	if j != 0 {
		goto K
	}
	h = 0
	goto b
F:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	ae = ad & 255
	if ad < 0 {
		goto L
	}
	af = ae*24 + 19724404
M:
	h = af
	goto b
L:
	af = ae<<5 + 19723380
	goto M
H:
	p = o
N:
	ah = p + 4
	if uint32(z) < uint32(ah) {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if aP&-2139062144 == 0 {
		p = ah
		goto N
	}
	goto J
O:
	if p == z {
		B = ag
		goto j
	}
	A = p
	goto I
K:
	ai = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ai&32 == 0 {
		goto P
	}
	if ai&64 != 0 {
		goto Q
	}
	aj = 28
R:
	ak = j + aj
S:
	if b == 0 {
		C = j
		goto i
	}
	base.MemoryCopy(m, ak, g, b)
	h = j
	goto b
P:
	aR = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ak = aR
	goto S
Q:
	aj = 20
	goto R
t:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
	goto d
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, n, u, ai, aj, v, D, ak, al, am, an, ao, ap, aq, o, p int32
	var ar, as, w, at, E, au, F, av, aw, ax, b, ay, x, G, az, H int32
	var aA, c, I, J, q, e, y, aB, K, L, g, N, aC, z, aD, aE int32
	var O, P, Q, R, aF, S, T, U, h, V, W, i, A, X, Y, j int32
	var Z, aG, aa, aH, aI, aJ, r, s, aK, aL, k, aM, ab, t, ac, ad int32
	var f, aN, ae, af, B, C, ag, l, aO, aP, d int32
	_, _, _, _, _ = ax, aD, aI, aM, aN
	ah = m.G0
	n = ah - 16
	m.G0 = n
	if uint32(l2) < 2 {
		goto l
	}
	u = 0
	ai = Fn4626(m, 16891252, l2, u, 1)
	a = m.M
	if ai == u {
		d = u
		goto a
	}
l:
	if 1 <= l2 {
		goto m
	}
	v = 19619644
n:
	D = 0
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if D < ak {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, al, 16798682)
	a = m.M
	d = D
a:
	m.G0 = n + 16
	return d
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = aj
	goto n
o:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if am != 0 {
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ao, 16902160)
		a = m.M
		d = an
		goto a
	}
	if v != 19619644 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = ap
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ay <= b {
		goto d
	}
	x = 0
	G = l0 + 24
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if az == 1 {
		h = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	H = l0 + 28
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	c = Fn3265(m, aA)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = -1
	if c == I {
		h = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = q + 1
	if e < 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(y)>>1)) <= uint32(e) {
		goto r
	}
	g = q + 2
f:
	if 1073741823 < uint32(g) {
		goto e
	}
	N = l0 + 8
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	z = Fn2581(m, aC, g<<2)
	a = m.M
	if z != 0 {
		goto s
	}
	aD = Fn4493(m)
	a = m.M
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		h = J
		goto b
	}
	P = -1
	Q = O + P
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		h = P
		goto b
	}
	Fn2323(m, c)
	a = m.M
	V = -1
u:
	if V < 0 {
		d = x
		goto a
	}
	if b < -1 {
		goto g
	}
	W = 1
	i = b + W
	A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(A)>>(uint(W)%32))) <= uint32(i) {
		goto v
	}
	j = b + 2
h:
	if 1073741823 < uint32(j) {
		goto g
	}
	Z = l0 + 8
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = Fn2581(m, aG, j<<2)
	a = m.M
	if aa != 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = Fn1228(m, aH)
	a = m.M
	d = x
	goto a
p:
	aq = m.G0
	o = aq - 16
	m.G0 = o
	p = Fn1789(m, v, o+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ar == 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, as, 16876685)
	a = m.M
x:
	m.G0 = o + 16
	if p != -1 {
		goto y
	}
	w = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if E == w {
		F = w
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = au
z:
	if F != 0 {
		d = w
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = Fn4454(m, aw, 16919314, n)
	a = m.M
	d = av
	goto a
y:
	if -1 < p {
		b = p
		goto q
	}
	goto A
g:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aP, 16905793)
	a = m.M
	d = aO
	goto a
d:
	if 1029 < uint32(b+5) {
		goto B
	}
	l = b<<4 + 19674560
c:
	d = l
	goto a
b:
	V = h
	goto u
i:
	aF = Fn3321(m, c, R, q, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if aF != 0 {
		goto C
	}
	U = -1
D:
	h = U
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = g
	R = z
	goto i
e:
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aE, 16905793)
	a = m.M
	goto t
r:
	if !(uint32(y) <= uint32(e)) {
		aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		R = aB
		goto i
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(y), float64(1.125)), base.F64_convert_i32_u(e)) != 0 {
		goto E
	}
	K = 3
	if uint32(e) < 9 {
		goto F
	}
	L = 6
G:
	g = int32(uint32(e)>>(uint(K)%32)) + e + L
	goto f
E:
	g = q + 2
	goto f
F:
	L = K
	goto G
C:
	U = 0
	goto D
k:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = b
	goto d
v:
	if uint32(i) < uint32(A) {
		goto k
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(A), float64(1.125)), base.F64_convert_i32_u(i)) != 0 {
		goto H
	}
	X = 3
	if b < 8 {
		goto I
	}
	Y = 6
J:
	j = int32(uint32(i)>>(uint(X)%32)) + i + Y
	goto h
H:
	j = b + 2
	goto h
I:
	Y = X
	goto J
w:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = j
	goto k
B:
	if 2147483646 < uint32(b+1073741823) {
		goto K
	}
	aJ = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	if s == aJ {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11]))) = aL + -1
	Fn2386(m, s)
	a = m.M
	t = s
M:
	ac = b >> 31
	*(*int32)(unsafe.Add(a, uint32(t+12))) = b ^ ac - ac
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(t+ad))) = int32(uint32(b)>>30)&2 | ad
	l = t
	goto c
K:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto N
	}
	aN = Fn4493(m)
	a = m.M
	l = 0
	goto c
L:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		aM = Fn4493(m)
		a = m.M
		l = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ab + 1
O:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	t = k
	goto M
N:
	ae = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = af + 1
P:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	B = f + 12
	C = b ^ ae - ae
Q:
	*(*int32)(unsafe.Add(a, uint32(B))) = C & 1073741823
	ag = int32(uint32(C) >> 30)
	if ag != 0 {
		B = B + 4
		C = ag
		goto Q
	}
	l = f
	goto c
}
func Fn8305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	P = Fn4625(m, l2, l3, k, l4, 19916792, 1, 3, k, k, A+4)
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
	at = 16893528
t:
	bj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = Fn4454(m, bl, at, v)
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
	b = Fn4589(m, az, (int32(uint32(J)>>14)&1+base.B2i32(J&24 != av))<<3)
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
	Fn2386(m, b)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if bq&4 == 0 {
		goto g
	}
	Fn2054(m, b, e)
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
	aD = Fn2579(m, aC<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aD
	if aD != 0 {
		goto y
	}
x:
	bs = Fn4493(m)
	a = m.M
c:
	aL = b + 112
	bw = *(*int32)(unsafe.Add(a, uint32(aL)))
	Fn2582(m, bw)
	a = m.M
	y = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = y
	aM = b + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bx == y {
		O = y
		goto h
	}
	Fn519(m, aM)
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
	Fn2323(m, b)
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
	d = Fn509(m, a7)
	a = m.M
	if d == 0 {
		goto C
	}
	if d != 0 {
		goto D
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, d)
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
	c = Fn509(m, R)
	a = m.M
	if c == 0 {
		goto H
	}
	if c != 0 {
		goto I
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, c)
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
		Fn4467(m, a0, 16928100)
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
	Fn4467(m, a4, 16800745)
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
		Fn4467(m, ba, 16928100)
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
	Fn4467(m, be, 16800745)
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
	at = 16899772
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aE = b + 32
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	w = Fn8271(m, l, f+12, f+8, f+4, aE)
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
		Fn4467(m, bt, 16798079)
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
	Fn4467(m, bu, 16798130)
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
func Fn8356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aj = Fn4610(m, l1+16, ai, l2, 0, 16932210, 19918240, g+12)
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
	Fn4467(m, an, 16904298)
	a = m.M
	c = am
a:
	m.G0 = b + 48
	return c
b:
	Fn4503(m, 16938006, 1435)
	a = m.M
	z = 0
	goto i
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h != 0 {
		goto m
	}
	C = 19619644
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
	aw = Fn5582(m, av, 16932237, 16963174, b)
	a = m.M
	m.G0 = p + F
	if aw < 0 {
		c = E
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q != 19619644 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+20)))
	G = Fn8357(m, ax)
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
	D = 19619644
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
	Fn4467(m, ar, 16902511)
	a = m.M
	c = aq
	goto a
c:
	r = 19731580
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	az = Fn5357(m, L, 1024)
	a = m.M
	if az != 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4467(m, aA, 16807987)
	a = m.M
	l = -1
d:
	Y = *(*int32)(unsafe.Add(a, _consts[156]))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, _consts[156])) = Z
	if Z != 0 {
		goto f
	}
	Fn2323(m, r)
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
		aC = *(*int32)(unsafe.Add(a, _consts[157]))
		Fn4467(m, aC, 16852150)
		a = m.M
		l = -1
		goto d
	}
	if K != 0 {
		aD = Fn8354(m, d, I, r, J, K)
		a = m.M
		l = aD
		goto d
	}
	aE = 920
	s = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if s != 0 {
		goto q
	}
	N = 1
r:
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(N)
	if s == 0 {
		goto s
	}
	aF = Fn5057(m, 19666088, -1, 0)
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	aH = base.B2i32(j == 1)
	if j == 1 {
		goto t
	}
	Q = j
u:
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(Q)
	if j == 1 {
		goto v
	}
	Fn5083(m, 19666088)
	a = m.M
v:
	R = Fn8354(m, d, I, r, J, 0)
	a = m.M
	if -1 < R {
		v = R
		goto g
	}
	aI = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if t != 0 {
		goto w
	}
	S = 1
x:
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(S)
	if t == 0 {
		goto y
	}
	aJ = Fn5057(m, 19666088, -1, 0)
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	aL = base.B2i32(k == 1)
	if k == 1 {
		goto A
	}
	W = k
B:
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(W)
	X = -1
	if k == 1 {
		v = X
		goto g
	}
	Fn5083(m, 19666088)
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
	Fn2323(m, n)
	a = m.M
	c = w
	goto a
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, aa, w, b, ab, ac, ad, ae, g, af, x, y, z, ag, A, ah int32
	var ai, h, aj, c, ak, al, B, am, C, D, E, F, l, n, o, G int32
	var d, H, i, I, p, J, j, K, L, N, q, O, r, P, Q, R int32
	var S, s, t, e, T, k, U, V, an, W, ao, ap, aq, u, X, Y int32
	var Z, f int32
	var ar int64
	if l2 == 2 {
		goto k
	}
	v = 2
	aa = Fn4626(m, 16840896, l2, v, v)
	a = m.M
	if aa == 0 {
		return 0
	}
k:
	w = 4
	b = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	ab = *(*int32)(unsafe.Add(a, uint32(b+w)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+84)))
	if !(ac < 0) {
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ae, 16817761)
		a = m.M
		return ad
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	x = Fn617(m, af, b, g)
	a = m.M
	if x < 1 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
c:
	f = b
a:
	return f
l:
	z = 0
	if x < z {
		f = z
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	A = Fn617(m, ag, g, b)
	a = m.M
	if !(A < 1) {
		ah = 0
		ai = *(*int32)(unsafe.Add(a, _consts[85]))
		Fn4467(m, ai, 16902605)
		a = m.M
		return ah
	}
	h = 0
	if A < h {
		f = h
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = Fn2349(m, g, 19704332)
	a = m.M
	if c == 0 {
		f = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+4)))
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == al {
		goto m
	}
	B = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, am, 16893789)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		f = B
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		f = B
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
m:
	E = c + 8
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		n = F
		goto e
	}
	l = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	if l != 0 {
		n = l
		goto e
	}
	T = -1
n:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < T {
		goto o
	}
	if 1073741823 < k {
		f = h
		goto a
	}
	U = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		f = h
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
e:
	o = -1
	G = 0
	d = Fn3643(m, n, G)
	a = m.M
	if d == G {
		e = o
		goto b
	}
	H = 0
	i = Fn2236(m, 19920776, d, H, H)
	a = m.M
	if i != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		e = o
		goto b
	}
	p = -1
	J = I + p
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J == 0 {
		s = d
		t = p
		goto d
	}
	e = p
b:
	T = e
	goto n
d:
	Fn2323(m, s)
	a = m.M
	e = t
	goto b
p:
	j = Fn3643(m, b, i)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	if j != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		e = o
		goto b
	}
	q = -1
	O = N + q
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		s = d
		t = q
		goto d
	}
	e = q
	goto b
q:
	r = Fn2690(m, n, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		e = r
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		e = r
		goto b
	}
	s = j
	t = r
	goto d
o:
	if 1073741823 < k {
		goto h
	}
	V = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	W = an + 8
	ar = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = ar + 1
	ao = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+84)))
	if -1 < ap {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+84)))
	u = aq & 96
	if u == 0 {
		goto i
	}
	X = 96
	Y = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if Y&256 != 0 {
		goto j
	}
	if Y&X == u {
		goto j
	}
	Fn2854(m, b)
	a = m.M
j:
	Fn2924(m, b, X, u)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	goto c
}
func Fn8618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, W, g, X, u, v, d, w, l, Y, n, x, y, z, Z, aa int32
	var ab, h, i, ac, ad, A, B, o, e, C, D, E, F, G, p, H int32
	var ae, I, af, c, q, ag, J, j, ah, K, L, f, r, N, ai, s int32
	var O, P, Q, R, S, T, U, t, V, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 1 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(W+16)))
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if X != 19637168 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
l:
	if 1 <= u {
		goto m
	}
	return l1
a:
	return k
j:
	if b != 0 {
		goto n
	}
	c = 19731580
b:
	if c != 0 {
		goto o
	}
	return 0
k:
	Z = Fn2349(m, l1, g)
	a = m.M
	return Z
m:
	d = l1
	w = u
	l = g + 16
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = Fn2349(m, d, Y)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	if n == 0 {
		goto q
	}
	z = w + -1
	if z == 0 {
		k = n
		goto a
	}
	d = n
	w = z
	l = l + 4
	goto p
q:
	return 0
o:
	if b < 1 {
		goto f
	}
	q = 0
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = q << 2
	j = *(*int32)(unsafe.Add(a, uint32(ag+J+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ah != 19637168 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(j+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
t:
	if K < 1 {
		t = l1
		goto c
	}
	f = l1
	r = j + 16
	N = K
u:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Fn2349(m, f, ai)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	if s == 0 {
		goto d
	}
	Q = N + -1
	if Q == 0 {
		t = s
		goto c
	}
	f = s
	r = r + 4
	N = Q
	goto u
n:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(b) {
		goto v
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	h = ab + b<<3
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if i == aa {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11]))) = ad + -1
	Fn2386(m, i)
	a = m.M
	o = i
w:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	e = o
x:
	C = b << 2
	if C == 0 {
		goto y
	}
	base.MemoryFill(m, e+16, int32(0), C)
y:
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = e + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	H = e + -4
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ae&3
	I = D + 3824
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	c = e
	goto b
i:
	c = 0
	goto b
z:
	B = Fn4493(m)
	a = m.M
	if B != 0 {
		e = B
		goto x
	}
	goto i
h:
	A = Fn4590(m, 19637168, b)
	a = m.M
	if A != 0 {
		o = A
		goto w
	}
	goto i
v:
	if 536870907 < uint32(b) {
		goto z
	}
	goto h
f:
	k = c
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c+16+J))) = t
	V = q + 1
	if V != b {
		q = V
		goto r
	}
	goto f
d:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		k = S
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		k = S
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
s:
	R = Fn2349(m, l1, j)
	a = m.M
	if R != 0 {
		t = R
		goto c
	}
	goto d
	goto d
}
func Fn8661(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, aG, E, F, e, aH, G, H, f, aI, I, J, g, aJ, K int32
	var L, h, aK, N, O, i, aL, P, Q, j, aM, R, S, k, aN, T int32
	var U, l, aO, V, W, n, aP, X, Y, o, aQ, Z, aa, p, aR, ab int32
	var ac, ad, q, aS, ae, af, r, aT, ag, ah, s, aU, ai, aj, t, aV int32
	var ak, al, u, aW, am, an, v, aX, ao, ap, w, aY, aq, ar, x, aZ int32
	var as, at, y, a0, au, av, z, a1, aw, ax, A, a2, ay, az, B, a3 int32
	var aA, aB, C, a4, aC, aD, D, a5, aE, aF, b int32
	c = -1
	d = Fn1784(m, 16)
	a = m.M
	aG = Fn5134(m, l0, 16970224, d)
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	if aG < 0 {
		b = c
	} else {
		e = Fn1784(m, 1)
		a = m.M
		aH = Fn5134(m, l0, 16966413, e)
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
					Fn2323(m, e)
					a = m.M
				}
			}
		}
		if aH < 0 {
			b = c
		} else {
			f = Fn1784(m, 8)
			a = m.M
			aI = Fn5134(m, l0, 16966400, f)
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
						Fn2323(m, f)
						a = m.M
					}
				}
			}
			if aI < 0 {
				b = c
			} else {
				g = Fn1784(m, 2)
				a = m.M
				aJ = Fn5134(m, l0, 16966379, g)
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
							Fn2323(m, g)
							a = m.M
						}
					}
				}
				if aJ < 0 {
					b = c
				} else {
					h = Fn1784(m, 4)
					a = m.M
					aK = Fn5134(m, l0, 16964940, h)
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
								Fn2323(m, h)
								a = m.M
							}
						}
					}
					if aK < 0 {
						b = c
					} else {
						i = Fn1784(m, 1024)
						a = m.M
						aL = Fn5134(m, l0, 16964950, i)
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
									Fn2323(m, i)
									a = m.M
								}
							}
						}
						if aL < 0 {
							b = c
						} else {
							j = Fn1784(m, 64)
							a = m.M
							aM = Fn5134(m, l0, 16955582, j)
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
										Fn2323(m, j)
										a = m.M
									}
								}
							}
							if aM < 0 {
								b = c
							} else {
								k = Fn1784(m, 128)
								a = m.M
								aN = Fn5134(m, l0, 16947869, k)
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
											Fn2323(m, k)
											a = m.M
										}
									}
								}
								if aN < 0 {
									b = c
								} else {
									l = Fn1784(m, 134)
									a = m.M
									aO = Fn5134(m, l0, 16972408, l)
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
												Fn2323(m, l)
												a = m.M
											}
										}
									}
									if aO < 0 {
										b = c
									} else {
										n = Fn1784(m, 256)
										a = m.M
										aP = Fn5134(m, l0, 16948097, n)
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
													Fn2323(m, n)
													a = m.M
												}
											}
										}
										if aP < 0 {
											b = c
										} else {
											o = Fn1784(m, 512)
											a = m.M
											aQ = Fn5134(m, l0, 16957747, o)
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
														Fn2323(m, o)
														a = m.M
													}
												}
											}
											if aQ < 0 {
												b = c
											} else {
												p = Fn1784(m, 2048)
												a = m.M
												aR = Fn5134(m, l0, 16965582, p)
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
															Fn2323(m, p)
															a = m.M
														}
													}
												}
												if aR < 0 {
													b = c
												} else {
													ad = 0
													q = Fn1784(m, ad)
													a = m.M
													aS = Fn5134(m, l0, 16963841, q)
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
																Fn2323(m, q)
																a = m.M
															}
														}
													}
													if aS < 0 {
														b = c
													} else {
														r = Fn1784(m, 1)
														a = m.M
														aT = Fn5134(m, l0, 16955571, r)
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
																	Fn2323(m, r)
																	a = m.M
																}
															}
														}
														if aT < 0 {
															b = c
														} else {
															s = Fn1784(m, 2)
															a = m.M
															aU = Fn5134(m, l0, 16971047, s)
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
																		Fn2323(m, s)
																		a = m.M
																	}
																}
															}
															if aU < 0 {
																b = c
															} else {
																t = Fn1784(m, 3)
																a = m.M
																aV = Fn5134(m, l0, 16963945, t)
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
																			Fn2323(m, t)
																			a = m.M
																		}
																	}
																}
																if aV < 0 {
																	b = c
																} else {
																	u = Fn1784(m, 4)
																	a = m.M
																	aW = Fn5134(m, l0, 16956739, u)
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
																				Fn2323(m, u)
																				a = m.M
																			}
																		}
																	}
																	if aW < 0 {
																		b = c
																	} else {
																		v = Fn1784(m, 5)
																		a = m.M
																		aX = Fn5134(m, l0, 16955656, v)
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
																					Fn2323(m, v)
																					a = m.M
																				}
																			}
																		}
																		if aX < 0 {
																			b = c
																		} else {
																			w = Fn1784(m, 6)
																			a = m.M
																			aY = Fn5134(m, l0, 16971479, w)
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
																						Fn2323(m, w)
																						a = m.M
																					}
																				}
																			}
																			if aY < 0 {
																				b = c
																			} else {
																				x = Fn1784(m, 1)
																				a = m.M
																				aZ = Fn5134(m, l0, 16966407, x)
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
																							Fn2323(m, x)
																							a = m.M
																						}
																					}
																				}
																				if aZ < 0 {
																					b = c
																				} else {
																					y = Fn1784(m, 2)
																					a = m.M
																					a0 = Fn5134(m, l0, 16948946, y)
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
																								Fn2323(m, y)
																								a = m.M
																							}
																						}
																					}
																					if a0 < 0 {
																						b = c
																					} else {
																						z = Fn1784(m, 3)
																						a = m.M
																						a1 = Fn5134(m, l0, 16948962, z)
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
																									Fn2323(m, z)
																									a = m.M
																								}
																							}
																						}
																						if a1 < 0 {
																							b = c
																						} else {
																							A = Fn1784(m, 4)
																							a = m.M
																							a2 = Fn5134(m, l0, 16971649, A)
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
																										Fn2323(m, A)
																										a = m.M
																									}
																								}
																							}
																							if a2 < 0 {
																								b = c
																							} else {
																								B = Fn1784(m, 5)
																								a = m.M
																								a3 = Fn5134(m, l0, 16965601, B)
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
																											Fn2323(m, B)
																											a = m.M
																										}
																									}
																								}
																								if a3 < 0 {
																									b = c
																								} else {
																									C = Fn1784(m, 12)
																									a = m.M
																									a4 = Fn5134(m, l0, 16968700, C)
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
																												Fn2323(m, C)
																												a = m.M
																											}
																										}
																									}
																									if a4 < 0 {
																										b = c
																									} else {
																										D = Fn1784(m, 15)
																										a = m.M
																										a5 = Fn5134(m, l0, 16966489, D)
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
																													Fn2323(m, D)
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
func Fn8717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, s, Z, v, t, aa, w, x, y, o, z, A, b, B, ab, ac int32
	var ad, ae, p, c, C, h, i, q, D, af, ag, ah, ai, aj, ak, l int32
	var d, E, F, al, e, am, G, H, an, ao, I, J, ap, aq, K, L int32
	var ar, as, N, O, at, au, P, Q, av, aw, R, S, ax, ay, T, U int32
	var az, aA, f, V, n, aB, aC, g, j, k, W, X, r, Y int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(s) < uint32(Z) {
		goto d
	}
	v = int32(uint32(u) >> 2)
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = t - aa + 262
	if uint32(t) < uint32(w) {
		goto f
	}
	x = w
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(y) < uint32(o) {
		goto h
	}
	z = o
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = A + t
	B = b + s
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B+-1))))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = l1
	c = s
	C = v
	h = ab
	i = ac
j:
	q = A + p
	D = q + c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if af != h&255 {
		g = c
		j = h
		k = i
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D+-1))))
	if ag != i&255 {
		g = c
		j = h
		k = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ah != ai {
		g = c
		j = h
		k = i
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aj != ak {
		g = c
		j = h
		k = i
		goto b
	}
	l = 0
k:
	d = b + l
	E = 3
	F = d + E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	e = q + l
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+E))))
	if al != am {
		f = F
		goto a
	}
	G = 4
	H = d + G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+G))))
	if an != ao {
		f = H
		goto a
	}
	I = 5
	J = d + I
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	if ap != aq {
		f = J
		goto a
	}
	K = 6
	L = d + K
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+K))))
	if ar != as {
		f = L
		goto a
	}
	N = 7
	O = d + N
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+N))))
	if at != au {
		f = O
		goto a
	}
	P = 8
	Q = d + P
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+P))))
	if av != aw {
		f = Q
		goto a
	}
	R = 9
	S = d + R
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e+R))))
	if ax != ay {
		f = S
		goto a
	}
	T = l + 8
	U = 10
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+U))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	if az != aA {
		goto l
	}
	if uint32(l+2) < 250 {
		l = T
		goto k
	}
l:
	f = b + T + 2
a:
	V = f - (b + 258)
	n = V + 258
	if n <= c {
		g = c
		j = h
		k = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = p
	if n < z {
		goto m
	}
	r = n
c:
	if uint32(r) < uint32(o) {
		goto n
	}
	Y = o
o:
	return Y
d:
	v = u
	goto e
f:
	x = 0
	goto g
h:
	z = y
	goto i
p:
	r = g
	goto c
b:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(ae+p&ad<<1))))
	if uint32(W) <= uint32(x) {
		r = g
		goto c
	}
	X = C + -1
	if X != 0 {
		p = W
		c = g
		C = X
		h = j
		i = k
		goto j
	}
	goto p
m:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+V+257))))
	g = n
	j = aB
	k = aC
	goto b
n:
	Y = r
	goto o
}
func Fn8751(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, f, D, ac, E, ad, F, ae, G, af, ag, i, j, k, l, n int32
	var o, H, I, p, b, q, r, J, ah, ai, aj, ak, K, L, N, c int32
	var s, O, t, g, u, d, v, w, x, h, y, e, z, al, A, P int32
	var Q, R, B, C, S, T, U, V, W, X, Y, Z, aa int32
	ab = m.G0
	f = ab - 320
	m.G0 = f
	if l2 == 0 {
		goto b
	}
	D = l0 + 16
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	E = l0 + 12
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	F = l0 + 8
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	G = l0 + 4
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = l1
	j = ac
	k = ad
	l = ae
	n = af
	o = ag
	H = 0
c:
	I = 0
	base.MemoryFill(m, f, I, int32(320))
	p = i
	b = f + -64
	q = I
d:
	if 15 < uint32(q) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	J = 8
	K = int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(J)%32)) ^ base.I32_rotr(r, J)
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	L = 4
	N = q + 1
	if N != 80 {
		p = p + L
		b = b + L
		q = N
		goto d
	}
	s = k
	t = j
	u = -40
	v = l
	x = f
	y = o
	z = n
	c = s
	O = t
	g = u
	d = v
	w = x
	h = y
	e = z
g:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	A = g + 40
	if uint32(A) < 20 {
		goto h
	}
	if 19 < uint32(g) {
		goto i
	}
	Q = (d^e)&c ^ d&e
j:
	if uint32(A) < 60 {
		goto k
	}
	R = -899497514
l:
	B = R
	C = Q
a:
	S = base.I32_rotl(e, int32(30))
	T = O + base.I32_rotl(h, int32(5)) + al + C + B
	U = g + 1
	if U != 40 {
		s = d
		t = c
		u = U
		v = S
		x = w + 4
		y = T
		z = h
		c = s
		O = t
		g = u
		d = v
		w = x
		h = y
		e = z
		goto g
	}
	V = c + j
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	W = d + k
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	X = S + l
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	Y = h + n
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	Z = T + o
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	aa = H + 1
	if aa != l2 {
		i = i + 64
		j = V
		k = W
		l = X
		n = Y
		o = Z
		H = aa
		goto c
	}
b:
	m.G0 = f + 320
	return
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ai = *(*int32)(unsafe.Add(a, uint32(b+52)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	K = base.I32_rotl(ah^ai^aj^ak, int32(1))
	goto f
i:
	P = d ^ e ^ c
	if uint32(A) < 40 {
		B = 1859775393
		C = P
		goto a
	}
	Q = P
	goto j
h:
	B = 1518500249
	C = (d^c)&e ^ c
	goto a
k:
	R = -1894007588
	goto l
}
func Fn8785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, f, p, q, g, r, s, t, x, u, v, h, d, e, c int32
	var i, j, k, l, n, o int32
	w = m.G0
	b = w - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(b))) = 3926247204440088280
	f = l2 & 63
	p = int32(uint32(l2) >> 6)
	if p == 0 {
	} else {
		q = p
		g = l1
		for {
			Fn8761(m, g, b)
			a = m.M
			r = q + -1
			if r != 0 {
				q = r
				g = g + 64
				continue
			}
			break
			break
		}
	}
	s = 0
	base.MemoryFill(m, b+32, s, int32(128))
	if f == s {
	} else {
		base.MemoryCopy(m, b+32, l1+l2-f, f)
	}
	t = b + 32
	x = 128
	*(*uint8)(unsafe.Add(a, uint32(t+f))) = uint8(x)
	if 55 < uint32(f) {
		u = 120
	} else {
		u = 56
	}
	v = int32(uint32(l2) >> 5)
	*(*int64)(unsafe.Add(a, uint32(t+u))) = base.I64_extend_i32_u(int32(uint32(l2)>>21)&255|l2<<27|v&65280|l2<<11&16711680)<<32 | base.I64_extend_i32_u(v&117440512)
	Fn8761(m, b+32, b)
	a = m.M
	if uint32(f) < 56 {
	} else {
		Fn8761(m, b+96, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = 16
	e = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((h^base.I32_rotr(h, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(h, c)
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((i^base.I32_rotr(i, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(i, c)
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((j^base.I32_rotr(j, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(j, c)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((k^base.I32_rotr(k, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(k, c)
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((l^base.I32_rotr(l, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(l, c)
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((n^base.I32_rotr(n, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(n, c)
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((o^base.I32_rotr(o, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(o, c)
	m.G0 = b + 160
	return
}
func Fn8820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, f, v, g, d, w, h, e, x, i, b, y, c, n, o, p int32
	var j, z, q, A, B, C, D, k, l, E, F, G, H, I, r int32
	var s, t int64
	u = l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	d = Fn9578(m, g)
	a = m.M
	if d == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if w&3 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, d, int32(0), g)
a:
	if d == 0 {
		r = 0
		goto d
	}
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	e = Fn9578(m, h)
	a = m.M
	if e == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4))))
	if x&3 == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), h)
b:
	if e == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	b = Fn9578(m, i)
	a = m.M
	if b == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if y&3 == 0 {
		goto c
	}
	if i == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), i)
c:
	if b != 0 {
		goto f
	}
	Fn9581(m, e)
	a = m.M
e:
	Fn9581(m, d)
	a = m.M
	return 0
g:
	Fn9581(m, e)
	a = m.M
	Fn9581(m, b)
	a = m.M
	Fn9581(m, d)
	a = m.M
	return 0
d:
	return r
f:
	c = Fn9578(m, 24)
	a = m.M
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	if f != 0 {
		goto h
	}
	s = 0
i:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	if f == 0 {
		o = n
		goto j
	}
	if f == 0 {
		goto k
	}
	base.MemoryCopy(m, d, l2, f)
k:
	o = f << 8
j:
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b+48))) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b+40))) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(b+32))) = -4942790177982912921
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = 4
	z = *(*int32)(unsafe.Add(a, uint32(p+j)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(q+j)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_wrap_i64(t) ^ 1013904242
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b+j))) = D ^ -1150833019
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A ^ 1541459225
	k = 24
	*(*int32)(unsafe.Add(a, uint32(b+k))) = C ^ 528734635
	*(*int32)(unsafe.Add(a, uint32(b+20))) = z ^ -1694144372
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b+l))) = B ^ 1359893119
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = E<<(uint(k)%32) | F<<(uint(l)%32) ^ base.I32_wrap_i64(int64(uint64(t)>>32)) ^ -1521486534
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G<<(uint(l)%32) | (o | H) | I<<(uint(k)%32) ^ 1779033703
	r = c
	goto d
h:
	s = 64
	goto i
}
func Fn8854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, h, o, p, q, f, c, y, d, g, e, z, A, B, C int32
	var r, D, E, i, F, s, G, t, j, H, I, k, u, J, l, K int32
	var L, N, v, n, O int32
	var w, P, Q, R int64
	_, _, _ = H, K, O
	x = m.G0
	b = x - 80
	m.G0 = b
	switch l0 + -11 {
	case 0, 2:
		i = 1
		goto b
	default:
	}
	if 13 <= uint32(l0) {
		goto c
	}
	if int32(base.Ui32(int32(6143))>>(uint(l0)%32))&1 == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[160]))))
	o = 1
	if h != 0 {
		goto e
	}
	f = 0
d:
	c = Fn9578(m, f)
	a = m.M
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if y&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), f)
a:
	if c == 0 {
		goto f
	}
	d = Fn8855(m, l0)
	a = m.M
	if d == 0 {
		goto g
	}
	g = Fn8855(m, l0)
	a = m.M
	if g != 0 {
		goto h
	}
	r = d
i:
	Fn9581(m, r)
	a = m.M
g:
	Fn9581(m, c)
	a = m.M
f:
	i = 4
b:
	m.G0 = b + 80
	return i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938287
	L = *(*int32)(unsafe.Add(a, _consts[159]))
	N = m.G0
	v = 16
	n = N - v
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	O = Fn9572(m, L, 17033876, b)
	a = m.M
	m.G0 = n + v
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16938287
	I = *(*int32)(unsafe.Add(a, _consts[159]))
	k = 16
	u = b + k
	J = m.G0
	l = J - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	K = Fn9572(m, I, 17033876, u)
	a = m.M
	m.G0 = l + k
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 109
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16938287
	F = *(*int32)(unsafe.Add(a, _consts[159]))
	s = b + 48
	G = m.G0
	t = 16
	j = G - t
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	H = Fn9572(m, F, 17035231, s)
	a = m.M
	m.G0 = j + t
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	Fn8856(m, l1, c, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	i = 0
	goto b
e:
	w = base.I64_extend_i32_u(h) * base.I64_extend_i32_u(o)
	p = base.I32_wrap_i64(w)
	if uint32(o|h) < 65536 {
		f = p
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(w)>>32)) != 0 {
		goto m
	}
	q = p
n:
	f = q
	goto d
m:
	q = -1
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))))
	e = Fn9578(m, 24)
	a = m.M
	if e != 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 14 <= uint32(z) {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9581(m, A)
	a = m.M
	Fn9581(m, d)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 14 <= uint32(B) {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn9581(m, C)
	a = m.M
	r = g
	goto i
}
func Fn8862(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, N, R, O, Q, k, am, S, T, an, U, V, W, j, X, Y int32
	var v, Z, aa, ab, ac, P, ad, b, ae, af, u, ag, ah, ai, aj, ak int32
	var w, av, ao, aw, x, ap, ax, l, ay, az, aq, al, aA, aB, ar, aC int32
	var as, aD, at, aE int32
	var y, z, A, B, C, D, n, o, p, q, r, s, t, E, F, G int64
	var H, I, J, K, L, c, d, e, f, g, h, i, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	_ = aA
	au = m.G0
	N = au - 16
	m.G0 = N
	switch l0 & 255 {
	case 0:
		goto b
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
	case 11, 13:
		goto a
	case 12:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1070
	*(*int32)(unsafe.Add(a, uint32(N))) = 16938287
	ay = *(*int32)(unsafe.Add(a, _consts[159]))
	az = m.G0
	aq = 16
	al = az - aq
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = N
	aA = Fn9572(m, ay, 17033876, N)
	a = m.M
	m.G0 = al + aq
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = N + 16
	return
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB
	ar = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l1+ar)))
	*(*int32)(unsafe.Add(a, uint32(l2+ar))) = aC
	as = 8
	aD = *(*int32)(unsafe.Add(a, uint32(l1+as)))
	*(*int32)(unsafe.Add(a, uint32(l2+as))) = aD
	at = 12
	aE = *(*int32)(unsafe.Add(a, uint32(l1+at)))
	*(*int32)(unsafe.Add(a, uint32(l2+at))) = aE
	goto a
m:
	ap = 64
	ax = m.G0
	l = ax - ap
	m.G0 = l
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = bb
	base.MemoryCopy(m, l2, l, ap)
	Fn8841(m, l, 64)
	a = m.M
	m.G0 = l + 64
	goto a
l:
	ao = 32
	aw = m.G0
	x = aw - ao
	m.G0 = x
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(x))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = a3
	base.MemoryCopy(m, l2, x, ao)
	Fn8841(m, x, 32)
	a = m.M
	m.G0 = x + 32
	goto a
k:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l2))) = aS
	goto a
j:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	goto a
i:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l2))) = aI
	goto a
h:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l2))) = aF
	goto a
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	F = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	G = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	H = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	I = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	J = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	K = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	*(*int64)(unsafe.Add(a, uint32(l2))) = L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	goto a
f:
	y = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	z = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	A = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	B = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	C = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = 56
	o = 65280
	p = 40
	q = 16711680
	r = 24
	s = 4278190080
	t = 8
	*(*int64)(unsafe.Add(a, uint32(l2))) = D<<(uint(n)%64) | D&o<<(uint(p)%64) | (D&q<<(uint(r)%64) | D&s<<(uint(t)%64)) | (int64(uint64(D)>>(uint(t)%64))&s | int64(uint64(D)>>(uint(r)%64))&q | (int64(uint64(D)>>(uint(p)%64))&o | int64(uint64(D)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = C<<(uint(n)%64) | C&o<<(uint(p)%64) | (C&q<<(uint(r)%64) | C&s<<(uint(t)%64)) | (int64(uint64(C)>>(uint(t)%64))&s | int64(uint64(C)>>(uint(r)%64))&q | (int64(uint64(C)>>(uint(p)%64))&o | int64(uint64(C)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = B<<(uint(n)%64) | B&o<<(uint(p)%64) | (B&q<<(uint(r)%64) | B&s<<(uint(t)%64)) | (int64(uint64(B)>>(uint(t)%64))&s | int64(uint64(B)>>(uint(r)%64))&q | (int64(uint64(B)>>(uint(p)%64))&o | int64(uint64(B)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = A<<(uint(n)%64) | A&o<<(uint(p)%64) | (A&q<<(uint(r)%64) | A&s<<(uint(t)%64)) | (int64(uint64(A)>>(uint(t)%64))&s | int64(uint64(A)>>(uint(r)%64))&q | (int64(uint64(A)>>(uint(p)%64))&o | int64(uint64(A)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = z<<(uint(n)%64) | z&o<<(uint(p)%64) | (z&q<<(uint(r)%64) | z&s<<(uint(t)%64)) | (int64(uint64(z)>>(uint(t)%64))&s | int64(uint64(z)>>(uint(r)%64))&q | (int64(uint64(z)>>(uint(p)%64))&o | int64(uint64(z)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = y<<(uint(n)%64) | y&o<<(uint(p)%64) | (y&q<<(uint(r)%64) | y&s<<(uint(t)%64)) | (int64(uint64(y)>>(uint(t)%64))&s | int64(uint64(y)>>(uint(r)%64))&q | (int64(uint64(y)>>(uint(p)%64))&o | int64(uint64(y)>>(uint(n)%64))))
	goto a
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = 8
	ae = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	af = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	u = 16
	ag = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = -16711936
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((ak^base.I32_rotr(ak, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ak, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = int32(uint32((aj^base.I32_rotr(aj, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(aj, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = int32(uint32((ai^base.I32_rotr(ai, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ai, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = int32(uint32((ah^base.I32_rotr(ah, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ah, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = int32(uint32((ag^base.I32_rotr(ag, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ag, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = int32(uint32((af^base.I32_rotr(af, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(af, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = int32(uint32((ae^base.I32_rotr(ae, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ae, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = int32(uint32((ad^base.I32_rotr(ad, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ad, b)
	goto a
d:
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = 8
	X = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	v = 16
	Z = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = -16711936
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((ac^base.I32_rotr(ac, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(ac, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = int32(uint32((ab^base.I32_rotr(ab, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(ab, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = int32(uint32((aa^base.I32_rotr(aa, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(aa, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = int32(uint32((Z^base.I32_rotr(Z, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(Z, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = int32(uint32((Y^base.I32_rotr(Y, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(Y, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = int32(uint32((X^base.I32_rotr(X, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(X, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = int32(uint32((W^base.I32_rotr(W, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(W, j)
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = 16
	Q = -16711936
	k = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((R^base.I32_rotr(R, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(R, k)
	am = 4
	S = *(*int32)(unsafe.Add(a, uint32(l1+am)))
	*(*int32)(unsafe.Add(a, uint32(l2+am))) = int32(uint32((S^base.I32_rotr(S, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(S, k)
	T = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	*(*int32)(unsafe.Add(a, uint32(l2+k))) = int32(uint32((T^base.I32_rotr(T, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(T, k)
	an = 12
	U = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	*(*int32)(unsafe.Add(a, uint32(l2+an))) = int32(uint32((U^base.I32_rotr(U, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(U, k)
	V = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	*(*int32)(unsafe.Add(a, uint32(l2+O))) = int32(uint32((V^base.I32_rotr(V, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(V, k)
	goto a
	goto a
}
func Fn8887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, i, j, c, z, k, A, B, l, C, D, g, n, o, p int32
	var d, E, q, F, r, G, s, t, u, v, H, w, x, I, h, e int32
	var J, K, L, f int32
	y = m.G0
	b = y - 1040
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	if i == 0 {
		goto b
	}
	j = b + 4
	base.MemoryFill(m, j, int32(255), int32(1024))
	c = l0 + 636
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1028)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	B = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, A, l1, j)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	*(*int32)(unsafe.Add(a, uint32(l0+272))) = l
	C = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + -1
	if B == k {
		h = l
		goto c
	}
	g = Fn8870(m, l0, 1908, 5238)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+256))) = g
	if g != 0 {
		goto d
	}
	n = l0 + 272
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto e
	}
	p = 1
	d = l0 + 636
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = E + p
	q = l0 + 260
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	m.T0[o].(func(*base.Module, int32))(m, F)
	a = m.M
	r = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G + -1
	f = p
a:
	m.G0 = b + 1040
	return f
b:
	f = 18
	goto a
c:
	if h == 0 {
		goto f
	}
	e = l0 + 636
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	m.T0[h].(func(*base.Module, int32))(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+272))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L + -1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = 0
	goto b
d:
	s = l0 + 268
	t = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	if t != 0 {
		goto g
	}
	v = u
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if H != 0 {
		goto i
	}
	w = 4466
j:
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b+4, v, l0)
	a = m.M
	if x == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = x
	f = u
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = 0
	f = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0+272)))
	h = I
	goto c
g:
	v = 4464
	goto h
i:
	w = 4465
	goto j
}
func Fn8928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = Fn9175(m, b+32, n)
	a = m.M
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	D = ae * 2147483647
	d = Fn9306(m, 16967737)
	a = m.M
	if d == n {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	O = Fn9523(m, d, b+32, 10)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[53])) = R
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
	W = Fn8881(m, l0, 19543520)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 17018742
	S = *(*int32)(unsafe.Add(a, _consts[159]))
	T = Fn9489(m, S, 17037585, b)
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
		*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4469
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
	y = Fn8931(m, l0, w, g, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = y
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4469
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
func Fn9111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[162]))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = *(*int32)(unsafe.Add(a, uint32(t<<5|int32(uint32(j)>>3)&28)+uint32(_consts[163])))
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[164]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = *(*int32)(unsafe.Add(a, uint32(y<<5|int32(uint32(o)>>3)&28)+uint32(_consts[163])))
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
func Fn9117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var q, f, r, g, a, p, b, s, z, A, B, C, t, u, k, D int32
	var E, l, F, G, v, w, n, H, I, o, J, K, x, h, i, c int32
	var e, y, j int32
	q = l2 - l1
	if q&1 != 0 {
		goto f
	}
	f = l2
g:
	r = f - l1
	if r < 2 {
		goto h
	}
	g = 0
	a = l1
	p = r
	b = g
i:
	s = int32(*(*uint8)(unsafe.Add(d, uint32(a+1))))
	switch s + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		h = a
		i = g
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto j
	default:
	}
	if s != 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	B = int32(*(*uint8)(unsafe.Add(d, uint32(l0+72+A))))
	switch B {
	case 0, 1, 8:
		h = a
		i = g
		goto b
	case 2:
		goto k
	default:
	case 4:
		goto l
	case 6:
		goto m
	case 7:
		goto e
	}
d:
	c = a + 2
	e = b
a:
	y = f - c
	if 1 < y {
		a = c
		p = y
		b = e
		goto i
	}
h:
	j = -1
c:
	return j
f:
	f = l1 + q&-2
	goto g
n:
	c = x
	e = b + -1
	goto a
b:
	*(*int32)(unsafe.Add(d, uint32(l3))) = h
	return i
l:
	v = -1
	w = 2
	n = a + w
	if f-n < w {
		j = v
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if H == 0 {
		goto o
	}
	c = n
	e = b
	goto a
k:
	t = -1
	u = 2
	k = a + u
	if f-k < u {
		j = t
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if D == 0 {
		goto p
	}
	c = k
	e = b
	goto a
e:
	if 4 <= uint32(p) {
		goto q
	}
	return -2
j:
	z = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if 253 < uint32(z) {
		h = a
		i = g
		goto b
	}
	goto d
m:
	if p == 2 {
		return -2
	}
	c = a + 3
	e = b
	goto a
q:
	C = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if C&252 != 220 {
		h = a
		i = g
		goto b
	}
	c = a + 4
	e = b
	goto a
p:
	E = int32(*(*uint8)(unsafe.Add(d, uint32(k))))
	if E != 33 {
		c = k
		e = b
		goto a
	}
	l = a + 4
	if f-l < 2 {
		j = t
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(d, uint32(a+5))))
	if F != 0 {
		c = l
		e = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if G != 91 {
		c = l
		e = b
		goto a
	}
	c = a + 6
	e = b + 1
	goto a
o:
	I = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if I != 93 {
		c = n
		e = b
		goto a
	}
	o = a + 4
	if f-o < 2 {
		j = v
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(a+5))))
	if J != 0 {
		c = o
		e = b
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(d, uint32(o))))
	if K != 62 {
		c = o
		e = b
		goto a
	}
	x = a + 6
	if b != 0 {
		goto n
	}
	h = x
	i = 42
	goto b
}
func Fn9145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var q, f, r, g, a, p, b, s, z, A, B, C, t, u, k, D int32
	var E, l, F, G, v, w, n, H, I, o, J, K, x, h, i, c int32
	var e, y, j int32
	q = l2 - l1
	if q&1 != 0 {
		goto f
	}
	f = l2
g:
	r = f - l1
	if r < 2 {
		goto h
	}
	g = 0
	a = l1
	p = r
	b = g
i:
	s = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	switch s + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		h = a
		i = g
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto j
	default:
	}
	if s != 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(a+1))))
	B = int32(*(*uint8)(unsafe.Add(d, uint32(l0+72+A))))
	switch B {
	case 0, 1, 8:
		h = a
		i = g
		goto b
	case 2:
		goto k
	default:
	case 4:
		goto l
	case 6:
		goto m
	case 7:
		goto e
	}
d:
	c = a + 2
	e = b
a:
	y = f - c
	if 1 < y {
		a = c
		p = y
		b = e
		goto i
	}
h:
	j = -1
c:
	return j
f:
	f = l1 + q&-2
	goto g
n:
	c = x
	e = b + -1
	goto a
b:
	*(*int32)(unsafe.Add(d, uint32(l3))) = h
	return i
l:
	v = -1
	w = 2
	n = a + w
	if f-n < w {
		j = v
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if H == 0 {
		goto o
	}
	c = n
	e = b
	goto a
k:
	t = -1
	u = 2
	k = a + u
	if f-k < u {
		j = t
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(k))))
	if D == 0 {
		goto p
	}
	c = k
	e = b
	goto a
e:
	if 4 <= uint32(p) {
		goto q
	}
	return -2
j:
	z = int32(*(*uint8)(unsafe.Add(d, uint32(a+1))))
	if 253 < uint32(z) {
		h = a
		i = g
		goto b
	}
	goto d
m:
	if p == 2 {
		return -2
	}
	c = a + 3
	e = b
	goto a
q:
	C = int32(*(*uint8)(unsafe.Add(d, uint32(a+2))))
	if C&252 != 220 {
		h = a
		i = g
		goto b
	}
	c = a + 4
	e = b
	goto a
p:
	E = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if E != 33 {
		c = k
		e = b
		goto a
	}
	l = a + 4
	if f-l < 2 {
		j = t
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if F != 0 {
		c = l
		e = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(d, uint32(a+5))))
	if G != 91 {
		c = l
		e = b
		goto a
	}
	c = a + 6
	e = b + 1
	goto a
o:
	I = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if I != 93 {
		c = n
		e = b
		goto a
	}
	o = a + 4
	if f-o < 2 {
		j = v
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(o))))
	if J != 0 {
		c = o
		e = b
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(d, uint32(a+5))))
	if K != 62 {
		c = o
		e = b
		goto a
	}
	x = a + 6
	if b != 0 {
		goto n
	}
	h = x
	i = 42
	goto b
}
func Fn9574(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, t, f, g, h, i, j, u, k, l, v, n, w int32
	var o, p, q, x, r, y, s, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q float64
	_ = y
	switch l1 + -9 {
	case 0:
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
	default:
	}
s:
	return
a:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto s
r:
	y = Fn9493(m, 17036589, 19926040)
	a = m.M
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = (x + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
	Q = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
	return
p:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
	P = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	return
o:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
	O = int64(*(*int32)(unsafe.Add(a, uint32(p))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	return
n:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = (w + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 8
	N = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	return
m:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = (v + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 8
	L = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	return
l:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = (u + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 8
	J = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	return
j:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 4
	I = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 4
	H = int64(*(*int8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 4
	G = int64(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 4
	F = int64(*(*int16)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = (t + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 8
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 4
	D = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + 4
	C = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 4
	B = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 4
	A = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
}
func Fn9598(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) {
	K := m.M
	var n, o, e, p, q, f, r, s, t, u, v, a, b, c, d, w float64
	var x, y, z, A, B, C, D, E, F, g, h, i, j, G, k, l float64
	var H, I, J int32
	n = base.F64_mul(l2, l3)
	o = base.F64_mul(l1, l4)
	e = base.F64_add(n, o)
	p = base.F64_mul(l1, l3)
	q = base.F64_mul(l2, l4)
	f = base.F64_sub(p, q)
	if base.F64_eq(f, f) != 0 {
		k = e
		l = f
		goto a
	}
	if base.F64_eq(e, e) != 0 {
		k = e
		l = f
		goto a
	}
	r = math.Float64frombits(uint64(0x7ff0000000000000))
	H = base.F64_eq(base.F64_abs(l1), r)
	I = base.F64_eq(base.F64_abs(l2), r)
	J = H | I
	if J != 1 {
		a = l1
		b = l2
		c = l3
		d = l4
		goto d
	}
	if base.F64_ne(l4, l4) != 0 {
		goto e
	}
	s = l4
f:
	if base.F64_ne(l3, l3) != 0 {
		goto g
	}
	t = l3
h:
	if I != 0 {
		goto i
	}
	u = float64(0)
j:
	if H != 0 {
		goto k
	}
	v = float64(0)
l:
	a = base.F64_copysign(v, l1)
	b = base.F64_copysign(u, l2)
	c = t
	d = s
d:
	w = base.F64_abs(c)
	x = base.F64_abs(d)
	if base.F64_eq(x, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto m
	}
	if base.F64_ne(w, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
m:
	if base.F64_ne(b, b) != 0 {
		goto o
	}
	y = b
p:
	if base.F64_ne(a, a) != 0 {
		goto q
	}
	z = a
r:
	if base.F64_eq(x, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	A = float64(0)
t:
	if base.F64_eq(w, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	B = float64(0)
v:
	g = z
	h = y
	i = base.F64_copysign(B, c)
	j = base.F64_copysign(A, d)
c:
	G = math.Float64frombits(uint64(0x7ff0000000000000))
	k = base.F64_mul(base.F64_add(base.F64_mul(g, j), base.F64_mul(i, h)), G)
	l = base.F64_mul(base.F64_sub(base.F64_mul(g, i), base.F64_mul(h, j)), G)
a:
	*(*float64)(unsafe.Add(K, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(K, uint32(l0))) = l
	return
e:
	s = base.F64_copysign(float64(0), l4)
	goto f
g:
	t = base.F64_copysign(float64(0), l3)
	goto h
i:
	u = float64(1)
	goto j
k:
	v = float64(1)
	goto l
n:
	if J != 0 {
		g = a
		h = b
		i = c
		j = d
		goto c
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F64_eq(base.F64_abs(p), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		k = e
		l = f
		goto a
	}
b:
	if base.F64_ne(d, d) != 0 {
		goto w
	}
	C = d
x:
	if base.F64_ne(c, c) != 0 {
		goto y
	}
	D = c
z:
	if base.F64_ne(b, b) != 0 {
		goto A
	}
	E = b
B:
	if base.F64_ne(a, a) != 0 {
		goto C
	}
	F = a
D:
	g = F
	h = E
	i = D
	j = C
	goto c
o:
	y = base.F64_copysign(float64(0), b)
	goto p
q:
	z = base.F64_copysign(float64(0), a)
	goto r
s:
	A = float64(1)
	goto t
u:
	B = float64(1)
	goto v
w:
	C = base.F64_copysign(float64(0), d)
	goto x
y:
	D = base.F64_copysign(float64(0), c)
	goto z
A:
	E = base.F64_copysign(float64(0), b)
	goto B
C:
	F = base.F64_copysign(float64(0), a)
	goto D
}
