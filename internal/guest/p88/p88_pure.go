//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87"
	"math"
	"unsafe"
)

func Fn190(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, f, k, O, P, bk, Q, R, S, T, bl, d, U, bm, V int32
	var c, bn, bo, bp, r, bq, br, bs, bt, W, bu, bv, bw, s, bx, X int32
	var by, Y, Z, bz, aa, ab, bA, bB, bC, t, bD, ac, bE, ad, e, ae int32
	var bF, bG, bH, u, bI, af, bJ, ag, ah, l, bK, bL, ai, aj, bM, ak int32
	var bN, v, al, am, an, ao, bO, ap, bP, aq, bQ, ar, as, bR, at, bS int32
	var bT, bU, w, bV, bW, bX, bY, au, bZ, b0, b1, x, b2, av, b3, aw int32
	var ax, b4, ay, b5, b6, b7, y, b8, az, b9, aA, aB, g, aC, aD, ca int32
	var n, cb, cc, aE, z, cd, aF, ce, cf, h, aG, A, B, aH, cg, o int32
	var ch, ci, cj, aI, aJ, ck, aK, cl, aL, cm, aM, aN, cn, aO, co, cp int32
	var cq, C, cr, cs, ct, cu, aP, cv, cw, cx, D, cy, aQ, cz, aR, aS int32
	var aT, cA, cB, cC, E, cD, aU, cE, aV, aW, cF, aX, aY, cG, cH, cI int32
	var F, cJ, cK, cL, cM, aZ, a0, cN, cO, cP, G, cQ, a1, cR, a2, a3 int32
	var a4, cS, cT, cU, H, cV, a5, cW, a6, a7, i, a8, a9, cX, p, cY int32
	var cZ, ba, I, c0, bb, c1, c2, j, bc, J, K, bd, c3, q, c4, c5 int32
	var c6, be, bf, c7, bg, c8, bh, c9, bi, b, bj, da int32
	_, _, _, _, _ = bO, cd, ck, c0, c7
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = 0
	U = l0 + 60
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if bm != 0 {
		b = d
		goto a
	}
	V = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != bn {
		r = c
		goto p
	}
	bo = Fn64(m, l0)
	a = m.M
	if bo < 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bp
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+r<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs != 716 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
i:
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if bt == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	b = d
a:
	bj = l0 + 88
	da = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = da + -1
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bl, 16915269)
	a = m.M
	goto h
o:
	k = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(f+788)))
	P = 8192
	if uint32(O+P) < uint32(k) {
		T = 0
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if bk != 0 {
		R = 1
		S = O
		goto t
	}
	Fn3722(m, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f+788)))
	R = base.B2i32(uint32(k) <= uint32(Q+P))
	S = Q
t:
	T = R & base.B2i32(uint32(S+-16384) <= uint32(k))
s:
	m.G0 = k
	if T == 0 {
		goto h
	}
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != bu {
		s = W
		goto u
	}
	bv = Fn64(m, l0)
	a = m.M
	if bv < 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = bw
u:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(bx+s<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	if by != 665 {
		Y = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	Y = X
w:
	Z = Y
x:
	if Z == 0 {
		goto c
	}
	bz = Fn185(m, l0)
	a = m.M
	if bz == 0 {
		goto c
	}
	aa = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if ab != bA {
		t = ab
		goto y
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bC
y:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(bD+t<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bE != aa {
		ad = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ad = ac
A:
	e = ad
B:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae != bF {
		u = ae
		goto C
	}
	bG = Fn64(m, l0)
	a = m.M
	if bG < 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bH
C:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = *(*int32)(unsafe.Add(a, uint32(bI+u<<2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bJ != 11 {
		ag = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	ag = af
E:
	ah = ag
F:
	if ah == 0 {
		goto c
	}
	l = 0
	bK = *(*int32)(unsafe.Add(a, _consts[2]))
	bL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ai = 16
	aj = *(*int32)(unsafe.Add(a, uint32(e+ai)))
	bM = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bN = m.G0
	v = bN - ai
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	al = -5
	if aj == al {
		goto G
	}
	am = aj + 1
H:
	an = -5
	if ak == an {
		goto I
	}
	ao = ak + 1
J:
	bO = Fn89(m, l0, bK, bL, am, bM, ao, 16962682, l)
	a = m.M
	m.G0 = v + 16
	ap = 0
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(bP+88)))
	if aq == ap {
		ar = ap
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ar = bQ
K:
	if ar == 0 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = l
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	as = l0 + 60
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	if bR != 0 {
		b = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if at != bS {
		w = at
		goto L
	}
	bT = Fn64(m, l0)
	a = m.M
	if bT < 0 {
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bU
L:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+w<<2)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX != 716 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
j:
	bY = *(*int32)(unsafe.Add(a, uint32(as)))
	if bY == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Z = 0
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ah = 0
	goto F
G:
	am = al
	goto H
I:
	ao = an
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
N:
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != bZ {
		x = au
		goto O
	}
	b0 = Fn64(m, l0)
	a = m.M
	if b0 < 0 {
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = b1
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(b2+x<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b3 != 665 {
		aw = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aw = av
Q:
	ax = aw
R:
	if ax == 0 {
		goto d
	}
	b4 = Fn185(m, l0)
	a = m.M
	if b4 == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ay != b5 {
		y = ay
		goto S
	}
	b6 = Fn64(m, l0)
	a = m.M
	if b6 < 0 {
		goto T
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = b7
S:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = *(*int32)(unsafe.Add(a, uint32(b8+y<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if b9 != 4 {
		aA = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	aA = az
U:
	aB = aA
V:
	if aB == 0 {
		goto d
	}
	g = 0
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = 17050831
	ca = m.G0
	n = ca - 16
	m.G0 = n
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb == g {
		goto W
	}
	cc = Fn4117(m)
	a = m.M
	if cc != 0 {
		goto k
	}
W:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aE != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	z = 0
	cd = Fn89(m, l0, aC, z, z, z, -1, aD, g)
	a = m.M
k:
	m.G0 = n + 16
	aK = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(cl+88)))
	if aL == aK {
		aM = aK
		goto Y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = cm
Y:
	if aM == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	aN = l0 + 60
	cn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cn != 0 {
		b = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	co = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aO != co {
		C = aO
		goto Z
	}
	cp = Fn64(m, l0)
	a = m.M
	if cp < 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = cq
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+C<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct != 716 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
l:
	cu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cu != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aP != cv {
		D = aP
		goto ab
	}
	cw = Fn64(m, l0)
	a = m.M
	if cw < 0 {
		goto ac
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = cx
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy+D<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cz != 665 {
		aR = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aR = aQ
ad:
	aS = aR
ae:
	if aS == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aT != cA {
		E = aT
		goto af
	}
	cB = Fn64(m, l0)
	a = m.M
	if cB < 0 {
		goto ag
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = cC
af:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(cD+E<<2)))
	cE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cE != 7 {
		aV = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	aV = aU
ah:
	aW = aV
ai:
	if aW == 0 {
		goto b
	}
	cF = Fn186(m, l0)
	a = m.M
	if cF == 0 {
		goto b
	}
	aX = 12
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cG = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	if aY != cG {
		F = aY
		goto aj
	}
	cH = Fn64(m, l0)
	a = m.M
	if cH < 0 {
		goto ak
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = cI
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+F<<2)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL != aX {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
m:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cM != 0 {
		goto b
	}
	aZ = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	cN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a0 != cN {
		G = a0
		goto al
	}
	cO = Fn64(m, l0)
	a = m.M
	if cO < 0 {
		goto am
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = cP
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ+G<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cR != aZ {
		a2 = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	a2 = a1
an:
	a3 = a2
ao:
	if a3 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a4 != cS {
		H = a4
		goto ap
	}
	cT = Fn64(m, l0)
	a = m.M
	if cT < 0 {
		goto aq
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = cU
ap:
	cV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cV+H<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cW != 4 {
		a6 = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	a6 = a5
ar:
	a7 = a6
as:
	if a7 == 0 {
		goto b
	}
	i = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = 17050831
	cX = m.G0
	p = cX - 16
	m.G0 = p
	cY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cY == i {
		goto at
	}
	cZ = Fn4117(m)
	a = m.M
	if cZ != 0 {
		goto n
	}
at:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	I = 0
	c0 = Fn89(m, l0, a8, I, I, I, -1, a9, i)
	a = m.M
n:
	m.G0 = p + 16
	bg = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*int32)(unsafe.Add(a, uint32(c8+88)))
	if bh == bg {
		bi = bg
		goto av
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = c9
av:
	if bi == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = 0
	goto V
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if aF != 0 {
		h = aF
		goto aw
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+(aE+-1)<<2)))
	h = cf
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aG != -1 {
		goto ax
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != aH {
		goto ay
	}
	o = 0
e:
	ch = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	ci = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cj = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aI = ch + 1
	if aI != 0 {
		goto az
	}
	aJ = -1
aA:
	ck = Fn89(m, l0, aC, ci, o, cj, aJ, aD, g)
	a = m.M
	goto k
ax:
	o = aG + 1
	goto e
ay:
	if aH == 0 {
		o = B - 0
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A+2708)))
	o = B - cg
	goto e
az:
	aJ = aI
	goto aA
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = 0
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aW = 0
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a3 = 0
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a7 = 0
	goto as
au:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if bb != 0 {
		j = bb
		goto aB
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+(ba+-1)<<2)))
	j = c2
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if bc != -1 {
		goto aC
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != bd {
		goto aD
	}
	q = 0
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	c5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c6 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	be = c4 + 1
	if be != 0 {
		goto aE
	}
	bf = -1
aF:
	c7 = Fn89(m, l0, a8, c5, q, c6, bf, a9, i)
	a = m.M
	goto n
aC:
	q = bc + 1
	goto f
aD:
	if bd == 0 {
		q = K - 0
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(J+2708)))
	q = K - c3
	goto f
aE:
	bf = be
	goto aF
}
func Fn232(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, c, u, v, f, k, w, x, am, y, z, A, B, an, ao, C int32
	var ap, D, E, aq, ar, as, F, at, au, G, g, av, H, aw, ax, I int32
	var l, J, ay, h, az, aA, K, aB, aC, L, aD, aE, N, aF, O, aG int32
	var P, aH, aI, aJ, n, aK, Q, aL, R, S, o, T, p, aM, q, U int32
	var r, V, W, i, X, aN, Y, aO, aP, aQ, aR, aS, b, Z, j, aT int32
	var aa, aU, ab, aV, ac, aW, ad, aX, aY, ae, aZ, af, s, t, a0, e int32
	var ag, a1, ah, a2, ai, a3, aj, a4, a5, ak, a6, a7, d int32
	al = m.G0
	c = al - 16
	m.G0 = c
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto c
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
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao == 0 {
		goto l
	}
	C = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + -1
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, an, 16915269)
	a = m.M
	goto d
k:
	k = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(f+788)))
	x = 8192
	if uint32(w+x) < uint32(k) {
		B = 0
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if am != 0 {
		z = 1
		A = w
		goto n
	}
	Fn3722(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f+788)))
	z = base.B2i32(uint32(k) <= uint32(y+x))
	A = y
n:
	B = z & base.B2i32(uint32(A+-16384) <= uint32(k))
m:
	m.G0 = k
	if B == 0 {
		goto d
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	if E != aq {
		F = E
		goto o
	}
	ar = Fn64(m, l0)
	a = m.M
	if ar < 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = as
o:
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+F<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if G == 0 {
		goto e
	}
	g = G
q:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av != 1122 {
		goto r
	}
	H = 8
	aw = *(*int32)(unsafe.Add(a, uint32(g+H)))
	*(*int32)(unsafe.Add(a, uint32(l0+H))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c+D))) = ax
	l = 1
f:
	if l == 0 {
		goto s
	}
	J = l0 + 88
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + -1
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = a7
	goto a
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != az {
		goto g
	}
	aA = Fn64(m, l0)
	a = m.M
	if -1 < aA {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + -1
	d = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = -1
	goto f
e:
	l = 0
	goto f
r:
	I = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if I != 0 {
		g = I
		goto q
	}
	goto e
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		L = l0 + 88
		aD = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(L))) = aD + -1
		d = 0
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aE+h<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(N+16)))
	O = 12
	aG = *(*int32)(unsafe.Add(a, uint32(N+O)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P != aH {
		n = P
		goto u
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aJ
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aK+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aL != 721 {
		R = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	R = Q
w:
	S = R
x:
	if S == 0 {
		goto h
	}
	o = Fn232(m, l0)
	a = m.M
	if o == 0 {
		goto h
	}
	T = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < T {
		i = T
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aM + -4
	U = p
y:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(V+-4) < 3 {
		goto z
	}
	if V != 0 {
		i = r
		goto i
	}
z:
	W = U + -1
	if 0 < W {
		q = q + -4
		U = W
		goto y
	}
	i = r
i:
	if i != 0 {
		goto A
	}
	X = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aN + -1
	d = 0
	goto a
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn4698(m, a0, 16)
	a = m.M
	if e != 0 {
		goto B
	}
C:
	ak = l0 + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6 + -1
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY == 0 {
		goto D
	}
	ae = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + -1
	d = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	S = 0
	goto x
A:
	Y = 20
	aO = *(*int32)(unsafe.Add(a, uint32(i+Y)))
	aP = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	if o != 0 {
		goto E
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aS, 16874915)
	a = m.M
	j = aR
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		t = j
		goto b
	}
F:
	aa = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if ab == aa {
		ac = aa
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aV
G:
	if ac != 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aW
	goto b
E:
	b = Fn4698(m, aQ, 36)
	a = m.M
	if b == 0 {
		j = 0
		goto j
	}
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aO
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aG
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	*(*int32)(unsafe.Add(a, uint32(b+Z))) = 2
	j = b
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + -1
	d = 0
	goto a
D:
	af = Fn260(m, l0)
	a = m.M
	if af != 0 {
		s = af
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	s = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = s
	goto b
B:
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(e+ag))) = t
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ah = a1 + h<<2
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 28
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+ai)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a3
	*(*int32)(unsafe.Add(a, uint32(e))) = 1122
	aj = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(a5+ai))) = e
	goto C
}
func Fn269(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, c, u, v, f, k, w, x, am, y, z, A, B, an, ao, C int32
	var ap, D, E, aq, ar, as, F, at, au, G, g, av, H, aw, ax, I int32
	var l, J, ay, h, az, aA, K, aB, aC, L, aD, aE, N, O, aF, P int32
	var aG, Q, aH, aI, aJ, n, aK, R, aL, S, T, o, U, p, aM, q int32
	var V, r, W, X, i, Y, aN, Z, aO, aP, aQ, aR, aS, b, j, aT int32
	var aa, aU, ab, aV, ac, aW, ad, aX, aY, ae, aZ, af, s, t, a0, e int32
	var ag, a1, ah, a2, ai, a3, aj, a4, a5, ak, a6, a7, d int32
	al = m.G0
	c = al - 16
	m.G0 = c
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto c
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
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao == 0 {
		goto l
	}
	C = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + -1
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, an, 16915269)
	a = m.M
	goto d
k:
	k = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(f+788)))
	x = 8192
	if uint32(w+x) < uint32(k) {
		B = 0
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if am != 0 {
		z = 1
		A = w
		goto n
	}
	Fn3722(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f+788)))
	z = base.B2i32(uint32(k) <= uint32(y+x))
	A = y
n:
	B = z & base.B2i32(uint32(A+-16384) <= uint32(k))
m:
	m.G0 = k
	if B == 0 {
		goto d
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	if E != aq {
		F = E
		goto o
	}
	ar = Fn64(m, l0)
	a = m.M
	if ar < 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = as
o:
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+F<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if G == 0 {
		goto e
	}
	g = G
q:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av != 1113 {
		goto r
	}
	H = 8
	aw = *(*int32)(unsafe.Add(a, uint32(g+H)))
	*(*int32)(unsafe.Add(a, uint32(l0+H))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c+D))) = ax
	l = 1
f:
	if l == 0 {
		goto s
	}
	J = l0 + 88
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + -1
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = a7
	goto a
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != az {
		goto g
	}
	aA = Fn64(m, l0)
	a = m.M
	if -1 < aA {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + -1
	d = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = -1
	goto f
e:
	l = 0
	goto f
r:
	I = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if I != 0 {
		g = I
		goto q
	}
	goto e
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		L = l0 + 88
		aD = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(L))) = aD + -1
		d = 0
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aE+h<<2)))
	O = 16
	aF = *(*int32)(unsafe.Add(a, uint32(N+O)))
	P = 12
	aG = *(*int32)(unsafe.Add(a, uint32(N+P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	if Q != aH {
		n = Q
		goto u
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aJ
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aK+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if aL != O {
		S = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	S = R
w:
	T = S
x:
	if T == 0 {
		goto h
	}
	o = Fn210(m, l0)
	a = m.M
	if o == 0 {
		goto h
	}
	U = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < U {
		i = U
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aM + -4
	V = p
y:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(W+-4) < 3 {
		goto z
	}
	if W != 0 {
		i = r
		goto i
	}
z:
	X = V + -1
	if 0 < X {
		q = q + -4
		V = X
		goto y
	}
	i = r
i:
	if i != 0 {
		goto A
	}
	Y = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + -1
	d = 0
	goto a
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn4698(m, a0, 16)
	a = m.M
	if e != 0 {
		goto B
	}
C:
	ak = l0 + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6 + -1
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY == 0 {
		goto D
	}
	ae = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + -1
	d = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = 0
	goto x
A:
	Z = 20
	aO = *(*int32)(unsafe.Add(a, uint32(i+Z)))
	aP = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	if o != 0 {
		goto E
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aS, 16951008)
	a = m.M
	j = aR
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		t = j
		goto b
	}
F:
	aa = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if ab == aa {
		ac = aa
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aV
G:
	if ac != 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aW
	goto b
E:
	b = Fn4698(m, aQ, 36)
	a = m.M
	if b == 0 {
		j = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aO
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aG
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
	j = b
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + -1
	d = 0
	goto a
D:
	af = Fn165(m, l0)
	a = m.M
	if af != 0 {
		s = af
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	s = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = s
	goto b
B:
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(e+ag))) = t
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ah = a1 + h<<2
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 28
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+ai)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a3
	*(*int32)(unsafe.Add(a, uint32(e))) = 1113
	aj = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(a5+ai))) = e
	goto C
}
func Fn309(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, d, x, y, aD, z, A, B, C, aE, aF, D, e, f int32
	var E, aG, i, aH, aI, F, aJ, aK, j, G, H, aL, I, aM, J, aN int32
	var K, aO, aP, L, aQ, aR, aS, k, aT, N, aU, O, P, Q, aV, aW int32
	var aX, l, aY, R, aZ, S, g, a0, T, a1, a2, U, V, n, a3, o int32
	var W, a4, X, a5, Y, a6, Z, a7, a8, aa, a9, ba, bb, p, bc, ab int32
	var bd, ac, ad, ae, be, bf, bg, q, bh, af, bi, ag, h, bj, ah, bk int32
	var bl, ai, aj, r, bm, s, ak, bn, al, bo, am, bp, an, bq, br, ao int32
	var bs, bt, bu, t, bv, ap, bw, aq, b, bx, ar, by, bz, as, at, bA int32
	var au, bB, u, av, aw, ax, ay, bC, az, bD, aA, bE, aB, aC, bF int32
	_, _, _, _ = aL, a4, bn, bC
	v = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	if w == 4000 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c != 0 {
		goto h
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		goto a
	}
	D = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	f = Fn165(m, l0)
	a = m.M
	if f == 0 {
		goto g
	}
	E = 0
	aG = Fn68(m, E, 6, l0, 11)
	a = m.M
	if aG == E {
		goto g
	}
	i = 0
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = *(*int32)(unsafe.Add(a, uint32(f+20)))
	F = *(*int32)(unsafe.Add(a, uint32(f+32)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aK = m.G0
	j = aK - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	G = -5
	if F+-1 == G {
		goto i
	}
	H = F + i
j:
	aL = Fn89(m, l0, aH, aI, H, aJ, 0, 16783810, i)
	a = m.M
	m.G0 = j + 16
	I = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if J == I {
		K = I
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aN
k:
	if K == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	aC = l0 + 88
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bF + -1
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aE, 16915269)
	a = m.M
	goto f
h:
	d = m.G0
	x = *(*int32)(unsafe.Add(a, uint32(c+788)))
	y = 8192
	if uint32(x+y) < uint32(d) {
		C = 0
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aD != 0 {
		A = 1
		B = x
		goto m
	}
	Fn3722(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c+788)))
	A = base.B2i32(uint32(d) <= uint32(z+y))
	B = z
m:
	C = A & base.B2i32(uint32(B+-16384) <= uint32(d))
l:
	m.G0 = d
	if C == 0 {
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto a
	}
	aP = Fn165(m, l0)
	a = m.M
	if aP == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != aQ {
		k = L
		goto n
	}
	aR = Fn64(m, l0)
	a = m.M
	if aR < 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = aS
n:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aT+k<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if aU != 11 {
		O = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	O = N
p:
	P = O
q:
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != aV {
		l = Q
		goto r
	}
	aW = Fn64(m, l0)
	a = m.M
	if aW < 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aX
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aY+l<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aZ != 16 {
		S = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	S = R
t:
	g = S
u:
	if g == 0 {
		goto b
	}
	a0 = Fn210(m, l0)
	a = m.M
	if a0 == 0 {
		goto b
	}
	T = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	U = 16
	V = *(*int32)(unsafe.Add(a, uint32(g+U)))
	n = -5
	a3 = m.G0
	o = a3 - U
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	if V == n {
		goto v
	}
	W = V + 1
w:
	a4 = Fn89(m, l0, a1, a2, W, n, -5, 16911274, T)
	a = m.M
	m.G0 = o + 16
	X = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if Y == X {
		Z = X
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = a6
x:
	if Z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
i:
	H = G
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		goto a
	}
	a8 = Fn165(m, l0)
	a = m.M
	if a8 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != a9 {
		p = aa
		goto y
	}
	ba = Fn64(m, l0)
	a = m.M
	if ba < 0 {
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = bb
y:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(bc+p<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bd != 11 {
		ac = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	ac = ab
A:
	ad = ac
B:
	if ad == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae != be {
		q = ae
		goto C
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto D
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = bg
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = *(*int32)(unsafe.Add(a, uint32(bh+q<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)))
	if bi != 35 {
		ag = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	ag = af
E:
	h = ag
F:
	if h == 0 {
		goto c
	}
	bj = Fn210(m, l0)
	a = m.M
	if bj == 0 {
		goto c
	}
	ah = 0
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	bl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ai = 16
	aj = *(*int32)(unsafe.Add(a, uint32(h+ai)))
	r = -5
	bm = m.G0
	s = bm - ai
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ah
	if aj == r {
		goto G
	}
	ak = aj + 1
H:
	bn = Fn89(m, l0, bk, bl, ak, r, -5, 16911328, ah)
	a = m.M
	m.G0 = s + 16
	al = 0
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if am == al {
		an = al
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = bp
I:
	if an == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto u
v:
	W = n
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq != 0 {
		goto a
	}
	br = Fn165(m, l0)
	a = m.M
	if br == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != bs {
		t = ao
		goto J
	}
	bt = Fn64(m, l0)
	a = m.M
	if bt < 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bu
J:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bv+t<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bw != 11 {
		aq = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	aq = ap
L:
	b = aq
M:
	if b == 0 {
		goto d
	}
	bx = Fn66(m, 1, 24, l0)
	a = m.M
	if bx == 0 {
		goto d
	}
	ar = 0
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = 16
	at = *(*int32)(unsafe.Add(a, uint32(b+as)))
	bA = *(*int32)(unsafe.Add(a, uint32(b+20)))
	au = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bB = m.G0
	u = bB - as
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	av = -5
	if at == av {
		goto N
	}
	aw = at + 1
O:
	ax = -5
	if au == ax {
		goto P
	}
	ay = au + 1
Q:
	bC = Fn89(m, l0, by, bz, aw, bA, ay, 17050782, ar)
	a = m.M
	m.G0 = u + 16
	az = 0
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if aA == az {
		aB = az
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bE
R:
	if aB == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = 0
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto F
G:
	ak = r
	goto H
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto M
N:
	aw = av
	goto O
P:
	ay = ax
	goto Q
}
func Fn504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, c, r, s, t, ad, u, ae, g, v, w, j, x, y, af, z int32
	var ag, A, B, ah, ai, C, aj, k, f, D, ak, n, E, F, al, am int32
	var an, ao, G, ap, aq, ar, h, H, I, i, as, J, at, K, au, L int32
	var av, aw, ax, ay, az, aA, N, O, aB, l, d, P, aC, aD, Q, R int32
	var S, T, o, U, aE, V, W, X, aF, e, p, q, Y, Z, aa, ab int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, b int32
	_, _, _, _ = ar, az, aJ, aN
	ac = m.G0
	c = ac - 48
	m.G0 = c
	if l0 == 0 {
		goto l
	}
	if l1 != 0 {
		goto m
	}
l:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if t == r {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ad != 0 {
		b = r
		goto a
	}
n:
	u = 0
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	g = Fn3052(m, 16920368)
	a = m.M
	if g == u {
		goto c
	}
	Fn4107(m, s, ae, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	b = u
a:
	m.G0 = c + 48
	return b
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if x == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y != 0 {
		af = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		b = af
		goto a
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(j+52)))
	if z == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if ag == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if B == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if ah == 0 {
		goto i
	}
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = m.G0
	k = aj - 16
	m.G0 = k
	f = Fn507(m, l1)
	a = m.M
	if f != 0 {
		goto p
	}
	i = -1
d:
	m.G0 = k + 16
	if i == -1 {
		goto q
	}
	as = Fn506(m, l0, i)
	a = m.M
	b = as
	goto a
h:
	aA = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if -1 < aA {
		goto r
	}
	if l0 != 20217284 {
		goto s
	}
	N = 20217284
	O = 0
	aB = m.G0
	l = aB - 16
	m.G0 = l
	d = Fn2625(m, 20179100, O)
	a = m.M
	if d == O {
		goto e
	}
	P = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if aD&P != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	Q = Fn2572(m, 1, l)
	a = m.M
	if Q != 0 {
		o = Q
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	W = 0
u:
	m.G0 = l + 16
	b = W
	goto a
i:
	aw = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	az = Fn4103(m, ay, 17043929, c+32)
	a = m.M
	b = ax
	goto a
q:
	J = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if K == J {
		L = J
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = au
v:
	if L != 0 {
		b = ai
		goto a
	}
	av = Fn506(m, l0, -1)
	a = m.M
	b = av
	goto a
p:
	D = Fn1656(m, f)
	a = m.M
	if D != -1 {
		h = D
		goto j
	}
	ak = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if E == ak {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if F == 0 {
		goto b
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	an = Fn4118(m, F, am)
	a = m.M
	if an == al {
		goto b
	}
	Fn4109(m, n)
	a = m.M
	if C != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ao&3 == 2 {
		goto x
	}
	G = 2147483647
y:
	h = G
j:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		i = h
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		i = h
		goto d
	}
	Fn2144(m, f)
	a = m.M
	i = h
	goto d
b:
	h = -1
	goto j
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	ar = Fn4108(m, n, C, 16871016, k)
	a = m.M
	goto b
x:
	G = -2147483648
	goto y
r:
	aK = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = Fn4103(m, aM, 16926728, c)
	a = m.M
	b = aL
	goto a
s:
	X = 0
	aF = Fn2158(m, l0, 20277464, c+44)
	a = m.M
	if aF < X {
		b = X
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e == 0 {
		goto k
	}
	if e == 20198636 {
		goto k
	}
	p = Fn862(m, e, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	Fn2144(m, q)
	a = m.M
	b = p
	goto a
f:
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = U + 1
z:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+12))) = o
	*(*int32)(unsafe.Add(a, uint32(d+8))) = N
	aE = Fn853(m, N)
	a = m.M
	if aE != 0 {
		goto A
	}
	V = 0
B:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = V
	W = d
	goto u
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < T {
		o = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + 1
	o = l1
	goto f
A:
	V = 460
	goto B
k:
	if e == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = Fn4103(m, aI, 16926765, c+16)
	a = m.M
	b = aH
	goto a
}
func Fn712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, V, e, W, p, c, l, X, s, t, u, y, z, A, B, C int32
	var v, g, Y, Z, d, q, aa, ab, ac, ad, h, D, ae, E, F, G int32
	var i, H, I, J, w, K, af, L, ag, ah, f, r, ai, aj, ak, al int32
	var j, N, am, O, P, Q, k, R, S, T, x, U, an, b, ao int32
	var o int64
	n = 0
	V = m.G0
	e = V - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	W = Fn516(m, l1, e, n)
	a = m.M
	if W != 0 {
		b = n
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c < l {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 0
	if l == s {
		v = s
		goto f
	}
	t = p
	u = X
	y = l
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if z != A {
		goto h
	}
	B = 1
	C = y + -1
	if C != 0 {
		t = t + B
		u = u + B
		y = C
		goto g
	}
	v = s
f:
	if v != 0 {
		goto e
	}
	g = c - l
	if -1 < g {
		goto i
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, Z, 16907705)
	a = m.M
	b = Y
a:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao == 0 {
		goto j
	}
	Fn515(m, e)
	a = m.M
j:
	m.G0 = e + 48
	return b
e:
	if -1 < c {
		goto k
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ah, 16907705)
	a = m.M
	b = ag
	goto a
h:
	v = z - A
	goto f
i:
	d = Fn2147(m, 20152128)
	a = m.M
	if d == 0 {
		b = n
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = q
	if -1 < g {
		goto l
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ab, 16907759)
	a = m.M
	i = aa
b:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = i
	if i != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		b = q
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		b = q
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = q
	goto a
l:
	if g == 0 {
		i = 20268832
		goto b
	}
	if !(uint32(g) < 2147483631) {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, ad, 16928966)
		a = m.M
		i = ac
		goto b
	}
	h = Fn2372(m, g+17)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = D + 1
o:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(h+g+16))) = uint8(ae)
	F = h
p:
	G = F
q:
	i = G
	goto b
n:
	E = Fn4137(m)
	a = m.M
	if E != 0 {
		F = E
		goto p
	}
	G = 0
	goto q
m:
	J = 16
	w = i + J
	*(*int32)(unsafe.Add(a, uint32(d+20))) = w
	*(*int32)(unsafe.Add(a, uint32(d+J))) = w
	K = 8
	af = *(*int32)(unsafe.Add(a, uint32(i+K)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	*(*int32)(unsafe.Add(a, uint32(d+K))) = g
	if c == l {
		b = d
		goto a
	}
	L = p + l
	if L == 0 {
		b = d
		goto a
	}
	if g == 0 {
		b = d
		goto a
	}
	base.MemoryCopy(m, w, L, g)
	b = d
	goto a
k:
	f = Fn2147(m, 20152128)
	a = m.M
	if f == 0 {
		b = n
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = r
	if -1 < c {
		goto r
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aj, 16907759)
	a = m.M
	k = ai
c:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = k
	if k != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		b = r
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		b = r
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = r
	goto a
r:
	if c == 0 {
		k = 20268832
		goto c
	}
	if !(uint32(c) < 2147483631) {
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, al, 16928966)
		a = m.M
		k = ak
		goto c
	}
	j = Fn2372(m, c+17)
	a = m.M
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20154224
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = N + 1
u:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c+16))) = uint8(am)
	P = j
v:
	Q = P
w:
	k = Q
	goto c
t:
	O = Fn4137(m)
	a = m.M
	if O != 0 {
		P = O
		goto v
	}
	Q = 0
	goto w
s:
	T = 16
	x = k + T
	*(*int32)(unsafe.Add(a, uint32(f+20))) = x
	*(*int32)(unsafe.Add(a, uint32(f+T))) = x
	U = 8
	an = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = an
	*(*int32)(unsafe.Add(a, uint32(f+U))) = c
	if c == 0 {
		goto d
	}
	if p == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, x, p, c)
d:
	b = f
	goto a
}
func Fn713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, U, e, V, o, c, l, W, s, t, u, y, z, A, B, C int32
	var v, g, X, Y, d, q, Z, aa, ab, ac, h, D, ad, E, F, G int32
	var i, H, I, J, w, K, ae, af, ag, f, r, ah, ai, aj, ak, j int32
	var L, al, N, O, P, k, Q, R, S, x, T, am, b, an int32
	var p int64
	n = 0
	U = m.G0
	e = U - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = n
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	V = Fn516(m, l1, e, n)
	a = m.M
	if V != 0 {
		b = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c < l {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 0
	if l == s {
		v = s
		goto f
	}
	t = o + c - l
	u = W
	y = l
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if z != A {
		goto h
	}
	B = 1
	C = y + -1
	if C != 0 {
		t = t + B
		u = u + B
		y = C
		goto g
	}
	v = s
f:
	if v != 0 {
		goto e
	}
	g = c - l
	if -1 < g {
		goto i
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, Y, 16907705)
	a = m.M
	b = X
a:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an == 0 {
		goto j
	}
	Fn515(m, e)
	a = m.M
j:
	m.G0 = e + 48
	return b
e:
	if -1 < c {
		goto k
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ag, 16907705)
	a = m.M
	b = af
	goto a
h:
	v = z - A
	goto f
i:
	d = Fn2147(m, 20152128)
	a = m.M
	if d == 0 {
		b = n
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = q
	if -1 < g {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aa, 16907759)
	a = m.M
	i = Z
b:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = i
	if i != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		b = q
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		b = q
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = q
	goto a
l:
	if g == 0 {
		i = 20268832
		goto b
	}
	if !(uint32(g) < 2147483631) {
		ab = 0
		ac = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, ac, 16928966)
		a = m.M
		i = ab
		goto b
	}
	h = Fn2372(m, g+17)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = D + 1
o:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(h+g+16))) = uint8(ad)
	F = h
p:
	G = F
q:
	i = G
	goto b
n:
	E = Fn4137(m)
	a = m.M
	if E != 0 {
		F = E
		goto p
	}
	G = 0
	goto q
m:
	J = 16
	w = i + J
	*(*int32)(unsafe.Add(a, uint32(d+20))) = w
	*(*int32)(unsafe.Add(a, uint32(d+J))) = w
	K = 8
	ae = *(*int32)(unsafe.Add(a, uint32(i+K)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+K))) = g
	if o == 0 {
		b = d
		goto a
	}
	if c == l {
		b = d
		goto a
	}
	if g == 0 {
		b = d
		goto a
	}
	base.MemoryCopy(m, w, o, g)
	b = d
	goto a
k:
	f = Fn2147(m, 20152128)
	a = m.M
	if f == 0 {
		b = n
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = r
	if -1 < c {
		goto r
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ai, 16907759)
	a = m.M
	k = ah
c:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = k
	if k != 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		b = r
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		b = r
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = r
	goto a
r:
	if c == 0 {
		k = 20268832
		goto c
	}
	if !(uint32(c) < 2147483631) {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, ak, 16928966)
		a = m.M
		k = aj
		goto c
	}
	j = Fn2372(m, c+17)
	a = m.M
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20154224
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = L + 1
u:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c+16))) = uint8(al)
	O = j
v:
	P = O
w:
	k = P
	goto c
t:
	N = Fn4137(m)
	a = m.M
	if N != 0 {
		O = N
		goto v
	}
	P = 0
	goto w
s:
	S = 16
	x = k + S
	*(*int32)(unsafe.Add(a, uint32(f+20))) = x
	*(*int32)(unsafe.Add(a, uint32(f+S))) = x
	T = 8
	am = *(*int32)(unsafe.Add(a, uint32(k+T)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = am
	*(*int32)(unsafe.Add(a, uint32(f+T))) = c
	if c == 0 {
		goto d
	}
	if o == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, x, o, c)
d:
	b = f
	goto a
}
func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32 {
	a := m.M
	var W, aQ, b, H, aR, I, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var v, a2, w, J, f, X, x, l, K, Y, a3, a4, Z, a5, a6, aa int32
	var ab, ac, ad, ae, L, af, d, n, a7, y, N, g, ag, z, o, O int32
	var ah, a8, a9, ai, ba, bb, aj, ak, al, am, an, P, ao, c, A, bc int32
	var B, Q, h, ap, C, p, R, aq, bd, be, ar, bf, bg, as, at, au int32
	var av, aw, S, ax, j, u, D, bh, E, T, i, ay, F, q, U, az int32
	var bi, bj, aA, bk, bl, aB, aC, aD, aE, aF, V, aG, k, G, bm, aH int32
	var r, s, t, aI, aJ, aK, aL, aM, aN, aO, aP, e int32
	_, _, _, _ = a6, bb, bg, bl
	W = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b+H))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l10
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	aR = m.G0
	I = aR - H
	m.G0 = I
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b
	aT = Fn5018(m, aS, 16963737, 16897940, b)
	a = m.M
	m.G0 = I + H
	if aT < 0 {
		e = W
		goto a
	}
	if -1 < l0 {
		goto o
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aV, 16908875)
	a = m.M
	e = aU
a:
	m.G0 = b + 48
	return e
o:
	if !(-1 < l1) {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aX, 16908832)
		a = m.M
		e = aW
		goto a
	}
	if !(-1 < l2) {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aZ, 16908790)
		a = m.M
		e = aY
		goto a
	}
	if !(-1 < l3) {
		a0 = 0
		a1 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, a1, 16908946)
		a = m.M
		e = a0
		goto a
	}
	v = 0
	a2 = m.G0
	w = a2 - 16
	m.G0 = w
	J = *(*int32)(unsafe.Add(a, uint32(l8+8)))
	f = Fn2567(m, J)
	a = m.M
	if f == v {
		d = v
		goto b
	}
	if 1 <= J {
		goto p
	}
	d = f
b:
	m.G0 = w + 16
	if d == 0 {
		e = W
		goto a
	}
	n = 0
	a7 = m.G0
	y = a7 - 16
	m.G0 = y
	N = *(*int32)(unsafe.Add(a, uint32(l9+8)))
	g = Fn2567(m, N)
	a = m.M
	if g == n {
		c = n
		goto c
	}
	if 1 <= N {
		goto q
	}
	c = g
c:
	m.G0 = y + 16
	if c == 0 {
		goto h
	}
	if l16 == 0 {
		goto r
	}
	A = 0
	bc = m.G0
	B = bc - 16
	m.G0 = B
	Q = *(*int32)(unsafe.Add(a, uint32(l16+8)))
	h = Fn2567(m, Q)
	a = m.M
	if h == A {
		j = A
		goto d
	}
	if 1 <= Q {
		goto s
	}
	j = h
d:
	m.G0 = B + 16
	u = j
t:
	if u == 0 {
		goto h
	}
	if l17 == 0 {
		goto u
	}
	D = 0
	bh = m.G0
	E = bh - 16
	m.G0 = E
	T = *(*int32)(unsafe.Add(a, uint32(l17+8)))
	i = Fn2567(m, T)
	a = m.M
	if i == D {
		k = D
		goto e
	}
	if 1 <= T {
		goto v
	}
	k = i
e:
	m.G0 = E + 16
	G = k
w:
	if G != 0 {
		goto x
	}
	r = u
	s = 0
	t = n
i:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	if c == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	if s == 0 {
		e = t
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		e = t
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		e = t
		goto a
	}
	Fn2144(m, s)
	a = m.M
	e = t
	goto a
p:
	X = J
	x = 16
y:
	l = *(*int32)(unsafe.Add(a, uint32(l8+x)))
	K = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if K != 20225472 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		L = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	L = l
k:
	*(*int32)(unsafe.Add(a, uint32(f+x))) = L
	af = X + -1
	if af != 0 {
		X = af
		x = x + 4
		goto y
	}
	d = f
	goto b
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if a3&16 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	Z = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = Fn4103(m, a5, 17042995, w)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		d = Z
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		d = Z
		goto b
	}
B:
	Fn2144(m, f)
	a = m.M
	d = 0
	goto b
A:
	ac = Fn3060(m, l)
	a = m.M
	if ac != 0 {
		L = ac
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		d = v
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		d = v
		goto b
	}
	goto B
h:
	aH = 0
	r = aH
	s = aH
	t = n
	goto i
q:
	ag = N
	z = 16
C:
	o = *(*int32)(unsafe.Add(a, uint32(l9+z)))
	O = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if O != 20225472 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		P = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	P = o
l:
	*(*int32)(unsafe.Add(a, uint32(g+z))) = P
	ao = ag + -1
	if ao != 0 {
		ag = ao
		z = z + 4
		goto C
	}
	c = g
	goto c
D:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if a8&16 != 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	ai = 0
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = Fn4103(m, ba, 17042995, y)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		c = ai
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		c = ai
		goto c
	}
F:
	Fn2144(m, g)
	a = m.M
	c = 0
	goto c
E:
	al = Fn3060(m, o)
	a = m.M
	if al != 0 {
		P = al
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		c = n
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		c = n
		goto c
	}
	goto F
r:
	u = 20309452
	goto t
s:
	ap = Q
	C = 16
G:
	p = *(*int32)(unsafe.Add(a, uint32(l16+C)))
	R = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if R != 20225472 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		S = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
	S = p
m:
	*(*int32)(unsafe.Add(a, uint32(h+C))) = S
	ax = ap + -1
	if ax != 0 {
		ap = ax
		C = C + 4
		goto G
	}
	j = h
	goto d
H:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if bd&16 != 0 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	ar = 0
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	bg = Fn4103(m, bf, 17042995, B)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		j = ar
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		j = ar
		goto d
	}
J:
	Fn2144(m, h)
	a = m.M
	j = 0
	goto d
I:
	au = Fn3060(m, p)
	a = m.M
	if au != 0 {
		S = au
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		j = A
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		j = A
		goto d
	}
	goto J
u:
	G = 20309452
	goto w
v:
	ay = T
	F = 16
K:
	q = *(*int32)(unsafe.Add(a, uint32(l17+F)))
	U = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if U != 20225472 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		V = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	V = q
n:
	*(*int32)(unsafe.Add(a, uint32(i+F))) = V
	aG = ay + -1
	if aG != 0 {
		ay = aG
		F = F + 4
		goto K
	}
	k = i
	goto e
L:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if bi&16 != 0 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	aA = 0
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = Fn4103(m, bk, 17042995, E)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		k = aA
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		k = aA
		goto e
	}
N:
	Fn2144(m, i)
	a = m.M
	k = 0
	goto e
M:
	aD = Fn3060(m, q)
	a = m.M
	if aD != 0 {
		V = aD
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		k = D
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		k = D
		goto e
	}
	goto N
x:
	bm = Fn924(m, l0, l1, l2, l3, l4, l5, l6, l7, d, c, u, G, l10, l11, l12, l13, l14, l15)
	a = m.M
	r = u
	s = G
	t = bm
	goto i
}
func Fn1576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bp, i, bq, n, br, bs, ao, ap, b, q, aq, ar, as, r, at, bt int32
	var au, bu, bv, av, aw, bw, I, ax, J, bx, by, bz, s, ay, bA, t int32
	var K, o, L, az, aA, bB, N, O, bC, P, Q, R, bD, bE, bF, u int32
	var aB, bG, v, S, p, T, aC, aD, bH, U, bI, j, aE, aF, aG, c int32
	var w, aH, aI, aJ, x, aK, bJ, aL, bK, aM, bL, y, aN, bM, V, W int32
	var aO, aP, bN, X, Y, Z, bO, k, aQ, aR, d, z, aS, aT, aU, A int32
	var aV, bP, aW, bQ, aX, bR, B, aY, bS, aa, ab, aZ, a0, bT, ac, ad int32
	var ae, bU, l, a1, a2, e, C, a3, a4, a5, D, a6, bV, a7, bW, a8 int32
	var bX, E, a9, bY, af, ag, ba, bb, bZ, ah, ai, aj, b0, g, bc, ak int32
	var f, F, bd, be, bf, G, bg, b1, bh, b2, bi, b3, H, b4, al, am int32
	var b5, b6, bj, bk, bl, b7, bm, bn, bo, an, b8, h int32
	_, _, _, _, _ = bv, bK, bQ, bW, b2
	bp = m.G0
	i = bp - 16
	m.G0 = i
	if l0 != l1 {
		goto v
	}
	bq = Fn1579(m, l0, 2)
	a = m.M
	h = bq
a:
	m.G0 = i + 16
	return h
v:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 20187664 {
		br = Fn1580(m, l0, l1)
		a = m.M
		h = br
		goto a
	}
	if n == 20216096 {
		bs = Fn1580(m, l0, l1)
		a = m.M
		h = bs
		goto a
	}
	if n == 20213584 {
		goto w
	}
	if n != 20214160 {
		goto x
	}
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = ao + ap
	if b != 0 {
		goto y
	}
	h = 0
	goto a
x:
	if n != 20190240 {
		goto z
	}
	bI = m.G0
	j = bI - 16
	m.G0 = j
	aE = 8
	aF = *(*int32)(unsafe.Add(a, uint32(l1+aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	c = aF + aG
	if c != 0 {
		goto A
	}
	X = 0
d:
	m.G0 = j + 16
	h = X
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if q < b {
		goto e
	}
	if q < 33 {
		goto B
	}
	if b < q>>1 {
		goto e
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
f:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	aw = 12
	bw = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	I = i + aw
	ax = 4
	J = *(*int32)(unsafe.Add(a, uint32(l1+ax)))
	if J == 20213584 {
		goto b
	}
	if J == 20214160 {
		goto b
	}
	bx = Fn2627(m, J, 20213584)
	a = m.M
	if bx != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bz = Fn2627(m, by, 20214160)
	a = m.M
	if bz != 0 {
		goto b
	}
	Fn4147(m, 16960608, 3147)
	a = m.M
	N = -1
g:
	if N == 0 {
		goto C
	}
	O = bw + ap<<2
D:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	P = 4
	Q = i + 12
	R = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	if R == 20213584 {
		goto c
	}
	if R == 20214160 {
		goto c
	}
	bD = Fn2627(m, R, 20213584)
	a = m.M
	if bD != 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bF = Fn2627(m, bE, 20214160)
	a = m.M
	if bF != 0 {
		goto c
	}
	Fn4147(m, 16960608, 3147)
	a = m.M
	U = -1
h:
	if U != 0 {
		O = O + P
		goto D
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	h = av
	goto a
e:
	aq = 3
	ar = -4
	as = (b + b>>(uint(aq)%32) + 6) & ar
	if as-b < ao {
		goto E
	}
	r = as
F:
	if 536870911 < uint32(r) {
		goto G
	}
	at = l0 + 12
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	au = Fn2364(m, bt, r<<2)
	a = m.M
	if au != 0 {
		goto H
	}
G:
	if q <= b {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = r
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	goto f
E:
	r = (b + aq) & ar
	goto F
I:
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = Fn1132(m, bu)
	a = m.M
	h = -1
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ay < s {
		az = s
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	t = bA + s<<3
	K = s
K:
	o = *(*int32)(unsafe.Add(a, uint32(t)))
	if o == 0 {
		goto L
	}
	if o != 20214372 {
		goto M
	}
L:
	L = K + 1
	if L <= ay {
		t = t + 8
		K = L
		goto K
	}
	az = L
J:
	*(*int32)(unsafe.Add(a, uint32(I))) = az + 1
	N = 0
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 1
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(i+ax))) = o
	bB = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bB
	N = 1
	goto g
c:
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aB < u {
		aC = u
		goto O
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	v = bG + u<<3
	S = u
P:
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	if p == 0 {
		goto Q
	}
	if p != 20214372 {
		goto R
	}
Q:
	T = S + 1
	if T <= aB {
		v = v + 8
		S = T
		goto P
	}
	aC = T
O:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
	U = 0
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 1
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD + 1
S:
	*(*int32)(unsafe.Add(a, uint32(i+P))) = p
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bH
	U = 1
	goto h
z:
	if n != 20192056 {
		goto T
	}
	Y = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l1+Y)))
	bO = m.G0
	k = bO - 16
	m.G0 = k
	aQ = *(*int32)(unsafe.Add(a, uint32(Z+Y)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	d = aQ + aR
	if d != 0 {
		goto U
	}
	ac = 0
i:
	m.G0 = k + 16
	h = ac
	goto a
A:
	w = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if w < c {
		goto j
	}
	if w < 33 {
		goto V
	}
	if c < w>>1 {
		goto j
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
k:
	aM = 12
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	aN = j + 8
	bM = Fn1785(m, l1, j+aM, j+4, aN, y)
	a = m.M
	if bM == y {
		goto W
	}
	V = bL + aG<<2
X:
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aO {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aP = 4
	bN = Fn1785(m, l1, j+12, j+aP, aN, 0)
	a = m.M
	if bN != 0 {
		V = V + aP
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	X = y
	goto d
j:
	aH = 3
	aI = -4
	aJ = (c + c>>(uint(aH)%32) + 6) & aI
	if aJ-c < aF {
		goto Z
	}
	x = aJ
aa:
	if 536870911 < uint32(x) {
		goto ab
	}
	aK = l0 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = Fn2364(m, bJ, x<<2)
	a = m.M
	if aL != 0 {
		goto ac
	}
ab:
	if w <= c {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto k
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = x
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	goto k
Z:
	x = (c + aH) & aI
	goto aa
ad:
	bK = Fn4137(m)
	a = m.M
	X = -1
	goto d
T:
	if n != 20192656 {
		goto ae
	}
	ad = 8
	ae = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	bU = m.G0
	l = bU - 16
	m.G0 = l
	a1 = *(*int32)(unsafe.Add(a, uint32(ae+ad)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	e = a1 + a2
	if e != 0 {
		goto af
	}
	ah = 0
l:
	m.G0 = l + 16
	h = ah
	goto a
U:
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z < d {
		goto m
	}
	if z < 33 {
		goto ag
	}
	if d < z>>1 {
		goto m
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
n:
	aX = 12
	bR = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	aY = k + 8
	bS = Fn1785(m, Z, k+aX, k+4, aY, B)
	a = m.M
	if bS == B {
		goto ah
	}
	aa = bR + aR<<2
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	a0 = 4
	bT = Fn1785(m, Z, k+12, k+a0, aY, 0)
	a = m.M
	if bT != 0 {
		aa = aa + a0
		goto ai
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	ac = B
	goto i
m:
	aS = 3
	aT = -4
	aU = (d + d>>(uint(aS)%32) + 6) & aT
	if aU-d < aQ {
		goto ak
	}
	A = aU
al:
	if 536870911 < uint32(A) {
		goto am
	}
	aV = l0 + 12
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = Fn2364(m, bP, A<<2)
	a = m.M
	if aW != 0 {
		goto an
	}
am:
	if z <= d {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto n
an:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	goto n
ak:
	A = (d + aS) & aT
	goto al
ao:
	bQ = Fn4137(m)
	a = m.M
	ac = -1
	goto i
ae:
	if n != 20192368 {
		goto ap
	}
	ai = 8
	aj = *(*int32)(unsafe.Add(a, uint32(l1+ai)))
	b0 = m.G0
	g = b0 - 16
	m.G0 = g
	bc = *(*int32)(unsafe.Add(a, uint32(aj+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	f = bc + ak
	if f != 0 {
		goto aq
	}
	an = 0
o:
	m.G0 = g + 16
	h = an
	goto a
af:
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if C < e {
		goto p
	}
	if C < 33 {
		goto ar
	}
	if e < C>>1 {
		goto p
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
q:
	a8 = 12
	bX = *(*int32)(unsafe.Add(a, uint32(l0+a8)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	a9 = l + 8
	bY = Fn1785(m, ae, l+a8, l+4, a9, E)
	a = m.M
	if bY == E {
		goto as
	}
	af = bX + a2<<2
at:
	ag = *(*int32)(unsafe.Add(a, uint32(l+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ba {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba + 1
au:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	bb = 4
	bZ = Fn1785(m, ae, l+12, l+bb, a9, 0)
	a = m.M
	if bZ != 0 {
		af = af + bb
		goto at
	}
as:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	ah = E
	goto l
p:
	a3 = 3
	a4 = -4
	a5 = (e + e>>(uint(a3)%32) + 6) & a4
	if a5-e < a1 {
		goto av
	}
	D = a5
aw:
	if 536870911 < uint32(D) {
		goto ax
	}
	a6 = l0 + 12
	bV = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = Fn2364(m, bV, D<<2)
	a = m.M
	if a7 != 0 {
		goto ay
	}
ax:
	if C <= e {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto q
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	goto q
av:
	D = (e + a3) & a4
	goto aw
az:
	bW = Fn4137(m)
	a = m.M
	ah = -1
	goto l
ap:
	b8 = Fn1583(m, l0, l1)
	a = m.M
	h = b8
	goto a
aq:
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F < f {
		goto r
	}
	if F < 33 {
		goto aA
	}
	if f < F>>1 {
		goto r
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
s:
	bi = 12
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	b4 = Fn1785(m, aj, g+bi, g+8, g+4, H)
	a = m.M
	if b4 == H {
		bm = H
		goto t
	}
	al = ak
	am = b3 + ak<<2
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bj = Fn2573(m, b5, b6)
	a = m.M
	if bj != 0 {
		goto aC
	}
	bn = -1
	bo = al
aD:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bo
	an = bn
	goto o
r:
	bd = 3
	be = -4
	bf = (f + f>>(uint(bd)%32) + 6) & be
	if bf-f < bc {
		goto aE
	}
	G = bf
aF:
	if 536870911 < uint32(G) {
		goto aG
	}
	bg = l0 + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = Fn2364(m, b1, G<<2)
	a = m.M
	if bh != 0 {
		goto aH
	}
aG:
	if F <= f {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto s
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = G
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	goto s
aE:
	G = (f + bd) & be
	goto aF
aI:
	b2 = Fn4137(m)
	a = m.M
	an = -1
	goto o
t:
	bn = bm
	bo = f
	goto aD
u:
	bm = bl
	goto t
aC:
	*(*int32)(unsafe.Add(a, uint32(am))) = bj
	bk = 4
	bl = 0
	b7 = Fn1785(m, aj, g+12, g+8, g+bk, bl)
	a = m.M
	if b7 != 0 {
		al = al + 1
		am = am + bk
		goto aB
	}
	goto u
	goto u
}
func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, av, G, p, aw, q, f, b, d, r, e, ax, ay, az, aA, j int32
	var k, aB, aC, H, g, aD, I, s, c, J, t, h, K, L, N, u int32
	var O, aE, P, aF, Q, R, v, aG, S, aH, T, w, x, U, V, y int32
	var z, aI, aJ, W, i, X, Y, Z, aa, aK, ab, A, B, ac, l, ad int32
	var n, ae, af, aL, ag, ah, aM, ai, aj, ak, al, am, an, ao, ap, C int32
	var aq, D, ar, as, o, E, aN, at, au int32
	_, _ = az, aD
	F = 8
	av = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	G = 3
	p = int32(uint32(av) >> (uint(G) % 32))
	aw = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	q = int32(uint32(aw) >> (uint(G) % 32))
	if uint32(p) < uint32(q) {
		goto e
	}
	f = l0
	b = q
	d = p
	r = l1
f:
	e = d + 1
	if e < 536870909 {
		goto g
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ay, 16870112)
	a = m.M
	c = ax
b:
	if c == 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	i = 0
c:
	if uint32(d) <= uint32(b) {
		ao = b
		ap = i
		goto i
	}
	X = 1
	Y = b + X
	if (d-b)&X == 0 {
		A = b
		B = i
		goto j
	}
	Z = 12
	aa = b << 2
	aK = *(*int32)(unsafe.Add(a, uint32(f+Z+aa)))
	ab = aK + i
	*(*int32)(unsafe.Add(a, uint32(c+Z+aa))) = ab & 1073741823
	A = Y
	B = int32(uint32(ab) >> 30)
j:
	if d == Y {
		an = B
		goto k
	}
	ac = A<<2 + 16
	l = f + ac
	ad = B
	n = c + ac
	ae = d - A
l:
	af = -4
	aL = *(*int32)(unsafe.Add(a, uint32(l+af)))
	ag = aL + ad
	ah = 1073741823
	*(*int32)(unsafe.Add(a, uint32(n+af))) = ag & ah
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = 30
	aj = aM + int32(uint32(ag)>>(uint(ai)%32))
	*(*int32)(unsafe.Add(a, uint32(n))) = aj & ah
	ak = 8
	al = int32(uint32(aj) >> (uint(ai) % 32))
	am = ae + -2
	if am != 0 {
		l = l + ak
		ad = al
		n = n + ak
		ae = am
		goto l
	}
	an = al
k:
	ao = d
	ap = an
i:
	*(*int32)(unsafe.Add(a, uint32(c+ao<<2+12))) = ap
	C = c + 8
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	D = int32(uint32(aq) >> 3)
	if D == 0 {
		goto a
	}
	ar = 3
	as = D << 2
	o = 0
	E = D<<(uint(ar)%32) | aq&ar
m:
	aN = *(*int32)(unsafe.Add(a, uint32(C+as+o)))
	if aN != 0 {
		goto n
	}
	at = o + -4
	if as+at != 0 {
		o = at
		E = E + -8
		goto m
	}
	au = 1
o:
	*(*int32)(unsafe.Add(a, uint32(C))) = au
a:
	return c
e:
	f = l1
	b = p
	d = q
	r = l0
	goto f
g:
	az = base.B2i32(1 < uint32(e))
	if 1 < uint32(e) {
		goto d
	}
	aA = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	if k == aA {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = aC + -1
	Fn2197(m, k)
	a = m.M
	s = k
p:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = e<<3 | base.B2i32(e == 0)
	c = s
	goto b
d:
	if 1 < uint32(e) {
		goto q
	}
	H = 1
r:
	g = Fn2372(m, H<<2+12)
	a = m.M
	if g == 0 {
		aD = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = I + 1
s:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	s = g
	goto p
q:
	H = e
	goto r
h:
	J = 0
	if b == 1 {
		U = J
		V = J
		goto t
	}
	t = 0
	h = t
	K = t
	L = t
u:
	N = c + h
	u = 12
	O = f + h
	aE = *(*int32)(unsafe.Add(a, uint32(O+u)))
	P = r + h
	aF = *(*int32)(unsafe.Add(a, uint32(P+u)))
	Q = aE + K + aF
	R = 1073741823
	*(*int32)(unsafe.Add(a, uint32(N+u))) = Q & R
	v = 16
	aG = *(*int32)(unsafe.Add(a, uint32(O+v)))
	S = 30
	aH = *(*int32)(unsafe.Add(a, uint32(P+v)))
	T = aG + int32(uint32(Q)>>(uint(S)%32)) + aH
	*(*int32)(unsafe.Add(a, uint32(N+v))) = T & R
	w = int32(uint32(T) >> (uint(S) % 32))
	x = L + 2
	if b&536870910 != x {
		h = h + 8
		K = w
		L = x
		goto u
	}
	if b&1 == 0 {
		i = w
		goto c
	}
	U = w
	V = x
t:
	y = 12
	z = V << 2
	aI = *(*int32)(unsafe.Add(a, uint32(f+y+z)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r+y+z)))
	W = aI + U + aJ
	*(*int32)(unsafe.Add(a, uint32(c+y+z))) = W & 1073741823
	i = int32(uint32(W) >> 30)
	goto c
n:
	if o == 0 {
		goto a
	}
	au = E
	goto o
}
func Fn1913(m *base.Module, l0 int32) int32 {
	a := m.M
	var aW, q, aX, Q, R, aY, p, aZ, r, s, a0, a1, S, g, T, z int32
	var U, V, W, t, a2, a3, A, X, Y, Z, aa, ab, ac, B, ad, a4 int32
	var ae, a5, h, u, af, C, ag, ah, ai, aj, a6, a7, ak, al, a8, a9 int32
	var am, D, E, ba, e, bb, an, v, bc, bd, b, ao, i, be, j, bf int32
	var n, ap, bg, aq, bh, bi, w, F, ar, as, at, au, av, aw, G, ax int32
	var bj, ay, bk, k, az, aA, aB, aC, H, I, aD, aE, aF, aG, bl, bm int32
	var aH, aI, bn, bo, aJ, J, K, bp, f, bq, aK, x, br, bs, c, aL int32
	var L, bt, l, bu, o, aM, bv, aN, bw, bx, y, N, O, aO, aP, aQ int32
	var aR, aS, aT, P, aU, by, aV, bz, d int32
	aW = m.G0
	q = aW - 16
	m.G0 = q
	if l0 == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aX != 20193232 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	d = l0
a:
	m.G0 = q + 16
	return d
i:
	aB = *(*int32)(unsafe.Add(a, _consts[14]))
	aC = 20193232
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	aD = 1
	aE = int32(uint32(I)>>14)&aD + base.B2i32(I&24 != H)
	aF = 3
	aG = aE << (uint(aF) % 32)
	bl = *(*int32)(unsafe.Add(a, _consts[16]))
	bm = *(*int32)(unsafe.Add(a, _consts[17]))
	aH = (bl + bm*aD + aF) & -4
	if I&4 == H {
		J = aH
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	bn = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	aJ = bn + bo
	J = aH + aJ<<2 + (aJ+3)&-4 + 4
k:
	K = Fn2372(m, J+aG)
	a = m.M
	if K != 0 {
		goto l
	}
	bp = Fn4137(m)
	a = m.M
	c = bp
m:
	if c == 0 {
		d = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aL
	if aB == aL {
		goto e
	}
	L = 0
	bt = m.G0
	l = bt - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 12
	bu = Fn4246(m, aB, 16798312, L, 1, l)
	a = m.M
	if bu != 0 {
		goto n
	}
	N = -1
f:
	m.G0 = l + 16
	if -1 < N {
		goto e
	}
	O = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		d = O
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		d = O
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = O
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = l0
	R = 1
	aY = m.G0
	p = aY - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	aZ = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	if s == aZ {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))) = a1 + -1
	Fn2197(m, s)
	a = m.M
	g = s
p:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	T = R
	z = g + 16
	U = 0
q:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V + 4
	W = 1
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	if U&W != 0 {
		A = W
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+85))))
	A = int32(uint32(a3&64) >> 6)
r:
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
s:
	*(*int32)(unsafe.Add(a, uint32(z))) = t
	Y = T + -1
	if Y != 0 {
		T = Y
		z = z + 4
		U = A
		goto q
	}
	if A == 0 {
		h = g
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = g + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	ad = g + -4
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | a4&3
	ae = Z + 3824
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = B
	h = g
g:
	m.G0 = p + 16
	if h == 0 {
		d = 0
		goto a
	}
	u = 0
	af = 20193232
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	ag = 1
	ah = int32(uint32(C)>>14)&ag + base.B2i32(C&24 != u)
	ai = 3
	aj = ah << (uint(ai) % 32)
	a6 = *(*int32)(unsafe.Add(a, _consts[16]))
	a7 = *(*int32)(unsafe.Add(a, _consts[17]))
	ak = (a6 + a7*ag + ai) & -4
	if C&4 == u {
		D = ak
		goto t
	}
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	a8 = *(*int32)(unsafe.Add(a, uint32(al+16)))
	a9 = *(*int32)(unsafe.Add(a, uint32(al+12)))
	am = a8 + a9
	D = ak + am<<2 + (am+3)&-4 + 4
t:
	E = Fn2372(m, D+aj)
	a = m.M
	if E != 0 {
		goto u
	}
	ba = Fn4137(m)
	a = m.M
	b = ba
v:
	if b == 0 {
		k = u
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
	ao = 16
	*(*int64)(unsafe.Add(a, uint32(b+ao))) = 0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
	be = m.G0
	j = be - ao
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 12
	bf = Fn4246(m, h, 16798312, i, 1, j)
	a = m.M
	if bf != 0 {
		goto w
	}
	F = -1
h:
	m.G0 = j + 16
	if -1 < F {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		k = i
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		k = i
		goto b
	}
	Fn2144(m, b)
	a = m.M
	k = i
b:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		d = k
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		d = k
		goto a
	}
	Fn2144(m, h)
	a = m.M
	d = k
	goto a
y:
	h = 0
	goto g
o:
	S = Fn4222(m, 20216096, R)
	a = m.M
	if S != 0 {
		g = S
		goto p
	}
	goto y
u:
	if ah == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
z:
	e = E + aj
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if bb&64 == 0 {
		goto A
	}
	Fn4218(m, e)
	a = m.M
A:
	an = D + -8
	if an == 0 {
		goto B
	}
	base.MemoryFill(m, e+8, int32(0), an)
B:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = af
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	bc = *(*int32)(unsafe.Add(a, _consts[17]))
	if bc != 0 {
		goto C
	}
	if 1073741823 < v {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = v + 1
D:
	Fn2197(m, e)
	a = m.M
E:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if bd&4 == 0 {
		goto F
	}
	Fn1893(m, e, af)
	a = m.M
F:
	b = e
	goto v
C:
	if 1073741823 < v {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = v + 1
G:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = u
	goto E
x:
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	G = b + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = G
	ax = b + -4
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | bj&3
	ay = at + 3824
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bk + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = G
	k = b
	goto b
w:
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if n == 0 {
		w = i
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ap == 20190240 {
		goto H
	}
	if ap != 20193232 {
		goto I
	}
H:
	bg = Fn1825(m, b, n, 1, 0)
	a = m.M
	w = bg
c:
	F = w
	goto h
I:
	aq = Fn2174(m, n, 20292876)
	a = m.M
	if !(0 <= aq) {
		F = -1
		goto h
	}
	if aq != 0 {
		bh = Fn1825(m, b, n, 1, 0)
		a = m.M
		w = bh
		goto c
	}
	bi = Fn1838(m, b, n, 1)
	a = m.M
	w = bi
	goto c
l:
	if aE == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
J:
	f = K + aG
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if bq&64 == 0 {
		goto K
	}
	Fn4218(m, f)
	a = m.M
K:
	aK = J + -8
	if aK == 0 {
		goto L
	}
	base.MemoryFill(m, f+8, int32(0), aK)
L:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aC
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	br = *(*int32)(unsafe.Add(a, _consts[17]))
	if br != 0 {
		goto M
	}
	if 1073741823 < x {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = x + 1
N:
	Fn2197(m, f)
	a = m.M
O:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if bs&4 == 0 {
		goto P
	}
	Fn1893(m, f, aC)
	a = m.M
P:
	c = f
	goto m
M:
	if 1073741823 < x {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = x + 1
Q:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = H
	goto O
e:
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+3836)))
	aS = aR + 4
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = c + -8
	*(*int32)(unsafe.Add(a, uint32(aT))) = P
	aU = c + -4
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT | by&3
	aV = aQ + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	d = c
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if o == 0 {
		y = L
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aM == 20190240 {
		goto R
	}
	if aM != 20193232 {
		goto S
	}
R:
	bv = Fn1825(m, c, o, 1, 0)
	a = m.M
	y = bv
d:
	N = y
	goto f
S:
	aN = Fn2174(m, o, 20292876)
	a = m.M
	if !(0 <= aN) {
		N = -1
		goto f
	}
	if aN != 0 {
		bw = Fn1825(m, c, o, 1, 0)
		a = m.M
		y = bw
		goto d
	}
	bx = Fn1838(m, c, o, 1)
	a = m.M
	y = bx
	goto d
}
func Fn2005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, b, aE, c, aF, aG, aH, g, e, h, C, D, E, aI, aJ, p int32
	var F, i, j, G, aK, aL, H, I, J, aM, K, q, L, N, O, P int32
	var Q, R, k, r, l, s, n, aN, S, T, aO, U, V, aP, W, X int32
	var aQ, t, Y, Z, aa, ab, ac, u, ad, v, aR, ae, af, ag, ah, ai int32
	var aS, aj, ak, aT, aU, al, f, aV, am, d, aW, an, aX, aY, w, x int32
	var y, ao, aZ, ap, z, a0, A, a1, aq, ar, a2, as, a3, a4, a5, at int32
	var au, a6, av, a7, a8, a9, ba, bb, aw, ax, ay, az, o, aA, aB, bc int32
	var bd, be, bf, bg, B, aC int32
	var bh, bi, bj, bk, bl int64
	_, _ = aG, bg
	aD = m.G0
	b = aD - 48
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = Fn2362(m, aE<<2)
	a = m.M
	if c != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = Fn1132(m, aF)
	a = m.M
	aC = -1
g:
	m.G0 = b + 48
	return aC
f:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2&-3 != 65 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c+e<<2+-4))) = g
	h = e + -2
	if h < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e&1 != 0 {
		p = h
		goto i
	}
	D = 2
	E = e<<(uint(D)%32) + -4
	aI = *(*int32)(unsafe.Add(a, uint32(C+E)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(c+h<<(uint(D)%32)))) = aI * aJ
	p = e + -3
i:
	if h == 0 {
		goto a
	}
	F = p << 2
	i = C + F
	j = F + c + 4
	G = p + 1
j:
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	H = aK * aL
	*(*int32)(unsafe.Add(a, uint32(j+-4))) = H
	I = -8
	J = j + I
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aM * H
	K = G + -2
	if K != 0 {
		i = i + I
		j = J
		G = K
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ah = 24
	ai = *(*int32)(unsafe.Add(a, uint32(b+ah)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = 64
	ak = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aU = Fn12679(m, ai+base.B2i32(aS == aj), ak+base.B2i32(aT == aj))
	a = m.M
	if aU != 0 {
		goto b
	}
	al = 12
	f = *(*int32)(unsafe.Add(a, uint32(b+al)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1+al)))
	if f != aV {
		goto b
	}
	am = 20
	d = *(*int32)(unsafe.Add(a, uint32(b+am)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1+am)))
	if d != aW {
		goto b
	}
	if d < 1 {
		goto d
	}
	an = 28
	aX = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+an)))
	w = aX
	x = d + -1
	y = aY
k:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao != aZ {
		goto b
	}
	if ao == 0 {
		goto d
	}
	ap = 4
	if x != 0 {
		w = w + ap
		x = x + -1
		y = y + ap
		goto k
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if z == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z+d<<2+-4)))
	if -1 < a0 {
		goto c
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if A == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A+d<<2+-4)))
	if -1 < a1 {
		goto c
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ar = d << 2
	a2 = *(*int32)(unsafe.Add(a, uint32(aq+ar+-4)))
	if a2 != f {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as+ar+-4)))
	if a3 == f {
		aw = z
		ax = f
		ay = d
		az = aq
		o = 0
		aA = A
		aB = as
		goto n
	}
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+d<<2+-4)))
	at = Fn2362(m, f*a5)
	a = m.M
	if at == 0 {
		goto o
	}
	au = 36
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+au)))
	av = 32
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+av)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+au)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+av)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aw = a8
	ax = ba
	ay = bb
	az = a9
	o = at
	aA = a6
	aB = a7
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn2025(m, bc, ay, ax, bd, az, aw, be, aB, aA, o)
	a = m.M
	if o == 0 {
		goto p
	}
	Fn2365(m, o)
	a = m.M
p:
	B = 0
e:
	Fn2365(m, c)
	a = m.M
	aC = B
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q < 2 {
		goto a
	}
	L = q + -1
	N = 3
	O = L & N
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(q+-2) < uint32(N) {
		Z = g
		aa = 1
		goto q
	}
	Q = 0
	R = g
	k = Q
	r = Q
r:
	l = c + k
	s = 4
	n = P + k
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	S = aN * R
	*(*int32)(unsafe.Add(a, uint32(l+s))) = S
	T = 8
	aO = *(*int32)(unsafe.Add(a, uint32(n+s)))
	U = aO * S
	*(*int32)(unsafe.Add(a, uint32(l+T))) = U
	V = 12
	aP = *(*int32)(unsafe.Add(a, uint32(n+T)))
	W = aP * U
	*(*int32)(unsafe.Add(a, uint32(l+V))) = W
	X = 16
	aQ = *(*int32)(unsafe.Add(a, uint32(n+V)))
	t = aQ * W
	*(*int32)(unsafe.Add(a, uint32(l+X))) = t
	Y = r + s
	if L&-4 != Y {
		R = t
		k = k + X
		r = Y
		goto r
	}
	if O == 0 {
		goto a
	}
	Z = t
	aa = r + 5
q:
	ab = aa << 2
	ac = Z
	u = c + ab
	ad = O
	v = ab + P + -4
s:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = aR * ac
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	af = 4
	ag = ad + -1
	if ag != 0 {
		ac = ae
		u = u + af
		ad = ag
		v = v + af
		goto s
	}
	goto a
o:
	bg = Fn4137(m)
	a = m.M
	B = -1
	goto e
b:
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bf, 16842809)
	a = m.M
	B = -1
	goto e
}
func Fn2022(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, f, D, E, F, k, d, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, g, U, e, l, V, W, X, Y, Z, aa, n, o int32
	var h, p, q, ab, ac, r, s, b, t, ad, u, ae, af, ag, ah, ai int32
	var aj, ak, al, i, v, w, x, y, z, j, A, am, B, an, c int32
	_, _, _ = E, I, aa
	C = m.G0
	f = C - 16
	m.G0 = f
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D == 20196468 {
		goto f
	}
	E = 0
	F = m.G0
	k = 16
	d = F - k
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960520
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3650
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = Fn4108(m, G, H, 16879944, d)
	a = m.M
	m.G0 = d + k
	c = 0
a:
	m.G0 = f + 16
	return c
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if J&1 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+8))))
	if L&1 == 0 {
		goto h
	}
g:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, O, 16798968)
	a = m.M
	c = N
	goto a
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch P {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, T, 16948908)
	a = m.M
	c = S
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = g + base.B2i32(U == 64)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == 0 {
		goto b
	}
	if l != 90 {
		goto k
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if V == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if W != 0 {
		goto b
	}
c:
	n = 20195728
	o = 0
	h = *(*int32)(unsafe.Add(a, _consts[24]))
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	if h&4 == o {
		s = p
		goto l
	}
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	ab = *(*int32)(unsafe.Add(a, uint32(q+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = ab + ac
	s = p + r<<2 + (r+3)&-4 + 4
l:
	b = Fn4221(m, s, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != o))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = n
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = t + 1
m:
	Fn2197(m, b)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if ad&4 == 0 {
		goto d
	}
	Fn1893(m, b, n)
	a = m.M
d:
	if b != 0 {
		goto n
	}
	c = 0
	goto a
i:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, R, 16782586)
	a = m.M
	c = Q
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = Fn4103(m, Z, 16858485, f)
	a = m.M
	c = Y
	goto a
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if X == 0 {
		goto c
	}
	goto b
n:
	u = 20
	*(*int32)(unsafe.Add(a, uint32(b+u))) = e
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+u))))
	if ae&1 != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+8))))
	if ag&1 == 0 {
		goto p
	}
o:
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ah, 16798968)
	a = m.M
	i = -1
e:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
q:
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	A = b + -4
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | am&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	B = w + 3824
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	c = b
	goto a
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aj, 16898793)
		a = m.M
		i = -1
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	i = al
	goto e
}
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, l, bZ, c, t, Y, n, o, u, v, Z, p, b0, w, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aa, ab int32
	var ac, ad, ae, af, ag, ah, x, y, z, A, ai, aj, ak, al, am, an int32
	var e, ao, ap, f, aq, ar, as, at, au, av, aw, g, ax, ay, h, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, B, C, D, aR, aS, aT, aU, aV, aW, aX, aY, E, F, G, aZ int32
	var a0, a1, a2, a3, a4, a5, H, I, J, a6, a7, a8, a9, ba, bb, K int32
	var L, N, bc, bd, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var be, bf, bg, bh, bi, bj, ct, bk, bl, bm, bn, bo, bp, cu, bq, cv int32
	var O, br, P, Q, cw, bs, bt, bu, b, R, cx, bv, bw, cy, bx, by int32
	var d, bz, cz, bA, k, bB, bC, S, cA, bD, bE, cB, cC, cD, cE, j int32
	var cF, bF, cG, bG, cH, cI, i, bH, bI, T, U, bJ, bK, cJ, cK, bL int32
	var bM, V, bN, cL, bO, bP, cM, bQ, bR, bS, cN, cO, bT, bU, bV, bW int32
	var cP, bX, cQ, cR int32
	var cS, W, cT, q, r, bY, cU, X, cV int64
	_, _, _ = cH, cJ, cK
	s = l1
	l = 0
	bZ = m.G0
	c = bZ - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	t = *(*int32)(unsafe.Add(a, uint32(l2+452)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	n = *(*int32)(unsafe.Add(a, uint32(t+4)))
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	if l0 == l {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u == 0 {
		goto k
	}
	if u < 1 {
		goto l
	}
	v = u + -1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	P = v + 1
	Q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	if s == 0 {
		bt = 1024
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2+452)))
	bs = *(*int32)(unsafe.Add(a, uint32(cw)))
	if bs < 1 {
		goto f
	}
	bt = bs
n:
	bu = bt + 1
o:
	b = Fn2237(m, c+8)
	a = m.M
	if b == 0 {
		goto p
	}
	R = b + 124
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	bv = 60
	bw = R + cx*bv
	cy = *(*int32)(unsafe.Add(a, uint32(b+116)))
	bx = R + cy*bv
	if uint32(bx) <= uint32(bw) {
		goto q
	}
	by = b + 80
	d = bw
r:
	bz = d + 32
	cz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cz == 0 {
		goto s
	}
	Fn2224(m, d, 0)
	a = m.M
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	if bA != 0 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2+456)))
	bB = k + 120
	if uint32(bB) < 20199488 {
		goto g
	}
	if 20203648 <= uint32(bB) {
		goto g
	}
	bC = k + 136
	cS = *(*int64)(unsafe.Add(a, uint32(bC)))
	W = cS + -1
	*(*int64)(unsafe.Add(a, uint32(bC))) = W
	S = k + 128
	cT = *(*int64)(unsafe.Add(a, uint32(S)))
	q = cT
u:
	if W <= q {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(S)))
	cA = base.B2i32(r == q)
	if r == q {
		goto v
	}
	bY = r
w:
	*(*int64)(unsafe.Add(a, uint32(S))) = bY
	if cA == 0 {
		q = r
		goto u
	}
c:
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + -1
	cC = Fn2274(m, d, l2)
	a = m.M
	j = cC
a:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = j + cF*60
	if uint32(bF) < uint32(bx) {
		d = bF
		goto r
	}
q:
	cG = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if cG != 0 {
		goto x
	}
	bG = 0
	cH = Fn2308(m, b, l0, bG, bG, l2)
	a = m.M
d:
	bX = bu + -1
	if 1 < uint32(bX) {
		bu = bX
		goto o
	}
p:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if cQ != 1 {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cR+12))) = 0
f:
	m.G0 = c + 32
	return
b:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	P = br
	Q = n
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	P = O + o
	Q = n
	goto e
k:
	if uint32(Y) <= uint32(n) {
		goto b
	}
	if o == 0 {
		goto b
	}
	Z = l0 + 28
	p = l0 + 156
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	w = b0
y:
	if 0 < w {
		bm = w
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	cg = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = b1
	ab = b2
	ac = b3
	ad = b4
	ae = b5
	af = b6
	ag = b7
	ah = b8
	x = b9
	y = ca
	z = cb
	A = cc
	ai = cd
	aj = ce
	ak = cf
	al = cg
	am = -2
A:
	an = ai + x
	e = 16
	ao = base.I32_rotl(aa^an, e)
	ap = ao + ae
	f = 12
	aq = base.I32_rotl(ap^x, f)
	ar = aq + an
	as = al + A
	at = base.I32_rotl(ad^as, e)
	au = at + ah
	av = base.I32_rotl(au^A, f)
	aw = av + as
	g = 8
	ax = base.I32_rotl(aw^at, g)
	ay = ax + au
	h = 7
	az = base.I32_rotl(ay^av, h)
	aA = ar + az
	aB = aj + y
	aC = base.I32_rotl(ab^aB, e)
	aD = aC + af
	aE = base.I32_rotl(aD^y, f)
	aF = aE + aB
	aG = base.I32_rotl(aF^aC, g)
	aH = base.I32_rotl(aA^aG, e)
	aI = ak + z
	aJ = base.I32_rotl(ac^aI, e)
	aK = aJ + ag
	aL = base.I32_rotl(aK^z, f)
	aM = aL + aI
	aN = base.I32_rotl(aM^aJ, g)
	aO = aN + aK
	aP = aH + aO
	aQ = base.I32_rotl(aP^az, f)
	B = aQ + aA
	C = base.I32_rotl(B^aH, g)
	D = C + aP
	aR = base.I32_rotl(D^aQ, h)
	aS = base.I32_rotl(ar^ao, g)
	aT = aS + ap
	aU = base.I32_rotl(aT^aq, h)
	aV = aU + aF
	aW = base.I32_rotl(aV^aN, e)
	aX = aW + ay
	aY = base.I32_rotl(aX^aU, f)
	E = aY + aV
	F = base.I32_rotl(E^aW, g)
	G = F + aX
	aZ = base.I32_rotl(G^aY, h)
	a0 = aG + aD
	a1 = base.I32_rotl(a0^aE, h)
	a2 = a1 + aM
	a3 = base.I32_rotl(a2^ax, e)
	a4 = aT + a3
	a5 = base.I32_rotl(a4^a1, f)
	H = a5 + a2
	I = base.I32_rotl(H^a3, g)
	J = I + a4
	a6 = base.I32_rotl(J^a5, h)
	a7 = base.I32_rotl(aO^aL, h)
	a8 = a7 + aw
	a9 = base.I32_rotl(aS^a8, e)
	ba = a9 + a0
	bb = base.I32_rotl(ba^a7, f)
	K = bb + a8
	L = base.I32_rotl(K^a9, g)
	N = L + ba
	bc = base.I32_rotl(N^bb, h)
	bd = am + 2
	if uint32(bd) < 18 {
		aa = L
		ab = C
		ac = F
		ad = I
		ae = J
		af = N
		ag = D
		ah = G
		x = aZ
		y = a6
		z = bc
		A = aR
		ai = B
		aj = E
		ak = H
		al = K
		am = bd
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = ch + K
	ci = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = ci + H
	cj = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = cj + E
	ck = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = ck + B
	cl = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = cl + aR
	cm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = cm + bc
	cn = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = cn + a6
	co = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = co + aZ
	cp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = cp + G
	cq = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = cq + D
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
	cr = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	*(*int32)(unsafe.Add(a, uint32(l0+132))) = cr + N
	cs = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = cs + J
	be = l0 + 76
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
	*(*int32)(unsafe.Add(a, uint32(l0+140))) = bf + I
	bh = l0 + 80
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = bi + F
	bj = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = bj + C
	ct = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = ct + L
	if bg != 0 {
		goto i
	}
	bk = bi + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bk
	if bk != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = bj + 1
i:
	bl = 16
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	bm = bl
z:
	bn = l0 + 92 + (16-bm)<<2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bo == bp {
		w = bq
		goto y
	}
	cv = base.I32_rem_u_s(bo, o)
	O = cv
	goto h
j:
	if uint32(Y) <= uint32(n) {
		goto b
	}
	if o != 0 {
		O = l
		goto h
	}
	goto b
l:
	v = 132
	goto m
s:
	j = d
	goto a
t:
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cD != 0 {
		j = d
		goto a
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(d+12))))
	if uint32(cE) <= uint32(bA) {
		goto B
	}
	j = d
	goto a
g:
	bD = k + 136
	cU = *(*int64)(unsafe.Add(a, uint32(bD)))
	X = cU + -1
	*(*int64)(unsafe.Add(a, uint32(bD))) = X
	bE = k + 128
	cV = *(*int64)(unsafe.Add(a, uint32(bE)))
	if X <= cV {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(bE))) = X
	goto c
v:
	bY = W
	goto w
B:
	j = d
	goto a
x:
	Fn2277(m, b, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+120))) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if cI == 6 {
		goto C
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bH = i + 8
	bI = 10000
	T = 0
D:
	U = *(*int32)(unsafe.Add(a, uint32(bH)))
	if U != 0 {
		goto E
	}
	bJ = 1
F:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ
	if U == 0 {
		goto G
	}
	bK = T + -1
	if uint32(T) < 2 {
		goto H
	}
	cJ = Fn12314(m)
	a = m.M
I:
	if uint32(bK) < 100 {
		goto J
	}
	bL = 100
K:
	bM = bI + -1
	if bM != 0 {
		bI = bM
		T = bL
		goto D
	}
	Fn2215(m, 21, 17058115, 0)
	a = m.M
G:
	V = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if V == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V+96))) = b
M:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = V
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bN
	*(*int32)(unsafe.Add(a, uint32(i+20))) = b
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bN
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL + bO
	bP = i + 4
	cM = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = cM + bO
	goto d
C:
	bQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bR < 1 {
		goto N
	}
	bS = bR + -1
O:
	cN = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[29])))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+100)))
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	bU = cO + int32(uint32(bT)>>3)&536870908
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = int32(1) << (uint(bT) % 32)
	*(*int32)(unsafe.Add(a, uint32(bU))) = int32(int64(bV) | int64(bW))
	if bV&bW != 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cP + 1
	goto d
E:
	bJ = U
	goto F
H:
	cK = Fn12334(m, 0)
	a = m.M
	goto I
J:
	bL = bK
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b
	goto M
N:
	bS = 132
	goto O
}
func Fn2285(m *base.Module, l0 int32) {
	a := m.M
	var aw, v, Y, d, Z, aa, e, f, w, i, x, ax, y, j, z, ay int32
	var A, k, B, az, C, l, D, aA, E, n, o, ab, p, F, aB, ac int32
	var G, H, aC, ad, I, J, aD, ae, K, L, aE, af, N, O, ag, b int32
	var c, P, ah, ai, Q, aF, aj, g, aG, ak, q, al, r, R, aH, am int32
	var an, s, S, aI, ao, ap, t, T, aJ, aq, ar, u, U, aK, as, V int32
	var at, aL, aM, W, aN, h, au, aO, av, X int32
	_, _, _, _, _, _ = ax, ay, az, aA, aG, aN
	if l0 == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if aw == 0 {
		goto c
	}
	v = 0
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+712+v*12)))
	if Y == 0 {
		goto l
	}
	d = Y
m:
	Z = d + 48
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = 3
	f = 0
	w = d + 40
n:
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = i & 3
	if x != 1 {
		goto o
	}
	ax = Fn12314(m)
	a = m.M
	y = d + 40
p:
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = j & 3
	if z != 1 {
		goto q
	}
	ay = Fn12314(m)
	a = m.M
	A = d + 40
r:
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	B = k & 3
	if B != 1 {
		goto s
	}
	az = Fn12314(m)
	a = m.M
	C = d + 40
t:
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	D = l & 3
	if D != 1 {
		goto u
	}
	aA = Fn12314(m)
	a = m.M
	E = d + 40
v:
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	o = n & 3
	ab = 1
	p = base.B2i32(o != ab)
	if o == ab {
		b = p
		goto a
	}
	if e == o {
		b = p
		goto a
	}
	if f|base.B2i32(o != 3) == 0 {
		b = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aB = base.B2i32(F == n)
	if F == n {
		goto w
	}
	ac = F
x:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac
	if aB == 0 {
		goto v
	}
	b = p
a:
	if b != 0 {
		goto b
	}
	c = d + 40
	P = 0
y:
	ah = P + -1
	if uint32(P) < 2 {
		goto z
	}
	ai = Fn12373(m)
	a = m.M
	if ai != 0 {
		goto A
	}
d:
	if uint32(ah) < 10 {
		goto B
	}
	ak = 10
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	switch q&3 + -1 {
	case 0:
		goto C
	default:
	case 2:
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == q {
		goto D
	}
	at = V
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if V != q {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(d+24))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = aM + 20
	aN = Fn2274(m, d, W)
	a = m.M
	h = (d + -1) & -4194304
	au = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if au != 0 {
		goto F
	}
	Fn2275(m, h, W)
	a = m.M
f:
	if aa != 0 {
		d = aa
		goto m
	}
l:
	av = v + 1
	if av != 75 {
		v = av
		goto k
	}
c:
	X = 0
	base.MemoryFill(m, l0+196, X, int32(516))
	base.MemoryCopy(m, l0+712, int32(17114696), int32(900))
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = X
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = X
	return
G:
	b = N
	goto a
o:
	N = 1
	if e == x {
		b = N
		goto a
	}
	if f|base.B2i32(x != 3) == 0 {
		b = N
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O == i {
		goto H
	}
	ag = O
I:
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if O != i {
		goto n
	}
	goto G
q:
	K = 1
	if e == z {
		b = K
		goto a
	}
	if f|base.B2i32(z != 3) == 0 {
		b = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	aE = base.B2i32(L == j)
	if L == j {
		goto J
	}
	af = L
K:
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	if aE == 0 {
		goto p
	}
	b = K
	goto a
s:
	I = 1
	if e == B {
		b = I
		goto a
	}
	if f|base.B2i32(B != 3) == 0 {
		b = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	aD = base.B2i32(J == k)
	if J == k {
		goto L
	}
	ae = J
M:
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if aD == 0 {
		goto r
	}
	b = I
	goto a
u:
	G = 1
	if e == D {
		b = G
		goto a
	}
	if f|base.B2i32(D != 3) == 0 {
		b = G
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = base.B2i32(H == l)
	if H == l {
		goto N
	}
	ad = H
O:
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	if aC == 0 {
		goto t
	}
	b = G
	goto a
w:
	ac = n&-4 | e
	goto x
N:
	ad = l&-4 | e
	goto O
L:
	ae = k&-4 | e
	goto M
J:
	af = j&-4 | e
	goto K
H:
	ag = i&-4 | e
	goto I
z:
	Q = 0
	aF = m.G0
	aj = 16
	g = aF - aj
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(Q)
	aG = Fn12325(m, 20130276, Q, g, Q)
	a = m.M
	m.G0 = g + aj
	goto d
A:
	*(*int32)(unsafe.Add(a, _consts[30])) = ai
	goto d
B:
	ak = ah
	goto e
C:
	al = Fn12373(m)
	a = m.M
	if al != 0 {
		goto P
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	switch r&3 + -1 {
	case 0:
		goto Q
	default:
	case 2:
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(R == r)
	if R == r {
		goto R
	}
	am = R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if aH == 0 {
		goto g
	}
	goto b
P:
	*(*int32)(unsafe.Add(a, _consts[30])) = al
	goto g
Q:
	an = Fn12373(m)
	a = m.M
	if an != 0 {
		goto T
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	switch s&3 + -1 {
	case 0:
		goto U
	default:
	case 2:
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = base.B2i32(S == s)
	if S == s {
		goto V
	}
	ao = S
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if aI == 0 {
		goto h
	}
	goto b
R:
	am = r | 3
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[30])) = an
	goto h
U:
	ap = Fn12373(m)
	a = m.M
	if ap != 0 {
		goto X
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	switch t&3 + -1 {
	case 0:
		goto Y
	default:
	case 2:
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = base.B2i32(T == t)
	if T == t {
		goto Z
	}
	aq = T
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aJ == 0 {
		goto i
	}
	goto b
V:
	ao = s | 3
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[30])) = ap
	goto i
Y:
	ar = Fn12373(m)
	a = m.M
	if ar != 0 {
		goto ab
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	switch u&3 + -1 {
	case 0:
		P = ak
		goto y
	default:
	case 2:
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = base.B2i32(U == u)
	if U == u {
		goto ac
	}
	as = U
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if aK == 0 {
		goto j
	}
	goto b
Z:
	aq = t | 3
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[30])) = ar
	goto j
ac:
	as = u | 3
	goto ad
D:
	at = q | 3
	goto E
F:
	aO = *(*int32)(unsafe.Add(a, uint32(h+80)))
	if au == aO {
		Fn2276(m, h, W)
		a = m.M
		goto f
	}
	Fn2277(m, h, 0)
	a = m.M
	goto f
}
func Fn2444(m *base.Module, l0 int32) int32 {
	a := m.M
	var a9, b, E, Z, F, ba, aa, G, bb, u, H, bc, I, ab, bd, ac int32
	var be, o, J, ad, bf, ae, bg, af, ag, bh, g, ah, bi, bj, ai, h int32
	var bk, aj, p, bl, bm, K, bn, L, v, bo, ak, bp, bq, al, br, bs int32
	var i, am, bt, bu, an, ao, w, x, bv, bw, ap, c, aq, ar, as, bx int32
	var at, au, av, aw, ax, N, ay, by, az, bz, f, aA, aB, aC, O, P int32
	var Q, bA, R, S, q, aD, aE, bB, T, aF, bC, aG, e, aH, aI, U int32
	var r, y, V, W, bD, bE, aJ, s, z, bF, aK, aL, aM, aN, aO, j int32
	var aP, aQ, bG, aR, aS, aT, bH, aU, bI, A, d, aV, aW, aX, aY, bJ int32
	var aZ, bK, k, a0, bL, bM, a1, a2, bN, l, a3, bO, bP, a4, B, a5 int32
	var a6, n, bQ, a7, t, bR, bS, X, bT, Y, C, bU, a8, bV, D int32
	_, _ = bp, bV
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	E = Fn4796(m)
	a = m.M
	if E != 0 {
		goto n
	}
	J = 0
o:
	if J == 0 {
		goto p
	}
	ad = 0
	if J < ad {
		D = ad
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = 12
	bg = *(*int32)(unsafe.Add(a, uint32(bf+ae)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	af = 48
	ag = b + af
	bh = m.G0
	g = bh - af
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	ah = g + ae
	Fn2994(m, ah)
	a = m.M
	bi = Fn3065(m, ah, 17038878, ag)
	a = m.M
	if -1 < bi {
		goto q
	}
	Fn2998(m, g+12)
	a = m.M
	ai = 0
r:
	m.G0 = g + 48
	D = ai
g:
	m.G0 = b + 64
	return D
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != 0 {
		goto s
	}
	bk = Fn4125(m)
	a = m.M
	aj = Fn4796(m)
	a = m.M
	if aj == 0 {
		goto a
	}
	p = Fn1801(m, aj, 20276392)
	a = m.M
	if p == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if bm&2 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if K+-1 < 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p+12)))
	L = K<<2 + bn + -4
	v = K
t:
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if bo == l0 {
		goto u
	}
	ak = v + -1
	if ak < 1 {
		goto a
	}
	L = L + -4
	v = ak
	goto t
n:
	Z = Fn1801(m, E, 20276392)
	a = m.M
	if Z != 0 {
		u = Z
		goto v
	}
	F = -1
	ba = Fn4117(m)
	a = m.M
	if ba != 0 {
		o = F
		goto d
	}
	aa = 0
	G = Fn1558(m, aa)
	a = m.M
	if G == aa {
		o = F
		goto d
	}
	bb = Fn1804(m, E, 20276392, G)
	a = m.M
	if bb < 0 {
		o = F
		goto d
	}
	u = G
v:
	H = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if H+-1 < 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u+12)))
	I = H<<2 + bc + -4
	ab = H
x:
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if bd == l0 {
		o = 1
		goto d
	}
	ac = ab + -1
	if 1 <= ac {
		I = I + -4
		ab = ac
		goto x
	}
w:
	be = Fn1567(m, u, l0)
	a = m.M
	o = be >> 31
d:
	J = o
	goto o
q:
	bj = Fn3011(m, g+12)
	a = m.M
	ai = bj
	goto r
s:
	if -1 < h {
		goto y
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	f = 0
h:
	if f != 0 {
		goto z
	}
	n = 0
c:
	bQ = Fn4125(m)
	a = m.M
	a7 = Fn4796(m)
	a = m.M
	if a7 == 0 {
		goto b
	}
	t = Fn1801(m, a7, 20276392)
	a = m.M
	if t == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+87))))
	if bS&2 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if X+-1 < 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t+12)))
	Y = X<<2 + bT + -4
	C = X
A:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bU == l0 {
		goto B
	}
	a8 = C + -1
	if a8 < 1 {
		goto b
	}
	Y = Y + -4
	C = a8
	goto A
C:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = 12
	br = *(*int32)(unsafe.Add(a, uint32(bq+al)))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = m.G0
	i = bs - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	am = i + al
	Fn2994(m, am)
	a = m.M
	bt = Fn3065(m, am, 17039327, b)
	a = m.M
	if -1 < bt {
		goto D
	}
	Fn2998(m, i+12)
	a = m.M
	an = 0
E:
	m.G0 = i + 48
	D = an
	goto g
a:
	Fn4105(m, bk)
	a = m.M
	goto C
u:
	bp = Fn1573(m, p, v+-1, v, 0)
	a = m.M
	goto a
D:
	bu = Fn3011(m, i+12)
	a = m.M
	an = bu
	goto E
z:
	aA = 0
	aB = l0 + 16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC < aA {
		goto i
	}
	O = 0
	P = aA
	Q = aC
F:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	R = O
	S = bA + O<<3
G:
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		goto H
	}
	if q != 20214372 {
		goto I
	}
H:
	aD = R + 1
	if aD <= Q {
		R = aD
		S = S + 8
		goto G
	}
i:
	e = Fn2153(m, f)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	U = 0
	if e == U {
		n = U
		goto c
	}
	r = 1
	y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	V = y + -1
	if V < y {
		goto J
	}
	W = y
K:
	if -1 < W {
		goto L
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bE, 16929449)
	a = m.M
	d = bD
e:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	if d == 0 {
		n = U
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aX == 20213584 {
		goto M
	}
	aY = 12
	bJ = *(*int32)(unsafe.Add(a, uint32(aX+aY)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	aZ = b + 32
	bK = m.G0
	k = bK - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aZ
	a0 = k + aY
	Fn2994(m, a0)
	a = m.M
	bL = Fn3065(m, a0, 17022692, aZ)
	a = m.M
	if -1 < bL {
		goto N
	}
	Fn2998(m, k+12)
	a = m.M
	a1 = 0
O:
	m.G0 = k + 48
	B = a1
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		n = B
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		n = B
		goto c
	}
	Fn2144(m, d)
	a = m.M
	n = B
	goto c
y:
	ao = 0
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	if x == ao {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32]))) = bw + -1
	Fn2197(m, x)
	a = m.M
	c = x
R:
	if h != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
T:
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	av = *(*int32)(unsafe.Add(a, uint32(au+3836)))
	aw = av + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = c + -8
	*(*int32)(unsafe.Add(a, uint32(ax))) = N
	ay = c + -4
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax | by&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	az = au + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	*(*int32)(unsafe.Add(a, uint32(aw))) = N
	f = c
	goto h
l:
	f = at
	goto h
Q:
	ap = Fn4220(m, 20187664)
	a = m.M
	if ap == 0 {
		at = ao
		goto l
	}
	c = ap
	goto R
S:
	aq = Fn2363(m, h, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aq
	if aq != 0 {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	bx = Fn4137(m)
	a = m.M
	at = bx
	goto l
I:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		T = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	T = bB
U:
	aF = 1
	bC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(bC+P<<2))) = q
	aG = R + aF
	if aG <= T {
		O = aG
		P = P + aF
		Q = T
		goto F
	}
	goto i
L:
	aJ = 20275416
	if V < r {
		A = aJ
		goto f
	}
	if y <= r {
		A = aJ
		goto f
	}
	s = W - r
	z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if z&64 == 0 {
		goto V
	}
	if z&32 == 0 {
		goto W
	}
	aK = e + 20
X:
	aL = aK + r
	if s != 1 {
		goto Y
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	aN = aM & 255
	if aM < 0 {
		goto Z
	}
	aO = aN*24 + 20302276
aa:
	d = aO
	goto e
J:
	W = V
	goto K
f:
	d = A
	goto e
V:
	aS = e + 28
	aT = int32(uint32(z)>>2) & 7
	if z&32 != 0 {
		aU = aS
		goto ab
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = bH
ab:
	bI = Fn3056(m, aT, aU+aT*r, s)
	a = m.M
	A = bI
	goto f
W:
	bF = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aK = bF
	goto X
Y:
	j = Fn3042(m, s, 127)
	a = m.M
	if j != 0 {
		goto ac
	}
	d = 0
	goto e
Z:
	aO = aN<<5 + 20301252
	goto aa
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if aP&32 == 0 {
		goto ad
	}
	if aP&64 != 0 {
		goto ae
	}
	aQ = 28
af:
	aR = j + aQ
ag:
	if s == 0 {
		A = j
		goto f
	}
	base.MemoryCopy(m, aR, aL, s)
	d = j
	goto e
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aR = bG
	goto ag
ae:
	aQ = 20
	goto af
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	a2 = b + 16
	bN = m.G0
	l = bN - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a2
	a3 = l + 12
	Fn2994(m, a3)
	a = m.M
	bO = Fn3065(m, a3, 16781215, a2)
	a = m.M
	if -1 < bO {
		goto ah
	}
	Fn2998(m, l+12)
	a = m.M
	a4 = 0
ai:
	m.G0 = l + 48
	B = a4
	goto P
N:
	bM = Fn3011(m, k+12)
	a = m.M
	a1 = bM
	goto O
ah:
	bP = Fn3011(m, l+12)
	a = m.M
	a4 = bP
	goto ai
aj:
	D = n
	goto g
b:
	Fn4105(m, bQ)
	a = m.M
	goto aj
B:
	bV = Fn1573(m, t, C+-1, C, 0)
	a = m.M
	goto b
}
func Fn2494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bj, f, ac, ad, ae, e, g, bk, af, t, u, r, n, v, ag, ah int32
	var i, j, w, bl, b, bm, ai, x, aj, bn, ak, bo, al, y, am, z int32
	var bp, an, ao, A, ap, aq, ar, bq, B, as, br, C, at, au, av, aw int32
	var D, ax, ay, bs, o, E, bt, c, bu, az, F, aA, bv, aB, bw, aC int32
	var G, aD, H, bx, aE, aF, I, aG, aH, aI, by, J, aJ, bz, K, aK int32
	var aL, aM, aN, L, aO, aP, bA, p, aQ, N, O, aR, aS, aT, P, aU int32
	var bB, aV, Q, R, aW, aX, S, T, aY, aZ, a0, U, a1, bC, a2, V int32
	var W, bD, q, a3, bE, a4, X, Y, d, a5, bF, a6, a7, a8, a9, ba int32
	var bb, bc, Z, bd, bG, be, bH, s, k, aa, bf, bg, l, bh, bi, ab int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, h int64
	bj = m.G0
	f = bj - 64
	m.G0 = f
	if l0 != l1 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ad = l0 + 8
	ae = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	g = l0 + 32
	if e != g {
		af = e
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bk < 1 {
		t = e
		goto x
	}
	bI = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bP
	af = f
w:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(ad))) = h
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	t = af
x:
	if ac < 1 {
		goto y
	}
	u = t
	r = ac
z:
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	if n == 0 {
		i = r
		goto b
	}
	if n == 20214372 {
		i = r
		goto b
	}
	v = r + -1
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		i = v
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		i = v
		goto b
	}
	Fn2144(m, n)
	a = m.M
	i = v
b:
	if 0 < i {
		u = u + 8
		r = i
		goto z
	}
y:
	if e == g {
		goto A
	}
	Fn2365(m, t)
	a = m.M
A:
	ab = 20198636
m:
	m.G0 = f + 64
	return ab
v:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j != 20190240 {
		goto B
	}
	w = 0
	bl = m.G0
	b = bl - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	bm = Fn1785(m, l1, b+24, b+20, b+16, b+12)
	a = m.M
	if bm == w {
		o = w
		goto c
	}
	ai = l0 + 12
C:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		ak = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = bn
D:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = Fn2442(m, l0, ak, bo, b+28)
	a = m.M
	if al < 0 {
		goto E
	}
	if al == 0 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = -1
	*(*int32)(unsafe.Add(a, uint32(y+4))) = am
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 20214372
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + am
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	if ao != 0 {
		goto f
	}
	Fn2144(m, z)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay
	if ay != 0 {
		goto n
	}
	Fn2144(m, D)
	a = m.M
n:
	bs = Fn1785(m, l1, b+24, b+20, b+16, b+12)
	a = m.M
	if bs != 0 {
		goto C
	}
	o = 0
c:
	m.G0 = b + 32
	l = o
a:
	bh = 0
	if l < bh {
		goto G
	}
	bi = 20198636
H:
	ab = bi
	goto m
B:
	if j != 20193232 {
		goto I
	}
	E = 0
	bt = m.G0
	c = bt - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	bu = Fn1785(m, l1, c+24, c+20, c+16, c+12)
	a = m.M
	if bu == E {
		p = E
		goto d
	}
	az = l0 + 12
J:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aA {
		aB = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aA + 1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = bv
K:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = Fn2442(m, l0, aB, bw, c+28)
	a = m.M
	if aC < 0 {
		goto L
	}
	if aC == 0 {
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = -1
	*(*int32)(unsafe.Add(a, uint32(G+4))) = aD
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 20214372
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx + aD
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	if aF != 0 {
		goto g
	}
	Fn2144(m, H)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aP
	if aP != 0 {
		goto o
	}
	Fn2144(m, L)
	a = m.M
o:
	bA = Fn1785(m, l1, c+24, c+20, c+16, c+12)
	a = m.M
	if bA != 0 {
		goto J
	}
	p = 0
d:
	m.G0 = c + 32
	l = p
	goto a
h:
	o = -1
	goto c
p:
	Fn2144(m, aw)
	a = m.M
	goto h
F:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = as + 1
N:
	br = Fn2436(m, l0, B, bq)
	a = m.M
	if br == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto h
	}
	au = -1
	av = at + au
	*(*int32)(unsafe.Add(a, uint32(C))) = av
	if av != 0 {
		o = au
		goto c
	}
	aw = C
	goto p
E:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto h
	}
	aq = -1
	ar = ap + aq
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar == 0 {
		aw = A
		goto p
	}
	o = aq
	goto c
I:
	if j == 20213584 {
		goto i
	}
	if j == 20214160 {
		goto i
	}
	aQ = 20213584
	N = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if N != 0 {
		goto O
	}
	O = j
P:
	if O != aQ {
		goto Q
	}
	R = 1
q:
	if R != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aX = 20214160
	S = *(*int32)(unsafe.Add(a, uint32(aW+172)))
	if S != 0 {
		goto R
	}
	T = aW
S:
	if T != aX {
		goto T
	}
	W = 1
r:
	if W == 0 {
		goto U
	}
i:
	bD = Fn2497(m, l0, l1)
	a = m.M
	l = bD
	goto a
j:
	p = -1
	goto d
s:
	Fn2144(m, aN)
	a = m.M
	goto j
M:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ + 1
V:
	bz = Fn2436(m, l0, J, by)
	a = m.M
	if bz == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto j
	}
	aL = -1
	aM = aK + aL
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	if aM != 0 {
		p = aL
		goto d
	}
	aN = K
	goto s
L:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		goto j
	}
	aH = -1
	aI = aG + aH
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	if aI == 0 {
		aN = I
		goto s
	}
	p = aH
	goto d
U:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 20213584 {
		X = q
		goto t
	}
	if q == 20214160 {
		X = q
		goto t
	}
	a3 = 20213584
	bE = Fn2627(m, q, a3)
	a = m.M
	if bE != 0 {
		goto W
	}
	a4 = 20214160
X:
	X = a4
t:
	Y = 0
	d = Fn2624(m, X, Y)
	a = m.M
	if d == Y {
		s = Y
		goto e
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(d+96))) = a5
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	if l1 == a5 {
		goto u
	}
	bF = Fn2452(m, d, l1)
	a = m.M
	if bF == 0 {
		goto u
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		s = a6
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		s = a6
		goto e
	}
	Fn2144(m, d)
	a = m.M
	k = 0
Y:
	if k != 0 {
		goto Z
	}
	ab = 0
	goto m
k:
	R = Q
	goto q
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if aT < 1 {
		Q = aS
		goto k
	}
	P = N + 16
	aU = aT
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if bB == aQ {
		goto ab
	}
	aV = aU + -1
	if aV == 0 {
		Q = aS
		goto k
	}
	P = P + 4
	aU = aV
	goto aa
ac:
	Q = 0
	goto k
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(O+128)))
	if aR != 0 {
		O = aR
		goto P
	}
	goto ac
ab:
	R = 1
	goto q
l:
	W = V
	goto r
R:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if a0 < 1 {
		V = aZ
		goto l
	}
	U = S + 16
	a1 = a0
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if bC == aX {
		goto ae
	}
	a2 = a1 + -1
	if a2 == 0 {
		V = aZ
		goto l
	}
	U = U + 4
	a1 = a2
	goto ad
af:
	V = 0
	goto l
T:
	aY = *(*int32)(unsafe.Add(a, uint32(T+128)))
	if aY != 0 {
		T = aY
		goto S
	}
	goto af
ae:
	W = 1
	goto r
Z:
	aa = Fn2497(m, l0, k)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		l = aa
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		l = aa
		goto a
	}
	Fn2144(m, k)
	a = m.M
	l = aa
	goto a
W:
	a4 = a3
	goto X
e:
	k = s
	goto Y
u:
	a9 = *(*int32)(unsafe.Add(a, _consts[10]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+3836)))
	bb = ba + 4
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Z = d + -8
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z
	bd = d + -4
	bG = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc | bG&3
	be = a9 + 3824
	bH = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bH + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z
	s = d
	goto e
G:
	bi = bh
	goto H
}
func Fn2510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, l, aa, w, x, y, n, o, ab, z, p, A, j, B, ac, k int32
	var q, e, C, D, ad, r, E, F, G, s, i, c, d, ae, f, af int32
	var H, I, g, ag, J, ah, K, t, L, N, ai, h, O, P, Q, R int32
	var u, S, T, U, V, v, aj, W, ak, X, Y, b int32
	_, _ = ab, ah
	Z = m.G0
	l = Z - 16
	m.G0 = l
	if l0 != l1 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != 0 {
		goto h
	}
	w = 20150616
i:
	b = w
a:
	m.G0 = l + 16
	return b
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 20213584 {
		goto j
	}
	if x != 20214160 {
		goto k
	}
j:
	y = 12
	n = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	ab = base.B2i32(o < n)
	if o < n {
		goto l
	}
	z = l0
m:
	if o < n {
		goto n
	}
	p = l1
o:
	A = 0
	j = 0
p:
	B = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if j <= B {
		goto q
	}
	b = 20150616
	goto a
h:
	w = 20150632
	goto i
k:
	i = 0
	c = Fn571(m, l1)
	a = m.M
	if c == i {
		b = i
		goto a
	}
r:
	d = Fn572(m, c)
	a = m.M
	if d == 0 {
		goto s
	}
	ae = m.G0
	f = ae - 16
	m.G0 = f
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 20225472 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if H != -1 {
		N = H
		goto c
	}
t:
	I = Fn2165(m, d)
	a = m.M
	if I != -1 {
		N = I
		goto c
	}
	g = Fn4125(m)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(g+4)))
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if ag == J {
		goto u
	}
	Fn4105(m, g)
	a = m.M
	h = -1
b:
	m.G0 = f + 16
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	if -1 < h {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		b = i
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		b = i
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = i
	goto a
l:
	z = l1
	goto m
n:
	p = l0
	goto o
q:
	ac = *(*int32)(unsafe.Add(a, uint32(p+20)))
	k = ac + j<<3
	q = j
w:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		goto x
	}
	if e != 20214372 {
		goto y
	}
x:
	C = q + 1
	if C <= B {
		k = k + 8
		q = C
		goto w
	}
	b = 20150616
	goto a
y:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
z:
	ad = *(*int32)(unsafe.Add(a, uint32(k+4)))
	r = Fn2442(m, z, e, ad, l+12)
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
e:
	if r != 0 {
		goto A
	}
	G = A
B:
	if -1 < r {
		goto C
	}
	s = 0
D:
	if r == 0 {
		A = s
		j = q + 1
		goto p
	}
	b = s
	goto a
A:
	G = 20150632
	goto B
C:
	s = G
	goto D
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	v = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if W == v {
		X = v
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = ak
E:
	if X != 0 {
		goto F
	}
	Y = 20150616
G:
	b = Y
	goto a
H:
	u = 20150632
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		b = u
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		b = u
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = u
	goto a
c:
	ai = Fn2442(m, l0, d, N, f+12)
	a = m.M
	h = ai
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	ah = Fn4103(m, J, 17037031, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		h = -1
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		h = t
		goto b
	}
	Fn2144(m, g)
	a = m.M
	h = t
	goto b
v:
	if h == 0 {
		goto r
	}
	goto H
F:
	Y = v
	goto G
}
func Fn2711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, aL, j, aM, e, H, I, J, K, r, L, aN, h, N, aO int32
	var aP, O, v, P, Q, aQ, R, S, aR, aS, aT, aU, aV, w, T, U int32
	var aW, o, V, aX, aY, W, aZ, X, a0, Y, a1, Z, s, aa, ab, ac int32
	var a2, x, ad, ae, c, af, f, p, ag, ah, ai, aj, a3, a4, ak, al int32
	var q, y, am, an, a5, t, a6, z, a7, a8, a9, ba, i, bb, k, d int32
	var ao, ap, aq, ar, l, b, n, as, bc, at, au, bd, be, av, bf, A int32
	var aw, ax, ay, g, bg, bh, bi, az, B, aA, aB, bj, aC, aD, C, bk int32
	var bl, D, bm, bn, bo, aE, aF, bp, E, aG, aH, aI, aJ, aK, u int32
	_, _ = aV, ba
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = F & 32
	if F&16 == 0 {
		goto r
	}
	if G == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aL, 16959336)
	a = m.M
	return -1
b:
	as = -1
	if b == 0 {
		u = as
		goto h
	}
	if n != 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = bc
u:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bg&2 == 0 {
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	bi = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	az = bi + -1
	B = bh + az*28
	aA = B + 91548
	if 10 < uint32(az) {
		goto w
	}
	aB = B + 97240
x:
	bj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	if bj == l0 {
		goto y
	}
	aC = aB
z:
	aD = aC + 16
A:
	C = *(*int32)(unsafe.Add(a, uint32(aD)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if bk&64 != 0 {
		goto B
	}
	bl = Fn1839(m, C, g, b, 0, 1)
	a = m.M
	aG = bl
C:
	if n == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	u = aG >> 31
h:
	return u
r:
	if G == 0 {
		goto D
	}
	aN = m.G0
	h = aN - 16
	m.G0 = h
	N = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if N&512 == 0 {
		goto E
	}
	if N&2 == 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	O = aP + -1
	v = aO + O*28
	P = v + 91548
	if 10 < uint32(O) {
		goto G
	}
	Q = v + 97240
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	if aQ == l0 {
		goto I
	}
	R = Q
J:
	S = R + 16
K:
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	aS = Fn1799(m, aR, 20279936, h+12)
	a = m.M
	if aS != 0 {
		goto d
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[34]))
	aV = Fn4103(m, aU, 16966638, aT)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if o != 0 {
		goto L
	}
	V = 0
	aX = *(*int32)(unsafe.Add(a, _consts[34]))
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if W == V {
		X = V
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aZ
M:
	a0 = Fn4118(m, X, aX)
	a = m.M
	if a0 != 0 {
		goto N
	}
	return -1
s:
	j = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn2625(m, 20158932, j)
	a = m.M
	if e == j {
		r = j
		goto e
	}
	Fn2201(m, e)
	a = m.M
	if l0 == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 1
m:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l0
	I = Fn3211(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = I
	if I != 0 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		r = j
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		r = j
		goto e
	}
	Fn2144(m, e)
	a = m.M
	L = 0
P:
	b = L
	n = j
	goto b
e:
	L = r
	goto P
O:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	r = e
	goto e
D:
	a5 = m.G0
	t = a5 - 16
	m.G0 = t
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = a6 & 655
	switch z + -1 {
	case 0:
		i = 286
		goto a
	case 1, 4, 5, 6:
		goto n
	case 2:
		goto Q
	case 3:
		goto R
	case 7:
		goto S
	default:
	}
	switch z + -128 {
	case 0:
		goto T
	case 1:
		goto n
	case 2:
		goto U
	default:
	}
	if z == 642 {
		goto V
	}
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ba = Fn4103(m, a9, 16839653, t)
	a = m.M
	l = a8
c:
	m.G0 = t + 16
	b = l
	n = 0
	goto b
f:
	if c != 0 {
		goto W
	}
	return -1
L:
	x = Fn2068(m, l1, l0, o, 0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		c = x
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		c = x
		goto f
	}
	Fn2144(m, o)
	a = m.M
	c = x
	goto f
E:
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	T = Fn12692(m, w, 46)
	a = m.M
	if T == 0 {
		goto X
	}
	U = Fn3049(m, w, T-w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	if U == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn3209(m, aW, h+12)
	a = m.M
	goto d
F:
	S = l0 + 132
	goto K
G:
	Q = P
	goto H
I:
	R = P
	goto J
X:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 20285136
	goto d
N:
	Y = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = a1 + 88
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	if s == Y {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto j
	}
	Fn2144(m, s)
	a = m.M
j:
	ac = 0
	a2 = Fn2068(m, l1, l0, ac, ac)
	a = m.M
	c = a2
	goto f
W:
	af = 0
	f = Fn2625(m, 20185492, af)
	a = m.M
	if f == af {
		goto g
	}
	Fn2201(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if p != c {
		goto Y
	}
	q = f
o:
	y = 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		b = q
		n = y
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		b = q
		n = y
		goto b
	}
	Fn2144(m, c)
	a = m.M
	b = q
	n = y
	goto b
g:
	q = 0
	goto o
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
Z:
	ah = f + 8
	*(*int32)(unsafe.Add(a, uint32(ah))) = c
	if p == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto k
	}
	Fn2144(m, p)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a4 = Fn1464(m, f, a3)
	a = m.M
	if !(a4 <= -1) {
		q = f
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
	goto g
a:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 0
	d = Fn2625(m, 20158720, k)
	a = m.M
	if d == k {
		l = k
		goto c
	}
	Fn2201(m, d)
	a = m.M
	if l0 == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ao {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao + 1
p:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l0
	ap = Fn3211(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ap
	if ap != 0 {
		goto aa
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		l = k
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		l = k
		goto c
	}
	Fn2144(m, d)
	a = m.M
	l = k
	goto c
V:
	i = 292
	goto a
Q:
	i = 291
	goto a
S:
	i = 290
	goto a
R:
	i = 289
	goto a
U:
	i = 288
	goto a
T:
	i = 287
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = i
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	l = d
	goto c
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = Fn12685(m, at)
	a = m.M
	if -1 < au {
		goto ab
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, be, 16900328)
	a = m.M
	A = bd
ac:
	if A != 0 {
		g = A
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		u = as
		goto h
	}
	ax = -1
	ay = aw + ax
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		u = ax
		goto h
	}
	Fn2144(m, b)
	a = m.M
	return -1
ab:
	av = 0
	bf = Fn3050(m, at, au, 1, av, av)
	a = m.M
	A = bf
	goto ac
v:
	aD = l0 + 132
	goto A
w:
	aB = aA
	goto x
y:
	aC = aA
	goto z
B:
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if bm&32 != 0 {
		goto ad
	}
	if D == 20193232 {
		goto ae
	}
	bn = Fn2627(m, D, 20193232)
	a = m.M
	if bn == 0 {
		goto af
	}
ae:
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bo, 16792923)
	a = m.M
	E = -1
q:
	aG = E
	goto C
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 1
ah:
	bp = Fn1792(m, C, g, b)
	a = m.M
	E = bp
	goto q
af:
	Fn4147(m, 16960634, 2799)
	a = m.M
	E = -1
	goto q
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, q, r, g, s, L, t, N, O, P, u, h, v, w, Q int32
	var x, y, i, e, R, S, b, j, T, U, V, z, k, A, B, W int32
	var C, D, f, X, Y, l, Z, aa, ab, n, o, E, F, G, H, ac int32
	var I, J, p, ad, d int32
	K = m.G0
	c = K - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto f
	}
	g = q + 4
	s = r
g:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn2696(m, l0, s, 0, L)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t != 0 {
		g = g + 4
		s = t
		goto g
	}
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if N&2 == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	u = P + -1
	h = O + u*28
	v = h + 91548
	if 10 < uint32(u) {
		goto i
	}
	w = h + 97240
j:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	if Q == l0 {
		goto k
	}
	x = w
l:
	y = x + 20
m:
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if i != 0 {
		goto n
	}
	d = 0
a:
	m.G0 = c + 16
	return d
h:
	y = l0 + 180
	goto m
i:
	w = v
	goto j
k:
	x = v
	goto l
n:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	R = Fn1785(m, i, c+12, e, c+8, e)
	a = m.M
	if R == 0 {
		d = e
		goto a
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if b == 20198636 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j < 1 {
		goto b
	}
	if 1073741823 < uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if T&2 == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = *(*int32)(unsafe.Add(a, uint32(b+180)))
	z = V + -1
	k = U + z*28
	A = k + 91548
	if 10 < uint32(z) {
		goto r
	}
	B = k + 97240
s:
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	if W == b {
		goto t
	}
	C = B
u:
	D = C + 16
v:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	if f == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&32 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l == 20193232 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if Z&536870912 != 0 {
		goto d
	}
	aa = Fn2627(m, l, 20193232)
	a = m.M
	if aa != 0 {
		goto d
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	n = -1
w:
	if -1 < n {
		goto x
	}
	o = -1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		d = o
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		d = o
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = o
	goto a
y:
	d = p
	goto a
b:
	p = 0
	ad = Fn1785(m, i, c+12, p, c+8, p)
	a = m.M
	if ad != 0 {
		goto o
	}
	goto y
q:
	D = b + 132
	goto v
r:
	B = A
	goto s
t:
	C = A
	goto u
c:
	ac = Fn2744(m, b, l1, l2)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	if 0 <= ac {
		goto b
	}
	d = -1
	goto a
x:
	if n == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
d:
	ab = Fn1831(m, f, l1)
	a = m.M
	n = ab
	goto w
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, h, k, T, b, c, o, p, l, i, z, U, A, V, B, C int32
	var W, X, D, Y, E, j, n, F, d, e, Z, G, aa, ab, ac, H int32
	var q, r, I, s, t, ad, J, K, f, g, ae, L, af, N, ag, ah int32
	var O, u, v, P, w, x, ai, Q, R, aj, ak, al, y int32
	_ = al
	S = m.G0
	h = S - 16
	m.G0 = h
	if -1 < l2 {
		b = l2
		goto e
	}
	k = 0
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	if T != 0 {
		k = k + 4
		goto f
	}
	b = (k + 0) >> 2
e:
	if b == 0 {
		goto b
	}
	c = l1 + b<<2
	if uint32(c) <= uint32(l1) {
		A = 0
		goto g
	}
	o = 0
	p = l1
h:
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(l) <= uint32(o) {
		i = o
		goto i
	}
	if 1114111 < uint32(l) {
		goto j
	}
	i = l
i:
	z = p + 4
	if uint32(z) < uint32(c) {
		o = i
		p = z
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(U) < uint32(i) {
		C = i
		goto k
	}
	A = i
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b <= V-B {
		D = B
		goto c
	}
	C = A
k:
	W = Fn2996(m, l0, b, C)
	a = m.M
	if 0 <= W {
		goto l
	}
	y = -1
d:
	m.G0 = h + 16
	return y
m:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1114111
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = Fn4103(m, ak, 16967181, h)
	a = m.M
	y = -1
	goto d
b:
	y = 0
	goto d
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Y + D*E
	n = b << 2
	switch E + -1 {
	default:
	case 1:
		goto n
	case 2:
		goto m
	case 3:
		goto o
	}
	F = l1 + n&-16
	if uint32(F) <= uint32(l1) {
		r = l1
		I = j
		goto p
	}
	d = l1
	e = j
q:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Z)
	G = 4
	aa = *(*int32)(unsafe.Add(a, uint32(d+G)))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(ac)
	H = e + G
	q = d + 16
	if uint32(q) < uint32(F) {
		d = q
		e = H
		goto q
	}
	r = q
	I = H
p:
	if uint32(c) <= uint32(r) {
		goto a
	}
	s = r
	t = I
r:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ad)
	J = s + 4
	if uint32(J) < uint32(c) {
		s = J
		t = t + 1
		goto r
	}
a:
	R = l0 + 20
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + b
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	D = X
	goto c
o:
	if n == 0 {
		goto a
	}
	base.MemoryCopy(m, j, l1, n)
	goto a
n:
	K = l1 + n&-16
	if uint32(K) <= uint32(l1) {
		v = l1
		P = j
		goto s
	}
	f = l1
	g = j
t:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ae)
	L = 4
	af = *(*int32)(unsafe.Add(a, uint32(f+L)))
	*(*uint16)(unsafe.Add(a, uint32(g+2))) = uint16(af)
	N = 8
	ag = *(*int32)(unsafe.Add(a, uint32(f+N)))
	*(*uint16)(unsafe.Add(a, uint32(g+L))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(ah)
	O = g + N
	u = f + 16
	if uint32(u) < uint32(K) {
		f = u
		g = O
		goto t
	}
	v = u
	P = O
s:
	if uint32(c) <= uint32(v) {
		goto a
	}
	w = v
	x = P
u:
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ai)
	Q = w + 4
	if uint32(Q) < uint32(c) {
		w = Q
		x = x + 2
		goto u
	}
	goto a
	goto a
}
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, e, d, aU, s, aV, aW, t, u, aX, aY, R, S, D, k, T int32
	var U, v, V, W, w, aZ, a0, E, X, Y, Z, aa, ab, ac, F, ad int32
	var a1, ae, a2, af, g, ag, a3, o, ah, ai, G, aj, ak, al, am, H int32
	var a4, a5, an, a6, i, ao, I, a7, a8, a9, ba, bb, b, bc, x, bd int32
	var y, be, ap, z, bf, J, l, aq, ar, as, at, K, au, av, aw, L int32
	var ax, ay, bg, p, az, bh, bi, N, bj, bk, bl, bm, bn, f, bo, A int32
	var bp, B, bq, aA, C, br, O, n, aB, aC, aD, aE, P, aF, aG, aH int32
	var Q, aI, aJ, bs, q, aK, bt, bu, r, bv, h, bw, aL, aM, aN, bx int32
	var aO, by, bz, bA, aP, bB, bC, bD, bE, bF, aQ, aR, bG, aS, bH, bI int32
	var j, c int32
	_, _, _ = bb, bn, bF
	aT = m.G0
	e = aT - 32
	m.G0 = e
	d = l2 & 2147483647
	if l3 == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if aU == 0 {
		goto g
	}
	s = 0
	if d != 0 {
		goto o
	}
	g = 20309452
h:
	if g == 0 {
		c = s
		goto a
	}
	ag = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = Fn1791(m, l3+16, ag, l1+d<<2, ag, a3)
	a = m.M
	if o != 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		c = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		c = s
		goto a
	}
	Fn2144(m, g)
	a = m.M
	c = s
a:
	m.G0 = e + 32
	return c
g:
	if uint32(d) < 4 {
		goto q
	}
	H = 0
	a4 = Fn4245(m, 16859831, d, H, 3)
	a = m.M
	if a4 == H {
		c = H
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = a5
r:
	ao = 4
	I = *(*int32)(unsafe.Add(a, uint32(l1+ao)))
	a7 = *(*int32)(unsafe.Add(a, uint32(I+ao)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&16 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16905009
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = Fn4103(m, ba, 16974004, e)
	a = m.M
	c = a9
	goto a
o:
	if -1 < d {
		goto t
	}
	Fn4147(m, 16960884, 40)
	a = m.M
i:
	af = 0
u:
	g = af
	goto h
j:
	T = 0
	U = d
	v = T
	V = T
v:
	W = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	if V&W != 0 {
		E = W
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+85))))
	E = int32(uint32(a0&64) >> 6)
w:
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
x:
	*(*int32)(unsafe.Add(a, uint32(k+v+16))) = w
	Y = U + -1
	if Y != 0 {
		U = Y
		v = v + 4
		V = E
		goto v
	}
	if E == 0 {
		af = k
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	F = k + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = F
	ad = k + -4
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | a1&3
	ae = Z + 3824
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = F
	g = k
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	k = D
	goto j
t:
	if 20 < uint32(d) {
		goto y
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	t = aW + d<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	if u == aV {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12]))) = aY + -1
	Fn2197(m, u)
	a = m.M
	D = u
	goto k
z:
	S = Fn4137(m)
	a = m.M
	if S != 0 {
		k = S
		goto j
	}
	goto i
l:
	R = Fn4222(m, 20216096, d)
	a = m.M
	if R != 0 {
		D = R
		goto k
	}
	goto i
y:
	if 536870907 < uint32(d) {
		goto z
	}
	goto l
p:
	G = Fn3200(m, l0, g, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		c = G
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		c = G
		goto a
	}
	Fn2144(m, o)
	a = m.M
	c = G
	goto a
q:
	if d == 0 {
		c = 20275416
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 1 {
		i = an
		goto r
	}
	a6 = Fn2152(m, an)
	a = m.M
	c = a6
	goto a
s:
	b = Fn3114(m, I, e+28)
	a = m.M
	if b == 0 {
		goto A
	}
	if b&3 == 0 {
		l = b
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc != 0 {
		goto B
	}
	az = b - b
C:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if az == bh {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bi, 16867040)
	a = m.M
A:
	c = 0
	goto a
D:
	if d != 3 {
		r = 0
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&16 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16810050
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	bn = Fn4103(m, bm, 16974004, e+16)
	a = m.M
	c = bl
	goto a
d:
	az = p - b
	goto C
c:
	aq = l + -5
	ar = l + -4
F:
	as = 4
	at = aq + as
	K = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = K
		goto F
	}
	aw = at
	L = K
G:
	ax = 1
	ay = aw + ax
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bg != 0 {
		aw = ay
		L = L + ax
		goto G
	}
	p = ay
	goto d
B:
	x = b + 1
	if x&3 == 0 {
		l = x
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bd == 0 {
		p = x
		goto d
	}
	y = b + 2
	if y&3 == 0 {
		l = y
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if be == 0 {
		p = y
		goto d
	}
	ap = 3
	z = b + ap
	if z&ap == 0 {
		l = z
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bf == 0 {
		p = z
		goto d
	}
	J = b + 4
	if J&3 != 0 {
		p = J
		goto d
	}
	l = J
	goto c
n:
	bv = m.G0
	h = bv - 48
	m.G0 = h
	if i != 0 {
		goto H
	}
	Fn4147(m, 16960939, 3475)
	a = m.M
	j = 0
b:
	m.G0 = h + 48
	c = j
	goto a
E:
	f = Fn3114(m, N, e+28)
	a = m.M
	if f == 0 {
		goto I
	}
	if f&3 == 0 {
		n = f
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bo != 0 {
		goto J
	}
	aK = f - f
K:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aK == bt {
		r = f
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bu, 16867040)
	a = m.M
I:
	c = 0
	goto a
f:
	aK = q - f
	goto K
e:
	aB = n + -5
	aC = n + -4
L:
	aD = 4
	aE = aB + aD
	P = aC + aD
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	aG = -2139062144
	if (16843008-aF|aF)&aG == aG {
		aB = aE
		aC = P
		goto L
	}
	aH = aE
	Q = P
M:
	aI = 1
	aJ = aH + aI
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bs != 0 {
		aH = aJ
		Q = Q + aI
		goto M
	}
	q = aJ
	goto f
J:
	A = f + 1
	if A&3 == 0 {
		n = A
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bp == 0 {
		q = A
		goto f
	}
	B = f + 2
	if B&3 == 0 {
		n = B
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bq == 0 {
		q = B
		goto f
	}
	aA = 3
	C = f + aA
	if C&aA == 0 {
		n = C
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if br == 0 {
		q = C
		goto f
	}
	O = f + 4
	if O&3 != 0 {
		q = O
		goto f
	}
	n = O
	goto e
H:
	bw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bw+84)))
	if aL&134217728 == 0 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM != 0 {
		goto O
	}
	aN = 0
	bx = Fn3078(m, b, r)
	a = m.M
	if bx < aN {
		goto P
	}
	aO = 20275416
Q:
	j = aO
	goto b
N:
	if aL&268435456 == 0 {
		goto R
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bA, 16948094)
	a = m.M
	j = bz
	goto b
O:
	by = Fn3079(m, i+16, aM, b, r)
	a = m.M
	j = by
	goto b
P:
	aO = aN
	goto Q
R:
	aP = 0
	bB = Fn516(m, i, h+4, aP)
	a = m.M
	if !(-1 < bB) {
		bC = *(*int32)(unsafe.Add(a, uint32(i+4)))
		bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
		*(*int32)(unsafe.Add(a, uint32(h))) = bD
		bE = *(*int32)(unsafe.Add(a, _consts[6]))
		bF = Fn4103(m, bE, 16944078, h)
		a = m.M
		j = aP
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aQ != 0 {
		goto S
	}
	Fn515(m, h+4)
	a = m.M
	aR = 0
	bG = Fn3078(m, b, r)
	a = m.M
	if bG < aR {
		goto T
	}
	aS = 20275416
U:
	j = aS
	goto b
S:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = Fn3079(m, bH, aQ, b, r)
	a = m.M
	Fn515(m, h+4)
	a = m.M
	j = bI
	goto b
T:
	aS = aR
	goto U
}
func Fn3217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, b, H, ay, az, c, I, aA, i, aB, J, K, aC, aD, l, aE int32
	var L, n, e, N, O, q, P, Q, R, aF, S, w, T, aG, f, g int32
	var U, aH, aI, aJ, aK, aL, aM, aN, V, x, j, aO, W, X, Y, aP int32
	var aQ, aR, aS, aT, Z, aa, ab, aU, aV, aW, aX, aY, aZ, y, z, r int32
	var A, B, C, s, ac, t, u, a0, a1, a2, a3, a4, D, ad, a5, a6 int32
	var ae, a7, a8, a9, af, E, ag, ah, ba, bb, ai, F, aj, bc, k, bd int32
	var ak, al, be, bf, o, bg, am, p, h, an, ao, v, ap, aq, ar, bh int32
	var as, G, at, bi, d, au, av int32
	var bj, bk, bl, bm, aw int64
	_, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aQ, aS, aV, aX, bb, bf, bg, bh
	ax = m.G0
	b = ax - 48
	m.G0 = b
	H = l1 + 8
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn3813(m, b+24, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if az == 0 {
		goto p
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
g:
	m.G0 = b + 48
	return
p:
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 0
	aA = m.G0
	i = aA - 16
	m.G0 = i
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	J = 1
	K = Fn3128(m, aB, i+12, I, I, J, J)
	a = m.M
	if K != -2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 16904609
	aC = *(*int32)(unsafe.Add(a, _consts[36]))
	aD = Fn4103(m, aC, 16859031, i)
	a = m.M
	f = -1
a:
	m.G0 = i + 16
	if -1 < f {
		goto r
	}
	Fn4485(m, l1)
	a = m.M
	ai = 16904885
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16904580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	bm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	goto g
h:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = 0
	bc = m.G0
	k = bc - 16
	m.G0 = k
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	ak = 1
	al = Fn3128(m, bd, k+12, aj, aj, ak, ak)
	a = m.M
	if al != -2 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16904609
	be = *(*int32)(unsafe.Add(a, _consts[36]))
	bf = Fn4103(m, be, 16859031, k)
	a = m.M
	d = -1
b:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	au = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(d) >> (uint(au) % 32))
	av = d >> (uint(au) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av & 16904755
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av & 16904604
	goto g
r:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	U = 1
	if g == 0 {
		x = U
		goto d
	}
	aH = Fn12698(m, g, 17243816)
	a = m.M
	if aH == 0 {
		x = U
		goto d
	}
	aI = Fn12698(m, g, 17243844)
	a = m.M
	if aI != 0 {
		goto u
	}
	j = 2
c:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	W = 0
	X = 1
	Y = Fn3128(m, aO, b+44, W, W, X, X)
	a = m.M
	if Y != -2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16904624
	aP = *(*int32)(unsafe.Add(a, _consts[36]))
	aQ = Fn4103(m, aP, 16859031, b)
	a = m.M
e:
	ai = 16960350
	goto s
q:
	l = -1
	if !(l < K) {
		aE = Fn4137(m)
		a = m.M
		f = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = Fn3792(m, L)
	a = m.M
	Fn2361(m, L)
	a = m.M
	if n == 0 {
		f = l
		goto a
	}
	e = Fn2166(m, n, 16922543)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	if e == 0 {
		f = l
		goto a
	}
	q = Fn3074(m, e, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	if q == 0 {
		goto w
	}
	R = Fn2366(m, q)
	a = m.M
	if R != 0 {
		goto x
	}
	Fn2365(m, q)
	a = m.M
	aF = Fn4137(m)
	a = m.M
w:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		f = l
		goto a
	}
	w = -1
	T = S + w
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		f = w
		goto a
	}
	Fn2144(m, e)
	a = m.M
	f = w
	goto a
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	Fn2361(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = R
	Fn2365(m, q)
	a = m.M
	f = 0
	goto a
d:
	j = x
	goto c
u:
	aJ = Fn12698(m, g, 17243908)
	a = m.M
	if aJ == 0 {
		j = 3
		goto c
	}
	aK = Fn12698(m, g, 17243940)
	a = m.M
	if aK == 0 {
		j = 4
		goto c
	}
	aL = Fn12698(m, g, 17243968)
	a = m.M
	if aL == 0 {
		j = 5
		goto c
	}
	aM = Fn12698(m, g, 17244036)
	a = m.M
	if aM == 0 {
		j = 6
		goto c
	}
	aN = Fn12698(m, g, 17244092)
	a = m.M
	if aN != 0 {
		goto y
	}
	V = 7
z:
	x = V
	goto d
y:
	V = 8
	goto z
v:
	if !(-1 < Y) {
		aR = *(*int32)(unsafe.Add(a, _consts[1]))
		aS = Fn1132(m, aR)
		a = m.M
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	Z = 0
	aa = 1
	ab = Fn3128(m, aT, b+40, Z, Z, aa, aa)
	a = m.M
	if ab != -2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16809906
	aU = *(*int32)(unsafe.Add(a, _consts[36]))
	aV = Fn4103(m, aU, 16859031, b+16)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2361(m, aY)
	a = m.M
	goto e
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	Fn2361(m, aZ)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = y
	z = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if r == 0 {
		t = z
		u = r
		goto f
	}
	if r != z&255 {
		t = z
		u = r
		goto f
	}
	A = y + 1
	B = 16999567
D:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if s == 0 {
		t = C
		u = s
		goto f
	}
	ac = 1
	if s == C&255 {
		A = A + ac
		B = B + ac
		goto D
	}
	t = C
	u = s
f:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = base.B2i32(u-t&255 == 0)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	Fn2361(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = j
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if c != a2 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	D = Fn2367(m, a3)
	a = m.M
	if D == 0 {
		ag = -1
		goto k
	}
	ad = Fn2367(m, a4)
	a = m.M
	if ad != 0 {
		goto E
	}
	Fn2361(m, D)
	a = m.M
	ah = -1
F:
	if -1 < ah {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = Fn1132(m, ba)
	a = m.M
	goto e
A:
	if -1 < ab {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = Fn1132(m, aW)
	a = m.M
	goto B
k:
	ah = ag
	goto F
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a5 != 0 {
		goto l
	}
	a6 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[46]))
	if ae == a6 {
		goto l
	}
	Fn2361(m, ae)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = a7
l:
	a8 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a8 != 0 {
		goto m
	}
	a9 = 0
	af = *(*int32)(unsafe.Add(a, _consts[48]))
	if af == a9 {
		goto m
	}
	Fn2361(m, af)
	a = m.M
m:
	E = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = D
	*(*int32)(unsafe.Add(a, _consts[48])) = ad
	*(*int32)(unsafe.Add(a, _consts[45])) = E
	*(*int32)(unsafe.Add(a, _consts[47])) = E
	ag = E
	goto k
t:
	o = -1
	if !(o < al) {
		bg = Fn4137(m)
		a = m.M
		d = o
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	p = Fn3792(m, am)
	a = m.M
	Fn2361(m, am)
	a = m.M
	if p == 0 {
		d = o
		goto b
	}
	h = Fn2166(m, p, 16922543)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto n
	}
	Fn2144(m, p)
	a = m.M
n:
	if h == 0 {
		d = o
		goto b
	}
	v = Fn3074(m, h, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto o
	}
	Fn2144(m, h)
	a = m.M
o:
	if v == 0 {
		goto G
	}
	ar = Fn2366(m, v)
	a = m.M
	if ar != 0 {
		goto H
	}
	Fn2365(m, v)
	a = m.M
	bh = Fn4137(m)
	a = m.M
G:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		d = o
		goto b
	}
	G = -1
	at = as + G
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		d = G
		goto b
	}
	Fn2144(m, h)
	a = m.M
	d = G
	goto b
H:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	Fn2361(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37]))) = ar
	Fn2365(m, v)
	a = m.M
	d = 0
	goto b
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aW, c, aX, aY, aZ, e, y, a0, a1, U, V, z, a2, g, W, X int32
	var Y, k, Z, aa, ab, ac, A, ad, ae, B, C, af, a3, ag, ah, d int32
	var l, ai, n, aj, D, ak, al, E, am, an, F, ao, ap, aq, G, ar int32
	var o, h, b, a4, a5, a6, p, as, at, H, I, au, a7, av, J, aw int32
	var ax, a8, ay, K, az, aA, a9, aB, q, ba, i, r, aC, bb, aD, L int32
	var N, aE, bc, aF, O, P, aG, bd, aH, s, t, aI, be, f, bf, j int32
	var aJ, u, aK, v, aL, Q, aM, aN, R, aO, aP, w, aQ, S, aR, aS int32
	var T, aT, x, aU, aV int32
	var bg, bh int64
	aW = m.G0
	c = aW - 16
	m.G0 = c
	switch l0 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = aZ
f:
	y = c + 4
	if 1114111 < uint32(e) {
		U = 0
		goto n
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[49]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<8|e&127<<1)+uint32(_consts[50]))))
	U = a1
n:
	V = U << 4
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[51])))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[52]))))
	if a2&64 == 0 {
		goto o
	}
	g = z >> 24
	if g < 1 {
		goto g
	}
	W = g & 3
	X = z & 65535 << 2
	if uint32(g) < 4 {
		ad = 0
		goto p
	}
	Y = 0
	k = Y
	Z = Y
q:
	aa = y + k
	ab = X + 17144256 + k
	bg = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = bg
	ac = 8
	bh = *(*int64)(unsafe.Add(a, uint32(ab+ac)))
	*(*int64)(unsafe.Add(a, uint32(aa+ac))) = bh
	A = Z + 4
	if g&2147483644 != A {
		k = k + 16
		Z = A
		goto q
	}
	if W == 0 {
		goto g
	}
	ad = A
p:
	ae = ad << 2
	B = ae + X + 17144256
	C = y + ae
	af = W
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	ag = 4
	ah = af + -1
	if ah != 0 {
		B = B + ag
		C = C + ag
		af = ah
		goto r
	}
g:
	d = g
s:
	if 1 <= d {
		goto t
	}
	o = 0
h:
	if l2 < 2 {
		aV = o
		goto i
	}
	h = o
	b = 1
u:
	switch l0 + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+b<<2)))
	p = a6
j:
	as = c + 4
	if p != 931 {
		goto x
	}
	at = -1
	H = b + at
	switch l0 + at {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if H < 0 {
		goto a
	}
	K = b<<2 + l1 + -4
	az = b
A:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	a9 = Fn3034(m, aA)
	a = m.M
	if a9 == 0 {
		q = aA
		goto d
	}
	aB = az + -1
	if aB < 1 {
		goto a
	}
	K = K + -4
	az = aB
	goto A
m:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = aY
	goto f
l:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = aX
	goto f
t:
	if d == 1 {
		ao = 0
		goto B
	}
	l = c + 4
	ai = 0
	n = l3
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(D) < uint32(aj) {
		goto D
	}
	ak = D
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ak
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(E) < uint32(al) {
		goto F
	}
	am = E
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = am
	*(*int32)(unsafe.Add(a, uint32(n+4))) = E
	an = 8
	F = ai + 2
	if d&2147483646 != F {
		l = l + an
		ai = F
		n = n + an
		goto C
	}
	if d&1 == 0 {
		o = d
		goto h
	}
	ao = F
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	aq = ao << 2
	G = *(*int32)(unsafe.Add(a, uint32(c+4+aq)))
	if uint32(G) < uint32(ap) {
		goto H
	}
	ar = G
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar
	*(*int32)(unsafe.Add(a, uint32(l3+aq))) = G
	o = d
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(y))) = z + e
	d = 1
	goto s
D:
	ak = aj
	goto E
F:
	am = al
	goto G
H:
	ar = ap
	goto I
i:
	m.G0 = c + 16
	return aV
J:
	aV = x
	goto i
w:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+b<<1))))
	p = a5
	goto j
v:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	p = a4
	goto j
e:
	aU = b + 1
	if aU != l2 {
		h = x
		b = aU
		goto u
	}
	goto J
k:
	if j < 1 {
		x = h
		goto e
	}
	if j == 1 {
		S = h
		aR = 0
		goto K
	}
	aJ = 0
	u = l3 + h<<2
	aK = aJ
	v = c + 4
L:
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(Q) < uint32(aL) {
		goto M
	}
	aM = Q
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aM
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	R = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(R) < uint32(aN) {
		goto O
	}
	aO = R
P:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aO
	*(*int32)(unsafe.Add(a, uint32(u+4))) = R
	aP = 8
	w = aK + -2
	if aJ-j&2147483646 != w {
		u = u + aP
		aK = w
		v = v + aP
		goto L
	}
	aQ = h - w
	if j&1 == 0 {
		x = aQ
		goto e
	}
	S = aQ
	aR = 0 - w
K:
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	T = *(*int32)(unsafe.Add(a, uint32(c+4+aR<<2)))
	if uint32(T) < uint32(aS) {
		goto Q
	}
	aT = T
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aT
	*(*int32)(unsafe.Add(a, uint32(l3+S<<2))) = T
	x = S + 1
	goto e
x:
	bf = Fn3029(m, p, as)
	a = m.M
	j = bf
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(as))) = f
	j = 1
	goto k
a:
	f = 963
	goto b
d:
	ba = Fn3033(m, q)
	a = m.M
	if ba == 0 {
		goto a
	}
	i = b + 1
	if l2 <= i {
		s = q
		t = i
		goto c
	}
	switch l0 + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	O = b<<2 + l1 + 4
	P = i
U:
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	bd = Fn3034(m, aG)
	a = m.M
	if bd == 0 {
		s = aG
		t = P
		goto c
	}
	aH = P + 1
	if l2 == aH {
		f = 962
		goto b
	}
	O = O + 4
	P = aH
	goto U
V:
	J = b<<1 + l1 + -2
	aw = b
W:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	a8 = Fn3034(m, ax)
	a = m.M
	if a8 == 0 {
		q = ax
		goto d
	}
	ay = aw + -1
	if ay < 1 {
		goto a
	}
	J = J + -2
	aw = ay
	goto W
X:
	I = b
Y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+I))))
	a7 = Fn3034(m, au)
	a = m.M
	if a7 == 0 {
		q = au
		goto d
	}
	av = I + -1
	if av < 1 {
		goto a
	}
	I = av
	goto Y
y:
	if H < 0 {
		goto a
	}
	goto X
z:
	if H < 0 {
		goto a
	}
	goto V
c:
	aI = 962
	if t == l2 {
		f = aI
		goto b
	}
	be = Fn3033(m, s)
	a = m.M
	if be == 0 {
		f = aI
		goto b
	}
	goto a
T:
	L = b<<1 + l1 + 2
	N = i
Z:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bc = Fn3034(m, aE)
	a = m.M
	if bc == 0 {
		s = aE
		t = N
		goto c
	}
	aF = N + 1
	if l2 != aF {
		L = L + 2
		N = aF
		goto Z
	}
	f = 962
	goto b
S:
	r = i
aa:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	bb = Fn3034(m, aC)
	a = m.M
	if bb == 0 {
		s = aC
		t = r
		goto c
	}
	aD = r + 1
	if l2 != aD {
		r = aD
		goto aa
	}
	f = 962
	goto b
M:
	aM = aL
	goto N
O:
	aO = aN
	goto P
Q:
	aT = aS
	goto R
}
func Fn3253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, ah, K, l, u, L, ai, N, v, aj, ak, c, al, am, e, n int32
	var O, w, P, Q, R, x, o, p, q, r, f, an, ao, ap, b, aq int32
	var S, T, ar, as, y, at, au, av, aw, d, z, U, ax, g, s, V int32
	var t, W, h, i, ay, X, az, aA, aB, Y, A, Z, j, k, aC, aa int32
	var aD, ab, aE, aF, ac, B, ad, C, D, E, aG, ae, af, F, G, H int32
	var aH, ag, I int32
	J = 0
	ah = m.G0
	K = 16
	l = ah - K
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	u = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	if u&32 == J {
		goto f
	}
	if u&64 != 0 {
		goto g
	}
	L = 28
h:
	N = l0 + L
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(v) < 178956971 {
		goto j
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ak, 16900520)
	a = m.M
	I = aj
d:
	m.G0 = l + 16
	return I
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	N = ai
	goto i
g:
	L = 20
	goto h
j:
	c = Fn2362(m, v*12)
	a = m.M
	if c == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[1]))
		am = Fn1132(m, al)
		a = m.M
		I = am
		goto d
	}
	e = m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(uint32(u)>>2)&7, N, v, c, l+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if e != 0 {
		goto k
	}
	d = 20275416
a:
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if z&32 == 0 {
		goto l
	}
	if z&64 != 0 {
		goto m
	}
	U = 28
n:
	g = d + U
o:
	s = c + e<<2
	V = 2
	t = e << (uint(V) % 32)
	switch int32(uint32(z)>>(uint(V)%32))&7 + -1 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	W = c + t&-16
	if uint32(c) < uint32(W) {
		goto s
	}
	af = g
	F = c
t:
	if uint32(s) <= uint32(F) {
		goto b
	}
	G = af
	H = F
u:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aH)
	ag = H + 4
	if uint32(ag) < uint32(s) {
		G = G + 1
		H = ag
		goto u
	}
b:
	Fn2365(m, c)
	a = m.M
	I = d
	goto d
k:
	if 128 <= uint32(n) {
		goto v
	}
	O = 1
	o = 20
	p = O
	q = 0
	r = 64
	f = O
c:
	if -1 < e {
		goto w
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ao, 16786371)
	a = m.M
	d = an
	goto a
x:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aw, 16786321)
	a = m.M
	d = av
	goto a
v:
	w = 28
	if !(256 <= uint32(n)) {
		P = 1
		Q = 0
		o = w
		p = P
		q = Q
		r = Q
		f = P
		goto c
	}
	if !(65536 <= uint32(n)) {
		R = 0
		o = w
		p = R
		q = 1
		r = R
		f = 2
		goto c
	}
	if 1114112 <= uint32(n) {
		goto x
	}
	x = 0
	o = w
	p = x
	q = x
	r = x
	f = 4
	goto c
w:
	if !(uint32(e) < uint32(int32(uint32(o^2147483647)>>(uint(base.I32_ctz(f))%32)))) {
		ap = Fn4137(m)
		a = m.M
		d = ap
		goto a
	}
	b = Fn2372(m, o+f*(e+1))
	a = m.M
	if b == 0 {
		aq = Fn4137(m)
		a = m.M
		d = aq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = S + 1
y:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	T = b + 16
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ar&-256 | f<<2 | r | 32
	if !(127 < uint32(n)) {
		as = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+e))) = uint8(as)
		d = b
		goto a
	}
	y = b + 28
	if p != 0 {
		at = 0
		*(*uint8)(unsafe.Add(a, uint32(y+e))) = uint8(at)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		d = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if q != 0 {
		au = 0
		*(*uint16)(unsafe.Add(a, uint32(y+e<<1))) = uint16(au)
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y+e<<2))) = 0
	d = b
	goto a
l:
	ax = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = ax
	goto o
m:
	U = 20
	goto n
e:
	if uint32(s) <= uint32(C) {
		goto b
	}
	D = ad
	E = C
z:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(aG)
	ae = E + 4
	if uint32(ae) < uint32(s) {
		D = D + 2
		E = ae
		goto z
	}
	goto b
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if t == 0 {
		goto b
	}
	base.MemoryCopy(m, g, c, t)
	goto b
p:
	Z = c + t&-16
	if uint32(c) < uint32(Z) {
		goto A
	}
	ad = g
	C = c
	goto e
s:
	h = g
	i = c
B:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ay)
	X = 4
	az = *(*int32)(unsafe.Add(a, uint32(i+X)))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(aB)
	Y = h + X
	A = i + 16
	if uint32(A) < uint32(W) {
		h = Y
		i = A
		goto B
	}
	af = Y
	F = A
	goto t
A:
	j = g
	k = c
C:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aC)
	aa = 4
	aD = *(*int32)(unsafe.Add(a, uint32(k+aa)))
	*(*uint16)(unsafe.Add(a, uint32(j+2))) = uint16(aD)
	ab = 8
	aE = *(*int32)(unsafe.Add(a, uint32(k+ab)))
	*(*uint16)(unsafe.Add(a, uint32(j+aa))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*uint16)(unsafe.Add(a, uint32(j+6))) = uint16(aF)
	ac = j + ab
	B = k + 16
	if uint32(B) < uint32(Z) {
		j = ac
		k = B
		goto C
	}
	ad = ac
	C = B
	goto e
}
func Fn3325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, j, aB, C, D, E, F, o, p, aC, q, b, aD, k, aE, G int32
	var r, s, H, I, J, t, K, aF, L, u, v, N, O, P, Q, aG int32
	var aH, R, aI, i, S, l, aJ, T, U, f, n, V, W, w, x, X int32
	var Y, Z, aa, ab, h, ac, ad, aK, ae, af, ag, y, z, ah, aL, ai int32
	var aj, aM, ak, aN, al, am, an, aO, aP, aQ, aR, g, c, aS, ao, ap int32
	var aq, A, B, ar, aT, as, at, aU, au, aV, av, aw, ax, aW, aX, aY int32
	var aZ, d, ay, az, e int32
	aA = m.G0
	j = aA - 16
	m.G0 = j
	if l1 != 20198636 {
		goto q
	}
	b = 20198824
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aD != 1 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if aE < 0 {
		goto d
	}
	if k == 20212492 {
		goto d
	}
	if k == 20179100 {
		goto d
	}
	G = 20179100
	r = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if r != 0 {
		goto t
	}
	s = k
u:
	if s != G {
		goto v
	}
	v = 1
g:
	if v != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if N == 20227892 {
		goto d
	}
	if N != 20221800 {
		goto w
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		c = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 1
	c = b
h:
	aS = Fn2165(m, c)
	a = m.M
	if aS != -1 {
		goto x
	}
	Fn4127(m)
	a = m.M
	ao = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		goto y
	}
	aq = 0
	A = Fn1558(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	if A != 0 {
		as = A
		goto i
	}
	d = aq
b:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		e = d
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		e = d
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = d
a:
	m.G0 = j + 16
	return e
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aB != 20227892 {
		b = l1
		goto r
	}
	C = 1
	D = 8
	E = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	F = *(*int32)(unsafe.Add(a, uint32(E+D)))
	if F < C {
		e = C
		goto a
	}
	o = E + 16
	p = F + -1
z:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn3325(m, l0, aC)
	a = m.M
	if q == 0 {
		e = q
		goto a
	}
	if p != 0 {
		o = o + 4
		p = p + -1
		goto z
	}
	e = q
	goto a
s:
	aK = Fn2165(m, b)
	a = m.M
	if aK != -1 {
		goto A
	}
	Fn4127(m)
	a = m.M
	ae = l0 + 8
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		goto B
	}
	ag = 0
	y = Fn1558(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	if y != 0 {
		ai = y
		goto j
	}
	g = ag
c:
	e = g
	goto a
w:
	P = 17014647
	Q = Fn12685(m, P)
	a = m.M
	if -1 < Q {
		goto C
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aH, 16900328)
	a = m.M
	i = aG
D:
	if i != 0 {
		goto E
	}
	e = 0
	goto a
f:
	v = u
	goto g
t:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if J < 1 {
		u = I
		goto f
	}
	t = r + 16
	K = J
F:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if aF == G {
		goto G
	}
	L = K + -1
	if L == 0 {
		u = I
		goto f
	}
	t = t + 4
	K = L
	goto F
H:
	u = 0
	goto f
v:
	H = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if H != 0 {
		s = H
		goto u
	}
	goto H
G:
	v = 1
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	S = 0
	l = Fn3052(m, 16903456)
	a = m.M
	if l != 0 {
		goto I
	}
	f = 0
J:
	if f == 0 {
		h = S
		goto e
	}
	n = Fn2166(m, f, 16896752)
	a = m.M
	if n != 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		h = S
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	w = 0
	if W == w {
		ab = w
		goto k
	}
	h = w
e:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto l
	}
	Fn2144(m, i)
	a = m.M
l:
	if h != 0 {
		c = h
		goto h
	}
	e = 0
	goto a
C:
	R = 0
	aI = Fn3050(m, P, Q, 1, R, R)
	a = m.M
	i = aI
	goto D
I:
	aJ = Fn4396(m, l)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto m
	}
	Fn2144(m, l)
	a = m.M
m:
	f = aJ
	goto J
k:
	Fn2144(m, f)
	a = m.M
	h = ab
	goto e
K:
	x = Fn859(m, n, j+8, 2, 0)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto n
	}
	Fn2144(m, n)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		h = x
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		h = x
		goto e
	}
	ab = x
	goto k
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = Fn1567(m, aQ, b)
	a = m.M
	g = base.B2i32(aR == 0)
	goto c
A:
	ak = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2466(m, aN, b)
	a = m.M
	if al < ak {
		g = ak
		goto c
	}
	am = 1
	if al == am {
		g = am
		goto c
	}
	an = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = Fn2469(m, aO, b)
	a = m.M
	if aP < an {
		g = an
		goto c
	}
	goto o
j:
	aj = 0
	aM = Fn1567(m, ai, b)
	a = m.M
	if aj <= aM {
		goto o
	}
	g = aj
	goto c
B:
	z = Fn577(m, af, b)
	a = m.M
	ah = base.B2i32(-1 < z)
	if z < 0 {
		g = ah
		goto c
	}
	if z == 1 {
		g = ah
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = aL
	goto j
p:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = Fn1567(m, aY, c)
	a = m.M
	d = base.B2i32(aZ == 0)
	goto b
x:
	au = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = Fn2466(m, aV, c)
	a = m.M
	if av < au {
		d = au
		goto b
	}
	aw = 1
	if av == aw {
		d = aw
		goto b
	}
	ax = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = Fn2469(m, aW, c)
	a = m.M
	if aX < ax {
		d = ax
		goto b
	}
	goto p
i:
	at = 0
	aU = Fn1567(m, as, c)
	a = m.M
	if at <= aU {
		goto p
	}
	d = at
	goto b
y:
	B = Fn577(m, ap, c)
	a = m.M
	ar = base.B2i32(-1 < B)
	if B < 0 {
		d = ar
		goto b
	}
	if B == 1 {
		d = ar
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = aT
	goto i
}
func Fn3778(m *base.Module) int32 {
	a := m.M
	var am, x, y, d, z, an, ao, A, ap, B, aq, ar, g, C, D, h int32
	var as, p, at, E, au, q, F, r, G, av, i, aw, s, H, I, j int32
	var l, J, K, L, t, k, N, O, P, Q, ax, R, b, ay, az, n int32
	var o, aA, aB, S, e, T, U, V, W, X, u, Y, aC, Z, aD, c int32
	var aa, ab, ac, aE, aF, aG, aH, v, aI, aJ, aK, aL, w, ad, ae, af int32
	var aM, aN, aO, aP, ag, ah, ai, aQ, aR, aS, aT, aj, ak, al, aU, aV int32
	var aW, aX, f int32
	_, _, _, _ = aF, aN, aR, aV
	am = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(x+56)))
	if y == am {
		goto q
	}
	d = y
r:
	z = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < z {
		goto s
	}
	if z == 1 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ao & -2
	ap = *(*int32)(unsafe.Add(a, uint32(A+120)))
	if uint32(A+ap<<1+128) <= uint32(an) {
		goto f
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if B != 0 {
		d = B
		goto r
	}
q:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	g = Fn3052(m, 16787953)
	a = m.M
	if g == aq {
		goto c
	}
	Fn4107(m, x, ar, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	return 0
f:
	h = 0
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	p = as & -2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p+24))))
	if at&1 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if E < 1 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(p+76)))
	q = au + 16
	F = E
	r = d + 40
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G&16 == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	i = av & -2
	if i == 0 {
		goto d
	}
	if G&64 == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aw != 20155656 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if s == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H < 1073741824 {
		j = H
		l = s
		goto i
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if O != 0 {
		Q = O
		goto j
	}
	P = Fn4187(m, d)
	a = m.M
	if P != 0 {
		Q = P
		goto j
	}
	b = 0
e:
	if b == 0 {
		f = h
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ay == 20183584 {
		goto u
	}
	return b
a:
	return f
k:
	b = R
	goto e
g:
	K = d + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		k = L
		goto l
	}
	t = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	if t != 0 {
		k = t
		goto l
	}
	b = 0
	goto e
d:
	J = F + -1
	if J != 0 {
		q = q + 1
		F = J
		r = r + 4
		goto t
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l))) = j + 1
	if 1073741822 < j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto b
	}
	j = I
	l = i
	goto i
l:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		R = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	b = k
	goto e
j:
	ax = Fn1395(m, Q)
	a = m.M
	R = ax
	goto k
u:
	az = 0
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	if o == az {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55]))) = aB + -1
	Fn2197(m, o)
	a = m.M
	e = o
w:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = e + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = u
	Y = e + -4
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aC&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = T
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = T
	Z = U + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	c = e
x:
	if c != 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		f = h
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		f = h
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[56]))
	if ac == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, _consts[57]))
	aF = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, aE)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	m.T0[aH].(func(*base.Module, int32))(m, b)
	a = m.M
	return 0
y:
	if c == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aI&536870912 != 0 {
		goto B
	}
A:
	if v == 20193232 {
		goto C
	}
	aJ = Fn2627(m, v, 20193232)
	a = m.M
	if aJ == 0 {
		goto m
	}
C:
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aK, 16792923)
	a = m.M
	w = -1
n:
	if -1 < w {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[56]))
	if af == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, _consts[57]))
	aN = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, aM)
	a = m.M
E:
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+24)))
	m.T0[aP].(func(*base.Module, int32))(m, c)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		f = h
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		f = h
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
	if ai == 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[57]))
	aR = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, aQ)
	a = m.M
F:
	aS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+24)))
	m.T0[aT].(func(*base.Module, int32))(m, b)
	a = m.M
	return 0
v:
	S = Fn4220(m, 20190240)
	a = m.M
	if S != 0 {
		e = S
		goto w
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto x
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, _consts[56]))
	if al == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, _consts[57]))
	aV = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, aU)
	a = m.M
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	m.T0[aX].(func(*base.Module, int32))(m, b)
	a = m.M
p:
	f = c
	goto a
B:
	aL = Fn1825(m, c, b, 1, 0)
	a = m.M
	w = aL
	goto n
m:
	Fn4147(m, 16960634, 4369)
	a = m.M
	w = -1
	goto n
}
func Fn3823(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))) = 0
	return
}
func Fn3841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, b, bH, bI, au, bJ, p, bK, bL, av, bM, q, bN, bO, aw, bP int32
	var r, bQ, s, bR, d, ax, t, ay, bS, az, bT, O, aA, aB, P, aC int32
	var bU, bV, aD, bW, Q, u, aE, bX, aF, g, aG, R, bY, bZ, aH, b0 int32
	var aI, aJ, v, S, b1, T, w, aK, b2, aL, h, aM, U, b3, b4, aN int32
	var b5, aO, aP, x, V, b6, W, y, aQ, aR, b7, aS, i, aT, X, b8 int32
	var b9, aU, ca, aV, aW, z, Y, cb, Z, cc, A, aX, cd, aY, j, aZ int32
	var aa, ce, cf, a0, cg, a1, a2, B, ab, ch, ac, a3, a4, ci, a5, k int32
	var a6, ad, ae, cj, ck, a7, cl, a8, a9, C, af, cm, ag, D, ba, cn int32
	var bb, l, bc, ah, co, cp, bd, cq, be, bf, E, ai, cr, F, cs, e int32
	var bg, G, bh, ct, bi, cu, aj, bj, bk, ak, bl, cv, cw, bm, cx, al int32
	var H, am, bn, cy, n, bo, an, cz, cA, bp, cB, bq, br, I, ao, cC int32
	var J, cD, f, bs, K, bt, cE, bu, cF, ap, bv, bw, aq, bx, cG, cH int32
	var by, cI, ar, L, bz, cJ, bA, o, bB, as, cK, cL, bC, cM, bD, bE int32
	var N, at, bF, c int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq int64
	bG = m.G0
	b = bG - 128
	m.G0 = b
	bH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	au = bI + 20
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	p = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = p
	if p == -1 {
		c = -1
	} else {
		bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		bL = *(*int32)(unsafe.Add(a, uint32(bK+28)))
		av = bL + 20
		bM = *(*int32)(unsafe.Add(a, uint32(av)))
		q = bM + 1
		*(*int32)(unsafe.Add(a, uint32(av))) = q
		if q == -1 {
			c = -1
		} else {
			bN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			bO = *(*int32)(unsafe.Add(a, uint32(bN+28)))
			aw = bO + 20
			bP = *(*int32)(unsafe.Add(a, uint32(aw)))
			r = bP + 1
			*(*int32)(unsafe.Add(a, uint32(aw))) = r
			if r == -1 {
				c = -1
			} else {
				bQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				s = *(*int32)(unsafe.Add(a, uint32(bQ+28)))
				bR = m.G0
				d = bR - 16
				m.G0 = d
				ax = s + 28
				t = *(*int32)(unsafe.Add(a, uint32(ax)))
				*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672964
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
				ay = s + 24
				bS = *(*int32)(unsafe.Add(a, uint32(ay)))
				*(*int32)(unsafe.Add(a, uint32(d))) = bS
				az = -1
				bT = Fn3828(m, d, p)
				a = m.M
				if bT == az {
					aD = az
				} else {
					O = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(ay))) = O
					aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(ax))) = aA
					if aA <= t {
					} else {
						aB = t
						P = O + t<<2
						for {
							*(*int32)(unsafe.Add(a, uint32(P))) = -111
							aC = aB + 1
							bU = *(*int32)(unsafe.Add(a, uint32(s+28)))
							if aC < bU {
								aB = aC
								P = P + 4
								continue
							}
							break
							break
						}
					}
					bV = *(*int32)(unsafe.Add(a, uint32(s+16)))
					*(*int32)(unsafe.Add(a, uint32(O+p<<2))) = bV
					aD = 0
				}
				m.G0 = d + 16
				if aD == -1 {
					c = -1
				} else {
					bW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
					Q = *(*int32)(unsafe.Add(a, uint32(bW+28)))
					cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
					cO = *(*int64)(unsafe.Add(a, uint32(l1)))
					*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
					u = -1
					aE = b + 112
					bX = m.G0
					aF = 16
					g = bX - aF
					m.G0 = g
					*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
					aG = Q + 8
					cP = *(*int64)(unsafe.Add(a, uint32(aG)))
					*(*int64)(unsafe.Add(a, uint32(g))) = cP
					R = Q + aF
					bY = *(*int32)(unsafe.Add(a, uint32(R)))
					bZ = Fn3828(m, g, bY+1)
					a = m.M
					if bZ == u {
						S = u
					} else {
						aH = *(*int32)(unsafe.Add(a, uint32(g)))
						*(*int32)(unsafe.Add(a, uint32(aG))) = aH
						b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
						*(*int32)(unsafe.Add(a, uint32(Q+12))) = b0
						aI = *(*int32)(unsafe.Add(a, uint32(R)))
						aJ = aI + 1
						*(*int32)(unsafe.Add(a, uint32(R))) = aJ
						if aJ == 0 {
							S = u
						} else {
							v = aH + aI*44
							*(*int32)(unsafe.Add(a, uint32(v))) = 105
							*(*int32)(unsafe.Add(a, uint32(v+4))) = r
							cQ = *(*int64)(unsafe.Add(a, uint32(aE)))
							*(*int64)(unsafe.Add(a, uint32(v+8))) = cQ
							cR = *(*int64)(unsafe.Add(a, uint32(aE)+8))
							*(*int64)(unsafe.Add(a, uint32(v+16))) = cR
							S = 0
						}
					}
					m.G0 = g + 16
					if S == -1 {
						c = u
					} else {
						b1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						T = *(*int32)(unsafe.Add(a, uint32(b1+28)))
						cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
						cT = *(*int64)(unsafe.Add(a, uint32(l1)))
						*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
						w = -1
						aK = b + 96
						b2 = m.G0
						aL = 16
						h = b2 - aL
						m.G0 = h
						*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
						aM = T + 8
						cU = *(*int64)(unsafe.Add(a, uint32(aM)))
						*(*int64)(unsafe.Add(a, uint32(h))) = cU
						U = T + aL
						b3 = *(*int32)(unsafe.Add(a, uint32(U)))
						b4 = Fn3828(m, h, b3+1)
						a = m.M
						if b4 == w {
							V = w
						} else {
							aN = *(*int32)(unsafe.Add(a, uint32(h)))
							*(*int32)(unsafe.Add(a, uint32(aM))) = aN
							b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
							*(*int32)(unsafe.Add(a, uint32(T+12))) = b5
							aO = *(*int32)(unsafe.Add(a, uint32(U)))
							aP = aO + 1
							*(*int32)(unsafe.Add(a, uint32(U))) = aP
							if aP == 0 {
								V = w
							} else {
								x = aN + aO*44
								*(*int32)(unsafe.Add(a, uint32(x))) = 264
								*(*int32)(unsafe.Add(a, uint32(x+4))) = q
								cV = *(*int64)(unsafe.Add(a, uint32(aK)))
								*(*int64)(unsafe.Add(a, uint32(x+8))) = cV
								cW = *(*int64)(unsafe.Add(a, uint32(aK)+8))
								*(*int64)(unsafe.Add(a, uint32(x+16))) = cW
								V = 0
							}
						}
						m.G0 = h + 16
						if V == -1 {
							c = w
						} else {
							b6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
							W = *(*int32)(unsafe.Add(a, uint32(b6+28)))
							cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
							*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
							cY = *(*int64)(unsafe.Add(a, uint32(l1)))
							*(*int64)(unsafe.Add(a, uint32(b)+80)) = cY
							y = -1
							aQ = 1
							aR = b + 80
							b7 = m.G0
							aS = 16
							i = b7 - aS
							m.G0 = i
							*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
							aT = W + 8
							cZ = *(*int64)(unsafe.Add(a, uint32(aT)))
							*(*int64)(unsafe.Add(a, uint32(i))) = cZ
							X = W + aS
							b8 = *(*int32)(unsafe.Add(a, uint32(X)))
							b9 = Fn3828(m, i, b8+aQ)
							a = m.M
							if b9 == y {
								Y = y
							} else {
								aU = *(*int32)(unsafe.Add(a, uint32(i)))
								*(*int32)(unsafe.Add(a, uint32(aT))) = aU
								ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
								*(*int32)(unsafe.Add(a, uint32(W+12))) = ca
								aV = *(*int32)(unsafe.Add(a, uint32(X)))
								aW = aV + 1
								*(*int32)(unsafe.Add(a, uint32(X))) = aW
								if aW == 0 {
									Y = y
								} else {
									z = aU + aV*44
									*(*int32)(unsafe.Add(a, uint32(z))) = 119
									*(*int32)(unsafe.Add(a, uint32(z+4))) = aQ
									c0 = *(*int64)(unsafe.Add(a, uint32(aR)))
									*(*int64)(unsafe.Add(a, uint32(z+8))) = c0
									c1 = *(*int64)(unsafe.Add(a, uint32(aR)+8))
									*(*int64)(unsafe.Add(a, uint32(z+16))) = c1
									Y = 0
								}
							}
							m.G0 = i + 16
							if Y == -1 {
								c = y
							} else {
								cb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
								Z = *(*int32)(unsafe.Add(a, uint32(cb+28)))
								cc = 0
								c2 = *(*int64)(unsafe.Add(a, _consts[62]))
								*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
								c3 = *(*int64)(unsafe.Add(a, _consts[63]))
								*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
								A = -1
								aX = b + 64
								cd = m.G0
								aY = 16
								j = cd - aY
								m.G0 = j
								*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
								aZ = Z + 8
								c4 = *(*int64)(unsafe.Add(a, uint32(aZ)))
								*(*int64)(unsafe.Add(a, uint32(j))) = c4
								aa = Z + aY
								ce = *(*int32)(unsafe.Add(a, uint32(aa)))
								cf = Fn3828(m, j, ce+1)
								a = m.M
								if cf == A {
									ab = A
								} else {
									a0 = *(*int32)(unsafe.Add(a, uint32(j)))
									*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
									cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
									*(*int32)(unsafe.Add(a, uint32(Z+12))) = cg
									a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
									a2 = a1 + 1
									*(*int32)(unsafe.Add(a, uint32(aa))) = a2
									if a2 == 0 {
										ab = A
									} else {
										B = a0 + a1*44
										*(*int32)(unsafe.Add(a, uint32(B))) = 262
										*(*int32)(unsafe.Add(a, uint32(B+4))) = cc
										c5 = *(*int64)(unsafe.Add(a, uint32(aX)))
										*(*int64)(unsafe.Add(a, uint32(B+8))) = c5
										c6 = *(*int64)(unsafe.Add(a, uint32(aX)+8))
										*(*int64)(unsafe.Add(a, uint32(B+16))) = c6
										ab = 0
									}
								}
								m.G0 = j + 16
								if ab == -1 {
									c = A
								} else {
									ch = *(*int32)(unsafe.Add(a, uint32(l0+48)))
									ac = *(*int32)(unsafe.Add(a, uint32(ch+28)))
									c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
									*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
									c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
									*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
									if l2 != 0 {
										a3 = 3
									} else {
										a3 = 2
									}
									a4 = b + 48
									ci = m.G0
									a5 = 16
									k = ci - a5
									m.G0 = k
									*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
									a6 = ac + 8
									c9 = *(*int64)(unsafe.Add(a, uint32(a6)))
									*(*int64)(unsafe.Add(a, uint32(k))) = c9
									ad = -1
									ae = ac + a5
									cj = *(*int32)(unsafe.Add(a, uint32(ae)))
									ck = Fn3828(m, k, cj+1)
									a = m.M
									if ck == ad {
										af = ad
									} else {
										a7 = *(*int32)(unsafe.Add(a, uint32(k)))
										*(*int32)(unsafe.Add(a, uint32(a6))) = a7
										cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
										*(*int32)(unsafe.Add(a, uint32(ac+12))) = cl
										a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
										a9 = a8 + 1
										*(*int32)(unsafe.Add(a, uint32(ae))) = a9
										if a9 == 0 {
											af = ad
										} else {
											C = a7 + a8*44
											*(*int32)(unsafe.Add(a, uint32(C))) = 128
											*(*int32)(unsafe.Add(a, uint32(C+4))) = a3
											da = *(*int64)(unsafe.Add(a, uint32(a4)))
											*(*int64)(unsafe.Add(a, uint32(C+8))) = da
											db = *(*int64)(unsafe.Add(a, uint32(a4)+8))
											*(*int64)(unsafe.Add(a, uint32(C+16))) = db
											af = 0
										}
									}
									m.G0 = k + 16
									if af == -1 {
										c = -1
									} else {
										cm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
										ag = *(*int32)(unsafe.Add(a, uint32(cm+28)))
										dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
										*(*int64)(unsafe.Add(a, uint32(b)+40)) = dc
										dd = *(*int64)(unsafe.Add(a, uint32(l1)))
										*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd
										D = -1
										ba = b + 32
										cn = m.G0
										bb = 16
										l = cn - bb
										m.G0 = l
										*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
										bc = ag + 8
										de = *(*int64)(unsafe.Add(a, uint32(bc)))
										*(*int64)(unsafe.Add(a, uint32(l))) = de
										ah = ag + bb
										co = *(*int32)(unsafe.Add(a, uint32(ah)))
										cp = Fn3828(m, l, co+1)
										a = m.M
										if cp == D {
											ai = D
										} else {
											bd = *(*int32)(unsafe.Add(a, uint32(l)))
											*(*int32)(unsafe.Add(a, uint32(bc))) = bd
											cq = *(*int32)(unsafe.Add(a, uint32(l)+4))
											*(*int32)(unsafe.Add(a, uint32(ag+12))) = cq
											be = *(*int32)(unsafe.Add(a, uint32(ah)))
											bf = be + 1
											*(*int32)(unsafe.Add(a, uint32(ah))) = bf
											if bf == 0 {
												ai = D
											} else {
												E = bd + be*44
												*(*int32)(unsafe.Add(a, uint32(E))) = 260
												*(*int32)(unsafe.Add(a, uint32(E+4))) = p
												df = *(*int64)(unsafe.Add(a, uint32(ba)))
												*(*int64)(unsafe.Add(a, uint32(E+8))) = df
												dg = *(*int64)(unsafe.Add(a, uint32(ba)+8))
												*(*int64)(unsafe.Add(a, uint32(E+16))) = dg
												ai = 0
											}
										}
										m.G0 = l + 16
										if ai == -1 {
											c = D
										} else {
											cr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
											F = *(*int32)(unsafe.Add(a, uint32(cr+28)))
											cs = m.G0
											e = cs - 16
											m.G0 = e
											bg = F + 28
											G = *(*int32)(unsafe.Add(a, uint32(bg)))
											*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
											*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
											bh = F + 24
											ct = *(*int32)(unsafe.Add(a, uint32(bh)))
											*(*int32)(unsafe.Add(a, uint32(e))) = ct
											bi = -1
											cu = Fn3828(m, e, q)
											a = m.M
											if cu == bi {
												bm = bi
											} else {
												aj = *(*int32)(unsafe.Add(a, uint32(e)))
												*(*int32)(unsafe.Add(a, uint32(bh))) = aj
												bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
												*(*int32)(unsafe.Add(a, uint32(bg))) = bj
												if bj <= G {
												} else {
													bk = G
													ak = aj + G<<2
													for {
														*(*int32)(unsafe.Add(a, uint32(ak))) = -111
														bl = bk + 1
														cv = *(*int32)(unsafe.Add(a, uint32(F+28)))
														if bl < cv {
															bk = bl
															ak = ak + 4
															continue
														}
														break
														break
													}
												}
												cw = *(*int32)(unsafe.Add(a, uint32(F+16)))
												*(*int32)(unsafe.Add(a, uint32(aj+q<<2))) = cw
												bm = 0
											}
											m.G0 = e + 16
											if bm == -1 {
												c = -1
											} else {
												cx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
												al = *(*int32)(unsafe.Add(a, uint32(cx+28)))
												dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
												*(*int64)(unsafe.Add(a, uint32(b)+24)) = dh
												di = *(*int64)(unsafe.Add(a, uint32(l1)))
												*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
												H = -1
												am = 16
												bn = b + am
												cy = m.G0
												n = cy - am
												m.G0 = n
												*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
												bo = al + 8
												dj = *(*int64)(unsafe.Add(a, uint32(bo)))
												*(*int64)(unsafe.Add(a, uint32(n))) = dj
												an = al + am
												cz = *(*int32)(unsafe.Add(a, uint32(an)))
												cA = Fn3828(m, n, cz+1)
												a = m.M
												if cA == H {
													ao = H
												} else {
													bp = *(*int32)(unsafe.Add(a, uint32(n)))
													*(*int32)(unsafe.Add(a, uint32(bo))) = bp
													cB = *(*int32)(unsafe.Add(a, uint32(n)+4))
													*(*int32)(unsafe.Add(a, uint32(al+12))) = cB
													bq = *(*int32)(unsafe.Add(a, uint32(an)))
													br = bq + 1
													*(*int32)(unsafe.Add(a, uint32(an))) = br
													if br == 0 {
														ao = H
													} else {
														I = bp + bq*44
														*(*int32)(unsafe.Add(a, uint32(I))) = 7
														*(*int32)(unsafe.Add(a, uint32(I+4))) = 0
														dk = *(*int64)(unsafe.Add(a, uint32(bn)))
														*(*int64)(unsafe.Add(a, uint32(I+8))) = dk
														dl = *(*int64)(unsafe.Add(a, uint32(bn)+8))
														*(*int64)(unsafe.Add(a, uint32(I+16))) = dl
														ao = 0
													}
												}
												m.G0 = n + 16
												if ao == -1 {
													c = H
												} else {
													cC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
													J = *(*int32)(unsafe.Add(a, uint32(cC+28)))
													cD = m.G0
													f = cD - 16
													m.G0 = f
													bs = J + 28
													K = *(*int32)(unsafe.Add(a, uint32(bs)))
													*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672964
													*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
													bt = J + 24
													cE = *(*int32)(unsafe.Add(a, uint32(bt)))
													*(*int32)(unsafe.Add(a, uint32(f))) = cE
													bu = -1
													cF = Fn3828(m, f, r)
													a = m.M
													if cF == bu {
														by = bu
													} else {
														ap = *(*int32)(unsafe.Add(a, uint32(f)))
														*(*int32)(unsafe.Add(a, uint32(bt))) = ap
														bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
														*(*int32)(unsafe.Add(a, uint32(bs))) = bv
														if bv <= K {
														} else {
															bw = K
															aq = ap + K<<2
															for {
																*(*int32)(unsafe.Add(a, uint32(aq))) = -111
																bx = bw + 1
																cG = *(*int32)(unsafe.Add(a, uint32(J+28)))
																if bx < cG {
																	bw = bx
																	aq = aq + 4
																	continue
																}
																break
																break
															}
														}
														cH = *(*int32)(unsafe.Add(a, uint32(J+16)))
														*(*int32)(unsafe.Add(a, uint32(ap+r<<2))) = cH
														by = 0
													}
													m.G0 = f + 16
													if by == -1 {
														c = -1
													} else {
														cI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
														ar = *(*int32)(unsafe.Add(a, uint32(cI+28)))
														dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
														*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
														dn = *(*int64)(unsafe.Add(a, uint32(l1)))
														*(*int64)(unsafe.Add(a, uint32(b))) = dn
														L = -1
														bz = 0
														cJ = m.G0
														bA = 16
														o = cJ - bA
														m.G0 = o
														*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
														bB = ar + 8
														do = *(*int64)(unsafe.Add(a, uint32(bB)))
														*(*int64)(unsafe.Add(a, uint32(o))) = do
														as = ar + bA
														cK = *(*int32)(unsafe.Add(a, uint32(as)))
														cL = Fn3828(m, o, cK+1)
														a = m.M
														if cL == L {
															at = L
														} else {
															bC = *(*int32)(unsafe.Add(a, uint32(o)))
															*(*int32)(unsafe.Add(a, uint32(bB))) = bC
															cM = *(*int32)(unsafe.Add(a, uint32(o)+4))
															*(*int32)(unsafe.Add(a, uint32(ar+12))) = cM
															bD = *(*int32)(unsafe.Add(a, uint32(as)))
															bE = bD + 1
															*(*int32)(unsafe.Add(a, uint32(as))) = bE
															if bE == 0 {
																at = L
															} else {
																N = bC + bD*44
																*(*int32)(unsafe.Add(a, uint32(N))) = 10
																*(*int32)(unsafe.Add(a, uint32(N+4))) = bz
																dp = *(*int64)(unsafe.Add(a, uint32(b)))
																*(*int64)(unsafe.Add(a, uint32(N+8))) = dp
																dq = *(*int64)(unsafe.Add(a, uint32(b)+8))
																*(*int64)(unsafe.Add(a, uint32(N+16))) = dq
																at = 0
															}
														}
														m.G0 = o + 16
														if at == -1 {
															bF = L
														} else {
															bF = bz
														}
														c = bF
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
	m.G0 = b + 128
	return c
}
func Fn4034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, ao, ap, aq, ar, f, C, D, E, l, as, F, G, H, I int32
	var J, K, at, g, au, r, s, L, N, O, d, h, t, n, P, av int32
	var Q, e, u, R, S, aw, v, o, ax, T, w, U, V, ay, W, az int32
	var X, p, x, Y, Z, aa, aA, y, aB, q, i, ab, ac, aC, aD, ad int32
	var ae, af, ag, j, aE, z, k, ah, ai, aj, ak, A, al, aF, aG, am int32
	var aH, aI, aJ, c int32
	var aK, aL, B int64
	_, _ = ax, aJ
	an = m.G0
	b = an - 32
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao != 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if ap == 0 {
		goto o
	}
n:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	f = Fn3052(m, 16951742)
	a = m.M
	if f == aq {
		goto b
	}
	Fn4107(m, l0, ar, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	c = -1
a:
	m.G0 = b + 32
	return c
o:
	E = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l+3720)))
	F = as + 952
	if F == 0 {
		c = E
		goto a
	}
	G = l + 5524
	if G == 0 {
		c = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
p:
	I = b + 16
	J = 4
	K = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	at = *(*int32)(unsafe.Add(a, uint32(K+84)))
	g = *(*int32)(unsafe.Add(a, uint32(b+24+int32(uint32(at)>>7)&J)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if au == 0 {
		goto e
	}
	r = g + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s != 0 {
		goto q
	}
	L = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(L)
	if s == 0 {
		goto e
	}
	Fn4610(m, r)
	a = m.M
e:
	N = g + 12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto f
	}
	d = O
g:
	h = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if h == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if t == 20198636 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	if n < 1 {
		goto i
	}
	if 1073741824 <= uint32(n) {
		goto h
	}
	if n == 1073741823 {
		goto s
	}
	P = n
t:
	*(*int32)(unsafe.Add(a, uint32(t))) = P
h:
	av = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if av == K {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Q != 0 {
		d = Q
		goto g
	}
f:
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
v:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		goto j
	}
	v = g + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ax = base.B2i32(o == 1)
	if o == 1 {
		goto w
	}
	T = o
x:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(T)
	if o == 1 {
		goto j
	}
	Fn4611(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w|U != 0 {
		goto y
	}
	V = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if W == V {
		X = V
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = az
z:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X == 0 {
		goto A
	}
	if 1073741823 < p {
		goto b
	}
	x = -1
	Y = p + x
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	if Y != 0 {
		c = x
		goto a
	}
	Fn2144(m, l1)
	a = m.M
	c = x
	goto a
q:
	L = s
	goto r
u:
	aK = *(*int64)(unsafe.Add(a, uint32(d+20)))
	*(*int64)(unsafe.Add(a, uint32(I))) = aK
	goto v
i:
	e = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = e
C:
	if e == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
D:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
k:
	Fn2361(m, d)
	a = m.M
	if e != 0 {
		d = e
		goto g
	}
	goto f
s:
	P = 1073741824
	goto t
B:
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	goto C
w:
	T = 0
	goto x
y:
	if w == 0 {
		goto E
	}
	aC = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	ad = aC
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	if af != 0 {
		goto l
	}
	Fn2144(m, l1)
	a = m.M
l:
	if ad == 0 {
		goto G
	}
	ag = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	aE = m.G0
	z = aE - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	k = Fn3064(m, 16962294, b)
	a = m.M
	if k == 0 {
		goto d
	}
	Fn4024(m, l0, j, 0, k)
	a = m.M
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
	m.G0 = z + 16
	aj = -1
	if j == 0 {
		c = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		c = aj
		goto a
	}
	A = -1
	al = ak + A
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		c = A
		goto a
	}
	Fn2144(m, j)
	a = m.M
	c = A
	goto a
A:
	if 1073741823 < p {
		goto m
	}
	Z = p + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	if Z != 0 {
		goto m
	}
	Fn2144(m, l1)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aa == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if aA != 0 {
		goto b
	}
H:
	y = 0
	aB = m.G0
	q = aB - 16
	m.G0 = q
	if l1 != 0 {
		goto I
	}
	i = Fn3052(m, 16962247)
	a = m.M
	if i == 0 {
		goto c
	}
	Fn4024(m, l0, y, 0, i)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	m.G0 = q + 16
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	Fn4028(m, l0, y, y, 16962294, q)
	a = m.M
	goto c
E:
	aD = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	ad = aD
	goto F
G:
	if l != 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4116(m, aF, 16954805)
	a = m.M
	B = -1
K:
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = B
	if 0 <= B {
		goto L
	}
	am = 16873753
M:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aI, am)
	a = m.M
	aJ = Fn4035(m, l3, aH)
	a = m.M
	goto b
J:
	aL = *(*int64)(unsafe.Add(a, uint32(l+3648)))
	B = aL
	goto K
L:
	aG = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if aG != 0 {
		c = 0
		goto a
	}
	am = 16959183
	goto M
}
func Fn4173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, Q, aP, d, v, aQ, w, R, o, x, e, E, p, S, T, aR int32
	var aS, y, z, aT, aU, U, V, F, q, W, X, Y, Z, aa, G, ab int32
	var aV, ac, aW, b, A, ad, ae, B, H, aX, j, C, aY, k, aZ, r int32
	var af, ag, a0, a1, a2, a3, D, ah, a4, s, a5, a6, ai, g, aj, ak int32
	var al, am, an, ao, ap, a7, l, a8, I, a9, ba, J, aq, ar, as, at int32
	var bb, bc, bd, be, K, au, av, aw, ax, t, h, c, ay, az, bf, n int32
	var bg, L, bh, bi, N, aA, aB, aC, aD, bj, bk, bl, bm, O, aE, aF int32
	var aG, aH, u, i, aI, bn, aJ, aK, aL, aM, aN, f int32
	var aO int64
	_ = a1
	P = 0
	Q = l1 + -1
	if Q < P {
		f = P
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = aP + l1<<5
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = base.B2i32(v == 51)
	if v == 51 {
		goto u
	}
	w = v
v:
	if w == 77 {
		goto w
	}
	R = 46
x:
	o = aQ
	x = d + -32
	e = 0
	E = l1
y:
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	if p == 25 {
		aK = o
		aL = e
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if p != R {
		goto m
	}
	if S != 0 {
		goto m
	}
	if o&1 != 0 {
		goto z
	}
	return 0
a:
	return f
u:
	w = 77
	goto v
w:
	R = 44
	goto x
A:
	f = aM
	goto a
l:
	aM = 0
	aN = E + -1
	if aM < aN {
		o = aK
		x = x + -32
		e = aL
		E = aN
		goto y
	}
	goto A
m:
	if o&1 == 0 {
		goto B
	}
	aI = 0
	if p != w {
		f = aI
		goto a
	}
	if S == 1 {
		aJ = e
		goto n
	}
	f = aI
	goto a
z:
	T = -1
	if e != 0 {
		goto C
	}
	b = 20309452
i:
	if b == 0 {
		f = T
		goto a
	}
	if v == 51 {
		goto D
	}
	A = l1
E:
	ad = E + -1
	if A < ad {
		goto F
	}
	ae = A + 1
	B = e
	H = A << 5
G:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = aX + H
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if C == 25 {
		ao = B
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C<<3)+uint32(_consts[64])))
	if aY&2 != 0 {
		goto o
	}
	switch C + -80 {
	case 0, 13:
		goto o
	default:
		an = B
	}
I:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	aO = -1
	*(*int64)(unsafe.Add(a, uint32(j+16))) = aO
	*(*int64)(unsafe.Add(a, uint32(j+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 0
	ao = an
H:
	ap = ae + -1
	if ad < ap {
		ae = ap
		B = ao
		H = H + -32
		goto G
	}
F:
	if w != 77 {
		goto J
	}
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	a8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if a8 != 20189268 {
		goto e
	}
	I = Fn1653(m, b, l+8)
	a = m.M
	if I == -1 {
		goto K
	}
	if 255 < uint32(I) {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a9 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 93
	*(*int32)(unsafe.Add(a, uint32(d+4))) = I
p:
	h = 0
b:
	m.G0 = l + 16
	return h
C:
	if !(-1 < e) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto i
	}
	if 20 < uint32(e) {
		goto L
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	y = aS + e<<3
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	if z == aR {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12]))) = aU + -1
	Fn2197(m, z)
	a = m.M
	F = z
M:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	q = F
N:
	W = e << 2
	if W == 0 {
		goto O
	}
	base.MemoryFill(m, q+16, int32(0), W)
O:
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	G = q + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = G
	ab = q + -4
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aV&3
	ac = X + 3824
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	b = q
	goto i
r:
	b = 0
	goto i
P:
	V = Fn4137(m)
	a = m.M
	if V != 0 {
		q = V
		goto N
	}
	goto r
q:
	U = Fn4222(m, 20216096, e)
	a = m.M
	if U != 0 {
		F = U
		goto M
	}
	goto r
L:
	if 536870907 < uint32(e) {
		goto P
	}
	goto q
D:
	A = Q
	goto E
o:
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aZ = m.G0
	r = aZ - 16
	m.G0 = r
	switch C + -80 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	case 13:
		goto S
	}
T:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, a6, 16794598)
	a = m.M
	g = a5
d:
	m.G0 = r + 16
	if g != 0 {
		goto U
	}
	aj = -1
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		f = aj
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		f = aj
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return -1
U:
	am = B + -1
	*(*int32)(unsafe.Add(a, uint32(b+16+am<<2))) = g
	an = am
	goto I
V:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		g = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 1
	g = s
	goto d
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	s = *(*int32)(unsafe.Add(a, uint32(a4+k<<2)))
	if s != 0 {
		goto V
	}
	goto T
Q:
	a3 = *(*int32)(unsafe.Add(a, _consts[10]))
	D = *(*int32)(unsafe.Add(a, uint32(a3+k<<2)+uint32(_consts[65])))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		g = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
	g = D
	goto d
S:
	a2 = Fn1648(m, k)
	a = m.M
	g = a2
	goto d
R:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if k < af {
		goto X
	}
	if k < ag {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = Fn4103(m, a0, 17033223, r)
	a = m.M
	g = af
	goto d
J:
	c = Fn2461(m, b)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	if c == 0 {
		f = T
		goto a
	}
	bf = m.G0
	n = bf - 16
	m.G0 = n
	bg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bg != 20189268 {
		goto f
	}
	L = Fn1653(m, c, n+8)
	a = m.M
	if L == -1 {
		goto Y
	}
	if 255 < uint32(L) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bh != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 93
	*(*int32)(unsafe.Add(a, uint32(d+4))) = L
t:
	i = 0
c:
	m.G0 = n + 16
	return i
e:
	if b != 20198636 {
		goto Z
	}
	t = 7
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 80
	*(*int32)(unsafe.Add(a, uint32(d+4))) = t
	goto p
K:
	ba = Fn4117(m)
	a = m.M
	if ba == 0 {
		goto e
	}
	J = -1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		h = J
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		h = J
		goto b
	}
	Fn2144(m, b)
	a = m.M
	h = J
	goto b
Z:
	if b == 20150616 {
		t = 9
		goto g
	}
	if b == 20150632 {
		t = 10
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if as != 20225472 {
		goto aa
	}
	at = 8
	bb = *(*int32)(unsafe.Add(a, uint32(b+at)))
	if bb == 0 {
		t = at
		goto g
	}
j:
	aw = -1
	ax = Fn4171(m, b, l2, l3, l4)
	a = m.M
	if ax == aw {
		h = aw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 81
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ax
	goto p
aa:
	if as != 20189268 {
		goto j
	}
	bc = Fn1653(m, b, l+12)
	a = m.M
	if bc != -1 {
		goto j
	}
	bd = Fn4117(m)
	a = m.M
	if bd != 0 {
		goto ab
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if be != 0 {
		goto j
	}
	t = 11
	goto g
ab:
	K = -1
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		h = K
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		h = K
		goto b
	}
	Fn2144(m, b)
	a = m.M
	h = K
	goto b
f:
	if c != 20198636 {
		goto ac
	}
	u = 7
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 80
	*(*int32)(unsafe.Add(a, uint32(d+4))) = u
	goto t
Y:
	bi = Fn4117(m)
	a = m.M
	if bi == 0 {
		goto f
	}
	N = -1
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		i = N
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		i = N
		goto c
	}
	Fn2144(m, c)
	a = m.M
	i = N
	goto c
ac:
	if c == 20150616 {
		u = 9
		goto h
	}
	if c == 20150632 {
		u = 10
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aC != 20225472 {
		goto ad
	}
	aD = 8
	bj = *(*int32)(unsafe.Add(a, uint32(c+aD)))
	if bj == 0 {
		u = aD
		goto h
	}
k:
	aG = -1
	aH = Fn4171(m, c, l2, l3, l4)
	a = m.M
	if aH == aG {
		i = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 81
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aH
	goto t
ad:
	if aC != 20189268 {
		goto k
	}
	bk = Fn1653(m, c, n+12)
	a = m.M
	if bk != -1 {
		goto k
	}
	bl = Fn4117(m)
	a = m.M
	if bl != 0 {
		goto ae
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bm != 0 {
		goto k
	}
	u = 11
	goto h
ae:
	O = -1
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		i = O
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		i = O
		goto c
	}
	Fn2144(m, c)
	a = m.M
	i = O
	goto c
n:
	aK = o ^ 1
	aL = aJ
	goto l
B:
	bn = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[64])))
	if bn&2 != 0 {
		goto af
	}
	switch p + -80 {
	case 0, 13:
	default:
		f = 0
		goto a
	}
af:
	aJ = e + 1
	goto n
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bq, b, br, ac, bs, ad, bt, e, t, ae, bu, bv, bw, af, bx, o int32
	var by, ag, F, u, bz, ah, bA, ai, G, v, bB, aj, w, bC, ak, g int32
	var al, bD, bE, bF, bG, p, bH, am, bI, q, bJ, H, an, ao, bK, ap int32
	var aq, bL, f, x, ar, bM, bN, bO, as, bP, r, bQ, at, I, y, bR int32
	var au, bS, av, J, z, bT, aw, A, bU, ax, h, ay, bV, s, bW, K int32
	var bX, bY, bZ, az, b0, k, aA, b1, aB, B, aC, aD, b2, b3, aE, C int32
	var aF, aG, b4, aH, aI, aJ, aK, L, aL, b5, N, b6, aM, O, b7, P int32
	var b8, aN, aO, aP int32
	var b9, aQ, Q, D, R, aR, S, aS, T, E, U, aT, V, ca, cb, c int64
	var cc, d, aU, l, aV, aW, aX, aY, cd, ce, aZ, cf, cg, W, a0, a1 int64
	var a2, a3, a4, a5, X, a6, a7, a8, a9, Y, i, ba, n, bb, bc, bd int64
	var be, ch, ci, bf, cj, ck, Z, bg, bh, bi, bj, bk, bl, aa, bm, bn int64
	var bo, bp, ab, j int64
	_, _, _ = bG, b6, b8
	bq = m.G0
	b = bq - 112
	m.G0 = b
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	if br != 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+3872)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	bt = m.G0
	e = bt - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if ac == ad {
		goto s
	}
	if l2 != 0 {
		goto t
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if ae == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bu != 0 {
		g = 0
		goto a
	}
u:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, t, bw, 16920368)
	a = m.M
	g = bv
a:
	m.G0 = e + 16
	aP = g
v:
	m.G0 = b + 112
	return aP
r:
	b9 = *(*int64)(unsafe.Add(a, uint32(l0+3936)))
	al = l0 + 3944
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	if bD == 0 {
		goto w
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[67]))
	bG = Fn12646(m, 17055432, 55, 1, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al))) = bE
w:
	p = l0 + 3928
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bH + 1
	am = b + 104
	bI = m.G0
	q = bI - 16
	m.G0 = q
	bJ = Fn12324(m, 20130272, q)
	a = m.M
	if bJ != 0 {
		goto x
	}
	aQ = 9223372036854775807
	Q = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(Q+9223372036) < 18446744073 {
		goto y
	}
	D = Q>>63 ^ aQ
z:
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	R = base.I64_extend_i32_s(H)
	if H < 1 {
		goto A
	}
	if D <= R^9223372036854775807 {
		goto f
	}
	S = aQ
l:
	*(*int64)(unsafe.Add(a, uint32(am))) = S
B:
	m.G0 = q + 16
	an = l0 + 3936
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0+3872)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	aq = b + 80
	bL = m.G0
	f = bL - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if ao == ap {
		goto C
	}
	if l2 != 0 {
		goto D
	}
C:
	ar = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if ar == 0 {
		goto E
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if bM != 0 {
		h = 0
		goto b
	}
E:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, x, bO, 16920368)
	a = m.M
	h = bN
b:
	m.G0 = f + 16
	ay = b + 96
	bV = m.G0
	s = bV - 16
	m.G0 = s
	bW = Fn12324(m, 20130272, s)
	a = m.M
	if bW != 0 {
		goto F
	}
	aS = 9223372036854775807
	T = *(*int64)(unsafe.Add(a, uint32(s)))
	if uint64(T+9223372036) < 18446744073 {
		goto G
	}
	E = T>>63 ^ aS
H:
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	U = base.I64_extend_i32_s(K)
	if K < 1 {
		goto I
	}
	if E <= U^9223372036854775807 {
		goto g
	}
	V = aS
m:
	*(*int64)(unsafe.Add(a, uint32(ay))) = V
J:
	m.G0 = s + 16
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bX + -1
	ca = *(*int64)(unsafe.Add(a, uint32(b)+96))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	c = ca - cb
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	az = bZ + 88
	b0 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	k = Fn3093(m, l1, 16999566, 16936819)
	a = m.M
	if k != 0 {
		goto e
	}
	aA = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = b1 + 88
	B = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	if B == aA {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = b3 + 88
	C = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b0
	if C == b2 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto h
	}
	Fn2144(m, C)
	a = m.M
h:
	cc = *(*int64)(unsafe.Add(a, uint32(an)))
	d = c - cc
	switch int32(1) {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	if d < 0 {
		goto N
	}
	a4 = 1000
	a5 = base.I64_div_u_s(d, a4)
	i = a5 + base.I64_extend_i32_u(base.B2i32(d-a5*a4 != 0))
c:
	switch int32(1) {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	if c < 0 {
		goto R
	}
	bk = 1000
	bl = base.I64_div_u_s(c, bk)
	j = bl + base.I64_extend_i32_u(base.B2i32(c-bl*bk != 0))
d:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = b4 << 1
	aI = base.I32_wrap_i64(i)
	aJ = base.I32_wrap_i64(j)
	aK = *(*int32)(unsafe.Add(a, _consts[67]))
	if k != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	L = 16
	aL = b + L
	b5 = m.G0
	N = b5 - L
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aL
	b6 = Fn12717(m, aK, 17054289, aL)
	a = m.M
	m.G0 = N + L
i:
	*(*int64)(unsafe.Add(a, uint32(l0+3936))) = c + b9
	aP = h
	goto v
t:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac | af
	bx = Fn2179(m, t, e+12, l2, e+8)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < bx {
		goto T
	}
	if o&1 != 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto n
	}
	Fn2144(m, o)
	a = m.M
n:
	F = 0
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u&1 != 0 {
		g = F
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		g = F
		goto a
	}
	Fn2144(m, u)
	a = m.M
	g = F
	goto a
T:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	ai = -2
	G = Fn875(m, t, bA&ai, o&ai, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v&1 != 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	aj = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto o
	}
	Fn2144(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w&1 != 0 {
		g = G
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		g = G
		goto a
	}
	Fn2144(m, w)
	a = m.M
	g = G
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	goto B
y:
	D = Q * 1000000000
	goto z
f:
	S = D + R
	goto l
A:
	if H == 0 {
		goto f
	}
	aR = int64(-9223372036854775807 - 1)
	if D < aR-R {
		S = aR
		goto l
	}
	goto f
D:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao | as
	bP = Fn2179(m, x, f+12, l2, f+8)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if -1 < bP {
		goto U
	}
	if r&1 != 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	at = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto p
	}
	Fn2144(m, r)
	a = m.M
p:
	I = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y&1 != 0 {
		h = I
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	au = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		h = I
		goto b
	}
	Fn2144(m, y)
	a = m.M
	h = I
	goto b
U:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	av = -2
	J = Fn875(m, x, bS&av, r&av, aq)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z&1 != 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	aw = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto q
	}
	Fn2144(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A&1 != 0 {
		h = J
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	ax = bU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		h = J
		goto b
	}
	Fn2144(m, A)
	a = m.M
	h = J
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	goto J
G:
	E = T * 1000000000
	goto H
g:
	V = E + U
	goto m
I:
	if K == 0 {
		goto g
	}
	aT = int64(-9223372036854775807 - 1)
	if E < aT-U {
		V = aT
		goto m
	}
	goto g
j:
	i = Y
	goto c
K:
	if d < 0 {
		goto V
	}
	cg = base.I64_div_u_s(d, int64(1000))
	i = cg
	goto c
L:
	if d < 0 {
		goto W
	}
	aY = 1000
	cd = base.I64_div_u_s(d, aY)
	ce = base.I64_rem_u_s(d, aY)
	i = cd + base.I64_extend_i32_u(base.B2i32(ce != 0))
	goto c
M:
	aU = 1000
	l = base.I64_div_s(d, aU)
	aV = d - l*aU
	aW = aV >> 63
	aX = aV ^ aW - aW
	if 500 < uint64(aX) {
		goto X
	}
	if l&1 == 0 {
		Y = l
		goto j
	}
	if aX != 500 {
		Y = l
		goto j
	}
X:
	if !(d < 0) {
		i = l + 1
		goto c
	}
	i = l + -1
	goto c
W:
	aZ = 0
	cf = base.I64_div_u_s(aZ-d, int64(1000))
	i = aZ - cf
	goto c
V:
	W = 0
	a0 = W - d
	a1 = 1000
	a2 = base.I64_div_u_s(a0, a1)
	if a0-a2*a1 != W {
		goto Y
	}
	a3 = W
Z:
	i = a3 - a2
	goto c
Y:
	a3 = -1
	goto Z
N:
	X = 0
	a6 = X - d
	a7 = 1000
	a8 = base.I64_div_u_s(a6, a7)
	if a6-a8*a7 != X {
		goto aa
	}
	a9 = X
ab:
	Y = a9 - a8
	goto j
aa:
	a9 = -1
	goto ab
k:
	j = ab
	goto d
O:
	if c < 0 {
		goto ac
	}
	ck = base.I64_div_u_s(c, int64(1000))
	j = ck
	goto d
P:
	if c < 0 {
		goto ad
	}
	be = 1000
	ch = base.I64_div_u_s(c, be)
	ci = base.I64_rem_u_s(c, be)
	j = ch + base.I64_extend_i32_u(base.B2i32(ci != 0))
	goto d
Q:
	ba = 1000
	n = base.I64_div_s(c, ba)
	bb = c - n*ba
	bc = bb >> 63
	bd = bb ^ bc - bc
	if 500 < uint64(bd) {
		goto ae
	}
	if n&1 == 0 {
		ab = n
		goto k
	}
	if bd != 500 {
		ab = n
		goto k
	}
ae:
	if !(c < 0) {
		j = n + 1
		goto d
	}
	j = n + -1
	goto d
ad:
	bf = 0
	cj = base.I64_div_u_s(bf-c, int64(1000))
	j = bf - cj
	goto d
ac:
	Z = 0
	bg = Z - c
	bh = 1000
	bi = base.I64_div_u_s(bg, bh)
	if bg-bi*bh != Z {
		goto af
	}
	bj = Z
ag:
	j = bj - bi
	goto d
af:
	bj = -1
	goto ag
R:
	aa = 0
	bm = aa - c
	bn = 1000
	bo = base.I64_div_u_s(bm, bn)
	if bm-bo*bn != aa {
		goto ah
	}
	bp = aa
ai:
	ab = bp - bo
	goto k
ah:
	bp = -1
	goto ai
S:
	aM = b + 48
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k + O
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	b7 = m.G0
	P = b7 - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aM
	b8 = Fn12717(m, aK, 17054289, aM)
	a = m.M
	m.G0 = P + O
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto i
	}
	Fn2144(m, k)
	a = m.M
	goto i
}
func Fn4508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, d, Q, f, j, R, r, k, e, g, S, s, t, T, U, V int32
	var l, b, u, n, o, p, v, W, X, h, w, x, y, q, z, i int32
	var A, B, Y, C, D, E, F, Z, G, aa, H, I, ab, J, ac, ad int32
	var K, L, N, O, c int32
	P = m.G0
	d = P - 16
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Q & -2
	j = *(*int32)(unsafe.Add(a, uint32(f+112)))
	R = *(*int32)(unsafe.Add(a, uint32(j+76)))
	r = f + 128
	k = l2 - r
	e = k >> 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(R+e))))
	S = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if S != 0 {
		c = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(a, uint32(j+80)))
	if t == 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	l = T
h:
	b = Fn1648(m, k)
	a = m.M
	if b != 0 {
		goto i
	}
	c = -1
a:
	m.G0 = d + 16
	return c
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[68]))))
	l = U | V
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	if l&255 == u {
		goto d
	}
	n = r + k
	o = l
j:
	p = o & 255
	if uint32(p) < 16 {
		goto k
	}
	v = 4
	W = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(v)%32)))+uint32(_consts[69]))))
	h = W + v
l:
	w = base.I32_rotl(int32(-2), h)
	x = Fn4501(m, s, l0, d+8, -2147483646, base.I32_extend8_s(h), 6)
	a = m.M
	if x == 0 {
		goto e
	}
	if -1 < x {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		c = -1
		goto a
	}
	q = -1
	z = y + q
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		O = q
		goto f
	}
	c = q
	goto a
f:
	Fn2144(m, b)
	a = m.M
	c = O
	goto a
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		c = g
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		c = g
		goto a
	}
	O = g
	goto f
k:
	X = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[69]))))
	h = X
	goto l
e:
	K = o & w
	if K&255 != 0 {
		o = K
		goto j
	}
	goto d
m:
	i = *(*int32)(unsafe.Add(a, uint32(f+112)))
	A = *(*int32)(unsafe.Add(a, uint32(i+80)))
	if A == 0 {
		goto n
	}
	B = A + e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = Y & w
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	if C&255 == 0 {
		goto c
	}
b:
	goto e
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if E != 253 {
		H = E
		I = n
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+68)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = F + e*Z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = aa
	I = G
o:
	if H&255 != 237 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i+76)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ab+e))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(J)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[70]))))
	if ac == 0 {
		goto b
	}
	ad = 9
	*(*uint16)(unsafe.Add(a, uint32(n+2))) = uint16(ad)
	goto b
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i+22))))
	if int32(1)<<(uint(h)%32)&D != D {
		goto b
	}
	goto c
	goto c
}
func Fn4517(m *base.Module) int32 {
	a := m.M
	var e, b, D, E, n, c, F, o, p, k, l, G, d, H, q, r int32
	var s, I, f, J, t, u, g, K, v, w, h, L, x, y, i, N int32
	var z, A, B, C, j int32
	e = 0
	b = Fn2096(m, 20236968, 1013)
	a = m.M
	if b == e {
		j = e
		goto b
	}
	D = Fn2170(m, b, 16991150, 20236952)
	a = m.M
	if D != 0 {
		goto a
	}
	E = Fn2170(m, b, 16988364, 20236960)
	a = m.M
	if E != 0 {
		goto a
	}
	n = 0
	c = Fn2138(m, n)
	a = m.M
	if c == n {
		goto a
	}
	F = Fn2170(m, b, 16805021, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	if F != 0 {
		goto a
	}
	k = 0
	l = 17295696
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	d = Fn1648(m, int32(1)<<(uint(k)%32))
	a = m.M
	if d == 0 {
		goto a
	}
	H = Fn2170(m, c, G, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	if H != 0 {
		goto a
	}
	s = k + 1
	if s != 19 {
		k = s
		l = l + 4
		goto i
	}
	I = Fn2170(m, c, 16977547, 20252432)
	a = m.M
	if I != 0 {
		goto a
	}
	f = Fn1648(m, 0)
	a = m.M
	J = Fn2170(m, b, 16991988, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	if J != 0 {
		goto a
	}
	g = Fn1648(m, 1)
	a = m.M
	K = Fn2170(m, b, 16992000, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	if K != 0 {
		goto a
	}
	h = Fn1648(m, 2)
	a = m.M
	L = Fn2170(m, b, 16991976, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	if L != 0 {
		goto a
	}
	i = Fn1648(m, 5)
	a = m.M
	N = Fn2170(m, b, 16991963, i)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto h
	}
	Fn2144(m, i)
	a = m.M
h:
	if N != 0 {
		goto a
	}
	j = b
b:
	return j
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		j = e
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		j = e
		goto b
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn4558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, k, B, al, C, j, D, am, E, an, ao, F, G, ap, H int32
	var s, I, l, n, aq, ar, J, g, K, L, N, O, t, P, as, Q int32
	var at, c, R, au, S, u, T, U, av, h, V, W, X, Y, v, aw int32
	var ax, Z, aa, w, ay, d, o, az, aA, aB, p, ab, ac, x, aC, e int32
	var q, aD, aE, aF, r, f, aG, aH, ad, aI, ae, y, aJ, aK, z, af int32
	var ag, ah, aL, A, ai, aj, i int32
	ak = m.G0
	b = ak - 64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if k == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if B < 1 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = B
	j = al
j:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(D+-263) < 3 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[64])))
	if am&8 == 0 {
		goto l
	}
k:
	E = j + 4
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = *(*int32)(unsafe.Add(a, uint32(k+an<<2)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
l:
	F = j + 24
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G < 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+G<<2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
m:
	H = C + -1
	if H != 0 {
		C = H
		j = j + 44
		goto j
	}
i:
	Fn2365(m, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 0
h:
	s = 0
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	if n == I {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))) = ar + -1
	Fn2197(m, n)
	a = m.M
	g = n
o:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = g + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = t
	P = g + -4
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | as&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = s
	*(*int32)(unsafe.Add(a, uint32(g+8))) = s
	Q = K + 3824
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	c = g
p:
	if c == 0 {
		i = s
		goto a
	}
	R = l0 + 16
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1 <= au {
		goto q
	}
	i = c
a:
	m.G0 = b + 64
	return i
r:
	c = I
	goto p
n:
	J = Fn4220(m, 20187664)
	a = m.M
	if J == 0 {
		goto r
	}
	g = J
	goto o
q:
	S = 0
	u = S
	T = S
s:
	U = 8
	av = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	h = av + u
	V = *(*int32)(unsafe.Add(a, uint32(h+20)))
	W = *(*int32)(unsafe.Add(a, uint32(h+16)))
	X = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(h+U)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[64]))))
	if aw&1 == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Z = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+52))) = V
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	aa = 17030167
	w = 0
	ay = m.G0
	d = ay - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	o = Fn4648(m, aa, w)
	a = m.M
	if o < w {
		p = w
		goto b
	}
	if o != 0 {
		goto u
	}
	p = 20198636
b:
	m.G0 = d + 16
	f = p
v:
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	if aH&33554432 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
w:
	aI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = c + 8
	y = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aI <= y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = y + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aJ+y<<2))) = f
	z = 0
f:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	if z != 0 {
		goto d
	}
	ah = T + 1
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if ah < aL {
		u = u + 44
		T = ah
		goto s
	}
	i = c
	goto a
d:
	A = 0
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		i = A
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		i = A
		goto a
	}
	Fn2144(m, c)
	a = m.M
	i = A
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	ac = 17030176
	x = 0
	aC = m.G0
	e = aC - ab
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	q = Fn4648(m, ac, x)
	a = m.M
	if q < x {
		r = x
		goto c
	}
	if q != 0 {
		goto y
	}
	r = 20198636
c:
	m.G0 = e + 16
	f = r
	goto v
u:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	if o == 1 {
		aA = Fn4649(m, d+8, d+4)
		a = m.M
		p = aA
		goto b
	}
	aB = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = aB
	goto b
y:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aD
	if q == 1 {
		aE = Fn4649(m, e+8, e+4)
		a = m.M
		r = aE
		goto c
	}
	aF = Fn4650(m, e+8, e+4, 0, q)
	a = m.M
	r = aF
	goto c
e:
	Fn4147(m, 16960581, 569)
	a = m.M
	z = -1
	goto f
x:
	aK = Fn1566(m, c, f)
	a = m.M
	z = aK
	goto f
}
func Fn4707(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	b := m.M
	var t, u, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, l, P, Q, e, aD, R, aE, S, aF, T int64
	var aG, n, g, f, U, V, W, X, Y, c, Z, h, aa, ab, i, ac int64
	var ad, ae, j, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw int64
	var o, p, ax, ay, a, az, d, aH, aI, aJ, aK, aA, aL, aB, aC, aM int32
	var q, r, s int32
	t = l1 ^ 8387220255154660723
	u = l0 ^ 7816392313619706465
	v = l1 ^ 7237128888997146477
	w = l0 ^ 8317987319222330741
	if 8 <= l3 {
		goto g
	}
	O = w
	l = v
	a = l2
	P = t
	Q = u
	az = l3
h:
	d = 0
	e = 0
	switch az + -1 {
	case 0:
		aB = d
		aC = d
		goto a
	case 1:
		aA = d
		goto b
	case 2:
		goto i
	case 3:
		T = e
		goto c
	case 4:
		S = e
		goto d
	case 5:
		R = e
		goto e
	case 6:
		goto j
	default:
		n = e
		q = d
		r = d
		s = d
	}
f:
	g = 255
	f = 16
	U = n | base.I64_extend_i32_u(l3)<<56 | base.I64_extend_i32_u(r)&g<<(uint(f)%64) | base.I64_extend_i32_u(q)&g<<8 | base.I64_extend_i32_u(s)&g
	V = U ^ P
	W = V + Q
	X = base.I64_rotl(V, f) ^ W
	Y = l + O
	c = 32
	Z = X + base.I64_rotl(Y, c)
	h = 13
	aa = base.I64_rotl(l, h) ^ Y
	ab = W + aa
	i = 17
	ac = ab ^ base.I64_rotl(aa, i)
	ad = Z ^ U + ac
	ae = ad ^ base.I64_rotl(ac, h)
	j = 21
	af = base.I64_rotl(X, j) ^ Z
	ag = base.I64_rotl(ab, c) ^ g + af
	ah = ae + ag
	ai = base.I64_rotl(ae, i) ^ ah
	aj = base.I64_rotl(af, f) ^ ag
	ak = base.I64_rotl(ad, c) + aj
	al = ai + ak
	am = base.I64_rotl(ai, h) ^ al
	an = base.I64_rotl(aj, j) ^ ak
	ao = base.I64_rotl(ah, c) + an
	ap = am + ao
	aq = base.I64_rotl(am, i) ^ ap
	ar = base.I64_rotl(an, f) ^ ao
	as = base.I64_rotl(al, c) + ar
	at = base.I64_rotl(aq, h) ^ (aq + as)
	au = base.I64_rotl(ar, j) ^ as
	av = base.I64_rotl(ap, c) + au
	aw = at + av
	return base.I64_rotl(at, i) ^ base.I64_rotl(base.I64_rotl(au, f)^av, j) ^ base.I64_rotl(aw, c) ^ aw
g:
	x = w
	k = v
	o = l2
	y = t
	z = u
	p = l3
k:
	A = *(*int64)(unsafe.Add(b, uint32(o)))
	B = A ^ y
	C = B + z
	D = k + x
	E = base.I64_rotl(k, int64(13)) ^ D
	F = C + E
	G = F ^ base.I64_rotl(E, int64(17))
	H = base.I64_rotl(B, int64(16)) ^ C
	I = 32
	J = H + base.I64_rotl(D, I)
	K = base.I64_rotl(H, int64(21)) ^ J
	L = base.I64_rotl(F, I)
	N = J ^ A
	ax = p + -8
	ay = o + 8
	if 15 < uint32(p) {
		x = N
		k = G
		o = ay
		y = K
		z = L
		p = ax
		goto k
	}
	O = N
	l = G
	a = ay
	P = K
	Q = L
	az = ax
	goto h
a:
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	n = e
	q = aC
	r = aB
	s = aM
	goto f
b:
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	aB = aA
	aC = aL
	goto a
i:
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	aA = aK
	goto b
c:
	aG = int64(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	n = aG<<24 | T
	q = aI
	r = aH
	s = aJ
	goto f
d:
	aF = int64(*(*uint8)(unsafe.Add(b, uint32(a+4))))
	T = aF<<32 | S
	goto c
e:
	aE = int64(*(*uint8)(unsafe.Add(b, uint32(a+5))))
	S = aE<<40 | R
	goto d
j:
	aD = int64(*(*uint8)(unsafe.Add(b, uint32(a+6))))
	R = aD << 48
	goto e
}
func Fn4749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, ar, r, as, j, G, k, H, I, J, s, w, b, K, L, N int32
	var O, at, au, av, f, t, P, aw, ax, c, l, x, ay, az, aA, Q int32
	var R, S, y, n, aB, T, U, d, aC, g, V, aD, z, aE, aF, aG int32
	var A, W, X, aH, o, B, Y, Z, u, aa, ab, ac, p, aI, ad, ae int32
	var af, h, ag, ah, ai, aJ, e, aK, i, aj, aL, C, aM, aN, aO, D int32
	var ak, al, aP, q, E, am, an, v, ao, ap int32
	var aq int64
	F = 0
	ar = m.G0
	r = ar - 16
	m.G0 = r
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	j = Fn4359(m, as, 20279776)
	a = m.M
	if j == F {
		f = F
		goto b
	}
	G = 0
	k = Fn3363(m, j, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	if k == 0 {
		f = G
		goto b
	}
	J = 0
	s = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if s == 20198636 {
		b = J
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if w < 1 {
		b = J
		goto j
	}
	if 1073741823 < uint32(w) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
r:
	b = s
j:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
k:
	if b == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		f = b
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		f = b
		goto b
	}
	Fn2144(m, b)
	a = m.M
	t = b
t:
	if t != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16923542
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16922824
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = r + 16
	return
u:
	P = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if P == 20198044 {
		goto l
	}
	aw = Fn2627(m, P, 20198044)
	a = m.M
	if aw != 0 {
		goto l
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	c = 0
v:
	l = Fn3052(m, 16964884)
	a = m.M
	if l != 0 {
		goto w
	}
	y = -1
x:
	if -1 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16964817
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16922824
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	t = f
	goto t
s:
	at = Fn4117(m)
	a = m.M
	if at != 0 {
		f = 0
		goto b
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4116(m, av, 16923374)
	a = m.M
	f = au
	goto b
y:
	if y != 0 {
		goto c
	}
	n = Fn3052(m, 16835801)
	a = m.M
	if n != 0 {
		goto z
	}
	d = 0
A:
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16922952
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16922824
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
l:
	ax = *(*int32)(unsafe.Add(a, uint32(t+8)))
	c = ax
	goto v
w:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if x == 20193232 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if ay&536870912 != 0 {
		goto e
	}
	az = Fn2627(m, x, 20193232)
	a = m.M
	if az != 0 {
		goto e
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	Q = -1
C:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto m
	}
	Fn2144(m, l)
	a = m.M
m:
	y = Q
	goto x
e:
	aA = Fn1831(m, c, l)
	a = m.M
	Q = aA
	goto C
c:
	ac = r + 12
	p = Fn3052(m, 16965543)
	a = m.M
	if p != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	af = -1
E:
	if -1 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16965478
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16922824
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
B:
	aC = m.G0
	g = aC - 16
	m.G0 = g
	V = Fn3052(m, 16964884)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	if V != 0 {
		goto G
	}
	u = -1
f:
	m.G0 = g + 16
	if -1 < u {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16964854
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16922824
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
z:
	aB = Fn4396(m, n)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto n
	}
	Fn2144(m, n)
	a = m.M
n:
	d = aB
	goto A
H:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
G:
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn3054(m, aD, g+12)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if aE&32 != 0 {
		goto I
	}
	if z == 20193232 {
		goto J
	}
	aF = Fn2627(m, z, 20193232)
	a = m.M
	if aF == 0 {
		goto K
	}
J:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aG, 16792923)
	a = m.M
	o = -1
o:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		u = o
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	if Z != 0 {
		u = o
		goto f
	}
	Fn2144(m, B)
	a = m.M
	u = o
	goto f
I:
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
M:
	aH = Fn1792(m, c, A, d)
	a = m.M
	o = aH
	goto o
K:
	Fn4147(m, 16960634, 2799)
	a = m.M
	o = -1
	goto o
F:
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ag = 0
	if h == ag {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	if base.B2i32(h != ag)&base.B2i32(h != 20198636) != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+3856)))
	e = Fn2166(m, aJ, 16865290)
	a = m.M
	if e != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16865271
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16922824
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
D:
	aI = Fn1799(m, c, p, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto p
	}
	Fn2144(m, p)
	a = m.M
p:
	af = aI
	goto E
d:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto a
N:
	aK = m.G0
	i = aK - 16
	m.G0 = i
	aj = Fn3052(m, 16965543)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aj
	if aj != 0 {
		goto O
	}
	v = -1
h:
	m.G0 = i + 16
	if !(-1 < v) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16965513
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16922824
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
O:
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn3054(m, aL, i+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if aM&32 != 0 {
		goto P
	}
	if C == 20193232 {
		goto Q
	}
	aN = Fn2627(m, C, 20193232)
	a = m.M
	if aN == 0 {
		goto R
	}
Q:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aO, 16792923)
	a = m.M
	q = -1
q:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		v = q
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	if an != 0 {
		v = q
		goto h
	}
	Fn2144(m, E)
	a = m.M
	v = q
	goto h
P:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ak + 1
S:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
T:
	aP = Fn1792(m, c, D, e)
	a = m.M
	q = aP
	goto q
R:
	Fn4147(m, 16960634, 2799)
	a = m.M
	q = -1
	goto q
}
func Fn4867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aq, b, ar, B, as, C, at, h, au, av, D, E, f, F, aw, G int32
	var w, ax, H, I, J, K, ay, L, az, N, O, aA, aB, P, aC, Q int32
	var aD, aE, x, aF, R, aG, S, T, aH, U, aI, V, aJ, aK, k, y int32
	var W, X, Y, aL, i int32
	var aM, Z, l, g, aa, ab, ac, ad int64
	var d, ae, j, n, c, af, o, p, ag, q, ah, ai, z, r, s, t float64
	var aj, u, ak, al, A, am, an, e, aN, ao, ap, v, aO float64
	aq = m.G0
	b = aq - 32
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ar+48)))
	if B != 0 {
		goto o
	}
	C = 0
p:
	if C == 0 {
		goto q
	}
	at = m.G0
	h = at - 16
	m.G0 = h
	if l0 != 0 {
		goto r
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	l = -1
f:
	m.G0 = h + 16
	if l != -1 {
		goto s
	}
	K = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if L == K {
		N = K
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = az
t:
	if N == 0 {
		goto g
	}
	O = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if P == O {
		Q = O
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aC
u:
	aD = Fn4118(m, Q, aA)
	a = m.M
	if aD == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aE, 16803474)
	a = m.M
g:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if R == x {
		S = x
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aG
v:
	if S == 0 {
		goto c
	}
	i = -1
a:
	m.G0 = b + 32
	return i
c:
	i = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
	goto c
q:
	d = Fn1341(m, l0)
	a = m.M
	if base.F64_ne(d, float64(-1)) != 0 {
		goto h
	}
	T = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if U == T {
		V = T
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = aI
w:
	if V == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = -1
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(B+132)))
	C = base.B2i32(as != 0)
	goto p
r:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+84)))
	D = av & 16777216
	if D != 0 {
		f = l0
		goto i
	}
	E = Fn507(m, l0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	l = -1
	goto f
i:
	F = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if 15 < uint32(F) {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(aw * (1 - F&3))
	H = 0
y:
	if D != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	aM = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if H != 0 {
		goto z
	}
	Z = aM
A:
	l = Z
	goto f
x:
	G = 8
	w = 1
	ax = Fn1664(m, f, h+G, G, w, w, w)
	a = m.M
	H = int32(uint32(ax) >> 31)
	goto y
z:
	Z = -1
	goto A
h:
	if base.F64_eq(d, d) == 0 {
		aJ = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
		aK = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aK, 17027819)
		a = m.M
		i = -1
		goto a
	}
	k = b + 8
	g = base.I64_reinterpret_f64(d)
	y = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	W = y + -1023
	if uint32(y) < 1075 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(k))) = d
	if g&4503599627370495 == 0 {
		goto C
	}
	if W == 1024 {
		ae = d
		goto j
	}
C:
	j = base.F64_reinterpret_i64(g & int64(-9223372036854775807-1))
e:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	n = base.F64_convert_i32_u(l3)
	c = base.F64_mul(j, n)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
	af = *(*float64)(unsafe.Add(a, uint32(b)+8))
	switch l4 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_ge(c, float64(0)) != 0 {
		goto G
	}
	an = base.F64_floor(am)
H:
	e = an
b:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = e
	if base.F64_ge(e, n) == 0 {
		goto I
	}
	ao = base.F64_sub(e, n)
	ap = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = ao
	v = base.F64_add(af, ap)
K:
	if base.F64_ge(v, float64(-9.223372036854776e+18)) == 0 {
		goto L
	}
	if base.F64_lt(v, float64(9.223372036854776e+18)) != 0 {
		goto M
	}
L:
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aL, 16803474)
	a = m.M
	i = -1
	goto a
j:
	j = ae
	goto e
B:
	if !(1022 < uint32(y)) {
		*(*int64)(unsafe.Add(a, uint32(k))) = g & int64(-9223372036854775807-1)
		j = d
		goto e
	}
	aa = base.I64_extend_i32_u(W)
	if g<<(uint(aa)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(k))) = d
		j = base.F64_reinterpret_i64(g & int64(-9223372036854775807-1))
		goto e
	}
	ab = int64(-4503599627370496) >> (uint(aa) % 64) & g
	*(*int64)(unsafe.Add(a, uint32(k))) = ab
	ae = base.F64_sub(d, base.F64_reinterpret_i64(ab))
	goto j
D:
	e = base.F64_floor(c)
	goto b
E:
	e = base.F64_ceil(c)
	goto b
F:
	ac = base.I64_reinterpret_f64(c)
	X = base.I32_wrap_i64(int64(uint64(ac)>>52)) & 2047
	if 1074 < uint32(X) {
		ai = c
		goto k
	}
	if 1021 < uint32(X) {
		goto N
	}
	z = base.F64_mul(c, float64(0))
O:
	if base.F64_ne(base.F64_abs(base.F64_sub(c, z)), float64(0.5)) != 0 {
		e = z
		goto b
	}
	r = base.F64_mul(c, float64(0.5))
	ad = base.I64_reinterpret_f64(r)
	Y = base.I32_wrap_i64(int64(uint64(ad)>>52)) & 2047
	if 1074 < uint32(Y) {
		al = r
		goto l
	}
	if 1021 < uint32(Y) {
		goto P
	}
	A = base.F64_mul(r, float64(0))
Q:
	e = base.F64_add(A, A)
	goto b
k:
	z = ai
	goto O
N:
	o = base.F64_abs(c)
	p = base.F64_sub(base.F64_add(base.F64_add(o, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), o)
	if base.F64_gt(p, float64(0.5)) == 0 {
		goto R
	}
	q = base.F64_add(base.F64_add(o, p), float64(-1))
m:
	if ac < 0 {
		goto S
	}
	ah = q
T:
	ai = ah
	goto k
R:
	ag = base.F64_add(o, p)
	if base.F64_le(p, float64(-0.5)) == 0 {
		q = ag
		goto m
	}
	q = base.F64_add(ag, float64(1))
	goto m
S:
	ah = base.F64_neg(q)
	goto T
l:
	A = al
	goto Q
P:
	s = base.F64_abs(r)
	t = base.F64_sub(base.F64_add(base.F64_add(s, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), s)
	if base.F64_gt(t, float64(0.5)) == 0 {
		goto U
	}
	u = base.F64_add(base.F64_add(s, t), float64(-1))
n:
	if ad < 0 {
		goto V
	}
	ak = u
W:
	al = ak
	goto l
U:
	aj = base.F64_add(s, t)
	if base.F64_le(t, float64(-0.5)) == 0 {
		u = aj
		goto n
	}
	u = base.F64_add(aj, float64(1))
	goto n
V:
	ak = base.F64_neg(u)
	goto W
G:
	an = base.F64_ceil(am)
	goto H
I:
	if base.F64_lt(e, float64(0)) == 0 {
		v = af
		goto K
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ao = base.F64_add(aN, n)
	ap = float64(-1)
	goto J
M:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_trunc_sat_f64_s(v)
	aO = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.I32_trunc_sat_f64_s(aO)
	goto c
}
func Fn5004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, b, p, q, R, r, k, s, t, l, u, v, S, w, x, T int32
	var y, U, n, z, A, V, e, B, W, X, f, Y, Z, aa, C, D int32
	var ab, ac, ad, E, ae, af, ag, ah, ai, aj, F, ak, al, j, am, an int32
	var G, ao, H, I, ap, aq, ar, as, at, au, av, J, aw, ax, K, d int32
	var g, L, ay, az, aA, h, N, O, P, aB, i, o, aC, aD, aE, c int32
	var aF, aG, aH, aI int64
	Q = m.G0
	b = Q - 80
	m.G0 = b
	p = 20277540
	if l2 != p {
		goto f
	}
	z = 1
g:
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	A = b + 32
	V = m.G0
	e = V - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	B = e + 12
	Fn2994(m, B)
	a = m.M
	W = Fn3065(m, B, 16866497, A)
	a = m.M
	if -1 < W {
		goto i
	}
	Fn2998(m, e+12)
	a = m.M
	f = 0
j:
	m.G0 = e + 48
	if f != 0 {
		goto k
	}
	c = 0
a:
	m.G0 = b + 80
	return c
h:
	if l1 != 0 {
		goto l
	}
	c = 1
	goto a
f:
	q = 0
	R = *(*int32)(unsafe.Add(a, _consts[71]))
	r = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if R != r {
		n = q
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[72]))
	s = 2
	t = 7
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	u = int32(uint32(l)>>(uint(s)%32)) & t
	if int32(uint32(k)>>(uint(s)%32))&t != u {
		n = q
		goto c
	}
	if l&32 == 0 {
		goto m
	}
	if l&64 != 0 {
		goto n
	}
	v = 28
o:
	w = l2 + v
p:
	if k&32 == 0 {
		goto q
	}
	if k&64 != 0 {
		goto r
	}
	x = 28
s:
	y = p + x
t:
	U = Fn12675(m, w, y, u*r)
	a = m.M
	n = base.B2i32(U == 0)
c:
	z = n
	goto g
m:
	S = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	w = S
	goto p
n:
	v = 20
	goto o
q:
	T = *(*int32)(unsafe.Add(a, _consts[73]))
	y = T
	goto t
r:
	x = 20
	goto s
k:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, aa, Z, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	E = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l3+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	Fn4157(m, ab, ac, ad+E, ae, af+E)
	a = m.M
	c = Y
	goto a
i:
	X = Fn3011(m, e+12)
	a = m.M
	f = X
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	F = l0 + 4
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak+60))))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	j = 0
	am = Fn4968(m, l0, l2, 6, l3, b+16)
	a = m.M
	if am == j {
		c = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an + 60
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	H = 7
	I = int32(uint32(al)>>(uint(H)%32)) & 1
	ap = ao&65407 | I<<(uint(H)%32)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ap)
	if I == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	av = Fn4969(m, l0, 20277540, 16, au, b)
	a = m.M
	if av == 0 {
		c = j
		goto a
	}
u:
	J = l0 + 4
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(aw+44))) = l4
	ax = Fn4966(m, l0, l1)
	a = m.M
	if ax == 0 {
		c = j
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if g == 0 {
		c = 1
		goto a
	}
	L = g + -1
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&2 != 0 {
		goto v
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	i = -1
b:
	if i < 0 {
		c = K
		goto a
	}
	o = 1
	if g == o {
		c = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+g<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aE
	c = o
	goto a
v:
	if d != 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	h = Fn1569(m, d, 0, aA)
	a = m.M
	if h != 0 {
		goto x
	}
	i = -1
	goto b
e:
	i = N
	goto b
w:
	aB = Fn1574(m, d, L, g, 0)
	a = m.M
	i = aB
	goto b
x:
	N = Fn1574(m, d, L, g, h)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
	i = N
	goto b
}
func Fn5627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, X, f, Y, Z, t, u, d, o, b, q, v, aa, g, ab, ac int32
	var w, x, c, y, z, A, B, C, ad, ae, af, p, h, ag, i, D int32
	var ah, E, F, G, ai, H, aj, ak, al, am, an, j, I, J, k, K int32
	var L, r, N, O, e, P, Q, R, S, l, T, n, s, U, V int32
	_ = an
	if l2 == 0 {
		W = Fn1648(m, 1)
		a = m.M
		return W
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn507(m, X)
	a = m.M
	if f != 0 {
		goto n
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	if l2 == 1 {
		goto o
	}
	if l2 < 2 {
		n = d
		goto b
	}
	o = 20252432
	b = d
	q = l1 + 4
	v = l2 + -1
p:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	g = Fn507(m, aa)
	a = m.M
	if g != 0 {
		goto q
	}
	c = 0
f:
	if c != 0 {
		goto r
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		n = y
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		n = y
		goto b
	}
	Fn2144(m, b)
	a = m.M
	return 0
o:
	s = Fn558(m, d)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 1073741823 {
		goto s
	}
	return s
b:
	return n
e:
	n = 0
	goto b
n:
	Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Y == 20189268 {
		d = f
		goto d
	}
	Z = Fn1647(m, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	d = Z
	goto d
r:
	if b != o {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		l = o
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		l = o
		goto c
	}
	Fn2144(m, c)
	a = m.M
	l = o
c:
	T = v + -1
	if T != 0 {
		b = l
		q = q + 4
		v = T
		goto p
	}
	n = l
	goto b
q:
	ab = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ab == 20189268 {
		c = g
		goto f
	}
	ac = Fn1647(m, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto h
	}
	Fn2144(m, g)
	a = m.M
h:
	c = ac
	goto f
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ad&3 == 1 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ae&3 != 1 {
		goto v
	}
u:
	af = Fn1648(m, 0)
	a = m.M
	e = af
a:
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if e == 0 {
		goto e
	}
	l = e
	goto c
v:
	p = 0
	h = Fn1704(m, b, c)
	a = m.M
	if h == p {
		e = p
		goto a
	}
	ag = m.G0
	i = ag - 16
	m.G0 = i
	D = Fn524(m, b, h, 116)
	a = m.M
	if D != 20199428 {
		j = D
		goto w
	}
	ah = 0
	E = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, _consts[74])) = F
	if F != 0 {
		goto k
	}
	Fn2144(m, 20199428)
	a = m.M
k:
	G = 4
	ai = *(*int32)(unsafe.Add(a, uint32(h+G)))
	H = 12
	aj = *(*int32)(unsafe.Add(a, uint32(ai+H)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+G)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aj
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = Fn4103(m, am, 17045799, i)
	a = m.M
	j = ah
w:
	m.G0 = i + 16
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto l
	}
	Fn2144(m, h)
	a = m.M
l:
	if j == 0 {
		e = p
		goto a
	}
	k = Fn532(m, j, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
m:
	if k == 0 {
		e = p
		goto a
	}
	r = Fn558(m, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		e = r
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		e = r
		goto a
	}
	Fn2144(m, k)
	a = m.M
	e = r
	goto a
s:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		return s
	}
	Fn2144(m, d)
	a = m.M
	return s
}
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, d, R, w, p, S, q, k, T, x, U, y, V, W, X, z int32
	var Y, Z, e, aa, c, ab, o, ac, ad, ae, f, A, af, B, ag, C int32
	var ah, h, ai, aj, b, ak, D, r, al, s, l, am, E, an, F, ao int32
	var ap, aq, G, ar, as, g, at, H, I, J, K, i, L, N, n, au int32
	var O, t, u, av, v, P, aw, ax, j int32
	_, _ = aj, ax
	Q = m.G0
	d = Q - 16
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	w = l1 + 92
	p = *(*int32)(unsafe.Add(a, uint32(w)))
	if R-p < l2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = p + l2
	S = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	c = S + p
k:
	if 4 < uint32(l2) {
		goto l
	}
	f = l2
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 1 {
		h = A
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	B = af<<8 | A
	if f == 2 {
		h = B
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	C = ag<<16 | B
	if f == 3 {
		h = C
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	h = ah<<24 | C
f:
	if -1 < h {
		goto m
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2147483647
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = Fn4103(m, ai, 16841594, d)
	a = m.M
	j = -1
c:
	m.G0 = d + 16
	return j
j:
	q = d + 12
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if k <= l2^2147483647 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, T, 17032977)
	a = m.M
	e = -1
a:
	if !(0 <= e) {
		j = -1
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = aa
	goto k
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if x < 0 {
		goto h
	}
	if x <= k {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, U, 16921336)
	a = m.M
	e = -1
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if W != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, X, 16950429)
	a = m.M
	e = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	y = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = y
	if y-k < l2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = k + l2
	V = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(q))) = V + k
	e = l2
	goto a
p:
	z = Fn5693(m, l0, l1, l2)
	a = m.M
	if !(0 <= z) {
		e = -1
		goto a
	}
	if !(uint32(l2) <= uint32(z)) {
		Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, Y, 16950429)
		a = m.M
		e = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l2
	Z = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	e = l2
	goto a
m:
	b = h | h>>31
	ak = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	D = l1 + 92
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if ak-r < b {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = r + b
	al = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	H = al + r
r:
	I = -1
	J = Fn3050(m, H, b, 0, 16809078, 0)
	a = m.M
	if J == 0 {
		j = I
		goto c
	}
	K = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = *(*int32)(unsafe.Add(a, uint32(i+12)))
	N = i + K
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	au = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if n != au {
		v = n
		P = L
		goto s
	}
	O = int32(uint32(n)>>3) + 6
	if uint32(n^2147483647) < uint32(O) {
		goto g
	}
	t = O + n
	if 536870911 < uint32(t) {
		goto g
	}
	u = Fn2364(m, L, t<<2)
	a = m.M
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i+24))) = t
	*(*int32)(unsafe.Add(a, uint32(i+12))) = u
	av = *(*int32)(unsafe.Add(a, uint32(i+8)))
	v = av
	P = u
s:
	*(*int32)(unsafe.Add(a, uint32(N))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(P+v<<2))) = J
	j = 0
	goto c
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ab != 0 {
		goto e
	}
	o = 4
	if l2 == 5 {
		f = o
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if ac != 0 {
		goto e
	}
	if l2 == 6 {
		f = o
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if ad != 0 {
		goto e
	}
	if l2 == 7 {
		f = o
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	if ae != 0 {
		goto e
	}
	f = o
	goto d
q:
	s = d + 12
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if l <= b^2147483647 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, am, 17032977)
	a = m.M
	g = -1
b:
	if !(0 <= g) {
		j = -1
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = at
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if E < 0 {
		goto i
	}
	if E <= l {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, an, 16921336)
	a = m.M
	g = -1
	goto b
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ap != 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, aq, 16950429)
	a = m.M
	g = -1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = F
	if F-l < b {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l + b
	ao = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + l
	g = b
	goto b
v:
	G = Fn5693(m, l0, l1, b)
	a = m.M
	if !(0 <= G) {
		g = -1
		goto b
	}
	if !(uint32(b) <= uint32(G)) {
		ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, ar, 16950429)
		a = m.M
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b
	as = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	g = b
	goto b
g:
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = Fn1132(m, aw)
	a = m.M
	j = I
	goto c
}
func Fn5912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, ah, ai, aj, ak, G, t, al, am, an, ao, H, e, ap, aq, f int32
	var k, ar, as, at, l, au, g, n, I, av, aw, ax, d, ay, az, aA int32
	var aB, aC, aD, aE, o, J, K, b, aF, p, u, aG, aH, L, N, v int32
	var O, aI, P, aJ, Q, h, aK, q, w, aL, aM, R, S, x, T, aN int32
	var U, aO, V, i, aP, r, y, aQ, aR, W, X, z, Y, aS, Z, aT int32
	var aa, j, aU, s, ab, aV, aW, ac, ad, A, ae, aX, af, aY, ag, B int32
	var C, D, E, c int32
	_ = aD
	F = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	ai = *(*int32)(unsafe.Add(a, _consts[75]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+F)))
	if ah != aj {
		goto i
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	t = ak<<8 | G
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	e = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[76])))
	if uint32(H) < 3 {
		f = e
		goto c
	}
	if G&3 != 0 {
		f = e
		goto c
	}
	ap = base.I32_rem_u_s(t, int32(100))
	if ap == 0 {
		goto j
	}
	f = e + 1
c:
	k = t + -1
	ar = base.I32_div_s(k, int32(4))
	as = base.I32_div_s(k, int32(-100))
	at = base.I32_div_s(k, int32(400))
	B = al
	C = am
	D = an
	E = ar + ao + k*365 + as + at + f
d:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(E+-719163)*86400 + base.I64_extend_i32_s(C*60+B+D*3600)
	c = 0
a:
	return c
i:
	l = 0
	au = m.G0
	g = au - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == l {
		goto k
	}
	d = Fn2166(m, l0, 16894709)
	a = m.M
	if d != 0 {
		goto l
	}
	b = 0
b:
	m.G0 = g + 16
	if b != 0 {
		goto m
	}
	return -1
j:
	aq = base.I32_rem_u_s(t, int32(400))
	if aq != 0 {
		f = e
		goto c
	}
	f = e + 1
	goto c
m:
	aF = m.G0
	p = aF - 16
	m.G0 = p
	u = Fn1653(m, b, p+12)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aG == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aH, 16900847)
	a = m.M
n:
	m.G0 = p + 16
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
	v = -1
	if u != v {
		goto o
	}
	O = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if P == O {
		Q = O
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aJ
p:
	if Q != 0 {
		c = v
		goto a
	}
o:
	h = Fn2166(m, l0, 16859386)
	a = m.M
	if h == 0 {
		c = v
		goto a
	}
	aK = m.G0
	q = aK - 16
	m.G0 = q
	w = Fn1653(m, h, q+12)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aL == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aM, 16900847)
	a = m.M
q:
	m.G0 = q + 16
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	x = -1
	if w != x {
		goto r
	}
	T = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(aN+88)))
	if U == T {
		V = T
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = aO
s:
	if V != 0 {
		c = x
		goto a
	}
r:
	i = Fn2166(m, l0, 16912631)
	a = m.M
	if i == 0 {
		c = x
		goto a
	}
	aP = m.G0
	r = aP - 16
	m.G0 = r
	y = Fn1653(m, i, r+12)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aQ == 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aR, 16900847)
	a = m.M
t:
	m.G0 = r + 16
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
	z = -1
	if y != z {
		goto u
	}
	Y = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if Z == Y {
		aa = Y
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aT
v:
	if aa != 0 {
		c = z
		goto a
	}
u:
	j = Fn2166(m, l0, 16944652)
	a = m.M
	if j == 0 {
		c = z
		goto a
	}
	aU = m.G0
	s = aU - 16
	m.G0 = s
	ab = Fn1653(m, j, s+12)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aW, 16900847)
	a = m.M
w:
	m.G0 = s + 16
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	A = -1
	if ab == A {
		goto x
	}
	B = ab
	C = y
	D = w
	E = u
	goto d
k:
	I = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if I == 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if av != 0 {
		b = 0
		goto b
	}
y:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, n, ax, 16920368)
	a = m.M
	b = aw
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	ay = Fn2184(m, d)
	a = m.M
	if ay != 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = Fn4108(m, n, aC, 16927714, g)
	a = m.M
	o = aB
A:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		b = o
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		b = o
		goto b
	}
	Fn2144(m, d)
	a = m.M
	b = o
	goto b
z:
	aE = Fn868(m, n, d, l, l)
	a = m.M
	o = aE
	goto A
x:
	ae = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if af == ae {
		ag = ae
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aY
B:
	if ag != 0 {
		c = A
		goto a
	}
	B = A
	C = y
	D = w
	E = u
	goto d
}
func Fn6003(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var as, c, at, F, G, au, H, s, I, J, K, t, L, av, x, y int32
	var N, O, u, n, v, aw int32
	var P, Q, R, S, T, U, g, h, i, d, V, W, e, f, z, X float64
	var Y, Z, aa, o, A, ab, p, B, ac, w, ax, ad, ae, af, ag, ah float64
	var j, k, ay, ai, az, aj, ak, aA, q, al, am, l, aB, aC, aD, r float64
	var aE, C, b float64
	var aF, aG, D, an, ao, ap, aq, ar, E int64
	_ = av
	as = m.G0
	c = as - 16
	m.G0 = c
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto i
	}
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto j
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = at
	P = base.F64_copysign(float64(1), l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto k
	}
	if base.F64_eq(P, float64(1)) != 0 {
		goto l
	}
	F = 1
m:
	s = F
b:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l2)<<1) {
		goto n
	}
	R = base.F64_copysign(float64(1), l2)
	if base.F64_eq(l2, float64(0)) != 0 {
		goto o
	}
	if base.F64_eq(R, float64(1)) != 0 {
		goto p
	}
	I = 1
q:
	t = I
c:
	L = s*112 + 17576896 + t<<4
	aF = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
r:
	m.G0 = c + 16
	return
j:
	T = base.F64_abs(l1)
	if base.F64_gt(T, float64(4.4942328371557893e+307)) != 0 {
		goto s
	}
	if base.F64_gt(base.F64_abs(l2), float64(4.4942328371557893e+307)) == 0 {
		goto t
	}
s:
	U = float64(0.5)
	g = base.F64_abs(base.F64_mul(l1, U))
	h = base.F64_abs(base.F64_mul(l2, U))
	av = base.B2i32(uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)))
	if uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)) {
		goto u
	}
	i = h
v:
	D = base.I64_reinterpret_f64(i)
	an = int64(uint64(D) >> 52)
	if an == 2047 {
		ac = i
		goto f
	}
	if uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)) {
		goto w
	}
	d = g
x:
	if base.B2i32(D == 0) == 0 {
		goto y
	}
	w = d
d:
	ax = Fn12586(m, w)
	a = m.M
	am = base.F64_copysign(base.F64_add(ax, float64(1.3862943611198906)), l1)
	l = T
z:
	*(*float64)(unsafe.Add(a, uint32(l0))) = am
	if base.F64_eq(l, l)&base.F64_eq(l2, l2) != 0 {
		goto A
	}
	b = base.F64_add(l2, l)
a:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = b
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aw
	goto r
i:
	au = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = au
	if base.F64_eq(l1, l1) != 0 {
		goto B
	}
	s = 6
	goto b
k:
	if base.F64_eq(P, float64(1)) != 0 {
		goto C
	}
	G = 2
D:
	s = G
	goto b
l:
	F = 4
	goto m
C:
	G = 3
	goto D
B:
	Q = float64(1)
	if base.F64_eq(base.F64_copysign(Q, l1), Q) != 0 {
		goto E
	}
	H = 0
F:
	s = H
	goto b
E:
	H = 5
	goto F
n:
	if base.F64_eq(l2, l2) != 0 {
		goto G
	}
	t = 6
	goto c
o:
	if base.F64_eq(R, float64(1)) != 0 {
		goto H
	}
	J = 2
I:
	t = J
	goto c
p:
	I = 4
	goto q
H:
	J = 3
	goto I
G:
	S = float64(1)
	if base.F64_eq(base.F64_copysign(S, l2), S) != 0 {
		goto J
	}
	K = 0
K:
	t = K
	goto c
J:
	K = 5
	goto K
t:
	ad = float64(1)
	Fn6000(m, c, base.F64_add(l2, ad), base.F64_neg(l1))
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Fn6000(m, c, base.F64_sub(ad, l2), l1)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(c)))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j = base.F64_sub(base.F64_mul(ae, ah), base.F64_mul(ag, af))
	k = base.F64_abs(j)
	aq = base.I64_reinterpret_f64(j)
	x = base.I32_wrap_i64(int64(uint64(aq)>>52)) & 2047
	if uint32(x) < 1049 {
		goto L
	}
	ay = Fn12586(m, k)
	a = m.M
	q = base.F64_add(ay, float64(0.6931471805599453))
e:
	if aq < 0 {
		goto M
	}
	al = q
N:
	am = al
	l = base.F64_sub(base.F64_mul(ae, ag), base.F64_mul(af, ah))
	goto z
f:
	w = ac
	goto d
u:
	i = g
	goto v
w:
	d = h
	goto x
y:
	ao = base.I64_reinterpret_f64(d)
	ap = int64(uint64(ao) >> 52)
	if ap == 2047 {
		w = d
		goto d
	}
	if !(base.I32_wrap_i64(ap)-base.I32_wrap_i64(an) < 65) {
		w = base.F64_add(g, h)
		goto d
	}
	if uint64(ao) < 6908521828386340864 {
		goto O
	}
	V = float64(1.90109156629516e-211)
	e = base.F64_mul(i, V)
	f = base.F64_mul(d, V)
	z = float64(5.260135901548374e+210)
g:
	X = base.F64_mul(f, f)
	Y = base.F64_mul(e, e)
	Z = float64(1.34217729e+08)
	aa = base.F64_mul(e, Z)
	o = base.F64_add(aa, base.F64_sub(e, aa))
	A = base.F64_sub(e, o)
	ab = base.F64_mul(f, Z)
	p = base.F64_add(ab, base.F64_sub(f, ab))
	B = base.F64_sub(f, p)
	ac = base.F64_mul(z, base.F64_sqrt(base.F64_add(X, base.F64_add(Y, base.F64_add(base.F64_add(base.F64_mul(A, A), base.F64_add(base.F64_mul(base.F64_add(o, o), A), base.F64_sub(base.F64_mul(o, o), Y))), base.F64_add(base.F64_mul(B, B), base.F64_add(base.F64_mul(base.F64_add(p, p), B), base.F64_sub(base.F64_mul(p, p), X))))))))
	goto f
O:
	if 2580562586483294207 < uint64(D) {
		e = i
		f = d
		z = float64(1)
		goto g
	}
	W = float64(5.260135901548374e+210)
	e = base.F64_mul(i, W)
	f = base.F64_mul(d, W)
	z = float64(1.90109156629516e-211)
	goto g
L:
	if !(uint32(x) < 1024) {
		ai = float64(1)
		az = Fn12586(m, base.F64_add(base.F64_add(k, k), base.F64_div(ai, base.F64_add(k, base.F64_sqrt(base.F64_add(base.F64_mul(j, j), ai))))))
		a = m.M
		q = az
		goto e
	}
	if uint32(x) < 997 {
		q = k
		goto e
	}
	aj = base.F64_mul(j, j)
	ak = float64(1)
	aA = Fn12588(m, base.F64_add(k, base.F64_div(aj, base.F64_add(base.F64_sqrt(base.F64_add(aj, ak)), ak))))
	a = m.M
	q = aA
	goto e
M:
	al = base.F64_neg(q)
	goto N
A:
	ar = base.I64_reinterpret_f64(l)
	y = base.I32_wrap_i64(int64(uint64(ar) >> 32))
	N = base.I32_wrap_i64(ar)
	if y+-1072693248|N == 0 {
		aB = Fn12557(m, l2)
		a = m.M
		b = aB
		goto a
	}
	O = int32(uint32(y)>>30) & 2
	E = base.I64_reinterpret_f64(l2)
	u = O | base.I32_wrap_i64(int64(uint64(E)>>63))
	n = base.I32_wrap_i64(int64(uint64(E)>>32)) & 2147483647
	if n|base.I32_wrap_i64(E) != 0 {
		goto P
	}
	switch u {
	default:
		C = l2
	case 2:
		goto Q
	case 3:
		goto R
	}
h:
	b = C
	goto a
S:
	aE = *(*float64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[77])))
	C = aE
	goto h
T:
	if n == 2146435072 {
		goto U
	}
	if uint32(n) <= uint32(v+67108864) {
		goto V
	}
U:
	b = base.F64_copysign(float64(1.5707963267948966), l2)
	goto a
R:
	b = float64(-3.141592653589793)
	goto a
Q:
	b = float64(3.141592653589793)
	goto a
P:
	v = y & 2147483647
	if v|N == 0 {
		b = base.F64_copysign(float64(1.5707963267948966), l2)
		goto a
	}
	if v != 2146435072 {
		goto T
	}
	if n != 2146435072 {
		goto S
	}
	aC = *(*float64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[78])))
	b = aC
	goto a
V:
	if O == 0 {
		goto W
	}
	if uint32(n+67108864) < uint32(v) {
		r = float64(0)
		goto X
	}
W:
	aD = Fn12557(m, base.F64_abs(base.F64_div(l2, l)))
	a = m.M
	r = aD
X:
	switch u {
	default:
		C = r
		goto h
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
	}
	b = base.F64_add(base.F64_add(r, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
Z:
	b = base.F64_sub(float64(3.141592653589793), base.F64_add(r, float64(-1.2246467991473532e-16)))
	goto a
Y:
	b = base.F64_neg(r)
	goto a
}
func Fn6319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+72)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+68)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+64)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+60)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+56)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+52)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	b = 0
a:
	return b
}
func Fn6327(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, J, e, j, K, o, L, N, O, P, Q, p, q, R, S, T int32
	var f, r, k, b, s, t, u, U, v, V, W, l, w, x, y, z int32
	var A, g, n, B, C, c, X, h, D, E, F, G, H, I, d int32
	i = l0 + 24
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+52)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	L = *(*int32)(unsafe.Add(a, uint32(e+20)))
	N = Fn6333(m, K, o, i, o+12, L)
	a = m.M
	p = N
i:
	q = 0
	if p < q {
		d = q
		goto a
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if R != 0 {
		goto j
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, T, 16896892)
	a = m.M
	return S
a:
	return d
h:
	O = *(*int32)(unsafe.Add(a, uint32(e+52)))
	P = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Q = Fn6333(m, O, j, i, j+16, P)
	a = m.M
	p = Q
	goto i
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = l0 + 16
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 1
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b
	u = l0 + 32
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	v = U + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	l = *(*int32)(unsafe.Add(a, uint32(W+v<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	if f == 0 {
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
	Fn2144(m, f)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if g == 0 {
		d = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
n:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
o:
	c = Fn2574(m, g, n)
	a = m.M
	if c == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h = Fn862(m, X, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	if h == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		d = b
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		d = b
		goto a
	}
	Fn2144(m, h)
	a = m.M
	return b
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	d = 0
	goto a
}
func Fn6354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bn, h, bo, C, o, ag, D, ah, f, bp, E, bq, v, br, ai, aj int32
	var bs, bt, bu, bv, bw, F, bx, ak, p, G, al, by, b, l, bz, bA int32
	var bB, H, bC, bD, bE, I, am, bF, bG, bH, J, bI, bJ, bK, K, L int32
	var an, N, bL, ao, bM, O, ap, aq, ar, as, at, P, q, au, Q, av int32
	var aw, ax, ay, az, R, r, aA, S, aB, aC, aD, aE, aF, T, s, aG int32
	var U, aH, aI, aJ, aK, aL, V, t, aM, d, W, aN, aO, aP, bN, e int32
	var w, aQ, bO, bP, bQ, aR, bR, u, bS, aS, X, x, bT, aT, bU, aU int32
	var Y, y, bV, aV, z, bW, aW, i, Z, aX, A, B, bX, bY, aY, j int32
	var aZ, a0, a1, a2, aa, a3, bZ, a4, b0, g, a5, a6, ab, ac, a7, a8 int32
	var b1, b2, c, a9, n, ba, bb, bc, bd, b3, b4, be, b5, bf, ad, b6 int32
	var b7, ae, bg, bh, af, bi, bj, bk, bl, bm, k int32
	_ = bv
	bn = m.G0
	h = bn - 32
	m.G0 = h
	if l4 == 0 {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	C = bo + l3
k:
	o = 0
	ag = Fn4244(m, l2, l3, o, l4, 20458460, 1, 2, o, o, h+24)
	a = m.M
	if ag == o {
		k = o
		goto c
	}
	D = ag
	ah = C
z:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	if ah == 1 {
		E = 20198636
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = bp
A:
	bq = m.G0
	v = bq - 16
	m.G0 = v
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if br&2 != 0 {
		goto B
	}
	aj = 16917258
C:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = Fn4103(m, bu, aj, v)
	a = m.M
	F = bt
D:
	m.G0 = v + 16
	bx = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bx+84)))
	if ak&268435456 == 0 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	G = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if G&32 == 0 {
		goto F
	}
	if G&64 != 0 {
		goto G
	}
	al = 28
H:
	b = f + al
I:
	l = int32(uint32(G)>>2) & 7
	if p < 3 {
		goto J
	}
	switch l + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	H = bB
l:
	if H != 123 {
		goto h
	}
	switch l + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = bE
m:
	am = 1
	if I == 125 {
		d = am
		goto a
	}
	switch l + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	J = bH
n:
	if J != 42 {
		goto h
	}
	switch l + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	K = bK
o:
	if K == 125 {
		d = am
		goto a
	}
h:
	switch l + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	S = b
	aB = p
	aC = 1
U:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	switch aE + -123 {
	case 0:
		s = aD
		goto d
	default:
	case 2:
		goto V
	}
	if aC == 0 {
		s = aD
		goto d
	}
	aF = aE + -42
	if 50 <= uint32(aF) {
		s = 1
		goto d
	}
	T = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aF))%64)))&T != 0 {
		d = T
		goto a
	}
	s = T
d:
	aG = aB + -1
	if aG != 0 {
		S = S + 4
		aB = aG
		aC = s
		goto U
	}
	d = 0
a:
	W = d
p:
	if E != 20198636 {
		goto W
	}
	if W == 0 {
		goto X
	}
W:
	aN = *(*int32)(unsafe.Add(a, uint32(F+40)))
	aO = *(*int32)(unsafe.Add(a, uint32(F+8)))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	bN = m.G0
	e = bN - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if aO == aP {
		goto Y
	}
	if aN != 0 {
		goto Z
	}
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if aQ == 0 {
		goto aa
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if bO != 0 {
		i = 0
		goto b
	}
aa:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, w, bQ, 16920368)
	a = m.M
	i = bP
b:
	m.G0 = e + 16
	k = i
c:
	m.G0 = h + 32
	return k
y:
	if l2 == 0 {
		C = l3
		goto k
	}
	if 2 <= uint32(l3+-1) {
		C = l3
		goto k
	}
	D = l2
	ah = l3
	goto z
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	F = bw
	goto D
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ai != 0 {
		goto ab
	}
	aj = 16923433
	goto C
E:
	L = 1
	if ak&134217728 == 0 {
		d = L
		goto a
	}
	an = f + 16
	N = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if N < 3 {
		goto ac
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bL != 123 {
		goto i
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	if ao == 125 {
		d = L
		goto a
	}
	if ao != 42 {
		goto i
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f+18))))
	if bM == 125 {
		d = L
		goto a
	}
i:
	O = an
	ap = 1
	aq = N
ad:
	ar = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch as + -123 {
	case 0:
		q = ar
		goto e
	default:
	case 2:
		goto ae
	}
	if ap == 0 {
		q = ar
		goto e
	}
	at = as + -42
	if 50 <= uint32(at&255) {
		q = 1
		goto e
	}
	P = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(at)&255)%64)))&P != 0 {
		d = P
		goto a
	}
	q = P
e:
	au = aq + -1
	if au != 0 {
		O = O + 1
		ap = q
		aq = au
		goto ad
	}
	d = 0
	goto a
F:
	by = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b = by
	goto I
G:
	al = 20
	goto H
J:
	if 1 <= p {
		goto h
	}
	W = 0
	goto p
L:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	H = bA
	goto l
K:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	H = bz
	goto l
N:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	I = bD
	goto m
M:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	I = bC
	goto m
P:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	J = bG
	goto n
O:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	J = bF
	goto n
R:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	K = bJ
	goto o
Q:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	K = bI
	goto o
ac:
	if 1 <= N {
		goto i
	}
	W = 0
	goto p
ae:
	q = 1
	goto e
T:
	U = b
	aH = p
	aI = 1
af:
	aJ = 0
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	switch aK + -123 {
	case 0:
		t = aJ
		goto f
	default:
	case 2:
		goto ag
	}
	if aI == 0 {
		t = aJ
		goto f
	}
	aL = aK + -42
	if 50 <= uint32(aL&65535) {
		t = 1
		goto f
	}
	V = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aL)&65535)%64)))&V != 0 {
		d = V
		goto a
	}
	t = V
f:
	aM = aH + -1
	if aM != 0 {
		U = U + 2
		aH = aM
		aI = t
		goto af
	}
	d = 0
	goto a
S:
	Q = b
	av = p
	aw = l
ah:
	ax = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch ay + -123 {
	case 0:
		r = ax
		goto g
	default:
	case 2:
		goto ai
	}
	if aw == 0 {
		r = ax
		goto g
	}
	az = ay + -42
	if 50 <= uint32(az&255) {
		r = 1
		goto g
	}
	R = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(az)&255)%64)))&R != 0 {
		d = R
		goto a
	}
	r = R
g:
	aA = av + -1
	if aA != 0 {
		Q = Q + 1
		av = aA
		aw = r
		goto ah
	}
	d = 0
	goto a
ai:
	r = 1
	goto g
V:
	s = 1
	goto d
ag:
	t = 1
	goto f
X:
	Z = 0
	aX = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	if B == aX {
		goto aj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32]))) = bY + -1
	Fn2197(m, B)
	a = m.M
	j = B
ak:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = j + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = aa
	a3 = j + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | bZ&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(j+8))) = Z
	a4 = aZ + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = aa
	g = j
al:
	if g == 0 {
		k = Z
		goto c
	}
	a5 = l0 + 20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 0 {
		goto j
	}
	ab = a6
	ac = 0
	a7 = -1
am:
	a8 = a7 + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if b1 <= a8 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b2+ac)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
an:
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ba + 1
ao:
	bb = Fn2162(m, n, f, 2)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto q
	}
	Fn2144(m, n)
	a = m.M
q:
	if bb == 0 {
		goto r
	}
	if bb < 0 {
		goto ap
	}
	if c == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+84)))
	if b4&33554432 == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bf = g + 8
	ad = *(*int32)(unsafe.Add(a, uint32(bf)))
	if b5 <= ad {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b6+ad<<2))) = c
	ae = 0
t:
	if -1 < ae {
		goto r
	}
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	af = 0
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		k = af
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		k = af
		goto c
	}
	Fn2144(m, g)
	a = m.M
	k = af
	goto c
Z:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aO | aR
	bR = Fn2179(m, w, e+12, aN, e+8)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < bR {
		goto as
	}
	if u&1 != 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto v
	}
	Fn2144(m, u)
	a = m.M
v:
	X = 0
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x&1 != 0 {
		i = X
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		i = X
		goto b
	}
	Fn2144(m, x)
	a = m.M
	i = X
	goto b
as:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	aU = -2
	Y = Fn875(m, w, bU&aU, u&aU, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&1 != 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto w
	}
	Fn2144(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z&1 != 0 {
		i = Y
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		i = Y
		goto b
	}
	Fn2144(m, z)
	a = m.M
	i = Y
	goto b
at:
	g = aX
	goto al
aj:
	aY = Fn4220(m, 20187664)
	a = m.M
	if aY == 0 {
		goto at
	}
	j = aY
	goto ak
j:
	k = g
	goto c
r:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto x
	}
	Fn2144(m, c)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bm != 0 {
		ab = bm
		ac = ac + 4
		a7 = a8
		goto am
	}
	goto j
s:
	Fn4147(m, 16960581, 569)
	a = m.M
	ae = -1
	goto t
ar:
	b7 = Fn1566(m, g, c)
	a = m.M
	ae = b7
	goto t
}
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, e, L, N, O, l, n, P, g, o, Q, R, h, S, b, p int32
	var q, f, r, s, T, t, u, v, w, x, y, z, k, U, c, j int32
	var V, W, X, d, A, B, Y, C, D, E, F, G, H, Z, aa, I int32
	var J, i int32
	K = m.G0
	e = K - 32
	m.G0 = e
	if l4 != 0 {
		l = l4
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	N = *(*int32)(unsafe.Add(a, uint32(L+20)))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = O
i:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	n = e + 16
	P = m.G0
	g = P - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	o = g + 12
	Fn2994(m, o)
	a = m.M
	Q = Fn3065(m, o, 16939009, n)
	a = m.M
	if -1 < Q {
		goto j
	}
	Fn2998(m, g+12)
	a = m.M
	h = 0
k:
	m.G0 = g + 48
	if h == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn862(m, S, h)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	if b == 0 {
		goto a
	}
	f = Fn1648(m, l1)
	a = m.M
	if f != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		i = b
		goto b
	}
a:
	m.G0 = e + 32
	return
j:
	R = Fn3011(m, g+12)
	a = m.M
	h = R
	goto k
b:
	Fn2144(m, i)
	a = m.M
	goto a
l:
	T = Fn2170(m, b, 16934727, f)
	a = m.M
	if T != -1 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w == 0 {
		i = f
		goto b
	}
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	z = 17029454
	k = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	j = Fn4648(m, z, k)
	a = m.M
	if j < k {
		d = k
		goto c
	}
	if j != 0 {
		goto n
	}
	d = 20198636
c:
	m.G0 = c + 16
	if d != 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		i = b
		goto b
	}
	goto a
o:
	Y = Fn2170(m, b, 16879451, d)
	a = m.M
	if Y != -1 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F == 0 {
		i = d
		goto b
	}
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	if j == 1 {
		W = Fn4649(m, c+8, c+4)
		a = m.M
		d = W
		goto c
	}
	X = Fn4650(m, c+8, c+4, 0, j)
	a = m.M
	d = X
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, aa, Z, b)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto a
	}
	i = b
	goto b
}
func Fn6480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var au, s, t, b, av, aw, Q, ax, ay, e, u, az, aA, v, R, o int32
	var aB, aC, S, aD, aE, f, w, aF, aG, x, T, p, aH, aI, U, aJ int32
	var aK, g, y, aL, aM, z, V, q, aN, aO, W, aP, aQ, h, A, aR int32
	var aS, B, X, c, C, Y, Z, aT, i, aU, aV, aa, aW, aX, j, D int32
	var aY, aZ, E, ab, F, G, ac, ad, H, I, a0, J, ae, af, K, ag int32
	var a1, ah, k, a2, a3, ai, a4, a5, l, L, a6, a7, N, aj, ak, al int32
	var am, r, a8, a9, an, ba, bb, n, O, bc, bd, P, ao, ap, aq, be int32
	var ar, as, at, d int32
	if !(1 <= l3) {
		return 0
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = l3
	t = au
t:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 128 < uint32(b) {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(av) < uint32(b) {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aw-Q {
		e = Q
		goto f
	}
v:
	ax = Fn2996(m, l4, 1, b)
	a = m.M
	if 0 <= ax {
		goto w
	}
	R = -1
x:
	if R < 0 {
		goto b
	}
d:
	ap = 1
	aq = -1
y:
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = be + ap
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	as = 0
	at = s + aq
	if as < at {
		s = at
		t = ar
		goto t
	}
	d = as
a:
	return d
e:
	ap = 2
	aq = -2
	goto y
b:
	d = -4
	goto a
u:
	if 63 < uint32((b+96)&255) {
		goto z
	}
	if b != 160 {
		goto A
	}
	o = 63728
	aB = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aB) < uint32(o) {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	S = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aC-S {
		f = S
		goto g
	}
B:
	aD = Fn2996(m, l4, 1, o)
	a = m.M
	if 0 <= aD {
		goto C
	}
	T = -1
D:
	if 0 <= T {
		goto d
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	az = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch az + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u+e<<2))) = b
	v = e
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = v + 1
	R = 0
	goto x
w:
	ay = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = ay
	goto f
F:
	*(*uint16)(unsafe.Add(a, uint32(u+e<<1))) = uint16(b)
	v = e
	goto h
E:
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(b)
	aA = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	v = aA
	goto h
z:
	if uint32(b) < 253 {
		goto G
	}
	q = b + 63476
	aN = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aN) < uint32(q) {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aO-W {
		h = W
		goto i
	}
H:
	aP = Fn2996(m, l4, 1, q)
	a = m.M
	if 0 <= aP {
		goto I
	}
	X = -1
J:
	if 0 <= X {
		goto d
	}
	goto b
A:
	p = b + 65216
	aH = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aH) < uint32(p) {
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aI-U {
		g = U
		goto j
	}
K:
	aJ = Fn2996(m, l4, 1, p)
	a = m.M
	if 0 <= aJ {
		goto L
	}
	V = -1
M:
	if 0 <= V {
		goto d
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aF + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(w+f<<2))) = o
	x = f
k:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = x + 1
	T = 0
	goto D
C:
	aE = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	f = aE
	goto g
O:
	*(*uint16)(unsafe.Add(a, uint32(w+f<<1))) = uint16(o)
	x = f
	goto k
N:
	*(*uint8)(unsafe.Add(a, uint32(w+f))) = uint8(o)
	aG = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	x = aG
	goto k
j:
	y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aL + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(y+g<<2))) = p
	z = g
l:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = z + 1
	V = 0
	goto M
L:
	aK = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = aK
	goto j
Q:
	*(*uint16)(unsafe.Add(a, uint32(y+g<<1))) = uint16(p)
	z = g
	goto l
P:
	*(*uint8)(unsafe.Add(a, uint32(y+g))) = uint8(p)
	aM = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	z = aM
	goto l
G:
	if s != 1 {
		goto R
	}
	return -2
i:
	A = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aR + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(A+h<<2))) = q
	B = h
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = B + 1
	X = 0
	goto J
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = aQ
	goto i
T:
	*(*uint16)(unsafe.Add(a, uint32(A+h<<1))) = uint16(q)
	B = h
	goto m
S:
	*(*uint8)(unsafe.Add(a, uint32(A+h))) = uint8(q)
	aS = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	B = aS
	goto m
R:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	C = b << 3
	Y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	if Y == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[80]))))
	if uint32(c) < uint32(Z) {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[81]))))
	if uint32(aT) < uint32(c) {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(Y+(c-Z)<<1))))
	if i == 65534 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aU) < uint32(i) {
		goto U
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aV-aa {
		j = aa
		goto n
	}
U:
	aW = Fn2996(m, l4, 1, i)
	a = m.M
	if 0 <= aW {
		goto V
	}
	ab = -1
W:
	if ab < 0 {
		goto b
	}
	goto e
c:
	if uint32(b) < 160 {
		goto X
	}
	if 10 < uint32((b+32)&255) {
		goto Y
	}
X:
	F = 1
	if uint32(c) < 64 {
		d = F
		goto a
	}
	if uint32(c+-253) < 3 {
		d = F
		goto a
	}
	if c == 127 {
		d = F
		goto a
	}
	G = 1
	if uint32(b) < 224 {
		goto Z
	}
	ac = 63
aa:
	if base.I32_extend8_s(c) < 0 {
		goto ab
	}
	ad = -64
ac:
	H = ad + c
	I = 255
	a0 = base.B2i32(93 < uint32(H&I))
	J = ((ac+b)<<1 | a0 + 33) & I << 3
	ae = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	if ae == 0 {
		d = G
		goto a
	}
	if 93 < uint32(H&I) {
		goto ad
	}
	af = 33
ae:
	K = (af + H) & 255
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[83]))))
	if uint32(K) < uint32(ag) {
		d = G
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[84]))))
	if uint32(a1) < uint32(K) {
		d = G
		goto a
	}
	ah = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(ae+(K-ag)<<(uint(ah)%32)))))
	if k == 65534 {
		d = ah
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a2) < uint32(k) {
		goto af
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ai = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a3-ai {
		l = ai
		goto o
	}
af:
	a4 = Fn2996(m, l4, 1, k)
	a = m.M
	if 0 <= a4 {
		goto ag
	}
	aj = -1
ah:
	if 0 <= aj {
		goto e
	}
	goto b
n:
	D = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aY + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+j<<2))) = i
	E = j
p:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = E + 1
	ab = 0
	goto W
V:
	aX = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = aX
	goto n
aj:
	*(*uint16)(unsafe.Add(a, uint32(D+j<<1))) = uint16(i)
	E = j
	goto p
ai:
	*(*uint8)(unsafe.Add(a, uint32(D+j))) = uint8(i)
	aZ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	E = aZ
	goto p
Y:
	ak = 1
	if 9 < uint32((b+16)&255) {
		d = ak
		goto a
	}
	al = base.I32_extend8_s(c)
	if al < -3 {
		goto ak
	}
	if 62 < uint32((c+-64)&255) {
		d = ak
		goto a
	}
ak:
	if al < 0 {
		goto al
	}
	am = -64
am:
	r = b*188 + c + am + 12224
	a8 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a8) < uint32(r) {
		goto an
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	an = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a9-an {
		n = an
		goto q
	}
an:
	ba = Fn2996(m, l4, 1, r)
	a = m.M
	if 0 <= ba {
		goto ao
	}
	ao = -1
ap:
	if 0 <= ao {
		goto e
	}
	goto b
Z:
	ac = 127
	goto aa
ab:
	ad = -65
	goto ac
ad:
	af = -61
	goto ae
o:
	L = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch a6 + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(L+l<<2))) = k
	N = l
r:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = N + 1
	aj = 0
	goto ah
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	l = a5
	goto o
ar:
	*(*uint16)(unsafe.Add(a, uint32(L+l<<1))) = uint16(k)
	N = l
	goto r
aq:
	*(*uint8)(unsafe.Add(a, uint32(L+l))) = uint8(k)
	a7 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	N = a7
	goto r
al:
	am = -65
	goto am
q:
	O = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bc + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(O+n<<2))) = r
	P = n
s:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = P + 1
	ao = 0
	goto ap
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bb
	goto q
at:
	*(*uint16)(unsafe.Add(a, uint32(O+n<<1))) = uint16(r)
	P = n
	goto s
as:
	*(*uint8)(unsafe.Add(a, uint32(O+n))) = uint8(r)
	bd = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	P = bd
	goto s
}
func Fn6499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var o, f, g, I, J, K, b, L, h, i, p, q, r, s, N, O int32
	var P, t, Q, R, u, v, w, S, T, j, x, k, y, U, e, d int32
	var z, A, B, V, C, D, l, W, X, E, F, Y, G, H, Z, n int32
	var aa, c int32
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= o {
		goto b
	}
	f = l7
	g = o
f:
	switch l2 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3+g<<2)))
	b = K
c:
	if 127 < uint32(b) {
		goto i
	}
	if 1 <= f {
		goto j
	}
	return -1
a:
	return c
b:
	c = 0
	goto a
h:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l3+g<<1))))
	b = J
	goto c
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g))))
	b = I
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aa + H
	if n < l5 {
		f = f + G
		g = n
		goto f
	}
	goto b
i:
	h = 1
	if 65535 < uint32(b) {
		c = h
		goto a
	}
	if 2 <= f {
		goto k
	}
	return -1
j:
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(b)
	G = -1
	H = 1
	goto d
k:
	i = b + -44032
	if 11171 < uint32(i) {
		goto l
	}
	p = 65535
	q = i & p
	r = 28
	s = base.I32_div_u_s(q, r)
	N = int32(*(*uint8)(unsafe.Add(a, uint32((i-s*r)&p)+uint32(_consts[85]))))
	O = base.I32_rem_u_s(s, int32(21))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[86]))))
	t = P << 5
	Q = base.I32_div_u_s(q, int32(588))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[87]))))
	v = int32(uint32(t|R<<10)>>8) | -128
	w = N | t
m:
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(v)
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(w)
n:
	G = -2
	H = 2
	goto d
o:
	j = int32(uint32(b)>>5) & 134217720
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if x == 0 {
		c = h
		goto a
	}
	k = b & 255
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[89]))))
	if uint32(k) < uint32(y) {
		c = h
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))))
	if uint32(U) < uint32(k) {
		c = h
		goto a
	}
	e = 1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(x+(k-y)<<(uint(e)%32)))))
	if d == 65535 {
		c = e
		goto a
	}
	if uint32((d+-8448)&65535) < 3072 {
		goto p
	}
	if 13311 < uint32((d+-18944)&65535) {
		c = e
		goto a
	}
	z = d & 255
	if 32 < uint32(z) {
		B = z
		goto e
	}
	c = e
	goto a
l:
	if 50 < uint32(b+-12593) {
		goto o
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[91]))))
	v = int32(uint32(u) >> 8)
	w = u
	goto m
e:
	if 126 < uint32(B) {
		c = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	if uint32(d) < 18944 {
		goto q
	}
	C = 374
r:
	D = C + int32(uint32(d)>>8)
	l = 1
	W = int32(uint32(D) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	E = d + (0-D&l)&94 + 223
	if uint32(E&254) < 78 {
		goto s
	}
	F = 67
t:
	Y = F + E
	*(*uint8)(unsafe.Add(a, uint32(X+l))) = uint8(Y)
	goto n
p:
	A = d & 255
	if uint32(A) < 33 {
		c = e
		goto a
	}
	B = A
	goto e
q:
	C = 401
	goto r
s:
	F = 49
	goto t
}
func Fn6588(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = -1
	if uint32(l0) < 13312 {
		b = c
		goto b
	}
	if uint32(l0) <= 19903 {
		goto c
	}
	if uint32(l0) < 19968 {
		b = c
		goto b
	}
	if 40960 <= uint32(l0) {
		goto d
	}
	a = 18543388
a:
	d = *(*int32)(unsafe.Add(e, uint32(a+8)))
	b = d
b:
	return b
c:
	a = 18543376
	goto a
d:
	if uint32(l0) < 44032 {
		b = c
		goto b
	}
	if !(55204 <= uint32(l0)) {
		a = 18543400
		goto a
	}
	if uint32(l0) < 63744 {
		b = c
		goto b
	}
	if !(64110 <= uint32(l0)) {
		a = 18543412
		goto a
	}
	if uint32(l0) < 64112 {
		b = c
		goto b
	}
	if !(64218 <= uint32(l0)) {
		a = 18543424
		goto a
	}
	if uint32(l0) < 78944 {
		b = c
		goto b
	}
	if !(82939 <= uint32(l0)) {
		a = 18543436
		goto a
	}
	if uint32(l0) < 94208 {
		b = c
		goto b
	}
	if !(100352 <= uint32(l0)) {
		a = 18543448
		goto a
	}
	if uint32(l0) < 101120 {
		b = c
		goto b
	}
	if !(101590 <= uint32(l0)) {
		a = 18543460
		goto a
	}
	if uint32(l0) < 101631 {
		b = c
		goto b
	}
	if l0 == 101631 {
		a = 18543472
		goto a
	}
	if !(101663 <= uint32(l0)) {
		a = 18543484
		goto a
	}
	if uint32(l0) < 110960 {
		b = c
		goto b
	}
	if !(111356 <= uint32(l0)) {
		a = 18543496
		goto a
	}
	if uint32(l0) < 131072 {
		b = c
		goto b
	}
	if !(173792 <= uint32(l0)) {
		a = 18543508
		goto a
	}
	if uint32(l0) < 173824 {
		b = c
		goto b
	}
	if !(177984 <= uint32(l0)) {
		a = 18543520
		goto a
	}
	if !(178206 <= uint32(l0)) {
		a = 18543532
		goto a
	}
	if uint32(l0) < 178208 {
		b = c
		goto b
	}
	if !(183982 <= uint32(l0)) {
		a = 18543544
		goto a
	}
	if uint32(l0) < 183984 {
		b = c
		goto b
	}
	if !(191457 <= uint32(l0)) {
		a = 18543556
		goto a
	}
	if uint32(l0) < 191472 {
		b = c
		goto b
	}
	if !(192094 <= uint32(l0)) {
		a = 18543568
		goto a
	}
	if uint32(l0) < 194560 {
		b = c
		goto b
	}
	if !(195102 <= uint32(l0)) {
		a = 18543580
		goto a
	}
	if uint32(l0) < 196608 {
		b = c
		goto b
	}
	if !(201547 <= uint32(l0)) {
		a = 18543592
		goto a
	}
	if uint32(l0) < 201552 {
		b = c
		goto b
	}
	if !(205744 <= uint32(l0)) {
		a = 18543604
		goto a
	}
	if 210041 < uint32(l0) {
		b = c
		goto b
	}
	a = 18543616
	goto a
}
func Fn6979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aM, c, u, aN, o, C, R, S, T, D, E, U, V, W, F, X int32
	var aO, Y, G, H, Z, aP, aa, aQ, ab, l, v, I, ac, aR, w, aS int32
	var aT, aU, aV, aW, aX, J, x, p, ad, ae, K, af, ag, ah, ai, d int32
	var q, aj, ak, f, al, am, aY, y, aZ, a0, a1, an, a2, a3, L, ao int32
	var a4, z, a5, a6, a7, a8, a9, ba, N, A, r, ap, aq, O, ar, as int32
	var at, au, e, av, aw, bb, ax, ay, az, aA, bc, bd, be, bf, bg, b int32
	var i, aB, s, g, aC, aD, bh, bi, P, bj, bk, bl, t, n, aE, B float64
	var h, aF, aG, bm, bn, Q, bo, bp float64
	var j, aH, aI, aJ, k, aK, aL int64
	_ = bg
	aM = m.G0
	c = aM - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if aN&1 == 0 {
		goto p
	}
	o = Fn532(m, l2, l3)
	a = m.M
	if o != 0 {
		goto q
	}
	b = 0
a:
	m.G0 = c + 32
	return b
p:
	if u == 20182860 {
		goto r
	}
	T = 20182860
	D = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if D != 0 {
		goto s
	}
	E = u
t:
	if E != T {
		goto u
	}
	H = 1
h:
	if H == 0 {
		goto v
	}
r:
	i = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(i, float64(-1)) != 0 {
		goto i
	}
	Z = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if aa == Z {
		ab = Z
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aQ
w:
	if ab == 0 {
		goto i
	}
	b = 0
	goto a
q:
	C = Fn531(m, l1, o)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		b = C
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		b = C
		goto a
	}
	Fn2144(m, o)
	a = m.M
	b = C
	goto a
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	bg = Fn4103(m, bf, 16859164, c+16)
	a = m.M
	b = be
	goto a
e:
	H = G
	goto h
s:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if W < 1 {
		G = V
		goto e
	}
	F = D + 16
	X = W
x:
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if aO == T {
		goto y
	}
	Y = X + -1
	if Y == 0 {
		G = V
		goto e
	}
	F = F + 4
	X = Y
	goto x
z:
	G = 0
	goto e
u:
	U = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if U != 0 {
		E = U
		goto t
	}
	goto z
y:
	H = 1
	goto h
i:
	l = 0
	v = c + 8
	j = base.I64_reinterpret_f64(i)
	I = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	ac = I + -1023
	if uint32(I) < 1075 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(v))) = i
	if j&4503599627370495 == 0 {
		goto B
	}
	if ac == 1024 {
		aB = i
		goto j
	}
B:
	s = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
f:
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aR = m.G0
	w = aR - 16
	m.G0 = w
	aC = base.F64_abs(g)
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aS = Fn1648(m, base.I32_trunc_sat_f64_s(g))
	a = m.M
	d = aS
b:
	m.G0 = w + 16
	if d == 0 {
		b = l
		goto a
	}
	q = Fn532(m, d, l3)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	if q == 0 {
		b = l
		goto a
	}
	f = Fn531(m, l1, q)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto l
	}
	Fn2144(m, q)
	a = m.M
l:
	if f == 0 {
		b = l
		goto a
	}
	if base.F64_ne(s, float64(0)) != 0 {
		goto D
	}
	b = f
	goto a
j:
	s = aB
	goto f
A:
	if !(1022 < uint32(I)) {
		*(*int64)(unsafe.Add(a, uint32(v))) = j & int64(-9223372036854775807-1)
		s = i
		goto f
	}
	aH = base.I64_extend_i32_u(ac)
	if j<<(uint(aH)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(v))) = i
		s = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
		goto f
	}
	aI = int64(-4503599627370496) >> (uint(aH) % 64) & j
	*(*int64)(unsafe.Add(a, uint32(v))) = aI
	aB = base.F64_sub(i, base.F64_reinterpret_i64(aI))
	goto j
C:
	if base.F64_ne(aC, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		aT = 0
		aU = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, aU, 16870035)
		a = m.M
		d = aT
		goto b
	}
	if base.F64_eq(g, g) == 0 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aW, 16870076)
		a = m.M
		d = aV
		goto b
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto E
	}
	aD = g
F:
	bh = Fn12581(m, aD, w+12)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	J = aX + -1
	x = base.I32_div_s(J, int32(30))
	p = Fn1646(m, x+1)
	a = m.M
	if p != 0 {
		goto G
	}
	d = 0
	goto b
E:
	aD = base.F64_neg(g)
	goto F
G:
	if J < -29 {
		goto H
	}
	ad = 2
	bi = Fn12583(m, bh, J-x*30+1)
	a = m.M
	P = bi
	ae = x + ad
	K = x<<(uint(ad)%32) + p + 12
I:
	af = base.I32_trunc_sat_f64_u(P)
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	bj = Fn12583(m, base.F64_sub(P, base.F64_convert_i32_u(af)), 30)
	a = m.M
	ag = ae + -1
	if 1 < ag {
		P = bj
		ae = ag
		K = K + -4
		goto I
	}
H:
	if base.F64_lt(g, float64(0)) == 0 {
		d = p
		goto b
	}
	ah = p + 8
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 2 - ai&3 | ai&-8
	d = p
	goto b
D:
	aY = m.G0
	y = aY - 16
	m.G0 = y
	if l3 != 0 {
		goto J
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	t = float64(-1)
d:
	m.G0 = y + 16
	n = base.F64_mul(s, t)
	k = base.I64_reinterpret_f64(n)
	L = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	ao = L + -1023
	if uint32(L) < 1075 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = n
	if k&4503599627370495 == 0 {
		goto L
	}
	if ao == 1024 {
		aE = n
		goto m
	}
L:
	B = base.F64_reinterpret_i64(k & int64(-9223372036854775807-1))
g:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	a4 = m.G0
	z = a4 - 16
	m.G0 = z
	aF = base.F64_abs(h)
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto M
	}
	a5 = Fn1648(m, base.I32_trunc_sat_f64_s(h))
	a = m.M
	e = a5
c:
	m.G0 = z + 16
	if e != 0 {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		b = l
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		b = l
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = l
	goto a
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&1 == 0 {
		a1 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, a1, 16951298)
		a = m.M
		t = float64(-1)
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if !(15 < uint32(an)) {
		a2 = *(*int32)(unsafe.Add(a, uint32(l3+12)))
		t = base.F64_convert_i32_s(a2 * (1 - an&3))
		goto d
	}
	bk = Fn1695(m, l3, y+8)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if !(aJ < 1025) {
		a3 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, a3, 16802109)
		a = m.M
		t = float64(-1)
		goto d
	}
	bl = Fn12583(m, bk, base.I32_wrap_i64(aJ))
	a = m.M
	t = bl
	goto d
m:
	B = aE
	goto g
K:
	if !(1022 < uint32(L)) {
		*(*int64)(unsafe.Add(a, uint32(c))) = k & int64(-9223372036854775807-1)
		B = n
		goto g
	}
	aK = base.I64_extend_i32_u(ao)
	if k<<(uint(aK)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(c))) = n
		B = base.F64_reinterpret_i64(k & int64(-9223372036854775807-1))
		goto g
	}
	aL = int64(-4503599627370496) >> (uint(aK) % 64) & k
	*(*int64)(unsafe.Add(a, uint32(c))) = aL
	aE = base.F64_sub(n, base.F64_reinterpret_i64(aL))
	goto m
N:
	bb = Fn531(m, f, e)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	bp = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(B, bp)
	b = bb
	goto a
M:
	if base.F64_ne(aF, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		a6 = 0
		a7 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, a7, 16870035)
		a = m.M
		e = a6
		goto c
	}
	if base.F64_eq(h, h) == 0 {
		a8 = 0
		a9 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, a9, 16870076)
		a = m.M
		e = a8
		goto c
	}
	if base.F64_lt(h, float64(0)) != 0 {
		goto O
	}
	aG = h
P:
	bm = Fn12581(m, aG, z+12)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)+12))
	N = ba + -1
	A = base.I32_div_s(N, int32(30))
	r = Fn1646(m, A+1)
	a = m.M
	if r != 0 {
		goto Q
	}
	e = 0
	goto c
O:
	aG = base.F64_neg(h)
	goto P
Q:
	if N < -29 {
		goto R
	}
	ap = 2
	bn = Fn12583(m, bm, N-A*30+1)
	a = m.M
	Q = bn
	aq = A + ap
	O = A<<(uint(ap)%32) + r + 12
S:
	ar = base.I32_trunc_sat_f64_u(Q)
	*(*int32)(unsafe.Add(a, uint32(O))) = ar
	bo = Fn12583(m, base.F64_sub(Q, base.F64_convert_i32_u(ar)), 30)
	a = m.M
	as = aq + -1
	if 1 < as {
		Q = bo
		aq = as
		O = O + -4
		goto S
	}
R:
	if base.F64_lt(h, float64(0)) == 0 {
		e = r
		goto c
	}
	at = r + 8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 2 - au&3 | au&-8
	e = r
	goto c
}
func Fn6983(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, ak, l, A, B, C, al, b, D, E, am, t, an, u, F, G int32
	var ao, ap, H, I, v, J, K, L, N, O, i, aq, P, Q, w, j int32
	var x, ar, f, as, d, R, S, at, g, e, T, U, V, W, au, n int32
	var o, X, av, y, aw, Y, Z, aa, ab, p, k, q, ac, ad, r, s int32
	var ae, af, ag, ah, c, ai, aj, h int32
	z = 0
	ak = m.G0
	l = ak - 16
	m.G0 = l
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	if A != 0 {
		goto n
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = l + 16
	return h
n:
	B = l + 12
	C = 0
	al = m.G0
	b = al - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = Fn4775(m, A)
	a = m.M
	if D == C {
		goto d
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	am = Fn1799(m, D, 20285524, b+8)
	a = m.M
	if am < E {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto c
	}
	if t == 20198636 {
		goto c
	}
	an = Fn3366(m, t, b+12)
	a = m.M
	if -1 < an {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, u)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	N = -1
p:
	m.G0 = b + 16
	if N < 0 {
		h = z
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if O != 0 {
		j = O
		goto q
	}
	i = Fn3052(m, 16920845)
	a = m.M
	if i != 0 {
		goto r
	}
	w = 0
s:
	if w == 0 {
		h = z
		goto a
	}
	j = w
q:
	x = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if x != 0 {
		goto t
	}
	h = 0
	goto a
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	N = base.B2i32(L != 0)
	goto p
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao != 20198636 {
		goto e
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	H = *(*int32)(unsafe.Add(a, _consts[92]))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, _consts[92])) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, 20198636)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, v)
	a = m.M
	goto c
r:
	aq = Fn4396(m, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	w = aq
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = Fn1648(m, ar)
	a = m.M
	if f != 0 {
		goto u
	}
	c = 0
b:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		h = c
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		h = c
		goto a
	}
	Fn2144(m, j)
	a = m.M
	h = c
	goto a
u:
	as = *(*int32)(unsafe.Add(a, uint32(x+28)))
	d = Fn532(m, f, as)
	a = m.M
	if d == 0 {
		aa = f
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g = Fn1648(m, at)
	a = m.M
	if g != 0 {
		goto v
	}
	r = 0
	s = d
w:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		c = r
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		c = r
		goto b
	}
	ag = r
	ah = s
x:
	Fn2144(m, ah)
	a = m.M
	c = ag
	goto b
f:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	if q == 0 {
		c = p
		goto b
	}
	r = p
	s = q
	goto w
h:
	ab = 0
	p = ab
	k = aa
	q = ab
	goto f
v:
	e = Fn531(m, g, d)
	a = m.M
	if e == 0 {
		p = 0
		k = g
		q = d
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto k
	}
	Fn2144(m, g)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(x+8)))
	n = Fn532(m, e, au)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto y
	}
	if 1073741823 < o {
		goto m
	}
	X = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Fn1648(m, av)
	a = m.M
	if y == 0 {
		aa = n
		goto h
	}
	aw = Fn531(m, n, y)
	a = m.M
	p = aw
	k = n
	q = y
	goto f
y:
	if !(o <= 1073741823) {
		c = 0
		goto b
	}
	Y = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	Z = 0
	if Y != 0 {
		c = Z
		goto b
	}
	ag = Z
	ah = e
	goto x
}
func Fn7036(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, b, J, D, E, F, aI, G, aJ, K, aK, aL, L, N, aM, h int32
	var O, aN, aO, P, Q, R, aP, i, S, aQ, aR, T, U, aS, j, V int32
	var aT, aU, W, d, aV, X, k, r, v, aW, H, aX, aY, Y, s, w int32
	var aZ, Z, aa, ab, ac, ad, l, ae, af, a0, ag, ah, ai, a1, aj, a2 int32
	var x, e, ak, al, am, a3, n, an, a4, a5, y, ao, ap, c, o, t int32
	var z, a6, I, a7, a8, aq, u, A, a9, ar, as, at, au, av, p, aw int32
	var ax, ba, ay, az, aA, bb, aB, bc, B, f, aC, aD, bd, q, aE, be int32
	var bf, C, aF, aG, g int32
	aH = m.G0
	b = aH - 96
	m.G0 = b
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	K = 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	L = aJ<<8 | aK<<(uint(K)%32) | aL
	if L == 0 {
		goto j
	}
	N = b + 64
	*(*int32)(unsafe.Add(a, uint32(b+80))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	aM = m.G0
	h = aM - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	O = h + 12
	Fn2994(m, O)
	a = m.M
	aN = Fn3065(m, O, 17036240, N)
	a = m.M
	if -1 < aN {
		goto k
	}
	Fn2998(m, h+12)
	a = m.M
	P = 0
l:
	m.G0 = h + 48
	d = P
g:
	if d != 0 {
		goto m
	}
	g = 0
a:
	m.G0 = b + 96
	return g
j:
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	Q = 48
	R = b + Q
	aP = m.G0
	i = aP - Q
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	S = i + 12
	Fn2994(m, S)
	a = m.M
	aQ = Fn3065(m, S, 17036225, R)
	a = m.M
	if -1 < aQ {
		goto o
	}
	Fn2998(m, i+12)
	a = m.M
	T = 0
p:
	m.G0 = i + 48
	d = T
	goto g
k:
	aO = Fn3011(m, h+12)
	a = m.M
	P = aO
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	U = b + 32
	aS = m.G0
	j = aS - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	V = j + 12
	Fn2994(m, V)
	a = m.M
	aT = Fn3065(m, V, 17036214, U)
	a = m.M
	if -1 < aT {
		goto q
	}
	Fn2998(m, j+12)
	a = m.M
	W = 0
r:
	m.G0 = j + 48
	d = W
	goto g
o:
	aR = Fn3011(m, i+12)
	a = m.M
	T = aR
	goto p
q:
	aU = Fn3011(m, j+12)
	a = m.M
	W = aU
	goto r
m:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aV == 0 {
		c = d
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if X == 20198636 {
		c = d
		goto d
	}
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	v = r + -1
	if v < r {
		goto s
	}
	aW = Fn3182(m, d)
	a = m.M
	e = aW
b:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	if e == 0 {
		g = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	am = b + 16
	a3 = m.G0
	n = a3 - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	an = n + 12
	Fn2994(m, an)
	a = m.M
	a4 = Fn3065(m, an, 17037294, am)
	a = m.M
	if -1 < a4 {
		goto t
	}
	Fn2998(m, n+12)
	a = m.M
	y = 0
u:
	m.G0 = n + 48
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		c = y
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		c = y
		goto d
	}
	Fn2144(m, e)
	a = m.M
	c = y
d:
	if c != 0 {
		goto v
	}
	g = c
	goto a
s:
	if v < r {
		goto w
	}
	H = r
x:
	if !(-1 < H) {
		aX = 0
		aY = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aY, 16929449)
		a = m.M
		e = aX
		goto b
	}
	Y = 20275416
	if v < k {
		x = Y
		goto e
	}
	if r <= k {
		x = Y
		goto e
	}
	s = H - k
	w = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if w&64 == 0 {
		goto y
	}
	if w&32 == 0 {
		goto z
	}
	Z = d + 20
A:
	aa = Z + k
	if s != 1 {
		goto B
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	ac = ab & 255
	if ab < 0 {
		goto C
	}
	ad = ac*24 + 20302276
D:
	e = ad
	goto b
w:
	H = v
	goto x
e:
	e = x
	goto b
y:
	ah = d + 28
	ai = int32(uint32(w)>>2) & 7
	if w&32 != 0 {
		aj = ah
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = a1
E:
	a2 = Fn3056(m, ai, aj+ai*k, s)
	a = m.M
	x = a2
	goto e
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Z = aZ
	goto A
B:
	l = Fn3042(m, s, 127)
	a = m.M
	if l != 0 {
		goto F
	}
	e = 0
	goto b
C:
	ad = ac<<5 + 20301252
	goto D
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if ae&32 == 0 {
		goto G
	}
	if ae&64 != 0 {
		goto H
	}
	af = 28
I:
	ag = l + af
J:
	if s == 0 {
		x = l
		goto e
	}
	base.MemoryCopy(m, ag, aa, s)
	e = l
	goto b
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ag = a0
	goto J
H:
	af = 20
	goto I
t:
	a5 = Fn3011(m, n+12)
	a = m.M
	y = a5
	goto u
v:
	if J == 0 {
		g = c
		goto a
	}
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	z = t + -1
	if z < t {
		goto K
	}
	a6 = Fn3182(m, c)
	a = m.M
	f = a6
c:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	if f == 0 {
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bd = m.G0
	q = bd - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b
	aE = q + 12
	Fn2994(m, aE)
	a = m.M
	be = Fn3065(m, aE, 17035331, b)
	a = m.M
	if -1 < be {
		goto L
	}
	Fn2998(m, q+12)
	a = m.M
	C = 0
M:
	m.G0 = q + 48
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		g = C
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		g = C
		goto a
	}
	Fn2144(m, f)
	a = m.M
	g = C
	goto a
K:
	if z < t {
		goto N
	}
	I = t
O:
	if !(-1 < I) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, a8, 16929449)
		a = m.M
		f = a7
		goto c
	}
	aq = 20275416
	if z < o {
		B = aq
		goto f
	}
	if t <= o {
		B = aq
		goto f
	}
	u = I - o
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if A&64 == 0 {
		goto P
	}
	if A&32 == 0 {
		goto Q
	}
	ar = c + 20
R:
	as = ar + o
	if u != 1 {
		goto S
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	au = at & 255
	if at < 0 {
		goto T
	}
	av = au*24 + 20302276
U:
	f = av
	goto c
N:
	I = z
	goto O
f:
	f = B
	goto c
P:
	az = c + 28
	aA = int32(uint32(A)>>2) & 7
	if A&32 != 0 {
		aB = az
		goto V
	}
	bb = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = bb
V:
	bc = Fn3056(m, aA, aB+aA*o, u)
	a = m.M
	B = bc
	goto f
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ar = a9
	goto R
S:
	p = Fn3042(m, u, 127)
	a = m.M
	if p != 0 {
		goto W
	}
	f = 0
	goto c
T:
	av = au<<5 + 20301252
	goto U
W:
	aw = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if aw&32 == 0 {
		goto X
	}
	if aw&64 != 0 {
		goto Y
	}
	ax = 28
Z:
	ay = p + ax
aa:
	if u == 0 {
		B = p
		goto f
	}
	base.MemoryCopy(m, ay, as, u)
	f = p
	goto c
X:
	ba = *(*int32)(unsafe.Add(a, uint32(p+28)))
	ay = ba
	goto aa
Y:
	ax = 20
	goto Z
L:
	bf = Fn3011(m, q+12)
	a = m.M
	C = bf
	goto M
}
func Fn7549(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, ag, e, d, u, ah, ai, g, h, aj, ak, v, w, p, f, x int32
	var y, z, A, B, q, C, al, D, am, b, an, ao, r, i, E, F int32
	var G, ap, H, aq, I, J, ar, as, K, at, L, au, N, j, O, P int32
	var s, Q, R, S, av, T, k, U, V, W, l, X, Y, t, Z, aa int32
	var aw, ab, n, ac, ad, ae, af, ax, ay, az, aA, c int32
	_ = az
	o = 0
	ag = m.G0
	e = ag - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d < o {
		c = o
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto k
	}
	b = 20309452
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if b == 0 {
		c = o
		goto a
	}
	if d != 0 {
		goto l
	}
	c = b
a:
	m.G0 = e + 16
	return c
k:
	if !(-1 < d) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(d) {
		goto m
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	g = ai + d<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if h == ah {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = ak + -1
	Fn2197(m, h)
	a = m.M
	p = h
n:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	f = p
o:
	x = d << 2
	if x == 0 {
		goto p
	}
	base.MemoryFill(m, f+16, int32(0), x)
p:
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	q = f + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	C = f + -4
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | al&3
	D = y + 3824
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	b = f
	goto b
h:
	b = 0
	goto b
q:
	w = Fn4137(m)
	a = m.M
	if w != 0 {
		f = w
		goto o
	}
	goto h
g:
	v = Fn4222(m, 20216096, d)
	a = m.M
	if v != 0 {
		p = v
		goto n
	}
	goto h
m:
	if 536870907 < uint32(d) {
		goto q
	}
	goto g
l:
	an = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+112)))
	r = b + 16
	i = 0
r:
	E = m.T0[ao].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if E == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	F = i + 1
	if d != F {
		r = r + 4
		i = F
		goto r
	}
	c = b
	goto a
s:
	G = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if H == G {
		I = G
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aq
t:
	if I == 0 {
		goto i
	}
	J = 0
	ar = *(*int32)(unsafe.Add(a, _consts[93]))
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if K == J {
		L = J
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = at
u:
	au = Fn4118(m, L, ar)
	a = m.M
	if au != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
	N = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		c = s
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		c = s
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = s
	goto a
i:
	if i != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
	W = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	t = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		c = t
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		c = t
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = t
	goto a
v:
	S = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	T = av + 88
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	if k == S {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	goto i
w:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if aw != 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
	ab = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ay, 16899594)
	a = m.M
	c = ax
	goto a
x:
	az = Fn2591(m, e+12, i)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = aA
	goto a
}
func Fn7788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, aJ, b, o, I, J, v, w, K, aK, L, x, aL, N, O, aM int32
	var P, e, y, z, aN, c, A, aO, aP, aQ, Q, R, f, aR, S, T int32
	var aS, U, aT, V, W, aU, X, Y, Z, aV, i, aa, ab, ac, p, q int32
	var B, ad, j, aW, aX, aY, ae, aZ, a0, a1, a2, a3, a4, af, a5, ag int32
	var k, a6, l, a7, ah, ai, g, a8, aj, ak, a9, al, ba, am, an, bb int32
	var ao, C, ap, aq, bc, n, D, ar, bd, E, as, r, at, be, bf, au int32
	var bg, av, F, bh, bi, aw, s, ax, ay, G, az, aA, aB, aC, aD, t int32
	var u, aE, aF, H, aG, aH, bj, d, h int32
	_, _ = aU, bb
	aI = 0
	aJ = m.G0
	b = aJ - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	I = o + 200
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		P = o
		e = J
		goto o
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	K = w + 152
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	L = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	if L == v {
		h = v
		goto b
	}
	x = 0
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, w, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+204))) = N
	if N == x {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(O+200)))
	P = O
	e = aM
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	z = b + 28
	aN = m.G0
	c = aN - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if A == 20193232 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if aO&536870912 != 0 {
		goto d
	}
	aP = Fn2627(m, A, 20193232)
	a = m.M
	if aP != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
h:
	m.G0 = c + 16
	if B < 0 {
		d = aI
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ad != 0 {
		d = ad
		goto a
	}
	j = 0
	aW = Fn7792(m, l0, l1, b+28, b+24)
	a = m.M
	if aW < j {
		d = j
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = 148
	ae = *(*int32)(unsafe.Add(a, uint32(aX+aY)))
	aZ = *(*int32)(unsafe.Add(a, _consts[94]))
	if ae == aZ {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a2 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, a0, a1)
	a = m.M
	if -1 < a2 {
		goto i
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	af = a4 + 88
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a3
	ag = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = *(*int32)(unsafe.Add(a, uint32(P+200)))
	a6 = m.G0
	l = a6 - 16
	m.G0 = l
	a7 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a7 != 20225472 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ah != -1 {
		aq = ah
		goto j
	}
q:
	ai = Fn2165(m, k)
	a = m.M
	if ai != -1 {
		aq = ai
		goto j
	}
	g = Fn4125(m)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	if a8 == aj {
		goto r
	}
	Fn4105(m, g)
	a = m.M
	n = -1
c:
	m.G0 = l + 16
	if !(-1 < n) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		D = 16
		ar = b + D
		bd = m.G0
		E = bd - D
		m.G0 = E
		*(*int32)(unsafe.Add(a, uint32(E)+12)) = ar
		Fn4120(m, 16982736, ar, 0)
		a = m.M
		m.G0 = E + D
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if at == 20213584 {
		goto k
	}
	be = Fn2627(m, at, 20213584)
	a = m.M
	if be != 0 {
		goto k
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	au = -1
s:
	if !(-1 < au) {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		bg = m.G0
		av = 16
		F = bg - av
		m.G0 = F
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = b
		Fn4120(m, 16982788, b, 0)
		a = m.M
		m.G0 = F + av
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = bi + 88
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5
	if s == bh {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto e
	}
	Fn2144(m, s)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA != 0 {
		goto l
	}
	Fn2144(m, G)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		d = j
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		d = j
		goto a
	}
	Fn2144(m, r)
	a = m.M
	d = j
a:
	h = d
b:
	m.G0 = b + 32
	return h
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aH
	if aH != 0 {
		goto m
	}
	Fn2144(m, H)
	a = m.M
m:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = bj
	goto a
p:
	aD = o + 200
	t = *(*int32)(unsafe.Add(a, uint32(aD)))
	if t == 0 {
		h = x
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		h = u
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		h = u
		goto b
	}
	Fn2144(m, t)
	a = m.M
	h = u
	goto b
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aQ != 20225472 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Q != -1 {
		Z = Q
		goto n
	}
t:
	R = Fn2165(m, e)
	a = m.M
	if R != -1 {
		Z = R
		goto n
	}
	f = Fn4125(m)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if aR == S {
		goto u
	}
	Fn4105(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
	goto h
n:
	aV = Fn1781(m, y, e, Z, c+12)
	a = m.M
	if aV != -3 {
		goto v
	}
	p = 0
	q = -1
g:
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	B = q
	goto h
u:
	T = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if T != 20193232 {
		goto w
	}
	V = 17036955
	W = S
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	aU = Fn4103(m, W, V, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
	goto f
w:
	aS = Fn2627(m, T, 20193232)
	a = m.M
	if aS != 0 {
		goto y
	}
	U = 17036996
z:
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	V = U
	W = aT
	goto x
y:
	U = 17036955
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		aa = 0
		p = aa
		q = aa
		goto g
	}
	ab = 1
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		p = i
		q = ab
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	p = i
	q = ab
	goto g
j:
	bc = Fn1813(m, ag, k, aq)
	a = m.M
	n = bc
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if ak != 20193232 {
		goto A
	}
	am = 17036955
	an = aj
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	bb = Fn4103(m, an, am, l)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		n = -1
		goto c
	}
	C = -1
	ap = ao + C
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		n = C
		goto c
	}
	Fn2144(m, g)
	a = m.M
	n = C
	goto c
A:
	a9 = Fn2627(m, ak, 20193232)
	a = m.M
	if a9 != 0 {
		goto C
	}
	al = 17036996
D:
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	am = al
	an = ba
	goto B
C:
	al = 17036955
	goto D
k:
	bf = Fn2468(m, as, r)
	a = m.M
	au = bf
	goto s
}
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d3, b, cq, i, A, cr, cs, ct, cu, v, e, j, d4, d5, cv, B int32
	var d6, f, aM, cw, d7, d8, d9, n, w, aN, ea, eb, cx, cy, cz, cA int32
	var ec, ed, k, o, ee, g, cB, cC, cD, p, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, aO, cE, cF, aP, x, ef, cG, cH, eg, cI, cJ, cK, cL, aQ int32
	var l, cM, y, an, eh, h, cN, cO, cP, q, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aR, cQ, cR, aS, z, ei, cS, cT, ej, cU, cV, cW, cX, aT int32
	var ek, el, cY, aU, em int32
	var aV, en, eo, ep, eq, r, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var cZ, c0, c1, c2, C, D, c3, c4, c5, E, c6, c7, c8, F, G, H int64
	var c9, eM, eN, eO, eP, bh, bi, bj, c, bk, bl, da, bm, bn, bo, db int64
	var bp, dc, bq, dd, de, df, br, bs, bt, bu, bv, dg, dh, di, dj, dk int64
	var bw, bx, by, bz, bA, dl, dm, dn, do, dp, bB, bC, bD, bE, bF, dq int64
	var dr, ds, dt, du, eQ, dv, s, t, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, dw, dx, dy, dz, I, J, dA, dB, dC, K, dD, dE, dF, L int64
	var N, O, dG, fc, fd, fe, ff, b1, b2, b3, d, b4, b5, dH, b6, b7 int64
	var b8, dI, b9, dJ, ca, dK, dL, dM, cb, cc, cd, ce, cf, dN, dO, dP int64
	var dQ, dR, cg, ch, ci, cj, ck, dS, dT, dU, dV, dW, cl, cm, cn, co int64
	var cp, dX, dY, dZ, d0, d1, fg, d2, u int64
	_, _, _ = eb, ed, em
	d3 = m.G0
	b = d3 - 224
	m.G0 = b
	cq = (l0 + -8) & 255
	if 6 <= uint32(cq) {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	en = int64(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[95]))))
	eo = base.I64_rem_u_s(aV, en)
	if aV == 0 {
		goto d
	}
	if eo != 0 {
		goto d
	}
	switch l0 + -8 {
	default:
		v = 136
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	}
o:
	base.MemoryCopy(m, b+16, A, int32(200))
	switch l0 + -8 {
	default:
	case 1:
		e = v
		j = 144
		goto a
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	}
	e = v
	j = 136
a:
	d4 = base.I32_rem_u_s(e, j)
	if e == 0 {
		goto e
	}
	if d4 != 0 {
		goto e
	}
	switch l0 + -8 {
	default:
		cv = 136
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	}
w:
	B = i + e - cv
c:
	d6 = m.G0
	f = d6 - 288
	m.G0 = f
	aM = l0 + -8
	cw = aM & 255
	if 6 <= uint32(cw) {
		goto x
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[95]))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))))
	d9 = base.I32_div_u_s(0*d7, d8)
	n = 0
	w = i
	aN = i
y:
	if uint32(d9) <= uint32(n) {
		goto z
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch aM {
	case 0, 5:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(f))) = 16961452
	ea = *(*int32)(unsafe.Add(a, _consts[67]))
	eb = Fn12634(m, ea, 17055801, f)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961452
	ek = *(*int32)(unsafe.Add(a, _consts[67]))
	el = m.G0
	cY = 16
	aU = el - cY
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b
	em = Fn12717(m, ek, 17055801, b)
	a = m.M
	m.G0 = aU + cY
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))))
	eq = base.I64_rem_u_s(aV, ep)
	v = base.I32_wrap_i64(eq)
	goto o
n:
	base.MemoryCopy(m, b+16, A, int32(200))
	cu = 168
	e = cu
	j = cu
	goto a
m:
	base.MemoryCopy(m, b+16, A, int32(200))
	ct = 72
	e = ct
	j = ct
	goto a
l:
	base.MemoryCopy(m, b+16, A, int32(200))
	cs = 104
	e = cs
	j = cs
	goto a
k:
	base.MemoryCopy(m, b+16, A, int32(200))
	cr = 144
	e = cr
	j = cr
	goto a
r:
	e = v
	j = 168
	goto a
q:
	e = v
	j = 72
	goto a
p:
	e = v
	j = 104
	goto a
e:
	d5 = base.I32_rem_u_s(e, base.I32_wrap_i64(int64(base.Ui64(int64(150256350695560))>>(uint(base.I64_extend_i32_u(l0<<3+-64)&248)%64)))&248)
	cv = d5
	goto w
v:
	B = i + e + -168
	goto c
u:
	B = i + e + -72
	goto c
t:
	B = i + e + -104
	goto c
s:
	B = i + e + -144
	goto c
F:
	Fn8171(m, l0, b+16, B, e)
	a = m.M
	if l0&14 != 12 {
		goto G
	}
	k = b + 16
	if l0 == 13 {
		goto H
	}
	o = 168
I:
	ee = m.G0
	g = ee - 768
	m.G0 = g
	if uint32(l3) < uint32(o) {
		goto J
	}
	cB = base.I32_div_u_s(l3, o)
	cC = 1
	if uint32(cC) < uint32(cB) {
		goto K
	}
	cD = cC
L:
	p = g + 456
	P = b + 208
	Q = b + 168
	R = b + 128
	S = b + 88
	T = b + 200
	U = b + 160
	V = b + 120
	W = b + 80
	X = b + 192
	Y = b + 152
	Z = b + 112
	aa = b + 72
	ab = b + 184
	ac = b + 144
	ad = b + 104
	ae = b + 64
	af = b + 176
	ag = b + 136
	ah = b + 96
	ai = b + 56
	aj = b + 48
	ak = b + 24
	al = b + 32
	am = b + 40
	aO = 0
M:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(p))) = r
	cE = 256
	cF = g + cE
	base.MemoryCopy(m, cF, k, int32(200))
	base.MemoryCopy(m, g+512, cF, cE)
	if o == 0 {
		goto N
	}
	base.MemoryCopy(m, l2+aO*o, g+512, o)
N:
	er = *(*int64)(unsafe.Add(a, uint32(P)))
	es = *(*int64)(unsafe.Add(a, uint32(Q)))
	et = *(*int64)(unsafe.Add(a, uint32(R)))
	eu = *(*int64)(unsafe.Add(a, uint32(S)))
	ev = *(*int64)(unsafe.Add(a, uint32(T)))
	ew = *(*int64)(unsafe.Add(a, uint32(U)))
	ex = *(*int64)(unsafe.Add(a, uint32(V)))
	ey = *(*int64)(unsafe.Add(a, uint32(W)))
	ez = *(*int64)(unsafe.Add(a, uint32(X)))
	eA = *(*int64)(unsafe.Add(a, uint32(Y)))
	eB = *(*int64)(unsafe.Add(a, uint32(Z)))
	eC = *(*int64)(unsafe.Add(a, uint32(aa)))
	eD = *(*int64)(unsafe.Add(a, uint32(ab)))
	eE = *(*int64)(unsafe.Add(a, uint32(ac)))
	eF = *(*int64)(unsafe.Add(a, uint32(ad)))
	eG = *(*int64)(unsafe.Add(a, uint32(ae)))
	eH = *(*int64)(unsafe.Add(a, uint32(af)))
	eI = *(*int64)(unsafe.Add(a, uint32(ag)))
	eJ = *(*int64)(unsafe.Add(a, uint32(ah)))
	eK = *(*int64)(unsafe.Add(a, uint32(ai)))
	eL = *(*int64)(unsafe.Add(a, uint32(k)))
	aW = er
	aX = es
	aY = et
	aZ = eu
	a0 = ev
	a1 = ew
	a2 = ex
	a3 = ey
	a4 = ez
	a5 = eA
	a6 = eB
	a7 = eC
	a8 = eD
	a9 = eE
	ba = eF
	bb = eG
	bc = eH
	bd = eI
	be = eJ
	bf = eK
	bg = eL
	aP = 0
O:
	cZ = *(*int64)(unsafe.Add(a, uint32(aj)))
	c0 = aZ ^ cZ ^ aY ^ aX ^ aW
	c1 = *(*int64)(unsafe.Add(a, uint32(ak)))
	c2 = bb ^ c1 ^ ba ^ a9 ^ a8
	C = 1
	D = c0 ^ base.I64_rotl(c2, C)
	*(*int64)(unsafe.Add(a, uint32(af))) = D ^ bc
	*(*int64)(unsafe.Add(a, uint32(ag))) = D ^ bd
	*(*int64)(unsafe.Add(a, uint32(ah))) = D ^ be
	*(*int64)(unsafe.Add(a, uint32(ai))) = D ^ bf
	*(*int64)(unsafe.Add(a, uint32(k))) = D ^ bg
	c3 = *(*int64)(unsafe.Add(a, uint32(al)))
	c4 = a7 ^ c3 ^ a6 ^ a5 ^ a4
	c5 = bf ^ bg ^ be ^ bd ^ bc
	E = base.I64_rotl(c4, C) ^ c5
	*(*int64)(unsafe.Add(a, uint32(ab))) = E ^ a8
	*(*int64)(unsafe.Add(a, uint32(ac))) = E ^ a9
	*(*int64)(unsafe.Add(a, uint32(ad))) = E ^ ba
	*(*int64)(unsafe.Add(a, uint32(ae))) = E ^ bb
	c6 = E ^ c1
	*(*int64)(unsafe.Add(a, uint32(ak))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(am)))
	c8 = a3 ^ c7 ^ a2 ^ a1 ^ a0
	F = base.I64_rotl(c8, C) ^ c2
	*(*int64)(unsafe.Add(a, uint32(X))) = F ^ a4
	*(*int64)(unsafe.Add(a, uint32(Y))) = F ^ a5
	*(*int64)(unsafe.Add(a, uint32(Z))) = F ^ a6
	*(*int64)(unsafe.Add(a, uint32(aa))) = F ^ a7
	*(*int64)(unsafe.Add(a, uint32(al))) = F ^ c3
	G = base.I64_rotl(c0, C) ^ c4
	*(*int64)(unsafe.Add(a, uint32(T))) = G ^ a0
	*(*int64)(unsafe.Add(a, uint32(U))) = G ^ a1
	*(*int64)(unsafe.Add(a, uint32(V))) = G ^ a2
	*(*int64)(unsafe.Add(a, uint32(W))) = G ^ a3
	*(*int64)(unsafe.Add(a, uint32(am))) = G ^ c7
	H = c8 ^ base.I64_rotl(c5, C)
	*(*int64)(unsafe.Add(a, uint32(aj))) = cZ ^ H
	*(*int64)(unsafe.Add(a, uint32(S))) = H ^ aZ
	*(*int64)(unsafe.Add(a, uint32(R))) = H ^ aY
	*(*int64)(unsafe.Add(a, uint32(Q))) = H ^ aX
	*(*int64)(unsafe.Add(a, uint32(P))) = aW ^ H
	x = -96
	c9 = c6
P:
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	cG = 3
	cH = k + ef<<(uint(cG)%32)
	eM = *(*int64)(unsafe.Add(a, uint32(cH)))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(x)+uint32(_consts[98]))))
	*(*int64)(unsafe.Add(a, uint32(cH))) = base.I64_rotl(c9, eN)
	eg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	cI = k + eg<<(uint(cG)%32)
	eO = *(*int64)(unsafe.Add(a, uint32(cI)))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(x)+uint32(_consts[100]))))
	*(*int64)(unsafe.Add(a, uint32(cI))) = base.I64_rotl(eM, eP)
	cJ = x + 8
	if cJ != 0 {
		x = cJ
		c9 = eO
		goto P
	}
	bh = *(*int64)(unsafe.Add(a, uint32(aj)))
	bi = *(*int64)(unsafe.Add(a, uint32(ak)))
	bj = *(*int64)(unsafe.Add(a, uint32(k)))
	c = -1
	*(*int64)(unsafe.Add(a, uint32(aj))) = bh ^ bi&(bj^c)
	bk = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am))) = bj&(bh^c) ^ bk
	bl = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(al))) = bh&(bk^c) ^ bl
	*(*int64)(unsafe.Add(a, uint32(ak))) = bi ^ bk&(bl^c)
	da = bj ^ bl&(bi^c)
	*(*int64)(unsafe.Add(a, uint32(k))) = da
	bm = *(*int64)(unsafe.Add(a, uint32(aa)))
	bn = *(*int64)(unsafe.Add(a, uint32(ae)))
	bo = *(*int64)(unsafe.Add(a, uint32(ai)))
	db = bm&(bn^c) ^ bo
	*(*int64)(unsafe.Add(a, uint32(ai))) = db
	bp = *(*int64)(unsafe.Add(a, uint32(W)))
	dc = bn ^ bp&(bm^c)
	*(*int64)(unsafe.Add(a, uint32(ae))) = dc
	bq = *(*int64)(unsafe.Add(a, uint32(S)))
	dd = bm ^ bq&(bp^c)
	*(*int64)(unsafe.Add(a, uint32(aa))) = dd
	de = bp ^ bo&(bq^c)
	*(*int64)(unsafe.Add(a, uint32(W))) = de
	df = bq ^ bn&(bo^c)
	*(*int64)(unsafe.Add(a, uint32(S))) = df
	br = *(*int64)(unsafe.Add(a, uint32(Z)))
	bs = *(*int64)(unsafe.Add(a, uint32(V)))
	bt = *(*int64)(unsafe.Add(a, uint32(R)))
	bu = *(*int64)(unsafe.Add(a, uint32(ad)))
	bv = *(*int64)(unsafe.Add(a, uint32(ah)))
	dg = bt ^ bu&(bv^c)
	*(*int64)(unsafe.Add(a, uint32(R))) = dg
	dh = bs ^ bv&(bt^c)
	*(*int64)(unsafe.Add(a, uint32(V))) = dh
	di = br ^ bt&(bs^c)
	*(*int64)(unsafe.Add(a, uint32(Z))) = di
	dj = bu ^ bs&(br^c)
	*(*int64)(unsafe.Add(a, uint32(ad))) = dj
	dk = bv ^ br&(bu^c)
	*(*int64)(unsafe.Add(a, uint32(ah))) = dk
	bw = *(*int64)(unsafe.Add(a, uint32(Y)))
	bx = *(*int64)(unsafe.Add(a, uint32(U)))
	by = *(*int64)(unsafe.Add(a, uint32(Q)))
	bz = *(*int64)(unsafe.Add(a, uint32(ac)))
	bA = *(*int64)(unsafe.Add(a, uint32(ag)))
	dl = by ^ bz&(bA^c)
	*(*int64)(unsafe.Add(a, uint32(Q))) = dl
	dm = bx ^ bA&(by^c)
	*(*int64)(unsafe.Add(a, uint32(U))) = dm
	dn = bw ^ by&(bx^c)
	*(*int64)(unsafe.Add(a, uint32(Y))) = dn
	do = bz ^ bx&(bw^c)
	*(*int64)(unsafe.Add(a, uint32(ac))) = do
	dp = bA ^ bw&(bz^c)
	*(*int64)(unsafe.Add(a, uint32(ag))) = dp
	bB = *(*int64)(unsafe.Add(a, uint32(X)))
	bC = *(*int64)(unsafe.Add(a, uint32(T)))
	bD = *(*int64)(unsafe.Add(a, uint32(P)))
	bE = *(*int64)(unsafe.Add(a, uint32(ab)))
	bF = *(*int64)(unsafe.Add(a, uint32(af)))
	dq = bD ^ bE&(bF^c)
	*(*int64)(unsafe.Add(a, uint32(P))) = dq
	dr = bC ^ bF&(bD^c)
	*(*int64)(unsafe.Add(a, uint32(T))) = dr
	ds = bB ^ bD&(bC^c)
	*(*int64)(unsafe.Add(a, uint32(X))) = ds
	dt = bE ^ bC&(bB^c)
	*(*int64)(unsafe.Add(a, uint32(ab))) = dt
	du = bF ^ bB&(bE^c)
	*(*int64)(unsafe.Add(a, uint32(af))) = du
	eQ = *(*int64)(unsafe.Add(a, uint32(aP<<3)+uint32(_consts[97])))
	dv = eQ ^ da
	*(*int64)(unsafe.Add(a, uint32(k))) = dv
	cK = aP + 1
	if cK != 24 {
		aW = dq
		aX = dl
		aY = dg
		aZ = df
		a0 = dr
		a1 = dm
		a2 = dh
		a3 = de
		a4 = ds
		a5 = dn
		a6 = di
		a7 = dd
		a8 = dt
		a9 = do
		ba = dj
		bb = dc
		bc = du
		bd = dp
		be = dk
		bf = db
		bg = dv
		aP = cK
		goto O
	}
	cL = aO + 1
	if cL != cD {
		aO = cL
		goto M
	}
J:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(g)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+200)) = s
	base.MemoryCopy(m, g, k, int32(200))
	aQ = base.I32_rem_u_s(l3, o)
	if aQ == 0 {
		goto Q
	}
	base.MemoryCopy(m, l2+l3-aQ, g, aQ)
Q:
	m.G0 = g + 768
R:
	m.G0 = b + 224
	return
z:
	m.G0 = f + 288
	goto F
x:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16961452
	ec = *(*int32)(unsafe.Add(a, _consts[67]))
	ed = Fn12634(m, ec, 17055801, f+16)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8170(m, f+32, b+16)
	a = m.M
	n = n + 1
	w = w + 136
	aN = aN + 144
	goto y
S:
	base.MemoryCopy(m, f+32, w, int32(136))
	goto b
f:
	base.MemoryCopy(m, f+32, cA, int32(168))
	goto b
E:
	cA = i + n*168
	goto f
g:
	base.MemoryCopy(m, f+32, cz, int32(72))
	goto b
D:
	cz = i + n*72
	goto g
h:
	base.MemoryCopy(m, f+32, cy, int32(104))
	goto b
C:
	cy = i + n*104
	goto h
i:
	base.MemoryCopy(m, f+32, cx, int32(144))
	goto b
B:
	cx = aN
	goto i
A:
	switch aM {
	default:
		goto S
	case 1:
		cx = i + n*136
		goto i
	case 2:
		goto T
	case 3:
		goto U
	case 4:
	}
	cA = w
	goto f
U:
	cz = w
	goto g
T:
	cy = w
	goto h
G:
	l = b + 16
	cM = (l0 + -8) & 255
	y = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[96]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[101]))))
	eh = m.G0
	h = eh - 768
	m.G0 = h
	if uint32(an) < uint32(y) {
		goto V
	}
	cN = base.I32_div_u_s(an, y)
	cO = 1
	if uint32(cO) < uint32(cN) {
		goto W
	}
	cP = cO
X:
	q = h + 456
	ao = b + 208
	ap = b + 168
	aq = b + 128
	ar = b + 88
	as = b + 200
	at = b + 160
	au = b + 120
	av = b + 80
	aw = b + 192
	ax = b + 152
	ay = b + 112
	az = b + 72
	aA = b + 184
	aB = b + 144
	aC = b + 104
	aD = b + 64
	aE = b + 176
	aF = b + 136
	aG = b + 96
	aH = b + 56
	aI = b + 48
	aJ = b + 24
	aK = b + 32
	aL = b + 40
	aR = 0
Y:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(q))) = t
	cQ = 256
	cR = h + cQ
	base.MemoryCopy(m, cR, l, int32(200))
	base.MemoryCopy(m, h+512, cR, cQ)
	if y == 0 {
		goto Z
	}
	base.MemoryCopy(m, l2+aR*y, h+512, y)
Z:
	eR = *(*int64)(unsafe.Add(a, uint32(ao)))
	eS = *(*int64)(unsafe.Add(a, uint32(ap)))
	eT = *(*int64)(unsafe.Add(a, uint32(aq)))
	eU = *(*int64)(unsafe.Add(a, uint32(ar)))
	eV = *(*int64)(unsafe.Add(a, uint32(as)))
	eW = *(*int64)(unsafe.Add(a, uint32(at)))
	eX = *(*int64)(unsafe.Add(a, uint32(au)))
	eY = *(*int64)(unsafe.Add(a, uint32(av)))
	eZ = *(*int64)(unsafe.Add(a, uint32(aw)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ax)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ay)))
	e2 = *(*int64)(unsafe.Add(a, uint32(az)))
	e3 = *(*int64)(unsafe.Add(a, uint32(aA)))
	e4 = *(*int64)(unsafe.Add(a, uint32(aB)))
	e5 = *(*int64)(unsafe.Add(a, uint32(aC)))
	e6 = *(*int64)(unsafe.Add(a, uint32(aD)))
	e7 = *(*int64)(unsafe.Add(a, uint32(aE)))
	e8 = *(*int64)(unsafe.Add(a, uint32(aF)))
	e9 = *(*int64)(unsafe.Add(a, uint32(aG)))
	fa = *(*int64)(unsafe.Add(a, uint32(aH)))
	fb = *(*int64)(unsafe.Add(a, uint32(l)))
	bG = eR
	bH = eS
	bI = eT
	bJ = eU
	bK = eV
	bL = eW
	bM = eX
	bN = eY
	bO = eZ
	bP = e0
	bQ = e1
	bR = e2
	bS = e3
	bT = e4
	bU = e5
	bV = e6
	bW = e7
	bX = e8
	bY = e9
	bZ = fa
	b0 = fb
	aS = 0
aa:
	dw = *(*int64)(unsafe.Add(a, uint32(aI)))
	dx = bJ ^ dw ^ bI ^ bH ^ bG
	dy = *(*int64)(unsafe.Add(a, uint32(aJ)))
	dz = bV ^ dy ^ bU ^ bT ^ bS
	I = 1
	J = dx ^ base.I64_rotl(dz, I)
	*(*int64)(unsafe.Add(a, uint32(aE))) = J ^ bW
	*(*int64)(unsafe.Add(a, uint32(aF))) = J ^ bX
	*(*int64)(unsafe.Add(a, uint32(aG))) = J ^ bY
	*(*int64)(unsafe.Add(a, uint32(aH))) = J ^ bZ
	*(*int64)(unsafe.Add(a, uint32(l))) = J ^ b0
	dA = *(*int64)(unsafe.Add(a, uint32(aK)))
	dB = bR ^ dA ^ bQ ^ bP ^ bO
	dC = bZ ^ b0 ^ bY ^ bX ^ bW
	K = base.I64_rotl(dB, I) ^ dC
	*(*int64)(unsafe.Add(a, uint32(aA))) = K ^ bS
	*(*int64)(unsafe.Add(a, uint32(aB))) = K ^ bT
	*(*int64)(unsafe.Add(a, uint32(aC))) = K ^ bU
	*(*int64)(unsafe.Add(a, uint32(aD))) = K ^ bV
	dD = K ^ dy
	*(*int64)(unsafe.Add(a, uint32(aJ))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aL)))
	dF = bN ^ dE ^ bM ^ bL ^ bK
	L = base.I64_rotl(dF, I) ^ dz
	*(*int64)(unsafe.Add(a, uint32(aw))) = L ^ bO
	*(*int64)(unsafe.Add(a, uint32(ax))) = L ^ bP
	*(*int64)(unsafe.Add(a, uint32(ay))) = L ^ bQ
	*(*int64)(unsafe.Add(a, uint32(az))) = L ^ bR
	*(*int64)(unsafe.Add(a, uint32(aK))) = L ^ dA
	N = base.I64_rotl(dx, I) ^ dB
	*(*int64)(unsafe.Add(a, uint32(as))) = N ^ bK
	*(*int64)(unsafe.Add(a, uint32(at))) = N ^ bL
	*(*int64)(unsafe.Add(a, uint32(au))) = N ^ bM
	*(*int64)(unsafe.Add(a, uint32(av))) = N ^ bN
	*(*int64)(unsafe.Add(a, uint32(aL))) = N ^ dE
	O = dF ^ base.I64_rotl(dC, I)
	*(*int64)(unsafe.Add(a, uint32(aI))) = dw ^ O
	*(*int64)(unsafe.Add(a, uint32(ar))) = O ^ bJ
	*(*int64)(unsafe.Add(a, uint32(aq))) = O ^ bI
	*(*int64)(unsafe.Add(a, uint32(ap))) = O ^ bH
	*(*int64)(unsafe.Add(a, uint32(ao))) = bG ^ O
	z = -96
	dG = dD
ab:
	ei = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	cS = 3
	cT = l + ei<<(uint(cS)%32)
	fc = *(*int64)(unsafe.Add(a, uint32(cT)))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(z)+uint32(_consts[98]))))
	*(*int64)(unsafe.Add(a, uint32(cT))) = base.I64_rotl(dG, fd)
	ej = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	cU = l + ej<<(uint(cS)%32)
	fe = *(*int64)(unsafe.Add(a, uint32(cU)))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(z)+uint32(_consts[100]))))
	*(*int64)(unsafe.Add(a, uint32(cU))) = base.I64_rotl(fc, ff)
	cV = z + 8
	if cV != 0 {
		z = cV
		dG = fe
		goto ab
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(aI)))
	b2 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l)))
	d = -1
	*(*int64)(unsafe.Add(a, uint32(aI))) = b1 ^ b2&(b3^d)
	b4 = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = b3&(b1^d) ^ b4
	b5 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = b1&(b4^d) ^ b5
	*(*int64)(unsafe.Add(a, uint32(aJ))) = b2 ^ b4&(b5^d)
	dH = b3 ^ b5&(b2^d)
	*(*int64)(unsafe.Add(a, uint32(l))) = dH
	b6 = *(*int64)(unsafe.Add(a, uint32(az)))
	b7 = *(*int64)(unsafe.Add(a, uint32(aD)))
	b8 = *(*int64)(unsafe.Add(a, uint32(aH)))
	dI = b6&(b7^d) ^ b8
	*(*int64)(unsafe.Add(a, uint32(aH))) = dI
	b9 = *(*int64)(unsafe.Add(a, uint32(av)))
	dJ = b7 ^ b9&(b6^d)
	*(*int64)(unsafe.Add(a, uint32(aD))) = dJ
	ca = *(*int64)(unsafe.Add(a, uint32(ar)))
	dK = b6 ^ ca&(b9^d)
	*(*int64)(unsafe.Add(a, uint32(az))) = dK
	dL = b9 ^ b8&(ca^d)
	*(*int64)(unsafe.Add(a, uint32(av))) = dL
	dM = ca ^ b7&(b8^d)
	*(*int64)(unsafe.Add(a, uint32(ar))) = dM
	cb = *(*int64)(unsafe.Add(a, uint32(ay)))
	cc = *(*int64)(unsafe.Add(a, uint32(au)))
	cd = *(*int64)(unsafe.Add(a, uint32(aq)))
	ce = *(*int64)(unsafe.Add(a, uint32(aC)))
	cf = *(*int64)(unsafe.Add(a, uint32(aG)))
	dN = cd ^ ce&(cf^d)
	*(*int64)(unsafe.Add(a, uint32(aq))) = dN
	dO = cc ^ cf&(cd^d)
	*(*int64)(unsafe.Add(a, uint32(au))) = dO
	dP = cb ^ cd&(cc^d)
	*(*int64)(unsafe.Add(a, uint32(ay))) = dP
	dQ = ce ^ cc&(cb^d)
	*(*int64)(unsafe.Add(a, uint32(aC))) = dQ
	dR = cf ^ cb&(ce^d)
	*(*int64)(unsafe.Add(a, uint32(aG))) = dR
	cg = *(*int64)(unsafe.Add(a, uint32(ax)))
	ch = *(*int64)(unsafe.Add(a, uint32(at)))
	ci = *(*int64)(unsafe.Add(a, uint32(ap)))
	cj = *(*int64)(unsafe.Add(a, uint32(aB)))
	ck = *(*int64)(unsafe.Add(a, uint32(aF)))
	dS = ci ^ cj&(ck^d)
	*(*int64)(unsafe.Add(a, uint32(ap))) = dS
	dT = ch ^ ck&(ci^d)
	*(*int64)(unsafe.Add(a, uint32(at))) = dT
	dU = cg ^ ci&(ch^d)
	*(*int64)(unsafe.Add(a, uint32(ax))) = dU
	dV = cj ^ ch&(cg^d)
	*(*int64)(unsafe.Add(a, uint32(aB))) = dV
	dW = ck ^ cg&(cj^d)
	*(*int64)(unsafe.Add(a, uint32(aF))) = dW
	cl = *(*int64)(unsafe.Add(a, uint32(aw)))
	cm = *(*int64)(unsafe.Add(a, uint32(as)))
	cn = *(*int64)(unsafe.Add(a, uint32(ao)))
	co = *(*int64)(unsafe.Add(a, uint32(aA)))
	cp = *(*int64)(unsafe.Add(a, uint32(aE)))
	dX = cn ^ co&(cp^d)
	*(*int64)(unsafe.Add(a, uint32(ao))) = dX
	dY = cm ^ cp&(cn^d)
	*(*int64)(unsafe.Add(a, uint32(as))) = dY
	dZ = cl ^ cn&(cm^d)
	*(*int64)(unsafe.Add(a, uint32(aw))) = dZ
	d0 = co ^ cm&(cl^d)
	*(*int64)(unsafe.Add(a, uint32(aA))) = d0
	d1 = cp ^ cl&(co^d)
	*(*int64)(unsafe.Add(a, uint32(aE))) = d1
	fg = *(*int64)(unsafe.Add(a, uint32(aS<<3)+uint32(_consts[97])))
	d2 = fg ^ dH
	*(*int64)(unsafe.Add(a, uint32(l))) = d2
	cW = aS + 1
	if cW != 24 {
		bG = dX
		bH = dS
		bI = dN
		bJ = dM
		bK = dY
		bL = dT
		bM = dO
		bN = dL
		bO = dZ
		bP = dU
		bQ = dP
		bR = dK
		bS = d0
		bT = dV
		bU = dQ
		bV = dJ
		bW = d1
		bX = dW
		bY = dR
		bZ = dI
		b0 = d2
		aS = cW
		goto aa
	}
	cX = aR + 1
	if cX != cP {
		aR = cX
		goto Y
	}
V:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(h)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+200)) = u
	base.MemoryCopy(m, h, l, int32(200))
	aT = base.I32_rem_u_s(an, y)
	if aT == 0 {
		goto ac
	}
	base.MemoryCopy(m, l2+an-aT, h, aT)
ac:
	m.G0 = h + 768
	goto R
H:
	o = 136
	goto I
K:
	cD = cB
	goto L
W:
	cP = cN
	goto X
}
func Fn8206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, f, g, d, z, h, e, A, i, b, B, c, C, k, j int32
	var l, n int32
	var o, p, q, r, s, t, u, v, w, D, E, F, G, H, I, J int64
	var K, L, N int64
	x = l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(int32(1)))
	d = Fn12723(m, g)
	a = m.M
	if d == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if z&3 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, d, int32(0), g)
a:
	if d == 0 {
		n = 0
		goto d
	}
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	e = Fn12723(m, h)
	a = m.M
	if e == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4))))
	if A&3 == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), h)
b:
	if e == 0 {
		goto f
	}
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	b = Fn12723(m, i)
	a = m.M
	if b == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if B&3 == 0 {
		goto c
	}
	if i == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), i)
c:
	if b != 0 {
		goto g
	}
	Fn12726(m, e)
	a = m.M
f:
	Fn12726(m, d)
	a = m.M
	return 0
h:
	Fn12726(m, e)
	a = m.M
	Fn12726(m, b)
	a = m.M
	Fn12726(m, d)
	a = m.M
	return 0
d:
	return n
g:
	c = Fn12723(m, 24)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	if f != 0 {
		goto i
	}
	o = 0
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	if f == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, d, l2, f)
e:
	p = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b+120))) = p
	q = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b+112))) = q
	r = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b+104))) = r
	s = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b+96))) = s
	t = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b+88))) = t
	u = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b+80))) = u
	v = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b+72))) = v
	w = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(b+64))) = w
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = 8
	D = *(*int64)(unsafe.Add(a, uint32(k+j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int64)(unsafe.Add(a, uint32(l+j)))
	F = *(*int64)(unsafe.Add(a, uint32(k)))
	G = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = t
	H = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = H ^ u
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b+j))) = I ^ v
	*(*int64)(unsafe.Add(a, uint32(b+56))) = E ^ p
	*(*int64)(unsafe.Add(a, uint32(b+48))) = G ^ q
	*(*int64)(unsafe.Add(a, uint32(b+40))) = D ^ r
	*(*int64)(unsafe.Add(a, uint32(b+32))) = F ^ s
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l0))))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(f)<<8 | J | K<<16 | L<<24 | N<<32 ^ w
	n = c
	goto d
i:
	o = 128
	goto j
}
func Fn8934(m *base.Module, l0 int32) {
	a := m.M
	var H, b, n, g, o, I, e, f, k, h, v, p, c, q, w, x int32
	var r, J, K, j, y, z, A, s, t, u, B, l, L, i, C, D int32
	var E, F, N, d int32
	var G int64
	H = m.G0
	b = H - 16
	m.G0 = b
	n = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if uint32(g) < 5 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o < 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	e = o
	f = I
	k = base.I32_clz(o)
	h = g
l:
	v = 32 - k
	p = int32(1) << (uint(v) % 32)
	if uint32(p) < uint32(e) {
		goto m
	}
	if uint32(e) < 4 {
		goto n
	}
	if p == h {
		goto b
	}
	if 67108863 < uint32(e) {
		goto d
	}
	c = int32(32) << (uint(v) % 32)
	if 2147483640 < uint32(c) {
		goto d
	}
	if uint32(g) < 5 {
		goto o
	}
	if 134217727 < uint32(h) {
		goto d
	}
	q = h << 5
	if uint32(q) < 2147483641 {
		goto p
	}
d:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	F = 8
	N = m.G0
	d = N - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19575720
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + F
	G = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(G)%64) | base.I64_extend_i32_u(d+F)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(G)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
q:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = e << 5
	if D == C {
		goto r
	}
	base.MemoryCopy(m, n, f, D)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = e
	E = h << 5
	if 134217727 < uint32(h) {
		goto e
	}
	if 2147483641 <= uint32(E) {
		goto e
	}
	Fn12726(m, f)
	a = m.M
	goto b
m:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = m.G0
	i = L - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = g
	f = n
	k = base.I32_clz(g)
	h = 4
	goto l
n:
	if 5 <= uint32(g) {
		goto q
	}
	goto b
a:
	Fn11121(m, c, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
p:
	if 5 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		A = 28
		goto f
	}
	if uint32(c) <= 4294967224 {
		goto t
	}
	s = 48
g:
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto a
	}
	if uint32(q) < uint32(c) {
		goto u
	}
	u = c
v:
	if u == 0 {
		goto w
	}
	base.MemoryCopy(m, t, f, u)
w:
	Fn12726(m, f)
	a = m.M
	l = t
	goto c
o:
	if 5 < uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		x = 28
		goto h
	}
	if uint32(c) <= 4294967224 {
		goto y
	}
	r = 48
i:
	if r != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = J
z:
	if j == 0 {
		goto a
	}
	y = e << 5
	if y == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, y)
	l = j
	goto c
x:
	K = Fn12723(m, c)
	a = m.M
	j = K
	goto z
h:
	r = x
	goto i
A:
	if w != 0 {
		goto B
	}
	r = 48
	goto i
y:
	w = Fn12731(m, 16, c)
	a = m.M
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = w
	x = 0
	goto h
s:
	B = Fn12728(m, f, c)
	a = m.M
	if B == 0 {
		goto a
	}
	l = B
	goto c
f:
	s = A
	goto g
C:
	if z != 0 {
		goto D
	}
	s = 48
	goto g
t:
	z = Fn12731(m, 16, c)
	a = m.M
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = z
	A = 0
	goto f
u:
	u = q
	goto v
}
func Fn8947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, w, V, W, e, x, y, X, Y, Z, aa, z int32
	var ab, ac, l, ad, n, A, B, ae, af, C, o, ag, ah, ai, aj, f int32
	var D, E, ak, al, am, an, ao, ap, p, F, aq, G, c, ar, g, q int32
	var H, as, r, h, k, at, au, I, av, aw, J, s, ax, ay, az, aA int32
	var i, K, L, aB, aC, aD, aE, t, N, aF, O, d, aG, j, u, P int32
	var v, Q, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ int64
	_ = S
	R = m.G0
	b = R - 112
	m.G0 = b
	switch l3 & 255 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	S = 0
	aI = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	T = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 111
	if T == 2 {
		z = 20505364
		goto i
	}
	U = 20505360
	w = b + 12
	V = 0
	W = m.G0
	e = W - 32
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = V
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	X = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	aJ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aJ
	Y = *(*int32)(unsafe.Add(a, _consts[103]))
	if Y != 2 {
		goto j
	}
	Fn4273(m, y)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = x
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aa == Z {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 32
	z = 20505364
i:
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = m.G0
	l = ac - 16
	m.G0 = l
	ad = Fn2158(m, l2, ab, l+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	m.G0 = l + 16
	switch ad {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	C = af + 88
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	if o == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, _consts[106]))
	if ah == 2 {
		goto n
	}
	ai = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ai
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 111
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
	if ak != 2 {
		goto o
	}
	Fn4273(m, E)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = D
	am = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if am == al {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 16
n:
	an = *(*int32)(unsafe.Add(a, _consts[107]))
	if ag != an {
		goto p
	}
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 112
	return
q:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(h == l1))
	*(*int32)(unsafe.Add(a, uint32(h))) = k + 1
	if k == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	if k != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
h:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn586(m, au, l2, l1)
	a = m.M
	if -1 < I {
		goto s
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aw + 88
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = av
	if s == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, _consts[106]))
	if ay == 2 {
		goto u
	}
	az = 0
	aA = m.G0
	i = aA - 16
	m.G0 = i
	K = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = az
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 111
	aB = *(*int32)(unsafe.Add(a, _consts[106]))
	if aB != 2 {
		goto v
	}
	Fn4273(m, L)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = K
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aD == aC {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = i + 16
u:
	aE = *(*int32)(unsafe.Add(a, _consts[107]))
	if ax == aE {
		goto q
	}
	t = b + 72
	N = 0
	aF = m.G0
	O = 48
	d = aF - O
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(N)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aG)
	Fn11411(m, d+36, d+47)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aV
	m.G0 = d + O
w:
	v = b + 72
	aW = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	Q = 1
x:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k < 1073741824 {
		goto r
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(h == l1))
	goto a
j:
	Fn8670(m, U, e+8)
	a = m.M
	goto c
f:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	r = b + 32
	aO = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	goto a
m:
	g = b + 32
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = b + 32
	F = 0
	aq = m.G0
	G = 48
	c = aq - G
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(F)
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ar)
	Fn11411(m, c+36, c+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aN
	m.G0 = c + G
	goto f
k:
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ap)
	goto a
l:
	ao = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ao)
	goto a
o:
	Fn11406(m, f+4)
	a = m.M
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
	goto f
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(I == 1))
	Q = 0
	goto x
t:
	j = b + 72
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto z
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11406(m, i+4)
	a = m.M
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(P)
	goto w
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, w, V, W, e, x, y, X, Y, Z, aa, z int32
	var ab, ac, l, ad, n, A, B, ae, af, C, o, ag, ah, ai, aj, f int32
	var D, E, ak, al, am, an, ao, ap, p, F, aq, G, c, ar, g, q int32
	var H, as, r, h, k, at, au, I, av, aw, J, s, ax, ay, az, aA int32
	var i, K, L, aB, aC, aD, aE, t, N, aF, O, d, aG, j, u, P int32
	var v, Q, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ int64
	_ = S
	R = m.G0
	b = R - 112
	m.G0 = b
	switch l3 & 255 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	S = 0
	aI = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	T = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 111
	if T == 2 {
		z = 20505284
		goto i
	}
	U = 20505280
	w = b + 12
	V = 0
	W = m.G0
	e = W - 32
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = V
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	X = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	aJ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aJ
	Y = *(*int32)(unsafe.Add(a, _consts[109]))
	if Y != 2 {
		goto j
	}
	Fn4273(m, y)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = x
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aa == Z {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 32
	z = 20505284
i:
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = m.G0
	l = ac - 16
	m.G0 = l
	ad = Fn2158(m, l2, ab, l+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	m.G0 = l + 16
	switch ad {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	C = af + 88
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	if o == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, _consts[106]))
	if ah == 2 {
		goto n
	}
	ai = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ai
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 111
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
	if ak != 2 {
		goto o
	}
	Fn4273(m, E)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = D
	am = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if am == al {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 16
n:
	an = *(*int32)(unsafe.Add(a, _consts[107]))
	if ag != an {
		goto p
	}
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 112
	return
q:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(h == l1))
	*(*int32)(unsafe.Add(a, uint32(h))) = k + 1
	if k == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	if k != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
h:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn586(m, au, l2, l1)
	a = m.M
	if -1 < I {
		goto s
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aw + 88
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = av
	if s == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, _consts[106]))
	if ay == 2 {
		goto u
	}
	az = 0
	aA = m.G0
	i = aA - 16
	m.G0 = i
	K = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = az
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 111
	aB = *(*int32)(unsafe.Add(a, _consts[106]))
	if aB != 2 {
		goto v
	}
	Fn4273(m, L)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = K
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aD == aC {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = i + 16
u:
	aE = *(*int32)(unsafe.Add(a, _consts[107]))
	if ax == aE {
		goto q
	}
	t = b + 72
	N = 0
	aF = m.G0
	O = 48
	d = aF - O
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(N)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aG)
	Fn11411(m, d+36, d+47)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aV
	m.G0 = d + O
w:
	v = b + 72
	aW = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	Q = 1
x:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k < 1073741824 {
		goto r
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(h == l1))
	goto a
j:
	Fn8670(m, U, e+8)
	a = m.M
	goto c
f:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	r = b + 32
	aO = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	goto a
m:
	g = b + 32
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = b + 32
	F = 0
	aq = m.G0
	G = 48
	c = aq - G
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(F)
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ar)
	Fn11411(m, c+36, c+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aN
	m.G0 = c + G
	goto f
k:
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ap)
	goto a
l:
	ao = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ao)
	goto a
o:
	Fn11406(m, f+4)
	a = m.M
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
	goto f
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(I == 1))
	Q = 0
	goto x
t:
	j = b + 72
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto z
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11406(m, i+4)
	a = m.M
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(P)
	goto w
}
func Fn9165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var H, t, u, v, j, c, d, I, w, J, k, e, f, l, n, x int32
	var g, y, h, i, o, z, A, K, L, p, q, N, r, B, O, P int32
	var C, Q, R, S, s, D, T, U, V, W, E, F, X, Y, Z, b int32
	var G int64
	if l1 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = l5 + 1
	c = H
	d = 45
e:
	if c&8388608 != 0 {
		goto f
	}
	e = 0
	f = j
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(l) <= uint32(f) {
		goto h
	}
	if c&16777216 != 0 {
		goto i
	}
	n = l - f
	x = 0
	switch int32(uint32(c)>>29) & 3 {
	default:
		g = x
	case 1, 3:
		goto j
	case 2:
		goto k
	}
b:
	y = c & 2097151
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = x
l:
	z = 65535
	if uint32(g&z) <= uint32(o&z) {
		goto m
	}
	A = 1
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, i, y)
	a = m.M
	if L == 0 {
		o = o + A
		goto l
	}
	b = A
a:
	return b
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = t & 2097152
	if u != 0 {
		goto n
	}
	v = -1
o:
	j = int32(uint32(u)>>21) + l5
	c = t
	d = v
	goto e
n:
	v = 43
	goto o
f:
	if l3 != 0 {
		goto p
	}
	k = 0
c:
	e = l2
	f = k + j
	goto g
p:
	I = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	w = base.B2i32(-65 < I)
	if l3 == 1 {
		k = w
		goto c
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	k = w + base.B2i32(-65 < J)
	goto c
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = Fn11148(m, E, F, d, e, l3)
	a = m.M
	if X != 0 {
		b = 1
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, E, l4, l5)
	a = m.M
	b = Z
	goto a
q:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, p, l4, l5)
	a = m.M
	if W != 0 {
		b = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	return 0
m:
	C = 1
	Q = Fn11148(m, i, h, d, e, l3)
	a = m.M
	if Q != 0 {
		b = C
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, i, l4, l5)
	a = m.M
	if S != 0 {
		b = C
		goto a
	}
	s = 0
r:
	if uint32(s&65535) < uint32((n-g)&65535) {
		goto s
	}
	return 0
i:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_wrap_i64(G)&-1612709888 | 536870960
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = Fn11148(m, p, q, d, e, l3)
	a = m.M
	if N != 0 {
		b = 1
		goto a
	}
	r = 0
t:
	if uint32((l-f)&65535) <= uint32(r&65535) {
		goto q
	}
	B = 1
	O = *(*int32)(unsafe.Add(a, uint32(q)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, p, 48)
	a = m.M
	if P == 0 {
		r = r + B
		goto t
	}
	b = B
	goto a
k:
	g = int32(uint32(n&65534) >> 1)
	goto b
j:
	g = n
	goto b
s:
	D = 1
	T = *(*int32)(unsafe.Add(a, uint32(h)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, i, y)
	a = m.M
	if U == 0 {
		s = s + D
		goto r
	}
	b = D
	goto a
}
func Fn9172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, f, s, t, u, g, v, w, x, c, y int32
	var d, z, e int32
	var A, B, C, D, E, h, i, j, F, G, H, I, J, K, L, N int64
	var O, P int64
	var k, l float64
	n = m.G0
	b = n - 96
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto b
	case 2:
		goto c
	}
	Fn8854(m, b+40, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o != 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	p = Fn8855(m, b, b+80)
	a = m.M
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 96
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = k
	goto a
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l
	goto a
h:
	z = m.G0
	e = z - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 95
	j = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(j)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(j)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	y = m.G0
	d = y - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 95
	i = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(i)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(i)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	h = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(h)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(h)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8857(m, b, l2)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != 0 {
		goto g
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	v = Fn9185(m, b, l, g, g)
	a = m.M
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	Fn8856(m, b, l2)
	a = m.M
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 0 {
		goto f
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	s = Fn9185(m, b, k, f, f)
	a = m.M
	if s != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn9272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, r, f, s, g, B, t, C, u, D, d, E, F, G, e int32
	var H, h, i, j, I, k, v, l, J, K, L, N, O, n, o, p int32
	var P, q, w, x, Q, R, S, T, U, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	r = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19618088, 2)
	a = m.M
	if B != 0 {
		c = r
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C&128 != 0 {
		goto d
	}
	u = 1
	D = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, u)
	a = m.M
	if D != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = t
	p = 9
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(P)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	Q = Fn9165(m, l1, x, 20106596, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if Q != 0 {
		c = x
		goto a
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19775928, 1)
	a = m.M
	c = U
a:
	m.G0 = b + 48
	return c
d:
	F = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if F != 0 {
		c = r
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = t
	j = 9
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(I)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	J = Fn9165(m, b+24, l, 20106596, 2, b+40+k+-1, 9-k)
	a = m.M
	if J != 0 {
		c = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19630309, 2)
	a = m.M
	if O != 0 {
		c = l
		goto a
	}
	goto g
e:
	E = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(E)
	n = d | 150994944
	goto b
h:
	H = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(H)
	h = e | 150994944
	goto c
}
func Fn9290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, h, w, n, d, o, f, x, y, i, z, A, B, C, D int32
	var E, j, F, G, H, I, J, p, q, K, r, e, s, g, L, N int32
	var k, O, P, Q, R, S, T, l, U, V, W, X, Y, t, u, Z int32
	var c int32
	var aa, ab int64
	v = m.G0
	b = v - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 4
	n = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(o)+12))
	x = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19611779, 8)
	a = m.M
	if x != 0 {
		c = n
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if y&128 != 0 {
		goto c
	}
	i = 1
	z = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, i)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	A = Fn9300(m, b+12, l1)
	a = m.M
	if A != 0 {
		c = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = B
	q = D
d:
	K = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, p, 19775928, 1)
	a = m.M
	c = K
a:
	m.G0 = b + 48
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	r = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	L = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19611768, 11)
	a = m.M
	if L != 0 {
		c = r
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if N&128 != 0 {
		goto e
	}
	k = 1
	O = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630311, k)
	a = m.M
	if O != 0 {
		c = k
		goto a
	}
	P = Fn9301(m, b+12, l1)
	a = m.M
	if P != 0 {
		c = k
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = Q
	u = S
f:
	Z = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, t, 19775928, 1)
	a = m.M
	c = Z
	goto a
c:
	E = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if E != 0 {
		c = n
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	F = Fn9300(m, b+12, b+32)
	a = m.M
	if F != 0 {
		c = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 19630309, 2)
	a = m.M
	if J != 0 {
		c = j
		goto a
	}
	p = d
	q = f
	goto d
e:
	T = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630312, 2)
	a = m.M
	if T != 0 {
		c = r
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	U = Fn9301(m, b+12, b+32)
	a = m.M
	if U != 0 {
		c = l
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 19630309, 2)
	a = m.M
	if Y != 0 {
		c = l
		goto a
	}
	t = e
	u = g
	goto f
}
func Fn9300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, r, f, s, g, C, t, D, u, E, d, F, G, H int32
	var e, I, h, i, j, J, k, v, l, K, L, N, O, P, n, o int32
	var p, Q, q, w, x, R, S, T, U, V, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	C = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19618088, 2)
	a = m.M
	if C != 0 {
		c = r
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(B)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto d
	}
	u = 1
	E = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, u)
	a = m.M
	if E != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = t
	p = 9
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(Q)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	R = Fn9165(m, l1, x, 20106596, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if R != 0 {
		c = x
		goto a
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 19775928, 1)
	a = m.M
	c = V
a:
	m.G0 = b + 48
	return c
d:
	G = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if G != 0 {
		c = r
		goto a
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = t
	j = 9
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(J)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	K = Fn9165(m, b+24, l, 20106596, 2, b+40+k+-1, 9-k)
	a = m.M
	if K != 0 {
		c = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 19630309, 2)
	a = m.M
	if P != 0 {
		c = l
		goto a
	}
	goto g
e:
	F = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(F)
	n = d | 150994944
	goto b
h:
	I = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(I)
	h = e | 150994944
	goto c
}
func Fn9313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, r, f, s, g, B, t, C, u, D, d, E, F, G, e int32
	var H, h, i, j, I, k, v, l, J, K, L, N, O, n, o, p int32
	var P, q, w, x, Q, R, S, T, U, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	r = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19618088, 2)
	a = m.M
	if B != 0 {
		c = r
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C&128 != 0 {
		goto d
	}
	u = 1
	D = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, u)
	a = m.M
	if D != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = t
	p = 9
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(P)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	Q = Fn9165(m, l1, x, 20106596, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if Q != 0 {
		c = x
		goto a
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19775928, 1)
	a = m.M
	c = U
a:
	m.G0 = b + 48
	return c
d:
	F = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if F != 0 {
		c = r
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = t
	j = 9
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(I)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	J = Fn9165(m, b+24, l, 20106596, 2, b+40+k+-1, 9-k)
	a = m.M
	if J != 0 {
		c = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19630309, 2)
	a = m.M
	if O != 0 {
		c = l
		goto a
	}
	goto g
e:
	E = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(E)
	n = d | 150994944
	goto b
h:
	H = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(H)
	h = e | 150994944
	goto c
}
func Fn9322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, r, s, f, t, g, C, D, u, E, d, F, G, H int32
	var e, I, h, i, j, J, k, v, l, K, L, N, O, P, n, o int32
	var p, Q, q, w, x, R, S, T, U, V, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	s = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(t)+12))
	C = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19618088, 2)
	a = m.M
	if C != 0 {
		c = s
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto d
	}
	u = 1
	E = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, u)
	a = m.M
	if E != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = r
	p = 9
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(Q)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	R = Fn9165(m, l1, x, 20106596, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if R != 0 {
		c = x
		goto a
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 19775928, 1)
	a = m.M
	c = V
a:
	m.G0 = b + 48
	return c
d:
	G = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if G != 0 {
		c = s
		goto a
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = r
	j = 9
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(J)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	K = Fn9165(m, b+24, l, 20106596, 2, b+40+k+-1, 9-k)
	a = m.M
	if K != 0 {
		c = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 19630309, 2)
	a = m.M
	if P != 0 {
		c = l
		goto a
	}
	goto g
e:
	F = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(F)
	n = d | 150994944
	goto b
h:
	I = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(I)
	h = e | 150994944
	goto c
}
func Fn9445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, w, b, x, y, i, z, A, d, j, k, B, C, D, E, l int32
	var F, G, H, c, I, n, o, J, K, L, N, g, O, P, Q, p int32
	var q, R, h, r, s, f, t, S, e, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, u, af, ag, ah int64
	_, _ = v, P
	v = 0
	w = m.G0
	b = w - 96
	m.G0 = b
	U = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = U
	x = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 95
	if x == 2 {
		l = 20511188
		goto e
	}
	y = 20511184
	i = b + 80
	z = 0
	A = m.G0
	d = A - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = z
	k = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	V = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
	C = *(*int32)(unsafe.Add(a, _consts[112]))
	if C != 2 {
		goto f
	}
	Fn4273(m, k)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = j
	E = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if E == D {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 32
	l = 20511188
e:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9338(m, b+16, F, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H != 1 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 96
	return
f:
	Fn8670(m, y, d+8)
	a = m.M
	goto c
h:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn9226(m, b+16, b+80, l2, l3)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I == 0 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	t = 8
	Fn9431(m, b+t, f+t)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	u = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(int32(19607884))
	Fn8591(m, b+80, 16968084, b+16)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = af
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	e = Fn12723(m, 112)
	a = m.M
	if e == 0 {
		goto h
	}
	T = 20
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	ag = *(*int64)(unsafe.Add(a, uint32(b)+65))
	*(*int64)(unsafe.Add(a, uint32(e)+9)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		f = h
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		f = h
		goto b
	}
	Fn2144(m, c)
	a = m.M
	f = h
	goto b
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if J == 3 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	switch K {
	default:
	case 2:
		goto l
	case 3:
		goto d
	}
	L = 0
	N = 2
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(N)
	g = Fn12722(m, 112)
	a = m.M
	if g == L {
		goto m
	}
	O = 32
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	P = 0
	Q = 3
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(Q)
	*(*int32)(unsafe.Add(a, _consts[114])) = g
d:
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q <= -1 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[114]))
	f = R
	goto b
l:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, w, b, x, y, i, z, A, d, j, k, B, C, D, E, l int32
	var F, G, H, c, I, n, o, J, K, L, N, g, O, P, Q, p int32
	var q, R, h, r, s, f, t, S, e, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, u, af, ag, ah int64
	_, _ = v, P
	v = 0
	w = m.G0
	b = w - 96
	m.G0 = b
	U = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = U
	x = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 95
	if x == 2 {
		l = 20512780
		goto e
	}
	y = 20512776
	i = b + 80
	z = 0
	A = m.G0
	d = A - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = z
	k = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	V = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
	C = *(*int32)(unsafe.Add(a, _consts[116]))
	if C != 2 {
		goto f
	}
	Fn4273(m, k)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = j
	E = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if E == D {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 32
	l = 20512780
e:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9338(m, b+16, F, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H != 1 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 96
	return
f:
	Fn8670(m, y, d+8)
	a = m.M
	goto c
h:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn9226(m, b+16, b+80, l2, l3)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I == 0 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	t = 8
	Fn9431(m, b+t, f+t)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	u = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(int32(19608200))
	Fn8591(m, b+80, 16968084, b+16)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = af
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	e = Fn12723(m, 112)
	a = m.M
	if e == 0 {
		goto h
	}
	T = 21
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	ag = *(*int64)(unsafe.Add(a, uint32(b)+65))
	*(*int64)(unsafe.Add(a, uint32(e)+9)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		f = h
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		f = h
		goto b
	}
	Fn2144(m, c)
	a = m.M
	f = h
	goto b
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if J == 3 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	switch K {
	default:
	case 2:
		goto l
	case 3:
		goto d
	}
	L = 0
	N = 2
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(N)
	g = Fn12722(m, 112)
	a = m.M
	if g == L {
		goto m
	}
	O = 32
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	P = 0
	Q = 3
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(Q)
	*(*int32)(unsafe.Add(a, _consts[114])) = g
d:
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q <= -1 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[114]))
	f = R
	goto b
l:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, e, c, E, n, f, F, G, o, p, g, q, r, k int32
	var s, H, t, I, J, d, l, u, K, L, N, O, v, w, h, x int32
	var y, i, P, Q, z, R, S, T, U, V, j, A, B, W, X int32
	C = m.G0
	b = C - 48
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == 20150792 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[117]))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = e + 1
	if e == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = e
	if e != 0 {
		goto c
	}
	Fn2144(m, 20150792)
	a = m.M
c:
	c = b + 8
	E = m.G0
	n = 16
	f = E - n
	m.G0 = f
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if G&n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = o + 1
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
h:
	g = Fn12722(m, 8)
	a = m.M
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c))) = r
j:
	m.G0 = f + 16
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto m
	}
	m.T0[u].(func(*base.Module, int32))(m, l)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 0 {
		Fn12726(m, l)
		a = m.M
	}
a:
	h = Fn12723(m, 8)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 79
	*(*int32)(unsafe.Add(a, uint32(h))) = 19617022
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
b:
	m.G0 = b + 48
	return
o:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch P + -4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
d:
	j = Fn12723(m, 8)
	a = m.M
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 79
	*(*int32)(unsafe.Add(a, uint32(j))) = 19617022
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto b
l:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	if N < O {
		goto r
	}
	Fn8601(m, d)
	a = m.M
	goto a
e:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(l1 == 20150616))
	goto b
i:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	s = Fn3114(m, l1, f+12)
	a = m.M
	if s == k {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = k
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto j
s:
	Fn8616(m, b+16)
	a = m.M
	t = 1
	goto t
r:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
u:
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(W)
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	goto b
q:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if U^1869771365|(V^114) == 0 {
		goto u
	}
	goto d
p:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q == 1701736302 {
		z = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(z)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R != 1852989815 {
		goto d
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(S)
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	goto b
}
func Fn9700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, A, G, e, H, B, ay, f, C, az, aA, aB, I, J, g int32
	var aC, K, L, aD, N, aE, O, P, aF, Q, R, S, aG, n, T, U int32
	var V, r, s, o, aH, W, aI, aJ, X, h, aK, aL, aM, aN, i, Y int32
	var Z, aO, aP, aQ, aR, t, aa, aS, ab, c, aT, j, u, ac, ad, k int32
	var ae, af, D, aU, p, v, w, aV, ag, ah, ai, d, aj, ak, x, al int32
	var am, an, l, ao, ap, E, aW, q, y, z, aX, aq, ar, as, aY, aZ int32
	var F, at, au int32
	var a0, a1, a2, a3, av, a4, a5, a6, a7, a8, aw, a9 int64
	_ = aF
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 20088962
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	if l1 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 0
	e = Fn3050(m, 20088962, 5, 1, G, G)
	a = m.M
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	H = 16
	B = b + H
	ay = m.G0
	f = ay - H
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if C == 20193232 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if az&536870912 != 0 {
		goto b
	}
	aA = Fn2627(m, C, 20193232)
	a = m.M
	if aA != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	o = -1
e:
	m.G0 = f + 16
	if o < 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto n
	}
	W = 0
o:
	d = W
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	if 0 <= o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = b + 40
	a5 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
a:
	m.G0 = b + 80
	return
q:
	Fn8570(m, h)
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
k:
	av = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av | base.I64_extend_i32_u(b)
	ad = 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av | base.I64_extend_i32_u(b+ad)
	k = l0 + ad
	ae = 16787275
	af = 16
	D = b + af
	aU = m.G0
	p = aU - af
	m.G0 = p
	if D&1 == 0 {
		goto r
	}
	v = Fn12722(m, 8)
	a = m.M
	if v == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = int32(uint32(D) >> 1)
	ag = 19578072
	ah = v
t:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ai)
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
m:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	X = aJ + 88
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aI
	if h == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, _consts[106]))
	if aL == 2 {
		goto v
	}
	aM = 0
	aN = m.G0
	i = aN - 16
	m.G0 = i
	Y = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = aM
	Z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 79
	aO = *(*int32)(unsafe.Add(a, _consts[106]))
	if aO != 2 {
		goto w
	}
	Fn4273(m, Z)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = Y
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aQ == aP {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 16
v:
	aR = *(*int32)(unsafe.Add(a, _consts[107]))
	if aK == aR {
		goto q
	}
	t = b + 40
	aa = 0
	aS = m.G0
	ab = 48
	c = aS - ab
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aa)
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aT)
	Fn11411(m, c+36, c+47)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = a3
	m.G0 = c + ab
	d = h
	goto f
b:
	aB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aB != 20225472 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if I != -1 {
		S = I
		goto i
	}
x:
	J = Fn2165(m, e)
	a = m.M
	if J != -1 {
		S = J
		goto i
	}
	g = Fn4125(m)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	if aC == K {
		goto y
	}
	Fn4105(m, g)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	o = -1
	goto e
i:
	aG = Fn1781(m, A, e, S, f+12)
	a = m.M
	if aG != -3 {
		goto z
	}
	r = 0
	s = -1
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	o = s
	goto e
y:
	L = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if L != 20193232 {
		goto A
	}
	O = 17036955
	P = K
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	aF = Fn4103(m, P, O, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
A:
	aD = Fn2627(m, L, 20193232)
	a = m.M
	if aD != 0 {
		goto C
	}
	N = 17036996
D:
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	O = N
	P = aE
	goto B
C:
	N = 17036955
	goto D
z:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		T = 0
		r = T
		s = T
		goto d
	}
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		r = n
		s = U
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	r = n
	s = U
	goto d
n:
	W = aH
	goto o
u:
	j = b + 40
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
w:
	Fn11406(m, i+4)
	a = m.M
	goto h
F:
	d = h
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ac)
	goto F
G:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8591(m, p+4, ae, D)
	a = m.M
	w = Fn12722(m, 12)
	a = m.M
	if w == 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aV
	a4 = *(*int64)(unsafe.Add(a, uint32(p)+4))
	*(*int64)(unsafe.Add(a, uint32(w))) = a4
	ag = 19577000
	ah = w
	goto t
p:
	if d == 0 {
		goto H
	}
	if d == 20198636 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al < 1073741824 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	if 1073741823 < F {
		goto a
	}
	au = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
I:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[92]))
	F = aZ
	at = aY
	goto j
H:
	aw = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw | base.I64_extend_i32_u(b)
	an = 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw | base.I64_extend_i32_u(b+an)
	l = l0 + an
	ao = 16787275
	ap = 16
	E = b + ap
	aW = m.G0
	q = aW - ap
	m.G0 = q
	if E&1 == 0 {
		goto K
	}
	y = Fn12722(m, 8)
	a = m.M
	if y == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = int32(uint32(E) >> 1)
	aq = 19578072
	ar = y
M:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(as)
	m.G0 = q + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
J:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	F = am
	at = d
	goto j
N:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8591(m, q+4, ao, E)
	a = m.M
	z = Fn12722(m, 12)
	a = m.M
	if z == 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aX
	a9 = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(z))) = a9
	aq = 19577000
	ar = z
	goto M
}
func Fn9818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, k, h, s, i, t, u, j, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, d, l, I, J, K, L, N, O, c int32
	var n, P, o, p, q, e, Q, R, S, T, U, V, W, X, Y, f int32
	var Z, aa int64
	r = m.G0
	b = r - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + k
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19614408, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if t != 0 {
		c = k
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u&128 != 0 {
		goto d
	}
	j = 1
	v = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630303, 3)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19595868, 6)
	a = m.M
	if z != 0 {
		c = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19776222, 2)
	a = m.M
	if D != 0 {
		c = j
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 0 {
		goto e
	}
	F = Fn8815(m, l1, 19642217, 5)
	a = m.M
	c = F
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	P = Fn8678(m, b+8, 19600150, 21, b+4, 4688)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = o | p
	if o != n {
		f = q
		goto b
	}
	if p&1 != 0 {
		f = q
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if Q&128 != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630533, 2)
	a = m.M
	f = U
b:
	m.G0 = b + 48
	return f & 1
d:
	H = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630306, 3)
	a = m.M
	if H != 0 {
		c = 1
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	I = Fn9216(m, l, 19595868, 6)
	a = m.M
	if I != 0 {
		c = d
		goto a
	}
	J = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if J != 0 {
		c = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K != 1 {
		goto g
	}
	L = Fn8815(m, b+32, 19642222, 4)
	a = m.M
	if L == 0 {
		goto c
	}
	c = d
	goto a
e:
	G = Fn8815(m, l1, 19642222, 4)
	a = m.M
	c = G
	goto a
c:
	O = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	c = O
	goto a
g:
	N = Fn8815(m, b+32, 19642217, 5)
	a = m.M
	if N != 0 {
		c = d
		goto a
	}
	goto c
f:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 19774971, 1)
	a = m.M
	f = Y
	goto b
}
func Fn9823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, k, h, s, i, t, u, j, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, d, l, I, J, K, L, N, O, c int32
	var n, P, o, p, q, e, Q, R, S, T, U, V, W, X, Y, f int32
	var Z, aa int64
	r = m.G0
	b = r - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + k
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19613691, 14)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if t != 0 {
		c = k
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u&128 != 0 {
		goto d
	}
	j = 1
	v = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630303, 3)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19595868, 6)
	a = m.M
	if z != 0 {
		c = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19776222, 2)
	a = m.M
	if D != 0 {
		c = j
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 0 {
		goto e
	}
	F = Fn8815(m, l1, 19642217, 5)
	a = m.M
	c = F
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	P = Fn8678(m, b+8, 19582424, 13, b+4, 4688)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = o | p
	if o != n {
		f = q
		goto b
	}
	if p&1 != 0 {
		f = q
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if Q&128 != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630533, 2)
	a = m.M
	f = U
b:
	m.G0 = b + 48
	return f & 1
d:
	H = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630306, 3)
	a = m.M
	if H != 0 {
		c = 1
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	I = Fn9216(m, l, 19595868, 6)
	a = m.M
	if I != 0 {
		c = d
		goto a
	}
	J = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if J != 0 {
		c = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K != 1 {
		goto g
	}
	L = Fn8815(m, b+32, 19642222, 4)
	a = m.M
	if L == 0 {
		goto c
	}
	c = d
	goto a
e:
	G = Fn8815(m, l1, 19642222, 4)
	a = m.M
	c = G
	goto a
c:
	O = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	c = O
	goto a
g:
	N = Fn8815(m, b+32, 19642217, 5)
	a = m.M
	if N != 0 {
		c = d
		goto a
	}
	goto c
f:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 19774971, 1)
	a = m.M
	f = Y
	goto b
}
func Fn9849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, k, h, s, i, t, u, j, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, d, l, I, J, K, L, N, O, c int32
	var n, P, o, p, q, e, Q, R, S, T, U, V, W, X, Y, f int32
	var Z, aa int64
	r = m.G0
	b = r - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + k
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19613032, 14)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if t != 0 {
		c = k
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u&128 != 0 {
		goto d
	}
	j = 1
	v = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630303, 3)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19595868, 6)
	a = m.M
	if z != 0 {
		c = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19776222, 2)
	a = m.M
	if D != 0 {
		c = j
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 0 {
		goto e
	}
	F = Fn8815(m, l1, 19642217, 5)
	a = m.M
	c = F
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	P = Fn8678(m, b+8, 19597510, 10, b+4, 4840)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = o | p
	if o != n {
		f = q
		goto b
	}
	if p&1 != 0 {
		f = q
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if Q&128 != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630533, 2)
	a = m.M
	f = U
b:
	m.G0 = b + 48
	return f & 1
d:
	H = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630306, 3)
	a = m.M
	if H != 0 {
		c = 1
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	I = Fn9216(m, l, 19595868, 6)
	a = m.M
	if I != 0 {
		c = d
		goto a
	}
	J = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if J != 0 {
		c = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K != 1 {
		goto g
	}
	L = Fn8815(m, b+32, 19642222, 4)
	a = m.M
	if L == 0 {
		goto c
	}
	c = d
	goto a
e:
	G = Fn8815(m, l1, 19642222, 4)
	a = m.M
	c = G
	goto a
c:
	O = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	c = O
	goto a
g:
	N = Fn8815(m, b+32, 19642217, 5)
	a = m.M
	if N != 0 {
		c = d
		goto a
	}
	goto c
f:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 19774971, 1)
	a = m.M
	f = Y
	goto b
}
func Fn9869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, h, r, i, s, t, j, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, d, k, H, I, J, K, L, N, c, l int32
	var O, n, o, p, e, P, Q, R, S, T, U, V, W, X, f int32
	var Y, Z int64
	q = m.G0
	b = q - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19616196, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if s != 0 {
		c = 1
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto d
	}
	j = 1
	u = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630303, 3)
	a = m.M
	if u != 0 {
		c = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19595868, 6)
	a = m.M
	if y != 0 {
		c = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19776222, 2)
	a = m.M
	if C != 0 {
		c = j
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if D != 0 {
		goto e
	}
	E = Fn8815(m, l1, 19642217, 5)
	a = m.M
	c = E
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	O = Fn8678(m, b+8, 19601385, 7, b+4, 4842)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	p = n | o
	if n != l {
		f = p
		goto b
	}
	if o&1 != 0 {
		f = p
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if P&128 != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630533, 2)
	a = m.M
	f = T
b:
	m.G0 = b + 48
	return f & 1
d:
	G = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630306, 3)
	a = m.M
	if G != 0 {
		c = 1
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	k = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	H = Fn9216(m, k, 19595868, 6)
	a = m.M
	if H != 0 {
		c = d
		goto a
	}
	I = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if I != 0 {
		c = d
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if J != 1 {
		goto g
	}
	K = Fn8815(m, b+32, 19642222, 4)
	a = m.M
	if K == 0 {
		goto c
	}
	c = d
	goto a
e:
	F = Fn8815(m, l1, 19642222, 4)
	a = m.M
	c = F
	goto a
c:
	N = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	c = N
	goto a
g:
	L = Fn8815(m, b+32, 19642217, 5)
	a = m.M
	if L != 0 {
		c = d
		goto a
	}
	goto c
f:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19774971, 1)
	a = m.M
	f = X
	goto b
}
func Fn9892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, r, s, f, t, g, B, C, u, D, d, E, F, G, e int32
	var H, h, i, j, I, k, v, l, J, K, L, N, O, n, o, p int32
	var P, q, w, x, Q, R, S, T, U, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(t)+12))
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19618088, 2)
	a = m.M
	if B != 0 {
		c = s
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C&128 != 0 {
		goto d
	}
	u = 1
	D = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, u)
	a = m.M
	if D != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = r
	p = 9
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(P)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	Q = Fn9165(m, l1, x, 20106596, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if Q != 0 {
		c = x
		goto a
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19775928, 1)
	a = m.M
	c = U
a:
	m.G0 = b + 48
	return c
d:
	F = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if F != 0 {
		c = s
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = r
	j = 9
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(I)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	J = Fn9165(m, b+24, l, 20106596, 2, b+40+k+-1, 9-k)
	a = m.M
	if J != 0 {
		c = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19630309, 2)
	a = m.M
	if O != 0 {
		c = l
		goto a
	}
	goto g
e:
	E = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(E)
	n = d | 150994944
	goto b
h:
	H = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(H)
	h = e | 150994944
	goto c
}
func Fn9961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, n, f, o, h, w, i, g, x, j, p, y, z, A, q int32
	var k, B, r, C, D, E, F, G, H, s, I, J, K, L, N, O int32
	var P, Q, R, S, T, c int32
	var U, l int64
	var d, t, e, u float64
	v = m.G0
	b = v - 32
	m.G0 = b
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	if U != 1 {
		goto e
	}
	n = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	w = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20102547, 4)
	a = m.M
	if w != 0 {
		c = n
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&8388608 != 0 {
		goto f
	}
	g = 1
	x = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, g)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	j = i & 2097152
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if i&268435456 != 0 {
		goto g
	}
	t = base.F64_abs(d)
	if base.F64_ge(t, float64(1e+16)) != 0 {
		goto h
	}
	if base.F64_ne(d, float64(0))&base.F64_lt(t, float64(0.0001)) == 0 {
		goto i
	}
h:
	p = 0
	y = Fn9899(m, l1, d, base.B2i32(j != p))
	a = m.M
	if y == p {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	c = 1
	goto a
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19775928, 1)
	a = m.M
	c = T
	goto a
g:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	P = Fn9390(m, l1, d, base.B2i32(j != 0), O)
	a = m.M
	if P != 0 {
		c = g
		goto a
	}
	goto b
e:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 20102543, 4)
	a = m.M
	c = N
	goto a
i:
	s = 1
	I = Fn9185(m, l1, d, base.B2i32(j != 0), s)
	a = m.M
	if I != 0 {
		c = s
		goto a
	}
	goto b
f:
	z = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if z != 0 {
		c = n
		goto a
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	q = base.I32_wrap_i64(l)
	k = q & 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if q&268435456 != 0 {
		goto j
	}
	u = base.F64_abs(e)
	if base.F64_ge(u, float64(1e+16)) != 0 {
		goto k
	}
	if base.F64_ne(e, float64(0))&base.F64_lt(u, float64(0.0001)) == 0 {
		goto l
	}
k:
	B = Fn9899(m, b+16, e, base.B2i32(k != 0))
	a = m.M
	if B != 0 {
		goto c
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19630309, 2)
	a = m.M
	if H == 0 {
		goto b
	}
	c = 1
	goto a
j:
	D = Fn9390(m, b+16, e, base.B2i32(k != 0), base.I32_wrap_i64(int64(uint64(l)>>48)))
	a = m.M
	if D != 0 {
		goto c
	}
	goto d
l:
	r = 0
	C = Fn9185(m, b+16, e, base.B2i32(k != r), 1)
	a = m.M
	if C == r {
		goto d
	}
	goto c
	goto c
}
func Fn10028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, v, b, w, x, i, y, z, d, j, k, A, B, C, D, l int32
	var E, F, G, c, H, n, o, f, I, p, q, g, r, s, h, e int32
	var J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, t, Y int64
	_ = u
	u = 0
	v = m.G0
	b = v - 96
	m.G0 = b
	K = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = K
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 95
	if w == 2 {
		l = 20509060
		goto d
	}
	x = 20509056
	i = b + 80
	y = 0
	z = m.G0
	d = z - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = y
	k = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	L = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	if B != 2 {
		goto e
	}
	Fn4273(m, k)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = j
	D = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if D == C {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 32
	l = 20509060
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9338(m, b+24, E, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G != 1 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 96
	return
e:
	Fn8670(m, x, d+8)
	a = m.M
	goto c
g:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn9804(m, b+24, b+20, l2, l3)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H == 0 {
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	e = Fn12723(m, 112)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 36
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	Y = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = Y
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	Fn8571(m, 1, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = 8
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9805(m, b+q, g+q)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	t = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(int32(19607876))
	Fn8591(m, b+68, 16968084, b+24)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		h = g
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		h = g
		goto b
	}
	Fn2144(m, c)
	a = m.M
	h = g
	goto b
h:
	f = Fn12723(m, 16)
	a = m.M
	if f == 0 {
		goto j
	}
	I = 0
	V = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	W = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	p = 16
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	h = I
	goto b
}
func Fn10092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, cV, cW, c, V, W, F, X, Y, g, Z, aa, G, h, s, k int32
	var cX, H, ab, ac, w, ad, ae, af, cY, cZ, I, J, K, ag, ah, ai int32
	var aj, ak, L, al, am, i, c0, an, c1, N, c2, c3, O int32
	var c4, d, c5, P, c6, c7, ao, c8, ap, c9, da, n, aq, ar, as, at int64
	var au, av, db, aw, b, ax, dc, ay, az, e, aA, aB, aC, dd, aD, aE int64
	var de, aF, aG, aH, aI, aJ, df, aK, aL, dg, aM, aN, aO, aP, aQ, dh int64
	var aR, aS, di, aT, aU, aV, aW, aX, dj, aY, aZ, dk, a0, a1, a2, a3 int64
	var a4, dl, a5, a6, dm, a7, a8, a9, ba, bb, bc, bd, be, bf, t, bg int64
	var bh, bi, bj, dn, bk, f, bl, do, bm, bn, l, bo, bp, bq, dp, br int64
	var bs, dq, bt, bu, bv, bw, bx, dr, by, bz, ds, bA, bB, bC, bD, bE int64
	var dt, bF, bG, du, bH, bI, bJ, bK, bL, bM, bN, j, dv, bO, o, bP int64
	var dw, bQ, bR, x, bS, bT, bU, dx, bV, bW, dy, bX, bY, bZ, b0, b1 int64
	var dz, b2, p, b3, dA, b4, b5, y, b6, b7, b8, dB, b9, ca, dC, cb int64
	var cc, cd, ce, cf, dD, cg, q, ch, dE, ci, cj, z, ck, cl, cm, dF int64
	var cn, co, dG, cp, cq, cr, cs, ct, dH, cu, r, cv, dI, cw, cx, A int64
	var cy, cz, dJ, cA, cB, dK, cC, cD, cE, cF, B, C, D, dL, dM, dN int64
	var dO, dP, dQ, dR, u, v, Q, cG, cH, cI, cJ, cK, R, cL, S, cM int64
	var cN, cO, cP, cQ, cR, T, cS, cT, E, cU int64
	_ = cW
	U = 0
	cV = *(*int32)(unsafe.Add(a, _consts[122]))
	if cV == U {
		O = U
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, _consts[123]))
	d = base.I64_rotr(c4, base.I64_extend_i32_u(l1))
	if uint32(l1) < 17 {
		goto e
	}
	cW = 20539552
	c5 = *(*int64)(unsafe.Add(a, _consts[124]))
	P = c5 + d
	if 128 < uint32(l1) {
		goto f
	}
	c6 = *(*int64)(unsafe.Add(a, _consts[125]))
	h = l0
	s = l1
	bM = d
	bN = P
	j = c6
g:
	k = h + s
	dv = *(*int64)(unsafe.Add(a, uint32(k+-8)))
	bO = dv ^ j
	o = 32
	bP = int64(uint64(bO) >> (uint(o) % 64))
	dw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bQ = dw ^ bN
	bR = int64(uint64(bQ) >> (uint(o) % 64))
	x = 4294967295
	bS = bO & x
	bT = bQ & x
	bU = bP*bR ^ bS*bT ^ base.I64_rotl(bS*bR^bP*bT, o)
	dx = *(*int64)(unsafe.Add(a, uint32(k+-16)))
	bV = j ^ dx
	bW = int64(uint64(bV) >> (uint(o) % 64))
	dy = *(*int64)(unsafe.Add(a, uint32(h)))
	bX = dy ^ bM
	bY = int64(uint64(bX) >> (uint(o) % 64))
	bZ = bV & x
	b0 = bX & x
	b1 = bW*bY ^ bZ*b0 ^ base.I64_rotl(bZ*bY^bW*b0, o)
	if uint32(s) <= 31 {
		B = b1
		C = bU
		goto b
	}
	dz = *(*int64)(unsafe.Add(a, uint32(k+-24)))
	b2 = dz ^ j
	p = 32
	b3 = int64(uint64(b2) >> (uint(p) % 64))
	dA = *(*int64)(unsafe.Add(a, uint32(h)+24))
	b4 = dA ^ bU
	b5 = int64(uint64(b4) >> (uint(p) % 64))
	y = 4294967295
	b6 = b2 & y
	b7 = b4 & y
	b8 = b3*b5 ^ b6*b7 ^ base.I64_rotl(b6*b5^b3*b7, p)
	dB = *(*int64)(unsafe.Add(a, uint32(k+-32)))
	b9 = dB ^ j
	ca = int64(uint64(b9) >> (uint(p) % 64))
	dC = *(*int64)(unsafe.Add(a, uint32(h)+16))
	cb = dC ^ b1
	cc = int64(uint64(cb) >> (uint(p) % 64))
	cd = b9 & y
	ce = cb & y
	cf = ca*cc ^ cd*ce ^ base.I64_rotl(cd*cc^ca*ce, p)
	if uint32(s) < 64 {
		B = cf
		C = b8
		goto b
	}
	dD = *(*int64)(unsafe.Add(a, uint32(k+-40)))
	cg = dD ^ j
	q = 32
	ch = int64(uint64(cg) >> (uint(q) % 64))
	dE = *(*int64)(unsafe.Add(a, uint32(h)+40))
	ci = dE ^ b8
	cj = int64(uint64(ci) >> (uint(q) % 64))
	z = 4294967295
	ck = cg & z
	cl = ci & z
	cm = ch*cj ^ ck*cl ^ base.I64_rotl(ck*cj^ch*cl, q)
	dF = *(*int64)(unsafe.Add(a, uint32(k+-48)))
	cn = dF ^ j
	co = int64(uint64(cn) >> (uint(q) % 64))
	dG = *(*int64)(unsafe.Add(a, uint32(h)+32))
	cp = dG ^ cf
	cq = int64(uint64(cp) >> (uint(q) % 64))
	cr = cn & z
	cs = cp & z
	ct = co*cq ^ cr*cs ^ base.I64_rotl(cr*cq^co*cs, q)
	if uint32(s) < 96 {
		B = ct
		C = cm
		goto b
	}
	dH = *(*int64)(unsafe.Add(a, uint32(k+-56)))
	cu = dH ^ j
	r = 32
	cv = int64(uint64(cu) >> (uint(r) % 64))
	dI = *(*int64)(unsafe.Add(a, uint32(h)+56))
	cw = dI ^ cm
	cx = int64(uint64(cw) >> (uint(r) % 64))
	A = 4294967295
	cy = cu & A
	cz = cw & A
	dJ = *(*int64)(unsafe.Add(a, uint32(k+-64)))
	cA = dJ ^ j
	cB = int64(uint64(cA) >> (uint(r) % 64))
	dK = *(*int64)(unsafe.Add(a, uint32(h)+48))
	cC = dK ^ ct
	cD = int64(uint64(cC) >> (uint(r) % 64))
	cE = cA & A
	cF = cC & A
	B = cB*cD ^ cE*cF ^ base.I64_rotl(cE*cD^cB*cF, r)
	C = cv*cx ^ cy*cz ^ base.I64_rotl(cy*cx^cv*cz, r)
b:
	R = B ^ C
h:
	cX = 0
	H = *(*int32)(unsafe.Add(a, _consts[126]))
	cL = *(*int64)(unsafe.Add(a, _consts[125]))
	S = 32
	cM = int64(uint64(cL) >> (uint(S) % 64))
	cN = int64(uint64(R) >> (uint(S) % 64))
	cO = 4294967295
	cP = cL & cO
	cQ = R&cO ^ 255
	cR = cM*cN ^ cP*cQ ^ int64(uint64(cP*cN^cM*cQ)>>(uint(S)%64))
	ab = *(*int32)(unsafe.Add(a, _consts[127]))
	ac = cX
	w = H & base.I32_wrap_i64(cR)
i:
	T = *(*int64)(unsafe.Add(a, uint32(ab+w)))
	cS = T ^ int64(uint64(cR)>>25)&127*72340172838076673
	cT = (cS ^ -1) & (cS + -72340172838076673) & -9187201950435737472
	if cT == 0 {
		goto j
	}
	E = cT
k:
	ad = 3
	ae = ab - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(E)))>>(uint(ad)%32))+w)&H<<(uint(ad)%32)
	af = *(*int32)(unsafe.Add(a, uint32(ae+-8)))
	cY = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if l1 != cY {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af+4)))
	I = 0
	if l1 == I {
		L = I
		goto d
	}
	J = l0
	K = cZ
	ag = l1
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ah != ai {
		goto n
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		J = J + aj
		K = K + aj
		ag = ak
		goto m
	}
	L = I
d:
	if L == 0 {
		goto o
	}
l:
	cU = (E + -1) & E
	if base.B2i32(cU == 0) == 0 {
		E = cU
		goto k
	}
j:
	al = 0
	if base.B2i32(T&(T<<1)&-9187201950435737472 == 0) == al {
		O = al
		goto a
	}
	am = ac + 8
	ac = am
	w = (w + am) & H
	goto i
a:
	return O
e:
	D = *(*int64)(unsafe.Add(a, _consts[124]))
	if 7 < uint32(l1) {
		goto p
	}
	if 3 < uint32(l1) {
		goto q
	}
	if l1 == 0 {
		u = d
		v = D
		goto c
	}
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(l0+l1+-1))))
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>1)))))
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = d ^ dN
	v = dL<<8 | dM ^ D
c:
	Q = 32
	cG = int64(uint64(u) >> (uint(Q) % 64))
	cH = int64(uint64(v) >> (uint(Q) % 64))
	cI = 4294967295
	cJ = u & cI
	cK = v & cI
	R = cG*cH ^ cJ*cK ^ base.I64_rotl(cG*cK^cJ*cH, Q)
	goto h
f:
	c7 = *(*int64)(unsafe.Add(a, _consts[128]))
	ao = c7 + d
	c8 = *(*int64)(unsafe.Add(a, _consts[129]))
	ap = c8 + d
	if uint32(l1) <= 256 {
		X = l0
		Y = l1
		bc = d
		bd = P
		be = ao
		bf = ap
		goto r
	}
	c9 = *(*int64)(unsafe.Add(a, _consts[130]))
	da = *(*int64)(unsafe.Add(a, _consts[131]))
	n = *(*int64)(unsafe.Add(a, _consts[125]))
	c = l0
	V = l1
	aq = d
	ar = P
	as = ao
	at = ap
	au = c9 + d
	av = da + d
s:
	db = *(*int64)(unsafe.Add(a, uint32(c+88)))
	aw = db ^ n
	b = 32
	ax = int64(uint64(aw) >> (uint(b) % 64))
	dc = *(*int64)(unsafe.Add(a, uint32(c+40)))
	ay = dc ^ au
	az = int64(uint64(ay) >> (uint(b) % 64))
	e = 4294967295
	aA = aw & e
	aB = ay & e
	aC = ax*az ^ aA*aB ^ base.I64_rotl(aA*az^ax*aB, b)
	dd = *(*int64)(unsafe.Add(a, uint32(c+80)))
	aD = dd ^ n
	aE = int64(uint64(aD) >> (uint(b) % 64))
	de = *(*int64)(unsafe.Add(a, uint32(c+32)))
	aF = de ^ av
	aG = int64(uint64(aF) >> (uint(b) % 64))
	aH = aD & e
	aI = aF & e
	aJ = aE*aG ^ aH*aI ^ base.I64_rotl(aH*aG^aE*aI, b)
	df = *(*int64)(unsafe.Add(a, uint32(c+72)))
	aK = df ^ n
	aL = int64(uint64(aK) >> (uint(b) % 64))
	dg = *(*int64)(unsafe.Add(a, uint32(c+24)))
	aM = dg ^ as
	aN = int64(uint64(aM) >> (uint(b) % 64))
	aO = aK & e
	aP = aM & e
	aQ = aL*aN ^ aO*aP ^ base.I64_rotl(aO*aN^aL*aP, b)
	dh = *(*int64)(unsafe.Add(a, uint32(c+64)))
	aR = dh ^ n
	aS = int64(uint64(aR) >> (uint(b) % 64))
	di = *(*int64)(unsafe.Add(a, uint32(c+16)))
	aT = di ^ at
	aU = int64(uint64(aT) >> (uint(b) % 64))
	aV = aR & e
	aW = aT & e
	aX = aS*aU ^ aV*aW ^ base.I64_rotl(aV*aU^aS*aW, b)
	dj = *(*int64)(unsafe.Add(a, uint32(c+56)))
	aY = dj ^ n
	aZ = int64(uint64(aY) >> (uint(b) % 64))
	dk = *(*int64)(unsafe.Add(a, uint32(c+8)))
	a0 = dk ^ ar
	a1 = int64(uint64(a0) >> (uint(b) % 64))
	a2 = aY & e
	a3 = a0 & e
	a4 = aZ*a1 ^ a2*a3 ^ base.I64_rotl(a2*a1^aZ*a3, b)
	dl = *(*int64)(unsafe.Add(a, uint32(c+48)))
	a5 = n ^ dl
	a6 = int64(uint64(a5) >> (uint(b) % 64))
	dm = *(*int64)(unsafe.Add(a, uint32(c)))
	a7 = dm ^ aq
	a8 = int64(uint64(a7) >> (uint(b) % 64))
	a9 = a5 & e
	ba = a7 & e
	bb = a6*a8 ^ a9*ba ^ base.I64_rotl(a9*a8^a6*ba, b)
	W = c + 96
	F = V + -96
	if 256 < uint32(F) {
		c = W
		V = F
		aq = bb
		ar = a4
		as = aQ
		at = aX
		au = aC
		av = aJ
		goto s
	}
	X = W
	Y = F
	bc = aJ ^ bb
	bd = aC ^ a4
	be = aQ
	bf = aX
r:
	t = *(*int64)(unsafe.Add(a, _consts[125]))
	g = X
	Z = Y
	bg = bc
	bh = bd
	bi = be
	bj = bf
t:
	dn = *(*int64)(unsafe.Add(a, uint32(g+56)))
	bk = dn ^ t
	f = 32
	bl = int64(uint64(bk) >> (uint(f) % 64))
	do = *(*int64)(unsafe.Add(a, uint32(g+24)))
	bm = do ^ bi
	bn = int64(uint64(bm) >> (uint(f) % 64))
	l = 4294967295
	bo = bk & l
	bp = bm & l
	bq = bl*bn ^ bo*bp ^ base.I64_rotl(bo*bn^bl*bp, f)
	dp = *(*int64)(unsafe.Add(a, uint32(g+48)))
	br = dp ^ t
	bs = int64(uint64(br) >> (uint(f) % 64))
	dq = *(*int64)(unsafe.Add(a, uint32(g+16)))
	bt = dq ^ bj
	bu = int64(uint64(bt) >> (uint(f) % 64))
	bv = br & l
	bw = bt & l
	bx = bs*bu ^ bv*bw ^ base.I64_rotl(bv*bu^bs*bw, f)
	dr = *(*int64)(unsafe.Add(a, uint32(g+40)))
	by = dr ^ t
	bz = int64(uint64(by) >> (uint(f) % 64))
	ds = *(*int64)(unsafe.Add(a, uint32(g+8)))
	bA = ds ^ bh
	bB = int64(uint64(bA) >> (uint(f) % 64))
	bC = by & l
	bD = bA & l
	bE = bz*bB ^ bC*bD ^ base.I64_rotl(bC*bB^bz*bD, f)
	dt = *(*int64)(unsafe.Add(a, uint32(g+32)))
	bF = t ^ dt
	bG = int64(uint64(bF) >> (uint(f) % 64))
	du = *(*int64)(unsafe.Add(a, uint32(g)))
	bH = du ^ bg
	bI = int64(uint64(bH) >> (uint(f) % 64))
	bJ = bF & l
	bK = bH & l
	bL = bG*bI ^ bJ*bK ^ base.I64_rotl(bJ*bI^bG*bK, f)
	aa = g + 64
	G = Z + -64
	if 128 < uint32(G) {
		g = aa
		Z = G
		bg = bL
		bh = bE
		bi = bq
		bj = bx
		goto t
	}
	h = aa
	s = G
	bM = bx ^ bL
	bN = bq ^ bE
	j = t
	goto g
q:
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(l0+l1+-4))))
	u = d ^ dQ
	v = D ^ dR
	goto c
p:
	dO = *(*int64)(unsafe.Add(a, uint32(l0)))
	dP = *(*int64)(unsafe.Add(a, uint32(l0+l1+-8)))
	u = dO ^ d
	v = dP ^ D
	goto c
o:
	i = *(*int32)(unsafe.Add(a, uint32(ae+-4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	an = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(c0)+32)) = an
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = c1
	N = *(*int32)(unsafe.Add(a, _consts[132]))
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c2
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = i
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(c3)+28)) = i
	O = i
	goto a
n:
	L = ah - ai
	goto d
}
func Fn10246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, i, v, w, h, x, n, d, c, o, p, q, W, X int32
	var Y, r, y, z, A, g, Z, aa, ab, j, ac, ad, B, C, D, ae int32
	var af, s, ag, E, F, G, t, ah, H, e, I, ai, aj, k, ak, al int32
	var J, K, L, N, am, O, u, an, f, P, Q, ao, ap, l, aq, ar int32
	var R, S, T, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	_ = Y
	U = m.G0
	b = U - 144
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v == w {
		F = i
	} else {
		h = b + 32
		x = b + 132
		n = b + 128
		d = i
		c = v
		for {
			o = c + 72
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
			p = *(*int32)(unsafe.Add(a, uint32(c+56)))
			au = *(*int64)(unsafe.Add(a, uint32(c)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
			av = *(*int64)(unsafe.Add(a, uint32(c)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
			aw = *(*int64)(unsafe.Add(a, uint32(c)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
			ax = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
			ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
			az = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
			aA = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
			*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
			q = c + 60
			aB = *(*int64)(unsafe.Add(a, uint32(q)))
			*(*int64)(unsafe.Add(a, uint32(x))) = aB
			W = *(*int32)(unsafe.Add(a, uint32(c+68)))
			*(*int32)(unsafe.Add(a, uint32(x)+8)) = W
			X = *(*int32)(unsafe.Add(a, uint32(b)+88))
			if X != -2147483594 {
				aJ = *(*int64)(unsafe.Add(a, uint32(c)+48))
				*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
				aK = *(*int64)(unsafe.Add(a, uint32(c)+40))
				*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
				aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
				aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
				aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
				aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
				aP = *(*int64)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
				aQ = *(*int64)(unsafe.Add(a, uint32(q)))
				*(*int64)(unsafe.Add(a, uint32(b))) = aQ
				af = *(*int32)(unsafe.Add(a, uint32(q)+8))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
				s = p
			} else {
				Y = 0
				aC = *(*int64)(unsafe.Add(a, _consts[133]))
				*(*int64)(unsafe.Add(a, uint32(h))) = aC
				aD = *(*int64)(unsafe.Add(a, _consts[134]))
				*(*int64)(unsafe.Add(a, uint32(h)+8)) = aD
				aE = *(*int64)(unsafe.Add(a, _consts[135]))
				*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE
				aF = *(*int64)(unsafe.Add(a, _consts[136]))
				*(*int64)(unsafe.Add(a, uint32(h)+24)) = aF
				aG = *(*int64)(unsafe.Add(a, _consts[137]))
				*(*int64)(unsafe.Add(a, uint32(h)+32)) = aG
				aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
				aI = *(*int64)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
				Fn9357(m, b+88)
				a = m.M
				r = -1
				if p == r {
					s = r
				} else {
					y = *(*int32)(unsafe.Add(a, uint32(n)+4))
					z = *(*int32)(unsafe.Add(a, uint32(n)+8))
					if z == 0 {
					} else {
						A = z
						g = y
						for {
							Z = *(*int32)(unsafe.Add(a, uint32(g)))
							switch Z {
							case 0:
								aa = *(*int32)(unsafe.Add(a, uint32(g+4)))
								if aa == 0 {
								} else {
									ab = *(*int32)(unsafe.Add(a, uint32(g+8)))
									Fn12725(m, ab)
									a = m.M
								}
							case 1:
								j = *(*int32)(unsafe.Add(a, uint32(g+4)))
								ac = 0
								ad = *(*int32)(unsafe.Add(a, _consts[104]))
								if ac < ad {
									B = *(*int32)(unsafe.Add(a, uint32(j)))
									if 1073741823 < B {
									} else {
										C = B + -1
										*(*int32)(unsafe.Add(a, uint32(j))) = C
										if C != 0 {
										} else {
											Fn2144(m, j)
											a = m.M
										}
									}
								} else {
									Fn8601(m, j)
									a = m.M
								}
							default:
							}
							D = A + -1
							if D != 0 {
								A = D
								g = g + 16
								continue
							}
							break
							break
						}
					}
					ae = *(*int32)(unsafe.Add(a, uint32(n)))
					if ae == 0 {
					} else {
						Fn12725(m, y)
						a = m.M
					}
					s = r
				}
			}
			aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
			*(*int64)(unsafe.Add(a, uint32(d)+48)) = aR
			aS = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(d)+40)) = aS
			aT = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = aT
			aU = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
			aV = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV
			aW = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = aW
			aX = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(d))) = aX
			*(*int32)(unsafe.Add(a, uint32(d+56))) = s
			aY = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(d+60))) = aY
			ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(d+68))) = ag
			E = d + 72
			if o != w {
				d = E
				c = o
				continue
			}
			break
			break
		}
		F = E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 34359738368
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 34359738376
	ah = base.I32_div_u_s(G-t, int32(72))
	if G == t {
	} else {
		H = ah
		e = t
		for {
			Fn9357(m, e+16)
			a = m.M
			I = e + 56
			ai = *(*int32)(unsafe.Add(a, uint32(I)))
			if ai == -1 {
			} else {
				Fn9358(m, I)
				a = m.M
			}
			aj = *(*int32)(unsafe.Add(a, uint32(e)))
			if aj != -1 {
				Fn9645(m, e)
				a = m.M
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(e+4)))
				ak = 0
				al = *(*int32)(unsafe.Add(a, _consts[104]))
				if ak < al {
					J = *(*int32)(unsafe.Add(a, uint32(k)))
					if 1073741823 < J {
					} else {
						K = J + -1
						*(*int32)(unsafe.Add(a, uint32(k))) = K
						if K != 0 {
						} else {
							Fn2144(m, k)
							a = m.M
						}
					}
				} else {
					Fn8601(m, k)
					a = m.M
				}
			}
			L = H + -1
			if L != 0 {
				H = L
				e = e + 72
				continue
			}
			break
			break
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	N = 72
	am = base.I32_div_u_s(F-i, N)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = base.I32_div_u_s(O-u, N)
	if O == u {
	} else {
		f = u
		P = an
		for {
			Fn9357(m, f+16)
			a = m.M
			Q = f + 56
			ao = *(*int32)(unsafe.Add(a, uint32(Q)))
			if ao == -1 {
			} else {
				Fn9358(m, Q)
				a = m.M
			}
			ap = *(*int32)(unsafe.Add(a, uint32(f)))
			if ap != -1 {
				Fn9645(m, f)
				a = m.M
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(f+4)))
				aq = 0
				ar = *(*int32)(unsafe.Add(a, _consts[104]))
				if aq < ar {
					R = *(*int32)(unsafe.Add(a, uint32(l)))
					if 1073741823 < R {
					} else {
						S = R + -1
						*(*int32)(unsafe.Add(a, uint32(l))) = S
						if S != 0 {
						} else {
							Fn2144(m, l)
							a = m.M
						}
					}
				} else {
					Fn8601(m, l)
					a = m.M
				}
			}
			T = P + -1
			if T != 0 {
				f = f + 72
				P = T
				continue
			}
			break
			break
		}
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(l1)))
		Fn12725(m, at)
		a = m.M
	}
	m.G0 = b + 144
	return
}
func Fn10315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, e, H, q, r, s, I, J, t, K, L, u, j, N, O int32
	var P, Q, g, v, w, R, S, T, U, k, x, V, y, c, W, h int32
	var l, z, n, X, A, i, f, Y, o, p, d, B, C, D, E, F int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	G = m.G0
	b = G - 96
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if q < 0 {
		goto e
	}
	r = 20217284
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		i = r
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s + 1
	i = r
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto f
	}
	p = 1
c:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
h:
	C = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483563
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if q < D {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
a:
	m.G0 = b + 96
	return
g:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Fn589(m, J, e, I)
	a = m.M
	if -1 < t {
		goto j
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	u = L + 88
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	if j == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, _consts[106]))
	if O == 2 {
		goto l
	}
	P = 0
	Q = m.G0
	g = Q - 16
	m.G0 = g
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = P
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 95
	R = *(*int32)(unsafe.Add(a, _consts[106]))
	if R != 2 {
		goto m
	}
	Fn4273(m, w)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = v
	T = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if T == S {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = g + 16
l:
	U = *(*int32)(unsafe.Add(a, _consts[107]))
	if N == U {
		goto n
	}
	k = b + 56
	x = 0
	V = m.G0
	y = 48
	c = V - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(W)
	Fn11411(m, c+36, c+47)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ac
	m.G0 = c + y
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = b + 56
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ak
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = X
	goto a
n:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if t != 1 {
		i = l2
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
k:
	h = b + 56
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11406(m, g+4)
	a = m.M
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	goto o
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = Fn12723(m, f)
	a = m.M
	if o == 0 {
		goto i
	}
	if f == 0 {
		p = o
		goto c
	}
	base.MemoryCopy(m, o, Y, f)
	p = o
	goto c
}
func Fn10319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, c, f, d, g, p, e, h int32
	var q, r, s, t, i, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K int64
	j = m.G0
	b = j - 128
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn10267(m, l0, n+8, l2, l3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == -1 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	if base.I32_wrap_i64(i) != 3 {
		goto c
	}
	Fn10456(m, b+88, l1, 0, b, l3)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if f == -1 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	Fn9637(m, b+8)
	a = m.M
a:
	m.G0 = b + 128
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	Fn9637(m, b+48)
	a = m.M
	goto a
f:
	Fn10456(m, b+88, l1, 0, b, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if h == -1 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	Fn9637(m, b+48)
	a = m.M
	goto a
h:
	Fn8672(m, 19631636, 43, 19580524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	switch p {
	default:
		goto a
	case 1:
		goto e
	case 2:
		goto f
	}
b:
	Fn10456(m, b+88, l1, 0, b, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g == -1 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto a
d:
	if c == 0 {
		goto a
	}
	Fn9637(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
i:
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto a
g:
	if e == 0 {
		goto a
	}
	Fn9637(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
}
func Fn10334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, i, A, B, af, ag, ah, ai, aj, ak, C, al int32
	var am, e, D, E, an, ao, ap, aq, F, ar, as, at, j, G, f, au int32
	var av, H, q, aw, ax, ay, az, k, I, J, aA, aB, aC, aD, r, K int32
	var aE, L, c, aF, l, s, N, O, P, aG, Q, R, t, aH, aI, n int32
	var g, y, aJ, d, aK, aL, o, aM, u, S, T, U, h, p, v, aN int32
	var aO, aP, w, V, W, X, x, Y, Z, aa, z int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	_ = ai
	ab = m.G0
	b = ab - 64
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, _consts[138]))
	if ac == 2 {
		goto m
	}
	ad = 0
	ae = m.G0
	i = ae - 16
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ad
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 63
	af = *(*int32)(unsafe.Add(a, _consts[138]))
	if af != 2 {
		goto n
	}
	Fn4273(m, B)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = A
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if ah == ag {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = i + 16
m:
	ai = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aj = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if aj == 2 {
		F = 20506948
		goto o
	}
	ak = 20506944
	C = b + 4
	al = 0
	am = m.G0
	e = am - 32
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = al
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	an = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	aR = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	ao = *(*int32)(unsafe.Add(a, _consts[140]))
	if ao != 2 {
		goto p
	}
	Fn4273(m, E)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = D
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aq == ap {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 32
	F = 20506948
o:
	ar = *(*int32)(unsafe.Add(a, _consts[141]))
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	f = Fn873(m, as, b+4, -2147483645, 0)
	a = m.M
	if f != 0 {
		goto f
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	H = av + 88
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	if q == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ax = *(*int32)(unsafe.Add(a, _consts[106]))
	if ax == 2 {
		goto s
	}
	ay = 0
	az = m.G0
	k = az - 16
	m.G0 = k
	I = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ay
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 63
	aA = *(*int32)(unsafe.Add(a, _consts[106]))
	if aA != 2 {
		goto t
	}
	Fn4273(m, J)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = I
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aC == aB {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = k + 16
s:
	aD = *(*int32)(unsafe.Add(a, _consts[107]))
	if aw == aD {
		goto u
	}
	r = b + 24
	K = 0
	aE = m.G0
	L = 48
	c = aE - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(K)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aF)
	Fn11411(m, c+36, c+47)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = aV
	m.G0 = c + L
f:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	if f == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, _consts[141]))
	if f != aG {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	z = aa
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 64
	return
n:
	Fn8595(m, i+4)
	a = m.M
	goto d
p:
	Fn8670(m, ak, e+8)
	a = m.M
	goto e
u:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = b + 24
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto x
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11406(m, k+4)
	a = m.M
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(N)
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	z = 0
	goto i
w:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = aI
	g = f
	y = aH << 4
z:
	if y == 0 {
		goto y
	}
	aJ = m.G0
	d = aJ - 96
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+87)))
	if aL&16 != 0 {
		x = 0
		goto j
	}
	o = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < o {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = o + 1
	if o == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = o
	if o != 0 {
		goto b
	}
	Fn2144(m, 20225472)
	a = m.M
b:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	switch aM {
	default:
	case 1:
		goto A
	case 2:
		goto B
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		h = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
	h = u
c:
	p = Fn504(m, g, h)
	a = m.M
	if p == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	V = 0
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
k:
	if p != 0 {
		x = p
		goto j
	}
	Fn8816(m, d+8)
	a = m.M
	x = p
j:
	m.G0 = d + 96
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	if x != 0 {
		n = n + 16
		g = x
		y = y + -16
		goto z
	}
	goto a
v:
	t = b + 24
	aW = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	z = 1
	goto i
E:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+4)))
	U = Fn1669(m, 0-a1)
	a = m.M
	if U == 0 {
		goto F
	}
	h = U
	goto c
A:
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+4)))
	T = Fn1650(m, a0)
	a = m.M
	if T != 0 {
		h = T
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aO = *(*int32)(unsafe.Add(a, _consts[106]))
	if aO == 2 {
		goto H
	}
	Fn8564(m, d+95)
	a = m.M
H:
	aP = *(*int32)(unsafe.Add(a, _consts[107]))
	if aN == aP {
		goto E
	}
	Fn8565(m, d+56, v)
	a = m.M
I:
	w = d + 56
	a2 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a5
	V = 1
	goto D
G:
	Fn8566(m, d+56)
	a = m.M
	goto I
}
func Fn10582(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var aj, b, s, c, O, P, ak, al, i, am, j, k, t, Q, f, R int32
	var an, u, v, w, x, S, y, T, U, ao, z, d, V, W, ap, aq int32
	var l, ar, n, o, A, X, g, Y, as, B, C, D, E, Z, F, aa int32
	var ab, at, G, e, ac, ad, au, av, p, aw, q, r, H, ae, h, af int32
	var ax, I, J, K, L, ag, N, ah, ai, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ int64
	var aR, aS, aT float64
	_, _, _ = ao, at, ay
	aj = m.G0
	b = aj - 96
	m.G0 = b
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto n
	}
	s = Fn12723(m, 72)
	a = m.M
	if s == 0 {
		goto o
	}
	c = b + 80
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O < 0 {
		goto p
	}
	P = 3
q:
	switch P {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	U = b + 8
	Fn10560(m, U, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	ao = 0
	aA = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	base.MemoryCopy(m, s, U, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = b + 96
	return
y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if base.F64_ne(base.F64_sub(l2, base.F64_trunc(l2)), float64(0)) != 0 {
		goto A
	}
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_trunc_sat_f64_s(l2)
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8633(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
	if T < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	goto a
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	if 0 <= S {
		goto C
	}
	goto e
v:
	Q = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if an != Q {
		goto F
	}
	v = R
	w = Q
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	aR = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aR
	goto a
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto G
	}
	t = 4
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ak)
	goto a
p:
	P = O ^ -2147483648
	goto q
G:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = i << 2
	k = Fn12722(m, j)
	a = m.M
	if k == 0 {
		goto E
	}
	if j == 0 {
		t = k
		goto g
	}
	base.MemoryCopy(m, k, am, j)
	t = k
	goto g
F:
	if f == 0 {
		v = 1
		w = 0
		goto f
	}
	u = Fn12722(m, f)
	a = m.M
	if u == 0 {
		goto D
	}
	if f == 0 {
		goto H
	}
	base.MemoryCopy(m, u, R, f)
H:
	v = u
	w = f
	goto f
B:
	G = Fn12723(m, 72)
	a = m.M
	if G == 0 {
		goto y
	}
	e = b + 80
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac < 0 {
		goto I
	}
	ad = 3
J:
	switch ad {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
b:
	ai = b + 8
	Fn10560(m, ai, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	ay = 0
	aM = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	base.MemoryCopy(m, G, ai, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
A:
	z = Fn12723(m, 72)
	a = m.M
	if z == 0 {
		goto z
	}
	d = b + 80
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V < 0 {
		goto R
	}
	W = 3
S:
	switch W {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	ab = b + 8
	Fn10560(m, ab, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	at = 0
	aG = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	base.MemoryCopy(m, z, ab, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	goto c
h:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8633(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8633(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
	if aa < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	goto c
Y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
	if 0 <= Z {
		goto aa
	}
	goto h
X:
	X = -1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if as != X {
		goto ad
	}
	C = Y
	D = X
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	aS = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aS
	goto c
V:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 0 {
		goto ae
	}
	A = 4
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ap)
	goto c
R:
	W = V ^ -2147483648
	goto S
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l << 2
	o = Fn12722(m, n)
	a = m.M
	if o == 0 {
		goto ac
	}
	if n == 0 {
		A = o
		goto j
	}
	base.MemoryCopy(m, o, ar, n)
	A = o
	goto j
ad:
	if g == 0 {
		C = 1
		D = 0
		goto i
	}
	B = Fn12722(m, g)
	a = m.M
	if B == 0 {
		goto ab
	}
	if g == 0 {
		goto af
	}
	base.MemoryCopy(m, B, Y, g)
af:
	C = B
	D = g
	goto i
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	goto b
k:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8633(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
	if ah < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	goto b
P:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
	if 0 <= ag {
		goto ag
	}
	goto k
O:
	ae = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax != ae {
		goto aj
	}
	J = af
	K = ae
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	aT = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aT
	goto b
M:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 0 {
		goto ak
	}
	H = 4
m:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(au)
	goto b
I:
	ad = ac ^ -2147483648
	goto J
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = p << 2
	r = Fn12722(m, q)
	a = m.M
	if r == 0 {
		goto ai
	}
	if q == 0 {
		H = r
		goto m
	}
	base.MemoryCopy(m, r, aw, q)
	H = r
	goto m
aj:
	if h == 0 {
		J = 1
		K = 0
		goto l
	}
	I = Fn12722(m, h)
	a = m.M
	if I == 0 {
		goto ah
	}
	if h == 0 {
		goto al
	}
	base.MemoryCopy(m, I, af, h)
al:
	J = I
	K = h
	goto l
}
func Fn10907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, F, R, S, C, T, U, e, G, h, H, r, V, c int32
	var W, X, s, d, t, Y, Z, I, u, J, x, aa, D, E, K, L int32
	var i, j, k, ab, v, w, y, N, O, z, A, B, l, n, o, p int32
	var q, ac, ad, f, ae, af, g, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC int64
	_, _ = Y, Z
	P = m.G0
	b = P - 64
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if Q != R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S == -1 {
		goto g
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	T = Fn1785(m, F, l1+4, b, b+24, C)
	a = m.M
	if T == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = U + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
j:
	r = b + 24
	V = m.G0
	c = V - 48
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if X&16 != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741824 <= s {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = s + 1
	if s == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = s
	if s != 0 {
		goto b
	}
	Fn2144(m, 20225472)
	a = m.M
b:
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t < 1073741824 {
		goto m
	}
	Y = 0
	ah = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	I = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967296
n:
	m.G0 = c + 48
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == -1 {
		goto o
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		z = x
		A = D
		B = E
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		z = x
		A = D
		B = E
		goto d
	}
	Fn2144(m, h)
	a = m.M
	z = x
	A = D
	B = E
d:
	l = u
	n = z
	o = J
	p = A
	q = B
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	aB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aC
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
p:
	m.G0 = b + 64
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	af = m.G0
	g = af - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19590479
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	ad = m.G0
	f = ad - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19590536
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto p
l:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967295
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	Z = 0
	am = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	an = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aq
	if t == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
o:
	Fn10251(m, b+24, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == -1 {
		goto q
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if J != 0 {
		goto r
	}
	if 1073741823 < y {
		l = i
		n = k
		o = j
		p = v
		q = w
		goto a
	}
	N = y + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	if N == 0 {
		goto e
	}
	l = i
	n = k
	o = j
	p = v
	q = w
	goto a
q:
	z = -1
	A = i
	B = j
	goto d
e:
	Fn2144(m, u)
	a = m.M
	l = i
	n = k
	o = j
	p = v
	q = w
	goto a
r:
	if 1073741823 < y {
		l = i
		n = k
		o = j
		p = v
		q = w
		goto a
	}
	O = y + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	if O != 0 {
		l = i
		n = k
		o = j
		p = v
		q = w
		goto a
	}
	goto e
	goto e
}
func Fn10912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, u, v, b, c, e, f, w, g, h, i, x, j, k, y, z int32
	var d, l, n, A int32
	var B, o, p, q, r, s, C, D, E, F, G int64
	_ = w
	t = l3
	u = l4
	v = m.G0
	b = v - 64
	m.G0 = b
	if l1 != 1 {
		goto b
	}
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	f = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	w = 0
	o = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	p = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	q = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	r = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	s = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 64
	return
e:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9641(m, b, l2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != -1 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
		C = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = E
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(u)
	Fn10160(m, b, h, g, b+48)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 2 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	y = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[162])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[163]))))
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
g:
	n = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn10969(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, u, e, v, f, k, h, w, o, c, p, x int32
	var y, q, K, L, j, z, A, B, r, s, t, C, l, N, i, D int32
	var E, F, G, O, d int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if uint32(g) < 60 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = n
	v = l0 + 4
	f = J
	k = base.I32_clz(n)
	h = g
l:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(e) {
		goto m
	}
	if uint32(e) < 32 {
		goto n
	}
	if o == h {
		goto b
	}
	if 268435455 < uint32(e) {
		goto d
	}
	c = int32(8) << (uint(w) % 32)
	if 2147483644 < uint32(c) {
		goto d
	}
	if uint32(g) < 60 {
		goto o
	}
	if 536870911 < uint32(h) {
		goto d
	}
	p = h << 3
	if uint32(p) < 2147483645 {
		goto p
	}
d:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	G = 8
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19575720
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + G
	H = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(H)%64) | base.I64_extend_i32_u(d+G)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(H)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
q:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = e << 3
	if E == D {
		goto r
	}
	base.MemoryCopy(m, v, f, E)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = e
	F = h << 3
	if 536870911 < uint32(h) {
		goto e
	}
	if 2147483645 <= uint32(F) {
		goto e
	}
	Fn12726(m, f)
	a = m.M
	goto b
m:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = l0 + 4
	e = g
	v = u
	f = u
	k = base.I32_clz(g)
	h = 59
	goto l
n:
	if 60 <= uint32(g) {
		goto q
	}
	goto b
a:
	Fn11121(m, c, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
p:
	if 3 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		B = 28
		goto f
	}
	if uint32(c) <= 4294967228 {
		goto t
	}
	r = 48
g:
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto a
	}
	if uint32(p) < uint32(c) {
		goto u
	}
	t = c
v:
	if t == 0 {
		goto w
	}
	base.MemoryCopy(m, s, f, t)
w:
	Fn12726(m, f)
	a = m.M
	l = s
	goto c
o:
	if 3 < uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		y = 28
		goto h
	}
	if uint32(c) <= 4294967228 {
		goto y
	}
	q = 48
i:
	if q != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = K
z:
	if j == 0 {
		goto a
	}
	z = e << 3
	if z == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, z)
	l = j
	goto c
x:
	L = Fn12723(m, c)
	a = m.M
	j = L
	goto z
h:
	q = y
	goto i
A:
	if x != 0 {
		goto B
	}
	q = 48
	goto i
y:
	x = Fn12731(m, 16, c)
	a = m.M
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	y = 0
	goto h
s:
	C = Fn12728(m, f, c)
	a = m.M
	if C == 0 {
		goto a
	}
	l = C
	goto c
f:
	r = B
	goto g
C:
	if A != 0 {
		goto D
	}
	r = 48
	goto g
t:
	A = Fn12731(m, 16, c)
	a = m.M
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = A
	B = 0
	goto f
u:
	t = p
	goto v
}
func Fn11197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, c, e, j, aj, x, y, L, z, A, B, N, d, g, ak, o int32
	var al, am, O, an, q, P, r, ao, h, Q, ap, R, S, C, aq, ar int32
	var as, at, T, au, U, p, k, V, l, W, s, D, E, X, F, G int32
	var f, n, av, t, aw, Y, ax, i, H, Z, aa, ay, ab, I, ac, J int32
	var az, aA, aB, aC, aD, K, ad, ae, af, u, v, aE, b int32
	var aF, w, ag, ah int64
	ai = m.G0
	c = ai - 16
	m.G0 = c
	e = l1
a:
	if e == l2 {
		goto g
	}
	j = e + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aj != 37 {
		e = j
		goto a
	}
	if j == l2 {
		e = j
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if 57 < uint32(x) {
		goto h
	}
	y = x + -48
i:
	if 15 < uint32(y) {
		e = j
		goto a
	}
	L = e + 2
	if L == l2 {
		e = j
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 57 < uint32(z) {
		goto j
	}
	A = z + -48
k:
	if 15 < uint32(A) {
		e = j
		goto a
	}
	B = e + 3
	N = B - l1
	d = N + -3
	g = l2 - l1
	if uint32(g) < uint32(d) {
		goto l
	}
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
n:
	P = 4
	r = c + P
	ao = m.G0
	h = ao - 16
	m.G0 = h
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	R = Q << 1
	S = 8
	if uint32(S) < uint32(R) {
		goto o
	}
	C = S
p:
	Fn11123(m, h+P, Q, ap, C)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aq != 1 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = 0
	v = 19762248
	aE = m.G0
	b = aE - 32
	m.G0 = b
	if uint32(g) < uint32(u) {
		goto s
	}
	if uint32(g) < uint32(d) {
		goto t
	}
	w = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(u) <= uint32(d) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
g:
	af = l2 - l1
	goto d
h:
	y = (x+-65)&-33 + 10
	goto i
j:
	A = (z+-65)&-33 + 10
	goto k
m:
	ak = m.G0
	o = ak - 16
	m.G0 = o
	if 1 <= uint32(d) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	al = Fn12730(m, o+12, 4, d)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if al != 0 {
		goto w
	}
	O = am
x:
	q = O
y:
	m.G0 = o + 16
	if q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
		goto z
	}
	base.MemoryCopy(m, q, l1, d)
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	goto n
v:
	an = Fn12722(m, d)
	a = m.M
	q = an
	goto y
w:
	O = 0
	goto x
A:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = y<<4 | A
	*(*uint8)(unsafe.Add(a, uint32(T+d))) = uint8(au)
	U = N + -2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	if B == l2 {
		goto e
	}
	p = U
	k = B
	V = T
B:
	l = k + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if W != 37 {
		f = l
		n = W
		goto b
	}
	s = 37
	if l == l2 {
		f = l
		n = s
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 57 < uint32(D) {
		goto C
	}
	E = D + -48
D:
	if 15 < uint32(E) {
		f = l
		n = s
		goto b
	}
	X = k + 2
	if X == l2 {
		f = l
		n = s
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if 57 < uint32(F) {
		goto E
	}
	G = F + -48
F:
	if 15 < uint32(G) {
		f = l
		n = s
		goto b
	}
	f = k + 3
	n = E<<4 | G
b:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != av {
		K = V
		goto f
	}
	t = c + 4
	aw = base.I32_div_u_s(l2+2-f, int32(3))
	Y = aw + 1
	ax = m.G0
	i = ax - 16
	m.G0 = i
	H = Y + p
	if uint32(Y) <= uint32(H) {
		goto G
	}
	Z = 0
	Fn8633(m, Z, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	C = R
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = at
	m.G0 = h + 16
	goto A
e:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae == -1 {
		af = g
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	goto c
C:
	E = (D+-65)&-33 + 10
	goto D
E:
	G = (F+-65)&-33 + 10
	goto F
f:
	*(*uint8)(unsafe.Add(a, uint32(K+p))) = uint8(n)
	ad = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	if f != l2 {
		p = ad
		k = f
		V = K
		goto B
	}
	goto e
H:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = aD
	goto f
G:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ab = aa << 1
	if uint32(H) < uint32(ab) {
		goto I
	}
	I = H
J:
	ac = 8
	if uint32(ac) < uint32(I) {
		goto K
	}
	J = ac
L:
	Fn11395(m, i+4, aa, ay, J)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if az != 1 {
		goto M
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	I = ab
	goto J
K:
	J = I
	goto L
M:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aC
	m.G0 = i + 16
	goto H
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	ah = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	ag = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11224(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, u, e, v, f, k, h, w, o, c, p, x int32
	var y, q, K, L, j, z, A, B, r, s, t, C, l, N, i, D int32
	var E, F, G, O, d int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if uint32(g) < 60 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = n
	v = l0 + 4
	f = J
	k = base.I32_clz(n)
	h = g
l:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(e) {
		goto m
	}
	if uint32(e) < 32 {
		goto n
	}
	if o == h {
		goto b
	}
	if 268435455 < uint32(e) {
		goto d
	}
	c = int32(8) << (uint(w) % 32)
	if 2147483644 < uint32(c) {
		goto d
	}
	if uint32(g) < 60 {
		goto o
	}
	if 536870911 < uint32(h) {
		goto d
	}
	p = h << 3
	if uint32(p) < 2147483645 {
		goto p
	}
d:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	G = 8
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19697296
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + G
	H = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(H)%64) | base.I64_extend_i32_u(d+G)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(H)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
q:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = e << 3
	if E == D {
		goto r
	}
	base.MemoryCopy(m, v, f, E)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = e
	F = h << 3
	if 536870911 < uint32(h) {
		goto e
	}
	if 2147483645 <= uint32(F) {
		goto e
	}
	Fn12726(m, f)
	a = m.M
	goto b
m:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = l0 + 4
	e = g
	v = u
	f = u
	k = base.I32_clz(g)
	h = 59
	goto l
n:
	if 60 <= uint32(g) {
		goto q
	}
	goto b
a:
	Fn11121(m, c, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
p:
	if 3 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		B = 28
		goto f
	}
	if uint32(c) <= 4294967228 {
		goto t
	}
	r = 48
g:
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto a
	}
	if uint32(p) < uint32(c) {
		goto u
	}
	t = c
v:
	if t == 0 {
		goto w
	}
	base.MemoryCopy(m, s, f, t)
w:
	Fn12726(m, f)
	a = m.M
	l = s
	goto c
o:
	if 3 < uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		y = 28
		goto h
	}
	if uint32(c) <= 4294967228 {
		goto y
	}
	q = 48
i:
	if q != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = K
z:
	if j == 0 {
		goto a
	}
	z = e << 3
	if z == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, z)
	l = j
	goto c
x:
	L = Fn12723(m, c)
	a = m.M
	j = L
	goto z
h:
	q = y
	goto i
A:
	if x != 0 {
		goto B
	}
	q = 48
	goto i
y:
	x = Fn12731(m, 16, c)
	a = m.M
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	y = 0
	goto h
s:
	C = Fn12728(m, f, c)
	a = m.M
	if C == 0 {
		goto a
	}
	l = C
	goto c
f:
	r = B
	goto g
C:
	if A != 0 {
		goto D
	}
	r = 48
	goto g
t:
	A = Fn12731(m, 16, c)
	a = m.M
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = A
	B = 0
	goto f
u:
	t = p
	goto v
}
func Fn11307(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, u, e, v, f, k, h, w, o, c, p, x int32
	var y, q, K, L, j, z, A, B, r, s, t, C, l, N, i, D int32
	var E, F, G, O, d int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(g) < 9 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = n
	v = l0 + 4
	f = J
	k = base.I32_clz(n)
	h = g
l:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(e) {
		goto m
	}
	if uint32(e) < 8 {
		goto n
	}
	if o == h {
		goto b
	}
	if 536870911 < uint32(e) {
		goto d
	}
	c = int32(4) << (uint(w) % 32)
	if 2147483644 < uint32(c) {
		goto d
	}
	if uint32(g) < 9 {
		goto o
	}
	if 1073741823 < uint32(h) {
		goto d
	}
	p = h << 2
	if uint32(p) < 2147483645 {
		goto p
	}
d:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	G = 8
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19759020
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + G
	H = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(H)%64) | base.I64_extend_i32_u(d+G)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(H)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
q:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = e << 2
	if E == D {
		goto r
	}
	base.MemoryCopy(m, v, f, E)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	F = h << 2
	if 1073741823 < uint32(h) {
		goto e
	}
	if 2147483645 <= uint32(F) {
		goto e
	}
	Fn12726(m, f)
	a = m.M
	goto b
m:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = l0 + 4
	e = g
	v = u
	f = u
	k = base.I32_clz(g)
	h = 8
	goto l
n:
	if 9 <= uint32(g) {
		goto q
	}
	goto b
a:
	Fn11121(m, c, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
p:
	if 2 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		B = 28
		goto f
	}
	if uint32(c) <= 4294967228 {
		goto t
	}
	r = 48
g:
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto a
	}
	if uint32(p) < uint32(c) {
		goto u
	}
	t = c
v:
	if t == 0 {
		goto w
	}
	base.MemoryCopy(m, s, f, t)
w:
	Fn12726(m, f)
	a = m.M
	l = s
	goto c
o:
	if 2 < uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		y = 28
		goto h
	}
	if uint32(c) <= 4294967228 {
		goto y
	}
	q = 48
i:
	if q != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = K
z:
	if j == 0 {
		goto a
	}
	z = e << 2
	if z == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, z)
	l = j
	goto c
x:
	L = Fn12723(m, c)
	a = m.M
	j = L
	goto z
h:
	q = y
	goto i
A:
	if x != 0 {
		goto B
	}
	q = 48
	goto i
y:
	x = Fn12731(m, 16, c)
	a = m.M
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	y = 0
	goto h
s:
	C = Fn12728(m, f, c)
	a = m.M
	if C == 0 {
		goto a
	}
	l = C
	goto c
f:
	r = B
	goto g
C:
	if A != 0 {
		goto D
	}
	r = 48
	goto g
t:
	A = Fn12731(m, 16, c)
	a = m.M
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = A
	B = 0
	goto f
u:
	t = p
	goto v
}
func Fn11357(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, u, e, v, f, k, h, w, o, c, p, x int32
	var y, q, K, L, j, z, A, B, r, s, t, C, l, N, i, D int32
	var E, F, G, O, d int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if uint32(g) < 9 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = n
	v = l0 + 4
	f = J
	k = base.I32_clz(n)
	h = g
l:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(e) {
		goto m
	}
	if uint32(e) < 8 {
		goto n
	}
	if o == h {
		goto b
	}
	if 134217727 < uint32(e) {
		goto d
	}
	c = int32(16) << (uint(w) % 32)
	if 2147483644 < uint32(c) {
		goto d
	}
	if uint32(g) < 9 {
		goto o
	}
	if 268435455 < uint32(h) {
		goto d
	}
	p = h << 4
	if uint32(p) < 2147483645 {
		goto p
	}
d:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	G = 8
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19759020
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + G
	H = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(H)%64) | base.I64_extend_i32_u(d+G)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(H)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
q:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = e << 4
	if E == D {
		goto r
	}
	base.MemoryCopy(m, v, f, E)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = e
	F = h << 4
	if 268435455 < uint32(h) {
		goto e
	}
	if 2147483645 <= uint32(F) {
		goto e
	}
	Fn12726(m, f)
	a = m.M
	goto b
m:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = l0 + 4
	e = g
	v = u
	f = u
	k = base.I32_clz(g)
	h = 8
	goto l
n:
	if 9 <= uint32(g) {
		goto q
	}
	goto b
a:
	Fn11121(m, c, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
p:
	if 4 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		B = 28
		goto f
	}
	if uint32(c) <= 4294967228 {
		goto t
	}
	r = 48
g:
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto a
	}
	if uint32(p) < uint32(c) {
		goto u
	}
	t = c
v:
	if t == 0 {
		goto w
	}
	base.MemoryCopy(m, s, f, t)
w:
	Fn12726(m, f)
	a = m.M
	l = s
	goto c
o:
	if 4 < uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		y = 28
		goto h
	}
	if uint32(c) <= 4294967228 {
		goto y
	}
	q = 48
i:
	if q != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = K
z:
	if j == 0 {
		goto a
	}
	z = e << 4
	if z == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, z)
	l = j
	goto c
x:
	L = Fn12723(m, c)
	a = m.M
	j = L
	goto z
h:
	q = y
	goto i
A:
	if x != 0 {
		goto B
	}
	q = 48
	goto i
y:
	x = Fn12731(m, 16, c)
	a = m.M
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	y = 0
	goto h
s:
	C = Fn12728(m, f, c)
	a = m.M
	if C == 0 {
		goto a
	}
	l = C
	goto c
f:
	r = B
	goto g
C:
	if A != 0 {
		goto D
	}
	r = 48
	goto g
t:
	A = Fn12731(m, 16, c)
	a = m.M
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = A
	B = 0
	goto f
u:
	t = p
	goto v
}
func Fn11379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, n, g, w, x, o, y, i, h, z, A, B, C, D, E int32
	var F, G, H, p, I, q, r, J, K, L, N, O, P, Q, R, j int32
	var S, T, s, t, Y, Z, c, aa, U, ab, k, l, ac, u, d, v int32
	var V, W, ad, e, ae, X int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < uint32(l2) {
		goto f
	}
	f = l2
g:
	n = f << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	w = 0
	if f == 1 {
		r = w
		J = w
		goto h
	}
	x = 0
	o = x
	y = x
	i = l1
	h = g
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = z - A
	*(*int32)(unsafe.Add(a, uint32(h))) = B - o
	C = 4
	D = h + C
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(i+C)))
	G = E - F
	H = base.B2i32(uint32(z) < uint32(A)) | base.B2i32(uint32(B) < uint32(o))
	*(*int32)(unsafe.Add(a, uint32(D))) = G - H
	p = base.B2i32(uint32(E) < uint32(F)) | base.B2i32(uint32(G) < uint32(H))
	I = 8
	q = y + 2
	if f&-2 != q {
		o = p
		y = q
		i = i + I
		h = h + I
		goto i
	}
	if f&1 == 0 {
		goto j
	}
	r = p
	J = q
h:
	K = J << 2
	L = g + K
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	P = N - O
	*(*int32)(unsafe.Add(a, uint32(L))) = P - r
	if uint32(N) < uint32(O) {
		goto b
	}
	if uint32(P) < uint32(r) {
		goto b
	}
a:
	s = l1 + n
	t = l2<<2 - n
k:
	if t == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y == 0 {
		s = s + 4
		t = t + -4
		goto k
	}
d:
	Z = m.G0
	c = Z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19761600
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19761652
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = b
	goto g
l:
	if b != 0 {
		goto m
	}
	d = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(int32(uint32(v)>>2)) <= uint32(d) {
		goto e
	}
	if uint32(v) < uint32(d) {
		goto n
	}
	if v == 0 {
		goto e
	}
	if d != 0 {
		goto o
	}
	Fn12726(m, g)
	a = m.M
	X = 4
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	return
b:
	if uint32(b) <= uint32(l2) {
		goto d
	}
	Q = 2
	R = b<<(uint(Q)%32) - f<<(uint(Q)%32)
	j = g + n
q:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + -1
	if S != 0 {
		goto a
	}
	T = R + -4
	if T == 0 {
		goto d
	}
	R = T
	j = j + 4
	goto q
j:
	if p == 0 {
		goto a
	}
	goto b
m:
	U = b << 2
	ab = *(*int32)(unsafe.Add(a, uint32(g+U+-4)))
	if ab != 0 {
		d = b
		goto c
	}
	k = b & 1073741823
	l = U
r:
	if l != 0 {
		goto s
	}
	u = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	d = u
	goto c
u:
	if uint32(b) < uint32(k) {
		d = b
		goto c
	}
	u = k
	goto t
s:
	ac = *(*int32)(unsafe.Add(a, uint32(g+-4+l)))
	if ac == 0 {
		k = k + -1
		l = l + -4
		goto r
	}
	goto u
e:
	return
n:
	ad = m.G0
	e = ad - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19771872
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	V = d << 2
	W = Fn12728(m, g, V)
	a = m.M
	if W != 0 {
		X = W
		goto p
	}
	Fn8571(m, 4, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, o, V, W, b, x, q, X, r, y, c, z, s, A, Y, Z int32
	var B, C, D, E, aa, t, F, ab, ac, e, u, ad, ae, G, af, ag int32
	var ah, H, ai, aj, ak, al, k, am, an, ao, ap, I, J, K, aq, ar int32
	var p, d, as, l, L, N, at, v, O, au, av, aw, P, ax, h, w int32
	var Q, ay, R, S, az, i, aA, f, aB, aC, g, aD, aE, n, T, aF int32
	var j, aG int32
	var aH int64
	_ = au
	U = m.G0
	o = U - 16
	m.G0 = o
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch V {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	}
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(W)
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	if b == x {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[169]))
	if 2 < uint32(q) {
		goto j
	}
	X = Fn11390(m, q)
	a = m.M
	c = X
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + -1
	aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if z != 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s == 0 {
		goto e
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(A)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Y == A {
		goto e
	}
	Fn12725(m, s)
	a = m.M
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if Z == 2 {
		goto l
	}
	if c == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B + -1
	if B != 1 {
		goto b
	}
	Fn12725(m, c)
	a = m.M
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(C)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	if C == D {
		goto m
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	if aa != 1 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	if ab < u {
		goto o
	}
	if u == -1 {
		goto p
	}
	ad = Fn4712(m)
	a = m.M
	ae = 0
	G = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if ad == ae {
		goto q
	}
	if G&255 == 3 {
		goto r
	}
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(af)
	Fn11401(m, e+14)
	a = m.M
r:
	ag = Fn4710(m)
	a = m.M
	if ag != 0 {
		goto s
	}
t:
	al = Fn11403(m)
	a = m.M
	k = al
c:
	m.G0 = e + 16
	if F == 0 {
		K = t
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(t+4)))
	an = *(*int32)(unsafe.Add(a, uint32(t+12)))
	Fn8567(m, F, am, an)
	a = m.M
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	I = ap + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	if J == 0 {
		goto v
	}
	K = J
u:
	if k == 2 {
		goto w
	}
	aq = 0
	ar = m.G0
	p = ar - 16
	m.G0 = p
	d = *(*int32)(unsafe.Add(a, _consts[170]))
	if d == aq {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != as {
		goto y
	}
	l = d + 100
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	Fn4760(m, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = at + -1
	v = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	*(*int32)(unsafe.Add(a, _consts[10])) = v
	Fn4763(m, d, 1, v)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if d != O+114856 {
		goto A
	}
	base.MemoryCopy(m, d, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(O+3700))) = d
d:
	m.G0 = p + 16
w:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[104]))
	P = aw + -1
	*(*int32)(unsafe.Add(a, _consts[104])) = P
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ax == av {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q == 0 {
		goto C
	}
	m.T0[Q].(func(*base.Module, int32))(m, w)
	a = m.M
C:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ay != 0 {
		Fn12726(m, w)
		a = m.M
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	aG = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aG)
h:
	m.G0 = o + 16
	return
v:
	aF = m.G0
	j = aF - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 50
	*(*int32)(unsafe.Add(a, uint32(j))) = 19764620
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(j)
	Fn8594(m, 16780778, j+8, 19764672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aE = m.G0
	n = aE - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o + 15
	T = 20102832
	Fn9160(m, 0, n+8, T, n+12, T, 20103702, 65, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G0
	g = aC - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19763048
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19763536
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G0
	f = aA - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19763090
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19763536
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8672(m, 19631636, 43, 19763448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = q + -8
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
	if y <= -1 {
		goto D
	}
	c = r
	goto k
l:
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	az = m.G0
	i = az - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 54
	*(*int32)(unsafe.Add(a, uint32(i))) = 19763464
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19763520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if G&255 == 3 {
		goto t
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aj)
	Fn11402(m, e+15)
	a = m.M
	ak = Fn11403(m)
	a = m.M
	k = ak
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, e, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = u + 1
	H = 2
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if ai == ah {
		k = H
		goto c
	}
	Fn8563(m)
	a = m.M
	k = H
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	Fn4738(m, 16915629, 16901368, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if k != 1 {
		goto d
	}
	au = Fn4272(m)
	a = m.M
	goto d
A:
	Fn2361(m, d)
	a = m.M
	goto d
B:
	if !(0 < P) {
		Fn8601(m, h)
		a = m.M
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
}
func Fn11695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a2, l, c, x, a3, b, a4, a5, a6, a7, S, T, a8, U, I, a9 int32
	var ba, J, V, n, o, j, y, W, bb, i, K, X, L, Y, bc, Z int32
	var N, O, bd, be, bf, bg, bh, z, aa, ab, ac, ad, ae, af, ag, ah int32
	var bi, d, bj, h, bk, ai, aj, bl, bm, P, bn, ak, bo, al, am, bp int32
	var bq, Q, br, an, bs, bt, ao, ap, A, bu, aq, f, bv, e, bw, B int32
	var p, q, bx, ar, by, C, as, at, au, av, aw, ax, ay, az, r, s int32
	var bz, aA, bA, D, aB, aC, aD, aE, aF, aG, aH, aI, g, bB, E, t int32
	var u, bC, aJ, bD, F, aK, aL, aM, aN, aO, aP, aQ, aR, v, w, bE int32
	var aS, bF, G, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var k, H, R, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV int64
	a2 = m.G0
	l = a2 - 16
	m.G0 = l
	c = l1 + 616
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != -1 {
		goto g
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	H = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	R = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn11715(m, b, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn11715(m, b+48, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bR
g:
	Fn11715(m, l1+628, x)
	a = m.M
	Fn11715(m, l1+676, x)
	a = m.M
	m.G0 = b + 96
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if a5 == 2 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if a6 != -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+744)) = 0
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if a7 == -1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if S == -1 {
		goto j
	}
	T = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	U = *(*int32)(unsafe.Add(a, uint32(a8)+324))
	I = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if I == T {
		J = T
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+I<<3+-4)))
	J = ba
k:
	V = J - I<<1
	if uint32(J) < uint32(V) {
		goto l
	}
	n = V
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	if uint32(n) <= uint32(o) {
		ah = n
		goto c
	}
	j = n - o
	if uint32(j) <= uint32(S-o) {
		z = o
		goto d
	}
	y = l1 + 600
	W = 4
	bb = m.G0
	i = bb - 16
	m.G0 = i
	K = j + o
	if uint32(j) <= uint32(K) {
		goto n
	}
	X = 0
	Fn8633(m, X, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8672(m, 19631636, 43, 19773896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8672(m, 19631636, 43, 19772940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8672(m, 19631636, 43, 19772124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bS^2|bT == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if bi == 2 {
		goto p
	}
	d = l1 + 216
	bj = m.G0
	h = bj - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	bk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bk != 1 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + -1
	if aj != 1 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn9792(m, bl, bm)
	a = m.M
e:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	Fn11548(m, h+8)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+336))
	Fn11628(m, l1+264, ak)
	a = m.M
	Fn11628(m, l1+292, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1 + 408
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0 + 656
	bo = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if bo != 1 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+232))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am + -1
	if am != 1 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+232))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+236))
	Fn9792(m, bp, bq)
	a = m.M
f:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = Q
	Fn11548(m, h+8)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	an = *(*int32)(unsafe.Add(a, uint32(br)+336))
	Fn11628(m, l1+456, an)
	a = m.M
	Fn11628(m, l1+484, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = Q
	m.G0 = h + 16
q:
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+1712))
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+1720))
	if bU^2|bV == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if bs == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0 + 1712
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if bt != 1 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + -1
	if ap != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if A == -1 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq + -1
	if aq != 1 {
		goto a
	}
	if uint32(bu+11) < 4 {
		goto a
	}
	Fn12725(m, A)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	Fn11548(m, l+8)
	a = m.M
	f = l1 + 72
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+2352))
	e = *(*int32)(unsafe.Add(a, uint32(bv)+336))
	bw = m.G0
	B = bw - 16
	m.G0 = B
	if e <= -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(e) <= uint32(p) {
		az = e
		goto t
	}
	q = e - p
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(q) <= uint32(bx-p) {
		C = p
		goto u
	}
	ar = 4
	Fn11525(m, f, p, q, ar, ar)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = by
u:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = 2
	au = as + C<<(uint(at)%32)
	if uint32(q) < uint32(at) {
		ax = C
		ay = au
		goto v
	}
	av = q<<2 + -4
	if av == 0 {
		goto w
	}
	base.MemoryFill(m, au, int32(0), av)
w:
	aw = C + q
	ax = aw + -1
	ay = as + aw<<2 + -4
v:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = ax + 1
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(e) <= uint32(r) {
		aI = e
		goto x
	}
	s = e - r
	bz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(s) <= uint32(bz-r) {
		D = r
		goto y
	}
	aA = 4
	Fn11525(m, l1+84, r, s, aA, aA)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = bA
y:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = 2
	aD = aB + D<<(uint(aC)%32)
	if uint32(s) < uint32(aC) {
		aG = aD
		aH = D
		goto z
	}
	aE = s<<2 + -4
	if aE == 0 {
		goto A
	}
	base.MemoryFill(m, aD, int32(0), aE)
A:
	aF = D + s
	aG = aB + aF<<2 + -4
	aH = aF + -1
z:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aI = aH + 1
x:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aI
	m.G0 = B + 16
	g = l1 + 100
	bB = m.G0
	E = bB - 16
	m.G0 = E
	if e <= -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(e) <= uint32(t) {
		aR = e
		goto C
	}
	u = e - t
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(u) <= uint32(bC-t) {
		F = t
		goto D
	}
	aJ = 4
	Fn11525(m, g, t, u, aJ, aJ)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = bD
D:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = 2
	aM = aK + F<<(uint(aL)%32)
	if uint32(u) < uint32(aL) {
		aP = F
		aQ = aM
		goto E
	}
	aN = u<<2 + -4
	if aN == 0 {
		goto F
	}
	base.MemoryFill(m, aM, int32(0), aN)
F:
	aO = F + u
	aP = aO + -1
	aQ = aK + aO<<2 + -4
E:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = aP + 1
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(e) <= uint32(v) {
		a0 = e
		goto G
	}
	w = e - v
	bE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(w) <= uint32(bE-v) {
		G = v
		goto H
	}
	aS = 4
	Fn11525(m, l1+112, v, w, aS, aS)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = bF
H:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = 2
	aV = aT + G<<(uint(aU)%32)
	if uint32(w) < uint32(aU) {
		aY = aV
		aZ = G
		goto I
	}
	aW = w<<2 + -4
	if aW == 0 {
		goto J
	}
	base.MemoryFill(m, aV, int32(0), aW)
J:
	aX = G + w
	aY = aT + aX<<2 + -4
	aZ = aX + -1
I:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	a0 = aZ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a0
	m.G0 = E + 16
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = a1
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = a1
r:
	m.G0 = l + 16
	return
l:
	n = 0
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+612)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = ah
	goto b
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	ab = 2
	ac = aa + z<<(uint(ab)%32)
	if uint32(j) < uint32(ab) {
		af = ac
		ag = z
		goto K
	}
	ad = j<<2 + -4
	if ad == 0 {
		goto L
	}
	base.MemoryFill(m, ac, int32(0), ad)
L:
	ae = z + j
	af = aa + ae<<2 + -4
	ag = ae + -1
K:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ah = ag + 1
	goto c
M:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	z = bh
	goto d
n:
	L = 4
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	bc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = Y << 1
	if uint32(K) < uint32(Z) {
		goto N
	}
	N = K
O:
	if uint32(N) < uint32(L) {
		goto P
	}
	O = N
Q:
	Fn11529(m, i+L, Y, bc, O, W, W)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bd != 1 {
		goto R
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, be, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	N = Z
	goto O
P:
	O = L
	goto Q
R:
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bg
	m.G0 = i + 16
	goto M
s:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
	Fn8594(m, 16779088, B+8, 19773004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
	Fn8594(m, 16779088, E+8, 19773004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, c, i, g, f, u, v, j, k, w, x, y, z, A, B int32
	var C, D, E, d, h, l, n, o, p, F, G, H, I, q, J, K int32
	var L, N, e, O, r int32
	var s int64
	t = m.G0
	b = t - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20106744, i)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = v & 8388608
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		d = i
		goto a
	}
	if j == 0 {
		goto f
	}
	k = 1
	w = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775650, k)
	a = m.M
	if w != 0 {
		d = k
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 0 {
		goto g
	}
	z = Fn8815(m, b+16, 19642217, 5)
	a = m.M
	if z == 0 {
		goto d
	}
h:
	d = 1
a:
	h = 1
	l = d
i:
	n = 1
	o = h + n
	if l&n != 0 {
		goto b
	}
	p = l0 + h
	if j != 0 {
		goto j
	}
	F = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
	a = m.M
	if F != 0 {
		e = 1
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G != 0 {
		goto k
	}
	H = Fn8815(m, l1, 19642217, 5)
	a = m.M
	e = H
c:
	if o != 256 {
		h = o
		l = e
		goto i
	}
	if e != 0 {
		r = 1
		goto l
	}
	O = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20106745, 1)
	a = m.M
	r = O
l:
	m.G0 = b + 32
	return r
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C != 0 {
		goto m
	}
	D = Fn8815(m, l1, 19642217, 5)
	a = m.M
	d = D
	goto a
d:
	B = Fn9216(m, b, 19630309, 2)
	a = m.M
	d = B
	goto a
g:
	A = Fn8815(m, b+16, 19642222, 4)
	a = m.M
	if A != 0 {
		goto h
	}
	goto d
m:
	E = Fn8815(m, l1, 19642222, 4)
	a = m.M
	d = E
	goto a
e:
	N = Fn9216(m, b, 19630309, 2)
	a = m.M
	e = N
	goto c
b:
	e = 1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	if J != q {
		goto n
	}
	K = Fn8815(m, b+16, 19642222, 4)
	a = m.M
	if K != 0 {
		goto b
	}
	goto e
k:
	I = Fn8815(m, l1, 19642222, 4)
	a = m.M
	e = I
	goto c
n:
	L = Fn8815(m, b+16, 19642217, 5)
	a = m.M
	if L == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn11917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, q, d, r, e, f, i, j, E, c, s, o, t, u, v, w int32
	var x, b, y, k, p, z, A, g, B, C, D, F, G, h, H int32
	var l, I, J int64
	if 107374183 <= uint32(l2) {
		goto c
	}
	n = l2 * 20
	if n != 0 {
		goto d
	}
	d = 4
	r = 0
e:
	if uint32(l2) < 2 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto g
	}
	j = i << 3
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = d
	s = l2 + -1
h:
	o = Fn12723(m, j)
	a = m.M
	if o == 0 {
		goto i
	}
	if j == 0 {
		goto j
	}
	base.MemoryCopy(m, o, E, j)
j:
	*(*uint16)(unsafe.Add(a, uint32(c+16))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = i
	*(*int32)(unsafe.Add(a, uint32(c+4))) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	t = c + 20
	u = s + -1
	if u != 0 {
		c = t
		s = u
		goto h
	}
	h = t
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h))) = J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	return
i:
	Fn8571(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = Fn12723(m, n)
	a = m.M
	if q == 0 {
		goto k
	}
	d = q
	r = l2
	goto e
f:
	if l2 != 0 {
		h = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn12726(m, G)
	a = m.M
	goto b
g:
	v = l2 + -1
	w = 3
	x = v & w
	if uint32(l2+-2) < uint32(w) {
		A = d
		goto l
	}
	b = d
	y = v & -4
m:
	l = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+76))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b+72))) = e
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+68))) = k
	*(*int64)(unsafe.Add(a, uint32(b+60))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+56))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = e
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int64)(unsafe.Add(a, uint32(b+40))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+36))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int64)(unsafe.Add(a, uint32(b+20))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	p = b + 80
	z = y + -4
	if z != 0 {
		b = p
		y = z
		goto m
	}
	if x == 0 {
		h = p
		goto a
	}
	A = p
l:
	g = A
	B = x
n:
	*(*int64)(unsafe.Add(a, uint32(g))) = 17179869184
	*(*uint16)(unsafe.Add(a, uint32(g+16))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(g+12))) = e
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	C = g + 20
	D = B + -1
	if D != 0 {
		g = C
		B = D
		goto n
	}
	h = C
	goto a
}
func Fn11930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, p, q, r, u, C, D, O, af, g, E, ag, ah, h, e, f int32
	var s, P, F, G, Q, t, v, H, ai, i, I, aj, j, J, ak, k int32
	var R, K, w, al, am, l, x, an, c, y, z, ao, d, L, N, S int32
	var ap, n, aq, o int32
	var T, U, V, W, X, Y, A, Z, aa, B, ab, ac, ad, ae int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(l2) {
		S = l2
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l3&255)+44)))
	r = l2
e:
	u = *(*int32)(unsafe.Add(a, uint32(p+r<<2)))
	switch u&255 + -254 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	e = r + 2
	if uint32(b) < uint32(e) {
		goto h
	}
	f = int32(uint32(u)>>2)&63 + base.B2i32(u&3 != 0)
	s = b - e
	if uint32(s) < uint32(f) {
		goto i
	}
	P = 2
	F = f << (uint(P) % 32)
	G = p + e<<(uint(P)%32)
	Q = -1
j:
	if F == 0 {
		goto c
	}
	t = Q + 1
	v = *(*int32)(unsafe.Add(a, uint32(G)))
	if q == v&255 {
		goto k
	}
	if q == int32(uint32(v)>>8)&255 {
		goto l
	}
	if q == int32(uint32(v)>>16)&255 {
		goto m
	}
	if q != int32(uint32(v)>>24) {
		F = F + -4
		G = G + 4
		Q = t
		goto j
	}
	H = f + e + t<<2 + 3
	if uint32(H) < uint32(b) {
		w = H
		goto a
	}
	ai = m.G0
	i = ai - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	V = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = V | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = V | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19775020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aq = m.G0
	o = aq - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ae | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ae | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19775084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ap = m.G0
	n = ap - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ad | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ad | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19774972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	S = N
	goto b
d:
	L = r + 1
	if uint32(b) <= uint32(L) {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(p+L<<2)))
	if uint32(N) < uint32(b) {
		r = N
		goto e
	}
	goto o
c:
	if l1 == 0 {
		goto d
	}
	return 0
f:
	if q != int32(uint32(u)>>8)&255 {
		goto c
	}
	E = r + 2
	if uint32(b) <= uint32(E) {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p+E<<2)))
	return ag
g:
	C = q + 2 + r
	if uint32(b) <= uint32(C) {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(p+C<<2)))
	if l1 != 0 {
		goto r
	}
	if D == 1 {
		goto d
	}
r:
	if D != 1 {
		goto s
	}
	O = 0
t:
	return O
q:
	af = m.G0
	g = af - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	T = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = T | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = T | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19774988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	O = D
	goto t
p:
	ah = m.G0
	h = ah - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	U = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = U | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = U | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19775004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	y = 0
	z = 19775100
	ao = m.G0
	d = ao - 32
	m.G0 = d
	if uint32(s) < uint32(y) {
		goto u
	}
	if uint32(s) < uint32(f) {
		goto v
	}
	B = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(y) <= uint32(f) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = 19775116
	an = m.G0
	c = an - 32
	m.G0 = c
	if uint32(b) < uint32(e) {
		goto x
	}
	if uint32(b) < uint32(b) {
		goto y
	}
	A = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(b) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	am = m.G0
	l = am - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	Y = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = Y | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = Y | base.I64_extend_i32_u(l+12)
	Fn8594(m, 16778292, l+16, 19775036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = *(*int32)(unsafe.Add(a, uint32(p+w<<2)))
	return al
m:
	R = 2
	K = f + e + t<<(uint(R)%32) + R
	if uint32(b) <= uint32(K) {
		goto A
	}
	w = K
	goto a
l:
	J = f + e + t<<2 + 1
	if uint32(J) < uint32(b) {
		w = J
		goto a
	}
	ak = m.G0
	k = ak - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	X = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = X | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = X | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19775052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = t<<2 + (f + e)
	if uint32(I) < uint32(b) {
		w = I
		goto a
	}
	aj = m.G0
	j = aj - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	W = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = W | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = W | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19775068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aa = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	Z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	ab = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, r, h, s, j, t, i, u, v, w, x, y, z, A int32
	var B, C, D, E, e, k, F, G, H, I, J, K, L, c, l, N int32
	var n, o, p, d, O, P, Q, R, S, T, U, V, W, f int32
	var X, Y int64
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19776871, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	if s != 0 {
		c = 1
	} else {
		j = l0 + 4
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if t&128 != 0 {
			E = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630306, 3)
			a = m.M
			if E != 0 {
				c = 1
			} else {
				X = *(*int64)(unsafe.Add(a, uint32(l1)))
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(e)
				*(*int64)(unsafe.Add(a, uint32(b)+12)) = X
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
				Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+36)) = Y
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
				k = b + 12
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
				F = Fn9216(m, k, 19775963, 3)
				a = m.M
				if F != 0 {
					c = e
				} else {
					G = Fn9216(m, b+12, 19776222, 2)
					a = m.M
					if G != 0 {
						c = e
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 5
						H = Fn9309(m, b+28, 19776427, 7, j, 4869, b+44, 4870)
						a = m.M
						if H != 0 {
							c = e
						} else {
							I = *(*int32)(unsafe.Add(a, uint32(b)+28))
							J = *(*int32)(unsafe.Add(a, uint32(b)+32))
							K = *(*int32)(unsafe.Add(a, uint32(J)+12))
							L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19630309, 2)
							a = m.M
							c = L
						}
					}
				}
			}
		} else {
			i = 1
			u = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630303, 3)
			a = m.M
			if u != 0 {
				c = i
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(l1)))
				w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19775963, 3)
				a = m.M
				if y != 0 {
					c = i
				} else {
					z = *(*int32)(unsafe.Add(a, uint32(l1)))
					A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					B = *(*int32)(unsafe.Add(a, uint32(A)+12))
					C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19776222, 2)
					a = m.M
					if C != 0 {
						c = i
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 5
						D = Fn9309(m, l1, 19776427, 7, j, 4869, b+28, 4870)
						a = m.M
						c = D
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(c)
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(l)
	N = Fn8678(m, b+4, 19776874, 10, b, 5004)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	p = n | o
	if n != l {
		f = p
	} else {
		if o&1 != 0 {
			f = p
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(N)))
			O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if O&128 != 0 {
				T = *(*int32)(unsafe.Add(a, uint32(d)))
				U = *(*int32)(unsafe.Add(a, uint32(d)+4))
				V = *(*int32)(unsafe.Add(a, uint32(U)+12))
				W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19774971, 1)
				a = m.M
				f = W
			} else {
				P = *(*int32)(unsafe.Add(a, uint32(d)))
				Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
				R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
				S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630533, 2)
				a = m.M
				f = S
			}
		}
	}
	m.G0 = b + 48
	return f & 1
}
func Fn12068(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, ad, z, h, ae, A, i, af, ag, B, j, C, g, d, n, D int32
	var o, E, F, f, p, G, H, q, I, r, J, s, K, k, t, L int32
	var N, u, v, O, P, w, Q, x, l, R, ah, ai, S, T, U, V int32
	var W, X, y, aj, Y, Z, aa, b, c, ab, e int32
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac == -1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad != -1 {
		e = l1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	if z == h {
		e = h
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = z
	i = ae
d:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
		Fn12726(m, ag)
		a = m.M
	}
	B = A + -1
	if B != 0 {
		A = B
		i = i + 16
		goto d
	}
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
c:
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == -1 {
		e = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		e = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if g == 1 {
		x = n
		goto b
	}
	D = 268435455
	o = g + D
	E = 3
	F = o & E
	if uint32(o&D+-1) < uint32(E) {
		L = n
		N = 0
		goto e
	}
	f = d + 72
	p = n
	G = 0
f:
	H = *(*int32)(unsafe.Add(a, uint32(f+-48)))
	if uint32(p) < uint32(H) {
		goto g
	}
	q = H
h:
	I = *(*int32)(unsafe.Add(a, uint32(f+-32)))
	if uint32(q) < uint32(I) {
		goto i
	}
	r = I
j:
	J = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	if uint32(r) < uint32(J) {
		goto k
	}
	s = J
l:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(s) < uint32(K) {
		goto m
	}
	k = K
n:
	t = G + 4
	if o&268435452 != t {
		f = f + 64
		p = k
		G = t
		goto f
	}
	if F == 0 {
		x = k
		goto b
	}
	L = k
	N = t
e:
	u = N<<4 + d + 24
	v = L
	O = F
o:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(v) < uint32(P) {
		goto p
	}
	w = P
q:
	Q = O + -1
	if Q != 0 {
		u = u + 16
		v = w
		O = Q
		goto o
	}
	x = w
b:
	if x != 0 {
		goto r
	}
	l = d
	R = g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if ah != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
		Fn12726(m, ai)
		a = m.M
	}
	S = R + -1
	if S != 0 {
		l = l + 16
		R = S
		goto s
	}
	if C != 0 {
		Fn12726(m, d)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	e = j
	goto a
g:
	q = p
	goto h
i:
	r = q
	goto j
k:
	s = r
	goto l
m:
	k = s
	goto n
p:
	w = v
	goto q
r:
	T = 4
	U = g << (uint(T) % 32)
	V = U + -16
	W = (int32(uint32(V)>>(uint(T)%32)) + 1) & 7
	if W == 0 {
		aa = d
		goto t
	}
	X = W << 4
	y = d
u:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(y+12))) = uint8(aj)
	Y = y + 16
	Z = X + -16
	if Z != 0 {
		X = Z
		y = Y
		goto u
	}
	aa = Y
t:
	if uint32(V) < 112 {
		e = j
		goto a
	}
	b = aa
v:
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(b+124))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+108))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+92))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+76))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+60))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+44))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(c)
	ab = b + 128
	if ab != d+U {
		b = ab
		goto v
	}
	e = c
	goto a
}
func Fn12290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, d, j, K, x, q, L, y, N, f, e, g, n, c, O int32
	var o, P, h, r, z, A, Q, B, C, s, t, R, S, T, U, V int32
	var W, X, Y, D, Z, aa, ab, ac, ad, ae, af, p, ag, i, u, E int32
	var F, ah, G, H, v, w, ai, aj, ak, al, am, I, an, ao, ap, aq int32
	var k, l int32
	J = m.G0
	b = J - 32
	m.G0 = b
	if l4 != l5 {
		goto j
	}
	g = -1
	n = l4
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2&255 != 2 {
		goto k
	}
	switch base.I32_rotl(g+1, int32(30)) {
	case 0, 12:
		goto d
	default:
	case 9, 16:
		k = l4
		l = l5
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != c {
		goto e
	}
	o = 1
	P = m.G0
	h = P - 16
	m.G0 = h
	r = o + c
	if uint32(o) <= uint32(r) {
		goto l
	}
	z = 0
	Fn8633(m, z, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = l4
m:
	j = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if j <= -1 {
		goto n
	}
	f = j & 255
	e = d + 1
c:
	if 13 < uint32(f) {
		g = f
		n = e
		goto b
	}
	if int32(1)<<(uint(f)%32)&9728 == 0 {
		g = f
		n = e
		goto b
	}
	if e != l5 {
		d = e
		goto m
	}
	g = -1
	n = e
	goto b
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	x = K & 63
	q = j & 31
	if !(4294967263 < uint32(j)) {
		f = q<<6 | x
		e = d + 2
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	y = x<<6 | L&63
	if !(4294967280 <= uint32(j)) {
		f = y | q<<12
		e = d + 3
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	f = y<<6 | N&63 | q<<18&1835008
	e = d + 4
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	m.G0 = b + 32
	return
k:
	if g != 92 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	m.T0[aa].(func(*base.Module, int32, int32))(m, D, 0)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+c+-1))))
	if ac != 47 {
		goto g
	}
	Fn12291(m, b+24, l1, l2, l3, c, l4, l5)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = ae
	l = ad
	goto a
d:
	Fn12278(m, b, l1, c, l4, l5)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Y
	l = X
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = 47
	*(*uint8)(unsafe.Add(a, uint32(V+c))) = uint8(W)
	goto d
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = 8
	C = A << 1
	if uint32(r) < uint32(C) {
		goto o
	}
	s = r
p:
	if uint32(s) < uint32(B) {
		goto q
	}
	t = s
r:
	Fn12274(m, h+4, A, Q, t, o, o)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if R != 1 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, S, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	s = C
	goto p
q:
	t = B
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	m.G0 = h + 16
	goto e
g:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af != c {
		goto h
	}
	p = 1
	ag = m.G0
	i = ag - 16
	m.G0 = i
	u = p + c
	if uint32(p) <= uint32(u) {
		goto t
	}
	E = 0
	Fn8633(m, E, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c + 1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 47
	*(*uint8)(unsafe.Add(a, uint32(am+c))) = uint8(I)
	if g == I {
		goto i
	}
	if g == 92 {
		goto i
	}
	Fn12291(m, b+8, l1, l2, l3, c, l4, l5)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = ao
	l = an
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = 8
	H = F << 1
	if uint32(u) < uint32(H) {
		goto u
	}
	v = u
v:
	if uint32(v) < uint32(G) {
		goto w
	}
	w = v
x:
	Fn12274(m, i+4, F, ah, w, p, p)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ai != 1 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v = H
	goto v
w:
	w = G
	goto x
y:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	m.G0 = i + 16
	goto h
i:
	Fn12291(m, b+16, l1, l2, l3, c, n, l5)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = aq
	l = ap
	goto a
}
func Fn12547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, O, b, ap, e, h, P, i, Q, j, R, k, S, T, U int32
	var l, V, aq, n, o, W, A, ar, X, B, Y, Z, aa, C, ab, ac int32
	var D, as, E, p, ad, F, G, H, q, ae, r, s, t, af, ag, u int32
	var ah, at, v, w, ai, I, aj, au, ak, f, av, J, K, al, L, am int32
	var x, an, y, z, ao, N, c int32
	_, _, _, _, _ = ap, aq, ar, at, av
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = 8
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto c
	}
	e = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(O)%32)) ^ base.I32_rotr(g, O)
d:
	if uint32(int32(uint32(l1)>>2)) <= uint32(e) {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = 8
	if b == -1794895138 {
		goto e
	}
	i = int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(P)%32)) ^ base.I32_rotr(h, P)
f:
	Q = l1 - e<<2
	if uint32(Q) <= uint32(i) {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = 8
	if b == -1794895138 {
		goto g
	}
	k = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(R)%32)) ^ base.I32_rotr(j, R)
h:
	if uint32(Q) <= uint32(k) {
		c = d
		goto a
	}
	if (k|i)&3 != 0 {
		c = d
		goto a
	}
	S = l0 + i&-4
	T = e & -2
	U = S + T<<2
	l = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = 8
	aq = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto i
	}
	n = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(V)%32)) ^ base.I32_rotr(l, V)
j:
	if uint32(l1) <= uint32(n) {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	W = 8
	if b == -1794895138 {
		goto k
	}
	A = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(W)%32)) ^ base.I32_rotr(o, W)
l:
	if uint32(l1-n) <= uint32(A) {
		c = d
		goto a
	}
	ar = base.B2i32(b == -1794895138)
	X = int32(uint32(e) >> 1)
	B = e
	Y = n
	Z = A
	aa = X
	C = X
	ab = 0
	ac = T
m:
	D = l0 + Y
	as = int32(*(*uint8)(unsafe.Add(a, uint32(D+Z))))
	if as == 0 {
		goto n
	}
	return 0
a:
	return c
c:
	e = g
	goto d
e:
	i = h
	goto f
g:
	k = j
	goto h
i:
	n = l
	goto j
k:
	A = o
	goto l
o:
	c = f
	goto a
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if p == 0 {
		r = E
		s = p
		goto b
	}
	if p != E&255 {
		r = E
		s = p
		goto b
	}
	ad = 1
	F = l2 + ad
	G = D + ad
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if q == 0 {
		r = H
		s = q
		goto b
	}
	ae = 1
	if q == H&255 {
		F = F + ae
		G = G + ae
		goto p
	}
	r = H
	s = q
b:
	t = s - r&255
	if t != 0 {
		goto q
	}
	af = 2
	ag = l0 + int32(uint32(k)>>2)<<(uint(af)%32) + ac<<(uint(af)%32)
	u = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = 8
	at = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto r
	}
	v = int32(uint32((u^base.I32_rotr(u, int32(16)))&-16711936)>>(uint(ah)%32)) ^ base.I32_rotr(u, ah)
s:
	if uint32(v) < uint32(l1) {
		goto t
	}
	return 0
q:
	if B != 1 {
		goto u
	}
	return 0
t:
	w = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = 8
	if b == -1794895138 {
		goto v
	}
	I = int32(uint32((w^base.I32_rotr(w, int32(16)))&-16711936)>>(uint(ai)%32)) ^ base.I32_rotr(w, ai)
w:
	if uint32(l1-v) <= uint32(I) {
		c = 0
		goto a
	}
	aj = l0 + v
	au = int32(*(*uint8)(unsafe.Add(a, uint32(aj+I))))
	if au != 0 {
		goto x
	}
	ak = aj
y:
	return ak
r:
	v = u
	goto s
v:
	I = w
	goto w
x:
	ak = 0
	goto y
u:
	f = 0
	av = base.B2i32(t < f)
	if t < f {
		goto z
	}
	J = aa
A:
	if t < f {
		goto B
	}
	K = B - C
C:
	al = int32(uint32(K) >> 1)
	L = J + al
	am = S + L<<3
	x = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = 8
	if b == -1794895138 {
		goto D
	}
	y = int32(uint32((x^base.I32_rotr(x, int32(16)))&-16711936)>>(uint(an)%32)) ^ base.I32_rotr(x, an)
E:
	if uint32(l1) <= uint32(y) {
		c = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = 8
	if b == -1794895138 {
		goto F
	}
	N = int32(uint32((z^base.I32_rotr(z, int32(16)))&-16711936)>>(uint(ao)%32)) ^ base.I32_rotr(z, ao)
G:
	if uint32(N) < uint32(l1-y) {
		B = K
		Y = y
		Z = N
		aa = L
		C = al
		ab = J
		ac = L << 1
		goto m
	}
	goto o
z:
	J = ab
	goto A
B:
	K = C
	goto C
D:
	y = x
	goto E
F:
	N = z
	goto G
}
