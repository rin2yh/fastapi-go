//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25"
	"unsafe"
)

func Fn162(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, aj, n, v, ak, al, bw, am, an, ao, ap, bx, o, by, i, bz int32
	var bA, bB, bC, aq, ar, as, H, at, au, p, w, av, aw, bD, ax, ay int32
	var az, aA, bE, bF, bG, I, bH, bI, bJ, aB, aC, bK, bL, bM, aD, bN int32
	var bO, J, bP, bQ, q, aE, bR, x, aF, y, aG, K, L, N, O, z int32
	var P, aH, f, aI, aJ, Q, g, bS, aK, aL, bT, bU, bV, aM, bW, bX int32
	var R, bY, bZ, r, aN, b0, b1, b2, b3, S, b4, T, j, b5, c, aO int32
	var aP, h, aQ, A, B, b6, C, b7, b8, b9, ca, aR, cb, cc, aS, cd int32
	var U, aT, D, aU, aV, ce, cf, aW, aX, cg, aY, aZ, ch, ci, cj, V int32
	var ck, cl, cm, cn, co, cp, W, X, cq, Y, a0, Z, a1, a2, s, cr int32
	var cs, ct, aa, cu, cv, cw, k, cx, ab, a3, l, ac, ad, a4, cy, a5 int32
	var cz, cA, cB, cC, cD, a6, a7, a8, cE, a9, cF, cG, t, cH, d, ba int32
	var E, cI, bb, cJ, bc, cK, bd, cL, cM, be, cN, cO, bf, bg, bh, cP int32
	var cQ, cR, ae, cS, bi, cT, bj, bk, bl, af, cU, ag, bm, ah, bn, bo int32
	var u, cV, bp, cW, cX, F, cY, cZ, e, bq, G, c0, br, c1, bs, c2 int32
	var bt, c3, bu, b, bv, c4 int32
	_, _, _, _, _, _ = bI, b3, b4, b5, cp, cM
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	if aj == 4000 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto v
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	o = 0
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by != 0 {
		b = o
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != bz {
		goto j
	}
	bA = Fn64(m, l0)
	a = m.M
	if -1 < bA {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	b = 0
a:
	bv = l0 + 88
	c4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = c4 + -1
	return b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bx, 16891482)
	a = m.M
	goto i
v:
	v = m.G0
	ak = *(*int32)(unsafe.Add(a, uint32(n+788)))
	al = 8192
	if uint32(ak+al) < uint32(v) {
		ap = 0
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bw != 0 {
		an = 1
		ao = ak
		goto y
	}
	Fn4007(m, n)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n+788)))
	an = base.B2i32(uint32(v) <= uint32(am+al))
	ao = am
y:
	ap = an & base.B2i32(uint32(ao+-16384) <= uint32(v))
x:
	m.G0 = v
	if ap == 0 {
		goto i
	}
	goto h
j:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(bC+i<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	H = Fn165(m, l0)
	a = m.M
	if H == 0 {
		goto k
	}
	at = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	if au == 4000 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if p != 0 {
		goto z
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bB != 0 {
		b = o
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cO != 0 {
		b = o
		goto a
	}
	bf = Fn165(m, l0)
	a = m.M
	if bf == 0 {
		goto m
	}
	bg = 12
	bh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+bg)))
	if bh != cP {
		ae = bh
		goto A
	}
	cQ = Fn64(m, l0)
	a = m.M
	if cQ < 0 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(cS+ae<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cT != bg {
		bj = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae + 1
	bj = bi
C:
	bk = bj
D:
	if bk == 0 {
		goto m
	}
	bl = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if af+-1 < bl {
		u = bl
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = af<<2 + cU + -4
	bm = af
E:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(bn+-4) < 3 {
		goto F
	}
	if bn != 0 {
		u = ah
		goto n
	}
F:
	bo = bm + -1
	if 0 < bo {
		ag = ag + -4
		bm = bo
		goto E
	}
	u = ah
n:
	if u == 0 {
		b = o
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u+24)))
	bp = 20
	cW = *(*int32)(unsafe.Add(a, uint32(u+bp)))
	cX = *(*int32)(unsafe.Add(a, uint32(l0+bp)))
	F = Fn3888(m, 1, cX)
	a = m.M
	if F == 0 {
		goto G
	}
	cY = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bf
G:
	if F != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn5197(m, cZ, 36)
	a = m.M
	if e != 0 {
		goto I
	}
	G = 0
J:
	if G == 0 {
		goto K
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c0 == 0 {
		b = G
		goto a
	}
K:
	br = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(c1+88)))
	if bs == br {
		bt = br
		goto L
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = c2
L:
	if bt == 0 {
		b = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
o:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF != 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = Fn2579(m, 4)
	a = m.M
	if I != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = Fn1228(m, bH)
	a = m.M
b:
	be = l0 + 88
	cN = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cN + -1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bE, 16891482)
	a = m.M
	goto o
z:
	w = m.G0
	av = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aw = 8192
	if uint32(av+aw) < uint32(w) {
		aA = 0
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if bD != 0 {
		ay = 1
		az = av
		goto O
	}
	Fn4007(m, p)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(p+788)))
	ay = base.B2i32(uint32(w) <= uint32(ax+aw))
	az = ax
O:
	aA = ay & base.B2i32(uint32(az+-16384) <= uint32(w))
N:
	m.G0 = w
	if aA == 0 {
		goto o
	}
	goto l
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bJ != 0 {
		goto b
	}
	aB = l0 + 88
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + 1
	if aC == 4000 {
		goto P
	}
	bK = Fn5331(m)
	a = m.M
	bL = Fn4006(m, bK, 1)
	a = m.M
	if bL == 0 {
		goto Q
	}
P:
	Fn95(m, l0)
	a = m.M
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM != 0 {
		q = 0
		goto d
	}
	aD = l0 + 8
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	bO = Fn70(m, l0, 12)
	a = m.M
	if bO == 0 {
		goto p
	}
	J = Fn165(m, l0)
	a = m.M
	if J == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP == 0 {
		q = J
		goto d
	}
	bQ = Fn4469(m)
	a = m.M
	if bQ == 0 {
		q = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
R:
	q = 0
d:
	aE = l0 + 88
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bR + -1
	if q == 0 {
		goto S
	}
	x = 0
	aF = 1
	y = I
	aG = q
	K = x
	L = x
	N = x
	O = aF
	z = x
	P = aF
T:
	if z == P {
		goto U
	}
	f = y
	aI = P
V:
	*(*int32)(unsafe.Add(a, uint32(f+L))) = aG
	aJ = 8
	Q = 1
	g = z + Q
	bS = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	aK = l0 + 88
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL + Q
	if aL == 4000 {
		goto W
	}
	bT = Fn5331(m)
	a = m.M
	bU = Fn4006(m, bT, 1)
	a = m.M
	if bU == 0 {
		goto X
	}
W:
	Fn95(m, l0)
	a = m.M
X:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bV != 0 {
		r = 0
		goto e
	}
	aM = l0 + 8
	bW = *(*int32)(unsafe.Add(a, uint32(aM)))
	bX = Fn70(m, l0, 12)
	a = m.M
	if bX == 0 {
		goto q
	}
	R = Fn165(m, l0)
	a = m.M
	if R == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bY == 0 {
		r = R
		goto e
	}
	bZ = Fn4469(m)
	a = m.M
	if bZ == 0 {
		r = R
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
Y:
	r = 0
e:
	aN = l0 + 88
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = b0 + -1
	if r != 0 {
		y = f
		aG = r
		K = K + 2
		L = L + 4
		N = N + aJ
		O = O + Q
		z = g
		P = aI
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bS
	if g == 0 {
		goto Z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b1 == 0 {
		goto aa
	}
Z:
	Fn2582(m, f)
	a = m.M
	goto b
ab:
	Fn2582(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = Fn1228(m, cL)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bG
	Fn2582(m, I)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bN
	goto R
ac:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if X+-1 < W {
		s = W
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = X<<2 + cq + -4
	a0 = X
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(a1+-4) < 3 {
		goto ae
	}
	if a1 != 0 {
		s = Z
		goto r
	}
ae:
	a2 = a0 + -1
	if 0 < a2 {
		Y = Y + -4
		a0 = a2
		goto ad
	}
	s = Z
r:
	if s == 0 {
		b = W
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s+24)))
	cs = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if c != 0 {
		goto af
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aa = Fn3888(m, 1, ct)
	a = m.M
	if aa != 0 {
		goto ag
	}
	t = 0
f:
	if t != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn5197(m, cH, 36)
	a = m.M
	if d != 0 {
		goto ai
	}
	E = 0
aj:
	if E == 0 {
		goto ak
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI == 0 {
		b = E
		goto a
	}
ak:
	bb = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(cJ+88)))
	if bc == bb {
		bd = bb
		goto al
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = cK
al:
	if bd == 0 {
		b = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
am:
	Fn2582(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = Fn1228(m, co)
	a = m.M
	goto b
U:
	aH = Fn2581(m, y, N)
	a = m.M
	if aH == 0 {
		goto am
	}
	f = aH
	aI = K
	goto V
q:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bW
	goto Y
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(g) < 1073741825 {
		goto an
	}
	b3 = Fn4493(m)
	a = m.M
	c = 0
g:
	if c == 0 {
		goto ab
	}
	aO = z + 0
	if 2147483646 < uint32(aO) {
		goto s
	}
	if uint32(aO) < 3 {
		aT = 0
		goto ao
	}
	aP = 0
	h = aP
	aQ = aP
ap:
	A = 4
	B = c + A
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	C = f + h
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b6+h))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	b9 = *(*int32)(unsafe.Add(a, uint32(C+A)))
	*(*int32)(unsafe.Add(a, uint32(b8+h+A))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	aR = 8
	cb = *(*int32)(unsafe.Add(a, uint32(C+aR)))
	*(*int32)(unsafe.Add(a, uint32(ca+h+aR))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = 12
	cd = *(*int32)(unsafe.Add(a, uint32(C+aS)))
	*(*int32)(unsafe.Add(a, uint32(cc+h+aS))) = cd
	U = aQ + A
	if g&-4 != U {
		h = h + 16
		aQ = U
		goto ap
	}
	if g&3 == 0 {
		goto s
	}
	aT = U
ao:
	D = aT << 2
	aU = O & 3
aq:
	aV = 4
	ce = *(*int32)(unsafe.Add(a, uint32(c+aV)))
	cf = *(*int32)(unsafe.Add(a, uint32(f+D)))
	*(*int32)(unsafe.Add(a, uint32(ce+D))) = cf
	aW = aU + -1
	if aW != 0 {
		D = D + aV
		aU = aW
		goto aq
	}
s:
	Fn2582(m, f)
	a = m.M
	aX = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cg + -1
	aY = 12
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	if aZ != ch {
		V = aZ
		goto ar
	}
	ci = Fn64(m, l0)
	a = m.M
	if ci < 0 {
		goto as
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = cj
ar:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+V<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm != aY {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V + 1
t:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cn == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto c
an:
	if g != 0 {
		goto at
	}
	S = 0
au:
	if !(uint32(S) < 4294967284) {
		b4 = Fn4493(m)
		a = m.M
		c = 0
		goto g
	}
	T = S + 12
	j = Fn5197(m, b2, T)
	a = m.M
	if j != 0 {
		goto av
	}
	b5 = Fn4493(m)
	a = m.M
	c = 0
	goto g
at:
	S = g<<2 + -4
	goto au
av:
	if T == 0 {
		goto aw
	}
	base.MemoryFill(m, j, int32(0), T)
aw:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	c = j
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto t
af:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn3888(m, cv+1, cw)
	a = m.M
	if k != 0 {
		goto ax
	}
	t = 0
	goto f
ag:
	cu = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = H
	t = aa
	goto f
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = H
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab < 2 {
		goto u
	}
	if ab == 2 {
		a7 = 1
		goto ay
	}
	a3 = ab + -1
	l = 4
	ac = 0
az:
	ad = 4
	a4 = k + ad
	cy = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = c + ad
	cz = *(*int32)(unsafe.Add(a, uint32(a5)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+l+-4)))
	*(*int32)(unsafe.Add(a, uint32(cy+l))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(a4)))
	cC = *(*int32)(unsafe.Add(a, uint32(a5)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+l)))
	*(*int32)(unsafe.Add(a, uint32(cB+l+ad))) = cD
	a6 = ac + 2
	if a3&-2 != a6 {
		l = l + 8
		ac = a6
		goto az
	}
	if a3&1 == 0 {
		goto u
	}
	a7 = ac + 3
ay:
	a8 = 4
	cE = *(*int32)(unsafe.Add(a, uint32(k+a8)))
	a9 = a7 << 2
	cF = *(*int32)(unsafe.Add(a, uint32(c+a8)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+a9+-4)))
	*(*int32)(unsafe.Add(a, uint32(cE+a9))) = cG
u:
	t = k
	goto f
ai:
	ba = 28
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	*(*int32)(unsafe.Add(a, uint32(d+32))) = cr
	*(*int32)(unsafe.Add(a, uint32(d+ba))) = cs
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ar
	*(*int32)(unsafe.Add(a, uint32(d+20))) = as
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(d+4))) = t
	E = d
	goto aj
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c3 != 0 {
		b = o
		goto a
	}
	bu = Fn165(m, l0)
	a = m.M
	if bu != 0 {
		b = bu
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bk = 0
	goto D
I:
	bq = 28
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	*(*int32)(unsafe.Add(a, uint32(e+32))) = cV
	*(*int32)(unsafe.Add(a, uint32(e+bq))) = cW
	*(*int32)(unsafe.Add(a, uint32(e+24))) = ar
	*(*int32)(unsafe.Add(a, uint32(e+20))) = as
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+4))) = F
	G = e
	goto J
}
func Fn231(m *base.Module, l0 int32) int32 {
	a := m.M
	var cs, l, aD, aE, u, J, aF, aG, ct, aH, aI, aJ, aK, cu, aL, aM int32
	var cv, cw, cx, aN, cy, cz, aO, v, cA, aP, cB, cC, aQ, O, aR, cD int32
	var d, n, aS, aT, cE, cF, aU, w, cG, aV, cH, o, aW, cI, aX, cJ int32
	var aY, cK, aZ, cL, cM, a0, cN, P, K, c, Q, a1, x, L, a2, a3 int32
	var cO, a4, a5, a6, a7, cP, k, cQ, j, cR, cS, cT, cU, a8, y, z int32
	var R, a9, cV, cW, cX, S, cY, ba, cZ, bb, bc, T, U, V, c0, W int32
	var bd, X, be, bf, A, bg, c1, c2, c3, c4, c5, c6, c7, e, p, c8 int32
	var bh, c9, bi, da, bj, db, Y, bk, dc, dd, de, Z, df, bl, dg, bm int32
	var bn, aa, ab, ac, dh, ad, bo, ae, bp, bq, B, br, di, dj, dk, dl int32
	var dm, dn, do, f, q, dp, bs, dq, bt, dr, bu, ds, af, bv, dt, du int32
	var dv, ag, dw, bw, dx, bx, by, ah, ai, aj, dy, ak, bz, al, bA, bB int32
	var C, bC, dz, dA, dB, dC, dD, dE, dF, g, r, dG, bD, dH, bE, dI int32
	var bF, dJ, am, bG, dK, dL, dM, an, dN, bH, dO, bI, bJ, ao, ap, aq int32
	var dP, ar, bK, as, bL, bM, D, bN, dQ, dR, dS, dT, dU, dV, dW, h int32
	var s, dX, bO, dY, bP, dZ, bQ, d0, at, bR, d1, d2, d3, au, d4, bS int32
	var d5, bT, bU, av, aw, ax, d6, ay, bV, az, bW, bX, E, bY, bZ, d7 int32
	var d8, d9, ea, eb, ec, ed, i, F, ee, G, ef, eg, eh, ei, H, ej int32
	var b0, ek, b1, el, b2, em, en, b3, b4, eo, ep, eq, er, b5, b6, es int32
	var et, eu, ev, b7, b8, ew, ex, ey, ez, eA, b9, eB, ca, eC, aA, aB int32
	var cb, eD, eE, eF, eG, eH, eI, cc, eJ, N, eK, cd, b, ce, cf, eL int32
	var cg, ch, eM, eN, ci, I, eO, cj, eP, t, ck, eQ, cl, eR, cm, eS int32
	var cn, eT, eU, co, eV, aC, cp, eW, eX, eY, cq, cr int32
	cs = m.G0
	l = cs - 16
	m.G0 = l
	aD = l0 + 88
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + 1
	if aE == 4000 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto I
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aL = 12
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	if aM != cv {
		aN = aM
		goto J
	}
	cw = Fn64(m, l0)
	a = m.M
	if cw < 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = cx
J:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+aN<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	if aO == 0 {
		goto r
	}
	v = aO
L:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if cA != 1140 {
		goto M
	}
	aP = 8
	cB = *(*int32)(unsafe.Add(a, uint32(v+aP)))
	*(*int32)(unsafe.Add(a, uint32(l0+aP))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(l+aL))) = cC
	O = 1
s:
	if O == 0 {
		goto N
	}
	aR = l0 + 88
	cD = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cD + -1
t:
	eX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cr = eX
O:
	m.G0 = l + 16
	return cr
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cu, 16891482)
	a = m.M
	goto q
I:
	J = m.G0
	aF = *(*int32)(unsafe.Add(a, uint32(u+788)))
	aG = 8192
	if uint32(aF+aG) < uint32(J) {
		aK = 0
		goto P
	}
	ct = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if ct != 0 {
		aI = 1
		aJ = aF
		goto Q
	}
	Fn4007(m, u)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(u+788)))
	aI = base.B2i32(uint32(J) <= uint32(aH+aG))
	aJ = aH
Q:
	aK = aI & base.B2i32(uint32(aJ+-16384) <= uint32(J))
P:
	m.G0 = J
	if aK == 0 {
		goto q
	}
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = cq + -1
	cr = 0
	goto O
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eY = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	cq = eY + -1
	goto u
N:
	d = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = 1140
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+n<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(cF+28)))
	if aU == 0 {
		goto R
	}
	w = aU
S:
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if cG == aS {
		goto T
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if aV != 0 {
		w = aV
		goto S
	}
R:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = Fn5197(m, cH, 16)
	a = m.M
	if o != 0 {
		goto U
	}
	P = -1
v:
	if P != 0 {
		goto w
	}
	K = l0 + 88
	c = l0 + 60
	Q = n
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a1 + 1
	if a1 == 4000 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x != 0 {
		goto W
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	O = -1
	goto s
r:
	O = 0
	goto s
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if aQ != 0 {
		v = aQ
		goto L
	}
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ce + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	goto t
w:
	cp = l0 + 88
	eW = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = eW + -1
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = aT
	a0 = 8
	cN = *(*int32)(unsafe.Add(a, uint32(l0+a0)))
	*(*int32)(unsafe.Add(a, uint32(w+a0))) = cN
	P = 0
	goto v
U:
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(o+aW))) = aT
	cI = *(*int32)(unsafe.Add(a, uint32(l0+aW)))
	aX = cI + n<<2
	cJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 28
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+aY)))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = cK
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	aZ = 8
	cL = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	*(*int32)(unsafe.Add(a, uint32(o+aZ))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(cM+aY))) = o
	P = 0
	goto v
z:
	k = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cQ != 0 {
		b = k
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j != cR {
		goto X
	}
	cS = Fn64(m, l0)
	a = m.M
	if cS < 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if cT != 0 {
		b = k
		goto a
	}
X:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU+j<<2)))
	y = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	z = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	R = Fn231(m, l0)
	a = m.M
	if R == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a9 != cV {
		S = a9
		goto Y
	}
	cW = Fn64(m, l0)
	a = m.M
	if cW < 0 {
		goto Z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = cX
Y:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(cY+S<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cZ != 16 {
		bb = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S + 1
	bb = ba
aa:
	bc = bb
ab:
	if bc == 0 {
		goto c
	}
	T = Fn233(m, l0)
	a = m.M
	if T == 0 {
		goto c
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V+-1 < U {
		A = U
		goto A
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = V<<2 + c0 + -4
	bd = V
ac:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(be+-4) < 3 {
		goto ad
	}
	if be != 0 {
		A = X
		goto A
	}
ad:
	bf = bd + -1
	if 0 < bf {
		W = W + -4
		bd = bf
		goto ac
	}
	A = X
A:
	if A == 0 {
		b = U
		goto a
	}
	bg = 20
	c1 = *(*int32)(unsafe.Add(a, uint32(A+bg)))
	c2 = *(*int32)(unsafe.Add(a, uint32(A+24)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+bg)))
	if R != 0 {
		goto ae
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, c5, 16850579)
	a = m.M
	p = c4
d:
	if p == 0 {
		goto af
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c8 == 0 {
		b = p
		goto a
	}
af:
	bh = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*int32)(unsafe.Add(a, uint32(c9+88)))
	if bi == bh {
		bj = bh
		goto ag
	}
	da = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bj = da
ag:
	if bj == 0 {
		b = p
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cP, 16891482)
	a = m.M
	goto z
W:
	L = m.G0
	a2 = *(*int32)(unsafe.Add(a, uint32(x+788)))
	a3 = 8192
	if uint32(a2+a3) < uint32(L) {
		a7 = 0
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x+792)))
	if cO != 0 {
		a5 = 1
		a6 = a2
		goto ai
	}
	Fn4007(m, x)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(x+788)))
	a5 = base.B2i32(uint32(L) <= uint32(a4+a3))
	a6 = a4
ai:
	a7 = a5 & base.B2i32(uint32(a6+-16384) <= uint32(L))
ah:
	m.G0 = L
	if a7 == 0 {
		goto z
	}
	goto x
a:
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if eL != 0 {
		cq = cf
		goto u
	}
	if b == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if cg <= Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	ch = 1140
	eM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+n<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(eN+28)))
	if ci == 0 {
		goto aj
	}
	I = ci
ak:
	eO = *(*int32)(unsafe.Add(a, uint32(I)))
	if eO == ch {
		goto al
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if cj != 0 {
		I = cj
		goto ak
	}
aj:
	eP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn5197(m, eP, 16)
	a = m.M
	if t != 0 {
		goto am
	}
	aC = -1
B:
	if aC == 0 {
		Q = cg
		goto V
	}
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if db != 0 {
		b = k
		goto a
	}
	Y = Fn231(m, l0)
	a = m.M
	if Y == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bk != dc {
		Z = bk
		goto an
	}
	dd = Fn64(m, l0)
	a = m.M
	if dd < 0 {
		goto ao
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = de
an:
	df = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(df+Z<<2)))
	dg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if dg != 17 {
		bm = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z + 1
	bm = bl
ap:
	bn = bm
aq:
	if bn == 0 {
		goto e
	}
	aa = Fn233(m, l0)
	a = m.M
	if aa == 0 {
		goto e
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ac+-1 < ab {
		B = ab
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = ac<<2 + dh + -4
	bo = ac
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	bp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(bp+-4) < 3 {
		goto as
	}
	if bp != 0 {
		B = ae
		goto C
	}
as:
	bq = bo + -1
	if 0 < bq {
		ad = ad + -4
		bo = bq
		goto ar
	}
	B = ae
C:
	if B == 0 {
		b = ab
		goto a
	}
	br = 20
	di = *(*int32)(unsafe.Add(a, uint32(B+br)))
	dj = *(*int32)(unsafe.Add(a, uint32(B+24)))
	dk = *(*int32)(unsafe.Add(a, uint32(l0+br)))
	if Y != 0 {
		goto at
	}
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dm, 16850579)
	a = m.M
	q = dl
f:
	if q == 0 {
		goto au
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if dp == 0 {
		b = q
		goto a
	}
au:
	bs = 0
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*int32)(unsafe.Add(a, uint32(dq+88)))
	if bt == bs {
		bu = bs
		goto av
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	bu = dr
av:
	if bu != 0 {
		goto b
	}
	b = q
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bc = 0
	goto ab
ae:
	if T == 0 {
		c6 = 0
		c7 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, c7, 16850543)
		a = m.M
		p = c6
		goto d
	}
	e = Fn5197(m, c3, 36)
	a = m.M
	if e == 0 {
		p = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	*(*int32)(unsafe.Add(a, uint32(e+32))) = c2
	*(*int32)(unsafe.Add(a, uint32(e+28))) = c1
	*(*int32)(unsafe.Add(a, uint32(e+24))) = y
	*(*int32)(unsafe.Add(a, uint32(e+20))) = z
	*(*int32)(unsafe.Add(a, uint32(e+12))) = T
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 3
	*(*int32)(unsafe.Add(a, uint32(e+4))) = R
	p = e
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if ds != 0 {
		b = k
		goto a
	}
	af = Fn231(m, l0)
	a = m.M
	if af == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bv != dt {
		ag = bv
		goto aw
	}
	du = Fn64(m, l0)
	a = m.M
	if du < 0 {
		goto ax
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = dv
aw:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(dw+ag<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dx != 47 {
		bx = 0
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	bx = bw
ay:
	by = bx
az:
	if by == 0 {
		goto g
	}
	ah = Fn233(m, l0)
	a = m.M
	if ah == 0 {
		goto g
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aj+-1 < ai {
		C = ai
		goto D
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = aj<<2 + dy + -4
	bz = aj
aA:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(bA+-4) < 3 {
		goto aB
	}
	if bA != 0 {
		C = al
		goto D
	}
aB:
	bB = bz + -1
	if 0 < bB {
		ak = ak + -4
		bz = bB
		goto aA
	}
	C = al
D:
	if C == 0 {
		b = ai
		goto a
	}
	bC = 20
	dz = *(*int32)(unsafe.Add(a, uint32(C+bC)))
	dA = *(*int32)(unsafe.Add(a, uint32(C+24)))
	dB = *(*int32)(unsafe.Add(a, uint32(l0+bC)))
	if af != 0 {
		goto aC
	}
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dD, 16850579)
	a = m.M
	r = dC
h:
	if r == 0 {
		goto aD
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if dG == 0 {
		b = r
		goto a
	}
aD:
	bD = 0
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*int32)(unsafe.Add(a, uint32(dH+88)))
	if bE == bD {
		bF = bD
		goto aE
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = dI
aE:
	if bF != 0 {
		goto b
	}
	b = r
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = 0
	goto aq
at:
	if aa == 0 {
		dn = 0
		do = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, do, 16850543)
		a = m.M
		q = dn
		goto f
	}
	f = Fn5197(m, dk, 36)
	a = m.M
	if f == 0 {
		q = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int32)(unsafe.Add(a, uint32(f+32))) = dj
	*(*int32)(unsafe.Add(a, uint32(f+28))) = di
	*(*int32)(unsafe.Add(a, uint32(f+24))) = y
	*(*int32)(unsafe.Add(a, uint32(f+20))) = z
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 5
	*(*int32)(unsafe.Add(a, uint32(f+4))) = Y
	q = f
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dJ != 0 {
		b = k
		goto a
	}
	am = Fn231(m, l0)
	a = m.M
	if am == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bG != dK {
		an = bG
		goto aF
	}
	dL = Fn64(m, l0)
	a = m.M
	if dL < 0 {
		goto aG
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = dM
aF:
	dN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(dN+an<<2)))
	dO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dO != 24 {
		bI = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = an + 1
	bI = bH
aH:
	bJ = bI
aI:
	if bJ == 0 {
		goto i
	}
	ao = Fn233(m, l0)
	a = m.M
	if ao == 0 {
		goto i
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aq+-1 < ap {
		D = ap
		goto E
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = aq<<2 + dP + -4
	bK = aq
aJ:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(bL+-4) < 3 {
		goto aK
	}
	if bL != 0 {
		D = as
		goto E
	}
aK:
	bM = bK + -1
	if 0 < bM {
		ar = ar + -4
		bK = bM
		goto aJ
	}
	D = as
E:
	if D == 0 {
		b = ap
		goto a
	}
	bN = 20
	dQ = *(*int32)(unsafe.Add(a, uint32(D+bN)))
	dR = *(*int32)(unsafe.Add(a, uint32(D+24)))
	dS = *(*int32)(unsafe.Add(a, uint32(l0+bN)))
	if am != 0 {
		goto aL
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dU, 16850579)
	a = m.M
	s = dT
j:
	if s == 0 {
		goto aM
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if dX == 0 {
		b = s
		goto a
	}
aM:
	bO = 0
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*int32)(unsafe.Add(a, uint32(dY+88)))
	if bP == bO {
		bQ = bO
		goto aN
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = dZ
aN:
	if bQ != 0 {
		goto b
	}
	b = s
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = 0
	goto az
aC:
	if ah == 0 {
		dE = 0
		dF = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, dF, 16850543)
		a = m.M
		r = dE
		goto h
	}
	g = Fn5197(m, dB, 36)
	a = m.M
	if g == 0 {
		r = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	*(*int32)(unsafe.Add(a, uint32(g+32))) = dA
	*(*int32)(unsafe.Add(a, uint32(g+28))) = dz
	*(*int32)(unsafe.Add(a, uint32(g+24))) = y
	*(*int32)(unsafe.Add(a, uint32(g+20))) = z
	*(*int32)(unsafe.Add(a, uint32(g+12))) = ah
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 13
	*(*int32)(unsafe.Add(a, uint32(g+4))) = af
	r = g
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d0 != 0 {
		b = k
		goto a
	}
	at = Fn231(m, l0)
	a = m.M
	if at == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bR != d1 {
		au = bR
		goto aO
	}
	d2 = Fn64(m, l0)
	a = m.M
	if d2 < 0 {
		goto aP
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = d3
aO:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(d4+au<<2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if d5 != 49 {
		bT = 0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = au + 1
	bT = bS
aQ:
	bU = bT
aR:
	if bU == 0 {
		goto k
	}
	av = Fn233(m, l0)
	a = m.M
	if av == 0 {
		goto k
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ax+-1 < aw {
		E = aw
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = ax<<2 + d6 + -4
	bV = ax
aS:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(bW+-4) < 3 {
		goto aT
	}
	if bW != 0 {
		E = az
		goto F
	}
aT:
	bX = bV + -1
	if 0 < bX {
		ay = ay + -4
		bV = bX
		goto aS
	}
	E = az
F:
	if E == 0 {
		b = aw
		goto a
	}
	bY = 5
	bZ = 20
	d7 = *(*int32)(unsafe.Add(a, uint32(E+bZ)))
	d8 = *(*int32)(unsafe.Add(a, uint32(E+24)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+bZ)))
	if at != 0 {
		goto aU
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eb, 16850579)
	a = m.M
	F = ea
l:
	ee = m.G0
	G = ee - 16
	m.G0 = G
	if F != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = 0
G:
	m.G0 = G + 16
	if H == 0 {
		goto aW
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if ej == 0 {
		b = H
		goto a
	}
aW:
	b0 = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if b1 == b0 {
		b2 = b0
		goto aX
	}
	el = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	b2 = el
aX:
	if b2 != 0 {
		goto b
	}
	b = H
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bJ = 0
	goto aI
aL:
	if ao == 0 {
		dV = 0
		dW = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, dW, 16850543)
		a = m.M
		s = dV
		goto j
	}
	h = Fn5197(m, dS, 36)
	a = m.M
	if h == 0 {
		s = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	*(*int32)(unsafe.Add(a, uint32(h+32))) = dR
	*(*int32)(unsafe.Add(a, uint32(h+28))) = dQ
	*(*int32)(unsafe.Add(a, uint32(h+24))) = y
	*(*int32)(unsafe.Add(a, uint32(h+20))) = z
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ao
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(h+4))) = am
	s = h
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	em = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if em == 0 {
		goto aY
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if en != 0 {
		b = k
		goto a
	}
	b3 = l0 + 88
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4 + 1
	if b4 == 4000 {
		goto aZ
	}
	eo = Fn5331(m)
	a = m.M
	ep = Fn4006(m, eo, 1)
	a = m.M
	if ep == 0 {
		goto a0
	}
aZ:
	Fn95(m, l0)
	a = m.M
a0:
	eq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eq == 0 {
		goto a1
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	N = er
m:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
aY:
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if eK != 0 {
		b = k
		goto a
	}
	cd = Fn233(m, l0)
	a = m.M
	if cd != 0 {
		b = cd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	b = 0
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bU = 0
	goto aR
aU:
	if av == 0 {
		ec = 0
		ed = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ed, 16850543)
		a = m.M
		F = ec
		goto l
	}
	i = Fn5197(m, d9, 36)
	a = m.M
	if i == 0 {
		F = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	*(*int32)(unsafe.Add(a, uint32(i+32))) = d8
	*(*int32)(unsafe.Add(a, uint32(i+28))) = d7
	*(*int32)(unsafe.Add(a, uint32(i+24))) = y
	*(*int32)(unsafe.Add(a, uint32(i+20))) = z
	*(*int32)(unsafe.Add(a, uint32(i+12))) = av
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(i+4))) = at
	F = i
	goto l
aV:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if bY <= ef {
		H = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = 16813696
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bY
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[3]))
	ei = Fn88(m, l0, eh, eg, 16842889, G)
	a = m.M
	H = ei
	goto G
a1:
	b5 = l0 + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 + 1
	es = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b6 == 4000 {
		goto a2
	}
	et = Fn5331(m)
	a = m.M
	eu = Fn4006(m, et, 1)
	a = m.M
	if eu == 0 {
		goto a3
	}
a2:
	Fn95(m, l0)
	a = m.M
a3:
	ev = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ev != 0 {
		goto n
	}
	b7 = l0 + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ew = Fn70(m, l0, 14)
	a = m.M
	if ew != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	ex = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ex != 0 {
		goto n
	}
	ey = Fn70(m, l0, 15)
	a = m.M
	if ey != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b8
	ez = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ez != 0 {
		goto n
	}
	eA = Fn70(m, l0, 31)
	a = m.M
	if eA != 0 {
		goto o
	}
n:
	b9 = l0 + 88
	eB = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = eB + -1
H:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = es
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	N = eJ
	goto m
o:
	ca = l0 + 88
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = eC + -1
	aA = Fn70(m, l0, 721)
	a = m.M
	if aA == 0 {
		goto H
	}
	aB = Fn233(m, l0)
	a = m.M
	if aB == 0 {
		goto H
	}
	cb = 0
	eD = *(*int32)(unsafe.Add(a, _consts[3]))
	eE = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	eF = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	eG = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	eH = *(*int32)(unsafe.Add(a, uint32(aB+32)))
	Fn198(m, l0, eD, eE, eF, eG, eH, 16923472, cb)
	a = m.M
	eI = Fn4469(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if eI == cb {
		N = cc
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = cc
	goto m
al:
	*(*int32)(unsafe.Add(a, uint32(I+4))) = b
	co = 8
	eV = *(*int32)(unsafe.Add(a, uint32(l0+co)))
	*(*int32)(unsafe.Add(a, uint32(I+co))) = eV
	aC = 0
	goto B
am:
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(t+ck))) = b
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+ck)))
	cl = eQ + n<<2
	eR = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 28
	eS = *(*int32)(unsafe.Add(a, uint32(eR+cm)))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = eS
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	cn = 8
	eT = *(*int32)(unsafe.Add(a, uint32(l0+cn)))
	*(*int32)(unsafe.Add(a, uint32(t+cn))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(eU+cm))) = t
	aC = 0
	goto B
}
func Fn249(m *base.Module, l0 int32) int32 {
	a := m.M
	var bk, c, E, F, h, o, G, H, bl, I, J, K, L, bm, bn, N int32
	var bo, O, P, bp, bq, br, Q, bs, bt, R, i, bu, S, bv, bw, T int32
	var q, U, bx, f, by, bz, V, bA, bB, W, X, Y, Z, bC, r, s int32
	var j, p, aa, ab, bD, ac, ad, ae, af, bE, ag, ah, bF, ai, bG, d int32
	var t, bH, bI, aj, bJ, bK, bL, bM, ak, bN, bO, al, bP, am, an, bQ int32
	var u, ao, ap, aq, ar, bR, as, bS, at, bT, au, av, aw, bU, ax, ay int32
	var bV, e, v, bW, bX, az, bY, bZ, b0, b1, aA, b2, b3, aB, b4, aC int32
	var aD, b5, w, aE, aF, aG, aH, b6, aI, b7, aJ, b8, aK, aL, aM, b9 int32
	var aN, ca, cb, k, aO, aP, cc, aQ, aR, x, cd, y, aS, z, aT, aU int32
	var l, aV, ce, aW, cf, cg, ch, aX, ci, aY, cj, aZ, ck, a0, a1, cl int32
	var cm, a2, cn, a3, a4, A, co, B, a5, C, a6, a7, n, a8, cp, a9 int32
	var cq, cr, cs, ba, ct, D, cu, bb, cv, bc, cw, bd, be, cx, cy, cz int32
	var g, bf, cA, bg, cB, bh, cC, bi, cD, cE, bj, cF, cG, b int32
	_, _ = bR, b6
	bk = m.G0
	c = bk - 16
	m.G0 = c
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn == 0 {
		goto q
	}
	N = l0 + 88
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + -1
	b = 0
a:
	m.G0 = c + 16
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bm, 16891482)
	a = m.M
	goto f
p:
	o = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = 8192
	if uint32(G+H) < uint32(o) {
		L = 0
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if bl != 0 {
		J = 1
		K = G
		goto s
	}
	Fn4007(m, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = base.B2i32(uint32(o) <= uint32(I+H))
	K = I
s:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(o))
r:
	m.G0 = o
	if L == 0 {
		goto f
	}
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	O = 12
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P != bp {
		Q = P
		goto t
	}
	bq = Fn64(m, l0)
	a = m.M
	if bq < 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = br
t:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+Q<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if R == 0 {
		goto g
	}
	i = R
v:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if bu != 1173 {
		goto w
	}
	S = 8
	bv = *(*int32)(unsafe.Add(a, uint32(i+S)))
	*(*int32)(unsafe.Add(a, uint32(l0+S))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(c+O))) = bw
	q = 1
h:
	if q == 0 {
		goto x
	}
	U = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bx + -1
y:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = cG
	goto a
x:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != by {
		goto i
	}
	bz = Fn64(m, l0)
	a = m.M
	if -1 < bz {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = l0 + 88
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bA + -1
	b = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = -1
	goto h
g:
	q = 0
	goto h
w:
	T = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if T != 0 {
		i = T
		goto v
	}
	goto g
i:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(bB+f<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(W+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bC == 0 {
		aO = Z
		goto j
	}
	r = l0 + 88
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = s + -1
	b = 0
	goto a
j:
	if aO == 0 {
		goto A
	}
	aP = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cc + -1
	b = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	if s == 4000 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto B
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag == 0 {
		goto C
	}
	ah = l0 + 88
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bF + -1
	k = ag
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aO = k
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bE, 16891482)
	a = m.M
	goto l
B:
	p = m.G0
	aa = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ab = 8192
	if uint32(aa+ab) < uint32(p) {
		af = 0
		goto D
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if bD != 0 {
		ad = 1
		ae = aa
		goto E
	}
	Fn4007(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ad = base.B2i32(uint32(p) <= uint32(ac+ab))
	ae = ac
E:
	af = ad & base.B2i32(uint32(ae+-16384) <= uint32(p))
D:
	m.G0 = p
	if af == 0 {
		goto l
	}
	goto k
C:
	ai = l0 + 8
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	d = Fn283(m, l0)
	a = m.M
	if d == 0 {
		goto m
	}
	t = Fn284(m, l0)
	a = m.M
	if t == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	if d != 0 {
		goto F
	}
	aj = -1
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+aj<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+20)))
	if d != 0 {
		goto H
	}
	ak = -1
I:
	bN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+ak<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(bO+24)))
	bP = *(*int32)(unsafe.Add(a, uint32(t+28)))
	am = *(*int32)(unsafe.Add(a, uint32(t+32)))
	an = 0
	bQ = m.G0
	u = bQ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = an
	ao = -5
	if al == ao {
		goto J
	}
	ap = al + 1
K:
	aq = -5
	if am == aq {
		goto L
	}
	ar = am + 1
M:
	bR = Fn89(m, l0, bH, bL, ap, bP, ar, 16812639, an)
	a = m.M
	m.G0 = u + 16
	as = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if at == as {
		au = as
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bT
N:
	if au != 0 {
		av = 1
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = av
		aw = l0 + 88
		bU = *(*int32)(unsafe.Add(a, uint32(aw)))
		*(*int32)(unsafe.Add(a, uint32(aw))) = bU + -1
		k = av
		goto c
	}
d:
	aN = l0 + 88
	ca = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ca + -1
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	k = cb
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(ai))) = bG
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax == 0 {
		goto O
	}
	ay = l0 + 88
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bV + -1
	k = ax
	goto c
F:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = bI + -1
	goto G
H:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = bM + -1
	goto I
J:
	ap = ao
	goto K
L:
	ar = aq
	goto M
O:
	e = Fn285(m, l0)
	a = m.M
	if e == 0 {
		goto d
	}
	v = Fn286(m, l0)
	a = m.M
	if v == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	if e != 0 {
		goto P
	}
	az = -1
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+az<<2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+20)))
	if e != 0 {
		goto R
	}
	aA = -1
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+aA<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(b3+24)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(v+32)))
	aD = 0
	b5 = m.G0
	w = b5 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD
	aE = -5
	if aB == aE {
		goto T
	}
	aF = aB + 1
U:
	aG = -5
	if aC == aG {
		goto V
	}
	aH = aC + 1
W:
	b6 = Fn89(m, l0, bW, b0, aF, b4, aH, 16812639, aD)
	a = m.M
	m.G0 = w + 16
	aI = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if aJ == aI {
		aK = aI
		goto X
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = b8
X:
	if aK == 0 {
		goto d
	}
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = aL
	aM = l0 + 88
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b9 + -1
	k = aL
	goto c
P:
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	az = bX + -1
	goto Q
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = b1 + -1
	goto S
T:
	aF = aE
	goto U
V:
	aH = aG
	goto W
A:
	aQ = Fn283(m, l0)
	a = m.M
	if aQ == 0 {
		goto Y
	}
	aR = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x+-1 < aR {
		l = aR
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = x<<2 + cd + -4
	aS = x
Z:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aT+-4) < 3 {
		goto aa
	}
	if aT != 0 {
		l = z
		goto n
	}
aa:
	aU = aS + -1
	if 0 < aU {
		y = y + -4
		aS = aU
		goto Z
	}
	l = z
n:
	if l != 0 {
		goto ab
	}
	aV = l0 + 88
	ce = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ce + -1
	b = 0
	goto a
b:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, cz, 16)
	a = m.M
	if g != 0 {
		goto ac
	}
ad:
	bj = l0 + 88
	cF = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cF + -1
	goto y
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm == 0 {
		goto ae
	}
	a2 = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cn + -1
	b = 0
	goto a
ab:
	aW = 20
	cf = *(*int32)(unsafe.Add(a, uint32(l+aW)))
	cg = *(*int32)(unsafe.Add(a, uint32(l+24)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+aW)))
	aX = Fn140(m, l0, aQ, Y, X, cf, cg, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	if aX == 0 {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ci == 0 {
		goto b
	}
af:
	aY = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(cj+88)))
	if aZ == aY {
		a0 = aY
		goto ag
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = ck
ag:
	if a0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = l0 + 88
	cl = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cl + -1
	b = 0
	goto a
ae:
	a3 = Fn285(m, l0)
	a = m.M
	if a3 == 0 {
		goto ah
	}
	a4 = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A+-1 < a4 {
		n = a4
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = A<<2 + co + -4
	a5 = A
ai:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(a6+-4) < 3 {
		goto aj
	}
	if a6 != 0 {
		n = C
		goto o
	}
aj:
	a7 = a5 + -1
	if 0 < a7 {
		B = B + -4
		a5 = a7
		goto ai
	}
	n = C
o:
	if n != 0 {
		goto ak
	}
	a8 = l0 + 88
	cp = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cp + -1
	b = 0
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
ak:
	a9 = 20
	cq = *(*int32)(unsafe.Add(a, uint32(n+a9)))
	cr = *(*int32)(unsafe.Add(a, uint32(n+24)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0+a9)))
	ba = Fn141(m, l0, a3)
	a = m.M
	if ba != 0 {
		goto al
	}
	D = 0
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	if D == 0 {
		goto an
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cu == 0 {
		goto b
	}
an:
	bb = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if bc == bb {
		bd = bb
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = cw
ao:
	if bd == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = l0 + 88
	cx = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cx + -1
	b = 0
	goto a
al:
	ct = Fn3790(m, ba, Y, X, cq, cr, cs)
	a = m.M
	D = ct
	goto am
ac:
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(g+bf))) = cy
	cA = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	bg = cA + f<<2
	cB = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = 28
	cC = *(*int32)(unsafe.Add(a, uint32(cB+bh)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = cC
	*(*int32)(unsafe.Add(a, uint32(g))) = 1173
	bi = 8
	cD = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	*(*int32)(unsafe.Add(a, uint32(g+bi))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(cE+bh))) = g
	goto ad
}
func Fn264(m *base.Module, l0 int32) int32 {
	a := m.M
	var cc, j, ao, ap, s, E, aq, ar, cd, as, at, au, av, ce, aw, ax int32
	var cf, cg, ch, ay, ci, cj, az, t, ck, aA, cl, cm, aB, K, aC, cn int32
	var i, l, aD, aE, co, cp, aF, u, cq, aG, cr, n, aH, cs, aI, ct int32
	var aJ, cu, aK, cv, cw, aL, cx, L, F, c, N, aM, v, G, aN, aO int32
	var cy, aP, aQ, aR, aS, cz, d, cA, k, cB, cC, cD, cE, aT, H, I int32
	var O, aU, cF, cG, cH, P, cI, aV, cJ, aW, aX, aY, cK, cL, cM, Q int32
	var cN, o, cO, cP, aZ, a0, cQ, cR, a1, cS, cT, cU, cV, a2, w, cW int32
	var a3, R, cX, S, a4, T, a5, a6, x, a7, a8, cY, cZ, c0, c1, c2 int32
	var c3, c4, e, p, c5, a9, c6, ba, c7, bb, c8, U, bc, c9, da, db int32
	var V, dc, bd, dd, be, bf, W, bg, de, df, dg, X, dh, bh, di, bi int32
	var bj, dj, bk, Y, dk, Z, bl, aa, bm, bn, y, bo, dl, dm, dn, do int32
	var dp, dq, dr, f, bp, q, ds, bq, dt, br, du, bs, dv, ab, bt, dw int32
	var bu, ac, dx, ad, bv, ae, bw, bx, z, dy, by, dz, dA, J, dB, dC int32
	var dD, dE, g, A, dF, bz, dG, bA, dH, bB, dI, af, bC, dJ, dK, dL int32
	var ag, dM, bD, dN, bE, bF, ah, dO, bG, bH, dP, dQ, dR, ai, dS, bI int32
	var dT, bJ, bK, dU, bL, aj, dV, ak, bM, al, bN, bO, B, dW, dX, bP int32
	var dY, dZ, bQ, bR, d0, d1, d2, h, C, d3, bS, d4, bT, d5, bU, d6 int32
	var am, d7, d8, bV, d9, bW, ea, bX, eb, b, bY, bZ, ec, b0, b1, ed int32
	var ee, b2, D, ef, b3, eg, r, b4, eh, b5, ei, b6, ej, b7, ek, el int32
	var b8, em, an, b9, en, ca, eo, cb int32
	cc = m.G0
	j = cc - 16
	m.G0 = j
	ao = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	if ap == 4000 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if s != 0 {
		goto D
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aw = 12
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	if ax != cf {
		ay = ax
		goto E
	}
	cg = Fn64(m, l0)
	a = m.M
	if cg < 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = ch
E:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+ay<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	if az == 0 {
		goto m
	}
	t = az
G:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if ck != 1201 {
		goto H
	}
	aA = 8
	cl = *(*int32)(unsafe.Add(a, uint32(t+aA)))
	*(*int32)(unsafe.Add(a, uint32(l0+aA))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(j+aw))) = cm
	K = 1
n:
	if K == 0 {
		goto I
	}
	aC = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cn + -1
o:
	eo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = eo
J:
	m.G0 = j + 16
	return cb
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ce, 16891482)
	a = m.M
	goto l
D:
	E = m.G0
	aq = *(*int32)(unsafe.Add(a, uint32(s+788)))
	ar = 8192
	if uint32(aq+ar) < uint32(E) {
		av = 0
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s+792)))
	if cd != 0 {
		at = 1
		au = aq
		goto L
	}
	Fn4007(m, s)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(s+788)))
	at = base.B2i32(uint32(E) <= uint32(as+ar))
	au = as
L:
	av = at & base.B2i32(uint32(au+-16384) <= uint32(E))
K:
	m.G0 = E
	if av == 0 {
		goto l
	}
	goto k
I:
	i = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = 1201
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	co = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+l<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	if aF == 0 {
		goto M
	}
	u = aF
N:
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if cq == aD {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if aG != 0 {
		u = aG
		goto N
	}
M:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = Fn5197(m, cr, 16)
	a = m.M
	if n != 0 {
		goto P
	}
	L = -1
p:
	if L != 0 {
		goto q
	}
	F = l0 + 88
	c = l0 + 60
	N = l
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aM + 1
	if aM == 4000 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto R
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = -1
	goto n
m:
	K = 0
	goto n
H:
	aB = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if aB != 0 {
		t = aB
		goto G
	}
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bY + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ca + -1
	cb = 0
	goto J
q:
	b9 = l0 + 88
	en = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = en + -1
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = aE
	aL = 8
	cx = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	*(*int32)(unsafe.Add(a, uint32(u+aL))) = cx
	L = 0
	goto p
P:
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(n+aH))) = aE
	cs = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aI = cs + l<<2
	ct = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 28
	cu = *(*int32)(unsafe.Add(a, uint32(ct+aJ)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cu
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	aK = 8
	cv = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	*(*int32)(unsafe.Add(a, uint32(n+aK))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(cw+aJ))) = n
	L = 0
	goto p
u:
	d = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA != 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != cB {
		goto S
	}
	cC = Fn64(m, l0)
	a = m.M
	if cC < 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if cD != 0 {
		b = d
		goto a
	}
S:
	cE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(cE+k<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	I = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	O = Fn264(m, l0)
	a = m.M
	if O == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aU != cF {
		P = aU
		goto T
	}
	cG = Fn64(m, l0)
	a = m.M
	if cG < 0 {
		goto U
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = cH
T:
	cI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(cI+P<<2)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cJ != 23 {
		aW = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	aW = aV
V:
	aX = aW
W:
	if aX == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aY != cK {
		Q = aY
		goto X
	}
	cL = Fn64(m, l0)
	a = m.M
	if cL < 0 {
		goto Y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = cM
X:
	cN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(cN+Q<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if cO != 1 {
		a2 = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q + 1
	cP = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aZ = Fn793(m, cP)
	a = m.M
	if aZ != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
f:
	if w == 0 {
		goto d
	}
	cW = Fn66(m, 1, 21, l0)
	a = m.M
	if cW == 0 {
		goto d
	}
	a3 = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+-1 < a3 {
		x = a3
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + cX + -4
	a4 = R
aa:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(a5+-4) < 3 {
		goto ab
	}
	if a5 != 0 {
		x = T
		goto w
	}
ab:
	a6 = a4 + -1
	if 0 < a6 {
		S = S + -4
		a4 = a6
		goto aa
	}
	x = T
w:
	if x == 0 {
		b = d
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a8 = 20
	cY = *(*int32)(unsafe.Add(a, uint32(x+a8)))
	cZ = *(*int32)(unsafe.Add(a, uint32(x+24)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+a8)))
	if O != 0 {
		goto ac
	}
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, c2, 16889630)
	a = m.M
	p = c1
g:
	if p == 0 {
		goto ad
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c5 == 0 {
		b = p
		goto a
	}
ad:
	a9 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(c6+88)))
	if ba == a9 {
		bb = a9
		goto ae
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = c7
ae:
	if bb == 0 {
		b = p
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ca = eb + -1
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cz, 16891482)
	a = m.M
	goto u
R:
	G = m.G0
	aN = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aO = 8192
	if uint32(aN+aO) < uint32(G) {
		aS = 0
		goto af
	}
	cy = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if cy != 0 {
		aQ = 1
		aR = aN
		goto ag
	}
	Fn4007(m, v)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aQ = base.B2i32(uint32(G) <= uint32(aP+aO))
	aR = aP
ag:
	aS = aQ & base.B2i32(uint32(aR+-16384) <= uint32(G))
af:
	m.G0 = G
	if aS == 0 {
		goto u
	}
	goto r
a:
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if ec != 0 {
		ca = bZ
		goto t
	}
	if b == 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b0 <= N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	b1 = 1201
	ed = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+l<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ee+28)))
	if b2 == 0 {
		goto ah
	}
	D = b2
ai:
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if ef == b1 {
		goto aj
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if b3 != 0 {
		D = b3
		goto ai
	}
ah:
	eg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = Fn5197(m, eg, 16)
	a = m.M
	if r != 0 {
		goto ak
	}
	an = -1
x:
	if an == 0 {
		N = b0
		goto Q
	}
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c8 != 0 {
		b = d
		goto a
	}
	U = Fn264(m, l0)
	a = m.M
	if U == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bc != c9 {
		V = bc
		goto al
	}
	da = Fn64(m, l0)
	a = m.M
	if da < 0 {
		goto am
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = db
al:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(dc+V<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dd != 9 {
		be = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V + 1
	be = bd
an:
	bf = be
ao:
	if bf == 0 {
		goto c
	}
	W = Fn239(m, l0)
	a = m.M
	if W == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	de = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bg != de {
		X = bg
		goto ap
	}
	df = Fn64(m, l0)
	a = m.M
	if df < 0 {
		goto aq
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = dg
ap:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(dh+X<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(bh)))
	if di != 10 {
		bi = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	bi = bh
ar:
	bj = bi
as:
	if bj == 0 {
		goto c
	}
	dj = Fn66(m, 1, 21, l0)
	a = m.M
	if dj == 0 {
		goto c
	}
	bk = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Y+-1 < bk {
		y = bk
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = Y<<2 + dk + -4
	bl = Y
at:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bm+-4) < 3 {
		goto au
	}
	if bm != 0 {
		y = aa
		goto y
	}
au:
	bn = bl + -1
	if 0 < bn {
		Z = Z + -4
		bl = bn
		goto at
	}
	y = aa
y:
	if y == 0 {
		b = d
		goto a
	}
	bo = 20
	dl = *(*int32)(unsafe.Add(a, uint32(y+bo)))
	dm = *(*int32)(unsafe.Add(a, uint32(y+24)))
	dn = *(*int32)(unsafe.Add(a, uint32(l0+bo)))
	if U != 0 {
		goto av
	}
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dp, 16786829)
	a = m.M
	q = do
h:
	if q == 0 {
		goto aw
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if ds == 0 {
		b = q
		goto a
	}
aw:
	bq = 0
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*int32)(unsafe.Add(a, uint32(dt+88)))
	if br == bq {
		bs = bq
		goto ax
	}
	du = *(*int32)(unsafe.Add(a, uint32(br+4)))
	bs = du
ax:
	if bs == 0 {
		b = q
		goto a
	}
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = 0
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
	goto f
v:
	w = a2
	goto f
Z:
	a0 = Fn75(m, l0, aZ)
	a = m.M
	if a0 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		w = 0
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(o+16)))
	a1 = 20
	cS = *(*int32)(unsafe.Add(a, uint32(o+a1)))
	cT = *(*int32)(unsafe.Add(a, uint32(o+24)))
	cU = *(*int32)(unsafe.Add(a, uint32(l0+a1)))
	cV = Fn3795(m, a0, 1, cQ, cR, cS, cT, cU)
	a = m.M
	a2 = cV
	goto v
ac:
	if a7 == 0 {
		c3 = 0
		c4 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, c4, 16889591)
		a = m.M
		p = c3
		goto g
	}
	e = Fn5197(m, c0, 36)
	a = m.M
	if e == 0 {
		p = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	*(*int32)(unsafe.Add(a, uint32(e+32))) = cZ
	*(*int32)(unsafe.Add(a, uint32(e+28))) = cY
	*(*int32)(unsafe.Add(a, uint32(e+24))) = H
	*(*int32)(unsafe.Add(a, uint32(e+20))) = I
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(e+4))) = O
	p = e
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if dv != 0 {
		b = d
		goto a
	}
	ab = Fn264(m, l0)
	a = m.M
	if ab == 0 {
		goto i
	}
	bt = Fn226(m, l0)
	a = m.M
	if bt == 0 {
		goto i
	}
	dw = Fn66(m, 1, 21, l0)
	a = m.M
	if dw == 0 {
		goto i
	}
	bu = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ac+-1 < bu {
		z = bu
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = ac<<2 + dx + -4
	bv = ac
ay:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(bw+-4) < 3 {
		goto az
	}
	if bw != 0 {
		z = ae
		goto z
	}
az:
	bx = bv + -1
	if 0 < bx {
		ad = ad + -4
		bv = bx
		goto ay
	}
	z = ae
z:
	if z == 0 {
		b = d
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z+24)))
	by = 20
	dz = *(*int32)(unsafe.Add(a, uint32(z+by)))
	dA = *(*int32)(unsafe.Add(a, uint32(l0+by)))
	J = Fn3888(m, 1, dA)
	a = m.M
	if J == 0 {
		goto aA
	}
	dB = *(*int32)(unsafe.Add(a, uint32(J+4)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bt
aA:
	if J != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
aB:
	dC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ab != 0 {
		goto aC
	}
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dE, 16868927)
	a = m.M
	A = dD
A:
	if A == 0 {
		goto aD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if dF == 0 {
		b = A
		goto a
	}
aD:
	bz = 0
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*int32)(unsafe.Add(a, uint32(dG+88)))
	if bA == bz {
		bB = bz
		goto aE
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	bB = dH
aE:
	if bB == 0 {
		b = A
		goto a
	}
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bf = 0
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bj = 0
	goto as
av:
	if W == 0 {
		dq = 0
		dr = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, dr, 16786869)
		a = m.M
		q = dq
		goto h
	}
	f = Fn5197(m, dn, 36)
	a = m.M
	if f == 0 {
		q = 0
		goto h
	}
	bp = 24
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	*(*int32)(unsafe.Add(a, uint32(f+32))) = dm
	*(*int32)(unsafe.Add(a, uint32(f+28))) = dl
	*(*int32)(unsafe.Add(a, uint32(f+bp))) = H
	*(*int32)(unsafe.Add(a, uint32(f+20))) = I
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = W
	*(*int32)(unsafe.Add(a, uint32(f+4))) = U
	q = f
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if dI != 0 {
		b = d
		goto a
	}
	af = Fn264(m, l0)
	a = m.M
	if af == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bC != dJ {
		ag = bC
		goto aF
	}
	dK = Fn64(m, l0)
	a = m.M
	if dK < 0 {
		goto aG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = dL
aF:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(dM+ag<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dN != 7 {
		bE = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	bE = bD
aH:
	bF = bE
aI:
	if bF == 0 {
		goto e
	}
	ah = Fn238(m, l0)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if dO != 0 {
		goto j
	}
	bG = 8
	bH = *(*int32)(unsafe.Add(a, uint32(l0+bG)))
	dP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bH != dP {
		ai = bH
		goto aJ
	}
	dQ = Fn64(m, l0)
	a = m.M
	if dQ < 0 {
		goto aK
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = dR
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(dS+ai<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dT != bG {
		bJ = 0
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ai + 1
	bJ = bI
aL:
	bK = bJ
aM:
	if bK == 0 {
		goto e
	}
	dU = Fn66(m, 1, 21, l0)
	a = m.M
	if dU == 0 {
		goto e
	}
	bL = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aj+-1 < bL {
		B = bL
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = aj<<2 + dV + -4
	bM = aj
aN:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(bN+-4) < 3 {
		goto aO
	}
	if bN != 0 {
		B = al
		goto B
	}
aO:
	bO = bM + -1
	if 0 < bO {
		ak = ak + -4
		bM = bO
		goto aN
	}
	B = al
B:
	if B == 0 {
		b = d
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B+24)))
	dX = *(*int32)(unsafe.Add(a, uint32(B+20)))
	if ah != 0 {
		goto aP
	}
	bP = 0
	bQ = bP
	bR = bP
aQ:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if af != 0 {
		goto aR
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, d2, 16868927)
	a = m.M
	C = d1
C:
	if C == 0 {
		goto aS
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d3 == 0 {
		b = C
		goto a
	}
aS:
	bS = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*int32)(unsafe.Add(a, uint32(d4+88)))
	if bT == bS {
		bU = bS
		goto aT
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	bU = d5
aT:
	if bU == 0 {
		b = C
		goto a
	}
	goto b
aC:
	g = Fn5197(m, dC, 36)
	a = m.M
	if g == 0 {
		A = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 17
	*(*int32)(unsafe.Add(a, uint32(g+32))) = dy
	*(*int32)(unsafe.Add(a, uint32(g+28))) = dz
	*(*int32)(unsafe.Add(a, uint32(g+24))) = H
	*(*int32)(unsafe.Add(a, uint32(g+20))) = I
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = J
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ab
	A = g
	goto A
aU:
	bV = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, uint32(d9+88)))
	if bW == bV {
		bX = bV
		goto aV
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	bX = ea
aV:
	if bX == 0 {
		b = am
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	b = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d6 != 0 {
		b = d
		goto a
	}
	am = Fn240(m, l0)
	a = m.M
	if am == 0 {
		goto j
	}
	d7 = Fn66(m, 1, 21, l0)
	a = m.M
	if d7 == 0 {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d8 != 0 {
		goto aU
	}
	b = am
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bF = 0
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = 0
	goto aM
aP:
	dY = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	bQ = dZ
	bR = dY
	goto aQ
aR:
	h = Fn5197(m, d0, 36)
	a = m.M
	if h == 0 {
		C = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 17
	*(*int32)(unsafe.Add(a, uint32(h+32))) = dW
	*(*int32)(unsafe.Add(a, uint32(h+28))) = dX
	*(*int32)(unsafe.Add(a, uint32(h+24))) = H
	*(*int32)(unsafe.Add(a, uint32(h+20))) = I
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bR
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bQ
	*(*int32)(unsafe.Add(a, uint32(h+4))) = af
	C = h
	goto C
aj:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = b
	b8 = 8
	em = *(*int32)(unsafe.Add(a, uint32(l0+b8)))
	*(*int32)(unsafe.Add(a, uint32(D+b8))) = em
	an = 0
	goto x
ak:
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(r+b4))) = b
	eh = *(*int32)(unsafe.Add(a, uint32(l0+b4)))
	b5 = eh + l<<2
	ei = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = 28
	ej = *(*int32)(unsafe.Add(a, uint32(ei+b6)))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ej
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	b7 = 8
	ek = *(*int32)(unsafe.Add(a, uint32(l0+b7)))
	*(*int32)(unsafe.Add(a, uint32(r+b7))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(el+b6))) = r
	an = 0
	goto x
}
func Fn501(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, g, h, q, r, s, c, i, j, d, e, k, t, l int32
	var n, u, v, w, x, y, z, A, B, f int32
	_, _ = y, B
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h == p {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if q != 0 {
		f = -1
		goto b
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == r {
		goto a
	}
	Fn4458(m, g, s, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 32
	return f
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		t = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		f = t
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		u = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		f = u
		goto b
	}
f:
	if e == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn4454(m, x, 16879382, b+16)
		a = m.M
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = Fn4454(m, A, 17020088, b)
	a = m.M
	goto a
}
func Fn716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, k, a5, E, a6, F, G, a7, H, d, r, a8, a9, I, ba, J int32
	var bb, bc, bd, be, bf, bg, f, s, K, L, bh, b, N, bi, bj, bk int32
	var bl, g, O, bm, P, Q, R, h, S, T, t, U, V, W, X, u int32
	var Y, bn, Z, i, v, e, aa, l, ab, bo, bp, ac, ad, j, o, bq int32
	var ae, af, ag, ah, ai, br, w, x, aj, bs, p, ak, al, q, am, an int32
	var n, ao, bt, ap, bu, aq, bv, ar, bw, bx, as, by, at, bz, bA, bB int32
	var bC, bD, bE, au, av, aw, ax, y, ay, az, aA, aB, aC, aD, aE, aF int32
	var bF, bG, aG, z, aH, aI, bH, aJ, aK, A, aL, aM, bI, aN, B, aO int32
	var aP, aQ, aR, aS, aT, bJ, aU, bK, aV, C, aW, aX, bL, D, aY, aZ int32
	var a0, bM, a1, a2, a3, c int32
	_, _ = bg, bE
	a4 = m.G0
	k = a4 - 16
	m.G0 = k
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = *(*int32)(unsafe.Add(a, uint32(a5+80)))
	if E != 0 {
		goto u
	}
	F = 0
v:
	if F == 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = Fn692(m, l0, G, G, l1)
	a = m.M
	if a7 == -1 {
		goto x
	}
	H = 19619644
y:
	c = H
a:
	m.G0 = k + 16
	return c
w:
	d = Fn591(m, l1)
	a = m.M
	if d != 0 {
		goto z
	}
	r = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(a9+88)))
	if I == r {
		J = r
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ba
A:
	bb = Fn4470(m, J, a8)
	a = m.M
	if bb == 0 {
		c = r
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	bg = Fn4454(m, bf, 16831591, k)
	a = m.M
	c = be
	goto a
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	F = base.B2i32(a6 != 0)
	goto v
x:
	H = 0
	goto y
z:
	f = Fn505(m, l1, 32)
	a = m.M
	if f != -1 {
		goto B
	}
	s = 0
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		c = s
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		c = s
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = s
	goto a
B:
	if -1 < f {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bh, 16883941)
	a = m.M
b:
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		c = t
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		c = t
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = t
	goto a
D:
	W = b + 20
	X = 16
	u = h + X
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	*(*int32)(unsafe.Add(a, uint32(b+X))) = u
	Y = 8
	bn = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bn
	*(*int32)(unsafe.Add(a, uint32(b+Y))) = f
	Z = Fn592(m, d)
	a = m.M
	if Z == 0 {
		aQ = N
		goto g
	}
	i = 0
	v = f
	e = Z
	aa = u
	l = 2147483630
E:
	ab = k + 12
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	if e != 0 {
		goto F
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	n = -1
h:
	if n != -1 {
		goto G
	}
	ao = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bt+88)))
	if ap == ao {
		aq = ao
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bu
H:
	if aq == 0 {
		goto i
	}
I:
	ar = 0
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if as == ar {
		at = ar
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = by
J:
	bz = Fn4470(m, at, bw)
	a = m.M
	if bz == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+87))))
	if bB&16 == 0 {
		goto j
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	bE = Fn4454(m, bD, 17027492, bC)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	y = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		c = y
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		c = y
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = y
	goto a
C:
	b = Fn2328(m, 19573120)
	a = m.M
	if b == 0 {
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = N
	if -1 < f {
		goto K
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bj, 16883995)
	a = m.M
	h = bi
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if h != 0 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
K:
	if f == 0 {
		h = 19690960
		goto c
	}
	if !(uint32(f) < 2147483631) {
		bk = 0
		bl = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bl, 16905618)
		a = m.M
		h = bk
		goto c
	}
	g = Fn2589(m, f+17)
	a = m.M
	if g == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = O + 1
M:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = f
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+16))) = uint8(bm)
	Q = g
N:
	R = Q
O:
	h = R
	goto c
L:
	P = Fn4493(m)
	a = m.M
	if P != 0 {
		Q = P
		goto N
	}
	R = 0
	goto O
g:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto m
	}
	Fn2323(m, d)
	a = m.M
m:
	aT = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(bJ+88)))
	if aU == aT {
		aV = aT
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = bK
P:
	if aV == 0 {
		goto Q
	}
	C = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		c = C
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		c = C
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = C
	goto a
R:
	aQ = aO
	goto g
S:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	Fn2323(m, e)
	a = m.M
n:
	if i < v {
		aN = v
		B = aa
		goto o
	}
	if l != 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto p
	}
	Fn2323(m, d)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		goto q
	}
	Fn2323(m, b)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = Fn1228(m, bF)
	a = m.M
	c = bG
	goto a
i:
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bv, 17018645)
	a = m.M
	goto I
G:
	if uint32(n) < 256 {
		goto S
	}
	goto i
F:
	bo = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	ac = bp & 16777216
	if ac != 0 {
		j = e
		goto r
	}
	ad = Fn509(m, e)
	a = m.M
	if ad != 0 {
		j = ad
		goto r
	}
	n = -1
	goto h
r:
	o = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(o) {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j+12)))
	q = bq * (1 - o&3)
d:
	if ac != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto e
	}
	Fn2323(m, j)
	a = m.M
e:
	n = q
	goto h
U:
	ae = 3
	af = int32(uint32(o) >> (uint(ae) % 32))
	ag = o & ae
	ah = 1 - ag
	ai = af<<2 + j
	br = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	w = br
	x = ai + 4
	aj = af + -1
V:
	if 4 <= uint32(w) {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	p = bs | w<<30
	ak = aj + -1
	if 0 < ak {
		w = p
		x = x + -4
		aj = ak
		goto V
	}
	if p < 0 {
		goto W
	}
	q = p * ah
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ah
	q = -1
	goto d
W:
	if uint32(ag) < 2 {
		goto f
	}
	al = -2147483648
	if p == al {
		q = al
		goto d
	}
	goto f
o:
	*(*uint8)(unsafe.Add(a, uint32(B+i))) = uint8(n)
	aO = i + 1
	aP = Fn592(m, d)
	a = m.M
	if aP != 0 {
		i = aO
		v = aN
		e = aP
		aa = B
		l = l + -1
		goto E
	}
	goto R
T:
	aG = 1
	if i != 0 {
		goto X
	}
	z = aG
Y:
	if z < l {
		goto Z
	}
	aH = l
aa:
	aI = aH + i
	bH = Fn674(m, b, aI)
	a = m.M
	if -1 < bH {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto s
	}
	Fn2323(m, d)
	a = m.M
s:
	A = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aL {
		c = A
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	if aM != 0 {
		c = A
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = A
	goto a
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	aN = aI
	B = bI
	goto o
X:
	z = i >> (uint(aG) % 32)
	goto Y
Z:
	aH = z
	goto aa
Q:
	bL = Fn674(m, b, aQ)
	a = m.M
	if -1 < bL {
		goto ac
	}
	D = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		c = D
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		c = D
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = D
	goto a
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bM = Fn692(m, l0, a0, a0, b)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto t
	}
	Fn2323(m, b)
	a = m.M
t:
	if bM == -1 {
		goto ad
	}
	a3 = 19619644
ae:
	c = a3
	goto a
ad:
	a3 = 0
	goto ae
}
func Fn1018(m *base.Module, l0 int32) {
	a := m.M
	var az, c, y, z, A, B, C, aA, D, E, t, u, aB, aC, aD, F int32
	var v, G, aE, w, H, I, aF, aG, J, K, aH, d, L, aI, aJ, e int32
	var N, O, P, aK, aL, x, Q, f, R, S, g, T, U, h, V, W int32
	var i, X, Y, j, Z, aa, k, ab, ac, l, ad, ae, n, af, ag, o int32
	var ah, ai, aj, p, ak, al, am, aM, q, an, ao, aN, r, ap, aq, ar int32
	var aO, s, as, at, aP, aQ, b, au, av, aw, ax, ay int32
	var aR int64
	az = m.G0
	c = az - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(y+8)))
		aR = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
		*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = aR + 1
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < A {
			C = A
		} else {
			B = 1
			*(*int32)(unsafe.Add(a, uint32(l0))) = B
			C = B
		}
		aA = 0
		D = *(*int32)(unsafe.Add(a, _consts[9]))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))))
		if E == aA {
			w = C
		} else {
			t = E
			u = D + 5724
			for {
				if t&1 == 0 {
				} else {
					aB = *(*int32)(unsafe.Add(a, uint32(u)))
					aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, 1, l0)
					a = m.M
					if -1 < aC {
					} else {
						*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
						*(*int32)(unsafe.Add(a, uint32(c))) = 16944681
						aD = m.G0
						F = 16
						v = aD - F
						m.G0 = v
						*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
						Fn4472(m, 16960295, c, 0)
						a = m.M
						m.G0 = v + F
					}
				}
				G = int32(uint32(t)>>1) & 127
				if G != 0 {
					t = G
					u = u + 4
					continue
				}
				break
				break
			}
			aE = *(*int32)(unsafe.Add(a, uint32(l0)))
			w = aE
		}
		if 1073741823 < w {
		} else {
			H = w + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = H
			if H != 0 {
			} else {
				I = *(*int32)(unsafe.Add(a, uint32(l0+68)))
				aF = 0
				aG = *(*int32)(unsafe.Add(a, _consts[9]))
				J = aG + I&4095<<3
				K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
				if K == aF {
				} else {
					aH = *(*int32)(unsafe.Add(a, uint32(K+68)))
					if aH != I {
					} else {
						*(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[12]))) = 0
					}
				}
				d = *(*int32)(unsafe.Add(a, uint32(l0+124)))
				if d == 0 {
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(d)))
					if L < 1 {
					} else {
						aI = 0
						aJ = *(*int32)(unsafe.Add(a, _consts[9]))
						e = 4504
						N = aI
						O = L
						for {
							P = *(*int32)(unsafe.Add(a, uint32(aJ+e)))
							if P == 0 {
								x = O
							} else {
								aK = *(*int32)(unsafe.Add(a, uint32(d+e)+uint32(_consts[13])))
								m.T0[P].(func(*base.Module, int32))(m, aK)
								a = m.M
								aL = *(*int32)(unsafe.Add(a, uint32(d)))
								x = aL
							}
							Q = N + 1
							if Q < x {
								e = e + 4
								N = Q
								O = x
								continue
							}
							break
							break
						}
					}
					Fn2582(m, d)
					a = m.M
				}
				f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				if f == 0 {
				} else {
					R = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < R {
					} else {
						S = R + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = S
						if S != 0 {
						} else {
							Fn2323(m, f)
							a = m.M
						}
					}
				}
				g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
				if g == 0 {
				} else {
					T = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < T {
					} else {
						U = T + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = U
						if U != 0 {
						} else {
							Fn2323(m, g)
							a = m.M
						}
					}
				}
				h = *(*int32)(unsafe.Add(a, uint32(l0+72)))
				if h == 0 {
				} else {
					V = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < V {
					} else {
						W = V + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = W
						if W != 0 {
						} else {
							Fn2323(m, h)
							a = m.M
						}
					}
				}
				i = *(*int32)(unsafe.Add(a, uint32(l0+76)))
				if i == 0 {
				} else {
					X = *(*int32)(unsafe.Add(a, uint32(i)))
					if 1073741823 < X {
					} else {
						Y = X + -1
						*(*int32)(unsafe.Add(a, uint32(i))) = Y
						if Y != 0 {
						} else {
							Fn2323(m, i)
							a = m.M
						}
					}
				}
				j = *(*int32)(unsafe.Add(a, uint32(l0+80)))
				if j == 0 {
				} else {
					Z = *(*int32)(unsafe.Add(a, uint32(j)))
					if 1073741823 < Z {
					} else {
						aa = Z + -1
						*(*int32)(unsafe.Add(a, uint32(j))) = aa
						if aa != 0 {
						} else {
							Fn2323(m, j)
							a = m.M
						}
					}
				}
				k = *(*int32)(unsafe.Add(a, uint32(l0+84)))
				if k == 0 {
				} else {
					ab = *(*int32)(unsafe.Add(a, uint32(k)))
					if 1073741823 < ab {
					} else {
						ac = ab + -1
						*(*int32)(unsafe.Add(a, uint32(k))) = ac
						if ac != 0 {
						} else {
							Fn2323(m, k)
							a = m.M
						}
					}
				}
				l = *(*int32)(unsafe.Add(a, uint32(l0+88)))
				if l == 0 {
				} else {
					ad = *(*int32)(unsafe.Add(a, uint32(l)))
					if 1073741823 < ad {
					} else {
						ae = ad + -1
						*(*int32)(unsafe.Add(a, uint32(l))) = ae
						if ae != 0 {
						} else {
							Fn2323(m, l)
							a = m.M
						}
					}
				}
				n = *(*int32)(unsafe.Add(a, uint32(l0+92)))
				if n == 0 {
				} else {
					af = *(*int32)(unsafe.Add(a, uint32(n)))
					if 1073741823 < af {
					} else {
						ag = af + -1
						*(*int32)(unsafe.Add(a, uint32(n))) = ag
						if ag != 0 {
						} else {
							Fn2323(m, n)
							a = m.M
						}
					}
				}
				o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
				if o == 0 {
				} else {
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
				aj = *(*int32)(unsafe.Add(a, uint32(l0+104)))
				if aj == 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(aj)))
					if p == 0 {
					} else {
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
					am = l0 + 104
					aM = *(*int32)(unsafe.Add(a, uint32(am)))
					q = *(*int32)(unsafe.Add(a, uint32(aM+8)))
					if q == 0 {
					} else {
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
					aN = *(*int32)(unsafe.Add(a, uint32(am)))
					r = *(*int32)(unsafe.Add(a, uint32(aN+12)))
					if r == 0 {
					} else {
						ap = *(*int32)(unsafe.Add(a, uint32(r)))
						if 1073741823 < ap {
						} else {
							aq = ap + -1
							*(*int32)(unsafe.Add(a, uint32(r))) = aq
							if aq != 0 {
							} else {
								Fn2323(m, r)
								a = m.M
							}
						}
					}
					ar = l0 + 104
					aO = *(*int32)(unsafe.Add(a, uint32(ar)))
					s = *(*int32)(unsafe.Add(a, uint32(aO+4)))
					if s == 0 {
					} else {
						as = *(*int32)(unsafe.Add(a, uint32(s)))
						if 1073741823 < as {
						} else {
							at = as + -1
							*(*int32)(unsafe.Add(a, uint32(s))) = at
							if at != 0 {
							} else {
								Fn2323(m, s)
								a = m.M
							}
						}
					}
					aP = *(*int32)(unsafe.Add(a, uint32(ar)))
					Fn2582(m, aP)
					a = m.M
				}
				aQ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
				if aQ == 0 {
				} else {
					Fn3649(m, l0)
					a = m.M
				}
				b = *(*int32)(unsafe.Add(a, uint32(l0+112)))
				if b == 0 {
				} else {
					au = *(*int32)(unsafe.Add(a, uint32(b+32)))
					if au == 0 {
					} else {
						Fn2582(m, au)
						a = m.M
					}
					av = *(*int32)(unsafe.Add(a, uint32(b+68)))
					if av == 0 {
					} else {
						Fn2582(m, av)
						a = m.M
					}
					aw = *(*int32)(unsafe.Add(a, uint32(b+72)))
					if aw == 0 {
					} else {
						Fn2582(m, aw)
						a = m.M
					}
					ax = *(*int32)(unsafe.Add(a, uint32(b+76)))
					if ax == 0 {
					} else {
						Fn2582(m, ax)
						a = m.M
					}
					ay = *(*int32)(unsafe.Add(a, uint32(b+80)))
					if ay == 0 {
					} else {
						Fn2582(m, ay)
						a = m.M
					}
					Fn2582(m, b)
					a = m.M
				}
				Fn2592(m, l0)
				a = m.M
			}
		}
		m.G0 = c + 16
		return
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1022(m *base.Module, l0 int32) int32 {
	a := m.M
	var c5, b, e, aS, aT, aU, c6, aV, c7, z, c8, F, G, c9, da, aW int32
	var l, aX, ag, aY, aZ, a0, H, db, dc, ah, a1, a2, a3, a4, a5, a6 int32
	var ai, a7, dd, a8, de, aj, df, a9, ba, dg, j, bb, dh, w, bc, bd int32
	var di, be, x, bf, bg, bh, dj, A, dk, I, J, dl, dm, bi, n, bj int32
	var ak, bk, bl, bm, K, dn, do, al, bn, bo, bp, bq, br, bs, am, bt int32
	var dp, bu, dq, an, bv, dr, B, ds, L, N, dt, du, bw, o, bx, ao int32
	var by, bz, bA, O, dv, dw, ap, bB, bC, bD, bE, bF, bG, aq, bH, dx int32
	var bI, dy, ar, bJ, dz, C, dA, P, Q, dB, dC, bK, p, bL, as, bM int32
	var bN, bO, R, dD, dE, at, bP, bQ, bR, bS, bT, bU, au, bV, dF, bW int32
	var dG, av, bX, bY, dH, S, g, dI, dJ, T, U, dK, dL, bZ, b0, aw int32
	var D, b1, b2, b3, b4, b5, ax, b6, dM, b7, dN, d, V, b8, dO, b9 int32
	var ca, cb, cc, cd, ce, ay, cf, cg, W, q, dP, dQ, X, Y, dR, dS int32
	var ch, ci, az, E, cj, ck, cl, cm, cn, aA, co, dT, cp, dU, f, aB int32
	var aC, dV, dW, dX, Z, cq, dY, aa, aD, aE, aF, cr, cs, dZ, aG, aH int32
	var d0, ct, cu, cv, aI, cw, aJ, aK, d1, d2, d3, ab, cx, d4, ac, aL int32
	var aM, aN, cy, cz, d5, aO, r, cA, cB, cC, cD, aP, cE, cF, cG, cH int32
	var ad, d6, s, d7, k, d8, t, ae, af, cI, cJ, cK, u, cL, cM, aQ int32
	var cN, cO, v, cP, cQ, aR, cR, cS, cT, y, h, i, cU, cV, cW, cX int32
	var cY, cZ, c int32
	var c0, d9, ea, eb, c1, c2, c3 float64
	var ec, ed, c4 int64
	c5 = m.G0
	b = c5 - 96
	m.G0 = b
	if l0 == 19619644 {
		goto c
	}
	if l0 == 19635908 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19578504 {
		goto c
	}
	if e == 19610276 {
		goto c
	}
	if e != 19646544 {
		goto D
	}
c:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS <= 1073741823 {
		goto E
	}
	c = l0
a:
	m.G0 = b + 96
	return c
D:
	if e == 19571784 {
		goto F
	}
	if e != 19575216 {
		goto G
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aT + 1
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aU {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU + 1
I:
	c6 = Fn2800(m, e, l0)
	a = m.M
	c = c6
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS + 1
	c = l0
	goto a
G:
	if e != 19603868 {
		goto J
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	if base.F64_ne(c0, float64(0)) != 0 {
		goto l
	}
	if -1 < base.I64_reinterpret_f64(c0) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 19603868
	aV = 3
	c7 = m.G0
	z = c7 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	c8 = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	if G == c8 {
		goto K
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14]))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15]))) = da + -1
	Fn2386(m, G)
	a = m.M
	l = G
L:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	aX = aV
	ag = l + 16
	aY = 0
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aZ + 4
	a0 = 1
	H = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if aY&a0 != 0 {
		ah = a0
		goto N
	}
	db = *(*int32)(unsafe.Add(a, uint32(H+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+85))))
	ah = int32(uint32(dc&64) >> 6)
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(ag))) = H
	a2 = aX + -1
	if a2 != 0 {
		aX = a2
		ag = ag + 4
		aY = ah
		goto M
	}
	if ah == 0 {
		aj = l
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+3836)))
	a5 = a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ai = l + -8
	*(*int32)(unsafe.Add(a, uint32(a6))) = ai
	a7 = l + -4
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 | dd&3
	a8 = a3 + 3824
	de = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = de + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5))) = ai
	aj = l
m:
	m.G0 = z + 16
	c = aj
	goto a
J:
	if e != 19579228 {
		goto P
	}
	j = b + 80
	bb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bb == 19579228 {
		goto Q
	}
	dh = Fn2866(m, bb, 19579228)
	a = m.M
	if dh == 0 {
		goto R
	}
Q:
	ec = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ed
f:
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+88))
	c2 = float64(0)
	c4 = 0
	be = base.F64_eq(c1, c2) & base.B2i32(base.I64_reinterpret_f64(c1) < c4)
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+80))
	bf = base.F64_eq(c3, c2) & base.B2i32(base.I64_reinterpret_f64(c3) < c4)
	if bf != 1 {
		goto n
	}
	if be == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19571608
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bg = 3
	bh = 16
	dj = m.G0
	A = dj - bh
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b + bh
	dk = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	if J == dk {
		goto S
	}
	dl = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15]))) = dm + -1
	Fn2386(m, J)
	a = m.M
	n = J
T:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	bj = bg
	ak = n + 16
	bk = 0
U:
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bl + 4
	bm = 1
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bk&bm != 0 {
		al = bm
		goto V
	}
	dn = *(*int32)(unsafe.Add(a, uint32(K+4)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn+85))))
	al = int32(uint32(do&64) >> 6)
V:
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn + 1
W:
	*(*int32)(unsafe.Add(a, uint32(ak))) = K
	bo = bj + -1
	if bo != 0 {
		bj = bo
		ak = ak + 4
		bk = al
		goto U
	}
	if al == 0 {
		an = n
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+3836)))
	br = bq + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	am = n + -8
	*(*int32)(unsafe.Add(a, uint32(bs))) = am
	bt = n + -4
	dp = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs | dp&3
	bu = bp + 3824
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bq
	*(*int32)(unsafe.Add(a, uint32(br))) = am
	an = n
o:
	m.G0 = A + 16
	c = an
	goto a
l:
	df = 19603868
	a9 = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < a9 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = a9 + 1
X:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ba {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba + 1
Y:
	dg = Fn2800(m, df, l0)
	a = m.M
	c = dg
	goto a
Z:
	aj = 0
	goto m
K:
	aW = Fn4590(m, 19637168, aV)
	a = m.M
	if aW != 0 {
		l = aW
		goto L
	}
	goto Z
P:
	if e != 19637168 {
		goto aa
	}
	S = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 0 {
		goto ab
	}
	d = 19731580
g:
	if d == 0 {
		c = S
		goto a
	}
	if g < 1 {
		goto p
	}
	V = 16
	b8 = g
ac:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	b9 = Fn1022(m, dO)
	a = m.M
	if b9 != 0 {
		goto ad
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		c = S
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		c = S
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = S
	goto a
R:
	w = Fn1056(m, l0)
	a = m.M
	if w == 0 {
		goto ae
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(w+16)))
	ea = *(*float64)(unsafe.Add(a, uint32(w+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto q
	}
	Fn2323(m, w)
	a = m.M
q:
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = d9
	*(*float64)(unsafe.Add(a, uint32(j))) = ea
	goto f
ae:
	di = Fn4469(m)
	a = m.M
	if di != 0 {
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(j))) = -4616189618054758400
		goto f
	}
	eb = Fn1450(m, l0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(j))) = eb
	goto f
n:
	if be == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19571624
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	bv = 3
	dr = m.G0
	B = dr - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b + 32
	ds = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	if N == ds {
		goto ag
	}
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14]))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15]))) = du + -1
	Fn2386(m, N)
	a = m.M
	o = N
ah:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	bx = bv
	ao = o + 16
	by = 0
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bz + 4
	bA = 1
	O = *(*int32)(unsafe.Add(a, uint32(bz)))
	if by&bA != 0 {
		ap = bA
		goto aj
	}
	dv = *(*int32)(unsafe.Add(a, uint32(O+4)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+85))))
	ap = int32(uint32(dw&64) >> 6)
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bB + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(ao))) = O
	bC = bx + -1
	if bC != 0 {
		bx = bC
		ao = ao + 4
		by = ap
		goto ai
	}
	if ap == 0 {
		ar = o
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, _consts[9]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+3836)))
	bF = bE + 4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aq = o + -8
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq
	bH = o + -4
	dx = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG | dx&3
	bI = bD + 3824
	dy = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dy + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	ar = o
r:
	m.G0 = B + 16
	c = ar
	goto a
al:
	an = 0
	goto o
S:
	bi = Fn4590(m, 19637168, bg)
	a = m.M
	if bi != 0 {
		n = bi
		goto T
	}
	goto al
af:
	if bf == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	bJ = 3
	dz = m.G0
	C = dz - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b + 48
	dA = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	if Q == dA {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14]))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15]))) = dC + -1
	Fn2386(m, Q)
	a = m.M
	p = Q
ao:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	bL = bJ
	as = p + 16
	bM = 0
ap:
	bN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bN + 4
	bO = 1
	R = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bM&bO != 0 {
		at = bO
		goto aq
	}
	dD = *(*int32)(unsafe.Add(a, uint32(R+4)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+85))))
	at = int32(uint32(dE&64) >> 6)
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bP + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(as))) = R
	bQ = bL + -1
	if bQ != 0 {
		bL = bQ
		as = as + 4
		bM = at
		goto ap
	}
	if at == 0 {
		av = p
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, _consts[9]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+3836)))
	bT = bS + 4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	au = p + -8
	*(*int32)(unsafe.Add(a, uint32(bU))) = au
	bV = p + -4
	dF = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU | dF&3
	bW = bR + 3824
	dG = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dG + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bS
	*(*int32)(unsafe.Add(a, uint32(bT))) = au
	av = p
s:
	m.G0 = C + 16
	c = av
	goto a
as:
	ar = 0
	goto r
ag:
	bw = Fn4590(m, 19637168, bv)
	a = m.M
	if bw != 0 {
		o = bw
		goto ah
	}
	goto as
am:
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bX + 1
at:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY + 1
au:
	dH = Fn2800(m, x, l0)
	a = m.M
	c = dH
	goto a
av:
	av = 0
	goto s
an:
	bK = Fn4590(m, 19637168, bJ)
	a = m.M
	if bK != 0 {
		p = bK
		goto ao
	}
	goto av
aa:
	if e != 19635216 {
		goto aw
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if q != 0 {
		goto ax
	}
	f = 19731580
h:
	if f == 0 {
		c = W
		goto a
	}
	aB = b + 80
	aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aC == 19634640 {
		goto d
	}
	if aC == 19635216 {
		goto d
	}
	dV = Fn2866(m, aC, 19634640)
	a = m.M
	if dV != 0 {
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dX = Fn2866(m, dW, 19635216)
	a = m.M
	if dX != 0 {
		goto d
	}
	Fn4503(m, 16937459, 3131)
	a = m.M
	aG = -1
t:
	if aG == 0 {
		goto u
	}
	aH = f + 16
ay:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ct = Fn1022(m, d0)
	a = m.M
	if ct != 0 {
		goto az
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		c = W
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	aI = 0
	if cv == aI {
		cG = aI
		cH = f
		goto v
	}
	c = aI
	goto a
ab:
	if !(-1 < g) {
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto g
	}
	if 20 < uint32(g) {
		goto aA
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[9]))
	T = dJ + g<<3
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	if U == dI {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17]))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18]))) = dL + -1
	Fn2386(m, U)
	a = m.M
	aw = U
aB:
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = -1
	D = aw
aC:
	b1 = g << 2
	if b1 == 0 {
		goto aD
	}
	base.MemoryFill(m, D+16, int32(0), b1)
aD:
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+3836)))
	b4 = b3 + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ax = D + -8
	*(*int32)(unsafe.Add(a, uint32(b5))) = ax
	b6 = D + -4
	dM = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 | dM&3
	b7 = b2 + 3824
	dN = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dN + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax
	d = D
	goto g
x:
	d = 0
	goto g
aE:
	b0 = Fn4493(m)
	a = m.M
	if b0 != 0 {
		D = b0
		goto aC
	}
	goto x
w:
	bZ = Fn4590(m, 19637168, g)
	a = m.M
	if bZ != 0 {
		aw = bZ
		goto aB
	}
	goto x
aA:
	if 536870907 < uint32(g) {
		goto aE
	}
	goto w
p:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ce {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ce + 1
aG:
	ay = Fn2800(m, d, l0)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		c = ay
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		c = ay
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = ay
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(d+V))) = b9
	cc = b8 + -1
	if cc != 0 {
		V = V + 4
		b8 = cc
		goto ac
	}
	goto p
aw:
	if e != 19636064 {
		goto aH
	}
	ad = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn1022(m, d6)
	a = m.M
	if s == ad {
		goto y
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = Fn1022(m, d7)
	a = m.M
	if k == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	t = Fn1022(m, d8)
	a = m.M
	if t != 0 {
		goto aI
	}
	y = ad
	h = k
	i = 0
b:
	if s == 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto i
	}
	Fn2323(m, s)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto j
	}
	Fn2323(m, h)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto k
	}
	Fn2323(m, i)
	a = m.M
k:
	c = y
	goto a
ax:
	if !(-1 < q) {
		Fn4503(m, 16937735, 40)
		a = m.M
		f = 0
		goto h
	}
	if 20 < uint32(q) {
		goto aJ
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[9]))
	X = dQ + q<<3
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	if Y == dP {
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17]))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18]))) = dS + -1
	Fn2386(m, Y)
	a = m.M
	az = Y
aK:
	*(*int32)(unsafe.Add(a, uint32(az+12))) = -1
	E = az
aL:
	cj = q << 2
	if cj == 0 {
		goto aM
	}
	base.MemoryFill(m, E+16, int32(0), cj)
aM:
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+3836)))
	cm = cl + 4
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aA = E + -8
	*(*int32)(unsafe.Add(a, uint32(cn))) = aA
	co = E + -4
	dT = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cn | dT&3
	cp = ck + 3824
	dU = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = dU + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cl
	*(*int32)(unsafe.Add(a, uint32(cm))) = aA
	f = E
	goto h
A:
	f = 0
	goto h
aN:
	ci = Fn4493(m)
	a = m.M
	if ci != 0 {
		E = ci
		goto aL
	}
	goto A
z:
	ch = Fn4590(m, 19637168, q)
	a = m.M
	if ch != 0 {
		az = ch
		goto aK
	}
	goto A
aJ:
	if 536870907 < uint32(q) {
		goto aN
	}
	goto z
v:
	Fn2323(m, cH)
	a = m.M
	c = cG
	goto a
u:
	r = Fn2682(m, f)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto B
	}
	Fn2323(m, f)
	a = m.M
B:
	if r == 0 {
		c = W
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cC + 1
aO:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cD + 1
aP:
	aP = Fn2800(m, r, l0)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		c = aP
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		c = aP
		goto a
	}
	cG = aP
	cH = r
	goto v
d:
	Z = *(*int32)(unsafe.Add(a, uint32(aB)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cq < Z {
		cr = Z
		goto aQ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aa = dY + Z<<3
	aD = Z
aR:
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE == 0 {
		goto aS
	}
	if aE != 19635428 {
		goto aT
	}
aS:
	aF = aD + 1
	if aF <= cq {
		aa = aa + 8
		aD = aF
		goto aR
	}
	cr = aF
aQ:
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr + 1
	aG = 0
	goto t
aT:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + cs
	*(*int32)(unsafe.Add(a, uint32(b+76))) = aE
	dZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = dZ
	aG = cs
	goto t
az:
	*(*int32)(unsafe.Add(a, uint32(aH))) = ct
	cw = 4
	aJ = b + 80
	aK = *(*int32)(unsafe.Add(a, uint32(l0+cw)))
	if aK == 19634640 {
		goto e
	}
	if aK == 19635216 {
		goto e
	}
	d1 = Fn2866(m, aK, 19634640)
	a = m.M
	if d1 != 0 {
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d3 = Fn2866(m, d2, 19635216)
	a = m.M
	if d3 != 0 {
		goto e
	}
	Fn4503(m, 16937459, 3131)
	a = m.M
	aO = -1
C:
	if aO != 0 {
		aH = aH + cw
		goto ay
	}
	goto u
e:
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cx = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cx < ab {
		cy = ab
		goto aU
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ac = d4 + ab<<3
	aL = ab
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aM == 0 {
		goto aW
	}
	if aM != 19635428 {
		goto aX
	}
aW:
	aN = aL + 1
	if aN <= cx {
		ac = ac + 8
		aL = aN
		goto aV
	}
	cy = aN
aU:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cy + 1
	aO = 0
	goto C
aX:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + cz
	*(*int32)(unsafe.Add(a, uint32(b+76))) = aM
	d5 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = d5
	aO = cz
	goto C
y:
	cT = 0
	y = ad
	h = cT
	i = cT
	goto b
aH:
	v = Fn1785(m, l0)
	a = m.M
	if v != 0 {
		goto aY
	}
	c = 0
	goto a
aI:
	if k != 0 {
		goto aZ
	}
	ae = 19619644
a0:
	if s != 0 {
		goto a1
	}
	af = 19619644
a2:
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cI + 1
a3:
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cJ + 1
a4:
	if t != 0 {
		goto a5
	}
	cK = 19619644
a6:
	u = Fn2745(m, af, ae, cK)
	a = m.M
	if u == 0 {
		y = ad
		h = k
		i = t
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cL + 1
a7:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cM {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cM + 1
a8:
	aQ = Fn2800(m, u, l0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		y = aQ
		h = k
		i = t
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO != 0 {
		y = aQ
		h = k
		i = t
		goto b
	}
	Fn2323(m, u)
	a = m.M
	y = aQ
	h = k
	i = t
	goto b
aZ:
	ae = k
	goto a0
a1:
	af = s
	goto a2
a5:
	cK = t
	goto a6
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cP + 1
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
ba:
	aR = Fn2800(m, v, l0)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		c = aR
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		c = aR
		goto a
	}
	Fn2323(m, v)
	a = m.M
	c = aR
	goto a
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, b, i, aH, n, B, C, o, J, j, p, k, q, K, D, r int32
	var L, N, O, P, E, aI, d, e, g, h, Q, R, s, t, S, F int32
	var T, U, V, u, W, G, X, Y, Z, v, aa, ab, ac, ad, w, ae int32
	var af, ag, ah, x, ai, aj, ak, y, al, am, an, ao, ap, aJ, aq, aK int32
	var H, f, aL, ar, z, l, as, at, au, av, aw, aM, I, ax, ay, aN int32
	var az, aO, aP, aA, aQ, aB, aR, aC, aS, aD, A, aE, aF, c int32
	aG = m.G0
	b = aG - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	B = l1 + 16
	C = aH + i
j:
	o = 0
	J = Fn4625(m, B, i, l2, o, 19582528, o, 4, o, o, b)
	a = m.M
	if J != 0 {
		j = J
		p = C
		goto k
	}
	c = -1
a:
	m.G0 = b + 32
	return c
k:
	k = 0
	if p == k {
		d = k
		e = k
		g = k
		h = k
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		D = p
		goto l
	}
	K = p + -1
	if K != 0 {
		D = K
		goto l
	}
	N = 0
u:
	O = 0
	d = O
	e = q
	g = N
	h = O
c:
	Q = 19619644
	R = l0 + 8
	s = *(*int32)(unsafe.Add(a, uint32(R)))
	if e == Q {
		goto v
	}
	t = e
w:
	if t == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
m:
	if g == Q {
		goto x
	}
	F = g
y:
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	if s == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, s)
	a = m.M
d:
	V = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	if F == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
n:
	if h == 19619644 {
		goto z
	}
	G = h
A:
	*(*int32)(unsafe.Add(a, uint32(V))) = F
	if u == 0 {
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
	Fn2323(m, u)
	a = m.M
e:
	Z = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
o:
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	if v == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		goto f
	}
	Fn2323(m, v)
	a = m.M
f:
	ad = l0 + 20
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if w == ae {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if ag != 0 {
		goto g
	}
	Fn2323(m, w)
	a = m.M
g:
	ah = l0 + 24
	x = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if x == ai {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto h
	}
	Fn2323(m, x)
	a = m.M
h:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if d == y {
		goto p
	}
	if d == 19619644 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = d
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aL != 19582204 {
		goto C
	}
	ar = l0 + 20
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = f
	l = 0
	if z == l {
		c = l
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		c = l
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		c = l
		goto a
	}
	Fn2323(m, z)
	a = m.M
	c = l
	goto a
t:
	n = l1 + 16
	if n == 0 {
		B = n
		C = i
		goto j
	}
	if 5 <= uint32(i) {
		B = n
		C = i
		goto j
	}
	j = n
	p = i
	goto k
q:
	E = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 1 < uint32(P) {
		goto r
	}
	if E == 0 {
		goto r
	}
	d = 0
	e = q
	g = r
	h = E
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if r == 0 {
		P = D
		goto q
	}
	L = D + -1
	if L != 0 {
		P = L
		goto q
	}
	N = r
	goto u
r:
	aI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	d = aI
	e = q
	g = r
	h = E
	goto c
v:
	t = 0
	goto w
x:
	F = 0
	goto y
z:
	G = 0
	goto A
p:
	if t == 0 {
		f = y
		goto b
	}
	am = Fn2340(m, e, 19700160, b+28)
	a = m.M
	if am < 0 {
		c = am
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if an != 19619644 {
		H = an
		goto D
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ap {
		f = ao
		goto b
	}
	aJ = 0
	aq = ap + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = aq
	if aq != 0 {
		f = aJ
		goto b
	}
	Fn2323(m, 19619644)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = aK
D:
	if H == 0 {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 1
	f = H
	goto b
C:
	if f != 0 {
		aw = f
		goto E
	}
	au = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < au {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = au + 1
F:
	av = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	aw = av
E:
	aM = Fn2355(m, l0, 19700160, aw)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	if ay != 0 {
		goto s
	}
	Fn2323(m, I)
	a = m.M
s:
	if -1 < aM {
		c = 0
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aN != 0 {
		c = -1
		goto a
	}
	az = 0
	aO = *(*int32)(unsafe.Add(a, _consts[20]))
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if aA == az {
		aB = az
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = aQ
G:
	aR = Fn4470(m, aB, aO)
	a = m.M
	if aR == 0 {
		c = -1
		goto a
	}
	aC = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = aS + 88
	A = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	if A == aC {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto i
	}
	Fn2323(m, A)
	a = m.M
i:
	c = 0
	goto a
}
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, b, C, ay, az, aA, e, D, aB, aC, aD, aE, aF, f, E, g int32
	var F, G, H, I, J, h, u, K, L, N, aG, c, v, O, aH, i int32
	var P, aI, aJ, aK, aL, aM, aN, Q, R, w, S, T, j, x, U, V int32
	var W, X, k, y, Y, Z, aa, ab, l, z, ac, ad, ae, af, n, A int32
	var ag, ah, ai, aj, o, p, ak, al, am, an, q, r, ao, ap, aq, ar int32
	var s, t, as, at, au, av, aw, B, aO, aP, aQ, d int32
	_ = aF
	ax = m.G0
	b = ax - 64
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	aA = m.G0
	e = aA - 16
	m.G0 = e
	D = 1
	if l2 == 0 {
		f = D
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aB == 19611248 {
		goto r
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	f = 0
b:
	m.G0 = e + 16
	if f == 0 {
		goto c
	}
q:
	E = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
s:
	*(*int32)(unsafe.Add(a, uint32(E))) = l1
	if g == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	I = 0
	if C < 1 {
		d = I
		goto a
	}
	J = l0 + 36
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
t:
	*(*int32)(unsafe.Add(a, uint32(J))) = u
	if h == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	if C != 2 {
		d = I
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = Fn590(m, aG)
	a = m.M
	if c == 0 {
		goto c
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b+O))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 48
	aH = m.G0
	i = aH - O
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	P = 4
	aI = *(*int32)(unsafe.Add(a, uint32(c+P)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&P != 0 {
		goto u
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aL, 16900702)
	a = m.M
	Q = aK
v:
	m.G0 = i + 16
	if Q != 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		d = -1
		goto a
	}
	w = -1
	S = R + w
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		d = w
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = w
a:
	m.G0 = b + 64
	return d
c:
	d = -1
	goto a
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aC == 0 {
		f = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = Fn4454(m, aE, 16804505, e)
	a = m.M
	f = aD
	goto b
w:
	T = l0 + 40
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
x:
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	if j == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	X = l0 + 44
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(X))) = y
	if k == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	ab = l0 + 48
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + 1
z:
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	if l == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto h
	}
	Fn2323(m, l)
	a = m.M
h:
	af = l0 + 60
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	if n == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto i
	}
	Fn2323(m, n)
	a = m.M
i:
	aj = l0 + 52
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
m:
	*(*int32)(unsafe.Add(a, uint32(aj))) = p
	if o == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto j
	}
	Fn2323(m, o)
	a = m.M
j:
	an = l0 + 56
	q = *(*int32)(unsafe.Add(a, uint32(an)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
n:
	*(*int32)(unsafe.Add(a, uint32(an))) = r
	if q == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto k
	}
	Fn2323(m, q)
	a = m.M
k:
	ar = l0 + 68
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
o:
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	if s == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto l
	}
	Fn2323(m, s)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto p
	}
	Fn2323(m, c)
	a = m.M
p:
	B = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aO == B {
		d = B
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aP != 0 {
		d = B
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aQ, 16931422)
	a = m.M
	goto c
u:
	aM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aN = Fn4600(m, c, c+16, aM, 16963287, i+12, 0)
	a = m.M
	Q = aN
	goto v
}
func Fn2183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bS, c, aH, bT, bU, bV, ac, bW, aI, k, bX, bY, bZ, b0, aJ, aK int32
	var b1, x, ad, b2, aL, aM, aN, ae, aO, af, y, z, A, aP, b3, aQ int32
	var aR, aS, b4, b5, b6, b7, b8, aT, b9, aU, ca, aV, B, aW, aX, b int32
	var ag, cb, cc, cd, ah, ai, aj, aY, ce, aZ, a0, ak, cf, r, cg, ch int32
	var al, ci, s, cj, a1, C, a2, am, ck, t, cl, cm, an, cn, u, co int32
	var a3, D, v, cp, cq, E, cr, cs, ao, F, a4, ap, aq, ar, G, a5 int32
	var H, I, a6, a7, ct, a8, J, a9, ba, as, bb, cu, cv, at, cw, bc int32
	var cx, cy, cz, cA, au, cB, cC, bd, cD, be, cE, cF, cG, cH, av, d int32
	var g, e, l, n, bf, cI, w, K, aw, L, N, bg, cJ, ax, O, bh int32
	var bi, cK, bj, bk, cL, cM, bl, bm, cN, ay, az, bn, bo, cO, cP, bp int32
	var bq, cQ, P, Q, br, bs, cR, bt, bu, cS, bv, bw, cT, cU, bx, by int32
	var cV, R, aA, bz, bA, cW, bB, bC, cX, cY, bD, bE, cZ, f, c0, c1 int32
	var c2, c3, c4, c5, o, p, h, bF, bG, aB, S, T, U, V, aC, aD int32
	var aE, aF, bH, bI, i, W, j, X, Y, bJ, bK, Z, bL, bM, c6, aa int32
	var bN, bO, ab, bP, bQ, c7, q, bR, aG int32
	bS = m.G0
	c = bS - 64
	m.G0 = c
	aH = 19620436
	if uint32(l2+-4) < 4294967294 {
		q = aH
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if bT&1 != 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+8))))
	if bV&1 != 0 {
		goto d
	}
	if l0 != l1 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if ac == 0 {
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aI = ac + base.B2i32(bW == 64)
	k = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if k == 0 {
		goto e
	}
	bX = 16976286
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bY != k&255 {
		goto G
	}
	y = bX
	z = 15
h:
	A = y
	aP = z
H:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if b3 != k&255 {
		goto I
	}
	aR = A
J:
	if aR == 0 {
		goto e
	}
	aS = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+aS))))
	if b4 == 0 {
		bG = aS
		goto t
	}
e:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b5 != 19617476 {
		goto K
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if b6&1 != 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+8))))
	if b8&1 != 0 {
		goto d
	}
	b = l1 + 28
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cb = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if ag != cb {
		goto u
	}
	if ag < 1 {
		goto v
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ah = cd
	ai = cc
	aj = ag + -1
M:
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aY != ce {
		goto u
	}
	if aY == 0 {
		goto v
	}
	aZ = 4
	if aj != 0 {
		ah = ah + aZ
		ai = ai + aZ
		aj = aj + -1
		goto M
	}
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ak = -1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	r = a0 + base.B2i32(cf == 64)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch cg + -63 {
	case 0, 3, 35, 36:
		s = 1
		goto b
	default:
		C = ak
	case 9, 38, 41:
		goto N
	case 10, 13, 15, 17, 39, 42, 45, 47:
		goto O
	case 18, 37, 50:
		goto P
	case 27:
		goto Q
	}
i:
	if -1 < C {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16943626
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	am = -1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	t = a2 + base.B2i32(ck == 64)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch cl + -63 {
	case 0, 3, 35, 36:
		u = 1
		goto c
	default:
		D = am
	case 9, 38, 41:
		goto S
	case 10, 13, 15, 17, 39, 42, 45, 47:
		goto T
	case 18, 37, 50:
		goto U
	case 27:
		goto V
	}
j:
	if -1 < D {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16943626
W:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cp != 95 {
		goto X
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cq == 0 {
		goto k
	}
X:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cr != 95 {
		goto Y
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if cs == 0 {
		goto k
	}
Y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if F == 0 {
		H = ao
		I = F
		goto l
	}
	if F != ao&255 {
		H = ao
		I = F
		goto l
	}
	a4 = 1
	ap = v + a4
	aq = E + a4
Z:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if G == 0 {
		H = ar
		I = G
		goto l
	}
	a5 = 1
	if G == ar&255 {
		ap = ap + a5
		aq = aq + a5
		goto Z
	}
	H = ar
	I = G
l:
	if I-H&255 != 0 {
		goto k
	}
	a6 = 0
	d = a6
	g = v
	e = a6
aa:
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch bf {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	c5 = Fn2188(m, l, n, bf, c0, c1, c2, c3, c4, g, d, e)
	a = m.M
	o = d
	p = e
	h = c5
f:
	if -1 < h {
		S = o
		T = p
		U = b
		V = h
		goto w
	}
	if h == -2 {
		goto ad
	}
	bF = 0
ae:
	i = o
	W = bF
	j = p
	X = b
x:
	if X != c+20 {
		goto af
	}
	Fn519(m, X)
	a = m.M
af:
	if i == 0 {
		goto ag
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bK
	if bK != 0 {
		goto m
	}
	Fn2323(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		goto n
	}
	Fn2323(m, Z)
	a = m.M
n:
	c6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Fn2582(m, c6)
	a = m.M
	Fn2582(m, i)
	a = m.M
ag:
	if j == 0 {
		goto ah
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bO
	if bO != 0 {
		goto o
	}
	Fn2323(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ab == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bQ
	if bQ != 0 {
		goto p
	}
	Fn2323(m, ab)
	a = m.M
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	Fn2582(m, c7)
	a = m.M
	Fn2582(m, j)
	a = m.M
ah:
	if W != 0 {
		q = W
		goto g
	}
	aG = 0
y:
	m.G0 = c + 64
	return aG
g:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		aG = q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bR + 1
	aG = q
	goto y
q:
	if aF != 0 {
		goto ai
	}
	bH = 19571608
aj:
	if l2 == 3 {
		goto ak
	}
	bI = 19571624
al:
	i = aC
	W = bI
	j = aD
	X = aE
	goto x
w:
	if l2 != 2 {
		aC = S
		aD = T
		aE = U
		aF = V
		goto q
	}
	if V != 0 {
		i = S
		W = 19571608
		j = T
		X = U
		goto x
	}
	aC = S
	aD = T
	aE = U
	aF = V
	goto q
t:
	aB = 0
	S = aB
	T = aB
	U = aB
	V = bG
	goto w
d:
	bG = base.B2i32(l0 == l1)
	goto t
z:
	aR = 0
	goto J
am:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if b1 == k&255 {
		aO = aK
		af = aJ
		goto an
	}
	x = aK
	ad = aJ
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = b2 ^ k&255*16843009
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		y = x
		z = ad
		goto h
	}
	aN = x + 4
	ae = ad + -4
	if 3 < uint32(ae) {
		x = aN
		ad = ae
		goto ao
	}
	aO = aN
	af = ae
an:
	if af == 0 {
		goto z
	}
	y = aO
	z = af
	goto h
G:
	bZ = 16976287
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if b0 == k&255 {
		y = bZ
		z = 14
		goto h
	}
	aJ = 13
	aK = 16976288
	goto am
I:
	aQ = aP + -1
	if aQ != 0 {
		A = A + 1
		aP = aQ
		goto H
	}
	goto z
K:
	aT = c + 20
	b9 = Fn524(m, l1, aT, 284)
	a = m.M
	if -1 < b9 {
		b = aT
		goto L
	}
	aU = 0
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = ca + 88
	B = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	if B == aU {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto r
	}
	Fn2323(m, B)
	a = m.M
r:
	q = aH
	goto g
k:
	bb = 16943626
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	cu = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	at = Fn2184(m, cu, cv)
	a = m.M
	if at != 0 {
		goto ap
	}
	cw = 0
	bc = -1
	cx = *(*int32)(unsafe.Add(a, _consts[24]))
	cy = Fn4474(m, cx)
	a = m.M
	if cy != 0 {
		au = bc
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = Fn4474(m, cz)
	a = m.M
	if cA != 0 {
		au = bc
		goto A
	}
	Fn4479(m)
	a = m.M
	au = 0
A:
	o = cw
	p = 0
	h = au
	goto f
u:
	a7 = 0
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = ct + 88
	J = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	if J == a7 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto s
	}
	Fn2323(m, J)
	a = m.M
s:
	as = 0
	aC = as
	aD = as
	aE = b
	aF = as
	goto q
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = r
	C = a1
	goto i
b:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if cj != 0 {
		C = ak
		goto i
	}
	a1 = s
	goto B
Q:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	switch ch + -100 {
	case 0:
		goto aq
	default:
		C = ak
		goto i
	case 2:
		al = 8
		goto C
	}
P:
	s = 8
	goto b
O:
	s = 4
	goto b
N:
	s = 2
	goto b
C:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if ci == 0 {
		a1 = al
		goto B
	}
	s = al
	goto b
aq:
	al = 16
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = t
	D = a3
	goto j
c:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if co != 0 {
		D = am
		goto j
	}
	a3 = u
	goto D
V:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	switch cm + -100 {
	case 0:
		goto ar
	default:
		D = am
		goto j
	case 2:
		an = 8
		goto E
	}
U:
	u = 8
	goto c
T:
	u = 4
	goto c
S:
	u = 2
	goto c
E:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if cn == 0 {
		a3 = an
		goto D
	}
	u = an
	goto c
ar:
	an = 16
	goto E
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(b+24)))
	cC = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bd = Fn2184(m, cB, cC)
	a = m.M
	if bd != 0 {
		d = at
		g = bb
		e = bd
		goto aa
	}
	cD = 0
	be = -1
	cE = *(*int32)(unsafe.Add(a, _consts[24]))
	cF = Fn4474(m, cE)
	a = m.M
	if cF != 0 {
		av = be
		goto F
	}
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	cH = Fn4474(m, cG)
	a = m.M
	if cH != 0 {
		av = be
		goto F
	}
	Fn4479(m)
	a = m.M
	av = 0
F:
	o = at
	p = cD
	h = av
	goto f
ac:
	w = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	L = *(*int32)(unsafe.Add(a, uint32(b+32)))
	N = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bg = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cJ < bg {
		f = bg
		goto a
	}
	if aw != 0 {
		goto as
	}
	if N == 0 {
		goto at
	}
	ax = l
	O = n
	bh = 0
au:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if bi < 0 {
		bj = O
		goto av
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	bj = cK + bi
av:
	bk = Fn2186(m, ax, bj, g, d, e)
	a = m.M
	if bk < 1 {
		f = bk
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	bl = 1
	bm = bh + bl
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	if bm < cN {
		ax = ax + cM
		O = O + cL
		bh = bm
		goto au
	}
	f = bl
a:
	o = d
	p = e
	h = f
	goto f
ab:
	cI = Fn2186(m, l, n, g, d, e)
	a = m.M
	o = d
	p = e
	h = cI
	goto f
as:
	if N == 0 {
		goto aw
	}
	P = l
	Q = n
	br = 0
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bs < 0 {
		bt = P
		goto ay
	}
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	bt = cR + bs
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if bu < 0 {
		bv = Q
		goto az
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	bv = cS + bu
az:
	bw = Fn2186(m, bt, bv, g, d, e)
	a = m.M
	if bw < 1 {
		f = bw
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(L)))
	cU = *(*int32)(unsafe.Add(a, uint32(K)))
	bx = 1
	by = br + bx
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if by < cV {
		P = P + cU
		Q = Q + cT
		br = by
		goto ax
	}
	f = bx
	goto a
at:
	ay = l
	az = n
	bn = 0
aA:
	bo = Fn2186(m, ay, az, g, d, e)
	a = m.M
	if bo < 1 {
		f = bo
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = 1
	bq = bn + bp
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if bq < cQ {
		ay = ay + cP
		az = az + cO
		bn = bq
		goto aA
	}
	f = bp
	goto a
aw:
	R = l
	aA = n
	bz = 0
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bA < 0 {
		bB = R
		goto aC
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	bB = cW + bA
aC:
	bC = Fn2186(m, bB, aA, g, d, e)
	a = m.M
	if bC < 1 {
		f = bC
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	bD = 1
	bE = bz + bD
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if bE < cZ {
		R = R + cY
		aA = aA + cX
		bz = bE
		goto aB
	}
	f = bD
	goto a
ad:
	bF = 19620436
	goto ae
ai:
	bH = 19571624
	goto aj
ak:
	bI = bH
	goto al
}
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ef, ak, eg, aL, bP, bQ, bR, bS, bT, bU, e, i, f, eh, aM, ei int32
	var H, al, bV, I, aN, bW, bX, am, aO, aP, bY, A, an, aQ, ej, bZ int32
	var ek, el, em, b0, b1, en, b2, eo, ep, eq, b3, aR, b4, b5, r, b int32
	var b6, b7, ao, er, es, J, ap, b8, K, aS, b9, ca, aq, aT, aU, cb int32
	var B, ar, aV, et, cc, eu, ev, ew, L, cd, ce, cf, cg, ch, ci, ex int32
	var ey, ez, eA, eB, d, C, aW, cj, eC, eD, eE, N, ck, eF, g, s int32
	var cl, cm, cn, co, as, eG, O, P, cp, cq, cr, cs, ct, aX, aY, Q int32
	var cu, aZ, cv, a0, cw, a1, cx, j, cy, cz, a2, a3, eH, o, cA, eI int32
	var cB, a4, cC, t, cD, cE, cF, cG, at, eJ, R, S, cH, cI, cJ, cK int32
	var cL, a5, a6, T, cM, a7, a8, cN, cO, a9, k, cP, cQ, U, ba, bb int32
	var cR, cS, bc, eK, cT, eL, eM, cU, cV, eN, eO, bd, be, bf, eP, eQ int32
	var bg, eR, V, au, cW, W, bh, cX, cY, av, bi, bj, cZ, D, aw, bk int32
	var eS, c0, eT, eU, eV, c1, c2, eW, c3, eX, eY, ax, c4, c5, eZ, bl int32
	var e0, c6, X, Y, ay, bm, bn, az, c, e1, c7, c8, Z, c9, z, da int32
	var db, dc, bo, aA, bp, bq, aB, br, aC, dd, de, e2, df, e3, e4, dg int32
	var E, dh, bs, e5, di, dj, e6, F, aa, bt, dk, e7, e8, e9, ab, dl int32
	var fa, h, u, dm, dn, do, dp, aD, fb, ac, ad, dq, dr, ds, dt, du int32
	var bu, bv, ae, dv, bw, dw, bx, dx, by, dy, l, dz, dA, fc, bz, dB int32
	var fd, dC, fe, ff, fg, fh, dD, fi, dE, dF, bA, dG, fj, dH, fk, fl int32
	var dI, dJ, fm, fn, dK, fo, dL, bB, af, dM, fp, v, dN, dO, dP, dQ int32
	var aE, fq, ag, ah, dR, dS, dT, dU, dV, bC, bD, ai, dW, bE, bF, dX int32
	var dY, bG, n, dZ, d0, d1, fr, d2, bH, bI, fs, aF, G, p, q, w int32
	var bJ, bK, ft, d3, d4, fu, fv, d5, fw, fx, bL, fy, aj, d6, fz, d7 int32
	var d8, fA, x, y, d9, fB, ea, eb, fC, bM, ec, aG, ed, fD, fE, aH int32
	var aI, fF, bN, fG, aJ, aK, ee, fH, fI, bO, fJ, fK int64
	_ = fy
	ef = m.G0
	ak = ef - 16
	m.G0 = ak
	if 32768 < uint32(l1) {
		goto A
	}
	if l2 == 0 {
		goto B
	}
A:
	if -1 < l1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = l1
	Fn2427(m, 61, 17037481, ak)
	a = m.M
	aH = 0
j:
	m.G0 = ak + 16
	return aH
B:
	aL = int32(uint32(l1+3) >> 2)
	if 16 < uint32(l1) {
		goto D
	}
	bP = 1
	if 4 < uint32(l1) {
		goto E
	}
	bQ = bP
F:
	bU = bQ
G:
	e = l0 + bU*12
	i = e + 712
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if uint32(eh) < 4 {
		goto d
	}
	aM = f + 40
	ei = *(*int32)(unsafe.Add(a, uint32(aM)))
	H = ei
I:
	al = *(*int32)(unsafe.Add(a, uint32(aM)))
	if al == H {
		goto J
	}
	bV = al
K:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bV
	if al != H {
		H = al
		goto I
	}
	I = H & -4
	if I == 0 {
		goto d
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(f+10))))
	bW = 1
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if bX != 0 {
		goto L
	}
	A = bW
	an = I
k:
	if uint32(A) <= uint32(aN) {
		goto M
	}
	Fn2427(m, 21, 17037722, 0)
	a = m.M
d:
	b0 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if b0 == 0 {
		goto p
	}
	b1 = f + 16
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if en == 0 {
		goto N
	}
p:
	eq = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if eq != 0 {
		aG = f
		goto q
	}
H:
	b3 = 1
O:
	aR = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b4 == aR {
		bn = aR
		az = aR
		goto r
	}
	b5 = 0
	r = b5
	b = b4
	b6 = b5
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ao = b + 40
	er = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(er) < 4 {
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(ao)))
	J = es
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == J {
		goto R
	}
	b8 = ap
S:
	*(*int32)(unsafe.Add(a, uint32(ao))) = b8
	if ap != J {
		J = ap
		goto Q
	}
	K = J & -4
	if K == 0 {
		goto e
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	b9 = 1
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if ca != 0 {
		goto T
	}
	B = b9
	ar = K
l:
	if uint32(B) <= uint32(aS) {
		goto U
	}
	Fn2427(m, 21, 17037722, 0)
	a = m.M
e:
	L = b6 + 1
	cd = b + 16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = b + 20
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg == 0 {
		goto V
	}
	ch = 1
	if ce != 0 {
		ax = ch
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	*(*int32)(unsafe.Add(a, uint32(cd))) = cg
	ci = b + 15
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	ey = ex & 254
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(ey)
	ax = ch
m:
	if r != 0 {
		goto W
	}
	X = b
	Y = 0
n:
	if ax|base.B2i32(4 < uint32(Y)) != 0 {
		bn = b
		az = X
		goto r
	}
	ay = X
	bm = Y
s:
	if b7 != 0 {
		r = ay
		b = b7
		b6 = bm
		goto P
	}
	bn = 0
	az = ay
r:
	if az != 0 {
		goto X
	}
	c = bn
Y:
	if c == 0 {
		goto Z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if e1 != 0 {
		goto f
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+12))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+10))))
	if uint32(c7) <= uint32(c8) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = (c7 - c8) & 65535
	z = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if 4095 < uint32(z) {
		bo = 4
		goto aa
	}
	da = base.I32_div_u_s(int32(4096), z&65535)
	db = 4
	if uint32(db) < uint32(da) {
		goto ab
	}
	dc = db
ac:
	bo = dc
aa:
	if uint32(bo) < uint32(c9) {
		goto ad
	}
	aA = c9
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+10))))
	aB = bp + z*bq
	br = bp + (aA+bq+-1)*z
	if uint32(br) < uint32(aB) {
		goto af
	}
	aC = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(aB+aC))) = bp + z*(bq+1) + aC
	dd = aC + z
	if uint32(aB+dd) <= uint32(br) {
		aC = dd
		goto ag
	}
af:
	de = c + 16
	e2 = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(br))) = e2
	*(*int32)(unsafe.Add(a, uint32(de))) = aB
	df = c + 10
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(df))))
	e4 = e3 + aA
	*(*uint16)(unsafe.Add(a, uint32(df))) = uint16(e4)
	dg = aA * z
	if dg == 0 {
		goto f
	}
	aI = base.I64_extend_i32_u(dg)
	E = Z + 576
	if uint32(E) < 19620544 {
		goto t
	}
	if 19624704 <= uint32(E) {
		goto t
	}
	dh = Z + 592
	fF = *(*int64)(unsafe.Add(a, uint32(dh)))
	bN = fF + aI
	*(*int64)(unsafe.Add(a, uint32(dh))) = bN
	bs = Z + 584
	fG = *(*int64)(unsafe.Add(a, uint32(bs)))
	aJ = fG
ah:
	if bN <= aJ {
		goto ai
	}
	aK = *(*int64)(unsafe.Add(a, uint32(bs)))
	e5 = base.B2i32(aK == aJ)
	if aK == aJ {
		goto aj
	}
	ee = aK
ak:
	*(*int64)(unsafe.Add(a, uint32(bs))) = ee
	if e5 == 0 {
		aJ = aK
		goto ah
	}
ai:
	fH = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = fH + aI
f:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if e6 == c {
		aG = c
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if bt == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bt+48))) = F
al:
	if F == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F+52))) = bt
am:
	dk = e + 716
	e7 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if c != e7 {
		goto an
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = e8
an:
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != e9 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	ab = *(*int32)(unsafe.Add(a, uint32(e+720)))
	if 512 < uint32(ab) {
		goto b
	}
	dl = ab + 3
	fa = *(*int32)(unsafe.Add(a, uint32(aa+dl&-4+196)))
	if F != 0 {
		goto ao
	}
	h = 17089152
ap:
	if fa == h {
		goto b
	}
	u = int32(uint32(dl) >> 2)
	if uint32(ab) < 5 {
		ae = 0
		goto aq
	}
	if 16 < uint32(ab) {
		goto ar
	}
	dp = (u + 1) & 14
as:
	aD = e + 700
at:
	fb = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	ac = fb + 3
	ad = int32(uint32(ac) >> 2)
	if 19 < uint32(ac) {
		goto au
	}
	dq = 1
	if 7 < uint32(ac) {
		goto av
	}
	dr = dq
aw:
	bu = dr
u:
	if uint32(aD) <= uint32(aa+712) {
		goto ax
	}
	if dp == bu {
		aD = aD + -12
		goto at
	}
ax:
	if uint32(ad) < uint32(u) {
		goto ay
	}
	bv = u
az:
	if uint32(u) < uint32(bv) {
		goto b
	}
	ae = bv
aq:
	dv = u - ae
	bw = (dv + 1) & 7
	if bw == 0 {
		by = ae
		goto aA
	}
	dw = bw
	bx = ae<<2 + aa + 196
aB:
	*(*int32)(unsafe.Add(a, uint32(bx))) = h
	dx = dw + -1
	if dx != 0 {
		dw = dx
		bx = bx + 4
		goto aB
	}
	by = ae + bw
aA:
	if uint32(dv) < 7 {
		goto b
	}
	dy = u - by + 1
	l = aa + by<<2
aC:
	*(*int32)(unsafe.Add(a, uint32(l+224))) = h
	*(*int32)(unsafe.Add(a, uint32(l+220))) = h
	*(*int32)(unsafe.Add(a, uint32(l+216))) = h
	*(*int32)(unsafe.Add(a, uint32(l+212))) = h
	*(*int32)(unsafe.Add(a, uint32(l+208))) = h
	*(*int32)(unsafe.Add(a, uint32(l+204))) = h
	*(*int32)(unsafe.Add(a, uint32(l+200))) = h
	*(*int32)(unsafe.Add(a, uint32(l+196))) = h
	dz = dy + -8
	if dz != 0 {
		dy = dz
		l = l + 32
		goto aC
	}
b:
	dA = aa + 164
	fc = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = fc + -1
	*(*int64)(unsafe.Add(a, uint32(c+48))) = 0
	bz = c + 14
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dB&1 == 0 {
		dD = dB
		goto aD
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c+44)))
	dC = fd + 176
	fe = *(*int32)(unsafe.Add(a, uint32(dC)))
	ff = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c+12))))
	*(*int32)(unsafe.Add(a, uint32(dC))) = fe - ff*fg
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	dD = fh
aD:
	fi = dD & 254
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(fi)
	dE = *(*int32)(unsafe.Add(a, uint32(e+720)))
	dF = base.B2i32(dE == 32776)
	bA = c + 14
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dF == dG&1 {
		dK = dG
		goto aE
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+44)))
	dH = fj + 176
	fk = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c+12))))
	dI = fk * fl
	if dE == 32776 {
		goto aF
	}
	dJ = 0 - dI
aG:
	fm = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + fm
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dK = fn
aE:
	fo = dK&254 | dF
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(fo)
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(c+52))) = dL
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bB
	if bB == dL {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bB+52))) = c
aI:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	af = *(*int32)(unsafe.Add(a, uint32(e+720)))
	if 512 < uint32(af) {
		goto g
	}
	dM = af + 3
	fp = *(*int32)(unsafe.Add(a, uint32(l0+dM&-4+196)))
	if fp == c {
		goto g
	}
	v = int32(uint32(dM) >> 2)
	if uint32(af) < 5 {
		ai = 0
		goto aJ
	}
	if 16 < uint32(af) {
		goto aK
	}
	dQ = (v + 1) & 14
aL:
	aE = e + 700
aM:
	fq = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	ag = fq + 3
	ah = int32(uint32(ag) >> 2)
	if 19 < uint32(ag) {
		goto aN
	}
	dR = 1
	if 7 < uint32(ag) {
		goto aO
	}
	dS = dR
aP:
	bC = dS
v:
	if uint32(aE) <= uint32(l0+712) {
		goto aQ
	}
	if dQ == bC {
		aE = aE + -12
		goto aM
	}
aQ:
	if uint32(ah) < uint32(v) {
		goto aR
	}
	bD = v
aS:
	if uint32(v) < uint32(bD) {
		goto g
	}
	ai = bD
aJ:
	dW = v - ai
	bE = (dW + 1) & 7
	if bE == 0 {
		bG = ai
		goto aT
	}
	bF = ai<<2 + l0 + 196
	dX = bE
aU:
	*(*int32)(unsafe.Add(a, uint32(bF))) = c
	dY = dX + -1
	if dY != 0 {
		bF = bF + 4
		dX = dY
		goto aU
	}
	bG = ai + bE
aT:
	if uint32(dW) < 7 {
		goto g
	}
	n = l0 + bG<<2
	dZ = v - bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(n+224))) = c
	*(*int32)(unsafe.Add(a, uint32(n+220))) = c
	*(*int32)(unsafe.Add(a, uint32(n+216))) = c
	*(*int32)(unsafe.Add(a, uint32(n+212))) = c
	*(*int32)(unsafe.Add(a, uint32(n+208))) = c
	*(*int32)(unsafe.Add(a, uint32(n+204))) = c
	*(*int32)(unsafe.Add(a, uint32(n+200))) = c
	*(*int32)(unsafe.Add(a, uint32(n+196))) = c
	d0 = dZ + -8
	if d0 != 0 {
		n = n + 32
		dZ = d0
		goto aV
	}
g:
	d1 = l0 + 164
	fr = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = fr + 1
	aG = c
q:
	ed = aG + 15
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	fE = fD & 1
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(fE)
	aH = aG
	goto j
C:
	eg = Fn2513(m, l0, l1, l2)
	a = m.M
	aH = eg
	goto j
D:
	if uint32(l1) < 65 {
		goto aW
	}
	bR = aL
aX:
	bS = bR + -1
	bT = base.I32_clz(bS)
	bU = int32(uint32(bS)>>(uint(29-bT)%32))&3 - bT<<2 + 121
	goto G
E:
	bQ = (aL + bP) & 14
	goto F
aW:
	bR = (aL + 3) & 60
	goto aX
J:
	bV = H & 3
	goto K
L:
	if aN == 0 {
		A = bW
		an = I
		goto k
	}
	am = bX
	aO = 1
aY:
	aP = aO + 1
	bY = *(*int32)(unsafe.Add(a, uint32(am)))
	if bY == 0 {
		A = aP
		an = am
		goto k
	}
	if uint32(aO) < uint32(aN) {
		am = bY
		aO = aP
		goto aY
	}
	A = aP
	an = am
	goto k
M:
	aQ = f + 24
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if !(uint32(A) <= uint32(ej)) {
		Fn2427(m, 21, 17032978, 0)
		a = m.M
		goto d
	}
	bZ = f + 20
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	*(*int32)(unsafe.Add(a, uint32(bZ))) = I
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	em = el - A
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(em)
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0
	b2 = f + 15
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	ep = eo & 254
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(ep)
	goto p
R:
	b8 = J & 3
	goto S
T:
	if aS == 0 {
		B = b9
		ar = K
		goto l
	}
	aq = ca
	aT = 1
aZ:
	aU = aT + 1
	cb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cb == 0 {
		B = aU
		ar = aq
		goto l
	}
	if uint32(aT) < uint32(aS) {
		aq = cb
		aT = aU
		goto aZ
	}
	B = aU
	ar = aq
	goto l
U:
	aV = b + 24
	et = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if !(uint32(B) <= uint32(et)) {
		Fn2427(m, 21, 17032978, 0)
		a = m.M
		goto e
	}
	cc = b + 20
	eu = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = eu
	*(*int32)(unsafe.Add(a, uint32(cc))) = K
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	ew = ev - B
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(ew)
	goto e
V:
	if ce != 0 {
		ax = 1
		goto m
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	if !(uint32(eA) <= uint32(ez)) {
		ax = 0
		goto m
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if eB&1 != 0 {
		ay = r
		bm = L
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+44)))
	C = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if aW == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aW+48))) = C
a0:
	if C == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C+52))) = aW
a1:
	cj = e + 716
	eC = *(*int32)(unsafe.Add(a, uint32(cj)))
	if b != eC {
		goto a2
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = eD
a2:
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	if b != eE {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	N = *(*int32)(unsafe.Add(a, uint32(e+720)))
	if 512 < uint32(N) {
		goto c
	}
	ck = N + 3
	eF = *(*int32)(unsafe.Add(a, uint32(d+ck&-4+196)))
	if C != 0 {
		goto a3
	}
	g = 17089152
a4:
	if eF == g {
		goto c
	}
	s = int32(uint32(ck) >> 2)
	if uint32(N) < 5 {
		Q = 0
		goto a5
	}
	if 16 < uint32(N) {
		goto a6
	}
	co = (s + 1) & 14
a7:
	as = e + 700
a8:
	eG = *(*int32)(unsafe.Add(a, uint32(as+8)))
	O = eG + 3
	P = int32(uint32(O) >> 2)
	if 19 < uint32(O) {
		goto a9
	}
	cp = 1
	if 7 < uint32(O) {
		goto ba
	}
	cq = cp
bb:
	aX = cq
w:
	if uint32(as) <= uint32(d+712) {
		goto bc
	}
	if co == aX {
		as = as + -12
		goto a8
	}
bc:
	if uint32(P) < uint32(s) {
		goto bd
	}
	aY = s
be:
	if uint32(s) < uint32(aY) {
		goto c
	}
	Q = aY
a5:
	cu = s - Q
	aZ = (cu + 1) & 7
	if aZ == 0 {
		a1 = Q
		goto bf
	}
	cv = aZ
	a0 = Q<<2 + d + 196
bg:
	*(*int32)(unsafe.Add(a, uint32(a0))) = g
	cw = cv + -1
	if cw != 0 {
		cv = cw
		a0 = a0 + 4
		goto bg
	}
	a1 = Q + aZ
bf:
	if uint32(cu) < 7 {
		goto c
	}
	cx = s - a1 + 1
	j = d + a1<<2
bh:
	*(*int32)(unsafe.Add(a, uint32(j+224))) = g
	*(*int32)(unsafe.Add(a, uint32(j+220))) = g
	*(*int32)(unsafe.Add(a, uint32(j+216))) = g
	*(*int32)(unsafe.Add(a, uint32(j+212))) = g
	*(*int32)(unsafe.Add(a, uint32(j+208))) = g
	*(*int32)(unsafe.Add(a, uint32(j+204))) = g
	*(*int32)(unsafe.Add(a, uint32(j+200))) = g
	*(*int32)(unsafe.Add(a, uint32(j+196))) = g
	cy = cx + -8
	if cy != 0 {
		cx = cy
		j = j + 32
		goto bh
	}
c:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cz
	a2 = d + 1604
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = a3
	if a3 == cz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b
	*(*int32)(unsafe.Add(a, uint32(a3+48))) = b
	eH = *(*int32)(unsafe.Add(a, uint32(d+1608)))
	U = eH
h:
	ba = base.B2i32(U == 32776)
	bb = b + 14
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if ba == cR&1 {
		bd = bb
		be = ba
		bf = cR
		goto x
	}
	cS = bb
	bc = ba
bj:
	eK = *(*int32)(unsafe.Add(a, uint32(b+44)))
	cT = eK + 176
	eL = *(*int32)(unsafe.Add(a, uint32(b+32)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	cU = eL * eM
	if bc != 0 {
		goto bk
	}
	cV = 0 - cU
bl:
	eN = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bd = cS
	be = bc
	bf = eO
x:
	eP = bf&254 | be
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(eP)
	eQ = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(eQ) < 4 {
		goto i
	}
	bg = b + 40
	eR = *(*int32)(unsafe.Add(a, uint32(bg)))
	V = eR
bm:
	au = *(*int32)(unsafe.Add(a, uint32(bg)))
	if au == V {
		goto bn
	}
	cW = au
bo:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cW
	if au != V {
		V = au
		goto bm
	}
	W = V & -4
	if W == 0 {
		goto i
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	cX = 1
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if cY != 0 {
		goto bp
	}
	D = cX
	aw = W
o:
	if uint32(D) <= uint32(bh) {
		goto bq
	}
	Fn2427(m, 21, 17037722, 0)
	a = m.M
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if c1 == 0 {
		goto y
	}
	c2 = b + 16
	eW = *(*int32)(unsafe.Add(a, uint32(c2)))
	if eW == 0 {
		goto br
	}
y:
	ay = r
	bm = L
	goto s
a3:
	g = C
	goto a4
a6:
	if uint32(N) < 65 {
		goto bs
	}
	cl = s
bt:
	cm = cl + -1
	cn = base.I32_clz(cm)
	co = int32(uint32(cm)>>(uint(29-cn)%32))&3 - cn<<2 + 121
	goto a7
bs:
	cl = (s + 3) & 60
	goto bt
a9:
	if uint32(O) <= 32771 {
		goto bu
	}
	aX = 73
	goto w
ba:
	cq = (P + cp) & 14
	goto bb
bu:
	if uint32(O) < 68 {
		goto bv
	}
	cr = P
bw:
	cs = cr + -1
	ct = base.I32_clz(cs)
	aX = int32(uint32(cs)>>(uint(29-ct)%32))&3 - ct<<2 + 121
	goto w
bv:
	cr = (P + 3) & 60
	goto bw
bd:
	aY = P + 1
	goto be
bi:
	*(*int32)(unsafe.Add(a, uint32(d+1600))) = b
	*(*int32)(unsafe.Add(a, uint32(a2))) = b
	o = *(*int32)(unsafe.Add(a, uint32(d+1608)))
	if 512 < uint32(o) {
		U = o
		goto h
	}
	cA = o + 3
	eI = *(*int32)(unsafe.Add(a, uint32(d+cA&-4+196)))
	if eI != b {
		goto bx
	}
	cB = 0
	a4 = b + 14
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cC&1 != 0 {
		cS = a4
		bc = cB
		goto bj
	}
	bd = a4
	be = cB
	bf = cC
	goto x
bx:
	t = int32(uint32(cA) >> 2)
	if uint32(o) < 5 {
		T = 0
		goto by
	}
	if 16 < uint32(o) {
		goto bz
	}
	cG = (t + 1) & 14
bA:
	at = d + 1588
bB:
	eJ = *(*int32)(unsafe.Add(a, uint32(at+8)))
	R = eJ + 3
	S = int32(uint32(R) >> 2)
	if 19 < uint32(R) {
		goto bC
	}
	cH = 1
	if 7 < uint32(R) {
		goto bD
	}
	cI = cH
bE:
	a5 = cI
z:
	if uint32(at) <= uint32(d+712) {
		goto bF
	}
	if cG == a5 {
		at = at + -12
		goto bB
	}
bF:
	if uint32(S) < uint32(t) {
		goto bG
	}
	a6 = t
bH:
	if uint32(t) < uint32(a6) {
		U = o
		goto h
	}
	T = a6
by:
	cM = t - T
	a7 = (cM + 1) & 7
	if a7 == 0 {
		a9 = T
		goto bI
	}
	a8 = T<<2 + d + 196
	cN = a7
bJ:
	*(*int32)(unsafe.Add(a, uint32(a8))) = b
	cO = cN + -1
	if cO != 0 {
		a8 = a8 + 4
		cN = cO
		goto bJ
	}
	a9 = T + a7
bI:
	if uint32(cM) < 7 {
		U = o
		goto h
	}
	k = d + a9<<2
	cP = t - a9 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(k+224))) = b
	*(*int32)(unsafe.Add(a, uint32(k+220))) = b
	*(*int32)(unsafe.Add(a, uint32(k+216))) = b
	*(*int32)(unsafe.Add(a, uint32(k+212))) = b
	*(*int32)(unsafe.Add(a, uint32(k+208))) = b
	*(*int32)(unsafe.Add(a, uint32(k+204))) = b
	*(*int32)(unsafe.Add(a, uint32(k+200))) = b
	*(*int32)(unsafe.Add(a, uint32(k+196))) = b
	cQ = cP + -8
	if cQ != 0 {
		k = k + 32
		cP = cQ
		goto bK
	}
	U = o
	goto h
bz:
	if uint32(o) < 65 {
		goto bL
	}
	cD = t
bM:
	cE = cD + -1
	cF = base.I32_clz(cE)
	cG = int32(uint32(cE)>>(uint(29-cF)%32))&3 - cF<<2 + 121
	goto bA
bL:
	cD = (t + 3) & 60
	goto bM
bC:
	if uint32(R) <= 32771 {
		goto bN
	}
	a5 = 73
	goto z
bD:
	cI = (S + cH) & 14
	goto bE
bN:
	if uint32(R) < 68 {
		goto bO
	}
	cJ = S
bP:
	cK = cJ + -1
	cL = base.I32_clz(cK)
	a5 = int32(uint32(cK)>>(uint(29-cL)%32))&3 - cL<<2 + 121
	goto z
bO:
	cJ = (S + 3) & 60
	goto bP
bG:
	a6 = S + 1
	goto bH
bk:
	cV = cU
	goto bl
bn:
	cW = V & 3
	goto bo
bp:
	if bh == 0 {
		D = cX
		aw = W
		goto o
	}
	av = cY
	bi = 1
bQ:
	bj = bi + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if cZ == 0 {
		D = bj
		aw = av
		goto o
	}
	if uint32(bi) < uint32(bh) {
		av = cZ
		bi = bj
		goto bQ
	}
	D = bj
	aw = av
	goto o
bq:
	bk = b + 24
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if !(uint32(D) <= uint32(eS)) {
		Fn2427(m, 21, 17032978, 0)
		a = m.M
		goto i
	}
	c0 = b + 20
	eT = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = eT
	*(*int32)(unsafe.Add(a, uint32(c0))) = W
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	eV = eU - D
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(eV)
	goto i
br:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1
	c3 = b + 15
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	eY = eX & 254
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(eY)
	goto y
W:
	c4 = 24
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(b+c4))))
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(r+c4))))
	if uint32(c5) < uint32(eZ) {
		X = r
		Y = L
		goto n
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	if bl-c5 <= int32(uint32(bl)>>3) {
		X = r
		Y = L
		goto n
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	if uint32(e0) < uint32(bl) {
		goto bR
	}
	c6 = b
bS:
	X = c6
	Y = L
	goto n
bR:
	c6 = r
	goto bS
Z:
	d2 = l0 + 168
	bH = *(*int32)(unsafe.Add(a, uint32(d2)))
	bI = l0 + 172
	fs = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(bH) <= uint32(fs) {
		goto bT
	}
	ea = 74
	eb = 0
bU:
	*(*int32)(unsafe.Add(a, uint32(bI))) = eb
	*(*int32)(unsafe.Add(a, uint32(d2))) = ea
	fC = *(*int32)(unsafe.Add(a, uint32(e+720)))
	bM = 0
	ec = Fn2515(m, l0, i, fC, bM)
	a = m.M
	if b3&base.B2i32(ec == bM) != 0 {
		b3 = bM
		goto O
	}
	aH = ec
	goto j
X:
	c = az
	goto Y
ab:
	dc = da
	goto ac
ad:
	aA = bo
	goto ae
t:
	di = Z + 592
	fI = *(*int64)(unsafe.Add(a, uint32(di)))
	bO = fI + aI
	*(*int64)(unsafe.Add(a, uint32(di))) = bO
	dj = Z + 584
	fJ = *(*int64)(unsafe.Add(a, uint32(dj)))
	if bO <= fJ {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(dj))) = bO
bV:
	fK = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = fK + aI
	goto f
aj:
	ee = bN
	goto ak
ao:
	h = F
	goto ap
ar:
	if uint32(ab) < 65 {
		goto bW
	}
	dm = u
bX:
	dn = dm + -1
	do = base.I32_clz(dn)
	dp = int32(uint32(dn)>>(uint(29-do)%32))&3 - do<<2 + 121
	goto as
bW:
	dm = (u + 3) & 60
	goto bX
au:
	if uint32(ac) <= 32771 {
		goto bY
	}
	bu = 73
	goto u
av:
	dr = (ad + dq) & 14
	goto aw
bY:
	if uint32(ac) < 68 {
		goto bZ
	}
	ds = ad
b0:
	dt = ds + -1
	du = base.I32_clz(dt)
	bu = int32(uint32(dt)>>(uint(29-du)%32))&3 - du<<2 + 121
	goto u
bZ:
	ds = (ad + 3) & 60
	goto b0
ay:
	bv = ad + 1
	goto az
aF:
	dJ = dI
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(e+716))) = c
	goto aI
aK:
	if uint32(af) < 65 {
		goto b1
	}
	dN = v
b2:
	dO = dN + -1
	dP = base.I32_clz(dO)
	dQ = int32(uint32(dO)>>(uint(29-dP)%32))&3 - dP<<2 + 121
	goto aL
b1:
	dN = (v + 3) & 60
	goto b2
aN:
	if uint32(ag) <= 32771 {
		goto b3
	}
	bC = 73
	goto v
aO:
	dS = (ah + dR) & 14
	goto aP
b3:
	if uint32(ag) < 68 {
		goto b4
	}
	dT = ah
b5:
	dU = dT + -1
	dV = base.I32_clz(dU)
	bC = int32(uint32(dU)>>(uint(29-dV)%32))&3 - dV<<2 + 121
	goto v
b4:
	dT = (ah + 3) & 60
	goto b5
aR:
	bD = ah + 1
	goto aS
bT:
	aF = bH*12 + l0 + 712
	G = bH
	p = 74
	q = 0
b6:
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	if w == 0 {
		x = p
		y = q
		goto a
	}
	bJ = w + 15
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if uint32(bK) < 2 {
		x = p
		y = q
		goto a
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(w+24))))
	if ft != 0 {
		goto b7
	}
	d3 = bK + -2
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(d3)
	if 1 < uint32(d3&255) {
		goto b8
	}
	d4 = w + 14
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	fv = fu & 253
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(fv)
	d5 = w + 44
	fw = *(*int32)(unsafe.Add(a, uint32(d5)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	Fn2485(m, aF, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	bL = fx + 20
	fy = Fn2486(m, w, bL)
	a = m.M
	aj = (w + -1) & -4194304
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if d6 != 0 {
		goto b9
	}
	Fn2487(m, aj, bL)
	a = m.M
	x = p
	y = q
a:
	d9 = G + 1
	fB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(d9) <= uint32(fB) {
		aF = aF + 12
		G = d9
		p = x
		q = y
		goto b6
	}
	ea = x
	eb = y
	goto bU
b7:
	fA = bK & 1
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(fA)
	x = p
	y = q
	goto a
b8:
	if uint32(q) < uint32(G) {
		goto ca
	}
	d7 = q
cb:
	if uint32(G) < uint32(p) {
		goto cc
	}
	d8 = p
cd:
	x = d8
	y = d7
	goto a
b9:
	fz = *(*int32)(unsafe.Add(a, uint32(aj+80)))
	if d6 == fz {
		Fn2488(m, aj, bL)
		a = m.M
		x = p
		y = q
		goto a
	}
	Fn2489(m, aj, 0)
	a = m.M
	x = p
	y = q
	goto a
ca:
	d7 = G
	goto cb
cc:
	d8 = G
	goto cd
}
func Fn2444(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = 17089152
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
func Fn2597(m *base.Module, l0 int32) {
	a := m.M
	var aU, c, b, Y, aV, Z, i, aW, aX, aa, aY, ab, j, aZ, ac, ad int32
	var ae, k, af, ag, l, ah, a0, n, a1, ai, a2, aj, o, a3, ak, a4 int32
	var a5, a6, a7, al, a8, am, p, a9, an, ao, ba, ap, q, bb, bc, r int32
	var bd, s, be, bf, aq, ar, bg, as, t, bh, bi, u, bj, v, bk, bl int32
	var at, au, bm, av, w, bn, bo, x, bp, y, bq, br, bs, d, aw, bt int32
	var ax, z, bu, bv, bw, bx, by, bz, ay, bA, az, A, bB, aA, aB, bC int32
	var aC, B, bD, bE, C, bF, D, bG, bH, aD, aE, aF, bI, aG, E, bJ int32
	var bK, F, bL, G, bM, bN, aH, aI, aJ, bO, aK, H, bP, bQ, I, bR int32
	var J, bS, bT, aL, aM, aN, bU, aO, K, bV, bW, L, bX, N, bY, bZ int32
	var b0, e, f, b1, O, aP, b2, P, b3, g, Q, b4, b5, R, S, b6 int32
	var b7, aQ, T, b8, aR, U, b9, V, ca, cb, W, cc, X, cd, ce, cf int32
	var cg, ch, ci, aS, h, aT int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aW, aZ, a1, a3, a7, a9, bb, bc, bf, bh, bi, bl, bn, bo, br, bs
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bu, bz, bB, bD, bE, bH, bJ, bK, bN, bP, bQ, bT, bV, bW, bZ, b0
	_, _, _, _, _, _, _ = b3, b4, b5, b8, cb, ce, cf
	aU = m.G0
	c = aU - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l0
	b = *(*int32)(unsafe.Add(a, _consts[25]))
	Y = c + 240
	aV = m.G0
	Z = 16
	i = aV - Z
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	aW = Fn9572(m, b, 16980164, Y)
	a = m.M
	m.G0 = i + Z
	aX = int32(*(*int8)(unsafe.Add(a, uint32(l0+-4))))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aX
	aa = c + 224
	aY = m.G0
	ab = 16
	j = aY - ab
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	aZ = Fn9572(m, b, 17038497, aa)
	a = m.M
	m.G0 = j + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-7))))
	ad = 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-8))))
	k = 16
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-6))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-5))))
	l = (ac<<(uint(ad)%32)|ae<<(uint(k)%32)|af)<<(uint(ad)%32) | ag
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	ah = c + 208
	a0 = m.G0
	n = a0 - k
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	a1 = Fn9572(m, b, 17035094, ah)
	a = m.M
	m.G0 = n + k
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 12884901891
	ai = c + 192
	a2 = m.G0
	aj = 16
	o = a2 - aj
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	a3 = Fn9572(m, b, 17031574, ai)
	a = m.M
	m.G0 = o + aj
	ak = l0 + -1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a4 != 253 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-2))))
	if a5 != 253 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-3))))
	if a6 != 253 {
		goto b
	}
	a7 = Fn9501(m, 17036720, 28, 1, b)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 4
	d = l0 + l
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d
	aw = c + 112
	bt = m.G0
	ax = 16
	z = bt - ax
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aw
	bu = Fn9572(m, b, 17031537, aw)
	a = m.M
	m.G0 = z + ax
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bv != 253 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if bw != 253 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bx != 253 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if by != 253 {
		goto a
	}
	bz = Fn9501(m, 17036720, 28, 1, b)
	a = m.M
p:
	if l == 0 {
		goto d
	}
	b0 = Fn9501(m, 16980200, 14, 1, b)
	a = m.M
	if uint32(d) <= uint32(l0) {
		goto c
	}
	e = 0
q:
	f = l0 + e
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b1
	O = 16
	aP = c + O
	b2 = m.G0
	P = b2 - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aP
	b3 = Fn9572(m, b, 16782214, aP)
	a = m.M
	m.G0 = P + O
	g = 1
	Q = e + g
	b4 = base.B2i32(uint32(d) <= uint32(f+g))
	if uint32(d) <= uint32(f+g) {
		goto r
	}
	if uint32(e) < 7 {
		e = Q
		goto q
	}
r:
	if uint32(d) <= uint32(f+g) {
		goto c
	}
	if 9 <= ae<<24|ac<<16|af<<8|ag-Q {
		goto s
	}
	R = l0 + Q
t:
	if uint32(d) <= uint32(R) {
		goto c
	}
	S = R
u:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	b7 = m.G0
	aQ = 16
	T = b7 - aQ
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c
	b8 = Fn9572(m, b, 16782214, c)
	a = m.M
	m.G0 = T + aQ
	aR = S + 1
	if uint32(aR) < uint32(d) {
		S = aR
		goto u
	}
c:
	U = 10
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == b9 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == ca {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 1
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(U)
d:
	W = 10
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == cc {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X == cd {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 1
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(W)
v:
	cf = Fn9475(m, b)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < cg {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = ch
g:
	if -1 < h {
		aT = h
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 8
	aT = -1
x:
	Fn5769(m, aT, l0)
	a = m.M
	m.G0 = c + 256
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 253
	al = c + 176
	a8 = m.G0
	am = 16
	p = a8 - am
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	a9 = Fn9572(m, b, 17036136, al)
	a = m.M
	m.G0 = p + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-3))))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 3
	ao = c + 160
	ba = m.G0
	ap = 16
	q = ba - ap
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ao
	bb = Fn9572(m, b, 16782163, ao)
	a = m.M
	m.G0 = q + ap
	if an == 253 {
		goto y
	}
	bc = Fn9501(m, 16967506, 9, 1, b)
	a = m.M
y:
	r = 10
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == bd {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == be {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-2))))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 2
	ar = c + 144
	bg = m.G0
	as = 16
	t = bg - as
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ar
	bh = Fn9572(m, b, 16782163, ar)
	a = m.M
	m.G0 = t + as
	if aq == 253 {
		goto A
	}
	bi = Fn9501(m, 16967506, 9, 1, b)
	a = m.M
A:
	u = 10
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == bj {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == bk {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(u)
B:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 1
	au = c + 128
	bm = m.G0
	av = 16
	w = bm - av
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = au
	bn = Fn9572(m, b, 16782163, au)
	a = m.M
	m.G0 = w + av
	if at == 253 {
		goto C
	}
	bo = Fn9501(m, 16967506, 9, 1, b)
	a = m.M
C:
	x = 10
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == bp {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y == bq {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(x)
D:
	bs = Fn9501(m, 17036349, 146, 1, b)
	a = m.M
	goto o
h:
	bf = Fn9491(m, b, r)
	a = m.M
	goto z
i:
	bl = Fn9491(m, b, u)
	a = m.M
	goto B
j:
	br = Fn9491(m, b, x)
	a = m.M
	goto D
a:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 253
	ay = c + 96
	bA = m.G0
	az = 16
	A = bA - az
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	bB = Fn9572(m, b, 17036136, ay)
	a = m.M
	m.G0 = A + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	aB = c + 80
	bC = m.G0
	aC = 16
	B = bC - aC
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aB
	bD = Fn9572(m, b, 16782187, aB)
	a = m.M
	m.G0 = B + aC
	if aA == 253 {
		goto E
	}
	bE = Fn9501(m, 16967506, 9, 1, b)
	a = m.M
E:
	C = 10
	bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == bF {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D == bG {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(C)
F:
	aD = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d+aD))))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aD
	aF = c + 64
	bI = m.G0
	aG = 16
	E = bI - aG
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aF
	bJ = Fn9572(m, b, 16782187, aF)
	a = m.M
	m.G0 = E + aG
	if aE == 253 {
		goto G
	}
	bK = Fn9501(m, 16967506, 9, 1, b)
	a = m.M
G:
	F = 10
	bL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == bL {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == bM {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(F)
H:
	aH = 2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d+aH))))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH
	aJ = c + 48
	bO = m.G0
	aK = 16
	H = bO - aK
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aJ
	bP = Fn9572(m, b, 16782187, aJ)
	a = m.M
	m.G0 = H + aK
	if aI == 253 {
		goto I
	}
	bQ = Fn9501(m, 16967506, 9, 1, b)
	a = m.M
I:
	I = 10
	bR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == bR {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if J == bS {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(I)
J:
	aL = 3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+aL))))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aL
	aN = c + 32
	bU = m.G0
	aO = 16
	K = bU - aO
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aN
	bV = Fn9572(m, b, 16782187, aN)
	a = m.M
	m.G0 = K + aO
	if aM == 253 {
		goto K
	}
	bW = Fn9501(m, 16967506, 9, 1, b)
	a = m.M
K:
	L = 10
	bX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == bX {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N == bY {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(L)
L:
	goto p
k:
	bH = Fn9491(m, b, C)
	a = m.M
	goto F
l:
	bN = Fn9491(m, b, F)
	a = m.M
	goto H
m:
	bT = Fn9491(m, b, I)
	a = m.M
	goto J
n:
	bZ = Fn9491(m, b, L)
	a = m.M
	goto L
s:
	b5 = Fn9501(m, 17000611, 4, 1, b)
	a = m.M
	R = d + -8
	goto t
e:
	cb = Fn9491(m, b, U)
	a = m.M
	goto d
f:
	ce = Fn9491(m, b, W)
	a = m.M
	goto v
w:
	ci = Fn9469(m, b)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ci == 0 {
		h = aS
		goto g
	}
	Fn9470(m, b)
	a = m.M
	h = aS
	goto g
}
func Fn2703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bE, x, q, ah, y, z, ai, aj, ak, A, al, bF, am, B, C, an int32
	var ao, ap, D, E, aq, ar, as, F, at, bG, au, G, H, av, aw, o int32
	var ax, bH, ay, I, J, f, K, bI, az, aA, bJ, aB, aC, aD, j, aE int32
	var k, bK, bL, p, aF, bM, aG, L, N, g, O, bN, aH, aI, bO, aJ int32
	var aK, aL, l, aM, n, P, Q, R, aN, aO, aP, S, aQ, bP, aR, T int32
	var U, aS, h, r, V, aT, aU, aV, aW, bQ, bR, aX, aY, bS, bT, aZ int32
	var W, X, bU, i, bV, a0, s, bW, bX, b, a1, t, a2, a3, a4, Y int32
	var bY, u, Z, c, a5, a6, a7, a8, a9, ba, aa, bb, bc, bd, bZ, be int32
	var bf, ab, bg, bh, bi, bj, bk, bl, bm, ac, b0, v, ad, d, bn, bo int32
	var bp, b1, w, bq, b2, ae, br, bs, af, bt, bu, bv, b3, bw, bx, ag int32
	var by, bz, bA, bB, bC, bD, e int32
	bE = m.G0
	x = bE - 16
	m.G0 = x
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 19634640 {
		k = 12
		goto b
	}
	if q == 19635216 {
		k = 12
		goto b
	}
	ah = 19634640
	y = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if y != 0 {
		goto z
	}
	z = q
A:
	if z != ah {
		goto B
	}
	C = 1
i:
	if C != 0 {
		k = 12
		goto b
	}
	an = l1 + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = 19635216
	D = *(*int32)(unsafe.Add(a, uint32(ao+172)))
	if D != 0 {
		goto C
	}
	E = ao
D:
	if E != ap {
		goto E
	}
	H = 1
j:
	if H != 0 {
		k = 12
		goto b
	}
	av = 8
	aw = *(*int32)(unsafe.Add(a, uint32(an)))
	if aw == 19611248 {
		k = av
		goto b
	}
	if aw == 19614240 {
		k = av
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 19634640 {
		I = o
		goto k
	}
	if o == 19635216 {
		I = o
		goto k
	}
	ax = 19634640
	bH = Fn2866(m, o, ax)
	a = m.M
	if bH != 0 {
		goto F
	}
	ay = 19635216
G:
	I = ay
k:
	J = 0
	f = Fn2863(m, I, J)
	a = m.M
	if f == J {
		j = J
		goto d
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f+96))) = K
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f+20))) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 0
	bI = Fn2697(m, f, l0)
	a = m.M
	if -1 < bI {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		j = K
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA == 0 {
		goto l
	}
	j = K
d:
	aE = j
I:
	e = aE
a:
	m.G0 = x + 16
	return e
b:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bL = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	if bK>>2 <= bL {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 19634640 {
		L = p
		goto m
	}
	if p == 19635216 {
		L = p
		goto m
	}
	aF = 19634640
	bM = Fn2866(m, p, aF)
	a = m.M
	if bM != 0 {
		goto K
	}
	aG = 19635216
L:
	L = aG
m:
	N = 0
	g = Fn2863(m, L, N)
	a = m.M
	if g == N {
		l = N
		goto e
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(g+96))) = O
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(g+20))) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 0
	bN = Fn2697(m, g, l0)
	a = m.M
	if -1 < bN {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		l = O
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI == 0 {
		goto n
	}
	l = O
e:
	aM = l
N:
	e = aM
	goto a
f:
	C = B
	goto i
z:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if ak < 1 {
		B = aj
		goto f
	}
	A = y + 16
	al = ak
O:
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if bF == ah {
		goto P
	}
	am = al + -1
	if am == 0 {
		B = aj
		goto f
	}
	A = A + 4
	al = am
	goto O
Q:
	B = 0
	goto f
B:
	ai = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if ai != 0 {
		z = ai
		goto A
	}
	goto Q
P:
	C = 1
	goto i
g:
	H = G
	goto j
C:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if as < 1 {
		G = ar
		goto g
	}
	F = D + 16
	at = as
R:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if bG == ap {
		goto S
	}
	au = at + -1
	if au == 0 {
		G = ar
		goto g
	}
	F = F + 4
	at = au
	goto R
T:
	G = 0
	goto g
E:
	aq = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if aq != 0 {
		E = aq
		goto D
	}
	goto T
S:
	H = 1
	goto j
F:
	ay = ax
	goto G
l:
	Fn2323(m, f)
	a = m.M
	j = 0
	goto d
H:
	bJ = Fn2711(m, f, l1)
	a = m.M
	if bJ == 0 {
		aE = f
		goto I
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		j = aB
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		j = aB
		goto d
	}
	goto l
J:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19634640 {
		h = n
		goto o
	}
	if n == 19635216 {
		h = n
		goto o
	}
	P = 19634640
	Q = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if Q != 0 {
		goto U
	}
	R = n
V:
	if R != P {
		goto W
	}
	U = 1
p:
	if U != 0 {
		goto X
	}
	aS = 19635216
Y:
	h = aS
o:
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(h+84)))
	aT = 1
	aU = int32(uint32(V)>>14)&aT + base.B2i32(V&24 != r)
	aV = 3
	aW = aU << (uint(aV) % 32)
	bQ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bR = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aX = (bQ + bR*aT + aV) & -4
	if V&4 == r {
		W = aX
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h+444)))
	bS = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	aZ = bS + bT
	W = aX + aZ<<2 + (aZ+3)&-4 + 4
Z:
	X = Fn2589(m, W+aW)
	a = m.M
	if X != 0 {
		goto aa
	}
	bU = Fn4493(m)
	a = m.M
	b = bU
ab:
	if b == 0 {
		e = r
		goto a
	}
	a1 = 16
	*(*int32)(unsafe.Add(a, uint32(b+a1))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(l0+a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if a2 == 19611248 {
		goto q
	}
	if a2 == 19614240 {
		goto q
	}
	a3 = 0
	if t < a3 {
		goto c
	}
	a4 = t
	Y = a3
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = bY + Y<<3
	Z = Y
ad:
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == 0 {
		goto ae
	}
	if c != 19635428 {
		goto af
	}
ae:
	a5 = Z + 1
	if a5 <= a4 {
		u = u + 8
		Z = a5
		goto ad
	}
c:
	e = b
	goto a
K:
	aG = aF
	goto L
n:
	Fn2323(m, g)
	a = m.M
	l = 0
	goto e
M:
	bO = Fn2711(m, g, l1)
	a = m.M
	if bO == 0 {
		aM = g
		goto N
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		l = aJ
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		l = aJ
		goto e
	}
	goto n
h:
	U = T
	goto p
U:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if aP < 1 {
		T = aO
		goto h
	}
	S = Q + 16
	aQ = aP
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if bP == P {
		goto ah
	}
	aR = aQ + -1
	if aR == 0 {
		T = aO
		goto h
	}
	S = S + 4
	aQ = aR
	goto ag
ai:
	T = 0
	goto h
W:
	aN = *(*int32)(unsafe.Add(a, uint32(R+128)))
	if aN != 0 {
		R = aN
		goto V
	}
	goto ai
ah:
	U = 1
	goto p
X:
	aS = P
	goto Y
aa:
	if aU == 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
aj:
	i = X + aW
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if bV&64 == 0 {
		goto ak
	}
	Fn4586(m, i)
	a = m.M
ak:
	a0 = W + -8
	if a0 == 0 {
		goto al
	}
	base.MemoryFill(m, i+8, int32(0), a0)
al:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = h
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if bW != 0 {
		goto am
	}
	if 1073741823 < s {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
an:
	Fn2386(m, i)
	a = m.M
ao:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bX&4 == 0 {
		goto ap
	}
	Fn2054(m, i, h)
	a = m.M
ap:
	b = i
	goto ab
am:
	if 1073741823 < s {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
aq:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = r
	goto ao
q:
	if t < 0 {
		goto c
	}
	bm = t
	ac = 0
ar:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = b0 + ac<<3
	ad = ac
as:
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == 0 {
		goto at
	}
	if d != 19635428 {
		goto au
	}
at:
	bn = ad + 1
	if bn <= bm {
		v = v + 8
		ad = bn
		goto as
	}
	goto c
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
av:
	a8 = Fn2663(m, l1, c, a6, x+12)
	a = m.M
	if -1 < a8 {
		goto aw
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba != 0 {
		goto r
	}
	Fn2323(m, b)
	a = m.M
r:
	aa = 0
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		e = aa
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		e = aa
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = aa
	goto a
aw:
	if a8 != 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
ax:
	bZ = Fn2657(m, b, c, a6)
	a = m.M
	if bZ == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	if bf != 0 {
		goto t
	}
	Fn2323(m, b)
	a = m.M
t:
	ab = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		e = ab
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		e = ab
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = ab
	goto a
s:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto u
	}
	Fn2323(m, c)
	a = m.M
u:
	bk = Z + 1
	bl = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bk <= bl {
		a4 = bl
		Y = bk
		goto ac
	}
	goto c
au:
	bo = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ay:
	b1 = m.G0
	w = b1 - 16
	m.G0 = w
	bq = Fn1934(m, l1, d, bo, w+12)
	a = m.M
	if bq == -3 {
		ae = -1
		goto az
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ae = base.B2i32(bq != -1) & base.B2i32(b2 != 0)
az:
	m.G0 = w + 16
	if -1 < ae {
		goto aA
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < br {
		goto v
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	if bs != 0 {
		goto v
	}
	Fn2323(m, b)
	a = m.M
v:
	af = 0
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		e = af
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		e = af
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = af
	goto a
aA:
	if ae != 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + 1
aB:
	b3 = Fn2657(m, b, d, bo)
	a = m.M
	if b3 == 0 {
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		goto x
	}
	Fn2323(m, b)
	a = m.M
x:
	ag = 0
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		e = ag
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		e = ag
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = ag
	goto a
w:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto y
	}
	Fn2323(m, d)
	a = m.M
y:
	bC = ad + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bC <= bD {
		bm = bD
		ac = bC
		goto ar
	}
	goto c
	goto c
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, y, b, p, q, az, A, P, i, aA, Q, aB, R, aC, S, aD int32
	var T, U, V, W, X, Y, Z, B, g, r, l, f, aa, aE, aF, ab int32
	var s, h, C, ac, aG, aH, aI, ad, ae, t, D, af, aJ, j, u, v int32
	var aK, ag, E, F, aL, w, ah, aM, G, ai, aj, H, aN, k, aO, ak int32
	var aP, aQ, I, J, al, K, am, aR, an, L, ao, aS, aT, aU, ap, aV int32
	var aW, aX, aq, ar, z, N, aY, aZ, c, d, e, a0, as, x, n, o int32
	var at, a1, au, av, O, aw, a2, ax int32
	_, _, _, _ = aA, aB, aC, aD
	ay = m.G0
	y = ay - 16
	m.G0 = y
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(b) <= 423 {
		goto n
	}
	p = -424
	q = 80
b:
	az = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	A = az
	P = p + b
o:
	if A == 0 {
		goto i
	}
	i = A + P
	if i == 0 {
		goto i
	}
	aA = base.B2i32(423 < uint32(b))
	if 423 < uint32(b) {
		goto p
	}
	Q = -384
q:
	aB = base.B2i32(383 < uint32(b))
	if 383 < uint32(b) {
		goto r
	}
	R = -372
s:
	aC = base.B2i32(371 < uint32(b))
	if 371 < uint32(b) {
		goto t
	}
	S = -228
u:
	aD = base.B2i32(227 < uint32(b))
	if 227 < uint32(b) {
		goto v
	}
	T = -212
w:
	if 423 < uint32(b) {
		goto x
	}
	U = 52
y:
	if 383 < uint32(b) {
		goto z
	}
	V = 56
A:
	if 371 < uint32(b) {
		goto B
	}
	W = 48
C:
	if 227 < uint32(b) {
		goto D
	}
	X = 40
E:
	Y = l0 + 156
	Z = l0 + 84
	B = 0
	g = l1
	r = B
	l = B
	f = B
F:
	aa = g + 24
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	aF = Fn2871(m, l0, aE, y+12)
	a = m.M
	if 0 < aF {
		goto G
	}
	if i == l0+112 {
		goto H
	}
	ab = f
I:
	x = r
	n = l
	o = ab
e:
	at = g + 28
	a1 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if a1 == b {
		g = at
		r = x
		l = n
		f = o
		goto F
	}
	if x != 0 {
		goto J
	}
	au = o
K:
	if o != 0 {
		goto L
	}
	av = n
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if l2 == 0 {
		goto j
	}
	ax = at
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
j:
	m.G0 = y + 16
	return
n:
	if !(uint32(b) <= 383) {
		p = -384
		q = 52
		goto b
	}
	if !(uint32(b) <= 371) {
		p = -372
		q = 56
		goto b
	}
	if !(uint32(b) <= 227) {
		p = -228
		q = 48
		goto b
	}
	if uint32(b) < 212 {
		A = l0
		P = b
		goto o
	}
	p = -212
	q = 40
	goto b
i:
	O = l1
O:
	aw = O + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(O+32)))
	if a2 == b {
		O = aw
		goto O
	}
	if l2 == 0 {
		goto j
	}
	ax = aw
	goto N
p:
	Q = -424
	goto q
r:
	R = Q
	goto s
t:
	S = R
	goto u
v:
	T = S
	goto w
x:
	U = 80
	goto y
z:
	V = U
	goto A
B:
	W = V
	goto C
D:
	X = W
	goto E
G:
	s = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = s & -2
	C = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if C != 19580768 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aG != aH {
		goto c
	}
	aI = base.I32_div_s(g-19639200, int32(28))
	ad = aI * 11
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[27]))))
	if uint32(ae) < 2 {
		goto Q
	}
	t = 0
	D = ad + 19946481
	af = ae
R:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	j = *(*int32)(unsafe.Add(a, uint32(aJ*28)+uint32(_consts[28])))
	if uint32(j) <= 423 {
		goto S
	}
	u = -424
	v = 80
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	ag = u + j
	E = aK
T:
	if E != 0 {
		goto U
	}
	w = t
f:
	ah = af + -1
	if ah != 0 {
		t = w
		D = D + 1
		af = ah
		goto R
	}
	H = w
V:
	if H == 0 {
		goto k
	}
	if H != i {
		k = l
		goto W
	}
k:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	k = aN
W:
	if f == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if f == aO {
		goto l
	}
	c = 1
	d = k
	e = f
a:
	if s&1 != 0 {
		x = c
		n = d
		o = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	as = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		x = c
		n = d
		o = e
		goto e
	}
	Fn2323(m, s)
	a = m.M
	x = c
	n = d
	o = e
	goto e
H:
	ab = 51
	goto I
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(h+24)))
	c = r
	d = k
	e = aZ
	goto a
c:
	if i != l0+60 {
		goto m
	}
	if h != 19619644 {
		goto m
	}
	c = r
	d = l
	e = 738
	goto a
P:
	if C != 19618264 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if aT != 1172 {
		goto c
	}
	if i != Y {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	c = r
	d = l
	e = aU
	goto a
Q:
	if uint32(b) < 212 {
		G = l0
		ai = b
		goto X
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	G = aM
	ai = T + b
X:
	if G != 0 {
		goto Y
	}
	aj = 0
Z:
	H = aj
	goto V
S:
	if !(uint32(j) <= 383) {
		u = -384
		v = 52
		goto d
	}
	if !(uint32(j) <= 371) {
		u = -372
		v = 56
		goto d
	}
	if !(uint32(j) <= 227) {
		u = -228
		v = 48
		goto d
	}
	if !(212 <= uint32(j)) {
		ag = j
		E = l0
		goto T
	}
	u = -212
	v = 40
	goto d
U:
	F = E + ag
	if F == 0 {
		w = t
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if aL == 0 {
		w = t
		goto f
	}
	if t != 0 {
		goto k
	}
	w = F
	goto f
Y:
	aj = G + ai
	goto Z
l:
	ak = 12
	aP = *(*int32)(unsafe.Add(a, uint32(ac+ak)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g+ak)))
	if aP != aQ {
		c = 1
		d = k
		e = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if J == 0 {
		goto aa
	}
	al = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if 1 <= al {
		goto ab
	}
	c = 1
	d = k
	e = f
	goto a
aa:
	L = l0
ac:
	if L == I {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+128)))
	if ao != 0 {
		L = ao
		goto ac
	}
	if I == 19638760 {
		goto g
	}
	c = 1
	d = k
	e = f
	goto a
ab:
	K = J + 16
	am = al
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	if aR == I {
		goto g
	}
	an = am + -1
	if an != 0 {
		K = K + 4
		am = an
		goto ad
	}
	c = 1
	d = k
	e = f
	goto a
m:
	if l != 0 {
		goto h
	}
	if C != 19579712 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if ap != aW {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ar = aX
	z = ap
ae:
	N = 1
	if l3 != 0 {
		c = N
		d = z
		e = f
		goto a
	}
	if ar != 1173 {
		c = N
		d = z
		e = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY & -2049
	c = N
	d = z
	e = f
	goto a
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ar = aq
	z = aq
	goto ae
J:
	au = n
	goto K
L:
	av = au
	goto M
}
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, b, a6, a7, a8, a9, ba, r, ae, af, I, bb, J, bc, bd, be int32
	var bf, bg, bh, bi, C, ag, ah, bj, bk, bl, bm, bn, D, ai, aj, K int32
	var bo, ak, al, am, h, L, an, N, bp, bq, s, br, O, ao, ap, aq int32
	var bs, bt, bu, bv, bw, j, ar, as, bx, by, at, bz, au, bA, bB, av int32
	var bC, aw, bD, bE, bF, bG, bH, bI, bJ, bK, bL, t, ax, ay, az, bM int32
	var u, e, bN, bO, bP, bQ, bR, k, aA, bS, aB, v, P, o, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, w, aC, aD, Q, aE, b1, x, f, b2, b3 int32
	var b4, b5, b6, l, aF, b7, aG, y, R, p, b8, z, S, aH, aI, aJ int32
	var b9, d, E, ca, aK, T, U, aL, aM, aN, V, aO, cb, aP, W, X int32
	var Y, aQ, cc, Z, A, aa, cd, aR, aS, F, aT, aU, q, aV, aW, G int32
	var aX, aY, H, g, ce, cf, cg, ch, ci, n, aZ, cj, a0, B, ab, i int32
	var a1, a2, ck, cl, ac, cm, cn, a3, a4, ad, c int32
	var co, cp, cq, cr, cs, ct, cu int64
	_ = cn
	a5 = m.G0
	b = a5 - 48
	m.G0 = b
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if a7&16 != 0 {
		goto y
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Fn3310(m, 16861263)
	a = m.M
	if r == a8 {
		goto h
	}
	Fn4458(m, ba, a9, r)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	c = 0
a:
	m.G0 = b + 48
	return c
y:
	I = 0
	if l1|l2 == I {
		goto b
	}
	bb = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	bc = Fn5310(m, J)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	if bd == bb {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[29])))
	if be == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J+3724)))
	if bf != 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	bg = Fn9534(m, l1, 16980459)
	a = m.M
	if bg == 0 {
		goto d
	}
	bh = Fn9534(m, l1, 16980318)
	a = m.M
	if bh == 0 {
		goto d
	}
	bi = Fn9534(m, l1, 16873669)
	a = m.M
	if bi == 0 {
		goto d
	}
	C = Fn4105(m, l1)
	a = m.M
	if C != 0 {
		goto z
	}
	K = -1
t:
	if K < 0 {
		c = I
		goto a
	}
	if l1 != 0 {
		goto A
	}
	bo = Fn3356(m, l0, 0, l2)
	a = m.M
	c = bo
	goto a
b:
	K = 0
	goto t
d:
	if l2 == 0 {
		goto b
	}
	bj = Fn9534(m, l2, 16795051)
	a = m.M
	if bj == 0 {
		goto b
	}
	bk = Fn9534(m, l2, 16892375)
	a = m.M
	if bk == 0 {
		goto b
	}
	bl = Fn9534(m, l2, 16913575)
	a = m.M
	if bl == 0 {
		goto b
	}
	bm = Fn9534(m, l2, 16895008)
	a = m.M
	if bm == 0 {
		goto b
	}
	bn = Fn9534(m, l2, 16806747)
	a = m.M
	if bn == 0 {
		goto b
	}
	D = Fn4125(m, l2)
	a = m.M
	if D != 0 {
		goto B
	}
	K = -1
	goto t
z:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if ah != 0 {
		goto d
	}
	Fn2323(m, C)
	a = m.M
	goto d
B:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	if aj != 0 {
		goto b
	}
	Fn2323(m, D)
	a = m.M
	goto b
A:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ak != 0 {
		goto C
	}
	aq = b + 37
D:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	if bt != 117 {
		goto i
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if bu&255 != 116 {
		goto i
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if bv&255 != 102 {
		goto i
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if j == 95 {
		goto E
	}
	ar = j
F:
	switch ar&255 + -49 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	case 7:
		goto I
	}
c:
	z = Fn4120(m, l1, 17020987)
	a = m.M
	if z != 0 {
		goto J
	}
	d = 0
K:
	if d == 0 {
		c = I
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if ca&8 == 0 {
		goto L
	}
	c = d
	goto a
C:
	al = b + 47
	am = ak
	h = b + 37
	L = l1 + 1
	an = 0
M:
	N = am & 255
	if N == 46 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[30])))
	if bp&7 != 0 {
		goto u
	}
	O = h
	ao = 1
N:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ap != 0 {
		am = ap
		h = O
		L = L + 1
		an = ao
		goto M
	}
	aq = O
	goto D
u:
	if an == 0 {
		s = h
		goto v
	}
	if h == b+37 {
		s = h
		goto v
	}
	if h == al {
		goto c
	}
	bq = 95
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bq)
	s = h + 1
v:
	if s == al {
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(br)
	O = s + 1
	ao = 0
	goto N
i:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+37))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(b+41))))
	if bF^1768125281|(bG^105) == 0 {
		goto O
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+37))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b+45))))
	if co^7595711593743086453|cp != 0 {
		goto P
	}
O:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+87))))
	if bI&16 != 0 {
		goto Q
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn3310(m, 16861263)
	a = m.M
	if t == bJ {
		goto j
	}
	Fn4458(m, bL, bK, t)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	Fn2323(m, t)
	a = m.M
j:
	c = 0
	goto a
H:
	if j&255 == 95 {
		goto R
	}
	av = 4
S:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+av))))
	if bC != 50 {
		goto c
	}
	if j&255 == 95 {
		goto T
	}
	aw = 5
U:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+aw))))
	if bD != 0 {
		goto c
	}
	bE = Fn3362(m, l0, l2, 0)
	a = m.M
	c = bE
	goto a
G:
	if j&255 == 95 {
		goto V
	}
	at = 4
W:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+at))))
	if bz != 54 {
		goto c
	}
	if j&255 == 95 {
		goto X
	}
	au = 5
Y:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+au))))
	if bA != 0 {
		goto c
	}
	bB = Fn3361(m, l0, l2, 0)
	a = m.M
	c = bB
	goto a
I:
	if j&255 == 95 {
		goto Z
	}
	as = 4
aa:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+as))))
	if bx != 0 {
		goto c
	}
	by = Fn3356(m, l0, 0, l2)
	a = m.M
	c = by
	goto a
E:
	ar = bw
	goto F
Z:
	as = 5
	goto aa
V:
	at = 5
	goto W
X:
	au = 6
	goto Y
R:
	av = 5
	goto S
T:
	aw = 6
	goto U
P:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+37))
	bV = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if bU^1769234796|(bV^3239529) == 0 {
		goto k
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+37))
	if cq == 13897201679098220 {
		goto k
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+37))
	cs = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if cr^4122262848698020713|(cs^13896973169473631) == 0 {
		goto k
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+37))
	cu = int64(*(*uint16)(unsafe.Add(a, uint32(b+45))))
	if ct^6861574022856930153|(cu^49) != 0 {
		goto c
	}
k:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+87))))
	if bX&16 != 0 {
		goto ab
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn3310(m, 16861263)
	a = m.M
	if w == bY {
		goto l
	}
	Fn4458(m, b0, bZ, w)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto l
	}
	Fn2323(m, w)
	a = m.M
l:
	c = 0
	goto a
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if az&64 == 0 {
		goto ac
	}
	if az&32 == 0 {
		goto ad
	}
	u = l0 + 20
ae:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < e {
		goto af
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bO, 16883995)
	a = m.M
	o = bN
e:
	c = o
	goto a
ac:
	bT = Fn3363(m, l0, l2, 128)
	a = m.M
	c = bT
	goto a
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	u = bM
	goto ae
af:
	if u == 0 {
		goto ag
	}
	if e == 1 {
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
		o = bP*24 + 19690980
		goto e
	}
ag:
	if e == 0 {
		o = 19690960
		goto e
	}
	if !(uint32(e) < 2147483631) {
		bQ = 0
		bR = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bR, 16905618)
		a = m.M
		o = bQ
		goto e
	}
	k = Fn2589(m, e+17)
	a = m.M
	if k == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19575216
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aA + 1
ai:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = e
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(k+e+16))) = uint8(bS)
	v = k
aj:
	if u == 0 {
		P = v
		goto m
	}
	if e == 0 {
		P = v
		goto m
	}
	base.MemoryCopy(m, v+16, u, e)
	o = v
	goto e
m:
	o = P
	goto e
ah:
	aB = Fn4493(m)
	a = m.M
	if aB != 0 {
		v = aB
		goto aj
	}
	P = 0
	goto m
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if Q&28 != 4 {
		goto ak
	}
	if Q&32 == 0 {
		goto al
	}
	if Q&64 != 0 {
		goto am
	}
	aE = 28
an:
	x = l0 + aE
ao:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < f {
		goto ap
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, b3, 16883995)
	a = m.M
	p = b2
f:
	c = p
	goto a
ak:
	b8 = Fn3363(m, l0, l2, 256)
	a = m.M
	c = b8
	goto a
al:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = b1
	goto ao
am:
	aE = 20
	goto an
ap:
	if x == 0 {
		goto aq
	}
	if f == 1 {
		b4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
		p = b4*24 + 19690980
		goto f
	}
aq:
	if f == 0 {
		p = 19690960
		goto f
	}
	if !(uint32(f) < 2147483631) {
		b5 = 0
		b6 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, b6, 16905618)
		a = m.M
		p = b5
		goto f
	}
	l = Fn2589(m, f+17)
	a = m.M
	if l == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19575216
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aF + 1
as:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = f
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f+16))) = uint8(b7)
	y = l
at:
	if x == 0 {
		R = y
		goto n
	}
	if f == 0 {
		R = y
		goto n
	}
	base.MemoryCopy(m, y+16, x, f)
	p = y
	goto f
n:
	p = R
	goto f
ar:
	aG = Fn4493(m)
	a = m.M
	if aG != 0 {
		y = aG
		goto at
	}
	R = 0
	goto n
J:
	S = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
au:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto w
	}
	Fn2323(m, z)
	a = m.M
w:
	b9 = Fn4117(m, l0, S, l1, l2)
	a = m.M
	d = b9
	goto K
L:
	if E == 19573120 {
		goto av
	}
	aK = 19573120
	T = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if T != 0 {
		goto aw
	}
	U = E
ax:
	if U != aK {
		goto ay
	}
	X = 1
x:
	if X == 0 {
		goto az
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Y = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[32]))
	cc = m.G0
	Z = cc - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = b
	A = Fn3324(m, 16818536, b)
	a = m.M
	if A != 0 {
		goto aA
	}
	G = -1
o:
	m.G0 = Z + 16
	if G == 0 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		c = Y
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY == 0 {
		ad = Y
		goto p
	}
	c = Y
	goto a
p:
	Fn2323(m, d)
	a = m.M
	c = ad
	goto a
az:
	ck = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	ac = 0
	cm = *(*int32)(unsafe.Add(a, _consts[4]))
	cn = Fn4454(m, cm, 16818633, b+16)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		c = ac
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		c = ac
		goto a
	}
	ad = ac
	goto p
q:
	X = W
	goto x
aw:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aN < 1 {
		W = aM
		goto q
	}
	V = T + 16
	aO = aN
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if cb == aK {
		goto aD
	}
	aP = aO + -1
	if aP == 0 {
		W = aM
		goto q
	}
	V = V + 4
	aO = aP
	goto aC
aE:
	W = 0
	goto q
ay:
	aL = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if aL != 0 {
		U = aL
		goto ax
	}
	goto aE
aD:
	X = 1
	goto x
aB:
	H = *(*int32)(unsafe.Add(a, uint32(d+20)))
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if -1 < g {
		goto aF
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cf, 16883995)
	a = m.M
	i = ce
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		c = i
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 == 0 {
		ad = i
		goto p
	}
	c = i
	goto a
aA:
	aa = 0
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
	if aQ != 0 {
		goto aG
	}
	aR = cd
aH:
	aS = 0
	F = Fn3700(m, A, aR, 1, aS, aS)
	a = m.M
	if F != 0 {
		goto aI
	}
	q = -1
r:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		G = q
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		G = q
		goto o
	}
	Fn2323(m, A)
	a = m.M
	G = q
	goto o
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		q = aa
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
		q = aa
		goto r
	}
	Fn2323(m, F)
	a = m.M
	q = aa
	goto r
aG:
	aR = aQ
	goto aH
aF:
	if H == 0 {
		goto aJ
	}
	if g == 1 {
		cg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
		i = cg*24 + 19690980
		goto g
	}
aJ:
	if g == 0 {
		i = 19690960
		goto g
	}
	if !(uint32(g) < 2147483631) {
		ch = 0
		ci = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ci, 16905618)
		a = m.M
		i = ch
		goto g
	}
	n = Fn2589(m, g+17)
	a = m.M
	if n == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19575216
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aZ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aZ + 1
aL:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = g
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(n+g+16))) = uint8(cj)
	B = n
aM:
	if H == 0 {
		ab = B
		goto s
	}
	if g == 0 {
		ab = B
		goto s
	}
	base.MemoryCopy(m, B+16, H, g)
	i = B
	goto g
s:
	i = ab
	goto g
aK:
	a0 = Fn4493(m)
	a = m.M
	if a0 != 0 {
		B = a0
		goto aM
	}
	ab = 0
	goto s
}
func Fn3698(m *base.Module, l0 int32) int32 {
	a := m.M
	var co, b, cp, S, aq, v, w, cq, cr, ar, d, as, at, au, cs, av int32
	var aw, ax, ay, az, T, aA, ct, aB, cu, c, cv, cw, aC, aD, cx, cy int32
	var x, aE, cz, cA, cB, aF, k, aG, cC, l, cD, y, z, cE, cF, aH int32
	var f, aI, U, aJ, aK, aL, A, cG, cH, V, aM, aN, aO, aP, aQ, aR int32
	var W, aS, cI, aT, cJ, n, aU, aV, B, cK, cL, cM, aW, aX, aY, cN int32
	var o, cO, C, D, cP, cQ, aZ, g, a0, X, a1, a2, a3, E, cR, cS int32
	var Y, a4, a5, a6, a7, a8, a9, Z, ba, cT, bb, cU, aa, bc, bd, cV int32
	var cW, cX, be, bf, bg, cY, p, cZ, F, G, c0, c1, bh, h, bi, ab int32
	var bj, bk, bl, H, c2, c3, ac, bm, bn, bo, bp, bq, br, ad, bs, c4 int32
	var bt, c5, ae, bu, bv, c6, c7, c8, bw, bx, by, c9, q, da, I, J int32
	var db, dc, bz, i, bA, af, bB, bC, bD, K, dd, de, ag, bE, bF, bG int32
	var bH, bI, bJ, ah, bK, df, bL, dg, ai, bM, bN, bO, dh, di, dj, bP int32
	var bQ, bR, bS, dk, r, dl, L, N, dm, dn, bT, j, bU, aj, bV, bW int32
	var bX, O, do, dp, ak, bY, bZ, b0, b1, b2, b3, al, b4, dq, b5, dr int32
	var P, b6, b7, s, ds, dt, du, dv, b8, b9, dw, dx, Q, R, dy, dz int32
	var ca, e, cb, cc, cd, ce, cf, am, cg, dA, ch, dB, an, dC, ci, cj int32
	var dD, dE, ck, dF, ao, dG, t, dH, cl, cm, ap, cn, u int32
	_, _, _, _ = cL, cW, c7, di
	co = m.G0
	b = co - 160
	m.G0 = b
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	if cp != 0 {
		goto e
	}
	S = 5
	aq = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	if w == aq {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38]))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39]))) = cr + -1
	Fn2386(m, w)
	a = m.M
	d = w
u:
	as = Fn2580(m, S, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = as
	if as != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	cs = Fn4493(m)
	a = m.M
	av = cs
w:
	c = av
x:
	if c == 0 {
		goto c
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[40]))
	aC = 16942191
	aD = Fn9540(m, aC)
	a = m.M
	if -1 < aD {
		goto y
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cy, 16876201)
	a = m.M
	k = cx
z:
	if k == 0 {
		B = cv
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 19674560
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 19709912
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	aG = 5
	cC = m.G0
	l = cC - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + 128
	cD = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	if z == cD {
		goto A
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41]))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))) = cF + -1
	Fn2386(m, z)
	a = m.M
	f = z
B:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	aI = aG
	U = f + 16
	aJ = 0
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aK + 4
	aL = 1
	A = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aJ&aL != 0 {
		V = aL
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+85))))
	V = int32(uint32(cH&64) >> 6)
D:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 1
E:
	*(*int32)(unsafe.Add(a, uint32(U))) = A
	aN = aI + -1
	if aN != 0 {
		aI = aN
		U = U + 4
		aJ = V
		goto C
	}
	if V == 0 {
		n = f
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+3836)))
	aQ = aP + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	W = f + -8
	*(*int32)(unsafe.Add(a, uint32(aR))) = W
	aS = f + -4
	cI = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR | cI&3
	aT = aO + 3824
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ))) = W
	n = f
g:
	m.G0 = l + 16
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		B = n
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		B = n
		goto d
	}
	Fn2323(m, k)
	a = m.M
	B = n
d:
	cK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = B
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[40]))
	aW = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aW {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aW + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 19674560
	aX = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 19713516
	aY = 5
	cN = m.G0
	o = cN - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + 96
	cO = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41])))
	if D == cO {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41]))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[42]))) = cQ + -1
	Fn2386(m, D)
	a = m.M
	g = D
H:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	a0 = aY
	X = g + 16
	a1 = 0
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a2 + 4
	a3 = 1
	E = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a1&a3 != 0 {
		Y = a3
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+85))))
	Y = int32(uint32(cS&64) >> 6)
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = E
	a5 = a0 + -1
	if a5 != 0 {
		a0 = a5
		X = X + 4
		a1 = Y
		goto I
	}
	if Y == 0 {
		aa = g
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[9]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+3836)))
	a8 = a7 + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Z = g + -8
	*(*int32)(unsafe.Add(a, uint32(a9))) = Z
	ba = g + -4
	cT = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 | cT&3
	bb = a6 + 3824
	cU = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cU + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = Z
	aa = g
h:
	m.G0 = o + 16
	bc = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = bd
	if bd != 0 {
		goto i
	}
	Fn2323(m, 19619644)
	a = m.M
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(cV+4))) = aa
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[43]))
	be = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < be {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = be + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 19674560
	bf = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19713516
	bg = 5
	cY = m.G0
	p = cY - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 64
	cZ = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	if G == cZ {
		goto M
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41]))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42]))) = c1 + -1
	Fn2386(m, G)
	a = m.M
	h = G
N:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	bi = bg
	ab = h + 16
	bj = 0
O:
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bk + 4
	bl = 1
	H = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bj&bl != 0 {
		ac = bl
		goto P
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+85))))
	ac = int32(uint32(c3&64) >> 6)
P:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = H
	bn = bi + -1
	if bn != 0 {
		bi = bn
		ab = ab + 4
		bj = ac
		goto O
	}
	if ac == 0 {
		ae = h
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, _consts[9]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+3836)))
	bq = bp + 4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ad = h + -8
	*(*int32)(unsafe.Add(a, uint32(br))) = ad
	bs = h + -4
	c4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br | c4&3
	bt = bo + 3824
	c5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad
	ae = h
j:
	m.G0 = p + 16
	bu = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = bv
	if bv != 0 {
		goto k
	}
	Fn2323(m, 19619644)
	a = m.M
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(c6+8))) = ae
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[44]))
	bw = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < bw {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = bw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 19674560
	bx = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19713516
	by = 5
	c9 = m.G0
	q = c9 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b + 32
	da = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	if J == da {
		goto S
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41]))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42]))) = dc + -1
	Fn2386(m, J)
	a = m.M
	i = J
T:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	bA = by
	af = i + 16
	bB = 0
U:
	bC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bC + 4
	bD = 1
	K = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bB&bD != 0 {
		ag = bD
		goto V
	}
	dd = *(*int32)(unsafe.Add(a, uint32(K+4)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd+85))))
	ag = int32(uint32(de&64) >> 6)
V:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(af))) = K
	bF = bA + -1
	if bF != 0 {
		bA = bF
		af = af + 4
		bB = ag
		goto U
	}
	if ag == 0 {
		ai = i
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+3836)))
	bI = bH + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ah = i + -8
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ah
	bK = i + -4
	df = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ | df&3
	bL = bG + 3824
	dg = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dg + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI))) = ah
	ai = i
l:
	m.G0 = q + 16
	bM = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = bN
	if bN != 0 {
		goto m
	}
	Fn2323(m, 19619644)
	a = m.M
m:
	bO = 12
	dh = *(*int32)(unsafe.Add(a, uint32(c+bO)))
	*(*int32)(unsafe.Add(a, uint32(dh+bO))) = ai
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[45]))
	bP = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < bP {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = bP + 1
X:
	bQ = 16
	*(*int32)(unsafe.Add(a, uint32(b+bQ))) = 19674560
	bR = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(b))) = 19713516
	bS = 5
	dk = m.G0
	r = dk - bQ
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	dl = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	if N == dl {
		goto Y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41]))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42]))) = dn + -1
	Fn2386(m, N)
	a = m.M
	j = N
Z:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	bU = bS
	aj = j + 16
	bV = 0
aa:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bW + 4
	bX = 1
	O = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV&bX != 0 {
		ak = bX
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(O+4)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+85))))
	ak = int32(uint32(dp&64) >> 6)
ab:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(aj))) = O
	bZ = bU + -1
	if bZ != 0 {
		bU = bZ
		aj = aj + 4
		bV = ak
		goto aa
	}
	if ak == 0 {
		P = j
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+3836)))
	b2 = b1 + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	al = j + -8
	*(*int32)(unsafe.Add(a, uint32(b3))) = al
	b4 = j + -4
	dq = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 | dq&3
	b5 = b0 + 3824
	dr = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dr + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = b1
	*(*int32)(unsafe.Add(a, uint32(b2))) = al
	P = j
n:
	m.G0 = r + 16
	b6 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = b7
	if b7 != 0 {
		goto o
	}
	Fn2323(m, 19619644)
	a = m.M
o:
	s = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = P
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if ds == 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if dt == 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if du == 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if dv == 0 {
		goto a
	}
	if P != 0 {
		goto ad
	}
a:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = 0
	u = -1
b:
	m.G0 = b + 160
	return u
e:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if dw != 0 {
		goto p
	}
	dx = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	if R == dx {
		goto ae
	}
	dy = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46]))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[47]))) = dz + -1
	Fn2386(m, R)
	a = m.M
	e = R
af:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[9]))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+3836)))
	ce = cd + 4
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	am = e + -8
	*(*int32)(unsafe.Add(a, uint32(cf))) = am
	cg = e + -4
	dA = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf | dA&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = cb
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = cb
	ch = cc + 3824
	dB = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dB + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = cd
	*(*int32)(unsafe.Add(a, uint32(ce))) = am
	an = e
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = an
	if an != 0 {
		goto p
	}
	u = -1
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = c
	goto e
v:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+3836)))
	ay = ax + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	T = d + -8
	*(*int32)(unsafe.Add(a, uint32(az))) = T
	aA = d + -4
	ct = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | ct&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = S
	*(*int32)(unsafe.Add(a, uint32(d+8))) = S
	aB = aw + 3824
	cu = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cu + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = T
	c = d
	goto x
t:
	ar = Fn4588(m, 19608672)
	a = m.M
	if ar == 0 {
		av = aq
		goto w
	}
	d = ar
	goto u
y:
	x = 0
	aE = Fn3308(m, aC, aD, 1, x, x)
	a = m.M
	if aE == x {
		aF = x
		goto ah
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[9]))
	cB = Fn3312(m, cA, aE, cz)
	a = m.M
	aF = cB
ah:
	k = aF
	goto z
ai:
	n = 0
	goto g
A:
	aH = Fn4590(m, 19637168, aG)
	a = m.M
	if aH != 0 {
		f = aH
		goto B
	}
	goto ai
aj:
	aa = 0
	goto h
G:
	aZ = Fn4590(m, 19637168, aY)
	a = m.M
	if aZ != 0 {
		g = aZ
		goto H
	}
	goto aj
ak:
	ae = 0
	goto j
M:
	bh = Fn4590(m, 19637168, bg)
	a = m.M
	if bh != 0 {
		h = bh
		goto N
	}
	goto ak
al:
	ai = 0
	goto l
S:
	bz = Fn4590(m, 19637168, by)
	a = m.M
	if bz != 0 {
		i = bz
		goto T
	}
	goto al
am:
	P = 0
	goto n
Y:
	bT = Fn4590(m, 19637168, bS)
	a = m.M
	if bT != 0 {
		j = bT
		goto Z
	}
	goto am
p:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if dC != 0 {
		goto q
	}
	ci = 16792123
	cj = Fn9540(m, ci)
	a = m.M
	if -1 < cj {
		goto an
	}
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, dE, 16876201)
	a = m.M
	ao = dD
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = ao
	if ao != 0 {
		goto q
	}
	u = -1
	goto b
ae:
	ca = Fn4588(m, 19611248)
	a = m.M
	if ca != 0 {
		e = ca
		goto af
	}
	Fn1928(m, 19614452)
	a = m.M
	an = 0
	goto ag
q:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	if dG != 0 {
		goto r
	}
	t = Fn3310(m, 16783840)
	a = m.M
	if t != 0 {
		goto ap
	}
	ap = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))) = ap
	if ap != 0 {
		goto r
	}
	u = -1
	goto b
an:
	ck = 0
	dF = Fn3308(m, ci, cj, 1, ck, ck)
	a = m.M
	ao = dF
	goto ao
r:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = cn
	u = cn
	goto b
ap:
	dH = Fn4297(m, t, 0)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto s
	}
	Fn2323(m, t)
	a = m.M
s:
	ap = dH
	goto aq
}
func Fn3820(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, f, p, b6, b7, av, aw, b8, c, C, ax, b9, H, ay, ca, cb int32
	var cc, cd, ce, aa, cf, cg, az, ch, ci, cj, ab, d, ac, s, aA, I int32
	var J, ck, cl, aB, g, aC, aD, aE, cm, aF, aG, aH, aI, aJ, ad, aK int32
	var cn, aL, co, l, aM, K, cp, cq, aN, aO, aP, cr, aQ, aR, aS, L int32
	var N, cs, ct, aT, t, aU, aV, aW, aX, ae, aY, cu, aZ, cv, af, u int32
	var cw, cx, a0, a1, cy, D, cz, cA, a2, a3, cB, ag, h, ah, v, a4 int32
	var O, P, cC, cD, a5, i, a6, a7, a8, cE, a9, ba, bb, bc, bd, ai int32
	var be, cF, bf, cG, n, Q, bg, cH, cI, bh, bi, bj, cJ, bk, bl, bm int32
	var R, S, cK, cL, bn, w, bo, bp, bq, br, aj, bs, cM, bt, cN, ak int32
	var x, cO, cP, bu, bv, cQ, al, y, cR, E, cS, cT, bw, bx, cU, am int32
	var e, an, z, by, T, U, cV, cW, bz, j, bA, bB, bC, cX, bD, bE int32
	var bF, bG, bH, ao, bI, cY, bJ, cZ, o, bK, V, c0, c1, bL, bM, bN int32
	var c2, bO, bP, bQ, W, X, c3, c4, bR, A, bS, bT, bU, bV, ap, bW int32
	var c5, bX, c6, aq, B, c7, c8, bY, bZ, c9, F, da, db, b0, b1, Y int32
	var Z, k, q, r, b2, b3, ar, as, b, G, b4, b5, at int32
	_, _ = cd, ch
	au = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	p = f + 41388
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
	if b6 == 4 {
		goto y
	}
	b7 = Fn5066(m, p, 1589, p)
	a = m.M
	if b7 < 0 {
		at = au
		goto h
	}
y:
	if l0 != 0 {
		goto z
	}
	return 19619644
h:
	return at
z:
	av = 16855291
	aw = 0
	b8 = m.G0
	c = b8 - 112
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(C+788)))
	if uint32(ax) <= uint32(c) {
		aa = aw
		goto m
	}
	if uint32(c) < uint32(ax+-16384) {
		aa = aw
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C+792)))
	if uint32(c) < uint32(b9) {
		goto A
	}
	H = C + 44
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if ay != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	ca = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	cb = base.I32_div_s(ca-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cb
	cc = *(*int32)(unsafe.Add(a, _consts[49]))
	cd = Fn4459(m, C, cc, 16832682, c+16)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ce + -1
B:
	aa = base.B2i32(ay == 0)
m:
	m.G0 = c + 112
	if aa != 0 {
		at = au
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ci + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		k = 0
	}
b:
	return k
A:
	cf = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	cg = base.I32_div_s(cf-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	az = c + 32
	ch = Fn9512(m, az, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 0
	goto h
e:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto d
	}
	Fn2323(m, G)
	a = m.M
	goto d
a:
	G = b
	goto e
i:
	Fn2323(m, as)
	a = m.M
	b = ar
	goto a
f:
	goto d
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b2 {
		G = q
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b3
	if b3 != 0 {
		G = q
		goto e
	}
	Fn2323(m, r)
	a = m.M
	G = q
	goto e
g:
	Fn2323(m, Z)
	a = m.M
	k = Y
	goto b
F:
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	am = 0
	e = Fn2865(m, cU, am, am)
	a = m.M
	if e == am {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if an == 0 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	if -1 < z {
		goto H
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	o = 0
n:
	if o == 0 {
		b = e
		goto a
	}
	if z < 1 {
		B = o
		goto j
	}
	bK = z
	V = 0
I:
	c0 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+V)))
	bL = Fn3825(m, p, c1)
	a = m.M
	if bL != 0 {
		goto J
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		b = e
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		b = e
		goto a
	}
	ar = e
	as = o
	goto i
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	al = 0
	y = Fn2865(m, cQ, al, al)
	a = m.M
	if y == al {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = Fn3825(m, p, cR)
	a = m.M
	if E == 0 {
		b = y
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	cT = Fn2355(m, y, cS, E)
	a = m.M
	if cT == -1 {
		q = y
		r = E
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		k = y
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx == 0 {
		Y = y
		Z = E
		goto g
	}
	k = y
	goto b
D:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	ag = 0
	h = Fn2865(m, cB, ag, ag)
	a = m.M
	if h == ag {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ah == 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(ah)))
	if -1 < v {
		goto L
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	n = 0
o:
	if n == 0 {
		b = h
		goto a
	}
	if v < 1 {
		x = n
		goto k
	}
	Q = 0
	bg = v
M:
	cH = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+Q)))
	bh = Fn3822(m, p, cI)
	a = m.M
	if bh != 0 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		b = h
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj == 0 {
		ar = h
		as = n
		goto i
	}
	b = h
	goto a
C:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	ab = 0
	d = Fn2865(m, cj, ab, ab)
	a = m.M
	if d == ab {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ac == 0 {
		goto O
	}
	s = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < s {
		goto P
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	l = 0
p:
	if l == 0 {
		b = d
		goto a
	}
	if s < 1 {
		u = l
		goto l
	}
	aM = s
	K = 0
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+K)))
	aN = Fn3822(m, p, cq)
	a = m.M
	if aN != 0 {
		goto R
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		b = d
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		b = d
		goto a
	}
	ar = d
	as = l
	goto i
l:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	cx = Fn2355(m, d, cw, u)
	a = m.M
	if cx == -1 {
		q = d
		r = u
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto q
	}
	Fn2323(m, u)
	a = m.M
q:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = Fn3824(m, p, cy, 1590)
	a = m.M
	if D == 0 {
		b = d
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	cA = Fn2355(m, d, cz, D)
	a = m.M
	if cA == -1 {
		q = d
		r = D
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		k = d
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 == 0 {
		Y = d
		Z = D
		goto g
	}
	k = d
	goto b
O:
	aR = 0
	aS = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	if N == aS {
		goto S
	}
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38]))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[39]))) = ct + -1
	Fn2386(m, N)
	a = m.M
	t = N
T:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	ae = t + -8
	*(*int32)(unsafe.Add(a, uint32(aX))) = ae
	aY = t + -4
	cu = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | cu&3
	*(*int32)(unsafe.Add(a, uint32(t+16))) = aR
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aR
	aZ = aU + 3824
	cv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cv + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = ae
	af = t
U:
	if af == 0 {
		b = d
		goto a
	}
	u = af
	goto l
P:
	aA = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	if J == aA {
		goto V
	}
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38]))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39]))) = cl + -1
	Fn2386(m, J)
	a = m.M
	g = J
W:
	if s != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
Y:
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+3836)))
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	ad = g + -8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ad
	aK = g + -4
	cn = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | cn&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = s
	*(*int32)(unsafe.Add(a, uint32(g+8))) = s
	aL = aG + 3824
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = co + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = ad
	l = g
	goto p
r:
	l = aF
	goto p
V:
	aB = Fn4588(m, 19608672)
	a = m.M
	if aB == 0 {
		aF = aA
		goto r
	}
	g = aB
	goto W
X:
	aC = Fn2580(m, s, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aC
	if aC != 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto s
	}
	Fn2323(m, g)
	a = m.M
s:
	cm = Fn4493(m)
	a = m.M
	aF = cm
	goto r
R:
	cr = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(cr+K))) = aN
	aQ = aM + -1
	if aQ != 0 {
		aM = aQ
		K = K + 4
		goto Q
	}
	u = l
	goto l
Z:
	af = aS
	goto U
S:
	aT = Fn4588(m, 19608672)
	a = m.M
	if aT == 0 {
		goto Z
	}
	t = aT
	goto T
k:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	cP = Fn2355(m, h, cO, x)
	a = m.M
	if cP == -1 {
		q = h
		r = x
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		k = h
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv == 0 {
		Y = h
		Z = x
		goto g
	}
	k = h
	goto b
K:
	bl = 0
	bm = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	if S == bm {
		goto aa
	}
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38]))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39]))) = cL + -1
	Fn2386(m, S)
	a = m.M
	w = S
ab:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = 0
	bo = *(*int32)(unsafe.Add(a, _consts[9]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+3836)))
	bq = bp + 4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aj = w + -8
	*(*int32)(unsafe.Add(a, uint32(br))) = aj
	bs = w + -4
	cM = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br | cM&3
	*(*int32)(unsafe.Add(a, uint32(w+16))) = bl
	*(*int32)(unsafe.Add(a, uint32(w+8))) = bl
	bt = bo + 3824
	cN = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cN + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj
	ak = w
ac:
	if ak == 0 {
		b = h
		goto a
	}
	x = ak
	goto k
L:
	a4 = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	if P == a4 {
		goto ad
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38]))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39]))) = cD + -1
	Fn2386(m, P)
	a = m.M
	i = P
ae:
	if v != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
ag:
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3836)))
	bc = bb + 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ai = i + -8
	*(*int32)(unsafe.Add(a, uint32(bd))) = ai
	be = i + -4
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | cF&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = v
	*(*int32)(unsafe.Add(a, uint32(i+8))) = v
	bf = ba + 3824
	cG = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cG + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc))) = ai
	n = i
	goto o
t:
	n = a9
	goto o
ad:
	a5 = Fn4588(m, 19608672)
	a = m.M
	if a5 == 0 {
		a9 = a4
		goto t
	}
	i = a5
	goto ae
af:
	a6 = Fn2580(m, v, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = a6
	if a6 != 0 {
		goto ag
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto u
	}
	Fn2323(m, i)
	a = m.M
u:
	cE = Fn4493(m)
	a = m.M
	a9 = cE
	goto t
N:
	cJ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(cJ+Q))) = bh
	bk = bg + -1
	if bk != 0 {
		Q = Q + 4
		bg = bk
		goto M
	}
	x = n
	goto k
ah:
	ak = bm
	goto ac
aa:
	bn = Fn4588(m, 19608672)
	a = m.M
	if bn == 0 {
		goto ah
	}
	w = bn
	goto ab
j:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	c8 = Fn2355(m, e, c7, B)
	a = m.M
	if c8 == -1 {
		q = e
		r = B
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ
	if bZ != 0 {
		goto v
	}
	Fn2323(m, B)
	a = m.M
v:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = Fn3825(m, p, c9)
	a = m.M
	if F == 0 {
		b = e
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	db = Fn2355(m, e, da, F)
	a = m.M
	if db == -1 {
		q = e
		r = F
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		k = e
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		k = e
		goto b
	}
	Y = e
	Z = F
	goto g
G:
	bP = 0
	bQ = 0
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[38])))
	if X == bQ {
		goto ai
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[38]))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39]))) = c4 + -1
	Fn2386(m, X)
	a = m.M
	A = X
aj:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = 0
	bS = *(*int32)(unsafe.Add(a, _consts[9]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+3836)))
	bU = bT + 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ap = A + -8
	*(*int32)(unsafe.Add(a, uint32(bV))) = ap
	bW = A + -4
	c5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV | c5&3
	*(*int32)(unsafe.Add(a, uint32(A+16))) = bP
	*(*int32)(unsafe.Add(a, uint32(A+8))) = bP
	bX = bS + 3824
	c6 = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT
	*(*int32)(unsafe.Add(a, uint32(bU))) = ap
	aq = A
ak:
	if aq == 0 {
		b = e
		goto a
	}
	B = aq
	goto j
H:
	by = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	if U == by {
		goto al
	}
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39]))) = cW + -1
	Fn2386(m, U)
	a = m.M
	j = U
am:
	if z != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
ao:
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+3836)))
	bG = bF + 4
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ao = j + -8
	*(*int32)(unsafe.Add(a, uint32(bH))) = ao
	bI = j + -4
	cY = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH | cY&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = z
	*(*int32)(unsafe.Add(a, uint32(j+8))) = z
	bJ = bE + 3824
	cZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bF
	*(*int32)(unsafe.Add(a, uint32(bG))) = ao
	o = j
	goto n
w:
	o = bD
	goto n
al:
	bz = Fn4588(m, 19608672)
	a = m.M
	if bz == 0 {
		bD = by
		goto w
	}
	j = bz
	goto am
an:
	bA = Fn2580(m, z, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bA
	if bA != 0 {
		goto ao
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto x
	}
	Fn2323(m, j)
	a = m.M
x:
	cX = Fn4493(m)
	a = m.M
	bD = cX
	goto w
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(c2+V))) = bL
	bO = bK + -1
	if bO != 0 {
		bK = bO
		V = V + 4
		goto I
	}
	B = o
	goto j
ap:
	aq = bQ
	goto ak
ai:
	bR = Fn4588(m, 19608672)
	a = m.M
	if bR == 0 {
		goto ap
	}
	A = bR
	goto aj
}
func Fn3850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, at, c, o, J, au, x, K, av, aw, ax, ay, az, E, aA int32
	var aB, L, aC, aD, y, aE, f, N, i, O, aF, aG, P, Q, aH, p int32
	var aI, aJ, R, S, aK, q, aL, aM, T, U, z, aN, g, V, j, W int32
	var aO, aP, X, Y, aQ, r, aR, aS, Z, aa, A, aT, h, ab, k, ac int32
	var aU, aV, ad, ae, aW, s, aX, aY, af, ag, F, G, b, aZ, t, a0 int32
	var a1, ah, ai, a2, u, a3, a4, aj, ak, a5, v, a6, a7, al, am, a8 int32
	var w, a9, ba, an, ao, l, B, d, e, ap, aq, n, C, ar, as, D int32
	_, _ = ay, aC
	if l1 == 0 {
		return 19619644
	}
	H = 16855291
	I = 0
	at = m.G0
	c = at - 112
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(o+788)))
	if uint32(J) <= uint32(c) {
		E = I
		goto h
	}
	if uint32(c) < uint32(J+-16384) {
		E = I
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if uint32(c) < uint32(au) {
		goto q
	}
	x = o + 44
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	av = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	aw = base.I32_div_s(av-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[49]))
	ay = Fn4459(m, o, ax, 16832682, c+16)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = az + -1
r:
	E = base.B2i32(K == 0)
h:
	m.G0 = c + 112
	if E != 0 {
		return 0
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aD + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
		b = 0
	}
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	t = Fn1784(m, aZ)
	a = m.M
	if t == 0 {
		l = b
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	a1 = Fn2355(m, b, a0, t)
	a = m.M
	if a1 < 0 {
		d = b
		e = t
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto i
	}
	Fn2323(m, t)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	u = Fn1784(m, a2)
	a = m.M
	if u == 0 {
		l = b
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	a4 = Fn2355(m, b, a3, u)
	a = m.M
	if a4 < 0 {
		d = b
		e = u
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
		goto j
	}
	Fn2323(m, u)
	a = m.M
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	v = Fn1784(m, a5)
	a = m.M
	if v == 0 {
		l = b
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	a7 = Fn2355(m, b, a6, v)
	a = m.M
	if a7 < 0 {
		d = b
		e = v
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto k
	}
	Fn2323(m, v)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	w = Fn1784(m, a8)
	a = m.M
	if w == 0 {
		l = b
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	ba = Fn2355(m, b, a9, w)
	a = m.M
	if ba < 0 {
		d = b
		e = w
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto l
	}
	Fn2323(m, w)
	a = m.M
l:
	D = b
f:
	return D
q:
	aA = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	aB = base.I32_div_s(aA-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	L = c + 32
	aC = Fn9512(m, L, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = 0
	if n == C {
		D = C
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		D = C
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		D = C
		goto f
	}
	Fn2323(m, n)
	a = m.M
	return 0
a:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		n = d
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		n = d
		goto d
	}
	Fn2323(m, e)
	a = m.M
	n = d
	goto d
e:
	n = B
	goto d
b:
	B = l
	goto e
g:
	Fn2323(m, G)
	a = m.M
	b = F
	goto c
u:
	A = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	h = Fn2865(m, aT, A, A)
	a = m.M
	if h == A {
		B = A
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ab != 0 {
		goto v
	}
	k = 19619644
w:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
x:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	aV = Fn2355(m, h, aU, k)
	a = m.M
	if aV == -1 {
		d = h
		e = k
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto m
	}
	Fn2323(m, k)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	s = Fn3825(m, l0, aW)
	a = m.M
	if s == 0 {
		l = h
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+692)))
	aY = Fn2355(m, h, aX, s)
	a = m.M
	if aY == -1 {
		d = h
		e = s
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		b = h
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		b = h
		goto c
	}
	F = h
	G = s
	goto g
t:
	z = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0+428)))
	g = Fn2865(m, aN, z, z)
	a = m.M
	if g == z {
		B = z
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if V != 0 {
		goto y
	}
	j = 19619644
z:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	aP = Fn2355(m, g, aO, j)
	a = m.M
	if aP == -1 {
		d = g
		e = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto n
	}
	Fn2323(m, j)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = Fn3825(m, l0, aQ)
	a = m.M
	if r == 0 {
		l = g
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+692)))
	aS = Fn2355(m, g, aR, r)
	a = m.M
	if aS == -1 {
		d = g
		e = r
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		b = g
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa == 0 {
		F = g
		G = r
		goto g
	}
	b = g
	goto c
s:
	y = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	f = Fn2865(m, aE, y, y)
	a = m.M
	if f == y {
		B = y
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N != 0 {
		goto B
	}
	i = 19619644
C:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	aG = Fn2355(m, f, aF, i)
	a = m.M
	if aG == -1 {
		d = f
		e = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto o
	}
	Fn2323(m, i)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	p = Fn3825(m, l0, aH)
	a = m.M
	if p == 0 {
		l = f
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+644)))
	aJ = Fn2355(m, f, aI, p)
	a = m.M
	if aJ == -1 {
		d = f
		e = p
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto p
	}
	Fn2323(m, p)
	a = m.M
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	q = Fn3825(m, l0, aK)
	a = m.M
	if q == 0 {
		l = f
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+692)))
	aM = Fn2355(m, f, aL, q)
	a = m.M
	if aM == -1 {
		d = f
		e = q
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		b = f
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U == 0 {
		F = f
		G = q
		goto g
	}
	b = f
	goto c
B:
	i = N
	goto C
y:
	j = V
	goto z
v:
	k = ab
	goto w
}
func Fn3892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Q = Fn816(m, h, P<<1)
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
	Fn2323(m, B)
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
func Fn3893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var am, i, d, an, j, k, h, l, n, b, o, p, q, r, ao, ap int32
	var s, t, u, aq, ar, v, w, x, y, as, at, z, A, B, C, au int32
	var av, D, E, e, F, G, aw, ax, H, ay, az, I, J, aA, aB, K int32
	var L, N, aC, aD, O, P, aE, aF, c, f, Q, R, aG, aH, S, aI int32
	var aJ, T, U, aK, aL, V, W, X, aM, aN, Y, Z, aO, aP, g, aa int32
	var ab, aQ, aR, ac, aS, aT, ad, ae, aU, aV, af, ag, ah, aW, aX, ai int32
	var aj, aY, aZ, ak, al, a0, a1 int32
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = 8
	d = l0 + i
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(an+i)))
	if am+20 < j {
		goto c
	}
	k = Fn816(m, d, j<<1)
	a = m.M
	if -1 < k {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
a:
	if !(0 <= k) {
		return -1
	}
c:
	b = l2 - l1
	o = 0
	if o < l5 {
		goto d
	}
	p = 2147483647
e:
	if l1 < 16777216 {
		goto f
	}
	q = l0 + 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = int32(uint32(l1)>>24) | 192
	*(*uint8)(unsafe.Add(a, uint32(r+ao+16))) = uint8(ap)
	s = o
g:
	t = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = s | int32(uint32(l1)>>18)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(u+aq+16))) = uint8(ar)
	v = 0
h:
	w = 12
	x = l0 + w
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = v | int32(uint32(l1)>>(uint(w)%32))&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(y+as+16))) = uint8(at)
	A = 0
i:
	B = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = A | int32(uint32(l1)>>6)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(C+au+16))) = uint8(av)
	D = 0
j:
	E = 1
	e = l0 + 12
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + E
	G = l0 + 8
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	ax = D | l1&63
	*(*uint8)(unsafe.Add(a, uint32(F+aw+16))) = uint8(ax)
	if b < 16777216 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = int32(uint32(b)>>24) | 64
	*(*uint8)(unsafe.Add(a, uint32(H+ay+16))) = uint8(az)
l:
	I = l0 + 12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = int32(uint32(b)>>18)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(J+aA+16))) = uint8(aB)
m:
	K = 12
	L = l0 + K
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = int32(uint32(b)>>(uint(K)%32))&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(N+aC+16))) = uint8(aD)
n:
	O = l0 + 12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aF = int32(uint32(b)>>6)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(P+aE+16))) = uint8(aF)
o:
	c = (p+l4)<<(uint(E)%32) | l5
	f = l0 + 12
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	R = l0 + 8
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = b & 63
	*(*uint8)(unsafe.Add(a, uint32(Q+aG+16))) = uint8(aH)
	if l3 < 16777216 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	aJ = int32(uint32(l3)>>24) | 64
	*(*uint8)(unsafe.Add(a, uint32(S+aI+16))) = uint8(aJ)
q:
	T = l0 + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = int32(uint32(l3)>>18)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(U+aK+16))) = uint8(aL)
r:
	V = 12
	W = l0 + V
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = int32(uint32(l3)>>(uint(V)%32))&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(X+aM+16))) = uint8(aN)
s:
	Y = l0 + 12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = int32(uint32(l3)>>6)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(Z+aO+16))) = uint8(aP)
t:
	g = l0 + 12
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
	ab = l0 + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	aR = l3 & 63
	*(*uint8)(unsafe.Add(a, uint32(aa+aQ+16))) = uint8(aR)
	if c < 16777216 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	aT = int32(uint32(c)>>24) | 64
	*(*uint8)(unsafe.Add(a, uint32(ac+aS+16))) = uint8(aT)
b:
	ad = l0 + 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = int32(uint32(c)>>18)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(ae+aU+16))) = uint8(aV)
v:
	af = 12
	ag = l0 + af
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = int32(uint32(c)>>(uint(af)%32))&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(ah+aW+16))) = uint8(aX)
w:
	ai = l0 + 12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = int32(uint32(c)>>6)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(aj+aY+16))) = uint8(aZ)
x:
	ak = l0 + 12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = c & 63
	*(*uint8)(unsafe.Add(a, uint32(al+a0+16))) = uint8(a1)
	return 0
d:
	p = 2147483646
	goto e
y:
	z = 128
	if l1 < 64 {
		D = z
		goto j
	}
	A = z
	goto i
z:
	if l1 < 4096 {
		goto y
	}
	v = 128
	goto h
f:
	if l1 < 262144 {
		goto z
	}
	s = 128
	goto g
A:
	if b < 64 {
		goto o
	}
	goto n
B:
	if b < 4096 {
		goto A
	}
	goto m
k:
	if b < 262144 {
		goto B
	}
	goto l
C:
	if l3 < 64 {
		goto t
	}
	goto s
D:
	if l3 < 4096 {
		goto C
	}
	goto r
p:
	if l3 < 262144 {
		goto D
	}
	goto q
E:
	if c < 64 {
		goto x
	}
	goto w
F:
	if c < 4096 {
		goto E
	}
	goto v
u:
	if c < 262144 {
		goto F
	}
	goto b
	goto b
}
func Fn4622(m *base.Module, l0 int32) int32 {
	a := m.M
	var ba, b, Q, ai, aj, ak, n, t, bb, R, S, al, bc, bd, am, an int32
	var c, l, o, ao, ap, be, T, aq, ar, as, bf, U, at, u, v, au int32
	var j, w, x, V, W, bg, bh, bi, X, av, aw, ax, bj, ay, bk, Y int32
	var p, q, az, bl, bm, aA, aB, bn, bo, bp, aC, aD, aE, bq, Z, y int32
	var z, aa, aF, br, ab, bs, bt, A, B, C, D, ac, aG, aH, ad, aI int32
	var bu, bv, aJ, h, bw, E, bx, by, bz, bA, i, bB, aK, bC, F, bD int32
	var ae, d, f, bE, bF, G, H, bG, bH, aL, aM, af, r, aN, aO, aP int32
	var aQ, aR, ag, aS, bI, aT, bJ, g, aU, I, aV, aW, bK, bL, aX, bM int32
	var ah, aY, aZ, bN, a0, bO, bP, bQ, a1, J, bR, k, bS, a2, bT, K int32
	var bU, bV, L, bW, a3, a4, a5, a6, a7, bX, N, s, bY, a8, O, bZ int32
	var P, a9, e int32
	_, _, _, _, _, _ = bm, bp, bt, bX, bY, bZ
	ba = m.G0
	b = ba - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ai != 0 {
		goto q
	}
	aj = 0
	c = aj
	l = aj
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	ao = 58
	ap = Fn9533(m, o, ao)
	a = m.M
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if be == ao {
		goto s
	}
	T = 0
t:
	if T == 0 {
		goto u
	}
	u = T + 1
	v = 0
v:
	if c < 1 {
		Z = o
		y = c
		z = c
		goto f
	}
	au = 2147483647
	j = 0
	w = au
	x = au
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if W == 36 {
		goto x
	}
	if W != 124 {
		Y = W
		p = w
		q = x
		goto c
	}
	if x == 2147483647 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bg, 17013453)
	a = m.M
	e = -1
a:
	m.G0 = b + 48
	return e
q:
	ak = ai
	n = 1
	t = Q + 4
z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bb == 0 {
		goto A
	}
	R = n
	S = t
B:
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if al == 0 {
		c = R
		l = n + -1
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bc != 0 {
		R = R + 1
		S = S + 4
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bd, 16898256)
	a = m.M
	e = -1
	goto a
C:
	an = n + 0
	c = an
	l = an
	goto e
A:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am != 0 {
		ak = am
		n = n + 1
		t = t + 4
		goto z
	}
	goto C
b:
	ac = 0
	aG = l0 + 36
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		a5 = ac
		a6 = aH
		goto g
	}
	ad = 0
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	if aI != 0 {
		goto D
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if aa == 0 {
		A = u
		B = v
		C = y
		D = z
		goto b
	}
	if aa == 124 {
		A = u
		B = v
		C = y
		D = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	bt = Fn4454(m, bs, 17021512, b)
	a = m.M
	e = -1
	goto a
r:
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = 0
	A = br
	B = ab
	C = ab
	D = ab
	goto b
u:
	aq = 0
	ar = 59
	as = Fn9533(m, o, ar)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bf == ar {
		goto E
	}
	U = aq
F:
	if U != 0 {
		goto G
	}
	at = 0
H:
	u = aq
	v = at
	goto v
s:
	T = ap
	goto t
E:
	U = as
	goto F
G:
	at = U + 1
	goto H
f:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aF = aa + -36
	if 23 < uint32(aF) {
		goto h
	}
	if int32(1)<<(uint(aF)%32)&12582913 == 0 {
		goto h
	}
	A = u
	B = v
	C = y
	D = z
	goto b
I:
	if q < c {
		goto J
	}
	aD = c
K:
	if p < c {
		goto L
	}
	aE = c
M:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = bq
	y = aD
	z = aE
	goto f
c:
	az = Y & 255
	if uint32(az+-58) < 2 {
		goto N
	}
	if az != 0 {
		goto O
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	bm = Fn4454(m, bl, 17015822, b+32)
	a = m.M
	e = -1
	goto a
i:
	if l <= j {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bj, 17031058)
	a = m.M
	e = -1
	goto a
Q:
	X = V + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	av = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if av != 36 {
		Y = av
		p = 2147483647
		q = j
		goto c
	}
	aw = X
	ax = j
	goto i
x:
	if w == 2147483647 {
		aw = V
		ax = x
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bi, 17013495)
	a = m.M
	e = -1
	goto a
y:
	if w == 2147483647 {
		goto Q
	}
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bh, 17003226)
	a = m.M
	e = -1
	goto a
P:
	ay = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	Y = bk
	p = j
	q = ax
	goto c
O:
	aA = 0
	aB = Fn4611(m, b+44, aA)
	a = m.M
	if aB != aA {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
		bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
		bo = *(*int32)(unsafe.Add(a, _consts[5]))
		bp = Fn4454(m, bo, 17027445, b+16)
		a = m.M
		e = -1
		goto a
	}
	aC = j + 1
	if c != aC {
		j = aC
		w = p
		x = q
		goto w
	}
	goto I
J:
	aD = q
	goto K
L:
	aE = p
	goto M
g:
	*(*int32)(unsafe.Add(a, uint32(aG))) = a6
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = C
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = B
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = a5
	a7 = l0 + 40
	bX = 5576
	N = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(a7))) = N
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	bY = base.B2i32(s == N)
	if s == N {
		goto R
	}
	a8 = s
S:
	*(*int32)(unsafe.Add(a, _consts[58])) = a8
	if s == N {
		e = ac
		goto a
	}
	O = s
T:
	*(*int32)(unsafe.Add(a, uint32(a7))) = O
	bZ = 5576
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	if P == O {
		goto U
	}
	a9 = P
V:
	*(*int32)(unsafe.Add(a, _consts[58])) = a9
	if P != O {
		O = P
		goto T
	}
	e = ac
	goto a
j:
	f = c - l
	if f != 0 {
		goto W
	}
	g = 19731580
d:
	if g == 0 {
		J = ad
		goto k
	}
	if f < 1 {
		goto l
	}
	aU = f
	I = 0
X:
	aV = *(*int32)(unsafe.Add(a, uint32(Q+l<<2+I)))
	aW = Fn9540(m, aV)
	a = m.M
	if -1 < aW {
		goto Y
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bL, 16876201)
	a = m.M
	ah = bK
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	if ah != 0 {
		goto aa
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto m
	}
	Fn2323(m, g)
	a = m.M
m:
	J = 0
k:
	if d == 0 {
		goto ab
	}
	Fn5277(m, d)
	a = m.M
	bR = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == bR {
		goto ac
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if bS == 0 {
		goto ad
	}
	Fn4341(m, k)
	a = m.M
ad:
	a2 = k + 16
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT & -17
	K = 0
	*(*int32)(unsafe.Add(a, uint32(k+32))) = K
	*(*int32)(unsafe.Add(a, _consts[9])) = K
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	bU = *(*int32)(unsafe.Add(a, uint32(k+8)))
	Fn4654(m, bU, k, K)
	a = m.M
ac:
	if ae == 0 {
		goto ae
	}
	Fn5299(m, ae)
	a = m.M
ae:
	bV = m.G0
	L = bV - 16
	m.G0 = L
	if d == 0 {
		goto af
	}
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	if d == bW {
		goto ag
	}
	a3 = 0
	Fn5280(m, d, a3, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if d != a4+114856 {
		goto ah
	}
	base.MemoryCopy(m, d, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(a4+3700))) = d
ai:
	m.G0 = L + 16
ab:
	if J != 0 {
		a5 = 1
		a6 = J
		goto g
	}
	e = -1
	goto a
D:
	bu = *(*int32)(unsafe.Add(a, _consts[59]))
	if aI == bu {
		ae = ad
		d = ad
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, _consts[59]))
	aJ = 0
	h = Fn5298(m, bv, aJ)
	a = m.M
	if h == aJ {
		goto n
	}
	bw = Fn5698(m)
	a = m.M
	E = h + 16
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bx | 2
	*(*int32)(unsafe.Add(a, uint32(h+108))) = bw
	by = *(*int32)(unsafe.Add(a, _consts[60]))
	if by != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = h
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bz | 8
n:
	if h == 0 {
		e = -1
		goto a
	}
	bA = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == bA {
		goto aj
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i+120)))
	if bB == 0 {
		goto ak
	}
	Fn4341(m, i)
	a = m.M
ak:
	aK = i + 16
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bC & -17
	F = 0
	*(*int32)(unsafe.Add(a, uint32(i+32))) = F
	*(*int32)(unsafe.Add(a, _consts[9])) = F
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	bD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Fn4654(m, bD, i, F)
	a = m.M
aj:
	if h == 0 {
		goto al
	}
	Fn5299(m, h)
	a = m.M
al:
	ae = i
	d = h
	goto j
W:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		g = 0
		goto d
	}
	if 20 < uint32(f) {
		goto am
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bF + f<<3
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	if H == bE {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17]))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18]))) = bH + -1
	Fn2386(m, H)
	a = m.M
	af = H
an:
	*(*int32)(unsafe.Add(a, uint32(af+12))) = -1
	r = af
ao:
	aN = f << 2
	if aN == 0 {
		goto ap
	}
	base.MemoryFill(m, r+16, int32(0), aN)
ap:
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+3836)))
	aQ = aP + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ag = r + -8
	*(*int32)(unsafe.Add(a, uint32(aR))) = ag
	aS = r + -4
	bI = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR | bI&3
	aT = aO + 3824
	bJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ag
	g = r
	goto d
p:
	g = 0
	goto d
aq:
	aM = Fn4493(m)
	a = m.M
	if aM != 0 {
		r = aM
		goto ao
	}
	goto p
o:
	aL = Fn4590(m, 19637168, f)
	a = m.M
	if aL != 0 {
		af = aL
		goto an
	}
	goto p
am:
	if 536870907 < uint32(f) {
		goto aq
	}
	goto o
l:
	J = g
	goto k
Y:
	aX = 0
	bM = Fn3308(m, aV, aW, 1, aX, aX)
	a = m.M
	ah = bM
	goto Z
aa:
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	a0 = b + 44
	bO = *(*int32)(unsafe.Add(a, uint32(a0)))
	bP = Fn3312(m, bN, bO, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(g+I+16))) = bQ
	a1 = aU + -1
	if a1 != 0 {
		aU = a1
		I = I + 4
		goto X
	}
	goto l
ag:
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	Fn5249(m, 16890179, 16788511, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn5245(m, 16890179, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2578(m, d)
	a = m.M
	goto ai
R:
	a8 = l0
	goto S
U:
	a9 = l0
	goto V
}
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, cI, b, cJ, aE, cK, ah, e, aF, aG, aH, ai, aI, aj, aJ, aK int32
	var cL, aL, aM, aN, aO, i, aP, x, K, cM, ak, cN, cO, aQ, y, L int32
	var cP, aR, aS, aT, aU, aV, r, aW, aX, cQ, aY, aZ, a0, cR, a1, cS int32
	var N, d, l, O, cT, al, cU, cV, a2, z, P, cW, a3, a4, a5, a6 int32
	var a7, s, a8, a9, cX, ba, bb, bc, cY, bd, cZ, Q, c, be, bf, c0 int32
	var am, an, c1, n, ao, c2, c3, c4, bg, bh, t, c5, bi, bj, c6, bk int32
	var c7, bl, bm, c8, bn, bo, bp, c9, A, bq, br, bs, R, S, T, bt int32
	var ap, da, db, dc, aq, dd, f, de, df, B, bu, bv, bw, bx, by, dg int32
	var bz, dh, di, bA, bB, U, ar, V, dj, bC, dk, bD, bE, bF, bG, dl int32
	var C, bH, dm, as, at, bI, bJ, D, W, E, au, X, bK, bL, bM, bN int32
	var bO, dn, do, bP, dp, bQ, dq, bR, dr, bS, Y, bT, bU, bV, ds, g int32
	var dt, du, F, bW, bX, bY, bZ, b0, dv, b1, dw, dx, b2, b3, Z, av int32
	var aa, dy, b4, dz, b5, b6, b7, b8, dA, G, b9, dB, aw, ax, ca, cb int32
	var H, j, u, ay, ab, cc, cd, ce, dC, cf, az, dD, dE, dF, cg, ch int32
	var dG, ac, dH, o, dI, dJ, ci, dK, cj, ck, dL, k, dM, dN, aA, cl int32
	var cm, p, cn, co, v, dO, aB, dP, dQ, dR, cp, cq, dS, aC, dT, I int32
	var aD, dU, dV, dW, dX, dY, cr, cs, w, dZ, ct, cu, d0, cv, d1, cw int32
	var cx, d2, cy, cz, cA, d3, J, h, ad, cB, cC, cD, q, cE, cF, ae int32
	var cG, cH, af int32
	_, _, _, _, _ = c8, dg, dv, dK, d2
	ag = 0
	cI = m.G0
	b = cI - 16
	m.G0 = b
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(cJ+3892)))
	if aE == ag {
		af = ag
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if cK == 0 {
		af = ag
		goto k
	}
	ah = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e < e {
		ai = e
		goto D
	}
	if e <= -1 {
		goto Q
	}
	ai = e
D:
	aI = ai - ah
	if 1 <= aI {
		goto R
	}
	i = -1
S:
	if -1 < i {
		goto T
	}
	if i == -2 {
		goto U
	}
	aP = 0
V:
	af = aP
k:
	m.G0 = b + 16
	return af
T:
	x = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i < K {
		goto W
	}
	cM = Fn3457(m, l1)
	a = m.M
	d = cM
a:
	l = i + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l != 0 {
		goto E
	}
	if e < O {
		goto E
	}
	cT = Fn3457(m, l1)
	a = m.M
	c = cT
b:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	if d == be {
		goto F
	}
	if c == 0 {
		goto F
	}
	bf = 8
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	am = *(*int32)(unsafe.Add(a, uint32(c0+3892)))
	an = b + bf
	c1 = m.G0
	n = c1 - 16
	m.G0 = n
	ao = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if ao == 19614240 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao+84)))
	if c2&536870912 != 0 {
		goto l
	}
	c3 = Fn2866(m, ao, 19614240)
	a = m.M
	if c3 != 0 {
		goto l
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	T = -1
G:
	m.G0 = n + 16
	if T < 1 {
		h = T
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if ap == 19614240 {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap+84)))
	if da&536870912 != 0 {
		goto m
	}
	db = Fn2866(m, ap, 19614240)
	a = m.M
	if db != 0 {
		goto m
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	aq = -1
X:
	if aq < 1 {
		h = aq
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(dd+3848)))
	if f != 0 {
		goto Y
	}
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[61]))
	B = Fn3310(m, 16820272)
	a = m.M
	if B == de {
		goto n
	}
	Fn4458(m, l0, df, B)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto n
	}
	Fn2323(m, B)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
Z:
	V = 0
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*int32)(unsafe.Add(a, uint32(dj+88)))
	if bC == V {
		bD = V
		goto aa
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	bD = dk
aa:
	if bD != 0 {
		goto ab
	}
	bE = V
ac:
	W = bE
	E = V
	au = 1
H:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bL
	if bL != 0 {
		goto o
	}
	Fn2323(m, X)
	a = m.M
o:
	if au != 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bM {
		goto p
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bN
	if bN != 0 {
		goto p
	}
	Fn2323(m, E)
	a = m.M
p:
	if W == 0 {
		goto ad
	}
	bO = 0
	dn = *(*int32)(unsafe.Add(a, _consts[62]))
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*int32)(unsafe.Add(a, uint32(do+88)))
	if bP == bO {
		bQ = bO
		goto ae
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = dp
ae:
	dq = Fn4470(m, bQ, dn)
	a = m.M
	if dq == 0 {
		bV = W
		goto af
	}
	bR = 0
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = dr + 88
	Y = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	if Y == bR {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bU
	if bU != 0 {
		goto q
	}
	Fn2323(m, Y)
	a = m.M
q:
	bV = 1
af:
	h = bV >> 31
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad == 0 {
		q = h
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		q = h
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		q = h
		goto e
	}
	Fn2323(m, ad)
	a = m.M
	q = h
e:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		ae = q
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		ae = q
		goto r
	}
	Fn2323(m, d)
	a = m.M
	ae = q
r:
	if c == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto s
	}
	Fn2323(m, c)
	a = m.M
s:
	af = ae >> 31
	goto k
Q:
	aF = e + e
	aG = 0
	if aG < aF {
		goto ag
	}
	aH = aG
ah:
	ai = aH
	goto D
ag:
	aH = aF
	goto ah
R:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aJ = int32(uint32(aj)>>2) & 7
	if aj&32 == 0 {
		goto ai
	}
	if aj&64 != 0 {
		goto aj
	}
	aK = 28
ak:
	aL = l1 + aK
al:
	aM = -1
	aN = Fn3378(m, aL+aJ*ah, aJ, aI, 46, -1)
	a = m.M
	if aN == aM {
		goto am
	}
	aO = aN + ah
an:
	i = aO
	goto S
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aL = cL
	goto al
aj:
	aK = 20
	goto ak
am:
	aO = aM
	goto an
U:
	aP = -1
	goto V
W:
	if i < K {
		goto ao
	}
	ak = K
ap:
	if !(-1 < ak) {
		cN = 0
		cO = *(*int32)(unsafe.Add(a, _consts[63]))
		Fn4467(m, cO, 16906276)
		a = m.M
		d = cN
		goto a
	}
	aQ = 19697544
	if i < x {
		N = aQ
		goto f
	}
	if K <= x {
		N = aQ
		goto f
	}
	y = ak - x
	L = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if L&64 == 0 {
		goto aq
	}
	if L&32 == 0 {
		goto ar
	}
	aR = l1 + 20
as:
	aS = aR + x
	if y != 1 {
		goto at
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	aU = aT & 255
	if aT < 0 {
		goto au
	}
	aV = aU*24 + 19724404
av:
	d = aV
	goto a
ao:
	ak = i
	goto ap
f:
	d = N
	goto a
aq:
	aZ = l1 + 28
	a0 = int32(uint32(L)>>2) & 7
	if L&32 != 0 {
		a1 = aZ
		goto aw
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = cR
aw:
	cS = Fn3316(m, a0, a1+a0*x, y)
	a = m.M
	N = cS
	goto f
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aR = cP
	goto as
at:
	r = Fn3297(m, y, 127)
	a = m.M
	if r != 0 {
		goto ax
	}
	d = 0
	goto a
au:
	aV = aU<<5 + 19723380
	goto av
ax:
	aW = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if aW&32 == 0 {
		goto ay
	}
	if aW&64 != 0 {
		goto az
	}
	aX = 28
aA:
	aY = r + aX
aB:
	if y == 0 {
		N = r
		goto f
	}
	base.MemoryCopy(m, aY, aS, y)
	d = r
	goto a
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aY = cQ
	goto aB
az:
	aX = 20
	goto aA
E:
	if l < 0 {
		goto aC
	}
	if e < O {
		goto aD
	}
	al = O
aE:
	if -1 < al {
		goto aF
	}
aC:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn4467(m, cV, 16906276)
	a = m.M
	c = cU
	goto b
aF:
	a2 = 19697544
	if e < l {
		Q = a2
		goto g
	}
	if O <= l {
		Q = a2
		goto g
	}
	z = al - l
	P = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if P&64 == 0 {
		goto aG
	}
	if P&32 == 0 {
		goto aH
	}
	a3 = l1 + 20
aI:
	a4 = a3 + l
	if z != 1 {
		goto aJ
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	a6 = a5 & 255
	if a5 < 0 {
		goto aK
	}
	a7 = a6*24 + 19724404
aL:
	c = a7
	goto b
aD:
	al = e
	goto aE
g:
	c = Q
	goto b
aG:
	bb = l1 + 28
	bc = int32(uint32(P)>>2) & 7
	if P&32 != 0 {
		bd = bb
		goto aM
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = cY
aM:
	cZ = Fn3316(m, bc, bd+bc*l, z)
	a = m.M
	Q = cZ
	goto g
aH:
	cW = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a3 = cW
	goto aI
aJ:
	s = Fn3297(m, z, 127)
	a = m.M
	if s != 0 {
		goto aN
	}
	c = 0
	goto b
aK:
	a7 = a6<<5 + 19723380
	goto aL
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if a8&32 == 0 {
		goto aO
	}
	if a8&64 != 0 {
		goto aP
	}
	a9 = 28
aQ:
	ba = s + a9
aR:
	if z == 0 {
		Q = s
		goto g
	}
	base.MemoryCopy(m, ba, a4, z)
	c = s
	goto b
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ba = cX
	goto aR
aP:
	a9 = 20
	goto aQ
F:
	cD = -1
	if d == 0 {
		ae = cD
		goto r
	}
	q = cD
	goto e
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c4 != 19646544 {
		goto aS
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bg != -1 {
		bp = bg
		goto I
	}
aS:
	bh = Fn2347(m, d)
	a = m.M
	if bh != -1 {
		bp = bh
		goto I
	}
	t = Fn4477(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	if c5 == bi {
		goto aT
	}
	Fn4456(m, t)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	T = -1
	goto G
I:
	c9 = Fn1934(m, am, d, bp, n+12)
	a = m.M
	if c9 != -3 {
		goto aU
	}
	R = 0
	S = -1
u:
	*(*int32)(unsafe.Add(a, uint32(an))) = R
	T = S
	goto G
aT:
	bj = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if bj != 19614240 {
		goto aV
	}
	bl = 17017318
	bm = bi
aW:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	c8 = Fn4454(m, bm, bl, n)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto t
	}
	Fn2323(m, t)
	a = m.M
	goto t
aV:
	c6 = Fn2866(m, bj, 19614240)
	a = m.M
	if c6 != 0 {
		goto aX
	}
	bk = 17017359
aY:
	c7 = *(*int32)(unsafe.Add(a, _consts[4]))
	bl = bk
	bm = c7
	goto aW
aX:
	bk = 17017318
	goto aY
aU:
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if A == 0 {
		bq = 0
		R = bq
		S = bq
		goto u
	}
	br = 1
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		R = A
		S = br
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bs + 1
	R = A
	S = br
	goto u
m:
	dc = Fn1989(m, bt, c)
	a = m.M
	aq = dc
	goto X
aZ:
	bF = Fn2340(m, U, 19703684, b+4)
	a = m.M
	if bF < 1 {
		W = bF
		E = U
		au = ar
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = m.G0
	C = dl - 16
	m.G0 = C
	if bG != 0 {
		goto a0
	}
	D = 0
h:
	m.G0 = C + 16
	W = D
	E = U
	au = ar
	goto H
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
a1:
	bx = b + 12
	by = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if by == 19611248 {
		goto a2
	}
	if by != 19614240 {
		goto a3
	}
a2:
	dg = Fn1954(m, f, l1, bx)
	a = m.M
v:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto J
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto J
	}
	Fn2323(m, f)
	a = m.M
J:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if U != 0 {
		goto aZ
	}
	goto Z
a3:
	bz = Fn506(m, f, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz
	if bz != 0 {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, _consts[64]))
	di = Fn4474(m, dh)
	a = m.M
	if di == 0 {
		goto v
	}
	Fn4479(m)
	a = m.M
	goto v
ab:
	bE = -1
	goto ac
a0:
	bH = Fn2340(m, bG, 19705108, C+12)
	a = m.M
	if bH < 1 {
		D = bH
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	as = Fn2345(m, dm)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bI {
		D = as
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bJ
	if bJ != 0 {
		D = as
		goto h
	}
	Fn2323(m, at)
	a = m.M
	D = as
	goto h
ad:
	ds = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(ds+3848)))
	if g != 0 {
		goto a4
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[61]))
	F = Fn3310(m, 16820272)
	a = m.M
	if F == dt {
		goto w
	}
	Fn4458(m, l0, du, F)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto w
	}
	Fn2323(m, F)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
a5:
	aa = 0
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = *(*int32)(unsafe.Add(a, uint32(dy+88)))
	if b4 == aa {
		b5 = aa
		goto a6
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	b5 = dz
a6:
	if b5 != 0 {
		goto a7
	}
	b6 = aa
a8:
	j = aa
	u = b6
	ay = 1
K:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab == 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto x
	}
	Fn2323(m, ab)
	a = m.M
x:
	if j == 0 {
		p = u
		goto d
	}
	if l2 == 0 {
		p = u
		goto d
	}
	if u != 0 {
		p = u
		goto d
	}
	ce = 0
	dC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if dC != 19619052 {
		p = ce
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	if az == 19614240 {
		goto y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(az+84)))
	if dD&536870912 != 0 {
		goto y
	}
	dE = Fn2866(m, az, 19614240)
	a = m.M
	if dE != 0 {
		goto y
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	cg = -1
a9:
	if cg < 1 {
		p = ce
		goto d
	}
	ch = 0
	dG = m.G0
	ac = dG - 16
	m.G0 = ac
	dH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(dH+3848)))
	if o != 0 {
		goto ba
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4466(m, l0, dJ, 16820272)
	a = m.M
	k = dI
bb:
	m.G0 = ac + 16
	if k == 0 {
		aA = ch
		goto L
	}
	if k == 19619644 {
		aA = ch
		goto L
	}
	dM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	dN = Fn1998(m, dM, c, k, 0, 1)
	a = m.M
	aA = dN >> 31
L:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	Fn2323(m, k)
	a = m.M
z:
	p = aA
d:
	if ay != 0 {
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		goto A
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		goto A
	}
	Fn2323(m, j)
	a = m.M
A:
	if 0 <= p {
		goto bc
	}
	h = -1
	goto c
bd:
	b7 = Fn2340(m, Z, 19703684, b+12)
	a = m.M
	if b7 < 1 {
		j = Z
		u = b7
		ay = av
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dA = m.G0
	G = dA - 16
	m.G0 = G
	if b8 != 0 {
		goto be
	}
	H = 0
i:
	m.G0 = G + 16
	j = Z
	u = H
	ay = av
	goto K
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bY + 1
bf:
	bZ = b + 12
	b0 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if b0 == 19611248 {
		goto bg
	}
	if b0 != 19614240 {
		goto bh
	}
bg:
	dv = Fn1954(m, g, d, bZ)
	a = m.M
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto M
	}
	Fn2323(m, g)
	a = m.M
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	if Z != 0 {
		goto bd
	}
	goto a5
bh:
	b1 = Fn506(m, g, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1
	if b1 != 0 {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, _consts[64]))
	dx = Fn4474(m, dw)
	a = m.M
	if dx == 0 {
		goto B
	}
	Fn4479(m)
	a = m.M
	goto B
a7:
	b6 = -1
	goto a8
be:
	b9 = Fn2340(m, b8, 19705108, G+12)
	a = m.M
	if b9 < 1 {
		H = b9
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aw = Fn2345(m, dB)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ca {
		H = aw
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cb
	if cb != 0 {
		H = aw
		goto i
	}
	Fn2323(m, ax)
	a = m.M
	H = aw
	goto i
y:
	dF = Fn1989(m, cf, c)
	a = m.M
	cg = dF
	goto a9
ba:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ci + 1
bi:
	dK = Fn510(m, o, l1, ac+12)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cj {
		goto N
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ck
	if ck != 0 {
		goto N
	}
	Fn2323(m, o)
	a = m.M
N:
	dL = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	k = dL
	goto bb
bc:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto bj
	}
	dO = 19619644
	aB = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if dP&32 != 0 {
		goto bk
	}
	if aB == 19614240 {
		goto bl
	}
	dQ = Fn2866(m, aB, 19614240)
	a = m.M
	if dQ == 0 {
		goto bm
	}
bl:
	dR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, dR, 16789825)
	a = m.M
	aC = -1
O:
	h = aC
	goto c
bj:
	dT = m.G0
	I = dT - 16
	m.G0 = I
	aD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if dU&32 != 0 {
		goto bn
	}
	if aD == 19614240 {
		goto bo
	}
	dV = Fn2866(m, aD, 19614240)
	a = m.M
	if dV == 0 {
		goto bp
	}
bo:
	dW = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, dW, 16855102)
	a = m.M
	J = -1
j:
	m.G0 = I + 16
	h = J
	goto c
bk:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
bq:
	cq = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < cq {
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cq + 1
br:
	dS = Fn1946(m, v, c, dO)
	a = m.M
	aC = dS
	goto O
bm:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aC = -1
	goto O
bn:
	dX = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if dX != 0 {
		goto bs
	}
	J = 0
	goto j
bp:
	Fn4503(m, 16937485, 3288)
	a = m.M
	J = -1
	goto j
bs:
	dY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dY != 19646544 {
		goto bt
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if cr != -1 {
		cA = cr
		goto P
	}
bt:
	cs = Fn2347(m, c)
	a = m.M
	if cs != -1 {
		cA = cs
		goto P
	}
	w = Fn4477(m)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ct = *(*int32)(unsafe.Add(a, _consts[4]))
	if dZ == ct {
		goto bu
	}
	Fn4456(m, w)
	a = m.M
C:
	J = -1
	goto j
P:
	d3 = Fn1978(m, v, c, cA, 0)
	a = m.M
	J = d3
	goto j
bu:
	cu = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cu != 19614240 {
		goto bv
	}
	cw = 17017318
	cx = ct
bw:
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w
	d2 = Fn4454(m, cx, cw, I)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cz
	if cz != 0 {
		goto C
	}
	Fn2323(m, w)
	a = m.M
	goto C
bv:
	d0 = Fn2866(m, cu, 19614240)
	a = m.M
	if d0 != 0 {
		goto bx
	}
	cv = 17017359
by:
	d1 = *(*int32)(unsafe.Add(a, _consts[4]))
	cw = cv
	cx = d1
	goto bw
bx:
	cv = 17017318
	goto by
}
func Fn4925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, b, f, aG, bh, aH, V, bi, bj, j, W, bk, X, k, aI, Y int32
	var Z, aa, l, aJ, n, o, aK, aL, ab, p, ac, ad, ae, q, aM, r int32
	var s, af, t, ag, ah, ai, u, aN, v, w, aj, x, ak, al, am, y int32
	var aO, z, A, an, B, ao, ap, aq, C, aP, D, E, ar, F, as, at int32
	var au, G, aQ, H, I, c, bl, bm, bn, bo, bp, bq, br, bs, bt, J int32
	var bu, bv, bw, g, aR, bx, aS, by, aT, bz, bA, bB, aU, aV, bC, bD int32
	var bE, bF, aW, aX, av, K, aw, ax, ay, L, aY, N, O, aZ, a0, bG int32
	var az, aA, a1, bH, bI, bJ, bK, a2, a3, bL, bM, bN, a4, bO, bP, bQ int32
	var a5, bR, a6, bS, bT, aB, bU, bV, bW, bX, bY, bZ, b0, b1, e, h int32
	var a7, b2, a8, a9, b3, b4, b5, b6, ba, aC, P, aD, aE, aF, Q, bb int32
	var R, S, b7, T, b8, b9, bc, i, ca, bd, be, cb, bf, U, cc, cd int32
	var ce, cf, cg, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = bn, bs, bB, bE, bK, bM, bT, bV, bX, b1, b9, cg
	bg = m.G0
	b = bg - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0
	f = -1
	aG = b + 160
	bh = m.G0
	aH = 16
	V = bh - aH
	m.G0 = V
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aG
	bj = Fn5582(m, bi, 16794857, 16963159, aG)
	a = m.M
	m.G0 = V + aH
	if bj < 0 {
		d = f
		goto a
	}
	j = 17256016
	W = 16783275
u:
	bk = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bk == 0 {
		goto v
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 0 {
		n = X
		o = k
		goto d
	}
	if k != X&255 {
		n = X
		o = k
		goto d
	}
	aI = 1
	Y = l0 + aI
	Z = W + aI
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if l == 0 {
		n = aa
		o = l
		goto d
	}
	aJ = 1
	if l == aa&255 {
		Y = Y + aJ
		Z = Z + aJ
		goto w
	}
	n = aa
	o = l
d:
	if o-n&255 == 0 {
		c = j
		goto b
	}
v:
	aK = j + 36
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		j = aK
		W = aL
		goto u
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		r = ab
		s = p
		goto e
	}
	if p != ab&255 {
		r = ab
		s = p
		goto e
	}
	ac = l0 + 1
	ad = 16837875
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if q == 0 {
		r = ae
		s = q
		goto e
	}
	aM = 1
	if q == ae&255 {
		ac = ac + aM
		ad = ad + aM
		goto x
	}
	r = ae
	s = q
e:
	if s-r&255 != 0 {
		goto y
	}
	c = 17258656
b:
	bl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bl == 2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	bn = Fn4454(m, bm, 16834130, b+128)
	a = m.M
	d = f
a:
	m.G0 = b + 192
	return d
f:
	d = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	cg = Fn4454(m, cf, 16834161, b+16)
	a = m.M
	goto f
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if a7 == 0 {
		goto A
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if b2 != 0 {
		goto B
	}
	a8 = e
C:
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if a9 == 0 {
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	b4 = Fn5577(m, b3, a9, l1)
	a = m.M
	d = b4
	goto a
p:
	bY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bY != 0 {
		goto E
	}
	e = g
	h = 0
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	bX = Fn4454(m, bW, 16954690, b+96)
	a = m.M
	d = f
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	bU = *(*int32)(unsafe.Add(a, _consts[2]))
	bV = Fn4454(m, bU, 16834974, b+144)
	a = m.M
	d = f
	goto a
y:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 0 {
		v = af
		w = t
		goto g
	}
	if t != af&255 {
		v = af
		w = t
		goto g
	}
	ag = l0 + 1
	ah = 16905194
H:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if u == 0 {
		v = ai
		w = u
		goto g
	}
	aN = 1
	if u == ai&255 {
		ag = ag + aN
		ah = ah + aN
		goto H
	}
	v = ai
	w = u
g:
	if w-v&255 == 0 {
		c = 17258692
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if x == 0 {
		z = aj
		A = x
		goto h
	}
	if x != aj&255 {
		z = aj
		A = x
		goto h
	}
	ak = l0 + 1
	al = 16853106
I:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if y == 0 {
		z = am
		A = y
		goto h
	}
	aO = 1
	if y == am&255 {
		ak = ak + aO
		al = al + aO
		goto I
	}
	z = am
	A = y
h:
	if A-z&255 == 0 {
		c = 17258728
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B == 0 {
		D = an
		E = B
		goto i
	}
	if B != an&255 {
		D = an
		E = B
		goto i
	}
	ao = l0 + 1
	ap = 16905177
J:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if C == 0 {
		D = aq
		E = C
		goto i
	}
	aP = 1
	if C == aq&255 {
		ao = ao + aP
		ap = ap + aP
		goto J
	}
	D = aq
	E = C
i:
	if E-D&255 == 0 {
		c = 17258764
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 0 {
		H = ar
		I = F
		goto j
	}
	if F != ar&255 {
		H = ar
		I = F
		goto j
	}
	as = l0 + 1
	at = 16910526
K:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if G == 0 {
		H = au
		I = G
		goto j
	}
	aQ = 1
	if G == au&255 {
		as = as + aQ
		at = at + aQ
		goto K
	}
	H = au
	I = G
j:
	if I-H&255 != 0 {
		goto G
	}
	c = 17258800
	goto b
z:
	bo = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch bo {
	default:
	case 2:
		goto o
	case 4, 5, 6, 7, 8, 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+87))))
	if bq&1 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	bs = Fn4454(m, br, 16954469, b)
	a = m.M
	d = f
	goto a
k:
	e = 0
	h = aB
	goto c
q:
	aB = 1
	goto k
L:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(bF+84)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if K == 0 {
		N = av
		O = K
		goto l
	}
	if K != av&255 {
		N = av
		O = K
		goto l
	}
	aw = aX + 1
	ax = 16810249
Q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if L == 0 {
		N = ay
		O = L
		goto l
	}
	aY = 1
	if L == ay&255 {
		aw = aw + aY
		ax = ax + aY
		goto Q
	}
	N = ay
	O = L
l:
	if O-N&255 == 0 {
		goto R
	}
	if aW&33554432 == 0 {
		goto F
	}
	aZ = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a0 < aZ {
		aB = aZ
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	az = bG
	aA = 0
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	bH = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+87))))
	if bI&16 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	bK = Fn4454(m, bJ, 16954866, b+112)
	a = m.M
	d = f
	goto a
N:
	aU = 1
	aV = 0
	if l1 == 19619644 {
		e = aV
		h = aU
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bC == 19646544 {
		e = aV
		h = aU
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	bE = Fn4454(m, bD, 16954562, b+48)
	a = m.M
	d = f
	goto a
M:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bz == 19646544 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = Fn4454(m, bA, 16954448, b+32)
	a = m.M
	d = f
	goto a
P:
	bt = m.G0
	J = bt - 16
	m.G0 = J
	bu = Fn1789(m, l1, J+12)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bv == 0 {
		g = bu
		goto U
	}
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bw, 16788227)
	a = m.M
	g = -1
U:
	m.G0 = J + 16
	if g != -1 {
		goto V
	}
	aR = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if aS == aR {
		aT = aR
		goto W
	}
	by = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = by
W:
	if aT != 0 {
		d = -1
		goto a
	}
	goto p
V:
	if g <= -1 {
		goto p
	}
	e = g
	h = 0
	goto c
R:
	if aW&536870912 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	bM = Fn4454(m, bL, 16954717, b+64)
	a = m.M
	d = f
	goto a
T:
	a2 = 1
	a3 = aA + a2
	if a0 != a3 {
		az = az + 4
		aA = a3
		goto S
	}
	aB = a2
	goto k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
r:
	bN = Fn1938(m, l1, b+188, b+184, b+180, 0)
	a = m.M
	if bN == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bO = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+87))))
	if bP&16 != 0 {
		goto Y
	}
	a6 = 16954831
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	bT = Fn4454(m, bS, a6, b+80)
	a = m.M
	goto f
aa:
	a6 = 16954906
	goto Z
Y:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a5 = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	if a5 == 19571784 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a5+84)))
	if bR&268435456 != 0 {
		goto r
	}
	goto aa
E:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	b1 = Fn4454(m, b0, 16984589, bZ)
	a = m.M
	goto f
B:
	a8 = base.B2i32(e == 0)
	goto C
D:
	if h != 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if !(b5 < 0) {
		b6 = Fn4926(m, c, e)
		a = m.M
		d = b6
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if P == 0 {
		R = aC
		S = P
		goto m
	}
	if P != aC&255 {
		R = aC
		S = P
		goto m
	}
	aD = ba + 1
	aE = 16805515
ab:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if Q == 0 {
		R = aF
		S = Q
		goto m
	}
	bb = 1
	if Q == aF&255 {
		aD = aD + bb
		aE = aE + bb
		goto ab
	}
	R = aF
	S = Q
m:
	if S-R&255 != 0 {
		goto ac
	}
	b7 = m.G0
	T = b7 - 16
	m.G0 = T
	if e == 0 {
		goto s
	}
	if 639 < e {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 640
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	b9 = Fn4454(m, b8, 16925825, T)
	a = m.M
	U = -1
n:
	m.G0 = T + 16
	d = U
	goto a
ac:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[9]))
	ce = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(cd+ce)+uint32(_consts[72]))) = e
	d = cc
	goto a
s:
	bc = -1
	i = Fn1784(m, e)
	a = m.M
	if i == 0 {
		U = bc
		goto n
	}
	ca = Fn5601(m, 17, i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto t
	}
	Fn2323(m, i)
	a = m.M
t:
	if ca < 0 {
		U = bc
		goto n
	}
	cb = 0
	bf = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[74]))) = e
	U = cb
	goto n
}
func Fn4952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, an, j, o, b, ao, ap, aq, d, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, ar, p, as, at, au, e, c, av int32
	var aw, ax, ay, az, aA, aB, aC, Z, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aa, aL, ab, aM, aN, q, r, ac, aO, ad, ae, s, af, k, aP, aQ int32
	var aR, ag, aS, aT, ah, ai, l, aU, f, n, aV, aj, ak, h, g, aW int32
	var al, i int32
	_, _, _, _, _ = aq, au, aO, aV, aW
	am = 0
	an = m.G0
	j = an - 16
	m.G0 = j
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if 5 < l0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+l0<<2)+uint32(_consts[75])))
	if ao != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = Fn4454(m, ap, 16891318, j)
	a = m.M
	i = -1
a:
	m.G0 = j + 16
	return i
c:
	d = int32(1) << (uint(l0) % 32)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))))
	if d&t != 0 {
		goto g
	}
	u = 0
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))))
	if d&w != 0 {
		goto i
	}
	x = 0
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))))
	if d&y != 0 {
		goto k
	}
	z = 0
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))))
	if d&A != 0 {
		goto m
	}
	B = 0
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	if d&C != 0 {
		goto o
	}
	D = 0
p:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))))
	if d&E != 0 {
		goto q
	}
	F = 0
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))))
	if d&G != 0 {
		goto s
	}
	H = 0
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))))
	if d&I != 0 {
		goto u
	}
	J = 0
v:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))))
	if d&K != 0 {
		goto w
	}
	L = 0
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))))
	if d&N != 0 {
		goto y
	}
	O = 0
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))))
	if d&P != 0 {
		goto A
	}
	Q = 0
B:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))))
	if d&R != 0 {
		goto C
	}
	S = 0
D:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))))
	if d&T != 0 {
		goto E
	}
	U = 0
F:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))))
	if d&V != 0 {
		goto G
	}
	W = 0
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))))
	if d&X != 0 {
		goto I
	}
	Y = 0
J:
	if u|int32(uint32(v)>>(uint(l0)%32))&1|x|z|B|D|F|H|J|L|O|Q|S|U|W|Y == l1 {
		i = am
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ar + 256
	if p != 0 {
		goto K
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	au = Fn4454(m, at, 16819743, as)
	a = m.M
	i = -1
	goto a
g:
	u = 2
	goto h
i:
	x = 4
	goto j
k:
	z = 8
	goto l
m:
	B = 16
	goto n
o:
	D = 32
	goto p
q:
	F = 64
	goto r
s:
	H = 128
	goto t
u:
	J = 256
	goto v
w:
	L = 512
	goto x
y:
	O = 1024
	goto z
A:
	Q = 2048
	goto B
C:
	S = 4096
	goto D
E:
	U = 8192
	goto F
G:
	W = 16384
	goto H
I:
	Y = 32768
	goto J
K:
	e = int32(int64(d) ^ int64(int32(-1)))
	c = 1
	av = int32(int64(v&e) | int64(l1&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = uint8(av)
	aw = int32(int64(X&e) | int64(int32(uint32(l1)>>15)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = uint8(aw)
	ax = int32(int64(V&e) | int64(int32(uint32(l1)>>14)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = uint8(ax)
	ay = int32(int64(T&e) | int64(int32(uint32(l1)>>13)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = uint8(ay)
	az = int32(int64(R&e) | int64(int32(uint32(l1)>>12)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = uint8(az)
	aA = int32(int64(P&e) | int64(int32(uint32(l1)>>11)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = uint8(aA)
	aB = int32(int64(N&e) | int64(int32(uint32(l1)>>10)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = uint8(aB)
	aC = int32(int64(K&e) | int64(int32(uint32(l1)>>9)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = uint8(aC)
	Z = 8
	aD = int32(int64(I&e) | int64(int32(uint32(l1)>>(uint(Z)%32))&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = uint8(aD)
	aE = int32(int64(G&e) | int64(int32(uint32(l1)>>7)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = uint8(aE)
	aF = int32(int64(E&e) | int64(int32(uint32(l1)>>6)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = uint8(aF)
	aG = int32(int64(C&e) | int64(int32(uint32(l1)>>5)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = uint8(aG)
	aH = int32(int64(A&e) | int64(int32(uint32(l1)>>4)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = uint8(aH)
	aI = int32(int64(y&e) | int64(int32(uint32(l1)>>3)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = uint8(aI)
	aJ = int32(int64(w&e) | int64(int32(uint32(l1)>>2)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = uint8(aJ)
	aK = int32(int64(t&e) | int64(int32(uint32(l1)>>(uint(c)%32))&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = uint8(aK)
	aa = *(*int32)(unsafe.Add(a, uint32(o+Z)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL&255 | p
	ab = o + 12
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM&255 | p
	aN = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	q = aN + 920
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r != 0 {
		goto L
	}
	ac = 1
M:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ac)
	if r == 0 {
		goto N
	}
	aO = Fn5057(m, q, -1, 0)
	a = m.M
N:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b+3696)))
	if ae == ad {
		l = ad
		goto d
	}
	s = ae
O:
	af = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if af == 0 {
		goto e
	}
	k = af
P:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(k+38))))
	if 2 < aP {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = aR & -2
	aS = *(*int32)(unsafe.Add(a, uint32(ag+108)))
	if aQ == aS {
		goto b
	}
	aT = Fn4951(m, ag, b)
	a = m.M
	if aT == 0 {
		goto b
	}
	l = -1
d:
	aU = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	f = aU + 920
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aV = base.B2i32(n == 1)
	if n == 1 {
		goto Q
	}
	aj = n
R:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
	if n == 1 {
		i = l
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ak&1 == 0 {
		goto f
	}
	h = ak
S:
	if h&2 == 0 {
		goto T
	}
	Fn5157(m, f, 1905, f)
	a = m.M
U:
	i = l
	goto a
L:
	ac = r
	goto M
V:
	l = 0
	goto d
e:
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ai != 0 {
		s = ai
		goto O
	}
	goto V
b:
	ah = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ah != 0 {
		k = ah
		goto P
	}
	goto e
Q:
	aj = 0
	goto R
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	goto f
T:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aW = base.B2i32(g == h&255)
	if g == h&255 {
		goto X
	}
	al = g
Y:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(al)
	if g == h&255 {
		goto U
	}
	if g&1 != 0 {
		h = g
		goto S
	}
	goto W
X:
	al = 0
	goto Y
}
func Fn5234(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn4741(m, 19722804)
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
	Fn4472(m, 16852241, L, L)
	a = m.M
	m.G0 = N + aq
a:
	az = l0 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	bG = Fn5362(m)
	a = m.M
	if bG != 0 {
		goto C
	}
	aC = aA + 24
g:
	bN = Fn4663(m, l0)
	a = m.M
	if -1 < bN {
		goto D
	}
	bO = Fn4461(m, l0)
	a = m.M
	Fn4503(m, 16938111, 1017)
	a = m.M
	Fn4487(m, bO)
	a = m.M
	Fn5393(m, l0)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 0 < bP {
		goto g
	}
E:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn7389(m, bQ+5608)
	a = m.M
	if l1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bR = Fn5057(m, c, -1, 0)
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
	Fn5157(m, c, 1905, c)
	a = m.M
h:
	if U == 0 {
		goto c
	}
	bV = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	r = Fn3310(m, 17020854)
	a = m.M
	if r != 0 {
		goto N
	}
O:
	bX = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if bX == 0 {
		goto P
	}
	Fn4341(m, d)
	a = m.M
P:
	aQ = d + 16
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bY & -17
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = C
	*(*int32)(unsafe.Add(a, _consts[9])) = C
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	bZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4654(m, bZ, d, C)
	a = m.M
	aR = U
Q:
	b = Fn5298(m, aR, 2)
	a = m.M
	if b == 0 {
		goto j
	}
	b0 = Fn5698(m)
	a = m.M
	D = b + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b1 | 2
	*(*int32)(unsafe.Add(a, uint32(b+108))) = b0
	b2 = *(*int32)(unsafe.Add(a, _consts[60]))
	if b2 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b3 | 8
j:
	if b == 0 {
		goto R
	}
	if b == 0 {
		goto S
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b4 != 0 {
		goto T
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if b5 != 0 {
		goto U
	}
	Fn4007(m, b)
	a = m.M
U:
	Fn4653(m, b)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	aS = 8
	b7 = *(*int32)(unsafe.Add(a, uint32(b+aS)))
	*(*int32)(unsafe.Add(a, _consts[9])) = b7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	aT = b + 16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU&aS != 0 {
		aX = aU
		goto V
	}
	b8 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	if aV == b8 {
		goto W
	}
	aW = aV + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = b9 & -9
W:
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	ca = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aX = ca | 8
V:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aX | 16
	cb = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if cb == 0 {
		goto X
	}
	Fn4342(m, b)
	a = m.M
X:
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn5234(m, b, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+3724))) = b
	cf = *(*int32)(unsafe.Add(a, uint32(b+108)))
	*(*int32)(unsafe.Add(a, uint32(s+3728))) = cf
	V = Fn5315(m, b)
	a = m.M
	if V == aY {
		goto aa
	}
	W = V
ab:
	Fn5324(m, W)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aZ != 0 {
		W = aZ
		goto ab
	}
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(s+3720)))
	Fn5326(m, cg)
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
	Fn5083(m, X)
	a = m.M
ae:
	Fn5316(m, V, 0)
	a = m.M
	Y = b + 8
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn4822(m, ci)
	a = m.M
	Fn5236(m, b)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn4819(m, cj)
	a = m.M
	Fn5237(m, b)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn5343(m, a1)
	a = m.M
	Fn5279(m, a1)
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
	ck = Fn5057(m, c, -1, 0)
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
	Fn5157(m, c, 1905, c)
	a = m.M
k:
	if ab != 0 {
		aR = ab
		goto Q
	}
	if d == 0 {
		goto an
	}
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	if co != 0 {
		goto ao
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if cp != 0 {
		goto ap
	}
	Fn4007(m, d)
	a = m.M
ap:
	Fn4653(m, d)
	a = m.M
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	a6 = 8
	cr = *(*int32)(unsafe.Add(a, uint32(d+a6)))
	*(*int32)(unsafe.Add(a, _consts[9])) = cr
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 1
	a7 = d + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8&a6 != 0 {
		bb = a8
		goto aq
	}
	cs = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a9 == cs {
		goto ar
	}
	ba = a9 + 16
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct & -9
ar:
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	cu = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bb = cu | 8
aq:
	*(*int32)(unsafe.Add(a, uint32(a7))) = bb | 16
	cv = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if cv == 0 {
		goto c
	}
	Fn4342(m, d)
	a = m.M
c:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc
	if bc == 0 {
		goto m
	}
as:
	cw = Fn5156(m, e+114852, g+8, 4, -1, 0, 1)
	a = m.M
	switch cw + 3 {
	case 0:
		goto at
	default:
	case 3:
		goto m
	}
n:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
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
		cJ = Fn5057(m, f, -1, 1)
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
	cL = Fn5057(m, ah, -1, 0)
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
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	if cS != 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if (base.B2i32(cT != 0)|bl)&1 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if al != 0 {
		goto aC
	}
	bn = -1
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))) = bn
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
	Fn5157(m, h, 1905, h)
	a = m.M
p:
	m.G0 = g + 16
	return
aI:
	bx = 1
	c4 = *(*int32)(unsafe.Add(a, _consts[25]))
	c5 = Fn9501(m, 17033322, 49, bx, c4)
	a = m.M
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c2 = *(*int32)(unsafe.Add(a, _consts[25]))
	c3 = Fn9480(m, c2)
	a = m.M
	Fn5228(m, c3, 1, 16807882, 16929596, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	z = Fn920(m, 19705556, g+12, -2147483647, 0)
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
	Fn4472(m, 16852241, P, P)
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
	Fn2323(m, p)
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
	Fn2323(m, z)
	a = m.M
	goto d
C:
	aB = aA + 24
	bH = *(*int32)(unsafe.Add(a, uint32(az)))
	bI = Fn5336(m)
	a = m.M
	if bH != bI {
		aC = aB
		goto g
	}
aN:
	bJ = Fn4663(m, l0)
	a = m.M
	if -1 < bJ {
		goto aO
	}
	bK = Fn4461(m, l0)
	a = m.M
	Fn4503(m, 16938111, 1017)
	a = m.M
	Fn4487(m, bK)
	a = m.M
	Fn5393(m, l0)
	a = m.M
aO:
	bL = *(*int32)(unsafe.Add(a, _consts[94]))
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
	Fn5245(m, 16871547, 16930547)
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
	bW = *(*int32)(unsafe.Add(a, _consts[32]))
	if aJ != 0 {
		goto aS
	}
	aK = bW
aT:
	aL = 0
	B = Fn3700(m, r, aK, bV, aL, aL)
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
	Fn2323(m, r)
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
	Fn2323(m, B)
	a = m.M
	goto e
aS:
	aK = aJ
	goto aT
T:
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn5245(m, 16841975, 16897828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn5245(m, 16841975, 16788489)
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
	Fn5245(m, 16871547, 16930547)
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
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cx = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = u + 12
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bd&16 == cx {
		goto aY
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy & -17
	Fn4587(m, u)
	a = m.M
aY:
	if bd&8 == 0 {
		goto s
	}
	cz = Fn4669(m, u)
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
	cE = *(*int32)(unsafe.Add(a, _consts[95]))
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(cF+88)))
	if bf == be {
		bg = be
		goto aZ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	bg = cG
aZ:
	cH = Fn4470(m, bg, cE)
	a = m.M
	ae = 0
	cI = m.G0
	bh = 16
	af = cI - bh
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ae
	Fn4472(m, 16821420, ae, ae)
	a = m.M
	m.G0 = af + bh
	if cH != 0 {
		goto aI
	}
	goto n
s:
	cA = *(*int32)(unsafe.Add(a, uint32(u+8)))
	cB = Fn5362(m)
	a = m.M
	if cB == 0 {
		goto u
	}
	cC = Fn5336(m)
	a = m.M
	if cA != cC {
		goto u
	}
	cD = Fn7546(m, u)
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
	Fn5157(m, i, 1905, i)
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
	Fn5157(m, f, 1905, f)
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
	Fn5245(m, 16871547, 16930547)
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
	Fn5245(m, 16871547, 16930547)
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
	Fn5245(m, 16871547, 16930547)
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
func Fn5267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var I, aW, c, aX, C, aY, J, D, K, p, L, N, aZ, r, w, O int32
	var a0, a1, a2, k, a3, a4, a5, a6, a7, a8, a9, x, P, Q, b, R int32
	var S, T, e, U, ba, bb, V, bc, f, bd, W, s, X, Y, Z, t int32
	var be, bf, bg, aa, y, ab, E, ac, ad, ae, af, h, ag, ah, u, ai int32
	var aj, ak, al, am, an, bh, bi, v, z, ao, bj, bk, bl, l, bm, bn int32
	var bo, bp, bq, br, bs, A, ap, aq, d, ar, as, at, au, av, aw, F int32
	var ax, bt, bu, ay, bv, g, bw, az, aA, aB, aC, aD, n, o, aE, aF int32
	var aG, aH, aI, i, j, aJ, aK, aL, aM, G, aN, bx, by, aO, bz, aP int32
	var bA, aQ, bB, H, bC, aR, aS, bD, aT, B, aU, aV, q int32
	_, _ = a8, br
	I = 0
	aW = m.G0
	c = aW - 64
	m.G0 = c
	aX = m.G0
	C = aX - 144
	m.G0 = C
	if l2 < I {
		J = I
		goto u
	}
	aY = Fn9173(m, l2, C)
	a = m.M
	J = base.B2i32(aY == 0)
u:
	m.G0 = C + 144
	if J == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 19571624
	D = 19619644
	*(*int32)(unsafe.Add(a, uint32(c+52))) = D
	*(*int32)(unsafe.Add(a, uint32(c+48))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	if l3 != 0 {
		goto v
	}
	K = 16938474
w:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	p = 0
	L = base.B2i32(l0 != p) | base.B2i32(l3 == p)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p - L
	N = c + 32
	aZ = m.G0
	r = aZ - 16
	m.G0 = r
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == p {
		goto x
	}
	k = Fn2349(m, l1, 19718028)
	a = m.M
	if k != 0 {
		goto y
	}
	b = 0
b:
	m.G0 = r + 16
	if b == 0 {
		goto a
	}
	if L == 0 {
		goto z
	}
	R = Fn2349(m, b, 19719496)
	a = m.M
	if R != 0 {
		e = R
		goto h
	}
	S = 0
	n = S
	o = S
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		i = n
		j = o
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		i = n
		j = o
		goto g
	}
	aG = n
	aH = o
	aI = b
A:
	Fn2323(m, aI)
	a = m.M
	i = aG
	j = aH
g:
	if i == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	if j == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto a
	}
	G = j
j:
	Fn2323(m, G)
	a = m.M
a:
	aN = 0
	bx = *(*int32)(unsafe.Add(a, _consts[96]))
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(by+88)))
	if aO == aN {
		aP = aN
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = bz
B:
	bA = Fn4470(m, aP, bx)
	a = m.M
	if bA == 0 {
		q = p
		goto c
	}
	aQ = 0
	bB = m.G0
	H = bB - 144
	m.G0 = H
	if l2 < aQ {
		aR = aQ
		goto C
	}
	bC = Fn9173(m, l2, H)
	a = m.M
	aR = base.B2i32(bC == 0)
C:
	m.G0 = H + 144
	if aR != 0 {
		q = p
		goto c
	}
	aS = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = bD + 88
	B = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	if B == aS {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto e
	}
	Fn2323(m, B)
	a = m.M
e:
	q = 19619644
c:
	m.G0 = c + 64
	return q
v:
	K = 16938429
	goto w
x:
	O = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if O == 0 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if a0 != 0 {
		b = 0
		goto b
	}
D:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, w, a2, 16896653)
	a = m.M
	b = a1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	a3 = Fn2373(m, k)
	a = m.M
	if a3 != 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = Fn4459(m, w, a7, 16904163, r)
	a = m.M
	x = a6
F:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		b = x
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		b = x
		goto b
	}
	Fn2323(m, k)
	a = m.M
	b = x
	goto b
E:
	a9 = Fn910(m, w, k, 16963304, N)
	a = m.M
	x = a9
	goto F
h:
	U = Fn9540(m, l4)
	a = m.M
	if -1 < U {
		goto G
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bb, 16876201)
	a = m.M
	f = ba
H:
	if f != 0 {
		goto I
	}
	n = 0
	o = e
	goto f
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		e = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 1
	e = b
	goto h
I:
	bd = Fn2355(m, e, 19717060, f)
	a = m.M
	if bd < 0 {
		n = f
		o = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	W = 0
	s = Fn920(m, 19714560, c+60, -2147483647, W)
	a = m.M
	if s == W {
		n = f
		o = e
		goto f
	}
	X = Fn2345(m, s)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		goto k
	}
	Fn2323(m, s)
	a = m.M
k:
	if X == -1 {
		n = f
		o = e
		goto f
	}
	if l0 == 0 {
		goto J
	}
	if X != 0 {
		E = 19571608
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	be = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if -1 < be {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+56))
	y = bf
m:
	if -1 < y {
		ab = y
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 8
	ab = -1
L:
	if l2 == ab {
		E = 19571608
		goto l
	}
J:
	E = 19571624
l:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	Fn2323(m, e)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	Fn2323(m, f)
	a = m.M
o:
	h = Fn3305(m, l5, -1)
	a = m.M
	if h != 0 {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah == 0 {
		G = b
		goto j
	}
	goto a
G:
	V = 0
	bc = Fn3308(m, l4, U, 1, V, V)
	a = m.M
	f = bc
	goto H
K:
	bg = Fn9469(m, t)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if bg == 0 {
		y = aa
		goto m
	}
	Fn9470(m, t)
	a = m.M
	y = aa
	goto m
M:
	u = Fn3305(m, l6, -1)
	a = m.M
	if u != 0 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al == 0 {
		G = h
		goto j
	}
	goto a
N:
	if l0 != 0 {
		goto O
	}
	am = 19571608
P:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = am
	an = 16
	*(*int32)(unsafe.Add(a, uint32(c+an))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17038673
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	bh = 0
	bi = m.G0
	v = bi - an
	m.G0 = v
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == bh {
		goto Q
	}
	l = Fn2349(m, l1, 19698548)
	a = m.M
	if l != 0 {
		goto R
	}
	d = 0
d:
	m.G0 = v + 16
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto q
	}
	Fn2323(m, b)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto r
	}
	Fn2323(m, h)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto s
	}
	Fn2323(m, u)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	if l3 != 0 {
		goto S
	}
	F = 16848548
T:
	ax = Fn9540(m, F)
	a = m.M
	if -1 < ax {
		goto U
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bu, 16876201)
	a = m.M
	g = bt
V:
	if g == 0 {
		goto t
	}
	bw = Fn2355(m, d, 19716668, g)
	a = m.M
	if bw < 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az <= 1073741823 {
		goto W
	}
	q = d
	goto c
O:
	am = 19571624
	goto P
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if ao == 0 {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if bj != 0 {
		d = 0
		goto d
	}
X:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, z, bl, 16896653)
	a = m.M
	d = bk
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	bm = Fn2373(m, l)
	a = m.M
	if bm != 0 {
		goto Y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[4]))
	br = Fn4459(m, z, bq, 16904163, v)
	a = m.M
	A = bp
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		d = A
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		d = A
		goto d
	}
	Fn2323(m, l)
	a = m.M
	d = A
	goto d
Y:
	bs = Fn910(m, z, l, 16963280, c)
	a = m.M
	A = bs
	goto Z
t:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		i = g
		j = 0
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	aD = 0
	if aC != 0 {
		i = g
		j = aD
		goto g
	}
	aG = g
	aH = aD
	aI = d
	goto A
S:
	F = 16782957
	goto T
U:
	ay = 0
	bv = Fn3308(m, F, ax, 1, ay, ay)
	a = m.M
	g = bv
	goto V
W:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		q = d
		goto c
	}
	Fn2323(m, g)
	a = m.M
	q = d
	goto c
}
func Fn5479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, i, S, s, d, c, t, T, j, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, u, ah, o, ai, aj, ak, al, am, an, v int32
	var ao, p, ap, aq, ar, as, at, au, w, x, av, q, aw, ax, ay, az int32
	var aA, y, aB, aC, aD, aE, e, z, aF, aG, aH, aI, aJ, A, B, aK int32
	var k, aL, l, n, C, b, aM, aN, D, r, E, aO, aP, F, aQ, aR int32
	var G, H, g, aS, I, h, aT, aU, J, K, L, N, f, aV, O, aW int32
	var aX, aY, aZ, a0, P, a1, a2, Q, a3, a4, a5, a6 int32
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if S != 132 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 0
j:
	s = -2
	d = l1 & s
	c = l0 & s
	switch l3 {
	case 0, 13:
		goto k
	default:
	case 5, 18:
		goto l
	case 10, 23:
		goto m
	case 26:
		goto n
	}
b:
	f = 0
o:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	if aV != l3 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	if O == 0 {
		goto p
	}
	aW = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if aW == 0 {
		goto d
	}
q:
	a5 = 132
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = f + 19847344
	a6 = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(a6)
a:
	m.G0 = i + 16
	return
n:
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if w != 19610276 {
		goto f
	}
	x = 8
	av = *(*int32)(unsafe.Add(a, uint32(d+x)))
	if uint32(x) < uint32(av&-5) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 19608672 {
		goto r
	}
	aw = 137
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aw)
	ax = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(ax)
	goto a
m:
	v = 4
	ao = *(*int32)(unsafe.Add(a, uint32(c+v)))
	p = *(*int32)(unsafe.Add(a, uint32(d+v)))
	if ao != p {
		goto b
	}
	if p != 19610276 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(ap) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(aq) {
		goto b
	}
	ar = 143
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ar)
	as = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(as)
	goto a
l:
	u = 4
	ah = *(*int32)(unsafe.Add(a, uint32(c+u)))
	o = *(*int32)(unsafe.Add(a, uint32(d+u)))
	if ah != o {
		goto b
	}
	if o != 19610276 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(ai) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(aj) {
		goto b
	}
	ak = 134
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ak)
	al = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(al)
	goto a
k:
	t = 4
	T = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = *(*int32)(unsafe.Add(a, uint32(d+t)))
	if T != j {
		goto b
	}
	if j != 19646544 {
		goto u
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2+12))))
	if U != 111 {
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
	W = *(*int32)(unsafe.Add(a, uint32(l4+V<<2)))
	if W&-2 != c {
		goto h
	}
	X = 3
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(X)
	Y = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(Y)
	goto a
u:
	if j != 19610276 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(ab) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(ac) {
		goto b
	}
	ad = 130
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ad)
	ae = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(ae)
	goto a
h:
	Z = 131
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(Z)
	aa = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aa)
	goto a
v:
	if j != 19603868 {
		goto b
	}
	af = 129
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(af)
	ag = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(ag)
	goto a
t:
	if o != 19603868 {
		goto b
	}
	am = 133
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(am)
	an = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(an)
	goto a
s:
	if p != 19603868 {
		goto b
	}
	at = 142
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(at)
	au = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(au)
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if z == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if aF != 804 {
		goto i
	}
	aG = 135
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aG)
	aH = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aH)
	goto a
r:
	if q == 19637168 {
		ay = 140
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ay)
		az = 416
		*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(az)
		goto a
	}
	if q != 19646544 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = 96
	if aA&y == y {
		aB = 139
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aB)
		aC = 416
		*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aC)
		goto a
	}
	aD = 141
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aD)
	aE = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aE)
	goto a
i:
	if w != 19636064 {
		goto w
	}
	if e == 19608672 {
		aI = 138
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aI)
		aJ = 416
		*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aJ)
		goto a
	}
w:
	A = 12
	B = i + A
	aK = m.G0
	k = aK - 16
	m.G0 = k
	aL = Fn2868(m, e, 19700676, k+A)
	a = m.M
	if B == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
x:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 1 {
		b = 0
		goto g
	}
	if l&1 != 0 {
		goto y
	}
	b = l
g:
	m.G0 = k + 16
	if b == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aM != 19605664 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if aN&2 == 0 {
		goto c
	}
	D = 24
	r = *(*int32)(unsafe.Add(a, uint32(b+D)))
	E = *(*int32)(unsafe.Add(a, uint32(r+D)))
	if E&12 != 0 {
		goto c
	}
	if E&1 == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r+36)))
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if aP != 2 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	if aQ != 0 {
		goto z
	}
	G = 1
A:
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g = 0
	if b == g {
		h = g
		goto e
	}
	if H == 0 {
		h = g
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+192)))
	I = Fn1568(m, b)
	a = m.M
	if aS != H {
		h = g
		goto e
	}
	if uint32(I) < 2 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e+464))) = I
	*(*int32)(unsafe.Add(a, uint32(e+460))) = b
	h = 1
e:
	if h == 0 {
		goto c
	}
	aT = 136
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aT)
	aU = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aU)
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
y:
	n = l & -2
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		b = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	b = n
	goto g
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
z:
	aR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	G = base.B2i32(aR != 0)
	goto A
B:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[101]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a2)
	Q = l2 + 2
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3&7<<1)+uint32(_consts[102]))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(a4)
	goto a
d:
	P = f + 28
	if P != 1120 {
		f = P
		goto o
	}
	goto B
p:
	aX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	if aX != aY {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	if aZ == a0 {
		goto q
	}
	goto d
	goto d
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bP, d, U, c, bQ, e, bR, V, bS, W, bT, X, bU, bV, bW, bX int32
	var Y, bY, bZ, Z, q, j, b0, aa, r, ab, ac, b1, ad, ae, af, b int32
	var b2, f, ag, b3, G, ah, b4, b5, b6, ai, aj, b7, b8, H, k, b9 int32
	var ak, al, ca, am, an, ao, ap, I, cb, aq, s, ar, as, at, t, au int32
	var av, aw, ax, ay, cc, J, az, cd, ce, cf, aA, aB, cg, aC, ch, K int32
	var l, ci, aD, aE, cj, aF, aG, aH, aI, L, ck, aJ, u, aK, aL, aM int32
	var v, aN, aO, aP, aQ, g, aR, aS, aT, cl, N, aU, cm, cn, co, aV int32
	var aW, cp, aX, aY, cq, O, n, cr, aZ, a0, cs, a1, a2, a3, a4, P int32
	var ct, a5, w, a6, a7, a8, x, a9, ba, bb, bc, bd, be, cu, bf, bg int32
	var cv, bh, bi, cw, h, cx, y, bj, bk, z, Q, bl, bm, A, bn, bo int32
	var i, cy, o, bp, bq, br, bs, bt, bu, cz, cA, bv, bw, R, bx, cB int32
	var by, cC, cD, cE, bz, bA, bB, B, bC, cF, bD, cG, S, bE, T, cH int32
	var p, bF, cI, cJ, bG, bH, cK, bI, C, bJ, D, bK, bL, bM, E, bN int32
	var bO, F int32
	_, _, _ = bQ, bR, cI
	bP = m.G0
	d = bP - 64
	m.G0 = d
	U = -1
	c = Fn2575(m, 12)
	a = m.M
	if c != 0 {
		goto C
	}
	bQ = Fn4493(m)
	a = m.M
D:
	if c == 0 {
		F = U
		goto e
	}
	e = Fn2576(m, 1, 32)
	a = m.M
	if e != 0 {
		goto E
	}
	bR = Fn4493(m)
	a = m.M
E:
	if e != 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 0 {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bS == 0 {
		goto r
	}
	Fn2578(m, V)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn2578(m, c)
	a = m.M
	F = U
e:
	m.G0 = d + 64
	return F
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	W = -1
	bT = Fn4410(m, e, l1, l4, d+48)
	a = m.M
	if W < bT {
		goto G
	}
	Fn2578(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if X == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bU == 0 {
		goto s
	}
	Fn2578(m, X)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn2578(m, c)
	a = m.M
	F = W
	goto e
G:
	if l2 == 0 {
		goto H
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if bV == 1 {
		goto I
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4467(m, bX, 16884551)
	a = m.M
	q = bW
J:
	if q == 0 {
		goto a
	}
	j = Fn4393(m, l2)
	a = m.M
	if j != 0 {
		goto K
	}
	b0 = m.G0
	aa = b0 - 16
	m.G0 = aa
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = -9
	m.G0 = aa + 16
a:
	B = Fn4425(m, e, c, d+48)
	a = m.M
	Fn2578(m, e)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bC == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if cF == 0 {
		goto t
	}
	Fn2578(m, bC)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn2578(m, c)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if bD == 0 {
		goto L
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if cG != 0 {
		C = B
		goto f
	}
L:
	if -1 < B {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bE + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = S
	C = -1
f:
	bJ = d + 48
	D = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if D == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto g
	}
	Fn2323(m, D)
	a = m.M
g:
	bM = d + 52
	E = *(*int32)(unsafe.Add(a, uint32(bM)))
	if E == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto h
	}
	Fn2323(m, E)
	a = m.M
h:
	F = C
	goto e
H:
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto O
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Y = 0
	bY = Fn4414(m, e, c)
	a = m.M
	if bY < Y {
		Z = Y
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Z = bZ
P:
	q = Z
	goto J
K:
	r = Fn4013(m, j, q, q)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto u
	}
	Fn2323(m, j)
	a = m.M
u:
	if r == 0 {
		b1 = m.G0
		ad = b1 - 16
		m.G0 = ad
		*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = -1
		m.G0 = ad + 16
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto a
	}
	Fn2323(m, r)
	a = m.M
	goto a
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = Fn4393(m, b2)
	a = m.M
	if f != 0 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ag != -5524 {
		goto R
	}
	Fn4479(m)
	a = m.M
	G = 0
S:
	ah = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if ah != 0 {
		goto T
	}
	b4 = Fn4470(m, 0, G)
	a = m.M
	ai = b4
U:
	if ai == 0 {
		goto b
	}
	aj = b + 88
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 16936076
	b8 = m.G0
	H = b8 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d
	k = Fn3324(m, 16905013, d)
	a = m.M
	if k == 0 {
		goto i
	}
	b9 = Fn4461(m, b)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ak != -5524 {
		goto V
	}
	Fn4479(m)
	a = m.M
W:
	ca = *(*int32)(unsafe.Add(a, _consts[4]))
	am = ca
X:
	Fn4458(m, b, am, k)
	a = m.M
	Fn4486(m, b, b9)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
i:
	m.G0 = H + 16
	ap = b + 88
	I = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(I+32))) = uint8(cb)
	aq = I + 28
	s = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7
	if s == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto j
	}
	Fn2323(m, s)
	a = m.M
j:
	at = b + 88
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	if t == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto b
	}
	Fn2323(m, t)
	a = m.M
b:
	cu = m.G0
	bf = cu - 16
	m.G0 = bf
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = -2
	m.G0 = bf + 16
	bg = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bg != -5524 {
		goto Y
	}
	Fn4479(m)
	a = m.M
	bh = 0
Z:
	bi = -1
	cw = Fn4473(m, b, bh)
	a = m.M
	if cw == 0 {
		Q = bi
		goto v
	}
	h = Fn4461(m, b)
	a = m.M
	if c == 0 {
		goto aa
	}
	cx = Fn4355(m, c, -9, h)
	a = m.M
	if cx < 0 {
		Q = bi
		goto v
	}
aa:
	y = Fn1184(m, h)
	a = m.M
	if y != 0 {
		goto ab
	}
	z = h
k:
	Fn4451(m, b, z)
	a = m.M
	Q = 0
v:
	if -1 < Q {
		goto a
	}
	bl = 0
	bm = b + 88
	A = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	if A == bl {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto l
	}
	Fn2323(m, A)
	a = m.M
l:
	goto a
w:
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Fn900(m, cy, f, g, i)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto x
	}
	Fn2323(m, f)
	a = m.M
x:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto y
	}
	Fn2323(m, g)
	a = m.M
y:
	if i == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto m
	}
	Fn2323(m, i)
	a = m.M
m:
	if o == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz == 1 {
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4467(m, cA, 16884551)
	a = m.M
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto a
	}
	Fn2323(m, o)
	a = m.M
	goto a
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aw != 0 {
		goto ae
	}
	g = 19731580
af:
	aR = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if aR != 0 {
		goto ag
	}
	i = 0
	goto w
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
	G = b3
	goto S
T:
	b5 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	b6 = Fn4470(m, b5, G)
	a = m.M
	ai = b6
	goto U
V:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	if al != 0 {
		am = al
		goto X
	}
	goto W
ae:
	ax = Fn4393(m, aw)
	a = m.M
	if ax != 0 {
		g = ax
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ay != -5524 {
		goto ah
	}
	Fn4479(m)
	a = m.M
	J = 0
ai:
	az = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if az != 0 {
		goto aj
	}
	cd = Fn4470(m, 0, J)
	a = m.M
	aA = cd
ak:
	if aA == 0 {
		goto c
	}
	aB = b + 88
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16814247
	aC = d + 32
	ch = m.G0
	K = ch - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aC
	l = Fn3324(m, 16905013, aC)
	a = m.M
	if l == 0 {
		goto n
	}
	ci = Fn4461(m, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aD != -5524 {
		goto al
	}
	Fn4479(m)
	a = m.M
am:
	cj = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = cj
an:
	Fn4458(m, b, aF, l)
	a = m.M
	Fn4486(m, b, ci)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto n
	}
	Fn2323(m, l)
	a = m.M
n:
	m.G0 = K + 16
	aI = b + 88
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(L+32))) = uint8(ck)
	aJ = L + 28
	u = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cg
	if u == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto o
	}
	Fn2323(m, u)
	a = m.M
o:
	aM = b + 88
	v = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	if v == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto c
	}
	Fn2323(m, v)
	a = m.M
c:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
	goto b
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105])))
	J = cc
	goto ai
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(az+4)))
	cf = Fn4470(m, ce, J)
	a = m.M
	aA = cf
	goto ak
al:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[105])))
	if aE != 0 {
		aF = aE
		goto an
	}
	goto am
ag:
	aS = Fn4393(m, aR)
	a = m.M
	if aS != 0 {
		i = aS
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aT != -5524 {
		goto ao
	}
	Fn4479(m)
	a = m.M
	N = 0
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if aU != 0 {
		goto aq
	}
	cm = Fn4470(m, 0, N)
	a = m.M
	aV = cm
ar:
	if aV == 0 {
		goto d
	}
	aW = b + 88
	cp = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16814087
	aX = 16
	aY = d + aX
	cq = m.G0
	O = cq - aX
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aY
	n = Fn3324(m, 16905013, aY)
	a = m.M
	if n == 0 {
		goto p
	}
	cr = Fn4461(m, b)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aZ != -5524 {
		goto as
	}
	Fn4479(m)
	a = m.M
at:
	cs = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = cs
au:
	Fn4458(m, b, a1, n)
	a = m.M
	Fn4486(m, b, cr)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto p
	}
	Fn2323(m, n)
	a = m.M
p:
	m.G0 = O + 16
	a4 = b + 88
	P = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(P+32))) = uint8(ct)
	a5 = P + 28
	w = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cp
	if w == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto q
	}
	Fn2323(m, w)
	a = m.M
q:
	a8 = b + 88
	x = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = P
	if x == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto d
	}
	Fn2323(m, x)
	a = m.M
d:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto z
	}
	Fn2323(m, f)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
	goto b
ao:
	cl = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[105])))
	N = cl
	goto ap
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	co = Fn4470(m, cn, N)
	a = m.M
	aV = co
	goto ar
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[105])))
	if a0 != 0 {
		a1 = a0
		goto au
	}
	goto at
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[105])))
	bh = cv
	goto Z
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		z = y
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		z = y
		goto k
	}
	Fn2323(m, h)
	a = m.M
	z = y
	goto k
ac:
	bv = e + 28
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw != 0 {
		bx = bw
		goto A
	}
	R = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv))) = R
	if R != 0 {
		bx = R
		goto A
	}
	by = 16806200
av:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[61]))
	cE = Fn4477(m)
	a = m.M
	Fn4467(m, cD, by)
	a = m.M
	bz = Fn4477(m)
	a = m.M
	Fn1185(m, bz, cE)
	a = m.M
	Fn4456(m, bz)
	a = m.M
	if c == cC {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = -7
B:
	goto ad
A:
	cB = Fn2031(m, bx, 16873292, o)
	a = m.M
	if -1 < cB {
		goto B
	}
	by = 16797178
	goto av
M:
	T = 0
	cH = m.G0
	p = cH - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	bF = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bF == T {
		bG = T
		goto aw
	}
	cI = Fn2030(m, bF, 16873292, p+12)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bG = cJ
aw:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(l5))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if bH == 0 {
		C = B
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if cK != 0 {
		goto ax
	}
	bI = B
ay:
	C = bI
	goto f
ax:
	bI = -1
	goto ay
}
func Fn6079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, r, d, l, n, s, o, j, t, u, aJ, aK, v, w, x, y int32
	var e, z, A, aL, aM, B, aN, C, aO, D, aP, E, aQ, F, aR, G int32
	var aS, H, p, q, i, aT, I, aU, J, aV, K, aW, L, N, f, O int32
	var aX, P, aY, Q, aZ, R, a0, S, a1, T, a2, U, a3, V, a4, W int32
	var a5, a6, a7, X, a8, g, Y, a9, Z, ba, aa, bb, ab, bc, ac, bd int32
	var ad, be, ae, bf, af, bg, ag, ah, bh, h, ai, bi, aj, bj, ak, bk int32
	var al, bl, am, bm, an, bn, ao, bo, ap, bp, aq, ar, bq, b, as, br int32
	var at, bs, au, bt, av, bu, aw, bv, ax, bw, ay, bx, az, by, aA, bz int32
	var aB, bA, aC, bB, aD, bC, aE, bD, aF, bE, aG, bF, aH, bG, aI, bH int32
	var bI, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if base.I32_popcnt(r) != 1 {
		goto c
	}
	d = 19619644
	switch base.I32_ctz(r) {
	case 0:
		c = d
		goto a
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	default:
	}
c:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4467(m, bI, 16893381)
	a = m.M
	c = bH
a:
	return c
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar+-1 < 0 {
		c = d
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = bq
	as = ar
h:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	at = b + 7
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bs)
	au = b + 6
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = b + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bt)
	aw = b + 5
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ax = b + 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bv)
	ay = b + 4
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = b + 3
	by = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bx)
	aA = b + 8
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = b + 15
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bA)
	aC = b + 11
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = b + 10
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aE = b + 9
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aF = b + 14
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bE)
	aG = b + 13
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bC)
	aH = b + 12
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bG)
	aI = as + -1
	if aI != 0 {
		b = b + 16
		as = aI
		goto h
	}
	c = d
	goto a
f:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a5 != 90 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if a6 != 102 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if a7 == 0 {
		goto i
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if X+-1 < 0 {
		c = d
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = a8
	Y = X
j:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Z = g + 7
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ba)
	aa = g + 6
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = g + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bb)
	ac = g + 5
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = g + 2
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bd)
	ae = g + 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = g + 3
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bf)
	ag = Y + -1
	if ag != 0 {
		g = g + 8
		Y = ag
		goto j
	}
	c = d
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = p + -1
	if q < 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p&1 != 0 {
		goto k
	}
	L = i
	N = q
l:
	if q == 0 {
		c = d
		goto a
	}
	f = L
	O = N + 1
m:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	P = f + 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aY)
	Q = f + 2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = f + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aZ)
	S = f + 4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = f + 7
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(a2)
	U = f + 5
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = f + 6
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(a3)
	W = O + -2
	if W != 0 {
		f = f + 8
		O = W
		goto m
	}
	c = d
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = l + -1
	if n < 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = l & 3
	if o != 0 {
		goto n
	}
	x = s
	y = n
o:
	if uint32(n) < 3 {
		c = d
		goto a
	}
	e = x
	z = y + 1
p:
	A = e + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aL)
	B = e + 2
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = e + 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aN)
	D = e + 4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = e + 5
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aP)
	F = e + 6
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = e + 7
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aR)
	H = z + -4
	if H != 0 {
		e = e + 8
		z = H
		goto p
	}
	c = d
	goto a
n:
	j = s
	t = o
q:
	u = j + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aJ)
	v = j + 2
	w = t + -1
	if w != 0 {
		j = v
		t = w
		goto q
	}
	x = v
	y = o ^ -1 + l
	goto o
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	I = i + 3
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aU)
	J = i + 2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = i + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aV)
	L = i + 4
	N = p + -2
	goto l
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ah+-1 < 0 {
		c = d
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = bh
	ai = ah
r:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aj = h + 3
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bj)
	ak = h + 2
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = h + 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bk)
	am = h + 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = h + 7
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bn)
	ao = h + 5
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = h + 6
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bo)
	aq = ai + -1
	if aq != 0 {
		h = h + 8
		ai = aq
		goto r
	}
	c = d
	goto a
}
func Fn6255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, e, b, d, r, K, s, t, L, N, O, u, P, aT, Q, v int32
	var w, R, S, aU, aV, T, aW, g, U, V, f, W, h, X, Y, aX int32
	var aY, x, Z, aZ, aa, a0, ab, a1, a2, ac, ad, i, ae, af, ag, ah int32
	var a3, ai, a4, aj, y, ak, z, al, a5, a6, a7, a8, am, A, an, B int32
	var ao, ap, a9, j, ba, C, aq, bb, ar, bc, as, at, bd, D, be, bf int32
	var bg, E, bh, bi, au, bj, av, F, aw, G, ax, bk, bl, bm, bn, ay int32
	var H, az, I, aA, aB, bo, k, bp, aC, aD, bq, aE, br, aF, aG, bs int32
	var aH, bt, aI, l, bu, J, bv, n, aJ, o, bw, aK, bx, c, aL, aM int32
	var p, aN, aO, aP, q, aQ, aR int32
	_, _ = a7, bm
	aS = m.G0
	e = aS - 16
	m.G0 = e
	b = Fn2349(m, l1, 19718664)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	d = -1
	if b == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if r == 19618264 {
		goto k
	}
	K = 19618264
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if s != 0 {
		goto q
	}
	t = r
r:
	if t != K {
		goto s
	}
	w = 1
l:
	if w != 0 {
		goto k
	}
	f = b
b:
	W = l1 + 12
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	if h == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+72)))
	if aY != 2397 {
		goto t
	}
	x = Fn2343(m, l1, 19719824, 0, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	if x != 0 {
		ac = x
		goto m
	}
	Z = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if aa == Z {
		ab = Z
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = a0
u:
	if ab == 0 {
		goto n
	}
	c = d
a:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = aL
	aM = l1 + 12
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	if p == aL {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
d:
	aP = l1 + 24
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto e
	}
	Fn2323(m, q)
	a = m.M
e:
	m.G0 = e + 16
	return c
k:
	R = 8
	S = *(*int32)(unsafe.Add(a, uint32(b+R)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S+R))))
	if aU&32 != 0 {
		T = 0
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	T = aV
v:
	if T == l1 {
		goto w
	}
	f = b
	goto b
f:
	w = v
	goto l
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if O < 1 {
		v = N
		goto f
	}
	u = s + 16
	P = O
x:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if aT == K {
		goto y
	}
	Q = P + -1
	if Q == 0 {
		v = N
		goto f
	}
	u = u + 4
	P = Q
	goto x
z:
	v = 0
	goto f
s:
	L = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if L != 0 {
		t = L
		goto r
	}
	goto z
y:
	w = 1
	goto l
w:
	aW = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if aW != 2396 {
		f = b
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		f = g
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		f = g
		goto b
	}
	Fn2323(m, b)
	a = m.M
	f = g
	goto b
m:
	ad = l1 + 24
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	if i == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	ag = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if ah < ag {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if a3 != 0 {
		goto A
	}
	y = ag
	ak = 0
B:
	z = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	al = z + y
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if al <= a5 {
		j = z
		goto o
	}
	if z < y^1073741823 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = Fn1228(m, a6)
	a = m.M
	c = d
	goto a
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = a2
	goto m
t:
	a1 = Fn2340(m, l1, 19719824, e+12)
	a = m.M
	if a1 < 0 {
		c = d
		goto a
	}
	goto n
h:
	E = 0
	bh = Fn6265(m, l0, l1, l2, E)
	a = m.M
	if bh < E {
		c = d
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if bi != 0 {
		goto D
	}
	F = 1
	aw = E
E:
	G = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ax = G + F
	bk = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if ax <= bk {
		k = G
		goto p
	}
	if G < F^1073741823 {
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = Fn1228(m, bl)
	a = m.M
	c = d
	goto a
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	a4 = base.B2i32(ai == -1)
	if ai == -1 {
		goto G
	}
	aj = 2
H:
	y = aj
	ak = a4
	goto B
G:
	aj = 11
	goto H
o:
	ba = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	C = ba + 16
	if ak == 0 {
		at = j
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = j
	aq = C + j
	bb = -2
	*(*uint8)(unsafe.Add(a, uint32(aq)+8)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(aq))) = -72340172838076674
	ar = l1 + 36
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bc + 9
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = as
I:
	bd = 128
	*(*uint8)(unsafe.Add(a, uint32(C+at))) = uint8(bd)
	D = l1 + 36
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*uint8)(unsafe.Add(a, uint32(C+be+1))) = uint8(ah)
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 2
	bg = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if bg < 4 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = 1
	goto h
C:
	a8 = base.I32_div_s(al, int32(2))
	am = a8 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = am
	A = l1 + 32
	an = Fn816(m, A, am)
	a = m.M
	if -1 < an {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	Fn2323(m, B)
	a = m.M
i:
	if an < 0 {
		c = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	j = a9
	goto o
D:
	au = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bj = base.B2i32(au == -1)
	if au == -1 {
		goto J
	}
	av = 1
K:
	F = av
	aw = bj
	goto E
J:
	av = 10
	goto K
p:
	bp = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aC = bp + 16
	if aw == 0 {
		aG = k
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = k
	aD = aC + k
	bq = -2
	*(*uint8)(unsafe.Add(a, uint32(aD)+8)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(aD))) = -72340172838076674
	aE = l1 + 36
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = br + 9
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = aF
L:
	bs = 46
	*(*uint8)(unsafe.Add(a, uint32(aC+aG))) = uint8(bs)
	aH = l1 + 36
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bt + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	l = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if bu == l {
		c = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if J == -1 {
		c = l
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	n = bv + J
	aJ = n + 16
	o = aI - J + -9
	if uint32(o) < 4 {
		goto M
	}
	bw = 149
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(n+21))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+17))) = o
N:
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = -1
	c = l
	goto a
F:
	bn = base.I32_div_s(ax, int32(2))
	ay = bn * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = ay
	H = l1 + 32
	az = Fn816(m, H, ay)
	a = m.M
	if -1 < az {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aB
	if aB != 0 {
		goto j
	}
	Fn2323(m, I)
	a = m.M
j:
	if az < 0 {
		c = d
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	k = bo
	goto p
M:
	if o == 0 {
		goto O
	}
	base.MemoryCopy(m, aJ, n+25, o)
O:
	aK = l1 + 36
	bx = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bx + -9
	goto N
}
func Fn6341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, d, aO, n, N, aP, o, aQ, w, aR, O, P, x, Q, R, aS int32
	var y, aT, S, aU, aV, aW, aX, z, A, aY, aZ, T, a0, j, b, a1 int32
	var a2, U, V, e, a3, a4, W, X, a5, a6, Y, B, Z, aa, ab, C int32
	var ac, D, a7, E, ad, a8, k, ae, a9, af, F, ba, bb, ag, c, ah int32
	var f, bc, bd, be, G, ai, bf, bg, bh, bi, l, bj, bk, bl, p, bm int32
	var aj, ak, al, am, bn, H, I, an, bo, q, ao, ap, bp, aq, r, ar int32
	var bq, as, br, at, au, bs, bt, bu, s, av, J, bv, t, aw, ax, ay int32
	var bw, az, aA, aB, aC, bx, by, bz, bA, bB, K, aD, i, u, aE, L int32
	var bC, v, aF, aG, aH, bD, aI, aJ, aK, aL, bE, bF, bG, bH, aM int32
	var g, bI, h int64
	_, _, _, _, _, _ = aX, a2, a4, bd, bB, bH
	aN = m.G0
	d = aN - 16
	m.G0 = d
	if l1 != 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aO, 16924901)
	a = m.M
a:
	aM = -1
o:
	m.G0 = d + 16
	return aM
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = 19861988
	aP = m.G0
	o = aP - 16
	m.G0 = o
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if aQ&2 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if w == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if aR == N {
		z = w
		goto g
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(n+172)))
	P = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if P < 2 {
		goto f
	}
	x = O + 20
	Q = P + -1
q:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(R+85))))
	if aS&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(R+448)))
	if y == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aT == N {
		z = y
		goto g
	}
h:
	S = Q + -1
	if S != 0 {
		x = x + 4
		Q = S
		goto q
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = Fn4454(m, aW, 16899538, o)
	a = m.M
	z = aV
g:
	m.G0 = o + 16
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+68)))
	if A != aZ {
		goto r
	}
	T = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	j = *(*int32)(unsafe.Add(a, uint32(a0+T)))
	b = Fn2579(m, 16)
	a = m.M
	if b != 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = Fn1228(m, a1)
	a = m.M
	goto a
i:
	Fn2582(m, b)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = Fn1228(m, bG)
	a = m.M
	goto a
c:
	aD = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	if i == 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if u+-1 < 0 {
		aI = u
		goto u
	}
	aE = u
	L = u<<3 + -8
v:
	bC = *(*int32)(unsafe.Add(a, uint32(i+12)))
	v = *(*int32)(unsafe.Add(a, uint32(bC+L)))
	if v == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto d
	}
	Fn2323(m, v)
	a = m.M
d:
	aH = aE + -1
	if 0 < aH {
		aE = aH
		L = L + -8
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aI = bD
u:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aJ
	aK = i + 12
	aL = aI << 3
	if aL == aJ {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aK)))
	base.MemoryFill(m, bE, int32(0), aL)
w:
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	Fn2582(m, bF)
	a = m.M
	Fn2582(m, i)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	aM = 0
	goto o
r:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if bb&32 == 0 {
		goto x
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	c = Fn2579(m, 16)
	a = m.M
	if c == ag {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 7
	ah = 8
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = ah
	f = Fn2579(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	if f != 0 {
		goto z
	}
	Fn2582(m, c)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = Fn1228(m, bc)
	a = m.M
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(b))) = 7
	U = 8
	*(*int32)(unsafe.Add(a, uint32(b+U))) = U
	V = b + 12
	e = Fn2579(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	if e == 0 {
		Fn2582(m, b)
		a = m.M
		a3 = *(*int32)(unsafe.Add(a, _consts[0]))
		a4 = Fn1228(m, a3)
		a = m.M
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	bI = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	W = 8
	X = j + W
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(b+W))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn2582(m, a6)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(uint32(Y) < 268435456) {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
		goto i
	}
	B = Fn2579(m, Y<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = B
	if B == 0 {
		goto i
	}
	Z = j + 8
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto A
	}
	af = B
	F = 0
B:
	if F == 0 {
		K = b
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	base.MemoryCopy(m, af, ba, F)
	K = b
	goto c
A:
	ab = 0
	C = ab
	ac = ab
	D = aa
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	E = *(*int32)(unsafe.Add(a, uint32(a7+C)))
	if E == 0 {
		k = D
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		k = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	k = a8
j:
	ae = ac + 1
	if uint32(ae) < uint32(k) {
		C = C + 8
		ac = ae
		D = k
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	af = a9
	F = k << 3
	goto B
x:
	bz = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = Fn4454(m, bA, 16823965, d)
	a = m.M
	goto a
z:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f))) = h
D:
	be = Fn1938(m, l1, d+12, d+8, d+4, 0)
	a = m.M
	if be == 0 {
		K = c
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = 4
	bf = *(*int32)(unsafe.Add(a, uint32(G+ai)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if bg&ai == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if bh == 2 {
		goto F
	}
E:
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bi, 16820616)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if s+-1 < 0 {
		az = s
		goto G
	}
	av = s
	J = s<<3 + -8
H:
	bv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	t = *(*int32)(unsafe.Add(a, uint32(bv+J)))
	if t == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto e
	}
	Fn2323(m, t)
	a = m.M
e:
	ay = av + -1
	if 0 < ay {
		av = ay
		J = J + -8
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = bw
G:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aA
	aB = c + 12
	aC = az << 3
	if aC == aA {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	base.MemoryFill(m, bx, int32(0), aC)
I:
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn2582(m, by)
	a = m.M
	Fn2582(m, c)
	a = m.M
	goto a
F:
	l = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if l != 0 {
		goto J
	}
	Fn4503(m, 16937622, 714)
	a = m.M
l:
	aq = -1
K:
	r = aq
m:
	if r != -1 {
		au = r
		goto L
	}
	ar = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if as == ar {
		at = ar
		goto M
	}
	br = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = br
M:
	if at != 0 {
		goto k
	}
	au = -1
L:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+20)))
	bu = Fn6295(m, c, bt, au)
	a = m.M
	if -1 < bu {
		goto D
	}
	goto k
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&1 == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, bl, 16928100)
		a = m.M
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if !(15 < uint32(p)) {
		bm = *(*int32)(unsafe.Add(a, uint32(l+12)))
		r = bm * (1 - p&3)
		goto m
	}
	aj = 3
	ak = int32(uint32(p) >> (uint(aj) % 32))
	al = p & aj
	am = ak<<2 + l
	bn = *(*int32)(unsafe.Add(a, uint32(am+8)))
	H = bn
	I = am + 4
	an = ak + -1
N:
	if 3 < uint32(H) {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	q = bo | H<<30
	ao = an + -1
	if 0 < ao {
		H = q
		I = I + -4
		an = ao
		goto N
	}
	if q < 0 {
		goto O
	}
	r = q * (1 - al)
	goto m
b:
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bp, 16800745)
	a = m.M
	goto l
O:
	if uint32(al) < 2 {
		goto b
	}
	ap = -2147483648
	if q == ap {
		aq = ap
		goto K
	}
	goto b
	goto b
}
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a1, j, a2, s, G, k, R, S, T, a3, t, a4, n, a5, U, H int32
	var V, a6, a7, I, b, u, a8, p, v, W, a9, ba, bb, l, bc, bd int32
	var be, bf, bg, bh, bi, w, X, Y, f, Z, aa, bj, ab, ac, q, ad int32
	var x, ae, af, y, ag, ah, ai, aj, bk, bl, ak, bm, e, J, al, am int32
	var o, an, K, g, bn, ao, h, ap, bo, aq, ar, z, bp, L, A, as int32
	var at, B, au, av, aw, bq, ax, br, ay, az, aA, aB, bs, c, C, aC int32
	var bt, bu, bv, aD, bw, r, bx, aE, N, D, by, aF, bz, aG, O, E int32
	var bA, aH, F, bB, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, P, bC, aU, bD, aV, aW, aX, aY, Q, aZ, a0, i int32
	_ = bh
	a1 = m.G0
	j = a1 - 16
	m.G0 = j
	if l4 == 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	G = a2
l:
	k = 0
	R = Fn4625(m, l2, l3, k, l4, 19867048, k, k, k, k, j+12)
	a = m.M
	if R == k {
		i = k
		goto a
	}
	S = R
	T = G
w:
	if l3 == 0-T {
		t = 19619644
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	t = a3
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	n = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 != a5 {
		goto y
	}
	U = n + 20
	H = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		b = H
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	I = a6
z:
	if I != 0 {
		b = I
		goto m
	}
	i = 0
a:
	m.G0 = j + 16
	return i
v:
	s = 0
	if l2 == s {
		G = s
		goto l
	}
	if l3 == 0 {
		S = l2
		T = s
		goto w
	}
	G = s
	goto l
m:
	if t == 0 {
		goto A
	}
	if t != 19619644 {
		goto B
	}
A:
	u = 0
	a8 = m.G0
	p = a8 - 16
	m.G0 = p
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == u {
		goto C
	}
	l = Fn2348(m, b, 16848220)
	a = m.M
	if l != 0 {
		goto D
	}
	f = 0
c:
	m.G0 = p + 16
	if f == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 != bj {
		goto e
	}
	ab = n + 24
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto E
	}
	q = ac
F:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	x = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if x == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	if af != 0 {
		goto g
	}
	Fn2323(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if y == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ah
	if ah != 0 {
		goto h
	}
	Fn2323(m, y)
	a = m.M
h:
	Fn2582(m, q)
	a = m.M
	if ad != 0 {
		q = ad
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto n
	}
	Fn2323(m, b)
	a = m.M
n:
	P = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aU == P {
		aV = P
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = bD
G:
	if aV != 0 {
		goto H
	}
	aW = 19619644
I:
	i = aW
	goto a
y:
	a7 = Fn2348(m, l0, 16905471)
	a = m.M
	I = a7
	goto z
J:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	Q = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		i = Q
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		i = Q
		goto a
	}
	Fn2323(m, b)
	a = m.M
	i = Q
	goto a
B:
	ai = 16849342
	aj = Fn9540(m, ai)
	a = m.M
	if -1 < aj {
		goto K
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bl, 16876201)
	a = m.M
	e = bk
L:
	if e != 0 {
		goto M
	}
	J = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		i = J
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		i = J
		goto a
	}
	Fn2323(m, b)
	a = m.M
	i = J
	goto a
C:
	W = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if W == 0 {
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if a9 != 0 {
		f = 0
		goto c
	}
N:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, v, bb, 16896653)
	a = m.M
	f = ba
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	bc = Fn2373(m, l)
	a = m.M
	if bc != 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = Fn4459(m, v, bg, 16904163, p)
	a = m.M
	w = bf
P:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		f = w
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		f = w
		goto c
	}
	Fn2323(m, l)
	a = m.M
	f = w
	goto c
O:
	bi = Fn910(m, v, l, u, u)
	a = m.M
	w = bi
	goto P
M:
	o = Fn591(m, t)
	a = m.M
	if o == 0 {
		goto J
	}
	an = Fn592(m, o)
	a = m.M
	if an == 0 {
		goto d
	}
	K = n + 24
	g = an
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 != bn {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao == 0 {
		goto p
	}
	h = ao
R:
	ap = h + 8
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = Fn2344(m, g, bo, 2)
	a = m.M
	if aq < 0 {
		goto p
	}
	if aq != 0 {
		goto S
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if ar != 0 {
		h = ar
		goto R
	}
p:
	aw = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if ax == aw {
		ay = aw
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = br
T:
	if ay == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto q
	}
	Fn2323(m, o)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
	goto e
K:
	ak = 0
	bm = Fn3308(m, ai, aj, 1, ak, ak)
	a = m.M
	e = bm
	goto L
i:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	bs = m.G0
	c = bs - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == aB {
		goto U
	}
	if e != 0 {
		goto V
	}
U:
	aC = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if aC == 0 {
		goto W
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if bt != 0 {
		d = 0
		goto b
	}
W:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, C, bv, 16896653)
	a = m.M
	d = bu
b:
	m.G0 = c + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto r
	}
	Fn2323(m, g)
	a = m.M
r:
	if d == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto s
	}
	Fn2323(m, d)
	a = m.M
s:
	aN = Fn592(m, o)
	a = m.M
	if aN != 0 {
		g = aN
		goto Q
	}
	goto d
S:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if bp != h {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = z
X:
	L = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if L == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = z
Y:
	if z == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = L
Z:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(ap)))
	if A == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto j
	}
	Fn2323(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if B == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto k
	}
	Fn2323(m, B)
	a = m.M
k:
	Fn2582(m, h)
	a = m.M
	goto i
V:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b | aD
	bw = Fn2368(m, C, c+12, e, c+8)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if -1 < bw {
		goto aa
	}
	if r&1 != 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	Fn2323(m, r)
	a = m.M
t:
	N = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D&1 != 0 {
		d = N
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		d = N
		goto b
	}
	Fn2323(m, D)
	a = m.M
	d = N
	goto b
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	aG = -2
	O = Fn922(m, C, bz&aG, r&aG, j)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E&1 != 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	aH = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto u
	}
	Fn2323(m, E)
	a = m.M
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F&1 != 0 {
		d = O
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	aI = bB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI != 0 {
		d = O
		goto b
	}
	Fn2323(m, F)
	a = m.M
	d = O
	goto b
H:
	aW = P
	goto I
}
func Fn6659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a2, b, a3, aa, x, o, ab, ac, i, ad, a4, a5, ae, af, ag int32
	var ah, ai, D, aj, E, y, ak, F, al, a6, a7, G, am, an, ao, ap int32
	var H, aq, ar, a8, a9, j, k, z, I, p, as, ba, bb, bc, e, at int32
	var q, bd, au, av, A, aw, ax, ay, az, r, aA, aB, aC, be, J, f int32
	var aD, aE, aF, bf, bg, bh, K, bi, c, L, bj, bk, aG, N, s, l int32
	var t, O, aH, aI, bl, aJ, bm, aK, P, bn, bo, aL, bp, aM, u, h int32
	var aN, aO, bq, br, aP, aQ, aR, Q, bs, bt, bu, v, R, S, bv, bw int32
	var aS, n, w, aT, aU, B, T, U, aV, bx, V, aW, W, aX, aY, by int32
	var aZ, a0, C, bz, a1, X, bA, bB, Y, bC, d, bD, bE int32
	var g int64
	_ = bg
	Z = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	if l3 == Z {
		aa = Z
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aa = a3
m:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	if l1 == x {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		i = l1
		goto n
	}
c:
	o = 0
	ab = 1
	ac = Fn4625(m, l1, l2, o, l3, 19870016, ab, ab, o, o, b+96)
	a = m.M
	if ac == o {
		d = o
		goto a
	}
	i = ac
n:
	ad = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = Fn524(m, a4, b+48, ad)
	a = m.M
	if a5 != 0 {
		d = ad
		goto a
	}
	ae = aa + l2
	af = ae + -1
	if af != 0 {
		goto o
	}
	ag = 1
	j = ag
	k = ag
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as != 0 {
		goto p
	}
	e = 17564672
q:
	at = 2
	q = 3
	bd = base.I32_div_u_s(z+at, q)
	au = 0
	av = base.I32_div_s(z, q)
	A = z - av*q
	aw = q - A
	if uint32(aw) < uint32(q) {
		goto r
	}
	ax = au - A
s:
	ay = base.I32_div_u_s(ax<<2&252, int32(3))
	if j != 0 {
		goto t
	}
	az = ay
u:
	r = bd<<(uint(at)%32) - az
	if p == 0 {
		J = r
		f = p
		goto d
	}
	if r == 0 {
		J = r
		f = p
		goto d
	}
	aA = 4
	if uint32(aA) < uint32(p) {
		goto v
	}
	aB = aA
w:
	aC = aB & -4
	be = base.I32_div_u_s(r+-1, aC)
	J = be + r
	f = aC
d:
	aD = J + base.B2i32(k != 0)
	if -1 < aD {
		goto x
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aF == 19619052 {
		goto e
	}
	bf = Fn2866(m, aF, 19619052)
	a = m.M
	if bf != 0 {
		goto e
	}
	bg = Fn4492(m)
	a = m.M
	K = 0
y:
	if K == 0 {
		d = aE
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn4467(m, bi, 16981723)
	a = m.M
	d = aE
a:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bD == 0 {
		goto z
	}
	Fn519(m, b+48)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bE == 0 {
		goto A
	}
	Fn519(m, b)
	a = m.M
A:
	m.G0 = b + 128
	return d
o:
	ah = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ah != 0 {
		goto B
	}
	E = af
	y = 1
C:
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ak == 0 {
		an = E
		goto f
	}
	F = 0
	al = Fn1806(m, ak, b+44, 4, 31)
	a = m.M
	if al < F {
		G = F
		goto g
	}
	if uint32(al) < 5 {
		G = 1
		goto g
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a7, 16800829)
	a = m.M
	G = a6
g:
	if G == 0 {
		d = F
		goto a
	}
	am = E + -1
	if am != 0 {
		an = am
		goto f
	}
	j = y
	k = 1
	goto b
B:
	ai = 0
	D = Fn2345(m, ah)
	a = m.M
	if D < ai {
		d = ai
		goto a
	}
	aj = ae + -2
	if aj != 0 {
		E = aj
		y = D
		goto C
	}
	j = D
	k = 1
	goto b
f:
	ao = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if ao != 0 {
		goto D
	}
	aq = 1
E:
	ar = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	a9 = Fn524(m, a8, b, ar)
	a = m.M
	if a9 != 0 {
		d = ar
		goto a
	}
	j = y
	k = aq
	goto b
D:
	ap = 0
	H = Fn2345(m, ao)
	a = m.M
	if H < ap {
		d = ap
		goto a
	}
	if uint32(an) < 2 {
		j = y
		k = H
		goto b
	}
	aq = H
	goto E
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ba == 64 {
		e = as
		goto q
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bc, 16981767)
	a = m.M
	d = bb
	goto a
r:
	ax = aw
	goto s
t:
	az = au
	goto u
v:
	aB = p
	goto w
x:
	c = Fn774(m, aD, 0)
	a = m.M
	if c != 0 {
		goto F
	}
	d = 0
	goto a
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = bh
	goto y
F:
	L = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if L == 0 {
		aG = c
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bj == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L+20)))
	N = bk
H:
	s = I + (z - A)
	if uint32(s) <= uint32(I) {
		goto I
	}
	l = N
	t = I
J:
	O = 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t+O))))
	aI = 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(t+aI))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aJ)>>(uint(O)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bm)
	aK = bl << 8
	P = 63
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aK|aJ<<16)>>12)&P))))
	*(*uint8)(unsafe.Add(a, uint32(l+aI))) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aK|aH)>>6)&P))))
	*(*uint8)(unsafe.Add(a, uint32(l+O))) = uint8(bo)
	aL = 3
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e+aH&P))))
	*(*uint8)(unsafe.Add(a, uint32(l+aL))) = uint8(bp)
	aM = t + aL
	if uint32(aM) < uint32(s) {
		l = l + 4
		t = aM
		goto J
	}
I:
	if j != 0 {
		goto K
	}
	u = 0
L:
	h = N + av<<2
	switch A + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		v = h
	}
i:
	if u == 0 {
		R = v
		goto O
	}
	if u == 0 {
		goto P
	}
	base.MemoryFill(m, v, int32(61), u)
P:
	R = v + u
O:
	if f == 0 {
		C = R
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if S == 0 {
		aS = c
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bv == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S+20)))
	n = bw
S:
	w = R - n
	if uint32(w) <= uint32(f) {
		a0 = w
		goto T
	}
	aT = base.I32_div_u_s(w+-1, f)
	aU = aT + w
	B = aT * f
	if B == 0 {
		goto k
	}
	T = w - B
	U = n + aU - T
	aV = n + B
	if T == 0 {
		goto U
	}
	base.MemoryCopy(m, U, aV, T)
U:
	bx = 10
	*(*uint8)(unsafe.Add(a, uint32(U+-1))) = uint8(bx)
	if B == f {
		goto k
	}
	V = 0 - f
	aW = U
	W = aV + V
V:
	aX = aW + V
	aY = aX + -1
	if f == 0 {
		goto W
	}
	base.MemoryCopy(m, aY, W, f)
W:
	by = 10
	*(*uint8)(unsafe.Add(a, uint32(aX+-2))) = uint8(by)
	aZ = W + V
	if aZ != n {
		aW = aY
		W = aZ
		goto V
	}
k:
	a0 = aU
T:
	C = n + a0
Q:
	if k == 0 {
		a1 = C
		goto X
	}
	bz = 10
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bz)
	a1 = C + 1
X:
	X = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if X == 0 {
		Y = c
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bA == 0 {
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(X+20)))
	Y = bB
l:
	bC = Fn776(m, c, a1-Y)
	a = m.M
	d = bC
	goto a
h:
	N = aG
	goto H
G:
	aG = L + 16
	goto h
K:
	u = ay
	goto L
N:
	aP = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s+aP))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Q = 2
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aR)>>(uint(Q)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aQ|aR<<8)>>4)&63))))
	*(*uint8)(unsafe.Add(a, uint32(h+aP))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+aQ<<(uint(Q)%32)&60))))
	*(*uint8)(unsafe.Add(a, uint32(h+Q))) = uint8(bu)
	v = h + 3
	goto i
M:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aO = 2
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aN)>>(uint(aO)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e+aN<<4&48))))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(br)
	v = h + aO
	goto i
j:
	n = aS
	goto S
R:
	aS = S + 16
	goto j
Y:
	Y = X + 16
	goto l
}
func Fn6663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, aL, b, aM, Y, y, n, Z, aa, o, ab, aN, aO, ac, ad, ae int32
	var af, C, ag, ah, D, ai, aj, ak, aP, aQ, E, al, aR, aS, p, q int32
	var am, k, an, aT, aU, aV, c, F, ao, i, ap, aW, G, aX, r, e int32
	var aq, ar, aY, aZ, a0, H, a1, d, I, a2, a3, as, J, j, K, L int32
	var at, N, au, s, t, av, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, aw, ax, ay, h, z, u, az, bf, aA, bg, O, v, w, bh, bi int32
	var aB, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, A, P, bu, bv int32
	var aC, l, x, aD, aE, B, Q, R, aF, bw, S, aG, T, aH, aI, bx int32
	var aJ, aK, U, V, by, bz, W, bA, f, bB, bC int32
	var g int64
	_ = aZ
	X = 0
	aL = m.G0
	b = aL - 112
	m.G0 = b
	if l3 == X {
		Y = X
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	Y = aM
o:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	if l1 == y {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		o = l1
		goto p
	}
c:
	n = 0
	Z = 1
	aa = Fn4625(m, l1, l2, n, l3, 19870344, Z, Z, n, n, b+96)
	a = m.M
	if aa == n {
		f = n
		goto a
	}
	o = aa
p:
	ab = 0
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = Fn524(m, aN, b+48, ab)
	a = m.M
	if aO != 0 {
		f = ab
		goto a
	}
	ac = Y + l2
	ad = ac + -1
	if ad != 0 {
		goto q
	}
	p = 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an != 0 {
		goto r
	}
	c = 17565568
s:
	F = int32(uint32(q+3)>>2) * 5
	if p != 0 {
		i = F
		goto d
	}
	ao = base.I32_rem_s(q, int32(4))
	if ao == 0 {
		i = F
		goto d
	}
	i = ao + F + -4
d:
	if k != 0 {
		goto t
	}
	r = i
	e = k
e:
	if -1 < r {
		goto u
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ar == 19619052 {
		goto f
	}
	aY = Fn2866(m, ar, 19619052)
	a = m.M
	if aY != 0 {
		goto f
	}
	aZ = Fn4492(m)
	a = m.M
	H = 0
v:
	if H == 0 {
		f = aq
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn4467(m, a1, 16981373)
	a = m.M
	f = aq
a:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bB == 0 {
		goto w
	}
	Fn519(m, b+48)
	a = m.M
w:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bC == 0 {
		goto x
	}
	Fn519(m, b)
	a = m.M
x:
	m.G0 = b + 112
	return f
q:
	ae = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ae != 0 {
		goto y
	}
	ah = ad
	D = 0
z:
	ai = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ai == 0 {
		goto g
	}
	aj = 0
	ak = Fn1806(m, ai, b+44, 4, 31)
	a = m.M
	if ak < aj {
		E = aj
		goto h
	}
	if uint32(ak) < 5 {
		E = 1
		goto h
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aQ, 16800829)
	a = m.M
	E = aP
h:
	if E != 0 {
		goto A
	}
	f = 0
	goto a
y:
	af = 0
	C = Fn2345(m, ae)
	a = m.M
	if C < af {
		f = af
		goto a
	}
	ag = ac + -2
	if ag == 0 {
		p = C
		goto b
	}
	ah = ag
	D = C
	goto z
g:
	al = 0
	aR = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aS = Fn524(m, aR, b, al)
	a = m.M
	if aS != 0 {
		f = al
		goto a
	}
	p = D
	goto b
A:
	if uint32(ah) < 2 {
		p = D
		goto b
	}
	goto g
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT == 85 {
		c = an
		goto s
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aV, 16981398)
	a = m.M
	f = aU
	goto a
t:
	if i == 0 {
		r = i
		e = k
		goto e
	}
	ap = 5
	if uint32(k) < uint32(ap) {
		G = ap
		goto B
	}
	aW = base.I32_rem_u_s(k, int32(5))
	G = k - aW
B:
	aX = base.I32_div_u_s(i+-1, G)
	r = aX + i
	e = G
	goto e
u:
	d = Fn774(m, r, 0)
	a = m.M
	if d != 0 {
		goto C
	}
	f = 0
	goto a
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = a0
	goto v
C:
	I = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if I == 0 {
		as = d
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if a2 == 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I+20)))
	J = a3
E:
	if q < 4 {
		h = J
		z = am
		u = q
		goto F
	}
	j = J
	K = am
	L = q
G:
	at = 4
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	au = 8
	s = int32(uint32((N^base.I32_rotr(N, int32(16)))&-16711936)>>(uint(au)%32)) ^ base.I32_rotr(N, au)
	t = 85
	av = base.I32_div_u_s(s, t)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(s-av*t)))))
	*(*uint8)(unsafe.Add(a, uint32(j+at))) = uint8(a4)
	a5 = base.I32_rem_u_s(av, t)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+a5))))
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(a6)
	a7 = base.I32_div_u_s(s, int32(7225))
	a8 = base.I32_rem_u_s(a7, t)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+a8))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(a9)
	ba = base.I32_div_u_s(s, int32(614125))
	bb = base.I32_rem_u_s(ba, t)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+bb))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(bc)
	bd = base.I32_div_u_s(s, int32(52200625))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+bd))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(be)
	aw = K + at
	ax = L + -4
	ay = j + 5
	if 7 < uint32(L) {
		j = ay
		K = aw
		L = ax
		goto G
	}
	h = ay
	z = aw
	u = ax
F:
	if u < 1 {
		A = h
		goto H
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if u != 1 {
		goto I
	}
	O = az << 16
j:
	v = O << 8
	if p != 0 {
		goto J
	}
	w = u + 1
K:
	if uint32(w) < 5 {
		goto L
	}
	bh = base.I32_rem_u_s(v, int32(85))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+bh))))
	*(*uint8)(unsafe.Add(a, uint32(h+4))) = uint8(bi)
M:
	aB = 85
	bj = base.I32_div_u_s(v, aB)
	bk = base.I32_rem_u_s(bj, aB)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+bk))))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(bl)
N:
	bm = base.I32_div_u_s(v, int32(7225))
	bn = base.I32_rem_u_s(bm, int32(85))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+bn))))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(bo)
O:
	bp = base.I32_div_u_s(v, int32(614125))
	bq = base.I32_rem_u_s(bp, int32(85))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+bq))))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(br)
	bs = base.I32_div_u_s(v, int32(52200625))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+bs))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bt)
	A = h + w
H:
	if r == 0 {
		U = A
		goto k
	}
	if e == 0 {
		U = A
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if P == 0 {
		aC = d
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if bu == 0 {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P+20)))
	l = bv
Q:
	x = A - l
	if uint32(x) <= uint32(e) {
		aK = x
		goto R
	}
	aD = base.I32_div_u_s(x+-1, e)
	aE = aD + x
	B = aD * e
	if B == 0 {
		goto m
	}
	Q = x - B
	R = l + aE - Q
	aF = l + B
	if Q == 0 {
		goto S
	}
	base.MemoryCopy(m, R, aF, Q)
S:
	bw = 10
	*(*uint8)(unsafe.Add(a, uint32(R+-1))) = uint8(bw)
	if B == e {
		goto m
	}
	S = 0 - e
	aG = R
	T = aF + S
T:
	aH = aG + S
	aI = aH + -1
	if e == 0 {
		goto U
	}
	base.MemoryCopy(m, aI, T, e)
U:
	bx = 10
	*(*uint8)(unsafe.Add(a, uint32(aH+-2))) = uint8(bx)
	aJ = T + S
	if aJ != l {
		aG = aI
		T = aJ
		goto T
	}
m:
	aK = aE
R:
	U = l + aK
k:
	V = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if V == 0 {
		W = d
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if by == 0 {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, uint32(V+20)))
	W = bz
n:
	bA = Fn776(m, d, U-W)
	a = m.M
	f = bA
	goto a
i:
	J = as
	goto E
D:
	as = I + 16
	goto i
I:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	aA = bf<<8 | az<<16
	if uint32(u) < 3 {
		O = aA
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	O = aA | bg
	goto j
W:
	if uint32(w) < 3 {
		goto O
	}
	goto N
L:
	if w != 4 {
		goto W
	}
	goto M
J:
	w = 5
	goto K
l:
	l = aC
	goto Q
P:
	aC = P + 16
	goto l
V:
	W = V + 16
	goto n
}
func Fn6773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, ad, n, q, k, z, o, r, s, g, A, ae, af, l, B int32
	var ag, ah, ai, h, aj, ak, al, C, i, am, an, D, ao, E, F, ap int32
	var j, f, G, H, I, aq, J, K, L, ar, as, d, t, N, at, c int32
	var au, O, p, u, P, Q, R, v, S, av, aw, ax, ay, az, T, aA int32
	var U, aB, aC, aD, aE, aF, aG, aH, V, aI, aJ, aK, aL, aM, aN, aO int32
	var W, aP, aQ, aR, aS, X, aT, Y, aU, aV, aW, aX, Z, w, aY, aZ int32
	var a0, a1, a2, a3, a4, x, a5, a6, a7, a8, a9, ba, bb, y, aa, ab int32
	var e int32
	var bc, bd int64
	_, _, _, _, _, _, _ = af, ah, as, aM, aO, a9, bb
	ac = m.G0
	b = ac - 128
	m.G0 = b
	if l3 == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = l2 + ad + -1
f:
	k = 0
	z = Fn4625(m, l1, l2, k, l3, 19875340, 1, 3, k, k, b+28)
	a = m.M
	if z == k {
		e = k
		goto b
	}
	o = z
	r = q
p:
	if r == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if g == 0 {
		goto g
	}
	if r != 1 {
		goto g
	}
q:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A == 19619052 {
		goto h
	}
	ae = Fn2866(m, A, 19619052)
	a = m.M
	if ae != 0 {
		goto h
	}
	af = Fn4492(m)
	a = m.M
i:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ak, 17028699)
	a = m.M
	e = aj
b:
	m.G0 = b + 128
	return e
o:
	n = l2 + -1
	if l1 == 0 {
		q = n
		goto f
	}
	if uint32(n) < 3 {
		o = l1
		r = n
		goto p
	}
	q = n
	goto f
r:
	al = m.G0
	C = 16
	i = al - C
	m.G0 = i
	am = *(*int32)(unsafe.Add(a, uint32(l+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&C == 0 {
		goto j
	}
	D = Fn3381(m, l)
	a = m.M
	if D == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	E = Fn4724(m, ao, D)
	a = m.M
	if E != 0 {
		d = E
		goto c
	}
	F = 12
	ap = *(*int32)(unsafe.Add(a, uint32(h+F)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	j = 0
	f = Fn920(m, ap, i+F, -2147483647, j)
	a = m.M
	if f == j {
		d = j
		goto c
	}
	G = Fn3381(m, f)
	a = m.M
	if G != 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		d = j
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		d = j
		goto c
	}
	Fn2323(m, f)
	a = m.M
	d = j
c:
	m.G0 = i + 16
	if d != 0 {
		goto t
	}
	e = 0
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(o+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B == 19619052 {
		goto l
	}
	ag = Fn2866(m, B, 19619052)
	a = m.M
	if ag != 0 {
		goto l
	}
	ah = Fn4492(m)
	a = m.M
	h = 0
u:
	if l != 0 {
		goto r
	}
	goto i
h:
	goto i
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = ai
	goto u
t:
	t = 0
	N = *(*int32)(unsafe.Add(a, uint32(h+8)))
	at = *(*int32)(unsafe.Add(a, uint32(N+152)))
	c = m.T0[at].(func(*base.Module, int32, int32) int32)(m, N, t)
	a = m.M
	if c == t {
		e = t
		goto b
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = -1
	O = c + 12
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	u = *(*int32)(unsafe.Add(a, uint32(d+24)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
v:
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	if p == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	v = 16
	S = 4
	av = *(*int32)(unsafe.Add(a, uint32(d+S)))
	*(*int32)(unsafe.Add(a, uint32(c+v))) = av
	bc = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(c+20))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d+v)))
	*(*int64)(unsafe.Add(a, uint32(c+28))) = bd
	aw = *(*int32)(unsafe.Add(a, uint32(s+S)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&v == 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ay, 16880272)
	a = m.M
a:
	y = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		e = y
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		e = y
		goto b
	}
	Fn2323(m, c)
	a = m.M
	e = y
	goto b
k:
	d = 0
	goto c
j:
	ar = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	as = Fn4454(m, ar, 16956931, i)
	a = m.M
	goto k
s:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	J = Fn4724(m, aq, G)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto m
	}
	Fn2323(m, f)
	a = m.M
m:
	if J != 0 {
		d = J
		goto c
	}
	goto j
x:
	e = c
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(s+4)))
	T = *(*int32)(unsafe.Add(a, uint32(az+80)))
	if T != 0 {
		goto y
	}
	U = 0
z:
	if U == 0 {
		aB = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, aB, 16928316)
		a = m.M
		goto a
	}
	aC = Fn524(m, s, b+84, 0)
	a = m.M
	if aC == -1 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD < 2 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn4467(m, aE, 16863129)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	goto a
y:
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	U = base.B2i32(aA != 0)
	goto z
A:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	V = Fn8854(m, aF, aH, aG, b+40)
	a = m.M
	switch V {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	aN = *(*int32)(unsafe.Add(a, _consts[61]))
	aO = Fn4454(m, aN, 16783680, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 0
	Fn519(m, b+84)
	a = m.M
	goto a
B:
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = W
	Fn519(m, b+84)
	a = m.M
	if W == 0 {
		goto a
	}
	if g != 0 {
		goto G
	}
	e = c
	goto b
F:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = Fn1228(m, aL)
	a = m.M
	goto d
E:
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aK, 16931598)
	a = m.M
	goto d
D:
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aJ, 16874680)
	a = m.M
	goto d
C:
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aI, 16867246)
	a = m.M
	goto d
G:
	if g == 19619644 {
		e = c
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if aQ&16 != 0 {
		aR = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, aR, 16880272)
		a = m.M
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aS+80)))
	if X != 0 {
		goto H
	}
	Y = 0
I:
	if Y == 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, aU, 16928316)
		a = m.M
		goto a
	}
	aV = Fn524(m, g, b+40, 0)
	a = m.M
	if aV == -1 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW < 2 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn4467(m, aX, 16863129)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	goto a
H:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = base.B2i32(aT != 0)
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Z < 2049 {
		goto K
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, w)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a1 = Fn8857(m, aY, aZ, a0)
	a = m.M
	if w != 0 {
		goto L
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn519(m, b+40)
	a = m.M
	switch x {
	case 0:
		goto x
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	ba = *(*int32)(unsafe.Add(a, _consts[61]))
	bb = Fn4454(m, ba, 16783680, b+16)
	a = m.M
	goto a
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4 = Fn8857(m, a2, a3, Z)
	a = m.M
	x = a4
	goto n
Q:
	x = a1
	goto n
L:
	Fn5299(m, w)
	a = m.M
	goto Q
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = Fn1228(m, a8)
	a = m.M
	goto a
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a7, 16931598)
	a = m.M
	goto a
N:
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a6, 16874680)
	a = m.M
	goto a
M:
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a5, 16867246)
	a = m.M
	goto a
}
func Fn7019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, g, au, av, aw, f, b, h, z, ax, A, r, ay, d, B, C int32
	var az, aA, D, aB, aC, aD, s, E, F, aE, j, G, n, H, I, J int32
	var K, t, L, aF, u, aG, N, e, O, aH, v, P, Q, aI, R, k int32
	var S, o, T, U, V, W, aJ, X, w, aK, Y, i, Z, aa, ab, ac int32
	var ad, ae, af, ag, p, ah, ai, aj, ak, al, q, aL, aM, aN, aO, aP int32
	var am, aQ, an, ao, x, aR, y, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, ap, aq, a6, ar, l, as, c int32
	_ = aD
	at = m.G0
	g = at - 48
	m.G0 = g
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != 0 {
		goto q
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aw, 16929156)
	a = m.M
	c = av
a:
	m.G0 = g + 48
	return c
q:
	f = 0
	b = Fn2348(m, l1, 16932780)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 65536
	z = g + 32
	ax = m.G0
	A = 16
	r = ax - A
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn910(m, ay, b, 16874214, z)
	a = m.M
	m.G0 = r + A
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if B == 19646544 {
		goto r
	}
	if B != 19575216 {
		i = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if C != 0 {
		j = d
		G = C
		goto e
	}
	i = d
d:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto b
	}
	aj = i
s:
	Fn2323(m, aj)
	a = m.M
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	q = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(h+72)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+36)))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, aL, 17038680, q, 1)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if am == q {
		an = q
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = aQ
t:
	if an != 0 {
		c = q
		goto a
	}
	if aO != 0 {
		goto u
	}
	ao = 0
	x = l0 + 8
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	y = h + 72
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+24)))
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+32)))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, aZ)
	a = m.M
	Fn7017(m, h, aU, aY, a2, ao)
	a = m.M
	c = ao
	goto a
g:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto b
	}
	aj = p
	goto s
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		c = f
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		c = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = f
	goto a
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		c = f
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		c = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = f
	goto a
i:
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
e:
	n = Fn7015(m, h, l0, j+16, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 65536
	t = 16
	L = g + t
	aF = m.G0
	u = aF - t
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	N = Fn910(m, aG, b, 16874214, L)
	a = m.M
	m.G0 = u + t
	if N == 0 {
		goto c
	}
	e = N
v:
	O = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if O != 19646544 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aH == 0 {
		p = e
		goto g
	}
	v = Fn3357(m, e, 16980459, 16806747)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	if v == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	k = v
	S = aI
x:
	o = Fn7015(m, h, l0, k+16, S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	Fn2323(m, k)
	a = m.M
m:
	if o == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto n
	}
	Fn2323(m, o)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = 65536
	aJ = m.G0
	X = 16
	w = aJ - X
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn910(m, aK, b, 16874214, g)
	a = m.M
	m.G0 = w + X
	if Y != 0 {
		e = Y
		goto v
	}
	goto c
r:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		p = d
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = 16980459
	aB = *(*int32)(unsafe.Add(a, uint32(h+72)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+84)))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, aA, D)
	a = m.M
	s = Fn3357(m, d, D, 16806747)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto o
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
o:
	if s == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s+8)))
	j = s
	G = aE
	goto e
w:
	if O != 19575216 {
		i = e
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if R == 0 {
		i = e
		goto d
	}
	k = e
	S = R
	goto x
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if a4 != a5 {
		c = 19619644
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = aq
	if aq != 0 {
		goto p
	}
	Fn2323(m, 19619644)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ar = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	if ar != 0 {
		goto y
	}
	l = 19619644
z:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	c = l
	goto a
y:
	l = ar
	goto z
}
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bv, b, E, bw, F, bx, G, by, bz, ap, bA, aq, bB, bC, bD, bE int32
	var bF, l, bG, H, q, bH, bI, bJ, bK, ar, bL, I, J, as, at, bM int32
	var bN, au, av, bO, bP, aw, r, bQ, bR, s, bS, bT, bU, bV, bW, bX int32
	var t, bY, bZ, b0, b1, b2, b3, ax, K, ay, b4, b5, L, b6, b7, n int32
	var N, az, b8, b9, ca, cb, cc, cd, O, ce, o, cf, P, Q, aA, cg int32
	var ch, R, ci, cj, p, S, aB, ck, cl, cm, cn, co, cp, T, aC, U int32
	var cq, cr, V, W, f, aD, u, v, cs, ct, aE, d, aF, aG, aH, cu int32
	var aI, aJ, aK, aL, aM, X, aN, cv, aO, cw, g, Y, aP, w, x, cx int32
	var cy, aQ, h, aR, aS, aT, aU, Z, aV, cz, aW, cA, aX, aY, aa, ab int32
	var ac, cB, aZ, ad, a0, ae, cC, cD, y, z, cE, cF, a1, i, a2, a3 int32
	var a4, a5, af, a6, cG, a7, cH, e, cI, cJ, a8, a9, ba, cK, cL, bb int32
	var bc, bd, cM, be, ag, bf, bg, c int32
	var bh, ah, bi, bj, bk, cN, bl, j, bm, ai, A, aj, bn, k, bo, bp int64
	var ak, al, cO, bq, am, B, an, br, C, D, ao, bs, bt, bu, cP int64
	_, _, _ = bE, bN, cr
	bv = m.G0
	b = bv - 48
	m.G0 = b
	if uint32(l2) < 2 {
		goto y
	}
	E = 0
	bw = Fn4626(m, 16868462, l2, E, 1)
	a = m.M
	if bw == E {
		c = E
		goto a
	}
y:
	if 0 < l2 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -1
A:
	q = 0
	al = 0
j:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bH == 0 {
		goto B
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4467(m, bJ, 16861887)
	a = m.M
	c = bI
a:
	m.G0 = b + 48
	return c
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -1
	if F == 19619644 {
		goto A
	}
	bx = Fn5436(m, b+24, F, 3, 1000000)
	a = m.M
	if -1 < bx {
		goto C
	}
	G = 0
	by = *(*int32)(unsafe.Add(a, _consts[4]))
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if ap == G {
		aq = G
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bA
D:
	bB = Fn4470(m, aq, by)
	a = m.M
	if bB == 0 {
		c = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	bE = Fn4454(m, bD, 16953321, b)
	a = m.M
	c = bC
	goto a
C:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = 1000000000
	bi = base.I64_div_s(bh, ah)
	bj = bh - bi*ah
	bk = bj >> 63
	*(*int64)(unsafe.Add(a, uint32(b+8))) = bk + bi
	cN = bk&ah + bj
	*(*uint32)(unsafe.Add(a, uint32(b+16))) = uint32(cN)
	bl = 0
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if !(bl <= j) {
		q = 0
		al = bl
		goto j
	}
	bF = m.G0
	l = bF - 16
	m.G0 = l
	bG = Fn9177(m, 19551284, l)
	a = m.M
	if bG != 0 {
		k = 0
		goto c
	}
	bm = 9223372036854775807
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(ai+9223372036) < 18446744073 {
		goto E
	}
	A = ai>>63 ^ bm
F:
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = base.I64_extend_i32_s(H)
	if H < 1 {
		goto G
	}
	if A <= aj^9223372036854775807 {
		goto d
	}
	k = bm
c:
	if j < 1 {
		goto H
	}
	bo = 9223372036854775807
	if k <= j^bo {
		goto e
	}
	ak = bo
k:
	m.G0 = l + 16
	q = b + 8
	al = ak
	goto j
E:
	A = ai * 1000000000
	goto F
d:
	k = A + aj
	goto c
G:
	if H == 0 {
		goto d
	}
	bn = int64(-9223372036854775807 - 1)
	if A < bn-aj {
		k = bn
		goto c
	}
	goto d
e:
	ak = k + j
	goto k
H:
	if j == 0 {
		goto e
	}
	bp = int64(-9223372036854775807 - 1)
	if k < bp-j {
		ak = bp
		goto k
	}
	goto e
B:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bK != 0 {
		goto l
	}
	ar = 8
	bL = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	I = *(*int32)(unsafe.Add(a, uint32(bL+ar)))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = I
	J = l0 + 20
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 268435455 < uint32(I) {
		goto I
	}
	at = Fn2581(m, as, I<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = at
	if at != 0 {
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, uint32(J))) = as
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = Fn1228(m, bM)
	a = m.M
	c = 0
	goto a
l:
	ax = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, K)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ay
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	L = Fn9291(m, b4, b5, q, ay)
	a = m.M
	if K != 0 {
		goto K
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	av = l0 + 8
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	bP = Fn1938(m, bO, b+44, b+40, b+36, au)
	a = m.M
	if bP == 0 {
		goto L
	}
	aw = l0 + 20
	r = 4
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bR = m.G0
	s = bR - 16
	m.G0 = s
	bS = Fn1789(m, bQ, s+12)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bT == 0 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bU, 16876685)
	a = m.M
N:
	m.G0 = s + 16
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(bV+r+-4))) = bS
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bX = m.G0
	t = bX - 16
	m.G0 = t
	bY = Fn1789(m, bW, t+12)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bZ == 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, b0, 16876685)
	a = m.M
O:
	m.G0 = t + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*uint16)(unsafe.Add(a, uint32(b1+r))) = uint16(bY)
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	b3 = Fn1938(m, b2, b+44, b+40, b+36, 0)
	a = m.M
	if b3 != 0 {
		r = r + 8
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	goto l
P:
	b6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b6 != 27 {
		goto Q
	}
	b7 = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	N = n + 12
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if az&16 == b7 {
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b8 & -17
	Fn4587(m, n)
	a = m.M
R:
	if az&8 == 0 {
		goto m
	}
	b9 = Fn4669(m, n)
	a = m.M
	if 0 <= b9 {
		goto m
	}
	O = -1
n:
	if O != 0 {
		V = L
		goto o
	}
S:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if cO < 0 {
		goto T
	}
	ce = m.G0
	o = ce - 16
	m.G0 = o
	cf = Fn9177(m, 19551284, o)
	a = m.M
	if cf != 0 {
		C = 0
		goto f
	}
	bq = 9223372036854775807
	am = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(am+9223372036) < 18446744073 {
		goto U
	}
	B = am>>63 ^ bq
V:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = base.I64_extend_i32_s(P)
	if P < 1 {
		goto W
	}
	if B <= an^9223372036854775807 {
		goto g
	}
	C = bq
f:
	m.G0 = o + 16
	D = al - C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	if D < 0 {
		goto X
	}
	ao = 1000000000
	bs = base.I64_div_s(D, ao)
	bt = D - bs*ao
	bu = bt >> 63
	*(*int64)(unsafe.Add(a, uint32(b+8))) = bu + bs
	cP = bu&ao + bt
	*(*uint32)(unsafe.Add(a, uint32(b+16))) = uint32(cP)
T:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, Q)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = aA
	cg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = Fn9291(m, cg, ch, q, aA)
	a = m.M
	if Q != 0 {
		goto Y
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn5299(m, K)
	a = m.M
	goto P
Z:
	if f == 0 {
		goto p
	}
	aY = 0
	aa = l0 + 20
	ab = aY
	ac = aY
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(aa)))
	aZ = ab
	ad = ab << 3
ab:
	a0 = aZ + 1
	ae = ad + 8
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cB+6+ad))))
	if cC == 0 {
		aZ = a0
		ad = ae
		goto ab
	}
	cD = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	if z == cD {
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107]))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108]))) = cF + -1
	Fn2386(m, z)
	a = m.M
	i = z
ad:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	base.MemoryFill(m, i+16, int32(0), int32(8))
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+3836)))
	a4 = a3 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	af = i + -8
	*(*int32)(unsafe.Add(a, uint32(a5))) = af
	a6 = i + -4
	cG = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 | cG&3
	a7 = a2 + 3824
	cH = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cH + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4))) = af
	e = i
ae:
	if e == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+ae+-8)))
	a8 = Fn1784(m, cJ)
	a = m.M
	if a8 != 0 {
		goto af
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba == 0 {
		goto h
	}
b:
	ag = 0
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		c = ag
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		c = ag
		goto a
	}
	Fn2323(m, g)
	a = m.M
	c = ag
	goto a
X:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = Y
	aP = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	if x == aP {
		goto ag
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39]))) = cy + -1
	Fn2386(m, x)
	a = m.M
	h = x
ah:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+3836)))
	aT = aS + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	Z = h + -8
	*(*int32)(unsafe.Add(a, uint32(aU))) = Z
	aV = h + -4
	cz = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU | cz&3
	*(*int32)(unsafe.Add(a, uint32(h+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Y
	aW = aR + 3824
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cA + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS
	*(*int32)(unsafe.Add(a, uint32(aT))) = Z
	aX = h
ai:
	c = aX
	goto a
i:
	if -1 < f {
		goto aj
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	g = 0
q:
	if g != 0 {
		goto Z
	}
	c = 0
	goto a
o:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = W
	if V < W {
		c = W
		goto a
	}
	f = V
	goto i
r:
	U = 0
	cq = *(*int32)(unsafe.Add(a, _consts[96]))
	cr = Fn4495(m, cq, U, U)
	a = m.M
	c = U
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	if -1 < L {
		f = L
		goto i
	}
	goto r
m:
	ca = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cb = Fn5362(m)
	a = m.M
	if cb == 0 {
		goto s
	}
	cc = Fn5336(m)
	a = m.M
	if ca != cc {
		goto s
	}
	cd = Fn7546(m, n)
	a = m.M
	if !(0 <= cd) {
		O = -1
		goto n
	}
s:
	O = 0
	goto n
ak:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = aC
	if R < aC {
		goto r
	}
	f = R
	goto i
U:
	B = am * 1000000000
	goto V
g:
	C = B + an
	goto f
W:
	if P == 0 {
		goto g
	}
	br = int64(-9223372036854775807 - 1)
	if B < br-an {
		C = br
		goto f
	}
	goto g
al:
	ci = *(*int32)(unsafe.Add(a, _consts[26]))
	if ci != 27 {
		goto ak
	}
	cj = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	S = p + 12
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if aB&16 == cj {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ck & -17
	Fn4587(m, p)
	a = m.M
am:
	if aB&8 == 0 {
		goto t
	}
	cl = Fn4669(m, p)
	a = m.M
	if 0 <= cl {
		goto t
	}
	T = -1
u:
	if T != 0 {
		V = R
		goto o
	}
	goto S
Y:
	Fn5299(m, Q)
	a = m.M
	goto al
t:
	cm = *(*int32)(unsafe.Add(a, uint32(p+8)))
	cn = Fn5362(m)
	a = m.M
	if cn == 0 {
		goto v
	}
	co = Fn5336(m)
	a = m.M
	if cm != co {
		goto v
	}
	cp = Fn7546(m, p)
	a = m.M
	if !(0 <= cp) {
		T = -1
		goto u
	}
v:
	T = 0
	goto u
aj:
	aD = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	if v == aD {
		goto an
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38]))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39]))) = ct + -1
	Fn2386(m, v)
	a = m.M
	d = v
ao:
	if f != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
aq:
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	X = d + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = X
	aN = d + -4
	cv = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | cv&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = f
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	aO = aJ + 3824
	cw = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cw + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
	g = d
	goto q
w:
	g = aI
	goto q
an:
	aE = Fn4588(m, 19608672)
	a = m.M
	if aE == 0 {
		aI = aD
		goto w
	}
	d = aE
	goto ao
ap:
	aF = Fn2580(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aF
	if aF != 0 {
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto x
	}
	Fn2323(m, d)
	a = m.M
x:
	cu = Fn4493(m)
	a = m.M
	aI = cu
	goto w
ar:
	aX = aP
	goto ai
ag:
	aQ = Fn4588(m, 19608672)
	a = m.M
	if aQ == 0 {
		goto ar
	}
	h = aQ
	goto ah
p:
	c = g
	goto a
as:
	e = 0
	goto ae
ac:
	a1 = Fn4590(m, 19637168, 2)
	a = m.M
	if a1 != 0 {
		i = a1
		goto ad
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bb
	cM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(cM+ac<<2))) = e
	be = ac + 1
	if be != f {
		ab = a0
		ac = be
		goto aa
	}
	goto p
h:
	Fn2323(m, e)
	a = m.M
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a8
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK+ae+-2))))
	bb = Fn1784(m, cL)
	a = m.M
	if bb != 0 {
		goto at
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn7285(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, x, y, z, d, A, B, C, e, D, E, F, f, G, H int32
	var I, g, J, K, L, h, N, O, P, i, Q, R, S, j, T, U int32
	var V, k, W, X, Y, l, Z, aa, ab, n, ac, ad, ae, o, af, ag int32
	var ah, p, ai, aj, ak, q, al, am, an, r, ao, ap, aq, s, ar, as int32
	var at, t, au, av, aw, u, ax, ay, aG, az, aA, v, aB, aC, aD, w int32
	var aE, aF int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = y
			if y != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	z = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = B
			if B != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	C = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = E
			if E != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	F = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = H
			if H != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	I = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = K
			if K != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	L = b + 68
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(L))) = 0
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
	P = b + 40
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(P))) = 0
		Q = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = R
			if R != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	S = b + 36
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = U
			if U != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	V = b + 64
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(V))) = 0
		W = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = X
			if X != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	Y = b + 52
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Y))) = 0
		Z = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aa
			if aa != 0 {
			} else {
				Fn2323(m, l)
				a = m.M
			}
		}
	}
	ab = b + 56
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ab))) = 0
		ac = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ad
			if ad != 0 {
			} else {
				Fn2323(m, n)
				a = m.M
			}
		}
	}
	ae = b + 60
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ae))) = 0
		af = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ag
			if ag != 0 {
			} else {
				Fn2323(m, o)
				a = m.M
			}
		}
	}
	ah = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ah))) = 0
		ai = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ai {
		} else {
			aj = ai + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aj
			if aj != 0 {
			} else {
				Fn2323(m, p)
				a = m.M
			}
		}
	}
	ak = b + 44
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ak))) = 0
		al = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = am
			if am != 0 {
			} else {
				Fn2323(m, q)
				a = m.M
			}
		}
	}
	an = b + 24
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(an))) = 0
		ao = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = ap
			if ap != 0 {
			} else {
				Fn2323(m, r)
				a = m.M
			}
		}
	}
	aq = b + 28
	s = *(*int32)(unsafe.Add(a, uint32(aq)))
	if s == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aq))) = 0
		ar = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = as
			if as != 0 {
			} else {
				Fn2323(m, s)
				a = m.M
			}
		}
	}
	at = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	if t == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(at))) = 0
		au = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < au {
		} else {
			av = au + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = av
			if av != 0 {
			} else {
				Fn2323(m, t)
				a = m.M
			}
		}
	}
	aw = b + 20
	u = *(*int32)(unsafe.Add(a, uint32(aw)))
	if u == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aw))) = 0
		ax = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < ax {
		} else {
			ay = ax + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = ay
			if ay != 0 {
			} else {
				Fn2323(m, u)
				a = m.M
			}
		}
	}
	aG = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = az + 804
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	if v == aG {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aA))) = 0
		aB = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aB {
		} else {
			aC = aB + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aC
			if aC != 0 {
			} else {
				Fn2323(m, v)
				a = m.M
			}
		}
	}
	aD = az + 808
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	if w == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aD))) = 0
		aE = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = aF
			if aF != 0 {
			} else {
				Fn2323(m, w)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cf, al, x, aI, aJ, aK, cg, ch, ci, am, l, aL, cj, aM, aN, aO int32
	var aP, N, aQ, aR, O, aS, P, aT, aU, b, o, ck, Q, R, cl, cm int32
	var y, cn, aV, S, aW, aX, p, co, aY, aZ, an, ao, a0, z, h, a1 int32
	var a2, cp, T, U, cq, cr, A, cs, a3, V, a4, a5, q, ct, a6, a7 int32
	var ap, aq, a8, B, cu, r, a9, cv, cw, ba, bb, bc, W, bd, be, n int32
	var cx, X, Y, cy, cz, C, cA, bf, Z, bg, bh, s, cB, bi, bj, ar int32
	var as, bk, D, cC, aa, ab, cD, cE, E, cF, bl, ac, bm, bn, t, cG int32
	var bo, bp, at, au, bq, F, br, ad, ae, cH, cI, bs, g, bt, bu, bv int32
	var cJ, bw, bx, by, bz, bA, av, bB, cK, bC, cL, c, bD, bE, bF, d int32
	var aw, bG, i, bH, bI, cM, f, bJ, cN, bK, cO, cP, cQ, bL, cR, bM int32
	var ax, cS, cT, ay, bN, bO, bP, bQ, bR, bS, bT, bU, bV, j, cU, af int32
	var ag, cV, cW, G, cX, bW, ah, bX, bY, u, cY, bZ, b0, az, aA, b1 int32
	var H, cZ, b2, c0, aB, v, aC, c1, c2, c3, I, aD, b3, b4, c4, c5 int32
	var aE, J, b5, b6, k, c6, ai, aj, c7, c8, K, c9, b7, ak, b8, b9 int32
	var w, da, ca, cb, aF, aG, cc, L, aH, cd, ce, e int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cn, co, cs, ct, cA, cB, cF, cG, cX, cY, c9, da
	cf = m.G0
	al = cf - 16
	m.G0 = al
	if l2 == 0 {
		goto n
	}
	if l3 != 1 {
		goto n
	}
	if l4 == 0 {
		aK = l2
		goto B
	}
n:
	x = 0
	aI = 1
	aJ = Fn4625(m, l2, l3, x, l4, 19888188, aI, aI, x, x, al+12)
	a = m.M
	if aJ == x {
		e = x
		goto a
	}
	aK = aJ
B:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cg != 0 {
		goto C
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4467(m, ci, 16997917)
	a = m.M
	e = ch
a:
	m.G0 = al + 16
	return e
C:
	am = *(*int32)(unsafe.Add(a, uint32(aK)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != 0 {
		goto D
	}
	b = 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o != 0 {
		goto E
	}
	if 1029 < uint32(b+5) {
		goto F
	}
	z = b<<4 + 19674560
c:
	e = z
	goto a
D:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aL + 1
G:
	cj = Fn2344(m, l, am, 2)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto o
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto o
	}
	Fn2323(m, l)
	a = m.M
o:
	aO = 0
	switch cj + 1 {
	case 0:
		e = aO
		goto a
	default:
		b = aO
		goto b
	case 2:
	}
	aP = l0 + 12
	N = *(*int32)(unsafe.Add(a, uint32(aP)))
	if N == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aR
	if aR != 0 {
		goto k
	}
	Fn2323(m, N)
	a = m.M
k:
	O = 1
	aS = l0 + 16
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	if P == 0 {
		b = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		b = O
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aU
	if aU != 0 {
		b = O
		goto b
	}
	Fn2323(m, P)
	a = m.M
	b = O
	goto b
E:
	h = *(*int32)(unsafe.Add(a, uint32(o+8)))
	switch h {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if -1 < h {
		goto J
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
p:
	if c != 0 {
		goto K
	}
	e = 0
	goto a
F:
	if 2147483646 < uint32(b+1073741823) {
		goto L
	}
	ck = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	if R == ck {
		goto M
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17]))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18]))) = cm + -1
	Fn2386(m, R)
	a = m.M
	S = R
N:
	aW = b >> 31
	*(*int32)(unsafe.Add(a, uint32(S+12))) = b ^ aW - aW
	aX = 8
	*(*int32)(unsafe.Add(a, uint32(S+aX))) = int32(uint32(b)>>30)&2 | aX
	z = S
	goto c
L:
	p = Fn2589(m, 20)
	a = m.M
	if p != 0 {
		goto O
	}
	co = Fn4493(m)
	a = m.M
	z = 0
	goto c
M:
	y = Fn2589(m, 16)
	a = m.M
	if y == 0 {
		cn = Fn4493(m)
		a = m.M
		z = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19610276
	aV = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < aV {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = aV + 1
P:
	Fn2386(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 1
	S = y
	goto N
O:
	aY = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	aZ = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < aZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = aZ + 1
Q:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = int32(uint32(b)>>30)&2 | 16
	an = p + 12
	ao = b ^ aY - aY
R:
	*(*int32)(unsafe.Add(a, uint32(an))) = ao & 1073741823
	a0 = int32(uint32(ao) >> 30)
	if a0 != 0 {
		an = an + 4
		ao = a0
		goto R
	}
	z = p
	goto c
I:
	cu = *(*int32)(unsafe.Add(a, uint32(o+12)))
	r = *(*int32)(unsafe.Add(a, uint32(cu)))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a9 + 1
S:
	cv = *(*int32)(unsafe.Add(a, uint32(r+16)))
	cw = Fn2344(m, cv, am, 2)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto q
	}
	Fn2323(m, r)
	a = m.M
q:
	switch cw + 1 {
	case 0:
		e = 0
		goto a
	default:
	case 2:
		goto T
	}
	if 1029 < uint32(b+5) {
		goto U
	}
	F = b<<4 + 19674560
d:
	e = F
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto r
	}
	Fn2323(m, o)
	a = m.M
r:
	if 1029 < uint32(b+5) {
		goto V
	}
	B = b<<4 + 19674560
e:
	e = B
	goto a
V:
	if 2147483646 < uint32(b+1073741823) {
		goto W
	}
	cp = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	if U == cp {
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17]))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18]))) = cr + -1
	Fn2386(m, U)
	a = m.M
	V = U
Y:
	a4 = b >> 31
	*(*int32)(unsafe.Add(a, uint32(V+12))) = b ^ a4 - a4
	a5 = 8
	*(*int32)(unsafe.Add(a, uint32(V+a5))) = int32(uint32(b)>>30)&2 | a5
	B = V
	goto e
W:
	q = Fn2589(m, 20)
	a = m.M
	if q != 0 {
		goto Z
	}
	ct = Fn4493(m)
	a = m.M
	B = 0
	goto e
X:
	A = Fn2589(m, 16)
	a = m.M
	if A == 0 {
		cs = Fn4493(m)
		a = m.M
		B = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 19610276
	a3 = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < a3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = a3 + 1
aa:
	Fn2386(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+8))) = 1
	V = A
	goto Y
Z:
	a6 = b >> 31
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19610276
	a7 = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < a7 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = a7 + 1
ab:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = int32(uint32(b)>>30)&2 | 16
	ap = q + 12
	aq = b ^ a6 - a6
ac:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq & 1073741823
	a8 = int32(uint32(aq) >> 30)
	if a8 != 0 {
		ap = ap + 4
		aq = a8
		goto ac
	}
	B = q
	goto e
T:
	bc = l0 + 20
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = be
	if be != 0 {
		goto l
	}
	Fn2323(m, W)
	a = m.M
l:
	n = b + 1
	if 1029 < uint32(b+6) {
		goto ad
	}
	D = n<<4 + 19674560
f:
	e = D
	goto a
ad:
	if 2147483646 < uint32(b+1073741824) {
		goto ae
	}
	cx = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	if Y == cx {
		goto af
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18]))) = cz + -1
	Fn2386(m, Y)
	a = m.M
	Z = Y
ag:
	bg = n >> 31
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = n ^ bg - bg
	bh = 8
	*(*int32)(unsafe.Add(a, uint32(Z+bh))) = int32(uint32(n)>>30)&2 | bh
	D = Z
	goto f
ae:
	s = Fn2589(m, 20)
	a = m.M
	if s != 0 {
		goto ah
	}
	cB = Fn4493(m)
	a = m.M
	D = 0
	goto f
af:
	C = Fn2589(m, 16)
	a = m.M
	if C == 0 {
		cA = Fn4493(m)
		a = m.M
		D = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 19610276
	bf = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < bf {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = bf + 1
ai:
	Fn2386(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = 1
	Z = C
	goto ag
ah:
	bi = n >> 31
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19610276
	bj = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < bj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = bj + 1
aj:
	Fn2386(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+8))) = int32(uint32(n)>>30)&2 | 16
	ar = s + 12
	as = n ^ bi - bi
ak:
	*(*int32)(unsafe.Add(a, uint32(ar))) = as & 1073741823
	bk = int32(uint32(as) >> 30)
	if bk != 0 {
		ar = ar + 4
		as = bk
		goto ak
	}
	D = s
	goto f
U:
	if 2147483646 < uint32(b+1073741823) {
		goto al
	}
	cC = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	if ab == cC {
		goto am
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17]))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18]))) = cE + -1
	Fn2386(m, ab)
	a = m.M
	ac = ab
an:
	bm = b >> 31
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = b ^ bm - bm
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(ac+bn))) = int32(uint32(b)>>30)&2 | bn
	F = ac
	goto d
al:
	t = Fn2589(m, 20)
	a = m.M
	if t != 0 {
		goto ao
	}
	cG = Fn4493(m)
	a = m.M
	F = 0
	goto d
am:
	E = Fn2589(m, 16)
	a = m.M
	if E == 0 {
		cF = Fn4493(m)
		a = m.M
		F = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 19610276
	bl = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < bl {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = bl + 1
ap:
	Fn2386(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 1
	ac = E
	goto an
ao:
	bo = b >> 31
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19610276
	bp = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < bp {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = bp + 1
aq:
	Fn2386(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+8))) = int32(uint32(b)>>30)&2 | 16
	at = t + 12
	au = b ^ bo - bo
ar:
	*(*int32)(unsafe.Add(a, uint32(at))) = au & 1073741823
	bq = int32(uint32(au) >> 30)
	if bq != 0 {
		at = at + 4
		au = bq
		goto ar
	}
	F = t
	goto d
K:
	bD = l0 + 20
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE == 0 {
		goto g
	}
	bF = 0
	d = bE
	aw = bF
	bG = -1
	i = bF
as:
	bH = bG + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bI <= bH {
		goto at
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	f = *(*int32)(unsafe.Add(a, uint32(cM+aw)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ + 1
au:
	cN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bK = Fn2344(m, cN, am, 2)
	a = m.M
	if bK != 0 {
		bN = bK
		goto s
	}
	if h <= i {
		goto av
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(cO+i<<2))) = f
	bQ = i + 1
aw:
	bR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bR != 0 {
		d = bR
		aw = aw + 4
		bG = bH
		i = bQ
		goto as
	}
g:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto t
	}
	Fn2323(m, c)
	a = m.M
t:
	j = h + b
	if 1029 < uint32(j+5) {
		goto ax
	}
	H = j<<4 + 19674560
h:
	e = H
	goto a
J:
	br = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38])))
	if ae == br {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38]))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[39]))) = cI + -1
	Fn2386(m, ae)
	a = m.M
	g = ae
az:
	if h != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
aB:
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	by = *(*int32)(unsafe.Add(a, uint32(bx+3836)))
	bz = by + 4
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	av = g + -8
	*(*int32)(unsafe.Add(a, uint32(bA))) = av
	bB = g + -4
	cK = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA | cK&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = h
	*(*int32)(unsafe.Add(a, uint32(g+8))) = h
	bC = bx + 3824
	cL = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cL + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = by
	*(*int32)(unsafe.Add(a, uint32(bz))) = av
	c = g
	goto p
u:
	c = bw
	goto p
ay:
	bs = Fn4588(m, 19608672)
	a = m.M
	if bs == 0 {
		bw = br
		goto u
	}
	g = bs
	goto az
aA:
	bt = Fn2580(m, h, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bt
	if bt != 0 {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto v
	}
	Fn2323(m, g)
	a = m.M
v:
	cJ = Fn4493(m)
	a = m.M
	bw = cJ
	goto u
w:
	aH = 0
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		e = aH
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		e = aH
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = aH
	goto a
aC:
	if i < h {
		goto aD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aB = cZ
	v = bI
aE:
	if aB == v {
		goto aF
	}
	aC = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+87))))
	if c2&2 != 0 {
		goto aG
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	J = -1
i:
	if J < 0 {
		goto w
	}
aF:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto x
	}
	Fn2323(m, c)
	a = m.M
x:
	k = v + b - aB
	if 1029 < uint32(k+5) {
		goto aH
	}
	L = k<<4 + 19674560
j:
	e = L
	goto a
at:
	if i != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
	goto g
s:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto y
	}
	Fn2323(m, f)
	a = m.M
y:
	if bN < 0 {
		goto w
	}
	bQ = i
	goto aw
av:
	if f == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+84)))
	if cQ&33554432 == 0 {
		goto z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bL + 1
aI:
	cR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bM = c + 8
	ax = *(*int32)(unsafe.Add(a, uint32(bM)))
	if cR <= ax {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ax + 1
	cS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(cS+ax<<2))) = f
	ay = 0
A:
	bN = ay
	goto s
z:
	Fn4503(m, 16937432, 569)
	a = m.M
	ay = -1
	goto A
aJ:
	cT = Fn1700(m, c, f)
	a = m.M
	ay = cT
	goto A
ax:
	if 2147483646 < uint32(j+1073741823) {
		goto aK
	}
	cU = 0
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	if ag == cU {
		goto aL
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[18]))) = cW + -1
	Fn2386(m, ag)
	a = m.M
	ah = ag
aM:
	bX = j >> 31
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = j ^ bX - bX
	bY = 8
	*(*int32)(unsafe.Add(a, uint32(ah+bY))) = int32(uint32(j)>>30)&2 | bY
	H = ah
	goto h
aK:
	u = Fn2589(m, 20)
	a = m.M
	if u != 0 {
		goto aN
	}
	cY = Fn4493(m)
	a = m.M
	H = 0
	goto h
aL:
	G = Fn2589(m, 16)
	a = m.M
	if G == 0 {
		cX = Fn4493(m)
		a = m.M
		H = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 19610276
	bW = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < bW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = bW + 1
aO:
	Fn2386(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 1
	ah = G
	goto aM
aN:
	bZ = j >> 31
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19610276
	b0 = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < b0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = b0 + 1
aP:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = int32(uint32(j)>>30)&2 | 16
	az = u + 12
	aA = j ^ bZ - bZ
aQ:
	*(*int32)(unsafe.Add(a, uint32(az))) = aA & 1073741823
	b1 = int32(uint32(aA) >> 30)
	if b1 != 0 {
		az = az + 4
		aA = b1
		goto aQ
	}
	H = u
	goto h
aD:
	b2 = 8
	*(*int32)(unsafe.Add(a, uint32(c+b2))) = i
	c0 = *(*int32)(unsafe.Add(a, uint32(d+b2)))
	aB = i
	v = c0
	goto aE
aG:
	if d != c {
		goto aR
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	I = Fn1703(m, d, 0, c3)
	a = m.M
	if I != 0 {
		goto aS
	}
	J = -1
	goto i
m:
	J = aE
	goto i
aR:
	if c != 0 {
		goto aT
	}
	c4 = Fn1708(m, d, aC, v, 0)
	a = m.M
	J = c4
	goto i
aS:
	aD = Fn1708(m, d, aC, v, I)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		aE = aD
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b4
	if b4 != 0 {
		aE = aD
		goto m
	}
	Fn2323(m, I)
	a = m.M
	J = aD
	goto i
aT:
	c5 = Fn1708(m, d, aC, v, c)
	a = m.M
	aE = c5
	goto m
aH:
	if 2147483646 < uint32(k+1073741823) {
		goto aU
	}
	c6 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[17])))
	if aj == c6 {
		goto aV
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[17]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18]))) = c8 + -1
	Fn2386(m, aj)
	a = m.M
	ak = aj
aW:
	b8 = k >> 31
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = k ^ b8 - b8
	b9 = 8
	*(*int32)(unsafe.Add(a, uint32(ak+b9))) = int32(uint32(k)>>30)&2 | b9
	L = ak
	goto j
aU:
	w = Fn2589(m, 20)
	a = m.M
	if w != 0 {
		goto aX
	}
	da = Fn4493(m)
	a = m.M
	L = 0
	goto j
aV:
	K = Fn2589(m, 16)
	a = m.M
	if K == 0 {
		c9 = Fn4493(m)
		a = m.M
		L = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 19610276
	b7 = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < b7 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = b7 + 1
aY:
	Fn2386(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K+8))) = 1
	ak = K
	goto aW
aX:
	ca = k >> 31
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19610276
	cb = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < cb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = cb + 1
aZ:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+8))) = int32(uint32(k)>>30)&2 | 16
	aF = w + 12
	aG = k ^ ca - ca
a0:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG & 1073741823
	cc = int32(uint32(aG) >> 30)
	if cc != 0 {
		aF = aF + 4
		aG = cc
		goto a0
	}
	L = w
	goto j
}
func Fn7408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, bA, ag, p, ah, h, bB, v, ai, aj, N, ak, al, O, am int32
	var an, P, q, r, ao, ap, aq, ar, Q, R, bC, g, bD, bE, bF, w int32
	var bG, as, at, au, av, bH, S, T, aw, bI, x, ax, ay, bJ, az, y int32
	var aA, aB, U, bK, aC, bL, aD, i, j, k, l, bM, bN, bO, bP, bQ int32
	var aE, bR, bS, aF, bT, bU, bV, bW, V, bX, bY, z, bZ, A, aG, aH int32
	var b0, b1, b2, b3, b4, b5, W, b6, b7, s, b8, b9, B, aI, aJ, ca int32
	var cb, cc, X, Y, aK, aL, aM, aN, aO, cd, C, ce, cf, cg, ch, D int32
	var ci, cj, ck, e, E, aP, aQ, cl, cm, cn, F, co, G, cp, aR, H int32
	var cq, Z, n, aS, aT, aU, aV, aa, aW, aX, aY, ab, aZ, a0, cr, t int32
	var a1, a2, cs, ct, a3, cu, cv, cw, cx, I, a4, a5, a6, cy, J, cz int32
	var a7, a8, cA, cB, cC, a9, cD, u, cE, ba, cF, bb, ac, K, cG, bc int32
	var L, bd, be, bf, cH, c int32
	var d, bg, o, bh, bi, bj, bk, cI, cJ, bl, cK, cL, ad, bm, bn, bo int64
	var bp, bq, br, ae, bs, bt, bu, bv, af, f, cM, bw, bx, by int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bX, b6, cc, cf, cj, cs, cu, cx, cy, cC, cF, cG
	bz = m.G0
	b = bz - 192
	m.G0 = b
	if l3 != 0 {
		goto x
	}
	ag = 0
y:
	if l3 != 0 {
		goto n
	}
	if l1 == 0 {
		goto n
	}
	if uint32(l2+-1) < 4 {
		h = l1
		goto z
	}
n:
	p = 0
	ah = Fn4625(m, l1, l2, p, l3, 19890120, 1, 4, p, p, b+32)
	a = m.M
	if ah == p {
		c = p
		goto a
	}
	h = ah
z:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	v = 100
	ai = ag + l2
	aj = ai + -1
	if aj != 0 {
		goto A
	}
	N = 0
	i = N
	j = N
	k = v
	l = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	bM = Fn5436(m, b+64, bB, 3, 1000000000)
	a = m.M
	if bM < 0 {
		c = 0
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+64))
	switch int32(3) {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	if d < 0 {
		goto E
	}
	bq = 1000
	br = base.I64_div_u_s(d, bq)
	f = br + base.I64_extend_i32_u(base.B2i32(d-br*bq != 0))
b:
	if 0 < f {
		goto F
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bO, 16984174)
	a = m.M
	c = bN
a:
	m.G0 = b + 192
	return c
x:
	bA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ag = bA
	goto y
A:
	ak = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ak != 0 {
		goto G
	}
	P = aj
	q = 0
H:
	r = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if r == 0 {
		ap = P
		goto o
	}
	ao = P + -1
	if ao != 0 {
		ap = ao
		goto o
	}
	i = r
	j = q
	k = v
	l = 0
	goto c
G:
	al = 0
	O = Fn2345(m, ak)
	a = m.M
	if O < al {
		c = al
		goto a
	}
	am = ai + -2
	if am != 0 {
		P = am
		q = O
		goto H
	}
	an = 0
	i = an
	j = O
	k = v
	l = an
	goto c
o:
	aq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aq != 0 {
		goto I
	}
	R = 0
J:
	bC = *(*int32)(unsafe.Add(a, uint32(h+16)))
	g = Fn509(m, bC)
	a = m.M
	if g == 0 {
		goto K
	}
	if g != 0 {
		goto L
	}
	Fn4503(m, 16937622, 714)
	a = m.M
p:
	az = -1
M:
	y = az
q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto r
	}
	Fn2323(m, g)
	a = m.M
r:
	if y != -1 {
		i = r
		j = q
		k = y
		l = R
		goto c
	}
K:
	U = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(bK+88)))
	if aC == U {
		aD = U
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bL
N:
	if aD != 0 {
		c = U
		goto a
	}
	i = r
	j = q
	k = -1
	l = R
	goto c
I:
	ar = 0
	Q = Fn2345(m, aq)
	a = m.M
	if Q < ar {
		c = ar
		goto a
	}
	if ap == 1 {
		i = r
		j = q
		k = v
		l = Q
		goto c
	}
	R = Q
	goto J
L:
	bD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&1 == 0 {
		bF = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, bF, 16928100)
		a = m.M
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(15 < uint32(w)) {
		bG = *(*int32)(unsafe.Add(a, uint32(g+12)))
		y = bG * (1 - w&3)
		goto q
	}
	as = 3
	at = int32(uint32(w) >> (uint(as) % 32))
	au = w & as
	av = at<<2 + g
	bH = *(*int32)(unsafe.Add(a, uint32(av+8)))
	S = bH
	T = av + 4
	aw = at + -1
O:
	if 3 < uint32(S) {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	x = bI | S<<30
	ax = aw + -1
	if 0 < ax {
		S = x
		T = T + -4
		aw = ax
		goto O
	}
	if x < 0 {
		goto P
	}
	y = x * (1 - au)
	goto q
f:
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bJ, 16800745)
	a = m.M
	goto p
P:
	if uint32(au) < 2 {
		goto f
	}
	ay = -2147483648
	if x == ay {
		az = ay
		goto M
	}
	goto f
F:
	if 2147483647999999 < uint64(f) {
		goto Q
	}
	cM = *(*int64)(unsafe.Add(a, _consts[110]))
	if f <= cM {
		goto R
	}
Q:
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bP, 16905643)
	a = m.M
	c = 0
	goto a
g:
	f = af
	goto b
B:
	if d < 0 {
		goto S
	}
	cL = base.I64_div_u_s(d, int64(1000))
	f = cL
	goto b
C:
	if d < 0 {
		goto T
	}
	bk = 1000
	cI = base.I64_div_u_s(d, bk)
	cJ = base.I64_rem_u_s(d, bk)
	f = cI + base.I64_extend_i32_u(base.B2i32(cJ != 0))
	goto b
D:
	bg = 1000
	o = base.I64_div_s(d, bg)
	bh = d - o*bg
	bi = bh >> 63
	bj = bh ^ bi - bi
	if 500 < uint64(bj) {
		goto U
	}
	if o&1 == 0 {
		af = o
		goto g
	}
	if bj != 500 {
		af = o
		goto g
	}
U:
	if !(d < 0) {
		f = o + 1
		goto b
	}
	f = o + -1
	goto b
T:
	bl = 0
	cK = base.I64_div_u_s(bl-d, int64(1000))
	f = bl - cK
	goto b
S:
	ad = 0
	bm = ad - d
	bn = 1000
	bo = base.I64_div_u_s(bm, bn)
	if bm-bo*bn != ad {
		goto V
	}
	bp = ad
W:
	f = bp - bo
	goto b
V:
	bp = -1
	goto W
E:
	ae = 0
	bs = ae - d
	bt = 1000
	bu = base.I64_div_u_s(bs, bt)
	if bs-bu*bt != ae {
		goto X
	}
	bv = ae
Y:
	af = bv - bu
	goto g
X:
	bv = -1
	goto Y
R:
	bQ = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if aE == 0 {
		bR = 0
		bS = *(*int32)(unsafe.Add(a, _consts[61]))
		Fn4467(m, bS, 16890651)
		a = m.M
		c = bR
		goto a
	}
	aF = Fn7402(m, b+76)
	a = m.M
	if aF < 0 {
		c = bQ
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[111]))
	if bT != 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, _consts[112]))
	if bU != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if bV != 0 {
		goto Z
	}
	bW = 1
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(bW)
Z:
	V = 19666336
	bX = Fn9331(m, V)
	a = m.M
	bY = Fn9332(m, V, 19551284)
	a = m.M
	if bY != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = V
t:
	z = Fn2575(m, 1)
	a = m.M
	if z == 0 {
		goto aa
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bZ)
aa:
	*(*int32)(unsafe.Add(a, _consts[111])) = z
	if z != 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto h
	}
	Fn2323(m, A)
	a = m.M
h:
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = Fn1228(m, b0)
	a = m.M
	c = b1
	goto a
s:
	b2 = *(*int32)(unsafe.Add(a, _consts[115]))
	if b2 != 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[112]))
	if b3 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if b4 != 0 {
		goto ab
	}
	b5 = 1
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(b5)
ab:
	W = 19666336
	b6 = Fn9331(m, W)
	a = m.M
	b7 = Fn9332(m, W, 19551284)
	a = m.M
	if b7 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = W
v:
	s = Fn2575(m, 1)
	a = m.M
	if s == 0 {
		goto ac
	}
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b8)
ac:
	*(*int32)(unsafe.Add(a, _consts[115])) = s
	if s == 0 {
		goto ad
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[111]))
	if b9 != 0 {
		goto ae
	}
ad:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto i
	}
	Fn2323(m, B)
	a = m.M
i:
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = Fn1228(m, ca)
	a = m.M
	c = cb
	goto a
u:
	bw = 1000000
	bx = base.I64_div_u_s(f, bw)
	X = base.I32_wrap_i64(bx)
	Y = 60
	aK = base.I32_div_u_s(X, Y)
	aL = X - aK*Y
	aM = base.I32_div_u_s(X, int32(3600))
	aN = base.I32_rem_u_s(aK, Y)
	by = f - bx*bw
	if by == 0 {
		goto af
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(by)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	aO = 16
	cd = m.G0
	C = cd - aO
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b + aO
	ce = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cf = Fn9516(m, b+80, 100, 17038539, ce)
	a = m.M
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(b+179))) = uint8(cg)
	m.G0 = C + 16
ag:
	e = Fn2585(m, b+80)
	a = m.M
	if e != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2323(m, E)
	a = m.M
j:
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = Fn1228(m, cl)
	a = m.M
	c = cm
	goto a
ae:
	cc = Fn5057(m, s, -1, 0)
	a = m.M
	goto u
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	ch = m.G0
	D = ch - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	ci = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cj = Fn9516(m, b+80, 100, 17038511, ci)
	a = m.M
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(b+179))) = uint8(ck)
	m.G0 = D + 16
	goto ag
ah:
	if e&3 == 0 {
		n = e
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cn != 0 {
		goto ai
	}
	a1 = e - e
aj:
	a2 = *(*int32)(unsafe.Add(a, _consts[115]))
	if a2 == 0 {
		goto w
	}
	Fn5714(m, a2)
	a = m.M
	cs = 5660
	ct = *(*int32)(unsafe.Add(a, _consts[111]))
	a3 = 1
	cu = Fn5715(m, ct, a3)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn5714(m, cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, _consts[115]))
	cx = Fn5715(m, cw, a3)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[116]))
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto k
	}
	Fn2323(m, I)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, _consts[117]))
	if a6 == 0 {
		goto w
	}
	Fn2582(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
w:
	cy = 5616
	J = *(*int32)(unsafe.Add(a, _consts[116]))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[116])) = cz
	if J == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a8
	if a8 != 0 {
		goto l
	}
	Fn2323(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, _consts[118])) = j
	*(*int64)(unsafe.Add(a, _consts[119])) = f
	*(*int32)(unsafe.Add(a, _consts[120])) = aF
	cA = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	*(*int32)(unsafe.Add(a, _consts[121])) = k
	*(*int32)(unsafe.Add(a, _consts[122])) = a1
	*(*int32)(unsafe.Add(a, _consts[117])) = e
	*(*int32)(unsafe.Add(a, _consts[123])) = l
	*(*int32)(unsafe.Add(a, _consts[124])) = cA
	cB = *(*int32)(unsafe.Add(a, _consts[111]))
	cC = Fn5057(m, cB, -1, 0)
	a = m.M
	a9 = 0
	cD = m.G0
	u = cD - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a9
	cE = Fn5692(m, 3386, a9, u+12)
	a = m.M
	if cE != 0 {
		bb = -1
		goto ak
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cF = Fn9569(m, ba)
	a = m.M
	bb = ba
ak:
	m.G0 = u + 16
	if bb != -1 {
		c = 19619644
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[111]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cG = base.B2i32(K == 1)
	if K == 1 {
		goto al
	}
	bc = K
am:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bc)
	if K == 1 {
		goto an
	}
	Fn5083(m, ac)
	a = m.M
an:
	L = *(*int32)(unsafe.Add(a, _consts[116]))
	if L == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto m
	}
	Fn2323(m, L)
	a = m.M
m:
	Fn2582(m, e)
	a = m.M
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = bf
	cH = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4467(m, cH, 16932554)
	a = m.M
	c = bf
	goto a
e:
	a1 = t - e
	goto aj
d:
	aS = n + -5
	aT = n + -4
ao:
	aU = 4
	aV = aS + aU
	aa = aT + aU
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	aX = -2139062144
	if (16843008-aW|aW)&aX == aX {
		aS = aV
		aT = aa
		goto ao
	}
	aY = aV
	ab = aa
ap:
	aZ = 1
	a0 = aY + aZ
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cr != 0 {
		aY = a0
		ab = ab + aZ
		goto ap
	}
	t = a0
	goto e
ai:
	F = e + 1
	if F&3 == 0 {
		n = F
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if co == 0 {
		t = F
		goto e
	}
	G = e + 2
	if G&3 == 0 {
		n = G
		goto d
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cp == 0 {
		t = G
		goto e
	}
	aR = 3
	H = e + aR
	if H&aR == 0 {
		n = H
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cq == 0 {
		t = H
		goto e
	}
	Z = e + 4
	if Z&3 != 0 {
		t = Z
		goto e
	}
	n = Z
	goto d
al:
	bc = 0
	goto am
}
func Fn7442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, az, b, aA, G, aB, aC, aD, H, l, I, J, g, B, aE, aF int32
	var aG, aH, r, K, L, h, aI, N, aJ, O, aK, aL, aM, P, Q, R int32
	var aN, aO, s, aP, aQ, aR, aS, n, aT, S, T, U, aU, aV, aW, aX int32
	var o, V, W, i, aY, X, aZ, Y, a0, a1, a2, Z, aa, ab, a3, a4 int32
	var t, a5, a6, a7, a8, p, a9, ac, ad, ae, ba, bb, bc, bd, q, af int32
	var be, bf, u, bg, bh, bi, bj, bk, bl, bm, bn, C, bo, v, bp, bq int32
	var ag, br, ah, D, bs, bt, E, bu, w, ai, bv, bw, aj, bx, by, ak int32
	var bz, bA, bB, c, bC, j, bD, bE, bF, e, bG, bH, bI, f, al, am int32
	var k, an, ao, bJ, ap, aq, d, bK, x, ar, as, y, at, au, bL, z int32
	var av, aw, A, ax, ay int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	_, _, _, _ = aN, a3, bk, bn
	F = 0
	az = m.G0
	b = az - 240
	m.G0 = b
	if l3 == F {
		G = F
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	G = aA
q:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	bM = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	aD = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	bT = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	H = -2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if l1 == aB {
		goto j
	}
	if l2 != 2 {
		goto j
	}
	if l3 == 0 {
		g = l1
		goto r
	}
j:
	l = 0
	I = 2
	J = Fn4625(m, l1, l2, l, l3, 19891784, I, I, l, l, b+208)
	a = m.M
	if J == l {
		d = l
		goto a
	}
	g = J
r:
	B = 0
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = Fn7433(m, aE, b+144)
	a = m.M
	if aF == B {
		d = B
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aH = Fn7433(m, aG, b+80)
	a = m.M
	if aH == 0 {
		d = B
		goto a
	}
	r = 0
	K = G + l2
	L = K + -2
	if L == r {
		u = r
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if h == 0 {
		W = L
		goto s
	}
	if h != 19619644 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = -2
u:
	V = K + -3
	if V == 0 {
		u = r
		goto e
	}
	W = V
s:
	i = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if i == 0 {
		goto v
	}
	if i != 19619644 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2
x:
	if uint32(W) < 2 {
		u = r
		goto e
	}
v:
	af = 0
	be = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bf = Fn2345(m, be)
	a = m.M
	if bf < af {
		d = af
		goto a
	}
	u = 1
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bg != -2 {
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bh == -2 {
		goto z
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 16871502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17032206
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16923320
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[141]))
	bk = Fn4454(m, bj, 16866767, b)
	a = m.M
	d = bi
a:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2582(m, bK)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if x == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto f
	}
	Fn2323(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if y == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		goto g
	}
	Fn2323(m, y)
	a = m.M
g:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn2582(m, bL)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto h
	}
	Fn2323(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto i
	}
	Fn2323(m, A)
	a = m.M
i:
	m.G0 = b + 240
	return d
t:
	aI = *(*int32)(unsafe.Add(a, uint32(h+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aI+48)))
	if N != 0 {
		goto A
	}
	O = 0
B:
	if O != 0 {
		goto C
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	aM = *(*int32)(unsafe.Add(a, uint32(h+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	Q = Fn9547(m, P, 46)
	a = m.M
	if Q != 0 {
		goto D
	}
	R = P
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aN = Fn4454(m, aL, 16826114, b+64)
	a = m.M
	d = aK
	goto a
C:
	aO = m.G0
	s = aO - 16
	m.G0 = s
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 19571784 {
		goto F
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[32]))
	aS = Fn3702(m, aR, 16836346, 1)
	a = m.M
	if aS != 0 {
		o = aQ
		goto c
	}
F:
	n = Fn509(m, h)
	a = m.M
	if n != 0 {
		goto G
	}
	o = 0
c:
	m.G0 = s + 16
	if o != 0 {
		goto u
	}
	d = 0
	goto a
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(N+132)))
	O = base.B2i32(aJ != 0)
	goto B
D:
	R = Q + 1
	goto E
G:
	aT = Fn1789(m, n, s+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if !(U < 1) {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aV, 16866506)
		a = m.M
		o = aU
		goto c
	}
	if !(-1 < U) {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aX, 16866737)
		a = m.M
		o = aW
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+76))) = aT
	o = 1
	goto c
w:
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aY+48)))
	if X != 0 {
		goto H
	}
	Y = 0
I:
	if Y != 0 {
		goto J
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	aa = Fn9547(m, Z, 46)
	a = m.M
	if aa != 0 {
		goto K
	}
	ab = Z
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	a3 = Fn4454(m, a1, 16826114, b+48)
	a = m.M
	d = a0
	goto a
J:
	a4 = m.G0
	t = a4 - 16
	m.G0 = t
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 19571784 {
		goto M
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
	a8 = Fn3702(m, a7, 16836346, 1)
	a = m.M
	if a8 != 0 {
		q = a6
		goto d
	}
M:
	p = Fn509(m, i)
	a = m.M
	if p != 0 {
		goto N
	}
	q = 0
d:
	m.G0 = t + 16
	if q != 0 {
		goto x
	}
	d = 0
	goto a
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(X+132)))
	Y = base.B2i32(aZ != 0)
	goto I
K:
	ab = aa + 1
	goto L
N:
	a9 = Fn1789(m, p, t+12)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto l
	}
	Fn2323(m, p)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if !(ae < 1) {
		ba = 0
		bb = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bb, 16866506)
		a = m.M
		q = ba
		goto d
	}
	if !(-1 < ae) {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bd, 16866737)
		a = m.M
		q = bc
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+72))) = a9
	q = 1
	goto d
z:
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16871502
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17032206
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16813166
		bl = 0
		bm = *(*int32)(unsafe.Add(a, _consts[141]))
		bn = Fn4454(m, bm, 16866767, b+16)
		a = m.M
		d = bl
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	v = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	bq = 0
	ag = b + 32
	br = m.G0
	ah = 16
	D = br - ah
	m.G0 = D
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	bt = Fn5582(m, bs, 16871499, 16873675, ag)
	a = m.M
	m.G0 = D + ah
	if bt < 0 {
		d = bq
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, E)
	a = m.M
	bu = m.G0
	w = bu - 16
	m.G0 = w
	ai = Fn9258(m, bp, w+8, 19949984, 19949988, 1)
	a = m.M
	if ai == -1 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, _consts[142]))
	bw = 19949976
	aj = Fn9258(m, bo, w+12, bw, 19949980, 1)
	a = m.M
	if aj == -1 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, _consts[143]))
	by = Fn9243(m, ai, bv, aj, bx, 0)
	a = m.M
	ak = by
O:
	m.G0 = w + 16
	if E != 0 {
		goto P
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[26])) = 44
	ak = -1
	goto O
Q:
	if ak != 0 {
		goto R
	}
	d = 19619644
	goto a
P:
	Fn5299(m, E)
	a = m.M
	goto Q
R:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[96]))
	bB = m.G0
	c = bB - 64
	m.G0 = c
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, _consts[26]))
	if j == bz {
		goto S
	}
	if j != 27 {
		goto T
	}
	bD = Fn7545(m)
	a = m.M
	if bD != 0 {
		goto b
	}
T:
	bE = Fn5862(m, j)
	a = m.M
	e = bE
U:
	if e == 0 {
		goto b
	}
	if v == 0 {
		goto V
	}
	if C == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	bG = Fn5125(m, 17017959, c+32)
	a = m.M
	f = bG
n:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	if f == 0 {
		goto b
	}
	k = Fn901(m, bA, f, 0)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	Fn2323(m, f)
	a = m.M
p:
	if k == 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Fn4458(m, bC, bJ, k)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	m.G0 = c + 64
	d = 0
	goto a
S:
	bF = Fn3310(m, 16839811)
	a = m.M
	e = bF
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bI = Fn5125(m, 17017967, c)
	a = m.M
	f = bI
	goto n
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	bH = Fn5125(m, 17017972, c+16)
	a = m.M
	f = bH
	goto n
}
func Fn7810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var be, q, ag, bf, c, bg, h, ah, bh, U, bi, z, bj, A, B, ai int32
	var e, bk, C, bl, x, D, aj, i, ak, al, E, bm, am, bn, F, bo int32
	var G, H, an, f, bp, I, bq, y, J, ao, j, ap, aq, K, br, bs int32
	var ar, V, W, b, bt, as, at, v, bu, L, X, bv, bw, bx, by, k int32
	var au, bz, av, bA, aw, Y, bB, bC, bD, N, bE, ax, bF, ay, bG, O int32
	var az, d, aA, aB, Z, bH, bI, bJ, P, bK, aC, bL, aD, bM, Q, aE int32
	var aF, aG, aH, aa, aI, aJ, r, aK, aL, aM, g, aN, bN, aO, ab, bO int32
	var w, aP, aQ, bP, l, aR, aS, bQ, aT, aU, aV, aW, aX, ac, ad, aY int32
	var n, o, p, R, S, T, aZ, a0, s, t, u, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, ae, bR, bb, bS, bc, bd, af int32
	_, _, _, _, _ = bj, bl, bo, bq, bx
	be = m.G0
	q = be - 16
	m.G0 = q
	if l2 == 2 {
		goto q
	}
	ag = 2
	bf = Fn4626(m, 16804884, l2, ag, ag)
	a = m.M
	if bf != 0 {
		goto q
	}
	af = 0
r:
	m.G0 = q + 16
	return af
q:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = Fn591(m, bg)
	a = m.M
	if h == 0 {
		af = 0
		goto r
	}
	ah = c + 4
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	U = 19712808
	bi = m.G0
	z = bi - 16
	m.G0 = z
	bj = Fn2868(m, bh, U, z+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 1 {
		e = 0
		goto c
	}
	if A&1 != 0 {
		goto F
	}
	e = A
c:
	m.G0 = z + 16
	bk = m.G0
	C = bk - 16
	m.G0 = C
	bl = Fn2868(m, 19611248, U, C+12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if x == 1 {
		goto s
	}
	if x&1 == 0 {
		goto G
	}
	D = x & -2
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		i = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
	i = D
t:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		E = i
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		E = i
		goto d
	}
	Fn2323(m, i)
	a = m.M
	E = i
d:
	m.G0 = C + 16
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	am = 19703516
	bn = m.G0
	F = bn - 16
	m.G0 = F
	bo = Fn2868(m, bm, am, F+12)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G == 1 {
		f = 0
		goto e
	}
	if G&1 != 0 {
		goto H
	}
	f = G
e:
	m.G0 = F + 16
	bp = m.G0
	I = bp - 16
	m.G0 = I
	bq = Fn2868(m, 19611248, am, I+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if y == 1 {
		goto u
	}
	if y&1 == 0 {
		goto I
	}
	J = y & -2
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ao {
		j = J
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
	j = J
v:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		K = j
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		K = j
		goto f
	}
	Fn2323(m, j)
	a = m.M
	K = j
f:
	m.G0 = I + 16
	if e == 0 {
		goto b
	}
	if e != E {
		goto b
	}
	if f == 0 {
		goto b
	}
	if f != K {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&32 == 0 {
		goto b
	}
	ar = Fn592(m, h)
	a = m.M
	if ar != 0 {
		goto J
	}
	V = 0
	R = V
	S = V
	T = V
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = R
		t = S
		u = T
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = R
		t = S
		u = T
		goto g
	}
	Fn2323(m, e)
	a = m.M
	s = R
	t = S
	u = T
g:
	if f == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto w
	}
	Fn2323(m, h)
	a = m.M
w:
	if s == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto i
	}
	Fn2323(m, s)
	a = m.M
i:
	if u == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto j
	}
	Fn2323(m, u)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto k
	}
	Fn2323(m, t)
	a = m.M
k:
	ae = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*int32)(unsafe.Add(a, uint32(bR+88)))
	if bb == ae {
		bc = ae
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = bS
L:
	if bc != 0 {
		goto M
	}
	bd = 19619644
N:
	af = bd
	goto r
F:
	B = A & -2
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		e = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
	e = B
	goto c
s:
	E = 0
	goto d
G:
	if x != 0 {
		i = x
		goto t
	}
	goto s
H:
	H = G & -2
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		f = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
	f = H
	goto e
u:
	K = 0
	goto f
I:
	if y != 0 {
		j = y
		goto v
	}
	goto u
a:
	if e == 0 {
		s = n
		t = o
		u = p
		goto g
	}
	R = n
	S = o
	T = p
	goto K
x:
	n = b
	o = 0
	p = aY
	goto a
l:
	aY = 0
	goto x
b:
	aJ = 0
	r = Fn2349(m, c, U)
	a = m.M
	if r != 0 {
		goto O
	}
	ac = 0
	ad = aJ
y:
	n = 0
	o = ac
	p = ad
	goto a
J:
	W = 19674576
	b = ar
P:
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bt != 19646544 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if as != -1 {
		v = as
		goto R
	}
Q:
	at = Fn2347(m, b)
	a = m.M
	if at == -1 {
		goto l
	}
	v = at
R:
	bu = m.G0
	L = bu - 16
	m.G0 = L
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if X == 19614240 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X+84)))
	if bv&536870912 != 0 {
		goto m
	}
	bw = Fn2866(m, X, 19614240)
	a = m.M
	if bw != 0 {
		goto m
	}
	Fn4503(m, 16937485, 2497)
	a = m.M
	k = 0
S:
	m.G0 = L + 16
	if k != 0 {
		goto T
	}
	au = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if av == au {
		aw = au
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = bA
U:
	if aw != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if bB&32 != 0 {
		goto V
	}
	if Y == 19614240 {
		goto W
	}
	bC = Fn2866(m, Y, 19614240)
	a = m.M
	if bC == 0 {
		goto X
	}
W:
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bD, 16789825)
	a = m.M
	O = -1
n:
	if !(0 <= O) {
		aY = 0
		goto x
	}
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto z
	}
	Fn2323(m, b)
	a = m.M
z:
	aa = 0
	aI = Fn592(m, h)
	a = m.M
	if aI != 0 {
		b = aI
		goto P
	}
	n = aa
	o = aa
	p = aa
	goto a
T:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
Y:
	d = Fn547(m, k, W)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto A
	}
	Fn2323(m, k)
	a = m.M
A:
	if d == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if bH&32 != 0 {
		goto Z
	}
	if Z == 19614240 {
		goto aa
	}
	bI = Fn2866(m, Z, 19614240)
	a = m.M
	if bI == 0 {
		goto ab
	}
aa:
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bJ, 16789825)
	a = m.M
	Q = -1
p:
	if 0 <= Q {
		goto ac
	}
	n = b
	o = 0
	p = d
	goto a
m:
	bx = Fn1934(m, c, b, v, L+12)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = by
	goto S
V:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bE != 19614452 {
		goto ad
	}
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
ae:
	ax = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = ax + 1
af:
	bF = Fn1961(m, c, b, v, W)
	a = m.M
	O = bF
	goto n
X:
	Fn4503(m, 16937485, 2852)
	a = m.M
	O = -1
	goto n
ad:
	if 1073741823 < N {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
ag:
	ay = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = ay + 1
ah:
	bG = Fn1962(m, c, b, v, W)
	a = m.M
	O = bG
	goto n
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
	goto o
Z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bK != 19614452 {
		goto ai
	}
	if 1073741823 < P {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 1
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
ak:
	bL = Fn1961(m, c, b, v, d)
	a = m.M
	Q = bL
	goto p
ab:
	Fn4503(m, 16937485, 2852)
	a = m.M
	Q = -1
	goto p
ai:
	if 1073741823 < P {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 1
al:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
am:
	bM = Fn1962(m, c, b, v, d)
	a = m.M
	Q = bM
	goto p
O:
	aK = Fn592(m, h)
	a = m.M
	if aK == 0 {
		ac = r
		ad = aJ
		goto y
	}
	aL = 19674560
	aM = 0
	g = aK
an:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aL
	bN = m.G0
	aO = 16
	ab = bN - aO
	m.G0 = ab
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = q
	w = Fn922(m, bO, aN, r, q)
	a = m.M
	m.G0 = ab + aO
	if w == 0 {
		n = g
		o = r
		p = aM
		goto a
	}
	if w != aL {
		goto ao
	}
	aP = 19674576
	aQ = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < aQ {
		l = aP
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = aQ + 1
	l = aP
B:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto C
	}
	Fn2323(m, w)
	a = m.M
C:
	if l == 0 {
		n = g
		o = r
		p = aM
		goto a
	}
	bQ = Fn512(m, c, g, l)
	a = m.M
	if 0 <= bQ {
		goto ap
	}
	n = g
	o = r
	p = l
	goto a
aq:
	ac = r
	ad = 0
	goto y
ao:
	bP = Fn547(m, w, 19674576)
	a = m.M
	l = bP
	goto B
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto D
	}
	Fn2323(m, l)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto E
	}
	Fn2323(m, g)
	a = m.M
E:
	aX = Fn592(m, h)
	a = m.M
	if aX != 0 {
		g = aX
		goto an
	}
	goto aq
M:
	bd = ae
	goto N
}
func Fn7847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, am, an, ao, ap, B, aq, s, ar, o, as, bE, at, au, t, j int32
	var p, C, h, u, av, aw, bF, bG, ax, ay, az, q, v, w, aA, aB int32
	var D, f, E, aC, aD, F, aE, aF, G, H, aG, bH, aH, aI, aJ, aK int32
	var aL, aM, aN, b, c, aO, bI, aP, bJ, aQ, bK, aR, bL, aS, bM, aT int32
	var bN, aU, bO, aV, bP, aW, aX, I, bQ, J, K, L, N, O, P, Q int32
	var R, S, aY, T, U, k, l, i, x, aZ, a0, bR, bS, a1, a2, a3 int32
	var r, y, a4, z, a5, a6, V, a7, g, a8, a9, ba, bb, W, X, bc int32
	var bT, bd, be, bf, bg, bh, bi, bj, d, e, bk, bU, bl, bV, bm, bW int32
	var bn, bX, bo, bY, bp, bZ, bq, b0, br, b1, bs, bt, bu, bv, b2, Y int32
	var Z, aa, bw, bx, by, bz, A, bA, bB, bC, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, bD int32
	_, _ = bG, bS
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n < 2 {
		bD = 0
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = n >> 1
	aq = 0 - B
	if B < l1 {
		goto h
	}
	if aq <= l1 {
		o = l1
		goto c
	}
h:
	s = base.I32_rem_s(l1, n)
	if s <= B {
		goto i
	}
	o = s - n
c:
	as = l0 + 28
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bE + at
	if at <= o {
		goto j
	}
	N = o
	O = am
	P = an
	Q = ao
	R = ap
	S = 0
k:
	if N <= -1 {
		goto l
	}
	bx = O
	by = P
	bz = R
	A = S
	bA = Q
m:
	bB = 0
	if A == bB {
		goto d
	}
	bC = l0 + 36
	ab = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 15 < ab {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l0+ab<<2+40))) = A
d:
	ac = bB
	ad = bx
	ae = by
	af = bA
	ag = bz
e:
	ah = ac
	ai = ag
	aj = ad
	ak = ae
	al = af
f:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = al
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = ai
	bD = ah
g:
	return bD
i:
	if s < aq {
		goto o
	}
	ar = 0
p:
	o = ar + s
	goto c
o:
	ar = n
	goto p
j:
	au = l0 + 36
	t = o
	j = ap
	p = am
	C = an
	h = ao
	u = 0
q:
	if C == 0 {
		goto r
	}
	v = C
	w = j
	aA = u
s:
	aB = p + 1
	if t < aB {
		goto t
	}
	D = aB
u:
	if D < v {
		goto v
	}
	f = v
w:
	E = v - f
	aC = 2
	aD = w + E<<(uint(aC)%32) + 4
	F = p - f
	aE = h + F<<(uint(aC)%32) + 8
	aF = f & 7
	if aF != 0 {
		goto x
	}
	aL = aE
	aM = aD
	aN = f
y:
	if uint32(f+-1) < 7 {
		goto z
	}
	b = aL
	c = aM
	aO = aN
A:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	aP = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(b+aP)))
	*(*int32)(unsafe.Add(a, uint32(c+aP))) = bJ
	aQ = 8
	bK = *(*int32)(unsafe.Add(a, uint32(b+aQ)))
	*(*int32)(unsafe.Add(a, uint32(c+aQ))) = bK
	aR = 12
	bL = *(*int32)(unsafe.Add(a, uint32(b+aR)))
	*(*int32)(unsafe.Add(a, uint32(c+aR))) = bL
	aS = 16
	bM = *(*int32)(unsafe.Add(a, uint32(b+aS)))
	*(*int32)(unsafe.Add(a, uint32(c+aS))) = bM
	aT = 20
	bN = *(*int32)(unsafe.Add(a, uint32(b+aT)))
	*(*int32)(unsafe.Add(a, uint32(c+aT))) = bN
	aU = 24
	bO = *(*int32)(unsafe.Add(a, uint32(b+aU)))
	*(*int32)(unsafe.Add(a, uint32(c+aU))) = bO
	aV = 28
	bP = *(*int32)(unsafe.Add(a, uint32(b+aV)))
	*(*int32)(unsafe.Add(a, uint32(c+aV))) = bP
	aW = 32
	aX = aO + -8
	if aX != 0 {
		b = b + aW
		c = c + aW
		aO = aX
		goto A
	}
z:
	I = t - f
	if -1 < F {
		J = F
		K = h
		L = aA
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	J = 63
	K = bQ
	L = h
B:
	if 0 < I {
		t = I
		j = w
		p = J
		C = E
		h = K
		u = L
		goto q
	}
	N = I
	O = J
	P = E
	Q = K
	R = w
	S = L
	goto k
r:
	if u != 0 {
		q = u
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av != 0 {
		goto C
	}
	aw = Fn2579(m, 264)
	a = m.M
	if aw != 0 {
		q = aw
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = Fn1228(m, bF)
	a = m.M
	ah = -1
	ai = j
	aj = p
	ak = 0
	al = h
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(q+260))) = j
	v = 64
	w = q
	aA = 0
	goto s
C:
	ax = -1
	ay = av + ax
	*(*int32)(unsafe.Add(a, uint32(au))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0+40+ay<<2)))
	if az != 0 {
		q = az
		goto a
	}
	ah = ax
	ai = j
	aj = p
	ak = 0
	al = h
	goto f
t:
	D = t
	goto u
v:
	f = D
	goto w
x:
	G = aE
	H = aD
	aG = aF
D:
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	aH = 4
	aI = H + aH
	aJ = G + aH
	aK = aG + -1
	if aK != 0 {
		G = aJ
		H = aI
		aG = aK
		goto D
	}
	aL = aJ
	aM = aI
	aN = f & -8
	goto y
l:
	aY = l0 + 36
	T = N
	U = O
	k = P
	l = Q
	i = R
	x = S
E:
	if U == 63 {
		goto F
	}
	y = U
	a4 = x
	z = l
G:
	a5 = 64 - k
	a6 = 0 - T
	if a5 < a6 {
		goto H
	}
	V = a6
I:
	a7 = 63 - y
	if V < a7 {
		goto J
	}
	g = a7
K:
	a8 = 2
	a9 = z + y<<(uint(a8)%32) + 8
	ba = i + k<<(uint(a8)%32) + 4
	bb = g & 7
	if bb != 0 {
		goto L
	}
	bh = ba
	bi = a9
	bj = g
M:
	if uint32(g+-1) < 7 {
		goto N
	}
	d = bh
	e = bi
	bk = bj
O:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	bl = 4
	bV = *(*int32)(unsafe.Add(a, uint32(d+bl)))
	*(*int32)(unsafe.Add(a, uint32(e+bl))) = bV
	bm = 8
	bW = *(*int32)(unsafe.Add(a, uint32(d+bm)))
	*(*int32)(unsafe.Add(a, uint32(e+bm))) = bW
	bn = 12
	bX = *(*int32)(unsafe.Add(a, uint32(d+bn)))
	*(*int32)(unsafe.Add(a, uint32(e+bn))) = bX
	bo = 16
	bY = *(*int32)(unsafe.Add(a, uint32(d+bo)))
	*(*int32)(unsafe.Add(a, uint32(e+bo))) = bY
	bp = 20
	bZ = *(*int32)(unsafe.Add(a, uint32(d+bp)))
	*(*int32)(unsafe.Add(a, uint32(e+bp))) = bZ
	bq = 24
	b0 = *(*int32)(unsafe.Add(a, uint32(d+bq)))
	*(*int32)(unsafe.Add(a, uint32(e+bq))) = b0
	br = 28
	b1 = *(*int32)(unsafe.Add(a, uint32(d+br)))
	*(*int32)(unsafe.Add(a, uint32(e+br))) = b1
	bs = 32
	bt = bk + -8
	if bt != 0 {
		d = d + bs
		e = e + bs
		bk = bt
		goto O
	}
N:
	bu = g + T
	bv = g + k
	if bv != 64 {
		Y = bv
		Z = i
		aa = a4
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i+260)))
	Y = 0
	Z = b2
	aa = i
P:
	bw = g + y
	if bu < 0 {
		T = bu
		U = bw
		k = Y
		l = z
		i = Z
		x = aa
		goto E
	}
	bx = bw
	by = Y
	bz = Z
	A = aa
	bA = z
	goto m
F:
	if x != 0 {
		r = x
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ != 0 {
		goto Q
	}
	a0 = Fn2579(m, 264)
	a = m.M
	if a0 != 0 {
		r = a0
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = Fn1228(m, bR)
	a = m.M
	ac = -1
	ad = 63
	ae = k
	af = l
	ag = i
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(l+260))) = r
	y = -1
	a4 = 0
	z = r
	goto G
Q:
	a1 = -1
	a2 = aZ + a1
	*(*int32)(unsafe.Add(a, uint32(aY))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+40+a2<<2)))
	if a3 != 0 {
		r = a3
		goto b
	}
	ac = a1
	ad = 63
	ae = k
	af = l
	ag = i
	goto e
H:
	V = a5
	goto I
J:
	g = V
	goto K
L:
	W = ba
	X = a9
	bc = bb
R:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	bd = 4
	be = X + bd
	bf = W + bd
	bg = bc + -1
	if bg != 0 {
		W = bf
		X = be
		bc = bg
		goto R
	}
	bh = bf
	bi = be
	bj = g & -8
	goto M
n:
	Fn2582(m, A)
	a = m.M
	goto d
}
func Fn8282(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, bK, l, w, bL, ag, x, y, bM, bN, ah, q, ai, aj, ak, al int32
	var K, am, bO, an, bP, b, ao, z, ap, aq, bQ, bR, ar, bS, d, bT int32
	var bU, as, bV, at, L, bW, bX, N, au, av, A, aw, ax, bY, bZ, ay int32
	var b0, e, b1, b2, az, b3, aA, O, b4, b5, P, aB, aC, B, aD, aE int32
	var b6, b7, aF, b8, f, b9, ca, aG, cb, aH, Q, cc, cd, R, aI, aJ int32
	var C, aK, aL, ce, cf, aM, cg, g, ch, ci, aN, cj, aO, S, ck, cl int32
	var T, aP, aQ, D, aR, aS, cm, cn, aT, co, h, cp, cq, aU, cr, aV int32
	var U, cs, ct, V, aW, aX, E, aY, aZ, cu, cv, a0, cw, i, cx, cy int32
	var a1, cz, a2, W, cA, cB, X, a3, a4, F, a5, a6, cC, cD, a7, cE int32
	var j, cF, cG, a8, cH, a9, Y, cI, cJ, Z, ba, bb, G, bc, bd, cK int32
	var cL, be, cM, k, cN, cO, bf, cP, bg, aa, cQ, cR, ab, bh, bi, ac int32
	var bj, cS, r, bk, cT, cU, n, cV, cW, bl, cX, bm, ad, cY, cZ, ae int32
	var bn, bo, bp, c0, c1, c2, bq, br, bs, bt, c3, c4, bu, c5, s, p int32
	var c6, c7, c8, bv, c9, da, bw, bx, t, by, bz, db, dc, u, bA, dd int32
	var de, H, bB, bC, df, bD, dg, v, bE, dh, di, bF, o, af, bG, bH int32
	var c, bI, bJ, I int32
	J = 0
	bK = m.G0
	l = bK - 48
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ag = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	if y == ag {
		goto P
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39]))) = bN + -1
	Fn2386(m, y)
	a = m.M
	q = y
Q:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	K = q + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	am = q + -4
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | bO&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = J
	*(*int32)(unsafe.Add(a, uint32(q+8))) = J
	an = ai + 3824
	bP = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bP + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = K
	b = q
R:
	if b == 0 {
		I = J
		goto c
	}
	if w&292 == 32 {
		goto S
	}
	ao = w
T:
	if bL != 0 {
		goto U
	}
	z = ao
V:
	if z&2 == 0 {
		A = z
		goto d
	}
	ap = 16970306
	aq = Fn9540(m, ap)
	a = m.M
	if -1 < aq {
		goto W
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bR, 16876201)
	a = m.M
	d = bQ
X:
	if d != 0 {
		goto Y
	}
	c = 0
a:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bI {
		I = c
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		I = c
		goto c
	}
	Fn2323(m, b)
	a = m.M
	I = c
c:
	m.G0 = l + 48
	return I
Z:
	b = ag
	goto R
P:
	ah = Fn4588(m, 19608672)
	a = m.M
	if ah == 0 {
		goto Z
	}
	q = ah
	goto Q
b:
	af = 0
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		c = af
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		c = af
		goto a
	}
	Fn2323(m, o)
	a = m.M
	c = af
	goto a
d:
	if A&4 == 0 {
		B = A
		goto e
	}
	aw = 16971525
	ax = Fn9540(m, aw)
	a = m.M
	if -1 < ax {
		goto aa
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bZ, 16876201)
	a = m.M
	e = bY
ab:
	if e != 0 {
		goto ac
	}
	c = 0
	goto a
S:
	ao = w & -293
	goto T
U:
	z = w
	goto V
Y:
	if d == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+84)))
	if bU&33554432 == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	at = b + 8
	L = *(*int32)(unsafe.Add(a, uint32(at)))
	if bV <= L {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = L + 1
	bW = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bW+L<<2))) = d
	N = 0
g:
	if N <= -1 {
		o = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	A = z & -3
	goto d
W:
	ar = 0
	bS = Fn3308(m, ap, aq, 1, ar, ar)
	a = m.M
	d = bS
	goto X
f:
	Fn4503(m, 16937432, 569)
	a = m.M
	N = -1
	goto g
ae:
	bX = Fn1700(m, b, d)
	a = m.M
	N = bX
	goto g
e:
	if B&8 == 0 {
		C = B
		goto i
	}
	aD = 16970729
	aE = Fn9540(m, aD)
	a = m.M
	if -1 < aE {
		goto af
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, b7, 16876201)
	a = m.M
	f = b6
ag:
	if f != 0 {
		goto ah
	}
	c = 0
	goto a
ac:
	if e == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+84)))
	if b2&33554432 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = b + 8
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b3 <= O {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = O + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b4+O<<2))) = e
	P = 0
k:
	if P < 0 {
		o = e
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	B = A & -5
	goto e
aa:
	ay = 0
	b0 = Fn3308(m, aw, ax, 1, ay, ay)
	a = m.M
	e = b0
	goto ab
j:
	Fn4503(m, 16937432, 569)
	a = m.M
	P = -1
	goto k
aj:
	b5 = Fn1700(m, b, e)
	a = m.M
	P = b5
	goto k
i:
	if C&16 == 0 {
		D = C
		goto m
	}
	aK = 16965630
	aL = Fn9540(m, aK)
	a = m.M
	if -1 < aL {
		goto ak
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cf, 16876201)
	a = m.M
	g = ce
al:
	if g != 0 {
		goto am
	}
	c = 0
	goto a
ah:
	if f == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+84)))
	if ca&33554432 == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
an:
	cb = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aH = b + 8
	Q = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cb <= Q {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q + 1
	cc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cc+Q<<2))) = f
	R = 0
o:
	if R < 0 {
		o = f
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto p
	}
	Fn2323(m, f)
	a = m.M
p:
	C = B & -9
	goto i
af:
	aF = 0
	b8 = Fn3308(m, aD, aE, 1, aF, aF)
	a = m.M
	f = b8
	goto ag
n:
	Fn4503(m, 16937432, 569)
	a = m.M
	R = -1
	goto o
ao:
	cd = Fn1700(m, b, f)
	a = m.M
	R = cd
	goto o
m:
	if D&32 == 0 {
		E = D
		goto q
	}
	aR = 16971780
	aS = Fn9540(m, aR)
	a = m.M
	if -1 < aS {
		goto ap
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cn, 16876201)
	a = m.M
	h = cm
aq:
	if h != 0 {
		goto ar
	}
	c = 0
	goto a
am:
	if g == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+84)))
	if ci&33554432 == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aN + 1
as:
	cj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aO = b + 8
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cj <= S {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = S + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ck+S<<2))) = g
	T = 0
s:
	if T < 0 {
		o = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto t
	}
	Fn2323(m, g)
	a = m.M
t:
	D = C & -17
	goto m
ak:
	aM = 0
	cg = Fn3308(m, aK, aL, 1, aM, aM)
	a = m.M
	g = cg
	goto al
r:
	Fn4503(m, 16937432, 569)
	a = m.M
	T = -1
	goto s
at:
	cl = Fn1700(m, b, g)
	a = m.M
	T = cl
	goto s
q:
	if E&64 == 0 {
		F = E
		goto u
	}
	aY = 16970248
	aZ = Fn9540(m, aY)
	a = m.M
	if -1 < aZ {
		goto au
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cv, 16876201)
	a = m.M
	i = cu
av:
	if i != 0 {
		goto aw
	}
	c = 0
	goto a
ar:
	if h == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+84)))
	if cq&33554432 == 0 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aV = b + 8
	U = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cr <= U {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = U + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cs+U<<2))) = h
	V = 0
w:
	if V < 0 {
		o = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto x
	}
	Fn2323(m, h)
	a = m.M
x:
	E = D & -33
	goto q
ap:
	aT = 0
	co = Fn3308(m, aR, aS, 1, aT, aT)
	a = m.M
	h = co
	goto aq
v:
	Fn4503(m, 16937432, 569)
	a = m.M
	V = -1
	goto w
ay:
	ct = Fn1700(m, b, h)
	a = m.M
	V = ct
	goto w
u:
	if F&128 == 0 {
		G = F
		goto y
	}
	a5 = 16967839
	a6 = Fn9540(m, a5)
	a = m.M
	if -1 < a6 {
		goto az
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cD, 16876201)
	a = m.M
	j = cC
aA:
	if j != 0 {
		goto aB
	}
	c = 0
	goto a
aw:
	if i == 0 {
		goto z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+84)))
	if cy&33554432 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
aC:
	cz = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a2 = b + 8
	W = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cz <= W {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = W + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cA+W<<2))) = i
	X = 0
A:
	if X < 0 {
		o = i
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto B
	}
	Fn2323(m, i)
	a = m.M
B:
	F = E & -65
	goto u
au:
	a0 = 0
	cw = Fn3308(m, aY, aZ, 1, a0, a0)
	a = m.M
	i = cw
	goto av
z:
	Fn4503(m, 16937432, 569)
	a = m.M
	X = -1
	goto A
aD:
	cB = Fn1700(m, b, i)
	a = m.M
	X = cB
	goto A
y:
	if G&256 == 0 {
		ac = G
		goto C
	}
	bc = 16967225
	bd = Fn9540(m, bc)
	a = m.M
	if -1 < bd {
		goto aE
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cL, 16876201)
	a = m.M
	k = cK
aF:
	if k != 0 {
		goto aG
	}
	c = 0
	goto a
aB:
	if j == 0 {
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+84)))
	if cG&33554432 == 0 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a8 + 1
aH:
	cH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a9 = b + 8
	Y = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cH <= Y {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = Y + 1
	cI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cI+Y<<2))) = j
	Z = 0
E:
	if Z < 0 {
		o = j
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto F
	}
	Fn2323(m, j)
	a = m.M
F:
	G = F & -129
	goto y
az:
	a7 = 0
	cE = Fn3308(m, a5, a6, 1, a7, a7)
	a = m.M
	j = cE
	goto aA
D:
	Fn4503(m, 16937432, 569)
	a = m.M
	Z = -1
	goto E
aI:
	cJ = Fn1700(m, b, j)
	a = m.M
	Z = cJ
	goto E
C:
	if ac == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ac
	bj = l + 32
	cS = m.G0
	r = cS - 48
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bj
	bk = r + 12
	Fn3245(m, bk)
	a = m.M
	cT = Fn3325(m, bk, 16782416, bj)
	a = m.M
	if -1 < cT {
		goto aJ
	}
	Fn3249(m, r+12)
	a = m.M
	n = 0
aK:
	m.G0 = r + 48
	if n != 0 {
		goto aL
	}
	c = 0
	goto a
aG:
	if k == 0 {
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+84)))
	if cO&33554432 == 0 {
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bf + 1
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bg = b + 8
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cP <= aa {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cQ+aa<<2))) = k
	ab = 0
I:
	if ab < 0 {
		o = k
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto J
	}
	Fn2323(m, k)
	a = m.M
J:
	ac = G & -257
	goto C
aE:
	be = 0
	cM = Fn3308(m, bc, bd, 1, be, be)
	a = m.M
	k = cM
	goto aF
H:
	Fn4503(m, 16937432, 569)
	a = m.M
	ab = -1
	goto I
aN:
	cR = Fn1700(m, b, k)
	a = m.M
	ab = cR
	goto I
G:
	c0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+87))))
	if c1&2 != 0 {
		goto aO
	}
	Fn4503(m, 16937432, 333)
	a = m.M
	bq = -1
aP:
	if bq < 1 {
		goto aQ
	}
	br = 0
	bs = 16777680
	bt = Fn9540(m, bs)
	a = m.M
	if -1 < bt {
		goto aR
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, c4, 16876201)
	a = m.M
	s = c3
aS:
	if s == 0 {
		c = br
		goto a
	}
	p = Fn594(m, b, 16903895)
	a = m.M
	if p != 0 {
		goto aT
	}
	t = 0
aU:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto K
	}
	Fn2323(m, s)
	a = m.M
K:
	if t == 0 {
		c = br
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	dc = m.G0
	u = dc - 48
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	bA = u + 12
	Fn3245(m, bA)
	a = m.M
	dd = Fn3325(m, bA, 17017570, l)
	a = m.M
	if -1 < dd {
		goto aV
	}
	Fn3249(m, u+12)
	a = m.M
	H = 0
aW:
	m.G0 = u + 48
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		c = H
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		c = H
		goto a
	}
	Fn2323(m, t)
	a = m.M
	c = H
	goto a
aL:
	if n == 0 {
		goto L
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+84)))
	if cW&33554432 == 0 {
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bl + 1
aX:
	cX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bm = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cX <= ad {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ad + 1
	cY = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cY+ad<<2))) = n
	ae = 0
M:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto N
	}
	Fn2323(m, n)
	a = m.M
N:
	bp = 0
	if ae < bp {
		c = bp
		goto a
	}
	goto G
aJ:
	cU = Fn3264(m, r+12)
	a = m.M
	n = cU
	goto aK
L:
	Fn4503(m, 16937432, 569)
	a = m.M
	ae = -1
	goto M
aY:
	cZ = Fn1700(m, b, n)
	a = m.M
	ae = cZ
	goto M
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = df
	bD = l + 16
	dg = m.G0
	v = dg - 48
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bD
	bE = v + 12
	Fn3245(m, bE)
	a = m.M
	dh = Fn3325(m, bE, 17017593, bD)
	a = m.M
	if -1 < dh {
		goto aZ
	}
	Fn3249(m, v+12)
	a = m.M
	bF = 0
a0:
	m.G0 = v + 48
	c = bF
	goto a
aO:
	c2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bq = c2
	goto aP
aR:
	bu = 0
	c5 = Fn3308(m, bs, bt, 1, bu, bu)
	a = m.M
	s = c5
	goto aS
aT:
	c6 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+87))))
	if c7&2 == 0 {
		goto a1
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bv = c8
a2:
	c9 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	da = Fn3437(m, s, bv, c9)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto O
	}
	Fn2323(m, p)
	a = m.M
O:
	t = da
	goto aU
a1:
	bv = p + 16
	goto a2
aV:
	de = Fn3264(m, u+12)
	a = m.M
	H = de
	goto aW
aZ:
	di = Fn3264(m, v+12)
	a = m.M
	bF = di
	goto a0
}
func Fn8439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, bk, b, bl, D, an, bm, bn, bo, bp, bq, br, ao, r, ap, bs int32
	var x, bt, aq, bu, E, bv, bw, bx, by, ar, bz, o, bA, d, as, bB int32
	var bC, bD, bE, at, au, F, bF, av, bG, bH, aw, bI, ax, ay, bJ, az int32
	var bK, bL, bM, bN, aA, aB, aC, bO, bP, s, aD, aE, bQ, bR, aF, aG int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, aH, aI int32
	var b6, b7, aJ, j, aK, aL, aM, b8, f, b9, ca, t, cb, cc, aN, cd int32
	var G, V, ce, cf, aO, cg, i, ch, c, aP, y, H, p, aQ, aR, u int32
	var W, I, X, z, A, Y, aS, ci, aT, cj, aU, ck, aV, cl, aW, cm int32
	var aX, cn, J, aY, e, K, Z, q, k, aZ, a0, a1, a2, aa, co, cp int32
	var l, a3, cq, cr, B, cs, a4, a5, L, a6, a7, ct, ab, a8, g, ac int32
	var ad, ae, a9, cu, N, cv, ba, O, cw, bb, af, ag, cx, bc, cy, bd int32
	var ah, ai, cz, be, cA, aj, ak, cB, bf, h, cC, bg, P, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, Q, cP, R, cQ, cR, al, am int32
	var S, bh, bi, T, cS, cT, n int32
	var v, bj, cU, cV, w, U int64
	_, _, _, _, _, _, _, _ = bt, by, ca, cc, cp, cG, cJ, cN
	C = 0
	bk = m.G0
	b = bk - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 76
	bl = m.G0
	D = bl - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	an = 4
	bm = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&an != 0 {
		goto t
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bp, 16900702)
	a = m.M
	ao = bo
u:
	m.G0 = D + 16
	if ao == 0 {
		n = C
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r != 0 {
		goto v
	}
	ap = 0
	bs = m.G0
	x = bs - 16
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	bj = 1000000000
	bt = Fn9195(m, ap, bj, x+8)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(x)+8))
	cV = base.I64_div_u_s(cU, bj)
	m.G0 = x + 16
	aq = 0
	bu = m.G0
	E = bu - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, _consts[26])) = aq
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cV
	bv = Fn9377(m, E+8, b+24)
	a = m.M
	if bv != 0 {
		ar = aq
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, _consts[26]))
	if bw != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
x:
	bx = *(*int32)(unsafe.Add(a, _consts[96]))
	by = Fn4497(m, bx)
	a = m.M
	ar = -1
w:
	m.G0 = E + 16
	if ar == 0 {
		goto i
	}
	n = ap
a:
	m.G0 = b + 80
	return n
t:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	br = Fn4600(m, l1, l1+16, bq, 16897122, D+12, 0)
	a = m.M
	ao = br
	goto u
i:
	aK = -1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL < aK {
		aM = aK
		goto y
	}
	if aL < 2 {
		goto z
	}
	aM = 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
z:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	if uint32(f) < 536870911 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = Fn1228(m, b9)
	a = m.M
	n = 0
	goto a
v:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = b + 24
	bA = m.G0
	d = bA - 48
	m.G0 = d
	w = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(o))) = w
	as = 4
	bB = *(*int32)(unsafe.Add(a, uint32(r+as)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+87))))
	if bC&as != 0 {
		goto B
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bE, 16927943)
	a = m.M
	s = bD
d:
	m.G0 = d + 48
	if s == 0 {
		n = C
		goto a
	}
	aD = b + 40
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
D:
	aF = b + 36
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
F:
	bU = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if uint32(bU) < 24 {
		goto G
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bW, 16906490)
	a = m.M
	j = bV
b:
	if j == 0 {
		n = C
		goto a
	}
	goto i
B:
	at = 32
	*(*int32)(unsafe.Add(a, uint32(d+at))) = b + 56
	au = 28
	*(*int32)(unsafe.Add(a, uint32(d+au))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(d+24))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(d+20))) = o
	*(*int32)(unsafe.Add(a, uint32(d+16))) = b + au
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 44
	F = 0
	bF = Fn4602(m, r, 16789248, d)
	a = m.M
	if bF == F {
		s = F
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if !(-2147481749 < av) {
		bG = 0
		bH = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bH, 16906565)
		a = m.M
		s = bG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = av + -1900
	aw = b + 40
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + ax
	ay = b + 52
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + ax
	az = b + 48
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	bL = base.I32_rem_s(bK+1, int32(7))
	*(*int32)(unsafe.Add(a, uint32(az))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bM != bN {
		goto j
	}
	aA = Fn2764(m, r, 9)
	a = m.M
	if aA == 19619644 {
		goto H
	}
	aB = Fn3381(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aB
	if aB == 0 {
		s = F
		goto d
	}
H:
	aC = Fn2764(m, r, 10)
	a = m.M
	if aC == 19619644 {
		goto j
	}
	bO = Fn1790(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+60))) = bO
	bP = Fn4469(m)
	a = m.M
	if bP != 0 {
		s = F
		goto d
	}
j:
	s = 1
	goto d
C:
	if uint32(aE) < 12 {
		goto D
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bR, 16906666)
	a = m.M
	j = bQ
	goto b
E:
	if uint32(aG) < 32 {
		goto F
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bT, 16906659)
	a = m.M
	j = bS
	goto b
G:
	bX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if !(uint32(bX) < 60) {
		bY = 0
		bZ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bZ, 16906802)
		a = m.M
		j = bY
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if !(uint32(b0) < 62) {
		b1 = 0
		b2 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, b2, 16906469)
		a = m.M
		j = b1
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if !(-1 < b3) {
		b4 = 0
		b5 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, b5, 16906634)
		a = m.M
		j = b4
		goto b
	}
	aH = b + 52
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == -1 {
		*(*int32)(unsafe.Add(a, uint32(aH))) = 0
		j = 1
		goto b
	}
	if uint32(aI) < 366 {
		aJ = 1
		goto I
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, b7, 16906558)
	a = m.M
	aJ = b6
I:
	j = aJ
	goto b
A:
	t = Fn2579(m, f<<2+4)
	a = m.M
	if t == 0 {
		cb = *(*int32)(unsafe.Add(a, _consts[0]))
		cc = Fn1228(m, cb)
		a = m.M
		n = 0
		goto a
	}
	aN = 0
	cd = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	if V == cd {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146]))) = cf + -1
	i = V
K:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i))) = U
	*(*int32)(unsafe.Add(a, uint32(i+28))) = 127
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(i+32))) = uint8(ch)
	c = i
L:
	if c == 0 {
		am = aN
		goto k
	}
	aP = 0
	y = aP
	H = 1024
	p = aP
M:
	if f <= p {
		goto N
	}
	aQ = f - p
	aR = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = u + 28
	I = aR
	X = p << 1
	z = aR
O:
	A = *(*int32)(unsafe.Add(a, uint32(u+16)))
	Y = A & 32
	switch int32(uint32(A)>>2)&7 + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if Y == 0 {
		goto R
	}
	if A&64 != 0 {
		goto S
	}
	aW = 28
T:
	aX = u + aW
U:
	cn = *(*int32)(unsafe.Add(a, uint32(aX+p<<2+I)))
	J = cn
l:
	if uint32(J+-128) < 4294967169 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t+I))) = J
	aY = z + 1
	if aQ != aY {
		I = I + 4
		X = X + 2
		z = aY
		goto O
	}
	e = f
	K = aQ
W:
	if K == 0 {
		ab = y
		a8 = H
		g = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t+K<<2))) = 0
	if uint32(H) <= 536870911 {
		goto X
	}
	aa = y
n:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = Fn1228(m, co)
	a = m.M
	al = aa
o:
	am = al
k:
	Fn2582(m, am)
	a = m.M
	Fn2582(m, t)
	a = m.M
	if c == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bi
	if bi != 0 {
		goto f
	}
	Fn2323(m, S)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	cS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[146])))
	if cS != 0 {
		goto Y
	}
	cT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[146]))) = 1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[145]))) = c
Z:
	n = aN
	goto a
J:
	aO = Fn2579(m, 36)
	a = m.M
	if aO != 0 {
		i = aO
		goto K
	}
	cg = Fn4493(m)
	a = m.M
	c = cg
	goto L
N:
	Fn2582(m, y)
	a = m.M
	Fn2582(m, t)
	a = m.M
	cP = Fn3264(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[146])))
	if cQ != 0 {
		goto aa
	}
	cR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[146]))) = 1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145]))) = c
ab:
	n = cP
	goto a
V:
	e = p + z
	K = z
	goto W
Q:
	if Y == 0 {
		goto ac
	}
	if A&64 != 0 {
		goto ad
	}
	aU = 28
ae:
	aV = u + aU
af:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aV+X))))
	J = cl
	goto l
P:
	if Y == 0 {
		goto ag
	}
	if A&64 != 0 {
		goto ah
	}
	aS = 28
ai:
	aT = u + aS
aj:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aT+p+z))))
	J = cj
	goto l
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	aT = ci
	goto aj
ah:
	aS = 20
	goto ai
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	aV = ck
	goto af
ad:
	aU = 20
	goto ae
R:
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	aX = cm
	goto U
S:
	aW = 20
	goto T
m:
	if f <= e {
		h = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ad = ac & 32
	if ac&64 != 0 {
		goto ak
	}
	ae = 28
al:
	a9 = g + ae
	switch int32(uint32(ac)>>2)&7 + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	if ad == 0 {
		goto ao
	}
	ah = g + (ae + e<<2)
	ai = e
ap:
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cz == 37 {
		h = ai
		goto c
	}
	be = ai + 1
	if f != be {
		ah = ah + 4
		ai = be
		goto ap
	}
e:
	h = f
c:
	cC = m.G0
	bg = 16
	P = cC - bg
	m.G0 = P
	cD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+87))))
	if cE&bg != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
	cG = Fn4454(m, cF, 16951253, P)
	a = m.M
	Q = -1
g:
	m.G0 = P + 16
	if 0 <= Q {
		y = ab
		H = a8
		p = h
		goto M
	}
	am = ab
	goto k
q:
	l = Fn3305(m, k, a2)
	a = m.M
	if l == 0 {
		al = k
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a3 != 19646544 {
		goto ar
	}
	cq = Fn3254(m, c, l)
	a = m.M
	L = cq
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto r
	}
	Fn2323(m, l)
	a = m.M
r:
	if L < 0 {
		al = k
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = k
	a8 = q
	g = ct
	goto m
X:
	Z = y
	q = H
as:
	k = Fn2581(m, Z, q<<2)
	a = m.M
	if k != 0 {
		goto at
	}
	Fn2582(m, Z)
	a = m.M
	aa = 0
	goto n
au:
	aa = k
	goto n
at:
	aZ = *(*int32)(unsafe.Add(a, _consts[147]))
	if aZ != 0 {
		a1 = aZ
		goto av
	}
	a0 = 19950300
	*(*int32)(unsafe.Add(a, _consts[147])) = a0
	a1 = a0
av:
	a2 = Fn9386(m, k, q, t, b+24, a1)
	a = m.M
	if a2 != 0 {
		goto q
	}
	if uint32(K<<8) <= uint32(q) {
		goto q
	}
	if base.B2i32(268435455 < uint32(q)) == 0 {
		Z = k
		q = q << 1
		goto as
	}
	goto au
ar:
	if a3 == 19610276 {
		cr = Fn1829(m, c, l, 10, 0)
		a = m.M
		L = cr
		goto h
	}
	B = Fn2333(m, l)
	a = m.M
	if B == 0 {
		L = -1
		goto h
	}
	cs = Fn3254(m, c, B)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto s
	}
	Fn2323(m, B)
	a = m.M
s:
	L = cs
	goto h
ak:
	ae = 20
	goto al
an:
	af = e << 1
	ag = e
aw:
	if ad != 0 {
		bc = a9
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bc = cx
ax:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(bc+af))))
	if cy == 37 {
		h = ag
		goto c
	}
	bd = ag + 1
	if f != bd {
		af = af + 2
		ag = bd
		goto aw
	}
	goto e
am:
	if ad != 0 {
		goto ay
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g+28)))
	N = e
az:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+N))))
	if cv == 37 {
		h = N
		goto c
	}
	ba = N + 1
	if f != ba {
		N = ba
		goto az
	}
	goto e
ay:
	O = e
aA:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a9+O))))
	if cw == 37 {
		h = O
		goto c
	}
	bb = O + 1
	if f != bb {
		O = bb
		goto aA
	}
	goto e
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aj = cA + e<<2
	ak = e
aB:
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cB == 37 {
		h = ak
		goto c
	}
	bf = ak + 1
	if f != bf {
		aj = aj + 4
		ak = bf
		goto aB
	}
	goto e
aq:
	if e < 0 {
		goto aC
	}
	if e <= h {
		goto aD
	}
aC:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[2]))
	cJ = Fn4454(m, cI, 16788629, cH)
	a = m.M
	Q = -1
	goto g
aD:
	cK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(h <= cK) {
		cL = 0
		cM = *(*int32)(unsafe.Add(a, _consts[2]))
		cN = Fn4454(m, cM, 16789592, cL)
		a = m.M
		Q = -1
		goto g
	}
	cO = Fn3258(m, c, g, e, h)
	a = m.M
	Q = cO
	goto g
aa:
	Fn2582(m, c)
	a = m.M
	goto ab
p:
	goto Z
Y:
	Fn2582(m, c)
	a = m.M
	goto p
}
func Fn8859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, d, s, h, e, A, T, n, g, k, U, B, V, W, X, Y int32
	var Z, aa, ab, ac, C, ad, t, f, o, ae, c, af, ag, ah, ai, D int32
	var E, u, aj, ak, al, am, p, b, an, F, i, ao, G, ap, aq, ar int32
	var as, at, au, av, H, I, J, aw, K, ax, L, v, ay, az, N, aA int32
	var O, w, aB, aC, x, P, aD, y, aE, aF, aG, Q, z, aH int32
	var q, aI, aJ, aK, aL, r, l, R, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, j int64
	_, _, _, _, _ = ak, ay, aB, aE, aH
	S = m.G0
	d = S - 64
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 14 <= uint32(h) {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))))
	aJ = base.I64_rem_u_s(q, aI)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto e
	}
	if aJ == 0 {
		goto f
	}
e:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))))
	aL = base.I64_rem_u_s(q, aK)
	n = base.I32_wrap_i64(aL)
g:
	g = Fn8855(m, h)
	a = m.M
	if g != 0 {
		goto h
	}
	J = 4
i:
	m.G0 = d + 64
	return J
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1152
	*(*int32)(unsafe.Add(a, uint32(d))) = 16938287
	aF = *(*int32)(unsafe.Add(a, _consts[25]))
	aG = m.G0
	Q = 16
	z = aG - Q
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	aH = Fn9572(m, aF, 17033876, d)
	a = m.M
	m.G0 = z + Q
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1152
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16938287
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	x = 16
	P = d + x
	aD = m.G0
	y = aD - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	aE = Fn9572(m, aC, 17033876, P)
	a = m.M
	m.G0 = y + x
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 175
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16938287
	az = *(*int32)(unsafe.Add(a, _consts[25]))
	N = d + 32
	aA = m.G0
	O = 16
	w = aA - O
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	aB = Fn9572(m, az, 17033876, N)
	a = m.M
	m.G0 = w + O
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 175
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 16938287
	aw = *(*int32)(unsafe.Add(a, _consts[25]))
	K = d + 48
	ax = m.G0
	L = 16
	v = ax - L
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	ay = Fn9572(m, aw, 17033876, K)
	a = m.M
	m.G0 = v + L
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))))
	n = T
	goto g
h:
	k = Fn8855(m, h)
	a = m.M
	if k != 0 {
		goto m
	}
	H = g
	I = 4
n:
	Fn9581(m, H)
	a = m.M
	J = I
	goto i
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = 4
	V = *(*int32)(unsafe.Add(a, uint32(s+B)))
	Fn8860(m, U, V, g)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	X = *(*int32)(unsafe.Add(a, uint32(A+B)))
	Fn8860(m, W, X, k)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))))
	Z = base.I32_rem_u_s(n, Y)
	r = q - base.I64_extend_i32_u(n)
	if n == 0 {
		goto o
	}
	if Z == 0 {
		goto p
	}
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))))
	ab = base.I32_rem_u_s(n, aa)
	C = ab
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = g + 4
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	o = 0
	ae = m.G0
	c = ae - 176
	m.G0 = c
	switch ad & 255 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11, 13:
		goto a
	case 12:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938287
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	ak = Fn9489(m, aj, 17033876, c)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))))
	C = ac
	goto q
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn8861(m, al, am, r, e+n-C&255, n)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 14 <= uint32(p) {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	switch p {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3, 10, 11:
		goto G
	case 4:
		goto H
	case 5, 12, 13:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 9:
		goto M
	}
	Fn8862(m, 0, b, l1)
	a = m.M
	i = 16
	j = 64
b:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = k + 4
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn8861(m, ao, ap, j, l1, i)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn8862(m, aq, ar, l1)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 14 <= uint32(as) {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn9581(m, at)
	a = m.M
	Fn9581(m, g)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 14 <= uint32(au) {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Fn9581(m, av)
	a = m.M
	H = k
	I = 0
	goto n
a:
	m.G0 = c + 176
	goto D
r:
	Fn8741(m, f, e, 0)
	a = m.M
	goto a
C:
	E = c + 48
	u = 0
	base.MemoryFill(m, E, u, int32(128))
	R = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	Fn8829(m, u, E, f, c+16, e, u)
	a = m.M
	goto a
B:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	D = 0
	Fn8816(m, D, c+48, f, r, e, D)
	a = m.M
	goto a
A:
	ai = base.I32_div_u_s(o, int32(72))
	Fn8796(m, 11, f, e, ai)
	a = m.M
	goto a
z:
	ah = base.I32_div_u_s(o, int32(104))
	Fn8796(m, 10, f, e, ah)
	a = m.M
	goto a
y:
	ag = base.I32_div_u_s(o, int32(136))
	Fn8796(m, 8, f, e, ag)
	a = m.M
	goto a
x:
	af = base.I32_div_u_s(o, int32(144))
	Fn8796(m, 9, f, e, af)
	a = m.M
	goto a
w:
	Fn8769(m, 0, e, f)
	a = m.M
	goto a
v:
	Fn8774(m, 0, e, f)
	a = m.M
	goto a
u:
	Fn8760(m, 0, e, f)
	a = m.M
	goto a
t:
	Fn8765(m, 0, e, f)
	a = m.M
	goto a
s:
	Fn8751(m, f, e, 0)
	a = m.M
	goto a
c:
	i = F
	j = 128
	goto b
I:
	Fn8862(m, p, b, l1)
	a = m.M
	F = 64
	goto c
H:
	Fn8862(m, 4, b, l1)
	a = m.M
	F = 48
	goto c
G:
	Fn8862(m, p, b, l1)
	a = m.M
	i = 32
	j = 64
	goto b
F:
	Fn8862(m, 2, b, l1)
	a = m.M
	i = 28
	j = 64
	goto b
E:
	Fn8862(m, 1, b, l1)
	a = m.M
	i = 20
	j = 64
	goto b
M:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = a6
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = a5
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = a4
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l1))) = aZ
	i = 64
	j = 72
	goto b
L:
	aT = *(*int64)(unsafe.Add(a, uint32(b)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l1))) = aT
	i = 48
	j = 104
	goto b
K:
	aP = *(*int64)(unsafe.Add(a, uint32(b)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l1))) = aP
	i = 32
	j = 136
	goto b
J:
	aM = *(*int64)(unsafe.Add(a, uint32(b)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l1))) = aM
	i = 28
	j = 144
	goto b
}
func Fn8884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, p, B, C, af, ag, ah, D, ai, aj, E, ak, i, q, F, G int32
	var al, k, H, am, I, J, K, r, an, f, l, L, N, O, ao, n int32
	var ap, s, P, aq, Q, R, t, g, u, v, w, x, ar, b, h, as int32
	var at, S, T, au, U, y, V, av, j, W, z, X, d, Y, aw, ax int32
	var ay, az, Z, aa, aA, A, ab, o, aB, ac, ad, aC, aD, aE, ae, aF int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if p != 0 {
		goto k
	}
	if e == 0 {
		goto l
	}
	return 28
m:
	Fn8874(m, l0, j, 4790)
	a = m.M
	return 1
a:
	return c
c:
	if u != v&base.B2i32(g == 36) {
		c = w
		goto a
	}
	if x&base.B2i32(g == 29) == 0 {
		goto n
	}
	return 40
k:
	if e == 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 120 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if ag != 109 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if ah != 108 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if D == 0 {
		goto o
	}
	if D != 110 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if ai != 115 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	if aj != 0 {
		goto b
	}
	return 39
l:
	B = 0
	C = 1
	g = B
	u = B
	v = C
	w = 40
	x = C
	goto c
p:
	t = 1
	g = i + t
	u = t
	v = k
	w = 38
	x = t
	goto c
b:
	r = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	f = 0
	l = p
	L = r
	N = r
q:
	O = 0
	if L&255 == O {
		n = O
		goto e
	}
	if 36 < uint32(f) {
		goto r
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))))
	if l&255 == ao {
		n = 1
		goto e
	}
r:
	n = 0
e:
	if N&255 == 0 {
		goto f
	}
	if 29 < uint32(f) {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[150]))))
	if l&255 == ap {
		s = 1
		goto s
	}
f:
	s = 0
s:
	if an&255 == 0 {
		goto d
	}
	P = l & 255
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	if P != aq {
		goto d
	}
	switch P + -33 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto d
	default:
		c = 2
		goto a
	}
o:
	E = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	i = 0
	q = p
	F = E
t:
	G = 0
	if F&255 == G {
		k = G
		goto g
	}
	if 36 < uint32(i) {
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[149]))))
	if q&255 == al {
		k = 1
		goto g
	}
u:
	k = 0
g:
	if ak&255 == 0 {
		goto h
	}
	H = q & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	if H != am {
		goto h
	}
	switch H + -33 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
	default:
		c = 2
		goto a
	}
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3+E+i))))
	if I == 0 {
		goto p
	}
	J = 1
	K = i + J
	if K == -1 {
		c = J
		goto a
	}
	i = K
	q = I
	F = k
	goto t
v:
	g = f + 1
	u = 0
	v = n
	w = 40
	x = s
	goto c
w:
	return 1
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3+r+f))))
	if Q == 0 {
		goto v
	}
	R = f + 1
	if R != -1 {
		f = R
		l = Q
		L = n
		N = s
		goto q
	}
	goto w
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	if ar == 0 {
		b = g
		goto i
	}
	if g != -1 {
		goto x
	}
	return 1
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0+404)))
	if h == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if uint32(as) < uint32(b) {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(h+16)))
	V = at
A:
	av = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+404))) = av
	X = V
	d = h
B:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b
	if b == 0 {
		goto C
	}
	base.MemoryCopy(m, X, l3, b)
C:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	if Y == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(aw+b+-1))) = uint8(Y)
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = l2
	ax = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ay != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	if l1 != az+152 {
		goto j
	}
	Z = 0
E:
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(l1+aa))) = Z
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = aA
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	A = 0
	if l2 == A {
		c = A
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if ab == 0 {
		c = A
		goto a
	}
	o = l0 + 636
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
	ac = 0
	ad = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	if aE != 0 {
		goto F
	}
	ae = ac
G:
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, aC, aD, ae)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + -1
	c = ac
	goto a
x:
	b = g + 1
	goto i
y:
	j = Fn8870(m, l0, 28, 4783)
	a = m.M
	if j == 0 {
		c = 1
		goto a
	}
	if 4294967271 < uint32(b) {
		goto m
	}
	W = b + 24
	z = Fn8870(m, l0, W, 4794)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+16))) = z
	if z != 0 {
		goto H
	}
	Fn8874(m, l0, j, 4796)
	a = m.M
	return 1
z:
	S = 1
	if 4294967271 < uint32(b) {
		c = S
		goto a
	}
	T = h + 16
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	U = b + 24
	y = Fn8965(m, l0, au, U, 4775)
	a = m.M
	if y == 0 {
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = U
	*(*int32)(unsafe.Add(a, uint32(T))) = y
	V = y
	goto A
H:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = W
	X = z
	d = j
	goto B
j:
	Z = d
	goto E
F:
	ae = l3
	goto G
}
func Fn9316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, b, bo, ar, as, v, bp, at, au, D, f, c, O, g, w, d int32
	var bq, P, av, br, aw, bs, bt, Q, ax, x, ay, y, az, aA, z, aB int32
	var k, R, aC, S, aD, aE, aF, T, U, aG, V, aH, E, aI, i, W int32
	var l, bu, bv, aJ, bw, r, F, aK, G, bx, e, X, aL, by, bz, aM int32
	var H, bA, Y, aN, aO, bB, bC, j, bD, bE, bF, s, bG, aP, aQ, aR int32
	var bH, aS, aT, aU, bI, Z, bJ, bK, I, bL, aV, aa, aW, aX, bM, aY int32
	var ab, aZ, bN, bO, bP, bQ, a0, ac, A, bR, ad, bS, ae, bT, af, bU int32
	var ag, t, a1, a2, a3, a4, ah, a5, a6, a7, ai, a8, a9, bV, B, aj int32
	var ak, J, ba, K, bW, bb, bc, bd, be, bf, al, bg, bh, L, C, bi int32
	var bj, bX, bY, u, am, bk, an, bl, bZ, ao, ap, bm, n, o, p, q int32
	var N, b0, aq, h int32
	bn = m.G0
	b = bn - 8208
	m.G0 = b
	if l0 != 0 {
		goto x
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	h = bo
a:
	m.G0 = b + 8208
	return h
x:
	ar = 4097
	as = Fn9529(m, l0, 0, ar)
	a = m.M
	if as != 0 {
		goto y
	}
	v = ar
z:
	if v == 0 {
		bp = 0
		*(*int32)(unsafe.Add(a, _consts[26])) = 44
		h = bp
		goto a
	}
	if 4096 <= uint32(v) {
		goto h
	}
	at = 4096 - v
	au = v + 1
	if au == 0 {
		goto A
	}
	base.MemoryCopy(m, b+4096+at, l0, au)
A:
	D = 0
	f = at
	c = D
	O = D
	g = D
	w = D
i:
	d = b + 4096 + f
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bq != 47 {
		goto B
	}
	P = 1
	av = f + P
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b+4096+av))))
	aw = 47
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aw)
	if br != aw {
		Q = P
		goto k
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bs == 47 {
		Q = P
		goto k
	}
	bt = 47
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bt)
	Q = 2
k:
	n = av
	o = Q
	p = 0
	q = 0
c:
	N = n
C:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+4096+N))))
	if b0 == 47 {
		N = N + 1
		goto C
	}
	f = N + 0
	c = o
	g = p
	w = q
	goto i
y:
	v = as - l0
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 37
	h = 0
	goto a
h:
	aq = 19949944
	goto j
B:
	if d&3 == 0 {
		k = d
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax != 0 {
		goto D
	}
	W = d
l:
	l = W - d
	if l|w == 0 {
		goto E
	}
	if l != 1 {
		goto m
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu != 46 {
		goto m
	}
	n = f + 1
	o = c
	p = g
	q = w
	goto c
n:
	bm = 0
	n = e
	o = bm
	p = g
	q = bm
	goto c
E:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(aX)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bM == 47 {
		an = c
		goto o
	}
	aY = b + 4096
	ab = *(*int32)(unsafe.Add(a, _consts[151]))
	if aY != 0 {
		goto F
	}
	aZ = Fn9538(m, ab)
	a = m.M
	if aZ != 0 {
		a0 = aZ
		goto p
	}
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = 48
	ac = bN
q:
	if ac == 0 {
		h = aX
		goto a
	}
	A = b + 4096
	if A&3 == 0 {
		t = A
		goto e
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))))
	if bR != 0 {
		goto G
	}
	aj = A - A
H:
	if g != 0 {
		goto I
	}
	L = 0
	C = aj
J:
	bi = c - L
	if c == L {
		u = C
		goto r
	}
	bj = b + 4096 + C
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bj+-1))))
	if bX == 47 {
		u = C
		goto r
	}
	bY = 47
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bY)
	u = C + 1
r:
	am = bi + u
	if uint32(am+-4095) < 4294963200 {
		goto h
	}
	bk = bi + 1
	if bk == 0 {
		goto K
	}
	base.MemoryCopy(m, b+u, b+L, bk)
K:
	if u == 0 {
		an = am
		goto o
	}
	base.MemoryCopy(m, b, b+4096, u)
	an = am
o:
	if l1 == 0 {
		goto L
	}
	bl = an + 1
	if bl != 0 {
		goto M
	}
	h = l1
	goto a
b:
	W = i
	goto l
d:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	aC = -2139062144
	if (16843008-R|R)&aC != aC {
		V = k
		goto s
	}
	S = k
	aD = R
N:
	aE = aD ^ 791621423
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		V = S
		goto s
	}
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aG = -2139062144
	if (16843008-U|U)&aG == aG {
		S = T
		aD = U
		goto N
	}
	V = T
s:
	aH = V + -1
O:
	E = aH + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aI == 0 {
		i = E
		goto b
	}
	if aI != 47 {
		aH = E
		goto O
	}
	i = E
	goto b
P:
	x = d + 1
	if x&3 != 0 {
		goto Q
	}
	k = x
	goto d
D:
	if ax != 47 {
		goto P
	}
	W = d
	goto l
Q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ay == 0 {
		i = x
		goto b
	}
	if ay == 47 {
		i = x
		goto b
	}
	y = d + 2
	if y&3 == 0 {
		k = y
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if az == 0 {
		i = y
		goto b
	}
	if az == 47 {
		i = y
		goto b
	}
	aA = 3
	z = d + aA
	if z&aA == 0 {
		k = z
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aB == 0 {
		i = z
		goto b
	}
	if aB == 47 {
		i = z
		goto b
	}
	k = d + 4
	goto d
m:
	if c != 0 {
		goto R
	}
	r = l
	F = f
t:
	aK = 19949944
	G = r + c
	if 4095 < uint32(G) {
		aq = aK
		goto j
	}
	if r == 0 {
		goto S
	}
	base.MemoryCopy(m, b+c, b+4096+F, r)
S:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b+G))) = uint8(bx)
	e = F + r
	X = 1
	if l != 2 {
		H = X
		goto g
	}
	aL = b + 4096 + e
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aL+-2))))
	if by != 46 {
		H = X
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aL+-1))))
	if bz != 46 {
		H = X
		goto g
	}
	if uint32(g*3) < uint32(c) {
		goto T
	}
	n = e
	o = G
	p = g + 1
	q = w
	goto c
R:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+-1))))
	if bv == 47 {
		r = l
		F = f
		goto t
	}
	if f == 0 {
		goto h
	}
	aJ = f + -1
	bw = 47
	*(*uint8)(unsafe.Add(a, uint32(b+4096+aJ))) = uint8(bw)
	r = l + 1
	F = aJ
	goto t
U:
	Z = O + 1
	if Z != 40 {
		goto V
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = 32
	h = bJ
	goto a
W:
	if l != 0 {
		goto X
	}
	aU = c
Y:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(b+4096+e))))
	n = e
	o = aU
	p = g
	q = bI
	goto c
u:
	s = c
Z:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+s))))
	if bG == 47 {
		goto aa
	}
	aP = s + -1
	if aP == 0 {
		goto n
	}
	s = aP
	goto Z
g:
	bA = m.G0
	Y = bA - 16
	m.G0 = Y
	aN = Fn9258(m, b, Y+12, 19949976, 19949980, 1)
	a = m.M
	aO = -1
	if aN != aO {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 44
	j = aO
ac:
	m.G0 = Y + 16
	if j == e {
		aq = aK
		goto j
	}
	if j != 0 {
		goto ad
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = 44
	h = bD
	goto a
T:
	aM = 0
	if w == aM {
		goto u
	}
	H = aM
	goto g
ab:
	bB = *(*int32)(unsafe.Add(a, _consts[143]))
	bC = Fn9236(m, aN, bB, b+4096, e)
	a = m.M
	j = bC
	goto ac
ad:
	if -1 < j {
		goto U
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[26]))
	if bF != 28 {
		h = bE
		goto a
	}
	if H != 0 {
		goto W
	}
	if c == 0 {
		goto n
	}
	goto u
aa:
	aQ = 0
	if s == 1 {
		n = e
		o = 1
		p = g
		q = aQ
		goto c
	}
	aR = s + -1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bH != 47 {
		goto ae
	}
	aS = 2
af:
	if s != 2 {
		goto ag
	}
	aT = aS
ah:
	n = e
	o = aT
	p = g
	q = aQ
	goto c
ae:
	aS = aR
	goto af
ag:
	aT = aR
	goto ah
X:
	aU = G
	goto Y
V:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b+4096+j+-1))))
	if bK != 47 {
		aV = e
		goto ai
	}
	I = e
aj:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b+4096+I))))
	if bL == 47 {
		I = I + 1
		goto aj
	}
	aV = I + 0
ai:
	aa = aV - j
	if j == 0 {
		f = aa
		O = Z
		goto i
	}
	aW = b + 4096
	base.MemoryCopy(m, aW+aa, aW, j)
	f = aa
	O = Z
	goto i
p:
	ac = a0
	goto q
F:
	bO = Fn9540(m, ab)
	a = m.M
	if !(uint32(bO+1) <= 4097) {
		bP = 0
		*(*int32)(unsafe.Add(a, _consts[26])) = 68
		ac = bP
		goto q
	}
	bQ = Fn9536(m, aY, ab)
	a = m.M
	a0 = bQ
	goto p
f:
	aj = B - A
	goto H
e:
	a1 = t + -5
	a2 = t + -4
ak:
	a3 = 4
	a4 = a1 + a3
	ah = a2 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a6 = -2139062144
	if (16843008-a5|a5)&a6 == a6 {
		a1 = a4
		a2 = ah
		goto ak
	}
	a7 = a4
	ai = ah
al:
	a8 = 1
	a9 = a7 + a8
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bV != 0 {
		a7 = a9
		ai = ai + a8
		goto al
	}
	B = a9
	goto f
G:
	ad = b + 4097
	if ad&3 == 0 {
		t = ad
		goto e
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))))
	if bS == 0 {
		B = ad
		goto f
	}
	ae = b + 4098
	if ae&3 == 0 {
		t = ae
		goto e
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))))
	if bT == 0 {
		B = ae
		goto f
	}
	af = b + 4099
	if af&3 == 0 {
		t = af
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))))
	if bU == 0 {
		B = af
		goto f
	}
	ag = b + 4100
	if ag&3 != 0 {
		B = ag
		goto f
	}
	t = ag
	goto e
I:
	ak = 0
	J = aj
	ba = g
am:
	if uint32(J) < 2 {
		bc = J
		goto v
	}
	K = J
an:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+4095+K))))
	if bW != 47 {
		goto ao
	}
	bd = K
	be = -1
ap:
	bf = ak + 2
	if uint32(bf) < uint32(c) {
		goto aq
	}
	al = bf
ar:
	bg = be + bd
	bh = ba + -1
	if bh != 0 {
		ak = al
		J = bg
		ba = bh
		goto am
	}
	L = al
	C = bg
	goto J
v:
	bd = bc
	be = 0
	goto ap
as:
	bc = 1
	goto v
ao:
	bb = K + -1
	if 1 < uint32(bb) {
		K = bb
		goto an
	}
	goto as
aq:
	al = ak + 3
	goto ar
L:
	bZ = Fn9540(m, b)
	a = m.M
	ao = bZ + 1
	ap = Fn9577(m, ao)
	a = m.M
	if ap == 0 {
		goto w
	}
	if ao == 0 {
		goto w
	}
	base.MemoryCopy(m, ap, b, ao)
w:
	h = ap
	goto a
M:
	base.MemoryCopy(m, l1, b, bl)
	h = l1
	goto a
}
