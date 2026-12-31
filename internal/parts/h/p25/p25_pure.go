//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24"
	"math"
	"unsafe"
)

func Fn154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var K, i, v, L, Y, aZ, a0, a1, Z, a2, a3, a4, aa, a5, ab, a6 int32
	var w, a7, a8, ac, N, ad, a9, ba, O, P, C, D, b, bb, ae, o int32
	var j, af, p, E, F, Q, x, R, ag, bc, ah, bd, ai, be, aj, bf int32
	var ak, bg, al, bh, e, q, am, k, an, ao, y, S, ap, bi, aq, bj int32
	var ar, bk, as, bl, at, bm, au, bn, T, g, z, U, av, bo, aw, bp int32
	var ax, bq, ay, br, az, bs, aA, bt, V, aB, r, G, bu, W, bv, bw int32
	var aC, A, H, bx, aD, aE, aF, aG, aH, s, aI, aJ, by, aK, aL, aM int32
	var bz, aN, bA, I, l, aO, aP, c, bB, aQ, aR, aS, aT, aU, aV, bC int32
	var aW, bD, bE, bF, bG, d, n, X, bH, bI, bJ, f, J, aX, t, bK int32
	var B, bL, h, aY, u int32
	_ = bK
	if l3 == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = *(*int32)(unsafe.Add(a, uint32(K+4)))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	L = v & 32
	switch int32(uint32(v)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if L == 0 {
		goto v
	}
	if v&64 != 0 {
		goto w
	}
	aa = 28
x:
	ab = i + aa
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	w = a6
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(K+24)))
	a8 = *(*int32)(unsafe.Add(a, uint32(K+20)))
	O = l3 + 4
	P = w
	C = a7
	D = a8
j:
	b = *(*int32)(unsafe.Add(a, uint32(O)))
	if l2 == 0 {
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ae = b + 16
	o = b + 28
	j = bb
A:
	if j < 1 {
		goto B
	}
	af = 1
	p = j + af
	E = j<<2 + -4
	F = j<<(uint(af)%32) + -2
	Q = 0
C:
	x = *(*int32)(unsafe.Add(a, uint32(ae)))
	R = x & 32
	switch int32(uint32(x)>>2)&7 + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if R == 0 {
		goto F
	}
	if x&64 != 0 {
		goto G
	}
	ak = 28
H:
	al = b + ak
I:
	bh = *(*int32)(unsafe.Add(a, uint32(al+E)))
	e = bh
k:
	q = 1
	if 5759 < e {
		goto J
	}
	am = e + -9
	if 23 < uint32(am) {
		goto l
	}
	if int32(1)<<(uint(am)%32)&16252959 == 0 {
		goto l
	}
	k = q
a:
	if k == 0 {
		goto K
	}
	switch e + -10 {
	case 0, 3:
		goto L
	default:
		an = Q
	}
M:
	ao = p + -1
	if 1 < uint32(ao) {
		p = ao
		E = E + -4
		F = F + -2
		Q = an
		goto C
	}
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB < 1073741824 {
		aP = aB
		goto n
	}
	c = b
f:
	bB = *(*int32)(unsafe.Add(a, uint32(l10+8)))
	aQ = Fn1701(m, bB, c)
	a = m.M
	if aQ < 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	if -1 < aQ {
		goto N
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		u = aT
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		u = aT
		goto b
	}
	Fn2323(m, c)
	a = m.M
	return 0
s:
	if l4 != 0 {
		goto O
	}
	ac = 114
P:
	if l2 != 0 {
		goto Q
	}
	N = -1
R:
	if l4 == 0 {
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	ba = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	O = l4 + 4
	P = N
	C = a9 + 1
	D = ba
	goto j
u:
	if L == 0 {
		goto T
	}
	if v&64 != 0 {
		goto U
	}
	Z = 28
V:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(i+Z))))
	w = a2
	goto d
t:
	if L == 0 {
		goto W
	}
	if v&64 != 0 {
		goto X
	}
	Y = 28
Y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+Y))))
	w = aZ
	goto d
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	w = a1
	goto d
X:
	Y = 20
	goto Y
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	w = a4
	goto d
U:
	Z = 20
	goto V
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	ab = a5
	goto y
w:
	aa = 20
	goto x
O:
	ac = -1
	goto P
Q:
	N = ac
	goto R
S:
	O = l5 + 32
	P = N
	C = l9
	D = l8
	goto j
b:
	return u
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 1
	c = b
	goto f
z:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= aO {
		c = b
		goto f
	}
	aP = aO
	goto n
Z:
	r = 0
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g < G {
		goto aa
	}
	bu = Fn3457(m, b)
	a = m.M
	l = bu
c:
	if l != 0 {
		c = l
		goto f
	}
	u = r
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	U = z & 32
	switch int32(uint32(z)>>2)&7 + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	if U == 0 {
		goto ad
	}
	if z&64 != 0 {
		goto ae
	}
	az = 28
af:
	aA = b + az
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(aA+g<<2)))
	V = bt
p:
	if V == 61 {
		goto Z
	}
	goto m
B:
	if j == 0 {
		goto m
	}
	g = j + -1
	goto o
ah:
	g = p + -2
	goto o
K:
	if Q == 0 {
		goto ai
	}
	y = *(*int32)(unsafe.Add(a, uint32(ae)))
	S = y & 32
	switch int32(uint32(y)>>2)&7 + -1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	if S == 0 {
		goto al
	}
	if y&64 != 0 {
		goto am
	}
	at = 28
an:
	au = b + at
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(au+E)))
	T = bn
q:
	if T == 92 {
		j = p + -2
		goto A
	}
ai:
	goto ah
E:
	if R == 0 {
		goto ap
	}
	if x&64 != 0 {
		goto aq
	}
	ai = 28
ar:
	aj = b + ai
as:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(aj+F))))
	e = bf
	goto k
D:
	if R == 0 {
		goto at
	}
	if x&64 != 0 {
		goto au
	}
	ag = 28
av:
	ah = b + ag
aw:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ah+p+-2))))
	e = bd
	goto k
at:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = bc
	goto aw
au:
	ag = 20
	goto av
ap:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = be
	goto as
aq:
	ai = 20
	goto ar
F:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	al = bg
	goto I
G:
	ak = 20
	goto H
h:
	k = 0
	goto a
l:
	if e == 133 {
		k = q
		goto a
	}
	if e == 160 {
		k = q
		goto a
	}
	goto h
J:
	switch e + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		k = q
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto h
	default:
	}
	if e == 5760 {
		k = q
		goto a
	}
	if e == 12288 {
		k = q
		goto a
	}
	goto h
L:
	an = 1
	goto M
ak:
	if S == 0 {
		goto ax
	}
	if y&64 != 0 {
		goto ay
	}
	ar = 28
az:
	as = b + ar
aA:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(as+F))))
	T = bl
	goto q
aj:
	if S == 0 {
		goto aB
	}
	if y&64 != 0 {
		goto aC
	}
	ap = 28
aD:
	aq = b + ap
aE:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aq+p+-2))))
	T = bj
	goto q
aB:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = bi
	goto aE
aC:
	ap = 20
	goto aD
ax:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	as = bk
	goto aA
ay:
	ar = 20
	goto az
al:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	au = bm
	goto ao
am:
	at = 20
	goto an
ac:
	if U == 0 {
		goto aF
	}
	if z&64 != 0 {
		goto aG
	}
	ax = 28
aH:
	ay = b + ax
aI:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ay+g<<1))))
	V = br
	goto p
ab:
	if U == 0 {
		goto aJ
	}
	if z&64 != 0 {
		goto aK
	}
	av = 28
aL:
	aw = b + av
aM:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aw+g))))
	V = bp
	goto p
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aw = bo
	goto aM
aK:
	av = 20
	goto aL
aF:
	bq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ay = bq
	goto aI
aG:
	ax = 20
	goto aH
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aA = bs
	goto ag
ae:
	az = 20
	goto af
aa:
	if g < G {
		goto aN
	}
	W = G
aO:
	if !(-1 < W) {
		bv = 0
		bw = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bw, 16906276)
		a = m.M
		l = bv
		goto c
	}
	aC = 19697544
	if g < r {
		I = aC
		goto e
	}
	if G <= r {
		I = aC
		goto e
	}
	A = W - r
	H = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if H&64 == 0 {
		goto aP
	}
	if H&32 == 0 {
		goto aQ
	}
	aD = b + 20
aR:
	aE = aD + r
	if A != 1 {
		goto aS
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	aG = aF & 255
	if aF < 0 {
		goto aT
	}
	aH = aG*24 + 19724404
aU:
	l = aH
	goto c
aN:
	W = g
	goto aO
e:
	l = I
	goto c
aP:
	aL = b + 28
	aM = int32(uint32(H)>>2) & 7
	if H&32 != 0 {
		aN = aL
		goto aV
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = bz
aV:
	bA = Fn3316(m, aM, aN+aM*r, A)
	a = m.M
	I = bA
	goto e
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aD = bx
	goto aR
aS:
	s = Fn3297(m, A, 127)
	a = m.M
	if s != 0 {
		goto aW
	}
	l = 0
	goto c
aT:
	aH = aG<<5 + 19723380
	goto aU
aW:
	aI = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if aI&32 == 0 {
		goto aX
	}
	if aI&64 != 0 {
		goto aY
	}
	aJ = 28
aZ:
	aK = s + aJ
a0:
	if A == 0 {
		I = s
		goto e
	}
	base.MemoryCopy(m, aK, aE, A)
	l = s
	goto c
aX:
	by = *(*int32)(unsafe.Add(a, uint32(s+28)))
	aK = by
	goto a0
aY:
	aJ = 20
	goto aZ
N:
	if l4 != 0 {
		goto a1
	}
	aW = 0
a2:
	if l1 != 0 {
		goto a3
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bE, 16861647)
	a = m.M
	n = bD
i:
	if l2 != 0 {
		goto a4
	}
	return n
a1:
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	aW = bC
	goto a2
a3:
	if c == 0 {
		bF = 0
		bG = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, bG, 16861605)
		a = m.M
		n = bF
		goto i
	}
	d = Fn5197(m, l10, 36)
	a = m.M
	if d == 0 {
		n = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 19
	*(*int32)(unsafe.Add(a, uint32(d+32))) = l9
	*(*int32)(unsafe.Add(a, uint32(d+28))) = l8
	*(*int32)(unsafe.Add(a, uint32(d+24))) = l7
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l6
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(d+12))) = P
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l1
	n = d
	goto i
a4:
	if n == 0 {
		return n
	}
	X = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		goto a5
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bJ, 16791637)
	a = m.M
	J = bI
r:
	if J == 0 {
		u = X
		goto b
	}
	aX = 16
	t = Fn5197(m, l10, aX)
	a = m.M
	if t != 0 {
		goto a6
	}
	bK = Fn4493(m)
	a = m.M
	B = 0
a7:
	if B == 0 {
		u = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B+12))) = n
	*(*int32)(unsafe.Add(a, uint32(B+8))) = J
	bL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn5197(m, bL, 36)
	a = m.M
	if h == 0 {
		goto a8
	}
	aY = 20
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	*(*int32)(unsafe.Add(a, uint32(h+32))) = C
	*(*int32)(unsafe.Add(a, uint32(h+28))) = D
	*(*int32)(unsafe.Add(a, uint32(h+24))) = l7
	*(*int32)(unsafe.Add(a, uint32(h+aY))) = l6
	*(*int32)(unsafe.Add(a, uint32(h+4))) = B
a8:
	u = h
	goto b
a5:
	f = Fn5197(m, bH, 36)
	a = m.M
	if f == 0 {
		J = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	*(*int32)(unsafe.Add(a, uint32(f+32))) = C + -1
	*(*int32)(unsafe.Add(a, uint32(f+28))) = D
	*(*int32)(unsafe.Add(a, uint32(f+24))) = l7 + 1
	*(*int32)(unsafe.Add(a, uint32(f+20))) = l6
	*(*int32)(unsafe.Add(a, uint32(f+8))) = X
	*(*int32)(unsafe.Add(a, uint32(f+4))) = b
	J = f
	goto r
a6:
	base.MemoryFill(m, t, int32(0), aX)
	*(*int32)(unsafe.Add(a, uint32(t+4))) = t + 8
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	B = t
	goto a7
}
func Fn192(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, af, n, v, ag, ah, bA, ai, aj, ak, al, bB, o, bC, i, bD int32
	var bE, bF, bG, am, an, ao, G, ap, aq, p, w, ar, as, bH, at, au int32
	var av, aw, bI, bJ, bK, ax, bL, bM, H, bN, I, x, ay, e, b, J int32
	var K, q, az, r, y, aA, aB, bO, aC, aD, aE, aF, bP, bQ, aG, aH int32
	var bR, bS, bT, L, bU, aI, bV, aJ, aK, aL, bW, aM, bX, aN, bY, aO int32
	var aP, bZ, b0, b1, aQ, N, aR, aS, b2, b3, b4, O, b5, P, j, b6 int32
	var d, aT, h, aU, z, A, b7, B, b8, b9, ca, cb, aV, cc, cd, aW int32
	var ce, Q, aX, C, aY, aZ, cf, cg, a0, a1, ch, a2, a3, ci, cj, ck int32
	var R, cl, cm, cn, co, S, T, cp, U, a4, V, a5, a6, s, cq, cr int32
	var cs, W, ct, cu, cv, k, cw, X, a7, l, Y, Z, a8, cx, a9, cy int32
	var cz, cA, cB, cC, ba, bb, bc, cD, bd, cE, cF, t, cG, f, be, D int32
	var cH, bf, cI, bg, cJ, bh, cK, cL, cM, cN, bi, cO, cP, bj, bk, bl int32
	var cQ, cR, cS, aa, cT, bm, cU, bn, bo, bp, ab, cV, ac, bq, ad, br int32
	var bs, u, cW, bt, cX, cY, E, cZ, c0, g, bu, F, c1, bv, c2, bw int32
	var c3, bx, c4, by, c, bz, c5 int32
	_, _, _, _, _, _ = bM, b4, b5, b6, cL, cN
	ae = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	if af == 4000 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n != 0 {
		goto v
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		c = o
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != bD {
		goto i
	}
	bE = Fn64(m, l0)
	a = m.M
	if -1 < bE {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	c = 0
a:
	bz = l0 + 88
	c5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c5 + -1
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bB, 16891482)
	a = m.M
	goto h
v:
	v = m.G0
	ag = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ah = 8192
	if uint32(ag+ah) < uint32(v) {
		al = 0
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bA != 0 {
		aj = 1
		ak = ag
		goto y
	}
	Fn4007(m, n)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aj = base.B2i32(uint32(v) <= uint32(ai+ah))
	ak = ai
y:
	al = aj & base.B2i32(uint32(ak+-16384) <= uint32(v))
x:
	m.G0 = v
	if al == 0 {
		goto h
	}
	goto g
i:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bG+i<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(am+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+12)))
	G = Fn269(m, l0)
	a = m.M
	if G == 0 {
		goto j
	}
	ap = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	if aq == 4000 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p != 0 {
		goto z
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF != 0 {
		c = o
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cP != 0 {
		c = o
		goto a
	}
	bj = Fn269(m, l0)
	a = m.M
	if bj == 0 {
		goto l
	}
	bk = 12
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+bk)))
	if bl != cQ {
		aa = bl
		goto A
	}
	cR = Fn64(m, l0)
	a = m.M
	if cR < 0 {
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = cS
A:
	cT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(cT+aa<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cU != bk {
		bn = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa + 1
	bn = bm
C:
	bo = bn
D:
	if bo == 0 {
		goto l
	}
	bp = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ab+-1 < bp {
		u = bp
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = ab<<2 + cV + -4
	bq = ab
E:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	br = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(br+-4) < 3 {
		goto F
	}
	if br != 0 {
		u = ad
		goto m
	}
F:
	bs = bq + -1
	if 0 < bs {
		ac = ac + -4
		bq = bs
		goto E
	}
	u = ad
m:
	if u == 0 {
		c = o
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(u+24)))
	bt = 20
	cX = *(*int32)(unsafe.Add(a, uint32(u+bt)))
	cY = *(*int32)(unsafe.Add(a, uint32(l0+bt)))
	E = Fn3888(m, 1, cY)
	a = m.M
	if E == 0 {
		goto G
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bj
G:
	if E != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
H:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, c0, 36)
	a = m.M
	if g != 0 {
		goto I
	}
	F = 0
J:
	if F == 0 {
		goto K
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c1 == 0 {
		c = F
		goto a
	}
K:
	bv = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[2]))
	bw = *(*int32)(unsafe.Add(a, uint32(c2+88)))
	if bw == bv {
		bx = bv
		goto L
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	bx = c3
L:
	if bx == 0 {
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bJ != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = Fn2579(m, 4)
	a = m.M
	if ax != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	bM = Fn1228(m, bL)
	a = m.M
b:
	bi = l0 + 88
	cO = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cO + -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bI, 16891482)
	a = m.M
	goto n
z:
	w = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(p+788)))
	as = 8192
	if uint32(ar+as) < uint32(w) {
		aw = 0
		goto N
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if bH != 0 {
		au = 1
		av = ar
		goto O
	}
	Fn4007(m, p)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(p+788)))
	au = base.B2i32(uint32(w) <= uint32(at+as))
	av = at
O:
	aw = au & base.B2i32(uint32(av+-16384) <= uint32(w))
N:
	m.G0 = w
	if aw == 0 {
		goto n
	}
	goto k
M:
	H = l0 + 60
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	if bN != 0 {
		goto b
	}
	I = 0
	x = l0 + 88
	ay = bK
	e = ax
	b = I
	J = I
	K = I
	q = 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
	if az == 4000 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r != 0 {
		goto Q
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2582(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cM = *(*int32)(unsafe.Add(a, _consts[2]))
	cN = Fn1228(m, cM)
	a = m.M
	goto b
S:
	Fn2582(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	cL = Fn1228(m, cK)
	a = m.M
	goto b
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto U
	}
	b4 = Fn4493(m)
	a = m.M
	d = 0
d:
	if d == 0 {
		goto R
	}
	if b < 1 {
		goto p
	}
	if uint32(b) < 4 {
		aX = 0
		goto V
	}
	aT = 0
	h = aT
	aU = aT
W:
	z = 4
	A = d + z
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	B = e + h
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b7+h))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(b9+h+z))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = 8
	cc = *(*int32)(unsafe.Add(a, uint32(B+aV)))
	*(*int32)(unsafe.Add(a, uint32(cb+h+aV))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	aW = 12
	ce = *(*int32)(unsafe.Add(a, uint32(B+aW)))
	*(*int32)(unsafe.Add(a, uint32(cd+h+aW))) = ce
	Q = aU + z
	if b&2147483644 != Q {
		h = h + 16
		aU = Q
		goto W
	}
	if b&3 == 0 {
		goto p
	}
	aX = Q
V:
	C = aX << 2
	aY = K & 3
X:
	aZ = 4
	cf = *(*int32)(unsafe.Add(a, uint32(d+aZ)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+C)))
	*(*int32)(unsafe.Add(a, uint32(cf+C))) = cg
	a0 = aY + -1
	if a0 != 0 {
		C = C + aZ
		aY = a0
		goto X
	}
p:
	Fn2582(m, e)
	a = m.M
	a1 = l0 + 88
	ch = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ch + -1
	a2 = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ci = *(*int32)(unsafe.Add(a, uint32(l0+a2)))
	if a3 != ci {
		R = a3
		goto Y
	}
	cj = Fn64(m, l0)
	a = m.M
	if cj < 0 {
		goto Z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = ck
Y:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+R<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if cn != a2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
q:
	co = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if co == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto c
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if bQ != 0 {
		goto e
	}
	aG = 12
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(l0+aG)))
	if aH != bR {
		L = aH
		goto ab
	}
	bS = Fn64(m, l0)
	a = m.M
	if bS < 0 {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = bT
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(bU+L<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bV != aG {
		aJ = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aJ = aI
ad:
	aK = aJ
ae:
	if aK == 0 {
		goto e
	}
	aL = Fn269(m, l0)
	a = m.M
	if aL == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if bW == 0 {
		goto s
	}
	aM = 0
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, uint32(bX+88)))
	if aN == aM {
		aO = aM
		goto af
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aO = bY
af:
	if aO == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ay
	aP = l0 + 88
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bZ + -1
	if b == 0 {
		goto ag
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 == 0 {
		goto T
	}
ag:
	Fn2582(m, e)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bP, 16891482)
	a = m.M
	goto r
Q:
	y = m.G0
	aA = *(*int32)(unsafe.Add(a, uint32(r+788)))
	aB = 8192
	if uint32(aA+aB) < uint32(y) {
		aF = 0
		goto ah
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if bO != 0 {
		aD = 1
		aE = aA
		goto ai
	}
	Fn4007(m, r)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r+788)))
	aD = base.B2i32(uint32(y) <= uint32(aC+aB))
	aE = aC
ai:
	aF = aD & base.B2i32(uint32(aE+-16384) <= uint32(y))
ah:
	m.G0 = y
	if aF == 0 {
		goto r
	}
	goto o
s:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b1 + -1
	if b != q {
		N = e
		aR = q
		goto aj
	}
	aQ = Fn2581(m, e, q<<3)
	a = m.M
	if aQ == 0 {
		goto S
	}
	N = aQ
	aR = q << 1
aj:
	*(*int32)(unsafe.Add(a, uint32(N+J))) = aL
	aS = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = b2
	e = N
	b = b + aS
	J = J + 4
	K = K + aS
	q = aR
	goto P
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aK = 0
	goto ae
U:
	if b != 0 {
		goto ak
	}
	O = 0
al:
	if !(uint32(O) < 4294967284) {
		b5 = Fn4493(m)
		a = m.M
		d = 0
		goto d
	}
	P = O + 12
	j = Fn5197(m, b3, P)
	a = m.M
	if j != 0 {
		goto am
	}
	b6 = Fn4493(m)
	a = m.M
	d = 0
	goto d
ak:
	O = b<<2 + -4
	goto al
am:
	if P == 0 {
		goto an
	}
	base.MemoryFill(m, j, int32(0), P)
an:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	d = j
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
aa:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T+-1 < S {
		s = S
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = T<<2 + cp + -4
	a4 = T
ao:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(a5+-4) < 3 {
		goto ap
	}
	if a5 != 0 {
		s = V
		goto t
	}
ap:
	a6 = a4 + -1
	if 0 < a6 {
		U = U + -4
		a4 = a6
		goto ao
	}
	s = V
t:
	if s == 0 {
		c = S
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s+24)))
	cr = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if d != 0 {
		goto aq
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	W = Fn3888(m, 1, cs)
	a = m.M
	if W != 0 {
		goto ar
	}
	t = 0
f:
	if t != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
as:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn5197(m, cG, 36)
	a = m.M
	if f != 0 {
		goto at
	}
	D = 0
au:
	if D == 0 {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cH == 0 {
		c = D
		goto a
	}
av:
	bf = 0
	cI = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = *(*int32)(unsafe.Add(a, uint32(cI+88)))
	if bg == bf {
		bh = bf
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	bh = cJ
aw:
	if bh == 0 {
		c = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn3888(m, cu+1, cv)
	a = m.M
	if k != 0 {
		goto ax
	}
	t = 0
	goto f
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(W+4)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = G
	t = W
	goto f
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = G
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X < 2 {
		goto u
	}
	if X == 2 {
		bb = 1
		goto ay
	}
	a7 = X + -1
	l = 4
	Y = 0
az:
	Z = 4
	a8 = k + Z
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = d + Z
	cy = *(*int32)(unsafe.Add(a, uint32(a9)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+l+-4)))
	*(*int32)(unsafe.Add(a, uint32(cx+l))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(a8)))
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+l)))
	*(*int32)(unsafe.Add(a, uint32(cA+l+Z))) = cC
	ba = Y + 2
	if a7&-2 != ba {
		l = l + 8
		Y = ba
		goto az
	}
	if a7&1 == 0 {
		goto u
	}
	bb = Y + 3
ay:
	bc = 4
	cD = *(*int32)(unsafe.Add(a, uint32(k+bc)))
	bd = bb << 2
	cE = *(*int32)(unsafe.Add(a, uint32(d+bc)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+bd+-4)))
	*(*int32)(unsafe.Add(a, uint32(cD+bd))) = cF
u:
	t = k
	goto f
at:
	be = 28
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	*(*int32)(unsafe.Add(a, uint32(f+32))) = cq
	*(*int32)(unsafe.Add(a, uint32(f+be))) = cr
	*(*int32)(unsafe.Add(a, uint32(f+24))) = an
	*(*int32)(unsafe.Add(a, uint32(f+20))) = ao
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(f+4))) = t
	D = f
	goto au
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c4 != 0 {
		c = o
		goto a
	}
	by = Fn269(m, l0)
	a = m.M
	if by != 0 {
		c = by
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = 0
	goto D
I:
	bu = 28
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	*(*int32)(unsafe.Add(a, uint32(g+32))) = cW
	*(*int32)(unsafe.Add(a, uint32(g+bu))) = cX
	*(*int32)(unsafe.Add(a, uint32(g+24))) = an
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ao
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+4))) = E
	F = g
	goto J
}
func Fn213(m *base.Module, l0 int32) int32 {
	a := m.M
	var bs, f, aa, ab, n, v, ac, ad, bt, ae, af, ag, ah, bu, bv, ai int32
	var bw, aj, ak, bx, by, bz, al, bA, bB, am, o, bC, an, bD, bE, ao int32
	var F, ap, bF, p, bG, bH, aq, bI, bJ, ar, bK, bL, as, bM, bN, G int32
	var at, au, q, w, av, aw, bO, ax, ay, az, aA, bP, bQ, bR, aB, bS int32
	var bT, H, bU, I, x, aC, d, b, J, K, r, aD, s, y, aE, aF int32
	var bV, aG, aH, aI, aJ, bW, bX, aK, bY, bZ, b0, L, b1, aL, b2, aM int32
	var aN, aO, b3, aP, b4, aQ, b5, aR, aS, b6, b7, b8, aT, N, aU, aV int32
	var b9, ca, cb, O, cc, P, i, cd, c, aW, g, aX, z, A, ce, B int32
	var cf, cg, ch, ci, aY, cj, ck, aZ, cl, Q, a0, C, a1, a2, cm, cn int32
	var a3, D, co, a4, a5, R, cp, S, a6, T, a7, a8, t, cq, cr, cs int32
	var ct, U, cu, cv, cw, j, cx, V, a9, k, W, X, ba, cy, bb, cz int32
	var cA, cB, cC, cD, bc, bd, be, cE, bf, cF, cG, u, cH, e, E, cI int32
	var bg, cJ, bh, cK, bi, cL, bj, cM, cN, cO, cP, cQ, bk, cR, cS, bl int32
	var cT, bm, Y, Z, cU, l, bn, cV, bo, cW, bp, cX, bq, cY, cZ, br int32
	var c0, c1, h int32
	_, _, _, _, _, _ = bT, cb, cc, cd, cO, cQ
	bs = m.G0
	f = bs - 16
	m.G0 = f
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n != 0 {
		goto u
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv == 0 {
		goto v
	}
	ai = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bw + -1
	h = 0
a:
	m.G0 = f + 16
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bu, 16891482)
	a = m.M
	goto h
u:
	v = m.G0
	ac = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ad = 8192
	if uint32(ac+ad) < uint32(v) {
		ah = 0
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bt != 0 {
		af = 1
		ag = ac
		goto x
	}
	Fn4007(m, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n+788)))
	af = base.B2i32(uint32(v) <= uint32(ae+ad))
	ag = ae
x:
	ah = af & base.B2i32(uint32(ag+-16384) <= uint32(v))
w:
	m.G0 = v
	if ah == 0 {
		goto h
	}
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aj = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	if ak != bx {
		al = ak
		goto y
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = bz
y:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+al<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if am == 0 {
		goto i
	}
	o = am
A:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if bC != 1120 {
		goto B
	}
	an = 8
	bD = *(*int32)(unsafe.Add(a, uint32(o+an)))
	*(*int32)(unsafe.Add(a, uint32(l0+an))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(f+aj))) = bE
	F = 1
j:
	if F == 0 {
		goto C
	}
	ap = l0 + 88
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bF + -1
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = c1
	goto a
C:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != bG {
		goto k
	}
	bH = Fn64(m, l0)
	a = m.M
	if -1 < bH {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = l0 + 88
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + -1
	h = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = -1
	goto j
i:
	F = 0
	goto j
B:
	ao = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ao != 0 {
		o = ao
		goto A
	}
	goto i
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bJ != 0 {
		ar = l0 + 88
		bK = *(*int32)(unsafe.Add(a, uint32(ar)))
		*(*int32)(unsafe.Add(a, uint32(ar))) = bK + -1
		h = 0
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bL+p<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(as+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(as+12)))
	G = Fn259(m, l0)
	a = m.M
	if G == 0 {
		goto l
	}
	at = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	if au == 4000 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q != 0 {
		goto E
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn5197(m, cU, 16)
	a = m.M
	if l != 0 {
		goto F
	}
G:
	br = l0 + 88
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c0 + -1
	goto D
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	cS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cS == 0 {
		goto H
	}
	bl = l0 + 88
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cT + -1
	h = 0
	goto a
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = Fn2579(m, 4)
	a = m.M
	if aB != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	bT = Fn1228(m, bS)
	a = m.M
b:
	bk = l0 + 88
	cR = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cR + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bP, 16891482)
	a = m.M
	goto n
E:
	w = m.G0
	av = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aw = 8192
	if uint32(av+aw) < uint32(w) {
		aA = 0
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bO != 0 {
		ay = 1
		az = av
		goto K
	}
	Fn4007(m, q)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q+788)))
	ay = base.B2i32(uint32(w) <= uint32(ax+aw))
	az = ax
K:
	aA = ay & base.B2i32(uint32(az+-16384) <= uint32(w))
J:
	m.G0 = w
	if aA == 0 {
		goto n
	}
	goto m
I:
	H = l0 + 60
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if bU != 0 {
		goto b
	}
	I = 0
	x = l0 + 88
	aC = bR
	d = aB
	b = I
	J = I
	K = I
	r = 1
L:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	if aD == 4000 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if s != 0 {
		goto M
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	cQ = Fn1228(m, cP)
	a = m.M
	goto b
O:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	cO = Fn1228(m, cN)
	a = m.M
	goto b
P:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto Q
	}
	cb = Fn4493(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto N
	}
	if b < 1 {
		goto p
	}
	if uint32(b) < 4 {
		a0 = 0
		goto R
	}
	aW = 0
	g = aW
	aX = aW
S:
	z = 4
	A = c + z
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + g
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(ce+g))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(cg+g+z))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 8
	cj = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(ci+g+aY))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = 12
	cl = *(*int32)(unsafe.Add(a, uint32(B+aZ)))
	*(*int32)(unsafe.Add(a, uint32(ck+g+aZ))) = cl
	Q = aX + z
	if b&2147483644 != Q {
		g = g + 16
		aX = Q
		goto S
	}
	if b&3 == 0 {
		goto p
	}
	a0 = Q
R:
	C = a0 << 2
	a1 = K & 3
T:
	a2 = 4
	cm = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cn = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(cm+C))) = cn
	a3 = a1 + -1
	if a3 != 0 {
		C = C + a2
		a1 = a3
		goto T
	}
p:
	Fn2582(m, d)
	a = m.M
	D = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co + a4
	a5 = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+a4 < a5 {
		t = a5
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + cp + -4
	a6 = R
U:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(a7+-4) < 3 {
		goto V
	}
	if a7 != 0 {
		t = T
		goto q
	}
V:
	a8 = a6 + -1
	if 0 < a8 {
		S = S + -4
		a6 = a8
		goto U
	}
	t = T
q:
	if t != 0 {
		goto W
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = cq + -1
	h = 0
	goto a
r:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if bX != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != bY {
		L = aK
		goto X
	}
	bZ = Fn64(m, l0)
	a = m.M
	if bZ < 0 {
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = b0
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(b1+L<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b2 != 589 {
		aM = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aM = aL
Z:
	aN = aM
aa:
	if aN == 0 {
		goto e
	}
	aO = Fn259(m, l0)
	a = m.M
	if aO == 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if b3 == 0 {
		goto s
	}
	aP = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = *(*int32)(unsafe.Add(a, uint32(b4+88)))
	if aQ == aP {
		aR = aP
		goto ab
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = b5
ab:
	if aR == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC
	aS = l0 + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6 + -1
	if b == 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		goto P
	}
ac:
	Fn2582(m, d)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bW, 16891482)
	a = m.M
	goto r
M:
	y = m.G0
	aE = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aF = 8192
	if uint32(aE+aF) < uint32(y) {
		aJ = 0
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+792)))
	if bV != 0 {
		aH = 1
		aI = aE
		goto ae
	}
	Fn4007(m, s)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aH = base.B2i32(uint32(y) <= uint32(aG+aF))
	aI = aG
ae:
	aJ = aH & base.B2i32(uint32(aI+-16384) <= uint32(y))
ad:
	m.G0 = y
	if aJ == 0 {
		goto r
	}
	goto o
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b8 + -1
	if b != r {
		N = d
		aU = r
		goto af
	}
	aT = Fn2581(m, d, r<<3)
	a = m.M
	if aT == 0 {
		goto O
	}
	N = aT
	aU = r << 1
af:
	*(*int32)(unsafe.Add(a, uint32(N+J))) = aO
	aV = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = b9
	d = N
	b = b + aV
	J = J + 4
	K = K + aV
	r = aU
	goto L
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto aa
Q:
	if b != 0 {
		goto ag
	}
	O = 0
ah:
	if !(uint32(O) < 4294967284) {
		cc = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	P = O + 12
	i = Fn5197(m, ca, P)
	a = m.M
	if i != 0 {
		goto ai
	}
	cd = Fn4493(m)
	a = m.M
	c = 0
	goto d
ag:
	O = b<<2 + -4
	goto ah
ai:
	if P == 0 {
		goto aj
	}
	base.MemoryFill(m, i, int32(0), P)
aj:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	c = i
	goto d
W:
	cr = *(*int32)(unsafe.Add(a, uint32(t+24)))
	cs = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if c != 0 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = Fn3888(m, 1, ct)
	a = m.M
	if U != 0 {
		goto al
	}
	u = 0
f:
	if u != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
am:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn5197(m, cH, 36)
	a = m.M
	if e != 0 {
		goto an
	}
	E = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	if E == 0 {
		goto ap
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI == 0 {
		Z = E
		goto c
	}
ap:
	bg = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = *(*int32)(unsafe.Add(a, uint32(cJ+88)))
	if bh == bg {
		bi = bg
		goto aq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = cK
aq:
	if bi != 0 {
		goto ar
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = cL
	goto c
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3888(m, cv+1, cw)
	a = m.M
	if j != 0 {
		goto as
	}
	u = 0
	goto f
al:
	cu = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = G
	u = U
	goto f
as:
	cx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = G
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V < 2 {
		goto t
	}
	if V == 2 {
		bd = 1
		goto at
	}
	a9 = V + -1
	k = 4
	W = 0
au:
	X = 4
	ba = j + X
	cy = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = c + X
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(cy+k))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ba)))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+k)))
	*(*int32)(unsafe.Add(a, uint32(cB+k+X))) = cD
	bc = W + 2
	if a9&-2 != bc {
		k = k + 8
		W = bc
		goto au
	}
	if a9&1 == 0 {
		goto t
	}
	bd = W + 3
at:
	be = 4
	cE = *(*int32)(unsafe.Add(a, uint32(j+be)))
	bf = bd << 2
	cF = *(*int32)(unsafe.Add(a, uint32(c+be)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+bf+-4)))
	*(*int32)(unsafe.Add(a, uint32(cE+bf))) = cG
t:
	u = j
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+32))) = cr
	*(*int32)(unsafe.Add(a, uint32(e+28))) = cs
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bM
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bN
	*(*int32)(unsafe.Add(a, uint32(e+8))) = u
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 2
	E = e
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bj = l0 + 88
	cM = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cM + -1
	h = 0
	goto a
H:
	bm = Fn259(m, l0)
	a = m.M
	if bm != 0 {
		Y = bm
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	Y = 0
av:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = Y
	goto c
F:
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(l+bn))) = Z
	cV = *(*int32)(unsafe.Add(a, uint32(l0+bn)))
	bo = cV + p<<2
	cW = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 28
	cX = *(*int32)(unsafe.Add(a, uint32(cW+bp)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cX
	*(*int32)(unsafe.Add(a, uint32(l))) = 1120
	bq = 8
	cY = *(*int32)(unsafe.Add(a, uint32(l0+bq)))
	*(*int32)(unsafe.Add(a, uint32(l+bq))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(cZ+bp))) = l
	goto G
}
func Fn259(m *base.Module, l0 int32) int32 {
	a := m.M
	var bs, f, aa, ab, n, v, ac, ad, bt, ae, af, ag, ah, bu, bv, ai int32
	var bw, aj, ak, bx, by, bz, al, bA, bB, am, o, bC, an, bD, bE, ao int32
	var F, ap, bF, p, bG, bH, aq, bI, bJ, ar, bK, bL, as, bM, bN, G int32
	var at, au, q, w, av, aw, bO, ax, ay, az, aA, bP, bQ, bR, aB, bS int32
	var bT, H, bU, I, x, aC, d, b, J, K, r, aD, s, y, aE, aF int32
	var bV, aG, aH, aI, aJ, bW, bX, aK, bY, bZ, b0, L, b1, aL, b2, aM int32
	var aN, aO, b3, aP, b4, aQ, b5, aR, aS, b6, b7, b8, aT, N, aU, aV int32
	var b9, ca, cb, O, cc, P, i, cd, c, aW, g, aX, z, A, ce, B int32
	var cf, cg, ch, ci, aY, cj, ck, aZ, cl, Q, a0, C, a1, a2, cm, cn int32
	var a3, D, co, a4, a5, R, cp, S, a6, T, a7, a8, t, cq, cr, cs int32
	var ct, U, cu, cv, cw, j, cx, V, a9, k, W, X, ba, cy, bb, cz int32
	var cA, cB, cC, cD, bc, bd, be, cE, bf, cF, cG, u, cH, e, E, cI int32
	var bg, cJ, bh, cK, bi, cL, bj, cM, cN, cO, cP, cQ, bk, cR, cS, bl int32
	var cT, bm, Y, Z, cU, l, bn, cV, bo, cW, bp, cX, bq, cY, cZ, br int32
	var c0, c1, h int32
	_, _, _, _, _, _ = bT, cb, cc, cd, cO, cQ
	bs = m.G0
	f = bs - 16
	m.G0 = f
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n != 0 {
		goto u
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv == 0 {
		goto v
	}
	ai = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bw + -1
	h = 0
a:
	m.G0 = f + 16
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bu, 16891482)
	a = m.M
	goto h
u:
	v = m.G0
	ac = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ad = 8192
	if uint32(ac+ad) < uint32(v) {
		ah = 0
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bt != 0 {
		af = 1
		ag = ac
		goto x
	}
	Fn4007(m, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n+788)))
	af = base.B2i32(uint32(v) <= uint32(ae+ad))
	ag = ae
x:
	ah = af & base.B2i32(uint32(ag+-16384) <= uint32(v))
w:
	m.G0 = v
	if ah == 0 {
		goto h
	}
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aj = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	if ak != bx {
		al = ak
		goto y
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = bz
y:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+al<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if am == 0 {
		goto i
	}
	o = am
A:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if bC != 1121 {
		goto B
	}
	an = 8
	bD = *(*int32)(unsafe.Add(a, uint32(o+an)))
	*(*int32)(unsafe.Add(a, uint32(l0+an))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(f+aj))) = bE
	F = 1
j:
	if F == 0 {
		goto C
	}
	ap = l0 + 88
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bF + -1
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = c1
	goto a
C:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != bG {
		goto k
	}
	bH = Fn64(m, l0)
	a = m.M
	if -1 < bH {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = l0 + 88
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + -1
	h = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = -1
	goto j
i:
	F = 0
	goto j
B:
	ao = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ao != 0 {
		o = ao
		goto A
	}
	goto i
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bJ != 0 {
		ar = l0 + 88
		bK = *(*int32)(unsafe.Add(a, uint32(ar)))
		*(*int32)(unsafe.Add(a, uint32(ar))) = bK + -1
		h = 0
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bL+p<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(as+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(as+12)))
	G = Fn232(m, l0)
	a = m.M
	if G == 0 {
		goto l
	}
	at = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	if au == 4000 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q != 0 {
		goto E
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn5197(m, cU, 16)
	a = m.M
	if l != 0 {
		goto F
	}
G:
	br = l0 + 88
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c0 + -1
	goto D
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	cS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cS == 0 {
		goto H
	}
	bl = l0 + 88
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cT + -1
	h = 0
	goto a
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = Fn2579(m, 4)
	a = m.M
	if aB != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	bT = Fn1228(m, bS)
	a = m.M
b:
	bk = l0 + 88
	cR = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cR + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bP, 16891482)
	a = m.M
	goto n
E:
	w = m.G0
	av = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aw = 8192
	if uint32(av+aw) < uint32(w) {
		aA = 0
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bO != 0 {
		ay = 1
		az = av
		goto K
	}
	Fn4007(m, q)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q+788)))
	ay = base.B2i32(uint32(w) <= uint32(ax+aw))
	az = ax
K:
	aA = ay & base.B2i32(uint32(az+-16384) <= uint32(w))
J:
	m.G0 = w
	if aA == 0 {
		goto n
	}
	goto m
I:
	H = l0 + 60
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if bU != 0 {
		goto b
	}
	I = 0
	x = l0 + 88
	aC = bR
	d = aB
	b = I
	J = I
	K = I
	r = 1
L:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	if aD == 4000 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if s != 0 {
		goto M
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	cQ = Fn1228(m, cP)
	a = m.M
	goto b
O:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	cO = Fn1228(m, cN)
	a = m.M
	goto b
P:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto Q
	}
	cb = Fn4493(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto N
	}
	if b < 1 {
		goto p
	}
	if uint32(b) < 4 {
		a0 = 0
		goto R
	}
	aW = 0
	g = aW
	aX = aW
S:
	z = 4
	A = c + z
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + g
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(ce+g))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(cg+g+z))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 8
	cj = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(ci+g+aY))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = 12
	cl = *(*int32)(unsafe.Add(a, uint32(B+aZ)))
	*(*int32)(unsafe.Add(a, uint32(ck+g+aZ))) = cl
	Q = aX + z
	if b&2147483644 != Q {
		g = g + 16
		aX = Q
		goto S
	}
	if b&3 == 0 {
		goto p
	}
	a0 = Q
R:
	C = a0 << 2
	a1 = K & 3
T:
	a2 = 4
	cm = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cn = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(cm+C))) = cn
	a3 = a1 + -1
	if a3 != 0 {
		C = C + a2
		a1 = a3
		goto T
	}
p:
	Fn2582(m, d)
	a = m.M
	D = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co + a4
	a5 = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+a4 < a5 {
		t = a5
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + cp + -4
	a6 = R
U:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(a7+-4) < 3 {
		goto V
	}
	if a7 != 0 {
		t = T
		goto q
	}
V:
	a8 = a6 + -1
	if 0 < a8 {
		S = S + -4
		a6 = a8
		goto U
	}
	t = T
q:
	if t != 0 {
		goto W
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = cq + -1
	h = 0
	goto a
r:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if bX != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != bY {
		L = aK
		goto X
	}
	bZ = Fn64(m, l0)
	a = m.M
	if bZ < 0 {
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = b0
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(b1+L<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b2 != 590 {
		aM = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aM = aL
Z:
	aN = aM
aa:
	if aN == 0 {
		goto e
	}
	aO = Fn232(m, l0)
	a = m.M
	if aO == 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if b3 == 0 {
		goto s
	}
	aP = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = *(*int32)(unsafe.Add(a, uint32(b4+88)))
	if aQ == aP {
		aR = aP
		goto ab
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = b5
ab:
	if aR == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC
	aS = l0 + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6 + -1
	if b == 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		goto P
	}
ac:
	Fn2582(m, d)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bW, 16891482)
	a = m.M
	goto r
M:
	y = m.G0
	aE = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aF = 8192
	if uint32(aE+aF) < uint32(y) {
		aJ = 0
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+792)))
	if bV != 0 {
		aH = 1
		aI = aE
		goto ae
	}
	Fn4007(m, s)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aH = base.B2i32(uint32(y) <= uint32(aG+aF))
	aI = aG
ae:
	aJ = aH & base.B2i32(uint32(aI+-16384) <= uint32(y))
ad:
	m.G0 = y
	if aJ == 0 {
		goto r
	}
	goto o
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b8 + -1
	if b != r {
		N = d
		aU = r
		goto af
	}
	aT = Fn2581(m, d, r<<3)
	a = m.M
	if aT == 0 {
		goto O
	}
	N = aT
	aU = r << 1
af:
	*(*int32)(unsafe.Add(a, uint32(N+J))) = aO
	aV = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = b9
	d = N
	b = b + aV
	J = J + 4
	K = K + aV
	r = aU
	goto L
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto aa
Q:
	if b != 0 {
		goto ag
	}
	O = 0
ah:
	if !(uint32(O) < 4294967284) {
		cc = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	P = O + 12
	i = Fn5197(m, ca, P)
	a = m.M
	if i != 0 {
		goto ai
	}
	cd = Fn4493(m)
	a = m.M
	c = 0
	goto d
ag:
	O = b<<2 + -4
	goto ah
ai:
	if P == 0 {
		goto aj
	}
	base.MemoryFill(m, i, int32(0), P)
aj:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	c = i
	goto d
W:
	cr = *(*int32)(unsafe.Add(a, uint32(t+24)))
	cs = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if c != 0 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = Fn3888(m, 1, ct)
	a = m.M
	if U != 0 {
		goto al
	}
	u = 0
f:
	if u != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
am:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn5197(m, cH, 36)
	a = m.M
	if e != 0 {
		goto an
	}
	E = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	if E == 0 {
		goto ap
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI == 0 {
		Z = E
		goto c
	}
ap:
	bg = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = *(*int32)(unsafe.Add(a, uint32(cJ+88)))
	if bh == bg {
		bi = bg
		goto aq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = cK
aq:
	if bi != 0 {
		goto ar
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = cL
	goto c
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3888(m, cv+1, cw)
	a = m.M
	if j != 0 {
		goto as
	}
	u = 0
	goto f
al:
	cu = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = G
	u = U
	goto f
as:
	cx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = G
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V < 2 {
		goto t
	}
	if V == 2 {
		bd = 1
		goto at
	}
	a9 = V + -1
	k = 4
	W = 0
au:
	X = 4
	ba = j + X
	cy = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = c + X
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(cy+k))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ba)))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+k)))
	*(*int32)(unsafe.Add(a, uint32(cB+k+X))) = cD
	bc = W + 2
	if a9&-2 != bc {
		k = k + 8
		W = bc
		goto au
	}
	if a9&1 == 0 {
		goto t
	}
	bd = W + 3
at:
	be = 4
	cE = *(*int32)(unsafe.Add(a, uint32(j+be)))
	bf = bd << 2
	cF = *(*int32)(unsafe.Add(a, uint32(c+be)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+bf+-4)))
	*(*int32)(unsafe.Add(a, uint32(cE+bf))) = cG
t:
	u = j
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+32))) = cr
	*(*int32)(unsafe.Add(a, uint32(e+28))) = cs
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bM
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bN
	*(*int32)(unsafe.Add(a, uint32(e+8))) = u
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 1
	E = e
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bj = l0 + 88
	cM = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cM + -1
	h = 0
	goto a
H:
	bm = Fn232(m, l0)
	a = m.M
	if bm != 0 {
		Y = bm
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	Y = 0
av:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = Y
	goto c
F:
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(l+bn))) = Z
	cV = *(*int32)(unsafe.Add(a, uint32(l0+bn)))
	bo = cV + p<<2
	cW = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 28
	cX = *(*int32)(unsafe.Add(a, uint32(cW+bp)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cX
	*(*int32)(unsafe.Add(a, uint32(l))) = 1121
	bq = 8
	cY = *(*int32)(unsafe.Add(a, uint32(l0+bq)))
	*(*int32)(unsafe.Add(a, uint32(l+bq))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(cZ+bp))) = l
	goto G
}
func Fn328(m *base.Module, l0 int32) int32 {
	a := m.M
	var cg, d, U, V, g, k, W, X, ch, Y, Z, aa, ab, ci, cj, l int32
	var ck, ac, cl, cm, r, cn, ad, co, cp, cq, ae, s, h, n, af, ag int32
	var cr, ah, ai, aj, ak, cs, al, am, ct, an, f, cu, cv, cw, t, cx int32
	var ao, cy, ap, aq, o, ar, cz, cA, cB, u, cC, as, cD, at, au, v int32
	var av, cE, aw, cF, cG, cH, ax, ay, cI, w, az, aA, aB, aC, cJ, aD int32
	var cK, aE, cL, aF, aG, aH, cM, aI, aJ, cN, aK, cO, cP, cQ, x, cR int32
	var aL, cS, aM, aN, cT, aO, aP, cU, cV, cW, y, cX, aQ, cY, aR, aS int32
	var p, aT, cZ, c0, c1, z, c2, aU, c3, aV, aW, A, aX, c4, aY, c5 int32
	var c6, c7, c8, B, aZ, a0, a1, a2, c9, a3, da, a4, db, a5, a6, a7 int32
	var dc, a8, a9, dd, ba, de, df, dg, C, dh, bb, di, bc, bd, D, be int32
	var dj, dk, dl, E, dm, bf, dn, bg, bh, F, bi, do, dp, bj, dq, bk int32
	var dr, G, bl, bm, bn, bo, ds, bp, dt, bq, du, br, bs, bt, dv, bu int32
	var bv, dw, bw, dx, dy, dz, H, dA, bx, dB, by, bz, dC, bA, bB, dD int32
	var dE, dF, I, dG, bC, dH, bD, bE, J, bF, dI, dJ, dK, K, dL, bG int32
	var dM, bH, bI, L, bJ, dN, dO, bK, dP, bL, dQ, N, bM, bN, bO, bP int32
	var dR, bQ, dS, bR, dT, bS, bT, bU, dU, bV, dV, dW, b, bW, bX, bY int32
	var dX, dY, dZ, O, d0, bZ, d1, b0, b1, P, b2, b3, d2, d3, d4, b4 int32
	var d5, d6, Q, d7, d8, q, b5, d9, ea, b6, R, eb, S, b7, T, b8 int32
	var b9, i, ca, ec, ed, ee, ef, eg, c, j, eh, cb, ei, cc, ej, cd int32
	var e, ek, ce, cf int32
	_, _, _, _ = cJ, c9, ds, dR
	cg = m.G0
	d = cg - 32
	m.G0 = d
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g != 0 {
		goto s
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		e = 0
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != ck {
		r = 0
		goto t
	}
	ac = 0
	cl = Fn64(m, l0)
	a = m.M
	if cl < ac {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	r = cm
t:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(cn+l<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	cp = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cq == 0 {
		bW = r
		goto l
	}
	ae = l0 + 88
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	if r != 0 {
		ce = 0
		cf = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = s + 1
	if s == 4000 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if h != 0 {
		goto v
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ci, 16891482)
	a = m.M
	goto k
s:
	k = m.G0
	W = *(*int32)(unsafe.Add(a, uint32(g+788)))
	X = 8192
	if uint32(W+X) < uint32(k) {
		ab = 0
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if ch != 0 {
		Z = 1
		aa = W
		goto x
	}
	Fn4007(m, g)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(g+788)))
	Z = base.B2i32(uint32(k) <= uint32(Y+X))
	aa = Y
x:
	ab = Z & base.B2i32(uint32(aa+-16384) <= uint32(k))
w:
	m.G0 = k
	if ab == 0 {
		goto k
	}
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = cf + -1
	m.G0 = d + 32
	return ce
b:
	ek = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ce = e
	cf = ek
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = ac
	goto b
l:
	bX = 0
	if bW != 0 {
		e = bX
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bY != dX {
		O = bY
		goto y
	}
	dY = Fn64(m, l0)
	a = m.M
	if dY < 0 {
		goto z
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = dZ
y:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d0+O<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if d1 != 638 {
		b0 = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + 1
	b0 = bZ
A:
	b1 = b0
B:
	if b1 == 0 {
		goto h
	}
	P = Fn165(m, l0)
	a = m.M
	if P == 0 {
		goto h
	}
	b2 = l0 + 88
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3 + 1
	if b3 == 4000 {
		goto C
	}
	d2 = Fn5331(m)
	a = m.M
	d3 = Fn4006(m, d2, 1)
	a = m.M
	if d3 == 0 {
		goto D
	}
C:
	Fn95(m, l0)
	a = m.M
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d4 != 0 {
		q = 0
		goto i
	}
	b4 = l0 + 8
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	d6 = Fn70(m, l0, 12)
	a = m.M
	if d6 == 0 {
		goto o
	}
	Q = Fn165(m, l0)
	a = m.M
	if Q == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d7 == 0 {
		q = Q
		goto i
	}
	d8 = Fn4469(m)
	a = m.M
	if d8 == 0 {
		q = Q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
E:
	q = 0
i:
	b5 = l0 + 88
	d9 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = d9 + -1
	ea = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ea != 0 {
		goto h
	}
	b6 = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+-1 < b6 {
		i = b6
		goto p
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + eb + -4
	b7 = R
F:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(b8+-4) < 3 {
		goto G
	}
	if b8 != 0 {
		i = T
		goto p
	}
G:
	b9 = b7 + -1
	if 0 < b9 {
		S = S + -4
		b7 = b9
		goto F
	}
	i = T
p:
	if i == 0 {
		e = bX
		goto b
	}
	ca = 20
	ec = *(*int32)(unsafe.Add(a, uint32(i+ca)))
	ed = *(*int32)(unsafe.Add(a, uint32(i+24)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0+ca)))
	if P != 0 {
		goto H
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, eg, 16786530)
	a = m.M
	j = ef
q:
	if j == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eh == 0 {
		e = j
		goto b
	}
I:
	cb = 0
	ei = *(*int32)(unsafe.Add(a, _consts[2]))
	cc = *(*int32)(unsafe.Add(a, uint32(ei+88)))
	if cc == cb {
		cd = cb
		goto J
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	cd = ej
J:
	if cd == 0 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
K:
	e = 0
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al == 0 {
		goto L
	}
	am = l0 + 88
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ct + -1
	b = al
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bW = b
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cs, 16891482)
	a = m.M
	goto r
v:
	n = m.G0
	af = *(*int32)(unsafe.Add(a, uint32(h+788)))
	ag = 8192
	if uint32(af+ag) < uint32(n) {
		ak = 0
		goto M
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if cr != 0 {
		ai = 1
		aj = af
		goto N
	}
	Fn4007(m, h)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h+788)))
	ai = base.B2i32(uint32(n) <= uint32(ah+ag))
	aj = ah
N:
	ak = ai & base.B2i32(uint32(aj+-16384) <= uint32(n))
M:
	m.G0 = n
	if ak == 0 {
		goto r
	}
	goto n
L:
	an = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != cu {
		t = f
		goto O
	}
	cv = Fn64(m, l0)
	a = m.M
	if cv < 0 {
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = cw
O:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(cx+t<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cy != 638 {
		ap = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ap = ao
Q:
	aq = ap
R:
	if aq == 0 {
		goto e
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != cz {
		u = ar
		goto S
	}
	cA = Fn64(m, l0)
	a = m.M
	if cA < 0 {
		goto T
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = cB
S:
	cC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(cC+u<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(as)))
	if cD != 22 {
		at = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	at = as
U:
	au = at
V:
	if au == 0 {
		goto e
	}
	v = Fn165(m, l0)
	a = m.M
	if v == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(v+32)))
	cE = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aw = *(*int32)(unsafe.Add(a, uint32(o+24)))
	cF = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	cH = Fn142(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cH
	ax = 16
	ay = d + ax
	cI = m.G0
	w = cI - ax
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ay
	az = -5
	if aw == az {
		goto W
	}
	aA = aw + 1
X:
	aB = -5
	if av == aB {
		goto Y
	}
	aC = av + 1
Z:
	cJ = Fn89(m, l0, cG, cF, aA, cE, aC, 16977447, ay)
	a = m.M
	m.G0 = w + 16
	aD = 0
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(cK+88)))
	if aE == aD {
		aF = aD
		goto aa
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = cL
aa:
	if aF != 0 {
		aG = 1
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = aG
		aH = l0 + 88
		cM = *(*int32)(unsafe.Add(a, uint32(aH)))
		*(*int32)(unsafe.Add(a, uint32(aH))) = cM + -1
		b = aG
		goto a
	}
f:
	bV = l0 + 88
	dV = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dV + -1
	dW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	b = dW
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		goto ab
	}
	aJ = l0 + 88
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cN + -1
	b = aI
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = 0
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto V
W:
	aA = az
	goto X
Y:
	aC = aB
	goto Z
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != cO {
		x = aK
		goto ac
	}
	cP = Fn64(m, l0)
	a = m.M
	if cP < 0 {
		goto ad
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = cQ
ac:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(cR+x<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cS != 638 {
		aM = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aM = aL
ae:
	aN = aM
af:
	if aN == 0 {
		goto c
	}
	cT = Fn165(m, l0)
	a = m.M
	if cT == 0 {
		goto c
	}
	aO = 12
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(l0+aO)))
	if aP != cU {
		y = aP
		goto ag
	}
	cV = Fn64(m, l0)
	a = m.M
	if cV < 0 {
		goto ah
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = cW
ag:
	cX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cX+y<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cY != aO {
		aR = 0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	aR = aQ
ai:
	aS = aR
aj:
	if aS == 0 {
		goto c
	}
	p = Fn165(m, l0)
	a = m.M
	if p == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aT != cZ {
		z = aT
		goto ak
	}
	c0 = Fn64(m, l0)
	a = m.M
	if c0 < 0 {
		goto al
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = c1
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(c2+z<<2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if c3 != 22 {
		aV = 0
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	aV = aU
am:
	aW = aV
an:
	if aW == 0 {
		goto c
	}
	A = Fn165(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A+32)))
	c4 = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aY = *(*int32)(unsafe.Add(a, uint32(p+24)))
	c5 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	c6 = *(*int32)(unsafe.Add(a, _consts[4]))
	c7 = Fn142(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	c8 = m.G0
	B = c8 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d
	aZ = -5
	if aY == aZ {
		goto ao
	}
	a0 = aY + 1
ap:
	a1 = -5
	if aX == a1 {
		goto aq
	}
	a2 = aX + 1
ar:
	c9 = Fn89(m, l0, c6, c5, a0, c4, a2, 16977447, d)
	a = m.M
	m.G0 = B + 16
	a3 = 0
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = *(*int32)(unsafe.Add(a, uint32(da+88)))
	if a4 == a3 {
		a5 = a3
		goto as
	}
	db = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = db
as:
	if a5 == 0 {
		goto f
	}
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = a6
	a7 = l0 + 88
	dc = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dc + -1
	b = a6
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		goto at
	}
	a9 = l0 + 88
	dd = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = dd + -1
	b = a8
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = 0
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aW = 0
	goto an
ao:
	a0 = aZ
	goto ap
aq:
	a2 = a1
	goto ar
at:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	de = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != de {
		C = ba
		goto au
	}
	df = Fn64(m, l0)
	a = m.M
	if df < 0 {
		goto av
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = dg
au:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(dh+C<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(bb)))
	if di != 638 {
		bc = 0
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	bc = bb
aw:
	bd = bc
ax:
	if bd == 0 {
		goto g
	}
	D = Fn165(m, l0)
	a = m.M
	if D == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if be != dj {
		E = be
		goto ay
	}
	dk = Fn64(m, l0)
	a = m.M
	if dk < 0 {
		goto az
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = dl
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(dm+E<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dn != 53 {
		bg = 0
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	bg = bf
aA:
	bh = bg
aB:
	if bh == 0 {
		goto g
	}
	F = Fn165(m, l0)
	a = m.M
	if F == 0 {
		goto g
	}
	bi = 0
	do = *(*int32)(unsafe.Add(a, _consts[4]))
	dp = *(*int32)(unsafe.Add(a, uint32(D+20)))
	bj = *(*int32)(unsafe.Add(a, uint32(D+24)))
	dq = *(*int32)(unsafe.Add(a, uint32(F+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(F+32)))
	dr = m.G0
	G = dr - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bi
	bl = -5
	if bj == bl {
		goto aC
	}
	bm = bj + 1
aD:
	bn = -5
	if bk == bn {
		goto aE
	}
	bo = bk + 1
aF:
	ds = Fn89(m, l0, do, dp, bm, dq, bo, 16892612, bi)
	a = m.M
	m.G0 = G + 16
	bp = 0
	dt = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(dt+88)))
	if bq == bp {
		br = bp
		goto aG
	}
	du = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = du
aG:
	if br == 0 {
		goto f
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = bs
	bt = l0 + 88
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dv + -1
	b = bs
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu == 0 {
		goto aH
	}
	bv = l0 + 88
	dw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = dw + -1
	b = bu
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = 0
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bh = 0
	goto aB
aC:
	bm = bl
	goto aD
aE:
	bo = bn
	goto aF
aH:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bw != dx {
		H = bw
		goto aI
	}
	dy = Fn64(m, l0)
	a = m.M
	if dy < 0 {
		goto aJ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = dz
aI:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(dA+H<<2)))
	dB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dB != 638 {
		by = 0
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	by = bx
aK:
	bz = by
aL:
	if bz == 0 {
		goto d
	}
	dC = Fn165(m, l0)
	a = m.M
	if dC == 0 {
		goto d
	}
	bA = 12
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dD = *(*int32)(unsafe.Add(a, uint32(l0+bA)))
	if bB != dD {
		I = bB
		goto aM
	}
	dE = Fn64(m, l0)
	a = m.M
	if dE < 0 {
		goto aN
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = dF
aM:
	dG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(dG+I<<2)))
	dH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dH != bA {
		bD = 0
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	bD = bC
aO:
	bE = bD
aP:
	if bE == 0 {
		goto d
	}
	J = Fn165(m, l0)
	a = m.M
	if J == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bF != dI {
		K = bF
		goto aQ
	}
	dJ = Fn64(m, l0)
	a = m.M
	if dJ < 0 {
		goto aR
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = dK
aQ:
	dL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(dL+K<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dM != 53 {
		bH = 0
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	bH = bG
aS:
	bI = bH
aT:
	if bI == 0 {
		goto d
	}
	L = Fn165(m, l0)
	a = m.M
	if L == 0 {
		goto d
	}
	bJ = 0
	dN = *(*int32)(unsafe.Add(a, _consts[4]))
	dO = *(*int32)(unsafe.Add(a, uint32(J+20)))
	bK = *(*int32)(unsafe.Add(a, uint32(J+24)))
	dP = *(*int32)(unsafe.Add(a, uint32(L+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(L+32)))
	dQ = m.G0
	N = dQ - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bJ
	bM = -5
	if bK == bM {
		goto aU
	}
	bN = bK + 1
aV:
	bO = -5
	if bL == bO {
		goto aW
	}
	bP = bL + 1
aX:
	dR = Fn89(m, l0, dN, dO, bN, dP, bP, 16892612, bJ)
	a = m.M
	m.G0 = N + 16
	bQ = 0
	dS = *(*int32)(unsafe.Add(a, _consts[2]))
	bR = *(*int32)(unsafe.Add(a, uint32(dS+88)))
	if bR == bQ {
		bS = bQ
		goto aY
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = dT
aY:
	if bS == 0 {
		goto f
	}
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = bT
	bU = l0 + 88
	dU = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dU + -1
	b = bT
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto f
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = 0
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bE = 0
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = 0
	goto aT
aU:
	bN = bM
	goto aV
aW:
	bP = bO
	goto aX
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	goto K
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b1 = 0
	goto B
o:
	*(*int32)(unsafe.Add(a, uint32(b4))) = d5
	goto E
H:
	c = Fn5197(m, ee, 48)
	a = m.M
	if c == 0 {
		j = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 20
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ed
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ec
	*(*int32)(unsafe.Add(a, uint32(c+36))) = co
	*(*int32)(unsafe.Add(a, uint32(c+32))) = cp
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = P
	j = c
	goto q
}
func Fn590(m *base.Module, l0 int32) int32 {
	a := m.M
	var bo, e, R, S, T, bp, U, bq, k, V, W, X, Y, br, bs, bt int32
	var bu, bv, Z, b, aa, ab, bw, bx, v, by, bz, w, ac, bA, bB, x int32
	var bC, bD, y, ad, bE, bF, z, ae, bG, bH, A, bI, bJ, B, bK, bL int32
	var C, D, af, l, n, bM, bN, ag, f, ah, ai, aj, bO, ak, al, am int32
	var an, ao, E, ap, bP, aq, bQ, c, F, G, ar, as, i, at, au, bR int32
	var bS, av, j, bT, H, bU, o, p, g, aw, ax, ay, q, az, bV, aA int32
	var bW, aB, aC, aD, bX, I, aE, aF, aG, J, aH, aI, bY, bZ, aJ, b0 int32
	var K, aK, b1, aL, aM, b2, b3, b4, aN, aO, aP, r, aQ, aR, aS, b5 int32
	var aT, b6, aU, aV, aW, L, aX, aY, aZ, a0, a1, b7, a2, b8, b9, s int32
	var a3, a4, h, ca, N, a5, cb, a6, a7, cc, cd, ce, a8, a9, ba, t int32
	var bb, bc, bd, cf, be, cg, bf, bg, bh, ch, u, bi, bj, O, bk, P int32
	var Q, bl, bm, bn, d int32
	_ = bW
	bo = m.G0
	e = bo - 32
	m.G0 = e
	if l0 != 0 {
		goto q
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if T == R {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if bp != 0 {
		d = R
		goto a
	}
r:
	U = 0
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	k = Fn3310(m, 16896653)
	a = m.M
	if k == U {
		goto e
	}
	Fn4458(m, S, bq, k)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	d = U
a:
	m.G0 = e + 32
	return d
q:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if X != 19637168 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Y {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + 1
	d = l0
	goto a
s:
	if X != 19608672 {
		goto t
	}
	if l0 == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&2 != 0 {
		goto v
	}
u:
	Fn4503(m, 16937432, 3284)
	a = m.M
	Z = 0
w:
	d = Z
	goto a
t:
	b = Fn591(m, l0)
	a = m.M
	if b != 0 {
		goto x
	}
	d = 0
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bv = Fn2802(m, bt, bu)
	a = m.M
	Z = bv
	goto w
x:
	aa = 0
	ab = b + 4
	bw = *(*int32)(unsafe.Add(a, uint32(ab)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+112)))
	v = m.T0[bx].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if v == aa {
		h = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+112)))
	w = m.T0[bz].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if w != 0 {
		goto y
	}
	h = 1
b:
	ca = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if a5 == ca {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if cb == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if a7 != 0 {
		goto z
	}
	cc = Fn4470(m, 0, a6)
	a = m.M
	a8 = cc
A:
	if a8 == 0 {
		goto c
	}
	a9 = 0
	ba = N + 88
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	if t == a9 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto c
	}
	Fn2323(m, t)
	a = m.M
c:
	bd = 0
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if be == bd {
		bf = bd
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(be+4)))
	bf = cg
B:
	if bf != 0 {
		u = h
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	ch = Fn2804(m, e, h)
	a = m.M
	d = ch
	goto a
f:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	if bj != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	O = 0
	if u == O {
		d = O
		goto a
	}
	bk = u + 1
	P = u<<2 + e + -4
C:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto i
	}
	Fn2323(m, Q)
	a = m.M
i:
	bn = bk + -1
	if 1 < uint32(bn) {
		bk = bn
		P = P + -4
		goto C
	}
	d = O
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	ac = b + 4
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+112)))
	x = m.T0[bB].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if x == 0 {
		h = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+112)))
	y = m.T0[bD].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if y == 0 {
		h = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	ad = 4
	bE = *(*int32)(unsafe.Add(a, uint32(b+ad)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+112)))
	z = m.T0[bF].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if z == 0 {
		h = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	ae = b + 4
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+112)))
	A = m.T0[bH].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if A == 0 {
		h = 5
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+112)))
	B = m.T0[bJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if B == 0 {
		h = 6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	bK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+112)))
	C = m.T0[bL].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C == 0 {
		h = 7
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	D = 16
	af = 0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	if n == af {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9]))) = bN + -1
	Fn2386(m, n)
	a = m.M
	f = n
E:
	ah = Fn2580(m, D, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ah
	if ah != 0 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto j
	}
	Fn2323(m, f)
	a = m.M
j:
	bO = Fn4493(m)
	a = m.M
	ak = bO
G:
	c = ak
H:
	if c == 0 {
		u = 8
		goto f
	}
	F = 8
	G = c + F
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	ar = 12
	as = c + ar
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i+28))) = C
	*(*int32)(unsafe.Add(a, uint32(i+24))) = B
	*(*int32)(unsafe.Add(a, uint32(i+20))) = A
	*(*int32)(unsafe.Add(a, uint32(i+16))) = z
	*(*int32)(unsafe.Add(a, uint32(i+ar))) = y
	*(*int32)(unsafe.Add(a, uint32(i+F))) = x
	at = 4
	*(*int32)(unsafe.Add(a, uint32(i+at))) = w
	au = b + at
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+112)))
	av = m.T0[bS].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if av == 0 {
		goto I
	}
	j = av
J:
	bT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if bT <= H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(bU+H<<2))) = j
L:
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+112)))
	aJ = m.T0[bZ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aJ != 0 {
		j = aJ
		goto J
	}
I:
	b0 = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if aK == b0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if b1 == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if aM != 0 {
		goto M
	}
	b2 = Fn4470(m, 0, aL)
	a = m.M
	aN = b2
N:
	if aN == 0 {
		goto d
	}
	aO = 0
	aP = K + 88
	r = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	if r == aO {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto d
	}
	Fn2323(m, r)
	a = m.M
d:
	aS = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = *(*int32)(unsafe.Add(a, uint32(b5+88)))
	if aT == aS {
		aU = aS
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = b6
O:
	if aU == 0 {
		goto P
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	L = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		d = L
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		d = L
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = L
	goto a
F:
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = *(*int32)(unsafe.Add(a, uint32(al+3836)))
	an = am + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	E = f + -8
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	ap = f + -4
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao | bP&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = D
	*(*int32)(unsafe.Add(a, uint32(f+8))) = D
	aq = al + 3824
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = E
	c = f
	goto H
D:
	ag = Fn4588(m, 19608672)
	a = m.M
	if ag == 0 {
		ak = af
		goto G
	}
	f = ag
	goto E
K:
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = p + 1
	if o < g {
		goto l
	}
	if o < 33 {
		goto Q
	}
	if g < o>>1 {
		goto l
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
m:
	bX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bX+p<<2))) = j
	I = 0
n:
	aE = I
R:
	if -1 < aE {
		goto L
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto o
	}
	Fn2323(m, c)
	a = m.M
o:
	J = 0
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		d = J
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		d = J
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = J
	goto a
l:
	aw = -4
	ax = (p + g>>3 + 7) & aw
	if ax-g < 1 {
		goto S
	}
	ay = ax
T:
	if g != 0 {
		goto U
	}
	q = 0
V:
	if 536870911 < uint32(q) {
		goto W
	}
	az = c + 12
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = Fn2581(m, bV, q<<2)
	a = m.M
	if aA != 0 {
		goto X
	}
W:
	if o <= g {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	goto m
S:
	ay = p&aw + 4
	goto T
U:
	q = ay
	goto V
Y:
	bW = Fn4493(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		I = -1
		goto n
	}
	aC = -1
	aD = aB + aC
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		I = aC
		goto n
	}
	Fn2323(m, j)
	a = m.M
	aE = -1
	goto R
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	b4 = Fn4470(m, b3, aL)
	a = m.M
	aN = b4
	goto N
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a1 != 0 {
		goto Z
	}
	b7 = Fn2792(m, 0)
	a = m.M
	s = b7
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		d = s
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		d = s
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = s
	goto a
Z:
	a2 = c + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	b9 = Fn2804(m, a1, b8)
	a = m.M
	s = b9
	goto aa
z:
	cd = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	ce = Fn4470(m, cd, a6)
	a = m.M
	a8 = ce
	goto A
}
func Fn736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, a0, s, a1, F, a2, a3, g, B, C, T, U, V, G, W, a4 int32
	var a5, a6, H, X, Y, Z, o, i, I, a7, a8, aa, a9, c, z, ba int32
	var D, E, bb, bc, ab, A, ac, ad, ae, af, J, ag, bd, ah, be, b int32
	var ai, h, bf, bg, d, bh, bi, bj, bk, t, aj, bl, ak, al, am, u int32
	var an, ao, ap, K, aq, bm, k, L, p, ar, bn, as, q, at, bo, au int32
	var av, bp, aw, bq, ax, N, ay, az, e, br, bs, bt, bu, v, aA, bv int32
	var aB, aC, aD, w, aE, aF, aG, O, aH, bw, r, aI, P, j, bx, by int32
	var f, bz, bA, bB, bC, x, aJ, bD, aK, aL, aM, y, aN, aO, aP, Q int32
	var aQ, bE, aR, l, aS, bF, aT, bG, aU, R, aV, aW, aX, n, aY, aZ int32
	S = 0
	a0 = m.G0
	s = a0 - 48
	m.G0 = s
	a1 = Fn524(m, l1, s+4, 284)
	a = m.M
	if a1 < S {
		i = S
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < F {
		goto m
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a3, 16883941)
	a = m.M
	o = a2
d:
	Fn519(m, s+4)
	a = m.M
	i = o
l:
	m.G0 = s + 48
	if i == 0 {
		return 0
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if I != 0 {
		goto n
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, a8, 16837753)
	a = m.M
	n = a7
a:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	return n
m:
	g = Fn2328(m, 19573120)
	a = m.M
	if g == 0 {
		o = 0
		goto d
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = B
	C = Fn770(m, B, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+28))) = C
	if C != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		o = B
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U == 0 {
		Z = B
		goto j
	}
	o = B
	goto d
j:
	Fn2323(m, g)
	a = m.M
	o = Z
	goto d
o:
	V = 16
	G = C + V
	*(*int32)(unsafe.Add(a, uint32(g+20))) = G
	*(*int32)(unsafe.Add(a, uint32(g+V))) = G
	W = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(C+W)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a4
	*(*int32)(unsafe.Add(a, uint32(g+W))) = F
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a6 = Fn2171(m, G, s+4, a5, 67)
	a = m.M
	if !(a6 <= -1) {
		o = g
		goto d
	}
	H = 0
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		o = H
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		o = H
		goto d
	}
	Z = H
	goto j
n:
	aa = 20
	a9 = *(*int32)(unsafe.Add(a, uint32(i+aa)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	ba = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	if E == ba {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11]))) = bc + -1
	Fn2386(m, E)
	a = m.M
	A = E
q:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	base.MemoryFill(m, A+16, int32(0), int32(12))
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = A + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = J
	ag = A + -4
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | bd&3
	ah = ac + 3824
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = be + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = J
	b = A
r:
	if b == 0 {
		n = 0
		goto a
	}
	ai = -1
	h = Fn738(m, z, c, a9, I, ai, 1)
	a = m.M
	if ai < h {
		goto s
	}
	if -1 < c {
		goto t
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bg, 16883941)
	a = m.M
	k = bf
b:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = k
	L = 0
	p = Fn2328(m, 19573120)
	a = m.M
	if p == L {
		as = L
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+28))) = 19690960
	ar = 19690976
	*(*int32)(unsafe.Add(a, uint32(p+20))) = ar
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ar
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = bn
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	as = p
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = as
	q = Fn2328(m, 19573120)
	a = m.M
	if q == 0 {
		au = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+28))) = 19690960
	at = 19690976
	*(*int32)(unsafe.Add(a, uint32(q+20))) = at
	*(*int32)(unsafe.Add(a, uint32(q+16))) = at
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bo
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 0
	au = q
v:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = au
	av = 0
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if aw == av {
		ax = av
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bq
w:
	if ax != 0 {
		goto x
	}
	n = b
	goto a
y:
	b = 0
	goto r
p:
	ab = Fn4590(m, 19637168, 3)
	a = m.M
	if ab != 0 {
		A = ab
		goto q
	}
	goto y
k:
	Fn2323(m, b)
	a = m.M
	n = aX
	goto a
s:
	e = Fn2328(m, 19573120)
	a = m.M
	if e != 0 {
		goto z
	}
	r = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = i
	P = h + I
	j = c - P
	if -1 < j {
		goto B
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, by, 16883941)
	a = m.M
	l = bx
c:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	aS = 0
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = *(*int32)(unsafe.Add(a, uint32(bF+88)))
	if aT == aS {
		aU = aS
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = bG
C:
	if aU != 0 {
		goto D
	}
	n = b
	goto a
t:
	d = Fn2328(m, 19573120)
	a = m.M
	if d == 0 {
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 0
	if -1 < c {
		goto E
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bi, 16883995)
	a = m.M
	u = bh
f:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = u
	if u != 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an <= 1073741823 {
		goto G
	}
	k = 0
	goto b
E:
	if c == 0 {
		u = 19690960
		goto f
	}
	if !(uint32(c) < 2147483631) {
		bj = 0
		bk = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bk, 16905618)
		a = m.M
		u = bj
		goto f
	}
	t = Fn2589(m, c+17)
	a = m.M
	if t == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19575216
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aj {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aj + 1
I:
	Fn2386(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = c
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(t+c+16))) = uint8(bl)
	al = t
J:
	am = al
K:
	u = am
	goto f
H:
	ak = Fn4493(m)
	a = m.M
	if ak != 0 {
		al = ak
		goto J
	}
	am = 0
	goto K
F:
	ap = 16
	K = u + ap
	*(*int32)(unsafe.Add(a, uint32(d+20))) = K
	*(*int32)(unsafe.Add(a, uint32(d+ap))) = K
	aq = 8
	bm = *(*int32)(unsafe.Add(a, uint32(u+aq)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bm
	*(*int32)(unsafe.Add(a, uint32(d+aq))) = c
	if z == 0 {
		k = d
		goto b
	}
	if c == 0 {
		k = d
		goto b
	}
	if c == 0 {
		k = d
		goto b
	}
	base.MemoryCopy(m, K, z, c)
	k = d
	goto b
G:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		k = 0
		goto b
	}
	Fn2323(m, d)
	a = m.M
	k = 0
	goto b
x:
	N = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		n = N
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az == 0 {
		aX = N
		goto k
	}
	n = N
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	if -1 < h {
		goto L
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bs, 16883995)
	a = m.M
	w = br
g:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = w
	if w != 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE <= 1073741823 {
		goto N
	}
	r = 0
	goto e
L:
	if h == 0 {
		w = 19690960
		goto g
	}
	if !(uint32(h) < 2147483631) {
		bt = 0
		bu = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bu, 16905618)
		a = m.M
		w = bt
		goto g
	}
	v = Fn2589(m, h+17)
	a = m.M
	if v == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 19575216
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aA + 1
P:
	Fn2386(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(v+8))) = h
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(v+h+16))) = uint8(bv)
	aC = v
Q:
	aD = aC
R:
	w = aD
	goto g
O:
	aB = Fn4493(m)
	a = m.M
	if aB != 0 {
		aC = aB
		goto Q
	}
	aD = 0
	goto R
M:
	aG = 16
	O = w + aG
	*(*int32)(unsafe.Add(a, uint32(e+20))) = O
	*(*int32)(unsafe.Add(a, uint32(e+aG))) = O
	aH = 8
	bw = *(*int32)(unsafe.Add(a, uint32(w+aH)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bw
	*(*int32)(unsafe.Add(a, uint32(e+aH))) = h
	if z == 0 {
		r = e
		goto e
	}
	if h == 0 {
		r = e
		goto e
	}
	if h == 0 {
		r = e
		goto e
	}
	base.MemoryCopy(m, O, z, h)
	r = e
	goto e
N:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		r = 0
		goto e
	}
	Fn2323(m, e)
	a = m.M
	r = 0
	goto e
B:
	f = Fn2328(m, 19573120)
	a = m.M
	if f == 0 {
		l = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 0
	if -1 < j {
		goto S
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bA, 16883995)
	a = m.M
	y = bz
h:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = y
	if y != 0 {
		goto T
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN <= 1073741823 {
		goto U
	}
	l = 0
	goto c
S:
	if j == 0 {
		y = 19690960
		goto h
	}
	if !(uint32(j) < 2147483631) {
		bB = 0
		bC = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bC, 16905618)
		a = m.M
		y = bB
		goto h
	}
	x = Fn2589(m, j+17)
	a = m.M
	if x == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 19575216
	aJ = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aJ + 1
W:
	Fn2386(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(x+8))) = j
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(x+j+16))) = uint8(bD)
	aL = x
X:
	aM = aL
Y:
	y = aM
	goto h
V:
	aK = Fn4493(m)
	a = m.M
	if aK != 0 {
		aL = aK
		goto X
	}
	aM = 0
	goto Y
T:
	aP = 16
	Q = y + aP
	*(*int32)(unsafe.Add(a, uint32(f+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(f+aP))) = Q
	aQ = 8
	bE = *(*int32)(unsafe.Add(a, uint32(y+aQ)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bE
	*(*int32)(unsafe.Add(a, uint32(f+aQ))) = j
	if c == P {
		l = f
		goto c
	}
	aR = z + P
	if aR == 0 {
		l = f
		goto c
	}
	if j == 0 {
		l = f
		goto c
	}
	base.MemoryCopy(m, Q, aR, j)
	l = f
	goto c
U:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		l = 0
		goto c
	}
	Fn2323(m, f)
	a = m.M
	l = 0
	goto c
D:
	R = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		n = R
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		n = R
		goto a
	}
	aX = R
	goto k
}
func Fn749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, aZ, r, a0, E, a1, a2, g, A, B, S, T, U, F, V, a3 int32
	var a4, a5, G, W, X, Y, o, i, H, a6, a7, Z, a8, d, y, a9 int32
	var C, D, ba, bb, aa, z, ab, ac, ad, ae, I, af, bc, ag, bd, c int32
	var ah, h, b, J, ai, be, aj, p, ak, bf, al, bg, bh, e, bi, bj int32
	var bk, bl, s, am, bm, an, ao, ap, t, aq, ar, as, K, at, bn, k int32
	var au, bo, av, bp, aw, L, ax, ay, bq, br, bs, bt, u, az, bu, aA int32
	var aB, aC, v, aD, aE, aF, N, aG, bv, q, aH, O, j, bw, bx, f int32
	var by, bz, bA, bB, w, aI, bC, aJ, aK, aL, x, aM, aN, aO, P, aP int32
	var bD, aQ, l, aR, bE, aS, bF, aT, Q, aU, aV, aW, n, aX, aY int32
	R = 0
	aZ = m.G0
	r = aZ - 48
	m.G0 = r
	a0 = Fn524(m, l1, r+4, 284)
	a = m.M
	if a0 < R {
		i = R
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < E {
		goto m
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a2, 16883941)
	a = m.M
	o = a1
d:
	Fn519(m, r+4)
	a = m.M
	i = o
l:
	m.G0 = r + 48
	if i == 0 {
		return 0
	}
	H = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if H != 0 {
		goto n
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, a7, 16837753)
	a = m.M
	n = a6
a:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	return n
m:
	g = Fn2328(m, 19573120)
	a = m.M
	if g == 0 {
		o = 0
		goto d
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = A
	B = Fn770(m, A, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+28))) = B
	if B != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		o = A
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T == 0 {
		Y = A
		goto j
	}
	o = A
	goto d
j:
	Fn2323(m, g)
	a = m.M
	o = Y
	goto d
o:
	U = 16
	F = B + U
	*(*int32)(unsafe.Add(a, uint32(g+20))) = F
	*(*int32)(unsafe.Add(a, uint32(g+U))) = F
	V = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(B+V)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a3
	*(*int32)(unsafe.Add(a, uint32(g+V))) = E
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a5 = Fn2171(m, F, r+4, a4, 67)
	a = m.M
	if !(a5 <= -1) {
		o = g
		goto d
	}
	G = 0
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		o = G
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		o = G
		goto d
	}
	Y = G
	goto j
n:
	Z = 20
	a8 = *(*int32)(unsafe.Add(a, uint32(i+Z)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	a9 = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if D == a9 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11]))) = bb + -1
	Fn2386(m, D)
	a = m.M
	z = D
q:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = -1
	base.MemoryFill(m, z+16, int32(0), int32(12))
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	I = z + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = I
	af = z + -4
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | bc&3
	ag = ab + 3824
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = I
	c = z
r:
	if c == 0 {
		n = 0
		goto a
	}
	ah = -1
	h = Fn738(m, y, d, a8, H, ah, 2)
	a = m.M
	b = Fn2328(m, 19573120)
	a = m.M
	if ah < h {
		goto s
	}
	J = 0
	if b == J {
		aj = J
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 19690960
	ai = 19690976
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ai
	be = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = be
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	aj = b
t:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aj
	p = Fn2328(m, 19573120)
	a = m.M
	if p == 0 {
		al = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+28))) = 19690960
	ak = 19690976
	*(*int32)(unsafe.Add(a, uint32(p+20))) = ak
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ak
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = bf
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	al = p
u:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = al
	if -1 < d {
		goto v
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bh, 16883941)
	a = m.M
	k = bg
b:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = k
	au = 0
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if av == au {
		aw = au
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = bp
w:
	if aw != 0 {
		goto x
	}
	n = c
	goto a
y:
	c = 0
	goto r
p:
	aa = Fn4590(m, 19637168, 3)
	a = m.M
	if aa != 0 {
		z = aa
		goto q
	}
	goto y
k:
	Fn2323(m, c)
	a = m.M
	n = aW
	goto a
s:
	if b != 0 {
		goto z
	}
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aH + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	O = h + H
	j = d - O
	if -1 < j {
		goto B
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bx, 16883941)
	a = m.M
	l = bw
c:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l
	aR = 0
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = *(*int32)(unsafe.Add(a, uint32(bE+88)))
	if aS == aR {
		aT = aR
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = bF
C:
	if aT != 0 {
		goto D
	}
	n = c
	goto a
v:
	e = Fn2328(m, 19573120)
	a = m.M
	if e == 0 {
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	if -1 < d {
		goto E
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bj, 16883995)
	a = m.M
	t = bi
f:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = t
	if t != 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq <= 1073741823 {
		goto G
	}
	k = 0
	goto b
E:
	if d == 0 {
		t = 19690960
		goto f
	}
	if !(uint32(d) < 2147483631) {
		bk = 0
		bl = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bl, 16905618)
		a = m.M
		t = bk
		goto f
	}
	s = Fn2589(m, d+17)
	a = m.M
	if s == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19575216
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = am + 1
I:
	Fn2386(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(s+8))) = d
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(s+d+16))) = uint8(bm)
	ao = s
J:
	ap = ao
K:
	t = ap
	goto f
H:
	an = Fn4493(m)
	a = m.M
	if an != 0 {
		ao = an
		goto J
	}
	ap = 0
	goto K
F:
	as = 16
	K = t + as
	*(*int32)(unsafe.Add(a, uint32(e+20))) = K
	*(*int32)(unsafe.Add(a, uint32(e+as))) = K
	at = 8
	bn = *(*int32)(unsafe.Add(a, uint32(t+at)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bn
	*(*int32)(unsafe.Add(a, uint32(e+at))) = d
	if y == 0 {
		k = e
		goto b
	}
	if d == 0 {
		k = e
		goto b
	}
	if d == 0 {
		k = e
		goto b
	}
	base.MemoryCopy(m, K, y, d)
	k = e
	goto b
G:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		k = 0
		goto b
	}
	Fn2323(m, e)
	a = m.M
	k = 0
	goto b
x:
	L = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		n = L
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		aW = L
		goto k
	}
	n = L
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < h {
		goto L
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, br, 16883995)
	a = m.M
	v = bq
g:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = v
	if v != 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if aD <= 1073741823 {
		goto N
	}
	q = 0
	goto e
L:
	if h == 0 {
		v = 19690960
		goto g
	}
	if !(uint32(h) < 2147483631) {
		bs = 0
		bt = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bt, 16905618)
		a = m.M
		v = bs
		goto g
	}
	u = Fn2589(m, h+17)
	a = m.M
	if u == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19575216
	az = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = az + 1
P:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(u+8))) = h
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(u+h+16))) = uint8(bu)
	aB = u
Q:
	aC = aB
R:
	v = aC
	goto g
O:
	aA = Fn4493(m)
	a = m.M
	if aA != 0 {
		aB = aA
		goto Q
	}
	aC = 0
	goto R
M:
	aF = 16
	N = v + aF
	*(*int32)(unsafe.Add(a, uint32(b+20))) = N
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = N
	aG = 8
	bv = *(*int32)(unsafe.Add(a, uint32(v+aG)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bv
	*(*int32)(unsafe.Add(a, uint32(b+aG))) = h
	if y == 0 {
		q = b
		goto e
	}
	if h == 0 {
		q = b
		goto e
	}
	if h == 0 {
		q = b
		goto e
	}
	base.MemoryCopy(m, N, y, h)
	q = b
	goto e
N:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		q = 0
		goto e
	}
	Fn2323(m, b)
	a = m.M
	q = 0
	goto e
B:
	f = Fn2328(m, 19573120)
	a = m.M
	if f == 0 {
		l = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 0
	if -1 < j {
		goto S
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bz, 16883995)
	a = m.M
	x = by
h:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = x
	if x != 0 {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto U
	}
	l = 0
	goto c
S:
	if j == 0 {
		x = 19690960
		goto h
	}
	if !(uint32(j) < 2147483631) {
		bA = 0
		bB = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bB, 16905618)
		a = m.M
		x = bA
		goto h
	}
	w = Fn2589(m, j+17)
	a = m.M
	if w == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19575216
	aI = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aI + 1
W:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = j
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(w+j+16))) = uint8(bC)
	aK = w
X:
	aL = aK
Y:
	x = aL
	goto h
V:
	aJ = Fn4493(m)
	a = m.M
	if aJ != 0 {
		aK = aJ
		goto X
	}
	aL = 0
	goto Y
T:
	aO = 16
	P = x + aO
	*(*int32)(unsafe.Add(a, uint32(f+20))) = P
	*(*int32)(unsafe.Add(a, uint32(f+aO))) = P
	aP = 8
	bD = *(*int32)(unsafe.Add(a, uint32(x+aP)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bD
	*(*int32)(unsafe.Add(a, uint32(f+aP))) = j
	if d == O {
		l = f
		goto c
	}
	aQ = y + O
	if aQ == 0 {
		l = f
		goto c
	}
	if j == 0 {
		l = f
		goto c
	}
	base.MemoryCopy(m, P, aQ, j)
	l = f
	goto c
U:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		l = 0
		goto c
	}
	Fn2323(m, f)
	a = m.M
	l = 0
	goto c
D:
	Q = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		n = Q
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		n = Q
		goto a
	}
	aW = Q
	goto k
}
func Fn804(m *base.Module, l0 int32) int32 {
	a := m.M
	var bE, z, bF, bG, ar, r, bH, bI, bJ, bK, as, bL, at, bM, au, av int32
	var bN, h, bO, T, bP, g, U, bQ, bR, V, bS, bT, A, aw, ax, B int32
	var bU, bV, bW, bX, W, C, ay, s, bY, bZ, b0, D, X, b1, b2, az int32
	var b3, e, aA, E, b4, b5, aB, b, aC, t, aD, Y, Z, b6, b7, F int32
	var aa, ab, aE, b8, aF, ac, G, u, b9, ca, H, aG, j, cb, aH, l int32
	var aI, cc, aJ, aK, aL, cd, ce, cf, cg, aM, v, aN, aO, n, aP, aQ int32
	var aR, ch, aS, ci, aT, cj, aU, ad, ck, cl, ae, i, cm, aV, cn, aW int32
	var I, J, co, aX, cp, aY, aZ, w, a0, cq, cr, af, cs, ag, a1, o int32
	var a2, K, ct, cu, a3, a4, cv, a5, a6, ah, ai, a7, a8, a9, ba, cw int32
	var cx, bb, L, cy, cz, aj, cA, bc, k, cB, cC, cD, N, ak, cE, cF int32
	var bd, cG, f, be, O, cH, cI, bf, d, al, cJ, cK, am, an, ao, bg int32
	var cL, cM, bh, p, bi, cN, bj, bk, bl, cO, cP, cQ, cR, bm, x, bn int32
	var bo, q, bp, cS, bq, cT, br, cU, bs, cV, cW, cX, y, ap, bt, bu int32
	var aq, cY, cZ, bv, c0, bw, c1, c2, bx, c3, c4, c5, c6, P, by, bz int32
	var bA, Q, c7, c8, R, bB, bC, bD, S, c9, da, c int32
	_, _, _, _, _ = bF, bJ, b3, cG, c6
	bE = m.G0
	z = bE - 16
	m.G0 = z
	if l0 != 0 {
		goto I
	}
	bF = 0
	bG = m.G0
	ar = 16
	r = bG - ar
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r))) = 16937540
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 3130
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	bJ = Fn4459(m, bH, bI, 16855515, r)
	a = m.M
	m.G0 = r + ar
	c = 0
a:
	m.G0 = z + 16
	return c
I:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bK != 19575216 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as <= 1073741823 {
		goto K
	}
	c = l0
	goto a
J:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(bL+80)))
	if at != 0 {
		goto L
	}
	au = 0
M:
	if au == 0 {
		goto N
	}
	av = 0
	bN = m.G0
	h = bN - 48
	m.G0 = h
	bO = Fn524(m, l0, h+4, 284)
	a = m.M
	if bO < av {
		W = av
		goto l
	}
	T = 0
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = Fn774(m, bP, T)
	a = m.M
	if g == T {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+256)))
	if U == 0 {
		V = g
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g+264)))
	if bQ == 0 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U+20)))
	V = bR
n:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = Fn2171(m, V, h+4, bS, 67)
	a = m.M
	if -1 < bT {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+256)))
	if A == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		goto f
	}
	Fn2323(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	if bU != 0 {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16]))) = g
m:
	Fn519(m, h+4)
	a = m.M
	W = T
l:
	m.G0 = h + 48
	c = W
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = as + 1
	c = l0
	goto a
N:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C != 19608672 {
		goto R
	}
	ay = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < s {
		goto S
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bZ, 16984571)
	a = m.M
	b = bY
o:
	if b == 0 {
		c = ay
		goto a
	}
	aC = 256
	t = *(*int32)(unsafe.Add(a, uint32(b+aC)))
	if t != 0 {
		goto T
	}
	aD = b + 260
	*(*int32)(unsafe.Add(a, uint32(aD))) = 256
	F = b
	aa = aC
	ab = aD
p:
	aE = l0 + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if b8 < 1 {
		bb = F
		L = t
		goto q
	}
	aF = b + 264
	ac = F
	G = aa
	u = 0
U:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(b9) <= uint32(u) {
		j = 0
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = *(*int32)(unsafe.Add(a, uint32(ca+u<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		j = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
	j = H
r:
	if j == 0 {
		goto c
	}
	cb = m.G0
	aH = cb - 16
	m.G0 = aH
	l = Fn509(m, j)
	a = m.M
	if l != 0 {
		goto V
	}
	n = -1
g:
	m.G0 = aH + 16
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto s
	}
	Fn2323(m, j)
	a = m.M
s:
	if n != -1 {
		goto W
	}
	aR = 0
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = *(*int32)(unsafe.Add(a, uint32(ch+88)))
	if aS == aR {
		aT = aR
		goto X
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = ci
X:
	if aT == 0 {
		goto t
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if R == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		goto d
	}
	Fn2323(m, R)
	a = m.M
d:
	bD = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	if c9 != 0 {
		goto Y
	}
	da = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = da
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16]))) = b
	c = bD
	goto a
L:
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	au = base.B2i32(bM != 0)
	goto M
O:
	V = U + 16
	goto n
Q:
	Fn2582(m, g)
	a = m.M
	goto m
P:
	Fn519(m, h+4)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(g+260)))
	bX = Fn776(m, g, bW)
	a = m.M
	W = bX
	goto l
R:
	if C != 19637168 {
		goto Z
	}
	bc = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < k {
		goto aa
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cC, 16984571)
	a = m.M
	d = cB
u:
	if d == 0 {
		c = bc
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if al == 0 {
		am = d
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if cJ == 0 {
		goto ab
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al+20)))
	am = cK
v:
	if k < 1 {
		goto w
	}
	an = l0 + 16
	ao = am
	bg = k
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	cM = m.G0
	bh = cM - 16
	m.G0 = bh
	p = Fn509(m, cL)
	a = m.M
	if p != 0 {
		goto ad
	}
	q = -1
h:
	m.G0 = bh + 16
	if q != -1 {
		goto ae
	}
	bp = 0
	cS = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(cS+88)))
	if bq == bp {
		br = bp
		goto af
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = cT
af:
	if br == 0 {
		goto x
	}
ag:
	P = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if P == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto i
	}
	Fn2323(m, P)
	a = m.M
i:
	bA = 0
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	if c7 != 0 {
		goto ah
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16]))) = d
	c = bA
	goto a
S:
	b0 = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	if X == b0 {
		goto ai
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16]))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15]))) = b2 + -1
	e = X
aj:
	*(*int32)(unsafe.Add(a, uint32(e+268))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+264))) = ay
	*(*int64)(unsafe.Add(a, uint32(e+256))) = 0
	if s == 0 {
		aB = e
		goto ak
	}
	if uint32(s) < 257 {
		goto y
	}
	aA = Fn770(m, 0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+256))) = aA
	if aA != 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	if b4 != 0 {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16]))) = e
z:
	aB = 0
ak:
	b = aB
	goto o
y:
	*(*int32)(unsafe.Add(a, uint32(e+260))) = s
	b = e
	goto o
ai:
	az = Fn2579(m, 272)
	a = m.M
	if az != 0 {
		e = az
		goto aj
	}
	b3 = Fn4493(m)
	a = m.M
	goto z
al:
	Fn2582(m, e)
	a = m.M
	goto z
T:
	Y = b + 260
	Z = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	b6 = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if b6 != 0 {
		b7 = *(*int32)(unsafe.Add(a, uint32(t+20)))
		F = b7
		aa = Z
		ab = Y
		goto p
	}
	F = t + 16
	aa = Z
	ab = Y
	goto p
q:
	if L == 0 {
		aj = b
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cy == 0 {
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L+20)))
	aj = cz
A:
	cA = Fn776(m, b, bb-aj)
	a = m.M
	c = cA
	goto a
an:
	cx = *(*int32)(unsafe.Add(a, uint32(b+256)))
	bb = a9
	L = cx
	goto q
V:
	aI = Fn1792(m, l)
	a = m.M
	if aI != -1 {
		v = aI
		goto B
	}
	cc = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if aK == cc {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if aL == 0 {
		goto j
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[13]))
	cf = Fn4470(m, aL, ce)
	a = m.M
	if cf == cd {
		goto j
	}
	Fn4460(m, aJ)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cg&3 == 2 {
		goto ao
	}
	aM = 2147483647
ap:
	v = aM
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		n = v
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		n = v
		goto g
	}
	Fn2323(m, l)
	a = m.M
	n = v
	goto g
j:
	v = -1
	goto B
ao:
	aM = -2147483648
	goto ap
aq:
	if u < G {
		ai = ac
		a7 = G
		goto ar
	}
	aU = b + 256
	ad = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ad == 0 {
		ae = b
		goto C
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ck == 0 {
		goto as
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	ae = cl
C:
	i = G + 1
	if -1 < i {
		goto at
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cm, 16984571)
	a = m.M
	o = -1
b:
	if o < 0 {
		goto c
	}
	a2 = ac - ae
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	if K == 0 {
		goto au
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ct == 0 {
		goto av
	}
	cu = *(*int32)(unsafe.Add(a, uint32(K+20)))
	a3 = cu
aw:
	a4 = a3 + a2
	if a4 == 0 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(K+8)))
	a6 = a4
	ah = cv
ax:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ah
	ai = a6
	a7 = ah
ar:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(n)
	a8 = 1
	a9 = ai + a8
	ba = u + a8
	cw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ba < cw {
		ac = a9
		G = a7
		u = ba
		goto U
	}
	goto an
t:
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cj, 17018614)
	a = m.M
	goto c
W:
	if uint32(n) < 256 {
		goto aq
	}
	goto t
as:
	ae = ad + 16
	goto C
at:
	aV = b + 260
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if i <= cn {
		goto e
	}
	aW = 256
	I = b + aW
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		aX = aW
		goto ay
	}
	co = *(*int32)(unsafe.Add(a, uint32(J+8)))
	aX = co
ay:
	if i <= aX {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+268)))
	if cp == 0 {
		w = i
		goto az
	}
	aY = int32(uint32(i) >> 2)
	if uint32(aY^2147483647) < uint32(i) {
		goto aA
	}
	aZ = aY
aB:
	w = aZ + i
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if J == 0 {
		goto aC
	}
	if a0 == 0 {
		goto aD
	}
	cq = Fn673(m, J, w)
	a = m.M
	if cq != 0 {
		o = -1
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(aV))) = i
	o = 0
	goto b
aA:
	aZ = 0
	goto aB
aC:
	if a0 == 0 {
		goto aE
	}
	af = Fn670(m, 0, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	if af != 0 {
		goto aF
	}
	o = -1
	goto b
aD:
	cr = Fn816(m, I, w)
	a = m.M
	if cr == 0 {
		goto e
	}
	o = -1
	goto b
D:
	base.MemoryCopy(m, a1, b, int32(256))
	goto e
aE:
	ag = Fn770(m, 0, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = ag
	if ag != 0 {
		goto aG
	}
	o = -1
	goto b
aF:
	cs = *(*int32)(unsafe.Add(a, uint32(af+20)))
	a1 = cs
	goto D
aG:
	a1 = ag + 16
	goto D
au:
	a5 = b + a2
	if a5 == 0 {
		goto d
	}
	a6 = a5
	ah = 256
	goto ax
av:
	a3 = K + 16
	goto aw
am:
	aj = L + 16
	goto A
Z:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if cX&16 != 0 {
		bx = C
		goto E
	}
	y = Fn591(m, l0)
	a = m.M
	if y == 0 {
		goto aH
	}
	ap = Fn806(m, y, l0)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		c = ap
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		c = ap
		goto a
	}
	Fn2323(m, y)
	a = m.M
	c = ap
	goto a
aa:
	cD = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16])))
	if ak == cD {
		goto aI
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16]))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15]))) = cF + -1
	f = ak
aJ:
	*(*int32)(unsafe.Add(a, uint32(f+268))) = 1
	*(*int32)(unsafe.Add(a, uint32(f+264))) = bc
	*(*int64)(unsafe.Add(a, uint32(f+256))) = 0
	if k == 0 {
		bf = f
		goto aK
	}
	if uint32(k) < 257 {
		goto F
	}
	be = Fn770(m, 0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+256))) = be
	if be != 0 {
		goto F
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	cH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	if cH != 0 {
		goto aL
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16]))) = f
G:
	bf = 0
aK:
	d = bf
	goto u
F:
	*(*int32)(unsafe.Add(a, uint32(f+260))) = k
	d = f
	goto u
aI:
	bd = Fn2579(m, 272)
	a = m.M
	if bd != 0 {
		f = bd
		goto aJ
	}
	cG = Fn4493(m)
	a = m.M
	goto G
aL:
	Fn2582(m, f)
	a = m.M
	goto G
ab:
	am = al + 16
	goto v
w:
	cV = *(*int32)(unsafe.Add(a, uint32(d+260)))
	cW = Fn776(m, d, cV)
	a = m.M
	c = cW
	goto a
aM:
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(q)
	bs = bg + -1
	if bs != 0 {
		an = an + 4
		ao = ao + 1
		bg = bs
		goto ac
	}
	goto w
x:
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cU, 17018614)
	a = m.M
	goto ag
ae:
	if uint32(q) < 256 {
		goto aM
	}
	goto x
ad:
	bi = Fn1792(m, p)
	a = m.M
	if bi != -1 {
		x = bi
		goto H
	}
	cN = 0
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if bk == cN {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if bl == 0 {
		goto k
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[13]))
	cQ = Fn4470(m, bl, cP)
	a = m.M
	if cQ == cO {
		goto k
	}
	Fn4460(m, bj)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cR&3 == 2 {
		goto aN
	}
	bm = 2147483647
aO:
	x = bm
H:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		q = x
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		q = x
		goto h
	}
	Fn2323(m, p)
	a = m.M
	q = x
	goto h
k:
	x = -1
	goto H
aN:
	bm = -2147483648
	goto aO
E:
	c3 = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[17]))
	c6 = Fn4454(m, c5, 16816536, z)
	a = m.M
	c = c4
	goto a
aH:
	aq = 0
	cY = *(*int32)(unsafe.Add(a, _consts[17]))
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ+88)))
	if bv == aq {
		bw = aq
		goto aP
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = c0
aP:
	c1 = Fn4470(m, bw, cY)
	a = m.M
	if c1 == 0 {
		c = aq
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = c2
	goto E
ah:
	Fn2582(m, d)
	a = m.M
	c = bA
	goto a
Y:
	Fn2582(m, b)
	a = m.M
	c = bD
	goto a
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bt, h, p, bu, D, U, V, q, aj, E, F, ak, g, al, am, y int32
	var bv, bw, bx, l, by, bz, bA, an, bB, c, bC, G, bD, H, bE, ao int32
	var I, bF, W, r, ap, aq, ar, as, X, at, au, av, Y, aw, ax, bG int32
	var z, ay, bH, bI, az, J, bJ, bK, bL, n, bM, bN, bO, aA, bP, e int32
	var bQ, K, bR, L, bS, aB, N, bT, Z, s, aC, aD, aE, aF, aa, aG int32
	var aH, aI, ab, aJ, aK, bU, A, aL, bV, bW, bX, O, P, ac, aM, bY int32
	var bZ, aN, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, aO, f, ca, t int32
	var aP, cb, cc, aQ, ad, cd, B, u, ce, i, Q, cf, ae, aR, cg, ch int32
	var ci, aS, aT, af, aU, cj, ck, o, k, aV, aW, cl, cm, ag, cn, co int32
	var aX, aY, aZ, cp, a0, cq, a1, a2, cr, cs, ct, a3, cu, a4, cv, R int32
	var v, a5, cw, ah, a6, a7, cx, cy, cz, cA, a8, cB, cC, cD, C, a9 int32
	var ba, j, bb, cE, bc, cF, bd, ai, cG, cH, be, cI, bf, cJ, bg, cK int32
	var bh, S, bi, bj, cL, cM, cN, cO, cP, w, cQ, bk, T, d, bl, cR int32
	var x, bm, bn, bo, cS, bp, bq, br, bs, b int32
	_, _, _, _, _, _, _, _ = bB, bP, cg, ch, cj, ck, co, cD
	bt = m.G0
	h = bt - 32
	m.G0 = h
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	U = l1 + 16
	V = bu + p
l:
	q = 0
	aj = Fn4625(m, U, p, l2, q, 19576344, q, 3, q, q, h+20)
	a = m.M
	if aj == q {
		b = q
		goto a
	}
	E = aj
	F = V
u:
	if F != 0 {
		goto v
	}
	ak = 0
	ac = ak
	aM = ak
w:
	if aM|ac == 0 {
		goto x
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[17]))
	if ac != 0 {
		goto y
	}
	aN = 16788860
z:
	Fn4467(m, bZ, aN)
	a = m.M
	b = bY
a:
	m.G0 = h + 32
	return b
t:
	D = l1 + 16
	if D == 0 {
		U = D
		V = p
		goto l
	}
	if 4 <= uint32(p) {
		U = D
		V = p
		goto l
	}
	E = D
	F = p
	goto u
m:
	Fn2323(m, br)
	a = m.M
	b = bs
	goto a
c:
	if l0 != 19575216 {
		goto A
	}
	b = d
	goto a
n:
	f = Fn2867(m, g, 19699428)
	a = m.M
	if f == 0 {
		goto B
	}
	ca = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aP+85))))
	if cb&8 == ca {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f+cc)))
	if aQ != 0 {
		goto D
	}
C:
	ad = 0
	cd = Fn889(m, t, f, ad, ad, ad)
	a = m.M
	k = cd
E:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto o
	}
	Fn2323(m, f)
	a = m.M
o:
	if k != 0 {
		goto F
	}
	b = 0
	goto a
G:
	if O == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&16 != 0 {
		goto I
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, b4, 16788893)
	a = m.M
	b = b3
	goto a
v:
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == 0 {
		am = F
		goto J
	}
	al = F + -1
	if al == 0 {
		goto n
	}
	am = al
J:
	y = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if y != 0 {
		goto K
	}
	az = 0
L:
	J = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+87))))
	if bK&16 != 0 {
		goto M
	}
	bL = m.G0
	n = bL - 16
	m.G0 = n
	bM = *(*int32)(unsafe.Add(a, _consts[17]))
	if J != 19619644 {
		goto N
	}
	aA = 16896318
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(n))) = 16817289
	bP = Fn4454(m, bM, 16823403, n)
	a = m.M
	m.G0 = n + 16
	b = 0
	goto a
p:
	if g != 0 {
		goto G
	}
	ac = O
	aM = P
	goto w
K:
	bv = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+87))))
	if bw&16 != 0 {
		goto P
	}
	bx = m.G0
	l = bx - 16
	m.G0 = l
	by = *(*int32)(unsafe.Add(a, _consts[17]))
	if y != 19619644 {
		goto Q
	}
	an = 16896318
R:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(l))) = 16817289
	bB = Fn4454(m, by, 16823403, l)
	a = m.M
	m.G0 = l + 16
	b = 0
	goto a
P:
	c = Fn3380(m, y, h+16)
	a = m.M
	if c == 0 {
		goto S
	}
	if c&3 == 0 {
		r = c
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bC != 0 {
		goto T
	}
	ay = c - c
U:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ay == bH {
		goto V
	}
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bI, 16842662)
	a = m.M
S:
	b = 0
	goto a
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	an = bA
	goto R
V:
	if uint32(am) <= 1 {
		O = c
		P = 0
		goto p
	}
	az = c
	goto L
e:
	ay = z - c
	goto U
d:
	ap = r + -5
	aq = r + -4
W:
	ar = 4
	as = ap + ar
	X = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = X
		goto W
	}
	av = as
	Y = X
X:
	aw = 1
	ax = av + aw
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bG != 0 {
		av = ax
		Y = Y + aw
		goto X
	}
	z = ax
	goto e
T:
	G = c + 1
	if G&3 == 0 {
		r = G
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bD == 0 {
		z = G
		goto e
	}
	H = c + 2
	if H&3 == 0 {
		r = H
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bE == 0 {
		z = H
		goto e
	}
	ao = 3
	I = c + ao
	if I&ao == 0 {
		r = I
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bF == 0 {
		z = I
		goto e
	}
	W = c + 4
	if W&3 != 0 {
		z = W
		goto e
	}
	r = W
	goto d
M:
	e = Fn3380(m, J, h+12)
	a = m.M
	if e != 0 {
		goto Y
	}
	b = 0
	goto a
N:
	bN = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	aA = bO
	goto O
Y:
	if e&3 == 0 {
		s = e
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bQ != 0 {
		goto Z
	}
	aL = e - e
aa:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aL == bV {
		O = az
		P = e
		goto p
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bX, 16842662)
	a = m.M
	b = bW
	goto a
g:
	aL = A - e
	goto aa
f:
	aC = s + -5
	aD = s + -4
ab:
	aE = 4
	aF = aC + aE
	aa = aD + aE
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	aH = -2139062144
	if (16843008-aG|aG)&aH == aH {
		aC = aF
		aD = aa
		goto ab
	}
	aI = aF
	ab = aa
ac:
	aJ = 1
	aK = aI + aJ
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bU != 0 {
		aI = aK
		ab = ab + aJ
		goto ac
	}
	A = aK
	goto g
Z:
	K = e + 1
	if K&3 == 0 {
		s = K
		goto f
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bR == 0 {
		A = K
		goto g
	}
	L = e + 2
	if L&3 == 0 {
		s = L
		goto f
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bS == 0 {
		A = L
		goto g
	}
	aB = 3
	N = e + aB
	if N&aB == 0 {
		s = N
		goto f
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bT == 0 {
		A = N
		goto g
	}
	Z = e + 4
	if Z&3 != 0 {
		A = Z
		goto g
	}
	s = Z
	goto f
x:
	b0 = *(*int32)(unsafe.Add(a, _consts[18]))
	d = b0
	goto c
y:
	aN = 16788893
	goto z
H:
	if P == 0 {
		goto n
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[17]))
	b8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+84)))
	if b9&268435456 != 0 {
		goto ad
	}
	aO = 16788860
ae:
	Fn4467(m, b7, aO)
	a = m.M
	b = b6
	goto a
I:
	b5 = Fn3357(m, g, O, P)
	a = m.M
	d = b5
	goto c
ad:
	aO = 16880698
	goto ae
B:
	aZ = 0
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if a0 == aZ {
		a1 = aZ
		goto af
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = cq
af:
	if a1 == 0 {
		goto ag
	}
	b = 0
	goto a
D:
	B = 0
	u = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, B, B, B)
	a = m.M
	ce = m.G0
	i = ce - 64
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if u != 0 {
		goto ah
	}
	if Q == 0 {
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if cf != 0 {
		o = 0
		goto b
	}
ai:
	ae = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	if f == ae {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	cg = Fn4459(m, t, aR, 16854222, i+16)
	a = m.M
	o = ae
b:
	m.G0 = i + 64
	k = o
	goto E
ah:
	if Q == 0 {
		o = u
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if ci == 0 {
		o = u
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto q
	}
	Fn2323(m, u)
	a = m.M
q:
	af = 0
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	if f == af {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = f
	cj = Fn4489(m, t, aU, 16794399, i+48)
	a = m.M
	o = af
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	ch = Fn4459(m, t, aR, 16854176, i)
	a = m.M
	o = ae
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = B
	ck = Fn4489(m, t, aU, 16794356, i+32)
	a = m.M
	o = af
	goto b
F:
	cl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+87))))
	if cm&8 != 0 {
		d = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	ag = 0
	cn = *(*int32)(unsafe.Add(a, _consts[17]))
	co = Fn4454(m, cn, 16951077, h)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		b = ag
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY == 0 {
		br = k
		bs = ag
		goto m
	}
	b = ag
	goto a
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a2+87))))
	if cr&16 != 0 {
		cs = 0
		ct = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, ct, 16880698)
		a = m.M
		b = cs
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+48)))
	if a3 == 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a3+132)))
	if cu == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[13]))
	cv = m.G0
	R = cv - 16
	m.G0 = R
	v = Fn509(m, g)
	a = m.M
	if v != 0 {
		goto al
	}
	j = -1
j:
	m.G0 = R + 16
	if j != -1 {
		goto am
	}
	bb = 0
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = *(*int32)(unsafe.Add(a, uint32(cE+88)))
	if bc == bb {
		bd = bb
		goto an
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = cF
an:
	if bd == 0 {
		goto r
	}
	ai = 0
	cG = *(*int32)(unsafe.Add(a, _consts[17]))
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(cH+88)))
	if be == ai {
		bf = ai
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be+4)))
	bf = cI
ao:
	cJ = Fn4470(m, bf, cG)
	a = m.M
	if cJ == 0 {
		b = ai
		goto a
	}
	bg = 0
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = cK + 88
	S = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	if S == bg {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bj
	if bj != 0 {
		goto h
	}
	Fn2323(m, S)
	a = m.M
h:
	cL = Fn804(m, g)
	a = m.M
	d = cL
	goto c
ap:
	if j != 0 {
		goto aq
	}
	T = 19690960
k:
	d = T
	goto c
r:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cN, 16787689)
	a = m.M
	b = cM
	goto a
am:
	if -1 < j {
		goto ap
	}
	goto r
al:
	a5 = Fn1792(m, v)
	a = m.M
	if a5 != -1 {
		C = a5
		goto s
	}
	cw = 0
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if a6 == cw {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if a7 == 0 {
		goto i
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	cz = Fn4470(m, a7, cy)
	a = m.M
	if cz == cx {
		goto i
	}
	Fn4460(m, ah)
	a = m.M
	if a4 != 0 {
		goto ar
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cA&3 == 2 {
		goto as
	}
	a8 = 2147483647
at:
	C = a8
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		j = C
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		j = C
		goto j
	}
	Fn2323(m, v)
	a = m.M
	j = C
	goto j
i:
	C = -1
	goto s
ar:
	cB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	cD = Fn4459(m, ah, a4, 16846570, R)
	a = m.M
	goto i
as:
	a8 = -2147483648
	goto at
aq:
	if !(uint32(j) < 2147483631) {
		cO = 0
		cP = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, cP, 16905618)
		a = m.M
		T = cO
		goto k
	}
	w = Fn2590(m, 1, j+17)
	a = m.M
	if w == 0 {
		cQ = Fn4493(m)
		a = m.M
		T = cQ
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19575216
	bk = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bk + 1
au:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = j
	T = w
	goto k
A:
	if d == 0 {
		b = d
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	x = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, l0, bl)
	a = m.M
	if x == 0 {
		goto av
	}
	bm = bl + 1
	if bm == 0 {
		goto aw
	}
	bn = 16
	base.MemoryCopy(m, x+bn, d+bn, bm)
aw:
	bo = 12
	cS = *(*int32)(unsafe.Add(a, uint32(d+bo)))
	*(*int32)(unsafe.Add(a, uint32(x+bo))) = cS
av:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		b = x
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		b = x
		goto a
	}
	br = d
	bs = x
	goto m
}
func Fn1340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a9, b, H, I, ba, bb, J, bc, d, K, bd, be, L, bf, N, o int32
	var bg, bh, p, O, P, Q, R, bi, bj, S, bk, e, T, bl, bm, U int32
	var bn, V, q, bo, bp, r, W, X, Y, Z, bq, br, aa, bs, f, ab int32
	var bt, bu, ac, bv, ad, s, bw, bx, t, ae, af, ag, ah, by, bz, ai int32
	var bA, g, aj, bB, bC, ak, bD, al, u, bE, bF, v, am, an, ao, ap int32
	var bG, bH, aq, bI, h, ar, bJ, bK, as, bL, at, w, bM, bN, x, au int32
	var av, aw, ax, bO, bP, ay, bQ, i, az, bR, bS, aA, bT, aB, y, bU int32
	var bV, z, aC, aD, aE, aF, bW, bX, aG, bY, j, aH, bZ, b0, aI, b1 int32
	var aJ, A, b2, b3, B, aK, aL, aM, aN, b4, b5, aO, b6, k, aP, b7 int32
	var b8, aQ, b9, aR, C, ca, cb, D, aS, aT, aU, aV, cc, cd, aW, ce int32
	var l, aX, cf, cg, aY, ch, aZ, E, ci, cj, F, a0, a1, c, a2, a3 int32
	var G, a4, a5, a6, a7, a8, n int32
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn2374(m, a9)
	a = m.M
	if b == 0 {
		return 0
	}
	H = 16941146
	I = Fn9540(m, H)
	a = m.M
	if -1 < I {
		goto E
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bb, 16876201)
	a = m.M
	d = ba
F:
	if d == 0 {
		goto b
	}
	K = Fn597(m, b, d)
	a = m.M
	if K < 0 {
		c = d
		goto a
	}
	if K != 0 {
		goto G
	}
	if d == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+84)))
	if be&33554432 == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
H:
	bf = *(*int32)(unsafe.Add(a, uint32(b+16)))
	N = b + 8
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	if bf <= o {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = o + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bg+o<<2))) = d
	p = 0
e:
	if p < 0 {
		c = d
		goto a
	}
G:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	Q = 16942060
	R = Fn9540(m, Q)
	a = m.M
	if -1 < R {
		goto J
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bj, 16876201)
	a = m.M
	e = bi
K:
	if e == 0 {
		goto b
	}
	T = Fn597(m, b, e)
	a = m.M
	if T < 0 {
		c = e
		goto a
	}
	if T != 0 {
		goto L
	}
	if e == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+84)))
	if bm&33554432 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
M:
	bn = *(*int32)(unsafe.Add(a, uint32(b+16)))
	V = b + 8
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	if bn <= q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = q + 1
	bo = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bo+q<<2))) = e
	r = 0
h:
	if r < 0 {
		c = e
		goto a
	}
L:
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
	Y = 16941472
	Z = Fn9540(m, Y)
	a = m.M
	if -1 < Z {
		goto O
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, br, 16876201)
	a = m.M
	f = bq
P:
	if f == 0 {
		goto b
	}
	ab = Fn597(m, b, f)
	a = m.M
	if ab < 0 {
		c = f
		goto a
	}
	if ab != 0 {
		goto Q
	}
	if f == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+84)))
	if bu&33554432 == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
R:
	bv = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ad = b + 8
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bv <= s {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = s + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bw+s<<2))) = f
	t = 0
k:
	if t < 0 {
		c = f
		goto a
	}
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	ag = 16943321
	ah = Fn9540(m, ag)
	a = m.M
	if -1 < ah {
		goto T
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bz, 16876201)
	a = m.M
	g = by
U:
	if g == 0 {
		goto b
	}
	aj = Fn597(m, b, g)
	a = m.M
	if aj < 0 {
		c = g
		goto a
	}
	if aj != 0 {
		goto V
	}
	if g == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+84)))
	if bC&33554432 == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ak + 1
W:
	bD = *(*int32)(unsafe.Add(a, uint32(b+16)))
	al = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(al)))
	if bD <= u {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = u + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bE+u<<2))) = g
	v = 0
n:
	if v < 0 {
		c = g
		goto a
	}
V:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	Fn2323(m, g)
	a = m.M
o:
	ao = 16941207
	ap = Fn9540(m, ao)
	a = m.M
	if -1 < ap {
		goto Y
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bH, 16876201)
	a = m.M
	h = bG
Z:
	if h == 0 {
		goto b
	}
	ar = Fn597(m, b, h)
	a = m.M
	if ar < 0 {
		c = h
		goto a
	}
	if ar != 0 {
		goto aa
	}
	if h == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+84)))
	if bK&33554432 == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	at = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	if bL <= w {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = w + 1
	bM = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bM+w<<2))) = h
	x = 0
q:
	if x < 0 {
		c = h
		goto a
	}
aa:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto r
	}
	Fn2323(m, h)
	a = m.M
r:
	aw = 16941441
	ax = Fn9540(m, aw)
	a = m.M
	if -1 < ax {
		goto ad
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bP, 16876201)
	a = m.M
	i = bO
ae:
	if i == 0 {
		goto b
	}
	az = Fn597(m, b, i)
	a = m.M
	if az < 0 {
		c = i
		goto a
	}
	if az != 0 {
		goto af
	}
	if i == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+84)))
	if bS&33554432 == 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aA + 1
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aB = b + 8
	y = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bT <= y {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = y + 1
	bU = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bU+y<<2))) = i
	z = 0
t:
	if z < 0 {
		c = i
		goto a
	}
af:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto u
	}
	Fn2323(m, i)
	a = m.M
u:
	aE = 16941541
	aF = Fn9540(m, aE)
	a = m.M
	if -1 < aF {
		goto ai
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bX, 16876201)
	a = m.M
	j = bW
aj:
	if j == 0 {
		goto b
	}
	aH = Fn597(m, b, j)
	a = m.M
	if aH < 0 {
		c = j
		goto a
	}
	if aH != 0 {
		goto ak
	}
	if j == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+84)))
	if b0&33554432 == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
al:
	b1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aJ = b + 8
	A = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b1 <= A {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = A + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b2+A<<2))) = j
	B = 0
w:
	if B < 0 {
		c = j
		goto a
	}
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto x
	}
	Fn2323(m, j)
	a = m.M
x:
	aM = 16940060
	aN = Fn9540(m, aM)
	a = m.M
	if -1 < aN {
		goto an
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, b5, 16876201)
	a = m.M
	k = b4
ao:
	if k == 0 {
		goto b
	}
	aP = Fn597(m, b, k)
	a = m.M
	if aP < 0 {
		c = k
		goto a
	}
	if aP != 0 {
		goto ap
	}
	if k == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+84)))
	if b8&33554432 == 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
aq:
	b9 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aR = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b9 <= C {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = C + 1
	ca = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ca+C<<2))) = k
	D = 0
z:
	if D < 0 {
		c = k
		goto a
	}
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto A
	}
	Fn2323(m, k)
	a = m.M
A:
	aU = 16943138
	aV = Fn9540(m, aU)
	a = m.M
	if -1 < aV {
		goto as
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, cd, 16876201)
	a = m.M
	l = cc
at:
	if l == 0 {
		goto b
	}
	aX = Fn597(m, b, l)
	a = m.M
	if aX < 0 {
		c = l
		goto a
	}
	if aX != 0 {
		goto au
	}
	if l == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+84)))
	if cg&33554432 == 0 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
av:
	ch = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aZ = b + 8
	E = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ch <= E {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = E + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ci+E<<2))) = l
	F = 0
C:
	if F < 0 {
		c = l
		goto a
	}
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		n = b
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		n = b
		goto c
	}
	a7 = b
	a8 = l
ax:
	Fn2323(m, a8)
	a = m.M
	n = a7
c:
	return n
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	if a3 != 0 {
		goto D
	}
	Fn2323(m, b)
	a = m.M
D:
	G = 0
	if c == G {
		n = G
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		n = G
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	a6 = 0
	if a5 != 0 {
		n = a6
		goto c
	}
	a7 = a6
	a8 = c
	goto ax
b:
	c = 0
	goto a
E:
	J = 0
	bc = Fn3308(m, H, I, 1, J, J)
	a = m.M
	d = bc
	goto F
d:
	Fn4503(m, 16937432, 569)
	a = m.M
	p = -1
	goto e
I:
	bh = Fn1700(m, b, d)
	a = m.M
	p = bh
	goto e
J:
	S = 0
	bk = Fn3308(m, Q, R, 1, S, S)
	a = m.M
	e = bk
	goto K
g:
	Fn4503(m, 16937432, 569)
	a = m.M
	r = -1
	goto h
N:
	bp = Fn1700(m, b, e)
	a = m.M
	r = bp
	goto h
O:
	aa = 0
	bs = Fn3308(m, Y, Z, 1, aa, aa)
	a = m.M
	f = bs
	goto P
j:
	Fn4503(m, 16937432, 569)
	a = m.M
	t = -1
	goto k
S:
	bx = Fn1700(m, b, f)
	a = m.M
	t = bx
	goto k
T:
	ai = 0
	bA = Fn3308(m, ag, ah, 1, ai, ai)
	a = m.M
	g = bA
	goto U
m:
	Fn4503(m, 16937432, 569)
	a = m.M
	v = -1
	goto n
X:
	bF = Fn1700(m, b, g)
	a = m.M
	v = bF
	goto n
Y:
	aq = 0
	bI = Fn3308(m, ao, ap, 1, aq, aq)
	a = m.M
	h = bI
	goto Z
p:
	Fn4503(m, 16937432, 569)
	a = m.M
	x = -1
	goto q
ac:
	bN = Fn1700(m, b, h)
	a = m.M
	x = bN
	goto q
ad:
	ay = 0
	bQ = Fn3308(m, aw, ax, 1, ay, ay)
	a = m.M
	i = bQ
	goto ae
s:
	Fn4503(m, 16937432, 569)
	a = m.M
	z = -1
	goto t
ah:
	bV = Fn1700(m, b, i)
	a = m.M
	z = bV
	goto t
ai:
	aG = 0
	bY = Fn3308(m, aE, aF, 1, aG, aG)
	a = m.M
	j = bY
	goto aj
v:
	Fn4503(m, 16937432, 569)
	a = m.M
	B = -1
	goto w
am:
	b3 = Fn1700(m, b, j)
	a = m.M
	B = b3
	goto w
an:
	aO = 0
	b6 = Fn3308(m, aM, aN, 1, aO, aO)
	a = m.M
	k = b6
	goto ao
y:
	Fn4503(m, 16937432, 569)
	a = m.M
	D = -1
	goto z
ar:
	cb = Fn1700(m, b, k)
	a = m.M
	D = cb
	goto z
as:
	aW = 0
	ce = Fn3308(m, aU, aV, 1, aW, aW)
	a = m.M
	l = ce
	goto at
B:
	Fn4503(m, 16937432, 569)
	a = m.M
	F = -1
	goto C
aw:
	cj = Fn1700(m, b, l)
	a = m.M
	F = cj
	goto C
}
func Fn1353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, q, am, r, s, an, t, ao, u, ap, v, w, h, x, y, aq int32
	var z, A, B, ar, as, at, c, C, au, D, E, F, d, G, av, l int32
	var aw, ax, ay, H, az, I, aA, aB, aC, aD, J, K, aE, aF, L, aG int32
	var N, O, i, P, Q, aH, aI, aJ, aK, e, R, S, n, aL, T, U int32
	var aM, aN, aO, o, aP, V, W, f, aQ, X, Y, aR, Z, aS, aT, b int32
	var aU, aa, ab, ac, ad, ae, af, aV, aW, p, aX, aY, ag, aZ, ah, a0 int32
	var ai, a1, aj, j, ak, al, g int32
	_ = aK
	k = l0 + 35
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch q {
	case 0:
		goto i
	default:
	case 4:
		goto j
	case 5:
		g = 19619644
		goto b
	}
	ar = 4
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ar)
	if q != 2 {
		F = 1
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	at = *(*int32)(unsafe.Add(a, uint32(as+-8)))
	c = at & -2
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
l:
	au = Fn1388(m, c)
	a = m.M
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
	F = base.B2i32(au == 0)
k:
	d = l0 + 36
	G = l0 + 64
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32(l+-200) < 2 {
		goto g
	}
	if l == 244 {
		goto g
	}
	if l != 128 {
		goto d
	}
g:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(ay&-2+112)))
	if H == aw {
		goto m
	}
	I = H + 16
n:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(I+13))))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	if aC&8 == 0 {
		goto d
	}
	if base.B2i32(aA == 0) == 0 {
		goto d
	}
	aD = 5
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(aD)
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = J + 64
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if aE != d {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	L = J + 68
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
o:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = N
	Fn4554(m, d)
	a = m.M
	O = l0 + 20
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == N {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto a
	}
	Fn2323(m, i)
	a = m.M
	return 19619644
b:
	return g
a:
	return 19619644
j:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 19602000 {
		goto p
	}
	A = 16876846
q:
	if z == 19601172 {
		goto r
	}
	B = A
s:
	Fn4467(m, aq, B)
	a = m.M
	return 0
i:
	am = 5
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = r + 64
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	t = l0 + 36
	if an != t {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	u = r + 68
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
t:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = v
	Fn4554(m, t)
	a = m.M
	w = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if h == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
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
	return 19619644
p:
	A = 16876840
	goto q
r:
	B = 16876919
	goto s
d:
	if F != 0 {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[19]))
		aJ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4458(m, aJ, aI, aH)
		a = m.M
	}
	aK = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, _consts[20]))
	if R < 1073741824 {
		goto u
	}
	S = 19619645
v:
	n = l0 + 68
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = S
	T = 92
	U = e + T
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 4
	aO = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = *(*int32)(unsafe.Add(a, uint32(o+T)))
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	if V == aO {
		goto c
	}
	if V == 19619644 {
		goto c
	}
	W = o + 88
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4458(m, o, aQ, f)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	aR = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[21])))
	if Z != 0 {
		goto w
	}
	aS = Fn4015(m, e, d, 1)
	a = m.M
	b = aS
x:
	aU = *(*int32)(unsafe.Add(a, uint32(e+812)))
	if aU == 1 {
		goto y
	}
	aa = 19619644
	if b == aa {
		g = aa
		goto b
	}
	if b != 0 {
		g = b
		goto b
	}
z:
	p = 0
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if ag == p {
		ah = p
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aZ
A:
	a0 = Fn4470(m, ah, aX)
	a = m.M
	if a0 == 0 {
		g = p
		goto b
	}
	ai = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = a1 + 88
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	if j == ai {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto e
	}
	Fn2323(m, j)
	a = m.M
e:
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	I = az + 114036
	goto n
u:
	*(*int32)(unsafe.Add(a, _consts[20])) = R + 1
	S = 19619644
	goto v
w:
	aT = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, e, d, 1)
	a = m.M
	b = aT
	goto x
y:
	if b == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ab == 19602000 {
		goto B
	}
	ac = 16792256
C:
	if ab == 19601172 {
		goto D
	}
	ad = ac
E:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, aW, ad)
	a = m.M
	g = aV
	goto b
B:
	ac = 16792250
	goto C
D:
	ad = 16792288
	goto E
}
func Fn1388(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, c, t, u, H, I, v, l, d, J, f, w, K, L, x, n int32
	var N, i, g, O, b, j, P, o, y, Q, R, S, z, A, p, B int32
	var T, U, e, q, r, C, D, k, s, E, F, h int32
	_, _, _, _ = Q, R, T, U
	G = m.G0
	c = G - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19600612 {
		goto f
	}
	if t != 19601172 {
		goto g
	}
f:
	u = Fn1353(m, l0, c)
	a = m.M
	if u != 0 {
		k = u
		goto c
	}
	h = -1
b:
	m.G0 = c + 16
	return h
c:
	s = 0
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		h = s
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		h = s
		goto b
	}
	Fn2323(m, k)
	a = m.M
	h = s
	goto b
g:
	H = Fn2340(m, l0, 19708336, c+12)
	a = m.M
	if !(-1 < H) {
		*(*int32)(unsafe.Add(a, uint32(c))) = l0
		I = m.G0
		v = 16
		l = I - v
		m.G0 = l
		*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
		Fn4472(m, 16960149, c, 0)
		a = m.M
		m.G0 = l + v
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		h = 0
		goto b
	}
	J = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if K&8 == J {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+28)))
	x = *(*int32)(unsafe.Add(a, uint32(d+L)))
	if x != 0 {
		goto i
	}
h:
	n = 0
	N = Fn889(m, f, d, n, n, n)
	a = m.M
	q = N
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if D != 0 {
		goto d
	}
	Fn2323(m, r)
	a = m.M
d:
	if q != 0 {
		k = q
		goto c
	}
	h = -1
	goto b
i:
	i = 0
	g = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, i, i)
	a = m.M
	O = m.G0
	b = O - 64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto k
	}
	if j == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if P != 0 {
		e = 0
		goto a
	}
l:
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Q = Fn4459(m, f, y, 16854222, b+16)
	a = m.M
	e = o
a:
	m.G0 = b + 64
	q = e
	goto j
k:
	if j == 0 {
		e = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if S == 0 {
		e = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	T = Fn4489(m, f, B, 16794399, b+48)
	a = m.M
	e = p
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	R = Fn4459(m, f, y, 16854176, b)
	a = m.M
	e = o
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	U = Fn4489(m, f, B, 16794356, b+32)
	a = m.M
	e = p
	goto a
}
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, bq, S, au, T, U, av, aw, ax, V, ay, br, az, W, X, bs int32
	var bt, bu, t, bv, bw, bx, aA, by, bz, aB, bA, aC, bB, aD, aE, Y int32
	var aF, Z, aa, aG, aH, aI, ab, aJ, bC, aK, ac, ad, bD, bE, bF, u int32
	var bG, bH, bI, aL, bJ, bK, aM, bL, aN, bM, aO, aP, bN, v, ae, bO int32
	var bP, w, bQ, bR, aQ, h, bS, x, af, bT, bU, y, bV, aR, i, aS int32
	var bW, z, ag, bX, bY, A, bZ, b0, aT, j, b1, B, ah, b2, b3, C int32
	var b4, aU, k, aV, b5, D, ai, b6, b7, E, b8, aW, l, aX, b9, F int32
	var aj, ca, cb, G, cc, aY, n, aZ, cd, H, ak, ce, cf, I, cg, a0 int32
	var o, a1, ch, ci, cj, J, al, ck, cl, K, cm, a2, p, a3, cn, co int32
	var cp, am, cq, L, an, cr, cs, N, ct, a4, q, a5, cu, a6, cv, cw int32
	var cx, O, ao, cy, cz, P, cA, a7, r, a8, ap, cB, Q, aq, cC, cD int32
	var R, cE, a9, s, ba int32
	var cF, cG, cH, e, b, cI, cJ, cK, f, g, bb, bc, c, ar, d, bd float64
	var be, bf, bg, bh, bi, bj, bk, as, bl, at, bm float64
	var bn, bo int64
	_ = cw
	if l2 != 19619644 {
		bp = 0
		bq = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, bq, 16809004)
		a = m.M
		return bp
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S == 19603868 {
		goto w
	}
	au = 19603868
	T = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if T != 0 {
		goto x
	}
	U = S
y:
	if U != au {
		goto z
	}
	X = 1
f:
	if X == 0 {
		goto A
	}
w:
	cF = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	b = cF
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Y == 19603868 {
		goto B
	}
	aF = 19603868
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if Z != 0 {
		goto C
	}
	aa = Y
D:
	if aa != aF {
		goto E
	}
	ad = 1
h:
	if ad == 0 {
		goto F
	}
B:
	cI = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	g = cI
G:
	if base.F64_ne(g, float64(0)) != 0 {
		goto H
	}
	bN = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	if ae == bN {
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23]))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))) = bP + -1
	h = ae
i:
	Fn2386(m, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h+8))) = 4607182418800017408
	return h
j:
	cB = 0
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
	if aq == cB {
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[23]))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[24]))) = cD + -1
	s = aq
k:
	Fn2386(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = b
	ba = s
K:
	return ba
c:
	return ap
A:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+87))))
	if bt&1 == 0 {
		goto L
	}
	bu = m.G0
	t = bu - 16
	m.G0 = t
	if l0 != 0 {
		goto M
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	e = float64(-1)
a:
	m.G0 = t + 16
	if base.F64_ne(e, float64(-1)) != 0 {
		b = e
		goto g
	}
	aB = 0
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = *(*int32)(unsafe.Add(a, uint32(bA+88)))
	if aC == aB {
		aD = aB
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bB
N:
	if aD == 0 {
		b = float64(-1)
		goto g
	}
	return 0
d:
	X = W
	goto f
x:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if ax < 1 {
		W = aw
		goto d
	}
	V = T + 16
	ay = ax
O:
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if br == au {
		goto P
	}
	az = ay + -1
	if az == 0 {
		W = aw
		goto d
	}
	V = V + 4
	ay = az
	goto O
Q:
	W = 0
	goto d
z:
	av = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if av != 0 {
		U = av
		goto y
	}
	goto Q
P:
	X = 1
	goto f
L:
	aE = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aE {
		ap = 19620436
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aE + 1
	return 19620436
M:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+87))))
	if bw&1 == 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, bx, 16928100)
		a = m.M
		e = float64(-1)
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(aA)) {
		by = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		e = base.F64_convert_i32_s(by * (1 - aA&3))
		goto a
	}
	cG = Fn1840(m, l0, t+8)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if !(bn < 1025) {
		bz = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bz, 16799542)
		a = m.M
		e = float64(-1)
		goto a
	}
	cH = Fn9437(m, cG, base.I32_wrap_i64(bn))
	a = m.M
	e = cH
	goto a
l:
	ar = base.F64_abs(b)
	d = base.F64_abs(c)
	if base.F64_ne(d, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto R
	}
	if base.F64_ne(ar, float64(1)) != 0 {
		goto S
	}
	bW = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23])))
	if ag == bW {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24]))) = bY + -1
	j = ag
m:
	Fn2386(m, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j+8))) = 4607182418800017408
	return j
F:
	bD = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&1 == 0 {
		goto U
	}
	bF = m.G0
	u = bF - 16
	m.G0 = u
	if l1 != 0 {
		goto V
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	f = float64(-1)
b:
	m.G0 = u + 16
	if base.F64_ne(f, float64(-1)) != 0 {
		g = f
		goto G
	}
	aM = 0
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, uint32(bL+88)))
	if aN == aM {
		aO = aM
		goto W
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aO = bM
W:
	if aO == 0 {
		goto X
	}
	return 0
e:
	ad = ac
	goto h
C:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aI < 1 {
		ac = aH
		goto e
	}
	ab = Z + 16
	aJ = aI
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bC == aF {
		goto Z
	}
	aK = aJ + -1
	if aK == 0 {
		ac = aH
		goto e
	}
	ab = ab + 4
	aJ = aK
	goto Y
aa:
	ac = 0
	goto e
E:
	aG = *(*int32)(unsafe.Add(a, uint32(aa+128)))
	if aG != 0 {
		aa = aG
		goto D
	}
	goto aa
Z:
	ad = 1
	goto h
X:
	if base.F64_eq(b, b) != 0 {
		c = float64(-1)
		goto l
	}
	goto j
U:
	aP = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aP {
		ap = 19620436
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aP + 1
	return 19620436
V:
	bG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if bH&1 == 0 {
		bI = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, bI, 16928100)
		a = m.M
		f = float64(-1)
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(aL)) {
		bJ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		f = base.F64_convert_i32_s(bJ * (1 - aL&3))
		goto b
	}
	cJ = Fn1840(m, l1, u+8)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if !(bo < 1025) {
		bK = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bK, 16799542)
		a = m.M
		f = float64(-1)
		goto b
	}
	cK = Fn9437(m, cJ, base.I32_wrap_i64(bo))
	a = m.M
	f = cK
	goto b
H:
	if base.F64_ne(b, b) != 0 {
		goto j
	}
	if base.F64_eq(g, g) != 0 {
		c = g
		goto l
	}
	bb = float64(1)
	if base.F64_eq(b, bb) != 0 {
		goto ab
	}
	bc = g
ac:
	bS = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	af = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	if af == bS {
		goto ad
	}
	bT = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23]))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = bU + -1
	i = af
n:
	Fn2386(m, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i+8))) = bc
	aS = i
ae:
	return aS
I:
	w = Fn2589(m, 16)
	a = m.M
	if w == 0 {
		bQ = *(*int32)(unsafe.Add(a, _consts[2]))
		bR = Fn1228(m, bQ)
		a = m.M
		return bR
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19603868
	aQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aQ {
		h = w
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aQ + 1
	h = w
	goto i
ab:
	bc = bb
	goto ac
ad:
	y = Fn2589(m, 16)
	a = m.M
	if y == 0 {
		bV = Fn4493(m)
		a = m.M
		aS = bV
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19603868
	aR = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aR {
		i = y
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aR + 1
	i = y
	goto n
R:
	if base.F64_ne(ar, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto af
	}
	bd = base.F64_trunc(base.F64_mul(d, float64(0.5)))
	be = base.F64_copysign(base.F64_sub(d, base.F64_add(bd, bd)), d)
	if base.F64_gt(c, float64(0)) == 0 {
		goto ag
	}
	if base.F64_eq(be, float64(1)) != 0 {
		goto ah
	}
	bf = math.Float64frombits(uint64(0x7ff0000000000000))
ai:
	b9 = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	if aj == b9 {
		goto aj
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23]))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24]))) = cb + -1
	n = aj
o:
	Fn2386(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = bf
	aZ = n
ak:
	return aZ
S:
	if base.F64_gt(ar, float64(1))^1 == base.F64_gt(c, float64(0)) {
		goto al
	}
	b1 = 0
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	if ah == b1 {
		goto am
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))) = b3 + -1
	k = ah
p:
	Fn2386(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = math.Float64frombits(uint64(0x7ff0000000000000))
	aV = k
an:
	return aV
T:
	A = Fn2589(m, 16)
	a = m.M
	if A == 0 {
		bZ = *(*int32)(unsafe.Add(a, _consts[2]))
		b0 = Fn1228(m, bZ)
		a = m.M
		return b0
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 19603868
	aT = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aT {
		j = A
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aT + 1
	j = A
	goto m
al:
	b5 = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	if ai == b5 {
		goto ao
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24]))) = b7 + -1
	l = ai
q:
	Fn2386(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = float64(0)
	aX = l
ap:
	return aX
am:
	C = Fn2589(m, 16)
	a = m.M
	if C == 0 {
		b4 = Fn4493(m)
		a = m.M
		aV = b4
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 19603868
	aU = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aU {
		k = C
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aU + 1
	k = C
	goto p
ao:
	E = Fn2589(m, 16)
	a = m.M
	if E == 0 {
		b8 = Fn4493(m)
		a = m.M
		aX = b8
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 19603868
	aW = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aW {
		l = E
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aW + 1
	l = E
	goto q
af:
	if base.F64_ne(b, float64(0)) != 0 {
		goto aq
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto ar
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, ci, 16840515)
	a = m.M
	return ch
ag:
	bg = float64(0)
	if base.F64_eq(be, float64(1)) != 0 {
		goto as
	}
	bh = bg
at:
	cd = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23])))
	if ak == cd {
		goto au
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[24]))) = cf + -1
	o = ak
r:
	Fn2386(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = bh
	a1 = o
av:
	return a1
ah:
	bf = b
	goto ai
aj:
	G = Fn2589(m, 16)
	a = m.M
	if G == 0 {
		cc = Fn4493(m)
		a = m.M
		aZ = cc
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 19603868
	aY = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aY {
		n = G
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aY + 1
	n = G
	goto o
as:
	bh = base.F64_copysign(bg, b)
	goto at
au:
	I = Fn2589(m, 16)
	a = m.M
	if I == 0 {
		cg = Fn4493(m)
		a = m.M
		a1 = cg
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 19603868
	a0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < a0 {
		o = I
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = a0 + 1
	o = I
	goto r
aq:
	if base.F64_lt(b, float64(0)) == 0 {
		am = 1
		as = b
		goto s
	}
	if base.F64_eq(base.F64_trunc(c), c) != 0 {
		goto aw
	}
	cn = *(*int32)(unsafe.Add(a, _consts[28]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+20)))
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 19619644)
	a = m.M
	return cp
ar:
	bi = base.F64_trunc(base.F64_mul(d, float64(0.5)))
	if base.F64_eq(base.F64_sub(d, base.F64_add(bi, bi)), float64(1)) != 0 {
		goto ax
	}
	bj = float64(0)
ay:
	cj = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	al = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
	if al == cj {
		goto az
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23]))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[24]))) = cl + -1
	p = al
t:
	Fn2386(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = bj
	a3 = p
aA:
	return a3
ax:
	bj = b
	goto ay
az:
	K = Fn2589(m, 16)
	a = m.M
	if K == 0 {
		cm = Fn4493(m)
		a = m.M
		a3 = cm
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 19603868
	a2 = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < a2 {
		p = K
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = a2 + 1
	p = K
	goto t
s:
	if base.F64_ne(as, float64(1)) != 0 {
		goto aB
	}
	if am != 0 {
		goto aC
	}
	bl = float64(-1)
aD:
	cq = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	an = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	if an == cq {
		goto aE
	}
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23]))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24]))) = cs + -1
	q = an
u:
	Fn2386(m, q)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q+8))) = bl
	a5 = q
aF:
	return a5
aw:
	bk = base.F64_trunc(base.F64_mul(d, float64(0.5)))
	am = base.F64_ne(base.F64_sub(d, base.F64_add(bk, bk)), float64(1))
	as = base.F64_neg(b)
	goto s
aB:
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = cu
	at = Fn9446(m, as, c)
	a = m.M
	if base.F64_ne(base.F64_abs(at), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aG
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 68
	cv = *(*int32)(unsafe.Add(a, _consts[13]))
	cw = Fn4495(m, cv, a6, a6)
	a = m.M
	return 0
aC:
	bl = float64(1)
	goto aD
aE:
	N = Fn2589(m, 16)
	a = m.M
	if N == 0 {
		ct = Fn4493(m)
		a = m.M
		a5 = ct
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(N+4))) = 19603868
	a4 = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < a4 {
		q = N
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = a4 + 1
	q = N
	goto u
aG:
	if am != 0 {
		goto aH
	}
	bm = base.F64_neg(at)
aI:
	cx = 0
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23])))
	if ao == cx {
		goto aJ
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24]))) = cz + -1
	r = ao
v:
	Fn2386(m, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r+8))) = bm
	a8 = r
aK:
	ap = a8
	goto c
aH:
	bm = at
	goto aI
aJ:
	P = Fn2589(m, 16)
	a = m.M
	if P == 0 {
		cA = Fn4493(m)
		a = m.M
		a8 = cA
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 19603868
	a7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < a7 {
		r = P
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = a7 + 1
	r = P
	goto v
J:
	R = Fn2589(m, 16)
	a = m.M
	if R == 0 {
		cE = Fn4493(m)
		a = m.M
		ba = cE
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 19603868
	a9 = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < a9 {
		s = R
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = a9 + 1
	s = R
	goto k
}
func Fn1589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, c, aJ, R, u, v, l, S, e, T, w, U, x, y, V, W int32
	var X, z, Y, aK, Z, A, B, C, aL, aM, g, aN, aO, aP, aa, aQ int32
	var h, ab, p, aR, aS, aT, i, aU, aV, aW, ac, aX, ad, ae, af, q int32
	var D, ag, r, E, F, ah, ai, aj, ak, G, H, al, am, an, ao, aY int32
	var I, j, s, J, ap, aZ, a0, a1, a2, aq, a3, a4, d, n, K, o int32
	var f, L, ar, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, as, t int32
	var at, au, av, aw, bg, bh, bi, N, ax, bj, ay, az, bk, bl, bm, bn int32
	var bo, aA, O, bp, bq, P, k, aB, Q, aC, aD, aE, aF, aG, aH, br int32
	var bs, b int32
	_, _ = aQ, aX
	aI = m.G0
	c = aI - 80
	m.G0 = c
	if l2 != 0 {
		goto p
	}
	R = 0
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	v = l1 + 16
	if v == 0 {
		goto d
	}
	if l2 != 0 {
		goto d
	}
	if uint32(u+-2) < 5 {
		e = v
		goto r
	}
d:
	l = 0
	S = Fn4625(m, v, u, l2, l, 19606760, 2, 6, l, l, c+48)
	a = m.M
	if S == l {
		b = l
		goto a
	}
	e = S
r:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if w == 19578504 {
		h = T
		goto e
	}
	U = 19578504
	x = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if x != 0 {
		goto s
	}
	y = w
t:
	if y != U {
		goto u
	}
	B = 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if B != 0 {
		h = C
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, _consts[30]))
	aM = m.G0
	g = aM - 16
	m.G0 = g
	aN = *(*int32)(unsafe.Add(a, _consts[17]))
	if C != 19619644 {
		goto v
	}
	aa = 16896318
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17028683
	*(*int32)(unsafe.Add(a, uint32(g))) = 16855972
	aQ = Fn4454(m, aN, 16823403, g)
	a = m.M
	m.G0 = g + 16
	b = 0
a:
	m.G0 = c + 80
	return b
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	R = aJ
	goto q
e:
	ab = 4
	p = *(*int32)(unsafe.Add(a, uint32(e+ab)))
	aR = *(*int32)(unsafe.Add(a, uint32(p+ab)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if aS&32 != 0 {
		goto x
	}
	aT = m.G0
	i = aT - 16
	m.G0 = i
	aU = *(*int32)(unsafe.Add(a, _consts[17]))
	if p != 19619644 {
		goto y
	}
	ac = 16896318
z:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16795654
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17022782
	*(*int32)(unsafe.Add(a, uint32(i))) = 16855972
	aX = Fn4454(m, aU, 16823403, i)
	a = m.M
	m.G0 = i + 16
	b = 0
	goto a
b:
	B = A
	goto f
s:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if X < 1 {
		A = W
		goto b
	}
	z = x + 16
	Y = X
A:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK == U {
		goto B
	}
	Z = Y + -1
	if Z == 0 {
		A = W
		goto b
	}
	z = z + 4
	Y = Z
	goto A
C:
	A = 0
	goto b
u:
	V = *(*int32)(unsafe.Add(a, uint32(y+128)))
	if V != 0 {
		y = V
		goto t
	}
	goto C
B:
	B = 1
	goto f
v:
	aO = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aa = aP
	goto w
x:
	ad = 1
	ae = R + u
	af = ae + -2
	if af != 0 {
		goto D
	}
	q = 19619644
	d = q
	n = q
	K = ad
	o = q
	f = q
	L = 1
g:
	ar = 4
	a5 = *(*int32)(unsafe.Add(a, uint32(d+ar)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if a6&ar != 0 {
		goto h
	}
	if d != 19619644 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+64)))
	if a7 == 0 {
		goto i
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, a9, 16900623)
	a = m.M
	b = a8
	goto a
y:
	aV = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	ac = aW
	goto z
E:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, bs, 16900351)
	a = m.M
	b = br
	goto a
D:
	D = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if D == 0 {
		r = 19619644
		E = af
		goto F
	}
	ag = ae + -3
	if ag == 0 {
		goto G
	}
	r = D
	E = ag
F:
	F = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if F != 0 {
		goto H
	}
	ak = E
	G = 19619644
I:
	H = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if H != 0 {
		goto J
	}
	ao = 19619644
K:
	aY = *(*int32)(unsafe.Add(a, uint32(e+20)))
	I = ao
	j = r
	s = G
	J = aY
L:
	ap = base.B2i32(j == 19619644)
	if j == 19619644 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&16 != 0 {
		goto j
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, a2, 16877914)
	a = m.M
	b = a1
	goto a
k:
	I = al
	j = am
	s = an
	J = 19619644
	goto L
l:
	al = 19619644
	am = ai
	an = aj
	goto k
G:
	ai = D
	aj = 19619644
	goto l
H:
	ah = E + -1
	if ah != 0 {
		ak = ah
		G = F
		goto I
	}
	ai = r
	aj = F
	goto l
J:
	if 2 <= uint32(ak) {
		ao = H
		goto K
	}
	al = H
	am = r
	an = G
	goto k
j:
	if s == 19619644 {
		d = I
		n = j
		K = ad
		o = 19619644
		f = J
		L = ap
		goto g
	}
	aq = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(s+aq)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&aq == 0 {
		goto E
	}
	d = I
	n = j
	K = 0
	o = s
	f = J
	L = ap
	goto g
h:
	if f == 19619644 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+87))))
	if bd&32 != 0 {
		goto m
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, bf, 16795322)
	a = m.M
	b = be
	goto a
i:
	if d == 19619644 {
		goto h
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, bb, 16900390)
	a = m.M
	b = ba
	goto a
m:
	if d == 19619644 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+64)))
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if as != t {
		av = as
		aw = t
		goto n
	}
	if t < 1 {
		goto o
	}
	N = d + 16
	ax = t
N:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	ay = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	if ay != 19576648 {
		goto O
	}
	az = ax + -1
	if az != 0 {
		N = N + 4
		ax = az
		goto N
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	bn = 0
	bo = m.G0
	aA = 16
	O = bo - aA
	m.G0 = O
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	bq = Fn5582(m, bp, 16940159, 16963679, c)
	a = m.M
	m.G0 = O + aA
	if bq < 0 {
		b = bn
		goto a
	}
	P = 0
	k = Fn1565(m, h, p, P)
	a = m.M
	if k == P {
		b = P
		goto a
	}
	if L != 0 {
		goto c
	}
	aB = k + 16
	Q = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aC + 1
P:
	*(*int32)(unsafe.Add(a, uint32(aB))) = n
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
	if aE != 0 {
		goto c
	}
	Fn2323(m, Q)
	a = m.M
c:
	if K != 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 1
R:
	*(*int32)(unsafe.Add(a, uint32(k+28))) = o
Q:
	if d == 19619644 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
T:
	*(*int32)(unsafe.Add(a, uint32(k+36))) = d
S:
	if f == 19619644 {
		goto U
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
V:
	*(*int32)(unsafe.Add(a, uint32(k+32))) = f
U:
	b = k
	goto a
n:
	bg = *(*int32)(unsafe.Add(a, uint32(h+84)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = Fn4454(m, bh, 16913953, c+16)
	a = m.M
	b = bi
	goto a
M:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(h+64)))
	if au == at {
		goto o
	}
	av = au
	aw = at
	goto n
O:
	bk = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	bm = Fn4454(m, bl, 16834642, c+32)
	a = m.M
	b = bm
	goto a
}
func Fn1934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, az, b, I, aA, h, aB, J, K, y, L, N, s, O, z, t int32
	var P, aC, aD, aE, k, Q, c, aF, R, S, T, U, A, aG, aH, p int32
	var V, u, W, aI, aJ, aK, l, X, d, aL, Y, Z, aa, ab, B, aM int32
	var aN, C, ac, e, aO, ad, ae, D, af, ag, v, ah, E, w, ai, aP int32
	var aQ, aR, i, aj, ak, f, aS, al, am, an, ao, F, aT, aU, q, ap int32
	var x, aq, aV, aW, aX, j, ar, as, g, aY, at, au, av, aw, G, aZ int32
	var a0, H, ax, r, a1, a2, ay, n, a3, a4, a5, a6 int32
	o = l0 + 24
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	b = az
a:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if I == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aA == 19646544 {
		goto r
	}
	h = b + 20
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	J = int32(int64(h) + int64(int32(1)<<(uint(aB)%32)))
	K = -1
	y = b + 4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	N = int32(int64(K<<(uint(L)%32)) ^ int64(K))
	s = L
	O = l2
	z = l2
s:
	t = O & N
	P = s & 255
	if 7 < uint32(P) {
		goto t
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(h+t))))
	k = aC
h:
	if k < 0 {
		goto u
	}
	Q = J + k<<3
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aF != l2 {
		p = s
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
v:
	S = Fn2344(m, c, l1, 2)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	if 0 <= S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -3
d:
	if I != 2 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+n<<2+4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a4
	return n
r:
	ay = Fn1930(m, b, l1, l2)
	a = m.M
	if 0 <= ay {
		n = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -1
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -1
y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	a2 = *(*int32)(unsafe.Add(a, uint32(int32(int64(e)+int64(int32(1)<<(uint(a1)%32)))+r*12+8)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2
	return r
q:
	e = b + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	ad = int32(int64(e) + int64(int32(1)<<(uint(aO)%32)))
	ae = -1
	D = b + 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ag = int32(int64(ae<<(uint(af)%32)) ^ int64(ae))
	v = af
	ah = l2
	E = l2
z:
	w = ah & ag
	ai = v & 255
	if 7 < uint32(ai) {
		goto A
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(e+w))))
	i = aP
k:
	if i < 0 {
		goto B
	}
	aj = ad + i*12
	ak = aj + 4
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	if f == l1 {
		r = i
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aS != l2 {
		q = v
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
C:
	am = Fn2344(m, f, l1, 2)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	if 0 <= am {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -3
t:
	if !(15 < uint32(P)) {
		aD = int32(*(*int16)(unsafe.Add(a, uint32(h+t<<1))))
		k = aD
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+t<<2)))
	k = aE
	goto h
c:
	V = 5
	u = (int32(uint32(z)>>(uint(V)%32)) + t*V + 1) & N
	W = p & 255
	if 7 < uint32(W) {
		goto E
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(h+u))))
	l = aI
m:
	if l < 0 {
		goto F
	}
	X = J + l<<3
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aL != l2 {
		C = p
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
G:
	Z = Fn2344(m, d, l1, 2)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	if 0 <= Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -3
u:
	if k != -1 {
		p = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -1
w:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != A {
		b = A
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aG != c {
		b = A
		goto a
	}
	if S != 0 {
		n = k
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	p = aH
	goto c
E:
	if !(15 < uint32(W)) {
		aJ = int32(*(*int16)(unsafe.Add(a, uint32(h+u<<1))))
		l = aJ
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+u<<2)))
	l = aK
	goto m
f:
	ac = int32(uint32(z) >> 10)
	s = C
	O = ac + u*5 + 1
	z = ac
	goto s
F:
	if l != -1 {
		C = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -1
H:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != B {
		b = B
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if aM != d {
		b = B
		goto a
	}
	if Z != 0 {
		n = l
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	C = aN
	goto f
A:
	if !(15 < uint32(ai)) {
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(e+w<<1))))
		i = aQ
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+w<<2)))
	i = aR
	goto k
b:
	goto y
e:
	ap = 5
	x = (int32(uint32(E)>>(uint(ap)%32)) + w*ap + 1) & ag
	aq = q & 255
	if 7 < uint32(aq) {
		goto I
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(e+x))))
	j = aV
o:
	if j < 0 {
		goto J
	}
	ar = ad + j*12
	as = ar + 4
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	if g == l1 {
		r = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aY != l2 {
		H = q
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
K:
	au = Fn2344(m, g, l1, 2)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto p
	}
	Fn2323(m, g)
	a = m.M
p:
	if 0 <= au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -3
B:
	if i == -1 {
		goto j
	}
	q = v
	goto e
D:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != F {
		b = F
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aT != f {
		b = F
		goto a
	}
	if am != 0 {
		r = i
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	q = aU
	goto e
I:
	if !(15 < uint32(aq)) {
		aW = int32(*(*int16)(unsafe.Add(a, uint32(e+x<<1))))
		j = aW
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+x<<2)))
	j = aX
	goto o
g:
	ax = int32(uint32(E) >> 10)
	v = H
	ah = ax + x*5 + 1
	E = ax
	goto z
J:
	if j == -1 {
		goto j
	}
	H = q
	goto g
L:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != G {
		b = G
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if aZ != g {
		b = G
		goto a
	}
	if au != 0 {
		r = j
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	H = a0
	goto g
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	a6 = *(*int32)(unsafe.Add(a, uint32(int32(int64(b)+int64(int32(1)<<(uint(a5)%32)))+n<<3+24)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a6
	return n
}
func Fn2705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, l, k, ad, bL, ae, t, u, f, v, bM, af, ag, ah, ai, aj int32
	var ak, w, al, bN, am, bO, n, an, j, x, y, z, ao, ap, aq, A int32
	var ar, bP, as, B, C, at, g, o, D, au, av, aw, ax, bQ, bR, ay int32
	var az, bS, bT, aA, E, F, bU, i, bV, aB, p, bW, bX, b, q, aC int32
	var G, H, aD, aE, aF, I, aG, bY, aH, J, K, aI, aJ, L, N, aK int32
	var aL, aM, O, aN, bZ, aO, P, Q, aP, R, S, b0, r, aQ, aR, T int32
	var aS, b1, s, U, d, aT, aU, aV, aW, aX, aY, V, aZ, a0, a1, b2 int32
	var a2, a3, W, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, X, be, b3 int32
	var bf, b4, h, bg, e, Y, bh, bi, b5, bj, b6, b7, bk, bl, bm, bn int32
	var bo, bp, bq, br, b8, bs, b9, bt, Z, bu, bv, bw, bx, by, bz, aa int32
	var bA, ca, bB, cb, bC, bD, bE, bF, ab, bG, bH, ac, bI, bJ, c int32
	_ = b0
	bK = m.G0
	l = bK - 16
	m.G0 = l
	if l0 != l1 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 19634640 {
		t = k
		goto i
	}
	if k == 19635216 {
		t = k
		goto i
	}
	ad = 19634640
	bL = Fn2866(m, k, ad)
	a = m.M
	if bL != 0 {
		goto y
	}
	ae = 19635216
z:
	t = ae
i:
	u = 0
	f = Fn2863(m, t, u)
	a = m.M
	if f == u {
		n = u
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f+96))) = v
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f+20))) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 0
	bM = Fn2697(m, f, l0)
	a = m.M
	if -1 < bM {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		n = v
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		n = v
		goto b
	}
	Fn2323(m, f)
	a = m.M
	an = 0
B:
	c = an
a:
	m.G0 = l + 16
	return c
x:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19634640 {
		g = j
		goto j
	}
	if j == 19635216 {
		g = j
		goto j
	}
	x = 19634640
	y = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if y != 0 {
		goto C
	}
	z = j
D:
	if z != x {
		goto E
	}
	C = 1
k:
	if C != 0 {
		goto F
	}
	at = 19635216
G:
	g = at
j:
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(g+84)))
	au = 1
	av = int32(uint32(D)>>14)&au + base.B2i32(D&24 != o)
	aw = 3
	ax = av << (uint(aw) % 32)
	bQ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bR = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ay = (bQ + bR*au + aw) & -4
	if D&4 == o {
		E = ay
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+444)))
	bS = *(*int32)(unsafe.Add(a, uint32(az+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(az+12)))
	aA = bS + bT
	E = ay + aA<<2 + (aA+3)&-4 + 4
H:
	F = Fn2589(m, E+ax)
	a = m.M
	if F != 0 {
		goto I
	}
	bU = Fn4493(m)
	a = m.M
	b = bU
J:
	if b == 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 19634640 {
		goto d
	}
	if q == 19635216 {
		goto d
	}
	aC = 19634640
	G = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if G != 0 {
		goto K
	}
	H = q
L:
	if H != aC {
		goto M
	}
	K = 1
l:
	if K != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aJ = 19635216
	L = *(*int32)(unsafe.Add(a, uint32(aI+172)))
	if L != 0 {
		goto N
	}
	N = aI
O:
	if N != aJ {
		goto P
	}
	Q = 1
m:
	if Q == 0 {
		goto Q
	}
d:
	aP = 12
	R = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	b0 = base.B2i32(S < R)
	if S < R {
		goto R
	}
	r = l1
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if aQ < 0 {
		goto n
	}
	if S < R {
		goto T
	}
	aR = l0
U:
	T = 0
	aS = aQ
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(r+20)))
	s = b1 + T<<3
	U = T
W:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
		goto X
	}
	if d != 19635428 {
		goto Y
	}
X:
	aT = U + 1
	if aT <= aS {
		s = s + 8
		U = aT
		goto W
	}
n:
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3836)))
	bc = bb + 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	X = b + -8
	*(*int32)(unsafe.Add(a, uint32(bd))) = X
	be = b + -4
	b3 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | b3&3
	bf = ba + 3824
	b4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc))) = X
	c = b
	goto a
y:
	ae = ad
	goto z
b:
	an = n
	goto B
A:
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3836)))
	aj = ai + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	w = f + -8
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	al = f + -4
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | bN&3
	am = ah + 3824
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bO + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	n = f
	goto b
e:
	C = B
	goto k
C:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aq < 1 {
		B = ap
		goto e
	}
	A = y + 16
	ar = aq
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if bP == x {
		goto aa
	}
	as = ar + -1
	if as == 0 {
		B = ap
		goto e
	}
	A = A + 4
	ar = as
	goto Z
ab:
	B = 0
	goto e
E:
	ao = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if ao != 0 {
		z = ao
		goto D
	}
	goto ab
aa:
	C = 1
	goto k
F:
	at = x
	goto G
I:
	if av == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
ac:
	i = F + ax
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if bV&64 == 0 {
		goto ad
	}
	Fn4586(m, i)
	a = m.M
ad:
	aB = E + -8
	if aB == 0 {
		goto ae
	}
	base.MemoryFill(m, i+8, int32(0), aB)
ae:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = g
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if bW != 0 {
		goto af
	}
	if 1073741823 < p {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
ag:
	Fn2386(m, i)
	a = m.M
ah:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if bX&4 == 0 {
		goto ai
	}
	Fn2054(m, i, g)
	a = m.M
ai:
	b = i
	goto J
af:
	if 1073741823 < p {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
aj:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o
	goto ah
Q:
	h = Fn591(m, l1)
	a = m.M
	if h == 0 {
		goto ak
	}
	bg = Fn592(m, h)
	a = m.M
	if bg == 0 {
		goto c
	}
	e = bg
al:
	Y = Fn2347(m, e)
	a = m.M
	if Y == -1 {
		goto f
	}
	bh = Fn2663(m, l0, e, Y, l+12)
	a = m.M
	if bh < 0 {
		goto f
	}
	if bh == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
am:
	b5 = Fn2657(m, b, e, Y)
	a = m.M
	if b5 != 0 {
		goto f
	}
	bj = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(b+bj)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	if b6 < b7 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto p
	}
	Fn2323(m, h)
	a = m.M
p:
	br = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = *(*int32)(unsafe.Add(a, uint32(b8+88)))
	if bs == br {
		bt = br
		goto an
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = b9
an:
	if bt == 0 {
		goto ao
	}
	Z = 0
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		c = Z
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		c = Z
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = Z
	goto a
g:
	K = J
	goto l
K:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aF < 1 {
		J = aE
		goto g
	}
	I = G + 16
	aG = aF
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if bY == aC {
		goto aq
	}
	aH = aG + -1
	if aH == 0 {
		J = aE
		goto g
	}
	I = I + 4
	aG = aH
	goto ap
ar:
	J = 0
	goto g
M:
	aD = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if aD != 0 {
		H = aD
		goto L
	}
	goto ar
aq:
	K = 1
	goto l
h:
	Q = P
	goto m
N:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aM < 1 {
		P = aL
		goto h
	}
	O = L + 16
	aN = aM
as:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if bZ == aJ {
		goto at
	}
	aO = aN + -1
	if aO == 0 {
		P = aL
		goto h
	}
	O = O + 4
	aN = aO
	goto as
au:
	P = 0
	goto h
P:
	aK = *(*int32)(unsafe.Add(a, uint32(N+128)))
	if aK != 0 {
		N = aK
		goto O
	}
	goto au
at:
	Q = 1
	goto m
R:
	r = l0
	goto S
T:
	aR = l1
	goto U
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
av:
	aW = Fn2663(m, aR, d, aU, l+8)
	a = m.M
	if -1 < aW {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		goto q
	}
	Fn2323(m, b)
	a = m.M
q:
	V = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		c = V
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		c = V
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = V
	goto a
aw:
	if aW == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
ax:
	b2 = Fn2657(m, b, d, aU)
	a = m.M
	if b2 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	if a3 != 0 {
		goto s
	}
	Fn2323(m, b)
	a = m.M
s:
	W = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		c = W
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		c = W
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = W
	goto a
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto t
	}
	Fn2323(m, d)
	a = m.M
t:
	a8 = U + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if a8 <= a9 {
		T = a8
		aS = a9
		goto V
	}
	goto n
ak:
	ac = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bI {
		c = ac
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		c = ac
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = ac
	goto a
f:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto u
	}
	Fn2323(m, h)
	a = m.M
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	if bF != 0 {
		goto v
	}
	Fn2323(m, b)
	a = m.M
v:
	ab = 0
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		c = ab
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		c = ab
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = ab
	goto a
o:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto w
	}
	Fn2323(m, e)
	a = m.M
w:
	bo = Fn592(m, h)
	a = m.M
	if bo != 0 {
		e = bo
		goto al
	}
	goto c
ao:
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+3836)))
	by = bx + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aa = b + -8
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa
	bA = b + -4
	ca = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz | ca&3
	bB = bw + 3824
	cb = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bx
	*(*int32)(unsafe.Add(a, uint32(by))) = aa
	c = b
	goto a
}
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, o, aQ, aR, I, e, J, K, aS, w, aT, L, aU, N, O, h int32
	var aV, aW, aX, i, aY, aZ, a0, a1, p, P, a2, Q, x, R, c, S int32
	var y, T, U, V, W, q, X, a3, j, Y, a4, Z, z, aa, ab, A int32
	var ac, ad, a5, ae, af, a6, ag, a7, B, ah, a8, C, a9, ba, D, ai int32
	var aj, f, ak, al, bb, bc, bd, be, am, an, ao, bf, E, ap, aq, F int32
	var ar, as, bg, bh, G, at, au, d, g, bi, av, aw, ax, r, s, ay int32
	var az, aA, H, aB, aC, k, l, aD, aE, aF, aG, t, aH, aI, aJ, u int32
	var aK, aL, aM, v, n, aN, aO, b int32
	_ = be
	aP = m.G0
	o = aP - 16
	m.G0 = o
	if l1 != 0 {
		goto q
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(aR+56)))
	if I == aQ {
		goto g
	}
	e = I
r:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < J {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if J != 1 {
		goto s
	}
	h = K & -2
t:
	aV = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if aV != 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, aW, 16803874)
	a = m.M
	b = -1
a:
	m.G0 = o + 16
	return b
i:
	aG = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD
	if t == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto d
	}
	Fn2323(m, t)
	a = m.M
d:
	aJ = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aE
	if u == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto e
	}
	Fn2323(m, u)
	a = m.M
e:
	aM = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aF
	n = 0
	if v == n {
		b = n
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		b = n
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		b = n
		goto a
	}
	Fn2323(m, v)
	a = m.M
	b = n
	goto a
b:
	Fn2323(m, l)
	a = m.M
	b = k
	goto a
v:
	ay = Fn2981(m, d, g)
	a = m.M
	if ay != 0 {
		aD = d
		aE = g
		aF = ay
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	H = -1
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		b = H
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		b = H
		goto a
	}
	k = H
	l = g
	goto b
c:
	aD = r
	aE = s
	aF = 0
	goto i
f:
	if g != 19619644 {
		goto v
	}
	bi = 0
	av = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < av {
		r = d
		s = bi
		goto c
	}
	aw = 0
	ax = av + -1
	*(*int32)(unsafe.Add(a, _consts[20])) = ax
	if ax != 0 {
		r = d
		s = aw
		goto c
	}
	Fn2323(m, 19619644)
	a = m.M
	r = d
	s = aw
	goto c
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
w:
	if l2 != 0 {
		goto x
	}
	r = l1
	s = 0
	goto c
g:
	aU = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, aU, 16897520)
	a = m.M
	b = -1
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if L != 0 {
		e = L
		goto r
	}
	goto g
s:
	aS = *(*int32)(unsafe.Add(a, uint32(e+28)))
	w = K & -2
	aT = *(*int32)(unsafe.Add(a, uint32(w+120)))
	if uint32(w+aT<<1+128) <= uint32(aS) {
		h = w
		goto t
	}
	goto h
x:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		d = l1
		g = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
	d = l1
	g = l2
	goto f
u:
	aX = *(*int32)(unsafe.Add(a, uint32(e+40)))
	i = aX & -2
	if i == 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4467(m, aY, 16926590)
		a = m.M
		b = -1
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+76)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+16))))
	if a0&64 == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if a1-h+-128 < 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if p == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P < 1073741824 {
		x = p
		R = P
		goto l
	}
	c = p
m:
	S = h + 48
	y = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(h+64)))
	U = y - T
	if y <= U {
		goto n
	}
	V = 2
	W = 19699560
	q = y<<(uint(V)%32) - T<<(uint(V)%32) + 40
	X = U
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(h+72)))
	j = *(*int32)(unsafe.Add(a, uint32(a3+q+-24)))
	if j != W {
		goto A
	}
	ah = 1
B:
	if ah == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+q)))
	C = a8 & -2
	if C == 0 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if a9 == 19576648 {
		goto E
	}
D:
	ba = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, ba, 16868516)
	a = m.M
	D = -1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		b = D
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		k = D
		l = c
		goto b
	}
	b = D
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
	c = x
	goto m
k:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		c = i
		goto m
	}
	x = i
	R = Q
	goto l
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, a2, 16926590)
	a = m.M
	b = -1
	goto a
n:
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bh, 16920457)
	a = m.M
	G = -1
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		b = G
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		k = G
		l = c
		goto b
	}
	b = G
	goto a
C:
	as = X + 1
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if as < bg {
		q = q + 4
		X = as
		goto z
	}
	goto n
A:
	Y = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[31]))
	Z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a4 != Z {
		B = Y
		goto o
	}
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	aa = 2
	ab = 7
	A = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ac = int32(uint32(A)>>(uint(aa)%32)) & ab
	if int32(uint32(z)>>(uint(aa)%32))&ab != ac {
		B = Y
		goto o
	}
	if A&32 == 0 {
		goto F
	}
	if A&64 != 0 {
		goto G
	}
	ad = 28
H:
	ae = j + ad
I:
	if z&32 == 0 {
		goto J
	}
	if z&64 != 0 {
		goto K
	}
	af = 28
L:
	ag = W + af
M:
	a7 = Fn9530(m, ae, ag, ac*Z)
	a = m.M
	B = base.B2i32(a7 == 0)
o:
	ah = B
	goto B
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ae = a5
	goto I
G:
	ad = 20
	goto H
J:
	a6 = *(*int32)(unsafe.Add(a, _consts[33]))
	ag = a6
	goto M
K:
	af = 20
	goto L
E:
	f = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if f == 0 {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
O:
	al = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(al+84)))
	if bb < 0 {
		d = f
		g = c
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	bd = *(*int32)(unsafe.Add(a, _consts[22]))
	be = Fn4454(m, bd, 17008034, o)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto p
	}
	Fn2323(m, f)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(ao <= 1073741823) {
		b = -1
		goto a
	}
	F = -1
	ar = ao + F
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		k = F
		l = c
		goto b
	}
	b = F
	goto a
N:
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bf, 16868486)
	a = m.M
	E = -1
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		b = E
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq == 0 {
		k = E
		l = c
		goto b
	}
	b = E
	goto a
}
func Fn3225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, d, bq, br, F, bs, bt, u, bu, ad, ae, b, G, H, bv, bw int32
	var af, v, bx, by, bz, I, ag, ah, bA, s, p, ai, J, w, K, aj int32
	var ak, L, al, bB, n, j, x, N, k, bC, bD, bE, bF, q, am, bG int32
	var an, ao, ap, l, aq, ar, t, as, e, f, at, bH, au, bI, av, bJ int32
	var aw, bK, ax, bL, ay, bM, az, bN, aA, bO, aB, O, P, aC, aD, aE int32
	var Q, R, aF, bP, aG, aH, aI, aJ, B, y, C, D, aK, aL, g, h int32
	var aM, bQ, aN, bR, aO, bS, aP, bT, aQ, bU, aR, bV, aS, bW, aT, bX int32
	var aU, aV, S, aW, aX, aY, T, aZ, U, bY, a0, a1, a2, V, bZ, W int32
	var a3, a4, o, c, z, X, Y, a5, b0, a6, a7, b1, Z, a8, a9, ba int32
	var b2, b3, i, b4, b5, bb, bc, b6, bd, be, bf, bg, A, bh, bi, b7 int32
	var bj, aa, bk, bl, b8, ab, bm, b9, ca, cb, ac, E, bn, bo, cc, r int32
	_, _ = bv, bz
	bp = m.G0
	d = bp - 16
	m.G0 = d
	if l2 < 2147483645 {
		goto o
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, br, 16905773)
	a = m.M
	r = bq
b:
	m.G0 = d + 16
	return r
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[34]))))
	if 16 < uint32(F) {
		goto p
	}
	if int32(1)<<(uint(F)%32)&66820 != 0 {
		goto q
	}
p:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bt, 16981084)
	a = m.M
	b = bs
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	G = 0
	if b == G {
		r = G
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 1 {
		goto r
	}
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + -1
s:
	bv = 0
	bw = m.G0
	af = 16
	v = bw - af
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v))) = 16937975
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 242
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = Fn4459(m, bx, by, 16855515, v)
	a = m.M
	m.G0 = v + af
	r = G
	goto b
q:
	u = Fn509(m, l0)
	a = m.M
	if u == 0 {
		b = 0
		goto f
	}
	bu = Fn1826(m, u, F)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto g
	}
	Fn2323(m, u)
	a = m.M
g:
	b = bu
	goto f
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[35]))))
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ag&32 == 0 {
		goto t
	}
	if ag&64 != 0 {
		goto u
	}
	ah = 28
v:
	s = b + ah
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	J = base.B2i32(ai == 45)
	w = I | J
	K = p - w
	if l1 == 0 {
		goto x
	}
	n = s
	j = w
	x = p
c:
	if K < l2 {
		goto y
	}
	o = n
	c = x
	z = b
d:
	if l3 != 88 {
		i = z
		goto h
	}
	if c < 1 {
		i = z
		goto h
	}
	if c == 1 {
		a8 = 0
		goto z
	}
	X = 0
A:
	Y = o + X
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 23 < uint32((a5+-97)&255) {
		goto B
	}
	b0 = a5 + -32
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(b0)
B:
	a6 = Y + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if 23 < uint32((a7+-97)&255) {
		goto C
	}
	b1 = a7 + -32
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(b1)
C:
	Z = X + 2
	if c&2147483646 != Z {
		X = Z
		goto A
	}
	if c&1 == 0 {
		goto i
	}
	a8 = Z
z:
	a9 = o + a8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if 23 < uint32((ba+-97)&255) {
		goto i
	}
	b2 = ba + -32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(b2)
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = b3
h:
	b4 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+87))))
	if b5&16 == 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if bb&32 == 0 {
		goto E
	}
	if bb&64 != 0 {
		goto F
	}
	bc = 28
G:
	bd = i + bc
H:
	if o == bd {
		goto I
	}
D:
	if c != 1 {
		goto J
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	bf = be & 255
	if be < 0 {
		goto K
	}
	bg = bf*24 + 19724404
L:
	aa = bg
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto a
	}
	Fn2323(m, i)
	a = m.M
a:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = cc
	goto b
t:
	bA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	s = bA
	goto w
u:
	ah = 20
	goto v
x:
	switch l3 + -111 {
	case 0, 9:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8:
		n = s
		j = w
		x = p
		goto c
	default:
	}
	if l3 != 88 {
		n = s
		j = w
		x = p
		goto c
	}
M:
	aj = -2
	ak = p + aj
	L = s + 2
	al = w + aj
	if ai != 45 {
		n = L
		j = al
		x = ak
		goto c
	}
	bB = 45
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bB)
	n = L
	j = al
	x = ak
	goto c
y:
	N = 0
	k = j + l2
	if -1 < k {
		goto N
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bD, 16883995)
	a = m.M
	l = bC
e:
	if l != 0 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		r = N
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		r = N
		goto b
	}
	Fn2323(m, b)
	a = m.M
	r = N
	goto b
O:
	t = l + 16
	if 1 <= j {
		goto P
	}
	B = n
	y = t
k:
	C = l2 - K
	if C < 1 {
		D = y
		goto Q
	}
	if C == 0 {
		goto R
	}
	base.MemoryFill(m, y, int32(48), C)
R:
	D = y + C
Q:
	if K < 1 {
		V = D
		goto l
	}
	aK = p - (J + I)
	aL = aK & 7
	if 4294967288 < uint32(J-p+I) {
		aX = B
		aY = D
		goto S
	}
	g = B
	h = D
	aM = aK & -8
T:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bQ)
	aN = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+aN))))
	*(*uint8)(unsafe.Add(a, uint32(h+aN))) = uint8(bR)
	aO = 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g+aO))))
	*(*uint8)(unsafe.Add(a, uint32(h+aO))) = uint8(bS)
	aP = 3
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+aP))))
	*(*uint8)(unsafe.Add(a, uint32(h+aP))) = uint8(bT)
	aQ = 4
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(h+aQ))) = uint8(bU)
	aR = 5
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g+aR))))
	*(*uint8)(unsafe.Add(a, uint32(h+aR))) = uint8(bV)
	aS = 6
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g+aS))))
	*(*uint8)(unsafe.Add(a, uint32(h+aS))) = uint8(bW)
	aT = 7
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g+aT))))
	*(*uint8)(unsafe.Add(a, uint32(h+aT))) = uint8(bX)
	aU = 8
	aV = g + aU
	S = h + aU
	aW = aM + -8
	if aW != 0 {
		g = aV
		h = S
		aM = aW
		goto T
	}
	if aL == 0 {
		V = S
		goto l
	}
	aX = aV
	aY = S
S:
	T = aX
	aZ = aL
	U = aY
U:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bY)
	a0 = 1
	a1 = U + a0
	a2 = aZ + -1
	if a2 != 0 {
		T = T + a0
		aZ = a2
		U = a1
		goto U
	}
	V = a1
l:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bZ)
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		o = t
		c = k
		z = l
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a4
	if a4 != 0 {
		o = t
		c = k
		z = l
		goto d
	}
	Fn2323(m, W)
	a = m.M
	o = t
	c = k
	z = l
	goto d
N:
	if k == 0 {
		l = 19690960
		goto e
	}
	if !(uint32(k) < 2147483631) {
		bE = 0
		bF = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bF, 16905618)
		a = m.M
		l = bE
		goto e
	}
	q = Fn2589(m, k+17)
	a = m.M
	if q == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19575216
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = am + 1
W:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = k
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(q+k+16))) = uint8(bG)
	ao = q
X:
	ap = ao
Y:
	l = ap
	goto e
V:
	an = Fn4493(m)
	a = m.M
	if an != 0 {
		ao = an
		goto X
	}
	ap = 0
	goto Y
P:
	as = j & 7
	if 8 <= uint32(j) {
		goto Z
	}
	aD = n
	aE = t
aa:
	Q = aD
	R = aE
	aF = as
ab:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bP)
	aG = 1
	aH = R + aG
	aI = Q + aG
	aJ = aF + -1
	if aJ != 0 {
		Q = aI
		R = aH
		aF = aJ
		goto ab
	}
	B = aI
	y = aH
	goto k
Z:
	e = n
	f = t
	at = j & 2147483640
ac:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bH)
	au = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e+au))))
	*(*uint8)(unsafe.Add(a, uint32(f+au))) = uint8(bI)
	av = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+av))))
	*(*uint8)(unsafe.Add(a, uint32(f+av))) = uint8(bJ)
	aw = 3
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+aw))))
	*(*uint8)(unsafe.Add(a, uint32(f+aw))) = uint8(bK)
	ax = 4
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e+ax))))
	*(*uint8)(unsafe.Add(a, uint32(f+ax))) = uint8(bL)
	ay = 5
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	*(*uint8)(unsafe.Add(a, uint32(f+ay))) = uint8(bM)
	az = 6
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e+az))))
	*(*uint8)(unsafe.Add(a, uint32(f+az))) = uint8(bN)
	aA = 7
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e+aA))))
	*(*uint8)(unsafe.Add(a, uint32(f+aA))) = uint8(bO)
	aB = 8
	O = e + aB
	P = f + aB
	aC = at + -8
	if aC != 0 {
		e = O
		f = P
		at = aC
		goto ac
	}
	if as == 0 {
		B = O
		y = P
		goto k
	}
	aD = O
	aE = P
	goto aa
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if c == b8 {
		goto a
	}
	ab = d + 12
	if ab != 0 {
		goto ad
	}
	Fn4503(m, 16937790, 1814)
	a = m.M
	ac = -1
m:
	if -1 < ac {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto a
	}
	Fn2323(m, E)
	a = m.M
	goto a
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bd = b6
	goto H
F:
	bc = 20
	goto G
J:
	A = Fn3297(m, c, 127)
	a = m.M
	if A != 0 {
		goto ae
	}
	aa = 0
	goto j
K:
	bg = bf<<5 + 19723380
	goto L
ae:
	bh = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bh&32 == 0 {
		goto af
	}
	if bh&64 != 0 {
		goto ag
	}
	bi = 28
ah:
	bj = A + bi
ai:
	if c == 0 {
		goto aj
	}
	base.MemoryCopy(m, bj, o, c)
aj:
	aa = A
	goto j
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(A+28)))
	bj = b7
	goto ai
ag:
	bi = 20
	goto ah
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bm == 0 {
		goto n
	}
	if c < 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+84)))
	if ca&268435456 != 0 {
		goto ak
	}
n:
	Fn4503(m, 16937790, 1820)
	a = m.M
	ac = -1
	goto m
ak:
	cb = Fn3304(m, ab, c)
	a = m.M
	ac = cb
	goto m
}
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var d, b, y, h, z, A, B, C, al, bo, o, am, D, an, E, ao int32
	var ap, F, aq, G, ar, bp, bq, br, H, i, bs, I, as, at, bt, J int32
	var bu, bv, c, K, bw, au, bx, by, av, aw, bz, ax, ay, az, j, bA int32
	var bB, aA, aB, bC, bD, L, aC, aD, bE, bF, aE, bG, aF, aG, e, bH int32
	var bI, aH, aI, bJ, bK, aJ, bL, bM, aK, bN, bO, N, aL, aM, p, bP int32
	var bQ, aN, f, bR, aO, k, O, P, Q, R, aP, bS, q, aQ, S, aR int32
	var T, aS, aT, U, aU, V, aV, bT, bU, aW, aX, bV, bW, bX, bY, aY int32
	var bZ, b0, W, r, aZ, X, Y, b1, g, b2, b3, b4, Z, s, b5, l int32
	var a0, aa, t, b6, ab, a1, a2, b7, b8, a3, b9, ca, cb, a4, u, a5 int32
	var ac, a6, a7, cc, cd, ce, cf, a8, cg, ch, a9, ci, ba, ad, bb, bc int32
	var cj, ck, bd, cl, cm, be, v, ae, bf, n, af, ag, bg, cn, w, bh int32
	var ah, bi, ai, bj, bk, aj, bl, ak, bm, bn, co, cp, x, cq int32
	_, _, _ = bv, b9, ck
	d = l6
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = l0 + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if C&32 == 0 {
		goto k
	}
	if C&64 != 0 {
		goto l
	}
	al = 28
m:
	o = z + al
n:
	switch int32(uint32(C)>>2)&7 + -1 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, o+B, d, h)
r:
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bp + bq
j:
	br = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if br != 1 {
		goto s
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(l1+16))))
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	switch y + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b+i<<2))) = H
	I = i
f:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = I + 1
s:
	as = l1 + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = l0 + 20
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	bv = Fn3298(m, bt, bu, l4, l5, at, 0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	if l8 == 0 {
		f = c
		goto a
	}
	if c < 1 {
		f = c
		goto a
	}
	switch y + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aE = c & 3
	bG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aF = bG << 2
	if uint32(c) < 4 {
		aL = 0
		goto y
	}
	aG = 0
	e = b + aF
z:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[36]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	aH = 4
	aI = e + aH
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[36]))))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK
	aJ = e + 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[36]))))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bM
	aK = e + 12
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[36]))))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO
	N = aG + aH
	if c&2147483644 != N {
		aG = N
		e = e + 16
		goto z
	}
	if aE == 0 {
		f = c
		goto a
	}
	aL = N
y:
	aM = aE
	p = b + (aL<<2 + aF)
A:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[36]))))
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	aN = aM + -1
	if aN != 0 {
		aM = aN
		p = p + 4
		goto A
	}
	f = c
a:
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bR + f
v:
	aO = l1 + 8
	k = *(*int32)(unsafe.Add(a, uint32(aO)))
	if k == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = l0 + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if R&32 == 0 {
		goto C
	}
	if R&64 != 0 {
		goto D
	}
	aP = 28
E:
	q = O + aP
F:
	switch int32(uint32(R)>>2)&7 + -1 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	if k == 0 {
		goto d
	}
	base.MemoryFill(m, q+Q, d, k)
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bT + bU
B:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if aW == 0 {
		W = l3
		goto K
	}
	aX = -1
	bV = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bW = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	bX = *(*int32)(unsafe.Add(a, uint32(l7+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	aY = 0
	bZ = Fn3243(m, l0, bV, l2, l3, aW, bW, bX, bY, aY, aY)
	a = m.M
	if bZ == aX {
		x = aX
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	W = b0 + l3
K:
	r = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if l8 == 0 {
		aa = r
		goto g
	}
	if r < 1 {
		aa = r
		goto g
	}
	aZ = y + -1
	X = 0
	Y = r
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = X + b1
	switch aZ {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+g<<2))))
	Z = b4
h:
	s = int32(*(*int8)(unsafe.Add(a, uint32(Z&255)+uint32(_consts[36]))))
	if s < 0 {
		goto O
	}
	switch aZ {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b+g<<2))) = s
	l = Y
i:
	a0 = X + 1
	if a0 < l {
		X = a0
		Y = l
		goto L
	}
	aa = l
g:
	t = l0 + 20
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = b6 + aa
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	a1 = l1 + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		u = W
		a5 = ab
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	a3 = 0
	b9 = Fn3298(m, b7, ab, b8, a3, a2, a3)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	cb = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = ca + cb
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	u = W + 1
	a5 = a4
R:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if ac == 0 {
		ba = u
		ad = a5
		goto S
	}
	a6 = -1
	a7 = l1 + 40
	cc = *(*int32)(unsafe.Add(a, uint32(a7)))
	cd = *(*int32)(unsafe.Add(a, uint32(l7+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(l7+8)))
	cf = Fn3243(m, l0, cc, l2, u, ac, ac, cd, ce, 0, 1)
	a = m.M
	if cf == a6 {
		x = a6
		goto e
	}
	a8 = l0 + 20
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = cg + ch
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ci = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ba = ci + u
	ad = a9
S:
	bb = l1 + 32
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 0 {
		v = ad
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = Fn3298(m, cj, ad, l2, ba, bc, 0)
	a = m.M
	bd = l0 + 20
	cl = *(*int32)(unsafe.Add(a, uint32(bd)))
	cm = *(*int32)(unsafe.Add(a, uint32(bb)))
	be = cl + cm
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	v = be
T:
	ae = 0
	bf = l1 + 12
	n = *(*int32)(unsafe.Add(a, uint32(bf)))
	if n == ae {
		x = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+16)))
	if ag&32 == 0 {
		goto U
	}
	if ag&64 != 0 {
		goto V
	}
	bg = 28
W:
	w = af + bg
X:
	switch int32(uint32(ag)>>2)&7 + -1 {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	}
	if n == 0 {
		goto b
	}
	base.MemoryFill(m, w+v, d, n)
ab:
	bn = l0 + 20
	co = *(*int32)(unsafe.Add(a, uint32(bn)))
	cp = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = co + cp
	x = ae
e:
	return x
k:
	bo = *(*int32)(unsafe.Add(a, uint32(z+28)))
	o = bo
	goto n
l:
	al = 20
	goto m
p:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto r
q:
	ap = 2
	F = o + B<<(uint(ap)%32)
	aq = F + h<<(uint(ap)%32)
	if uint32(aq) <= uint32(F) {
		goto c
	}
	G = F
ac:
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	ar = G + 4
	if uint32(ar) < uint32(aq) {
		G = ar
		goto ac
	}
	goto c
o:
	am = 1
	D = o + B<<(uint(am)%32)
	an = D + h<<(uint(am)%32)
	if uint32(an) <= uint32(D) {
		goto c
	}
	E = D
ad:
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(d)
	ao = E + 2
	if uint32(ao) < uint32(an) {
		E = ao
		goto ad
	}
	goto c
u:
	*(*uint16)(unsafe.Add(a, uint32(b+i<<1))) = uint16(H)
	I = i
	goto f
t:
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(H)
	bs = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = bs
	goto f
x:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ax = 1
	ay = b + bz<<(uint(ax)%32)
	if c == ax {
		aC = 0
		goto ae
	}
	az = 0
	j = ay
af:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bB)
	aA = 2
	aB = j + aA
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(bD)
	L = az + aA
	if c&2147483646 != L {
		az = L
		j = j + 4
		goto af
	}
	if c&1 == 0 {
		f = c
		goto a
	}
	aC = L
ae:
	aD = ay + aC<<1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(bF)
	f = c
	goto a
w:
	K = 0
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	au = b + (K + bw)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(by)
	av = K + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if av < aw {
		K = av
		goto ag
	}
	f = aw
	goto a
C:
	bS = *(*int32)(unsafe.Add(a, uint32(O+28)))
	q = bS
	goto F
D:
	aP = 20
	goto E
H:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto J
I:
	aT = 2
	U = q + Q<<(uint(aT)%32)
	aU = U + k<<(uint(aT)%32)
	if uint32(aU) <= uint32(U) {
		goto d
	}
	V = U
ah:
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	aV = V + 4
	if uint32(aV) < uint32(aU) {
		V = aV
		goto ah
	}
	goto d
G:
	aQ = 1
	S = q + Q<<(uint(aQ)%32)
	aR = S + k<<(uint(aQ)%32)
	if uint32(aR) <= uint32(S) {
		goto d
	}
	T = S
ai:
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(d)
	aS = T + 2
	if uint32(aS) < uint32(aR) {
		T = aS
		goto ai
	}
	goto d
O:
	cq = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cq, 16793090)
	a = m.M
	return -1
N:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+g<<1))))
	Z = b3
	goto h
M:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	Z = b2
	goto h
Q:
	*(*uint16)(unsafe.Add(a, uint32(b+g<<1))) = uint16(s)
	l = Y
	goto i
P:
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(s)
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	l = b5
	goto i
U:
	cn = *(*int32)(unsafe.Add(a, uint32(af+28)))
	w = cn
	goto X
V:
	bg = 20
	goto W
Z:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ab
aa:
	bk = 2
	aj = w + v<<(uint(bk)%32)
	bl = aj + n<<(uint(bk)%32)
	if uint32(bl) <= uint32(aj) {
		goto b
	}
	ak = aj
aj:
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	bm = ak + 4
	if uint32(bm) < uint32(bl) {
		ak = bm
		goto aj
	}
	goto b
Y:
	bh = 1
	ah = w + v<<(uint(bh)%32)
	bi = ah + n<<(uint(bh)%32)
	if uint32(bi) <= uint32(ah) {
		goto b
	}
	ai = ah
ak:
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(d)
	bj = ai + 2
	if uint32(bj) < uint32(bi) {
		ai = bj
		goto ak
	}
	goto b
	goto b
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bP, c, ai, aj, bQ, R, ak, al, bR, bS, q, bT, am, an, ao, ap int32
	var C, S, T, bU, aq, ar, U, j, v, D, V, bV, as, bW, at, bX int32
	var au, bY, av, f, W, n, aw, bZ, b0, b1, l, b2, ax, ay, b3, b4 int32
	var h, az, aA, b5, aB, w, aC, X, Y, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, r, o, aR, s, aS, Z, aT, E, aU int32
	var aV, aW, aa, F, aX, aY, aZ, x, p, a0, a1, ab, a2, a3, a4, a5 int32
	var a6, a7, a8, ac, a9, ba, t, bb, G, H, I, y, bc, bd, be, bf int32
	var bg, J, bh, bi, e, k, z, bj, ad, bk, bl, bm, ae, A, K, L int32
	var N, u, b6, b7, b8, d, b9, bn, bo, ca, cb, af, cc, cd, ce, cf int32
	var b, B, bp, bq, br, bs, bt, bu, bv, bw, bx, cg, by, ch, bz, bA int32
	var bB, ci, bC, bD, cj, bE, O, bF, bG, ag, g, ah, bH, bI, ck, bJ int32
	var cl, cm, bK, bL, bM, bN, cn, P, i, bO int32
	var Q int64
	_ = bS
	bP = m.G0
	c = bP - 48
	m.G0 = c
	switch l1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	if uint32(l1) < 2147483620 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	bS = Fn1228(m, bR)
	a = m.M
	i = 0
a:
	m.G0 = c + 48
	return i
s:
	w = 1
	aC = l0 + n
	X = 127
	if l2 != w {
		e = l1
		k = X
		z = w
		goto c
	}
	if l4 != 0 {
		e = l1
		k = X
		z = w
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32(Y&255) < 194 {
		e = l1
		k = X
		z = w
		goto c
	}
	aD = 0
	if W == aD {
		x = aD
		p = l0
		goto m
	}
	if l0&3 != 0 {
		goto t
	}
	r = 0
	o = l0
d:
	if uint32(f) < uint32(o+4) {
		x = r
		p = o
		goto m
	}
	aR = r
	s = o
u:
	aS = 1020
	if aS < f-s {
		goto v
	}
	Z = f
w:
	if uint32(Z) < uint32(s+4) {
		aa = 0
		F = s
		goto x
	}
	aT = 0
	E = s
y:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	aV = (int32(uint32(aU^-1)>>7)|int32(uint32(aU)>>6))&16843009 + aT
	aW = E + 4
	if uint32(E+8) <= uint32(Z) {
		aT = aV
		E = aW
		goto y
	}
	aa = aV
	F = aW
x:
	aX = 16711935
	aY = int32(uint32(aa)>>8)&aX + aa&aX
	aZ = (int32(uint32(aY)>>16)+aY)&1023 + aR
	if uint32(F+4) <= uint32(f) {
		aR = aZ
		s = F
		goto u
	}
	x = aZ
	p = F
m:
	if uint32(f) <= uint32(p) {
		J = x
		goto n
	}
	a0 = (f - p) & 3
	if a0 != 0 {
		goto z
	}
	ac = x
	a9 = p
A:
	if 4294967292 < uint32(p-f) {
		J = ac
		goto n
	}
	ba = ac
	t = a9
B:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	G = -1
	H = 7
	I = 6
	y = 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t+y))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bf = (int32(uint32(bb^G)>>(uint(H)%32))|int32(uint32(bb)>>(uint(I)%32)))&y + ((int32(uint32(bc^G)>>(uint(H)%32))|int32(uint32(bc)>>(uint(I)%32)))&y + ((int32(uint32(bd^G)>>(uint(H)%32))|int32(uint32(bd)>>(uint(I)%32)))&y + ((int32(uint32(be^G)>>(uint(H)%32))|int32(uint32(be)>>(uint(I)%32)))&y + ba)))
	bg = t + 4
	if bg != f {
		ba = bf
		t = bg
		goto B
	}
	J = bf
n:
	bh = 255
	if uint32(Y&bh) < 196 {
		e = J
		k = bh
		z = w
		goto c
	}
	if uint32(Y&255) < 240 {
		goto C
	}
	bi = 1114111
D:
	e = J
	k = bi
	z = 0
c:
	if e != 0 {
		goto E
	}
	b = 19697544
b:
	if b != 0 {
		goto F
	}
	i = 0
	goto a
g:
	if l1 != 0 {
		goto G
	}
	h = 19697544
e:
	if h != 0 {
		goto H
	}
	i = 0
	goto a
h:
	if n != l1 {
		goto s
	}
	goto g
f:
	V = 0
	switch v - j {
	case 0:
		goto g
	case 1:
		au = V
		goto I
	case 2:
		at = V
		goto J
	case 3:
		as = V
		goto K
	default:
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	as = bV << 24
K:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	at = bW<<16 | as
J:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	au = bX<<8 | at
I:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	av = (au | bY) & -2139062144
	if av == 0 {
		goto g
	}
	f = v
	W = D
	n = j - l0 + int32(uint32(base.I32_ctz(av)+-7)>>3)
	goto h
q:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if -1 < aj {
		goto L
	}
	j = l0
	v = l0 + l1
	D = 0
	goto f
p:
	ai = 19697544
	if l4 == 0 {
		i = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	i = ai
	goto a
L:
	if l4 == 0 {
		R = aj
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = bQ
M:
	ak = R & 255
	if base.I32_extend8_s(R) < 0 {
		goto N
	}
	al = ak*24 + 19724404
O:
	i = al
	goto a
N:
	al = ak<<5 + 19723380
	goto O
r:
	q = l0 + l1
	if !(4 <= uint32(l1)) {
		j = l0
		v = q
		D = 0
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = bT & -2139062144
	if am != 0 {
		f = q
		W = 1
		n = int32(uint32(base.I32_ctz(am)+-7) >> 3)
		goto h
	}
	an = 1
	ao = -4
	ap = q + ao
	C = (l0 + 4) & ao
	if uint32(ap) < uint32(C) {
		j = C
		v = q
		D = an
		goto f
	}
	S = C
	T = C - l0
P:
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	aq = bU & -2139062144
	if aq == 0 {
		goto Q
	}
	f = q
	W = 1
	n = int32(uint32(base.I32_ctz(aq)+-7)>>3) + T
	goto h
R:
	j = U
	v = q
	D = an
	goto f
Q:
	ar = 4
	U = S + ar
	if uint32(U) <= uint32(ap) {
		S = U
		T = T + ar
		goto P
	}
	goto R
H:
	az = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if az&32 == 0 {
		goto S
	}
	if az&64 != 0 {
		goto T
	}
	aA = 28
U:
	aB = h + aA
V:
	if l1 == 0 {
		goto W
	}
	base.MemoryCopy(m, aB, l0, l1)
W:
	if l4 == 0 {
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	i = h
	goto a
G:
	aw = 1
	if !(-1 < l1) {
		bZ = 0
		b0 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, b0, 16782917)
		a = m.M
		h = bZ
		goto e
	}
	if !(uint32(l1) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(aw))%32)))) {
		b1 = Fn4493(m)
		a = m.M
		h = b1
		goto e
	}
	l = Fn2589(m, 20+aw*(l1+1))
	a = m.M
	if l == 0 {
		b2 = Fn4493(m)
		a = m.M
		h = b2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19646544
	ax = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = ax + 1
X:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = l1
	ay = l + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3&-256 | 4 | 64 | 32
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+20+l1))) = uint8(b4)
	h = l
	goto e
S:
	b5 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aB = b5
	goto V
T:
	aA = 20
	goto U
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aF = 1
	aG = (int32(uint32(aE^-1)>>7) | int32(uint32(aE)>>6)) & aF
	aH = l0 + aF
	if aH&3 == 0 {
		r = aG
		o = aH
		goto d
	}
	aI = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aI))))
	aK = (int32(uint32(aJ^-1)>>7)|int32(uint32(aJ)>>6))&aI + aG
	aL = l0 + 2
	if aL&3 == 0 {
		r = aK
		o = aL
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	aN = (int32(uint32(aM^-1)>>7)|int32(uint32(aM)>>6))&1 + aK
	aO = 3
	aP = l0 + aO
	if aP&aO == 0 {
		r = aN
		o = aP
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	r = (int32(uint32(aQ^-1)>>7)|int32(uint32(aQ)>>6))&1 + aN
	o = l0 + 4
	goto d
v:
	Z = s + aS
	goto w
z:
	a1 = x
	ab = p
	a2 = a0
Y:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a4 = -1
	a5 = 1
	a6 = (int32(uint32(a3^a4)>>7)|int32(uint32(a3)>>6))&a5 + a1
	a7 = ab + a5
	a8 = a2 + a4
	if a8 != 0 {
		a1 = a6
		ab = a7
		a2 = a8
		goto Y
	}
	ac = a6
	a9 = a7
	goto A
C:
	bi = 65535
	goto D
F:
	B = c + 12
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(B)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = Q
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	bp = b + 16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq&64 != 0 {
		bv = 127
		goto Z
	}
	br = 2
	bs = int32(uint32(bq)>>(uint(br)%32)) & 7
	if bs == br {
		goto aa
	}
	bt = 1114111
ab:
	if bs == 1 {
		goto ac
	}
	bu = bt
ad:
	bv = bu
Z:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bw&32 == 0 {
		goto ae
	}
	if bw&64 != 0 {
		goto af
	}
	bx = 28
ag:
	by = b + bx
ah:
	bO = 16
	*(*int32)(unsafe.Add(a, uint32(c+bO))) = by
	ch = *(*int32)(unsafe.Add(a, uint32(b+bO)))
	bz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = bz
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bz
	*(*int32)(unsafe.Add(a, uint32(c+20))) = int32(uint32(ch)>>2) & 7
	if z == 0 {
		bD = l0
		goto ai
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bA&32 == 0 {
		goto aj
	}
	if bA&64 != 0 {
		goto ak
	}
	bB = 28
al:
	bC = b + bB
am:
	if n == 0 {
		goto an
	}
	base.MemoryCopy(m, bC, l0, n)
an:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	bD = aC
ai:
	cj = Fn3375(m, c+12, l0, bD, f, l2, l3, l4)
	a = m.M
	if -1 < cj {
		goto ao
	}
	bE = c + 12
	O = *(*int32)(unsafe.Add(a, uint32(bE)))
	if O == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto i
	}
	Fn2323(m, O)
	a = m.M
i:
	i = 0
	goto a
E:
	if 128 <= uint32(k) {
		goto ap
	}
	bj = 1
	A = 20
	K = bj
	L = 0
	N = 64
	u = bj
j:
	if -1 < e {
		goto aq
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, b7, 16782917)
	a = m.M
	b = b6
	goto b
ar:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cf, 16782867)
	a = m.M
	b = ce
	goto b
ap:
	ad = 28
	if !(256 <= uint32(k)) {
		bk = 1
		bl = 0
		A = ad
		K = bk
		L = bl
		N = bl
		u = bk
		goto j
	}
	if !(65536 <= uint32(k)) {
		bm = 0
		A = ad
		K = bm
		L = 1
		N = bm
		u = 2
		goto j
	}
	if 1114112 <= uint32(k) {
		goto ar
	}
	ae = 0
	A = ad
	K = ae
	L = ae
	N = ae
	u = 4
	goto j
aq:
	if !(uint32(e) < uint32(int32(uint32(A^2147483647)>>(uint(base.I32_ctz(u))%32)))) {
		b8 = Fn4493(m)
		a = m.M
		b = b8
		goto b
	}
	d = Fn2589(m, A+u*(e+1))
	a = m.M
	if d == 0 {
		b9 = Fn4493(m)
		a = m.M
		b = b9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19646544
	bn = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < bn {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = bn + 1
as:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = e
	bo = d + 16
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ca&-256 | u<<2 | N | 32
	if !(127 < uint32(k)) {
		cb = 0
		*(*uint8)(unsafe.Add(a, uint32(d+20+e))) = uint8(cb)
		b = d
		goto b
	}
	af = d + 28
	if K != 0 {
		cc = 0
		*(*uint8)(unsafe.Add(a, uint32(af+e))) = uint8(cc)
		*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
		b = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	if L != 0 {
		cd = 0
		*(*uint16)(unsafe.Add(a, uint32(af+e<<1))) = uint16(cd)
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af+e<<2))) = 0
	b = d
	goto b
aa:
	bt = 65535
	goto ab
ac:
	bu = 255
	goto ad
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(b+28)))
	by = cg
	goto ah
af:
	bx = 20
	goto ag
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bC = ci
	goto am
ak:
	bB = 20
	goto al
ao:
	ag = c + 12
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if ah != 0 {
		goto at
	}
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto k
	}
	Fn2323(m, g)
	a = m.M
k:
	ck = Fn3290(m)
	a = m.M
	P = ck
l:
	i = P
	goto a
at:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = bJ
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c+45))))
	if cl != bJ {
		P = g
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if cm != ah {
		goto au
	}
	bN = g
av:
	cn = Fn3295(m, bN)
	a = m.M
	P = cn
	goto l
au:
	bK = Fn3296(m, g, ah)
	a = m.M
	if bK != 0 {
		bN = bK
		goto av
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto o
	}
	Fn2323(m, g)
	a = m.M
o:
	P = 0
	goto l
}
func Fn3414(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, d, aP, aQ, j, aR, aS, aT, n, Y, Z, D, q, aa, aU, e int32
	var aV, aW, aX, E, r, ab, ac, F, G, o, p, H, ad, aY, aZ, a0 int32
	var k, ae, a1, I, af, a2, s, t, ag, u, v, a3, w, x, a4, a5 int32
	var ah, h, ai, aj, ak, al, am, J, an, a6, ao, a7, c, ap, K, y int32
	var L, a8, a9, ba, N, g, O, aq, ar, i, as, at, P, au, av, Q int32
	var bb, bc, bd, aw, ax, be, R, ay, az, aA, aB, aC, S, aD, aE, z int32
	var T, f, bf, bg, aF, aG, U, aH, A, V, W, l, bh, bi, X, bj int32
	var B, bk, aI, aJ, aK, aL, aM, aN, b int32
	var C, bl, bm, bn, bo int64
	aO = m.G0
	d = aO - 544
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if aQ&16 == 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j != 0 {
		goto n
	}
m:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	n = Fn3310(m, 16861263)
	a = m.M
	if n == aR {
		goto b
	}
	Fn4458(m, aT, aS, n)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto b
	}
	Fn2323(m, n)
	a = m.M
b:
	b = 0
a:
	m.G0 = d + 544
	return b
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	q = int32(uint32(D)>>2) & 7
	if D&32 == 0 {
		goto o
	}
	if D&64 != 0 {
		goto p
	}
	aa = 28
q:
	e = l0 + aa
r:
	C = -1
	*(*int64)(unsafe.Add(a, uint32(d)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+512)) = C
	base.MemoryFill(m, d, int32(255), int32(512))
	switch q + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aX
d:
	if j < 256 {
		goto u
	}
	r = 256
v:
	ab = 0
	if j < 2 {
		u = ab
		v = ab
		goto w
	}
	ac = 0
	F = e + 4
	G = e + 1
	o = ac
	p = ac
	H = e + 2
	ad = r + -1
x:
	switch q + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	k = a0
e:
	if uint32(k+-65536) < 4294901761 {
		goto c
	}
	if k == 65534 {
		s = o
		t = p
		goto f
	}
	ae = d + 512 + int32(uint32(k)>>11)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a1 != 255 {
		I = p
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(p)
	I = p + 1
A:
	af = d + int32(uint32(k)>>7)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a2 != 255 {
		s = o
		t = I
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(o)
	s = o + 1
	t = I
f:
	ag = ad + -1
	if ag != 0 {
		F = F + 4
		G = G + 1
		o = s
		p = t
		H = H + 2
		ad = ag
		goto x
	}
	u = s
	v = t
w:
	if 254 < v {
		goto c
	}
	if 254 < u {
		goto c
	}
	if E == 0 {
		goto B
	}
c:
	a3 = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	if x == a3 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39]))) = a5 + -1
	Fn2386(m, x)
	a = m.M
	h = x
D:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	J = h + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = J
	an = h + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | a6&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ai
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ai
	ao = aj + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = J
	c = h
E:
	if c != 0 {
		goto F
	}
	b = 0
	goto a
o:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e = aU
	goto r
p:
	aa = 20
	goto q
t:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	E = aW
	goto d
s:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = aV
	goto d
u:
	r = j
	goto v
B:
	z = v << 4
	T = u << 7
	f = Fn2589(m, z+T+51)
	a = m.M
	if f != 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = Fn1228(m, bf)
	a = m.M
	b = bg
	goto a
z:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	k = aZ
	goto e
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	k = aY
	goto e
F:
	if 1 <= j {
		goto H
	}
	b = c
	goto a
C:
	ah = Fn4588(m, 19611248)
	a = m.M
	if ah != 0 {
		h = ah
		goto D
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto E
H:
	ap = 0
	K = e
	y = ap
	L = ap
I:
	switch q + -1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+L)))
	N = ba
g:
	g = Fn1784(m, N)
	a = m.M
	if g != 0 {
		goto L
	}
	O = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		b = O
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		b = O
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = O
	goto a
M:
	S = 0
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		b = S
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		b = S
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = S
	goto a
N:
	b = c
	goto a
K:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	N = a9
	goto g
J:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	N = a8
	goto g
L:
	i = Fn1784(m, y)
	a = m.M
	if i != 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	P = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		b = P
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		b = P
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = P
	goto a
O:
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if bb&32 != 0 {
		goto P
	}
	if Q == 19614240 {
		goto Q
	}
	bc = Fn2866(m, Q, 19614240)
	a = m.M
	if bc == 0 {
		goto R
	}
Q:
	bd = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, bd, 16789825)
	a = m.M
	R = -1
i:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto j
	}
	Fn2323(m, g)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto k
	}
	Fn2323(m, i)
	a = m.M
k:
	if R <= -1 {
		goto M
	}
	aC = y + 1
	if r != aC {
		K = K + 2
		y = aC
		L = L + 4
		goto I
	}
	goto N
P:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
S:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ax + 1
T:
	be = Fn1946(m, c, g, i)
	a = m.M
	R = be
	goto i
R:
	Fn4503(m, 16937485, 2799)
	a = m.M
	R = -1
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19647344
	aF = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = aF + 1
U:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+44))) = u
	*(*int32)(unsafe.Add(a, uint32(f+40))) = v
	aG = f + 8
	bl = *(*int64)(unsafe.Add(a, uint32(d)+512))
	*(*int64)(unsafe.Add(a, uint32(aG))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+520))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(d)+528))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(d)+536))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = bo
	U = f + 48
	if z == 0 {
		goto V
	}
	base.MemoryFill(m, U, int32(255), z)
V:
	aH = U + z
	if T == 0 {
		goto W
	}
	base.MemoryFill(m, aH, int32(0), T)
W:
	if j < 2 {
		b = f
		goto a
	}
	A = 1
	V = e + 2
	W = 4
	l = 0
X:
	switch q + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e+W)))
	X = bi
aa:
	if X != 65534 {
		B = X
		goto l
	}
	aM = l
ab:
	aN = A + 1
	if r != aN {
		A = aN
		V = V + 2
		W = W + 4
		l = aM
		goto X
	}
	b = f
	goto a
l:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(B)>>11)))))
	aI = U + bk<<4 + int32(uint32(B)>>7)&15
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if aJ != 255 {
		aK = aJ
		aL = l
		goto ac
	}
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(l)
	aK = l
	aL = l + 1
ac:
	*(*uint8)(unsafe.Add(a, uint32(aH+aK&255<<7+B&127))) = uint8(A)
	aM = aL
	goto ab
Y:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e+A))))
	B = bj
	goto l
Z:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	X = bh
	goto aa
}
func Fn3633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, t, z, Q, ay, az, aA, aB, aC, aD, aE, aF, R, A, S, T int32
	var aG, U, k, f, B, g, V, aH, W, X, u, aI, aJ, C, Y, D int32
	var Z, aa, l, q, ab, ac, n, E, F, aK, b, v, ad, d, aL, ae int32
	var af, w, aM, aN, G, ag, H, ah, ai, o, i, I, aj, r, ak, al int32
	var am, J, K, aO, c, x, an, e, aP, ao, ap, y, aQ, aR, L, aq int32
	var N, ar, as, p, j, O, at, s, au, av, aw, P, h int32
	_ = aB
	ax = m.G0
	t = ax - 16
	m.G0 = t
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(z+104)))
	if Q != 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	aB = Fn4454(m, aA, 16799135, t)
	a = m.M
	h = az
a:
	m.G0 = t + 16
	return h
n:
	aC = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if -1 < aC {
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if aD&2 == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	R = aF + -1
	A = aE + R*28
	S = A + 91548
	if 10 < uint32(R) {
		goto o
	}
	T = A + 97240
p:
	aG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[41])))
	if aG == l1 {
		goto q
	}
	U = T
r:
	k = U + 24
s:
	if l2 == 19619644 {
		goto t
	}
	f = l2
u:
	if l0 == 19649924 {
		goto g
	}
	if l0 == 19649256 {
		goto g
	}
	if l0 != 19649712 {
		goto v
	}
g:
	if f != 0 {
		goto e
	}
	B = 0
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == B {
		l = B
		q = B
		goto b
	}
	V = 0
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH != 0 {
		l = V
		q = V
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if W == 19649256 {
		goto w
	}
	C = W
	Y = 0
	D = g
x:
	if C == 19649924 {
		goto y
	}
	Z = 0
z:
	if C == 19649712 {
		goto A
	}
	aa = Z
B:
	l = aa
	q = Y
b:
	if l0 == 19649256 {
		goto C
	}
	ab = 0
D:
	if l0 == 19649924 {
		goto E
	}
	ac = ab
F:
	if l0 == 19649712 {
		goto G
	}
	n = ac
H:
	if n == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E < 1 {
		goto e
	}
	if 1073741823 < uint32(E) {
		h = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	h = n
	goto a
f:
	k = l1 + Q
	goto s
o:
	T = S
	goto p
q:
	U = S
	goto r
t:
	f = 0
	goto u
v:
	K = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, l0, K)
	a = m.M
	if c == K {
		h = K
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = x
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 4294967295
	if f == x {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < an {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 1522
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != 0 {
		goto I
	}
	p = 0
	j = x
c:
	if f != 0 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if O == 19649256 {
		goto K
	}
	if O == 19649712 {
		s = j
		goto i
	}
	if O == 19649924 {
		s = j
		goto i
	}
J:
	if p != 0 {
		goto L
	}
	at = j
M:
	s = at
i:
	if s != 0 {
		goto N
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = au
	if e == au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e+20))) = c
O:
	*(*int32)(unsafe.Add(a, uint32(k))) = c
P:
	h = c
	goto a
e:
	F = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l0, F)
	a = m.M
	if b == F {
		h = F
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 4294967295
	if f == v {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 1522
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto Q
	}
	o = 0
	i = v
d:
	if f != 0 {
		goto R
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if I == 19649256 {
		goto S
	}
	if I == 19649712 {
		r = i
		goto k
	}
	if I == 19649924 {
		r = i
		goto k
	}
R:
	if o != 0 {
		goto T
	}
	aj = i
U:
	r = aj
k:
	if r != 0 {
		goto V
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ak
	if d == ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b
W:
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	h = b
	goto a
w:
	X = 0
	u = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if u == 0 {
		l = X
		q = g
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if aI != 0 {
		l = X
		q = g
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	C = aJ
	Y = g
	D = u
	goto x
y:
	Z = D
	goto z
A:
	aa = D
	goto B
C:
	ab = q
	goto D
E:
	ac = l
	goto F
G:
	n = l
	goto H
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aL != 0 {
		o = 0
		i = v
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 19649256 {
		G = ae
		ag = 0
		H = d
		goto l
	}
	af = 0
	w = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if w != 0 {
		goto X
	}
	o = af
	i = d
	goto d
l:
	if G == 19649924 {
		goto Y
	}
	ah = 0
Z:
	if G == 19649712 {
		goto aa
	}
	ai = ah
ab:
	o = ai
	i = ag
	goto d
X:
	aM = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if aM != 0 {
		o = af
		i = d
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w+4)))
	G = aN
	ag = d
	H = w
	goto l
Y:
	ah = H
	goto Z
aa:
	ai = H
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	al = 24
	am = r + al
	J = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(b+al))) = J
	if J == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J+20))) = b
ac:
	*(*int32)(unsafe.Add(a, uint32(am))) = b
	h = b
	goto a
T:
	aj = o
	goto U
I:
	aP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aP != 0 {
		p = 0
		j = x
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 19649256 {
		L = ao
		aq = 0
		N = e
		goto m
	}
	ap = 0
	y = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if y != 0 {
		goto ad
	}
	p = ap
	j = e
	goto c
m:
	if L == 19649924 {
		goto ae
	}
	ar = 0
af:
	if L == 19649712 {
		goto ag
	}
	as = ar
ah:
	p = as
	j = aq
	goto c
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if aQ != 0 {
		p = ap
		j = e
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y+4)))
	L = aR
	aq = e
	N = y
	goto m
ae:
	ar = N
	goto af
ag:
	as = N
	goto ah
N:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = s
	av = 24
	aw = s + av
	P = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(c+av))) = P
	if P == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P+20))) = c
ai:
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	goto P
L:
	at = p
	goto M
}
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, cV, c, cW, bn, A, bo, i, j, K, cX, cY, L, cZ, c0, c1 int32
	var r, c2, c3, c4, bp, c5, e, c6, N, c7, O, c8, bq, P, c9, az int32
	var u, br, bs, bt, bu, aA, bv, bw, bx, aB, by, bz, da, B, bA, db int32
	var dc, dd, Q, bB, bC, bD, aC, bE, de, R, df, dg, dh, S, bF, di int32
	var bG, dj, bH, bI, v, aD, bJ, bK, aE, bL, bM, aF, C, bN, dk, T int32
	var dl, dm, dn, U, bO, do, bP, dp, bQ, bR, bS, V, aG, aH, dq, dr int32
	var W, ds, dt, du, aI, bT, dv, bU, dw, bV, aJ, aK, aL, aM, o, w int32
	var p, D, h, x, X, dx, dy, dz, dA, dB, dC, dD, dE, dF, y, bW int32
	var dG, dH, bX, aN, dI, dJ, dK, bY, k, aO, Y, aP, aQ, aR, Z, bZ int32
	var aa, ab, aS, ac, aT, aU, aV, ad, b0, ae, af, aW, ag, aX, aY, aZ int32
	var ah, b1, ai, aj, a0, ak, a1, a2, a3, al, b2, am, an, dL, dM, dN int32
	var dO, b3, E, a4, b4, dP, dQ, dR, dS, b5, q, l, b6, b7, b8, b9 int32
	var ca, cb, a5, cc, dT, f, d, dU, dV, dW, dX, dY, dZ, d0, ao, d1 int32
	var a6, cd, ce, d2, cf, d3, d4, d5, d6, d7, d8, d9, s, cg, a7, ch int32
	var a8, ci, cj, ea, ap, eb, ec, ed, ee, ef, ck, cl, eg, cm, cn, co int32
	var a9, cp, ba, cq, cr, eh, cs, bb, ct, bc, cu, cv, ei, ej, ek, el int32
	var em, en, eo, aq, ep, bd, cw, cx, eq, cy, er, es, et, eu, ev, ew int32
	var ex, t, z, ey, cz, ez, eA, cA, eB, cB, be, cC, bf, cD, bg, cE int32
	var cF, cG, F, bh, eC, g, bi, cH, eD, cI, eE, cJ, eF, cK, eG, bj int32
	var eH, eI, eJ, eK, bk, cL, ar, G, eL, cM, eM, as, at, cN, cO, eN int32
	var eO, n, bl, H, eP, eQ, au, I, av, cP, eR, eS, eT, aw, cQ, J int32
	var ax, cR, cS, b, ay, cT, cU int32
	_, _, _ = c5, dF, eO
	bm = 0
	cV = m.G0
	c = cV - 64
	m.G0 = c
	if l3 == bm {
		bn = bm
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	bn = cW
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if l3 != 0 {
		goto s
	}
	if l1 == 0 {
		goto s
	}
	if uint32(l2+-3) < 4 {
		i = l1
		goto I
	}
s:
	A = 0
	bo = Fn4625(m, l1, l2, A, l3, 19653192, 3, 6, A, A, c+16)
	a = m.M
	if bo == A {
		b = A
		goto a
	}
	i = bo
I:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	K = 0
	cX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cY = Fn3377(m, cX, c+12)
	a = m.M
	if cY == K {
		b = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+8)))
	cZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if c0&16 != 0 {
		goto J
	}
	c1 = m.G0
	r = c1 - 16
	m.G0 = r
	c2 = *(*int32)(unsafe.Add(a, _consts[17]))
	if L != 19619644 {
		goto K
	}
	bp = 16896318
L:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 17028648
	*(*int32)(unsafe.Add(a, uint32(r))) = 16901738
	c5 = Fn4454(m, c2, 16823403, r)
	a = m.M
	m.G0 = r + 16
	b = K
a:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		goto i
	}
	Fn2323(m, ay)
	a = m.M
i:
	m.G0 = c + 64
	return b
J:
	e = Fn3380(m, L, c+8)
	a = m.M
	if e == 0 {
		b = K
		goto a
	}
	if e&3 == 0 {
		u = e
		goto e
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c6 != 0 {
		goto M
	}
	bA = e - e
N:
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA == db {
		goto O
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dd, 16842662)
	a = m.M
	b = dc
	goto a
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	bp = c4
	goto L
O:
	Q = 19619644
	bB = bn + l2
	bC = bB + -3
	if bC != 0 {
		goto P
	}
	bD = 0
	aJ = bD
	aK = Q
	aL = bD
	aM = -1
t:
	o = aJ
	w = -1
	p = aK
	D = aL
	h = aM
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 64424509440
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o | 256
	X = o & 1024
	if X == 0 {
		goto u
	}
	if w < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = w
u:
	if o&-33486353 == 0 {
		goto Q
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dy, 16815108)
	a = m.M
	b = dx
	goto a
f:
	bA = B - e
	goto N
e:
	br = u + -5
	bs = u + -4
R:
	bt = 4
	bu = br + bt
	aA = bs + bt
	bv = *(*int32)(unsafe.Add(a, uint32(aA)))
	bw = -2139062144
	if (16843008-bv|bv)&bw == bw {
		br = bu
		bs = aA
		goto R
	}
	bx = bu
	aB = aA
S:
	by = 1
	bz = bx + by
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if da != 0 {
		bx = bz
		aB = aB + by
		goto S
	}
	B = bz
	goto f
M:
	N = e + 1
	if N&3 == 0 {
		u = N
		goto e
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c7 == 0 {
		B = N
		goto f
	}
	O = e + 2
	if O&3 == 0 {
		u = O
		goto e
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c8 == 0 {
		B = O
		goto f
	}
	bq = 3
	P = e + bq
	if P&bq == 0 {
		u = P
		goto e
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c9 == 0 {
		B = P
		goto f
	}
	az = e + 4
	if az&3 != 0 {
		B = az
		goto f
	}
	u = az
	goto e
P:
	aC = 0
	bE = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bE == aC {
		v = aC
		aD = bC
		goto v
	}
	de = m.G0
	R = de - 16
	m.G0 = R
	df = Fn1789(m, bE, R+12)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if dg == 0 {
		S = df
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, dh, 16788227)
	a = m.M
	S = -1
T:
	m.G0 = R + 16
	if S != -1 {
		goto w
	}
	bF = 0
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	bG = *(*int32)(unsafe.Add(a, uint32(di+88)))
	if bG == bF {
		bH = bF
		goto U
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	bH = dj
U:
	if bH == 0 {
		goto w
	}
	b = 0
	goto a
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if bJ == 0 {
		aF = aD
		C = aC
		goto x
	}
	bK = 0
	aE = Fn2345(m, bJ)
	a = m.M
	if aE < bK {
		b = bK
		goto a
	}
	bL = -1
	bM = aD + bL
	if bM != 0 {
		aF = bM
		C = aE
		goto x
	}
	o = v
	w = bL
	p = Q
	D = aE
	h = -1
	goto g
w:
	bI = bB + -4
	if bI != 0 {
		v = S
		aD = bI
		goto v
	}
	aJ = S
	aK = Q
	aL = 0
	aM = -1
	goto t
x:
	bN = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if bN != 0 {
		goto V
	}
	bS = aF
	V = -1
W:
	aG = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if aG != 0 {
		goto X
	}
	aH = 19619644
Y:
	dq = *(*int32)(unsafe.Add(a, uint32(i+28)))
	dr = m.G0
	W = dr - 16
	m.G0 = W
	ds = Fn1789(m, dq, W+12)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if dt == 0 {
		aI = ds
		goto Z
	}
	du = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, du, 16788227)
	a = m.M
	aI = -1
Z:
	m.G0 = W + 16
	if aI == -1 {
		goto aa
	}
	o = v
	w = aI
	p = aH
	D = C
	h = V
	goto g
V:
	dk = m.G0
	T = dk - 16
	m.G0 = T
	dl = Fn1789(m, bN, T+12)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if dm == 0 {
		U = dl
		goto ab
	}
	dn = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, dn, 16788227)
	a = m.M
	U = -1
ab:
	m.G0 = T + 16
	if U != -1 {
		goto ac
	}
	bO = 0
	do = *(*int32)(unsafe.Add(a, _consts[2]))
	bP = *(*int32)(unsafe.Add(a, uint32(do+88)))
	if bP == bO {
		bQ = bO
		goto ad
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = dp
ad:
	if bQ != 0 {
		b = 0
		goto a
	}
ac:
	bR = aF + -1
	if bR == 0 {
		o = v
		w = -1
		p = Q
		D = C
		h = U
		goto g
	}
	bS = bR
	V = U
	goto W
X:
	if bS == 1 {
		aJ = v
		aK = aG
		aL = C
		aM = V
		goto t
	}
	aH = aG
	goto Y
aa:
	bT = 0
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	bU = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if bU == bT {
		bV = bT
		goto ae
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	bV = dw
ae:
	if bV == 0 {
		o = v
		w = -1
		p = aH
		D = C
		h = V
		goto g
	}
	b = 0
	goto a
Q:
	if !(4294967291 < uint32(h+-3)) {
		dz = 0
		dA = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, dA, 16887999)
		a = m.M
		b = dz
		goto a
	}
	if p != 19619644 {
		goto af
	}
	y = 0
ag:
	if D != 0 {
		goto h
	}
	bW = c + 48
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, uint32(bX+56)))
	if aN == dG {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bX+60)))
	if aN == dI {
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ&-2+24)))
	bY = dK & 33423360
	if bY == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY | dH
h:
	k = 0
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Y == k {
		aa = aO
		ab = Y
		goto j
	}
	if Y != aO&255 {
		aa = aO
		ab = Y
		goto j
	}
	aP = e + 1
	aQ = 16936751
ah:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if Z == 0 {
		aa = aR
		ab = Z
		goto j
	}
	bZ = 1
	if Z == aR&255 {
		aP = aP + bZ
		aQ = aQ + bZ
		goto ah
	}
	aa = aR
	ab = Z
j:
	if ab-aa&255 == 0 {
		E = k
		goto k
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ac == 0 {
		ae = aS
		af = ac
		goto l
	}
	if ac != aS&255 {
		ae = aS
		af = ac
		goto l
	}
	aT = e + 1
	aU = 16869834
ai:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if ad == 0 {
		ae = aV
		af = ad
		goto l
	}
	b0 = 1
	if ad == aV&255 {
		aT = aT + b0
		aU = aU + b0
		goto ai
	}
	ae = aV
	af = ad
l:
	if af-ae&255 != 0 {
		goto aj
	}
	E = 1
k:
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	b4 = a4 + 41388
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[44]))))
	if dP == 4 {
		goto y
	}
	dQ = Fn5066(m, b4, 1589, b4)
	a = m.M
	if 0 <= dQ {
		goto y
	}
	b5 = -1
ak:
	switch b5 + 1 {
	case 0:
		b = k
		goto a
	case 1:
		goto al
	default:
	}
	q = Fn2579(m, 12)
	a = m.M
	if q == 0 {
		goto am
	}
	l = Fn2579(m, 8208)
	a = m.M
	if l != 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
z:
	Fn2582(m, q)
	a = m.M
am:
	dT = Fn4493(m)
	a = m.M
	f = dT
ao:
	if f == 0 {
		b = k
		goto a
	}
	d = Fn3827(m, j, f, E)
	a = m.M
	if X == 0 {
		goto ap
	}
	if d == 0 {
		goto aq
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	switch dU + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	default:
	}
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, d9, 16907626)
	a = m.M
	s = d8
c:
	if s != 0 {
		goto av
	}
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if cg == 0 {
		goto aw
	}
	a7 = cg
ax:
	ch = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	Fn2582(m, a7)
	a = m.M
	if ch != 0 {
		a7 = ch
		goto ax
	}
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ci = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cj
	if cj != 0 {
		goto A
	}
	Fn2323(m, a8)
	a = m.M
A:
	Fn2582(m, f)
	a = m.M
	b = k
	goto a
af:
	dB = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+87))))
	if dC&16 != 0 {
		y = p
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[17]))
	dF = Fn4454(m, dE, 16953159, c)
	a = m.M
	b = dD
	goto a
aj:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ag == 0 {
		ai = aW
		aj = ag
		goto m
	}
	if ag != aW&255 {
		ai = aW
		aj = ag
		goto m
	}
	aX = e + 1
	aY = 16902439
ay:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if ah == 0 {
		ai = aZ
		aj = ah
		goto m
	}
	b1 = 1
	if ah == aZ&255 {
		aX = aX + b1
		aY = aY + b1
		goto ay
	}
	ai = aZ
	aj = ah
m:
	if aj-ai&255 == 0 {
		E = 2
		goto k
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ak == 0 {
		am = a0
		an = ak
		goto n
	}
	if ak != a0&255 {
		am = a0
		an = ak
		goto n
	}
	a1 = e + 1
	a2 = 16893350
az:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if al == 0 {
		am = a3
		an = al
		goto n
	}
	b2 = 1
	if al == a3&255 {
		a1 = a1 + b2
		a2 = a2 + b2
		goto az
	}
	am = a3
	an = al
n:
	if an-am&255 != 0 {
		goto aA
	}
	if X == 0 {
		goto aB
	}
	E = 3
	goto k
aA:
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	if X != 0 {
		goto aC
	}
	b3 = 17028496
aD:
	Fn4467(m, dO, b3)
	a = m.M
	b = dN
	goto a
aB:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dM, 16947508)
	a = m.M
	b = dL
	goto a
aC:
	b3 = 17028223
	goto aD
al:
	cG = c + 48
	F = c + 60
	bh = 0
	eC = m.G0
	g = eC - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(bi+84)))
	if cH&268435456 == bh {
		goto aE
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = eD | 2048
	cI = Fn3380(m, j, g+60)
	a = m.M
	if cI == 0 {
		n = bh
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ar = eE
	G = cI
o:
	eL = Fn9540(m, G)
	a = m.M
	if eL == ar {
		n = G
		goto b
	}
	cM = 0
	eM = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, eM, 16816769)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if as == cM {
		n = cM
		goto b
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		n = at
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		n = at
		goto b
	}
	Fn2323(m, as)
	a = m.M
	n = at
b:
	m.G0 = g + 64
	if n == 0 {
		b = k
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[47])))
	H = c + 48
	if uint32(bl+-256) < 3 {
		goto B
	}
	if bl == 345 {
		goto B
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, eQ, 16788629)
	a = m.M
	J = eP
aF:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ax == 0 {
		b = J
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cR {
		b = J
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cS
	if cS != 0 {
		b = J
		goto a
	}
	Fn2323(m, ax)
	a = m.M
	b = J
	goto a
y:
	dR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[48])))
	dS = Fn613(m, j, dR)
	a = m.M
	b5 = dS
	goto ak
an:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8192
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	b6 = l + 16
	*(*int32)(unsafe.Add(a, uint32(l+12))) = b6
	b7 = 8
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(l+b7))) = b8
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(q+b9))) = l
	*(*int32)(unsafe.Add(a, uint32(l+b9))) = (l+23)&-8 - b6
	ca = Fn1692(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+b7))) = ca
	if ca != 0 {
		f = q
		goto ao
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if cb == 0 {
		goto z
	}
	a5 = cb
aG:
	cc = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	Fn2582(m, a5)
	a = m.M
	if cc != 0 {
		a5 = cc
		goto aG
	}
	goto z
ap:
	if d == 0 {
		be = k
		goto C
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ei + -1 {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	default:
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ex, 16907626)
	a = m.M
	t = ew
d:
	if t == 0 {
		be = k
		goto C
	}
	z = Fn4277(m, d, x, c+48, h, f, y)
	a = m.M
	if z != 0 {
		goto aL
	}
	cB = 0
aM:
	be = cB
C:
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if cC == 0 {
		goto aN
	}
	bf = cC
aO:
	cD = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	Fn2582(m, bf)
	a = m.M
	if cD != 0 {
		bf = cD
		goto aO
	}
aN:
	bg = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cF
	if cF != 0 {
		goto D
	}
	Fn2323(m, bg)
	a = m.M
D:
	Fn2582(m, f)
	a = m.M
	b = be
	goto a
av:
	ea = m.G0
	ap = ea - 32
	m.G0 = ap
	eb = Fn4559(m, d, x, ap+12)
	a = m.M
	if eb != 0 {
		goto aP
	}
	cn = -1
aQ:
	m.G0 = ap + 32
	if -1 < cn {
		goto aR
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if co == 0 {
		goto aS
	}
	a9 = co
aT:
	cp = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	Fn2582(m, a9)
	a = m.M
	if cp != 0 {
		a9 = cp
		goto aT
	}
aS:
	ba = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cq {
		goto E
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cr
	if cr != 0 {
		goto E
	}
	Fn2323(m, ba)
	a = m.M
E:
	Fn2582(m, f)
	a = m.M
	b = k
	goto a
au:
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao == 0 {
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if d1 < 1 {
		goto p
	}
	a6 = ao + 8
	cd = 0
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ce == 0 {
		goto aV
	}
	d2 = Fn3896(m, ce, 1)
	a = m.M
	if d2 == 0 {
		goto aW
	}
	cf = cd + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if d3 <= cf {
		goto p
	}
	a6 = a6 + 4
	cd = cf
	goto aU
at:
	dZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d0 = Fn3896(m, dZ, 1)
	a = m.M
	s = d0
	goto c
as:
	dX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dY = Fn3895(m, dX)
	a = m.M
	s = dY
	goto c
ar:
	dV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dW = Fn3895(m, dV)
	a = m.M
	s = dW
	goto c
p:
	d6 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	d7 = Fn3896(m, d6, 1)
	a = m.M
	s = d7
	goto c
aV:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, d5, 16784868)
	a = m.M
	s = d4
	goto c
aW:
	s = 0
	goto c
aR:
	eh = Fn3820(m, d)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if cs == 0 {
		goto aX
	}
	bb = cs
aY:
	ct = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	Fn2582(m, bb)
	a = m.M
	if ct != 0 {
		bb = ct
		goto aY
	}
aX:
	bc = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cu {
		goto F
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cv
	if cv != 0 {
		goto F
	}
	Fn2323(m, bc)
	a = m.M
F:
	Fn2582(m, f)
	a = m.M
	b = eh
	goto a
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ed = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if h != -1 {
		ck = h
		goto aZ
	}
	ee = Fn5356(m)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ee+140)))
	ck = ef
aZ:
	cl = 0
	eg = Fn3912(m, d, f, x, ck, ec|ed, base.B2i32(o&33792 == 1024), cl, y)
	a = m.M
	if eg != 0 {
		goto a0
	}
	cm = -1
a1:
	cn = cm
	goto aQ
a0:
	cm = cl
	goto a1
aK:
	aq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aq == 0 {
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ep < 1 {
		goto q
	}
	bd = aq + 8
	cw = 0
a2:
	cx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cx == 0 {
		goto a3
	}
	eq = Fn3896(m, cx, 1)
	a = m.M
	if eq == 0 {
		goto a4
	}
	cy = cw + 1
	er = *(*int32)(unsafe.Add(a, uint32(aq)))
	if er <= cy {
		goto q
	}
	bd = bd + 4
	cw = cy
	goto a2
aJ:
	en = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eo = Fn3896(m, en, 1)
	a = m.M
	t = eo
	goto d
aI:
	el = *(*int32)(unsafe.Add(a, uint32(d+4)))
	em = Fn3895(m, el)
	a = m.M
	t = em
	goto d
aH:
	ej = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ek = Fn3895(m, ej)
	a = m.M
	t = ek
	goto d
q:
	eu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ev = Fn3896(m, eu, 1)
	a = m.M
	t = ev
	goto d
a3:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, et, 16784868)
	a = m.M
	t = es
	goto d
a4:
	t = 0
	goto d
aL:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	cz = 0
	ez = Fn4278(m, z, d)
	a = m.M
	if ez < cz {
		cA = cz
		goto a5
	}
	eA = Fn4274(m, z, base.B2i32(ey != 3))
	a = m.M
	cA = eA
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if eB == 0 {
		goto a6
	}
	Fn4241(m, z)
	a = m.M
a6:
	Fn4279(m, z)
	a = m.M
	cB = cA
	goto aM
a7:
	*(*int32)(unsafe.Add(a, uint32(g))) = 16901738
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16947728
	eN = *(*int32)(unsafe.Add(a, _consts[17]))
	eO = Fn4454(m, eN, 16796429, g)
	a = m.M
	n = bj
	goto b
aE:
	if cH&134217728 != 0 {
		cJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
		*(*int32)(unsafe.Add(a, uint32(g)+60)) = cJ
		ar = cJ
		G = j + 16
		goto o
	}
	if bi == 19573120 {
		goto a8
	}
	eF = Fn2866(m, bi, 19573120)
	a = m.M
	if eF == 0 {
		goto a9
	}
a8:
	cK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = cK
	eG = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ar = cK
	G = eG
	goto o
a9:
	bj = 0
	eH = Fn524(m, j, g+16, bj)
	a = m.M
	if eH != 0 {
		goto a7
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eK = Fn770(m, eI, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	Fn519(m, g+16)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if bk == 0 {
		n = bj
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = cL
	ar = cL
	G = bk + 16
	goto o
B:
	au = 0
	I = Fn5195(m)
	a = m.M
	if I == au {
		cQ = au
		goto ba
	}
	av = Fn445(m, n, x, bl, H, I, y)
	a = m.M
	if av == 0 {
		aw = au
		goto r
	}
	if H == 0 {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if cP&1024 == 0 {
		goto G
	}
	eR = Fn4280(m, av, x, H, h, I, base.B2i32(cP&33792 == 1024), y)
	a = m.M
	if eR <= -1 {
		aw = au
		goto r
	}
	eS = Fn3820(m, av)
	a = m.M
	aw = eS
r:
	Fn5196(m, I)
	a = m.M
	cQ = aw
ba:
	J = cQ
	goto aF
G:
	eT = Fn4276(m, av, x, H, h, I, y)
	a = m.M
	aw = eT
	goto r
}
func Fn4039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var az, b, aA, e, aB, A, i, f, B, j, C, D, E, k, F, G int32
	var v, H, I, l, J, K, L, g, N, O, aC, P, Q, R, aD, w int32
	var S, T, U, aE, aF, aG, x, V, W, X, aH, aI, aJ, Y, Z, aa int32
	var ab, aK, aL, aM, aN, n, ac, ad, ae, af, aO, aP, h, o, p, ag int32
	var q, ah, ai, r, aj, ak, al, y, am, an, s, ao, ap, aQ, aq, c int32
	var ar, as, at, aR, aS, aT, aU, au, av, aw, ax, ay, aV, aW, z, aX int32
	var aY, d int32
	var t, u int64
	_, _, _, _ = aI, aL, aS, aW
	az = m.G0
	b = az - 48
	m.G0 = b
	if l5 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
m:
	if l3 < 9 {
		goto n
	}
	X = Fn2579(m, l3<<2)
	a = m.M
	if X != 0 {
		h = X
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = Fn1228(m, aH)
	a = m.M
	if l1&1 != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	if Y != 0 {
		goto b
	}
o:
	Fn2323(m, l1)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aa
	if aa != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[49]))
	if ab == 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, _consts[50]))
	aL = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l4, 1, aK)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	m.T0[aN].(func(*base.Module, int32))(m, l4)
	a = m.M
e:
	n = 0
	if l5 == n {
		d = n
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ac {
		d = n
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = ad
	if ad != 0 {
		d = n
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	if af != 0 {
		ax = ae
		ay = af
		goto f
	}
	z = ae
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+24)))
	m.T0[aY].(func(*base.Module, int32))(m, l5)
	a = m.M
	d = z
a:
	m.G0 = b + 48
	return d
f:
	aV = *(*int32)(unsafe.Add(a, _consts[50]))
	aW = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l5, 1, aV)
	a = m.M
	z = ax
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = as
	if as != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[49]))
	if at == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[50]))
	aS = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l4, 1, aR)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	m.T0[aU].(func(*base.Module, int32))(m, l4)
	a = m.M
h:
	if l5 == 0 {
		d = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < au {
		d = c
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = av
	if av != 0 {
		d = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[49]))
	if aw == 0 {
		z = c
		goto g
	}
	ax = c
	ay = aw
	goto f
d:
	if l3 == 1 {
		am = 0
		goto r
	}
	o = l4 + 20
	p = h
	ag = 0
s:
	q = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah < 1073741824 {
		goto t
	}
	ai = q | 1
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj < 1073741824 {
		goto v
	}
	ak = r | 1
w:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = ak
	al = 8
	y = ag + 2
	if l3&-2 != y {
		o = o + al
		p = p + al
		ag = y
		goto s
	}
	if l3&1 == 0 {
		goto x
	}
	am = y
r:
	an = am << 2
	s = *(*int32)(unsafe.Add(a, uint32(l4+16+an)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if ao < 1073741824 {
		goto y
	}
	ap = s | 1
z:
	*(*int32)(unsafe.Add(a, uint32(h+an))) = ap
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = Fn4014(m, l0, l1, l2, h, l3, aQ, l6)
	a = m.M
	if l3 < 9 {
		c = aq
		goto c
	}
	Fn2582(m, h)
	a = m.M
	c = aq
	goto c
n:
	if 0 < l3 {
		h = b
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = Fn4014(m, l0, l1, l2, b, l3, aO, l6)
	a = m.M
	c = aP
	goto c
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	if aA < 1 {
		goto m
	}
	e = Fn891(m, l0, l4+16, l3, l5, b+44)
	a = m.M
	if e != 0 {
		goto A
	}
	if l1&1 != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	if A != 0 {
		goto b
	}
	goto o
A:
	i = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if l3 < 1 {
		goto i
	}
	if l3 == 1 {
		H = 0
		goto B
	}
	f = e
	B = 0
C:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if C < 1073741824 {
		goto D
	}
	D = j | 1
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	E = f + 4
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F < 1073741824 {
		goto F
	}
	G = k | 1
G:
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	v = B + 2
	if l3&2147483646 != v {
		f = f + 8
		B = v
		goto C
	}
	if l3&1 == 0 {
		goto i
	}
	H = v
B:
	I = e + H<<2
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J < 1073741824 {
		goto H
	}
	K = l | 1
I:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
i:
	if i == 0 {
		goto j
	}
	L = e + l3<<2
	if i == 1 {
		S = 0
		goto J
	}
	g = L
	N = 0
K:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 1073741823
	*(*int32)(unsafe.Add(a, uint32(g))) = base.B2i32(P < aC) | O
	Q = g + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.B2i32(P < aD) | R
	w = N + 2
	if i&-2 != w {
		g = g + 8
		N = w
		goto K
	}
	if i&1 == 0 {
		goto j
	}
	S = w
J:
	T = L + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = base.B2i32(1073741823 < aE) | U
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = Fn4014(m, l0, l1, l2, e, l3, aF, l6)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2582(m, e+-4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	if W != 0 {
		goto k
	}
	Fn2323(m, x)
	a = m.M
k:
	c = aG
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	D = j
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	G = k
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	K = l
	goto I
t:
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
	ai = q
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = aj + 1
	ak = r
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
	ap = s
	goto z
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bA, c, b, ad, n, h, J, ae, bB, af, ag, ah, ai, bC, K, aj int32
	var x, ak, al, o, am, an, L, bD, ao, i, j, k, ap, bE, N, aq int32
	var ar, as, bF, bG, bH, bI, at, au, av, bJ, bK, bL, bM, y, O, bN int32
	var bO, bP, aw, bQ, P, ax, bR, ay, bS, Q, az, z, aA, aB, p, aC int32
	var aD, aE, bT, aF, bU, R, aG, A, aH, aI, q, aJ, aK, aL, aM, aN int32
	var bV, bW, bX, r, l, B, aO, aP, aQ, aR, s, e, S, bY, t, C int32
	var aS, bZ, aT, b0, T, aU, U, aV, aW, D, E, aX, b1, aY, b2, aZ int32
	var b3, a0, b4, a1, a2, a3, a4, b5, b6, b7, b8, a5, a6, b9, V, a7 int32
	var F, a8, a9, u, ba, bb, bc, ca, bd, cb, W, be, G, bf, bg, v int32
	var bh, bi, g, f, X, bj, H, cc, bk, bl, Y, bm, bn, bo, cd, ce int32
	var cf, cg, Z, bp, bq, ch, ci, cj, br, ck, cl, bs, bt, cm, bu, cn int32
	var aa, co, cp, ab, cq, cr, ac, bv, I, bw, bx, w, by, bz, d int32
	_, _, _, _ = bG, bK, b6, ce
	bA = m.G0
	c = bA - 96
	m.G0 = c
	b = Fn591(m, l1)
	a = m.M
	if b == 0 {
		goto z
	}
	ad = 0
	if l2 < 1 {
		i = l4
		j = ad
		goto q
	}
	n = l4
	h = ad
A:
	J = Fn592(m, b)
	a = m.M
	if J != 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ae == 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bB != 0 {
		g = n
		f = h
		goto b
	}
C:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if l3 != -1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	ag = 16
	ah = c + ag
	ai = 0
	bC = m.G0
	K = bC - ag
	m.G0 = K
	aj = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	if x == ai {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	if al != 0 {
		goto d
	}
	Fn2323(m, x)
	a = m.M
d:
	o = Fn3324(m, 17016062, ah)
	a = m.M
	if o == 0 {
		goto e
	}
	Fn4458(m, l0, af, o)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	m.G0 = K + 16
	g = n
	f = h
b:
	if f < 1 {
		goto E
	}
	X = g
	bj = f + 1
F:
	H = *(*int32)(unsafe.Add(a, uint32(X)))
	if H&1 != 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	bk = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto r
	}
	Fn2323(m, H)
	a = m.M
r:
	bl = bj + -1
	if 1 < bl {
		X = X + 4
		bj = bl
		goto F
	}
E:
	Y = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bm {
		d = Y
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	if bn != 0 {
		d = Y
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[49]))
	if bo == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, _consts[50]))
	ce = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cd)
	a = m.M
G:
	cf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+24)))
	m.T0[cg].(func(*base.Module, int32))(m, b)
	a = m.M
	d = Y
a:
	m.G0 = c + 96
	return d
z:
	Z = 0
	bp = *(*int32)(unsafe.Add(a, _consts[17]))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if bq != 0 {
		goto H
	}
	ch = Fn4470(m, 0, bp)
	a = m.M
	br = ch
I:
	if br == 0 {
		d = Z
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+108)))
	if cl != 0 {
		d = Z
		goto a
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bt+87))))
	if cm&32 != 0 {
		aa = bs
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt+52)))
	if bu == 0 {
		aa = bs
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	aa = base.B2i32(cn != 0)
s:
	if aa != 0 {
		d = Z
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	ab = 0
	cq = *(*int32)(unsafe.Add(a, _consts[17]))
	cr = m.G0
	ac = cr - 16
	m.G0 = ac
	bv = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = c
	if I == ab {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto f
	}
	Fn2323(m, I)
	a = m.M
f:
	w = Fn3324(m, 16796355, c)
	a = m.M
	if w == 0 {
		goto g
	}
	Fn4458(m, l0, cq, w)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto g
	}
	Fn2323(m, w)
	a = m.M
g:
	m.G0 = ac + 16
	d = ab
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3 + l2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = t + l2
	bc = 0
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = c + 80
	cb = m.G0
	W = cb - 16
	m.G0 = W
	be = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bd
	if G == bc {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	Fn2323(m, G)
	a = m.M
h:
	v = Fn3324(m, 17014114, bd)
	a = m.M
	if v == 0 {
		goto i
	}
	Fn4458(m, l0, ca, v)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto i
	}
	Fn2323(m, v)
	a = m.M
i:
	m.G0 = W + 16
	g = S
	f = j + 1
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3 + l2
	a5 = c + 32
	a6 = 0
	b9 = m.G0
	V = b9 - 16
	m.G0 = V
	a7 = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a5
	if F == a6 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto j
	}
	Fn2323(m, F)
	a = m.M
j:
	u = Fn3324(m, 17016003, a5)
	a = m.M
	if u == 0 {
		goto k
	}
	Fn4458(m, l0, af, u)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto k
	}
	Fn2323(m, u)
	a = m.M
k:
	m.G0 = V + 16
	g = n
	f = h
	goto b
q:
	if l3 != -1 {
		goto K
	}
	k = Fn592(m, b)
	a = m.M
	if k != 0 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ap == 0 {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bE != 0 {
		g = i
		f = j
		goto b
	}
M:
	N = 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		d = N
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		d = N
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[49]))
	if as == 0 {
		goto N
	}
	bF = *(*int32)(unsafe.Add(a, _consts[50]))
	bG = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bF)
	a = m.M
N:
	bH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+24)))
	m.T0[bI].(func(*base.Module, int32))(m, b)
	a = m.M
	d = N
	goto a
O:
	i = L
	j = l2
	goto q
B:
	L = n + -4
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(L))) = base.B2i32(1073741823 < bD) | J
	ao = h + 1
	if l2 != ao {
		n = L
		h = ao
		goto A
	}
	goto O
K:
	if b != 0 {
		goto P
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if aN == aL {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if bV != 0 {
		s = aL
		goto c
	}
Q:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, aM, bX, 16896653)
	a = m.M
	e = bW
t:
	if e == 0 {
		g = i
		f = j
		goto b
	}
	S = i + -4
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(S))) = base.B2i32(1073741823 < bY) | e
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if t < l3 {
		goto J
	}
	C = 1
	if l3 < C {
		goto u
	}
	if l3&1 == 0 {
		T = l3
		aU = S
		goto R
	}
	aS = i + -8
	bZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(bZ+(t-l3)<<2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.B2i32(1073741823 < b0) | aT
	T = l3 + -1
	aU = aS
R:
	if l3 == 1 {
		goto u
	}
	U = 2
	aV = e + 12
	aW = T + U
	D = t<<(uint(U)%32) - T<<(uint(U)%32)
	E = aU + -8
S:
	aX = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aY = *(*int32)(unsafe.Add(a, uint32(b1+D)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 1073741823
	*(*int32)(unsafe.Add(a, uint32(E+aX))) = base.B2i32(aZ < b2) | aY
	b3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b3+D+aX)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = base.B2i32(aZ < b4) | a0
	a1 = aW + -2
	if 2 < a1 {
		aW = a1
		D = D + 8
		E = E + -8
		goto S
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = t - l3
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a2 {
		d = C
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	if a3 != 0 {
		d = C
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a4 == 0 {
		goto T
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[50]))
	b6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, b5)
	a = m.M
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+24)))
	m.T0[b8].(func(*base.Module, int32))(m, b)
	a = m.M
	d = C
	goto a
L:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, _consts[49]))
	if av == 0 {
		goto U
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[50]))
	bK = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, k, 1, bJ)
	a = m.M
U:
	bL = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+24)))
	m.T0[bM].(func(*base.Module, int32))(m, k)
	a = m.M
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 19611248 {
		goto w
	}
	if y == 19608672 {
		goto w
	}
	if y != 19637168 {
		goto x
	}
w:
	if y != 19611248 {
		goto V
	}
	if l1 == 0 {
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O == 19614240 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bN&536870912 != 0 {
		goto l
	}
	bO = Fn2866(m, O, 19614240)
	a = m.M
	if bO != 0 {
		goto l
	}
W:
	Fn4503(m, 16937485, 4611)
	a = m.M
	aw = -1
X:
	P = aw
Y:
	if P <= l2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	ax = 0
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = c + 48
	bS = m.G0
	Q = bS - 16
	m.G0 = Q
	az = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ay
	if z == ax {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto m
	}
	Fn2323(m, z)
	a = m.M
m:
	p = Fn3324(m, 17014174, ay)
	a = m.M
	if p == 0 {
		goto n
	}
	Fn4458(m, l0, bR, p)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto n
	}
	Fn2323(m, p)
	a = m.M
n:
	m.G0 = Q + 16
	g = i
	f = j
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	aE = 0
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = c + 64
	bU = m.G0
	R = bU - 16
	m.G0 = R
	aG = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aF
	if A == aE {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto o
	}
	Fn2323(m, A)
	a = m.M
o:
	q = Fn3324(m, 17016537, aF)
	a = m.M
	if q == 0 {
		goto p
	}
	Fn4458(m, l0, bT, q)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto p
	}
	Fn2323(m, q)
	a = m.M
p:
	m.G0 = R + 16
	g = i
	f = j
	goto b
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = bQ
	goto Y
l:
	bP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aw = bP
	goto X
c:
	e = s
	goto t
P:
	r = 0
	l = Fn1692(m, r)
	a = m.M
	if l == r {
		s = r
		goto c
	}
	B = Fn1709(m, l, b)
	a = m.M
	if B != 0 {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		s = r
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		s = r
		goto c
	}
	Fn2323(m, l)
	a = m.M
	e = 0
	goto t
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto y
	}
	Fn2323(m, B)
	a = m.M
y:
	s = l
	goto c
H:
	ci = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	cj = Fn4470(m, ci, bp)
	a = m.M
	br = cj
	goto I
}
func Fn4059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bj, d, O, v, w, bk, bl, P, f, Q, R, S, bm, T, U, V int32
	var W, X, G, Y, bn, Z, bo, c, H, bp, bq, x, I, aa, y, z int32
	var br, bs, bt, ab, ac, ad, ae, bu, af, ag, A, k, B, ah, ai, aj int32
	var bv, n, ak, bw, bx, al, J, am, by, bz, an, bA, o, ao, bB, bC int32
	var b, bD, bE, bF, q, ap, aq, ar, bG, r, as, at, au, bH, bI, av int32
	var aw, bJ, bK, ax, bL, h, ay, az, aA, bM, bN, i, bO, bP, bQ, aB int32
	var bR, bS, aC, aD, e, aE, aF, aG, bT, bU, bV, bW, aH, aI, aJ, bX int32
	var bY, bZ, p, b0, b1, b2, b3, b4, aK, b5, b6, b7, b8, b9, aL, ca int32
	var cb, aM, C, K, cc, cd, aN, aO, aP, aQ, aR, D, aS, aT, aU, aV int32
	var L, aW, aX, E, s, ce, cf, g, aY, aZ, a0, cg, ch, ci, cj, a1 int32
	var a2, a3, ck, cl, cm, cn, t, l, a4, a5, a6, co, cp, N, a7, F int32
	var a8, a9, u, ba, bb, bc, bd, be, cq, cr, j, cs, ct, bf, bg, bh int32
	var bi, cu, cv, cw, cx int32
	var cy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bp, bI, bN, bU, bY, b4, b9, ce, cf, ch, cl, cr, cv
	bj = m.G0
	d = bj - 64
	m.G0 = d
	if -1 < l2 {
		goto u
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
j:
	if c == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bp = base.B2i32(l3 == -1)
	if l3 == -1 {
		goto v
	}
	x = 0
	I = H - l3
w:
	if I <= x {
		goto k
	}
	aa = I - x
	y = x << 2
	z = 0
x:
	br = *(*int32)(unsafe.Add(a, uint32(l4+y)))
	if br != 1 {
		af = z
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+y+16)))
	ab = Fn2334(m, bt)
	a = m.M
	if ab != 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[49]))
	if ae != 0 {
		bi = ae
		goto m
	}
n:
	cw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+24)))
	m.T0[cx].(func(*base.Module, int32))(m, c)
	a = m.M
d:
	m.G0 = d + 64
	return
u:
	O = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if w == O {
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = bl + -1
	Fn2386(m, w)
	a = m.M
	f = w
A:
	if l2 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
C:
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	G = f + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = G
	Y = f + -4
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | bn&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l2
	Z = U + 3824
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	c = f
	goto j
o:
	c = T
	goto j
z:
	P = Fn4588(m, 19608672)
	a = m.M
	if P == 0 {
		T = O
		goto o
	}
	f = P
	goto A
B:
	Q = Fn2580(m, l2, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = Q
	if Q != 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto p
	}
	Fn2323(m, f)
	a = m.M
p:
	bm = Fn4493(m)
	a = m.M
	T = bm
	goto o
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	x = H
	I = bq + H
	goto w
m:
	cu = *(*int32)(unsafe.Add(a, _consts[50]))
	cv = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, cu)
	a = m.M
	goto n
k:
	A = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch k + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	J = k + -2
	am = 2
	by = *(*int32)(unsafe.Add(a, uint32(A+J<<(uint(am)%32))))
	bz = *(*int32)(unsafe.Add(a, uint32(A+k<<(uint(am)%32)+-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = by
	an = d + 32
	bA = m.G0
	o = bA - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = an
	ao = o + 12
	Fn3245(m, ao)
	a = m.M
	bB = Fn3325(m, ao, 16946472, an)
	a = m.M
	if -1 < bB {
		goto F
	}
	Fn3249(m, o+12)
	a = m.M
	b = 0
G:
	m.G0 = o + 48
	if b == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&2 != 0 {
		goto H
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	r = -1
e:
	if r != -1 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[49]))
	if au == 0 {
		j = b
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[50]))
	bI = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bH)
	a = m.M
	j = b
b:
	cs = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+24)))
	m.T0[ct].(func(*base.Module, int32))(m, j)
	a = m.M
a:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, _consts[49]))
	if bh == 0 {
		goto n
	}
	bi = bh
	goto m
l:
	ag = aa + -1
	if ag != 0 {
		aa = ag
		y = y + 4
		z = af
		goto x
	}
	goto k
y:
	bu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bu+z<<2))) = ab
	af = z + 1
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l5
	if l3 == -1 {
		goto J
	}
	a4 = 16870239
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	if k == 1 {
		goto L
	}
	a5 = 16835006
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5
	a6 = 0
	co = *(*int32)(unsafe.Add(a, _consts[17]))
	cp = m.G0
	N = cp - 16
	m.G0 = N
	a7 = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = d
	if F == a6 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto h
	}
	Fn2323(m, F)
	a = m.M
h:
	u = Fn3324(m, 16946485, d)
	a = m.M
	if u == 0 {
		goto i
	}
	Fn4458(m, l0, co, u)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto i
	}
	Fn2323(m, u)
	a = m.M
i:
	m.G0 = N + 16
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[49]))
	if be == 0 {
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, _consts[50]))
	cr = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, l, 1, cq)
	a = m.M
N:
	j = l
	goto b
f:
	if t == 0 {
		goto a
	}
	l = t
	goto g
E:
	cy = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cy
	ai = 48
	aj = d + ai
	bv = m.G0
	n = bv - ai
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aj
	ak = n + 12
	Fn3245(m, ak)
	a = m.M
	bw = Fn3325(m, ak, 16946462, aj)
	a = m.M
	if -1 < bw {
		goto O
	}
	Fn3249(m, n+12)
	a = m.M
	al = 0
P:
	m.G0 = n + 48
	t = al
	goto f
D:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		l = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
	l = B
	goto g
O:
	bx = Fn3264(m, n+12)
	a = m.M
	al = bx
	goto P
F:
	bC = Fn3264(m, o+12)
	a = m.M
	b = bC
	goto G
I:
	av = 17032464
	aw = Fn9540(m, av)
	a = m.M
	if -1 < aw {
		goto Q
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bK, 16876201)
	a = m.M
	h = bJ
R:
	if h != 0 {
		goto S
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[49]))
	if aA == 0 {
		j = b
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, _consts[50]))
	bN = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bM)
	a = m.M
	j = b
	goto b
H:
	if c != 0 {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	q = Fn1703(m, c, 0, bF)
	a = m.M
	if q != 0 {
		goto U
	}
	r = -1
	goto e
q:
	r = ap
	goto e
T:
	bG = Fn1708(m, c, J, k, 0)
	a = m.M
	r = bG
	goto e
U:
	ap = Fn1708(m, c, J, k, q)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto q
	}
	Fn2323(m, q)
	a = m.M
	r = ap
	goto e
S:
	i = Fn594(m, c, 16903895)
	a = m.M
	if i != 0 {
		goto V
	}
	e = 0
W:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, _consts[49]))
	if aG == 0 {
		goto X
	}
	bT = *(*int32)(unsafe.Add(a, _consts[50]))
	bU = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, h, 1, bT)
	a = m.M
X:
	bV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+24)))
	m.T0[bW].(func(*base.Module, int32))(m, h)
	a = m.M
r:
	if e != 0 {
		goto Y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[49]))
	if aJ == 0 {
		j = b
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, _consts[50]))
	bY = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bX)
	a = m.M
	j = b
	goto b
Q:
	ax = 0
	bL = Fn3308(m, av, aw, 1, ax, ax)
	a = m.M
	h = bL
	goto R
V:
	bO = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+87))))
	if bP&2 == 0 {
		goto Z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aB = bQ
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bS = Fn3437(m, h, aB, bR)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto s
	}
	Fn2323(m, i)
	a = m.M
s:
	e = bS
	goto W
Z:
	aB = i + 16
	goto aa
Y:
	bZ = m.G0
	p = bZ - 32
	m.G0 = p
	b0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+87))))
	if b1&16 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[17]))
	b4 = Fn4454(m, b3, 16951421, p)
	a = m.M
	g = b2
c:
	m.G0 = p + 32
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a0 == 0 {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, _consts[50]))
	ch = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, 1, cg)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+24)))
	m.T0[cj].(func(*base.Module, int32))(m, e)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		t = g
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		t = g
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a3 == 0 {
		goto ad
	}
	ck = *(*int32)(unsafe.Add(a, _consts[50]))
	cl = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, ck)
	a = m.M
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+24)))
	m.T0[cn].(func(*base.Module, int32))(m, b)
	a = m.M
	t = g
	goto f
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+87))))
	if b5&16 == 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(aK+12)))
		*(*int32)(unsafe.Add(a, uint32(p)+16)) = b6
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[17]))
		b9 = Fn4454(m, b8, 16835249, p+16)
		a = m.M
		g = b7
		goto c
	}
	aL = 19697544
	if e == aL {
		ca = Fn3336(m, b)
		a = m.M
		g = ca
		goto c
	}
	if b == aL {
		cb = Fn3336(m, e)
		a = m.M
		g = cb
		goto c
	}
	aM = 8
	C = *(*int32)(unsafe.Add(a, uint32(e+aM)))
	K = *(*int32)(unsafe.Add(a, uint32(b+aM)))
	if !(C <= K^2147483647) {
		cc = 0
		cd = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, cd, 16800623)
		a = m.M
		g = cc
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aN&64 != 0 {
		D = 127
		goto ae
	}
	aO = 2
	aP = int32(uint32(aN)>>(uint(aO)%32)) & 7
	if aP == aO {
		goto af
	}
	aQ = 1114111
ag:
	if aP == 1 {
		goto ah
	}
	aR = aQ
ai:
	D = aR
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aS&64 != 0 {
		aX = D
		goto aj
	}
	aT = 2
	aU = int32(uint32(aS)>>(uint(aT)%32)) & 7
	if aU == aT {
		goto ak
	}
	aV = 1114111
al:
	if aU == 1 {
		goto am
	}
	L = aV
an:
	if uint32(L) < uint32(D) {
		goto ao
	}
	aW = L
ap:
	aX = aW
aj:
	E = Fn3297(m, K+C, aX)
	a = m.M
	if E != 0 {
		goto aq
	}
	g = 0
	goto c
af:
	aQ = 65535
	goto ag
ah:
	aR = 255
	goto ai
ak:
	aV = 65535
	goto al
am:
	L = 255
	goto an
ao:
	aW = D
	goto ap
aq:
	s = 0
	ce = Fn3298(m, E, s, e, s, C, s)
	a = m.M
	cf = Fn3298(m, E, C, b, s, K, s)
	a = m.M
	g = E
	goto c
J:
	a4 = 16779975
	goto K
L:
	a5 = 17038680
	goto M
}
func Fn4132(m *base.Module, l0 int32) int32 {
	a := m.M
	var bG, bH, b, R, E, S, T, av, aw, ax, U, ay, bI, az, V, W int32
	var bJ, bK, bL, aA, aB, aC, F, X, aD, Y, Z, bM, k, f, bN, bO int32
	var bP, bQ, bR, bS, aE, u, aF, aG, aa, aH, aI, aJ, ab, aK, ac, aL int32
	var aM, o, v, bT, G, H, ad, ae, l, w, af, aN, bU, aO, bV, aP int32
	var bW, aQ, bX, aR, bY, aS, bZ, x, b0, b1, p, b2, I, b3, J, b4 int32
	var K, b5, ag, q, aT, aU, aV, aW, ah, aX, aY, aZ, ai, a0, a1, b6 int32
	var y, a2, a3, a4, aj, a5, ak, b7, h, z, a6, b8, b9, ca, i, cb int32
	var a7, a8, cc, cd, g, al, a9, ba, bb, bc, bd, ce, be, L, c, am int32
	var an, ao, n, A, ap, bf, cf, bg, cg, bh, ch, bi, ci, bj, cj, bk int32
	var ck, d, cl, cm, cn, co, bl, cp, r, cq, N, cr, O, cs, P, ct int32
	var aq, s, bm, bn, bo, bp, ar, bq, br, bs, as, bt, bu, cu, B, bv int32
	var bw, cv, cw, cx, cy, cz, cA, C, cB, cC, cD, cE, cF, cG, cH, cI int32
	var bx, cJ, cK, cL, cM, cN, cO, cP, cQ, D, cR, cS, by, cT, cU, cV int32
	var bz, bA, bB, at, cW, e, Q, cX, cY, cZ, t, au, bC, bD, bE, bF int32
	var j int32
	_, _, _, _, _, _, _ = bL, bO, bS, cp, cx, cL, cR
	bG = 0
	bH = m.G0
	b = bH - 304
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, _consts[51]))
	if R == E {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(R+172)))
	if S != 0 {
		goto r
	}
	T = R
s:
	if T != E {
		goto t
	}
	W = 1
k:
	if W != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[17]))
	bL = Fn4454(m, bK, 16872883, b+16)
	a = m.M
	j = bJ
a:
	m.G0 = b + 304
	return j
j:
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[52])))
	if aB != 0 {
		F = aB
		goto u
	}
	aC = Fn937(m, 16967123, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[52]))) = aC
	F = aC
u:
	if F == 0 {
		j = bG
		goto a
	}
	X = 0
	aD = b + 300
	Y = b + 296
	Z = b + 292
	bM = m.G0
	k = bM - 32
	m.G0 = k
	f = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if f != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16799253
	bN = *(*int32)(unsafe.Add(a, _consts[17]))
	bO = Fn4454(m, bN, 16793923, k)
	a = m.M
	o = -1
b:
	m.G0 = k + 32
	if o < 0 {
		j = X
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bT <= v {
		h = 0
		z = v
		goto l
	}
	G = 0
	H = v
	ad = v << 1
	ae = v << 2
w:
	l = *(*int32)(unsafe.Add(a, uint32(b)+300))
	w = *(*int32)(unsafe.Add(a, uint32(l+16)))
	af = w & 32
	switch int32(uint32(w)>>2)&7 + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if af == 0 {
		goto z
	}
	if w&64 != 0 {
		goto A
	}
	aR = 28
B:
	aS = l + aR
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(aS+ae)))
	x = bZ
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, b+32, 256, 1)
	a = m.M
	if b1 == 0 {
		goto D
	}
	p = b + 32
	if p&3 == 0 {
		q = p
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b2 != 0 {
		goto E
	}
	a2 = p - p
F:
	aj = a2 + 4
G:
	if aj^2147483647 < G {
		h = G
		z = H
		goto l
	}
	a5 = aj + G
	ak = H + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ak < b7 {
		G = a5
		H = ak
		ad = ad + 2
		ae = ae + 4
		goto w
	}
	h = a5
	z = ak
l:
	if h != 0 {
		goto H
	}
	g = 19697544
g:
	if g != 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+300))
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a9 {
		j = 0
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ba
	bb = 0
	if ba != 0 {
		j = bb
		goto a
	}
	bE = al
	bF = bb
J:
	Fn2323(m, bE)
	a = m.M
	j = bF
	goto a
h:
	W = V
	goto k
r:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if ax < 1 {
		V = aw
		goto h
	}
	U = S + 16
	ay = ax
K:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if bI == E {
		goto L
	}
	az = ay + -1
	if az == 0 {
		V = aw
		goto h
	}
	U = U + 4
	ay = az
	goto K
M:
	V = base.B2i32(E == 19638760)
	goto h
t:
	av = *(*int32)(unsafe.Add(a, uint32(T+128)))
	if av != 0 {
		T = av
		goto s
	}
	goto M
L:
	W = 1
	goto k
v:
	bP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+84)))
	if bQ&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = 16878777
		bR = *(*int32)(unsafe.Add(a, _consts[17]))
		bS = Fn4454(m, bR, 16834694, k+16)
		a = m.M
		o = -1
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
N:
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if Y|X == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aG = 0
	if aG < aF {
		goto O
	}
	aa = aG
P:
	if aa < u {
		goto Q
	}
	aH = u - base.B2i32(u != 0)
R:
	if Y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH
n:
	if Z|X == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aJ = 1
	if aJ < aI {
		goto S
	}
	ab = aJ
T:
	if ab < u {
		goto U
	}
	aK = u
V:
	if Z == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aK
o:
	if aD == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = f
	o = 0
	goto b
O:
	aa = aF
	goto P
Q:
	aH = aa
	goto R
S:
	ab = aI
	goto T
U:
	aK = ab
	goto V
W:
	ac = 0
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		o = ac
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		o = ac
		goto b
	}
	Fn2323(m, f)
	a = m.M
	o = ac
	goto b
y:
	if af == 0 {
		goto X
	}
	if w&64 != 0 {
		goto Y
	}
	aP = 28
Z:
	aQ = l + aP
aa:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+ad))))
	x = bX
	goto m
x:
	if af == 0 {
		goto ab
	}
	if w&64 != 0 {
		goto ac
	}
	aN = 28
ad:
	aO = l + aN
ae:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aO+H))))
	x = bV
	goto m
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aO = bU
	goto ae
ac:
	aN = 20
	goto ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aQ = bW
	goto aa
Y:
	aP = 20
	goto Z
z:
	bY = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aS = bY
	goto C
A:
	aR = 20
	goto B
D:
	if 255 < uint32(x) {
		goto af
	}
	a3 = 4
ag:
	if 65535 < uint32(x) {
		goto ah
	}
	a4 = a3
ai:
	aj = a4
	goto G
d:
	a2 = y - p
	goto F
c:
	aT = q + -5
	aU = q + -4
aj:
	aV = 4
	aW = aT + aV
	ah = aU + aV
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	aY = -2139062144
	if (16843008-aX|aX)&aY == aY {
		aT = aW
		aU = ah
		goto aj
	}
	aZ = aW
	ai = ah
ak:
	a0 = 1
	a1 = aZ + a0
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if b6 != 0 {
		aZ = a1
		ai = ai + a0
		goto ak
	}
	y = a1
	goto d
E:
	I = b + 33
	if I&3 == 0 {
		q = I
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if b3 == 0 {
		y = I
		goto d
	}
	J = b + 34
	if J&3 == 0 {
		q = J
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b4 == 0 {
		y = J
		goto d
	}
	K = b + 35
	if K&3 == 0 {
		q = K
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b5 == 0 {
		y = K
		goto d
	}
	ag = b + 36
	if ag&3 != 0 {
		y = ag
		goto d
	}
	q = ag
	goto c
af:
	a3 = 6
	goto ag
ah:
	a4 = 10
	goto ai
I:
	bc = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if bc&32 == 0 {
		goto al
	}
	if bc&64 != 0 {
		goto am
	}
	bd = 28
an:
	be = g + bd
ao:
	L = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if z <= L {
		goto ap
	}
	c = be
	am = L
	an = L << 1
	ao = L << 2
aq:
	n = *(*int32)(unsafe.Add(a, uint32(b)+300))
	A = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ap = A & 32
	switch int32(uint32(A)>>2)&7 + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	if ap == 0 {
		goto at
	}
	if A&64 != 0 {
		goto au
	}
	bj = 28
av:
	bk = n + bj
aw:
	ck = *(*int32)(unsafe.Add(a, uint32(bk+ao)))
	d = ck
p:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b+32, 256, 1)
	a = m.M
	cn = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cn)
	if cm == 0 {
		goto ax
	}
	co = 31566
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(co)
	bl = c + 3
	cp = Fn9535(m, bl, b+32)
	a = m.M
	r = b + 32
	if r&3 == 0 {
		s = r
		goto e
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cq != 0 {
		goto ay
	}
	bv = r - r
az:
	bw = bl + bv
	cv = 125
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cv)
	bz = bw + 1
aA:
	bA = am + 1
	if z != bA {
		c = bz
		am = bA
		an = an + 2
		ao = ao + 4
		goto aq
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bB = 17010674
	at = 0
	cW = m.G0
	e = cW - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bB
	Q = Fn5126(m, bB, at)
	a = m.M
	if Q < at {
		t = at
		goto i
	}
	if Q != 0 {
		goto aB
	}
	t = 19619644
i:
	m.G0 = e + 16
	au = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		j = t
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bD
	if bD != 0 {
		j = t
		goto a
	}
	bE = au
	bF = t
	goto J
H:
	a6 = 1
	if !(-1 < h) {
		b8 = 0
		b9 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, b9, 16782917)
		a = m.M
		g = b8
		goto g
	}
	if !(uint32(h) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(a6))%32)))) {
		ca = Fn4493(m)
		a = m.M
		g = ca
		goto g
	}
	i = Fn2589(m, 20+a6*(h+1))
	a = m.M
	if i == 0 {
		cb = Fn4493(m)
		a = m.M
		g = cb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19646544
	a7 = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = a7 + 1
aC:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = h
	a8 = i + 16
	cc = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cc&-256 | 4 | 64 | 32
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(i+20+h))) = uint8(cd)
	g = i
	goto g
al:
	ce = *(*int32)(unsafe.Add(a, uint32(g+28)))
	be = ce
	goto ao
am:
	bd = 20
	goto an
as:
	if ap == 0 {
		goto aD
	}
	if A&64 != 0 {
		goto aE
	}
	bh = 28
aF:
	bi = n + bh
aG:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(bi+an))))
	d = ci
	goto p
ar:
	if ap == 0 {
		goto aH
	}
	if A&64 != 0 {
		goto aI
	}
	bf = 28
aJ:
	bg = n + bf
aK:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bg+am))))
	d = cg
	goto p
aH:
	cf = *(*int32)(unsafe.Add(a, uint32(n+28)))
	bg = cf
	goto aK
aI:
	bf = 20
	goto aJ
aD:
	ch = *(*int32)(unsafe.Add(a, uint32(n+28)))
	bi = ch
	goto aG
aE:
	bh = 20
	goto aF
at:
	cj = *(*int32)(unsafe.Add(a, uint32(n+28)))
	bk = cj
	goto aw
au:
	bj = 20
	goto av
ax:
	if uint32(d) < 65536 {
		goto aL
	}
	cw = 85
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(cw)
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[53]))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(d)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, _consts[53]))
	C = 15
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(d)>>24)&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, _consts[53]))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(d)>>20)&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, _consts[53]))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(d)>>16)&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(cF)
	cG = *(*int32)(unsafe.Add(a, _consts[53]))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(d)>>12)&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(cH)
	cI = *(*int32)(unsafe.Add(a, _consts[53]))
	bx = 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(d)>>(uint(bx)%32))&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(cJ)
	D = c + bx
q:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[53]))
	by = 15
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(d)>>4)&by))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, _consts[53]))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+d&by))))
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(cV)
	bz = D + 2
	goto aA
f:
	bv = B - r
	goto az
e:
	bm = s + -5
	bn = s + -4
aM:
	bo = 4
	bp = bm + bo
	ar = bn + bo
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	br = -2139062144
	if (16843008-bq|bq)&br == br {
		bm = bp
		bn = ar
		goto aM
	}
	bs = bp
	as = ar
aN:
	bt = 1
	bu = bs + bt
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cu != 0 {
		bs = bu
		as = as + bt
		goto aN
	}
	B = bu
	goto f
ay:
	N = b + 33
	if N&3 == 0 {
		s = N
		goto e
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cr == 0 {
		B = N
		goto f
	}
	O = b + 34
	if O&3 == 0 {
		s = O
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cs == 0 {
		B = O
		goto f
	}
	P = b + 35
	if P&3 == 0 {
		s = P
		goto e
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ct == 0 {
		B = P
		goto f
	}
	aq = b + 36
	if aq&3 != 0 {
		B = aq
		goto f
	}
	s = aq
	goto e
aL:
	if !(uint32(d) < 256) {
		cK = 117
		*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(cK)
		cL = 0
		cM = *(*int32)(unsafe.Add(a, _consts[53]))
		cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(d)>>12)))))
		*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(cN)
		cO = *(*int32)(unsafe.Add(a, _consts[53]))
		cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(d)>>8)&15))))
		*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(cP)
		D = c + 4
		goto q
	}
	cQ = 120
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(cQ)
	D = c + 2
	goto q
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cX
	if Q == 1 {
		cY = Fn5127(m, e+8, e+4)
		a = m.M
		t = cY
		goto i
	}
	cZ = Fn5128(m, e+8, e+4, 0, Q)
	a = m.M
	t = cZ
	goto i
}
func Fn4542(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, b0, c, t, an, b1, ao, p, ap, b2, aq, b3, b4, ar, as, b5 int32
	var at, b, b6, b7, j, b8, b9, S, au, u, ca, q, av, aw, ax, d int32
	var ay, e, T, az, U, aA, aB, aC, v, aD, aE, cb, cc, aF, aG, aH int32
	var w, g, cd, f, aI, V, aJ, aK, W, aL, aM, ce, k, cf, cg, ch int32
	var ci, cj, ck, X, aN, cl, aO, Y, cm, cn, aP, aQ, co, l, aR, aS int32
	var aT, aU, cp, aV, cq, aW, cr, cs, aX, x, Z, aY, y, aZ, ct, aa int32
	var cu, r, a0, a1, a2, cv, a3, cw, z, a4, ab, a5, cx, A, cy, a6 int32
	var B, a7, C, D, cz, E, a8, cA, ac, h, a9, ba, bb, bc, bd, cB int32
	var ad, be, cC, bf, ae, cD, cE, bg, bh, cF, n, bi, bj, bk, bl, cG int32
	var bm, cH, bn, cI, cJ, bo, F, cK, G, cL, cM, bp, cN, cO, cP, bq int32
	var cQ, af, br, cR, bs, ag, cS, cT, bt, bu, cU, o, bv, bw, bx, by int32
	var cV, bz, cW, bA, cX, cY, bB, H, ah, bC, I, bD, cZ, ai, c0, s int32
	var bE, bF, bG, c1, bH, c2, J, bI, aj, bJ, c3, K, c4, bK, L, bL int32
	var N, O, c5, P, bM, c6, ak, i, bN, bO, bP, bQ, al, bR, c7, bS int32
	var bT, bU, bV, c8, c9, bW, Q, bX, bY, am int32
	var bZ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = b7, b9, cs, cw, cy, cz, cJ, cY, c2, c4, c5, c9
	R = 0
	b0 = m.G0
	c = b0 - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if t == R {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if an < 1 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ao = an
	p = b1
w:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ap+-263) < 3 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ap<<3)+uint32(_consts[54])))
	if b2&8 == 0 {
		goto y
	}
x:
	aq = p + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b4 = *(*int32)(unsafe.Add(a, uint32(t+b3<<2)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = b4
y:
	ar = p + 24
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as < 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t+as<<2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = b5
z:
	at = ao + -1
	if at != 0 {
		ao = at
		p = p + 44
		goto w
	}
v:
	Fn2582(m, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 0
u:
	b = Fn2579(m, 16)
	a = m.M
	if b != 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	b7 = Fn1228(m, b6)
	a = m.M
	am = R
l:
	m.G0 = c + 16
	return am
A:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	j = Fn2580(m, 1, 56)
	a = m.M
	if j != 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	b9 = Fn1228(m, b8)
	a = m.M
m:
	Fn2582(m, b)
	a = m.M
	am = R
	goto l
B:
	S = -1
	au = 4
	*(*int32)(unsafe.Add(a, uint32(j+au))) = S
	*(*int32)(unsafe.Add(a, uint32(b+12))) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	u = b + au
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if q < 1 {
		goto C
	}
	av = q & 7
	aw = 8
	ax = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	if uint32(q) < uint32(aw) {
		az = 0
		goto D
	}
	d = ax
	ay = 0
E:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d+344))) = e
	*(*int32)(unsafe.Add(a, uint32(d+300))) = e
	*(*int32)(unsafe.Add(a, uint32(d+256))) = e
	*(*int32)(unsafe.Add(a, uint32(d+212))) = e
	*(*int32)(unsafe.Add(a, uint32(d+168))) = e
	*(*int32)(unsafe.Add(a, uint32(d+124))) = e
	*(*int32)(unsafe.Add(a, uint32(d+80))) = e
	*(*int32)(unsafe.Add(a, uint32(d+36))) = e
	T = ay + 8
	if q&2147483640 != T {
		d = d + 352
		ay = T
		goto E
	}
	if av == 0 {
		goto F
	}
	az = T
D:
	U = az*44 + ax + 36
	aA = av
G:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	aB = aA + -1
	if aB != 0 {
		U = U + 44
		aA = aB
		goto G
	}
F:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = aC
	aD = q
H:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aE+-263) < 3 {
		goto I
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aE<<3)+uint32(_consts[54])))
	if cb&8 == 0 {
		goto J
	}
I:
	cc = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(aC+cc*44+36))) = 1
J:
	aF = aD + -1
	if aF != 0 {
		v = v + 44
		aD = aF
		goto H
	}
	aG = l0 + 36
	aH = 0
	w = aH
	g = aH
K:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = cd + w*44
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI != 256 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(aG)))
	if V != 0 {
		goto M
	}
	al = -1 + g
n:
	bR = w + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bR < c7 {
		w = bR
		g = al
		goto K
	}
C:
	bS = u
	bT = S
N:
	bU = bT + 1
	bV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bV != 0 {
		bS = bV
		bT = bU
		goto N
	}
	if 1073741824 <= uint32(bU) {
		goto O
	}
	am = b
	goto l
a:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if bW == 0 {
		goto m
	}
	Q = bW
P:
	bX = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if bX == 0 {
		goto Q
	}
	Fn2582(m, bX)
	a = m.M
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	Fn2582(m, Q)
	a = m.M
	if bY != 0 {
		Q = bY
		goto P
	}
	goto m
L:
	cB = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if cB == 0 {
		G = aI
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = w + g
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	be = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	if be < 1 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	bf = cC + be<<5 + -32
	if bf == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bf)))
	cD = *(*int32)(unsafe.Add(a, uint32(ae<<3)+uint32(_consts[54])))
	if cD&8 != 0 {
		goto b
	}
	if uint32(ae+-103) < 2 {
		goto b
	}
	if ae == 33 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cE != -1 {
		goto b
	}
	F = 0
g:
	if F < 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	G = cK
R:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[54]))))
	cM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bp = 20
	cN = *(*int32)(unsafe.Add(a, uint32(f+bp)))
	cO = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bq = 8
	cQ = *(*int32)(unsafe.Add(a, uint32(f+bq)))
	af = *(*int32)(unsafe.Add(a, uint32(b+bq)))
	br = *(*int32)(unsafe.Add(a, uint32(af+bp)))
	if br < 1 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af+12)))
	bs = cR + br<<5 + -32
	if bs == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	cS = *(*int32)(unsafe.Add(a, uint32(ag<<3)+uint32(_consts[54])))
	if cS&8 != 0 {
		goto c
	}
	if uint32(ag+-103) < 2 {
		goto c
	}
	if ag == 33 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cT != -1 {
		goto c
	}
	H = 0
h:
	if H == -1 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 68719476768
	bC = ah + 12
	I = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	bD = ah + 24
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cZ
	ai = ah + 20
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	s = c0 + 1
	if I != 0 {
		goto S
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if s < bE {
		goto T
	}
	bF = s
U:
	bG = bF + bE
	c1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bH = Fn2580(m, bG, c1)
	a = m.M
	if bH != 0 {
		N = bH
		O = bG
		goto e
	}
	c2 = Fn4493(m)
	a = m.M
	P = -1
i:
	if P == -1 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bM
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c6
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 1
	if ak < 0 {
		goto a
	}
	i = bM + ak<<5
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i+20))) = cN
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cO
	*(*int32)(unsafe.Add(a, uint32(i+12))) = cP
	bN = 8
	*(*int32)(unsafe.Add(a, uint32(i+bN))) = cQ
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(i+28))) = bO
	if int32(uint32(cL&bN)>>3) != 0 {
		goto V
	}
	bP = bO
W:
	if uint32(G+-263) < 3 {
		goto X
	}
	bQ = bP
Y:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = bQ + cM
	al = g
	goto n
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if aJ < 1 {
		bd = aJ
		goto Z
	}
	aK = V
	W = 8
	aL = 0
aa:
	aM = 8
	ce = *(*int32)(unsafe.Add(a, uint32(aK+aM)))
	k = ce + W
	cf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	cj = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	ck = *(*int32)(unsafe.Add(a, uint32(k+-8)))
	X = *(*int32)(unsafe.Add(a, uint32(b+aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(X+20)))
	if aN < 1 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X+12)))
	aO = cl + aN<<5 + -32
	if aO == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aO)))
	cm = *(*int32)(unsafe.Add(a, uint32(Y<<3)+uint32(_consts[54])))
	if cm&8 != 0 {
		goto d
	}
	if uint32(Y+-103) < 2 {
		goto d
	}
	if Y == 33 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cn != -1 {
		goto d
	}
	x = 0
j:
	if x == -1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 68719476768
	aY = Z + 12
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	aZ = Z + 24
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ct
	aa = Z + 20
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = cu + 1
	if y != 0 {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if r < a0 {
		goto ac
	}
	a1 = r
ad:
	a2 = a1 + a0
	cv = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a3 = Fn2580(m, a2, cv)
	a = m.M
	if a3 != 0 {
		C = a3
		D = a2
		goto f
	}
	cw = Fn4493(m)
	a = m.M
	E = -1
k:
	if E == -1 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a8
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cA
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 1
	if ac < 0 {
		goto a
	}
	h = a8 + ac<<5
	*(*int32)(unsafe.Add(a, uint32(h+20))) = cf
	a9 = 16
	*(*int32)(unsafe.Add(a, uint32(h+a9))) = cg
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ch
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ci
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	*(*int32)(unsafe.Add(a, uint32(h+4))) = cj
	*(*int32)(unsafe.Add(a, uint32(h+28))) = 0
	ba = aL + 1
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+a9)))
	if ba < bc {
		aK = bb
		W = W + 44
		aL = ba
		goto aa
	}
	bd = bc
Z:
	al = bd + -1 + g
	goto n
r:
	x = aX
	goto j
d:
	l = Fn2580(m, 1, 56)
	a = m.M
	if l == 0 {
		goto ae
	}
	aR = 4
	aS = l + aR
	aT = -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = b + 12
	cp = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cp
	aV = b + aR
	cq = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	*(*int32)(unsafe.Add(a, uint32(aV))) = l
	aW = b + 8
	cr = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = l
	*(*int32)(unsafe.Add(a, uint32(cr+16))) = l
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	x = 0
	goto j
q:
	aP = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aP == -1 {
		aX = 0
		goto r
	}
	aQ = X + 4
	co = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if co != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	x = 0
	goto j
ae:
	cs = Fn4493(m)
	a = m.M
	aX = -1
	goto r
af:
	cz = Fn4493(m)
	a = m.M
	E = -1
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c+4))) = D
	E = 0
	goto k
ab:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if r < z {
		C = y
		D = z
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ab = a4 * z
	a5 = z << 1
	if r < a5 {
		A = a5
		goto ag
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = cx + r
ag:
	if -1 < ab {
		goto ah
	}
	cy = Fn4493(m)
	a = m.M
	E = -1
	goto k
ac:
	a1 = 0
	goto ad
ah:
	a6 = A * a4
	B = Fn2581(m, y, a6)
	a = m.M
	if B == 0 {
		goto af
	}
	a7 = a6 - ab
	if a7 == 0 {
		C = B
		D = A
		goto f
	}
	base.MemoryFill(m, B+ab, int32(0), a7)
	C = B
	D = A
	goto f
s:
	F = bo
	goto g
b:
	n = Fn2580(m, 1, 56)
	a = m.M
	if n == 0 {
		goto ai
	}
	bi = 4
	bj = n + bi
	bk = -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = b + 12
	cG = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cG
	bm = b + bi
	cH = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	*(*int32)(unsafe.Add(a, uint32(bm))) = n
	bn = b + 8
	cI = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = n
	*(*int32)(unsafe.Add(a, uint32(cI+16))) = n
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	F = 0
	goto g
o:
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bg == -1 {
		bo = 0
		goto s
	}
	bh = ad + 4
	cF = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cF != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	F = 0
	goto g
ai:
	cJ = Fn4493(m)
	a = m.M
	bo = -1
	goto s
t:
	H = bB
	goto h
c:
	o = Fn2580(m, 1, 56)
	a = m.M
	if o == 0 {
		goto aj
	}
	bv = 4
	bw = o + bv
	bx = -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	by = b + 12
	cV = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = cV
	bz = b + bv
	cW = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	*(*int32)(unsafe.Add(a, uint32(bz))) = o
	bA = b + 8
	cX = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = o
	*(*int32)(unsafe.Add(a, uint32(cX+16))) = o
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	H = 0
	goto h
p:
	bt = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bt == -1 {
		bB = 0
		goto t
	}
	bu = af + 4
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cU != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	H = 0
	goto h
aj:
	cY = Fn4493(m)
	a = m.M
	bB = -1
	goto t
ak:
	c5 = Fn4493(m)
	a = m.M
	P = -1
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(c+4))) = O
	P = 0
	goto i
S:
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if s < J {
		N = I
		O = J
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aj = bI * J
	bJ = J << 1
	if s < bJ {
		K = bJ
		goto al
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	K = c3 + s
al:
	if -1 < aj {
		goto am
	}
	c4 = Fn4493(m)
	a = m.M
	P = -1
	goto i
T:
	bF = 0
	goto U
am:
	bK = K * bI
	L = Fn2581(m, I, bK)
	a = m.M
	if L == 0 {
		goto ak
	}
	bL = bK - aj
	if bL == 0 {
		N = L
		O = K
		goto e
	}
	base.MemoryFill(m, L+aj, int32(0), bL)
	N = L
	O = K
	goto e
V:
	bP = g
	goto W
X:
	bQ = g
	goto Y
O:
	c8 = *(*int32)(unsafe.Add(a, _consts[2]))
	c9 = Fn1228(m, c8)
	a = m.M
	goto a
	goto a
}
func Fn4801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, b, aY, dq, dr, u, aZ, a0, P, ds, a1, an, ao, a2, a3, a4 int32
	var ap, a5, dt, a6, aq, ar, du, dv, v, a7, a8, as, at, dw, e, au int32
	var dx, dy, dz, a9, ba, j, dA, bb, bc, dB, bd, dC, be, bf, dD, bg int32
	var bh, bi, dE, w, bj, bk, bl, Q, R, av, dF, bm, bn, aw, ax, dG int32
	var f, ay, dH, dI, dJ, bo, bp, k, dK, bq, br, dL, bs, dM, bt, bu int32
	var dN, bv, bw, bx, dO, x, by, bz, bA, S, T, az, bB, dP, dQ, dR int32
	var dS, y, bC, bD, aA, z, dT, bE, bF, bG, bH, A, aB, dU, bI, bJ int32
	var U, bK, bL, V, bM, bN, bO, aC, aD, dV, dW, dX, dY, B, bP, bQ int32
	var bR, C, aE, dZ, bS, bT, W, bU, bV, X, bW, bX, bY, aF, aG, d0 int32
	var g, aH, d1, d2, d3, bZ, b0, l, d4, b1, b2, d5, b3, d6, b4, b5 int32
	var d7, b6, b7, b8, d8, D, b9, ca, cb, Y, Z, aI, cc, d9, ea, E int32
	var cd, ce, eb, ec, ed, ee, F, cf, cg, aJ, ef, eg, eh, aK, aa, aL int32
	var h, ch, ci, cj, aM, ck, aN, cl, cm, ei, cn, co, cp, cq, n, o int32
	var G, ab, ej, aO, ek, el, cr, H, ac, em, cs, ct, cu, cv, cw, p int32
	var cx, cy, en, cz, cA, cB, eo, cC, ep, ad, i, aP, cD, cE, eq, aQ int32
	var cF, I, ae, aR, aS, cG, cH, cI, aT, cJ, aU, cK, cL, er, cM, cN int32
	var cO, cP, af, es, et, J, cQ, cR, cS, K, ag, cT, cU, q, r, ah int32
	var eu, aV, ev, ew, cV, L, ai, ex, cW, cX, cY, cZ, c0, s, c1, c2 int32
	var ey, c3, c4, c5, ez, c6, eA, aj, c, aW, c7, c8, eB, eC, t, c9 int32
	var eD, eE, ak, da, db, eF, eG, N, dc, dd, al, de, df, aX, am, dg int32
	var dh, di, dj, dk, eH, dl, eI, O, dm, dn, do, d int32
	_, _, _ = dD, dN, d7
	dp = m.G0
	b = dp - 16
	m.G0 = b
	if l3 < 1 {
		goto U
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	if l2 != 0 {
		goto V
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[55]))
	u = Fn3310(m, 16812941)
	a = m.M
	if u == dq {
		goto d
	}
	Fn4458(m, l0, dr, u)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto d
	}
	Fn2323(m, u)
	a = m.M
d:
	aX = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am == aX {
		d = aX
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		d = aX
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	di = 0
	if dh != 0 {
		d = di
		goto b
	}
	dj = di
	dk = am
W:
	Fn2323(m, dk)
	a = m.M
	d = dj
b:
	m.G0 = b + 16
	return d
U:
	eH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if eH != 0 {
		goto X
	}
	dl = 0
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	O = Fn3310(m, 16898556)
	a = m.M
	if O == dl {
		goto i
	}
	Fn4458(m, l0, eI, O)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dm {
		goto i
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dn
	if dn != 0 {
		goto i
	}
	Fn2323(m, O)
	a = m.M
i:
	d = dl
	goto b
V:
	P = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if P == 19614240 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if ds&536870912 != 0 {
		goto j
	}
	a1 = 19614240
	an = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if an != 0 {
		goto Y
	}
	ao = P
Z:
	if ao != a1 {
		goto aa
	}
	ar = 1
E:
	if ar != 0 {
		goto j
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[17]))
	v = Fn3310(m, 16795207)
	a = m.M
	if v == du {
		goto a
	}
	Fn4458(m, l0, dv, v)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto a
	}
	Fn2323(m, v)
	a = m.M
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al == 0 {
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < de {
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = df
	if df != 0 {
		goto d
	}
	Fn2323(m, al)
	a = m.M
	goto d
j:
	as = 19702504
	at = b + 12
	dw = m.G0
	e = dw - 16
	m.G0 = e
	au = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if au == 19614240 {
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(au+84)))
	if dx&536870912 != 0 {
		goto k
	}
	dy = Fn2866(m, au, 19614240)
	a = m.M
	if dy != 0 {
		goto k
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	av = -1
F:
	m.G0 = e + 16
	if av < 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dF != 19619644 {
		goto ab
	}
	bm = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, _consts[20])) = bn
	if bn != 0 {
		goto G
	}
	Fn2323(m, 19619644)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
ab:
	aw = 19703684
	ax = b + 8
	dG = m.G0
	f = dG - 16
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ay == 19614240 {
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if dH&536870912 != 0 {
		goto l
	}
	dI = Fn2866(m, ay, 19614240)
	a = m.M
	if dI != 0 {
		goto l
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	az = -1
H:
	m.G0 = f + 16
	if az < 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bB == 0 {
		goto ac
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+87))))
	if dQ&16 != 0 {
		goto ad
	}
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[17]))
	y = Fn3310(m, 16878733)
	a = m.M
	if y == dR {
		goto m
	}
	Fn4458(m, l0, dS, y)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto m
	}
	Fn2323(m, y)
	a = m.M
m:
	goto a
n:
	ar = aq
	goto E
Y:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if a4 < 1 {
		aq = a3
		goto n
	}
	ap = an + 16
	a5 = a4
ae:
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dt == a1 {
		goto af
	}
	a6 = a5 + -1
	if a6 == 0 {
		aq = a3
		goto n
	}
	ap = ap + 4
	a5 = a6
	goto ae
ag:
	aq = 0
	goto n
aa:
	a2 = *(*int32)(unsafe.Add(a, uint32(ao+128)))
	if a2 != 0 {
		ao = a2
		goto Z
	}
	goto ag
af:
	ar = 1
	goto E
k:
	dz = *(*int32)(unsafe.Add(a, _consts[56]))
	if dz != 19646544 {
		goto ah
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[57]))
	if a9 != -1 {
		bi = a9
		goto I
	}
ah:
	ba = Fn2347(m, as)
	a = m.M
	if ba != -1 {
		bi = ba
		goto I
	}
	j = Fn4477(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bb = *(*int32)(unsafe.Add(a, _consts[17]))
	if dA == bb {
		goto ai
	}
	Fn4456(m, j)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	av = -1
	goto F
I:
	dE = Fn1934(m, l2, as, bi, e+12)
	a = m.M
	if dE != -3 {
		goto aj
	}
	Q = 0
	R = -1
p:
	*(*int32)(unsafe.Add(a, uint32(at))) = Q
	av = R
	goto F
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bc != 19614240 {
		goto ak
	}
	be = 17017318
	bf = bb
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	dD = Fn4454(m, bf, be, e)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto o
	}
	Fn2323(m, j)
	a = m.M
	goto o
ak:
	dB = Fn2866(m, bc, 19614240)
	a = m.M
	if dB != 0 {
		goto am
	}
	bd = 17017359
an:
	dC = *(*int32)(unsafe.Add(a, _consts[17]))
	be = bd
	bf = dC
	goto al
am:
	bd = 17017318
	goto an
aj:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == 0 {
		bj = 0
		Q = bj
		R = bj
		goto p
	}
	bk = 1
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		Q = w
		R = bk
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
	Q = w
	R = bk
	goto p
l:
	dJ = *(*int32)(unsafe.Add(a, _consts[58]))
	if dJ != 19646544 {
		goto ao
	}
	bo = *(*int32)(unsafe.Add(a, _consts[59]))
	if bo != -1 {
		bx = bo
		goto J
	}
ao:
	bp = Fn2347(m, aw)
	a = m.M
	if bp != -1 {
		bx = bp
		goto J
	}
	k = Fn4477(m)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bq = *(*int32)(unsafe.Add(a, _consts[17]))
	if dK == bq {
		goto ap
	}
	Fn4456(m, k)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	az = -1
	goto H
J:
	dO = Fn1934(m, l2, aw, bx, f+12)
	a = m.M
	if dO != -3 {
		goto aq
	}
	S = 0
	T = -1
r:
	*(*int32)(unsafe.Add(a, uint32(ax))) = S
	az = T
	goto H
ap:
	br = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if br != 19614240 {
		goto ar
	}
	bt = 17017318
	bu = bq
as:
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	dN = Fn4454(m, bu, bt, f)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto q
	}
	Fn2323(m, k)
	a = m.M
	goto q
ar:
	dL = Fn2866(m, br, 19614240)
	a = m.M
	if dL != 0 {
		goto at
	}
	bs = 17017359
au:
	dM = *(*int32)(unsafe.Add(a, _consts[17]))
	bt = bs
	bu = dM
	goto as
at:
	bs = 17017318
	goto au
aq:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == 0 {
		by = 0
		S = by
		T = by
		goto r
	}
	bz = 1
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		S = x
		T = bz
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bA + 1
	S = x
	T = bz
	goto r
K:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[60]))
	N = Fn3310(m, 16907163)
	a = m.M
	if N == eF {
		goto s
	}
	Fn4458(m, l0, eG, N)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dd
	if dd != 0 {
		goto s
	}
	Fn2323(m, N)
	a = m.M
s:
	goto a
c:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(eq+8)))
	if aQ == 0 {
		goto K
	}
	if l3 == 1 {
		K = aQ
		goto av
	}
	cF = l3 + -1
	I = aQ
aw:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if aS < I {
		aT = aS
		goto L
	}
	if I <= -1 {
		goto ax
	}
	aT = I
L:
	cJ = aT - aR
	if 1 <= cJ {
		goto ay
	}
	af = -1
az:
	switch af + 2 {
	case 0:
		goto a
	case 1:
		goto aA
	default:
	}
	cS = cF + -1
	if cS != 0 {
		cF = cS
		I = af
		goto aw
	}
	K = af
av:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag == 0 {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto t
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto t
	}
	Fn2323(m, ag)
	a = m.M
t:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if K < ah {
		goto aB
	}
	eu = Fn3457(m, r)
	a = m.M
	c = eu
e:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c7 {
		goto M
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c8
	if c8 != 0 {
		goto M
	}
	Fn2323(m, aW)
	a = m.M
M:
	if c == 0 {
		d = q
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if eB != 0 {
		goto aC
	}
	d = c
	goto b
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aC == 0 {
		goto N
	}
	if aC == 19619644 {
		goto N
	}
	aD = Fn2349(m, aC, 19718520)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	if aD == 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV+87))))
	if dW&16 != 0 {
		goto c
	}
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[17]))
	B = Fn3310(m, 16878497)
	a = m.M
	if B == dX {
		goto u
	}
	Fn4458(m, l0, dY, B)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto u
	}
	Fn2323(m, B)
	a = m.M
u:
	goto a
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA == 0 {
		goto c
	}
	if aA == 19619644 {
		goto c
	}
	z = Fn2349(m, aA, 19718520)
	a = m.M
	if z == 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bE = Fn2344(m, dT, z, 2)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bG
	if bG != 0 {
		goto O
	}
	Fn2323(m, z)
	a = m.M
O:
	if bE < 0 {
		goto a
	}
	if bE != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, _consts[61]))
	A = Fn3310(m, 16788567)
	a = m.M
	if A != 0 {
		goto aD
	}
	bO = -1
aE:
	if 0 <= bO {
		goto c
	}
	goto a
aD:
	aB = 0
	dU = *(*int32)(unsafe.Add(a, _consts[62]))
	if bH != 0 {
		goto aF
	}
	bI = dU
aG:
	bJ = 0
	U = Fn3700(m, A, bI, 1, bJ, bJ)
	a = m.M
	if U != 0 {
		goto aH
	}
	V = -1
v:
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto P
	}
	Fn2323(m, A)
	a = m.M
P:
	bO = V
	goto aE
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bK {
		V = aB
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bL
	if bL != 0 {
		V = aB
		goto v
	}
	Fn2323(m, U)
	a = m.M
	V = aB
	goto v
aF:
	bI = bH
	goto aG
N:
	bR = *(*int32)(unsafe.Add(a, _consts[63]))
	C = Fn3310(m, 16942615)
	a = m.M
	if C != 0 {
		goto aI
	}
	bY = -1
aJ:
	if bY < 0 {
		goto a
	}
	aF = 19702160
	aG = b + 12
	d0 = m.G0
	g = d0 - 16
	m.G0 = g
	aH = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aH == 19614240 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aH+84)))
	if d1&536870912 != 0 {
		goto w
	}
	d2 = Fn2866(m, aH, 19614240)
	a = m.M
	if d2 != 0 {
		goto w
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aI = -1
Q:
	m.G0 = g + 16
	if aI < 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cc != 0 {
		goto aK
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[55]))
	E = Fn3310(m, 16812941)
	a = m.M
	if E == d9 {
		goto x
	}
	Fn4458(m, l0, ea, E)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto x
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto x
	}
	Fn2323(m, E)
	a = m.M
x:
	goto a
aI:
	aE = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[62]))
	if bR != 0 {
		goto aL
	}
	bS = dZ
aM:
	bT = 0
	W = Fn3700(m, C, bS, 1, bT, bT)
	a = m.M
	if W != 0 {
		goto aN
	}
	X = -1
y:
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto R
	}
	Fn2323(m, C)
	a = m.M
R:
	bY = X
	goto aJ
aN:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		X = aE
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		X = aE
		goto y
	}
	Fn2323(m, W)
	a = m.M
	X = aE
	goto y
aL:
	bS = bR
	goto aM
w:
	d3 = *(*int32)(unsafe.Add(a, _consts[64]))
	if d3 != 19646544 {
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[65]))
	if bZ != -1 {
		b8 = bZ
		goto S
	}
aO:
	b0 = Fn2347(m, aF)
	a = m.M
	if b0 != -1 {
		b8 = b0
		goto S
	}
	l = Fn4477(m)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	b1 = *(*int32)(unsafe.Add(a, _consts[17]))
	if d4 == b1 {
		goto aP
	}
	Fn4456(m, l)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aI = -1
	goto Q
S:
	d8 = Fn1934(m, l2, aF, b8, g+12)
	a = m.M
	if d8 != -3 {
		goto aQ
	}
	Y = 0
	Z = -1
A:
	*(*int32)(unsafe.Add(a, uint32(aG))) = Y
	aI = Z
	goto Q
aP:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if b2 != 19614240 {
		goto aR
	}
	b4 = 17017318
	b5 = b1
aS:
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	d7 = Fn4454(m, b5, b4, g)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto z
	}
	Fn2323(m, l)
	a = m.M
	goto z
aR:
	d5 = Fn2866(m, b2, 19614240)
	a = m.M
	if d5 != 0 {
		goto aT
	}
	b3 = 17017359
aU:
	d6 = *(*int32)(unsafe.Add(a, _consts[17]))
	b4 = b3
	b5 = d6
	goto aS
aT:
	b3 = 17017318
	goto aU
aQ:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == 0 {
		b9 = 0
		Y = b9
		Z = b9
		goto A
	}
	ca = 1
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cb {
		Y = D
		Z = ca
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cb + 1
	Y = D
	Z = ca
	goto A
aK:
	eb = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb+87))))
	if ec&16 != 0 {
		goto aV
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[17]))
	F = Fn3310(m, 16878758)
	a = m.M
	if F == ed {
		goto B
	}
	Fn4458(m, l0, ee, F)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto B
	}
	Fn2323(m, F)
	a = m.M
B:
	goto a
aV:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aJ == 19614240 {
		goto C
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aJ+84)))
	if ef&536870912 != 0 {
		goto C
	}
	eg = Fn2866(m, aJ, 19614240)
	a = m.M
	if eg != 0 {
		goto C
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	aK = -1
aW:
	if aK < 0 {
		goto a
	}
	if aK != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = 0
	h = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if h < h {
		aM = h
		goto T
	}
	if h <= -1 {
		goto aX
	}
	aM = h
T:
	ck = aM - aL
	if 1 <= ck {
		goto aY
	}
	n = -1
aZ:
	switch n + 2 {
	case 0:
		goto a
	case 1:
		goto K
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = 0
	ab = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if n < ab {
		goto a0
	}
	ej = Fn3457(m, o)
	a = m.M
	i = ej
f:
	if i == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	cD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cE
	if cE != 0 {
		goto c
	}
	Fn2323(m, aP)
	a = m.M
	goto c
C:
	eh = Fn1989(m, l2, 19702572)
	a = m.M
	aK = eh
	goto aW
aX:
	ch = h + h
	ci = 0
	if ci < ch {
		goto a1
	}
	cj = ci
a2:
	aM = cj
	goto T
a1:
	cj = ch
	goto a2
aY:
	aN = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	cl = int32(uint32(aN)>>2) & 7
	if aN&32 == 0 {
		goto a3
	}
	if aN&64 != 0 {
		goto a4
	}
	cm = 28
a5:
	cn = aa + cm
a6:
	co = -1
	cp = Fn3378(m, cn+cl*aL, cl, ck, 46, -1)
	a = m.M
	if cp == co {
		goto a7
	}
	cq = cp + aL
a8:
	n = cq
	goto aZ
a3:
	ei = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	cn = ei
	goto a6
a4:
	cm = 20
	goto a5
a7:
	cq = co
	goto a8
a0:
	if n < ab {
		goto a9
	}
	aO = ab
ba:
	if !(-1 < aO) {
		ek = 0
		el = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, el, 16906276)
		a = m.M
		i = ek
		goto f
	}
	cr = 19697544
	if n < G {
		ad = cr
		goto g
	}
	if ab <= G {
		ad = cr
		goto g
	}
	H = aO - G
	ac = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ac&64 == 0 {
		goto bb
	}
	if ac&32 == 0 {
		goto bc
	}
	cs = o + 20
bd:
	ct = cs + G
	if H != 1 {
		goto be
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(ct))))
	cv = cu & 255
	if cu < 0 {
		goto bf
	}
	cw = cv*24 + 19724404
bg:
	i = cw
	goto f
a9:
	aO = n
	goto ba
g:
	i = ad
	goto f
bb:
	cA = o + 28
	cB = int32(uint32(ac)>>2) & 7
	if ac&32 != 0 {
		cC = cA
		goto bh
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = eo
bh:
	ep = Fn3316(m, cB, cC+cB*G, H)
	a = m.M
	ad = ep
	goto g
bc:
	em = *(*int32)(unsafe.Add(a, uint32(o+28)))
	cs = em
	goto bd
be:
	p = Fn3297(m, H, 127)
	a = m.M
	if p != 0 {
		goto bi
	}
	i = 0
	goto f
bf:
	cw = cv<<5 + 19723380
	goto bg
bi:
	cx = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if cx&32 == 0 {
		goto bj
	}
	if cx&64 != 0 {
		goto bk
	}
	cy = 28
bl:
	cz = p + cy
bm:
	if H == 0 {
		ad = p
		goto g
	}
	base.MemoryCopy(m, cz, ct, H)
	i = p
	goto f
bj:
	en = *(*int32)(unsafe.Add(a, uint32(p+28)))
	cz = en
	goto bm
bk:
	cy = 20
	goto bl
aA:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[60]))
	J = Fn3310(m, 16907218)
	a = m.M
	if J == es {
		goto D
	}
	Fn4458(m, l0, et, J)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		goto D
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cR
	if cR != 0 {
		goto D
	}
	Fn2323(m, J)
	a = m.M
D:
	goto a
ax:
	cG = aS + I
	cH = 0
	if cH < cG {
		goto bn
	}
	cI = cH
bo:
	aT = cI
	goto L
bn:
	cI = cG
	goto bo
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	cK = int32(uint32(aU)>>2) & 7
	if aU&32 == 0 {
		goto bp
	}
	if aU&64 != 0 {
		goto bq
	}
	cL = 28
br:
	cM = ae + cL
bs:
	cN = -1
	cO = Fn3378(m, cM+cK*aR, cK, cJ, 46, -1)
	a = m.M
	if cO == cN {
		goto bt
	}
	cP = cO + aR
bu:
	af = cP
	goto az
bp:
	er = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	cM = er
	goto bs
bq:
	cL = 20
	goto br
bt:
	cP = cN
	goto bu
aB:
	if K < ah {
		goto bv
	}
	aV = ah
bw:
	if !(-1 < aV) {
		ev = 0
		ew = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, ew, 16906276)
		a = m.M
		c = ev
		goto e
	}
	cV = 19697544
	if K < q {
		aj = cV
		goto h
	}
	if ah <= q {
		aj = cV
		goto h
	}
	L = aV - q
	ai = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if ai&64 == 0 {
		goto bx
	}
	if ai&32 == 0 {
		goto by
	}
	cW = r + 20
bz:
	cX = cW + q
	if L != 1 {
		goto bA
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	cZ = cY & 255
	if cY < 0 {
		goto bB
	}
	c0 = cZ*24 + 19724404
bC:
	c = c0
	goto e
bv:
	aV = K
	goto bw
h:
	c = aj
	goto e
bx:
	c4 = r + 28
	c5 = int32(uint32(ai)>>2) & 7
	if ai&32 != 0 {
		c6 = c4
		goto bD
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = ez
bD:
	eA = Fn3316(m, c5, c6+c5*q, L)
	a = m.M
	aj = eA
	goto h
by:
	ex = *(*int32)(unsafe.Add(a, uint32(r+28)))
	cW = ex
	goto bz
bA:
	s = Fn3297(m, L, 127)
	a = m.M
	if s != 0 {
		goto bE
	}
	c = 0
	goto e
bB:
	c0 = cZ<<5 + 19723380
	goto bC
bE:
	c1 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if c1&32 == 0 {
		goto bF
	}
	if c1&64 != 0 {
		goto bG
	}
	c2 = 28
bH:
	c3 = s + c2
bI:
	if L == 0 {
		aj = s
		goto h
	}
	base.MemoryCopy(m, c3, cX, L)
	c = s
	goto e
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(s+28)))
	c3 = ey
	goto bI
bG:
	c2 = 20
	goto bH
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	eC = m.G0
	t = eC - 48
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b
	c9 = t + 12
	Fn3245(m, c9)
	a = m.M
	eD = Fn3325(m, c9, 16946424, b)
	a = m.M
	if -1 < eD {
		goto bJ
	}
	Fn3249(m, t+12)
	a = m.M
	ak = 0
bK:
	m.G0 = t + 48
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		d = ak
		goto b
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db == 0 {
		dj = ak
		dk = c
		goto W
	}
	d = ak
	goto b
bJ:
	eE = Fn3264(m, t+12)
	a = m.M
	ak = eE
	goto bK
X:
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < do {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = do + 1
bL:
	d = l1
	goto b
}
func Fn5561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a3, a4, d, e, n, V, a5, a6, a7, W, a8, a9, ba, X, bb, Y int32
	var bc, i, Z, bd, aa, be, ab, bf, ac, bg, ad, bh, ae, bi, A, af int32
	var ag, g, ah, B, ai, bj, aj, bk, ak, bl, al, bm, am, bn, an, bo int32
	var C, j, D, ao, bp, ap, bq, aq, br, ar, bs, as, bt, at, bu, E int32
	var F, G, au, av, aw, H, ax, I, ay, az, bv, aA, aB, aC, aD, aE int32
	var J, K, aF, L, o, bw, bx, p, by, aG, N, aH, bz, bA, aI, O int32
	var aJ, bB, aK, P, aL, bC, bD, aM, Q, aN, bE, aO, f, aP, aQ, bF int32
	var bG, R, bH, bI, bJ, q, S, bK, bL, aR, bM, c, aS, bN, r, aT int32
	var aU, s, bO, bP, bQ, b, k, bR, bS, aV, bT, bU, h, T, bV, bW int32
	var U, aW, bX, aX, t, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, u, aY, ca, cb, l, cc, aZ, a0, v, cd, w, ce, cf, x, a1 int32
	var a2, y, cg, ch int32
	var z int64
	_, _, _ = b1, b4, b8
	if l0 == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&16 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = d & 32
	n = int32(uint32(d)>>2) & 7
	switch n + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if e == 0 {
		goto v
	}
	if d&64 != 0 {
		goto w
	}
	X = 28
x:
	Y = l1 + X
y:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = bc
b:
	if i != 95 {
		goto d
	}
	switch n + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if e == 0 {
		goto B
	}
	if d&64 != 0 {
		goto C
	}
	ad = 28
D:
	ae = l1 + ad
E:
	bi = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	A = bi
j:
	if A == 95 {
		goto F
	}
d:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af <= 1073741823 {
		goto G
	}
	return l1
F:
	ag = 8
	g = *(*int32)(unsafe.Add(a, uint32(l1+ag)))
	ah = -1
	B = g + ah
	switch n + ah {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if e == 0 {
		goto J
	}
	if d&64 != 0 {
		goto K
	}
	am = 28
L:
	an = l1 + am
M:
	bo = *(*int32)(unsafe.Add(a, uint32(an+B<<2)))
	C = bo
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if C != 95 {
		goto N
	}
	D = g + -2
	switch n + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	if e == 0 {
		goto Q
	}
	if d&64 != 0 {
		goto R
	}
	as = 28
S:
	at = l1 + as
T:
	bu = *(*int32)(unsafe.Add(a, uint32(at+D<<2)))
	E = bu
l:
	if E == 95 {
		goto m
	}
N:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if G < g {
		H = G
		goto n
	}
	if g <= -1 {
		goto U
	}
	H = g
n:
	ax = H - F
	if 1 <= ax {
		goto V
	}
	aE = -1
W:
	if aE != -1 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	K = J & 32
	if J&64 != 0 {
		goto X
	}
	aF = 28
Y:
	L = l0 + aF
	switch int32(uint32(J)>>2)&7 + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	if K == 0 {
		goto ab
	}
	aK = -1
	P = L
ac:
	aL = aK + 1
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if bC == 95 {
		aK = aL
		P = P + 4
		goto ac
	}
	f = aL
a:
	if j != f {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aP <= 1073741823 {
		goto ae
	}
	return l1
u:
	if e == 0 {
		goto af
	}
	if d&64 != 0 {
		goto ag
	}
	W = 28
ah:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+W))))
	i = a8
	goto b
t:
	if e == 0 {
		goto ai
	}
	if d&64 != 0 {
		goto aj
	}
	V = 28
ak:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	i = a5
	goto b
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	i = a7
	goto b
aj:
	V = 20
	goto ak
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	i = ba
	goto b
ag:
	W = 20
	goto ah
v:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Y = bb
	goto y
w:
	X = 20
	goto x
A:
	if e == 0 {
		goto al
	}
	if d&64 != 0 {
		goto am
	}
	ab = 28
an:
	ac = l1 + ab
ao:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ac+2))))
	A = bg
	goto j
z:
	if e == 0 {
		goto ap
	}
	if d&64 != 0 {
		goto aq
	}
	Z = 28
ar:
	aa = l1 + Z
as:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	A = be
	goto j
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aa = bd
	goto as
aq:
	Z = 20
	goto ar
al:
	bf = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ac = bf
	goto ao
am:
	ab = 20
	goto an
B:
	bh = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ae = bh
	goto E
C:
	ad = 20
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + 1
	return l1
I:
	if e == 0 {
		goto at
	}
	if d&64 != 0 {
		goto au
	}
	ak = 28
av:
	al = l1 + ak
aw:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(al+B<<1))))
	C = bm
	goto k
H:
	if e == 0 {
		goto ax
	}
	if d&64 != 0 {
		goto ay
	}
	ai = 28
az:
	aj = l1 + ai
aA:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aj+B))))
	C = bk
	goto k
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aj = bj
	goto aA
ay:
	ai = 20
	goto az
at:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	al = bl
	goto aw
au:
	ak = 20
	goto av
J:
	bn = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	an = bn
	goto M
K:
	am = 20
	goto L
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO <= 1073741823 {
		goto aB
	}
	return l1
P:
	if e == 0 {
		goto aC
	}
	if d&64 != 0 {
		goto aD
	}
	aq = 28
aE:
	ar = l1 + aq
aF:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ar+D<<1))))
	E = bs
	goto l
O:
	if e == 0 {
		goto aG
	}
	if d&64 != 0 {
		goto aH
	}
	ao = 28
aI:
	ap = l1 + ao
aJ:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+D))))
	E = bq
	goto l
aG:
	bp = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ap = bp
	goto aJ
aH:
	ao = 20
	goto aI
aC:
	br = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ar = br
	goto aF
aD:
	aq = 20
	goto aE
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	at = bt
	goto T
R:
	as = 20
	goto S
U:
	au = G + g
	av = 0
	if av < au {
		goto aK
	}
	aw = av
aL:
	H = aw
	goto n
aK:
	aw = au
	goto aL
V:
	I = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ay = int32(uint32(I)>>2) & 7
	if I&32 == 0 {
		goto aM
	}
	if I&64 != 0 {
		goto aN
	}
	az = 28
aO:
	aA = l1 + az
aP:
	aB = -1
	aC = Fn3378(m, aA+ay*F, ay, ax, 46, 1)
	a = m.M
	if aC == aB {
		goto aQ
	}
	aD = aC + F
aR:
	aE = aD
	goto W
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aA = bv
	goto aP
aN:
	az = 20
	goto aO
aQ:
	aD = aB
	goto aR
X:
	aF = 20
	goto Y
aa:
	if K == 0 {
		goto aS
	}
	aG = -1
	N = L
aT:
	aH = aG + 1
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if bz == 95 {
		aG = aH
		N = N + 2
		goto aT
	}
	f = aH
	goto a
Z:
	if K == 0 {
		goto aU
	}
	o = 0
aV:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L+o))))
	if bw == 95 {
		o = o + 1
		goto aV
	}
	f = o + 0
	goto a
aU:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	p = 0
aW:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+p))))
	if by == 95 {
		p = p + 1
		goto aW
	}
	f = p + 0
	goto a
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aI = -1
	O = bA
aX:
	aJ = aI + 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if bB == 95 {
		aI = aJ
		O = O + 2
		goto aX
	}
	f = aJ
	goto a
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aM = -1
	Q = bD
aY:
	aN = aM + 1
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bE == 95 {
		aM = aN
		Q = Q + 4
		goto aY
	}
	f = aN
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO + 1
	return l1
ad:
	aQ = j - f + g
	if uint32(aQ) < 2147483646 {
		goto aZ
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bG, 16930304)
	a = m.M
	return bF
ae:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP + 1
	return l1
aZ:
	R = aQ + 1
	if -1 < R {
		goto a0
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bI, 16884362)
	a = m.M
	b = bH
c:
	if b == 0 {
		return 0
	}
	k = 95
	bR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bR) < uint32(k) {
		goto a1
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bS-aV {
		h = aV
		goto o
	}
a1:
	bT = Fn3247(m, b, 1, k)
	a = m.M
	if 0 <= bT {
		goto a2
	}
	aW = -1
a3:
	if aW < 0 {
		goto e
	}
	bX = m.G0
	aX = 16
	t = bX - aX
	m.G0 = t
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+87))))
	if bZ&aX != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	b0 = *(*int32)(unsafe.Add(a, _consts[17]))
	b1 = Fn4454(m, b0, 16951253, t)
	a = m.M
	u = -1
f:
	m.G0 = t + 16
	if u < 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aY != 19646544 {
		goto a5
	}
	ca = Fn3254(m, b, l1)
	a = m.M
	v = ca
g:
	if v < 0 {
		goto e
	}
	cd = Fn3264(m, b)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	if ce != 0 {
		goto a6
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66]))) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67]))) = b
a7:
	return cd
a0:
	bJ = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	S = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	if S == bJ {
		goto a8
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67]))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66]))) = bL + -1
	c = S
a9:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if R == aS {
		goto p
	}
	bN = Fn3247(m, c, R, 127)
	a = m.M
	if -1 < bN {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	if bO != 0 {
		goto ba
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67]))) = c
	b = 0
	goto c
a8:
	aR = Fn2579(m, 36)
	a = m.M
	if aR != 0 {
		c = aR
		goto a9
	}
	bM = Fn4493(m)
	a = m.M
	b = bM
	goto c
p:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(bQ)
	b = c
	goto c
ba:
	Fn2582(m, c)
	a = m.M
	b = 0
	goto c
e:
	if b == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto i
	}
	Fn2323(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	if cg != 0 {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66]))) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67]))) = b
bc:
	return 0
o:
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bV + -1 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(T+h<<2))) = k
	U = h
r:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = U + 1
	aW = 0
	goto a3
a2:
	bU = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = bU
	goto o
be:
	*(*uint16)(unsafe.Add(a, uint32(T+h<<1))) = uint16(k)
	U = h
	goto r
bd:
	*(*uint8)(unsafe.Add(a, uint32(T+h))) = uint8(k)
	bW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	U = bW
	goto r
a4:
	if f < 0 {
		goto bf
	}
	if f <= j {
		goto bg
	}
bf:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = Fn4454(m, b3, 16788629, b2)
	a = m.M
	u = -1
	goto f
bg:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(j <= b5) {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[1]))
		b8 = Fn4454(m, b7, 16789592, b6)
		a = m.M
		u = -1
		goto f
	}
	b9 = Fn3258(m, b, l0, f, j)
	a = m.M
	u = b9
	goto f
a5:
	if aY == 19610276 {
		cb = Fn1829(m, b, l1, 10, 0)
		a = m.M
		v = cb
		goto g
	}
	l = Fn2333(m, l1)
	a = m.M
	if l == 0 {
		v = -1
		goto g
	}
	cc = Fn3254(m, b, l)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto s
	}
	Fn2323(m, l)
	a = m.M
s:
	v = cc
	goto g
a6:
	Fn2582(m, b)
	a = m.M
	goto a7
q:
	goto bc
bb:
	Fn2582(m, b)
	a = m.M
	goto q
}
func Fn5630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bO, e, t, q, aj, bP, ak, bQ, u, al, am, an, ao, ap, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, D, b0, E, P, b1, l, Q, b2, b3 int32
	var b4, aq, ar, r, b5, as, at, b6, au, b7, av, aw, b8, ax, ay, az int32
	var b9, v, aA, aB, aC, F, G, R, ca, cb, b, aD, cc, w, aE, aF int32
	var aG, aH, aI, cd, S, i, x, aJ, aK, aL, H, aM, aN, aO, aP, T int32
	var aQ, aR, n, U, aS, aT, ce, cf, cg, aU, aV, aW, I, aX, aY, y int32
	var z, s, A, d, aZ, a0, ch, a1, a2, V, a3, J, W, a4, a5, a6 int32
	var a7, a8, a9, ba, K, ci, h, cj, bb, bc, bd, ck, be, cl, cm, cn int32
	var bf, co, cp, cq, cr, cs, bg, bh, ct, bi, cu, cv, g, bj, bk, cw int32
	var X, j, B, bl, bm, bn, L, bo, bp, bq, br, Y, bs, bt, o, Z int32
	var aa, bu, bv, ab, ac, f, bw, bx, ad, by, bz, ae, bA, bB, cx, af int32
	var k, C, bC, bD, bE, N, bF, bG, bH, bI, ag, bJ, bK, p, ah, O int32
	var ai, bL, bM, cy, bN, c int32
	_, _, _, _ = bW, b8, cb, cs
	bO = m.G0
	e = bO - 32
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	q = Fn4741(m, 19707264)
	a = m.M
	if q != 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if aj == 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bP == 0 {
		goto n
	}
	c = 0
a:
	m.G0 = e + 32
	return c
H:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto o
	}
	Fn2323(m, q)
	a = m.M
o:
	ap = 19619644
	if l1 == ap {
		c = ap
		goto a
	}
	bR = Fn2355(m, q, 19726684, 19619644)
	a = m.M
	if bR == 0 {
		goto I
	}
	c = 0
	goto a
n:
	ak = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[22]))
	u = Fn3310(m, 16899237)
	a = m.M
	if u == ak {
		goto g
	}
	Fn4458(m, t, bQ, u)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto g
	}
	Fn2323(m, u)
	a = m.M
g:
	c = ak
	goto a
I:
	bS = *(*int32)(unsafe.Add(a, _consts[68]))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+87))))
	if bT&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 19721980
		bU = 0
		bV = *(*int32)(unsafe.Add(a, _consts[17]))
		bW = Fn4454(m, bV, 17030080, e)
		a = m.M
		c = bU
		goto a
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	D = *(*int32)(unsafe.Add(a, uint32(bZ+3840)))
	if D == 0 {
		b0 = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4467(m, b0, 16899179)
		a = m.M
		c = bX
		goto a
	}
	E = 19721980
	P = e + 24
	b1 = m.G0
	l = b1 - 16
	m.G0 = l
	Q = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if Q == 19614240 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if b2&536870912 != 0 {
		goto h
	}
	b3 = Fn2866(m, Q, 19614240)
	a = m.M
	if b3 != 0 {
		goto h
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	R = -1
p:
	m.G0 = l + 16
	if R != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	ca = *(*int32)(unsafe.Add(a, _consts[22]))
	cb = Fn4454(m, ca, 16946412, e+16)
	a = m.M
J:
	b = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b != 0 {
		goto K
	}
	c = 0
	goto a
h:
	b4 = *(*int32)(unsafe.Add(a, _consts[68]))
	if b4 != 19646544 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, _consts[69]))
	if aq != -1 {
		az = aq
		goto q
	}
L:
	ar = Fn2347(m, E)
	a = m.M
	if ar != -1 {
		az = ar
		goto q
	}
	r = Fn4477(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	if b5 == as {
		goto M
	}
	Fn4456(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	R = -1
	goto p
q:
	b9 = Fn1934(m, D, E, az, l+12)
	a = m.M
	if b9 != -3 {
		goto N
	}
	F = 0
	G = -1
j:
	*(*int32)(unsafe.Add(a, uint32(P))) = F
	R = G
	goto p
M:
	at = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if at != 19614240 {
		goto O
	}
	av = 17017318
	aw = as
P:
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	b8 = Fn4454(m, aw, av, l)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto i
	}
	Fn2323(m, r)
	a = m.M
	goto i
O:
	b6 = Fn2866(m, at, 19614240)
	a = m.M
	if b6 != 0 {
		goto Q
	}
	au = 17017359
R:
	b7 = *(*int32)(unsafe.Add(a, _consts[17]))
	av = au
	aw = b7
	goto P
Q:
	au = 17017318
	goto R
N:
	v = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if v == 0 {
		aA = 0
		F = aA
		G = aA
		goto j
	}
	aB = 1
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		F = v
		G = aB
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	F = v
	G = aB
	goto j
K:
	if b != 19619644 {
		goto S
	}
	aD = 0
	cc = *(*int32)(unsafe.Add(a, _consts[22]))
	w = Fn3310(m, 16784405)
	a = m.M
	if w == aD {
		goto k
	}
	Fn4458(m, t, cc, w)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto k
	}
	Fn2323(m, w)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aG {
		c = aD
		goto a
	}
	aH = 0
	aI = aG + -1
	*(*int32)(unsafe.Add(a, _consts[20])) = aI
	if aI != 0 {
		c = aH
		goto a
	}
	Fn2323(m, 19619644)
	a = m.M
	c = aH
	goto a
S:
	if b != 0 {
		goto T
	}
	cd = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, cd, 16902401)
	a = m.M
	U = -1
r:
	if U == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, _consts[51]))
	aT = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if aT != 0 {
		goto U
	}
	ce = Fn4470(m, 0, aS)
	a = m.M
	aU = ce
V:
	if aU == 0 {
		goto W
	}
	aV = 0
	aW = t + 88
	I = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	if I == aV {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto l
	}
	Fn2323(m, I)
	a = m.M
l:
	y = Fn2349(m, b, 19710824)
	a = m.M
	if y == 0 {
		goto X
	}
	z = 0
	s = Fn3380(m, y, z)
	a = m.M
	if s == 0 {
		f = z
		goto b
	}
	A = Fn2334(m, l1)
	a = m.M
	if A == 0 {
		f = z
		goto b
	}
	d = Fn3357(m, A, s, 16913536)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto t
	}
	Fn2323(m, A)
	a = m.M
t:
	if d == 0 {
		f = z
		goto b
	}
	ch = Fn2340(m, b, 19707080, e+20)
	a = m.M
	if -1 < ch {
		goto Y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		f = z
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	V = 0
	if a2 == V {
		ab = V
		ac = d
		goto m
	}
	f = V
b:
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bx
	if bx != 0 {
		goto u
	}
	Fn2323(m, y)
	a = m.M
u:
	if f != 0 {
		goto s
	}
X:
	ad = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		c = ad
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	if bz != 0 {
		c = ad
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = ad
	goto a
s:
	if b != 0 {
		goto Z
	}
	cx = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, cx, 16902401)
	a = m.M
	ah = -1
v:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah == 0 {
		goto aa
	}
	ai = 0
	if 1073741823 < O {
		c = ai
		goto a
	}
	bL = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	if bL != 0 {
		c = ai
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = ai
	goto a
T:
	S = -1
	i = Fn2349(m, b, 19724252)
	a = m.M
	if i == 0 {
		n = S
		goto c
	}
	x = Fn2334(m, l1)
	a = m.M
	if x != 0 {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		n = S
		goto c
	}
	aK = -1
	aL = aJ + aK
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		n = aK
		goto c
	}
	Fn2323(m, i)
	a = m.M
	U = -1
	goto r
c:
	U = n
	goto r
ab:
	H = Fn903(m, i, x)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto w
	}
	Fn2323(m, x)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto x
	}
	Fn2323(m, i)
	a = m.M
x:
	if H == 0 {
		n = S
		goto c
	}
	T = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		n = T
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aR
	if aR != 0 {
		n = T
		goto c
	}
	Fn2323(m, H)
	a = m.M
	n = T
	goto c
W:
	ae = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		c = ae
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	if bB != 0 {
		c = ae
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = ae
	goto a
U:
	cf = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	cg = Fn4470(m, cf, aS)
	a = m.M
	aU = cg
	goto V
m:
	Fn2323(m, ac)
	a = m.M
	f = ab
	goto b
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a3 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a3
	J = Fn920(m, 19724252, e+24, -2147483646, 0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a5
	if a5 != 0 {
		goto y
	}
	Fn2323(m, W)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto z
	}
	Fn2323(m, d)
	a = m.M
z:
	if J != 0 {
		goto ad
	}
	f = 0
	goto b
ac:
	K = 16795051
	ci = m.G0
	h = ci - 48
	m.G0 = h
	if d != 0 {
		goto ae
	}
	Fn4503(m, 16937790, 3475)
	a = m.M
	g = 0
f:
	m.G0 = h + 48
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto A
	}
	Fn2323(m, d)
	a = m.M
A:
	if b != 0 {
		goto af
	}
	cw = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, cw, 16902401)
	a = m.M
	Z = -1
B:
	aa = base.B2i32(Z == 0)
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		f = aa
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		f = aa
		goto b
	}
	ab = aa
	ac = g
	goto m
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(a8 <= 1073741823) {
		f = 1
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	ba = 1
	if a9 == 0 {
		ab = ba
		ac = J
		goto m
	}
	f = ba
	goto b
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(cj+84)))
	if bb&134217728 == 0 {
		goto ag
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bc != 0 {
		goto ah
	}
	bd = 0
	ck = Fn3338(m, s, K)
	a = m.M
	if ck < bd {
		goto ai
	}
	be = 19697544
aj:
	g = be
	goto f
ag:
	if bb&268435456 == 0 {
		goto ak
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, cn, 16924871)
	a = m.M
	g = cm
	goto f
ah:
	cl = Fn3339(m, d+16, bc, s, K)
	a = m.M
	g = cl
	goto f
ai:
	be = bd
	goto aj
ak:
	bf = 0
	co = Fn524(m, d, h+4, bf)
	a = m.M
	if !(-1 < co) {
		cp = *(*int32)(unsafe.Add(a, uint32(d+4)))
		cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
		*(*int32)(unsafe.Add(a, uint32(h))) = cq
		cr = *(*int32)(unsafe.Add(a, _consts[17]))
		cs = Fn4454(m, cr, 16920786, h)
		a = m.M
		g = bf
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bg != 0 {
		goto al
	}
	Fn519(m, h+4)
	a = m.M
	bh = 0
	ct = Fn3338(m, s, K)
	a = m.M
	if ct < bh {
		goto am
	}
	bi = 19697544
an:
	g = bi
	goto f
al:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = Fn3339(m, cu, bg, s, K)
	a = m.M
	Fn519(m, h+4)
	a = m.M
	g = cv
	goto f
am:
	bi = bh
	goto an
af:
	X = -1
	j = Fn2349(m, b, 19724252)
	a = m.M
	if j == 0 {
		o = X
		goto d
	}
	B = Fn2333(m, g)
	a = m.M
	if B != 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		o = X
		goto d
	}
	bm = -1
	bn = bl + bm
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		o = bm
		goto d
	}
	Fn2323(m, j)
	a = m.M
	Z = -1
	goto B
d:
	Z = o
	goto B
ao:
	L = Fn903(m, j, B)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto C
	}
	Fn2323(m, B)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto D
	}
	Fn2323(m, j)
	a = m.M
D:
	if L == 0 {
		o = X
		goto d
	}
	Y = 0
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bs {
		o = Y
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bt
	if bt != 0 {
		o = Y
		goto d
	}
	Fn2323(m, L)
	a = m.M
	o = Y
	goto d
Z:
	af = -1
	k = Fn2349(m, b, 19724252)
	a = m.M
	if k == 0 {
		p = af
		goto e
	}
	C = Fn2333(m, 19724644)
	a = m.M
	if C != 0 {
		goto ap
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		p = af
		goto e
	}
	bD = -1
	bE = bC + bD
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		p = bD
		goto e
	}
	Fn2323(m, k)
	a = m.M
	ah = -1
	goto v
e:
	ah = p
	goto v
ap:
	N = Fn903(m, k, C)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto E
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto E
	}
	Fn2323(m, C)
	a = m.M
E:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto F
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto F
	}
	Fn2323(m, k)
	a = m.M
F:
	if N == 0 {
		p = af
		goto e
	}
	ag = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		p = ag
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		p = ag
		goto e
	}
	Fn2323(m, N)
	a = m.M
	p = ag
	goto e
aa:
	if 1073741823 < O {
		goto G
	}
	bM = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	if bM != 0 {
		goto G
	}
	Fn2323(m, b)
	a = m.M
G:
	cy = Fn2355(m, q, 19726684, l1)
	a = m.M
	if cy != 0 {
		goto aq
	}
	bN = 19619644
ar:
	c = bN
	goto a
aq:
	bN = 0
	goto ar
}
func Fn5795(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aP, b, aQ, aR, aa, w, ab, ac, ad, ae, af, aS, aT, ag, o, aU int32
	var aV, aW, aX, aY, ah, p, aZ, a0, a1, q, f, r, j, e, ai, g int32
	var a2, c, a3, aj, a4, G, a5, h, a6, a7, a8, ak, s, a9, ba, bb int32
	var al, bc, bd, am, H, an, ao, be, ap, aq, I, J, ar, K, bf, bg int32
	var as, i, x, t, L, at, y, au, av, aw, ax, ay, d, N, z, O int32
	var A, P, Q, k, bh, bi, bj, az, u, R, aA, bk, aB, aC, aD, aE int32
	var bl, aF, S, B, bm, aG, bn, aH, aI, bo, bp, T, U, aJ, bq, V int32
	var C, W, X, aK, br, aL, D, bs, bt, aM, bu, aN, Y, bv, l, n int32
	var bw, Z, E, F, bx, aO, by, v int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aS, aW, aX, a1, a7, bb, bd, bg, bi, bl, bm, bo, bp
	aP = m.G0
	b = aP - 16
	m.G0 = b
	if 2048 < uint32(l2+-2147482624) {
		goto q
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aR, 16881318)
	a = m.M
	v = aQ
c:
	m.G0 = b + 16
	return v
q:
	aa = 3
	w = 17479796
	switch l1 + -69 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	case 32:
		ab = w
		goto f
	case 33:
		q = l1
		f = l2
		r = aa
		j = w
		goto b
	case 34:
		ac = w
		goto g
	case 45:
		goto u
	}
	aX = 0
	aY = m.G0
	ah = 16
	p = aY - ah
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p))) = 16938245
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 1298
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	a1 = Fn4459(m, aZ, a0, 16855515, p)
	a = m.M
	m.G0 = p + ah
	v = 0
	goto c
b:
	e = Fn5812(m, l0, r, f, b+8, b+4, b+12)
	a = m.M
	if e == 0 {
		goto v
	}
	ai = l3 & 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = a2 - e
	if l3&8 == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a3 != 1 {
		goto d
	}
	switch c {
	case 0:
		goto h
	case 1:
		goto w
	default:
	}
x:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	G = a4
y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G&255<<2)+uint32(_consts[70]))))
	if a5&4 != 0 {
		goto i
	}
	if (G|32)&255 != 110 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
z:
	h = Fn2579(m, 5)
	a = m.M
	if h != 0 {
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = Fn1228(m, a6)
	a = m.M
	Z = 0
j:
	E = e + -4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e+4))) = int32(1) << (uint(F) % 32)
	if F < 8 {
		goto B
	}
	Fn2582(m, E)
	a = m.M
C:
	v = Z
	goto c
s:
	q = 102
	f = l2
	r = aa
	j = 17479808
	goto b
u:
	if l2 != 0 {
		goto D
	}
	af = 0
	q = 114
	f = af
	r = af
	j = w
	goto b
g:
	ad = 1
	if uint32(ad) < uint32(l2) {
		goto E
	}
	ae = ad
F:
	q = 103
	f = ae
	r = 2
	j = ac
	goto b
t:
	ac = 17479808
	goto g
f:
	q = 101
	f = l2 + 1
	r = 2
	j = ab
	goto b
r:
	ab = 17479808
	goto f
E:
	ae = l2
	goto F
D:
	aS = 0
	aT = m.G0
	ag = 16
	o = aT - ag
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o))) = 16938245
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1292
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = Fn4459(m, aU, aV, 16855515, o)
	a = m.M
	m.G0 = o + ag
	v = 0
	goto c
a:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bw)
	Z = n
	goto j
e:
	k = Fn2579(m, N-A+z+1)
	a = m.M
	if k != 0 {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = Fn1228(m, bh)
	a = m.M
	Z = 0
	goto j
k:
	L = 1
	at = base.B2i32(i < L)
	if i < L {
		goto H
	}
	y = L
I:
	au = y + -1
	if an == 0 {
		goto l
	}
	if x == 0 {
		goto l
	}
	av = 1
	if g < t {
		goto J
	}
	aw = g + av
K:
	d = i
	N = 3
	z = aw
	O = av
	A = y
	P = at
	Q = au
	goto e
m:
	i = g
	x = 1
	t = as
	goto k
v:
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = Fn1228(m, bf)
	a = m.M
	v = 0
	goto c
i:
	if l4 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
L:
	H = l3 & 4
	an = l3 & 2
	switch q&255 + -101 {
	default:
		I = f
	case 1:
		goto M
	case 2:
		goto N
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto O
	case 13:
		goto P
	}
Q:
	J = 1
	if J < I {
		goto R
	}
	ar = J
S:
	K = 0
	d = J
	N = 8
	z = ar
	O = K
	A = 1
	P = K
	Q = K
	goto e
d:
	if c == 0 {
		goto i
	}
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto d
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aj != 48 {
		G = aj
		goto y
	}
	goto h
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a8 != 1 {
		goto T
	}
	ak = 45
U:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ak)
	s = h + 1
V:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a9|32 != 105 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = Fn9543(m, s, ba, 3)
	a = m.M
	al = s + 3
	if l4 == 0 {
		l = al
		n = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	l = al
	n = h
	goto a
T:
	if ai == 0 {
		s = h
		goto V
	}
	ak = 43
	goto U
W:
	bc = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bd = Fn9543(m, s, bc, 3)
	a = m.M
	am = s + 3
	if l4 == 0 {
		l = am
		n = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	l = am
	n = h
	goto a
n:
	if H != 0 {
		goto X
	}
	aq = c
Y:
	I = aq
	goto Q
P:
	be = base.B2i32(uint32(g+3) < 20)
	if uint32(g+3) < 20 {
		goto Z
	}
	ap = 1
aa:
	i = ap
	x = be
	t = c
	goto k
O:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if g < -3 {
		goto n
	}
	if f+an<<30>>31 < g {
		goto n
	}
	if H != 0 {
		goto ab
	}
	ao = c
ac:
	as = ao
	goto m
M:
	as = g + f
	goto m
ab:
	ao = f
	goto ac
Z:
	ap = g
	goto aa
X:
	aq = f
	goto Y
R:
	ar = I
	goto S
H:
	y = i
	goto I
l:
	if x != 0 {
		goto ad
	}
	ax = 8
ae:
	if i < t {
		goto af
	}
	ay = i
ag:
	d = i
	N = ax
	z = ay
	O = x
	A = y
	P = at
	Q = au
	goto e
J:
	aw = t
	goto K
ad:
	ax = 3
	goto ae
af:
	ay = t
	goto ag
G:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bj != 1 {
		goto ah
	}
	az = 45
ai:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(az)
	u = k + 1
aj:
	if P == 0 {
		goto ak
	}
	R = d - Q
	if R == 0 {
		goto al
	}
	base.MemoryFill(m, u, int32(48), R)
al:
	aA = u + R
	bk = 46
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bk)
	aB = aA + 1
	aC = 0
	aD = aC - d
	if aD == aC {
		goto am
	}
	base.MemoryFill(m, aB, int32(48), aD)
am:
	aE = aB - d
	bl = Fn9543(m, aE, e, c)
	a = m.M
	aF = aE + c
	if c < d {
		T = aF
		goto o
	}
	V = c
	C = aF
p:
	W = z - V
	if W == 0 {
		goto an
	}
	base.MemoryFill(m, C, int32(48), W)
an:
	X = C + W
	aK = X + -1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if br != 46 {
		goto ao
	}
	aL = aK
ap:
	if H != 0 {
		goto aq
	}
	D = aL
ar:
	if O != 0 {
		l = D
		n = k
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(b))) = g + -1
	aM = D + 1
	bu = m.G0
	aN = 16
	Y = bu - aN
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = b
	bv = Fn9518(m, aM, 16933016, b)
	a = m.M
	m.G0 = Y + aN
	l = aM + bv
	n = k
	goto a
ah:
	if ai == 0 {
		u = k
		goto aj
	}
	az = 43
	goto ai
o:
	U = d - c
	if U == 0 {
		goto as
	}
	base.MemoryFill(m, T, int32(48), U)
as:
	aJ = T + U
	bq = 46
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bq)
	V = d
	C = aJ + 1
	goto p
ak:
	S = A ^ 1
	if S == 0 {
		goto at
	}
	base.MemoryFill(m, u, int32(48), S)
at:
	B = u + S
	if !(c < d) {
		bm = Fn9543(m, B, e, d)
		a = m.M
		aG = B + d
		bn = 46
		*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bn)
		aH = aG + 1
		aI = c - d
		bo = Fn9543(m, aH, e+d, aI)
		a = m.M
		V = c
		C = aH + aI
		goto p
	}
	bp = Fn9543(m, B, e, c)
	a = m.M
	T = B + c
	goto o
ao:
	aL = X
	goto ap
aq:
	D = X
	goto ar
B:
	bx = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = bx + F<<2
	by = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71]))) = E
	goto C
}
func Fn5929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aP, b4, c, b5, aQ, D, aR, ah, aS, b6, b7, aT, b8, j, b9, ca int32
	var cb, R, cc, aU, aV, aW, aX, cd, ai, aj, aY, ce, S, aZ, a0, cf int32
	var a1, E, a2, a3, ak, cg, a4, ch, a5, ci, cj, T, ck, U, cl, a6 int32
	var a7, cm, cn, co, cp, V, a8, cq, cr, cs, p, h, al, a9, k, ct int32
	var am, cu, cv, ba, F, b, an, cw, cx, bb, bc, G, ao, bd, l, ap int32
	var aq, w, be, bf, bg, bh, i, ar, cy, bi, cz, q, bj, W, X, cA int32
	var bk, cB, bl, bm, H, bn, cC, cD, as, cE, at, bo, r, au, cF, cG int32
	var bp, bq, x, av, aw, y, cH, br, cI, d, cJ, cK, cL, cM, I, cN int32
	var ax, cO, cP, Y, cQ, cR, bs, ay, bt, s, az, aA, z, bu, bv, n int32
	var aB, cS, bw, cT, t, bx, Z, aa, cU, by, cV, bz, bA, J, bB, cW int32
	var cX, aC, cY, aD, bC, u, aE, cZ, c0, bD, bE, A, aF, aG, B, c1 int32
	var bF, c2, e, c3, c4, c5, c6, K, c7, aH, c8, c9, ab, da, db, bG int32
	var aI, dc, o, f, bH, dd, de, bI, df, dg, L, dh, N, di, bJ, aJ int32
	var bK, dj, dk, bL, bM, aK, bN, bO, bP, dl, bQ, dm, bR, dn, do, bS int32
	var bT, dp, dq, bU, bV, aL, aM, bW, bX, O, ac, dr, aN, ds, dt, ad int32
	var du, dv, dw, dx, bY, g, ae, bZ, b0, af, dy, dz, aO, ag, dA, b1 int32
	var b2, P, C, dB, b3, v, dC int32
	var Q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cp, cr, ct, cy, cP, cR, cS, c9, db, di, dt, dv, dA, dB
	aP = 0
	b4 = m.G0
	c = b4 - 96
	m.G0 = c
	if l4 == aP {
		aQ = aP
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	aQ = b5
S:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
	if l4 != 0 {
		goto p
	}
	if l2 == 0 {
		goto p
	}
	if uint32(l3+-1) < 2 {
		ah = l2
		goto T
	}
p:
	D = 0
	aR = Fn4625(m, l2, l3, D, l4, 19853880, 1, 2, D, D, c+88)
	a = m.M
	if aR == D {
		v = D
		goto c
	}
	ah = aR
T:
	aS = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b7 = Fn524(m, b6, c+40, aS)
	a = m.M
	if b7 != 0 {
		v = aS
		goto c
	}
	aT = 0
	if aQ+l3 == 1 {
		T = aT
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	j = Fn509(m, b8)
	a = m.M
	if j == 0 {
		goto U
	}
	if j != 0 {
		goto V
	}
	Fn4503(m, 16937622, 714)
	a = m.M
r:
	a1 = -1
W:
	E = a1
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto t
	}
	Fn2323(m, j)
	a = m.M
t:
	if E != -1 {
		goto X
	}
U:
	ak = 0
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = *(*int32)(unsafe.Add(a, uint32(cg+88)))
	if a4 == ak {
		a5 = ak
		goto Y
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = ch
Y:
	if a5 == 0 {
		goto u
	}
	v = ak
c:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dC == 0 {
		goto Z
	}
	Fn519(m, c+40)
	a = m.M
Z:
	m.G0 = c + 96
	return v
q:
	ck = m.G0
	U = ck - 16
	m.G0 = U
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if cl&2 != 0 {
		goto aa
	}
	a7 = 16893528
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[17]))
	cp = Fn4454(m, co, a7, U)
	a = m.M
	V = cn
ac:
	m.G0 = U + 16
	if V == 0 {
		v = aT
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if a8 == 19619052 {
		goto v
	}
	cq = Fn2866(m, a8, 19619052)
	a = m.M
	if cq != 0 {
		goto v
	}
	cr = Fn4492(m)
	a = m.M
	p = 0
ad:
	h = l0 + 80
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if al != 0 {
		goto ae
	}
	a9 = 1
af:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a9)
	if T != 0 {
		goto ag
	}
	k = -1
ah:
	if al != 0 {
		ct = Fn5057(m, h, -1, 1)
		a = m.M
	}
	am = l0 + 8
	cu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(am))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ba = 32768
	if uint32(k) < uint32(ba) {
		goto ai
	}
	F = ba
aj:
	b = Fn774(m, F, 0)
	a = m.M
	if b != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
al:
	g = 0
a:
	if g == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+256)))
	if ae == 0 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bZ {
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b0
	if b0 != 0 {
		goto m
	}
	Fn2323(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	if dy != 0 {
		goto am
	}
	dz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16]))) = g
an:
	aO = 0
ao:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	dA = base.B2i32(ag == 1)
	if ag == 1 {
		goto ap
	}
	b1 = ag
aq:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b1)
	if ag == 1 {
		v = aO
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b2&1 == 0 {
		goto x
	}
	P = b2
ar:
	if P&2 == 0 {
		goto as
	}
	Fn5157(m, h, 1905, h)
	a = m.M
at:
	v = aO
	goto c
u:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cj, 16884991)
	a = m.M
	v = ci
	goto c
X:
	if -1 < E {
		T = E
		goto q
	}
	goto u
V:
	b9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+87))))
	if ca&1 == 0 {
		cb = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, cb, 16928100)
		a = m.M
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if !(15 < uint32(R)) {
		cc = *(*int32)(unsafe.Add(a, uint32(j+12)))
		E = cc * (1 - R&3)
		goto s
	}
	aU = 3
	aV = int32(uint32(R) >> (uint(aU) % 32))
	aW = R & aU
	aX = aV<<2 + j
	cd = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	ai = cd
	aj = aX + 4
	aY = aV + -1
au:
	if 3 < uint32(ai) {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aj)))
	S = ce | ai<<30
	aZ = aY + -1
	if 0 < aZ {
		ai = S
		aj = aj + -4
		aY = aZ
		goto au
	}
	if S < 0 {
		goto av
	}
	E = S * (1 - aW)
	goto s
n:
	cf = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, cf, 16800745)
	a = m.M
	goto r
av:
	if uint32(aW) < 2 {
		goto n
	}
	a0 = -2147483648
	if S == a0 {
		a1 = a0
		goto W
	}
	goto n
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if a6 != 0 {
		V = a6
		goto ac
	}
	a7 = 16899772
	goto ab
v:
	cs = *(*int32)(unsafe.Add(a, uint32(V+12)))
	p = cs
	goto ad
ae:
	a9 = al
	goto af
ag:
	k = T
	goto ah
ak:
	an = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if an == 0 {
		bb = b
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cw == 0 {
		goto aw
	}
	cx = *(*int32)(unsafe.Add(a, uint32(an+20)))
	bc = cx
ax:
	G = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	ao = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = cv
	if T == 0 {
		goto ay
	}
	bd = 1
	l = F
	ap = bd
	aq = 0
	w = bd
z:
	if ap != 0 {
		x = l
		av = w
		goto A
	}
	if k != l {
		goto az
	}
	o = k
	f = aq
b:
	bH = c + 40
	if f != 1 {
		goto aA
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dd == 0 {
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = 8
	df = *(*int32)(unsafe.Add(a, uint32(c+48)))
	dg = *(*int32)(unsafe.Add(a, uint32(l0+bI)))
	L = de + df - dg
	dh = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	N = *(*int32)(unsafe.Add(a, uint32(dh+bI)))
	if L <= N^2147483647 {
		goto aB
	}
	di = Fn4493(m)
	a = m.M
	ac = -1
o:
	if ac < 0 {
		g = b
		goto a
	}
	switch f + 5 {
	case 0, 5:
		goto C
	default:
	case 6:
		goto aC
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if f == -6 {
		goto aD
	}
	aN = dr
aE:
	if aN != 0 {
		ad = aN
		goto g
	}
	switch f + 5 {
	case 0:
		ad = 16868017
		goto g
	default:
	case 2:
		goto aF
	case 3:
		goto aG
	}
	ds = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16939325
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	dt = Fn4454(m, ds, 16834682, c)
	a = m.M
	g = b
	goto a
ai:
	F = k
	goto aj
y:
	bc = bb
	goto ax
aw:
	bb = an + 16
	goto y
h:
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dc, 17488352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	g = b
	goto a
ay:
	bt = 1
	s = F
	az = bt
	aA = 0
	z = bt
D:
	if az != 0 {
		A = s
		aF = z
		goto E
	}
	if s != k {
		goto aH
	}
	o = k
	f = aA
	goto b
A:
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, aw)
	a = m.M
	y = Fn8722(m, am, 2)
	a = m.M
	if aw != 0 {
		goto aI
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	be = 16
	if uint32(w) < uint32(be) {
		goto aJ
	}
	bf = be
aK:
	bg = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[72])))
	bh = k - l
	if bg < bh {
		goto aL
	}
	i = bh
aM:
	if l^2147483647 < i {
		goto h
	}
	if i == 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+260)))
	if i < 0 {
		goto aN
	}
	if ar^2147483647 < i {
		goto aO
	}
	q = ar + i
aP:
	bj = 256
	W = b + bj
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 0 {
		bk = bj
		goto aQ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X+8)))
	bk = cA
aQ:
	if q <= bk {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+268)))
	if cB == 0 {
		H = q
		goto aR
	}
	bl = base.I32_div_s(q, int32(4))
	if bl^2147483647 < q {
		goto aS
	}
	bm = bl
aT:
	H = bm + q
aR:
	bn = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if X == 0 {
		goto aU
	}
	if bn == 0 {
		goto aV
	}
	cC = Fn673(m, X, H)
	a = m.M
	if cC == 0 {
		goto i
	}
	r = -1
d:
	if r != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if au == 0 {
		bp = b
		goto G
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cF == 0 {
		goto aW
	}
	cG = *(*int32)(unsafe.Add(a, uint32(au+20)))
	bq = cG
aX:
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(ao))) = bq + l
	if i < 0 {
		g = b
		goto a
	}
	x = i + l
	av = w + 1
	goto A
aJ:
	bf = w
	goto aK
aL:
	i = bg
	goto aM
F:
	r = 0
	goto d
aN:
	bi = ar + i
	if -1 < bi {
		q = bi
		goto aP
	}
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cz, 16883831)
	a = m.M
	r = -1
	goto d
aO:
	cy = Fn4493(m)
	a = m.M
	r = -1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b+260))) = q
	goto F
aS:
	bm = 0
	goto aT
aU:
	if bn == 0 {
		goto aY
	}
	as = Fn670(m, 0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = as
	if as != 0 {
		goto aZ
	}
	r = -1
	goto d
aV:
	cD = Fn816(m, W, H)
	a = m.M
	if cD == 0 {
		goto i
	}
	r = -1
	goto d
H:
	base.MemoryCopy(m, bo, b, int32(256))
	goto i
aY:
	at = Fn770(m, 0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = at
	if at != 0 {
		goto a0
	}
	r = -1
	goto d
aZ:
	cE = *(*int32)(unsafe.Add(a, uint32(as+20)))
	bo = cE
	goto H
a0:
	bo = at + 16
	goto H
G:
	bq = bp
	goto aX
aW:
	bp = au + 16
	goto G
a1:
	switch y + 5 {
	case 0, 5, 6:
		goto I
	default:
		o = x
		f = y
		goto b
	case 7:
		goto a2
	}
aI:
	Fn5299(m, aw)
	a = m.M
	goto a1
I:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if ay == 0 {
		l = x
		ap = ay
		aq = y
		w = av
		goto z
	}
	if y == 2 {
		l = x
		ap = ay
		aq = y
		w = av
		goto z
	}
	o = x
	f = y
	goto b
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if cH == 0 {
		o = x
		f = 2
		goto b
	}
	br = 0
	cI = m.G0
	d = cI - 80
	m.G0 = d
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	cK = Fn524(m, cJ, d+36, br)
	a = m.M
	if cK == -1 {
		goto J
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	I = Fn8725(m, l0+8, cL, cM)
	a = m.M
	Fn519(m, d+36)
	a = m.M
	if I == 0 {
		bs = br
		goto a3
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if I == -6 {
		goto a4
	}
	ax = cN
a5:
	if ax != 0 {
		Y = ax
		goto j
	}
	switch I + 5 {
	case 0:
		Y = 16868017
		goto j
	default:
	case 2:
		goto a6
	case 3:
		goto a7
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	cP = Fn4454(m, cO, 16834682, d)
	a = m.M
J:
	bs = -1
a3:
	m.G0 = d + 80
	if bs < 0 {
		g = b
		goto a
	}
	goto I
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	cR = Fn4454(m, cQ, 16830555, d+16)
	a = m.M
	goto J
a4:
	ax = 16875404
	goto a5
a7:
	Y = 16890529
	goto j
a6:
	Y = 16939073
	goto j
E:
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, aG)
	a = m.M
	B = Fn8722(m, am, 2)
	a = m.M
	if aG != 0 {
		goto a8
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bu = 16
	if uint32(z) < uint32(bu) {
		goto a9
	}
	bv = bu
ba:
	n = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[72])))
	if s^2147483647 < n {
		goto h
	}
	if n == 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+260)))
	if n < 0 {
		goto bb
	}
	if aB^2147483647 < n {
		goto bc
	}
	t = aB + n
bd:
	bx = 256
	Z = b + bx
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		by = bx
		goto be
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	by = cU
be:
	if t <= by {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+268)))
	if cV == 0 {
		J = t
		goto bf
	}
	bz = base.I32_div_s(t, int32(4))
	if bz^2147483647 < t {
		goto bg
	}
	bA = bz
bh:
	J = bA + t
bf:
	bB = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if aa == 0 {
		goto bi
	}
	if bB == 0 {
		goto bj
	}
	cW = Fn673(m, aa, J)
	a = m.M
	if cW == 0 {
		goto k
	}
	u = -1
e:
	if u != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aE == 0 {
		bD = b
		goto L
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cZ == 0 {
		goto bk
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aE+20)))
	bE = c0
bl:
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(ao))) = bE + s
	A = n + s
	aF = z + 1
	goto E
a9:
	bv = z
	goto ba
K:
	u = 0
	goto e
bb:
	bw = aB + n
	if -1 < bw {
		t = bw
		goto bd
	}
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cT, 16883831)
	a = m.M
	u = -1
	goto e
bc:
	cS = Fn4493(m)
	a = m.M
	u = -1
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b+260))) = t
	goto K
bg:
	bA = 0
	goto bh
bi:
	if bB == 0 {
		goto bm
	}
	aC = Fn670(m, 0, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC
	if aC != 0 {
		goto bn
	}
	u = -1
	goto e
bj:
	cX = Fn816(m, Z, J)
	a = m.M
	if cX == 0 {
		goto k
	}
	u = -1
	goto e
M:
	base.MemoryCopy(m, bC, b, int32(256))
	goto k
bm:
	aD = Fn770(m, 0, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD
	if aD != 0 {
		goto bo
	}
	u = -1
	goto e
bn:
	cY = *(*int32)(unsafe.Add(a, uint32(aC+20)))
	bC = cY
	goto M
bo:
	bC = aD + 16
	goto M
L:
	bE = bD
	goto bl
bk:
	bD = aE + 16
	goto L
bp:
	switch B + 5 {
	case 0, 5, 6:
		goto N
	default:
		o = A
		f = B
		goto b
	case 7:
		goto bq
	}
a8:
	Fn5299(m, aG)
	a = m.M
	goto bp
N:
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if aI == 0 {
		s = A
		az = aI
		aA = B
		z = aF
		goto D
	}
	if B == 2 {
		s = A
		az = aI
		aA = B
		z = aF
		goto D
	}
	o = A
	f = B
	goto b
bq:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if c1 == 0 {
		o = A
		f = 2
		goto b
	}
	bF = 0
	c2 = m.G0
	e = c2 - 80
	m.G0 = e
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	c4 = Fn524(m, c3, e+36, bF)
	a = m.M
	if c4 == -1 {
		goto O
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	K = Fn8725(m, l0+8, c5, c6)
	a = m.M
	Fn519(m, e+36)
	a = m.M
	if K == 0 {
		bG = bF
		goto br
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if K == -6 {
		goto bs
	}
	aH = c7
bt:
	if aH != 0 {
		ab = aH
		goto l
	}
	switch K + 5 {
	case 0:
		ab = 16868017
		goto l
	default:
	case 2:
		goto bu
	case 3:
		goto bv
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	c9 = Fn4454(m, c8, 16834682, e)
	a = m.M
O:
	bG = -1
br:
	m.G0 = e + 80
	if bG < 0 {
		g = b
		goto a
	}
	goto N
l:
	da = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	db = Fn4454(m, da, 16830555, e+16)
	a = m.M
	goto O
bs:
	aH = 16875404
	goto bt
bv:
	ab = 16890529
	goto l
bu:
	ab = 16939073
	goto l
f:
	ac = O
	goto o
P:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	dq = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bU = Fn770(m, bT, dp+dq-bT)
	a = m.M
	if bU != 0 {
		goto bw
	}
	ac = -1
	goto o
Q:
	dn = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+8)))
	if do != 0 {
		bS = bR
		goto P
	}
	ac = 0
	goto o
aA:
	bQ = l0 + 8
	dm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dm != 0 {
		bS = bQ
		goto P
	}
	bR = bQ
	goto Q
B:
	bR = l0 + 8
	goto Q
aB:
	bJ = -1
	aJ = Fn777(m, L+N)
	a = m.M
	if aJ == 0 {
		O = bJ
		goto f
	}
	bK = Fn788(m, aJ)
	a = m.M
	if N == 0 {
		goto bx
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	base.MemoryCopy(m, bK, dj+16, N)
bx:
	if L == 0 {
		goto by
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryCopy(m, bK+N, dk, L)
by:
	bL = Fn823(m, aJ)
	a = m.M
	if bL == 0 {
		O = bJ
		goto f
	}
	bM = l0 + 64
	aK = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL
	bN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bN {
		goto R
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO
	if bO != 0 {
		goto R
	}
	Fn2323(m, aK)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	bP = l0 + 8
	dl = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = dl + L
	goto B
bw:
	bV = l0 + 68
	aL = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	aM = 0
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bW {
		O = aM
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bX
	if bX != 0 {
		O = aM
		goto f
	}
	Fn2323(m, aL)
	a = m.M
	O = aM
	goto f
C:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bY = Fn776(m, b, o-dx)
	a = m.M
	if bY != 0 {
		aO = bY
		goto ao
	}
	goto al
aC:
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+72))) = uint8(dw)
	goto C
g:
	du = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16939325
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	dv = Fn4454(m, du, 16830555, c+16)
	a = m.M
	g = b
	goto a
aD:
	aN = 16875404
	goto aE
aG:
	ad = 16890529
	goto g
aF:
	ad = 16939073
	goto g
w:
	goto an
am:
	Fn2582(m, g)
	a = m.M
	goto w
ap:
	b1 = 0
	goto aq
x:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	goto x
as:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	dB = base.B2i32(C == P&255)
	if C == P&255 {
		goto bA
	}
	b3 = C
bB:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b3)
	if C == P&255 {
		goto at
	}
	if C&1 != 0 {
		P = C
		goto ar
	}
	goto bz
bA:
	b3 = 0
	goto bB
}
func Fn6305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, k, ab, n, p, bC, bD, bE, ac, bF, b, bG, f, ad, r, s int32
	var bH, bI, ae, c, af, ag, ah, bJ, ai, aj, ak, al, am, H, an, bK int32
	var ao, bL, e, ap, aq, ar, as, I, t, at, u, v, bM, au, bN, av int32
	var bO, aw, bP, w, ax, ay, az, J, K, aA, bQ, aB, aC, aD, o, bR int32
	var bS, bT, q, L, aE, aF, bU, bV, N, l, aG, aH, bW, bX, aI, O int32
	var aJ, g, aK, x, y, bY, bZ, aL, d, aM, aN, aO, b0, aP, aQ, aR int32
	var aS, aT, P, aU, b1, aV, b2, h, aW, aX, aY, aZ, Q, z, a0, A int32
	var B, b3, a1, b4, a2, b5, a3, b6, C, a4, a5, a6, R, S, a7, b7 int32
	var a8, a9, b8, D, ba, bb, T, bc, bd, be, bf, U, bg, bh, i, V int32
	var W, b9, ca, E, F, bi, bj, bk, bl, X, Y, Z, aa, bm, cb, bn int32
	var G, bo, bp, bq, cc, br, bs, bt, bu, bv, bw, cd, bx, by, bz, bA int32
	var j int32
	bB = m.G0
	k = bB - 16
	m.G0 = k
	ab = 8
	n = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	p = *(*int32)(unsafe.Add(a, uint32(n+ab)))
	if p < l2 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if bC < l2 {
		goto w
	}
v:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if bE != 0 {
		goto x
	}
	ac = 16782541
y:
	Fn4467(m, bD, ac)
	a = m.M
	j = -1
a:
	m.G0 = k + 16
	return j
w:
	bF = *(*int32)(unsafe.Add(a, uint32(n+12)))
	b = *(*int32)(unsafe.Add(a, uint32(bF+l2<<2+-4)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bG != 19608672 {
		goto z
	}
	f = p - l2
	if -1 < f {
		goto A
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	e = 0
h:
	if e != 0 {
		goto B
	}
	j = -1
	goto a
x:
	ac = 16921148
	goto y
z:
	bW = Fn2340(m, b, 19711516, k+12)
	a = m.M
	if bW < 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bX == 0 {
		goto C
	}
	aI = 8
	O = *(*int32)(unsafe.Add(a, uint32(l1+aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O+aI)))
	g = aJ - l2
	if -1 < g {
		goto D
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	h = 0
i:
	if h == 0 {
		goto E
	}
	if g < 1 {
		goto j
	}
	aW = g & 3
	aX = 12
	aY = *(*int32)(unsafe.Add(a, uint32(h+aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(O+aX)))
	if 4294967292 < uint32(l2-aJ) {
		a4 = 0
		a5 = l2
		goto F
	}
	Q = 0
	z = Q
	a0 = Q
G:
	A = aY + z
	B = aZ + l2<<2 + z
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	a1 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(B+a1)))
	*(*int32)(unsafe.Add(a, uint32(A+a1))) = b4
	a2 = 8
	b5 = *(*int32)(unsafe.Add(a, uint32(B+a2)))
	*(*int32)(unsafe.Add(a, uint32(A+a2))) = b5
	a3 = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(B+a3)))
	*(*int32)(unsafe.Add(a, uint32(A+a3))) = b6
	C = a0 + -4
	if Q-g&2147483644 != C {
		z = z + 16
		a0 = C
		goto G
	}
	if aW == 0 {
		goto j
	}
	a4 = 0 - C
	a5 = l2 - C
F:
	a6 = 2
	R = aY + a4<<(uint(a6)%32)
	S = aZ + a5<<(uint(a6)%32)
	a7 = aW
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	a8 = 4
	a9 = a7 + -1
	if a9 != 0 {
		R = R + a8
		S = S + a8
		a7 = a9
		goto H
	}
j:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = l2
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = Fn903(m, b8, h)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto k
	}
	Fn2323(m, h)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto l
	}
	Fn2323(m, T)
	a = m.M
l:
	if D == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf == 0 {
		bz = D
		goto m
	}
c:
	j = 0
	goto a
B:
	if f < 1 {
		goto n
	}
	ap = f & 3
	aq = 12
	ar = *(*int32)(unsafe.Add(a, uint32(e+aq)))
	as = *(*int32)(unsafe.Add(a, uint32(n+aq)))
	if 4294967292 < uint32(l2-p) {
		ax = 0
		ay = l2
		goto I
	}
	I = 0
	t = I
	at = I
J:
	u = ar + t
	v = as + l2<<2 + t
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	au = 4
	bN = *(*int32)(unsafe.Add(a, uint32(v+au)))
	*(*int32)(unsafe.Add(a, uint32(u+au))) = bN
	av = 8
	bO = *(*int32)(unsafe.Add(a, uint32(v+av)))
	*(*int32)(unsafe.Add(a, uint32(u+av))) = bO
	aw = 12
	bP = *(*int32)(unsafe.Add(a, uint32(v+aw)))
	*(*int32)(unsafe.Add(a, uint32(u+aw))) = bP
	w = at + -4
	if I-f&2147483644 != w {
		t = t + 16
		at = w
		goto J
	}
	if ap == 0 {
		goto n
	}
	ax = 0 - w
	ay = l2 - w
I:
	az = 2
	J = ar + ax<<(uint(az)%32)
	K = as + ay<<(uint(az)%32)
	aA = ap
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	aB = 4
	aC = aA + -1
	if aC != 0 {
		J = J + aB
		K = K + aB
		aA = aC
		goto K
	}
n:
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(n+aD))) = l2
	o = *(*int32)(unsafe.Add(a, uint32(b+aD)))
	bR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+87))))
	if bS&2 != 0 {
		goto L
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	l = -1
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		j = l
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		j = l
		goto a
	}
	Fn2323(m, e)
	a = m.M
	j = l
	goto a
A:
	ad = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	if s == ad {
		goto M
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))) = bI + -1
	Fn2386(m, s)
	a = m.M
	c = s
N:
	if f != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
P:
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	H = c + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = H
	an = c + -4
	bK = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | bK&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	ao = aj + 3824
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = H
	e = c
	goto h
o:
	e = ai
	goto h
M:
	ae = Fn4588(m, 19608672)
	a = m.M
	if ae == 0 {
		ai = ad
		goto o
	}
	c = ae
	goto N
O:
	af = Fn2580(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = af
	if af != 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto p
	}
	Fn2323(m, c)
	a = m.M
p:
	bJ = Fn4493(m)
	a = m.M
	ai = bJ
	goto o
L:
	if b != e {
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	q = Fn1703(m, b, 0, bT)
	a = m.M
	if q != 0 {
		goto R
	}
	l = -1
	goto d
e:
	l = N
	goto d
Q:
	if e != 0 {
		goto S
	}
	bU = Fn1708(m, b, o, o, 0)
	a = m.M
	l = bU
	goto d
R:
	L = Fn1708(m, b, o, o, q)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		N = L
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		N = L
		goto e
	}
	Fn2323(m, q)
	a = m.M
	l = L
	goto d
S:
	bV = Fn1708(m, b, o, o, e)
	a = m.M
	N = bV
	goto e
q:
	Fn2323(m, bA)
	a = m.M
	j = -1
	goto a
b:
	j = -1
	goto a
m:
	Fn2323(m, bz)
	a = m.M
	goto c
C:
	i = Fn2349(m, b, 19706432)
	a = m.M
	if i == 0 {
		goto b
	}
	if p <= l2 {
		goto f
	}
	V = l2 << 2
	W = l2
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	E = *(*int32)(unsafe.Add(a, uint32(ca+V)))
	F = Fn903(m, i, E)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto r
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto r
	}
	Fn2323(m, E)
	a = m.M
r:
	if F != 0 {
		goto U
	}
	bk = 8
	bl = l1 + bk
	X = *(*int32)(unsafe.Add(a, uint32(bl)))
	Y = W + 1
	Z = *(*int32)(unsafe.Add(a, uint32(X+bk)))
	if Z <= Y {
		goto V
	}
	aa = Z<<2 + -4
	bm = Z + -1
W:
	cb = *(*int32)(unsafe.Add(a, uint32(X+12)))
	bn = cb + aa
	G = *(*int32)(unsafe.Add(a, uint32(bn)))
	if G == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto g
	}
	Fn2323(m, G)
	a = m.M
g:
	bq = bm + -1
	if Y <= bq {
		aa = aa + -4
		bm = bq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X+8))) = Y
V:
	cc = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(cc+8))) = l2
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs == 0 {
		bA = i
		goto q
	}
	goto b
E:
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bh
	if bh != 0 {
		goto b
	}
	bA = U
	goto q
D:
	aK = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	if y == aK {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = bZ + -1
	Fn2386(m, y)
	a = m.M
	d = y
Y:
	if g != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
aa:
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+3836)))
	aS = aR + 4
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = d + -8
	*(*int32)(unsafe.Add(a, uint32(aT))) = P
	aU = d + -4
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT | b1&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = g
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	aV = aQ + 3824
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	h = d
	goto i
s:
	h = aP
	goto i
X:
	aL = Fn4588(m, 19608672)
	a = m.M
	if aL == 0 {
		aP = aK
		goto s
	}
	d = aL
	goto Y
Z:
	aM = Fn2580(m, g, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aM
	if aM != 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto t
	}
	Fn2323(m, d)
	a = m.M
t:
	b0 = Fn4493(m)
	a = m.M
	aP = b0
	goto s
f:
	bw = 8
	cd = *(*int32)(unsafe.Add(a, uint32(l1+bw)))
	*(*int32)(unsafe.Add(a, uint32(cd+bw))) = l2
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto c
	}
	bz = i
	goto m
U:
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto u
	}
	Fn2323(m, F)
	a = m.M
u:
	bv = W + 1
	if p != bv {
		V = V + 4
		W = bv
		goto T
	}
	goto f
	goto f
}
func Fn6516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, d, Y, bb, s, bc, E, bd, Z, aa, F, ab, ac, be, G, bf int32
	var ad, bg, bh, bi, bj, t, ae, bk, bl, bm, f, bn, af, g, bo, ag int32
	var ah, j, bp, ai, bq, aj, br, ak, H, al, bs, u, I, J, am, v int32
	var an, bt, K, b, ao, bu, bv, p, w, ap, bw, bx, by, k, bz, bA int32
	var bB, bC, bD, bE, bF, x, aq, ar, i, as, at, au, av, o, L, aw int32
	var ax, bG, ay, az, bH, bI, q, y, aA, bJ, bK, bL, l, bM, bN, bO int32
	var bP, bQ, bR, bS, z, aB, aC, n, aD, aE, N, aF, aG, h, O, P int32
	var Q, aH, aI, aJ, R, aK, bT, aL, S, T, U, bU, aM, aN, aO, bV int32
	var aP, aQ, aR, aS, bW, e, aT, aU, A, B, V, aV, bX, W, aW, aX int32
	var aY, aZ, a0, a1, X, a2, r, a3, C, a4, a5, D, a6, a7, a8, a9 int32
	var c int32
	_, _, _, _, _ = bj, bl, bE, bR, bV
	ba = m.G0
	d = ba - 48
	m.G0 = d
	Y = 19866560
	bb = m.G0
	s = bb - 16
	m.G0 = s
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if bc&2 == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if E == 0 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if bd == Y {
		t = E
		goto j
	}
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aa < 2 {
		goto i
	}
	F = Z + 20
	ab = aa + -1
u:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if be&2 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(ac+448)))
	if G == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if bf == Y {
		t = G
		goto j
	}
k:
	ad = ab + -1
	if ad != 0 {
		F = F + 4
		ab = ad
		goto u
	}
i:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[17]))
	bj = Fn4454(m, bi, 16899538, s)
	a = m.M
	t = bh
j:
	m.G0 = s + 16
	ae = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ae == 19619052 {
		goto l
	}
	bk = Fn2866(m, ae, 19619052)
	a = m.M
	if bk != 0 {
		goto l
	}
	bl = Fn4492(m)
	a = m.M
	f = 0
v:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 != bn {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if af == 0 {
		goto e
	}
	g = af
w:
	bo = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ag = Fn2344(m, l1, bo, 2)
	a = m.M
	if ag < 0 {
		goto e
	}
	if ag != 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != 0 {
		g = ah
		goto w
	}
e:
	j = 0
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if ai == j {
		aj = j
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = bq
y:
	if aj != 0 {
		c = j
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 != br {
		goto z
	}
	ak = f + 20
	H = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		b = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	K = bs
B:
	if K == 0 {
		c = j
		goto a
	}
	b = K
A:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	ao = d + 32
	bu = 0
	bv = m.G0
	p = bv - 16
	m.G0 = p
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if b == bu {
		goto C
	}
	k = Fn2348(m, b, 16794836)
	a = m.M
	if k != 0 {
		goto D
	}
	i = 0
c:
	m.G0 = p + 16
	if i != 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		c = j
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		c = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = j
a:
	m.G0 = d + 48
	return c
z:
	bt = Fn2348(m, l0, 16905471)
	a = m.M
	K = bt
	goto B
x:
	u = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if u == g {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if J == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = I
G:
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = J
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = am
	if u == am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = g
I:
	*(*int32)(unsafe.Add(a, uint32(f+24))) = g
F:
	v = *(*int32)(unsafe.Add(a, uint32(g+12)))
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		c = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
	c = v
	goto a
l:
	bm = *(*int32)(unsafe.Add(a, uint32(t+12)))
	f = bm
	goto v
E:
	if i != 19619644 {
		h = i
		goto m
	}
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, _consts[20])) = av
	if av != 0 {
		goto n
	}
	Fn2323(m, 19619644)
	a = m.M
n:
	o = Fn6522(m, f, l0, l1)
	a = m.M
	if o != 0 {
		goto J
	}
	L = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		c = L
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		c = L
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = L
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if ap == 0 {
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bw != 0 {
		i = 0
		goto c
	}
K:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, w, by, 16896653)
	a = m.M
	i = bx
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ao
	bz = Fn2373(m, k)
	a = m.M
	if bz != 0 {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[17]))
	bE = Fn4459(m, w, bD, 16904163, p)
	a = m.M
	x = bC
M:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		i = x
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		i = x
		goto c
	}
	Fn2323(m, k)
	a = m.M
	i = x
	goto c
L:
	bF = Fn910(m, w, k, 16963679, ao)
	a = m.M
	x = bF
	goto M
m:
	O = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if O == l0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if P != 0 {
		goto N
	}
	Q = O
O:
	if Q != l0 {
		goto P
	}
	T = 1
p:
	if T != 0 {
		goto o
	}
	U = 0
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aN = Fn9547(m, aM, 46)
	a = m.M
	if aN != 0 {
		goto Q
	}
	aO = aM
R:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	bV = Fn4454(m, bU, 16958430, d)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto q
	}
	Fn2323(m, h)
	a = m.M
q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		c = U
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		c = U
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = U
	goto a
J:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(o+101))) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	ay = 16
	az = d + ay
	bH = 0
	bI = m.G0
	q = bI - ay
	m.G0 = q
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	if b == bH {
		goto S
	}
	l = Fn2348(m, b, 16791969)
	a = m.M
	if l != 0 {
		goto T
	}
	n = 0
d:
	m.G0 = q + 16
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto r
	}
	Fn2323(m, o)
	a = m.M
r:
	if n != 0 {
		h = n
		goto m
	}
	N = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		c = N
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		c = N
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = N
	goto a
S:
	aA = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if aA == 0 {
		goto U
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if bJ != 0 {
		n = 0
		goto d
	}
U:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, y, bL, 16896653)
	a = m.M
	n = bK
	goto d
T:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = az
	bM = Fn2373(m, l)
	a = m.M
	if bM != 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[17]))
	bR = Fn4459(m, y, bQ, 16904163, q)
	a = m.M
	z = bP
W:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		n = z
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		n = z
		goto d
	}
	Fn2323(m, l)
	a = m.M
	n = z
	goto d
V:
	bS = Fn910(m, y, l, 16963338, az)
	a = m.M
	z = bS
	goto W
o:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 != bW {
		goto b
	}
	e = Fn2579(m, 16)
	a = m.M
	if e == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aT {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT + 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l1
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = h
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if B == e {
		W = A
		goto Z
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if V == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = A
aa:
	if A == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = V
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = aV
	if B == aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = e
ac:
	*(*int32)(unsafe.Add(a, uint32(f+24))) = e
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	W = bX
Z:
	if W == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	if aW == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	if X == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if a2 == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
ad:
	r = X
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	C = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if C == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto f
	}
	Fn2323(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if D == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto g
	}
	Fn2323(m, D)
	a = m.M
g:
	Fn2582(m, r)
	a = m.M
	if a3 != 0 {
		r = a3
		goto ae
	}
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if a9 != 0 {
		goto s
	}
	Fn2323(m, b)
	a = m.M
s:
	c = h
	goto a
h:
	T = S
	goto p
N:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if aJ < 1 {
		S = aI
		goto h
	}
	R = P + 16
	aK = aJ
af:
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if bT == l0 {
		goto ag
	}
	aL = aK + -1
	if aL == 0 {
		S = aI
		goto h
	}
	R = R + 4
	aK = aL
	goto af
ah:
	S = base.B2i32(l0 == 19638760)
	goto h
P:
	aH = *(*int32)(unsafe.Add(a, uint32(Q+128)))
	if aH != 0 {
		Q = aH
		goto O
	}
	goto ah
ag:
	T = 1
	goto p
Q:
	aO = aN + 1
	goto R
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, bT, b, bU, aL, Q, aM, R, S, p, aN, d, T, U, y, bV int32
	var v, aO, aP, aQ, V, aR, bW, z, bX, bY, bZ, A, aS, b0, aT, b1 int32
	var aU, aV, W, e, aW, aX, b2, aY, X, aZ, a0, b3, a1, Y, a2, a3 int32
	var b4, a4, Z, a5, B, a6, a7, b5, C, b6, b7, b8, D, a8, b9, a9 int32
	var ca, ba, bb, bc, aa, g, bd, cb, E, cc, cd, ce, F, be, cf, bf int32
	var cg, bg, bh, ab, f, bi, bj, bk, ch, ci, ac, bl, ad, bm, bn, bo int32
	var cj, ck, ae, bp, af, bq, cl, G, cm, cn, co, H, br, cp, bs, cq int32
	var bt, bu, ag, w, bv, cr, I, cs, ct, cu, J, bw, cv, bx, cw, by int32
	var bz, ah, K, bA, bB, ai, bC, bD, aj, bE, bF, cx, cy, ak, bG, q int32
	var r, s, t, u, bH, h, i, j, k, l, n, o, L, bI, bJ, bK int32
	var cz, bL, x, al, cA, bM, bN, N, bO, bP, O, bQ, bR, bS, am, an int32
	var ao, ap, aq, ar, as, at, au, cB, cC, av, aw, ax, ay, az, aA, aB int32
	var aC, cD, c, cE, cF, cG int32
	var aD, aE, aF, aG, aH, P, aI, aJ int64
	aK = 0
	bT = m.G0
	b = bT - 224
	m.G0 = b
	if l2 == aK {
		aL = aK
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aL = bU
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aM = 0
	R = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	aD = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	S = l1 + 16
	if S == aM {
		goto h
	}
	if l2 != 0 {
		goto h
	}
	if uint32(Q) < 2 {
		d = S
		goto x
	}
h:
	p = 0
	aN = Fn4625(m, S, Q, l2, p, 19874736, p, 1, p, p, b+160)
	a = m.M
	if aN == p {
		c = p
		goto a
	}
	d = aN
x:
	T = aL + Q
	if T != 0 {
		goto y
	}
	U = 0
	y = 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = bV
	an = y
	ao = 64
	aI = 0
	ap = U
	aq = y
	ar = y
	as = U
	at = U
	au = y
i:
	if an == 0 {
		goto z
	}
	if au != 0 {
		av = am
		aw = 0
		ax = ao
		aJ = aI
		ay = ap
		az = aq
		aA = ar
		aB = as
		aC = at
		goto d
	}
z:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, cC, 16991108)
	a = m.M
	c = cB
a:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cE == 0 {
		goto A
	}
	Fn519(m, b+112)
	a = m.M
A:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cF == 0 {
		goto B
	}
	Fn519(m, b+64)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cG == 0 {
		goto C
	}
	Fn519(m, b+16)
	a = m.M
C:
	m.G0 = b + 224
	return c
d:
	cD = Fn6760(m, l0, aw, ax, b+112, b+64, b+16, az, aA, av, aJ, ay, aB, aC)
	a = m.M
	c = cD
	goto a
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		V = T
		goto j
	}
	aO = T + -1
	if aO != 0 {
		V = aO
		goto j
	}
	aP = 0
	aQ = 1
	q = 64
	r = aP
	s = aQ
	t = aQ
	u = aP
b:
	bH = 0
	h = bH
	i = q
	j = r
	k = s
	l = t
	n = u
	o = bH
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto k
	}
	if h != 0 {
		goto k
	}
	av = L
	aw = v
	ax = i
	aJ = P
	ay = j
	az = k
	aA = l
	aB = n
	aC = o
	goto d
j:
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aR != 0 {
		goto D
	}
	W = V
	e = 64
E:
	aW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aW == 0 {
		X = W
		goto F
	}
	aX = 0
	b2 = Fn524(m, aW, b+112, aX)
	a = m.M
	if b2 != 0 {
		c = aX
		goto a
	}
	aY = W + -1
	if aY == 0 {
		B = e
		goto c
	}
	X = aY
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aZ == 0 {
		Y = X
		goto G
	}
	a0 = 0
	b3 = Fn524(m, aZ, b+64, a0)
	a = m.M
	if b3 != 0 {
		c = a0
		goto a
	}
	a1 = X + -1
	if a1 == 0 {
		B = e
		goto c
	}
	Y = a1
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a2 == 0 {
		Z = Y
		goto H
	}
	a3 = 0
	b4 = Fn524(m, a2, b+16, a3)
	a = m.M
	if b4 != 0 {
		c = a3
		goto a
	}
	a4 = Y + -1
	if a4 == 0 {
		B = e
		goto c
	}
	Z = a4
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if a5 != 0 {
		goto I
	}
	aa = Z
	g = 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bd == 0 {
		ab = aa
		f = 1
		goto l
	}
	cb = m.G0
	E = cb - 16
	m.G0 = E
	cc = Fn1789(m, bd, E+12)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cd == 0 {
		F = cc
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, ce, 16788227)
	a = m.M
	F = -1
K:
	m.G0 = E + 16
	if F != -1 {
		goto m
	}
	be = 0
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if bf == be {
		bg = be
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	bg = cg
L:
	if bg == 0 {
		goto m
	}
	c = 0
	goto a
I:
	b5 = m.G0
	C = b5 - 16
	m.G0 = C
	b6 = Fn1789(m, a5, C+12)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if b7 == 0 {
		D = b6
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, b8, 16788227)
	a = m.M
	D = -1
M:
	m.G0 = C + 16
	if D != -1 {
		goto n
	}
	a8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if a9 == a8 {
		ba = a8
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	ba = ca
N:
	if ba == 0 {
		goto n
	}
	c = 0
	goto a
c:
	a6 = 0
	a7 = 1
	q = B
	r = a6
	s = a7
	t = a7
	u = a6
	goto b
D:
	bW = m.G0
	z = bW - 16
	m.G0 = z
	bX = Fn1789(m, aR, z+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bY == 0 {
		A = bX
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bZ, 16788227)
	a = m.M
	A = -1
O:
	m.G0 = z + 16
	if A != -1 {
		goto P
	}
	aS = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = *(*int32)(unsafe.Add(a, uint32(b0+88)))
	if aT == aS {
		aU = aS
		goto Q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = b1
Q:
	if aU != 0 {
		c = 0
		goto a
	}
P:
	aV = V + -1
	if aV == 0 {
		B = A
		goto c
	}
	W = aV
	e = A
	goto E
n:
	bb = Z + -1
	if bb != 0 {
		aa = bb
		g = D
		goto J
	}
	bc = 0
	q = e
	r = bc
	s = D
	t = 1
	u = bc
	goto b
f:
	bG = 0
	q = e
	r = bG
	s = g
	t = ak
	u = bG
	goto b
l:
	bi = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bi == 0 {
		ad = ab
		goto o
	}
	bj = 0
	bk = Fn1806(m, bi, b+12, 4, 31)
	a = m.M
	if bk < bj {
		ac = bj
		goto p
	}
	if uint32(bk) < 5 {
		ac = 1
		goto p
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, ci, 16876593)
	a = m.M
	ac = ch
p:
	if ac != 0 {
		goto R
	}
	c = 0
	goto a
m:
	bh = aa + -1
	if bh == 0 {
		ak = F
		goto f
	}
	ab = bh
	f = F
	goto l
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bm == 0 {
		af = ad
		goto q
	}
	bn = 0
	bo = Fn1806(m, bm, b, 8, 31)
	a = m.M
	if bo < bn {
		ae = bn
		goto r
	}
	if uint32(bo) < 9 {
		ae = 1
		goto r
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, ck, 16876547)
	a = m.M
	ae = cj
r:
	if ae != 0 {
		goto S
	}
	c = 0
	goto a
R:
	bl = ab + -1
	if bl == 0 {
		ak = f
		goto f
	}
	ad = bl
	goto o
q:
	bq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if bq != 0 {
		goto T
	}
	ag = af
	w = 0
U:
	bv = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if bv == 0 {
		ah = ag
		K = 0
		goto s
	}
	cr = m.G0
	I = cr - 16
	m.G0 = I
	cs = Fn1789(m, bv, I+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ct == 0 {
		J = cs
		goto V
	}
	cu = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, cu, 16788227)
	a = m.M
	J = -1
V:
	m.G0 = I + 16
	if J != -1 {
		goto t
	}
	bw = 0
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if bx == bw {
		by = bw
		goto W
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = cw
W:
	if by == 0 {
		goto t
	}
	c = 0
	goto a
S:
	bp = ad + -1
	if bp == 0 {
		ak = f
		goto f
	}
	af = bp
	goto q
T:
	cl = m.G0
	G = cl - 16
	m.G0 = G
	cm = Fn1789(m, bq, G+12)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cn == 0 {
		H = cm
		goto X
	}
	co = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, co, 16788227)
	a = m.M
	H = -1
X:
	m.G0 = G + 16
	if H != -1 {
		goto Y
	}
	br = 0
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if bs == br {
		bt = br
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = cq
Z:
	if bt != 0 {
		c = 0
		goto a
	}
Y:
	bu = af + -1
	if bu != 0 {
		ag = bu
		w = H
		goto U
	}
	q = e
	r = H
	s = g
	t = f
	u = 0
	goto b
s:
	bA = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bA != 0 {
		goto aa
	}
	bD = ah
	aj = 0
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bE == 0 {
		goto u
	}
	bF = 0
	cx = Fn2345(m, bE)
	a = m.M
	if cx < bF {
		c = bF
		goto a
	}
	if 2 <= uint32(bD) {
		goto u
	}
	h = 0
	i = e
	j = w
	k = g
	l = f
	n = K
	o = aj
	goto e
t:
	bz = ag + -1
	if bz == 0 {
		q = e
		r = w
		s = g
		t = f
		u = J
		goto b
	}
	ah = bz
	K = J
	goto s
aa:
	bB = 0
	ai = Fn2345(m, bA)
	a = m.M
	if ai < bB {
		c = bB
		goto a
	}
	bC = ah + -1
	if bC != 0 {
		bD = bC
		aj = ai
		goto ab
	}
	h = 0
	i = e
	j = w
	k = g
	l = f
	n = K
	o = ai
	goto e
u:
	cy = *(*int32)(unsafe.Add(a, uint32(d+52)))
	h = cy
	i = e
	j = w
	k = g
	l = f
	n = K
	o = aj
	goto e
k:
	bI = 0
	bJ = base.B2i32(h == bI)
	bK = base.B2i32(v == bI)
	if v != 0 {
		am = L
		an = bK
		ao = i
		aI = P
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = bJ
		goto i
	}
	if h == 0 {
		am = L
		an = bK
		ao = i
		aI = P
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = bJ
		goto i
	}
	cz = 0
	bL = *(*int32)(unsafe.Add(a, _consts[61]))
	x = Fn3310(m, 16931737)
	a = m.M
	if x != 0 {
		goto ac
	}
	bS = -1
ad:
	if bS < 0 {
		c = cz
		goto a
	}
	av = L
	aw = h
	ax = i
	aJ = P
	ay = j
	az = k
	aA = l
	aB = n
	aC = o
	goto d
ac:
	al = 0
	cA = *(*int32)(unsafe.Add(a, _consts[62]))
	if bL != 0 {
		goto ae
	}
	bM = cA
af:
	bN = 0
	N = Fn3700(m, x, bM, 1, bN, bN)
	a = m.M
	if N != 0 {
		goto ag
	}
	O = -1
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto v
	}
	Fn2323(m, x)
	a = m.M
v:
	bS = O
	goto ad
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		O = al
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		O = al
		goto g
	}
	Fn2323(m, N)
	a = m.M
	O = al
	goto g
ae:
	bM = bL
	goto af
}
func Fn6768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, bT, b, bU, aL, Q, aM, R, S, p, aN, d, T, U, y, bV int32
	var v, aO, aP, aQ, V, aR, bW, z, bX, bY, bZ, A, aS, b0, aT, b1 int32
	var aU, aV, W, e, aW, aX, b2, aY, X, aZ, a0, b3, a1, Y, a2, a3 int32
	var b4, a4, Z, a5, B, a6, a7, b5, C, b6, b7, b8, D, a8, b9, a9 int32
	var ca, ba, bb, bc, aa, g, bd, cb, E, cc, cd, ce, F, be, cf, bf int32
	var cg, bg, bh, ab, f, bi, bj, bk, ch, ci, ac, bl, ad, bm, bn, bo int32
	var cj, ck, ae, bp, af, bq, cl, G, cm, cn, co, H, br, cp, bs, cq int32
	var bt, bu, ag, w, bv, cr, I, cs, ct, cu, J, bw, cv, bx, cw, by int32
	var bz, ah, K, bA, bB, ai, bC, bD, aj, bE, bF, cx, cy, ak, bG, q int32
	var r, s, t, u, bH, h, i, j, k, l, n, o, L, bI, bJ, bK int32
	var cz, bL, x, al, cA, bM, bN, N, bO, bP, O, bQ, bR, bS, am, an int32
	var ao, ap, aq, ar, as, at, au, cB, cC, av, aw, ax, ay, az, aA, aB int32
	var aC, cD, c, cE, cF, cG int32
	var aD, aE, aF, aG, aH, P, aI, aJ int64
	aK = 0
	bT = m.G0
	b = bT - 224
	m.G0 = b
	if l2 == aK {
		aL = aK
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aL = bU
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aM = 0
	R = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	aD = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	S = l1 + 16
	if S == aM {
		goto h
	}
	if l2 != 0 {
		goto h
	}
	if uint32(Q) < 2 {
		d = S
		goto x
	}
h:
	p = 0
	aN = Fn4625(m, S, Q, l2, p, 19874928, p, 1, p, p, b+160)
	a = m.M
	if aN == p {
		c = p
		goto a
	}
	d = aN
x:
	T = aL + Q
	if T != 0 {
		goto y
	}
	U = 0
	y = 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = bV
	an = y
	ao = 32
	aI = 0
	ap = U
	aq = y
	ar = y
	as = U
	at = U
	au = y
i:
	if an == 0 {
		goto z
	}
	if au != 0 {
		av = am
		aw = 0
		ax = ao
		aJ = aI
		ay = ap
		az = aq
		aA = ar
		aB = as
		aC = at
		goto d
	}
z:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, cC, 16991108)
	a = m.M
	c = cB
a:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cE == 0 {
		goto A
	}
	Fn519(m, b+112)
	a = m.M
A:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cF == 0 {
		goto B
	}
	Fn519(m, b+64)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cG == 0 {
		goto C
	}
	Fn519(m, b+16)
	a = m.M
C:
	m.G0 = b + 224
	return c
d:
	cD = Fn6760(m, l0, aw, ax, b+112, b+64, b+16, az, aA, av, aJ, ay, aB, aC)
	a = m.M
	c = cD
	goto a
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		V = T
		goto j
	}
	aO = T + -1
	if aO != 0 {
		V = aO
		goto j
	}
	aP = 0
	aQ = 1
	q = 32
	r = aP
	s = aQ
	t = aQ
	u = aP
b:
	bH = 0
	h = bH
	i = q
	j = r
	k = s
	l = t
	n = u
	o = bH
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto k
	}
	if h != 0 {
		goto k
	}
	av = L
	aw = v
	ax = i
	aJ = P
	ay = j
	az = k
	aA = l
	aB = n
	aC = o
	goto d
j:
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aR != 0 {
		goto D
	}
	W = V
	e = 32
E:
	aW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aW == 0 {
		X = W
		goto F
	}
	aX = 0
	b2 = Fn524(m, aW, b+112, aX)
	a = m.M
	if b2 != 0 {
		c = aX
		goto a
	}
	aY = W + -1
	if aY == 0 {
		B = e
		goto c
	}
	X = aY
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aZ == 0 {
		Y = X
		goto G
	}
	a0 = 0
	b3 = Fn524(m, aZ, b+64, a0)
	a = m.M
	if b3 != 0 {
		c = a0
		goto a
	}
	a1 = X + -1
	if a1 == 0 {
		B = e
		goto c
	}
	Y = a1
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a2 == 0 {
		Z = Y
		goto H
	}
	a3 = 0
	b4 = Fn524(m, a2, b+16, a3)
	a = m.M
	if b4 != 0 {
		c = a3
		goto a
	}
	a4 = Y + -1
	if a4 == 0 {
		B = e
		goto c
	}
	Z = a4
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if a5 != 0 {
		goto I
	}
	aa = Z
	g = 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bd == 0 {
		ab = aa
		f = 1
		goto l
	}
	cb = m.G0
	E = cb - 16
	m.G0 = E
	cc = Fn1789(m, bd, E+12)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cd == 0 {
		F = cc
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, ce, 16788227)
	a = m.M
	F = -1
K:
	m.G0 = E + 16
	if F != -1 {
		goto m
	}
	be = 0
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if bf == be {
		bg = be
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	bg = cg
L:
	if bg == 0 {
		goto m
	}
	c = 0
	goto a
I:
	b5 = m.G0
	C = b5 - 16
	m.G0 = C
	b6 = Fn1789(m, a5, C+12)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if b7 == 0 {
		D = b6
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, b8, 16788227)
	a = m.M
	D = -1
M:
	m.G0 = C + 16
	if D != -1 {
		goto n
	}
	a8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if a9 == a8 {
		ba = a8
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	ba = ca
N:
	if ba == 0 {
		goto n
	}
	c = 0
	goto a
c:
	a6 = 0
	a7 = 1
	q = B
	r = a6
	s = a7
	t = a7
	u = a6
	goto b
D:
	bW = m.G0
	z = bW - 16
	m.G0 = z
	bX = Fn1789(m, aR, z+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bY == 0 {
		A = bX
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bZ, 16788227)
	a = m.M
	A = -1
O:
	m.G0 = z + 16
	if A != -1 {
		goto P
	}
	aS = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = *(*int32)(unsafe.Add(a, uint32(b0+88)))
	if aT == aS {
		aU = aS
		goto Q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = b1
Q:
	if aU != 0 {
		c = 0
		goto a
	}
P:
	aV = V + -1
	if aV == 0 {
		B = A
		goto c
	}
	W = aV
	e = A
	goto E
n:
	bb = Z + -1
	if bb != 0 {
		aa = bb
		g = D
		goto J
	}
	bc = 0
	q = e
	r = bc
	s = D
	t = 1
	u = bc
	goto b
f:
	bG = 0
	q = e
	r = bG
	s = g
	t = ak
	u = bG
	goto b
l:
	bi = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bi == 0 {
		ad = ab
		goto o
	}
	bj = 0
	bk = Fn1806(m, bi, b+12, 4, 31)
	a = m.M
	if bk < bj {
		ac = bj
		goto p
	}
	if uint32(bk) < 5 {
		ac = 1
		goto p
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, ci, 16876593)
	a = m.M
	ac = ch
p:
	if ac != 0 {
		goto R
	}
	c = 0
	goto a
m:
	bh = aa + -1
	if bh == 0 {
		ak = F
		goto f
	}
	ab = bh
	f = F
	goto l
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bm == 0 {
		af = ad
		goto q
	}
	bn = 0
	bo = Fn1806(m, bm, b, 8, 31)
	a = m.M
	if bo < bn {
		ae = bn
		goto r
	}
	if uint32(bo) < 9 {
		ae = 1
		goto r
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, ck, 16876547)
	a = m.M
	ae = cj
r:
	if ae != 0 {
		goto S
	}
	c = 0
	goto a
R:
	bl = ab + -1
	if bl == 0 {
		ak = f
		goto f
	}
	ad = bl
	goto o
q:
	bq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if bq != 0 {
		goto T
	}
	ag = af
	w = 0
U:
	bv = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if bv == 0 {
		ah = ag
		K = 0
		goto s
	}
	cr = m.G0
	I = cr - 16
	m.G0 = I
	cs = Fn1789(m, bv, I+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ct == 0 {
		J = cs
		goto V
	}
	cu = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, cu, 16788227)
	a = m.M
	J = -1
V:
	m.G0 = I + 16
	if J != -1 {
		goto t
	}
	bw = 0
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if bx == bw {
		by = bw
		goto W
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = cw
W:
	if by == 0 {
		goto t
	}
	c = 0
	goto a
S:
	bp = ad + -1
	if bp == 0 {
		ak = f
		goto f
	}
	af = bp
	goto q
T:
	cl = m.G0
	G = cl - 16
	m.G0 = G
	cm = Fn1789(m, bq, G+12)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cn == 0 {
		H = cm
		goto X
	}
	co = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, co, 16788227)
	a = m.M
	H = -1
X:
	m.G0 = G + 16
	if H != -1 {
		goto Y
	}
	br = 0
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if bs == br {
		bt = br
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = cq
Z:
	if bt != 0 {
		c = 0
		goto a
	}
Y:
	bu = af + -1
	if bu != 0 {
		ag = bu
		w = H
		goto U
	}
	q = e
	r = H
	s = g
	t = f
	u = 0
	goto b
s:
	bA = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bA != 0 {
		goto aa
	}
	bD = ah
	aj = 0
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bE == 0 {
		goto u
	}
	bF = 0
	cx = Fn2345(m, bE)
	a = m.M
	if cx < bF {
		c = bF
		goto a
	}
	if 2 <= uint32(bD) {
		goto u
	}
	h = 0
	i = e
	j = w
	k = g
	l = f
	n = K
	o = aj
	goto e
t:
	bz = ag + -1
	if bz == 0 {
		q = e
		r = w
		s = g
		t = f
		u = J
		goto b
	}
	ah = bz
	K = J
	goto s
aa:
	bB = 0
	ai = Fn2345(m, bA)
	a = m.M
	if ai < bB {
		c = bB
		goto a
	}
	bC = ah + -1
	if bC != 0 {
		bD = bC
		aj = ai
		goto ab
	}
	h = 0
	i = e
	j = w
	k = g
	l = f
	n = K
	o = ai
	goto e
u:
	cy = *(*int32)(unsafe.Add(a, uint32(d+52)))
	h = cy
	i = e
	j = w
	k = g
	l = f
	n = K
	o = aj
	goto e
k:
	bI = 0
	bJ = base.B2i32(h == bI)
	bK = base.B2i32(v == bI)
	if v != 0 {
		am = L
		an = bK
		ao = i
		aI = P
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = bJ
		goto i
	}
	if h == 0 {
		am = L
		an = bK
		ao = i
		aI = P
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = bJ
		goto i
	}
	cz = 0
	bL = *(*int32)(unsafe.Add(a, _consts[61]))
	x = Fn3310(m, 16931737)
	a = m.M
	if x != 0 {
		goto ac
	}
	bS = -1
ad:
	if bS < 0 {
		c = cz
		goto a
	}
	av = L
	aw = h
	ax = i
	aJ = P
	ay = j
	az = k
	aA = l
	aB = n
	aC = o
	goto d
ac:
	al = 0
	cA = *(*int32)(unsafe.Add(a, _consts[62]))
	if bL != 0 {
		goto ae
	}
	bM = cA
af:
	bN = 0
	N = Fn3700(m, x, bM, 1, bN, bN)
	a = m.M
	if N != 0 {
		goto ag
	}
	O = -1
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto v
	}
	Fn2323(m, x)
	a = m.M
v:
	bS = O
	goto ad
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		O = al
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		O = al
		goto g
	}
	Fn2323(m, N)
	a = m.M
	O = al
	goto g
ae:
	bM = bL
	goto af
}
func Fn6989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bO, b, i, an, ao, ap, j, bP, bQ, bR, bS, bT, q, bU, aq, ar int32
	var bV, bW, bX, bY, bZ, as, k, b0, at, b1, r, b2, b3, b4, b5, b6 int32
	var b7, au, s, b8, b9, l, H, I, n, av, t, aw, ax, ay, ca, J int32
	var az, aA, aB, cb, K, aC, aD, cc, L, aE, aF, aG, cd, N, aH, aI int32
	var ce, cf, cg, ch, u, c, v, e, ci, aJ, w, aK, aL, O, aM, P int32
	var aN, aO, aP, x, aQ, cj, aR, ck, Q, aS, cl, R, f, aT, y, aU int32
	var aV, aW, cm, aX, S, aY, cn, T, aZ, a0, a1, co, a2, cp, cq, a3 int32
	var cr, z, U, cs, o, V, A, W, X, a4, a5, a6, Y, a7, ct, a8 int32
	var Z, aa, a9, cu, cv, ba, cw, cx, cy, B, bb, bc, bd, cz, be, ab int32
	var bf, cA, ac, bg, bh, bi, cB, bj, bk, bl, cC, bm, ad, ae, bn, C int32
	var cD, cE, h, cF, bo, bp, af, bq, D, br, bs, ag, bt, ah, bu, bv int32
	var bw, E, bx, cG, by, cH, ai, bz, cI, aj, cJ, ak, g, F, bA, bB int32
	var bC, G, bD, bE, bF, cK, bG, al, bH, cL, am, bI, bJ, bK, cM, bL int32
	var d, bM, bN, p int32
	_, _, _, _, _, _, _ = bS, bY, ci, cl, cx, cF, cI
	bO = m.G0
	b = bO - 80
	m.G0 = b
	if l2 == 0 {
		goto k
	}
	if l3 != 1 {
		goto k
	}
	if l4 == 0 {
		ap = l2
		goto C
	}
k:
	i = 0
	an = 1
	ao = Fn4625(m, l2, l3, i, l4, 19880912, an, an, i, i, b+56)
	a = m.M
	if ao == i {
		p = i
		goto b
	}
	ap = ao
C:
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	bP = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bP == 19611248 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[17]))
	bS = Fn4454(m, bR, 16791310, b+48)
	a = m.M
	p = bQ
b:
	m.G0 = b + 80
	return p
D:
	bT = m.G0
	q = bT - 16
	m.G0 = q
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bU&2 != 0 {
		goto E
	}
	ar = 16893528
F:
	bV = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[17]))
	bY = Fn4454(m, bX, ar, q)
	a = m.M
	as = bW
G:
	m.G0 = q + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	b0 = 19731580
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 76
	at = 16
	b1 = m.G0
	r = b1 - at
	m.G0 = r
	b2 = *(*int32)(unsafe.Add(a, _consts[79]))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+87))))
	if b3&4 == 0 {
		goto l
	}
	if j == 0 {
		goto H
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+84)))
	if b5&536870912 == 0 {
		goto l
	}
H:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + at
	b6 = *(*int32)(unsafe.Add(a, _consts[80]))
	b7 = Fn4610(m, 19731596, b6, j, 0, 16963323, 19880960, r+12)
	a = m.M
	au = b7
I:
	m.G0 = r + 16
	if au != 0 {
		goto J
	}
	d = 0
a:
	bM = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < bM {
		p = d
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, _consts[81])) = bN
	if bN != 0 {
		p = d
		goto b
	}
	Fn2323(m, b0)
	a = m.M
	p = d
	goto b
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	as = bZ
	goto G
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if aq != 0 {
		goto K
	}
	ar = 16899772
	goto F
J:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s != 0 {
		goto L
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, b9, 16965485)
	a = m.M
	d = b8
	goto a
l:
	Fn4503(m, 16938006, 1435)
	a = m.M
	au = 0
	goto I
L:
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
M:
	*(*int32)(unsafe.Add(a, uint32(av))) = s
	if t == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto c
	}
	Fn2323(m, t)
	a = m.M
c:
	if I != 0 {
		goto N
	}
	J = 19619644
O:
	az = J & -2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aA + 1
P:
	aB = l0 + 12
	cb = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	K = cb & -2
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	if aD != 0 {
		goto m
	}
	Fn2323(m, K)
	a = m.M
m:
	if H != 0 {
		goto Q
	}
	L = 19619644
R:
	aE = L & -2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF + 1
S:
	aG = l0 + 16
	cd = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = L
	N = cd & -2
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto n
	}
	Fn2323(m, N)
	a = m.M
n:
	if n|l == 0 {
		d = 19619644
		goto a
	}
	if l == 0 {
		goto T
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+87))))
	if cf&2 != 0 {
		goto U
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, ch, 16785145)
	a = m.M
	d = cg
	goto a
N:
	ca = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = I&-2 | base.B2i32(ca == 19608672)
	goto O
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(H+4)))
	L = H&-2 | base.B2i32(cc == 19608672)
	goto R
o:
	F = *(*int32)(unsafe.Add(a, uint32(ak)))
	if n == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bA + 1
p:
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	if F == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bC
	if bC != 0 {
		goto d
	}
	Fn2323(m, F)
	a = m.M
d:
	if g == 0 {
		goto V
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto e
	}
	Fn2323(m, G)
	a = m.M
e:
	bF = g + 4
	cK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cK < 1 {
		goto W
	}
	bG = 0
	al = bG
	bH = bG
X:
	cL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	am = *(*int32)(unsafe.Add(a, uint32(cL+al)))
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bJ
	if bJ != 0 {
		goto q
	}
	Fn2323(m, am)
	a = m.M
q:
	bK = bH + 1
	cM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bK < cM {
		al = al + 4
		bH = bK
		goto X
	}
W:
	bL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bL == g+16 {
		goto Y
	}
	Fn2582(m, bL)
	a = m.M
Y:
	Fn2582(m, g)
	a = m.M
V:
	d = 19619644
	goto a
T:
	ae = 0
	bn = l0 + 20
	C = *(*int32)(unsafe.Add(a, uint32(bn)))
	if C == ae {
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cE = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bp = cD
	af = C
	bq = cE
aa:
	D = bq + ae
	if D <= bp {
		goto r
	}
	br = 3
	if D < 9 {
		goto ab
	}
	bs = 6
ac:
	ag = D>>(uint(br)%32) + D + bs
	if 536870911 < uint32(ag) {
		goto s
	}
	bt = 1
	if uint32(bt) < uint32(ag) {
		goto ad
	}
	ah = bt
ae:
	bu = ah << 2
	bv = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if bv == af+16 {
		goto af
	}
	bw = Fn2581(m, bv, bu)
	a = m.M
	if bw != 0 {
		ai = bw
		goto f
	}
s:
	cI = Fn4493(m)
	a = m.M
	aj = -1
t:
	if aj != 0 {
		d = ae
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ak = cJ
	g = 0
	goto o
U:
	u = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l+8)))
	e = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	if e != 0 {
		goto ag
	}
	ci = Fn4493(m)
	a = m.M
	R = -1
u:
	if R == 0 {
		goto ah
	}
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
		goto v
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aT
	if f == aT {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto g
	}
	Fn2323(m, y)
	a = m.M
g:
	aW = f + 4
	cm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cm < 1 {
		goto ai
	}
	aX = 0
	S = aX
	aY = aX
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(f+12)))
	T = *(*int32)(unsafe.Add(a, uint32(cn+S)))
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a0
	if a0 != 0 {
		goto w
	}
	Fn2323(m, T)
	a = m.M
w:
	a1 = aY + 1
	co = *(*int32)(unsafe.Add(a, uint32(aW)))
	if a1 < co {
		S = S + 4
		aY = a1
		goto aj
	}
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a2 == f+16 {
		goto ak
	}
	Fn2582(m, a2)
	a = m.M
ak:
	Fn2582(m, f)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
	d = 0
	goto a
ah:
	if c == 0 {
		goto al
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
al:
	a3 = 0
	if a3 < v {
		goto am
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ad = cr
an:
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = v
	ak = ad
	g = c
	goto o
ao:
	w = 0 + v
	if w <= aJ {
		goto x
	}
	aK = 3
	if w < 9 {
		goto ap
	}
	aL = 6
aq:
	O = w>>(uint(aK)%32) + w + aL
	if 536870911 < uint32(O) {
		goto y
	}
	aM = 1
	if uint32(aM) < uint32(O) {
		goto ar
	}
	P = aM
as:
	aN = P << 2
	aO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aO == e+16 {
		goto at
	}
	aP = Fn2581(m, aO, aN)
	a = m.M
	if aP != 0 {
		Q = aP
		goto h
	}
y:
	cl = Fn4493(m)
	a = m.M
	R = -1
	goto u
ag:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = e + 16
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aJ
	goto ao
x:
	R = 0
	goto u
ap:
	aL = aK
	goto aq
ar:
	P = O
	goto as
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = Q
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = P
	goto x
at:
	x = Fn2579(m, aN)
	a = m.M
	if x == 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = cj << 2
	if aR == 0 {
		Q = x
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	base.MemoryCopy(m, x, ck, aR)
	Q = x
	goto h
am:
	z = a3
	U = 0
au:
	cs = *(*int32)(unsafe.Add(a, uint32(l+12)))
	o = *(*int32)(unsafe.Add(a, uint32(cs+z)))
	V = *(*int32)(unsafe.Add(a, uint32(o+4)))
	A = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if V == A {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if W != 0 {
		goto av
	}
	X = V
aw:
	if X != A {
		goto ax
	}
	aa = 1
A:
	if aa != 0 {
		goto z
	}
	a9 = 4
	cu = *(*int32)(unsafe.Add(a, uint32(o+a9)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	ba = 0
	cw = *(*int32)(unsafe.Add(a, _consts[17]))
	cx = Fn4454(m, cw, 17031177, b)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(cy+a9))) = U
	if c == ba {
		goto ay
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto i
	}
	Fn2323(m, B)
	a = m.M
i:
	bd = c + 4
	cz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cz < 1 {
		goto az
	}
	be = 0
	ab = be
	bf = be
aA:
	cA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(cA+ab)))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh
	if bh != 0 {
		goto B
	}
	Fn2323(m, ac)
	a = m.M
B:
	bi = bf + 1
	cB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bi < cB {
		ab = ab + 4
		bf = bi
		goto aA
	}
az:
	bj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bj == c+16 {
		goto aB
	}
	Fn2582(m, bj)
	a = m.M
aB:
	Fn2582(m, c)
	a = m.M
ay:
	d = ba
	goto a
aC:
	ad = bl
	goto an
z:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bk + 1
aD:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cC = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	*(*int32)(unsafe.Add(a, uint32(cC+z))) = o
	bm = U + 1
	if v != bm {
		z = z + 4
		U = bm
		goto au
	}
	goto aC
j:
	aa = Z
	goto A
av:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if a6 < 1 {
		Z = a5
		goto j
	}
	Y = W + 16
	a7 = a6
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ct == A {
		goto aF
	}
	a8 = a7 + -1
	if a8 == 0 {
		Z = a5
		goto j
	}
	Y = Y + 4
	a7 = a8
	goto aE
aG:
	Z = base.B2i32(A == 19638760)
	goto j
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(X+128)))
	if a4 != 0 {
		X = a4
		goto aw
	}
	goto aG
aF:
	aa = 1
	goto A
Z:
	h = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn))) = h
	if h == 0 {
		cF = Fn4493(m)
		a = m.M
		aj = -1
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+12))) = h + 16
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bo
	bp = bo
	af = h
	bq = 0
	goto aa
r:
	aj = 0
	goto t
ab:
	bs = br
	goto ac
ad:
	ah = ag
	goto ae
f:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(bz+12))) = ai
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = ah
	goto r
af:
	E = Fn2579(m, bu)
	a = m.M
	if E == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cG = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = cG << 2
	if by == 0 {
		ai = E
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	base.MemoryCopy(m, E, cH, by)
	ai = E
	goto f
}
func Fn7443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, bY, bZ, b0, D, b1, X, o, aD, aE, aF, E, b2, b3, b4 int32
	var b5, b6, Y, k, aG, b7, aH, Z, b8, b9, aI, ca, cb, aJ, aK, aa int32
	var cc, ab, aL, cd, ce, cf, r, ac, aM, F, G, cg, ch, aN, p, aO int32
	var aP, aQ, aR, ad, aS, ci, aT, cj, c, ck, ae, af, h, e, cl, cm int32
	var H, cn, I, co, J, cp, ag, s, aU, aV, aW, aX, ah, aY, aZ, a0 int32
	var ai, a1, a2, cq, x, aj, cr, cs, K, ct, L, cu, N, cv, ak, t int32
	var a3, a4, a5, a6, al, a7, a8, a9, am, ba, bb, cw, y, O, cx, u int32
	var cy, cz, cA, cB, bc, cC, cD, cE, cF, cG, cH, g, cI, cJ, bd, cK int32
	var be, an, cL, cM, ao, bf, bg, cN, ap, bh, bi, cO, cP, i, d, cQ int32
	var cR, P, cS, Q, cT, R, cU, aq, v, bj, bk, bl, bm, ar, bn, bo int32
	var bp, as, bq, br, cV, z, at, cW, cX, S, cY, T, cZ, U, c0, au int32
	var w, bs, bt, bu, bv, av, bw, bx, by, aw, bz, bA, c1, A, j, c2 int32
	var c3, c4, c5, c6, q, bB, c7, bC, B, ax, f, c8, c9, bD, da, bE int32
	var ay, db, dc, az, bF, bG, dd, aA, bH, de, aB, df, dg, bI, bJ, bK int32
	var bL, bM, V, bN, bO, bP, bQ, bR, l, aC, dh, di, n, C, dj, bS int32
	var bT, bU, W, bV, bW int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	_, _, _, _ = bZ, cP, dg, di
	bX = m.G0
	b = bX - 80
	m.G0 = b
	if l3 == 0 {
		goto E
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	dk = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	dl = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	dn = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do
	dp = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	X = bY
s:
	o = 0
	aD = Fn4625(m, l1, l2, o, l3, 19891856, o, 1, o, o, b+76)
	a = m.M
	if aD == o {
		n = o
		C = o
		goto k
	}
	aE = aD
	aF = X
F:
	E = 0
	if l2 == E-aF {
		Y = E
		k = E
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	b3 = Fn7433(m, b2, b+16)
	a = m.M
	if b3 != 0 {
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = b4
	C = 0
k:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	Fn2582(m, dj)
	a = m.M
	if n == bS {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto n
	}
	Fn2323(m, n)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto o
	}
	Fn2323(m, W)
	a = m.M
o:
	m.G0 = b + 80
	return C
E:
	D = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	dr = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	if l1 == D {
		X = D
		goto s
	}
	if uint32(l2) < 2 {
		aE = l1
		aF = D
		goto F
	}
	X = D
	goto s
t:
	if k != 0 {
		goto H
	}
	aG = 19619644
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	b7 = m.G0
	aH = 16
	Z = b7 - aH
	m.G0 = Z
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = b
	b9 = Fn5582(m, b8, 16840272, 16963679, b)
	a = m.M
	m.G0 = Z + aH
	if b9 < 0 {
		n = k
		C = E
		goto k
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = aI
	if Y != 0 {
		goto J
	}
	aJ = 17002941
	aK = aI
K:
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, aa)
	a = m.M
	cc = m.G0
	ab = cc - 16
	m.G0 = ab
	aL = Fn9258(m, aJ, ab+12, 19949976, 19949980, 1)
	a = m.M
	if aL != -1 {
		goto L
	}
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	r = cd
M:
	m.G0 = ab + 16
	if aa != 0 {
		goto N
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Y = b6
	k = b5
	goto t
H:
	aG = k
	goto I
J:
	ca = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+84)))
	aJ = Y
	aK = int32(uint32(cb&134217728) >> 27)
	goto K
L:
	ce = *(*int32)(unsafe.Add(a, _consts[90]))
	cf = Fn9239(m, aL, ce)
	a = m.M
	r = cf
	goto M
O:
	if r == 0 {
		goto P
	}
	ac = 0
	aM = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[8])))
	if G == aM {
		goto Q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[8]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9]))) = ch + -1
	Fn2386(m, G)
	a = m.M
	p = G
R:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+3836)))
	aQ = aP + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ad = p + -8
	*(*int32)(unsafe.Add(a, uint32(aR))) = ad
	aS = p + -4
	ci = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR | ci&3
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ac
	aT = aO + 3824
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ad
	c = p
S:
	if c == 0 {
		l = ac
		goto a
	}
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = ck
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, ae)
	a = m.M
	af = Fn9164(m, r)
	a = m.M
	if ae != 0 {
		goto T
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn5299(m, aa)
	a = m.M
	goto O
a:
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, aC)
	a = m.M
	dh = Fn9163(m, r)
	a = m.M
	di = Fn9191(m, dh)
	a = m.M
	if aC != 0 {
		goto U
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2323(m, c)
	a = m.M
	l = 0
	goto a
u:
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto v
	}
	Fn2323(m, V)
	a = m.M
v:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		l = bP
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		l = bP
		goto a
	}
	goto p
w:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		l = bK
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM == 0 {
		goto p
	}
	l = bK
	goto a
q:
	de = *(*int32)(unsafe.Add(a, _consts[29]))
	if de != 0 {
		goto V
	}
	l = c
	goto a
W:
	i = af
X:
	d = i + 9
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cQ != 46 {
		goto x
	}
	if d&3 == 0 {
		v = d
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cR != 0 {
		goto Y
	}
	at = d - d
Z:
	if at == 1 {
		goto l
	}
	if at != 2 {
		goto x
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	if cW&255 == 46 {
		goto l
	}
x:
	if d&3 == 0 {
		w = d
		goto c
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cX != 0 {
		goto aa
	}
	j = d - d
ab:
	if -1 < j {
		goto ac
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, c3, 16883995)
	a = m.M
	f = c2
d:
	if f == 0 {
		goto w
	}
	if f == 0 {
		goto y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+84)))
	if c9&33554432 == 0 {
		goto y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bD + 1
ad:
	da = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bE = c + 8
	ay = *(*int32)(unsafe.Add(a, uint32(bE)))
	if da <= ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ay + 1
	db = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(db+ay<<2))) = f
	az = 0
z:
	if az != 0 {
		V = f
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = dd
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, aA)
	a = m.M
	bH = Fn9164(m, r)
	a = m.M
	if aA != 0 {
		goto af
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bi = 0
	cO = *(*int32)(unsafe.Add(a, _consts[91]))
	cP = Fn4495(m, cO, k, bi)
	a = m.M
	n = k
	C = bi
	goto k
ag:
	c = aM
	goto S
Q:
	aN = Fn4588(m, 19608672)
	a = m.M
	if aN == 0 {
		goto ag
	}
	p = aN
	goto R
ah:
	if af == 0 {
		goto q
	}
	if aK != 0 {
		goto W
	}
	h = af
ai:
	e = h + 9
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cl != 46 {
		goto A
	}
	if e&3 == 0 {
		s = e
		goto e
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cm != 0 {
		goto aj
	}
	aj = e - e
ak:
	if aj == 1 {
		goto m
	}
	if aj != 2 {
		goto A
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	if cr&255 == 46 {
		goto m
	}
A:
	if e&3 == 0 {
		t = e
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cs != 0 {
		goto al
	}
	O = e - e
am:
	cx = 0
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	if cy == cx {
		goto an
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93])))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
	cB = Fn3308(m, e, O, cz, cA, 0)
	a = m.M
	g = cB
B:
	if g == 0 {
		goto w
	}
	if g == 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+84)))
	if cJ&33554432 == 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	be = c + 8
	an = *(*int32)(unsafe.Add(a, uint32(be)))
	if cK <= an {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = an + 1
	cL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(cL+an<<2))) = g
	ao = 0
D:
	if ao != 0 {
		V = g
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto m
	}
	Fn2323(m, g)
	a = m.M
m:
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = cN
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, ap)
	a = m.M
	bh = Fn9164(m, r)
	a = m.M
	if ap != 0 {
		goto aq
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn5299(m, ae)
	a = m.M
	goto ah
g:
	aj = x - e
	goto ak
e:
	aU = s + -5
	aV = s + -4
ar:
	aW = 4
	aX = aU + aW
	ah = aV + aW
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	aZ = -2139062144
	if (16843008-aY|aY)&aZ == aZ {
		aU = aX
		aV = ah
		goto ar
	}
	a0 = aX
	ai = ah
as:
	a1 = 1
	a2 = a0 + a1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cq != 0 {
		a0 = a2
		ai = ai + a1
		goto as
	}
	x = a2
	goto g
aj:
	H = h + 10
	if H&3 == 0 {
		s = H
		goto e
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cn == 0 {
		x = H
		goto g
	}
	I = h + 11
	if I&3 == 0 {
		s = I
		goto e
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if co == 0 {
		x = I
		goto g
	}
	J = h + 12
	if J&3 == 0 {
		s = J
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cp == 0 {
		x = J
		goto g
	}
	ag = h + 13
	if ag&3 != 0 {
		x = ag
		goto g
	}
	s = ag
	goto e
h:
	O = y - e
	goto am
f:
	a3 = t + -5
	a4 = t + -4
at:
	a5 = 4
	a6 = a3 + a5
	al = a4 + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	a8 = -2139062144
	if (16843008-a7|a7)&a8 == a8 {
		a3 = a6
		a4 = al
		goto at
	}
	a9 = a6
	am = al
au:
	ba = 1
	bb = a9 + ba
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cw != 0 {
		a9 = bb
		am = am + ba
		goto au
	}
	y = bb
	goto h
al:
	K = h + 10
	if K&3 == 0 {
		t = K
		goto f
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ct == 0 {
		y = K
		goto h
	}
	L = h + 11
	if L&3 == 0 {
		t = L
		goto f
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cu == 0 {
		y = L
		goto h
	}
	N = h + 12
	if N&3 == 0 {
		t = N
		goto f
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cv == 0 {
		y = N
		goto h
	}
	ak = h + 13
	if ak&3 != 0 {
		y = ak
		goto h
	}
	t = ak
	goto f
an:
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[95])))
	if bc != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
		cD = Fn3339(m, e, O, bc, cC)
		a = m.M
		g = cD
		goto B
	}
	cE = Fn5310(m, u)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(cE+76)))
	cG = Fn3358(m, cF)
	a = m.M
	cH = Fn3371(m, e, O, cG, 0)
	a = m.M
	g = cH
	goto B
C:
	Fn4503(m, 16937432, 569)
	a = m.M
	ao = -1
	goto D
ap:
	cM = Fn1700(m, c, g)
	a = m.M
	ao = cM
	goto D
av:
	if bh != 0 {
		h = bh
		goto ai
	}
	goto q
aq:
	Fn5299(m, ap)
	a = m.M
	goto av
i:
	at = z - d
	goto Z
b:
	bj = v + -5
	bk = v + -4
aw:
	bl = 4
	bm = bj + bl
	ar = bk + bl
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	bo = -2139062144
	if (16843008-bn|bn)&bo == bo {
		bj = bm
		bk = ar
		goto aw
	}
	bp = bm
	as = ar
ax:
	bq = 1
	br = bp + bq
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cV != 0 {
		bp = br
		as = as + bq
		goto ax
	}
	z = br
	goto i
Y:
	P = i + 10
	if P&3 == 0 {
		v = P
		goto b
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cS == 0 {
		z = P
		goto i
	}
	Q = i + 11
	if Q&3 == 0 {
		v = Q
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cT == 0 {
		z = Q
		goto i
	}
	R = i + 12
	if R&3 == 0 {
		v = R
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cU == 0 {
		z = R
		goto i
	}
	aq = i + 13
	if aq&3 != 0 {
		z = aq
		goto i
	}
	v = aq
	goto b
j:
	j = A - d
	goto ab
c:
	bs = w + -5
	bt = w + -4
ay:
	bu = 4
	bv = bs + bu
	av = bt + bu
	bw = *(*int32)(unsafe.Add(a, uint32(av)))
	bx = -2139062144
	if (16843008-bw|bw)&bx == bx {
		bs = bv
		bt = av
		goto ay
	}
	by = bv
	aw = av
az:
	bz = 1
	bA = by + bz
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c1 != 0 {
		by = bA
		aw = aw + bz
		goto az
	}
	A = bA
	goto j
aa:
	S = i + 10
	if S&3 == 0 {
		w = S
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cY == 0 {
		A = S
		goto j
	}
	T = i + 11
	if T&3 == 0 {
		w = T
		goto c
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cZ == 0 {
		A = T
		goto j
	}
	U = i + 12
	if U&3 == 0 {
		w = U
		goto c
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if c0 == 0 {
		A = U
		goto j
	}
	au = i + 13
	if au&3 != 0 {
		A = au
		goto j
	}
	w = au
	goto c
ac:
	if d == 0 {
		goto aA
	}
	if j == 1 {
		c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		f = c4*24 + 19690980
		goto d
	}
aA:
	if j == 0 {
		f = 19690960
		goto d
	}
	if !(uint32(j) < 2147483631) {
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, c6, 16905618)
		a = m.M
		f = c5
		goto d
	}
	q = Fn2589(m, j+17)
	a = m.M
	if q == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19575216
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bB + 1
aC:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = j
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(q+j+16))) = uint8(c7)
	B = q
aD:
	if d == 0 {
		ax = B
		goto r
	}
	if j == 0 {
		ax = B
		goto r
	}
	base.MemoryCopy(m, B+16, d, j)
	f = B
	goto d
r:
	f = ax
	goto d
aB:
	bC = Fn4493(m)
	a = m.M
	if bC != 0 {
		B = bC
		goto aD
	}
	ax = 0
	goto r
y:
	Fn4503(m, 16937432, 569)
	a = m.M
	az = -1
	goto z
ae:
	dc = Fn1700(m, c, f)
	a = m.M
	az = dc
	goto z
aE:
	if bH != 0 {
		i = bH
		goto X
	}
	goto q
af:
	Fn5299(m, aA)
	a = m.M
	goto aE
V:
	aB = 0
	df = *(*int32)(unsafe.Add(a, _consts[91]))
	dg = Fn4495(m, df, k, aB)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		l = aB
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		l = aB
		goto a
	}
	goto p
aF:
	n = k
	C = l
	goto k
U:
	Fn5299(m, aC)
	a = m.M
	goto aF
}
func Fn7515(m *base.Module, l0 int32) int32 {
	a := m.M
	var b5, l, N, c, al, aL, b6, b7, aM, aN, b8, aO, aP, aQ, aR, aS int32
	var am, b9, ca, i, cb, j, cc, O, cd, P, ce, Q, cf, an, p, aT int32
	var aU, aV, aW, ao, aX, aY, aZ, ap, a0, a1, cg, z, h, ch, aq, ci int32
	var a2, ar, cj, ck, a3, a4, a5, R, S, as, cl, A, b, q, B, C int32
	var d, T, cm, a6, a7, D, r, cn, a8, a9, co, ba, U, at, bb, bc int32
	var bd, be, V, cp, bf, bg, E, s, cq, bh, au, cr, cs, av, ct, W int32
	var cu, bi, bj, cv, cw, cx, cy, bk, cz, cA, e, X, bl, cB, cC, bm int32
	var f, cD, Y, cE, Z, cF, bn, aa, cG, aw, t, bo, bp, bq, br, ax int32
	var bs, bt, bu, ay, bv, bw, cH, F, bx, n, by, cI, ab, cJ, ac, cK int32
	var bz, ad, cL, az, u, bA, bB, bC, bD, aA, bE, bF, bG, aB, bH, bI int32
	var cM, G, bJ, bK, bL, H, cN, cO, cP, bM, cQ, cR, aC, cS, g, cT int32
	var cU, cV, cW, cX, v, cY, cZ, c0, c1, bN, c2, c3, c4, c5, c6, c7 int32
	var aD, c8, aE, w, c9, da, db, dc, bO, dd, de, df, dg, dh, di, aF int32
	var dj, dk, dl, dm, dn, o, bP, do, bQ, I, aG, x, J, dp, dq, dr int32
	var k, ds, bR, bS, aH, ae, bT, af, dt, bU, du, dv, dw, dx, dy, dz int32
	var dA, bV, bW, aI, bX, ag, aJ, bY, bZ, b0, ah, ai, dB, b1, b2, K int32
	var y, dC, b3, aK, dD, dE, aj int32
	var ak, dF, L, b4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b6, cm, cn, cp, cq, cs, cy, cO, cP, cS, dw, dA, dB, dC, dE
	b5 = m.G0
	l = b5 - 256
	m.G0 = l
	N = 1
	c = l0 + 72
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al != 0 {
		goto D
	}
	aL = N
E:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aL)
	if al != 0 {
		b6 = Fn5057(m, c, -1, 1)
		a = m.M
	}
	ak = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if b7 != 0 {
		goto F
	}
	aO = 0
G:
	aP = 0
	A = N
	L = ak
	b = l
	q = aO
	B = aP
	C = 1
	d = aP
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cm = base.B2i32(T == 1)
	if T == 1 {
		goto H
	}
	a6 = T
I:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a6)
	if T == 1 {
		goto r
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a7&1 == 0 {
		goto s
	}
	D = a7
J:
	if D&2 == 0 {
		goto K
	}
	Fn5157(m, c, 1905, c)
	a = m.M
r:
	if C != 0 {
		goto L
	}
	a9 = l0 + 73
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if co == 0 {
		goto i
	}
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	U = l0 + 72
	at = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if at != 0 {
		goto M
	}
	bb = ba
N:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bb)
	if at != 0 {
		goto i
	}
	bc = l0 + 68
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = be
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cp = base.B2i32(V == 1)
	if V == 1 {
		goto O
	}
	bf = V
P:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bf)
	if V == 1 {
		goto t
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bg&1 == 0 {
		goto u
	}
	E = bg
Q:
	if E&2 == 0 {
		goto R
	}
	Fn5157(m, c, 1905, c)
	a = m.M
t:
	if bd == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, au)
	a = m.M
	cr = Fn9163(m, bd)
	a = m.M
	cs = Fn9191(m, cr)
	a = m.M
	if au != 0 {
		goto S
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aL = al
	goto E
T:
	aQ = 0
	aR = l0 + 68
	aS = aQ
U:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, am)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = Fn9164(m, ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, _consts[29]))
	if am != 0 {
		goto V
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aM = 0
	aN = l0 + 73
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if b8 == aM {
		goto T
	}
	aO = aM
	goto G
m:
	if uint32(h) < 256 {
		S = l
		goto v
	}
	a4 = 1
	a5 = Fn2575(m, h+a4)
	a = m.M
	if a5 != 0 {
		S = a5
		goto v
	}
	R = 0
	A = R
	L = ak
	b = R
	q = R
	B = R
	C = a4
	d = h
	goto h
W:
	a3 = 0
	A = 1
	L = ak
	b = l
	q = a3
	B = a3
	C = aq
	d = ar
	goto h
X:
	if i != 0 {
		goto Y
	}
	A = N
	L = ak
	b = l
	q = cb
	B = aQ
	C = 1
	d = aS
	goto h
V:
	Fn5299(m, am)
	a = m.M
	goto X
Y:
	j = i + 9
	if j&3 == 0 {
		p = j
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cc != 0 {
		goto Z
	}
	h = j - j
aa:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ch != 46 {
		goto m
	}
	aq = 1
	if h == aq {
		ar = aq
		goto ab
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	if ci != 46 {
		goto m
	}
	a2 = 2
	if h != a2 {
		goto m
	}
	ar = a2
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cj == 0 {
		goto ac
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ck == 0 {
		aS = ar
		goto U
	}
ac:
	goto W
b:
	h = z - j
	goto aa
a:
	aT = p + -5
	aU = p + -4
ad:
	aV = 4
	aW = aT + aV
	ao = aU + aV
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	aY = -2139062144
	if (16843008-aX|aX)&aY == aY {
		aT = aW
		aU = ao
		goto ad
	}
	aZ = aW
	ap = ao
ae:
	a0 = 1
	a1 = aZ + a0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cg != 0 {
		aZ = a1
		ap = ap + a0
		goto ae
	}
	z = a1
	goto b
Z:
	O = i + 10
	if O&3 == 0 {
		p = O
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cd == 0 {
		z = O
		goto b
	}
	P = i + 11
	if P&3 == 0 {
		p = P
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ce == 0 {
		z = P
		goto b
	}
	Q = i + 12
	if Q&3 == 0 {
		p = Q
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cf == 0 {
		z = Q
		goto b
	}
	an = i + 13
	if an&3 != 0 {
		z = an
		goto b
	}
	p = an
	goto a
v:
	if h == 0 {
		goto af
	}
	base.MemoryCopy(m, S, j, h)
af:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(S+h))) = uint8(as)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	dF = *(*int64)(unsafe.Add(a, uint32(i)))
	A = N
	L = dF
	b = S
	q = as
	B = cl
	C = as
	d = h
	goto h
H:
	a6 = 0
	goto I
s:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	goto s
K:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cn = base.B2i32(r == D&255)
	if r == D&255 {
		goto ah
	}
	a8 = r
ai:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a8)
	if r == D&255 {
		goto r
	}
	if r&1 != 0 {
		D = r
		goto J
	}
	goto ag
ah:
	a8 = 0
	goto ai
j:
	m.G0 = l + 256
	return aj
k:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+73))) = uint8(bX)
	ag = l0 + 72
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aJ != 0 {
		goto aj
	}
	bY = bX
ak:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bY)
	if aJ != 0 {
		aj = 0
		goto j
	}
	bZ = l0 + 68
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	dB = base.B2i32(ai == 1)
	if ai == 1 {
		goto al
	}
	b1 = ai
am:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(b1)
	if ai == 1 {
		goto w
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b2&1 == 0 {
		goto x
	}
	K = b2
an:
	if K&2 == 0 {
		goto ao
	}
	Fn5157(m, c, 1905, c)
	a = m.M
w:
	if b0 == 0 {
		aj = ah
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, aK)
	a = m.M
	dD = Fn9163(m, b0)
	a = m.M
	dE = Fn9191(m, dD)
	a = m.M
	if aK != 0 {
		goto ap
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if b == l {
		goto aq
	}
	Fn2578(m, b)
	a = m.M
aq:
	if aI != 0 {
		aj = aI
		goto j
	}
	goto k
l:
	aI = 0
	goto y
n:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
	goto l
L:
	if A != 0 {
		goto ar
	}
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	dw = Fn1228(m, dv)
	a = m.M
	goto k
i:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ct = m.G0
	W = ct - 16
	m.G0 = W
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(av+85))))
	if cu&2 != 0 {
		goto as
	}
	bj = 16893528
at:
	cv = *(*int32)(unsafe.Add(a, uint32(av+12)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[17]))
	cy = Fn4454(m, cx, bj, W)
	a = m.M
	bk = cw
au:
	m.G0 = W + 16
	cz = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	e = Fn2328(m, cA)
	a = m.M
	if e == 0 {
		goto l
	}
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(e+16))) = b4
	X = e + 8
	*(*int64)(unsafe.Add(a, uint32(X))) = b4
	bl = 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
	if cB != bl {
		goto av
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = cC
	g = 0
aw:
	cT = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if cT == 0 {
		goto ax
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+87))))
	if cW&8 != 0 {
		goto ay
	}
ax:
	cX = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	if cY == cX {
		goto az
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	c1 = Fn3308(m, b, d, cZ, c0, 0)
	a = m.M
	aD = c1
z:
	*(*int32)(unsafe.Add(a, uint32(X))) = aD
	if g == 0 {
		goto A
	}
	c8 = 0
	aE = Fn9540(m, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	if c9 == c8 {
		goto aA
	}
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	dc = Fn3308(m, g, aE, da, db, 0)
	a = m.M
	aF = dc
B:
	bT = aF
aB:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bT
A:
	Fn2582(m, g)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(X)))
	if af == 0 {
		goto n
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
	if dt != 1 {
		goto aC
	}
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = af
aE:
	*(*int64)(unsafe.Add(a, uint32(e+32))) = L
	*(*uint8)(unsafe.Add(a, uint32(e+24))) = uint8(B)
	aI = e
	goto y
M:
	bb = at
	goto N
O:
	bf = be
	goto P
u:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	goto u
R:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cq = base.B2i32(s == E&255)
	if s == E&255 {
		goto aG
	}
	bh = s
aH:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bh)
	if s == E&255 {
		goto t
	}
	if s&1 != 0 {
		E = s
		goto Q
	}
	goto aF
aG:
	bh = 0
	goto aH
S:
	Fn5299(m, au)
	a = m.M
	goto i
as:
	bi = *(*int32)(unsafe.Add(a, uint32(av+448)))
	if bi != 0 {
		bk = bi
		goto au
	}
	bj = 16899772
	goto at
av:
	bm = 40
	*(*int32)(unsafe.Add(a, uint32(e+bm))) = -2
	f = *(*int32)(unsafe.Add(a, uint32(l0+bm)))
	if f != 0 {
		goto aI
	}
	n = bl
	by = 17002941
aJ:
	if d != -1 {
		bK = d
		goto aK
	}
	if b&3 == 0 {
		u = b
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cI != 0 {
		goto aL
	}
	bJ = b - b
aM:
	bK = bJ
aK:
	bL = n + bK + 2
	if bL < 0 {
		goto aN
	}
	H = Fn2579(m, bL)
	a = m.M
	if H != 0 {
		goto aO
	}
aN:
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	cO = Fn1228(m, cN)
	a = m.M
	goto n
aI:
	if f&3 == 0 {
		t = f
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cD != 0 {
		goto aP
	}
	bx = f - f
aQ:
	n = bx
	by = f
	goto aJ
e:
	bx = F - f
	goto aQ
d:
	bo = t + -5
	bp = t + -4
aR:
	bq = 4
	br = bo + bq
	ax = bp + bq
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	bt = -2139062144
	if (16843008-bs|bs)&bt == bt {
		bo = br
		bp = ax
		goto aR
	}
	bu = br
	ay = ax
aS:
	bv = 1
	bw = bu + bv
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cH != 0 {
		bu = bw
		ay = ay + bv
		goto aS
	}
	F = bw
	goto e
aP:
	Y = f + 1
	if Y&3 == 0 {
		t = Y
		goto d
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cE == 0 {
		F = Y
		goto e
	}
	Z = f + 2
	if Z&3 == 0 {
		t = Z
		goto d
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cF == 0 {
		F = Z
		goto e
	}
	bn = 3
	aa = f + bn
	if aa&bn == 0 {
		t = aa
		goto d
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cG == 0 {
		F = aa
		goto e
	}
	aw = f + 4
	if aw&3 != 0 {
		F = aw
		goto e
	}
	t = aw
	goto d
f:
	bJ = G - b
	goto aM
c:
	bA = u + -5
	bB = u + -4
aT:
	bC = 4
	bD = bA + bC
	aA = bB + bC
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	bF = -2139062144
	if (16843008-bE|bE)&bF == bF {
		bA = bD
		bB = aA
		goto aT
	}
	bG = bD
	aB = aA
aU:
	bH = 1
	bI = bG + bH
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cM != 0 {
		bG = bI
		aB = aB + bH
		goto aU
	}
	G = bI
	goto f
aL:
	ab = b + 1
	if ab&3 == 0 {
		u = ab
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cJ == 0 {
		G = ab
		goto f
	}
	ac = b + 2
	if ac&3 == 0 {
		u = ac
		goto c
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cK == 0 {
		G = ac
		goto f
	}
	bz = 3
	ad = b + bz
	if ad&bz == 0 {
		u = ad
		goto c
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cL == 0 {
		G = ad
		goto f
	}
	az = b + 4
	if az&3 != 0 {
		G = az
		goto f
	}
	u = az
	goto c
aO:
	cP = Fn9535(m, H, by)
	a = m.M
	if n < 1 {
		aC = n
		goto C
	}
	bM = H + n
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bM+-1))))
	if cQ == 47 {
		aC = n
		goto C
	}
	cR = 47
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(cR)
	aC = n + 1
C:
	cS = Fn9535(m, H+aC, b)
	a = m.M
	g = H
	goto aw
ay:
	if -1 < d {
		goto aV
	}
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dk, 16883995)
	a = m.M
	x = dj
g:
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	if g == 0 {
		goto A
	}
	J = Fn9540(m, g)
	a = m.M
	if uint32(J) < 2147483631 {
		goto aW
	}
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, dq, 16876307)
	a = m.M
	ae = dp
o:
	bT = ae
	goto aB
az:
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	if bN != 0 {
		c2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
		c3 = Fn3339(m, b, d, bN, c2)
		a = m.M
		aD = c3
		goto z
	}
	c4 = Fn5310(m, v)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+76)))
	c6 = Fn3358(m, c5)
	a = m.M
	c7 = Fn3371(m, b, d, c6, 0)
	a = m.M
	aD = c7
	goto z
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	if bO != 0 {
		dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
		de = Fn3339(m, g, aE, bO, dd)
		a = m.M
		aF = de
		goto B
	}
	df = Fn5310(m, w)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(df+76)))
	dh = Fn3358(m, dg)
	a = m.M
	di = Fn3371(m, g, aE, dh, 0)
	a = m.M
	aF = di
	goto B
aV:
	if b == 0 {
		goto aX
	}
	if d == 1 {
		dl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		x = dl*24 + 19690980
		goto g
	}
aX:
	if d == 0 {
		x = 19690960
		goto g
	}
	if !(uint32(d) < 2147483631) {
		dm = 0
		dn = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, dn, 16905618)
		a = m.M
		x = dm
		goto g
	}
	o = Fn2589(m, d+17)
	a = m.M
	if o == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19575216
	bP = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bP {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bP + 1
aZ:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = d
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(o+d+16))) = uint8(do)
	I = o
a0:
	if b == 0 {
		aG = I
		goto p
	}
	if d == 0 {
		aG = I
		goto p
	}
	base.MemoryCopy(m, I+16, b, d)
	x = I
	goto g
p:
	x = aG
	goto g
aY:
	bQ = Fn4493(m)
	a = m.M
	if bQ != 0 {
		I = bQ
		goto a0
	}
	aG = 0
	goto p
aW:
	switch J {
	case 0:
		aH = 19690960
		goto q
	case 1:
		goto a1
	default:
	}
	k = Fn2589(m, J+17)
	a = m.M
	if k != 0 {
		goto a2
	}
	ds = Fn4493(m)
	a = m.M
	ae = ds
	goto o
q:
	ae = aH
	goto o
a1:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ae = dr*24 + 19690980
	goto o
a2:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19575216
	bR = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bR {
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bR + 1
a3:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = J
	bS = J + 1
	if bS == 0 {
		aH = k
		goto q
	}
	base.MemoryCopy(m, k+16, g, bS)
	aH = k
	goto q
aC:
	du = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if du == 0 {
		goto n
	}
	goto aE
ar:
	if q == 0 {
		goto k
	}
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = q
	dy = *(*int32)(unsafe.Add(a, _consts[91]))
	dz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	dA = Fn4495(m, dy, dz, dx)
	a = m.M
	goto k
aj:
	bY = aJ
	goto ak
al:
	b1 = ah
	goto am
x:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	goto x
ao:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dC = base.B2i32(y == K&255)
	if y == K&255 {
		goto a5
	}
	b3 = y
a6:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b3)
	if y == K&255 {
		goto w
	}
	if y&1 != 0 {
		K = y
		goto an
	}
	goto a4
a5:
	b3 = 0
	goto a6
a7:
	aj = ah
	goto j
ap:
	Fn5299(m, aK)
	a = m.M
	goto a7
}
func Fn8007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cn, co, aR, cp, cq, aS, cr, cs, aT, ct, cu, F, an, aU, aV, G int32
	var aW, cv, cw, cx, cy, H, cz, cA, c, ao, d, aX, cB, I, aY, aZ int32
	var J, cC, K, a0, a1, L, cD, N, a2, a3, a4, O, cE, a5, p, k int32
	var l, cF, W, ap, cG, a6, a7, a8, aq, ar, X, z, A, Y, a9, cH int32
	var ba, as, bb, n, cI, cJ, cK, cL, cM, q, bc, cN, bd, P, at, r int32
	var be, cO, cP, cQ, cR, cS, s, bf, cT, bg, Q, au, t, bh, cU, cV int32
	var cW, B, cX, cY, cZ, c0, c1, c2, c3, bi, bj, bk, c4, c5, bl, bm int32
	var c6, bn, av, bo, c7, aw, c8, c9, da, ax, db, dc, bp, bq, br, Z int32
	var aa, dd, de, bs, u, bt, bu, bv, bw, ay, bx, df, by, dg, b, bz int32
	var az, ab, dh, bA, ac, di, dj, dk, dl, dm, v, bB, dn, bC, R, aA int32
	var g, do, dp, bD, dq, bE, aB, dr, ds, aC, ad, bF, bG, bH, bI, bJ int32
	var dt, aD, ae, bK, bL, du, dv, C, bM, bN, aE, aF, dw, bO, dx, aG int32
	var D, S, i, h, bP, T, dy, bQ, o, dz, dA, dB, dC, dD, w, bR int32
	var dE, bS, U, aH, x, af, dF, dG, dH, dI, dJ, y, bT, dK, bU, V int32
	var aI, f, dL, dM, bV, dN, bW, aJ, dO, dP, aK, ag, bX, bY, bZ, b0 int32
	var dQ, dR, aL, j, ah, dS, dT, b1, dU, b2, aM, dV, dW, aN, b3, dX int32
	var ai, dY, dZ, d0, d1, d2, d3, aj, b4, b5, b6, b7, aO, aP, b8, b9 int32
	var d4, ak, d5, d6, d7, d8, d9, ea, ca, e, cb, aQ, al, eb, cc, cd int32
	var ce, E int32
	var cf, ec, cg, ed, ee, ef, eg, eh, ei, ch, ej, ci, cj, ek, am, el int64
	var ck, cl, cm int64
	_, _, _, _, _, _, _ = c1, c4, db, dh, d2, d9, eb
	cn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if cn == 0 {
		goto O
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if co == 0 {
		goto P
	}
	aR = 8
	cp = *(*int32)(unsafe.Add(a, uint32(l0+aR)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aR)))
	G = int32(uint32(cq) >> 31)
k:
	aW = 0
	if G < aW {
		E = aW
		goto c
	}
	if G == 0 {
		goto Q
	}
O:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cv == 0 {
		goto u
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cf == -1 {
		goto u
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(cf-ec) != 0 {
		goto v
	}
u:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cx, 16902298)
	a = m.M
	return cw
c:
	return E
l:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	c = cz + cA
	if H < l1 {
		goto R
	}
	ao = l1
S:
	if -1 < l1 {
		goto T
	}
	d = H
U:
	aX = 0
	if c&3 == aX {
		goto w
	}
	if d == 0 {
		goto w
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cB != 10 {
		goto V
	}
	z = c
	A = d
d:
	Y = z
	a9 = A
W:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cH != 10 {
		goto X
	}
	as = Y
Y:
	if as == 0 {
		goto Z
	}
	bb = as - c
	n = bb + 1
	if -1 < n {
		goto aa
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cJ, 16883995)
	a = m.M
	r = cI
e:
	if r != 0 {
		goto ab
	}
	return 0
v:
	cg = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cg != -1 {
		goto ac
	}
	H = 0
	goto l
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cy != 0 {
		goto v
	}
	H = 0
	goto l
P:
	aS = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aS < cr {
		goto ad
	}
	cs = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ct == cs {
		goto ae
	}
	Fn4467(m, aT, 16930740)
	a = m.M
	return 0
ad:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = Fn2349(m, cu, 19708364)
	a = m.M
	if F == 0 {
		E = aS
		goto c
	}
	an = Fn2345(m, F)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		G = an
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		G = an
		goto k
	}
	Fn2323(m, F)
	a = m.M
	G = an
	goto k
ae:
	Fn4467(m, aT, 16798682)
	a = m.M
	return 0
ac:
	ed = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	H = base.I32_wrap_i64(cg - ed)
	goto l
Z:
	if d != l1 {
		goto af
	}
	if -1 < l1 {
		goto ag
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cP, 16883995)
	a = m.M
	t = cO
f:
	if t != 0 {
		goto ah
	}
	return 0
R:
	ao = H
	goto S
T:
	d = ao
	goto U
m:
	as = 0
	goto Y
b:
	if p == 0 {
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cF == 10 {
		ar = k
		X = l
		goto x
	}
	if uint32(l) < 4 {
		ar = k
		X = l
		goto x
	}
	W = k
	ap = l
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	a6 = cG ^ 168430090
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		z = W
		A = ap
		goto d
	}
	a8 = W + 4
	aq = ap + -4
	if 3 < uint32(aq) {
		W = a8
		ap = aq
		goto ai
	}
	ar = a8
	X = aq
x:
	if X == 0 {
		goto m
	}
	z = ar
	A = X
	goto d
w:
	p = base.B2i32(d != aX)
	k = c
	l = d
	goto b
V:
	I = d + -1
	aY = 0
	aZ = base.B2i32(I != aY)
	J = c + 1
	if J&3 == aY {
		p = aZ
		k = J
		l = I
		goto b
	}
	if I == 0 {
		p = aZ
		k = J
		l = I
		goto b
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cC == 10 {
		z = J
		A = I
		goto d
	}
	K = d + -2
	a0 = 0
	a1 = base.B2i32(K != a0)
	L = c + 2
	if L&3 == a0 {
		p = a1
		k = L
		l = K
		goto b
	}
	if K == 0 {
		p = a1
		k = L
		l = K
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cD == 10 {
		z = L
		A = K
		goto d
	}
	N = d + -3
	a2 = 0
	a3 = base.B2i32(N != a2)
	a4 = 3
	O = c + a4
	if O&a4 == a2 {
		p = a3
		k = O
		l = N
		goto b
	}
	if N == 0 {
		p = a3
		k = O
		l = N
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cE == 10 {
		z = O
		A = N
		goto d
	}
	a5 = d + -4
	p = base.B2i32(a5 != 0)
	k = c + 4
	l = a5
	goto b
X:
	ba = a9 + -1
	if ba != 0 {
		Y = Y + 1
		a9 = ba
		goto W
	}
	goto m
ab:
	be = l0 + 56
	ee = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(be))) = ee + base.I64_extend_i32_s(n)
	return r
aa:
	if c == 0 {
		goto aj
	}
	if n == 1 {
		cK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		r = cK*24 + 19690980
		goto e
	}
aj:
	if n == 0 {
		r = 19690960
		goto e
	}
	if !(uint32(n) < 2147483631) {
		cL = 0
		cM = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, cM, 16905618)
		a = m.M
		r = cL
		goto e
	}
	q = Fn2589(m, bb+18)
	a = m.M
	if q == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19575216
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bc {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bc + 1
al:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = n
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(q+n+16))) = uint8(cN)
	P = q
am:
	if c == 0 {
		at = P
		goto n
	}
	if n == 0 {
		at = P
		goto n
	}
	base.MemoryCopy(m, P+16, c, n)
	r = P
	goto e
n:
	r = at
	goto e
ak:
	bd = Fn4493(m)
	a = m.M
	if bd != 0 {
		P = bd
		goto am
	}
	at = 0
	goto n
af:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	eg = Fn5433(m, 0)
	a = m.M
	cV = Fn5057(m, cU, eg, 0)
	a = m.M
	if cV != 0 {
		goto an
	}
	cW = m.G0
	B = cW - 32
	m.G0 = B
	cX = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	cY = Fn5698(m)
	a = m.M
	if cX != cY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = l0
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[22]))
	c1 = Fn4454(m, c0, 16961528, B)
	a = m.M
	av = cZ
y:
	m.G0 = B + 32
	if av == 0 {
		E = 0
		goto c
	}
an:
	bo = l0 + 100
	c7 = m.G0
	aw = c7 - 16
	m.G0 = aw
	c8 = *(*int32)(unsafe.Add(a, _consts[96]))
	if c8 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 1
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if c9 != 0 {
		goto ap
	}
	da = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(da)
ap:
	ax = 19666336
	db = Fn9331(m, ax)
	a = m.M
	dc = Fn9332(m, ax, 19551284)
	a = m.M
	if dc != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = ax
z:
	bp = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bp
	m.G0 = aw + 16
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	bq = 0
	br = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	if aa == br {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8]))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9]))) = de + -1
	Fn2386(m, aa)
	a = m.M
	u = aa
ar:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = 0
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+3836)))
	bv = bu + 4
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ay = u + -8
	*(*int32)(unsafe.Add(a, uint32(bw))) = ay
	bx = u + -4
	df = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw | df&3
	*(*int32)(unsafe.Add(a, uint32(u+16))) = bq
	*(*int32)(unsafe.Add(a, uint32(u+8))) = bq
	by = bt + 3824
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = dg + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bu
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay
	b = u
as:
	if b != 0 {
		goto at
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = bz
	az = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dh = base.B2i32(ab == 1)
	if ab == 1 {
		goto au
	}
	bA = ab
av:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bA)
	if ab == 1 {
		goto aw
	}
	Fn5083(m, az)
	a = m.M
aw:
	return 0
ah:
	bh = l0 + 56
	ef = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = ef + base.I64_extend_i32_s(l1)
	return t
ag:
	if c == 0 {
		goto ax
	}
	if l1 == 1 {
		cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		t = cQ*24 + 19690980
		goto f
	}
ax:
	if l1 == 0 {
		t = 19690960
		goto f
	}
	if !(uint32(l1) < 2147483631) {
		cR = 0
		cS = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, cS, 16905618)
		a = m.M
		t = cR
		goto f
	}
	s = Fn2589(m, l1+17)
	a = m.M
	if s == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19575216
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bf + 1
az:
	Fn2386(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(s+8))) = l1
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(s+l1+16))) = uint8(cT)
	Q = s
aA:
	if c == 0 {
		au = Q
		goto o
	}
	if l1 == 0 {
		au = Q
		goto o
	}
	base.MemoryCopy(m, Q+16, c, l1)
	t = Q
	goto f
o:
	t = au
	goto f
ay:
	bg = Fn4493(m)
	a = m.M
	if bg != 0 {
		Q = bg
		goto aA
	}
	au = 0
	goto o
ao:
	c2 = *(*int32)(unsafe.Add(a, _consts[7]))
	c3 = Fn5246(m, c2)
	a = m.M
	bi = Fn4657(m)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if c3 == 0 {
		bk = 1
		c4 = Fn5715(m, bj, bk)
		a = m.M
		Fn4658(m, bi)
		a = m.M
		av = bk
		goto y
	}
	c5 = Fn5713(m, bj, 1000000, 0)
	a = m.M
	Fn4658(m, bi)
	a = m.M
	bl = 1
	if c5 == bl {
		av = bl
		goto y
	}
	bm = Fn2336(m, l0)
	a = m.M
	if bm == 0 {
		bn = 16979303
		goto aB
	}
	c6 = Fn3381(m, bm)
	a = m.M
	bn = c6
aB:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bn
	Fn5249(m, 16778512, 16822115, B+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if d < 1 {
		bJ = l1
		goto A
	}
	ac = 0
	if -1 < d {
		goto aC
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dj, 16883995)
	a = m.M
	g = di
g:
	if g == 0 {
		e = ac
		goto a
	}
	if g == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+84)))
	if dp&33554432 == 0 {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bD + 1
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bE = b + 8
	aB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dq <= aB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = aB + 1
	dr = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dr+aB<<2))) = g
	aC = 0
C:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if -1 < aC {
		goto aF
	}
	if 1073741823 < ad {
		e = ac
		goto a
	}
	bF = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		e = ac
		goto a
	}
	Fn2323(m, g)
	a = m.M
	e = ac
a:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = cb
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	eb = base.B2i32(al == 1)
	if al == 1 {
		goto aG
	}
	cc = al
aH:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cc)
	if al == 1 {
		goto aI
	}
	Fn5083(m, aQ)
	a = m.M
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cd {
		E = e
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	if ce != 0 {
		E = e
		goto c
	}
	Fn2323(m, b)
	a = m.M
	E = e
	goto c
aJ:
	b = br
	goto as
aq:
	bs = Fn4588(m, 19608672)
	a = m.M
	if bs == 0 {
		goto aJ
	}
	u = bs
	goto ar
au:
	bA = bz
	goto av
A:
	dt = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dt == 0 {
		goto j
	}
	aD = 0
	ae = Fn8013(m, l0)
	a = m.M
	if ae == aD {
		C = aD
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL
	if bL != 0 {
		goto E
	}
	Fn2323(m, ae)
	a = m.M
E:
	du = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if du == 0 {
		goto aK
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if ei != -1 {
		goto aL
	}
	ch = 0
	dv = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dv == 0 {
		am = ch
		goto p
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if ej == -1 {
		am = ch
		goto p
	}
aL:
	ci = 0
	cj = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if cj < ci {
		am = ci
		goto p
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	am = ek - cj
p:
	el = Fn8014(m, l0, am, 1)
	a = m.M
	ck = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ck
	if el == ck {
		C = aD
		goto D
	}
aK:
	C = 19619644
D:
	if C != 0 {
		goto aM
	}
	e = 0
	goto a
aC:
	if c == 0 {
		goto aN
	}
	if d == 1 {
		dk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		g = dk*24 + 19690980
		goto g
	}
aN:
	if d == 0 {
		g = 19690960
		goto g
	}
	if !(uint32(d) < 2147483631) {
		dl = 0
		dm = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, dm, 16905618)
		a = m.M
		g = dl
		goto g
	}
	v = Fn2589(m, d+17)
	a = m.M
	if v == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 19575216
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bB + 1
aP:
	Fn2386(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(v+8))) = d
	dn = 0
	*(*uint8)(unsafe.Add(a, uint32(v+d+16))) = uint8(dn)
	R = v
aQ:
	if c == 0 {
		aA = R
		goto q
	}
	if d == 0 {
		aA = R
		goto q
	}
	base.MemoryCopy(m, R+16, c, d)
	g = R
	goto g
q:
	g = aA
	goto g
aO:
	bC = Fn4493(m)
	a = m.M
	if bC != 0 {
		R = bC
		goto aQ
	}
	aA = 0
	goto q
B:
	Fn4503(m, 16937432, 569)
	a = m.M
	aC = -1
	goto C
aE:
	ds = Fn1700(m, b, g)
	a = m.M
	aC = ds
	goto C
aF:
	if 1073741823 < ad {
		goto F
	}
	bG = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto F
	}
	Fn2323(m, g)
	a = m.M
F:
	bH = l0 + 56
	eh = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(bH))) = eh + base.I64_extend_i32_u(d)
	if -1 < l1 {
		goto aR
	}
	bI = 0
aS:
	bJ = l1 - bI
	goto A
aR:
	bI = ao
	goto aS
j:
	aE = l0 + 72
	*(*int64)(unsafe.Add(a, uint32(aE))) = -1
	aF = l0 + 48
	dw = *(*int32)(unsafe.Add(a, uint32(aF)))
	bO = l0 + 104
	dx = *(*int32)(unsafe.Add(a, uint32(bO)))
	aG = Fn8012(m, l0, dw, dx)
	a = m.M
	if aG < 1 {
		b8 = aG
		goto G
	}
	D = bJ
	S = aG
aT:
	cl = base.I64_extend_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = cl
	*(*int64)(unsafe.Add(a, uint32(aE))) = cl
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(D) < uint32(S) {
		goto aU
	}
	h = S
aV:
	bP = i + h
	if uint32(bP) <= uint32(i) {
		goto H
	}
	T = 0
aW:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(i+T))))
	if dy == 10 {
		goto aX
	}
	bQ = T + 1
	if uint32(bP) <= uint32(i+bQ) {
		goto H
	}
	T = bQ
	goto aW
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto j
	}
	Fn2323(m, C)
	a = m.M
	goto j
G:
	if b8 != -1 {
		goto aY
	}
	e = 0
	goto a
r:
	Fn2323(m, aO)
	a = m.M
	e = aP
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = cm
	ah = 0
	if j == ah {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+84)))
	if dT&33554432 == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b1 + 1
aZ:
	dU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b2 = b + 8
	aM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dU <= aM {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM + 1
	dV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dV+aM<<2))) = j
	aN = 0
K:
	if aN < 0 {
		goto a1
	}
	b3 = 19690960
	dX = m.G0
	ai = dX - 16
	m.G0 = ai
	dY = *(*int32)(unsafe.Add(a, _consts[99]))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+87))))
	if dZ&8 != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[17]))
	d2 = Fn4454(m, d1, 16954401, ai)
	a = m.M
	aj = d0
a3:
	m.G0 = ai + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		e = aj
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 == 0 {
		aO = j
		aP = aj
		goto r
	}
	e = aj
	goto a
a4:
	j = x
	cm = base.I64_extend_i32_s(o)
	goto I
H:
	af = 0
	if -1 < h {
		goto a5
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dG, 16883995)
	a = m.M
	f = dF
h:
	if f == 0 {
		e = af
		goto a
	}
	if uint32(S) < uint32(D) {
		goto a6
	}
	j = f
	cm = base.I64_extend_i32_u(h)
	goto I
aU:
	h = D
	goto aV
aX:
	o = T + 1
	if -1 < o {
		goto a7
	}
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dA, 16883995)
	a = m.M
	x = dz
i:
	if x != 0 {
		goto a4
	}
	e = 0
	goto a
a7:
	if i == 0 {
		goto a8
	}
	if o == 1 {
		dB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		x = dB*24 + 19690980
		goto i
	}
a8:
	if o == 0 {
		x = 19690960
		goto i
	}
	if !(uint32(o) < 2147483631) {
		dC = 0
		dD = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, dD, 16905618)
		a = m.M
		x = dC
		goto i
	}
	w = Fn2589(m, T+18)
	a = m.M
	if w == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19575216
	bR = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bR {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bR + 1
ba:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = o
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(w+o+16))) = uint8(dE)
	U = w
bb:
	if i == 0 {
		aH = U
		goto s
	}
	if o == 0 {
		aH = U
		goto s
	}
	base.MemoryCopy(m, U+16, i, o)
	x = U
	goto i
s:
	x = aH
	goto i
a9:
	bS = Fn4493(m)
	a = m.M
	if bS != 0 {
		U = bS
		goto bb
	}
	aH = 0
	goto s
a5:
	if i == 0 {
		goto bc
	}
	if h == 1 {
		dH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		f = dH*24 + 19690980
		goto h
	}
bc:
	if h == 0 {
		f = 19690960
		goto h
	}
	if !(uint32(h) < 2147483631) {
		dI = 0
		dJ = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, dJ, 16905618)
		a = m.M
		f = dI
		goto h
	}
	y = Fn2589(m, h+17)
	a = m.M
	if y == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19575216
	bT = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bT {
		goto be
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bT + 1
be:
	Fn2386(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(y+8))) = h
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(y+h+16))) = uint8(dK)
	V = y
bf:
	if i == 0 {
		aI = V
		goto t
	}
	if h == 0 {
		aI = V
		goto t
	}
	base.MemoryCopy(m, V+16, i, h)
	f = V
	goto h
t:
	f = aI
	goto h
bd:
	bU = Fn4493(m)
	a = m.M
	if bU != 0 {
		V = bU
		goto bf
	}
	aI = 0
	goto t
a6:
	if f == 0 {
		goto L
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+84)))
	if dM&33554432 == 0 {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bV + 1
bg:
	dN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bW = b + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dN <= aJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = aJ + 1
	dO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dO+aJ<<2))) = f
	aK = 0
M:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < aK {
		goto bi
	}
	if 1073741823 < ag {
		e = af
		goto a
	}
	bX = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX == 0 {
		aO = f
		aP = af
		goto r
	}
	e = af
	goto a
L:
	Fn4503(m, 16937432, 569)
	a = m.M
	aK = -1
	goto M
bh:
	dP = Fn1700(m, b, f)
	a = m.M
	aK = dP
	goto M
bi:
	if 1073741823 < ag {
		goto N
	}
	bY = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto N
	}
	Fn2323(m, f)
	a = m.M
N:
	*(*int64)(unsafe.Add(a, uint32(aE))) = -1
	bZ = 0
	if D < bZ {
		goto bj
	}
	b0 = h
bk:
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	dR = *(*int32)(unsafe.Add(a, uint32(bO)))
	aL = Fn8012(m, l0, dQ, dR)
	a = m.M
	if 1 <= aL {
		D = D - b0
		S = aL
		goto aT
	}
	b8 = aL
	goto G
bj:
	b0 = bZ
	goto bk
a1:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		e = ah
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b7
	if b7 != 0 {
		e = ah
		goto a
	}
	aO = j
	aP = ah
	goto r
J:
	Fn4503(m, 16937432, 569)
	a = m.M
	aN = -1
	goto K
a0:
	dW = Fn1700(m, b, j)
	a = m.M
	aN = dW
	goto K
a2:
	d3 = Fn802(m, b3, b)
	a = m.M
	aj = d3
	goto a3
aY:
	b9 = 19690960
	d4 = m.G0
	ak = d4 - 16
	m.G0 = ak
	d5 = *(*int32)(unsafe.Add(a, _consts[99]))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+87))))
	if d6&8 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b9
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[17]))
	d9 = Fn4454(m, d8, 16954401, ak)
	a = m.M
	ca = d7
bm:
	m.G0 = ak + 16
	e = ca
	goto a
bl:
	ea = Fn802(m, b9, b)
	a = m.M
	ca = ea
	goto bm
aG:
	cc = cb
	goto aH
}
func Fn8063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, q, ao, bn, bo, aW, bp, ap, bq, br, r, bs, bt, aX, bu, bv int32
	var bw, aY, bx, by, bz, aZ, bA, s, D, c9, da, a0, E, db, dc, dd int32
	var de, a1, df, u, bB, bC, dg, F, B, aq, bD, bE, a2, bF, ar, bG int32
	var e, d, bH, c, bI, f, as, bJ, bK, a3, bL, at, bM, v, bN, dh int32
	var P, bO, bP, Q, di, R, bQ, bR, S, dj, T, bS, bT, bU, U, dk int32
	var bV, w, g, h, dl, au, a4, dm, bW, bX, bY, a5, a6, av, G, H int32
	var aw, bZ, dn, b0, b1, ax, b2, b3, a7, b4, ay, b5, t, V, do, dp int32
	var b6, az, a8, dq, dr, b7, aA, a9, ds, dt, b8, aB, du, b9, aC, ca int32
	var cb, ba, cc, cd, aD, x, ce, dv, W, cf, cg, X, dw, Y, ch, ci int32
	var Z, dx, aa, cj, ck, cl, ab, dy, cm, y, i, j, dz, aE, bb, dA int32
	var cn, co, cp, bc, bd, aF, I, J, aG, cq, dB, cr, cs, aH, ct, cu int32
	var be, cv, cw, aI, aJ, dC, C, cx, dD, ac, cy, cz, ad, dE, ae, cA int32
	var cB, af, dF, ag, cC, cD, cE, ah, dG, cF, z, k, l, dH, aK, bf int32
	var dI, cG, cH, cI, bg, bh, aL, K, L, aM, cJ, dJ, cK, cL, aN, cM int32
	var cN, bi, cO, aO, cP, aP, dK, cQ, dL, ai, cR, cS, aj, dM, ak, cT int32
	var cU, al, dN, am, cV, cW, cX, an, dO, cY, A, n, o, dP, aQ, bj int32
	var dQ, cZ, c0, c1, bk, bl, aR, N, O, aS, c2, dR, c3, c4, aT, c5 int32
	var c6, bm, c7, aU, c8, aV, dS, p int32
	b = l5 - l4
	q = base.I32_div_s(b, l3)
	if l0 == 0 {
		goto F
	}
	switch l3 + -1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	aT = l4
I:
	c5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(c5) < 11 {
		aU = aT
		c8 = c5
		goto J
	}
	c6 = aT
K:
	bm = c6 + l3
	c7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 10 < uint32(c7) {
		c6 = bm
		goto K
	}
	aU = bm
	c8 = c7
J:
	if c8 == 10 {
		aV = aU
		goto n
	}
	if aU == l5 {
		p = q
		goto a
	}
	aT = aU + l3
	goto I
a:
	*(*int32)(unsafe.Add(a, uint32(l6))) = p
	return -1
n:
	if aV == 0 {
		p = q
		goto a
	}
	dS = base.I32_div_s(aV-l4, l3)
	return dS + 1
G:
	cQ = 0
	if l4&3 == cQ {
		goto v
	}
	if b == 0 {
		goto v
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if dL != 10 {
		goto L
	}
	N = l4
	O = b
g:
	aS = N
	c2 = O
M:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dR != 10 {
		goto N
	}
	c4 = aS
O:
	aV = c4
	goto n
F:
	if l1 == 0 {
		goto P
	}
	br = l3 + -1
	r = l4
Q:
	switch br {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(by) < 14 {
		s = r
		D = by
		goto h
	}
	bz = r
T:
	aZ = bz + l3
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 13 < uint32(bA) {
		bz = aZ
		goto T
	}
	s = aZ
	D = bA
h:
	if uint32(l5) <= uint32(s) {
		p = q
		goto a
	}
	switch br {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	a0 = da
w:
	E = s + l3
	switch a0 + -10 {
	case 0:
		goto W
	default:
		r = E
		goto Q
	case 3:
		goto X
	}
H:
	ao = l4
Y:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if uint32(bn) < 11 {
		ap = ao
		bq = bn
		goto Z
	}
	bo = ao
aa:
	aW = bo + 2
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if 10 < uint32(bp) {
		bo = aW
		goto aa
	}
	ap = aW
	bq = bp
Z:
	if bq == 10 {
		aV = ap
		goto n
	}
	if ap == l5 {
		p = q
		goto a
	}
	ao = ap + 2
	goto Y
P:
	u = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bB = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if bB&32 == 0 {
		goto ab
	}
	if bB&64 != 0 {
		goto ac
	}
	bC = 28
ad:
	F = l2 + bC
ae:
	if u != 1 {
		goto af
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch l3 + -1 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	aN = l4
ai:
	cM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(cM) <= uint32(B) {
		aO = aN
		cP = cM
		goto aj
	}
	cN = aN
ak:
	bi = cN + l3
	cO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(B) < uint32(cO) {
		cN = bi
		goto ak
	}
	aO = bi
	cP = cO
aj:
	if cP == B {
		aP = aO
		goto o
	}
	if aO == l5 {
		p = q
		goto a
	}
	aN = aO + l3
	goto ai
X:
	switch l3 + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = de
x:
	df = base.I32_div_s(E-l4, l3)
	return df + base.B2i32(a1 == 10)
W:
	db = base.I32_div_s(E-l4, l3)
	return db
S:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(bv) < 14 {
		s = r
		D = bv
		goto h
	}
	bw = r
an:
	aY = bw + 2
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if 13 < uint32(bx) {
		bw = aY
		goto an
	}
	s = aY
	D = bx
	goto h
R:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(bs) < 14 {
		s = r
		D = bs
		goto h
	}
	bt = r
ao:
	aX = bt + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if 13 < uint32(bu) {
		bt = aX
		goto ao
	}
	s = aX
	D = bu
	goto h
V:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	a0 = c9
	goto w
U:
	a0 = D & 255
	goto w
am:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	a1 = dd
	goto x
al:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a1 = dc
	goto x
ab:
	dg = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	F = dg
	goto ae
ac:
	bC = 20
	goto ad
o:
	if aP == 0 {
		p = q
		goto a
	}
	dK = base.I32_div_s(aP-l4, l3)
	return dK + 1
ag:
	C = base.I32_extend8_s(B)
	cx = 0
	if l4&3 == cx {
		goto y
	}
	if b == 0 {
		goto y
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if dD != C&255 {
		goto ap
	}
	K = l4
	L = b
i:
	aM = K
	cJ = L
aq:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if dJ != C&255 {
		goto ar
	}
	cL = aM
as:
	aP = cL
	goto o
af:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	d = base.I32_extend8_s(e)
	bH = l5 + (1-u)*l3
	if uint32(bH) < uint32(l4) {
		goto at
	}
	c = bH
au:
	if uint32(c) <= uint32(l4) {
		goto f
	}
	bI = l3 + -1
	f = l4
av:
	switch bI {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	ax = f
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(b2) <= uint32(e) {
		ay = ax
		b5 = b2
		goto az
	}
	b3 = ax
aA:
	a7 = b3 + l3
	b4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(e) < uint32(b4) {
		b3 = a7
		goto aA
	}
	ay = a7
	b5 = b4
az:
	if b5 == e {
		t = ay
		goto p
	}
	if ay == l5 {
		goto f
	}
	ax = ay + l3
	goto ay
ah:
	aq = l4
aB:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if uint32(bD) <= uint32(B) {
		ar = aq
		bG = bD
		goto aC
	}
	bE = aq
aD:
	a2 = bE + 2
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if uint32(B) < uint32(bF) {
		bE = a2
		goto aD
	}
	ar = a2
	bG = bF
aC:
	if bG == B {
		aP = ar
		goto o
	}
	if ar == l5 {
		p = q
		goto a
	}
	aq = ar + 2
	goto aB
f:
	switch l3 + -1 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	aH = c
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(ct) <= uint32(e) {
		cw = ct
		aI = aH
		goto aH
	}
	cu = aH
aI:
	be = cu + l3
	cv = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(e) < uint32(cv) {
		cu = be
		goto aI
	}
	cw = cv
	aI = be
aH:
	if cw == e {
		aJ = aI
		goto q
	}
	if aI == l5 {
		p = q
		goto a
	}
	aH = aI + l3
	goto aG
at:
	c = l4
	goto au
p:
	if t == 0 {
		goto f
	}
	if uint32(c) <= uint32(t) {
		goto f
	}
	if u < 2 {
		aB = 1
		goto l
	}
	switch bI {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	aA = 1
	a9 = t + 4
aL:
	ds = *(*int32)(unsafe.Add(a, uint32(a9)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(F+aA))))
	if ds != dt {
		aB = aA
		goto l
	}
	b8 = aA + 1
	if u != b8 {
		aA = b8
		a9 = a9 + 4
		goto aL
	}
r:
	du = base.I32_div_s(t-l4, l3)
	return du + u
aw:
	v = l5 - f
	bN = 0
	if f&3 == bN {
		goto z
	}
	if v == 0 {
		goto z
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dh != d&255 {
		goto aM
	}
	G = f
	H = v
j:
	aw = G
	bZ = H
aN:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dn != d&255 {
		goto aO
	}
	b1 = aw
aP:
	t = b1
	goto p
ax:
	as = f
aQ:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if uint32(bJ) <= uint32(e) {
		at = as
		bM = bJ
		goto aR
	}
	bK = as
aS:
	a3 = bK + 2
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if uint32(e) < uint32(bL) {
		bK = a3
		goto aS
	}
	at = a3
	bM = bL
aR:
	if bM == e {
		t = at
		goto p
	}
	if at == l5 {
		goto f
	}
	as = at + 2
	goto aQ
s:
	b1 = 0
	goto aP
b:
	if w == 0 {
		goto s
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dl == d&255 {
		a6 = g
		av = h
		goto A
	}
	if uint32(h) < 4 {
		a6 = g
		av = h
		goto A
	}
	au = g
	a4 = h
aT:
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	bW = dm ^ d&255*16843009
	bX = -2139062144
	if (16843008-bW|bW)&bX != bX {
		G = au
		H = a4
		goto j
	}
	bY = au + 4
	a5 = a4 + -4
	if 3 < uint32(a5) {
		au = bY
		a4 = a5
		goto aT
	}
	a6 = bY
	av = a5
A:
	if av == 0 {
		goto s
	}
	G = a6
	H = av
	goto j
z:
	w = base.B2i32(v != bN)
	g = f
	h = v
	goto b
aM:
	P = v + -1
	bO = 0
	bP = base.B2i32(P != bO)
	Q = f + 1
	if Q&3 == bO {
		w = bP
		g = Q
		h = P
		goto b
	}
	if P == 0 {
		w = bP
		g = Q
		h = P
		goto b
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if di == d&255 {
		G = Q
		H = P
		goto j
	}
	R = v + -2
	bQ = 0
	bR = base.B2i32(R != bQ)
	S = f + 2
	if S&3 == bQ {
		w = bR
		g = S
		h = R
		goto b
	}
	if R == 0 {
		w = bR
		g = S
		h = R
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dj == d&255 {
		G = S
		H = R
		goto j
	}
	T = v + -3
	bS = 0
	bT = base.B2i32(T != bS)
	bU = 3
	U = f + bU
	if U&bU == bS {
		w = bT
		g = U
		h = T
		goto b
	}
	if T == 0 {
		w = bT
		g = U
		h = T
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dk == d&255 {
		G = U
		H = T
		goto j
	}
	bV = v + -4
	w = base.B2i32(bV != 0)
	g = f + 4
	h = bV
	goto b
aO:
	b0 = bZ + -1
	if b0 != 0 {
		aw = aw + 1
		bZ = b0
		goto aN
	}
	goto s
aU:
	b9 = t + l3
	if uint32(b9) < uint32(c) {
		f = b9
		goto av
	}
	goto f
l:
	if aB != u {
		goto aU
	}
	goto r
aK:
	az = 1
	a8 = t + 2
aV:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(F+az))))
	if dq != dr {
		aB = az
		goto l
	}
	b7 = az + 1
	if u != b7 {
		az = b7
		a8 = a8 + 2
		goto aV
	}
	goto r
aJ:
	V = l3
aW:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(t+V))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(F+V))))
	if do != dp {
		aB = V
		goto l
	}
	b6 = V + 1
	if u != b6 {
		V = b6
		goto aW
	}
	goto r
q:
	if aJ == 0 {
		p = q
		goto a
	}
	dC = base.I32_div_s(aJ-l4, l3)
	p = dC
	goto a
aE:
	x = l5 - c
	ce = 0
	if c&3 == ce {
		goto B
	}
	if x == 0 {
		goto B
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dv != d&255 {
		goto aX
	}
	I = c
	J = x
k:
	aG = I
	cq = J
aY:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if dB != d&255 {
		goto aZ
	}
	cs = aG
a0:
	aJ = cs
	goto q
aF:
	aC = c
a1:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if uint32(ca) <= uint32(e) {
		cd = ca
		aD = aC
		goto a2
	}
	cb = aC
a3:
	ba = cb + 2
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if uint32(e) < uint32(cc) {
		cb = ba
		goto a3
	}
	cd = cc
	aD = ba
a2:
	if cd == e {
		aJ = aD
		goto q
	}
	if aD == l5 {
		p = q
		goto a
	}
	aC = aD + 2
	goto a1
t:
	cs = 0
	goto a0
c:
	if y == 0 {
		goto t
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dz == d&255 {
		bd = i
		aF = j
		goto C
	}
	if uint32(j) < 4 {
		bd = i
		aF = j
		goto C
	}
	aE = i
	bb = j
a4:
	dA = *(*int32)(unsafe.Add(a, uint32(aE)))
	cn = dA ^ d&255*16843009
	co = -2139062144
	if (16843008-cn|cn)&co != co {
		I = aE
		J = bb
		goto k
	}
	cp = aE + 4
	bc = bb + -4
	if 3 < uint32(bc) {
		aE = cp
		bb = bc
		goto a4
	}
	bd = cp
	aF = bc
C:
	if aF == 0 {
		goto t
	}
	I = bd
	J = aF
	goto k
B:
	y = base.B2i32(x != ce)
	i = c
	j = x
	goto c
aX:
	W = x + -1
	cf = 0
	cg = base.B2i32(W != cf)
	X = c + 1
	if X&3 == cf {
		y = cg
		i = X
		j = W
		goto c
	}
	if W == 0 {
		y = cg
		i = X
		j = W
		goto c
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dw == d&255 {
		I = X
		J = W
		goto k
	}
	Y = x + -2
	ch = 0
	ci = base.B2i32(Y != ch)
	Z = c + 2
	if Z&3 == ch {
		y = ci
		i = Z
		j = Y
		goto c
	}
	if Y == 0 {
		y = ci
		i = Z
		j = Y
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dx == d&255 {
		I = Z
		J = Y
		goto k
	}
	aa = x + -3
	cj = 0
	ck = base.B2i32(aa != cj)
	cl = 3
	ab = c + cl
	if ab&cl == cj {
		y = ck
		i = ab
		j = aa
		goto c
	}
	if aa == 0 {
		y = ck
		i = ab
		j = aa
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dy == d&255 {
		I = ab
		J = aa
		goto k
	}
	cm = x + -4
	y = base.B2i32(cm != 0)
	i = c + 4
	j = cm
	goto c
aZ:
	cr = cq + -1
	if cr != 0 {
		aG = aG + 1
		cq = cr
		goto aY
	}
	goto t
u:
	cL = 0
	goto as
d:
	if z == 0 {
		goto u
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dH == C&255 {
		bh = k
		aL = l
		goto D
	}
	if uint32(l) < 4 {
		bh = k
		aL = l
		goto D
	}
	aK = k
	bf = l
a5:
	dI = *(*int32)(unsafe.Add(a, uint32(aK)))
	cG = dI ^ C&255*16843009
	cH = -2139062144
	if (16843008-cG|cG)&cH != cH {
		K = aK
		L = bf
		goto i
	}
	cI = aK + 4
	bg = bf + -4
	if 3 < uint32(bg) {
		aK = cI
		bf = bg
		goto a5
	}
	bh = cI
	aL = bg
D:
	if aL == 0 {
		goto u
	}
	K = bh
	L = aL
	goto i
y:
	z = base.B2i32(b != cx)
	k = l4
	l = b
	goto d
ap:
	ac = b + -1
	cy = 0
	cz = base.B2i32(ac != cy)
	ad = l4 + 1
	if ad&3 == cy {
		z = cz
		k = ad
		l = ac
		goto d
	}
	if ac == 0 {
		z = cz
		k = ad
		l = ac
		goto d
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dE == C&255 {
		K = ad
		L = ac
		goto i
	}
	ae = b + -2
	cA = 0
	cB = base.B2i32(ae != cA)
	af = l4 + 2
	if af&3 == cA {
		z = cB
		k = af
		l = ae
		goto d
	}
	if ae == 0 {
		z = cB
		k = af
		l = ae
		goto d
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dF == C&255 {
		K = af
		L = ae
		goto i
	}
	ag = b + -3
	cC = 0
	cD = base.B2i32(ag != cC)
	cE = 3
	ah = l4 + cE
	if ah&cE == cC {
		z = cD
		k = ah
		l = ag
		goto d
	}
	if ag == 0 {
		z = cD
		k = ah
		l = ag
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dG == C&255 {
		K = ah
		L = ag
		goto i
	}
	cF = b + -4
	z = base.B2i32(cF != 0)
	k = l4 + 4
	l = cF
	goto d
ar:
	cK = cJ + -1
	if cK != 0 {
		aM = aM + 1
		cJ = cK
		goto aq
	}
	goto u
m:
	c4 = 0
	goto O
e:
	if A == 0 {
		goto m
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dP == 10 {
		bl = n
		aR = o
		goto E
	}
	if uint32(o) < 4 {
		bl = n
		aR = o
		goto E
	}
	aQ = n
	bj = o
a6:
	dQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cZ = dQ ^ 168430090
	c0 = -2139062144
	if (16843008-cZ|cZ)&c0 != c0 {
		N = aQ
		O = bj
		goto g
	}
	c1 = aQ + 4
	bk = bj + -4
	if 3 < uint32(bk) {
		aQ = c1
		bj = bk
		goto a6
	}
	bl = c1
	aR = bk
E:
	if aR == 0 {
		goto m
	}
	N = bl
	O = aR
	goto g
v:
	A = base.B2i32(b != cQ)
	n = l4
	o = b
	goto e
L:
	ai = b + -1
	cR = 0
	cS = base.B2i32(ai != cR)
	aj = l4 + 1
	if aj&3 == cR {
		A = cS
		n = aj
		o = ai
		goto e
	}
	if ai == 0 {
		A = cS
		n = aj
		o = ai
		goto e
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dM == 10 {
		N = aj
		O = ai
		goto g
	}
	ak = b + -2
	cT = 0
	cU = base.B2i32(ak != cT)
	al = l4 + 2
	if al&3 == cT {
		A = cU
		n = al
		o = ak
		goto e
	}
	if ak == 0 {
		A = cU
		n = al
		o = ak
		goto e
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if dN == 10 {
		N = al
		O = ak
		goto g
	}
	am = b + -3
	cV = 0
	cW = base.B2i32(am != cV)
	cX = 3
	an = l4 + cX
	if an&cX == cV {
		A = cW
		n = an
		o = am
		goto e
	}
	if am == 0 {
		A = cW
		n = an
		o = am
		goto e
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if dO == 10 {
		N = an
		O = am
		goto g
	}
	cY = b + -4
	A = base.B2i32(cY != 0)
	n = l4 + 4
	o = cY
	goto e
N:
	c3 = c2 + -1
	if c3 != 0 {
		aS = aS + 1
		c2 = c3
		goto M
	}
	goto m
	goto m
}
func Fn8140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, b, h, aL, p, D, E, q, S, F, G, r, k, l, H, T int32
	var aM, aN, aO, aP, U, V, n, e, aQ, aR, aS, aT, d, g, o, W int32
	var X, aU, aV, aW, aX, Y, Z, i, s, aa, ab, t, aY, aZ, ac, ad int32
	var u, ae, af, ag, v, ah, ai, aj, w, ak, al, a0, am, a1, a2, an int32
	var a3, j, a4, ao, a5, ap, x, aq, a6, y, a7, I, a8, ar, as, J int32
	var at, au, a9, K, ba, av, bb, bc, bd, be, L, aw, bf, bg, bh, ax int32
	var ay, bi, bj, az, N, bk, aA, aB, bl, bm, bn, bo, aC, O, z, aD int32
	var bp, aE, aF, bq, P, A, aG, br, aH, bs, B, Q, bt, bu, aI, bv int32
	var f, bw, R, aJ, bx, by, bz, bA, bB, bC, bD, c int32
	var C int64
	_, _, _, _, _, _, _ = aP, aX, be, bn, bz, bB, bD
	aK = m.G0
	b = aK - 64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	D = l1 + 16
	E = aL + h
h:
	q = 0
	S = Fn4625(m, D, h, l2, q, 19911920, q, 2, q, q, b+56)
	a = m.M
	if S != 0 {
		F = S
		G = E
		goto i
	}
	c = -1
a:
	m.G0 = b + 64
	return c
i:
	r = 0
	if G != 0 {
		goto w
	}
	H = 0
j:
	V = 0
	n = H
	e = 17038673
x:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aQ {
	case 0:
		d = n
		g = e
		o = r
		goto b
	default:
	case 10:
		goto y
	case 13:
		goto z
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = Fn4454(m, bC, 16962126, b)
	a = m.M
	c = -1
	goto a
v:
	p = l1 + 16
	if p == 0 {
		D = p
		E = h
		goto h
	}
	if 3 <= uint32(h) {
		D = p
		E = h
		goto h
	}
	F = p
	G = h
	goto i
b:
	W = base.B2i32(d != 0) & base.B2i32(d != 19619644)
	if W != 1 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if aU&16 != 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
	aX = Fn4454(m, aW, 16826028, b+16)
	a = m.M
	c = -1
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if aM&16 != 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
	aP = Fn4454(m, aO, 16826074, b+48)
	a = m.M
	c = -1
	goto a
w:
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 1 {
		goto C
	}
	if k != 0 {
		H = k
		goto j
	}
C:
	l = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if l == 19619644 {
		d = k
		g = 0
		o = 1
		goto b
	}
	if l != 0 {
		goto A
	}
	H = k
	goto j
B:
	U = Fn3380(m, l, 0)
	a = m.M
	if U != 0 {
		V = l
		n = k
		e = U
		goto x
	}
	c = -1
	goto a
y:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if aT != 0 {
		goto c
	}
	d = n
	g = e
	o = r
	goto b
z:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	switch aR {
	case 0:
		d = n
		g = e
		o = r
		goto b
	default:
		goto c
	case 10:
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if aS == 0 {
		d = n
		g = e
		o = r
		goto b
	}
	goto c
k:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+32))) = uint8(Y)
	Z = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	if i == Y {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto d
	}
	Fn2323(m, s)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	if aY != 0 {
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66]))) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67]))) = i
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac
	ad = l0 + 40
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	if u == ac {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto e
	}
	Fn2323(m, u)
	a = m.M
e:
	ag = l0 + 44
	v = *(*int32)(unsafe.Add(a, uint32(ag)))
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		goto f
	}
	Fn2323(m, v)
	a = m.M
f:
	aj = l0 + 36
	w = *(*int32)(unsafe.Add(a, uint32(aj)))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto g
	}
	Fn2323(m, w)
	a = m.M
g:
	if o == 0 {
		goto F
	}
	a0 = 257
	*(*uint16)(unsafe.Add(a, uint32(l0+34))) = uint16(a0)
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aq = 19904408
	a6 = m.G0
	y = a6 - 16
	m.G0 = y
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x+85))))
	if a7&2 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(x+448)))
	if I == 0 {
		goto G
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I+44)))
	if a8 == aq {
		L = I
		goto o
	}
G:
	ar = *(*int32)(unsafe.Add(a, uint32(x+172)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if as < 2 {
		goto n
	}
	J = ar + 20
	at = as + -1
H:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(au+85))))
	if a9&2 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(au+448)))
	if K == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K+44)))
	if ba == aq {
		L = K
		goto o
	}
p:
	av = at + -1
	if av != 0 {
		J = J + 4
		at = av
		goto H
	}
n:
	bb = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[17]))
	be = Fn4454(m, bd, 16899538, y)
	a = m.M
	L = bc
o:
	m.G0 = y + 16
	aw = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+34))))
	if bf == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19619644
	if bh != 0 {
		goto I
	}
	ax = 19571624
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ay = b + 32
	bi = 0
	bj = m.G0
	az = 16
	N = bj - az
	m.G0 = N
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ay
	aA = Fn922(m, bk, bi, bg, ay)
	a = m.M
	m.G0 = N + az
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = aA
	if aA != 0 {
		goto q
	}
	c = -1
	goto a
l:
	goto E
D:
	Fn2582(m, i)
	a = m.M
	goto l
F:
	am = Fn9540(m, g)
	a = m.M
	if -1 < am {
		goto K
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, a2, 16876201)
	a = m.M
	j = a1
L:
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = j
	if j != 0 {
		goto M
	}
	c = -1
	goto a
K:
	an = 0
	a3 = Fn3308(m, g, am, 1, an, an)
	a = m.M
	j = a3
	goto L
M:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(l0+34))) = uint8(base.B2i32(a4 == ao))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a5 != 13 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = j
	goto m
q:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aB
	if W == aB {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if bm&16 != 0 {
		goto O
	}
	bn = Fn4492(m)
	a = m.M
	aC = -1
P:
	if aC < 1 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 3 < uint32(O) {
		z = 2
		goto s
	}
	if 1 < uint32(O) {
		goto Q
	}
	if base.F64_ge(base.F64_mul(base.F64_convert_i32_u(O), float64(1.125)), float64(1)) != 0 {
		z = 4
		goto s
	}
	z = 2
s:
	aD = l0 + 8
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = Fn2581(m, bp, z<<2)
	a = m.M
	if aE == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = z
Q:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	bq = Fn8141(m, l0, d)
	a = m.M
	if aF <= bq {
		goto t
	}
	c = -1
	goto a
I:
	ax = 19571608
	goto J
S:
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = Fn1228(m, bA)
	a = m.M
	c = -1
	goto a
R:
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = Fn1228(m, by)
	a = m.M
	c = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = aw
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aJ
	bx = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+32))) = uint16(bx)
	c = aJ
	goto a
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 3 < uint32(P) {
		A = 2
		goto u
	}
	if 1 < uint32(P) {
		goto T
	}
	if base.F64_ge(base.F64_mul(base.F64_convert_i32_u(P), float64(1.125)), float64(1)) != 0 {
		A = 4
		goto u
	}
	A = 2
u:
	aG = l0 + 8
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = Fn2581(m, br, A<<2)
	a = m.M
	if aH == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = A
T:
	bs = 0
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67])))
	if Q == bs {
		goto U
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67]))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66]))) = bu + -1
	f = Q
V:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f+28))) = 127
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(f+32))) = uint8(bw)
	R = f
W:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = R
	if R != 0 {
		goto X
	}
	c = -1
	goto a
O:
	bo = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aC = bo
	goto P
U:
	aI = Fn2579(m, 36)
	a = m.M
	if aI != 0 {
		f = aI
		goto V
	}
	bv = Fn4493(m)
	a = m.M
	R = bv
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	goto t
}
func Fn8163(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, z, A, B, d, C, D, E, e, F, G, H, f, I, J int32
	var K, g, L, N, O, h, P, Q, R, i, S, T, U, j, V, W int32
	var X, k, Y, Z, aa, l, ab, ac, ad, n, ae, af, ag, o, ah, ai int32
	var aj, p, ak, al, am, q, an, ao, ap, r, aq, ar, as, s, at, au int32
	var av, t, aw, ax, ay, u, az, aA, aB, v, aC, aD, aE, w, aF, aG int32
	var aH, x, aI, aJ, aK, y, aL, aM int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = A
			if A != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	B = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = D
			if D != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	E = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = G
			if G != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	H = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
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
	K = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		L = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = N
			if N != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	O = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Q
			if Q != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	R = b + 24
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(R))) = 0
		S = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < S {
		} else {
			T = S + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = T
			if T != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	U = b + 28
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(U))) = 0
		V = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = W
			if W != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	X = b + 32
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(X))) = 0
		Y = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = Z
			if Z != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	aa = b + 36
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aa))) = 0
		ab = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ac
			if ac != 0 {
			} else {
				Fn2323(m, l)
				a = m.M
			}
		}
	}
	ad = b + 40
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ad))) = 0
		ae = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ae {
		} else {
			af = ae + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = af
			if af != 0 {
			} else {
				Fn2323(m, n)
				a = m.M
			}
		}
	}
	ag = b + 44
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ag))) = 0
		ah = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ai
			if ai != 0 {
			} else {
				Fn2323(m, o)
				a = m.M
			}
		}
	}
	aj = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aj))) = 0
		ak = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = al
			if al != 0 {
			} else {
				Fn2323(m, p)
				a = m.M
			}
		}
	}
	am = b + 52
	q = *(*int32)(unsafe.Add(a, uint32(am)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(am))) = 0
		an = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = ao
			if ao != 0 {
			} else {
				Fn2323(m, q)
				a = m.M
			}
		}
	}
	ap = b + 56
	r = *(*int32)(unsafe.Add(a, uint32(ap)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ap))) = 0
		aq = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aq {
		} else {
			ar = aq + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = ar
			if ar != 0 {
			} else {
				Fn2323(m, r)
				a = m.M
			}
		}
	}
	as = b + 60
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	if s == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(as))) = 0
		at = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < at {
		} else {
			au = at + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = au
			if au != 0 {
			} else {
				Fn2323(m, s)
				a = m.M
			}
		}
	}
	av = b + 64
	t = *(*int32)(unsafe.Add(a, uint32(av)))
	if t == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(av))) = 0
		aw = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = ax
			if ax != 0 {
			} else {
				Fn2323(m, t)
				a = m.M
			}
		}
	}
	ay = b + 68
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	if u == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ay))) = 0
		az = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aA
			if aA != 0 {
			} else {
				Fn2323(m, u)
				a = m.M
			}
		}
	}
	aB = b + 72
	v = *(*int32)(unsafe.Add(a, uint32(aB)))
	if v == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aB))) = 0
		aC = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aC {
		} else {
			aD = aC + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aD
			if aD != 0 {
			} else {
				Fn2323(m, v)
				a = m.M
			}
		}
	}
	aE = b + 76
	w = *(*int32)(unsafe.Add(a, uint32(aE)))
	if w == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aE))) = 0
		aF = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < aF {
		} else {
			aG = aF + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = aG
			if aG != 0 {
			} else {
				Fn2323(m, w)
				a = m.M
			}
		}
	}
	aH = b + 80
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	if x == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aH))) = 0
		aI = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = aJ
			if aJ != 0 {
			} else {
				Fn2323(m, x)
				a = m.M
			}
		}
	}
	aK = b + 84
	y = *(*int32)(unsafe.Add(a, uint32(aK)))
	if y == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aK))) = 0
		aL = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < aL {
		} else {
			aM = aL + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = aM
			if aM != 0 {
			} else {
				Fn2323(m, y)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, dc, an, G, a4, ao, a5, c, a6, dd, k, de, df, dg, S int32
	var dh, a7, a8, a9, ba, di, ap, aq, bb, dj, T, bc, bd, dk, be, U int32
	var bf, bg, ar, dl, bh, dm, bi, H, bj, as, bk, dn, p, bl, bm, do int32
	var bn, bo, V, bp, bq, dp, dq, at, dr, W, au, av, br, bs, ds, X int32
	var bt, dt, aw, ax, bu, Y, Z, du, dv, bv, q, bw, bx, by, bz, ay int32
	var bA, dw, bB, dx, d, bC, bD, bE, I, az, bF, bG, dy, bH, aA, bI int32
	var dz, bJ, dA, bK, dB, dC, dD, dE, aB, bL, v, g, dF, dG, dH, bM int32
	var aa, l, dI, dJ, dK, dL, dM, r, bN, dN, bO, J, aC, w, ab, dO int32
	var aD, dP, dQ, bP, K, ac, dR, bQ, bR, bS, bT, bU, x, bV, bW, dS int32
	var bX, bY, bZ, dT, b0, dU, ad, y, aE, h, dV, dW, b1, dX, b2, aF int32
	var dY, dZ, aG, b3, b4, aH, aI, b5, b6, d0, aJ, d1, d2, b7, b8, b9 int32
	var aK, ca, s, f, d3, d4, d5, cb, ae, d6, aL, d7, d8, cc, L, af int32
	var d9, cd, ce, cf, cg, ch, z, ci, cj, ea, ck, cl, cm, eb, cn, ec int32
	var ag, A, ah, n, ed, ee, ef, eg, eh, t, co, ei, cp, N, aM, B int32
	var aN, e, ej, ek, cq, el, cr, aO, em, en, aP, cs, ct, eo, cu, cv int32
	var ep, cw, eq, er, cx, es, cy, aQ, et, eu, aR, cz, cA, ev, O, aS int32
	var aT, cB, ew, i, C, ex, ey, ez, cC, ai, o, eA, eB, eC, eD, eE int32
	var u, cD, eF, cE, P, aU, D, aj, eG, aV, eH, eI, cF, Q, ak, eJ int32
	var cG, cH, cI, cJ, cK, E, cL, cM, eK, cN, cO, cP, eL, cQ, eM, al int32
	var F, aW, j, eN, eO, cR, eP, cS, aX, eQ, eR, aY, cT, cU, aZ, cV int32
	var cW, R, cX, eS, am, cY, cZ, c0, c1, c2, eT, a0, c3, c4, a1, c5 int32
	var c6, c7, c8, a2, c9, da, a3 int32
	_, _ = do, dC
	db = m.G0
	b = db - 144
	m.G0 = b
	if l3 == 0 {
		goto Y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	an = dc + l2
w:
	G = 0
	a4 = Fn4625(m, l1, l2, G, l3, 19916632, 1, 2, G, G, b+4)
	a = m.M
	if a4 == G {
		a3 = G
		goto x
	}
	ao = a4
	a5 = an
Z:
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = 0
	if a5 == 1 {
		H = a6
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	k = Fn509(m, dd)
	a = m.M
	if k == 0 {
		goto aa
	}
	if k != 0 {
		goto ab
	}
	Fn4503(m, 16937622, 714)
	a = m.M
z:
	be = -1
ac:
	U = be
A:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto B
	}
	Fn2323(m, k)
	a = m.M
B:
	if U != -1 {
		H = U
		goto y
	}
aa:
	ar = 0
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = *(*int32)(unsafe.Add(a, uint32(dl+88)))
	if bh == ar {
		bi = ar
		goto ad
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = dm
ad:
	if bi != 0 {
		a3 = ar
		goto x
	}
	H = -1
y:
	bj = 12
	as = 0
	bk = 2147483647
	dn = m.G0
	p = dn - 16
	m.G0 = p
	base.MemoryFill(m, b+bj, as, int32(132))
	bl = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	if bl&1879048192 != 0 {
		goto ae
	}
	bm = Fn2579(m, bl<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bm
	if bm != 0 {
		goto af
	}
ae:
	do = Fn4493(m)
	a = m.M
m:
	bs = b + 112
	ds = *(*int32)(unsafe.Add(a, uint32(bs)))
	Fn2582(m, ds)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = X
	bt = b + 32
	dt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dt == X {
		aw = X
		goto C
	}
	Fn519(m, bt)
	a = m.M
	aw = X
C:
	m.G0 = p + 16
	if aw == 0 {
		da = a6
		goto ag
	}
	ax = 0
	bu = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	if Z == bu {
		goto ah
	}
	du = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8]))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9]))) = dv + -1
	Fn2386(m, Z)
	a = m.M
	q = Z
ai:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+3836)))
	by = bx + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ay = q + -8
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay
	bA = q + -4
	dw = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz | dw&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ax
	bB = bw + 3824
	dx = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dx + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bx
	*(*int32)(unsafe.Add(a, uint32(by))) = ay
	d = q
aj:
	if d == 0 {
		R = ax
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H < 0 {
		aT = bC
		goto n
	}
	bD = l0 + 12
	bE = c + 4
	I = bC
	az = 0
D:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == bF {
		bH = I
		goto ak
	}
	Fn2582(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bH = dy
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	aA = Fn8296(m, b+12, l0+44)
	a = m.M
	bI = 0
	dz = *(*int32)(unsafe.Add(a, _consts[2]))
	bJ = *(*int32)(unsafe.Add(a, uint32(dz+88)))
	if bJ == bI {
		bK = bI
		goto al
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	bK = dA
al:
	if bK != 0 {
		goto a
	}
	if 0 < aA {
		goto am
	}
	if aA == 0 {
		aT = I
		goto n
	}
	switch aA + 10 {
	case 0:
		goto a
	case 1:
		goto an
	default:
	case 7:
		goto ao
	}
	dD = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, dD, 16896914)
	a = m.M
a:
	aZ = 0
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		R = aZ
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		R = aZ
		goto i
	}
	Fn2323(m, d)
	a = m.M
	R = aZ
i:
	cX = b + 32
	eS = *(*int32)(unsafe.Add(a, uint32(cX)))
	if eS == 0 {
		goto ap
	}
	Fn519(m, cX)
	a = m.M
ap:
	am = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if am == 0 {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto o
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto o
	}
	Fn2323(m, am)
	a = m.M
o:
	c0 = b + 116
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c1 == 0 {
		goto aq
	}
	Fn2582(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
aq:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	c2 = b + 112
	eT = *(*int32)(unsafe.Add(a, uint32(c2)))
	Fn2582(m, eT)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = a0
	c3 = b + 132
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a0
	if c4 == a0 {
		goto ar
	}
	a1 = c4
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	Fn2582(m, a1)
	a = m.M
	if c5 != 0 {
		a1 = c5
		goto as
	}
ar:
	c6 = b + 136
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8
	if c7 == c8 {
		goto at
	}
	a2 = c7
au:
	c9 = *(*int32)(unsafe.Add(a, uint32(a2+20)))
	Fn2582(m, a2)
	a = m.M
	if c9 != 0 {
		a2 = c9
		goto au
	}
at:
	da = R
ag:
	a3 = da
x:
	m.G0 = b + 144
	return a3
Y:
	if l1 == 0 {
		an = l2
		goto w
	}
	if 2 <= uint32(l2+-1) {
		an = l2
		goto w
	}
	ao = l1
	a5 = l2
	goto Z
ab:
	de = *(*int32)(unsafe.Add(a, uint32(k+4)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de+87))))
	if df&1 == 0 {
		dg = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, dg, 16928100)
		a = m.M
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if !(15 < uint32(S)) {
		dh = *(*int32)(unsafe.Add(a, uint32(k+12)))
		U = dh * (1 - S&3)
		goto A
	}
	a7 = 3
	a8 = int32(uint32(S) >> (uint(a7) % 32))
	a9 = S & a7
	ba = a8<<2 + k
	di = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	ap = di
	aq = ba + 4
	bb = a8 + -1
av:
	if 3 < uint32(ap) {
		goto p
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aq)))
	T = dj | ap<<30
	bc = bb + -1
	if 0 < bc {
		ap = T
		aq = aq + -4
		bb = bc
		goto av
	}
	if T < 0 {
		goto aw
	}
	U = T * (1 - a9)
	goto A
p:
	dk = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, dk, 16800745)
	a = m.M
	goto z
aw:
	if uint32(a9) < 2 {
		goto p
	}
	bd = -2147483648
	if T == bd {
		be = bd
		goto ac
	}
	goto p
af:
	bn = b + 32
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	V = Fn8271(m, c, p+12, p+8, p+4, bn)
	a = m.M
	if V == bo {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bq == 0 {
		goto ax
	}
	if bp == 0 {
		dp = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, dp, 16798079)
		a = m.M
		goto m
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = bq
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = at
	*(*int32)(unsafe.Add(a, uint32(b+16))) = V
	dr = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(dr)>>7) & 1
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bk < W {
		goto az
	}
	au = W
aA:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = V + at*au
	if as < W {
		goto aB
	}
	av = W
aC:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V + at*av
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = au
	*(*int32)(unsafe.Add(a, uint32(b+76))) = av
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	aw = c
	goto C
ax:
	if bp < 1 {
		goto ay
	}
	dq = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, dq, 16798130)
	a = m.M
	goto m
az:
	au = bk
	goto aA
aB:
	av = as
	goto aC
aE:
	d = bu
	goto aj
ah:
	bv = Fn4588(m, 19608672)
	a = m.M
	if bv == 0 {
		goto aE
	}
	q = bv
	goto ai
n:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = base.I32_div_s(aT-cB, ew)
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ex == 0 {
		goto aF
	}
	if i != 0 {
		goto q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ey != 19575216 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if C != ez {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		j = c
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
	j = c
E:
	if j == 0 {
		goto F
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+84)))
	if eO&33554432 == 0 {
		goto F
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cR + 1
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cS = d + 8
	aX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eP <= aX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = aX + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(eQ+aX<<2))) = j
	aY = 0
G:
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	if cU != 0 {
		goto H
	}
	Fn2323(m, j)
	a = m.M
H:
	if aY <= -1 {
		goto a
	}
	R = d
	goto i
aI:
	aT = O
	goto n
am:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = base.I32_div_s(dE-aB, bL)
	g = base.I32_div_s(I-aB, bL)
	dF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dF == 0 {
		goto aJ
	}
	if g != 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dG != 19575216 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v != dH {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		h = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
	h = c
I:
	if h == 0 {
		goto J
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+84)))
	if dW&33554432 == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + 1
aK:
	dX = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b2 = d + 8
	aF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dX <= aF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = aF + 1
	dY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(dY+aF<<2))) = h
	aG = 0
K:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto L
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto L
	}
	Fn2323(m, h)
	a = m.M
L:
	if aG < 0 {
		goto a
	}
	if c == 19619644 {
		goto aM
	}
	aH = 0
	aI = 4
	b5 = -1
aN:
	b6 = b5 + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if d0 <= b6 {
		goto M
	}
	aJ = 19619644
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d1 <= aH {
		e = aJ
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b7 = d2 + aI
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+-4)))
	if b8 == 0 {
		e = aJ
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b9 == 0 {
		e = aJ
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = base.I32_div_s(b9-aK, ca)
	f = base.I32_div_s(b8-aK, ca)
	if s < f {
		goto aO
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d3 == 0 {
		goto aP
	}
	if f != 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if d4 != 19575216 {
		goto s
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if s != d5 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
	e = c
b:
	if e == 0 {
		goto N
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+84)))
	if ek&33554432 == 0 {
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
aQ:
	el = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cr = d + 8
	aO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if el <= aO {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = aO + 1
	em = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(em+aO<<2))) = e
	aP = 0
O:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto P
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto P
	}
	Fn2323(m, e)
	a = m.M
P:
	if 0 <= aP {
		aH = aH + 2
		aI = aI + 8
		b5 = b6
		goto aN
	}
	goto a
an:
	dC = Fn4493(m)
	a = m.M
	goto a
ao:
	dB = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn4467(m, dB, 16931502)
	a = m.M
	goto a
Q:
	if aE == 0 {
		goto a
	}
	h = aE
	goto I
aJ:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if g != 0 {
		goto R
	}
	if v < ab {
		goto R
	}
	dO = Fn3457(m, c)
	a = m.M
	y = dO
c:
	aE = y
	goto Q
r:
	aa = aB + g
	l = v - g
	if -1 < l {
		goto aS
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dJ, 16883995)
	a = m.M
	w = dI
d:
	aE = w
	goto Q
aS:
	if aa == 0 {
		goto aT
	}
	if l == 1 {
		dK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		w = dK*24 + 19690980
		goto d
	}
aT:
	if l == 0 {
		w = 19690960
		goto d
	}
	if !(uint32(l) < 2147483631) {
		dL = 0
		dM = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, dM, 16905618)
		a = m.M
		w = dL
		goto d
	}
	r = Fn2589(m, l+17)
	a = m.M
	if r == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19575216
	bN = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bN + 1
aV:
	Fn2386(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = l
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(r+l+16))) = uint8(dN)
	J = r
aW:
	if aa == 0 {
		aC = J
		goto t
	}
	if l == 0 {
		aC = J
		goto t
	}
	base.MemoryCopy(m, J+16, aa, l)
	w = J
	goto d
t:
	w = aC
	goto d
aU:
	bO = Fn4493(m)
	a = m.M
	if bO != 0 {
		J = bO
		goto aW
	}
	aC = 0
	goto t
R:
	if g < 0 {
		goto aX
	}
	if v < ab {
		goto aY
	}
	aD = ab
aZ:
	if -1 < aD {
		goto a0
	}
aX:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dQ, 16906276)
	a = m.M
	y = dP
	goto c
a0:
	bP = 19697544
	if v < g {
		ad = bP
		goto j
	}
	if ab <= g {
		ad = bP
		goto j
	}
	K = aD - g
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ac&64 == 0 {
		goto a1
	}
	if ac&32 == 0 {
		goto a2
	}
	bQ = c + 20
a3:
	bR = bQ + g
	if K != 1 {
		goto a4
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	bT = bS & 255
	if bS < 0 {
		goto a5
	}
	bU = bT*24 + 19724404
a6:
	y = bU
	goto c
aY:
	aD = v
	goto aZ
j:
	y = ad
	goto c
a1:
	bY = c + 28
	bZ = int32(uint32(ac)>>2) & 7
	if ac&32 != 0 {
		b0 = bY
		goto a7
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = dT
a7:
	dU = Fn3316(m, bZ, b0+bZ*g, K)
	a = m.M
	ad = dU
	goto j
a2:
	dR = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bQ = dR
	goto a3
a4:
	x = Fn3297(m, K, 127)
	a = m.M
	if x != 0 {
		goto a8
	}
	y = 0
	goto c
a5:
	bU = bT<<5 + 19723380
	goto a6
a8:
	bV = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if bV&32 == 0 {
		goto a9
	}
	if bV&64 != 0 {
		goto ba
	}
	bW = 28
bb:
	bX = x + bW
bc:
	if K == 0 {
		ad = x
		goto j
	}
	base.MemoryCopy(m, bX, bR, K)
	y = x
	goto c
a9:
	dS = *(*int32)(unsafe.Add(a, uint32(x+28)))
	bX = dS
	goto bc
ba:
	bW = 20
	goto bb
J:
	Fn4503(m, 16937432, 569)
	a = m.M
	aG = -1
	goto K
aL:
	dZ = Fn1700(m, d, h)
	a = m.M
	aG = dZ
	goto K
M:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = base.B2i32(O == ev)
	aS = az + 1
	if H == 0 {
		I = O
		az = aS
		goto D
	}
	if aS < H {
		I = O
		az = aS
		goto D
	}
	goto aI
aM:
	cu = -1
bd:
	cv = cu + 1
	ep = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ep <= cv {
		goto M
	}
	cw = 19619644
	eq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+84)))
	if er&33554432 == 0 {
		goto be
	}
	cx = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < cx {
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = cx + 1
bf:
	es = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cy = d + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if es <= aQ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = aQ + 1
	et = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(et+aQ<<2))) = cw
	aR = 0
S:
	cz = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, _consts[20])) = cA
	if cA != 0 {
		goto T
	}
	Fn2323(m, 19619644)
	a = m.M
T:
	if 0 <= aR {
		cu = cv
		goto bd
	}
	goto a
aO:
	eo = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, eo, 16996486)
	a = m.M
	goto a
U:
	if aN == 0 {
		goto a
	}
	e = aN
	goto b
s:
	ah = aK + f
	n = s - f
	if -1 < n {
		goto bh
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ee, 16883995)
	a = m.M
	B = ed
e:
	aN = B
	goto U
aP:
	ae = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if f != 0 {
		goto V
	}
	if s < ae {
		goto V
	}
	d6 = Fn3457(m, c)
	a = m.M
	A = d6
f:
	aN = A
	goto U
V:
	if f < 0 {
		goto bi
	}
	if s < ae {
		goto bj
	}
	aL = ae
bk:
	if -1 < aL {
		goto bl
	}
bi:
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d8, 16906276)
	a = m.M
	A = d7
	goto f
bl:
	cc = 19697544
	if s < f {
		ag = cc
		goto k
	}
	if ae <= f {
		ag = cc
		goto k
	}
	L = aL - f
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if af&64 == 0 {
		goto bm
	}
	if af&32 == 0 {
		goto bn
	}
	cd = c + 20
bo:
	ce = cd + f
	if L != 1 {
		goto bp
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	cg = cf & 255
	if cf < 0 {
		goto bq
	}
	ch = cg*24 + 19724404
br:
	A = ch
	goto f
bj:
	aL = s
	goto bk
k:
	A = ag
	goto f
bm:
	cl = c + 28
	cm = int32(uint32(af)>>2) & 7
	if af&32 != 0 {
		cn = cl
		goto bs
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = eb
bs:
	ec = Fn3316(m, cm, cn+cm*f, L)
	a = m.M
	ag = ec
	goto k
bn:
	d9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cd = d9
	goto bo
bp:
	z = Fn3297(m, L, 127)
	a = m.M
	if z != 0 {
		goto bt
	}
	A = 0
	goto f
bq:
	ch = cg<<5 + 19723380
	goto br
bt:
	ci = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if ci&32 == 0 {
		goto bu
	}
	if ci&64 != 0 {
		goto bv
	}
	cj = 28
bw:
	ck = z + cj
bx:
	if L == 0 {
		ag = z
		goto k
	}
	base.MemoryCopy(m, ck, ce, L)
	A = z
	goto f
bu:
	ea = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ck = ea
	goto bx
bv:
	cj = 20
	goto bw
bh:
	if ah == 0 {
		goto by
	}
	if n == 1 {
		ef = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
		B = ef*24 + 19690980
		goto e
	}
by:
	if n == 0 {
		B = 19690960
		goto e
	}
	if !(uint32(n) < 2147483631) {
		eg = 0
		eh = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, eh, 16905618)
		a = m.M
		B = eg
		goto e
	}
	t = Fn2589(m, n+17)
	a = m.M
	if t == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19575216
	co = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < co {
		goto bA
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = co + 1
bA:
	Fn2386(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = n
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(t+n+16))) = uint8(ei)
	N = t
bB:
	if ah == 0 {
		aM = N
		goto u
	}
	if n == 0 {
		aM = N
		goto u
	}
	base.MemoryCopy(m, N+16, ah, n)
	B = N
	goto e
u:
	B = aM
	goto e
bz:
	cp = Fn4493(m)
	a = m.M
	if cp != 0 {
		N = cp
		goto bB
	}
	aM = 0
	goto u
N:
	Fn4503(m, 16937432, 569)
	a = m.M
	aP = -1
	goto O
aR:
	en = Fn1700(m, d, e)
	a = m.M
	aP = en
	goto O
be:
	Fn4503(m, 16937432, 569)
	a = m.M
	aR = -1
	goto S
bg:
	eu = Fn1700(m, d, cw)
	a = m.M
	aR = eu
	goto S
W:
	if aW == 0 {
		goto a
	}
	j = aW
	goto E
aF:
	aj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if i != 0 {
		goto X
	}
	if C < aj {
		goto X
	}
	eG = Fn3457(m, c)
	a = m.M
	F = eG
g:
	aW = F
	goto W
q:
	ai = cB + i
	o = C - i
	if -1 < o {
		goto bC
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, eB, 16883995)
	a = m.M
	D = eA
h:
	aW = D
	goto W
bC:
	if ai == 0 {
		goto bD
	}
	if o == 1 {
		eC = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
		D = eC*24 + 19690980
		goto h
	}
bD:
	if o == 0 {
		D = 19690960
		goto h
	}
	if !(uint32(o) < 2147483631) {
		eD = 0
		eE = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, eE, 16905618)
		a = m.M
		D = eD
		goto h
	}
	u = Fn2589(m, o+17)
	a = m.M
	if u == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19575216
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < cD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = cD + 1
bF:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(u+8))) = o
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(u+o+16))) = uint8(eF)
	P = u
bG:
	if ai == 0 {
		aU = P
		goto v
	}
	if o == 0 {
		aU = P
		goto v
	}
	base.MemoryCopy(m, P+16, ai, o)
	D = P
	goto h
v:
	D = aU
	goto h
bE:
	cE = Fn4493(m)
	a = m.M
	if cE != 0 {
		P = cE
		goto bG
	}
	aU = 0
	goto v
X:
	if i < 0 {
		goto bH
	}
	if C < aj {
		goto bI
	}
	aV = aj
bJ:
	if -1 < aV {
		goto bK
	}
bH:
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, eI, 16906276)
	a = m.M
	F = eH
	goto g
bK:
	cF = 19697544
	if C < i {
		al = cF
		goto l
	}
	if aj <= i {
		al = cF
		goto l
	}
	Q = aV - i
	ak = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ak&64 == 0 {
		goto bL
	}
	if ak&32 == 0 {
		goto bM
	}
	cG = c + 20
bN:
	cH = cG + i
	if Q != 1 {
		goto bO
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	cJ = cI & 255
	if cI < 0 {
		goto bP
	}
	cK = cJ*24 + 19724404
bQ:
	F = cK
	goto g
bI:
	aV = C
	goto bJ
l:
	F = al
	goto g
bL:
	cO = c + 28
	cP = int32(uint32(ak)>>2) & 7
	if ak&32 != 0 {
		cQ = cO
		goto bR
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = eL
bR:
	eM = Fn3316(m, cP, cQ+cP*i, Q)
	a = m.M
	al = eM
	goto l
bM:
	eJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cG = eJ
	goto bN
bO:
	E = Fn3297(m, Q, 127)
	a = m.M
	if E != 0 {
		goto bS
	}
	F = 0
	goto g
bP:
	cK = cJ<<5 + 19723380
	goto bQ
bS:
	cL = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if cL&32 == 0 {
		goto bT
	}
	if cL&64 != 0 {
		goto bU
	}
	cM = 28
bV:
	cN = E + cM
bW:
	if Q == 0 {
		al = E
		goto l
	}
	base.MemoryCopy(m, cN, cH, Q)
	F = E
	goto g
bT:
	eK = *(*int32)(unsafe.Add(a, uint32(E+28)))
	cN = eK
	goto bW
bU:
	cM = 20
	goto bV
F:
	Fn4503(m, 16937432, 569)
	a = m.M
	aY = -1
	goto G
aH:
	eR = Fn1700(m, d, j)
	a = m.M
	aY = eR
	goto G
}
func Fn9151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var as, G, e, f, l, n, x, at, aK, aL, aM, v, h, i, d, j int32
	var o, k, a, R, c, p, r, g, au, aN, av, aO, aw, aP, ax, aQ int32
	var s, ay, y, az, A, aR, aS, aA, S, aB, T, E, F, t, aC, B int32
	var aT, aU, aV, aD, aE, aW, aX, aY, aF, aG, aZ, a0, U, a1, V, W int32
	var aH, P, X, q, Y, u, Z, aI, aa, Q, C, ab, w, aJ, z, a2 int32
	var a3, a4, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, H, I int32
	var J, K, ao, ap, aq, ar, L, N, D, O, a5 int32
	as = 0
	G = l0 + 72
	e = l1
	f = 1
	l = as
	n = as
a:
	x = e + 2
	at = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	switch at + -216 {
	case 0, 1, 2, 3:
		goto t
	case 4, 5, 6, 7:
		e = x
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto y
	default:
	}
	if at != 0 {
		goto i
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(e+3))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(G+aL))))
	switch aM + -3 {
	case 0:
		L = x
		N = f
		D = l
		O = n
	default:
		e = x
		goto a
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto t
	case 6, 7:
		goto B
	case 8, 14:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 18:
		goto F
	case 19, 21, 26:
		goto i
	}
j:
	if l2 <= D {
		e = L
		f = N
		l = D
		n = O
		goto a
	}
	a5 = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+D<<4+12))) = uint8(a5)
	e = L
	f = N
	l = D
	n = O
	goto a
k:
	e = ao + 3
	f = ap
	l = aq
	n = ar
	goto a
f:
	e = H + 4
	f = I
	l = J
	n = K
	goto a
b:
	i = e
	j = x
	k = f
	R = l
	p = n
	g = v
	h = i
	d = j
	o = k
	a = R
	c = p
	r = g
c:
	switch r {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8:
		goto O
	default:
	}
	if o == 2 {
		goto d
	}
u:
	return a
P:
	v = 7
	goto b
Q:
	v = 6
	goto b
E:
	v = 5
	goto b
D:
	v = 4
	goto b
C:
	v = 9
	goto b
B:
	v = 8
	goto b
F:
	switch f + -1 {
	case 0:
		goto Q
	case 1:
		goto P
	default:
		e = x
		goto a
	}
v:
	v = 3
	goto b
i:
	if f != 0 {
		e = x
		goto a
	}
	goto v
t:
	if f != 0 {
		H = e
		I = f
		J = l
		K = n
		goto f
	}
	v = 2
	goto b
y:
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(e+3))))
	if 253 < uint32(aK) {
		e = x
		goto a
	}
	if f != 0 {
		e = x
		goto a
	}
	goto v
A:
	if f != 0 {
		ao = e
		ap = f
		aq = l
		ar = n
		goto k
	}
	v = 1
	goto b
z:
	v = 0
	goto b
l:
	i = ak
	j = al
	k = am
	p = an
	g = 0
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
m:
	i = ag
	j = ah
	k = ai
	p = aj
	g = 4
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
n:
	i = ac
	j = ad
	k = ae
	p = af
	g = 5
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
o:
	Z = X
	aa = d
	C = Y
	u = Z
	aI = aa
	Q = C
p:
	switch Q {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	if l2 <= a {
		goto T
	}
	a4 = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+a<<4+12))) = uint8(a4)
T:
	C = 0
	Q = C
	goto p
d:
	X = d
	q = c
	Y = 1
	goto o
U:
	i = s
	j = y
	k = A
	g = 8
	h = i
	d = j
	o = k
	r = g
	goto c
g:
	i = d
	j = t
	k = P
	g = 3
	h = i
	d = j
	o = k
	r = g
	goto c
w:
	i = d
	j = t
	k = aH
	g = 2
	h = i
	d = j
	o = k
	r = g
	goto c
V:
	i = d
	j = t
	k = B
	g = 1
	h = i
	d = j
	o = k
	r = g
	goto c
W:
	X = h
	q = c
	Y = 2
	goto o
q:
	R = V
	p = W
	g = 6
	a = R
	c = p
	r = g
	goto c
O:
	switch o + -1 {
	case 0:
		V = a
		W = c
		goto q
	case 1:
		goto W
	default:
		e = d
		f = o
		l = a
		n = c
		goto a
	}
N:
	if l2 <= a {
		goto d
	}
	aD = l3 + a<<4
	aE = aD + 12
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if aW == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(b, uint32(aD+4)))
	if d == aX {
		goto r
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(h+3))))
	if aY != 32 {
		goto r
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(h+4))))
	switch aF + -220 {
	case 0, 1, 2, 3:
		U = 8
		goto x
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto d
	case 35:
		goto X
	default:
	}
	if aF != 0 {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(h+5))))
	if aG == 32 {
		goto r
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(G+aG))))
	U = aZ
x:
	if U != c {
		goto d
	}
r:
	a1 = 0
	*(*uint8)(unsafe.Add(b, uint32(aE))) = uint8(a1)
	goto d
Y:
	e = y
	f = 0
	l = a
	n = c
	goto a
M:
	F = 0
	t = d + 2
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch aC + -216 {
	case 0, 1, 2, 3:
		aH = F
		goto w
	case 4, 5, 6, 7:
		e = t
		f = F
		l = a
		n = c
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		P = F
		goto g
	case 39:
		goto Z
	default:
	}
	if aC != 0 {
		P = F
		goto g
	}
	B = 0
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(d+3))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(G+aT))))
	switch aU + -3 {
	case 0:
		L = t
		N = B
		D = a
		O = c
		goto j
	default:
		e = t
		f = B
		l = a
		n = c
		goto a
	case 2:
		ak = d
		al = t
		am = B
		an = c
		goto l
	case 3:
		goto V
	case 4:
		aH = B
		goto w
	case 8, 14:
		goto u
	case 9:
		ag = d
		ah = t
		ai = B
		aj = c
		goto m
	case 10:
		ac = d
		ad = t
		ae = B
		af = c
		goto n
	case 19, 21, 26:
		P = B
		goto g
	}
aa:
	if l2 <= a {
		goto ab
	}
	*(*int32)(unsafe.Add(b, uint32(l3+a<<4+8))) = d
ab:
	V = a + 1
	W = 13
	goto q
e:
	X = h
	q = E
	Y = 0
	goto o
L:
	if o == 2 {
		goto ac
	}
	aB = 13
	if l2 <= a {
		E = aB
		goto e
	}
	T = 4
	*(*int32)(unsafe.Add(b, uint32(l3+a<<(uint(T)%32)+T))) = h + T
	E = aB
	goto e
K:
	if o == 2 {
		goto ad
	}
	aA = 12
	if l2 <= a {
		E = aA
		goto e
	}
	S = 4
	*(*int32)(unsafe.Add(b, uint32(l3+a<<(uint(S)%32)+S))) = h + S
	E = aA
	goto e
s:
	ay = 1
	y = s + 2
	az = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if uint32(az+-216) < 4 {
		H = s
		I = ay
		J = a
		K = c
		goto f
	}
	if az != 0 {
		e = y
		f = ay
		l = a
		n = c
		goto a
	}
	A = 1
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(s+3))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(G+aR))))
	switch aS + -3 {
	case 0:
		L = y
		N = A
		D = a
		O = c
		goto j
	default:
		e = y
		f = A
		l = a
		n = c
		goto a
	case 2:
		ak = s
		al = y
		am = A
		an = c
		goto l
	case 3:
		ao = s
		ap = A
		aq = a
		ar = c
		goto k
	case 4:
		H = s
		I = A
		J = a
		K = c
		goto f
	case 6, 7:
		goto U
	case 8, 14:
		goto u
	case 9:
		ag = s
		ah = y
		ai = A
		aj = c
		goto m
	case 10:
		ac = s
		ad = y
		ae = A
		af = c
		goto n
	case 18:
		goto Y
	}
h:
	s = d
	goto s
J:
	if l2 <= a {
		goto h
	}
	ax = l3 + a<<4
	*(*int32)(unsafe.Add(b, uint32(ax))) = d
	aQ = 1
	*(*uint8)(unsafe.Add(b, uint32(ax+12))) = uint8(aQ)
	goto h
I:
	if l2 <= a {
		goto ae
	}
	aw = l3 + a<<4
	*(*int32)(unsafe.Add(b, uint32(aw))) = d
	aP = 1
	*(*uint8)(unsafe.Add(b, uint32(aw+12))) = uint8(aP)
ae:
	s = h + 4
	goto s
H:
	if l2 <= a {
		goto af
	}
	av = l3 + a<<4
	*(*int32)(unsafe.Add(b, uint32(av))) = d
	aO = 1
	*(*uint8)(unsafe.Add(b, uint32(av+12))) = uint8(aO)
af:
	s = h + 3
	goto s
G:
	if o != 0 {
		e = d
		f = o
		l = a
		n = c
		goto a
	}
	if l2 <= a {
		goto h
	}
	au = l3 + a<<4
	*(*int32)(unsafe.Add(b, uint32(au))) = d
	aN = 1
	*(*uint8)(unsafe.Add(b, uint32(au+12))) = uint8(aN)
	goto h
ad:
	if c != 12 {
		E = c
		goto e
	}
	if l2 <= a {
		goto ag
	}
	*(*int32)(unsafe.Add(b, uint32(l3+a<<4+8))) = d
ag:
	V = a + 1
	W = 12
	goto q
ac:
	if c == 13 {
		goto aa
	}
	E = c
	goto e
Z:
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(d+3))))
	if 253 < uint32(aV) {
		e = t
		f = F
		l = a
		n = c
		goto a
	}
	P = F
	goto g
X:
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(h+5))))
	if uint32(a0) < 254 {
		goto d
	}
	U = 0
	goto x
ah:
	aa = w
	C = 2
	aI = aa
	Q = C
	goto p
ai:
	i = u
	j = w
	k = z
	p = q
	g = 7
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
aj:
	i = u
	j = w
	k = z
	p = q
	g = 9
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
S:
	ab = 2
	w = u + ab
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if uint32(aJ+-216) < 4 {
		H = u
		I = ab
		J = a
		K = q
		goto f
	}
	if aJ != 0 {
		e = w
		f = ab
		l = a
		n = q
		goto a
	}
	z = 2
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(u+3))))
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(G+a2))))
	switch a3 + -3 {
	case 0:
		L = w
		N = z
		D = a
		O = q
		goto j
	default:
		e = w
		f = z
		l = a
		n = q
		goto a
	case 2:
		ak = u
		al = w
		am = z
		an = q
		goto l
	case 3:
		ao = u
		ap = z
		aq = a
		ar = q
		goto k
	case 4:
		H = u
		I = z
		J = a
		K = q
		goto f
	case 6, 7:
		goto ah
	case 8, 14:
		goto aj
	case 9:
		ag = u
		ah = w
		ai = z
		aj = q
		goto m
	case 10:
		ac = u
		ad = w
		ae = z
		af = q
		goto n
	case 18:
		goto ai
	}
R:
	Z = aI
	C = 1
	u = Z
	Q = C
	goto p
}
