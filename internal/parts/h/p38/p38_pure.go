//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37"
	"math"
	"unsafe"
)

func Fn79(m *base.Module, l0 int32) int32 {
	a := m.M
	var a0, n, T, a1, U, a2, a3, A, B, a4, V, i, a5, W, X, Y int32
	var a6, r, Z, a7, a8, a9, ba, bb, b, bc, aa, ab, bd, ac, s, ad int32
	var ae, be, t, bf, af, C, bg, ag, bh, bi, o, ah, D, E, ai, bj int32
	var u, bk, bl, bm, aj, ak, bn, al, am, bo, an, bp, bq, ao, c, br int32
	var bs, ap, bt, F, bu, aq, bv, bw, G, bx, by, bz, bA, ar, bB, bC int32
	var as, bD, bE, H, bF, bG, j, bH, v, bI, w, bJ, at, x, bK, I int32
	var l, au, av, aw, ax, J, ay, az, aA, K, aB, aC, bL, p, aD, e int32
	var L, q, N, aE, aF, bM, aG, d, bN, bO, aH, bP, O, bQ, aI, bR int32
	var bS, P, bT, bU, bV, bW, aJ, bX, bY, aK, bZ, b0, Q, b1, b2, k int32
	var b3, b4, f, aL, b5, aM, b6, b7, b8, b9, ca, aN, y, cb, cc, z int32
	var cd, ce, R, cf, aO, aP, aQ, cg, ch, aR, aS, aT, aU, aV, ci, cj int32
	var ck, cl, cm, cn, co, h, S, g int32
	var aW, aX, aY, aZ float64
	var cp, cq, cr, cs int64
	_, _, _, _ = bb, bg, bn, cf
	a0 = m.G0
	n = a0 - 16
	m.G0 = n
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if T != a1 {
		A = T
		goto o
	}
	U = 0
	a2 = Fn64(m, l0)
	a = m.M
	if a2 < U {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = a3
o:
	B = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = 2
	i = *(*int32)(unsafe.Add(a, uint32(a4+A<<(uint(V)%32))))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a5 != V {
		g = B
		goto a
	}
	W = 8
	*(*int32)(unsafe.Add(a, uint32(l0+W))) = A + 1
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(i+X)))
	a6 = m.G0
	r = a6 - 16
	m.G0 = r
	Z = *(*int32)(unsafe.Add(a, uint32(Y+X)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if a7&W != 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = Fn4454(m, ba, 16920993, r)
	a = m.M
	b = a9
r:
	m.G0 = r + 16
	if b != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = B
a:
	m.G0 = n + 16
	return g
f:
	if f != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(b5+88)))
	if aM == aL {
		g = aL
		goto a
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b7 != b8 {
		g = b6
		goto a
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = ca + 88
	y = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = b9
	cb = *(*int32)(unsafe.Add(a, uint32(i+20)))
	cc = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	z = 0
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	ce = m.G0
	R = ce - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = n
	cf = Fn89(m, l0, cd, cc, z, cb, 0, 16986738, n)
	a = m.M
	m.G0 = R + 16
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		g = z
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		g = z
		goto a
	}
	Fn2323(m, y)
	a = m.M
	g = z
	goto a
u:
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = Fn1228(m, b3)
	a = m.M
	f = b4
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = U
	goto a
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 5 < bc {
		goto k
	}
	aa = 95
	ab = Fn9533(m, b, aa)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bd == aa {
		goto v
	}
	ac = 0
w:
	if ac == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = 16842934
	be = m.G0
	t = be - 16
	m.G0 = t
	bf = Fn4469(m)
	a = m.M
	if bf != 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	C = 0
	bg = Fn89(m, l0, ad, C, C, C, -1, ae, s)
	a = m.M
l:
	m.G0 = t + 16
	g = 0
	goto a
q:
	b = Y + 16
	goto r
k:
	al = 95
	am = Fn9533(m, b, al)
	a = m.M
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bo == al {
		goto y
	}
	an = 0
z:
	if an != 0 {
		goto A
	}
	bp = 0
	bq = m.G0
	ao = 48
	c = bq - ao
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[4])) = bp
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bs = Fn9540(m, b)
	a = m.M
	ap = b + bs + -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if br != ao {
		goto B
	}
	F = Fn5148(m, b, c+44, 0)
	a = m.M
	if -1 < F {
		G = F
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	if bu != 0 {
		G = F
		goto g
	}
	aq = 0
	bv = Fn1831(m, b, aq, aq)
	a = m.M
	j = bv
b:
	m.G0 = c + 48
	f = j
	goto f
v:
	ac = ab
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ag != 0 {
		o = ag
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+(af+-1)<<2)))
	o = bi
C:
	ah = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ah != -1 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != ai {
		goto E
	}
	u = 0
h:
	bk = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	bl = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(o+20)))
	aj = bk + 1
	if aj != 0 {
		goto F
	}
	ak = -1
G:
	bn = Fn89(m, l0, ad, bl, u, bm, ak, ae, s)
	a = m.M
	goto l
D:
	u = ah + 1
	goto h
E:
	if ai == 0 {
		u = E - 0
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D+2708)))
	u = E - bj
	goto h
F:
	ak = aj
	goto G
A:
	if b&3 == 0 {
		l = b
		goto d
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bH != 0 {
		goto H
	}
	aD = b - b
I:
	e = Fn2579(m, aD+1)
	a = m.M
	if e == 0 {
		goto u
	}
	L = b
	q = e
J:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N == 95 {
		aE = q
		goto K
	}
	if N == 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(N)
	aE = q + 1
K:
	L = L + 1
	q = aE
	goto J
y:
	an = am
	goto z
g:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by != 0 {
		goto M
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	if bA == bz {
		goto N
	}
	ar = 0
	bB = Fn1831(m, b, ar, ar)
	a = m.M
	j = bB
	goto b
B:
	bw = Fn5149(m, b, c+44, 0)
	a = m.M
	G = bw
	goto g
M:
	if bt|32 != 106 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	as = 0
	aW = Fn5793(m, b, c+44, as)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aW
	if base.F64_ne(aW, float64(-1)) != 0 {
		goto P
	}
	bD = Fn4469(m)
	a = m.M
	if bD != 0 {
		j = as
		goto b
	}
P:
	cp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cq
	bE = Fn1053(m, c+8)
	a = m.M
	j = bE
	goto b
N:
	bC = Fn1784(m, G)
	a = m.M
	j = bC
	goto b
O:
	H = 0
	aX = Fn5793(m, b, H, H)
	a = m.M
	if base.F64_ne(aX, float64(-1)) != 0 {
		goto Q
	}
	bF = Fn4469(m)
	a = m.M
	if bF != 0 {
		j = H
		goto b
	}
Q:
	bG = Fn1445(m, aX)
	a = m.M
	j = bG
	goto b
e:
	aD = p - b
	goto I
d:
	au = l + -5
	av = l + -4
R:
	aw = 4
	ax = au + aw
	J = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = J
		goto R
	}
	aA = ax
	K = J
S:
	aB = 1
	aC = aA + aB
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bL != 0 {
		aA = aC
		K = K + aB
		goto S
	}
	p = aC
	goto e
H:
	v = b + 1
	if v&3 == 0 {
		l = v
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bI == 0 {
		p = v
		goto e
	}
	w = b + 2
	if w&3 == 0 {
		l = w
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bJ == 0 {
		p = w
		goto e
	}
	at = 3
	x = b + at
	if x&at == 0 {
		l = x
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bK == 0 {
		p = x
		goto e
	}
	I = b + 4
	if I&3 != 0 {
		p = I
		goto e
	}
	l = I
	goto d
L:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aF)
	bM = m.G0
	aG = 48
	d = bM - aG
	m.G0 = d
	*(*int32)(unsafe.Add(a, _consts[4])) = aF
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bO = Fn9540(m, e)
	a = m.M
	aH = e + bO + -1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aH
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bN != aG {
		goto T
	}
	O = Fn5148(m, e, d+44, 0)
	a = m.M
	if -1 < O {
		P = O
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if bQ != 0 {
		P = O
		goto i
	}
	aI = 0
	bR = Fn1831(m, e, aI, aI)
	a = m.M
	k = bR
c:
	m.G0 = d + 48
	Fn2582(m, e)
	a = m.M
	f = k
	goto f
i:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if bU != 0 {
		goto U
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	if bW == bV {
		goto V
	}
	aJ = 0
	bX = Fn1831(m, e, aJ, aJ)
	a = m.M
	k = bX
	goto c
T:
	bS = Fn5149(m, e, d+44, 0)
	a = m.M
	P = bS
	goto i
U:
	if bP|32 != 106 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	aK = 0
	aY = Fn5793(m, e, d+44, aK)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aY
	if base.F64_ne(aY, float64(-1)) != 0 {
		goto X
	}
	bZ = Fn4469(m)
	a = m.M
	if bZ != 0 {
		k = aK
		goto c
	}
X:
	cr = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	b0 = Fn1053(m, d+8)
	a = m.M
	k = b0
	goto c
V:
	bY = Fn1784(m, P)
	a = m.M
	k = bY
	goto c
W:
	Q = 0
	aZ = Fn5793(m, e, Q, Q)
	a = m.M
	if base.F64_ne(aZ, float64(-1)) != 0 {
		goto Y
	}
	b1 = Fn4469(m)
	a = m.M
	if b1 != 0 {
		k = Q
		goto c
	}
Y:
	b2 = Fn1445(m, aZ)
	a = m.M
	k = b2
	goto c
t:
	aQ = l0 + 20
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	aR = Fn1701(m, ch, f)
	a = m.M
	if aR < 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto j
	}
	Fn2323(m, f)
	a = m.M
j:
	if -1 < aR {
		goto Z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto m
	}
	Fn2323(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = B
	goto a
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cj = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(i+20)))
	cl = *(*int32)(unsafe.Add(a, uint32(i+24)))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if f != 0 {
		goto aa
	}
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, co, 16791637)
	a = m.M
	S = cn
n:
	g = S
	goto a
aa:
	h = Fn5197(m, cm, 36)
	a = m.M
	if h == 0 {
		S = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	*(*int32)(unsafe.Add(a, uint32(h+32))) = cl
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ck
	*(*int32)(unsafe.Add(a, uint32(h+24))) = cj
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ci
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	S = h
	goto n
}
func Fn210(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, d, H, I, j, r, J, K, aP, L, N, O, P, aQ, Q, R int32
	var aR, aS, aT, S, aU, aV, T, k, aW, U, aX, aY, V, v, W, aZ int32
	var e, f, X, Y, a0, a1, Z, l, a2, aa, a3, g, ab, a4, ac, a5 int32
	var ad, a6, ae, a7, a8, af, a9, w, s, n, x, ag, o, t, ah, ai int32
	var ba, aj, ak, al, am, bb, y, bc, u, bd, be, bf, bg, an, bh, bi int32
	var z, ao, bj, bk, bl, A, bm, ap, bn, aq, ar, B, C, D, bo, E int32
	var as, F, at, au, p, av, bp, bq, br, bs, bt, bu, bv, c, h, bw int32
	var aw, bx, ax, by, ay, bz, bA, az, b, aA, aB, bB, aC, aD, aE, bC int32
	var bD, aF, q, bE, aG, bF, i, aH, bG, aI, bH, aJ, bI, aK, bJ, bK int32
	var aL, bL, G, aM, bM, bN, aN int32
	aO = m.G0
	d = aO - 16
	m.G0 = d
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = 12
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if R != aR {
		S = R
		goto q
	}
	aS = Fn64(m, l0)
	a = m.M
	if aS < 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = aT
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+S<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if T == 0 {
		goto f
	}
	k = T
s:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW != 1135 {
		goto t
	}
	U = 8
	aX = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(l0+U))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = aY
	v = 1
g:
	if v == 0 {
		goto u
	}
	W = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + -1
h:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = bN
v:
	m.G0 = d + 16
	return aN
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aQ, 16891482)
	a = m.M
	goto e
p:
	r = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(j+788)))
	K = 8192
	if uint32(J+K) < uint32(r) {
		P = 0
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aP != 0 {
		N = 1
		O = J
		goto x
	}
	Fn4007(m, j)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(j+788)))
	N = base.B2i32(uint32(r) <= uint32(L+K))
	O = L
x:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(r))
w:
	m.G0 = r
	if P == 0 {
		goto e
	}
	goto d
u:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	X = 1135
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+f<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if Z == 0 {
		goto y
	}
	l = Z
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == X {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aa != 0 {
		l = aa
		goto z
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, a3, 16)
	a = m.M
	if g != 0 {
		goto B
	}
	w = -1
i:
	if w != 0 {
		goto j
	}
	s = l0 + 88
	n = l0 + 60
	x = f
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	if ag == 4000 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto D
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = -1
	goto g
f:
	v = 0
	goto g
t:
	V = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if V != 0 {
		k = V
		goto s
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aA + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	goto h
j:
	aM = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bM + -1
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = Y
	af = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	*(*int32)(unsafe.Add(a, uint32(l+af))) = a9
	w = 0
	goto i
B:
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(g+ab))) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	ac = a4 + f<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 28
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+ad)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	ae = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	*(*int32)(unsafe.Add(a, uint32(g+ae))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(a8+ad))) = g
	w = 0
	goto i
m:
	y = 0
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc != 0 {
		b = y
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != bd {
		goto E
	}
	be = Fn64(m, l0)
	a = m.M
	if be < 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if bf != 0 {
		b = y
		goto a
	}
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bg+u<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(an+16)))
	bi = *(*int32)(unsafe.Add(a, uint32(an+12)))
	z = Fn210(m, l0)
	a = m.M
	if z == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != bj {
		A = ao
		goto G
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bl
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bm+A<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bn != 18 {
		aq = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aq = ap
I:
	ar = aq
J:
	if ar == 0 {
		goto b
	}
	B = Fn223(m, l0)
	a = m.M
	if B == 0 {
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D+-1 < C {
		p = C
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = D<<2 + bo + -4
	as = D
K:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(at+-4) < 3 {
		goto L
	}
	if at != 0 {
		p = F
		goto n
	}
L:
	au = as + -1
	if 0 < au {
		E = E + -4
		as = au
		goto K
	}
	p = F
n:
	if p == 0 {
		b = C
		goto a
	}
	av = 20
	bp = *(*int32)(unsafe.Add(a, uint32(p+av)))
	bq = *(*int32)(unsafe.Add(a, uint32(p+24)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	if z != 0 {
		goto M
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bt, 16850579)
	a = m.M
	h = bs
c:
	if h == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if bw == 0 {
		b = h
		goto a
	}
N:
	aw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if ax == aw {
		ay = aw
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = by
O:
	if ay == 0 {
		b = h
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aC = bz + -1
P:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aC + -1
	aN = 0
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bb, 16891482)
	a = m.M
	goto m
D:
	t = m.G0
	ah = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ai = 8192
	if uint32(ah+ai) < uint32(t) {
		am = 0
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if ba != 0 {
		ak = 1
		al = ah
		goto R
	}
	Fn4007(m, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ak = base.B2i32(uint32(t) <= uint32(aj+ai))
	al = aj
R:
	am = ak & base.B2i32(uint32(al+-16384) <= uint32(t))
Q:
	m.G0 = t
	if am == 0 {
		goto m
	}
	goto k
S:
	if b == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD <= x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	aE = 1135
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+f<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if aF == 0 {
		goto T
	}
	q = aF
U:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE == aE {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aG != 0 {
		q = aG
		goto U
	}
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn5197(m, bF, 16)
	a = m.M
	if i != 0 {
		goto W
	}
	G = -1
o:
	if G == 0 {
		x = aD
		goto C
	}
	goto j
a:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if bB == 0 {
		goto S
	}
	aC = aB
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA != 0 {
		b = y
		goto a
	}
	az = Fn223(m, l0)
	a = m.M
	if az != 0 {
		b = az
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	b = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = 0
	goto J
M:
	if B == 0 {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bv, 16850543)
		a = m.M
		h = bu
		goto c
	}
	c = Fn5197(m, br, 36)
	a = m.M
	if c == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bq
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bh
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 10
	*(*int32)(unsafe.Add(a, uint32(c+4))) = z
	h = c
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = b
	aL = 8
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	*(*int32)(unsafe.Add(a, uint32(q+aL))) = bL
	G = 0
	goto o
W:
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = b
	bG = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aI = bG + f<<2
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 28
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aJ)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bI
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aK = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	*(*int32)(unsafe.Add(a, uint32(i+aK))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bK+aJ))) = i
	G = 0
	goto o
}
func Fn223(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, d, H, I, j, r, J, K, aP, L, N, O, P, aQ, Q, R int32
	var aR, aS, aT, S, aU, aV, T, k, aW, U, aX, aY, V, v, W, aZ int32
	var e, f, X, Y, a0, a1, Z, l, a2, aa, a3, g, ab, a4, ac, a5 int32
	var ad, a6, ae, a7, a8, af, a9, w, s, n, x, ag, o, t, ah, ai int32
	var ba, aj, ak, al, am, bb, y, bc, u, bd, be, bf, bg, an, bh, bi int32
	var z, ao, bj, bk, bl, A, bm, ap, bn, aq, ar, B, C, D, bo, E int32
	var as, F, at, au, p, av, bp, bq, br, bs, bt, bu, bv, c, h, bw int32
	var aw, bx, ax, by, ay, bz, bA, az, b, aA, aB, bB, aC, aD, aE, bC int32
	var bD, aF, q, bE, aG, bF, i, aH, bG, aI, bH, aJ, bI, aK, bJ, bK int32
	var aL, bL, G, aM, bM, bN, aN int32
	aO = m.G0
	d = aO - 16
	m.G0 = d
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = 12
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if R != aR {
		S = R
		goto q
	}
	aS = Fn64(m, l0)
	a = m.M
	if aS < 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = aT
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+S<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if T == 0 {
		goto f
	}
	k = T
s:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW != 1136 {
		goto t
	}
	U = 8
	aX = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(l0+U))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = aY
	v = 1
g:
	if v == 0 {
		goto u
	}
	W = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + -1
h:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = bN
v:
	m.G0 = d + 16
	return aN
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aQ, 16891482)
	a = m.M
	goto e
p:
	r = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(j+788)))
	K = 8192
	if uint32(J+K) < uint32(r) {
		P = 0
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aP != 0 {
		N = 1
		O = J
		goto x
	}
	Fn4007(m, j)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(j+788)))
	N = base.B2i32(uint32(r) <= uint32(L+K))
	O = L
x:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(r))
w:
	m.G0 = r
	if P == 0 {
		goto e
	}
	goto d
u:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	X = 1136
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+f<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if Z == 0 {
		goto y
	}
	l = Z
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == X {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aa != 0 {
		l = aa
		goto z
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, a3, 16)
	a = m.M
	if g != 0 {
		goto B
	}
	w = -1
i:
	if w != 0 {
		goto j
	}
	s = l0 + 88
	n = l0 + 60
	x = f
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	if ag == 4000 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto D
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = -1
	goto g
f:
	v = 0
	goto g
t:
	V = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if V != 0 {
		k = V
		goto s
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aA + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	goto h
j:
	aM = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bM + -1
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = Y
	af = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	*(*int32)(unsafe.Add(a, uint32(l+af))) = a9
	w = 0
	goto i
B:
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(g+ab))) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	ac = a4 + f<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 28
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+ad)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	ae = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	*(*int32)(unsafe.Add(a, uint32(g+ae))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(a8+ad))) = g
	w = 0
	goto i
m:
	y = 0
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc != 0 {
		b = y
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != bd {
		goto E
	}
	be = Fn64(m, l0)
	a = m.M
	if be < 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if bf != 0 {
		b = y
		goto a
	}
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bg+u<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(an+16)))
	bi = *(*int32)(unsafe.Add(a, uint32(an+12)))
	z = Fn223(m, l0)
	a = m.M
	if z == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != bj {
		A = ao
		goto G
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bl
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bm+A<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bn != 32 {
		aq = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aq = ap
I:
	ar = aq
J:
	if ar == 0 {
		goto b
	}
	B = Fn227(m, l0)
	a = m.M
	if B == 0 {
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D+-1 < C {
		p = C
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = D<<2 + bo + -4
	as = D
K:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(at+-4) < 3 {
		goto L
	}
	if at != 0 {
		p = F
		goto n
	}
L:
	au = as + -1
	if 0 < au {
		E = E + -4
		as = au
		goto K
	}
	p = F
n:
	if p == 0 {
		b = C
		goto a
	}
	av = 20
	bp = *(*int32)(unsafe.Add(a, uint32(p+av)))
	bq = *(*int32)(unsafe.Add(a, uint32(p+24)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	if z != 0 {
		goto M
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bt, 16850579)
	a = m.M
	h = bs
c:
	if h == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if bw == 0 {
		b = h
		goto a
	}
N:
	aw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if ax == aw {
		ay = aw
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = by
O:
	if ay == 0 {
		b = h
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aC = bz + -1
P:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aC + -1
	aN = 0
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bb, 16891482)
	a = m.M
	goto m
D:
	t = m.G0
	ah = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ai = 8192
	if uint32(ah+ai) < uint32(t) {
		am = 0
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if ba != 0 {
		ak = 1
		al = ah
		goto R
	}
	Fn4007(m, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ak = base.B2i32(uint32(t) <= uint32(aj+ai))
	al = aj
R:
	am = ak & base.B2i32(uint32(al+-16384) <= uint32(t))
Q:
	m.G0 = t
	if am == 0 {
		goto m
	}
	goto k
S:
	if b == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD <= x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	aE = 1136
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+f<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if aF == 0 {
		goto T
	}
	q = aF
U:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE == aE {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aG != 0 {
		q = aG
		goto U
	}
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn5197(m, bF, 16)
	a = m.M
	if i != 0 {
		goto W
	}
	G = -1
o:
	if G == 0 {
		x = aD
		goto C
	}
	goto j
a:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if bB == 0 {
		goto S
	}
	aC = aB
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA != 0 {
		b = y
		goto a
	}
	az = Fn227(m, l0)
	a = m.M
	if az != 0 {
		b = az
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	b = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = 0
	goto J
M:
	if B == 0 {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bv, 16850543)
		a = m.M
		h = bu
		goto c
	}
	c = Fn5197(m, br, 36)
	a = m.M
	if c == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bq
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bh
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 11
	*(*int32)(unsafe.Add(a, uint32(c+4))) = z
	h = c
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = b
	aL = 8
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	*(*int32)(unsafe.Add(a, uint32(q+aL))) = bL
	G = 0
	goto o
W:
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = b
	bG = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aI = bG + f<<2
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 28
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aJ)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bI
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aK = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	*(*int32)(unsafe.Add(a, uint32(i+aK))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bK+aJ))) = i
	G = 0
	goto o
}
func Fn227(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, d, H, I, j, r, J, K, aP, L, N, O, P, aQ, Q, R int32
	var aR, aS, aT, S, aU, aV, T, k, aW, U, aX, aY, V, v, W, aZ int32
	var e, f, X, Y, a0, a1, Z, l, a2, aa, a3, g, ab, a4, ac, a5 int32
	var ad, a6, ae, a7, a8, af, a9, w, s, n, x, ag, o, t, ah, ai int32
	var ba, aj, ak, al, am, bb, y, bc, u, bd, be, bf, bg, an, bh, bi int32
	var z, ao, bj, bk, bl, A, bm, ap, bn, aq, ar, B, C, D, bo, E int32
	var as, F, at, au, p, av, bp, bq, br, bs, bt, bu, bv, c, h, bw int32
	var aw, bx, ax, by, ay, bz, bA, az, b, aA, aB, bB, aC, aD, aE, bC int32
	var bD, aF, q, bE, aG, bF, i, aH, bG, aI, bH, aJ, bI, aK, bJ, bK int32
	var aL, bL, G, aM, bM, bN, aN int32
	aO = m.G0
	d = aO - 16
	m.G0 = d
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = 12
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if R != aR {
		S = R
		goto q
	}
	aS = Fn64(m, l0)
	a = m.M
	if aS < 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = aT
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+S<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if T == 0 {
		goto f
	}
	k = T
s:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW != 1137 {
		goto t
	}
	U = 8
	aX = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(l0+U))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = aY
	v = 1
g:
	if v == 0 {
		goto u
	}
	W = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + -1
h:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = bN
v:
	m.G0 = d + 16
	return aN
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aQ, 16891482)
	a = m.M
	goto e
p:
	r = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(j+788)))
	K = 8192
	if uint32(J+K) < uint32(r) {
		P = 0
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aP != 0 {
		N = 1
		O = J
		goto x
	}
	Fn4007(m, j)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(j+788)))
	N = base.B2i32(uint32(r) <= uint32(L+K))
	O = L
x:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(r))
w:
	m.G0 = r
	if P == 0 {
		goto e
	}
	goto d
u:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	X = 1137
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+f<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if Z == 0 {
		goto y
	}
	l = Z
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == X {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aa != 0 {
		l = aa
		goto z
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, a3, 16)
	a = m.M
	if g != 0 {
		goto B
	}
	w = -1
i:
	if w != 0 {
		goto j
	}
	s = l0 + 88
	n = l0 + 60
	x = f
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	if ag == 4000 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto D
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = -1
	goto g
f:
	v = 0
	goto g
t:
	V = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if V != 0 {
		k = V
		goto s
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aA + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	goto h
j:
	aM = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bM + -1
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = Y
	af = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	*(*int32)(unsafe.Add(a, uint32(l+af))) = a9
	w = 0
	goto i
B:
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(g+ab))) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	ac = a4 + f<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 28
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+ad)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	ae = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	*(*int32)(unsafe.Add(a, uint32(g+ae))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(a8+ad))) = g
	w = 0
	goto i
m:
	y = 0
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc != 0 {
		b = y
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != bd {
		goto E
	}
	be = Fn64(m, l0)
	a = m.M
	if be < 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if bf != 0 {
		b = y
		goto a
	}
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bg+u<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(an+16)))
	bi = *(*int32)(unsafe.Add(a, uint32(an+12)))
	z = Fn227(m, l0)
	a = m.M
	if z == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != bj {
		A = ao
		goto G
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bl
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bm+A<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bn != 19 {
		aq = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aq = ap
I:
	ar = aq
J:
	if ar == 0 {
		goto b
	}
	B = Fn228(m, l0)
	a = m.M
	if B == 0 {
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D+-1 < C {
		p = C
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = D<<2 + bo + -4
	as = D
K:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(at+-4) < 3 {
		goto L
	}
	if at != 0 {
		p = F
		goto n
	}
L:
	au = as + -1
	if 0 < au {
		E = E + -4
		as = au
		goto K
	}
	p = F
n:
	if p == 0 {
		b = C
		goto a
	}
	av = 20
	bp = *(*int32)(unsafe.Add(a, uint32(p+av)))
	bq = *(*int32)(unsafe.Add(a, uint32(p+24)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	if z != 0 {
		goto M
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bt, 16850579)
	a = m.M
	h = bs
c:
	if h == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if bw == 0 {
		b = h
		goto a
	}
N:
	aw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if ax == aw {
		ay = aw
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = by
O:
	if ay == 0 {
		b = h
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aC = bz + -1
P:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aC + -1
	aN = 0
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bb, 16891482)
	a = m.M
	goto m
D:
	t = m.G0
	ah = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ai = 8192
	if uint32(ah+ai) < uint32(t) {
		am = 0
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if ba != 0 {
		ak = 1
		al = ah
		goto R
	}
	Fn4007(m, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ak = base.B2i32(uint32(t) <= uint32(aj+ai))
	al = aj
R:
	am = ak & base.B2i32(uint32(al+-16384) <= uint32(t))
Q:
	m.G0 = t
	if am == 0 {
		goto m
	}
	goto k
S:
	if b == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD <= x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	aE = 1137
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+f<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if aF == 0 {
		goto T
	}
	q = aF
U:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE == aE {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aG != 0 {
		q = aG
		goto U
	}
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn5197(m, bF, 16)
	a = m.M
	if i != 0 {
		goto W
	}
	G = -1
o:
	if G == 0 {
		x = aD
		goto C
	}
	goto j
a:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if bB == 0 {
		goto S
	}
	aC = aB
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA != 0 {
		b = y
		goto a
	}
	az = Fn228(m, l0)
	a = m.M
	if az != 0 {
		b = az
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	b = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = 0
	goto J
M:
	if B == 0 {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bv, 16850543)
		a = m.M
		h = bu
		goto c
	}
	c = Fn5197(m, br, 36)
	a = m.M
	if c == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bq
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bh
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 12
	*(*int32)(unsafe.Add(a, uint32(c+4))) = z
	h = c
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = b
	aL = 8
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	*(*int32)(unsafe.Add(a, uint32(q+aL))) = bL
	G = 0
	goto o
W:
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = b
	bG = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aI = bG + f<<2
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 28
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aJ)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bI
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aK = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	*(*int32)(unsafe.Add(a, uint32(i+aK))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bK+aJ))) = i
	G = 0
	goto o
}
func Fn246(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, d, h, u, v, am, w, x, y, z, an, i, ao, e, ap int32
	var aq, ar, as, A, at, au, av, aw, B, ax, ay, az, k, aA, C, aB int32
	var D, E, aC, aD, F, G, f, j, H, I, aE, J, K, L, N, aF int32
	var aG, O, l, aH, aI, aJ, n, aK, P, aL, Q, R, S, aM, T, aN int32
	var U, aO, V, aP, W, X, aQ, Y, aR, aS, Z, aa, o, aT, p, ab int32
	var q, ac, ad, g, ae, aU, aV, aW, b, aX, af, aY, ag, aZ, ah, a0 int32
	var r, a1, ai, a2, aj, a3, ak, c, al, a4 int32
	s = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	if t == 4000 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		c = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != ap {
		goto f
	}
	aq = Fn64(m, l0)
	a = m.M
	if -1 < aq {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	c = 0
a:
	al = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, an, 16891482)
	a = m.M
	goto e
m:
	h = m.G0
	u = *(*int32)(unsafe.Add(a, uint32(d+788)))
	v = 8192
	if uint32(u+v) < uint32(h) {
		z = 0
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if am != 0 {
		x = 1
		y = u
		goto p
	}
	Fn4007(m, d)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d+788)))
	x = base.B2i32(uint32(h) <= uint32(w+v))
	y = w
p:
	z = x & base.B2i32(uint32(y+-16384) <= uint32(h))
o:
	m.G0 = h
	if z == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(as+e<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(A+16)))
	au = *(*int32)(unsafe.Add(a, uint32(A+12)))
	av = Fn165(m, l0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B != ax {
		k = B
		goto q
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = az
q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aA+k<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if aB != 11 {
		D = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	D = C
s:
	E = D
t:
	if E == 0 {
		goto u
	}
	aC = Fn165(m, l0)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		goto c
	}
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 4000 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto v
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		c = i
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		c = i
		goto a
	}
	r = Fn171(m, l0)
	a = m.M
	if r == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 == 0 {
		c = r
		goto a
	}
	ai = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if aj == ai {
		ak = ai
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a3
x:
	if ak == 0 {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	E = 0
	goto t
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		goto i
	}
	O = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != aH {
		n = l
		goto y
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aJ
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aK+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if aL != 11 {
		Q = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	Q = P
A:
	R = Q
B:
	if R == 0 {
		goto j
	}
	S = Fn165(m, l0)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		goto j
	}
	if S == 0 {
		goto C
	}
	T = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + -1
	Z = S
D:
	aa = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o+-1 < aa {
		g = aa
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = o<<2 + aT + -4
	ab = o
E:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ac+-4) < 3 {
		goto F
	}
	if ac != 0 {
		g = q
		goto k
	}
F:
	ad = ab + -1
	if 0 < ad {
		p = p + -4
		ab = ad
		goto E
	}
	g = q
k:
	if g == 0 {
		c = i
		goto a
	}
	ae = 20
	aU = *(*int32)(unsafe.Add(a, uint32(g+ae)))
	aV = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	b = Fn5197(m, aW, 36)
	a = m.M
	if b == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 29
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aU
	*(*int32)(unsafe.Add(a, uint32(b+24))) = at
	*(*int32)(unsafe.Add(a, uint32(b+20))) = au
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aC
	*(*int32)(unsafe.Add(a, uint32(b+4))) = av
G:
	if b == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aX == 0 {
		c = b
		goto a
	}
H:
	af = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if ag == af {
		ah = af
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aZ
I:
	if ah == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aF, 16891482)
	a = m.M
	goto h
v:
	j = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(f+788)))
	I = 8192
	if uint32(H+I) < uint32(j) {
		N = 0
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if aE != 0 {
		K = 1
		L = H
		goto K
	}
	Fn4007(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f+788)))
	K = base.B2i32(uint32(j) <= uint32(J+I))
	L = J
K:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(j))
J:
	m.G0 = j
	if N == 0 {
		goto h
	}
	goto g
l:
	Y = l0 + 88
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + -1
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto c
	}
	Z = 0
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	goto l
i:
	X = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ + -1
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto B
C:
	U = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if V == U {
		W = U
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aP
L:
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto b
}
func Fn283(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, h, j, D, E, ac, F, G, H, I, ad, i, ae, af, s int32
	var ag, ah, ai, J, k, K, l, L, t, u, v, w, n, x, N, b int32
	var O, P, Q, c, aj, R, ak, al, am, y, an, z, g, ao, d, S int32
	var T, U, f, o, p, ap, q, aq, ar, as, at, V, au, av, W, aw int32
	var A, X, Y, r, Z, ax, ay, aa, az, aA, aB, aC, e, ab, aD int32
	_, _, _, _, _, _ = ah, am, an, ao, aA, aC
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto c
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
d:
	i = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae != 0 {
		e = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn2579(m, 4)
	a = m.M
	if s != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = Fn1228(m, ag)
	a = m.M
	e = i
a:
	ab = l0 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ad, 16891482)
	a = m.M
	goto d
f:
	j = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(h+788)))
	E = 8192
	if uint32(D+E) < uint32(j) {
		I = 0
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if ac != 0 {
		G = 1
		H = D
		goto i
	}
	Fn4007(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = base.B2i32(uint32(j) <= uint32(F+E))
	H = F
i:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(j))
h:
	m.G0 = j
	if I == 0 {
		goto d
	}
	goto c
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai != 0 {
		e = i
		goto a
	}
	J = Fn286(m, l0)
	a = m.M
	if J == 0 {
		goto j
	}
	k = 0
	K = 1
	l = s
	L = J
	t = k
	u = k
	v = k
	w = K
	n = k
	x = K
k:
	if n == x {
		goto l
	}
	b = l
	O = x
m:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = L
	P = 8
	Q = 1
	c = n + Q
	aj = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	R = Fn286(m, l0)
	a = m.M
	if R != 0 {
		l = b
		L = R
		t = t + 2
		u = u + 4
		v = v + P
		w = w + Q
		n = c
		x = O
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj
	if c == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak == 0 {
		goto o
	}
n:
	Fn2582(m, b)
	a = m.M
	e = i
	goto a
p:
	Fn2582(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = Fn1228(m, aB)
	a = m.M
	e = d
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af
	Fn2582(m, s)
	a = m.M
	e = i
	goto a
q:
	Fn2582(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = Fn1228(m, az)
	a = m.M
	e = 0
	goto a
l:
	N = Fn2581(m, l, v)
	a = m.M
	if N == 0 {
		goto q
	}
	b = N
	O = t
	goto m
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto r
	}
	am = Fn4493(m)
	a = m.M
	d = 0
b:
	if d == 0 {
		goto p
	}
	S = n + 0
	if 2147483646 < uint32(S) {
		goto e
	}
	if uint32(S) < 3 {
		X = 0
		goto s
	}
	T = 0
	U = T
	f = T
t:
	o = 4
	p = d + o
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	q = b + f
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(ap+f))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(q+o)))
	*(*int32)(unsafe.Add(a, uint32(ar+f+o))) = as
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	V = 8
	au = *(*int32)(unsafe.Add(a, uint32(q+V)))
	*(*int32)(unsafe.Add(a, uint32(at+f+V))) = au
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	W = 12
	aw = *(*int32)(unsafe.Add(a, uint32(q+W)))
	*(*int32)(unsafe.Add(a, uint32(av+f+W))) = aw
	A = U + o
	if c&-4 != A {
		U = A
		f = f + 16
		goto t
	}
	if c&3 == 0 {
		goto e
	}
	X = A
s:
	Y = w & 3
	r = X << 2
u:
	Z = 4
	ax = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	ay = *(*int32)(unsafe.Add(a, uint32(b+r)))
	*(*int32)(unsafe.Add(a, uint32(ax+r))) = ay
	aa = Y + -1
	if aa != 0 {
		Y = aa
		r = r + Z
		goto u
	}
e:
	Fn2582(m, b)
	a = m.M
	e = d
	goto a
r:
	if c != 0 {
		goto v
	}
	y = 0
w:
	if !(uint32(y) < 4294967284) {
		an = Fn4493(m)
		a = m.M
		d = 0
		goto b
	}
	z = y + 12
	g = Fn5197(m, al, z)
	a = m.M
	if g != 0 {
		goto x
	}
	ao = Fn4493(m)
	a = m.M
	d = 0
	goto b
v:
	y = c<<2 + -4
	goto w
x:
	if z == 0 {
		goto y
	}
	base.MemoryFill(m, g, int32(0), z)
y:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto b
}
func Fn285(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, h, j, D, E, ac, F, G, H, I, ad, i, ae, af, s int32
	var ag, ah, ai, J, k, K, l, L, t, u, v, w, n, x, N, b int32
	var O, P, Q, c, aj, R, ak, al, am, y, an, z, g, ao, d, S int32
	var T, U, f, o, p, ap, q, aq, ar, as, at, V, au, av, W, aw int32
	var A, X, Y, r, Z, ax, ay, aa, az, aA, aB, aC, e, ab, aD int32
	_, _, _, _, _, _ = ah, am, an, ao, aA, aC
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto c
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
d:
	i = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae != 0 {
		e = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn2579(m, 4)
	a = m.M
	if s != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = Fn1228(m, ag)
	a = m.M
	e = i
a:
	ab = l0 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ad, 16891482)
	a = m.M
	goto d
f:
	j = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(h+788)))
	E = 8192
	if uint32(D+E) < uint32(j) {
		I = 0
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if ac != 0 {
		G = 1
		H = D
		goto i
	}
	Fn4007(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = base.B2i32(uint32(j) <= uint32(F+E))
	H = F
i:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(j))
h:
	m.G0 = j
	if I == 0 {
		goto d
	}
	goto c
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai != 0 {
		e = i
		goto a
	}
	J = Fn284(m, l0)
	a = m.M
	if J == 0 {
		goto j
	}
	k = 0
	K = 1
	l = s
	L = J
	t = k
	u = k
	v = k
	w = K
	n = k
	x = K
k:
	if n == x {
		goto l
	}
	b = l
	O = x
m:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = L
	P = 8
	Q = 1
	c = n + Q
	aj = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	R = Fn284(m, l0)
	a = m.M
	if R != 0 {
		l = b
		L = R
		t = t + 2
		u = u + 4
		v = v + P
		w = w + Q
		n = c
		x = O
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj
	if c == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak == 0 {
		goto o
	}
n:
	Fn2582(m, b)
	a = m.M
	e = i
	goto a
p:
	Fn2582(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = Fn1228(m, aB)
	a = m.M
	e = d
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af
	Fn2582(m, s)
	a = m.M
	e = i
	goto a
q:
	Fn2582(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = Fn1228(m, az)
	a = m.M
	e = 0
	goto a
l:
	N = Fn2581(m, l, v)
	a = m.M
	if N == 0 {
		goto q
	}
	b = N
	O = t
	goto m
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto r
	}
	am = Fn4493(m)
	a = m.M
	d = 0
b:
	if d == 0 {
		goto p
	}
	S = n + 0
	if 2147483646 < uint32(S) {
		goto e
	}
	if uint32(S) < 3 {
		X = 0
		goto s
	}
	T = 0
	U = T
	f = T
t:
	o = 4
	p = d + o
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	q = b + f
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(ap+f))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(q+o)))
	*(*int32)(unsafe.Add(a, uint32(ar+f+o))) = as
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	V = 8
	au = *(*int32)(unsafe.Add(a, uint32(q+V)))
	*(*int32)(unsafe.Add(a, uint32(at+f+V))) = au
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	W = 12
	aw = *(*int32)(unsafe.Add(a, uint32(q+W)))
	*(*int32)(unsafe.Add(a, uint32(av+f+W))) = aw
	A = U + o
	if c&-4 != A {
		U = A
		f = f + 16
		goto t
	}
	if c&3 == 0 {
		goto e
	}
	X = A
s:
	Y = w & 3
	r = X << 2
u:
	Z = 4
	ax = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	ay = *(*int32)(unsafe.Add(a, uint32(b+r)))
	*(*int32)(unsafe.Add(a, uint32(ax+r))) = ay
	aa = Y + -1
	if aa != 0 {
		Y = aa
		r = r + Z
		goto u
	}
e:
	Fn2582(m, b)
	a = m.M
	e = d
	goto a
r:
	if c != 0 {
		goto v
	}
	y = 0
w:
	if !(uint32(y) < 4294967284) {
		an = Fn4493(m)
		a = m.M
		d = 0
		goto b
	}
	z = y + 12
	g = Fn5197(m, al, z)
	a = m.M
	if g != 0 {
		goto x
	}
	ao = Fn4493(m)
	a = m.M
	d = 0
	goto b
v:
	y = c<<2 + -4
	goto w
x:
	if z == 0 {
		goto y
	}
	base.MemoryFill(m, g, int32(0), z)
y:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto b
}
func Fn317(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, H, h, l, I, J, am, K, L, N, O, an, i, ao, ap, u int32
	var aq, ar, as, P, Q, at, au, av, R, aw, v, ax, ay, az, j, S int32
	var aA, n, T, o, U, w, x, y, z, p, A, V, b, W, X, B int32
	var c, aB, Y, Z, aC, aD, aE, aa, aF, C, aG, aH, aI, k, ab, aJ int32
	var aK, aL, aM, D, aN, E, g, aO, d, ac, ad, ae, f, q, r, aP int32
	var s, aQ, aR, aS, aT, af, aU, aV, ag, aW, F, ah, ai, t, aj, aX int32
	var aY, ak, aZ, a0, a1, a2, e, al, a3 int32
	_, _, _, _, _, _ = ar, aM, aN, aO, a0, a2
	G = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	if H == 4000 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto j
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		e = i
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = Fn1228(m, aq)
	a = m.M
	e = i
a:
	al = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a3 + -1
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, an, 16891482)
	a = m.M
	goto f
j:
	l = m.G0
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = 8192
	if uint32(I+J) < uint32(l) {
		O = 0
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if am != 0 {
		L = 1
		N = I
		goto m
	}
	Fn4007(m, h)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(h+788)))
	L = base.B2i32(uint32(l) <= uint32(K+J))
	N = K
m:
	O = L & base.B2i32(uint32(N+-16384) <= uint32(l))
l:
	m.G0 = l
	if O == 0 {
		goto f
	}
	goto e
k:
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as != 0 {
		e = i
		goto a
	}
	P = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	if Q == 4000 {
		goto n
	}
	at = Fn5331(m)
	a = m.M
	au = Fn4006(m, at, 1)
	a = m.M
	if au == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if av != 0 {
		j = 0
		goto b
	}
	R = l0 + 8
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	v = Fn191(m, l0)
	a = m.M
	if v == 0 {
		goto g
	}
	ax = Fn70(m, l0, 22)
	a = m.M
	if ax == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ay == 0 {
		j = v
		goto b
	}
	az = Fn4469(m)
	a = m.M
	if az == 0 {
		j = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	j = 0
b:
	S = l0 + 88
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + -1
	if j == 0 {
		goto q
	}
	n = 0
	T = 1
	o = u
	U = j
	w = n
	x = n
	y = n
	z = T
	p = n
	A = T
r:
	if p == A {
		goto s
	}
	b = o
	W = A
t:
	*(*int32)(unsafe.Add(a, uint32(b+x))) = U
	X = 8
	B = 1
	c = p + B
	aB = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + B
	if Z == 4000 {
		goto u
	}
	aC = Fn5331(m)
	a = m.M
	aD = Fn4006(m, aC, 1)
	a = m.M
	if aD == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		k = 0
		goto c
	}
	aa = l0 + 8
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	C = Fn191(m, l0)
	a = m.M
	if C == 0 {
		goto h
	}
	aG = Fn70(m, l0, 22)
	a = m.M
	if aG == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH == 0 {
		k = C
		goto c
	}
	aI = Fn4469(m)
	a = m.M
	if aI == 0 {
		k = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
w:
	k = 0
c:
	ab = l0 + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + -1
	if k != 0 {
		o = b
		U = k
		w = w + 2
		x = x + 4
		y = y + X
		z = z + B
		p = c
		A = W
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aB
	if c == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		goto y
	}
x:
	Fn2582(m, b)
	a = m.M
	e = i
	goto a
z:
	Fn2582(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = Fn1228(m, a1)
	a = m.M
	e = d
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ap
	Fn2582(m, u)
	a = m.M
	e = i
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(R))) = aw
	goto p
A:
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = Fn1228(m, aZ)
	a = m.M
	e = 0
	goto a
s:
	V = Fn2581(m, o, y)
	a = m.M
	if V == 0 {
		goto A
	}
	b = V
	W = w
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF
	goto w
y:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto B
	}
	aM = Fn4493(m)
	a = m.M
	d = 0
d:
	if d == 0 {
		goto z
	}
	ac = p + 0
	if 2147483646 < uint32(ac) {
		goto i
	}
	if uint32(ac) < 3 {
		ah = 0
		goto C
	}
	ad = 0
	ae = ad
	f = ad
D:
	q = 4
	r = d + q
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	s = b + f
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(aP+f))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(aR+f+q))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	af = 8
	aU = *(*int32)(unsafe.Add(a, uint32(s+af)))
	*(*int32)(unsafe.Add(a, uint32(aT+f+af))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = 12
	aW = *(*int32)(unsafe.Add(a, uint32(s+ag)))
	*(*int32)(unsafe.Add(a, uint32(aV+f+ag))) = aW
	F = ae + q
	if c&-4 != F {
		ae = F
		f = f + 16
		goto D
	}
	if c&3 == 0 {
		goto i
	}
	ah = F
C:
	ai = z & 3
	t = ah << 2
E:
	aj = 4
	aX = *(*int32)(unsafe.Add(a, uint32(d+aj)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+t)))
	*(*int32)(unsafe.Add(a, uint32(aX+t))) = aY
	ak = ai + -1
	if ak != 0 {
		ai = ak
		t = t + aj
		goto E
	}
i:
	Fn2582(m, b)
	a = m.M
	e = d
	goto a
B:
	if c != 0 {
		goto F
	}
	D = 0
G:
	if !(uint32(D) < 4294967284) {
		aN = Fn4493(m)
		a = m.M
		d = 0
		goto d
	}
	E = D + 12
	g = Fn5197(m, aL, E)
	a = m.M
	if g != 0 {
		goto H
	}
	aO = Fn4493(m)
	a = m.M
	d = 0
	goto d
F:
	D = c<<2 + -4
	goto G
H:
	if E == 0 {
		goto I
	}
	base.MemoryFill(m, g, int32(0), E)
I:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto d
}
func Fn326(m *base.Module, l0 int32) int32 {
	a := m.M
	var aN, g, B, C, h, n, D, E, aO, F, G, H, I, aP, i, aQ int32
	var o, aR, aS, aT, aU, J, aV, K, aW, L, aX, aY, aZ, q, a0, N int32
	var a1, O, P, Q, a2, R, r, a3, s, S, t, T, U, j, V, a4 int32
	var a5, a6, c, a7, W, a8, X, a9, Y, ba, bb, Z, aa, k, p, ab int32
	var ac, bc, ad, ae, af, ag, bd, be, ah, bf, bg, bh, u, bi, ai, bj int32
	var aj, ak, v, f, l, bk, d, al, am, an, w, ao, x, ap, bl, aq int32
	var ar, as, y, at, z, au, bm, av, aw, ax, bn, bo, ay, b, az, bp int32
	var aA, bq, aB, aC, br, aD, bs, bt, bu, bv, A, aE, aF, aG, aH, bw int32
	var aI, bx, aJ, by, aK, aL, bz, e, aM, bA int32
	_ = bw
	aN = m.G0
	g = aN - 16
	m.G0 = g
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		e = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != aR {
		goto h
	}
	aS = Fn64(m, l0)
	a = m.M
	if -1 < aS {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
i:
	e = 0
b:
	aM = l0 + 88
	bA = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bA + -1
	m.G0 = g + 16
	return e
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aP, 16891482)
	a = m.M
	goto g
p:
	n = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(h+788)))
	E = 8192
	if uint32(D+E) < uint32(n) {
		I = 0
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aO != 0 {
		G = 1
		H = D
		goto s
	}
	Fn4007(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = base.B2i32(uint32(n) <= uint32(F+E))
	H = F
s:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(n))
r:
	m.G0 = n
	if I == 0 {
		goto g
	}
	goto f
h:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aU+o<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(J+16)))
	K = 12
	aW = *(*int32)(unsafe.Add(a, uint32(J+K)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	if L != aX {
		q = L
		goto t
	}
	aY = Fn64(m, l0)
	a = m.M
	if aY < 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aZ
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(a0+q<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a1 != 634 {
		O = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	O = N
v:
	P = O
w:
	if P == 0 {
		goto e
	}
	Q = Fn348(m, l0)
	a = m.M
	if Q == 0 {
		goto e
	}
	a2 = Fn66(m, 1, 29, l0)
	a = m.M
	if a2 == 0 {
		goto e
	}
	R = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+-1 < R {
		j = R
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + a3 + -4
	S = r
x:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(T+-4) < 3 {
		goto y
	}
	if T != 0 {
		j = t
		goto j
	}
y:
	U = S + -1
	if 0 < U {
		s = s + -4
		S = U
		goto x
	}
	j = t
j:
	if j == 0 {
		e = i
		goto b
	}
	V = 20
	a4 = *(*int32)(unsafe.Add(a, uint32(j+V)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	c = Fn5197(m, a6, 48)
	a = m.M
	if c == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	*(*int32)(unsafe.Add(a, uint32(c+44))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+40))) = a4
	*(*int32)(unsafe.Add(a, uint32(c+36))) = aV
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aW
	*(*int32)(unsafe.Add(a, uint32(c+4))) = Q
z:
	if c == 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		e = c
		goto b
	}
A:
	W = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if X == W {
		Y = W
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a9
B:
	if Y == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT != 0 {
		e = i
		goto b
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	ba = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ba == 0 {
		e = i
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb != 0 {
		e = i
		goto b
	}
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	if aa == 4000 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto C
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto w
l:
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ah != bf {
		u = ah
		goto D
	}
	bg = Fn64(m, l0)
	a = m.M
	if bg < 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bh
D:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bi+u<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bj != 634 {
		aj = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	aj = ai
F:
	ak = aj
G:
	if ak == 0 {
		goto d
	}
	v = Fn192(m, l0)
	a = m.M
	if v == 0 {
		goto d
	}
	if v == 0 {
		goto a
	}
	f = v
	l = 1
H:
	if l != 1 {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bk + -23 {
	case 0, 1, 3:
		goto a
	default:
		b = f
	case 4:
		an = f
		goto m
	case 5:
		as = f
		goto n
	}
c:
	if b != 0 {
		goto J
	}
	az = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if aA == az {
		aB = az
		goto K
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bq
K:
	if aB == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
o:
	aI = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if aJ == aI {
		aK = aI
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = by
L:
	if aK == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	aL = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bz + -1
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bd, 16891482)
	a = m.M
	goto l
C:
	p = m.G0
	ab = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ac = 8192
	if uint32(ab+ac) < uint32(p) {
		ag = 0
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bc != 0 {
		ae = 1
		af = ab
		goto N
	}
	Fn4007(m, k)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ae = base.B2i32(uint32(p) <= uint32(ad+ac))
	af = ad
N:
	ag = ae & base.B2i32(uint32(af+-16384) <= uint32(p))
M:
	m.G0 = p
	if ag == 0 {
		goto l
	}
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto G
J:
	aC = *(*int32)(unsafe.Add(a, uint32(b+32)))
	br = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	bu = Fn142(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	bv = m.G0
	A = bv - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	aE = -5
	if aD == aE {
		goto O
	}
	aF = aD + 1
P:
	aG = -5
	if aC == aG {
		goto Q
	}
	aH = aC + 1
R:
	bw = Fn89(m, l0, bt, bs, aF, br, aH, 16834542, g)
	a = m.M
	m.G0 = A + 16
	goto o
a:
	b = 0
	goto c
S:
	if l != 2 {
		b = d
		goto c
	}
	ax = 8
	bn = *(*int32)(unsafe.Add(a, uint32(d+ax)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ax)))
	if bo != 9 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		f = ay
		l = 2
		goto H
	}
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if y == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at < 1 {
		goto a
	}
	z = y + 8
	au = at
T:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	av = Fn145(m, bm, l)
	a = m.M
	if av != 0 {
		b = av
		goto c
	}
	aw = au + -1
	if aw == 0 {
		goto a
	}
	z = z + 4
	au = aw
	goto T
m:
	w = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if w == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao < 1 {
		goto a
	}
	x = w + 8
	ap = ao
U:
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = Fn145(m, bl, l)
	a = m.M
	if aq != 0 {
		b = aq
		goto c
	}
	ar = ap + -1
	if ar == 0 {
		goto a
	}
	x = x + 4
	ap = ar
	goto U
I:
	d = f
V:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 25 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if am == 0 {
		goto a
	}
	d = am
	goto V
W:
	switch al + -16 {
	case 0:
		goto S
	default:
		b = d
		goto c
	case 7, 8, 10:
		goto a
	case 11:
		an = d
		goto m
	case 12:
		as = d
		goto n
	}
O:
	aF = aE
	goto P
Q:
	aH = aG
	goto R
}
func Fn339(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, O, j, l, P, Q, aA, R, S, T, U, aB, k, aC, aD, w int32
	var aE, aF, aG, V, W, aH, aI, n, aJ, X, x, Y, aK, aL, aM, Z int32
	var y, aN, aO, aP, aa, aQ, aR, aS, ab, z, aT, aU, b, ac, aV, o int32
	var ad, p, ae, A, B, C, D, q, E, af, d, ag, ah, F, e, aW int32
	var ai, aj, aX, aY, r, aZ, ak, G, al, a0, a1, a2, am, H, a3, a4 int32
	var a5, an, a6, a7, a8, ao, I, a9, ba, c, ap, bb, bc, bd, be, J int32
	var bf, K, i, bg, f, aq, ar, as, h, s, t, bh, u, bi, bj, bk int32
	var bl, at, bm, bn, au, bo, L, av, aw, v, ax, bp, bq, ay, br, bs int32
	var bt, bu, g, az, bv int32
	_, _, _, _, _, _ = aF, be, bf, bg, bs, bu
	N = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
	if O == 4000 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		g = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2579(m, 4)
	a = m.M
	if w != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = Fn1228(m, aE)
	a = m.M
	g = k
c:
	az = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + -1
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aB, 16891482)
	a = m.M
	goto h
l:
	l = m.G0
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = 8192
	if uint32(P+Q) < uint32(l) {
		U = 0
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aA != 0 {
		S = 1
		T = P
		goto o
	}
	Fn4007(m, j)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(j+788)))
	S = base.B2i32(uint32(l) <= uint32(R+Q))
	T = R
o:
	U = S & base.B2i32(uint32(T+-16384) <= uint32(l))
n:
	m.G0 = l
	if U == 0 {
		goto h
	}
	goto g
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		g = k
		goto c
	}
	V = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	if W == 4000 {
		goto p
	}
	aH = Fn5331(m)
	a = m.M
	aI = Fn4006(m, aH, 1)
	a = m.M
	if aI == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	n = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		b = n
		goto a
	}
	X = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = Fn372(m, l0)
	a = m.M
	if Y == 0 {
		goto i
	}
	aK = Fn374(m, l0)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = n
a:
	ac = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aV + -1
	if b == 0 {
		goto s
	}
	o = 0
	ad = 1
	p = w
	ae = b
	A = o
	B = o
	C = o
	D = ad
	q = o
	E = ad
t:
	if q == E {
		goto u
	}
	d = p
	ag = E
v:
	*(*int32)(unsafe.Add(a, uint32(d+B))) = ae
	ah = 8
	F = 1
	e = q + F
	aW = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + F
	if aj == 4000 {
		goto w
	}
	aX = Fn5331(m)
	a = m.M
	aY = Fn4006(m, aX, 1)
	a = m.M
	if aY == 0 {
		goto x
	}
w:
	Fn95(m, l0)
	a = m.M
x:
	r = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		c = r
		goto b
	}
	ak = l0 + 8
	G = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = Fn372(m, l0)
	a = m.M
	if al == 0 {
		goto j
	}
	a0 = Fn374(m, l0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	c = r
b:
	ap = l0 + 88
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + -1
	if c != 0 {
		p = d
		ae = c
		A = A + 2
		B = B + 4
		C = C + ah
		D = D + F
		q = e
		E = ag
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aW
	if e == 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc == 0 {
		goto A
	}
z:
	Fn2582(m, d)
	a = m.M
	g = k
	goto c
B:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = Fn1228(m, bt)
	a = m.M
	g = f
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
	Fn2582(m, w)
	a = m.M
	g = k
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		b = n
		goto a
	}
	aa = Fn372(m, l0)
	a = m.M
	if aa == 0 {
		goto d
	}
	aQ = Fn374(m, l0)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		goto d
	}
	aS = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if aS == 0 {
		goto d
	}
	ab = 0
	z = Fn117(m, l0, aa, aQ, ab)
	a = m.M
	if z == ab {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		b = z
		goto a
	}
C:
	aU = Fn4469(m)
	a = m.M
	if aU == 0 {
		b = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
r:
	aM = Fn70(m, l0, 12)
	a = m.M
	if aM == 0 {
		goto i
	}
	Z = 0
	y = Fn117(m, l0, Y, aK, Z)
	a = m.M
	if y == Z {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		b = y
		goto a
	}
D:
	aO = Fn4469(m)
	a = m.M
	if aO == 0 {
		b = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = n
	goto a
E:
	Fn2582(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = Fn1228(m, br)
	a = m.M
	g = 0
	goto c
u:
	af = Fn2581(m, p, C)
	a = m.M
	if af == 0 {
		goto E
	}
	d = af
	ag = A
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(ak))) = G
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 != 0 {
		c = r
		goto b
	}
	an = Fn372(m, l0)
	a = m.M
	if an == 0 {
		goto e
	}
	a6 = Fn374(m, l0)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		goto e
	}
	a8 = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if a8 == 0 {
		goto e
	}
	ao = 0
	I = Fn117(m, l0, an, a6, ao)
	a = m.M
	if I == ao {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		c = I
		goto b
	}
F:
	ba = Fn4469(m)
	a = m.M
	if ba == 0 {
		c = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
y:
	a2 = Fn70(m, l0, 12)
	a = m.M
	if a2 == 0 {
		goto j
	}
	am = 0
	H = Fn117(m, l0, al, a0, am)
	a = m.M
	if H == am {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		c = H
		goto b
	}
G:
	a4 = Fn4469(m)
	a = m.M
	if a4 == 0 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	c = r
	goto b
A:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(e) < 1073741825 {
		goto H
	}
	be = Fn4493(m)
	a = m.M
	f = 0
f:
	if f == 0 {
		goto B
	}
	aq = q + 0
	if 2147483646 < uint32(aq) {
		goto k
	}
	if uint32(aq) < 3 {
		av = 0
		goto I
	}
	ar = 0
	as = ar
	h = ar
J:
	s = 4
	t = f + s
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	u = d + h
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bh+h))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = *(*int32)(unsafe.Add(a, uint32(u+s)))
	*(*int32)(unsafe.Add(a, uint32(bj+h+s))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	at = 8
	bm = *(*int32)(unsafe.Add(a, uint32(u+at)))
	*(*int32)(unsafe.Add(a, uint32(bl+h+at))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	au = 12
	bo = *(*int32)(unsafe.Add(a, uint32(u+au)))
	*(*int32)(unsafe.Add(a, uint32(bn+h+au))) = bo
	L = as + s
	if e&-4 != L {
		as = L
		h = h + 16
		goto J
	}
	if e&3 == 0 {
		goto k
	}
	av = L
I:
	aw = D & 3
	v = av << 2
K:
	ax = 4
	bp = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	bq = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(bp+v))) = bq
	ay = aw + -1
	if ay != 0 {
		aw = ay
		v = v + ax
		goto K
	}
k:
	Fn2582(m, d)
	a = m.M
	g = f
	goto c
H:
	if e != 0 {
		goto L
	}
	J = 0
M:
	if !(uint32(J) < 4294967284) {
		bf = Fn4493(m)
		a = m.M
		f = 0
		goto f
	}
	K = J + 12
	i = Fn5197(m, bd, K)
	a = m.M
	if i != 0 {
		goto N
	}
	bg = Fn4493(m)
	a = m.M
	f = 0
	goto f
L:
	J = e<<2 + -4
	goto M
N:
	if K == 0 {
		goto O
	}
	base.MemoryFill(m, i, int32(0), K)
O:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	f = i
	goto f
}
func Fn343(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, j, l, K, L, aq, N, O, P, Q, ar, k, as, at, u int32
	var au, av, aw, R, S, ax, ay, az, T, U, v, aA, aB, aC, aD, w int32
	var aE, aF, aG, g, V, aH, n, W, o, X, x, y, z, A, p, B int32
	var Y, b, Z, aa, C, c, aI, ab, ac, aJ, aK, aL, ad, ae, D, aM int32
	var aN, aO, aP, E, aQ, aR, aS, h, af, aT, aU, aV, aW, F, aX, G int32
	var i, aY, d, ag, ah, ai, f, q, r, aZ, s, a0, a1, a2, a3, aj int32
	var a4, a5, ak, a6, H, al, am, t, an, a7, a8, ao, a9, ba, bb, bc int32
	var e, ap, bd int32
	_, _, _, _, _, _ = av, aW, aX, aY, ba, bc
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as != 0 {
		e = k
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = Fn1228(m, au)
	a = m.M
	e = k
a:
	ap = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bd + -1
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ar, 16891482)
	a = m.M
	goto h
n:
	l = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(j+788)))
	L = 8192
	if uint32(K+L) < uint32(l) {
		Q = 0
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aq != 0 {
		O = 1
		P = K
		goto q
	}
	Fn4007(m, j)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = base.B2i32(uint32(l) <= uint32(N+L))
	P = N
q:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(l))
p:
	m.G0 = l
	if Q == 0 {
		goto h
	}
	goto g
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		e = k
		goto a
	}
	R = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	if S == 4000 {
		goto r
	}
	ax = Fn5331(m)
	a = m.M
	ay = Fn4006(m, ax, 1)
	a = m.M
	if ay == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az != 0 {
		goto b
	}
	T = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	v = Fn372(m, l0)
	a = m.M
	if v == 0 {
		goto i
	}
	aA = Fn70(m, l0, 12)
	a = m.M
	if aA == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB == 0 {
		g = v
		goto c
	}
	aC = Fn4469(m)
	a = m.M
	if aC == 0 {
		g = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	g = 0
c:
	V = l0 + 88
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + -1
	if g == 0 {
		goto t
	}
	n = 0
	W = 1
	o = u
	X = g
	x = n
	y = n
	z = n
	A = W
	p = n
	B = W
u:
	if p == B {
		goto v
	}
	b = o
	Z = B
w:
	*(*int32)(unsafe.Add(a, uint32(b+y))) = X
	aa = 8
	C = 1
	c = p + C
	aI = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + C
	if ac == 4000 {
		goto x
	}
	aJ = Fn5331(m)
	a = m.M
	aK = Fn4006(m, aJ, 1)
	a = m.M
	if aK == 0 {
		goto y
	}
x:
	Fn95(m, l0)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		goto d
	}
	ad = l0 + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	D = Fn372(m, l0)
	a = m.M
	if D == 0 {
		goto j
	}
	aM = Fn70(m, l0, 12)
	a = m.M
	if aM == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		h = D
		goto e
	}
	aO = Fn4469(m)
	a = m.M
	if aO == 0 {
		h = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	h = 0
e:
	af = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aT + -1
	if h != 0 {
		o = b
		X = h
		x = x + 2
		y = y + 4
		z = z + aa
		A = A + C
		p = c
		B = Z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aI
	if c == 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		goto A
	}
z:
	Fn2582(m, b)
	a = m.M
	e = k
	goto a
B:
	Fn2582(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = Fn1228(m, bb)
	a = m.M
	e = d
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = at
	Fn2582(m, u)
	a = m.M
	e = k
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		goto b
	}
	w = Fn372(m, l0)
	a = m.M
	if w == 0 {
		goto k
	}
	aE = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if aE == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF == 0 {
		g = w
		goto c
	}
	aG = Fn4469(m)
	a = m.M
	if aG == 0 {
		g = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U
	goto b
C:
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = Fn1228(m, a9)
	a = m.M
	e = 0
	goto a
v:
	Y = Fn2581(m, o, z)
	a = m.M
	if Y == 0 {
		goto C
	}
	b = Y
	Z = x
	goto w
j:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto d
	}
	E = Fn372(m, l0)
	a = m.M
	if E == 0 {
		goto l
	}
	aQ = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if aQ == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR == 0 {
		h = E
		goto e
	}
	aS = Fn4469(m)
	a = m.M
	if aS == 0 {
		h = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	goto d
A:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto D
	}
	aW = Fn4493(m)
	a = m.M
	d = 0
f:
	if d == 0 {
		goto B
	}
	ag = p + 0
	if 2147483646 < uint32(ag) {
		goto m
	}
	if uint32(ag) < 3 {
		al = 0
		goto E
	}
	ah = 0
	ai = ah
	f = ah
F:
	q = 4
	r = d + q
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	s = b + f
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(aZ+f))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(a1+f+q))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(s+aj)))
	*(*int32)(unsafe.Add(a, uint32(a3+f+aj))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(s+ak)))
	*(*int32)(unsafe.Add(a, uint32(a5+f+ak))) = a6
	H = ai + q
	if c&-4 != H {
		ai = H
		f = f + 16
		goto F
	}
	if c&3 == 0 {
		goto m
	}
	al = H
E:
	am = A & 3
	t = al << 2
G:
	an = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(d+an)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+t)))
	*(*int32)(unsafe.Add(a, uint32(a7+t))) = a8
	ao = am + -1
	if ao != 0 {
		am = ao
		t = t + an
		goto G
	}
m:
	Fn2582(m, b)
	a = m.M
	e = d
	goto a
D:
	if c != 0 {
		goto H
	}
	F = 0
I:
	if !(uint32(F) < 4294967284) {
		aX = Fn4493(m)
		a = m.M
		d = 0
		goto f
	}
	G = F + 12
	i = Fn5197(m, aV, G)
	a = m.M
	if i != 0 {
		goto J
	}
	aY = Fn4493(m)
	a = m.M
	d = 0
	goto f
H:
	F = c<<2 + -4
	goto I
J:
	if G == 0 {
		goto K
	}
	base.MemoryFill(m, i, int32(0), G)
K:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	d = i
	goto f
}
func Fn344(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, j, l, N, O, aE, P, Q, R, S, aF, k, aG, aH, u int32
	var aI, aJ, aK, T, U, aL, aM, v, aN, V, W, X, Y, aO, Z, w int32
	var aP, aQ, aR, aa, ab, aS, ac, x, aT, aU, b, ad, aV, n, ae, o int32
	var af, y, z, A, B, p, C, ag, d, ah, ai, D, e, aW, aj, ak int32
	var aX, aY, E, aZ, al, am, an, ao, a0, ap, F, a1, a2, a3, aq, ar int32
	var a4, as, G, a5, a6, c, at, a7, a8, a9, ba, H, bb, I, i, bc int32
	var f, au, av, aw, h, q, r, bd, s, be, bf, bg, bh, ax, bi, bj int32
	var ay, bk, J, az, aA, t, aB, bl, bm, aC, bn, bo, bp, bq, g, aD int32
	var br int32
	_, _, _, _, _, _ = aJ, ba, bb, bc, bo, bq
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		g = k
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = Fn1228(m, aI)
	a = m.M
	g = k
c:
	aD = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = br + -1
	return g
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aF, 16891482)
	a = m.M
	goto j
l:
	l = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = 8192
	if uint32(N+O) < uint32(l) {
		S = 0
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aE != 0 {
		Q = 1
		R = N
		goto o
	}
	Fn4007(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = base.B2i32(uint32(l) <= uint32(P+O))
	R = P
o:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(l))
n:
	m.G0 = l
	if S == 0 {
		goto j
	}
	goto i
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		g = k
		goto c
	}
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto p
	}
	aL = Fn5331(m)
	a = m.M
	aM = Fn4006(m, aL, 1)
	a = m.M
	if aM == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	v = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		b = v
		goto a
	}
	V = l0 + 8
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = Fn372(m, l0)
	a = m.M
	if X == 0 {
		goto d
	}
	Y = Fn374(m, l0)
	a = m.M
	if Y == 0 {
		goto d
	}
	aO = Fn70(m, l0, 12)
	a = m.M
	if aO == 0 {
		goto d
	}
	Z = 0
	w = Fn117(m, l0, X, Y, Z)
	a = m.M
	if w == Z {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP == 0 {
		b = w
		goto a
	}
r:
	aQ = Fn4469(m)
	a = m.M
	if aQ == 0 {
		b = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	ad = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + -1
	if b == 0 {
		goto s
	}
	n = 0
	ae = 1
	o = u
	af = b
	y = n
	z = n
	A = n
	B = ae
	p = n
	C = ae
t:
	if p == C {
		goto u
	}
	d = o
	ah = C
v:
	*(*int32)(unsafe.Add(a, uint32(d+z))) = af
	ai = 8
	D = 1
	e = p + D
	aW = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	aj = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + D
	if ak == 4000 {
		goto w
	}
	aX = Fn5331(m)
	a = m.M
	aY = Fn4006(m, aX, 1)
	a = m.M
	if aY == 0 {
		goto x
	}
w:
	Fn95(m, l0)
	a = m.M
x:
	E = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		c = E
		goto b
	}
	al = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn372(m, l0)
	a = m.M
	if an == 0 {
		goto e
	}
	ao = Fn374(m, l0)
	a = m.M
	if ao == 0 {
		goto e
	}
	a0 = Fn70(m, l0, 12)
	a = m.M
	if a0 == 0 {
		goto e
	}
	ap = 0
	F = Fn117(m, l0, an, ao, ap)
	a = m.M
	if F == ap {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 == 0 {
		c = F
		goto b
	}
y:
	a2 = Fn4469(m)
	a = m.M
	if a2 == 0 {
		c = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
b:
	at = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + -1
	if c != 0 {
		o = d
		af = c
		y = y + 2
		z = z + 4
		A = A + ai
		B = B + D
		p = e
		C = ah
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aW
	if e == 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		goto A
	}
z:
	Fn2582(m, d)
	a = m.M
	g = k
	goto c
B:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = Fn1228(m, bp)
	a = m.M
	g = f
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aH
	Fn2582(m, u)
	a = m.M
	g = k
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		b = v
		goto a
	}
	aa = Fn372(m, l0)
	a = m.M
	if aa == 0 {
		goto f
	}
	ab = Fn374(m, l0)
	a = m.M
	if ab == 0 {
		goto f
	}
	aS = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if aS == 0 {
		goto f
	}
	ac = 0
	x = Fn117(m, l0, aa, ab, ac)
	a = m.M
	if x == ac {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		b = x
		goto a
	}
C:
	aU = Fn4469(m)
	a = m.M
	if aU == 0 {
		b = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W
	b = v
	goto a
D:
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = Fn1228(m, bn)
	a = m.M
	g = 0
	goto c
u:
	ag = Fn2581(m, o, A)
	a = m.M
	if ag == 0 {
		goto D
	}
	d = ag
	ah = y
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		c = E
		goto b
	}
	aq = Fn372(m, l0)
	a = m.M
	if aq == 0 {
		goto g
	}
	ar = Fn374(m, l0)
	a = m.M
	if ar == 0 {
		goto g
	}
	a4 = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if a4 == 0 {
		goto g
	}
	as = 0
	G = Fn117(m, l0, aq, ar, as)
	a = m.M
	if G == as {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 == 0 {
		c = G
		goto b
	}
E:
	a6 = Fn4469(m)
	a = m.M
	if a6 == 0 {
		c = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	c = E
	goto b
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(e) < 1073741825 {
		goto F
	}
	ba = Fn4493(m)
	a = m.M
	f = 0
h:
	if f == 0 {
		goto B
	}
	au = p + 0
	if 2147483646 < uint32(au) {
		goto k
	}
	if uint32(au) < 3 {
		az = 0
		goto G
	}
	av = 0
	aw = av
	h = av
H:
	q = 4
	r = f + q
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	s = d + h
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bd+h))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bf+h+q))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = 8
	bi = *(*int32)(unsafe.Add(a, uint32(s+ax)))
	*(*int32)(unsafe.Add(a, uint32(bh+h+ax))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = 12
	bk = *(*int32)(unsafe.Add(a, uint32(s+ay)))
	*(*int32)(unsafe.Add(a, uint32(bj+h+ay))) = bk
	J = aw + q
	if e&-4 != J {
		aw = J
		h = h + 16
		goto H
	}
	if e&3 == 0 {
		goto k
	}
	az = J
G:
	aA = B & 3
	t = az << 2
I:
	aB = 4
	bl = *(*int32)(unsafe.Add(a, uint32(f+aB)))
	bm = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(bl+t))) = bm
	aC = aA + -1
	if aC != 0 {
		aA = aC
		t = t + aB
		goto I
	}
k:
	Fn2582(m, d)
	a = m.M
	g = f
	goto c
F:
	if e != 0 {
		goto J
	}
	H = 0
K:
	if !(uint32(H) < 4294967284) {
		bb = Fn4493(m)
		a = m.M
		f = 0
		goto h
	}
	I = H + 12
	i = Fn5197(m, a9, I)
	a = m.M
	if i != 0 {
		goto L
	}
	bc = Fn4493(m)
	a = m.M
	f = 0
	goto h
J:
	H = e<<2 + -4
	goto K
L:
	if I == 0 {
		goto M
	}
	base.MemoryFill(m, i, int32(0), I)
M:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	f = i
	goto h
}
func Fn362(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, h, j, G, H, aq, I, J, K, L, ar, i, as, at, u int32
	var au, av, aw, N, O, ax, ay, az, P, Q, R, aA, S, k, T, aB int32
	var l, U, n, V, v, w, x, y, o, z, W, b, X, Y, A, c int32
	var aC, Z, aa, aD, aE, aF, ab, ac, ad, aG, ae, p, af, aH, aI, aJ int32
	var aK, B, aL, C, g, aM, d, ag, ah, ai, f, q, r, aN, s, aO int32
	var aP, aQ, aR, aj, aS, aT, ak, aU, D, al, am, t, an, aV, aW, ao int32
	var aX, aY, aZ, a0, e, ap, a1 int32
	_, _, _, _, _, _ = av, aK, aL, aM, aY, a0
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto j
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as != 0 {
		e = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = Fn1228(m, au)
	a = m.M
	e = i
a:
	ap = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ar, 16891482)
	a = m.M
	goto d
j:
	j = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = 8192
	if uint32(G+H) < uint32(j) {
		L = 0
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aq != 0 {
		J = 1
		K = G
		goto m
	}
	Fn4007(m, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = base.B2i32(uint32(j) <= uint32(I+H))
	K = I
m:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(j))
l:
	m.G0 = j
	if L == 0 {
		goto d
	}
	goto c
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		e = i
		goto a
	}
	N = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
	if O == 4000 {
		goto n
	}
	ax = Fn5331(m)
	a = m.M
	ay = Fn4006(m, ax, 1)
	a = m.M
	if ay == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az != 0 {
		goto e
	}
	P = l0 + 8
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn70(m, l0, 23)
	a = m.M
	if R != 0 {
		k = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto e
	}
	S = Fn70(m, l0, 52)
	a = m.M
	if S != 0 {
		k = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
e:
	k = 0
f:
	T = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + -1
	if k == 0 {
		goto p
	}
	l = 0
	U = 1
	n = u
	V = k
	v = l
	w = l
	x = l
	y = U
	o = l
	z = U
q:
	if o == z {
		goto r
	}
	b = n
	X = z
s:
	*(*int32)(unsafe.Add(a, uint32(b+w))) = V
	Y = 8
	A = 1
	c = o + A
	aC = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + A
	if aa == 4000 {
		goto t
	}
	aD = Fn5331(m)
	a = m.M
	aE = Fn4006(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto u
	}
t:
	Fn95(m, l0)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		goto g
	}
	ab = l0 + 8
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = Fn70(m, l0, 23)
	a = m.M
	if ad != 0 {
		p = ad
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		goto g
	}
	ae = Fn70(m, l0, 52)
	a = m.M
	if ae != 0 {
		p = ae
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
g:
	p = 0
h:
	af = l0 + 88
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + -1
	if p != 0 {
		n = b
		V = p
		v = v + 2
		w = w + 4
		x = x + Y
		y = y + A
		o = c
		z = X
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC
	if c == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		goto w
	}
v:
	Fn2582(m, b)
	a = m.M
	e = i
	goto a
x:
	Fn2582(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = Fn1228(m, aZ)
	a = m.M
	e = d
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = at
	Fn2582(m, u)
	a = m.M
	e = i
	goto a
y:
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = Fn1228(m, aX)
	a = m.M
	e = 0
	goto a
r:
	W = Fn2581(m, n, x)
	a = m.M
	if W == 0 {
		goto y
	}
	b = W
	X = v
	goto s
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto z
	}
	aK = Fn4493(m)
	a = m.M
	d = 0
b:
	if d == 0 {
		goto x
	}
	ag = o + 0
	if 2147483646 < uint32(ag) {
		goto i
	}
	if uint32(ag) < 3 {
		al = 0
		goto A
	}
	ah = 0
	ai = ah
	f = ah
B:
	q = 4
	r = d + q
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	s = b + f
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(aN+f))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	aQ = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(aP+f+q))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = 8
	aS = *(*int32)(unsafe.Add(a, uint32(s+aj)))
	*(*int32)(unsafe.Add(a, uint32(aR+f+aj))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = 12
	aU = *(*int32)(unsafe.Add(a, uint32(s+ak)))
	*(*int32)(unsafe.Add(a, uint32(aT+f+ak))) = aU
	D = ai + q
	if c&-4 != D {
		ai = D
		f = f + 16
		goto B
	}
	if c&3 == 0 {
		goto i
	}
	al = D
A:
	am = y & 3
	t = al << 2
C:
	an = 4
	aV = *(*int32)(unsafe.Add(a, uint32(d+an)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+t)))
	*(*int32)(unsafe.Add(a, uint32(aV+t))) = aW
	ao = am + -1
	if ao != 0 {
		am = ao
		t = t + an
		goto C
	}
i:
	Fn2582(m, b)
	a = m.M
	e = d
	goto a
z:
	if c != 0 {
		goto D
	}
	B = 0
E:
	if !(uint32(B) < 4294967284) {
		aL = Fn4493(m)
		a = m.M
		d = 0
		goto b
	}
	C = B + 12
	g = Fn5197(m, aJ, C)
	a = m.M
	if g != 0 {
		goto F
	}
	aM = Fn4493(m)
	a = m.M
	d = 0
	goto b
D:
	B = c<<2 + -4
	goto E
F:
	if C == 0 {
		goto G
	}
	base.MemoryFill(m, g, int32(0), C)
G:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto b
}
func Fn385(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, j, l, N, O, aw, P, Q, R, S, ax, k, ay, az, u int32
	var aA, aB, aC, T, U, aD, aE, V, aF, W, v, X, aG, aH, aI, w int32
	var aJ, aK, aL, Y, aM, aN, aO, x, aP, aQ, b, Z, aR, n, aa, o int32
	var ab, y, z, A, B, p, C, ac, c, ad, ae, D, d, aS, af, ag int32
	var aT, aU, ah, aV, ai, E, aj, aW, aX, aY, F, aZ, a0, a1, ak, a2 int32
	var a3, a4, G, a5, a6, e, al, a7, a8, a9, ba, H, bb, I, i, bc int32
	var f, am, an, ao, h, q, r, bd, s, be, bf, bg, bh, ap, bi, bj int32
	var aq, bk, J, ar, as, t, at, bl, bm, au, bn, bo, bp, bq, g, av int32
	var br int32
	_, _, _, _, _, _ = aB, ba, bb, bc, bo, bq
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ay != 0 {
		g = k
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = Fn1228(m, aA)
	a = m.M
	g = k
a:
	av = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = br + -1
	return g
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ax, 16891482)
	a = m.M
	goto j
n:
	l = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = 8192
	if uint32(N+O) < uint32(l) {
		S = 0
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aw != 0 {
		Q = 1
		R = N
		goto q
	}
	Fn4007(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = base.B2i32(uint32(l) <= uint32(P+O))
	R = P
q:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(l))
p:
	m.G0 = l
	if S == 0 {
		goto j
	}
	goto i
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		g = k
		goto a
	}
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto r
	}
	aD = Fn5331(m)
	a = m.M
	aE = Fn4006(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	V = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		b = V
		goto b
	}
	W = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto k
	}
	aG = Fn70(m, l0, 12)
	a = m.M
	if aG == 0 {
		goto k
	}
	aH = Fn70(m, l0, 57)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
d:
	b = 0
b:
	Z = l0 + 88
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + -1
	if b == 0 {
		goto u
	}
	n = 0
	aa = 1
	o = u
	ab = b
	y = n
	z = n
	A = n
	B = aa
	p = n
	C = aa
v:
	if p == C {
		goto w
	}
	c = o
	ad = C
x:
	*(*int32)(unsafe.Add(a, uint32(c+z))) = ab
	ae = 8
	D = 1
	d = p + D
	aS = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	af = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + D
	if ag == 4000 {
		goto y
	}
	aT = Fn5331(m)
	a = m.M
	aU = Fn4006(m, aT, 1)
	a = m.M
	if aU == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	ah = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		e = ah
		goto c
	}
	ai = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = Fn395(m, l0)
	a = m.M
	if aj == 0 {
		goto l
	}
	aW = Fn70(m, l0, 12)
	a = m.M
	if aW == 0 {
		goto l
	}
	aX = Fn70(m, l0, 57)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
e:
	e = 0
c:
	al = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + -1
	if e != 0 {
		o = c
		ab = e
		y = y + 2
		z = z + 4
		A = A + ae
		B = B + D
		p = d
		C = ad
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aS
	if d == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		goto C
	}
B:
	Fn2582(m, c)
	a = m.M
	g = k
	goto a
D:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = Fn1228(m, bp)
	a = m.M
	g = f
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = az
	Fn2582(m, u)
	a = m.M
	g = k
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		b = V
		goto b
	}
	Y = Fn395(m, l0)
	a = m.M
	if Y == 0 {
		goto f
	}
	aM = Fn70(m, l0, 57)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		goto f
	}
	aO = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if aO == 0 {
		goto f
	}
	x = Fn118(m, l0, Y, aM)
	a = m.M
	if x == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP == 0 {
		b = x
		goto b
	}
E:
	aQ = Fn4469(m)
	a = m.M
	if aQ == 0 {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
t:
	w = Fn118(m, l0, X, aH)
	a = m.M
	if w == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		b = w
		goto b
	}
F:
	aK = Fn4469(m)
	a = m.M
	if aK == 0 {
		b = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto d
G:
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = Fn1228(m, bn)
	a = m.M
	g = 0
	goto a
w:
	ac = Fn2581(m, o, A)
	a = m.M
	if ac == 0 {
		goto G
	}
	c = ac
	ad = y
	goto x
l:
	*(*int32)(unsafe.Add(a, uint32(ai))) = E
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		e = ah
		goto c
	}
	ak = Fn395(m, l0)
	a = m.M
	if ak == 0 {
		goto g
	}
	a2 = Fn70(m, l0, 57)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto g
	}
	a4 = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if a4 == 0 {
		goto g
	}
	G = Fn118(m, l0, ak, a2)
	a = m.M
	if G == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 == 0 {
		e = G
		goto c
	}
H:
	a6 = Fn4469(m)
	a = m.M
	if a6 == 0 {
		e = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
A:
	F = Fn118(m, l0, aj, aX)
	a = m.M
	if F == 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ == 0 {
		e = F
		goto c
	}
I:
	a0 = Fn4469(m)
	a = m.M
	if a0 == 0 {
		e = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto e
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto J
	}
	ba = Fn4493(m)
	a = m.M
	f = 0
h:
	if f == 0 {
		goto D
	}
	am = p + 0
	if 2147483646 < uint32(am) {
		goto m
	}
	if uint32(am) < 3 {
		ar = 0
		goto K
	}
	an = 0
	ao = an
	h = an
L:
	q = 4
	r = f + q
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	s = c + h
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bd+h))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bf+h+q))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = 8
	bi = *(*int32)(unsafe.Add(a, uint32(s+ap)))
	*(*int32)(unsafe.Add(a, uint32(bh+h+ap))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = 12
	bk = *(*int32)(unsafe.Add(a, uint32(s+aq)))
	*(*int32)(unsafe.Add(a, uint32(bj+h+aq))) = bk
	J = ao + q
	if d&-4 != J {
		ao = J
		h = h + 16
		goto L
	}
	if d&3 == 0 {
		goto m
	}
	ar = J
K:
	as = B & 3
	t = ar << 2
M:
	at = 4
	bl = *(*int32)(unsafe.Add(a, uint32(f+at)))
	bm = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(bl+t))) = bm
	au = as + -1
	if au != 0 {
		as = au
		t = t + at
		goto M
	}
m:
	Fn2582(m, c)
	a = m.M
	g = f
	goto a
J:
	if d != 0 {
		goto N
	}
	H = 0
O:
	if !(uint32(H) < 4294967284) {
		bb = Fn4493(m)
		a = m.M
		f = 0
		goto h
	}
	I = H + 12
	i = Fn5197(m, a9, I)
	a = m.M
	if i != 0 {
		goto P
	}
	bc = Fn4493(m)
	a = m.M
	f = 0
	goto h
N:
	H = d<<2 + -4
	goto O
P:
	if I == 0 {
		goto Q
	}
	base.MemoryFill(m, i, int32(0), I)
Q:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	f = i
	goto h
}
func Fn387(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, j, l, N, O, ay, P, Q, R, S, az, k, aA, aB, u int32
	var aC, aD, aE, T, U, aF, aG, V, aH, W, v, X, aI, aJ, aK, aL int32
	var aM, w, aN, aO, aP, Y, aQ, Z, aR, aS, aT, aU, x, aV, aW, b int32
	var aa, aX, n, ab, o, ac, y, z, A, B, p, C, ad, c, ae, af int32
	var D, d, aY, ag, ah, aZ, a0, ai, a1, aj, E, ak, a2, a3, a4, a5 int32
	var a6, F, a7, a8, a9, al, ba, am, bb, bc, bd, be, G, bf, bg, e int32
	var an, bh, bi, bj, bk, H, bl, I, i, bm, f, ao, ap, aq, h, q int32
	var r, bn, s, bo, bp, bq, br, ar, bs, bt, as, bu, J, at, au, t int32
	var av, bv, bw, aw, bx, by, bz, bA, g, ax, bB int32
	_, _, _, _, _, _ = aD, bk, bl, bm, by, bA
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		g = k
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = Fn1228(m, aC)
	a = m.M
	g = k
a:
	ax = l0 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB + -1
	return g
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, az, 16891482)
	a = m.M
	goto j
p:
	l = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = 8192
	if uint32(N+O) < uint32(l) {
		S = 0
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if ay != 0 {
		Q = 1
		R = N
		goto s
	}
	Fn4007(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = base.B2i32(uint32(l) <= uint32(P+O))
	R = P
s:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(l))
r:
	m.G0 = l
	if S == 0 {
		goto j
	}
	goto i
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		g = k
		goto a
	}
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto t
	}
	aF = Fn5331(m)
	a = m.M
	aG = Fn4006(m, aF, 1)
	a = m.M
	if aG == 0 {
		goto u
	}
t:
	Fn95(m, l0)
	a = m.M
u:
	V = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		b = V
		goto b
	}
	W = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto k
	}
	aI = Fn374(m, l0)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		goto l
	}
	aK = Fn70(m, l0, 12)
	a = m.M
	if aK == 0 {
		goto k
	}
	aL = Fn70(m, l0, 57)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		goto l
	}
	w = Fn117(m, l0, X, aI, aL)
	a = m.M
	if w == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		b = w
		goto b
	}
v:
	aO = Fn4469(m)
	a = m.M
	if aO == 0 {
		b = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	b = 0
b:
	aa = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + -1
	if b == 0 {
		goto w
	}
	n = 0
	ab = 1
	o = u
	ac = b
	y = n
	z = n
	A = n
	B = ab
	p = n
	C = ab
x:
	if p == C {
		goto y
	}
	c = o
	ae = C
z:
	*(*int32)(unsafe.Add(a, uint32(c+z))) = ac
	af = 8
	D = 1
	d = p + D
	aY = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + D
	if ah == 4000 {
		goto A
	}
	aZ = Fn5331(m)
	a = m.M
	a0 = Fn4006(m, aZ, 1)
	a = m.M
	if a0 == 0 {
		goto B
	}
A:
	Fn95(m, l0)
	a = m.M
B:
	ai = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		e = ai
		goto c
	}
	aj = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = Fn395(m, l0)
	a = m.M
	if ak == 0 {
		goto m
	}
	a2 = Fn374(m, l0)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto n
	}
	a4 = Fn70(m, l0, 12)
	a = m.M
	if a4 == 0 {
		goto m
	}
	a5 = Fn70(m, l0, 57)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		goto n
	}
	F = Fn117(m, l0, ak, a2, a5)
	a = m.M
	if F == 0 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		e = F
		goto c
	}
C:
	a8 = Fn4469(m)
	a = m.M
	if a8 == 0 {
		e = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	e = 0
c:
	an = l0 + 88
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + -1
	if e != 0 {
		o = c
		ac = e
		y = y + 2
		z = z + 4
		A = A + af
		B = B + D
		p = d
		C = ae
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aY
	if d == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi == 0 {
		goto E
	}
D:
	Fn2582(m, c)
	a = m.M
	g = k
	goto a
F:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = Fn1228(m, bz)
	a = m.M
	g = f
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aB
	Fn2582(m, u)
	a = m.M
	g = k
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		b = V
		goto b
	}
	Y = Fn395(m, l0)
	a = m.M
	if Y == 0 {
		goto d
	}
	aQ = Fn374(m, l0)
	a = m.M
	Z = l0 + 60
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aR != 0 {
		goto d
	}
	aS = Fn70(m, l0, 57)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aT != 0 {
		goto d
	}
	aU = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if aU == 0 {
		goto d
	}
	x = Fn117(m, l0, Y, aQ, aS)
	a = m.M
	if x == 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV == 0 {
		b = x
		goto b
	}
G:
	aW = Fn4469(m)
	a = m.M
	if aW == 0 {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto f
H:
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	by = Fn1228(m, bx)
	a = m.M
	g = 0
	goto a
y:
	ad = Fn2581(m, o, A)
	a = m.M
	if ad == 0 {
		goto H
	}
	c = ad
	ae = y
	goto z
m:
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 != 0 {
		e = ai
		goto c
	}
	al = Fn395(m, l0)
	a = m.M
	if al == 0 {
		goto e
	}
	ba = Fn374(m, l0)
	a = m.M
	am = l0 + 60
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if bb != 0 {
		goto e
	}
	bc = Fn70(m, l0, 57)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if bd != 0 {
		goto e
	}
	be = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if be == 0 {
		goto e
	}
	G = Fn117(m, l0, al, ba, bc)
	a = m.M
	if G == 0 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == 0 {
		e = G
		goto c
	}
I:
	bg = Fn4469(m)
	a = m.M
	if bg == 0 {
		e = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto g
E:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto J
	}
	bk = Fn4493(m)
	a = m.M
	f = 0
h:
	if f == 0 {
		goto F
	}
	ao = p + 0
	if 2147483646 < uint32(ao) {
		goto o
	}
	if uint32(ao) < 3 {
		at = 0
		goto K
	}
	ap = 0
	aq = ap
	h = ap
L:
	q = 4
	r = f + q
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	s = c + h
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bn+h))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bp+h+q))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = 8
	bs = *(*int32)(unsafe.Add(a, uint32(s+ar)))
	*(*int32)(unsafe.Add(a, uint32(br+h+ar))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	as = 12
	bu = *(*int32)(unsafe.Add(a, uint32(s+as)))
	*(*int32)(unsafe.Add(a, uint32(bt+h+as))) = bu
	J = aq + q
	if d&-4 != J {
		aq = J
		h = h + 16
		goto L
	}
	if d&3 == 0 {
		goto o
	}
	at = J
K:
	au = B & 3
	t = at << 2
M:
	av = 4
	bv = *(*int32)(unsafe.Add(a, uint32(f+av)))
	bw = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(bv+t))) = bw
	aw = au + -1
	if aw != 0 {
		au = aw
		t = t + av
		goto M
	}
o:
	Fn2582(m, c)
	a = m.M
	g = f
	goto a
J:
	if d != 0 {
		goto N
	}
	H = 0
O:
	if !(uint32(H) < 4294967284) {
		bl = Fn4493(m)
		a = m.M
		f = 0
		goto h
	}
	I = H + 12
	i = Fn5197(m, bj, I)
	a = m.M
	if i != 0 {
		goto P
	}
	bm = Fn4493(m)
	a = m.M
	f = 0
	goto h
N:
	H = d<<2 + -4
	goto O
P:
	if I == 0 {
		goto Q
	}
	base.MemoryFill(m, i, int32(0), I)
Q:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	f = i
	goto h
}
func Fn390(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, j, l, N, O, aA, P, Q, R, S, aB, k, aC, aD, u int32
	var aE, aF, aG, T, U, aH, aI, V, aJ, W, v, X, Y, aK, aL, aM int32
	var w, aN, aO, aP, Z, aa, aQ, aR, aS, x, aT, aU, b, ab, aV, n int32
	var ac, o, ad, y, z, A, B, p, C, ae, c, af, ag, D, d, aW int32
	var ah, ai, aX, aY, aj, aZ, ak, E, al, am, a0, a1, a2, F, a3, a4 int32
	var a5, an, ao, a6, a7, a8, G, a9, ba, e, ap, bb, bc, bd, be, H int32
	var bf, I, i, bg, f, aq, ar, as, h, q, r, bh, s, bi, bj, bk int32
	var bl, at, bm, bn, au, bo, J, av, aw, t, ax, bp, bq, ay, br, bs int32
	var bt, bu, g, az, bv int32
	_, _, _, _, _, _ = aF, be, bf, bg, bs, bu
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		g = k
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = Fn1228(m, aE)
	a = m.M
	g = k
a:
	az = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + -1
	return g
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aB, 16891482)
	a = m.M
	goto l
n:
	l = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = 8192
	if uint32(N+O) < uint32(l) {
		S = 0
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aA != 0 {
		Q = 1
		R = N
		goto q
	}
	Fn4007(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = base.B2i32(uint32(l) <= uint32(P+O))
	R = P
q:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(l))
p:
	m.G0 = l
	if S == 0 {
		goto l
	}
	goto k
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		g = k
		goto a
	}
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto r
	}
	aH = Fn5331(m)
	a = m.M
	aI = Fn4006(m, aH, 1)
	a = m.M
	if aI == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	V = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		b = V
		goto b
	}
	W = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto f
	}
	Y = Fn374(m, l0)
	a = m.M
	if Y == 0 {
		goto f
	}
	aK = Fn70(m, l0, 12)
	a = m.M
	if aK == 0 {
		goto f
	}
	aL = Fn70(m, l0, 57)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
g:
	b = 0
b:
	ab = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + -1
	if b == 0 {
		goto u
	}
	n = 0
	ac = 1
	o = u
	ad = b
	y = n
	z = n
	A = n
	B = ac
	p = n
	C = ac
v:
	if p == C {
		goto w
	}
	c = o
	af = C
x:
	*(*int32)(unsafe.Add(a, uint32(c+z))) = ad
	ag = 8
	D = 1
	d = p + D
	aW = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + D
	if ai == 4000 {
		goto y
	}
	aX = Fn5331(m)
	a = m.M
	aY = Fn4006(m, aX, 1)
	a = m.M
	if aY == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	aj = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		e = aj
		goto c
	}
	ak = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = Fn395(m, l0)
	a = m.M
	if al == 0 {
		goto h
	}
	am = Fn374(m, l0)
	a = m.M
	if am == 0 {
		goto h
	}
	a0 = Fn70(m, l0, 12)
	a = m.M
	if a0 == 0 {
		goto h
	}
	a1 = Fn70(m, l0, 57)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
i:
	e = 0
c:
	ap = l0 + 88
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + -1
	if e != 0 {
		o = c
		ad = e
		y = y + 2
		z = z + 4
		A = A + ag
		B = B + D
		p = d
		C = af
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aW
	if d == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc == 0 {
		goto C
	}
B:
	Fn2582(m, c)
	a = m.M
	g = k
	goto a
D:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = Fn1228(m, bt)
	a = m.M
	g = f
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
	Fn2582(m, u)
	a = m.M
	g = k
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		b = V
		goto b
	}
	Z = Fn395(m, l0)
	a = m.M
	if Z == 0 {
		goto d
	}
	aa = Fn374(m, l0)
	a = m.M
	if aa == 0 {
		goto d
	}
	aQ = Fn70(m, l0, 57)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		goto d
	}
	aS = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if aS == 0 {
		goto d
	}
	x = Fn117(m, l0, Z, aa, aQ)
	a = m.M
	if x == 0 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		b = x
		goto b
	}
E:
	aU = Fn4469(m)
	a = m.M
	if aU == 0 {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
t:
	w = Fn117(m, l0, X, Y, aL)
	a = m.M
	if w == 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		b = w
		goto b
	}
F:
	aO = Fn4469(m)
	a = m.M
	if aO == 0 {
		b = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto g
G:
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = Fn1228(m, br)
	a = m.M
	g = 0
	goto a
w:
	ae = Fn2581(m, o, A)
	a = m.M
	if ae == 0 {
		goto G
	}
	c = ae
	af = y
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(ak))) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 != 0 {
		e = aj
		goto c
	}
	an = Fn395(m, l0)
	a = m.M
	if an == 0 {
		goto e
	}
	ao = Fn374(m, l0)
	a = m.M
	if ao == 0 {
		goto e
	}
	a6 = Fn70(m, l0, 57)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		goto e
	}
	a8 = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if a8 == 0 {
		goto e
	}
	G = Fn117(m, l0, an, ao, a6)
	a = m.M
	if G == 0 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		e = G
		goto c
	}
H:
	ba = Fn4469(m)
	a = m.M
	if ba == 0 {
		e = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
A:
	F = Fn117(m, l0, al, am, a1)
	a = m.M
	if F == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		e = F
		goto c
	}
I:
	a4 = Fn4469(m)
	a = m.M
	if a4 == 0 {
		e = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto i
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto J
	}
	be = Fn4493(m)
	a = m.M
	f = 0
j:
	if f == 0 {
		goto D
	}
	aq = p + 0
	if 2147483646 < uint32(aq) {
		goto m
	}
	if uint32(aq) < 3 {
		av = 0
		goto K
	}
	ar = 0
	as = ar
	h = ar
L:
	q = 4
	r = f + q
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	s = c + h
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bh+h))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bj+h+q))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	at = 8
	bm = *(*int32)(unsafe.Add(a, uint32(s+at)))
	*(*int32)(unsafe.Add(a, uint32(bl+h+at))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	au = 12
	bo = *(*int32)(unsafe.Add(a, uint32(s+au)))
	*(*int32)(unsafe.Add(a, uint32(bn+h+au))) = bo
	J = as + q
	if d&-4 != J {
		as = J
		h = h + 16
		goto L
	}
	if d&3 == 0 {
		goto m
	}
	av = J
K:
	aw = B & 3
	t = av << 2
M:
	ax = 4
	bp = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(bp+t))) = bq
	ay = aw + -1
	if ay != 0 {
		aw = ay
		t = t + ax
		goto M
	}
m:
	Fn2582(m, c)
	a = m.M
	g = f
	goto a
J:
	if d != 0 {
		goto N
	}
	H = 0
O:
	if !(uint32(H) < 4294967284) {
		bf = Fn4493(m)
		a = m.M
		f = 0
		goto j
	}
	I = H + 12
	i = Fn5197(m, bd, I)
	a = m.M
	if i != 0 {
		goto P
	}
	bg = Fn4493(m)
	a = m.M
	f = 0
	goto j
N:
	H = d<<2 + -4
	goto O
P:
	if I == 0 {
		goto Q
	}
	base.MemoryFill(m, i, int32(0), I)
Q:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	f = i
	goto j
}
func Fn505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, f, x, y, aw, z, ax, A, ay, B, C, D, az, aA, aB, E int32
	var F, G, k, H, I, c, J, aC, K, aD, L, N, aE, h, O, aF int32
	var aG, P, r, aH, j, i, aI, e, l, aJ, s, Q, aK, aL, aM, R int32
	var S, t, T, aN, aO, g, b, U, V, aP, W, X, Y, aQ, aR, aS int32
	var Z, aa, ab, n, ac, ad, ae, aT, af, aU, aV, aW, aX, ag, u, ah int32
	var aY, aZ, a0, o, a1, ai, aj, ak, al, a2, v, w, am, a3, p, an int32
	var ao, a4, ap, q, aq, ar, as, a5, at, a6, au, a7, a8, d int32
	_, _, _, _, _, _, _, _ = ay, aK, aL, aN, aO, aP, aX, a8
	av = m.G0
	f = av - 32
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if y == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw != 0 {
		goto m
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(x+56)))
	if z == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax == 0 {
		goto c
	}
m:
	A = Fn501(m, l0)
	a = m.M
	if -1 < A {
		d = A
		goto a
	}
	ay = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if D != 0 {
		goto n
	}
	az = Fn4470(m, 0, C)
	a = m.M
	E = az
o:
	if E == 0 {
		d = -1
		goto a
	}
	F = 0
	G = B + 88
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if k == F {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	c = Fn2867(m, l0, 19701744)
	a = m.M
	if c != 0 {
		goto p
	}
	J = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if K == J {
		L = J
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aD
q:
	if L != 0 {
		goto r
	}
	N = l1
s:
	d = N
a:
	m.G0 = f + 32
	return d
n:
	aA = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aB = Fn4470(m, aA, C)
	a = m.M
	E = aB
	goto o
p:
	aE = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(O+85))))
	if aF&8 == aE {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(O+28)))
	P = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	if P != 0 {
		goto u
	}
t:
	r = 0
	aH = Fn889(m, h, c, r, r, r)
	a = m.M
	b = aH
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	if b != 0 {
		goto w
	}
	aP = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if Y != 0 {
		goto x
	}
	aQ = Fn4470(m, 0, X)
	a = m.M
	Z = aQ
y:
	if Z == 0 {
		goto d
	}
	aa = 0
	ab = W + 88
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	if n == aa {
		goto f
	}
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
	d = l1
	goto a
r:
	N = -1
	goto s
u:
	j = 0
	i = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, j, j, j)
	a = m.M
	aI = m.G0
	e = aI - 64
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto z
	}
	if l == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aJ != 0 {
		g = 0
		goto b
	}
A:
	s = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == s {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	aK = Fn4459(m, h, Q, 16854222, e+16)
	a = m.M
	g = s
b:
	m.G0 = e + 64
	b = g
	goto v
z:
	if l == 0 {
		g = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aM == 0 {
		g = i
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	t = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == t {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	aN = Fn4489(m, h, T, 16794399, e+48)
	a = m.M
	g = t
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	aL = Fn4459(m, h, Q, 16854176, e)
	a = m.M
	g = s
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	aO = Fn4489(m, h, T, 16794356, e+32)
	a = m.M
	g = t
	goto b
d:
	d = -1
	goto a
w:
	if b != 19620436 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	if ae <= 1073741823 {
		goto E
	}
	d = l1
	goto a
x:
	aR = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	aS = Fn4470(m, aR, X)
	a = m.M
	Z = aS
	goto y
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if aV&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = Fn4454(m, aW, 16950380, f)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto d
	}
	u = -1
	ah = ag + u
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		d = u
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = u
	goto a
E:
	aT = 0
	af = ae + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = af
	if af != aT {
		d = l1
		goto a
	}
	Fn2323(m, 19620436)
	a = m.M
	d = l1
	goto a
F:
	if b != 0 {
		goto G
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	ap = -1
H:
	q = ap
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	if -1 < q {
		d = q
		goto a
	}
	as = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if at == as {
		au = as
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = a6
I:
	if au != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = Fn4454(m, a7, 16788029, f+16)
	a = m.M
	goto d
G:
	aY = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&1 == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, a0, 16928100)
		a = m.M
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(o)) {
		a1 = *(*int32)(unsafe.Add(a, uint32(b+12)))
		q = a1 * (1 - o&3)
		goto j
	}
	ai = 3
	aj = int32(uint32(o) >> (uint(ai) % 32))
	ak = o & ai
	al = aj<<2 + b
	a2 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	v = a2
	w = al + 4
	am = aj + -1
J:
	if 3 < uint32(v) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	p = a3 | v<<30
	an = am + -1
	if 0 < an {
		v = p
		w = w + -4
		am = an
		goto J
	}
	if p < 0 {
		goto K
	}
	q = p * (1 - ak)
	goto j
e:
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a4, 16800745)
	a = m.M
	goto i
K:
	if uint32(ak) < 2 {
		goto e
	}
	ao = -2147483648
	if p == ao {
		ap = ao
		goto H
	}
	goto e
	goto e
}
func Fn568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, p, b, ah, q, r, s, t, u, v, w, ai, x, y, aj, l int32
	var z, A, B, C, D, E, F, ak, al, G, am, j, d, H, an, n int32
	var I, J, ao, ap, aq, ar, K, as, at, au, f, L, N, g, O, av int32
	var P, aw, Q, ax, R, S, T, ay, az, U, aA, k, e, V, aB, o int32
	var W, X, aC, aD, aE, aF, Y, aG, aH, aI, h, Z, aa, i, ab, aJ int32
	var ac, aK, ad, aL, ae, aM, af, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, c int32
	_, _, _, _, _ = au, aI, aS, aW, a0
	ag = m.G0
	p = 48
	b = ag - p
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(ah+p)))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if r == 0 {
		goto b
	}
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if s != 19620436 {
		c = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
b:
	v = Fn540(m, l0, l1, 8)
	a = m.M
	if v != 19620436 {
		c = v
		goto a
	}
	w = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	x = 52
	y = *(*int32)(unsafe.Add(a, uint32(ai+x)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	l = *(*int32)(unsafe.Add(a, uint32(aj+x)))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = A
	if A != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	if l == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l+36)))
	if B != 0 {
		D = B
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if C == 0 {
		goto e
	}
	D = C
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if F == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F+132)))
	if ak == 0 {
		goto i
	}
	al = 0
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	am = m.G0
	j = am - 16
	m.G0 = j
	d = Fn509(m, l1)
	a = m.M
	if d != 0 {
		goto o
	}
	g = -1
f:
	m.G0 = j + 16
	if g != -1 {
		goto p
	}
	O = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if P == O {
		Q = O
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aw
q:
	if Q != 0 {
		c = al
		goto a
	}
p:
	ax = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	c = ax
a:
	m.G0 = b + 48
	return c
j:
	aX = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn4454(m, aZ, 17024815, b+16)
	a = m.M
	c = aY
	goto a
i:
	aT = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = Fn4454(m, aV, 17024815, b+32)
	a = m.M
	c = aU
	goto a
e:
	ae = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	af = 12
	aN = *(*int32)(unsafe.Add(a, uint32(aM+af)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+af)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16980137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = Fn4454(m, aR, 17025835, b)
	a = m.M
	c = aQ
	goto a
m:
	if y == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if R == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+48)))
	if T == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(T+132)))
	if ay == 0 {
		goto j
	}
	az = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = m.G0
	k = aA - 16
	m.G0 = k
	e = Fn509(m, l0)
	a = m.M
	if e != 0 {
		goto r
	}
	i = -1
g:
	m.G0 = k + 16
	if i != -1 {
		goto s
	}
	ab = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if ac == ab {
		ad = ab
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aK
t:
	if ad != 0 {
		c = az
		goto a
	}
s:
	aL = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	c = aL
	goto a
o:
	H = Fn1792(m, d)
	a = m.M
	if H != -1 {
		f = H
		goto k
	}
	an = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if I == an {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if J == 0 {
		goto c
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = Fn4470(m, J, ap)
	a = m.M
	if aq == ao {
		goto c
	}
	Fn4460(m, n)
	a = m.M
	if G != 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ar&3 == 2 {
		goto v
	}
	K = 2147483647
w:
	f = K
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		g = f
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		g = f
		goto f
	}
	Fn2323(m, d)
	a = m.M
	g = f
	goto f
c:
	f = -1
	goto k
u:
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	au = Fn4459(m, n, G, 16846570, j)
	a = m.M
	goto c
v:
	K = -2147483648
	goto w
r:
	V = Fn1792(m, e)
	a = m.M
	if V != -1 {
		h = V
		goto l
	}
	aB = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if W == aB {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if X == 0 {
		goto d
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = Fn4470(m, X, aD)
	a = m.M
	if aE == aC {
		goto d
	}
	Fn4460(m, o)
	a = m.M
	if U != 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aF&3 == 2 {
		goto y
	}
	Y = 2147483647
z:
	h = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		i = h
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		i = h
		goto g
	}
	Fn2323(m, e)
	a = m.M
	i = h
	goto g
d:
	h = -1
	goto l
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aI = Fn4459(m, o, U, 16846570, k)
	a = m.M
	goto d
y:
	Y = -2147483648
	goto z
}
func Fn578(m *base.Module, l0 int32) int32 {
	a := m.M
	var a6, f, af, ag, ah, a7, ai, a8, k, aj, ak, r, al, E, am, d int32
	var F, an, G, H, ao, ap, aq, I, ar, a9, as, J, K, L, ba, bb int32
	var at, au, N, av, aw, ax, bc, O, l, P, bd, ay, az, s, aA, aB int32
	var i, aC, aD, t, aE, aF, aG, aH, be, u, Q, bf, bg, v, bh, aI int32
	var n, aJ, bi, R, e, bj, w, bk, bl, bm, aK, bn, bo, aL, aM, aN int32
	var bp, aO, bq, aP, br, x, S, bs, bt, y, bu, aQ, o, aR, aS, T int32
	var U, aT, aU, aV, V, aW, bv, aX, W, X, bw, z, Y, bx, by, A int32
	var bz, aY, p, aZ, Z, bA, b, aa, a0, ab, bB, bC, a1, bD, a2, bE int32
	var ac, bF, ad, bG, ae, bH, bI, bJ, bK, B, C, g, D, a3, a4, h int32
	var c int32
	var bL, bM, bN, j, bO float64
	var a5, q int64
	_, _ = bb, bK
	a6 = m.G0
	f = a6 - 32
	m.G0 = f
	if l0 != 0 {
		goto r
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if ah == af {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if a7 != 0 {
		c = af
		goto a
	}
s:
	ai = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	k = Fn3310(m, 16896653)
	a = m.M
	if k == ai {
		goto d
	}
	Fn4458(m, ag, a8, k)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	c = ai
a:
	m.G0 = f + 32
	return c
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 19603868 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al <= 1073741823 {
		goto u
	}
	c = l0
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if E == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(E+72)))
	if am == 0 {
		goto v
	}
	d = m.T0[am].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if d != 0 {
		goto w
	}
	c = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = al + 1
	c = l0
	goto a
j:
	aS = 19603868
	T = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if T != 0 {
		goto x
	}
	U = r
y:
	if U != aS {
		goto z
	}
	X = 1
k:
	if X == 0 {
		goto A
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	bw = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if Y == bw {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11]))) = by + -1
	p = Y
l:
	Fn2386(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = bO
	aZ = p
C:
	c = aZ
	goto a
v:
	bi = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if bi == 0 {
		goto j
	}
	R = 0
	e = Fn509(m, l0)
	a = m.M
	if e == R {
		c = R
		goto a
	}
	bj = m.G0
	w = bj - 16
	m.G0 = w
	if e != 0 {
		goto D
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	j = float64(-1)
c:
	m.G0 = w + 16
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	if base.F64_ne(j, float64(-1)) != 0 {
		goto E
	}
	aN = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if aO == aN {
		aP = aN
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = bq
F:
	if aP != 0 {
		c = R
		goto a
	}
E:
	br = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if S == br {
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))) = bt + -1
	o = S
n:
	Fn2386(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = j
	aR = o
H:
	c = aR
	goto a
w:
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if F == 19603868 {
		c = d
		goto a
	}
	an = 19603868
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if G != 0 {
		goto I
	}
	H = F
J:
	if H != an {
		goto K
	}
	K = 1
o:
	if K != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	L = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = Fn4454(m, ba, 16950921, f)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		c = L
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		c = L
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = L
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	N = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = 16
	ax = f + aw
	bc = m.G0
	O = bc - aw
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ax
	l = Fn3324(m, 16991933, ax)
	a = m.M
	if l != 0 {
		goto M
	}
	t = -1
e:
	m.G0 = O + 16
	if t == 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		c = N
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		c = N
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = N
	goto a
f:
	K = J
	goto o
I:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aq < 1 {
		J = ap
		goto f
	}
	I = G + 16
	ar = aq
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a9 == an {
		goto P
	}
	as = ar + -1
	if as == 0 {
		J = ap
		goto f
	}
	I = I + 4
	ar = as
	goto O
Q:
	J = 0
	goto f
K:
	ao = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if ao != 0 {
		H = ao
		goto J
	}
	goto Q
P:
	K = 1
	goto o
N:
	bL = *(*float64)(unsafe.Add(a, uint32(d+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto p
	}
	Fn2323(m, d)
	a = m.M
p:
	be = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if Q == be {
		goto R
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11]))) = bg + -1
	n = Q
q:
	Fn2386(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = bL
	aJ = n
S:
	c = aJ
	goto a
M:
	P = 0
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	if av != 0 {
		goto T
	}
	ay = bd
U:
	az = 0
	s = Fn3700(m, l, ay, 1, az, az)
	a = m.M
	if s != 0 {
		goto V
	}
	i = -1
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		t = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		t = i
		goto e
	}
	Fn2323(m, l)
	a = m.M
	t = i
	goto e
V:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		i = P
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		i = P
		goto g
	}
	Fn2323(m, s)
	a = m.M
	i = P
	goto g
T:
	ay = av
	goto U
R:
	v = Fn2589(m, 16)
	a = m.M
	if v == 0 {
		bh = Fn4493(m)
		a = m.M
		aJ = bh
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 19603868
	aI = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aI {
		n = v
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aI + 1
	n = v
	goto q
D:
	bk = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&1 == 0 {
		bm = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bm, 16928100)
		a = m.M
		j = float64(-1)
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(aK)) {
		bn = *(*int32)(unsafe.Add(a, uint32(e+12)))
		j = base.F64_convert_i32_s(bn * (1 - aK&3))
		goto c
	}
	bM = Fn1840(m, e, w+8)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if !(a5 < 1025) {
		bo = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, bo, 16799542)
		a = m.M
		j = float64(-1)
		goto c
	}
	bN = Fn9437(m, bM, base.I32_wrap_i64(a5))
	a = m.M
	j = bN
	goto c
G:
	y = Fn2589(m, 16)
	a = m.M
	if y == 0 {
		bu = Fn4493(m)
		a = m.M
		aR = bu
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19603868
	aQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aQ {
		o = y
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aQ + 1
	o = y
	goto n
A:
	Z = 0
	bA = m.G0
	b = bA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+84)))
	if a0&268435456 == Z {
		goto W
	}
	ab = Fn3423(m, l0)
	a = m.M
	if ab == 0 {
		h = Z
		goto b
	}
	bB = Fn3380(m, ab, b+60)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = bB
	C = bC
	g = ab
h:
	D = Fn5794(m, B, C, 16800183, l0, l0, 550)
	a = m.M
	Fn519(m, b+16)
	a = m.M
	if g == 0 {
		h = D
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		h = D
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		h = D
		goto b
	}
	Fn2323(m, g)
	a = m.M
	h = D
b:
	m.G0 = b + 64
	c = h
	goto a
i:
	X = W
	goto k
x:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aV < 1 {
		W = aU
		goto i
	}
	V = T + 16
	aW = aV
X:
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if bv == aS {
		goto Y
	}
	aX = aW + -1
	if aX == 0 {
		W = aU
		goto i
	}
	V = V + 4
	aW = aX
	goto X
Z:
	W = 0
	goto i
z:
	aT = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if aT != 0 {
		U = aT
		goto y
	}
	goto Z
Y:
	X = 1
	goto k
B:
	A = Fn2589(m, 16)
	a = m.M
	if A == 0 {
		bz = Fn4493(m)
		a = m.M
		aZ = bz
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 19603868
	aY = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aY {
		p = A
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aY + 1
	p = A
	goto l
W:
	if a0&134217728 != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
		B = l0 + 16
		C = a1
		g = 0
		goto h
	}
	if aa == 19573120 {
		goto aa
	}
	bD = Fn2866(m, aa, 19573120)
	a = m.M
	if bD == 0 {
		goto ab
	}
aa:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	bE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	B = bE
	C = a2
	g = 0
	goto h
ab:
	ac = 0
	bF = Fn524(m, l0, b+16, ac)
	a = m.M
	if bF != 0 {
		goto ac
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = Fn770(m, bG, ad)
	a = m.M
	if ae == 0 {
		Fn519(m, b+16)
		a = m.M
		h = ac
		goto b
	}
	B = ae + 16
	C = ad
	g = ae
	goto h
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = Fn4454(m, bJ, 17024053, b)
	a = m.M
	h = ac
	goto b
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, z, I, h, i, f, l, J, K, L, n, an, N, O, P, c int32
	var o, p, q, Q, A, R, S, j, r, k, g, T, U, V, s, ao int32
	var W, X, Y, t, u, d, v, Z, ap, e, aa, B, C, D, E, ab int32
	var ac, ad, ae, af, w, aq, ag, ah, ai, ar, x, as, aj, ak, y, al int32
	var F, G, at, am int32
	var b int64
	_, _, _ = an, ao, ap
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	z = 1
	I = z
	h = H
	i = z
	f = z
	l = H
d:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0+I))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(l0+h+l))))
	if J < K {
		goto e
	}
	if J == K {
		goto f
	}
	L = 1
	c = i
	o = i + L
	p = L
	q = 0
a:
	Q = o + q
	if Q < l1 {
		I = Q
		h = c
		i = o
		f = p
		l = q
		goto d
	}
	A = 1
	R = 0
	S = A
	j = A
	r = R
	k = R
	g = A
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0+k+r))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0+S))))
	if U <= T {
		goto h
	}
	V = j + r + 1
	t = V
	u = 0
	d = k
	v = V - k
b:
	Z = t + u
	if Z < l1 {
		S = Z
		j = t
		r = u
		k = d
		g = v
		goto g
	}
	ap = base.B2i32(d < c)
	if d < c {
		goto i
	}
	e = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = e
	aa = l2 + 12
	if d < c {
		goto k
	}
	B = v
l:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	C = 0
	if e == C {
		w = C
		goto c
	}
	D = l0
	E = l0 + B
	ab = e
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != ad {
		goto n
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		D = D + ae
		E = E + ae
		ab = af
		goto m
	}
	w = C
c:
	aq = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = aq
	if w == 0 {
		goto o
	}
	ag = l1 - e
	if ag < e {
		goto p
	}
	ah = ag
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ah + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	ai = l1 + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai))))
	x = 0
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l0+-2+x))))
	if (as^ar)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1 - x
t:
	ak = 255
	if uint32(l1) < uint32(ak) {
		goto u
	}
	y = ak
v:
	b = base.I64_extend_i32_u(y) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	al = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(al))) = b
	F = l1 - y
	G = y + -1
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+at&63))) = uint8(G)
	am = F + 1
	if am < l1 {
		F = am
		G = G + -1
		goto w
	}
	return
e:
	P = i + l + 1
	c = h
	o = P
	p = P - h
	q = 0
	goto a
f:
	n = l + 1
	an = base.B2i32(n == f)
	if n == f {
		goto x
	}
	N = n
y:
	if n == f {
		goto z
	}
	O = 0
A:
	c = h
	o = O + i
	p = f
	q = N
	goto a
x:
	N = 0
	goto y
z:
	O = f
	goto A
h:
	if U != T {
		goto B
	}
	s = r + 1
	ao = base.B2i32(s == g)
	if s == g {
		goto C
	}
	W = s
D:
	if s == g {
		goto E
	}
	X = 0
F:
	t = X + j
	u = W
	d = k
	v = g
	goto b
B:
	Y = 1
	t = j + Y
	u = 0
	d = j
	v = Y
	goto b
C:
	W = 0
	goto D
E:
	X = g
	goto F
i:
	e = c
	goto j
k:
	B = p
	goto l
n:
	w = ac - ad
	goto c
p:
	ah = e
	goto q
s:
	aj = x + -1
	if 0 < ai+aj {
		x = aj
		goto r
	}
	goto t
u:
	y = l1
	goto v
}
func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, c, ag, r, ah, s, ai, t, aj, u, ak, al, am, an, v, ao int32
	var ap, aq, w, g, l, ar, x, y, h, z, A, i, B, C, D, E int32
	var as, F, at, G, j, H, I, d, J, au, K, av, L, k, N, O int32
	var e, P, aw, ax, ay, n, o, p, q, Q, R, S, T, U, f, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, b int32
	_ = ay
	af = m.G0
	c = af - 96
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(ag+80)))
	if r != 0 {
		goto i
	}
	s = 0
j:
	if s == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = *(*int32)(unsafe.Add(a, uint32(ai+80)))
	if t != 0 {
		goto l
	}
	u = 0
m:
	if u != 0 {
		goto n
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&16 != 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&16 == 0 {
		goto b
	}
o:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 0 {
		goto p
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 96
	return b
n:
	E = 0
	as = Fn524(m, l0, c+52, E)
	a = m.M
	if as == E {
		goto q
	}
	F = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	G = at + 88
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if j == F {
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
	b = 19620436
	goto a
i:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	s = base.B2i32(ah != 0)
	goto j
l:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	u = base.B2i32(aj != 0)
	goto m
b:
	b = 19620436
	goto a
r:
	if l2&-2 != 2 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[15])))
	if ap == 0 {
		goto b
	}
	aq = 0
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	g = Fn3310(m, 16878275)
	a = m.M
	if g != 0 {
		goto s
	}
	D = -1
t:
	if D != 0 {
		b = aq
		goto a
	}
	goto b
p:
	ao = *(*int32)(unsafe.Add(a, uint32(v+8)))
	goto r
s:
	l = 0
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	if w != 0 {
		goto u
	}
	x = ar
v:
	y = 0
	h = Fn3700(m, g, x, 1, y, y)
	a = m.M
	if h != 0 {
		goto w
	}
	i = -1
d:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	D = i
	goto t
w:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		i = l
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		i = l
		goto d
	}
	Fn2323(m, h)
	a = m.M
	i = l
	goto d
u:
	x = w
	goto v
q:
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	J = 0
	au = Fn524(m, l1, c+8, J)
	a = m.M
	if au == J {
		goto x
	}
	K = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	L = av + 88
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if k == K {
		goto e
	}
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
	Fn519(m, c+52)
	a = m.M
	b = 19620436
	goto a
x:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l2&-2 != 2 {
		goto g
	}
	if d == e {
		goto g
	}
	Fn519(m, c+52)
	a = m.M
	Fn519(m, c+8)
	a = m.M
	if l2 == 3 {
		goto y
	}
	P = 19571624
z:
	b = P
	goto a
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = base.B2i32(d < e)
	if d < e {
		goto A
	}
	n = e
B:
	o = 0
	if n == o {
		f = o
		goto h
	}
	p = aw
	q = ax
	Q = n
C:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R != S {
		goto D
	}
	T = 1
	U = Q + -1
	if U != 0 {
		p = p + T
		q = q + T
		Q = U
		goto C
	}
	f = o
h:
	Fn519(m, c+52)
	a = m.M
	Fn519(m, c+8)
	a = m.M
	if f == 0 {
		goto E
	}
	switch l2 {
	default:
	case 1:
		goto F
	case 2:
		b = 19571624
		goto a
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	}
	if f < 0 {
		goto J
	}
	V = 19571624
K:
	b = V
	goto a
y:
	P = 19571608
	goto z
A:
	n = d
	goto B
D:
	f = R - S
	goto h
E:
	switch l2 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	}
	if d < e {
		goto Q
	}
	ab = 19571624
R:
	b = ab
	goto a
I:
	if -1 < f {
		goto S
	}
	Y = 19571624
T:
	b = Y
	goto a
F:
	if f < 1 {
		goto U
	}
	X = 19571624
V:
	b = X
	goto a
H:
	if 0 < f {
		goto W
	}
	W = 19571624
X:
	b = W
	goto a
G:
	b = 19571608
	goto a
J:
	V = 19571608
	goto K
W:
	W = 19571608
	goto X
U:
	X = 19571608
	goto V
S:
	Y = 19571608
	goto T
P:
	if d < e {
		goto Y
	}
	ae = 19571608
Z:
	b = ae
	goto a
L:
	if e < d {
		goto aa
	}
	ad = 19571608
ab:
	b = ad
	goto a
O:
	if e < d {
		goto ac
	}
	ac = 19571624
ad:
	b = ac
	goto a
N:
	if d != e {
		goto ae
	}
	aa = 19571624
af:
	b = aa
	goto a
M:
	if d != e {
		goto ag
	}
	Z = 19571608
ah:
	b = Z
	goto a
ag:
	Z = 19571624
	goto ah
ae:
	aa = 19571608
	goto af
Q:
	ab = 19571608
	goto R
ac:
	ac = 19571608
	goto ad
aa:
	ad = 19571624
	goto ab
Y:
	ae = 19571624
	goto Z
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, r, ar, n, s, j, C, D, E, F, G, as, H, I, J, k int32
	var t, K, o, p, at, au, L, f, N, O, P, Q, u, R, av, S int32
	var aw, c, T, d, l, v, U, ax, V, W, X, w, ay, Y, q, Z int32
	var aa, x, e, az, b, aA, aB, aC, aD, g, ab, aE, ac, ad, ae, h int32
	var af, ag, ah, y, ai, aF, aj, aG, aH, ak, aI, al, z, aJ, aK, A int32
	var am, an, B, ao, ap, i int32
	aq = m.G0
	r = aq - 16
	m.G0 = r
	if l3 == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = ar
f:
	j = 0
	C = Fn4625(m, l1, l2, j, l3, 19574096, j, 1, j, j, r+12)
	a = m.M
	if C == j {
		i = j
		goto a
	}
	D = C
	E = s
k:
	F = 0
	if l2 == F-E {
		I = F
		goto l
	}
	G = 0
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	H = Fn2345(m, as)
	a = m.M
	if H < G {
		i = G
		goto a
	}
	I = H
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = 0
	K = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if p == K {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18]))) = au + -1
	Fn2386(m, p)
	a = m.M
	f = p
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	u = f + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	R = f + -4
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | av&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = t
	*(*int32)(unsafe.Add(a, uint32(f+8))) = t
	S = N + 3824
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	c = f
o:
	if c == 0 {
		i = t
		goto a
	}
	T = 0
	d = T
p:
	if d < k {
		goto q
	}
	i = c
a:
	m.G0 = r + 16
	return i
j:
	n = 0
	if l1 == n {
		s = n
		goto f
	}
	if uint32(l2) < 2 {
		D = l1
		E = n
		goto k
	}
	s = n
	goto f
r:
	c = K
	goto o
m:
	L = Fn4588(m, 19608672)
	a = m.M
	if L == 0 {
		goto r
	}
	f = L
	goto n
s:
	B = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		i = B
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		i = B
		goto a
	}
	Fn2323(m, c)
	a = m.M
	i = B
	goto a
q:
	l = 0
	v = J
t:
	U = v + d
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch ax + -10 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
	V = 1
	W = l + V
	if T-k+d+W != 0 {
		l = W
		v = v + V
		goto t
	}
	aa = k
	x = k
w:
	e = x - d
	if -1 < e {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, az, 16883941)
	a = m.M
b:
	goto s
c:
	if I != 0 {
		goto y
	}
	Z = d + l
z:
	aa = q
	x = Z
	goto w
u:
	q = d + l + 1
	goto c
v:
	X = d + l
	w = X + 1
	if k <= w {
		q = w
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	if ay == 10 {
		goto A
	}
	Y = w
B:
	q = Y
	goto c
A:
	Y = X + 2
	goto B
y:
	Z = q
	goto z
x:
	b = Fn2328(m, 19573120)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < e {
		goto C
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aB, 16883995)
	a = m.M
	h = aA
d:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if h != 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
C:
	if e == 0 {
		h = 19690960
		goto d
	}
	if !(uint32(e) < 2147483631) {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, aD, 16905618)
		a = m.M
		h = aC
		goto d
	}
	g = Fn2589(m, e+17)
	a = m.M
	if g == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ab + 1
F:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e+16))) = uint8(aE)
	ad = g
G:
	ae = ad
H:
	h = ae
	goto d
E:
	ac = Fn4493(m)
	a = m.M
	if ac != 0 {
		ad = ac
		goto G
	}
	ae = 0
	goto H
D:
	ah = 16
	y = h + ah
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	*(*int32)(unsafe.Add(a, uint32(b+ah))) = y
	ai = 8
	aF = *(*int32)(unsafe.Add(a, uint32(h+ai)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+ai))) = e
	aj = J + d
	if aj == 0 {
		goto e
	}
	if x == d {
		goto e
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, y, aj, e)
e:
	if b == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	if aH&33554432 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 1
I:
	aI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	al = c + 8
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	if aI <= z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = z + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aJ+z<<2))) = b
	A = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	if A == 0 {
		d = aa
		goto p
	}
	goto b
g:
	Fn4503(m, 16937432, 569)
	a = m.M
	A = -1
	goto h
J:
	aK = Fn1700(m, c, b)
	a = m.M
	A = aK
	goto h
}
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, z, I, h, i, f, l, J, K, L, n, an, N, O, P, c int32
	var o, p, q, Q, A, R, S, j, r, k, g, T, U, V, s, ao int32
	var W, X, Y, t, u, d, v, Z, ap, e, aa, B, C, D, E, ab int32
	var ac, ad, ae, af, w, aq, ag, ah, ai, ar, x, as, aj, ak, y, al int32
	var F, G, at, am int32
	var b int64
	_, _, _ = an, ao, ap
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	z = 1
	I = z
	h = H
	i = z
	f = z
	l = H
d:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0+I))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(l0+h+l))))
	if J < K {
		goto e
	}
	if J == K {
		goto f
	}
	L = 1
	c = i
	o = i + L
	p = L
	q = 0
a:
	Q = o + q
	if Q < l1 {
		I = Q
		h = c
		i = o
		f = p
		l = q
		goto d
	}
	A = 1
	R = 0
	S = A
	j = A
	r = R
	k = R
	g = A
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0+k+r))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0+S))))
	if U <= T {
		goto h
	}
	V = j + r + 1
	t = V
	u = 0
	d = k
	v = V - k
b:
	Z = t + u
	if Z < l1 {
		S = Z
		j = t
		r = u
		k = d
		g = v
		goto g
	}
	ap = base.B2i32(d < c)
	if d < c {
		goto i
	}
	e = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = e
	aa = l2 + 12
	if d < c {
		goto k
	}
	B = v
l:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	C = 0
	if e == C {
		w = C
		goto c
	}
	D = l0
	E = l0 + B
	ab = e
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != ad {
		goto n
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		D = D + ae
		E = E + ae
		ab = af
		goto m
	}
	w = C
c:
	aq = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = aq
	if w == 0 {
		goto o
	}
	ag = l1 - e
	if ag < e {
		goto p
	}
	ah = ag
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ah + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	ai = l1 + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai))))
	x = 0
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l0+-2+x))))
	if (as^ar)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1 - x
t:
	ak = 255
	if uint32(l1) < uint32(ak) {
		goto u
	}
	y = ak
v:
	b = base.I64_extend_i32_u(y) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	al = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(al))) = b
	F = l1 - y
	G = y + -1
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+at&63))) = uint8(G)
	am = F + 1
	if am < l1 {
		F = am
		G = G + -1
		goto w
	}
	return
e:
	P = i + l + 1
	c = h
	o = P
	p = P - h
	q = 0
	goto a
f:
	n = l + 1
	an = base.B2i32(n == f)
	if n == f {
		goto x
	}
	N = n
y:
	if n == f {
		goto z
	}
	O = 0
A:
	c = h
	o = O + i
	p = f
	q = N
	goto a
x:
	N = 0
	goto y
z:
	O = f
	goto A
h:
	if U != T {
		goto B
	}
	s = r + 1
	ao = base.B2i32(s == g)
	if s == g {
		goto C
	}
	W = s
D:
	if s == g {
		goto E
	}
	X = 0
F:
	t = X + j
	u = W
	d = k
	v = g
	goto b
B:
	Y = 1
	t = j + Y
	u = 0
	d = j
	v = Y
	goto b
C:
	W = 0
	goto D
E:
	X = g
	goto F
i:
	e = c
	goto j
k:
	B = p
	goto l
n:
	w = ac - ad
	goto c
p:
	ah = e
	goto q
s:
	aj = x + -1
	if 0 < ai+aj {
		x = aj
		goto r
	}
	goto t
u:
	y = l1
	goto v
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, o, y, r, s, i, z, j, A, t, B, C, D, k, d, l int32
	var p, E, u, F, G, v, e, n, H, U, V, W, f, X, I, J int32
	var Y, Z, c, K, L, aa, q, ab, N, O, w, P, b, g, ac, ad int32
	var ae, af, ag, ah, ai, Q, aj, ak, al, h, R, S, am, an, ao, x int32
	_, _ = ah, ao
	T = m.G0
	o = T - 16
	m.G0 = o
	if 1 <= l1 {
		goto g
	}
	e = 3
	n = 39
d:
	if e != 0 {
		goto h
	}
	c = 19697544
b:
	if c != 0 {
		goto i
	}
	x = 0
e:
	m.G0 = o + 16
	return x
f:
	*(*int32)(unsafe.Add(a, uint32(o))) = l3
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = Fn4454(m, an, 16836076, o)
	a = m.M
	x = am
	goto e
g:
	y = 0
	r = 3
	s = l0
	i = y
	z = l1
	j = y
j:
	A = 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch t + -9 {
	case 0, 1, 4:
		k = i
		d = j
		l = A
		goto c
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29:
		goto k
	case 25:
		goto l
	case 30:
		goto m
	default:
	}
	if t == 92 {
		k = i
		d = j
		l = A
		goto c
	}
k:
	if uint32((t+-127)&255) < 161 {
		goto n
	}
	B = 1
o:
	k = i
	d = j
	l = B
c:
	if l^2147483647 < r {
		goto f
	}
	p = l + r
	E = z + -1
	if E != 0 {
		r = p
		s = s + 1
		i = k
		z = E
		j = d
		goto j
	}
	u = 0
	F = base.B2i32(d != u)
	G = base.B2i32(l2 != u) & F & base.B2i32(k == u)
	if G != 0 {
		goto p
	}
	v = 39
q:
	if F == G {
		e = p
		n = v
		goto d
	}
	if d^2147483647 < p {
		goto f
	}
	e = p + d
	n = v
	goto d
l:
	D = 1
	k = i + D
	d = j
	l = D
	goto c
m:
	C = 1
	k = i
	d = j + C
	l = C
	goto c
n:
	B = 4
	goto o
p:
	v = 34
	goto q
i:
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if K&32 == 0 {
		goto r
	}
	if K&64 != 0 {
		goto s
	}
	L = 28
t:
	q = c + L
u:
	ab = 98
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ab)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(q+N))) = uint8(n)
	O = q + 2
	if l1 < N {
		S = O
		goto v
	}
	w = l0
	P = l1
	b = O
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if g == n {
		goto x
	}
	if g != 92 {
		goto y
	}
x:
	ac = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(g)
	h = b + 2
a:
	R = P + -1
	if R != 0 {
		w = w + 1
		P = R
		b = h
		goto w
	}
	S = h
v:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(n)
	x = c
	goto e
h:
	H = 1
	if !(-1 < e) {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, V, 16782917)
		a = m.M
		c = U
		goto b
	}
	if !(uint32(e) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(H))%32)))) {
		W = Fn4493(m)
		a = m.M
		c = W
		goto b
	}
	f = Fn2589(m, 20+H*(e+1))
	a = m.M
	if f == 0 {
		X = Fn4493(m)
		a = m.M
		c = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19646544
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = I + 1
z:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	J = f + 16
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = Y&-256 | 4 | 64 | 32
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+20+e))) = uint8(Z)
	c = f
	goto b
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	q = aa
	goto u
s:
	L = 20
	goto t
y:
	switch g + -9 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	case 4:
		goto C
	}
	if 160 < uint32((g+-127)&255) {
		goto D
	}
	ag = 30812
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ag)
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(g)>>(uint(Q)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, _consts[21]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+g&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(al)
	h = b + Q
	goto a
C:
	af = 29276
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	h = b + 2
	goto a
B:
	ae = 28252
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ae)
	h = b + 2
	goto a
A:
	ad = 29788
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ad)
	h = b + 2
	goto a
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	h = b + 1
	goto a
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, z, I, h, i, f, l, J, K, L, n, an, N, O, P, c int32
	var o, p, q, Q, A, R, S, j, r, k, g, T, U, V, s, ao int32
	var W, X, Y, t, u, d, v, Z, ap, e, aa, B, C, D, E, ab int32
	var ac, ad, ae, af, w, aq, ag, ah, ai, ar, x, as, aj, ak, y, al int32
	var F, G, at, am int32
	var b int64
	_, _, _ = an, ao, ap
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	z = 1
	I = z
	h = H
	i = z
	f = z
	l = H
d:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0+I))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(l0+h+l))))
	if J < K {
		goto e
	}
	if J == K {
		goto f
	}
	L = 1
	c = i
	o = i + L
	p = L
	q = 0
a:
	Q = o + q
	if Q < l1 {
		I = Q
		h = c
		i = o
		f = p
		l = q
		goto d
	}
	A = 1
	R = 0
	S = A
	j = A
	r = R
	k = R
	g = A
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0+k+r))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0+S))))
	if U <= T {
		goto h
	}
	V = j + r + 1
	t = V
	u = 0
	d = k
	v = V - k
b:
	Z = t + u
	if Z < l1 {
		S = Z
		j = t
		r = u
		k = d
		g = v
		goto g
	}
	ap = base.B2i32(d < c)
	if d < c {
		goto i
	}
	e = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = e
	aa = l2 + 12
	if d < c {
		goto k
	}
	B = v
l:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	C = 0
	if e == C {
		w = C
		goto c
	}
	D = l0
	E = l0 + B
	ab = e
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != ad {
		goto n
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		D = D + ae
		E = E + ae
		ab = af
		goto m
	}
	w = C
c:
	aq = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = aq
	if w == 0 {
		goto o
	}
	ag = l1 - e
	if ag < e {
		goto p
	}
	ah = ag
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ah + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	ai = l1 + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai))))
	x = 0
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l0+-2+x))))
	if (as^ar)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1 - x
t:
	ak = 255
	if uint32(l1) < uint32(ak) {
		goto u
	}
	y = ak
v:
	b = base.I64_extend_i32_u(y) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	al = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(al))) = b
	F = l1 - y
	G = y + -1
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+at&63))) = uint8(G)
	am = F + 1
	if am < l1 {
		F = am
		G = G + -1
		goto w
	}
	return
e:
	P = i + l + 1
	c = h
	o = P
	p = P - h
	q = 0
	goto a
f:
	n = l + 1
	an = base.B2i32(n == f)
	if n == f {
		goto x
	}
	N = n
y:
	if n == f {
		goto z
	}
	O = 0
A:
	c = h
	o = O + i
	p = f
	q = N
	goto a
x:
	N = 0
	goto y
z:
	O = f
	goto A
h:
	if U != T {
		goto B
	}
	s = r + 1
	ao = base.B2i32(s == g)
	if s == g {
		goto C
	}
	W = s
D:
	if s == g {
		goto E
	}
	X = 0
F:
	t = X + j
	u = W
	d = k
	v = g
	goto b
B:
	Y = 1
	t = j + Y
	u = 0
	d = j
	v = Y
	goto b
C:
	W = 0
	goto D
E:
	X = g
	goto F
i:
	e = c
	goto j
k:
	B = p
	goto l
n:
	w = ac - ad
	goto c
p:
	ah = e
	goto q
s:
	aj = x + -1
	if 0 < ai+aj {
		x = aj
		goto r
	}
	goto t
u:
	y = l1
	goto v
}
func Fn1311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, V, W, X, j, x, Y, Z, aa, ab, ac, k, y, l, z int32
	var A, B, t, g, C, ad, n, D, ae, af, ag, ah, ai, aj, E, o int32
	var ak, al, F, am, p, c, an, ao, ap, aq, ar, e, G, as, H, h int32
	var u, f, at, I, q, v, J, K, L, N, r, au, O, P, av, aw int32
	var Q, s, w, R, i, S, T, d int32
	_ = ac
	U = m.G0
	b = U - 96
	m.G0 = b
	if l2 == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	X = m.G0
	j = X - 16
	m.G0 = j
	x = 1
	if l2 == 0 {
		k = x
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Y == 19611248 {
		goto j
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	k = 0
c:
	m.G0 = j + 16
	if k != 0 {
		goto h
	}
	d = -1
a:
	m.G0 = b + 96
	return d
h:
	y = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
k:
	*(*int32)(unsafe.Add(a, uint32(y))) = l1
	if l == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	g = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	C = 16
	*(*int32)(unsafe.Add(a, uint32(b+C))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 76
	ad = m.G0
	n = ad - C
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	D = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&D != 0 {
		goto l
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ah, 16900702)
	a = m.M
	E = ag
m:
	m.G0 = n + 16
	if E == 0 {
		d = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(o+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&8 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
i:
	I = l0 + 36
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
o:
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	if q == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	if L != 0 {
		goto e
	}
	Fn2323(m, q)
	a = m.M
e:
	N = l0 + 40
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	if r == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		goto f
	}
	Fn2323(m, r)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = aw
	Q = l0 + 52
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
p:
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	i = 0
	if s == i {
		d = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		d = i
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	if T != 0 {
		d = i
		goto a
	}
	Fn2323(m, s)
	a = m.M
	d = i
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Z == 0 {
		k = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn4454(m, ab, 16804505, j)
	a = m.M
	k = aa
	goto c
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = Fn4600(m, l1, l1+16, ai, 16946333, n+12, 0)
	a = m.M
	E = aj
	goto m
n:
	am = Fn524(m, o, b+32, 0)
	a = m.M
	if am != 0 {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if -1 < c {
		goto q
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ao, 16883995)
	a = m.M
	f = an
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	Fn519(m, b+32)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		d = g
		goto a
	}
	goto i
q:
	if p == 0 {
		goto r
	}
	if c == 1 {
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
		f = ap*24 + 19690980
		goto b
	}
r:
	if c == 0 {
		f = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ar, 16905618)
		a = m.M
		f = aq
		goto b
	}
	e = Fn2589(m, c+17)
	a = m.M
	if e == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = G + 1
t:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+16))) = uint8(as)
	h = e
u:
	if p == 0 {
		u = h
		goto g
	}
	if c == 0 {
		u = h
		goto g
	}
	base.MemoryCopy(m, h+16, p, c)
	f = h
	goto b
g:
	f = u
	goto b
s:
	H = Fn4493(m)
	a = m.M
	if H != 0 {
		h = H
		goto u
	}
	u = 0
	goto g
}
func Fn1390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, k, D, E, c, l, n, o, p, q, F, G, H, I, J int32
	var K, r, s, e, t, f, u, g, h, i, L, N, O, P, v, w int32
	var x, y, z, A, j, B, d int32
	_ = P
	C = m.G0
	b = C - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if l2 != 19619644 {
		goto l
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = k
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
m:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
e:
	if c == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if -1 < q {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+87))))
	if F&64 == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4475(m, G, b+12, b+8, b+4)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = I
	h = J
	i = H
h:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4452(m, L, h, g, i)
	a = m.M
	d = 0
a:
	m.G0 = b + 16
	return d
l:
	if l2 == 0 {
		c = 0
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if D == 19851308 {
		c = l2
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, E, 16796960)
	a = m.M
	d = -1
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if w != 0 {
		goto j
	}
	Fn2323(m, l0)
	a = m.M
j:
	if l1 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto b
	}
	Fn2323(m, l1)
	a = m.M
b:
	z = -1
	if c == 0 {
		d = z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = z
		goto a
	}
	j = -1
	B = A + j
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		d = j
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = j
	goto a
n:
	N = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = Fn4454(m, O, 16833194, b)
	a = m.M
	goto i
g:
	if q&1073741824 == 0 {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	if l1 != 19619644 {
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, K, 16888033)
		a = m.M
		goto i
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if s != 0 {
		goto c
	}
	Fn2323(m, l1)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if c != 0 {
		g = l0
		h = e
		i = c
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	g = l0
	h = e
	i = f
	goto h
}
func Fn1455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, d, v, I, w, x, J, K, L, y, N, ax, O, z, A, ay int32
	var az, P, aA, p, aB, aC, aD, aE, aF, Q, k, R, aG, S, T, aH int32
	var aI, B, aJ, q, aK, aL, aM, U, aN, aO, l, V, C, aP, W, D int32
	var X, Y, r, aQ, s, aR, aS, aT, aU, aV, aW, E, t, n, Z, aa int32
	var F, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an, h int32
	var ao, i int32
	var b, aX, ap, aY, aZ, o, a0, aq, u, g, ar, as, a1, a2, G, a3 float64
	var e, f float64
	var H, at, j, au, av int64
	_, _ = aE, a0
	aw = m.G0
	d = aw - 16
	m.G0 = d
	b = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 19603868 {
		goto o
	}
	I = 19603868
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto p
	}
	x = v
q:
	if x != I {
		goto r
	}
	A = 1
k:
	if A == 0 {
		goto s
	}
o:
	aX = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	e = b
	f = aX
a:
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	default:
		h = 0
	}
b:
	if h != 0 {
		goto z
	}
	ao = 19571624
A:
	i = ao
c:
	m.G0 = d + 16
	return i
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	P = az & 16777216
	if uint64(base.I64_reinterpret_f64(b)<<1) < 18437736874454810624 {
		goto B
	}
	if P != 0 {
		e = b
		f = float64(0)
		goto a
	}
	i = 19620436
	goto c
f:
	A = z
	goto k
p:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if L < 1 {
		z = K
		goto f
	}
	y = w + 16
	N = L
C:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if ax == I {
		goto D
	}
	O = N + -1
	if O == 0 {
		z = K
		goto f
	}
	y = y + 4
	N = O
	goto C
E:
	z = 0
	goto f
r:
	J = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if J != 0 {
		x = J
		goto q
	}
	goto E
D:
	A = 1
	goto k
B:
	if P == 0 {
		i = 19620436
		goto c
	}
	aA = m.G0
	p = aA - 16
	m.G0 = p
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = l1
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = Fn4454(m, aD, 16954299, p)
	a = m.M
G:
	m.G0 = p + 16
	if base.F64_lt(b, float64(0)) != 0 {
		goto H
	}
	Q = 1
I:
	if base.F64_eq(b, float64(0)) != 0 {
		goto J
	}
	k = Q
K:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == R {
		goto L
	}
	e = base.F64_convert_i32_s(k)
	f = base.F64_convert_i32_s(R)
	goto a
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 1 - aF&3
	goto G
L:
	aG = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	S = int32(uint32(aG) >> 3)
	if S != 0 {
		goto M
	}
	H = 0
N:
	if H < 1025 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = base.F64_convert_i32_s(aI)
	e = base.F64_convert_i32_s(k)
	f = base.F64_add(ap, ap)
	goto a
H:
	Q = -1
	goto I
J:
	k = 0
	goto K
O:
	B = base.I32_wrap_i64(H)
	if 48 < B {
		goto P
	}
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	if l1 != 0 {
		goto Q
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	o = float64(-1)
e:
	m.G0 = q + 16
	e = b
	f = o
	goto a
M:
	T = S + -1
	aH = *(*int32)(unsafe.Add(a, uint32(l1+T<<2+12)))
	H = base.I64_extend_i32_u(T)*30 + base.I64_extend_i32_u(32-base.I32_clz(aH))
	goto N
P:
	l = d + 8
	V = 2047
	C = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>52)) & V
	if C == V {
		goto l
	}
	if C != 0 {
		goto R
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B <= W {
		goto T
	}
	e = float64(0)
	f = b
	goto a
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+87))))
	if aL&1 == 0 {
		aM = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, aM, 16928100)
		a = m.M
		o = float64(-1)
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(U)) {
		aN = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		o = base.F64_convert_i32_s(aN * (1 - U&3))
		goto e
	}
	aY = Fn1840(m, l1, q+8)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if !(at < 1025) {
		aO = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, aO, 16799542)
		a = m.M
		o = float64(-1)
		goto e
	}
	aZ = Fn9437(m, aY, base.I32_wrap_i64(at))
	a = m.M
	o = aZ
	goto e
l:
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(l))) = C + -1022
	goto l
S:
	a0 = Fn9435(m, base.F64_mul(b, float64(1.8446744073709552e+19)), l)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aP + -64
	goto m
T:
	if !(uint32(W) <= uint32(B)) {
		e = b
		f = float64(0)
		goto a
	}
	j = base.I64_reinterpret_f64(b)
	D = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	X = D + -1023
	if uint32(D) < 1075 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(d))) = b
	if j&4503599627370495 == 0 {
		goto V
	}
	if X == 1024 {
		aq = b
		goto n
	}
V:
	u = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
g:
	g = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(u, float64(0)) != 0 {
		r = l2
		goto h
	}
	switch l2 {
	case 0, 1:
		goto W
	case 2:
		i = 19571624
		goto c
	case 3:
		goto X
	case 4, 5:
		goto Y
	default:
		r = l2
	}
h:
	aQ = m.G0
	s = aQ - 16
	m.G0 = s
	ar = base.F64_abs(g)
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto Z
	}
	aR = Fn1784(m, base.I32_trunc_sat_f64_s(g))
	a = m.M
	c = aR
d:
	m.G0 = s + 16
	if c != 0 {
		goto aa
	}
	af = 0
	if c == af {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	i = af
	goto c
n:
	u = aq
	goto g
U:
	if !(1022 < uint32(D)) {
		*(*int64)(unsafe.Add(a, uint32(d))) = j & int64(-9223372036854775807-1)
		u = b
		goto g
	}
	au = base.I64_extend_i32_u(X)
	if j<<(uint(au)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(d))) = b
		u = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
		goto g
	}
	av = int64(-4503599627370496) >> (uint(au) % 64) & j
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	aq = base.F64_sub(b, base.F64_reinterpret_i64(av))
	goto n
X:
	i = 19571608
	goto c
Y:
	if 0 < k {
		goto ab
	}
	Y = 4
ac:
	r = Y
	goto h
W:
	r = base.F64_le(b, float64(0))
	goto h
ab:
	Y = 5
	goto ac
aa:
	ai = 0
	aj = Fn2344(m, c, l1, r)
	a = m.M
	if aj < ai {
		al = ai
		goto ad
	}
	if aj != 0 {
		goto ae
	}
	ak = 19571624
af:
	al = ak
ad:
	if c == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	i = al
	goto c
Z:
	if base.F64_ne(ar, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, aT, 16845627)
		a = m.M
		c = aS
		goto d
	}
	if base.F64_eq(g, g) == 0 {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, aV, 16845668)
		a = m.M
		c = aU
		goto d
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto ag
	}
	as = g
ah:
	a1 = Fn9435(m, as, s+12)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	E = aW + -1
	t = base.I32_div_s(E, int32(30))
	n = Fn1781(m, t+1)
	a = m.M
	if n != 0 {
		goto ai
	}
	c = 0
	goto d
ag:
	as = base.F64_neg(g)
	goto ah
ai:
	if E < -29 {
		goto aj
	}
	Z = 2
	a2 = Fn9437(m, a1, E-t*30+1)
	a = m.M
	G = a2
	aa = t + Z
	F = t<<(uint(Z)%32) + n + 12
ak:
	ab = base.I32_trunc_sat_f64_u(G)
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	a3 = Fn9437(m, base.F64_sub(G, base.F64_convert_i32_u(ab)), 30)
	a = m.M
	ac = aa + -1
	if 1 < ac {
		G = a3
		aa = ac
		F = F + -4
		goto ak
	}
aj:
	if base.F64_lt(g, float64(0)) == 0 {
		c = n
		goto d
	}
	ad = n + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2 - ae&3 | ae&-8
	c = n
	goto d
ae:
	ak = 19571608
	goto af
x:
	h = base.F64_gt(e, f)
	goto b
t:
	h = base.F64_lt(e, f)
	goto b
y:
	h = base.F64_ge(e, f)
	goto b
u:
	h = base.F64_le(e, f)
	goto b
w:
	h = base.F64_ne(e, f)
	goto b
v:
	h = base.F64_eq(e, f)
	goto b
z:
	ao = 19571608
	goto A
}
func Fn1479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, Z, u, v, aa, ab, ac, w, ad, aZ, ae, x, y, a0, a1, a2 int32
	var j, a3, a4, a5, af, a6, a7, ag, a8, ah, a9, ai, aj, z, ak, A int32
	var B, al, am, an, C, ao, ba, ap, D, E, bb, bc, bd, k, be, bf int32
	var bg, aq, bh, bi, ar, bj, as, bk, at, au, bl, bm, av, F, aw, ax int32
	var ay, az, G, l, aA, aB, aC, H, n, aD, aE, I, aF, aG, o, bn int32
	var p, J, bo, bp, q, bq, br, aH, h, K int32
	var bs, bt, bu, e, b, bv, bw, bx, f, L, c, aI, aJ, d, N, aK float64
	var aL, r, O, P float64
	var aM, aN, i, Q, g, aO, aP, aQ, aR, R, aS, aT, aU, S, T, U int64
	var aV, aW, V, W, s, X, aX, Y, aY int64
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19603868 {
		goto q
	}
	Z = 19603868
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto r
	}
	v = t
s:
	if v != Z {
		goto t
	}
	y = 1
g:
	if y == 0 {
		goto u
	}
q:
	bs = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	b = bs
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 19603868 {
		goto v
	}
	ak = 19603868
	A = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if A != 0 {
		goto w
	}
	B = z
x:
	if B != ak {
		goto y
	}
	E = 1
i:
	if E == 0 {
		goto z
	}
v:
	bv = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	L = bv
A:
	if base.F64_ne(L, float64(0)) != 0 {
		c = L
		goto j
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bm, 16851257)
	a = m.M
	return bl
d:
	return K
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&1 == 0 {
		goto B
	}
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	if l0 != 0 {
		goto C
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	e = float64(-1)
a:
	m.G0 = j + 16
	if base.F64_ne(e, float64(-1)) != 0 {
		b = e
		goto h
	}
	ag = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ah == ag {
		ai = ag
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = a9
D:
	if ai == 0 {
		b = float64(-1)
		goto h
	}
	return 0
e:
	y = x
	goto g
r:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ac < 1 {
		x = ab
		goto e
	}
	w = u + 16
	ad = ac
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if aZ == Z {
		goto F
	}
	ae = ad + -1
	if ae == 0 {
		x = ab
		goto e
	}
	w = w + 4
	ad = ae
	goto E
G:
	x = 0
	goto e
t:
	aa = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if aa != 0 {
		v = aa
		goto s
	}
	goto G
F:
	y = 1
	goto g
B:
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aj {
		K = 19620436
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aj + 1
	return 19620436
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&1 == 0 {
		a5 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, a5, 16928100)
		a = m.M
		e = float64(-1)
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(af)) {
		a6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		e = base.F64_convert_i32_s(a6 * (1 - af&3))
		goto a
	}
	bt = Fn1840(m, l0, j+8)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if !(aM < 1025) {
		a7 = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, a7, 16799542)
		a = m.M
		e = float64(-1)
		goto a
	}
	bu = Fn9437(m, bt, base.I32_wrap_i64(aM))
	a = m.M
	e = bu
	goto a
j:
	i = base.I64_reinterpret_f64(c)
	Q = i << 1
	if Q == 0 {
		goto k
	}
	if base.F64_ne(c, c) != 0 {
		goto k
	}
	g = base.I64_reinterpret_f64(b)
	av = 2047
	F = base.I32_wrap_i64(int64(uint64(g)>>52)) & av
	if F != av {
		goto H
	}
k:
	aI = base.F64_mul(b, c)
	d = base.F64_div(aI, aI)
b:
	N = base.F64_div(base.F64_sub(b, d), c)
	if base.F64_eq(d, float64(0)) != 0 {
		r = N
		goto I
	}
	aK = float64(0)
	if base.F64_lt(d, aK)^base.F64_lt(c, aK) != 0 {
		goto J
	}
	aL = N
K:
	r = aL
I:
	if base.F64_eq(r, float64(0)) != 0 {
		goto L
	}
	O = base.F64_floor(r)
	if base.F64_gt(base.F64_sub(r, O), float64(0.5)) == 0 {
		P = O
		goto l
	}
	P = base.F64_add(O, float64(1))
l:
	bn = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if J == bn {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11]))) = bp + -1
	h = J
m:
	Fn2386(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = P
	K = h
	goto d
z:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		goto N
	}
	bd = m.G0
	k = bd - 16
	m.G0 = k
	if l1 != 0 {
		goto O
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	f = float64(-1)
c:
	m.G0 = k + 16
	if base.F64_ne(f, float64(-1)) != 0 {
		L = f
		goto A
	}
	ar = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if as == ar {
		at = ar
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bk
P:
	if at == 0 {
		c = float64(-1)
		goto j
	}
	return 0
f:
	E = D
	goto i
w:
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if an < 1 {
		D = am
		goto f
	}
	C = A + 16
	ao = an
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if ba == ak {
		goto R
	}
	ap = ao + -1
	if ap == 0 {
		D = am
		goto f
	}
	C = C + 4
	ao = ap
	goto Q
S:
	D = 0
	goto f
y:
	al = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if al != 0 {
		B = al
		goto x
	}
	goto S
R:
	E = 1
	goto i
N:
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < au {
		K = 19620436
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = au + 1
	return 19620436
O:
	be = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if bf&1 == 0 {
		bg = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bg, 16928100)
		a = m.M
		f = float64(-1)
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(aq)) {
		bh = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		f = base.F64_convert_i32_s(bh * (1 - aq&3))
		goto c
	}
	bw = Fn1840(m, l1, k+8)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if !(aN < 1025) {
		bi = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, bi, 16799542)
		a = m.M
		f = float64(-1)
		goto c
	}
	bx = Fn9437(m, bw, base.I32_wrap_i64(aN))
	a = m.M
	f = bx
	goto c
H:
	aO = g << 1
	if uint64(Q) < uint64(aO) {
		goto T
	}
	if aO == Q {
		goto U
	}
	aJ = b
V:
	d = aJ
	goto b
T:
	aw = base.I32_wrap_i64(int64(uint64(i)>>52)) & 2047
	if F != 0 {
		goto W
	}
	ax = 0
	aP = g << 12
	if aP < 0 {
		G = ax
		goto X
	}
	aQ = aP
	ay = ax
Y:
	az = ay + -1
	aR = aQ << 1
	if -1 < aR {
		aQ = aR
		ay = az
		goto Y
	}
	G = az
X:
	R = g << (uint(base.I64_extend_i32_u(1-G)) % 64)
	l = G
Z:
	if aw != 0 {
		goto aa
	}
	aA = 0
	aS = i << 12
	if aS < 0 {
		H = aA
		goto ab
	}
	aT = aS
	aB = aA
ac:
	aC = aB + -1
	aU = aT << 1
	if -1 < aU {
		aT = aU
		aB = aC
		goto ac
	}
	H = aC
ab:
	S = i << (uint(base.I64_extend_i32_u(1-H)) % 64)
	n = H
ad:
	if l <= n {
		V = R
		I = l
		goto n
	}
	T = R
	aD = l
ae:
	U = T - S
	if U < 0 {
		aV = T
		goto o
	}
	if U != 0 {
		aV = U
		goto o
	}
	d = base.F64_mul(b, float64(0))
	goto b
U:
	aJ = base.F64_mul(b, float64(0))
	goto V
W:
	R = g&4503599627370495 | 4503599627370496
	l = F
	goto Z
aa:
	S = i&4503599627370495 | 4503599627370496
	n = aw
	goto ad
n:
	W = V - S
	if W < 0 {
		s = V
		goto p
	}
	if W != 0 {
		s = W
		goto p
	}
	d = base.F64_mul(b, float64(0))
	goto b
af:
	V = aW
	I = n
	goto n
o:
	aW = aV << 1
	aE = aD + -1
	if n < aE {
		T = aW
		aD = aE
		goto ae
	}
	goto af
p:
	if 4503599627370495 < uint64(s) {
		Y = s
		o = I
		goto ag
	}
	X = s
	aF = I
ah:
	aG = aF + -1
	aX = X << 1
	if uint64(X) < 2251799813685248 {
		X = aX
		aF = aG
		goto ah
	}
	Y = aX
	o = aG
ag:
	if o < 1 {
		goto ai
	}
	aY = Y + -4503599627370496 | base.I64_extend_i32_u(o)<<52
aj:
	d = base.F64_reinterpret_i64(aY | g&int64(-9223372036854775807-1))
	goto b
ai:
	aY = int64(uint64(Y) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto aj
J:
	aL = base.F64_add(N, float64(-1))
	goto K
L:
	P = base.F64_copysign(float64(0), base.F64_div(b, c))
	goto l
M:
	q = Fn2589(m, 16)
	a = m.M
	if q == 0 {
		bq = *(*int32)(unsafe.Add(a, _consts[1]))
		br = Fn1228(m, bq)
		a = m.M
		return br
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19603868
	aH = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aH {
		h = q
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aH + 1
	h = q
	goto m
}
func Fn1612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, S, T, j, s, U, t, k, V, W, u, v, X, l int32
	var w, Y, Z, aa, n, ab, ac, ad, x, d, o, ae, y, z, f, A int32
	var B, g, C, D, E, af, h, F, p, q, ag, ah, ai, aj, G, r int32
	var H, I, ak, al, J, K, am, L, i, N, e, O, P, c int32
	_ = aa
	Q = m.G0
	b = Q - 48
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R == 19578504 {
		goto e
	}
d:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, S, 16798563)
	a = m.M
	c = -1
a:
	m.G0 = b + 48
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16943129
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	T = 0
	j = -1
	s = b + 32
	U = m.G0
	t = 16
	k = U - t
	m.G0 = k
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	W = Fn5582(m, V, 16941618, 16963158, s)
	a = m.M
	m.G0 = k + t
	if W < 0 {
		c = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if v == 0 {
		l = T
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(v+8)))
	l = X
f:
	if l != u {
		w = 16
		Y = *(*int32)(unsafe.Add(a, uint32(l0+w)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
		Z = *(*int32)(unsafe.Add(a, _consts[2]))
		aa = Fn4454(m, Z, 16933410, b+w)
		a = m.M
		c = j
		goto a
	}
	n = 24
	ab = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+n)))
	if (ab^ad)&672 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	d = Fn3310(m, 17009781)
	a = m.M
	if d != 0 {
		goto h
	}
	E = -1
i:
	if E < 0 {
		c = j
		goto a
	}
g:
	af = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))))
	if F == af {
		goto j
	}
	p = F
	q = h + 4464
k:
	if p&1 == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, 2, l0, l1)
	a = m.M
	if !(-1 < ah) {
		ai = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
		*(*int32)(unsafe.Add(a, uint32(b))) = 16971699
		aj = m.G0
		G = 16
		r = aj - G
		m.G0 = r
		*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
		Fn4472(m, 16850923, b, 0)
		a = m.M
		m.G0 = r + G
	}
l:
	H = int32(uint32(p)>>1) & 127
	if H != 0 {
		p = H
		q = q + 4
		goto k
	}
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))))
	if I == 255 {
		goto m
	}
	ak = I + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))) = uint8(ak)
m:
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(J) < 2 {
		goto n
	}
	K = al + J&4095<<3
	am = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	if am != l0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25]))) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
n:
	L = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = l1
	e = 0
	if i == e {
		c = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = e
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		c = e
		goto a
	}
	Fn2323(m, i)
	a = m.M
	c = e
	goto a
h:
	o = 0
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	if x != 0 {
		goto q
	}
	y = ae
r:
	z = 0
	f = Fn3700(m, d, y, 1, z, z)
	a = m.M
	if f != 0 {
		goto s
	}
	g = -1
b:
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
	E = g
	goto i
s:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		g = o
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		g = o
		goto b
	}
	Fn2323(m, f)
	a = m.M
	g = o
	goto b
q:
	y = x
	goto r
}
func Fn1714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, ai, aj, ak, A, B, h, C, D, al, am, an, ao, j int32
	var e, k, E, F, q, G, H, I, J, f, K, L, g, b, r, d int32
	var N, O, P, Q, R, l, c, S, T, U, V, n, W, ap, aq, ar int32
	var s, as, X, o, p, Y, t, Z, u, aa, ab, v, ac, ad, ae, w int32
	var af, at, au, i, ag, ah int32
	_ = au
	if l1 != 0 {
		goto j
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if z == x {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if ai != 0 {
		g = x
		goto a
	}
k:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, y, ak, 16896653)
	a = m.M
	b = aj
d:
	if b == 0 {
		return -1
	}
	r = 0
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d == r {
		i = r
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != 0 {
		goto l
	}
	P = d + 1
	if 536870911 < uint32(P) {
		goto e
	}
	Q = P & -2
	R = Fn2579(m, Q<<2)
	a = m.M
	if R == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = R
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&2 == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = ar
n:
	if d < 1 {
		i = r
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = as + N<<2
	if d == 1 {
		ad = 0
		goto o
	}
	o = X
	p = s
	Y = 0
p:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	u = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
r:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = u
	ab = 8
	v = Y + 2
	if d&2147483646 != v {
		o = o + ab
		p = p + ab
		Y = v
		goto p
	}
	ac = 0
	if d&1 == ac {
		i = ac
		goto c
	}
	ad = v
o:
	ae = ad << 2
	w = *(*int32)(unsafe.Add(a, uint32(s+ae)))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
s:
	*(*int32)(unsafe.Add(a, uint32(X+ae))) = w
	i = 0
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	return i
a:
	b = g
	goto d
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == 19608672 {
		goto t
	}
	if A != 19637168 {
		goto u
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < B {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
	b = l1
	goto d
u:
	h = Fn591(m, l1)
	a = m.M
	if h != 0 {
		goto v
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = Fn4473(m, D, al)
	a = m.M
	if am == C {
		g = C
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4466(m, D, ao, 16903980)
	a = m.M
	b = an
	goto d
v:
	j = 0
	e = Fn1692(m, j)
	a = m.M
	if e == j {
		f = j
		goto b
	}
	k = Fn1709(m, e, h)
	a = m.M
	if k != 0 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		f = j
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	q = 0
	if F == q {
		I = q
		J = e
		goto h
	}
	f = q
b:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		g = f
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		g = f
		goto a
	}
	Fn2323(m, h)
	a = m.M
	g = f
	goto a
h:
	Fn2323(m, J)
	a = m.M
	f = I
	goto b
w:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(G <= 1073741823) {
		f = e
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		f = e
		goto b
	}
	I = e
	J = k
	goto h
e:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = Fn1228(m, at)
	a = m.M
	i = -1
	goto c
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = N + d
	if l < c {
		goto i
	}
	if l < 33 {
		goto x
	}
	if c < l>>1 {
		goto i
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto f
i:
	S = 3
	T = -4
	U = (c + c>>(uint(S)%32) + 6) & T
	if U-c < d {
		goto y
	}
	V = U
z:
	if c != 0 {
		goto A
	}
	n = 0
B:
	if 536870911 < uint32(n) {
		goto C
	}
	W = Fn2581(m, O, n<<2)
	a = m.M
	if W != 0 {
		goto D
	}
C:
	if l <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = W
	goto f
y:
	V = (c + S) & T
	goto z
A:
	n = V
	goto B
m:
	s = b + 16
	goto n
}
func Fn1733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, b, L, N, O, n, P, aI, x, aJ, y, Q, R, aK, S, aL int32
	var aM, T, z, c, aN, aO, f, o, A, B, U, V, p, C, D, g int32
	var q, aP, aQ, d, aR, r, s, aS, aT, W, X, E, Y, Z, aU, aV int32
	var aa, ab, h, ac, aW, k, aX, aY, ad, t, u, aZ, a0, ae, e, a1 int32
	var af, ag, ah, ai, F, aj, a2, ak, a3, al, am, an, a4, ao, l, ap int32
	var aq, ar, as, v, w, at, au, G, av, H, aw, ax, I, ay, az, J int32
	var aA, i, a5, aB, aC, aD, aE, K, aF, a6, aG, a7, j int32
	aH = m.G0
	b = aH - 32
	m.G0 = b
	L = b + 20
	N = 16
	O = b + N
	n = b + 12
	P = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	if P != 19619644 {
		goto k
	}
	y = 1
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	Q = y
m:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if R != 19619644 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Q >> 31 & 2147483647
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if S != 19619644 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aL>>31 ^ 2147483647
q:
	z = 0
c:
	if z < 0 {
		j = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = b + 28
	A = b + 24
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < B {
		goto r
	}
	U = B + f
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if -1 < U {
		goto d
	}
	V = c >> 31
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = V
d:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if -1 < p {
		goto t
	}
	C = p + f
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	if -1 < C {
		g = C
		goto e
	}
	D = c >> 31
u:
	*(*int32)(unsafe.Add(a, uint32(A))) = D
	g = D
e:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < c {
		goto v
	}
	if g < q {
		goto w
	}
	d = 0
b:
	if 0 < d {
		goto x
	}
	aR = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	if s == aR {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18]))) = aT + -1
	Fn2386(m, s)
	a = m.M
	i = s
z:
	a5 = 0
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+3836)))
	aD = aC + 4
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	K = i + -8
	*(*int32)(unsafe.Add(a, uint32(aE))) = K
	aF = i + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE | a6&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = a5
	*(*int64)(unsafe.Add(a, uint32(i+8))) = 0
	aG = aB + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	j = i
a:
	m.G0 = b + 32
	return j
f:
	z = T
	goto c
k:
	aI = Fn4095(m, P, n)
	a = m.M
	if aI == 0 {
		T = -1
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x == -2147483648 {
		y = -2147483647
		goto l
	}
	if x != 0 {
		Q = x
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aJ, 16851345)
	a = m.M
	z = -1
	goto c
g:
	T = -1
	goto f
n:
	aK = Fn4095(m, R, L)
	a = m.M
	if aK == 0 {
		goto g
	}
	goto o
p:
	aM = Fn4095(m, S, O)
	a = m.M
	if aM != 0 {
		goto q
	}
	goto g
x:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c != 1 {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aY = Fn1703(m, l0, k, aX)
	a = m.M
	j = aY
	goto a
r:
	if B < f {
		goto d
	}
	V = c>>31 + f
	goto s
t:
	if p < f {
		g = p
		goto e
	}
	D = c>>31 + f
	goto u
v:
	if q < g {
		goto B
	}
	d = 0
	goto b
w:
	aP = base.I32_div_s(q+(g^-1), 0-c)
	d = aP + 1
	goto b
B:
	aQ = base.I32_div_s(g+(q^-1), c)
	d = aQ + 1
	goto b
y:
	W = 19608672
	X = 0
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	Y = *(*int32)(unsafe.Add(a, _consts[27]))
	if E&4 == X {
		ab = Y
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, _consts[28]))
	aU = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	aa = aU + aV
	ab = Y + aa<<2 + (aa+3)&-4 + 4
C:
	h = Fn4589(m, ab, (int32(uint32(E)>>14)&1+base.B2i32(E&24 != X))<<3)
	a = m.M
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = W
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = ac + 1
D:
	Fn2386(m, h)
	a = m.M
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if aW&4 == 0 {
		goto h
	}
	Fn2054(m, h, W)
	a = m.M
h:
	if h != 0 {
		i = h
		goto z
	}
	j = 0
	goto a
A:
	ad = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	if u == ad {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18]))) = a0 + -1
	Fn2386(m, u)
	a = m.M
	e = u
F:
	a1 = 0
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = e + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = F
	aj = e + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | a2&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a1
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	ak = af + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	if 536870911 < uint32(d) {
		goto G
	}
	al = Fn2579(m, d<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = al
	if al != 0 {
		goto H
	}
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	a4 = Fn4493(m)
	a = m.M
	l = a4
I:
	if l == 0 {
		j = 0
		goto a
	}
	ap = 12
	aq = *(*int32)(unsafe.Add(a, uint32(l+ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	if d == 1 {
		ay = k
		az = 0
		goto J
	}
	as = 2
	v = ar
	w = aq
	at = k
	au = 0
K:
	G = *(*int32)(unsafe.Add(a, uint32(v+k<<(uint(as)%32))))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
L:
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	H = *(*int32)(unsafe.Add(a, uint32(v+(k+c)<<(uint(as)%32))))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
M:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = H
	ax = at + c + c
	I = au + 2
	if d&2147483646 != I {
		v = v + c<<3
		w = w + 8
		at = ax
		au = I
		goto K
	}
	if d&1 == 0 {
		goto N
	}
	ay = ax
	az = I
J:
	J = *(*int32)(unsafe.Add(a, uint32(ar+ay<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(aq+az<<2))) = J
N:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = d
	j = l
	goto a
j:
	l = ao
	goto I
E:
	ae = Fn4588(m, 19608672)
	a = m.M
	if ae == 0 {
		ao = ad
		goto j
	}
	e = ae
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	ao = e
	goto j
}
func Fn1848(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var e, H, aw, ax, f, ay, az, k, l, aA, aB, g, aC, I, n, w int32
	var J, K, x, o, y, h, z, L, N, aD, c, aE, aF, aG, aH, p int32
	var q, aI, aJ, O, i, aK, P, A, b, aL, Q, R, S, T, r, U int32
	var V, s, t, W, X, Y, Z, u, aa, ab, ac, ad, ae, B, af, C int32
	var ag, ah, v, D, aM, ai, aj, aN int32
	var ak, al, j, d, am, an, E, ao, F, ap, aO, aq, aP, ar, as, G int64
	var at, aQ, au, av int64
	_, _, _, _ = aC, aD, aG, aK
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = e & 3
	if H == 1 {
		return 19674560
	}
	if !(l1 < 16106127241) {
		aw = 0
		ax = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ax, 16845704)
		a = m.M
		return aw
	}
	ak = 30
	al = base.I64_div_s(l1, ak)
	j = l1 - al*ak
	f = base.I32_wrap_i64(al)
	if f != 0 {
		goto b
	}
	if 15 < uint32(e) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = base.I64_extend_i32_s(ay*(1-H)) << (uint(j&4294967295) % 64)
	if 1029 < uint64(d+5) {
		goto f
	}
	h = base.I32_wrap_i64(d)<<4 + 19674560
a:
	return h
b:
	z = int32(uint32(e) >> 3)
	L = z + f
	N = L + 1
	aD = base.B2i32(j == 0)
	if j == 0 {
		goto g
	}
	c = N
h:
	if c < 536870909 {
		goto i
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aF, 16845704)
	a = m.M
	b = aE
c:
	if b != 0 {
		goto j
	}
	return 0
f:
	if uint64(d+-1073741824) < 18446744071562067969 {
		goto k
	}
	az = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	if l == az {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31]))) = aB + -1
	Fn2386(m, l)
	a = m.M
	n = l
m:
	w = base.I32_wrap_i64(d)
	J = w >> 31
	*(*int32)(unsafe.Add(a, uint32(n+12))) = w ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(n+K))) = int32(uint32(w)>>30)&2 | K
	h = n
	goto a
k:
	am = d >> 63
	an = d ^ am - am
	if uint64(an) < 1152921504606846976 {
		goto n
	}
	x = 3
o:
	o = Fn1781(m, x)
	a = m.M
	if o != 0 {
		goto p
	}
	h = 0
	goto a
l:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		aC = Fn4493(m)
		a = m.M
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = I + 1
q:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = x<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	y = o + 12
	E = an
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = base.I32_wrap_i64(E) & 1073741823
	ao = int64(uint64(E) >> 30)
	if ao != 0 {
		y = y + 4
		E = ao
		goto r
	}
	h = o
	goto a
n:
	x = 2
	goto o
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aL&3 != 2 {
		goto s
	}
	Q = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2 - R&3 | R&-8
s:
	S = 0
	if f < 1 {
		r = S
		goto t
	}
	T = f << 2
	if T == 0 {
		goto u
	}
	base.MemoryFill(m, b+12, int32(0), T)
u:
	r = f
t:
	if z == 0 {
		ae = S
		goto v
	}
	F = j & 4294967295
	if z != 1 {
		goto w
	}
	at = 0
	aa = 0
	ab = r
x:
	ac = 12
	ad = 2
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(l0+ac+aa<<(uint(ad)%32)))))
	au = aQ<<(uint(F)%64) | at
	*(*int32)(unsafe.Add(a, uint32(b+ac+ab<<(uint(ad)%32)))) = base.I32_wrap_i64(au) & 1073741823
	av = int64(uint64(au) >> 30)
y:
	ae = base.I32_wrap_i64(av)
v:
	if j == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+N<<2+8))) = ae
z:
	B = b + 8
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	C = int32(uint32(af) >> 3)
	if C == 0 {
		goto d
	}
	ag = 3
	ah = C << 2
	v = 0
	D = C<<(uint(ag)%32) | af&ag
A:
	aM = *(*int32)(unsafe.Add(a, uint32(B+ah+v)))
	if aM != 0 {
		goto B
	}
	ai = v + -4
	if ah+ai != 0 {
		v = ai
		D = D + -8
		goto A
	}
	aj = 1
C:
	*(*int32)(unsafe.Add(a, uint32(B))) = aj
d:
	aN = Fn1803(m, b)
	a = m.M
	return aN
g:
	c = L
	goto h
i:
	aG = base.B2i32(1 < uint32(c))
	if 1 < uint32(c) {
		goto e
	}
	aH = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	if q == aH {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31]))) = aJ + -1
	Fn2386(m, q)
	a = m.M
	A = q
D:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = c<<3 | base.B2i32(c == 0)
	b = A
	goto c
e:
	if 1 < uint32(c) {
		goto E
	}
	O = 1
F:
	i = Fn2589(m, O<<2+12)
	a = m.M
	if i == 0 {
		aK = Fn4493(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = P + 1
G:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	A = i
	goto D
E:
	O = c
	goto F
w:
	U = 16
	V = 0
	ap = 0
	s = l0 + U
	t = r<<2 + b + U
	W = V
H:
	X = -4
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(s+X))))
	aq = aO<<(uint(F)%64) | ap
	Y = 1073741823
	*(*int32)(unsafe.Add(a, uint32(t+X))) = base.I32_wrap_i64(aq) & Y
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	ar = 30
	as = aP<<(uint(F)%64) | int64(uint64(aq)>>(uint(ar)%64))
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(as) & Y
	G = int64(uint64(as) >> (uint(ar) % 64))
	Z = 8
	u = W + -2
	if V-int32(uint32(e)>>3)&536870910 != u {
		ap = G
		s = s + Z
		t = t + Z
		W = u
		goto H
	}
	if e&8 == 0 {
		av = G
		goto y
	}
	at = G
	aa = 0 - u
	ab = r - u
	goto x
B:
	if v == 0 {
		goto d
	}
	aj = D
	goto C
}
func Fn1916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, e, ak, n, i, z, j, o, g, b, al, am, an, f, ao, ap int32
	var aq, A, ar, B, as, C, D, at, E, p, F, G, au, H, q, I int32
	var J, r, K, L, av, N, O, aw, P, ax, s, Q, R, S, ay, T int32
	var t, U, V, u, W, X, az, Y, Z, aA, aa, aB, v, ab, w, k int32
	var l, aC, aD, aE, aF, ac, aG, ad, ae, aH, aI, aJ, aK, h, aL, x int32
	var af, ag, d, y, ah, ai, aM, aN, c int32
	_ = ar
	aj = m.G0
	e = aj - 64
	m.G0 = e
	if l3 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	n = ak + l2
c:
	i = 0
	z = Fn4625(m, l1, l2, i, l3, 19610620, 1, 2, i, i, e+8)
	a = m.M
	if z == i {
		c = i
		goto a
	}
	j = z
	o = n
h:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != 1 {
		goto i
	}
	w = 0
d:
	k = 0
	l = w
j:
	aC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aC != 19575216 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aE = Fn1802(m, g+16, aD, k, l)
	a = m.M
	d = aE
b:
	if l0 != 19610276 {
		goto l
	}
	c = d
a:
	m.G0 = e + 64
	return c
g:
	if l1 == 0 {
		n = l2
		goto c
	}
	if 2 <= uint32(l2+-1) {
		n = l2
		goto c
	}
	j = l1
	o = l2
	goto h
m:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aN, 17028105)
	a = m.M
	c = aM
	goto a
i:
	b = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if b == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&16 != 0 {
		goto o
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 19619644 {
		goto p
	}
	A = 16896318
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17027668
	*(*int32)(unsafe.Add(a, uint32(f))) = 16816425
	ar = Fn4454(m, ao, 16823403, f)
	a = m.M
	m.G0 = f + 16
	c = 0
	goto a
o:
	if o == 2 {
		p = 0
		goto r
	}
	D = 0
	at = *(*int32)(unsafe.Add(a, uint32(j+8)))
	E = Fn2345(m, at)
	a = m.M
	if E < D {
		c = D
		goto a
	}
	p = E
r:
	F = 19715700
	if b != F {
		goto s
	}
	Q = 1
t:
	if Q == 0 {
		goto u
	}
	k = 1
	l = p
	goto j
n:
	B = 0
	as = *(*int32)(unsafe.Add(a, uint32(j+8)))
	C = Fn2345(m, as)
	a = m.M
	if B <= C {
		w = C
		goto d
	}
	c = B
	goto a
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	A = aq
	goto q
u:
	R = 19706872
	if b != R {
		goto v
	}
	ab = 1
w:
	if ab == 0 {
		goto m
	}
	w = p
	goto d
s:
	G = 0
	au = *(*int32)(unsafe.Add(a, _consts[33]))
	H = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if au != H {
		s = G
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[34]))
	I = 2
	J = 7
	r = *(*int32)(unsafe.Add(a, uint32(b+16)))
	K = int32(uint32(r)>>(uint(I)%32)) & J
	if int32(uint32(q)>>(uint(I)%32))&J != K {
		s = G
		goto e
	}
	if r&32 == 0 {
		goto x
	}
	if r&64 != 0 {
		goto y
	}
	L = 28
z:
	N = b + L
A:
	if q&32 == 0 {
		goto B
	}
	if q&64 != 0 {
		goto C
	}
	O = 28
D:
	P = F + O
E:
	ax = Fn9530(m, N, P, K*H)
	a = m.M
	s = base.B2i32(ax == 0)
e:
	Q = s
	goto t
x:
	av = *(*int32)(unsafe.Add(a, uint32(b+28)))
	N = av
	goto A
y:
	L = 20
	goto z
B:
	aw = *(*int32)(unsafe.Add(a, _consts[35]))
	P = aw
	goto E
C:
	O = 20
	goto D
v:
	S = 0
	ay = *(*int32)(unsafe.Add(a, _consts[36]))
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ay != T {
		v = S
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	U = 2
	V = 7
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	W = int32(uint32(u)>>(uint(U)%32)) & V
	if int32(uint32(t)>>(uint(U)%32))&V != W {
		v = S
		goto f
	}
	if u&32 == 0 {
		goto F
	}
	if u&64 != 0 {
		goto G
	}
	X = 28
H:
	Y = b + X
I:
	if t&32 == 0 {
		goto J
	}
	if t&64 != 0 {
		goto K
	}
	Z = 28
L:
	aa = R + Z
M:
	aB = Fn9530(m, Y, aa, W*T)
	a = m.M
	v = base.B2i32(aB == 0)
f:
	ab = v
	goto w
F:
	az = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = az
	goto I
G:
	X = 20
	goto H
J:
	aA = *(*int32)(unsafe.Add(a, _consts[38]))
	aa = aA
	goto M
K:
	Z = 20
	goto L
k:
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aF+80)))
	if ac != 0 {
		goto N
	}
	ad = 0
O:
	if ad == 0 {
		goto P
	}
	ae = 0
	aH = Fn524(m, g, e+20, ae)
	a = m.M
	if aH != 0 {
		c = ae
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aK = Fn1802(m, aI, aJ, k, l)
	a = m.M
	Fn519(m, e+20)
	a = m.M
	d = aK
	goto b
P:
	h = Fn2337(m, g)
	a = m.M
	if h != 0 {
		goto Q
	}
	c = 0
	goto a
N:
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = base.B2i32(aG != 0)
	goto O
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	x = Fn1802(m, h+16, aL, k, l)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		d = x
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		d = x
		goto b
	}
	Fn2323(m, h)
	a = m.M
	d = x
	goto b
l:
	if d == 0 {
		c = d
		goto a
	}
	y = Fn903(m, l0, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		c = y
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		c = y
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = y
	goto a
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, X, Y, h, Z, t, u, v, aa, ab, i, ac, j, ad, w, x int32
	var ae, y, b, z, A, k, f, c, e, af, B, C, D, E, F, l int32
	var ag, G, ah, ai, H, I, J, K, n, aj, L, ak, o, al, N, O int32
	var P, Q, p, am, R, an, ao, d, ap, S, T, q, aq, U, r, ar int32
	var V, W, as, s int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if X == 0 {
		i = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Y == 19646544 {
		i = g
		goto a
	}
	h = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	t = Z * 3
	if h < t {
		goto d
	}
	u = h
e:
	v = 0
	aa = Fn1988(m, l0, (32-base.I32_clz(u+-1))&255, v)
	a = m.M
	if aa < v {
		s = -1
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	i = ab
a:
	ac = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 0 < ac {
		goto f
	}
	j = 8
	ad = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	w = ad * 3
	if j < w {
		goto g
	}
	x = j
h:
	ae = Fn1988(m, l0, (32-base.I32_clz(x+-1))&255, 1)
	a = m.M
	if ae < 0 {
		s = -1
		goto b
	}
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if y == 0 {
		goto i
	}
	Fn1942(m, y, 0, l0, l2, l3)
	a = m.M
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	z = 8
	*(*int32)(unsafe.Add(a, uint32(b+z))) = 0
	A = -1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	f = int32(int64(A<<(uint(k)%32)) ^ int64(A))
	c = l1 & f
	if uint32(k) < uint32(z) {
		goto j
	}
	e = b + 20
	if 15 < uint32(k) {
		goto k
	}
	af = int32(*(*int16)(unsafe.Add(a, uint32(e+c<<1))))
	if af < 0 {
		G = c
		goto l
	}
	B = c
	C = l1
m:
	D = 5
	E = int32(uint32(C) >> (uint(D) % 32))
	F = 1
	l = (E + B*D + F) & f
	ag = int32(*(*int16)(unsafe.Add(a, uint32(e+l<<(uint(F)%32)))))
	if 0 <= ag {
		B = l
		C = E
		goto m
	}
	G = l
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint16)(unsafe.Add(a, uint32(e+G<<1))) = uint16(ah)
	d = b
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	S = int32(int64(d)+int64(int32(1)<<(uint(ap)%32))) + 20
	T = d + 16
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if aq == 0 {
		goto n
	}
	U = S + q<<3
	*(*int32)(unsafe.Add(a, uint32(U))) = l2
	*(*int32)(unsafe.Add(a, uint32(U+4))) = l3
	V = q
o:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = V + 1
	W = d + 12
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = as + -1
	s = 0
b:
	return s
d:
	u = t
	goto e
g:
	x = w
	goto h
j:
	o = b + 20
	al = int32(*(*int8)(unsafe.Add(a, uint32(o+c))))
	if al < 0 {
		R = c
		goto p
	}
	N = c
	O = l1
q:
	P = 5
	Q = int32(uint32(O) >> (uint(P) % 32))
	p = (Q + N*P + 1) & f
	am = int32(*(*int8)(unsafe.Add(a, uint32(o+p))))
	if 0 <= am {
		N = p
		O = Q
		goto q
	}
	R = p
p:
	an = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint8)(unsafe.Add(a, uint32(o+R))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	d = ao
	goto c
k:
	ai = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	if ai < 0 {
		L = c
		goto r
	}
	H = c
	I = l1
s:
	J = 5
	K = int32(uint32(I) >> (uint(J) % 32))
	n = (K + H*J + 1) & f
	aj = *(*int32)(unsafe.Add(a, uint32(e+n<<2)))
	if 0 <= aj {
		H = n
		I = K
		goto s
	}
	L = n
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(e+L<<2))) = ak
	d = b
	goto c
n:
	r = S + q*12
	*(*int32)(unsafe.Add(a, uint32(r))) = l1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(r+4))) = l2
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	V = ar
	goto o
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, o, K, y, z, b, c, p, A, B, C, D, e, E, d, q int32
	var r, L, N, O, P, F, s, Q, R, S, T int32
	var U, t, V, f, g, G, W, u, X, h, i, H, Y, v, Z, j int64
	var k, I, aa, w, ab, l, n, J int64
	_, _, _, _, _, _, _, _ = L, N, O, P, Q, R, S, T
	x = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 2 < uint32(x+-3) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o != 0 {
		c = o
		goto c
	}
	if 524287 < uint32(l1) {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if K != 0 {
		goto g
	}
	y = 4096
h:
	b = y
b:
	if uint32(l1) < uint32(b^-1) {
		goto i
	}
	c = l1
c:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p != l0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	A = 0
l:
	e = l0
	E = A
	d = c
m:
	if x != 4 {
		goto n
	}
	if e == 0 {
		goto a
	}
	if uint32(d) < 1073741824 {
		goto a
	}
	q = e
	r = d
o:
	if q == 0 {
		goto d
	}
	L = 0
	U = *(*int64)(unsafe.Add(a, _consts[40]))
	t = U + -1073741824
	*(*int64)(unsafe.Add(a, _consts[40])) = t
	V = *(*int64)(unsafe.Add(a, _consts[41]))
	f = V
p:
	if t <= f {
		goto q
	}
	N = 0
	g = *(*int64)(unsafe.Add(a, _consts[41]))
	if g == f {
		goto r
	}
	G = g
s:
	*(*int64)(unsafe.Add(a, _consts[41])) = G
	if g != f {
		f = g
		goto p
	}
q:
	O = 0
	W = *(*int64)(unsafe.Add(a, _consts[42]))
	u = W + -1073741824
	*(*int64)(unsafe.Add(a, _consts[42])) = u
	X = *(*int64)(unsafe.Add(a, _consts[43]))
	h = X
t:
	if u <= h {
		goto d
	}
	P = 0
	i = *(*int64)(unsafe.Add(a, _consts[43]))
	if i == h {
		goto u
	}
	H = i
v:
	*(*int64)(unsafe.Add(a, _consts[43])) = H
	if i != h {
		h = i
		goto t
	}
d:
	F = 1073741824
	if r < F {
		q = q + F
		r = r + -1073741824
		goto o
	}
a:
	return
f:
	if 2097152 <= uint32(l1) {
		goto w
	}
	b = 65536
	goto b
g:
	y = 65536
	goto h
w:
	if !(8388608 <= uint32(l1)) {
		b = 262144
		goto b
	}
	if uint32(l1) < 33554432 {
		goto x
	}
	z = 4194304
y:
	b = z
	goto b
x:
	z = 1048576
	goto y
i:
	c = (l1 + b + -1) & (0 - b)
	goto c
j:
	B = l0 - p
	if l2 != 0 {
		goto z
	}
	C = 0
A:
	if o != 0 {
		goto B
	}
	D = B
C:
	e = p
	E = C
	d = D + c
	goto m
k:
	A = c
	goto l
z:
	C = c - B
	goto A
B:
	D = 0
	goto C
n:
	if e == 0 {
		goto a
	}
	if l2 != 0 {
		goto D
	}
	s = 0
E:
	if s == 0 {
		goto e
	}
	Q = 0
	Y = *(*int64)(unsafe.Add(a, _consts[40]))
	v = Y - base.I64_extend_i32_u(s)
	*(*int64)(unsafe.Add(a, _consts[40])) = v
	Z = *(*int64)(unsafe.Add(a, _consts[41]))
	j = Z
F:
	if v <= j {
		goto e
	}
	R = 0
	k = *(*int64)(unsafe.Add(a, _consts[41]))
	if k == j {
		goto G
	}
	I = k
H:
	*(*int64)(unsafe.Add(a, _consts[41])) = I
	if k != j {
		j = k
		goto F
	}
e:
	if d == 0 {
		goto a
	}
	S = 0
	aa = *(*int64)(unsafe.Add(a, _consts[42]))
	w = aa - base.I64_extend_i32_u(d)
	*(*int64)(unsafe.Add(a, _consts[42])) = w
	ab = *(*int64)(unsafe.Add(a, _consts[43]))
	l = ab
I:
	if w <= l {
		goto a
	}
	T = 0
	n = *(*int64)(unsafe.Add(a, _consts[43]))
	if n == l {
		goto J
	}
	J = n
K:
	*(*int64)(unsafe.Add(a, _consts[43])) = J
	if n != l {
		l = n
		goto I
	}
	goto a
r:
	G = t
	goto s
u:
	H = u
	goto v
D:
	s = E
	goto E
G:
	I = v
	goto H
J:
	J = w
	goto K
}
func Fn2481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, A, S, u, B, C, D, v, g, c, T, h, au, U, E, V int32
	var W, X, Y, F, Z, w, G, H, I, i, j, d, aa, ab, k, av int32
	var ac, J, ad, ae, af, ag, ah, K, ai, x, L, N, O, l, n, e int32
	var aj, o, aw, ak, al, P, am, an, ao, ap, Q, aq, p, q, f, R int32
	var r, ax, ar, y, z, ay, as, at, s, t int32
	_, _, _, _ = au, av, aw, ax
	if l1 == 0 {
		return 0
	}
	b = 32 - l3
	if l3 != 1 {
		goto f
	}
	A = l2
	S = 0
g:
	if uint32(A) < uint32(l1) {
		goto h
	}
	u = 0
i:
	B = l0 + u<<2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto b
	}
	D = base.I32_ctz(C ^ -1)
	if uint32(b) < uint32(D) {
		goto b
	}
	v = D
	g = int32(1) << (uint(D) % 32)
	c = C
j:
	if g&c == 0 {
		goto k
	}
	T = 1
	E = v + T
	V = g << (uint(T) % 32)
	W = c
l:
	if uint32(E) <= uint32(b) {
		v = E
		g = V
		c = W
		goto j
	}
b:
	X = 1
	Y = S + X
	if Y != l1 {
		A = u + X
		S = Y
		goto g
	}
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s + t<<5
	return 1
f:
	if uint32(l3) < 32 {
		goto m
	}
	F = l2
	Z = 0
n:
	if uint32(F) < uint32(l1) {
		goto o
	}
	w = 0
p:
	G = l0 + w<<2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto c
	}
	I = base.I32_ctz(H ^ -1)
	if uint32(b) < uint32(I) {
		goto c
	}
	i = I
	j = int32(-1) << (uint(I) % 32)
	d = H
q:
	aa = j & d
	if aa == 0 {
		goto r
	}
	ab = 32 - (i + base.I32_clz(aa))
	J = ab + i
	ad = j << (uint(ab) % 32)
	ae = d
s:
	if uint32(J) <= uint32(b) {
		i = J
		j = ad
		d = ae
		goto q
	}
c:
	af = 1
	ag = Z + af
	if ag != l1 {
		F = w + af
		Z = ag
		goto n
	}
	return 0
h:
	u = A
	goto i
k:
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	au = base.B2i32(h == c)
	if h == c {
		goto t
	}
	U = h
u:
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	if h == c {
		s = v
		t = u
		goto a
	}
	E = v
	V = g
	W = h
	goto l
t:
	U = g | c
	goto u
m:
	if l3 == 0 {
		goto v
	}
	ah = -1
	K = l2
	ai = 0
w:
	if uint32(K) < uint32(l1) {
		goto x
	}
	x = 0
y:
	L = l0 + x<<2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto d
	}
	O = base.I32_ctz(N ^ -1)
	if uint32(b) < uint32(O) {
		goto d
	}
	l = O
	n = int32(int64(ah<<(uint(l3)%32))^int64(ah)) << (uint(O) % 32)
	e = N
z:
	aj = n & e
	if aj != 0 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	aw = base.B2i32(o == e)
	if o == e {
		goto B
	}
	ak = o
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	if o == e {
		s = l
		t = x
		goto a
	}
	P = l
	am = n
	an = o
D:
	if uint32(P) <= uint32(b) {
		l = P
		n = am
		e = an
		goto z
	}
d:
	ao = 1
	ap = ai + ao
	if ap != l1 {
		K = x + ao
		ai = ap
		goto w
	}
	return 0
o:
	w = F
	goto p
r:
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	av = base.B2i32(k == d)
	if k == d {
		goto E
	}
	ac = k
F:
	*(*int32)(unsafe.Add(a, uint32(G))) = ac
	if k == d {
		s = i
		t = w
		goto a
	}
	J = i
	ad = j
	ae = k
	goto s
E:
	ac = j | d
	goto F
v:
	Q = l2
	aq = l1
G:
	if uint32(Q) < uint32(l1) {
		goto H
	}
	p = 0
I:
	q = l0 + p<<2
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == -1 {
		goto e
	}
	R = base.I32_ctz(f ^ -1)
	if uint32(b) < uint32(R) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = base.B2i32(r == f)
	if r == f {
		goto J
	}
	ar = r
K:
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if r == f {
		s = R
		t = p
		goto a
	}
	y = r
L:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = base.B2i32(z == y)
	if z == y {
		goto M
	}
	as = z
N:
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if ay == 0 {
		y = z
		goto L
	}
	s = R
	t = p
	goto a
x:
	x = K
	goto y
A:
	al = 32 - (l + base.I32_clz(aj))
	P = al + l
	am = n << (uint(al) % 32)
	an = e
	goto D
B:
	ak = n | e
	goto C
O:
	return 0
e:
	at = aq + -1
	if at != 0 {
		Q = p + 1
		aq = at
		goto G
	}
	goto O
H:
	p = Q
	goto I
J:
	ar = f
	goto K
M:
	as = y
	goto N
}
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var hF, hG, be, b, c, A, hH, C, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, hV, hW, hX, bf, bg, bh, bi, bj, bk, bl, bm int32
	var D, E, F, G, bn, bo, bp, bq, br, bs, d, bt, bu, e, bv, bw int32
	var bx, by, bz, bA, bB, f, bC, bD, g, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, H, I, J, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, K, L, N, b4, b5, b6, b7, b8, b9, ca int32
	var O, P, Q, cb, cc, cd, ce, cf, cg, R, S, T, ch, ci, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, cj, ck, cl, cm, cn, co int32
	var ia, cp, cq, cr, cs, ct, cu, ib, cv, z, cw, cx, ic, cy, cz, cA int32
	var cB, cC, cD, cE, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, cF, cG, cH, cI, cJ, cK, cL, cM, U, V, W, X, cN int32
	var cO, cP, cQ, cR, cS, h, cT, cU, i, cV, cW, cX, cY, cZ, c0, c1 int32
	var j, c2, c3, k, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, Y, Z, aa, dm, dn, do, dp, dq, dr, ds int32
	var dt, ab, ac, ad, du, dv, dw, dx, dy, dz, dA, ae, af, ag, dB, dC int32
	var dD, dE, dF, dG, ah, ai, aj, dH, dI, it, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, iE, dJ, dK, dL, dM, dN, dO, iF, dP, ak, y, B int32
	var iG, al, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, dQ, dR, dS, dT, dU, dV, dW, dX, am, an, ao, ap, dY, dZ int32
	var d0, d1, d2, d3, l, d4, d5, n, d6, d7, d8, d9, ea, eb, ec, o int32
	var ed, ee, p, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, aq, ar, as, ex, ey, ez, eA, eB, eC, eD, eE int32
	var at, au, av, eF, eG, eH, eI, eJ, eK, eL, aw, ax, ay, eM, eN, eO int32
	var eP, eQ, eR, az, aA, aB, eS, eT, iX, iY, iZ, i0, i1, i2, i3, i4 int32
	var i5, i6, i7, i8, eU, eV, eW, eX, eY, eZ, i9, e0, e1, e2, e3, e4 int32
	var e5, ja, aC, aD, aE, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, e6, e7, e8, e9, fa, fb, fc, fd, aF, aG, aH int32
	var aI, fe, ff, fg, fh, fi, fj, q, fk, fl, r, fm, fn, fo, fp, fq int32
	var fr, fs, s, ft, fu, t, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, aJ, aK, aL, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, aM, aN, aO, fV, fW, fX, fY, fZ, f0, f1, aP, aQ, aR int32
	var f2, f3, f4, f5, f6, f7, aS, aT, aU, f8, f9, jr, js, jt, ju, jv int32
	var jw, jx, jy, jz, jA, jB, jC, ga, gb, gc, gd, ge, gf, jD, gg, gh int32
	var gi, gj, gk, gl, jE, aV, aW, aX, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, gm, gn, gp, gq, gr, gs, gt, gu int32
	var aY, aZ, a0, a1, gv, gw, gx, gy, gz, gA, u, gB, gC, v, gD, gE int32
	var gF, gG, gH, gI, gJ, w, gK, gL, x, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, a2, a3, a4, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, a5, a6, a7, hc, hd, he, hf, hg, hh, hi int32
	var a8, a9, ba, hj, hk, hl, hm, hn, ho, bb, bc, bd, hp, hq, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, hr, hs, ht, hu, hv, hw int32
	var j7, hx, hy, hz, hA, hB, hC, j8, hD, j9, hE, ka int32
	var kb, kc, kd, ke, kf, kg int64
	hF = l3
	hG = l4
	base.MemoryCopy(m, l0, int32(17089216), int32(1612))
	*(*uint8)(unsafe.Add(a, uint32(l0+193))) = uint8(hG)
	*(*uint8)(unsafe.Add(a, uint32(l0+192))) = uint8(hF)
	be = 12
	*(*int32)(unsafe.Add(a, uint32(l0+be))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 19624704
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1+be)))
	if l0 != b {
		c = b + 28
		A = b + 156
		hH = *(*int32)(unsafe.Add(a, uint32(A)))
		C = hH
		for {
			if 0 < C {
				cr = C
			} else {
				hI = *(*int32)(unsafe.Add(a, uint32(b+88)))
				hJ = *(*int32)(unsafe.Add(a, uint32(b+84)))
				hK = *(*int32)(unsafe.Add(a, uint32(b+80)))
				hL = *(*int32)(unsafe.Add(a, uint32(b+76)))
				hM = *(*int32)(unsafe.Add(a, uint32(b+72)))
				hN = *(*int32)(unsafe.Add(a, uint32(b+68)))
				hO = *(*int32)(unsafe.Add(a, uint32(b+64)))
				hP = *(*int32)(unsafe.Add(a, uint32(b+60)))
				hQ = *(*int32)(unsafe.Add(a, uint32(b+56)))
				hR = *(*int32)(unsafe.Add(a, uint32(b+52)))
				hS = *(*int32)(unsafe.Add(a, uint32(b+48)))
				hT = *(*int32)(unsafe.Add(a, uint32(b+44)))
				hU = *(*int32)(unsafe.Add(a, uint32(b+40)))
				hV = *(*int32)(unsafe.Add(a, uint32(b+36)))
				hW = *(*int32)(unsafe.Add(a, uint32(b+32)))
				hX = *(*int32)(unsafe.Add(a, uint32(c)))
				bf = hI
				bg = hJ
				bh = hK
				bi = hL
				bj = hM
				bk = hN
				bl = hO
				bm = hP
				D = hQ
				E = hR
				F = hS
				G = hT
				bn = hU
				bo = hV
				bp = hW
				bq = hX
				br = -2
				for {
					bs = bn + D
					d = 16
					bt = base.I32_rotl(bf^bs, d)
					bu = bt + bj
					e = 12
					bv = base.I32_rotl(bu^D, e)
					bw = bv + bs
					bx = bq + G
					by = base.I32_rotl(bi^bx, d)
					bz = by + bm
					bA = base.I32_rotl(bz^G, e)
					bB = bA + bx
					f = 8
					bC = base.I32_rotl(bB^by, f)
					bD = bC + bz
					g = 7
					bE = base.I32_rotl(bD^bA, g)
					bF = bw + bE
					bG = bo + E
					bH = base.I32_rotl(bg^bG, d)
					bI = bH + bk
					bJ = base.I32_rotl(bI^E, e)
					bK = bJ + bG
					bL = base.I32_rotl(bK^bH, f)
					bM = base.I32_rotl(bF^bL, d)
					bN = bp + F
					bO = base.I32_rotl(bh^bN, d)
					bP = bO + bl
					bQ = base.I32_rotl(bP^F, e)
					bR = bQ + bN
					bS = base.I32_rotl(bR^bO, f)
					bT = bS + bP
					bU = bM + bT
					bV = base.I32_rotl(bU^bE, e)
					H = bV + bF
					I = base.I32_rotl(H^bM, f)
					J = I + bU
					bW = base.I32_rotl(J^bV, g)
					bX = base.I32_rotl(bw^bt, f)
					bY = bX + bu
					bZ = base.I32_rotl(bY^bv, g)
					b0 = bZ + bK
					b1 = base.I32_rotl(b0^bS, d)
					b2 = b1 + bD
					b3 = base.I32_rotl(b2^bZ, e)
					K = b3 + b0
					L = base.I32_rotl(K^b1, f)
					N = L + b2
					b4 = base.I32_rotl(N^b3, g)
					b5 = bL + bI
					b6 = base.I32_rotl(b5^bJ, g)
					b7 = b6 + bR
					b8 = base.I32_rotl(b7^bC, d)
					b9 = bY + b8
					ca = base.I32_rotl(b9^b6, e)
					O = ca + b7
					P = base.I32_rotl(O^b8, f)
					Q = P + b9
					cb = base.I32_rotl(Q^ca, g)
					cc = base.I32_rotl(bT^bQ, g)
					cd = cc + bB
					ce = base.I32_rotl(bX^cd, d)
					cf = ce + b5
					cg = base.I32_rotl(cf^cc, e)
					R = cg + cd
					S = base.I32_rotl(R^ce, f)
					T = S + cf
					ch = base.I32_rotl(T^cg, g)
					ci = br + 2
					if uint32(ci) < 18 {
						bf = S
						bg = I
						bh = L
						bi = P
						bj = Q
						bk = T
						bl = J
						bm = N
						D = b4
						E = cb
						F = ch
						G = bW
						bn = H
						bo = K
						bp = O
						bq = R
						br = ci
						continue
					}
					break
					break
				}
				hY = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(b+92))) = hY + R
				hZ = *(*int32)(unsafe.Add(a, uint32(b+32)))
				*(*int32)(unsafe.Add(a, uint32(b+96))) = hZ + O
				h0 = *(*int32)(unsafe.Add(a, uint32(b+36)))
				*(*int32)(unsafe.Add(a, uint32(b+100))) = h0 + K
				h1 = *(*int32)(unsafe.Add(a, uint32(b+40)))
				*(*int32)(unsafe.Add(a, uint32(b+104))) = h1 + H
				h2 = *(*int32)(unsafe.Add(a, uint32(b+44)))
				*(*int32)(unsafe.Add(a, uint32(b+108))) = h2 + bW
				h3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
				*(*int32)(unsafe.Add(a, uint32(b+112))) = h3 + ch
				h4 = *(*int32)(unsafe.Add(a, uint32(b+52)))
				*(*int32)(unsafe.Add(a, uint32(b+116))) = h4 + cb
				h5 = *(*int32)(unsafe.Add(a, uint32(b+56)))
				*(*int32)(unsafe.Add(a, uint32(b+120))) = h5 + b4
				h6 = *(*int32)(unsafe.Add(a, uint32(b+60)))
				*(*int32)(unsafe.Add(a, uint32(b+124))) = h6 + N
				h7 = *(*int32)(unsafe.Add(a, uint32(b+64)))
				*(*int32)(unsafe.Add(a, uint32(b+128))) = h7 + J
				*(*int32)(unsafe.Add(a, uint32(b+156))) = 16
				h8 = *(*int32)(unsafe.Add(a, uint32(b+68)))
				*(*int32)(unsafe.Add(a, uint32(b+132))) = h8 + T
				h9 = *(*int32)(unsafe.Add(a, uint32(b+72)))
				*(*int32)(unsafe.Add(a, uint32(b+136))) = h9 + Q
				cj = b + 76
				ck = *(*int32)(unsafe.Add(a, uint32(cj)))
				cl = ck + 1
				*(*int32)(unsafe.Add(a, uint32(cj))) = cl
				*(*int32)(unsafe.Add(a, uint32(b+140))) = ck + P
				cm = b + 80
				cn = *(*int32)(unsafe.Add(a, uint32(cm)))
				*(*int32)(unsafe.Add(a, uint32(b+144))) = cn + L
				co = *(*int32)(unsafe.Add(a, uint32(b+84)))
				*(*int32)(unsafe.Add(a, uint32(b+148))) = co + I
				ia = *(*int32)(unsafe.Add(a, uint32(b+88)))
				*(*int32)(unsafe.Add(a, uint32(b+152))) = ia + S
				if cl != 0 {
				} else {
					cp = cn + 1
					*(*int32)(unsafe.Add(a, uint32(cm))) = cp
					if cp != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b+84))) = co + 1
					}
				}
				cq = 16
				*(*int32)(unsafe.Add(a, uint32(A))) = cq
				cr = cq
			}
			cs = b + 92 + (16-cr)<<2
			ct = *(*int32)(unsafe.Add(a, uint32(cs)))
			cu = 0
			*(*int32)(unsafe.Add(a, uint32(cs))) = cu
			ib = *(*int32)(unsafe.Add(a, uint32(A)))
			cv = ib + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = cv
			if ct == cu {
				C = cv
				continue
			}
			break
			break
		}
		z = l0 + 28
		cw = 0
		base.MemoryFill(m, z, cw, int32(136))
		cx = 160
		ic = int32(*(*uint8)(unsafe.Add(a, uint32(b+cx))))
		*(*uint8)(unsafe.Add(a, uint32(l0+cx))) = uint8(ic)
		kb = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(z))) = kb
		cy = l0 + 36
		kc = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(cy))) = kc
		cz = l0 + 44
		kd = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(cz))) = kd
		cA = l0 + 52
		ke = *(*int64)(unsafe.Add(a, uint32(c)+24))
		*(*int64)(unsafe.Add(a, uint32(cA))) = ke
		cB = l0 + 60
		kf = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(cB))) = kf
		cC = l0 + 68
		kg = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(cC))) = kg
		cD = l0 + 88
		*(*int32)(unsafe.Add(a, uint32(cD))) = cw
		cE = ct ^ z
		*(*int32)(unsafe.Add(a, uint32(l0+84))) = cE
		id = *(*int32)(unsafe.Add(a, uint32(cD)))
		ie = *(*int32)(unsafe.Add(a, uint32(l0+80)))
		ig = *(*int32)(unsafe.Add(a, uint32(l0+76)))
		ih = *(*int32)(unsafe.Add(a, uint32(l0+72)))
		ii = *(*int32)(unsafe.Add(a, uint32(cC)))
		ij = *(*int32)(unsafe.Add(a, uint32(l0+64)))
		ik = *(*int32)(unsafe.Add(a, uint32(cB)))
		il = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		im = *(*int32)(unsafe.Add(a, uint32(cA)))
		in = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		io = *(*int32)(unsafe.Add(a, uint32(cz)))
		ip = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		iq = *(*int32)(unsafe.Add(a, uint32(cy)))
		ir = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		is = *(*int32)(unsafe.Add(a, uint32(z)))
		cF = id
		cG = cE
		cH = ie
		cI = ig
		cJ = ih
		cK = ii
		cL = ij
		cM = ik
		U = il
		V = im
		W = in
		X = io
		cN = ip
		cO = iq
		cP = ir
		cQ = is
		cR = -2
		for {
			cS = cN + U
			h = 16
			cT = base.I32_rotl(cF^cS, h)
			cU = cT + cJ
			i = 12
			cV = base.I32_rotl(cU^U, i)
			cW = cV + cS
			cX = cQ + X
			cY = base.I32_rotl(cI^cX, h)
			cZ = cY + cM
			c0 = base.I32_rotl(cZ^X, i)
			c1 = c0 + cX
			j = 8
			c2 = base.I32_rotl(c1^cY, j)
			c3 = c2 + cZ
			k = 7
			c4 = base.I32_rotl(c3^c0, k)
			c5 = cW + c4
			c6 = cO + V
			c7 = base.I32_rotl(cG^c6, h)
			c8 = c7 + cK
			c9 = base.I32_rotl(c8^V, i)
			da = c9 + c6
			db = base.I32_rotl(da^c7, j)
			dc = base.I32_rotl(c5^db, h)
			dd = cP + W
			de = base.I32_rotl(cH^dd, h)
			df = de + cL
			dg = base.I32_rotl(df^W, i)
			dh = dg + dd
			di = base.I32_rotl(dh^de, j)
			dj = di + df
			dk = dc + dj
			dl = base.I32_rotl(dk^c4, i)
			Y = dl + c5
			Z = base.I32_rotl(Y^dc, j)
			aa = Z + dk
			dm = base.I32_rotl(aa^dl, k)
			dn = base.I32_rotl(cW^cT, j)
			do = dn + cU
			dp = base.I32_rotl(do^cV, k)
			dq = dp + da
			dr = base.I32_rotl(dq^di, h)
			ds = dr + c3
			dt = base.I32_rotl(ds^dp, i)
			ab = dt + dq
			ac = base.I32_rotl(ab^dr, j)
			ad = ac + ds
			du = base.I32_rotl(ad^dt, k)
			dv = db + c8
			dw = base.I32_rotl(dv^c9, k)
			dx = dw + dh
			dy = base.I32_rotl(dx^c2, h)
			dz = do + dy
			dA = base.I32_rotl(dz^dw, i)
			ae = dA + dx
			af = base.I32_rotl(ae^dy, j)
			ag = af + dz
			dB = base.I32_rotl(ag^dA, k)
			dC = base.I32_rotl(dj^dg, k)
			dD = dC + c1
			dE = base.I32_rotl(dn^dD, h)
			dF = dE + dv
			dG = base.I32_rotl(dF^dC, i)
			ah = dG + dD
			ai = base.I32_rotl(ah^dE, j)
			aj = ai + dF
			dH = base.I32_rotl(aj^dG, k)
			dI = cR + 2
			if uint32(dI) < 18 {
				cF = ai
				cG = Z
				cH = ac
				cI = af
				cJ = ag
				cK = aj
				cL = aa
				cM = ad
				U = du
				V = dB
				W = dH
				X = dm
				cN = Y
				cO = ab
				cP = ae
				cQ = ah
				cR = dI
				continue
			}
			break
			break
		}
		it = *(*int32)(unsafe.Add(a, uint32(z)))
		*(*int32)(unsafe.Add(a, uint32(l0+92))) = it + ah
		iu = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		*(*int32)(unsafe.Add(a, uint32(l0+96))) = iu + ae
		iv = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		*(*int32)(unsafe.Add(a, uint32(l0+100))) = iv + ab
		iw = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		*(*int32)(unsafe.Add(a, uint32(l0+104))) = iw + Y
		ix = *(*int32)(unsafe.Add(a, uint32(l0+44)))
		*(*int32)(unsafe.Add(a, uint32(l0+108))) = ix + dm
		iy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		*(*int32)(unsafe.Add(a, uint32(l0+112))) = iy + dH
		iz = *(*int32)(unsafe.Add(a, uint32(l0+52)))
		*(*int32)(unsafe.Add(a, uint32(l0+116))) = iz + dB
		iA = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		*(*int32)(unsafe.Add(a, uint32(l0+120))) = iA + du
		iB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		*(*int32)(unsafe.Add(a, uint32(l0+124))) = iB + ad
		iC = *(*int32)(unsafe.Add(a, uint32(l0+64)))
		*(*int32)(unsafe.Add(a, uint32(l0+128))) = iC + aa
		*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
		iD = *(*int32)(unsafe.Add(a, uint32(l0+68)))
		*(*int32)(unsafe.Add(a, uint32(l0+132))) = iD + aj
		iE = *(*int32)(unsafe.Add(a, uint32(l0+72)))
		*(*int32)(unsafe.Add(a, uint32(l0+136))) = iE + ag
		dJ = l0 + 76
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
		dL = dK + 1
		*(*int32)(unsafe.Add(a, uint32(dJ))) = dL
		*(*int32)(unsafe.Add(a, uint32(l0+140))) = dK + af
		dM = l0 + 80
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		*(*int32)(unsafe.Add(a, uint32(l0+144))) = dN + ac
		dO = *(*int32)(unsafe.Add(a, uint32(l0+84)))
		*(*int32)(unsafe.Add(a, uint32(l0+148))) = dO + Z
		iF = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		*(*int32)(unsafe.Add(a, uint32(l0+152))) = iF + ai
		if dL != 0 {
		} else {
			dP = dN + 1
			*(*int32)(unsafe.Add(a, uint32(dM))) = dP
			if dP != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0+84))) = dO + 1
			}
		}
	} else {
		Fn2496(m, l0+28)
		a = m.M
	}
	ak = l0 + 92
	y = l0 + 28
	B = l0 + 156
	iG = *(*int32)(unsafe.Add(a, uint32(B)))
	al = iG
	for {
		if 0 < al {
			e2 = al
		} else {
			iH = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			iI = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			iJ = *(*int32)(unsafe.Add(a, uint32(l0+80)))
			iK = *(*int32)(unsafe.Add(a, uint32(l0+76)))
			iL = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			iM = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			iN = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			iO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			iP = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			iQ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			iR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			iS = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			iT = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			iU = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			iV = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			iW = *(*int32)(unsafe.Add(a, uint32(y)))
			dQ = iH
			dR = iI
			dS = iJ
			dT = iK
			dU = iL
			dV = iM
			dW = iN
			dX = iO
			am = iP
			an = iQ
			ao = iR
			ap = iS
			dY = iT
			dZ = iU
			d0 = iV
			d1 = iW
			d2 = -2
			for {
				d3 = dY + am
				l = 16
				d4 = base.I32_rotl(dQ^d3, l)
				d5 = d4 + dU
				n = 12
				d6 = base.I32_rotl(d5^am, n)
				d7 = d6 + d3
				d8 = d1 + ap
				d9 = base.I32_rotl(dT^d8, l)
				ea = d9 + dX
				eb = base.I32_rotl(ea^ap, n)
				ec = eb + d8
				o = 8
				ed = base.I32_rotl(ec^d9, o)
				ee = ed + ea
				p = 7
				ef = base.I32_rotl(ee^eb, p)
				eg = d7 + ef
				eh = dZ + an
				ei = base.I32_rotl(dR^eh, l)
				ej = ei + dV
				ek = base.I32_rotl(ej^an, n)
				el = ek + eh
				em = base.I32_rotl(el^ei, o)
				en = base.I32_rotl(eg^em, l)
				eo = d0 + ao
				ep = base.I32_rotl(dS^eo, l)
				eq = ep + dW
				er = base.I32_rotl(eq^ao, n)
				es = er + eo
				et = base.I32_rotl(es^ep, o)
				eu = et + eq
				ev = en + eu
				ew = base.I32_rotl(ev^ef, n)
				aq = ew + eg
				ar = base.I32_rotl(aq^en, o)
				as = ar + ev
				ex = base.I32_rotl(as^ew, p)
				ey = base.I32_rotl(d7^d4, o)
				ez = ey + d5
				eA = base.I32_rotl(ez^d6, p)
				eB = eA + el
				eC = base.I32_rotl(eB^et, l)
				eD = eC + ee
				eE = base.I32_rotl(eD^eA, n)
				at = eE + eB
				au = base.I32_rotl(at^eC, o)
				av = au + eD
				eF = base.I32_rotl(av^eE, p)
				eG = em + ej
				eH = base.I32_rotl(eG^ek, p)
				eI = eH + es
				eJ = base.I32_rotl(eI^ed, l)
				eK = ez + eJ
				eL = base.I32_rotl(eK^eH, n)
				aw = eL + eI
				ax = base.I32_rotl(aw^eJ, o)
				ay = ax + eK
				eM = base.I32_rotl(ay^eL, p)
				eN = base.I32_rotl(eu^er, p)
				eO = eN + ec
				eP = base.I32_rotl(ey^eO, l)
				eQ = eP + eG
				eR = base.I32_rotl(eQ^eN, n)
				az = eR + eO
				aA = base.I32_rotl(az^eP, o)
				aB = aA + eQ
				eS = base.I32_rotl(aB^eR, p)
				eT = d2 + 2
				if uint32(eT) < 18 {
					dQ = aA
					dR = ar
					dS = au
					dT = ax
					dU = ay
					dV = aB
					dW = as
					dX = av
					am = eF
					an = eM
					ao = eS
					ap = ex
					dY = aq
					dZ = at
					d0 = aw
					d1 = az
					d2 = eT
					continue
				}
				break
				break
			}
			iX = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(l0+92))) = iX + az
			iY = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			*(*int32)(unsafe.Add(a, uint32(l0+96))) = iY + aw
			iZ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			*(*int32)(unsafe.Add(a, uint32(l0+100))) = iZ + at
			i0 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			*(*int32)(unsafe.Add(a, uint32(l0+104))) = i0 + aq
			i1 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			*(*int32)(unsafe.Add(a, uint32(l0+108))) = i1 + ex
			i2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			*(*int32)(unsafe.Add(a, uint32(l0+112))) = i2 + eS
			i3 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			*(*int32)(unsafe.Add(a, uint32(l0+116))) = i3 + eM
			i4 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			*(*int32)(unsafe.Add(a, uint32(l0+120))) = i4 + eF
			i5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			*(*int32)(unsafe.Add(a, uint32(l0+124))) = i5 + av
			i6 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			*(*int32)(unsafe.Add(a, uint32(l0+128))) = i6 + as
			*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
			i7 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			*(*int32)(unsafe.Add(a, uint32(l0+132))) = i7 + aB
			i8 = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			*(*int32)(unsafe.Add(a, uint32(l0+136))) = i8 + ay
			eU = l0 + 76
			eV = *(*int32)(unsafe.Add(a, uint32(eU)))
			eW = eV + 1
			*(*int32)(unsafe.Add(a, uint32(eU))) = eW
			*(*int32)(unsafe.Add(a, uint32(l0+140))) = eV + ax
			eX = l0 + 80
			eY = *(*int32)(unsafe.Add(a, uint32(eX)))
			*(*int32)(unsafe.Add(a, uint32(l0+144))) = eY + au
			eZ = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			*(*int32)(unsafe.Add(a, uint32(l0+148))) = eZ + ar
			i9 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			*(*int32)(unsafe.Add(a, uint32(l0+152))) = i9 + aA
			if eW != 0 {
			} else {
				e0 = eY + 1
				*(*int32)(unsafe.Add(a, uint32(eX))) = e0
				if e0 != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+84))) = eZ + 1
				}
			}
			e1 = 16
			*(*int32)(unsafe.Add(a, uint32(B))) = e1
			e2 = e1
		}
		e3 = ak + (16-e2)<<2
		e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
		e5 = 0
		*(*int32)(unsafe.Add(a, uint32(e3))) = e5
		ja = *(*int32)(unsafe.Add(a, uint32(B)))
		aC = ja + -1
		*(*int32)(unsafe.Add(a, uint32(B))) = aC
		if e4 == e5 {
			al = aC
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e4 | 1
	aD = l0 + 156
	aE = aC
	for {
		if 0 < aE {
			gi = aE
		} else {
			jb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			jc = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			jd = *(*int32)(unsafe.Add(a, uint32(l0+80)))
			je = *(*int32)(unsafe.Add(a, uint32(l0+76)))
			jf = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			jg = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			jh = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			ji = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			jj = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			jk = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			jl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			jm = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			jn = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			jo = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			jp = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			jq = *(*int32)(unsafe.Add(a, uint32(y)))
			e6 = jb
			e7 = jc
			e8 = jd
			e9 = je
			fa = jf
			fb = jg
			fc = jh
			fd = ji
			aF = jj
			aG = jk
			aH = jl
			aI = jm
			fe = jn
			ff = jo
			fg = jp
			fh = jq
			fi = -2
			for {
				fj = fe + aF
				q = 16
				fk = base.I32_rotl(e6^fj, q)
				fl = fk + fa
				r = 12
				fm = base.I32_rotl(fl^aF, r)
				fn = fm + fj
				fo = fh + aI
				fp = base.I32_rotl(e9^fo, q)
				fq = fp + fd
				fr = base.I32_rotl(fq^aI, r)
				fs = fr + fo
				s = 8
				ft = base.I32_rotl(fs^fp, s)
				fu = ft + fq
				t = 7
				fv = base.I32_rotl(fu^fr, t)
				fw = fn + fv
				fx = ff + aG
				fy = base.I32_rotl(e7^fx, q)
				fz = fy + fb
				fA = base.I32_rotl(fz^aG, r)
				fB = fA + fx
				fC = base.I32_rotl(fB^fy, s)
				fD = base.I32_rotl(fw^fC, q)
				fE = fg + aH
				fF = base.I32_rotl(e8^fE, q)
				fG = fF + fc
				fH = base.I32_rotl(fG^aH, r)
				fI = fH + fE
				fJ = base.I32_rotl(fI^fF, s)
				fK = fJ + fG
				fL = fD + fK
				fM = base.I32_rotl(fL^fv, r)
				aJ = fM + fw
				aK = base.I32_rotl(aJ^fD, s)
				aL = aK + fL
				fN = base.I32_rotl(aL^fM, t)
				fO = base.I32_rotl(fn^fk, s)
				fP = fO + fl
				fQ = base.I32_rotl(fP^fm, t)
				fR = fQ + fB
				fS = base.I32_rotl(fR^fJ, q)
				fT = fS + fu
				fU = base.I32_rotl(fT^fQ, r)
				aM = fU + fR
				aN = base.I32_rotl(aM^fS, s)
				aO = aN + fT
				fV = base.I32_rotl(aO^fU, t)
				fW = fC + fz
				fX = base.I32_rotl(fW^fA, t)
				fY = fX + fI
				fZ = base.I32_rotl(fY^ft, q)
				f0 = fP + fZ
				f1 = base.I32_rotl(f0^fX, r)
				aP = f1 + fY
				aQ = base.I32_rotl(aP^fZ, s)
				aR = aQ + f0
				f2 = base.I32_rotl(aR^f1, t)
				f3 = base.I32_rotl(fK^fH, t)
				f4 = f3 + fs
				f5 = base.I32_rotl(fO^f4, q)
				f6 = f5 + fW
				f7 = base.I32_rotl(f6^f3, r)
				aS = f7 + f4
				aT = base.I32_rotl(aS^f5, s)
				aU = aT + f6
				f8 = base.I32_rotl(aU^f7, t)
				f9 = fi + 2
				if uint32(f9) < 18 {
					e6 = aT
					e7 = aK
					e8 = aN
					e9 = aQ
					fa = aR
					fb = aU
					fc = aL
					fd = aO
					aF = fV
					aG = f2
					aH = f8
					aI = fN
					fe = aJ
					ff = aM
					fg = aP
					fh = aS
					fi = f9
					continue
				}
				break
				break
			}
			jr = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(l0+92))) = jr + aS
			js = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			*(*int32)(unsafe.Add(a, uint32(l0+96))) = js + aP
			jt = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			*(*int32)(unsafe.Add(a, uint32(l0+100))) = jt + aM
			ju = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			*(*int32)(unsafe.Add(a, uint32(l0+104))) = ju + aJ
			jv = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			*(*int32)(unsafe.Add(a, uint32(l0+108))) = jv + fN
			jw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			*(*int32)(unsafe.Add(a, uint32(l0+112))) = jw + f8
			jx = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			*(*int32)(unsafe.Add(a, uint32(l0+116))) = jx + f2
			jy = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			*(*int32)(unsafe.Add(a, uint32(l0+120))) = jy + fV
			jz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			*(*int32)(unsafe.Add(a, uint32(l0+124))) = jz + aO
			jA = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			*(*int32)(unsafe.Add(a, uint32(l0+128))) = jA + aL
			*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
			jB = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			*(*int32)(unsafe.Add(a, uint32(l0+132))) = jB + aU
			jC = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			*(*int32)(unsafe.Add(a, uint32(l0+136))) = jC + aR
			ga = l0 + 76
			gb = *(*int32)(unsafe.Add(a, uint32(ga)))
			gc = gb + 1
			*(*int32)(unsafe.Add(a, uint32(ga))) = gc
			*(*int32)(unsafe.Add(a, uint32(l0+140))) = gb + aQ
			gd = l0 + 80
			ge = *(*int32)(unsafe.Add(a, uint32(gd)))
			*(*int32)(unsafe.Add(a, uint32(l0+144))) = ge + aN
			gf = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			*(*int32)(unsafe.Add(a, uint32(l0+148))) = gf + aK
			jD = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			*(*int32)(unsafe.Add(a, uint32(l0+152))) = jD + aT
			if gc != 0 {
			} else {
				gg = ge + 1
				*(*int32)(unsafe.Add(a, uint32(gd))) = gg
				if gg != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+84))) = gf + 1
				}
			}
			gh = 16
			*(*int32)(unsafe.Add(a, uint32(aD))) = gh
			gi = gh
		}
		gj = ak + (16-gi)<<2
		gk = *(*int32)(unsafe.Add(a, uint32(gj)))
		gl = 0
		*(*int32)(unsafe.Add(a, uint32(gj))) = gl
		jE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aV = jE + -1
		*(*int32)(unsafe.Add(a, uint32(aD))) = aV
		if gk == gl {
			aE = aV
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = gk
	aW = l0 + 156
	aX = aV
	for {
		if 0 < aX {
			hz = aX
		} else {
			jF = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			jG = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			jH = *(*int32)(unsafe.Add(a, uint32(l0+80)))
			jI = *(*int32)(unsafe.Add(a, uint32(l0+76)))
			jJ = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			jK = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			jL = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			jM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			jN = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			jO = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			jP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			jQ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			jR = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			jS = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			jT = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			jU = *(*int32)(unsafe.Add(a, uint32(y)))
			gm = jF
			gn = jG
			gp = jH
			gq = jI
			gr = jJ
			gs = jK
			gt = jL
			gu = jM
			aY = jN
			aZ = jO
			a0 = jP
			a1 = jQ
			gv = jR
			gw = jS
			gx = jT
			gy = jU
			gz = -2
			for {
				gA = gv + aY
				u = 16
				gB = base.I32_rotl(gm^gA, u)
				gC = gB + gr
				v = 12
				gD = base.I32_rotl(gC^aY, v)
				gE = gD + gA
				gF = gy + a1
				gG = base.I32_rotl(gq^gF, u)
				gH = gG + gu
				gI = base.I32_rotl(gH^a1, v)
				gJ = gI + gF
				w = 8
				gK = base.I32_rotl(gJ^gG, w)
				gL = gK + gH
				x = 7
				gM = base.I32_rotl(gL^gI, x)
				gN = gE + gM
				gO = gw + aZ
				gP = base.I32_rotl(gn^gO, u)
				gQ = gP + gs
				gR = base.I32_rotl(gQ^aZ, v)
				gS = gR + gO
				gT = base.I32_rotl(gS^gP, w)
				gU = base.I32_rotl(gN^gT, u)
				gV = gx + a0
				gW = base.I32_rotl(gp^gV, u)
				gX = gW + gt
				gY = base.I32_rotl(gX^a0, v)
				gZ = gY + gV
				g0 = base.I32_rotl(gZ^gW, w)
				g1 = g0 + gX
				g2 = gU + g1
				g3 = base.I32_rotl(g2^gM, v)
				a2 = g3 + gN
				a3 = base.I32_rotl(a2^gU, w)
				a4 = a3 + g2
				g4 = base.I32_rotl(a4^g3, x)
				g5 = base.I32_rotl(gE^gB, w)
				g6 = g5 + gC
				g7 = base.I32_rotl(g6^gD, x)
				g8 = g7 + gS
				g9 = base.I32_rotl(g8^g0, u)
				ha = g9 + gL
				hb = base.I32_rotl(ha^g7, v)
				a5 = hb + g8
				a6 = base.I32_rotl(a5^g9, w)
				a7 = a6 + ha
				hc = base.I32_rotl(a7^hb, x)
				hd = gT + gQ
				he = base.I32_rotl(hd^gR, x)
				hf = he + gZ
				hg = base.I32_rotl(hf^gK, u)
				hh = g6 + hg
				hi = base.I32_rotl(hh^he, v)
				a8 = hi + hf
				a9 = base.I32_rotl(a8^hg, w)
				ba = a9 + hh
				hj = base.I32_rotl(ba^hi, x)
				hk = base.I32_rotl(g1^gY, x)
				hl = hk + gJ
				hm = base.I32_rotl(g5^hl, u)
				hn = hm + hd
				ho = base.I32_rotl(hn^hk, v)
				bb = ho + hl
				bc = base.I32_rotl(bb^hm, w)
				bd = bc + hn
				hp = base.I32_rotl(bd^ho, x)
				hq = gz + 2
				if uint32(hq) < 18 {
					gm = bc
					gn = a3
					gp = a6
					gq = a9
					gr = ba
					gs = bd
					gt = a4
					gu = a7
					aY = hc
					aZ = hj
					a0 = hp
					a1 = g4
					gv = a2
					gw = a5
					gx = a8
					gy = bb
					gz = hq
					continue
				}
				break
				break
			}
			jV = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(l0+92))) = jV + bb
			jW = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			*(*int32)(unsafe.Add(a, uint32(l0+96))) = jW + a8
			jX = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			*(*int32)(unsafe.Add(a, uint32(l0+100))) = jX + a5
			jY = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			*(*int32)(unsafe.Add(a, uint32(l0+104))) = jY + a2
			jZ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			*(*int32)(unsafe.Add(a, uint32(l0+108))) = jZ + g4
			j0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			*(*int32)(unsafe.Add(a, uint32(l0+112))) = j0 + hp
			j1 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			*(*int32)(unsafe.Add(a, uint32(l0+116))) = j1 + hj
			j2 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			*(*int32)(unsafe.Add(a, uint32(l0+120))) = j2 + hc
			j3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			*(*int32)(unsafe.Add(a, uint32(l0+124))) = j3 + a7
			j4 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			*(*int32)(unsafe.Add(a, uint32(l0+128))) = j4 + a4
			*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
			j5 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			*(*int32)(unsafe.Add(a, uint32(l0+132))) = j5 + bd
			j6 = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			*(*int32)(unsafe.Add(a, uint32(l0+136))) = j6 + ba
			hr = l0 + 76
			hs = *(*int32)(unsafe.Add(a, uint32(hr)))
			ht = hs + 1
			*(*int32)(unsafe.Add(a, uint32(hr))) = ht
			*(*int32)(unsafe.Add(a, uint32(l0+140))) = hs + a9
			hu = l0 + 80
			hv = *(*int32)(unsafe.Add(a, uint32(hu)))
			*(*int32)(unsafe.Add(a, uint32(l0+144))) = hv + a6
			hw = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			*(*int32)(unsafe.Add(a, uint32(l0+148))) = hw + a3
			j7 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			*(*int32)(unsafe.Add(a, uint32(l0+152))) = j7 + bc
			if ht != 0 {
			} else {
				hx = hv + 1
				*(*int32)(unsafe.Add(a, uint32(hu))) = hx
				if hx != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+84))) = hw + 1
				}
			}
			hy = 16
			*(*int32)(unsafe.Add(a, uint32(aW))) = hy
			hz = hy
		}
		hA = ak + (16-hz)<<2
		hB = *(*int32)(unsafe.Add(a, uint32(hA)))
		hC = 0
		*(*int32)(unsafe.Add(a, uint32(hA))) = hC
		j8 = *(*int32)(unsafe.Add(a, uint32(aW)))
		hD = j8 + -1
		*(*int32)(unsafe.Add(a, uint32(aW))) = hD
		if hB == hC {
			aX = hD
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = hB
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hE = j9 + 16
	ka = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0+188))) = ka
	return
}
func Fn2637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, ah, o, d, ai, aj, v, ak, w, al, x, y, am, an, p, g int32
	var ao, ap, z, aq, A, ar, B, C, as, at, q, b, au, av, u, D int32
	var aw, E, ax, F, G, ay, H, r, I, J, K, L, N, O, az, P int32
	var h, Q, s, t, aA, aB, R, i, j, c, k, S, T, aC, e, U int32
	var aD, V, W, aE, X, aF, aG, aH, aI, aJ, f, aK, l, Y, Z, aL int32
	var aa, ab, ac, aM, ad, ae, af, n int32
	_ = aJ
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = m.G0
	o = ah - 16
	m.G0 = o
	d = Fn1789(m, ag, o+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ai == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aj, 16876685)
	a = m.M
j:
	m.G0 = o + 16
	if d != -1 {
		goto k
	}
	v = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if w == v {
		x = v
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = al
l:
	if x != 0 {
		goto d
	}
k:
	y = 12
	am = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	an = m.G0
	p = an - 16
	m.G0 = p
	g = Fn1789(m, am, p+y)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ao == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ap, 16876685)
	a = m.M
m:
	m.G0 = p + 16
	if g != -1 {
		goto n
	}
	z = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if A == z {
		B = z
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = ar
o:
	if B != 0 {
		goto d
	}
n:
	C = 16
	as = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	at = m.G0
	q = at - C
	m.G0 = q
	b = Fn1789(m, as, q+12)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if au == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, av, 16876685)
	a = m.M
p:
	m.G0 = q + 16
	if b == -2147483648 {
		goto a
	}
	u = 0 - b
	if b != -1 {
		goto q
	}
	D = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if E == D {
		F = D
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ax
r:
	if F != 0 {
		goto d
	}
s:
	if uint32(d^2147483647) < uint32(u) {
		goto a
	}
	K = 0
	if d <= g {
		h = K
		goto e
	}
	if -1 < b {
		h = K
		goto e
	}
	L = d
	N = g
	O = u
t:
	az = base.I32_div_u_s(L+(N^-1), O)
	P = az + 1
	if P < 0 {
		goto a
	}
	h = P
e:
	Q = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	if t == Q {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46]))) = aB + -1
	Fn2386(m, t)
	a = m.M
	i = t
v:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = h
	*(*int32)(unsafe.Add(a, uint32(i+12))) = u
	*(*int32)(unsafe.Add(a, uint32(i+8))) = d - b + h*b
	return i
b:
	return n
a:
	j = 0
	c = Fn2328(m, 19633056)
	a = m.M
	if c == j {
		n = j
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
w:
	T = 16
	*(*int32)(unsafe.Add(a, uint32(c+T))) = k
	aC = m.G0
	e = aC - T
	m.G0 = e
	U = Fn540(m, k, 19674576, 4)
	a = m.M
	if U != 19620436 {
		f = U
		goto x
	}
	aD = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = W
	if W != 0 {
		goto g
	}
	Fn2323(m, 19620436)
	a = m.M
g:
	aE = *(*int32)(unsafe.Add(a, _consts[44]))
	X = 12
	aF = *(*int32)(unsafe.Add(a, uint32(aE+X)))
	aG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+X)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = Fn4454(m, aI, 17025835, e)
	a = m.M
	f = aD
x:
	m.G0 = e + 16
	if f == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = Fn548(m, f, aK)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	if l == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = Fn547(m, aL, l)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aa
	if aa == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ad = Fn571(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ad
	if ad == 0 {
		goto c
	}
	return c
d:
	G = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ay + 88
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if r == G {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	if J != 0 {
		goto f
	}
	Fn2323(m, r)
	a = m.M
f:
	goto a
q:
	if b < 1 {
		goto s
	}
	if uint32(d^-2147483648) < uint32(b) {
		goto a
	}
	if g <= d {
		h = 0
		goto e
	}
	L = g
	N = d
	O = b
	goto t
u:
	R = Fn2328(m, 19632768)
	a = m.M
	if R == 0 {
		n = Q
		goto b
	}
	i = R
	goto v
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		n = j
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		n = j
		goto b
	}
	Fn2323(m, c)
	a = m.M
	n = j
	goto b
}
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, o, n, Z, p, w, x, h, y, q, i, aa, ab, z, j, ac int32
	var ad, r, ae, af, s, ag, d, ah, ai, aj, A, ak, al, e, am, an int32
	var ao, B, ap, g, f, t, aq, ar, C, D, E, as, at, k, F, c int32
	var G, u, H, I, au, av, J, K, b, L, aw, N, O, P, Q, R int32
	var S, T, v, U, ax, V, ay, W, X, l int32
	_, _ = ak, ap
	Y = m.G0
	o = Y - 16
	m.G0 = o
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	w = l1 + 16
	x = Z + n
i:
	h = 0
	y = 1
	q = Fn4625(m, w, n, l2, h, 19633788, y, y, h, h, o+8)
	a = m.M
	if q == h {
		l = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		s = i
		goto d
	}
	z = 0
	if x == 1 {
		g = i
		f = z
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if j == 19619644 {
		g = i
		f = z
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&16 == 0 {
		goto j
	}
	g = i
	f = j
b:
	t = 19619644
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(ar+56)))
	if C == aq {
		c = t
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if D == 1 {
		c = t
		goto c
	}
	E = D & -2
	as = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if as == 19605664 {
		goto k
	}
	Fn4503(m, 16937876, 405)
	a = m.M
	k = 0
l:
	if k == 0 {
		c = t
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
m:
	c = k
c:
	G = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&4 == G {
		K = H
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	au = *(*int32)(unsafe.Add(a, uint32(I+16)))
	av = *(*int32)(unsafe.Add(a, uint32(I+12)))
	J = au + av
	K = H + J<<2 + (J+3)&-4 + 4
n:
	b = Fn4589(m, K, (int32(uint32(u)>>14)&1+base.B2i32(u&24 != G))<<3)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < L {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
o:
	Fn2386(m, b)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aw&4 == 0 {
		goto e
	}
	Fn2054(m, b, l0)
	a = m.M
e:
	if b == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	if f == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
f:
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = b + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = v
	U = b + -4
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | ax&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	V = Q + 3824
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = v
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		l = b
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		l = b
		goto a
	}
	Fn2323(m, c)
	a = m.M
	l = b
a:
	m.G0 = o + 16
	return l
g:
	l = 0
	goto a
j:
	al = m.G0
	e = al - 16
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 19619644 {
		goto s
	}
	B = 16896318
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17027534
	*(*int32)(unsafe.Add(a, uint32(e))) = 16869514
	ap = Fn4454(m, am, 16823403, e)
	a = m.M
	m.G0 = e + 16
	goto g
d:
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if s != 19619644 {
		goto u
	}
	A = 16896318
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16869514
	ak = Fn4454(m, ah, 16823403, d)
	a = m.M
	m.G0 = d + 16
	goto g
w:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(r+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 != 0 {
		g = r
		f = 0
		goto b
	}
	s = r
	goto d
h:
	p = l1 + 16
	if p == 0 {
		goto x
	}
	if n == 1 {
		goto w
	}
x:
	w = p
	x = n
	goto i
u:
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	A = aj
	goto v
s:
	an = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+12)))
	B = ao
	goto t
k:
	at = *(*int32)(unsafe.Add(a, uint32(E+52)))
	k = at
	goto l
}
func Fn2707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bo, d, k, u, v, w, ae, af, ag, x, ah, bp, ai, y, z, aj int32
	var c, o, A, ak, al, am, an, bq, br, ao, ap, bs, bt, aq, B, C int32
	var bu, g, bv, ar, p, bw, bx, b, q, as, D, E, at, au, av, F int32
	var aw, by, ax, G, H, ay, az, aA, I, J, aB, aC, aD, K, aE, bz int32
	var aF, L, N, bA, aG, aH, bB, aI, bC, bD, bE, aJ, aK, aL, aM, aN int32
	var O, bF, bG, e, P, Q, bH, aO, bI, aP, bJ, aQ, aR, aS, bK, l int32
	var r, R, bL, aT, bM, s, S, aU, aV, aW, n, T, aX, aY, bN, U int32
	var V, W, X, bO, aZ, h, a0, bP, Y, a1, bQ, f, a2, i, bR, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bS, bd, Z, aa, t, ab, be int32
	var bf, bT, ac, bg, bh, bi, bj, bk, bl, ad, bm, bU, bn, bV, j int32
	bo = m.G0
	d = bo - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 19634640 {
		c = k
		goto j
	}
	if k == 19635216 {
		c = k
		goto j
	}
	u = 19634640
	v = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if v != 0 {
		goto t
	}
	w = k
u:
	if w != u {
		goto v
	}
	z = 1
k:
	if z != 0 {
		goto w
	}
	aj = 19635216
x:
	c = aj
j:
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(c+84)))
	ak = 1
	al = int32(uint32(A)>>14)&ak + base.B2i32(A&24 != o)
	am = 3
	an = al << (uint(am) % 32)
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = (bq + br*ak + am) & -4
	if A&4 == o {
		B = ao
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+444)))
	bs = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	aq = bs + bt
	B = ao + aq<<2 + (aq+3)&-4 + 4
y:
	C = Fn2589(m, B+an)
	a = m.M
	if C != 0 {
		goto z
	}
	bu = Fn4493(m)
	a = m.M
	b = bu
A:
	if b == 0 {
		j = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 19634640 {
		goto c
	}
	if q == 19635216 {
		goto c
	}
	as = 19634640
	D = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if D != 0 {
		goto B
	}
	E = q
C:
	if E != as {
		goto D
	}
	H = 1
l:
	if H != 0 {
		goto c
	}
	ay = l1 + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 19635216
	I = *(*int32)(unsafe.Add(a, uint32(az+172)))
	if I != 0 {
		goto E
	}
	J = az
F:
	if J != aA {
		goto G
	}
	N = 1
m:
	if N == 0 {
		goto H
	}
c:
	bA = Fn2697(m, b, l1)
	a = m.M
	t = bA
d:
	if -1 < t {
		goto I
	}
J:
	ab = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < be {
		j = ab
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	if bf != 0 {
		j = ab
		goto a
	}
	Fn2323(m, b)
	a = m.M
	j = ab
a:
	m.G0 = d + 16
	return j
e:
	z = y
	goto k
t:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if ag < 1 {
		y = af
		goto e
	}
	x = v + 16
	ah = ag
K:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if bp == u {
		goto L
	}
	ai = ah + -1
	if ai == 0 {
		y = af
		goto e
	}
	x = x + 4
	ah = ai
	goto K
M:
	y = 0
	goto e
v:
	ae = *(*int32)(unsafe.Add(a, uint32(w+128)))
	if ae != 0 {
		w = ae
		goto u
	}
	goto M
L:
	z = 1
	goto k
w:
	aj = u
	goto x
z:
	if al == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
N:
	g = C + an
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if bv&64 == 0 {
		goto O
	}
	Fn4586(m, g)
	a = m.M
O:
	ar = B + -8
	if ar == 0 {
		goto P
	}
	base.MemoryFill(m, g+8, int32(0), ar)
P:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = c
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bw != 0 {
		goto Q
	}
	if 1073741823 < p {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
R:
	Fn2386(m, g)
	a = m.M
S:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if bx&4 == 0 {
		goto T
	}
	Fn2054(m, g, c)
	a = m.M
T:
	b = g
	goto A
Q:
	if 1073741823 < p {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
U:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = o
	goto S
I:
	bT = Fn2718(m, b, l0)
	a = m.M
	if -1 < bT {
		goto V
	}
	ac = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		j = ac
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh != 0 {
		j = ac
		goto a
	}
	Fn2323(m, b)
	a = m.M
	j = ac
	goto a
H:
	aG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if aG == 19611248 {
		goto W
	}
	if aG != 19614240 {
		goto X
	}
W:
	aH = 8
	bB = *(*int32)(unsafe.Add(a, uint32(b+aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1+aH)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if (bB+aI)*5 < bC*3 {
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bE = Fn2658(m, b, (bD+aI)<<1)
	a = m.M
	if bE != 0 {
		goto J
	}
Y:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
Z:
	aK = d + 12
	aL = d + 8
	aM = 4
	aN = d + aM
	O = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	if O == 19614240 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bF&536870912 != 0 {
		goto f
	}
	bG = Fn2866(m, O, 19614240)
	a = m.M
	if bG != 0 {
		goto f
	}
	a0 = 0
aa:
	if a0 == 0 {
		t = aJ
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1 + 1
ab:
	bQ = Fn2657(m, b, Y, bP)
	a = m.M
	if bQ == 0 {
		goto Z
	}
	t = -1
	goto d
g:
	H = G
	goto l
B:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if av < 1 {
		G = au
		goto g
	}
	F = D + 16
	aw = av
ac:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if by == as {
		goto ad
	}
	ax = aw + -1
	if ax == 0 {
		G = au
		goto g
	}
	F = F + 4
	aw = ax
	goto ac
ae:
	G = 0
	goto g
D:
	at = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if at != 0 {
		E = at
		goto C
	}
	goto ae
ad:
	H = 1
	goto l
h:
	N = L
	goto m
E:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if aD < 1 {
		L = aC
		goto h
	}
	K = I + 16
	aE = aD
af:
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if bz == aA {
		goto ag
	}
	aF = aE + -1
	if aF == 0 {
		L = aC
		goto h
	}
	K = K + 4
	aE = aF
	goto af
ah:
	L = 0
	goto h
G:
	aB = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if aB != 0 {
		J = aB
		goto F
	}
	goto ah
ag:
	N = 1
	goto m
X:
	f = Fn591(m, l1)
	a = m.M
	if f != 0 {
		goto ai
	}
	aa = -1
n:
	t = aa
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if P == 0 {
		goto aj
	}
	Q = 0
	if e < Q {
		h = Q
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bH <= e {
		h = Q
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aO+5))))
	aP = P + 4
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aQ = 2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aP+bJ<<(uint(aQ)%32)+e))))
	aS = *(*int32)(unsafe.Add(a, uint32(int32(int64(aO)+int64(int32(1)<<(uint(bI)%32)))+aR<<3+20)))
	bK = *(*int32)(unsafe.Add(a, uint32(aP+aR<<(uint(aQ)%32))))
	U = aS + 12
	V = e
	W = bK
	X = aS
o:
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = V + 1
	if aL == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
ak:
	if aN == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = W
al:
	aZ = 1
	if d == 0 {
		h = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	h = aZ
b:
	a0 = h
	goto aa
aj:
	l = 0
	if e < l {
		h = l
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	R = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if R <= e {
		h = l
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	aT = int32(int64(r)+int64(int32(1)<<(uint(bL)%32))) + 20
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	if bM == 0 {
		goto am
	}
	s = aT + e<<3
	S = e
an:
	aU = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if aU != 0 {
		goto ao
	}
	aV = S + 1
	if R != aV {
		s = s + 8
		S = aV
		goto an
	}
	h = l
	goto b
am:
	n = aT + e*12
	T = e
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aX != 0 {
		goto aq
	}
	aY = T + 1
	if R != aY {
		n = n + 12
		T = aY
		goto ap
	}
	h = l
	goto b
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	U = aW + 12
	V = S
	W = aU
	X = aW
	goto o
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(n+4)))
	U = n
	V = T
	W = aX
	X = bN
	goto o
ai:
	a2 = Fn592(m, f)
	a = m.M
	if a2 == 0 {
		goto p
	}
	i = a2
ar:
	bR = Fn2691(m, b, i)
	a = m.M
	if bR == 0 {
		goto as
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	a5 = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		Z = a5
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		Z = a5
		goto i
	}
	Fn2323(m, i)
	a = m.M
	aa = -1
	goto n
i:
	aa = Z
	goto n
p:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto r
	}
	Fn2323(m, f)
	a = m.M
r:
	bS = Fn4469(m)
	a = m.M
	if bS != 0 {
		goto at
	}
	bd = 0
au:
	Z = bd
	goto i
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto s
	}
	Fn2323(m, i)
	a = m.M
s:
	ba = Fn592(m, f)
	a = m.M
	if ba != 0 {
		i = ba
		goto ar
	}
	goto p
at:
	bd = -1
	goto au
V:
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+3836)))
	bk = bj + 4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ad = b + -8
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	bm = b + -4
	bU = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl | bU&3
	bn = bi + 3824
	bV = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bV + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad
	j = b
	goto a
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, e, w, ad, f, x, y, k, g, z, A, l, n, B, ae, C int32
	var o, D, E, p, b, af, F, c, G, ag, ah, ai, h, q, H, i int32
	var I, d, J, K, aj, r, L, N, ak, O, P, al, am, an, Q, s int32
	var R, t, ao, S, T, ap, aq, ar, U, as, at, au, u, av, aw, ax int32
	var ay, az, V, aA, aB, aC, W, v, X, Y, aD, Z, aE, aF, aa, aG int32
	var ab, j int32
	_, _, _ = ae, ah, az
	ac = m.G0
	e = ac - 16
	m.G0 = e
	w = l1 + 4
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 19638356
d:
	f = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == f {
		p = f
		b = f
		goto e
	}
	k = 0
	g = y
	z = k
	A = k
	l = x + 8
	n = k
f:
	B = n + 1
	ae = base.B2i32(g == 16922422)
	if g == 16922422 {
		goto g
	}
	C = n
h:
	if g == 16922422 {
		goto i
	}
	o = z
j:
	D = A + 1
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if E != 0 {
		g = E
		z = o
		A = D
		l = l + 8
		n = C
		goto f
	}
	p = o
	b = D
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if af&16 != 0 {
		u = f
		goto k
	}
	F = b - p + 1
	if 107374182 < uint32(F) {
		goto b
	}
	c = Fn2579(m, F*20)
	a = m.M
	if c == 0 {
		goto b
	}
	G = 0
	if G < b {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
m:
	N = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1+N))) = ak
	*(*int32)(unsafe.Add(a, uint32(l1+44))) = 1125
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 1126
	O = 20
	P = 4
	*(*int32)(unsafe.Add(a, uint32(l1+O))) = P
	*(*int32)(unsafe.Add(a, uint32(l1+128))) = 19637168
	*(*int32)(unsafe.Add(a, uint32(l1+156))) = 1127
	*(*int32)(unsafe.Add(a, uint32(l1+116))) = 19636288
	*(*int32)(unsafe.Add(a, uint32(l1+120))) = c
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = 1128
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = l3 | 16384
	al = *(*int32)(unsafe.Add(a, uint32(l2+P)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = al
	am = *(*int32)(unsafe.Add(a, uint32(l2+N)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = (b+(am^-1))<<2 + O
	an = Fn4585(m, l1)
	a = m.M
	if an == 0 {
		goto c
	}
	Q = l1 + -8
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	if s == 0 {
		goto c
	}
	R = -4
	t = l1 + R
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	S = ao & R
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	T = s + 4
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap&3 | S
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	U = ar + 3824
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = as + -1
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = at & 1
c:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < au {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1342177280
n:
	u = c
k:
	av = Fn5336(m)
	a = m.M
	aw = Fn2967(m, l0, l1, 1, base.B2i32(l0 == av))
	a = m.M
	if -1 < aw {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	az = Fn4454(m, ay, 16834559, e)
	a = m.M
p:
	ab = -1
	if u == 0 {
		j = ab
		goto a
	}
	Fn2582(m, u)
	a = m.M
	j = ab
a:
	m.G0 = e + 16
	return j
g:
	C = B
	goto h
i:
	o = B
	goto j
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	h = ai
	q = 16
	H = b
	i = G
q:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == 16922422 {
		r = i
		goto r
	}
	d = c + i*20
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	J = 1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = J
	*(*int32)(unsafe.Add(a, uint32(d+8))) = q
	K = 4
	*(*int32)(unsafe.Add(a, uint32(d+K))) = 6
	aj = *(*int32)(unsafe.Add(a, uint32(h+K)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aj
	r = i + J
r:
	L = H + -1
	if L != 0 {
		h = h + 8
		q = q + 4
		H = L
		i = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c+r*20))) = 0
	goto m
b:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = Fn1228(m, ag)
	a = m.M
	j = -1
	goto a
o:
	V = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if aA&2 == V {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	W = aC + -1
	v = aB + W*28
	X = v + 91548
	if 10 < uint32(W) {
		goto t
	}
	Y = v + 97240
u:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	if aD == l1 {
		goto v
	}
	Z = Y
w:
	aE = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	aa = aE
x:
	aG = Fn2770(m, l2, aa, b, p)
	a = m.M
	if -1 < aG {
		j = V
		goto a
	}
	goto p
s:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	aa = aF
	goto x
t:
	Y = X
	goto u
v:
	Z = X
	goto w
}
func Fn2774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, b, v, w, x, l, n, i, y, z, o, A, W, B, p, C int32
	var D, q, d, E, e, F, X, Y, Z, j, r, G, k, H, g, I int32
	var J, aa, s, K, ab, L, ac, N, ad, t, c, h, ae, af, ag, O int32
	var u, P, Q, ah, R, ai, aj, S, ak, T, U, f int32
	_, _ = W, Y
	V = m.G0
	b = V - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto c
	}
	x = 0
	q = x
	d = x
d:
	E = d - q + 1
	if 107374182 < uint32(E) {
		goto b
	}
	e = Fn2579(m, E*20)
	a = m.M
	if e == 0 {
		goto b
	}
	F = 0
	if F < d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1125
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 66
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1126
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 52
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1128
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 71
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 72
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1127
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 65
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19636288
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 56
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	L = 4
	ac = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 | 16384
	N = 12
	ad = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (d+(ad^-1))<<2 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 32
	t = 0
	c = Fn2882(m, t, b+N, t, t, 19637168)
	a = m.M
	Fn2582(m, e)
	a = m.M
	h = 0
	if c == h {
		f = h
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if ae&2 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(c+180)))
	O = ag + -1
	u = af + O*28
	P = u + 91548
	if 10 < uint32(O) {
		goto h
	}
	Q = u + 97240
i:
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	if ah == c {
		goto j
	}
	R = Q
k:
	ai = *(*int32)(unsafe.Add(a, uint32(R+16)))
	S = ai
l:
	ak = Fn2770(m, l0, S, d, q)
	a = m.M
	if ak <= -1 {
		goto m
	}
	f = c
a:
	m.G0 = b + 96
	return f
c:
	l = 0
	n = v + 8
	i = w
	y = l
	z = l
	o = l
n:
	A = o + 1
	W = base.B2i32(i == 16922422)
	if i == 16922422 {
		goto o
	}
	B = o
p:
	if i == 16922422 {
		goto q
	}
	p = y
r:
	C = z + 1
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D != 0 {
		n = n + 8
		i = D
		y = p
		z = C
		o = B
		goto n
	}
	q = p
	d = C
	goto d
o:
	B = A
	goto p
q:
	p = A
	goto r
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Z
	r = 16
	G = d
	k = F
s:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == 16922422 {
		s = k
		goto t
	}
	g = e + k*20
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	I = 1
	*(*int32)(unsafe.Add(a, uint32(g+12))) = I
	*(*int32)(unsafe.Add(a, uint32(g+8))) = r
	J = 4
	*(*int32)(unsafe.Add(a, uint32(g+J))) = 6
	aa = *(*int32)(unsafe.Add(a, uint32(j+J)))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aa
	s = k + I
t:
	K = G + -1
	if K != 0 {
		j = j + 8
		r = r + 4
		G = K
		k = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e+s*20))) = 0
	goto f
b:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = Fn1228(m, X)
	a = m.M
	f = 0
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		f = h
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		f = h
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = h
	goto a
g:
	aj = *(*int32)(unsafe.Add(a, uint32(c+132)))
	S = aj
	goto l
h:
	Q = P
	goto i
j:
	R = P
	goto k
}
func Fn2824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ad, z, A, ae, af, ag, b, ah, ai, B, f, aj, ak, al, am int32
	var an, i, j, ao, ap, aq, o, ar, as, C, D, g, E, F, p, at int32
	var G, q, h, H, k, d, r, I, J, K, L, s, N, t, O, l int32
	var u, v, P, Q, R, au, S, T, U, w, e, V, n, W, X, Y int32
	var Z, aa, x, ab, av, ac, aw, y int32
	_, _ = ah, al
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 == 1 {
		goto e
	}
	if c != 0 {
		goto c
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ad != 19637168 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto f
	}
	return l0
c:
	A = 19731580
	if l1 < 1 {
		y = A
		goto a
	}
	if c == 0 {
		y = A
		goto a
	}
	ae = base.I32_div_u_s(int32(2147483647), l1)
	if c <= ae {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = Fn1228(m, af)
	a = m.M
	return ag
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	return l0
a:
	return y
g:
	b = c * l1
	if !(-1 < b) {
		ah = 0
		ai = m.G0
		B = 16
		f = ai - B
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f))) = 16937735
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
		aj = *(*int32)(unsafe.Add(a, _consts[1]))
		ak = *(*int32)(unsafe.Add(a, _consts[6]))
		al = Fn4459(m, aj, ak, 16855515, f)
		a = m.M
		m.G0 = f + B
		return 0
	}
	if 20 < uint32(b) {
		goto h
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	i = an + b<<3
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if j == am {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = ap + -1
	Fn2386(m, j)
	a = m.M
	q = j
i:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	h = q
j:
	H = 16
	k = l0 + H
	d = h + H
	if c != 1 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto l
	}
	J = I + l1
	if 1073741823 < J {
		goto m
	}
	K = J
n:
	*(*int32)(unsafe.Add(a, uint32(r))) = K
l:
	L = d + b<<2
	if uint32(L) <= uint32(d) {
		goto b
	}
	s = d
o:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	N = s + 4
	if uint32(N) < uint32(L) {
		s = N
		goto o
	}
b:
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = h + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	ab = h + -4
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | av&3
	ac = X + 3824
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	y = h
	goto a
p:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn1228(m, at)
	a = m.M
	if G != 0 {
		h = G
		goto j
	}
	return 0
d:
	aq = 19637168
	if -1 < b {
		goto q
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	p = 0
r:
	if p != 0 {
		q = p
		goto i
	}
	return 0
h:
	if 536870907 < uint32(b) {
		goto p
	}
	goto d
q:
	o = 0
	ar = *(*int32)(unsafe.Add(a, _consts[49]))
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	C = 3
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	g = Fn4589(m, (ar+as*b+C)&-4, (int32(uint32(D)>>14)&1+base.B2i32(D&24 != o))<<(uint(C)%32))
	a = m.M
	if g == o {
		F = o
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = aq
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = E + 1
t:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	F = g
s:
	p = F
	goto r
k:
	t = c << 2
	O = k + t
	if uint32(O) <= uint32(k) {
		goto u
	}
	l = k
	u = d
v:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		S = v
		goto w
	}
	Q = P + l1
	if 1073741823 < Q {
		goto x
	}
	R = Q
y:
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	S = au
w:
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	T = 4
	U = l + T
	if uint32(U) < uint32(O) {
		l = U
		u = u + T
		goto v
	}
u:
	w = b << 2
	if w <= t {
		goto b
	}
	e = t
z:
	V = w - e
	if e < V {
		goto A
	}
	n = V
B:
	if n == 0 {
		goto C
	}
	base.MemoryCopy(m, d+e, d, n)
C:
	W = n + e
	if W < w {
		e = W
		goto z
	}
	goto b
m:
	K = 1342177280
	goto n
x:
	R = 1342177280
	goto y
A:
	n = e
	goto B
}
func Fn3356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, D, c, X, Y, Z, aa, ab, i, E, F, q, G, H, I, J int32
	var j, d, ac, ad, ae, af, ag, f, K, ah, L, k, x, h, N, ai int32
	var l, e, aj, ak, g, O, y, al, am, P, r, n, z, Q, s, an int32
	var o, R, t, ao, u, S, A, p, T, v, ap, U, V, aq, ar, b int32
	var as, B, at, au, C, av, w int32
	_ = ak
	W = m.G0
	D = 16
	c = W - D
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&D != 0 {
		goto j
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn3310(m, 16861263)
	a = m.M
	if i == Z {
		goto c
	}
	Fn4458(m, ab, aa, i)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	w = 0
d:
	m.G0 = c + 16
	return w
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	G = 96
	if q&G != G {
		goto k
	}
	H = l0 + 20
	if H == 0 {
		goto f
	}
	J = 8
	j = H
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if -1 < d {
		goto m
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ad, 16883995)
	a = m.M
	h = ac
a:
	w = h
	goto d
f:
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	N = 28
p:
	l = l0 + N
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch int32(uint32(q)>>2)&7 + -1 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	if e < 1073741824 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = Fn1228(m, aj)
	a = m.M
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	b = O
b:
	if b != 0 {
		goto w
	}
	w = 0
	goto d
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I == 0 {
		goto f
	}
	J = 20
	j = I
	goto l
m:
	if j == 0 {
		goto x
	}
	if d == 1 {
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		h = ae*24 + 19690980
		goto a
	}
x:
	if d == 0 {
		h = 19690960
		goto a
	}
	if !(uint32(d) < 2147483631) {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ag, 16905618)
		a = m.M
		h = af
		goto a
	}
	f = Fn2589(m, d+17)
	a = m.M
	if f == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = K + 1
z:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = d
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d+16))) = uint8(ah)
	k = f
A:
	if j == 0 {
		x = k
		goto e
	}
	if d == 0 {
		x = k
		goto e
	}
	base.MemoryCopy(m, k+16, j, d)
	h = k
	goto a
e:
	h = x
	goto a
y:
	L = Fn4493(m)
	a = m.M
	if L != 0 {
		k = L
		goto A
	}
	x = 0
	goto e
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	l = ai
	goto q
o:
	N = 20
	goto p
t:
	ar = Fn3360(m, l0, l, e, l1, l2, c+12)
	a = m.M
	b = ar
	goto b
r:
	aq = Fn3359(m, l0, l, e, l1, l2, c+12)
	a = m.M
	b = aq
	goto b
s:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	y = *(*int32)(unsafe.Add(a, uint32(g+256)))
	if y == 0 {
		P = g
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(g+264)))
	if al == 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(y+20)))
	r = am
D:
	if 1 <= e {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	b = g
	goto b
u:
	g = Fn774(m, e<<1, 0)
	a = m.M
	if g != 0 {
		goto B
	}
	goto v
g:
	r = P
	goto D
C:
	P = y + 16
	goto g
E:
	if e == 1 {
		p = r
		T = 0
		goto h
	}
	n = r
	z = 0
F:
	Q = l + z
	s = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if s < 0 {
		goto G
	}
	o = n + 1
	R = s
H:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(R)
	t = int32(*(*int8)(unsafe.Add(a, uint32(Q+1))))
	if -1 < t {
		goto I
	}
	ao = t & 191
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(ao)
	u = o + 2
	S = int32(uint32(t&192)>>6) | -64
J:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(S)
	A = z + 2
	if e&2147483646 != A {
		n = u
		z = A
		goto F
	}
	if e&1 != 0 {
		p = u
		T = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	b = g
	goto b
h:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l+T))))
	if -1 < v {
		goto K
	}
	ap = v & 191
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(ap)
	U = p + 2
	V = int32(uint32(v&192)>>6) | -64
L:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	b = g
	goto b
G:
	an = s & 191
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(an)
	o = n + 2
	R = int32(uint32(s&192)>>6) | -64
	goto H
I:
	u = o + 1
	S = t
	goto J
K:
	U = p + 1
	V = v
	goto L
w:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if B == 0 {
		C = b
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if at == 0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(B+20)))
	C = au
i:
	av = Fn776(m, b, as-C)
	a = m.M
	w = av
	goto d
M:
	C = B + 16
	goto i
}
func Fn3408(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, O, P, Q, R, j, y, z, n, A, S, e, c, T, o, U int32
	var V, W, X, Y, g, B, Z, C, k, p, h, D, aa, ab, ac, f int32
	var q, ad, ae, E, r, b, s, F, t, u, af, ag, ah, d, G, ai int32
	var aj, ak, al, am, an, v, ao, H, ap, aq, ar, as, at, au, I, av int32
	var aw, i, ax, ay, az, aA, aB, aC, J, aD, aE, aF, aG, aH, l, K int32
	var L, w, aI, aJ, x, aK int32
	_, _ = ak, av
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 != 0 {
		goto g
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	j = Fn3310(m, 16861263)
	a = m.M
	if j == P {
		goto b
	}
	Fn4458(m, R, Q, j)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
b:
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n&32 == 0 {
		goto h
	}
	if n&64 != 0 {
		goto i
	}
	A = 28
j:
	e = l0 + A
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[53]))
	return T
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e = S
	goto k
i:
	A = 20
	goto j
l:
	o = int32(uint32(n)>>2) & 7
	if o != 1 {
		goto m
	}
	if -1 < c {
		goto n
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, V, 16883995)
	a = m.M
	h = U
a:
	return h
m:
	D = o<<1 + 2
	aa = base.I32_div_u_s(int32(2147483647), D)
	if c <= aa {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = Fn1228(m, ab)
	a = m.M
	return ac
n:
	if e == 0 {
		goto p
	}
	if c == 1 {
		W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		h = W*24 + 19690980
		goto a
	}
p:
	if c == 0 {
		h = 19690960
		goto a
	}
	if !(uint32(c) < 2147483631) {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, Y, 16905618)
		a = m.M
		h = X
		goto a
	}
	g = Fn2589(m, c+17)
	a = m.M
	if g == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = B + 1
r:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = c
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c+16))) = uint8(Z)
	k = g
s:
	if e == 0 {
		p = k
		goto c
	}
	if c == 0 {
		p = k
		goto c
	}
	base.MemoryCopy(m, k+16, e, c)
	h = k
	goto a
c:
	h = p
	goto a
q:
	C = Fn4493(m)
	a = m.M
	if C != 0 {
		k = C
		goto s
	}
	p = 0
	goto c
o:
	f = Fn774(m, c*D, 0)
	a = m.M
	if f == 0 {
		return 0
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if q == 0 {
		E = f
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if ad == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+20)))
	r = ae
u:
	if c < 1 {
		L = r
		goto v
	}
	b = r
	s = e
	F = c
	t = e
	u = e
w:
	switch o + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	d = ah
z:
	if 255 < uint32(d) {
		goto A
	}
	G = d
B:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
	l = b + 1
e:
	K = F + -1
	if K != 0 {
		b = l
		s = s + 4
		F = K
		t = t + 1
		u = u + 2
		goto w
	}
	L = l
v:
	w = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if w == 0 {
		x = f
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if aI == 0 {
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w+20)))
	x = aJ
f:
	aK = Fn776(m, f, L-x)
	a = m.M
	return aK
d:
	r = E
	goto u
t:
	E = q + 16
	goto d
A:
	ai = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ai)
	if 65535 < uint32(d) {
		goto D
	}
	aj = 117
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aj)
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(d)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(am)
	an = *(*int32)(unsafe.Add(a, _consts[21]))
	v = 15
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(d)>>8)&v))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ao)
	H = 4
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>(uint(H)%32))&v))))
	*(*uint8)(unsafe.Add(a, uint32(b+H))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, _consts[21]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+d&v))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(as)
	l = b + 6
	goto e
y:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	d = ag
	goto z
x:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = af
	goto B
D:
	at = 48
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(at)
	au = 12373
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(au)
	I = 4
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[21]))
	i = 15
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(d)>>20)&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, _consts[21]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(d)>>16)&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, _consts[21]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(d)>>12)&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	J = 8
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>(uint(J)%32))&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, _consts[21]))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(d)>>(uint(I)%32))&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+J))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, _consts[21]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+d&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(aH)
	l = b + 10
	goto e
C:
	x = w + 16
	goto f
}
func Fn3470(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, Y, f, g, y, G, h, H, c, b, z, I, i, s, J, A int32
	var K, j, L, N, k, O, P, l, Z, aa, n, t, B, d, Q, R int32
	var o, u, e, p, q, C, D, S, v, E, ab, T, ac, F, w, U int32
	var ad, ae, V, af, ag, W, ah, X, r int32
	_ = ae
	x = 0
	Y = m.G0
	f = Y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	g = Fn3380(m, l0, f+12)
	a = m.M
	if g == x {
		r = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < G {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + 1
d:
	r = l0
b:
	m.G0 = f + 16
	return r
h:
	h = g + y
	if uint32(h) <= uint32(g) {
		goto a
	}
	H = 0
	c = H
	b = g
	z = H
i:
	I = 0
	i = I
	s = I
j:
	J = b + i
	A = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if A == 10 {
		goto k
	}
	if s != 0 {
		j = s
		goto c
	}
	K = 0
	if A == 9 {
		j = K
		goto c
	}
	if A == 32 {
		j = K
		goto c
	}
	if i == 0 {
		goto a
	}
	j = J
c:
	L = i + 1
	N = b + L
	if uint32(N) < uint32(h) {
		i = L
		s = j
		goto j
	}
	k = j
	O = N
l:
	if k == 0 {
		B = c
		d = z
		goto e
	}
	if c == 0 {
		goto m
	}
	P = c + z
	if uint32(P) <= uint32(c) {
		goto a
	}
	if uint32(k) <= uint32(b) {
		goto a
	}
	l = 0
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	if Z != aa {
		t = l
		goto f
	}
	n = l + 1
	if uint32(k) <= uint32(n+b) {
		t = n
		goto f
	}
	if uint32(n+c) < uint32(P) {
		l = n
		goto n
	}
	t = n
f:
	if t == 0 {
		goto a
	}
	B = c
	d = t
e:
	Q = O + 1
	if uint32(Q) < uint32(h) {
		c = B
		b = Q
		z = d
		goto i
	}
	if d != 0 {
		goto o
	}
a:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	r = l0
	goto b
o:
	o = Fn2579(m, y)
	a = m.M
	if o == 0 {
		goto p
	}
	u = g
	e = o
q:
	p = u
	q = 0 - d
	C = 1
r:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if D == 10 {
		goto s
	}
	S = 1
	v = q + S
	E = p + S
	if uint32(E) < uint32(h) {
		p = E
		q = v
		C = C & (base.B2i32(D == 32) | base.B2i32(D == 9))
		goto r
	}
	if v == 0 {
		goto t
	}
	base.MemoryCopy(m, e, u+d, v)
t:
	F = E
	w = e + v
g:
	U = F + 1
	if uint32(h) <= uint32(U) {
		goto u
	}
	u = U
	e = w
	goto q
k:
	k = s
	O = b + i
	goto l
m:
	B = b
	d = k - b
	goto e
u:
	V = w - o
	if -1 < V {
		goto v
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ag, 16884045)
	a = m.M
	X = af
w:
	Fn2582(m, o)
	a = m.M
	r = X
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = Fn1228(m, ad)
	a = m.M
	r = 0
	goto b
s:
	if C&1 != 0 {
		ab = 10
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
		F = p
		w = e + 1
		goto g
	}
	if q == 0 {
		goto x
	}
	base.MemoryCopy(m, e, u+d, q)
x:
	T = e + q
	ac = 10
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ac)
	F = p
	w = T + 1
	goto g
v:
	W = 0
	ah = Fn3308(m, o, V, 1, W, W)
	a = m.M
	X = ah
	goto w
}
func Fn3509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, z, I, h, i, f, l, J, K, L, n, an, N, O, P, c int32
	var o, p, q, Q, A, R, S, j, r, k, g, T, U, V, s, ao int32
	var W, X, Y, t, u, d, v, Z, ap, e, aa, B, C, D, E, ab int32
	var ac, ad, ae, af, w, aq, ag, ah, ai, ar, x, as, aj, ak, y, al int32
	var F, G, at, am int32
	var b int64
	_, _, _ = an, ao, ap
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	z = 1
	I = z
	h = H
	i = z
	f = z
	l = H
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h+l))))
	if uint32(J) < uint32(K) {
		goto e
	}
	if J == K {
		goto f
	}
	L = 1
	c = i
	o = i + L
	p = L
	q = 0
a:
	Q = o + q
	if Q < l1 {
		I = Q
		h = c
		i = o
		f = p
		l = q
		goto d
	}
	A = 1
	R = 0
	S = A
	j = A
	r = R
	k = R
	g = A
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k+r))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S))))
	if uint32(U) <= uint32(T) {
		goto h
	}
	V = j + r + 1
	t = V
	u = 0
	d = k
	v = V - k
b:
	Z = t + u
	if Z < l1 {
		S = Z
		j = t
		r = u
		k = d
		g = v
		goto g
	}
	ap = base.B2i32(d < c)
	if d < c {
		goto i
	}
	e = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = e
	aa = l2 + 12
	if d < c {
		goto k
	}
	B = v
l:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	C = 0
	if e == C {
		w = C
		goto c
	}
	D = l0
	E = l0 + B
	ab = e
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != ad {
		goto n
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		D = D + ae
		E = E + ae
		ab = af
		goto m
	}
	w = C
c:
	aq = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = aq
	if w == 0 {
		goto o
	}
	ag = l1 - e
	if ag < e {
		goto p
	}
	ah = ag
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ah + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	ai = l1 + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai))))
	x = 0
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l0+-2+x))))
	if (as^ar)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1 - x
t:
	ak = 255
	if uint32(l1) < uint32(ak) {
		goto u
	}
	y = ak
v:
	b = base.I64_extend_i32_u(y) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	al = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(al))) = b
	F = l1 - y
	G = y + -1
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+at&63))) = uint8(G)
	am = F + 1
	if am < l1 {
		F = am
		G = G + -1
		goto w
	}
	return
e:
	P = i + l + 1
	c = h
	o = P
	p = P - h
	q = 0
	goto a
f:
	n = l + 1
	an = base.B2i32(n == f)
	if n == f {
		goto x
	}
	N = n
y:
	if n == f {
		goto z
	}
	O = 0
A:
	c = h
	o = O + i
	p = f
	q = N
	goto a
x:
	N = 0
	goto y
z:
	O = f
	goto A
h:
	if U != T {
		goto B
	}
	s = r + 1
	ao = base.B2i32(s == g)
	if s == g {
		goto C
	}
	W = s
D:
	if s == g {
		goto E
	}
	X = 0
F:
	t = X + j
	u = W
	d = k
	v = g
	goto b
B:
	Y = 1
	t = j + Y
	u = 0
	d = j
	v = Y
	goto b
C:
	W = 0
	goto D
E:
	X = g
	goto F
i:
	e = c
	goto j
k:
	B = p
	goto l
n:
	w = ac - ad
	goto c
p:
	ah = e
	goto q
s:
	aj = x + -1
	if 0 < ai+aj {
		x = aj
		goto r
	}
	goto t
u:
	y = l1
	goto v
}
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, h, j, c, x, y, z, i, k, A, l, n, f, b, o, p int32
	var g, B, q, r, e, d, C, s, t, u int32
	var v, D, E, F int64
	_, _, _ = A, B, C
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == w {
		goto d
	}
	j = h + 8
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c != 0 {
		goto e
	}
d:
	x = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4467(m, x, 16841522)
	a = m.M
	return -1
e:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	v = Fn5697(m)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if v != D {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = z + 1
g:
	if l0 != 0 {
		goto h
	}
	l = y
i:
	n = 0
	f = Fn3704(m, h, l, l1, l2, l3, l4, l5, n, n)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	o = b + 5576
	E = Fn5697(m)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if E != F {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if p == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = p + -1
a:
	if f != 0 {
		goto k
	}
	return -1
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	if i != 0 {
		goto l
	}
	k = 1
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = uint8(k)
	if i == 0 {
		goto n
	}
	A = Fn5057(m, c+5576, -1, 1)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = v
	goto g
l:
	k = i
	goto m
h:
	l = l0
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))))
	B = base.B2i32(g == 1)
	if g == 1 {
		goto o
	}
	q = g
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(q)
	if g == 1 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))))
	if r&1 == 0 {
		goto b
	}
	e = r
q:
	if e&2 == 0 {
		goto r
	}
	Fn5157(m, o, 1905, o)
	a = m.M
	goto a
o:
	q = 0
	goto p
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto b
r:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))))
	C = base.B2i32(d == e&255)
	if d == e&255 {
		goto t
	}
	s = d
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(s)
	if d == e&255 {
		goto a
	}
	if d&1 != 0 {
		e = d
		goto q
	}
	goto s
t:
	s = 0
	goto u
k:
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
	return 0
}
func Fn4083(m *base.Module) int32 {
	a := m.M
	var ay, C, D, c, E, az, aA, F, aB, G, aC, aD, f, H, I, g int32
	var aE, t, aF, J, aG, u, K, v, L, aH, h, aI, w, N, O, i int32
	var o, P, Q, R, x, j, S, T, U, V, aJ, W, b, X, Y, k int32
	var aK, l, Z, aa, ab, ac, ad, aL, aM, aN, aO, y, ae, aP, p, q int32
	var aQ, aR, af, d, ag, ah, ai, aj, ak, z, al, aS, am, aT, r, an int32
	var ao, ap, aU, aV, aW, aX, n, aq, A, aY, aZ, a0, a1, B, s, ar int32
	var as, at, a2, a3, a4, a5, au, av, aw, a6, a7, a8, ax, a9, e int32
	_, _, _, _ = aM, aV, a3, a7
	ay = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if D == ay {
		goto s
	}
	c = D
t:
	E = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < E {
		goto u
	}
	if E == 1 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aA & -2
	aB = *(*int32)(unsafe.Add(a, uint32(F+120)))
	if uint32(F+aB<<1+128) <= uint32(az) {
		goto g
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if G != 0 {
		c = G
		goto t
	}
s:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	f = Fn3310(m, 16784559)
	a = m.M
	if f == aC {
		goto d
	}
	Fn4458(m, C, aD, f)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	return 0
g:
	g = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	t = aE & -2
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t+24))))
	if aF&1 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(t+48)))
	if J < 1 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t+76)))
	u = aG + 16
	K = J
	v = c + 40
v:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L&16 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	h = aH & -2
	if h == 0 {
		goto e
	}
	if L&64 == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aI != 19576648 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if w == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N < 1073741824 {
		i = N
		o = w
		goto j
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if T != 0 {
		V = T
		goto k
	}
	U = Fn4552(m, c)
	a = m.M
	if U != 0 {
		V = U
		goto k
	}
	b = 0
f:
	if b == 0 {
		e = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if X != 19604592 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Y != 0 {
		y = Y
		goto l
	}
	k = Fn4477(m)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	l = Fn1510(m, aK&-2)
	a = m.M
	if l != 0 {
		goto x
	}
	if k == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
y:
	if l != 0 {
		y = l
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		e = g
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		e = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[57]))
	if ad == 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, _consts[58]))
	aM = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, aL)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+24)))
	m.T0[aO].(func(*base.Module, int32))(m, b)
	a = m.M
	return 0
a:
	return e
m:
	b = W
	goto f
h:
	Q = c + 20
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		j = R
		goto n
	}
	x = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	if x != 0 {
		j = x
		goto n
	}
	b = 0
	goto f
e:
	P = K + -1
	if P != 0 {
		u = u + 1
		K = P
		v = v + 4
		goto v
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = i + 1
	if 1073741822 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	if i != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
	goto b
i:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	i = O
	o = h
	goto j
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		W = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	b = j
	goto f
k:
	aJ = Fn1504(m, V)
	a = m.M
	W = aJ
	goto m
w:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, _consts[57]))
	if aw == 0 {
		ax = X
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[58]))
	a7 = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, a6)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ax = a8
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	m.T0[a9].(func(*base.Module, int32))(m, b)
	a = m.M
o:
	e = b
	goto a
l:
	ae = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if ae != 0 {
		n = ae
		goto p
	}
	aP = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	if q == aP {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60]))) = aR + -1
	Fn2386(m, q)
	a = m.M
	d = q
C:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3836)))
	aj = ai + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	al = d + -4
	aS = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | aS&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = ag
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ag
	am = ah + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = z
	r = d
D:
	if r != 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		e = g
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		e = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[57]))
	if ap == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, _consts[58]))
	aV = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, aU)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	m.T0[aX].(func(*base.Module, int32))(m, b)
	a = m.M
	return 0
c:
	goto y
x:
	Fn4456(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c
	goto c
p:
	aq = 0
	if n == aq {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b == 0 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if aY&536870912 != 0 {
		goto H
	}
G:
	if A == 19614240 {
		goto I
	}
	aZ = Fn2866(m, A, 19614240)
	a = m.M
	if aZ == 0 {
		goto q
	}
I:
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, a0, 16789825)
	a = m.M
	B = -1
r:
	if B < 0 {
		goto J
	}
	s = n
K:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		e = s
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		e = s
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[57]))
	if at == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[58]))
	a3 = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, a2)
	a = m.M
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+24)))
	m.T0[a5].(func(*base.Module, int32))(m, b)
	a = m.M
	return s
E:
	*(*int32)(unsafe.Add(a, uint32(y+32))) = r
	n = r
	goto p
B:
	af = Fn4588(m, 19611248)
	a = m.M
	if af != 0 {
		d = af
		goto C
	}
	Fn1928(m, 19614452)
	a = m.M
	r = 0
	goto D
H:
	a1 = Fn1983(m, n, b, 1, 0)
	a = m.M
	B = a1
	goto r
q:
	Fn4503(m, 16937485, 4369)
	a = m.M
	B = -1
	goto r
J:
	s = aq
	goto K
}
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aF, f, aG, t, k, u, J, aH, i, K, v, aI, aJ, L, aK, N int32
	var O, o, w, aL, aM, aN, p, P, g, x, aO, Q, R, aP, y, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, S, T, U, V, b, aY, aZ, a0, q int32
	var W, h, z, a1, X, Y, a2, A, a3, a4, a5, a6, a7, a8, a9, ba int32
	var Z, aa, ab, ac, bb, d, ad, B, ae, bc, bd, r, s, be, bf, af int32
	var ag, C, l, ah, ai, aj, ak, al, D, am, bg, an, bh, e, E, ao int32
	var ap, aq, n, F, G, ar, bi, bj, bk, bl, bm, bn, j, as, at, H int32
	var au, av, aw, ax, ay, I, az, aA, bo, aB, aC, aD, aE, c int32
	var bp, bq, br, bs, bt, bu, bv int64
	aF = m.G0
	f = aF - 32
	m.G0 = f
	aG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	t = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bq
	k = -1
	u = 16
	J = f + u
	aH = m.G0
	i = aH - u
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	K = t + 8
	br = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(i))) = br
	v = t + u
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	aJ = Fn4148(m, i, aI+1)
	a = m.M
	if aJ == k {
		w = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = aK
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if O == 0 {
		w = k
		goto e
	}
	o = L + N*44
	*(*int32)(unsafe.Add(a, uint32(o))) = 33
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	bs = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(o+8))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(o+16))) = bt
	w = 0
e:
	m.G0 = i + 16
	if -1 < w {
		goto q
	}
	aL = Fn4477(m)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if aM != 1 {
		g = 0
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		g = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	g = p
f:
	x = l0 + 48
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn4239(m, aO)
	a = m.M
	Q = l0 + 52
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	aP = *(*int32)(unsafe.Add(a, uint32(R+8)))
	y = aP + -1
	if y < 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+y<<2)))
	aS = Fn928(m, aR, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	aU = Fn515(m, aT, y)
	a = m.M
	if -1 < aU {
		goto s
	}
	Fn4471(m, 16867495, 0)
	a = m.M
s:
	if g == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	aX = Fn5008(m, aW, g)
	a = m.M
	if -1 < aX {
		goto g
	}
	Fn4471(m, 16912141, 0)
	a = m.M
g:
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
b:
	Fn4456(m, aL)
	a = m.M
	c = k
a:
	m.G0 = f + 32
	return c
q:
	V = 1
	b = Fn4274(m, l0, V)
	a = m.M
	aY = Fn4477(m)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if aZ != V {
		h = 0
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	q = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		h = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
	h = q
h:
	z = l0 + 48
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn4239(m, a1)
	a = m.M
	X = l0 + 52
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	A = a2 + -1
	if A < 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+A<<2)))
	a5 = Fn928(m, a4, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	a7 = Fn515(m, a6, A)
	a = m.M
	if -1 < a7 {
		goto u
	}
	Fn4471(m, 16867495, 0)
	a = m.M
u:
	if h == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	ba = Fn5008(m, a9, h)
	a = m.M
	if -1 < ba {
		goto i
	}
	Fn4471(m, 16912141, 0)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	Fn4456(m, aY)
	a = m.M
	if b == 0 {
		c = k
		goto a
	}
	ac = -1
	bb = *(*int32)(unsafe.Add(a, uint32(b+72)))
	d = Fn501(m, bb)
	a = m.M
	if d != ac {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		c = ac
		goto a
	}
	B = -1
	ae = ad + B
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		c = B
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = B
	goto a
r:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	if g == S {
		goto b
	}
	goto g
t:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	if h == Z {
		goto c
	}
	goto i
v:
	if d != 0 {
		goto w
	}
	e = 19731580
d:
	if e != 0 {
		goto x
	}
	E = -1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		c = E
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		c = E
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = E
	goto a
x:
	aq = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < aq {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = aq + 1
y:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 19712376
	if d < 2 {
		goto j
	}
	n = 1
	F = e + 20
z:
	G = *(*int32)(unsafe.Add(a, uint32(b+72)))
	ar = 4
	bi = *(*int32)(unsafe.Add(a, uint32(G+ar)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&ar != 0 {
		goto A
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	j = 0
k:
	if j != 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	H = -1
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		c = H
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		c = H
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = H
	goto a
w:
	if !(-1 < d) {
		Fn4503(m, 16937735, 40)
		a = m.M
		e = 0
		goto d
	}
	if 20 < uint32(d) {
		goto C
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	r = bd + d<<3
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	if s == bc {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30]))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))) = bf + -1
	Fn2386(m, s)
	a = m.M
	C = s
D:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = -1
	l = C
E:
	ah = d << 2
	if ah == 0 {
		goto F
	}
	base.MemoryFill(m, l+16, int32(0), ah)
F:
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	D = l + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	am = l + -4
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | bg&3
	an = ai + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	e = l
	goto d
n:
	e = 0
	goto d
G:
	ag = Fn4493(m)
	a = m.M
	if ag != 0 {
		l = ag
		goto E
	}
	goto n
m:
	af = Fn4590(m, 19637168, d)
	a = m.M
	if af != 0 {
		C = af
		goto D
	}
	goto n
C:
	if 536870907 < uint32(d) {
		goto G
	}
	goto m
j:
	ay = b + 72
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = e
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	if aA != 0 {
		goto o
	}
	Fn2323(m, I)
	a = m.M
o:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bv
	bo = Fn4190(m, l0, f, b, 0)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	aD = -1
	if bo == aD {
		goto H
	}
	aE = 0
I:
	c = aE
	goto a
B:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
J:
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	ax = n + 1
	if d != ax {
		n = ax
		F = F + 4
		goto z
	}
	goto j
A:
	if n < 0 {
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if n < bk {
		goto L
	}
K:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, bm, 16906327)
	a = m.M
	j = bl
	goto k
L:
	bn = *(*int32)(unsafe.Add(a, uint32(G+n<<2+16)))
	j = bn
	goto k
H:
	aE = aD
	goto I
}
func Fn4282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, ao, bO, bP, bQ, bR, ap, bS, bT, w, k, j, aq, ar, as, at int32
	var au, av, T, aw, bU, i, d, bV, bW, bX, bY, bZ, b0, b1, x, b2 int32
	var U, ax, ay, b3, az, b4, b5, b6, b7, b8, b9, ca, p, V, cb, y int32
	var f, cc, aA, aB, aC, aD, aE, cd, aF, aG, z, ce, cf, W, cg, ch int32
	var X, Y, ci, aH, cj, ck, b, aI, Z, aJ, aa, aK, aL, cl, cm, A int32
	var B, cn, co, aM, l, aN, aO, aP, aQ, aR, ab, aS, cp, aT, cq, g int32
	var aU, cr, c, aV, cs, ac, aW, C, ct, D, cu, cv, cw, cx, aX, cy int32
	var E, cz, F, cA, cB, cC, cD, aY, cE, cF, cG, cH, cI, r, G, cJ int32
	var s, cK, aZ, a0, ad, cL, t, cM, a1, a2, ae, cN, u, cO, a3, a4 int32
	var a5, a6, cP, cQ, n, a7, cR, cS, a8, cT, cU, a9, ba, cV, bb, af int32
	var bc, cW, H, I, bd, cX, be, v, bf, cY, bg, cZ, c0, bh, bi, c1 int32
	var bj, ag, bk, c2, h, c3, q, c4, c5, c6, ah, c7, bl, J, bm, c8 int32
	var c9, bn, da, db, ai, bo, bp, dc, K, bq, br, e, bs, bt, L, dd int32
	var de, df, dg, N, bu, o, aj, dh, bv, bw, di, ak, dj, dk, dl, dm int32
	var dn, do, dp, dq, bx, by, bz, bA, O, bB, bC, P, bD, bE, Q, bF int32
	var bG, R, bH, bI, al, bJ, am, bK, an, bL, bM, bN int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz int64
	_, _, _ = cc, cG, cS
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = S + 41388
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[63]))))
	if bO == 4 {
		goto o
	}
	bP = Fn5066(m, ao, 1589, ao)
	a = m.M
	if 0 <= bP {
		goto o
	}
	ap = -1
C:
	if ap == 0 {
		bS = 0
		bT = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bT, 16947749)
		a = m.M
		return bS
	}
	w = 0
	k = Fn2579(m, 12)
	a = m.M
	if k == w {
		goto D
	}
	j = Fn2579(m, 8208)
	a = m.M
	if j != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
p:
	Fn2582(m, k)
	a = m.M
D:
	bU = Fn4493(m)
	a = m.M
	i = bU
F:
	if i == 0 {
		bN = w
		goto q
	}
	d = Fn3827(m, l0, i, l4)
	a = m.M
	if d == 0 {
		al = w
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bV + -1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ca, 16907626)
	a = m.M
	p = b9
b:
	if p == 0 {
		al = w
		goto f
	}
	V = 0
	cb = m.G0
	y = cb - 16
	m.G0 = y
	f = Fn2580(m, 1, 68)
	a = m.M
	if f != 0 {
		goto K
	}
	cc = Fn4493(m)
	a = m.M
L:
	b = 0
M:
	m.G0 = y + 16
	if b != 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI == 0 {
		goto O
	}
	Z = aI
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	Fn2582(m, Z)
	a = m.M
	if aJ != 0 {
		Z = aJ
		goto P
	}
O:
	aa = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL
	if aL != 0 {
		goto r
	}
	Fn2323(m, aa)
	a = m.M
r:
	Fn2582(m, i)
	a = m.M
	return 0
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[64])))
	bR = Fn613(m, l0, bQ)
	a = m.M
	ap = bR
	goto C
q:
	return bN
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8192
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	aq = j + 16
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aq
	ar = 8
	as = 0
	*(*int32)(unsafe.Add(a, uint32(j+ar))) = as
	at = 4
	*(*int32)(unsafe.Add(a, uint32(k+at))) = j
	*(*int32)(unsafe.Add(a, uint32(j+at))) = (j+23)&-8 - aq
	au = Fn1692(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+ar))) = au
	if au != 0 {
		i = k
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if av == 0 {
		goto p
	}
	T = av
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(T+8)))
	Fn2582(m, T)
	a = m.M
	if aw != 0 {
		T = aw
		goto Q
	}
	goto p
f:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bJ == 0 {
		goto R
	}
	am = bJ
S:
	bK = *(*int32)(unsafe.Add(a, uint32(am+8)))
	Fn2582(m, am)
	a = m.M
	if bK != 0 {
		am = bK
		goto S
	}
R:
	an = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bM
	if bM != 0 {
		goto s
	}
	Fn2323(m, an)
	a = m.M
s:
	Fn2582(m, i)
	a = m.M
	bN = al
	goto q
J:
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if x == 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b2 < 1 {
		goto g
	}
	U = x + 8
	ax = 0
T:
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if ay == 0 {
		goto U
	}
	b3 = Fn3896(m, ay, 1)
	a = m.M
	if b3 == 0 {
		goto V
	}
	az = ax + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b4 <= az {
		goto g
	}
	U = U + 4
	ax = az
	goto T
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b1 = Fn3896(m, b0, 1)
	a = m.M
	p = b1
	goto b
H:
	bY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bZ = Fn3895(m, bY)
	a = m.M
	p = bZ
	goto b
G:
	bW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bX = Fn3895(m, bW)
	a = m.M
	p = bX
	goto b
g:
	b7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b8 = Fn3896(m, b7, 1)
	a = m.M
	p = b8
	goto b
U:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, b6, 16784868)
	a = m.M
	p = b5
	goto b
V:
	p = 0
	goto b
N:
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(b+56))) = uint8(cl)
	cm = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	if B == cm {
		goto W
	}
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59]))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60]))) = co + -1
	Fn2386(m, B)
	a = m.M
	l = B
X:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+3836)))
	aQ = aP + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ab = l + -8
	*(*int32)(unsafe.Add(a, uint32(aR))) = ab
	aS = l + -4
	cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR | cp&3
	*(*int32)(unsafe.Add(a, uint32(l+28))) = aN
	*(*int32)(unsafe.Add(a, uint32(l+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(l+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aN
	aT = aO + 3824
	cq = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cq + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ab
	g = l
Y:
	if g == 0 {
		L = V
		goto h
	}
	aU = 0
	cr = m.G0
	c = cr - 80
	m.G0 = c
	aV = -1
	cs = Fn4182(m, b, d)
	a = m.M
	if cs == aV {
		r = aV
		goto c
	}
	ac = -1
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aW + ac {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	cG = Fn4454(m, cF, 16903061, c)
	a = m.M
	r = ac
c:
	m.G0 = c + 80
	if r < 0 {
		e = aU
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+48)))
	cJ = *(*int32)(unsafe.Add(a, uint32(G+752)))
	s = Fn1784(m, cJ)
	a = m.M
	if s == 0 {
		e = aU
		goto a
	}
	cK = Fn2031(m, g, 16787414, s)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto t
	}
	Fn2323(m, s)
	a = m.M
t:
	ad = 0
	if cK < ad {
		e = ad
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G+756)))
	t = Fn1784(m, cL)
	a = m.M
	if t == 0 {
		e = ad
		goto a
	}
	cM = Fn2031(m, g, 16787395, t)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto u
	}
	Fn2323(m, t)
	a = m.M
u:
	ae = 0
	if cM < ae {
		e = ae
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G+760)))
	u = Fn1784(m, cN)
	a = m.M
	if u == 0 {
		e = ae
		goto a
	}
	cO = Fn2031(m, g, 16787377, u)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto v
	}
	Fn2323(m, u)
	a = m.M
v:
	a5 = 0
	if cO < a5 {
		e = a5
		goto a
	}
	a6 = 0
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	cQ = m.G0
	n = cQ - 32
	m.G0 = n
	if base.B2i32(cP != 3) == a6 {
		goto w
	}
	a7 = Fn4235(m, b, 19619644)
	a = m.M
	if 0 <= a7 {
		goto ac
	}
	af = -1
x:
	m.G0 = n + 32
	if af < 0 {
		e = a6
		goto a
	}
	bc = 0
	cW = *(*int32)(unsafe.Add(a, uint32(b+48)))
	H = *(*int32)(unsafe.Add(a, uint32(cW+28)))
	I = *(*int32)(unsafe.Add(a, uint32(H+24)))
	if I == bc {
		goto ad
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if bd < 1 {
		goto ae
	}
	cX = *(*int32)(unsafe.Add(a, uint32(H+8)))
	be = bd
	v = cX
af:
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bf+-263) < 3 {
		goto ag
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bf<<3)+uint32(_consts[65])))
	if cY&8 == 0 {
		goto ah
	}
ag:
	bg = v + 4
	cZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	c0 = *(*int32)(unsafe.Add(a, uint32(I+cZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = c0
ah:
	bh = v + 24
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi < 0 {
		goto ai
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(I+bi<<2)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = c1
ai:
	bj = be + -1
	if bj != 0 {
		be = bj
		v = v + 44
		goto af
	}
ae:
	Fn2582(m, I)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(H+24))) = 0
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(G+728)))
	bk = 0
	c2 = m.G0
	h = c2 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bk
	c3 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	q = Fn1692(m, c3)
	a = m.M
	if q == bk {
		goto y
	}
	c4 = Fn1939(m, ag, h+4, h+12, h+8)
	a = m.M
	if c4 == 0 {
		goto y
	}
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c6 = Fn1790(m, c5)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if c7 != 19637168 {
		J = ah
		goto ak
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bl
	J = bl
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bm + 1
al:
	c8 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(c8+c6<<2))) = J
	c9 = Fn1939(m, ag, h+4, h+12, h+8)
	a = m.M
	if c9 != 0 {
		goto aj
	}
y:
	m.G0 = h + 16
	if q == 0 {
		e = bc
		goto a
	}
	bn = 0
	da = Fn2031(m, g, 16801924, q)
	a = m.M
	if da < bn {
		K = bn
		goto am
	}
	db = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ai = *(*int32)(unsafe.Add(a, uint32(db+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bo {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bo + 1
an:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
ao:
	dc = Fn2800(m, ai, g)
	a = m.M
	K = dc
am:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		e = K
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		e = K
		goto a
	}
	Fn2323(m, q)
	a = m.M
	e = K
a:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		L = e
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		L = e
		goto h
	}
	Fn2323(m, g)
	a = m.M
	L = e
h:
	dd = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if dd == 0 {
		goto ap
	}
	de = Fn4477(m)
	a = m.M
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b+56))))
	if df != 1 {
		o = 0
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b+48)))
	N = *(*int32)(unsafe.Add(a, uint32(dg+28)))
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		o = N
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bu + 1
	o = N
z:
	aj = b + 48
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn4239(m, dh)
	a = m.M
	bv = b + 52
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	di = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	ak = di + -1
	if ak < 0 {
		goto aq
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+ak<<2)))
	dl = Fn928(m, dk, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(bv)))
	dn = Fn515(m, dm, ak)
	a = m.M
	if -1 < dn {
		goto ar
	}
	Fn4471(m, 16867495, 0)
	a = m.M
ar:
	if o == 0 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+48)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+28)))
	dq = Fn5008(m, dp, o)
	a = m.M
	if -1 < dq {
		goto i
	}
	Fn4471(m, 16912141, 0)
	a = m.M
i:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	Fn4456(m, de)
	a = m.M
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bA == 0 {
		goto as
	}
	Fn5525(m, bA)
	a = m.M
as:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto j
	}
	Fn2323(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if P == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto k
	}
	Fn2323(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if Q == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto l
	}
	Fn2323(m, Q)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if R == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto m
	}
	Fn2323(m, R)
	a = m.M
m:
	Fn2582(m, b)
	a = m.M
	al = L
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 64424509440
	aA = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+44))) = aA
	if aA == 0 {
		goto d
	}
	aB = 0
	aC = Fn1692(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+52))) = aC
	if aC == aB {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aD {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD + 1
at:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	aE = f + 8
	cd = Fn4559(m, d, l1, aE)
	a = m.M
	if cd == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f+64))) = V
	aF = 8
	aG = f + aF
	if l2 != 0 {
		goto au
	}
	z = y + aF
av:
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	cf = *(*int32)(unsafe.Add(a, uint32(aG)))
	W = ce | cf
	*(*int32)(unsafe.Add(a, uint32(aG))) = W
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	dr = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(f+28))) = dr
	if l3 != -1 {
		X = l3
		goto aw
	}
	cg = Fn5356(m)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(cg+140)))
	X = ch
aw:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+56))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(f+36))) = X
	ci = Fn3912(m, d, i, l1, X, W, Y, 1, V)
	a = m.M
	if ci == Y {
		goto d
	}
	aH = Fn5524(m, d, l1, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aH
	if aH != 0 {
		b = f
		goto M
	}
	cj = Fn4469(m)
	a = m.M
	if cj != 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ck, 16903467)
	a = m.M
d:
	Fn4279(m, f)
	a = m.M
	goto L
au:
	z = l2
	goto av
W:
	aM = Fn4588(m, 19611248)
	a = m.M
	if aM != 0 {
		l = aM
		goto X
	}
	Fn1928(m, 19614452)
	a = m.M
	g = 0
	goto Y
n:
	r = 0
	goto c
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cI = Fn4149(m, b, cH)
	a = m.M
	if cI == -1 {
		r = ac
		goto c
	}
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 1
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E == 0 {
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if cz < 1 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(F+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(F+40)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(F+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(F+44)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cD
ax:
	du = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dv
	aY = -1
	cE = Fn4176(m, b, c+32, E, 1)
	a = m.M
	if cE != aY {
		goto n
	}
	r = aY
	goto c
Z:
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if C == 0 {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if ct < 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(D+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(D+40)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(D+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(D+44)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cx
ay:
	ds = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dt
	aX = -1
	cy = Fn4176(m, b, c+16, C, 0)
	a = m.M
	if cy != aX {
		goto n
	}
	r = aX
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967297
	goto ay
A:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4294967297
	goto ax
w:
	cU = Fn4261(m, b)
	a = m.M
	a9 = 0
	dy = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(n))) = dz
	ba = -1
	cV = Fn5004(m, cU, 33, a9, n)
	a = m.M
	if cV == ba {
		goto az
	}
	bb = a9
aA:
	af = bb
	goto x
ac:
	cR = Fn4261(m, b)
	a = m.M
	cS = 0
	dw = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dx
	a8 = -1
	cT = Fn5004(m, cR, 81, a7, n+16)
	a = m.M
	if cT == a8 {
		af = a8
		goto x
	}
	goto w
az:
	bb = ba
	goto aA
aq:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx
	if o == bx {
		goto e
	}
	goto i
	goto i
}
func Fn4299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aZ, h, a0, a1, a2, a3, G, H, I, p, q, a4, a5, J, c, K int32
	var L, N, O, P, Q, R, S, C, T, a6, U, a7, r, s, l, V int32
	var a8, a9, t, W, ba, i, X, Y, D, Z, aa, bb, bc, ab, ac, b int32
	var ad, bd, ae, af, ag, ah, u, be, ai, aj, ak, al, am, bf, an, bg int32
	var v, ao, ap, bh, w, aq, ar, x, y, bi, bj, as, d, at, au, av int32
	var aw, ax, ay, az, aA, E, aB, bk, aC, bl, z, A, aD, F, j, aE int32
	var bm, n, aF, k, aG, bn, f, bo, aH, aI, aJ, o, aK, aL, aM, aN int32
	var aO, aP, bp, bq, g, B, aQ, aR, aS, aT, aU, aV, aW, e int32
	var aX, aY, br, bs int64
	aZ = m.G0
	h = aZ - 16
	m.G0 = h
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a0 == 19655544 {
		goto n
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, a2, 16926775)
	a = m.M
	e = a1
a:
	m.G0 = h + 16
	return e
n:
	a3 = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+136)))
	if H != 0 {
		l = H
		goto f
	}
	I = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	if q == I {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73]))) = a5 + -1
	Fn2386(m, q)
	a = m.M
	c = q
p:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aX
	*(*int64)(unsafe.Add(a, uint32(c+8))) = aX
	K = Fn4679(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	if K != 0 {
		goto q
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		r = L
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		r = L
		goto c
	}
	Fn2323(m, c)
	a = m.M
	s = 0
r:
	if s != 0 {
		goto s
	}
	e = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	V = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l+V)))
	a9 = Fn4681(m, a8, l0, h+V)
	a = m.M
	if a9+-1 < 0 {
		e = a3
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if t != 0 {
		goto t
	}
	i = 0
g:
	X = 19655884
	Y = 0
	D = *(*int32)(unsafe.Add(a, _consts[68]))
	Z = *(*int32)(unsafe.Add(a, _consts[69]))
	if D&4 == Y {
		ac = Z
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	bb = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	bc = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	ab = bb + bc
	ac = Z + ab<<2 + (ab+3)&-4 + 4
u:
	b = Fn4589(m, ac, (int32(uint32(D)>>14)&1+base.B2i32(D&24 != Y))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = X
	ad = *(*int32)(unsafe.Add(a, _consts[71]))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = ad + 1
v:
	Fn2386(m, b)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bd&4 == 0 {
		goto h
	}
	Fn2054(m, b, X)
	a = m.M
h:
	if b == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < af {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	if i == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
j:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	u = b + -8
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if be == ah {
		goto y
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(G+136))) = s
	l = s
	goto f
c:
	s = r
	goto r
o:
	J = Fn4588(m, 19655200)
	a = m.M
	if J == 0 {
		r = I
		goto c
	}
	c = J
	goto p
q:
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	C = c + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = C
	T = c + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | a6&3
	U = P + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = C
	r = c
	goto c
t:
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < W {
		i = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 1
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = ba
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto e
	}
	Fn2323(m, v)
	a = m.M
e:
	if b != 0 {
		goto z
	}
	e = 0
	goto a
y:
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	am = b + -4
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | bf&3
	an = ai + 3824
	bg = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bg + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = u
	goto i
z:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = bh
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(w+136)))
	if aq != 0 {
		aD = aq
		goto A
	}
	ar = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	if y == ar {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73]))) = bj + -1
	Fn2386(m, y)
	a = m.M
	d = y
C:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(d+16))) = aY
	*(*int64)(unsafe.Add(a, uint32(d+8))) = aY
	at = Fn4679(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = at
	if at != 0 {
		goto D
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		z = au
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		z = au
		goto d
	}
	Fn2323(m, d)
	a = m.M
	A = 0
E:
	if A == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w+136))) = A
	aD = A
A:
	F = aD + 12
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	aE = 0
	bm = m.G0
	n = bm - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	aF = Fn2347(m, l0)
	a = m.M
	if aF == -1 {
		g = aE
		goto b
	}
	k = 0
	aG = j + 8
	bn = *(*int32)(unsafe.Add(a, uint32(aG)))
	f = Fn4671(m, bn, k, aF, l0, l1, n+12)
	a = m.M
	if f == k {
		g = k
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if f != bo {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aJ <= 1073741823 {
		goto G
	}
	g = j
b:
	m.G0 = n + 16
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	br = *(*int64)(unsafe.Add(a, uint32(w+152)))
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(w+144)))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = bs
	B = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	if B == 0 {
		e = b
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		e = b
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR == 0 {
		aV = B
		aW = b
		goto m
	}
	e = b
	goto a
m:
	Fn2323(m, aV)
	a = m.M
	e = aW
	goto a
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS <= 1073741823 {
		goto H
	}
	e = 0
	goto a
d:
	A = z
	goto E
B:
	as = Fn4588(m, 19655200)
	a = m.M
	if as == 0 {
		z = ar
		goto d
	}
	d = as
	goto C
D:
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+3836)))
	az = ay + 4
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	E = d + -8
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	aB = d + -4
	bk = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA | bk&3
	aC = ax + 3824
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ay
	*(*int32)(unsafe.Add(a, uint32(az))) = E
	z = d
	goto d
F:
	o = Fn4588(m, 19657632)
	a = m.M
	if o != 0 {
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		g = k
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		g = k
		goto b
	}
	Fn2323(m, f)
	a = m.M
	g = k
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
	g = j
	goto b
I:
	aM = o + 8
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	aN = 16
	aO = o + aN
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	Fn4583(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM))) = f
	bp = *(*int32)(unsafe.Add(a, uint32(j+aN)))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bp + base.B2i32(bq != aP)
	g = o
	goto b
H:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = 0
	if aT != 0 {
		e = aU
		goto a
	}
	aV = b
	aW = aU
	goto m
}
func Fn4418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, q, b, B, g, C, aE, D, E, h, F, G, H, x, I, aF int32
	var aG, aH, aI, J, K, i, j, L, N, O, P, Q, R, aJ, aK, y int32
	var c, S, z, T, aL, aM, U, aN, e, r, V, k, aO, aP, s, W int32
	var X, Y, Z, aa, ab, aQ, aR, ac, aS, f, t, ad, l, aT, aU, u int32
	var ae, af, ag, ah, ai, n, aj, ak, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, al, am, an, a9, ao, ap, o, p, aq, ar int32
	var as, at, au, av, ba, aw, v, ax, ay, az, w, aA, aB, d int32
	var aC, A int64
	_, _ = aZ, a6
	aD = m.G0
	q = aD - 16
	m.G0 = q
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != 0 {
		goto q
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l1 == 0 {
		goto r
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == B {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if C == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto j
	}
	Fn2578(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if D == 0 {
		goto t
	}
	Fn2578(m, D)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if E == 0 {
		goto u
	}
	Fn2578(m, E)
	a = m.M
u:
	h = l0 + 20
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if F == 0 {
		goto v
	}
	Fn2578(m, F)
	a = m.M
v:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(h))) = aC
	G = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if G == 0 {
		goto w
	}
	Fn2578(m, G)
	a = m.M
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if H == 0 {
		goto x
	}
	Fn2578(m, H)
	a = m.M
x:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = A
	d = 0
a:
	m.G0 = q + 16
	return d
r:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if x == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	switch I + 9 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	a5 = *(*int32)(unsafe.Add(a, _consts[48]))
	a6 = Fn4454(m, a5, 16934954, q)
	a = m.M
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a7 != 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if a8 != 0 {
		goto l
	}
	d = 0
	goto a
z:
	a4 = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4467(m, a4, 16808120)
	a = m.M
	goto b
A:
	a3 = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4467(m, a3, 16862214)
	a = m.M
	goto b
B:
	a2 = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4467(m, a2, 16942119)
	a = m.M
	goto b
C:
	a1 = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4467(m, a1, 16913431)
	a = m.M
	goto b
D:
	a0 = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4467(m, a0, 16879812)
	a = m.M
	goto b
E:
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = Fn1228(m, aY)
	a = m.M
	goto b
F:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[75]))
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, aX, aW, aV)
	a = m.M
	goto b
y:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aG != 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aH != 0 {
		goto m
	}
	y = x
	c = 0
G:
	if y != 0 {
		goto H
	}
	S = l0 + 36
I:
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	if z == 0 {
		goto J
	}
	T = Fn9540(m, z)
	a = m.M
	if -1 < T {
		goto K
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aM, 16876201)
	a = m.M
	e = aL
L:
	if e == 0 {
		goto c
	}
	r = Fn4461(m, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if V != -5524 {
		goto M
	}
	Fn4479(m)
	a = m.M
N:
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	s = aP
f:
	Fn4458(m, b, s, e)
	a = m.M
	Fn4486(m, b, r)
	a = m.M
	if c == 0 {
		goto O
	}
	W = Fn4461(m, b)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
P:
	Fn1185(m, W, c)
	a = m.M
	Fn4451(m, b, W)
	a = m.M
O:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z == 0 {
		ai = e
		goto n
	}
c:
	n = 0
	if c == n {
		d = n
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = n
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		d = n
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = n
	goto a
k:
	aF = Fn4403(m, l0+20)
	a = m.M
	d = aF
	goto a
m:
	aI = 0
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	K = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if K == aI {
		goto Q
	}
	i = Fn3310(m, K)
	a = m.M
	if i != 0 {
		goto R
	}
	Fn4479(m)
	a = m.M
Q:
	j = Fn4397(m, l0+20)
	a = m.M
	Fn4462(m, J, j)
	a = m.M
	if j == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N == 0 {
		Q = j
		goto o
	}
d:
	R = b + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = aK
	c = aJ
	goto G
o:
	Fn2323(m, Q)
	a = m.M
	goto d
R:
	Fn4462(m, J, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto d
	}
	Q = i
	goto o
n:
	Fn2323(m, ai)
	a = m.M
	goto c
J:
	aa = 16939127
	ab = Fn9540(m, aa)
	a = m.M
	if -1 < ab {
		goto S
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aR, 16876201)
	a = m.M
	f = aQ
T:
	if f == 0 {
		goto c
	}
	t = Fn4461(m, b)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ad != -5524 {
		goto U
	}
	Fn4479(m)
	a = m.M
V:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	u = aU
g:
	Fn4458(m, b, u, f)
	a = m.M
	Fn4486(m, b, t)
	a = m.M
	if c == 0 {
		goto W
	}
	ae = Fn4461(m, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
X:
	Fn1185(m, ae, c)
	a = m.M
	Fn4451(m, b, ae)
	a = m.M
W:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto c
	}
	ai = f
	goto n
H:
	S = y + 4
	goto I
K:
	U = 0
	aN = Fn3308(m, z, T, 1, U, U)
	a = m.M
	e = aN
	goto L
M:
	k = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[76])))
	if k == 0 {
		goto N
	}
	if r == 0 {
		s = k
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aO != k {
		s = k
		goto f
	}
	Fn4451(m, b, r)
	a = m.M
	s = k
	goto f
S:
	ac = 0
	aS = Fn3308(m, aa, ab, 1, ac, ac)
	a = m.M
	f = aS
	goto T
U:
	l = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[76])))
	if l == 0 {
		goto V
	}
	if t == 0 {
		u = l
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aT != l {
		u = l
		goto g
	}
	Fn4451(m, b, t)
	a = m.M
	u = l
	goto g
l:
	al = 0
	am = b + 88
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	a9 = 0
	ao = *(*int32)(unsafe.Add(a, _consts[75]))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ap == a9 {
		goto Y
	}
	o = Fn3310(m, ap)
	a = m.M
	if o != 0 {
		goto Z
	}
	Fn4479(m)
	a = m.M
Y:
	p = Fn4397(m, l0+20)
	a = m.M
	Fn4462(m, ao, p)
	a = m.M
	if p == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar == 0 {
		au = p
		goto p
	}
e:
	av = b + 88
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = an + 24
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba
	if v == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto h
	}
	Fn2323(m, v)
	a = m.M
h:
	az = b + 88
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = an
	if w == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto i
	}
	Fn2323(m, w)
	a = m.M
i:
	d = al
	goto a
p:
	Fn2323(m, au)
	a = m.M
	goto e
Z:
	Fn4462(m, ao, o)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto e
	}
	au = o
	goto p
}
func Fn4540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, e, d, k, w, x, y, z int64
	var A, B, C, l, D, S, g, h, E, n, T, F, U, V, G, o int32
	var H, I, c, i, W, J, p, K, L, q, X, N, Y, Z, aa, f int32
	var j, ab, O, P, ac, ad, r, Q, s, ae, R, af, ag int32
	t = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	A = l0 + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < 1 {
		k = t
		c = B
		goto h
	}
	C = 0
	b = t
	l = C
	D = C
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = S + l
	h = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if h == 0 {
		goto c
	}
	E = h + 32
	u = *(*int64)(unsafe.Add(a, uint32(E)))
	v = u | b
	if u == v {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = v
	n = h + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if T&2 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	V = U | 2
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
c:
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if 63 < G {
		d = b
		goto a
	}
	e = int64(1) << (uint(base.I64_extend_i32_u(G)) % 64)
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	switch o + -83 {
	case 0:
		goto j
	case 1:
		goto g
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		d = b
		goto a
	case 4:
		goto k
	case 28:
		goto l
	default:
	}
	if o == 266 {
		goto g
	}
	if o != 61 {
		d = b
		goto a
	}
g:
	d = e | b
a:
	H = D + 1
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if H < I {
		b = d
		l = l + 32
		D = H
		goto i
	}
	k = d
	c = I
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if i == 0 {
		f = c
		goto d
	}
	if c < 1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = W + c<<5 + -32
	if J == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = p + -74
	if 30 < uint32(K) {
		goto m
	}
	if int32(1)<<(uint(K)%32)&1610612743 != 0 {
		j = c
		goto f
	}
m:
	switch p + -257 {
	case 0, 3:
		j = c
		goto f
	case 1, 2:
		goto e
	default:
	}
	if p == 33 {
		j = c
		goto f
	}
e:
	L = i + 32
	w = *(*int64)(unsafe.Add(a, uint32(L)))
	x = w | k
	if w == x {
		f = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(L))) = x
	q = i + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if X&2 != 0 {
		f = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Z = Y | 2
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = aa
d:
	if f < 1 {
		goto b
	}
	j = f
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	O = ab + j<<5
	P = O + -32
	if P == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac<<3)+uint32(_consts[65]))))
	if ad&8 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(O+-8)))
	Q = r + 32
	y = *(*int64)(unsafe.Add(a, uint32(Q)))
	z = y | k
	if y == z {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = z
	s = r + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae&2 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ag = af | 2
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ag)
b:
	return
j:
	if e&b == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 87
n:
	d = b & (e ^ -1)
	goto a
k:
	d = b & (e ^ -1)
	goto a
l:
	d = b & (e ^ -1)
	goto a
}
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, t, Z, aa, ab, ac, u, v, w, x, j, ad, c, h, ae int32
	var af, ag, d, k, ah, y, l, z, ai, aj, A, ak, n, B, C, D int32
	var al, am, E, an, o, f, g, F, G, ao, H, p, I, J, ap, e int32
	var K, i, aq, L, q, N, O, P, Q, R, S, ar, T, U, V, W int32
	var r, as, X, s int32
	var at float64
	Y = m.G0
	b = Y - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0+3820)))
	if t == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if Z == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(l3+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	u = 32
	at = *(*float64)(unsafe.Add(a, uint32(l3+u)))
	*(*float64)(unsafe.Add(a, uint32(b+56))) = at
	v = 16
	w = b + v
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 16856896
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 16817659
	*(*int32)(unsafe.Add(a, uint32(b+36))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+u))) = 16903652
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16926925
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16861333
	x = 16777638
	j = 0
	ad = m.G0
	c = ad - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	h = Fn5126(m, x, j)
	a = m.M
	if h < j {
		d = j
		goto c
	}
	if h != 0 {
		goto i
	}
	d = 19619644
c:
	m.G0 = c + 16
	if d != 0 {
		goto j
	}
	k = 0
	ah = m.G0
	y = 16
	l = ah - y
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	Fn4472(m, 16813526, k, k)
	a = m.M
	m.G0 = l + y
a:
	m.G0 = b + 80
	return
b:
	r = 0
	as = m.G0
	X = 16
	s = as - X
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	Fn4472(m, 16813526, r, r)
	a = m.M
	m.G0 = s + X
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	F = l0 + 3820
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if ao < 1 {
		goto k
	}
	H = 0
	p = H
	I = H
	J = G
l:
	ap = *(*int32)(unsafe.Add(a, uint32(J+12)))
	e = *(*int32)(unsafe.Add(a, uint32(ap+p)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
m:
	i = Fn899(m, e, b+72, 2, 0)
	a = m.M
	if i != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aq = m.G0
	L = 16
	q = aq - L
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	Fn4472(m, 16960893, b, 0)
	a = m.M
	m.G0 = q + L
d:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	R = I + 1
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if R < ar {
		p = p + 4
		I = R
		J = S
		goto l
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	if f == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
	goto a
h:
	D = Fn9540(m, l1)
	a = m.M
	if -1 < D {
		goto o
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, am, 16876201)
	a = m.M
	o = al
p:
	if o == 0 {
		goto b
	}
	f = 0
	g = o
	goto e
j:
	z = Fn9540(m, l1)
	a = m.M
	if -1 < z {
		goto q
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aj, 16876201)
	a = m.M
	n = ai
r:
	if n != 0 {
		f = d
		g = n
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	if h == 1 {
		af = Fn5127(m, c+8, c+4)
		a = m.M
		d = af
		goto c
	}
	ag = Fn5128(m, c+8, c+4, 0, h)
	a = m.M
	d = ag
	goto c
q:
	A = 0
	ak = Fn3308(m, l1, z, 1, A, A)
	a = m.M
	n = ak
	goto r
o:
	E = 0
	an = Fn3308(m, l1, D, 1, E, E)
	a = m.M
	o = an
	goto p
n:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
	goto d
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, b, ax, d, ay, az, aA, f, aB, aC, aD, I, aE, aF, g, z int32
	var aG, J, aH, K, aI, aJ, L, aK, h, aL, aM, aN, N, aO, aP, A int32
	var O, aQ, j, P, aR, aS, k, l, Q, aT, n, aU, R, S, T, U int32
	var V, aV, W, B, X, Y, w, Z, aW, o, aX, aa, ab, aY, aZ, ac int32
	var E, ad, a0, p, ae, a1, a2, q, r, af, a3, s, a4, ag, ah, ai int32
	var aj, ak, a5, al, C, am, an, x, ao, a6, t, a7, ap, aq, ar, a8 int32
	var u, a9, ba, v, F, y, D, bb, as, at, G, bc, bd, be, H, bf int32
	var bg, au, av, e, c int32
	var i int64
	_, _, _, _, _ = aE, aO, bb, bc, bg
	aw = m.G0
	b = aw - 96
	m.G0 = b
	if uint32(l2+-1) < 2 {
		goto j
	}
	ax = Fn4626(m, 16795881, l2, 1, 2)
	a = m.M
	if ax != 0 {
		goto j
	}
	c = 0
a:
	m.G0 = b + 96
	return c
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&16 != 0 {
		goto k
	}
	aA = m.G0
	f = aA - 16
	m.G0 = f
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 19619644 {
		goto l
	}
	I = 16896318
m:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(f))) = 16795881
	aE = Fn4454(m, aB, 16823403, f)
	a = m.M
	m.G0 = f + 16
	c = 0
	goto a
k:
	if l2 < 2 {
		g = 19619644
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = aF
n:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aG+80)))
	if J != 0 {
		goto o
	}
	K = 0
p:
	if K == 0 {
		goto q
	}
	aI = Fn524(m, g, b+24, 0)
	a = m.M
	if aI != 0 {
		c = z
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	ac = L
	E = 0
r:
	if E != 0 {
		goto s
	}
	ad = d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if ac != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	a0 = m.G0
	p = a0 - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	ae = p + 12
	Fn3245(m, ae)
	a = m.M
	a1 = Fn3325(m, ae, 16922611, b)
	a = m.M
	if -1 < a1 {
		goto v
	}
	Fn3249(m, p+12)
	a = m.M
	q = 0
w:
	m.G0 = p + 48
	if q == 0 {
		goto x
	}
	r = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*int32)(unsafe.Add(a, _consts[77]))
	s = Fn4499(m, af, a3, q, d, r, r)
	a = m.M
	if s == r {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	Fn4458(m, af, a4, s)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto d
	}
	Fn2323(m, s)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		c = r
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		c = r
		goto a
	}
	Fn2323(m, q)
	a = m.M
	c = r
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	I = aD
	goto m
q:
	if g == 19619644 {
		goto y
	}
	aK = m.G0
	h = aK - 16
	m.G0 = h
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 19619644 {
		goto z
	}
	N = 16896318
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(h))) = 16795881
	aO = Fn4454(m, aL, 16823403, h)
	a = m.M
	m.G0 = h + 16
	c = z
	goto a
o:
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	K = base.B2i32(aH != 0)
	goto p
y:
	aP = Fn4787(m, d, b+72)
	a = m.M
	switch aP {
	default:
	case 1, 2:
		A = 16961565
		goto c
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac = aY
	E = aZ
	goto r
z:
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	N = aN
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	O = b + 16
	aQ = m.G0
	j = aQ - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	P = j + 12
	Fn3245(m, P)
	a = m.M
	aR = Fn3325(m, P, A, O)
	a = m.M
	if -1 < aR {
		goto E
	}
	Fn3249(m, j+12)
	a = m.M
	k = 0
F:
	m.G0 = j + 48
	if k == 0 {
		goto G
	}
	l = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, _consts[77]))
	n = Fn4499(m, Q, aT, k, d, l, l)
	a = m.M
	if n == l {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn4458(m, Q, aU, n)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, n)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		c = l
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		c = l
		goto a
	}
	Fn2323(m, k)
	a = m.M
	c = l
	goto a
D:
	A = 16922611
	goto c
C:
	A = 16961596
	goto c
B:
	A = 16870469
	goto c
G:
	V = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	W = aV + 88
	B = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	if B == V {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	if Y != 0 {
		goto f
	}
	Fn2323(m, B)
	a = m.M
f:
	w = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, _consts[77]))
	o = Fn4499(m, Z, aW, w, d, w, w)
	a = m.M
	if o == w {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Fn4458(m, Z, aX, o)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	c = w
	goto a
E:
	aS = Fn3264(m, j+12)
	a = m.M
	k = aS
	goto F
s:
	ad = E
	goto t
u:
	ar = b + 72
	a8 = m.G0
	u = a8 - 32
	m.G0 = u
	a9 = *(*int32)(unsafe.Add(a, uint32(b+76)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+80)))
	v = Fn5098(m, a9, ba)
	a = m.M
	if v != 0 {
		goto H
	}
	Fn4479(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	y = Fn3330(m, 16922611, u)
	a = m.M
	if y == 0 {
		goto I
	}
	D = 0
	bb = Fn4501(m, y, F, D)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		e = D
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		e = D
		goto b
	}
	Fn2323(m, y)
	a = m.M
	e = D
b:
	m.G0 = u + 32
	if g == 19619644 {
		c = e
		goto a
	}
	Fn519(m, b+24)
	a = m.M
	c = e
	goto a
x:
	ak = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	al = a5 + 88
	C = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	if C == ak {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto h
	}
	Fn2323(m, C)
	a = m.M
h:
	x = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*int32)(unsafe.Add(a, _consts[77]))
	t = Fn4499(m, ao, a6, x, d, x, x)
	a = m.M
	if t == x {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn4458(m, ao, a7, t)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	Fn2323(m, t)
	a = m.M
i:
	c = x
	goto a
v:
	a2 = Fn3264(m, p+12)
	a = m.M
	q = a2
	goto w
H:
	bd = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bd != 19578504 {
		goto J
	}
	e = v
	goto b
I:
	Fn4479(m)
	a = m.M
	G = 0
	bc = Fn4501(m, G, F, G)
	a = m.M
	e = G
	goto b
J:
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = be
	H = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = Fn4454(m, bf, 16798471, u+16)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		e = H
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		e = H
		goto b
	}
	Fn2323(m, v)
	a = m.M
	e = H
	goto b
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ae, b, af, ag, c, t, ah, u, ai, v, aj, ak, w, x, y int32
	var al, z, am, A, an, ao, B, ap, d, aq, ar, C, as, D, E, g int32
	var h, F, G, H, i, I, at, J, j, k, au, av, aw, K, ax, l int32
	var L, n, o, N, O, P, p, Q, ay, R, q, r, az, aA, S, aB int32
	var aC, T, U, aD, V, e, W, X, aE, aF, Y, aG, f, Z, aa, ab int32
	var ac int32
	var s, aH, aI, aJ, aK, aL, aM int64
	_ = ad
	ad = 0
	ae = m.G0
	b = ae - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	af = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ag = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = af
	c = m.T0[l0].(func(*base.Module) int32)(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[78])) = ag
	if c != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	t = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if u == t {
		v = t
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = ai
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	w = ak + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	if v == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aH
	ab = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = ab
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(ab))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aJ
	ac = -1
m:
	m.G0 = b + 32
	return ac
f:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	ac = 0
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	goto a
j:
	y = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if z == y {
		A = y
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = am
n:
	if A != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[1]))
		B = ao + 88
		ap = *(*int32)(unsafe.Add(a, uint32(B)))
		*(*int32)(unsafe.Add(a, uint32(B))) = an
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[1]))
		C = ar + 88
		as = *(*int32)(unsafe.Add(a, uint32(C)))
		*(*int32)(unsafe.Add(a, uint32(C))) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
		D = 3
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
		goto a
	}
	if d == 19618688 {
		goto o
	}
	E = 19618688
	g = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if g != 0 {
		goto p
	}
	h = d
q:
	if h != E {
		goto r
	}
	k = 1
g:
	if k == 0 {
		goto s
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	goto f
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if au != 17256000 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aw + 88
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	goto a
c:
	k = j
	goto g
p:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if H < 1 {
		j = G
		goto c
	}
	i = g + 16
	I = H
u:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if at == E {
		goto v
	}
	J = I + -1
	if J == 0 {
		j = G
		goto c
	}
	i = i + 4
	I = J
	goto u
w:
	j = 0
	goto c
r:
	F = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if F != 0 {
		h = F
		goto q
	}
	goto w
v:
	k = 1
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if l == 19619052 {
		goto x
	}
	L = 19619052
	n = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if n != 0 {
		goto y
	}
	o = l
z:
	if o != L {
		goto A
	}
	r = 1
h:
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[1]))
		S = aA + 88
		aB = *(*int32)(unsafe.Add(a, uint32(S)))
		*(*int32)(unsafe.Add(a, uint32(S))) = az
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
		goto a
	}
x:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if aC != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
i:
	U = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aD + 88
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	if e == U {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = aF + 88
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6
	goto a
e:
	r = q
	goto h
y:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if P < 1 {
		q = O
		goto e
	}
	p = n + 16
	Q = P
C:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if ay == L {
		goto D
	}
	R = Q + -1
	if R == 0 {
		q = O
		goto e
	}
	p = p + 4
	Q = R
	goto C
E:
	q = 0
	goto e
A:
	N = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if N != 0 {
		o = N
		goto z
	}
	goto E
D:
	r = 1
	goto h
B:
	T = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if T != 0 {
		goto f
	}
	goto i
	goto i
}
func Fn5015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, g, Q, R, d, aM, aN, k, aO, aP, aQ, l, S, aR, T int32
	var aS, U, aT, aU, n, aV, aW, aX, o, V, aY, W, aZ, X, a0, a1 int32
	var p, a2, a3, a4, q, Y, a5, Z, a6, aa, ab, a7, a8, r, a9, ba int32
	var bb, s, ac, bc, ad, bd, ae, af, be, bf, t, bg, bh, bi, u, ag int32
	var bj, ah, bk, ai, bl, bm, v, bn, bo, bp, I, aj, ak, J, bq, h int32
	var K, al, am, an, br, ao, bs, w, ap, L, aq, bt, x, bu, ar, y int32
	var as, z, A, bv, B, at, bw, au, av, e, i, bx, aw, by, ax, ay int32
	var az, N, bz, j, O, aA, aB, aC, bA, aD, bB, C, aE, P, aF, bC int32
	var D, bD, aG, E, aH, F, G, bE, H, aI, bF, aJ, aK, f, c int32
	var bG, bH int64
	_, _, _, _, _, _ = bs, bu, bv, bB, bD, bE
	aL = m.G0
	b = aL - 48
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	if l2 != 6 {
		goto f
	}
	if l3 == 0 {
		d = l1
		goto i
	}
f:
	g = 0
	Q = 6
	R = Fn4625(m, l1, l2, g, l3, 19660148, Q, Q, g, g, b)
	a = m.M
	if R == g {
		c = g
		goto a
	}
	d = R
i:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = m.G0
	k = aN - 16
	m.G0 = k
	aO = Fn1789(m, aM, k+12)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aP == 0 {
		l = aO
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aQ, 16788227)
	a = m.M
	l = -1
j:
	m.G0 = k + 16
	if l != -1 {
		goto g
	}
	S = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(aR+88)))
	if T == S {
		U = S
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = aS
k:
	if U == 0 {
		goto g
	}
	c = 0
a:
	m.G0 = b + 48
	return c
g:
	aT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aU = m.G0
	n = aU - 16
	m.G0 = n
	aV = Fn1789(m, aT, n+12)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aW == 0 {
		o = aV
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aX, 16788227)
	a = m.M
	o = -1
l:
	m.G0 = n + 16
	if o != -1 {
		goto m
	}
	V = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if W == V {
		X = V
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aZ
n:
	if X != 0 {
		c = 0
		goto a
	}
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a1 = m.G0
	p = a1 - 16
	m.G0 = p
	a2 = Fn1789(m, a0, p+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a3 == 0 {
		q = a2
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a4, 16788227)
	a = m.M
	q = -1
o:
	m.G0 = p + 16
	if q != -1 {
		goto p
	}
	Y = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if Z == Y {
		aa = Y
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = a6
q:
	if aa != 0 {
		c = 0
		goto a
	}
p:
	ab = 12
	a7 = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	a8 = m.G0
	r = a8 - 16
	m.G0 = r
	a9 = Fn1789(m, a7, r+ab)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ba == 0 {
		s = a9
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bb, 16788227)
	a = m.M
	s = -1
r:
	m.G0 = r + 16
	if s != -1 {
		goto s
	}
	ac = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if ad == ac {
		ae = ac
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = bd
t:
	if ae != 0 {
		c = 0
		goto a
	}
s:
	af = 16
	be = *(*int32)(unsafe.Add(a, uint32(d+af)))
	bf = m.G0
	t = bf - af
	m.G0 = t
	bg = Fn1789(m, be, t+12)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bh == 0 {
		u = bg
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bi, 16788227)
	a = m.M
	u = -1
u:
	m.G0 = t + 16
	if u != -1 {
		goto v
	}
	ag = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if ah == ag {
		ai = ag
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bk
w:
	if ai != 0 {
		c = 0
		goto a
	}
v:
	bl = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bm = m.G0
	v = bm - 16
	m.G0 = v
	bn = Fn1789(m, bl, v+12)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bo == 0 {
		I = bn
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bp, 16788227)
	a = m.M
	I = -1
x:
	m.G0 = v + 16
	if I == -1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 429496729644
	aj = l0 + 8
	bG = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	ak = b + 32
	J = l0 + 16
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	h = bq + 1
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if K != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if h < al {
		goto A
	}
	am = h
B:
	an = am + al
	br = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ao = Fn2580(m, an, br)
	a = m.M
	if ao != 0 {
		z = ao
		A = an
		goto b
	}
	bs = Fn4493(m)
	a = m.M
	B = -1
d:
	if B != -1 {
		goto C
	}
	c = 0
	goto a
h:
	c = 19619644
	goto a
y:
	i = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if aw == i {
		ax = i
		goto D
	}
	by = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = by
D:
	if ax != 0 {
		c = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 429496729644
	ay = l0 + 8
	bH = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	az = b + 32
	N = l0 + 16
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	j = bz + 1
	O = *(*int32)(unsafe.Add(a, uint32(az)))
	if O != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if j < aA {
		goto F
	}
	aB = j
G:
	aC = aB + aA
	bA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aD = Fn2580(m, aC, bA)
	a = m.M
	if aD != 0 {
		F = aD
		G = aC
		goto c
	}
	bB = Fn4493(m)
	a = m.M
	H = -1
e:
	if H == -1 {
		c = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aI
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bF
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK == 0 {
		c = i
		goto a
	}
	f = aI + aJ*44
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+16))) = u
	*(*int32)(unsafe.Add(a, uint32(f+12))) = s
	*(*int32)(unsafe.Add(a, uint32(f+8))) = q
	*(*int32)(unsafe.Add(a, uint32(f+4))) = o
	goto h
C:
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aj))) = at
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bw
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = av
	if av != 0 {
		goto H
	}
	c = 0
	goto a
I:
	bv = Fn4493(m)
	a = m.M
	B = -1
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	*(*int32)(unsafe.Add(a, uint32(b+36))) = A
	B = 0
	goto d
z:
	w = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if h < w {
		z = K
		A = w
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+40)))
	L = ap * w
	aq = w << 1
	if h < aq {
		x = aq
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+44)))
	x = bt + h
J:
	if -1 < L {
		goto K
	}
	bu = Fn4493(m)
	a = m.M
	B = -1
	goto d
A:
	am = 0
	goto B
K:
	ar = x * ap
	y = Fn2581(m, K, ar)
	a = m.M
	if y == 0 {
		goto I
	}
	as = ar - L
	if as == 0 {
		z = y
		A = x
		goto b
	}
	base.MemoryFill(m, y+L, int32(0), as)
	z = y
	A = x
	goto b
H:
	e = at + au*44
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e+20))) = I
	*(*int32)(unsafe.Add(a, uint32(e+16))) = u
	*(*int32)(unsafe.Add(a, uint32(e+12))) = s
	*(*int32)(unsafe.Add(a, uint32(e+8))) = q
	*(*int32)(unsafe.Add(a, uint32(e+4))) = o
	goto h
L:
	bE = Fn4493(m)
	a = m.M
	H = -1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(az))) = F
	*(*int32)(unsafe.Add(a, uint32(b+36))) = G
	H = 0
	goto e
E:
	C = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if j < C {
		F = O
		G = C
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+40)))
	P = aE * C
	aF = C << 1
	if j < aF {
		D = aF
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+44)))
	D = bC + j
M:
	if -1 < P {
		goto N
	}
	bD = Fn4493(m)
	a = m.M
	H = -1
	goto e
F:
	aB = 0
	goto G
N:
	aG = D * aE
	E = Fn2581(m, O, aG)
	a = m.M
	if E == 0 {
		goto L
	}
	aH = aG - P
	if aH == 0 {
		F = E
		G = D
		goto c
	}
	base.MemoryFill(m, E+P, int32(0), aH)
	F = E
	G = D
	goto c
}
func Fn5043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, ap, aq, A, s, ar, as, B, at, au, t, C, av, D, E int32
	var F, G, H, b, aw, ax, l, n, ay, az, I, J, u, f, K, L int32
	var N, O, P, v, Q, aA, R, aB, c, w, S, T, g, x, U, aC int32
	var V, aD, W, X, aE, Y, h, y, Z, aF, aa, ab, aG, ac, aH, ad int32
	var aI, o, aJ, ae, af, ag, i, d, aK, ah, aL, ai, z, aj, ak, aM int32
	var p, aN, al, am, an, j, e, aO, ao, k int32
	_, _, _, _, _, _, _, _ = au, av, aI, aJ, aK, aM, aN, aO
	q = 0
	r = -1
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = m.G0
	A = 16
	s = aq - A
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	ar = Fn5582(m, ap, 16901921, q, q)
	a = m.M
	m.G0 = s + A
	if ar < 0 {
		k = r
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))))
	if as == 4 {
		goto j
	}
	B = 0
	at = Fn5066(m, l0+114052, 1889, B)
	a = m.M
	if at < B {
		k = r
		goto a
	}
j:
	au = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 0 {
		goto k
	}
	C = 1
l:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(C)
	if t == 0 {
		goto m
	}
	av = Fn5057(m, 19666088, -1, 0)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if D != 0 {
		goto n
	}
	b = 0
o:
	if b != 0 {
		goto p
	}
	c = 19731580
b:
	if c == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if w == 0 {
		goto c
	}
	S = 0
	T = base.B2i32(l1 != S)
	if l2 == S {
		goto r
	}
	g = w
	x = b<<2 + c + 12
s:
	U = g + 72
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l1
	V = g + 80
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = W + 1
t:
	*(*int32)(unsafe.Add(a, uint32(V))) = l2
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	X = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[81]))) = T - base.B2i32(aC != 0) + aE
	Y = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if Y != 0 {
		g = Y
		x = x + -4
		goto s
	}
c:
	aI = 920
	o = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	aJ = base.B2i32(o == 1)
	if o == 1 {
		goto u
	}
	ae = o
v:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(ae)
	if o == 1 {
		goto d
	}
	af = 19666088
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ag&1 == 0 {
		goto e
	}
	i = ag
w:
	if i&2 == 0 {
		goto x
	}
	Fn5157(m, af, 1905, af)
	a = m.M
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if aL != 0 {
		goto y
	}
	ai = 0
z:
	z = Fn4952(m, 6, ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		k = z
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		k = z
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return z
a:
	return k
k:
	C = t
	goto l
n:
	E = D
	F = 0
A:
	G = F + 1
	H = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if H != 0 {
		E = H
		F = G
		goto A
	}
	b = G
	goto o
q:
	aM = 920
	p = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	aN = base.B2i32(p == 1)
	if p == 1 {
		goto B
	}
	al = p
C:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(al)
	if p == 1 {
		goto f
	}
	am = 19666088
	an = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if an&1 == 0 {
		goto g
	}
	j = an
D:
	if j&2 == 0 {
		goto E
	}
	Fn5157(m, am, 1905, am)
	a = m.M
f:
	k = r
	goto a
p:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(b) {
		goto F
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	l = ax + b<<3
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if n == aw {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31]))) = az + -1
	Fn2386(m, n)
	a = m.M
	u = n
G:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	f = u
H:
	K = b << 2
	if K == 0 {
		goto I
	}
	base.MemoryFill(m, f+16, int32(0), K)
I:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	v = f + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	Q = f + -4
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aA&3
	R = L + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	c = f
	goto b
i:
	c = 0
	goto b
J:
	J = Fn4493(m)
	a = m.M
	if J != 0 {
		f = J
		goto H
	}
	goto i
h:
	I = Fn4590(m, 19637168, b)
	a = m.M
	if I != 0 {
		u = I
		goto G
	}
	goto i
F:
	if 536870907 < uint32(b) {
		goto J
	}
	goto h
r:
	h = w
	y = b<<2 + c + 12
K:
	Z = h + 80
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = h + 72
	aG = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	ac = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[81]))) = T - base.B2i32(aG != aa) + aH
	ad = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ad != 0 {
		h = ad
		y = y + -4
		goto K
	}
	goto c
u:
	ae = 0
	goto v
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto e
x:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	aK = base.B2i32(d == i&255)
	if d == i&255 {
		goto M
	}
	ah = d
N:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(ah)
	if d == i&255 {
		goto d
	}
	if d&1 != 0 {
		i = d
		goto w
	}
	goto L
M:
	ah = 0
	goto N
y:
	ai = 24607
	goto z
B:
	al = 0
	goto C
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	goto g
E:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	aO = base.B2i32(e == j&255)
	if e == j&255 {
		goto P
	}
	ao = e
Q:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(ao)
	if e == j&255 {
		goto f
	}
	if e&1 != 0 {
		j = e
		goto D
	}
	goto O
P:
	ao = 0
	goto Q
}
func Fn5272(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, O, b, n, P, y, o, Q, R, p, z, S, T, A, i, B int32
	var q, r, c, s, C, U, V, W, X, j, Y, D, E, F, f, d int32
	var Z, G, H, g, t, u, v, w, aa, k, ab, I, J, K, h, e int32
	var ac, L, ad int32
	var l, N int64
	_, _, _, _, _, _, _, _, _ = R, S, T, X, Y, Z, aa, ab, ac
	x = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	if l1 == x {
		goto a
	}
	n = 0
	P = m.G0
	y = 16
	o = P - y
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	Q = Fn5582(m, l1, 16782836, n, n)
	a = m.M
	m.G0 = o + y
	if -1 < Q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929437
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16782812
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 16
	return
a:
	R = 920
	p = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if p != 0 {
		goto j
	}
	z = 1
k:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(z)
	if p == 0 {
		goto l
	}
	S = Fn5057(m, 19666088, -1, 0)
	a = m.M
l:
	T = 936
	l = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, _consts[82])) = l + 1
	A = *(*int32)(unsafe.Add(a, _consts[83]))
	if A != 0 {
		goto m
	}
	i = 19731640
	*(*int32)(unsafe.Add(a, _consts[83])) = i
	*(*int32)(unsafe.Add(a, _consts[84])) = i
	Fn5273(m, b, i, l, 0)
	a = m.M
	s = i
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = s
	t = U
	u = V
	v = W
	w = C
c:
	aa = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto p
	}
	I = k
q:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(I)
	if k == 1 {
		goto d
	}
	J = 19666088
	K = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if K&1 == 0 {
		goto e
	}
	h = K
r:
	if h&2 == 0 {
		goto s
	}
	Fn5157(m, J, 1905, J)
	a = m.M
d:
	if g == 0 {
		goto f
	}
	if g == 19731640 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	Fn2578(m, ad)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
j:
	z = p
	goto k
g:
	H = 0
	g = H
	t = H
	u = 16929571
	v = B
	w = q
	goto c
m:
	B = 16782812
	q = 1
	r = Fn2576(m, q, 115707)
	a = m.M
	if r == 0 {
		goto g
	}
	c = (r + 11) & -8
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = r
	if c == 0 {
		goto g
	}
	base.MemoryCopy(m, c, int32(17344968), int32(115696))
	if !(0 <= l) {
		g = c
		t = 0
		u = 16972932
		v = B
		w = q
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = c
	Fn5273(m, b, c, l, A)
	a = m.M
	s = c
	goto n
o:
	X = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	Y = base.B2i32(j == 1)
	if j == 1 {
		goto t
	}
	D = j
u:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(D)
	if j == 1 {
		goto h
	}
	E = 19666088
	F = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if F&1 == 0 {
		goto i
	}
	f = F
v:
	if f&2 == 0 {
		goto w
	}
	Fn5157(m, E, 1905, E)
	a = m.M
h:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	goto b
t:
	D = 0
	goto u
i:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto i
w:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	Z = base.B2i32(d == f&255)
	if d == f&255 {
		goto y
	}
	G = d
z:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(G)
	if d == f&255 {
		goto h
	}
	if d&1 != 0 {
		f = d
		goto v
	}
	goto x
y:
	G = 0
	goto z
p:
	I = 0
	goto q
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto e
s:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	ac = base.B2i32(e == h&255)
	if e == h&255 {
		goto B
	}
	L = e
C:
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(L)
	if e == h&255 {
		goto d
	}
	if e&1 != 0 {
		h = e
		goto r
	}
	goto A
B:
	L = 0
	goto C
}
func Fn5279(m *base.Module, l0 int32) {
	a := m.M
	var I, J, f, h, d, K, L, s, N, i, O, t, u, c, P, v int32
	var w, x, b, n, y, Q, z, o, p, q, A, R, S, B, T, U int32
	var j, V, C, D, g, e, W, E, X, F, Y, G, Z, H, aa, ab int32
	var ac, k, l, ad, ae, af, ag, ah, ai, aj, r, ak, al, am, an, ao int32
	var ap int32
	_, _, _, _, _, _, _, _, _, _ = Q, V, W, ab, ad, af, ag, ah, ai, aj
	I = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == I {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l0 != K {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if L != 0 {
	}
	s = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N & -17
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = i
	*(*int32)(unsafe.Add(a, _consts[9])) = i
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4651(m, O, d, i)
	a = m.M
a:
	t = l0 + 3696
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto e
	}
	c = u
f:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == P {
		goto g
	}
	v = 0
	Fn5280(m, c, v, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c != w+114856 {
		goto h
	}
	base.MemoryCopy(m, c, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(w+3700))) = c
i:
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if x != 0 {
		c = x
		goto f
	}
e:
	b = h + 920
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto j
	}
	y = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	if n == 0 {
		goto l
	}
	Q = Fn5057(m, b, -1, 0)
	a = m.M
l:
	z = h + 924
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if o == 0 {
		goto b
	}
	if o == l0 {
		A = z
		goto m
	}
	p = o
n:
	q = *(*int32)(unsafe.Add(a, uint32(p+3644)))
	if q == 0 {
		goto b
	}
	if q != l0 {
		p = q
		goto n
	}
	A = p + 3644
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if R != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+3644)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	B = h + 928
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T != l0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(h+924)))
	if U != 0 {
		goto q
	}
p:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V = base.B2i32(j == 1)
	if j == 1 {
		goto r
	}
	C = j
s:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	if j == 1 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D&1 == 0 {
		goto d
	}
	g = D
t:
	if g&2 == 0 {
		goto u
	}
	Fn5157(m, b, 1905, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[85])))
	Fn2578(m, X)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = 0
	Fn4878(m, l0+4136)
	a = m.M
	if l0 == 19731640 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	Fn2578(m, Y)
	a = m.M
v:
	m.G0 = f + 16
	return
q:
	ao = *(*int32)(unsafe.Add(a, _consts[89]))
	ap = Fn9480(m, ao)
	a = m.M
	Fn5228(m, ap, 1, 16890153, 16807961, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = *(*int32)(unsafe.Add(a, _consts[89]))
	an = Fn9480(m, am)
	a = m.M
	Fn5228(m, an, 1, 16890153, 16822201, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = *(*int32)(unsafe.Add(a, _consts[89]))
	al = Fn9480(m, ak)
	a = m.M
	Fn5228(m, al, 1, 16890153, 16841958, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	G = 16822003
	Z = m.G0
	H = Z - 16
	m.G0 = H
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if aa != 0 {
		goto w
	}
	ab = 0
	ac = 1
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(ac)
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	l = Fn9480(m, k)
	a = m.M
	ad = Fn5844(m, l, 17032012, 20)
	a = m.M
	ae = Fn9540(m, G)
	a = m.M
	af = Fn5844(m, l, G, ae)
	a = m.M
	ag = Fn5844(m, l, 17032206, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = f
	ah = Fn9572(m, k, 16788511, f)
	a = m.M
	ai = Fn9492(m, 10, k)
	a = m.M
	aj = Fn9475(m, k)
	a = m.M
	r = 0
	Fn5228(m, l, r, r, r, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2578(m, c)
	a = m.M
	goto i
j:
	y = n
	goto k
r:
	C = 0
	goto s
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto d
u:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	W = base.B2i32(e == g&255)
	if e == g&255 {
		goto y
	}
	E = e
z:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto t
	}
	goto x
y:
	E = 0
	goto z
w:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, d, p, F, G, aj, q, ak, r, s, H, b, al, t, am, j int32
	var u, I, e, J, K, v, an, ao, ap, w, aq, k, x, L, f, N int32
	var O, l, ar, as, P, Q, at, E, R, S, n, T, au, y, av, z int32
	var A, U, g, V, aw, ax, ay, B, az, o, C, W, h, X, Y, D int32
	var i, Z, aA, aa, ab, aB, ac, ad, ae, af, ag, aC, ah, aD, c int32
	_, _, _ = am, aq, az
	ai = m.G0
	d = ai - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if p != 132 {
		goto q
	}
	n = 0
b:
	T = d + 8
	au = m.G0
	y = au - 16
	m.G0 = y
	av = Fn2868(m, l0, l1, y+12)
	a = m.M
	if T == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av
r:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 1 {
		g = 0
		goto c
	}
	if z&1 != 0 {
		goto s
	}
	g = z
c:
	m.G0 = y + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if p == 132 {
		goto t
	}
	V = d + 12
u:
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	ax = Fn3444(m, l1, 16941146)
	a = m.M
	if ax != 0 {
		goto h
	}
	ay = m.G0
	B = ay - 16
	m.G0 = B
	az = Fn2868(m, 19638760, l1, B+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if o == 1 {
		goto i
	}
	if o&1 == 0 {
		goto v
	}
	C = o & -2
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		h = C
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	h = C
j:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		D = h
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		D = h
		goto d
	}
	Fn2323(m, h)
	a = m.M
	D = h
d:
	m.G0 = B + 16
	if g != D {
		goto h
	}
	c = 11
a:
	m.G0 = d + 16
	return c
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aD
	c = 12
	goto a
q:
	if p == 1255 {
		goto x
	}
	if p != 1178 {
		goto w
	}
x:
	F = 12
	G = d + F
	aj = m.G0
	q = aj - 16
	m.G0 = q
	ak = Fn2868(m, l0, 19700600, q+F)
	a = m.M
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
y:
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 1 {
		b = 0
		goto e
	}
	if r&1 != 0 {
		goto z
	}
	b = r
e:
	m.G0 = q + 16
	if b != 0 {
		goto A
	}
	al = m.G0
	t = al - 16
	m.G0 = t
	am = Fn2868(m, l0, 19700568, t+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if j == 1 {
		goto k
	}
	if j&1 == 0 {
		goto B
	}
	u = j & -2
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		e = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
	e = u
l:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		v = e
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		v = e
		goto f
	}
	Fn2323(m, e)
	a = m.M
	v = e
f:
	m.G0 = t + 16
	n = base.B2i32(v != 0)
	goto b
A:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
	ap = m.G0
	w = ap - 16
	m.G0 = w
	aq = Fn2868(m, l0, 19700568, w+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if k == 1 {
		goto m
	}
	if k&1 == 0 {
		goto C
	}
	x = k & -2
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		f = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
	f = x
n:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		l = f
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		l = f
		goto g
	}
	Fn2323(m, f)
	a = m.M
	l = f
g:
	m.G0 = w + 16
	if b == ao {
		goto D
	}
	if l != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ar != 19605664 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = as
	c = 13
	goto a
z:
	s = r & -2
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		b = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	b = s
	goto e
k:
	v = 0
	goto f
B:
	if j != 0 {
		e = j
		goto l
	}
	goto k
m:
	l = 0
	goto g
C:
	if k != 0 {
		f = k
		goto n
	}
	goto m
D:
	E = base.B2i32(l != 0)
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		n = E
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		n = E
		goto b
	}
	Fn2323(m, b)
	a = m.M
	n = E
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto p
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = at
	c = 12
	goto a
s:
	A = z & -2
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		g = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	g = A
	goto c
t:
	V = d + 8
	goto u
h:
	if g != 0 {
		goto E
	}
	c = 10
	goto a
i:
	D = 0
	goto d
v:
	if o != 0 {
		h = o
		goto j
	}
	goto i
E:
	i = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if Z&256 == 0 {
		c = 9
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i+140)))
	if aA == 0 {
		goto F
	}
	if i != 19580204 {
		goto G
	}
	aa = 3
	ab = 4
	aB = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(aB+ab)))
	if ac == 6 {
		goto H
	}
	ad = ab
I:
	if ac == 16 {
		goto J
	}
	ae = ad
K:
	c = ae
	goto a
F:
	aC = *(*int32)(unsafe.Add(a, uint32(i+136)))
	if aC != 0 {
		goto L
	}
	c = 8
	goto a
G:
	if n != 0 {
		goto M
	}
	af = 2
N:
	if i == 19582204 {
		goto O
	}
	ag = 0
P:
	c = ag
	goto a
H:
	ad = aa
	goto I
J:
	ae = aa
	goto K
M:
	af = 12
	goto N
O:
	ag = af
	goto P
L:
	if Z&131072 != 0 {
		c = 1
		goto a
	}
	if i == 19579924 {
		c = 6
		goto a
	}
	if i == 19606084 {
		goto Q
	}
	ah = 5
R:
	c = ah
	goto a
Q:
	ah = 7
	goto R
}
func Fn5601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, d, ap, aq, ar, as, at, au, l, av, n, u, aw, g, v, ax int32
	var ay, az, F, G, h, aA, H, I, aB, J, aC, K, L, aD, N, O int32
	var P, aE, j, Q, R, S, o, p, w, aF, aG, T, e, x, aH, f int32
	var aI, U, aJ, aK, aL, aM, aN, y, q, aO, V, aP, aQ, aR, aS, aT int32
	var z, W, k, X, b, i, A, r, Y, Z, aa, s, ab, ac, ad, ae int32
	var af, aU, B, aV, aW, C, aX, aY, aZ, ag, ah, a0, D, t, ai, aj int32
	var ak, al, am, E, an, c int32
	_, _, _, _, _ = as, aD, aG, aN, aT
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, _consts[92]))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&16 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 19712224
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = Fn4454(m, ar, 17030080, d)
	a = m.M
	c = -1
a:
	m.G0 = d + 32
	return c
m:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(at+8)))
	l = *(*int32)(unsafe.Add(a, uint32(au+3840)))
	if l == 0 {
		av = *(*int32)(unsafe.Add(a, _consts[48]))
		Fn4467(m, av, 16899179)
		a = m.M
		c = -1
		goto a
	}
	n = 19712224
	u = d + 28
	aw = m.G0
	g = aw - 16
	m.G0 = g
	v = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if v == 19614240 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ax&536870912 != 0 {
		goto d
	}
	ay = Fn2866(m, v, 19614240)
	a = m.M
	if ay != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
g:
	m.G0 = g + 16
	if w != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	aF = *(*int32)(unsafe.Add(a, _consts[48]))
	aG = Fn4454(m, aF, 16946412, d+16)
	a = m.M
n:
	T = -1
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if e == 0 {
		c = T
		goto a
	}
	x = 19948368
	aH = m.G0
	f = aH - 32
	m.G0 = f
	aI = Fn2836(m, x)
	a = m.M
	U = Fn1956(m, aI, 19716948)
	a = m.M
	if U != 0 {
		goto o
	}
	aJ = Fn4469(m)
	a = m.M
	if aJ != 0 {
		b = 0
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(f))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aK
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = Fn4454(m, aM, 16834592, f)
	a = m.M
	b = aL
b:
	m.G0 = f + 32
	if b == 0 {
		goto p
	}
	i = 0
q:
	if l0 == i {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+i<<2+16)))
	r = *(*int32)(unsafe.Add(a, uint32(b+i<<2+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b+i<<2+16))) = A
	if r == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa == 0 {
		ae = r
		goto h
	}
c:
	af = i + 1
	if af != 22 {
		i = af
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(aU+3840)))
	if B != 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4467(m, aV, 16899179)
	a = m.M
	t = -1
u:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		c = t
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		c = t
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = t
	goto a
d:
	az = *(*int32)(unsafe.Add(a, _consts[92]))
	if az != 19646544 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, _consts[93]))
	if F != -1 {
		P = F
		goto j
	}
v:
	G = Fn2347(m, n)
	a = m.M
	if G != -1 {
		P = G
		goto j
	}
	h = Fn4477(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(h+4)))
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if aA == H {
		goto w
	}
	Fn4456(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto g
j:
	aE = Fn1934(m, l, n, P, g+12)
	a = m.M
	if aE != -3 {
		goto x
	}
	o = 0
	p = -1
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	w = p
	goto g
w:
	I = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if I != 19614240 {
		goto y
	}
	K = 17017318
	L = H
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	aD = Fn4454(m, L, K, g)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
	goto e
y:
	aB = Fn2866(m, I, 19614240)
	a = m.M
	if aB != 0 {
		goto A
	}
	J = 17017359
B:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J
	L = aC
	goto z
A:
	J = 17017318
	goto B
x:
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j == 0 {
		Q = 0
		o = Q
		p = Q
		goto f
	}
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		o = j
		p = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	o = j
	p = R
	goto f
p:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		c = T
		goto a
	}
	E = -1
	an = am + E
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		c = E
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = E
	goto a
o:
	y = 0
	q = Fn1792(m, U)
	a = m.M
	if q < y {
		b = y
		goto b
	}
	aO = Fn2836(m, x)
	a = m.M
	V = Fn1956(m, aO, 19716980)
	a = m.M
	if V != 0 {
		goto C
	}
	aP = Fn4469(m)
	a = m.M
	if aP != 0 {
		b = y
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = Fn4454(m, aS, 16834592, f+16)
	a = m.M
	b = aR
	goto b
C:
	z = 0
	W = Fn1792(m, V)
	a = m.M
	if W < z {
		b = z
		goto b
	}
	k = Fn4590(m, x, q)
	a = m.M
	if k == 0 {
		b = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = W
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	if q == 0 {
		goto k
	}
	X = q << 2
	if X == 0 {
		goto k
	}
	base.MemoryFill(m, k+16, int32(0), X)
k:
	b = k
	goto b
h:
	Fn2323(m, ae)
	a = m.M
	goto c
r:
	s = *(*int32)(unsafe.Add(a, uint32(b+l0<<2+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b+l0<<2+16))) = l1
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto c
	}
	ae = s
	goto h
t:
	aW = 19712224
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if aX&32 != 0 {
		goto E
	}
	if C == 19614240 {
		goto F
	}
	aY = Fn2866(m, C, 19614240)
	a = m.M
	if aY == 0 {
		goto G
	}
F:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aZ, 16789825)
	a = m.M
	D = -1
l:
	t = D
	goto u
E:
	ag = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = ag + 1
H:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 1
I:
	a0 = Fn1946(m, B, aW, b)
	a = m.M
	D = a0
	goto l
G:
	Fn4503(m, 16937485, 2799)
	a = m.M
	D = -1
	goto l
}
func Fn5801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, l, s, t, u, b, v, w, x, y, z, A, B, g, C int32
	var ad, ae, c, af, h, D, n, ag, E, o, F, G, H, I, J, K int32
	var L, i, N, ah, ai, O, aj, j, P, ak, Q, R, al, S, am, e int32
	var f, T, U, an, V, ao, k, W, ap, X, aq, Y, p, Z, aa, ar int64
	var ab, ac, q int64
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = 1
	if r < d {
		goto d
	}
	l = r
e:
	s = l & 3
	t = l0 + 20
	f = base.I64_extend_i32_s(l1)
	T = base.I64_extend_i32_s(l2)
	if d < 4 {
		A = t
		Z = T
		goto f
	}
	u = l & 2147483644
	b = t
	U = T
g:
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	V = an*f + U
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(V)
	v = b + 4
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	k = 32
	W = ao*f + int64(uint64(V)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(W)
	w = b + 8
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	X = ap*f + int64(uint64(W)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(X)
	x = b + 12
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	Y = aq*f + int64(uint64(X)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(Y)
	p = int64(uint64(Y) >> (uint(k) % 64))
	y = b + 16
	z = u + -4
	if z != 0 {
		u = z
		b = y
		U = p
		goto g
	}
	if s == 0 {
		q = p
		goto h
	}
	A = y
	Z = p
f:
	B = s
	g = A
	aa = Z
i:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	ab = ar*f + aa
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(ab)
	ac = int64(uint64(ab) >> 32)
	C = B + -1
	if C != 0 {
		B = C
		g = g + 4
		aa = ac
		goto i
	}
	q = ac
h:
	if base.B2i32(q == 0) == 0 {
		goto j
	}
	return l0
d:
	l = d
	goto e
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ad <= d {
		goto k
	}
	e = l0
a:
	*(*uint32)(unsafe.Add(a, uint32(e+d<<2+20))) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d + 1
	return e
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = ae + 1
	if 7 < c {
		goto l
	}
	af = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	D = h + c<<2
	n = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	if n == af {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96]))) = ag
	j = n
n:
	P = j + 12
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Q = ak<<2 + 8
	if Q == 0 {
		goto o
	}
	base.MemoryCopy(m, P, l0+12, Q)
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R < 8 {
		goto p
	}
	Fn2582(m, l0)
	a = m.M
	e = j
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N < 8 {
		goto r
	}
	Fn2582(m, l0)
	a = m.M
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = L
	*(*int32)(unsafe.Add(a, uint32(i+4))) = c
	j = i
	goto n
c:
	K = Fn2579(m, I&-8)
	a = m.M
	if K == 0 {
		goto q
	}
	L = J
	i = K
	goto b
l:
	I = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(24)))
	J = int32(1) << (uint(c) % 32)
	goto c
m:
	E = int32(1) << (uint(c) % 32)
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	F = 3
	G = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(24)))
	H = int32(uint32(G) >> (uint(F) % 32))
	if 288 < uint32((o-h+-6224)>>(uint(F)%32)+H) {
		I = G
		J = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97]))) = o + H<<3
	L = E
	i = o
	goto b
r:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	O = ai + N<<2
	aj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[96]))) = l0
	return ah
p:
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	S = al + R<<2
	am = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[96]))) = l0
	e = j
	goto a
}
func Fn5873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, n, c, V, o, W, X, Y, Z, p, f, h, t, u, q, i int32
	var r, v, w, g, x, y, z, A, B, b, C, aa, ab, ac, ad, ae int32
	var af, d, ag, ah, D, E, ai, aj, k, F, G, j, ak, al, H, I int32
	var J, K, am, an, ao, ap, l, L, N, O, P, Q, R, aq, ar, as int32
	var s, S, T, e int32
	_, _, _ = ac, ah, al
	U = m.G0
	n = 16
	c = U - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	V = m.G0
	o = V - n
	m.G0 = o
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	X = Fn5582(m, W, 16899144, 16783728, c)
	a = m.M
	m.G0 = o + n
	if -1 < X {
		goto m
	}
	Y = Fn5392(m, c+12)
	a = m.M
	if Y == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Z
a:
	m.G0 = c + 16
	return e
n:
	s = 0
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		e = s
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		e = s
		goto a
	}
	Fn2323(m, l)
	a = m.M
	e = s
	goto a
c:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, as, 1)
	a = m.M
	e = 1
	goto a
m:
	p = 0
	f = Fn3310(m, 16779563)
	a = m.M
	if f == p {
		b = p
		goto b
	}
	h = Fn3310(m, 16864137)
	a = m.M
	if h != 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		b = p
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	q = 0
	if u == q {
		B = q
		goto e
	}
	b = q
b:
	if b != 0 {
		goto p
	}
	C = 1
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[89]))
	ac = Fn9501(m, 17034217, 43, C, ab)
	a = m.M
	ad = Fn5392(m, c+12)
	a = m.M
	if ad == aa {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = ae
	goto a
p:
	d = Fn3305(m, l0, -1)
	a = m.M
	if d != 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, _consts[89]))
	ah = Fn9501(m, 17034915, 41, 1, ag)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	ai = Fn5392(m, c+12)
	a = m.M
	if ai == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = aj
	goto a
e:
	Fn2323(m, f)
	a = m.M
	b = B
	goto b
o:
	i = Fn4799(m, f)
	a = m.M
	if i != 0 {
		goto s
	}
	g = 0
d:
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
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = g
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = g
		goto b
	}
	B = g
	goto e
s:
	r = Fn2349(m, i, h)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		g = r
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		g = r
		goto d
	}
	Fn2323(m, i)
	a = m.M
	g = r
	goto d
q:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, af, 1)
	a = m.M
	e = C
	goto a
r:
	if l1 != 0 {
		goto t
	}
	k = 19571624
u:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
v:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
w:
	j = Fn2800(m, d, k)
	a = m.M
	if j != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, _consts[89]))
	al = Fn9501(m, 17034261, 57, 1, ak)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	am = Fn5392(m, c+12)
	a = m.M
	if am == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = an
	goto a
x:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn900(m, ap, b, j, ao)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto l
	}
	Fn2323(m, j)
	a = m.M
l:
	if l != 0 {
		goto n
	}
	aq = Fn5392(m, c+12)
	a = m.M
	if aq == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = ar
	goto a
t:
	k = 19571608
	goto u
}
func Fn6111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, aq, F, k, G, h, o, f, H, I, J, c, ar, as, at int32
	var p, au, K, L, N, O, av, z, A, P, aw, q, Q, R, ax, S int32
	var i, T, U, V, ay, W, az, X, aA, aB, Y, r, Z, s, aC, t int32
	var aa, ab, aD, aE, aF, ac, aG, aH, aI, aJ, aK, u, ad, B, C, v int32
	var w, aL, l, D, ae, af, j, E, aM, aN, aO, aP, ag, ah, aQ, aR int32
	var aS, ai, aj, aT, aU, n, x, ak, aV, aW, aX, g, aY, aZ, a0, a1 int32
	var a2, a3, a4, y, al, am, d, an, ao, e int32
	_, _, _ = aK, aR, a3
	ap = m.G0
	b = ap - 48
	m.G0 = b
	if l3 != 0 {
		goto p
	}
	F = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	if l3 != 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if uint32(l2+-2) < 3 {
		h = l1
		goto r
	}
h:
	k = 0
	G = Fn4625(m, l1, l2, k, l3, 19858604, 2, 4, k, k, b+16)
	a = m.M
	if G == k {
		e = k
		goto a
	}
	h = G
r:
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	H = F + l2
	I = H + -2
	if I != 0 {
		goto s
	}
	v = 0
	w = -1
d:
	aL = Fn6110(m, f, o, v, w, 19619644)
	a = m.M
	j = aL
e:
	E = 0
	if j < E {
		e = E
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aM != 19608672 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&2 != 0 {
		goto u
	}
	Fn4503(m, 16937432, 534)
	a = m.M
	ag = -1
v:
	if 0 <= ag {
		goto c
	}
	e = 0
a:
	m.G0 = b + 48
	return e
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = aq
	goto q
w:
	l = Fn903(m, C, o)
	a = m.M
	if l != 0 {
		goto x
	}
	e = 0
	goto a
s:
	J = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if J != 0 {
		goto y
	}
	r = 0
	Z = I
z:
	s = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if s != 0 {
		goto A
	}
	B = -1
B:
	C = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if C != 19619644 {
		goto w
	}
	v = r
	w = B
	goto d
y:
	c = Fn509(m, J)
	a = m.M
	if c == 0 {
		goto C
	}
	if c != 0 {
		goto D
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	S = -1
E:
	i = S
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	if i != -1 {
		goto F
	}
C:
	V = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if W == V {
		X = V
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = az
G:
	if X == 0 {
		goto l
	}
	e = 0
	goto a
H:
	Y = H + -3
	if Y != 0 {
		r = i
		Z = Y
		goto z
	}
	v = i
	w = -1
	goto d
l:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aB, 16884948)
	a = m.M
	e = aA
	goto a
F:
	if -1 < i {
		goto H
	}
	goto l
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&1 == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, at, 16928100)
		a = m.M
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(p)) {
		au = *(*int32)(unsafe.Add(a, uint32(c+12)))
		i = au * (1 - p&3)
		goto j
	}
	K = 3
	L = int32(uint32(p) >> (uint(K) % 32))
	N = p & K
	O = L<<2 + c
	av = *(*int32)(unsafe.Add(a, uint32(O+8)))
	z = av
	A = O + 4
	P = L + -1
I:
	if 3 < uint32(z) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	q = aw | z<<30
	Q = P + -1
	if 0 < Q {
		z = q
		A = A + -4
		P = Q
		goto I
	}
	if q < 0 {
		goto J
	}
	i = q * (1 - N)
	goto j
f:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ax, 16800745)
	a = m.M
	goto i
J:
	if uint32(N) < 2 {
		goto f
	}
	R = -2147483648
	if q == R {
		S = R
		goto E
	}
	goto f
A:
	aC = m.G0
	t = aC - 16
	m.G0 = t
	if s == 19619644 {
		u = 1
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	if ab == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ab+132)))
	if aD == 0 {
		goto m
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = Fn507(m, s, aF)
	a = m.M
	if ac != -1 {
		goto K
	}
	aG = Fn4469(m)
	a = m.M
	if aG != 0 {
		u = aE
		goto g
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ac
	u = 1
g:
	m.G0 = t + 16
	if u == 0 {
		e = 0
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == 1 {
		v = r
		w = ad
		goto d
	}
	B = ad
	goto B
m:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = Fn4454(m, aJ, 17024217, t)
	a = m.M
	u = aI
	goto g
x:
	D = Fn6110(m, f, l, r, B, C)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		j = D
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		j = D
		goto e
	}
	Fn2323(m, l)
	a = m.M
	j = D
	goto e
c:
	e = 19619644
	goto a
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ah == 19619052 {
		goto n
	}
	aQ = Fn2866(m, ah, 19619052)
	a = m.M
	if aQ != 0 {
		goto n
	}
	aR = Fn4492(m)
	a = m.M
	ai = 0
L:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aT = 0
	aU = m.G0
	n = aU - 16
	m.G0 = n
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if f == aT {
		goto M
	}
	if aj != 0 {
		goto N
	}
M:
	ak = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if ak == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if aV == 0 {
		goto o
	}
	d = 0
b:
	m.G0 = n + 16
	if d == 0 {
		e = E
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
u:
	aP = Fn1699(m, f, j, o)
	a = m.M
	ag = aP
	goto v
n:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = aS
	goto L
N:
	g = Fn2349(m, f, aj)
	a = m.M
	if g != 0 {
		goto O
	}
	d = 0
	goto b
o:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, x, aX, 16896653)
	a = m.M
	d = aW
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	aY = Fn2373(m, g)
	a = m.M
	if aY != 0 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = Fn4459(m, x, a2, 16904163, n)
	a = m.M
	y = a1
Q:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		d = y
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		d = y
		goto b
	}
	Fn2323(m, g)
	a = m.M
	d = y
	goto b
P:
	a4 = Fn910(m, x, g, 16963162, b)
	a = m.M
	y = a4
	goto Q
}
func Fn6114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, aq, F, k, G, h, o, f, H, I, J, c, ar, as, at int32
	var p, au, K, L, N, O, av, z, A, P, aw, q, Q, R, ax, S int32
	var i, T, U, V, ay, W, az, X, aA, aB, Y, r, Z, s, aC, t int32
	var aa, ab, aD, aE, aF, ac, aG, aH, aI, aJ, aK, u, ad, B, C, v int32
	var w, aL, l, D, ae, af, j, E, aM, aN, aO, aP, ag, ah, aQ, aR int32
	var aS, ai, aj, aT, aU, n, x, ak, aV, aW, aX, g, aY, aZ, a0, a1 int32
	var a2, a3, a4, y, al, am, d, an, ao, e int32
	_, _, _ = aK, aR, a3
	ap = m.G0
	b = ap - 48
	m.G0 = b
	if l3 != 0 {
		goto p
	}
	F = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	if l3 != 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if uint32(l2+-2) < 3 {
		h = l1
		goto r
	}
h:
	k = 0
	G = Fn4625(m, l1, l2, k, l3, 19858780, 2, 4, k, k, b+16)
	a = m.M
	if G == k {
		e = k
		goto a
	}
	h = G
r:
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	H = F + l2
	I = H + -2
	if I != 0 {
		goto s
	}
	v = 0
	w = -1
d:
	aL = Fn6113(m, f, o, v, w, 19619644)
	a = m.M
	j = aL
e:
	E = 0
	if j < E {
		e = E
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aM != 19608672 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&2 != 0 {
		goto u
	}
	Fn4503(m, 16937432, 534)
	a = m.M
	ag = -1
v:
	if 0 <= ag {
		goto c
	}
	e = 0
a:
	m.G0 = b + 48
	return e
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = aq
	goto q
w:
	l = Fn903(m, C, o)
	a = m.M
	if l != 0 {
		goto x
	}
	e = 0
	goto a
s:
	J = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if J != 0 {
		goto y
	}
	r = 0
	Z = I
z:
	s = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if s != 0 {
		goto A
	}
	B = -1
B:
	C = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if C != 19619644 {
		goto w
	}
	v = r
	w = B
	goto d
y:
	c = Fn509(m, J)
	a = m.M
	if c == 0 {
		goto C
	}
	if c != 0 {
		goto D
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	S = -1
E:
	i = S
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	if i != -1 {
		goto F
	}
C:
	V = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if W == V {
		X = V
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = az
G:
	if X == 0 {
		goto l
	}
	e = 0
	goto a
H:
	Y = H + -3
	if Y != 0 {
		r = i
		Z = Y
		goto z
	}
	v = i
	w = -1
	goto d
l:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aB, 16884948)
	a = m.M
	e = aA
	goto a
F:
	if -1 < i {
		goto H
	}
	goto l
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&1 == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, at, 16928100)
		a = m.M
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(p)) {
		au = *(*int32)(unsafe.Add(a, uint32(c+12)))
		i = au * (1 - p&3)
		goto j
	}
	K = 3
	L = int32(uint32(p) >> (uint(K) % 32))
	N = p & K
	O = L<<2 + c
	av = *(*int32)(unsafe.Add(a, uint32(O+8)))
	z = av
	A = O + 4
	P = L + -1
I:
	if 3 < uint32(z) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	q = aw | z<<30
	Q = P + -1
	if 0 < Q {
		z = q
		A = A + -4
		P = Q
		goto I
	}
	if q < 0 {
		goto J
	}
	i = q * (1 - N)
	goto j
f:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ax, 16800745)
	a = m.M
	goto i
J:
	if uint32(N) < 2 {
		goto f
	}
	R = -2147483648
	if q == R {
		S = R
		goto E
	}
	goto f
A:
	aC = m.G0
	t = aC - 16
	m.G0 = t
	if s == 19619644 {
		u = 1
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	if ab == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ab+132)))
	if aD == 0 {
		goto m
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = Fn507(m, s, aF)
	a = m.M
	if ac != -1 {
		goto K
	}
	aG = Fn4469(m)
	a = m.M
	if aG != 0 {
		u = aE
		goto g
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ac
	u = 1
g:
	m.G0 = t + 16
	if u == 0 {
		e = 0
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == 1 {
		v = r
		w = ad
		goto d
	}
	B = ad
	goto B
m:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = Fn4454(m, aJ, 17024217, t)
	a = m.M
	u = aI
	goto g
x:
	D = Fn6113(m, f, l, r, B, C)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		j = D
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		j = D
		goto e
	}
	Fn2323(m, l)
	a = m.M
	j = D
	goto e
c:
	e = 19619644
	goto a
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ah == 19619052 {
		goto n
	}
	aQ = Fn2866(m, ah, 19619052)
	a = m.M
	if aQ != 0 {
		goto n
	}
	aR = Fn4492(m)
	a = m.M
	ai = 0
L:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aT = 0
	aU = m.G0
	n = aU - 16
	m.G0 = n
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if f == aT {
		goto M
	}
	if aj != 0 {
		goto N
	}
M:
	ak = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if ak == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if aV == 0 {
		goto o
	}
	d = 0
b:
	m.G0 = n + 16
	if d == 0 {
		e = E
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
u:
	aP = Fn1699(m, f, j, o)
	a = m.M
	ag = aP
	goto v
n:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = aS
	goto L
N:
	g = Fn2349(m, f, aj)
	a = m.M
	if g != 0 {
		goto O
	}
	d = 0
	goto b
o:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, x, aX, 16896653)
	a = m.M
	d = aW
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	aY = Fn2373(m, g)
	a = m.M
	if aY != 0 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = Fn4459(m, x, a2, 16904163, n)
	a = m.M
	y = a1
Q:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		d = y
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		d = y
		goto b
	}
	Fn2323(m, g)
	a = m.M
	d = y
	goto b
P:
	a4 = Fn910(m, x, g, 16963162, b)
	a = m.M
	y = a4
	goto Q
}
func Fn6575(m *base.Module, l0 float64) float64 {
	b := m.M
	var ak, a, q, x, y, d, al, am, an, ao, ap, aq, i, z, c, A float64
	var B, C, D, E, e, ar, as, at, au, av, aw, j, ax, ay, az, F float64
	var G, H, aA, aB, k, r, aC, aD, aE, aF, aG, I, aH, J, f, K float64
	var L, N, O, P, Q, aI, R, S, T, U, V, aJ, aK, aL, W, X float64
	var Y, aM, aN, l, s, aO, aP, aQ, aR, aS, Z, aT, aa, g, ab, ac float64
	var aU, ad, h, p float64
	var t, u, aV, ae, v, w, aW, af int64
	var n, ag, aX, ah, o, ai, aY, aj int32
	_, _ = aX, aY
	if uint64(base.I64_reinterpret_f64(l0)<<1) < 18437736874454810624 {
		goto h
	}
	if base.F64_le(l0, float64(0)) == 0 {
		p = l0
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 18
	return math.Float64frombits(uint64(0x7ff8000000000000))
c:
	return p
h:
	if base.F64_ne(l0, float64(0)) == 0 {
		*(*int32)(unsafe.Add(b, _consts[4])) = 18
		return base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), l0)
	}
	if base.F64_ne(base.F64_trunc(l0), l0) != 0 {
		goto g
	}
	if base.F64_lt(l0, float64(0)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 18
	return math.Float64frombits(uint64(0x7ff8000000000000))
g:
	a = base.F64_abs(l0)
	if base.F64_lt(a, float64(1e-20)) == 0 {
		goto j
	}
	q = base.F64_div(float64(1), l0)
	if base.F64_ne(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		p = q
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 68
	return q
i:
	if base.F64_le(l0, float64(23)) == 0 {
		goto g
	}
	ak = *(*float64)(unsafe.Add(b, uint32(base.I32_trunc_sat_f64_s(l0)<<3)+uint32(_consts[108])))
	return ak
j:
	if base.F64_gt(a, float64(200)) == 0 {
		goto k
	}
	if base.F64_lt(l0, float64(0)) == 0 {
		goto l
	}
	x = base.F64_abs(l0)
	y = base.F64_trunc(base.F64_mul(x, float64(0.5)))
	d = base.F64_sub(x, base.F64_add(y, y))
	al = Fn9449(m, base.F64_add(d, d))
	b = m.M
	switch base.I32_trunc_sat_f64_s(al) {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	}
	am = Fn9451(m, base.F64_mul(d, float64(3.141592653589793)))
	b = m.M
	i = am
d:
	return base.F64_div(float64(0), base.F64_mul(base.F64_copysign(float64(1), l0), i))
k:
	z = float64(5.52468004077673)
	c = base.F64_add(a, z)
	A = float64(-5.52468004077673)
	if base.F64_gt(a, z) != 0 {
		goto q
	}
	B = base.F64_sub(base.F64_add(c, A), a)
r:
	C = base.F64_div(base.F64_mul(B, float64(6.02468004077673)), c)
	if base.F64_lt(l0, float64(0)) == 0 {
		goto s
	}
	D = base.F64_abs(a)
	E = base.F64_trunc(base.F64_mul(D, float64(0.5)))
	e = base.F64_sub(D, base.F64_add(E, E))
	ar = Fn9449(m, base.F64_add(e, e))
	b = m.M
	switch base.I32_trunc_sat_f64_s(ar) {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	}
	as = Fn9451(m, base.F64_mul(e, float64(3.141592653589793)))
	b = m.M
	j = as
e:
	t = base.I64_reinterpret_f64(c)
	n = base.I32_wrap_i64(int64(uint64(t)>>52)) & 2047
	if 63 <= uint32(n+-969) {
		goto x
	}
	ag = n
y:
	aX = 0
	az = *(*float64)(unsafe.Add(b, _consts[98]))
	F = *(*float64)(unsafe.Add(b, _consts[99]))
	G = base.F64_add(base.F64_mul(c, az), F)
	H = base.F64_sub(G, F)
	aA = *(*float64)(unsafe.Add(b, _consts[100]))
	aB = *(*float64)(unsafe.Add(b, _consts[101]))
	k = base.F64_add(base.F64_mul(H, aA), base.F64_add(base.F64_mul(H, aB), c))
	r = base.F64_mul(k, k)
	aC = *(*float64)(unsafe.Add(b, _consts[102]))
	aD = *(*float64)(unsafe.Add(b, _consts[103]))
	aE = *(*float64)(unsafe.Add(b, _consts[104]))
	aF = *(*float64)(unsafe.Add(b, _consts[105]))
	u = base.I64_reinterpret_f64(G)
	ah = base.I32_wrap_i64(u) << 4 & 2032
	aG = *(*float64)(unsafe.Add(b, uint32(ah)+uint32(_consts[106])))
	I = base.F64_add(base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(k, aC), aD)), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(k, aE), aF)), base.F64_add(aG, k)))
	aV = *(*int64)(unsafe.Add(b, uint32(ah)+uint32(_consts[107])))
	ae = aV + u<<45
	if ag != 0 {
		goto z
	}
	aH = Fn9429(m, I, ae, u)
	b = m.M
	f = aH
a:
	if base.F64_lt(a, float64(5)) != 0 {
		goto A
	}
	K = base.F64_div(float64(0), a)
	O = base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(K, float64(2.353137688041076e+10)), a), float64(4.29198036426491e+10)), a), float64(3.571195923735567e+10)), a), float64(1.792103442603721e+10)), a), float64(6.039542586352028e+09)), a), float64(1.4397204073117216e+09)), a), float64(2.4887455786205417e+08)), a), float64(3.1426415585400194e+07)), a), float64(2.8763706289353725e+06)), a), float64(186056.26539522348)), a), float64(8071.672002365816)), a), float64(210.82427775157936)), a), float64(2.5066282746310002)), base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(K, a), float64(3.99168e+07)), a), float64(1.2054384e+08)), a), float64(1.50917976e+08)), a), float64(1.05258076e+08)), a), float64(4.599573e+07)), a), float64(1.3339535e+07)), a), float64(2.637558e+06)), a), float64(357423)), a), float64(32670)), a), float64(1925)), a), float64(66)), a), float64(1)))
B:
	P = base.F64_div(base.F64_mul(f, base.F64_div(base.F64_div(float64(-3.141592653589793), base.F64_mul(base.F64_copysign(float64(1), a), j)), a)), O)
	Q = base.F64_sub(P, base.F64_mul(C, P))
	if base.F64_lt(a, float64(140)) == 0 {
		goto C
	}
	aI = Fn9446(m, c, base.F64_add(a, float64(-0.5)))
	b = m.M
	h = base.F64_div(Q, aI)
f:
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		p = h
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 68
	p = h
	goto c
l:
	*(*int32)(unsafe.Add(b, _consts[4])) = 68
	return math.Float64frombits(uint64(0x7ff0000000000000))
p:
	aq = Fn9451(m, base.F64_mul(base.F64_add(d, float64(-2)), float64(3.141592653589793)))
	b = m.M
	i = aq
	goto d
o:
	ap = Fn9419(m, base.F64_mul(base.F64_add(d, float64(-1.5)), float64(3.141592653589793)))
	b = m.M
	i = base.F64_neg(ap)
	goto d
n:
	ao = Fn9451(m, base.F64_mul(base.F64_sub(float64(1), d), float64(3.141592653589793)))
	b = m.M
	i = ao
	goto d
m:
	an = Fn9419(m, base.F64_mul(base.F64_add(d, float64(-0.5)), float64(3.141592653589793)))
	b = m.M
	i = an
	goto d
q:
	B = base.F64_add(base.F64_sub(c, a), A)
	goto r
s:
	if base.F64_lt(a, float64(5)) != 0 {
		goto D
	}
	S = base.F64_div(float64(0), a)
	V = base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(S, float64(2.353137688041076e+10)), a), float64(4.29198036426491e+10)), a), float64(3.571195923735567e+10)), a), float64(1.792103442603721e+10)), a), float64(6.039542586352028e+09)), a), float64(1.4397204073117216e+09)), a), float64(2.4887455786205417e+08)), a), float64(3.1426415585400194e+07)), a), float64(2.8763706289353725e+06)), a), float64(186056.26539522348)), a), float64(8071.672002365816)), a), float64(210.82427775157936)), a), float64(2.5066282746310002)), base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(S, a), float64(3.99168e+07)), a), float64(1.2054384e+08)), a), float64(1.50917976e+08)), a), float64(1.05258076e+08)), a), float64(4.599573e+07)), a), float64(1.3339535e+07)), a), float64(2.637558e+06)), a), float64(357423)), a), float64(32670)), a), float64(1925)), a), float64(66)), a), float64(1)))
E:
	v = base.I64_reinterpret_f64(c)
	o = base.I32_wrap_i64(int64(uint64(v)>>52)) & 2047
	if 63 <= uint32(o+-969) {
		goto F
	}
	ai = o
G:
	aY = 0
	aL = *(*float64)(unsafe.Add(b, _consts[98]))
	W = *(*float64)(unsafe.Add(b, _consts[99]))
	X = base.F64_add(base.F64_mul(c, aL), W)
	Y = base.F64_sub(X, W)
	aM = *(*float64)(unsafe.Add(b, _consts[100]))
	aN = *(*float64)(unsafe.Add(b, _consts[101]))
	l = base.F64_add(base.F64_mul(Y, aM), base.F64_add(base.F64_mul(Y, aN), c))
	s = base.F64_mul(l, l)
	aO = *(*float64)(unsafe.Add(b, _consts[102]))
	aP = *(*float64)(unsafe.Add(b, _consts[103]))
	aQ = *(*float64)(unsafe.Add(b, _consts[104]))
	aR = *(*float64)(unsafe.Add(b, _consts[105]))
	w = base.I64_reinterpret_f64(X)
	aj = base.I32_wrap_i64(w) << 4 & 2032
	aS = *(*float64)(unsafe.Add(b, uint32(aj)+uint32(_consts[106])))
	Z = base.F64_add(base.F64_mul(base.F64_mul(s, s), base.F64_add(base.F64_mul(l, aO), aP)), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(l, aQ), aR)), base.F64_add(aS, l)))
	aW = *(*int64)(unsafe.Add(b, uint32(aj)+uint32(_consts[107])))
	af = aW + w<<45
	if ai != 0 {
		goto H
	}
	aT = Fn9429(m, Z, af, w)
	b = m.M
	g = aT
b:
	ab = base.F64_div(V, g)
	ac = base.F64_add(base.F64_mul(C, ab), ab)
	if base.F64_lt(a, float64(140)) == 0 {
		goto I
	}
	aU = Fn9446(m, c, base.F64_add(a, float64(-0.5)))
	b = m.M
	h = base.F64_mul(aU, ac)
	goto f
w:
	aw = Fn9451(m, base.F64_mul(base.F64_add(e, float64(-2)), float64(3.141592653589793)))
	b = m.M
	j = aw
	goto e
v:
	av = Fn9419(m, base.F64_mul(base.F64_add(e, float64(-1.5)), float64(3.141592653589793)))
	b = m.M
	j = base.F64_neg(av)
	goto e
u:
	au = Fn9451(m, base.F64_mul(base.F64_sub(float64(1), e), float64(3.141592653589793)))
	b = m.M
	j = au
	goto e
t:
	at = Fn9419(m, base.F64_mul(base.F64_add(e, float64(-0.5)), float64(3.141592653589793)))
	b = m.M
	j = at
	goto e
x:
	if !(969 <= uint32(n)) {
		f = float64(1)
		goto a
	}
	if uint32(n) < 1033 {
		ag = 0
		goto y
	}
	if t == -4503599627370496 {
		f = float64(0)
		goto a
	}
	if n == 2047 {
		f = base.F64_add(c, float64(1))
		goto a
	}
	if !(-1 < t) {
		ax = Fn9426(m, 0)
		b = m.M
		f = ax
		goto a
	}
	ay = Fn9427(m, 0)
	b = m.M
	f = ay
	goto a
z:
	J = base.F64_reinterpret_i64(ae)
	f = base.F64_add(base.F64_mul(J, I), J)
	goto a
A:
	L = float64(0)
	N = base.F64_mul(a, L)
	O = base.F64_div(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(N, float64(2.5066282746310002)), a), float64(210.82427775157936)), a), float64(8071.672002365816)), a), float64(186056.26539522348)), a), float64(2.8763706289353725e+06)), a), float64(3.1426415585400194e+07)), a), float64(2.4887455786205417e+08)), a), float64(1.4397204073117216e+09)), a), float64(6.039542586352028e+09)), a), float64(1.792103442603721e+10)), a), float64(3.571195923735567e+10)), a), float64(4.29198036426491e+10)), a), float64(2.353137688041076e+10)), base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(N, float64(1)), a), float64(66)), a), float64(1925)), a), float64(32670)), a), float64(357423)), a), float64(2.637558e+06)), a), float64(1.3339535e+07)), a), float64(4.599573e+07)), a), float64(1.05258076e+08)), a), float64(1.50917976e+08)), a), float64(1.2054384e+08)), a), float64(3.99168e+07)), a), L))
	goto B
C:
	R = Fn9446(m, c, base.F64_add(base.F64_mul(a, float64(0.5)), float64(-0.25)))
	b = m.M
	h = base.F64_div(base.F64_div(Q, R), R)
	goto f
D:
	T = float64(0)
	U = base.F64_mul(a, T)
	V = base.F64_div(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(U, float64(2.5066282746310002)), a), float64(210.82427775157936)), a), float64(8071.672002365816)), a), float64(186056.26539522348)), a), float64(2.8763706289353725e+06)), a), float64(3.1426415585400194e+07)), a), float64(2.4887455786205417e+08)), a), float64(1.4397204073117216e+09)), a), float64(6.039542586352028e+09)), a), float64(1.792103442603721e+10)), a), float64(3.571195923735567e+10)), a), float64(4.29198036426491e+10)), a), float64(2.353137688041076e+10)), base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(U, float64(1)), a), float64(66)), a), float64(1925)), a), float64(32670)), a), float64(357423)), a), float64(2.637558e+06)), a), float64(1.3339535e+07)), a), float64(4.599573e+07)), a), float64(1.05258076e+08)), a), float64(1.50917976e+08)), a), float64(1.2054384e+08)), a), float64(3.99168e+07)), a), T))
	goto E
F:
	if !(969 <= uint32(o)) {
		g = float64(1)
		goto b
	}
	if uint32(o) < 1033 {
		ai = 0
		goto G
	}
	if v == -4503599627370496 {
		g = float64(0)
		goto b
	}
	if o == 2047 {
		g = base.F64_add(c, float64(1))
		goto b
	}
	if !(-1 < v) {
		aJ = Fn9426(m, 0)
		b = m.M
		g = aJ
		goto b
	}
	aK = Fn9427(m, 0)
	b = m.M
	g = aK
	goto b
H:
	aa = base.F64_reinterpret_i64(af)
	g = base.F64_add(base.F64_mul(aa, Z), aa)
	goto b
I:
	ad = Fn9446(m, c, base.F64_add(base.F64_mul(l0, float64(0.5)), float64(-0.25)))
	b = m.M
	h = base.F64_mul(ad, base.F64_mul(ad, ac))
	goto f
}
func Fn6613(m *base.Module, l0 float64) float64 {
	var a, b, c float64
	if base.F64_lt(l0, float64(5)) != 0 {
		b = float64(0)
		c = base.F64_mul(l0, b)
		return base.F64_div(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(c, float64(2.5066282746310002)), l0), float64(210.82427775157936)), l0), float64(8071.672002365816)), l0), float64(186056.26539522348)), l0), float64(2.8763706289353725e+06)), l0), float64(3.1426415585400194e+07)), l0), float64(2.4887455786205417e+08)), l0), float64(1.4397204073117216e+09)), l0), float64(6.039542586352028e+09)), l0), float64(1.792103442603721e+10)), l0), float64(3.571195923735567e+10)), l0), float64(4.29198036426491e+10)), l0), float64(2.353137688041076e+10)), base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(c, float64(1)), l0), float64(66)), l0), float64(1925)), l0), float64(32670)), l0), float64(357423)), l0), float64(2.637558e+06)), l0), float64(1.3339535e+07)), l0), float64(4.599573e+07)), l0), float64(1.05258076e+08)), l0), float64(1.50917976e+08)), l0), float64(1.2054384e+08)), l0), float64(3.99168e+07)), l0), b))
	}
	a = base.F64_div(float64(0), l0)
	return base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(a, float64(2.353137688041076e+10)), l0), float64(4.29198036426491e+10)), l0), float64(3.571195923735567e+10)), l0), float64(1.792103442603721e+10)), l0), float64(6.039542586352028e+09)), l0), float64(1.4397204073117216e+09)), l0), float64(2.4887455786205417e+08)), l0), float64(3.1426415585400194e+07)), l0), float64(2.8763706289353725e+06)), l0), float64(186056.26539522348)), l0), float64(8071.672002365816)), l0), float64(210.82427775157936)), l0), float64(2.5066282746310002)), base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(a, l0), float64(3.99168e+07)), l0), float64(1.2054384e+08)), l0), float64(1.50917976e+08)), l0), float64(1.05258076e+08)), l0), float64(4.599573e+07)), l0), float64(1.3339535e+07)), l0), float64(2.637558e+06)), l0), float64(357423)), l0), float64(32670)), l0), float64(1925)), l0), float64(66)), l0), float64(1)))
}
func Fn6673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, as, b, at, H, au, av, I, J, aw, K, ax, L, h, w, ay int32
	var N, O, l, P, Q, n, R, S, T, e, x, c, y, z, az, aA int32
	var U, V, W, X, A, o, aB, aC, Y, p, aD, Z, aa, aE, ab, ac int32
	var B, aF, aG, C, ad, ae, af, D, q, aH, aI, ag, r, aJ, ah, ai int32
	var aK, aj, ak, al, d, E, aL, am, aM, an, aN, s, t, aO, aP, i int32
	var aQ, ao, u, ap, f, aR, aq, F, G, ar, j, g, aS int32
	var k int64
	_, _ = aQ, aR
	v = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if uint32(l2+-1) < 2 {
		goto g
	}
	at = Fn4626(m, 16982566, l2, 1, 2)
	a = m.M
	if at == 0 {
		g = v
		goto a
	}
g:
	H = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = Fn524(m, au, b+16, H)
	a = m.M
	if av != 0 {
		g = H
		goto a
	}
	if l2 < 2 {
		goto e
	}
	I = 0
	J = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = Fn1806(m, aw, b+12, J, 23)
	a = m.M
	if K < I {
		g = I
		goto a
	}
	if uint32(K) < 5 {
		goto e
	}
	ax = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	h = Fn3310(m, 16906712)
	a = m.M
	if h != 0 {
		goto h
	}
	T = -1
i:
	if T < 0 {
		g = ax
		goto a
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 5121 {
		goto j
	}
	y = x ^ -1
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, z)
	a = m.M
	if c&1 == 0 {
		U = c
		V = y
		W = e
		goto k
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aA = *(*int32)(unsafe.Add(a, uint32((az^y)&255<<2)+uint32(_consts[109])))
	U = c + -1
	V = aA ^ int32(uint32(y)>>8)
	W = e + 1
k:
	X = U + 2
	A = V
	o = W
l:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Y = 255
	p = 2
	aD = *(*int32)(unsafe.Add(a, uint32((aC^A)&Y<<(uint(p)%32))+uint32(_consts[109])))
	Z = 8
	aa = aD ^ int32(uint32(A)>>(uint(Z)%32))
	aE = *(*int32)(unsafe.Add(a, uint32((aB^aa)&Y<<(uint(p)%32))+uint32(_consts[109])))
	ab = aE ^ int32(uint32(aa)>>(uint(Z)%32))
	ac = X + -2
	if p < ac {
		X = ac
		A = ab
		o = o + p
		goto l
	}
	if z != 0 {
		goto m
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aS == 0 {
		goto n
	}
	Fn519(m, b+16)
	a = m.M
n:
	m.G0 = b + 64
	return g
h:
	w = 0
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	if L != 0 {
		goto o
	}
	N = ay
p:
	O = 0
	l = Fn3700(m, h, N, 1, O, O)
	a = m.M
	if l != 0 {
		goto q
	}
	n = -1
c:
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
	T = n
	goto i
q:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		n = w
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		n = w
		goto c
	}
	Fn2323(m, l)
	a = m.M
	n = w
	goto c
o:
	N = L
	goto p
d:
	if d != -1 {
		goto r
	}
	E = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if am == E {
		an = E
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = aM
s:
	if an != 0 {
		g = E
		goto a
	}
r:
	if 1024 < uint32(d) {
		goto t
	}
	j = d<<4 + 19674560
b:
	g = j
	goto a
j:
	if c < 1 {
		d = x
		goto d
	}
	B = x ^ -1
	if c&1 != 0 {
		goto u
	}
	C = B
	ad = e
	ae = c
v:
	if c == 1 {
		al = C
		goto w
	}
	af = ae + 2
	D = C
	q = ad
x:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ag = 255
	r = 2
	aJ = *(*int32)(unsafe.Add(a, uint32((aI^D)&ag<<(uint(r)%32))+uint32(_consts[109])))
	ah = 8
	ai = aJ ^ int32(uint32(D)>>(uint(ah)%32))
	aK = *(*int32)(unsafe.Add(a, uint32((aH^ai)&ag<<(uint(r)%32))+uint32(_consts[109])))
	aj = aK ^ int32(uint32(ai)>>(uint(ah)%32))
	ak = af + -2
	if r < ak {
		af = ak
		D = aj
		q = q + r
		goto x
	}
	al = aj
w:
	d = al ^ -1
	goto d
y:
	d = ab ^ -1
	goto d
m:
	Fn5299(m, z)
	a = m.M
	goto y
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aG = *(*int32)(unsafe.Add(a, uint32((aF^B)&255<<2)+uint32(_consts[109])))
	C = aG ^ int32(uint32(B)>>8)
	ad = e + 1
	ae = c + -1
	goto v
t:
	if 1073741823 < uint32(d) {
		goto z
	}
	aN = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	if t == aN {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31]))) = aP + -1
	Fn2386(m, t)
	a = m.M
	u = t
B:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = d
	ap = 8
	*(*int32)(unsafe.Add(a, uint32(u+ap))) = ap
	j = u
	goto b
z:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto C
	}
	aR = Fn4493(m)
	a = m.M
	j = 0
	goto b
A:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		aQ = Fn4493(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = ao + 1
D:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	u = i
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	aq = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < aq {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = aq + 1
E:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	F = d
	G = f + 12
F:
	*(*int32)(unsafe.Add(a, uint32(G))) = F & 1073741823
	ar = int32(uint32(F) >> 30)
	if ar != 0 {
		F = ar
		G = G + 4
		goto F
	}
	j = f
	goto b
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, h, s, t, u, o, I, J, K, L, N, v, O, w, P int32
	var Q, x, R, S, T, U, V, p, d, q, y, W, X, Y, Z, aa int32
	var k, ab, z, A, i, f, ac, B, e, r, C, ad, ae, af, ag, D int32
	var l, ah, E, F, j, g, ai, G, n, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, c int32
	_, _, _, _, _, _, _, _ = W, ab, ac, ad, ah, ai, aq, at
	H = m.G0
	b = H - 64
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		u = l1
		goto g
	}
c:
	h = 0
	s = 1
	t = Fn4625(m, l1, l2, h, l3, 19875740, s, s, h, h, b+16)
	a = m.M
	if t == h {
		c = h
		goto a
	}
	u = t
g:
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 == 0 {
		goto h
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, L, 16880272)
	a = m.M
	c = K
a:
	m.G0 = b + 64
	return c
h:
	N = *(*int32)(unsafe.Add(a, uint32(o+4)))
	v = *(*int32)(unsafe.Add(a, uint32(N+80)))
	if v != 0 {
		goto i
	}
	w = 0
j:
	if w == 0 {
		P = 0
		Q = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, Q, 16928316)
		a = m.M
		c = P
		goto a
	}
	x = 0
	R = Fn524(m, o, b+20, x)
	a = m.M
	if R == -1 {
		c = x
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if S < 2 {
		goto k
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn4467(m, U, 16863129)
	a = m.M
	Fn519(m, b+20)
	a = m.M
	c = T
	goto a
i:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = base.B2i32(O != 0)
	goto j
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V < 2049 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, p)
	a = m.M
	d = l0 + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != 0 {
		goto m
	}
	y = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(y)
	if q != 0 {
		W = Fn5057(m, d, -1, 1)
		a = m.M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = Fn8857(m, X, Y, Z)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto o
	}
	z = k
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if k == 1 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A&1 == 0 {
		goto e
	}
	i = A
q:
	if i&2 == 0 {
		goto r
	}
	Fn5157(m, d, 1905, d)
	a = m.M
d:
	if p != 0 {
		goto s
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn519(m, b+20)
	a = m.M
	switch n {
	case 0:
		c = 19619644
		goto a
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	at = Fn4454(m, as, 16783680, b)
	a = m.M
	c = ar
	goto a
l:
	e = l0 + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 0 {
		goto x
	}
	C = 1
y:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	if r != 0 {
		ad = Fn5057(m, e, -1, 1)
		a = m.M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = Fn8857(m, ae, af, ag)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ah = base.B2i32(l == 1)
	if l == 1 {
		goto z
	}
	E = l
A:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	if l == 1 {
		n = D
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F&1 == 0 {
		goto f
	}
	j = F
B:
	if j&2 == 0 {
		goto C
	}
	Fn5157(m, e, 1905, e)
	a = m.M
D:
	n = D
	goto b
m:
	y = q
	goto n
o:
	z = 0
	goto p
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto e
r:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(f == i&255)
	if f == i&255 {
		goto F
	}
	B = f
G:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	if f == i&255 {
		goto d
	}
	if f&1 != 0 {
		i = f
		goto q
	}
	goto E
F:
	B = 0
	goto G
H:
	n = aa
	goto b
s:
	Fn5299(m, p)
	a = m.M
	goto H
x:
	C = r
	goto y
z:
	E = 0
	goto A
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto f
C:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ai = base.B2i32(g == j&255)
	if g == j&255 {
		goto J
	}
	G = g
K:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(G)
	if g == j&255 {
		goto D
	}
	if g&1 != 0 {
		j = g
		goto B
	}
	goto I
J:
	G = 0
	goto K
w:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = Fn1228(m, ap)
	a = m.M
	c = 0
	goto a
v:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ao, 16931598)
	a = m.M
	c = an
	goto a
u:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, am, 16874680)
	a = m.M
	c = al
	goto a
t:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ak, 16867246)
	a = m.M
	c = aj
	goto a
}
func Fn7099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var q, c, e, H, I, J, b, K, L, N, O, r, h, d, s, i int32
	var t, P, j, Q, R, u, k, v, S, f, T, l, w, x, U, y int32
	var z, n, V, A, B, C, W, D, E, o, X, F, G, Y, p, Z int32
	var g int32
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= q {
		goto e
	}
	c = l7
	e = q
i:
	switch l2 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3+e<<2)))
	b = J
f:
	if 128 < uint32(b) {
		goto l
	}
	if 1 <= c {
		goto m
	}
	return -1
a:
	return g
e:
	g = 0
	goto a
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))))
	b = I
	goto f
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	b = H
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = Z + G
	if p < l5 {
		c = c + F
		e = p
		goto i
	}
	goto e
d:
	F = -1
	G = 1
	goto g
l:
	if 62 < uint32(b+-65377) {
		goto n
	}
	if 1 <= c {
		goto o
	}
	return -1
m:
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b)
	goto d
n:
	if b&-4 != 63728 {
		goto p
	}
	if 1 <= c {
		goto q
	}
	return -1
o:
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	N = b + 64
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
	goto d
p:
	h = 1
	if 65535 < uint32(b) {
		g = h
		goto a
	}
	if 2 <= c {
		goto r
	}
	return -1
q:
	O = *(*int32)(unsafe.Add(a, uint32(l6)))
	if b == 63728 {
		goto s
	}
	r = b | 12
t:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(r)
	goto d
s:
	r = -96
	goto t
r:
	d = int32(uint32(b)>>8) << 3
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	if s == 0 {
		goto b
	}
	i = b & 255
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[112]))))
	if uint32(i) < uint32(t) {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))))
	if uint32(P) < uint32(i) {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(s+(i-t)<<1))))
	if j == 65535 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	R = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	o = j
h:
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(X+1))) = uint8(o)
	F = -2
	G = 2
	goto g
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	if u == 0 {
		goto c
	}
	k = b & 255
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))))
	if uint32(k) < uint32(v) {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[116]))))
	if uint32(S) < uint32(k) {
		goto c
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(u+(k-v)<<1))))
	if f == -1 {
		goto c
	}
	if f < 0 {
		g = h
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	l = int32(uint32(f&65280)>>8) + -33
	if uint32(l&510) < 62 {
		goto u
	}
	w = 193
v:
	x = 1
	U = w + int32(uint32(l)>>(uint(x)%32))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	y = (0-l&x)&94 + (f+223)&65535
	if uint32(y&255) < 63 {
		goto w
	}
	z = 65
x:
	o = z + y
	goto h
c:
	n = b + -57344
	if 1879 < uint32(n) {
		g = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = 65535
	B = 188
	C = base.I32_div_u_s(n&A, B)
	W = C | 240
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	D = n - C*B
	if uint32(D&A) < 63 {
		goto y
	}
	E = 65
z:
	o = E + D
	goto h
u:
	w = 129
	goto v
w:
	z = 64
	goto x
y:
	E = 64
	goto z
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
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
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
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
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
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
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	o = *(*int32)(unsafe.Add(a, uint32(c+68)))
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
	q = *(*int32)(unsafe.Add(a, uint32(c+40)))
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
	s = *(*int32)(unsafe.Add(a, uint32(c+36)))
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
	u = *(*int32)(unsafe.Add(a, uint32(c+64)))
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
	w = *(*int32)(unsafe.Add(a, uint32(c+52)))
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
	y = *(*int32)(unsafe.Add(a, uint32(c+56)))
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
	A = *(*int32)(unsafe.Add(a, uint32(c+60)))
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
	C = *(*int32)(unsafe.Add(a, uint32(c+48)))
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
	E = *(*int32)(unsafe.Add(a, uint32(c+44)))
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
	G = *(*int32)(unsafe.Add(a, uint32(c+24)))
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
	I = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if I == 0 {
		goto q
	}
	J = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, I, l2)
	a = m.M
	if J != 0 {
		b = J
		goto a
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if K == 0 {
		goto r
	}
	L = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, K, l2)
	a = m.M
	if L != 0 {
		b = L
		goto a
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if N == 0 {
		goto s
	}
	O = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, N, l2)
	a = m.M
	if O != 0 {
		b = O
		goto a
	}
s:
	b = 0
a:
	return b
}
func Fn7287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, s, W, k, t, f, C, D, E, l, X, Y, n, u, Z, aa int32
	var v, w, F, G, b, g, o, ab, ac, H, p, I, x, J, y, ad int32
	var z, A, K, ae, B, L, q, af, i, N, O, d, ag, e, r, ah int32
	var P, Q, j, h, ai, R, S, T, U, c int32
	_, _, _ = ae, ah, ai
	V = m.G0
	s = V - 16
	m.G0 = s
	if l3 == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = W
c:
	f = 0
	C = Fn4625(m, l1, l2, f, l3, 19886484, f, 1, f, f, s+12)
	a = m.M
	if C == f {
		c = f
		goto a
	}
	D = C
	E = t
k:
	if l2 == 0-E {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	if l != 19619644 {
		goto m
	}
l:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(Y+804)))
	if n == X {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if u < 1073741824 {
		w = n
		F = u
		goto d
	}
	b = n
	g = u
e:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(o+804)))
	if ab != b {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o+808)))
	if ac == 0 {
		goto p
	}
	if 1073741823 < g {
		goto f
	}
	H = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(o+808)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	c = p
a:
	m.G0 = s + 16
	return c
j:
	k = 0
	if l1 == k {
		t = k
		goto c
	}
	if uint32(l2) < 2 {
		D = l1
		E = k
		goto k
	}
	t = k
	goto c
d:
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	b = w
	g = G
	goto e
m:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		b = l
		g = v
		goto e
	}
	w = l
	F = v
	goto d
n:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4467(m, aa, 16849406)
	a = m.M
	c = Z
	goto a
g:
	Fn2323(m, b)
	a = m.M
	c = U
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(y+3720)))
	z = ad + 920
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A != 0 {
		goto q
	}
	K = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(K)
	if A == 0 {
		goto s
	}
	ae = Fn5057(m, z, -1, 0)
	a = m.M
s:
	B = 19619644
	L = *(*int32)(unsafe.Add(a, uint32(y+3696)))
	if L == 0 {
		d = B
		goto b
	}
	q = L
t:
	af = *(*int32)(unsafe.Add(a, uint32(q+804)))
	if af != b {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(q+808)))
	if i == 0 {
		d = B
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N <= 1073741823 {
		goto v
	}
	d = i
b:
	ag = *(*int32)(unsafe.Add(a, uint32(y+3720)))
	e = ag + 920
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ah = base.B2i32(r == 1)
	if r == 1 {
		goto w
	}
	P = r
x:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	if r == 1 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q&1 == 0 {
		goto i
	}
	j = Q
y:
	if j&2 == 0 {
		goto z
	}
	Fn5157(m, e, 1905, e)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		c = d
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		c = d
		goto a
	}
	U = d
	goto g
p:
	x = 19619644
	if 1073741823 < g {
		c = x
		goto a
	}
	J = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J == 0 {
		U = x
		goto g
	}
	c = x
	goto a
q:
	K = A
	goto r
A:
	d = B
	goto b
u:
	O = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if O != 0 {
		q = O
		goto t
	}
	goto A
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	d = i
	goto b
w:
	P = 0
	goto x
i:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto i
z:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ai = base.B2i32(h == j&255)
	if h == j&255 {
		goto C
	}
	R = h
D:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(R)
	if h == j&255 {
		goto h
	}
	if h&1 != 0 {
		j = h
		goto y
	}
	goto B
C:
	R = 0
	goto D
}
func Fn7308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, af, b, f, ag, w, ah, ai, x, aj, ak, al, y, l, am, an int32
	var z, c, ao, A, ap, aq, ar, q, B, g, as, r, C, n, D, E int32
	var F, G, H, j, I, at, au, av, s, J, h, aw, t, K, o, L int32
	var N, O, P, Q, R, u, S, i, ax, v, T, p, U, V, W, X int32
	var ay, Y, az, aA, Z, k, aa, aB, aC, ab, ac, ad, ae, d int32
	_, _, _, _, _, _ = ai, al, ar, av, aA, aC
	e = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(f+804)))
	w = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ag == w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
	ai = Fn4454(m, ah, 16849550, b+80)
	a = m.M
	d = e
a:
	m.G0 = b + 96
	return d
j:
	x = *(*int32)(unsafe.Add(a, uint32(f+808)))
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[48]))
		al = Fn4454(m, ak, 16998104, b+64)
		a = m.M
		d = aj
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
k:
	*(*int32)(unsafe.Add(a, uint32(f+808))) = l1
	l = Fn7312(m, l0, l1, l2)
	a = m.M
	if l != 0 {
		goto l
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	z = an + 88
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	ao = *(*int32)(unsafe.Add(a, uint32(f+804)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ao == A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[48]))
	ar = Fn4454(m, aq, 16849550, b+16)
	a = m.M
	if c == ap {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	B = q + 88
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c
e:
	d = e
	goto a
l:
	ay = *(*int32)(unsafe.Add(a, uint32(f+804)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ay == Y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	az = *(*int32)(unsafe.Add(a, _consts[48]))
	aA = Fn4454(m, az, 16849550, b+48)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		d = e
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		d = e
		goto a
	}
	Fn2323(m, l)
	a = m.M
	d = e
	goto a
m:
	H = f + 808
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	if j == l1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if j != 0 {
		goto r
	}
	I = 19619644
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[48]))
	av = Fn4454(m, au, 16998635, b)
	a = m.M
	if c == at {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	J = s + 88
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c
f:
	d = e
	goto a
b:
	goto e
n:
	as = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if as == 0 {
		goto u
	}
	r = q + 88
	C = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	Fn1187(m, g, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	if n == C {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		goto b
	}
	Fn2323(m, n)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(q+88))) = c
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
q:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
g:
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	S = u + 88
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	if i != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c
h:
	d = e
	goto a
r:
	I = j
	goto s
c:
	goto f
t:
	aw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aw == 0 {
		goto w
	}
	t = s + 88
	K = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	Fn1187(m, h, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if o == K {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(s+88))) = c
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
	goto c
d:
	goto h
v:
	ax = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ax == 0 {
		goto x
	}
	v = u + 88
	T = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	Fn1187(m, i, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	if p == T {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(u+88))) = c
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
	goto d
o:
	Z = f + 808
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k == l1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	if k != 0 {
		goto z
	}
	aa = 19619644
A:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	aB = *(*int32)(unsafe.Add(a, _consts[48]))
	aC = Fn4454(m, aB, 16998635, b+32)
	a = m.M
	goto p
y:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
i:
	d = l
	goto a
z:
	aa = k
	goto A
}
func Fn7403(m *base.Module, l0 int32) {
	a := m.M
	var ag, b, ah, n, ai, aj, ak, al, G, j, e, f, am, an, c, H int32
	var ao, ap, aq, ar, as, d, at, o, au, p, av, I, q, aw, u, h int32
	var J, K, L, N, v, O, P, Q, w, R, S, ax, k, x, T, U int32
	var ay, az, aA, aB, aC, aD, y, aE, z, aF, aG, aH, aI, g, aJ, r int32
	var aK, s, aL, t, aM, A, i, V, W, X, Y, B, Z, aa, ab, C int32
	var ac, ad, aN, l, D, ae, af, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, E, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd int32
	var F int64
	_, _, _, _, _, _ = aF, aX, aY, a9, ba, bd
	ag = m.G0
	b = ag - 48
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, _consts[117]))
	if ah == 0 {
		goto m
	}
	n = 1
	ai = *(*int32)(unsafe.Add(a, _consts[118]))
	if ai != l0 {
		goto n
	}
	j = n
	e = 19889824
	f = l0
e:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	c = *(*int32)(unsafe.Add(a, _consts[119]))
	H = e + 4
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if ao == am {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if uint32(f) < 65 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
f:
	if j == 0 {
		goto p
	}
q:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aq
	ar = Fn9189(m, c, 17032012, 20)
	a = m.M
	if -1 < ar {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	if as == 27 {
		goto q
	}
r:
	d = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if d&3 == 0 {
		h = d
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at != 0 {
		goto s
	}
	x = d - d
t:
	T = 2147483647
	if uint32(x) < uint32(T) {
		goto u
	}
	U = T
g:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = ay
	az = Fn9189(m, c, d, U)
	a = m.M
	if -1 < az {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	if aA == 27 {
		goto g
	}
h:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aB
	aC = Fn9189(m, c, 17038672, 2)
	a = m.M
	if -1 < aC {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	if aD == 27 {
		goto h
	}
i:
	aU = *(*int32)(unsafe.Add(a, _consts[120]))
	aV = *(*int32)(unsafe.Add(a, _consts[121]))
	aW = *(*int32)(unsafe.Add(a, _consts[122]))
	if aW != 0 {
		goto v
	}
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = 1
	E = *(*int32)(unsafe.Add(a, _consts[123]))
	switch aV + -1 {
	case 0:
		goto w
	case 1:
		goto j
	default:
	}
x:
	if E != 0 {
		Fn5741(m, c, E, 1)
		a = m.M
	}
y:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = a2
v:
	a3 = *(*int32)(unsafe.Add(a, _consts[124]))
	if a3 != 0 {
		goto z
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = 1
	a5 = *(*int32)(unsafe.Add(a, _consts[125]))
	if a5 == a4 {
		goto A
	}
B:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = a6
	a7 = Fn9189(m, c, 17038673, 1)
	a = m.M
	if -1 < a7 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a8 == 27 {
		goto B
	}
C:
	a9 = Fn5844(m, c, 17036255, 57)
	a = m.M
	ba = Fn5844(m, c, 17035767, 38)
	a = m.M
A:
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = bb
z:
	bc = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn5247(m, c, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = an
	bd = Fn8688(m, l0)
	a = m.M
m:
	m.G0 = b + 48
	return
n:
	aj = *(*int32)(unsafe.Add(a, _consts[127]))
	if aj == l0 {
		j = n
		e = 19889844
		f = l0
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[128]))
	if ak == l0 {
		j = n
		e = 19889864
		f = l0
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[129]))
	if al == l0 {
		j = n
		e = 19889884
		f = l0
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[130]))
	j = base.B2i32(G == l0)
	e = 19889904
	f = G
	goto e
o:
	switch f + -9 {
	case 0, 10:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[131]))) = ap
	goto f
D:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	goto f
p:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+31)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	y = 16
	aE = m.G0
	z = aE - y
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	aF = Fn9516(m, b+y, 23, 16935498, b)
	a = m.M
	m.G0 = z + y
E:
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aG
	aH = Fn9189(m, c, 17032074, 43)
	a = m.M
	if -1 < aH {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	if aI == 27 {
		goto E
	}
F:
	g = b + 16
	if g&3 == 0 {
		i = g
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aJ != 0 {
		goto G
	}
	D = g - g
H:
	ae = 2147483647
	if uint32(D) < uint32(ae) {
		goto I
	}
	af = ae
k:
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aO
	aP = Fn9189(m, c, g, af)
	a = m.M
	if -1 < aP {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if aQ == 27 {
		goto k
	}
l:
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aR
	aS = Fn9189(m, c, 17038672, 2)
	a = m.M
	if -1 < aS {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	if aT == 27 {
		goto l
	}
J:
	goto i
c:
	x = k - d
	goto t
a:
	J = h + -5
	K = h + -4
K:
	L = 4
	N = J + L
	v = K + L
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = v
		goto K
	}
	Q = N
	w = v
L:
	R = 1
	S = Q + R
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ax != 0 {
		Q = S
		w = w + R
		goto L
	}
	k = S
	goto c
s:
	o = d + 1
	if o&3 == 0 {
		h = o
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au == 0 {
		k = o
		goto c
	}
	p = d + 2
	if p&3 == 0 {
		h = p
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av == 0 {
		k = p
		goto c
	}
	I = 3
	q = d + I
	if q&I == 0 {
		h = q
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw == 0 {
		k = q
		goto c
	}
	u = d + 4
	if u&3 != 0 {
		k = u
		goto c
	}
	h = u
	goto a
u:
	U = x
	goto g
d:
	D = l - g
	goto H
b:
	V = i + -5
	W = i + -4
M:
	X = 4
	Y = V + X
	B = W + X
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = B
		goto M
	}
	ab = Y
	C = B
N:
	ac = 1
	ad = ab + ac
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aN != 0 {
		ab = ad
		C = C + ac
		goto N
	}
	l = ad
	goto d
G:
	r = b + 17
	if r&3 == 0 {
		i = r
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aK == 0 {
		l = r
		goto d
	}
	s = b + 18
	if s&3 == 0 {
		i = s
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aL == 0 {
		l = s
		goto d
	}
	t = b + 19
	if t&3 == 0 {
		i = t
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM == 0 {
		l = t
		goto d
	}
	A = b + 20
	if A&3 != 0 {
		l = A
		goto d
	}
	i = A
	goto b
I:
	af = D
	goto k
j:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aZ
	a0 = Fn9189(m, c, 17035887, 52)
	a = m.M
	if -1 < a0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a1 == 27 {
		goto j
	}
O:
	goto x
w:
	aY = Fn5742(m, c, 0, E, aU)
	a = m.M
	goto y
}
func Fn7446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ae, b, af, B, ag, ah, h, C, D, t, u, ai, aj, i, ak int32
	var E, al, F, am, an, ao, G, H, I, ap, J, aq, o, ar, as, at int32
	var au, j, av, K, L, N, aw, ax, ay, az, k, aA, l, O, p, v int32
	var P, Q, aB, aC, aD, R, aE, w, S, T, aF, aG, U, c, V, aH int32
	var aI, W, aJ, aK, x, aL, f, aM, aN, aO, aP, X, aQ, aR, aS, aT int32
	var aU, aV, y, q, aW, aX, aY, aZ, a0, d, Y, a1, Z, n, z, g int32
	var e, a2, r, aa, ab, s, ac, ad int32
	var a3, a4, a5, a6, a7, a8, a9 int64
	_, _ = ap, aI
	A = 0
	ae = m.G0
	b = ae - 4192
	m.G0 = b
	if l3 == A {
		B = A
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	B = af
k:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	a3 = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -2
	if l1 == ag {
		goto h
	}
	if l2 != 1 {
		goto h
	}
	if l3 == 0 {
		t = l1
		goto l
	}
h:
	h = 0
	C = 1
	D = Fn4625(m, l1, l2, h, l3, 19892088, C, C, h, h, b+72)
	a = m.M
	if D == h {
		e = h
		goto a
	}
	t = D
l:
	u = 0
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = Fn7433(m, ai, b+8)
	a = m.M
	if aj == u {
		e = u
		goto a
	}
	if B+l2 == 1 {
		l = -2
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if i == 19619644 {
		l = -2
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ak+48)))
	if E != 0 {
		goto m
	}
	F = 0
n:
	if F != 0 {
		goto o
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(i+4)))
	G = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	H = Fn9547(m, G, 46)
	a = m.M
	if H != 0 {
		goto p
	}
	I = G
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ap = Fn4454(m, an, 16826114, b)
	a = m.M
	e = am
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2582(m, a2)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto e
	}
	Fn2323(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto f
	}
	Fn2323(m, s)
	a = m.M
f:
	m.G0 = b + 4192
	return e
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, v)
	a = m.M
	if l == -2 {
		goto r
	}
	P = b + 80
	Q = 4096
	if l == -2 {
		goto s
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aB != 47 {
		goto t
	}
s:
	aC = Fn9276(m, p, P, Q)
	a = m.M
	R = aC
u:
	c = R
v:
	if v != 0 {
		goto w
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 4
	aq = m.G0
	o = aq - 16
	m.G0 = o
	ar = *(*int32)(unsafe.Add(a, uint32(i+J)))
	if ar != 19571784 {
		goto x
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	au = Fn3702(m, at, 16836346, 1)
	a = m.M
	if au != 0 {
		k = as
		goto c
	}
x:
	j = Fn509(m, i)
	a = m.M
	if j != 0 {
		goto y
	}
	k = 0
c:
	m.G0 = o + 16
	if k == 0 {
		e = u
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = aA
	goto d
m:
	al = *(*int32)(unsafe.Add(a, uint32(E+132)))
	F = base.B2i32(al != 0)
	goto n
p:
	I = H + 1
	goto q
y:
	av = Fn1789(m, j, o+12)
	a = m.M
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
	N = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if !(N < 1) {
		aw = 0
		ax = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ax, 16866506)
		a = m.M
		k = aw
		goto c
	}
	if !(-1 < N) {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, az, 16866737)
		a = m.M
		k = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+J))) = av
	k = 1
	goto c
r:
	aE = m.G0
	w = aE - 16
	m.G0 = w
	S = Fn9258(m, p, w+12, 19949976, 19949980, 1)
	a = m.M
	T = -1
	if S != T {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 44
	U = T
A:
	m.G0 = w + 16
	c = U
	goto v
t:
	aD = Fn9236(m, l, p, P, Q)
	a = m.M
	R = aD
	goto u
z:
	aF = *(*int32)(unsafe.Add(a, _consts[140]))
	aG = Fn9236(m, S, aF, b+80, 4096)
	a = m.M
	U = aG
	goto A
B:
	if -1 < c {
		goto C
	}
	V = 0
	aH = *(*int32)(unsafe.Add(a, _consts[141]))
	aI = Fn4495(m, aH, O, V)
	a = m.M
	e = V
	goto a
w:
	Fn5299(m, v)
	a = m.M
	goto B
C:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b+80+c))) = uint8(W)
	aJ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&16 == W {
		goto D
	}
	x = b + 80
	aL = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	if aM == aL {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	aP = Fn3308(m, x, c, aN, aO, 0)
	a = m.M
	y = aP
j:
	e = y
	goto a
D:
	q = b + 80
	if -1 < c {
		goto F
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aX, 16883995)
	a = m.M
	g = aW
b:
	e = g
	goto a
E:
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	if X != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
		aR = Fn3339(m, x, c, X, aQ)
		a = m.M
		y = aR
		goto j
	}
	aS = Fn5310(m, f)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS+76)))
	aU = Fn3358(m, aT)
	a = m.M
	aV = Fn3371(m, x, c, aU, 0)
	a = m.M
	y = aV
	goto j
F:
	if q == 0 {
		goto G
	}
	if c == 1 {
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
		g = aY*24 + 19690980
		goto b
	}
G:
	if c == 0 {
		g = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, a0, 16905618)
		a = m.M
		g = aZ
		goto b
	}
	d = Fn2589(m, c+17)
	a = m.M
	if d == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = Y + 1
I:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(a1)
	n = d
J:
	if q == 0 {
		z = n
		goto g
	}
	if c == 0 {
		z = n
		goto g
	}
	base.MemoryCopy(m, n+16, q, c)
	g = n
	goto b
g:
	g = z
	goto b
H:
	Z = Fn4493(m)
	a = m.M
	if Z != 0 {
		n = Z
		goto J
	}
	z = 0
	goto g
}
func Fn7610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, f, c, k, b, n, o, O, P, Q, R, p, q, r, S, T int32
	var U, s, V, t, u, v, W, h, w, x, X, i, j, y, z, A int32
	var d, B, C, l, D, E, e, F, G, H, I, J, K, L, g int32
	_ = R
	N = m.G0
	f = N - 16
	m.G0 = f
	c = Fn7609(m, l0)
	a = m.M
	if c != 0 {
		goto h
	}
	g = 0
a:
	m.G0 = f + 16
	return g
h:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	k = 0
	b = Fn920(m, 19706600, f+12, -2147483647, k)
	a = m.M
	if b == k {
		goto b
	}
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(b+n)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if O&n != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn4454(m, Q, 17024310, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q == 0 {
		goto e
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = 0
	if I != 0 {
		g = J
		goto a
	}
	K = J
	L = c
j:
	Fn2323(m, L)
	a = m.M
	g = K
	goto a
k:
	v = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(v+l2<<2)))
	h = Fn548(m, c, W)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	if h != 0 {
		goto l
	}
	e = 0
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		g = e
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		g = e
		goto a
	}
	K = e
	L = b
	goto j
e:
	Fn2323(m, b)
	a = m.M
	goto b
i:
	r = 4
	S = *(*int32)(unsafe.Add(a, uint32(b+r)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&r != 0 {
		goto m
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	s = -1
n:
	if s == 2 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, V, 16900081)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto b
	}
	goto e
m:
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	s = U
	goto n
l:
	X = *(*int32)(unsafe.Add(a, uint32(v+(l2^1)<<2)))
	i = Fn1854(m, h, X)
	a = m.M
	if i != 0 {
		goto o
	}
	d = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	if d != 0 {
		goto p
	}
	e = 0
	goto c
o:
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
q:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		d = j
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		d = j
		goto d
	}
	Fn2323(m, i)
	a = m.M
	d = j
	goto d
p:
	l = Fn7606(m, d, 19897088)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		e = l
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		e = l
		goto c
	}
	Fn2323(m, d)
	a = m.M
	e = l
	goto c
}
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, g, n, o, p, q, r, s, f, j, t, u, v, w, k, h int32
	var H, I, l, J, e, x, b, K, L, y, z, N, O, P, Q, R int32
	var S, T, A, U, i, B, c, C, D, E, F, d int32
	_ = R
	G = m.G0
	g = G - 16
	m.G0 = g
	if l0 != 1 {
		goto e
	}
	if l2|l1 != 0 {
		goto f
	}
	n = 19896428
	o = *(*int32)(unsafe.Add(a, _consts[150]))
	if 1073741823 < o {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = o + 1
	d = n
a:
	m.G0 = g + 16
	return d
e:
	E = 19619644
	F = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < F {
		d = E
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = F + 1
	d = E
	goto a
f:
	if uint32(l2) < 1000000 {
		f = l1
		j = l2
		goto g
	}
	p = 1000000
	q = base.I32_div_s(l2, p)
	r = q*-1000000 + l2
	s = r >> 31
	f = q + l1 + s
	j = s&p + r
g:
	if 86400 <= uint32(f) {
		goto h
	}
	k = f
	h = 0
i:
	if k|j|h != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[151]))
	if H != 19897088 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[152]))
	x = I
	b = 19897396
j:
	switch x + 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = Fn4454(m, Q, 16958723, g)
	a = m.M
	c = P
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = c
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto a
h:
	t = 86400
	u = base.I32_div_s(f, t)
	v = u*-86400 + f
	w = v >> 31
	k = w&t + v
	h = w + u
	goto i
d:
	l = 0
	J = *(*int32)(unsafe.Add(a, _consts[147]))
	e = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 19897088, l)
	a = m.M
	if e == l {
		d = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+20))) = j
	*(*int32)(unsafe.Add(a, uint32(e+16))) = k
	*(*int32)(unsafe.Add(a, uint32(e+12))) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = -1
	x = h
	b = e
	goto j
c:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[148]))
	if b != T {
		goto n
	}
	c = 19896428
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if N != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < O {
		goto c
	}
	goto m
l:
	K = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if L != 0 {
		goto c
	}
	y = 19896428
	z = *(*int32)(unsafe.Add(a, _consts[150]))
	if 1073741823 < z {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = z + 1
	c = y
	goto b
n:
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[149]))
	i = m.T0[U].(func(*base.Module, int32, int32) int32)(m, 19900944, A)
	a = m.M
	if i == A {
		c = S
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b
	c = i
	goto b
}
func Fn7770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, e, ac, l, ad, ae, af, g, ag, ah, ai, G, aj, n, ak, al int32
	var c, am, r, an, s, ao, H, t, ap, w, k, I, J, K, L, x int32
	var N, O, P, y, Q, R, aq, o, S, ar, as, p, at, au, z, f int32
	var A, av, aw, T, B, C, b, U, h, ax, ay, az, aA, aB, aC, aD int32
	var V, aE, aF, aG, i, W, aH, j, aI, aJ, aK, X, aL, Y, D, aM int32
	var aN, E, Z, aa, F, aO, d, u, aP, aQ, aR, v, q int32
	_, _, _ = aj, aC, aL
	ab = m.G0
	e = ab - 16
	m.G0 = e
	if uint32(l2+-1) < 2 {
		goto l
	}
	ac = Fn4626(m, 16910815, l2, 1, 2)
	a = m.M
	if ac == 0 {
		goto d
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&8 != 0 {
		goto m
	}
	af = m.G0
	g = af - 16
	m.G0 = g
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 19619644 {
		goto n
	}
	G = 16896318
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(g))) = 16910815
	aj = Fn4454(m, ag, 16823403, g)
	a = m.M
	m.G0 = g + 16
d:
	q = 0
e:
	m.G0 = e + 16
	return q
h:
	D = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if D == 0 {
		E = f
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if aM == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D+20)))
	E = aN
i:
	Z = Fn776(m, f, Y-E)
	a = m.M
	if Z == 0 {
		q = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	aa = 16866112
	F = 0
	aO = m.G0
	d = aO - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	u = Fn5126(m, aa, F)
	a = m.M
	if u < F {
		v = F
		goto f
	}
	if u != 0 {
		goto q
	}
	v = 19619644
f:
	m.G0 = d + 16
	q = v
	goto e
m:
	if l2 < 2 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 19619644 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&16 == 0 {
		goto r
	}
	c = Fn3380(m, n, e+12)
	a = m.M
	if c == 0 {
		goto d
	}
	if c&3 == 0 {
		k = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if am != 0 {
		goto s
	}
	S = c - c
t:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, as, 16842662)
	a = m.M
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	G = ai
	goto o
r:
	aH = m.G0
	j = aH - 16
	m.G0 = j
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 19619644 {
		goto u
	}
	X = 16896318
v:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(j))) = 16910815
	aL = Fn4454(m, aI, 16823403, j)
	a = m.M
	m.G0 = j + 16
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if p < 536870912 {
		goto w
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, au, 16910966)
	a = m.M
	q = at
	goto e
b:
	S = o - c
	goto t
a:
	I = k + -5
	J = k + -4
x:
	K = 4
	L = I + K
	x = J + K
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = x
		goto x
	}
	P = L
	y = x
y:
	Q = 1
	R = P + Q
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aq != 0 {
		P = R
		y = y + Q
		goto y
	}
	o = R
	goto b
s:
	r = c + 1
	if r&3 == 0 {
		k = r
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an == 0 {
		o = r
		goto b
	}
	s = c + 2
	if s&3 == 0 {
		k = s
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ao == 0 {
		o = s
		goto b
	}
	H = 3
	t = c + H
	if t&H == 0 {
		k = t
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ap == 0 {
		o = t
		goto b
	}
	w = c + 4
	if w&3 != 0 {
		o = w
		goto b
	}
	k = w
	goto a
w:
	z = 0
	f = Fn774(m, p<<2, z)
	a = m.M
	if f == 0 {
		q = z
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if A == 0 {
		T = f
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if av == 0 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A+20)))
	B = aw
A:
	if p < 1 {
		Y = B
		goto h
	}
	C = l + 16
	b = B
	U = p
B:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch h + -9 {
	case 0:
		goto C
	case 1:
		goto D
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29:
		goto k
	case 4:
		goto E
	case 30:
		goto F
	default:
	}
	if h != 92 {
		goto k
	}
F:
	ax = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(h)
	i = b + 2
c:
	W = U + -1
	if W != 0 {
		C = C + 1
		b = i
		U = W
		goto B
	}
	Y = i
	goto h
j:
	B = T
	goto A
z:
	T = A + 16
	goto j
k:
	if 160 < uint32((h+-127)&255) {
		goto G
	}
	aB = 30812
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aB)
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[21]))
	V = 4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(h)>>(uint(V)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, _consts[21]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+h&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(aG)
	i = b + V
	goto c
E:
	aA = 29276
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aA)
	i = b + 2
	goto c
D:
	az = 28252
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(az)
	i = b + 2
	goto c
C:
	ay = 29788
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ay)
	i = b + 2
	goto c
G:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	i = b + 1
	goto c
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	X = aK
	goto v
p:
	E = D + 16
	goto i
q:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	if u == 1 {
		aQ = Fn5127(m, d+8, d+4)
		a = m.M
		v = aQ
		goto f
	}
	aR = Fn5128(m, d+8, d+4, 0, u)
	a = m.M
	v = aR
	goto f
}
func Fn7932(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, b, af, o, ag, ah, c, A, ai, aj, B, C, ak, al, am, D int32
	var d, E, F, G, H, i, I, J, an, e, K, ao, ap, L, r, N int32
	var s, aq, O, t, ar, p, u, as, v, P, at, Q, au, j, w, R int32
	var f, av, S, T, U, V, k, W, X, aw, g, Y, ax, ay, Z, az int32
	var aa, l, aA, aB, x, aC, y, q, aD, ab, aE, aF, aG, aH, n, z int32
	var ac, ad, h int32
	_, _ = aE, aH
	ae = m.G0
	b = ae - 64
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < ag {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ah = m.G0
	c = ah - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	A = c + 12
	Fn3245(m, A)
	a = m.M
	ai = Fn3325(m, A, 16979614, b)
	a = m.M
	if -1 < ai {
		goto h
	}
	Fn3249(m, c+12)
	a = m.M
	B = 0
i:
	m.G0 = c + 48
	h = B
b:
	m.G0 = b + 64
	return h
g:
	C = 0
	ak = Fn2340(m, l0, 19717060, b+60)
	a = m.M
	if ak < C {
		h = C
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	d = base.I32_extend8_s(D)
	if D&1 == 0 {
		goto k
	}
	if d&2 != 0 {
		goto l
	}
	E = 16938426
m:
	i = E
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if -1 < d {
		goto n
	}
	I = 16885565
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = b + 16
	an = m.G0
	e = an - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	K = e + 12
	Fn3245(m, K)
	a = m.M
	ao = Fn3325(m, K, 16978080, J)
	a = m.M
	if -1 < ao {
		goto p
	}
	Fn3249(m, e+12)
	a = m.M
	L = 0
q:
	m.G0 = e + 48
	h = L
	goto b
h:
	aj = Fn3264(m, c+12)
	a = m.M
	B = aj
	goto i
j:
	r = Fn5319(m)
	a = m.M
	if r != 0 {
		goto r
	}
	w = 0
s:
	if w != 0 {
		goto t
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	f = base.I32_extend8_s(R)
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R&1 == 0 {
		goto u
	}
	if f&2 != 0 {
		goto v
	}
	S = 16938426
w:
	k = S
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if -1 < f {
		goto x
	}
	W = 16885565
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	X = b + 32
	aw = m.G0
	g = aw - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	Y = g + 12
	Fn3245(m, Y)
	a = m.M
	ax = Fn3325(m, Y, 16978116, X)
	a = m.M
	if -1 < ax {
		goto z
	}
	Fn3249(m, g+12)
	a = m.M
	Z = 0
A:
	m.G0 = g + 48
	az = Fn4477(m)
	a = m.M
	aa = Fn5319(m)
	a = m.M
	if aa == 0 {
		goto a
	}
	l = Fn1956(m, aa, 19698520)
	a = m.M
	if l == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&2 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if x+-1 < 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	y = x<<2 + aC + -4
	q = x
B:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aD == l0 {
		goto C
	}
	ab = q + -1
	if ab < 1 {
		goto a
	}
	y = y + -4
	q = ab
	goto B
k:
	F = d & 2
	if d&8 == 0 {
		goto D
	}
	if F != 0 {
		goto E
	}
	G = 16938789
F:
	i = G
	goto c
l:
	E = 17003089
	goto m
D:
	if F != 0 {
		goto G
	}
	i = 16938429
	goto c
E:
	G = 17003101
	goto F
G:
	if d&4 == 0 {
		i = 16938474
		goto c
	}
	if d&64 != 0 {
		goto H
	}
	H = 17003097
I:
	i = H
	goto c
H:
	H = 17003093
	goto I
n:
	I = 16891682
	goto o
p:
	ap = Fn3264(m, e+12)
	a = m.M
	L = ap
	goto q
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		h = n
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	if ad != 0 {
		h = n
		goto b
	}
	Fn2323(m, z)
	a = m.M
	h = n
	goto b
t:
	if 1 <= w {
		goto J
	}
	n = 0
	goto f
r:
	N = Fn1956(m, r, 19698520)
	a = m.M
	if N != 0 {
		p = N
		goto K
	}
	s = -1
	aq = Fn4469(m)
	a = m.M
	if aq != 0 {
		j = s
		goto e
	}
	O = 0
	t = Fn1692(m, O)
	a = m.M
	if t == O {
		j = s
		goto e
	}
	ar = Fn1960(m, r, 19698520, t)
	a = m.M
	if ar < 0 {
		j = s
		goto e
	}
	p = t
K:
	u = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if u+-1 < 0 {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(p+12)))
	v = u<<2 + as + -4
	P = u
M:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if at == l0 {
		j = 1
		goto e
	}
	Q = P + -1
	if 1 <= Q {
		v = v + -4
		P = Q
		goto M
	}
L:
	au = Fn1701(m, p, l0)
	a = m.M
	j = au >> 31
e:
	w = j
	goto s
u:
	T = f & 2
	if f&8 == 0 {
		goto N
	}
	if T != 0 {
		goto O
	}
	U = 16938789
P:
	k = U
	goto d
v:
	S = 17003089
	goto w
N:
	if T != 0 {
		goto Q
	}
	k = 16938429
	goto d
O:
	U = 17003101
	goto P
Q:
	if f&4 == 0 {
		k = 16938474
		goto d
	}
	if f&64 != 0 {
		goto R
	}
	V = 17003097
S:
	k = V
	goto d
R:
	V = 17003093
	goto S
x:
	W = 16891682
	goto y
z:
	ay = Fn3264(m, g+12)
	a = m.M
	Z = ay
	goto A
T:
	n = Z
	goto f
a:
	Fn4456(m, az)
	a = m.M
	goto T
C:
	aE = Fn1707(m, l, q+-1, q, 0)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[48]))
	aH = Fn4454(m, aG, 16941713, b+48)
	a = m.M
	n = aF
	goto f
}
func Fn8083(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, as, b, at, au, av, aw, F, G, H, ax, f, I, ay, az, u int32
	var v, J, w, aA, K, x, aB, n, y, aC, z, L, aD, N, aE, k int32
	var o, aF, aG, aH, O, aI, aJ, P, aK, Q, aL, R, aM, S, p, T int32
	var U, V, W, aN, g, X, aO, aP, c, A, Y, Z, aa, ab, aQ, aR int32
	var ac, aS, ad, aT, h, ae, aU, aV, d, B, af, ag, ah, ai, aj, ak int32
	var aW, aX, i, al, aY, aZ, q, C, am, an, r, ao, ap, j, a0, aq int32
	var l, a1, a2, D, a3, E, s, a4, ar, a5, t int32
	_, _ = aG, a5
	e = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e < at {
		goto l
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, av, 16798682)
	a = m.M
	t = au
f:
	m.G0 = b + 80
	return t
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = 12
	G = *(*int32)(unsafe.Add(a, uint32(aw+F)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = b + 64
	ax = m.G0
	f = ax - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	I = f + F
	Fn3245(m, I)
	a = m.M
	ay = Fn3325(m, I, 16830622, H)
	a = m.M
	if -1 < ay {
		goto m
	}
	Fn3249(m, f+12)
	a = m.M
	u = 0
n:
	m.G0 = f + 48
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	if u == 0 {
		t = e
		goto f
	}
	v = Fn5319(m)
	a = m.M
	if v != 0 {
		goto o
	}
	o = 0
p:
	if o == 0 {
		goto q
	}
	if o < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	aF = *(*int32)(unsafe.Add(a, _consts[48]))
	aG = Fn4454(m, aF, 16941713, b+48)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	if o != 0 {
		t = e
		goto f
	}
	j = e
c:
	a0 = Fn4477(m)
	a = m.M
	aq = Fn5319(m)
	a = m.M
	if aq == 0 {
		goto a
	}
	l = Fn1956(m, aq, 19698520)
	a = m.M
	if l == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&2 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if D+-1 < 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	E = D<<2 + a3 + -4
	s = D
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a4 == l0 {
		goto s
	}
	ar = s + -1
	if ar < 1 {
		goto a
	}
	E = E + -4
	s = ar
	goto r
m:
	az = Fn3264(m, f+12)
	a = m.M
	u = az
	goto n
q:
	aH = Fn2340(m, l0, 19717060, b+76)
	a = m.M
	if -1 < aH {
		goto d
	}
	O = 0
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if P == O {
		Q = O
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aK
t:
	aL = Fn4470(m, Q, aI)
	a = m.M
	if aL == 0 {
		goto b
	}
	R = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aM + 88
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if p == R {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = b + 32
	aN = m.G0
	g = aN - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	X = g + 12
	Fn3245(m, X)
	a = m.M
	aO = Fn3325(m, X, 16958396, W)
	a = m.M
	if -1 < aO {
		goto v
	}
	Fn3249(m, g+12)
	a = m.M
	c = 0
w:
	m.G0 = g + 48
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	if Z != 0 {
		goto j
	}
	Fn2323(m, A)
	a = m.M
j:
	if c == 0 {
		goto b
	}
	Fn3451(m, b+68, c)
	a = m.M
	if c == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aQ == 0 {
		j = e
		goto c
	}
u:
	aR = Fn2340(m, l0, 19716668, b+72)
	a = m.M
	if aR < 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ak = aS
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	aX = m.G0
	i = aX - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	al = i + 12
	Fn3245(m, al)
	a = m.M
	aY = Fn3325(m, al, 16979753, b)
	a = m.M
	if -1 < aY {
		goto z
	}
	Fn3249(m, i+12)
	a = m.M
	q = 0
A:
	m.G0 = i + 48
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		j = q
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		j = q
		goto c
	}
	Fn2323(m, C)
	a = m.M
	j = q
	goto c
o:
	J = Fn1956(m, v, 19698520)
	a = m.M
	if J != 0 {
		n = J
		goto B
	}
	w = -1
	aA = Fn4469(m)
	a = m.M
	if aA != 0 {
		k = w
		goto e
	}
	K = 0
	x = Fn1692(m, K)
	a = m.M
	if x == K {
		k = w
		goto e
	}
	aB = Fn1960(m, v, 19698520, x)
	a = m.M
	if aB < 0 {
		k = w
		goto e
	}
	n = x
B:
	y = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if y+-1 < 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n+12)))
	z = y<<2 + aC + -4
	L = y
D:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == l0 {
		k = 1
		goto e
	}
	N = L + -1
	if 1 <= N {
		z = z + -4
		L = N
		goto D
	}
C:
	aE = Fn1701(m, n, l0)
	a = m.M
	k = aE >> 31
e:
	o = k
	goto p
v:
	aP = Fn3264(m, g+12)
	a = m.M
	c = aP
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = b + 16
	aT = m.G0
	h = aT - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad
	ae = h + 12
	Fn3245(m, ae)
	a = m.M
	aU = Fn3325(m, ae, 16958405, ad)
	a = m.M
	if -1 < aU {
		goto E
	}
	Fn3249(m, h+12)
	a = m.M
	d = 0
F:
	m.G0 = h + 48
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	if ag != 0 {
		goto k
	}
	Fn2323(m, B)
	a = m.M
k:
	if d == 0 {
		goto b
	}
	Fn3451(m, b+68, d)
	a = m.M
	if d == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		j = e
		goto c
	}
	ak = aj
	goto y
E:
	aV = Fn3264(m, h+12)
	a = m.M
	d = aV
	goto F
z:
	aZ = Fn3264(m, i+12)
	a = m.M
	q = aZ
	goto A
G:
	t = j
	goto f
a:
	Fn4456(m, a0)
	a = m.M
	goto G
s:
	a5 = Fn1707(m, l, s+-1, s, 0)
	a = m.M
	goto a
}
func Fn8185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, x, n, y, o, h, z, A, p, X, Y, e, Z, aa, ab, k int32
	var ac, B, C, D, E, ad, q, r, F, ae, l, G, H, af, I, b int32
	var J, K, s, ag, L, ah, N, ai, aj, g, ak, i, O, c, d, P int32
	var Q, t, u, v, R, w, S, T, al, f, am, an, U, V, j int32
	_ = an
	W = m.G0
	x = 16
	n = W - x
	m.G0 = n
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o = l1 + x
	if o == 0 {
		goto d
	}
	if l2 != 0 {
		goto d
	}
	if y == 2 {
		p = o
		goto l
	}
d:
	h = 0
	z = 2
	A = Fn4625(m, o, y, l2, h, 19913136, z, z, h, h, n+8)
	a = m.M
	if A == h {
		j = h
		goto a
	}
	p = A
l:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p+4)))
	e = Fn509(m, Y)
	a = m.M
	if e == 0 {
		goto m
	}
	if e != 0 {
		goto n
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	I = -1
o:
	b = I
f:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	if b != -1 {
		goto p
	}
m:
	s = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if L == s {
		N = s
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ah
q:
	if N == 0 {
		goto h
	}
	j = s
a:
	m.G0 = n + 16
	return j
r:
	g = Fn590(m, X)
	a = m.M
	if g == 0 {
		goto b
	}
	if 536870911 < uint32(b) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	i = Fn2579(m, b<<2)
	a = m.M
	if i == 0 {
		goto i
	}
	if b == 0 {
		goto j
	}
	O = b & 7
	if uint32(b) < 8 {
		u = 0
		goto s
	}
	c = 0
	d = i
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c + 5
	P = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c + P
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 3
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(d+P))) = c + 1
	t = c + Q
	if t != b&536870904 {
		c = t
		d = d + 32
		goto t
	}
	if O == 0 {
		goto j
	}
	u = t
s:
	v = u
	R = O
	w = i + u<<2
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	S = R + -1
	if S != 0 {
		v = v + 1
		R = S
		w = w + 4
		goto u
	}
j:
	T = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	f = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, T)
	a = m.M
	if f == T {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = base.B2i32(ak < b)
	*(*int32)(unsafe.Add(a, uint32(f+20))) = b
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	*(*int32)(unsafe.Add(a, uint32(f+8))) = g
	j = f
	goto a
h:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aj, 16884927)
	a = m.M
	j = ai
	goto a
p:
	if -1 < b {
		goto r
	}
	goto h
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&1 == 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, ab, 16928100)
		a = m.M
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(k)) {
		ac = *(*int32)(unsafe.Add(a, uint32(e+12)))
		b = ac * (1 - k&3)
		goto f
	}
	B = 3
	C = int32(uint32(k) >> (uint(B) % 32))
	D = k & B
	E = C<<2 + e
	ad = *(*int32)(unsafe.Add(a, uint32(E+8)))
	q = ad
	r = E + 4
	F = C + -1
w:
	if 3 < uint32(q) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	l = ae | q<<30
	G = F + -1
	if 0 < G {
		q = l
		r = r + -4
		F = G
		goto w
	}
	if l < 0 {
		goto x
	}
	b = l * (1 - D)
	goto f
c:
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, af, 16800745)
	a = m.M
	goto e
x:
	if uint32(D) < 2 {
		goto c
	}
	H = -2147483648
	if l == H {
		I = H
		goto o
	}
	goto c
b:
	j = 0
	goto a
k:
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
	goto b
i:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn1228(m, am)
	a = m.M
	goto k
v:
	Fn2582(m, i)
	a = m.M
	goto k
}
func Fn8304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var be, C, bf, o, D, l, T, p, E, n, U, V, d, bg, bh, bi int32
	var q, bj, W, X, Y, Z, bk, F, G, aa, bl, r, ab, ac, bm, ad int32
	var s, ae, af, ag, bn, ah, bo, ai, H, I, bp, e, bq, br, bs, t int32
	var bt, aj, ak, al, am, bu, J, K, an, bv, u, ao, ap, bw, aq, v int32
	var ar, as, at, bx, au, by, av, j, k, bz, w, bA, aw, ax, bB, bC int32
	var bD, bE, ay, bF, f, az, L, aA, aB, bG, bH, aC, aD, b, aE, bI int32
	var x, aF, bJ, g, aG, aH, bK, aI, aJ, y, aK, aL, bL, bM, N, bN int32
	var z, aM, O, aN, P, aO, aP, bO, A, aQ, bP, Q, aR, aS, R, aT int32
	var B, bQ, aU, aV, aW, aX, aY, bR, aZ, bS, i, a0, a1, bT, h, a2 int32
	var a3, a4, a5, a6, a7, S, a8, bU, a9, bV, ba, bb, bc, bd, c int32
	_, _ = bE, bK
	be = m.G0
	C = be - 16
	m.G0 = C
	if l4 == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	D = l3 + bf + -1
f:
	l = 0
	T = Fn4625(m, l2, l3, l, l4, 19916712, 1, 3, l, l, C+4)
	a = m.M
	if T == l {
		c = l
		goto a
	}
	p = T
	E = D
s:
	n = *(*int32)(unsafe.Add(a, uint32(p)))
	U = 2147483647
	if E != 0 {
		goto t
	}
	j = 0
	k = U
b:
	bz = m.G0
	w = bz - 16
	m.G0 = w
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bA&2 != 0 {
		goto u
	}
	ax = 16893528
v:
	bB = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = Fn4454(m, bD, ax, w)
	a = m.M
	ay = bC
w:
	m.G0 = w + 16
	bF = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	f = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	az = 0
	L = *(*int32)(unsafe.Add(a, uint32(f+84)))
	aA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if L&4 == az {
		aD = aA
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+444)))
	bG = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aC = bG + bH
	aD = aA + aC<<2 + (aC+3)&-4 + 4
x:
	b = Fn4589(m, aD, (int32(uint32(L)>>14)&1+base.B2i32(L&24 != az))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
y:
	Fn2386(m, b)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if bI&4 == 0 {
		goto g
	}
	Fn2054(m, b, f)
	a = m.M
g:
	if b == 0 {
		c = 0
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b+144))) = x
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	aF = 12
	bJ = m.G0
	g = bJ - 16
	m.G0 = g
	base.MemoryFill(m, b+aF, x, int32(132))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	if aG&1879048192 != 0 {
		goto z
	}
	aH = Fn2579(m, aG<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aH
	if aH != 0 {
		goto A
	}
z:
	bK = Fn4493(m)
	a = m.M
c:
	aP = b + 112
	bO = *(*int32)(unsafe.Add(a, uint32(aP)))
	Fn2582(m, bO)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = A
	aQ = b + 32
	bP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bP == A {
		Q = A
		goto h
	}
	Fn519(m, aQ)
	a = m.M
	Q = A
h:
	m.G0 = g + 16
	if Q != 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		c = x
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	R = 0
	if aS == R {
		bc = b
		bd = R
		goto i
	}
	c = R
a:
	m.G0 = C + 16
	return c
r:
	o = l3 + -1
	if l2 == 0 {
		D = o
		goto f
	}
	if uint32(o) < 3 {
		p = l2
		E = o
		goto s
	}
	D = o
	goto f
t:
	V = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if V != 0 {
		goto C
	}
	I = 0
D:
	bp = *(*int32)(unsafe.Add(a, uint32(p+8)))
	e = Fn509(m, bp)
	a = m.M
	if e == 0 {
		goto E
	}
	if e != 0 {
		goto F
	}
	Fn4503(m, 16937622, 714)
	a = m.M
j:
	aq = -1
G:
	v = aq
k:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	if v != -1 {
		j = I
		k = v
		goto b
	}
E:
	at = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if au == at {
		av = at
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = by
H:
	if av == 0 {
		goto I
	}
	c = 0
	goto a
C:
	d = Fn509(m, V)
	a = m.M
	if d == 0 {
		goto J
	}
	if d != 0 {
		goto K
	}
	Fn4503(m, 16937622, 714)
	a = m.M
m:
	ad = -1
L:
	s = ad
n:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
o:
	if s != -1 {
		H = s
		goto p
	}
J:
	ag = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if ah == ag {
		ai = ag
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bo
M:
	if ai == 0 {
		goto N
	}
	c = 0
	goto a
p:
	if E == 1 {
		j = H
		k = U
		goto b
	}
	I = H
	goto D
K:
	bg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+87))))
	if bh&1 == 0 {
		bi = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bi, 16928100)
		a = m.M
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(q)) {
		bj = *(*int32)(unsafe.Add(a, uint32(d+12)))
		s = bj * (1 - q&3)
		goto n
	}
	W = 3
	X = int32(uint32(q) >> (uint(W) % 32))
	Y = q & W
	Z = X<<2 + d
	bk = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	F = bk
	G = Z + 4
	aa = X + -1
O:
	if 3 < uint32(F) {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	r = bl | F<<30
	ab = aa + -1
	if 0 < ab {
		F = r
		G = G + -4
		aa = ab
		goto O
	}
	if r < 0 {
		goto P
	}
	s = r * (1 - Y)
	goto n
d:
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bm, 16800745)
	a = m.M
	goto m
P:
	if uint32(Y) < 2 {
		goto d
	}
	ac = -2147483648
	if r == ac {
		ad = ac
		goto L
	}
	goto d
N:
	H = -1
	goto p
F:
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+87))))
	if br&1 == 0 {
		bs = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bs, 16928100)
		a = m.M
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(t)) {
		bt = *(*int32)(unsafe.Add(a, uint32(e+12)))
		v = bt * (1 - t&3)
		goto k
	}
	aj = 3
	ak = int32(uint32(t) >> (uint(aj) % 32))
	al = t & aj
	am = ak<<2 + e
	bu = *(*int32)(unsafe.Add(a, uint32(am+8)))
	J = bu
	K = am + 4
	an = ak + -1
Q:
	if 3 < uint32(J) {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	u = bv | J<<30
	ao = an + -1
	if 0 < ao {
		J = u
		K = K + -4
		an = ao
		goto Q
	}
	if u < 0 {
		goto R
	}
	v = u * (1 - al)
	goto k
e:
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bw, 16800745)
	a = m.M
	goto j
R:
	if uint32(al) < 2 {
		goto e
	}
	ap = -2147483648
	if u == ap {
		aq = ap
		goto G
	}
	goto e
I:
	j = I
	k = -1
	goto b
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if aw != 0 {
		ay = aw
		goto w
	}
	ax = 16899772
	goto v
i:
	Fn2323(m, bc)
	a = m.M
	c = bd
	goto a
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aT {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	B = b + -8
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if bQ == 0 {
		goto T
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aI = b + 32
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	y = Fn8271(m, n, g+12, g+8, g+4, aI)
	a = m.M
	if y == aJ {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aL == 0 {
		goto U
	}
	if aK == 0 {
		bL = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bL, 16798079)
		a = m.M
		goto c
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aL
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = N
	*(*int32)(unsafe.Add(a, uint32(b+16))) = y
	bN = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(bN)>>7) & 1
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k < z {
		goto W
	}
	aM = z
X:
	if k < 0 {
		goto Y
	}
	O = aM
Z:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y + N*O
	if j < z {
		goto aa
	}
	aN = z
ab:
	if j < 0 {
		goto ac
	}
	P = aN
ad:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y + N*P
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aO + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = O
	*(*int32)(unsafe.Add(a, uint32(b+76))) = P
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	Q = n
	goto h
U:
	if aK < 1 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bM, 16798130)
	a = m.M
	goto c
W:
	aM = k
	goto X
Y:
	O = 0
	goto Z
aa:
	aN = j
	goto ab
ac:
	P = 0
	goto ad
af:
	i = Fn2348(m, b, 16875597)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	if a1 != 0 {
		goto q
	}
	Fn2323(m, b)
	a = m.M
q:
	if i != 0 {
		goto ag
	}
	c = 0
	goto a
T:
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = B
	aY = b + -4
	bR = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | bR&3
	aZ = aU + 3824
	bS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bS + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = B
	goto af
ag:
	bT = 19619644
	h = Fn4588(m, 19607584)
	a = m.M
	if h == 0 {
		goto ah
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = i
	a3 = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = a3 + 1
aj:
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+3836)))
	a6 = a5 + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	S = h + -8
	*(*int32)(unsafe.Add(a, uint32(a7))) = S
	a8 = h + -4
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 | bU&3
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bT
	a9 = a4 + 3824
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6))) = S
ah:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		c = h
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		c = h
		goto a
	}
	bc = i
	bd = h
	goto i
}
func Fn8354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var am, e, b, u, y, an, z, ao, n, ap, A, B, i, f, aq, C int32
	var ar, D, o, as, E, F, j, g, at, G, c, au, av, aw, H, I int32
	var J, ax, K, ay, L, az, aA, N, O, P, Q, R, S, aB, p, T int32
	var aC, k, aD, U, V, aE, d, aF, q, aG, W, X, v, Y, Z, w int32
	var aa, ab, r, ac, ad, aH, aI, ae, af, aJ, aK, x, ag, aL, aM, ah int32
	var ai, s, aN, aj, ak, l, h, aO, al, aP, aQ, t int32
	var aR int64
	_, _, _, _, _, _, _, _, _, _, _ = an, ap, aq, as, at, av, aA, aK, aL, aN, aO
	am = m.G0
	e = am - 16
	m.G0 = e
	b = l0 + 36
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u != 0 {
		goto m
	}
	y = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	if u != 0 {
		an = Fn5057(m, b, -1, 1)
		a = m.M
	}
	z = l0 + 32
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao == 1 {
		goto o
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ap = base.B2i32(n == 1)
	if n == 1 {
		goto p
	}
	A = n
q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	if n == 1 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if B&1 == 0 {
		goto e
	}
	i = B
r:
	if i&2 == 0 {
		goto s
	}
	Fn5157(m, b, 1905, b)
	a = m.M
d:
	ar = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4467(m, ar, 16925356)
	a = m.M
	t = -1
a:
	m.G0 = e + 16
	return t
m:
	y = u
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	D = l0 + 36
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	as = base.B2i32(o == 1)
	if o == 1 {
		goto t
	}
	E = o
u:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	if o == 1 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if F&1 == 0 {
		goto g
	}
	j = F
v:
	if j&2 == 0 {
		goto w
	}
	Fn5157(m, b, 1905, b)
	a = m.M
f:
	c = Fn2575(m, 24)
	a = m.M
	if c != 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = Fn1228(m, au)
	a = m.M
b:
	ae = -1
	af = l0 + 38
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aJ == 4 {
		t = ae
		goto a
	}
	aK = Fn5066(m, af, 4155, l0)
	a = m.M
	t = ae
	goto a
p:
	A = 0
	goto q
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto e
s:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aq = base.B2i32(f == i&255)
	if f == i&255 {
		goto z
	}
	C = f
A:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	if f == i&255 {
		goto d
	}
	if f&1 != 0 {
		i = f
		goto r
	}
	goto y
z:
	C = 0
	goto A
t:
	E = 0
	goto u
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto g
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	at = base.B2i32(g == j&255)
	if g == j&255 {
		goto C
	}
	G = g
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
	if g == j&255 {
		goto f
	}
	if g&1 != 0 {
		j = g
		goto v
	}
	goto B
C:
	G = 0
	goto D
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if x != 0 {
		goto F
	}
	ag = 1
G:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ag)
	if x != 0 {
		aL = Fn5057(m, b, -1, 1)
		a = m.M
	}
	aR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = aR
	*(*int64)(unsafe.Add(a, uint32(l0+28))) = 12884901889
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = aM
	ah = 0
	ai = l0 + 36
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aN = base.B2i32(s == 1)
	if s == 1 {
		goto H
	}
	aj = s
I:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	if s == 1 {
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ak&1 == 0 {
		goto i
	}
	l = ak
J:
	if l&2 == 0 {
		goto K
	}
	Fn5157(m, b, 1905, b)
	a = m.M
h:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aQ)
	if uint32(aP) < 2 {
		goto L
	}
	Fn5158(m, p)
	a = m.M
L:
	t = ah
	goto a
x:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	if l4 != 0 {
		goto M
	}
	H = 3
N:
	I = Fn5298(m, aw, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto O
	}
	Fn2578(m, c)
	a = m.M
	J = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if K == J {
		L = J
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = ay
P:
	if L != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = Fn1228(m, az)
	a = m.M
	goto b
M:
	H = 6
	goto N
O:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l2
	if l3 == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < P {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + 1
j:
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(c+Q))) = l0
	R = 12
	*(*int32)(unsafe.Add(a, uint32(c+R))) = l3
	S = l0 + 40
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
	p = c + 20
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(T)
	aC = m.G0
	k = aC - Q
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	aD = Fn5692(m, 4154, c, k+R)
	a = m.M
	if aD != 0 {
		V = -1
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = U
	*(*int64)(unsafe.Add(a, uint32(e+8))) = base.I64_extend_i32_u(U)
	V = 0
S:
	m.G0 = k + 16
	if V == 0 {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn5277(m, aE)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = m.G0
	q = aF - 16
	m.G0 = q
	if d == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == aG {
		goto U
	}
	W = 0
	Fn5280(m, d, W, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if d != X+114856 {
		goto V
	}
	base.MemoryCopy(m, d, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(X+3700))) = d
W:
	m.G0 = q + 16
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto k
	}
	Fn2323(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		goto l
	}
	Fn2323(m, w)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if r == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto c
	}
	Fn2323(m, r)
	a = m.M
c:
	aH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Fn8355(m, aH)
	a = m.M
	Fn2578(m, c)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4467(m, aI, 16932289)
	a = m.M
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	Fn5249(m, 16890179, 16788511, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn5245(m, 16890179, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2578(m, d)
	a = m.M
	goto W
F:
	ag = x
	goto G
H:
	aj = ah
	goto I
i:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	goto i
K:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aO = base.B2i32(h == l&255)
	if h == l&255 {
		goto Y
	}
	al = h
Z:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(al)
	if h == l&255 {
		goto h
	}
	if h&1 != 0 {
		l = h
		goto J
	}
	goto X
Y:
	al = 0
	goto Z
}
func Fn8417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, f, ao, ap, aq, ar, j, as, k, at, au, z, av, l, aw, q int32
	var ax, A, B, r, C, D, ay, s, az, E, aA, aB, aC, aD, t, aE int32
	var aF, n, o, aG, aH, F, g, G, H, I, J, K, u, L, aI, N int32
	var aJ, e, h, d, O, P, Q, R, v, S, aK, T, aL, i, U, V int32
	var aM, c, W, X, w, Y, Z, aa, ab, ac, p, aN, x, ad, ae, y int32
	var af, ag, ah, ai, aj, ak, al, am, b int32
	_ = aD
	an = m.G0
	f = an - 16
	m.G0 = f
	ao = 148
	ap = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	aq = *(*int32)(unsafe.Add(a, _consts[153]))
	if ap != aq {
		goto b
	}
	if l1 != 0 {
		goto m
	}
	j = 0
n:
	if l2 == 0 {
		k = j
		goto c
	}
	if j != 0 {
		k = j
		goto c
	}
	as = Fn2345(m, l2)
	a = m.M
	k = as
c:
	if k < 1 {
		goto o
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, au, 16925175)
	a = m.M
	b = at
a:
	m.G0 = f + 16
	return b
b:
	z = 19917852
	av = m.G0
	l = av - 16
	m.G0 = l
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aw&2 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if q == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if ax == z {
		t = q
		goto e
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if B < 2 {
		goto d
	}
	r = A + 20
	C = B + -1
q:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if ay&2 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(D+448)))
	if s == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if az == z {
		t = s
		goto e
	}
f:
	E = C + -1
	if E != 0 {
		r = r + 4
		C = E
		goto q
	}
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = Fn4454(m, aC, 16899538, l)
	a = m.M
	t = aB
e:
	m.G0 = l + 16
	aE = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aF = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	if o == aF {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60]))) = aH + -1
	Fn2386(m, o)
	a = m.M
	g = o
s:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	u = g + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	L = g + -4
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aI&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = G
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = G
	N = H + 3824
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = u
	e = g
t:
	if e != 0 {
		goto u
	}
	b = 0
	goto a
m:
	ar = Fn2345(m, l1)
	a = m.M
	j = ar
	goto n
o:
	if k == 0 {
		goto b
	}
	b = 0
	goto a
u:
	h = 0
	d = Fn2863(m, 19634640, h)
	a = m.M
	if d == h {
		i = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = d + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	S = d + -4
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | aK&3
	T = O + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = v
	i = d
v:
	if i != 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = h
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = h
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = h
	goto a
r:
	F = Fn4588(m, 19611248)
	a = m.M
	if F != 0 {
		g = F
		goto s
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto t
w:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if c != 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		b = w
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		b = w
		goto a
	}
	Fn2323(m, i)
	a = m.M
	b = w
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = i
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	if l1 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	if l2 == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ab {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab + 1
i:
	ac = 12
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = l2
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	aN = Fn8418(m, c, aE, f+ac, f+8)
	a = m.M
	if aN < p {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	if ae != 0 {
		goto j
	}
	Fn2323(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		am = c
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	if ag == 0 {
		ak = c
		al = y
		goto l
	}
	b = c
	goto a
k:
	b = am
	goto a
l:
	Fn2323(m, al)
	a = m.M
	am = ak
	goto k
y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		b = p
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = 0
	if ai != 0 {
		b = aj
		goto a
	}
	ak = aj
	al = c
	goto l
}
func Fn8705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var i, I, e, q, r, s, J, t, u, v, f, w, x, j, K, b int32
	var y, k, z, l, L, N, g, O, P, Q, R, S, T, U, V, W int32
	var X, A, B, Y, Z, n, o, aa, ab, ac, ad, ae, af, C, c, ag int32
	var D, ah, p, E, F, G, ai, h, aj, ak, al, am, d int32
	var H int64
	_ = ae
	i = -6
	if l6 == 0 {
		d = i
		goto a
	}
	if l7 != 56 {
		d = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	if I&255 != 49 {
		d = i
		goto a
	}
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q != 0 {
		s = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	r = 4449
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	s = r
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4450
d:
	if -1 < l3 {
		goto e
	}
	if uint32(l3) < 4294967281 {
		d = e
		goto a
	}
	t = 0
	u = t - l3
	v = t
f:
	f = u
	w = 1
	x = v
g:
	if 4 < uint32(l5) {
		d = e
		goto a
	}
	if l1 == -1 {
		goto h
	}
	j = l1
i:
	if 9 < uint32(j) {
		d = e
		goto a
	}
	if l2 != 8 {
		d = e
		goto a
	}
	if uint32(l4+-10) < 4294967287 {
		d = e
		goto a
	}
	if uint32(f+-16) < 4294967288 {
		d = e
		goto a
	}
	if base.B2i32(f == 8)&w != 0 {
		d = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, K, 1, 5828)
	a = m.M
	if b == 0 {
		d = -4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4 + 7
	y = int32(128) << (uint(l4) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if f == 8 {
		goto j
	}
	k = f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	z = -1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = int32(int64(y) + int64(z))
	l = int32(1) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	L = base.I32_div_u_s((l4+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = int32(int64(l) + int64(z))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, N, l, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, R, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, V, g)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	B = int32(64) << (uint(l4) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = B
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, Y, B, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o << (uint(g) % 32)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == A {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto b
	}
	if n != 0 {
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	ad = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = Fn8706(m, l0)
	a = m.M
	return -4
a:
	return d
e:
	if !(16 <= uint32(l3)) {
		f = l3
		w = 0
		x = 1
		goto g
	}
	u = l3 + -16
	v = 2
	goto f
h:
	j = 6
	goto i
j:
	k = 9
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	af = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = n + o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = o*3 + -3
	C = Fn8708(m, l0)
	a = m.M
	if C != 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag << (uint(D) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+76))
	p = ah<<(uint(D)%32) + -2
	E = *(*int32)(unsafe.Add(a, uint32(c)+68))
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(p+E))) = uint16(F)
	if p == F {
		goto n
	}
	base.MemoryFill(m, E, int32(0), p)
n:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = G
	H = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = G
	ai = *(*int32)(unsafe.Add(a, uint32(c)+132))
	h = ai * 12
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[158]))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aj
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[159]))))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ak
	al = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[160]))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = al
	am = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = am
m:
	d = C
	goto a
}
func Fn8848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, G, s, t, H, I, u, ay, az, aA, J, K, aB, aC, aD int32
	var L, N, aE, aF, aG, O, P, aH, aI, aJ, Q, v, w, R, S, x int32
	var aK, aL, aM, T, U, aN, aO, aP, V, W, aQ, aR, aS, X, Y, aT int32
	var aU, aV, Z, k, y, aW, c, aX, aY, aZ, g, l, z, a0, a1, aa int32
	var ab, ac, ad, ae, A, af, ag, ah, B, a2, d, ai, a3, a4, a5, h int32
	var n, C, a6, a7, aj, ak, al, am, an, a8, o, D, a9, e, ba, bb int32
	var bc, i, p, E, bd, be, ao, ap, aq, ar, q, bf, f, as, bg, bh int32
	var bi, j, r, F, bj, bk, at, au, av, aw, bl int32
	var bm, bn, bo, bp, bq, br int64
	_, _, _, _ = a1, a7, be, bk
	ax = m.G0
	b = ax - 640
	m.G0 = b
	G = 144
	base.MemoryFill(m, b+496, int32(0), G)
	if uint32(G) < uint32(l2) {
		goto v
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b+496, l1, l2)
e:
	base.MemoryFill(m, b+352, int32(54), int32(144))
	s = -144
w:
	t = b + 352 + s
	H = 144
	I = t + H
	u = b + 496 + s
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u+H))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aA = ay ^ az
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aA)
	J = 145
	K = t + J
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u+J))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aD = aB ^ aC
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aD)
	L = 146
	N = t + L
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+L))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aG = aE ^ aF
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aG)
	O = 147
	P = t + O
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+O))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aJ)
	Q = s + 4
	if Q != 0 {
		s = Q
		goto w
	}
	base.MemoryFill(m, b+208, int32(92), int32(144))
	v = -144
x:
	w = b + 208 + v
	R = 144
	S = w + R
	x = b + 496 + v
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x+R))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aM)
	T = 145
	U = w + T
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x+T))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aP)
	V = 146
	W = w + V
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+V))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aS)
	X = 147
	Y = w + X
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x+X))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aV)
	Z = v + 4
	if Z != 0 {
		v = Z
		goto x
	}
	base.MemoryFill(m, b, int32(0), int32(200))
	if l4 != 0 {
		goto y
	}
	Fn8798(m, 9, b, b+352, 144)
	a = m.M
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = a8
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	base.MemoryFill(m, b, int32(0), int32(200))
	o = b + 208
	D = 1
	a9 = m.G0
	e = a9 - 288
	m.G0 = e
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	bc = base.I32_div_u_s(D*ba, bb)
	i = 0
	p = o
	E = o
A:
	if uint32(bc) <= uint32(i) {
		goto B
	}
	base.MemoryFill(m, e+32, int32(0), int32(256))
	switch D {
	case 0, 5:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(e))) = 16938329
	bd = *(*int32)(unsafe.Add(a, _consts[89]))
	be = Fn9489(m, bd, 17035231, e)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8811(m, b+496, l1, l2)
	a = m.M
	goto e
y:
	k = b + 352
	y = 1
	aW = m.G0
	c = aW - 288
	m.G0 = c
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	aZ = base.I32_div_u_s(y*aX, aY)
	g = 0
	l = k
	z = k
H:
	if uint32(aZ) <= uint32(g) {
		goto I
	}
	base.MemoryFill(m, c+32, int32(0), int32(256))
	switch y {
	case 0, 5:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938329
	a0 = *(*int32)(unsafe.Add(a, _consts[89]))
	a1 = Fn9489(m, a0, 17035231, c)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ae = 144
	A = base.I32_div_u_s(l4, ae)
	af = A + -1
	ag = l4 - A*ae
	ah = base.B2i32(143 < uint32(l4)) & base.B2i32(ag == 0)
	if ah != 0 {
		goto P
	}
	B = A
Q:
	a2 = m.G0
	d = a2 - 288
	m.G0 = d
	ai = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	a5 = base.I32_div_u_s(B*a3, a4)
	h = 0
	n = l3
	C = l3
R:
	if uint32(a5) <= uint32(h) {
		goto S
	}
	base.MemoryFill(m, d+32, int32(0), int32(256))
	switch ai {
	case 0, 5:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(d))) = 16938329
	a6 = *(*int32)(unsafe.Add(a, _consts[89]))
	a7 = Fn9489(m, a6, 17035231, d)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 288
	goto O
a:
	Fn8797(m, c+32, b)
	a = m.M
	g = g + 1
	l = l + 136
	z = z + 144
	goto H
Y:
	base.MemoryCopy(m, c+32, l, int32(136))
	goto a
f:
	base.MemoryCopy(m, c+32, ad, int32(168))
	goto a
N:
	ad = k + g*168
	goto f
g:
	base.MemoryCopy(m, c+32, ac, int32(72))
	goto a
M:
	ac = k + g*72
	goto g
h:
	base.MemoryCopy(m, c+32, ab, int32(104))
	goto a
L:
	ab = k + g*104
	goto h
i:
	base.MemoryCopy(m, c+32, aa, int32(144))
	goto a
K:
	aa = z
	goto i
J:
	switch y {
	default:
		goto Y
	case 1:
		aa = k + g*136
		goto i
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
	}
	ad = l
	goto f
aa:
	ac = l
	goto g
Z:
	ab = l
	goto h
P:
	B = af
	goto Q
ab:
	if ah != 0 {
		goto ac
	}
	an = ag
ad:
	Fn8798(m, 9, b, l3+B*144, an)
	a = m.M
	goto z
S:
	m.G0 = d + 288
	goto ab
b:
	Fn8797(m, d+32, b)
	a = m.M
	h = h + 1
	n = n + 136
	C = C + 144
	goto R
ae:
	base.MemoryCopy(m, d+32, n, int32(136))
	goto b
j:
	base.MemoryCopy(m, d+32, am, int32(168))
	goto b
X:
	am = l3 + h*168
	goto j
k:
	base.MemoryCopy(m, d+32, al, int32(72))
	goto b
W:
	al = l3 + h*72
	goto k
l:
	base.MemoryCopy(m, d+32, ak, int32(104))
	goto b
V:
	ak = l3 + h*104
	goto l
m:
	base.MemoryCopy(m, d+32, aj, int32(144))
	goto b
U:
	aj = C
	goto m
T:
	switch ai {
	default:
		goto ae
	case 1:
		aj = l3 + h*136
		goto m
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
	}
	am = n
	goto j
ag:
	al = n
	goto k
af:
	ak = n
	goto l
ac:
	an = af*-144 + l4
	goto ad
ah:
	q = b + 352
	bf = m.G0
	f = bf - 288
	m.G0 = f
	as = 1
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	bi = base.I32_div_u_s(0*bg, bh)
	j = 0
	r = q
	F = q
ai:
	if uint32(bi) <= uint32(j) {
		goto aj
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch as {
	case 0, 5:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(f))) = 16938329
	bj = *(*int32)(unsafe.Add(a, _consts[89]))
	bk = Fn9489(m, bj, 17035231, f)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = e + 288
	goto ah
c:
	Fn8797(m, e+32, b)
	a = m.M
	i = i + 1
	p = p + 136
	E = E + 144
	goto A
ap:
	base.MemoryCopy(m, e+32, p, int32(136))
	goto c
n:
	base.MemoryCopy(m, e+32, ar, int32(168))
	goto c
G:
	ar = o + i*168
	goto n
o:
	base.MemoryCopy(m, e+32, aq, int32(72))
	goto c
F:
	aq = o + i*72
	goto o
p:
	base.MemoryCopy(m, e+32, ap, int32(104))
	goto c
E:
	ap = o + i*104
	goto p
q:
	base.MemoryCopy(m, e+32, ao, int32(144))
	goto c
D:
	ao = E
	goto q
C:
	switch D {
	default:
		goto ap
	case 1:
		ao = o + i*136
		goto q
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
	}
	ar = p
	goto n
ar:
	aq = p
	goto o
aq:
	ap = p
	goto p
as:
	Fn8798(m, 9, b, b+352, 28)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bl
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 640
	return
aj:
	m.G0 = f + 288
	goto as
d:
	Fn8797(m, f+32, b)
	a = m.M
	j = j + 1
	r = r + 136
	F = F + 144
	goto ai
at:
	base.MemoryCopy(m, f+32, r, int32(136))
	goto d
r:
	base.MemoryCopy(m, f+32, aw, int32(168))
	goto d
ao:
	aw = q + j*168
	goto r
s:
	base.MemoryCopy(m, f+32, av, int32(72))
	goto d
an:
	av = q + j*72
	goto s
t:
	base.MemoryCopy(m, f+32, au, int32(104))
	goto d
am:
	au = q + j*104
	goto t
u:
	base.MemoryCopy(m, f+32, at, int32(144))
	goto d
al:
	at = F
	goto u
ak:
	switch as {
	default:
		goto at
	case 1:
		at = q + j*136
		goto u
	case 2:
		goto au
	case 3:
		goto av
	case 4:
	}
	aw = r
	goto r
av:
	av = r
	goto s
au:
	au = r
	goto t
}
func Fn8849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, F, s, t, G, H, u, ay, az, aA, I, J, aB, aC, aD int32
	var K, L, aE, aF, aG, N, O, aH, aI, aJ, P, v, w, Q, R, x int32
	var aK, aL, aM, S, T, aN, aO, aP, U, V, aQ, aR, aS, W, X, aT int32
	var aU, aV, Y, k, Z, aW, c, aX, aY, aZ, g, l, y, a0, a1, aa int32
	var ab, ac, ad, ae, z, af, ag, ah, A, ai, a2, d, a3, a4, a5, h int32
	var n, B, a6, a7, aj, ak, al, am, an, o, ao, a8, e, a9, ba, bb int32
	var i, p, C, bc, bd, ap, aq, ar, as, q, D, be, f, bf, bg, bh int32
	var j, r, E, bi, bj, at, au, av, aw int32
	var bk, bl, bm, bn, bo, bp, bq, br int64
	_, _, _, _ = a1, a7, bd, bj
	ax = m.G0
	b = ax - 640
	m.G0 = b
	F = 136
	base.MemoryFill(m, b+496, int32(0), F)
	if uint32(F) < uint32(l2) {
		goto v
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b+496, l1, l2)
e:
	base.MemoryFill(m, b+352, int32(54), int32(136))
	s = -136
w:
	t = b + 352 + s
	G = 136
	H = t + G
	u = b + 496 + s
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u+G))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aA = ay ^ az
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aA)
	I = 137
	J = t + I
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u+I))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aD = aB ^ aC
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aD)
	K = 138
	L = t + K
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+K))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aG = aE ^ aF
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aG)
	N = 139
	O = t + N
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+N))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aJ)
	P = s + 4
	if P != 0 {
		s = P
		goto w
	}
	base.MemoryFill(m, b+208, int32(92), int32(136))
	v = -136
x:
	w = b + 208 + v
	Q = 136
	R = w + Q
	x = b + 496 + v
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x+Q))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aM)
	S = 137
	T = w + S
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x+S))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aP)
	U = 138
	V = w + U
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+U))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aS)
	W = 139
	X = w + W
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x+W))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aV)
	Y = v + 4
	if Y != 0 {
		v = Y
		goto x
	}
	base.MemoryFill(m, b, int32(0), int32(200))
	if l4 != 0 {
		goto y
	}
	Fn8798(m, 8, b, b+352, 136)
	a = m.M
z:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	base.MemoryFill(m, b, int32(0), int32(200))
	o = b + 208
	ao = 0
	a8 = m.G0
	e = a8 - 288
	m.G0 = e
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	bb = base.I32_div_u_s(1*a9, ba)
	i = 0
	p = o
	C = o
A:
	if uint32(bb) <= uint32(i) {
		goto B
	}
	base.MemoryFill(m, e+32, int32(0), int32(256))
	switch ao {
	case 0, 5:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(e))) = 16938329
	bc = *(*int32)(unsafe.Add(a, _consts[89]))
	bd = Fn9489(m, bc, 17035231, e)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8812(m, b+496, l1, l2)
	a = m.M
	goto e
y:
	k = b + 352
	Z = 0
	aW = m.G0
	c = aW - 288
	m.G0 = c
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	aZ = base.I32_div_u_s(1*aX, aY)
	g = 0
	l = k
	y = k
H:
	if uint32(aZ) <= uint32(g) {
		goto I
	}
	base.MemoryFill(m, c+32, int32(0), int32(256))
	switch Z {
	case 0, 5:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938329
	a0 = *(*int32)(unsafe.Add(a, _consts[89]))
	a1 = Fn9489(m, a0, 17035231, c)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ae = 136
	z = base.I32_div_u_s(l4, ae)
	af = z + -1
	ag = l4 - z*ae
	ah = base.B2i32(135 < uint32(l4)) & base.B2i32(ag == 0)
	if ah != 0 {
		goto P
	}
	A = z
Q:
	ai = 0
	a2 = m.G0
	d = a2 - 288
	m.G0 = d
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	a5 = base.I32_div_u_s(A*a3, a4)
	h = 0
	n = l3
	B = l3
R:
	if uint32(a5) <= uint32(h) {
		goto S
	}
	base.MemoryFill(m, d+32, int32(0), int32(256))
	switch ai {
	case 0, 5:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(d))) = 16938329
	a6 = *(*int32)(unsafe.Add(a, _consts[89]))
	a7 = Fn9489(m, a6, 17035231, d)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 288
	goto O
a:
	Fn8797(m, c+32, b)
	a = m.M
	g = g + 1
	l = l + 136
	y = y + 144
	goto H
Y:
	base.MemoryCopy(m, c+32, l, int32(136))
	goto a
f:
	base.MemoryCopy(m, c+32, ad, int32(168))
	goto a
N:
	ad = k + g*168
	goto f
g:
	base.MemoryCopy(m, c+32, ac, int32(72))
	goto a
M:
	ac = k + g*72
	goto g
h:
	base.MemoryCopy(m, c+32, ab, int32(104))
	goto a
L:
	ab = k + g*104
	goto h
i:
	base.MemoryCopy(m, c+32, aa, int32(144))
	goto a
K:
	aa = y
	goto i
J:
	switch Z {
	default:
		goto Y
	case 1:
		aa = k + g*136
		goto i
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
	}
	ad = l
	goto f
aa:
	ac = l
	goto g
Z:
	ab = l
	goto h
P:
	A = af
	goto Q
ab:
	if ah != 0 {
		goto ac
	}
	an = ag
ad:
	Fn8798(m, 8, b, l3+A*136, an)
	a = m.M
	goto z
S:
	m.G0 = d + 288
	goto ab
b:
	Fn8797(m, d+32, b)
	a = m.M
	h = h + 1
	n = n + 136
	B = B + 144
	goto R
ae:
	base.MemoryCopy(m, d+32, n, int32(136))
	goto b
j:
	base.MemoryCopy(m, d+32, am, int32(168))
	goto b
X:
	am = l3 + h*168
	goto j
k:
	base.MemoryCopy(m, d+32, al, int32(72))
	goto b
W:
	al = l3 + h*72
	goto k
l:
	base.MemoryCopy(m, d+32, ak, int32(104))
	goto b
V:
	ak = l3 + h*104
	goto l
m:
	base.MemoryCopy(m, d+32, aj, int32(144))
	goto b
U:
	aj = B
	goto m
T:
	switch ai {
	default:
		goto ae
	case 1:
		aj = l3 + h*136
		goto m
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
	}
	am = n
	goto j
ag:
	al = n
	goto k
af:
	ak = n
	goto l
ac:
	an = af*-136 + l4
	goto ad
ah:
	q = b + 352
	D = 0
	be = m.G0
	f = be - 288
	m.G0 = f
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	bh = base.I32_div_u_s(D*bf, bg)
	j = 0
	r = q
	E = q
ai:
	if uint32(bh) <= uint32(j) {
		goto aj
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch D {
	case 0, 5:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(f))) = 16938329
	bi = *(*int32)(unsafe.Add(a, _consts[89]))
	bj = Fn9489(m, bi, 17035231, f)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = e + 288
	goto ah
c:
	Fn8797(m, e+32, b)
	a = m.M
	i = i + 1
	p = p + 136
	C = C + 144
	goto A
ap:
	base.MemoryCopy(m, e+32, p, int32(136))
	goto c
n:
	base.MemoryCopy(m, e+32, as, int32(168))
	goto c
G:
	as = o + i*168
	goto n
o:
	base.MemoryCopy(m, e+32, ar, int32(72))
	goto c
F:
	ar = o + i*72
	goto o
p:
	base.MemoryCopy(m, e+32, aq, int32(104))
	goto c
E:
	aq = o + i*104
	goto p
q:
	base.MemoryCopy(m, e+32, ap, int32(144))
	goto c
D:
	ap = C
	goto q
C:
	switch ao {
	default:
		goto ap
	case 1:
		ap = o + i*136
		goto q
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
	}
	as = p
	goto n
ar:
	ar = p
	goto o
aq:
	aq = p
	goto p
as:
	Fn8798(m, 8, b, b+352, 32)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 640
	return
aj:
	m.G0 = f + 288
	goto as
d:
	Fn8797(m, f+32, b)
	a = m.M
	j = j + 1
	r = r + 136
	E = E + 144
	goto ai
at:
	base.MemoryCopy(m, f+32, r, int32(136))
	goto d
r:
	base.MemoryCopy(m, f+32, aw, int32(168))
	goto d
ao:
	aw = q + j*168
	goto r
s:
	base.MemoryCopy(m, f+32, av, int32(72))
	goto d
an:
	av = q + j*72
	goto s
t:
	base.MemoryCopy(m, f+32, au, int32(104))
	goto d
am:
	au = q + j*104
	goto t
u:
	base.MemoryCopy(m, f+32, at, int32(144))
	goto d
al:
	at = E
	goto u
ak:
	switch D {
	default:
		goto at
	case 1:
		at = q + j*136
		goto u
	case 2:
		goto au
	case 3:
		goto av
	case 4:
	}
	aw = r
	goto r
av:
	av = r
	goto s
au:
	au = r
	goto t
}
func Fn8888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, s, P, Q, t, u, c, v, w, R, x, y, z, A, B int32
	var C, S, T, d, e, D, U, V, W, f, E, F, X, k, Y, Z int32
	var l, aa, h, ab, ac, ad, n, ae, o, g int32
	var G, H, I, p, J, af, q, i, r, j int64
	var K, ag, L, N float32
	_, _, _ = R, W, aa
	O = m.G0
	b = O - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	P = *(*int32)(unsafe.Add(a, uint32(s+4)))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, l2, b+44)
	a = m.M
	switch Q + 2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		n = l1
	case 16:
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4467
	ae = Fn8989(m, l0, n, l2, l3)
	a = m.M
	g = ae
a:
	m.G0 = b + 48
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	g = 0
	goto a
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if ad == 0 {
		o = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = l1
	g = 6
	goto a
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if ac == 0 {
		o = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = l1
	g = 5
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = -1
	c = l0
g:
	v = u + 1
	w = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if w != 0 {
		u = v
		c = w
		goto g
	}
	R = base.B2i32(l0 == c)
	if l0 == c {
		goto h
	}
	x = 568
i:
	G = *(*int64)(unsafe.Add(a, uint32(c+x)))
	y = t - l1
	H = base.I64_extend_i32_s(y)
	if uint64(H^-1) < uint64(G) {
		goto j
	}
	z = c + 560
	A = c + 568
	if l0 == c {
		goto k
	}
	B = A
l:
	*(*int64)(unsafe.Add(a, uint32(B))) = G + H
	I = *(*int64)(unsafe.Add(a, uint32(A)))
	p = *(*int64)(unsafe.Add(a, uint32(z)))
	J = I + p
	if p == 0 {
		goto m
	}
	K = base.F32_div(base.F32_convert_i64_u(J), base.F32_convert_i64_u(p))
n:
	af = *(*int64)(unsafe.Add(a, uint32(c+584)))
	if uint64(J) < uint64(af) {
		C = 0
		goto o
	}
	ag = *(*float32)(unsafe.Add(a, uint32(c+580)))
	C = base.F32_le(K, ag) ^ 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if uint32(S) < 2 {
		goto p
	}
	T = m.G0
	d = T - 48
	m.G0 = d
	e = c
q:
	D = *(*int32)(unsafe.Add(a, uint32(e+516)))
	if D != 0 {
		e = D
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+576)))
	if U == 0 {
		goto r
	}
	q = *(*int64)(unsafe.Add(a, uint32(e+568)))
	i = *(*int64)(unsafe.Add(a, uint32(e+560)))
	if i == 0 {
		goto s
	}
	L = base.F32_div(base.F32_convert_i64_u(q+i), base.F32_convert_i64_u(i))
t:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 17038680
	*(*float64)(unsafe.Add(a, uint32(d+24))) = base.F64_promote_f32(L)
	*(*int64)(unsafe.Add(a, uint32(d+16))) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	V = *(*int32)(unsafe.Add(a, _consts[89]))
	W = Fn9489(m, V, 16832426, d)
	a = m.M
r:
	m.G0 = d + 48
	Fn8973(m, c, v, l1, t, y, 3475, 0)
	a = m.M
p:
	if C == 0 {
		goto u
	}
j:
	f = l0
v:
	E = *(*int32)(unsafe.Add(a, uint32(f+516)))
	if E != 0 {
		f = E
		goto v
	}
	F = 43
	X = *(*int32)(unsafe.Add(a, uint32(f+576)))
	if X == 0 {
		g = F
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(f+568)))
	j = *(*int64)(unsafe.Add(a, uint32(f+560)))
	if j == 0 {
		goto w
	}
	N = base.F32_div(base.F32_convert_i64_u(r+j), base.F32_convert_i64_u(j))
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(N)
	k = 16
	*(*int64)(unsafe.Add(a, uint32(b+k))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Y = *(*int32)(unsafe.Add(a, _consts[89]))
	Z = m.G0
	l = Z - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	aa = Fn9572(m, Y, 16832426, b)
	a = m.M
	m.G0 = l + k
	g = F
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h != l2 {
		n = h
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if ab != 0 {
		n = h
		goto c
	}
	o = h
	goto b
h:
	x = 560
	goto i
k:
	B = z
	goto l
m:
	K = base.F32_div(base.F32_convert_i64_u(I+22), float32(22))
	goto n
s:
	L = base.F32_div(base.F32_convert_i64_u(q+22), float32(22))
	goto t
w:
	N = base.F32_div(base.F32_convert_i64_u(r+22), float32(22))
	goto x
}
func Fn8890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, s, S, e, T, t, u, c, v, w, U, x, y, z, A int32
	var B, C, V, W, d, f, D, X, Y, Z, g, E, F, aa, k, ab int32
	var ac, l, ad, G, H, ae, af, n, o, ag, ah, ai, I, aj, h int32
	var J, K, L, p, N, ak, q, i, r, j int64
	var O, al, P, Q float32
	_, _, _ = U, Z, ad
	R = m.G0
	b = R - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	e = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, l2, b+44)
	a = m.M
	if 0 < e {
		goto d
	}
	if e == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if T&255 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	h = 0
a:
	m.G0 = b + 48
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4458
	ag = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	I = 0
	aj = Fn8953(m, l0, ag, n, l2, o, ah, l3, base.B2i32(ai == I), 1, I)
	a = m.M
	h = aj
	goto a
d:
	if e != 14 {
		n = l1
		o = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = -1
	c = l0
e:
	v = u + 1
	w = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if w != 0 {
		u = v
		c = w
		goto e
	}
	U = base.B2i32(l0 == c)
	if l0 == c {
		goto f
	}
	x = 568
g:
	J = *(*int64)(unsafe.Add(a, uint32(c+x)))
	y = t - l1
	K = base.I64_extend_i32_s(y)
	if uint64(K^-1) < uint64(J) {
		goto h
	}
	z = c + 560
	A = c + 568
	if l0 == c {
		goto i
	}
	B = A
j:
	*(*int64)(unsafe.Add(a, uint32(B))) = J + K
	L = *(*int64)(unsafe.Add(a, uint32(A)))
	p = *(*int64)(unsafe.Add(a, uint32(z)))
	N = L + p
	if p == 0 {
		goto k
	}
	O = base.F32_div(base.F32_convert_i64_u(N), base.F32_convert_i64_u(p))
l:
	ak = *(*int64)(unsafe.Add(a, uint32(c+584)))
	if uint64(N) < uint64(ak) {
		C = 0
		goto m
	}
	al = *(*float32)(unsafe.Add(a, uint32(c+580)))
	C = base.F32_le(O, al) ^ 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if uint32(V) < 2 {
		goto n
	}
	W = m.G0
	d = W - 48
	m.G0 = d
	f = c
o:
	D = *(*int32)(unsafe.Add(a, uint32(f+516)))
	if D != 0 {
		f = D
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+576)))
	if X == 0 {
		goto p
	}
	q = *(*int64)(unsafe.Add(a, uint32(f+568)))
	i = *(*int64)(unsafe.Add(a, uint32(f+560)))
	if i == 0 {
		goto q
	}
	P = base.F32_div(base.F32_convert_i64_u(q+i), base.F32_convert_i64_u(i))
r:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 17038680
	*(*float64)(unsafe.Add(a, uint32(d+24))) = base.F64_promote_f32(P)
	*(*int64)(unsafe.Add(a, uint32(d+16))) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Y = *(*int32)(unsafe.Add(a, _consts[89]))
	Z = Fn9489(m, Y, 16832426, d)
	a = m.M
p:
	m.G0 = d + 48
	Fn8973(m, c, v, l1, t, y, 5410, 0)
	a = m.M
n:
	if C == 0 {
		goto s
	}
h:
	g = l0
t:
	E = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if E != 0 {
		g = E
		goto t
	}
	F = 43
	aa = *(*int32)(unsafe.Add(a, uint32(g+576)))
	if aa == 0 {
		h = F
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(g+568)))
	j = *(*int64)(unsafe.Add(a, uint32(g+560)))
	if j == 0 {
		goto u
	}
	Q = base.F32_div(base.F32_convert_i64_u(r+j), base.F32_convert_i64_u(j))
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(Q)
	k = 16
	*(*int64)(unsafe.Add(a, uint32(b+k))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ab = *(*int32)(unsafe.Add(a, _consts[89]))
	ac = m.G0
	l = ac - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	ad = Fn9572(m, ab, 16832426, b)
	a = m.M
	m.G0 = l + k
	h = F
	goto a
c:
	if 3 <= uint32(e+2) {
		n = l1
		o = e
		goto b
	}
	h = 4 - e
	goto a
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, H, l2, b+44)
	a = m.M
	n = H
	o = af
	goto b
f:
	x = 560
	goto g
i:
	B = z
	goto j
k:
	O = base.F32_div(base.F32_convert_i64_u(L+22), float32(22))
	goto l
q:
	P = base.F32_div(base.F32_convert_i64_u(q+22), float32(22))
	goto r
u:
	Q = base.F32_div(base.F32_convert_i64_u(r+22), float32(22))
	goto v
}
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, k, d, l, f, n, o, p, e, q, r, u, v, s, g, w int32
	var x, y, z, A, B, C, h, D, E, i, F, G, H, t, j, I int32
	var J, c int32
	if !(uint32(l3) < uint32(l4)) {
		return -4
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	k = l3 + 1
	if k != l4 {
		goto g
	}
	d = -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if uint32((l+-3)&255) < 3 {
		c = d
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	n = f + -239
	if 16 < uint32(n) {
		goto d
	}
	if int32(1)<<(uint(n)%32)&98305 == 0 {
		goto d
	}
	if l2 == 0 {
		c = d
		goto b
	}
	if l&255 == 0 {
		goto a
	}
	c = d
b:
	return c
a:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l1+69))))
	t = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0+H<<(uint(t)%32))))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	I = *(*int32)(unsafe.Add(a, uint32(j+l2<<(uint(t)%32))))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, l3, l4, l5)
	a = m.M
	return J
d:
	if f == 0 {
		c = d
		goto b
	}
	if f == 60 {
		c = d
		goto b
	}
	goto a
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = (o<<8 | p) & 65535
	if 65278 < e {
		goto h
	}
	if e == 15360 {
		goto i
	}
	if e != 61371 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if 5 < uint32(q) {
		goto f
	}
	if int32(1)<<(uint(q)%32)&57 != 0 {
		goto a
	}
f:
	r = l3 + 2
	if r != l4 {
		goto j
	}
	return -1
e:
	if o&255 != 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if C == 5 {
		goto a
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	D = *(*int32)(unsafe.Add(a, uint32(h+l2<<2)))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l3, l4, l5)
	a = m.M
	return E
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A != 191 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3 + 3
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	return 14
m:
	if l2 == 0 {
		goto n
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if y&255 == 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3 + 2
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	return 14
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if s == 4 {
		goto o
	}
	if l2 == 0 {
		goto c
	}
	if s != 3 {
		goto c
	}
	goto a
h:
	if e == 65534 {
		goto m
	}
	if e != 65279 {
		goto e
	}
	if l2 == 0 {
		goto p
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if u&255 == 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3 + 2
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	return 14
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	w = *(*int32)(unsafe.Add(a, uint32(g+l2<<2)))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l3, l4, l5)
	a = m.M
	return x
o:
	if l2 != 0 {
		goto a
	}
	goto c
k:
	if l2 != 0 {
		goto a
	}
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l3, l4, l5)
	a = m.M
	c = G
	goto b
}
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, f, k, t, u, l, v, w, x, y, n, z, A, B, C, o int32
	var D, E, F, G, g, p, q, e, b, h, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, i, r, s, c, d int32
	j = 1
	f = l2 - l1
	if !(j <= f) {
		return -1
	}
	k = l0 + 72
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k+t))))
	switch u + -5 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	case 4, 5, 16, 25:
		c = l1
		d = 22
		goto a
	case 17, 19:
		g = j
		goto b
	}
	c = l1
	d = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 28
b:
	p = l1 + g
	q = l2 - p
	if 1 <= q {
		goto h
	}
	return -1
f:
	if 4 <= uint32(f) {
		goto i
	}
	return -2
e:
	if 3 <= uint32(f) {
		goto j
	}
	return -2
d:
	if f == 1 {
		return -2
	}
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if w != 0 {
		c = l1
		d = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if y == 0 {
		c = l1
		d = l
		goto a
	}
	g = 2
	goto b
j:
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if A != 0 {
		c = l1
		d = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if C == 0 {
		c = l1
		d = n
		goto a
	}
	g = 3
	goto b
i:
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if E != 0 {
		c = l1
		d = o
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if G == 0 {
		c = l1
		d = o
		goto a
	}
	g = 4
	goto b
h:
	e = 0
	b = p
	h = q
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k+H))))
	switch I + -5 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		c = b
		d = e
		goto a
	case 13:
		goto g
	case 17, 19, 20, 21, 22:
		i = 1
		goto c
	}
o:
	return -1
c:
	r = b + i
	s = l2 - r
	if 0 < s {
		b = r
		h = s
		goto k
	}
	goto o
n:
	if 4 <= uint32(h) {
		goto p
	}
	return -2
m:
	if 3 <= uint32(h) {
		goto q
	}
	return -2
l:
	if h == 1 {
		return -2
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if K != 0 {
		c = b
		d = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if N == 0 {
		c = b
		d = e
		goto a
	}
	i = 2
	goto c
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if P != 0 {
		c = b
		d = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if R == 0 {
		c = b
		d = e
		goto a
	}
	i = 3
	goto c
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if T != 0 {
		c = b
		d = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if V == 0 {
		c = b
		d = e
		goto a
	}
	i = 4
	goto c
}
func Fn9164(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, i, O, B, P, Q, C, e, b, j, D, k, E, F, p, R int32
	var as, q, S, T, r, at, s, U, V, t, au, u, W, X, v, av int32
	var Y, f, c, d, aw, y, G, ax, Z, aa, ab, H, I, z, l, n int32
	var A, ac, ay, ad, ae, af, ag, w, az, J, aA, ah, aB, x, K, ai int32
	var aC, aj, aD, aE, g, o, aF, aG, aH, aI, ak, al, aJ, aK, aL, am int32
	var aM, aN, aO, an, aP, ao, L, aQ, h, ap int32
	var aq, aR, aS, aT, N int64
	ar = m.G0
	i = ar - 144
	m.G0 = i
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = O - B
	if 23 < uint32(P) {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Q) <= uint32(O) {
		goto o
	}
	h = 0
b:
	m.G0 = i + 144
	return h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(F)
	o = g + 9
	if b == 0 {
		goto p
	}
	base.MemoryCopy(m, o, p, b)
p:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(aF)
	if aq != 0 {
		L = F
		N = aq
		goto j
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aG != 46 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if aH != 46 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if aI != 0 {
		goto d
	}
	L = F
	N = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aQ + j
	h = g
	goto b
q:
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = 48
	h = aE
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	ai = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = Fn9209(m, aC, K, x, aS, l0+28)
	a = m.M
	if aj == ai {
		ap = ai
		goto h
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aj
	h = aD
	goto b
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Q
	K = aB
	goto e
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = C + B
	b = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = b + 24
	if b == 0 {
		goto k
	}
	if uint32(j) <= uint32(P) {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(D) < uint32(j) {
		goto s
	}
	x = D
	K = C
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = b + 10
	if uint32(ag) <= uint32(af) {
		goto u
	}
	w = af
v:
	if uint32(w) < uint32(ag) {
		w = w << 1
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = Fn9583(m, az, w)
	a = m.M
	if J == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	g = J
	goto i
k:
	ap = j + B
	goto h
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	aq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(e)))
	p = e + 24
	R = 0
	if p&3 == R {
		goto l
	}
	if b == 0 {
		goto l
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if as != 0 {
		goto x
	}
	l = p
	n = b
c:
	A = l
	ac = n
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ay != 0 {
		goto z
	}
	ae = A
A:
	if ae == 0 {
		goto t
	}
	goto k
s:
	k = D
B:
	if uint32(k) < uint32(j) {
		k = k << 1
		goto B
	}
	E = Fn9583(m, C, k)
	a = m.M
	if E == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	x = k
	K = E
	goto e
f:
	ae = 0
	goto A
a:
	if f == 0 {
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw == 0 {
		I = c
		z = d
		goto m
	}
	if uint32(d) < 4 {
		I = c
		z = d
		goto m
	}
	y = c
	G = d
C:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = ax ^ 0
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		l = y
		n = G
		goto c
	}
	ab = y + 4
	H = G + -4
	if 3 < uint32(H) {
		y = ab
		G = H
		goto C
	}
	I = ab
	z = H
m:
	if z == 0 {
		goto f
	}
	l = I
	n = z
	goto c
l:
	f = base.B2i32(b != R)
	c = p
	d = b
	goto a
x:
	q = b + -1
	S = 0
	T = base.B2i32(q != S)
	r = e + 25
	if r&3 == S {
		f = T
		c = r
		d = q
		goto a
	}
	if q == 0 {
		f = T
		c = r
		d = q
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 0 {
		l = r
		n = q
		goto c
	}
	s = b + -2
	U = 0
	V = base.B2i32(s != U)
	t = e + 26
	if t&3 == U {
		f = V
		c = t
		d = s
		goto a
	}
	if s == 0 {
		f = V
		c = t
		d = s
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au == 0 {
		l = t
		n = s
		goto c
	}
	u = b + -3
	W = 0
	X = base.B2i32(u != W)
	v = e + 27
	if v&3 == W {
		f = X
		c = v
		d = u
		goto a
	}
	if u == 0 {
		f = X
		c = v
		d = u
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av == 0 {
		l = v
		n = u
		goto c
	}
	Y = b + -4
	f = base.B2i32(Y != 0)
	c = e + 28
	d = Y
	goto a
z:
	ad = ac + -1
	if ad != 0 {
		A = A + 1
		ac = ad
		goto y
	}
	goto f
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ah != 0 {
		g = ah
		goto i
	}
	h = 0
	goto b
w:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = 48
	h = aA
	goto b
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = 1
	if ak == -2 {
		goto D
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aJ != 47 {
		goto E
	}
D:
	aK = Fn9288(m, o, i, al)
	a = m.M
	am = aK
F:
	if am == 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	if aM == 44 {
		goto H
	}
	h = 0
	goto b
G:
	aT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	an = base.I32_rotl(aO&61440, int32(20)) + -1
	if 11 < uint32(an) {
		ao = 0
		goto I
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[164]))))
	ao = aP
I:
	L = ao
	N = aT
	goto j
E:
	aL = Fn9241(m, ak, o, i, al)
	a = m.M
	am = aL
	goto F
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + j
	goto g
}
