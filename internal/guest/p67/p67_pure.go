//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66"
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
	aQ = Fn1567(m, bB, c)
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
	Fn2144(m, c)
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
	Fn2144(m, c)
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
	bu = Fn3182(m, b)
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
		Fn4116(m, bw, 16929449)
		a = m.M
		l = bv
		goto c
	}
	aC = 20275416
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
	aH = aG*24 + 20302276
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
	bA = Fn3056(m, aM, aN+aM*r, A)
	a = m.M
	I = bA
	goto e
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aD = bx
	goto aR
aS:
	s = Fn3042(m, A, 127)
	a = m.M
	if s != 0 {
		goto aW
	}
	l = 0
	goto c
aT:
	aH = aG<<5 + 20301252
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
	Fn4116(m, bE, 16886102)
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
		Fn4116(m, bG, 16886060)
		a = m.M
		n = bF
		goto i
	}
	d = Fn4698(m, l10, 36)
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
	Fn4116(m, bJ, 16794695)
	a = m.M
	J = bI
r:
	if J == 0 {
		u = X
		goto b
	}
	aX = 16
	t = Fn4698(m, l10, aX)
	a = m.M
	if t != 0 {
		goto a6
	}
	bK = Fn4137(m)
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
	h = Fn4698(m, bL, 36)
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
	f = Fn4698(m, bH, 36)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, bB, 16915269)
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
	Fn3722(m, n)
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
	Fn4734(m, 16797950, 17037819)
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
	E = Fn3603(m, 1, cY)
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
	g = Fn4698(m, c0, 36)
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
	ax = Fn2362(m, 4)
	a = m.M
	if ax != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	bM = Fn1132(m, bL)
	a = m.M
b:
	bi = l0 + 88
	cO = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cO + -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bI, 16915269)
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
	Fn3722(m, p)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cM = *(*int32)(unsafe.Add(a, _consts[2]))
	cN = Fn1132(m, cM)
	a = m.M
	goto b
S:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	cL = Fn1132(m, cK)
	a = m.M
	goto b
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto U
	}
	b4 = Fn4137(m)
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
	Fn2365(m, e)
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
	Fn2365(m, e)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bP, 16915269)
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
	Fn3722(m, r)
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
	aQ = Fn2364(m, e, q<<3)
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
		b5 = Fn4137(m)
		a = m.M
		d = 0
		goto d
	}
	P = O + 12
	j = Fn4698(m, b3, P)
	a = m.M
	if j != 0 {
		goto am
	}
	b6 = Fn4137(m)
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
	W = Fn3603(m, 1, cs)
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
	f = Fn4698(m, cG, 36)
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
	k = Fn3603(m, cu+1, cv)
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
func Fn325(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, T, i, o, U, V, bE, W, X, Y, Z, bF, f, bG, g, bH int32
	var bI, bJ, bK, aa, s, ab, t, ac, bL, bM, bN, u, bO, ad, bP, ae int32
	var af, ag, ah, bQ, bR, bS, v, bT, ai, bU, aj, ak, al, am, w, bV int32
	var x, an, y, ao, ap, j, aq, bW, bX, bY, c, bZ, ar, b0, as, b1 int32
	var at, au, b2, av, aw, k, p, ax, ay, b3, az, aA, aB, aC, b4, aD int32
	var b5, aE, z, b6, b7, b8, A, b9, aF, ca, aG, q, aH, cb, cc, cd int32
	var B, ce, aI, cf, aJ, r, aK, cg, ch, aL, aM, ci, aN, cj, C, aO int32
	var aP, aQ, aR, ck, aS, cl, aT, cm, aU, cn, aV, co, cp, cq, D, cr int32
	var aW, cs, aX, aY, ct, aZ, cu, cv, cw, E, cx, a0, cy, a1, h, a2 int32
	var cz, cA, a3, a4, cB, a5, cC, F, a6, a7, a8, a9, cD, ba, cE, bb int32
	var cF, bc, bd, cG, cH, be, bf, cI, cJ, cK, G, cL, bg, cM, bh, bi int32
	var bj, H, I, cN, J, bk, K, bl, bm, l, bn, bo, cO, cP, cQ, d int32
	var cR, bp, cS, bq, cT, br, cU, bs, cV, cW, cX, L, cY, bt, cZ, bu int32
	var bv, N, O, c0, P, bw, Q, bx, by, n, R, bz, c1, c2, c3, e int32
	var c4, bA, c5, bB, c6, bC, b, bD, c7 int32
	_, _ = ck, cD
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i != 0 {
		goto p
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG != 0 {
		b = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != bH {
		goto f
	}
	bI = Fn64(m, l0)
	a = m.M
	if -1 < bI {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	bD = l0 + 88
	c7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c7 + -1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bF, 16915269)
	a = m.M
	goto e
p:
	o = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = 8192
	if uint32(U+V) < uint32(o) {
		Z = 0
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if bE != 0 {
		X = 1
		Y = U
		goto s
	}
	Fn3722(m, i)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i+788)))
	X = base.B2i32(uint32(o) <= uint32(W+V))
	Y = W
s:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(o))
r:
	m.G0 = o
	if Z == 0 {
		goto e
	}
	goto d
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(bK+g<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	ab = 12
	t = *(*int32)(unsafe.Add(a, uint32(aa+ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	if ac != bL {
		u = ac
		goto t
	}
	bM = Fn64(m, l0)
	a = m.M
	if bM < 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bN
t:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(bO+u<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bP != 632 {
		ae = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	ae = ad
v:
	af = ae
w:
	if af == 0 {
		goto c
	}
	ag = Fn165(m, l0)
	a = m.M
	if ag == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ah != bQ {
		v = ah
		goto x
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bS
x:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bT+v<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bU != 650 {
		aj = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	aj = ai
z:
	ak = aj
A:
	if ak == 0 {
		goto c
	}
	al = Fn165(m, l0)
	a = m.M
	if al == 0 {
		goto c
	}
	am = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w+-1 < am {
		j = am
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = w<<2 + bV + -4
	an = w
B:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ao+-4) < 3 {
		goto C
	}
	if ao != 0 {
		j = y
		goto g
	}
C:
	ap = an + -1
	if 0 < ap {
		x = x + -4
		an = ap
		goto B
	}
	j = y
g:
	if j == 0 {
		b = f
		goto a
	}
	aq = 20
	bW = *(*int32)(unsafe.Add(a, uint32(j+aq)))
	bX = *(*int32)(unsafe.Add(a, uint32(j+24)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	c = Fn4698(m, bY, 48)
	a = m.M
	if c == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17
	*(*int32)(unsafe.Add(a, uint32(c+44))) = bX
	*(*int32)(unsafe.Add(a, uint32(c+40))) = bW
	*(*int32)(unsafe.Add(a, uint32(c+36))) = s
	*(*int32)(unsafe.Add(a, uint32(c+32))) = t
	*(*int32)(unsafe.Add(a, uint32(c+8))) = al
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ag
D:
	if c == 0 {
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ == 0 {
		b = c
		goto a
	}
E:
	ar = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(b0+88)))
	if as == ar {
		at = ar
		goto F
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = b1
F:
	if at == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bJ != 0 {
		b = f
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if b2 == 0 {
		be = au
		goto h
	}
	if au != 0 {
		b = f
		goto a
	}
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if k != 0 {
		goto G
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	af = 0
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto A
h:
	if be != 0 {
		b = f
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bf != cI {
		G = bf
		goto H
	}
	cJ = Fn64(m, l0)
	a = m.M
	if cJ < 0 {
		goto I
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = cK
H:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(cL+G<<2)))
	cM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cM != 632 {
		bh = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	bh = bg
J:
	bi = bh
K:
	if bi == 0 {
		goto j
	}
	bj = Fn165(m, l0)
	a = m.M
	if bj == 0 {
		goto j
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I+-1 < H {
		l = H
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = I<<2 + cN + -4
	bk = I
L:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(bl+-4) < 3 {
		goto M
	}
	if bl != 0 {
		l = K
		goto k
	}
M:
	bm = bk + -1
	if 0 < bm {
		J = J + -4
		bk = bm
		goto L
	}
	l = K
k:
	if l == 0 {
		b = H
		goto a
	}
	bn = 0
	bo = 20
	cO = *(*int32)(unsafe.Add(a, uint32(l+bo)))
	cP = *(*int32)(unsafe.Add(a, uint32(l+24)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+bo)))
	d = Fn4698(m, cQ, 48)
	a = m.M
	if d == bn {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	*(*int32)(unsafe.Add(a, uint32(d+44))) = cP
	*(*int32)(unsafe.Add(a, uint32(d+40))) = cO
	*(*int32)(unsafe.Add(a, uint32(d+36))) = s
	*(*int32)(unsafe.Add(a, uint32(d+32))) = t
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bj
N:
	if d == 0 {
		goto O
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cR == 0 {
		b = d
		goto a
	}
O:
	bp = 0
	cS = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(cS+88)))
	if bq == bp {
		br = bp
		goto P
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = cT
P:
	if br == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
l:
	aD = l0 + 60
	b5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b5 != 0 {
		goto b
	}
	aE = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(aE)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != b6 {
		A = z
		goto Q
	}
	b7 = Fn64(m, l0)
	a = m.M
	if b7 < 0 {
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = b8
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(b9+A<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ca != 632 {
		aG = 0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aG = aF
S:
	q = aG
T:
	if q == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aH != cb {
		B = aH
		goto U
	}
	cc = Fn64(m, l0)
	a = m.M
	if cc < 0 {
		goto V
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = cd
U:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(ce+B<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cf != 650 {
		aJ = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aJ = aI
W:
	r = aJ
X:
	if r == 0 {
		goto m
	}
	aK = 0
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	ch = *(*int32)(unsafe.Add(a, uint32(q+12)))
	aL = 16
	aM = *(*int32)(unsafe.Add(a, uint32(q+aL)))
	ci = *(*int32)(unsafe.Add(a, uint32(r+20)))
	aN = *(*int32)(unsafe.Add(a, uint32(r+24)))
	cj = m.G0
	C = cj - aL
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	aO = -5
	if aM == aO {
		goto Y
	}
	aP = aM + 1
Z:
	aQ = -5
	if aN == aQ {
		goto aa
	}
	aR = aN + 1
ab:
	ck = Fn89(m, l0, cg, ch, aP, ci, aR, 16995634, aK)
	a = m.M
	m.G0 = C + 16
	aS = 0
	cl = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = *(*int32)(unsafe.Add(a, uint32(cl+88)))
	if aT == aS {
		aU = aS
		goto ac
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = cm
ac:
	if aU != 0 {
		goto n
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	bd = l0 + 88
	cG = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cG + -1
	cH = *(*int32)(unsafe.Add(a, uint32(aD)))
	be = cH
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, b4, 16915269)
	a = m.M
	goto l
G:
	p = m.G0
	ax = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ay = 8192
	if uint32(ax+ay) < uint32(p) {
		aC = 0
		goto ad
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if b3 != 0 {
		aA = 1
		aB = ax
		goto ae
	}
	Fn3722(m, k)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(k+788)))
	aA = base.B2i32(uint32(p) <= uint32(az+ay))
	aB = az
ae:
	aC = aA & base.B2i32(uint32(aB+-16384) <= uint32(p))
ad:
	m.G0 = p
	if aC == 0 {
		goto l
	}
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(aE))) = z
	cn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cn != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	co = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aV != co {
		D = aV
		goto af
	}
	cp = Fn64(m, l0)
	a = m.M
	if cp < 0 {
		goto ag
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = cq
af:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(cr+D<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cs != 632 {
		aX = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aX = aW
ah:
	aY = aX
ai:
	if aY == 0 {
		goto b
	}
	ct = Fn165(m, l0)
	a = m.M
	if ct == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aZ != cu {
		E = aZ
		goto aj
	}
	cv = Fn64(m, l0)
	a = m.M
	if cv < 0 {
		goto ak
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = cw
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cx+E<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cy != 650 {
		a1 = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	a1 = a0
al:
	h = a1
am:
	if h == 0 {
		goto b
	}
	a2 = 0
	cz = *(*int32)(unsafe.Add(a, _consts[4]))
	cA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a3 = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(h+a3)))
	cB = *(*int32)(unsafe.Add(a, uint32(h+20)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	cC = m.G0
	F = cC - a3
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a2
	a6 = -5
	if a4 == a6 {
		goto an
	}
	a7 = a4 + 1
ao:
	a8 = -5
	if a5 == a8 {
		goto ap
	}
	a9 = a5 + 1
aq:
	cD = Fn89(m, l0, cz, cA, a7, cB, a9, 16995591, a2)
	a = m.M
	m.G0 = F + 16
	ba = 0
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	bb = *(*int32)(unsafe.Add(a, uint32(cE+88)))
	if bb == ba {
		bc = ba
		goto ar
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = cF
ar:
	if bc == 0 {
		goto b
	}
	goto n
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = 0
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
	goto X
Y:
	aP = aO
	goto Z
aa:
	aR = aQ
	goto ab
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = 0
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto am
an:
	a7 = a6
	goto ao
ap:
	a9 = a8
	goto aq
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU != 0 {
		b = f
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bs != cV {
		L = bs
		goto as
	}
	cW = Fn64(m, l0)
	a = m.M
	if cW < 0 {
		goto at
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = cX
as:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(cY+L<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cZ != 632 {
		bu = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	bu = bt
au:
	bv = bu
av:
	if bv == 0 {
		goto aw
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if O+-1 < N {
		n = N
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = O<<2 + c0 + -4
	bw = O
ax:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bx+-4) < 3 {
		goto ay
	}
	if bx != 0 {
		n = Q
		goto o
	}
ay:
	by = bw + -1
	if 0 < by {
		P = P + -4
		bw = by
		goto ax
	}
	n = Q
o:
	if n == 0 {
		b = N
		goto a
	}
	R = 0
	bz = 20
	c1 = *(*int32)(unsafe.Add(a, uint32(n+bz)))
	c2 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+bz)))
	e = Fn4698(m, c3, 48)
	a = m.M
	if e == R {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(e+44))) = c2
	*(*int32)(unsafe.Add(a, uint32(e+40))) = c1
	*(*int32)(unsafe.Add(a, uint32(e+36))) = s
	*(*int32)(unsafe.Add(a, uint32(e+32))) = t
	*(*int32)(unsafe.Add(a, uint32(e+8))) = R
	*(*int32)(unsafe.Add(a, uint32(e+4))) = R
az:
	if e == 0 {
		goto aA
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c4 == 0 {
		b = e
		goto a
	}
aA:
	bA = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = *(*int32)(unsafe.Add(a, uint32(c5+88)))
	if bB == bA {
		bC = bA
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	bC = c6
aB:
	if bC == 0 {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bi = 0
	goto K
aw:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	b = f
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bv = 0
	goto av
}
func Fn719(m *base.Module, l0 int32, l1 int32) int32 {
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
	a0 = Fn516(m, l1, r+4, 284)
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
	Fn4116(m, a2, 16907705)
	a = m.M
	o = a1
d:
	Fn515(m, r+4)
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
	Fn4116(m, a7, 16862115)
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
	Fn2144(m, i)
	a = m.M
i:
	return n
m:
	g = Fn2147(m, 20152128)
	a = m.M
	if g == 0 {
		o = 0
		goto d
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = A
	B = Fn740(m, A, E)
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
	Fn2144(m, g)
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
	a5 = Fn2004(m, F, r+4, a4, 67)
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
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if D == a9 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7]))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))) = bb + -1
	Fn2197(m, D)
	a = m.M
	z = D
q:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = -1
	base.MemoryFill(m, z+16, int32(0), int32(12))
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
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
	h = Fn708(m, y, d, a8, H, ah, 2)
	a = m.M
	b = Fn2147(m, 20152128)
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
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 20268832
	ai = 20268848
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ai
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = be
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	aj = b
t:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aj
	p = Fn2147(m, 20152128)
	a = m.M
	if p == 0 {
		al = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+28))) = 20268832
	ak = 20268848
	*(*int32)(unsafe.Add(a, uint32(p+20))) = ak
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ak
	bf = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn4116(m, bh, 16907705)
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
	aa = Fn4222(m, 20216096, 3)
	a = m.M
	if aa != 0 {
		z = aa
		goto q
	}
	goto y
k:
	Fn2144(m, c)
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
	Fn4116(m, bx, 16907705)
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
	e = Fn2147(m, 20152128)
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
	Fn4116(m, bj, 16907759)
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
		t = 20268832
		goto f
	}
	if !(uint32(d) < 2147483631) {
		bk = 0
		bl = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bl, 16928966)
		a = m.M
		t = bk
		goto f
	}
	s = Fn2372(m, d+17)
	a = m.M
	if s == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20154224
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = am + 1
I:
	Fn2197(m, s)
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
	an = Fn4137(m)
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
	Fn2144(m, e)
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
	Fn4116(m, br, 16907759)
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
		v = 20268832
		goto g
	}
	if !(uint32(h) < 2147483631) {
		bs = 0
		bt = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bt, 16928966)
		a = m.M
		v = bs
		goto g
	}
	u = Fn2372(m, h+17)
	a = m.M
	if u == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20154224
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = az + 1
P:
	Fn2197(m, u)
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
	aA = Fn4137(m)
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
	Fn2144(m, b)
	a = m.M
	q = 0
	goto e
B:
	f = Fn2147(m, 20152128)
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
	Fn4116(m, bz, 16907759)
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
		x = 20268832
		goto h
	}
	if !(uint32(j) < 2147483631) {
		bA = 0
		bB = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bB, 16928966)
		a = m.M
		x = bA
		goto h
	}
	w = Fn2372(m, j+17)
	a = m.M
	if w == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20154224
	aI = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = aI + 1
W:
	Fn2197(m, w)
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
	aJ = Fn4137(m)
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
	Fn2144(m, f)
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
func Fn767(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 16960689
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 3130
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	bJ = Fn4108(m, bH, bI, 16879944, r)
	a = m.M
	m.G0 = r + ar
	c = 0
a:
	m.G0 = z + 16
	return c
I:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bK != 20154224 {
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
	bO = Fn516(m, l0, h+4, 284)
	a = m.M
	if bO < av {
		W = av
		goto l
	}
	T = 0
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = Fn743(m, bP, T)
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
	bT = Fn2004(m, V, h+4, bS, 67)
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
	Fn2144(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	if bU != 0 {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13]))) = g
m:
	Fn515(m, h+4)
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
	if C != 20187664 {
		goto R
	}
	ay = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < s {
		goto S
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bZ, 17003519)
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
	l = Fn507(m, j)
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
	Fn2144(m, j)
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
	Fn2144(m, R)
	a = m.M
d:
	bD = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	if c9 != 0 {
		goto Y
	}
	da = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = da
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))) = b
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
	Fn2365(m, g)
	a = m.M
	goto m
P:
	Fn515(m, h+4)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(g+260)))
	bX = Fn744(m, g, bW)
	a = m.M
	W = bX
	goto l
R:
	if C != 20216096 {
		goto Z
	}
	bc = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < k {
		goto aa
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cC, 17003519)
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
	p = Fn507(m, cL)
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
	Fn2144(m, P)
	a = m.M
i:
	bA = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	if c7 != 0 {
		goto ah
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13]))) = d
	c = bA
	goto a
S:
	b0 = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	X = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	if X == b0 {
		goto ai
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13]))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12]))) = b2 + -1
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
	aA = Fn740(m, 0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+256))) = aA
	if aA != 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	if b4 != 0 {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = e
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
	az = Fn2362(m, 272)
	a = m.M
	if az != 0 {
		e = az
		goto aj
	}
	b3 = Fn4137(m)
	a = m.M
	goto z
al:
	Fn2365(m, e)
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
	cA = Fn744(m, b, bb-aj)
	a = m.M
	c = cA
	goto a
an:
	cx = *(*int32)(unsafe.Add(a, uint32(b+256)))
	bb = a9
	L = cx
	goto q
V:
	aI = Fn1656(m, l)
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
	ce = *(*int32)(unsafe.Add(a, _consts[10]))
	cf = Fn4118(m, aL, ce)
	a = m.M
	if cf == cd {
		goto j
	}
	Fn4109(m, aJ)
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
	Fn2144(m, l)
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
	Fn4116(m, cm, 17003519)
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
	Fn4116(m, cj, 17038251)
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
	cq = Fn643(m, J, w)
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
	af = Fn640(m, 0, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	if af != 0 {
		goto aF
	}
	o = -1
	goto b
aD:
	cr = Fn779(m, I, w)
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
	ag = Fn740(m, 0, w)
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
	y = Fn571(m, l0)
	a = m.M
	if y == 0 {
		goto aH
	}
	ap = Fn769(m, y, l0)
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
	Fn2144(m, y)
	a = m.M
	c = ap
	goto a
aa:
	cD = 0
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[13])))
	if ak == cD {
		goto aI
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[13]))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12]))) = cF + -1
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
	be = Fn740(m, 0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+256))) = be
	if be != 0 {
		goto F
	}
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	cH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12])))
	if cH != 0 {
		goto aL
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13]))) = f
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
	bd = Fn2362(m, 272)
	a = m.M
	if bd != 0 {
		f = bd
		goto aJ
	}
	cG = Fn4137(m)
	a = m.M
	goto G
aL:
	Fn2365(m, f)
	a = m.M
	goto G
ab:
	am = al + 16
	goto v
w:
	cV = *(*int32)(unsafe.Add(a, uint32(d+260)))
	cW = Fn744(m, d, cV)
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
	Fn4116(m, cU, 17038251)
	a = m.M
	goto ag
ae:
	if uint32(q) < 256 {
		goto aM
	}
	goto x
ad:
	bi = Fn1656(m, p)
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
	cP = *(*int32)(unsafe.Add(a, _consts[10]))
	cQ = Fn4118(m, bl, cP)
	a = m.M
	if cQ == cO {
		goto k
	}
	Fn4109(m, bj)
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
	Fn2144(m, p)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[14]))
	c6 = Fn4103(m, c5, 16841071, z)
	a = m.M
	c = c4
	goto a
aH:
	aq = 0
	cY = *(*int32)(unsafe.Add(a, _consts[14]))
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ+88)))
	if bv == aq {
		bw = aq
		goto aP
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = c0
aP:
	c1 = Fn4118(m, bw, cY)
	a = m.M
	if c1 == 0 {
		c = aq
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = c2
	goto E
ah:
	Fn2365(m, d)
	a = m.M
	c = bA
	goto a
Y:
	Fn2365(m, b)
	a = m.M
	c = bD
	goto a
}
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aj = Fn4244(m, U, p, l2, q, 20155352, q, 3, q, q, h+20)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[14]))
	if ac != 0 {
		goto y
	}
	aN = 16791938
z:
	Fn4116(m, bZ, aN)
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
	Fn2144(m, br)
	a = m.M
	b = bs
	goto a
c:
	if l0 != 20154224 {
		goto A
	}
	b = d
	goto a
n:
	f = Fn2628(m, g, 20277300)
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
	cd = Fn850(m, t, f, ad, ad, ad)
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
	Fn2144(m, f)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, b4, 16791971)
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
	bM = *(*int32)(unsafe.Add(a, _consts[14]))
	if J != 20198636 {
		goto N
	}
	aA = 16920033
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(n))) = 16841824
	bP = Fn4103(m, bM, 16847981, n)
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
	by = *(*int32)(unsafe.Add(a, _consts[14]))
	if y != 20198636 {
		goto Q
	}
	an = 16920033
R:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(l))) = 16841824
	bB = Fn4103(m, by, 16847981, l)
	a = m.M
	m.G0 = l + 16
	b = 0
	goto a
P:
	c = Fn3114(m, y, h+16)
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
	Fn4116(m, bI, 16867040)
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
	e = Fn3114(m, J, h+12)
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
	Fn4116(m, bX, 16867040)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[15]))
	d = b0
	goto c
y:
	aN = 16791971
	goto z
H:
	if P == 0 {
		goto n
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[14]))
	b8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+84)))
	if b9&268435456 != 0 {
		goto ad
	}
	aO = 16791938
ae:
	Fn4116(m, b7, aO)
	a = m.M
	b = b6
	goto a
I:
	b5 = Fn3093(m, g, O, P)
	a = m.M
	d = b5
	goto c
ad:
	aO = 16904849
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
	cg = Fn4108(m, t, aR, 16878702, i+16)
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
	Fn2144(m, u)
	a = m.M
q:
	af = 0
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	if f == af {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = f
	cj = Fn4133(m, t, aU, 16797469, i+48)
	a = m.M
	o = af
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	ch = Fn4108(m, t, aR, 16878656, i)
	a = m.M
	o = ae
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = B
	ck = Fn4133(m, t, aU, 16797426, i+32)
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
	cn = *(*int32)(unsafe.Add(a, _consts[14]))
	co = Fn4103(m, cn, 16973809, h)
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
		ct = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4116(m, ct, 16904849)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	cv = m.G0
	R = cv - 16
	m.G0 = R
	v = Fn507(m, g)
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
	cG = *(*int32)(unsafe.Add(a, _consts[14]))
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(cH+88)))
	if be == ai {
		bf = ai
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be+4)))
	bf = cI
ao:
	cJ = Fn4118(m, bf, cG)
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
	Fn2144(m, S)
	a = m.M
h:
	cL = Fn767(m, g)
	a = m.M
	d = cL
	goto c
ap:
	if j != 0 {
		goto aq
	}
	T = 20268832
k:
	d = T
	goto c
r:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cN, 16790865)
	a = m.M
	b = cM
	goto a
am:
	if -1 < j {
		goto ap
	}
	goto r
al:
	a5 = Fn1656(m, v)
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
	cy = *(*int32)(unsafe.Add(a, _consts[10]))
	cz = Fn4118(m, a7, cy)
	a = m.M
	if cz == cx {
		goto i
	}
	Fn4109(m, ah)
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
	Fn2144(m, v)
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
	cD = Fn4108(m, ah, a4, 16871016, R)
	a = m.M
	goto i
as:
	a8 = -2147483648
	goto at
aq:
	if !(uint32(j) < 2147483631) {
		cO = 0
		cP = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, cP, 16928966)
		a = m.M
		T = cO
		goto k
	}
	w = Fn2373(m, 1, j+17)
	a = m.M
	if w == 0 {
		cQ = Fn4137(m)
		a = m.M
		T = cQ
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20154224
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = bk + 1
au:
	Fn2197(m, w)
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
func Fn1364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l2 != 20198636 {
		bp = 0
		bq = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4116(m, bq, 16811333)
		a = m.M
		return bp
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S == 20182860 {
		goto w
	}
	au = 20182860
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
	if Y == 20182860 {
		goto B
	}
	aF = 20182860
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
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	if ae == bN {
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17]))) = bP + -1
	h = ae
i:
	Fn2197(m, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h+8))) = 4607182418800017408
	return h
j:
	cB = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	if aq == cB {
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16]))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17]))) = cD + -1
	s = aq
k:
	Fn2197(m, s)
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
	Fn4147(m, 16960771, 3573)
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
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < aE {
		ap = 20199428
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = aE + 1
	return 20199428
M:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+87))))
	if bw&1 == 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4116(m, bx, 16951298)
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
	cG = Fn1695(m, l0, t+8)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if !(bn < 1025) {
		bz = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bz, 16802109)
		a = m.M
		e = float64(-1)
		goto a
	}
	cH = Fn12583(m, cG, base.I32_wrap_i64(bn))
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
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	if ag == bW {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = bY + -1
	j = ag
m:
	Fn2197(m, j)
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
	Fn4147(m, 16960771, 3573)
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
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < aP {
		ap = 20199428
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = aP + 1
	return 20199428
V:
	bG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if bH&1 == 0 {
		bI = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4116(m, bI, 16951298)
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
	cJ = Fn1695(m, l1, u+8)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if !(bo < 1025) {
		bK = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bK, 16802109)
		a = m.M
		f = float64(-1)
		goto b
	}
	cK = Fn12583(m, cJ, base.I32_wrap_i64(bo))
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
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	af = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	if af == bS {
		goto ad
	}
	bT = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = bU + -1
	i = af
n:
	Fn2197(m, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i+8))) = bc
	aS = i
ae:
	return aS
I:
	w = Fn2372(m, 16)
	a = m.M
	if w == 0 {
		bQ = *(*int32)(unsafe.Add(a, _consts[2]))
		bR = Fn1132(m, bQ)
		a = m.M
		return bR
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20182860
	aQ = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aQ {
		h = w
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aQ + 1
	h = w
	goto i
ab:
	bc = bb
	goto ac
ad:
	y = Fn2372(m, 16)
	a = m.M
	if y == 0 {
		bV = Fn4137(m)
		a = m.M
		aS = bV
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20182860
	aR = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aR {
		i = y
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aR + 1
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
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	if aj == b9 {
		goto aj
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16]))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17]))) = cb + -1
	n = aj
o:
	Fn2197(m, n)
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
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	if ah == b1 {
		goto am
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17]))) = b3 + -1
	k = ah
p:
	Fn2197(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = math.Float64frombits(uint64(0x7ff0000000000000))
	aV = k
an:
	return aV
T:
	A = Fn2372(m, 16)
	a = m.M
	if A == 0 {
		bZ = *(*int32)(unsafe.Add(a, _consts[2]))
		b0 = Fn1132(m, bZ)
		a = m.M
		return b0
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20182860
	aT = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aT {
		j = A
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aT + 1
	j = A
	goto m
al:
	b5 = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	if ai == b5 {
		goto ao
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17]))) = b7 + -1
	l = ai
q:
	Fn2197(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = float64(0)
	aX = l
ap:
	return aX
am:
	C = Fn2372(m, 16)
	a = m.M
	if C == 0 {
		b4 = Fn4137(m)
		a = m.M
		aV = b4
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 20182860
	aU = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aU {
		k = C
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aU + 1
	k = C
	goto p
ao:
	E = Fn2372(m, 16)
	a = m.M
	if E == 0 {
		b8 = Fn4137(m)
		a = m.M
		aX = b8
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 20182860
	aW = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aW {
		l = E
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aW + 1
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
	ci = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, ci, 16864864)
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
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	if ak == cd {
		goto au
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17]))) = cf + -1
	o = ak
r:
	Fn2197(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = bh
	a1 = o
av:
	return a1
ah:
	bf = b
	goto ai
aj:
	G = Fn2372(m, 16)
	a = m.M
	if G == 0 {
		cc = Fn4137(m)
		a = m.M
		aZ = cc
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20182860
	aY = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aY {
		n = G
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aY + 1
	n = G
	goto o
as:
	bh = base.F64_copysign(bg, b)
	goto at
au:
	I = Fn2372(m, 16)
	a = m.M
	if I == 0 {
		cg = Fn4137(m)
		a = m.M
		a1 = cg
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 20182860
	a0 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < a0 {
		o = I
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = a0 + 1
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
	cn = *(*int32)(unsafe.Add(a, _consts[21]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+20)))
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 20198636)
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
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	al = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	if al == cj {
		goto az
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16]))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17]))) = cl + -1
	p = al
t:
	Fn2197(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = bj
	a3 = p
aA:
	return a3
ax:
	bj = b
	goto ay
az:
	K = Fn2372(m, 16)
	a = m.M
	if K == 0 {
		cm = Fn4137(m)
		a = m.M
		a3 = cm
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 20182860
	a2 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < a2 {
		p = K
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = a2 + 1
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
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	an = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	if an == cq {
		goto aE
	}
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16]))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17]))) = cs + -1
	q = an
u:
	Fn2197(m, q)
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
	*(*int32)(unsafe.Add(a, _consts[22])) = cu
	at = Fn12592(m, as, c)
	a = m.M
	if base.F64_ne(base.F64_abs(at), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aG
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = 68
	cv = *(*int32)(unsafe.Add(a, _consts[10]))
	cw = Fn4139(m, cv, a6, a6)
	a = m.M
	return 0
aC:
	bl = float64(1)
	goto aD
aE:
	N = Fn2372(m, 16)
	a = m.M
	if N == 0 {
		ct = Fn4137(m)
		a = m.M
		a5 = ct
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(N+4))) = 20182860
	a4 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < a4 {
		q = N
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = a4 + 1
	q = N
	goto u
aG:
	if am != 0 {
		goto aH
	}
	bm = base.F64_neg(at)
aI:
	cx = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	if ao == cx {
		goto aJ
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17]))) = cz + -1
	r = ao
v:
	Fn2197(m, r)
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
	P = Fn2372(m, 16)
	a = m.M
	if P == 0 {
		cA = Fn4137(m)
		a = m.M
		a8 = cA
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 20182860
	a7 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < a7 {
		r = P
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = a7 + 1
	r = P
	goto v
J:
	R = Fn2372(m, 16)
	a = m.M
	if R == 0 {
		cE = Fn4137(m)
		a = m.M
		ba = cE
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 20182860
	a9 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < a9 {
		s = R
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = a9 + 1
	s = R
	goto k
}
func Fn1456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = Fn4244(m, v, u, l2, l, 20185752, 2, 6, l, l, c+48)
	a = m.M
	if S == l {
		b = l
		goto a
	}
	e = S
r:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if w == 20157512 {
		h = T
		goto e
	}
	U = 20157512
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
	aL = *(*int32)(unsafe.Add(a, _consts[23]))
	aM = m.G0
	g = aM - 16
	m.G0 = g
	aN = *(*int32)(unsafe.Add(a, _consts[14]))
	if C != 20198636 {
		goto v
	}
	aa = 16920033
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17048647
	*(*int32)(unsafe.Add(a, uint32(g))) = 16880401
	aQ = Fn4103(m, aN, 16847981, g)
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
	aU = *(*int32)(unsafe.Add(a, _consts[14]))
	if p != 20198636 {
		goto y
	}
	ac = 16920033
z:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17042787
	*(*int32)(unsafe.Add(a, uint32(i))) = 16880401
	aX = Fn4103(m, aU, 16847981, i)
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
	q = 20198636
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
	if d != 20198636 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+64)))
	if a7 == 0 {
		goto i
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, a9, 16924250)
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
	bs = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, bs, 16923978)
	a = m.M
	b = br
	goto a
D:
	D = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if D == 0 {
		r = 20198636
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
	G = 20198636
I:
	H = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if H != 0 {
		goto J
	}
	ao = 20198636
K:
	aY = *(*int32)(unsafe.Add(a, uint32(e+20)))
	I = ao
	j = r
	s = G
	J = aY
L:
	ap = base.B2i32(j == 20198636)
	if j == 20198636 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&16 != 0 {
		goto j
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, a2, 16902058)
	a = m.M
	b = a1
	goto a
k:
	I = al
	j = am
	s = an
	J = 20198636
	goto L
l:
	al = 20198636
	am = ai
	an = aj
	goto k
G:
	ai = D
	aj = 20198636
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
	if s == 20198636 {
		d = I
		n = j
		K = ad
		o = 20198636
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
	if f == 20198636 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+87))))
	if bd&32 != 0 {
		goto m
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, bf, 16798371)
	a = m.M
	b = be
	goto a
i:
	if d == 20198636 {
		goto h
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, bb, 16924017)
	a = m.M
	b = ba
	goto a
m:
	if d == 20198636 {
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
	if ay != 20155656 {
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
	bq = Fn5018(m, bp, 16963702, 16985065, c)
	a = m.M
	m.G0 = O + aA
	if bq < 0 {
		b = bn
		goto a
	}
	P = 0
	k = Fn1443(m, h, p, P)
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
	Fn2144(m, Q)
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
	if d == 20198636 {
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
	if f == 20198636 {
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
	bi = Fn4103(m, bh, 16937236, c+16)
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
	bl = *(*int32)(unsafe.Add(a, _consts[14]))
	bm = Fn4103(m, bl, 16859048, c+32)
	a = m.M
	b = bm
	goto a
}
func Fn2232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, f, u, P, aC, aD, aE, j, Q, aF, b, g, R, S, T, U int32
	var s, aG, k, l, V, W, X, Y, Z, v, w, n, aa, x, ab, y int32
	var ac, z, ad, c, ae, af, A, B, aH, e, ag, aI, ah, C, ai, h int32
	var aj, ak, al, am, t, aJ, o, p, an, ao, ap, aq, ar, D, E, q int32
	var as, F, G, at, au, H, d, av, aw, r, I, J, ax, ay, K, aK int32
	var az, aL, aM, aA, aB, aN, aO, L, N, O, aP int32
	i = *(*int32)(unsafe.Add(a, uint32(l2+48)))
	f = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	u = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	if u == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u+48))) = i
f:
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i+52))) = u
g:
	P = l1 + 4
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if l2 != aC {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aD
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != aE {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 512 < uint32(j) {
		goto a
	}
	Q = j + 3
	aF = *(*int32)(unsafe.Add(a, uint32(f+Q&-4+196)))
	if i != 0 {
		goto i
	}
	b = 17113920
j:
	if aF == b {
		goto a
	}
	g = int32(uint32(Q) >> 2)
	if uint32(j) < 5 {
		n = 0
		goto k
	}
	if 16 < uint32(j) {
		goto l
	}
	U = (g + 1) & 14
m:
	s = l1 + -12
n:
	aG = *(*int32)(unsafe.Add(a, uint32(s+8)))
	k = aG + 3
	l = int32(uint32(k) >> 2)
	if 19 < uint32(k) {
		goto o
	}
	V = 1
	if 7 < uint32(k) {
		goto p
	}
	W = V
q:
	v = W
c:
	if uint32(s) <= uint32(f+712) {
		goto r
	}
	if U == v {
		s = s + -12
		goto n
	}
r:
	if uint32(l) < uint32(g) {
		goto s
	}
	w = g
t:
	if uint32(g) < uint32(w) {
		goto a
	}
	n = w
k:
	aa = g - n
	x = (aa + 1) & 7
	if x == 0 {
		z = n
		goto u
	}
	ab = x
	y = n<<2 + f + 196
v:
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ac = ab + -1
	if ac != 0 {
		ab = ac
		y = y + 4
		goto v
	}
	z = n + x
u:
	if uint32(aa) < 7 {
		goto a
	}
	ad = g - z + 1
	c = f + z<<2
w:
	*(*int32)(unsafe.Add(a, uint32(c+224))) = b
	*(*int32)(unsafe.Add(a, uint32(c+220))) = b
	*(*int32)(unsafe.Add(a, uint32(c+216))) = b
	*(*int32)(unsafe.Add(a, uint32(c+212))) = b
	*(*int32)(unsafe.Add(a, uint32(c+208))) = b
	*(*int32)(unsafe.Add(a, uint32(c+204))) = b
	*(*int32)(unsafe.Add(a, uint32(c+200))) = b
	*(*int32)(unsafe.Add(a, uint32(c+196))) = b
	ae = ad + -8
	if ae != 0 {
		ad = ae
		c = c + 32
		goto w
	}
a:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l2+48))) = af
	A = l0 + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(l2+52))) = B
	if B == af {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = l2
	*(*int32)(unsafe.Add(a, uint32(B+48))) = l2
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aH
b:
	I = base.B2i32(r == 32776)
	J = l2 + 14
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if I == ax&1 {
		L = J
		N = I
		O = ax
		goto d
	}
	ay = J
	K = I
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	az = aK + 176
	aL = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l2+12))))
	aA = aL * aM
	if K != 0 {
		goto z
	}
	aB = 0 - aA
A:
	aN = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+14))))
	L = ay
	N = K
	O = aO
d:
	aP = O&254 | N
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aP)
	return
i:
	b = i
	goto j
l:
	if uint32(j) < 65 {
		goto B
	}
	R = g
C:
	S = R + -1
	T = base.I32_clz(S)
	U = int32(uint32(S)>>(uint(29-T)%32))&3 - T<<2 + 121
	goto m
B:
	R = (g + 3) & 60
	goto C
o:
	if uint32(k) <= 32771 {
		goto D
	}
	v = 73
	goto c
p:
	W = (l + V) & 14
	goto q
D:
	if uint32(k) < 68 {
		goto E
	}
	X = l
F:
	Y = X + -1
	Z = base.I32_clz(Y)
	v = int32(uint32(Y)>>(uint(29-Z)%32))&3 - Z<<2 + 121
	goto c
E:
	X = (l + 3) & 60
	goto F
s:
	w = l + 1
	goto t
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	*(*int32)(unsafe.Add(a, uint32(A))) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 512 < uint32(e) {
		r = e
		goto b
	}
	ag = e + 3
	aI = *(*int32)(unsafe.Add(a, uint32(f+ag&-4+196)))
	if aI != l2 {
		goto G
	}
	ah = 0
	C = l2 + 14
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ai&1 != 0 {
		ay = C
		K = ah
		goto y
	}
	L = C
	N = ah
	O = ai
	goto d
G:
	h = int32(uint32(ag) >> 2)
	if uint32(e) < 5 {
		q = 0
		goto H
	}
	if 16 < uint32(e) {
		goto I
	}
	am = (h + 1) & 14
J:
	t = l0 + -12
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(t+8)))
	o = aJ + 3
	p = int32(uint32(o) >> 2)
	if 19 < uint32(o) {
		goto L
	}
	an = 1
	if 7 < uint32(o) {
		goto M
	}
	ao = an
N:
	D = ao
e:
	if uint32(t) <= uint32(f+712) {
		goto O
	}
	if am == D {
		t = t + -12
		goto K
	}
O:
	if uint32(p) < uint32(h) {
		goto P
	}
	E = h
Q:
	if uint32(h) < uint32(E) {
		r = e
		goto b
	}
	q = E
H:
	as = h - q
	F = (as + 1) & 7
	if F == 0 {
		H = q
		goto R
	}
	G = q<<2 + f + 196
	at = F
S:
	*(*int32)(unsafe.Add(a, uint32(G))) = l2
	au = at + -1
	if au != 0 {
		G = G + 4
		at = au
		goto S
	}
	H = q + F
R:
	if uint32(as) < 7 {
		r = e
		goto b
	}
	d = f + H<<2
	av = h - H + 1
T:
	*(*int32)(unsafe.Add(a, uint32(d+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+220))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+216))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+212))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+204))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+200))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+196))) = l2
	aw = av + -8
	if aw != 0 {
		d = d + 32
		av = aw
		goto T
	}
	r = e
	goto b
I:
	if uint32(e) < 65 {
		goto U
	}
	aj = h
V:
	ak = aj + -1
	al = base.I32_clz(ak)
	am = int32(uint32(ak)>>(uint(29-al)%32))&3 - al<<2 + 121
	goto J
U:
	aj = (h + 3) & 60
	goto V
L:
	if uint32(o) <= 32771 {
		goto W
	}
	D = 73
	goto e
M:
	ao = (p + an) & 14
	goto N
W:
	if uint32(o) < 68 {
		goto X
	}
	ap = p
Y:
	aq = ap + -1
	ar = base.I32_clz(aq)
	D = int32(uint32(aq)>>(uint(29-ar)%32))&3 - ar<<2 + 121
	goto e
X:
	ap = (p + 3) & 60
	goto Y
P:
	E = p + 1
	goto Q
z:
	aB = aA
	goto A
}
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, aW, 16806180)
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
	Fn2144(m, t)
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
	Fn2144(m, u)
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
	Fn2144(m, v)
	a = m.M
	b = n
	goto a
b:
	Fn2144(m, l)
	a = m.M
	b = k
	goto a
v:
	ay = Fn2730(m, d, g)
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
	Fn2144(m, d)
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
	if g != 20198636 {
		goto v
	}
	bi = 0
	av = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < av {
		r = d
		s = bi
		goto c
	}
	aw = 0
	ax = av + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = ax
	if ax != 0 {
		r = d
		s = aw
		goto c
	}
	Fn2144(m, 20198636)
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
	aU = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, aU, 16921225)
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
		aY = *(*int32)(unsafe.Add(a, _consts[24]))
		Fn4116(m, aY, 16949788)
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
	W = 20277432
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
	if a9 == 20155656 {
		goto E
	}
D:
	ba = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, ba, 16892929)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, a2, 16949788)
	a = m.M
	b = -1
	goto a
n:
	bh = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, bh, 16943749)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a4 != Z {
		B = Y
		goto o
	}
	z = *(*int32)(unsafe.Add(a, _consts[27]))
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
	a7 = Fn12675(m, ae, ag, ac*Z)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[28]))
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
	bd = *(*int32)(unsafe.Add(a, _consts[24]))
	be = Fn4103(m, bd, 17027509, o)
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
	Fn2144(m, f)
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
	bf = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, bf, 16892899)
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
func Fn3143(m *base.Module, l0 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, _consts[14]))
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	n = Fn3052(m, 16885718)
	a = m.M
	if n == aR {
		goto b
	}
	Fn4107(m, aT, aS, n)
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
	Fn2144(m, n)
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
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	if x == a3 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30]))) = a5 + -1
	Fn2197(m, x)
	a = m.M
	h = x
D:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	J = h + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = J
	an = h + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | a6&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ai
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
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
	f = Fn2372(m, z+T+51)
	a = m.M
	if f != 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = Fn1132(m, bf)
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
	ah = Fn4220(m, 20190240)
	a = m.M
	if ah != 0 {
		h = ah
		goto D
	}
	Fn1777(m, 20193444)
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
	g = Fn1648(m, N)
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
	Fn2144(m, c)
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
	Fn2144(m, c)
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
	i = Fn1648(m, y)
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
	Fn2144(m, g)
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
	Fn2144(m, c)
	a = m.M
	b = P
	goto a
O:
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if bb&32 != 0 {
		goto P
	}
	if Q == 20193232 {
		goto Q
	}
	bc = Fn2627(m, Q, 20193232)
	a = m.M
	if bc == 0 {
		goto R
	}
Q:
	bd = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, bd, 16792923)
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
	Fn2144(m, g)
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
	Fn2144(m, i)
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
	be = Fn1792(m, c, g, i)
	a = m.M
	R = be
	goto i
R:
	Fn4147(m, 16960634, 2799)
	a = m.M
	R = -1
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20226272
	aF = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = aF + 1
U:
	Fn2197(m, f)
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
func Fn3353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	aB = Fn4103(m, aA, 16801702, t)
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
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	R = aF + -1
	A = aE + R*28
	S = A + 91548
	if 10 < uint32(R) {
		goto o
	}
	T = A + 97240
p:
	aG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	if aG == l1 {
		goto q
	}
	U = T
r:
	k = U + 24
s:
	if l2 == 20198636 {
		goto t
	}
	f = l2
u:
	if l0 == 20228852 {
		goto g
	}
	if l0 == 20228184 {
		goto g
	}
	if l0 != 20228640 {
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
	if W == 20228184 {
		goto w
	}
	C = W
	Y = 0
	D = g
x:
	if C == 20228852 {
		goto y
	}
	Z = 0
z:
	if C == 20228640 {
		goto A
	}
	aa = Z
B:
	l = aa
	q = Y
b:
	if l0 == 20228184 {
		goto C
	}
	ab = 0
D:
	if l0 == 20228852 {
		goto E
	}
	ac = ab
F:
	if l0 == 20228640 {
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
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 1521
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
	if O == 20228184 {
		goto K
	}
	if O == 20228640 {
		s = j
		goto i
	}
	if O == 20228852 {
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
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 1521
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
	if I == 20228184 {
		goto S
	}
	if I == 20228640 {
		r = i
		goto k
	}
	if I == 20228852 {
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
	if ae != 20228184 {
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
	if G == 20228852 {
		goto Y
	}
	ah = 0
Z:
	if G == 20228640 {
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
	if ao != 20228184 {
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
	if L == 20228852 {
		goto ae
	}
	ar = 0
af:
	if L == 20228640 {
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
func Fn3607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a0, h, a1, P, Q, B, R, S, b, a2, C, a3, a4, a5, T, i int32
	var f, d, c, D, U, V, W, a6, j, X, Y, Z, aa, k, ab, l int32
	var n, a7, ac, ad, ae, af, ag, ah, a8, a9, ba, ai, aj, bb, g, bc int32
	var ak, bd, be, al, am, bf, bg, bh, an, ao, E, F, G, ap, bi, o int32
	var p, aq, ar, as, at, bj, au, av, q, aw, r, s, bk, ax, ay, az int32
	var aA, aB, bl, aC, bm, H, I, t, u, bn, aD, aE, aF, aG, aH, v int32
	var bo, aI, aJ, bp, J, aK, K, w, x, bq, aL, aM, aN, aO, aP, br int32
	var aQ, bs, L, N, y, z, bt, aR, aS, aT, aU, aV, aW, bu, A, bv int32
	var e, bw, O, aX, aY, bx, by, aZ, bz, bA int32
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = l0 + 20
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	if a0+25 < P {
		goto e
	}
	Q = Fn779(m, h, P<<1)
	a = m.M
	if -1 < Q {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	if S != 0 {
		goto a
	}
	Fn2144(m, B)
	a = m.M
a:
	if !(0 <= Q) {
		return -1
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == -1 {
		a2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		C = l0 + 24
		a3 = *(*int32)(unsafe.Add(a, uint32(C)))
		a4 = l2 + -1 | 248
		*(*uint8)(unsafe.Add(a, uint32(a2+a3+16))) = uint8(a4)
		a5 = *(*int32)(unsafe.Add(a, uint32(C)))
		*(*int32)(unsafe.Add(a, uint32(C))) = a5 + 1
		return 0
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = b - T
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < 0 {
		goto f
	}
	if -1 < d {
		goto g
	}
f:
	D = l0 + 24
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	V = l0 + 20
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if f == b {
		goto h
	}
	if -1 < f {
		E = U
		F = W
		G = f
		goto b
	}
h:
	a6 = l2 + -1 | 232
	*(*uint8)(unsafe.Add(a, uint32(W+U+16))) = uint8(a6)
	j = 1
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	Y = X + j
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(V)))
	aa = i << (uint(j) % 32)
	if i < 0 {
		goto i
	}
	k = aa
j:
	if 64 <= uint32(k) {
		goto k
	}
	ae = Z + Y + 16
	af = j
	ag = k
l:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = b
	ah = l0 + 24
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + af
	return 0
m:
	A = 16
	bv = i<<3 + 80 | (l2 + 63) | 128
	*(*uint8)(unsafe.Add(a, uint32(ao+an+A))) = uint8(bv)
	e = l0 + 24
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	O = 1
	aX = bw + O
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	aY = l0 + 20
	bx = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*uint8)(unsafe.Add(a, uint32(bx+aX+A))) = uint8(c)
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = by + O
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	bz = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*uint8)(unsafe.Add(a, uint32(bz+aZ+A))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0+A))) = b
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bA + O
	return 0
b:
	ap = 16
	bi = l2 + -1 | 240
	*(*uint8)(unsafe.Add(a, uint32(F+E+ap))) = uint8(bi)
	o = 1
	p = l0 + 24
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = aq + o
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	as = l0 + 20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	au = b - bj
	av = au << (uint(o) % 32)
	if au < 0 {
		goto n
	}
	q = av
o:
	if 64 <= uint32(q) {
		goto p
	}
	az = at + ar + 16
	aA = 1
	aB = q
q:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aB)
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = bl + aA
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	H = bm + aC
	I = G - b
	if 64 <= uint32(I) {
		goto r
	}
	aF = H + 16
	aG = I
	aH = o
s:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	v = l0 + 24
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = bo + aH
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	aJ = l0 + 20
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	J = bp + aI
	aK = 1
	K = c + aK
	if 64 <= uint32(K) {
		goto t
	}
	aN = J + 16
	aO = 1
	aP = K
u:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aP)
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = br + aO
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	L = bs + aQ
	N = d + 1
	if 64 <= uint32(N) {
		goto v
	}
	aT = L + 16
	aU = N
	aV = aK
w:
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = b
	aW = l0 + 24
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + aV
	return 0
g:
	if f == b {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = a9
	F = ba
	G = f
	goto b
k:
	ab = Z + X
	l = 17
	n = k
y:
	a7 = n&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(ab+l))) = uint8(a7)
	ac = l + 1
	ad = int32(uint32(n) >> 6)
	if 4095 < uint32(n) {
		l = ac
		n = ad
		goto y
	}
	ae = ab + ac
	af = l + -15
	ag = ad
	goto l
i:
	k = j - aa
	goto j
x:
	if b != T {
		goto c
	}
	if 79 < uint32(c) {
		goto c
	}
	ai = d - c
	if 15 < ai {
		goto c
	}
	if !(uint32(d) < uint32(c)) {
		aj = l0 + 20
		bb = *(*int32)(unsafe.Add(a, uint32(aj)))
		g = l0 + 24
		bc = *(*int32)(unsafe.Add(a, uint32(g)))
		ak = 16
		bd = c&120 | (l2 + -1) | 128
		*(*uint8)(unsafe.Add(a, uint32(bb+bc+ak))) = uint8(bd)
		be = *(*int32)(unsafe.Add(a, uint32(g)))
		al = 1
		am = be + al
		*(*int32)(unsafe.Add(a, uint32(g))) = am
		bf = *(*int32)(unsafe.Add(a, uint32(aj)))
		bg = c<<4&112 | ai
		*(*uint8)(unsafe.Add(a, uint32(bf+am+ak))) = uint8(bg)
		bh = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = bh + al
		return 0
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 2 < uint32(i) {
		goto d
	}
	if 127 < uint32(c) {
		goto d
	}
	if uint32(d) <= 127 {
		goto m
	}
d:
	E = an
	F = ao
	G = b
	goto b
p:
	aw = at + aq
	r = 17
	s = q
z:
	bk = s&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(aw+r))) = uint8(bk)
	ax = r + 1
	ay = int32(uint32(s) >> 6)
	if 4095 < uint32(s) {
		r = ax
		s = ay
		goto z
	}
	az = aw + ax
	aA = r + -15
	aB = ay
	goto q
n:
	q = o - av
	goto o
r:
	t = 16
	u = I
A:
	bn = u&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(H+t))) = uint8(bn)
	aD = t + 1
	aE = int32(uint32(u) >> 6)
	if 4095 < uint32(u) {
		t = aD
		u = aE
		goto A
	}
	aF = H + aD
	aG = aE
	aH = t + -14
	goto s
t:
	w = 16
	x = K
B:
	bq = x&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(J+w))) = uint8(bq)
	aL = w + 1
	aM = int32(uint32(x) >> 6)
	if 4095 < uint32(x) {
		w = aL
		x = aM
		goto B
	}
	aN = J + aL
	aO = w + -14
	aP = aM
	goto u
v:
	y = 16
	z = N
C:
	bt = z&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(L+y))) = uint8(bt)
	aR = y + 1
	aS = int32(uint32(z) >> 6)
	if 4095 < uint32(z) {
		y = aR
		z = aS
		goto C
	}
	aT = L + aR
	aU = aS
	aV = y + -14
	goto w
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = Fn4244(m, l1, l2, A, l3, 20232120, 3, 6, A, A, c+16)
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
	cY = Fn3111(m, cX, c+12)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if L != 20198636 {
		goto K
	}
	bp = 16920033
L:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 17048612
	*(*int32)(unsafe.Add(a, uint32(r))) = 16925345
	c5 = Fn4103(m, c2, 16847981, r)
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
	Fn2144(m, ay)
	a = m.M
i:
	m.G0 = c + 64
	return b
J:
	e = Fn3114(m, L, c+8)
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
	Fn4116(m, dd, 16867040)
	a = m.M
	b = dc
	goto a
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	bp = c4
	goto L
O:
	Q = 20198636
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
	Fn4116(m, dy, 16839681)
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
	df = Fn1653(m, bE, R+12)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if dg == 0 {
		S = df
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, dh, 16791302)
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
	aE = Fn2163(m, bJ)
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
	aH = 20198636
Y:
	dq = *(*int32)(unsafe.Add(a, uint32(i+28)))
	dr = m.G0
	W = dr - 16
	m.G0 = W
	ds = Fn1653(m, dq, W+12)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if dt == 0 {
		aI = ds
		goto Z
	}
	du = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, du, 16791302)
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
	dl = Fn1653(m, bN, T+12)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if dm == 0 {
		U = dl
		goto ab
	}
	dn = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, dn, 16791302)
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
		Fn4116(m, dA, 16911769)
		a = m.M
		b = dz
		goto a
	}
	if p != 20198636 {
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
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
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
	aQ = 16959900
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
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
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
	aU = 16894247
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
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	b4 = a4 + 41388
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[35]))))
	if dP == 4 {
		goto y
	}
	dQ = Fn4604(m, b4, 1588, b4)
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
	q = Fn2362(m, 12)
	a = m.M
	if q == 0 {
		goto am
	}
	l = Fn2362(m, 8208)
	a = m.M
	if l != 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
z:
	Fn2365(m, q)
	a = m.M
am:
	dT = Fn4137(m)
	a = m.M
	f = dT
ao:
	if f == 0 {
		b = k
		goto a
	}
	d = Fn3542(m, j, f, E)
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
	Fn4116(m, d9, 16930815)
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
	Fn2365(m, a7)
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
	Fn2144(m, a8)
	a = m.M
A:
	Fn2365(m, f)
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
	dE = *(*int32)(unsafe.Add(a, _consts[14]))
	dF = Fn4103(m, dE, 16975787, c)
	a = m.M
	b = dD
	goto a
aj:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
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
	aY = 16925990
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
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	a2 = 16917102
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
	b3 = 17048460
aD:
	Fn4116(m, dO, b3)
	a = m.M
	b = dN
	goto a
aB:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dM, 16971240)
	a = m.M
	b = dL
	goto a
aC:
	b3 = 17048187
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
	cI = Fn3114(m, j, g+60)
	a = m.M
	if cI == 0 {
		n = bh
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ar = eE
	G = cI
o:
	eL = Fn12685(m, G)
	a = m.M
	if eL == ar {
		n = G
		goto b
	}
	cM = 0
	eM = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, eM, 16841304)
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
	Fn2144(m, as)
	a = m.M
	n = at
b:
	m.G0 = g + 64
	if n == 0 {
		b = k
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[38])))
	H = c + 48
	if uint32(bl+-256) < 3 {
		goto B
	}
	if bl == 345 {
		goto B
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, eQ, 16791655)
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
	Fn2144(m, ax)
	a = m.M
	b = J
	goto a
y:
	dR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[39])))
	dS = Fn585(m, j, dR)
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
	ca = Fn1558(m, b8)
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
	Fn2365(m, a5)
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
	Fn4116(m, ex, 16930815)
	a = m.M
	t = ew
d:
	if t == 0 {
		be = k
		goto C
	}
	z = Fn3957(m, d, x, c+48, h, f, y)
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
	Fn2365(m, bf)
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
	Fn2144(m, bg)
	a = m.M
D:
	Fn2365(m, f)
	a = m.M
	b = be
	goto a
av:
	ea = m.G0
	ap = ea - 32
	m.G0 = ap
	eb = Fn4191(m, d, x, ap+12)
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
	Fn2365(m, a9)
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
	Fn2144(m, ba)
	a = m.M
E:
	Fn2365(m, f)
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
	d2 = Fn3611(m, ce, 1)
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
	d0 = Fn3611(m, dZ, 1)
	a = m.M
	s = d0
	goto c
as:
	dX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dY = Fn3610(m, dX)
	a = m.M
	s = dY
	goto c
ar:
	dV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dW = Fn3610(m, dV)
	a = m.M
	s = dW
	goto c
p:
	d6 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	d7 = Fn3611(m, d6, 1)
	a = m.M
	s = d7
	goto c
aV:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, d5, 16788172)
	a = m.M
	s = d4
	goto c
aW:
	s = 0
	goto c
aR:
	eh = Fn3535(m, d)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if cs == 0 {
		goto aX
	}
	bb = cs
aY:
	ct = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	Fn2365(m, bb)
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
	Fn2144(m, bc)
	a = m.M
F:
	Fn2365(m, f)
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
	ee = Fn4823(m)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ee+140)))
	ck = ef
aZ:
	cl = 0
	eg = Fn3627(m, d, f, x, ck, ec|ed, base.B2i32(o&33792 == 1024), cl, y)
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
	eq = Fn3611(m, cx, 1)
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
	eo = Fn3611(m, en, 1)
	a = m.M
	t = eo
	goto d
aI:
	el = *(*int32)(unsafe.Add(a, uint32(d+4)))
	em = Fn3610(m, el)
	a = m.M
	t = em
	goto d
aH:
	ej = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ek = Fn3610(m, ej)
	a = m.M
	t = ek
	goto d
q:
	eu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ev = Fn3611(m, eu, 1)
	a = m.M
	t = ev
	goto d
a3:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, et, 16788172)
	a = m.M
	t = es
	goto d
a4:
	t = 0
	goto d
aL:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	cz = 0
	ez = Fn3958(m, z, d)
	a = m.M
	if ez < cz {
		cA = cz
		goto a5
	}
	eA = Fn3954(m, z, base.B2i32(ey != 3))
	a = m.M
	cA = eA
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if eB == 0 {
		goto a6
	}
	Fn3921(m, z)
	a = m.M
a6:
	Fn3959(m, z)
	a = m.M
	cB = cA
	goto aM
a7:
	*(*int32)(unsafe.Add(a, uint32(g))) = 16925345
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16971339
	eN = *(*int32)(unsafe.Add(a, _consts[14]))
	eO = Fn4103(m, eN, 16799440, g)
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
	if bi == 20152128 {
		goto a8
	}
	eF = Fn2627(m, bi, 20152128)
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
	eH = Fn516(m, j, g+16, bj)
	a = m.M
	if eH != 0 {
		goto a7
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eK = Fn740(m, eI, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	Fn515(m, g+16)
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
	I = Fn4696(m)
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
	eR = Fn3960(m, av, x, H, h, I, base.B2i32(cP&33792 == 1024), y)
	a = m.M
	if eR <= -1 {
		aw = au
		goto r
	}
	eS = Fn3535(m, av)
	a = m.M
	aw = eS
r:
	Fn4697(m, I)
	a = m.M
	cQ = aw
ba:
	J = cQ
	goto aF
G:
	eT = Fn3956(m, av, x, H, h, I, y)
	a = m.M
	aw = eT
	goto r
}
func Fn3761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn4147(m, 16960581, 265)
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
	ab = Fn2153(m, bt)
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
	ae = *(*int32)(unsafe.Add(a, _consts[40]))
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
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	if w == O {
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42]))) = bl + -1
	Fn2197(m, w)
	a = m.M
	f = w
A:
	if l2 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
C:
	U = *(*int32)(unsafe.Add(a, _consts[6]))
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
	P = Fn4220(m, 20187664)
	a = m.M
	if P == 0 {
		T = O
		goto o
	}
	f = P
	goto A
B:
	Q = Fn2363(m, l2, 4)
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
	Fn2144(m, f)
	a = m.M
p:
	bm = Fn4137(m)
	a = m.M
	T = bm
	goto o
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	x = H
	I = bq + H
	goto w
m:
	cu = *(*int32)(unsafe.Add(a, _consts[43]))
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
	Fn2994(m, ao)
	a = m.M
	bB = Fn3065(m, ao, 16970284, an)
	a = m.M
	if -1 < bB {
		goto F
	}
	Fn2998(m, o+12)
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
	Fn4147(m, 16960581, 1095)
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
	au = *(*int32)(unsafe.Add(a, _consts[40]))
	if au == 0 {
		j = b
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[43]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[40]))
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
	a4 = 16894652
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	if k == 1 {
		goto L
	}
	a5 = 16859381
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5
	a6 = 0
	co = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn2144(m, F)
	a = m.M
h:
	u = Fn3064(m, 16970297, d)
	a = m.M
	if u == 0 {
		goto i
	}
	Fn4107(m, l0, co, u)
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
	Fn2144(m, u)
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
	be = *(*int32)(unsafe.Add(a, _consts[40]))
	if be == 0 {
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, _consts[43]))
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
	Fn2994(m, ak)
	a = m.M
	bw = Fn3065(m, ak, 16970274, aj)
	a = m.M
	if -1 < bw {
		goto O
	}
	Fn2998(m, n+12)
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
	bx = Fn3011(m, n+12)
	a = m.M
	al = bx
	goto P
F:
	bC = Fn3011(m, o+12)
	a = m.M
	b = bC
	goto G
I:
	av = 17053331
	aw = Fn12685(m, av)
	a = m.M
	if -1 < aw {
		goto Q
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bK, 16900328)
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
	aA = *(*int32)(unsafe.Add(a, _consts[40]))
	if aA == 0 {
		j = b
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, _consts[43]))
	bN = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bM)
	a = m.M
	j = b
	goto b
H:
	if c != 0 {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	q = Fn1569(m, c, 0, bF)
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
	bG = Fn1574(m, c, J, k, 0)
	a = m.M
	r = bG
	goto e
U:
	ap = Fn1574(m, c, J, k, q)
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
	Fn2144(m, q)
	a = m.M
	r = ap
	goto e
S:
	i = Fn574(m, c, 16927446)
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
	aG = *(*int32)(unsafe.Add(a, _consts[40]))
	if aG == 0 {
		goto X
	}
	bT = *(*int32)(unsafe.Add(a, _consts[43]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[40]))
	if aJ == 0 {
		j = b
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, _consts[43]))
	bY = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bX)
	a = m.M
	j = b
	goto b
Q:
	ax = 0
	bL = Fn3050(m, av, aw, 1, ax, ax)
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
	bS = Fn3163(m, h, aB, bR)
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
	Fn2144(m, i)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[14]))
	b4 = Fn4103(m, b3, 16974082, p)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a0 == 0 {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, _consts[43]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a3 == 0 {
		goto ad
	}
	ck = *(*int32)(unsafe.Add(a, _consts[43]))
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
		b8 = *(*int32)(unsafe.Add(a, _consts[14]))
		b9 = Fn4103(m, b8, 16859611, p+16)
		a = m.M
		g = b7
		goto c
	}
	aL = 20275416
	if e == aL {
		ca = Fn3076(m, b)
		a = m.M
		g = ca
		goto c
	}
	if b == aL {
		cb = Fn3076(m, e)
		a = m.M
		g = cb
		goto c
	}
	aM = 8
	C = *(*int32)(unsafe.Add(a, uint32(e+aM)))
	K = *(*int32)(unsafe.Add(a, uint32(b+aM)))
	if !(C <= K^2147483647) {
		cc = 0
		cd = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, cd, 16803190)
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
	E = Fn3042(m, K+C, aX)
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
	ce = Fn3043(m, E, s, e, s, C, s)
	a = m.M
	cf = Fn3043(m, E, C, b, s, K, s)
	a = m.M
	g = E
	goto c
J:
	a4 = 16783511
	goto K
L:
	a5 = 17063712
	goto M
}
func Fn4179(m *base.Module, l0 int32) int32 {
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
	b2 = *(*int32)(unsafe.Add(a, uint32(ap<<3)+uint32(_consts[44])))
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
	Fn2365(m, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 0
u:
	b = Fn2362(m, 16)
	a = m.M
	if b != 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	b7 = Fn1132(m, b6)
	a = m.M
	am = R
l:
	m.G0 = c + 16
	return am
A:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	j = Fn2363(m, 1, 56)
	a = m.M
	if j != 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	b9 = Fn1132(m, b8)
	a = m.M
m:
	Fn2365(m, b)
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
	cb = *(*int32)(unsafe.Add(a, uint32(aE<<3)+uint32(_consts[44])))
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
	Fn2365(m, bX)
	a = m.M
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	Fn2365(m, Q)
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
	cD = *(*int32)(unsafe.Add(a, uint32(ae<<3)+uint32(_consts[44])))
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
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[44]))))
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
	cS = *(*int32)(unsafe.Add(a, uint32(ag<<3)+uint32(_consts[44])))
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
	bH = Fn2363(m, bG, c1)
	a = m.M
	if bH != 0 {
		N = bH
		O = bG
		goto e
	}
	c2 = Fn4137(m)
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
	cm = *(*int32)(unsafe.Add(a, uint32(Y<<3)+uint32(_consts[44])))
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
	a3 = Fn2363(m, a2, cv)
	a = m.M
	if a3 != 0 {
		C = a3
		D = a2
		goto f
	}
	cw = Fn4137(m)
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
	l = Fn2363(m, 1, 56)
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
	cs = Fn4137(m)
	a = m.M
	aX = -1
	goto r
af:
	cz = Fn4137(m)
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
	cy = Fn4137(m)
	a = m.M
	E = -1
	goto k
ac:
	a1 = 0
	goto ad
ah:
	a6 = A * a4
	B = Fn2364(m, y, a6)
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
	n = Fn2363(m, 1, 56)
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
	cJ = Fn4137(m)
	a = m.M
	bo = -1
	goto s
t:
	H = bB
	goto h
c:
	o = Fn2363(m, 1, 56)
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
	cY = Fn4137(m)
	a = m.M
	bB = -1
	goto t
ak:
	c5 = Fn4137(m)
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
	c4 = Fn4137(m)
	a = m.M
	P = -1
	goto i
T:
	bF = 0
	goto U
am:
	bK = K * bI
	L = Fn2364(m, I, bK)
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
	c9 = Fn1132(m, c8)
	a = m.M
	goto a
	goto a
}
func Fn4397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dr = *(*int32)(unsafe.Add(a, _consts[45]))
	u = Fn3052(m, 16837555)
	a = m.M
	if u == dq {
		goto d
	}
	Fn4107(m, l0, dr, u)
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
	Fn2144(m, u)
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
	Fn2144(m, dk)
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
	O = Fn3052(m, 16922254)
	a = m.M
	if O == dl {
		goto i
	}
	Fn4107(m, l0, eI, O)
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
	Fn2144(m, O)
	a = m.M
i:
	d = dl
	goto b
V:
	P = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if P == 20193232 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if ds&536870912 != 0 {
		goto j
	}
	a1 = 20193232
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
	dv = *(*int32)(unsafe.Add(a, _consts[14]))
	v = Fn3052(m, 16798256)
	a = m.M
	if v == du {
		goto a
	}
	Fn4107(m, l0, dv, v)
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
	Fn2144(m, v)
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
	Fn2144(m, al)
	a = m.M
	goto d
j:
	as = 20280376
	at = b + 12
	dw = m.G0
	e = dw - 16
	m.G0 = e
	au = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if au == 20193232 {
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(au+84)))
	if dx&536870912 != 0 {
		goto k
	}
	dy = Fn2627(m, au, 20193232)
	a = m.M
	if dy != 0 {
		goto k
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	av = -1
F:
	m.G0 = e + 16
	if av < 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dF != 20198636 {
		goto ab
	}
	bm = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = bn
	if bn != 0 {
		goto G
	}
	Fn2144(m, 20198636)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
ab:
	aw = 20281556
	ax = b + 8
	dG = m.G0
	f = dG - 16
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ay == 20193232 {
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if dH&536870912 != 0 {
		goto l
	}
	dI = Fn2627(m, ay, 20193232)
	a = m.M
	if dI != 0 {
		goto l
	}
	Fn4147(m, 16960634, 2568)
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
	dS = *(*int32)(unsafe.Add(a, _consts[14]))
	y = Fn3052(m, 16902856)
	a = m.M
	if y == dR {
		goto m
	}
	Fn4107(m, l0, dS, y)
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
	Fn2144(m, y)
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
	dz = *(*int32)(unsafe.Add(a, _consts[46]))
	if dz != 20225472 {
		goto ah
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a9 != -1 {
		bi = a9
		goto I
	}
ah:
	ba = Fn2165(m, as)
	a = m.M
	if ba != -1 {
		bi = ba
		goto I
	}
	j = Fn4125(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	if dA == bb {
		goto ai
	}
	Fn4105(m, j)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	av = -1
	goto F
I:
	dE = Fn1781(m, l2, as, bi, e+12)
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
	if bc != 20193232 {
		goto ak
	}
	be = 17036955
	bf = bb
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	dD = Fn4103(m, bf, be, e)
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
	Fn2144(m, j)
	a = m.M
	goto o
ak:
	dB = Fn2627(m, bc, 20193232)
	a = m.M
	if dB != 0 {
		goto am
	}
	bd = 17036996
an:
	dC = *(*int32)(unsafe.Add(a, _consts[14]))
	be = bd
	bf = dC
	goto al
am:
	bd = 17036955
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
	dJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if dJ != 20225472 {
		goto ao
	}
	bo = *(*int32)(unsafe.Add(a, _consts[49]))
	if bo != -1 {
		bx = bo
		goto J
	}
ao:
	bp = Fn2165(m, aw)
	a = m.M
	if bp != -1 {
		bx = bp
		goto J
	}
	k = Fn4125(m)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bq = *(*int32)(unsafe.Add(a, _consts[14]))
	if dK == bq {
		goto ap
	}
	Fn4105(m, k)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	az = -1
	goto H
J:
	dO = Fn1781(m, l2, aw, bx, f+12)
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
	if br != 20193232 {
		goto ar
	}
	bt = 17036955
	bu = bq
as:
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	dN = Fn4103(m, bu, bt, f)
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
	Fn2144(m, k)
	a = m.M
	goto q
ar:
	dL = Fn2627(m, br, 20193232)
	a = m.M
	if dL != 0 {
		goto at
	}
	bs = 17036996
au:
	dM = *(*int32)(unsafe.Add(a, _consts[14]))
	bt = bs
	bu = dM
	goto as
at:
	bs = 17036955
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
	eG = *(*int32)(unsafe.Add(a, _consts[50]))
	N = Fn3052(m, 16930336)
	a = m.M
	if N == eF {
		goto s
	}
	Fn4107(m, l0, eG, N)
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
	Fn2144(m, N)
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
	Fn2144(m, ag)
	a = m.M
t:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if K < ah {
		goto aB
	}
	eu = Fn3182(m, r)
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
	Fn2144(m, aW)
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
	if aC == 20198636 {
		goto N
	}
	aD = Fn2167(m, aC, 20296392)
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
	dY = *(*int32)(unsafe.Add(a, _consts[14]))
	B = Fn3052(m, 16902620)
	a = m.M
	if B == dX {
		goto u
	}
	Fn4107(m, l0, dY, B)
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
	Fn2144(m, B)
	a = m.M
u:
	goto a
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA == 0 {
		goto c
	}
	if aA == 20198636 {
		goto c
	}
	z = Fn2167(m, aA, 20296392)
	a = m.M
	if z == 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bE = Fn2162(m, dT, z, 2)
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
	Fn2144(m, z)
	a = m.M
O:
	if bE < 0 {
		goto a
	}
	if bE != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, _consts[51]))
	A = Fn3052(m, 16791593)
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
	dU = *(*int32)(unsafe.Add(a, _consts[52]))
	if bH != 0 {
		goto aF
	}
	bI = dU
aG:
	bJ = 0
	U = Fn3416(m, A, bI, 1, bJ, bJ)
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
	Fn2144(m, A)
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
	Fn2144(m, U)
	a = m.M
	V = aB
	goto v
aF:
	bI = bH
	goto aG
N:
	bR = *(*int32)(unsafe.Add(a, _consts[53]))
	C = Fn3052(m, 16966158)
	a = m.M
	if C != 0 {
		goto aI
	}
	bY = -1
aJ:
	if bY < 0 {
		goto a
	}
	aF = 20280032
	aG = b + 12
	d0 = m.G0
	g = d0 - 16
	m.G0 = g
	aH = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aH == 20193232 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aH+84)))
	if d1&536870912 != 0 {
		goto w
	}
	d2 = Fn2627(m, aH, 20193232)
	a = m.M
	if d2 != 0 {
		goto w
	}
	Fn4147(m, 16960634, 2568)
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
	ea = *(*int32)(unsafe.Add(a, _consts[45]))
	E = Fn3052(m, 16837555)
	a = m.M
	if E == d9 {
		goto x
	}
	Fn4107(m, l0, ea, E)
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
	Fn2144(m, E)
	a = m.M
x:
	goto a
aI:
	aE = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[52]))
	if bR != 0 {
		goto aL
	}
	bS = dZ
aM:
	bT = 0
	W = Fn3416(m, C, bS, 1, bT, bT)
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
	Fn2144(m, C)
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
	Fn2144(m, W)
	a = m.M
	X = aE
	goto y
aL:
	bS = bR
	goto aM
w:
	d3 = *(*int32)(unsafe.Add(a, _consts[54]))
	if d3 != 20225472 {
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[55]))
	if bZ != -1 {
		b8 = bZ
		goto S
	}
aO:
	b0 = Fn2165(m, aF)
	a = m.M
	if b0 != -1 {
		b8 = b0
		goto S
	}
	l = Fn4125(m)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	b1 = *(*int32)(unsafe.Add(a, _consts[14]))
	if d4 == b1 {
		goto aP
	}
	Fn4105(m, l)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aI = -1
	goto Q
S:
	d8 = Fn1781(m, l2, aF, b8, g+12)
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
	if b2 != 20193232 {
		goto aR
	}
	b4 = 17036955
	b5 = b1
aS:
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	d7 = Fn4103(m, b5, b4, g)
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
	Fn2144(m, l)
	a = m.M
	goto z
aR:
	d5 = Fn2627(m, b2, 20193232)
	a = m.M
	if d5 != 0 {
		goto aT
	}
	b3 = 17036996
aU:
	d6 = *(*int32)(unsafe.Add(a, _consts[14]))
	b4 = b3
	b5 = d6
	goto aS
aT:
	b3 = 17036955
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
	ee = *(*int32)(unsafe.Add(a, _consts[14]))
	F = Fn3052(m, 16902881)
	a = m.M
	if F == ed {
		goto B
	}
	Fn4107(m, l0, ee, F)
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
	Fn2144(m, F)
	a = m.M
B:
	goto a
aV:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aJ == 20193232 {
		goto C
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aJ+84)))
	if ef&536870912 != 0 {
		goto C
	}
	eg = Fn2627(m, aJ, 20193232)
	a = m.M
	if eg != 0 {
		goto C
	}
	Fn4147(m, 16960634, 5251)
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
	ej = Fn3182(m, o)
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
	Fn2144(m, aP)
	a = m.M
	goto c
C:
	eh = Fn1831(m, l2, 20280444)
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
	cp = Fn3112(m, cn+cl*aL, cl, ck, 46, -1)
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
		Fn4116(m, el, 16929449)
		a = m.M
		i = ek
		goto f
	}
	cr = 20275416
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
	cw = cv*24 + 20302276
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
	ep = Fn3056(m, cB, cC+cB*G, H)
	a = m.M
	ad = ep
	goto g
bc:
	em = *(*int32)(unsafe.Add(a, uint32(o+28)))
	cs = em
	goto bd
be:
	p = Fn3042(m, H, 127)
	a = m.M
	if p != 0 {
		goto bi
	}
	i = 0
	goto f
bf:
	cw = cv<<5 + 20301252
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
	et = *(*int32)(unsafe.Add(a, _consts[50]))
	J = Fn3052(m, 16930391)
	a = m.M
	if J == es {
		goto D
	}
	Fn4107(m, l0, et, J)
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
	Fn2144(m, J)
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
	cO = Fn3112(m, cM+cK*aR, cK, cJ, 46, -1)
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
		Fn4116(m, ew, 16929449)
		a = m.M
		c = ev
		goto e
	}
	cV = 20275416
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
	c0 = cZ*24 + 20302276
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
	eA = Fn3056(m, c5, c6+c5*q, L)
	a = m.M
	aj = eA
	goto h
by:
	ex = *(*int32)(unsafe.Add(a, uint32(r+28)))
	cW = ex
	goto bz
bA:
	s = Fn3042(m, L, 127)
	a = m.M
	if s != 0 {
		goto bE
	}
	c = 0
	goto e
bB:
	c0 = cZ<<5 + 20301252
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
	Fn2994(m, c9)
	a = m.M
	eD = Fn3065(m, c9, 16970236, b)
	a = m.M
	if -1 < eD {
		goto bJ
	}
	Fn2998(m, t+12)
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
	eE = Fn3011(m, t+12)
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
func Fn4725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var by, g, y, e, f, J, p, am, bz, bA, an, K, ao, bB, ap, L int32
	var bC, aq, N, z, bD, ar, O, as, bE, at, P, bF, au, Q, av, aw int32
	var ax, ay, az, aA, bG, aB, bH, bI, bJ, bK, bL, bM, aC, bN, bO, bP int32
	var bQ, d, R, aD, c, S, aE, bR, aF, T, bS, U, A, bT, aG, aH int32
	var q, j, bU, aI, bV, aJ, r, bW, aK, aL, B, aM, aN, aO, aP, bX int32
	var aQ, bY, C, bZ, aR, b, b0, D, b1, b2, b3, b4, b5, b6, aS, b7 int32
	var aT, aU, b8, aV, aW, b9, ca, aX, cb, cc, cd, ce, s, aY, cf, V int32
	var W, aZ, cg, X, E, ch, a0, Y, ci, cj, a1, Z, a2, ck, aa, cl int32
	var ab, F, cm, a3, a4, t, k, cn, a5, co, cp, cq, a6, cr, a7, a8 int32
	var cs, a9, ba, ct, cu, bb, cv, bc, cw, cx, u, ac, bd, cy, cz, cA int32
	var cB, cC, cD, ad, be, cE, cF, bf, cG, bg, cH, ae, cI, bh, af, bi int32
	var ag, bj, cJ, cK, ah, ai, bk, cL, cM, cN, cO, bl, aj, cP, ak, cQ int32
	var bm, cR, cS, cT, al, bn, cU, h, G, cV, bo, bp, v, l, cW, bq int32
	var cX, i, H, cY, br, bs, w, n, cZ, bt, I, c0, bu, bv, x, o int32
	var c1, bw, c2, c3, bx, c4, c5 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bR, bT, bU, b6, ch, ck, cm, cn, cq, cJ, cL, cV, cW, cY, cZ, c0
	_, _ = c1, c5
	by = m.G0
	g = by - 16
	m.G0 = g
	y = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	f = e + 20
	J = e + 3720
f:
	p = Fn4353(m, 20300676)
	a = m.M
	if p != 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if am == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if bz == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(bA+3696)))
	if an == 0 {
		goto z
	}
	K = an
A:
	ao = K + 28
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bB != 3 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 6
B:
	ap = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ap != 0 {
		K = ap
		goto A
	}
z:
	L = 0
	bC = m.G0
	aq = 16
	N = bC - aq
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = L
	Fn4120(m, 16876740, L, L)
	a = m.M
	m.G0 = N + aq
a:
	az = l0 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	bG = Fn4829(m)
	a = m.M
	if bG != 0 {
		goto C
	}
	aC = aA + 24
g:
	bN = Fn4277(m, l0)
	a = m.M
	if -1 < bN {
		goto D
	}
	bO = Fn4110(m, l0)
	a = m.M
	Fn4147(m, 16961234, 1017)
	a = m.M
	Fn4131(m, bO)
	a = m.M
	Fn4846(m, l0)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 0 < bP {
		goto g
	}
E:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn6771(m, bQ+5608)
	a = m.M
	if l1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, _consts[56]))
	aD = *(*int32)(unsafe.Add(a, uint32(R+3720)))
	c = aD + 920
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S != 0 {
		goto F
	}
	aE = 1
G:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aE)
	if S == 0 {
		goto H
	}
	bR = Fn4595(m, c, -1, 0)
	a = m.M
H:
	aF = aD + 924
	T = *(*int32)(unsafe.Add(a, uint32(aF)))
	if T != R {
		U = T
		goto I
	}
	bS = *(*int32)(unsafe.Add(a, uint32(T+3644)))
	U = bS
I:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bT = base.B2i32(A == 1)
	if A == 1 {
		goto J
	}
	aG = A
K:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aG)
	if A == 1 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH&1 == 0 {
		goto i
	}
	q = aH
L:
	if q&2 == 0 {
		goto M
	}
	Fn4674(m, c, 1904, c)
	a = m.M
h:
	if U == 0 {
		goto c
	}
	bV = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[52]))
	r = Fn3052(m, 17039764)
	a = m.M
	if r != 0 {
		goto N
	}
O:
	bX = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if bX == 0 {
		goto P
	}
	Fn4009(m, d)
	a = m.M
P:
	aQ = d + 16
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bY & -17
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = C
	*(*int32)(unsafe.Add(a, _consts[6])) = C
	*(*int32)(unsafe.Add(a, _consts[2])) = C
	bZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4269(m, bZ, d, C)
	a = m.M
	aR = U
Q:
	b = Fn4780(m, aR, 2)
	a = m.M
	if b == 0 {
		goto j
	}
	b0 = Fn5115(m)
	a = m.M
	D = b + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b1 | 2
	*(*int32)(unsafe.Add(a, uint32(b+108))) = b0
	b2 = *(*int32)(unsafe.Add(a, _consts[57]))
	if b2 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = b
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b3 | 8
j:
	if b == 0 {
		goto R
	}
	if b == 0 {
		goto S
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b4 != 0 {
		goto T
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if b5 != 0 {
		goto U
	}
	Fn3722(m, b)
	a = m.M
U:
	Fn4268(m, b)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	aS = 8
	b7 = *(*int32)(unsafe.Add(a, uint32(b+aS)))
	*(*int32)(unsafe.Add(a, _consts[6])) = b7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	aT = b + 16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU&aS != 0 {
		aX = aU
		goto V
	}
	b8 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[57]))
	if aV == b8 {
		goto W
	}
	aW = aV + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = b9 & -9
W:
	*(*int32)(unsafe.Add(a, _consts[57])) = b
	ca = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aX = ca | 8
V:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aX | 16
	cb = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if cb == 0 {
		goto X
	}
	Fn4010(m, b)
	a = m.M
X:
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != cc {
		goto Y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+56)))
	ce = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if cd != ce {
		goto Z
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(s+3676))) = 1
	aY = 0
	Fn4725(m, b, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+3724))) = b
	cf = *(*int32)(unsafe.Add(a, uint32(b+108)))
	*(*int32)(unsafe.Add(a, uint32(s+3728))) = cf
	V = Fn4793(m, b)
	a = m.M
	if V == aY {
		goto aa
	}
	W = V
ab:
	Fn4800(m, W)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aZ != 0 {
		W = aZ
		goto ab
	}
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(s+3720)))
	Fn4802(m, cg)
	a = m.M
	X = s + 20
	E = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ch = base.B2i32(E == 1)
	if E == 1 {
		goto ac
	}
	a0 = E
ad:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(a0)
	if E == 1 {
		goto ae
	}
	Fn4611(m, X)
	a = m.M
ae:
	Fn4794(m, V, 0)
	a = m.M
	Y = b + 8
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn4416(m, ci)
	a = m.M
	Fn4727(m, b)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn4413(m, cj)
	a = m.M
	Fn4728(m, b)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn4815(m, a1)
	a = m.M
	Fn4762(m, a1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z != 0 {
		goto af
	}
	a2 = 1
ag:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a2)
	if Z == 0 {
		goto ah
	}
	ck = Fn4595(m, c, -1, 0)
	a = m.M
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aa != R {
		ab = aa
		goto ai
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aa+3644)))
	ab = cl
ai:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cm = base.B2i32(F == 1)
	if F == 1 {
		goto aj
	}
	a3 = F
ak:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a3)
	if F == 1 {
		goto k
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a4&1 == 0 {
		goto l
	}
	t = a4
al:
	if t&2 == 0 {
		goto am
	}
	Fn4674(m, c, 1904, c)
	a = m.M
k:
	if ab != 0 {
		aR = ab
		goto Q
	}
	if d == 0 {
		goto an
	}
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	if co != 0 {
		goto ao
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if cp != 0 {
		goto ap
	}
	Fn3722(m, d)
	a = m.M
ap:
	Fn4268(m, d)
	a = m.M
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = d
	a6 = 8
	cr = *(*int32)(unsafe.Add(a, uint32(d+a6)))
	*(*int32)(unsafe.Add(a, _consts[6])) = cr
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 1
	a7 = d + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8&a6 != 0 {
		bb = a8
		goto aq
	}
	cs = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[57]))
	if a9 == cs {
		goto ar
	}
	ba = a9 + 16
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct & -9
ar:
	*(*int32)(unsafe.Add(a, _consts[57])) = d
	cu = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bb = cu | 8
aq:
	*(*int32)(unsafe.Add(a, uint32(a7))) = bb | 16
	cv = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if cv == 0 {
		goto c
	}
	Fn4010(m, d)
	a = m.M
c:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc
	if bc == 0 {
		goto m
	}
as:
	cw = Fn4673(m, e+114852, g+8, 4, -1, 0, 1)
	a = m.M
	switch cw + 3 {
	case 0:
		goto at
	default:
	case 3:
		goto m
	}
n:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bi
	if bi != 0 {
		goto as
	}
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ag != 0 {
		goto au
	}
	bj = 1
av:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bj)
	if ag != 0 {
		cJ = Fn4595(m, f, -1, 1)
		a = m.M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(J)))
	ah = cK + 920
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai != 0 {
		goto aw
	}
	bk = 1
ax:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bk)
	if ai == 0 {
		goto ay
	}
	cL = Fn4595(m, ah, -1, 0)
	a = m.M
ay:
	if l1 != 0 {
		goto az
	}
	bl = 0
aA:
	aj = *(*int32)(unsafe.Add(a, uint32(e+3696)))
	if aj == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if cP == 0 {
		goto o
	}
	ak = aj
aB:
	cQ = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if cQ == 3 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if bm != 0 {
		ak = bm
		goto aB
	}
o:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	if cS != 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if (base.B2i32(cT != 0)|bl)&1 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	if al != 0 {
		goto aC
	}
	bn = -1
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = bn
	if al != 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e+3720)))
	h = cU + 920
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cV = base.B2i32(G == 1)
	if G == 1 {
		goto aE
	}
	bo = G
aF:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bo)
	if G == 1 {
		goto p
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bp&1 == 0 {
		goto q
	}
	v = bp
aG:
	if v&2 == 0 {
		goto aH
	}
	Fn4674(m, h, 1904, h)
	a = m.M
p:
	m.G0 = g + 16
	return
aI:
	bx = 1
	c4 = *(*int32)(unsafe.Add(a, _consts[60]))
	c5 = Fn12646(m, 17054137, 49, bx, c4)
	a = m.M
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c2 = *(*int32)(unsafe.Add(a, _consts[60]))
	c3 = Fn12625(m, c2)
	a = m.M
	Fn4723(m, c3, 1, 16810159, 16952847, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	z = Fn873(m, 20283428, g+12, -2147483647, 0)
	a = m.M
	if z != 0 {
		goto aJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	ar = *(*int32)(unsafe.Add(a, uint32(bD+3696)))
	if ar == 0 {
		goto aK
	}
	O = ar
aL:
	as = O + 28
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	if bE != 3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 6
aM:
	at = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if at != 0 {
		O = at
		goto aL
	}
aK:
	P = 0
	bF = m.G0
	au = 16
	Q = bF - au
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = P
	Fn4120(m, 16876740, P, P)
	a = m.M
	m.G0 = Q + au
d:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
	goto a
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto d
	}
	Fn2144(m, z)
	a = m.M
	goto d
C:
	aB = aA + 24
	bH = *(*int32)(unsafe.Add(a, uint32(az)))
	bI = Fn4809(m)
	a = m.M
	if bH != bI {
		aC = aB
		goto g
	}
aN:
	bJ = Fn4277(m, l0)
	a = m.M
	if -1 < bJ {
		goto aO
	}
	bK = Fn4110(m, l0)
	a = m.M
	Fn4147(m, 16961234, 1017)
	a = m.M
	Fn4131(m, bK)
	a = m.M
	Fn4846(m, l0)
	a = m.M
aO:
	bL = *(*int32)(unsafe.Add(a, _consts[61]))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 0 < bL+bM {
		goto aN
	}
	goto E
F:
	aE = S
	goto G
J:
	aG = 0
	goto K
i:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	goto i
M:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bU = base.B2i32(j == q&255)
	if j == q&255 {
		goto aQ
	}
	aI = j
aR:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aI)
	if j == q&255 {
		goto h
	}
	if j&1 != 0 {
		q = j
		goto L
	}
	goto aP
aQ:
	aI = 0
	goto aR
N:
	bW = *(*int32)(unsafe.Add(a, _consts[52]))
	if aJ != 0 {
		goto aS
	}
	aK = bW
aT:
	aL = 0
	B = Fn3416(m, r, aK, bV, aL, aL)
	a = m.M
	if B != 0 {
		goto aU
	}
e:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto r
	}
	Fn2144(m, r)
	a = m.M
r:
	goto O
aU:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
	goto e
aS:
	aK = aJ
	goto aT
T:
	Fn4734(m, 16899731, 16914460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn4734(m, 16899731, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn4734(m, 16866278, 16921533)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn4734(m, 16866278, 16791515)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	a0 = 0
	goto ad
af:
	a2 = Z
	goto ag
aj:
	a3 = 0
	goto ak
l:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	goto l
am:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cn = base.B2i32(k == t&255)
	if k == t&255 {
		goto aW
	}
	a5 = k
aX:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a5)
	if k == t&255 {
		goto k
	}
	if k&1 != 0 {
		t = k
		goto al
	}
	goto aV
aW:
	a5 = 0
	goto aX
ao:
	Fn4734(m, 16899731, 16914460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn4734(m, 16899731, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cx = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = u + 12
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bd&16 == cx {
		goto aY
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy & -17
	Fn4219(m, u)
	a = m.M
aY:
	if bd&8 == 0 {
		goto s
	}
	cz = Fn4282(m, u)
	a = m.M
	if 0 <= cz {
		goto s
	}
	ad = -1
t:
	if -1 < ad {
		goto n
	}
	be = 0
	cE = *(*int32)(unsafe.Add(a, _consts[62]))
	cF = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = *(*int32)(unsafe.Add(a, uint32(cF+88)))
	if bf == be {
		bg = be
		goto aZ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	bg = cG
aZ:
	cH = Fn4118(m, bg, cE)
	a = m.M
	ae = 0
	cI = m.G0
	bh = 16
	af = cI - bh
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ae
	Fn4120(m, 16845773, ae, ae)
	a = m.M
	m.G0 = af + bh
	if cH != 0 {
		goto aI
	}
	goto n
s:
	cA = *(*int32)(unsafe.Add(a, uint32(u+8)))
	cB = Fn4829(m)
	a = m.M
	if cB == 0 {
		goto u
	}
	cC = Fn4809(m)
	a = m.M
	if cA != cC {
		goto u
	}
	cD = Fn6924(m, u)
	a = m.M
	if !(0 <= cD) {
		ad = -1
		goto t
	}
u:
	ad = 0
	goto t
au:
	bj = ag
	goto av
aw:
	bk = ai
	goto ax
az:
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+924)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+3644)))
	bl = base.B2i32(cO != 0)
	goto aA
b:
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	i = cX + 920
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cY = base.B2i32(H == 1)
	if H == 1 {
		goto a0
	}
	br = H
a1:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(br)
	if H == 1 {
		goto v
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bs&1 == 0 {
		goto w
	}
	w = bs
a2:
	if w&2 == 0 {
		goto a3
	}
	Fn4674(m, i, 1904, i)
	a = m.M
v:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c0 = base.B2i32(I == 1)
	if I == 1 {
		goto a4
	}
	bu = I
a5:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bu)
	if I == 1 {
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bv&1 == 0 {
		goto x
	}
	x = bv
a6:
	if x&2 == 0 {
		goto a7
	}
	Fn4674(m, f, 1904, f)
	a = m.M
a8:
	goto f
aC:
	bn = al
	goto aD
aE:
	bo = 0
	goto aF
q:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	goto q
aH:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cW = base.B2i32(l == v&255)
	if l == v&255 {
		goto ba
	}
	bq = l
bb:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bq)
	if l == v&255 {
		goto p
	}
	if l&1 != 0 {
		v = l
		goto aG
	}
	goto a9
ba:
	bq = 0
	goto bb
a0:
	br = 0
	goto a1
w:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	goto w
a3:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cZ = base.B2i32(n == w&255)
	if n == w&255 {
		goto bd
	}
	bt = n
be:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bt)
	if n == w&255 {
		goto v
	}
	if n&1 != 0 {
		w = n
		goto a2
	}
	goto bc
bd:
	bt = 0
	goto be
a4:
	bu = 0
	goto a5
x:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	goto x
a7:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c1 = base.B2i32(o == x&255)
	if o == x&255 {
		goto bg
	}
	bw = o
bh:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bw)
	if o == x&255 {
		goto a8
	}
	if o&1 != 0 {
		x = o
		goto a6
	}
	goto bf
bg:
	bw = 0
	goto bh
}
func Fn5047(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn4353(m, 20285136)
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
	Fn2144(m, q)
	a = m.M
o:
	ap = 20198636
	if l1 == ap {
		c = ap
		goto a
	}
	bR = Fn2171(m, q, 20304556, 20198636)
	a = m.M
	if bR == 0 {
		goto I
	}
	c = 0
	goto a
n:
	ak = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[24]))
	u = Fn3052(m, 16922898)
	a = m.M
	if u == ak {
		goto g
	}
	Fn4107(m, t, bQ, u)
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
	Fn2144(m, u)
	a = m.M
g:
	c = ak
	goto a
I:
	bS = *(*int32)(unsafe.Add(a, _consts[63]))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+87))))
	if bT&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 20299852
		bU = 0
		bV = *(*int32)(unsafe.Add(a, _consts[14]))
		bW = Fn4103(m, bV, 17050044, e)
		a = m.M
		c = bU
		goto a
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	D = *(*int32)(unsafe.Add(a, uint32(bZ+3840)))
	if D == 0 {
		b0 = *(*int32)(unsafe.Add(a, _consts[24]))
		Fn4116(m, b0, 16922840)
		a = m.M
		c = bX
		goto a
	}
	E = 20299852
	P = e + 24
	b1 = m.G0
	l = b1 - 16
	m.G0 = l
	Q = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if Q == 20193232 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if b2&536870912 != 0 {
		goto h
	}
	b3 = Fn2627(m, Q, 20193232)
	a = m.M
	if b3 != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	R = -1
p:
	m.G0 = l + 16
	if R != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	ca = *(*int32)(unsafe.Add(a, _consts[24]))
	cb = Fn4103(m, ca, 16970224, e+16)
	a = m.M
J:
	b = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b != 0 {
		goto K
	}
	c = 0
	goto a
h:
	b4 = *(*int32)(unsafe.Add(a, _consts[63]))
	if b4 != 20225472 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, _consts[64]))
	if aq != -1 {
		az = aq
		goto q
	}
L:
	ar = Fn2165(m, E)
	a = m.M
	if ar != -1 {
		az = ar
		goto q
	}
	r = Fn4125(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	as = *(*int32)(unsafe.Add(a, _consts[14]))
	if b5 == as {
		goto M
	}
	Fn4105(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	R = -1
	goto p
q:
	b9 = Fn1781(m, D, E, az, l+12)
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
	if at != 20193232 {
		goto O
	}
	av = 17036955
	aw = as
P:
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	b8 = Fn4103(m, aw, av, l)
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
	Fn2144(m, r)
	a = m.M
	goto i
O:
	b6 = Fn2627(m, at, 20193232)
	a = m.M
	if b6 != 0 {
		goto Q
	}
	au = 17036996
R:
	b7 = *(*int32)(unsafe.Add(a, _consts[14]))
	av = au
	aw = b7
	goto P
Q:
	au = 17036955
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
	if b != 20198636 {
		goto S
	}
	aD = 0
	cc = *(*int32)(unsafe.Add(a, _consts[24]))
	w = Fn3052(m, 16787786)
	a = m.M
	if w == aD {
		goto k
	}
	Fn4107(m, t, cc, w)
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
	Fn2144(m, w)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aG {
		c = aD
		goto a
	}
	aH = 0
	aI = aG + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = aI
	if aI != 0 {
		c = aH
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	c = aH
	goto a
S:
	if b != 0 {
		goto T
	}
	cd = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, cd, 16925952)
	a = m.M
	U = -1
r:
	if U == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, _consts[65]))
	aT = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if aT != 0 {
		goto U
	}
	ce = Fn4118(m, 0, aS)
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
	Fn2144(m, I)
	a = m.M
l:
	y = Fn2167(m, b, 20288696)
	a = m.M
	if y == 0 {
		goto X
	}
	z = 0
	s = Fn3114(m, y, z)
	a = m.M
	if s == 0 {
		f = z
		goto b
	}
	A = Fn2153(m, l1)
	a = m.M
	if A == 0 {
		f = z
		goto b
	}
	d = Fn3093(m, A, s, 16936819)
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
	Fn2144(m, A)
	a = m.M
t:
	if d == 0 {
		f = z
		goto b
	}
	ch = Fn2158(m, b, 20284952, e+20)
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
	Fn2144(m, y)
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
	Fn2144(m, b)
	a = m.M
	c = ad
	goto a
s:
	if b != 0 {
		goto Z
	}
	cx = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, cx, 16925952)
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
	Fn2144(m, b)
	a = m.M
	c = ai
	goto a
T:
	S = -1
	i = Fn2167(m, b, 20302124)
	a = m.M
	if i == 0 {
		n = S
		goto c
	}
	x = Fn2153(m, l1)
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
	Fn2144(m, i)
	a = m.M
	U = -1
	goto r
c:
	U = n
	goto r
ab:
	H = Fn862(m, i, x)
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
	Fn2144(m, x)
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
	Fn2144(m, i)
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
	Fn2144(m, H)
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
	Fn2144(m, b)
	a = m.M
	c = ae
	goto a
U:
	cf = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	cg = Fn4118(m, cf, aS)
	a = m.M
	aU = cg
	goto V
m:
	Fn2144(m, ac)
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
	J = Fn873(m, 20302124, e+24, -2147483646, 0)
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
	Fn2144(m, W)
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
	Fn2144(m, d)
	a = m.M
z:
	if J != 0 {
		goto ad
	}
	f = 0
	goto b
ac:
	K = 16798100
	ci = m.G0
	h = ci - 48
	m.G0 = h
	if d != 0 {
		goto ae
	}
	Fn4147(m, 16960939, 3475)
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
	Fn2144(m, d)
	a = m.M
A:
	if b != 0 {
		goto af
	}
	cw = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, cw, 16925952)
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
	ck = Fn3078(m, s, K)
	a = m.M
	if ck < bd {
		goto ai
	}
	be = 20275416
aj:
	g = be
	goto f
ag:
	if bb&268435456 == 0 {
		goto ak
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, cn, 16948094)
	a = m.M
	g = cm
	goto f
ah:
	cl = Fn3079(m, d+16, bc, s, K)
	a = m.M
	g = cl
	goto f
ai:
	be = bd
	goto aj
ak:
	bf = 0
	co = Fn516(m, d, h+4, bf)
	a = m.M
	if !(-1 < co) {
		cp = *(*int32)(unsafe.Add(a, uint32(d+4)))
		cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
		*(*int32)(unsafe.Add(a, uint32(h))) = cq
		cr = *(*int32)(unsafe.Add(a, _consts[14]))
		cs = Fn4103(m, cr, 16944078, h)
		a = m.M
		g = bf
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bg != 0 {
		goto al
	}
	Fn515(m, h+4)
	a = m.M
	bh = 0
	ct = Fn3078(m, s, K)
	a = m.M
	if ct < bh {
		goto am
	}
	bi = 20275416
an:
	g = bi
	goto f
al:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = Fn3079(m, cu, bg, s, K)
	a = m.M
	Fn515(m, h+4)
	a = m.M
	g = cv
	goto f
am:
	bi = bh
	goto an
af:
	X = -1
	j = Fn2167(m, b, 20302124)
	a = m.M
	if j == 0 {
		o = X
		goto d
	}
	B = Fn2152(m, g)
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
	Fn2144(m, j)
	a = m.M
	Z = -1
	goto B
d:
	Z = o
	goto B
ao:
	L = Fn862(m, j, B)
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
	Fn2144(m, B)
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
	Fn2144(m, j)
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
	Fn2144(m, L)
	a = m.M
	o = Y
	goto d
Z:
	af = -1
	k = Fn2167(m, b, 20302124)
	a = m.M
	if k == 0 {
		p = af
		goto e
	}
	C = Fn2152(m, 20302516)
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
	Fn2144(m, k)
	a = m.M
	ah = -1
	goto v
e:
	ah = p
	goto v
ap:
	N = Fn862(m, k, C)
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
	Fn2144(m, C)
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
	Fn2144(m, k)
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
	Fn2144(m, N)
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
	Fn2144(m, b)
	a = m.M
G:
	cy = Fn2171(m, q, 20304556, l1)
	a = m.M
	if cy != 0 {
		goto aq
	}
	bN = 20198636
ar:
	c = bN
	goto a
aq:
	bN = 0
	goto ar
}
func Fn5311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aR = Fn4244(m, l2, l3, D, l4, 20431752, 1, 2, D, D, c+88)
	a = m.M
	if aR == D {
		v = D
		goto c
	}
	ah = aR
T:
	aS = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b7 = Fn516(m, b6, c+40, aS)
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
	j = Fn507(m, b8)
	a = m.M
	if j == 0 {
		goto U
	}
	if j != 0 {
		goto V
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, j)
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
	Fn515(m, c+40)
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
	a7 = 16917258
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[14]))
	cp = Fn4103(m, co, a7, U)
	a = m.M
	V = cn
ac:
	m.G0 = U + 16
	if V == 0 {
		v = aT
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if a8 == 20198044 {
		goto v
	}
	cq = Fn2627(m, a8, 20198044)
	a = m.M
	if cq != 0 {
		goto v
	}
	cr = Fn4136(m)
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
		ct = Fn4595(m, h, -1, 1)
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
	b = Fn743(m, F, 0)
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
	Fn2144(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	if dy != 0 {
		goto am
	}
	dz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13]))) = g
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
	Fn4674(m, h, 1904, h)
	a = m.M
at:
	v = aO
	goto c
u:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cj, 16908699)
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
		cb = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4116(m, cb, 16951298)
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
	cf = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cf, 16803312)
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
	a7 = 16923433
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
	di = Fn4137(m)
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
		ad = 16892430
		goto g
	default:
	case 2:
		goto aF
	case 3:
		goto aG
	}
	ds = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16962445
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	dt = Fn4103(m, ds, 16859088, c)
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
	Fn4116(m, dc, 17512544)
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
	Fn4764(m, aw)
	a = m.M
	y = Fn8095(m, am, 2)
	a = m.M
	if aw != 0 {
		goto aI
	}
	Fn4734(m, 16956018, 17037819)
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
	bg = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[66])))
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
	cC = Fn643(m, X, H)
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
	Fn4116(m, cz, 16907595)
	a = m.M
	r = -1
	goto d
aO:
	cy = Fn4137(m)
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
	as = Fn640(m, 0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = as
	if as != 0 {
		goto aZ
	}
	r = -1
	goto d
aV:
	cD = Fn779(m, W, H)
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
	at = Fn740(m, 0, H)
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
	Fn4781(m, aw)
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
	cK = Fn516(m, cJ, d+36, br)
	a = m.M
	if cK == -1 {
		goto J
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	I = Fn8098(m, l0+8, cL, cM)
	a = m.M
	Fn515(m, d+36)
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
		Y = 16892430
		goto j
	default:
	case 2:
		goto a6
	case 3:
		goto a7
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	cP = Fn4103(m, cO, 16859088, d)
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
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	cR = Fn4103(m, cQ, 16855065, d+16)
	a = m.M
	goto J
a4:
	ax = 16899531
	goto a5
a7:
	Y = 16914299
	goto j
a6:
	Y = 16962193
	goto j
E:
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4764(m, aG)
	a = m.M
	B = Fn8095(m, am, 2)
	a = m.M
	if aG != 0 {
		goto a8
	}
	Fn4734(m, 16956018, 17037819)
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
	n = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[66])))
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
	cW = Fn643(m, aa, J)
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
	Fn4116(m, cT, 16907595)
	a = m.M
	u = -1
	goto e
bc:
	cS = Fn4137(m)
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
	aC = Fn640(m, 0, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC
	if aC != 0 {
		goto bn
	}
	u = -1
	goto e
bj:
	cX = Fn779(m, Z, J)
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
	aD = Fn740(m, 0, J)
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
	Fn4781(m, aG)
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
	c4 = Fn516(m, c3, e+36, bF)
	a = m.M
	if c4 == -1 {
		goto O
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	K = Fn8098(m, l0+8, c5, c6)
	a = m.M
	Fn515(m, e+36)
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
		ab = 16892430
		goto l
	default:
	case 2:
		goto bu
	case 3:
		goto bv
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	c9 = Fn4103(m, c8, 16859088, e)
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
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	db = Fn4103(m, da, 16855065, e+16)
	a = m.M
	goto O
bs:
	aH = 16899531
	goto bt
bv:
	ab = 16914299
	goto l
bu:
	ab = 16962193
	goto l
f:
	ac = O
	goto o
P:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	dq = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bU = Fn740(m, bT, dp+dq-bT)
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
	aJ = Fn745(m, L+N)
	a = m.M
	if aJ == 0 {
		O = bJ
		goto f
	}
	bK = Fn754(m, aJ)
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
	bL = Fn785(m, aJ)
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
	Fn2144(m, aK)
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
	Fn2144(m, aL)
	a = m.M
	O = aM
	goto f
C:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bY = Fn744(m, b, o-dx)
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16962445
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	dv = Fn4103(m, du, 16855065, c+16)
	a = m.M
	g = b
	goto a
aD:
	aN = 16899531
	goto aE
aG:
	ad = 16914299
	goto g
aF:
	ad = 16962193
	goto g
w:
	goto an
am:
	Fn2365(m, g)
	a = m.M
	goto w
ap:
	b1 = 0
	goto aq
x:
	Fn4734(m, 16895877, 16953874)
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
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = 16785995
y:
	Fn4116(m, bD, ac)
	a = m.M
	j = -1
a:
	m.G0 = k + 16
	return j
w:
	bF = *(*int32)(unsafe.Add(a, uint32(n+12)))
	b = *(*int32)(unsafe.Add(a, uint32(bF+l2<<2+-4)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bG != 20187664 {
		goto z
	}
	f = p - l2
	if -1 < f {
		goto A
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	e = 0
h:
	if e != 0 {
		goto B
	}
	j = -1
	goto a
x:
	ac = 16944404
	goto y
z:
	bW = Fn2158(m, b, 20289388, k+12)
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
	Fn4147(m, 16960581, 265)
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
	D = Fn862(m, b8, h)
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
	Fn2144(m, h)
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
	Fn2144(m, T)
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
	Fn4147(m, 16960581, 1095)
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
	Fn2144(m, e)
	a = m.M
	j = l
	goto a
A:
	ad = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	if s == ad {
		goto M
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41]))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42]))) = bI + -1
	Fn2197(m, s)
	a = m.M
	c = s
N:
	if f != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
P:
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ae = Fn4220(m, 20187664)
	a = m.M
	if ae == 0 {
		ai = ad
		goto o
	}
	c = ae
	goto N
O:
	af = Fn2363(m, f, 4)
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
	Fn2144(m, c)
	a = m.M
p:
	bJ = Fn4137(m)
	a = m.M
	ai = bJ
	goto o
L:
	if b != e {
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	q = Fn1569(m, b, 0, bT)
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
	bU = Fn1574(m, b, o, o, 0)
	a = m.M
	l = bU
	goto d
R:
	L = Fn1574(m, b, o, o, q)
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
	Fn2144(m, q)
	a = m.M
	l = L
	goto d
S:
	bV = Fn1574(m, b, o, o, e)
	a = m.M
	N = bV
	goto e
q:
	Fn2144(m, bA)
	a = m.M
	j = -1
	goto a
b:
	j = -1
	goto a
m:
	Fn2144(m, bz)
	a = m.M
	goto c
C:
	i = Fn2167(m, b, 20284304)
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
	F = Fn862(m, i, E)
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
	Fn2144(m, E)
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
	Fn2144(m, G)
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
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	if y == aK {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41]))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42]))) = bZ + -1
	Fn2197(m, y)
	a = m.M
	d = y
Y:
	if g != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
aa:
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aL = Fn4220(m, 20187664)
	a = m.M
	if aL == 0 {
		aP = aK
		goto s
	}
	d = aL
	goto Y
Z:
	aM = Fn2363(m, g, 4)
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
	Fn2144(m, d)
	a = m.M
t:
	b0 = Fn4137(m)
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
	Fn2144(m, F)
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
func Fn6371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ao = Fn4244(m, l2, l3, i, l4, 20458784, an, an, i, i, b+56)
	a = m.M
	if ao == i {
		p = i
		goto b
	}
	ap = ao
C:
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	bP = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bP == 20190240 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[14]))
	bS = Fn4103(m, bR, 16794368, b+48)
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
	ar = 16917258
F:
	bV = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[14]))
	bY = Fn4103(m, bX, ar, q)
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
	b0 = 20309452
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 76
	at = 16
	b1 = m.G0
	r = b1 - at
	m.G0 = r
	b2 = *(*int32)(unsafe.Add(a, _consts[67]))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[68]))
	b7 = Fn4235(m, 20309468, b6, j, 0, 16984723, 20458832, r+12)
	a = m.M
	au = b7
I:
	m.G0 = r + 16
	if au != 0 {
		goto J
	}
	d = 0
a:
	bM = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < bM {
		p = d
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, _consts[69])) = bN
	if bN != 0 {
		p = d
		goto b
	}
	Fn2144(m, b0)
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
	ar = 16923433
	goto F
J:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s != 0 {
		goto L
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, b9, 16986506)
	a = m.M
	d = b8
	goto a
l:
	Fn4147(m, 16961155, 1435)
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
	Fn2144(m, t)
	a = m.M
c:
	if I != 0 {
		goto N
	}
	J = 20198636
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
	Fn2144(m, K)
	a = m.M
m:
	if H != 0 {
		goto Q
	}
	L = 20198636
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
	Fn2144(m, N)
	a = m.M
n:
	if n|l == 0 {
		d = 20198636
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
	ch = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, ch, 16788382)
	a = m.M
	d = cg
	goto a
N:
	ca = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = I&-2 | base.B2i32(ca == 20187664)
	goto O
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(H+4)))
	L = H&-2 | base.B2i32(cc == 20187664)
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
	Fn2144(m, F)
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
	Fn2144(m, G)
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
	Fn2144(m, am)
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
	Fn2365(m, bL)
	a = m.M
Y:
	Fn2365(m, g)
	a = m.M
V:
	d = 20198636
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
	bw = Fn2364(m, bv, bu)
	a = m.M
	if bw != 0 {
		ai = bw
		goto f
	}
s:
	cI = Fn4137(m)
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
	e = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	if e != 0 {
		goto ag
	}
	ci = Fn4137(m)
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
	Fn2144(m, y)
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
	Fn2144(m, T)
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
	Fn2365(m, a2)
	a = m.M
ak:
	Fn2365(m, f)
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
	aP = Fn2364(m, aO, aN)
	a = m.M
	if aP != 0 {
		Q = aP
		goto h
	}
y:
	cl = Fn4137(m)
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
	x = Fn2362(m, aN)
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
	cw = *(*int32)(unsafe.Add(a, _consts[14]))
	cx = Fn4103(m, cw, 17051574, b)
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
	Fn2144(m, B)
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
	Fn2144(m, ac)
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
	Fn2365(m, bj)
	a = m.M
aB:
	Fn2365(m, c)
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
	Z = base.B2i32(A == 20217688)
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
	h = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn))) = h
	if h == 0 {
		cF = Fn4137(m)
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
	E = Fn2362(m, bu)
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
func Fn6822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	dk = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	dl = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	dn = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do
	dp = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	X = bY
s:
	o = 0
	aD = Fn4244(m, l1, l2, o, l3, 20469728, o, 1, o, o, b+76)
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
	b3 = Fn6812(m, b2, b+16)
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
	Fn2365(m, dj)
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
	Fn2144(m, n)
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
	Fn2144(m, W)
	a = m.M
o:
	m.G0 = b + 80
	return C
E:
	D = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	dr = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, _consts[77]))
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
	aG = 20198636
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	b7 = m.G0
	aH = 16
	Z = b7 - aH
	m.G0 = Z
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = b
	b9 = Fn5018(m, b8, 16864621, 16985065, b)
	a = m.M
	m.G0 = Z + aH
	if b9 < 0 {
		n = k
		C = E
		goto k
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = aI
	if Y != 0 {
		goto J
	}
	aJ = 17022416
	aK = aI
K:
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4764(m, aa)
	a = m.M
	cc = m.G0
	ab = cc - 16
	m.G0 = ab
	aL = Fn12405(m, aJ, ab+12, 20539868, 20539872, 1)
	a = m.M
	if aL != -1 {
		goto L
	}
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = 44
	r = cd
M:
	m.G0 = ab + 16
	if aa != 0 {
		goto N
	}
	Fn4734(m, 16956018, 17037819)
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
	ce = *(*int32)(unsafe.Add(a, _consts[78]))
	cf = Fn12386(m, aL, ce)
	a = m.M
	r = cf
	goto M
O:
	if r == 0 {
		goto P
	}
	ac = 0
	aM = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	if G == aM {
		goto Q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42]))) = ch + -1
	Fn2197(m, G)
	a = m.M
	p = G
R:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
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
	*(*int32)(unsafe.Add(a, _consts[22])) = ck
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4764(m, ae)
	a = m.M
	af = Fn12310(m, r)
	a = m.M
	if ae != 0 {
		goto T
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn4781(m, aa)
	a = m.M
	goto O
a:
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4764(m, aC)
	a = m.M
	dh = Fn12309(m, r)
	a = m.M
	di = Fn12338(m, dh)
	a = m.M
	if aC != 0 {
		goto U
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2144(m, c)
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
	Fn2144(m, V)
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
	de = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn4116(m, c3, 16907759)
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
	Fn2144(m, f)
	a = m.M
l:
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = dd
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4764(m, aA)
	a = m.M
	bH = Fn12310(m, r)
	a = m.M
	if aA != 0 {
		goto af
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bi = 0
	cO = *(*int32)(unsafe.Add(a, _consts[79]))
	cP = Fn4139(m, cO, k, bi)
	a = m.M
	n = k
	C = bi
	goto k
ag:
	c = aM
	goto S
Q:
	aN = Fn4220(m, 20187664)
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
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	if cy == cx {
		goto an
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	cB = Fn3050(m, e, O, cz, cA, 0)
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
	Fn2144(m, g)
	a = m.M
m:
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = cN
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4764(m, ap)
	a = m.M
	bh = Fn12310(m, r)
	a = m.M
	if ap != 0 {
		goto aq
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn4781(m, ae)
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
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	if bc != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
		cD = Fn3079(m, e, O, bc, cC)
		a = m.M
		g = cD
		goto B
	}
	cE = Fn4789(m, u)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(cE+76)))
	cG = Fn3094(m, cF)
	a = m.M
	cH = Fn3105(m, e, O, cG, 0)
	a = m.M
	g = cH
	goto B
C:
	Fn4147(m, 16960581, 569)
	a = m.M
	ao = -1
	goto D
ap:
	cM = Fn1566(m, c, g)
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
	Fn4781(m, ap)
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
		f = c4*24 + 20268852
		goto d
	}
aA:
	if j == 0 {
		f = 20268832
		goto d
	}
	if !(uint32(j) < 2147483631) {
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, c6, 16928966)
		a = m.M
		f = c5
		goto d
	}
	q = Fn2372(m, j+17)
	a = m.M
	if q == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20154224
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = bB + 1
aC:
	Fn2197(m, q)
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
	bC = Fn4137(m)
	a = m.M
	if bC != 0 {
		B = bC
		goto aD
	}
	ax = 0
	goto r
y:
	Fn4147(m, 16960581, 569)
	a = m.M
	az = -1
	goto z
ae:
	dc = Fn1566(m, c, f)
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
	Fn4781(m, aA)
	a = m.M
	goto aE
V:
	aB = 0
	df = *(*int32)(unsafe.Add(a, _consts[79]))
	dg = Fn4139(m, df, k, aB)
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
	Fn4781(m, aC)
	a = m.M
	goto aF
}
func Fn6894(m *base.Module, l0 int32) int32 {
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
		b6 = Fn4595(m, c, -1, 1)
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
	Fn4674(m, c, 1904, c)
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
	Fn4674(m, c, 1904, c)
	a = m.M
t:
	if bd == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4764(m, au)
	a = m.M
	cr = Fn12309(m, bd)
	a = m.M
	cs = Fn12338(m, cr)
	a = m.M
	if au != 0 {
		goto S
	}
	Fn4734(m, 16956018, 17037819)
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
	Fn4764(m, am)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = Fn12310(m, ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, _consts[22]))
	if am != 0 {
		goto V
	}
	Fn4734(m, 16956018, 17037819)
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
	a5 = Fn2358(m, h+a4)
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
	Fn4781(m, am)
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
	Fn4734(m, 16895877, 16953874)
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
	Fn4674(m, c, 1904, c)
	a = m.M
w:
	if b0 == 0 {
		aj = ah
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4764(m, aK)
	a = m.M
	dD = Fn12309(m, b0)
	a = m.M
	dE = Fn12338(m, dD)
	a = m.M
	if aK != 0 {
		goto ap
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if b == l {
		goto aq
	}
	Fn2361(m, b)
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
	Fn2144(m, e)
	a = m.M
	goto l
L:
	if A != 0 {
		goto ar
	}
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	dw = Fn1132(m, dv)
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
	bj = 16917258
at:
	cv = *(*int32)(unsafe.Add(a, uint32(av+12)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[14]))
	cy = Fn4103(m, cx, bj, W)
	a = m.M
	bk = cw
au:
	m.G0 = W + 16
	cz = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	e = Fn2147(m, cA)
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
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	if cY == cX {
		goto az
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
	c1 = Fn3050(m, b, d, cZ, c0, 0)
	a = m.M
	aD = c1
z:
	*(*int32)(unsafe.Add(a, uint32(X))) = aD
	if g == 0 {
		goto A
	}
	c8 = 0
	aE = Fn12685(m, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80])))
	if c9 == c8 {
		goto aA
	}
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81])))
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	dc = Fn3050(m, g, aE, da, db, 0)
	a = m.M
	aF = dc
B:
	bT = aF
aB:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bT
A:
	Fn2365(m, g)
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
	Fn4734(m, 16895877, 16953874)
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
	Fn4781(m, au)
	a = m.M
	goto i
as:
	bi = *(*int32)(unsafe.Add(a, uint32(av+448)))
	if bi != 0 {
		bk = bi
		goto au
	}
	bj = 16923433
	goto at
av:
	bm = 40
	*(*int32)(unsafe.Add(a, uint32(e+bm))) = -2
	f = *(*int32)(unsafe.Add(a, uint32(l0+bm)))
	if f != 0 {
		goto aI
	}
	n = bl
	by = 17022416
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
	H = Fn2362(m, bL)
	a = m.M
	if H != 0 {
		goto aO
	}
aN:
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	cO = Fn1132(m, cN)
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
	cP = Fn12680(m, H, by)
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
	cS = Fn12680(m, H+aC, b)
	a = m.M
	g = H
	goto aw
ay:
	if -1 < d {
		goto aV
	}
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dk, 16907759)
	a = m.M
	x = dj
g:
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	if g == 0 {
		goto A
	}
	J = Fn12685(m, g)
	a = m.M
	if uint32(J) < 2147483631 {
		goto aW
	}
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, dq, 16900434)
	a = m.M
	ae = dp
o:
	bT = ae
	goto aB
az:
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	if bN != 0 {
		c2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
		c3 = Fn3079(m, b, d, bN, c2)
		a = m.M
		aD = c3
		goto z
	}
	c4 = Fn4789(m, v)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+76)))
	c6 = Fn3094(m, c5)
	a = m.M
	c7 = Fn3105(m, b, d, c6, 0)
	a = m.M
	aD = c7
	goto z
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	if bO != 0 {
		dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
		de = Fn3079(m, g, aE, bO, dd)
		a = m.M
		aF = de
		goto B
	}
	df = Fn4789(m, w)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(df+76)))
	dh = Fn3094(m, dg)
	a = m.M
	di = Fn3105(m, g, aE, dh, 0)
	a = m.M
	aF = di
	goto B
aV:
	if b == 0 {
		goto aX
	}
	if d == 1 {
		dl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		x = dl*24 + 20268852
		goto g
	}
aX:
	if d == 0 {
		x = 20268832
		goto g
	}
	if !(uint32(d) < 2147483631) {
		dm = 0
		dn = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, dn, 16928966)
		a = m.M
		x = dm
		goto g
	}
	o = Fn2372(m, d+17)
	a = m.M
	if o == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20154224
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < bP {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = bP + 1
aZ:
	Fn2197(m, o)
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
	bQ = Fn4137(m)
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
		aH = 20268832
		goto q
	case 1:
		goto a1
	default:
	}
	k = Fn2372(m, J+17)
	a = m.M
	if k != 0 {
		goto a2
	}
	ds = Fn4137(m)
	a = m.M
	ae = ds
	goto o
q:
	ae = aH
	goto o
a1:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ae = dr*24 + 20268852
	goto o
a2:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20154224
	bR = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < bR {
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = bR + 1
a3:
	Fn2197(m, k)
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
	*(*int32)(unsafe.Add(a, _consts[22])) = q
	dy = *(*int32)(unsafe.Add(a, _consts[79]))
	dz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	dA = Fn4139(m, dy, dz, dx)
	a = m.M
	goto k
aj:
	bY = aJ
	goto ak
al:
	b1 = ah
	goto am
x:
	Fn4734(m, 16895877, 16953874)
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
	Fn4781(m, aK)
	a = m.M
	goto a7
}
func Fn7437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn8544(m *base.Module, l0 int32) {
	a := m.M
	var v, w, d, x, l, g, y, z, A, B, e, n, o, C, D, E int32
	var F, h, p, G, q, b, H, I, j, r, J, K, s, i, t, u int32
	var L, f, N, O, k, P, c, Q int32
	var R, S, T, U int64
	v = 0
	w = m.G0
	d = w - 48
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	l = x + 88
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if g == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	if z == 2 {
		goto d
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = A
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 47
	C = *(*int32)(unsafe.Add(a, _consts[84]))
	if C != 2 {
		goto e
	}
	Fn4273(m, o)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = n
	E = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if E == D {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = e + 16
d:
	F = *(*int32)(unsafe.Add(a, _consts[87]))
	if y == F {
		goto f
	}
	h = d + 8
	p = 0
	G = m.G0
	q = 48
	b = G - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn11411(m, b+36, b+47)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = U
	m.G0 = b + q
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if I != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if r != 0 {
		goto h
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	s = K + 88
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	if i == J {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
a:
	k = 0
	Fn4156(m, k, k, k)
	a = m.M
c:
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 49
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765460
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11406(m, e+4)
	a = m.M
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(j+4)))
	O = *(*int32)(unsafe.Add(a, uint32(j+12)))
	Fn8567(m, r, N, O)
	a = m.M
	goto a
g:
	L = m.G0
	f = L - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16780778, f+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8570(m *base.Module, l0 int32) {
	a := m.M
	var Q, b, p, R, S, B, r, T, U, V, W, k, C, D, X, Y int32
	var Z, aa, s, E, ab, F, c, ac, l, t, G, n, x, ad, f, e int32
	var ae, H, af, ag, ah, I, J, o, q, ai, aj, j, ak, u, y, K int32
	var L, al, am, an, g, h, i, v, N, ao, O, d, ap, z, aq, A int32
	var P, ar, as, at, au, w int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	_ = ae
	Q = m.G0
	b = Q - 64
	m.G0 = b
	p = Fn2152(m, l0)
	a = m.M
	if p != 0 {
		goto e
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	B = S + 88
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = R
	if r == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	U = *(*int32)(unsafe.Add(a, _consts[84]))
	if U == 2 {
		goto g
	}
	V = 0
	W = m.G0
	k = W - 16
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = V
	D = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 63
	X = *(*int32)(unsafe.Add(a, _consts[84]))
	if X != 2 {
		goto h
	}
	Fn4273(m, D)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = C
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if Z == Y {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = k + 16
g:
	aa = *(*int32)(unsafe.Add(a, _consts[87]))
	if T == aa {
		goto i
	}
	s = b + 24
	E = 0
	ab = m.G0
	F = 48
	c = ab - F
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(E)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ac)
	Fn11411(m, c+36, c+47)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = ay
	m.G0 = c + F
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f = 32
	e = Fn12723(m, f)
	a = m.M
	if e == 0 {
		goto k
	}
	ae = 0
	az = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(e))) = aC
	if ad != 0 {
		goto l
	}
	g = e
	h = 32
	i = f
a:
	Fn11407(m, 19764992, 157)
	a = m.M
	Fn11407(m, 19765070, 53)
	a = m.M
	v = b + 24
	N = 0
	ao = m.G0
	O = 48
	d = ao - O
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(N)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ap)
	Fn11411(m, d+36, d+47)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = aH
	m.G0 = d + O
	z = b + 24
	aq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aq != 1 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if P != 0 {
		goto n
	}
	Fn4105(m, A)
	a = m.M
o:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4836(m, au, at)
	a = m.M
	w = Fn12722(m, 12)
	a = m.M
	if w != 0 {
		goto p
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 1, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = b + 24
	Fn8802(m, o, p)
	a = m.M
	q = b + 12
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if ai == -1 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(q))) = aD
r:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = am
	h = al
	i = an
	goto a
f:
	l = b + 24
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto s
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11406(m, k+4)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(G)
	goto j
l:
	if x == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H == 0 {
		goto u
	}
	m.T0[H].(func(*base.Module, int32))(m, x)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if af != 0 {
		goto v
	}
	g = e
	h = 32
	i = f
	goto a
t:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[85]))
	if ag < ah {
		goto w
	}
	Fn8601(m, n)
	a = m.M
	g = e
	h = 32
	i = f
	goto a
v:
	Fn12726(m, x)
	a = m.M
	g = e
	h = 32
	i = f
	goto a
w:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(I <= 1073741823) {
		g = e
		h = 32
		i = f
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		g = e
		h = 32
		i = f
		goto a
	}
	Fn2144(m, n)
	a = m.M
	g = e
	h = 32
	i = f
	goto a
q:
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if j != 0 {
		goto x
	}
	y = 1
d:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	goto r
y:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	u = Fn12722(m, j)
	a = m.M
	if u == 0 {
		goto y
	}
	if j == 0 {
		y = u
		goto d
	}
	base.MemoryCopy(m, u, ak, j)
	y = u
	goto d
m:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(A+4)))
	as = *(*int32)(unsafe.Add(a, uint32(A+12)))
	Fn8567(m, P, ar, as)
	a = m.M
	goto o
z:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	Fn12268(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto z
}
func Fn8656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, bb, b, e, bc, g, ah, bd, D, be, bf, bg, E, ai, R, aj int32
	var ak, S, al, bh, d, bi, v, bj, bk, bl, am, bm, bn, j, an, ao int32
	var bo, bp, bq, br, ap, n, aq, o, bs, bt, ar, F, bu, bv, bw, bx int32
	var p, as, at, by, bz, bA, bB, G, au, bC, av, c, bD, w, H, bE int32
	var aw, bF, I, ax, T, ay, az, x, aA, q, bG, y, bH, f, bI, r int32
	var bJ, aB, z, s, t, J, aC, aD, aE, aF, K, aG, L, aH, U, V int32
	var W, k, l, X, aI, Y, aJ, Z, aK, aL, aa, bK, bL, A, aM, N int32
	var aN, O, aO, bM, B, aP, aQ, aR, ab, bN, bO, ac, bP, bQ, C, aS int32
	var aT, aU, ad, bR, bS, bT, aV, ae, aW, bU, aX, aY, bV, aZ, bW, bX int32
	var bY, h, bZ, af, a0, a1, u, P, a2, b0, b1, i, b2, a3, a4, Q int32
	var a5, a6, a7, a8, a9, ba int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck int64
	_, _, _ = bj, bE, bI
	ag = 0
	bb = m.G0
	b = bb - 112
	m.G0 = b
	e = b + 16
	bc = m.G0
	g = bc - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	ah = Fn1799(m, l2, l3, g+12)
	a = m.M
	if ah < ag {
		goto t
	}
	if ah == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bd
	S = 0
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	m.G0 = g + 64
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bh != 1 {
		goto v
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 112
	return
w:
	al = 4
	Fn8571(m, al, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai + 1
y:
	R = Fn12722(m, 4)
	a = m.M
	if R == 0 {
		goto w
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(R))) = l3
	S = ak
	goto g
t:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bf = *(*int32)(unsafe.Add(a, _consts[84]))
	if bf == 2 {
		goto A
	}
	Fn8564(m, g+63)
	a = m.M
A:
	bg = *(*int32)(unsafe.Add(a, _consts[87]))
	if be == bg {
		goto x
	}
	Fn8565(m, g+24, D)
	a = m.M
B:
	E = g + 24
	b3 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b6
	S = 1
	goto g
z:
	Fn8566(m, g+24)
	a = m.M
	goto B
v:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bi == 20190240 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, _consts[92]))
	if 1073741823 < v {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = v + 1
	if v == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, 20190240)
	a = m.M
d:
	bj = 0
	cb = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cb
	bk = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 111
	if bk == 2 {
		ap = 20506820
		goto D
	}
	bl = 20506816
	am = b + 16
	bm = 0
	bn = m.G0
	j = bn - 32
	m.G0 = j
	an = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bm
	ao = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = an
	bo = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bo
	cc = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cc
	bp = *(*int32)(unsafe.Add(a, _consts[94]))
	if bp != 2 {
		goto E
	}
	Fn4273(m, ao)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = an
	br = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if br == bq {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = j + 32
	ap = 20506820
D:
	n = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	o = Fn873(m, n, b+16, -2147483647, 0)
	a = m.M
	if o != 0 {
		goto i
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = bt + 88
	F = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bs
	if F == 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bv = *(*int32)(unsafe.Add(a, _consts[84]))
	if bv == 2 {
		goto H
	}
	bw = 0
	bx = m.G0
	p = bx - 16
	m.G0 = p
	as = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bw
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 111
	by = *(*int32)(unsafe.Add(a, _consts[84]))
	if by != 2 {
		goto I
	}
	Fn4273(m, at)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = as
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bA == bz {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = p + 16
H:
	bB = *(*int32)(unsafe.Add(a, _consts[87]))
	if bu == bB {
		goto J
	}
	G = b + 64
	au = 0
	bC = m.G0
	av = 48
	c = bC - av
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(au)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bD)
	Fn11411(m, c+36, c+47)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = cg
	m.G0 = c + av
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	if o != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	Q = b + 64
	ch = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto b
	}
L:
	Fn2144(m, d)
	a = m.M
	goto b
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto b
	}
	goto L
J:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b1 = m.G0
	i = b1 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19590479
	b2 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11121(m, b0, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	u = b + 64
	P = Fn12722(m, 8)
	a = m.M
	if P != 0 {
		goto O
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = 8
	bE = base.B2i32(uint32(H) < uint32(w))
	if uint32(H) < uint32(w) {
		goto P
	}
	aw = H
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(H) < uint32(w) {
		goto R
	}
	I = w
S:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ax) <= uint32(aw-I) {
		goto l
	}
	T = I + ax
	if uint32(T) < uint32(I) {
		goto m
	}
	ay = 0
	az = T - base.B2i32(T != ay)
	if az < ay {
		goto m
	}
	x = 8
	aA = b + x
	q = int32(1) << (uint(32-base.I32_clz(az)) % 32)
	bG = m.G0
	y = bG - 16
	m.G0 = y
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bI = base.B2i32(uint32(x) < uint32(f))
	if uint32(x) < uint32(f) {
		goto T
	}
	r = f
U:
	if uint32(q) < uint32(r) {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = l1 + 4
	if uint32(x) < uint32(f) {
		goto W
	}
	z = aB
X:
	if uint32(x) < uint32(f) {
		goto Y
	}
	s = 8
Z:
	if uint32(q) < 9 {
		goto aa
	}
	if f == q {
		U = -1
		goto e
	}
	t = q << 2
	J = 0
	if uint32(q) <= 1073741823 {
		goto ab
	}
	k = J
	l = t
a:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aA))) = k
	m.G0 = y + 16
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == -1 {
		goto l
	}
	if X != 0 {
		goto N
	}
m:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8670(m, bl, j+8)
	a = m.M
	goto h
I:
	Fn11406(m, p+4)
	a = m.M
	goto j
l:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
ac:
	Y = l1 + 4
	aJ = l1 + 36
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	aK = d
	aL = Z
ad:
	if aL == -1 {
		goto M
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	bK = Fn1785(m, aK, b+20, b+100, b+104, aa)
	a = m.M
	if bK == 0 {
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bL + -1
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 1
af:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aN + 1
ag:
	O = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(O) < 9 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aO != O {
		ac = aO
		goto n
	}
	bM = m.G0
	B = bM - 16
	m.G0 = B
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(aP) < 9 {
		aR = aP
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aQ < 0 {
		goto aj
	}
	aR = aQ
ai:
	Fn8671(m, B+8, l1, int32(1)<<(uint(32-base.I32_clz(aR))%32))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ab == -1 {
		goto ak
	}
	if ab != 0 {
		goto al
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aw = w
	goto Q
R:
	I = bF
	goto S
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	k = -1
	l = W
	goto a
V:
	Fn8672(m, 19759952, 32, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	r = bH
	goto U
W:
	z = bJ
	goto X
Y:
	s = f
	goto Z
e:
	k = U
	l = s
	goto a
am:
	Fn12725(m, z)
	a = m.M
	U = aC
	goto e
ab:
	if uint32(t) <= 2147483644 {
		goto an
	}
	k = J
	l = t
	goto a
aa:
	aC = -1
	if uint32(f) < 9 {
		U = aC
		goto e
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	aE = r << 2
	if aE == aD {
		goto ao
	}
	base.MemoryCopy(m, aB, z, aE)
ao:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r
	aF = s << 2
	if 1073741823 < uint32(f) {
		goto ap
	}
	if uint32(aF) < 2147483645 {
		goto am
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	Fn8600(m, 20105300, 43, y+8, 19575720, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if uint32(f) < 9 {
		goto aq
	}
	K = s << 2
	if 1073741823 < uint32(f) {
		k = J
		l = K
		goto a
	}
	if 2147483645 <= uint32(K) {
		k = J
		l = K
		goto a
	}
	aG = Fn12728(m, z, t)
	a = m.M
	if aG == 0 {
		goto o
	}
	V = aG
	W = K
	goto f
ar:
	aH = r << 2
	if aH == 0 {
		V = L
		W = s
		goto f
	}
	base.MemoryCopy(m, L, z, aH)
	V = L
	W = s
	goto f
o:
	k = 4
	l = t
	goto a
aq:
	L = Fn12722(m, t)
	a = m.M
	if L != 0 {
		goto ar
	}
	goto o
ae:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a1
	if a1 != 0 {
		goto p
	}
	Fn2144(m, af)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
as:
	bY = m.G0
	h = bY - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19590536
	bZ = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto r
	}
	Fn2144(m, A)
	a = m.M
r:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if bV != bW {
		goto as
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = aZ
	aL = bX
	goto ad
ah:
	if O != 8 {
		aV = O
		ae = aJ
		aW = Y
		goto s
	}
	bQ = m.G0
	C = bQ - 16
	m.G0 = C
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(aS) < 9 {
		aU = aS
		goto at
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aT < 0 {
		goto au
	}
	aU = aT
at:
	Fn8671(m, C+8, l1, int32(1)<<(uint(32-base.I32_clz(aU))%32))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ad == -1 {
		goto av
	}
	if ad != 0 {
		goto aw
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(bP+ac<<2))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ac + 1
	goto q
ax:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = bO
	goto n
al:
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8571(m, ab, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.G0 = B + 16
	goto ax
s:
	*(*int32)(unsafe.Add(a, uint32(aW+aV<<2))) = N
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bU + 1
	goto q
ay:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = bS
	ae = Y
	aW = bT
	goto s
aw:
	bR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn8571(m, ad, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.G0 = C + 16
	goto ay
O:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(P))) = 19765396
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a2)
	goto i
K:
	Fn8657(m, l0, l1, o)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto c
}
func Fn8742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, a9, b, g, ba, c, af, t, bb, bc, bd, be, u, bf, v, n int32
	var s, ag, o, ah, bg, ai, bh, aj, ak, al, am, an, bi, ao, bj, bk int32
	var bl, bm, I, J, K, L, ap, aq, ar, w, bn, as, bo, i, at, x int32
	var bp, bq, br, bs, N, au, bt, bu, av, y, aw, ax, ay, p, az, z int32
	var O, h, aA, bv, d, aB, A, bw, bx, by, bz, B, bA, P, q, aC int32
	var r, aD, bB, aE, bC, aF, aG, aH, aI, aJ, bD, bE, bF, bG, bH, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, bI, bJ, aS, bK, j, aT, C, bL, bM int32
	var bN, bO, Q, aU, bP, bQ, aV, D, aW, aX, bR, k, R, aY, S, aZ int32
	var bS, a0, T, U, bT, bU, bV, bW, bX, V, a1, a2, E, F, W, X int32
	var Y, G, Z, aa, a3, ab, H, bY, bZ, a4, a5, a6, b0, e, b1, f int32
	var ac, ad, ae int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, a7, cs, ct, cu, cv, a8 int64
	l = 0
	a9 = m.G0
	b = a9 - 176
	m.G0 = b
	g = b + 104
	ba = m.G0
	c = ba - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	af = Fn597(m, l1, c+8)
	a = m.M
	if af < l {
		goto o
	}
	if af != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
c:
	m.G0 = c + 96
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v != 2 {
		goto q
	}
	I = l
	J = l
	K = l
	L = l
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	if aq != 0 {
		goto d
	}
	Fn2144(m, l1)
	a = m.M
	ar = 4
	w = 0
	if v == 2 {
		ac = w
		ad = ar
		ae = w
		goto a
	}
	F = w
	W = I
	X = J
	Y = K
	G = ar
	Z = L
	aa = w
e:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if F == 0 {
		goto s
	}
	a3 = F
	ab = G
t:
	H = *(*int32)(unsafe.Add(a, uint32(ab)))
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[85]))
	if bY < bZ {
		goto u
	}
	Fn8601(m, H)
	a = m.M
b:
	a6 = a3 + -1
	if a6 != 0 {
		a3 = a6
		ab = ab + 4
		goto t
	}
s:
	if aa != 0 {
		Fn12726(m, G)
		a = m.M
	}
v:
	m.G0 = b + 176
	return
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	u = c + 56
	b2 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = b9
	bf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bf
	goto c
w:
	Fn8566(m, c+56)
	a = m.M
	goto f
x:
	Fn8565(m, c+56, t)
	a = m.M
	goto f
p:
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto c
o:
	t = Fn4125(m)
	a = m.M
	if t == 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, _consts[84]))
	if bc == 2 {
		goto y
	}
	Fn8564(m, c+95)
	a = m.M
y:
	bd = *(*int32)(unsafe.Add(a, _consts[87]))
	if bb != bd {
		goto x
	}
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto v
A:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	b1 = m.G0
	f = b1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(f))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 144
	a8 = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a8)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a8)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	co = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cr
	b0 = m.G0
	e = b0 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(e))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 144
	a7 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a7)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a7)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = 4
	E = 0
	if v == 2 {
		ac = E
		ad = a2
		ae = E
		goto a
	}
	F = E
	W = I
	X = J
	Y = K
	G = a2
	Z = L
	aa = E
	goto e
C:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	as = b + 104
	bo = m.G0
	i = bo - 48
	m.G0 = i
	at = Fn503(m, l1, 0)
	a = m.M
	if -1 < at {
		av = at
		goto D
	}
	x = Fn4125(m)
	a = m.M
	if x == 0 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, _consts[84]))
	if bq == 2 {
		goto F
	}
	Fn8564(m, i+47)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, _consts[87]))
	if bp == br {
		goto G
	}
	Fn8565(m, i+8, x)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bs != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+32))
	au = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if au != 0 {
		goto J
	}
	Fn4105(m, N)
	a = m.M
K:
	Fn4155(m, l1)
	a = m.M
	av = 0
D:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = av
	m.G0 = i + 48
	y = Fn12723(m, 16)
	a = m.M
	if y == 0 {
		goto z
	}
	aw = b + 32
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	p = ax
	az = n
	z = ay
	O = y
L:
	h = b + 104
	aA = 0
	bv = m.G0
	d = bv - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	aB = Fn597(m, l1, d+8)
	a = m.M
	if aB < aA {
		goto M
	}
	if aB != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
g:
	m.G0 = d + 96
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 2 {
		goto O
	}
	aK = az
	aL = s
	aM = z
	aN = O
P:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	if aP != 0 {
		goto h
	}
	Fn2144(m, l1)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P != 2 {
		F = p
		W = aK
		X = aL
		Y = aM
		G = aQ
		Z = aN
		aa = aR
		goto e
	}
	ac = p
	ad = aQ
	ae = aR
	goto a
q:
	if v == 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+180))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bg = Fn8694(m, ag, b+144, b+104)
	a = m.M
	ai = bg & 255
	if ai != 39 {
		aj = ai
		goto R
	}
	bh = Fn8695(m, ag, b+144)
	a = m.M
	aj = bh & 255
R:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
i:
	Fn8696(m, b+64, aj, b+144, s)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bi != 1 {
		goto C
	}
	ao = b + 72
	ca = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = bj
	J = bl
	K = bk
	L = bm
	goto r
G:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8566(m, i+8)
	a = m.M
	goto H
J:
	bt = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(N+12)))
	Fn8567(m, au, bt, bu)
	a = m.M
	goto K
I:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	B = d + 56
	cc = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = cj
	bA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = bA
	goto g
S:
	Fn8566(m, d+56)
	a = m.M
	goto k
T:
	Fn8565(m, d+56, A)
	a = m.M
	goto k
N:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto g
M:
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = *(*int32)(unsafe.Add(a, _consts[84]))
	if bx == 2 {
		goto U
	}
	Fn8564(m, d+95)
	a = m.M
U:
	by = *(*int32)(unsafe.Add(a, _consts[87]))
	if bw != by {
		goto T
	}
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != bJ {
		V = O
		goto l
	}
	aS = b + 104
	bK = m.G0
	j = bK - 48
	m.G0 = j
	aT = Fn503(m, l1, 0)
	a = m.M
	if -1 < aT {
		aV = aT
		goto W
	}
	C = Fn4125(m)
	a = m.M
	if C == 0 {
		goto X
	}
	bL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bM = *(*int32)(unsafe.Add(a, _consts[84]))
	if bM == 2 {
		goto Y
	}
	Fn8564(m, j+47)
	a = m.M
Y:
	bN = *(*int32)(unsafe.Add(a, _consts[87]))
	if bL == bN {
		goto Z
	}
	Fn8565(m, j+8, C)
	a = m.M
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bO != 1 {
		goto ab
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if aU != 0 {
		goto ac
	}
	Fn4105(m, Q)
	a = m.M
ad:
	Fn4155(m, l1)
	a = m.M
	aV = 0
W:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aS))) = aV
	m.G0 = j + 48
	D = b + 12
	aW = 1
	aX = 4
	bR = m.G0
	k = bR - 16
	m.G0 = k
	R = aW + p
	if uint32(aW) <= uint32(R) {
		goto ae
	}
	aY = 0
	Fn8633(m, aY, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if P == 1 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	aC = *(*int32)(unsafe.Add(a, uint32(s)+180))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	bB = Fn8694(m, aC, b+144, b+104)
	a = m.M
	aE = bB & 255
	if aE != 39 {
		aF = aE
		goto ag
	}
	bC = Fn8695(m, aC, b+144)
	a = m.M
	aF = bC & 255
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto m
	}
	Fn2144(m, r)
	a = m.M
m:
	Fn8696(m, b+24, aF, b+144, s)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto n
	}
	Fn2144(m, q)
	a = m.M
n:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD != 1 {
		goto V
	}
	ck = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	bE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aK = bE
	aL = bG
	aM = bF
	aN = bH
	goto P
l:
	*(*int32)(unsafe.Add(a, uint32(V+z))) = bI
	a1 = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	p = a1
	az = q
	z = z + 4
	O = V
	goto L
Z:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8566(m, j+8)
	a = m.M
	goto aa
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	Fn8567(m, aU, bP, bQ)
	a = m.M
	goto ad
ab:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = bX
	goto l
ae:
	S = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a0 = aZ << 1
	if uint32(R) < uint32(a0) {
		goto ai
	}
	T = R
aj:
	if uint32(T) < uint32(S) {
		goto ak
	}
	U = T
al:
	Fn8635(m, k+S, aZ, bS, U, aX, aX)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bT != 1 {
		goto am
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bU, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	T = a0
	goto aj
ak:
	U = S
	goto al
am:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = U
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bW
	m.G0 = k + 16
	goto ah
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto b
	}
	Fn2144(m, H)
	a = m.M
	goto b
}
func Fn8747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, a9, b, g, ba, c, af, t, bb, bc, bd, be, u, bf, v, n int32
	var s, ag, o, ah, bg, ai, bh, aj, ak, al, am, an, bi, ao, bj, bk int32
	var bl, bm, I, J, K, L, ap, aq, ar, w, bn, as, bo, i, at, x int32
	var bp, bq, br, bs, N, au, bt, bu, av, y, aw, ax, ay, p, az, z int32
	var O, h, aA, bv, d, aB, A, bw, bx, by, bz, B, bA, P, q, aC int32
	var r, aD, bB, aE, bC, aF, aG, aH, aI, aJ, bD, bE, bF, bG, bH, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, bI, bJ, aS, bK, j, aT, C, bL, bM int32
	var bN, bO, Q, aU, bP, bQ, aV, D, aW, aX, bR, k, R, aY, S, aZ int32
	var bS, a0, T, U, bT, bU, bV, bW, bX, V, a1, a2, E, F, W, X int32
	var Y, G, Z, aa, a3, ab, H, bY, bZ, a4, a5, a6, b0, e, b1, f int32
	var ac, ad, ae int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, a7, cs, ct, cu, cv, a8 int64
	l = 0
	a9 = m.G0
	b = a9 - 176
	m.G0 = b
	g = b + 104
	ba = m.G0
	c = ba - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	af = Fn597(m, l1, c+8)
	a = m.M
	if af < l {
		goto o
	}
	if af != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
c:
	m.G0 = c + 96
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v != 2 {
		goto q
	}
	I = l
	J = l
	K = l
	L = l
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	if aq != 0 {
		goto d
	}
	Fn2144(m, l1)
	a = m.M
	ar = 4
	w = 0
	if v == 2 {
		ac = w
		ad = ar
		ae = w
		goto a
	}
	F = w
	W = I
	X = J
	Y = K
	G = ar
	Z = L
	aa = w
e:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if F == 0 {
		goto s
	}
	a3 = F
	ab = G
t:
	H = *(*int32)(unsafe.Add(a, uint32(ab)))
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[85]))
	if bY < bZ {
		goto u
	}
	Fn8601(m, H)
	a = m.M
b:
	a6 = a3 + -1
	if a6 != 0 {
		a3 = a6
		ab = ab + 4
		goto t
	}
s:
	if aa != 0 {
		Fn12726(m, G)
		a = m.M
	}
v:
	m.G0 = b + 176
	return
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	u = c + 56
	b2 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = b9
	bf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bf
	goto c
w:
	Fn8566(m, c+56)
	a = m.M
	goto f
x:
	Fn8565(m, c+56, t)
	a = m.M
	goto f
p:
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto c
o:
	t = Fn4125(m)
	a = m.M
	if t == 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, _consts[84]))
	if bc == 2 {
		goto y
	}
	Fn8564(m, c+95)
	a = m.M
y:
	bd = *(*int32)(unsafe.Add(a, _consts[87]))
	if bb != bd {
		goto x
	}
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto v
A:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	b1 = m.G0
	f = b1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = 19766048
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 144
	a8 = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a8)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a8)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	co = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cr
	b0 = m.G0
	e = b0 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(e))) = 19766048
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 144
	a7 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a7)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a7)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = 4
	E = 0
	if v == 2 {
		ac = E
		ad = a2
		ae = E
		goto a
	}
	F = E
	W = I
	X = J
	Y = K
	G = a2
	Z = L
	aa = E
	goto e
C:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	as = b + 104
	bo = m.G0
	i = bo - 48
	m.G0 = i
	at = Fn503(m, l1, 0)
	a = m.M
	if -1 < at {
		av = at
		goto D
	}
	x = Fn4125(m)
	a = m.M
	if x == 0 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, _consts[84]))
	if bq == 2 {
		goto F
	}
	Fn8564(m, i+47)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, _consts[87]))
	if bp == br {
		goto G
	}
	Fn8565(m, i+8, x)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bs != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+32))
	au = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if au != 0 {
		goto J
	}
	Fn4105(m, N)
	a = m.M
K:
	Fn4155(m, l1)
	a = m.M
	av = 0
D:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = av
	m.G0 = i + 48
	y = Fn12723(m, 16)
	a = m.M
	if y == 0 {
		goto z
	}
	aw = b + 32
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	p = ax
	az = n
	z = ay
	O = y
L:
	h = b + 104
	aA = 0
	bv = m.G0
	d = bv - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	aB = Fn597(m, l1, d+8)
	a = m.M
	if aB < aA {
		goto M
	}
	if aB != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
g:
	m.G0 = d + 96
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 2 {
		goto O
	}
	aK = az
	aL = s
	aM = z
	aN = O
P:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	if aP != 0 {
		goto h
	}
	Fn2144(m, l1)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P != 2 {
		F = p
		W = aK
		X = aL
		Y = aM
		G = aQ
		Z = aN
		aa = aR
		goto e
	}
	ac = p
	ad = aQ
	ae = aR
	goto a
q:
	if v == 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+180))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bg = Fn8694(m, ag, b+144, b+104)
	a = m.M
	ai = bg & 255
	if ai != 39 {
		aj = ai
		goto R
	}
	bh = Fn8695(m, ag, b+144)
	a = m.M
	aj = bh & 255
R:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
i:
	Fn8696(m, b+64, aj, b+144, s)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bi != 1 {
		goto C
	}
	ao = b + 72
	ca = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = bj
	J = bl
	K = bk
	L = bm
	goto r
G:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8566(m, i+8)
	a = m.M
	goto H
J:
	bt = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(N+12)))
	Fn8567(m, au, bt, bu)
	a = m.M
	goto K
I:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	B = d + 56
	cc = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = cj
	bA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = bA
	goto g
S:
	Fn8566(m, d+56)
	a = m.M
	goto k
T:
	Fn8565(m, d+56, A)
	a = m.M
	goto k
N:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto g
M:
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = *(*int32)(unsafe.Add(a, _consts[84]))
	if bx == 2 {
		goto U
	}
	Fn8564(m, d+95)
	a = m.M
U:
	by = *(*int32)(unsafe.Add(a, _consts[87]))
	if bw != by {
		goto T
	}
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != bJ {
		V = O
		goto l
	}
	aS = b + 104
	bK = m.G0
	j = bK - 48
	m.G0 = j
	aT = Fn503(m, l1, 0)
	a = m.M
	if -1 < aT {
		aV = aT
		goto W
	}
	C = Fn4125(m)
	a = m.M
	if C == 0 {
		goto X
	}
	bL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bM = *(*int32)(unsafe.Add(a, _consts[84]))
	if bM == 2 {
		goto Y
	}
	Fn8564(m, j+47)
	a = m.M
Y:
	bN = *(*int32)(unsafe.Add(a, _consts[87]))
	if bL == bN {
		goto Z
	}
	Fn8565(m, j+8, C)
	a = m.M
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bO != 1 {
		goto ab
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if aU != 0 {
		goto ac
	}
	Fn4105(m, Q)
	a = m.M
ad:
	Fn4155(m, l1)
	a = m.M
	aV = 0
W:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aS))) = aV
	m.G0 = j + 48
	D = b + 12
	aW = 1
	aX = 4
	bR = m.G0
	k = bR - 16
	m.G0 = k
	R = aW + p
	if uint32(aW) <= uint32(R) {
		goto ae
	}
	aY = 0
	Fn8633(m, aY, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if P == 1 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	aC = *(*int32)(unsafe.Add(a, uint32(s)+180))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	bB = Fn8694(m, aC, b+144, b+104)
	a = m.M
	aE = bB & 255
	if aE != 39 {
		aF = aE
		goto ag
	}
	bC = Fn8695(m, aC, b+144)
	a = m.M
	aF = bC & 255
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto m
	}
	Fn2144(m, r)
	a = m.M
m:
	Fn8696(m, b+24, aF, b+144, s)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto n
	}
	Fn2144(m, q)
	a = m.M
n:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD != 1 {
		goto V
	}
	ck = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	bE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aK = bE
	aL = bG
	aM = bF
	aN = bH
	goto P
l:
	*(*int32)(unsafe.Add(a, uint32(V+z))) = bI
	a1 = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	p = a1
	az = q
	z = z + 4
	O = V
	goto L
Z:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8566(m, j+8)
	a = m.M
	goto aa
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	Fn8567(m, aU, bP, bQ)
	a = m.M
	goto ad
ab:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = bX
	goto l
ae:
	S = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a0 = aZ << 1
	if uint32(R) < uint32(a0) {
		goto ai
	}
	T = R
aj:
	if uint32(T) < uint32(S) {
		goto ak
	}
	U = T
al:
	Fn8635(m, k+S, aZ, bS, U, aX, aX)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bT != 1 {
		goto am
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bU, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	T = a0
	goto aj
ak:
	U = S
	goto al
am:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = U
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bW
	m.G0 = k + 16
	goto ah
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto b
	}
	Fn2144(m, H)
	a = m.M
	goto b
}
func Fn8802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, s, K, L, t, j, N, O, P, Q, e, u, v, R, S int32
	var T, U, k, w, V, x, c, W, y, f, l, z, X, g, o, A int32
	var Y, Z, aa, B, C, h, ab, d, D, E, ac, F, ad, i, ae, af int32
	var G, ag, n, p, q, r, H, I int32
	var ah, ai, aj, ak int64
	J = m.G0
	b = J - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = Fn3114(m, l1, b+4)
	a = m.M
	if s != 0 {
		goto e
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	t = L + 88
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	if j == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	if O == 2 {
		goto g
	}
	P = 0
	Q = m.G0
	e = Q - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = P
	v = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 47
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	if R != 2 {
		goto h
	}
	Fn4273(m, v)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = u
	T = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if T == S {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
g:
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	if N == U {
		goto i
	}
	k = b + 8
	w = 0
	V = m.G0
	x = 48
	c = V - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(w)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(W)
	Fn11411(m, c+36, c+47)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ak
	m.G0 = c + x
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == 0 {
		goto l
	}
	m.T0[A].(func(*base.Module, int32))(m, o)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Y != 0 {
		Fn12726(m, o)
		a = m.M
	}
a:
	h = Fn3093(m, l1, 16999566, 16809078)
	a = m.M
	if h == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn11124(m, b+8, h+16, ab)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == -1 {
		goto n
	}
	p = d
	q = E
	r = D
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
b:
	m.G0 = b + 48
	return
o:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if d != 0 {
		goto p
	}
	F = 0
	p = F
	q = F
	r = 1
	goto d
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
f:
	y = 8
	f = b + y
	l = Fn12722(m, y)
	a = m.M
	if l != 0 {
		goto q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11406(m, e+4)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	goto j
k:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
	if !(Z < aa) {
		Fn8601(m, g)
		a = m.M
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
p:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	if 1 <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	ae = Fn12730(m, i+12, 4, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ae != 0 {
		goto s
	}
	G = af
t:
	n = G
u:
	m.G0 = i + 16
	if n == 0 {
		goto o
	}
	if d == 0 {
		goto v
	}
	base.MemoryCopy(m, n, D, d)
v:
	p = d
	q = d
	r = n
	goto d
r:
	ag = Fn12722(m, d)
	a = m.M
	n = ag
	goto u
s:
	G = 0
	goto t
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, aS, b, aT, U, aU, k, aV, E, aW, V, W, aX, aY, aZ, a0 int32
	var l, a1, F, a2, X, Y, a3, a4, a5, a6, a7, a8, n, a9, G, ba int32
	var Z, aa, bb, bc, p, bd, be, j, bf, bg, bh, f, bi, bj, bk, bl int32
	var ab, bm, o, ac, bn, bo, ad, g, q, r, ae, bp, e, s, H, af int32
	var ag, ah, ai, aj, ak, al, bq, br, am, I, an, ao, ap, aq, ar, bs int32
	var t, J, as, bt, at, bu, u, au, h, v, K, av, aw, ax, ay, az int32
	var aA, aB, bv, bw, aC, L, aD, aE, aF, aG, aH, bx, w, N, aI, by int32
	var aJ, bz, O, aK, bA, x, aL, i, y, c, d, aM, aN, aO, bB, bC int32
	var P, z, aP, Q, A, R, aQ, S, B, aR, T, C int64
	D = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	aT = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	if l2 == D {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if U != 45 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	Fn12199(m, b+40, b, 0)
	a = m.M
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(a7) <= uint32(a6) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 13
	a8 = m.G0
	n = a8 - 16
	m.G0 = n
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = ba + 1
	if uint32(G) < uint32(Z) {
		goto h
	}
	aa = Z
i:
	Fn12196(m, n+8, a9, G, aa)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = Fn12194(m, b+28, bb, bc)
	a = m.M
	m.G0 = n + 16
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bd == 0 {
		goto j
	}
	j = p
k:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch bf + 1 {
	case 0:
		goto l
	default:
		g = j
	case 4:
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
n:
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if bB != 0 {
		bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn12726(m, bC)
		a = m.M
	}
	m.G0 = b + 80
	return
o:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8571(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch ac {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		aM = q
		aN = o
		aO = r
		goto u
	}
	ae = b + 40
	bp = Fn9199(m, base.F64_reinterpret_i64(base.I64_extend_i32_u(q)<<32|base.I64_extend_i32_u(r)), ae)
	a = m.M
	e = bp - ae
	if e != 0 {
		goto v
	}
	c = e
	d = 1
a:
	aM = c
	aN = c
	aO = d
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	a0 = m.G0
	l = a0 - 16
	m.G0 = l
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = a2 + 1
	if uint32(F) < uint32(X) {
		goto w
	}
	Y = X
x:
	Fn12196(m, l+8, a1, F, Y)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a5 = Fn12194(m, b+40, a3, a4)
	a = m.M
	m.G0 = l + 16
	g = a5
	goto b
f:
	if uint32((U+-48)&255) < 10 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 13
	aU = m.G0
	k = aU - 16
	m.G0 = k
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aW + 1
	if uint32(E) < uint32(V) {
		goto z
	}
	W = V
A:
	Fn12196(m, k+8, aV, E, W)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = Fn12194(m, b+28, aX, aY)
	a = m.M
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	goto d
y:
	Fn12199(m, b+40, b, 1)
	a = m.M
	goto d
z:
	W = E
	goto A
w:
	Y = F
	goto x
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ac != -1 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bn == 0 {
		goto B
	}
	ad = o
C:
	g = ad
	goto b
h:
	aa = G
	goto i
j:
	be = Fn12198(m, b, p)
	a = m.M
	Fn12725(m, p)
	a = m.M
	j = be
	goto k
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bi {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
c:
	Fn12726(m, f)
	a = m.M
	g = j
	goto b
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bg == 0 {
		g = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12726(m, bh)
	a = m.M
	g = j
	goto b
E:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bl != 3 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	m.T0[bm].(func(*base.Module, int32))(m, ab)
	a = m.M
	goto c
D:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bj == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn12726(m, bk)
	a = m.M
	Fn12726(m, f)
	a = m.M
	g = j
	goto b
B:
	bo = Fn12198(m, b, o)
	a = m.M
	Fn12725(m, o)
	a = m.M
	ad = bo
	goto C
t:
	R = base.I64_extend_i32_u(q) << 32
	aQ = R >> 63
	S = R | base.I64_extend_i32_u(r) ^ aQ - aQ
	if uint64(S) < 10000 {
		L = 20
		C = S
		goto F
	}
	K = 20
	B = S
G:
	av = b + 40 + K
	aw = -4
	aR = 10000
	T = base.I64_div_u_s(B, aR)
	ax = base.I32_wrap_i64(B - T*aR)
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(ax&ay, az)
	aB = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(aB)%32))+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(av+aw))) = uint16(bv)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32((ax-aA*az)&ay<<(uint(aB)%32))+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(av+-2))) = uint16(bw)
	aC = K + aw
	if 99999999 < uint64(B) {
		K = aC
		B = T
		goto G
	}
	L = aC
	C = T
F:
	if 99 < uint64(C) {
		goto H
	}
	w = base.I32_wrap_i64(C)
	N = L
I:
	if uint32(w) < 10 {
		goto J
	}
	aI = N + -2
	by = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(b+40+aI))) = uint16(by)
	O = aI
K:
	if -1 < R {
		x = O
		goto L
	}
	aK = O + -1
	bA = 45
	*(*uint8)(unsafe.Add(a, uint32(b+40+aK))) = uint8(bA)
	x = aK
L:
	aL = 20
	i = aL - x
	if x == aL {
		c = i
		d = 1
		goto a
	}
	y = Fn12723(m, i)
	a = m.M
	if y == 0 {
		goto o
	}
	if i == 0 {
		c = i
		d = y
		goto a
	}
	base.MemoryCopy(m, y, b+40+x, i)
	c = i
	d = y
	goto a
s:
	P = base.I64_extend_i32_u(q)<<32 | base.I64_extend_i32_u(r)
	if uint64(P) < 10000 {
		I = 20
		A = P
		goto M
	}
	H = 20
	z = P
N:
	af = b + 40 + H
	ag = -4
	aP = 10000
	Q = base.I64_div_u_s(z, aP)
	ah = base.I32_wrap_i64(z - Q*aP)
	ai = 65535
	aj = 100
	ak = base.I32_div_u_s(ah&ai, aj)
	al = 1
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<(uint(al)%32))+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(af+ag))) = uint16(bq)
	br = int32(*(*uint16)(unsafe.Add(a, uint32((ah-ak*aj)&ai<<(uint(al)%32))+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(af+-2))) = uint16(br)
	am = H + ag
	if 99999999 < uint64(z) {
		H = am
		z = Q
		goto N
	}
	I = am
	A = Q
M:
	if 99 < uint64(A) {
		goto O
	}
	t = base.I32_wrap_i64(A)
	J = I
P:
	if uint32(t) < 10 {
		goto Q
	}
	as = J + -2
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(b+40+as))) = uint16(bt)
	u = as
R:
	au = 20
	h = au - u
	if u == au {
		c = h
		d = 1
		goto a
	}
	v = Fn12723(m, h)
	a = m.M
	if v == 0 {
		goto p
	}
	if h == 0 {
		c = h
		d = v
		goto a
	}
	base.MemoryCopy(m, v, b+40+u, h)
	c = h
	d = v
	goto a
v:
	s = Fn12723(m, e)
	a = m.M
	if s == 0 {
		goto q
	}
	if e == 0 {
		c = e
		d = s
		goto a
	}
	base.MemoryCopy(m, s, b+40, e)
	c = e
	d = s
	goto a
O:
	an = I + -2
	ao = base.I32_wrap_i64(A)
	ap = 65535
	aq = 100
	ar = base.I32_div_u_s(ao&ap, aq)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32((ao-ar*aq)&ap<<1)+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(b+40+an))) = uint16(bs)
	t = ar
	J = an
	goto P
Q:
	at = J + -1
	bu = t | 48
	*(*uint8)(unsafe.Add(a, uint32(b+40+at))) = uint8(bu)
	u = at
	goto R
H:
	aD = L + -2
	aE = base.I32_wrap_i64(C)
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<1)+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(b+40+aD))) = uint16(bx)
	w = aH
	N = aD
	goto I
J:
	aJ = N + -1
	bz = w | 48
	*(*uint8)(unsafe.Add(a, uint32(b+40+aJ))) = uint8(bz)
	O = aJ
	goto K
}
func Fn9198(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, b, p, S, T, aP, U, aQ, aR, aS, aT, r, L, V, aU, W int32
	var X, Y, Z, aa, ab, aV, N, O, ac, ad, ae, aW, af, P, aX, aY int32
	var ag, aZ, a0, a1, h, g, a2, a3, ah, s, a4, a5, a6, a7, j, ai int32
	var aj, a8, a9, ba, bb, t, ak, bc, al, d, bd, k, u, am, an, ao int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, ap, Q, bn, bo, aq, bp, bq int32
	var br, i, f, bs, bt, ar, v, bu, bv, bw, bx, l, as, at, by, bz int32
	var bA, bB, w, au, bC, av, e, bD, n, x, aw, ax, ay, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, az, aA, y, aB, aC, aD, aE, aF int32
	var bP, q, bQ, bR, aG, aH, bS, z, A, B, C, D, aI, aJ, E, F int32
	var G, H, I, c, bT, o, R, aK, bU, bV, bW, aL, aM, bX, bY, bZ int32
	var b0, aN int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, J, K, cj int64
	_ = aU
	aO = m.G0
	b = aO - 128
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	U = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if U != 0 {
		goto p
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = aP
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aR == aQ {
		goto r
	}
	aS = 0
	aT = m.G0
	r = aT - 16
	m.G0 = r
	L = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if L == 1 {
		goto s
	}
	V = L
t:
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(V)
	if L != 1 {
		goto c
	}
	aU = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	X = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(W)
	if W == X {
		goto u
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[98]))
	if Z == Y {
		goto v
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[99]))
	aV = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, _consts[100])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[98])) = aa
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(aa)
	N = Y
w:
	O = *(*int32)(unsafe.Add(a, uint32(ab+N)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ad
	if ad != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
g:
	ae = N + 4
	if Z<<2 != ae {
		N = ae
		goto w
	}
	if aV == 0 {
		goto c
	}
	Fn12725(m, ab)
	a = m.M
c:
	m.G0 = r + 16
r:
	af = *(*int32)(unsafe.Add(a, uint32(T)))
	P = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if -1 < P {
		goto x
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aY, 16907809)
	a = m.M
	h = aX
d:
	if h == 0 {
		goto y
	}
	g = Fn4396(m, h)
	a = m.M
	if g != 0 {
		goto h
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = a3 + 88
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a2
	if s == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a5 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a5 == 2 {
		goto A
	}
	a6 = 0
	a7 = m.G0
	j = a7 - 16
	m.G0 = j
	ai = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = a6
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 127
	a8 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a8 != 2 {
		goto B
	}
	Fn4273(m, aj)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ai
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ba == a9 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 16
A:
	bb = *(*int32)(unsafe.Add(a, _consts[87]))
	if a4 == bb {
		goto C
	}
	t = b + 88
	ak = 0
	bc = m.G0
	al = 48
	d = bc - al
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ak)
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bd)
	Fn11411(m, d+36, d+47)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = b4
	m.G0 = d + al
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
h:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if g != 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+17))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = bf
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+45)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	E = bk
	F = bi
	G = bj
	H = bl
	K = b9
	I = bm
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(c)))
	if cj == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bT == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if R == 0 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK == 0 {
		goto F
	}
	m.T0[aK].(func(*base.Module, int32))(m, R)
	a = m.M
F:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bU != 0 {
		Fn12726(m, R)
		a = m.M
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+9)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(b0)
	aN = 0
G:
	m.G0 = b + 128
	return aN
p:
	Fn4781(m, U)
	a = m.M
	goto q
s:
	V = aS
	goto t
v:
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(aW)
	goto c
u:
	Fn10203(m, r+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = b + 16
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if af != 0 {
		ag = 0
		aZ = Fn3050(m, af, P, 1, ag, ag)
		a = m.M
		h = aZ
		goto d
	}
	if P == 0 {
		h = 20275416
		goto d
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a1, 16907861)
	a = m.M
	h = a0
	goto d
B:
	Fn11406(m, j+4)
	a = m.M
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	goto h
D:
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	Q = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if -1 < Q {
		goto I
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bo, 16907809)
	a = m.M
	i = bn
f:
	if i == 0 {
		goto J
	}
	f = Fn2167(m, g, i)
	a = m.M
	if f != 0 {
		goto k
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = bt + 88
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bs
	if v == 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bv = *(*int32)(unsafe.Add(a, _consts[84]))
	if bv == 2 {
		goto L
	}
	bw = 0
	bx = m.G0
	l = bx - 16
	m.G0 = l
	as = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bw
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 127
	by = *(*int32)(unsafe.Add(a, _consts[84]))
	if by != 2 {
		goto M
	}
	Fn4273(m, at)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = as
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bA == bz {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = l + 16
L:
	bB = *(*int32)(unsafe.Add(a, _consts[87]))
	if bu == bB {
		goto N
	}
	w = b + 88
	au = 0
	bC = m.G0
	av = 48
	e = bC - av
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(au)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bD)
	Fn11411(m, e+36, e+47)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = cd
	m.G0 = e + av
	ce = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
k:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto m
	}
	Fn2144(m, i)
	a = m.M
m:
	if f != 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+49))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = bF
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+77)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	z = bK
	A = bI
	B = bJ
	C = bL
	J = ci
	D = bM
P:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		E = z
		F = A
		G = B
		H = C
		K = J
		I = D
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		E = z
		F = A
		G = B
		H = C
		K = J
		I = D
		goto e
	}
	Fn2144(m, g)
	a = m.M
	E = z
	F = A
	G = B
	H = C
	K = J
	I = D
	goto e
N:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	n = b + 48
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto Q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ap != 0 {
		aq = 0
		bp = Fn3050(m, ap, Q, 1, aq, aq)
		a = m.M
		i = bp
		goto f
	}
	if Q == 0 {
		i = 20275416
		goto f
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, br, 16907861)
	a = m.M
	i = bq
	goto f
M:
	Fn11406(m, l+4)
	a = m.M
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aw)
	goto k
O:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	if bO < 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < az {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = az + 1
S:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
T:
	y = Fn12723(m, 8)
	a = m.M
	if y == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 20217284
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	z = y
	A = 0
	B = 19765972
	C = 1
	J = 0
	D = 0
	goto P
U:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	if q == 0 {
		goto b
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[85]))
	if bQ < bR {
		goto V
	}
	Fn8601(m, q)
	a = m.M
b:
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = f
	aN = 1
	goto G
V:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
	goto b
E:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[85]))
	if !(bV < bW) {
		Fn8601(m, o)
		a = m.M
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
}
func Fn9488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bh, bi, b, bj, bk, aa, bl, bm, j, ab, ac, bn, bo, bp, bq, ad int32
	var w, k, V, br, l, W, bs, bt, bu, ae, af, q, bv, ag, ah, bw int32
	var ai, bx, aj, ak, by, al, am, an, bz, x, ao, ap, aq, C, D, E int32
	var i, y, bA, bB, ar, F, bC, bD, bE, bF, r, as, at, bG, bH, bI int32
	var bJ, G, au, bK, av, e, bL, s, H, aw, I, c, bM, bN, bO, ax int32
	var bP, bQ, n, ay, az, bR, bS, bT, bU, aA, z, X, bV, o, Y, bW int32
	var bX, bY, aB, aC, t, bZ, aD, aE, b0, aF, b1, aG, aH, b2, aI, aJ int32
	var aK, b3, A, aL, aM, aN, J, K, L, g, B, b4, b5, b6, aO, b7 int32
	var b8, p, aP, aQ, b9, ca, cb, cc, aR, h, cd, aS, ce, d, aT, N int32
	var cf, O, cg, ch, ci, cj, P, ck, cl, aU, aV, aW, cm, aX, aY, aZ int32
	var a0, cn, co, a1, Q, cp, cq, cr, cs, u, a2, a3, ct, cu, cv, cw int32
	var R, a4, cx, a5, f, cy, v, S, a6, T, cz, cA, a7, a8, cB, cC int32
	var a9, ba, U, cD, Z, bb, cE, bc, bd, cF, cG, be, bf, bg int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de int64
	_, _, _, _, _ = bh, by, bM, b2, b4
	bh = 0
	bi = m.G0
	b = bi - 144
	m.G0 = b
	cH = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cH
	bj = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 143
	if bj == 2 {
		ad = 20504852
		goto w
	}
	bk = 20504848
	aa = b + 128
	bl = 0
	bm = m.G0
	j = bm - 32
	m.G0 = j
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bl
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ab
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bn
	cI = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cI
	bo = *(*int32)(unsafe.Add(a, _consts[102]))
	if bo != 2 {
		goto x
	}
	Fn4273(m, ac)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ab
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bq == bp {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = j + 32
	ad = 20504852
w:
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	V = b + 128
	br = m.G0
	l = br - 16
	m.G0 = l
	W = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if W == 20193232 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if bs&536870912 != 0 {
		goto d
	}
	bt = Fn2627(m, W, 20193232)
	a = m.M
	if bt != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	E = -1
l:
	m.G0 = l + 16
	if E < 0 {
		goto y
	}
	if E == 0 {
		goto z
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= y {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	if y == 1073741823 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		c = i
		goto b
	}
	Fn2144(m, i)
	a = m.M
	c = i
b:
	bM = 0
	cR = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cR
	bN = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 143
	if bN == 2 {
		aA = 20504884
		goto A
	}
	bO = 20504880
	ax = b + 128
	bP = 0
	bQ = m.G0
	n = bQ - 32
	m.G0 = n
	ay = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bP
	az = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ay
	bR = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bR
	cS = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cS
	bS = *(*int32)(unsafe.Add(a, _consts[104]))
	if bS != 2 {
		goto B
	}
	Fn4273(m, az)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ay
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bU == bT {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = n + 32
	aA = 20504884
A:
	z = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	X = b + 128
	bV = m.G0
	o = bV - 16
	m.G0 = o
	Y = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if Y == 20193232 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if bW&536870912 != 0 {
		goto e
	}
	bX = Fn2627(m, Y, 20193232)
	a = m.M
	if bX != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	L = -1
n:
	m.G0 = o + 16
	if L < 0 {
		goto C
	}
	if L == 0 {
		goto D
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	if B == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	if c != 0 {
		goto E
	}
	b4 = 0
	cT = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cT
	b5 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 143
	if b5 == 2 {
		aR = 20504868
		goto F
	}
	b6 = 20504864
	aO = b + 128
	b7 = 0
	b8 = m.G0
	p = b8 - 32
	m.G0 = p
	aP = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = b7
	aQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aP
	b9 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b9
	cU = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cU
	ca = *(*int32)(unsafe.Add(a, _consts[106]))
	if ca != 2 {
		goto G
	}
	Fn4273(m, aQ)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = aP
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if cc == cb {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = p + 32
	aR = 20504868
F:
	h = b + 8
	cd = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = 0
	ce = m.G0
	d = ce - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aS
	aT = Fn1799(m, k, cd, d+44)
	a = m.M
	if aT < aS {
		goto H
	}
	if aT == 0 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, N)
	a = m.M
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cf == 0 {
		goto J
	}
	cV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cY
	aU = 1
K:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aW
	if aW != 0 {
		goto c
	}
	Fn2144(m, N)
	a = m.M
c:
	m.G0 = d + 96
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cm != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	aX = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aX)
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aZ == aX {
		goto M
	}
	a0 = aZ
N:
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(a0)
a:
	m.G0 = b + 144
	return
x:
	Fn8670(m, bk, j+8)
	a = m.M
	goto k
O:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bg)
	goto a
P:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c = 0
	goto b
y:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = bB + 88
	F = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA
	if F == 0 {
		goto R
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bD = *(*int32)(unsafe.Add(a, _consts[84]))
	if bD == 2 {
		goto S
	}
	bE = 0
	bF = m.G0
	r = bF - 16
	m.G0 = r
	as = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bE
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b + 143
	bG = *(*int32)(unsafe.Add(a, _consts[84]))
	if bG != 2 {
		goto T
	}
	Fn4273(m, at)
	a = m.M
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = as
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bI == bH {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = r + 16
S:
	bJ = *(*int32)(unsafe.Add(a, _consts[87]))
	if bC == bJ {
		goto Q
	}
	G = b + 56
	au = 0
	bK = m.G0
	av = 48
	e = bK - av
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(au)
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bL)
	Fn11411(m, e+36, e+47)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = cM
	m.G0 = e + av
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	I = b + 56
	cN = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	goto a
d:
	bu = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bu != 20225472 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ae != -1 {
		an = ae
		goto q
	}
V:
	af = Fn2165(m, w)
	a = m.M
	if af != -1 {
		an = af
		goto q
	}
	q = Fn4125(m)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	if bv == ag {
		goto W
	}
	Fn4105(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	E = -1
	goto l
q:
	bz = Fn1781(m, k, w, an, l+12)
	a = m.M
	if bz != -3 {
		goto X
	}
	C = 0
	D = -1
h:
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	E = D
	goto l
W:
	ah = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ah != 20193232 {
		goto Y
	}
	aj = 17036955
	ak = ag
Z:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	by = Fn4103(m, ak, aj, l)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
	goto g
Y:
	bw = Fn2627(m, ah, 20193232)
	a = m.M
	if bw != 0 {
		goto aa
	}
	ai = 17036996
ab:
	bx = *(*int32)(unsafe.Add(a, _consts[14]))
	aj = ai
	ak = bx
	goto Z
aa:
	ai = 17036955
	goto ab
X:
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if x == 0 {
		ao = 0
		C = ao
		D = ao
		goto h
	}
	ap = 1
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		C = x
		D = ap
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	C = x
	D = ap
	goto h
R:
	s = b + 56
	H = Fn12722(m, 8)
	a = m.M
	if H != 0 {
		goto ac
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn11406(m, r+4)
	a = m.M
	goto p
ac:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(H))) = 19765396
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aw)
	goto U
B:
	Fn8670(m, bO, n+8)
	a = m.M
	goto m
r:
	Fn2144(m, g)
	a = m.M
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(U))) = 19582740
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	cE = *(*int32)(unsafe.Add(a, _consts[85]))
	if Z < cE {
		goto ae
	}
	Fn8601(m, c)
	a = m.M
s:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[85]))
	if cF < cG {
		goto t
	}
	Fn8601(m, g)
	a = m.M
	goto a
D:
	if c == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
E:
	U = Fn12723(m, 8)
	a = m.M
	if U != 0 {
		goto ad
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	db = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[85]))
	if cB < cC {
		goto af
	}
	Fn8601(m, g)
	a = m.M
	goto a
C:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = co + 88
	Q = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cn
	if Q == 0 {
		goto ag
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cq = *(*int32)(unsafe.Add(a, _consts[84]))
	if cq == 2 {
		goto ah
	}
	cr = 0
	cs = m.G0
	u = cs - 16
	m.G0 = u
	a2 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = cr
	a3 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 143
	ct = *(*int32)(unsafe.Add(a, _consts[84]))
	if ct != 2 {
		goto ai
	}
	Fn4273(m, a3)
	a = m.M
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = a2
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if cv == cu {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = u + 16
ah:
	cw = *(*int32)(unsafe.Add(a, _consts[87]))
	if cp == cw {
		goto P
	}
	R = b + 96
	a4 = 0
	cx = m.G0
	a5 = 48
	f = cx - a5
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(a4)
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cy)
	Fn11411(m, f+36, f+47)
	a = m.M
	c3 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = c6
	m.G0 = f + a5
aj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	T = b + 96
	c7 = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	if c == 0 {
		goto a
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[85]))
	if cz < cA {
		goto ak
	}
	Fn8601(m, c)
	a = m.M
	goto a
e:
	bY = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bY != 20225472 {
		goto al
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if aB != -1 {
		aK = aB
		goto v
	}
al:
	aC = Fn2165(m, z)
	a = m.M
	if aC != -1 {
		aK = aC
		goto v
	}
	t = Fn4125(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	if bZ == aD {
		goto am
	}
	Fn4105(m, t)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	L = -1
	goto n
v:
	b3 = Fn1781(m, k, z, aK, o+12)
	a = m.M
	if b3 != -3 {
		goto an
	}
	J = 0
	K = -1
j:
	*(*int32)(unsafe.Add(a, uint32(X))) = J
	L = K
	goto n
am:
	aE = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aE != 20193232 {
		goto ao
	}
	aG = 17036955
	aH = aD
ap:
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	b2 = Fn4103(m, aH, aG, o)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
	goto i
ao:
	b0 = Fn2627(m, aE, 20193232)
	a = m.M
	if b0 != 0 {
		goto aq
	}
	aF = 17036996
ar:
	b1 = *(*int32)(unsafe.Add(a, _consts[14]))
	aG = aF
	aH = b1
	goto ap
aq:
	aF = 17036955
	goto ar
an:
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if A == 0 {
		aL = 0
		J = aL
		K = aL
		goto j
	}
	aM = 1
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		J = A
		K = aM
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	J = A
	K = aM
	goto j
G:
	Fn8670(m, b6, p+8)
	a = m.M
	goto o
as:
	Fn8570(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(cl)
	aU = 0
	goto K
I:
	ck = 512
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ck)
	goto c
H:
	O = Fn4125(m)
	a = m.M
	if O == 0 {
		goto at
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ch = *(*int32)(unsafe.Add(a, _consts[84]))
	if ch == 2 {
		goto au
	}
	Fn8564(m, d+95)
	a = m.M
au:
	ci = *(*int32)(unsafe.Add(a, _consts[87]))
	if cg == ci {
		goto as
	}
	Fn8565(m, d+56, O)
	a = m.M
av:
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cj)
	P = d + 56
	cZ = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = c2
	goto c
at:
	Fn8566(m, d+56)
	a = m.M
	goto av
M:
	a0 = aY
	goto N
ag:
	v = b + 96
	S = Fn12722(m, 8)
	a = m.M
	if S != 0 {
		goto aw
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11406(m, u+4)
	a = m.M
	goto u
aw:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(S))) = 19765396
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a6)
	goto aj
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba == 0 {
		goto r
	}
	goto a
t:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto a
	}
	goto r
ae:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
	goto s
}
func Fn10045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, aL, b, aM, aN, R, aO, aP, l, S, T, aQ, aR, aS, aT, K int32
	var i, L, U, aU, e, aV, V, z, aW, aX, aY, A, q, t, aZ, r int32
	var a0, u, a1, a2, a3, W, a4, a5, n, X, Y, a6, a7, a8, a9, N int32
	var j, Z, ba, f, bb, aa, B, bc, bd, be, C, s, v, bf, o, bg int32
	var w, O, ab, ac, bh, bi, bj, bk, ad, bl, bm, p, ae, af, bn, bo int32
	var bp, bq, ag, g, ah, ai, br, c, aj, D, bs, E, bt, bu, bv, bw int32
	var F, bx, by, ak, al, am, bz, P, h, bA, an, bB, d, ao, G, bC int32
	var H, bD, bE, bF, bG, I, bH, bI, ap, aq, ar, bJ, bK, J, k, as int32
	var at, au, av, aw, ax, ay, x, az, aA, aB, aC, y, aD, aE, aF int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, Q, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, aG, aH, aI, aJ int64
	_, _, _ = aK, a1, bi
	aK = 0
	aL = m.G0
	b = aL - 208
	m.G0 = b
	bL = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bL
	aM = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if aM == 2 {
		K = 20508996
		goto p
	}
	aN = 20508992
	R = b + 120
	aO = 0
	aP = m.G0
	l = aP - 32
	m.G0 = l
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aO
	T = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = S
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aQ
	bM = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bM
	aR = *(*int32)(unsafe.Add(a, _consts[108]))
	if aR != 2 {
		goto q
	}
	Fn4273(m, T)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = S
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aT == aS {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = l + 32
	K = 20508996
p:
	i = b + 160
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = 0
	aU = m.G0
	e = aU - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	V = Fn1799(m, L, aV, e+8)
	a = m.M
	if V < U {
		goto r
	}
	if V != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(e+4)
	Fn9433(m, b+168, 16780778, e+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
a:
	m.G0 = e + 64
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aZ != 1 {
		goto t
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 208
	return
q:
	Fn8670(m, aN, l+8)
	a = m.M
	goto g
u:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if t < 1073741824 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	goto a
r:
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aX = *(*int32)(unsafe.Add(a, _consts[84]))
	if aX == 2 {
		goto x
	}
	Fn8564(m, e+63)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, _consts[87]))
	if aW == aY {
		goto u
	}
	Fn8565(m, e+24, z)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	A = e + 24
	bN = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bQ
	goto a
w:
	Fn8566(m, e+24)
	a = m.M
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
	if t == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if t != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
	goto a
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9804(m, b+160, b+24, l2, l3)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a0 != 1 {
		goto z
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
h:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto b
	}
A:
	Fn2144(m, r)
	a = m.M
	goto b
z:
	u = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	a1 = 0
	bZ = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bZ
	a2 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if a2 == 2 {
		N = 20509012
		goto B
	}
	a3 = 20509008
	W = b + 120
	a4 = 0
	a5 = m.G0
	n = a5 - 32
	m.G0 = n
	X = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = a4
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = X
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a6
	b0 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = b0
	a7 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a7 != 2 {
		goto C
	}
	Fn4273(m, Y)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = X
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if a9 == a8 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = n + 32
	N = 20509012
B:
	j = b + 160
	Z = 0
	ba = m.G0
	f = ba - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	aa = Fn1799(m, L, bb, f+8)
	a = m.M
	if aa < Z {
		goto D
	}
	if aa != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(f+4)
	Fn9433(m, b+168, 16780778, f+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
c:
	m.G0 = f + 64
	bf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bf != 1 {
		goto F
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + -1
	if aC != 1 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Fn9752(m, y+8)
	a = m.M
	if y == -1 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aD + -1
	if aD != 1 {
		goto j
	}
	Fn12725(m, y)
	a = m.M
j:
	goto h
C:
	Fn8670(m, a3, n+8)
	a = m.M
	goto i
G:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if v < 1073741824 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	goto c
D:
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto I
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bd = *(*int32)(unsafe.Add(a, _consts[84]))
	if bd == 2 {
		goto J
	}
	Fn8564(m, f+63)
	a = m.M
J:
	be = *(*int32)(unsafe.Add(a, _consts[87]))
	if bc == be {
		goto G
	}
	Fn8565(m, f+24, B)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	C = f + 24
	b1 = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b4
	goto c
I:
	Fn8566(m, f+24)
	a = m.M
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
	if v == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, s)
	a = m.M
	goto c
F:
	o = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn9804(m, b+160, b+32, l2, l3)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bg != 1 {
		goto L
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
k:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
	goto f
L:
	w = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	O = 8
	Fn9805(m, b+16, u+O)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	Fn9805(m, b+O, w+O)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	Q = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q | base.I64_extend_i32_u(int32(19607860))
	Fn8591(m, b+120, 16968116, b+160)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = 0
	cf = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cf
	bj = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if bj == 2 {
		ag = 20506260
		goto M
	}
	bk = 20506256
	ad = b + 160
	bl = 0
	bm = m.G0
	p = bm - 32
	m.G0 = p
	ae = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bl
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ae
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bn
	cg = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cg
	bo = *(*int32)(unsafe.Add(a, _consts[112]))
	if bo != 2 {
		goto N
	}
	Fn4273(m, af)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ae
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bq == bp {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = p + 32
	ag = 20506260
M:
	g = b + 160
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = 0
	br = m.G0
	c = br - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ai
	aj = Fn1799(m, L, ah, c+44)
	a = m.M
	if aj < ai {
		goto O
	}
	if aj == 0 {
		goto P
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, D)
	a = m.M
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bs == 0 {
		goto Q
	}
	ch = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ck
	ak = 1
R:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	if am != 0 {
		goto d
	}
	Fn2144(m, D)
	a = m.M
d:
	m.G0 = c + 96
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if bz != 1 {
		goto S
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
T:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+54)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+62)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+70)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if ab != 0 {
		Fn12726(m, ac)
		a = m.M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + -1
	if ay != 1 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+36)))
	Fn9752(m, x+8)
	a = m.M
	if x == -1 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = az + -1
	if az != 1 {
		goto m
	}
	Fn12725(m, x)
	a = m.M
m:
	goto k
N:
	Fn8670(m, bk, p+8)
	a = m.M
	goto l
U:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(by)
	ak = 0
	goto R
P:
	bx = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bx)
	goto d
O:
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		goto V
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bu = *(*int32)(unsafe.Add(a, _consts[84]))
	if bu == 2 {
		goto W
	}
	Fn8564(m, c+95)
	a = m.M
W:
	bv = *(*int32)(unsafe.Add(a, _consts[87]))
	if bt == bv {
		goto U
	}
	Fn8565(m, c+56, E)
	a = m.M
X:
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bw)
	F = c + 56
	cl = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = co
	goto d
V:
	Fn8566(m, c+56)
	a = m.M
	goto X
S:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if l2 == 0 {
		J = P
		goto n
	}
	if P&255 != 2 {
		J = P
		goto n
	}
	h = b + 120
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = 0
	bB = m.G0
	d = bB - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = an
	ao = Fn1799(m, bA, ah, d+44)
	a = m.M
	if ao < an {
		goto Y
	}
	if ao == 0 {
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, G)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bC == 0 {
		goto aa
	}
	ct = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cw
	ap = 1
ab:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	if ar != 0 {
		goto e
	}
	Fn2144(m, G)
	a = m.M
e:
	m.G0 = d + 96
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if bJ != 0 {
		goto T
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	J = bK
n:
	k = Fn12723(m, 112)
	a = m.M
	if k == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 57
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	if J&255 == 2 {
		goto ad
	}
	at = J
ae:
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto o
	}
	Fn2144(m, o)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto b
	}
	goto A
af:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bI)
	ap = 0
	goto ab
Z:
	bH = 512
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bH)
	goto e
Y:
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto ag
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bE = *(*int32)(unsafe.Add(a, _consts[84]))
	if bE == 2 {
		goto ah
	}
	Fn8564(m, d+95)
	a = m.M
ah:
	bF = *(*int32)(unsafe.Add(a, _consts[87]))
	if bD == bF {
		goto af
	}
	Fn8565(m, d+56, H)
	a = m.M
ai:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bG)
	I = d + 56
	cx = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cA
	goto e
ag:
	Fn8566(m, d+56)
	a = m.M
	goto ai
ac:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	at = as
	goto ae
}
func Fn10255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, p, ap, aq, ar, as, h, q, D, at, E, F, G, H, I int32
	var J, au, r, s, K, L, N, av, aw, ax, ay, O, t, az, aA, u int32
	var P, v, w, aB, Q, R, aC, aD, aE, aF, x, S, aG, aH, T, c int32
	var aI, aJ, U, d, V, aK, aL, W, aM, aN, aO, aP, X, Y, Z, y int32
	var z, aQ, aa, i, j, k, ab, ac, ad, ae, aR, A, af, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, g, B, l, a0, a1, ag, n, ah, ai, a2, e int32
	var a3, a4, aj, a5, a6, a7, C, a8, f int32
	var a9, o, ba, bb, bc, bd, be, bf, bg, bh, ak, al, am, an int64
	_, _ = at, a5
	ao = m.G0
	b = ao - 400
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	if p <= -1 {
		goto l
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = p + 1
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aq == ap {
		goto m
	}
	ar = 0
	as = m.G0
	h = as - 16
	m.G0 = h
	q = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if q == 1 {
		goto n
	}
	D = q
o:
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(D)
	if q != 1 {
		goto b
	}
	at = 0
	E = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(E)
	if E == F {
		goto p
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[98]))
	if H == G {
		goto q
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[99]))
	au = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, _consts[100])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[98])) = I
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(I)
	r = G
r:
	s = *(*int32)(unsafe.Add(a, uint32(J+r)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	if L != 0 {
		goto g
	}
	Fn2144(m, s)
	a = m.M
g:
	N = r + 4
	if H<<2 != N {
		r = N
		goto r
	}
	if au == 0 {
		goto b
	}
	Fn12725(m, J)
	a = m.M
b:
	m.G0 = h + 16
m:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn8626(m, b+104, 19596364, l1, l2, l3, b+8, 2)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if a9 != 1 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g = aw
	B = ay
	l = ax
h:
	if B != 1 {
		goto t
	}
	if l != 0 {
		goto u
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = a1 + 88
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = g
	if n == a0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
a:
	aj = 0
v:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = a6 + -1
	m.G0 = b + 400
	return aj
w:
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 20102547
	Fn11408(m, b+368)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16963262, f+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a7 = m.G0
	C = a7 - 16
	m.G0 = C
	if p != -1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, C+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = ar
	goto o
q:
	av = 0
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(av)
	goto b
p:
	Fn10203(m, h+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == O {
		goto i
	}
	if t == 20198636 {
		goto i
	}
	Fn8690(m, b+104, t)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if az != 0 {
		goto y
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	u = aA
z:
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(u)
	P = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == P {
		w = P
		goto j
	}
	if v == 20198636 {
		w = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = b + 20
j:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+240)) = uint8(Q)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	R = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+286)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = o
	aC = 514
	*(*uint16)(unsafe.Add(a, uint32(b)+265)) = uint16(aC)
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(aB)
	aD = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+263)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+262)) = uint8(u)
	*(*uint16)(unsafe.Add(a, uint32(b)+260)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = w
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 104
	Fn10256(m, b+288, aE+8, o, 0, b+248)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aF == -1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn10243(m, b+32, x, 0, b+288, b+360, aG, aH)
	a = m.M
	T = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	i = T
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+276))
	k = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if k == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	if j == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto k
	}
	af = A << 3
	if af+A != -17 {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
		Fn12726(m, aS-af+-8)
		a = m.M
	}
k:
	if i == 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aj = aT
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = aX
	B = aZ
	l = aY
	goto h
y:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+390)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+382)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+374)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+366)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn8641(m, b+72, 19595868, 6, b+104)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = aW
	B = aU
	l = aV
	goto h
i:
	u = 2
	goto z
A:
	c = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c == 0 {
		goto C
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if aI == 3 {
		W = 20513232
		goto D
	}
	aJ = m.G0
	U = 16
	d = aJ - U
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19602532
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19601600
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	V = 4
	Fn8573(m, b+360, 20513192, 4601, 20102547, V, d+V)
	a = m.M
	m.G0 = d + U
	aK = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aK != 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+364))
	W = aL
D:
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	Fn8599(m, b+360, 20217688, aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aN != 1 {
		goto E
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[85]))
	if aO < aP {
		goto F
	}
	Fn8601(m, c)
	a = m.M
f:
	be = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	i = Z
	goto c
C:
	aQ = 0
	aa = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 20198636
	i = aQ
	goto c
E:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	i = y
	goto c
F:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
	goto f
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn8567(m, l, a3, a4)
	a = m.M
	goto a
t:
	a2 = m.G0
	e = a2 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16780778, e+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10256(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var j, b, f, g, c, k, d, e, h, l, n, o, i int32
	var p, q int64
	j = m.G0
	b = j - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < f {
		goto c
	}
	g = 44
d:
	switch g {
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
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	case 28:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 32:
		goto J
	case 33:
		goto K
	case 34:
		goto L
	case 35:
		goto M
	case 36:
		goto N
	case 37:
		goto O
	case 38:
		goto P
	case 39:
		goto Q
	case 40:
		goto R
	case 41:
		goto S
	case 42:
		goto T
	case 43:
		goto U
	case 44:
		goto V
	case 45:
		goto W
	case 46:
		goto X
	case 47:
		goto Y
	case 48:
		goto Z
	case 49:
		goto aa
	case 50:
		goto ab
	case 51:
		goto ac
	case 52:
		goto ad
	case 53:
		goto ae
	case 54:
		goto af
	case 55:
		goto ag
	case 56:
		goto ah
	case 57:
		goto ai
	case 58:
		goto aj
	case 59:
		goto ak
	case 60:
		goto al
	case 61:
		goto am
	case 62:
		goto an
	case 63:
		goto ao
	case 64:
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
a:
	m.G0 = b + 32
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 31
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)+4))
	if c == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = k
aq:
	if d == 0 {
		goto b
	}
	if d <= -1 {
		goto ar
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == d {
		goto as
	}
	h = e
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if e != d {
		d = e
		goto aq
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if l != 3 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10256(m, l0, n+8, p, q, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + -1
	if i != 1 {
		goto au
	}
	Fn9754(m, c)
	a = m.M
au:
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ad:
	Fn10258(m, l0, l1+4, l2, l3, l4)
	a = m.M
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
c:
	g = f + -3
	goto d
b:
	Fn8624(m, 19581608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8928(m, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	h = d + 1
	goto at
}
func Fn10259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, c, d, e, n, o, p, f, g, h, i, j, k int32
	var q, r int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	c = l
e:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto g
	}
	e = d
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if n != 3 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	Fn10256(m, l0, o+8, q, r, p)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32(g) < 2 {
		goto b
	}
	switch g + -2 {
	default:
	case 1:
		goto i
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8672(m, 19631636, 43, 19581608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = c + 1
	goto h
c:
	return
b:
	if b == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + -1
	if k != 1 {
		goto d
	}
	Fn12725(m, b)
	a = m.M
d:
	goto c
i:
	h = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	if j != 1 {
		goto b
	}
	Fn9750(m, h)
	a = m.M
	goto b
}
func Fn10406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, aP, aQ, l, k, q, r, f, B, n, Y int32
	var aR, s, e, Z, aa, C, ab, aS, aT, o, aU, D, ac, E, aV, aW int32
	var g, F, ad, aX, ae, G, af, aY, aZ, a0, a1, a2, ag, t, a3, H int32
	var a4, a5, h, I, ah, a6, ai, J, a7, a8, a9, ba, bb, d, aj, u int32
	var bc, K, bd, ak, al, be, v, bf, bg, bh, c, am, an, bi, bj, ao int32
	var p, bk, w, bl, i, L, ap, N, aq, bm, ar, O, P, bn, bo, bp int32
	var bq, br, Q, as, bs, R, S, at, au, av, T, bt, j, U, aw, bu int32
	var ax, V, bv, bw, bx, by, bz, ay, x, az, y, aA, aB, aC, aD, aE int32
	var aF, aG, aH, W, X, bA, z, A, aI int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, aJ int64
	_ = a3
	aK = m.G0
	b = aK - 192
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l9)))
	aO = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l9)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l9)+24))
	l = b + 128
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = b + 176
	r = l7
	f = aO
	B = aP
	n = aQ
n:
	Y = n + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+24)) = Y
	aR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aR != -1 {
		o = B
		goto f
	}
	s = B + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+20)) = s
	if uint32(aM) <= uint32(f) {
		o = s
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(aL+16+f<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
o:
	aa = 1
	C = f + aa
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	ab = 8
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn10267(m, b+ab, aS+ab, b+4, l4)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aT + aa {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
s:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aI = r + 4
	if aI != l7+l8<<2 {
		r = aI
		f = z
		B = A
		n = Y
		goto n
	}
	goto e
c:
	bA = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bA == 0 {
		z = W
		A = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	if l12 != 0 {
		W = C
		X = s
		goto c
	}
	z = C
	A = s
	goto b
r:
	Fn9637(m, b+8)
	a = m.M
	goto d
t:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(p) <= uint32(bk-w) {
		goto v
	}
	bl = m.G0
	i = bl - 16
	m.G0 = i
	L = p + w
	if uint32(p) <= uint32(L) {
		goto w
	}
	ap = 0
	Fn8633(m, ap, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	u = b + 120
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l5)))
	if K != bd {
		goto x
	}
	Fn8791(m, l5)
	a = m.M
x:
	ak = 1
	al = K + ak
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = al
	be = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(be+K<<2))) = bc
	if l1 != ak {
		goto y
	}
	if uint32(l2) < uint32(al) {
		goto z
	}
y:
	*(*int32)(unsafe.Add(a, uint32(u))) = -1
A:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bi == -1 {
		goto d
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	goto s
f:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn10591(m, b+120, aU+8, 1, n, l4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ac != -1 {
		bB = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bB
		bC = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bC
		bD = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bD
		bE = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
		*(*int32)(unsafe.Add(a, uint32(l0))) = ac
		goto a
	}
	if D == 0 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l5)))
	if E != aV {
		goto h
	}
	aW = m.G0
	g = aW - 16
	m.G0 = g
	F = 4
	ad = *(*int32)(unsafe.Add(a, uint32(l5)))
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ae = ad << 1
	if uint32(F) < uint32(ae) {
		goto C
	}
	G = F
D:
	af = 4
	Fn11412(m, g+F, ad, aX, G, af, af)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aY != 1 {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aZ, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
F:
	t = Fn12723(m, 48)
	a = m.M
	if t == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(n)
	a3 = 0
	bF = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(l))) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = bJ
	H = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if H != a4 {
		goto i
	}
	a5 = m.G0
	h = a5 - 16
	m.G0 = h
	I = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l6)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ai = ah << 1
	if uint32(I) < uint32(ai) {
		goto G
	}
	J = I
H:
	Fn8635(m, h+I, ah, a6, J, 8, 72)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a7 != 1 {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, a8, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = E + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(a2+E<<2))) = D
	if l12 == 0 {
		z = f
		A = o
		goto b
	}
	W = f
	X = o
	goto c
C:
	G = ae
	goto D
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = a1
	m.G0 = g + 16
	goto h
i:
	bb = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	d = bb + H*72
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bP
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = H + aj
	if l12 != 0 {
		W = f
		X = o
		goto c
	}
	z = f
	A = o
	goto b
G:
	J = ai
	goto H
I:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = J
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ba
	m.G0 = h + 16
	goto i
z:
	v = Fn12722(m, 5)
	a = m.M
	if v == 0 {
		goto J
	}
	bf = 0
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	c = Fn12722(m, 72)
	a = m.M
	if c == bf {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
L:
	an = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l11
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l10
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967296
	goto A
K:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if bj != 0 {
		Fn12726(m, ao)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = aD
	goto d
k:
	as = 72
	bs = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aJ = base.I64_extend_i32_u(n)
	R = bs + Q*as
	S = ao
	at = Q
	au = p * as
M:
	base.MemoryCopy(m, b+120, S, int32(72))
	av = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if av == -1 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T != av {
		goto l
	}
	bt = m.G0
	j = bt - 16
	m.G0 = j
	U = 4
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ax = aw << 1
	if uint32(U) < uint32(ax) {
		goto O
	}
	V = U
P:
	Fn8635(m, j+U, aw, bu, V, 8, 16)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bv != 1 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bw, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if p == 0 {
		aD = w
		goto j
	}
	Q = w
	goto k
R:
	br = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Q = br
	goto k
w:
	N = 4
	aq = *(*int32)(unsafe.Add(a, uint32(l6)))
	bm = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ar = aq << 1
	if uint32(L) < uint32(ar) {
		goto S
	}
	O = L
T:
	if uint32(O) < uint32(N) {
		goto U
	}
	P = O
V:
	Fn8635(m, i+N, aq, bm, P, 8, 72)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bn != 1 {
		goto W
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bo, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	O = ar
	goto T
U:
	P = N
	goto V
W:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = P
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bq
	m.G0 = i + 16
	goto R
X:
	aD = aB
	goto j
m:
	y = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = az
	aA = b + 48
	base.MemoryCopy(m, aA, b+120, y)
	base.MemoryCopy(m, R, aA, y)
	aB = at + 1
	aC = au + -72
	if aC != 0 {
		R = R + y
		S = S + y
		at = aB
		au = aC
		goto M
	}
	goto X
N:
	x = Fn12723(m, 48)
	a = m.M
	if x == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	az = 1
	goto m
l:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ay = bz + T<<4
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ay))) = 2
	az = T + 1
	goto m
O:
	V = ax
	goto P
Q:
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = by
	m.G0 = j + 16
	goto l
}
func Fn10410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aL, b, aM, aN, aO, k, j, p, q, l, x, n, W, y, X, Y int32
	var Z, z, aP, e, aa, aQ, aR, aS, A, ab, B, aT, aU, f, C, ac int32
	var aV, ad, D, ae, aW, aX, aY, aZ, a0, af, r, a1, E, a2, a3, g int32
	var F, ag, a4, ah, G, a5, a6, a7, a8, a9, d, ai, s, ba, H, bb int32
	var aj, ak, bc, t, bd, be, bf, c, al, am, bg, bh, an, o, bi, u int32
	var bj, h, I, ao, J, ap, bk, aq, K, L, bl, bm, bn, bo, bp, N int32
	var ar, bq, O, P, as, at, au, Q, br, i, R, av, bs, aw, S, bt int32
	var bu, bv, bw, bx, ax, v, ay, w, az, aA, aB, aC, aD, aE, aF, aG int32
	var T, aH, aI, by, U, V, aJ int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, aK int64
	_ = a1
	aL = m.G0
	b = aL - 192
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	k = b + 128
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = b + 176
	q = l7
	l = aM
	x = aN
	n = aO
m:
	W = n + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = W
	if x == 0 {
		goto n
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = y
	X = l + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l9)))
	if uint32(X) < uint32(Y) {
		goto o
	}
	Z = Y
p:
	z = X - Z
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = z
	aP = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	e = *(*int32)(unsafe.Add(a, uint32(aP+l<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	aa = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn10267(m, b+aa, aQ+aa, b+4, l4)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aR + 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 3:
		goto s
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
t:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	m.G0 = b + 192
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aJ = q + 4
	if aJ != l7+l8<<2 {
		q = aJ
		l = U
		x = V
		n = W
		goto m
	}
	goto u
d:
	by = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if by == 0 {
		U = aH
		V = aI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	T = 0
	if l12 == T {
		U = l
		V = T
		goto b
	}
	aH = l
	aI = T
	goto d
c:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	if l12 != 0 {
		aH = z
		aI = y
		goto d
	}
	U = z
	V = y
	goto b
s:
	Fn9637(m, b+8)
	a = m.M
	goto c
v:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(o) <= uint32(bi-u) {
		goto x
	}
	bj = m.G0
	h = bj - 16
	m.G0 = h
	I = o + u
	if uint32(o) <= uint32(I) {
		goto y
	}
	ao = 0
	Fn8633(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	s = b + 120
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l5)))
	if H != bb {
		goto z
	}
	Fn8791(m, l5)
	a = m.M
z:
	aj = 1
	ak = H + aj
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(bc+H<<2))) = ba
	if l1 != aj {
		goto A
	}
	if uint32(l2) < uint32(ak) {
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
C:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == -1 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto t
n:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn10591(m, b+120, aS+8, 1, n, l4)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab == -1 {
		goto D
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
o:
	Z = 0
	goto p
D:
	if A == 0 {
		goto E
	}
	B = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != aT {
		goto g
	}
	aU = m.G0
	f = aU - 16
	m.G0 = f
	C = 4
	ac = *(*int32)(unsafe.Add(a, uint32(l5)))
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ad = ac << 1
	if uint32(C) < uint32(ad) {
		goto F
	}
	D = C
G:
	ae = 4
	Fn11412(m, f+C, ac, aV, D, ae, ae)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aW != 1 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
I:
	r = Fn12723(m, 48)
	a = m.M
	if r == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(n)
	a1 = 0
	bD = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(k))) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bH
	E = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if E != a2 {
		goto h
	}
	a3 = m.G0
	g = a3 - 16
	m.G0 = g
	F = 4
	ag = *(*int32)(unsafe.Add(a, uint32(l6)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ah = ag << 1
	if uint32(F) < uint32(ah) {
		goto J
	}
	G = F
K:
	Fn8635(m, g+F, ag, a4, G, 8, 72)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a5 != 1 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, a6, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = B + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(a0+B<<2))) = A
	goto e
F:
	D = ad
	goto G
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aZ
	m.G0 = f + 16
	goto g
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	d = a9 + E*72
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bN
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = E + ai
	goto e
J:
	G = ah
	goto K
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = G
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a8
	m.G0 = g + 16
	goto h
B:
	t = Fn12722(m, 5)
	a = m.M
	if t == 0 {
		goto M
	}
	bd = 0
	be = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	c = Fn12722(m, 72)
	a = m.M
	if c == bd {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
O:
	am = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l11
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l10
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967296
	goto C
N:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if bh != 0 {
		Fn12726(m, an)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = aC
	goto c
j:
	ar = 72
	bq = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aK = base.I64_extend_i32_u(n)
	O = bq + N*ar
	P = an
	as = N
	at = o * ar
P:
	base.MemoryCopy(m, b+120, P, int32(72))
	au = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if au == -1 {
		goto Q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Q != au {
		goto k
	}
	br = m.G0
	i = br - 16
	m.G0 = i
	R = 4
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aw = av << 1
	if uint32(R) < uint32(aw) {
		goto R
	}
	S = R
S:
	Fn8635(m, i+R, av, bs, S, 8, 16)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bt != 1 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bu, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if o == 0 {
		aC = u
		goto i
	}
	N = u
	goto j
U:
	bp = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	N = bp
	goto j
y:
	J = 4
	ap = *(*int32)(unsafe.Add(a, uint32(l6)))
	bk = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aq = ap << 1
	if uint32(I) < uint32(aq) {
		goto V
	}
	K = I
W:
	if uint32(K) < uint32(J) {
		goto X
	}
	L = K
Y:
	Fn8635(m, h+J, ap, bk, L, 8, 72)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bl != 1 {
		goto Z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	K = aq
	goto W
X:
	L = J
	goto Y
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = L
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bo
	m.G0 = h + 16
	goto U
aa:
	aC = aA
	goto i
l:
	w = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ay
	az = b + 48
	base.MemoryCopy(m, az, b+120, w)
	base.MemoryCopy(m, O, az, w)
	aA = as + 1
	aB = at + -72
	if aB != 0 {
		O = O + w
		P = P + w
		as = aA
		at = aB
		goto P
	}
	goto aa
Q:
	v = Fn12723(m, 48)
	a = m.M
	if v == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	ay = 1
	goto l
k:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ax = bx + Q<<4
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ax))) = 2
	ay = Q + 1
	goto l
R:
	S = aw
	goto S
T:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bw
	m.G0 = i + 16
	goto k
}
func Fn10441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, b, j, K, h, L, aJ, aK, N, aL, aM, aN, aO, aP, O, P int32
	var Q, R, B, S, aQ, T, aR, aS, u, aT, aU, U, v, aV, aW, aX int32
	var aY, l, V, W, aZ, a0, a1, a2, w, X, a3, Y, c, a4, n, x int32
	var Z, a5, a6, aa, ab, d, ac, a7, f, a8, g, a9, ad, ba, bb, bc int32
	var ae, af, bd, be, C, bf, D, ag, p, ah, ai, bg, bh, bi, bj, bk int32
	var bl, bm, aj, ak, bn, bo, al, bp, i, am, E, bq, an, F, G, br int32
	var y, bs, ao, bt, q, ap, aq, r, z, ar, as, at, H, au, bu, bv int32
	var av, aw, bw, s, bx, by, bz, bA, bB, k, A, ax, ay, az, aA, bC int32
	var e, t, bD, bE, aB, bF, o, I, aC, bG, bH, bI, aD, aE, aF, aG int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, J, aH, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	_, _ = bD, bE
	aI = m.G0
	b = aI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	Fn10267(m, b+72, l4, b+4, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == -1 {
		goto r
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
s:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	if aG != 0 {
		goto a
	}
t:
	Fn2144(m, l2)
	a = m.M
a:
	m.G0 = b + 128
	return
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if L == 20213584 {
		goto u
	}
	aJ = Fn2627(m, L, 20213584)
	a = m.M
	if aJ == 0 {
		goto v
	}
u:
	aK = Fn2470(m, h, j)
	a = m.M
	u = aK
i:
	if u != -1 {
		goto w
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	U = aU + 88
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	if v == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, _consts[84]))
	if aW == 2 {
		goto y
	}
	aX = 0
	aY = m.G0
	l = aY - 16
	m.G0 = l
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aX
	W = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 127
	aZ = *(*int32)(unsafe.Add(a, _consts[84]))
	if aZ != 2 {
		goto z
	}
	Fn4273(m, W)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = V
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if a1 == a0 {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = l + 16
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[87]))
	if aV == a2 {
		goto A
	}
	w = b + 80
	X = 0
	a3 = m.G0
	Y = 48
	c = a3 - Y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(X)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a4)
	Fn11411(m, c+36, c+47)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bQ
	m.G0 = c + Y
	bR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
B:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
w:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a5 < a6 {
		goto C
	}
	Fn8601(m, j)
	a = m.M
d:
	if u != -1 {
		goto D
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b2
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
E:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if a7 == 3 {
		goto F
	}
	f = b + 40
	a8 = m.G0
	g = a8 - 16
	m.G0 = g
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ad)
	if a9 != ad {
		goto k
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ba
	bc = Fn4272(m)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ae)
	if ae == af {
		goto G
	}
	Fn4273(m, bc)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = bb
	be = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if be == bd {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if J == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	C = *(*int32)(unsafe.Add(a, _consts[121]))
	if 2 < uint32(C) {
		goto I
	}
	bf = Fn11390(m, C)
	a = m.M
	p = bf
J:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + -1
	aH = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if ah != 1 {
		goto K
	}
	Fn11391(m, p)
	a = m.M
K:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aH
	if J == aH {
		goto L
	}
H:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ai)
	bg = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ai
	bh = Fn4272(m)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bi == 3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	Fn11404(m, b+68, g+8)
	a = m.M
M:
	Fn4273(m, bh)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = bg
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bk == bj {
		goto N
	}
	Fn8563(m)
	a = m.M
N:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bl != 1 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bm != 0 {
		goto l
	}
	m.G0 = g + 16
	al = b + 64
O:
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	i = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
P:
	E = 0
	if i == E {
		k = E
		goto b
	}
	if d == 0 {
		k = E
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bq+84)))
	if an&67108864 == 0 {
		goto Q
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	br = Fn3721(m, G, 2)
	a = m.M
	if br == F {
		goto R
	}
	y = G + 88
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	bt = *(*int32)(unsafe.Add(a, _consts[122]))
	q = Fn3052(m, 16924155)
	a = m.M
	if q == ao {
		goto e
	}
	Fn4107(m, G, bt, q)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	r = 0
	Fn4119(m, 16924106, r)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if z == r {
		k = r
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		k = r
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		k = r
		goto b
	}
	Fn2144(m, z)
	a = m.M
	A = 0
f:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto m
	}
	Fn2144(m, i)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	if A != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ca
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bC
	goto s
T:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if N == 20214160 {
		goto U
	}
	aL = Fn2627(m, N, 20214160)
	a = m.M
	if aL == 0 {
		goto p
	}
U:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM != 1 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aN != 20214160 {
		goto g
	}
	aO = Fn4225(m, h)
	a = m.M
	if aO != 0 {
		goto g
	}
	aP = Fn4225(m, j)
	a = m.M
	if aP == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	B = h + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = B
	S = h + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | aQ&3
	T = O + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = B
g:
	aS = Fn2470(m, h, j)
	a = m.M
	u = aS
	goto i
p:
	Fn4147(m, 16960608, 3121)
	a = m.M
	u = -1
	goto i
x:
	n = b + 40
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto V
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11406(m, l+4)
	a = m.M
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Z)
	goto B
C:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
	goto d
F:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bn != 1 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bo != 0 {
		goto o
	}
	al = b + 64
	goto O
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	if ak != 0 {
		goto a
	}
	goto t
l:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11405(m, g, g+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10203(m, g+8, 17063712, 20103702, 20103736)
	a = m.M
	goto q
I:
	D = C + -8
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
	if ag <= -1 {
		goto q
	}
	p = D
	goto J
b:
	A = k
	goto f
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if bw&64 != 0 {
		goto W
	}
	s = i
X:
	bx = *(*int32)(unsafe.Add(a, uint32(s+4)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+84)))
	if -1 < by {
		goto c
	}
	if -1 < an {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if bz&1073741824 == 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if bA&64 == 0 {
		goto c
	}
	bB = Fn2627(m, s, d)
	a = m.M
	A = bB
	goto f
R:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at < 1 {
		k = F
		goto b
	}
	H = d + 16
	au = at
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	bv = Fn4118(m, i, bu)
	a = m.M
	if bv != 0 {
		goto Z
	}
	av = au + -1
	if av == 0 {
		k = F
		goto b
	}
	H = H + 4
	au = av
	goto Y
Z:
	A = 1
	goto f
c:
	k = base.B2i32(s == d)
	goto b
W:
	s = aw
	goto X
S:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto T
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < 1073741824 {
		goto aa
	}
	bD = 0
	cb = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	cd = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	aB = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	cl = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cq
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bF == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if aC == 0 {
		goto ac
	}
	m.T0[aC].(func(*base.Module, int32))(m, I)
	a = m.M
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bG == 0 {
		goto a
	}
	Fn12726(m, I)
	a = m.M
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t + 1
	bE = 0
	cg = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	if t == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if t != 0 {
		goto h
	}
	Fn2144(m, l2)
	a = m.M
	goto h
ab:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[85]))
	if !(bH < bI) {
		Fn8601(m, o)
		a = m.M
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
}
func Fn10670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, b, U, l, au, c, av, aw, ax, F, G, ay, az, aA, d, t int32
	var H, aB, V, aC, aD, W, I, aE, X, n, aF, aG, Y, aH, aI, aJ int32
	var aK, aL, u, J, aM, aN, v, aO, Z, o, K, e, w, L, aP, h int32
	var x, N, i, y, O, j, aQ, p, aR, aS, aa, aT, q, P, ab, r int32
	var f, z, Q, ac, ad, s, g, A, R, ae, af, ag, ah int32
	var ai, aU, S, aV, aj, aW, k, T, B, C, D, ak, E, al, am, an float64
	var ao, ap, aq, ar float64
	var aX, aY, aZ, a0, a1, a2, a3, a4, as, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj int64
	_, _ = aB, aP
	at = m.G0
	b = at - 48
	m.G0 = b
	U = 8
	l = b + U
	au = m.G0
	c = au - 64
	m.G0 = c
	Fn10200(m, c+U, l2, l3)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn10633(m, c+16, av, aw)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ax != 1 {
		goto r
	}
	Fn10201(m, c+36, l2, l3)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if F == -1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn10633(m, c+48, G, ay)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if az == 0 {
		goto s
	}
	if F == 0 {
		goto d
	}
	Fn12725(m, G)
	a = m.M
d:
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto t
	}
	if l3 == 0 {
		H = 1
		goto e
	}
	t = Fn12722(m, l3)
	a = m.M
	if t == 0 {
		goto u
	}
	if l3 == 0 {
		H = t
		goto e
	}
	base.MemoryCopy(m, t, l2, l3)
	H = t
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	aB = 0
	aX = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967296
v:
	m.G0 = c + 64
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == -1 {
		goto w
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
b:
	m.G0 = b + 48
	return
u:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto v
r:
	aU = *(*float64)(unsafe.Add(a, uint32(c)+24))
	S = aU
	goto c
s:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if F == 0 {
		S = ai
		goto c
	}
	Fn12725(m, G)
	a = m.M
	S = ai
	goto c
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch aE {
	default:
	case 1:
		goto x
	case 2:
		X = W
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if I&1 == 0 {
		k = aj
		goto y
	}
	aW = *(*float64)(unsafe.Add(a, uint32(n)+8))
	k = aW
y:
	if uint64(base.I64_reinterpret_f64(k)<<1) < 18437736874454810624 {
		goto z
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if aF&1 == 0 {
		goto A
	}
z:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG == 0 {
		goto B
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	B = base.F64_div(k, T)
	as = base.I64_reinterpret_f64(B)
	Y = base.I32_wrap_i64(int64(uint64(as)>>52)) & 2047
	if 1074 < uint32(Y) {
		am = B
		goto h
	}
	if 1021 < uint32(Y) {
		goto C
	}
	an = base.F64_mul(B, float64(0))
D:
	if base.F64_gt(base.F64_abs(base.F64_sub(k, base.F64_mul(T, an))), float64(1e-09)) != 0 {
		goto E
	}
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aH == 0 {
		goto F
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_le(k, ao) == 0 {
		goto G
	}
F:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aI == 0 {
		goto H
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	if base.F64_lt(k, ap) == 0 {
		goto I
	}
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aJ == 0 {
		goto J
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.F64_ge(k, aq) == 0 {
		goto K
	}
J:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aK == 0 {
		goto L
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_gt(k, ar) == 0 {
		goto M
	}
L:
	if I&1 != 0 {
		af = n
		goto i
	}
	aL = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	if J == aL {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))) = aN + -1
	o = J
j:
	Fn2197(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = aj
	K = o
O:
	if K != 0 {
		af = K
		goto i
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(X)
	goto g
x:
	if W&255 != 0 {
		goto g
	}
	X = 0
	goto f
a:
	if I == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
P:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	goto b
M:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483646
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483629
	s = b + 8
	g = Fn12722(m, 72)
	a = m.M
	if g == ad {
		goto X
	}
	if l3 == 0 {
		R = 1
		goto k
	}
	A = Fn12722(m, l3)
	a = m.M
	if A == 0 {
		goto Y
	}
	if l3 == 0 {
		R = A
		goto k
	}
	base.MemoryCopy(m, A, l2, l3)
	R = A
k:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	bf = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
K:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483646
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483628
	r = b + 8
	f = Fn12722(m, 72)
	a = m.M
	if f == ab {
		goto Z
	}
	if l3 == 0 {
		Q = 1
		goto l
	}
	z = Fn12722(m, l3)
	a = m.M
	if z == 0 {
		goto aa
	}
	if l3 == 0 {
		Q = z
		goto l
	}
	base.MemoryCopy(m, z, l2, l3)
	Q = z
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	ba = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
I:
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto Q
	}
	if l3 == 0 {
		P = 1
		goto m
	}
	aQ = m.G0
	p = aQ - 16
	m.G0 = p
	if 1 <= uint32(l3) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aR = Fn12730(m, p+12, 4, l3)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aR != 0 {
		goto ac
	}
	aa = aS
ad:
	q = aa
ae:
	m.G0 = p + 16
	if q == 0 {
		goto P
	}
	if l3 == 0 {
		P = q
		goto m
	}
	base.MemoryCopy(m, q, l2, l3)
	P = q
m:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
G:
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto S
	}
	if l3 == 0 {
		O = 1
		goto n
	}
	y = Fn12723(m, l3)
	a = m.M
	if y == 0 {
		goto R
	}
	if l3 == 0 {
		O = y
		goto n
	}
	base.MemoryCopy(m, y, l2, l3)
	O = y
n:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
E:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto U
	}
	if l3 == 0 {
		N = 1
		goto o
	}
	x = Fn12723(m, l3)
	a = m.M
	if x == 0 {
		goto T
	}
	if l3 == 0 {
		N = x
		goto o
	}
	base.MemoryCopy(m, x, l2, l3)
	N = x
o:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
A:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto W
	}
	if l3 == 0 {
		L = 1
		goto p
	}
	w = Fn12723(m, l3)
	a = m.M
	if w == 0 {
		goto V
	}
	if l3 == 0 {
		L = w
		goto p
	}
	base.MemoryCopy(m, w, l2, l3)
	L = w
p:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aP = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = a9
	goto a
h:
	an = am
	goto D
C:
	C = base.F64_abs(B)
	D = base.F64_sub(base.F64_add(base.F64_add(C, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), C)
	if base.F64_gt(D, float64(0.5)) == 0 {
		goto af
	}
	E = base.F64_add(base.F64_add(C, D), float64(-1))
q:
	if as < 0 {
		goto ag
	}
	al = E
ah:
	am = al
	goto h
af:
	ak = base.F64_add(C, D)
	if base.F64_le(D, float64(-0.5)) == 0 {
		E = ak
		goto q
	}
	E = base.F64_add(ak, float64(1))
	goto q
ag:
	al = base.F64_neg(E)
	goto ah
N:
	v = Fn2372(m, 16)
	a = m.M
	if v == 0 {
		aO = Fn4137(m)
		a = m.M
		K = aO
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20182860
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < Z {
		o = v
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = Z + 1
	o = v
	goto j
ab:
	aT = Fn12722(m, l3)
	a = m.M
	q = aT
	goto ae
ac:
	aa = 0
	goto ad
aa:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, d, p, u, c, g, X, v, Y, k, a6, q, a7, a8, Z, aa int32
	var ab, l, ac, w, ad, n, a9, ba, bb, A, ae, af, ag, o, e, bc int32
	var r, B, C, ah, ai, aj, ak, al, D, E, am, an, F, ao, G, ap int32
	var H, I, aq, ar, bd, x, as, J, at, be, au, av, b, aw, K, L int32
	var ax, N, ay, az, aA, aB, aC, f, O, bf, aD, P, Q, aE, R, s int32
	var S, aF, T, aG, aH, bg, t, aI, bh, aJ, U, bi, bj, V, aK, bk int32
	var h, aL, aM, bl, y, bm, i, bn, j, bo int32
	var bp, bq, aN, br, W, bs, aO, aP, z, bt, aQ, bu, aR, aS, bv, aT int64
	var aU, aV, aW, aX, aY, aZ, bw, bx, a0, by, a1, a2, bz, a3, a4 int64
	_ = a7
	a5 = m.G0
	d = a5 - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = p + 1
	if u == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = c + 1
	X = int32(uint32(g) >> 3)
	if uint32(c) < 8 {
		goto g
	}
	v = X * 7
h:
	if uint32(u) <= uint32(int32(uint32(v)>>1)) {
		goto i
	}
	Y = v + 1
	if uint32(Y) < uint32(u) {
		goto j
	}
	k = Y
k:
	a6 = m.G0
	q = a6 - 16
	m.G0 = q
	if k != 0 {
		goto l
	}
	a7 = 0
	bp = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bq
m:
	m.G0 = q + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		y = o
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto n
	}
	br = *(*int64)(unsafe.Add(a, uint32(r)))
	B = 0
	C = r
	W = (br ^ -1) & -9187201950435737472
	ah = p
o:
	if W != 0 {
		E = B
		am = C
		z = W
		goto p
	}
	ai = B
	aj = C
q:
	ak = 8
	al = ai + ak
	D = aj + ak
	bs = *(*int64)(unsafe.Add(a, uint32(D)))
	aO = -9187201950435737472
	aP = bs & aO
	if aP == aO {
		ai = al
		aj = D
		goto q
	}
	E = al
	am = D
	z = aP ^ -9187201950435737472
p:
	an = int32(uint32(base.I32_wrap_i64(base.I64_ctz(z)))>>3) + E
	F = *(*int32)(unsafe.Add(a, uint32(r-an<<2+-4)))
	if uint32(l2) <= uint32(F) {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1+F*20)+8))
	G = ao & o
	bt = *(*int64)(unsafe.Add(a, uint32(e+G)))
	aQ = bt & -9187201950435737472
	if aQ != 0 {
		aq = G
		aS = aQ
		goto s
	}
	ap = G
	H = 8
t:
	I = (ap + H) & o
	bu = *(*int64)(unsafe.Add(a, uint32(e+I)))
	aR = bu & -9187201950435737472
	if aR == 0 {
		ap = I
		H = H + 8
		goto t
	}
	aq = I
	aS = aR
s:
	ar = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aS)))>>3) + aq) & o
	bd = int32(*(*int8)(unsafe.Add(a, uint32(e+ar))))
	if bd < 0 {
		x = ar
		goto u
	}
	bv = *(*int64)(unsafe.Add(a, uint32(e)))
	x = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bv&-9187201950435737472))) >> 3)
u:
	as = int32(uint32(ao) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e+(x+-8)&o+8))) = uint8(as)
	J = -1
	at = 2
	be = *(*int32)(unsafe.Add(a, uint32(r+(an^J)<<(uint(at)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+(x^J)<<(uint(at)%32)))) = be
	au = ah + J
	if au != 0 {
		B = E
		C = am
		W = (z + -1) & z
		ah = au
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bc - p
	av = -1
	if c == 0 {
		y = av
		goto b
	}
	Fn12726(m, r-(g<<2+4)&-8)
	a = m.M
	y = av
b:
	m.G0 = d + 16
	return y
f:
	bn = m.G0
	j = bn - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19643026
	bo = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bm = m.G0
	i = bm - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	a4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a4 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a4 | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19581456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if g == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = 0
	K = X + base.B2i32(g&7 != aw)
	if K == 1 {
		aB = aw
		goto v
	}
	L = 0
	ax = K & 1073741822
w:
	N = b + L
	aT = *(*int64)(unsafe.Add(a, uint32(N)))
	aU = -1
	aV = 7
	aW = 72340172838076673
	aX = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(N))) = int64(uint64(aT^aU)>>(uint(aV)%64))&aW + (aT | aX)
	ay = N + 8
	aY = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = int64(uint64(aY^aU)>>(uint(aV)%64))&aW + (aY | aX)
	az = L + 16
	aA = ax + -2
	if aA != 0 {
		L = az
		ax = aA
		goto w
	}
	if K&1 == 0 {
		goto x
	}
	aB = az
v:
	aC = b + aB
	aZ = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = int64(uint64(aZ^-1)>>7)&72340172838076673 + (aZ | 9187201950435737471)
x:
	if uint32(g) < 8 {
		goto y
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+g))) = bw
e:
	f = 0
z:
	O = b + f
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bf != 128 {
		goto c
	}
	aD = b - f<<2 + -4
	P = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(l2) <= uint32(P) {
		aK = P
		goto A
	}
	Q = b + (f^-1)<<2
	aE = P
B:
	R = *(*int32)(unsafe.Add(a, uint32(l1+aE*20)+8))
	s = R & c
	bx = *(*int64)(unsafe.Add(a, uint32(b+s)))
	a0 = bx & -9187201950435737472
	if a0 != 0 {
		aG = s
		a2 = a0
		goto C
	}
	S = 8
	aF = s
D:
	T = (aF + S) & c
	by = *(*int64)(unsafe.Add(a, uint32(b+T)))
	a1 = by & -9187201950435737472
	if a1 == 0 {
		S = S + 8
		aF = T
		goto D
	}
	aG = T
	a2 = a1
C:
	aH = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a2)))>>3) + aG) & c
	bg = int32(*(*int8)(unsafe.Add(a, uint32(b+aH))))
	if bg < 0 {
		t = aH
		goto E
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)))
	t = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bz&-9187201950435737472))) >> 3)
E:
	if uint32((t-s^(f-s))&c) < 8 {
		goto F
	}
	aI = b + t
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = int32(uint32(R) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b+(t+-8)&c+8))) = uint8(aJ)
	U = b + (t^-1)<<2
	if bh == 255 {
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bj
	*(*int32)(unsafe.Add(a, uint32(U))) = bi
	V = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(V) < uint32(l2) {
		aE = V
		goto B
	}
	aK = V
A:
	bk = m.G0
	h = bk - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aK
	a3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a3 | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a3 | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19581456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = c
	goto h
j:
	k = u
	goto k
l:
	if uint32(k) < 15 {
		goto H
	}
	if 536870911 < uint32(k) {
		goto I
	}
	a8 = base.I32_div_u_s(k<<3, int32(7))
	l = int32(1) << (uint(32-base.I32_clz(a8+-1)) % 32)
J:
	aN = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(aN)>>32)) != 0 {
		goto a
	}
	ac = base.I32_wrap_i64(aN)
	if 4294967288 < uint32(ac) {
		goto a
	}
	w = l + 8
	ad = (ac + 7) & -8
	n = w + ad
	if uint32(n) < uint32(w) {
		goto a
	}
	if 2147483640 < uint32(n) {
		goto a
	}
	if 7 < uint32(n) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	a9 = Fn12730(m, q+12, 8, n)
	a = m.M
	if a9 != 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = ba
M:
	if A != 0 {
		goto N
	}
L:
	Fn8571(m, 8, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ae = A + ad
	if w == 0 {
		goto O
	}
	base.MemoryFill(m, ae, int32(255), w)
O:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	af = l + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if uint32(l) < 9 {
		goto P
	}
	ag = int32(uint32(l)>>3) * 7
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	goto m
I:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Z = 4
	aa = 8
	if uint32(k) < uint32(Z) {
		goto R
	}
	ab = k&aa + aa
S:
	l = ab
	goto J
R:
	ab = Z
	goto S
a:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bb = Fn12722(m, n)
	a = m.M
	A = bb
	goto M
P:
	ag = af
	goto Q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v - p
	y = -1
	goto b
y:
	if g == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, b, g)
	goto e
c:
	if f != c {
		f = f + 1
		goto z
	}
	goto d
G:
	aM = 255
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(b+(f+-8)&c+8))) = uint8(aM)
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bl
	goto c
F:
	aL = int32(uint32(R) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(b+(f+-8)&c+8))) = uint8(aL)
	goto c
}
func Fn10833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, an, b, t, ao, ap, aq, ar, j, u, F, as, G, H, I, J int32
	var K, L, at, v, w, N, O, P, au, av, aw, ax, x, Q, R, S int32
	var y, ay, az, aA, aB, k, d, z, l, aC, T, aD, aE, aF, aG, aH int32
	var aI, aJ, A, U, B, aK, V, n, W, aL, aM, X, Y, Z, aa, C int32
	var aN, aO, ab, aP, aQ, aR, g, aS, aT, aU, aV, aW, ac, ad, aX, o int32
	var p, ae, af, ag, ah, aY, aZ, a0, q, a1, a2, a3, a4, D, h, r int32
	var a5, a6, ai, s, aj, ak, a7, f, a8, a9, al, ba, bb, bc, E, bd int32
	var e, be, bf, c int32
	var bg, bh, bi, am int64
	_, _ = as, ba
	i = 0
	an = m.G0
	b = an - 176
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	if t <= -1 {
		goto k
	}
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = t + 1
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ap == ao {
		goto l
	}
	aq = 0
	ar = m.G0
	j = ar - 16
	m.G0 = j
	u = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if u == 1 {
		goto m
	}
	F = u
n:
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(F)
	if u != 1 {
		goto c
	}
	as = 0
	G = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	H = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(G)
	if G == H {
		goto o
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[98]))
	if J == I {
		goto p
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	at = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, _consts[100])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[98])) = K
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(K)
	v = I
q:
	w = *(*int32)(unsafe.Add(a, uint32(L+v)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	if O != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
g:
	P = v + 4
	if J<<2 != P {
		v = P
		goto q
	}
	if at == 0 {
		goto c
	}
	Fn12725(m, L)
	a = m.M
c:
	m.G0 = j + 16
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Fn8609(m, b+128, 19592692, l1, l2, b, 2)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if bg != 1 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+152))
	D = ax
	h = av
	r = aw
h:
	if D != 1 {
		goto s
	}
	if r != 0 {
		goto t
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = a6 + 88
	s = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = h
	if s == a5 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
b:
	al = 0
u:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bb + -1
	m.G0 = b + 176
	return al
v:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bf = m.G0
	c = bf - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 175
	am = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(am)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(am)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bd = m.G0
	e = bd - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19759420
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = m.G0
	E = bc - 16
	m.G0 = E
	if t != -1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, E+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	F = aq
	goto n
p:
	au = 0
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(au)
	goto c
o:
	Fn10203(m, j+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if x != 0 {
		goto A
	}
	Q = -1
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = Q
	if x != 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	S = -1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 0 {
		goto D
	}
	k = S
	d = l2
	z = i
	l = i
i:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if aC != 0 {
		goto E
	}
	T = 0
F:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+195)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+194)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+198)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 8
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if aK != 0 {
		goto H
	}
	V = B
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	n = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if n == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+201)))
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn10254(m, b+128, aM+8, b+12, l0+208, l0+220, b+56)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if X == -1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	Y = l0 + 193
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	Z = l0 + 192
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + 160
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 175
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if -1 < C {
		goto K
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aO, 16907809)
	a = m.M
	g = aN
d:
	if g == 0 {
		goto x
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Fn10243(m, b+24, g, 0, b+128, b+96, aS, aT)
	a = m.M
a:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+201)) = uint8(aX)
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	if o == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
f:
	if X != -1 {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	al = aY
	goto u
A:
	Q = x
	goto B
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	D = a4
	h = a2
	r = a3
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 56
	aZ = Fn8815(m, b+128, 19766309, 16)
	a = m.M
	if aZ != 0 {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	bh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	q = Fn12723(m, 12)
	a = m.M
	if q == 0 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a1
	bi = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(q))) = bi
	D = 1
	h = 19765380
	r = q
	goto h
D:
	if y == 20198636 {
		k = S
		d = l2
		z = i
		l = i
		goto i
	}
	Fn9690(m, b+128, y)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	az = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	k = aB
	d = aA
	z = ay
	l = az
	goto i
E:
	T = l0 + 180
	goto F
H:
	V = l0 + 188
	goto I
J:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	switch k {
	case 0:
		goto M
	case 1:
		goto N
	default:
		goto a
	}
K:
	if aa != 0 {
		ab = 0
		aP = Fn3050(m, aa, C, 1, ab, ab)
		a = m.M
		g = aP
		goto d
	}
	if C == 0 {
		g = 20275416
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aR, 16907861)
	a = m.M
	g = aQ
	goto d
N:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[85]))
	if aV < aW {
		goto O
	}
	Fn8601(m, d)
	a = m.M
	goto a
M:
	if d == 0 {
		goto a
	}
	Fn12726(m, l)
	a = m.M
	goto a
O:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn8567(m, r, a8, a9)
	a = m.M
	goto b
s:
	a7 = m.G0
	f = a7 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16780778, f+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, k, l, o, L, N, O, p, P, q, Q, R, S, T, r int32
	var s, U, V, W, X, t, u, f, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, v, w, x, g, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, d, y, z, j, e, aB, A int32
	var B, aC, aD, aE, aF, C, D, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, E, F, G, h, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, i, a4, a5, a6, a7, a8, a9, ba, bb, bc, c, H, n int32
	var I, bd, be, bf, bg, J int32
	var bh, bi, bj, bk int64
	K = m.G0
	b = K - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 20106744, o)
	a = m.M
	if k != 0 {
		goto h
	}
	n = p
f:
	I = 1
	if n&I != 0 {
		J = I
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, bd, 20106745, 1)
	a = m.M
	J = bg
i:
	m.G0 = b + 48
	return J
h:
	if p != 0 {
		d = o
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 == 0 {
		goto j
	}
	q = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19775650, q)
	a = m.M
	if T != 0 {
		d = q
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bh
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	s = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	V = Fn9216(m, s, 19623687, 14)
	a = m.M
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	X = Fn8678(m, b+40, 20087290, 3, b+36, 4870)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if u != r {
		goto g
	}
	if t&1 != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if Y&128 == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19774971, 1)
	a = m.M
	if ac == 0 {
		goto c
	}
d:
	d = 1
b:
	if k == 1 {
		n = d
		goto f
	}
	y = d
	z = k<<2 + -4
	j = l + 4
l:
	e = 1
	if y&e != 0 {
		c = e
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aB&128 == 0 {
		goto m
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bj
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	B = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = Fn9216(m, B, 19623687, 14)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	aF = Fn8678(m, b+40, 20087290, 3, b+36, 4870)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if D != A {
		goto n
	}
	if C&1 == 0 {
		goto o
	}
n:
	if D != 0 {
		c = e
		goto a
	}
	if C&1 == 0 {
		goto e
	}
	c = e
a:
	H = z + -4
	if H != 0 {
		y = c
		z = H
		j = j + 4
		goto l
	}
	n = c
	goto f
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 19630309, 2)
	a = m.M
	d = aA
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19623687, 14)
	a = m.M
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	an = Fn8678(m, b+20, 20087290, 3, b+4, 4870)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	x = v | w
	if v != 1 {
		d = x
		goto b
	}
	if w&1 != 0 {
		d = x
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if ao&128 == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, 19774971, 1)
	a = m.M
	d = as
	goto b
k:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 19630533, 2)
	a = m.M
	if ag == 0 {
		goto c
	}
	goto d
g:
	if u != 0 {
		goto d
	}
	if t&1 != 0 {
		goto d
	}
	goto c
p:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 19630533, 2)
	a = m.M
	d = aw
	goto b
q:
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if a4&128 != 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, a5, 19630533, 2)
	a = m.M
	c = a8
	goto a
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, a0, 19630309, 2)
	a = m.M
	c = a3
	goto a
o:
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if aR&128 != 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aS, 19630533, 2)
	a = m.M
	if aV == 0 {
		goto e
	}
	c = e
	goto a
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, 19774836, 2)
	a = m.M
	if aJ != 0 {
		c = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aK, 19623687, 14)
	a = m.M
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	aQ = Fn8678(m, b+20, 20087290, 3, b+4, 4870)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	G = E | F
	if E != 1 {
		c = G
		goto a
	}
	if F&1 == 0 {
		goto q
	}
	c = G
	goto a
s:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, aW, 19774971, 1)
	a = m.M
	if aZ != 0 {
		c = e
		goto a
	}
	goto e
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, a9, 19774971, 1)
	a = m.M
	c = bc
	goto a
}
func Fn11275(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, b, p, S, T, aP, U, aQ, aR, aS, aT, r, L, V, aU, W int32
	var X, Y, Z, aa, ab, aV, N, O, ac, ad, ae, aW, af, P, aX, aY int32
	var ag, aZ, a0, a1, h, g, a2, a3, ah, s, a4, a5, a6, a7, j, ai int32
	var aj, a8, a9, ba, bb, t, ak, bc, al, d, bd, k, u, am, an, ao int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, ap, Q, bn, bo, aq, bp, bq int32
	var br, i, f, bs, bt, ar, v, bu, bv, bw, bx, l, as, at, by, bz int32
	var bA, bB, w, au, bC, av, e, bD, n, x, aw, ax, ay, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, az, aA, y, aB, aC, aD, aE, aF int32
	var bP, q, bQ, bR, aG, aH, bS, z, A, B, C, D, aI, aJ, E, F int32
	var G, H, I, c, bT, o, R, aK, bU, bV, bW, aL, aM, bX, bY, bZ int32
	var b0, aN int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, J, K, cj int64
	_ = aU
	aO = m.G0
	b = aO - 128
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	U = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if U != 0 {
		goto p
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = aP
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aR == aQ {
		goto r
	}
	aS = 0
	aT = m.G0
	r = aT - 16
	m.G0 = r
	L = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if L == 1 {
		goto s
	}
	V = L
t:
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(V)
	if L != 1 {
		goto c
	}
	aU = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	X = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(W)
	if W == X {
		goto u
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[98]))
	if Z == Y {
		goto v
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[99]))
	aV = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, _consts[100])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[98])) = aa
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(aa)
	N = Y
w:
	O = *(*int32)(unsafe.Add(a, uint32(ab+N)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ad
	if ad != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
g:
	ae = N + 4
	if Z<<2 != ae {
		N = ae
		goto w
	}
	if aV == 0 {
		goto c
	}
	Fn12725(m, ab)
	a = m.M
c:
	m.G0 = r + 16
r:
	af = *(*int32)(unsafe.Add(a, uint32(T)))
	P = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if -1 < P {
		goto x
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aY, 16907809)
	a = m.M
	h = aX
d:
	if h == 0 {
		goto y
	}
	g = Fn4396(m, h)
	a = m.M
	if g != 0 {
		goto h
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = a3 + 88
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a2
	if s == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a5 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a5 == 2 {
		goto A
	}
	a6 = 0
	a7 = m.G0
	j = a7 - 16
	m.G0 = j
	ai = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = a6
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 127
	a8 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a8 != 2 {
		goto B
	}
	Fn4273(m, aj)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ai
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ba == a9 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 16
A:
	bb = *(*int32)(unsafe.Add(a, _consts[87]))
	if a4 == bb {
		goto C
	}
	t = b + 88
	ak = 0
	bc = m.G0
	al = 48
	d = bc - al
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ak)
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bd)
	Fn11411(m, d+36, d+47)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = b4
	m.G0 = d + al
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
h:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if g != 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+17))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = bf
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+45)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	E = bk
	F = bi
	G = bj
	H = bl
	K = b9
	I = bm
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(c)))
	if cj == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bT == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if R == 0 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK == 0 {
		goto F
	}
	m.T0[aK].(func(*base.Module, int32))(m, R)
	a = m.M
F:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bU != 0 {
		Fn12726(m, R)
		a = m.M
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+9)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(b0)
	aN = 0
G:
	m.G0 = b + 128
	return aN
p:
	Fn4781(m, U)
	a = m.M
	goto q
s:
	V = aS
	goto t
v:
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(aW)
	goto c
u:
	Fn10203(m, r+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = b + 16
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if af != 0 {
		ag = 0
		aZ = Fn3050(m, af, P, 1, ag, ag)
		a = m.M
		h = aZ
		goto d
	}
	if P == 0 {
		h = 20275416
		goto d
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a1, 16907861)
	a = m.M
	h = a0
	goto d
B:
	Fn11406(m, j+4)
	a = m.M
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	goto h
D:
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	Q = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if -1 < Q {
		goto I
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bo, 16907809)
	a = m.M
	i = bn
f:
	if i == 0 {
		goto J
	}
	f = Fn2167(m, g, i)
	a = m.M
	if f != 0 {
		goto k
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = bt + 88
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bs
	if v == 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bv = *(*int32)(unsafe.Add(a, _consts[84]))
	if bv == 2 {
		goto L
	}
	bw = 0
	bx = m.G0
	l = bx - 16
	m.G0 = l
	as = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bw
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 127
	by = *(*int32)(unsafe.Add(a, _consts[84]))
	if by != 2 {
		goto M
	}
	Fn4273(m, at)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = as
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bA == bz {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = l + 16
L:
	bB = *(*int32)(unsafe.Add(a, _consts[87]))
	if bu == bB {
		goto N
	}
	w = b + 88
	au = 0
	bC = m.G0
	av = 48
	e = bC - av
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(au)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bD)
	Fn11411(m, e+36, e+47)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = cd
	m.G0 = e + av
	ce = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
k:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto m
	}
	Fn2144(m, i)
	a = m.M
m:
	if f != 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+49))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = bF
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+77)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	z = bK
	A = bI
	B = bJ
	C = bL
	J = ci
	D = bM
P:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		E = z
		F = A
		G = B
		H = C
		K = J
		I = D
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		E = z
		F = A
		G = B
		H = C
		K = J
		I = D
		goto e
	}
	Fn2144(m, g)
	a = m.M
	E = z
	F = A
	G = B
	H = C
	K = J
	I = D
	goto e
N:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	n = b + 48
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto Q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ap != 0 {
		aq = 0
		bp = Fn3050(m, ap, Q, 1, aq, aq)
		a = m.M
		i = bp
		goto f
	}
	if Q == 0 {
		i = 20275416
		goto f
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, br, 16907861)
	a = m.M
	i = bq
	goto f
M:
	Fn11406(m, l+4)
	a = m.M
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aw)
	goto k
O:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	if bO < 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < az {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = az + 1
S:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
T:
	y = Fn12723(m, 8)
	a = m.M
	if y == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 20217284
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	z = y
	A = 0
	B = 19765972
	C = 1
	J = 0
	D = 0
	goto P
U:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	if q == 0 {
		goto b
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[85]))
	if bQ < bR {
		goto V
	}
	Fn8601(m, q)
	a = m.M
b:
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = f
	aN = 1
	goto G
V:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
	goto b
E:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[85]))
	if !(bV < bW) {
		Fn8601(m, o)
		a = m.M
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
}
func Fn11579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var az, b, c, aA, aB, N, O, aC, d, o, p, P, aD, f, aE, l int32
	var u, aF, aG, v, aH, aI, Q, R, S, w, x, aJ, aK, T, aL, U int32
	var y, g, aM, q, z, V, W, A, X, Y, Z, aN, aa, aO, h, aP int32
	var n, B, aQ, aR, C, aS, aT, ab, ac, ad, D, E, aU, aV, F, r int32
	var aW, i, G, ae, aX, af, H, aY, aZ, a0, a1, a2, ag, ah, j, a3 int32
	var ai, aj, ak, al, a4, e, am, a5, an, a6, ao, I, ap, aq, k, a7 int32
	var s, J, ar, a8, t, as, a9, K, at, au, ba, av, aw, L, ax, ay int32
	var bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	az = m.G0
	b = az - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = bc
	aA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aB != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if N == 0 {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = aC + O*112
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	switch P + 2 {
	case 0:
		goto d
	case 1:
		goto p
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	U = *(*int32)(unsafe.Add(a, uint32(d)+40))
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bk = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		z = 1
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn12723(m, g)
	a = m.M
	if q == 0 {
		goto q
	}
	if g == 0 {
		z = q
		goto e
	}
	base.MemoryCopy(m, q, aM, g)
	z = q
e:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	if y < 0 {
		goto r
	}
	V = 1
s:
	switch V {
	case 0:
		goto b
	case 1:
		goto t
	default:
	}
	if U == 0 {
		goto b
	}
	W = aL
u:
	Fn12726(m, W)
	a = m.M
b:
	Fn11578(m, T)
	a = m.M
	Fn12726(m, T)
	a = m.M
	if o == 0 {
		goto v
	}
	A = p
	X = o
w:
	Fn11578(m, A)
	a = m.M
	Y = X + -1
	if Y != 0 {
		A = A + 8
		X = Y
		goto w
	}
v:
	if P != 0 {
		Fn12726(m, p)
		a = m.M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba + 1
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto x
	}
	L = av
	ax = aw
y:
	Fn11578(m, L)
	a = m.M
	ay = ax + -1
	if ay != 0 {
		L = L + 8
		ax = ay
		goto y
	}
x:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bb != 0 {
		Fn12726(m, av)
		a = m.M
	}
c:
	m.G0 = b + 144
	return
a:
	Fn11578(m, an)
	a = m.M
	Fn12726(m, an)
	a = m.M
	Fn11578(m, b+24)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9 + 1
	if ap == 0 {
		goto z
	}
	K = aq
	at = ap
A:
	Fn11578(m, K)
	a = m.M
	au = at + -1
	if au != 0 {
		K = K + 8
		at = au
		goto A
	}
z:
	if am == 0 {
		goto c
	}
	Fn12726(m, aq)
	a = m.M
	goto c
f:
	Fn12726(m, as)
	a = m.M
	goto a
B:
	if ao == 0 {
		goto a
	}
	as = a6
	goto f
C:
	Fn8571(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a8 = m.G0
	t = a8 - 16
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(t+15)
	Fn8594(m, 16780778, t, 19779632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak == 0 {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = a4 + al*112
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	switch am + 2 {
	case 0:
		goto h
	case 1:
		goto E
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+40))
	I = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int64)(unsafe.Add(a, uint32(e)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(e)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		J = 1
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = Fn12723(m, k)
	a = m.M
	if s == 0 {
		goto C
	}
	if k == 0 {
		J = s
		goto i
	}
	base.MemoryCopy(m, s, a7, k)
	J = s
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	if I < 0 {
		goto F
	}
	ar = 1
G:
	switch ar {
	case 0:
		goto a
	case 1:
		goto H
	default:
		goto B
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	bq = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = br
	Z = c + 80
	bs = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bs
	aN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	aa = b + 8
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aO {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	h = Fn12722(m, 36)
	a = m.M
	if h == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aP
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bw
	D = h
	E = 11
j:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(aa))) = E
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F != p {
		ag = o
		goto k
	}
	r = b + 84
	aW = m.G0
	i = aW - 16
	m.G0 = i
	G = 4
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	af = ae << 1
	if uint32(G) < uint32(af) {
		goto L
	}
	H = G
M:
	Fn12063(m, i+G, ae, aX, H, 4, 8)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aY != 1 {
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aZ, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aD {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	f = Fn12722(m, 36)
	a = m.M
	if f == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aE
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bg
	w = f
	x = 11
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = aJ
	aj = aK
	goto g
m:
	Fn12725(m, Q)
	a = m.M
	w = R
	x = S
	goto l
P:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = v
	R = aH
	S = aI
	goto m
R:
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8571(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	l = Fn12722(m, 24)
	a = m.M
	if l == 0 {
		goto R
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(l))) = bj
	u = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aF == u {
		w = l
		x = u
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = aG
	R = l
	S = u
	goto m
t:
	if y == 0 {
		goto b
	}
	W = U
	goto u
r:
	V = y ^ -2147483648
	goto s
n:
	Fn12725(m, ab)
	a = m.M
	D = ac
	E = ad
	goto j
J:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = C
	ac = aS
	ad = aT
	goto n
S:
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8571(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	n = Fn12722(m, 24)
	a = m.M
	if n == 0 {
		goto S
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(n))) = bz
	B = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aQ == B {
		D = n
		E = B
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = aR
	ac = n
	ad = B
	goto n
k:
	ah = ag + F<<3
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F + 1
	j = Fn12723(m, 36)
	a = m.M
	if j == 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = a3
	bA = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(j))) = bD
	ai = j
	aj = 10
	goto g
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = a2
	goto k
L:
	H = af
	goto M
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a1
	m.G0 = i + 16
	goto T
E:
	Fn8594(m, 19779544, 81, 19779616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5 + 1
	goto c
H:
	if I == 0 {
		goto a
	}
	as = ao
	goto f
F:
	ar = I ^ -2147483648
	goto G
}
func Fn12204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, d, Q, aw, ax, R, ay, az, aA, S, aB, aC, T, aD, aE, U int32
	var V, o, W, aF, aG, X, aH, Y, Z, aI, aJ, aa, ab, aK, aL, ac int32
	var x, ad, p, aM, y, ae, af, aN, q, z, f, aO, ag, A, B, aP int32
	var ah, C, D, aQ, ai, E, F, aR, aj, G, H, aS, ak, al, I, aT int32
	var am, g, aU, r, e, aV, an, J, aW, ao, K, aX, ap, L, aY, aq int32
	var N, aZ, ar, O, s, a0, as, t, b, c, u, v, P, at, au, h int32
	var i, j, k, l, av, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var n, bc int32
	w = l2 - l3
	if uint32(w) < 5 {
		goto e
	}
	d = l1 + l3
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((Q+-48)&255) < 10 {
		goto f
	}
	aw = 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aw)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ax)
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bc)
	return
g:
	ba = 24
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ba)
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bb)
	return
h:
	a8 = 22
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a8)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a9)
	return
i:
	a6 = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a6)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a7)
	return
e:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a4)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a5)
	return
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if !(uint32((R+-48)&255) < 10) {
		ay = 9
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ay)
		az = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(az)
		return
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aA != 58 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if !(uint32((S+-48)&255) < 10) {
		aB = 10
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aB)
		aC = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
		return
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if !(uint32((T+-48)&255) < 10) {
		aD = 10
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aD)
		aE = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aE)
		return
	}
	U = R + Q*10
	if 39 < uint32(U&255) {
		goto h
	}
	V = T + S*10
	if 75 < uint32(V&255) {
		goto j
	}
	o = l3 + 5
	if uint32(o) < uint32(l2) {
		goto k
	}
	W = 0
	j = o
	k = W
	l = W
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(l)
	av = -16
	a1 = V + av
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(a1)
	a2 = U + av
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a3)
	return
k:
	X = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if aH != 58 {
		j = o
		k = X
		l = X
		goto d
	}
	Y = l3 + 6
	if uint32(l2) <= uint32(Y) {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Y))))
	if uint32((Z+-48)&255) < 10 {
		goto m
	}
l:
	aI = 11
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aI)
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	return
j:
	aF = 23
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aF)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aG)
	return
m:
	aa = l3 + 7
	if uint32(l2) <= uint32(aa) {
		goto n
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	if uint32((ab+-48)&255) < 10 {
		goto o
	}
n:
	aK = 11
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aK)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aL)
	return
o:
	ac = ab + Z*10
	if 75 < uint32(ac&255) {
		goto g
	}
	x = ac + -16
	ad = 0
	p = l3 + 8
	if uint32(l2) <= uint32(p) {
		j = p
		k = ad
		l = x
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
	if aM&253 != 44 {
		j = p
		k = ad
		l = x
		goto d
	}
	y = l3 + 9
	if l4&1 == 0 {
		goto p
	}
	ae = 26
	af = l2 + -9
	if af == l3 {
		n = ae
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	q = (aN + -48) & 255
	if 9 < uint32(q) {
		n = ae
		goto b
	}
	z = 1
	f = af - l3
	if f == z {
		b = z
		c = q
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	ag = (aO + -48) & 255
	if 9 < uint32(ag) {
		b = z
		c = q
		goto a
	}
	A = q*10 + ag
	B = 2
	if f == B {
		b = B
		c = A
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	ah = (aP + -48) & 255
	if 9 < uint32(ah) {
		b = B
		c = A
		goto a
	}
	C = A*10 + ah
	D = 3
	if f == D {
		b = D
		c = C
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ai = (aQ + -48) & 255
	if 9 < uint32(ai) {
		b = D
		c = C
		goto a
	}
	E = C*10 + ai
	F = 4
	if f == F {
		b = F
		c = E
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	aj = (aR + -48) & 255
	if 9 < uint32(aj) {
		b = F
		c = E
		goto a
	}
	G = E*10 + aj
	H = 5
	if f == H {
		b = H
		c = G
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	ak = (aS + -48) & 255
	if 9 < uint32(ak) {
		b = H
		c = G
		goto a
	}
	al = G*10 + ak
	I = 6
	if f == I {
		h = I
		i = al
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 10 <= uint32((aT+-48)&255) {
		h = I
		i = al
		goto c
	}
	n = 25
	goto b
c:
	j = h + l3 + 9
	k = i
	l = x
	goto d
a:
	u = 10
	v = 6 - b
	P = 1
q:
	if v&1 == 0 {
		au = P
		goto r
	}
	at = P * u
	if v == 1 {
		goto s
	}
	au = at
r:
	u = u * u
	v = int32(uint32(v) >> 1)
	P = au
	goto q
p:
	am = 26
	if uint32(l2) <= uint32(y) {
		n = am
		goto b
	}
	g = l1 + y
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = (aU + -48) & 255
	if 9 < uint32(r) {
		n = am
		goto b
	}
	e = w + -9
	if e == 1 {
		b = 1
		c = r
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	an = (aV + -48) & 255
	if !(uint32(an) <= 9) {
		b = 1
		c = r
		goto a
	}
	J = r*10 + an
	if e == 2 {
		b = 2
		c = J
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	ao = (aW + -48) & 255
	if !(uint32(ao) <= 9) {
		b = 2
		c = J
		goto a
	}
	K = J*10 + ao
	if e == 3 {
		b = 3
		c = K
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	ap = (aX + -48) & 255
	if !(uint32(ap) <= 9) {
		b = 3
		c = K
		goto a
	}
	L = K*10 + ap
	if e == 4 {
		b = 4
		c = L
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	aq = (aY + -48) & 255
	if !(uint32(aq) <= 9) {
		b = 4
		c = L
		goto a
	}
	N = L*10 + aq
	if e == 5 {
		b = 5
		c = N
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	ar = (aZ + -48) & 255
	if !(uint32(ar) <= 9) {
		b = 5
		c = N
		goto a
	}
	O = N*10 + ar
	if e == 6 {
		h = 6
		i = O
		goto c
	}
	s = 15
t:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+s))))
	if 9 < uint32((a0+-48)&255) {
		goto u
	}
	as = s + 1
	if w != as {
		s = as
		goto t
	}
	t = e
v:
	if 6 <= uint32(t) {
		h = t
		i = O
		goto c
	}
	b = t
	c = O
	goto a
u:
	t = s + -9
	goto v
s:
	h = b
	i = at * c
	goto c
}
func Fn12299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, b, aZ, Z, a0, C, p, aa, t, D, u, ab, E, d, e, a1 int32
	var F, ac, ad, ae, v, G, w, H, I, af, ag, J, l, ah, x, q int32
	var r, a2, y, a3, K, ai, z, A, a4, aj, L, ak, B, N, O, al int32
	var a5, a6, am, an, ao, a7, f, ap, P, aq, ar, o, s, Q, R, a8 int32
	var as, a9, g, at, n, S, ba, au, bb, av, T, bc, aw, bd, ax, U int32
	var be, ay, bf, az, V, bg, aA, bh, aB, W, bi, aC, bj, aD, X, bk int32
	var aE, bl, aF, Y, bm, aG, bn, aH, bo, h, aI, c, bp, aJ, bq, aK int32
	var br, aL, bs, aM, bt, aN, bu, aO, bv, aP, bw, i, aQ, bx, j, aR int32
	var by, k, bz, aS int32
	var aT, aU, aV, aW, aX int64
	aY = m.G0
	b = aY - 16
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	if uint32(l2) < 2 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aZ == 58 {
		goto h
	}
	Z = 0
	C = Z
	p = Z
i:
	if uint32(C) < uint32(l2) {
		goto j
	}
	o = p
	s = 1
	Q = p
d:
	if Q != 1 {
		goto k
	}
	if o == s {
		goto b
	}
	R = o + -1
	if 8 <= uint32(R) {
		i = R
		goto c
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	as = b + R<<1
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(a9)
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(a8)
	g = o - s
	at = g + -1
	if at == 0 {
		goto b
	}
	n = s + -1
	S = n + at
	if 7 < uint32(S) {
		i = S
		goto c
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	au = b + S<<1
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bb)
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(ba)
	av = g + -2
	if av == 0 {
		goto b
	}
	T = n + av
	if 7 < uint32(T) {
		i = T
		goto c
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	aw = b + T<<1
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bd)
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bc)
	ax = g + -3
	if ax == 0 {
		goto b
	}
	U = n + ax
	if 7 < uint32(U) {
		i = U
		goto c
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	ay = b + U<<1
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bf)
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(be)
	az = g + -4
	if az == 0 {
		goto b
	}
	V = n + az
	if 7 < uint32(V) {
		i = V
		goto c
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aA = b + V<<1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bh)
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(bg)
	aB = g + -5
	if aB == 0 {
		goto b
	}
	W = n + aB
	if 7 < uint32(W) {
		i = W
		goto c
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	aC = b + W<<1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bj)
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(bi)
	aD = g + -6
	if aD == 0 {
		goto b
	}
	X = n + aD
	if 7 < uint32(X) {
		i = X
		goto c
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	aE = b + X<<1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bl)
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(bk)
	aF = g + -7
	if aF == 0 {
		goto b
	}
	Y = n + aF
	if 7 < uint32(Y) {
		i = Y
		goto c
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aG = b + Y<<1
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bn)
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(bm)
	if g == 8 {
		goto b
	}
	aH = 8
	bo = m.G0
	h = bo - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	aV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aV | base.I64_extend_i32_u(h+aH)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aV | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 20106548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aS)
	m.G0 = b + 16
	return
a:
	bz = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bz)
	aS = 1
	goto e
h:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if a0 != 58 {
		goto a
	}
	C = 2
	p = 1
	goto i
l:
	aR = 8
	by = m.G0
	k = by - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	aX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aX | base.I64_extend_i32_u(k+aR)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aX | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 20106532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = 8
	bx = m.G0
	j = bx - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	aW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aW | base.I64_extend_i32_u(j+aQ)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aW | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 20106548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	c = 8
	bp = aI<<(uint(c)%32) | int32(uint32(aI)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+15)) = uint16(bp)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	bq = aJ<<(uint(c)%32) | int32(uint32(aJ)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bq)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	br = aK<<(uint(c)%32) | int32(uint32(aK)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+11)) = uint16(br)
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	bs = aL<<(uint(c)%32) | int32(uint32(aL)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(bs)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	bt = aM<<(uint(c)%32) | int32(uint32(aM)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+7)) = uint16(bt)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	bu = aN<<(uint(c)%32) | int32(uint32(aN)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(bu)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	bv = aO<<(uint(c)%32) | int32(uint32(aO)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(bv)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bw = aP<<(uint(c)%32) | int32(uint32(aP)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(bw)
	aS = 0
	goto e
j:
	aa = C
	t = p
	D = 1
	u = p
m:
	ab = 8
	if uint32(ab) < uint32(t) {
		goto n
	}
	E = ab
o:
	d = aa
	e = t
p:
	if e == 8 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	if a1 != 58 {
		goto q
	}
	if u == 1 {
		goto a
	}
	F = 1
	ac = e + F
	ad = d + F
	if uint32(ad) < uint32(l2) {
		aa = ad
		t = ac
		D = ac
		u = F
		goto m
	}
	goto b
r:
	o = ar
	s = D
	Q = u
	goto d
n:
	E = t
	goto o
q:
	ae = d + 4
	if uint32(l2) < uint32(ae) {
		goto s
	}
	v = ae
t:
	if uint32(v) <= uint32(d) {
		J = 0
		l = d
		goto f
	}
	G = 0
	w = d
u:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if 57 < uint32(H) {
		goto v
	}
	I = H + -48
w:
	if 15 < uint32(I) {
		J = G
		l = w
		goto f
	}
	af = G<<4 | I
	ag = w + 1
	if v != ag {
		G = af
		w = ag
		goto u
	}
	J = af
	l = v
f:
	if uint32(l) < uint32(l2) {
		goto x
	}
	P = l
y:
	if e == E {
		goto l
	}
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(b+e<<(uint(aq)%32)))) = uint16(J)
	ar = e + aq
	if uint32(P) < uint32(l2) {
		d = P
		e = ar
		goto p
	}
	goto r
s:
	v = l2
	goto t
v:
	I = (H+-65)&-33 + 10
	goto w
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	if ah == 58 {
		goto z
	}
	if ah != 46 {
		goto a
	}
	if l == d {
		goto a
	}
	if 6 < uint32(e) {
		goto a
	}
	if uint32(l2) <= uint32(d) {
		goto a
	}
	x = d
	q = e
	r = 0
A:
	if r <= 0 {
		y = x
		goto B
	}
	if 4 <= uint32(r) {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if a2 != 46 {
		goto a
	}
	y = x + 1
B:
	if uint32(l2) <= uint32(y) {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	K = (a3 + -48) & 255
	if 9 < uint32(K) {
		goto a
	}
	ai = y + 1
	if ai == l2 {
		B = l2
		N = K
		goto g
	}
	z = ai
	A = K
C:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	aj = (a4 + -48) & 255
	if uint32(aj) < 10 {
		goto D
	}
	B = z
	N = A
g:
	if 8 <= uint32(q) {
		goto E
	}
	O = 1
	al = b + q<<(uint(O)%32)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	a6 = a5<<8 + N
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(a6)
	am = q + base.B2i32(r&-3 == O)
	an = r + O
	if uint32(B) < uint32(l2) {
		x = B
		q = am
		r = an
		goto A
	}
	if an != 4 {
		goto a
	}
	o = am
	s = D
	Q = u
	goto d
z:
	ap = l + 1
	if ap == l2 {
		goto a
	}
	P = ap
	goto y
E:
	ao = 8
	a7 = m.G0
	f = a7 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	aU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aU | base.I64_extend_i32_u(f+ao)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aU | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 20106564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	B = l2
	N = L
	goto g
D:
	if A&65535 == 0 {
		goto a
	}
	L = A*10 + aj
	if 255 < uint32(L&65535) {
		goto a
	}
	ak = z + 1
	if l2 != ak {
		z = ak
		A = L
		goto C
	}
	goto F
k:
	if o != 8 {
		goto a
	}
	goto b
	goto b
}
func Fn12301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var al, w, aO, aP, aQ, am, an, ao, p, x, ap, aR, aq, ar, as, y int32
	var at, z, j, au, av, l, aw, aS, aT, ax, ay, az, aA, aB, aC, A int32
	var B, aD, a, C, aE, g, e, D, n, E, q, aU, F, G, r, h int32
	var o, aV, aF, H, aW, aG, I, aX, aH, J, aY, aI, K, aZ, aJ, L int32
	var a0, aK, N, a1, aL, O, s, P, t, u, v, Q, i, k, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, f, c, d int32
	var aM, aN int64
	al = 0
	w = 2
	switch l2 {
	case 0:
		c = w
		d = al
		goto a
	case 1:
		goto c
	default:
	}
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if aO == 30768 {
		goto d
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if aP == 22576 {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aQ != 48 {
		goto c
	}
	am = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	if am <= -65 {
		goto f
	}
	an = l2 + -1
	ao = l1 + 1
	p = an
	x = ao
g:
	if p != 0 {
		goto h
	}
	ax = ao
	ay = an
	az = am
	aA = p
	aB = 8
i:
	aC = ax
	A = ay
	B = az
	aD = aA
	a = aB
	C = 0
j:
	if A != 1 {
		goto k
	}
	switch B&255 + -43 {
	case 0, 2:
		c = 0
		d = aD
		goto a
	default:
	}
k:
	aE = base.B2i32(B&255 == 43)
	g = aC + aE
	e = A - aE
	if uint32(e) < 9 {
		goto l
	}
	if C != 0 {
		goto m
	}
	D = g
	n = 0
	E = e
n:
	if E == 0 {
		f = n
		goto b
	}
	q = 0
	aM = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(a)
	if base.I32_wrap_i64(int64(uint64(aM)>>32)) == q {
		goto o
	}
	c = q
	d = n
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	return
e:
	c = 1
	d = 0
	goto a
c:
	l = 0
p:
	if l2 == l {
		goto q
	}
	aw = l + 1
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l))))
	if uint32((aS+-48)&255) < 10 {
		l = aw
		goto p
	}
	c = w
	d = aw
	goto a
f:
	Fn11158(m, l1, l2, 1, l2, 20106600)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(l2) < 3 {
		goto e
	}
	aq = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
	if aq < -64 {
		goto r
	}
	ar = l2 + -2
	as = l1 + 2
	y = as
	at = al
	z = ar
s:
	if z != 0 {
		goto t
	}
	aC = as
	A = ar
	B = aq
	aD = at
	a = 16
	C = 1
	goto j
u:
	c = w
	d = ap
	goto a
h:
	ap = p + -1
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aR&248 == 48 {
		p = ap
		x = x + 1
		goto g
	}
	goto u
r:
	Fn11158(m, l1, l2, 2, l2, 20106616)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c = 2
	d = j
	goto a
t:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if 64 < uint32(j) {
		goto w
	}
	au = base.B2i32(uint32((j+-48)&255) < 10)
x:
	if 96 < uint32(j) {
		goto y
	}
	av = au
z:
	if av != 0 {
		y = y + 1
		at = j
		z = z + -1
		goto s
	}
	goto v
w:
	au = base.B2i32(uint32(j) < 71)
	goto x
y:
	av = base.B2i32(uint32(j) < 103)
	goto z
q:
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ax = l1
	ay = l2
	az = aT
	aA = l
	aB = 10
	goto i
b:
	c = 1
	d = f
	goto a
A:
	i = 0
	if 57 < uint32(r) {
		goto B
	}
	k = r + -48
C:
	if uint32(k) < uint32(a) {
		goto D
	}
	c = i
	d = k
	goto a
m:
	O = g
	s = 0
	P = e
E:
	if P == 0 {
		f = s
		goto b
	}
	t = 0
	aN = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(a)
	if base.I32_wrap_i64(int64(uint64(aN)>>32)) == t {
		goto F
	}
	c = t
	d = s
	goto a
l:
	if e == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C != 0 {
		goto A
	}
	h = 0
	o = r + -48
	if uint32(o) < uint32(a) {
		goto G
	}
	c = h
	d = o
	goto a
o:
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	F = aU + -48
	if !(uint32(F) < uint32(a)) {
		c = q
		d = n
		goto a
	}
	G = F + base.I32_wrap_i64(aM)
	if uint32(F) <= uint32(G) {
		D = D + 1
		n = G
		E = E + -1
		goto n
	}
	c = q
	d = G
	goto a
G:
	if e == 1 {
		f = o
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	aF = aV + -48
	if !(uint32(aF) < uint32(a)) {
		c = h
		d = o
		goto a
	}
	H = aF + o*a
	if e == 2 {
		f = H
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	aG = aW + -48
	if !(uint32(aG) < uint32(a)) {
		c = h
		d = H
		goto a
	}
	I = aG + H*a
	if e == 3 {
		f = I
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(g)+3)))
	aH = aX + -48
	if !(uint32(aH) < uint32(a)) {
		c = h
		d = I
		goto a
	}
	J = aH + I*a
	if e == 4 {
		f = J
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	aI = aY + -48
	if !(uint32(aI) < uint32(a)) {
		c = h
		d = J
		goto a
	}
	K = aI + J*a
	if e == 5 {
		f = K
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(g)+5)))
	aJ = aZ + -48
	if !(uint32(aJ) < uint32(a)) {
		c = h
		d = K
		goto a
	}
	L = aJ + K*a
	if e == 6 {
		f = L
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+6)))
	aK = a0 + -48
	if !(uint32(aK) < uint32(a)) {
		c = h
		d = L
		goto a
	}
	N = aK + L*a
	if e == 7 {
		f = N
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+7)))
	aL = a1 + -48
	if uint32(a) <= uint32(aL) {
		c = h
		d = N
		goto a
	}
	f = aL + N*a
	goto b
F:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if 57 < uint32(u) {
		goto H
	}
	v = u + -48
I:
	if !(uint32(v) < uint32(a)) {
		c = t
		d = u
		goto a
	}
	Q = v + base.I32_wrap_i64(aN)
	if uint32(v) <= uint32(Q) {
		O = O + 1
		s = Q
		P = P + -1
		goto E
	}
	c = t
	d = Q
	goto a
H:
	v = (u+-65)&-33 + 10
	goto I
D:
	if e == 1 {
		f = k
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if 57 < uint32(R) {
		goto J
	}
	S = R + -48
K:
	if uint32(S) < uint32(a) {
		goto L
	}
	c = i
	d = k
	goto a
B:
	k = (r+-65)&-33 + 10
	goto C
L:
	T = S + k*a
	if e == 2 {
		f = T
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if 57 < uint32(U) {
		goto M
	}
	V = U + -48
N:
	if uint32(V) < uint32(a) {
		goto O
	}
	c = i
	d = T
	goto a
J:
	S = (R+-65)&-33 + 10
	goto K
O:
	W = V + T*a
	if e == 3 {
		f = W
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(g)+3)))
	if 57 < uint32(X) {
		goto P
	}
	Y = X + -48
Q:
	if uint32(Y) < uint32(a) {
		goto R
	}
	c = i
	d = W
	goto a
M:
	V = (U+-65)&-33 + 10
	goto N
R:
	Z = Y + W*a
	if e == 4 {
		f = Z
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if 57 < uint32(aa) {
		goto S
	}
	ab = aa + -48
T:
	if uint32(ab) < uint32(a) {
		goto U
	}
	c = i
	d = Z
	goto a
P:
	Y = (X+-65)&-33 + 10
	goto Q
U:
	ac = ab + Z*a
	if e == 5 {
		f = ac
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(g)+5)))
	if 57 < uint32(ad) {
		goto V
	}
	ae = ad + -48
W:
	if uint32(ae) < uint32(a) {
		goto X
	}
	c = i
	d = ac
	goto a
S:
	ab = (aa+-65)&-33 + 10
	goto T
X:
	af = ae + ac*a
	if e == 6 {
		f = af
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(g)+6)))
	if 57 < uint32(ag) {
		goto Y
	}
	ah = ag + -48
Z:
	if uint32(ah) < uint32(a) {
		goto aa
	}
	c = i
	d = af
	goto a
V:
	ae = (ad+-65)&-33 + 10
	goto W
aa:
	ai = ah + af*a
	if e == 7 {
		f = ai
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(g)+7)))
	if 57 < uint32(aj) {
		goto ab
	}
	ak = aj + -48
ac:
	if uint32(a) <= uint32(ak) {
		c = i
		d = ai
		goto a
	}
	f = ak + ai*a
	goto b
Y:
	ah = (ag+-65)&-33 + 10
	goto Z
ab:
	ak = (aj+-65)&-33 + 10
	goto ac
}
