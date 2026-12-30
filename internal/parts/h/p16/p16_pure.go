//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15"
	"unsafe"
)

func Fn64(m *base.Module, l0 int32) int32 {
	a := m.M
	var bb, b, bc, Y, Z, E, aa, bd, be, F, u, bf, bg, bh, ab, ac int32
	var bi, ad, G, H, bj, bk, ae, I, af, ag, ah, J, bl, ai, bm, aj int32
	var K, L, ak, bn, al, j, v, bo, bp, am, bq, N, an, O, P, ao int32
	var Q, w, br, bs, ap, bt, aq, ar, bu, as, at, e, bv, bw, x, bx int32
	var by, R, bz, au, y, av, aw, ax, S, k, T, l, ay, az, aA, aB int32
	var z, A, aC, aD, bA, aE, aF, g, n, bB, f, bC, bD, bE, bF, bG int32
	var h, aG, bH, aH, o, U, c, bI, bJ, aI, aJ, aK, V, aL, W, aM int32
	var aN, p, bK, bL, aO, aP, aQ, B, aR, X, aS, aT, bM, bN, bO, aU int32
	var bP, bQ, bR, aV, aW, bS, aX, bT, bU, bV, bW, C, bX, bY, q, i int32
	var bZ, aY, aZ, a0, a1, b0, a2, b1, a3, b2, a4, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, a5, a6, a7, ce, r, s, t, a8, cf, cg int32
	var D, a9, ba, d int32
	var ch int64
	_, _, _, _, _, _ = bg, bV, b2, b4, b7, cg
	bb = m.G0
	b = bb - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = Fn451(m, bc, b)
	a = m.M
	if Y != 56 {
		J = Y
		goto q
	}
	Z = l0 + 76
	E = l0 + 80
	aa = l0 + 72
r:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = bd - be
	u = Fn2579(m, F+1)
	a = m.M
	if u == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = Fn9543(m, u, bf, F)
	a = m.M
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(u+F))) = uint8(bh)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(ac+464)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ad) < uint32(G) {
		ae = ab
		I = ad
		af = ac
		goto s
	}
	H = Fn2581(m, ab, G<<4)
	a = m.M
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = G << 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = H
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = H
	I = bj
	af = bk
s:
	*(*int32)(unsafe.Add(a, uint32(E))) = I + 1
	ag = ae + I<<3
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = u
	ah = Fn451(m, af, b)
	a = m.M
	if ah == 56 {
		goto r
	}
	J = ah
q:
	if J != 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bl != 256 {
		goto g
	}
	ai = l0 + 44
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bm == 0 {
		goto g
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(L+44)))
	if ak == aj {
		j = K
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+64))))
	if bn&2 != 0 {
		j = K
		goto h
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(L+44))) = al
	*(*int32)(unsafe.Add(a, uint32(L+452))) = al - ak
	j = K
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if v == bo {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = v
	at = bp
u:
	e = *(*int32)(unsafe.Add(a, uint32(at+as<<2)))
	if j != 1 {
		g = j
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = bv - bw
	bx = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if x < bx {
		goto v
	}
	g = 1
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = bB - n
	if -1 < f {
		goto w
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bD, 16883995)
	a = m.M
	c = bC
d:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = c
	if c == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	aI = Fn1701(m, bJ, c)
	a = m.M
	if aI < 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	if -1 < aI {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		d = -1
		goto a
	}
	W = -1
	aM = aL + W
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	if aM != 0 {
		d = W
		goto a
	}
	Fn2323(m, V)
	a = m.M
	d = W
a:
	m.G0 = b + 32
	return d
n:
	d = -1
	goto a
e:
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = Fn1228(m, cf)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if D == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto j
	}
	Fn2323(m, D)
	a = m.M
j:
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = 1
	j = J
	goto h
t:
	am = l0 + 4
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	N = Fn2581(m, bq, v<<3)
	a = m.M
	if N == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = N
	an = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(an)))
	P = v << 1
	if P <= O {
		ar = N
		goto o
	}
	ao = l0 + 4
	Q = O
	w = O << 2
y:
	br = Fn2580(m, 1, 36)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(bs+w))) = br
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap+w)))
	if bt != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = Q
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(an))) = P
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	as = bu
	at = ar
	goto u
A:
	ar = ap
	goto o
z:
	aq = Q + 1
	if P != aq {
		Q = aq
		w = w + 4
		goto y
	}
	goto A
v:
	by = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	R = *(*int32)(unsafe.Add(a, uint32(by+x<<2)))
	if R == 0 {
		g = 1
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if bz == -1 {
		g = 1
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = R
B:
	av = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if av != -1 {
		goto C
	}
	g = 1
	goto c
D:
	g = 1
	goto c
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if x != 0 {
		goto E
	}
	aE = 0
F:
	if aE == 0 {
		g = av
		goto c
	}
	aF = y + 8
	if aF != 0 {
		y = aF
		goto B
	}
	goto D
E:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ax != 0 {
		goto G
	}
	aC = au
	aD = 0
H:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = aD - bA
	goto F
G:
	S = aw + 1
	k = au
	T = x + -1
	l = ax
I:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l&255 != ay {
		z = k
		A = l
		goto k
	}
	if ay == 0 {
		z = k
		A = l
		goto k
	}
	if T == 0 {
		z = k
		A = l
		goto k
	}
	az = 1
	aA = k + az
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aB != 0 {
		S = S + az
		k = aA
		T = T + -1
		l = aB
		goto I
	}
	z = aA
	A = 0
k:
	aC = z
	aD = A & 255
	goto H
w:
	if n == 0 {
		goto J
	}
	if f == 1 {
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		c = bE*24 + 19690980
		goto d
	}
J:
	if f == 0 {
		c = 19690960
		goto d
	}
	if !(uint32(f) < 2147483631) {
		bF = 0
		bG = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bG, 16905618)
		a = m.M
		c = bF
		goto d
	}
	h = Fn2589(m, f+17)
	a = m.M
	if h == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = aG + 1
L:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = f
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f+16))) = uint8(bH)
	o = h
M:
	if n == 0 {
		U = o
		goto l
	}
	if f == 0 {
		U = o
		goto l
	}
	base.MemoryCopy(m, o+16, n, f)
	c = o
	goto d
l:
	c = U
	goto d
K:
	aH = Fn4493(m)
	a = m.M
	if aH != 0 {
		o = aH
		goto M
	}
	U = 0
	goto l
x:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e+32))) = aN
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == aN {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	aO = Fn1701(m, bL, p)
	a = m.M
	if aO < 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if -1 < aO {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		d = -1
		goto a
	}
	X = -1
	aS = aR + X
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		d = X
		goto a
	}
	Fn2323(m, B)
	a = m.M
	d = X
	goto a
p:
	ch = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = ch
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(aT+464)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bM != bN {
		goto O
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = bO + aU
	aW = bP + aU
P:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = aV
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bS
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aW
	aX = l0 + 12
	bT = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bT + 1
	if j == 67 {
		goto Q
	}
	d = 0
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto p
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = bQ
	aW = bR
	goto P
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(aT+32)))
	if bU == 22 {
		bV = Fn91(m, l0, 0)
		a = m.M
		d = -1
		goto a
	}
	bW = m.G0
	C = bW - 16
	m.G0 = C
	bX = Fn4469(m)
	a = m.M
	if bX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bY = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(i+32)))
	switch bZ + -11 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		r = q
		s = 16865570
		t = bY
		goto f
	default:
	case 4:
		goto T
	case 7:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 14:
		goto X
	case 18:
		goto Y
	}
	r = q
	s = 16838282
	t = 0
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(i+464)))
	Fn87(m, l0, r, a8, t, a8, -1, s, 0)
	a = m.M
b:
	m.G0 = C + 16
	d = -1
	goto a
Y:
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ce, 16881263)
	a = m.M
	goto b
X:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a5 = cc ^ -1 + cd
	a6 = 0
	if a6 < a5 {
		goto Z
	}
	a7 = a6
aa:
	r = q
	s = 16842392
	t = a7
	goto f
V:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	r = cb
	s = 16856766
	t = ca
	goto f
U:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	r = b9
	s = 16856715
	t = b8
	goto f
T:
	b7 = Fn4493(m)
	a = m.M
	goto b
S:
	b5 = Fn4469(m)
	a = m.M
	if b5 != 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4465(m, b6)
	a = m.M
	goto b
W:
	a4 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	b4 = Fn88(m, l0, b3, a4, 16869272, a4)
	a = m.M
	goto b
R:
	aY = *(*int32)(unsafe.Add(a, uint32(i+480)))
	if aY != 0 {
		aZ = -1
		a0 = aY + aZ
		a1 = i + a0<<2
		b0 = *(*int32)(unsafe.Add(a, uint32(a1+1484)))
		a2 = *(*int32)(unsafe.Add(a, uint32(a1+684)))
		b1 = int32(*(*int8)(unsafe.Add(a, uint32(i+a0+484))))
		*(*int32)(unsafe.Add(a, uint32(C))) = b1
		Fn87(m, l0, q, a2, b0, a2, aZ, 16927563, C)
		a = m.M
		goto b
	}
	a3 = 0
	b2 = Fn88(m, l0, q, a3, 16877155, a3)
	a = m.M
	goto b
Z:
	a7 = a5
	goto aa
}
func Fn86(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, ai, e, aj, z, ak, A, al, c, b, am, B, C, D, E, F int32
	var an, ao, q, G, H, ap, f, I, aq, l, ar, as, J, r, at, K int32
	var au, av, g, L, s, t, N, aw, n, ax, ay, az, O, P, aA, h int32
	var Q, R, aB, o, aC, aD, S, u, aE, T, aF, aG, i, U, v, w int32
	var V, aH, p, aI, aJ, aK, W, X, aL, Y, aM, Z, aN, aa, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, ab, ac, ad, aZ, j, k, d int32
	var ae, af, a0, x, ag, ah, a1 int32
	_, _, _, _, _, _, _ = ap, at, aA, aE, aL, aS, a1
	y = 0
	ai = m.G0
	e = ai - 16
	m.G0 = e
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if z == y {
		A = y
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = ak
g:
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	al = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(b+32)))
	switch am + -11 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		j = c
		k = 16865570
		d = al
		goto b
	default:
	case 4:
		goto j
	case 7:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 14:
		goto n
	case 18:
		goto o
	}
	j = c
	k = 16838282
	d = 0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b+464)))
	af = 0
	a0 = m.G0
	x = a0 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = af
	ag = -5
	if d == ag {
		goto p
	}
	ah = d + 1
q:
	a1 = Fn89(m, l0, j, ae, ah, ae, 0, k, af)
	a = m.M
	m.G0 = x + 16
a:
	m.G0 = e + 16
	return -1
o:
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aZ, 16881263)
	a = m.M
	goto a
n:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = aX ^ -1 + aY
	ac = 0
	if ac < ab {
		goto r
	}
	ad = ac
s:
	j = c
	k = 16842392
	d = ad
	goto b
l:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	j = aW
	k = 16856766
	d = aV
	goto b
k:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	j = aU
	k = 16856715
	d = aT
	goto b
j:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = Fn1228(m, aR)
	a = m.M
	goto a
i:
	Y = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if Z == Y {
		aa = Y
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aN
t:
	if aa != 0 {
		goto a
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, aQ, aP, aO)
	a = m.M
	goto a
m:
	h = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = 16869272
	aB = m.G0
	o = aB - 16
	m.G0 = o
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC == h {
		goto u
	}
	aD = Fn4469(m)
	a = m.M
	if aD != 0 {
		goto e
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	u = 0
	aE = Fn89(m, l0, Q, u, u, u, -1, R, h)
	a = m.M
e:
	m.G0 = o + 16
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(b+480)))
	if B == 0 {
		goto w
	}
	C = B + -1
	D = b + C<<2
	E = *(*int32)(unsafe.Add(a, uint32(D+1484)))
	F = *(*int32)(unsafe.Add(a, uint32(D+684)))
	an = int32(*(*int8)(unsafe.Add(a, uint32(b+C+484))))
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	ao = m.G0
	q = ao - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	G = -5
	if E == G {
		goto x
	}
	H = E + 1
y:
	ap = Fn89(m, l0, c, F, H, F, 0, 16927563, e)
	a = m.M
	m.G0 = q + 16
	goto a
w:
	f = 0
	I = 16877155
	aq = m.G0
	l = aq - 16
	m.G0 = l
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar == f {
		goto z
	}
	as = Fn4469(m)
	a = m.M
	if as != 0 {
		goto f
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	r = 0
	at = Fn89(m, l0, c, r, r, r, -1, I, f)
	a = m.M
f:
	m.G0 = l + 16
	goto a
x:
	H = G
	goto y
A:
	K = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if K != 0 {
		g = K
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+(J+-1)<<2)))
	g = av
B:
	L = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if L != -1 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != N {
		goto D
	}
	n = 0
c:
	ax = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	az = *(*int32)(unsafe.Add(a, uint32(g+20)))
	O = ax + 1
	if O != 0 {
		goto E
	}
	P = -1
F:
	aA = Fn89(m, l0, c, ay, n, az, P, I, f)
	a = m.M
	goto f
C:
	n = L + 1
	goto c
D:
	if N == 0 {
		n = t - 0
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s+2708)))
	n = t - aw
	goto c
E:
	P = O
	goto F
v:
	T = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if T != 0 {
		i = T
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+(S+-1)<<2)))
	i = aG
G:
	U = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if U != -1 {
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != V {
		goto I
	}
	p = 0
d:
	aI = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	aJ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+20)))
	W = aI + 1
	if W != 0 {
		goto J
	}
	X = -1
K:
	aL = Fn89(m, l0, Q, aJ, p, aK, X, R, h)
	a = m.M
	goto e
H:
	p = U + 1
	goto d
I:
	if V == 0 {
		p = w - 0
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v+2708)))
	p = w - aH
	goto d
J:
	X = W
	goto K
r:
	ad = ab
	goto s
p:
	ah = ag
	goto q
}
func Fn88(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, c, u, i, v, j, w, k, e, f, x, y, z, l, n, A int32
	var o, B, C, b, p, g, h, q, D, d, E, F, G, r, s, H int32
	_, _ = x, H
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if u == 0 {
		goto f
	}
	i = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if j == i {
		k = i
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = w
g:
	if k != 0 {
		goto a
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	f = 0
	x = Fn89(m, l0, l1, f, f, f, -1, l3, l4)
	a = m.M
a:
	m.G0 = c + 16
	return 0
h:
	if l2 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != e {
		goto d
	}
	z = Fn64(m, l0)
	a = m.M
	if -1 < z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if p != -1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != q {
		goto k
	}
	d = 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	F = *(*int32)(unsafe.Add(a, uint32(b+12)))
	G = *(*int32)(unsafe.Add(a, uint32(b+20)))
	r = E + 1
	if r != 0 {
		goto l
	}
	s = -1
m:
	H = Fn89(m, l0, l1, F, d, G, s, l3, l4)
	a = m.M
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+o<<2)))
	b = C
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if n != 0 {
		b = n
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = A
	goto e
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if l != 0 {
		b = l
		goto b
	}
	o = e + -1
	goto e
j:
	d = p + 1
	goto c
k:
	if q == 0 {
		d = h - 0
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+2708)))
	d = h - D
	goto c
l:
	s = r
	goto m
}
func Fn90(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn91(m, l0, 0)
	return -1
}
func Fn91(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, aD, b, aE, aF, D, aG, E, aH, F, aI, aJ, G, aK, H, aL int32
	var d, I, J, aM, aN, K, g, L, r, N, aO, aP, c, aQ, s, O int32
	var aR, P, aS, Q, aT, t, R, S, T, U, aU, V, h, aV, i, aW int32
	var aX, W, u, aY, X, aZ, a0, e, Y, v, w, Z, a1, j, a2, a3 int32
	var a4, aa, ab, a5, ac, ad, ae, a6, af, k, ag, ah, a7, x, ai, a8 int32
	var aj, a9, ak, al, ba, y, am, an, ao, ap, bb, aq, bc, l, bd, be int32
	var ar, z, bf, as, bg, bh, f, at, A, B, au, bi, n, bj, bk, bl int32
	var av, aw, bm, o, ax, ay, p, az, aA, q, aB, aC int32
	_, _, _, _, _, _ = aU, aY, a5, bb, bf, bm
	C = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if D == C {
		E = C
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = aG
j:
	aH = Fn4470(m, E, aE)
	a = m.M
	if aH == 0 {
		goto k
	}
	d = 16838452
l:
	I = b + 76
	J = b + 68
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aN + 88
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	*(*int32)(unsafe.Add(a, uint32(b+72))) = g
	if g != 0 {
		goto m
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	*(*int32)(unsafe.Add(a, uint32(J))) = L
n:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = Fn2333(m, aP)
	a = m.M
	if c == 0 {
		goto o
	}
	aQ = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if l1 == aQ {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Q = b + 48
	aT = m.G0
	t = aT - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Q
	R = -5
	if P == R {
		goto q
	}
	S = P + 1
r:
	T = -5
	if O == T {
		goto s
	}
	U = O + 1
t:
	aU = Fn89(m, l0, s, aS, S, aR, U, 16947236, Q)
	a = m.M
	m.G0 = t + 16
u:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto b
	}
	Fn2323(m, q)
	a = m.M
b:
	m.G0 = b + 80
	return -1
k:
	F = 0
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if G == F {
		H = F
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = aK
v:
	aL = Fn4470(m, H, aI)
	a = m.M
	if aL == 0 {
		goto b
	}
	d = 16838334
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	aO = Fn1181(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	goto n
o:
	ae = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	af = a6 + 88
	k = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	if k == ae {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	a7 = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	if l1 == a7 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ak = 16
	al = b + ak
	ba = m.G0
	y = ba - ak
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = al
	am = -5
	if aj == am {
		goto y
	}
	an = aj + 1
z:
	ao = -5
	if ai == ao {
		goto A
	}
	ap = ai + 1
B:
	bb = Fn89(m, l0, x, a9, an, a8, ap, 16838130, al)
	a = m.M
	m.G0 = y + 16
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	V = 16947236
	h = b + 32
	aV = m.G0
	i = aV - 16
	m.G0 = i
	aW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aW == 0 {
		goto C
	}
	aX = Fn4469(m)
	a = m.M
	if aX != 0 {
		goto h
	}
C:
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	u = 0
	aY = Fn89(m, l0, s, u, u, u, -1, V, h)
	a = m.M
h:
	m.G0 = i + 16
	goto u
q:
	S = R
	goto r
s:
	U = T
	goto t
D:
	X = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if X != 0 {
		e = X
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+(W+-1)<<2)))
	e = a0
E:
	Y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if Y != -1 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != Z {
		goto G
	}
	j = 0
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aa = a2 + 1
	if aa != 0 {
		goto H
	}
	ab = -1
I:
	a5 = Fn89(m, l0, s, a3, j, a4, ab, V, h)
	a = m.M
	goto h
F:
	j = Y + 1
	goto f
G:
	if Z == 0 {
		j = w - 0
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v+2708)))
	j = w - a1
	goto f
H:
	ab = aa
	goto I
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aq = 16838130
	bc = m.G0
	l = bc - 16
	m.G0 = l
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd == 0 {
		goto J
	}
	be = Fn4469(m)
	a = m.M
	if be != 0 {
		goto i
	}
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	z = 0
	bf = Fn89(m, l0, x, z, z, z, -1, aq, b)
	a = m.M
i:
	m.G0 = l + 16
	goto a
y:
	an = am
	goto z
A:
	ap = ao
	goto B
K:
	as = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if as != 0 {
		f = as
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+(ar+-1)<<2)))
	f = bh
L:
	at = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if at != -1 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != au {
		goto N
	}
	n = 0
g:
	bj = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	bk = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(f+20)))
	av = bj + 1
	if av != 0 {
		goto O
	}
	aw = -1
P:
	bm = Fn89(m, l0, x, bk, n, bl, aw, aq, b)
	a = m.M
	goto i
M:
	n = at + 1
	goto g
N:
	if au == 0 {
		n = B - 0
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A+2708)))
	n = B - bi
	goto g
O:
	aw = av
	goto P
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dM, B, dN, aB, R, bf, aC, aD, aE, aF, aG, dO, x, dP, dQ, dR int32
	var af, dS, bg, bh, bi, bj, dT, aH, aI, bk, dU, ag, bl, bm, dV, bn int32
	var ah, bo, bp, aJ, dW, bq, dX, br, V, l, bs, dY, bt, t, k, y int32
	var bu, bv, W, bw, ai, aj, dZ, d0, bx, q, by, bz, bA, d1, bB, bC int32
	var bD, bE, bF, aK, bG, d2, bH, d3, e, bI, ak, S, al, d4, d5, bJ int32
	var C, aL, X, am, d6, d7, bK, T, u, d8, f, d9, ea, eb, ec, D int32
	var bL, ed, bM, bN, bO, E, bP, bQ, bR, aM, bS, ee, bT, ef, eg, eh int32
	var bU, ei, bV, aN, ej, ek, aO, an, bW, bX, bY, ao, o, ap, el, em int32
	var bZ, en, b, eo, ep, eq, er, F, b0, es, b1, b2, b3, G, b4, b5 int32
	var b6, aP, b7, et, eu, ev, ew, b8, ex, b9, aQ, ey, ez, aR, aq, ca int32
	var cb, U, cc, eA, cd, aS, eB, eC, eD, ce, cf, Y, cg, ar, as, eE int32
	var eF, ch, r, ci, cj, ck, eG, cl, cm, cn, co, cp, aT, cq, eH, cr int32
	var eI, g, cs, ct, cu, aU, Z, aa, aV, n, eJ, eK, h, eL, eM, eN int32
	var eO, H, cv, eP, cw, cx, cy, I, cz, cA, cB, aW, cC, eQ, eR, eS int32
	var eT, cD, eU, cE, aX, eV, eW, aY, at, cF, cG, cH, aZ, a0, cI, cJ int32
	var z, A, v, eX, c, eY, eZ, e0, e1, J, cK, e2, cL, cM, cN, K int32
	var cO, cP, cQ, a1, cR, e3, cS, e4, e5, e6, cT, e7, cU, a2, e8, e9 int32
	var a3, au, cV, cW, cX, cY, cZ, ab, c0, av, aw, fa, fb, c1, s, c2 int32
	var c3, c4, fc, c5, c6, c7, c8, c9, a4, da, fd, db, fe, i, dc, a5 int32
	var ac, ax, a6, a7, p, j, ff, fg, fh, fi, L, dd, fj, de, df, dg int32
	var N, dh, di, dj, a8, dk, fk, fl, fm, fn, dl, fo, dm, a9, fp, fq int32
	var ba, ay, dn, do, dp, dq, ad, ae, w, fr, d, fs, ft, fu, fv, O int32
	var dr, fw, ds, dt, du, P, dv, dw, dx, bb, dy, fx, dz, fy, fz, fA int32
	var dA, fB, dB, bc, fC, fD, bd, az, dC, dD, dE, dF, dG, dH, dI, aA int32
	var dJ, dK, Q, dL, fE, be int32
	dM = m.G0
	B = dM - 64
	m.G0 = B
	if l3 == 0 {
		goto aj
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aB = dN + l2
C:
	R = 0
	bf = Fn4625(m, l1, l2, R, l3, 19574024, R, 2, R, R, B+12)
	a = m.M
	if bf == R {
		be = R
		goto D
	}
	aC = bf
	aD = aB
ak:
	aE = -1
	if aD != 0 {
		goto al
	}
	V = 19619644
	l = aE
k:
	bs = l0 + 24
	dY = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dY + 1
	bt = 2147483647
	if uint32(l) < uint32(bt) {
		goto am
	}
	t = bt
an:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if V != 19619644 {
		goto ao
	}
	bu = 11
	if uint32(l) < uint32(bu) {
		goto ap
	}
	bv = bu
aq:
	W = bv + 1
	if -1 < W {
		goto ar
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	e = 0
E:
	if e != 0 {
		goto as
	}
	Q = 0
d:
	dL = l0 + 24
	fE = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = fE + -1
	be = Q
D:
	m.G0 = B + 64
	return be
aj:
	if l1 == 0 {
		aB = l2
		goto C
	}
	if 3 <= uint32(l2) {
		aB = l2
		goto C
	}
	aC = l1
	aD = l2
	goto ak
al:
	aF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aF != 0 {
		goto at
	}
	aG = 19619644
au:
	dO = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	x = Fn509(m, dO)
	a = m.M
	if x == 0 {
		goto F
	}
	if x != 0 {
		goto av
	}
	Fn4503(m, 16937622, 714)
	a = m.M
G:
	bn = -1
aw:
	ah = bn
H:
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto I
	}
	Fn2323(m, x)
	a = m.M
I:
	if ah == -1 {
		goto F
	}
	V = aG
	l = ah
	goto k
at:
	if aD == 1 {
		V = aF
		l = aE
		goto k
	}
	aG = aF
	goto au
F:
	aJ = 0
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*int32)(unsafe.Add(a, uint32(dW+88)))
	if bq == aJ {
		br = aJ
		goto ax
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = dX
ax:
	if br != 0 {
		be = aJ
		goto D
	}
	V = aG
	l = aE
	goto k
av:
	dP = *(*int32)(unsafe.Add(a, uint32(x+4)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+87))))
	if dQ&1 == 0 {
		dR = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, dR, 16928100)
		a = m.M
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if !(15 < uint32(af)) {
		dS = *(*int32)(unsafe.Add(a, uint32(x+12)))
		ah = dS * (1 - af&3)
		goto H
	}
	bg = 3
	bh = int32(uint32(af) >> (uint(bg) % 32))
	bi = af & bg
	bj = bh<<2 + x
	dT = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	aH = dT
	aI = bj + 4
	bk = bh + -1
ay:
	if 3 < uint32(aH) {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	ag = dU | aH<<30
	bl = bk + -1
	if 0 < bl {
		aH = ag
		aI = aI + -4
		bk = bl
		goto ay
	}
	if ag < 0 {
		goto az
	}
	ah = ag * (1 - bi)
	goto H
l:
	dV = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dV, 16800745)
	a = m.M
	goto G
az:
	if uint32(bi) < 2 {
		goto l
	}
	bm = -2147483648
	if ag == bm {
		bn = bm
		goto aw
	}
	goto l
am:
	t = l
	goto an
a:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if dJ <= 1073741823 {
		goto aA
	}
	Q = 0
	goto d
ao:
	cc = 0
	eA = Fn524(m, V, B+20, cc)
	a = m.M
	if eA != 0 {
		Q = cc
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+28))
	switch aS {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	cY = 11
	if uint32(l) < uint32(cY) {
		goto aD
	}
	cZ = cY
aE:
	ab = cZ + 1
	if -1 < ab {
		goto aF
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	i = 0
J:
	if i == 0 {
		goto e
	}
	if l != 0 {
		goto aG
	}
	dc = 0
	ad = dc
	ae = dc
K:
	w = k - ad
	if -1 < w {
		goto aH
	}
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, fr, 16883941)
	a = m.M
c:
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dE {
		goto e
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dF
	if dF != 0 {
		goto e
	}
	dI = i
aI:
	Fn2323(m, dI)
	a = m.M
e:
	aA = 0
m:
	Fn519(m, B+20)
	a = m.M
	Q = aA
	goto d
as:
	if l != 0 {
		goto aJ
	}
	ao = 0
aK:
	if ao < k {
		goto aL
	}
	U = t
f:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = U
	Q = e
	goto d
ap:
	bv = l
	goto aq
ar:
	bw = 0
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	if aj == bw {
		goto aM
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13]))) = d0 + -1
	Fn2386(m, aj)
	a = m.M
	q = aj
aN:
	if W != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
aP:
	bC = *(*int32)(unsafe.Add(a, _consts[11]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+3836)))
	bE = bD + 4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aK = q + -8
	*(*int32)(unsafe.Add(a, uint32(bF))) = aK
	bG = q + -4
	d2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | d2&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = W
	*(*int32)(unsafe.Add(a, uint32(q+8))) = W
	bH = bC + 3824
	d3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bD
	*(*int32)(unsafe.Add(a, uint32(bE))) = aK
	e = q
	goto E
L:
	e = bB
	goto E
aM:
	bx = Fn4588(m, 19608672)
	a = m.M
	if bx == 0 {
		bB = bw
		goto L
	}
	q = bx
	goto aN
aO:
	by = Fn2580(m, W, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = by
	if by != 0 {
		goto aP
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto M
	}
	Fn2323(m, q)
	a = m.M
M:
	d1 = Fn4493(m)
	a = m.M
	bB = d1
	goto L
aJ:
	bI = 0
	ak = bI
	S = bI
aQ:
	if k <= ak {
		C = ak
		goto N
	}
	al = ak
aR:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+al))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4<<2)+uint32(_consts[14]))))
	if d5&8 == 0 {
		C = al
		goto N
	}
	bJ = al + 1
	if k != bJ {
		al = bJ
		goto aR
	}
	U = S
	goto f
aS:
	ao = T
	goto aK
N:
	if C == k {
		U = S
		goto f
	}
	aL = C + 1
	if aL < k {
		goto aT
	}
	X = aL
aU:
	if C == X+-1 {
		T = X
		goto n
	}
	am = aL
aV:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+am))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6<<2)+uint32(_consts[14]))))
	if d7&8 != 0 {
		goto aW
	}
	bK = am + 1
	if X == bK {
		T = X
		goto n
	}
	am = bK
	goto aV
n:
	u = T - C
	if -1 < u {
		goto aX
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d8, 16883941)
	a = m.M
	goto a
aT:
	X = k
	goto aU
aW:
	T = am
	goto n
aX:
	f = Fn2328(m, 19573120)
	a = m.M
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 0
	if -1 < u {
		goto aY
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ea, 16883995)
	a = m.M
	E = d9
o:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = E
	if E != 0 {
		goto aZ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ == 0 {
		goto O
	}
	goto a
aY:
	if u == 0 {
		E = 19690960
		goto o
	}
	if !(uint32(u) < 2147483631) {
		eb = 0
		ec = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ec, 16905618)
		a = m.M
		E = eb
		goto o
	}
	D = Fn2589(m, u+17)
	a = m.M
	if D == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19575216
	bL = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < bL {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = bL + 1
a1:
	Fn2386(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(D+8))) = u
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(D+u+16))) = uint8(ed)
	bN = D
a2:
	bO = bN
a3:
	E = bO
	goto o
a0:
	bM = Fn4493(m)
	a = m.M
	if bM != 0 {
		bN = bM
		goto a2
	}
	bO = 0
	goto a3
g:
	bY = S + 1
	if bY != t {
		ak = T
		S = bY
		goto aQ
	}
	goto aS
a4:
	if 1073741823 < an {
		goto g
	}
	bX = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
	goto g
O:
	Fn2323(m, f)
	a = m.M
	goto a
aZ:
	bR = 16
	aM = E + bR
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aM
	*(*int32)(unsafe.Add(a, uint32(f+bR))) = aM
	bS = 8
	ee = *(*int32)(unsafe.Add(a, uint32(E+bS)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ee
	*(*int32)(unsafe.Add(a, uint32(f+bS))) = u
	bT = y + C
	if bT == 0 {
		goto p
	}
	if T == C {
		goto p
	}
	if u == 0 {
		goto p
	}
	base.MemoryCopy(m, aM, bT, u)
p:
	if !(11 < uint32(S)) {
		ef = *(*int32)(unsafe.Add(a, uint32(e+12)))
		*(*int32)(unsafe.Add(a, uint32(ef+S<<2))) = f
		goto g
	}
	if f == 0 {
		goto P
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+84)))
	if eh&33554432 == 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
a5:
	ei = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bV = e + 8
	aN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if ei <= aN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = aN + 1
	ej = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(ej+aN<<2))) = f
	aO = 0
Q:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		goto a4
	}
	if 1073741823 < an {
		goto a
	}
	bW = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto a
	}
	goto O
P:
	Fn4503(m, 16937432, 569)
	a = m.M
	aO = -1
	goto Q
a6:
	ek = Fn1700(m, e, f)
	a = m.M
	aO = ek
	goto Q
aL:
	o = k - ao
	ap = y + ao
a7:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el<<2)+uint32(_consts[14]))))
	if em&8 == 0 {
		goto a8
	}
	bZ = o + -1
	if bZ != 0 {
		o = bZ
		ap = ap + 1
		goto a7
	}
	U = t
	goto f
a8:
	if o == 0 {
		U = t
		goto f
	}
	if !(-1 < o) {
		en = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, en, 16883941)
		a = m.M
		goto a
	}
	b = Fn2328(m, 19573120)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < o {
		goto a9
	}
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ep, 16883995)
	a = m.M
	G = eo
q:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = G
	if G != 0 {
		goto ba
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	if b5 != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
a9:
	if o == 0 {
		G = 19690960
		goto q
	}
	if !(uint32(o) < 2147483631) {
		eq = 0
		er = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, er, 16905618)
		a = m.M
		G = eq
		goto q
	}
	F = Fn2589(m, o+17)
	a = m.M
	if F == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19575216
	b0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = b0 + 1
bc:
	Fn2386(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(F+8))) = o
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(F+o+16))) = uint8(es)
	b2 = F
bd:
	b3 = b2
be:
	G = b3
	goto q
bb:
	b1 = Fn4493(m)
	a = m.M
	if b1 != 0 {
		b2 = b1
		goto bd
	}
	b3 = 0
	goto be
ba:
	b6 = 16
	aP = G + b6
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+b6))) = aP
	b7 = 8
	et = *(*int32)(unsafe.Add(a, uint32(G+b7)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = et
	*(*int32)(unsafe.Add(a, uint32(b+b7))) = o
	if o == 0 {
		goto bf
	}
	base.MemoryCopy(m, aP, ap, o)
bf:
	if 11 < uint32(l) {
		goto bg
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(eu+t<<2))) = b
r:
	U = t + 1
	goto f
bg:
	if b == 0 {
		goto R
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+84)))
	if ew&33554432 == 0 {
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b8 + 1
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b9 = e + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ex <= aQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = aQ + 1
	ey = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(ey+aQ<<2))) = b
	aR = 0
S:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aR == 0 {
		goto bj
	}
	if 1073741823 < aq {
		goto a
	}
	ca = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
R:
	Fn4503(m, 16937432, 569)
	a = m.M
	aR = -1
	goto S
bi:
	ez = Fn1700(m, e, b)
	a = m.M
	aR = ez
	goto S
bj:
	if 1073741823 < aq {
		goto r
	}
	cb = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	if cb != 0 {
		goto r
	}
	Fn2323(m, b)
	a = m.M
	goto r
b:
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dG {
		goto e
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if dH != 0 {
		goto e
	}
	dI = g
	goto aI
aC:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ce = 11
	if uint32(l) < uint32(ce) {
		goto bk
	}
	cf = ce
bl:
	Y = cf + 1
	if -1 < Y {
		goto bm
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	g = 0
T:
	if g == 0 {
		goto e
	}
	cs = 0
	if 1 <= k {
		goto bn
	}
	z = cs
	A = 0
h:
	if k < z {
		cX = A
		goto U
	}
	v = k - z
	if -1 < v {
		goto bo
	}
	eX = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, eX, 16883941)
	a = m.M
	goto b
aB:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, eC, 16837753)
	a = m.M
	aA = eB
	goto m
bk:
	cf = l
	goto bl
bm:
	cg = 0
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[12])))
	if as == cg {
		goto bp
	}
	eE = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[12]))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[13]))) = eF + -1
	Fn2386(m, as)
	a = m.M
	r = as
bq:
	if Y != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 0
bs:
	cm = *(*int32)(unsafe.Add(a, _consts[11]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+3836)))
	co = cn + 4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aT = r + -8
	*(*int32)(unsafe.Add(a, uint32(cp))) = aT
	cq = r + -4
	eH = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp | eH&3
	*(*int32)(unsafe.Add(a, uint32(r+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(r+8))) = Y
	cr = cm + 3824
	eI = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = eI + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn
	*(*int32)(unsafe.Add(a, uint32(co))) = aT
	g = r
	goto T
V:
	g = cl
	goto T
bp:
	ch = Fn4588(m, 19608672)
	a = m.M
	if ch == 0 {
		cl = cg
		goto V
	}
	r = ch
	goto bq
br:
	ci = Fn2580(m, Y, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ci
	if ci != 0 {
		goto bs
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto W
	}
	Fn2323(m, r)
	a = m.M
W:
	eG = Fn4493(m)
	a = m.M
	cl = eG
	goto V
bn:
	ct = 0
	if l == ct {
		z = cs
		A = ct
		goto h
	}
	cu = 0
	aU = t
	Z = cu
	aa = cu
bt:
	aV = y + Z
	n = 0
bu:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV+n))))
	if eJ != eD&255 {
		goto bv
	}
	if -1 < n {
		goto bw
	}
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, eK, 16883941)
	a = m.M
	goto b
bx:
	z = a0 + 1
	A = aZ
	goto h
bv:
	cJ = n + 1
	if k-Z != cJ {
		n = cJ
		goto bu
	}
	z = Z
	A = aa
	goto h
bw:
	h = Fn2328(m, 19573120)
	a = m.M
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 0
	if -1 < n {
		goto by
	}
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, eM, 16883995)
	a = m.M
	I = eL
s:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = I
	if I != 0 {
		goto bz
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA == 0 {
		goto X
	}
	goto b
by:
	if n == 0 {
		I = 19690960
		goto s
	}
	if !(uint32(n) < 2147483631) {
		eN = 0
		eO = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, eO, 16905618)
		a = m.M
		I = eN
		goto s
	}
	H = Fn2589(m, n+17)
	a = m.M
	if H == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 19575216
	cv = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < cv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = cv + 1
bB:
	Fn2386(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = n
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(H+n+16))) = uint8(eP)
	cx = H
bC:
	cy = cx
bD:
	I = cy
	goto s
bA:
	cw = Fn4493(m)
	a = m.M
	if cw != 0 {
		cx = cw
		goto bC
	}
	cy = 0
	goto bD
i:
	cH = 1
	aZ = aa + cH
	a0 = Z + n
	cI = a0 + cH
	if k <= cI {
		goto bE
	}
	if aU < 2 {
		goto bx
	}
	aU = aU + -1
	Z = cI
	aa = aZ
	goto bt
bF:
	if 1073741823 < at {
		goto i
	}
	cG = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
	goto i
X:
	Fn2323(m, h)
	a = m.M
	goto b
bz:
	cB = 16
	aW = I + cB
	*(*int32)(unsafe.Add(a, uint32(h+20))) = aW
	*(*int32)(unsafe.Add(a, uint32(h+cB))) = aW
	cC = 8
	eQ = *(*int32)(unsafe.Add(a, uint32(I+cC)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = eQ
	*(*int32)(unsafe.Add(a, uint32(h+cC))) = n
	if aV == 0 {
		goto t
	}
	if n == 0 {
		goto t
	}
	if n == 0 {
		goto t
	}
	base.MemoryCopy(m, aW, aV, n)
t:
	if !(11 < aa) {
		eR = *(*int32)(unsafe.Add(a, uint32(g+12)))
		*(*int32)(unsafe.Add(a, uint32(eR+aa<<2))) = h
		goto i
	}
	if h == 0 {
		goto Y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+84)))
	if eT&33554432 == 0 {
		goto Y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cD + 1
bG:
	eU = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cE = g + 8
	aX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eU <= aX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = aX + 1
	eV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(eV+aX<<2))) = h
	aY = 0
Z:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY == 0 {
		goto bF
	}
	if 1073741823 < at {
		goto b
	}
	cF = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto b
	}
	goto X
Y:
	Fn4503(m, 16937432, 569)
	a = m.M
	aY = -1
	goto Z
bH:
	eW = Fn1700(m, g, h)
	a = m.M
	aY = eW
	goto Z
bE:
	z = a0 + 1
	A = aZ
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = cX
	aA = g
	goto m
bo:
	c = Fn2328(m, 19573120)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 0
	if -1 < v {
		goto bI
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, eZ, 16883995)
	a = m.M
	K = eY
u:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = K
	if K != 0 {
		goto bJ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
bI:
	if v == 0 {
		K = 19690960
		goto u
	}
	if !(uint32(v) < 2147483631) {
		e0 = 0
		e1 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, e1, 16905618)
		a = m.M
		K = e0
		goto u
	}
	J = Fn2589(m, v+17)
	a = m.M
	if J == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 19575216
	cK = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < cK {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = cK + 1
bL:
	Fn2386(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(J+8))) = v
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(J+v+16))) = uint8(e2)
	cM = J
bM:
	cN = cM
bN:
	K = cN
	goto u
bK:
	cL = Fn4493(m)
	a = m.M
	if cL != 0 {
		cM = cL
		goto bM
	}
	cN = 0
	goto bN
bJ:
	cQ = 16
	a1 = K + cQ
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a1
	*(*int32)(unsafe.Add(a, uint32(c+cQ))) = a1
	cR = 8
	e3 = *(*int32)(unsafe.Add(a, uint32(K+cR)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e3
	*(*int32)(unsafe.Add(a, uint32(c+cR))) = v
	if k == z {
		goto v
	}
	cS = y + z
	if cS == 0 {
		goto v
	}
	if v == 0 {
		goto v
	}
	base.MemoryCopy(m, a1, cS, v)
v:
	if 11 < A {
		goto bO
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e4+A<<2))) = c
w:
	cX = A + 1
	goto U
bO:
	if c == 0 {
		goto aa
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+84)))
	if e6&33554432 == 0 {
		goto aa
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bP:
	e7 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cU = g + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if e7 <= a2 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = a2 + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e8+a2<<2))) = c
	a3 = 0
ab:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 == 0 {
		goto bR
	}
	if 1073741823 < au {
		goto b
	}
	cV = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
aa:
	Fn4503(m, 16937432, 569)
	a = m.M
	a3 = -1
	goto ab
bQ:
	e9 = Fn1700(m, g, c)
	a = m.M
	a3 = e9
	goto ab
bR:
	if 1073741823 < au {
		goto w
	}
	cW = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto w
	}
	Fn2323(m, c)
	a = m.M
	goto w
aD:
	cZ = l
	goto aE
aF:
	c0 = 0
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[12])))
	if aw == c0 {
		goto bS
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[12]))) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[13]))) = fb + -1
	Fn2386(m, aw)
	a = m.M
	s = aw
bT:
	if ab != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
bV:
	c6 = *(*int32)(unsafe.Add(a, _consts[11]))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+3836)))
	c8 = c7 + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	a4 = s + -8
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4
	da = s + -4
	fd = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = c9 | fd&3
	*(*int32)(unsafe.Add(a, uint32(s+16))) = ab
	*(*int32)(unsafe.Add(a, uint32(s+8))) = ab
	db = c6 + 3824
	fe = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = fe + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = c7
	*(*int32)(unsafe.Add(a, uint32(c8))) = a4
	i = s
	goto J
ac:
	i = c5
	goto J
bS:
	c1 = Fn4588(m, 19608672)
	a = m.M
	if c1 == 0 {
		c5 = c0
		goto ac
	}
	s = c1
	goto bT
bU:
	c2 = Fn2580(m, ab, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = c2
	if c2 != 0 {
		goto bV
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto ad
	}
	Fn2323(m, s)
	a = m.M
ad:
	fc = Fn4493(m)
	a = m.M
	c5 = fc
	goto ac
aG:
	a5 = 0
	ac = a5
	ax = a5
	a6 = a5
bW:
	a7 = y + ac
	p = Fn738(m, a7, k-ac, cd, aS, -1, 1)
	a = m.M
	if p < 0 {
		ad = ac
		ae = ax
		goto K
	}
	j = Fn2328(m, 19573120)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 0
	if -1 < p {
		goto bX
	}
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, fg, 16883995)
	a = m.M
	N = ff
x:
	*(*int32)(unsafe.Add(a, uint32(j+28))) = N
	if N != 0 {
		goto bY
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di == 0 {
		goto ae
	}
	goto c
bZ:
	ad = dp
	ae = t
	goto K
bX:
	if p == 0 {
		N = 19690960
		goto x
	}
	if !(uint32(p) < 2147483631) {
		fh = 0
		fi = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, fi, 16905618)
		a = m.M
		N = fh
		goto x
	}
	L = Fn2589(m, p+17)
	a = m.M
	if L == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 19575216
	dd = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < dd {
		goto b1
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = dd + 1
b1:
	Fn2386(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(L+8))) = p
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(L+p+16))) = uint8(fj)
	df = L
b2:
	dg = df
b3:
	N = dg
	goto x
b0:
	de = Fn4493(m)
	a = m.M
	if de != 0 {
		df = de
		goto b2
	}
	dg = 0
	goto b3
j:
	dp = ac + aS + p
	dq = ax + 1
	if t != dq {
		ac = dp
		ax = dq
		a6 = a6 + 4
		goto bW
	}
	goto bZ
b4:
	if 1073741823 < ay {
		goto j
	}
	do = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
	goto j
ae:
	Fn2323(m, j)
	a = m.M
	goto c
bY:
	dj = 16
	a8 = N + dj
	*(*int32)(unsafe.Add(a, uint32(j+20))) = a8
	*(*int32)(unsafe.Add(a, uint32(j+dj))) = a8
	dk = 8
	fk = *(*int32)(unsafe.Add(a, uint32(N+dk)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = fk
	*(*int32)(unsafe.Add(a, uint32(j+dk))) = p
	if a7 == 0 {
		goto y
	}
	if p == 0 {
		goto y
	}
	if p == 0 {
		goto y
	}
	base.MemoryCopy(m, a8, a7, p)
y:
	if !(11 < uint32(ax)) {
		fl = *(*int32)(unsafe.Add(a, uint32(i+12)))
		*(*int32)(unsafe.Add(a, uint32(fl+a6))) = j
		goto j
	}
	if j == 0 {
		goto af
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i+4)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+84)))
	if fn&33554432 == 0 {
		goto af
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dl + 1
b5:
	fo = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dm = i + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if fo <= a9 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = a9 + 1
	fp = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(fp+a9<<2))) = j
	ba = 0
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if ba == 0 {
		goto b4
	}
	if 1073741823 < ay {
		goto c
	}
	dn = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto c
	}
	goto ae
af:
	Fn4503(m, 16937432, 569)
	a = m.M
	ba = -1
	goto ag
b6:
	fq = Fn1700(m, i, j)
	a = m.M
	ba = fq
	goto ag
aH:
	d = Fn2328(m, 19573120)
	a = m.M
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 0
	if -1 < w {
		goto b7
	}
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ft, 16883995)
	a = m.M
	P = fs
z:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = P
	if P != 0 {
		goto b8
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto c
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
b7:
	if w == 0 {
		P = 19690960
		goto z
	}
	if !(uint32(w) < 2147483631) {
		fu = 0
		fv = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, fv, 16905618)
		a = m.M
		P = fu
		goto z
	}
	O = Fn2589(m, w+17)
	a = m.M
	if O == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 19575216
	dr = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < dr {
		goto ca
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = dr + 1
ca:
	Fn2386(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(O+8))) = w
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(O+w+16))) = uint8(fw)
	dt = O
cb:
	du = dt
cc:
	P = du
	goto z
b9:
	ds = Fn4493(m)
	a = m.M
	if ds != 0 {
		dt = ds
		goto cb
	}
	du = 0
	goto cc
b8:
	dx = 16
	bb = P + dx
	*(*int32)(unsafe.Add(a, uint32(d+20))) = bb
	*(*int32)(unsafe.Add(a, uint32(d+dx))) = bb
	dy = 8
	fx = *(*int32)(unsafe.Add(a, uint32(P+dy)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = fx
	*(*int32)(unsafe.Add(a, uint32(d+dy))) = w
	if k == ad {
		goto A
	}
	dz = y + ad
	if dz == 0 {
		goto A
	}
	if w == 0 {
		goto A
	}
	base.MemoryCopy(m, bb, dz, w)
A:
	if 11 < uint32(ae) {
		goto cd
	}
	fy = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(fy+ae<<2))) = d
B:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ae + 1
	aA = i
	goto m
cd:
	if d == 0 {
		goto ah
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+84)))
	if fA&33554432 == 0 {
		goto ah
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dA + 1
ce:
	fB = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dB = i + 8
	bc = *(*int32)(unsafe.Add(a, uint32(dB)))
	if fB <= bc {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = bc + 1
	fC = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(fC+bc<<2))) = d
	bd = 0
ai:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd == 0 {
		goto cg
	}
	if 1073741823 < az {
		goto c
	}
	dC = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
ah:
	Fn4503(m, 16937432, 569)
	a = m.M
	bd = -1
	goto ai
cf:
	fD = Fn1700(m, i, d)
	a = m.M
	bd = fD
	goto ai
cg:
	if 1073741823 < az {
		goto B
	}
	dD = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	if dD != 0 {
		goto B
	}
	Fn2323(m, d)
	a = m.M
	goto B
aA:
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		Q = 0
		goto d
	}
	Fn2323(m, e)
	a = m.M
	Q = 0
	goto d
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var an, d, H, ao, I, ap, J, t, aq, ar, K, as, L, at, au, av int32
	var aw, u, N, ax, ay, O, P, Q, b, az, o, aA, p, aB, R, q int32
	var aC, v, j, S, T, U, V, w, W, X, Y, x, Z, aa, aD, k int32
	var c, y, aE, aF, z, ab, A, aG, ac, aH, f, ad, r, s, aI, ae int32
	var aJ, af, ag, l, ah, aK, aL, B, aM, C, ai, g, D, aN, aO, E int32
	var F, aP, aQ, aR, aS, aT, h, aj, aU, ak, n, G, i, al, e int32
	var am float64
	_, _, _, _ = aw, ax, ay, aG
	an = m.G0
	d = an - 48
	m.G0 = d
	am = Fn1450(m, l0)
	a = m.M
	if base.F64_ne(am, float64(-1)) != 0 {
		goto h
	}
	H = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if I == H {
		J = H
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ap
m:
	if J == 0 {
		goto h
	}
	t = 0
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if K == t {
		L = t
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = as
n:
	at = Fn4470(m, L, aq)
	a = m.M
	if at == 0 {
		e = t
		goto a
	}
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = Fn4454(m, av, 16952509, d+32)
	a = m.M
	e = au
a:
	m.G0 = d + 48
	return e
h:
	O = 0
	if l4 < O {
		goto p
	}
	P = l4
q:
	Q = 0
	b = Fn5795(m, am, base.I32_extend8_s(l5), P, int32(uint32(l3)>>1)&4, Q)
	a = m.M
	if b == Q {
		e = O
		goto a
	}
	if b&3 == 0 {
		j = b
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 0 {
		goto r
	}
	c = b - b
s:
	if l7 == 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l7+256)))
	if y == 0 {
		z = l7
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if aE == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y+20)))
	z = aF
i:
	ab = 0
	if c == ab {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l7+260)))
	if c < 0 {
		goto v
	}
	if A^2147483647 < c {
		goto w
	}
	f = A + c
x:
	ad = 256
	r = l7 + ad
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		ae = ad
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s+8)))
	ae = aI
y:
	if f <= ae {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l7+268)))
	if aJ == 0 {
		l = f
		goto z
	}
	af = base.I32_div_s(f, int32(4))
	if af^2147483647 < f {
		goto A
	}
	ag = af
B:
	l = ag + f
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if s == 0 {
		goto C
	}
	if ah == 0 {
		goto D
	}
	aK = Fn673(m, s, l)
	a = m.M
	if aK == 0 {
		goto f
	}
	g = -1
b:
	if g < 0 {
		goto E
	}
	D = *(*int32)(unsafe.Add(a, uint32(l7+256)))
	if D == 0 {
		E = l7
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if aN == 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D+20)))
	E = aO
k:
	F = E + (l8 - z)
	if F != 0 {
		goto G
	}
E:
	Fn2582(m, b)
	a = m.M
	e = ab
	goto a
o:
	u = 0
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	if !(l1 < u) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l5
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		ax = Fn4454(m, N, 16952452, d)
		a = m.M
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l5
	ay = Fn4454(m, N, 16952399, d+16)
	a = m.M
	e = u
	goto a
p:
	P = 6
	goto q
d:
	c = k - b
	goto s
c:
	S = j + -5
	T = j + -4
H:
	U = 4
	V = S + U
	w = T + U
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = w
		goto H
	}
	Y = V
	x = w
I:
	Z = 1
	aa = Y + Z
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aD != 0 {
		Y = aa
		x = x + Z
		goto I
	}
	k = aa
	goto d
r:
	o = b + 1
	if o&3 == 0 {
		j = o
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aA == 0 {
		k = o
		goto d
	}
	p = b + 2
	if p&3 == 0 {
		j = p
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aB == 0 {
		k = p
		goto d
	}
	R = 3
	q = b + R
	if q&R == 0 {
		j = q
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aC == 0 {
		k = q
		goto d
	}
	v = b + 4
	if v&3 != 0 {
		k = v
		goto d
	}
	j = v
	goto c
t:
	if -1 < c {
		goto J
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aQ, 16883995)
	a = m.M
	i = aP
e:
	Fn2582(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l6))) = i
	if i != 0 {
		goto K
	}
	al = 0
L:
	e = al
	goto a
u:
	z = y + 16
	goto i
G:
	if c == 0 {
		goto M
	}
	base.MemoryCopy(m, F, b, c)
M:
	Fn2582(m, b)
	a = m.M
	e = F + c
	goto a
j:
	g = 0
	goto b
v:
	ac = A + c
	if -1 < ac {
		f = ac
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aH, 16883831)
	a = m.M
	g = -1
	goto b
w:
	aG = Fn4493(m)
	a = m.M
	g = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l7+260))) = f
	goto j
A:
	ag = 0
	goto B
C:
	if ah == 0 {
		goto N
	}
	B = Fn670(m, 0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	if B != 0 {
		goto O
	}
	g = -1
	goto b
D:
	aL = Fn816(m, r, l)
	a = m.M
	if aL == 0 {
		goto f
	}
	g = -1
	goto b
l:
	base.MemoryCopy(m, ai, l7, int32(256))
	goto f
N:
	C = Fn770(m, 0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	if C != 0 {
		goto P
	}
	g = -1
	goto b
O:
	aM = *(*int32)(unsafe.Add(a, uint32(B+20)))
	ai = aM
	goto l
P:
	ai = C + 16
	goto l
F:
	E = D + 16
	goto k
J:
	if b == 0 {
		goto Q
	}
	if c == 1 {
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		i = aR*24 + 19690980
		goto e
	}
Q:
	if c == 0 {
		i = 19690960
		goto e
	}
	if !(uint32(c) < 2147483631) {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, aT, 16905618)
		a = m.M
		i = aS
		goto e
	}
	h = Fn2589(m, c+17)
	a = m.M
	if h == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = aj + 1
S:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c+16))) = uint8(aU)
	n = h
T:
	if b == 0 {
		G = n
		goto g
	}
	if c == 0 {
		G = n
		goto g
	}
	base.MemoryCopy(m, n+16, b, c)
	i = n
	goto e
g:
	i = G
	goto e
R:
	ak = Fn4493(m)
	a = m.M
	if ak != 0 {
		n = ak
		goto T
	}
	G = 0
	goto g
K:
	al = l8
	goto L
}
func Fn1237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cF, w, x, cG, cH, aZ, v, a0, a1, a2, a3, a4, S, a5, cI, a6 int32
	var cJ, T, b, a7, U, V, cK, cL, cM, a8, a9, cN, W, y, ba, bb int32
	var c, bc, X, Y, cO, cP, cQ, bd, be, cR, Z, z, bf, bg, d, bh int32
	var aa, ab, cS, cT, cU, bi, bj, cV, ac, A, bk, bl, e, bm, ad, ae int32
	var cW, cX, cY, bn, bo, cZ, af, B, bp, bq, f, br, ag, ah, c0, c1 int32
	var c2, bs, bt, c3, ai, C, bu, bv, g, bw, aj, ak, c4, c5, c6, bx int32
	var by, c7, al, D, bz, bA, h, bB, am, an, c8, c9, da, bC, bD, db int32
	var ao, E, bE, bF, i, bG, ap, aq, dc, dd, de, bH, bI, df, ar, F int32
	var bJ, bK, j, bL, as, at, dg, dh, di, bM, bN, dj, au, G, bO, bP int32
	var k, bQ, av, aw, dk, dl, dm, bR, bS, dn, ax, H, bT, bU, l, bV int32
	var ay, az, do, dp, dq, bW, bX, dr, aA, I, bY, bZ, n, b0, aB, aC int32
	var ds, dt, du, b1, b2, dv, aD, J, b3, b4, o, b5, aE, aF, dw, dx int32
	var dy, b6, b7, dz, aG, K, b8, b9, p, ca, aH, aI, dA, dB, dC, cb int32
	var cc, dD, aJ, L, cd, ce, q, cf, aK, aL, dE, dF, dG, cg, ch, dH int32
	var aM, N, ci, cj, r, ck, aN, aO, dI, dJ, dK, cl, cm, dL, aP, O int32
	var cn, co, s, cp, aQ, aR, dM, dN, dO, cq, cr, dP, aS, P, cs, ct int32
	var t, cu, aT, aU, dQ, dR, dS, cv, cw, dT, aV, Q, cx, cy, u, cz int32
	var aW, aX, dU, dV, dW, cA, cB, dX, aY, R, cC, cD int32
	var cE int64
	cF = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	if x == cF {
		goto af
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15]))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))) = cH + -1
	Fn2386(m, x)
	a = m.M
	v = x
ag:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[11]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+3836)))
	a3 = a2 + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	S = v + -8
	*(*int32)(unsafe.Add(a, uint32(a4))) = S
	a5 = v + -4
	cI = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 | cI&3
	*(*int32)(unsafe.Add(a, uint32(v+28))) = a0
	*(*int32)(unsafe.Add(a, uint32(v+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(v+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+8))) = a0
	a6 = a1 + 3824
	cJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	T = v
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17]))) = T
	if T != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
af:
	aZ = Fn4588(m, 19611248)
	a = m.M
	if aZ != 0 {
		v = aZ
		goto ag
	}
	Fn1928(m, 19614452)
	a = m.M
	T = 0
	goto ah
ai:
	b = Fn1784(m, 6)
	a = m.M
	if b == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	V = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if cK&32 != 0 {
		goto aj
	}
	if V == 19614240 {
		goto ak
	}
	cL = Fn2866(m, V, 19614240)
	a = m.M
	if cL == 0 {
		goto al
	}
ak:
	cM = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cM, 16789825)
	a = m.M
	W = -1
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if W == 0 {
		goto am
	}
	if 1073741823 < y {
		goto a
	}
	ba = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
am:
	if 1073741823 < y {
		goto u
	}
	bb = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	if bb != 0 {
		goto u
	}
	Fn2323(m, b)
	a = m.M
u:
	c = Fn1784(m, 7)
	a = m.M
	if c == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	Y = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if cO&32 != 0 {
		goto an
	}
	if Y == 19614240 {
		goto ao
	}
	cP = Fn2866(m, Y, 19614240)
	a = m.M
	if cP == 0 {
		goto ap
	}
ao:
	cQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cQ, 16789825)
	a = m.M
	Z = -1
v:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == 0 {
		goto aq
	}
	if 1073741823 < z {
		goto b
	}
	bf = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 1
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a9 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a9 + 1
as:
	cN = Fn1946(m, a7, b, U)
	a = m.M
	W = cN
	goto t
al:
	Fn4503(m, 16937485, 2799)
	a = m.M
	W = -1
	goto t
aq:
	if 1073741823 < z {
		goto w
	}
	bg = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto w
	}
	Fn2323(m, c)
	a = m.M
w:
	d = Fn1784(m, 26)
	a = m.M
	if d == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	ab = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if cS&32 != 0 {
		goto at
	}
	if ab == 19614240 {
		goto au
	}
	cT = Fn2866(m, ab, 19614240)
	a = m.M
	if cT == 0 {
		goto av
	}
au:
	cU = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cU, 16789825)
	a = m.M
	ac = -1
x:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		goto aw
	}
	if 1073741823 < A {
		goto c
	}
	bk = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
an:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
ax:
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be + 1
ay:
	cR = Fn1946(m, bc, c, X)
	a = m.M
	Z = cR
	goto v
ap:
	Fn4503(m, 16937485, 2799)
	a = m.M
	Z = -1
	goto v
aw:
	if 1073741823 < A {
		goto y
	}
	bl = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto y
	}
	Fn2323(m, d)
	a = m.M
y:
	e = Fn1784(m, 6)
	a = m.M
	if e == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if cW&32 != 0 {
		goto az
	}
	if ae == 19614240 {
		goto aA
	}
	cX = Fn2866(m, ae, 19614240)
	a = m.M
	if cX == 0 {
		goto aB
	}
aA:
	cY = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cY, 16789825)
	a = m.M
	af = -1
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		goto aC
	}
	if 1073741823 < B {
		goto d
	}
	bp = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
at:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
aD:
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
aE:
	cV = Fn1946(m, bh, d, aa)
	a = m.M
	ac = cV
	goto x
av:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ac = -1
	goto x
aC:
	if 1073741823 < B {
		goto A
	}
	bq = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto A
	}
	Fn2323(m, e)
	a = m.M
A:
	f = Fn1784(m, 64)
	a = m.M
	if f == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	ah = *(*int32)(unsafe.Add(a, uint32(br+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if c0&32 != 0 {
		goto aF
	}
	if ah == 19614240 {
		goto aG
	}
	c1 = Fn2866(m, ah, 19614240)
	a = m.M
	if c1 == 0 {
		goto aH
	}
aG:
	c2 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, c2, 16789825)
	a = m.M
	ai = -1
B:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai == 0 {
		goto aI
	}
	if 1073741823 < C {
		goto e
	}
	bu = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
az:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bn + 1
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bo + 1
aK:
	cZ = Fn1946(m, bm, e, ad)
	a = m.M
	af = cZ
	goto z
aB:
	Fn4503(m, 16937485, 2799)
	a = m.M
	af = -1
	goto z
aI:
	if 1073741823 < C {
		goto C
	}
	bv = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto C
	}
	Fn2323(m, f)
	a = m.M
C:
	g = Fn1784(m, 12)
	a = m.M
	if g == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	ak = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if c4&32 != 0 {
		goto aL
	}
	if ak == 19614240 {
		goto aM
	}
	c5 = Fn2866(m, ak, 19614240)
	a = m.M
	if c5 == 0 {
		goto aN
	}
aM:
	c6 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, c6, 16789825)
	a = m.M
	al = -1
D:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if al == 0 {
		goto aO
	}
	if 1073741823 < D {
		goto f
	}
	bz = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bs + 1
aP:
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
aQ:
	c3 = Fn1946(m, br, f, ag)
	a = m.M
	ai = c3
	goto B
aH:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ai = -1
	goto B
aO:
	if 1073741823 < D {
		goto E
	}
	bA = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto E
	}
	Fn2323(m, g)
	a = m.M
E:
	h = Fn1784(m, 13)
	a = m.M
	if h == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	am = *(*int32)(unsafe.Add(a, _consts[21]))
	an = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if c8&32 != 0 {
		goto aR
	}
	if an == 19614240 {
		goto aS
	}
	c9 = Fn2866(m, an, 19614240)
	a = m.M
	if c9 == 0 {
		goto aT
	}
aS:
	da = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, da, 16789825)
	a = m.M
	ao = -1
F:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao == 0 {
		goto aU
	}
	if 1073741823 < E {
		goto g
	}
	bE = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bx + 1
aV:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
aW:
	c7 = Fn1946(m, bw, g, aj)
	a = m.M
	al = c7
	goto D
aN:
	Fn4503(m, 16937485, 2799)
	a = m.M
	al = -1
	goto D
aU:
	if 1073741823 < E {
		goto G
	}
	bF = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto G
	}
	Fn2323(m, h)
	a = m.M
G:
	i = Fn1784(m, 14)
	a = m.M
	if i == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	aq = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if dc&32 != 0 {
		goto aX
	}
	if aq == 19614240 {
		goto aY
	}
	dd = Fn2866(m, aq, 19614240)
	a = m.M
	if dd == 0 {
		goto aZ
	}
aY:
	de = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, de, 16789825)
	a = m.M
	ar = -1
H:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar == 0 {
		goto a0
	}
	if 1073741823 < F {
		goto h
	}
	bJ = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aR:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bC + 1
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
a2:
	db = Fn1946(m, bB, h, am)
	a = m.M
	ao = db
	goto F
aT:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ao = -1
	goto F
a0:
	if 1073741823 < F {
		goto I
	}
	bK = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto I
	}
	Fn2323(m, i)
	a = m.M
I:
	j = Fn1784(m, 15)
	a = m.M
	if j == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	at = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if dg&32 != 0 {
		goto a3
	}
	if at == 19614240 {
		goto a4
	}
	dh = Fn2866(m, at, 19614240)
	a = m.M
	if dh == 0 {
		goto a5
	}
a4:
	di = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, di, 16789825)
	a = m.M
	au = -1
J:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if au == 0 {
		goto a6
	}
	if 1073741823 < G {
		goto i
	}
	bO = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH + 1
a7:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
a8:
	df = Fn1946(m, bG, i, ap)
	a = m.M
	ar = df
	goto H
aZ:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ar = -1
	goto H
a6:
	if 1073741823 < G {
		goto K
	}
	bP = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto K
	}
	Fn2323(m, j)
	a = m.M
K:
	k = Fn1784(m, 20)
	a = m.M
	if k == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	av = *(*int32)(unsafe.Add(a, _consts[24]))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if dk&32 != 0 {
		goto a9
	}
	if aw == 19614240 {
		goto ba
	}
	dl = Fn2866(m, aw, 19614240)
	a = m.M
	if dl == 0 {
		goto bb
	}
ba:
	dm = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dm, 16789825)
	a = m.M
	ax = -1
L:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if ax == 0 {
		goto bc
	}
	if 1073741823 < H {
		goto j
	}
	bT = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
a3:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
bd:
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
be:
	dj = Fn1946(m, bL, j, as)
	a = m.M
	au = dj
	goto J
a5:
	Fn4503(m, 16937485, 2799)
	a = m.M
	au = -1
	goto J
bc:
	if 1073741823 < H {
		goto M
	}
	bU = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	if bU != 0 {
		goto M
	}
	Fn2323(m, k)
	a = m.M
M:
	l = Fn1784(m, 44)
	a = m.M
	if l == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	ay = *(*int32)(unsafe.Add(a, _consts[25]))
	az = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if do&32 != 0 {
		goto bf
	}
	if az == 19614240 {
		goto bg
	}
	dp = Fn2866(m, az, 19614240)
	a = m.M
	if dp == 0 {
		goto bh
	}
bg:
	dq = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dq, 16789825)
	a = m.M
	aA = -1
N:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if aA == 0 {
		goto bi
	}
	if 1073741823 < I {
		goto k
	}
	bY = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto k
	}
	Fn2323(m, l)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
a9:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bR + 1
bj:
	bS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bS {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bS + 1
bk:
	dn = Fn1946(m, bQ, k, av)
	a = m.M
	ax = dn
	goto L
bb:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ax = -1
	goto L
bi:
	if 1073741823 < I {
		goto O
	}
	bZ = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		goto O
	}
	Fn2323(m, l)
	a = m.M
O:
	n = Fn1784(m, 31)
	a = m.M
	if n == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aB = *(*int32)(unsafe.Add(a, _consts[26]))
	aC = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if ds&32 != 0 {
		goto bl
	}
	if aC == 19614240 {
		goto bm
	}
	dt = Fn2866(m, aC, 19614240)
	a = m.M
	if dt == 0 {
		goto bn
	}
bm:
	du = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, du, 16789825)
	a = m.M
	aD = -1
P:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if aD == 0 {
		goto bo
	}
	if 1073741823 < J {
		goto l
	}
	b3 = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bf:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bW + 1
bp:
	bX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bX {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bX + 1
bq:
	dr = Fn1946(m, bV, l, ay)
	a = m.M
	aA = dr
	goto N
bh:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aA = -1
	goto N
bo:
	if 1073741823 < J {
		goto Q
	}
	b4 = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Q
	}
	Fn2323(m, n)
	a = m.M
Q:
	o = Fn1784(m, 54)
	a = m.M
	if o == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, _consts[27]))
	aF = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aF+87))))
	if dw&32 != 0 {
		goto br
	}
	if aF == 19614240 {
		goto bs
	}
	dx = Fn2866(m, aF, 19614240)
	a = m.M
	if dx == 0 {
		goto bt
	}
bs:
	dy = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dy, 16789825)
	a = m.M
	aG = -1
R:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if aG == 0 {
		goto bu
	}
	if 1073741823 < K {
		goto m
	}
	b8 = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto m
	}
	Fn2323(m, o)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bl:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b1 + 1
bv:
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b2 + 1
bw:
	dv = Fn1946(m, b0, n, aB)
	a = m.M
	aD = dv
	goto P
bn:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aD = -1
	goto P
bu:
	if 1073741823 < K {
		goto S
	}
	b9 = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto S
	}
	Fn2323(m, o)
	a = m.M
S:
	p = Fn1784(m, 27)
	a = m.M
	if p == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aH = *(*int32)(unsafe.Add(a, _consts[28]))
	aI = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if dA&32 != 0 {
		goto bx
	}
	if aI == 19614240 {
		goto by
	}
	dB = Fn2866(m, aI, 19614240)
	a = m.M
	if dB == 0 {
		goto bz
	}
by:
	dC = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dC, 16789825)
	a = m.M
	aJ = -1
T:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if aJ == 0 {
		goto bA
	}
	if 1073741823 < L {
		goto n
	}
	cd = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto n
	}
	Fn2323(m, p)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
br:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b6 + 1
bB:
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b7 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7 + 1
bC:
	dz = Fn1946(m, b5, o, aE)
	a = m.M
	aG = dz
	goto R
bt:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aG = -1
	goto R
bA:
	if 1073741823 < L {
		goto U
	}
	ce = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto U
	}
	Fn2323(m, p)
	a = m.M
U:
	q = Fn1784(m, 2)
	a = m.M
	if q == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aK = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aL+87))))
	if dE&32 != 0 {
		goto bD
	}
	if aL == 19614240 {
		goto bE
	}
	dF = Fn2866(m, aL, 19614240)
	a = m.M
	if dF == 0 {
		goto bF
	}
bE:
	dG = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dG, 16789825)
	a = m.M
	aM = -1
V:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM == 0 {
		goto bG
	}
	if 1073741823 < N {
		goto o
	}
	ci = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		goto o
	}
	Fn2323(m, q)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bx:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cb + 1
bH:
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cc {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cc + 1
bI:
	dD = Fn1946(m, ca, p, aH)
	a = m.M
	aJ = dD
	goto T
bz:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aJ = -1
	goto T
bG:
	if 1073741823 < N {
		goto W
	}
	cj = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cj
	if cj != 0 {
		goto W
	}
	Fn2323(m, q)
	a = m.M
W:
	r = Fn1784(m, 63)
	a = m.M
	if r == 0 {
		goto p
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aN = *(*int32)(unsafe.Add(a, _consts[29]))
	aO = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if dI&32 != 0 {
		goto bJ
	}
	if aO == 19614240 {
		goto bK
	}
	dJ = Fn2866(m, aO, 19614240)
	a = m.M
	if dJ == 0 {
		goto bL
	}
bK:
	dK = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dK, 16789825)
	a = m.M
	aP = -1
X:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if aP == 0 {
		goto bM
	}
	if 1073741823 < O {
		goto p
	}
	cn = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto p
	}
	Fn2323(m, r)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bD:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cg + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ch {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ch + 1
bO:
	dH = Fn1946(m, cf, q, aK)
	a = m.M
	aM = dH
	goto V
bF:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aM = -1
	goto V
bM:
	if 1073741823 < O {
		goto Y
	}
	co = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto Y
	}
	Fn2323(m, r)
	a = m.M
Y:
	s = Fn1784(m, 76)
	a = m.M
	if s == 0 {
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aQ = *(*int32)(unsafe.Add(a, _consts[29]))
	aR = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if dM&32 != 0 {
		goto bP
	}
	if aR == 19614240 {
		goto bQ
	}
	dN = Fn2866(m, aR, 19614240)
	a = m.M
	if dN == 0 {
		goto bR
	}
bQ:
	dO = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dO, 16789825)
	a = m.M
	aS = -1
Z:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if aS == 0 {
		goto bS
	}
	if 1073741823 < P {
		goto q
	}
	cs = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto q
	}
	Fn2323(m, s)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bJ:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cl + 1
bT:
	cm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cm + 1
bU:
	dL = Fn1946(m, ck, r, aN)
	a = m.M
	aP = dL
	goto X
bL:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aP = -1
	goto X
bS:
	if 1073741823 < P {
		goto aa
	}
	ct = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		goto aa
	}
	Fn2323(m, s)
	a = m.M
aa:
	t = Fn1784(m, 71)
	a = m.M
	if t == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aT = *(*int32)(unsafe.Add(a, _consts[30]))
	aU = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if dQ&32 != 0 {
		goto bV
	}
	if aU == 19614240 {
		goto bW
	}
	dR = Fn2866(m, aU, 19614240)
	a = m.M
	if dR == 0 {
		goto bX
	}
bW:
	dS = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dS, 16789825)
	a = m.M
	aV = -1
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if aV == 0 {
		goto bY
	}
	if 1073741823 < Q {
		goto r
	}
	cx = Q + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto r
	}
	Fn2323(m, t)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bP:
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cq + 1
bZ:
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cr {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cr + 1
b0:
	dP = Fn1946(m, cp, s, aQ)
	a = m.M
	aS = dP
	goto Z
bR:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aS = -1
	goto Z
bY:
	if 1073741823 < Q {
		goto ac
	}
	cy = Q + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		goto ac
	}
	Fn2323(m, t)
	a = m.M
ac:
	u = Fn1784(m, 73)
	a = m.M
	if u == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	aW = *(*int32)(unsafe.Add(a, _consts[31]))
	aX = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if dU&32 != 0 {
		goto b1
	}
	if aX == 19614240 {
		goto b2
	}
	dV = Fn2866(m, aX, 19614240)
	a = m.M
	if dV == 0 {
		goto b3
	}
b2:
	dW = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dW, 16789825)
	a = m.M
	aY = -1
ad:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if aY == 0 {
		goto b4
	}
	if 1073741823 < R {
		goto s
	}
	cC = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto s
	}
	Fn2323(m, u)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16992107
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16890813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bV:
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cv + 1
b5:
	cw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cw {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cw + 1
b6:
	dT = Fn1946(m, cu, t, aT)
	a = m.M
	aV = dT
	goto ab
bX:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aV = -1
	goto ab
b4:
	if 1073741823 < R {
		goto ae
	}
	cD = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto ae
	}
	Fn2323(m, u)
	a = m.M
ae:
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	return
b1:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cA + 1
b7:
	cB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cB {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cB + 1
b8:
	dX = Fn1946(m, cz, u, aW)
	a = m.M
	aY = dX
	goto ad
b3:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aY = -1
	goto ad
}
func Fn2491(m *base.Module, l0 int32) {
	a := m.M
	var H, a7, I, a8, a9, J, ba, c, d, K, L, bb, N, bc, bd, O int64
	var be, e, f, P, Q, bf, R, bg, bh, S, bi, g, h, T, U, bj int64
	var V, bk, W, bl, X, bm, bn, Y, bo, i, j, Z, aa, bp, ab, bq int64
	var br, ac, bs, k, l, ad, ae, bt, af, bu, bv, ag, bw, n, o, ah int64
	var ai, bx, aj, by, bz, ak, bA, p, q, al, am, bB, an, bC, bD, ao int64
	var bE, r, s, ap, aq, bF, ar, bG, bH, as, bI, t, u, at, au, bJ int64
	var av, bK, aw, bL, ax, bM, ay, bN, az, bO, aA, bP, aB, bQ, aC, bR int64
	var aD, bS, aE, bT, aF, bU, aG, bV, aH, bW, aI, bX, aJ, bY, bZ, aK int64
	var b0, v, w, aL, aM, b1, aN, b2, b3, aO, b4, x, y, aP, aQ, b5 int64
	var aR, b6, b7, aS, b8, z, A, aT, aU, b9, aV, ca, cb, aW, cc, B int64
	var C, aX, aY, cd, aZ, ce, a0, cf, a1, cg, a2, ch, a3, ci, cj, a4 int64
	var ck, D, E, a5 int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, F, b, G, a6 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6
	_, _, _, _, _, _, _, _, _, _, _ = c7, c8, c9, da, db, dc, dd, de, df, dg, dh
	if l0 == 19620544 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if H == 0 {
		goto b
	}
	cl = 0
	a7 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, _consts[32])) = a7 + H
b:
	cm = 0
	I = *(*int64)(unsafe.Add(a, _consts[33]))
	a8 = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, _consts[33])) = I + a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	J = I + a9
	ba = *(*int64)(unsafe.Add(a, _consts[34]))
	c = ba
c:
	if J <= c {
		goto d
	}
	cn = 0
	d = *(*int64)(unsafe.Add(a, _consts[34]))
	if d == c {
		goto e
	}
	K = d
f:
	*(*int64)(unsafe.Add(a, _consts[34])) = K
	if d != c {
		c = d
		goto c
	}
d:
	L = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	if L == 0 {
		goto g
	}
	co = 0
	bb = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[35])) = bb + L
g:
	cp = 0
	N = *(*int64)(unsafe.Add(a, _consts[36]))
	bc = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	*(*int64)(unsafe.Add(a, _consts[36])) = N + bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	O = N + bd
	be = *(*int64)(unsafe.Add(a, _consts[37]))
	e = be
h:
	if O <= e {
		goto i
	}
	cq = 0
	f = *(*int64)(unsafe.Add(a, _consts[37]))
	if f == e {
		goto j
	}
	P = f
k:
	*(*int64)(unsafe.Add(a, _consts[37])) = P
	if f != e {
		e = f
		goto h
	}
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if Q == 0 {
		goto l
	}
	cr = 0
	bf = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = bf + Q
l:
	cs = 0
	R = *(*int64)(unsafe.Add(a, _consts[39]))
	bg = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	*(*int64)(unsafe.Add(a, _consts[39])) = R + bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	S = R + bh
	bi = *(*int64)(unsafe.Add(a, _consts[40]))
	g = bi
m:
	if S <= g {
		goto n
	}
	ct = 0
	h = *(*int64)(unsafe.Add(a, _consts[40]))
	if h == g {
		goto o
	}
	T = h
p:
	*(*int64)(unsafe.Add(a, _consts[40])) = T
	if h != g {
		g = h
		goto m
	}
n:
	U = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if U == 0 {
		goto q
	}
	cu = 0
	bj = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[41])) = bj + U
q:
	V = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if V == 0 {
		goto r
	}
	cv = 0
	bk = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[42])) = bk + V
r:
	W = *(*int64)(unsafe.Add(a, uint32(l0+96)))
	if W == 0 {
		goto s
	}
	cw = 0
	bl = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = bl + W
s:
	cx = 0
	X = *(*int64)(unsafe.Add(a, _consts[44]))
	bm = *(*int64)(unsafe.Add(a, uint32(l0+112)))
	*(*int64)(unsafe.Add(a, _consts[44])) = X + bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0+104)))
	Y = X + bn
	bo = *(*int64)(unsafe.Add(a, _consts[45]))
	i = bo
t:
	if Y <= i {
		goto u
	}
	cy = 0
	j = *(*int64)(unsafe.Add(a, _consts[45]))
	if j == i {
		goto v
	}
	Z = j
w:
	*(*int64)(unsafe.Add(a, _consts[45])) = Z
	if j != i {
		i = j
		goto t
	}
u:
	aa = *(*int64)(unsafe.Add(a, uint32(l0+120)))
	if aa == 0 {
		goto x
	}
	cz = 0
	bp = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, _consts[46])) = bp + aa
x:
	cA = 0
	ab = *(*int64)(unsafe.Add(a, _consts[47]))
	bq = *(*int64)(unsafe.Add(a, uint32(l0+136)))
	*(*int64)(unsafe.Add(a, _consts[47])) = ab + bq
	br = *(*int64)(unsafe.Add(a, uint32(l0+128)))
	ac = ab + br
	bs = *(*int64)(unsafe.Add(a, _consts[48]))
	k = bs
y:
	if ac <= k {
		goto z
	}
	cB = 0
	l = *(*int64)(unsafe.Add(a, _consts[48]))
	if l == k {
		goto A
	}
	ad = l
B:
	*(*int64)(unsafe.Add(a, _consts[48])) = ad
	if l != k {
		k = l
		goto y
	}
z:
	ae = *(*int64)(unsafe.Add(a, uint32(l0+144)))
	if ae == 0 {
		goto C
	}
	cC = 0
	bt = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, _consts[49])) = bt + ae
C:
	cD = 0
	af = *(*int64)(unsafe.Add(a, _consts[50]))
	bu = *(*int64)(unsafe.Add(a, uint32(l0+160)))
	*(*int64)(unsafe.Add(a, _consts[50])) = af + bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0+152)))
	ag = af + bv
	bw = *(*int64)(unsafe.Add(a, _consts[51]))
	n = bw
D:
	if ag <= n {
		goto E
	}
	cE = 0
	o = *(*int64)(unsafe.Add(a, _consts[51]))
	if o == n {
		goto F
	}
	ah = o
G:
	*(*int64)(unsafe.Add(a, _consts[51])) = ah
	if o != n {
		n = o
		goto D
	}
E:
	ai = *(*int64)(unsafe.Add(a, uint32(l0+168)))
	if ai == 0 {
		goto H
	}
	cF = 0
	bx = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[52])) = bx + ai
H:
	cG = 0
	aj = *(*int64)(unsafe.Add(a, _consts[53]))
	by = *(*int64)(unsafe.Add(a, uint32(l0+184)))
	*(*int64)(unsafe.Add(a, _consts[53])) = aj + by
	bz = *(*int64)(unsafe.Add(a, uint32(l0+176)))
	ak = aj + bz
	bA = *(*int64)(unsafe.Add(a, _consts[54]))
	p = bA
I:
	if ak <= p {
		goto J
	}
	cH = 0
	q = *(*int64)(unsafe.Add(a, _consts[54]))
	if q == p {
		goto K
	}
	al = q
L:
	*(*int64)(unsafe.Add(a, _consts[54])) = al
	if q != p {
		p = q
		goto I
	}
J:
	am = *(*int64)(unsafe.Add(a, uint32(l0+192)))
	if am == 0 {
		goto M
	}
	cI = 0
	bB = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = bB + am
M:
	cJ = 0
	an = *(*int64)(unsafe.Add(a, _consts[56]))
	bC = *(*int64)(unsafe.Add(a, uint32(l0+208)))
	*(*int64)(unsafe.Add(a, _consts[56])) = an + bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0+200)))
	ao = an + bD
	bE = *(*int64)(unsafe.Add(a, _consts[57]))
	r = bE
N:
	if ao <= r {
		goto O
	}
	cK = 0
	s = *(*int64)(unsafe.Add(a, _consts[57]))
	if s == r {
		goto P
	}
	ap = s
Q:
	*(*int64)(unsafe.Add(a, _consts[57])) = ap
	if s != r {
		r = s
		goto N
	}
O:
	aq = *(*int64)(unsafe.Add(a, uint32(l0+216)))
	if aq == 0 {
		goto R
	}
	cL = 0
	bF = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[58])) = bF + aq
R:
	cM = 0
	ar = *(*int64)(unsafe.Add(a, _consts[59]))
	bG = *(*int64)(unsafe.Add(a, uint32(l0+232)))
	*(*int64)(unsafe.Add(a, _consts[59])) = ar + bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0+224)))
	as = ar + bH
	bI = *(*int64)(unsafe.Add(a, _consts[60]))
	t = bI
S:
	if as <= t {
		goto T
	}
	cN = 0
	u = *(*int64)(unsafe.Add(a, _consts[60]))
	if u == t {
		goto U
	}
	at = u
V:
	*(*int64)(unsafe.Add(a, _consts[60])) = at
	if u != t {
		t = u
		goto S
	}
T:
	au = *(*int64)(unsafe.Add(a, uint32(l0+240)))
	if au == 0 {
		goto W
	}
	cO = 0
	bJ = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[61])) = bJ + au
W:
	av = *(*int64)(unsafe.Add(a, uint32(l0+248)))
	if av == 0 {
		goto X
	}
	cP = 0
	bK = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, _consts[62])) = bK + av
X:
	aw = *(*int64)(unsafe.Add(a, uint32(l0+256)))
	if aw == 0 {
		goto Y
	}
	cQ = 0
	bL = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, _consts[63])) = bL + aw
Y:
	ax = *(*int64)(unsafe.Add(a, uint32(l0+264)))
	if ax == 0 {
		goto Z
	}
	cR = 0
	bM = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[64])) = bM + ax
Z:
	ay = *(*int64)(unsafe.Add(a, uint32(l0+272)))
	if ay == 0 {
		goto aa
	}
	cS = 0
	bN = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[65])) = bN + ay
aa:
	az = *(*int64)(unsafe.Add(a, uint32(l0+280)))
	if az == 0 {
		goto ab
	}
	cT = 0
	bO = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, _consts[66])) = bO + az
ab:
	aA = *(*int64)(unsafe.Add(a, uint32(l0+288)))
	if aA == 0 {
		goto ac
	}
	cU = 0
	bP = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, _consts[67])) = bP + aA
ac:
	aB = *(*int64)(unsafe.Add(a, uint32(l0+296)))
	if aB == 0 {
		goto ad
	}
	cV = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, _consts[68])) = bQ + aB
ad:
	aC = *(*int64)(unsafe.Add(a, uint32(l0+304)))
	if aC == 0 {
		goto ae
	}
	cW = 0
	bR = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, _consts[69])) = bR + aC
ae:
	aD = *(*int64)(unsafe.Add(a, uint32(l0+312)))
	if aD == 0 {
		goto af
	}
	cX = 0
	bS = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, _consts[70])) = bS + aD
af:
	aE = *(*int64)(unsafe.Add(a, uint32(l0+320)))
	if aE == 0 {
		goto ag
	}
	cY = 0
	bT = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, _consts[71])) = bT + aE
ag:
	aF = *(*int64)(unsafe.Add(a, uint32(l0+328)))
	if aF == 0 {
		goto ah
	}
	cZ = 0
	bU = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, _consts[72])) = bU + aF
ah:
	aG = *(*int64)(unsafe.Add(a, uint32(l0+336)))
	if aG == 0 {
		goto ai
	}
	c0 = 0
	bV = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, _consts[73])) = bV + aG
ai:
	aH = *(*int64)(unsafe.Add(a, uint32(l0+344)))
	if aH == 0 {
		goto aj
	}
	c1 = 0
	bW = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[74])) = bW + aH
aj:
	aI = *(*int64)(unsafe.Add(a, uint32(l0+352)))
	if aI == 0 {
		goto ak
	}
	c2 = 0
	bX = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, _consts[75])) = bX + aI
ak:
	c3 = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[76]))
	bY = *(*int64)(unsafe.Add(a, uint32(l0+368)))
	*(*int64)(unsafe.Add(a, _consts[76])) = aJ + bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0+360)))
	aK = aJ + bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[77]))
	v = b0
al:
	if aK <= v {
		goto am
	}
	c4 = 0
	w = *(*int64)(unsafe.Add(a, _consts[77]))
	if w == v {
		goto an
	}
	aL = w
ao:
	*(*int64)(unsafe.Add(a, _consts[77])) = aL
	if w != v {
		v = w
		goto al
	}
am:
	aM = *(*int64)(unsafe.Add(a, uint32(l0+376)))
	if aM == 0 {
		goto ap
	}
	c5 = 0
	b1 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, _consts[78])) = b1 + aM
ap:
	c6 = 0
	aN = *(*int64)(unsafe.Add(a, _consts[79]))
	b2 = *(*int64)(unsafe.Add(a, uint32(l0+392)))
	*(*int64)(unsafe.Add(a, _consts[79])) = aN + b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0+384)))
	aO = aN + b3
	b4 = *(*int64)(unsafe.Add(a, _consts[80]))
	x = b4
aq:
	if aO <= x {
		goto ar
	}
	c7 = 0
	y = *(*int64)(unsafe.Add(a, _consts[80]))
	if y == x {
		goto as
	}
	aP = y
at:
	*(*int64)(unsafe.Add(a, _consts[80])) = aP
	if y != x {
		x = y
		goto aq
	}
ar:
	aQ = *(*int64)(unsafe.Add(a, uint32(l0+400)))
	if aQ == 0 {
		goto au
	}
	c8 = 0
	b5 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, _consts[81])) = b5 + aQ
au:
	c9 = 0
	aR = *(*int64)(unsafe.Add(a, _consts[82]))
	b6 = *(*int64)(unsafe.Add(a, uint32(l0+416)))
	*(*int64)(unsafe.Add(a, _consts[82])) = aR + b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l0+408)))
	aS = aR + b7
	b8 = *(*int64)(unsafe.Add(a, _consts[83]))
	z = b8
av:
	if aS <= z {
		goto aw
	}
	da = 0
	A = *(*int64)(unsafe.Add(a, _consts[83]))
	if A == z {
		goto ax
	}
	aT = A
ay:
	*(*int64)(unsafe.Add(a, _consts[83])) = aT
	if A != z {
		z = A
		goto av
	}
aw:
	aU = *(*int64)(unsafe.Add(a, uint32(l0+424)))
	if aU == 0 {
		goto az
	}
	db = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, _consts[84])) = b9 + aU
az:
	dc = 0
	aV = *(*int64)(unsafe.Add(a, _consts[85]))
	ca = *(*int64)(unsafe.Add(a, uint32(l0+440)))
	*(*int64)(unsafe.Add(a, _consts[85])) = aV + ca
	cb = *(*int64)(unsafe.Add(a, uint32(l0+432)))
	aW = aV + cb
	cc = *(*int64)(unsafe.Add(a, _consts[86]))
	B = cc
aA:
	if aW <= B {
		goto aB
	}
	dd = 0
	C = *(*int64)(unsafe.Add(a, _consts[86]))
	if C == B {
		goto aC
	}
	aX = C
aD:
	*(*int64)(unsafe.Add(a, _consts[86])) = aX
	if C != B {
		B = C
		goto aA
	}
aB:
	aY = *(*int64)(unsafe.Add(a, uint32(l0+448)))
	if aY == 0 {
		goto aE
	}
	de = 0
	cd = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[87])) = cd + aY
aE:
	aZ = *(*int64)(unsafe.Add(a, uint32(l0+456)))
	if aZ == 0 {
		goto aF
	}
	df = 0
	ce = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, _consts[88])) = ce + aZ
aF:
	a0 = *(*int64)(unsafe.Add(a, uint32(l0+464)))
	if a0 == 0 {
		goto aG
	}
	dg = 0
	cf = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, _consts[89])) = cf + a0
aG:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0+472)))
	if a1 == 0 {
		goto aH
	}
	dh = 0
	cg = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, _consts[90])) = cg + a1
aH:
	F = 0
aI:
	b = F * 24
	G = l0 + 2384 + b
	a2 = *(*int64)(unsafe.Add(a, uint32(G)))
	if a2 == 0 {
		goto aJ
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = ch + a2
aJ:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	ci = *(*int64)(unsafe.Add(a, uint32(G+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = a3 + ci
	cj = *(*int64)(unsafe.Add(a, uint32(G+8)))
	a4 = a3 + cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	D = ck
aK:
	if a4 <= D {
		goto aL
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if E == D {
		goto aM
	}
	a5 = E
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = a5
	if E != D {
		D = E
		goto aK
	}
aL:
	a6 = F + 1
	if a6 != 74 {
		F = a6
		goto aI
	}
	base.MemoryFill(m, l0, int32(0), int32(4160))
a:
	return
e:
	K = J
	goto f
j:
	P = O
	goto k
o:
	T = S
	goto p
v:
	Z = Y
	goto w
A:
	ad = ac
	goto B
F:
	ah = ag
	goto G
K:
	al = ak
	goto L
P:
	ap = ao
	goto Q
U:
	at = as
	goto V
an:
	aL = aK
	goto ao
as:
	aP = aO
	goto at
ax:
	aT = aS
	goto ay
aC:
	aX = aW
	goto aD
aM:
	a5 = a4
	goto aN
}
func Fn2528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var kF, b, dV, N, kG, J, b1, dW, kH, dX, dY, dZ, P, kI, K, b2 int32
	var d0, kJ, d1, d2, d3, d4, kK, kL, c, b3, d5, d6, kM, kN, kO, kP int32
	var d7, kQ, d8, kR, kS, d9, ea, kT, eb, b4, ec, kU, d, b5, ed, ee int32
	var kV, kW, kX, kY, ef, kZ, eg, k0, k1, eh, ei, k2, ej, O, ek, k3 int32
	var L, b6, el, k4, em, en, eo, ep, k5, k6, e, b7, eq, er, k7, k8 int32
	var k9, la, es, lb, et, lc, ld, eu, ev, le, lf, lg, f, b8, ew, ex int32
	var lh, li, lj, lk, ey, ll, ez, lm, ln, eA, eB, lo, lp, lq, g, b9 int32
	var eC, eD, lr, ls, lt, lu, eE, lv, eF, lw, lx, eG, eH, ly, eI, ca int32
	var eJ, lz, h, cb, eK, eL, lA, lB, lC, lD, eM, lE, eN, lF, lG, eO int32
	var eP, lH, lI, lJ, i, cc, eQ, eR, lK, lL, lM, lN, eS, lO, eT, lP int32
	var lQ, eU, eV, lR, lS, lT, j, cd, eW, eX, lU, lV, lW, lX, eY, lY int32
	var eZ, lZ, l3, e0, e1, l4, e2, ce, e3, l5, k, cf, e4, e5, l6, l7 int32
	var l8, l9, e6, ma, e7, mb, mc, e8, e9, md, me, mf, l, cg, fa, fb int32
	var mg, mh, mi, mj, fc, mk, fd, ml, mm, fe, ff, mn, mo, mp, n, ch int32
	var fg, fh, mq, mr, ms, mt, fi, mu, fj, mv, mw, fk, fl, mx, fm, ci int32
	var fn, my, o, cj, fo, fp, mz, mA, mB, mC, fq, mD, fr, mE, mF, fs int32
	var ft, mG, mH, mI, p, ck, fu, fv, mJ, mK, mL, mM, fw, mN, fx, mO int32
	var mP, fy, fz, mQ, mR, mS, q, cl, fA, fB, mT, mU, mV, mW, fC, mX int32
	var fD, mY, mZ, fE, fF, m0, fG, cm, fH, fI, m1, r, cn, fJ, fK, m2 int32
	var m3, m4, m5, fL, m6, fM, m7, m8, fN, fO, m9, na, nb, s, co, fP int32
	var fQ, nc, nd, ne, nf, fR, ng, fS, nh, ni, fT, fU, nj, nk, nl, t int32
	var cp, fV, fW, nm, nn, no, np, fX, nq, fY, nr, ns, fZ, f0, nt, f1 int32
	var cq, f2, nu, u, cr, f3, f4, nv, nw, nx, ny, f5, nz, f6, nA, nB int32
	var f7, f8, nC, f9, cs, ga, nD, v, ct, gb, gc, nE, nF, nG, nH, gd int32
	var nI, ge, nJ, nK, gf, gg, nL, gh, cu, gi, nM, w, cv, gj, gk, nN int32
	var nO, nP, nQ, gl, nR, gm, nS, nT, gn, gp, nU, gq, cw, gr, nV, x int32
	var cx, gs, gt, nW, nX, nY, nZ, gu, n0, gv, n1, n2, gw, gx, n3, gy int32
	var cy, gz, n4, y, cz, gA, gB, n5, n6, n7, n8, gC, n9, gD, oa, ob int32
	var gE, gF, oc, gG, cA, gH, od, z, cB, gI, gJ, oe, of, og, oh, gK int32
	var oi, gL, oj, ok, gM, gN, ol, gO, cC, gP, om, A, cD, gQ, gR, on int32
	var oo, op, oq, gS, or, gT, os, ot, gU, gV, ou, gW, cE, gX, ov, B int32
	var cF, gY, gZ, ow, ox, oy, oz, g0, oA, g1, oB, oC, g2, g3, oD, g4 int32
	var cG, g5, g6, oE, C, cH, g7, g8, oF, oG, oH, oI, g9, oJ, ha, oK int32
	var oL, hb, hc, oM, hd, cI, he, oN, D, cJ, hf, hg, oO, oP, oQ, oR int32
	var hh, oS, hi, oT, oU, hj, hk, oV, oW, oX, E, cK, hl, hm, oY, oZ int32
	var o0, o1, hn, o2, ho, o3, o4, hp, hq, o5, o6, o7, F, cL, hr, hs int32
	var o8, o9, pa, pb, ht, pc, hu, pd, pe, hv, hw, pf, hx, pg, ph, hy int32
	var aZ, hz, pi, cM, pj, a0, pk, hA, hB, hC, pl, pm, pn, po, hD, aY int32
	var pp, pq, pr, hE, hF, hG, hH, hI, cN, ps, G, cO, hJ, hK, pt, pu int32
	var pv, pw, hL, px, hM, py, pz, hN, hO, pA, hP, hQ, pB, H, cP, hR int32
	var hS, pC, pD, pE, pF, hT, pG, hU, pH, pI, hV, hW, pJ int32
	var pK, cQ, pL, pM, pN, pO, cR, pP, pQ, pR, av, hX, Q, cS, a1, cT int64
	var a2, hY, hZ, h0, h1, aw, h2, R, cU, a3, cV, a4, h3, h4, h5, h6 int64
	var pS, cW, pT, pU, pV, ax, h7, S, cX, a5, cY, a6, h8, h9, ia, ib int64
	var ay, ic, T, cZ, a7, c0, a8, id, ie, ig, ih, az, ii, U, c1, a9 int64
	var c2, ba, ij, ik, il, im, aA, in, V, c3, bb, c4, bc, io, ip, iq int64
	var ir, aB, is, W, c5, bd, c6, be, it, iu, iv, iw, aC, ix, X, c7 int64
	var bf, c8, bg, iy, iz, iA, iB, aD, iC, Y, c9, bh, da, bi, iD, iE int64
	var iF, iG, aE, iH, Z, db, bj, dc, bk, iI, iJ, iK, iL, aF, iM, aa int64
	var dd, bl, de, bm, iN, iO, iP, iQ, aG, iR, ab, df, bn, dg, bo, iS int64
	var iT, iU, iV, aH, iW, ac, dh, bp, di, bq, iX, iY, iZ, i0, aI, i1 int64
	var ad, dj, br, dk, bs, i2, i3, i4, i5, aJ, i6, ae, dl, bt, dm, bu int64
	var i7, i8, i9, ja, aK, jb, af, dn, bv, do, bw, jc, jd, je, jf, aL int64
	var jg, ag, dp, bx, dq, by, jh, ji, jj, jk, aM, jl, ah, dr, bz, ds int64
	var bA, jm, jn, jo, jp, aN, jq, ai, dt, bB, du, bC, jr, js, jt, ju int64
	var aO, jv, aj, dv, bD, dw, bE, jw, jx, jy, jz, aP, jA, ak, dx, bF int64
	var dy, bG, jB, jC, jD, jE, aQ, jF, al, dz, bH, dA, bI, jG, jH, jI int64
	var jJ, aR, jK, am, dB, bJ, dC, bK, jL, jM, jN, jO, aS, jP, an, dD int64
	var bL, dE, bM, jQ, jR, jS, jT, aT, jU, ao, dF, bN, dG, bO, jV, jW int64
	var jX, jY, aU, jZ, ap, dH, bP, dI, bQ, j0, j1, j2, j3, aV, j4, aq int64
	var dJ, bR, dK, bS, j5, j6, j7, j8, aW, j9, ar, dL, bT, dM, bU, ka int64
	var kb, kc, kd, aX, ke, as, dN, bV, dO, bW, kf, kg, kh, ki, kj, pW int64
	var pX, dP, kk, kl, pY, km, kn, ko, pZ, p0, p1, p2, p3, kp, p4, kq int64
	var kr, dQ, ks, kt, I, ku, kv, at, dR, bX, dS, bY, kw, kx, ky, kz int64
	var kA, au, dT, bZ, dU, b0, kB, kC, kD, kE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kM, kO, kP, kQ, kR, kT, kV, kX, kY, kZ, k0, k2, k7, k9, la, lb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lc, le, lh, lj, lk, ll, lm, lo, lr, lt, lu, lv, lw, ly, lA, lC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lD, lE, lF, lH, lK, lM, lN, lO, lP, lR, lU, lW, lX, lY, lZ, l4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l6, l8, l9, ma, mb, md, mg, mi, mj, mk, ml, mn, mq, ms, mt, mu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mv, mx, mz, mB, mC, mD, mE, mG, mJ, mL, mM, mN, mO, mQ, mT, mV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mW, mX, mY, m0, m2, m4, m5, m6, m7, m9, nc, ne, nf, ng, nh, nj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nm, no, np, nq, nr, nt, nv, nx, ny, nz, nA, nC, nE, nG, nH, nI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nJ, nL, nN, nP, nQ, nR, nS, nU, nW, nY, nZ, n0, n1, n3, n5, n7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n8, n9, oa, oc, oe, og, oh, oi, oj, ol, on, op, oq, or, os, ou
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ow, oy, oz, oA, oB, oD, oF, oH, oI, oJ, oK, oM, oO, oQ, oR, oS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oT, oV, oY, o0, o1, o2, o3, o5, o8, pa, pb, pc, pd, pf, ph, pn
	_, _, _, _, _, _, _, _, _, _, _, _, _ = pp, pt, pv, pw, px, py, pA, pC, pE, pF, pG, pH, pJ
	kF = m.G0
	b = kF - 704
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+400))) = 17032518
	*(*int32)(unsafe.Add(a, uint32(b+404))) = 17032535
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 16806481
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 17032527
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 17032509
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 17032498
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b + 432
	dV = 993
	N = b + 412
	Fn2509(m, dV, N, 17033372, b+384)
	a = m.M
	kG = m.G0
	J = kG - 96
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = 16924587
	Fn2509(m, dV, N, 16980158, J+48)
	a = m.M
	pK = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	cQ = 1
	b1 = 1
	Fn2531(m, pK, cQ, N, b1)
	a = m.M
	pL = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	Fn2531(m, pL, cQ, N, b1)
	a = m.M
	dW = l0 + 48
	pM = *(*int64)(unsafe.Add(a, uint32(dW)))
	Fn2531(m, pM, cQ, N, b1)
	a = m.M
	kH = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+64)) = uint8(kH)
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = J + 64
	dX = 993
	dY = 16823293
	Fn2509(m, dX, N, dY, J+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 17032561
	Fn2509(m, dX, N, dY, J+16)
	a = m.M
	pN = *(*int64)(unsafe.Add(a, uint32(dW)))
	if pN == 0 {
		Fn2509(m, 993, N, 17034442, 0)
		a = m.M
	} else {
		Fn2509(m, 993, N, 17032553, 0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(J))) = 17038680
		dZ = 993
		Fn2509(m, dZ, N, 16835002, J)
		a = m.M
		Fn2509(m, dZ, N, 17038673, 0)
		a = m.M
	}
	m.G0 = J + 96
	P = b + 412
	kI = m.G0
	K = kI - 96
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = 16924655
	Fn2509(m, 993, P, 16980158, K+48)
	a = m.M
	pO = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	cR = 1
	b2 = 1
	Fn2531(m, pO, cR, P, b2)
	a = m.M
	pP = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	Fn2531(m, pP, cR, P, b2)
	a = m.M
	d0 = l0 + 72
	pQ = *(*int64)(unsafe.Add(a, uint32(d0)))
	Fn2531(m, pQ, cR, P, b2)
	a = m.M
	kJ = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+64)) = uint8(kJ)
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = K + 64
	d1 = 993
	d2 = 16823293
	Fn2509(m, d1, P, d2, K+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 17032561
	Fn2509(m, d1, P, d2, K+16)
	a = m.M
	pR = *(*int64)(unsafe.Add(a, uint32(d0)))
	if pR == 0 {
		Fn2509(m, 993, P, 17034442, 0)
		a = m.M
	} else {
		Fn2509(m, 993, P, 17032553, 0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(K))) = 17038680
		d3 = 993
		Fn2509(m, d3, P, 16835002, K)
		a = m.M
		Fn2509(m, d3, P, 17038673, 0)
		a = m.M
	}
	m.G0 = K + 96
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 16793846
	d4 = b + 412
	Fn2509(m, 993, d4, 16980158, b+368)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	kK = 0
	kL = m.G0
	c = kL - 128
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(kK)
	b3 = 16974846
	hX = av >> 63
	Q = av ^ hX - hX
	cS = 1024
	if cS <= Q {
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = b3
		*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16874214
		a1 = 1048576
		kP = base.B2i32(uint64(Q) < uint64(a1))
		if uint64(Q) < uint64(a1) {
			d7 = 16966958
		} else {
			d7 = 16964981
		}
		if uint64(Q) < uint64(a1) {
			cT = cS
		} else {
			cT = a1
		}
		a2 = cT * cS
		kQ = base.B2i32(uint64(Q) < uint64(a2))
		if uint64(Q) < uint64(a2) {
			d8 = d7
		} else {
			d8 = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = d8
		kR = Fn2507(m, c+88, 8, 16832087, c+64)
		a = m.M
		if uint64(Q) < uint64(a2) {
			hY = cT
		} else {
			hY = a2
		}
		kS = base.I32_div_u_s(base.I32_wrap_i64(hY), int32(10))
		hZ = base.I64_div_s(av, base.I64_extend_i32_u(kS))
		h0 = 10
		h1 = base.I64_div_s(hZ, h0)
		*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(h1)
		d9 = base.I32_wrap_i64(hZ - h1*h0)
		ea = d9 >> 31
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = d9 ^ ea - ea
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 88
		kT = Fn2507(m, c+96, 32, 16823252, c+48)
		a = m.M
	} else {
		if av == 1 {
			kN = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
			if kN == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+24)) = b3
				*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
				kO = Fn2507(m, c+96, 32, 16823265, c+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
			if av == 0 {
				d5 = 17038680
			} else {
				d5 = b3
			}
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = d5
			d6 = 32
			kM = Fn2507(m, c+96, d6, 16823265, c+d6)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 96
	Fn2509(m, 993, d4, 16823293, c)
	a = m.M
	m.G0 = c + 128
	eb = 993
	b4 = b + 412
	ec = 0
	Fn2509(m, eb, b4, 17038673, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 16930917
	Fn2509(m, eb, b4, 16980158, b+352)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	kU = m.G0
	d = kU - 128
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(ec)
	b5 = 16974846
	h2 = aw >> 63
	R = aw ^ h2 - h2
	cU = 1024
	if cU <= R {
		*(*int32)(unsafe.Add(a, uint32(d)+72)) = b5
		*(*int32)(unsafe.Add(a, uint32(d)+68)) = 16874214
		a3 = 1048576
		kY = base.B2i32(uint64(R) < uint64(a3))
		if uint64(R) < uint64(a3) {
			ef = 16966958
		} else {
			ef = 16964981
		}
		if uint64(R) < uint64(a3) {
			cV = cU
		} else {
			cV = a3
		}
		a4 = cV * cU
		kZ = base.B2i32(uint64(R) < uint64(a4))
		if uint64(R) < uint64(a4) {
			eg = ef
		} else {
			eg = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(d)+64)) = eg
		k0 = Fn2507(m, d+88, 8, 16832087, d+64)
		a = m.M
		if uint64(R) < uint64(a4) {
			h3 = cV
		} else {
			h3 = a4
		}
		k1 = base.I32_div_u_s(base.I32_wrap_i64(h3), int32(10))
		h4 = base.I64_div_s(aw, base.I64_extend_i32_u(k1))
		h5 = 10
		h6 = base.I64_div_s(h4, h5)
		*(*uint32)(unsafe.Add(a, uint32(d)+48)) = uint32(h6)
		eh = base.I32_wrap_i64(h4 - h6*h5)
		ei = eh >> 31
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = eh ^ ei - ei
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = d + 88
		k2 = Fn2507(m, d+96, 32, 16823252, d+48)
		a = m.M
	} else {
		if aw == 1 {
			kW = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
			if kW == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+24)) = b5
				*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
				kX = Fn2507(m, d+96, 32, 16823265, d+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = aw
			if aw == 0 {
				ed = 17038680
			} else {
				ed = b5
			}
			*(*int32)(unsafe.Add(a, uint32(d)+40)) = ed
			ee = 32
			kV = Fn2507(m, d+96, ee, 16823265, d+ee)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 96
	Fn2509(m, 993, b4, 16823293, d)
	a = m.M
	m.G0 = d + 128
	ej = 993
	O = b + 412
	Fn2509(m, ej, O, 17038673, 0)
	a = m.M
	ek = 96
	k3 = m.G0
	L = k3 - ek
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = 16930672
	Fn2509(m, ej, O, 16980158, L+48)
	a = m.M
	pS = *(*int64)(unsafe.Add(a, uint32(l0+104)))
	cW = 1
	b6 = 1
	Fn2531(m, pS, cW, O, b6)
	a = m.M
	pT = *(*int64)(unsafe.Add(a, uint32(l0+ek)))
	Fn2531(m, pT, cW, O, b6)
	a = m.M
	el = l0 + 112
	pU = *(*int64)(unsafe.Add(a, uint32(el)))
	Fn2531(m, pU, cW, O, b6)
	a = m.M
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+64)) = uint8(k4)
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = L + 64
	em = 993
	en = 16823293
	Fn2509(m, em, O, en, L+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 17032561
	Fn2509(m, em, O, en, L+16)
	a = m.M
	pV = *(*int64)(unsafe.Add(a, uint32(el)))
	if pV == 0 {
		Fn2509(m, 993, O, 17034442, 0)
		a = m.M
	} else {
		Fn2509(m, 993, O, 17032553, 0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(L))) = 17038680
		eo = 993
		Fn2509(m, eo, O, 16835002, L)
		a = m.M
		Fn2509(m, eo, O, 17038673, 0)
		a = m.M
	}
	m.G0 = L + 96
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 16804875
	ep = b + 412
	Fn2509(m, 993, ep, 16980158, b+336)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(l0+360)))
	k5 = 0
	k6 = m.G0
	e = k6 - 128
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(k5)
	b7 = 17032561
	h7 = ax >> 63
	S = ax ^ h7 - h7
	cX = 1000
	if cX <= S {
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = b7
		*(*int32)(unsafe.Add(a, uint32(e)+68)) = 17038680
		a5 = 1000000
		la = base.B2i32(uint64(S) < uint64(a5))
		if uint64(S) < uint64(a5) {
			es = 16966958
		} else {
			es = 16964981
		}
		if uint64(S) < uint64(a5) {
			cY = cX
		} else {
			cY = a5
		}
		a6 = cY * cX
		lb = base.B2i32(uint64(S) < uint64(a6))
		if uint64(S) < uint64(a6) {
			et = es
		} else {
			et = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = et
		lc = Fn2507(m, e+88, 8, 16832087, e+64)
		a = m.M
		if uint64(S) < uint64(a6) {
			h8 = cY
		} else {
			h8 = a6
		}
		ld = base.I32_div_u_s(base.I32_wrap_i64(h8), int32(10))
		h9 = base.I64_div_s(ax, base.I64_extend_i32_u(ld))
		ia = 10
		ib = base.I64_div_s(h9, ia)
		*(*uint32)(unsafe.Add(a, uint32(e)+48)) = uint32(ib)
		eu = base.I32_wrap_i64(h9 - ib*ia)
		ev = eu >> 31
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = eu ^ ev - ev
		*(*int32)(unsafe.Add(a, uint32(e)+56)) = e + 88
		le = Fn2507(m, e+96, 32, 16823252, e+48)
		a = m.M
	} else {
		if ax == 1 {
			k8 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if k8 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+24)) = b7
				*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1
				k9 = Fn2507(m, e+96, 32, 16823265, e+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(e)+32)) = ax
			if ax == 0 {
				eq = 17038680
			} else {
				eq = b7
			}
			*(*int32)(unsafe.Add(a, uint32(e)+40)) = eq
			er = 32
			k7 = Fn2507(m, e+96, er, 16823265, e+er)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 96
	Fn2509(m, 993, ep, 16823293, e)
	a = m.M
	m.G0 = e + 128
	ay = *(*int64)(unsafe.Add(a, uint32(l0+352)))
	lf = 0
	lg = m.G0
	f = lg - 128
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(lf)
	b8 = 17032561
	ic = ay >> 63
	T = ay ^ ic - ic
	cZ = 1000
	if cZ <= T {
		*(*int32)(unsafe.Add(a, uint32(f)+72)) = b8
		*(*int32)(unsafe.Add(a, uint32(f)+68)) = 17038680
		a7 = 1000000
		lk = base.B2i32(uint64(T) < uint64(a7))
		if uint64(T) < uint64(a7) {
			ey = 16966958
		} else {
			ey = 16964981
		}
		if uint64(T) < uint64(a7) {
			c0 = cZ
		} else {
			c0 = a7
		}
		a8 = c0 * cZ
		ll = base.B2i32(uint64(T) < uint64(a8))
		if uint64(T) < uint64(a8) {
			ez = ey
		} else {
			ez = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(f)+64)) = ez
		lm = Fn2507(m, f+88, 8, 16832087, f+64)
		a = m.M
		if uint64(T) < uint64(a8) {
			id = c0
		} else {
			id = a8
		}
		ln = base.I32_div_u_s(base.I32_wrap_i64(id), int32(10))
		ie = base.I64_div_s(ay, base.I64_extend_i32_u(ln))
		ig = 10
		ih = base.I64_div_s(ie, ig)
		*(*uint32)(unsafe.Add(a, uint32(f)+48)) = uint32(ih)
		eA = base.I32_wrap_i64(ie - ih*ig)
		eB = eA >> 31
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = eA ^ eB - eB
		*(*int32)(unsafe.Add(a, uint32(f)+56)) = f + 88
		lo = Fn2507(m, f+96, 32, 16823252, f+48)
		a = m.M
	} else {
		if ay == 1 {
			li = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if li == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+24)) = b8
				*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
				lj = Fn2507(m, f+96, 32, 16823265, f+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(f)+32)) = ay
			if ay == 0 {
				ew = 17038680
			} else {
				ew = b8
			}
			*(*int32)(unsafe.Add(a, uint32(f)+40)) = ew
			ex = 32
			lh = Fn2507(m, f+96, ex, 16823265, f+ex)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 96
	Fn2509(m, 993, b+412, 16823293, f)
	a = m.M
	m.G0 = f + 128
	az = *(*int64)(unsafe.Add(a, uint32(l0+368)))
	lp = 0
	lq = m.G0
	g = lq - 128
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+96)) = uint8(lp)
	b9 = 17032561
	ii = az >> 63
	U = az ^ ii - ii
	c1 = 1000
	if c1 <= U {
		*(*int32)(unsafe.Add(a, uint32(g)+72)) = b9
		*(*int32)(unsafe.Add(a, uint32(g)+68)) = 17038680
		a9 = 1000000
		lu = base.B2i32(uint64(U) < uint64(a9))
		if uint64(U) < uint64(a9) {
			eE = 16966958
		} else {
			eE = 16964981
		}
		if uint64(U) < uint64(a9) {
			c2 = c1
		} else {
			c2 = a9
		}
		ba = c2 * c1
		lv = base.B2i32(uint64(U) < uint64(ba))
		if uint64(U) < uint64(ba) {
			eF = eE
		} else {
			eF = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(g)+64)) = eF
		lw = Fn2507(m, g+88, 8, 16832087, g+64)
		a = m.M
		if uint64(U) < uint64(ba) {
			ij = c2
		} else {
			ij = ba
		}
		lx = base.I32_div_u_s(base.I32_wrap_i64(ij), int32(10))
		ik = base.I64_div_s(az, base.I64_extend_i32_u(lx))
		il = 10
		im = base.I64_div_s(ik, il)
		*(*uint32)(unsafe.Add(a, uint32(g)+48)) = uint32(im)
		eG = base.I32_wrap_i64(ik - im*il)
		eH = eG >> 31
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = eG ^ eH - eH
		*(*int32)(unsafe.Add(a, uint32(g)+56)) = g + 88
		ly = Fn2507(m, g+96, 32, 16823252, g+48)
		a = m.M
	} else {
		if az == 1 {
			ls = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if ls == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(g)+24)) = b9
				*(*int64)(unsafe.Add(a, uint32(g)+16)) = 1
				lt = Fn2507(m, g+96, 32, 16823265, g+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(g)+32)) = az
			if az == 0 {
				eC = 17038680
			} else {
				eC = b9
			}
			*(*int32)(unsafe.Add(a, uint32(g)+40)) = eC
			eD = 32
			lr = Fn2507(m, g+96, eD, 16823265, g+eD)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 96
	Fn2509(m, 993, b+412, 16823293, g)
	a = m.M
	m.G0 = g + 128
	eI = 993
	ca = b + 412
	eJ = 0
	Fn2509(m, eI, ca, 17038673, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 16928749
	Fn2509(m, eI, ca, 16980158, b+320)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(l0+384)))
	lz = m.G0
	h = lz - 128
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+96)) = uint8(eJ)
	cb = 17032561
	in = aA >> 63
	V = aA ^ in - in
	c3 = 1000
	if c3 <= V {
		*(*int32)(unsafe.Add(a, uint32(h)+72)) = cb
		*(*int32)(unsafe.Add(a, uint32(h)+68)) = 17038680
		bb = 1000000
		lD = base.B2i32(uint64(V) < uint64(bb))
		if uint64(V) < uint64(bb) {
			eM = 16966958
		} else {
			eM = 16964981
		}
		if uint64(V) < uint64(bb) {
			c4 = c3
		} else {
			c4 = bb
		}
		bc = c4 * c3
		lE = base.B2i32(uint64(V) < uint64(bc))
		if uint64(V) < uint64(bc) {
			eN = eM
		} else {
			eN = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(h)+64)) = eN
		lF = Fn2507(m, h+88, 8, 16832087, h+64)
		a = m.M
		if uint64(V) < uint64(bc) {
			io = c4
		} else {
			io = bc
		}
		lG = base.I32_div_u_s(base.I32_wrap_i64(io), int32(10))
		ip = base.I64_div_s(aA, base.I64_extend_i32_u(lG))
		iq = 10
		ir = base.I64_div_s(ip, iq)
		*(*uint32)(unsafe.Add(a, uint32(h)+48)) = uint32(ir)
		eO = base.I32_wrap_i64(ip - ir*iq)
		eP = eO >> 31
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = eO ^ eP - eP
		*(*int32)(unsafe.Add(a, uint32(h)+56)) = h + 88
		lH = Fn2507(m, h+96, 32, 16823252, h+48)
		a = m.M
	} else {
		if aA == 1 {
			lB = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if lB == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h)+24)) = cb
				*(*int64)(unsafe.Add(a, uint32(h)+16)) = 1
				lC = Fn2507(m, h+96, 32, 16823265, h+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(h)+32)) = aA
			if aA == 0 {
				eK = 17038680
			} else {
				eK = cb
			}
			*(*int32)(unsafe.Add(a, uint32(h)+40)) = eK
			eL = 32
			lA = Fn2507(m, h+96, eL, 16823265, h+eL)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 96
	Fn2509(m, 993, ca, 16823293, h)
	a = m.M
	m.G0 = h + 128
	aB = *(*int64)(unsafe.Add(a, uint32(l0+376)))
	lI = 0
	lJ = m.G0
	i = lJ - 128
	m.G0 = i
	*(*uint8)(unsafe.Add(a, uint32(i)+96)) = uint8(lI)
	cc = 17032561
	is = aB >> 63
	W = aB ^ is - is
	c5 = 1000
	if c5 <= W {
		*(*int32)(unsafe.Add(a, uint32(i)+72)) = cc
		*(*int32)(unsafe.Add(a, uint32(i)+68)) = 17038680
		bd = 1000000
		lN = base.B2i32(uint64(W) < uint64(bd))
		if uint64(W) < uint64(bd) {
			eS = 16966958
		} else {
			eS = 16964981
		}
		if uint64(W) < uint64(bd) {
			c6 = c5
		} else {
			c6 = bd
		}
		be = c6 * c5
		lO = base.B2i32(uint64(W) < uint64(be))
		if uint64(W) < uint64(be) {
			eT = eS
		} else {
			eT = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(i)+64)) = eT
		lP = Fn2507(m, i+88, 8, 16832087, i+64)
		a = m.M
		if uint64(W) < uint64(be) {
			it = c6
		} else {
			it = be
		}
		lQ = base.I32_div_u_s(base.I32_wrap_i64(it), int32(10))
		iu = base.I64_div_s(aB, base.I64_extend_i32_u(lQ))
		iv = 10
		iw = base.I64_div_s(iu, iv)
		*(*uint32)(unsafe.Add(a, uint32(i)+48)) = uint32(iw)
		eU = base.I32_wrap_i64(iu - iw*iv)
		eV = eU >> 31
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = eU ^ eV - eV
		*(*int32)(unsafe.Add(a, uint32(i)+56)) = i + 88
		lR = Fn2507(m, i+96, 32, 16823252, i+48)
		a = m.M
	} else {
		if aB == 1 {
			lL = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if lL == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(i)+24)) = cc
				*(*int64)(unsafe.Add(a, uint32(i)+16)) = 1
				lM = Fn2507(m, i+96, 32, 16823265, i+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(i)+32)) = aB
			if aB == 0 {
				eQ = 17038680
			} else {
				eQ = cc
			}
			*(*int32)(unsafe.Add(a, uint32(i)+40)) = eQ
			eR = 32
			lK = Fn2507(m, i+96, eR, 16823265, i+eR)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 96
	Fn2509(m, 993, b+412, 16823293, i)
	a = m.M
	m.G0 = i + 128
	aC = *(*int64)(unsafe.Add(a, uint32(l0+392)))
	lS = 0
	lT = m.G0
	j = lT - 128
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(j)+96)) = uint8(lS)
	cd = 17032561
	ix = aC >> 63
	X = aC ^ ix - ix
	c7 = 1000
	if c7 <= X {
		*(*int32)(unsafe.Add(a, uint32(j)+72)) = cd
		*(*int32)(unsafe.Add(a, uint32(j)+68)) = 17038680
		bf = 1000000
		lX = base.B2i32(uint64(X) < uint64(bf))
		if uint64(X) < uint64(bf) {
			eY = 16966958
		} else {
			eY = 16964981
		}
		if uint64(X) < uint64(bf) {
			c8 = c7
		} else {
			c8 = bf
		}
		bg = c8 * c7
		lY = base.B2i32(uint64(X) < uint64(bg))
		if uint64(X) < uint64(bg) {
			eZ = eY
		} else {
			eZ = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(j)+64)) = eZ
		lZ = Fn2507(m, j+88, 8, 16832087, j+64)
		a = m.M
		if uint64(X) < uint64(bg) {
			iy = c8
		} else {
			iy = bg
		}
		l3 = base.I32_div_u_s(base.I32_wrap_i64(iy), int32(10))
		iz = base.I64_div_s(aC, base.I64_extend_i32_u(l3))
		iA = 10
		iB = base.I64_div_s(iz, iA)
		*(*uint32)(unsafe.Add(a, uint32(j)+48)) = uint32(iB)
		e0 = base.I32_wrap_i64(iz - iB*iA)
		e1 = e0 >> 31
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = e0 ^ e1 - e1
		*(*int32)(unsafe.Add(a, uint32(j)+56)) = j + 88
		l4 = Fn2507(m, j+96, 32, 16823252, j+48)
		a = m.M
	} else {
		if aC == 1 {
			lV = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if lV == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(j)+24)) = cd
				*(*int64)(unsafe.Add(a, uint32(j)+16)) = 1
				lW = Fn2507(m, j+96, 32, 16823265, j+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(j)+32)) = aC
			if aC == 0 {
				eW = 17038680
			} else {
				eW = cd
			}
			*(*int32)(unsafe.Add(a, uint32(j)+40)) = eW
			eX = 32
			lU = Fn2507(m, j+96, eX, 16823265, j+eX)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 96
	Fn2509(m, 993, b+412, 16823293, j)
	a = m.M
	m.G0 = j + 128
	e2 = 993
	ce = b + 412
	e3 = 0
	Fn2509(m, e2, ce, 17038673, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 16930909
	Fn2509(m, e2, ce, 16980158, b+304)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(l0+408)))
	l5 = m.G0
	k = l5 - 128
	m.G0 = k
	*(*uint8)(unsafe.Add(a, uint32(k)+96)) = uint8(e3)
	cf = 17032561
	iC = aD >> 63
	Y = aD ^ iC - iC
	c9 = 1000
	if c9 <= Y {
		*(*int32)(unsafe.Add(a, uint32(k)+72)) = cf
		*(*int32)(unsafe.Add(a, uint32(k)+68)) = 17038680
		bh = 1000000
		l9 = base.B2i32(uint64(Y) < uint64(bh))
		if uint64(Y) < uint64(bh) {
			e6 = 16966958
		} else {
			e6 = 16964981
		}
		if uint64(Y) < uint64(bh) {
			da = c9
		} else {
			da = bh
		}
		bi = da * c9
		ma = base.B2i32(uint64(Y) < uint64(bi))
		if uint64(Y) < uint64(bi) {
			e7 = e6
		} else {
			e7 = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(k)+64)) = e7
		mb = Fn2507(m, k+88, 8, 16832087, k+64)
		a = m.M
		if uint64(Y) < uint64(bi) {
			iD = da
		} else {
			iD = bi
		}
		mc = base.I32_div_u_s(base.I32_wrap_i64(iD), int32(10))
		iE = base.I64_div_s(aD, base.I64_extend_i32_u(mc))
		iF = 10
		iG = base.I64_div_s(iE, iF)
		*(*uint32)(unsafe.Add(a, uint32(k)+48)) = uint32(iG)
		e8 = base.I32_wrap_i64(iE - iG*iF)
		e9 = e8 >> 31
		*(*int32)(unsafe.Add(a, uint32(k)+52)) = e8 ^ e9 - e9
		*(*int32)(unsafe.Add(a, uint32(k)+56)) = k + 88
		md = Fn2507(m, k+96, 32, 16823252, k+48)
		a = m.M
	} else {
		if aD == 1 {
			l7 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if l7 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(k)+24)) = cf
				*(*int64)(unsafe.Add(a, uint32(k)+16)) = 1
				l8 = Fn2507(m, k+96, 32, 16823265, k+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(k)+32)) = aD
			if aD == 0 {
				e4 = 17038680
			} else {
				e4 = cf
			}
			*(*int32)(unsafe.Add(a, uint32(k)+40)) = e4
			e5 = 32
			l6 = Fn2507(m, k+96, e5, 16823265, k+e5)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 96
	Fn2509(m, 993, ce, 16823293, k)
	a = m.M
	m.G0 = k + 128
	aE = *(*int64)(unsafe.Add(a, uint32(l0+400)))
	me = 0
	mf = m.G0
	l = mf - 128
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+96)) = uint8(me)
	cg = 17032561
	iH = aE >> 63
	Z = aE ^ iH - iH
	db = 1000
	if db <= Z {
		*(*int32)(unsafe.Add(a, uint32(l)+72)) = cg
		*(*int32)(unsafe.Add(a, uint32(l)+68)) = 17038680
		bj = 1000000
		mj = base.B2i32(uint64(Z) < uint64(bj))
		if uint64(Z) < uint64(bj) {
			fc = 16966958
		} else {
			fc = 16964981
		}
		if uint64(Z) < uint64(bj) {
			dc = db
		} else {
			dc = bj
		}
		bk = dc * db
		mk = base.B2i32(uint64(Z) < uint64(bk))
		if uint64(Z) < uint64(bk) {
			fd = fc
		} else {
			fd = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(l)+64)) = fd
		ml = Fn2507(m, l+88, 8, 16832087, l+64)
		a = m.M
		if uint64(Z) < uint64(bk) {
			iI = dc
		} else {
			iI = bk
		}
		mm = base.I32_div_u_s(base.I32_wrap_i64(iI), int32(10))
		iJ = base.I64_div_s(aE, base.I64_extend_i32_u(mm))
		iK = 10
		iL = base.I64_div_s(iJ, iK)
		*(*uint32)(unsafe.Add(a, uint32(l)+48)) = uint32(iL)
		fe = base.I32_wrap_i64(iJ - iL*iK)
		ff = fe >> 31
		*(*int32)(unsafe.Add(a, uint32(l)+52)) = fe ^ ff - ff
		*(*int32)(unsafe.Add(a, uint32(l)+56)) = l + 88
		mn = Fn2507(m, l+96, 32, 16823252, l+48)
		a = m.M
	} else {
		if aE == 1 {
			mh = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if mh == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l)+24)) = cg
				*(*int64)(unsafe.Add(a, uint32(l)+16)) = 1
				mi = Fn2507(m, l+96, 32, 16823265, l+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(l)+32)) = aE
			if aE == 0 {
				fa = 17038680
			} else {
				fa = cg
			}
			*(*int32)(unsafe.Add(a, uint32(l)+40)) = fa
			fb = 32
			mg = Fn2507(m, l+96, fb, 16823265, l+fb)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 96
	Fn2509(m, 993, b+412, 16823293, l)
	a = m.M
	m.G0 = l + 128
	aF = *(*int64)(unsafe.Add(a, uint32(l0+416)))
	mo = 0
	mp = m.G0
	n = mp - 128
	m.G0 = n
	*(*uint8)(unsafe.Add(a, uint32(n)+96)) = uint8(mo)
	ch = 17032561
	iM = aF >> 63
	aa = aF ^ iM - iM
	dd = 1000
	if dd <= aa {
		*(*int32)(unsafe.Add(a, uint32(n)+72)) = ch
		*(*int32)(unsafe.Add(a, uint32(n)+68)) = 17038680
		bl = 1000000
		mt = base.B2i32(uint64(aa) < uint64(bl))
		if uint64(aa) < uint64(bl) {
			fi = 16966958
		} else {
			fi = 16964981
		}
		if uint64(aa) < uint64(bl) {
			de = dd
		} else {
			de = bl
		}
		bm = de * dd
		mu = base.B2i32(uint64(aa) < uint64(bm))
		if uint64(aa) < uint64(bm) {
			fj = fi
		} else {
			fj = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(n)+64)) = fj
		mv = Fn2507(m, n+88, 8, 16832087, n+64)
		a = m.M
		if uint64(aa) < uint64(bm) {
			iN = de
		} else {
			iN = bm
		}
		mw = base.I32_div_u_s(base.I32_wrap_i64(iN), int32(10))
		iO = base.I64_div_s(aF, base.I64_extend_i32_u(mw))
		iP = 10
		iQ = base.I64_div_s(iO, iP)
		*(*uint32)(unsafe.Add(a, uint32(n)+48)) = uint32(iQ)
		fk = base.I32_wrap_i64(iO - iQ*iP)
		fl = fk >> 31
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = fk ^ fl - fl
		*(*int32)(unsafe.Add(a, uint32(n)+56)) = n + 88
		mx = Fn2507(m, n+96, 32, 16823252, n+48)
		a = m.M
	} else {
		if aF == 1 {
			mr = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if mr == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(n)+24)) = ch
				*(*int64)(unsafe.Add(a, uint32(n)+16)) = 1
				ms = Fn2507(m, n+96, 32, 16823265, n+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(n)+32)) = aF
			if aF == 0 {
				fg = 17038680
			} else {
				fg = ch
			}
			*(*int32)(unsafe.Add(a, uint32(n)+40)) = fg
			fh = 32
			mq = Fn2507(m, n+96, fh, 16823265, n+fh)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 96
	Fn2509(m, 993, b+412, 16823293, n)
	a = m.M
	m.G0 = n + 128
	fm = 993
	ci = b + 412
	fn = 0
	Fn2509(m, fm, ci, 17038673, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 16821025
	Fn2509(m, fm, ci, 16980158, b+288)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	my = m.G0
	o = my - 128
	m.G0 = o
	*(*uint8)(unsafe.Add(a, uint32(o)+96)) = uint8(fn)
	cj = 17032561
	iR = aG >> 63
	ab = aG ^ iR - iR
	df = 1000
	if df <= ab {
		*(*int32)(unsafe.Add(a, uint32(o)+72)) = cj
		*(*int32)(unsafe.Add(a, uint32(o)+68)) = 17038680
		bn = 1000000
		mC = base.B2i32(uint64(ab) < uint64(bn))
		if uint64(ab) < uint64(bn) {
			fq = 16966958
		} else {
			fq = 16964981
		}
		if uint64(ab) < uint64(bn) {
			dg = df
		} else {
			dg = bn
		}
		bo = dg * df
		mD = base.B2i32(uint64(ab) < uint64(bo))
		if uint64(ab) < uint64(bo) {
			fr = fq
		} else {
			fr = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(o)+64)) = fr
		mE = Fn2507(m, o+88, 8, 16832087, o+64)
		a = m.M
		if uint64(ab) < uint64(bo) {
			iS = dg
		} else {
			iS = bo
		}
		mF = base.I32_div_u_s(base.I32_wrap_i64(iS), int32(10))
		iT = base.I64_div_s(aG, base.I64_extend_i32_u(mF))
		iU = 10
		iV = base.I64_div_s(iT, iU)
		*(*uint32)(unsafe.Add(a, uint32(o)+48)) = uint32(iV)
		fs = base.I32_wrap_i64(iT - iV*iU)
		ft = fs >> 31
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = fs ^ ft - ft
		*(*int32)(unsafe.Add(a, uint32(o)+56)) = o + 88
		mG = Fn2507(m, o+96, 32, 16823252, o+48)
		a = m.M
	} else {
		if aG == 1 {
			mA = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if mA == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(o)+24)) = cj
				*(*int64)(unsafe.Add(a, uint32(o)+16)) = 1
				mB = Fn2507(m, o+96, 32, 16823265, o+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(o)+32)) = aG
			if aG == 0 {
				fo = 17038680
			} else {
				fo = cj
			}
			*(*int32)(unsafe.Add(a, uint32(o)+40)) = fo
			fp = 32
			mz = Fn2507(m, o+96, fp, 16823265, o+fp)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 96
	Fn2509(m, 993, ci, 16823293, o)
	a = m.M
	m.G0 = o + 128
	aH = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	mH = 0
	mI = m.G0
	p = mI - 128
	m.G0 = p
	*(*uint8)(unsafe.Add(a, uint32(p)+96)) = uint8(mH)
	ck = 17032561
	iW = aH >> 63
	ac = aH ^ iW - iW
	dh = 1000
	if dh <= ac {
		*(*int32)(unsafe.Add(a, uint32(p)+72)) = ck
		*(*int32)(unsafe.Add(a, uint32(p)+68)) = 17038680
		bp = 1000000
		mM = base.B2i32(uint64(ac) < uint64(bp))
		if uint64(ac) < uint64(bp) {
			fw = 16966958
		} else {
			fw = 16964981
		}
		if uint64(ac) < uint64(bp) {
			di = dh
		} else {
			di = bp
		}
		bq = di * dh
		mN = base.B2i32(uint64(ac) < uint64(bq))
		if uint64(ac) < uint64(bq) {
			fx = fw
		} else {
			fx = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(p)+64)) = fx
		mO = Fn2507(m, p+88, 8, 16832087, p+64)
		a = m.M
		if uint64(ac) < uint64(bq) {
			iX = di
		} else {
			iX = bq
		}
		mP = base.I32_div_u_s(base.I32_wrap_i64(iX), int32(10))
		iY = base.I64_div_s(aH, base.I64_extend_i32_u(mP))
		iZ = 10
		i0 = base.I64_div_s(iY, iZ)
		*(*uint32)(unsafe.Add(a, uint32(p)+48)) = uint32(i0)
		fy = base.I32_wrap_i64(iY - i0*iZ)
		fz = fy >> 31
		*(*int32)(unsafe.Add(a, uint32(p)+52)) = fy ^ fz - fz
		*(*int32)(unsafe.Add(a, uint32(p)+56)) = p + 88
		mQ = Fn2507(m, p+96, 32, 16823252, p+48)
		a = m.M
	} else {
		if aH == 1 {
			mK = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if mK == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(p)+24)) = ck
				*(*int64)(unsafe.Add(a, uint32(p)+16)) = 1
				mL = Fn2507(m, p+96, 32, 16823265, p+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(p)+32)) = aH
			if aH == 0 {
				fu = 17038680
			} else {
				fu = ck
			}
			*(*int32)(unsafe.Add(a, uint32(p)+40)) = fu
			fv = 32
			mJ = Fn2507(m, p+96, fv, 16823265, p+fv)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 96
	Fn2509(m, 993, b+412, 16823293, p)
	a = m.M
	m.G0 = p + 128
	aI = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	mR = 0
	mS = m.G0
	q = mS - 128
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+96)) = uint8(mR)
	cl = 17032561
	i1 = aI >> 63
	ad = aI ^ i1 - i1
	dj = 1000
	if dj <= ad {
		*(*int32)(unsafe.Add(a, uint32(q)+72)) = cl
		*(*int32)(unsafe.Add(a, uint32(q)+68)) = 17038680
		br = 1000000
		mW = base.B2i32(uint64(ad) < uint64(br))
		if uint64(ad) < uint64(br) {
			fC = 16966958
		} else {
			fC = 16964981
		}
		if uint64(ad) < uint64(br) {
			dk = dj
		} else {
			dk = br
		}
		bs = dk * dj
		mX = base.B2i32(uint64(ad) < uint64(bs))
		if uint64(ad) < uint64(bs) {
			fD = fC
		} else {
			fD = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(q)+64)) = fD
		mY = Fn2507(m, q+88, 8, 16832087, q+64)
		a = m.M
		if uint64(ad) < uint64(bs) {
			i2 = dk
		} else {
			i2 = bs
		}
		mZ = base.I32_div_u_s(base.I32_wrap_i64(i2), int32(10))
		i3 = base.I64_div_s(aI, base.I64_extend_i32_u(mZ))
		i4 = 10
		i5 = base.I64_div_s(i3, i4)
		*(*uint32)(unsafe.Add(a, uint32(q)+48)) = uint32(i5)
		fE = base.I32_wrap_i64(i3 - i5*i4)
		fF = fE >> 31
		*(*int32)(unsafe.Add(a, uint32(q)+52)) = fE ^ fF - fF
		*(*int32)(unsafe.Add(a, uint32(q)+56)) = q + 88
		m0 = Fn2507(m, q+96, 32, 16823252, q+48)
		a = m.M
	} else {
		if aI == 1 {
			mU = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if mU == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(q)+24)) = cl
				*(*int64)(unsafe.Add(a, uint32(q)+16)) = 1
				mV = Fn2507(m, q+96, 32, 16823265, q+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(q)+32)) = aI
			if aI == 0 {
				fA = 17038680
			} else {
				fA = cl
			}
			*(*int32)(unsafe.Add(a, uint32(q)+40)) = fA
			fB = 32
			mT = Fn2507(m, q+96, fB, 16823265, q+fB)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 96
	Fn2509(m, 993, b+412, 16823293, q)
	a = m.M
	m.G0 = q + 128
	fG = 993
	cm = b + 412
	fH = 0
	Fn2509(m, fG, cm, 17038673, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 16928749
	Fn2509(m, fG, cm, 16980158, b+272)
	a = m.M
	fI = 128
	aJ = *(*int64)(unsafe.Add(a, uint32(l0+fI)))
	m1 = m.G0
	r = m1 - fI
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+96)) = uint8(fH)
	cn = 17032561
	i6 = aJ >> 63
	ae = aJ ^ i6 - i6
	dl = 1000
	if dl <= ae {
		*(*int32)(unsafe.Add(a, uint32(r)+72)) = cn
		*(*int32)(unsafe.Add(a, uint32(r)+68)) = 17038680
		bt = 1000000
		m5 = base.B2i32(uint64(ae) < uint64(bt))
		if uint64(ae) < uint64(bt) {
			fL = 16966958
		} else {
			fL = 16964981
		}
		if uint64(ae) < uint64(bt) {
			dm = dl
		} else {
			dm = bt
		}
		bu = dm * dl
		m6 = base.B2i32(uint64(ae) < uint64(bu))
		if uint64(ae) < uint64(bu) {
			fM = fL
		} else {
			fM = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(r)+64)) = fM
		m7 = Fn2507(m, r+88, 8, 16832087, r+64)
		a = m.M
		if uint64(ae) < uint64(bu) {
			i7 = dm
		} else {
			i7 = bu
		}
		m8 = base.I32_div_u_s(base.I32_wrap_i64(i7), int32(10))
		i8 = base.I64_div_s(aJ, base.I64_extend_i32_u(m8))
		i9 = 10
		ja = base.I64_div_s(i8, i9)
		*(*uint32)(unsafe.Add(a, uint32(r)+48)) = uint32(ja)
		fN = base.I32_wrap_i64(i8 - ja*i9)
		fO = fN >> 31
		*(*int32)(unsafe.Add(a, uint32(r)+52)) = fN ^ fO - fO
		*(*int32)(unsafe.Add(a, uint32(r)+56)) = r + 88
		m9 = Fn2507(m, r+96, 32, 16823252, r+48)
		a = m.M
	} else {
		if aJ == 1 {
			m3 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if m3 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(r)+24)) = cn
				*(*int64)(unsafe.Add(a, uint32(r)+16)) = 1
				m4 = Fn2507(m, r+96, 32, 16823265, r+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(r)+32)) = aJ
			if aJ == 0 {
				fJ = 17038680
			} else {
				fJ = cn
			}
			*(*int32)(unsafe.Add(a, uint32(r)+40)) = fJ
			fK = 32
			m2 = Fn2507(m, r+96, fK, 16823265, r+fK)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 96
	Fn2509(m, 993, cm, 16823293, r)
	a = m.M
	m.G0 = r + 128
	aK = *(*int64)(unsafe.Add(a, uint32(l0+120)))
	na = 0
	nb = m.G0
	s = nb - 128
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+96)) = uint8(na)
	co = 17032561
	jb = aK >> 63
	af = aK ^ jb - jb
	dn = 1000
	if dn <= af {
		*(*int32)(unsafe.Add(a, uint32(s)+72)) = co
		*(*int32)(unsafe.Add(a, uint32(s)+68)) = 17038680
		bv = 1000000
		nf = base.B2i32(uint64(af) < uint64(bv))
		if uint64(af) < uint64(bv) {
			fR = 16966958
		} else {
			fR = 16964981
		}
		if uint64(af) < uint64(bv) {
			do = dn
		} else {
			do = bv
		}
		bw = do * dn
		ng = base.B2i32(uint64(af) < uint64(bw))
		if uint64(af) < uint64(bw) {
			fS = fR
		} else {
			fS = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(s)+64)) = fS
		nh = Fn2507(m, s+88, 8, 16832087, s+64)
		a = m.M
		if uint64(af) < uint64(bw) {
			jc = do
		} else {
			jc = bw
		}
		ni = base.I32_div_u_s(base.I32_wrap_i64(jc), int32(10))
		jd = base.I64_div_s(aK, base.I64_extend_i32_u(ni))
		je = 10
		jf = base.I64_div_s(jd, je)
		*(*uint32)(unsafe.Add(a, uint32(s)+48)) = uint32(jf)
		fT = base.I32_wrap_i64(jd - jf*je)
		fU = fT >> 31
		*(*int32)(unsafe.Add(a, uint32(s)+52)) = fT ^ fU - fU
		*(*int32)(unsafe.Add(a, uint32(s)+56)) = s + 88
		nj = Fn2507(m, s+96, 32, 16823252, s+48)
		a = m.M
	} else {
		if aK == 1 {
			nd = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if nd == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(s)+24)) = co
				*(*int64)(unsafe.Add(a, uint32(s)+16)) = 1
				ne = Fn2507(m, s+96, 32, 16823265, s+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(s)+32)) = aK
			if aK == 0 {
				fP = 17038680
			} else {
				fP = co
			}
			*(*int32)(unsafe.Add(a, uint32(s)+40)) = fP
			fQ = 32
			nc = Fn2507(m, s+96, fQ, 16823265, s+fQ)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 96
	Fn2509(m, 993, b+412, 16823293, s)
	a = m.M
	m.G0 = s + 128
	aL = *(*int64)(unsafe.Add(a, uint32(l0+136)))
	nk = 0
	nl = m.G0
	t = nl - 128
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+96)) = uint8(nk)
	cp = 17032561
	jg = aL >> 63
	ag = aL ^ jg - jg
	dp = 1000
	if dp <= ag {
		*(*int32)(unsafe.Add(a, uint32(t)+72)) = cp
		*(*int32)(unsafe.Add(a, uint32(t)+68)) = 17038680
		bx = 1000000
		np = base.B2i32(uint64(ag) < uint64(bx))
		if uint64(ag) < uint64(bx) {
			fX = 16966958
		} else {
			fX = 16964981
		}
		if uint64(ag) < uint64(bx) {
			dq = dp
		} else {
			dq = bx
		}
		by = dq * dp
		nq = base.B2i32(uint64(ag) < uint64(by))
		if uint64(ag) < uint64(by) {
			fY = fX
		} else {
			fY = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(t)+64)) = fY
		nr = Fn2507(m, t+88, 8, 16832087, t+64)
		a = m.M
		if uint64(ag) < uint64(by) {
			jh = dq
		} else {
			jh = by
		}
		ns = base.I32_div_u_s(base.I32_wrap_i64(jh), int32(10))
		ji = base.I64_div_s(aL, base.I64_extend_i32_u(ns))
		jj = 10
		jk = base.I64_div_s(ji, jj)
		*(*uint32)(unsafe.Add(a, uint32(t)+48)) = uint32(jk)
		fZ = base.I32_wrap_i64(ji - jk*jj)
		f0 = fZ >> 31
		*(*int32)(unsafe.Add(a, uint32(t)+52)) = fZ ^ f0 - f0
		*(*int32)(unsafe.Add(a, uint32(t)+56)) = t + 88
		nt = Fn2507(m, t+96, 32, 16823252, t+48)
		a = m.M
	} else {
		if aL == 1 {
			nn = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if nn == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(t)+24)) = cp
				*(*int64)(unsafe.Add(a, uint32(t)+16)) = 1
				no = Fn2507(m, t+96, 32, 16823265, t+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(t)+32)) = aL
			if aL == 0 {
				fV = 17038680
			} else {
				fV = cp
			}
			*(*int32)(unsafe.Add(a, uint32(t)+40)) = fV
			fW = 32
			nm = Fn2507(m, t+96, fW, 16823265, t+fW)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = t + 96
	Fn2509(m, 993, b+412, 16823293, t)
	a = m.M
	m.G0 = t + 128
	f1 = 993
	cq = b + 412
	f2 = 0
	Fn2509(m, f1, cq, 17038673, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 16931084
	Fn2509(m, f1, cq, 16980158, b+256)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(l0+320)))
	nu = m.G0
	u = nu - 128
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(u)+96)) = uint8(f2)
	cr = 17032561
	jl = aM >> 63
	ah = aM ^ jl - jl
	dr = 1000
	if dr <= ah {
		*(*int32)(unsafe.Add(a, uint32(u)+72)) = cr
		*(*int32)(unsafe.Add(a, uint32(u)+68)) = 17038680
		bz = 1000000
		ny = base.B2i32(uint64(ah) < uint64(bz))
		if uint64(ah) < uint64(bz) {
			f5 = 16966958
		} else {
			f5 = 16964981
		}
		if uint64(ah) < uint64(bz) {
			ds = dr
		} else {
			ds = bz
		}
		bA = ds * dr
		nz = base.B2i32(uint64(ah) < uint64(bA))
		if uint64(ah) < uint64(bA) {
			f6 = f5
		} else {
			f6 = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(u)+64)) = f6
		nA = Fn2507(m, u+88, 8, 16832087, u+64)
		a = m.M
		if uint64(ah) < uint64(bA) {
			jm = ds
		} else {
			jm = bA
		}
		nB = base.I32_div_u_s(base.I32_wrap_i64(jm), int32(10))
		jn = base.I64_div_s(aM, base.I64_extend_i32_u(nB))
		jo = 10
		jp = base.I64_div_s(jn, jo)
		*(*uint32)(unsafe.Add(a, uint32(u)+48)) = uint32(jp)
		f7 = base.I32_wrap_i64(jn - jp*jo)
		f8 = f7 >> 31
		*(*int32)(unsafe.Add(a, uint32(u)+52)) = f7 ^ f8 - f8
		*(*int32)(unsafe.Add(a, uint32(u)+56)) = u + 88
		nC = Fn2507(m, u+96, 32, 16823252, u+48)
		a = m.M
	} else {
		if aM == 1 {
			nw = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if nw == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(u)+24)) = cr
				*(*int64)(unsafe.Add(a, uint32(u)+16)) = 1
				nx = Fn2507(m, u+96, 32, 16823265, u+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(u)+32)) = aM
			if aM == 0 {
				f3 = 17038680
			} else {
				f3 = cr
			}
			*(*int32)(unsafe.Add(a, uint32(u)+40)) = f3
			f4 = 32
			nv = Fn2507(m, u+96, f4, 16823265, u+f4)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 96
	Fn2509(m, 993, cq, 16823293, u)
	a = m.M
	m.G0 = u + 128
	f9 = 993
	cs = b + 412
	ga = 0
	Fn2509(m, f9, cs, 17038673, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 16892599
	Fn2509(m, f9, cs, 16980158, b+240)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(l0+328)))
	nD = m.G0
	v = nD - 128
	m.G0 = v
	*(*uint8)(unsafe.Add(a, uint32(v)+96)) = uint8(ga)
	ct = 17032561
	jq = aN >> 63
	ai = aN ^ jq - jq
	dt = 1000
	if dt <= ai {
		*(*int32)(unsafe.Add(a, uint32(v)+72)) = ct
		*(*int32)(unsafe.Add(a, uint32(v)+68)) = 17038680
		bB = 1000000
		nH = base.B2i32(uint64(ai) < uint64(bB))
		if uint64(ai) < uint64(bB) {
			gd = 16966958
		} else {
			gd = 16964981
		}
		if uint64(ai) < uint64(bB) {
			du = dt
		} else {
			du = bB
		}
		bC = du * dt
		nI = base.B2i32(uint64(ai) < uint64(bC))
		if uint64(ai) < uint64(bC) {
			ge = gd
		} else {
			ge = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(v)+64)) = ge
		nJ = Fn2507(m, v+88, 8, 16832087, v+64)
		a = m.M
		if uint64(ai) < uint64(bC) {
			jr = du
		} else {
			jr = bC
		}
		nK = base.I32_div_u_s(base.I32_wrap_i64(jr), int32(10))
		js = base.I64_div_s(aN, base.I64_extend_i32_u(nK))
		jt = 10
		ju = base.I64_div_s(js, jt)
		*(*uint32)(unsafe.Add(a, uint32(v)+48)) = uint32(ju)
		gf = base.I32_wrap_i64(js - ju*jt)
		gg = gf >> 31
		*(*int32)(unsafe.Add(a, uint32(v)+52)) = gf ^ gg - gg
		*(*int32)(unsafe.Add(a, uint32(v)+56)) = v + 88
		nL = Fn2507(m, v+96, 32, 16823252, v+48)
		a = m.M
	} else {
		if aN == 1 {
			nF = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if nF == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(v)+24)) = ct
				*(*int64)(unsafe.Add(a, uint32(v)+16)) = 1
				nG = Fn2507(m, v+96, 32, 16823265, v+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(v)+32)) = aN
			if aN == 0 {
				gb = 17038680
			} else {
				gb = ct
			}
			*(*int32)(unsafe.Add(a, uint32(v)+40)) = gb
			gc = 32
			nE = Fn2507(m, v+96, gc, 16823265, v+gc)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 96
	Fn2509(m, 993, cs, 16823293, v)
	a = m.M
	m.G0 = v + 128
	gh = 993
	cu = b + 412
	gi = 0
	Fn2509(m, gh, cu, 17038673, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 16822670
	Fn2509(m, gh, cu, 16980158, b+224)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(l0+272)))
	nM = m.G0
	w = nM - 128
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+96)) = uint8(gi)
	cv = 17032561
	jv = aO >> 63
	aj = aO ^ jv - jv
	dv = 1000
	if dv <= aj {
		*(*int32)(unsafe.Add(a, uint32(w)+72)) = cv
		*(*int32)(unsafe.Add(a, uint32(w)+68)) = 17038680
		bD = 1000000
		nQ = base.B2i32(uint64(aj) < uint64(bD))
		if uint64(aj) < uint64(bD) {
			gl = 16966958
		} else {
			gl = 16964981
		}
		if uint64(aj) < uint64(bD) {
			dw = dv
		} else {
			dw = bD
		}
		bE = dw * dv
		nR = base.B2i32(uint64(aj) < uint64(bE))
		if uint64(aj) < uint64(bE) {
			gm = gl
		} else {
			gm = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(w)+64)) = gm
		nS = Fn2507(m, w+88, 8, 16832087, w+64)
		a = m.M
		if uint64(aj) < uint64(bE) {
			jw = dw
		} else {
			jw = bE
		}
		nT = base.I32_div_u_s(base.I32_wrap_i64(jw), int32(10))
		jx = base.I64_div_s(aO, base.I64_extend_i32_u(nT))
		jy = 10
		jz = base.I64_div_s(jx, jy)
		*(*uint32)(unsafe.Add(a, uint32(w)+48)) = uint32(jz)
		gn = base.I32_wrap_i64(jx - jz*jy)
		gp = gn >> 31
		*(*int32)(unsafe.Add(a, uint32(w)+52)) = gn ^ gp - gp
		*(*int32)(unsafe.Add(a, uint32(w)+56)) = w + 88
		nU = Fn2507(m, w+96, 32, 16823252, w+48)
		a = m.M
	} else {
		if aO == 1 {
			nO = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if nO == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(w)+24)) = cv
				*(*int64)(unsafe.Add(a, uint32(w)+16)) = 1
				nP = Fn2507(m, w+96, 32, 16823265, w+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(w)+32)) = aO
			if aO == 0 {
				gj = 17038680
			} else {
				gj = cv
			}
			*(*int32)(unsafe.Add(a, uint32(w)+40)) = gj
			gk = 32
			nN = Fn2507(m, w+96, gk, 16823265, w+gk)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = w + 96
	Fn2509(m, 993, cu, 16823293, w)
	a = m.M
	m.G0 = w + 128
	gq = 993
	cw = b + 412
	gr = 0
	Fn2509(m, gq, cw, 17038673, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 16872687
	Fn2509(m, gq, cw, 16980158, b+208)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(l0+304)))
	nV = m.G0
	x = nV - 128
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+96)) = uint8(gr)
	cx = 17032561
	jA = aP >> 63
	ak = aP ^ jA - jA
	dx = 1000
	if dx <= ak {
		*(*int32)(unsafe.Add(a, uint32(x)+72)) = cx
		*(*int32)(unsafe.Add(a, uint32(x)+68)) = 17038680
		bF = 1000000
		nZ = base.B2i32(uint64(ak) < uint64(bF))
		if uint64(ak) < uint64(bF) {
			gu = 16966958
		} else {
			gu = 16964981
		}
		if uint64(ak) < uint64(bF) {
			dy = dx
		} else {
			dy = bF
		}
		bG = dy * dx
		n0 = base.B2i32(uint64(ak) < uint64(bG))
		if uint64(ak) < uint64(bG) {
			gv = gu
		} else {
			gv = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(x)+64)) = gv
		n1 = Fn2507(m, x+88, 8, 16832087, x+64)
		a = m.M
		if uint64(ak) < uint64(bG) {
			jB = dy
		} else {
			jB = bG
		}
		n2 = base.I32_div_u_s(base.I32_wrap_i64(jB), int32(10))
		jC = base.I64_div_s(aP, base.I64_extend_i32_u(n2))
		jD = 10
		jE = base.I64_div_s(jC, jD)
		*(*uint32)(unsafe.Add(a, uint32(x)+48)) = uint32(jE)
		gw = base.I32_wrap_i64(jC - jE*jD)
		gx = gw >> 31
		*(*int32)(unsafe.Add(a, uint32(x)+52)) = gw ^ gx - gx
		*(*int32)(unsafe.Add(a, uint32(x)+56)) = x + 88
		n3 = Fn2507(m, x+96, 32, 16823252, x+48)
		a = m.M
	} else {
		if aP == 1 {
			nX = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if nX == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(x)+24)) = cx
				*(*int64)(unsafe.Add(a, uint32(x)+16)) = 1
				nY = Fn2507(m, x+96, 32, 16823265, x+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(x)+32)) = aP
			if aP == 0 {
				gs = 17038680
			} else {
				gs = cx
			}
			*(*int32)(unsafe.Add(a, uint32(x)+40)) = gs
			gt = 32
			nW = Fn2507(m, x+96, gt, 16823265, x+gt)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = x + 96
	Fn2509(m, 993, cw, 16823293, x)
	a = m.M
	m.G0 = x + 128
	gy = 993
	cy = b + 412
	gz = 0
	Fn2509(m, gy, cy, 17038673, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 16809903
	Fn2509(m, gy, cy, 16980158, b+192)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(l0+240)))
	n4 = m.G0
	y = n4 - 128
	m.G0 = y
	*(*uint8)(unsafe.Add(a, uint32(y)+96)) = uint8(gz)
	cz = 17032561
	jF = aQ >> 63
	al = aQ ^ jF - jF
	dz = 1000
	if dz <= al {
		*(*int32)(unsafe.Add(a, uint32(y)+72)) = cz
		*(*int32)(unsafe.Add(a, uint32(y)+68)) = 17038680
		bH = 1000000
		n8 = base.B2i32(uint64(al) < uint64(bH))
		if uint64(al) < uint64(bH) {
			gC = 16966958
		} else {
			gC = 16964981
		}
		if uint64(al) < uint64(bH) {
			dA = dz
		} else {
			dA = bH
		}
		bI = dA * dz
		n9 = base.B2i32(uint64(al) < uint64(bI))
		if uint64(al) < uint64(bI) {
			gD = gC
		} else {
			gD = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(y)+64)) = gD
		oa = Fn2507(m, y+88, 8, 16832087, y+64)
		a = m.M
		if uint64(al) < uint64(bI) {
			jG = dA
		} else {
			jG = bI
		}
		ob = base.I32_div_u_s(base.I32_wrap_i64(jG), int32(10))
		jH = base.I64_div_s(aQ, base.I64_extend_i32_u(ob))
		jI = 10
		jJ = base.I64_div_s(jH, jI)
		*(*uint32)(unsafe.Add(a, uint32(y)+48)) = uint32(jJ)
		gE = base.I32_wrap_i64(jH - jJ*jI)
		gF = gE >> 31
		*(*int32)(unsafe.Add(a, uint32(y)+52)) = gE ^ gF - gF
		*(*int32)(unsafe.Add(a, uint32(y)+56)) = y + 88
		oc = Fn2507(m, y+96, 32, 16823252, y+48)
		a = m.M
	} else {
		if aQ == 1 {
			n6 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if n6 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(y)+24)) = cz
				*(*int64)(unsafe.Add(a, uint32(y)+16)) = 1
				n7 = Fn2507(m, y+96, 32, 16823265, y+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(y)+32)) = aQ
			if aQ == 0 {
				gA = 17038680
			} else {
				gA = cz
			}
			*(*int32)(unsafe.Add(a, uint32(y)+40)) = gA
			gB = 32
			n5 = Fn2507(m, y+96, gB, 16823265, y+gB)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = y + 96
	Fn2509(m, 993, cy, 16823293, y)
	a = m.M
	m.G0 = y + 128
	gG = 993
	cA = b + 412
	gH = 0
	Fn2509(m, gG, cA, 17038673, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 16805362
	Fn2509(m, gG, cA, 16980158, b+176)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(l0+248)))
	od = m.G0
	z = od - 128
	m.G0 = z
	*(*uint8)(unsafe.Add(a, uint32(z)+96)) = uint8(gH)
	cB = 17032561
	jK = aR >> 63
	am = aR ^ jK - jK
	dB = 1000
	if dB <= am {
		*(*int32)(unsafe.Add(a, uint32(z)+72)) = cB
		*(*int32)(unsafe.Add(a, uint32(z)+68)) = 17038680
		bJ = 1000000
		oh = base.B2i32(uint64(am) < uint64(bJ))
		if uint64(am) < uint64(bJ) {
			gK = 16966958
		} else {
			gK = 16964981
		}
		if uint64(am) < uint64(bJ) {
			dC = dB
		} else {
			dC = bJ
		}
		bK = dC * dB
		oi = base.B2i32(uint64(am) < uint64(bK))
		if uint64(am) < uint64(bK) {
			gL = gK
		} else {
			gL = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(z)+64)) = gL
		oj = Fn2507(m, z+88, 8, 16832087, z+64)
		a = m.M
		if uint64(am) < uint64(bK) {
			jL = dC
		} else {
			jL = bK
		}
		ok = base.I32_div_u_s(base.I32_wrap_i64(jL), int32(10))
		jM = base.I64_div_s(aR, base.I64_extend_i32_u(ok))
		jN = 10
		jO = base.I64_div_s(jM, jN)
		*(*uint32)(unsafe.Add(a, uint32(z)+48)) = uint32(jO)
		gM = base.I32_wrap_i64(jM - jO*jN)
		gN = gM >> 31
		*(*int32)(unsafe.Add(a, uint32(z)+52)) = gM ^ gN - gN
		*(*int32)(unsafe.Add(a, uint32(z)+56)) = z + 88
		ol = Fn2507(m, z+96, 32, 16823252, z+48)
		a = m.M
	} else {
		if aR == 1 {
			of = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if of == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(z)+24)) = cB
				*(*int64)(unsafe.Add(a, uint32(z)+16)) = 1
				og = Fn2507(m, z+96, 32, 16823265, z+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(z)+32)) = aR
			if aR == 0 {
				gI = 17038680
			} else {
				gI = cB
			}
			*(*int32)(unsafe.Add(a, uint32(z)+40)) = gI
			gJ = 32
			oe = Fn2507(m, z+96, gJ, 16823265, z+gJ)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = z + 96
	Fn2509(m, 993, cA, 16823293, z)
	a = m.M
	m.G0 = z + 128
	gO = 993
	cC = b + 412
	gP = 0
	Fn2509(m, gO, cC, 17038673, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 16805921
	Fn2509(m, gO, cC, 16980158, b+160)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(l0+256)))
	om = m.G0
	A = om - 128
	m.G0 = A
	*(*uint8)(unsafe.Add(a, uint32(A)+96)) = uint8(gP)
	cD = 17032561
	jP = aS >> 63
	an = aS ^ jP - jP
	dD = 1000
	if dD <= an {
		*(*int32)(unsafe.Add(a, uint32(A)+72)) = cD
		*(*int32)(unsafe.Add(a, uint32(A)+68)) = 17038680
		bL = 1000000
		oq = base.B2i32(uint64(an) < uint64(bL))
		if uint64(an) < uint64(bL) {
			gS = 16966958
		} else {
			gS = 16964981
		}
		if uint64(an) < uint64(bL) {
			dE = dD
		} else {
			dE = bL
		}
		bM = dE * dD
		or = base.B2i32(uint64(an) < uint64(bM))
		if uint64(an) < uint64(bM) {
			gT = gS
		} else {
			gT = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(A)+64)) = gT
		os = Fn2507(m, A+88, 8, 16832087, A+64)
		a = m.M
		if uint64(an) < uint64(bM) {
			jQ = dE
		} else {
			jQ = bM
		}
		ot = base.I32_div_u_s(base.I32_wrap_i64(jQ), int32(10))
		jR = base.I64_div_s(aS, base.I64_extend_i32_u(ot))
		jS = 10
		jT = base.I64_div_s(jR, jS)
		*(*uint32)(unsafe.Add(a, uint32(A)+48)) = uint32(jT)
		gU = base.I32_wrap_i64(jR - jT*jS)
		gV = gU >> 31
		*(*int32)(unsafe.Add(a, uint32(A)+52)) = gU ^ gV - gV
		*(*int32)(unsafe.Add(a, uint32(A)+56)) = A + 88
		ou = Fn2507(m, A+96, 32, 16823252, A+48)
		a = m.M
	} else {
		if aS == 1 {
			oo = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if oo == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(A)+24)) = cD
				*(*int64)(unsafe.Add(a, uint32(A)+16)) = 1
				op = Fn2507(m, A+96, 32, 16823265, A+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(A)+32)) = aS
			if aS == 0 {
				gQ = 17038680
			} else {
				gQ = cD
			}
			*(*int32)(unsafe.Add(a, uint32(A)+40)) = gQ
			gR = 32
			on = Fn2507(m, A+96, gR, 16823265, A+gR)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = A + 96
	Fn2509(m, 993, cC, 16823293, A)
	a = m.M
	m.G0 = A + 128
	gW = 993
	cE = b + 412
	gX = 0
	Fn2509(m, gW, cE, 17038673, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 16820935
	Fn2509(m, gW, cE, 16980158, b+144)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(l0+264)))
	ov = m.G0
	B = ov - 128
	m.G0 = B
	*(*uint8)(unsafe.Add(a, uint32(B)+96)) = uint8(gX)
	cF = 17032561
	jU = aT >> 63
	ao = aT ^ jU - jU
	dF = 1000
	if dF <= ao {
		*(*int32)(unsafe.Add(a, uint32(B)+72)) = cF
		*(*int32)(unsafe.Add(a, uint32(B)+68)) = 17038680
		bN = 1000000
		oz = base.B2i32(uint64(ao) < uint64(bN))
		if uint64(ao) < uint64(bN) {
			g0 = 16966958
		} else {
			g0 = 16964981
		}
		if uint64(ao) < uint64(bN) {
			dG = dF
		} else {
			dG = bN
		}
		bO = dG * dF
		oA = base.B2i32(uint64(ao) < uint64(bO))
		if uint64(ao) < uint64(bO) {
			g1 = g0
		} else {
			g1 = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(B)+64)) = g1
		oB = Fn2507(m, B+88, 8, 16832087, B+64)
		a = m.M
		if uint64(ao) < uint64(bO) {
			jV = dG
		} else {
			jV = bO
		}
		oC = base.I32_div_u_s(base.I32_wrap_i64(jV), int32(10))
		jW = base.I64_div_s(aT, base.I64_extend_i32_u(oC))
		jX = 10
		jY = base.I64_div_s(jW, jX)
		*(*uint32)(unsafe.Add(a, uint32(B)+48)) = uint32(jY)
		g2 = base.I32_wrap_i64(jW - jY*jX)
		g3 = g2 >> 31
		*(*int32)(unsafe.Add(a, uint32(B)+52)) = g2 ^ g3 - g3
		*(*int32)(unsafe.Add(a, uint32(B)+56)) = B + 88
		oD = Fn2507(m, B+96, 32, 16823252, B+48)
		a = m.M
	} else {
		if aT == 1 {
			ox = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if ox == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(B)+24)) = cF
				*(*int64)(unsafe.Add(a, uint32(B)+16)) = 1
				oy = Fn2507(m, B+96, 32, 16823265, B+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(B)+32)) = aT
			if aT == 0 {
				gY = 17038680
			} else {
				gY = cF
			}
			*(*int32)(unsafe.Add(a, uint32(B)+40)) = gY
			gZ = 32
			ow = Fn2507(m, B+96, gZ, 16823265, B+gZ)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = B + 96
	Fn2509(m, 993, cE, 16823293, B)
	a = m.M
	m.G0 = B + 128
	g4 = 993
	cG = b + 412
	g5 = 0
	Fn2509(m, g4, cG, 17038673, g5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 16931031
	g6 = 128
	Fn2509(m, g4, cG, 16980158, b+g6)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(l0+296)))
	oE = m.G0
	C = oE - g6
	m.G0 = C
	*(*uint8)(unsafe.Add(a, uint32(C)+96)) = uint8(g5)
	cH = 17032561
	jZ = aU >> 63
	ap = aU ^ jZ - jZ
	dH = 1000
	if dH <= ap {
		*(*int32)(unsafe.Add(a, uint32(C)+72)) = cH
		*(*int32)(unsafe.Add(a, uint32(C)+68)) = 17038680
		bP = 1000000
		oI = base.B2i32(uint64(ap) < uint64(bP))
		if uint64(ap) < uint64(bP) {
			g9 = 16966958
		} else {
			g9 = 16964981
		}
		if uint64(ap) < uint64(bP) {
			dI = dH
		} else {
			dI = bP
		}
		bQ = dI * dH
		oJ = base.B2i32(uint64(ap) < uint64(bQ))
		if uint64(ap) < uint64(bQ) {
			ha = g9
		} else {
			ha = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(C)+64)) = ha
		oK = Fn2507(m, C+88, 8, 16832087, C+64)
		a = m.M
		if uint64(ap) < uint64(bQ) {
			j0 = dI
		} else {
			j0 = bQ
		}
		oL = base.I32_div_u_s(base.I32_wrap_i64(j0), int32(10))
		j1 = base.I64_div_s(aU, base.I64_extend_i32_u(oL))
		j2 = 10
		j3 = base.I64_div_s(j1, j2)
		*(*uint32)(unsafe.Add(a, uint32(C)+48)) = uint32(j3)
		hb = base.I32_wrap_i64(j1 - j3*j2)
		hc = hb >> 31
		*(*int32)(unsafe.Add(a, uint32(C)+52)) = hb ^ hc - hc
		*(*int32)(unsafe.Add(a, uint32(C)+56)) = C + 88
		oM = Fn2507(m, C+96, 32, 16823252, C+48)
		a = m.M
	} else {
		if aU == 1 {
			oG = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if oG == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(C)+24)) = cH
				*(*int64)(unsafe.Add(a, uint32(C)+16)) = 1
				oH = Fn2507(m, C+96, 32, 16823265, C+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(C)+32)) = aU
			if aU == 0 {
				g7 = 17038680
			} else {
				g7 = cH
			}
			*(*int32)(unsafe.Add(a, uint32(C)+40)) = g7
			g8 = 32
			oF = Fn2507(m, C+96, g8, 16823265, C+g8)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = C + 96
	Fn2509(m, 993, cG, 16823293, C)
	a = m.M
	m.G0 = C + 128
	hd = 993
	cI = b + 412
	he = 0
	Fn2509(m, hd, cI, 17038673, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16822211
	Fn2509(m, hd, cI, 16980158, b+112)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(l0+152)))
	oN = m.G0
	D = oN - 128
	m.G0 = D
	*(*uint8)(unsafe.Add(a, uint32(D)+96)) = uint8(he)
	cJ = 17032561
	j4 = aV >> 63
	aq = aV ^ j4 - j4
	dJ = 1000
	if dJ <= aq {
		*(*int32)(unsafe.Add(a, uint32(D)+72)) = cJ
		*(*int32)(unsafe.Add(a, uint32(D)+68)) = 17038680
		bR = 1000000
		oR = base.B2i32(uint64(aq) < uint64(bR))
		if uint64(aq) < uint64(bR) {
			hh = 16966958
		} else {
			hh = 16964981
		}
		if uint64(aq) < uint64(bR) {
			dK = dJ
		} else {
			dK = bR
		}
		bS = dK * dJ
		oS = base.B2i32(uint64(aq) < uint64(bS))
		if uint64(aq) < uint64(bS) {
			hi = hh
		} else {
			hi = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(D)+64)) = hi
		oT = Fn2507(m, D+88, 8, 16832087, D+64)
		a = m.M
		if uint64(aq) < uint64(bS) {
			j5 = dK
		} else {
			j5 = bS
		}
		oU = base.I32_div_u_s(base.I32_wrap_i64(j5), int32(10))
		j6 = base.I64_div_s(aV, base.I64_extend_i32_u(oU))
		j7 = 10
		j8 = base.I64_div_s(j6, j7)
		*(*uint32)(unsafe.Add(a, uint32(D)+48)) = uint32(j8)
		hj = base.I32_wrap_i64(j6 - j8*j7)
		hk = hj >> 31
		*(*int32)(unsafe.Add(a, uint32(D)+52)) = hj ^ hk - hk
		*(*int32)(unsafe.Add(a, uint32(D)+56)) = D + 88
		oV = Fn2507(m, D+96, 32, 16823252, D+48)
		a = m.M
	} else {
		if aV == 1 {
			oP = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if oP == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(D)+24)) = cJ
				*(*int64)(unsafe.Add(a, uint32(D)+16)) = 1
				oQ = Fn2507(m, D+96, 32, 16823265, D+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(D)+32)) = aV
			if aV == 0 {
				hf = 17038680
			} else {
				hf = cJ
			}
			*(*int32)(unsafe.Add(a, uint32(D)+40)) = hf
			hg = 32
			oO = Fn2507(m, D+96, hg, 16823265, D+hg)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = D + 96
	Fn2509(m, 993, cI, 16823293, D)
	a = m.M
	m.G0 = D + 128
	aW = *(*int64)(unsafe.Add(a, uint32(l0+144)))
	oW = 0
	oX = m.G0
	E = oX - 128
	m.G0 = E
	*(*uint8)(unsafe.Add(a, uint32(E)+96)) = uint8(oW)
	cK = 17032561
	j9 = aW >> 63
	ar = aW ^ j9 - j9
	dL = 1000
	if dL <= ar {
		*(*int32)(unsafe.Add(a, uint32(E)+72)) = cK
		*(*int32)(unsafe.Add(a, uint32(E)+68)) = 17038680
		bT = 1000000
		o1 = base.B2i32(uint64(ar) < uint64(bT))
		if uint64(ar) < uint64(bT) {
			hn = 16966958
		} else {
			hn = 16964981
		}
		if uint64(ar) < uint64(bT) {
			dM = dL
		} else {
			dM = bT
		}
		bU = dM * dL
		o2 = base.B2i32(uint64(ar) < uint64(bU))
		if uint64(ar) < uint64(bU) {
			ho = hn
		} else {
			ho = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(E)+64)) = ho
		o3 = Fn2507(m, E+88, 8, 16832087, E+64)
		a = m.M
		if uint64(ar) < uint64(bU) {
			ka = dM
		} else {
			ka = bU
		}
		o4 = base.I32_div_u_s(base.I32_wrap_i64(ka), int32(10))
		kb = base.I64_div_s(aW, base.I64_extend_i32_u(o4))
		kc = 10
		kd = base.I64_div_s(kb, kc)
		*(*uint32)(unsafe.Add(a, uint32(E)+48)) = uint32(kd)
		hp = base.I32_wrap_i64(kb - kd*kc)
		hq = hp >> 31
		*(*int32)(unsafe.Add(a, uint32(E)+52)) = hp ^ hq - hq
		*(*int32)(unsafe.Add(a, uint32(E)+56)) = E + 88
		o5 = Fn2507(m, E+96, 32, 16823252, E+48)
		a = m.M
	} else {
		if aW == 1 {
			oZ = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if oZ == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(E)+24)) = cK
				*(*int64)(unsafe.Add(a, uint32(E)+16)) = 1
				o0 = Fn2507(m, E+96, 32, 16823265, E+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(E)+32)) = aW
			if aW == 0 {
				hl = 17038680
			} else {
				hl = cK
			}
			*(*int32)(unsafe.Add(a, uint32(E)+40)) = hl
			hm = 32
			oY = Fn2507(m, E+96, hm, 16823265, E+hm)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = E + 96
	Fn2509(m, 993, b+412, 16823293, E)
	a = m.M
	m.G0 = E + 128
	aX = *(*int64)(unsafe.Add(a, uint32(l0+160)))
	o6 = 0
	o7 = m.G0
	F = o7 - 128
	m.G0 = F
	*(*uint8)(unsafe.Add(a, uint32(F)+96)) = uint8(o6)
	cL = 17032561
	ke = aX >> 63
	as = aX ^ ke - ke
	dN = 1000
	if dN <= as {
		*(*int32)(unsafe.Add(a, uint32(F)+72)) = cL
		*(*int32)(unsafe.Add(a, uint32(F)+68)) = 17038680
		bV = 1000000
		pb = base.B2i32(uint64(as) < uint64(bV))
		if uint64(as) < uint64(bV) {
			ht = 16966958
		} else {
			ht = 16964981
		}
		if uint64(as) < uint64(bV) {
			dO = dN
		} else {
			dO = bV
		}
		bW = dO * dN
		pc = base.B2i32(uint64(as) < uint64(bW))
		if uint64(as) < uint64(bW) {
			hu = ht
		} else {
			hu = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(F)+64)) = hu
		pd = Fn2507(m, F+88, 8, 16832087, F+64)
		a = m.M
		if uint64(as) < uint64(bW) {
			kf = dO
		} else {
			kf = bW
		}
		pe = base.I32_div_u_s(base.I32_wrap_i64(kf), int32(10))
		kg = base.I64_div_s(aX, base.I64_extend_i32_u(pe))
		kh = 10
		ki = base.I64_div_s(kg, kh)
		*(*uint32)(unsafe.Add(a, uint32(F)+48)) = uint32(ki)
		hv = base.I32_wrap_i64(kg - ki*kh)
		hw = hv >> 31
		*(*int32)(unsafe.Add(a, uint32(F)+52)) = hv ^ hw - hw
		*(*int32)(unsafe.Add(a, uint32(F)+56)) = F + 88
		pf = Fn2507(m, F+96, 32, 16823252, F+48)
		a = m.M
	} else {
		if aX == 1 {
			o9 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
			if o9 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(F)+24)) = cL
				*(*int64)(unsafe.Add(a, uint32(F)+16)) = 1
				pa = Fn2507(m, F+96, 32, 16823265, F+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(F)+32)) = aX
			if aX == 0 {
				hr = 17038680
			} else {
				hr = cL
			}
			*(*int32)(unsafe.Add(a, uint32(F)+40)) = hr
			hs = 32
			o8 = Fn2507(m, F+96, hs, 16823265, F+hs)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = F + 96
	Fn2509(m, 993, b+412, 16823293, F)
	a = m.M
	m.G0 = F + 128
	Fn2509(m, 993, b+412, 17038673, 0)
	a = m.M
	kj = *(*int64)(unsafe.Add(a, uint32(l0+344)))
	if kj == 0 {
		dP = 0
	} else {
		pW = *(*int64)(unsafe.Add(a, uint32(l0+336)))
		pX = base.I64_div_s(pW*10, kj)
		dP = pX
	}
	kk = 10
	kl = base.I64_div_s(dP, kk)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kl
	*(*int64)(unsafe.Add(a, uint32(b+96))) = dP - kl*kk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16820877
	Fn2509(m, 993, b+412, 17034577, b+80)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, _consts[96]))
	if hx != 0 {
		hz = hx
	} else {
		pg = *(*int32)(unsafe.Add(a, _consts[97]))
		if pg != 0 {
		} else {
			Fn2428(m, 19626720)
			a = m.M
		}
		ph = 0
		hy = *(*int32)(unsafe.Add(a, _consts[98]))
		if uint32(hy+-1) < 2147483646 {
			aZ = hy
		} else {
			aZ = 1
		}
		*(*int32)(unsafe.Add(a, _consts[96])) = aZ
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
		Fn2464(m, 17033184, b+64)
		a = m.M
		hz = aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16821054
	Fn2509(m, 993, b+412, 17034448, b+48)
	a = m.M
	pi = 0
	pY = *(*int64)(unsafe.Add(a, _consts[99]))
	cM = b + 688
	pj = m.G0
	a0 = pj - 16
	m.G0 = a0
	pk = *(*int32)(unsafe.Add(a, _consts[100]))
	hA = Fn9195(m, pk, 1, a0+8)
	a = m.M
	if hA == pi {
		hB = 0
		*(*int32)(unsafe.Add(a, uint32(cM)+12)) = hB
		km = *(*int64)(unsafe.Add(a, uint32(a0)+8))
		kn = 1000000000
		ko = base.I64_div_u_s(km, kn)
		*(*int64)(unsafe.Add(a, uint32(cM))) = ko
		pZ = km - ko*kn
		*(*uint32)(unsafe.Add(a, uint32(cM)+8)) = uint32(pZ)
		hC = hB
	} else {
		*(*int32)(unsafe.Add(a, _consts[101])) = hA
		hC = -1
	}
	m.G0 = a0 + 16
	if hC != 0 {
		pn = 0
		po = m.G0
		hD = 16
		aY = po - hD
		m.G0 = aY
		pp = Fn9177(m, 19551284, aY)
		a = m.M
		p1 = *(*int64)(unsafe.Add(a, _consts[102]))
		p2 = *(*int64)(unsafe.Add(a, uint32(aY)))
		pq = *(*int32)(unsafe.Add(a, _consts[103]))
		pr = *(*int32)(unsafe.Add(a, uint32(aY)+8))
		m.G0 = aY + hD
		p3 = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(p2-p1), float64(1e+09)), base.F64_convert_i32_s(pq)), base.F64_convert_i32_s(pr))), int64(1000000))
		kp = p3
	} else {
		p0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
		pl = *(*int32)(unsafe.Add(a, uint32(b)+696))
		pm = base.I32_div_s(pl, int32(1000000))
		kp = p0*1000 + base.I64_extend_i32_s(pm)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16927528
	p4 = *(*int64)(unsafe.Add(a, _consts[104]))
	kq = kp - (pY + p4)
	kr = 0
	if kr < kq {
		dQ = kq
	} else {
		dQ = kr
	}
	ks = 2147483647
	if dQ < ks {
		kt = dQ
	} else {
		kt = ks
	}
	hE = base.I32_wrap_i64(kt)
	hF = 1000
	hG = base.I32_div_u_s(hE, hF)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hE - hG*hF
	hH = 0
	I = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	hI = 993
	cN = b + 412
	Fn2509(m, hI, cN, 17033903, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = hH
	ku = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ku
	*(*int32)(unsafe.Add(a, uint32(b))) = 16806648
	Fn2509(m, hI, cN, 17031916, b)
	a = m.M
	ps = m.G0
	G = ps - 128
	m.G0 = G
	*(*uint8)(unsafe.Add(a, uint32(G)+96)) = uint8(hH)
	cO = 16974846
	kv = I >> 63
	at = I ^ kv - kv
	dR = 1024
	if dR <= at {
		*(*int32)(unsafe.Add(a, uint32(G)+72)) = cO
		*(*int32)(unsafe.Add(a, uint32(G)+68)) = 16874214
		bX = 1048576
		pw = base.B2i32(uint64(at) < uint64(bX))
		if uint64(at) < uint64(bX) {
			hL = 16966958
		} else {
			hL = 16964981
		}
		if uint64(at) < uint64(bX) {
			dS = dR
		} else {
			dS = bX
		}
		bY = dS * dR
		px = base.B2i32(uint64(at) < uint64(bY))
		if uint64(at) < uint64(bY) {
			hM = hL
		} else {
			hM = 16968537
		}
		*(*int32)(unsafe.Add(a, uint32(G)+64)) = hM
		py = Fn2507(m, G+88, 8, 16832087, G+64)
		a = m.M
		if uint64(at) < uint64(bY) {
			kw = dS
		} else {
			kw = bY
		}
		pz = base.I32_div_u_s(base.I32_wrap_i64(kw), int32(10))
		kx = base.I64_div_s(I, base.I64_extend_i32_u(pz))
		ky = 10
		kz = base.I64_div_s(kx, ky)
		*(*uint32)(unsafe.Add(a, uint32(G)+48)) = uint32(kz)
		hN = base.I32_wrap_i64(kx - kz*ky)
		hO = hN >> 31
		*(*int32)(unsafe.Add(a, uint32(G)+52)) = hN ^ hO - hO
		*(*int32)(unsafe.Add(a, uint32(G)+56)) = G + 88
		pA = Fn2507(m, G+96, 32, 16823252, G+48)
		a = m.M
	} else {
		if I == 1 {
			pu = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
			if pu == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(G)+24)) = cO
				*(*int64)(unsafe.Add(a, uint32(G)+16)) = 1
				pv = Fn2507(m, G+96, 32, 16823265, G+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(G)+32)) = I
			if I == 0 {
				hJ = 17038680
			} else {
				hJ = cO
			}
			*(*int32)(unsafe.Add(a, uint32(G)+40)) = hJ
			hK = 32
			pt = Fn2507(m, G+96, hK, 16823265, G+hK)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = G + 96
	Fn2509(m, 993, cN, 16835002, G)
	a = m.M
	m.G0 = G + 128
	if I == 0 {
	} else {
		hP = b + 412
		hQ = 0
		Fn2509(m, 993, hP, 17031900, hQ)
		a = m.M
		pB = m.G0
		H = pB - 128
		m.G0 = H
		*(*uint8)(unsafe.Add(a, uint32(H)+96)) = uint8(hQ)
		cP = 16974846
		kA = I >> 63
		au = I ^ kA - kA
		dT = 1024
		if dT <= au {
			*(*int32)(unsafe.Add(a, uint32(H)+72)) = cP
			*(*int32)(unsafe.Add(a, uint32(H)+68)) = 16874214
			bZ = 1048576
			pF = base.B2i32(uint64(au) < uint64(bZ))
			if uint64(au) < uint64(bZ) {
				hT = 16966958
			} else {
				hT = 16964981
			}
			if uint64(au) < uint64(bZ) {
				dU = dT
			} else {
				dU = bZ
			}
			b0 = dU * dT
			pG = base.B2i32(uint64(au) < uint64(b0))
			if uint64(au) < uint64(b0) {
				hU = hT
			} else {
				hU = 16968537
			}
			*(*int32)(unsafe.Add(a, uint32(H)+64)) = hU
			pH = Fn2507(m, H+88, 8, 16832087, H+64)
			a = m.M
			if uint64(au) < uint64(b0) {
				kB = dU
			} else {
				kB = b0
			}
			pI = base.I32_div_u_s(base.I32_wrap_i64(kB), int32(10))
			kC = base.I64_div_s(I, base.I64_extend_i32_u(pI))
			kD = 10
			kE = base.I64_div_s(kC, kD)
			*(*uint32)(unsafe.Add(a, uint32(H)+48)) = uint32(kE)
			hV = base.I32_wrap_i64(kC - kE*kD)
			hW = hV >> 31
			*(*int32)(unsafe.Add(a, uint32(H)+52)) = hV ^ hW - hW
			*(*int32)(unsafe.Add(a, uint32(H)+56)) = H + 88
			pJ = Fn2507(m, H+96, 32, 16823252, H+48)
			a = m.M
		} else {
			if I == 1 {
				pD = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
				if pD == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(H)+24)) = cP
					*(*int64)(unsafe.Add(a, uint32(H)+16)) = 1
					pE = Fn2507(m, H+96, 32, 16823265, H+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(H)+32)) = I
				if I == 0 {
					hR = 17038680
				} else {
					hR = cP
				}
				*(*int32)(unsafe.Add(a, uint32(H)+40)) = hR
				hS = 32
				pC = Fn2507(m, H+96, hS, 16823265, H+hS)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(H))) = H + 96
		Fn2509(m, 993, hP, 16835002, H)
		a = m.M
		m.G0 = H + 128
	}
	Fn2509(m, 993, b+412, 17038673, 0)
	a = m.M
	m.G0 = b + 704
	return
}
func Fn3413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aK, aL, aM, af, v, aN, w, aO, cD, ag, cE, h, aP, ah int32
	var aQ, aR, aS, ai, x, D, E, F, o, cF, cG, cH, d, cI, aT, aU int32
	var cJ, cK, aj, cL, cM, cN, cO, e, aV, aW, cP, aX, y, cQ, cR, cS int32
	var cT, cU, ak, al, aY, cV, i, am, G, an, g, p, cW, cX, cY, z int32
	var cZ, ao, c0, c1, aZ, a0, a1, a2, c2, A, ap, aq, c3, a3, a4, a5 int32
	var H, c4, c5, I, J, ar, c6, a6, c7, c8, c9, da, a7, q, db, dc int32
	var a8, dd, de, r, as, df, dg, at, a9, ba, au, av, K, bb, bc, L int32
	var bd, be, aw, ax, N, bf, dh, s, bg, bh, di, bi, dj, dk, O, bj int32
	var bk, c, bl, dl, dm, bm, dn, bn, do, bo, dp, bp, P, bq, br, bs int32
	var dq, bt, dr, Q, j, ds, dt, du, dv, dw, dx, bu, dy, dz, t, ay int32
	var dA, dB, B, az, bv, dC, dD, dE, bw, dF, dG, dH, bx, dI, by, dJ int32
	var R, k, dK, dL, bz, dM, dN, u, aA, dO, dP, dQ, C, dR, S, l int32
	var bA, bB, bC, bD, bE, aB, dS, dT, bF, dU, dV, dW, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, dX, bQ, bR, dY, dZ, bS, bT, bU, d0, bV int32
	var d1, d2, bW, bX, d3, bY, d4, bZ, aC, T, b0, b1, b2, b3, U, b4 int32
	var b5, d5, b6, d6, d7, d8, aD, aE, V, b7, b8, W, b9, ca, X, cb int32
	var cc, Y, cd, ce, Z, cf, cg, d9, ea, ch, aF, ci, eb, cj, ck, ec int32
	var ed, ee, ef, cl, eg, cm, aG, eh, ei, cn, ej, aH, ek, aa, co, cp int32
	var ab, cq, cr, aI, f, aJ, cs, ct, el, cu, em, en, cv, cw, cx, cy int32
	var eo, ac, cz, ad, cA, cB, n int32
	var ae int64
	_ = dv
	cC = m.G0
	b = cC - 80
	m.G0 = b
	if l2 != 0 {
		goto K
	}
	switch l1 {
	case 0:
		n = 19697544
		goto e
	case 1:
		goto L
	default:
	}
	af = l0 + l1
	v = l0
M:
	aN = 127
	if uint32(af) <= uint32(v) {
		h = aN
		goto w
	}
	if v&3 == 0 {
		goto N
	}
	ag = v
O:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if -1 < cE {
		v = ag + 1
		goto M
	}
P:
	h = 255
w:
	if l1 != 0 {
		goto Q
	}
	e = 19697544
c:
	if e == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aV&32 == 0 {
		goto R
	}
	if aV&64 != 0 {
		goto S
	}
	aW = 28
T:
	aX = e + aW
U:
	if l1 == 0 {
		n = e
		goto e
	}
	base.MemoryCopy(m, aX, l0, l1)
	n = e
e:
	m.G0 = b + 80
	return n
x:
	n = 0
	goto e
K:
	if l1 != 0 {
		goto V
	}
	n = 19697544
	goto e
L:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	aL = aK & 255
	if aK < 0 {
		goto W
	}
	aM = aL*24 + 19724404
X:
	n = aM
	goto e
W:
	aM = aL<<5 + 19723380
	goto X
N:
	w = v
Y:
	aO = w + 4
	if uint32(af) < uint32(aO) {
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if cD&-2139062144 == 0 {
		w = aO
		goto Y
	}
	goto P
Z:
	if w == af {
		h = aN
		goto w
	}
	ag = w
	goto O
Q:
	if 128 <= uint32(h) {
		goto aa
	}
	aP = 1
	x = 20
	D = aP
	E = 0
	F = 64
	o = aP
j:
	if -1 < l1 {
		goto ab
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, cG, 16782917)
	a = m.M
	e = cF
	goto c
ac:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, cO, 16782867)
	a = m.M
	e = cN
	goto c
aa:
	ah = 28
	if !(256 <= uint32(h)) {
		aQ = 1
		aR = 0
		x = ah
		D = aQ
		E = aR
		F = aR
		o = aQ
		goto j
	}
	if !(65536 <= uint32(h)) {
		aS = 0
		x = ah
		D = aS
		E = 1
		F = aS
		o = 2
		goto j
	}
	if 1114112 <= uint32(h) {
		goto ac
	}
	ai = 0
	x = ah
	D = ai
	E = ai
	F = ai
	o = 4
	goto j
ab:
	if !(uint32(l1) < uint32(int32(uint32(x^2147483647)>>(uint(base.I32_ctz(o))%32)))) {
		cH = Fn4493(m)
		a = m.M
		e = cH
		goto c
	}
	d = Fn2589(m, x+o*(l1+1))
	a = m.M
	if d == 0 {
		cI = Fn4493(m)
		a = m.M
		e = cI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19646544
	aT = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = aT + 1
ad:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l1
	aU = d + 16
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cJ&-256 | o<<2 | F | 32
	if !(127 < uint32(h)) {
		cK = 0
		*(*uint8)(unsafe.Add(a, uint32(d+20+l1))) = uint8(cK)
		e = d
		goto c
	}
	aj = d + 28
	if D != 0 {
		cL = 0
		*(*uint8)(unsafe.Add(a, uint32(aj+l1))) = uint8(cL)
		*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
		e = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	if E != 0 {
		cM = 0
		*(*uint16)(unsafe.Add(a, uint32(aj+l1<<1))) = uint16(cM)
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aj+l1<<2))) = 0
	e = d
	goto c
R:
	cP = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aX = cP
	goto U
S:
	aW = 20
	goto T
V:
	y = b + 12
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(cQ) < 127 {
		goto ae
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l1 <= cR-cS {
		goto af
	}
ae:
	cT = Fn3247(m, b+12, l1, 127)
	a = m.M
	if cT == -1 {
		goto a
	}
af:
	cU = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if cU != 19646544 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if al&32 == ak {
		goto ah
	}
	if al&64 != 0 {
		goto ai
	}
	aY = 28
aj:
	i = l2 + aY
ak:
	am = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	G = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	an = int32(uint32(al)>>2) & 7
	if an != 1 {
		goto al
	}
	if 255 < am {
		goto am
	}
al:
	if uint32(G) <= uint32(l0) {
		goto g
	}
	g = l0
	p = G
an:
	if base.B2i32(an == 2)&base.B2i32(255 < am) == 0 {
		goto ao
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch cW + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
ao:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if am <= H {
		ar = g
		goto k
	}
	switch an + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i+H<<2)))
	I = g
	J = c5
y:
	if J == 65534 {
		ar = I
		goto k
	}
	a7 = I
	q = J
at:
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(db) < uint32(q) {
		goto au
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < dc-a8 {
		r = a8
		goto av
	}
au:
	dd = Fn3247(m, b+12, 1, q)
	a = m.M
	if dd < 0 {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = de
av:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch df + -1 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(as+r<<2))) = q
	at = r
z:
	a9 = 1
	ba = a7 + a9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + a9
	au = ba
	av = p
ay:
	if uint32(au) < uint32(av) {
		g = au
		p = av
		goto an
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto m
	}
	Fn2323(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto b
	}
	Fn2323(m, L)
	a = m.M
b:
	aI = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if aJ != 0 {
		goto az
	}
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto n
	}
	Fn2323(m, f)
	a = m.M
n:
	el = Fn3290(m)
	a = m.M
	ac = el
o:
	n = ac
	goto e
a:
	cz = b + 12
	ad = *(*int32)(unsafe.Add(a, uint32(cz)))
	if ad == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto p
	}
	Fn2323(m, ad)
	a = m.M
p:
	goto x
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto q
	}
	Fn2323(m, aa)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cr
	if cr != 0 {
		goto a
	}
	Fn2323(m, ab)
	a = m.M
	goto a
am:
	if uint32(G) <= uint32(l0) {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ch = l0
	aF = ea
	ci = d9
aA:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+eb))))
	if uint32(cj) <= uint32(aF) {
		cm = aF
		aG = ci
		goto aB
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ck) < 255 {
		goto aC
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < ec-ed {
		cl = ck
		goto aD
	}
aC:
	ee = Fn3247(m, b+12, 1, 255)
	a = m.M
	if ee == -1 {
		goto l
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = ef
aD:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cm = cl
	aG = eg
aB:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(aG+eh))) = uint8(cj)
	ei = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei + cn
	ej = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aH = ej + cn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	ek = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(aH) < uint32(ek) {
		ch = aH
		aF = cm
		ci = aG
		goto aA
	}
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	if uint32(ax) <= uint32(l0) {
		goto i
	}
	N = l0
	bf = ax
aE:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	s = Fn1784(m, dh)
	a = m.M
	if s == 0 {
		goto d
	}
	bg = b + 48
	bh = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bh == 19611248 {
		goto aF
	}
	if bh != 19614240 {
		goto aG
	}
aF:
	di = Fn1954(m, l2, s, bg)
	a = m.M
	O = di
r:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto A
	}
	Fn2323(m, s)
	a = m.M
A:
	if O == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c != 0 {
		goto aH
	}
	bl = 0
	dl = *(*int32)(unsafe.Add(a, _consts[106]))
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = *(*int32)(unsafe.Add(a, uint32(dm+88)))
	if bm == bl {
		bn = bl
		goto aI
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	bn = dn
aI:
	do = Fn4470(m, bn, dl)
	a = m.M
	if do == 0 {
		goto d
	}
	bo = 0
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = dp + 88
	P = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo
	if P == bo {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto f
	}
	Fn2323(m, P)
	a = m.M
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b3 == 0 {
		goto s
	}
	U = b3
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto s
	}
	Fn2323(m, U)
	a = m.M
s:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b6 = N - d5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6 + 1
	d6 = Fn3347(m, l3, b+56, 16850297, 16979273, b+72, b+68, b+64, b+60, b+52, b+76, b+12)
	a = m.M
	if d6 != 0 {
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = d8
	aE = d7
aK:
	if uint32(aD) < uint32(aE) {
		N = aD
		bf = aE
		goto aE
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		goto i
	}
	Fn2323(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W == 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b9 {
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ca
	if ca != 0 {
		goto b
	}
	Fn2323(m, W)
	a = m.M
	goto b
ah:
	cV = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	i = cV
	goto ak
ai:
	aY = 20
	goto aj
ar:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+H))))
	a7 = g
	q = da
	goto at
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = ar - c6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 1
	c7 = Fn3347(m, l3, b+56, 16850297, 16979273, b+72, b+68, b+64, b+60, b+52, b+76, b+12)
	a = m.M
	if c7 != 0 {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	au = c9
	av = c8
	goto ay
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ar = A
	goto k
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	I = z
	J = ao
	goto y
aq:
	if uint32(p) <= uint32(g) {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a2 = 1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = g
	ap = c2 + a1<<(uint(a2)%32)
	aq = a1 + a2
aN:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(i+c3<<1))))
	if a3 == 65534 {
		goto aL
	}
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	a4 = 1
	a5 = A + a4
	if a5 != p {
		A = a5
		ap = ap + 2
		aq = aq + a4
		goto aN
	}
	goto g
ap:
	if uint32(p) <= uint32(g) {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = g
aO:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(i+cZ<<1))))
	if uint32(cX) < uint32(ao) {
		goto aM
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(cY+c0))) = uint8(ao)
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c1 + aZ
	a0 = z + aZ
	if a0 != p {
		z = a0
		goto aO
	}
	goto g
as:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(i+H<<1))))
	I = g
	J = c4
	goto y
ax:
	*(*uint16)(unsafe.Add(a, uint32(as+r<<1))) = uint16(q)
	at = r
	goto z
aw:
	*(*uint8)(unsafe.Add(a, uint32(as+r))) = uint8(q)
	dg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = dg
	goto z
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if X == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto t
	}
	Fn2323(m, X)
	a = m.M
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto u
	}
	Fn2323(m, Y)
	a = m.M
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto a
	}
	Fn2323(m, Z)
	a = m.M
	goto a
aG:
	bi = Fn506(m, l2, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	if bi != 0 {
		O = 1
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, _consts[107]))
	dk = Fn4474(m, dj)
	a = m.M
	if dk == 0 {
		O = -1
		goto r
	}
	Fn4479(m)
	a = m.M
	O = 0
	goto r
aH:
	bs = 19619644
	if c == bs {
		U = bs
		goto aJ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(dq+84)))
	if bt&16777216 == 0 {
		goto aP
	}
	dr = m.G0
	Q = dr - 16
	m.G0 = Q
	j = Fn1789(m, c, Q+12)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ds == 0 {
		goto aQ
	}
	dt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dt, 16876685)
	a = m.M
aQ:
	m.G0 = Q + 16
	if j == 65534 {
		goto f
	}
	if uint32(j) < 1114112 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1114112
	du = *(*int32)(unsafe.Add(a, _consts[10]))
	dv = Fn4454(m, du, 17004066, b)
	a = m.M
	goto d
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto v
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto v
	}
	Fn2323(m, T)
	a = m.M
v:
	b2 = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b2
	aD = b2
	aE = bf
	goto aK
aS:
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dR)
	S = b + 12
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l != 0 {
		goto aT
	}
	aC = 0
C:
	if aC == -1 {
		goto d
	}
	goto B
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 1
	goto B
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = dQ
	goto h
aU:
	*(*uint8)(unsafe.Add(a, uint32(ay+t))) = uint8(j)
	goto D
aP:
	if bt&268435456 == 0 {
		goto aV
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dB != 1 {
		goto aS
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = B & 32
	switch int32(uint32(B)>>2)&7 + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	if az == 0 {
		goto aY
	}
	if B&64 != 0 {
		goto aZ
	}
	bx = 28
a0:
	by = c + bx
a1:
	dJ = *(*int32)(unsafe.Add(a, uint32(by)))
	R = dJ
E:
	if R == 65534 {
		goto f
	}
	k = R
F:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(dK) < uint32(k) {
		goto a2
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < dL-bz {
		u = bz
		goto a3
	}
a2:
	dM = Fn3247(m, b+12, 1, k)
	a = m.M
	if dM < 0 {
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = dN
a3:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch dO + -1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aA+u<<2))) = k
	C = u
	goto h
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(dw) < uint32(j) {
		goto a6
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < dx-bu {
		t = bu
		goto a7
	}
a6:
	dy = Fn3247(m, b+12, 1, j)
	a = m.M
	if dy < 0 {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = dz
a7:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch dA + -1 {
	case 0:
		goto aU
	case 1:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ay+t<<2))) = j
	C = t
	goto h
a8:
	*(*uint16)(unsafe.Add(a, uint32(ay+t<<1))) = uint16(j)
	C = t
	goto h
aV:
	dP = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dP, 16835198)
	a = m.M
	goto d
aX:
	if az == 0 {
		goto a9
	}
	if B&64 != 0 {
		goto ba
	}
	bw = 28
bb:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+bw))))
	R = dF
	goto E
aW:
	if az == 0 {
		goto bc
	}
	if B&64 != 0 {
		goto bd
	}
	bv = 28
be:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c+bv))))
	k = dC
	goto F
bc:
	dD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	k = dE
	goto F
bd:
	bv = 20
	goto be
a9:
	dG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	R = dH
	goto E
ba:
	bw = 20
	goto bb
aY:
	dI = *(*int32)(unsafe.Add(a, uint32(c+28)))
	by = dI
	goto a1
aZ:
	bx = 20
	goto a0
a5:
	*(*uint16)(unsafe.Add(a, uint32(aA+u<<1))) = uint16(k)
	C = u
	goto h
a4:
	*(*uint8)(unsafe.Add(a, uint32(aA+u))) = uint8(k)
	goto D
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bA&64 != 0 {
		aB = 127
		goto bf
	}
	bB = 2
	bC = int32(uint32(bA)>>(uint(bB)%32)) & 7
	if bC == bB {
		goto bg
	}
	bD = 1114111
bh:
	if bC == 1 {
		goto bi
	}
	bE = bD
bj:
	aB = bE
bf:
	dS = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if uint32(dS) < uint32(aB) {
		goto bk
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if l <= dT-bF {
		bW = bF
		goto G
	}
bk:
	dU = *(*int32)(unsafe.Add(a, uint32(S)))
	if dU != 0 {
		goto H
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b+44))))
	if dV != 0 {
		goto H
	}
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(b+45))) = uint8(dW)
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	bH = c + 16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI&64 != 0 {
		bN = 127
		goto bm
	}
	bJ = 2
	bK = int32(uint32(bI)>>(uint(bJ)%32)) & 7
	if bK == bJ {
		goto bn
	}
	bL = 1114111
bo:
	if bK == 1 {
		goto bp
	}
	bM = bL
bq:
	bN = bM
bm:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bO&32 == 0 {
		goto br
	}
	if bO&64 != 0 {
		goto bs
	}
	bP = 28
bt:
	bQ = c + bP
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bQ
	bR = 0
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b+45))))
	if dY != 0 {
		bS = bR
		bT = bR
		goto bv
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bS = int32(uint32(dZ)>>2) & 7
	bT = l
bv:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bT
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bS
	bU = b + 32
	d0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = d0 + l
	aC = 0
	goto C
bg:
	bD = 65535
	goto bh
bi:
	bE = 255
	goto bj
I:
	aC = bZ
	goto C
G:
	bX = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn3299(m, d3, bW, c, bX, l)
	a = m.M
	bY = b + 32
	d4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = d4 + l
	bZ = bX
	goto I
H:
	bV = -1
	d1 = Fn3247(m, S, l, aB)
	a = m.M
	if d1 == bV {
		bZ = bV
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bW = d2
	goto G
bn:
	bL = 65535
	goto bo
bp:
	bM = 255
	goto bq
br:
	dX = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bQ = dX
	goto bu
bs:
	bP = 20
	goto bt
az:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b+45))))
	if em != cu {
		ac = f
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if en != aJ {
		goto bw
	}
	cy = f
bx:
	eo = Fn3295(m, cy)
	a = m.M
	ac = eo
	goto o
bw:
	cv = Fn3296(m, f, aJ)
	a = m.M
	if cv != 0 {
		cy = cv
		goto bx
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto J
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto J
	}
	Fn2323(m, f)
	a = m.M
J:
	ac = 0
	goto o
}
func Fn3421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ff, b, fg, fh, fi, S, bL, bM, aU, bN, fj, B, z, fk, aq, aV int32
	var bO, fl, bP, bQ, bR, bS, bT, bU, bV, H, bW, bX, fm, bY, aW, bZ int32
	var fn, b0, b1, fo, fp, fq, fr, I, T, fs, ft, fu, fv, b2, ar, b3 int32
	var b4, aX, aY, as, aZ, a0, a1, at, b5, au, av, a2, b6, b7, fw, U int32
	var b8, aw, a3, b9, fx, a4, V, ca, J, ax, a5, cb, cc, W, fy, w int32
	var ay, X, fz, cd, ce, cf, Y, fA, fB, fC, cg, fD, ch, ci, fE, fF int32
	var a6, cj, a7, ck, fG, fH, a8, cl, a9, cm, n, l, fI, cn, co, ba int32
	var bb, fJ, Z, bc, cp, fK, fL, fM, cq, fN, fO, fP, cr, fQ, cs, fR int32
	var K, az, aa, ab, ct, cu, cv, aA, cw, cx, aB, bd, cy, cz, be, bf int32
	var bg, cA, fS, cB, cC, bh, bi, cD, cE, fT, cF, cG, cH, fU, cI, bj int32
	var cJ, cK, c, q, i, fV, fW, fX, A, ac, fY, x, aC, ad, fZ, cL int32
	var cM, cN, ae, f0, f1, f2, cO, f3, cP, cQ, f4, f5, bk, cR, bl, cS int32
	var f6, f7, bm, cT, bn, cU, o, d, f8, f9, cV, ga, gb, L, bo, gc int32
	var gd, bp, cW, cX, cY, bq, cZ, af, br, bs, ge, gf, gg, bt, ag, gh int32
	var y, aD, ah, gi, c0, c1, c2, ai, gj, gk, gl, c3, gm, c4, c5, gn int32
	var gp, bu, c6, bv, c7, gq, gr, bw, c8, bx, c9, p, aj, da, db, dc int32
	var N, gs, gt, O, gu, gv, by, gw, dd, gx, gy, gz, aE, h, gA, gB int32
	var ak, de, df, gC, gD, gE, dg, gF, gG, al, dh, di, gH, gI, gJ, dj int32
	var gK, am, dk, dl, gL, gM, gN, dm, dn, aF, an, do, dp, P, dq, dr int32
	var ds, gO, dt, C, gP, du, j, g, dv, gQ, gR, gS, dw, dx, dy, gT int32
	var aG, dz, gU, gV, gW, gX, gY, gZ, dA, dB, dC, dD, bz, bA, Q, dE int32
	var g0, g1, dF, dG, aH, aI, dH, dI, dJ, dK, k, aJ, D, dL, dM, dN int32
	var dO, dP, bB, g2, g3, dQ, g4, g5, g6, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, g7, d1, d2, g8, g9, d3, d4, d5, ha, d6, hb, hc, d7 int32
	var d8, hd, d9, he, ea, bC, aK, eb, ec, aL, ed, ee, ef, hf, eg, ao int32
	var hg, hh, eh, hi, hj, R, bD, hk, ei, ej, hl, bE, ek, el, em, en int32
	var aM, E, eo, ep, eq, er, es, bF, hm, hn, et, ho, hp, hq, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, hr, eE, eF, hs, ht, eG, eH, eI int32
	var hu, eJ, hv, hw, eK, eL, hx, eM, hy, eN, bG, aN, eO, eP, t, F int32
	var u, eQ, eR, eS, eT, bH, r, bI, eU, eV, hz, eW, hA, hB, eX, eY int32
	var eZ, e0, hC, aO, bJ, s, bK, e1, e2, hD, e3, hE, hF, e4, e5, e6 int32
	var e7, hG, aP, e, f, e8, aQ, e9, fa, aR, aS, fb, fc, G, ap, fd int32
	var fe, v int32
	var aT int64
	_, _, _, _, _, _, _, _, _ = fr, fF, f5, gp, gz, gE, gJ, gN, g1
	ff = m.G0
	b = ff - 208
	m.G0 = b
	if l1 != 0 {
		goto al
	}
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[10]))
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	S = Fn3310(m, 16861263)
	a = m.M
	if S == fg {
		goto o
	}
	Fn4458(m, fi, fh, S)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto o
	}
	Fn2323(m, S)
	a = m.M
o:
	v = 0
e:
	m.G0 = b + 208
	return v
al:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aU&32 == 0 {
		goto am
	}
	if aU&64 != 0 {
		goto an
	}
	bN = 28
ao:
	B = l0 + bN
ap:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z != 0 {
		goto aq
	}
	fk = m.G0
	aq = fk - 16
	m.G0 = aq
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aV != 19646544 {
		goto ar
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bO {
		I = l0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
	I = l0
f:
	m.G0 = aq + 16
	v = I
	goto e
am:
	fj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	B = fj
	goto ap
an:
	bN = 20
	goto ao
aq:
	T = b + 28
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(T))) = aT
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 127
	fs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(fs) < 127 {
		goto as
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z <= ft-fu {
		goto D
	}
as:
	fv = Fn3247(m, b+28, z, 127)
	a = m.M
	if fv != -1 {
		goto D
	}
	b2 = b + 28
	ar = *(*int32)(unsafe.Add(a, uint32(b2)))
	if ar == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b4
	if b4 != 0 {
		goto p
	}
	Fn2323(m, ar)
	a = m.M
p:
	v = 0
	goto e
ar:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if fl&16 == 0 {
		goto at
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bQ&64 != 0 {
		bV = 127
		goto au
	}
	bR = 2
	bS = int32(uint32(bQ)>>(uint(bR)%32)) & 7
	if bS == bR {
		goto av
	}
	bT = 1114111
aw:
	if bS == 1 {
		goto ax
	}
	bU = bT
ay:
	bV = bU
au:
	H = Fn3297(m, bP, bV)
	a = m.M
	if H != 0 {
		goto az
	}
	I = 0
	goto f
at:
	fo = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = fo
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[10]))
	fr = Fn4454(m, fq, 16779759, aq)
	a = m.M
	I = fp
	goto f
av:
	bT = 65535
	goto aw
ax:
	bU = 255
	goto ay
az:
	bW = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if bW&32 == 0 {
		goto aA
	}
	if bW&64 != 0 {
		goto aB
	}
	bX = 28
aC:
	bY = H + bX
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aW&32 == 0 {
		goto aE
	}
	if aW&64 != 0 {
		goto aF
	}
	bZ = 28
aG:
	b0 = l0 + bZ
aH:
	b1 = int32(uint32(aW)>>2) & 7 * bP
	if b1 != 0 {
		goto aI
	}
	I = H
	goto f
aA:
	fm = *(*int32)(unsafe.Add(a, uint32(H+28)))
	bY = fm
	goto aD
aB:
	bX = 20
	goto aC
aE:
	fn = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b0 = fn
	goto aH
aF:
	bZ = 20
	goto aG
aI:
	base.MemoryCopy(m, bY, b0, b1)
	I = H
	goto f
D:
	aX = 0
	if l2 == aX {
		a2 = aX
		goto aJ
	}
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if as == 0 {
		au = aY
		av = as
		goto q
	}
	if as != aY&255 {
		au = aY
		av = as
		goto q
	}
	aZ = l2 + 1
	a0 = 16892376
aK:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if at == 0 {
		au = a1
		av = at
		goto q
	}
	b5 = 1
	if at == a1&255 {
		aZ = aZ + b5
		a0 = a0 + b5
		goto aK
	}
	au = a1
	av = at
q:
	a2 = base.B2i32(av-au&255 == 0)
aJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b6&64 == 0 {
		bj = aX
		goto aL
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryFill(m, b+64, int32(255), int32(128))
	if b6&32 == 0 {
		goto aM
	}
	U = l0 + 20
aN:
	b8 = U + b7
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	if a3&32 == 0 {
		goto aO
	}
	if a3&64 != 0 {
		goto aP
	}
	b9 = 28
aQ:
	a4 = aw + b9
aR:
	if uint32(b8) <= uint32(U) {
		cB = U
		cC = 1
		bh = aw
		bi = a3
		cD = a4
		goto aS
	}
	V = U
	ca = b7
	J = a4
aT:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a5 = b + 64 + ax
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cb != 255 {
		aB = cb
		goto r
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cc
	W = b + 204
	fy = m.G0
	w = fy - 16
	m.G0 = w
	ay = -1
	X = Fn1784(m, ax)
	a = m.M
	if X == cc {
		n = ay
		goto b
	}
	fz = Fn510(m, l1, X, w+12)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto E
	}
	Fn2323(m, X)
	a = m.M
E:
	if fz != 0 {
		goto aU
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	n = cf
b:
	m.G0 = w + 16
	if n != 0 {
		goto aV
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if l != 19619644 {
		goto aW
	}
	az = 254
F:
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(az)
	aa = az
	ab = 0
i:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto G
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto G
	}
	Fn2323(m, l)
	a = m.M
G:
	if ab == 0 {
		aB = aa
		goto r
	}
	be = V
	bf = 0
	bg = J
H:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(cA+16)))
	cB = be
	cC = bf
	bh = cA
	bi = fS
	cD = bg
aS:
	if bi&32 == 0 {
		goto aX
	}
	if bi&64 != 0 {
		goto aY
	}
	cE = 28
aZ:
	cF = bh + cE
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD - cF
	cG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cG&32 == 0 {
		goto a1
	}
	if cG&64 != 0 {
		goto a2
	}
	cH = 28
a3:
	cI = l0 + cH
a4:
	if cC != 0 {
		goto a5
	}
	bj = cB - cI
aL:
	if z <= bj {
		goto j
	}
	cJ = int32(uint32(aU)>>2)&7 + -1
	cK = 0
	c = cK
	q = bj
	i = cK
a6:
	switch cJ {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	fX = *(*int32)(unsafe.Add(a, uint32(B+q<<2)))
	A = fX
I:
	ac = b + 64
	fY = m.G0
	x = fY - 16
	m.G0 = x
	aC = -1
	ad = Fn1784(m, A)
	a = m.M
	if ad == 0 {
		o = aC
		goto c
	}
	fZ = Fn510(m, l1, ad, x+12)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto J
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto J
	}
	Fn2323(m, ad)
	a = m.M
J:
	if fZ != 0 {
		goto a9
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = cN
	o = cN
c:
	m.G0 = x + 16
	if o != 0 {
		e = c
		f = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d != 0 {
		goto ba
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(f8) < uint32(A) {
		goto bb
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < f9-cV {
		L = cV
		goto bc
	}
bb:
	ga = Fn3247(m, b+28, 1, A)
	a = m.M
	if ga < 0 {
		e = c
		f = i
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	L = gb
bc:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch gc + -1 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bo+L<<2))) = A
	bp = L
K:
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp + cW
	t = c
	F = q + cW
	u = i
g:
	if F < z {
		c = t
		q = F
		i = u
		goto a6
	}
	if t == 0 {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eQ {
		goto s
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eR
	if eR != 0 {
		goto s
	}
	Fn2323(m, t)
	a = m.M
s:
	if u == 0 {
		goto j
	}
	eS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eS {
		goto j
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eT
	if eT != 0 {
		goto j
	}
	Fn2323(m, u)
	a = m.M
j:
	bH = b + 28
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if bI != 0 {
		goto bf
	}
	if r == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eU {
		goto t
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eV
	if eV != 0 {
		goto t
	}
	Fn2323(m, r)
	a = m.M
t:
	hz = Fn3290(m)
	a = m.M
	aO = hz
u:
	v = aO
	goto e
k:
	ap = 0
	if G == ap {
		v = ap
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fd {
		v = ap
		goto e
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fe
	if fe != 0 {
		v = ap
		goto e
	}
	Fn2323(m, G)
	a = m.M
	v = ap
	goto e
L:
	fb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fb {
		G = aS
		goto k
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fc
	if fc != 0 {
		G = aS
		goto k
	}
	Fn2323(m, aR)
	a = m.M
	G = aS
	goto k
a:
	e8 = b + 28
	aQ = *(*int32)(unsafe.Add(a, uint32(e8)))
	if aQ == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e9 {
		goto v
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fa
	if fa != 0 {
		goto v
	}
	Fn2323(m, aQ)
	a = m.M
v:
	if e == 0 {
		G = f
		goto k
	}
	aR = e
	aS = f
	goto L
w:
	Fn2323(m, d)
	a = m.M
	e = c
	f = i
	goto a
a5:
	bJ = b + 28
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if bK != 0 {
		goto bg
	}
	if s == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e1 {
		goto x
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e2
	if e2 != 0 {
		goto x
	}
	Fn2323(m, s)
	a = m.M
x:
	hD = Fn3290(m)
	a = m.M
	aP = hD
y:
	v = aP
	goto e
aM:
	fw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	U = fw
	goto aN
aO:
	fx = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	a4 = fx
	goto aR
aP:
	b9 = 20
	goto aQ
bh:
	be = b8
	bf = cy
	bg = bd
	goto H
r:
	if aB&255 != 254 {
		goto bi
	}
	if a2 != 0 {
		bd = J
		goto M
	}
	be = V
	bf = 0
	bg = J
	goto H
aV:
	cv = b + 28
	aA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if aA == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cx
	if cx != 0 {
		goto z
	}
	Fn2323(m, aA)
	a = m.M
z:
	v = 0
	goto e
aU:
	Y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if Y != 0 {
		goto bj
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[106]))
	fC = Fn4474(m, fB)
	a = m.M
	if fC == fA {
		n = ay
		goto b
	}
	Fn4479(m)
	a = m.M
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	n = cg
	goto b
bj:
	if Y == 19619644 {
		*(*int32)(unsafe.Add(a, uint32(W))) = 19619644
		n = 0
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(fD+84)))
	if ch&16777216 == 0 {
		goto bk
	}
	ci = Fn1790(m, Y)
	a = m.M
	if uint32(ci) < 1114112 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1114112
	fE = *(*int32)(unsafe.Add(a, _consts[9]))
	fF = Fn4454(m, fE, 17004066, w)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cj {
		n = ay
		goto b
	}
	a7 = -1
	ck = cj + a7
	*(*int32)(unsafe.Add(a, uint32(a6))) = ck
	if ck != 0 {
		n = a7
		goto b
	}
	Fn2323(m, a6)
	a = m.M
	n = a7
	goto b
bk:
	if ch&268435456 == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	n = 0
	goto b
bl:
	fG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(W))) = fG
	*(*int32)(unsafe.Add(a, uint32(b+200))) = ci
	n = 0
	goto b
bm:
	fH = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, fH, 16835198)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cl {
		n = ay
		goto b
	}
	a9 = -1
	cm = cl + a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = cm
	if cm != 0 {
		n = a9
		goto b
	}
	Fn2323(m, a8)
	a = m.M
	n = a9
	goto b
aW:
	if l == 0 {
		*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(ax)
		aB = ax
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(fI+84)))
	if cn&16777216 == 0 {
		goto bn
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if uint32(co) <= 127 {
		az = co
		goto F
	}
	aa = 255
	ab = 1
	goto i
bn:
	ba = 255
	if cn&268435456 == 0 {
		aa = ba
		ab = 1
		goto i
	}
	bb = 1
	fJ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if fJ != bb {
		aa = ba
		ab = bb
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+16)))
	bc = Z & 32
	switch int32(uint32(Z)>>2)&7 + -1 {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
	}
	if bc == 0 {
		goto bq
	}
	if Z&64 != 0 {
		goto br
	}
	cr = 28
bs:
	cs = l + cr
bt:
	fR = *(*int32)(unsafe.Add(a, uint32(cs)))
	K = fR
l:
	if 127 < uint32(K) {
		aa = ba
		ab = bb
		goto i
	}
	az = K
	goto F
bp:
	if bc == 0 {
		goto bu
	}
	if Z&64 != 0 {
		goto bv
	}
	cq = 28
bw:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(l+cq))))
	K = fN
	goto l
bo:
	if bc == 0 {
		goto bx
	}
	if Z&64 != 0 {
		goto by
	}
	cp = 28
bz:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l+cp))))
	K = fK
	goto l
bx:
	fL = *(*int32)(unsafe.Add(a, uint32(l+28)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	K = fM
	goto l
by:
	cp = 20
	goto bz
bu:
	fO = *(*int32)(unsafe.Add(a, uint32(l+28)))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(fO))))
	K = fP
	goto l
bv:
	cq = 20
	goto bw
bq:
	fQ = *(*int32)(unsafe.Add(a, uint32(l+28)))
	cs = fQ
	goto bt
br:
	cr = 20
	goto bs
M:
	cy = 1
	cz = ca + -1
	if cz != 0 {
		V = V + cy
		ca = cz
		J = bd
		goto aT
	}
	goto bh
bi:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aB)
	bd = J + 1
	goto M
aX:
	fT = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	cF = fT
	goto a0
aY:
	cE = 20
	goto aZ
a1:
	fU = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cI = fU
	goto a4
a2:
	cH = 20
	goto a3
a8:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(B+q<<1))))
	A = fW
	goto I
a7:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(B+q))))
	A = fV
	goto I
a9:
	ae = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ae != 0 {
		goto bA
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[106]))
	f2 = Fn4474(m, f1)
	a = m.M
	if f2 == f0 {
		o = aC
		goto c
	}
	Fn4479(m)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	o = cO
	goto c
bA:
	if ae == 19619644 {
		*(*int32)(unsafe.Add(a, uint32(ac))) = 19619644
		o = 0
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(f3+84)))
	if cP&16777216 == 0 {
		goto bB
	}
	cQ = Fn1790(m, ae)
	a = m.M
	if uint32(cQ) < 1114112 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1114112
	f4 = *(*int32)(unsafe.Add(a, _consts[9]))
	f5 = Fn4454(m, f4, 17004066, x)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cR {
		o = aC
		goto c
	}
	bl = -1
	cS = cR + bl
	*(*int32)(unsafe.Add(a, uint32(bk))) = cS
	if cS != 0 {
		o = bl
		goto c
	}
	Fn2323(m, bk)
	a = m.M
	o = bl
	goto c
bB:
	if cP&268435456 == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	o = 0
	goto c
bC:
	f6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f6
	*(*int32)(unsafe.Add(a, uint32(b+204))) = cQ
	o = 0
	goto c
bD:
	f7 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, f7, 16835198)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cT {
		o = aC
		goto c
	}
	bn = -1
	cU = cT + bn
	*(*int32)(unsafe.Add(a, uint32(bm))) = cU
	if cU != 0 {
		o = bn
		goto c
	}
	Fn2323(m, bm)
	a = m.M
	o = bn
	goto c
ba:
	if d != 19619644 {
		goto bE
	}
	cX = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, _consts[109])) = cY
	if cY != 0 {
		goto N
	}
	Fn2323(m, 19619644)
	a = m.M
N:
	bq = q + 1
	if z <= bq {
		N = bq
		goto A
	}
	cZ = 2
	af = bq
	br = B + 4 + q<<(uint(cZ)%32)
	bs = q<<1 + cZ
bF:
	switch cJ {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	gg = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = gg
O:
	ag = b + 64
	gh = m.G0
	y = gh - 16
	m.G0 = y
	aD = -1
	ah = Fn1784(m, bt)
	a = m.M
	if ah == 0 {
		p = aD
		goto d
	}
	gi = Fn510(m, l1, ah, y+12)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto P
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto P
	}
	Fn2323(m, ah)
	a = m.M
P:
	if gi != 0 {
		goto bI
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2
	p = c2
d:
	m.G0 = y + 16
	if p != 0 {
		e = c
		f = i
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		N = af
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto Q
	}
	Fn2323(m, aj)
	a = m.M
Q:
	if aj != 19619644 {
		N = af
		goto A
	}
	dc = af + 1
	if z != dc {
		af = dc
		br = br + 4
		bs = bs + 2
		goto bF
	}
	N = z
A:
	if a2 == 0 {
		goto bJ
	}
	t = c
	F = N
	u = i
	goto g
be:
	*(*uint16)(unsafe.Add(a, uint32(bo+L<<1))) = uint16(A)
	bp = L
	goto K
bd:
	*(*uint8)(unsafe.Add(a, uint32(bo+L))) = uint8(A)
	gd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = gd
	goto K
bE:
	hf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eg = *(*int32)(unsafe.Add(a, uint32(hf+84)))
	if eg&16777216 == 0 {
		goto bK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(hg) < uint32(ao) {
		goto bL
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < hh-eh {
		R = eh
		goto bM
	}
bL:
	hi = Fn3247(m, b+28, 1, ao)
	a = m.M
	if hi < 0 {
		goto bN
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = hj
bM:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch hk + -1 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bD+R<<2))) = ao
	bE = R
R:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE + 1
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto m
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el == 0 {
		goto S
	}
m:
	t = c
	F = q + 1
	u = i
	goto g
bH:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(B+bs))))
	bt = gf
	goto O
bG:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(B+af))))
	bt = ge
	goto O
bI:
	ai = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ai != 0 {
		goto bQ
	}
	gj = 0
	gk = *(*int32)(unsafe.Add(a, _consts[106]))
	gl = Fn4474(m, gk)
	a = m.M
	if gl == gj {
		p = aD
		goto d
	}
	Fn4479(m)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3
	p = c3
	goto d
bQ:
	if ai == 19619644 {
		*(*int32)(unsafe.Add(a, uint32(ag))) = 19619644
		p = 0
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(gm+84)))
	if c4&16777216 == 0 {
		goto bR
	}
	c5 = Fn1790(m, ai)
	a = m.M
	if uint32(c5) < 1114112 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 1114112
	gn = *(*int32)(unsafe.Add(a, _consts[9]))
	gp = Fn4454(m, gn, 17004066, y)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c6 {
		p = aD
		goto d
	}
	bv = -1
	c7 = c6 + bv
	*(*int32)(unsafe.Add(a, uint32(bu))) = c7
	if c7 != 0 {
		p = bv
		goto d
	}
	Fn2323(m, bu)
	a = m.M
	p = bv
	goto d
bR:
	if c4&268435456 == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai
	p = 0
	goto d
bS:
	gq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ag))) = gq
	*(*int32)(unsafe.Add(a, uint32(b+204))) = c5
	p = 0
	goto d
bT:
	gr = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, gr, 16835198)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c8 {
		p = aD
		goto d
	}
	bx = -1
	c9 = c8 + bx
	*(*int32)(unsafe.Add(a, uint32(bw))) = c9
	if c9 != 0 {
		p = bx
		goto d
	}
	Fn2323(m, bw)
	a = m.M
	p = bx
	goto d
bJ:
	if i != 0 {
		h = i
		goto T
	}
	gs = 0
	gt = m.G0
	O = gt - 16
	m.G0 = O
	gu = *(*int32)(unsafe.Add(a, _consts[11]))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[110])))
	if l2 != 0 {
		goto bU
	}
	by = 16795051
bV:
	gw = Fn2030(m, gv, by, O+12)
	a = m.M
	if gw < 0 {
		aE = gs
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if dd != 0 {
		aE = dd
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[106]))
	gz = Fn4454(m, gy, 17023042, O)
	a = m.M
	aE = gx
U:
	m.G0 = O + 16
	if aE != 0 {
		h = aE
		goto T
	}
	e = c
	f = 0
	goto a
T:
	if c == 0 {
		goto bW
	}
	gA = 0
	gB = m.G0
	ak = gB - 16
	m.G0 = ak
	de = *(*int32)(unsafe.Add(a, uint32(c+4)))
	df = *(*int32)(unsafe.Add(a, _consts[8]))
	if de == df {
		goto V
	}
	gC = Fn2866(m, de, df)
	a = m.M
	if gC != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 16839239
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c
	gD = *(*int32)(unsafe.Add(a, _consts[10]))
	gE = Fn4454(m, gD, 16954339, ak)
	a = m.M
	dg = -1
bX:
	m.G0 = ak + 16
	if dg != 0 {
		goto W
	}
	gF = 0
	gG = m.G0
	al = gG - 16
	m.G0 = al
	dh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	if dh == di {
		goto X
	}
	gH = Fn2866(m, dh, di)
	a = m.M
	if gH != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 16839239
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = c
	gI = *(*int32)(unsafe.Add(a, _consts[10]))
	gJ = Fn4454(m, gI, 16954339, al)
	a = m.M
	dj = -1
bY:
	m.G0 = al + 16
	if dj != 0 {
		goto W
	}
	gK = m.G0
	am = gK - 16
	m.G0 = am
	dk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dl = *(*int32)(unsafe.Add(a, _consts[8]))
	if dk == dl {
		goto Y
	}
	gL = Fn2866(m, dk, dl)
	a = m.M
	if gL != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 16839239
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = c
	gM = *(*int32)(unsafe.Add(a, _consts[10]))
	gN = Fn4454(m, gM, 16954339, am)
	a = m.M
	P = -1
h:
	m.G0 = am + 16
	if P == 0 {
		j = c
		goto Z
	}
W:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq <= 1073741823 {
		goto bZ
	}
	e = 0
	f = h
	goto a
bU:
	by = l2
	goto bV
b0:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI + 1
b1:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK != 0 {
		goto aa
	}
	Fn2323(m, g)
	a = m.M
aa:
	k = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if k == 0 {
		goto B
	}
	aJ = b + 28
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D != 0 {
		goto b2
	}
	bC = 0
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if -1 < bC {
		goto b3
	}
	if 1073741823 < aK {
		goto B
	}
	eb = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eb
	if eb != 0 {
		goto B
	}
	Fn2323(m, k)
	a = m.M
B:
	ec = b + 28
	aL = *(*int32)(unsafe.Add(a, uint32(ec)))
	if aL == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto C
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto C
	}
	Fn2323(m, aL)
	a = m.M
C:
	aR = j
	aS = h
	goto L
n:
	Fn2323(m, aI)
	a = m.M
	e = aH
	f = h
	goto a
Z:
	g = Fn903(m, h, j)
	a = m.M
	if g == 0 {
		e = j
		f = h
		goto a
	}
	dv = 4
	gQ = *(*int32)(unsafe.Add(a, uint32(g+dv)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+87))))
	if gR&dv != 0 {
		goto b4
	}
	gS = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, gS, 16901171)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dw {
		e = j
		f = h
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dx
	if dx != 0 {
		e = j
		f = h
		goto a
	}
	aH = j
	aI = g
	goto n
bW:
	gO = m.G0
	dt = 16
	C = gO - dt
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = l0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 16979273
	gP = *(*int32)(unsafe.Add(a, _consts[111]))
	du = Fn909(m, gP, 16811063, C)
	a = m.M
	m.G0 = C + dt
	if du != 0 {
		j = du
		goto Z
	}
	e = 0
	f = h
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = q
	dg = gA
	goto bX
X:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = N
	dj = gF
	goto bY
Y:
	dm = Fn3310(m, 16979273)
	a = m.M
	if dm == 0 {
		P = -1
		goto h
	}
	dn = c + 52
	aF = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm
	an = 0
	if aF == an {
		P = an
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < do {
		P = an
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dp
	if dp != 0 {
		P = an
		goto h
	}
	Fn2323(m, aF)
	a = m.M
	P = an
	goto h
bZ:
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	ds = 0
	if dr == ds {
		aH = ds
		aI = c
		goto n
	}
	e = 0
	f = h
	goto a
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 204
	dy = 16
	gT = m.G0
	aG = gT - dy
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = b + dy
	dz = 4
	gU = *(*int32)(unsafe.Add(a, uint32(g+dz)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU+87))))
	if gV&dz != 0 {
		goto b5
	}
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, gX, 16900702)
	a = m.M
	dA = gW
b6:
	m.G0 = aG + 16
	if dA != 0 {
		goto b7
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dB {
		e = j
		f = h
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dC
	if dC != 0 {
		e = j
		f = h
		goto a
	}
	aH = j
	aI = g
	goto n
b7:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if -1 < bz {
		Q = bz
		goto b8
	}
	bA = dD + bz
	if bA < 0 {
		dE = bA
		goto b9
	}
	Q = bA
b8:
	if Q <= dD {
		goto b0
	}
	dE = Q
b9:
	*(*int32)(unsafe.Add(a, uint32(b))) = dE
	g0 = *(*int32)(unsafe.Add(a, _consts[112]))
	g1 = Fn4454(m, g0, 16821597, b)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		e = j
		f = h
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		e = j
		f = h
		goto a
	}
	aH = j
	aI = g
	goto n
b5:
	gY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	gZ = Fn4600(m, g, g+16, gY, 16901168, aG+12, 0)
	a = m.M
	dA = gZ
	goto b6
b3:
	if 1073741823 < aK {
		t = j
		F = Q
		u = h
		goto g
	}
	ef = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ef
	if ef != 0 {
		t = j
		F = Q
		u = h
		goto g
	}
	Fn2323(m, k)
	a = m.M
	t = j
	F = Q
	u = h
	goto g
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if dL&64 != 0 {
		bB = 127
		goto ca
	}
	dM = 2
	dN = int32(uint32(dL)>>(uint(dM)%32)) & 7
	if dN == dM {
		goto cb
	}
	dO = 1114111
cc:
	if dN == 1 {
		goto cd
	}
	dP = dO
ce:
	bB = dP
ca:
	g2 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(g2) < uint32(bB) {
		goto cf
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if D <= g3-dQ {
		d7 = dQ
		goto ac
	}
cf:
	g4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if g4 != 0 {
		goto ad
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+60))))
	if g5 != 0 {
		goto ad
	}
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(g6)
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dR + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k
	dS = k + 16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dT&64 != 0 {
		dY = 127
		goto ch
	}
	dU = 2
	dV = int32(uint32(dT)>>(uint(dU)%32)) & 7
	if dV == dU {
		goto ci
	}
	dW = 1114111
cj:
	if dV == 1 {
		goto ck
	}
	dX = dW
cl:
	dY = dX
ch:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dZ&32 == 0 {
		goto cm
	}
	if dZ&64 != 0 {
		goto cn
	}
	d0 = 28
co:
	d1 = k + d0
cp:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = d1
	d2 = 0
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+61))))
	if g8 != 0 {
		d3 = d2
		d4 = d2
		goto cq
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	d3 = int32(uint32(g9)>>2) & 7
	d4 = D
cq:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = d4
	*(*int32)(unsafe.Add(a, uint32(b+36))) = d3
	d5 = b + 48
	ha = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = ha + D
	bC = 0
	goto ab
cb:
	dO = 65535
	goto cc
cd:
	dP = 255
	goto ce
ae:
	bC = ea
	goto ab
ac:
	d8 = 0
	hd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Fn3299(m, hd, d7, k, d8, D)
	a = m.M
	d9 = b + 48
	he = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = he + D
	ea = d8
	goto ae
ad:
	d6 = -1
	hb = Fn3247(m, aJ, D, bB)
	a = m.M
	if hb == d6 {
		ea = d6
		goto ae
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b+48)))
	d7 = hc
	goto ac
ci:
	dW = 65535
	goto cj
ck:
	dX = 255
	goto cl
cm:
	g7 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	d1 = g7
	goto cp
cn:
	d0 = 20
	goto co
S:
	Fn2323(m, d)
	a = m.M
	goto m
bK:
	if eg&268435456 != 0 {
		goto cr
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		e = c
		f = i
		goto a
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en == 0 {
		goto w
	}
	e = c
	f = i
	goto a
bO:
	*(*uint8)(unsafe.Add(a, uint32(bD+R))) = uint8(ao)
	hl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bE = hl
	goto R
bN:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		e = c
		f = i
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		e = c
		f = i
		goto a
	}
	goto w
bP:
	*(*uint16)(unsafe.Add(a, uint32(bD+R<<1))) = uint16(ao)
	bE = R
	goto R
cr:
	aM = b + 28
	E = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if E != 0 {
		goto cs
	}
	bG = 0
af:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < bG {
		goto ct
	}
	if 1073741823 < aN {
		e = c
		f = i
		goto a
	}
	eO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eO
	if eO == 0 {
		goto w
	}
	e = c
	f = i
	goto a
cs:
	eo = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if eo&64 != 0 {
		bF = 127
		goto cu
	}
	ep = 2
	eq = int32(uint32(eo)>>(uint(ep)%32)) & 7
	if eq == ep {
		goto cv
	}
	er = 1114111
cw:
	if eq == 1 {
		goto cx
	}
	es = er
cy:
	bF = es
cu:
	hm = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(hm) < uint32(bF) {
		goto cz
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b+44)))
	et = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if E <= hn-et {
		eK = et
		goto ag
	}
cz:
	ho = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ho != 0 {
		goto ah
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(b+60))))
	if hp != 0 {
		goto ah
	}
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(hq)
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	ev = d + 16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew&64 != 0 {
		eB = 127
		goto cB
	}
	ex = 2
	ey = int32(uint32(ew)>>(uint(ex)%32)) & 7
	if ey == ex {
		goto cC
	}
	ez = 1114111
cD:
	if ey == 1 {
		goto cE
	}
	eA = ez
cF:
	eB = eA
cB:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ev)))
	if eC&32 == 0 {
		goto cG
	}
	if eC&64 != 0 {
		goto cH
	}
	eD = 28
cI:
	eE = d + eD
cJ:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = eE
	eF = 0
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b+61))))
	if hs != 0 {
		eG = eF
		eH = eF
		goto cK
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d+16)))
	eG = int32(uint32(ht)>>2) & 7
	eH = E
cK:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = eH
	*(*int32)(unsafe.Add(a, uint32(b+36))) = eG
	eI = b + 48
	hu = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = hu + E
	bG = 0
	goto af
cv:
	er = 65535
	goto cw
cx:
	es = 255
	goto cy
ai:
	bG = eN
	goto af
ag:
	eL = 0
	hx = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn3299(m, hx, eK, d, eL, E)
	a = m.M
	eM = b + 48
	hy = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = hy + E
	eN = eL
	goto ai
ah:
	eJ = -1
	hv = Fn3247(m, aM, E, bF)
	a = m.M
	if hv == eJ {
		eN = eJ
		goto ai
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b+48)))
	eK = hw
	goto ag
cC:
	ez = 65535
	goto cD
cE:
	eA = 255
	goto cF
cG:
	hr = *(*int32)(unsafe.Add(a, uint32(d+28)))
	eE = hr
	goto cJ
cH:
	eD = 20
	goto cI
ct:
	if 1073741823 < aN {
		goto m
	}
	eP = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eP
	if eP != 0 {
		goto m
	}
	goto S
bf:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = eW
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b+61))))
	if hA != eW {
		aO = r
		goto u
	}
	hB = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if hB != bI {
		goto cL
	}
	e0 = r
cM:
	hC = Fn3295(m, e0)
	a = m.M
	aO = hC
	goto u
cL:
	eX = Fn3296(m, r, bI)
	a = m.M
	if eX != 0 {
		e0 = eX
		goto cM
	}
	eY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eZ
	if eZ != 0 {
		goto aj
	}
	Fn2323(m, r)
	a = m.M
aj:
	aO = 0
	goto u
bg:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e3
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b+61))))
	if hE != e3 {
		aP = s
		goto y
	}
	hF = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if hF != bK {
		goto cN
	}
	e7 = s
cO:
	hG = Fn3295(m, e7)
	a = m.M
	aP = hG
	goto y
cN:
	e4 = Fn3296(m, s, bK)
	a = m.M
	if e4 != 0 {
		e7 = e4
		goto cO
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e5 {
		goto ak
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e6
	if e6 != 0 {
		goto ak
	}
	Fn2323(m, s)
	a = m.M
ak:
	aP = 0
	goto y
}
func Fn3466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c2, q, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aM, ao, aN, aO int32
	var A, ap, J, aP, r, d, aQ, aR, dd, K, de, U, V, df, dg, aS int32
	var x, aT, aq, aU, aV, aW, W, dh, di, ar, aX, aY, aZ, a0, a1, a2 int32
	var as, a3, dj, a4, dk, at, a5, dl, b, a6, dm, au, dn, a7, B, do int32
	var dp, dq, dr, ds, X, Y, dt, du, a8, C, a9, ba, bb, bc, av, bd int32
	var dv, be, dw, j, p, bf, bg, bh, bi, bj, bk, bl, dx, dy, dz, v int32
	var dA, bm, bn, dB, dC, s, bo, bp, dD, bq, Z, br, bs, bt, u, bu int32
	var bv, bw, bx, dE, dF, dG, w, dH, by, bz, dI, dJ, t, bA, bB, dK int32
	var bC, aa, bD, dL, bE, dM, bF, bG, bH, dN, dO, dP, ab, ac, dQ, dR int32
	var bI, D, bJ, bK, bL, bM, aw, bN, dS, bO, dT, k, bP, c, bQ, bR int32
	var bS, bT, bU, bV, ax, L, bW, N, bX, dU, ay, dV, y, bY, az, bZ int32
	var b0, b1, aA, O, ad, ae, af, E, dW, dX, dY, e, dZ, b2, b3, d0 int32
	var d1, aB, d2, d3, d4, d5, f, b4, b5, d6, b6, P, b7, b8, aC, o int32
	var b9, ca, cb, aD, Q, cc, R, cd, d7, aE, d8, z, ce, aF, cf, cg int32
	var ch, aG, S, ag, ah, ai, F, d9, ea, eb, g, ec, ci, cj, ed, ee int32
	var aH, ef, eg, eh, ei, h, ck, cl, ej, cm, T, cn, ek, co, el, cp int32
	var cq, cr, em, en, eo, aj, ak, ep, eq, cs, G, ct, cu, cv, cw, aI int32
	var cx, er, cy, es, l, cz, aJ, cA, cB, cC, et, cD, cE, eu, cF, ev int32
	var cG, ew, cH, cI, cJ, ex, ey, ez, al, am, eA, eB, cK, H, cL, cM int32
	var cN, cO, aK, cP, eC, cQ, eD, n, cR, aL, cS, cT, cU, eE, cV, cW int32
	var eF, cX, eG, cY, eH, cZ, c0, c1, an, i, I int32
	_, _, _ = c7, dc, dn
	c2 = m.G0
	q = c2 - 48
	m.G0 = q
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&16 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = l0
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[10]))
	c7 = Fn4454(m, c6, 16951421, q)
	a = m.M
	I = c5
e:
	m.G0 = q + 48
	return I
u:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+87))))
	if c9&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
		da = 0
		db = *(*int32)(unsafe.Add(a, _consts[10]))
		dc = Fn4454(m, db, 16951421, q+16)
		a = m.M
		I = da
		goto e
	}
	aM = 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	aN = 2
	aO = 7
	A = int32(uint32(ao)>>(uint(aN)%32)) & aO
	ap = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	J = int32(uint32(ap)>>(uint(aN)%32)) & aO
	if uint32(A) < uint32(J) {
		goto v
	}
	aP = 8
	r = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	if d <= r {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = l0
	aQ = 19697544
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = aQ
	aR = 3
	dd = m.G0
	K = dd - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = q + 32
	de = 0
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[113])))
	if V == de {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[113]))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[114]))) = dg + -1
	Fn2386(m, V)
	a = m.M
	x = V
y:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	aT = aR
	aq = x + 16
	aU = 0
z:
	aV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aV + 4
	aW = 1
	W = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aU&aW != 0 {
		ar = aW
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(W+4)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+85))))
	ar = int32(uint32(di&64) >> 6)
A:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
B:
	*(*int32)(unsafe.Add(a, uint32(aq))) = W
	aY = aT + -1
	if aY != 0 {
		aT = aY
		aq = aq + 4
		aU = ar
		goto z
	}
	if ar == 0 {
		at = x
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	as = x + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = as
	a3 = x + -4
	dj = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | dj&3
	a4 = aZ + 3824
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = dk + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = as
	at = x
o:
	m.G0 = K + 16
	I = at
	goto e
w:
	if ao&32 == 0 {
		goto C
	}
	if ao&64 != 0 {
		goto D
	}
	a5 = 28
E:
	b = l0 + a5
F:
	if ap&32 == 0 {
		goto G
	}
	if ap&64 != 0 {
		goto H
	}
	a6 = 28
I:
	au = l1 + a6
J:
	dn = base.B2i32(J == A)
	if J == A {
		B = au
		goto p
	}
	a7 = Fn3426(m, J, au, d, A)
	a = m.M
	if a7 != 0 {
		B = a7
		goto p
	}
	I = 0
	goto e
K:
	at = 0
	goto o
x:
	aS = Fn4590(m, 19637168, aR)
	a = m.M
	if aS != 0 {
		x = aS
		goto y
	}
	goto K
C:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = dl
	goto F
D:
	a5 = 20
	goto E
G:
	dm = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	au = dm
	goto J
H:
	a6 = 20
	goto I
p:
	switch A + -1 {
	default:
	case 1:
		goto L
	case 2:
		goto u
	case 3:
		goto M
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if do&64 == 0 {
		goto q
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if dp&64 == 0 {
		goto q
	}
	if d != 0 {
		goto N
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, dr, 16837753)
	a = m.M
	i = dq
b:
	if J == A {
		I = i
		goto e
	}
	Fn2582(m, B)
	a = m.M
	I = i
	goto e
a:
	i = 0
	goto b
f:
	Fn2323(m, an)
	a = m.M
	goto a
M:
	if d != 0 {
		goto O
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ey, 16837753)
	a = m.M
	i = ex
	goto b
L:
	if d != 0 {
		goto P
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, en, 16837753)
	a = m.M
	i = em
	goto b
q:
	if d != 0 {
		goto Q
	}
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, dO, 16837753)
	a = m.M
	i = dN
	goto b
N:
	ds = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[113])))
	if Y == ds {
		goto R
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[113]))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114]))) = du + -1
	Fn2386(m, Y)
	a = m.M
	C = Y
S:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = -1
	base.MemoryFill(m, C+16, int32(0), int32(12))
	a9 = *(*int32)(unsafe.Add(a, _consts[11]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+3836)))
	bb = ba + 4
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	av = C + -8
	*(*int32)(unsafe.Add(a, uint32(bc))) = av
	bd = C + -4
	dv = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc | dv&3
	be = a9 + 3824
	dw = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = dw + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb))) = av
	j = C
T:
	if j == 0 {
		goto a
	}
	p = Fn3432(m, b, r, B, d, 1)
	a = m.M
	if -1 < p {
		goto U
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bf {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bf + 1
V:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = l0
	bg = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < bg {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = bg + 1
W:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = 19697544
	bh = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < bh {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = bh + 1
X:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 19697544
	i = j
	goto b
Y:
	j = 0
	goto T
R:
	a8 = Fn4590(m, 19637168, 3)
	a = m.M
	if a8 != 0 {
		C = a8
		goto S
	}
	goto Y
U:
	if p != 1 {
		goto Z
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bj = bi & 255
	if bi < 0 {
		goto aa
	}
	bk = bj*24 + 19724404
ab:
	Z = bk
k:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Z
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < br {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = br + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = l1
	bs = p + d
	bt = b + bs
	u = r - bs
	if u != 1 {
		goto ad
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	bv = bu & 255
	if bu < 0 {
		goto ae
	}
	bw = bv*24 + 19724404
af:
	aa = bw
l:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = aa
	bD = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, uint32(dL+88)))
	if bE == bD {
		bF = bD
		goto ag
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = dM
ag:
	if bF == 0 {
		i = j
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH == 0 {
		an = j
		goto f
	}
	goto a
Z:
	if p != 0 {
		goto ah
	}
	s = 19697544
g:
	if s != 0 {
		goto ai
	}
	Z = 0
	goto k
aa:
	bk = bj<<5 + 19723380
	goto ab
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if bo&32 == 0 {
		goto aj
	}
	if bo&64 != 0 {
		goto ak
	}
	bp = 28
al:
	bq = s + bp
am:
	if p == 0 {
		Z = s
		goto k
	}
	base.MemoryCopy(m, bq, b, p)
	Z = s
	goto k
ah:
	bl = 1
	if !(-1 < p) {
		dx = 0
		dy = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, dy, 16782917)
		a = m.M
		s = dx
		goto g
	}
	if !(uint32(p) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bl))%32)))) {
		dz = Fn4493(m)
		a = m.M
		s = dz
		goto g
	}
	v = Fn2589(m, 20+bl*(p+1))
	a = m.M
	if v == 0 {
		dA = Fn4493(m)
		a = m.M
		s = dA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 19646544
	bm = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < bm {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = bm + 1
an:
	Fn2386(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(v+8))) = p
	bn = v + 16
	dB = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dB&-256 | 4 | 64 | 32
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(v+20+p))) = uint8(dC)
	s = v
	goto g
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bq = dD
	goto am
ak:
	bp = 20
	goto al
ad:
	if u != 0 {
		goto ao
	}
	t = 19697544
h:
	if t != 0 {
		goto ap
	}
	aa = 0
	goto l
ae:
	bw = bv<<5 + 19723380
	goto af
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bA&32 == 0 {
		goto aq
	}
	if bA&64 != 0 {
		goto ar
	}
	bB = 28
as:
	bC = t + bB
at:
	if u == 0 {
		aa = t
		goto l
	}
	base.MemoryCopy(m, bC, bt, u)
	aa = t
	goto l
ao:
	bx = 1
	if !(-1 < u) {
		dE = 0
		dF = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, dF, 16782917)
		a = m.M
		t = dE
		goto h
	}
	if !(uint32(u) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bx))%32)))) {
		dG = Fn4493(m)
		a = m.M
		t = dG
		goto h
	}
	w = Fn2589(m, 20+bx*(u+1))
	a = m.M
	if w == 0 {
		dH = Fn4493(m)
		a = m.M
		t = dH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19646544
	by = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = by + 1
au:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = u
	bz = w + 16
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dI&-256 | 4 | 64 | 32
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(w+20+u))) = uint8(dJ)
	t = w
	goto h
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(t+28)))
	bC = dK
	goto at
ar:
	bB = 20
	goto as
Q:
	dP = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113])))
	if ac == dP {
		goto av
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113]))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114]))) = dR + -1
	Fn2386(m, ac)
	a = m.M
	D = ac
aw:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	base.MemoryFill(m, D+16, int32(0), int32(12))
	bJ = *(*int32)(unsafe.Add(a, _consts[11]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+3836)))
	bL = bK + 4
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aw = D + -8
	*(*int32)(unsafe.Add(a, uint32(bM))) = aw
	bN = D + -4
	dS = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM | dS&3
	bO = bJ + 3824
	dT = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dT + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
	k = D
ax:
	if k == 0 {
		goto a
	}
	bP = -1
	c = Fn3429(m, b, r, B, d, bP, 1)
	a = m.M
	if bP < c {
		goto ay
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = l0
	bR = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < bR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = bR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 19697544
	bS = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < bS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = bS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 19697544
	i = k
	goto b
aC:
	k = 0
	goto ax
av:
	bI = Fn4590(m, 19637168, 3)
	a = m.M
	if bI != 0 {
		D = bI
		goto aw
	}
	goto aC
ay:
	switch c {
	case 0:
		P = 19697544
		goto i
	case 1:
		goto aD
	default:
	}
	ax = b + c
	L = b
aE:
	bW = 127
	if uint32(ax) <= uint32(L) {
		y = bW
		goto r
	}
	if L&3 == 0 {
		goto aF
	}
	ay = L
aG:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if -1 < dV {
		L = ay + 1
		goto aE
	}
aH:
	y = 255
r:
	if c != 0 {
		goto aI
	}
	f = 19697544
c:
	if f != 0 {
		goto aJ
	}
	P = 0
i:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = P
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = l1
	b8 = c + d
	aC = b + b8
	o = r - b8
	switch o {
	case 0:
		T = 19697544
		goto j
	case 1:
		goto aL
	default:
	}
	aD = b + r
	Q = aC
aM:
	cc = 127
	if uint32(aD) <= uint32(Q) {
		z = cc
		goto s
	}
	if Q&3 == 0 {
		goto aN
	}
	aE = Q
aO:
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if -1 < d8 {
		Q = aE + 1
		goto aM
	}
aP:
	z = 255
s:
	if o != 0 {
		goto aQ
	}
	h = 19697544
d:
	if h != 0 {
		goto aR
	}
	T = 0
j:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = T
	cn = 0
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if co == cn {
		cp = cn
		goto aS
	}
	el = *(*int32)(unsafe.Add(a, uint32(co+4)))
	cp = el
aS:
	if cp == 0 {
		i = k
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr == 0 {
		an = k
		goto f
	}
	goto a
aD:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bU = bT & 255
	if bT < 0 {
		goto aT
	}
	bV = bU*24 + 19724404
aU:
	P = bV
	goto i
aT:
	bV = bU<<5 + 19723380
	goto aU
aF:
	N = L
aV:
	bX = N + 4
	if uint32(ax) < uint32(bX) {
		goto aW
	}
	dU = *(*int32)(unsafe.Add(a, uint32(N)))
	if dU&-2139062144 == 0 {
		N = bX
		goto aV
	}
	goto aH
aW:
	if N == ax {
		y = bW
		goto r
	}
	ay = N
	goto aG
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if b4&32 == 0 {
		goto aX
	}
	if b4&64 != 0 {
		goto aY
	}
	b5 = 28
aZ:
	b6 = f + b5
a0:
	if c == 0 {
		P = f
		goto i
	}
	base.MemoryCopy(m, b6, b, c)
	P = f
	goto i
aI:
	if 128 <= uint32(y) {
		goto a1
	}
	bY = 1
	O = 20
	ad = bY
	ae = 0
	af = 64
	E = bY
m:
	if -1 < c {
		goto a2
	}
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dX, 16782917)
	a = m.M
	f = dW
	goto c
a3:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d5, 16782867)
	a = m.M
	f = d4
	goto c
a1:
	az = 28
	if !(256 <= uint32(y)) {
		bZ = 1
		b0 = 0
		O = az
		ad = bZ
		ae = b0
		af = b0
		E = bZ
		goto m
	}
	if !(65536 <= uint32(y)) {
		b1 = 0
		O = az
		ad = b1
		ae = 1
		af = b1
		E = 2
		goto m
	}
	if 1114112 <= uint32(y) {
		goto a3
	}
	aA = 0
	O = az
	ad = aA
	ae = aA
	af = aA
	E = 4
	goto m
a2:
	if !(uint32(c) < uint32(int32(uint32(O^2147483647)>>(uint(base.I32_ctz(E))%32)))) {
		dY = Fn4493(m)
		a = m.M
		f = dY
		goto c
	}
	e = Fn2589(m, O+E*(c+1))
	a = m.M
	if e == 0 {
		dZ = Fn4493(m)
		a = m.M
		f = dZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19646544
	b2 = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = b2 + 1
a4:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	b3 = e + 16
	d0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = d0&-256 | E<<2 | af | 32
	if !(127 < uint32(y)) {
		d1 = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+c))) = uint8(d1)
		f = e
		goto c
	}
	aB = e + 28
	if ad != 0 {
		d2 = 0
		*(*uint8)(unsafe.Add(a, uint32(aB+c))) = uint8(d2)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		f = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if ae != 0 {
		d3 = 0
		*(*uint16)(unsafe.Add(a, uint32(aB+c<<1))) = uint16(d3)
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aB+c<<2))) = 0
	f = e
	goto c
aX:
	d6 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b6 = d6
	goto a0
aY:
	b5 = 20
	goto aZ
aL:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	ca = b9 & 255
	if b9 < 0 {
		goto a5
	}
	cb = ca*24 + 19724404
a6:
	T = cb
	goto j
a5:
	cb = ca<<5 + 19723380
	goto a6
aN:
	R = Q
a7:
	cd = R + 4
	if uint32(aD) < uint32(cd) {
		goto a8
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if d7&-2139062144 == 0 {
		R = cd
		goto a7
	}
	goto aP
a8:
	if R == aD {
		z = cc
		goto s
	}
	aE = R
	goto aO
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if ck&32 == 0 {
		goto a9
	}
	if ck&64 != 0 {
		goto ba
	}
	cl = 28
bb:
	cm = h + cl
bc:
	if o == 0 {
		T = h
		goto j
	}
	base.MemoryCopy(m, cm, aC, o)
	T = h
	goto j
aQ:
	if 128 <= uint32(z) {
		goto bd
	}
	ce = 1
	S = 20
	ag = ce
	ah = 0
	ai = 64
	F = ce
n:
	if -1 < o {
		goto be
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ea, 16782917)
	a = m.M
	h = d9
	goto d
bf:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ei, 16782867)
	a = m.M
	h = eh
	goto d
bd:
	aF = 28
	if !(256 <= uint32(z)) {
		cf = 1
		cg = 0
		S = aF
		ag = cf
		ah = cg
		ai = cg
		F = cf
		goto n
	}
	if !(65536 <= uint32(z)) {
		ch = 0
		S = aF
		ag = ch
		ah = 1
		ai = ch
		F = 2
		goto n
	}
	if 1114112 <= uint32(z) {
		goto bf
	}
	aG = 0
	S = aF
	ag = aG
	ah = aG
	ai = aG
	F = 4
	goto n
be:
	if !(uint32(o) < uint32(int32(uint32(S^2147483647)>>(uint(base.I32_ctz(F))%32)))) {
		eb = Fn4493(m)
		a = m.M
		h = eb
		goto d
	}
	g = Fn2589(m, S+F*(o+1))
	a = m.M
	if g == 0 {
		ec = Fn4493(m)
		a = m.M
		h = ec
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19646544
	ci = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < ci {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = ci + 1
bg:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = o
	cj = g + 16
	ed = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ed&-256 | F<<2 | ai | 32
	if !(127 < uint32(z)) {
		ee = 0
		*(*uint8)(unsafe.Add(a, uint32(g+20+o))) = uint8(ee)
		h = g
		goto d
	}
	aH = g + 28
	if ag != 0 {
		ef = 0
		*(*uint8)(unsafe.Add(a, uint32(aH+o))) = uint8(ef)
		*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
		h = g
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
	if ah != 0 {
		eg = 0
		*(*uint16)(unsafe.Add(a, uint32(aH+o<<1))) = uint16(eg)
		h = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aH+o<<2))) = 0
	h = g
	goto d
a9:
	ej = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cm = ej
	goto bc
ba:
	cl = 20
	goto bb
P:
	eo = 0
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[113])))
	if ak == eo {
		goto bh
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[113]))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114]))) = eq + -1
	Fn2386(m, ak)
	a = m.M
	G = ak
bi:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	base.MemoryFill(m, G+16, int32(0), int32(12))
	ct = *(*int32)(unsafe.Add(a, _consts[11]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+3836)))
	cv = cu + 4
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aI = G + -8
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI
	cx = G + -4
	er = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw | er&3
	cy = ct + 3824
	es = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = es + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI
	l = G
bj:
	if l == 0 {
		goto a
	}
	cz = -1
	aJ = Fn3427(m, b, r, B, d, cz, 1)
	a = m.M
	if cz < aJ {
		goto bk
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = l0
	cB = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = 19697544
	cC = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < cC {
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = cC + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(l+24))) = 19697544
	i = l
	goto b
bo:
	l = 0
	goto bj
bh:
	cs = Fn4590(m, 19637168, 3)
	a = m.M
	if cs != 0 {
		G = cs
		goto bi
	}
	goto bo
bk:
	et = Fn3317(m, b, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+16))) = et
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cD + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = l1
	cE = aJ + d
	eu = Fn3317(m, b+cE<<1, r-cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+24))) = eu
	cF = 0
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = *(*int32)(unsafe.Add(a, uint32(ev+88)))
	if cG == cF {
		cH = cF
		goto bq
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = ew
bq:
	if cH == 0 {
		i = l
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ == 0 {
		an = l
		goto f
	}
	goto a
O:
	ez = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[113])))
	if am == ez {
		goto br
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[113]))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114]))) = eB + -1
	Fn2386(m, am)
	a = m.M
	H = am
bs:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	base.MemoryFill(m, H+16, int32(0), int32(12))
	cL = *(*int32)(unsafe.Add(a, _consts[11]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+3836)))
	cN = cM + 4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aK = H + -8
	*(*int32)(unsafe.Add(a, uint32(cO))) = aK
	cP = H + -4
	eC = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO | eC&3
	cQ = cL + 3824
	eD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eD + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cM
	*(*int32)(unsafe.Add(a, uint32(cN))) = aK
	n = H
bt:
	if n == 0 {
		goto a
	}
	cR = -1
	aL = Fn3428(m, b, r, B, d, cR, 1)
	a = m.M
	if cR < aL {
		goto bu
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l0
	cT = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < cT {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = cT + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = 19697544
	cU = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = cU + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(n+24))) = 19697544
	i = n
	goto b
by:
	n = 0
	goto bt
br:
	cK = Fn4590(m, 19637168, 3)
	a = m.M
	if cK != 0 {
		H = cK
		goto bs
	}
	goto by
bu:
	eE = Fn3318(m, b, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+16))) = eE
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cV {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cV + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l1
	cW = aL + d
	eF = Fn3318(m, b+cW<<2, r-cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+24))) = eF
	cX = 0
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*int32)(unsafe.Add(a, uint32(eG+88)))
	if cY == cX {
		cZ = cX
		goto bA
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	cZ = eH
bA:
	if cZ == 0 {
		i = n
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto a
	}
	an = n
	goto f
}
func Fn3467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c2, q, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aM, ao, aN, aO int32
	var A, ap, J, aP, r, d, aQ, aR, dd, K, de, U, V, df, dg, aS int32
	var x, aT, aq, aU, aV, aW, W, dh, di, ar, aX, aY, aZ, a0, a1, a2 int32
	var as, a3, dj, a4, dk, at, a5, dl, b, a6, dm, au, dn, a7, B, do int32
	var dp, dq, dr, ds, X, Y, dt, du, a8, C, a9, ba, bb, bc, av, bd int32
	var dv, be, dw, j, p, bf, bg, bh, bi, bj, bk, bl, dx, dy, dz, v int32
	var dA, bm, bn, dB, dC, s, bo, bp, dD, bq, Z, br, bs, bt, u, bu int32
	var bv, bw, bx, dE, dF, dG, w, dH, by, bz, dI, dJ, t, bA, bB, dK int32
	var bC, aa, bD, dL, bE, dM, bF, bG, bH, dN, dO, dP, ab, ac, dQ, dR int32
	var bI, D, bJ, bK, bL, bM, aw, bN, dS, bO, dT, k, bP, c, bQ, bR int32
	var bS, bT, bU, bV, ax, L, bW, N, bX, dU, ay, dV, y, bY, az, bZ int32
	var b0, b1, aA, O, ad, ae, af, E, dW, dX, dY, e, dZ, b2, b3, d0 int32
	var d1, aB, d2, d3, d4, d5, f, b4, b5, d6, b6, P, b7, b8, aC, o int32
	var b9, ca, cb, aD, Q, cc, R, cd, d7, aE, d8, z, ce, aF, cf, cg int32
	var ch, aG, S, ag, ah, ai, F, d9, ea, eb, g, ec, ci, cj, ed, ee int32
	var aH, ef, eg, eh, ei, h, ck, cl, ej, cm, T, cn, ek, co, el, cp int32
	var cq, cr, em, en, eo, aj, ak, ep, eq, cs, G, ct, cu, cv, cw, aI int32
	var cx, er, cy, es, l, cz, aJ, cA, cB, cC, et, cD, cE, eu, cF, ev int32
	var cG, ew, cH, cI, cJ, ex, ey, ez, al, am, eA, eB, cK, H, cL, cM int32
	var cN, cO, aK, cP, eC, cQ, eD, n, cR, aL, cS, cT, cU, eE, cV, cW int32
	var eF, cX, eG, cY, eH, cZ, c0, c1, an, i, I int32
	_, _, _ = c7, dc, dn
	c2 = m.G0
	q = c2 - 48
	m.G0 = q
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&16 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = l0
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[10]))
	c7 = Fn4454(m, c6, 16951421, q)
	a = m.M
	I = c5
e:
	m.G0 = q + 48
	return I
u:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+87))))
	if c9&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
		da = 0
		db = *(*int32)(unsafe.Add(a, _consts[10]))
		dc = Fn4454(m, db, 16951421, q+16)
		a = m.M
		I = da
		goto e
	}
	aM = 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	aN = 2
	aO = 7
	A = int32(uint32(ao)>>(uint(aN)%32)) & aO
	ap = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	J = int32(uint32(ap)>>(uint(aN)%32)) & aO
	if uint32(A) < uint32(J) {
		goto v
	}
	aP = 8
	r = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	if d <= r {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = l0
	aQ = 19697544
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aQ
	aR = 3
	dd = m.G0
	K = dd - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = q + 32
	de = 0
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[113])))
	if V == de {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[113]))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[114]))) = dg + -1
	Fn2386(m, V)
	a = m.M
	x = V
y:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	aT = aR
	aq = x + 16
	aU = 0
z:
	aV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aV + 4
	aW = 1
	W = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aU&aW != 0 {
		ar = aW
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(W+4)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+85))))
	ar = int32(uint32(di&64) >> 6)
A:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
B:
	*(*int32)(unsafe.Add(a, uint32(aq))) = W
	aY = aT + -1
	if aY != 0 {
		aT = aY
		aq = aq + 4
		aU = ar
		goto z
	}
	if ar == 0 {
		at = x
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	as = x + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = as
	a3 = x + -4
	dj = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | dj&3
	a4 = aZ + 3824
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = dk + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = as
	at = x
o:
	m.G0 = K + 16
	I = at
	goto e
w:
	if ao&32 == 0 {
		goto C
	}
	if ao&64 != 0 {
		goto D
	}
	a5 = 28
E:
	b = l0 + a5
F:
	if ap&32 == 0 {
		goto G
	}
	if ap&64 != 0 {
		goto H
	}
	a6 = 28
I:
	au = l1 + a6
J:
	dn = base.B2i32(J == A)
	if J == A {
		B = au
		goto p
	}
	a7 = Fn3426(m, J, au, d, A)
	a = m.M
	if a7 != 0 {
		B = a7
		goto p
	}
	I = 0
	goto e
K:
	at = 0
	goto o
x:
	aS = Fn4590(m, 19637168, aR)
	a = m.M
	if aS != 0 {
		x = aS
		goto y
	}
	goto K
C:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = dl
	goto F
D:
	a5 = 20
	goto E
G:
	dm = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	au = dm
	goto J
H:
	a6 = 20
	goto I
p:
	switch A + -1 {
	default:
	case 1:
		goto L
	case 2:
		goto u
	case 3:
		goto M
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if do&64 == 0 {
		goto q
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if dp&64 == 0 {
		goto q
	}
	if d != 0 {
		goto N
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, dr, 16837753)
	a = m.M
	i = dq
b:
	if J == A {
		I = i
		goto e
	}
	Fn2582(m, B)
	a = m.M
	I = i
	goto e
a:
	i = 0
	goto b
f:
	Fn2323(m, an)
	a = m.M
	goto a
M:
	if d != 0 {
		goto O
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ey, 16837753)
	a = m.M
	i = ex
	goto b
L:
	if d != 0 {
		goto P
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, en, 16837753)
	a = m.M
	i = em
	goto b
q:
	if d != 0 {
		goto Q
	}
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, dO, 16837753)
	a = m.M
	i = dN
	goto b
N:
	ds = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[113])))
	if Y == ds {
		goto R
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[113]))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114]))) = du + -1
	Fn2386(m, Y)
	a = m.M
	C = Y
S:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = -1
	base.MemoryFill(m, C+16, int32(0), int32(12))
	a9 = *(*int32)(unsafe.Add(a, _consts[11]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+3836)))
	bb = ba + 4
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	av = C + -8
	*(*int32)(unsafe.Add(a, uint32(bc))) = av
	bd = C + -4
	dv = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc | dv&3
	be = a9 + 3824
	dw = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = dw + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb))) = av
	j = C
T:
	if j == 0 {
		goto a
	}
	p = Fn3432(m, b, r, B, d, 2)
	a = m.M
	if -1 < p {
		goto U
	}
	bf = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < bf {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = bf + 1
V:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = 19697544
	bg = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < bg {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = bg + 1
W:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = 19697544
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bh {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh + 1
X:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = l0
	i = j
	goto b
Y:
	j = 0
	goto T
R:
	a8 = Fn4590(m, 19637168, 3)
	a = m.M
	if a8 != 0 {
		C = a8
		goto S
	}
	goto Y
U:
	if p != 1 {
		goto Z
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bj = bi & 255
	if bi < 0 {
		goto aa
	}
	bk = bj*24 + 19724404
ab:
	Z = bk
k:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Z
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < br {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = br + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = l1
	bs = p + d
	bt = b + bs
	u = r - bs
	if u != 1 {
		goto ad
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	bv = bu & 255
	if bu < 0 {
		goto ae
	}
	bw = bv*24 + 19724404
af:
	aa = bw
l:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = aa
	bD = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, uint32(dL+88)))
	if bE == bD {
		bF = bD
		goto ag
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = dM
ag:
	if bF == 0 {
		i = j
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH == 0 {
		an = j
		goto f
	}
	goto a
Z:
	if p != 0 {
		goto ah
	}
	s = 19697544
g:
	if s != 0 {
		goto ai
	}
	Z = 0
	goto k
aa:
	bk = bj<<5 + 19723380
	goto ab
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if bo&32 == 0 {
		goto aj
	}
	if bo&64 != 0 {
		goto ak
	}
	bp = 28
al:
	bq = s + bp
am:
	if p == 0 {
		Z = s
		goto k
	}
	base.MemoryCopy(m, bq, b, p)
	Z = s
	goto k
ah:
	bl = 1
	if !(-1 < p) {
		dx = 0
		dy = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, dy, 16782917)
		a = m.M
		s = dx
		goto g
	}
	if !(uint32(p) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bl))%32)))) {
		dz = Fn4493(m)
		a = m.M
		s = dz
		goto g
	}
	v = Fn2589(m, 20+bl*(p+1))
	a = m.M
	if v == 0 {
		dA = Fn4493(m)
		a = m.M
		s = dA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 19646544
	bm = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < bm {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = bm + 1
an:
	Fn2386(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(v+8))) = p
	bn = v + 16
	dB = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dB&-256 | 4 | 64 | 32
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(v+20+p))) = uint8(dC)
	s = v
	goto g
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bq = dD
	goto am
ak:
	bp = 20
	goto al
ad:
	if u != 0 {
		goto ao
	}
	t = 19697544
h:
	if t != 0 {
		goto ap
	}
	aa = 0
	goto l
ae:
	bw = bv<<5 + 19723380
	goto af
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bA&32 == 0 {
		goto aq
	}
	if bA&64 != 0 {
		goto ar
	}
	bB = 28
as:
	bC = t + bB
at:
	if u == 0 {
		aa = t
		goto l
	}
	base.MemoryCopy(m, bC, bt, u)
	aa = t
	goto l
ao:
	bx = 1
	if !(-1 < u) {
		dE = 0
		dF = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, dF, 16782917)
		a = m.M
		t = dE
		goto h
	}
	if !(uint32(u) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bx))%32)))) {
		dG = Fn4493(m)
		a = m.M
		t = dG
		goto h
	}
	w = Fn2589(m, 20+bx*(u+1))
	a = m.M
	if w == 0 {
		dH = Fn4493(m)
		a = m.M
		t = dH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19646544
	by = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = by + 1
au:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = u
	bz = w + 16
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dI&-256 | 4 | 64 | 32
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(w+20+u))) = uint8(dJ)
	t = w
	goto h
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(t+28)))
	bC = dK
	goto at
ar:
	bB = 20
	goto as
Q:
	dP = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113])))
	if ac == dP {
		goto av
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113]))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114]))) = dR + -1
	Fn2386(m, ac)
	a = m.M
	D = ac
aw:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	base.MemoryFill(m, D+16, int32(0), int32(12))
	bJ = *(*int32)(unsafe.Add(a, _consts[11]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+3836)))
	bL = bK + 4
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aw = D + -8
	*(*int32)(unsafe.Add(a, uint32(bM))) = aw
	bN = D + -4
	dS = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM | dS&3
	bO = bJ + 3824
	dT = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dT + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
	k = D
ax:
	if k == 0 {
		goto a
	}
	bP = -1
	c = Fn3429(m, b, r, B, d, bP, 2)
	a = m.M
	if bP < c {
		goto ay
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = bQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 19697544
	bR = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < bR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = bR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 19697544
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = l0
	i = k
	goto b
aC:
	k = 0
	goto ax
av:
	bI = Fn4590(m, 19637168, 3)
	a = m.M
	if bI != 0 {
		D = bI
		goto aw
	}
	goto aC
ay:
	switch c {
	case 0:
		P = 19697544
		goto i
	case 1:
		goto aD
	default:
	}
	ax = b + c
	L = b
aE:
	bW = 127
	if uint32(ax) <= uint32(L) {
		y = bW
		goto r
	}
	if L&3 == 0 {
		goto aF
	}
	ay = L
aG:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if -1 < dV {
		L = ay + 1
		goto aE
	}
aH:
	y = 255
r:
	if c != 0 {
		goto aI
	}
	f = 19697544
c:
	if f != 0 {
		goto aJ
	}
	P = 0
i:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = P
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = l1
	b8 = c + d
	aC = b + b8
	o = r - b8
	switch o {
	case 0:
		T = 19697544
		goto j
	case 1:
		goto aL
	default:
	}
	aD = b + r
	Q = aC
aM:
	cc = 127
	if uint32(aD) <= uint32(Q) {
		z = cc
		goto s
	}
	if Q&3 == 0 {
		goto aN
	}
	aE = Q
aO:
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if -1 < d8 {
		Q = aE + 1
		goto aM
	}
aP:
	z = 255
s:
	if o != 0 {
		goto aQ
	}
	h = 19697544
d:
	if h != 0 {
		goto aR
	}
	T = 0
j:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = T
	cn = 0
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if co == cn {
		cp = cn
		goto aS
	}
	el = *(*int32)(unsafe.Add(a, uint32(co+4)))
	cp = el
aS:
	if cp == 0 {
		i = k
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr == 0 {
		an = k
		goto f
	}
	goto a
aD:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bU = bT & 255
	if bT < 0 {
		goto aT
	}
	bV = bU*24 + 19724404
aU:
	P = bV
	goto i
aT:
	bV = bU<<5 + 19723380
	goto aU
aF:
	N = L
aV:
	bX = N + 4
	if uint32(ax) < uint32(bX) {
		goto aW
	}
	dU = *(*int32)(unsafe.Add(a, uint32(N)))
	if dU&-2139062144 == 0 {
		N = bX
		goto aV
	}
	goto aH
aW:
	if N == ax {
		y = bW
		goto r
	}
	ay = N
	goto aG
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if b4&32 == 0 {
		goto aX
	}
	if b4&64 != 0 {
		goto aY
	}
	b5 = 28
aZ:
	b6 = f + b5
a0:
	if c == 0 {
		P = f
		goto i
	}
	base.MemoryCopy(m, b6, b, c)
	P = f
	goto i
aI:
	if 128 <= uint32(y) {
		goto a1
	}
	bY = 1
	O = 20
	ad = bY
	ae = 0
	af = 64
	E = bY
m:
	if -1 < c {
		goto a2
	}
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dX, 16782917)
	a = m.M
	f = dW
	goto c
a3:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d5, 16782867)
	a = m.M
	f = d4
	goto c
a1:
	az = 28
	if !(256 <= uint32(y)) {
		bZ = 1
		b0 = 0
		O = az
		ad = bZ
		ae = b0
		af = b0
		E = bZ
		goto m
	}
	if !(65536 <= uint32(y)) {
		b1 = 0
		O = az
		ad = b1
		ae = 1
		af = b1
		E = 2
		goto m
	}
	if 1114112 <= uint32(y) {
		goto a3
	}
	aA = 0
	O = az
	ad = aA
	ae = aA
	af = aA
	E = 4
	goto m
a2:
	if !(uint32(c) < uint32(int32(uint32(O^2147483647)>>(uint(base.I32_ctz(E))%32)))) {
		dY = Fn4493(m)
		a = m.M
		f = dY
		goto c
	}
	e = Fn2589(m, O+E*(c+1))
	a = m.M
	if e == 0 {
		dZ = Fn4493(m)
		a = m.M
		f = dZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19646544
	b2 = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = b2 + 1
a4:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	b3 = e + 16
	d0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = d0&-256 | E<<2 | af | 32
	if !(127 < uint32(y)) {
		d1 = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+c))) = uint8(d1)
		f = e
		goto c
	}
	aB = e + 28
	if ad != 0 {
		d2 = 0
		*(*uint8)(unsafe.Add(a, uint32(aB+c))) = uint8(d2)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		f = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if ae != 0 {
		d3 = 0
		*(*uint16)(unsafe.Add(a, uint32(aB+c<<1))) = uint16(d3)
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aB+c<<2))) = 0
	f = e
	goto c
aX:
	d6 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b6 = d6
	goto a0
aY:
	b5 = 20
	goto aZ
aL:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	ca = b9 & 255
	if b9 < 0 {
		goto a5
	}
	cb = ca*24 + 19724404
a6:
	T = cb
	goto j
a5:
	cb = ca<<5 + 19723380
	goto a6
aN:
	R = Q
a7:
	cd = R + 4
	if uint32(aD) < uint32(cd) {
		goto a8
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if d7&-2139062144 == 0 {
		R = cd
		goto a7
	}
	goto aP
a8:
	if R == aD {
		z = cc
		goto s
	}
	aE = R
	goto aO
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if ck&32 == 0 {
		goto a9
	}
	if ck&64 != 0 {
		goto ba
	}
	cl = 28
bb:
	cm = h + cl
bc:
	if o == 0 {
		T = h
		goto j
	}
	base.MemoryCopy(m, cm, aC, o)
	T = h
	goto j
aQ:
	if 128 <= uint32(z) {
		goto bd
	}
	ce = 1
	S = 20
	ag = ce
	ah = 0
	ai = 64
	F = ce
n:
	if -1 < o {
		goto be
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ea, 16782917)
	a = m.M
	h = d9
	goto d
bf:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ei, 16782867)
	a = m.M
	h = eh
	goto d
bd:
	aF = 28
	if !(256 <= uint32(z)) {
		cf = 1
		cg = 0
		S = aF
		ag = cf
		ah = cg
		ai = cg
		F = cf
		goto n
	}
	if !(65536 <= uint32(z)) {
		ch = 0
		S = aF
		ag = ch
		ah = 1
		ai = ch
		F = 2
		goto n
	}
	if 1114112 <= uint32(z) {
		goto bf
	}
	aG = 0
	S = aF
	ag = aG
	ah = aG
	ai = aG
	F = 4
	goto n
be:
	if !(uint32(o) < uint32(int32(uint32(S^2147483647)>>(uint(base.I32_ctz(F))%32)))) {
		eb = Fn4493(m)
		a = m.M
		h = eb
		goto d
	}
	g = Fn2589(m, S+F*(o+1))
	a = m.M
	if g == 0 {
		ec = Fn4493(m)
		a = m.M
		h = ec
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19646544
	ci = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < ci {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = ci + 1
bg:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = o
	cj = g + 16
	ed = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ed&-256 | F<<2 | ai | 32
	if !(127 < uint32(z)) {
		ee = 0
		*(*uint8)(unsafe.Add(a, uint32(g+20+o))) = uint8(ee)
		h = g
		goto d
	}
	aH = g + 28
	if ag != 0 {
		ef = 0
		*(*uint8)(unsafe.Add(a, uint32(aH+o))) = uint8(ef)
		*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
		h = g
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
	if ah != 0 {
		eg = 0
		*(*uint16)(unsafe.Add(a, uint32(aH+o<<1))) = uint16(eg)
		h = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aH+o<<2))) = 0
	h = g
	goto d
a9:
	ej = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cm = ej
	goto bc
ba:
	cl = 20
	goto bb
P:
	eo = 0
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[113])))
	if ak == eo {
		goto bh
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[113]))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114]))) = eq + -1
	Fn2386(m, ak)
	a = m.M
	G = ak
bi:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	base.MemoryFill(m, G+16, int32(0), int32(12))
	ct = *(*int32)(unsafe.Add(a, _consts[11]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+3836)))
	cv = cu + 4
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aI = G + -8
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI
	cx = G + -4
	er = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw | er&3
	cy = ct + 3824
	es = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = es + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI
	l = G
bj:
	if l == 0 {
		goto a
	}
	cz = -1
	aJ = Fn3427(m, b, r, B, d, cz, 2)
	a = m.M
	if cz < aJ {
		goto bk
	}
	cA = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < cA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = cA + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = 19697544
	cB = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = 19697544
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cC {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cC + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(l+24))) = l0
	i = l
	goto b
bo:
	l = 0
	goto bj
bh:
	cs = Fn4590(m, 19637168, 3)
	a = m.M
	if cs != 0 {
		G = cs
		goto bi
	}
	goto bo
bk:
	et = Fn3317(m, b, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+16))) = et
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cD + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = l1
	cE = aJ + d
	eu = Fn3317(m, b+cE<<1, r-cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+24))) = eu
	cF = 0
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = *(*int32)(unsafe.Add(a, uint32(ev+88)))
	if cG == cF {
		cH = cF
		goto bq
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = ew
bq:
	if cH == 0 {
		i = l
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ == 0 {
		an = l
		goto f
	}
	goto a
O:
	ez = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[113])))
	if am == ez {
		goto br
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[113]))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114]))) = eB + -1
	Fn2386(m, am)
	a = m.M
	H = am
bs:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	base.MemoryFill(m, H+16, int32(0), int32(12))
	cL = *(*int32)(unsafe.Add(a, _consts[11]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+3836)))
	cN = cM + 4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aK = H + -8
	*(*int32)(unsafe.Add(a, uint32(cO))) = aK
	cP = H + -4
	eC = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO | eC&3
	cQ = cL + 3824
	eD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eD + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cM
	*(*int32)(unsafe.Add(a, uint32(cN))) = aK
	n = H
bt:
	if n == 0 {
		goto a
	}
	cR = -1
	aL = Fn3428(m, b, r, B, d, cR, 2)
	a = m.M
	if cR < aL {
		goto bu
	}
	cS = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < cS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = cS + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = 19697544
	cT = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < cT {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = cT + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = 19697544
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cU + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(n+24))) = l0
	i = n
	goto b
by:
	n = 0
	goto bt
br:
	cK = Fn4590(m, 19637168, 3)
	a = m.M
	if cK != 0 {
		H = cK
		goto bs
	}
	goto by
bu:
	eE = Fn3318(m, b, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+16))) = eE
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cV {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cV + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l1
	cW = aL + d
	eF = Fn3318(m, b+cW<<2, r-cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+24))) = eF
	cX = 0
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*int32)(unsafe.Add(a, uint32(eG+88)))
	if cY == cX {
		cZ = cX
		goto bA
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	cZ = eH
bA:
	if cZ == 0 {
		i = n
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto a
	}
	an = n
	goto f
}
func Fn3589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, D, ap, c, o, aq, d, Q, j, t, u, ar, g, p, as, at int32
	var au, by, av, bz, aw, bA, ax, bB, ay, bC, az, bD, l, aA, aB, E int32
	var aC, bE, aD, bF, aE, bG, aF, bH, aG, bI, aH, bJ, R, bK, bL, S int32
	var aI, h, v, aJ, T, bM, bN, aK, bO, aL, bP, aM, bQ, aN, bR, aO int32
	var bS, aP, bT, U, aQ, aR, F, V, G, b, W, H, w, aS, q, n int32
	var i, x, X, aT, bU, aU, bV, aV, bW, aW, bX, aX, bY, aY, bZ, f int32
	var b0, b1, aZ, I, Y, Z, y, aa, a0, b2, a1, b3, a2, b4, a3, b5 int32
	var a4, b6, a5, b7, ab, ac, r, e, b8, J, b9, ca, s, z, ad, a6 int32
	var cb, a7, cc, a8, cd, a9, ce, ba, cf, bb, cg, ae, bc, bd, A, af int32
	var be, ch, bf, ci, bg, cj, bh, ck, bi, cl, bj, cm, K, cn, co, L int32
	var ag, bk, bl, N, bm, B, ah, ai, O, P, aj, ak, C, al, bn, cp int32
	var bo, cq, bp, cr, bq, cs, br, ct, bs, cu, am, bt, bu, an, cv, cw int32
	var bv, cx, cy, cz, bw, bx int32
	var ao int64
	k = 0
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = ao
	D = 8
	*(*int32)(unsafe.Add(a, uint32(l1+D))) = k
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	*(*int64)(unsafe.Add(a, uint32(l3))) = ao
	*(*int32)(unsafe.Add(a, uint32(l3+D))) = k
	*(*int32)(unsafe.Add(a, uint32(l6))) = k
	*(*int64)(unsafe.Add(a, uint32(l4))) = ao
	*(*int32)(unsafe.Add(a, uint32(l4+D))) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	ap = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	if !(c < o) {
		return 1
	}
	aq = 2
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = d + 28
	j = k
	t = c<<1 + aq
	u = c<<(uint(aq)%32) + 4
r:
	ar = c + j
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 1
	g = *(*int32)(unsafe.Add(a, uint32(d+16)))
	p = g & 32
	as = int32(uint32(g) >> 2)
	at = as & 7
	switch at + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if p == 0 {
		goto u
	}
	if g&64 != 0 {
		goto v
	}
	ay = 28
w:
	az = d + ay
x:
	bD = *(*int32)(unsafe.Add(a, uint32(az+u+-4)))
	l = bD
e:
	switch l + -123 {
	case 0, 2:
		goto y
	default:
	}
	aA = j + 1
	if c-o+aA == 0 {
		goto z
	}
	j = aA
	t = t + 2
	u = u + 4
	goto r
A:
	bw = 4
	bx = 2
	*(*int32)(unsafe.Add(a, uint32(l0+bw))) = ar + bx
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = E
	*(*int32)(unsafe.Add(a, uint32(l1+bw))) = c
	return bx
B:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = o
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = c
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cz
	return 2
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	F = 4
	*(*int32)(unsafe.Add(a, uint32(l1+F))) = c
	V = 8
	*(*int32)(unsafe.Add(a, uint32(l1+V))) = aR + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	*(*int32)(unsafe.Add(a, uint32(l4+F))) = G
	*(*int32)(unsafe.Add(a, uint32(l4+V))) = G
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	W = l0 + F
	H = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(l3+F))) = H
	w = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	if w <= H {
		bv = H
		goto g
	}
	aS = b + 16
	q = b + 28
	n = H
C:
	i = n + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	X = x & 32
	switch int32(uint32(x)>>2)&7 + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if X == 0 {
		goto F
	}
	if x&64 != 0 {
		goto G
	}
	aX = 28
H:
	aY = b + aX
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(aY+n<<2)))
	f = bZ
h:
	if 122 < f {
		goto J
	}
	if f == 91 {
		goto K
	}
	if f != 33 {
		goto L
	}
	e = i
b:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = e + -1
	if f == 33 {
		goto M
	}
	if f != 125 {
		goto N
	}
	return 2
c:
	if l == U {
		goto A
	}
	aQ = h
	aR = j
	goto f
O:
	if T == 0 {
		goto P
	}
	if v&64 != 0 {
		goto Q
	}
	aO = 28
R:
	aP = h + aO
S:
	bT = *(*int32)(unsafe.Add(a, uint32(aP+u)))
	U = bT
	goto c
T:
	if T == 0 {
		goto U
	}
	if v&64 != 0 {
		goto V
	}
	aM = 28
W:
	aN = h + aM
X:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aN+t))))
	U = bR
	goto c
Y:
	if T == 0 {
		goto Z
	}
	if v&64 != 0 {
		goto aa
	}
	aK = 28
ab:
	aL = h + aK
ac:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aL+c+j+1))))
	U = bP
	goto c
i:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bN, 16877764)
	a = m.M
	return bM
z:
	if l != 123 {
		goto B
	}
	goto i
y:
	aB = j + 1
	E = aB + c
	if l != 125 {
		goto ad
	}
	if o <= E {
		goto ae
	}
	switch at + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	if p == 0 {
		goto ah
	}
	if g&64 != 0 {
		goto ai
	}
	aG = 28
aj:
	aH = d + aG
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(aH+u)))
	R = bJ
j:
	if R == 125 {
		h = d
		v = g
		aJ = as
		goto k
	}
ae:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bL, 16877724)
	a = m.M
	return bK
t:
	if p == 0 {
		goto al
	}
	if g&64 != 0 {
		goto am
	}
	aw = 28
an:
	ax = d + aw
ao:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ax+t+-2))))
	l = bB
	goto e
s:
	if p == 0 {
		goto ap
	}
	if g&64 != 0 {
		goto aq
	}
	au = 28
ar:
	av = d + au
as:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(av+c+j))))
	l = bz
	goto e
ap:
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	av = by
	goto as
aq:
	au = 20
	goto ar
al:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	ax = bA
	goto ao
am:
	aw = 20
	goto an
u:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = bC
	goto x
v:
	ay = 20
	goto w
k:
	T = v & 32
	switch aJ&7 + -1 {
	case 0:
		goto Y
	case 1:
		goto T
	default:
		goto O
	}
ad:
	if E < o {
		goto at
	}
	if l == 123 {
		goto i
	}
at:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= E {
		aQ = S
		aR = aB
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(S+16)))
	h = S
	v = aI
	aJ = int32(uint32(aI) >> 2)
	goto k
ag:
	if p == 0 {
		goto au
	}
	if g&64 != 0 {
		goto av
	}
	aE = 28
aw:
	aF = d + aE
ax:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aF+t))))
	R = bH
	goto j
af:
	if p == 0 {
		goto ay
	}
	if g&64 != 0 {
		goto az
	}
	aC = 28
aA:
	aD = d + aC
aB:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aD+c+j+1))))
	R = bF
	goto j
ay:
	bE = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aD = bE
	goto aB
az:
	aC = 20
	goto aA
au:
	bG = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aF = bG
	goto ax
av:
	aE = 20
	goto aw
ah:
	bI = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aH = bI
	goto ak
ai:
	aG = 20
	goto aj
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aL = bO
	goto ac
aa:
	aK = 20
	goto ab
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aN = bQ
	goto X
V:
	aM = 20
	goto W
P:
	bS = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aP = bS
	goto S
Q:
	aO = 20
	goto R
l:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, cy, 16878117)
	a = m.M
	return cx
g:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = bv + -1
	goto l
E:
	if X == 0 {
		goto aC
	}
	if x&64 != 0 {
		goto aD
	}
	aV = 28
aE:
	aW = b + aV
aF:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(aW+n<<1))))
	f = bX
	goto h
D:
	if X == 0 {
		goto aG
	}
	if x&64 != 0 {
		goto aH
	}
	aT = 28
aI:
	aU = b + aT
aJ:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+n))))
	f = bV
	goto h
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = bU
	goto aJ
aH:
	aT = 20
	goto aI
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = bW
	goto aF
aD:
	aV = 20
	goto aE
F:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = bY
	goto I
G:
	aX = 20
	goto H
a:
	if r < w {
		n = r
		goto C
	}
	e = r
	goto b
L:
	if f == 58 {
		e = i
		goto b
	}
	r = i
	goto a
aK:
	aZ = 2
	I = i
	Y = n<<(uint(aZ)%32) + 4
	Z = n<<1 + aZ
aL:
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	aa = y & 32
	switch int32(uint32(y)>>2)&7 + -1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	}
	if aa == 0 {
		goto aO
	}
	if y&64 != 0 {
		goto aP
	}
	a4 = 28
aQ:
	a5 = b + a4
aR:
	b7 = *(*int32)(unsafe.Add(a, uint32(a5+Y)))
	ab = b7
m:
	if ab != 93 {
		goto aS
	}
	r = I
	goto a
aT:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, b1, 16898786)
	a = m.M
	return b0
K:
	if i < w {
		goto aK
	}
	r = i
	goto a
J:
	switch f + -123 {
	case 0:
		goto aT
	default:
		r = i
		goto a
	case 2:
		e = i
		goto b
	}
aU:
	bv = w
	goto g
aN:
	if aa == 0 {
		goto aV
	}
	if y&64 != 0 {
		goto aW
	}
	a2 = 28
aX:
	a3 = b + a2
aY:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+Z))))
	ab = b5
	goto m
aM:
	if aa == 0 {
		goto aZ
	}
	if y&64 != 0 {
		goto a0
	}
	a0 = 28
a1:
	a1 = b + a0
a2:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+I))))
	ab = b3
	goto m
aZ:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = b2
	goto a2
a0:
	a0 = 20
	goto a1
aV:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = b4
	goto aY
aW:
	a2 = 20
	goto aX
aO:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = b6
	goto aR
aP:
	a4 = 20
	goto aQ
aS:
	ac = I + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ac
	if w != ac {
		I = ac
		Y = Y + 4
		Z = Z + 2
		goto aL
	}
	goto aU
d:
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(l4+bk))) = ag
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	bl = l0 + bk
	N = *(*int32)(unsafe.Add(a, uint32(bl)))
	if L <= N {
		goto a3
	}
	bm = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = B + 28
	ai = N << (uint(bm) % 32)
	O = N
	P = bm
	aj = N << 2
a4:
	ak = O + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ak
	C = *(*int32)(unsafe.Add(a, uint32(B+16)))
	al = C & 32
	switch int32(uint32(C)>>2)&7 + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	if al == 0 {
		goto a7
	}
	if C&64 != 0 {
		goto a8
	}
	br = 28
a9:
	bs = B + br
ba:
	cu = *(*int32)(unsafe.Add(a, uint32(bs+aj)))
	am = cu
n:
	switch am + -123 {
	case 0:
		goto bb
	default:
		an = P
	case 2:
		goto bc
	}
o:
	if L != ak {
		ai = ai + 2
		O = ak
		P = an
		aj = aj + 4
		goto a4
	}
a3:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, cw, 16936793)
	a = m.M
	return cv
M:
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e < J {
		goto bd
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ca, 16845272)
	a = m.M
	return b9
N:
	if f != 58 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = b8
	ag = e
	goto d
bd:
	s = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = s
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ad = z & 32
	switch int32(uint32(z)>>2)&7 + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	if ad == 0 {
		goto bg
	}
	if z&64 != 0 {
		goto bh
	}
	ba = 28
bi:
	bb = b + ba
bj:
	cg = *(*int32)(unsafe.Add(a, uint32(bb+e<<2)))
	ae = cg
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ae
	if s < J {
		goto bk
	}
	L = J
	ag = s
	goto d
bf:
	if ad == 0 {
		goto bl
	}
	if z&64 != 0 {
		goto bm
	}
	a8 = 28
bn:
	a9 = b + a8
bo:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(a9+e<<1))))
	ae = ce
	goto p
be:
	if ad == 0 {
		goto bp
	}
	if z&64 != 0 {
		goto bq
	}
	a6 = 28
br:
	a7 = b + a6
bs:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a7+e))))
	ae = cc
	goto p
bp:
	cb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a7 = cb
	goto bs
bq:
	a6 = 20
	goto br
bl:
	cd = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a9 = cd
	goto bo
bm:
	a8 = 20
	goto bn
bg:
	cf = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bb = cf
	goto bj
bh:
	ba = 20
	goto bi
bk:
	bc = 2
	bd = e + bc
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bd
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = A & 32
	switch int32(uint32(A)>>(uint(bc)%32))&7 + -1 {
	case 0:
		goto bt
	case 1:
		goto bu
	default:
	}
	if af == 0 {
		goto bv
	}
	if A&64 != 0 {
		goto bw
	}
	bi = 28
bx:
	bj = b + bi
by:
	cm = *(*int32)(unsafe.Add(a, uint32(bj+s<<2)))
	K = cm
q:
	if K == 58 {
		L = J
		ag = bd
		goto d
	}
	if K != 125 {
		goto bz
	}
	return 2
bu:
	if af == 0 {
		goto bA
	}
	if A&64 != 0 {
		goto bB
	}
	bg = 28
bC:
	bh = b + bg
bD:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bh+s<<1))))
	K = ck
	goto q
bt:
	if af == 0 {
		goto bE
	}
	if A&64 != 0 {
		goto bF
	}
	be = 28
bG:
	bf = b + be
bH:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(bf+s))))
	K = ci
	goto q
bE:
	ch = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bf = ch
	goto bH
bF:
	be = 20
	goto bG
bA:
	cj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bh = cj
	goto bD
bB:
	bg = 20
	goto bC
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bj = cl
	goto by
bw:
	bi = 20
	goto bx
bz:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, co, 16845325)
	a = m.M
	return cn
a6:
	if al == 0 {
		goto bI
	}
	if C&64 != 0 {
		goto bJ
	}
	bp = 28
bK:
	bq = B + bp
bL:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(bq+ai))))
	am = cs
	goto n
a5:
	if al == 0 {
		goto bM
	}
	if C&64 != 0 {
		goto bN
	}
	bn = 28
bO:
	bo = B + bn
bP:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bo+O))))
	am = cq
	goto n
bM:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	bo = cp
	goto bP
bN:
	bn = 20
	goto bO
bI:
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	bq = cr
	goto bL
bJ:
	bp = 20
	goto bK
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	bs = ct
	goto ba
a8:
	br = 20
	goto a9
bb:
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = bu
	an = P + bu
	goto o
bc:
	bt = P + -1
	if bt != 0 {
		an = bt
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l4+8))) = O
	return 2
}
func Fn3925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, k, cA, bj, Q, cB, aI, cC, aJ, C, cD, l, aK, bk, bl, bm int32
	var b, bn, bo, f, R, aL, bp, cE, u, bq, v, D, ad, aM, cF, cG int32
	var ae, aN, E, af, br, aO, cH, cI, ag, aP, F, ah, aQ, cJ, cK, ai int32
	var aR, c, q, aj, cL, aS, cM, cN, bs, S, ak, cO, bt, bu, bv, bw int32
	var bx, G, by, bz, cP, bA, bB, bC, cQ, bD, cR, al, g, cS, t, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, H int32
	var bE, bF, h, c9, bG, bH, bI, bJ, bK, am, da, db, r, an, bL, w int32
	var bM, dc, bN, dd, bO, x, i, de, bP, y, I, aT, aU, ao, d, J int32
	var ap, T, aV, aW, df, bQ, dg, aq, U, aX, aY, dh, bR, ar, aZ, as int32
	var a0, a1, di, bS, dj, at, a2, au, a3, a4, dk, bT, av, a5, aw, a6 int32
	var a7, dl, bU, dm, ax, a8, ay, a9, ba, dn, bV, K, z, L, bW, N int32
	var A, O, bX, bb, bc, P, e, bd, do, bY, dp, dq, bZ, dr, ds, b0 int32
	var dt, V, W, du, b1, dv, dw, b2, dx, dy, b3, dz, az, aA, o, X int32
	var dA, b4, dB, dC, b5, dD, dE, b6, dF, aB, Y, be, dG, b7, dH, dI int32
	var b8, dJ, dK, b9, dL, Z, aa, dM, ca, dN, dO, cb, dP, dQ, cc, dR int32
	var aC, aD, ab, ac, cd, dS, ce, bf, bg, cf, dT, bh, dU, aE, dV, cg int32
	var bi, dW, ch, ci, cj, dX, dY, ck, dZ, n, d0, cl, cm, cn, co, cp int32
	var aF, d1, d2, s, aG, cq, d3, d4, d5, d6, d7, d8, p, aH, cr, d9 int32
	var cs, ea, ct, cu, cv, eb, cw, cx, ec, ed, ee, ef, j, cy, eg, B int32
	var eh, ei, ej, ek int64
	_, _, _, _, _, _ = cB, cC, cD, cX, c2, c7
	cz = m.G0
	k = cz - 32
	m.G0 = k
	if l2 != 0 {
		goto B
	}
	Q = 1
C:
	if uint32(Q) < 1073741825 {
		goto D
	}
	cB = Fn4493(m)
	a = m.M
	l = 0
j:
	if l != 0 {
		goto E
	}
	B = 0
c:
	m.G0 = k + 32
	return B
B:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	bj = 1
	Q = cA<<(uint(bj)%32) | bj
	goto C
E:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	bk = 8
	bl = l + bk
	bm = l1 + 16
	b = l1 + 28
	bn = 19725292
	bo = 19697456
	f = aK
	R = aK
F:
	aL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if aL&32 == 0 {
		goto G
	}
	if aL&64 != 0 {
		goto H
	}
	bp = 28
I:
	u = l1 + bp
J:
	bq = l1 + 8
	v = *(*int32)(unsafe.Add(a, uint32(bq)))
	if f < v {
		goto K
	}
	w = f
d:
	bM = 0
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*int32)(unsafe.Add(a, uint32(dc+88)))
	if bN == bM {
		bO = bM
		goto L
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	bO = dd
L:
	if bO == 0 {
		x = w
		goto o
	}
	B = 0
	goto c
D:
	if Q != 0 {
		goto M
	}
	aI = 0
N:
	if !(uint32(aI) < 4294967284) {
		cC = Fn4493(m)
		a = m.M
		l = 0
		goto j
	}
	aJ = aI + 12
	C = Fn5197(m, l3, aJ)
	a = m.M
	if C != 0 {
		goto O
	}
	cD = Fn4493(m)
	a = m.M
	l = 0
	goto j
M:
	aI = Q<<2 + -4
	goto N
O:
	if aJ == 0 {
		goto P
	}
	base.MemoryFill(m, C, int32(0), aJ)
P:
	*(*int32)(unsafe.Add(a, uint32(C+4))) = C + 8
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	l = C
	goto j
Q:
	if l2 != 0 {
		goto R
	}
	cw = 0
S:
	cx = 1
	if R < cw {
		B = cx
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ed = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ef = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	j = Fn5197(m, l3, 36)
	a = m.M
	if j == 0 {
		goto T
	}
	cy = 20
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	*(*int32)(unsafe.Add(a, uint32(j+32))) = ef
	*(*int32)(unsafe.Add(a, uint32(j+28))) = ee
	*(*int32)(unsafe.Add(a, uint32(j+24))) = ed
	*(*int32)(unsafe.Add(a, uint32(j+cy))) = ec
	*(*int32)(unsafe.Add(a, uint32(j+4))) = l
T:
	if j != 0 {
		goto U
	}
	B = 0
	goto c
G:
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	u = cE
	goto J
H:
	bp = 20
	goto I
o:
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	if i <= x {
		goto Q
	}
	if l2 != 0 {
		goto V
	}
	bP = 0
W:
	if R < bP {
		goto X
	}
	B = 1
	goto c
K:
	switch int32(uint32(aL)>>2)&7 + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	F = f
	ah = 0
aa:
	aQ = F + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(u+F<<2)))
	if cJ == 37 {
		goto ab
	}
	ai = aQ
	aR = ah
ac:
	if ai < v {
		F = ai
		ah = aR
		goto aa
	}
	c = ai
	q = aR
b:
	if c != f {
		goto ad
	}
	w = f
	goto d
Z:
	E = f
	af = 0
ae:
	br = 1
	aO = E + br
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(u+E<<(uint(br)%32)))))
	if cH == 37 {
		goto af
	}
	ag = aO
	aP = af
ag:
	if ag < v {
		E = ag
		af = aP
		goto ae
	}
	c = ag
	q = aP
	goto b
Y:
	D = f
	ad = 0
ah:
	aM = D + 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(u+D))))
	if cF == 37 {
		goto ai
	}
	ae = aM
	aN = ad
aj:
	if ae < v {
		D = ae
		ad = aN
		goto ah
	}
	c = ae
	q = aN
	goto b
ai:
	if v <= aM {
		c = D
		q = ad
		goto b
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u+aM))))
	if cG != 37 {
		c = D
		q = ad
		goto b
	}
	ae = D + 2
	aN = 1
	goto aj
af:
	if v <= aO {
		c = E
		q = af
		goto b
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(u+aO<<1))))
	if cI != 37 {
		c = E
		q = af
		goto b
	}
	ag = E + 2
	aP = 1
	goto ag
ab:
	if v <= aQ {
		c = F
		q = ah
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u+aQ<<2)))
	if cK != 37 {
		c = F
		q = ah
		goto b
	}
	ai = F + 2
	aR = 1
	goto ac
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f != 0 {
		goto p
	}
	if c < aj {
		goto p
	}
	cL = Fn3457(m, l1)
	a = m.M
	g = cL
g:
	if g != 0 {
		goto ak
	}
	h = g
h:
	if h == 0 {
		w = c
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	bG = Fn1701(m, c9, h)
	a = m.M
	if bG < 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto k
	}
	Fn2323(m, h)
	a = m.M
k:
	if -1 < bG {
		goto al
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		w = c
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		w = c
		goto d
	}
	Fn2323(m, h)
	a = m.M
	w = c
	goto d
ak:
	if q != 0 {
		goto am
	}
	h = g
	goto h
p:
	if f < 0 {
		goto an
	}
	if c < aj {
		goto ao
	}
	aS = aj
ap:
	if -1 < aS {
		goto aq
	}
an:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn4467(m, cN, 16906276)
	a = m.M
	g = cM
	goto g
aq:
	bs = 19697544
	if c < f {
		al = bs
		goto i
	}
	if aj <= f {
		al = bs
		goto i
	}
	S = aS - f
	ak = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ak&64 == 0 {
		goto ar
	}
	if ak&32 == 0 {
		goto as
	}
	bt = l1 + 20
at:
	bu = bt + f
	if S != 1 {
		goto au
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	bw = bv & 255
	if bv < 0 {
		goto av
	}
	bx = bw*24 + 19724404
aw:
	g = bx
	goto g
ao:
	aS = c
	goto ap
i:
	g = al
	goto g
ar:
	bB = l1 + 28
	bC = int32(uint32(ak)>>2) & 7
	if ak&32 != 0 {
		bD = bB
		goto ax
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = cQ
ax:
	cR = Fn3316(m, bC, bD+bC*f, S)
	a = m.M
	al = cR
	goto i
as:
	cO = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bt = cO
	goto at
au:
	G = Fn3297(m, S, 127)
	a = m.M
	if G != 0 {
		goto ay
	}
	g = 0
	goto g
av:
	bx = bw<<5 + 19723380
	goto aw
ay:
	by = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if by&32 == 0 {
		goto az
	}
	if by&64 != 0 {
		goto aA
	}
	bz = 28
aB:
	bA = G + bz
aC:
	if S == 0 {
		al = G
		goto i
	}
	base.MemoryCopy(m, bA, bu, S)
	g = G
	goto g
az:
	cP = *(*int32)(unsafe.Add(a, uint32(G+28)))
	bA = cP
	goto aC
aA:
	bz = 20
	goto aB
am:
	cS = m.G0
	t = cS - 48
	m.G0 = t
	cT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+87))))
	if cU&16 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[10]))
	cX = Fn4454(m, cW, 16951421, t)
	a = m.M
	H = cV
l:
	m.G0 = t + 48
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		h = H
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		h = H
		goto h
	}
	Fn2323(m, g)
	a = m.M
	h = H
	goto h
aD:
	cY = *(*int32)(unsafe.Add(a, _consts[116]))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+87))))
	if cZ&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+16)) = bo
		c0 = 0
		c1 = *(*int32)(unsafe.Add(a, _consts[10]))
		c2 = Fn4454(m, c1, 16951421, t+16)
		a = m.M
		H = c0
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[117]))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+32)) = bn
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[10]))
		c7 = Fn4454(m, c6, 16951421, t+32)
		a = m.M
		H = c5
		goto l
	}
	c8 = Fn3460(m, g, bo, bn, -1)
	a = m.M
	H = c8
	goto l
al:
	am = -1
	if h != 0 {
		goto aE
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, db, 16791637)
	a = m.M
	an = da
q:
	if an == 0 {
		w = c
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bL + 1
	*(*int32)(unsafe.Add(a, uint32(bl+bL<<2))) = an
	x = c
	goto o
aE:
	r = Fn5197(m, l3, 36)
	a = m.M
	if r == 0 {
		an = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 22
	*(*int32)(unsafe.Add(a, uint32(r+32))) = am
	*(*int32)(unsafe.Add(a, uint32(r+28))) = am
	*(*int32)(unsafe.Add(a, uint32(r+24))) = am
	*(*int32)(unsafe.Add(a, uint32(r+20))) = am
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+4))) = h
	an = r
	goto q
V:
	de = *(*int32)(unsafe.Add(a, uint32(l2)))
	bP = de
	goto W
X:
	y = x + 1
	if i <= y {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2+bk+R<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(bm)))
	aU = aT & 32
	if aT&64 != 0 {
		goto aF
	}
	ao = 28
aG:
	d = l1 + ao
	J = int32(uint32(aT)>>2)&7 + -1
	switch J {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	if aU == 0 {
		goto aJ
	}
	av = 0
	a5 = l1 + 4 + (ao + x<<2)
	aw = y
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = a6 + -32
	if 16 < uint32(a7) {
		N = av
		A = aw
		O = a6
		goto e
	}
	if int32(base.Ui32(int32(75785))>>(uint(a7)%32))&1 == 0 {
		N = av
		A = aw
		O = a6
		goto e
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[118]))))
	bU = aw + 1
	if i != bU {
		av = av | dl
		a5 = a5 + 4
		aw = bU
		goto aK
	}
a:
	cr = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = *(*int32)(unsafe.Add(a, uint32(d9+88)))
	if cs == cr {
		ct = cr
		goto aL
	}
	ea = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	ct = ea
aL:
	B = base.B2i32(ct == 0)
	goto c
aM:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu + cv
	*(*int32)(unsafe.Add(a, uint32(bl+cu<<2))) = aH
	f = aD
	R = R + cv
	goto F
aF:
	ao = 20
	goto aG
r:
	bd = bc + -48
	if uint32(bd) <= 9 {
		goto aN
	}
	aA = bc
	o = P
	X = -1
s:
	if aA == 46 {
		goto aO
	}
	aD = o
	ab = aA
	ac = -1
m:
	cd = ab + -97
	if 18 < uint32(cd) {
		goto a
	}
	if int32(1)<<(uint(cd)%32)&393217 == 0 {
		goto a
	}
	if bX&1 != 0 {
		goto t
	}
	if X < 1 {
		goto t
	}
	dS = 62
	*(*uint8)(unsafe.Add(a, uint32(k)+23)) = uint8(dS)
	bf = k + 24
aP:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = X
	bg = 16
	cf = k + bg
	dT = m.G0
	bh = dT - bg
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cf
	dU = Fn9516(m, bf, 4, 16935498, cf)
	a = m.M
	m.G0 = bh + bg
	aE = bf + dU
aQ:
	if ac < 0 {
		ch = aE
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	dV = m.G0
	cg = 16
	bi = dV - cg
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = k
	dW = Fn9516(m, aE, 5, 16933357, k)
	a = m.M
	m.G0 = bi + cg
	ch = aE + dW
aR:
	if ch != k+23 {
		goto aS
	}
	cq = 0
aT:
	d3 = *(*int32)(unsafe.Add(a, uint32(I+20)))
	d4 = *(*int32)(unsafe.Add(a, uint32(I+24)))
	d5 = *(*int32)(unsafe.Add(a, uint32(I+28)))
	d6 = *(*int32)(unsafe.Add(a, uint32(I+32)))
	if I != 0 {
		goto aU
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, d8, 16888540)
	a = m.M
	aH = d7
u:
	if aH != 0 {
		goto aM
	}
	goto a
e:
	bX = N
	bb = A
	bc = O
	P = A + 1
	e = 0
	goto r
f:
	bW = 1
	bX = K
	bb = z
	bc = L
	P = z + bW
	e = bW
	goto r
aI:
	if aU == 0 {
		goto aV
	}
	ar = 0
	aZ = l1 + 2 + (ao + x<<1)
	as = y
aW:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	a1 = (a0 + -32) & 65535
	if 16 < uint32(a1) {
		N = ar
		A = as
		O = a0
		goto e
	}
	if int32(base.Ui32(int32(75785))>>(uint(a1)%32))&1 == 0 {
		N = ar
		A = as
		O = a0
		goto e
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[118]))))
	bS = as + 1
	if i != bS {
		ar = ar | di
		aZ = aZ + 2
		as = bS
		goto aW
	}
	goto a
aH:
	if aU == 0 {
		goto aX
	}
	ap = 0
	T = y
aY:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d+T))))
	aW = (aV + -32) & 255
	if 16 < uint32(aW) {
		N = ap
		A = T
		O = aV
		goto e
	}
	if int32(base.Ui32(int32(75785))>>(uint(aW)%32))&1 == 0 {
		N = ap
		A = T
		O = aV
		goto e
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[118]))))
	bQ = T + 1
	if i != bQ {
		ap = ap | df
		T = bQ
		goto aY
	}
	goto a
aX:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	U = y
aZ:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(dg+U))))
	aY = (aX + -32) & 255
	if 16 < uint32(aY) {
		K = aq
		z = U
		L = aX
		goto f
	}
	if int32(base.Ui32(int32(75785))>>(uint(aY)%32))&1 == 0 {
		K = aq
		z = U
		L = aX
		goto f
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[118]))))
	bR = U + 1
	if i != bR {
		aq = aq | dh
		U = bR
		goto aZ
	}
	goto a
aV:
	dj = *(*int32)(unsafe.Add(a, uint32(b)))
	at = 0
	a2 = dj + x<<1 + 2
	au = y
a0:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	a4 = (a3 + -32) & 65535
	if 16 < uint32(a4) {
		K = at
		z = au
		L = a3
		goto f
	}
	if int32(base.Ui32(int32(75785))>>(uint(a4)%32))&1 == 0 {
		K = at
		z = au
		L = a3
		goto f
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[118]))))
	bT = au + 1
	if i != bT {
		at = at | dk
		a2 = a2 + 2
		au = bT
		goto a0
	}
	goto a
aJ:
	dm = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = 0
	a8 = dm + x<<2 + 4
	ay = y
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = a9 + -32
	if 16 < uint32(ba) {
		K = ax
		z = ay
		L = a9
		goto f
	}
	if int32(base.Ui32(int32(75785))>>(uint(ba)%32))&1 == 0 {
		K = ax
		z = ay
		L = a9
		goto f
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[118]))))
	bV = ay + 1
	if i != bV {
		ax = ax | dn
		a8 = a8 + 4
		ay = bV
		goto a1
	}
	goto a
aN:
	if i <= P {
		goto a
	}
	switch J {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	if e == 0 {
		b0 = d
		goto a4
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)))
	b0 = ds
a4:
	dt = *(*int32)(unsafe.Add(a, uint32(b0+P<<2)))
	V = dt
v:
	W = bb + 2
	if 4294967286 <= uint32(V+-58) {
		goto a5
	}
	aA = V
	o = W
	X = bd
	goto s
a3:
	if e == 0 {
		bZ = d
		goto a6
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = dq
a6:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+P<<1))))
	V = dr
	goto v
a2:
	if e == 0 {
		bY = d
		goto a7
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = do
a7:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bY+P))))
	V = dp
	goto v
a5:
	if i <= W {
		goto a
	}
	switch J {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	if e == 0 {
		b3 = d
		goto ba
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	b3 = dy
ba:
	dz = *(*int32)(unsafe.Add(a, uint32(b3+W<<2)))
	az = dz
w:
	if 4294967285 < uint32(az+-58) {
		goto a
	}
	aA = az
	o = bb + 3
	X = bd*10 + V + -48
	goto s
a8:
	if e == 0 {
		b2 = d
		goto bb
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)))
	b2 = dw
bb:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b2+W))))
	az = dx
	goto w
a9:
	if e == 0 {
		b1 = d
		goto bc
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	b1 = du
bc:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(b1+W<<1))))
	az = dv
	goto w
aO:
	if i <= o {
		goto a
	}
	switch J {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	if e == 0 {
		b6 = d
		goto bf
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	b6 = dE
bf:
	dF = *(*int32)(unsafe.Add(a, uint32(b6+o<<2)))
	aB = dF
x:
	Y = o + 1
	be = aB + -48
	if uint32(be) <= 9 {
		goto bg
	}
	aD = Y
	ab = aB
	ac = 0
	goto m
be:
	if e == 0 {
		b5 = d
		goto bh
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = dC
bh:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(b5+o<<1))))
	aB = dD
	goto x
bd:
	if e == 0 {
		b4 = d
		goto bi
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	b4 = dA
bi:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b4+o))))
	aB = dB
	goto x
bg:
	if i <= Y {
		goto a
	}
	switch J {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	}
	if e == 0 {
		b9 = d
		goto bl
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	b9 = dK
bl:
	dL = *(*int32)(unsafe.Add(a, uint32(b9+Y<<2)))
	Z = dL
y:
	aa = o + 2
	if 4294967286 <= uint32(Z+-58) {
		goto bm
	}
	aD = aa
	ab = Z
	ac = be
	goto m
bk:
	if e == 0 {
		b8 = d
		goto bn
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = dI
bn:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(b8+Y<<1))))
	Z = dJ
	goto y
bj:
	if e == 0 {
		b7 = d
		goto bo
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)))
	b7 = dG
bo:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b7+Y))))
	Z = dH
	goto y
bm:
	if i <= aa {
		goto a
	}
	switch J {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	if e == 0 {
		cc = d
		goto br
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)))
	cc = dQ
br:
	dR = *(*int32)(unsafe.Add(a, uint32(cc+aa<<2)))
	aC = dR
z:
	if 4294967285 < uint32(aC+-58) {
		goto a
	}
	aD = o + 3
	ab = aC
	ac = be*10 + Z + -48
	goto m
bp:
	if e == 0 {
		cb = d
		goto bs
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	cb = dO
bs:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(cb+aa))))
	aC = dP
	goto z
bq:
	if e == 0 {
		ca = d
		goto bt
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = dM
bt:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(ca+aa<<1))))
	aC = dN
	goto z
t:
	ce = k + 23
	if X < 0 {
		aE = ce
		goto aQ
	}
	bf = ce
	goto aP
aS:
	ci = k + 23
	cj = Fn9540(m, ci)
	a = m.M
	if -1 < cj {
		goto bu
	}
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dY, 16876201)
	a = m.M
	n = dX
bv:
	if n == 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	cl = Fn1701(m, d0, n)
	a = m.M
	if cl < 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		goto n
	}
	Fn2323(m, n)
	a = m.M
n:
	if -1 < cl {
		goto bw
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto a
	}
	Fn2323(m, n)
	a = m.M
	goto a
bu:
	ck = 0
	dZ = Fn3308(m, ci, cj, 1, ck, ck)
	a = m.M
	n = dZ
	goto bv
bw:
	aF = -1
	if n != 0 {
		goto bx
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, d2, 16791637)
	a = m.M
	aG = d1
A:
	if aG == 0 {
		goto a
	}
	cq = aG
	goto aT
bx:
	s = Fn5197(m, l3, 36)
	a = m.M
	if s == 0 {
		aG = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 22
	*(*int32)(unsafe.Add(a, uint32(s+32))) = aF
	*(*int32)(unsafe.Add(a, uint32(s+28))) = aF
	*(*int32)(unsafe.Add(a, uint32(s+24))) = aF
	*(*int32)(unsafe.Add(a, uint32(s+20))) = aF
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+4))) = n
	aG = s
	goto A
aU:
	p = Fn5197(m, l3, 36)
	a = m.M
	if p == 0 {
		aH = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 18
	*(*int32)(unsafe.Add(a, uint32(p+32))) = d6
	*(*int32)(unsafe.Add(a, uint32(p+28))) = d5
	*(*int32)(unsafe.Add(a, uint32(p+24))) = d4
	*(*int32)(unsafe.Add(a, uint32(p+20))) = d3
	*(*int32)(unsafe.Add(a, uint32(p+12))) = cq
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(p+4))) = I
	aH = p
	goto u
R:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	cw = eb
	goto S
U:
	eg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	B = cx
	goto c
}
func Fn4888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c2, b, c3, c4, O, c, c5, f, P, aS, A, c6, aT, aU, aV, B int32
	var aW, aX, c7, aY, c8, aZ, c9, da, db, Q, dc, dd, de, C, a0, a1 int32
	var a2, df, a3, dg, a4, a5, dh, di, a6, dj, a7, dk, dl, dm, a8, a9 int32
	var dn, do, ba, dp, bb, dq, dr, ds, bc, D, dt, bd, be, bf, j, bg int32
	var bh, du, bi, dv, bj, dw, dx, dy, dz, dA, bk, E, dB, dC, ae, bl int32
	var af, bm, ag, dD, bn, bo, dE, ah, ai, bp, bq, br, dF, bs, dG, bt int32
	var bu, dH, dI, bv, dJ, bw, dK, dL, dM, bx, by, dN, dO, bz, dP, bA int32
	var dQ, dR, dS, bB, dT, h, dU, k, bC, dV, dW, dX, aj, dY, dZ, d0 int32
	var d1, d2, bD, ak, bE, bF, d3, al, am, d4, an, bG, bH, bI, ao, bJ int32
	var bK, o, d5, d6, d7, d8, i, d9, l, bL, ea, eb, ec, ap, ed, ee int32
	var ef, eg, eh, bM, aq, bN, bO, ei, ar, as, ej, at, bP, bQ, bR, au int32
	var bS, bT, p, av, R, aw, ax, ay, S, bU, T, U, bV, F, ek, bW int32
	var bX, bY, g, bZ, b0, el, b1, em, b2, en, eo, ep, b3, b4, eq, er int32
	var az, es, b5, n, V, q, G, b6, b7, et, v, b8, eu, ev, aA, b9 int32
	var w, W, ca, cb, aB, H, ew, ex, cc, ey, I, X, ez, eA, eB, aC int32
	var cd, eC, ce, cf, cg, ch, J, eD, ci, cj, ck, e, cl, cm, eE, cn int32
	var eF, co, eG, eH, cp, cq, cr, eI, eJ, cs, aD, aE, ct, aF, Y, r int32
	var s, eK, aG, eL, eM, cu, K, aH, cv, Z, cw, aI, aa, t, u, aJ int32
	var eN, eO, cx, L, aK, cy, ab, cz, cA, aL, x, N, eP, eQ, eR, aM int32
	var cB, eS, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, eT, eU, eV int32
	var eW, cN, aN, cO, aO, eX, eY, cP, aP, eZ, e0, y, z, aQ, cQ, e1 int32
	var cR, cS, cT, cU, ac, ad, aR, cV, e2, cW, cX, cY, cZ, e3, e4, c0 int32
	var c1, e5, e6, e7, e8, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = da, dm, ds, dx, dM, dS, dX, d2, d4, d7, ec, eh, ej, eo, er, ex
	_, _, _, _, _, _, _, _, _ = eB, eH, eJ, eR, eU, eY, e0, e4, e7
	c2 = m.G0
	b = c2 - 272
	m.G0 = b
	c3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&32 == 0 {
		goto O
	}
	O = 17256016
	c = 16783275
P:
	c5 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	f = l0 + c5
	P = *(*int32)(unsafe.Add(a, uint32(O+8)))
	switch P {
	default:
	case 2:
		goto Q
	case 4, 5, 6, 7, 8, 9:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	}
	aS = b + 264
	A = Fn3310(m, c)
	a = m.M
	if A != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aV = -1
W:
	if aV < 0 {
		goto X
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if B != 0 {
		goto Y
	}
X:
	aW = -1
	aX = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*int32)(unsafe.Add(a, uint32(c7+88)))
	if aY == aX {
		aZ = aX
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	aZ = c8
Z:
	if aZ != 0 {
		d = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	c9 = *(*int32)(unsafe.Add(a, _consts[9]))
	da = Fn4454(m, c9, 16834735, b)
	a = m.M
	d = aW
a:
	m.G0 = b + 272
	return d
b:
	d = -1
	goto a
O:
	e8 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, e8, 16926694)
	a = m.M
	goto b
aa:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e5+-1) < 3 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16792407
	e6 = *(*int32)(unsafe.Add(a, _consts[9]))
	e7 = Fn4454(m, e6, 16834899, b+32)
	a = m.M
	goto b
c:
	c0 = O + 36
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c1 != 0 {
		O = c0
		c = c1
		goto P
	}
	goto aa
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e3 = *(*int32)(unsafe.Add(a, _consts[9]))
	e4 = Fn4454(m, e3, 16834899, b+16)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	goto c
n:
	if P != 1 {
		goto h
	}
	if C < 0 {
		goto g
	}
	goto h
i:
	if ac < 1 {
		goto ab
	}
	aR = ad
	cV = ac
ac:
	e2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn2578(m, e2)
	a = m.M
	cW = cV + -1
	if cW != 0 {
		aR = aR + 4
		cV = cW
		goto ac
	}
ab:
	Fn2578(m, ad)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto b
	}
	cY = -1
	cZ = cX + cY
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
	d = cY
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	ac = n
	ad = q
	goto i
f:
	if y < 1 {
		goto ad
	}
	aQ = z
	cQ = y
ae:
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Fn2578(m, e1)
	a = m.M
	cR = cQ + -1
	if cR != 0 {
		aQ = aQ + 4
		cQ = cR
		goto ae
	}
ad:
	Fn2578(m, z)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto b
	}
	cT = -1
	cU = cS + cT
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
	d = cT
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	eZ = *(*int32)(unsafe.Add(a, _consts[9]))
	e0 = Fn4454(m, eZ, 16834899, b+208)
	a = m.M
	y = cP
	z = aP
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	eX = *(*int32)(unsafe.Add(a, _consts[10]))
	eY = Fn4454(m, eX, 16834950, b+224)
	a = m.M
	y = cO
	z = aO
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aN
	y = cN
	z = aN
	goto f
s:
	Fn2582(m, cM)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	eU = Fn1228(m, eT)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	y = eW
	z = eV
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cK
	Fn2578(m, cL)
	a = m.M
	cM = cI
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cH
	cM = cF
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	goto c
R:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R == 0 {
		T = av
		U = R
		goto j
	}
	if R != av&255 {
		T = av
		U = R
		goto j
	}
	aw = c + 1
	ax = 16810249
af:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if S == 0 {
		T = ay
		U = S
		goto j
	}
	bU = 1
	if S == ay&255 {
		aw = aw + bU
		ax = ax + bU
		goto af
	}
	T = ay
	U = S
j:
	if U-T&255 != 0 {
		goto ag
	}
	bV = b + 264
	F = Fn3310(m, c)
	a = m.M
	if F != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bY = -1
ai:
	if bY < 0 {
		goto aj
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if g != 0 {
		goto ak
	}
aj:
	bZ = -1
	b0 = 0
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = *(*int32)(unsafe.Add(a, uint32(el+88)))
	if b1 == b0 {
		b2 = b0
		goto al
	}
	em = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	b2 = em
al:
	if b2 != 0 {
		d = bZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	eo = Fn4454(m, en, 16834735, b+144)
	a = m.M
	d = bZ
	goto a
T:
	d8 = m.G0
	i = d8 - 48
	m.G0 = i
	d9 = Fn2030(m, l1, c, i+32)
	a = m.M
	if d9 < 0 {
		goto am
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if l != 0 {
		goto an
	}
am:
	bL = -1
	ea = Fn4469(m)
	a = m.M
	if ea != 0 {
		p = bL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	eb = *(*int32)(unsafe.Add(a, _consts[9]))
	ec = Fn4454(m, eb, 16834735, i)
	a = m.M
	p = bL
d:
	m.G0 = i + 48
	if -1 < p {
		goto c
	}
	d = -1
	goto a
S:
	bB = -1
	dT = m.G0
	h = dT - 48
	m.G0 = h
	dU = Fn2030(m, l1, c, h+32)
	a = m.M
	if dU < 0 {
		goto ao
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if k != 0 {
		goto ap
	}
ao:
	bC = -1
	dV = Fn4469(m)
	a = m.M
	if dV != 0 {
		o = bC
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	dW = *(*int32)(unsafe.Add(a, _consts[9]))
	dX = Fn4454(m, dW, 16834735, h)
	a = m.M
	o = bC
e:
	m.G0 = h + 48
	if o < 0 {
		d = bB
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d5 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	d6 = *(*int32)(unsafe.Add(a, _consts[9]))
	d7 = Fn4454(m, d6, 16834899, b+128)
	a = m.M
	d = bB
	goto a
Q:
	bc = b + 264
	D = Fn3310(m, c)
	a = m.M
	if D != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bf = -1
ar:
	if bf < 0 {
		goto as
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if j != 0 {
		goto at
	}
as:
	bg = -1
	bh = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*int32)(unsafe.Add(a, uint32(du+88)))
	if bi == bh {
		bj = bh
		goto au
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bj = dv
au:
	if bj != 0 {
		d = bg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	dw = *(*int32)(unsafe.Add(a, _consts[9]))
	dx = Fn4454(m, dw, 16834735, b+80)
	a = m.M
	d = bg
	goto a
Y:
	db = m.G0
	Q = db - 16
	m.G0 = Q
	dc = Fn1789(m, B, Q+12)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if dd == 0 {
		C = dc
		goto av
	}
	de = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, de, 16788227)
	a = m.M
	C = -1
av:
	m.G0 = Q + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto w
	}
	Fn2323(m, B)
	a = m.M
w:
	if C != -1 {
		goto aw
	}
	a2 = 0
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*int32)(unsafe.Add(a, uint32(df+88)))
	if a3 == a2 {
		a4 = a2
		goto ax
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = dg
ax:
	if a4 == 0 {
		goto ay
	}
	a5 = 0
	dh = *(*int32)(unsafe.Add(a, _consts[10]))
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*int32)(unsafe.Add(a, uint32(di+88)))
	if a6 == a5 {
		a7 = a5
		goto az
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	a7 = dj
az:
	dk = Fn4470(m, a7, dh)
	a = m.M
	if dk == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dl = *(*int32)(unsafe.Add(a, _consts[10]))
	dm = Fn4454(m, dl, 16834950, b+64)
	a = m.M
	goto b
V:
	c6 = Fn1954(m, l1, A, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto x
	}
	Fn2323(m, A)
	a = m.M
x:
	aV = c6
	goto W
aw:
	if P != 3 {
		goto n
	}
	if -1 < C {
		goto h
	}
	goto g
ay:
	if P == 3 {
		goto g
	}
	goto n
aA:
	a8 = -1
	a9 = 0
	dn = *(*int32)(unsafe.Add(a, _consts[2]))
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*int32)(unsafe.Add(a, uint32(do+88)))
	if ba == a9 {
		bb = a9
		goto aB
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = dp
aB:
	dq = Fn4470(m, bb, dn)
	a = m.M
	if dq == 0 {
		d = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	ds = Fn4454(m, dr, 16834899, b+48)
	a = m.M
	d = a8
	goto a
at:
	if j != 0 {
		goto aC
	}
	Fn4503(m, 16937622, 763)
	a = m.M
k:
	ah = -1
y:
	ai = ah
aD:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto z
	}
	Fn2323(m, j)
	a = m.M
z:
	if ai != -1 {
		goto v
	}
	br = 0
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*int32)(unsafe.Add(a, uint32(dF+88)))
	if bs == br {
		bt = br
		goto aE
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = dG
aE:
	if bt == 0 {
		goto v
	}
	bu = 0
	dH = *(*int32)(unsafe.Add(a, _consts[10]))
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(dI+88)))
	if bv == bu {
		bw = bu
		goto aF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = dJ
aF:
	dK = Fn4470(m, bw, dH)
	a = m.M
	if dK == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dL = *(*int32)(unsafe.Add(a, _consts[10]))
	dM = Fn4454(m, dL, 16834950, b+112)
	a = m.M
	goto b
aq:
	dt = Fn1954(m, l1, D, bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto A
	}
	Fn2323(m, D)
	a = m.M
A:
	bf = dt
	goto ar
aC:
	dy = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+87))))
	if dz&1 == 0 {
		dA = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, dA, 16928100)
		a = m.M
		goto k
	}
	bk = 8
	E = *(*int32)(unsafe.Add(a, uint32(j+bk)))
	if !(uint32(bk) < uint32(E&-5)) {
		dB = *(*int32)(unsafe.Add(a, uint32(j+12)))
		ai = dB * (1 - E&3)
		goto aD
	}
	if E&3 == 2 {
		dC = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, dC, 16788142)
		a = m.M
		goto k
	}
	ae = int32(uint32(E) >> 3)
	bl = *(*int32)(unsafe.Add(a, uint32(j+ae<<2+8)))
	if uint32(E) < 16 {
		ah = bl
		goto y
	}
	af = ae<<2 + j + 4
	bm = ae + -1
	ag = bl
aH:
	if 3 < uint32(ag) {
		goto aI
	}
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	bn = dD | ag<<30
	bo = bm + -1
	if 0 < bo {
		af = af + -4
		bm = bo
		ag = bn
		goto aH
	}
	ah = bn
	goto y
aI:
	dE = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dE, 16876634)
	a = m.M
	goto k
aG:
	bx = -1
	by = 0
	dN = *(*int32)(unsafe.Add(a, _consts[2]))
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(dO+88)))
	if bz == by {
		bA = by
		goto aJ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	bA = dP
aJ:
	dQ = Fn4470(m, bA, dN)
	a = m.M
	if dQ == 0 {
		d = bx
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	dR = *(*int32)(unsafe.Add(a, _consts[9]))
	dS = Fn4454(m, dR, 16834899, b+96)
	a = m.M
	d = bx
	goto a
ap:
	if k != 19619644 {
		goto aK
	}
	Fn5221(m, h+32, l0, 0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if aj != 0 {
		am = aj
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2578(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	am = aj
B:
	if am == 0 {
		goto aL
	}
	d4 = Fn4493(m)
	a = m.M
C:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		o = -1
		goto e
	}
	ao = -1
	bJ = bI + ao
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		o = ao
		goto e
	}
	bK = ao
aM:
	Fn2323(m, k)
	a = m.M
	o = bK
	goto e
aK:
	dZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+87))))
	if d0&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		d1 = *(*int32)(unsafe.Add(a, _consts[10]))
		d2 = Fn4454(m, d1, 16834950, h+16)
		a = m.M
		goto C
	}
	bD = 0
	ak = Fn3334(m, k, bD)
	a = m.M
	if ak == bD {
		goto C
	}
	Fn5221(m, h+32, l0, 0)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bE != 0 {
		al = bE
		goto D
	}
	bF = Fn2583(m, ak)
	a = m.M
	if bF != 0 {
		goto aN
	}
	al = 1
D:
	Fn2582(m, ak)
	a = m.M
	am = al
	goto B
aN:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2578(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	al = 0
	goto D
aL:
	an = 0
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		o = an
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		o = an
		goto e
	}
	bK = an
	goto aM
an:
	if l != 19619644 {
		goto aO
	}
	Fn5221(m, i+32, l0, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ap != 0 {
		as = ap
		goto E
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2578(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	as = ap
E:
	if as == 0 {
		goto aP
	}
	ej = Fn4493(m)
	a = m.M
F:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		p = -1
		goto d
	}
	au = -1
	bS = bR + au
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		p = au
		goto d
	}
	bT = au
aQ:
	Fn2323(m, l)
	a = m.M
	p = bT
	goto d
aO:
	ee = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee+87))))
	if ef&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
		eg = *(*int32)(unsafe.Add(a, _consts[10]))
		eh = Fn4454(m, eg, 16834950, i+16)
		a = m.M
		goto F
	}
	bM = 0
	aq = Fn3334(m, l, bM)
	a = m.M
	if aq == bM {
		goto F
	}
	Fn5221(m, i+32, l0, 0)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if bN != 0 {
		ar = bN
		goto G
	}
	bO = Fn2583(m, aq)
	a = m.M
	if bO != 0 {
		goto aR
	}
	ar = 1
G:
	Fn2582(m, aq)
	a = m.M
	as = ar
	goto E
aR:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2578(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	ar = 0
	goto G
aP:
	at = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		p = at
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		p = at
		goto d
	}
	bT = at
	goto aQ
ag:
	ch = b + 264
	J = Fn3310(m, c)
	a = m.M
	if J != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ck = -1
aT:
	if ck < 0 {
		goto aU
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if e != 0 {
		goto aV
	}
aU:
	cl = -1
	cm = 0
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*int32)(unsafe.Add(a, uint32(eE+88)))
	if cn == cm {
		co = cm
		goto aW
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	co = eF
aW:
	if co != 0 {
		d = cl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	eG = *(*int32)(unsafe.Add(a, _consts[9]))
	eH = Fn4454(m, eG, 16834735, b+192)
	a = m.M
	d = cl
	goto a
ak:
	ep = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ep == 19611248 {
		goto aX
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto H
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto H
	}
	Fn2323(m, g)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	eq = *(*int32)(unsafe.Add(a, _consts[10]))
	er = Fn4454(m, eq, 16834950, b+176)
	a = m.M
	goto b
ah:
	ek = Fn1954(m, l1, F, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto I
	}
	Fn2323(m, F)
	a = m.M
I:
	bY = ek
	goto ai
aX:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	es = Fn1938(m, g, b+260, b+256, b+252, az)
	a = m.M
	if es != 0 {
		goto aY
	}
	I = 0
	X = az
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = I
	ez = Fn4871(m, f, b+264, 0)
	a = m.M
	if -1 < ez {
		goto a0
	}
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	eB = Fn1228(m, eA)
	a = m.M
	ac = I
	ad = X
	goto i
aY:
	b5 = 0
	n = b5
	V = 4
	q = b5
a1:
	G = *(*int32)(unsafe.Add(a, uint32(b)+256))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if b6 == 19571608 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	b7 = b + 160
	et = m.G0
	v = et - 48
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b7
	b8 = v + 12
	Fn3245(m, b8)
	a = m.M
	eu = Fn3325(m, b8, 16956816, b7)
	a = m.M
	if -1 < eu {
		goto a3
	}
	Fn3249(m, v+12)
	a = m.M
	aA = 0
a4:
	m.G0 = v + 48
	if aA != 0 {
		w = aA
		goto l
	}
	goto o
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	I = cc
	X = H
	goto aZ
l:
	W = Fn3334(m, w, 0)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto J
	}
	Fn2323(m, w)
	a = m.M
J:
	if W == 0 {
		goto o
	}
	if n == 2147483647 {
		goto K
	}
	aB = Fn2583(m, W)
	a = m.M
	if aB == 0 {
		goto K
	}
	H = Fn2577(m, q, V)
	a = m.M
	if H != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	Fn2578(m, aB)
	a = m.M
a7:
	Fn2582(m, W)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	ex = Fn1228(m, ew)
	a = m.M
	ac = n
	ad = q
	goto i
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		w = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b9 + 1
	w = G
	goto l
a3:
	ev = Fn3264(m, v+12)
	a = m.M
	aA = ev
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(H+V+-4))) = aB
	Fn2582(m, W)
	a = m.M
	cc = n + 1
	ey = Fn1938(m, g, b+260, b+256, b+252, 0)
	a = m.M
	if ey != 0 {
		n = cc
		V = V + 4
		q = H
		goto a1
	}
	goto a5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	goto a7
a0:
	if I < 1 {
		goto a8
	}
	aC = X
	cd = I
a9:
	eC = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn2578(m, eC)
	a = m.M
	ce = cd + -1
	if ce != 0 {
		aC = aC + 4
		cd = ce
		goto a9
	}
a8:
	Fn2578(m, X)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
	goto c
aV:
	cp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if cp == 19608672 {
		goto ba
	}
	if cp == 19637168 {
		goto bb
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto L
	}
	Fn2323(m, e)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	eI = *(*int32)(unsafe.Add(a, _consts[10]))
	eJ = Fn4454(m, eI, 16834950, b+240)
	a = m.M
	goto b
aS:
	eD = Fn1954(m, l1, J, ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto M
	}
	Fn2323(m, J)
	a = m.M
M:
	ck = eD
	goto aT
m:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x
	eP = Fn4871(m, f, b+264, 0)
	a = m.M
	if -1 < eP {
		goto bc
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = Fn1228(m, eQ)
	a = m.M
	y = x
	z = N
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aL
	x = cA
	N = aL
	goto m
bd:
	aI = 0
	aa = aI
	t = aI
	u = aI
be:
	aJ = *(*int32)(unsafe.Add(a, uint32(e+16+aa)))
	if aJ == 19619644 {
		cP = t
		aP = u
		goto p
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN+87))))
	if eO&16 == 0 {
		cO = t
		aO = u
		goto q
	}
	cx = 0
	L = Fn3334(m, aJ, cx)
	a = m.M
	if L == cx {
		cN = t
		aN = u
		goto r
	}
	aK = Fn2583(m, L)
	a = m.M
	if aK == 0 {
		cF = L
		cG = t
		cH = u
		goto u
	}
	cy = aa + 4
	ab = Fn2577(m, u, cy)
	a = m.M
	if ab == 0 {
		cI = L
		cJ = t
		cK = u
		cL = aK
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab+aa))) = aK
	Fn2582(m, L)
	a = m.M
	cz = t + 1
	if aE != cz {
		aa = cy
		t = cz
		u = ab
		goto be
	}
	cA = aE
	aL = ab
	goto N
bf:
	aF = 0
	Y = aF
	r = aF
	s = aF
bg:
	eK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(eK+Y)))
	if aG == 19619644 {
		cP = r
		aP = s
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL+87))))
	if eM&16 == 0 {
		cO = r
		aO = s
		goto q
	}
	cu = 0
	K = Fn3334(m, aG, cu)
	a = m.M
	if K == cu {
		cN = r
		aN = s
		goto r
	}
	aH = Fn2583(m, K)
	a = m.M
	if aH == 0 {
		cF = K
		cG = r
		cH = s
		goto u
	}
	cv = Y + 4
	Z = Fn2577(m, s, cv)
	a = m.M
	if Z == 0 {
		cI = K
		cJ = r
		cK = s
		cL = aH
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Z+Y))) = aH
	Fn2582(m, K)
	a = m.M
	cw = r + 1
	if aD != cw {
		Y = cv
		r = cw
		s = Z
		goto bg
	}
	cA = aD
	aL = Z
	goto N
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 1 <= aE {
		goto bd
	}
	ct = 0
	x = ct
	N = ct
	goto m
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	cs = 0
	aD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cs < aD {
		goto bf
	}
	x = 0
	N = cs
	goto m
bc:
	if x < 1 {
		goto bh
	}
	aM = N
	cB = x
bi:
	eS = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn2578(m, eS)
	a = m.M
	cC = cB + -1
	if cC != 0 {
		aM = aM + 4
		cB = cC
		goto bi
	}
bh:
	Fn2578(m, N)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
	goto c
}
func Fn5734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ey, b, r, C, bp, bq, ez, eA, eB, br, eC, eD, eE, bs, eF, bt int32
	var eG, O, bu, bv, aR, bw, eH, bx, eI, by, eJ, bz, eK, bA, eL, bB int32
	var eM, aS, bC, P, eN, bD, bE, d, bF, eO, eP, Q, ae, bG, eQ, eR int32
	var eS, t, eT, eU, eV, eW, eX, eY, eZ, af, bH, bI, u, bJ, e0, bK int32
	var ag, bL, bM, e1, D, e2, e3, e4, e5, bN, e6, e7, e8, e9, fa, fb int32
	var v, bO, fc, bP, ah, bQ, bR, aT, fd, bS, i, fe, ai, ff, aj, fg int32
	var bT, ak, fh, aU, E, bU, bV, bW, bX, aV, bY, bZ, b0, aW, b1, b2 int32
	var fi, R, b3, b4, b5, fj, b6, al, fk, fl, fm, fn, fo, fp, fq, fr int32
	var b7, fs, aX, b8, ft, b9, am, ca, cb, an, aY, fu, fv, fw, fx, fy int32
	var aZ, w, ao, a0, fz, fA, fB, fC, fD, fE, fF, x, cc, fG, cd, ap int32
	var ce, cf, fH, fI, fJ, F, fK, fL, fM, fN, cg, fO, fP, fQ, fR, fS int32
	var fT, j, G, ch, ci, cj, n, fU, ck, cl, fV, aq, fW, ar, fX, as int32
	var fY, a1, H, cm, cn, co, cp, a2, cq, cr, cs, a3, ct, cu, fZ, S int32
	var cv, cw, f0, f1, a4, f2, cx, cy, f3, T, f4, f5, f6, f7, f8, f9 int32
	var ga, a5, cz, gb, cA, at, cB, cC, cD, au, cE, cF, p, av, cG, cH int32
	var I, cI, cJ, cK, a6, cL, f, a7, cM, cN, cO, cP, aw, gc, J, U int32
	var e, V, gd, ge, cQ, cR, cS, gf, a8, cT, gg, gh, a9, gi, gj, gk int32
	var cU, gl, cV, gm, gn, ax, y, cW, gp, cX, ay, cY, cZ, c0, gq, az int32
	var ba, c1, c2, c3, c4, c5, c6, gr, gs, W, aA, c7, gt, gu, gv, z int32
	var gw, gx, gy, gz, gA, gB, gC, aB, c8, c9, k, da, db, dc, gD, dd int32
	var aC, de, df, aD, dg, dh, bb, di, dj, dk, gE, dl, aE, dm, dn, do int32
	var dp, X, dq, dr, ds, bc, dt, du, gF, dv, aF, dw, dx, c, dy, aG int32
	var dz, dA, dB, gG, dC, aH, dD, dE, dF, dG, bd, gH, gI, dH, be, dI int32
	var dJ, bf, dK, gJ, aI, l, Y, gK, dL, dM, aJ, bg, gL, dN, dO, aK int32
	var bh, gM, dP, dQ, A, h, aL, gN, bi, gO, gP, dR, Z, aM, gQ, dS int32
	var dT, dU, dV, dW, K, dX, dY, gR, dZ, d0, d1, gS, d2, gT, aN, q int32
	var d3, d4, d5, gU, d6, aO, d7, d8, d9, aP, o, gV, gW, aa, gX, ea int32
	var gY, eb, ab, bj, ec, ed, L, ee, gZ, bk, s, ac, ef, eg, eh, aQ int32
	var ei, ej, ek, el, bl, em, en, B, bm, eo, g0, ep, ad, bn, eq, er int32
	var N, es, et, eu, ev, bo, ew, g int32
	var g1, g2, g3, ex, g4 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = eY, fo, fU, f2, f9, gd, ge, gf, gi, gk, gB, gV
	ey = m.G0
	b = ey - 4176
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	C = r & 32
	bp = int32(uint32(r)>>2) & 7
	switch bp + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	if C == 0 {
		goto an
	}
	if r&64 != 0 {
		goto ao
	}
	bs = 28
ap:
	bt = l1 + bs
aq:
	eG = *(*int32)(unsafe.Add(a, uint32(bt)))
	O = eG
q:
	if O != 60 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bu < 1 {
		goto K
	}
	bv = -1
	aR = bu + bv
	switch bp + bv {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	if C == 0 {
		goto at
	}
	if r&64 != 0 {
		goto au
	}
	bA = 28
av:
	bB = l1 + bA
aw:
	eM = *(*int32)(unsafe.Add(a, uint32(bB+aR<<2)))
	aS = eM
L:
	if aS == 62 {
		goto b
	}
K:
	bC = -1
	P = Fn3310(m, 16851754)
	a = m.M
	if P != 0 {
		goto ax
	}
	d = 0
ay:
	if d == 0 {
		g = bC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16938474
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	bF = b + 32
	eO = 0
	eP = m.G0
	Q = eP - 16
	m.G0 = Q
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == eO {
		goto az
	}
	t = Fn2349(m, d, 19718028)
	a = m.M
	if t != 0 {
		goto aA
	}
	u = 0
g:
	m.G0 = Q + 16
	if u != 0 {
		f = u
		goto M
	}
	bJ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = e0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ
	if ag == bJ {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	if bM != 0 {
		goto v
	}
	Fn2323(m, ag)
	a = m.M
v:
	e1 = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	if e2 == e1 {
		goto aB
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	e5 = Fn3356(m, l1, e3, e4)
	a = m.M
	v = e5
N:
	if v != 0 {
		goto aC
	}
	bO = 0
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = fc + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO
	if ah == bO {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bR
	if bR != 0 {
		goto r
	}
	Fn2323(m, ah)
	a = m.M
r:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		g = bC
		goto a
	}
	a6 = -1
	cL = cK + a6
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		g = a6
		goto a
	}
	Fn2323(m, d)
	a = m.M
	g = a6
a:
	m.G0 = b + 4176
	return g
w:
	ev = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ev {
		g = bd
		goto a
	}
	bo = -1
	ew = ev + bo
	*(*int32)(unsafe.Add(a, uint32(o))) = ew
	if ew != 0 {
		g = bo
		goto a
	}
	Fn2323(m, o)
	a = m.M
	g = bo
	goto a
b:
	g = 0
	goto a
am:
	if C == 0 {
		goto aD
	}
	if r&64 != 0 {
		goto aE
	}
	br = 28
aF:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(l1+br))))
	O = eC
	goto q
al:
	if C == 0 {
		goto aG
	}
	if r&64 != 0 {
		goto aH
	}
	bq = 28
aI:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bq))))
	O = ez
	goto q
aG:
	eA = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	O = eB
	goto q
aH:
	bq = 20
	goto aI
aD:
	eD = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	O = eE
	goto q
aE:
	br = 20
	goto aF
an:
	eF = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bt = eF
	goto aq
ao:
	bs = 20
	goto ap
as:
	if C == 0 {
		goto aJ
	}
	if r&64 != 0 {
		goto aK
	}
	by = 28
aL:
	bz = l1 + by
aM:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(bz+aR<<1))))
	aS = eK
	goto L
ar:
	if C == 0 {
		goto aN
	}
	if r&64 != 0 {
		goto aO
	}
	bw = 28
aP:
	bx = l1 + bw
aQ:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bx+aR))))
	aS = eI
	goto L
aN:
	eH = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bx = eH
	goto aQ
aO:
	bw = 20
	goto aP
aJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bz = eJ
	goto aM
aK:
	by = 20
	goto aL
at:
	eL = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bB = eL
	goto aw
au:
	bA = 20
	goto av
ax:
	eN = Fn4799(m, P)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto O
	}
	Fn2323(m, P)
	a = m.M
O:
	d = eN
	goto ay
M:
	a7 = Fn1425(m, f)
	a = m.M
	if -1 < a7 {
		goto aR
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto P
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto P
	}
	Fn2323(m, d)
	a = m.M
P:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
	goto b
az:
	bG = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if bG == 0 {
		goto aS
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	if eQ != 0 {
		u = 0
		goto g
	}
aS:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4466(m, ae, eS, 16896653)
	a = m.M
	u = eR
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bF
	eT = Fn2373(m, t)
	a = m.M
	if eT != 0 {
		goto aT
	}
	eU = *(*int32)(unsafe.Add(a, uint32(t+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+12)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[10]))
	eY = Fn4459(m, ae, eX, 16904163, Q)
	a = m.M
	af = eW
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		u = af
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		u = af
		goto g
	}
	Fn2323(m, t)
	a = m.M
	u = af
	goto g
aT:
	eZ = Fn910(m, ae, t, 16823176, bF)
	a = m.M
	af = eZ
	goto aU
aC:
	aT = v + 16
	fd = Fn9540(m, aT)
	a = m.M
	bS = Fn9531(m, aT, 47, fd+1)
	a = m.M
	if bS != 0 {
		goto aV
	}
	i = aT
aW:
	if i&3 == 0 {
		E = i
		goto h
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fe != 0 {
		goto aX
	}
	b3 = i - i
aY:
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = 19718580
	fj = m.G0
	b6 = 16
	al = fj - b6
	m.G0 = al
	fk = *(*int32)(unsafe.Add(a, _consts[123]))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk+87))))
	if fl&b6 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[10]))
	fo = Fn4454(m, fn, 17030080, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = fm
	aX = -1
Q:
	m.G0 = al + 16
	if -1 < aX {
		goto a0
	}
	b8 = 0
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = ft + 88
	am = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8
	if am == b8 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cb
	if cb != 0 {
		goto x
	}
	Fn2323(m, am)
	a = m.M
x:
	p = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if av == 0 {
		I = p
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cG {
		I = p
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cH
	if cH != 0 {
		I = p
		goto s
	}
	Fn2323(m, av)
	a = m.M
	I = p
s:
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto R
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto R
	}
	Fn2323(m, v)
	a = m.M
R:
	if I != 0 {
		f = I
		goto M
	}
	goto r
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[125])))
	if bN != 0 {
		e6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
		e7 = Fn3357(m, l1, bN, e6)
		a = m.M
		v = e7
		goto N
	}
	e8 = Fn5310(m, D)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+76)))
	fa = Fn3358(m, e9)
	a = m.M
	fb = Fn3354(m, l1, fa, 0)
	a = m.M
	v = fb
	goto N
aV:
	i = bS + 1
	goto aW
j:
	b3 = R - i
	goto aY
h:
	bU = E + -5
	bV = E + -4
a1:
	bW = 4
	bX = bU + bW
	aV = bV + bW
	bY = *(*int32)(unsafe.Add(a, uint32(aV)))
	bZ = -2139062144
	if (16843008-bY|bY)&bZ == bZ {
		bU = bX
		bV = aV
		goto a1
	}
	b0 = bX
	aW = aV
a2:
	b1 = 1
	b2 = b0 + b1
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if fi != 0 {
		b0 = b2
		aW = aW + b1
		goto a2
	}
	R = b2
	goto j
aX:
	ai = i + 1
	if ai&3 == 0 {
		E = ai
		goto h
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if ff == 0 {
		R = ai
		goto j
	}
	aj = i + 2
	if aj&3 == 0 {
		E = aj
		goto h
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if fg == 0 {
		R = aj
		goto j
	}
	bT = 3
	ak = i + bT
	if ak&bT == 0 {
		E = ak
		goto h
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fh == 0 {
		R = ak
		goto j
	}
	aU = i + 4
	if aU&3 != 0 {
		R = aU
		goto j
	}
	E = aU
	goto h
a0:
	an = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if an == 0 {
		I = 0
		goto s
	}
	aY = 0
	fu = *(*int32)(unsafe.Add(a, uint32(an+4)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+87))))
	if fv&2 == aY {
		p = aY
		goto i
	}
	fw = *(*int32)(unsafe.Add(a, uint32(an+4)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+87))))
	if fx&2 != 0 {
		goto a3
	}
	Fn4503(m, 16937432, 333)
	a = m.M
	aZ = -1
a4:
	w = Fn2349(m, d, 19718028)
	a = m.M
	if w == 0 {
		p = aY
		goto i
	}
	if aZ < 1 {
		goto k
	}
	ao = 0
a5:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	fz = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz+87))))
	if fA&2 != 0 {
		goto a6
	}
	Fn4503(m, 16937432, 415)
	a = m.M
	x = 0
S:
	if x != 0 {
		goto a7
	}
	cc = 0
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = fG + 88
	ap = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	if ap == cc {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cf
	if cf != 0 {
		goto k
	}
	Fn2323(m, ap)
	a = m.M
k:
	au = 0
a8:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		p = au
		goto i
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		p = au
		goto i
	}
	Fn2323(m, w)
	a = m.M
	p = au
	goto i
aZ:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[1]))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(fr+3840)))
	if b7 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 0
		aX = fp
		goto Q
	}
	fs = Fn1954(m, b7, b5, b+4160)
	a = m.M
	aX = fs
	goto Q
a3:
	fy = *(*int32)(unsafe.Add(a, uint32(an+8)))
	aZ = fy
	goto a4
a7:
	fH = *(*int32)(unsafe.Add(a, uint32(x+4)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH+87))))
	if fI&16 == 0 {
		goto l
	}
	fJ = 0
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	if fK == fJ {
		goto a9
	}
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	fM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
	fN = Fn3356(m, x, fL, fM)
	a = m.M
	j = fN
T:
	if j == 0 {
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ch = G + 1
	if ch+b3 < 4096 {
		goto ba
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto l
	}
	Fn2323(m, j)
	a = m.M
l:
	cD = ao + 1
	if aZ != cD {
		ao = cD
		goto a5
	}
	goto k
a6:
	fB = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if !(uint32(ao) < uint32(fB)) {
		fC = 0
		fD = *(*int32)(unsafe.Add(a, _consts[112]))
		Fn4462(m, fD, 19697728)
		a = m.M
		x = fC
		goto S
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+ao<<2)))
	x = fF
	goto S
U:
	cz = 0
	gb = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = gb + 88
	at = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz
	if at == cz {
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cB {
		goto y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cC
	if cC != 0 {
		goto y
	}
	Fn2323(m, at)
	a = m.M
y:
	goto l
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[125])))
	if cg != 0 {
		fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
		fP = Fn3357(m, x, cg, fO)
		a = m.M
		j = fP
		goto T
	}
	fQ = Fn5310(m, F)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+76)))
	fS = Fn3358(m, fR)
	a = m.M
	fT = Fn3354(m, x, fS, 0)
	a = m.M
	j = fT
	goto T
ba:
	n = b + 48
	fU = Fn9535(m, n, j+16)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto V
	}
	Fn2323(m, j)
	a = m.M
V:
	if n&3 == 0 {
		H = n
		goto m
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if fV != 0 {
		goto bb
	}
	cv = n - n
bc:
	if cv != G {
		goto l
	}
	if G < 1 {
		a4 = G
		goto W
	}
	cw = n + G
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cw+-1))))
	if f0 == 47 {
		a4 = G
		goto W
	}
	f1 = 47
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(f1)
	a4 = ch
W:
	f2 = Fn9535(m, n+a4, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16938474
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	cx = 16
	cy = b + cx
	f3 = m.G0
	T = f3 - cx
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cy
	f4 = Fn2373(m, w)
	a = m.M
	if f4 != 0 {
		goto bd
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+12)))
	*(*int32)(unsafe.Add(a, uint32(T))) = f6
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[10]))
	f9 = Fn4459(m, b4, f8, 16904163, T)
	a = m.M
	a5 = f7
be:
	m.G0 = T + 16
	if a5 != 0 {
		au = a5
		goto a8
	}
	goto U
n:
	cv = S - n
	goto bc
m:
	cm = H + -5
	cn = H + -4
bf:
	co = 4
	cp = cm + co
	a2 = cn + co
	cq = *(*int32)(unsafe.Add(a, uint32(a2)))
	cr = -2139062144
	if (16843008-cq|cq)&cr == cr {
		cm = cp
		cn = a2
		goto bf
	}
	cs = cp
	a3 = a2
bg:
	ct = 1
	cu = cs + ct
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fZ != 0 {
		cs = cu
		a3 = a3 + ct
		goto bg
	}
	S = cu
	goto n
bb:
	aq = b + 49
	if aq&3 == 0 {
		H = aq
		goto m
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fW == 0 {
		S = aq
		goto n
	}
	ar = b + 50
	if ar&3 == 0 {
		H = ar
		goto m
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fX == 0 {
		S = ar
		goto n
	}
	as = b + 51
	if as&3 == 0 {
		H = as
		goto m
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fY == 0 {
		S = as
		goto n
	}
	a1 = b + 52
	if a1&3 != 0 {
		S = a1
		goto n
	}
	H = a1
	goto m
bd:
	ga = Fn910(m, b4, w, 16807334, cy)
	a = m.M
	a5 = ga
	goto be
aR:
	aw = 0
	gc = m.G0
	J = gc - 48
	m.G0 = J
	g1 = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(J))) = g2
	U = Fn9484(m, a7, 16848548, J)
	a = m.M
	if U == aw {
		y = aw
		goto X
	}
	e = Fn460(m)
	a = m.M
	if e == 0 {
		goto bh
	}
	V = Fn2579(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto bi
	}
	Fn461(m, e)
	a = m.M
	gd = Fn4493(m)
	a = m.M
bh:
	ge = Fn9472(m, U)
	a = m.M
	y = aw
X:
	m.G0 = J + 48
	if y != 0 {
		goto t
	}
	cW = 0
	gp = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = gp + 88
	ay = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW
	if ay == cW {
		goto t
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cY {
		goto t
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cZ
	if cZ != 0 {
		goto t
	}
	Fn2323(m, ay)
	a = m.M
t:
	c0 = 0
	gq = m.G0
	az = gq - 16
	m.G0 = az
	ba = Fn9210(m, a7, 0, c0, az+8)
	a = m.M
	if ba == c0 {
		goto bj
	}
	if ba == 76 {
		goto bk
	}
	c1 = ba
bl:
	*(*int32)(unsafe.Add(a, _consts[101])) = c1
	ex = -1
bm:
	m.G0 = az + 16
	if ex != -1 {
		goto bn
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto Y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	if c3 != 0 {
		goto Y
	}
	Fn2323(m, d)
	a = m.M
Y:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto Z
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto Z
	}
	Fn2323(m, f)
	a = m.M
Z:
	Fn2582(m, y)
	a = m.M
	goto b
bi:
	cQ = 36
	*(*int32)(unsafe.Add(a, uint32(e+2748))) = cQ
	*(*int64)(unsafe.Add(a, uint32(e+456))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+cQ))) = U
	*(*int32)(unsafe.Add(a, uint32(e+24))) = V + 1024
	*(*int32)(unsafe.Add(a, uint32(e+4))) = V
	*(*int32)(unsafe.Add(a, uint32(e+8))) = V
	if l1 == 0 {
		goto bo
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cR + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(e+2284))) = l1
bq:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(e+2752))) = a8
	cT = e + 464
	gg = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1 < gg {
		goto aa
	}
br:
	gh = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if gh != 10 {
		goto aa
	}
	a9 = J + 16
	Fn463(m, a9)
	a = m.M
	gi = Fn451(m, e, a9)
	a = m.M
	Fn462(m, a9)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if gj < 2 {
		goto br
	}
aa:
	gk = Fn9472(m, U)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(e+2700)))
	if cU == 0 {
		ax = a8
		goto z
	}
	gl = Fn9540(m, cU)
	a = m.M
	cV = Fn2579(m, gl+1)
	a = m.M
	if cV == 0 {
		ax = a8
		goto z
	}
	gm = *(*int32)(unsafe.Add(a, uint32(e+2700)))
	gn = Fn9536(m, cV, gm)
	a = m.M
	ax = gn
z:
	Fn461(m, e)
	a = m.M
	y = ax
	goto X
bo:
	cS = Fn3310(m, 16979106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+2284))) = cS
	if cS != 0 {
		goto bq
	}
	gf = Fn9472(m, U)
	a = m.M
	ax = aw
	goto z
bn:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if y != 0 {
		goto bs
	}
	c6 = 16980459
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	gr = 0
	gs = m.G0
	W = gs - 16
	m.G0 = W
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == gr {
		goto bu
	}
	z = Fn2349(m, d, 19698548)
	a = m.M
	if z != 0 {
		goto bv
	}
	k = 0
o:
	m.G0 = W + 16
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto ab
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto ab
	}
	Fn2323(m, d)
	a = m.M
ab:
	Fn2582(m, y)
	a = m.M
	if k != 0 {
		goto bw
	}
	dc = 0
	gD = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = gD + 88
	aC = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc
	if aC == dc {
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < de {
		goto A
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = df
	if df != 0 {
		goto A
	}
	Fn2323(m, aC)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = f
	aD = Fn920(m, 19708336, b+4160, -2147483647, 0)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto ac
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto ac
	}
	Fn2323(m, f)
	a = m.M
ac:
	if aD == 0 {
		goto bx
	}
	bb = 0
	di = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < di {
		g = bb
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dj
	if dj != 0 {
		g = bb
		goto a
	}
	Fn2323(m, aD)
	a = m.M
	g = bb
	goto a
bj:
	g3 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	ex = g3
	goto bm
bk:
	c1 = 70
	goto bl
bs:
	c6 = y
	goto bt
bu:
	c7 = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if c7 == 0 {
		goto by
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	if gt != 0 {
		k = 0
		goto o
	}
by:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4466(m, aA, gv, 16896653)
	a = m.M
	k = gu
	goto o
bv:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b
	gw = Fn2373(m, z)
	a = m.M
	if gw != 0 {
		goto bz
	}
	gx = *(*int32)(unsafe.Add(a, uint32(z+4)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+12)))
	*(*int32)(unsafe.Add(a, uint32(W))) = gy
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[10]))
	gB = Fn4459(m, aA, gA, 16904163, W)
	a = m.M
	aB = gz
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		k = aB
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		k = aB
		goto o
	}
	Fn2323(m, z)
	a = m.M
	k = aB
	goto o
bz:
	gC = Fn910(m, aA, z, 16823176, b)
	a = m.M
	aB = gC
	goto bA
bw:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto ad
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto ad
	}
	Fn2323(m, f)
	a = m.M
ad:
	if l2 < 1 {
		c = 0
		goto B
	}
	X = 0
	dq = l2
bB:
	if X == 0 {
		goto C
	}
	dr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dr {
		goto C
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ds
	if ds != 0 {
		goto C
	}
	Fn2323(m, X)
	a = m.M
C:
	bc = Fn1422(m, k, -1)
	a = m.M
	if bc == 0 {
		goto bC
	}
	dt = dq + -1
	if dt == 0 {
		c = bc
		goto B
	}
	X = bc
	dq = dt
	goto bB
bx:
	dk = 0
	gE = *(*int32)(unsafe.Add(a, _consts[1]))
	dl = gE + 88
	aE = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk
	if aE == dk {
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dn
	if dn != 0 {
		goto D
	}
	Fn2323(m, aE)
	a = m.M
D:
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = k
	dy = 0
	aG = Fn920(m, 19708336, b+4160, -2147483647, dy)
	a = m.M
	if aG == dy {
		goto bD
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		goto E
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA
	if dA != 0 {
		goto E
	}
	Fn2323(m, aG)
	a = m.M
E:
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto ae
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto ae
	}
	Fn2323(m, k)
	a = m.M
ae:
	bd = -1
	if c == 0 {
		g = bd
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH+87))))
	if gI&16 != 0 {
		goto bE
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		g = bd
		goto a
	}
	be = -1
	dI = dH + be
	*(*int32)(unsafe.Add(a, uint32(c))) = dI
	if dI != 0 {
		g = be
		goto a
	}
	Fn2323(m, c)
	a = m.M
	g = be
	goto a
bC:
	du = 0
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	dv = gF + 88
	aF = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = du
	if aF == du {
		goto F
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dw {
		goto F
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dx
	if dx != 0 {
		goto F
	}
	Fn2323(m, aF)
	a = m.M
F:
	c = 0
	goto B
bD:
	dB = 0
	gG = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = gG + 88
	aH = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB
	if aH == dB {
		goto G
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dD {
		goto G
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dE
	if dE != 0 {
		goto G
	}
	Fn2323(m, aH)
	a = m.M
G:
	goto E
bE:
	if l5 == 0 {
		goto bF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
bF:
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bf&32 == 0 {
		goto bH
	}
	if bf&64 != 0 {
		goto bI
	}
	dK = 28
bJ:
	aI = c + dK
bK:
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l < 1 {
		goto af
	}
	switch int32(uint32(bf)>>2)&7 + -1 {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
	aK = 0
	bh = aI
bN:
	gM = *(*int32)(unsafe.Add(a, uint32(bh)))
	dP = gM + -9
	if 23 < uint32(dP) {
		A = aK
		goto d
	}
	if int32(1)<<(uint(dP)%32)&8388617 == 0 {
		A = aK
		goto d
	}
	dQ = aK + 1
	if l != dQ {
		aK = dQ
		bh = bh + 4
		goto bN
	}
	h = l
H:
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h != 0 {
		goto ag
	}
	if l < aL {
		goto ag
	}
	gN = Fn3457(m, c)
	a = m.M
	q = gN
p:
	if q == 0 {
		goto bO
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		aP = h
		o = q
		goto I
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		aP = h
		o = q
		goto I
	}
	Fn2323(m, c)
	a = m.M
	aP = h
	o = q
I:
	if l4 == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aP - l3
bP:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = gW
	g4 = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = g4
	if l3 < 1 {
		goto bQ
	}
	aa = l3
bR:
	if 9 < uint32(aa) {
		goto bS
	}
	gX = 0
	*(*uint8)(unsafe.Add(a, uint32(b+4160+aa))) = uint8(gX)
bS:
	ea = Fn4469(m)
	a = m.M
	if l0 != 0 {
		goto bT
	}
	if ea != 0 {
		L = -1
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, gY, 16878815)
	a = m.M
	ee = -1
bU:
	if ee <= -1 {
		goto w
	}
	if base.B2i32(aa < 11) == 0 {
		aa = aa + -10
		goto bR
	}
bQ:
	if l0 != 0 {
		goto bV
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, gZ, 16902401)
	a = m.M
	bm = -1
ah:
	if bm < 0 {
		goto w
	}
	eo = Fn4469(m)
	a = m.M
	if l0 != 0 {
		goto bW
	}
	if eo != 0 {
		N = -1
		goto f
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, g0, 16878815)
	a = m.M
	es = -1
bX:
	if es < 0 {
		goto w
	}
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < et {
		goto b
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eu
	if eu != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
	goto b
bH:
	gJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aI = gJ
	goto bK
bI:
	dK = 20
	goto bJ
ai:
	aP = d9
	o = c
	goto I
af:
	d9 = 0
	goto ai
d:
	if A == 0 {
		goto af
	}
	h = A
	goto H
bM:
	aJ = 0
	bg = aI
bY:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	dN = gL + -9
	if 23 < uint32(dN) {
		A = aJ
		goto d
	}
	if int32(1)<<(uint(dN)%32)&8388617 == 0 {
		A = aJ
		goto d
	}
	dO = aJ + 1
	if l != dO {
		aJ = dO
		bg = bg + 2
		goto bY
	}
	h = l
	goto H
bL:
	Y = 0
bZ:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aI+Y))))
	dL = gK + -9
	if 23 < uint32(dL) {
		A = Y
		goto d
	}
	if int32(1)<<(uint(dL)%32)&8388617 == 0 {
		A = Y
		goto d
	}
	dM = Y + 1
	if l != dM {
		Y = dM
		goto bZ
	}
	h = l
	goto H
bO:
	d5 = 0
	gU = *(*int32)(unsafe.Add(a, _consts[1]))
	d6 = gU + 88
	aO = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d5
	if aO == d5 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto J
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8
	if d8 != 0 {
		goto J
	}
	Fn2323(m, aO)
	a = m.M
J:
	d9 = h
	goto ai
ag:
	if h < 0 {
		goto b0
	}
	if l < aL {
		goto b1
	}
	bi = aL
b2:
	if -1 < bi {
		goto b3
	}
b0:
	gO = 0
	gP = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn4467(m, gP, 16906276)
	a = m.M
	q = gO
	goto p
b3:
	dR = 19697544
	if l < h {
		aN = dR
		goto u
	}
	if aL <= h {
		aN = dR
		goto u
	}
	Z = bi - h
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aM&64 == 0 {
		goto b4
	}
	if aM&32 == 0 {
		goto b5
	}
	dS = c + 20
b6:
	dT = dS + h
	if Z != 1 {
		goto b7
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(dT))))
	dV = dU & 255
	if dU < 0 {
		goto b8
	}
	dW = dV*24 + 19724404
b9:
	q = dW
	goto p
b1:
	bi = l
	goto b2
u:
	q = aN
	goto p
b4:
	d0 = c + 28
	d1 = int32(uint32(aM)>>2) & 7
	if aM&32 != 0 {
		d2 = d0
		goto ca
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = gS
ca:
	gT = Fn3316(m, d1, d2+d1*h, Z)
	a = m.M
	aN = gT
	goto u
b5:
	gQ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dS = gQ
	goto b6
b7:
	K = Fn3297(m, Z, 127)
	a = m.M
	if K != 0 {
		goto cb
	}
	q = 0
	goto p
b8:
	dW = dV<<5 + 19723380
	goto b9
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if dX&32 == 0 {
		goto cc
	}
	if dX&64 != 0 {
		goto cd
	}
	dY = 28
ce:
	dZ = K + dY
cf:
	if Z == 0 {
		aN = K
		goto u
	}
	base.MemoryCopy(m, dZ, dT, Z)
	q = K
	goto p
cc:
	gR = *(*int32)(unsafe.Add(a, uint32(K+28)))
	dZ = gR
	goto cf
cd:
	dY = 20
	goto ce
e:
	ee = L
	goto bU
bT:
	eb = -1
	if ea != 0 {
		L = eb
		goto e
	}
	ab = Fn3310(m, b+4160)
	a = m.M
	if ab == 0 {
		L = eb
		goto e
	}
	bj = Fn1423(m, ab, l0, 1)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ec {
		L = bj
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	if ed != 0 {
		L = bj
		goto e
	}
	Fn2323(m, ab)
	a = m.M
	L = bj
	goto e
bV:
	bk = -1
	s = Fn2349(m, l0, 19724252)
	a = m.M
	if s == 0 {
		B = bk
		goto c
	}
	ac = Fn2333(m, o)
	a = m.M
	if ac != 0 {
		goto cg
	}
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ef {
		B = bk
		goto c
	}
	eg = -1
	eh = ef + eg
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		B = eg
		goto c
	}
	Fn2323(m, s)
	a = m.M
	bm = -1
	goto ah
c:
	bm = B
	goto ah
cg:
	aQ = Fn903(m, s, ac)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ei {
		goto aj
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ej
	if ej != 0 {
		goto aj
	}
	Fn2323(m, ac)
	a = m.M
aj:
	ek = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ek {
		goto ak
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	if el != 0 {
		goto ak
	}
	Fn2323(m, s)
	a = m.M
ak:
	if aQ == 0 {
		B = bk
		goto c
	}
	bl = 0
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		B = bl
		goto c
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		B = bl
		goto c
	}
	Fn2323(m, aQ)
	a = m.M
	B = bl
	goto c
f:
	es = N
	goto bX
bW:
	ep = -1
	if eo != 0 {
		N = ep
		goto f
	}
	ad = Fn3310(m, 17038673)
	a = m.M
	if ad == 0 {
		N = ep
		goto f
	}
	bn = Fn1423(m, ad, l0, 1)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eq {
		N = bn
		goto f
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = er
	if er != 0 {
		N = bn
		goto f
	}
	Fn2323(m, ad)
	a = m.M
	N = bn
	goto f
}
func Fn6117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, cG, b, cH, D, aV, cI, cJ, cK, cL, cM, cN, aW, aX, cO, E int32
	var cP, af, cQ, aY, aZ, ag, a0, a1, cR, ah, cS, a2, cT, cU, cV, cW int32
	var r, a3, cX, cY, cZ, s, c0, c1, c2, i, c3, c4, a4, ai, aj, c5 int32
	var l, ak, c6, c7, c8, a5, a6, o, c9, a7, a8, da, a9, db, ba, bb int32
	var dc, bc, bd, be, dd, t, bf, bg, bh, F, G, al, de, am, bi, df int32
	var an, ao, H, ap, aq, bj, bk, bl, ar, bm, dg, bn, as, at, bo, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, bp, dq, c, I, J, bq, br, K int32
	var bs, au, bt, av, bu, aw, bv, ax, bw, ay, bx, az, by, aA, bz, aB int32
	var bA, bB, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, f, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, L, dW, dX, u, aC, bC, dY, dZ, d0, bD, d1, d2, d3, bE int32
	var d4, bF, d5, p, bG, bH, bI, bJ, aD, g, d6, j, d7, d8, d9, ea int32
	var bK, aE, eb, ec, v, aF, bL, ed, ee, ef, bM, eg, eh, ei, bN, ej int32
	var bO, ek, w, N, q, el, x, bP, em, en, eo, ep, O, bQ, bR, bS int32
	var aG, bT, y, h, eq, k, er, es, et, eu, bU, aH, ev, ew, z, aI int32
	var bV, ex, ey, ez, bW, eA, eB, eC, bX, eD, bY, eE, A, P, aJ, Q int32
	var eF, B, bZ, eG, eH, eI, b0, b1, eJ, R, aK, b2, b3, b4, b5, b6 int32
	var b7, b8, eK, eL, eM, eN, eO, eP, eQ, b9, aL, eR, S, aM, ca, eS int32
	var eT, cb, eU, eV, cc, aN, cd, eW, eX, T, ce, aO, cf, eY, eZ, aP int32
	var e0, e1, cg, aQ, e2, e3, U, ch, aR, ci, e4, e5, aS, e6, e7, cj int32
	var aT, C, e8, e9, fa, ck, fb, fc, fd, fe, cl, cm, ff, aU, V, cn int32
	var n, W, co, cp, X, cq, cr, Y, cs, ct, Z, cu, cv, aa, cw, cx int32
	var ab, cy, cz, ac, cA, cB, ad, cC, cD, ae, cE, cF, e int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cW, cY, c2, dc, dR, dU, dX, ea, ec, ep, eu, ew, eI, eM, eV, e1
	_, _, _, _, _ = e7, e8, fa, fc, fe
	d = 0
	cG = m.G0
	b = cG - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b+112))) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b+116))) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b+120))) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b+124))) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b+128))) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 156
	cH = m.G0
	D = cH - 16
	m.G0 = D
	if l1 == d {
		goto h
	}
	aV = 4
	cI = *(*int32)(unsafe.Add(a, uint32(l1+aV)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+87))))
	if cJ&aV == 0 {
		goto h
	}
	if l2 == 0 {
		goto X
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+84)))
	if cL&536870912 == 0 {
		goto h
	}
X:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b + 96
	cM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cN = Fn4610(m, l1+16, cM, l2, 0, 16963312, 19859456, D+12)
	a = m.M
	aW = cN
Y:
	m.G0 = D + 16
	if aW == 0 {
		e = d
		goto b
	}
	aX = 19859136
	cO = m.G0
	E = cO - 16
	m.G0 = E
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if cP&2 == 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if af == 0 {
		goto Z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af+44)))
	if cQ == aX {
		r = af
		goto A
	}
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if aZ < 2 {
		goto z
	}
	ag = aY + 20
	a0 = aZ + -1
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a1+85))))
	if cR&2 == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(a1+448)))
	if ah == 0 {
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	if cS == aX {
		r = ah
		goto A
	}
B:
	a2 = a0 + -1
	if a2 != 0 {
		ag = ag + 4
		a0 = a2
		goto aa
	}
z:
	cT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[10]))
	cW = Fn4454(m, cV, 16899538, E)
	a = m.M
	r = cU
A:
	m.G0 = E + 16
	if r == 0 {
		e = d
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if a3 == 19619052 {
		goto C
	}
	cX = Fn2866(m, a3, 19619052)
	a = m.M
	if cX != 0 {
		goto C
	}
	cY = Fn4492(m)
	a = m.M
	s = 0
ab:
	if s != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16782697
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = Fn4454(m, c1, 16921058, b)
	a = m.M
	e = c0
b:
	m.G0 = b + 176
	return e
h:
	Fn4503(m, 16938006, 1435)
	a = m.M
	aW = 0
	goto Y
ac:
	i = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if i == 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&16 == 0 {
		goto ad
	}
	a4 = 4
	ai = *(*int32)(unsafe.Add(a, uint32(s+a4)))
	aj = b + 172
	c5 = m.G0
	l = c5 - 16
	m.G0 = l
	ak = *(*int32)(unsafe.Add(a, uint32(ai+a4)))
	if ak == 19614240 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if c6&536870912 != 0 {
		goto i
	}
	c7 = Fn2866(m, ak, 19614240)
	a = m.M
	if c7 != 0 {
		goto i
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
D:
	m.G0 = l + 16
	if al != 0 {
		goto ae
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn4467(m, de, 16795804)
	a = m.M
ae:
	am = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	if am != 0 {
		an = am
		goto j
	}
	e = d
	goto b
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = cZ
	goto ab
c:
	bp = 0
	dq = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, l0, bp)
	a = m.M
	if c != 0 {
		goto af
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if I == 0 {
		e = bp
		goto b
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		e = J
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		e = J
		goto b
	}
	Fn2323(m, I)
	a = m.M
	e = J
	goto b
j:
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	H = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ao != H {
		goto ag
	}
	bo = 1
ah:
	if bo == 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dh != 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if di != 0 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dj != 0 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dk != 0 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dl != 0 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dm != 0 {
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dn != 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if do != 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	e = dp
	goto b
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		an = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bi + 1
	df = *(*int32)(unsafe.Add(a, uint32(b)+168))
	an = df
	goto j
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if c8 != 19646544 {
		goto ai
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a5 != -1 {
		be = a5
		goto E
	}
ai:
	a6 = Fn2347(m, i)
	a = m.M
	if a6 != -1 {
		be = a6
		goto E
	}
	o = Fn4477(m)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	if c9 == a7 {
		goto aj
	}
	Fn4456(m, o)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
	goto D
E:
	dd = Fn1934(m, ai, i, be, l+12)
	a = m.M
	if dd != -3 {
		goto ak
	}
	F = 0
	G = -1
l:
	*(*int32)(unsafe.Add(a, uint32(aj))) = F
	al = G
	goto D
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if a8 != 19614240 {
		goto al
	}
	ba = 17017318
	bb = a7
am:
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	dc = Fn4454(m, bb, ba, l)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto k
	}
	Fn2323(m, o)
	a = m.M
	goto k
al:
	da = Fn2866(m, a8, 19614240)
	a = m.M
	if da != 0 {
		goto an
	}
	a9 = 17017359
ao:
	db = *(*int32)(unsafe.Add(a, _consts[10]))
	ba = a9
	bb = db
	goto am
an:
	a9 = 17017318
	goto ao
ak:
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if t == 0 {
		bf = 0
		F = bf
		G = bf
		goto l
	}
	bg = 1
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		F = t
		G = bg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bh + 1
	F = t
	G = bg
	goto l
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(ao+172)))
	if ap != 0 {
		goto ap
	}
	aq = ao
aq:
	if aq != H {
		goto ar
	}
	at = 1
F:
	bo = base.B2i32(at != 0)
	goto ah
m:
	at = as
	goto F
ap:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if bl < 1 {
		as = bk
		goto m
	}
	ar = ap + 16
	bm = bl
as:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dg == H {
		goto at
	}
	bn = bm + -1
	if bn == 0 {
		as = bk
		goto m
	}
	ar = ar + 4
	bm = bn
	goto as
au:
	as = base.B2i32(H == 19638760)
	goto m
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(aq+128)))
	if bj != 0 {
		aq = bj
		goto aq
	}
	goto au
at:
	at = 1
	goto F
af:
	K = c + 28
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bs
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if au == bs {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
G:
	av = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if av == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bu {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bu + 1
H:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aw == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
I:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ax == 0 {
		goto J
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bw {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bw + 1
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ay == 0 {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bx {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bx + 1
K:
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if az == 0 {
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < by {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = by + 1
L:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA == 0 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bz {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
M:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB == 0 {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
N:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bB == 0 {
		goto O
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dr != 0 {
		goto av
	}
	ds = Fn2352(m, bB, 16841303, b+164)
	a = m.M
	if ds < 0 {
		goto a
	}
av:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dt != 0 {
		goto aw
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dv = Fn2352(m, du, 16889805, b+160)
	a = m.M
	if dv < 0 {
		goto a
	}
aw:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dw != 0 {
		goto ax
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dy = Fn2352(m, dx, 16848037, b+156)
	a = m.M
	if dy < 0 {
		goto a
	}
ax:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dz != 0 {
		goto ay
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dB = Fn2352(m, dA, 16837769, b+152)
	a = m.M
	if dB < 0 {
		goto a
	}
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dC != 0 {
		goto az
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dE = Fn2352(m, dD, 16848027, b+148)
	a = m.M
	if dE < 0 {
		goto a
	}
az:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dF != 0 {
		goto aA
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dH = Fn2352(m, dG, 16877079, b+144)
	a = m.M
	if dH < 0 {
		goto a
	}
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dI != 0 {
		goto aB
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dK = Fn2352(m, dJ, 16913414, b+140)
	a = m.M
	if dK < 0 {
		goto a
	}
aB:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dL != 0 {
		goto O
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dN = Fn2352(m, dM, 16795051, b+136)
	a = m.M
	if dN < 0 {
		goto a
	}
O:
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if f != 0 {
		goto aC
	}
	p = 44
d:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	bG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bG != 0 {
		goto aD
	}
	bI = 1
aE:
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(bI)
	bJ = 16848037
	aD = c + 24
	g = *(*int32)(unsafe.Add(a, uint32(b)+156))
	d6 = m.G0
	j = d6 - 32
	m.G0 = j
	if g != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = -1
P:
	N = 0
n:
	m.G0 = j + 32
	if N != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	el = m.G0
	x = el - 16
	m.G0 = x
	if q != 0 {
		goto aG
	}
	bP = Fn3342(m, 17038572, 2, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto e
	}
	aG = -1
Q:
	m.G0 = x + 16
	if aG != 0 {
		goto a
	}
	bT = 16848027
	y = c + 20
	h = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eq = m.G0
	k = eq - 32
	m.G0 = k
	if h != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 34
R:
	P = 0
o:
	m.G0 = k + 32
	if P != 0 {
		goto a
	}
	aJ = c + 12
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eF = m.G0
	B = eF - 16
	m.G0 = B
	if Q != 0 {
		goto aI
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bZ
	R = bZ
p:
	m.G0 = B + 16
	if R != 0 {
		goto a
	}
	aK = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b2 == aK {
		b4 = aK
		goto aJ
	}
	b3 = Fn2345(m, b2)
	a = m.M
	if b3 < 0 {
		goto a
	}
	b4 = b3
aJ:
	*(*uint8)(unsafe.Add(a, uint32(c+9))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b5 == 0 {
		b7 = aK
		goto aK
	}
	b6 = Fn2345(m, b5)
	a = m.M
	if b6 < 0 {
		goto a
	}
	b7 = b6
aK:
	*(*uint8)(unsafe.Add(a, uint32(c+10))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(b8) < 6 {
		goto aL
	}
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[10]))
	eM = Fn4454(m, eL, 16888356, eK)
	a = m.M
a:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = ff
	V = 0
aM:
	if 1073741823 < aU {
		n = V
		goto q
	}
	cn = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		n = V
		goto q
	}
	Fn2323(m, c)
	a = m.M
	n = V
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if W == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		goto r
	}
	Fn2323(m, W)
	a = m.M
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if X == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto s
	}
	Fn2323(m, X)
	a = m.M
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if Y == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct
	if ct != 0 {
		goto t
	}
	Fn2323(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Z == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cv
	if cv != 0 {
		goto u
	}
	Fn2323(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aa == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto v
	}
	Fn2323(m, aa)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ab == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto w
	}
	Fn2323(m, ab)
	a = m.M
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto x
	}
	Fn2323(m, ac)
	a = m.M
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ad == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	if cD != 0 {
		goto y
	}
	Fn2323(m, ad)
	a = m.M
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ae == 0 {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		e = n
		goto b
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		e = n
		goto b
	}
	Fn2323(m, ae)
	a = m.M
	e = n
	goto b
aC:
	dO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO+87))))
	if dP&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16841303
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
		dQ = *(*int32)(unsafe.Add(a, _consts[10]))
		dR = Fn4454(m, dQ, 16952169, b+64)
		a = m.M
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+87))))
	if dT&16 != 0 {
		goto aN
	}
	dU = Fn4492(m)
	a = m.M
	L = -1
aO:
	if L < 0 {
		goto a
	}
	if L == 1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16841303
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	dW = *(*int32)(unsafe.Add(a, _consts[10]))
	dX = Fn4454(m, dW, 16918803, b+80)
	a = m.M
	goto a
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(f+8)))
	L = dV
	goto aO
aP:
	u = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aC = u & 32
	switch int32(uint32(u)>>2)&7 + -1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
	if aC == 0 {
		goto aS
	}
	if u&64 != 0 {
		goto aT
	}
	bE = 28
aU:
	bF = f + bE
aV:
	d5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	p = d5
	goto d
aR:
	if aC == 0 {
		goto aW
	}
	if u&64 != 0 {
		goto aX
	}
	bD = 28
aY:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(f+bD))))
	p = d1
	goto d
aQ:
	if aC == 0 {
		goto aZ
	}
	if u&64 != 0 {
		goto a0
	}
	bC = 28
a1:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f+bC))))
	p = dY
	goto d
aZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	p = d0
	goto d
a0:
	bC = 20
	goto a1
aW:
	d2 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2))))
	p = d3
	goto d
aX:
	bD = 20
	goto aY
aS:
	d4 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bF = d4
	goto aV
aT:
	bE = 20
	goto aU
aD:
	bH = Fn2345(m, bG)
	a = m.M
	if bH < 0 {
		goto a
	}
	bI = bH
	goto aE
aF:
	if g == 19619644 {
		*(*int32)(unsafe.Add(a, uint32(aD))) = -1
		goto P
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+87))))
	if d8&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = bJ
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
		d9 = *(*int32)(unsafe.Add(a, _consts[10]))
		ea = Fn4454(m, d9, 16953272, j)
		a = m.M
		N = -1
		goto n
	}
	bK = -1
	aE = Fn3384(m, g)
	a = m.M
	if aE < 0 {
		N = bK
		goto n
	}
	if aE != 1 {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = bJ
		*(*int32)(unsafe.Add(a, uint32(j)+20)) = aE
		eb = *(*int32)(unsafe.Add(a, _consts[10]))
		ec = Fn4454(m, eb, 16918864, j+16)
		a = m.M
		N = bK
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aF = v & 32
	switch int32(uint32(v)>>2)&7 + -1 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	if aF == 0 {
		goto a4
	}
	if v&64 != 0 {
		goto a5
	}
	bN = 28
a6:
	bO = g + bN
a7:
	ek = *(*int32)(unsafe.Add(a, uint32(bO)))
	w = ek
f:
	*(*int32)(unsafe.Add(a, uint32(aD))) = w
	goto P
a3:
	if aF == 0 {
		goto a8
	}
	if v&64 != 0 {
		goto a9
	}
	bM = 28
ba:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(g+bM))))
	w = eg
	goto f
a2:
	if aF == 0 {
		goto bb
	}
	if v&64 != 0 {
		goto bc
	}
	bL = 28
bd:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(g+bL))))
	w = ed
	goto f
bb:
	ee = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	w = ef
	goto f
bc:
	bL = 20
	goto bd
a8:
	eh = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	w = ei
	goto f
a9:
	bM = 20
	goto ba
a4:
	ej = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bO = ej
	goto a7
a5:
	bN = 20
	goto a6
e:
	aG = 0
	goto Q
aG:
	em = *(*int32)(unsafe.Add(a, uint32(q+4)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+87))))
	if en&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(x))) = 16837769
		*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
		eo = *(*int32)(unsafe.Add(a, _consts[10]))
		ep = Fn4454(m, eo, 16952807, x)
		a = m.M
		aG = -1
		goto Q
	}
	O = *(*int32)(unsafe.Add(a, uint32(K)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	if O == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto e
	}
	Fn2323(m, O)
	a = m.M
	goto e
aH:
	if h == 19619644 {
		*(*int32)(unsafe.Add(a, uint32(y))) = -1
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(h+4)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+87))))
	if es&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = bT
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
		et = *(*int32)(unsafe.Add(a, _consts[10]))
		eu = Fn4454(m, et, 16953272, k)
		a = m.M
		P = -1
		goto o
	}
	bU = -1
	aH = Fn3384(m, h)
	a = m.M
	if aH < 0 {
		P = bU
		goto o
	}
	if aH != 1 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = bT
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = aH
		ev = *(*int32)(unsafe.Add(a, _consts[10]))
		ew = Fn4454(m, ev, 16918864, k+16)
		a = m.M
		P = bU
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aI = z & 32
	switch int32(uint32(z)>>2)&7 + -1 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
	if aI == 0 {
		goto bh
	}
	if z&64 != 0 {
		goto bi
	}
	bX = 28
bj:
	bY = h + bX
bk:
	eE = *(*int32)(unsafe.Add(a, uint32(bY)))
	A = eE
g:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	goto R
bg:
	if aI == 0 {
		goto bl
	}
	if z&64 != 0 {
		goto bm
	}
	bW = 28
bn:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(h+bW))))
	A = eA
	goto g
bf:
	if aI == 0 {
		goto bo
	}
	if z&64 != 0 {
		goto bp
	}
	bV = 28
bq:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(h+bV))))
	A = ex
	goto g
bo:
	ey = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	A = ez
	goto g
bp:
	bV = 20
	goto bq
bl:
	eB = *(*int32)(unsafe.Add(a, uint32(h+28)))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(eB))))
	A = eC
	goto g
bm:
	bW = 20
	goto bn
bh:
	eD = *(*int32)(unsafe.Add(a, uint32(h+28)))
	bY = eD
	goto bk
bi:
	bX = 20
	goto bj
aI:
	eG = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if eG != 19610276 {
		*(*int32)(unsafe.Add(a, uint32(B))) = 16877079
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = Q
		eH = *(*int32)(unsafe.Add(a, _consts[10]))
		eI = Fn4454(m, eH, 16952367, B)
		a = m.M
		R = -1
		goto p
	}
	b0 = -1
	b1 = Fn1791(m, Q)
	a = m.M
	if b1 != b0 {
		goto br
	}
	eJ = Fn4469(m)
	a = m.M
	if eJ != 0 {
		R = b0
		goto p
	}
br:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1
	R = 0
	goto p
aL:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eN != 19619644 {
		goto S
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eO != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 3
T:
	b9 = 16
	aL = *(*int32)(unsafe.Add(a, uint32(c+b9)))
	eR = m.G0
	S = eR - b9
	m.G0 = S
	switch aL + -10 {
	case 0, 3:
		cb = 16887782
		goto bs
	default:
	}
	if aL == 32 {
	}
	aM = 0
	ca = *(*int32)(unsafe.Add(a, uint32(c+28)))
	eS = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	eT = Fn3433(m, ca, aL, aM, eS, 1)
	a = m.M
	if eT < aM {
		cc = aM
		goto bt
	}
	cb = 16887795
bs:
	*(*int32)(unsafe.Add(a, uint32(S))) = 16841303
	eU = *(*int32)(unsafe.Add(a, _consts[9]))
	eV = Fn4454(m, eU, cb, S)
	a = m.M
	cc = -1
bt:
	m.G0 = S + 16
	if cc != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+24)))
	cd = c + 9
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	eX = m.G0
	T = eX - 16
	m.G0 = T
	ce = 16887782
	switch aN + -10 {
	case 0, 3:
		aP = ce
		goto U
	default:
	}
	if aN != 32 {
		goto bu
	}
	if base.B2i32(eW == 0) == 0 {
		aP = ce
		goto U
	}
bu:
	aO = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c+28)))
	eY = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	eZ = Fn3433(m, cf, aN, aO, eY, 1)
	a = m.M
	if eZ < aO {
		cg = aO
		goto bv
	}
	aP = 16887795
U:
	*(*int32)(unsafe.Add(a, uint32(T))) = 16848037
	e0 = *(*int32)(unsafe.Add(a, _consts[9]))
	e1 = Fn4454(m, e0, aP, T)
	a = m.M
	cg = -1
bv:
	m.G0 = T + 16
	if cg != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	e3 = m.G0
	U = e3 - 16
	m.G0 = U
	ch = 16887782
	switch aQ + -10 {
	case 0, 3:
		aS = ch
		goto V
	default:
	}
	if aQ != 32 {
		goto bw
	}
	if base.B2i32(e2 == 0) == 0 {
		aS = ch
		goto V
	}
bw:
	aR = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c+28)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	e5 = Fn3433(m, ci, aQ, aR, e4, 1)
	a = m.M
	if e5 < aR {
		cj = aR
		goto bx
	}
	aS = 16887795
V:
	*(*int32)(unsafe.Add(a, uint32(U))) = 16848027
	e6 = *(*int32)(unsafe.Add(a, _consts[9]))
	e7 = Fn4454(m, e6, aS, U)
	a = m.M
	cj = -1
bx:
	m.G0 = U + 16
	if cj != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+24)))
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e8 = base.B2i32(C == -1)
	if C == -1 {
		goto W
	}
	if C != aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16841303
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16848037
	e9 = *(*int32)(unsafe.Add(a, _consts[9]))
	fa = Fn4454(m, e9, 16887763, b+16)
	a = m.M
	goto a
S:
	if b8 == 3 {
		goto T
	}
	eP = *(*int32)(unsafe.Add(a, uint32(y)))
	if eP != -1 {
		goto T
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, eQ, 16930445)
	a = m.M
	goto a
W:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if C == -1 {
		goto by
	}
	if C == ck {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16841303
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16848027
		fb = *(*int32)(unsafe.Add(a, _consts[9]))
		fc = Fn4454(m, fb, 16887763, b+32)
		a = m.M
		goto a
	}
by:
	if aT == -1 {
		goto bz
	}
	if aT == ck {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16848037
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16848027
		fd = *(*int32)(unsafe.Add(a, _consts[9]))
		fe = Fn4454(m, fd, 16887763, b+48)
		a = m.M
		goto a
	}
bz:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cl <= 1073741823) {
		n = c
		goto q
	}
	cm = cl + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	aU = cm
	V = c
	goto aM
}
func Fn6537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fD, b, fE, aq, bR, fF, fG, fH, fI, fJ, v, fK, aR, aS, fL, fM int32
	var bS, bT, bU, aT, bV, bW, fN, aU, bX, bY, bZ, b0, ar, aV, fO, fP int32
	var b1, fQ, fR, fS, h, b2, b3, fT, b4, fU, b5, fV, fW, aW, b6, L int32
	var as, at, aX, b7, b8, au, z, b9, aa, fX, fY, fZ, aY, ca, f0, f1 int32
	var cb, f2, aZ, cc, cd, f3, f4, ce, f5, a0, j, f6, cf, cg, f7, f8 int32
	var f9, ch, ci, ga, gb, cj, gc, ck, gd, cl, cm, cn, ge, gf, gg, co int32
	var cp, gh, gi, cq, gj, a1, N, cr, gk, gl, gm, gn, av, H, cs, a2 int32
	var a3, a4, gp, gq, ct, cu, cv, a5, cw, cx, gr, a6, cy, cz, cA, aw int32
	var ax, a7, gs, gt, cB, gu, gv, gw, t, ab, gx, cC, gy, cD, gz, gA int32
	var gB, gC, cE, gD, u, cF, gE, cG, gF, gG, a8, gH, w, gI, ac, d int32
	var cH, I, cI, cJ, gJ, cK, cL, cM, cN, gK, a9, cO, gL, O, cP, gM int32
	var gN, cQ, gO, cR, gP, cS, P, ay, az, ba, cT, cU, aA, A, cV, ad int32
	var gQ, gR, gS, bb, cW, gT, gU, cX, gV, bc, cY, cZ, gW, gX, c0, gY int32
	var bd, k, gZ, c1, c2, g0, g1, g2, c3, c4, g3, g4, c5, g5, c6, g6 int32
	var c7, c8, c9, g7, g8, g9, da, db, ha, hb, dc, hc, be, Q, l, dd int32
	var bf, de, df, hd, dg, dh, he, hf, di, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, dj, ae, dk, hs, bg, aB, af, ht, dl, dm, dn int32
	var hu, do, dp, dq, dr, hv, ag, J, hw, ds, dt, R, aC, aD, bh, du int32
	var dv, aE, B, dw, ah, hx, hy, hz, bi, dx, hA, hB, dy, hC, bj, dz int32
	var dA, hD, hE, dB, hF, bk, n, hG, dC, dD, hH, hI, hJ, dE, dF, hK int32
	var hL, dG, hM, dH, hN, dI, dJ, dK, hO, hP, hQ, dL, dM, hR, hS, dN int32
	var hT, bl, S, i, dO, dP, hU, hV, hW, c, C, hX, bm, g, dQ, dR int32
	var dS, hY, dT, dU, dV, dW, hZ, bn, dX, h0, T, dY, h1, h2, dZ, h3 int32
	var d0, h4, d1, U, aF, aG, bo, d2, d3, aH, D, d4, ai, h5, h6, h7 int32
	var bp, d5, h8, h9, d6, ia, bq, d7, d8, ib, ic, d9, id, br, o, ie int32
	var ea, eb, ig, ih, ii, ec, ed, ij, ik, ee, il, ef, im, eg, eh, ei int32
	var in, io, ip, ej, ek, iq, ir, el, is, bs, V, p, em, bt, en, eo int32
	var it, ep, eq, iu, iv, er, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, iH, es, aj, et, iI, bu, aI, aJ, iJ, eu, ev, bv, iK, ew, ex int32
	var ey, bw, iL, ez, iM, bx, aK, W, eA, eB, X, aL, aM, by, eC, eD int32
	var aN, E, eE, ak, iN, iO, iP, bz, eF, iQ, iR, eG, iS, bA, eH, eI int32
	var iT, iU, eJ, iV, bB, q, iW, eK, eL, iX, iY, iZ, eM, eN, i0, i1 int32
	var eO, i2, eP, i3, eQ, eR, eS, i4, i5, i6, eT, eU, i7, i8, eV, i9 int32
	var bC, Y, r, eW, ja, jb, jc, bD, eX, jd, je, al, x, eY, eZ, am int32
	var aO, Z, e0, aP, aQ, bE, bF, e1, e2, bG, bH, bI, bJ, bK, e3, e4 int32
	var an, ao, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ap, ff, fg, fh int32
	var jf, jg, jh, ji, e, f, fi, fj, fk, jj, jk, jl, bL, bM, bN, bO int32
	var bP, jm, jn, fl, fm, jo, jp, fn, fo, fp, fq, fr, jq, jr, K, bQ int32
	var js, jt, fs, ju, ft, jv, jw, jx, jy, fu, fv, jz, jA, fw, fx, F int32
	var s, G, fy, fz, fA, fB, fC, y int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fJ, fW, gl, gB, hi, hl, ho, hr, iy, iB, iE, iH, jg, ji, jl, jn
	_, _, _, _ = jp, jr, jy, jA
	fD = m.G0
	b = fD - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1048576
	fE = m.G0
	aq = fE - 16
	m.G0 = aq
	bR = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bR+87))))
	if fF&8 != 0 {
		goto X
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = fG
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[10]))
	fJ = Fn4454(m, fI, 16920993, aq)
	a = m.M
	v = fH
Y:
	m.G0 = aq + 16
	if v != 0 {
		goto Z
	}
	y = -1
b:
	m.G0 = b + 144
	return y
Z:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if fK == 60 {
		goto aa
	}
	aR = 0
ab:
	aS = aR + 1
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(v+aR))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL<<2)+uint32(_consts[14]))))
	if fM&3 != 0 {
		aR = aS
		goto ab
	}
	if aS == 1 {
		goto k
	}
	bS = v + aS + -1
	bZ = bS
	b0 = bS
	ar = v
ac:
	aV = bZ - ar
	if -1 < aV {
		goto ad
	}
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, fP, 16884045)
	a = m.M
	h = fO
p:
	if h != 0 {
		goto ae
	}
k:
	b2 = -1
	b3 = 0
	fT = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*int32)(unsafe.Add(a, uint32(fT+88)))
	if b4 == b3 {
		b5 = b3
		goto af
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	b5 = fU
af:
	if b5 != 0 {
		y = b2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	fV = *(*int32)(unsafe.Add(a, _consts[9]))
	fW = Fn4454(m, fV, 16960650, b)
	a = m.M
	y = b2
	goto b
X:
	v = l1 + 16
	goto Y
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	b6 = b + 120
	L = b + 140
	as = b + 136
	at = b + 132
	aX = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch b7 + -43 {
	case 0, 2:
		goto ag
	default:
		au = 1
		z = aX
	}
ah:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	aa = -1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX<<2)+uint32(_consts[14]))))
	if fY&4 == b9 {
		N = aa
		goto e
	}
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aY = fZ + -48
	*(*int32)(unsafe.Add(a, uint32(L))) = aY
	ca = z + 1
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0<<2)+uint32(_consts[14]))))
	if f1&4 == 0 {
		a0 = aY
		j = ca
		goto u
	}
	cb = aY * 10
	*(*int32)(unsafe.Add(a, uint32(L))) = cb
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	aZ = cb + f2 + -48
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ
	cc = 2
	cd = z + cc
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3<<(uint(cc)%32))+uint32(_consts[14]))))
	if f4&4 == 0 {
		a0 = aZ
		j = cd
		goto u
	}
	ce = aZ * 10
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	a0 = ce + f5 + -48
	j = z + 3
u:
	*(*int32)(unsafe.Add(a, uint32(L))) = a0 * au
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f6 == 58 {
		goto ai
	}
	a1 = j
v:
	*(*int32)(unsafe.Add(a, uint32(b6))) = a1
	N = 0
e:
	if N != 0 {
		goto aj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4294967246 < uint32(cr+-25) {
		goto ak
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	gk = *(*int32)(unsafe.Add(a, _consts[9]))
	gl = Fn4454(m, gk, 16960600, b+16)
	a = m.M
	fw = aW
al:
	fx = 0
	F = fw
	s = fx
	G = fx
c:
	fy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fy {
		goto w
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fz
	if fz != 0 {
		goto w
	}
	Fn2323(m, h)
	a = m.M
w:
	if s == 0 {
		goto l
	}
	if s == 19619644 {
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto l
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fB
	if fB != 0 {
		goto l
	}
	Fn2323(m, s)
	a = m.M
l:
	if F == 0 {
		goto am
	}
	Fn2582(m, F)
	a = m.M
am:
	fC = -1
	if G == 0 {
		y = fC
		goto b
	}
	Fn2582(m, G)
	a = m.M
	y = fC
	goto b
aa:
	bT = v + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if bU == 62 {
		goto k
	}
	aT = 0
	bV = bU
an:
	bW = bV & 255
	fN = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[14])))
	if fN&7 != 0 {
		goto x
	}
	switch bW + -43 {
	case 0, 2:
		goto x
	default:
		goto k
	}
ao:
	if aU == 0 {
		goto k
	}
	bY = v + aU
	bZ = bY + 1
	b0 = bY + 2
	ar = bT
	goto ac
x:
	aU = aT + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(v+aT+2))))
	if bX != 62 {
		aT = aU
		bV = bX
		goto an
	}
	goto ao
ad:
	if ar != 0 {
		b1 = 0
		fQ = Fn3308(m, ar, aV, 1, b1, b1)
		a = m.M
		h = fQ
		goto p
	}
	if aV == 0 {
		h = 19697544
		goto p
	}
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, fS, 16884097)
	a = m.M
	h = fR
	goto p
ak:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	av = gm*-60 + cr*-3600 - gn
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cs != 0 {
		goto ap
	}
	a2 = 0
	al = 1048576
	x = a2
	eY = a2
	eZ = a2
aq:
	am = Fn6540(m, l0, av)
	a = m.M
	if am == 0 {
		goto f
	}
	aO = 0
	Z = Fn6540(m, l0, aO)
	a = m.M
	if Z == aO {
		an = aO
		ao = aO
		goto y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e0 + 1
ar:
	if x != 0 {
		goto as
	}
	aP = 0
	bG = aP
	bH = aP
	bI = aP
	bJ = aP
	bK = 1
z:
	e3 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+45)) = uint16(e3)
	*(*uint8)(unsafe.Add(a, uint32(l2)+44)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = eY
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = eZ
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bI
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = bH
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	*(*uint8)(unsafe.Add(a, uint32(l2)+47)) = uint8(e3)
f:
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		goto A
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		goto A
	}
	Fn2323(m, h)
	a = m.M
A:
	ap = 0
	if x == ap {
		y = ap
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		y = ap
		goto b
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		y = ap
		goto b
	}
	Fn2323(m, x)
	a = m.M
	y = ap
	goto b
ag:
	if b7 == 45 {
		goto at
	}
	b8 = 1
au:
	au = b8
	z = aX + 1
	goto ah
at:
	b8 = -1
	goto au
ai:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = cf
	cg = j + 1
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7<<2)+uint32(_consts[14]))))
	if f8&4 == cf {
		N = aa
		goto e
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	ch = f9 + -48
	*(*int32)(unsafe.Add(a, uint32(as))) = ch
	ci = 2
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(j+ci))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga<<(uint(ci)%32))+uint32(_consts[14]))))
	if gb&4 == 0 {
		N = aa
		goto e
	}
	cj = ch * 10
	*(*int32)(unsafe.Add(a, uint32(as))) = cj
	gc = int32(*(*int8)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(as))) = (cj + gc + -48) * au
	ck = j + 3
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if gd != 58 {
		a1 = ck
		goto v
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = cl
	cm = 4
	cn = j + cm
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge<<2)+uint32(_consts[14]))))
	if gf&cm == cl {
		N = aa
		goto e
	}
	gg = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	co = gg + -48
	*(*int32)(unsafe.Add(a, uint32(at))) = co
	cp = j + 5
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh<<2)+uint32(_consts[14]))))
	if gi&4 == 0 {
		N = aa
		goto e
	}
	cq = co * 10
	*(*int32)(unsafe.Add(a, uint32(at))) = cq
	gj = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	*(*int32)(unsafe.Add(a, uint32(at))) = (cq + gj + -48) * au
	a1 = j + 6
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	jz = *(*int32)(unsafe.Add(a, _consts[9]))
	jA = Fn4454(m, jz, 16961937, b+96)
	a = m.M
	F = fu
	s = t
	G = 0
	goto c
d:
	bQ = 0
	js = *(*int32)(unsafe.Add(a, _consts[131]))
	jt = *(*int32)(unsafe.Add(a, _consts[1]))
	fs = *(*int32)(unsafe.Add(a, uint32(jt+88)))
	if fs == bQ {
		ft = bQ
		goto av
	}
	ju = *(*int32)(unsafe.Add(a, uint32(fs+4)))
	ft = ju
av:
	jv = Fn4470(m, ft, js)
	a = m.M
	if jv != 0 {
		F = K
		s = t
		G = bQ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[9]))
	jy = Fn4454(m, jx, 16961979, b+48)
	a = m.M
	F = K
	s = t
	G = jw
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fr
	jq = *(*int32)(unsafe.Add(a, _consts[1]))
	jr = Fn1228(m, jq)
	a = m.M
	K = fq
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	Fn2582(m, fo)
	a = m.M
	K = fn
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	jo = *(*int32)(unsafe.Add(a, _consts[1]))
	jp = Fn1228(m, jo)
	a = m.M
	K = fl
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	jm = *(*int32)(unsafe.Add(a, _consts[9]))
	jn = Fn4454(m, jm, 16935418, b+64)
	a = m.M
	Fn2582(m, bM)
	a = m.M
	K = bL
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fk
	jj = 0
	jk = *(*int32)(unsafe.Add(a, _consts[9]))
	jl = Fn4454(m, jk, 16943910, jj)
	a = m.M
	Fn2582(m, fj)
	a = m.M
	K = fi
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	K = e
	goto d
G:
	bL = c
	bM = r
	bN = g
	bO = aJ
	bP = W
	goto q
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	jh = *(*int32)(unsafe.Add(a, _consts[9]))
	ji = Fn4454(m, jh, 16962022, b+80)
	a = m.M
	F = c
	s = t
	G = bD
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	fh = 0
	jf = *(*int32)(unsafe.Add(a, _consts[9]))
	jg = Fn4454(m, jf, 16960575, b+112)
	a = m.M
	F = fh
	s = t
	G = fh
	goto c
ap:
	if cs == 60 {
		goto ay
	}
	a3 = 0
az:
	a4 = a3 + 1
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(H+a3))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp<<2)+uint32(_consts[14]))))
	if gq&3 != 0 {
		a3 = a4
		goto az
	}
	if a4 == 1 {
		goto m
	}
	ct = H + a4 + -1
	cA = ct
	aw = ct
	ax = H
aA:
	a7 = cA - ax
	if -1 < a7 {
		goto aB
	}
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, gt, 16884045)
	a = m.M
	t = gs
r:
	if t != 0 {
		goto aC
	}
m:
	ab = 0
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = *(*int32)(unsafe.Add(a, uint32(gx+88)))
	if cC == ab {
		cD = ab
		goto aD
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	cD = gy
aD:
	if cD != 0 {
		F = ab
		s = ab
		G = ab
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[9]))
	gB = Fn4454(m, gA, 16960625, b+32)
	a = m.M
	fw = gz
	goto al
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if gC != 44 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av + 3600
	w = aw
aF:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if gI == 44 {
		goto aG
	}
	fu = 0
	fv = w
	goto B
ay:
	cu = H + 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if cv == 62 {
		goto m
	}
	a5 = 0
	cw = cv
aH:
	cx = cw & 255
	gr = *(*int32)(unsafe.Add(a, uint32(cx<<2)+uint32(_consts[14])))
	if gr&7 != 0 {
		goto H
	}
	switch cx + -43 {
	case 0, 2:
		goto H
	default:
		goto m
	}
aI:
	if a6 == 0 {
		goto m
	}
	cz = H + a6
	cA = cz + 1
	aw = cz + 2
	ax = cu
	goto aA
H:
	a6 = a5 + 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(H+a5+2))))
	if cy != 62 {
		a5 = a6
		cw = cy
		goto aH
	}
	goto aI
aB:
	if ax != 0 {
		cB = 0
		gu = Fn3308(m, ax, a7, 1, cB, cB)
		a = m.M
		t = gu
		goto r
	}
	if a7 == 0 {
		t = 19697544
		goto r
	}
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, gw, 16884097)
	a = m.M
	t = gv
	goto r
aE:
	cE = 0
	gD = m.G0
	u = gD - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cE
	cF = -1
	gE = Fn6541(m, b+120, u+12, u+8, u+4)
	a = m.M
	if gE != 0 {
		a8 = cF
		goto I
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(cG+-25) < 4294967247 {
		a8 = cF
		goto I
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b+124))) = gF*-60 + cG*-3600 - gG
	a8 = 0
I:
	m.G0 = u + 16
	if a8 != 0 {
		goto ax
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = gH
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	d = w + 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch cH + -74 {
	case 0:
		goto aJ
	default:
		bg = cH
		aB = d
		af = ac
	case 3:
		goto aK
	}
aL:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(bg&255<<2)+uint32(_consts[14]))))
	if ht&4 == 0 {
		e = ac
		f = d
		goto a
	}
	dl = base.I32_extend8_s(bg) + -48
	dm = aB + 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(dn<<2)+uint32(_consts[14]))))
	if hu&4 == 0 {
		ag = dm
		J = dl
		goto J
	}
	do = dl*10 + base.I32_extend8_s(dn) + -48
	dp = 2
	dq = aB + dp
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dr<<(uint(dp)%32))+uint32(_consts[14]))))
	if hv&4 == 0 {
		ag = dq
		J = do
		goto J
	}
	ag = aB + 3
	J = do*10 + base.I32_extend8_s(dr) + -48
J:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if hw != 47 {
		goto aM
	}
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag + ds
	dt = b + 140
	R = b + 136
	aC = b + 132
	aD = b + 128
	bh = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	switch du + -43 {
	case 0, 2:
		goto aN
	default:
		aE = ds
		B = bh
	}
aO:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	ah = -1
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx<<2)+uint32(_consts[14]))))
	if hy&4 == dw {
		S = ah
		goto g
	}
	hz = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	bi = hz + -48
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	dx = B + 1
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA<<2)+uint32(_consts[14]))))
	if hB&4 == 0 {
		bk = bi
		n = dx
		goto K
	}
	dy = bi * 10
	*(*int32)(unsafe.Add(a, uint32(R))) = dy
	hC = int32(*(*int8)(unsafe.Add(a, uint32(B+1))))
	bj = dy + hC + -48
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	dz = 2
	dA = B + dz
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD<<(uint(dz)%32))+uint32(_consts[14]))))
	if hE&4 == 0 {
		bk = bj
		n = dA
		goto K
	}
	dB = bj * 10
	*(*int32)(unsafe.Add(a, uint32(R))) = dB
	hF = int32(*(*int8)(unsafe.Add(a, uint32(B+2))))
	bk = dB + hF + -48
	n = B + 3
K:
	*(*int32)(unsafe.Add(a, uint32(R))) = bk * aE
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if hG == 58 {
		goto aP
	}
	bl = n
L:
	*(*int32)(unsafe.Add(a, uint32(dt))) = bl
	S = 0
g:
	if S != 0 {
		e = ac
		f = d
		goto a
	}
aM:
	i = Fn2580(m, 1, 12)
	a = m.M
	if i != 0 {
		goto aQ
	}
	fl = 0
	fm = d
	goto E
M:
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if hX == 44 {
		goto aR
	}
	fu = c
	fv = C
	goto B
aJ:
	dk = w + 2
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	bg = hs
	aB = dk
	af = 1
	goto aL
aK:
	I = 0
	cI = 2
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w+cI))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(cJ<<(uint(cI)%32))+uint32(_consts[14]))))
	if gJ&4 == I {
		e = I
		f = d
		goto a
	}
	cK = 4
	cL = 3
	cM = w + cL
	cN = int32(*(*int8)(unsafe.Add(a, uint32(cM))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cN&255<<2)+uint32(_consts[14]))))
	a9 = gK & cK
	if a9 != 0 {
		goto aS
	}
	cO = cL
aT:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(w+cO))))
	if gL != 46 {
		e = I
		f = d
		goto a
	}
	if a9 != 0 {
		goto aU
	}
	O = cM
aV:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cP<<2)+uint32(_consts[14]))))
	if gM&4 == 0 {
		e = I
		f = d
		goto a
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if gN != 46 {
		e = I
		f = d
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(cQ<<2)+uint32(_consts[14]))))
	if gO&4 == 0 {
		e = I
		f = d
		goto a
	}
	cR = O + 4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if gP != 47 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O + 5
	cS = b + 140
	P = b + 136
	ay = b + 132
	az = b + 128
	ba = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	switch cT + -43 {
	case 0, 2:
		goto aX
	default:
		aA = 1
		A = ba
	}
aY:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cV
	ad = -1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ<<2)+uint32(_consts[14]))))
	if gR&4 == cV {
		Q = ad
		goto h
	}
	gS = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	bb = gS + -48
	*(*int32)(unsafe.Add(a, uint32(P))) = bb
	cW = A + 1
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT<<2)+uint32(_consts[14]))))
	if gU&4 == 0 {
		bd = bb
		k = cW
		goto N
	}
	cX = bb * 10
	*(*int32)(unsafe.Add(a, uint32(P))) = cX
	gV = int32(*(*int8)(unsafe.Add(a, uint32(A+1))))
	bc = cX + gV + -48
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	cY = 2
	cZ = A + cY
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW<<(uint(cY)%32))+uint32(_consts[14]))))
	if gX&4 == 0 {
		bd = bc
		k = cZ
		goto N
	}
	c0 = bc * 10
	*(*int32)(unsafe.Add(a, uint32(P))) = c0
	gY = int32(*(*int8)(unsafe.Add(a, uint32(A+2))))
	bd = c0 + gY + -48
	k = A + 3
N:
	*(*int32)(unsafe.Add(a, uint32(P))) = bd * aA
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gZ == 58 {
		goto aZ
	}
	be = k
O:
	*(*int32)(unsafe.Add(a, uint32(cS))) = be
	Q = 0
h:
	if Q != 0 {
		e = I
		f = d
		goto a
	}
aW:
	l = Fn2580(m, 1, 12)
	a = m.M
	if l != 0 {
		goto a0
	}
	fq = 0
	fr = d
	goto C
aS:
	cO = cK
	goto aT
aU:
	O = w + 4
	goto aV
aX:
	if cT == 45 {
		goto a1
	}
	cU = 1
a2:
	aA = cU
	A = ba + 1
	goto aY
a1:
	cU = -1
	goto a2
aZ:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = c1
	c2 = k + 1
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0<<2)+uint32(_consts[14]))))
	if g1&4 == c1 {
		Q = ad
		goto h
	}
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(c2))))
	c3 = g2 + -48
	*(*int32)(unsafe.Add(a, uint32(ay))) = c3
	c4 = 2
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+c4))))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3<<(uint(c4)%32))+uint32(_consts[14]))))
	if g4&4 == 0 {
		Q = ad
		goto h
	}
	c5 = c3 * 10
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	*(*int32)(unsafe.Add(a, uint32(ay))) = (c5 + g5 + -48) * aA
	c6 = k + 3
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if g6 != 58 {
		be = c6
		goto O
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = c7
	c8 = 4
	c9 = k + c8
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7<<2)+uint32(_consts[14]))))
	if g8&c8 == c7 {
		Q = ad
		goto h
	}
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	da = g9 + -48
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	db = k + 5
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha<<2)+uint32(_consts[14]))))
	if hb&4 == 0 {
		Q = ad
		goto h
	}
	dc = da * 10
	*(*int32)(unsafe.Add(a, uint32(az))) = dc
	hc = int32(*(*int8)(unsafe.Add(a, uint32(db))))
	*(*int32)(unsafe.Add(a, uint32(az))) = (dc + hc + -48) * aA
	be = k + 6
	goto O
a0:
	dd = base.I32_extend8_s(cJ)
	if a9 != 0 {
		goto a3
	}
	bf = dd + -48
a4:
	de = base.I32_extend8_s(cP)
	df = -48
	hd = de + df
	dg = base.I32_extend8_s(cQ) + df
	dh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	he = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	di = -13
	if uint32(di) < uint32(bf+di) {
		goto a5
	}
	hg = 0
	hh = *(*int32)(unsafe.Add(a, _consts[9]))
	hi = Fn4454(m, hh, 16944170, hg)
	a = m.M
	ae = -1
n:
	if ae == 0 {
		c = l
		goto M
	}
	fn = 0
	fo = l
	fp = d
	goto D
a3:
	bf = dd*10 + cN + -528
	goto a4
a5:
	if !(4294967290 < uint32(de+-54)) {
		hj = 0
		hk = *(*int32)(unsafe.Add(a, _consts[9]))
		hl = Fn4454(m, hk, 16944126, hj)
		a = m.M
		ae = -1
		goto n
	}
	if !(uint32(dg) < 7) {
		hm = 0
		hn = *(*int32)(unsafe.Add(a, _consts[9]))
		ho = Fn4454(m, hn, 16943963, hm)
		a = m.M
		ae = -1
		goto n
	}
	if !(4294966960 < uint32(dh+-168)) {
		hp = 0
		hq = *(*int32)(unsafe.Add(a, _consts[9]))
		hr = Fn4454(m, hq, 16943910, hp)
		a = m.M
		ae = -1
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(hf)
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(he)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(dh)
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(hd)
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l))) = 2577
	ae = dj
	goto n
aN:
	if du == 45 {
		goto a6
	}
	dv = 1
a7:
	aE = dv
	B = bh + 1
	goto aO
a6:
	dv = -1
	goto a7
aP:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = dC
	dD = n + 1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH<<2)+uint32(_consts[14]))))
	if hI&4 == dC {
		S = ah
		goto g
	}
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(dD))))
	dE = hJ + -48
	*(*int32)(unsafe.Add(a, uint32(aC))) = dE
	dF = 2
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(n+dF))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK<<(uint(dF)%32))+uint32(_consts[14]))))
	if hL&4 == 0 {
		S = ah
		goto g
	}
	dG = dE * 10
	*(*int32)(unsafe.Add(a, uint32(aC))) = dG
	hM = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	*(*int32)(unsafe.Add(a, uint32(aC))) = (dG + hM + -48) * aE
	dH = n + 3
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if hN != 58 {
		bl = dH
		goto L
	}
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = dI
	dJ = 4
	dK = n + dJ
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO<<2)+uint32(_consts[14]))))
	if hP&dJ == dI {
		S = ah
		goto g
	}
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	dL = hQ + -48
	*(*int32)(unsafe.Add(a, uint32(aD))) = dL
	dM = n + 5
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR<<2)+uint32(_consts[14]))))
	if hS&4 == 0 {
		S = ah
		goto g
	}
	dN = dL * 10
	*(*int32)(unsafe.Add(a, uint32(aD))) = dN
	hT = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	*(*int32)(unsafe.Add(a, uint32(aD))) = (dN + hT + -48) * aE
	bl = n + 6
	goto L
aQ:
	dO = 0
	if J < af {
		bL = dO
		bM = i
		bN = d
		bO = af
		bP = J
		goto q
	}
	if 366 <= J {
		bL = dO
		bM = i
		bN = d
		bO = af
		bP = J
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(dP+-168) <= 4294966960 {
		fi = 0
		fj = i
		fk = d
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(hV)
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(hU)
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(dP)
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(J)
	hW = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(hW)
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(i))) = 2578
	c = i
	goto M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	g = C + 1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch dQ + -74 {
	case 0:
		goto a8
	default:
		bu = dQ
		aI = g
		aJ = bm
	case 3:
		goto a9
	}
ba:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu&255<<2)+uint32(_consts[14]))))
	if iJ&4 != 0 {
		goto bb
	}
	e = c
	f = g
	goto a
P:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eX
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	if jd != 0 {
		goto aw
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+124))
	al = je
	x = t
	eY = bD
	eZ = c
	goto aq
a8:
	et = C + 2
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	bu = iI
	aI = et
	aJ = 1
	goto ba
a9:
	dR = 2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(C+dR))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dS<<(uint(dR)%32))+uint32(_consts[14]))))
	if hY&4 == 0 {
		e = c
		f = g
		goto a
	}
	dT = 4
	dU = 3
	dV = C + dU
	dW = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dW&255<<2)+uint32(_consts[14]))))
	bn = hZ & dT
	if bn != 0 {
		goto bc
	}
	dX = dU
bd:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(C+dX))))
	if h0 != 46 {
		e = c
		f = g
		goto a
	}
	if bn != 0 {
		goto be
	}
	T = dV
bf:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dY<<2)+uint32(_consts[14]))))
	if h1&4 != 0 {
		goto bg
	}
	e = c
	f = g
	goto a
bc:
	dX = dT
	goto bd
bg:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(T+2))))
	if h2 == 46 {
		goto bh
	}
	e = c
	f = g
	goto a
be:
	T = C + 4
	goto bf
bh:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+3))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ<<2)+uint32(_consts[14]))))
	if h3&4 == 0 {
		e = c
		f = g
		goto a
	}
	d0 = T + 4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d0
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if h4 != 47 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T + 5
	d1 = b + 140
	U = b + 136
	aF = b + 132
	aG = b + 128
	bo = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	switch d2 + -43 {
	case 0, 2:
		goto bj
	default:
		aH = 1
		D = bo
	}
bk:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = d4
	ai = -1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5<<2)+uint32(_consts[14]))))
	if h6&4 == d4 {
		V = ai
		goto i
	}
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	bp = h7 + -48
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	d5 = D + 1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8<<2)+uint32(_consts[14]))))
	if h9&4 == 0 {
		br = bp
		o = d5
		goto Q
	}
	d6 = bp * 10
	*(*int32)(unsafe.Add(a, uint32(U))) = d6
	ia = int32(*(*int8)(unsafe.Add(a, uint32(D+1))))
	bq = d6 + ia + -48
	*(*int32)(unsafe.Add(a, uint32(U))) = bq
	d7 = 2
	d8 = D + d7
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib<<(uint(d7)%32))+uint32(_consts[14]))))
	if ic&4 == 0 {
		br = bq
		o = d8
		goto Q
	}
	d9 = bq * 10
	*(*int32)(unsafe.Add(a, uint32(U))) = d9
	id = int32(*(*int8)(unsafe.Add(a, uint32(D+2))))
	br = d9 + id + -48
	o = D + 3
Q:
	*(*int32)(unsafe.Add(a, uint32(U))) = br * aH
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ie == 58 {
		goto bl
	}
	bs = o
R:
	*(*int32)(unsafe.Add(a, uint32(d1))) = bs
	V = 0
i:
	if V != 0 {
		e = c
		f = g
		goto a
	}
bi:
	p = Fn2580(m, 1, 12)
	a = m.M
	if p != 0 {
		goto bm
	}
	fq = c
	fr = g
	goto C
bj:
	if d2 == 45 {
		goto bn
	}
	d3 = 1
bo:
	aH = d3
	D = bo + 1
	goto bk
bn:
	d3 = -1
	goto bo
bl:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	eb = o + 1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig<<2)+uint32(_consts[14]))))
	if ih&4 == ea {
		V = ai
		goto i
	}
	ii = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	ec = ii + -48
	*(*int32)(unsafe.Add(a, uint32(aF))) = ec
	ed = 2
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(o+ed))))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij<<(uint(ed)%32))+uint32(_consts[14]))))
	if ik&4 == 0 {
		V = ai
		goto i
	}
	ee = ec * 10
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	il = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	*(*int32)(unsafe.Add(a, uint32(aF))) = (ee + il + -48) * aH
	ef = o + 3
	im = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if im != 58 {
		bs = ef
		goto R
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	eh = 4
	ei = o + eh
	in = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(in<<2)+uint32(_consts[14]))))
	if io&eh == eg {
		V = ai
		goto i
	}
	ip = int32(*(*int8)(unsafe.Add(a, uint32(ei))))
	ej = ip + -48
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	ek = o + 5
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq<<2)+uint32(_consts[14]))))
	if ir&4 == 0 {
		V = ai
		goto i
	}
	el = ej * 10
	*(*int32)(unsafe.Add(a, uint32(aG))) = el
	is = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(aG))) = (el + is + -48) * aH
	bs = o + 6
	goto R
bm:
	em = base.I32_extend8_s(dS)
	if bn != 0 {
		goto bp
	}
	bt = em + -48
bq:
	en = base.I32_extend8_s(dY)
	eo = -48
	it = en + eo
	ep = base.I32_extend8_s(dZ) + eo
	eq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	er = -13
	if uint32(er) < uint32(bt+er) {
		goto br
	}
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[9]))
	iy = Fn4454(m, ix, 16944170, iw)
	a = m.M
	aj = -1
o:
	if aj == 0 {
		bD = p
		goto P
	}
	fn = c
	fo = p
	fp = g
	goto D
bp:
	bt = em*10 + dW + -528
	goto bq
br:
	if !(4294967290 < uint32(en+-54)) {
		iz = 0
		iA = *(*int32)(unsafe.Add(a, _consts[9]))
		iB = Fn4454(m, iA, 16944126, iz)
		a = m.M
		aj = -1
		goto o
	}
	if !(uint32(ep) < 7) {
		iC = 0
		iD = *(*int32)(unsafe.Add(a, _consts[9]))
		iE = Fn4454(m, iD, 16943963, iC)
		a = m.M
		aj = -1
		goto o
	}
	if !(4294966960 < uint32(eq+-168)) {
		iF = 0
		iG = *(*int32)(unsafe.Add(a, _consts[9]))
		iH = Fn4454(m, iG, 16943910, iF)
		a = m.M
		aj = -1
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(p)+11)) = uint8(iv)
	*(*uint8)(unsafe.Add(a, uint32(p)+10)) = uint8(iu)
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(eq)
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(es)
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(ep)
	*(*uint8)(unsafe.Add(a, uint32(p)+5)) = uint8(it)
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(p))) = 2577
	aj = es
	goto o
bb:
	eu = base.I32_extend8_s(bu) + -48
	ev = aI + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[14]))))
	if iK&4 == 0 {
		bx = bv
		aK = ev
		W = eu
		goto S
	}
	ew = eu*10 + base.I32_extend8_s(bv) + -48
	ex = 2
	ey = aI + ex
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bw<<(uint(ex)%32))+uint32(_consts[14]))))
	if iL&4 == 0 {
		bx = bw
		aK = ey
		W = ew
		goto S
	}
	ez = aI + 3
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	bx = iM
	aK = ez
	W = ew*10 + base.I32_extend8_s(bw) + -48
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	if bx&255 != 47 {
		goto bs
	}
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK + eA
	eB = b + 140
	X = b + 136
	aL = b + 132
	aM = b + 128
	by = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	switch eC + -43 {
	case 0, 2:
		goto bt
	default:
		aN = eA
		E = by
	}
bu:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = eE
	ak = -1
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN<<2)+uint32(_consts[14]))))
	if iO&4 == eE {
		Y = ak
		goto j
	}
	iP = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	bz = iP + -48
	*(*int32)(unsafe.Add(a, uint32(X))) = bz
	eF = E + 1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ<<2)+uint32(_consts[14]))))
	if iR&4 == 0 {
		bB = bz
		q = eF
		goto T
	}
	eG = bz * 10
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	iS = int32(*(*int8)(unsafe.Add(a, uint32(E+1))))
	bA = eG + iS + -48
	*(*int32)(unsafe.Add(a, uint32(X))) = bA
	eH = 2
	eI = E + eH
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT<<(uint(eH)%32))+uint32(_consts[14]))))
	if iU&4 == 0 {
		bB = bA
		q = eI
		goto T
	}
	eJ = bA * 10
	*(*int32)(unsafe.Add(a, uint32(X))) = eJ
	iV = int32(*(*int8)(unsafe.Add(a, uint32(E+2))))
	bB = eJ + iV + -48
	q = E + 3
T:
	*(*int32)(unsafe.Add(a, uint32(X))) = bB * aN
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if iW == 58 {
		goto bv
	}
	bC = q
U:
	*(*int32)(unsafe.Add(a, uint32(eB))) = bC
	Y = 0
j:
	if Y != 0 {
		e = c
		f = g
		goto a
	}
bs:
	r = Fn2580(m, 1, 12)
	a = m.M
	if r != 0 {
		goto bw
	}
	fl = c
	fm = g
	goto E
bt:
	if eC == 45 {
		goto bx
	}
	eD = 1
by:
	aN = eD
	E = by + 1
	goto bu
bx:
	eD = -1
	goto by
bv:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = eK
	eL = q + 1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(iX<<2)+uint32(_consts[14]))))
	if iY&4 == eK {
		Y = ak
		goto j
	}
	iZ = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	eM = iZ + -48
	*(*int32)(unsafe.Add(a, uint32(aL))) = eM
	eN = 2
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+eN))))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(i0<<(uint(eN)%32))+uint32(_consts[14]))))
	if i1&4 == 0 {
		Y = ak
		goto j
	}
	eO = eM * 10
	*(*int32)(unsafe.Add(a, uint32(aL))) = eO
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	*(*int32)(unsafe.Add(a, uint32(aL))) = (eO + i2 + -48) * aN
	eP = q + 3
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if i3 != 58 {
		bC = eP
		goto U
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = eQ
	eR = 4
	eS = q + eR
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4<<2)+uint32(_consts[14]))))
	if i5&eR == eQ {
		Y = ak
		goto j
	}
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(eS))))
	eT = i6 + -48
	*(*int32)(unsafe.Add(a, uint32(aM))) = eT
	eU = q + 5
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7<<2)+uint32(_consts[14]))))
	if i8&4 == 0 {
		Y = ak
		goto j
	}
	eV = eT * 10
	*(*int32)(unsafe.Add(a, uint32(aM))) = eV
	i9 = int32(*(*int8)(unsafe.Add(a, uint32(eU))))
	*(*int32)(unsafe.Add(a, uint32(aM))) = (eV + i9 + -48) * aN
	bC = q + 6
	goto U
bw:
	if W < aJ {
		goto G
	}
	if 365 < W {
		goto G
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if !(4294966961 <= uint32(eW+-168)) {
		fi = c
		fj = r
		fk = g
		goto F
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(jb)
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(ja)
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(eW)
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(W)
	jc = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(jc)
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(r))) = 2578
	bD = r
	goto P
y:
	e5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e5 {
		goto V
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e6
	if e6 != 0 {
		goto V
	}
	Fn2323(m, am)
	a = m.M
V:
	if Z == 0 {
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e7 {
		goto s
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e8
	if e8 != 0 {
		goto s
	}
	Fn2323(m, Z)
	a = m.M
s:
	if an == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e9 {
		goto t
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fa
	if fa != 0 {
		goto t
	}
	Fn2323(m, an)
	a = m.M
t:
	if ao == 0 {
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fb {
		goto f
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fc
	if fc != 0 {
		goto f
	}
	Fn2323(m, ao)
	a = m.M
	goto f
W:
	an = h
	ao = e4
	goto y
as:
	aQ = Fn6540(m, l0, al)
	a = m.M
	if aQ == 0 {
		e4 = 0
		goto W
	}
	bE = al - av
	bF = Fn6540(m, l0, bE)
	a = m.M
	if bF == 0 {
		e4 = aQ
		goto W
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		bG = bF
		bH = al
		bI = bE
		bJ = aQ
		bK = e1
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e2 + 1
	bG = bF
	bH = al
	bI = bE
	bJ = aQ
	bK = e1
	goto z
}
func Fn6607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ez, D, bB, eA, eB, ar, eC, k, u, bC, bD, bE, bF, bG, a7, bH int32
	var bI, bJ, eD, bK, bL, eE, bM, a8, bN, O, c, e, H, I, l, b int32
	var bO, eF, bP, eG, bQ, a9, eH, eI, bR, eJ, bS, eK, bT, eL, bU, az int32
	var bV, bW, f, v, eM, eN, bX, eO, eP, bY, bZ, P, aA, eQ, b0, b1 int32
	var b2, b3, b4, eR, ba, bb, b5, eS, aB, b6, b7, aC, b8, b9, aD, eT int32
	var ca, eU, eV, cb, cc, Q, aE, eW, cd, ce, cf, cg, ch, eX, bc, bd int32
	var ci, eY, aF, cj, ck, aG, cl, cm, aH, eZ, aI, cn, co, cp, cq, cr int32
	var w, d, cs, e0, ct, e1, cu, be, e2, e3, cv, e4, cw, e5, cx, e6 int32
	var cy, aJ, cz, cA, h, cB, cC, e7, e8, aK, cD, e9, fa, cE, cF, R int32
	var aL, fb, cG, cH, cI, cJ, cK, fc, bf, bg, cL, fd, aM, cM, cN, aN int32
	var cO, cP, aO, fe, cQ, ff, fg, cR, cS, S, aP, fh, cT, cU, cV, cW int32
	var cX, fi, bh, bi, cY, fj, aQ, cZ, c0, aR, c1, c2, aS, fk, aT, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, as, bj, bk, aU, bl, dc, fl, dd int32
	var fm, de, bm, fn, fo, df, fp, dg, fq, dh, fr, di, aV, dj, dk, dl int32
	var dm, dn, do, fs, ft, dp, i, q, t, j, g, aj, aW, dq, dr, bn int32
	var ds, dt, T, ak, bo, n, U, V, W, o, aX, du, aY, at, fu, dv int32
	var fv, aZ, fw, fx, fy, dw, fz, fA, dx, fB, dy, fC, dz, dA, fD, a0 int32
	var fE, fF, fG, dB, fH, fI, dC, fJ, dD, fK, dE, dF, dG, bp, a1, dH int32
	var dI, dJ, fL, dK, a2, dL, dM, bq, J, x, X, Y, K, L, Z, dN int32
	var fM, a3, br, fN, fO, a4, fP, dO, au, aa, av, dP, dQ, dR, dS, E int32
	var F, ab, ac, ad, G, ae, al, a5, dT, dU, dV, dW, dX, dY, a6, dZ int32
	var d0, af, d1, d2, d3, d4, d5, d6, d7, y, A, B, z, N, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, aw, ei, ej, r int32
	var bs, C, p, s, bt, ek, bu, el, bv, em, bw, en, fQ, fR, eo, fS float64
	var fT, am, ep, fU, fV, an, ao, ap, bx, eq, aq, er, es, ax, ay, et float64
	var eu, by, bz, ev, bA, ew, ag, ah, ai float64
	var ex, ey int64
	_, _ = ft, fu
	ez = m.G0
	D = ez - 16
	m.G0 = D
	if l2 == 2 {
		goto E
	}
	bB = 2
	eA = Fn4626(m, 16919788, l2, bB, bB)
	a = m.M
	if eA != 0 {
		goto E
	}
	r = 0
a:
	m.G0 = D + 16
	return r
E:
	eB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ar = 0
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = Fn591(m, eC)
	a = m.M
	if k == ar {
		r = ar
		goto a
	}
	u = Fn591(m, eB)
	a = m.M
	if u != 0 {
		goto an
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		r = ar
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		r = ar
		goto a
	}
	Fn2323(m, k)
	a = m.M
	r = ar
	goto a
an:
	bE = Fn1784(m, 0)
	a = m.M
	if bE != 0 {
		goto ao
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto F
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto F
	}
	Fn2323(m, k)
	a = m.M
F:
	a7 = 0
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bH {
		r = a7
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	if bI == 0 {
		d5 = a7
		goto G
	}
	r = a7
	goto a
c:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto H
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto H
	}
	Fn2323(m, k)
	a = m.M
H:
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		goto I
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		goto I
	}
	Fn2323(m, u)
	a = m.M
I:
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	if ed != 0 {
		goto J
	}
	Fn2323(m, B)
	a = m.M
J:
	if N != 0 {
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto m
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ef
	if ef != 0 {
		goto m
	}
	Fn2323(m, A)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eg {
		goto n
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eh
	if eh != 0 {
		goto n
	}
	Fn2323(m, z)
	a = m.M
n:
	aw = 0
	if y == aw {
		r = aw
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ei {
		r = aw
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ej
	if ej != 0 {
		r = aw
		goto a
	}
	Fn2323(m, y)
	a = m.M
	r = aw
	goto a
K:
	y = d6
	A = d7
	B = c
	z = 0
	N = 1
	goto c
G:
	Fn2323(m, u)
	a = m.M
	r = d5
	goto a
ao:
	bJ = 4
	eD = *(*int32)(unsafe.Add(a, uint32(u+bJ)))
	bK = 112
	bL = *(*int32)(unsafe.Add(a, uint32(eD+bK)))
	eE = *(*int32)(unsafe.Add(a, uint32(k+bJ)))
	bM = *(*int32)(unsafe.Add(a, uint32(eE+bK)))
	bs = float64(0)
	a8 = 0
	bN = 1
	O = bN
	c = bE
	C = bs
	p = bs
	s = bs
	e = a8
	H = a8
	I = bN
	l = a8
d:
	b = m.T0[bM].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if b != 0 {
		goto e
	}
	bO = 0
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = *(*int32)(unsafe.Add(a, uint32(eF+88)))
	if bP == bO {
		bQ = bO
		goto ap
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = eG
ap:
	if bQ == 0 {
		goto e
	}
	a9 = 0
	eH = *(*int32)(unsafe.Add(a, _consts[132]))
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = *(*int32)(unsafe.Add(a, uint32(eI+88)))
	if bR == a9 {
		bS = a9
		goto aq
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = eJ
aq:
	eK = Fn4470(m, bS, eH)
	a = m.M
	if eK == 0 {
		d6 = a9
		d7 = b
		goto K
	}
	bT = 0
	eL = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = eL + 88
	az = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT
	if az == bT {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bW
	if bW != 0 {
		goto e
	}
	Fn2323(m, az)
	a = m.M
e:
	f = m.T0[bL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if f != 0 {
		goto ar
	}
	db = O
	as = b
	bj = e
	bk = l
	aU = f
	bl = base.B2i32(b == 0)
as:
	dc = 0
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = *(*int32)(unsafe.Add(a, uint32(fl+88)))
	if dd == dc {
		de = dc
		goto at
	}
	fm = *(*int32)(unsafe.Add(a, uint32(dd+4)))
	de = fm
at:
	if de == 0 {
		goto L
	}
	bm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[132]))
	fo = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*int32)(unsafe.Add(a, uint32(fo+88)))
	if df == bm {
		dg = bm
		goto au
	}
	fp = *(*int32)(unsafe.Add(a, uint32(df+4)))
	dg = fp
au:
	fq = Fn4470(m, dg, fn)
	a = m.M
	if fq != 0 {
		goto av
	}
	y = bm
	A = as
	B = c
	z = 0
	N = bl
	goto c
aw:
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto M
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d2
	if d2 != 0 {
		goto M
	}
	Fn2323(m, k)
	a = m.M
M:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		r = af
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		r = af
		goto a
	}
	d5 = af
	goto G
f:
	goto aw
g:
	al = Fn548(m, F, G)
	a = m.M
	if al != 0 {
		goto ax
	}
	y = 0
	A = F
	B = E
	z = G
	N = ae
	goto c
h:
	if H&1 != 0 {
		goto ay
	}
	dN = 0
	if Z == dN {
		E = x
		F = J
		ag = C
		ah = p
		ai = s
		ab = X
		ac = dN
		ad = Y
		G = K
		ae = L
		goto g
	}
	af = x
	goto f
az:
	J = i
	x = T
	X = ak
	Y = bo
	K = j
	L = g
	Z = 1
	goto h
aA:
	bq = 1
	if I&bq != 0 {
		J = as
		x = c
		X = bj
		Y = bk
		K = aU
		L = bq
		Z = bq
		goto h
	}
	af = c
	goto f
N:
	du = 4
	aY = *(*int32)(unsafe.Add(a, uint32(o+du)))
	at = *(*int32)(unsafe.Add(a, uint32(n+du)))
	fu = base.B2i32(at != 19603868)
	if at != 19603868 {
		goto O
	}
	if aY != 19603868 {
		goto O
	}
	dv = 8
	fQ = *(*float64)(unsafe.Add(a, uint32(o+dv)))
	fR = *(*float64)(unsafe.Add(a, uint32(n+dv)))
	ao = fQ
	ap = fR
j:
	bx = base.F64_mul(ao, ap)
	eq = Fn9433(m, ap, ao, base.F64_neg(bx))
	a = m.M
	aq = base.F64_add(s, bx)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aq)<<1) {
		goto P
	}
	er = base.F64_sub(aq, s)
	es = base.F64_add(base.F64_sub(bx, er), base.F64_sub(s, base.F64_sub(aq, er)))
	ax = base.F64_add(p, eq)
	ay = base.F64_add(es, ax)
	et = base.F64_sub(ay, ax)
	eu = base.F64_sub(ax, p)
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto Q
	}
	Fn2323(m, n)
	a = m.M
Q:
	by = base.F64_add(base.F64_add(C, base.F64_add(base.F64_sub(eq, eu), base.F64_sub(p, base.F64_sub(ax, eu)))), base.F64_add(base.F64_sub(es, et), base.F64_sub(ax, base.F64_sub(ay, et))))
	bp = 0
	a1 = 1
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dH {
		O = bp
		c = U
		C = by
		p = ay
		s = aq
		e = V
		H = a1
		I = a1
		l = W
		goto d
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dI
	if dI != 0 {
		O = bp
		c = U
		C = by
		p = ay
		s = aq
		e = V
		H = a1
		I = 1
		l = W
		goto d
	}
	Fn2323(m, o)
	a = m.M
	O = bp
	c = U
	C = by
	p = ay
	s = aq
	e = V
	H = a1
	I = 1
	l = W
	goto d
b:
	if t&1 != 0 {
		goto aB
	}
	T = c
	ak = q
o:
	bo = 0
	if I&1 != 0 {
		goto aC
	}
	if g == 0 {
		E = T
		F = i
		ag = C
		ah = p
		ai = s
		ab = ak
		ac = H
		ad = bo
		G = j
		ae = g
		goto g
	}
	af = T
	goto f
aD:
	dp = 1
	if db&dp == 0 {
		goto aA
	}
	i = as
	q = bj
	t = bk
	j = aU
	g = dp
	goto b
R:
	do = 0
	fs = *(*int32)(unsafe.Add(a, _consts[9]))
	ft = Fn4454(m, fs, 16874649, do)
	a = m.M
	y = do
	A = dl
	B = c
	z = dm
	N = dn
	goto c
ar:
	if b == 0 {
		c9 = b
		da = f
		goto S
	}
	if O&1 == 0 {
		goto aE
	}
	v = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if eM != 19610276 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if eN != 19610276 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	bX = D + 12
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	if b != 0 {
		goto aF
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	aD = -1
T:
	eT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if eT != 0 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	ca = D + 12
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	if f != 0 {
		goto aG
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	aH = -1
U:
	eZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if eZ != 0 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	bt = base.F64_mul(base.F64_convert_i32_s(aD), base.F64_convert_i32_s(aH))
	aI = aH * aD
	ek = base.F64_convert_i32_s(aI)
	if base.F64_eq(bt, ek) != 0 {
		goto aH
	}
	bu = base.F64_sub(ek, bt)
	if base.F64_ge(bu, float64(0)) != 0 {
		goto aI
	}
	el = base.F64_neg(bu)
aJ:
	if base.F64_le(base.F64_mul(el, float64(32)), base.F64_abs(bt)) == 0 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
aH:
	if 0 < e {
		goto aK
	}
	cn = base.B2i32(aI < -2147483648-e)
aL:
	if cn != 0 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	if cp != 0 {
		goto V
	}
	Fn2323(m, b)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		goto W
	}
	Fn2323(m, f)
	a = m.M
W:
	w = aI + e
aM:
	d = m.T0[bM].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if d != 0 {
		goto i
	}
	cs = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*int32)(unsafe.Add(a, uint32(e0+88)))
	if ct == cs {
		cu = cs
		goto aN
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	cu = e1
aN:
	if cu == 0 {
		goto i
	}
	be = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[132]))
	e3 = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = *(*int32)(unsafe.Add(a, uint32(e3+88)))
	if cv == be {
		cw = be
		goto aO
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = e4
aO:
	e5 = Fn4470(m, cw, e2)
	a = m.M
	if e5 == 0 {
		d6 = be
		d7 = d
		goto K
	}
	cx = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = e6 + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx
	if aJ == cx {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cz {
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cA
	if cA != 0 {
		goto i
	}
	Fn2323(m, aJ)
	a = m.M
i:
	h = m.T0[bL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if h != 0 {
		goto aP
	}
	cB = 1
	db = cB
	as = d
	bj = w
	bk = cB
	aU = h
	bl = base.B2i32(d == 0)
	goto as
S:
	dl = c9
	dm = da
	dn = 1
	goto R
aE:
	c8 = 0
	if I&1 != 0 {
		n = b
		U = c
		V = e
		W = l
		o = f
		aX = c8
		goto N
	}
	E = c
	F = b
	ag = C
	ah = p
	ai = s
	ab = e
	ac = H
	ad = l
	G = f
	ae = c8
	goto g
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+84)))
	bY = eP & 16777216
	if bY != 0 {
		P = b
		goto X
	}
	bZ = Fn509(m, b)
	a = m.M
	if bZ != 0 {
		P = bZ
		goto X
	}
	aD = -1
	goto T
X:
	aA = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if 15 < uint32(aA) {
		goto aQ
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aC = eQ * (1 - aA&3)
p:
	if bY != 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		goto q
	}
	Fn2323(m, P)
	a = m.M
q:
	aD = aC
	goto T
aQ:
	b0 = 3
	b1 = int32(uint32(aA) >> (uint(b0) % 32))
	b2 = aA & b0
	b3 = 1 - b2
	b4 = b1<<2 + P
	eR = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	ba = eR
	bb = b4 + 4
	b5 = b1 + -1
aR:
	if 4 <= uint32(ba) {
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	aB = eS | ba<<30
	b6 = b5 + -1
	if 0 < b6 {
		ba = aB
		bb = bb + -4
		b5 = b6
		goto aR
	}
	if aB < 0 {
		goto aS
	}
	aC = aB * b3
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(bX))) = b3
	aC = -1
	goto p
aS:
	if uint32(b2) < 2 {
		goto r
	}
	b7 = -2147483648
	if aB == b7 {
		aC = b7
		goto p
	}
	goto r
aG:
	eU = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+84)))
	cb = eV & 16777216
	if cb != 0 {
		Q = f
		goto Y
	}
	cc = Fn509(m, f)
	a = m.M
	if cc != 0 {
		Q = cc
		goto Y
	}
	aH = -1
	goto U
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if 15 < uint32(aE) {
		goto aT
	}
	eW = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	aG = eW * (1 - aE&3)
s:
	if cb != 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto t
	}
	Fn2323(m, Q)
	a = m.M
t:
	aH = aG
	goto U
aT:
	cd = 3
	ce = int32(uint32(aE) >> (uint(cd) % 32))
	cf = aE & cd
	cg = 1 - cf
	ch = ce<<2 + Q
	eX = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	bc = eX
	bd = ch + 4
	ci = ce + -1
aU:
	if 4 <= uint32(bc) {
		goto u
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bd)))
	aF = eY | bc<<30
	cj = ci + -1
	if 0 < cj {
		bc = aF
		bd = bd + -4
		ci = cj
		goto aU
	}
	if aF < 0 {
		goto aV
	}
	aG = aF * cg
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(ca))) = cg
	aG = -1
	goto s
aV:
	if uint32(cf) < 2 {
		goto u
	}
	ck = -2147483648
	if aF == ck {
		aG = ck
		goto s
	}
	goto u
aI:
	el = bu
	goto aJ
aK:
	cn = base.B2i32(e^2147483647 < aI)
	goto aL
aP:
	if d == 0 {
		c9 = d
		da = h
		goto S
	}
	cC = 1
	e7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if e7 != 19610276 {
		i = d
		q = w
		t = cC
		j = h
		g = v
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if e8 != 19610276 {
		i = d
		q = w
		t = cC
		j = h
		g = v
		goto b
	}
	aK = 1
	cD = D + 12
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	if d != 0 {
		goto aW
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	aO = -1
Z:
	fe = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if fe != 0 {
		i = d
		q = w
		t = aK
		j = h
		g = v
		goto b
	}
	cQ = D + 12
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	if h != 0 {
		goto aX
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	aS = -1
aa:
	fk = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if fk != 0 {
		i = d
		q = w
		t = aK
		j = h
		g = v
		goto b
	}
	bv = base.F64_mul(base.F64_convert_i32_s(aO), base.F64_convert_i32_s(aS))
	aT = aS * aO
	em = base.F64_convert_i32_s(aT)
	if base.F64_eq(bv, em) != 0 {
		goto aY
	}
	bw = base.F64_sub(em, bv)
	if base.F64_ge(bw, float64(0)) != 0 {
		goto aZ
	}
	en = base.F64_neg(bw)
a0:
	if base.F64_le(base.F64_mul(en, float64(32)), base.F64_abs(bv)) == 0 {
		i = d
		q = w
		t = aK
		j = h
		g = v
		goto b
	}
aY:
	if 0 < w {
		goto a1
	}
	c3 = base.B2i32(aT < -2147483648-w)
a2:
	if c3 != 0 {
		i = d
		q = w
		t = aK
		j = h
		g = v
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto ab
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		goto ab
	}
	Fn2323(m, d)
	a = m.M
ab:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto ac
	}
	Fn2323(m, h)
	a = m.M
ac:
	w = aT + w
	goto aM
aW:
	e9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+84)))
	cE = fa & 16777216
	if cE != 0 {
		R = d
		goto ad
	}
	cF = Fn509(m, d)
	a = m.M
	if cF != 0 {
		R = cF
		goto ad
	}
	aO = -1
	goto Z
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if 15 < uint32(aL) {
		goto a3
	}
	fb = *(*int32)(unsafe.Add(a, uint32(R+12)))
	aN = fb * (1 - aL&3)
v:
	if cE != 0 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto w
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto w
	}
	Fn2323(m, R)
	a = m.M
w:
	aO = aN
	goto Z
a3:
	cG = 3
	cH = int32(uint32(aL) >> (uint(cG) % 32))
	cI = aL & cG
	cJ = 1 - cI
	cK = cH<<2 + R
	fc = *(*int32)(unsafe.Add(a, uint32(cK+8)))
	bf = fc
	bg = cK + 4
	cL = cH + -1
a4:
	if 4 <= uint32(bf) {
		goto x
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bg)))
	aM = fd | bf<<30
	cM = cL + -1
	if 0 < cM {
		bf = aM
		bg = bg + -4
		cL = cM
		goto a4
	}
	if aM < 0 {
		goto a5
	}
	aN = aM * cJ
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(cD))) = cJ
	aN = -1
	goto v
a5:
	if uint32(cI) < 2 {
		goto x
	}
	cN = -2147483648
	if aM == cN {
		aN = cN
		goto v
	}
	goto x
aX:
	ff = *(*int32)(unsafe.Add(a, uint32(h+4)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+84)))
	cR = fg & 16777216
	if cR != 0 {
		S = h
		goto ae
	}
	cS = Fn509(m, h)
	a = m.M
	if cS != 0 {
		S = cS
		goto ae
	}
	aS = -1
	goto aa
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if 15 < uint32(aP) {
		goto a6
	}
	fh = *(*int32)(unsafe.Add(a, uint32(S+12)))
	aR = fh * (1 - aP&3)
y:
	if cR != 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c1 {
		goto z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c2
	if c2 != 0 {
		goto z
	}
	Fn2323(m, S)
	a = m.M
z:
	aS = aR
	goto aa
a6:
	cT = 3
	cU = int32(uint32(aP) >> (uint(cT) % 32))
	cV = aP & cT
	cW = 1 - cV
	cX = cU<<2 + S
	fi = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	bh = fi
	bi = cX + 4
	cY = cU + -1
a7:
	if 4 <= uint32(bh) {
		goto A
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aQ = fj | bh<<30
	cZ = cY + -1
	if 0 < cZ {
		bh = aQ
		bi = bi + -4
		cY = cZ
		goto a7
	}
	if aQ < 0 {
		goto a8
	}
	aR = aQ * cW
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cW
	aR = -1
	goto y
a8:
	if uint32(cV) < 2 {
		goto A
	}
	c0 = -2147483648
	if aQ == c0 {
		aR = c0
		goto y
	}
	goto A
aZ:
	en = bw
	goto a0
a1:
	c3 = base.B2i32(w^2147483647 < aT)
	goto a2
L:
	if bl != 0 {
		goto aD
	}
	dl = as
	dm = aU
	dn = 0
	goto R
av:
	dh = 0
	fr = *(*int32)(unsafe.Add(a, _consts[1]))
	di = fr + 88
	aV = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dh
	if aV == dh {
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dj {
		goto B
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dk
	if dk != 0 {
		goto B
	}
	Fn2323(m, aV)
	a = m.M
B:
	goto L
aB:
	aj = Fn1784(m, q)
	a = m.M
	if aj == 0 {
		y = 0
		A = i
		B = c
		z = j
		N = g
		goto c
	}
	aW = Fn547(m, c, aj)
	a = m.M
	if aW == 0 {
		y = aj
		A = i
		B = c
		z = j
		N = g
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto af
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto af
	}
	Fn2323(m, c)
	a = m.M
af:
	bn = 0
	ds = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ds {
		T = aW
		ak = bn
		goto o
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt
	if dt != 0 {
		T = aW
		ak = bn
		goto o
	}
	Fn2323(m, aj)
	a = m.M
	T = aW
	ak = bn
	goto o
aC:
	if g != 0 {
		goto az
	}
	n = i
	U = T
	V = ak
	W = bo
	o = j
	aX = g
	goto N
P:
	J = n
	x = U
	X = V
	Y = W
	K = o
	L = aX
	Z = 0
	goto h
ag:
	dJ = 0
	fL = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = fL + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ
	if a2 == dJ {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dL {
		goto C
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dM
	if dM != 0 {
		goto C
	}
	Fn2323(m, a2)
	a = m.M
C:
	goto P
O:
	if at != 19603868 {
		goto ah
	}
	if aY == 19610276 {
		goto a9
	}
	if aY != 19571784 {
		goto ah
	}
a9:
	eo = *(*float64)(unsafe.Add(a, uint32(n+8)))
	fv = m.G0
	aZ = fv - 16
	m.G0 = aZ
	if o != 0 {
		goto ba
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	am = float64(-1)
k:
	m.G0 = aZ + 16
	if base.F64_ne(am, float64(-1)) != 0 {
		ao = am
		ap = eo
		goto j
	}
	dx = 0
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	dy = *(*int32)(unsafe.Add(a, uint32(fB+88)))
	if dy == dx {
		dz = dx
		goto bb
	}
	fC = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	dz = fC
bb:
	if dz != 0 {
		goto ag
	}
	ao = float64(-1)
	ap = eo
	goto j
ah:
	dA = 0
	if aY != 19603868 {
		J = n
		x = U
		X = V
		Y = W
		K = o
		L = aX
		Z = dA
		goto h
	}
	if at == 19610276 {
		goto bc
	}
	if at != 19571784 {
		J = n
		x = U
		X = V
		Y = W
		K = o
		L = aX
		Z = dA
		goto h
	}
bc:
	ep = *(*float64)(unsafe.Add(a, uint32(o+8)))
	fD = m.G0
	a0 = fD - 16
	m.G0 = a0
	if n != 0 {
		goto bd
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	an = float64(-1)
l:
	m.G0 = a0 + 16
	if base.F64_ne(an, float64(-1)) != 0 {
		ao = ep
		ap = an
		goto j
	}
	dC = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	dD = *(*int32)(unsafe.Add(a, uint32(fJ+88)))
	if dD == dC {
		dE = dC
		goto be
	}
	fK = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	dE = fK
be:
	if dE != 0 {
		goto ag
	}
	ao = ep
	ap = float64(-1)
	goto j
ba:
	fw = *(*int32)(unsafe.Add(a, uint32(o+4)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+87))))
	if fx&1 == 0 {
		fy = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, fy, 16928100)
		a = m.M
		am = float64(-1)
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if !(15 < uint32(dw)) {
		fz = *(*int32)(unsafe.Add(a, uint32(o+12)))
		am = base.F64_convert_i32_s(fz * (1 - dw&3))
		goto k
	}
	fS = Fn1840(m, o, aZ+8)
	a = m.M
	ex = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	if !(ex < 1025) {
		fA = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, fA, 16799542)
		a = m.M
		am = float64(-1)
		goto k
	}
	fT = Fn9437(m, fS, base.I32_wrap_i64(ex))
	a = m.M
	am = fT
	goto k
bd:
	fE = *(*int32)(unsafe.Add(a, uint32(n+4)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE+87))))
	if fF&1 == 0 {
		fG = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, fG, 16928100)
		a = m.M
		an = float64(-1)
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if !(15 < uint32(dB)) {
		fH = *(*int32)(unsafe.Add(a, uint32(n+12)))
		an = base.F64_convert_i32_s(fH * (1 - dB&3))
		goto l
	}
	fU = Fn1840(m, n, a0+8)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if !(ey < 1025) {
		fI = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, fI, 16799542)
		a = m.M
		an = float64(-1)
		goto l
	}
	fV = Fn9437(m, fU, base.I32_wrap_i64(ey))
	a = m.M
	an = fV
	goto l
ay:
	bz = base.F64_add(p, s)
	ev = base.F64_sub(bz, p)
	fM = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	br = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[133])))
	if br == fM {
		goto bf
	}
	fN = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[133]))) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[134]))) = fO + -1
	au = br
ai:
	Fn2386(m, au)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(au+8))) = base.F64_add(bz, base.F64_add(C, base.F64_add(base.F64_sub(s, ev), base.F64_sub(p, base.F64_sub(bz, ev)))))
	aa = au
bg:
	if aa == 0 {
		y = 0
		A = J
		B = x
		z = K
		N = L
		goto c
	}
	av = Fn547(m, x, aa)
	a = m.M
	if av == 0 {
		y = aa
		A = J
		B = x
		z = K
		N = L
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dP {
		goto aj
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dQ
	if dQ != 0 {
		goto aj
	}
	Fn2323(m, x)
	a = m.M
aj:
	dR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dR {
		goto ak
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dS
	if dS != 0 {
		goto ak
	}
	Fn2323(m, aa)
	a = m.M
	if Z != 0 {
		af = av
		goto f
	}
	bA = float64(0)
	E = av
	F = J
	ag = bA
	ah = bA
	ai = bA
	ab = X
	ac = 0
	ad = Y
	G = K
	ae = L
	goto g
bf:
	a4 = Fn2589(m, 16)
	a = m.M
	if a4 == 0 {
		fP = Fn4493(m)
		a = m.M
		aa = fP
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = 19603868
	dO = *(*int32)(unsafe.Add(a, _consts[135]))
	if 1073741823 < dO {
		au = a4
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = dO + 1
	au = a4
	goto ai
ak:
	ew = float64(0)
	if Z != 0 {
		af = av
		goto f
	}
	E = av
	F = J
	ag = float64(0)
	ah = ew
	ai = ew
	ab = X
	ac = 0
	ad = Y
	G = K
	ae = L
	goto g
ax:
	a5 = Fn547(m, E, al)
	a = m.M
	if a5 == 0 {
		y = al
		A = F
		B = E
		z = G
		N = ae
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto al
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto al
	}
	Fn2323(m, E)
	a = m.M
al:
	if ae != 0 {
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto D
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto D
	}
	Fn2323(m, F)
	a = m.M
D:
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto am
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	if dY != 0 {
		goto am
	}
	Fn2323(m, G)
	a = m.M
am:
	a6 = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dZ {
		O = a6
		c = a5
		C = ag
		p = ah
		s = ai
		e = ab
		H = ac
		I = a6
		l = ad
		goto d
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d0
	if d0 != 0 {
		O = 0
		c = a5
		C = ag
		p = ah
		s = ai
		e = ab
		H = ac
		I = a6
		l = ad
		goto d
	}
	Fn2323(m, al)
	a = m.M
	O = 0
	c = a5
	C = ag
	p = ah
	s = ai
	e = ab
	H = ac
	I = a6
	l = ad
	goto d
}
func Fn7891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eq, b, er, bT, af, bU, p, r, bV, av, a3, bW, bX, ag, es, et int32
	var eu, t, ev, ew, ex, bY, ey, h, ez, aw, eA, ax, eB, bZ, ay, eC int32
	var a4, J, b0, b1, b2, b3, a5, b4, b5, b6, a6, b7, b8, eD, ah, b9 int32
	var eE, eF, ca, a7, u, cb, eG, az, eH, eI, eJ, aA, a8, eK, cc, eL int32
	var cd, ce, a9, ba, cf, bb, K, L, cg, eM, eN, j, eO, aB, eP, aC int32
	var eQ, ch, aD, eR, bc, N, ci, cj, ck, cl, bd, cm, cn, co, be, cp int32
	var cq, eS, ai, cr, eT, eU, eV, v, eW, eX, eY, cs, eZ, bf, ct, bg int32
	var aj, O, cu, e0, e1, k, e2, aE, e3, aF, e4, cv, aG, e5, bh, P int32
	var cw, cx, cy, cz, bi, cA, cB, cC, bj, cD, cE, e6, ak, cF, e7, e8 int32
	var e9, w, fa, fb, fc, cG, fd, bk, cH, bl, aH, Q, fe, ff, l, fg int32
	var aI, fh, aJ, fi, cI, aK, fj, bm, R, cJ, cK, cL, cM, bn, cN, cO int32
	var cP, bo, cQ, cR, fk, al, cS, fl, fm, fn, x, fo, fp, fq, cT, fr int32
	var bp, cU, cV, bq, cW, cX, br, cY, fs, S, T, y, o, d, z, A int32
	var bs, bt, aL, aM, ft, fu, fv, fw, B, cZ, aN, fx, fy, g, fz, aO int32
	var fA, aP, fB, c0, aQ, fC, bu, U, c1, c2, c3, c4, bv, c5, c6, c7 int32
	var bw, c8, c9, fD, am, bx, s, by, da, C, D, E, F, G, H, db int32
	var bz, V, W, X, Y, Z, aa, an, ab, ao, ap, bA, bB, bC, dc, dd int32
	var fE, de, df, fF, fG, fH, aR, fI, aS, bD, bE, fJ, aT, dg, dh, di int32
	var fK, bF, fL, fM, fN, ac, dj, bG, ad, aU, bH, bI, aV, aW, fO, dk int32
	var fP, fQ, dl, fR, dm, aq, bJ, fS, dn, do, aX, dp, dq, aY, dr, ds int32
	var dt, bK, fT, du, dv, fU, dw, bL, fV, e, dx, dy, dz, fW, fX, dA int32
	var fY, f, dB, ar, dC, dD, dE, dF, dG, as, fZ, aZ, bM, f0, f1, dH int32
	var dI, dJ, f2, dK, f3, dL, dM, bN, dN, dO, f4, dP, dQ, f5, f6, n int32
	var dR, dS, dT, dU, dV, dW, dX, dY, f7, dZ, f8, d0, bO, f9, q, d1 int32
	var d2, d3, d4, ga, d5, gb, d6, bP, gc, ae, d7, d8, gd, d9, ea, ge int32
	var gf, i, gg, gh, eb, a0, ec, a1, bQ, ed, I, gi, bR, ee, a2, ef int32
	var eg, eh, ei, ej, ek, el, em, bS, en, eo, ep, at, au, c int32
	_, _, _, _, _, _, _ = ey, eZ, fd, fr, fG, f6, gf
	eq = m.G0
	b = eq - 160
	m.G0 = b
	if l3 != 0 {
		goto N
	}
	bT = 0
O:
	if l3 != 0 {
		goto w
	}
	if l1 == 0 {
		goto w
	}
	if uint32(l2+-1) < 8 {
		p = l1
		goto P
	}
w:
	af = 0
	bU = Fn4625(m, l1, l2, af, l3, 19904516, 1, 8, af, af, b+112)
	a = m.M
	if bU == af {
		c = af
		goto a
	}
	p = bU
P:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	bV = 19619644
	av = 1
	a3 = -1
	bW = bT + l2
	bX = bW + a3
	if bX != 0 {
		goto Q
	}
	a9 = a3
	ba = 16848548
x:
	cf = 0
	S = bV
	T = av
	y = 0
	o = a9
	d = ba
	z = cf
	A = cf
f:
	bs = 0
	if r == bs {
		B = bs
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	if aL == 0 {
		B = bs
		goto e
	}
	aM = 1
	ft = *(*int32)(unsafe.Add(a, uint32(aL+132)))
	if ft != 0 {
		B = aM
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aL+64)))
	if fu != 0 {
		B = aM
		goto e
	}
	if bt == 19579228 {
		B = aM
		goto e
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aL+72)))
	if fv != 0 {
		B = aM
		goto e
	}
	fw = Fn2866(m, bt, 19579228)
	a = m.M
	B = base.B2i32(fw != 0)
e:
	if B == 0 {
		goto R
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		g = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ + 1
	g = r
y:
	if d&3 == 0 {
		U = d
		goto g
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fz != 0 {
		goto S
	}
	bx = d - d
T:
	if bx == 0 {
		goto U
	}
	s = 0
	by = s
	da = s
	C = s
	D = s
	E = s
	F = s
	G = s
	H = s
V:
	db = d + by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	switch bz + -97 {
	case 0:
		goto W
	case 1:
		goto X
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 18, 20, 21:
		goto s
	case 17:
		goto Y
	case 19:
		goto Z
	case 22:
		goto aa
	case 23:
		an = 1
		ab = C
		ao = D
		ap = E
		bA = F
		bB = G
		bC = H
		goto ab
	default:
	}
	if bz != 43 {
		goto s
	}
	V = C
	W = D
	X = E
	Y = 1
	Z = G
	aa = H
h:
	an = da
	ab = V
	ao = W
	ap = X
	bA = Y
	bB = Z
	bC = aa
ab:
	dc = base.I32_extend8_s(bz)
	dd = Fn9533(m, db+1, dc)
	a = m.M
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if fE == dc&255 {
		goto ac
	}
	de = 0
ad:
	if de != 0 {
		goto s
	}
	df = by + 1
	if bx == df {
		goto ae
	}
	by = df
	da = an
	C = ab
	D = ao
	E = ap
	F = bA
	G = bB
	H = bC
	goto V
N:
	er = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	bT = er
	goto O
a:
	m.G0 = b + 160
	return c
z:
	L = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if L != 0 {
		goto af
	}
	bg = bb
	aj = 0
ag:
	O = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if O == 0 {
		bl = bg
		aH = 0
		goto A
	}
	cu = 0
	if O == 19619644 {
		bk = cu
		goto B
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0+87))))
	if e1&16 == 0 {
		goto ah
	}
	k = Fn3380(m, O, b+148)
	a = m.M
	if k == 0 {
		goto ai
	}
	if k&3 == 0 {
		P = k
		goto i
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if e2 != 0 {
		goto aj
	}
	cF = k - k
ak:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cF == e7 {
		bk = k
		goto B
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, e8, 16842662)
	a = m.M
ai:
	c = 0
	goto a
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ag != 0 {
		goto al
	}
	a7 = bX
	u = 16848548
am:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb != 0 {
		goto an
	}
	bb = a7
	K = -1
	goto z
al:
	es = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+87))))
	if et&16 != 0 {
		goto ao
	}
	eu = m.G0
	t = eu - 16
	m.G0 = t
	ev = *(*int32)(unsafe.Add(a, _consts[10]))
	if ag != 19619644 {
		goto ap
	}
	bY = 16896318
aq:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 17028648
	*(*int32)(unsafe.Add(a, uint32(t))) = 16865454
	ey = Fn4454(m, ev, 16823403, t)
	a = m.M
	m.G0 = t + 16
	c = 0
	goto a
ao:
	h = Fn3380(m, ag, b+148)
	a = m.M
	if h == 0 {
		goto ar
	}
	if h&3 == 0 {
		J = h
		goto j
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ez != 0 {
		goto as
	}
	b9 = h - h
at:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == eE {
		goto au
	}
	eF = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, eF, 16842662)
	a = m.M
ar:
	c = 0
	goto a
ap:
	ew = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	bY = ex
	goto aq
au:
	ca = bW + -2
	if ca == 0 {
		a9 = a3
		ba = h
		goto x
	}
	a7 = ca
	u = h
	goto am
k:
	b9 = ah - h
	goto at
j:
	b0 = J + -5
	b1 = J + -4
av:
	b2 = 4
	b3 = b0 + b2
	a5 = b1 + b2
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	b5 = -2139062144
	if (16843008-b4|b4)&b5 == b5 {
		b0 = b3
		b1 = a5
		goto av
	}
	b6 = b3
	a6 = a5
aw:
	b7 = 1
	b8 = b6 + b7
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if eD != 0 {
		b6 = b8
		a6 = a6 + b7
		goto aw
	}
	ah = b8
	goto k
as:
	aw = h + 1
	if aw&3 == 0 {
		J = aw
		goto j
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if eA == 0 {
		ah = aw
		goto k
	}
	ax = h + 2
	if ax&3 == 0 {
		J = ax
		goto j
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if eB == 0 {
		ah = ax
		goto k
	}
	bZ = 3
	ay = h + bZ
	if ay&bZ == 0 {
		J = ay
		goto j
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if eC == 0 {
		ah = ay
		goto k
	}
	a4 = h + 4
	if a4&3 != 0 {
		ah = a4
		goto k
	}
	J = a4
	goto j
an:
	eG = m.G0
	az = eG - 16
	m.G0 = az
	eH = Fn1789(m, cb, az+12)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if eI == 0 {
		aA = eH
		goto ax
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eJ, 16788227)
	a = m.M
	aA = -1
ax:
	m.G0 = az + 16
	if aA != -1 {
		goto ay
	}
	a8 = 0
	eK = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*int32)(unsafe.Add(a, uint32(eK+88)))
	if cc == a8 {
		cd = a8
		goto az
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	cd = eL
az:
	if cd != 0 {
		c = a8
		goto a
	}
ay:
	ce = a7 + -1
	if ce != 0 {
		bb = ce
		K = aA
		goto z
	}
	a9 = aA
	ba = u
	goto x
af:
	cg = 0
	if L == 19619644 {
		bf = cg
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+87))))
	if eN&16 == 0 {
		goto aA
	}
	j = Fn3380(m, L, b+148)
	a = m.M
	if j == 0 {
		goto aB
	}
	if j&3 == 0 {
		N = j
		goto l
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eO != 0 {
		goto aC
	}
	cr = j - j
aD:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cr == eT {
		bf = j
		goto C
	}
	eU = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, eU, 16842662)
	a = m.M
aB:
	c = 0
	goto a
C:
	ct = bb + -1
	if ct != 0 {
		bg = ct
		aj = bf
		goto ag
	}
	S = 19619644
	T = av
	y = bf
	o = K
	d = u
	z = 0
	A = cg
	goto f
aA:
	eV = m.G0
	v = eV - 16
	m.G0 = v
	eW = *(*int32)(unsafe.Add(a, _consts[10]))
	if L != 19619644 {
		goto aE
	}
	cs = 16896318
aF:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(v))) = 16865454
	eZ = Fn4454(m, eW, 16823403, v)
	a = m.M
	m.G0 = v + 16
	c = 0
	goto a
m:
	cr = ai - j
	goto aD
l:
	ci = N + -5
	cj = N + -4
aG:
	ck = 4
	cl = ci + ck
	bd = cj + ck
	cm = *(*int32)(unsafe.Add(a, uint32(bd)))
	cn = -2139062144
	if (16843008-cm|cm)&cn == cn {
		ci = cl
		cj = bd
		goto aG
	}
	co = cl
	be = bd
aH:
	cp = 1
	cq = co + cp
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if eS != 0 {
		co = cq
		be = be + cp
		goto aH
	}
	ai = cq
	goto m
aC:
	aB = j + 1
	if aB&3 == 0 {
		N = aB
		goto l
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eP == 0 {
		ai = aB
		goto m
	}
	aC = j + 2
	if aC&3 == 0 {
		N = aC
		goto l
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eQ == 0 {
		ai = aC
		goto m
	}
	ch = 3
	aD = j + ch
	if aD&ch == 0 {
		N = aD
		goto l
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eR == 0 {
		ai = aD
		goto m
	}
	bc = j + 4
	if bc&3 != 0 {
		ai = bc
		goto m
	}
	N = bc
	goto l
aE:
	eX = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+12)))
	cs = eY
	goto aF
A:
	Q = *(*int32)(unsafe.Add(a, uint32(p+20)))
	if Q != 0 {
		goto aI
	}
	cV = bl
	bq = 0
aJ:
	cW = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if cW != 0 {
		goto aK
	}
	cY = 1
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(p+28)))
	S = fs
	T = cY
	y = aj
	o = K
	d = u
	z = aH
	A = bq
	goto f
B:
	cH = bg + -1
	if cH != 0 {
		bl = cH
		aH = bk
		goto A
	}
	S = 19619644
	T = av
	y = aj
	o = K
	d = u
	z = bk
	A = cu
	goto f
ah:
	e9 = m.G0
	w = e9 - 16
	m.G0 = w
	fa = *(*int32)(unsafe.Add(a, _consts[10]))
	if O != 19619644 {
		goto aM
	}
	cG = 16896318
aN:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(w))) = 16865454
	fd = Fn4454(m, fa, 16823403, w)
	a = m.M
	m.G0 = w + 16
	c = 0
	goto a
n:
	cF = ak - k
	goto ak
i:
	cw = P + -5
	cx = P + -4
aO:
	cy = 4
	cz = cw + cy
	bi = cx + cy
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	cB = -2139062144
	if (16843008-cA|cA)&cB == cB {
		cw = cz
		cx = bi
		goto aO
	}
	cC = cz
	bj = bi
aP:
	cD = 1
	cE = cC + cD
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if e6 != 0 {
		cC = cE
		bj = bj + cD
		goto aP
	}
	ak = cE
	goto n
aj:
	aE = k + 1
	if aE&3 == 0 {
		P = aE
		goto i
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if e3 == 0 {
		ak = aE
		goto n
	}
	aF = k + 2
	if aF&3 == 0 {
		P = aF
		goto i
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e4 == 0 {
		ak = aF
		goto n
	}
	cv = 3
	aG = k + cv
	if aG&cv == 0 {
		P = aG
		goto i
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e5 == 0 {
		ak = aG
		goto n
	}
	bh = k + 4
	if bh&3 != 0 {
		ak = bh
		goto n
	}
	P = bh
	goto i
aM:
	fb = *(*int32)(unsafe.Add(a, uint32(O+4)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+12)))
	cG = fc
	goto aN
aI:
	if Q != 19619644 {
		goto aQ
	}
	bp = 0
aR:
	cU = bl + -1
	if cU != 0 {
		cV = cU
		bq = bp
		goto aJ
	}
	S = 19619644
	T = av
	y = aj
	o = K
	d = u
	z = aH
	A = bp
	goto f
aQ:
	fe = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+87))))
	if ff&16 == 0 {
		goto aS
	}
	l = Fn3380(m, Q, b+148)
	a = m.M
	if l == 0 {
		goto aT
	}
	if l&3 == 0 {
		R = l
		goto o
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if fg != 0 {
		goto aU
	}
	cS = l - l
aV:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cS == fl {
		bp = l
		goto aR
	}
	fm = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, fm, 16842662)
	a = m.M
aT:
	c = 0
	goto a
aS:
	fn = m.G0
	x = fn - 16
	m.G0 = x
	fo = *(*int32)(unsafe.Add(a, _consts[10]))
	if Q != 19619644 {
		goto aW
	}
	cT = 16896318
aX:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 17028286
	*(*int32)(unsafe.Add(a, uint32(x))) = 16865454
	fr = Fn4454(m, fo, 16823403, x)
	a = m.M
	m.G0 = x + 16
	c = 0
	goto a
p:
	cS = al - l
	goto aV
o:
	cJ = R + -5
	cK = R + -4
aY:
	cL = 4
	cM = cJ + cL
	bn = cK + cL
	cN = *(*int32)(unsafe.Add(a, uint32(bn)))
	cO = -2139062144
	if (16843008-cN|cN)&cO == cO {
		cJ = cM
		cK = bn
		goto aY
	}
	cP = cM
	bo = bn
aZ:
	cQ = 1
	cR = cP + cQ
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if fk != 0 {
		cP = cR
		bo = bo + cQ
		goto aZ
	}
	al = cR
	goto p
aU:
	aI = l + 1
	if aI&3 == 0 {
		R = aI
		goto o
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if fh == 0 {
		al = aI
		goto p
	}
	aJ = l + 2
	if aJ&3 == 0 {
		R = aJ
		goto o
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fi == 0 {
		al = aJ
		goto p
	}
	cI = 3
	aK = l + cI
	if aK&cI == 0 {
		R = aK
		goto o
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fj == 0 {
		al = aK
		goto p
	}
	bm = l + 4
	if bm&3 != 0 {
		al = bm
		goto p
	}
	R = bm
	goto o
aW:
	fp = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+12)))
	cT = fq
	goto aX
aK:
	cX = 0
	br = Fn2345(m, cW)
	a = m.M
	if br < cX {
		c = cX
		goto a
	}
	if cV == 1 {
		S = bV
		T = br
		y = aj
		o = K
		d = u
		z = aH
		A = bq
		goto f
	}
	cY = br
	goto aL
q:
	Fn2323(m, au)
	a = m.M
	c = at
	goto a
b:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[1]))
	eb = gh + 88
	a0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	ec = 0
	a1 = Fn920(m, 19708336, b+156, -2147483647, ec)
	a = m.M
	if a0 == ec {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ed = bQ + 88
	I = *(*int32)(unsafe.Add(a, uint32(ed)))
	if I != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = a0
D:
	if a1 == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ek
	if ek != 0 {
		goto t
	}
	Fn2323(m, a1)
	a = m.M
t:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto E
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto E
	}
	Fn2323(m, i)
	a = m.M
E:
	bS = 0
	if f == bS {
		c = bS
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		c = bS
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	ep = 0
	if eo != 0 {
		c = ep
		goto a
	}
	at = ep
	au = f
	goto q
F:
	if bG == 0 {
		dY = 28
		goto a1
	}
	dW = aV | aW | aU
	if base.B2i32(dW == 0)&bH == 1 {
		goto a2
	}
	if dW != 0 {
		goto a3
	}
	dX = 32
a4:
	dY = dX
a1:
	f7 = *(*int32)(unsafe.Add(a, uint32(bK+dY)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dZ = b + 64
	f8 = m.G0
	d0 = 16
	bO = f8 - d0
	m.G0 = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dZ
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn910(m, f9, f7, 16873797, dZ)
	a = m.M
	m.G0 = bO + d0
	if q == 0 {
		i = e
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto G
	}
	Fn2323(m, e)
	a = m.M
G:
	if ad == 0 {
		goto a5
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d3 <= 1073741823 {
		goto a6
	}
	c = q
	goto a
c:
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if dR <= 1073741823 {
		goto a7
	}
	c = 0
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	f5 = *(*int32)(unsafe.Add(a, _consts[10]))
	f6 = Fn4454(m, f5, 16962181, b)
	a = m.M
	n = aN
	goto c
R:
	aN = Fn7427(m, r)
	a = m.M
	if aN == 0 {
		c = 0
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx+87))))
	if fy&24 == 0 {
		goto a8
	}
	g = aN
	goto y
u:
	if aV+aW+bI+aU < 2 {
		goto a9
	}
	fO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, fO, 16910660)
	a = m.M
	n = g
	goto c
U:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(ac)
	dj = 1
	bG = dj
	ad = ac
	aU = ac
	bH = dj
	bI = ac
	aV = ac
	aW = ac
	goto u
r:
	bx = am - d
	goto T
g:
	c1 = U + -5
	c2 = U + -4
ba:
	c3 = 4
	c4 = c1 + c3
	bv = c2 + c3
	c5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	c6 = -2139062144
	if (16843008-c5|c5)&c6 == c6 {
		c1 = c4
		c2 = bv
		goto ba
	}
	c7 = c4
	bw = bv
bb:
	c8 = 1
	c9 = c7 + c8
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if fD != 0 {
		c7 = c9
		bw = bw + c8
		goto bb
	}
	am = c9
	goto r
S:
	aO = d + 1
	if aO&3 == 0 {
		U = aO
		goto g
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fA == 0 {
		am = aO
		goto r
	}
	aP = d + 2
	if aP&3 == 0 {
		U = aP
		goto g
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if fB == 0 {
		am = aP
		goto r
	}
	c0 = 3
	aQ = d + c0
	if aQ&c0 == 0 {
		U = aQ
		goto g
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if fC == 0 {
		am = aQ
		goto r
	}
	bu = d + 4
	if bu&3 != 0 {
		am = bu
		goto r
	}
	U = bu
	goto g
ae:
	if an != 0 {
		goto bc
	}
	aR = b + 148
bd:
	if ab == 0 {
		aS = aR
		goto be
	}
	fI = 114
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(fI)
	aS = aR + 1
be:
	bD = 0
	bE = base.B2i32(bC != bD)
	if ao == bD {
		aT = aS
		goto bf
	}
	fJ = 119
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(fJ)
	aT = aS + 1
bf:
	dg = base.B2i32(bB != bD) & bE
	dh = 0
	di = base.B2i32(ab == dh)
	if ap == dh {
		bF = aT
		goto bg
	}
	fK = 97
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(fK)
	bF = aT + 1
bg:
	if bA == 0 {
		goto bh
	}
	fL = 43
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(fL)
	if dg != 0 {
		goto H
	}
	bG = 0
	ad = bE
	aU = an
	bH = di
	bI = ab
	aV = ao
	aW = ap
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	fF = *(*int32)(unsafe.Add(a, _consts[9]))
	fG = Fn4454(m, fF, 17027473, b+96)
	a = m.M
	n = g
	goto c
X:
	V = C
	W = D
	X = E
	Y = F
	Z = G
	aa = 1
	goto h
Z:
	V = C
	W = D
	X = E
	Y = F
	Z = 1
	aa = H
	goto h
W:
	V = C
	W = D
	X = 1
	Y = F
	Z = G
	aa = H
	goto h
aa:
	V = C
	W = 1
	X = E
	Y = F
	Z = G
	aa = H
	goto h
Y:
	V = 1
	W = D
	X = E
	Y = F
	Z = G
	aa = H
	goto h
ac:
	de = dd
	goto ad
bc:
	fH = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(fH)
	aR = b + 149
	goto bd
H:
	fN = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, fN, 16911852)
	a = m.M
	n = g
	goto c
bh:
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fM)
	if dg != 0 {
		goto H
	}
	bG = 1
	ad = bE
	aU = an
	bH = di
	bI = ab
	aV = ao
	aW = ap
	goto u
a9:
	dk = ad ^ 1
	if base.B2i32(y == 0)|dk == 0 {
		fP = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, fP, 16788928)
		a = m.M
		n = g
		goto c
	}
	if base.B2i32(z == 0)|dk == 0 {
		fQ = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, fQ, 16788652)
		a = m.M
		n = g
		goto c
	}
	dl = ad ^ 1
	if base.B2i32(A == 0)|dl == 0 {
		fR = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, fR, 16789131)
		a = m.M
		n = g
		goto c
	}
	if base.B2i32(o != 1)|dl != 0 {
		goto bi
	}
	dm = *(*int32)(unsafe.Add(a, _consts[136]))
	aq = Fn3310(m, 16927421)
	a = m.M
	if aq != 0 {
		goto bj
	}
	dt = -1
bk:
	if dt < 0 {
		n = g
		goto c
	}
bi:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	fT = *(*int32)(unsafe.Add(a, uint32(bK+48)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	if T != 0 {
		goto bl
	}
	du = 19571624
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 148
	dv = b + 80
	fU = m.G0
	dw = 16
	bL = fU - dw
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dv
	fV = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn910(m, fV, fT, 16963282, dv)
	a = m.M
	m.G0 = bL + dw
	if e == 0 {
		n = g
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		goto I
	}
	Fn2323(m, g)
	a = m.M
I:
	dz = Fn9540(m, d)
	a = m.M
	if -1 < dz {
		goto bn
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, fX, 16876201)
	a = m.M
	f = fW
bo:
	if f == 0 {
		i = e
		goto b
	}
	if -1 < o {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	dB = 0
	ar = Fn920(m, 19705244, b+156, -2147483647, dB)
	a = m.M
	if ar == dB {
		i = e
		goto b
	}
	dC = Fn2345(m, ar)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		goto J
	}
	Fn2323(m, ar)
	a = m.M
J:
	if dC < 0 {
		i = e
		goto b
	}
	if dC != 0 {
		goto bq
	}
	dF = 19571624
br:
	dG = dF
bs:
	as = Fn2349(m, e, 19704572)
	a = m.M
	if as == 0 {
		i = e
		goto b
	}
	fZ = m.G0
	aZ = fZ - 16
	m.G0 = aZ
	bM = Fn1789(m, as, aZ+12)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if f0 == 0 {
		goto bt
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, f1, 16876685)
	a = m.M
bt:
	m.G0 = aZ + 16
	dH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dH {
		goto K
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dI
	if dI != 0 {
		goto K
	}
	Fn2323(m, as)
	a = m.M
K:
	if bM != -1 {
		goto bu
	}
	dJ = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = *(*int32)(unsafe.Add(a, uint32(f2+88)))
	if dK == dJ {
		dL = dJ
		goto bv
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(dK+4)))
	dL = f3
bv:
	if dL != 0 {
		i = e
		goto b
	}
bu:
	dM = 131072
	if dM < bM {
		goto bw
	}
	bN = dM
bx:
	dN = 8388608
	if bN < dN {
		goto by
	}
	dO = dN
bz:
	dU = dG
	dV = dO
	goto F
bj:
	bJ = 0
	fS = *(*int32)(unsafe.Add(a, _consts[136]))
	if dm != 0 {
		goto bA
	}
	dn = fS
bB:
	do = 0
	aX = Fn3700(m, aq, dn, 1, do, do)
	a = m.M
	if aX != 0 {
		goto bC
	}
	aY = -1
v:
	dr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dr {
		goto L
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ds
	if ds != 0 {
		goto L
	}
	Fn2323(m, aq)
	a = m.M
L:
	dt = aY
	goto bk
bC:
	dp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dp {
		aY = bJ
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dq
	if dq != 0 {
		aY = bJ
		goto v
	}
	Fn2323(m, aX)
	a = m.M
	aY = bJ
	goto v
bA:
	dn = dm
	goto bB
bl:
	du = 19571608
	goto bm
bn:
	dA = 0
	fY = Fn3308(m, d, dz, 1, dA, dA)
	a = m.M
	f = fY
	goto bo
bD:
	if o != 0 {
		dU = 19571624
		dV = o
		goto F
	}
	if ad != 0 {
		goto bE
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, f4, 16963599)
	a = m.M
	i = e
	goto b
bp:
	if o != 1 {
		goto bD
	}
	dG = 19571608
	goto bs
bq:
	dF = 19571608
	goto br
bw:
	bN = bM
	goto bx
by:
	dO = bN
	goto bz
bE:
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		c = e
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	if dQ == 0 {
		at = e
		au = f
		goto q
	}
	c = e
	goto a
a7:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	dT = 0
	if dS != 0 {
		c = dT
		goto a
	}
	at = dT
	au = n
	goto q
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ge = *(*int32)(unsafe.Add(a, _consts[9]))
	gf = Fn4454(m, ge, 17027454, b+16)
	a = m.M
	i = e
	goto b
a3:
	dX = 36
	goto a4
a5:
	ga = *(*int32)(unsafe.Add(a, uint32(bK+60)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	d5 = b + 32
	gb = m.G0
	d6 = 16
	bP = gb - d6
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = d5
	gc = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = Fn910(m, gc, ga, 16963152, d5)
	a = m.M
	m.G0 = bP + d6
	if ae != 0 {
		goto bF
	}
	i = q
	goto b
a6:
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 == 0 {
		at = q
		au = f
		goto q
	}
	c = q
	goto a
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		goto M
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		goto M
	}
	Fn2323(m, q)
	a = m.M
M:
	gd = Fn2355(m, ae, 19716668, f)
	a = m.M
	if gd < 0 {
		i = ae
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		c = ae
		goto a
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea == 0 {
		at = ae
		au = f
		goto q
	}
	c = ae
	goto a
d:
	goto D
a0:
	gi = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if gi == 0 {
		goto bG
	}
	bR = bQ + 88
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(bR))) = ee
	Fn1187(m, I, a0)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = I
	if a2 == ee {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eg
	if eg != 0 {
		goto d
	}
	Fn2323(m, a2)
	a = m.M
	goto D
bG:
	*(*int32)(unsafe.Add(a, uint32(bQ+88))) = a0
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto d
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto d
	}
	Fn2323(m, I)
	a = m.M
	goto d
}
func Fn8025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var em, d, aS, en, aT, eo, ap, bJ, bK, ep, eq, er, bL, es, et, eu int32
	var ev, ew, aq, ex, ey, bM, ez, eA, b, eB, bN, eC, eD, Z, aU, bO int32
	var bP, aa, bQ, eE, eF, eG, eH, eI, eJ, N, eK, eL, eM, eN, eO, eP int32
	var eQ, bR, bS, bT, eR, eS, bU, bV, eT, bW, aV, eU, aW, eV, eW, eX int32
	var aX, eY, eZ, bX, bY, e0, g, e1, ar, e2, e3, e4, e5, e6, F, bZ int32
	var e7, b0, ab, aY, s, b1, aZ, e8, a0, e9, a1, fa, as, fb, fc, fd int32
	var fe, ff, G, b2, fg, b3, ac, a2, t, b4, b5, fh, fi, fj, O, fk int32
	var fl, fm, fn, fo, fp, fq, b6, b7, b8, fr, fs, b9, ca, ft, cb, a3 int32
	var fu, a4, fv, fw, fx, a5, fy, fz, cc, fA, cd, u, c, a6, fB, fC int32
	var ce, at, a7, fD, fE, a8, au, fF, fG, P, fH, cf, cg, a9, fI, ch int32
	var ba, fJ, fK, ad, bb, fL, ci, cj, ck, fM, h, cl, cm, fN, fO, fP int32
	var v, w, ae, cn, co, fQ, af, cp, cq, cr, cs, fR, ct, cu, fS, fT int32
	var fU, cv, cw, av, Q, R, cx, fV, fW, bc, aw, fX, cy, bd, be, bf int32
	var cz, S, cA, ag, H, cB, fY, cC, fZ, cD, ax, k, f0, f1, f2, cE int32
	var cF, f3, f4, cG, f5, f6, ay, cH, cI, az, f7, f8, aA, cJ, cK, aB int32
	var f9, ga, gb, bg, gc, aC, gd, ge, gf, gg, gh, I, cL, gi, cM, ah int32
	var bh, J, cN, aD, aE, bi, gj, bj, gk, T, gl, cO, cP, bk, gm, cQ int32
	var bl, gn, gp, ai, bm, gq, cR, cS, cT, gr, i, cU, cV, gs, gt, gu int32
	var x, y, aj, cW, cX, gv, ak, cY, cZ, c0, c1, gw, c2, c3, gx, gy int32
	var gz, c4, c5, c6, c7, gA, gB, q, gC, U, c8, gD, gE, c9, bn, gF int32
	var al, V, gG, l, aF, gH, bo, da, gI, gJ, gK, db, dc, bp, dd, gL int32
	var gM, K, r, bq, de, df, br, gN, gO, dg, gP, bs, gQ, am, dh, aG int32
	var aH, gR, gS, di, L, dj, dk, dl, dm, bt, dn, gT, do, gU, f, dp int32
	var z, aI, dq, gV, gW, dr, gX, ds, bu, gY, gZ, bv, aJ, dt, du, g0 int32
	var dv, A, g1, g2, g3, g4, bw, dw, g5, aK, g6, g7, g8, g9, ha, hb int32
	var bx, dx, dy, W, X, Y, dz, dA, dB, aL, dC, dD, by, dE, n, o int32
	var p, aM, dF, dG, dH, dI, B, C, dJ, dK, j, dL, bz, aN, hc, dM int32
	var bA, dN, hd, e int32
	var dO, he, hf, dP, dQ, dR, hg, dS, hh, hi, hj, dT, hk, hl, dU, dV int64
	var dW, dX, dY, dZ, bB, d0, hm, hn, d1, bC, ho, d2, hp, d3, hq, d4 int64
	var d5, hr, aO, an, aP, bD, D, d6, bE, bF, d7, hs, ht, hu, d8, d9 int64
	var ea, eb, ec, ed, bG, ee, hv, hw, ef, bH, hx, eg, hy, eh, hz, ei int64
	var ej, hA, aQ, ao, aR, bI, E, ek, el int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ew, eO, eR, eY, fo, fr, fy, fU, gz, gI, gJ, gL, gM, ha, hc
	em = m.G0
	d = em - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	if uint32(l2) < 2 {
		goto av
	}
	aS = 0
	en = Fn4626(m, 16932780, l2, aS, 1)
	a = m.M
	if en == aS {
		e = aS
		goto a
	}
av:
	if l2 < 1 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = m.G0
	ap = eo - 16
	m.G0 = ap
	if aT == 19619644 {
		aq = 1
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+48)))
	if bK == 0 {
		goto H
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bK+132)))
	if ep == 0 {
		goto H
	}
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[2]))
	bL = Fn507(m, aT, er)
	a = m.M
	if bL != -1 {
		goto ax
	}
	es = Fn4469(m)
	a = m.M
	if es != 0 {
		aq = eq
		goto r
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	aq = 1
r:
	m.G0 = ap + 16
	if aq != 0 {
		goto ay
	}
	e = 0
a:
	m.G0 = d + 16
	return e
I:
	bA = 0
	dN = *(*int32)(unsafe.Add(a, _consts[9]))
	hd = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if hd == bA {
		goto az
	}
	Fn4467(m, dN, 16930740)
	a = m.M
	e = bA
	goto a
J:
	eB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if eB == 0 {
		goto aA
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if eC == 0 {
		goto aB
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	aa = int32(uint32(eD) >> 31)
s:
	bQ = 0
	if aa < bQ {
		e = bQ
		goto a
	}
	if aa == 0 {
		goto K
	}
aA:
	eE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if eE == 0 {
		goto L
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if dO == -1 {
		goto L
	}
	he = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(dO-he) != 0 {
		goto K
	}
L:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, eG, 16902322)
	a = m.M
	e = eF
	goto a
ay:
	ey = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ey < 1 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if -2 < bM {
		b = bM
		goto J
	}
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, eA, 16983300)
	a = m.M
	e = ez
	goto a
aw:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < ex {
		b = -1
		goto J
	}
	goto I
H:
	et = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = et
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[10]))
	ew = Fn4454(m, ev, 17024217, ap)
	a = m.M
	aq = eu
	goto r
K:
	if b != -1 {
		goto aC
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	hf = Fn5433(m, 0)
	a = m.M
	eI = Fn5057(m, eH, hf, 0)
	a = m.M
	if eI != 0 {
		goto M
	}
	eJ = m.G0
	N = eJ - 32
	m.G0 = N
	eK = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	eL = Fn5698(m)
	a = m.M
	if eK != eL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = l0
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[137]))
	eO = Fn4454(m, eN, 16961528, N)
	a = m.M
	aV = eM
N:
	m.G0 = N + 32
	if aV != 0 {
		goto M
	}
	e = 0
	goto a
aB:
	Z = Fn2349(m, bN, 19708364)
	a = m.M
	if Z == 0 {
		e = 0
		goto a
	}
	aU = Fn2345(m, Z)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		aa = aU
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bP
	if bP != 0 {
		aa = aU
		goto s
	}
	Fn2323(m, Z)
	a = m.M
	aa = aU
	goto s
b:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = dL
	bz = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	hc = base.B2i32(aN == 1)
	if aN == 1 {
		goto aE
	}
	dM = aN
aF:
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dM)
	if aN == 1 {
		goto aG
	}
	Fn5083(m, bz)
	a = m.M
aG:
	e = j
	goto a
t:
	gj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if gj == 0 {
		goto u
	}
	bj = 0
	gk = m.G0
	T = gk - 16
	m.G0 = T
	gl = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if gl == bj {
		goto n
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if d8 == -1 {
		goto n
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if d9 == d8 {
		goto n
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	eb = 0
	cO = l0 + 64
	ec = *(*int64)(unsafe.Add(a, uint32(cO)))
	if ec < eb {
		goto aH
	}
	ed = ec - ea
aI:
	bG = ea - d9 + ed
	if bG == 0 {
		goto O
	}
	ee = 0
	hv = Fn8014(m, l0, ee-bG, 1)
	a = m.M
	if ee <= hv {
		goto aJ
	}
	i = 0
c:
	m.G0 = T + 16
	if i == 0 {
		by = bj
		goto P
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto Q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto Q
	}
	Fn2323(m, i)
	a = m.M
Q:
	gs = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if gs == 0 {
		goto aK
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if hy != -1 {
		goto aL
	}
	eh = 0
	gt = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if gt == 0 {
		aQ = eh
		goto v
	}
	hz = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if hz == -1 {
		aQ = eh
		goto v
	}
aL:
	ei = 0
	ej = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if ej < ei {
		aQ = ei
		goto v
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	aQ = hA - ej
v:
	gu = m.G0
	x = gu - 32
	m.G0 = x
	ao = -1
	y = Fn1811(m, aQ)
	a = m.M
	if y == 0 {
		E = ao
		goto d
	}
	aj = Fn1784(m, 1)
	a = m.M
	if aj != 0 {
		goto aM
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		E = ao
		goto d
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		E = ao
		goto d
	}
	Fn2323(m, y)
	a = m.M
	E = ao
d:
	m.G0 = x + 32
	ek = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ek
	c4 = 0
	if E == ek {
		n = c4
		o = bj
		p = c4
		goto g
	}
aK:
	c5 = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < c5 {
		goto u
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, _consts[109])) = c6
	if c6 != 0 {
		goto u
	}
	Fn2323(m, 19619644)
	a = m.M
u:
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
	c7 = 0
	gA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gB = Fn2340(m, gA, 19719608, d+4)
	a = m.M
	if gB < c7 {
		by = c7
		goto P
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == 0 {
		goto aN
	}
	gC = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	c8 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(c8+85))))
	if gD&8 == gC {
		goto aO
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c8+28)))
	c9 = *(*int32)(unsafe.Add(a, uint32(q+gE)))
	if c9 != 0 {
		goto aP
	}
aO:
	bn = 0
	gF = Fn889(m, U, q, bn, bn, bn)
	a = m.M
	r = gF
aQ:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < de {
		goto R
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = df
	if df != 0 {
		goto R
	}
	Fn2323(m, bq)
	a = m.M
R:
	if r != 0 {
		goto aR
	}
	by = 0
P:
	dE = 0
	n = dE
	o = by
	p = dE
g:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dG
	if dG != 0 {
		goto w
	}
	Fn2323(m, aM)
	a = m.M
w:
	if n == 0 {
		B = o
		C = p
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		B = o
		C = p
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dI
	if dI != 0 {
		B = o
		C = p
		goto o
	}
	Fn2323(m, n)
	a = m.M
	B = o
	C = p
o:
	if C == 0 {
		j = B
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		j = B
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		j = B
		goto b
	}
	Fn2323(m, C)
	a = m.M
	j = B
	goto b
S:
	cN = 0
	aD = cN
	aE = bY
	bi = cN
	goto t
x:
	j = 0
	goto b
aC:
	aZ = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e8 == aZ {
		a0 = aZ
		goto T
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if dS == -1 {
		a0 = aZ
		goto T
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	a0 = base.I32_wrap_i64(dS - hh)
T:
	if a0 < b {
		goto U
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = l0 + 56
	fa = *(*int32)(unsafe.Add(a, uint32(a1)))
	as = e9 + fa
	if -1 < b {
		goto aS
	}
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, fc, 16883995)
	a = m.M
	t = fb
i:
	if t != 0 {
		goto aT
	}
	e = 0
	goto a
M:
	eU = m.G0
	aW = eU - 16
	m.G0 = aW
	eV = *(*int32)(unsafe.Add(a, _consts[138]))
	if eV != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 1
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if eW != 0 {
		goto aU
	}
	eX = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(eX)
aU:
	aX = 19666336
	eY = Fn9331(m, aX)
	a = m.M
	eZ = Fn9332(m, aX, 19551284)
	a = m.M
	if eZ != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = aX
V:
	bX = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bX
	m.G0 = aW + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	bY = 1
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e0 != 0 {
		goto aV
	}
	aD = 0
	aE = bY
	bi = 0
	goto t
aD:
	eP = *(*int32)(unsafe.Add(a, _consts[11]))
	eQ = Fn5246(m, eP)
	a = m.M
	bR = Fn4657(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if eQ == 0 {
		bT = 1
		eR = Fn5715(m, bS, bT)
		a = m.M
		Fn4658(m, bR)
		a = m.M
		aV = bT
		goto N
	}
	eS = Fn5713(m, bS, 1000000, 0)
	a = m.M
	Fn4658(m, bR)
	a = m.M
	bU = 1
	if eS == bU {
		aV = bU
		goto N
	}
	bV = Fn2336(m, l0)
	a = m.M
	if bV == 0 {
		bW = 16979303
		goto aW
	}
	eT = Fn3381(m, bV)
	a = m.M
	bW = eT
aW:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bW
	Fn5249(m, 16778512, 16822115, N+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dP = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if dP == -1 {
		goto S
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	dR = dP - dQ
	g = base.I32_wrap_i64(dR)
	if g == 0 {
		goto S
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ar = e1 + base.I32_wrap_i64(dQ)
	if -1 < g {
		goto aX
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, e3, 16883995)
	a = m.M
	s = e2
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	if s == 0 {
		goto x
	}
	b1 = l0 + 56
	hg = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = hg + base.I64_extend32_s(dR)
	aD = s
	aE = 0
	bi = g
	goto t
aX:
	if ar == 0 {
		goto aY
	}
	if g == 1 {
		e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
		s = e4*24 + 19690980
		goto j
	}
aY:
	if g == 0 {
		s = 19690960
		goto j
	}
	if !(uint32(g) < 2147483631) {
		e5 = 0
		e6 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, e6, 16905618)
		a = m.M
		s = e5
		goto j
	}
	F = Fn2589(m, g+17)
	a = m.M
	if F == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19575216
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < bZ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = bZ + 1
a0:
	Fn2386(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(F+8))) = g
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(F+g+16))) = uint8(e7)
	ab = F
a1:
	if ar == 0 {
		aY = ab
		goto y
	}
	if g == 0 {
		aY = ab
		goto y
	}
	base.MemoryCopy(m, ab+16, ar, g)
	s = ab
	goto j
y:
	s = aY
	goto j
aZ:
	b0 = Fn4493(m)
	a = m.M
	if b0 != 0 {
		ab = b0
		goto a1
	}
	aY = 0
	goto y
U:
	b4 = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, _consts[109])) = b5
	if b5 != 0 {
		goto W
	}
	Fn2323(m, 19619644)
	a = m.M
W:
	fh = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	hj = Fn5433(m, 0)
	a = m.M
	fi = Fn5057(m, fh, hj, 0)
	a = m.M
	if fi != 0 {
		goto X
	}
	fj = m.G0
	O = fj - 32
	m.G0 = O
	fk = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	fl = Fn5698(m)
	a = m.M
	if fk != fl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l0
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[137]))
	fo = Fn4454(m, fn, 16961528, O)
	a = m.M
	a3 = fm
Y:
	m.G0 = O + 32
	if a3 != 0 {
		goto X
	}
	e = 0
	goto a
aT:
	hi = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = hi + base.I64_extend_i32_u(b)
	if t != 19619644 {
		e = t
		goto a
	}
	goto U
aS:
	if as == 0 {
		goto a3
	}
	if b == 1 {
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
		t = fd*24 + 19690980
		goto i
	}
a3:
	if b == 0 {
		t = 19690960
		goto i
	}
	if !(uint32(b) < 2147483631) {
		fe = 0
		ff = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ff, 16905618)
		a = m.M
		t = fe
		goto i
	}
	G = Fn2589(m, b+17)
	a = m.M
	if G == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 19575216
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = b2 + 1
a5:
	Fn2386(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(G+8))) = b
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(G+b+16))) = uint8(fg)
	ac = G
a6:
	if as == 0 {
		a2 = ac
		goto z
	}
	if b == 0 {
		a2 = ac
		goto z
	}
	base.MemoryCopy(m, ac+16, as, b)
	t = ac
	goto i
z:
	t = a2
	goto i
a4:
	b3 = Fn4493(m)
	a = m.M
	if b3 != 0 {
		ac = b3
		goto a6
	}
	a2 = 0
	goto z
X:
	fu = m.G0
	a4 = fu - 16
	m.G0 = a4
	fv = *(*int32)(unsafe.Add(a, _consts[138]))
	if fv != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 1
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if fw != 0 {
		goto a7
	}
	fx = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(fx)
a7:
	a5 = 19666336
	fy = Fn9331(m, a5)
	a = m.M
	fz = Fn9332(m, a5, 19551284)
	a = m.M
	if fz != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = a5
Z:
	cc = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cc
	m.G0 = a4 + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = cc
	fA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if fA == 0 {
		goto a8
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if dT != -1 {
		goto a9
	}
	if b == 0 {
		goto A
	}
	u = 0
aa:
	c = Fn774(m, b, 0)
	a = m.M
	if c == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if a6 == 0 {
		ce = c
		goto ab
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if fB == 0 {
		goto ba
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	at = fC
bb:
	if 1 <= u {
		goto bc
	}
	a8 = 0
	au = b
bd:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if fF == 0 {
		goto B
	}
	fG = m.G0
	P = fG - 16
	m.G0 = P
	fH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if fH == 0 {
		goto p
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if dU == -1 {
		goto p
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if dV == dU {
		goto p
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	dX = 0
	cf = l0 + 64
	dY = *(*int64)(unsafe.Add(a, uint32(cf)))
	if dY < dX {
		goto be
	}
	dZ = dY - dW
bf:
	bB = dW - dV + dZ
	if bB == 0 {
		goto ac
	}
	d0 = 0
	hm = Fn8014(m, l0, d0-bB, 1)
	a = m.M
	if d0 <= hm {
		goto bg
	}
	h = 0
e:
	m.G0 = P + 16
	if h == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto ad
	}
	Fn2323(m, h)
	a = m.M
ad:
	fN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if fN == 0 {
		goto bh
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if hp != -1 {
		goto bi
	}
	d3 = 0
	fO = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if fO == 0 {
		aO = d3
		goto C
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if hq == -1 {
		aO = d3
		goto C
	}
bi:
	d4 = 0
	d5 = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if d5 < d4 {
		aO = d4
		goto C
	}
	hr = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	aO = hr - d5
C:
	fP = m.G0
	v = fP - 32
	m.G0 = v
	an = -1
	w = Fn1811(m, aO)
	a = m.M
	if w == 0 {
		D = an
		goto f
	}
	ae = Fn1784(m, 1)
	a = m.M
	if ae != 0 {
		goto bj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		D = an
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		D = an
		goto f
	}
	Fn2323(m, w)
	a = m.M
	D = an
f:
	m.G0 = v + 32
	d6 = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = d6
	if D == d6 {
		goto k
	}
bh:
	cv = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, _consts[109])) = cw
	if cw != 0 {
		goto B
	}
	Fn2323(m, 19619644)
	a = m.M
B:
	av = l0 + 72
	*(*int64)(unsafe.Add(a, uint32(av))) = -1
	if au < 1 {
		be = a8
		bf = au
		goto ae
	}
	Q = a8
	R = au
bk:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if cx == 0 {
		goto bl
	}
	bc = R & (cx ^ -1)
bm:
	if bc == 0 {
		be = Q
		bf = R
		goto ae
	}
	aw = Fn8012(m, l0, at+Q, bc)
	a = m.M
	switch aw + 2 {
	case 0, 2:
		goto bn
	case 1:
		goto k
	default:
	}
	cy = aw + Q
	bd = R - aw
	if 0 < bd {
		Q = cy
		R = bd
		goto bk
	}
	be = cy
	bf = bd
ae:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(av))) = bE
	cz = l0 + 64
	*(*int64)(unsafe.Add(a, uint32(cz))) = bE
	S = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(S))) = bE
	cA = l0 + 48
	ag = be
	H = bf
bo:
	if H < 1 {
		goto D
	}
	bF = *(*int64)(unsafe.Add(a, uint32(av)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if base.I64_extend_i32_s(cB) <= bF {
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if fZ != 0 {
		goto bp
	}
	cD = cC
bq:
	if bF == -1 {
		goto br
	}
	ax = cD
bs:
	k = Fn8012(m, l0, fY+ax, cB-ax)
	a = m.M
	if 0 < k {
		goto bt
	}
	if k == -1 {
		goto k
	}
	if k == 0 {
		goto bu
	}
	if ag < 1 {
		goto af
	}
bu:
	f0 = Fn776(m, c, ag)
	a = m.M
	j = f0
	goto b
a2:
	fp = *(*int32)(unsafe.Add(a, _consts[11]))
	fq = Fn5246(m, fp)
	a = m.M
	b6 = Fn4657(m)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if fq == 0 {
		b8 = 1
		fr = Fn5715(m, b7, b8)
		a = m.M
		Fn4658(m, b6)
		a = m.M
		a3 = b8
		goto Y
	}
	fs = Fn5713(m, b7, 1000000, 0)
	a = m.M
	Fn4658(m, b6)
	a = m.M
	b9 = 1
	if fs == b9 {
		a3 = b9
		goto Y
	}
	ca = Fn2336(m, l0)
	a = m.M
	if ca == 0 {
		cb = 16979303
		goto bv
	}
	ft = Fn3381(m, ca)
	a = m.M
	cb = ft
bv:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cb
	Fn5249(m, 16778512, 16822115, O+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bg = l0 + 56
	gc = *(*int32)(unsafe.Add(a, uint32(bg)))
	aC = gb + gc
	if -1 < b {
		goto bw
	}
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ge, 16883995)
	a = m.M
	J = gd
l:
	if J == 0 {
		goto x
	}
	hu = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = hu + base.I64_extend_i32_u(b)
	j = J
	goto b
a9:
	hk = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	cd = base.I32_wrap_i64(dT - hk)
	if b <= cd {
		goto A
	}
	u = cd
	goto aa
a8:
	if b == 0 {
		goto A
	}
	u = 0
	goto aa
af:
	if c == 0 {
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if aA == 0 {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cK
	if cK != 0 {
		goto E
	}
	Fn2323(m, aA)
	a = m.M
E:
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	f9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[141])))
	if f9 != 0 {
		goto bx
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[141]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[142]))) = c
by:
	j = 19619644
	goto b
k:
	if c == 0 {
		goto ah
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if ay == 0 {
		goto F
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cH {
		goto F
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cI
	if cI != 0 {
		goto F
	}
	Fn2323(m, ay)
	a = m.M
F:
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	f7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[141])))
	if f7 != 0 {
		goto bz
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(c))) = f8
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[141]))) = 1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[142]))) = c
bA:
	goto x
ab:
	at = ce
	goto bb
ba:
	ce = a6 + 16
	goto ab
bc:
	a7 = l0 + 56
	if u == 0 {
		goto bB
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fE = *(*int32)(unsafe.Add(a, uint32(a7)))
	base.MemoryCopy(m, at, fD+fE, u)
bB:
	hl = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = hl + base.I64_extend_i32_u(u)
	a8 = u
	au = b - u
	goto bd
p:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	h = 19619644
	goto e
ac:
	a9 = l0 + 80
bC:
	d1 = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	bC = *(*int64)(unsafe.Add(a, uint32(a9)))
	if d1 <= bC {
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ch = Fn8015(m, l0, fI+base.I32_wrap_i64(bC), base.I32_wrap_i64(d1-bC))
	a = m.M
	switch ch + 2 {
	case 0:
		goto bD
	case 1:
		h = 0
		goto e
	default:
	}
	ho = *(*int64)(unsafe.Add(a, uint32(a9)))
	d2 = ho + base.I64_extend_i32_u(ch)
	*(*int64)(unsafe.Add(a, uint32(cf))) = d2
	*(*int64)(unsafe.Add(a, uint32(a9))) = d2
	ck = 0
	fM = Fn7545(m)
	a = m.M
	if ck <= fM {
		goto bC
	}
	h = ck
	goto e
be:
	dZ = dX
	goto bf
bg:
	cg = l0 + 64
	hn = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(cg))) = hn - bB
	goto ac
bD:
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16880008
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ba
	fJ = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(P))) = fJ
	fK = *(*int32)(unsafe.Add(a, _consts[18]))
	ad = Fn909(m, fK, 16852402, P)
	a = m.M
	if ad == ba {
		h = ba
		goto e
	}
	bb = 0
	fL = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4462(m, fL, ad)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		h = bb
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		h = bb
		goto e
	}
	Fn2323(m, ad)
	a = m.M
	h = bb
	goto e
bj:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = w
	af = Fn921(m, fQ, 19720692, v+16)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto ai
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto ai
	}
	Fn2323(m, w)
	a = m.M
ai:
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto aj
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto aj
	}
	Fn2323(m, ae)
	a = m.M
aj:
	if af == 0 {
		D = an
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = Fn7886(m, af, fR)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto ak
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto ak
	}
	Fn2323(m, af)
	a = m.M
ak:
	bD = -1
	if bD < aP {
		goto bE
	}
	fS = Fn4469(m)
	a = m.M
	if fS != 0 {
		D = bD
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = aP
	fT = *(*int32)(unsafe.Add(a, _consts[143]))
	fU = Fn4454(m, fT, 16922022, v)
	a = m.M
	D = bD
	goto f
bE:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = aP
	D = aP
	goto f
bl:
	fV = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	fW = base.I32_rem_s(R, fV)
	bc = R - fW
	goto bm
bn:
	if aw == 0 {
		goto bF
	}
	if Q < 1 {
		goto af
	}
bF:
	fX = Fn776(m, c, Q)
	a = m.M
	j = fX
	goto b
D:
	f5 = *(*int32)(unsafe.Add(a, uint32(c+260)))
	f6 = Fn776(m, c, f5)
	a = m.M
	j = f6
	goto b
bt:
	d7 = base.I64_extend_i32_s(ax + k)
	*(*int64)(unsafe.Add(a, uint32(cz))) = d7
	*(*int64)(unsafe.Add(a, uint32(av))) = d7
	f1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	f2 = *(*int32)(unsafe.Add(a, uint32(S)))
	cE = f1 + f2
	cF = at + ag
	if uint32(k) < uint32(H) {
		goto bG
	}
	if H == 0 {
		goto bH
	}
	base.MemoryCopy(m, cF, cE, H)
bH:
	hs = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(S))) = hs + base.I64_extend_i32_u(H)
	f3 = *(*int32)(unsafe.Add(a, uint32(c+260)))
	f4 = Fn776(m, c, f3)
	a = m.M
	j = f4
	goto b
bp:
	cD = base.I32_wrap_i64(bF)
	goto bq
br:
	ax = cC
	goto bs
bG:
	if k == 0 {
		goto bI
	}
	base.MemoryCopy(m, cF, cE, k)
bI:
	ht = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(S))) = ht + base.I64_extend_i32_u(k)
	cG = H - k
	if cG != 0 {
		ag = k + ag
		H = cG
		goto bo
	}
	goto D
ah:
	goto bA
bz:
	Fn2582(m, c)
	a = m.M
	goto ah
ag:
	goto by
bx:
	Fn2582(m, c)
	a = m.M
	goto ag
bw:
	if aC == 0 {
		goto bJ
	}
	if b == 1 {
		gf = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
		J = gf*24 + 19690980
		goto l
	}
bJ:
	if b == 0 {
		J = 19690960
		goto l
	}
	if !(uint32(b) < 2147483631) {
		gg = 0
		gh = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, gh, 16905618)
		a = m.M
		J = gg
		goto l
	}
	I = Fn2589(m, b+17)
	a = m.M
	if I == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 19575216
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < cL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = cL + 1
bL:
	Fn2386(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(I+8))) = b
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(I+b+16))) = uint8(gi)
	ah = I
bM:
	if aC == 0 {
		bh = ah
		goto G
	}
	if b == 0 {
		bh = ah
		goto G
	}
	base.MemoryCopy(m, ah+16, aC, b)
	J = ah
	goto l
G:
	J = bh
	goto l
bK:
	cM = Fn4493(m)
	a = m.M
	if cM != 0 {
		ah = cM
		goto bM
	}
	bh = 0
	goto G
n:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	i = 19619644
	goto c
O:
	bk = l0 + 80
bN:
	ef = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	bH = *(*int64)(unsafe.Add(a, uint32(bk)))
	if ef <= bH {
		goto n
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cQ = Fn8015(m, l0, gm+base.I32_wrap_i64(bH), base.I32_wrap_i64(ef-bH))
	a = m.M
	switch cQ + 2 {
	case 0:
		goto bO
	case 1:
		i = 0
		goto c
	default:
	}
	hx = *(*int64)(unsafe.Add(a, uint32(bk)))
	eg = hx + base.I64_extend_i32_u(cQ)
	*(*int64)(unsafe.Add(a, uint32(cO))) = eg
	*(*int64)(unsafe.Add(a, uint32(bk))) = eg
	cT = 0
	gr = Fn7545(m)
	a = m.M
	if cT <= gr {
		goto bN
	}
	i = cT
	goto c
aH:
	ed = eb
	goto aI
aJ:
	cP = l0 + 64
	hw = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = hw - bG
	goto O
bO:
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 16880008
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bl
	gn = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(T))) = gn
	gp = *(*int32)(unsafe.Add(a, _consts[18]))
	ai = Fn909(m, gp, 16852402, T)
	a = m.M
	if ai == bl {
		i = bl
		goto c
	}
	bm = 0
	gq = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4462(m, gq, ai)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cR {
		i = bm
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cS
	if cS != 0 {
		i = bm
		goto c
	}
	Fn2323(m, ai)
	a = m.M
	i = bm
	goto c
aM:
	gv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = y
	ak = Fn921(m, gv, 19720692, x+16)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto al
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto al
	}
	Fn2323(m, y)
	a = m.M
al:
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto am
	}
	Fn2323(m, aj)
	a = m.M
am:
	if ak == 0 {
		E = ao
		goto d
	}
	gw = *(*int32)(unsafe.Add(a, _consts[9]))
	aR = Fn7886(m, ak, gw)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto an
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto an
	}
	Fn2323(m, ak)
	a = m.M
an:
	bI = -1
	if bI < aR {
		goto bP
	}
	gx = Fn4469(m)
	a = m.M
	if gx != 0 {
		E = bI
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = aR
	gy = *(*int32)(unsafe.Add(a, _consts[143]))
	gz = Fn4454(m, gy, 16922022, x)
	a = m.M
	E = bI
	goto d
bP:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = aR
	E = aR
	goto d
ao:
	n = 0
	o = dD
	p = f
	goto g
ap:
	dC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dC {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC + 1
bQ:
	n = dA
	o = aL
	p = dB
	goto g
m:
	dz = 0
	if X == dz {
		n = W
		o = dz
		p = Y
		goto g
	}
	dA = W
	dB = Y
	aL = X
	goto ap
bR:
	dy = 0
	if aE != 0 {
		dA = br
		dB = dy
		aL = 19619644
		goto ap
	}
	W = br
	X = aD
	Y = dy
	goto m
aN:
	am = 0
	dh = 0
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12])))
	if aH == dh {
		goto bS
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12]))) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[13]))) = gS + -1
	Fn2386(m, aH)
	a = m.M
	L = aH
bT:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = 0
	dj = *(*int32)(unsafe.Add(a, _consts[11]))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+3836)))
	dl = dk + 4
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bt = L + -8
	*(*int32)(unsafe.Add(a, uint32(dm))) = bt
	dn = L + -4
	gT = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm | gT&3
	*(*int32)(unsafe.Add(a, uint32(L+16))) = am
	*(*int32)(unsafe.Add(a, uint32(L+8))) = am
	do = dj + 3824
	gU = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = gU + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dk
	*(*int32)(unsafe.Add(a, uint32(dl))) = bt
	f = L
bU:
	if f == 0 {
		n = am
		o = am
		p = am
		goto g
	}
	dp = l0 + 40
	z = aD
	aI = bi
aq:
	if z == 0 {
		goto q
	}
	dq = 0
	if z == dq {
		goto ar
	}
	gV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV+84)))
	if gW&33554432 == 0 {
		goto ar
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dr + 1
bV:
	gX = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ds = f + 8
	bu = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gX <= bu {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = bu + 1
	gY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(gY+bu<<2))) = z
	bv = 0
as:
	if bv < 0 {
		dD = dq
		goto ao
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aJ == 0 {
		goto q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto q
	}
	Fn2323(m, aJ)
	a = m.M
q:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g0
	dv = 0
	A = Fn920(m, 19719520, d+12, -2147483647, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	if A != 0 {
		goto bX
	}
	B = dv
	C = f
	goto o
aP:
	al = 0
	V = m.T0[c9].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, al, al, al)
	a = m.M
	gG = m.G0
	l = gG - 64
	m.G0 = l
	aF = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if V != 0 {
		goto bY
	}
	if aF == 0 {
		goto bZ
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if gH != 0 {
		K = 0
		goto h
	}
bZ:
	bo = 0
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == bo {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = q
	gI = Fn4459(m, U, da, 16854222, l+16)
	a = m.M
	K = bo
h:
	m.G0 = l + 64
	r = K
	goto aQ
bY:
	if aF == 0 {
		K = V
		goto h
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if gK == 0 {
		K = V
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < db {
		goto at
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dc
	if dc != 0 {
		goto at
	}
	Fn2323(m, V)
	a = m.M
at:
	bp = 0
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == bp {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = q
	gL = Fn4489(m, U, dd, 16794399, l+48)
	a = m.M
	K = bp
	goto h
b0:
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	gJ = Fn4459(m, U, da, 16854176, l)
	a = m.M
	K = bo
	goto h
b1:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = al
	gM = Fn4489(m, U, dd, 16794356, l+32)
	a = m.M
	K = bp
	goto h
aR:
	br = 19619644
	if r == br {
		goto bR
	}
	gN = *(*int32)(unsafe.Add(a, uint32(r+4)))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN+87))))
	if gO&8 == 0 {
		dg = 0
		gP = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, gP, 16816603)
		a = m.M
		n = r
		o = dg
		p = dg
		goto g
	}
	bs = 0
	if aE != bs {
		W = r
		X = r
		Y = bs
		goto m
	}
	Fn815(m, d+8, r)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = r
	X = gQ
	Y = bs
	goto m
b2:
	f = dh
	goto bU
bS:
	di = Fn4588(m, 19608672)
	a = m.M
	if di == 0 {
		goto b2
	}
	L = di
	goto bT
ar:
	Fn4503(m, 16937432, 569)
	a = m.M
	bv = -1
	goto as
bW:
	gZ = Fn1700(m, f, z)
	a = m.M
	bv = gZ
	goto as
bX:
	if A == 19619644 {
		goto au
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+87))))
	if g2&8 != 0 {
		goto b3
	}
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, g4, 16816633)
	a = m.M
	dD = g3
	goto ao
b4:
	dx = bw + aI
	el = *(*int64)(unsafe.Add(a, uint32(dp)))
	if el == -1 {
		z = A
		aI = dx
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(dp))) = el + base.I64_extend_i32_s(bw)
	z = A
	aI = dx
	goto aq
au:
	if aI != 0 {
		goto b5
	}
	W = 0
	X = A
	Y = f
	goto m
b3:
	bw = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if bw != 0 {
		goto b4
	}
	goto au
b5:
	dw = 19690960
	g5 = m.G0
	aK = g5 - 16
	m.G0 = aK
	g6 = *(*int32)(unsafe.Add(a, _consts[144]))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6+87))))
	if g7&8 != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dw
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[10]))
	ha = Fn4454(m, g9, 16954401, aK)
	a = m.M
	bx = g8
b7:
	m.G0 = aK + 16
	W = bx
	X = bx
	Y = f
	goto m
b6:
	hb = Fn802(m, dw, f)
	a = m.M
	bx = hb
	goto b7
aE:
	dM = dL
	goto aF
az:
	Fn4467(m, dN, 16798682)
	a = m.M
	e = bA
	goto a
}
func Fn8061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ek, B, el, em, en, a0, bU, bV, bW, bX, bY, eo, ep, q, aw, bZ int32
	var eq, er, es, b0, et, Y, eu, b1, a1, ax, ev, b2, ew, b3, a2, ay int32
	var ex, b4, az, ey, b5, z, g, b6, ez, eA, a3, eB, eC, b7, b8, Z int32
	var a4, A, b9, ca, cb, cc, cd, N, ce, a5, cf, cg, ch, a6, aa, aA int32
	var aB, aC, O, eD, eE, eF, n, eG, ci, cj, eH, eI, a7, eJ, eK, eL int32
	var eM, o, a8, a9, ck, eN, ab, eO, eP, cl, cm, eQ, cn, co, cp, cq int32
	var cr, eR, cs, e, aD, ba, ct, H, ac, bb, cu, eS, cv, eT, cw, eU int32
	var cx, eV, cy, eW, cz, eX, bc, ad, aE, eY, bd, eZ, e0, cA, ae, aF int32
	var e1, cB, cC, cD, cE, cF, P, cG, cH, e2, cI, cJ, cK, e3, cL, e4 int32
	var aG, I, cM, cN, cO, e5, cP, d, i, aH, cQ, cR, e6, c, J, cS int32
	var cT, Q, R, j, cU, e7, af, cV, cW, ag, e8, ah, cX, cY, ai, e9 int32
	var aj, cZ, c0, c1, ak, fa, c2, C, r, s, fb, aI, be, fc, c3, c4 int32
	var c5, bf, bg, aJ, S, T, aK, c6, fd, c7, c8, c9, fe, al, da, db int32
	var am, ff, an, dc, dd, ao, fg, ap, de, df, dg, aq, fh, dh, D, t int32
	var u, fi, aL, bh, fj, di, dj, dk, bi, bj, aM, U, V, aN, dl, fk int32
	var dm, dn, do, dp, bk, bl, bm, dq, bn, bo, aO, dr, aP, bp, bq, ds int32
	var dt, du, aQ, dv, fl, fm, aR, aS, dw, W, ar, br, dx, dy, bs, fn int32
	var fo, bt, dz, dA, bu, fp, fq, aT, dB, fr, dC, fs, E, bv, bw, ft int32
	var fu, fv, bx, as, K, dD, fw, y, f, dE, aU, l, h, p, by, dF int32
	var bz, aV, dG, dH, dI, bA, dJ, bB, dK, dL, bC, bD, bE, dM, dN, dO int32
	var dP, bF, dQ, bG, bH, dR, dS, bI, bJ, bK, dT, dU, dV, dW, bL, L int32
	var b, k, aW, fx, dX, fy, dY, bM, bN, aX, fz, dZ, d0, d1, bO, aY int32
	var fA, d2, d3, d4, bP, aZ, fB, d5, d6, d7, d8, d9, fC, fD, ea, eb int32
	var ec, bQ, at, ed, au, ee, fE, bR, fF, bS, X, ef, eg, fG, eh, fH int32
	var fI, fJ, fK, bT, F, fL, v, w, x, fM, fN, fO, av, ei, ej, G int32
	_, _, _, _, _ = eC, fz, fA, fB, fO
	ek = m.G0
	B = ek - 32
	m.G0 = B
	el = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if el != 0 {
		goto M
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, en, 16929108)
	a = m.M
	G = em
f:
	m.G0 = B + 32
	return G
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a0 != 19619644 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bU {
		g = l1
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bU + 1
	g = l1
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if ez&16 != 0 {
		goto O
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	*(*int32)(unsafe.Add(a, uint32(B))) = eA
	a3 = 0
	eB = *(*int32)(unsafe.Add(a, _consts[10]))
	eC = Fn4454(m, eB, 17023138, B)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		G = a3
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		G = a3
		goto f
	}
	Fn2323(m, g)
	a = m.M
	G = a3
	goto f
N:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l1
	if l2 != 0 {
		goto P
	}
	bW = 19571624
Q:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bW
	bX = 16
	bY = B + bX
	eo = 0
	ep = m.G0
	q = ep - bX
	m.G0 = q
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if a0 == eo {
		goto R
	}
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a0 | b0
	et = Fn2368(m, aw, q+12, 19709856, q+8)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if -1 < et {
		goto S
	}
	if Y&1 != 0 {
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	b1 = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto v
	}
	Fn2323(m, Y)
	a = m.M
v:
	a1 = 0
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ax&1 != 0 {
		z = a1
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	b2 = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b2
	if b2 != 0 {
		z = a1
		goto g
	}
	Fn2323(m, ax)
	a = m.M
	z = a1
g:
	m.G0 = q + 16
	if z == 0 {
		G = bV
		goto f
	}
	g = z
	goto u
P:
	bW = 19571608
	goto Q
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if bZ == 0 {
		goto T
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	if eq != 0 {
		z = 0
		goto g
	}
T:
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4466(m, aw, es, 16896653)
	a = m.M
	z = er
	goto g
S:
	ew = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bY
	b3 = -2
	a2 = Fn922(m, aw, ew&b3, Y&b3, bY)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ay&1 != 0 {
		goto w
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	b4 = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b4
	if b4 != 0 {
		goto w
	}
	Fn2323(m, ay)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if az&1 != 0 {
		z = a2
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(az)))
	b5 = ey + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b5
	if b5 != 0 {
		z = a2
		goto g
	}
	Fn2323(m, az)
	a = m.M
	z = a2
	goto g
O:
	Z = *(*int32)(unsafe.Add(a, uint32(g+8)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if a4&1 != 0 {
		goto U
	}
	e = g
	aD = a4
	ba = Z
V:
	if l2 == 0 {
		goto W
	}
	d = e
	i = aD
l:
	aH = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cQ = aH & 32
	if cQ == 0 {
		goto X
	}
	if aH&64 != 0 {
		goto Y
	}
	cR = 28
Z:
	c = d + cR
aa:
	J = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if J == 0 {
		G = d
		goto f
	}
	cS = 2
	cT = 7
	Q = int32(uint32(aH)>>(uint(cS)%32)) & cT
	R = int32(uint32(i)>>(uint(cS)%32)) & cT
	switch R {
	case 0, 2:
		goto ab
	default:
	}
ac:
	if i&2 != 0 {
		goto ad
	}
	if R != 7 {
		goto ae
	}
	v = d
	w = i
	x = 7
a:
	fM = x<<2 | w
	*(*uint8)(unsafe.Add(a, uint32(l0+16))) = uint8(fM)
	G = v
	goto f
m:
	G = 0
	goto f
o:
	ei = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ei {
		goto m
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ej
	if ej != 0 {
		goto m
	}
	Fn2323(m, av)
	a = m.M
	goto m
U:
	if l2 != 0 {
		goto af
	}
	if !(1 <= Z) {
		d = g
		i = a4
		goto l
	}
af:
	A = Z + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if b9&64 != 0 {
		N = 127
		goto ag
	}
	ca = 2
	cb = int32(uint32(b9)>>(uint(ca)%32)) & 7
	if cb == ca {
		goto ah
	}
	cc = 1114111
ai:
	if cb == 1 {
		goto aj
	}
	cd = cc
ak:
	N = cd
ag:
	if A != 0 {
		goto al
	}
	o = 19697544
c:
	if o != 0 {
		goto am
	}
	av = g
	goto o
ah:
	cc = 65535
	goto ai
aj:
	cd = 255
	goto ak
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	a9 = int32(uint32(a8)>>2) & 7
	if a8&32 == 0 {
		goto an
	}
	if a8&64 != 0 {
		goto ao
	}
	ck = 28
ap:
	ab = o + ck
aq:
	switch a9 + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 13
x:
	cl = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if cl&32 == 0 {
		goto at
	}
	if cl&64 != 0 {
		goto au
	}
	cm = 28
av:
	cn = g + cm
aw:
	co = a9 * Z
	if co == 0 {
		goto ax
	}
	base.MemoryCopy(m, ab+a9, cn, co)
ax:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto y
	}
	Fn2323(m, g)
	a = m.M
y:
	cr = l0 + 16
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	cs = eR & -2
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(cs)
	e = o
	aD = cs
	ba = A
	goto V
al:
	if 128 <= uint32(N) {
		goto ay
	}
	ce = 1
	aa = 20
	aA = ce
	aB = 0
	aC = 64
	O = ce
p:
	if -1 < A {
		goto az
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, eE, 16782917)
	a = m.M
	o = eD
	goto c
aA:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, eM, 16782867)
	a = m.M
	o = eL
	goto c
ay:
	a5 = 28
	if !(256 <= uint32(N)) {
		cf = 1
		cg = 0
		aa = a5
		aA = cf
		aB = cg
		aC = cg
		O = cf
		goto p
	}
	if !(65536 <= uint32(N)) {
		ch = 0
		aa = a5
		aA = ch
		aB = 1
		aC = ch
		O = 2
		goto p
	}
	if 1114112 <= uint32(N) {
		goto aA
	}
	a6 = 0
	aa = a5
	aA = a6
	aB = a6
	aC = a6
	O = 4
	goto p
az:
	if !(uint32(A) < uint32(int32(uint32(aa^2147483647)>>(uint(base.I32_ctz(O))%32)))) {
		eF = Fn4493(m)
		a = m.M
		o = eF
		goto c
	}
	n = Fn2589(m, aa+O*(Z+2))
	a = m.M
	if n == 0 {
		eG = Fn4493(m)
		a = m.M
		o = eG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19646544
	ci = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < ci {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = ci + 1
aB:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = A
	cj = n + 16
	eH = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = eH&-256 | O<<2 | aC | 32
	if !(127 < uint32(N)) {
		eI = 0
		*(*uint8)(unsafe.Add(a, uint32(n+20+A))) = uint8(eI)
		o = n
		goto c
	}
	a7 = n + 28
	if aA != 0 {
		eJ = 0
		*(*uint8)(unsafe.Add(a, uint32(a7+A))) = uint8(eJ)
		*(*int64)(unsafe.Add(a, uint32(n+20))) = 0
		o = n
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(n+20))) = 0
	if aB != 0 {
		eK = 0
		*(*uint16)(unsafe.Add(a, uint32(a7+A<<1))) = uint16(eK)
		o = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a7+A<<2))) = 0
	o = n
	goto c
an:
	eN = *(*int32)(unsafe.Add(a, uint32(o+28)))
	ab = eN
	goto aq
ao:
	ck = 20
	goto ap
as:
	eP = 13
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(eP)
	goto x
ar:
	eO = 13
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(eO)
	goto x
at:
	eQ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	cn = eQ
	goto aw
au:
	cm = 20
	goto av
W:
	if !(1 <= ba) {
		d = e
		i = aD
		goto l
	}
	ct = -1
	H = ba + ct
	ac = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bb = ac & 32
	switch int32(uint32(ac)>>2)&7 + ct {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	if bb == 0 {
		goto aE
	}
	if ac&64 != 0 {
		goto aF
	}
	cy = 28
aG:
	cz = e + cy
aH:
	eX = *(*int32)(unsafe.Add(a, uint32(cz+H<<2)))
	bc = eX
z:
	if bc == 13 {
		goto aI
	}
	d = e
	i = aD
	goto l
aD:
	if bb == 0 {
		goto aJ
	}
	if ac&64 != 0 {
		goto aK
	}
	cw = 28
aL:
	cx = e + cw
aM:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(cx+H<<1))))
	bc = eV
	goto z
aC:
	if bb == 0 {
		goto aN
	}
	if ac&64 != 0 {
		goto aO
	}
	cu = 28
aP:
	cv = e + cu
aQ:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cv+H))))
	bc = eT
	goto z
aN:
	eS = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cv = eS
	goto aQ
aO:
	cu = 20
	goto aP
aJ:
	eU = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cx = eU
	goto aM
aK:
	cw = 20
	goto aL
aE:
	eW = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cz = eW
	goto aH
aF:
	cy = 20
	goto aG
aI:
	ad = 0
	aE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if H < aE {
		goto aR
	}
	eY = Fn3457(m, e)
	a = m.M
	I = eY
i:
	if I == 0 {
		av = e
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto A
	}
	Fn2323(m, e)
	a = m.M
A:
	cO = l0 + 16
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	cP = e5 | 1
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(cP)
	d = I
	i = cP
	goto l
aR:
	if H < aE {
		goto aS
	}
	bd = aE
aT:
	if !(-1 < bd) {
		eZ = 0
		e0 = *(*int32)(unsafe.Add(a, _consts[112]))
		Fn4467(m, e0, 16906276)
		a = m.M
		I = eZ
		goto i
	}
	cA = 19697544
	if H < ad {
		aG = cA
		goto n
	}
	if aE <= ad {
		aG = cA
		goto n
	}
	ae = bd - ad
	aF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aF&64 == 0 {
		goto aU
	}
	if aF&32 == 0 {
		goto aV
	}
	cB = e + 20
aW:
	cC = cB + ad
	if ae != 1 {
		goto aX
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(cC))))
	cE = cD & 255
	if cD < 0 {
		goto aY
	}
	cF = cE*24 + 19724404
aZ:
	I = cF
	goto i
aS:
	bd = H
	goto aT
n:
	I = aG
	goto i
aU:
	cJ = e + 28
	cK = int32(uint32(aF)>>2) & 7
	if aF&32 != 0 {
		cL = cJ
		goto a0
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = e3
a0:
	e4 = Fn3316(m, cK, cL+cK*ad, ae)
	a = m.M
	aG = e4
	goto n
aV:
	e1 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cB = e1
	goto aW
aX:
	P = Fn3297(m, ae, 127)
	a = m.M
	if P != 0 {
		goto a1
	}
	I = 0
	goto i
aY:
	cF = cE<<5 + 19723380
	goto aZ
a1:
	cG = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if cG&32 == 0 {
		goto a2
	}
	if cG&64 != 0 {
		goto a3
	}
	cH = 28
a4:
	cI = P + cH
a5:
	if ae == 0 {
		aG = P
		goto n
	}
	base.MemoryCopy(m, cI, cC, ae)
	I = P
	goto i
a2:
	e2 = *(*int32)(unsafe.Add(a, uint32(P+28)))
	cI = e2
	goto a5
a3:
	cH = 20
	goto a4
X:
	e6 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	c = e6
	goto aa
Y:
	cR = 20
	goto Z
a6:
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	fO = Fn1228(m, fN)
	a = m.M
	av = d
	goto o
ab:
	j = J * Q
	cU = 0
	if c&3 == cU {
		goto B
	}
	if j == 0 {
		goto B
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e7 != 13 {
		goto a7
	}
	S = c
	T = j
j:
	aK = S
	c6 = T
a8:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fd != 13 {
		goto a9
	}
	c8 = aK
ba:
	if c8 != 0 {
		goto ac
	}
	if R != 0 {
		v = d
		w = i
		x = R
		goto a
	}
	c9 = 0
	if c&3 == c9 {
		goto C
	}
	if j == 0 {
		goto C
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fe != 10 {
		goto bb
	}
	U = c
	V = j
k:
	aN = U
	dl = V
bc:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if fk != 10 {
		goto bd
	}
	dn = aN
be:
	if dn != 0 {
		goto bf
	}
	v = d
	w = i
	x = 0
	goto a
q:
	c8 = 0
	goto ba
d:
	if C == 0 {
		goto q
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if fb == 13 {
		bg = r
		aJ = s
		goto D
	}
	if uint32(s) < 4 {
		bg = r
		aJ = s
		goto D
	}
	aI = r
	be = s
bg:
	fc = *(*int32)(unsafe.Add(a, uint32(aI)))
	c3 = fc ^ 218959117
	c4 = -2139062144
	if (16843008-c3|c3)&c4 != c4 {
		S = aI
		T = be
		goto j
	}
	c5 = aI + 4
	bf = be + -4
	if 3 < uint32(bf) {
		aI = c5
		be = bf
		goto bg
	}
	bg = c5
	aJ = bf
D:
	if aJ == 0 {
		goto q
	}
	S = bg
	T = aJ
	goto j
B:
	C = base.B2i32(j != cU)
	r = c
	s = j
	goto d
a7:
	af = j + -1
	cV = 0
	cW = base.B2i32(af != cV)
	ag = c + 1
	if ag&3 == cV {
		C = cW
		r = ag
		s = af
		goto d
	}
	if af == 0 {
		C = cW
		r = ag
		s = af
		goto d
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if e8 == 13 {
		S = ag
		T = af
		goto j
	}
	ah = j + -2
	cX = 0
	cY = base.B2i32(ah != cX)
	ai = c + 2
	if ai&3 == cX {
		C = cY
		r = ai
		s = ah
		goto d
	}
	if ah == 0 {
		C = cY
		r = ai
		s = ah
		goto d
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if e9 == 13 {
		S = ai
		T = ah
		goto j
	}
	aj = j + -3
	cZ = 0
	c0 = base.B2i32(aj != cZ)
	c1 = 3
	ak = c + c1
	if ak&c1 == cZ {
		C = c0
		r = ak
		s = aj
		goto d
	}
	if aj == 0 {
		C = c0
		r = ak
		s = aj
		goto d
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fa == 13 {
		S = ak
		T = aj
		goto j
	}
	c2 = j + -4
	C = base.B2i32(c2 != 0)
	r = c + 4
	s = c2
	goto d
a9:
	c7 = c6 + -1
	if c7 != 0 {
		aK = aK + 1
		c6 = c7
		goto a8
	}
	goto q
bf:
	do = Q + -1
	switch do {
	case 0:
		v = d
		w = i
		x = 2
		goto a
	case 1:
		goto bh
	default:
	}
	dr = 0
	aP = dr
	bp = dr
bi:
	bq = aP << 2
	ds = aP
	dt = aP<<1 + -2
bj:
	du = dt + 2
	aQ = ds + 1
	dv = *(*int32)(unsafe.Add(a, uint32(c+bq)))
	if 10 < uint32(dv) {
		bq = bq + 4
		ds = aQ
		dt = du
		goto bj
	}
	switch do {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
		aR = dv
	}
E:
	if aR != 10 {
		goto bm
	}
	aS = bp | 2
bn:
	if aR == 10 {
		v = d
		w = i
		x = aS
		goto a
	}
	if aQ < J {
		aP = aQ
		bp = aS
		goto bi
	}
	v = d
	w = i
	x = aS
	goto a
r:
	dn = 0
	goto be
e:
	if D == 0 {
		goto r
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if fi == 10 {
		bj = t
		aM = u
		goto F
	}
	if uint32(u) < 4 {
		bj = t
		aM = u
		goto F
	}
	aL = t
	bh = u
bo:
	fj = *(*int32)(unsafe.Add(a, uint32(aL)))
	di = fj ^ 168430090
	dj = -2139062144
	if (16843008-di|di)&dj != dj {
		U = aL
		V = bh
		goto k
	}
	dk = aL + 4
	bi = bh + -4
	if 3 < uint32(bi) {
		aL = dk
		bh = bi
		goto bo
	}
	bj = dk
	aM = bi
F:
	if aM == 0 {
		goto r
	}
	U = bj
	V = aM
	goto k
C:
	D = base.B2i32(j != c9)
	t = c
	u = j
	goto e
bb:
	al = j + -1
	da = 0
	db = base.B2i32(al != da)
	am = c + 1
	if am&3 == da {
		D = db
		t = am
		u = al
		goto e
	}
	if al == 0 {
		D = db
		t = am
		u = al
		goto e
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ff == 10 {
		U = am
		V = al
		goto k
	}
	an = j + -2
	dc = 0
	dd = base.B2i32(an != dc)
	ao = c + 2
	if ao&3 == dc {
		D = dd
		t = ao
		u = an
		goto e
	}
	if an == 0 {
		D = dd
		t = ao
		u = an
		goto e
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fg == 10 {
		U = ao
		V = an
		goto k
	}
	ap = j + -3
	de = 0
	df = base.B2i32(ap != de)
	dg = 3
	aq = c + dg
	if aq&dg == de {
		D = df
		t = aq
		u = ap
		goto e
	}
	if ap == 0 {
		D = df
		t = aq
		u = ap
		goto e
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fh == 10 {
		U = aq
		V = ap
		goto k
	}
	dh = j + -4
	D = base.B2i32(dh != 0)
	t = c + 4
	u = dh
	goto e
bd:
	dm = dl + -1
	if dm != 0 {
		aN = aN + 1
		dl = dm
		goto bc
	}
	goto r
bh:
	dp = 0
	bk = dp
	bl = dp
bp:
	bm = c + bk<<1
	dq = bk
bq:
	bn = dq + 1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if 10 < uint32(bo) {
		bm = bm + 2
		dq = bn
		goto bq
	}
	if bo != 10 {
		goto br
	}
	aO = bl | 2
bs:
	if bo == 10 {
		v = d
		w = i
		x = aO
		goto a
	}
	if bn < J {
		bk = bn
		bl = aO
		goto bp
	}
	v = d
	w = i
	x = aO
	goto a
br:
	aO = bl
	goto bs
bl:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(c+du))))
	aR = fm
	goto E
bk:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c+aQ+-1))))
	aR = fl
	goto E
bm:
	aS = bp
	goto bn
ad:
	if cQ == 0 {
		goto bt
	}
	if aH&64 != 0 {
		goto bu
	}
	dD = 28
bv:
	y = d + dD
bw:
	f = Fn2579(m, J*Q)
	a = m.M
	if f == 0 {
		goto a6
	}
	dE = 0
	aU = Q + -1
	l = dE
	h = dE
	p = R
b:
	switch aU {
	case 0:
		goto bx
	case 1:
		goto by
	default:
	}
	dQ = h << 2
	bG = *(*int32)(unsafe.Add(a, uint32(y+dQ)))
	if 14 <= uint32(bG) {
		goto bz
	}
	bH = bG
G:
	L = bH
	b = l
	k = h + 1
	aW = h
s:
	switch L + -10 {
	case 0:
		goto bA
	default:
	case 3:
		goto bB
	}
	if J < k {
		goto bC
	}
	switch aU {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f+b<<2))) = L
	l = b + 1
	h = k
	goto b
ae:
	dw = Q + -1
	W = 0
	ar = R
bF:
	switch dw {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	bt = W
	dz = c + -4 + W<<2
bI:
	dA = bt + 1
	bu = dz + 4
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 13 < uint32(fp) {
		bt = dA
		dz = bu
		goto bI
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bu)))
	E = dA
	bv = fq
	bw = bt + 0
H:
	switch bv + -10 {
	case 0:
		goto bJ
	default:
		as = E
		K = ar
	case 3:
		goto bK
	}
t:
	if J <= as {
		v = d
		w = i
		x = K
		goto a
	}
	if K != 7 {
		W = as
		ar = K
		goto bF
	}
	v = d
	w = i
	x = K
	goto a
bG:
	aT = W
bL:
	dB = aT + 1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c+aT))))
	if 13 < uint32(fr) {
		aT = dB
		goto bL
	}
	dC = aT + 0
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(dC+c))))
	E = dB
	bv = fs
	bw = dC
	goto H
bH:
	br = W
	dx = c + -2 + W<<1
bM:
	dy = br + 1
	bs = dx + 2
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if 13 < uint32(fn) {
		br = dy
		dx = bs
		goto bM
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	E = dy
	bv = fo
	bw = br + 0
	goto H
bK:
	switch dw {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+E<<2)))
	bx = fv
I:
	if bx != 10 {
		goto bP
	}
	as = bw + 2
	K = ar | 4
	goto t
bJ:
	as = E
	K = ar | 2
	goto t
bO:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+E<<1))))
	bx = fu
	goto I
bN:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	bx = ft
	goto I
bP:
	as = E
	K = ar | 1
	goto t
bt:
	fw = *(*int32)(unsafe.Add(a, uint32(d+28)))
	y = fw
	goto bw
bu:
	dD = 20
	goto bv
bC:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d8 {
		goto J
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d9
	if d9 != 0 {
		goto J
	}
	Fn2323(m, d)
	a = m.M
J:
	if -1 < b {
		goto bQ
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, fD, 16884468)
	a = m.M
	F = fC
h:
	Fn2582(m, f)
	a = m.M
	if F == 0 {
		goto m
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	v = F
	w = fL
	x = p
	goto a
bz:
	dR = bG
	dS = l
	bI = h
	bJ = f + l<<2
	bK = y + 4 + dQ
bR:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dR
	dT = 4
	dU = 1
	dV = bI + dU
	dW = dS + dU
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 13 < uint32(bL) {
		dR = bL
		dS = dW
		bI = dV
		bJ = bJ + dT
		bK = bK + dT
		goto bR
	}
	L = bL
	b = dW
	k = bI + 2
	aW = dV
	goto s
by:
	dJ = h << 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(y+dJ))))
	if uint32(bB) < 14 {
		bH = bB
		goto G
	}
	dK = bB
	dL = l
	bC = h
	bD = f + l<<1
	bE = y + 2 + dJ
bS:
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(dK)
	dM = 2
	dN = 1
	dO = bC + dN
	dP = dL + dN
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if 13 < uint32(bF) {
		dK = bF
		dL = dP
		bC = dO
		bD = bD + dM
		bE = bE + dM
		goto bS
	}
	L = bF
	b = dP
	k = bC + 2
	aW = dO
	goto s
bx:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y+h))))
	if uint32(by) < 14 {
		bH = by
		goto G
	}
	dF = by
	bz = l
	aV = h
bT:
	*(*uint8)(unsafe.Add(a, uint32(f+bz))) = uint8(dF)
	dG = 1
	dH = aV + dG
	dI = bz + dG
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(y+1+aV))))
	if 13 < uint32(bA) {
		dF = bA
		bz = dI
		aV = dH
		goto bT
	}
	L = bA
	b = dI
	k = aV + 2
	aW = dH
	goto s
bB:
	bM = aW + 2
	switch aU {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	d4 = 2
	bP = *(*int32)(unsafe.Add(a, uint32(y+k<<(uint(d4)%32))))
	aZ = 10
	*(*int32)(unsafe.Add(a, uint32(f+b<<(uint(d4)%32)))) = aZ
	fB = base.B2i32(bP == aZ)
	if bP == aZ {
		goto bW
	}
	d5 = k
bX:
	if bP == aZ {
		goto bY
	}
	d6 = 1
bZ:
	l = b + 1
	h = d5
	p = d6 | p
	goto b
bA:
	switch aU {
	case 0:
		goto b0
	case 1:
		goto b1
	default:
	}
	dY = 2
	*(*int32)(unsafe.Add(a, uint32(f+b<<(uint(dY)%32)))) = 10
	l = b + 1
	h = k
	p = p | dY
	goto b
b1:
	dX = 1
	fy = 10
	*(*uint16)(unsafe.Add(a, uint32(f+b<<(uint(dX)%32)))) = uint16(fy)
	l = b + dX
	h = k
	p = p | 2
	goto b
b0:
	fx = 10
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(fx)
	l = b + 1
	h = k
	p = p | 2
	goto b
bV:
	d1 = 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(y+k<<(uint(d1)%32)))))
	aY = 10
	*(*uint16)(unsafe.Add(a, uint32(f+b<<(uint(d1)%32)))) = uint16(aY)
	fA = base.B2i32(bO == aY)
	if bO == aY {
		goto b2
	}
	d2 = k
b3:
	if bO == aY {
		goto b4
	}
	d3 = 1
b5:
	l = b + 1
	h = d2
	p = d3 | p
	goto b
bU:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(y+k))))
	aX = 10
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(aX)
	fz = base.B2i32(bN == aX)
	if bN == aX {
		goto b6
	}
	dZ = k
b7:
	if bN == aX {
		goto b8
	}
	d0 = 1
b9:
	l = b + 1
	h = dZ
	p = d0 | p
	goto b
b6:
	dZ = bM
	goto b7
b8:
	d0 = 4
	goto b9
b2:
	d2 = bM
	goto b3
b4:
	d3 = 4
	goto b5
bW:
	d5 = bM
	goto bX
bY:
	d6 = 4
	goto bZ
bE:
	d7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f+b<<(uint(d7)%32)))) = uint16(L)
	l = b + d7
	h = k
	goto b
bD:
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(L)
	l = b + 1
	h = k
	goto b
bQ:
	switch Q + -1 {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
	case 3:
		goto cc
	}
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, fK, 16921526)
	a = m.M
	bT = fJ
K:
	F = bT
	goto h
cc:
	fI = Fn3318(m, f, b)
	a = m.M
	F = fI
	goto h
cb:
	fH = Fn3317(m, f, b)
	a = m.M
	F = fH
	goto h
ca:
	switch b {
	case 0:
		bT = 19697544
		goto K
	case 1:
		goto cd
	default:
	}
	bQ = f + b
	at = f
ce:
	ed = 127
	if uint32(bQ) <= uint32(at) {
		bS = ed
		goto L
	}
	if at&3 == 0 {
		goto cf
	}
	bR = at
cg:
	fF = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	if -1 < fF {
		at = bR + 1
		goto ce
	}
ch:
	bS = 255
L:
	X = Fn3297(m, b, bS)
	a = m.M
	if X != 0 {
		goto ci
	}
	F = 0
	goto h
cd:
	ea = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	eb = ea & 255
	if ea < 0 {
		goto cj
	}
	ec = eb*24 + 19724404
ck:
	F = ec
	goto h
cj:
	ec = eb<<5 + 19723380
	goto ck
cf:
	au = at
cl:
	ee = au + 4
	if uint32(bQ) < uint32(ee) {
		goto cm
	}
	fE = *(*int32)(unsafe.Add(a, uint32(au)))
	if fE&-2139062144 == 0 {
		au = ee
		goto cl
	}
	goto ch
cm:
	if au == bQ {
		bS = ed
		goto L
	}
	bR = au
	goto cg
ci:
	ef = *(*int32)(unsafe.Add(a, uint32(X+16)))
	if ef&32 == 0 {
		goto cn
	}
	if ef&64 != 0 {
		goto co
	}
	eg = 28
cp:
	eh = X + eg
cq:
	if b == 0 {
		bT = X
		goto K
	}
	base.MemoryCopy(m, eh, f, b)
	F = X
	goto h
cn:
	fG = *(*int32)(unsafe.Add(a, uint32(X+28)))
	eh = fG
	goto cq
co:
	eg = 20
	goto cp
}
func Fn8119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, da, b, db, dc, dd, de, df, dg, dh, di, aS, dj, l, dk, dl int32
	var aT, B, aU, aV, aW, aX, aY, aZ, a0, dm, dn, do, C, a1, dp, a2 int32
	var av, a3, a4, dq, dr, a5, a6, a7, ds, dt, du, dv, dw, dx, a8, dy int32
	var k, dz, S, T, a9, ba, U, dA, V, n, aw, bb, dB, bc, ax, bd int32
	var be, f, dC, dD, dE, D, dF, dG, bf, bg, o, bh, dH, bi, ay, dI int32
	var bj, bk, bl, bm, bn, bo, dJ, bp, dK, bq, W, dL, X, br, dM, dN int32
	var dO, dP, dQ, dR, bs, az, bt, dS, E, F, bu, bv, dT, bw, p, dU int32
	var dV, dW, dX, aA, x, bx, dY, by, Y, aB, bz, dZ, q, bA, d0, d1 int32
	var G, aC, bB, bC, Z, bD, bE, d2, d3, H, aa, bF, d4, d5, d6, r int32
	var d7, d8, d9, ea, eb, ec, ed, ab, bG, bH, g, ee, ac, bI, ef, eg int32
	var eh, ei, bJ, aD, bK, I, bL, bM, bN, ej, bO, d, bP, ek, el, em int32
	var bQ, bR, en, ad, bS, eo, ep, eq, er, es, et, bT, bU, bV, bW, bX int32
	var eu, ev, ew, ex, bY, bZ, b0, b1, b2, ey, b3, b4, b5, b6, ez, s int32
	var b7, eA, eB, J, aE, b8, b9, ae, aF, K, ca, cb, cc, aG, eC, aH int32
	var cd, L, af, ce, cf, cg, eD, eE, N, ag, ch, eF, eG, eH, t, eI int32
	var eJ, eK, eL, eM, eN, eO, ah, ci, cj, h, eP, ai, ck, eQ, eR, eS int32
	var eT, cl, aI, cm, O, eU, cn, co, eV, eW, cp, e, cq, eX, eY, eZ int32
	var cr, cs, e0, aj, ct, e1, e2, e3, e4, e5, e6, cu, cv, cw, cx, cy int32
	var e7, e8, e9, fa, cz, cA, fb, cB, cC, ak, cD, fc, y, z, aJ, P int32
	var aK, aL, cE, cF, cG, fd, fe, Q, al, cH, ff, fg, fh, u, fi, fj int32
	var fk, fl, fm, fn, fo, am, cI, cJ, i, fp, an, cK, fq, fr, fs, ft int32
	var cL, aM, cM, R, fu, cN, cO, fv, fw, aN, ao, cP, cQ, fx, ap, cR int32
	var cS, cT, cU, fy, cV, v, fz, fA, fB, j, aq, cW, cX, fC, fD, cY int32
	var ar, fE, A, as, aO, cZ, w, fF, aP, c0, at, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c int32
	var aQ, fG, c9, aR, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS float64
	_, _, _, _, _, _, _, _ = ec, ei, ex, eN, eT, fa, fn, ft
	au = 0
	aQ = 0
	da = m.G0
	b = da - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	db = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if au < db {
		goto S
	}
	dc = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, dc, 16798682)
	a = m.M
	c = au
b:
	m.G0 = b + 176
	return c
S:
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dd != 0 {
		de = 0
		df = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, df, 16930704)
		a = m.M
		c = de
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dh = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+60)))
	if dg != di {
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aS == 0 {
		goto U
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	a0 = int32(uint32(dj) >> 31)
V:
	if !(a0 < 1) {
		dm = 0
		dn = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, dn, 16996673)
		a = m.M
		c = dm
		goto b
	}
W:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	if ds != 0 {
		goto X
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	Fn4467(m, du, 16904675)
	a = m.M
	j = 0
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aq == 0 {
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cW {
		goto l
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cX
	if cX != 0 {
		goto l
	}
	Fn2323(m, aq)
	a = m.M
l:
	if j != 0 {
		goto Y
	}
	c = 0
	goto b
T:
	do = m.G0
	C = do - 16
	m.G0 = C
	a1 = Fn2340(m, l0, 19708364, C+12)
	a = m.M
	if a1 < 1 {
		a5 = a1
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a2 = Fn2345(m, dp)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = a4
	if a4 != 0 {
		goto t
	}
	Fn2323(m, av)
	a = m.M
t:
	if a2 < 1 {
		a5 = a2
		goto s
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, dr, 16996673)
	a = m.M
	a7 = dq
Z:
	m.G0 = C + 16
	if a7 != 0 {
		goto W
	}
	c = 0
	goto b
U:
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l == 0 {
		dk = 0
		dl = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, dl, 16930704)
		a = m.M
		c = dk
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
aa:
	B = Fn2349(m, l, 19708364)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto u
	}
	Fn2323(m, l)
	a = m.M
u:
	if B == 0 {
		c = 0
		goto b
	}
	aW = Fn2345(m, B)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto v
	}
	Fn2323(m, B)
	a = m.M
v:
	aZ = 0
	if aW < aZ {
		c = aZ
		goto b
	}
	a0 = aW
	goto V
s:
	if a5 != 0 {
		goto ab
	}
	a6 = 19619644
ac:
	a7 = a6
	goto Z
ab:
	a6 = 0
	goto ac
X:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+55))))
	if dv == 0 {
		dw = 0
		dx = *(*int32)(unsafe.Add(a, _consts[143]))
		Fn4467(m, dx, 16868854)
		a = m.M
		j = dw
		goto c
	}
	a8 = 0
	dy = Fn8092(m, l0)
	a = m.M
	if dy < a8 {
		c = a8
		goto b
	}
	k = 0
	dz = m.G0
	S = dz - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l0
	T = Fn920(m, 19712252, S+12, -2147483647, k)
	a = m.M
	if T != 0 {
		goto ad
	}
	U = -1
m:
	m.G0 = S + 16
	if U < 0 {
		j = k
		goto c
	}
	dA = m.G0
	V = dA - 16
	m.G0 = V
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if n != 0 {
		goto ae
	}
	aw = 0
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	dB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aw < dB {
		goto af
	}
	Fn4467(m, bb, 16798682)
	a = m.M
	f = aw
h:
	m.G0 = V + 16
	if f == 0 {
		j = k
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if dC == 0 {
		c = f
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if dD == 0 {
		c = f
		goto b
	}
	dE = m.G0
	D = dE - 16
	m.G0 = D
	if f != 0 {
		goto ag
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	aR = -1
w:
	m.G0 = D + 16
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto x
	}
	Fn2323(m, f)
	a = m.M
x:
	bo = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*int32)(unsafe.Add(a, uint32(dJ+88)))
	if bp == bo {
		bq = bo
		goto ah
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	bq = dK
ah:
	if bq != 0 {
		j = k
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 140
	dL = m.G0
	X = dL - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = b + 112
	br = 4
	dM = *(*int32)(unsafe.Add(a, uint32(W+br)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM+87))))
	if dN&br != 0 {
		goto ai
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dP, 16900702)
	a = m.M
	bs = dO
aj:
	m.G0 = X + 16
	if bs == 0 {
		j = k
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bt {
		E = az
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bt + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	E = dS
ak:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	fI = int64(*(*int32)(unsafe.Add(a, uint32(E+8))))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fH - fI
	F = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if F != 0 {
		goto al
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto y
	}
	Fn2323(m, E)
	a = m.M
y:
	dT = m.G0
	bw = 32
	p = dT - bw
	m.G0 = p
	fJ = *(*int64)(unsafe.Add(a, uint32(b+144)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fJ
	dU = *(*int32)(unsafe.Add(a, uint32(b+152)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dU
	fK = *(*int64)(unsafe.Add(a, uint32(b+156)))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = fK
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b+164))))
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(dV)
	dW = Fn1802(m, p, 21, 1, 0)
	a = m.M
	m.G0 = p + bw
	c = dW
	goto b
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		U = k
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ba
	if ba != 0 {
		U = k
		goto m
	}
	Fn2323(m, T)
	a = m.M
	U = k
	goto m
ae:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
am:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	ax = Fn920(m, 19722660, V+12, -2147483647, 0)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		f = ax
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		f = ax
		goto h
	}
	Fn2323(m, n)
	a = m.M
	f = ax
	goto h
af:
	Fn4467(m, bb, 16930704)
	a = m.M
	f = aw
	goto h
ag:
	dF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+84)))
	bf = dG & 16777216
	if bf != 0 {
		o = f
		goto z
	}
	bg = Fn509(m, f)
	a = m.M
	if bg != 0 {
		o = bg
		goto z
	}
	aR = -1
	goto w
z:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if 15 < uint32(bh) {
		goto an
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_s(dH * (1 - bh&3))
	bj = 0
ao:
	if bf != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto n
	}
	Fn2323(m, o)
	a = m.M
n:
	fG = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if bj != 0 {
		goto ap
	}
	c9 = fG
aq:
	aR = c9
	goto w
an:
	bi = 8
	ay = 1
	dI = Fn1805(m, o, D+bi, bi, ay, ay, ay)
	a = m.M
	bj = int32(uint32(dI) >> 31)
	goto ao
ap:
	c9 = -1
	goto aq
ai:
	dQ = *(*int32)(unsafe.Add(a, uint32(W+8)))
	dR = Fn4600(m, W, W+16, dQ, 16963175, X+12, 0)
	a = m.M
	bs = dR
	goto aj
al:
	dX = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dX
	aA = 0
	x = Fn920(m, 19712992, b+168, -2147483647, aA)
	a = m.M
	if x == aA {
		j = aA
		goto c
	}
	fS = *(*float64)(unsafe.Add(a, uint32(l0+88)))
	bx = base.I32_trunc_sat_f64_s(base.F64_mul(fS, base.F64_convert_i32_s(F)))
	if bx < 1 {
		goto A
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	by = l0 + 32
	Y = bx
	aB = 1
ar:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dZ = m.G0
	q = dZ - 16
	m.G0 = q
	bA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if fL != 0 {
		goto B
	}
	if bz != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bA
	d0 = Fn920(m, 19720188, q+12, -2147483647, 0)
	a = m.M
	G = d0
as:
	if G != 0 {
		goto at
	}
	Z = -1
o:
	m.G0 = q + 16
	if Z < 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY + 16
	bE = b + 96
	d2 = 0
	d3 = m.G0
	H = d3 - 16
	m.G0 = H
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if bD == d2 {
		goto au
	}
	r = Fn2349(m, bD, 19709856)
	a = m.M
	if r != 0 {
		goto av
	}
	g = 0
e:
	m.G0 = H + 16
	ee = m.G0
	ac = ee - 16
	m.G0 = ac
	if g == 0 {
		I = -1
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bI+87))))
	if ef&16 != 0 {
		I = 0
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	eh = *(*int32)(unsafe.Add(a, _consts[10]))
	ei = Fn4454(m, eh, 17023138, ac)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		I = -1
		goto i
	}
	aD = -1
	bK = bJ + aD
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		I = aD
		goto i
	}
	Fn2323(m, g)
	a = m.M
	I = aD
i:
	m.G0 = ac + 16
	if I < 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto C
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto C
	}
	Fn2323(m, g)
	a = m.M
C:
	if F < bL {
		goto aw
	}
	ej = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ej
	bO = 0
	d = Fn920(m, 19712992, b+168, -2147483647, bO)
	a = m.M
	if d == bO {
		goto a
	}
	bP = 4
	ek = *(*int32)(unsafe.Add(a, uint32(d+bP)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+87))))
	if el&bP != 0 {
		goto ax
	}
	em = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, em, 16890507)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto a
	}
D:
	Fn2323(m, d)
	a = m.M
a:
	j = x
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	fN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fN + base.I64_extend_i32_u(aF)
	ca = 0
	if K == ca {
		aN = ca
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cc = cb + 16
	aG = cc + aF
	eC = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	aH = cc + eC
	if uint32(aG) < uint32(aH) {
		goto ay
	}
	P = K
	aK = aG
	aL = 0
F:
	if aK != aH {
		aN = P
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19571608
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17038680
	cF = 16
	cG = b + cF
	fd = 0
	fe = m.G0
	Q = fe - cF
	m.G0 = Q
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if cE == fd {
		goto az
	}
	u = Fn2349(m, cE, 19709856)
	a = m.M
	if u != 0 {
		goto aA
	}
	i = 0
f:
	m.G0 = Q + 16
	fp = m.G0
	an = fp - 16
	m.G0 = an
	if i == 0 {
		R = -1
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if fq&16 != 0 {
		R = 0
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	*(*int32)(unsafe.Add(a, uint32(an))) = fr
	fs = *(*int32)(unsafe.Add(a, _consts[10]))
	ft = Fn4454(m, fs, 17023138, an)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		R = -1
		goto j
	}
	aM = -1
	cM = cL + aM
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		R = aM
		goto j
	}
	Fn2323(m, i)
	a = m.M
	R = aM
j:
	m.G0 = an + 16
	if R < 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(i+8)))
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto G
	}
	Fn2323(m, i)
	a = m.M
G:
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(fv)
	if P <= fu+aL {
		aN = P
		goto p
	}
	fw = *(*int32)(unsafe.Add(a, _consts[143]))
	Fn4467(m, fw, 16854908)
	a = m.M
	goto a
A:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ez = m.G0
	s = ez - 16
	m.G0 = s
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if fM != 0 {
		goto H
	}
	if b6 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b7
	eA = Fn920(m, 19720188, s+12, -2147483647, 0)
	a = m.M
	J = eA
aB:
	if J != 0 {
		goto aC
	}
	ae = -1
q:
	m.G0 = s + 16
	if ae < 0 {
		goto a
	}
	aF = 0
	K = F
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(q))) = 17038680
	d1 = Fn915(m, bA, 19721116, 17019319, q)
	a = m.M
	G = d1
	goto as
at:
	aC = 0
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		Z = aC
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		Z = aC
		goto o
	}
	Fn2323(m, G)
	a = m.M
	Z = aC
	goto o
au:
	bF = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if bF == 0 {
		goto aD
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if d4 != 0 {
		g = 0
		goto e
	}
aD:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4466(m, aa, d6, 16896653)
	a = m.M
	g = d5
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bE
	d7 = Fn2373(m, r)
	a = m.M
	if d7 != 0 {
		goto aE
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d9
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[10]))
	ec = Fn4459(m, aa, eb, 16904163, H)
	a = m.M
	ab = ea
aF:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		g = ab
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		g = ab
		goto e
	}
	Fn2323(m, r)
	a = m.M
	g = ab
	goto e
aE:
	ed = Fn910(m, aa, r, 17031088, bE)
	a = m.M
	ab = ed
	goto aF
I:
	b5 = Y - b4
	if 0 < b5 {
		Y = b5
		aB = b3
		goto ar
	}
	goto A
aw:
	b3 = aB << 1
	b4 = aB
	goto I
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto J
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto J
	}
	Fn2323(m, d)
	a = m.M
J:
	if b0 != 0 {
		b3 = 1
		b4 = b0
		goto I
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	aF = Y
	K = F - bL
	goto E
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 132
	en = m.G0
	ad = en - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b + 80
	bS = 4
	eo = *(*int32)(unsafe.Add(a, uint32(d+bS)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+87))))
	if ep&bS != 0 {
		goto aH
	}
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, er, 16900702)
	a = m.M
	bT = eq
aI:
	m.G0 = ad + 16
	if bT != 0 {
		goto aJ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV == 0 {
		goto D
	}
	goto a
aJ:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if eu&8 != 0 {
		goto aG
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ev
	ew = *(*int32)(unsafe.Add(a, _consts[10]))
	ex = Fn4454(m, ew, 17023377, b+64)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto a
	}
	goto D
aH:
	es = *(*int32)(unsafe.Add(a, uint32(d+8)))
	et = Fn4600(m, d, d+16, es, 16890454, ad+12, 0)
	a = m.M
	bT = et
	goto aI
H:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(s))) = 17038680
	eB = Fn915(m, b7, 19721116, 17019319, s)
	a = m.M
	J = eB
	goto aB
aC:
	aE = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		ae = aE
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		ae = aE
		goto q
	}
	Fn2323(m, J)
	a = m.M
	ae = aE
	goto q
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ao == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ
	if cQ != 0 {
		goto r
	}
	Fn2323(m, ao)
	a = m.M
r:
	fx = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	ap = Fn920(m, 19721116, b+168, -2147483646, 0)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto K
	}
	Fn2323(m, x)
	a = m.M
K:
	if ap != 0 {
		goto aK
	}
	c = 0
	goto b
ay:
	cd = l0 + 32
	L = K
	af = aG
	ce = 0
aL:
	cf = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	cg = b + 48
	eD = 0
	eE = m.G0
	N = eE - 16
	m.G0 = N
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if cf == eD {
		goto aM
	}
	t = Fn2349(m, cf, 19709856)
	a = m.M
	if t != 0 {
		goto aN
	}
	h = 0
g:
	m.G0 = N + 16
	eP = m.G0
	ai = eP - 16
	m.G0 = ai
	if h == 0 {
		O = -1
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h+4)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(ck+87))))
	if eQ&16 != 0 {
		O = 0
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = eR
	eS = *(*int32)(unsafe.Add(a, _consts[10]))
	eT = Fn4454(m, eS, 17023138, ai)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		O = -1
		goto k
	}
	aI = -1
	cm = cl + aI
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		O = aI
		goto k
	}
	Fn2323(m, h)
	a = m.M
	O = aI
k:
	m.G0 = ai + 16
	if O < 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto L
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto L
	}
	Fn2323(m, h)
	a = m.M
L:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eV + 1
	eW = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eW
	cp = 0
	e = Fn920(m, 19712992, b+168, -2147483647, cp)
	a = m.M
	if e == cp {
		goto a
	}
	cq = 4
	eX = *(*int32)(unsafe.Add(a, uint32(e+cq)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX+87))))
	if eY&cq != 0 {
		goto aO
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, eZ, 16890507)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto a
	}
M:
	Fn2323(m, e)
	a = m.M
	goto a
aP:
	P = y
	aK = aJ
	aL = z
	goto F
aM:
	ch = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if ch == 0 {
		goto aQ
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	if eF != 0 {
		h = 0
		goto g
	}
aQ:
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4466(m, ag, eH, 16896653)
	a = m.M
	h = eG
	goto g
aN:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cg
	eI = Fn2373(m, t)
	a = m.M
	if eI != 0 {
		goto aR
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+12)))
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[10]))
	eN = Fn4459(m, ag, eM, 16904163, N)
	a = m.M
	ah = eL
aS:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		h = ah
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		h = ah
		goto g
	}
	Fn2323(m, t)
	a = m.M
	h = ah
	goto g
aR:
	eO = Fn910(m, ag, t, 17031088, cg)
	a = m.M
	ah = eO
	goto aS
aT:
	fb = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto N
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto N
	}
	Fn2323(m, e)
	a = m.M
N:
	ak = eU + ce
	if fb == 0 {
		goto aU
	}
	y = L
	z = ak
O:
	if y <= z {
		P = y
		aK = af
		aL = z
		goto F
	}
	aJ = af + 1
	if uint32(aJ) < uint32(aH) {
		L = y
		af = aJ
		ce = z
		goto aL
	}
	goto aP
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 132
	e0 = m.G0
	aj = e0 - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b + 32
	ct = 4
	e1 = *(*int32)(unsafe.Add(a, uint32(e+ct)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+87))))
	if e2&ct != 0 {
		goto aV
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, e4, 16900702)
	a = m.M
	cu = e3
aW:
	m.G0 = aj + 16
	if cu != 0 {
		goto aX
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto a
	}
	goto M
aX:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cy+87))))
	if e7&8 != 0 {
		goto aT
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	e9 = *(*int32)(unsafe.Add(a, _consts[10]))
	fa = Fn4454(m, e9, 17023377, b)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto a
	}
	goto M
aV:
	e5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	e6 = Fn4600(m, e, e+16, e5, 16890454, aj+12, 0)
	a = m.M
	cu = e6
	goto aW
aU:
	if !(ak <= L) {
		y = L
		z = ak
		goto O
	}
	fO = int64(*(*int32)(unsafe.Add(a, uint32(b)+156)))
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cD
	fc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	fP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fO + fP
	y = L - ak
	z = cD
	goto O
az:
	cH = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if cH == 0 {
		goto aY
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	if ff != 0 {
		i = 0
		goto f
	}
aY:
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4466(m, al, fh, 16896653)
	a = m.M
	i = fg
	goto f
aA:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cG
	fi = Fn2373(m, u)
	a = m.M
	if fi != 0 {
		goto aZ
	}
	fj = *(*int32)(unsafe.Add(a, uint32(u+4)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+12)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = fk
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[10]))
	fn = Fn4459(m, al, fm, 16904163, Q)
	a = m.M
	am = fl
a0:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		i = am
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		i = am
		goto f
	}
	Fn2323(m, u)
	a = m.M
	i = am
	goto f
aZ:
	fo = Fn910(m, al, u, 16963141, cG)
	a = m.M
	am = fo
	goto a0
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cT {
		goto P
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cU
	if cU != 0 {
		goto P
	}
	Fn2323(m, ap)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	fy = m.G0
	cV = 32
	v = fy - cV
	m.G0 = v
	fQ = *(*int64)(unsafe.Add(a, uint32(b+144)))
	*(*int64)(unsafe.Add(a, uint32(v))) = fQ
	fz = *(*int32)(unsafe.Add(a, uint32(b+152)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fz
	fR = *(*int64)(unsafe.Add(a, uint32(b+156)))
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = fR
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b+164))))
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(fA)
	fB = Fn1802(m, v, 21, 1, 0)
	a = m.M
	m.G0 = v + cV
	c = fB
	goto b
Y:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = fD + 88
	ar = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = fC
	fE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	A = 0
	as = Fn920(m, 19721116, b+168, -2147483646, A)
	a = m.M
	if ar == A {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	cZ = aO + 88
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if w != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ar
Q:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto R
	}
	Fn2323(m, j)
	a = m.M
R:
	if as == 0 {
		c = A
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		c = A
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		c = A
		goto b
	}
	Fn2323(m, as)
	a = m.M
	c = A
	goto b
d:
	goto Q
a1:
	fF = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if fF == 0 {
		goto a2
	}
	aP = aO + 88
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = c0
	Fn1187(m, w, ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = w
	if at == c0 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto d
	}
	Fn2323(m, at)
	a = m.M
	goto Q
a2:
	*(*int32)(unsafe.Add(a, uint32(aO+88))) = ar
	c3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c3 {
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c4
	if c4 != 0 {
		goto d
	}
	Fn2323(m, w)
	a = m.M
	goto d
}
func Fn8872(m *base.Module, l0 int32) {
	a := m.M
	var cv, ao, ap, O, aq, cw, ar, cx, cy, as, at, P, au, N, cz, av int32
	var u, aw, ax, cA, ay, cB, az, Q, cC, cD, cE, aA, c, cF, cG, cH int32
	var cI, v, aB, aC, cJ, aD, cK, aE, R, cL, cM, cN, aF, d, cO, cP int32
	var cQ, aG, S, aH, w, aI, aJ, cR, aK, cS, aL, T, cT, cU, cV, aM int32
	var e, cW, cX, cY, aN, U, aO, x, aP, aQ, cZ, aR, c0, aS, V, c1 int32
	var c2, c3, aT, f, c4, c5, c6, aU, W, aV, y, aW, aX, c7, aY, c8 int32
	var aZ, X, c9, da, db, a0, g, dc, dd, de, a1, a2, Y, a3, z, a4 int32
	var a5, df, a6, dg, a7, Z, dh, di, dj, a8, h, dk, dl, dm, a9, dn int32
	var do, ba, A, bb, bc, dp, bd, dq, be, aa, dr, ds, dt, bf, i, du int32
	var dv, dw, dx, b, bg, ab, dy, bh, dz, L, ac, ad, bi, B, bj, bk int32
	var dA, bl, dB, bm, ae, dC, dD, dE, bn, j, dF, dG, dH, bo, C, bp int32
	var bq, dI, br, dJ, bs, af, dK, dL, dM, bt, k, dN, dO, dP, bu, D int32
	var bv, bw, dQ, bx, dR, by, ag, dS, dT, dU, bz, l, dV, dW, dX, E int32
	var bA, bB, dY, bC, dZ, bD, ah, d0, d1, d2, bE, n, d3, d4, d5, bF int32
	var F, bG, bH, d6, bI, d7, bJ, ai, d8, d9, ea, bK, o, eb, ec, ed int32
	var bL, G, bM, bN, ee, bO, ef, bP, aj, eg, eh, ei, bQ, p, ej, ek int32
	var el, em, en, bR, H, bS, bT, eo, bU, ep, bV, ak, eq, er, es, bW int32
	var q, et, eu, ev, bX, I, bY, bZ, ew, b0, ex, b1, al, ey, ez, eA int32
	var b2, r, eB, eC, eD, b3, J, b4, b5, eE, b6, eF, b7, am, eG, eH int32
	var eI, b8, s, eJ, eK, eL, K, b9, ca, eM, cb, eN, cc, an, eO, eP int32
	var eQ, cd, t, eR, eS, eT int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cG, cP, cX, c5, dd, dl, dv, dG, dO, dW, d4, ec, ek, eu, eC, eK
	_ = eS
	if l0 == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	if cv != 0 {
		goto a
	}
	ao = l0 + 272
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 0 {
		goto e
	}
	O = l0 + 636
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	aq = l0 + 260
	cw = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.T0[ap].(func(*base.Module, int32))(m, cw)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = ar
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cx + -1
e:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	as = l0 + 396
	at = l0 + 20
	P = cy
f:
	if P != 0 {
		N = P
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	if au == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	N = au
g:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	av = *(*int32)(unsafe.Add(a, uint32(N+36)))
	if av == 0 {
		goto i
	}
	u = l0
j:
	aw = *(*int32)(unsafe.Add(a, uint32(u+516)))
	if aw != 0 {
		u = aw
		goto j
	}
	ax = u + 592
	cA = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = av + -8
	cB = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = cB + 8
	Q = cA - az
	*(*int32)(unsafe.Add(a, uint32(ax))) = Q
	cC = *(*int32)(unsafe.Add(a, uint32(u+600)))
	if !(uint32(cC) < 2) {
		cD = *(*int32)(unsafe.Add(a, uint32(u+596)))
		cE = m.G0
		aA = 48
		c = cE - aA
		m.G0 = c
		ce = *(*int64)(unsafe.Add(a, uint32(u+560)))
		*(*int32)(unsafe.Add(a, uint32(c+40))) = 1885
		*(*int32)(unsafe.Add(a, uint32(c+28))) = cD
		*(*int32)(unsafe.Add(a, uint32(c+24))) = Q
		*(*int32)(unsafe.Add(a, uint32(c+20))) = az
		*(*int32)(unsafe.Add(a, uint32(c+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(Q), base.F32_convert_i64_u(ce)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = ce
		*(*int32)(unsafe.Add(a, uint32(c))) = u
		cF = *(*int32)(unsafe.Add(a, _consts[145]))
		cG = Fn9489(m, cF, 17037889, c)
		a = m.M
		m.G0 = c + aA
	}
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	m.T0[cH].(func(*base.Module, int32))(m, ay)
	a = m.M
i:
	cI = *(*int32)(unsafe.Add(a, uint32(N+44)))
	Fn8885(m, cI, l0)
	a = m.M
	v = l0
k:
	aB = *(*int32)(unsafe.Add(a, uint32(v+516)))
	if aB != 0 {
		v = aB
		goto k
	}
	aC = v + 592
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = N + -8
	cK = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cK + 8
	R = cJ - aE
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
	cL = *(*int32)(unsafe.Add(a, uint32(v+600)))
	if !(uint32(cL) < 2) {
		cM = *(*int32)(unsafe.Add(a, uint32(v+596)))
		cN = m.G0
		aF = 48
		d = cN - aF
		m.G0 = d
		cf = *(*int64)(unsafe.Add(a, uint32(v+560)))
		*(*int32)(unsafe.Add(a, uint32(d+40))) = 1887
		*(*int32)(unsafe.Add(a, uint32(d+28))) = cM
		*(*int32)(unsafe.Add(a, uint32(d+24))) = R
		*(*int32)(unsafe.Add(a, uint32(d+20))) = aE
		*(*int32)(unsafe.Add(a, uint32(d+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(d+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(R), base.F32_convert_i64_u(cf)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = cf
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		cO = *(*int32)(unsafe.Add(a, _consts[145]))
		cP = Fn9489(m, cO, 17037889, d)
		a = m.M
		m.G0 = d + aF
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(at)))
	m.T0[cQ].(func(*base.Module, int32))(m, aD)
	a = m.M
	P = cz
	goto f
a:
	return
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	if aG == 0 {
		goto l
	}
	S = aG
m:
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	w = l0
n:
	aI = *(*int32)(unsafe.Add(a, uint32(w+516)))
	if aI != 0 {
		w = aI
		goto n
	}
	aJ = w + 592
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = S + -8
	cS = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cS + 8
	T = cR - aL
	*(*int32)(unsafe.Add(a, uint32(aJ))) = T
	cT = *(*int32)(unsafe.Add(a, uint32(w+600)))
	if !(uint32(cT) < 2) {
		cU = *(*int32)(unsafe.Add(a, uint32(w+596)))
		cV = m.G0
		aM = 48
		e = cV - aM
		m.G0 = e
		cg = *(*int64)(unsafe.Add(a, uint32(w+560)))
		*(*int32)(unsafe.Add(a, uint32(e+40))) = 1894
		*(*int32)(unsafe.Add(a, uint32(e+28))) = cU
		*(*int32)(unsafe.Add(a, uint32(e+24))) = T
		*(*int32)(unsafe.Add(a, uint32(e+20))) = aL
		*(*int32)(unsafe.Add(a, uint32(e+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(e+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(T), base.F32_convert_i64_u(cg)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = cg
		*(*int32)(unsafe.Add(a, uint32(e))) = w
		cW = *(*int32)(unsafe.Add(a, _consts[145]))
		cX = Fn9489(m, cW, 17037889, e)
		a = m.M
		m.G0 = e + aM
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[cY].(func(*base.Module, int32))(m, aK)
	a = m.M
	if aH != 0 {
		S = aH
		goto m
	}
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+324)))
	if aN == 0 {
		goto o
	}
	U = aN
p:
	aO = *(*int32)(unsafe.Add(a, uint32(U+8)))
	x = l0
q:
	aP = *(*int32)(unsafe.Add(a, uint32(x+516)))
	if aP != 0 {
		x = aP
		goto q
	}
	aQ = x + 592
	cZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = U + -8
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = c0 + 8
	V = cZ - aS
	*(*int32)(unsafe.Add(a, uint32(aQ))) = V
	c1 = *(*int32)(unsafe.Add(a, uint32(x+600)))
	if !(uint32(c1) < 2) {
		c2 = *(*int32)(unsafe.Add(a, uint32(x+596)))
		c3 = m.G0
		aT = 48
		f = c3 - aT
		m.G0 = f
		ch = *(*int64)(unsafe.Add(a, uint32(x+560)))
		*(*int32)(unsafe.Add(a, uint32(f+40))) = 1901
		*(*int32)(unsafe.Add(a, uint32(f+28))) = c2
		*(*int32)(unsafe.Add(a, uint32(f+24))) = V
		*(*int32)(unsafe.Add(a, uint32(f+20))) = aS
		*(*int32)(unsafe.Add(a, uint32(f+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(f+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(V), base.F32_convert_i64_u(ch)))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ch
		*(*int32)(unsafe.Add(a, uint32(f))) = x
		c4 = *(*int32)(unsafe.Add(a, _consts[145]))
		c5 = Fn9489(m, c4, 17037889, f)
		a = m.M
		m.G0 = f + aT
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[c6].(func(*base.Module, int32))(m, aR)
	a = m.M
	if aO != 0 {
		U = aO
		goto p
	}
o:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	if aU == 0 {
		goto r
	}
	W = aU
s:
	aV = *(*int32)(unsafe.Add(a, uint32(W+8)))
	y = l0
t:
	aW = *(*int32)(unsafe.Add(a, uint32(y+516)))
	if aW != 0 {
		y = aW
		goto t
	}
	aX = y + 592
	c7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = W + -8
	c8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = c8 + 8
	X = c7 - aZ
	*(*int32)(unsafe.Add(a, uint32(aX))) = X
	c9 = *(*int32)(unsafe.Add(a, uint32(y+600)))
	if !(uint32(c9) < 2) {
		da = *(*int32)(unsafe.Add(a, uint32(y+596)))
		db = m.G0
		a0 = 48
		g = db - a0
		m.G0 = g
		ci = *(*int64)(unsafe.Add(a, uint32(y+560)))
		*(*int32)(unsafe.Add(a, uint32(g+40))) = 1908
		*(*int32)(unsafe.Add(a, uint32(g+28))) = da
		*(*int32)(unsafe.Add(a, uint32(g+24))) = X
		*(*int32)(unsafe.Add(a, uint32(g+20))) = aZ
		*(*int32)(unsafe.Add(a, uint32(g+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(g+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(X), base.F32_convert_i64_u(ci)))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ci
		*(*int32)(unsafe.Add(a, uint32(g))) = y
		dc = *(*int32)(unsafe.Add(a, _consts[145]))
		dd = Fn9489(m, dc, 17037889, g)
		a = m.M
		m.G0 = g + a0
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[de].(func(*base.Module, int32))(m, aY)
	a = m.M
	if aV != 0 {
		W = aV
		goto s
	}
r:
	a1 = l0 + 332
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		goto u
	}
	Y = a2
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	z = l0
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(z+516)))
	if a4 != 0 {
		z = a4
		goto w
	}
	a5 = z + 592
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = Y + -8
	dg = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dg + 8
	Z = df - a7
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	dh = *(*int32)(unsafe.Add(a, uint32(z+600)))
	if !(uint32(dh) < 2) {
		di = *(*int32)(unsafe.Add(a, uint32(z+596)))
		dj = m.G0
		a8 = 48
		h = dj - a8
		m.G0 = h
		cj = *(*int64)(unsafe.Add(a, uint32(z+560)))
		*(*int32)(unsafe.Add(a, uint32(h+40))) = 1915
		*(*int32)(unsafe.Add(a, uint32(h+28))) = di
		*(*int32)(unsafe.Add(a, uint32(h+24))) = Z
		*(*int32)(unsafe.Add(a, uint32(h+20))) = a7
		*(*int32)(unsafe.Add(a, uint32(h+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(h+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(Z), base.F32_convert_i64_u(cj)))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = cj
		*(*int32)(unsafe.Add(a, uint32(h))) = z
		dk = *(*int32)(unsafe.Add(a, _consts[145]))
		dl = Fn9489(m, dk, 17037889, h)
		a = m.M
		m.G0 = h + a8
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dm].(func(*base.Module, int32))(m, a6)
	a = m.M
	if a3 != 0 {
		Y = a3
		goto v
	}
u:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a1))) = a9
	dn = *(*int32)(unsafe.Add(a, uint32(l0+404)))
	Fn8885(m, dn, l0)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(l0+400)))
	Fn8885(m, do, l0)
	a = m.M
	Fn8886(m, l0+456)
	a = m.M
	Fn8886(m, l0+480)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l0+248)))
	if ba == a9 {
		goto x
	}
	A = l0
y:
	bb = *(*int32)(unsafe.Add(a, uint32(A+516)))
	if bb != 0 {
		A = bb
		goto y
	}
	bc = A + 592
	dp = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = ba + -8
	dq = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = dq + 8
	aa = dp - be
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	dr = *(*int32)(unsafe.Add(a, uint32(A+600)))
	if !(uint32(dr) < 2) {
		ds = *(*int32)(unsafe.Add(a, uint32(A+596)))
		dt = m.G0
		bf = 48
		i = dt - bf
		m.G0 = i
		ck = *(*int64)(unsafe.Add(a, uint32(A+560)))
		*(*int32)(unsafe.Add(a, uint32(i+40))) = 1922
		*(*int32)(unsafe.Add(a, uint32(i+28))) = ds
		*(*int32)(unsafe.Add(a, uint32(i+24))) = aa
		*(*int32)(unsafe.Add(a, uint32(i+20))) = be
		*(*int32)(unsafe.Add(a, uint32(i+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(i+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(aa), base.F32_convert_i64_u(ck)))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = ck
		*(*int32)(unsafe.Add(a, uint32(i))) = A
		du = *(*int32)(unsafe.Add(a, _consts[145]))
		dv = Fn9489(m, du, 17037889, i)
		a = m.M
		m.G0 = i + bf
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dw].(func(*base.Module, int32))(m, bd)
	a = m.M
x:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+528))))
	if dx != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	if b == 0 {
		goto b
	}
	bg = b + 20
	ab = *(*int32)(unsafe.Add(a, uint32(bg)))
	if ab != 0 {
		goto z
	}
	bh = 0
A:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	L = ab
c:
	if L == bh {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	ad = L + 4
	if ac == 0 {
		L = ad
		goto c
	}
	Fn8873(m, ac+24)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	if bi == 0 {
		L = ad
		goto c
	}
	B = l0
C:
	bj = *(*int32)(unsafe.Add(a, uint32(B+516)))
	if bj != 0 {
		B = bj
		goto C
	}
	bk = B + 592
	dA = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = bi + -8
	dB = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = dB + 8
	ae = dA - bm
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae
	dC = *(*int32)(unsafe.Add(a, uint32(B+600)))
	if !(uint32(dC) < 2) {
		dD = *(*int32)(unsafe.Add(a, uint32(B+596)))
		dE = m.G0
		bn = 48
		j = dE - bn
		m.G0 = j
		cl = *(*int64)(unsafe.Add(a, uint32(B+560)))
		*(*int32)(unsafe.Add(a, uint32(j+40))) = 7947
		*(*int32)(unsafe.Add(a, uint32(j+28))) = dD
		*(*int32)(unsafe.Add(a, uint32(j+24))) = ae
		*(*int32)(unsafe.Add(a, uint32(j+20))) = bm
		*(*int32)(unsafe.Add(a, uint32(j+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(j+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ae), base.F32_convert_i64_u(cl)))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cl
		*(*int32)(unsafe.Add(a, uint32(j))) = B
		dF = *(*int32)(unsafe.Add(a, _consts[145]))
		dG = Fn9489(m, dF, 17037889, j)
		a = m.M
		m.G0 = j + bn
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dH].(func(*base.Module, int32))(m, bl)
	a = m.M
	L = ad
	goto c
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+420)))
	if bF == 0 {
		goto D
	}
	F = l0
E:
	bG = *(*int32)(unsafe.Add(a, uint32(F+516)))
	if bG != 0 {
		F = bG
		goto E
	}
	bH = F + 592
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = bF + -8
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = d7 + 8
	ai = d6 - bJ
	*(*int32)(unsafe.Add(a, uint32(bH))) = ai
	d8 = *(*int32)(unsafe.Add(a, uint32(F+600)))
	if !(uint32(d8) < 2) {
		d9 = *(*int32)(unsafe.Add(a, uint32(F+596)))
		ea = m.G0
		bK = 48
		o = ea - bK
		m.G0 = o
		cp = *(*int64)(unsafe.Add(a, uint32(F+560)))
		*(*int32)(unsafe.Add(a, uint32(o+40))) = 1932
		*(*int32)(unsafe.Add(a, uint32(o+28))) = d9
		*(*int32)(unsafe.Add(a, uint32(o+24))) = ai
		*(*int32)(unsafe.Add(a, uint32(o+20))) = bJ
		*(*int32)(unsafe.Add(a, uint32(o+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(o+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ai), base.F32_convert_i64_u(cp)))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = cp
		*(*int32)(unsafe.Add(a, uint32(o))) = F
		eb = *(*int32)(unsafe.Add(a, _consts[145]))
		ec = Fn9489(m, eb, 17037889, o)
		a = m.M
		m.G0 = o + bK
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[ed].(func(*base.Module, int32))(m, bI)
	a = m.M
D:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+504)))
	if bL == 0 {
		goto F
	}
	G = l0
G:
	bM = *(*int32)(unsafe.Add(a, uint32(G+516)))
	if bM != 0 {
		G = bM
		goto G
	}
	bN = G + 592
	ee = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = bL + -8
	ef = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = ef + 8
	aj = ee - bP
	*(*int32)(unsafe.Add(a, uint32(bN))) = aj
	eg = *(*int32)(unsafe.Add(a, uint32(G+600)))
	if !(uint32(eg) < 2) {
		eh = *(*int32)(unsafe.Add(a, uint32(G+596)))
		ei = m.G0
		bQ = 48
		p = ei - bQ
		m.G0 = p
		cq = *(*int64)(unsafe.Add(a, uint32(G+560)))
		*(*int32)(unsafe.Add(a, uint32(p+40))) = 1933
		*(*int32)(unsafe.Add(a, uint32(p+28))) = eh
		*(*int32)(unsafe.Add(a, uint32(p+24))) = aj
		*(*int32)(unsafe.Add(a, uint32(p+20))) = bP
		*(*int32)(unsafe.Add(a, uint32(p+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(p+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(aj), base.F32_convert_i64_u(cq)))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = cq
		*(*int32)(unsafe.Add(a, uint32(p))) = G
		ej = *(*int32)(unsafe.Add(a, _consts[145]))
		ek = Fn9489(m, ej, 17037889, p)
		a = m.M
		m.G0 = p + bQ
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[el].(func(*base.Module, int32))(m, bO)
	a = m.M
F:
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	en = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[en].(func(*base.Module, int32))(m, em)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if bR == 0 {
		goto H
	}
	H = l0
I:
	bS = *(*int32)(unsafe.Add(a, uint32(H+516)))
	if bS != 0 {
		H = bS
		goto I
	}
	bT = H + 592
	eo = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = bR + -8
	ep = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = ep + 8
	ak = eo - bV
	*(*int32)(unsafe.Add(a, uint32(bT))) = ak
	eq = *(*int32)(unsafe.Add(a, uint32(H+600)))
	if !(uint32(eq) < 2) {
		er = *(*int32)(unsafe.Add(a, uint32(H+596)))
		es = m.G0
		bW = 48
		q = es - bW
		m.G0 = q
		cr = *(*int64)(unsafe.Add(a, uint32(H+560)))
		*(*int32)(unsafe.Add(a, uint32(q+40))) = 1938
		*(*int32)(unsafe.Add(a, uint32(q+28))) = er
		*(*int32)(unsafe.Add(a, uint32(q+24))) = ak
		*(*int32)(unsafe.Add(a, uint32(q+20))) = bV
		*(*int32)(unsafe.Add(a, uint32(q+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(q+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ak), base.F32_convert_i64_u(cr)))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = cr
		*(*int32)(unsafe.Add(a, uint32(q))) = H
		et = *(*int32)(unsafe.Add(a, _consts[145]))
		eu = Fn9489(m, et, 17037889, q)
		a = m.M
		m.G0 = q + bW
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[ev].(func(*base.Module, int32))(m, bU)
	a = m.M
H:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+424)))
	if bX == 0 {
		goto J
	}
	I = l0
K:
	bY = *(*int32)(unsafe.Add(a, uint32(I+516)))
	if bY != 0 {
		I = bY
		goto K
	}
	bZ = I + 592
	ew = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = bX + -8
	ex = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = ex + 8
	al = ew - b1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = al
	ey = *(*int32)(unsafe.Add(a, uint32(I+600)))
	if !(uint32(ey) < 2) {
		ez = *(*int32)(unsafe.Add(a, uint32(I+596)))
		eA = m.G0
		b2 = 48
		r = eA - b2
		m.G0 = r
		cs = *(*int64)(unsafe.Add(a, uint32(I+560)))
		*(*int32)(unsafe.Add(a, uint32(r+40))) = 1939
		*(*int32)(unsafe.Add(a, uint32(r+28))) = ez
		*(*int32)(unsafe.Add(a, uint32(r+24))) = al
		*(*int32)(unsafe.Add(a, uint32(r+20))) = b1
		*(*int32)(unsafe.Add(a, uint32(r+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(r+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(al), base.F32_convert_i64_u(cs)))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = cs
		*(*int32)(unsafe.Add(a, uint32(r))) = I
		eB = *(*int32)(unsafe.Add(a, _consts[145]))
		eC = Fn9489(m, eB, 17037889, r)
		a = m.M
		m.G0 = r + b2
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[eD].(func(*base.Module, int32))(m, b0)
	a = m.M
J:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if b3 == 0 {
		goto L
	}
	J = l0
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(J+516)))
	if b4 != 0 {
		J = b4
		goto M
	}
	b5 = J + 592
	eE = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = b3 + -8
	eF = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = eF + 8
	am = eE - b7
	*(*int32)(unsafe.Add(a, uint32(b5))) = am
	eG = *(*int32)(unsafe.Add(a, uint32(J+600)))
	if !(uint32(eG) < 2) {
		eH = *(*int32)(unsafe.Add(a, uint32(J+596)))
		eI = m.G0
		b8 = 48
		s = eI - b8
		m.G0 = s
		ct = *(*int64)(unsafe.Add(a, uint32(J+560)))
		*(*int32)(unsafe.Add(a, uint32(s+40))) = 1940
		*(*int32)(unsafe.Add(a, uint32(s+28))) = eH
		*(*int32)(unsafe.Add(a, uint32(s+24))) = am
		*(*int32)(unsafe.Add(a, uint32(s+20))) = b7
		*(*int32)(unsafe.Add(a, uint32(s+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(s+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(am), base.F32_convert_i64_u(ct)))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = ct
		*(*int32)(unsafe.Add(a, uint32(s))) = J
		eJ = *(*int32)(unsafe.Add(a, _consts[145]))
		eK = Fn9489(m, eJ, 17037889, s)
		a = m.M
		m.G0 = s + b8
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[eL].(func(*base.Module, int32))(m, b6)
	a = m.M
L:
	K = l0
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(K+516)))
	if b9 != 0 {
		K = b9
		goto N
	}
	ca = K + 592
	eM = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = l0 + -8
	eN = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = eN + 8
	an = eM - cc
	*(*int32)(unsafe.Add(a, uint32(ca))) = an
	eO = *(*int32)(unsafe.Add(a, uint32(K+600)))
	if !(uint32(eO) < 2) {
		eP = *(*int32)(unsafe.Add(a, uint32(K+596)))
		eQ = m.G0
		cd = 48
		t = eQ - cd
		m.G0 = t
		cu = *(*int64)(unsafe.Add(a, uint32(K+560)))
		*(*int32)(unsafe.Add(a, uint32(t+40))) = 1941
		*(*int32)(unsafe.Add(a, uint32(t+28))) = eP
		*(*int32)(unsafe.Add(a, uint32(t+24))) = an
		*(*int32)(unsafe.Add(a, uint32(t+20))) = cc
		*(*int32)(unsafe.Add(a, uint32(t+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(t+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(an), base.F32_convert_i64_u(cu)))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = cu
		*(*int32)(unsafe.Add(a, uint32(t))) = K
		eR = *(*int32)(unsafe.Add(a, _consts[145]))
		eS = Fn9489(m, eR, 17037889, t)
		a = m.M
		m.G0 = t + cd
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[eT].(func(*base.Module, int32))(m, cb)
	a = m.M
	goto a
z:
	dy = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bh = ab + dy<<2
	goto A
B:
	Fn8873(m, b)
	a = m.M
	Fn8873(m, b+132)
	a = m.M
	Fn8873(m, bg)
	a = m.M
	Fn8873(m, b+40)
	a = m.M
	Fn8873(m, b+60)
	a = m.M
	Fn8886(m, b+80)
	a = m.M
	Fn8886(m, b+104)
	a = m.M
	if dz != 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if bo == 0 {
		goto O
	}
	C = l0
P:
	bp = *(*int32)(unsafe.Add(a, uint32(C+516)))
	if bp != 0 {
		C = bp
		goto P
	}
	bq = C + 592
	dI = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = bo + -8
	dJ = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dJ + 8
	af = dI - bs
	*(*int32)(unsafe.Add(a, uint32(bq))) = af
	dK = *(*int32)(unsafe.Add(a, uint32(C+600)))
	if !(uint32(dK) < 2) {
		dL = *(*int32)(unsafe.Add(a, uint32(C+596)))
		dM = m.G0
		bt = 48
		k = dM - bt
		m.G0 = k
		cm = *(*int64)(unsafe.Add(a, uint32(C+560)))
		*(*int32)(unsafe.Add(a, uint32(k+40))) = 7959
		*(*int32)(unsafe.Add(a, uint32(k+28))) = dL
		*(*int32)(unsafe.Add(a, uint32(k+24))) = af
		*(*int32)(unsafe.Add(a, uint32(k+20))) = bs
		*(*int32)(unsafe.Add(a, uint32(k+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(k+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(af), base.F32_convert_i64_u(cm)))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = cm
		*(*int32)(unsafe.Add(a, uint32(k))) = C
		dN = *(*int32)(unsafe.Add(a, _consts[145]))
		dO = Fn9489(m, dN, 17037889, k)
		a = m.M
		m.G0 = k + bt
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dP].(func(*base.Module, int32))(m, br)
	a = m.M
O:
	bu = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if bu == 0 {
		goto d
	}
	D = l0
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(D+516)))
	if bv != 0 {
		D = bv
		goto Q
	}
	bw = D + 592
	dQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = bu + -8
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dR + 8
	ag = dQ - by
	*(*int32)(unsafe.Add(a, uint32(bw))) = ag
	dS = *(*int32)(unsafe.Add(a, uint32(D+600)))
	if !(uint32(dS) < 2) {
		dT = *(*int32)(unsafe.Add(a, uint32(D+596)))
		dU = m.G0
		bz = 48
		l = dU - bz
		m.G0 = l
		cn = *(*int64)(unsafe.Add(a, uint32(D+560)))
		*(*int32)(unsafe.Add(a, uint32(l+40))) = 7960
		*(*int32)(unsafe.Add(a, uint32(l+28))) = dT
		*(*int32)(unsafe.Add(a, uint32(l+24))) = ag
		*(*int32)(unsafe.Add(a, uint32(l+20))) = by
		*(*int32)(unsafe.Add(a, uint32(l+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(l+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ag), base.F32_convert_i64_u(cn)))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = cn
		*(*int32)(unsafe.Add(a, uint32(l))) = D
		dV = *(*int32)(unsafe.Add(a, _consts[145]))
		dW = Fn9489(m, dV, 17037889, l)
		a = m.M
		m.G0 = l + bz
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dX].(func(*base.Module, int32))(m, bx)
	a = m.M
d:
	E = l0
R:
	bA = *(*int32)(unsafe.Add(a, uint32(E+516)))
	if bA != 0 {
		E = bA
		goto R
	}
	bB = E + 592
	dY = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = b + -8
	dZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dZ + 8
	ah = dY - bD
	*(*int32)(unsafe.Add(a, uint32(bB))) = ah
	d0 = *(*int32)(unsafe.Add(a, uint32(E+600)))
	if !(uint32(d0) < 2) {
		d1 = *(*int32)(unsafe.Add(a, uint32(E+596)))
		d2 = m.G0
		bE = 48
		n = d2 - bE
		m.G0 = n
		co = *(*int64)(unsafe.Add(a, uint32(E+560)))
		*(*int32)(unsafe.Add(a, uint32(n+40))) = 7962
		*(*int32)(unsafe.Add(a, uint32(n+28))) = d1
		*(*int32)(unsafe.Add(a, uint32(n+24))) = ah
		*(*int32)(unsafe.Add(a, uint32(n+20))) = bD
		*(*int32)(unsafe.Add(a, uint32(n+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(n+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ah), base.F32_convert_i64_u(co)))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = co
		*(*int32)(unsafe.Add(a, uint32(n))) = E
		d3 = *(*int32)(unsafe.Add(a, _consts[145]))
		d4 = Fn9489(m, d3, 17037889, n)
		a = m.M
		m.G0 = n + bE
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[d5].(func(*base.Module, int32))(m, bC)
	a = m.M
	goto b
}
func Fn9076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aM, aN, O, B, l, C, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, P, a2, a3, a4, Q, y, a5, X, a6, Y, a7 int32
	var Z, a8, aa, a9, ab, R, ba, ac, ad, u, v, ae, bb, af, e, D int32
	var s, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, E int32
	var ag, ah, t, d, F, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, ai, aj, ak, z, al, bE, bF, am, an, G, ao, ap, bG int32
	var bH, bI, bJ, bK, bL, aq, ar, H, bM, S, bN, o, as, w, i, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, T, bW, bX, p, at, au, av, U, bY int32
	var bZ, aw, b0, f, g, I, ax, ay, az, aA, aB, b, x, J, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, aC, n, K, L int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aD, aE int32
	var aF, c, A, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, aG, aH, N, cH, aI, V, aJ, W, cI, h, q, r, aK, aL, j int32
	_ = ba
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	k = l0 + 72
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k+aM))))
	switch aN {
	case 0, 1, 8:
		goto k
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
	case 9:
		goto x
	case 10:
		goto y
	default:
	}
	o = l1 + 1
h:
	as = l2 - o
	if 1 <= as {
		goto z
	}
	au = o
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = au
B:
	j = 6
c:
	return j
l:
	ax = l + I
	ay = l2 - ax
	if ay < 1 {
		j = B
		goto c
	}
	az = l0 + 352
	aA = l0 + 356
	aB = l0 + 360
	b = ax
	x = 0
	J = ay
C:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+b1))))
	switch b2 + -5 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		h = b
	case 4, 5, 16:
		goto G
	case 6:
		aI = b
		goto p
	case 12:
		V = b
		goto q
	case 17, 19, 20, 21, 22:
		q = x
		r = 1
		goto e
	case 18:
		goto H
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	return g
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	return 0
s:
	b0 = Fn9079(m, l0, l1+1, l2, l3)
	a = m.M
	return b0
x:
	av = 1
	U = l1 + av
	if av <= l2-U {
		goto I
	}
	return -3
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 1
	return 7
t:
	aq = -5
	ar = 1
	H = l1 + ar
	if l2-H < ar {
		j = aq
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bM != 93 {
		o = H
		goto h
	}
	S = l1 + 2
	if l2-S < 1 {
		j = aq
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bN != 62 {
		o = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	return 0
J:
	o = l1 + 2
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
u:
	if 2 <= l2-l1 {
		goto K
	}
	return -2
v:
	if 3 <= l2-l1 {
		goto L
	}
	return -2
w:
	if 4 <= l2-l1 {
		goto M
	}
	return -2
r:
	O = 1
	B = -1
	l = l1 + O
	C = l2 - l
	if !(O <= C) {
		return -1
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k+aO))))
	switch aP + -5 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		goto f
	case 10:
		goto Q
	case 11:
		goto R
	case 12:
	case 17, 19:
		I = O
		goto l
	}
	af = 1
	e = l1 + 2
	D = l2 - e
	if af <= D {
		goto S
	}
	return -1
Q:
	bb = Fn9073(m, l0, l1+2, l2, l3)
	a = m.M
	return bb
R:
	P = l1 + 2
	if l2-P < 1 {
		j = -1
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+a2))))
	switch a3 + -20 {
	case 0:
		goto T
	default:
	case 7:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	return 0
P:
	if 4 <= uint32(C) {
		goto V
	}
	return -2
O:
	if 3 <= uint32(C) {
		goto W
	}
	return -2
N:
	if C == 1 {
		return -2
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aR != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aT == 0 {
		goto f
	}
	I = 2
	goto l
W:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aV != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aX == 0 {
		goto f
	}
	I = 3
	goto l
V:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aZ != 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if a1 == 0 {
		goto f
	}
	I = 4
	goto l
T:
	Q = l1 + 3
	if l2-Q < 6 {
		ae = -1
		goto X
	}
	y = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a5 == 67 {
		goto Y
	}
	u = Q
	v = y
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	ae = v
X:
	return ae
U:
	a4 = Fn9077(m, l0, l1+3, l2, l3)
	a = m.M
	return a4
Y:
	X = l1 + 4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a6 != 68 {
		u = X
		v = y
		goto i
	}
	Y = l1 + 5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a7 != 65 {
		u = Y
		v = y
		goto i
	}
	Z = l1 + 6
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a8 != 84 {
		u = Z
		v = y
		goto i
	}
	aa = l1 + 7
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a9 != 65 {
		u = aa
		v = y
		goto i
	}
	ab = l1 + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ba = base.B2i32(R == 91)
	if R == 91 {
		goto Z
	}
	ac = ab
aa:
	if R == 91 {
		goto ab
	}
	ad = 0
ac:
	u = ac
	v = ad
	goto i
Z:
	ac = l1 + 9
	goto aa
ab:
	ad = 8
	goto ac
S:
	s = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k+bc))))
	switch bd + -5 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
		f = e
		g = s
		goto a
	case 17, 19:
		E = af
	}
o:
	ag = e + E
	ah = l2 - ag
	if 1 <= ah {
		goto ag
	}
	return -1
af:
	if 4 <= uint32(D) {
		goto ah
	}
	return -2
ae:
	if 3 <= uint32(D) {
		goto ai
	}
	return -2
ad:
	if D == 1 {
		return -2
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bf != 0 {
		f = e
		g = s
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bh == 0 {
		f = e
		g = s
		goto a
	}
	E = 2
	goto o
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	bj = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bj != 0 {
		f = e
		g = s
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bl == 0 {
		f = e
		g = s
		goto a
	}
	E = 3
	goto o
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bn != 0 {
		f = e
		g = s
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bp == 0 {
		f = e
		g = s
		goto a
	}
	E = 4
	goto o
ag:
	t = 0
	d = ag
	F = ah
aj:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(k+bq))))
	switch br + -5 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	default:
		f = d
		g = t
		goto a
	case 4, 5, 16:
		goto an
	case 6:
		goto ao
	case 17, 18, 19, 20, 21, 22:
		G = 1
		goto m
	}
ap:
	return -1
m:
	ao = d + G
	ap = l2 - ao
	if 0 < ap {
		d = ao
		F = ap
		goto aj
	}
	goto ap
aq:
	f = z
	g = 0
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
	return 5
an:
	ai = 1
	aj = d + ai
	ak = l2 - aj
	if ak < ai {
		j = -1
		goto c
	}
	z = aj
	al = ak
ar:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k+bE))))
	switch bF + -9 {
	case 0, 1, 12:
		goto as
	case 2:
		goto at
	default:
		goto aq
	}
am:
	if 4 <= uint32(F) {
		goto au
	}
	return -2
al:
	if 3 <= uint32(F) {
		goto av
	}
	return -2
ak:
	if F == 1 {
		return -2
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bt != 0 {
		f = d
		g = t
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	bv = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bv == 0 {
		f = d
		g = t
		goto a
	}
	G = 2
	goto m
av:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	bx = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bx != 0 {
		f = d
		g = t
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	bz = m.T0[by].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bz == 0 {
		f = d
		g = t
		goto a
	}
	G = 3
	goto m
au:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bB != 0 {
		f = d
		g = t
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	bD = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bD == 0 {
		f = d
		g = t
		goto a
	}
	G = 4
	goto m
as:
	am = -1
	an = al + am
	if 0 < an {
		z = z + 1
		al = an
		goto ar
	}
	j = am
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = z + 1
	return 5
M:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if bH != 0 {
		goto k
	}
	o = l1 + 4
	goto h
L:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	bJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if bJ != 0 {
		goto k
	}
	o = l1 + 3
	goto h
K:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if bL == 0 {
		goto J
	}
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto B
z:
	w = as
	i = o
aw:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(k+bO))))
	switch bP {
	case 0, 1, 2, 3, 8, 9, 10:
		goto d
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 7:
		goto aA
	default:
	}
	p = i + 1
j:
	at = l2 - p
	if 0 < at {
		w = at
		i = p
		goto aw
	}
	au = p
	goto A
ax:
	if w == 1 {
		goto d
	}
	T = i + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bW != 93 {
		p = T
		goto j
	}
	if uint32(w) < 3 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if bX != 62 {
		p = T
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 2
	return 0
aA:
	if uint32(w) < 4 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	if bV != 0 {
		goto d
	}
	p = i + 4
	goto j
az:
	if uint32(w) < 3 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	if bT != 0 {
		goto d
	}
	p = i + 3
	goto j
ay:
	if w == 1 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	bR = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	if bR != 0 {
		goto d
	}
	p = i + 2
	goto j
I:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+bY))))
	if bZ == 10 {
		goto aB
	}
	aw = U
aC:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	return 7
aB:
	aw = l1 + 2
	goto aC
aD:
	j = B
	goto c
e:
	aK = b + r
	aL = l2 - aK
	if 0 < aL {
		b = aK
		x = q
		J = aL
		goto C
	}
	goto aD
q:
	aJ = 1
	W = V + aJ
	if l2-W < aJ {
		j = -1
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cI == 62 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = W
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aI + 1
	return 2
G:
	aD = 1
	aE = b + aD
	aF = l2 - aE
	if aF < aD {
		j = B
		goto c
	}
	c = aE
	A = aF
aF:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(k+ct))))
	switch cu + -5 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
		h = c
		goto b
	case 4, 5, 16:
		goto aJ
	case 6:
		aI = c
		goto p
	case 12:
		V = c
		goto q
	case 17, 19:
		goto aK
	}
H:
	if x != 0 {
		h = b
		goto b
	}
	aC = 1
	n = b + aC
	K = l2 - n
	if K < aC {
		j = B
		goto c
	}
	L = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k+cf))))
	switch cg + -5 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	case 17, 19:
		q = L
		r = 2
		goto e
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return 0
F:
	if 4 <= uint32(J) {
		goto aO
	}
	return -2
E:
	if 3 <= uint32(J) {
		goto aP
	}
	return -2
D:
	if J == 1 {
		return -2
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	b4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if b4 != 0 {
		h = b
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	b6 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if b6 == 0 {
		h = b
		goto b
	}
	q = x
	r = 2
	goto e
aP:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if b8 != 0 {
		h = b
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	ca = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if ca == 0 {
		h = b
		goto b
	}
	q = x
	r = 3
	goto e
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(aB)))
	cc = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if cc != 0 {
		h = b
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	ce = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if ce == 0 {
		h = b
		goto b
	}
	q = x
	r = 4
	goto e
aN:
	if 4 <= uint32(K) {
		goto aQ
	}
	return -2
aM:
	if 3 <= uint32(K) {
		goto aR
	}
	return -2
aL:
	if K == 1 {
		return -2
	}
	ch = *(*int32)(unsafe.Add(a, uint32(az)))
	ci = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if ci != 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	ck = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if ck == 0 {
		goto g
	}
	q = L
	r = 3
	goto e
aR:
	cl = *(*int32)(unsafe.Add(a, uint32(aA)))
	cm = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if cm != 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	co = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if co == 0 {
		goto g
	}
	q = L
	r = 4
	goto e
aQ:
	cp = *(*int32)(unsafe.Add(a, uint32(aB)))
	cq = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if cq != 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	cs = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if cs == 0 {
		goto g
	}
	q = L
	r = 5
	goto e
n:
	cH = Fn9080(m, l0, c+N+-1, l2, l3)
	a = m.M
	return cH
aK:
	N = 2
	goto n
aJ:
	aG = -1
	aH = A + aG
	if 0 < aH {
		c = c + 1
		A = aH
		goto aF
	}
	j = aG
	goto c
aI:
	if 4 <= uint32(A) {
		goto aS
	}
	return -2
aH:
	if 3 <= uint32(A) {
		goto aT
	}
	return -2
aG:
	if A == 1 {
		return -2
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	cw = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cw != 0 {
		h = c
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	cy = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cy == 0 {
		h = c
		goto b
	}
	N = 3
	goto n
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	cA = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cA != 0 {
		h = c
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	cC = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cC == 0 {
		h = c
		goto b
	}
	N = 4
	goto n
aS:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	cE = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cE != 0 {
		h = c
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	cG = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cG == 0 {
		h = c
		goto b
	}
	N = 5
	goto n
aE:
	*(*int32)(unsafe.Add(a, uint32(l3))) = V + 2
	return 4
}
