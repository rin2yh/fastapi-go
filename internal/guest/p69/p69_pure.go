//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68"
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, bx, 16915269)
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
	Fn3722(m, n)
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
	Fn4734(m, 16797950, 17037819)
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
	F = Fn3603(m, 1, cX)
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
	e = Fn4698(m, cZ, 36)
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
	I = Fn2362(m, 4)
	a = m.M
	if I != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = Fn1132(m, bH)
	a = m.M
b:
	be = l0 + 88
	cN = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cN + -1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bE, 16915269)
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
	Fn3722(m, p)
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
	bK = Fn4805(m)
	a = m.M
	bL = Fn3721(m, bK, 1)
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
	bQ = Fn4117(m)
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
	bT = Fn4805(m)
	a = m.M
	bU = Fn3721(m, bT, 1)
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
	bZ = Fn4117(m)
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
	Fn2365(m, f)
	a = m.M
	goto b
ab:
	Fn2365(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = Fn1132(m, cL)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bG
	Fn2365(m, I)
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
	aa = Fn3603(m, 1, ct)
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
	d = Fn4698(m, cH, 36)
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
	Fn2365(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = Fn1132(m, co)
	a = m.M
	goto b
U:
	aH = Fn2364(m, y, N)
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
	b3 = Fn4137(m)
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
	Fn2365(m, f)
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
		b4 = Fn4137(m)
		a = m.M
		c = 0
		goto g
	}
	T = S + 12
	j = Fn4698(m, b2, T)
	a = m.M
	if j != 0 {
		goto av
	}
	b5 = Fn4137(m)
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
	k = Fn3603(m, cv+1, cw)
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
func Fn239(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, ac, k, w, ad, ae, bN, af, ag, ah, ai, bO, l, bP, x, bQ int32
	var bR, bS, bT, aj, bU, bV, K, ak, bW, bX, al, bY, am, bZ, an, b0 int32
	var ao, ap, n, y, aq, ar, b1, as, at, au, av, b2, b3, aw, ax, b4 int32
	var b5, b6, ay, az, aA, b7, aB, o, aC, b8, aD, aE, p, z, aF, aG int32
	var b9, aH, aI, aJ, aK, ca, cb, aL, A, cc, cd, ce, aM, aN, aO, cf int32
	var cg, ch, L, ci, aP, cj, aQ, aR, aS, aT, ck, cl, cm, aU, aV, aW int32
	var cn, aX, B, aY, co, aZ, q, a0, r, N, s, cp, a1, cq, a2, cr int32
	var a3, a4, t, a5, a6, a7, a8, cs, ct, cu, O, cv, a9, cw, ba, bb int32
	var bc, bd, be, cx, cy, cz, bf, bg, bh, cA, bi, C, bj, cB, c, D int32
	var f, cC, cD, P, cE, Q, h, cF, d, bk, bl, g, bm, E, F, cG int32
	var G, cH, cI, cJ, cK, bn, cL, cM, bo, cN, R, bp, H, bq, br, cO int32
	var cP, bs, I, cQ, cR, S, cS, cT, cU, i, cV, T, bt, j, U, V int32
	var bu, cW, bv, cX, cY, cZ, c0, c1, bw, bx, by, c2, bz, c3, c4, u int32
	var c5, bA, bB, c6, c7, c8, W, c9, da, db, dc, X, Y, dd, Z, bC int32
	var aa, bD, bE, v, bF, de, df, dg, e, bG, J, dh, bH, di, bI, dj int32
	var bJ, dk, dl, dm, dn, bK, do, bL, dp, b, bM, dq int32
	_, _, _, _, _, _ = cd, cD, cE, cF, dl, dn
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac == 4000 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto A
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != bQ {
		goto j
	}
	bR = Fn64(m, l0)
	a = m.M
	if -1 < bR {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = l
a:
	bM = l0 + 88
	dq = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dq + -1
	return b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bO, 16915269)
	a = m.M
	goto i
A:
	w = m.G0
	ad = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ae = 8192
	if uint32(ad+ae) < uint32(w) {
		ai = 0
		goto C
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bN != 0 {
		ag = 1
		ah = ad
		goto D
	}
	Fn3722(m, k)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ag = base.B2i32(uint32(w) <= uint32(af+ae))
	ah = af
D:
	ai = ag & base.B2i32(uint32(ah+-16384) <= uint32(w))
C:
	m.G0 = w
	if ai == 0 {
		goto i
	}
	goto h
j:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(bT+x<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	bV = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	K = Fn246(m, l0)
	a = m.M
	if K == 0 {
		goto k
	}
	ak = 0
	bW = Fn68(m, ak, 6, l0, 12)
	a = m.M
	if bW == ak {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bX != 0 {
		goto E
	}
	b = K
	goto a
B:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bS != 0 {
		b = l
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		b = l
		goto a
	}
	ao = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	if ap == 4000 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto F
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	al = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(bY+88)))
	if am == al {
		an = al
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = bZ
G:
	if an == 0 {
		b = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b3 != 0 {
		goto d
	}
	aw = l0 + 88
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax + 1
	if ax == 4000 {
		goto H
	}
	b4 = Fn4805(m)
	a = m.M
	b5 = Fn3721(m, b4, 1)
	a = m.M
	if b5 == 0 {
		goto I
	}
H:
	Fn95(m, l0)
	a = m.M
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b6 != 0 {
		goto n
	}
	ay = l0 + 8
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = Fn246(m, l0)
	a = m.M
	if aA != 0 {
		o = aA
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 != 0 {
		goto n
	}
	aB = Fn241(m, l0)
	a = m.M
	if aB != 0 {
		o = aB
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = az
n:
	o = 0
o:
	aC = l0 + 88
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8 + -1
	if o == 0 {
		goto d
	}
	aD = l0 + 88
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + 1
	if aE == 4000 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if p != 0 {
		goto J
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, b2, 16915269)
	a = m.M
	goto m
F:
	y = m.G0
	aq = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ar = 8192
	if uint32(aq+ar) < uint32(y) {
		av = 0
		goto K
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if b1 != 0 {
		at = 1
		au = aq
		goto L
	}
	Fn3722(m, n)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(n+788)))
	at = base.B2i32(uint32(y) <= uint32(as+ar))
	au = as
L:
	av = at & base.B2i32(uint32(au+-16384) <= uint32(y))
K:
	m.G0 = y
	if av == 0 {
		goto m
	}
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = l
	goto a
d:
	bL = l0 + 88
	dp = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dp + -1
	goto e
q:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2362(m, 4)
	a = m.M
	if A != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = Fn1132(m, cc)
	a = m.M
b:
	bK = l0 + 88
	do = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = do + -1
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ca, 16915269)
	a = m.M
	goto q
J:
	z = m.G0
	aF = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aG = 8192
	if uint32(aF+aG) < uint32(z) {
		aK = 0
		goto N
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if b9 != 0 {
		aI = 1
		aJ = aF
		goto O
	}
	Fn3722(m, p)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aI = base.B2i32(uint32(z) <= uint32(aH+aG))
	aJ = aH
O:
	aK = aI & base.B2i32(uint32(aJ+-16384) <= uint32(z))
N:
	m.G0 = z
	if aK == 0 {
		goto q
	}
	goto p
M:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ce != 0 {
		goto b
	}
	aM = 0
	aN = 12
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0+aN)))
	if aO != cf {
		L = aO
		goto P
	}
	cg = Fn64(m, l0)
	a = m.M
	if cg < 0 {
		goto Q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = ch
P:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(ci+L<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cj != aN {
		aQ = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aQ = aP
R:
	aR = aQ
S:
	if aR == 0 {
		c = aM
		D = aL
		f = A
		goto c
	}
	aS = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + 1
	if aT == 4000 {
		goto T
	}
	ck = Fn4805(m)
	a = m.M
	cl = Fn3721(m, ck, 1)
	a = m.M
	if cl == 0 {
		goto U
	}
T:
	Fn95(m, l0)
	a = m.M
U:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm != 0 {
		goto r
	}
	aU = l0 + 8
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = Fn246(m, l0)
	a = m.M
	if aW != 0 {
		B = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	cn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cn != 0 {
		goto r
	}
	aX = Fn241(m, l0)
	a = m.M
	if aX != 0 {
		B = aX
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aV
r:
	B = 0
s:
	aY = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = co + -1
	if B == 0 {
		c = aM
		D = aL
		f = A
		goto c
	}
	aZ = 0
	q = A
	a0 = B
	r = aZ
	N = aZ
	s = 1
V:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cp == 0 {
		goto t
	}
	a1 = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*int32)(unsafe.Add(a, uint32(cq+88)))
	if a2 == a1 {
		a3 = a1
		goto W
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a3 = cr
W:
	if a3 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, q)
	a = m.M
	goto b
X:
	Fn2365(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	dn = Fn1132(m, dm)
	a = m.M
	goto b
Y:
	Fn2365(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = Fn1132(m, dk)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	cC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto Z
	}
	cD = Fn4137(m)
	a = m.M
	d = 0
f:
	if d == 0 {
		goto X
	}
	if c < 1 {
		goto u
	}
	bk = c & 3
	if uint32(c) < 4 {
		bp = 0
		goto aa
	}
	bl = 0
	g = bl
	bm = bl
ab:
	E = 4
	F = d + E
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	G = f + g
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(cG+g))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	cJ = *(*int32)(unsafe.Add(a, uint32(G+E)))
	*(*int32)(unsafe.Add(a, uint32(cI+g+E))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	bn = 8
	cL = *(*int32)(unsafe.Add(a, uint32(G+bn)))
	*(*int32)(unsafe.Add(a, uint32(cK+g+bn))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	bo = 12
	cN = *(*int32)(unsafe.Add(a, uint32(G+bo)))
	*(*int32)(unsafe.Add(a, uint32(cM+g+bo))) = cN
	R = bm + E
	if c&2147483644 != R {
		g = g + 16
		bm = R
		goto ab
	}
	if bk == 0 {
		goto u
	}
	bp = R
aa:
	H = bp << 2
	bq = bk
ac:
	br = 4
	cO = *(*int32)(unsafe.Add(a, uint32(d+br)))
	cP = *(*int32)(unsafe.Add(a, uint32(f+H)))
	*(*int32)(unsafe.Add(a, uint32(cO+H))) = cP
	bs = bq + -1
	if bs != 0 {
		H = H + br
		bq = bs
		goto ac
	}
u:
	Fn2365(m, f)
	a = m.M
	I = l0 + 88
	cQ = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ + -1
	if d != 0 {
		goto ad
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	S = Fn3603(m, 1, cR)
	a = m.M
	if S != 0 {
		goto ae
	}
	u = 0
g:
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c5 + -1
	if u == 0 {
		goto e
	}
	bA = 12
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+bA)))
	if bB != c6 {
		W = bB
		goto af
	}
	c7 = Fn64(m, l0)
	a = m.M
	if c7 < 0 {
		goto ag
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = c8
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+W<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if db != bA {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
v:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dc != 0 {
		goto e
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Y+-1 < X {
		v = X
		goto w
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = Y<<2 + dd + -4
	bC = Y
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	bD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bD+-4) < 3 {
		goto ai
	}
	if bD != 0 {
		v = aa
		goto w
	}
ai:
	bE = bC + -1
	if 0 < bE {
		Z = Z + -4
		bC = bE
		goto ah
	}
	v = aa
w:
	if v == 0 {
		b = X
		goto a
	}
	bF = 20
	de = *(*int32)(unsafe.Add(a, uint32(v+bF)))
	df = *(*int32)(unsafe.Add(a, uint32(v+24)))
	dg = *(*int32)(unsafe.Add(a, uint32(l0+bF)))
	e = Fn4698(m, dg, 36)
	a = m.M
	if e != 0 {
		goto aj
	}
	J = 0
ak:
	if J == 0 {
		goto al
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dh == 0 {
		b = J
		goto a
	}
al:
	bH = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = *(*int32)(unsafe.Add(a, uint32(di+88)))
	if bI == bH {
		bJ = bH
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	bJ = dj
am:
	if bJ == 0 {
		b = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aR = 0
	goto S
an:
	c = r + 1
	D = a6
	f = t
	goto c
ao:
	c = r + 1
	D = a6
	f = t
	goto c
t:
	if r != s {
		t = q
		a5 = s
		goto ap
	}
	a4 = Fn2364(m, q, s<<3)
	a = m.M
	if a4 == 0 {
		goto Y
	}
	t = a4
	a5 = s << 1
ap:
	*(*int32)(unsafe.Add(a, uint32(t+N))) = a0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0+a7)))
	if a8 != cs {
		O = a8
		goto aq
	}
	ct = Fn64(m, l0)
	a = m.M
	if ct < 0 {
		goto ar
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = cu
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cv+O<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cw != a7 {
		ba = 0
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + 1
	ba = a9
as:
	bb = ba
at:
	if bb == 0 {
		goto ao
	}
	bc = 1
	bd = l0 + 88
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be + bc
	if be == 4000 {
		goto au
	}
	cx = Fn4805(m)
	a = m.M
	cy = Fn3721(m, cx, 1)
	a = m.M
	if cy == 0 {
		goto av
	}
au:
	Fn95(m, l0)
	a = m.M
av:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cz != 0 {
		goto x
	}
	bf = l0 + 8
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn246(m, l0)
	a = m.M
	if bh != 0 {
		C = bh
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	cA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cA != 0 {
		goto x
	}
	bi = Fn241(m, l0)
	a = m.M
	if bi != 0 {
		C = bi
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bg
x:
	C = 0
y:
	bj = l0 + 88
	cB = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cB + -1
	if C == 0 {
		goto an
	}
	q = t
	a0 = C
	r = r + bc
	N = N + 4
	s = a5
	goto V
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = 0
	goto at
Z:
	if c != 0 {
		goto aw
	}
	P = 0
ax:
	if !(uint32(P) < 4294967284) {
		cE = Fn4137(m)
		a = m.M
		d = 0
		goto f
	}
	Q = P + 12
	h = Fn4698(m, cC, Q)
	a = m.M
	if h != 0 {
		goto ay
	}
	cF = Fn4137(m)
	a = m.M
	d = 0
	goto f
aw:
	P = c<<2 + -4
	goto ax
ay:
	if Q == 0 {
		goto az
	}
	base.MemoryFill(m, h, int32(0), Q)
az:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	d = h
	goto f
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	cU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn3603(m, cT+1, cU)
	a = m.M
	if i != 0 {
		goto aA
	}
	u = 0
	goto g
ae:
	cS = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = o
	u = S
	goto g
aA:
	cV = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = o
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T < 2 {
		goto z
	}
	if T == 2 {
		bx = 1
		goto aB
	}
	bt = T + -1
	j = 4
	U = 0
aC:
	V = 4
	bu = i + V
	cW = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = d + V
	cX = *(*int32)(unsafe.Add(a, uint32(bv)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+j+-4)))
	*(*int32)(unsafe.Add(a, uint32(cW+j))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+j)))
	*(*int32)(unsafe.Add(a, uint32(cZ+j+V))) = c1
	bw = U + 2
	if bt&-2 != bw {
		j = j + 8
		U = bw
		goto aC
	}
	if bt&1 == 0 {
		goto z
	}
	bx = U + 3
aB:
	by = 4
	c2 = *(*int32)(unsafe.Add(a, uint32(i+by)))
	bz = bx << 2
	c3 = *(*int32)(unsafe.Add(a, uint32(d+by)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+bz+-4)))
	*(*int32)(unsafe.Add(a, uint32(c2+bz))) = c4
z:
	u = i
	goto g
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto v
aj:
	bG = 28
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	*(*int32)(unsafe.Add(a, uint32(e+32))) = df
	*(*int32)(unsafe.Add(a, uint32(e+bG))) = de
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bU
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bV
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+4))) = u
	J = e
	goto ak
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, bm, 16915269)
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
	Fn3722(m, h)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, bE, 16915269)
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
	Fn3722(m, j)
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
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bR = Fn89(m, l0, bH, bL, ap, bP, ar, 16837253, an)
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
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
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
	b6 = Fn89(m, l0, bW, b0, aF, b4, aH, 16837253, aD)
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
	g = Fn4698(m, cz, 16)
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
	ct = Fn3505(m, ba, Y, X, cq, cr, cs)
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
func Fn319(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, e, u, L, N, by, O, P, Q, R, bz, d, bA, S, c int32
	var bB, bC, bD, w, bE, T, bF, U, V, bG, f, bH, W, bI, X, bJ int32
	var Y, bK, Z, bL, bM, bN, x, bO, aa, bP, ab, ac, bQ, g, bR, ad int32
	var bS, ae, bT, af, bU, ag, bV, bW, bX, y, bY, ah, bZ, ai, aj, b0 int32
	var h, b1, ak, b2, al, b3, am, b4, an, b5, b6, b7, z, b8, ao, b9 int32
	var ap, aq, ar, as, ca, v, cb, i, cc, cd, ce, cf, j, cg, at, ch int32
	var au, ci, av, cj, aw, ck, cl, cm, A, cn, ax, co, ay, az, cp, k int32
	var cq, aA, cr, aB, cs, aC, ct, aD, cu, cv, cw, B, cx, aE, cy, aF int32
	var aG, cz, l, cA, aH, cB, aI, cC, aJ, cD, aK, cE, cF, cG, C, cH int32
	var aL, cI, aM, aN, cJ, n, cK, aO, cL, aP, cM, aQ, cN, aR, cO, cP int32
	var cQ, D, cR, aS, cS, aT, aU, cT, o, cU, aV, cV, aW, cW, aX, cX int32
	var aY, cY, cZ, c0, E, c1, aZ, c2, a0, a1, c3, p, c4, a2, c5, a3 int32
	var c6, a4, c7, a5, c8, c9, da, F, db, a6, dc, a7, a8, dd, q, de int32
	var a9, df, ba, dg, bb, dh, bc, di, dj, dk, G, dl, bd, dm, be, bf int32
	var dn, r, do, bg, dp, bh, dq, bi, dr, bj, ds, dt, du, H, dv, bk int32
	var dw, bl, bm, dx, s, dy, bn, dz, bo, dA, bp, dB, bq, dC, dD, dE int32
	var I, dF, br, dG, bs, bt, dH, t, dI, bu, dJ, bv, dK, bw, b, bx int32
	var dL int32
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA != 0 {
		b = d
		goto a
	}
	S = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != bB {
		w = c
		goto f
	}
	bC = Fn64(m, l0)
	a = m.M
	if bC < 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bD
f:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(bE+w<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if bF != 36 {
		U = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	U = T
h:
	V = U
i:
	if V == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn4698(m, bG, 4)
	a = m.M
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
k:
	if f == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bH == 0 {
		b = f
		goto a
	}
l:
	W = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(bI+88)))
	if X == W {
		Y = W
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = bJ
m:
	if Y == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	bx = l0 + 88
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dL + -1
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bz, 16915269)
	a = m.M
	goto c
e:
	u = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(e+788)))
	N = 8192
	if uint32(L+N) < uint32(u) {
		R = 0
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if by != 0 {
		P = 1
		Q = L
		goto o
	}
	Fn3722(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e+788)))
	P = base.B2i32(uint32(u) <= uint32(O+N))
	Q = O
o:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(u))
n:
	m.G0 = u
	if R == 0 {
		goto c
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK != 0 {
		b = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Z != bL {
		x = Z
		goto p
	}
	bM = Fn64(m, l0)
	a = m.M
	if bM < 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bN
p:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(bO+x<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bP != 37 {
		ab = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	ab = aa
r:
	ac = ab
s:
	if ac == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn4698(m, bQ, 4)
	a = m.M
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
u:
	if g == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		b = g
		goto a
	}
v:
	ad = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if ae == ad {
		af = ad
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = bT
w:
	if af == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU != 0 {
		b = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != bV {
		y = ag
		goto x
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = bX
x:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(bY+y<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bZ != 38 {
		ai = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	ai = ah
z:
	aj = ai
A:
	if aj == 0 {
		goto B
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn4698(m, b0, 4)
	a = m.M
	if h == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
C:
	if h == 0 {
		goto D
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b1 == 0 {
		b = h
		goto a
	}
D:
	ak = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(b2+88)))
	if al == ak {
		am = ak
		goto E
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = b3
E:
	if am == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto s
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b4 != 0 {
		b = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if an != b5 {
		z = an
		goto F
	}
	b6 = Fn64(m, l0)
	a = m.M
	if b6 < 0 {
		goto G
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = b7
F:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(b8+z<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if b9 != 50 {
		ap = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	ap = ao
H:
	aq = ap
I:
	if aq == 0 {
		goto J
	}
	ar = 5
	as = 4
	ca = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = Fn4698(m, ca, as)
	a = m.M
	if v == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as
K:
	cb = m.G0
	i = cb - 16
	m.G0 = i
	if v != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
d:
	m.G0 = i + 16
	if j == 0 {
		goto M
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cg == 0 {
		b = j
		goto a
	}
M:
	at = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(ch+88)))
	if au == at {
		av = at
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = ci
N:
	if av == 0 {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = 0
	goto A
J:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		b = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aw != ck {
		A = aw
		goto O
	}
	cl = Fn64(m, l0)
	a = m.M
	if cl < 0 {
		goto P
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = cm
O:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(cn+A<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(ax)))
	if co != 39 {
		ay = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	ay = ax
Q:
	az = ay
R:
	if az == 0 {
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn4698(m, cp, 4)
	a = m.M
	if k == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
T:
	if k == 0 {
		goto U
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cq == 0 {
		b = k
		goto a
	}
U:
	aA = 0
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, uint32(cr+88)))
	if aB == aA {
		aC = aA
		goto V
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = cs
V:
	if aC == 0 {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = 0
	goto I
L:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if ar <= cc {
		j = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = 16838310
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ar
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	cf = Fn88(m, l0, ce, cd, 16867267, i)
	a = m.M
	j = cf
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	ct = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ct != 0 {
		b = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aD != cu {
		B = aD
		goto W
	}
	cv = Fn64(m, l0)
	a = m.M
	if cv < 0 {
		goto X
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = cw
W:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(cx+B<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cy != 40 {
		aF = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aF = aE
Y:
	aG = aF
Z:
	if aG == 0 {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn4698(m, cz, 4)
	a = m.M
	if l == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
ab:
	if l == 0 {
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cA == 0 {
		b = l
		goto a
	}
ac:
	aH = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(cB+88)))
	if aI == aH {
		aJ = aH
		goto ad
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aJ = cC
ad:
	if aJ == 0 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = 0
	goto R
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cD != 0 {
		b = d
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != cE {
		C = aK
		goto ae
	}
	cF = Fn64(m, l0)
	a = m.M
	if cF < 0 {
		goto af
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = cG
ae:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(cH+C<<2)))
	cI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cI != 41 {
		aM = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	aM = aL
ag:
	aN = aM
ah:
	if aN == 0 {
		goto ai
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = Fn4698(m, cJ, 4)
	a = m.M
	if n == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 12
aj:
	if n == 0 {
		goto ak
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cK == 0 {
		b = n
		goto a
	}
ak:
	aO = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*int32)(unsafe.Add(a, uint32(cL+88)))
	if aP == aO {
		aQ = aO
		goto al
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = cM
al:
	if aQ == 0 {
		b = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = 0
	goto Z
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cN != 0 {
		b = d
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aR != cO {
		D = aR
		goto am
	}
	cP = Fn64(m, l0)
	a = m.M
	if cP < 0 {
		goto an
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = cQ
am:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(cR+D<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cS != 42 {
		aT = 0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aT = aS
ao:
	aU = aT
ap:
	if aU == 0 {
		goto aq
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = Fn4698(m, cT, 4)
	a = m.M
	if o == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 10
ar:
	if o == 0 {
		goto as
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU == 0 {
		b = o
		goto a
	}
as:
	aV = 0
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(cV+88)))
	if aW == aV {
		aX = aV
		goto at
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = cW
at:
	if aX == 0 {
		b = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto ah
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cX != 0 {
		b = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aY != cY {
		E = aY
		goto au
	}
	cZ = Fn64(m, l0)
	a = m.M
	if cZ < 0 {
		goto av
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = c0
au:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c1+E<<2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if c2 != 43 {
		a0 = 0
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	a0 = aZ
aw:
	a1 = a0
ax:
	if a1 == 0 {
		goto ay
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = Fn4698(m, c3, 4)
	a = m.M
	if p == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 11
az:
	if p == 0 {
		goto aA
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c4 == 0 {
		b = p
		goto a
	}
aA:
	a2 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*int32)(unsafe.Add(a, uint32(c5+88)))
	if a3 == a2 {
		a4 = a2
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = c6
aB:
	if a4 == 0 {
		b = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aU = 0
	goto ap
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c7 != 0 {
		b = d
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a5 != c8 {
		F = a5
		goto aC
	}
	c9 = Fn64(m, l0)
	a = m.M
	if c9 < 0 {
		goto aD
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = da
aC:
	db = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(db+F<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if dc != 44 {
		a7 = 0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	a7 = a6
aE:
	a8 = a7
aF:
	if a8 == 0 {
		goto aG
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = Fn4698(m, dd, 4)
	a = m.M
	if q == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
aH:
	if q == 0 {
		goto aI
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if de == 0 {
		b = q
		goto a
	}
aI:
	a9 = 0
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(df+88)))
	if ba == a9 {
		bb = a9
		goto aJ
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = dg
aJ:
	if bb == 0 {
		b = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = 0
	goto ax
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	dh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dh != 0 {
		b = d
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	di = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bc != di {
		G = bc
		goto aK
	}
	dj = Fn64(m, l0)
	a = m.M
	if dj < 0 {
		goto aL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = dk
aK:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(dl+G<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dm != 45 {
		be = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	be = bd
aM:
	bf = be
aN:
	if bf == 0 {
		goto aO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = Fn4698(m, dn, 4)
	a = m.M
	if r == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 9
aP:
	if r == 0 {
		goto aQ
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if do == 0 {
		b = r
		goto a
	}
aQ:
	bg = 0
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*int32)(unsafe.Add(a, uint32(dp+88)))
	if bh == bg {
		bi = bg
		goto aR
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = dq
aR:
	if bi == 0 {
		b = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a8 = 0
	goto aF
aO:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	dr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dr != 0 {
		b = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ds = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bj != ds {
		H = bj
		goto aS
	}
	dt = Fn64(m, l0)
	a = m.M
	if dt < 0 {
		goto aT
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = du
aS:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(dv+H<<2)))
	dw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dw != 46 {
		bl = 0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	bl = bk
aU:
	bm = bl
aV:
	if bm == 0 {
		goto aW
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = Fn4698(m, dx, 4)
	a = m.M
	if s == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 7
aX:
	if s == 0 {
		goto aY
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dy == 0 {
		b = s
		goto a
	}
aY:
	bn = 0
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, uint32(dz+88)))
	if bo == bn {
		bp = bn
		goto aZ
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	bp = dA
aZ:
	if bp == 0 {
		b = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bf = 0
	goto aN
aW:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	dB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dB != 0 {
		b = d
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bq != dC {
		I = bq
		goto a0
	}
	dD = Fn64(m, l0)
	a = m.M
	if dD < 0 {
		goto a1
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = dE
a0:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(dF+I<<2)))
	dG = *(*int32)(unsafe.Add(a, uint32(br)))
	if dG != 48 {
		bs = 0
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	bs = br
a2:
	bt = bs
a3:
	if bt == 0 {
		goto a4
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn4698(m, dH, 4)
	a = m.M
	if t == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 13
a5:
	if t == 0 {
		goto a6
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dI == 0 {
		b = t
		goto a
	}
a6:
	bu = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*int32)(unsafe.Add(a, uint32(dJ+88)))
	if bv == bu {
		bw = bu
		goto a7
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = dK
a7:
	if bw == 0 {
		b = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bm = 0
	goto aV
a4:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = 0
	goto a3
}
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bS, l, U, bT, ay, V, W, bU, z, bV, az, bW, v, aA, aB, w int32
	var A, aC, aD, aE, X, aF, bX, bY, aG, aH, bZ, x, b0, b1, b2, b3 int32
	var b4, n, B, y, Y, aI, aJ, Z, C, aa, ab, aK, aL, aM, ac, aN int32
	var b5, aO, ad, ae, j, b6, s, af, b7, b8, b9, ca, aP, aQ, t, cb int32
	var aR, cc, aS, ag, aT, aU, cd, o, aV, aW, p, aX, aY, D, ah, E int32
	var ai, aj, aZ, a0, a1, ak, a2, ce, a3, al, am, an, a4, a5, a6, a7 int32
	var cf, cg, ch, F, ao, a8, G, H, ci, cj, a9, q, ba, bb, bc, bd int32
	var ap, be, ck, bf, cl, g, bg, bh, I, J, cm, cn, bi, r, bj, bk int32
	var bl, bm, aq, bn, co, bo, cp, ar, b, as, bp, cq, cr, u, bq, br int32
	var cs, e, ct, K, cu, cv, cw, cx, cy, bs, cz, bt, cA, cB, bu, cC int32
	var cD, h, cE, cF, bv, cG, bw, at, cH, cI, au, L, bx, N, by, bz int32
	var bA, i, cJ, cK, bB, cL, bC, av, cM, cN, aw, O, bD, bE, bF, P int32
	var bG, cO, Q, R, bH, ax, bI, bJ, k, c, f, bK, bL, bM, bN, S int32
	var bO, bP, T, bQ, bR, d int32
	_, _, _ = cc, cy, cC
	bS = m.G0
	l = bS - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	switch l1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
k:
	aY = 4
	D = l4 + aY
	ah = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if ah == E {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if ai != 0 {
		goto H
	}
	aj = ah
I:
	if aj != E {
		goto J
	}
	am = 1
s:
	if am != 0 {
		goto r
	}
	an = 0
	if l3 == an {
		d = an
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a4 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4 + 1
K:
	*(*int32)(unsafe.Add(a, uint32(D))) = l0
	d = an
a:
	m.G0 = l + 16
	return d
d:
	if 0 <= p {
		goto L
	}
	d = -1
	goto a
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if Z == C {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if aa != 0 {
		goto M
	}
	ab = Z
N:
	if ab != C {
		goto O
	}
	ae = 1
t:
	if ae != 0 {
		goto k
	}
	j = Fn1649(m, l0)
	a = m.M
	if j != 0 {
		goto P
	}
	d = -1
	goto a
F:
	y = Fn862(m, l2, l0)
	a = m.M
	if y != 0 {
		goto Q
	}
	d = -1
	goto a
E:
	U = 0
	if l0 == U {
		n = U
		goto b
	}
	if l2 == 0 {
		n = U
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bT+84)))
	if ay&67108864 == 0 {
		goto R
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = Fn3721(m, W, 2)
	a = m.M
	if bU == V {
		goto S
	}
	z = W + 88
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	v = Fn3052(m, 16924155)
	a = m.M
	if v == az {
		goto l
	}
	Fn4107(m, W, bW, v)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto l
	}
	Fn2144(m, v)
	a = m.M
l:
	w = 0
	Fn4119(m, 16924106, w)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if A == w {
		n = w
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		n = w
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		n = w
		goto b
	}
	Fn2144(m, A)
	a = m.M
	B = 0
m:
	p = B
	goto d
b:
	B = n
	goto m
R:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if bZ&64 != 0 {
		goto T
	}
	x = l0
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+84)))
	if -1 < b1 {
		goto g
	}
	if -1 < ay {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if b2&1073741824 == 0 {
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+87))))
	if b3&64 == 0 {
		goto g
	}
	b4 = Fn2627(m, x, l2)
	a = m.M
	B = b4
	goto m
S:
	aE = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aE < 1 {
		n = V
		goto b
	}
	X = l2 + 16
	aF = aE
V:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	bY = Fn4118(m, l0, bX)
	a = m.M
	if bY != 0 {
		goto W
	}
	aG = aF + -1
	if aG == 0 {
		n = V
		goto b
	}
	X = X + 4
	aF = aG
	goto V
W:
	B = 1
	goto m
g:
	n = base.B2i32(x == l2)
	goto b
T:
	x = aH
	goto U
Q:
	Y = Fn2163(m, y)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		p = Y
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		p = Y
		goto d
	}
	Fn2144(m, y)
	a = m.M
	p = Y
	goto d
n:
	ae = ad
	goto t
M:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if aM < 1 {
		ad = aL
		goto n
	}
	ac = aa + 16
	aN = aM
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b5 == C {
		goto Y
	}
	aO = aN + -1
	if aO == 0 {
		ad = aL
		goto n
	}
	ac = ac + 4
	aN = aO
	goto X
Z:
	ad = base.B2i32(C == 20217688)
	goto n
O:
	aK = *(*int32)(unsafe.Add(a, uint32(ab+128)))
	if aK != 0 {
		ab = aK
		goto N
	}
	goto Z
Y:
	ae = 1
	goto t
P:
	b6 = m.G0
	s = b6 - 16
	m.G0 = s
	af = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if af == 20213584 {
		goto h
	}
	if af == 20214160 {
		goto h
	}
	b7 = Fn2627(m, af, 20213584)
	a = m.M
	if b7 != 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	b9 = Fn2627(m, b8, 20214160)
	a = m.M
	if b9 != 0 {
		goto h
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	o = -1
f:
	m.G0 = s + 16
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		p = o
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		p = o
		goto d
	}
	Fn2144(m, j)
	a = m.M
	p = o
	goto d
h:
	ca = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ca != 20225472 {
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aP != -1 {
		aU = aP
		goto u
	}
aa:
	aQ = Fn2165(m, j)
	a = m.M
	if aQ != -1 {
		aU = aQ
		goto u
	}
	t = Fn4125(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	if cb == aR {
		goto ab
	}
	Fn4105(m, t)
	a = m.M
	o = -1
	goto f
u:
	cd = Fn2442(m, l2, j, aU, s+12)
	a = m.M
	o = cd
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
	cc = Fn4103(m, aR, 17037031, s)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		o = -1
		goto f
	}
	ag = -1
	aT = aS + ag
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		o = ag
		goto f
	}
	Fn2144(m, t)
	a = m.M
	o = ag
	goto f
L:
	if p == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l0
	d = 0
	goto a
r:
	a5 = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	a7 = 4
	cf = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+87))))
	if cg&a7 != 0 {
		goto ad
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	F = -1
ae:
	if F < 0 {
		d = a5
		goto a
	}
	ao = 0
	a8 = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	if H == a8 {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7]))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8]))) = cj + -1
	Fn2197(m, H)
	a = m.M
	q = H
ag:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3836)))
	bc = bb + 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ap = q + -8
	*(*int32)(unsafe.Add(a, uint32(bd))) = ap
	be = q + -4
	ck = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | ck&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ao
	bf = ba + 3824
	cl = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cl + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc))) = ap
	g = q
ah:
	if g == 0 {
		d = a5
		goto a
	}
	if l3 == 0 {
		b = ao
		goto v
	}
	bg = 0
	bh = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if J == bh {
		goto ai
	}
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7]))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[8]))) = cn + -1
	Fn2197(m, J)
	a = m.M
	r = J
aj:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 0
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+3836)))
	bl = bk + 4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aq = r + -8
	*(*int32)(unsafe.Add(a, uint32(bm))) = aq
	bn = r + -4
	co = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm | co&3
	*(*int32)(unsafe.Add(a, uint32(r+16))) = bg
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bg
	bo = bj + 3824
	cp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cp + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk
	*(*int32)(unsafe.Add(a, uint32(bl))) = aq
	ar = r
ak:
	if ar != 0 {
		b = ar
		goto v
	}
	k = 1
	c = -1
	f = 0
c:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto w
	}
	Fn2144(m, g)
	a = m.M
w:
	if f == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto o
	}
	Fn2144(m, f)
	a = m.M
o:
	if k == 0 {
		d = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto p
	}
	Fn2144(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		d = c
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		d = c
		goto a
	}
	Fn2144(m, T)
	a = m.M
	d = c
	goto a
q:
	am = al
	goto s
H:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if a1 < 1 {
		al = a0
		goto q
	}
	ak = ai + 16
	a2 = a1
al:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ce == E {
		goto am
	}
	a3 = a2 + -1
	if a3 == 0 {
		al = a0
		goto q
	}
	ak = ak + 4
	a2 = a3
	goto al
an:
	al = base.B2i32(E == 20217688)
	goto q
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(aj+128)))
	if aZ != 0 {
		aj = aZ
		goto I
	}
	goto an
am:
	am = 1
	goto s
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	F = ch
	goto ae
ao:
	g = a8
	goto ah
af:
	a9 = Fn4220(m, 20187664)
	a = m.M
	if a9 == 0 {
		goto ao
	}
	q = a9
	goto ag
v:
	if F == 0 {
		goto x
	}
	as = 16
	bp = F
ap:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+as)))
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*int32)(unsafe.Add(a, uint32(u+788)))
	if uint32(bq) <= uint32(l) {
		goto y
	}
	if uint32(l) < uint32(bq+-16384) {
		goto y
	}
	br = 16909085
	cs = m.G0
	e = cs - 112
	m.G0 = e
	ct = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if uint32(e) < uint32(ct) {
		goto aq
	}
	K = u + 44
	cu = *(*int32)(unsafe.Add(a, uint32(K)))
	if cu != 0 {
		bt = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	cv = *(*int32)(unsafe.Add(a, uint32(u+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = br
	cw = base.I32_div_s(cv-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cw
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	cy = Fn4108(m, u, cx, 16857192, e+16)
	a = m.M
	bs = -1
	cz = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cz + bs
	bt = bs
ar:
	m.G0 = e + 112
	if bt != 0 {
		goto e
	}
y:
	cD = Fn1109(m, cr, l1, l2, l3, l+8)
	a = m.M
	if cD < 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if h == 0 {
		goto i
	}
	if h == 0 {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+84)))
	if cF&33554432 == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
as:
	cG = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bw = g + 8
	at = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cG <= at {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = at + 1
	cH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(cH+at<<2))) = h
	au = 0
A:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < au {
		goto au
	}
	if 1073741823 < L {
		goto B
	}
	bx = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto B
	}
	Fn2144(m, h)
	a = m.M
B:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto e
	}
	bJ = N
av:
	Fn2144(m, bJ)
	a = m.M
e:
	k = 1
	c = -1
	f = b
	goto c
aw:
	ar = bh
	goto ak
ai:
	bi = Fn4220(m, 20187664)
	a = m.M
	if bi == 0 {
		goto aw
	}
	r = bi
	goto aj
x:
	P = Fn1169(m, l0, g, l4)
	a = m.M
	bG = int32(uint32(P) >> 31)
	if P < 0 {
		k = bG
		c = P
		f = b
		goto c
	}
	if l3 == 0 {
		k = bG
		c = P
		f = b
		goto c
	}
	cO = Fn1169(m, l0, b, D)
	a = m.M
	if cO <= -1 {
		goto ax
	}
	k = 0
	c = 0
	f = b
	goto c
aq:
	cA = *(*int32)(unsafe.Add(a, uint32(u+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = br
	cB = base.I32_div_s(cA-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	bu = e + 32
	cC = Fn12657(m, bu, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if i == 0 {
		goto j
	}
	if i == 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+84)))
	if cK&33554432 == 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
ay:
	cL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bC = b + 8
	av = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cL <= av {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = av + 1
	cM = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cM+av<<2))) = i
	aw = 0
D:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if -1 < aw {
		goto aA
	}
	if 1073741823 < O {
		goto e
	}
	bD = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD == 0 {
		bJ = i
		goto av
	}
	goto e
z:
	Fn4147(m, 16960581, 569)
	a = m.M
	au = -1
	goto A
at:
	cI = Fn1566(m, g, h)
	a = m.M
	au = cI
	goto A
au:
	if 1073741823 < L {
		goto i
	}
	bA = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
	goto i
j:
	bF = bp + -1
	if bF != 0 {
		as = as + 4
		bp = bF
		goto ap
	}
	goto x
C:
	Fn4147(m, 16960581, 569)
	a = m.M
	aw = -1
	goto D
az:
	cN = Fn1566(m, b, i)
	a = m.M
	aw = cN
	goto D
aA:
	if 1073741823 < O {
		goto j
	}
	bE = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto j
	}
	Fn2144(m, i)
	a = m.M
	goto j
ax:
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if R == 0 {
		k = Q
		c = -1
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if !(bH <= 1073741823) {
		k = Q
		c = -1
		f = b
		goto c
	}
	ax = -1
	bI = bH + ax
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		k = Q
		c = ax
		f = b
		goto c
	}
	Fn2144(m, R)
	a = m.M
	k = Q
	c = ax
	f = b
	goto c
}
func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if aB == 20190240 {
		goto r
	}
	Fn4147(m, 16961155, 2949)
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
	Fn2144(m, g)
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
	Fn2144(m, h)
	a = m.M
e:
	if C != 2 {
		d = I
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = Fn570(m, aG)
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
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aL, 16924329)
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
	Fn2144(m, c)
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
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = Fn4103(m, aE, 16806929, e)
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
	Fn2144(m, j)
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
	Fn2144(m, k)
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
	Fn2144(m, l)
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
	Fn2144(m, n)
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
	Fn2144(m, o)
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
	Fn2144(m, q)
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
	Fn2144(m, s)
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
	Fn2144(m, c)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aQ, 16954749)
	a = m.M
	goto c
u:
	aM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aN = Fn4230(m, c, c+16, aM, 16984687, i+12, 0)
	a = m.M
	Q = aN
	goto v
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, f, J, p, K, L, N, O, P, aT, Q, aU, R, S, l, T int32
	var w, U, V, W, aV, aW, X, aX, Y, Z, aa, x, ab, q, n, aY int32
	var ac, ad, h, aZ, a0, o, r, ae, a1, a2, a3, i, a4, a5, a6, a7 int32
	var a8, a9, ba, s, af, ag, c, ah, ai, aj, bb, bc, bd, ak, al, be int32
	var t, bf, bg, u, bh, bi, am, an, bj, ao, ap, y, aq, ar, z, bk int32
	var e, bl, bm, bn, as, A, B, at, bo, au, av, bp, bq, aw, ax, C int32
	var ay, az, br, bs, bt, g, aA, aB, d, aC, D, aD, v, E, F, bu int32
	var aE, aF, bv, bw, aG, aH, bx, G, aI, aJ, by, bz, j, aK, aL, aM int32
	var H, aN, aO, aP, k, bA, I, aQ, aR, b int32
	_ = a9
	aS = m.G0
	f = aS - 16
	m.G0 = f
	J = 8
	p = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	L = int32(uint32(K) >> 3)
	if L != 1 {
		goto f
	}
	if p&-8 != 8 {
		goto f
	}
	N = 12
	O = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if (p^K)&3 != 0 {
		goto q
	}
	aT = base.I32_div_s(P, O)
	R = aT
r:
	S = -1
	l = Fn1648(m, R)
	a = m.M
	if l == 0 {
		b = S
		goto a
	}
	if l3 == 0 {
		goto g
	}
	T = 12
	w = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	V = 8
	W = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	if (W^aV)&3 != 0 {
		goto s
	}
	aW = base.I32_rem_s(U, w)
	Y = aW
t:
	Z = Fn1648(m, Y*(1-W&3))
	a = m.M
	if Z != 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		b = S
		goto a
	}
	x = -1
	ab = aa + x
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		b = x
		goto a
	}
	Fn2144(m, l)
	a = m.M
	b = x
a:
	m.G0 = f + 16
	return b
f:
	if uint32(p) < 2408 {
		goto h
	}
	if L-int32(uint32(p)>>3) < 151 {
		goto h
	}
	q = -1
	n = Fn3052(m, 16900213)
	a = m.M
	if n != 0 {
		goto v
	}
	h = 0
w:
	if h == 0 {
		b = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aZ = 0
	a0 = m.G0
	o = a0 - 16
	m.G0 = o
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == aZ {
		goto x
	}
	i = Fn2166(m, h, 16943088)
	a = m.M
	if i != 0 {
		goto y
	}
	c = 0
b:
	m.G0 = o + 16
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if c == 0 {
		b = q
		goto a
	}
	aj = 4
	bb = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&aj == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bd == 2 {
		goto A
	}
z:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, be, 17039902)
	a = m.M
	b = q
	goto a
q:
	Q = -1
	aU = base.I32_div_s(P+Q, O)
	R = aU ^ Q
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	b = 0
	goto a
s:
	X = -1
	aX = base.I32_rem_s(U+X, w)
	Y = w + (aX ^ X)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	goto g
h:
	z = -1
	bk = Fn1710(m, l0, l1, f+12, f+8)
	a = m.M
	if bk < 0 {
		b = z
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e+8)))
	switch bl & 3 {
	case 0:
		goto B
	default:
		k = e
	case 2:
		goto C
	}
e:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA
	if l3 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	b = 0
	goto a
v:
	aY = Fn4396(m, n)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	h = aY
	goto w
x:
	ae = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if ae == 0 {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if a1 != 0 {
		c = 0
		goto b
	}
E:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, r, a3, 16920368)
	a = m.M
	c = a2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	a4 = Fn2184(m, i)
	a = m.M
	if a4 != 0 {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = Fn4108(m, r, a8, 16927714, o)
	a = m.M
	s = a7
G:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		c = s
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		c = s
		goto b
	}
	Fn2144(m, i)
	a = m.M
	c = s
	goto b
F:
	ba = Fn868(m, r, i, 16984738, f)
	a = m.M
	s = ba
	goto G
A:
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if bg&1 == 0 {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&1 != 0 {
		goto I
	}
H:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bj, 17039859)
	a = m.M
	b = q
	goto a
I:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
J:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if l3 == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
K:
	y = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		b = y
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		b = y
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = y
	goto a
m:
	as = 8
	A = *(*int32)(unsafe.Add(a, uint32(l1+as)))
	B = *(*int32)(unsafe.Add(a, uint32(e+as)))
	if 15 < uint32(A|B) {
		goto M
	}
	at = 12
	bo = *(*int32)(unsafe.Add(a, uint32(l1+at)))
	au = 1
	av = 3
	bp = *(*int32)(unsafe.Add(a, uint32(e+at)))
	bq = Fn1690(m, base.I64_extend_i32_s(bo*(au-A&av))+base.I64_extend_i32_s(bp*(au-B&av)))
	a = m.M
	g = bq
c:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		b = z
		goto a
	}
	D = -1
	aD = aC + D
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		b = D
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = D
	goto a
B:
	bn = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bn&3 != 2 {
		k = e
		goto e
	}
	goto m
C:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if bm&3 == 0 {
		goto m
	}
	k = e
	goto e
M:
	aw = 3
	ax = A & aw
	if B&aw != 2 {
		goto O
	}
	if ax != 2 {
		goto P
	}
	C = Fn1713(m, e, l1)
	a = m.M
	if C != 0 {
		goto Q
	}
	g = 0
	goto c
O:
	if ax != 2 {
		goto R
	}
	bs = Fn1712(m, e, l1)
	a = m.M
	g = bs
	goto c
P:
	br = Fn1712(m, l1, e)
	a = m.M
	g = br
	goto c
Q:
	ay = C + 8
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 2 - az&3 | az&-8
	g = C
	goto c
R:
	bt = Fn1713(m, e, l1)
	a = m.M
	g = bt
	goto c
N:
	v = 20252448
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(E|F) {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aE = 1
	aF = 3
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	bw = Fn1690(m, base.I64_extend_i32_s(bu*(aE-F&aF))-base.I64_extend_i32_s(bv*(aE-E&aF)))
	a = m.M
	j = bw
d:
	if j != 0 {
		goto T
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		b = z
		goto a
	}
	H = -1
	aN = aM + H
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		b = H
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = H
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
p:
	k = g
	goto e
S:
	aG = 3
	aH = E & aG
	if F&aG != 2 {
		goto U
	}
	if aH != 2 {
		goto V
	}
	bx = Fn1712(m, v, d)
	a = m.M
	j = bx
	goto d
U:
	if aH != 2 {
		goto W
	}
	by = Fn1713(m, d, v)
	a = m.M
	j = by
	goto d
V:
	G = Fn1713(m, d, v)
	a = m.M
	if G == 0 {
		j = 0
		goto d
	}
	aI = G + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 2 - aJ&3 | aJ&-8
	j = G
	goto d
W:
	bz = Fn1712(m, d, v)
	a = m.M
	j = bz
	goto d
D:
	I = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		b = I
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		b = I
		goto a
	}
	Fn2144(m, k)
	a = m.M
	b = I
	goto a
}
func Fn2016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bS, c, aH, bT, bU, bV, aa, bW, aI, q, bX, bY, aJ, aK, bZ, x int32
	var ab, b0, aL, aM, aN, ac, aO, ad, ae, af, y, aP, b1, aQ, aR, aS int32
	var b2, b3, b4, b5, b6, aT, b7, aU, b8, aV, z, aW, aX, b, ag, b9 int32
	var ca, cb, ah, ai, aj, aY, cc, aZ, a0, ak, cd, r, ce, cf, al, cg int32
	var s, ch, a1, A, a2, am, ci, t, cj, ck, an, cl, u, cm, a3, B int32
	var v, cn, co, C, cp, cq, ao, D, a4, ap, aq, ar, E, a5, F, G int32
	var a6, a7, cr, a8, H, a9, ba, as, bb, cs, ct, at, cu, bc, cv, cw int32
	var cx, cy, au, cz, cA, bd, cB, be, cC, cD, cE, cF, av, d, g, e int32
	var k, l, bf, cG, w, I, aw, J, K, bg, cH, ax, L, bh, bi, cI int32
	var bj, bk, cJ, cK, bl, bm, cL, ay, az, bn, bo, cM, cN, bp, bq, cO int32
	var N, O, br, bs, cP, bt, bu, cQ, bv, bw, cR, cS, bx, by, cT, P int32
	var aA, bz, bA, cU, bB, bC, cV, cW, bD, bE, cX, f, cY, cZ, c0, c1 int32
	var c2, c3, n, o, h, bF, bG, aB, Q, R, S, T, aC, aD, aE, aF int32
	var bH, bI, i, U, j, V, W, bJ, bK, X, bL, bM, c4, Y, bN, bO int32
	var Z, bP, bQ, c5, p, bR, aG int32
	bS = m.G0
	c = bS - 64
	m.G0 = c
	aH = 20199428
	if uint32(l2+-4) < 4294967294 {
		p = aH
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
	aa = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aa == 0 {
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aI = aa + base.B2i32(bW == 64)
	q = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if q == 0 {
		goto e
	}
	bX = 16995415
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if bY != q&255 {
		goto G
	}
	ae = bX
	af = 15
s:
	y = ae
	aP = af
H:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if b1 != q&255 {
		goto I
	}
	aR = y
J:
	if aR == 0 {
		goto e
	}
	aS = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+aS))))
	if b2 == 0 {
		bG = aS
		goto t
	}
e:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b3 != 20196468 {
		goto K
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if b4&1 != 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+8))))
	if b6&1 != 0 {
		goto d
	}
	b = l1 + 28
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if ag != b9 {
		goto u
	}
	if ag < 1 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ah = cb
	ai = ca
	aj = ag + -1
M:
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aY != cc {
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
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	r = a0 + base.B2i32(cd == 64)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch ce + -63 {
	case 0, 3, 35, 36:
		s = 1
		goto b
	default:
		A = ak
	case 9, 38, 41:
		goto N
	case 10, 13, 15, 17, 39, 42, 45, 47:
		goto O
	case 18, 37, 50:
		goto P
	case 27:
		goto Q
	}
h:
	if -1 < A {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16967169
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	am = -1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	t = a2 + base.B2i32(ci == 64)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch cj + -63 {
	case 0, 3, 35, 36:
		u = 1
		goto c
	default:
		B = am
	case 9, 38, 41:
		goto S
	case 10, 13, 15, 17, 39, 42, 45, 47:
		goto T
	case 18, 37, 50:
		goto U
	case 27:
		goto V
	}
i:
	if -1 < B {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16967169
W:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cn != 95 {
		goto X
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if co == 0 {
		goto j
	}
X:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cp != 95 {
		goto Y
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if cq == 0 {
		goto j
	}
Y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if D == 0 {
		F = ao
		G = D
		goto k
	}
	if D != ao&255 {
		F = ao
		G = D
		goto k
	}
	a4 = 1
	ap = v + a4
	aq = C + a4
Z:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if E == 0 {
		F = ar
		G = E
		goto k
	}
	a5 = 1
	if E == ar&255 {
		ap = ap + a5
		aq = aq + a5
		goto Z
	}
	F = ar
	G = E
k:
	if G-F&255 != 0 {
		goto j
	}
	a6 = 0
	d = a6
	g = v
	e = a6
aa:
	k = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch bf {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	c2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	c3 = Fn2021(m, k, l, bf, cY, cZ, c0, c1, c2, g, d, e)
	a = m.M
	n = d
	o = e
	h = c3
f:
	if -1 < h {
		Q = n
		R = o
		S = b
		T = h
		goto w
	}
	if h == -2 {
		goto ad
	}
	bF = 0
ae:
	i = n
	U = bF
	j = o
	V = b
x:
	if V != c+20 {
		goto af
	}
	Fn515(m, V)
	a = m.M
af:
	if i == 0 {
		goto ag
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bK
	if bK != 0 {
		goto l
	}
	Fn2144(m, W)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if X == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bM
	if bM != 0 {
		goto m
	}
	Fn2144(m, X)
	a = m.M
m:
	c4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Fn2365(m, c4)
	a = m.M
	Fn2365(m, i)
	a = m.M
ag:
	if j == 0 {
		goto ah
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y == 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		goto n
	}
	Fn2144(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if Z == 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bQ
	if bQ != 0 {
		goto o
	}
	Fn2144(m, Z)
	a = m.M
o:
	c5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	Fn2365(m, c5)
	a = m.M
	Fn2365(m, j)
	a = m.M
ah:
	if U != 0 {
		p = U
		goto g
	}
	aG = 0
y:
	m.G0 = c + 64
	return aG
g:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		aG = p
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bR + 1
	aG = p
	goto y
p:
	if aF != 0 {
		goto ai
	}
	bH = 20150616
aj:
	if l2 == 3 {
		goto ak
	}
	bI = 20150632
al:
	i = aC
	U = bI
	j = aD
	V = aE
	goto x
w:
	if l2 != 2 {
		aC = Q
		aD = R
		aE = S
		aF = T
		goto p
	}
	if T != 0 {
		i = Q
		U = 20150616
		j = R
		V = S
		goto x
	}
	aC = Q
	aD = R
	aE = S
	aF = T
	goto p
t:
	aB = 0
	Q = aB
	R = aB
	S = aB
	T = bG
	goto w
d:
	bG = base.B2i32(l0 == l1)
	goto t
z:
	aR = 0
	goto J
am:
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if bZ == q&255 {
		aO = aK
		ad = aJ
		goto an
	}
	x = aK
	ab = aJ
ao:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = b0 ^ q&255*16843009
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		ae = x
		af = ab
		goto s
	}
	aN = x + 4
	ac = ab + -4
	if 3 < uint32(ac) {
		x = aN
		ab = ac
		goto ao
	}
	aO = aN
	ad = ac
an:
	if ad == 0 {
		goto z
	}
	ae = aO
	af = ad
	goto s
G:
	aJ = 14
	aK = 16995416
	goto am
I:
	aQ = aP + -1
	if aQ != 0 {
		y = y + 1
		aP = aQ
		goto H
	}
	goto z
K:
	aT = c + 20
	b7 = Fn516(m, l1, aT, 284)
	a = m.M
	if -1 < b7 {
		b = aT
		goto L
	}
	aU = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = b8 + 88
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	if z == aU {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto q
	}
	Fn2144(m, z)
	a = m.M
q:
	p = aH
	goto g
j:
	bb = 16967169
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	cs = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	at = Fn2017(m, cs, ct)
	a = m.M
	if at != 0 {
		goto ap
	}
	cu = 0
	bc = -1
	cv = *(*int32)(unsafe.Add(a, _consts[15]))
	cw = Fn4122(m, cv)
	a = m.M
	if cw != 0 {
		au = bc
		goto A
	}
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = Fn4122(m, cx)
	a = m.M
	if cy != 0 {
		au = bc
		goto A
	}
	Fn4127(m)
	a = m.M
	au = 0
A:
	n = cu
	o = 0
	h = au
	goto f
u:
	a7 = 0
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = cr + 88
	H = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	if H == a7 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto r
	}
	Fn2144(m, H)
	a = m.M
r:
	as = 0
	aC = as
	aD = as
	aE = b
	aF = as
	goto p
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = r
	A = a1
	goto h
b:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if ch != 0 {
		A = ak
		goto h
	}
	a1 = s
	goto B
Q:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	switch cf + -100 {
	case 0:
		goto aq
	default:
		A = ak
		goto h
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
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if cg == 0 {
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
	B = a3
	goto i
c:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if cm != 0 {
		B = am
		goto i
	}
	a3 = u
	goto D
V:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	switch ck + -100 {
	case 0:
		goto ar
	default:
		B = am
		goto i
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
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if cl == 0 {
		a3 = an
		goto D
	}
	u = an
	goto c
ar:
	an = 16
	goto E
ap:
	cz = *(*int32)(unsafe.Add(a, uint32(b+24)))
	cA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bd = Fn2017(m, cz, cA)
	a = m.M
	if bd != 0 {
		d = at
		g = bb
		e = bd
		goto aa
	}
	cB = 0
	be = -1
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	cD = Fn4122(m, cC)
	a = m.M
	if cD != 0 {
		av = be
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = Fn4122(m, cE)
	a = m.M
	if cF != 0 {
		av = be
		goto F
	}
	Fn4127(m)
	a = m.M
	av = 0
F:
	n = at
	o = cB
	h = av
	goto f
ac:
	w = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	J = *(*int32)(unsafe.Add(a, uint32(b+32)))
	K = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bg = 1
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if cH < bg {
		f = bg
		goto a
	}
	if aw != 0 {
		goto as
	}
	if K == 0 {
		goto at
	}
	ax = k
	L = l
	bh = 0
au:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi < 0 {
		bj = L
		goto av
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	bj = cI + bi
av:
	bk = Fn2019(m, ax, bj, g, d, e)
	a = m.M
	if bk < 1 {
		f = bk
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	bl = 1
	bm = bh + bl
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if bm < cL {
		ax = ax + cK
		L = L + cJ
		bh = bm
		goto au
	}
	f = bl
a:
	n = d
	o = e
	h = f
	goto f
ab:
	cG = Fn2019(m, k, l, g, d, e)
	a = m.M
	n = d
	o = e
	h = cG
	goto f
as:
	if K == 0 {
		goto aw
	}
	N = k
	O = l
	br = 0
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bs < 0 {
		bt = N
		goto ay
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	bt = cP + bs
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if bu < 0 {
		bv = O
		goto az
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(O)))
	bv = cQ + bu
az:
	bw = Fn2019(m, bt, bv, g, d, e)
	a = m.M
	if bw < 1 {
		f = bw
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	bx = 1
	by = br + bx
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if by < cT {
		N = N + cS
		O = O + cR
		br = by
		goto ax
	}
	f = bx
	goto a
at:
	ay = k
	az = l
	bn = 0
aA:
	bo = Fn2019(m, ay, az, g, d, e)
	a = m.M
	if bo < 1 {
		f = bo
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	bp = 1
	bq = bn + bp
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	if bq < cO {
		ay = ay + cN
		az = az + cM
		bn = bq
		goto aA
	}
	f = bp
	goto a
aw:
	P = k
	aA = l
	bz = 0
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bA < 0 {
		bB = P
		goto aC
	}
	cU = *(*int32)(unsafe.Add(a, uint32(P)))
	bB = cU + bA
aC:
	bC = Fn2019(m, bB, aA, g, d, e)
	a = m.M
	if bC < 1 {
		f = bC
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	bD = 1
	bE = bz + bD
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if bE < cX {
		P = P + cW
		aA = aA + cV
		bz = bE
		goto aB
	}
	f = bD
	goto a
ad:
	bF = 20199428
	goto ae
ai:
	bH = 20150632
	goto aj
ak:
	bI = bH
	goto al
}
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2215(m, 61, 17058235, ak)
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
	Fn2215(m, 21, 17058476, 0)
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
	Fn2215(m, 21, 17058476, 0)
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
	if uint32(E) < 20199488 {
		goto t
	}
	if 20203648 <= uint32(E) {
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
	h = 17113920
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
	eg = Fn2301(m, l0, l1, l2)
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
		Fn2215(m, 21, 17053793, 0)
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
		Fn2215(m, 21, 17053793, 0)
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
	g = 17113920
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
	Fn2215(m, 21, 17058476, 0)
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
		Fn2215(m, 21, 17053793, 0)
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
	ec = Fn2303(m, l0, i, fC, bM)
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
	Fn2273(m, aF, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	bL = fx + 20
	fy = Fn2274(m, w, bL)
	a = m.M
	aj = (w + -1) & -4194304
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if d6 != 0 {
		goto b9
	}
	Fn2275(m, aj, bL)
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
		Fn2276(m, aj, bL)
		a = m.M
		x = p
		y = q
		goto a
	}
	Fn2277(m, aj, 0)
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
func Fn2281(m *base.Module) {
	a := m.M
	var bC, bD, d, aa, ab, bE, ac, p, q, ad, ae, bF, bG, af, ag, bH int32
	var r, ah, bI, bJ, bK, bL, s, bM, bN, bO, t, ai, aj, ak, al, am int32
	var bP, u, v, an, ao, ap, aq, ar, bQ, w, x, as, at, au, av, aw int32
	var bR, ax, bS, bT, bU, bV, y, ay, az, aA, aB, aC, bW, z, A, aD int32
	var aE, aF, aG, aH, bX, B, C, aI, aJ, aK, aL, aM, bY, aN, bZ, aO int32
	var b0, aP, D, E, aQ, aR, b1, b2, aS, aT, b3, F, aU, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, G, aV, aW, aX, aY, aZ, ce, H, I int32
	var a0, a1, a2, a3, a4, cf, J, K, a5, a6, a7, a8, a9, cg, ba, ch int32
	var bb, ci, bc, L, N, bd, be, cj, ck, bf, bg, cl, O, bh, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, bi, cv, cw, cx, c, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, bj, cJ, cK, i, bk, P, cL, g, cM int32
	var cN, cO, cP, cQ, bl, Q, cR, R, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var bm, c0, c1, e, bn, c2, c3, bo, j, h, bp, S, bq, br, c4, c5 int32
	var c6, bs, T, c7, c8, bt, c9, da, U, V, W, bu, db, b, f, X int32
	var dc, bv, dd, de, bw int32
	var df, Y, dg, k, l, bx, dh, di, Z, dj, n, o, by, dk, dl, dm int64
	var dn, do, dp, bz, dq, dr, ds, bA, dt, du, dv, bB, dw, dx, dy, dz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bC, bE, bF, bG, bH, bI, bL, bN, bS, bU, bZ, b0, b1, b2, b3, b7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b8, b9, cc, ch, ci, cj, ck, cl, cp, cq, cr, cw, cQ, cZ, c3, c6
	bC = 0
	bD = m.G0
	d = bD - 48
	m.G0 = d
	aa = 1
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 20203648
	Fn2252(m, 17053466, d+32)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[17]))
	if ab == aa {
		goto a
	}
	if ab == 20203648 {
		goto a
	}
	bE = 20519312
	ac = 10000
	p = 0
j:
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	if q != 0 {
		goto k
	}
	ad = 1
l:
	*(*int32)(unsafe.Add(a, _consts[18])) = ad
	if q == 0 {
		goto m
	}
	ae = p + -1
	if uint32(p) < 2 {
		goto n
	}
	bF = Fn12314(m)
	a = m.M
o:
	if uint32(ae) < 100 {
		goto p
	}
	af = 100
q:
	ag = ac + -1
	if ag != 0 {
		ac = ag
		p = af
		goto j
	}
	Fn2215(m, 21, 17058115, 0)
	a = m.M
m:
	bH = 0
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if r != 0 {
		goto r
	}
	ah = 20203648
s:
	*(*int32)(unsafe.Add(a, _consts[17])) = ah
	if r != 0 {
		goto t
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = 20203712
	bJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(bJ) <= 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 1
t:
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = bK
a:
	bL = 0
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(s)
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(s)
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(s)
	bM = *(*int32)(unsafe.Add(a, _consts[23]))
	if bM != 0 {
		goto u
	}
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 1
	*(*int32)(unsafe.Add(a, _consts[24])) = 20203648
	Fn2284(m, 20203740)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	t = bO
v:
	if 0 < t {
		aj = t
		goto w
	}
	Fn2236(m, 20203740)
	a = m.M
	ai = 16
	*(*int32)(unsafe.Add(a, _consts[25])) = ai
	aj = ai
w:
	ak = (16 - aj) << 2
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[26])))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[26]))) = am
	bP = *(*int32)(unsafe.Add(a, _consts[25]))
	u = bP + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = u
	if al == am {
		t = u
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = al
	v = u
x:
	if 0 < v {
		ao = v
		goto y
	}
	Fn2236(m, 20203740)
	a = m.M
	an = 16
	*(*int32)(unsafe.Add(a, _consts[25])) = an
	ao = an
y:
	ap = (16 - ao) << 2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26]))) = ar
	bQ = *(*int32)(unsafe.Add(a, _consts[25]))
	w = bQ + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = w
	if aq == ar {
		v = w
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = aq
	x = w
z:
	if 0 < x {
		at = x
		goto A
	}
	Fn2236(m, 20203740)
	a = m.M
	as = 16
	*(*int32)(unsafe.Add(a, _consts[25])) = as
	at = as
A:
	au = (16 - at) << 2
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[26])))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[26]))) = aw
	bR = *(*int32)(unsafe.Add(a, _consts[25]))
	ax = bR + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = ax
	if av == aw {
		x = ax
		goto z
	}
	bS = 0
	*(*int64)(unsafe.Add(a, _consts[28])) = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = av
u:
	bT = *(*int32)(unsafe.Add(a, _consts[23]))
	if bT != 0 {
		goto B
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 1
	*(*int32)(unsafe.Add(a, _consts[24])) = 20203648
	Fn2284(m, 20203740)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[25]))
	y = bV
C:
	if 0 < y {
		az = y
		goto D
	}
	Fn2236(m, 20203740)
	a = m.M
	ay = 16
	*(*int32)(unsafe.Add(a, _consts[25])) = ay
	az = ay
D:
	aA = (16 - az) << 2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26]))) = aC
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	z = bW + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = z
	if aB == aC {
		y = z
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = aB
	A = z
E:
	if 0 < A {
		aE = A
		goto F
	}
	Fn2236(m, 20203740)
	a = m.M
	aD = 16
	*(*int32)(unsafe.Add(a, _consts[25])) = aD
	aE = aD
F:
	aF = (16 - aE) << 2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[26])))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[26]))) = aH
	bX = *(*int32)(unsafe.Add(a, _consts[25]))
	B = bX + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = B
	if aG == aH {
		A = B
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = aG
	C = B
G:
	if 0 < C {
		aJ = C
		goto H
	}
	Fn2236(m, 20203740)
	a = m.M
	aI = 16
	*(*int32)(unsafe.Add(a, _consts[25])) = aI
	aJ = aI
H:
	aK = (16 - aJ) << 2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[26])))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[26]))) = aM
	bY = *(*int32)(unsafe.Add(a, _consts[25]))
	aN = bY + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = aN
	if aL == aM {
		C = aN
		goto G
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, _consts[28])) = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = aL
B:
	aO = *(*int32)(unsafe.Add(a, _consts[30]))
	if aO == 1 {
		goto b
	}
	if aO == 20203648 {
		goto b
	}
	b0 = 20517112
	aP = 10000
	D = 0
I:
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	if E != 0 {
		goto J
	}
	aQ = 1
K:
	*(*int32)(unsafe.Add(a, _consts[31])) = aQ
	if E == 0 {
		goto L
	}
	aR = D + -1
	if uint32(D) < 2 {
		goto M
	}
	b1 = Fn12314(m)
	a = m.M
N:
	if uint32(aR) < 100 {
		goto O
	}
	aS = 100
P:
	aT = aP + -1
	if aT != 0 {
		aP = aT
		D = aS
		goto I
	}
	Fn2215(m, 21, 17058115, 0)
	a = m.M
L:
	b3 = 0
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	if F != 0 {
		goto Q
	}
	aU = 20203648
R:
	*(*int32)(unsafe.Add(a, _consts[30])) = aU
	if F != 0 {
		goto S
	}
	Fn2281(m)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(b4) < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
S:
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = b5
b:
	b6 = Fn2282(m)
	a = m.M
	if b6 != 0 {
		goto T
	}
	b7 = 0
	df = *(*int64)(unsafe.Add(a, _consts[32]))
	Y = df + 1
	*(*int64)(unsafe.Add(a, _consts[32])) = Y
	dg = *(*int64)(unsafe.Add(a, _consts[33]))
	k = dg
U:
	if Y <= k {
		goto V
	}
	b8 = 0
	l = *(*int64)(unsafe.Add(a, _consts[33]))
	if l == k {
		goto W
	}
	bx = l
X:
	*(*int64)(unsafe.Add(a, _consts[33])) = bx
	if l != k {
		k = l
		goto U
	}
V:
	b9 = 0
	dh = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, _consts[34])) = dh + 1
	ca = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = ca + 1
T:
	cb = *(*int32)(unsafe.Add(a, _consts[23]))
	if cb != 0 {
		goto Y
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 1
	*(*int32)(unsafe.Add(a, _consts[24])) = 20203648
	Fn2284(m, 20203740)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[25]))
	G = cd
Z:
	if 0 < G {
		aW = G
		goto aa
	}
	Fn2236(m, 20203740)
	a = m.M
	aV = 16
	*(*int32)(unsafe.Add(a, _consts[25])) = aV
	aW = aV
aa:
	aX = (16 - aW) << 2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26]))) = aZ
	ce = *(*int32)(unsafe.Add(a, _consts[25]))
	H = ce + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = H
	if aY == aZ {
		G = H
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = aY
	I = H
ab:
	if 0 < I {
		a1 = I
		goto ac
	}
	Fn2236(m, 20203740)
	a = m.M
	a0 = 16
	*(*int32)(unsafe.Add(a, _consts[25])) = a0
	a1 = a0
ac:
	a2 = (16 - a1) << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[26])))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[26]))) = a4
	cf = *(*int32)(unsafe.Add(a, _consts[25]))
	J = cf + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = J
	if a3 == a4 {
		I = J
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = a3
	K = J
ad:
	if 0 < K {
		a6 = K
		goto ae
	}
	Fn2236(m, 20203740)
	a = m.M
	a5 = 16
	*(*int32)(unsafe.Add(a, _consts[25])) = a5
	a6 = a5
ae:
	a7 = (16 - a6) << 2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[26])))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[26]))) = a9
	cg = *(*int32)(unsafe.Add(a, _consts[25]))
	ba = cg + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = ba
	if a8 == a9 {
		K = ba
		goto ad
	}
	ch = 0
	*(*int64)(unsafe.Add(a, _consts[28])) = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = a8
Y:
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	if bb == 1 {
		goto c
	}
	if bb == 20203648 {
		goto c
	}
	ci = 20517112
	bc = 10000
	L = 0
af:
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if N != 0 {
		goto ag
	}
	bd = 1
ah:
	*(*int32)(unsafe.Add(a, _consts[31])) = bd
	if N == 0 {
		goto ai
	}
	be = L + -1
	if uint32(L) < 2 {
		goto aj
	}
	cj = Fn12314(m)
	a = m.M
ak:
	if uint32(be) < 100 {
		goto al
	}
	bf = 100
am:
	bg = bc + -1
	if bg != 0 {
		bc = bg
		L = bf
		goto af
	}
	Fn2215(m, 21, 17058115, 0)
	a = m.M
ai:
	cl = 0
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	if O != 0 {
		goto an
	}
	bh = 20203648
ao:
	*(*int32)(unsafe.Add(a, _consts[30])) = bh
	if O != 0 {
		goto ap
	}
	Fn2281(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(cm) < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
ap:
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = cn
c:
	co = Fn2282(m)
	a = m.M
	if co != 0 {
		goto aq
	}
	cp = 0
	di = *(*int64)(unsafe.Add(a, _consts[32]))
	Z = di + 1
	*(*int64)(unsafe.Add(a, _consts[32])) = Z
	dj = *(*int64)(unsafe.Add(a, _consts[33]))
	n = dj
ar:
	if Z <= n {
		goto as
	}
	cq = 0
	o = *(*int64)(unsafe.Add(a, _consts[33]))
	if o == n {
		goto at
	}
	by = o
au:
	*(*int64)(unsafe.Add(a, _consts[33])) = by
	if o != n {
		n = o
		goto ar
	}
as:
	cr = 0
	dk = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, _consts[34])) = dk + 1
	cs = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cs + 1
aq:
	ct = *(*int32)(unsafe.Add(a, _consts[19]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	bi = cu + 480
	if bi == 20199488 {
		goto av
	}
	base.MemoryFill(m, bi, int32(0), int32(4160))
av:
	cv = 0
	base.MemoryFill(m, int32(20199488), cv, int32(4160))
	dl = *(*int64)(unsafe.Add(a, _consts[36]))
	if dl != 0 {
		goto aw
	}
	cw = 0
	cx = m.G0
	c = cx - 16
	m.G0 = c
	dm = *(*int64)(unsafe.Add(a, _consts[37]))
	if dm != 0 {
		goto ax
	}
	cy = Fn12324(m, 20130272, c)
	a = m.M
	if cy != 0 {
		goto ay
	}
	dn = *(*int64)(unsafe.Add(a, uint32(c)))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = base.I32_div_s(cz, int32(1000000))
	bz = dn*1000 + base.I64_extend_i32_s(cA)
az:
	cB = Fn12324(m, 20130272, c)
	a = m.M
	if cB != 0 {
		goto aA
	}
	dq = *(*int64)(unsafe.Add(a, uint32(c)))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cD = base.I32_div_s(cC, int32(1000000))
	bA = dq*1000 + base.I64_extend_i32_s(cD)
aB:
	*(*int64)(unsafe.Add(a, _consts[37])) = bA - bz
ax:
	cE = Fn12324(m, 20130272, c)
	a = m.M
	if cE != 0 {
		goto aC
	}
	dt = *(*int64)(unsafe.Add(a, uint32(c)))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = base.I32_div_s(cF, int32(1000000))
	bB = dt*1000 + base.I64_extend_i32_s(cG)
aD:
	m.G0 = c + 16
	*(*int64)(unsafe.Add(a, _consts[36])) = bB
aw:
	cH = *(*int32)(unsafe.Add(a, _consts[38]))
	if cH != 0 {
		goto aE
	}
	Fn2216(m, 20205484)
	a = m.M
aE:
	cI = 0
	bj = *(*int32)(unsafe.Add(a, _consts[39]))
	if bj == cI {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[38]))
	if cJ != 0 {
		i = bj
		goto aF
	}
	Fn2216(m, 20205484)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[39]))
	i = cK
aF:
	bk = 0
	if bk < i {
		goto aG
	}
	P = bk
aH:
	cL = *(*int32)(unsafe.Add(a, _consts[40]))
	if cL != 0 {
		goto aI
	}
	Fn2216(m, 20205504)
	a = m.M
aI:
	if P < 131072 {
		goto aJ
	}
	g = 131072
aK:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[41]))
	if cN < cM {
		goto aL
	}
	if i < 1 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, _consts[42]))
	if cO != 0 {
		goto aM
	}
	cP = *(*int32)(unsafe.Add(a, _consts[43]))
	if cP != 0 {
		goto aN
	}
	Fn2216(m, 20205664)
	a = m.M
aN:
	cQ = 0
	bl = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(bl+-1) < 2147483646 {
		goto aO
	}
	Q = 1
aP:
	*(*int32)(unsafe.Add(a, _consts[42])) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	Fn2252(m, 17053999, d+16)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	cR = m.G0
	R = cR - 16
	m.G0 = R
	cS = *(*int32)(unsafe.Add(a, _consts[45]))
	if cS != 0 {
		goto aQ
	}
	Fn2216(m, 20205384)
	a = m.M
aQ:
	cT = *(*int32)(unsafe.Add(a, _consts[46]))
	if cT != 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, _consts[47]))
	if cU != 0 {
		goto aR
	}
	Fn2216(m, 20205344)
	a = m.M
aR:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[48]))
	if cW == cV {
		goto h
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[49]))
	if cY < cX {
		goto g
	}
	cZ = 0
	bm = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bm + 1
	c0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if c0 < bm {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = d
	Fn2217(m, 17052964, 17054099, d)
	a = m.M
h:
	m.G0 = R + 16
d:
	c7 = *(*int32)(unsafe.Add(a, _consts[51]))
	if c7 != 0 {
		goto aS
	}
	Fn2216(m, 20205524)
	a = m.M
aS:
	c8 = 0
	bt = *(*int32)(unsafe.Add(a, _consts[52]))
	if bt == c8 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[51]))
	if c9 != 0 {
		U = bt
		goto aT
	}
	Fn2216(m, 20205524)
	a = m.M
	da = *(*int32)(unsafe.Add(a, _consts[52]))
	U = da
aT:
	if U < 1 {
		goto i
	}
	V = U << 10
	W = 1
	bu = 0
	db = m.G0
	b = db - 112
	m.G0 = b
	if uint32(V) < 2147483647 {
		goto aU
	}
	f = V
aV:
	if -1 < f {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn2215(m, 61, 17057860, b)
	a = m.M
e:
	m.G0 = b + 112
i:
	m.G0 = d + 48
	return
k:
	ad = q
	goto l
n:
	bG = Fn12334(m, 0)
	a = m.M
	goto o
p:
	af = ae
	goto q
r:
	ah = r
	goto s
J:
	aQ = E
	goto K
M:
	b2 = Fn12334(m, 0)
	a = m.M
	goto N
O:
	aS = aR
	goto P
Q:
	aU = F
	goto R
W:
	bx = Y
	goto X
ag:
	bd = N
	goto ah
aj:
	ck = Fn12334(m, 0)
	a = m.M
	goto ak
al:
	bf = be
	goto am
an:
	bh = O
	goto ao
at:
	by = Z
	goto au
ay:
	do = Fn8070(m)
	a = m.M
	dp = base.I64_div_s(do, int64(1000000))
	bz = dp
	goto az
aA:
	dr = Fn8070(m)
	a = m.M
	ds = base.I64_div_s(dr, int64(1000000))
	bA = ds
	goto aB
aC:
	du = Fn8070(m)
	a = m.M
	dv = base.I64_div_s(du, int64(1000000))
	bB = dv
	goto aD
aG:
	P = i
	goto aH
aJ:
	g = P
	goto aK
aL:
	c1 = m.G0
	e = c1 - 48
	m.G0 = e
	if g != 0 {
		goto aX
	}
f:
	m.G0 = e + 48
	goto d
aO:
	Q = bl
	goto aP
aX:
	bn = *(*int32)(unsafe.Add(a, _consts[42]))
	if bn != 0 {
		h = bn
		goto aY
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[43]))
	if c2 != 0 {
		goto aZ
	}
	Fn2216(m, 20205664)
	a = m.M
aZ:
	c3 = 0
	bo = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(bo+-1) < 2147483646 {
		goto a0
	}
	j = 1
a1:
	*(*int32)(unsafe.Add(a, _consts[42])) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	Fn2252(m, 17053999, e+32)
	a = m.M
	h = j
aY:
	if !(1 <= h) {
		goto f
	}
	bp = base.I32_div_u_s(g, h)
	S = 0
a2:
	bq = bp + base.B2i32(uint32(S) < uint32(g-bp*h))
	if bq != 0 {
		goto a3
	}
	br = S + 1
	if h != br {
		S = br
		goto a2
	}
	goto f
a0:
	j = bo
	goto a1
a3:
	c4 = *(*int32)(unsafe.Add(a, _consts[42]))
	if c4 != 0 {
		goto a4
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[43]))
	if c5 != 0 {
		goto a5
	}
	Fn2216(m, 20205664)
	a = m.M
a5:
	c6 = 0
	bs = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(bs+-1) < 2147483646 {
		goto a6
	}
	T = 1
a7:
	*(*int32)(unsafe.Add(a, _consts[42])) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	Fn2252(m, 17053999, e+16)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	Fn2254(m, 17054099, e)
	a = m.M
	goto f
a6:
	T = bs
	goto a7
aW:
	X = Fn2250(m, f, 4194304, W, W, b+92)
	a = m.M
	if X == 0 {
		goto e
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	dd = Fn2262(m, X, f, bv, -1, bu, b+72, bu)
	a = m.M
	if dd != 0 {
		goto a8
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	dy = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dz
	Fn2243(m, X, f, W, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = int32(uint32(f+1023) >> 10)
	Fn2252(m, 17053432, b+32)
	a = m.M
	goto e
aU:
	f = (V + 4194303) & -4194304
	goto aV
a8:
	if bv != 0 {
		goto a9
	}
	bw = 17063712
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(f+1023) >> 10)
	Fn2252(m, 17054262, b+16)
	a = m.M
	goto e
a9:
	bw = 17026794
	goto ba
}
func Fn2482(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q == 20213584 {
		k = 12
		goto b
	}
	if q == 20214160 {
		k = 12
		goto b
	}
	ah = 20213584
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
	ap = 20214160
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
	if aw == 20190240 {
		k = av
		goto b
	}
	if aw == 20193232 {
		k = av
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 20213584 {
		I = o
		goto k
	}
	if o == 20214160 {
		I = o
		goto k
	}
	ax = 20213584
	bH = Fn2627(m, o, ax)
	a = m.M
	if bH != 0 {
		goto F
	}
	ay = 20214160
G:
	I = ay
k:
	J = 0
	f = Fn2624(m, I, J)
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
	bI = Fn2476(m, f, l0)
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
	if p == 20213584 {
		L = p
		goto m
	}
	if p == 20214160 {
		L = p
		goto m
	}
	aF = 20213584
	bM = Fn2627(m, p, aF)
	a = m.M
	if bM != 0 {
		goto K
	}
	aG = 20214160
L:
	L = aG
m:
	N = 0
	g = Fn2624(m, L, N)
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
	bN = Fn2476(m, g, l0)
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
	Fn2144(m, f)
	a = m.M
	j = 0
	goto d
H:
	bJ = Fn2490(m, f, l1)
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
	if n == 20213584 {
		h = n
		goto o
	}
	if n == 20214160 {
		h = n
		goto o
	}
	P = 20213584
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
	aS = 20214160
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
	X = Fn2372(m, W+aW)
	a = m.M
	if X != 0 {
		goto aa
	}
	bU = Fn4137(m)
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
	if a2 == 20190240 {
		goto q
	}
	if a2 == 20193232 {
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
	if c != 20214372 {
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
	Fn2144(m, g)
	a = m.M
	l = 0
	goto e
M:
	bO = Fn2490(m, g, l1)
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
	Fn4218(m, i)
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
	Fn2197(m, i)
	a = m.M
ao:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bX&4 == 0 {
		goto ap
	}
	Fn1893(m, i, h)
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
	Fn2197(m, i)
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
	if d != 20214372 {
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
	a8 = Fn2442(m, l1, c, a6, x+12)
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
	Fn2144(m, b)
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
	Fn2144(m, c)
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
	bZ = Fn2436(m, b, c, a6)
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
	Fn2144(m, b)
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
	Fn2144(m, c)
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
	Fn2144(m, c)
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
	bq = Fn1781(m, l1, d, bo, w+12)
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
	Fn2144(m, b)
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
	Fn2144(m, d)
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
	b3 = Fn2436(m, b, d, bo)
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
	Fn2144(m, b)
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
	Fn2144(m, d)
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
	Fn2144(m, d)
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
func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, b, T, l, n, U, V, a2, j, u, W, a3, X, v, w, Y int32
	var Z, aa, x, ab, a4, ac, y, ad, a5, d, a6, a7, ae, a8, a9, z int32
	var af, A, ag, s, ah, ai, aj, ak, B, C, al, am, D, an, ao, E int32
	var F, e, ap, ba, aq, ar, as, f, at, au, bb, bc, av, aw, o, bd int32
	var ax, p, q, ay, az, be, k, G, aA, bf, aB, H, I, aC, aD, aE int32
	var J, aF, bg, aG, K, aH, bh, g, bi, bj, aI, bk, bl, L, aJ, N int32
	var aK, t, aL, aM, aN, aO, O, P, aP, aQ, Q, aR, aS, R, S, h int32
	var aT, bm, aU, aV, aW, i, aX, aY, bn, bo, aZ, a0, r, bp, c int32
	a1 = m.G0
	b = a1 - 16
	m.G0 = b
	if l2 != 20198636 {
		goto p
	}
	T = 4
	l = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	if l == n {
		j = 0
		goto l
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if V == U {
		j = U
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(V+20)))
	j = base.B2i32(a2 == 1187)
l:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if W != 0 {
		goto q
	}
	o = j
f:
	if o != 0 {
		goto r
	}
	c = 20199428
a:
	m.G0 = b + 16
	return c
p:
	ax = 4
	p = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+ax)))
	if p == q {
		k = 0
		goto m
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if az == ay {
		k = ay
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(az+20)))
	k = base.B2i32(be == 1187)
m:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if aA != 0 {
		goto s
	}
	r = k
g:
	if r != 0 {
		goto t
	}
	c = 20199428
	goto a
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(W+20)))
	if a3 != 1187 {
		o = j
		goto f
	}
	X = 0
	if j == X {
		f = X
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if v != 0 {
		goto u
	}
	w = n
v:
	if w == l {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w+128)))
	if Y != 0 {
		w = Y
		goto v
	}
	if l == 20217688 {
		goto h
	}
	f = j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	at = Fn2828(m, u, 20280504, b+4, 2)
	a = m.M
	if at != 20199428 {
		c = at
		goto a
	}
	au = 4
	bb = *(*int32)(unsafe.Add(a, uint32(l1+au)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if bb == bc {
		c = 20199428
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < av {
		o = f
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, _consts[53])) = aw
	if aw != 0 {
		o = f
		goto f
	}
	Fn2144(m, 20199428)
	a = m.M
	o = f
	goto f
h:
	y = 0
	ad = 20281096
	a5 = m.G0
	d = a5 - 16
	m.G0 = d
	a6 = Fn2158(m, n, ad, d+8)
	a = m.M
	if y <= a6 {
		goto w
	}
	e = -1
b:
	m.G0 = d + 16
	if e < 0 {
		c = y
		goto a
	}
	if e == 0 {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	ap = Fn2828(m, u, 20281096, b+4, 2)
	a = m.M
	if ap != 20199428 {
		c = ap
		goto a
	}
	ba = 0
	aq = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < aq {
		f = ba
		goto d
	}
	ar = 0
	as = aq + -1
	*(*int32)(unsafe.Add(a, _consts[53])) = as
	if as != 0 {
		f = ar
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	f = ar
	goto d
u:
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aa < Z {
		f = Z
		goto d
	}
	x = v + 16
	ab = aa
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a4 == l {
		goto h
	}
	ac = ab + -1
	if ac != 0 {
		x = x + 4
		ab = ac
		goto x
	}
	f = j
	goto d
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a7 == 0 {
		e = y
		goto b
	}
	ae = -1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = Fn2158(m, a8, ad, d+12)
	a = m.M
	if ae < a9 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		e = ae
		goto b
	}
	A = -1
	ag = af + A
	*(*int32)(unsafe.Add(a, uint32(z))) = ag
	if ag == 0 {
		E = z
		F = A
		goto i
	}
	e = A
	goto b
i:
	Fn2144(m, E)
	a = m.M
	e = F
	goto b
y:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah != 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai <= 1073741823 {
		goto A
	}
	e = 1
	goto b
z:
	B = Fn2162(m, ah, s, 3)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = am
	if am != 0 {
		goto n
	}
	Fn2144(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		e = B
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		e = B
		goto b
	}
	E = D
	F = B
	goto i
A:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	ak = 1
	if aj == 0 {
		E = s
		F = ak
		goto i
	}
	e = ak
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	bd = Fn2828(m, u, 20281096, b+4, 2)
	a = m.M
	c = bd
	goto a
s:
	bf = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	if bf != 1187 {
		r = k
		goto g
	}
	aB = 0
	if k == aB {
		i = aB
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if H != 0 {
		goto B
	}
	I = q
C:
	if I == p {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if aC != 0 {
		I = aC
		goto C
	}
	if p == 20217688 {
		goto j
	}
	i = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	aX = Fn2828(m, G, 20280504, b+4, 3)
	a = m.M
	if aX != 20199428 {
		c = aX
		goto a
	}
	aY = 4
	bn = *(*int32)(unsafe.Add(a, uint32(l1+aY)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	if bn == bo {
		c = 20199428
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < aZ {
		r = i
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, _consts[53])) = a0
	if a0 != 0 {
		r = i
		goto g
	}
	Fn2144(m, 20199428)
	a = m.M
	r = i
	goto g
j:
	K = 0
	aH = 20281096
	bh = m.G0
	g = bh - 16
	m.G0 = g
	bi = Fn2158(m, q, aH, g+8)
	a = m.M
	if K <= bi {
		goto D
	}
	h = -1
c:
	m.G0 = g + 16
	if h < 0 {
		c = K
		goto a
	}
	if h == 0 {
		i = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	aT = Fn2828(m, G, 20281096, b+4, 3)
	a = m.M
	if aT != 20199428 {
		c = aT
		goto a
	}
	bm = 0
	aU = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < aU {
		i = bm
		goto e
	}
	aV = 0
	aW = aU + -1
	*(*int32)(unsafe.Add(a, _consts[53])) = aW
	if aW != 0 {
		i = aV
		goto e
	}
	Fn2144(m, 20199428)
	a = m.M
	i = aV
	goto e
B:
	aD = 1
	aE = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aE < aD {
		i = aD
		goto e
	}
	J = H + 16
	aF = aE
E:
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if bg == p {
		goto j
	}
	aG = aF + -1
	if aG != 0 {
		J = J + 4
		aF = aG
		goto E
	}
	i = k
	goto e
D:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bj == 0 {
		h = K
		goto c
	}
	aI = -1
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bl = Fn2158(m, bk, aH, g+12)
	a = m.M
	if aI < bl {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		h = aI
		goto c
	}
	N = -1
	aK = aJ + N
	*(*int32)(unsafe.Add(a, uint32(L))) = aK
	if aK == 0 {
		R = L
		S = N
		goto k
	}
	h = N
	goto c
k:
	Fn2144(m, R)
	a = m.M
	h = S
	goto c
F:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aL != 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if aM <= 1073741823 {
		goto H
	}
	h = 1
	goto c
G:
	O = Fn2162(m, aL, t, 3)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ
	if aQ != 0 {
		goto o
	}
	Fn2144(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		h = O
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		h = O
		goto c
	}
	R = Q
	S = O
	goto k
H:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	aO = 1
	if aN == 0 {
		R = t
		S = aO
		goto k
	}
	h = aO
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	bp = Fn2828(m, G, 20281096, b+4, 3)
	a = m.M
	c = bp
	goto a
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cx, b, aK, e, c, cy, cz, cA, s, aL, aM, U, V, aN, cB, aO int32
	var W, aP, aQ, cC, aR, X, aS, aT, cD, aU, t, cE, f, u, aV, cF int32
	var aW, Y, Z, aX, cG, aY, aa, ab, aZ, cH, a0, v, w, a1, cI, d int32
	var cJ, g, a2, x, y, a3, a4, ac, a5, a6, ad, a7, a8, z, a9, ae int32
	var ba, bb, af, bc, A, bd, be, h, ag, B, ah, cK, cL, bf, bg, ai int32
	var cM, i, bh, bi, bj, C, bk, bl, bm, bn, aj, bo, bp, ak, al, bq int32
	var cN, br, bs, j, bt, D, E, bu, bv, am, bw, bx, an, by, bz, F int32
	var bA, ao, bB, bC, ap, bD, G, bE, bF, k, aq, H, ar, cO, cP, bG int32
	var bH, as, cQ, l, bI, bJ, bK, I, bL, bM, bN, bO, at, bP, bQ, au int32
	var av, bR, cR, bS, bT, n, bU, J, K, bV, bW, aw, bX, bY, ax, bZ int32
	var b0, L, b1, ay, b2, b3, az, b4, N, b5, b6, o, aA, O, aB, cS int32
	var cT, b7, b8, aC, cU, p, b9, ca, cb, P, cc, cd, ce, cf, aD, cg int32
	var ch, aE, aF, ci, cV, cj, ck, q, cl, Q, R, cm, cn, aG, co, cp int32
	var aH, cq, cr, S, cs, aI, ct, cu, aJ, cv, T, cw, r int32
	var cW, cX, cY, cZ, c0, c1 int64
	cx = m.G0
	b = cx - 16
	m.G0 = b
	if 1 <= l2 {
		goto o
	}
	r = 0
c:
	m.G0 = b + 16
	return r
o:
	if l5 == 0 {
		goto p
	}
	aK = 0
	e = aK
	c = aK
q:
	switch l0 + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1+c<<2)))
	s = cA
g:
	aL = b + 4
	if s != 931 {
		goto t
	}
	aM = -1
	U = c + aM
	switch l0 + aM {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if U < 0 {
		goto a
	}
	X = c<<2 + l1 + -4
	aS = c
w:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	cD = Fn3034(m, aT)
	a = m.M
	if cD == 0 {
		t = aT
		goto e
	}
	aU = aS + -1
	if aU < 1 {
		goto a
	}
	X = X + -4
	aS = aU
	goto w
p:
	switch l0 + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	b6 = 0
	o = b6
	aA = b6
z:
	O = *(*int32)(unsafe.Add(a, uint32(l1+aA<<2)))
	aB = b + 4
	if 1114111 < uint32(O) {
		b7 = 0
		goto A
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(O)>>6)&67108862)+uint32(_consts[54]))))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<8|O&127<<1)+uint32(_consts[55]))))
	b7 = cT
A:
	b8 = b7 << 4
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[56])))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[57]))))
	if cU&64 == 0 {
		goto B
	}
	p = aC >> 24
	if p < 1 {
		goto h
	}
	b9 = p & 3
	ca = aC & 65535 << 2
	if uint32(p) < 4 {
		cg = 0
		goto C
	}
	cb = 0
	P = cb
	cc = cb
D:
	cd = aB + P
	ce = ca + 17144256 + P
	c0 = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(cd))) = c0
	cf = 8
	c1 = *(*int64)(unsafe.Add(a, uint32(ce+cf)))
	*(*int64)(unsafe.Add(a, uint32(cd+cf))) = c1
	aD = cc + 4
	if p&2147483644 != aD {
		P = P + 16
		cc = aD
		goto D
	}
	if b9 == 0 {
		goto h
	}
	cg = aD
C:
	ch = cg << 2
	aE = ch + ca + 17144256
	aF = aB + ch
	ci = b9
E:
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	cj = 4
	ck = ci + -1
	if ck != 0 {
		aE = aE + cj
		aF = aF + cj
		ci = ck
		goto E
	}
h:
	q = p
F:
	if q < 1 {
		T = o
		goto i
	}
	if q == 1 {
		aI = o
		ct = 0
		goto G
	}
	cl = 0
	Q = l3 + o<<2
	R = b + 4
	cm = cl
H:
	cn = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(aG) < uint32(cn) {
		goto I
	}
	co = aG
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = co
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG
	cp = *(*int32)(unsafe.Add(a, uint32(l4)))
	aH = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if uint32(aH) < uint32(cp) {
		goto K
	}
	cq = aH
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cq
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = aH
	cr = 8
	S = cm + -2
	if cl-q&2147483646 != S {
		Q = Q + cr
		R = R + cr
		cm = S
		goto H
	}
	cs = o - S
	if q&1 == 0 {
		T = cs
		goto i
	}
	aI = cs
	ct = 0 - S
G:
	cu = *(*int32)(unsafe.Add(a, uint32(l4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+4+ct<<2)))
	if uint32(aJ) < uint32(cu) {
		goto M
	}
	cv = aJ
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cv
	*(*int32)(unsafe.Add(a, uint32(l3+aI<<2))) = aJ
	T = aI + 1
i:
	cw = aA + 1
	if cw != l2 {
		o = T
		aA = cw
		goto z
	}
	r = T
	goto c
s:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l1+c<<1))))
	s = cz
	goto g
r:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	s = cy
	goto g
f:
	bd = c + 1
	if bd != l2 {
		e = A
		c = bd
		goto q
	}
	r = A
	goto c
j:
	if g < 1 {
		A = e
		goto f
	}
	if g == 1 {
		ae = e
		ba = 0
		goto O
	}
	a2 = 0
	x = l3 + e<<2
	y = b + 4
	a3 = a2
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ac) < uint32(a4) {
		goto Q
	}
	a5 = ac
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a5
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ad = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(ad) < uint32(a6) {
		goto S
	}
	a7 = ad
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a7
	*(*int32)(unsafe.Add(a, uint32(x+4))) = ad
	a8 = 8
	z = a3 + -2
	if a2-g&2147483646 != z {
		x = x + a8
		y = y + a8
		a3 = z
		goto P
	}
	a9 = e - z
	if g&1 == 0 {
		A = a9
		goto f
	}
	ae = a9
	ba = 0 - z
O:
	bb = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = *(*int32)(unsafe.Add(a, uint32(b+4+ba<<2)))
	if uint32(af) < uint32(bb) {
		goto U
	}
	bc = af
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bc
	*(*int32)(unsafe.Add(a, uint32(l3+ae<<2))) = af
	A = ae + 1
	goto f
t:
	cJ = Fn3029(m, s, aL)
	a = m.M
	g = cJ
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(aL))) = d
	g = 1
	goto j
a:
	d = 963
	goto b
e:
	cE = Fn3033(m, t)
	a = m.M
	if cE == 0 {
		goto a
	}
	f = c + 1
	if l2 <= f {
		v = t
		w = f
		goto d
	}
	switch l0 + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	aa = c<<2 + l1 + 4
	ab = f
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	cH = Fn3034(m, aZ)
	a = m.M
	if cH == 0 {
		v = aZ
		w = ab
		goto d
	}
	a0 = ab + 1
	if l2 == a0 {
		d = 962
		goto b
	}
	aa = aa + 4
	ab = a0
	goto Y
Z:
	W = c<<1 + l1 + -2
	aP = c
aa:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	cC = Fn3034(m, aQ)
	a = m.M
	if cC == 0 {
		t = aQ
		goto e
	}
	aR = aP + -1
	if aR < 1 {
		goto a
	}
	W = W + -2
	aP = aR
	goto aa
ab:
	V = c
ac:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+V))))
	cB = Fn3034(m, aN)
	a = m.M
	if cB == 0 {
		t = aN
		goto e
	}
	aO = V + -1
	if aO < 1 {
		goto a
	}
	V = aO
	goto ac
u:
	if U < 0 {
		goto a
	}
	goto ab
v:
	if U < 0 {
		goto a
	}
	goto Z
d:
	a1 = 962
	if w == l2 {
		d = a1
		goto b
	}
	cI = Fn3033(m, v)
	a = m.M
	if cI == 0 {
		d = a1
		goto b
	}
	goto a
X:
	Y = c<<1 + l1 + 2
	Z = f
ad:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	cG = Fn3034(m, aX)
	a = m.M
	if cG == 0 {
		v = aX
		w = Z
		goto d
	}
	aY = Z + 1
	if l2 != aY {
		Y = Y + 2
		Z = aY
		goto ad
	}
	d = 962
	goto b
W:
	u = f
ae:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	cF = Fn3034(m, aV)
	a = m.M
	if cF == 0 {
		v = aV
		w = u
		goto d
	}
	aW = u + 1
	if l2 != aW {
		u = aW
		goto ae
	}
	d = 962
	goto b
Q:
	a5 = a4
	goto R
S:
	a7 = a6
	goto T
U:
	bc = bb
	goto V
y:
	bF = 0
	k = bF
	aq = bF
af:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1+aq<<1))))
	ar = b + 4
	if 1114111 < uint32(H) {
		bG = 0
		goto ag
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(H)>>6)&67108862)+uint32(_consts[54]))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO<<8|H&127<<1)+uint32(_consts[55]))))
	bG = cP
ag:
	bH = bG << 4
	as = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56])))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[57]))))
	if cQ&64 == 0 {
		goto ah
	}
	l = as >> 24
	if l < 1 {
		goto k
	}
	bI = l & 3
	bJ = as & 65535 << 2
	if uint32(l) < 4 {
		bP = 0
		goto ai
	}
	bK = 0
	I = bK
	bL = bK
aj:
	bM = ar + I
	bN = bJ + 17144256 + I
	cY = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(bM))) = cY
	bO = 8
	cZ = *(*int64)(unsafe.Add(a, uint32(bN+bO)))
	*(*int64)(unsafe.Add(a, uint32(bM+bO))) = cZ
	at = bL + 4
	if l&2147483644 != at {
		I = I + 16
		bL = at
		goto aj
	}
	if bI == 0 {
		goto k
	}
	bP = at
ai:
	bQ = bP << 2
	au = bQ + bJ + 17144256
	av = ar + bQ
	bR = bI
ak:
	cR = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cR
	bS = 4
	bT = bR + -1
	if bT != 0 {
		au = au + bS
		av = av + bS
		bR = bT
		goto ak
	}
k:
	n = l
al:
	if n < 1 {
		N = k
		goto l
	}
	if n == 1 {
		ay = k
		b2 = 0
		goto am
	}
	bU = 0
	J = l3 + k<<2
	K = b + 4
	bV = bU
an:
	bW = *(*int32)(unsafe.Add(a, uint32(l4)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(aw) < uint32(bW) {
		goto ao
	}
	bX = aw
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bX
	*(*int32)(unsafe.Add(a, uint32(J))) = aw
	bY = *(*int32)(unsafe.Add(a, uint32(l4)))
	ax = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(ax) < uint32(bY) {
		goto aq
	}
	bZ = ax
ar:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bZ
	*(*int32)(unsafe.Add(a, uint32(J+4))) = ax
	b0 = 8
	L = bV + -2
	if bU-n&2147483646 != L {
		J = J + b0
		K = K + b0
		bV = L
		goto an
	}
	b1 = k - L
	if n&1 == 0 {
		N = b1
		goto l
	}
	ay = b1
	b2 = 0 - L
am:
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	az = *(*int32)(unsafe.Add(a, uint32(b+4+b2<<2)))
	if uint32(az) < uint32(b3) {
		goto as
	}
	b4 = az
at:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b4
	*(*int32)(unsafe.Add(a, uint32(l3+ay<<2))) = az
	N = ay + 1
l:
	b5 = aq + 1
	if b5 != l2 {
		k = N
		aq = b5
		goto af
	}
	r = N
	goto c
x:
	be = 0
	h = be
	ag = be
au:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ag))))
	ah = b + 4
	if 1114111 < uint32(B) {
		bf = 0
		goto av
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(B)>>6)&67108862)+uint32(_consts[54]))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<8|B&127<<1)+uint32(_consts[55]))))
	bf = cL
av:
	bg = bf << 4
	ai = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[56])))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[57]))))
	if cM&64 == 0 {
		goto aw
	}
	i = ai >> 24
	if i < 1 {
		goto m
	}
	bh = i & 3
	bi = ai & 65535 << 2
	if uint32(i) < 4 {
		bo = 0
		goto ax
	}
	bj = 0
	C = bj
	bk = bj
ay:
	bl = ah + C
	bm = bi + 17144256 + C
	cW = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(bl))) = cW
	bn = 8
	cX = *(*int64)(unsafe.Add(a, uint32(bm+bn)))
	*(*int64)(unsafe.Add(a, uint32(bl+bn))) = cX
	aj = bk + 4
	if i&2147483644 != aj {
		C = C + 16
		bk = aj
		goto ay
	}
	if bh == 0 {
		goto m
	}
	bo = aj
ax:
	bp = bo << 2
	ak = bp + bi + 17144256
	al = ah + bp
	bq = bh
az:
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	br = 4
	bs = bq + -1
	if bs != 0 {
		ak = ak + br
		al = al + br
		bq = bs
		goto az
	}
m:
	j = i
aA:
	if j < 1 {
		G = h
		goto n
	}
	if j == 1 {
		ao = h
		bB = 0
		goto aB
	}
	bt = 0
	D = l3 + h<<2
	E = b + 4
	bu = bt
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(l4)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(am) < uint32(bv) {
		goto aD
	}
	bw = am
aE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bw
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	bx = *(*int32)(unsafe.Add(a, uint32(l4)))
	an = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if uint32(an) < uint32(bx) {
		goto aF
	}
	by = an
aG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = by
	*(*int32)(unsafe.Add(a, uint32(D+4))) = an
	bz = 8
	F = bu + -2
	if bt-j&2147483646 != F {
		D = D + bz
		E = E + bz
		bu = F
		goto aC
	}
	bA = h - F
	if j&1 == 0 {
		G = bA
		goto n
	}
	ao = bA
	bB = 0 - F
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(b+4+bB<<2)))
	if uint32(ap) < uint32(bC) {
		goto aH
	}
	bD = ap
aI:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bD
	*(*int32)(unsafe.Add(a, uint32(l3+ao<<2))) = ap
	G = ao + 1
n:
	bE = ag + 1
	if bE != l2 {
		h = G
		ag = bE
		goto au
	}
	r = G
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + B
	j = 1
	goto aA
aD:
	bw = bv
	goto aE
aF:
	by = bx
	goto aG
aH:
	bD = bC
	goto aI
ah:
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + H
	n = 1
	goto al
ao:
	bX = bW
	goto ap
aq:
	bZ = bY
	goto ar
as:
	b4 = b3
	goto at
B:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + O
	q = 1
	goto F
I:
	co = cn
	goto J
K:
	cq = cp
	goto L
M:
	cv = cu
	goto N
}
func Fn3414(m *base.Module, l0 int32) int32 {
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
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58])))
	if cp != 0 {
		goto e
	}
	S = 5
	aq = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if w == aq {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = cr + -1
	Fn2197(m, w)
	a = m.M
	d = w
u:
	as = Fn2363(m, S, 4)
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
	Fn2144(m, d)
	a = m.M
f:
	cs = Fn4137(m)
	a = m.M
	av = cs
w:
	c = av
x:
	if c == 0 {
		goto c
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[63]))
	aC = 16965734
	aD = Fn12685(m, aC)
	a = m.M
	if -1 < aD {
		goto y
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, cy, 16900328)
	a = m.M
	k = cx
z:
	if k == 0 {
		B = cv
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 20252432
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 20287784
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	aG = 5
	cC = m.G0
	l = cC - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + 128
	cD = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
	if z == cD {
		goto A
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65]))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66]))) = cF + -1
	Fn2197(m, z)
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
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2144(m, k)
	a = m.M
	B = n
d:
	cK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = B
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[63]))
	aW = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < aW {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = aW + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 20252432
	aX = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 20291388
	aY = 5
	cN = m.G0
	o = cN - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + 96
	cO = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[65])))
	if D == cO {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[65]))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[66]))) = cQ + -1
	Fn2197(m, D)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = bd
	if bd != 0 {
		goto i
	}
	Fn2144(m, 20198636)
	a = m.M
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(cV+4))) = aa
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[68]))
	be = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < be {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = be + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 20252432
	bf = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 20291388
	bg = 5
	cY = m.G0
	p = cY - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 64
	cZ = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	if G == cZ {
		goto M
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65]))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66]))) = c1 + -1
	Fn2197(m, G)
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
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bu = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = bv
	if bv != 0 {
		goto k
	}
	Fn2144(m, 20198636)
	a = m.M
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(c6+8))) = ae
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[69]))
	bw = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < bw {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = bw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 20252432
	bx = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 20291388
	by = 5
	c9 = m.G0
	q = c9 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b + 32
	da = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	if J == da {
		goto S
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65]))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66]))) = dc + -1
	Fn2197(m, J)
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
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bM = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = bN
	if bN != 0 {
		goto m
	}
	Fn2144(m, 20198636)
	a = m.M
m:
	bO = 12
	dh = *(*int32)(unsafe.Add(a, uint32(c+bO)))
	*(*int32)(unsafe.Add(a, uint32(dh+bO))) = ai
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[70]))
	bP = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < bP {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = bP + 1
X:
	bQ = 16
	*(*int32)(unsafe.Add(a, uint32(b+bQ))) = 20252432
	bR = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(b))) = 20291388
	bS = 5
	dk = m.G0
	r = dk - bQ
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	dl = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[65])))
	if N == dl {
		goto Y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[65]))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[66]))) = dn + -1
	Fn2197(m, N)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = b7
	if b7 != 0 {
		goto o
	}
	Fn2144(m, 20198636)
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
	Fn2144(m, c)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = 0
	u = -1
b:
	m.G0 = b + 160
	return u
e:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if dw != 0 {
		goto p
	}
	dx = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71])))
	if R == dx {
		goto ae
	}
	dy = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71]))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[72]))) = dz + -1
	Fn2197(m, R)
	a = m.M
	e = R
af:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[6]))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+3836)))
	ce = cd + 4
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	am = e + -8
	*(*int32)(unsafe.Add(a, uint32(cf))) = am
	cg = e + -4
	dA = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf | dA&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = cb
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = cb
	ch = cc + 3824
	dB = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dB + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = cd
	*(*int32)(unsafe.Add(a, uint32(ce))) = am
	an = e
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = an
	if an != 0 {
		goto p
	}
	u = -1
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = c
	goto e
v:
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ar = Fn4220(m, 20187664)
	a = m.M
	if ar == 0 {
		av = aq
		goto w
	}
	d = ar
	goto u
y:
	x = 0
	aE = Fn3050(m, aC, aD, 1, x, x)
	a = m.M
	if aE == x {
		aF = x
		goto ah
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[6]))
	cB = Fn3053(m, cA, aE, cz)
	a = m.M
	aF = cB
ah:
	k = aF
	goto z
ai:
	n = 0
	goto g
A:
	aH = Fn4222(m, 20216096, aG)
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
	aZ = Fn4222(m, 20216096, aY)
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
	bh = Fn4222(m, 20216096, bg)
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
	bz = Fn4222(m, 20216096, by)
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
	bT = Fn4222(m, 20216096, bS)
	a = m.M
	if bT != 0 {
		j = bT
		goto Z
	}
	goto am
p:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if dC != 0 {
		goto q
	}
	ci = 16795237
	cj = Fn12685(m, ci)
	a = m.M
	if -1 < cj {
		goto an
	}
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, dE, 16900328)
	a = m.M
	ao = dD
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = ao
	if ao != 0 {
		goto q
	}
	u = -1
	goto b
ae:
	ca = Fn4220(m, 20190240)
	a = m.M
	if ca != 0 {
		e = ca
		goto af
	}
	Fn1777(m, 20193444)
	a = m.M
	an = 0
	goto ag
q:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if dG != 0 {
		goto r
	}
	t = Fn3052(m, 16787192)
	a = m.M
	if t != 0 {
		goto ap
	}
	ap = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))) = ap
	if ap != 0 {
		goto r
	}
	u = -1
	goto b
an:
	ck = 0
	dF = Fn3050(m, ci, cj, 1, ck, ck)
	a = m.M
	ao = dF
	goto ao
r:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62]))) = cn
	u = cn
	goto b
ap:
	dH = Fn3967(m, t, 0)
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
	Fn2144(m, t)
	a = m.M
s:
	ap = dH
	goto aq
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, at, c, s, au, av, y, z, aw, A, t, ax, ay, az, aA, aB int32
	var aC, B, h, aD, C, l, n, d, b, o, p, v, D, E, F, aE int32
	var G, aF, H, I, J, K, L, w, N, O, q, P, aG, aH, Q, R int32
	var k, S, T, i, j, e, U, V, W, f, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, r, ar int32
	var as, x, g int32
	_, _, _ = av, aB, aH
	u = 0
	at = m.G0
	c = at - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	if l3 != 0 {
		goto v
	}
	s = 16888538
w:
	if l1 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	av = Fn4103(m, au, 17002962, c)
	a = m.M
	g = u
a:
	m.G0 = c + 64
	return g
v:
	s = 16785496
	goto w
x:
	if l2 != 0 {
		goto y
	}
	if 1 < l1 {
		goto j
	}
z:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn571(m, aC)
	a = m.M
	if B != 0 {
		h = B
		goto k
	}
	g = 0
	goto a
k:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aD != 20198636 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
A:
	C = 0
	l = l0
	n = l1
	d = C
	b = C
b:
	o = l
	p = n
l:
	if h != 0 {
		goto B
	}
	if p < 1 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	i = o + 4
	j = p + -1
	e = v
D:
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if U == 0 {
		goto E
	}
	V = Fn862(m, U, e)
	a = m.M
	if V != 0 {
		f = V
		goto d
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	if b == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if d == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	r = 0
	if h == r {
		g = r
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		g = r
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		g = r
		goto a
	}
	x = r
o:
	Fn2144(m, h)
	a = m.M
	g = x
	goto a
j:
	h = 0
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 60
	y = 0
	if l3 != 0 {
		goto F
	}
	z = 20232320
G:
	aw = m.G0
	A = 16
	t = aw - A
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c + 48
	ax = Fn4239(m, l0+l1<<2, y, 0, l2, z, t+12)
	a = m.M
	m.G0 = t + A
	if ax == 0 {
		g = y
		goto a
	}
	if l1 < 2 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ay == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = Fn4103(m, aA, 16806432, c+32)
	a = m.M
	g = az
	goto a
F:
	z = 20232364
	goto G
p:
	if l1 <= 1 {
		goto z
	}
	goto j
H:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
	goto e
q:
	Fn2144(m, ai)
	a = m.M
	l = i
	n = j
	d = ah
	b = ag
	goto b
r:
	ag = b
	ah = d
	ai = f
	goto q
m:
	if b != 0 {
		goto I
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q == 0 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		k = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	k = q
s:
	if h == 0 {
		g = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		g = k
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T == 0 {
		x = k
		goto o
	}
	g = k
	goto a
B:
	E = Fn572(m, h)
	a = m.M
	if E != 0 {
		i = o
		j = p
		e = E
		goto D
	}
	F = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if G == F {
		H = F
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = aF
K:
	if H == 0 {
		goto m
	}
	if b == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	w = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		g = w
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O == 0 {
		x = w
		goto o
	}
	g = w
	goto a
c:
	k = d
	goto s
I:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = Fn4103(m, aG, 16781569, c+16)
	a = m.M
	goto c
d:
	if b != 0 {
		goto L
	}
	l = i
	n = j
	d = e
	b = f
	goto b
E:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	f = e
	goto d
L:
	X = Fn2162(m, f, b, l3)
	a = m.M
	if X < 0 {
		goto H
	}
	if X == 0 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto t
	}
	Fn2144(m, b)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		l = i
		n = j
		d = e
		b = f
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		l = i
		n = j
		d = e
		b = f
		goto b
	}
	ag = f
	ah = e
	ai = d
	goto q
M:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto u
	}
	Fn2144(m, e)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		o = i
		p = j
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		o = i
		p = j
		goto l
	}
	goto r
	goto r
}
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, d, w, cd, Z, s, x, aa, aH, ab, aI, ac, y, ad, aJ, N int32
	var aK, ae, aL, aM, ce, aN, t, O, aO, z, A, B, af, cf, e, cg int32
	var ch, ci, cj, ck, cl, cm, cn, aP, co, cp, cq, cr, cs, C, aQ, aR int32
	var ct, aS, ag, b, D, ah, E, aT, aU, cu, cv, cw, cx, cy, aV, aW int32
	var ai, aj, aX, cz, cA, cB, cC, cD, aY, aZ, ak, al, cE, cF, am, f int32
	var F, a0, a1, a2, P, a3, a4, a5, a6, an, a7, a8, n, Q, a9, ao int32
	var ba, cG, bb, G, ap, bc, bd, u, be, cH, cI, aq, g, H, bf, bg int32
	var bh, R, bi, bj, bk, bl, ar, bm, bn, o, as, bo, at, bp, cJ, au int32
	var h, I, bq, br, bs, S, bt, bu, bv, bw, av, bx, by, p, aw, cK int32
	var cL, ax, i, J, bz, bA, bB, T, bC, bD, bE, bF, ay, bG, bH, q int32
	var az, bI, bJ, bK, aA, bL, cM, bM, K, aB, bN, bO, v, bP, cN, aC int32
	var j, L, bQ, bR, bS, U, bT, bU, bV, bW, aD, bX, bY, r, aE, bZ int32
	var b0, b1, aF, V, cO, W, X, b2, b3, Y, b4, b5, aG, b6, b7, b8 int32
	var b9, ca, cb, k, l, c int32
	_, _, _, _ = ck, cr, cy, cD
	cc = m.G0
	d = cc - 48
	m.G0 = d
	if l3 != 0 {
		goto J
	}
	if l1 == 0 {
		goto K
	}
	if -1 < l2 {
		goto o
	}
K:
	w = 0
	cd = Fn4244(m, l1, l2, w, l3, 20232528, w, w, w, 1, d+32)
	a = m.M
	if cd != 0 {
		goto o
	}
	c = w
a:
	m.G0 = d + 48
	return c
b:
	Fn2144(m, k)
	a = m.M
	c = l
	goto a
m:
	aT = 0
	if E == 20198636 {
		aj = aT
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if cu&16 != 0 {
		aj = E
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cv
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[5]))
	cy = Fn4103(m, cx, 16850049, d+16)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		c = cw
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	ai = 0
	if aW == ai {
		k = b
		l = ai
		goto b
	}
	c = ai
	goto a
j:
	af = 20299852
	cf = m.G0
	e = cf - 32
	m.G0 = e
	cg = *(*int32)(unsafe.Add(a, _consts[73]))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg+87))))
	if ch&16 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[5]))
	ck = Fn4103(m, cj, 17050044, e)
	a = m.M
	C = ci
q:
	m.G0 = e + 32
	if C != 0 {
		goto M
	}
	c = 0
	goto a
o:
	z = 20198636
	A = 0
	B = 20198636
	goto j
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = 0
	x = Fn4244(m, l1, l2, s, l3, 20232528, s, s, s, 1, d+32)
	a = m.M
	if x == s {
		c = s
		goto a
	}
	aa = 0
	if Z == 0 {
		aH = 20198636
		z = aH
		A = aa
		B = aH
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if ab != 0 {
		goto N
	}
	ac = Z
	y = 20198636
O:
	ad = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ad != 0 {
		goto P
	}
	N = 20198636
	aK = ac
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ae != 0 {
		goto R
	}
	aL = 20198636
S:
	aM = 0
	ce = *(*int32)(unsafe.Add(a, uint32(x+12)))
	aN = Fn2163(m, ce)
	a = m.M
	if aN < aM {
		c = aM
		goto a
	}
	t = aL
	O = aN
T:
	if t == 20198636 {
		z = N
		A = O
		B = y
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		b = t
		D = N
		ah = O
		E = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aO + 1
	b = t
	D = N
	ah = O
	E = y
	goto m
N:
	aI = Z + -1
	if aI != 0 {
		ac = aI
		y = ab
		goto O
	}
	z = 20198636
	A = aa
	B = ab
	goto j
P:
	aJ = ac + -1
	if aJ == 0 {
		z = ad
		A = aa
		B = y
		goto j
	}
	N = ad
	aK = aJ
	goto Q
R:
	if uint32(aK) < 2 {
		t = ae
		O = 0
		goto T
	}
	aL = ae
	goto S
M:
	aQ = 20198636
	if C != aQ {
		b = C
		D = z
		ah = A
		E = B
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < aR {
		c = aQ
		goto a
	}
	ct = 0
	aS = aR + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = aS
	ag = 20198636
	if aS == ct {
		k = ag
		l = ag
		goto b
	}
	c = ag
	goto a
L:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(cn+3840)))
	if aP == 0 {
		co = *(*int32)(unsafe.Add(a, _consts[74]))
		Fn4116(m, co, 16922840)
		a = m.M
		C = cl
		goto q
	}
	cp = Fn1799(m, aP, af, e+28)
	a = m.M
	if cp != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	cq = *(*int32)(unsafe.Add(a, _consts[74]))
	cr = Fn4103(m, cq, 16970224, e+16)
	a = m.M
U:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	C = cs
	goto q
p:
	if D == 20198636 {
		al = aT
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if cz&16 != 0 {
		al = D
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[5]))
	cD = Fn4103(m, cC, 16850090, d)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		c = cB
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	ak = 0
	if aZ == ak {
		k = b
		l = ak
		goto b
	}
	c = ak
	goto a
r:
	if l2 < 1 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto V
	}
	cF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cF, 16925952)
	a = m.M
	Q = -1
s:
	if aj == 0 {
		goto W
	}
	if Q != 0 {
		goto l
	}
	if l2 == 1 {
		goto k
	}
	at = l1 + 4
	bp = l2 + -1
X:
	if b != 0 {
		goto Y
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cJ, 16925952)
	a = m.M
	aw = -1
t:
	if aw != 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(at)))
	if b != 0 {
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cL, 16925952)
	a = m.M
	az = -1
v:
	if az != 0 {
		goto l
	}
	bI = bp + -1
	if bI == 0 {
		goto k
	}
	at = at + 4
	bp = bI
	goto X
u:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b9 <= 1073741823 {
		goto aa
	}
	c = 0
	goto a
k:
	if al != 0 {
		goto ab
	}
	bL = Fn4117(m)
	a = m.M
	if b != 0 {
		goto ac
	}
	if bL != 0 {
		v = -1
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cM, 16902938)
	a = m.M
	bP = -1
ad:
	bZ = bP
ae:
	if bZ == 0 {
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 <= 1073741823 {
		goto ag
	}
	c = 0
	goto a
V:
	am = -1
	f = Fn2167(m, b, 20302124)
	a = m.M
	if f == 0 {
		n = am
		goto c
	}
	F = Fn2152(m, cE)
	a = m.M
	if F != 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		n = am
		goto c
	}
	a1 = -1
	a2 = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		n = a1
		goto c
	}
	Fn2144(m, f)
	a = m.M
	Q = -1
	goto s
c:
	Q = n
	goto s
ah:
	P = Fn862(m, f, F)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto w
	}
	Fn2144(m, F)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto x
	}
	Fn2144(m, f)
	a = m.M
x:
	if P == 0 {
		n = am
		goto c
	}
	an = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		n = an
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a8
	if a8 != 0 {
		n = an
		goto c
	}
	Fn2144(m, P)
	a = m.M
	n = an
	goto c
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bJ <= 1073741823 {
		goto ai
	}
	c = 0
	goto a
W:
	if Q != 0 {
		goto l
	}
	if l2 == 1 {
		goto k
	}
	a9 = l2 + -1
	ao = l1 + 4
aj:
	ba = Fn4117(m)
	a = m.M
	if b != 0 {
		goto ak
	}
	if ba != 0 {
		u = -1
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cG, 16902938)
	a = m.M
	be = -1
al:
	if be != 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if b != 0 {
		goto am
	}
	cI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cI, 16925952)
	a = m.M
	as = -1
y:
	if as != 0 {
		goto l
	}
	bo = a9 + -1
	if bo == 0 {
		goto k
	}
	a9 = bo
	ao = ao + 4
	goto aj
i:
	be = u
	goto al
ak:
	bb = -1
	if ba != 0 {
		u = bb
		goto i
	}
	G = Fn3052(m, 17053428)
	a = m.M
	if G == 0 {
		u = bb
		goto i
	}
	ap = Fn1320(m, G, b, 1)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		u = ap
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		u = ap
		goto i
	}
	Fn2144(m, G)
	a = m.M
	u = ap
	goto i
am:
	aq = -1
	g = Fn2167(m, b, 20302124)
	a = m.M
	if g == 0 {
		o = aq
		goto d
	}
	H = Fn2152(m, cH)
	a = m.M
	if H != 0 {
		goto an
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		o = aq
		goto d
	}
	bg = -1
	bh = bf + bg
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		o = bg
		goto d
	}
	Fn2144(m, g)
	a = m.M
	as = -1
	goto y
d:
	as = o
	goto y
an:
	R = Fn862(m, g, H)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto z
	}
	Fn2144(m, H)
	a = m.M
z:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto A
	}
	Fn2144(m, g)
	a = m.M
A:
	if R == 0 {
		o = aq
		goto d
	}
	ar = 0
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		o = ar
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		o = ar
		goto d
	}
	Fn2144(m, R)
	a = m.M
	o = ar
	goto d
Y:
	au = -1
	h = Fn2167(m, b, 20302124)
	a = m.M
	if h == 0 {
		p = au
		goto e
	}
	I = Fn2152(m, aj)
	a = m.M
	if I != 0 {
		goto ao
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		p = au
		goto e
	}
	br = -1
	bs = bq + br
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		p = br
		goto e
	}
	Fn2144(m, h)
	a = m.M
	aw = -1
	goto t
e:
	aw = p
	goto t
ao:
	S = Fn862(m, h, I)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto B
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto B
	}
	Fn2144(m, I)
	a = m.M
B:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto C
	}
	Fn2144(m, h)
	a = m.M
C:
	if S == 0 {
		p = au
		goto e
	}
	av = 0
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		p = av
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		p = av
		goto e
	}
	Fn2144(m, S)
	a = m.M
	p = av
	goto e
Z:
	ax = -1
	i = Fn2167(m, b, 20302124)
	a = m.M
	if i == 0 {
		q = ax
		goto f
	}
	J = Fn2152(m, cK)
	a = m.M
	if J != 0 {
		goto ap
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		q = ax
		goto f
	}
	bA = -1
	bB = bz + bA
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		q = bA
		goto f
	}
	Fn2144(m, i)
	a = m.M
	az = -1
	goto v
f:
	az = q
	goto v
ap:
	T = Fn862(m, i, J)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto D
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto D
	}
	Fn2144(m, J)
	a = m.M
D:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto E
	}
	Fn2144(m, i)
	a = m.M
E:
	if T == 0 {
		q = ax
		goto f
	}
	ay = 0
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		q = ay
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		q = ay
		goto f
	}
	Fn2144(m, T)
	a = m.M
	q = ay
	goto f
ai:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	aA = 0
	if bK == aA {
		k = b
		l = aA
		goto b
	}
	c = aA
	goto a
ab:
	if b != 0 {
		goto aq
	}
	cN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cN, 16925952)
	a = m.M
	aE = -1
F:
	bZ = aE
	goto ae
h:
	bP = v
	goto ad
ac:
	bM = -1
	if bL != 0 {
		v = bM
		goto h
	}
	K = Fn3052(m, 17063705)
	a = m.M
	if K == 0 {
		v = bM
		goto h
	}
	aB = Fn1320(m, K, b, 1)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		v = aB
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		v = aB
		goto h
	}
	Fn2144(m, K)
	a = m.M
	v = aB
	goto h
aq:
	aC = -1
	j = Fn2167(m, b, 20302124)
	a = m.M
	if j == 0 {
		r = aC
		goto g
	}
	L = Fn2152(m, al)
	a = m.M
	if L != 0 {
		goto ar
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		r = aC
		goto g
	}
	bR = -1
	bS = bQ + bR
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		r = bR
		goto g
	}
	Fn2144(m, j)
	a = m.M
	aE = -1
	goto F
g:
	aE = r
	goto F
ar:
	U = Fn862(m, j, L)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto G
	}
	Fn2144(m, L)
	a = m.M
G:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto H
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto H
	}
	Fn2144(m, j)
	a = m.M
H:
	if U == 0 {
		r = aC
		goto g
	}
	aD = 0
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		r = aD
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		r = aD
		goto g
	}
	Fn2144(m, U)
	a = m.M
	r = aD
	goto g
af:
	if ah == 0 {
		goto I
	}
	V = 0
	cO = m.G0
	W = cO - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b
	X = Fn873(m, 20290124, W+12, -2147483647, V)
	a = m.M
	if X != 0 {
		goto as
	}
	Y = -1
n:
	m.G0 = W + 16
	if -1 < Y {
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b4 <= 1073741823 {
		goto at
	}
	c = 0
	goto a
ag:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	aF = 0
	if b1 == aF {
		k = b
		l = aF
		goto b
	}
	c = aF
	goto a
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b6 <= 1073741823 {
		goto au
	}
	c = 20198636
	goto a
as:
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b2 {
		Y = V
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b3
	if b3 != 0 {
		Y = V
		goto n
	}
	Fn2144(m, X)
	a = m.M
	Y = V
	goto n
at:
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aG = 0
	if b5 == aG {
		k = b
		l = aG
		goto b
	}
	c = aG
	goto a
au:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = 20198636
	if b7 != 0 {
		c = b8
		goto a
	}
	k = b
	l = b8
	goto b
aa:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	cb = 0
	if ca != 0 {
		c = cb
		goto a
	}
	k = b
	l = cb
	goto b
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, cz, b, cA, cB, au, B, av, cC, q, aw, cD, ax, r, f, cE int32
	var Z, ay, az, s, aA, cF, cG, cH, aB, aC, aD, cI, h, aE, cJ, e int32
	var aF, t, cK, cL, aa, aG, C, aH, aI, aJ, D, aK, aL, aM, cM, cN int32
	var aN, cO, cP, cQ, cR, aO, ab, cS, cT, cU, ac, aP, cV, d, cW, aQ int32
	var aR, cX, cY, i, E, cZ, aS, aT, c0, c1, c2, c3, c4, c5, aU, aV int32
	var c6, ad, aW, ae, aX, aY, c7, aZ, a0, a1, c8, a2, a3, c9, a4, a5 int32
	var a6, da, a7, db, dc, a8, af, dd, de, df, c, a9, F, ba, bb, ag int32
	var bc, G, bd, be, bf, H, bg, bh, bi, dg, dh, bj, di, dj, dk, dl int32
	var bk, dm, dn, I, J, do, dp, bl, j, bm, bn, bo, bp, bq, ah, br int32
	var dq, bs, dr, o, ds, bt, bu, dt, bv, ai, du, dv, dw, dx, dy, dz int32
	var K, dA, bw, aj, dB, dC, dD, dE, ak, dF, bx, al, by, dG, bz, bA int32
	var u, bB, dH, bC, v, g, dI, am, bD, bE, w, bF, dJ, dK, dL, bG int32
	var bH, bI, dM, k, bJ, dN, L, an, bK, N, bL, bM, bN, O, bO, bP int32
	var bQ, dO, dP, bR, dQ, dR, dS, dT, ao, bS, dU, bT, P, bU, bV, bW int32
	var Q, dV, bX, ap, bY, dW, bZ, dX, b0, dY, b1, aq, b2, R, b3, b4 int32
	var b5, S, b6, b7, b8, dZ, d0, b9, d1, d2, d3, d4, d5, d6, ca, ar int32
	var d7, d8, d9, l, n, as, ea, cb, cc, cd, eb, ce, ec, x, cf, ed int32
	var cg, T, ch, ci, cj, U, ck, cl, cm, cn, co, y, cp, ee, cq, cr int32
	var z, cs, ct, cu, cv int32
	var A, cw, ef, V, eg, eh, W, ei, ej, cx, ek, X, Y, el, cy, at int64
	_, _, _, _, _, _, _, _ = cR, c0, df, dl, dw, dT, d4, d9
	p = 0
	cz = m.G0
	b = cz - 80
	m.G0 = b
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	if l1 == p {
		B = p
		goto Q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cB != 0 {
		goto R
	}
	au = 0
S:
	B = au
Q:
	av = *(*int32)(unsafe.Add(a, uint32(cA+88)))
	if av == 0 {
		e = p
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if cC == 0 {
		e = p
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aw = b + 16
	if B != 0 {
		goto T
	}
	r = 0
U:
	f = Fn4110(m, q)
	a = m.M
	if r == 0 {
		goto x
	}
	if f == 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if cE != -4 {
		goto y
	}
	Z = 0
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		h = Z
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		h = Z
		goto b
	}
	Fn2144(m, f)
	a = m.M
	h = Z
b:
	if r == 0 {
		goto z
	}
	if h != 0 {
		goto z
	}
	aE = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aE
	ef = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = ef
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cJ
z:
	e = h
w:
	if l2 == 0 {
		goto V
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t == aF {
		goto W
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cK != cL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
W:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aG = l0 + 24
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		goto i
	}
	Fn2144(m, C)
	a = m.M
i:
	aJ = l0 + 28
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if D == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto j
	}
	Fn2144(m, D)
	a = m.M
j:
	aM = l0 + 20
	cM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cM == 0 {
		goto Y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	Fn4767(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
Y:
	aN = l0 + 8
	cO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cO == cP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn4760(m, aa)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	cR = Fn4806(m, cQ)
	a = m.M
	Fn4791(m, aa)
	a = m.M
Z:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	l = t
	n = e
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as != 0 {
		goto aa
	}
	cb = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = cb
	cc = as
	cd = n
ac:
	if cc != 0 {
		goto A
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eb != 0 {
		goto A
	}
	ce = 0
	ec = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ec == ce {
		cv = ce
		goto ad
	}
A:
	x = Fn4067(m, b+16, cd)
	a = m.M
	if x != 0 {
		goto ae
	}
	if l2 == 0 {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cf == 0 {
		goto af
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = 1
	if uint32(cg) < uint32(ed+cg) {
		goto c
	}
af:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto k
	}
	Fn2144(m, T)
	a = m.M
k:
	cj = l2 + 4
	U = *(*int32)(unsafe.Add(a, uint32(cj)))
	if U == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto l
	}
	Fn2144(m, U)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -8
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
c:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = co
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if y == co {
		goto ag
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cp == 0 {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if ee == 0 {
		goto B
	}
	Fn2361(m, cp)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
ag:
	cq = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if cq == 0 {
		goto ah
	}
	Fn2361(m, cq)
	a = m.M
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if cr == 0 {
		goto ai
	}
	Fn2361(m, cr)
	a = m.M
ai:
	z = b + 36
	cs = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if cs == 0 {
		goto aj
	}
	Fn2361(m, cs)
	a = m.M
aj:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(z))) = cy
	ct = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if ct == 0 {
		goto ak
	}
	Fn2361(m, ct)
	a = m.M
ak:
	cu = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if cu == 0 {
		goto al
	}
	Fn2361(m, cu)
	a = m.M
al:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(z))) = at
	cv = -1
ad:
	m.G0 = b + 80
	return cv
R:
	au = l1
	goto S
T:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if cD == -1 {
		goto am
	}
	ax = B
an:
	r = ax
	goto U
am:
	ax = 0
	goto an
y:
	s = Fn4050(m, b+36, f)
	a = m.M
	if s == 0 {
		goto ao
	}
	aA = b + 24
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = Fn4121(m, q, cF)
	a = m.M
	if cG != 0 {
		goto ap
	}
	cw = 4294967294
aq:
	*(*int64)(unsafe.Add(a, uint32(aA))) = cw
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aA
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cH
	Fn4127(m)
	a = m.M
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto C
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto C
	}
	Fn2144(m, f)
	a = m.M
C:
	aD = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if aD == 0 {
		h = s
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if cI == 0 {
		h = s
		goto b
	}
	Fn4119(m, s, 0)
	a = m.M
	h = s
	goto b
x:
	if f != 0 {
		goto y
	}
	h = 0
	goto b
ap:
	cw = 4294967293
	goto aq
ar:
	d6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d6 != 0 {
		goto as
	}
	Fn4070(m, c)
	a = m.M
f:
	l = o
	n = e
	goto a
V:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b2 = l0 + 24
	R = *(*int32)(unsafe.Add(a, uint32(b2)))
	if R == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto m
	}
	Fn2144(m, R)
	a = m.M
m:
	b5 = l0 + 28
	S = *(*int32)(unsafe.Add(a, uint32(b5)))
	if S == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto n
	}
	Fn2144(m, S)
	a = m.M
n:
	b8 = l0 + 20
	dZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dZ == 0 {
		goto at
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	Fn4767(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
at:
	b9 = l0 + 8
	d1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d1 == d2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn4760(m, aq)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	d4 = Fn4806(m, d3)
	a = m.M
	Fn4791(m, aq)
	a = m.M
au:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cc = d5
	cd = e
	goto ac
X:
	aO = 0
	if t == aO {
		goto av
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ab == 20193232 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab+84)))
	if cS&536870912 != 0 {
		goto o
	}
	cT = Fn2627(m, ab, 20193232)
	a = m.M
	if cT != 0 {
		goto o
	}
av:
	Fn4147(m, 16960634, 4611)
	a = m.M
	ac = -1
aw:
	if ac < 0 {
		goto D
	}
	if ac == 0 {
		c = aO
		goto E
	}
	aP = l0 + 28
	cV = *(*int32)(unsafe.Add(a, uint32(aP)))
	d = Fn4060(m, cV)
	a = m.M
	if d == 0 {
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = 1
	aR = b + 64
	cX = Fn4805(m)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if cY < aQ {
		goto F
	}
	i = d + 16
	E = 0
ax:
	cZ = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	aS = Fn1868(m, cW, cZ)
	a = m.M
	if aS == 0 {
		goto ay
	}
	aT = Fn2359(m, 1, 24)
	a = m.M
	if aT != 0 {
		goto az
	}
	c0 = Fn4137(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
G:
	aU = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	if aU != -5524 {
		goto aA
	}
	Fn4127(m)
	a = m.M
aB:
	Fn4119(m, 16862720, 0)
	a = m.M
H:
	if E != 0 {
		goto aC
	}
	a5 = -1
aD:
	if -1 < a5 {
		c = d
		goto E
	}
	a6 = -9
	da = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if da == a6 {
		goto aE
	}
	a7 = -7
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	db = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	eg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eg
	dc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if dc != 0 {
		goto aG
	}
	Fn4070(m, d)
	a = m.M
e:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dC != 0 {
		goto I
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dD != 0 {
		goto I
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dE == 0 {
		goto aH
	}
I:
	ak = 0
	dF = m.G0
	bx = 16
	al = dF - bx
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = ak
	Fn4120(m, 16808534, ak, ak)
	a = m.M
	m.G0 = al + bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if by == 0 {
		L = e
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dG == 0 {
		L = e
		goto p
	}
	Fn2361(m, by)
	a = m.M
	L = e
p:
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bK = l0 + 24
	N = *(*int32)(unsafe.Add(a, uint32(bK)))
	if N == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto q
	}
	Fn2144(m, N)
	a = m.M
q:
	bN = l0 + 28
	O = *(*int32)(unsafe.Add(a, uint32(bN)))
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto r
	}
	Fn2144(m, O)
	a = m.M
r:
	bQ = l0 + 20
	dO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dO == 0 {
		goto aI
	}
	dP = *(*int32)(unsafe.Add(a, uint32(an+8)))
	Fn4767(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
aI:
	bR = l0 + 8
	dQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	dR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dQ == dR {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn4760(m, an)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(bR)))
	dT = Fn4806(m, dS)
	a = m.M
	Fn4791(m, an)
	a = m.M
aJ:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	l = 0
	n = L
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967289
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	ao = *(*int32)(unsafe.Add(a, uint32(dn+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	if ao != -5524 {
		goto aL
	}
	bS = 0
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = dU + 88
	P = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS
	if P == bS {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bV
	if bV != 0 {
		goto g
	}
	Fn2144(m, P)
	a = m.M
g:
	Q = 0
	dV = m.G0
	bX = 16
	ap = dV - bX
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = Q
	Fn4120(m, 16862720, Q, Q)
	a = m.M
	m.G0 = ap + bX
	l = Q
	n = e
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -7
	dB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dB
	ej = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ej
	goto e
o:
	cU = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ac = cU
	goto aw
E:
	a9 = l0 + 28
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	if F == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto s
	}
	Fn2144(m, F)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bc = l0 + 24
	G = *(*int32)(unsafe.Add(a, uint32(bc)))
	if G == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto t
	}
	Fn2144(m, G)
	a = m.M
t:
	bf = l0 + 28
	H = *(*int32)(unsafe.Add(a, uint32(bf)))
	if H == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto u
	}
	Fn2144(m, H)
	a = m.M
u:
	bi = l0 + 20
	dg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dg == 0 {
		goto aM
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	Fn4767(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
aM:
	bj = l0 + 8
	di = *(*int32)(unsafe.Add(a, uint32(bj)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if di == dj {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn4760(m, ag)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	dl = Fn4806(m, dk)
	a = m.M
	Fn4791(m, ag)
	a = m.M
aN:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	bk = 0
	if c == bk {
		l = bk
		n = e
		goto a
	}
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	if J == dm {
		goto aO
	}
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71]))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72]))) = dp + -1
	Fn2197(m, J)
	a = m.M
	j = J
aP:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+3836)))
	bp = bo + 4
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = j + -8
	*(*int32)(unsafe.Add(a, uint32(bq))) = ah
	br = j + -4
	dq = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bq | dq&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = bm
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bm
	bs = bn + 3824
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dr + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bo
	*(*int32)(unsafe.Add(a, uint32(bp))) = ah
	o = j
aQ:
	if o == 0 {
		goto v
	}
	ds = Fn4064(m, c, o)
	a = m.M
	if -1 < ds {
		goto ar
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto v
	}
	Fn2144(m, o)
	a = m.M
v:
	dt = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dt != 0 {
		goto aR
	}
	Fn4070(m, c)
	a = m.M
h:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dx != 0 {
		goto J
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dy != 0 {
		goto J
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dz == 0 {
		goto aK
	}
J:
	K = 0
	dA = m.G0
	bw = 16
	aj = dA - bw
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = K
	Fn4120(m, 16808534, K, K)
	a = m.M
	m.G0 = aj + bw
	l = K
	n = e
	goto a
K:
	a5 = a4
	goto aD
F:
	a4 = 0
	goto K
L:
	a0 = 8
	a1 = d + a0
	c8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = c8 + a2
	a3 = E + a2
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 < c9 {
		i = i + a0
		E = a3
		goto ax
	}
	goto F
ay:
	c5 = Fn4117(m)
	a = m.M
	if c5 == 0 {
		goto L
	}
	goto G
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	c1 = Fn4805(m)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	c3 = Fn4036(m, c1, aS, aQ, c2)
	a = m.M
	if -1 < c3 {
		goto L
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn2361(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto G
aS:
	c6 = Fn4122(m, aV)
	a = m.M
	if c6 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = 4294967287
	goto H
aA:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[75])))
	if aV != 0 {
		goto aS
	}
	goto aB
aC:
	ad = d + 12
	aW = E
aT:
	Fn4071(m, ad)
	a = m.M
	ae = -1
	aX = 8
	aY = d + aX
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = c7 + ae
	aZ = aW + ae
	if aZ != 0 {
		ad = ad + aX
		aW = aZ
		goto aT
	}
	a4 = ae
	goto K
aE:
	a7 = a6
	goto aF
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a8 == 0 {
		Fn4070(m, d)
		a = m.M
		goto e
	}
	eh = *(*int64)(unsafe.Add(a, uint32(a8+8)))
	af = Fn4785(m, eh)
	a = m.M
	dd = Fn4784(m)
	a = m.M
	if af == dd {
		Fn4070(m, d)
		a = m.M
		goto e
	}
	de = Fn4784(m)
	a = m.M
	if af == de {
		Fn4070(m, d)
		a = m.M
		goto e
	}
	df = Fn4275(m, af, 1761, d, 0)
	a = m.M
	goto e
aO:
	bl = Fn4220(m, 20190240)
	a = m.M
	if bl != 0 {
		j = bl
		goto aP
	}
	Fn1777(m, 20193444)
	a = m.M
	o = 0
	goto aQ
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bv == 0 {
		Fn4070(m, c)
		a = m.M
		goto h
	}
	ei = *(*int64)(unsafe.Add(a, uint32(bv+8)))
	ai = Fn4785(m, ei)
	a = m.M
	du = Fn4784(m)
	a = m.M
	if ai == du {
		Fn4070(m, c)
		a = m.M
		goto h
	}
	dv = Fn4784(m)
	a = m.M
	if ai == dv {
		Fn4070(m, c)
		a = m.M
		goto h
	}
	dw = Fn4275(m, ai, 1761, c, 0)
	a = m.M
	goto h
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	if bz != 0 {
		goto aU
	}
	bA = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bB = b + 16
	if b != 0 {
		goto aW
	}
	v = 0
aX:
	g = Fn4110(m, u)
	a = m.M
	if v == 0 {
		goto M
	}
	if g == 0 {
		goto M
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if dI != -4 {
		goto N
	}
	am = 0
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		k = am
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		k = am
		goto d
	}
	Fn2144(m, g)
	a = m.M
	k = am
d:
	if v == 0 {
		goto O
	}
	if k != 0 {
		goto O
	}
	bJ = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bJ
	ek = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = ek
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
O:
	L = k
	goto p
aU:
	bA = bz
	goto aV
aW:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	if dH == -1 {
		goto aY
	}
	bC = b
aZ:
	v = bC
	goto aX
aY:
	bC = 0
	goto aZ
N:
	w = Fn4050(m, b+36, g)
	a = m.M
	if w == 0 {
		goto a0
	}
	bF = b + 24
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = Fn4121(m, u, dJ)
	a = m.M
	if dK != 0 {
		goto a1
	}
	cx = 4294967294
a2:
	*(*int64)(unsafe.Add(a, uint32(bF))) = cx
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bF
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dL
	Fn4127(m)
	a = m.M
a0:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto P
	}
	Fn2144(m, g)
	a = m.M
P:
	bI = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if bI == 0 {
		k = w
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if dM == 0 {
		k = w
		goto d
	}
	Fn4119(m, w, 0)
	a = m.M
	k = w
	goto d
M:
	if g != 0 {
		goto N
	}
	k = 0
	goto d
a1:
	cx = 4294967293
	goto a2
a3:
	bY = 0
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*int32)(unsafe.Add(a, uint32(dW+88)))
	if bZ == bY {
		b0 = bY
		goto a4
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	b0 = dX
a4:
	dY = Fn4118(m, b0, bW)
	a = m.M
	if dY != 0 {
		goto a5
	}
	l = 0
	n = e
	goto a
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[75])))
	if bW != 0 {
		goto a3
	}
	goto g
a5:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967287
	l = b1
	n = e
	goto a
as:
	ca = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ca == 0 {
		Fn4070(m, c)
		a = m.M
		goto f
	}
	el = *(*int64)(unsafe.Add(a, uint32(ca+8)))
	ar = Fn4785(m, el)
	a = m.M
	d7 = Fn4784(m)
	a = m.M
	if ar == d7 {
		Fn4070(m, c)
		a = m.M
		goto f
	}
	d8 = Fn4784(m)
	a = m.M
	if ar == d8 {
		Fn4070(m, c)
		a = m.M
		goto f
	}
	d9 = Fn4275(m, ar, 1761, c, 0)
	a = m.M
	goto f
aa:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	cb = ea
	goto ab
ae:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = x
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto c
	}
	Fn2144(m, x)
	a = m.M
	goto c
}
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cM = Fn3182(m, l1)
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
	cT = Fn3182(m, l1)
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
	if ao == 20193232 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao+84)))
	if c2&536870912 != 0 {
		goto l
	}
	c3 = Fn2627(m, ao, 20193232)
	a = m.M
	if c3 != 0 {
		goto l
	}
	Fn4147(m, 16960634, 2568)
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
	if ap == 20193232 {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap+84)))
	if da&536870912 != 0 {
		goto m
	}
	db = Fn2627(m, ap, 20193232)
	a = m.M
	if db != 0 {
		goto m
	}
	Fn4147(m, 16960634, 5251)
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
	df = *(*int32)(unsafe.Add(a, _consts[74]))
	B = Fn3052(m, 16844668)
	a = m.M
	if B == de {
		goto n
	}
	Fn4107(m, l0, df, B)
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
	Fn2144(m, B)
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
	Fn2144(m, X)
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
	Fn2144(m, E)
	a = m.M
p:
	if W == 0 {
		goto ad
	}
	bO = 0
	dn = *(*int32)(unsafe.Add(a, _consts[76]))
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*int32)(unsafe.Add(a, uint32(do+88)))
	if bP == bO {
		bQ = bO
		goto ae
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = dp
ae:
	dq = Fn4118(m, bQ, dn)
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
	Fn2144(m, Y)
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
	Fn2144(m, ad)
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
	Fn2144(m, d)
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
	Fn2144(m, c)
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
	aN = Fn3112(m, aL+aJ*ah, aJ, aI, 46, -1)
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
		cO = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4116(m, cO, 16929449)
		a = m.M
		d = cN
		goto a
	}
	aQ = 20275416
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
	aV = aU*24 + 20302276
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
	cS = Fn3056(m, a0, a1+a0*x, y)
	a = m.M
	N = cS
	goto f
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aR = cP
	goto as
at:
	r = Fn3042(m, y, 127)
	a = m.M
	if r != 0 {
		goto ax
	}
	d = 0
	goto a
au:
	aV = aU<<5 + 20301252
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
	cV = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4116(m, cV, 16929449)
	a = m.M
	c = cU
	goto b
aF:
	a2 = 20275416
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
	a7 = a6*24 + 20302276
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
	cZ = Fn3056(m, bc, bd+bc*l, z)
	a = m.M
	Q = cZ
	goto g
aH:
	cW = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a3 = cW
	goto aI
aJ:
	s = Fn3042(m, z, 127)
	a = m.M
	if s != 0 {
		goto aN
	}
	c = 0
	goto b
aK:
	a7 = a6<<5 + 20301252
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
	if c4 != 20225472 {
		goto aS
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bg != -1 {
		bp = bg
		goto I
	}
aS:
	bh = Fn2165(m, d)
	a = m.M
	if bh != -1 {
		bp = bh
		goto I
	}
	t = Fn4125(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	if c5 == bi {
		goto aT
	}
	Fn4105(m, t)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	T = -1
	goto G
I:
	c9 = Fn1781(m, am, d, bp, n+12)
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
	if bj != 20193232 {
		goto aV
	}
	bl = 17036955
	bm = bi
aW:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	c8 = Fn4103(m, bm, bl, n)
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
	Fn2144(m, t)
	a = m.M
	goto t
aV:
	c6 = Fn2627(m, bj, 20193232)
	a = m.M
	if c6 != 0 {
		goto aX
	}
	bk = 17036996
aY:
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	bl = bk
	bm = c7
	goto aW
aX:
	bk = 17036955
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
	dc = Fn1831(m, bt, c)
	a = m.M
	aq = dc
	goto X
aZ:
	bF = Fn2158(m, U, 20281556, b+4)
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
	if by == 20190240 {
		goto a2
	}
	if by != 20193232 {
		goto a3
	}
a2:
	dg = Fn1799(m, f, l1, bx)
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
	Fn2144(m, f)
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
	bz = Fn504(m, f, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz
	if bz != 0 {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, _consts[78]))
	di = Fn4122(m, dh)
	a = m.M
	if di == 0 {
		goto v
	}
	Fn4127(m)
	a = m.M
	goto v
ab:
	bE = -1
	goto ac
a0:
	bH = Fn2158(m, bG, 20282980, C+12)
	a = m.M
	if bH < 1 {
		D = bH
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	as = Fn2163(m, dm)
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
	Fn2144(m, at)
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
	du = *(*int32)(unsafe.Add(a, _consts[74]))
	F = Fn3052(m, 16844668)
	a = m.M
	if F == dt {
		goto w
	}
	Fn4107(m, l0, du, F)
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
	Fn2144(m, F)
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
	Fn2144(m, ab)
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
	if dC != 20198044 {
		p = ce
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	if az == 20193232 {
		goto y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(az+84)))
	if dD&536870912 != 0 {
		goto y
	}
	dE = Fn2627(m, az, 20193232)
	a = m.M
	if dE != 0 {
		goto y
	}
	Fn4147(m, 16960634, 5251)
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
	dJ = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4115(m, l0, dJ, 16844668)
	a = m.M
	k = dI
bb:
	m.G0 = ac + 16
	if k == 0 {
		aA = ch
		goto L
	}
	if k == 20198636 {
		aA = ch
		goto L
	}
	dM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	dN = Fn1839(m, dM, c, k, 0, 1)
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
	Fn2144(m, k)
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
	Fn2144(m, j)
	a = m.M
A:
	if 0 <= p {
		goto bc
	}
	h = -1
	goto c
bd:
	b7 = Fn2158(m, Z, 20281556, b+12)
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
	if b0 == 20190240 {
		goto bg
	}
	if b0 != 20193232 {
		goto bh
	}
bg:
	dv = Fn1799(m, g, d, bZ)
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
	Fn2144(m, g)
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
	b1 = Fn504(m, g, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1
	if b1 != 0 {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, _consts[78]))
	dx = Fn4122(m, dw)
	a = m.M
	if dx == 0 {
		goto B
	}
	Fn4127(m)
	a = m.M
	goto B
a7:
	b6 = -1
	goto a8
be:
	b9 = Fn2158(m, b8, 20282980, G+12)
	a = m.M
	if b9 < 1 {
		H = b9
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aw = Fn2163(m, dB)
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
	Fn2144(m, ax)
	a = m.M
	H = aw
	goto i
y:
	dF = Fn1831(m, cf, c)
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
	dK = Fn508(m, o, l1, ac+12)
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
	Fn2144(m, o)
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
	dO = 20198636
	aB = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if dP&32 != 0 {
		goto bk
	}
	if aB == 20193232 {
		goto bl
	}
	dQ = Fn2627(m, aB, 20193232)
	a = m.M
	if dQ == 0 {
		goto bm
	}
bl:
	dR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dR, 16792923)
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
	if aD == 20193232 {
		goto bo
	}
	dV = Fn2627(m, aD, 20193232)
	a = m.M
	if dV == 0 {
		goto bp
	}
bo:
	dW = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dW, 16879578)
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
	cq = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < cq {
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = cq + 1
br:
	dS = Fn1792(m, v, c, dO)
	a = m.M
	aC = dS
	goto O
bm:
	Fn4147(m, 16960634, 2799)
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
	Fn4147(m, 16960634, 3288)
	a = m.M
	J = -1
	goto j
bs:
	dY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dY != 20225472 {
		goto bt
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if cr != -1 {
		cA = cr
		goto P
	}
bt:
	cs = Fn2165(m, c)
	a = m.M
	if cs != -1 {
		cA = cs
		goto P
	}
	w = Fn4125(m)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	if dZ == ct {
		goto bu
	}
	Fn4105(m, w)
	a = m.M
C:
	J = -1
	goto j
P:
	d3 = Fn1821(m, v, c, cA, 0)
	a = m.M
	J = d3
	goto j
bu:
	cu = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cu != 20193232 {
		goto bv
	}
	cw = 17036955
	cx = ct
bw:
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w
	d2 = Fn4103(m, cx, cw, I)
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
	Fn2144(m, w)
	a = m.M
	goto C
bv:
	d0 = Fn2627(m, cu, 20193232)
	a = m.M
	if d0 != 0 {
		goto bx
	}
	cv = 17036996
by:
	d1 = *(*int32)(unsafe.Add(a, _consts[5]))
	cw = cv
	cx = d1
	goto bw
bx:
	cv = 17036955
	goto by
}
func Fn4753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	aY = Fn12319(m, l2, C)
	a = m.M
	J = base.B2i32(aY == 0)
u:
	m.G0 = C + 144
	if J == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 20150632
	D = 20198636
	*(*int32)(unsafe.Add(a, uint32(c+52))) = D
	*(*int32)(unsafe.Add(a, uint32(c+48))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	if l3 != 0 {
		goto v
	}
	K = 16961597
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
	k = Fn2167(m, l1, 20295900)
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
	R = Fn2167(m, b, 20297368)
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
	Fn2144(m, aI)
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
	Fn2144(m, i)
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
	Fn2144(m, G)
	a = m.M
a:
	aN = 0
	bx = *(*int32)(unsafe.Add(a, _consts[79]))
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(by+88)))
	if aO == aN {
		aP = aN
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = bz
B:
	bA = Fn4118(m, aP, bx)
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
	bC = Fn12319(m, l2, H)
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
	Fn2144(m, B)
	a = m.M
e:
	q = 20198636
c:
	m.G0 = c + 64
	return q
v:
	K = 16961552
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
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, w, a2, 16920368)
	a = m.M
	b = a1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	a3 = Fn2184(m, k)
	a = m.M
	if a3 != 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	a8 = Fn4108(m, w, a7, 16927714, r)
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
	Fn2144(m, k)
	a = m.M
	b = x
	goto b
E:
	a9 = Fn868(m, w, k, 16984704, N)
	a = m.M
	x = a9
	goto F
h:
	U = Fn12685(m, l4)
	a = m.M
	if -1 < U {
		goto G
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, bb, 16900328)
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
	bd = Fn2171(m, e, 20294932, f)
	a = m.M
	if bd < 0 {
		n = f
		o = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	W = 0
	s = Fn873(m, 20292432, c+60, -2147483647, W)
	a = m.M
	if s == W {
		n = f
		o = e
		goto f
	}
	X = Fn2163(m, s)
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
	Fn2144(m, s)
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
		E = 20150616
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[80]))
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
	*(*int32)(unsafe.Add(a, _consts[81])) = 8
	ab = -1
L:
	if l2 == ab {
		E = 20150616
		goto l
	}
J:
	E = 20150632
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
	Fn2144(m, e)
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
	Fn2144(m, f)
	a = m.M
o:
	h = Fn3047(m, l5, -1)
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
	bc = Fn3050(m, l4, U, 1, V, V)
	a = m.M
	f = bc
	goto H
K:
	bg = Fn12614(m, t)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if bg == 0 {
		y = aa
		goto m
	}
	Fn12615(m, t)
	a = m.M
	y = aa
	goto m
M:
	u = Fn3047(m, l6, -1)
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
	Fn2144(m, b)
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
	am = 20150616
P:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = am
	an = 16
	*(*int32)(unsafe.Add(a, uint32(c+an))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17063705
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
	l = Fn2167(m, l1, 20276420)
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
	Fn2144(m, b)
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
	Fn2144(m, h)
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
	Fn2144(m, u)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	if l3 != 0 {
		goto S
	}
	F = 16873088
T:
	ax = Fn12685(m, F)
	a = m.M
	if -1 < ax {
		goto U
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, bu, 16900328)
	a = m.M
	g = bt
V:
	if g == 0 {
		goto t
	}
	bw = Fn2171(m, d, 20294540, g)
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
	am = 20150632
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
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, z, bl, 16920368)
	a = m.M
	d = bk
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	bm = Fn2184(m, l)
	a = m.M
	if bm != 0 {
		goto Y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	br = Fn4108(m, z, bq, 16927714, v)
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
	Fn2144(m, l)
	a = m.M
	d = A
	goto d
Y:
	bs = Fn868(m, z, l, 16984680, c)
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
	F = 16786411
	goto T
U:
	ay = 0
	bv = Fn3050(m, F, ax, 1, ay, ay)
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
	Fn2144(m, g)
	a = m.M
	q = d
	goto c
}
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cp, b, cq, cr, cs, aA, w, ct, cu, cv, aB, aC, cw, cx, aD, aE int32
	var cy, aF, i, cz, cA, aG, cB, cC, aH, aI, j, L, cD, aJ, aK, aL int32
	var aM, aN, cE, ab, ac, aO, cF, N, aP, aQ, O, aR, aS, P, cG, ad int32
	var aT, aU, ae, aV, Q, R, aW, aX, o, aY, cH, aZ, x, af, a0, a1 int32
	var p, a2, a3, ag, a4, a5, a6, ah, S, a7, ai, y, z, A, B, C int32
	var a8, a9, cI, cJ, cK, c, ba, bb, cL, cM, cN, D, aj, cO, e, cP int32
	var bc, bd, cQ, cR, be, bf, bg, cS, cT, ak, E, bh, bi, bj, bk, cU int32
	var q, bl, cV, cW, r, cX, al, f, F, bm, bn, bo, T, bp, bq, br int32
	var bs, am, bt, bu, k, an, bv, bw, bx, by, ao, ap, U, bz, bA, bB int32
	var bC, bD, cY, s, bE, cZ, c0, t, c1, aq, g, G, bF, bG, bH, V int32
	var bI, bJ, bK, bL, ar, bM, bN, l, as, bO, bP, bQ, c2, H, at, c3 int32
	var bR, c4, bS, bT, c5, c6, bU, c7, bV, c8, bW, c9, bX, W, bY, bZ int32
	var X, Y, b0, b1, Z, da, I, au, b2, db, dc, dd, de, df, dg, av int32
	var J, b3, b4, b5, b6, b7, b8, b9, ca, dh, u, cb, di, dj, v, dk int32
	var aw, h, K, cc, cd, ce, aa, cf, cg, ch, ci, ax, cj, ck, n, ay int32
	var cl, cm, az, cn, co, d int32
	_, _ = cr, cv
	cp = m.G0
	b = cp - 48
	m.G0 = b
	if l0 != 0 {
		goto M
	}
	d = 0
a:
	m.G0 = b + 48
	return d
M:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cq != 20429180 {
		cr = 0
		cs = m.G0
		aA = 16
		w = cs - aA
		m.G0 = w
		*(*int32)(unsafe.Add(a, uint32(w))) = 16961259
		*(*int32)(unsafe.Add(a, uint32(w)+4)) = 787
		ct = *(*int32)(unsafe.Add(a, _consts[0]))
		cu = *(*int32)(unsafe.Add(a, _consts[9]))
		cv = Fn4108(m, ct, cu, 16879944, w)
		a = m.M
		m.G0 = w + aA
		d = -1
		goto a
	}
	aB = -1
	aC = b + 36
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(cx+3840)))
	if aD != 0 {
		goto N
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE
	aF = aE
O:
	if aF < 0 {
		d = aB
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i != 0 {
		goto P
	}
	o = 1000
h:
	aY = Fn4117(m)
	a = m.M
	if l2 != 0 {
		goto Q
	}
	if aY != 0 {
		p = -1
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cH, 16902938)
	a = m.M
	a2 = -1
R:
	if a2 < 0 {
		d = aB
		goto a
	}
	a3 = l0
	ag = -1
S:
	a4 = ag + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if a5 != 0 {
		a3 = a5
		ag = a4
		goto S
	}
	if ag+2 <= o {
		a7 = l0
		goto n
	}
	a6 = l0
	ah = a4
T:
	S = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	if S == 0 {
		goto U
	}
	if uint32(o) < uint32(ah) {
		a6 = S
		ah = ah + -1
		goto T
	}
U:
	if S != 0 {
		a7 = S
		goto n
	}
	d = 0
	goto a
N:
	cy = Fn1869(m, aD, 16795780, aC)
	a = m.M
	aF = cy
	goto O
P:
	cz = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+87))))
	if cA&1 == 0 {
		Q = i
		R = 1000
		goto o
	}
	aG = b + 44
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	if i != 0 {
		goto V
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	P = -1
p:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < cG {
		ae = 2147483647
		goto q
	}
	if 0 < P {
		ae = P
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU
	if aU != 0 {
		goto r
	}
	Fn2144(m, ad)
	a = m.M
r:
	d = 0
	goto a
o:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aW {
		o = R
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX
	if aX != 0 {
		o = R
		goto h
	}
	Fn2144(m, Q)
	a = m.M
	o = R
	goto h
V:
	cB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+84)))
	aH = cC & 16777216
	if aH != 0 {
		j = i
		goto s
	}
	aI = Fn507(m, i)
	a = m.M
	if aI != 0 {
		j = aI
		goto s
	}
	P = -1
	goto p
s:
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(L) {
		goto W
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j+12)))
	O = cD * (1 - L&3)
i:
	if aH != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	P = O
	goto p
W:
	aJ = 3
	aK = int32(uint32(L) >> (uint(aJ) % 32))
	aL = L & aJ
	aM = 1 - aL
	aN = aK<<2 + j
	cE = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	ab = cE
	ac = aN + 4
	aO = aK + -1
X:
	if 4 <= uint32(ab) {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	N = cF | ab<<30
	aP = aO + -1
	if 0 < aP {
		ab = N
		ac = ac + -4
		aO = aP
		goto X
	}
	if N < 0 {
		goto Y
	}
	O = N * aM
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aM
	O = -1
	goto i
Y:
	if uint32(aL) < 2 {
		goto k
	}
	aQ = -2147483648
	if N == aQ {
		O = aQ
		goto i
	}
	goto k
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aV == 0 {
		o = ae
		goto h
	}
	Q = aV
	R = ae
	goto o
f:
	a2 = p
	goto R
Q:
	aZ = -1
	if aY != 0 {
		p = aZ
		goto f
	}
	x = Fn3052(m, l1)
	a = m.M
	if x == 0 {
		p = aZ
		goto f
	}
	af = Fn1320(m, x, l2, 1)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		p = af
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		p = af
		goto f
	}
	Fn2144(m, x)
	a = m.M
	p = af
	goto f
n:
	ai = 0
	y = a7
	z = ai
	A = ai
	B = -1
	C = ai
Z:
	a8 = 12
	a9 = y + a8
	cI = *(*int32)(unsafe.Add(a, uint32(a9)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+a8)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	c = cK & -2
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(y+20)))
	if bb != -1 {
		E = bb
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a9)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	D = cN & -2
	aj = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cO = m.G0
	e = cO - 32
	m.G0 = e
	if -1 < aj {
		goto ac
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D+44)))
	ak = cP
t:
	m.G0 = e + 32
	E = ak
ab:
	if C == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if bh != C {
		goto g
	}
	if B == -1 {
		goto g
	}
	if E != B {
		goto g
	}
	if A == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if bi == A {
		goto ad
	}
g:
	if z < 4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + -3
	if z == 4 {
		goto af
	}
	bj = 17056041
ag:
	bk = b + 32
	cU = m.G0
	q = cU - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bk
	bl = q + 12
	Fn2994(m, bl)
	a = m.M
	cV = Fn3065(m, bl, bj, bk)
	a = m.M
	if -1 < cV {
		goto ah
	}
	Fn2998(m, q+12)
	a = m.M
	r = 0
ai:
	m.G0 = q + 48
	if r == 0 {
		goto u
	}
	if l2 != 0 {
		goto aj
	}
	cX = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cX, 16925952)
	a = m.M
	an = -1
v:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto w
	}
	Fn2144(m, r)
	a = m.M
w:
	if an < 0 {
		goto u
	}
ae:
	bx = *(*int32)(unsafe.Add(a, uint32(c+84)))
	by = *(*int32)(unsafe.Add(a, uint32(c+80)))
	ap = bx
	U = by
	bz = 1
	bA = bx
	bB = E
	bC = by
ak:
	if ap == 0 {
		goto b
	}
	if U == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	bD = b + 16
	cY = m.G0
	s = cY - 48
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bD
	bE = s + 12
	Fn2994(m, bE)
	a = m.M
	cZ = Fn3065(m, bE, 17056161, bD)
	a = m.M
	if -1 < cZ {
		goto al
	}
	Fn2998(m, s+12)
	a = m.M
	t = 0
am:
	m.G0 = s + 48
	if t == 0 {
		goto b
	}
	if l2 != 0 {
		goto an
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, c1, 16925952)
	a = m.M
	as = -1
x:
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto y
	}
	Fn2144(m, t)
	a = m.M
y:
	if as < 0 {
		goto b
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	c2 = Fn5139(m, l2, U, E, 4, b+44, b+40)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c2 != 0 {
		goto ao
	}
	if H != 0 {
		Y = bQ
		goto ap
	}
ao:
	at = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(c3+88)))
	if bR == at {
		bS = at
		goto aq
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = c4
aq:
	if bS == 0 {
		X = at
		goto z
	}
	bT = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[82]))
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(c6+88)))
	if bU == bT {
		bV = bT
		goto ar
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	bV = c7
ar:
	c8 = Fn4118(m, bV, c5)
	a = m.M
	if c8 != 0 {
		X = -1
		goto z
	}
	bW = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = c9 + 88
	W = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW
	if W == bW {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bZ
	if bZ != 0 {
		goto l
	}
	Fn2144(m, W)
	a = m.M
l:
	X = 0
z:
	if H == 0 {
		Z = X
		goto m
	}
	Y = X
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		Z = Y
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		Z = Y
		goto m
	}
	Fn2144(m, H)
	a = m.M
	Z = Y
m:
	if Z < 0 {
		goto b
	}
	da = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	au = I + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if b2&16 == da {
		goto as
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = db & -17
	Fn4219(m, I)
	a = m.M
as:
	if b2&8 == 0 {
		goto A
	}
	dc = Fn4282(m, I)
	a = m.M
	if 0 <= dc {
		goto A
	}
	av = -1
B:
	if av < 0 {
		goto b
	}
	J = bz
	b3 = bA
	b4 = bB
	b5 = bC
at:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto C
	}
	Fn2144(m, c)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if b8 != 0 {
		y = b8
		z = J
		A = b3
		B = b4
		C = b5
		goto Z
	}
	b9 = 0
	if J < 4 {
		d = b9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + -3
	if J == 4 {
		goto au
	}
	ca = 17056041
av:
	dh = m.G0
	u = dh - 48
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	cb = u + 12
	Fn2994(m, cb)
	a = m.M
	di = Fn3065(m, cb, ca, b)
	a = m.M
	if -1 < di {
		goto aw
	}
	Fn2998(m, u+12)
	a = m.M
	v = 0
ax:
	m.G0 = u + 48
	if v == 0 {
		goto ay
	}
	if l2 != 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dk, 16925952)
	a = m.M
	ay = -1
D:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto E
	}
	Fn2144(m, v)
	a = m.M
E:
	if -1 < ay {
		d = b9
		goto a
	}
ay:
	d = -1
	goto a
b:
	az = -1
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		d = az
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		d = az
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = az
	goto a
u:
	if c != 0 {
		goto b
	}
	d = -1
	goto a
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(D+112)))
	if bc == 0 {
		goto aA
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc+68)))
	if bd != 0 {
		cQ = Fn4506(m, D, bd, int32(uint32(aj)>>1))
		a = m.M
		ak = cQ
		goto t
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	cR = *(*int32)(unsafe.Add(a, uint32(D+44)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cR
	be = *(*int32)(unsafe.Add(a, uint32(D+92)))
	bf = be + 16
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bf
	bg = 8
	cS = *(*int32)(unsafe.Add(a, uint32(be+bg)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bf + cS
	cT = Fn927(m, aj, e+bg)
	a = m.M
	ak = cT
	goto t
ad:
	ao = z + 1
	if 3 < ao {
		J = ao
		b3 = A
		b4 = B
		b5 = C
		goto at
	}
	ap = bi
	U = bh
	bz = ao
	bA = A
	bB = B
	bC = C
	goto ak
af:
	bj = 17056084
	goto ag
ah:
	cW = Fn3011(m, q+12)
	a = m.M
	r = cW
	goto ai
aj:
	al = -1
	f = Fn2167(m, l2, 20302124)
	a = m.M
	if f == 0 {
		k = al
		goto c
	}
	F = Fn2152(m, r)
	a = m.M
	if F != 0 {
		goto aB
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		k = al
		goto c
	}
	bn = -1
	bo = bm + bn
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		k = bn
		goto c
	}
	Fn2144(m, f)
	a = m.M
	an = -1
	goto v
c:
	an = k
	goto v
aB:
	T = Fn862(m, f, F)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto F
	}
	Fn2144(m, F)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto G
	}
	Fn2144(m, f)
	a = m.M
G:
	if T == 0 {
		k = al
		goto c
	}
	am = 0
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		k = am
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		k = am
		goto c
	}
	Fn2144(m, T)
	a = m.M
	k = am
	goto c
al:
	c0 = Fn3011(m, s+12)
	a = m.M
	t = c0
	goto am
an:
	aq = -1
	g = Fn2167(m, l2, 20302124)
	a = m.M
	if g == 0 {
		l = aq
		goto d
	}
	G = Fn2152(m, t)
	a = m.M
	if G != 0 {
		goto aC
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		l = aq
		goto d
	}
	bG = -1
	bH = bF + bG
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		l = bG
		goto d
	}
	Fn2144(m, g)
	a = m.M
	as = -1
	goto x
d:
	as = l
	goto x
aC:
	V = Fn862(m, g, G)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto H
	}
	Fn2144(m, G)
	a = m.M
H:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto I
	}
	Fn2144(m, g)
	a = m.M
I:
	if V == 0 {
		l = aq
		goto d
	}
	ar = 0
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bM {
		l = ar
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bN
	if bN != 0 {
		l = ar
		goto d
	}
	Fn2144(m, V)
	a = m.M
	l = ar
	goto d
A:
	dd = *(*int32)(unsafe.Add(a, uint32(I+8)))
	de = Fn4829(m)
	a = m.M
	if de == 0 {
		goto J
	}
	df = Fn4809(m)
	a = m.M
	if dd != df {
		goto J
	}
	dg = Fn6924(m, I)
	a = m.M
	if !(0 <= dg) {
		av = -1
		goto B
	}
J:
	av = 0
	goto B
au:
	ca = 17056084
	goto av
aw:
	dj = Fn3011(m, u+12)
	a = m.M
	v = dj
	goto ax
az:
	aw = -1
	h = Fn2167(m, l2, 20302124)
	a = m.M
	if h == 0 {
		n = aw
		goto e
	}
	K = Fn2152(m, v)
	a = m.M
	if K != 0 {
		goto aD
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		n = aw
		goto e
	}
	cd = -1
	ce = cc + cd
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		n = cd
		goto e
	}
	Fn2144(m, h)
	a = m.M
	ay = -1
	goto D
e:
	ay = n
	goto D
aD:
	aa = Fn862(m, h, K)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto K
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		goto K
	}
	Fn2144(m, K)
	a = m.M
K:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto L
	}
	Fn2144(m, h)
	a = m.M
L:
	if aa == 0 {
		n = aw
		goto e
	}
	ax = 0
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		n = ax
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		n = ax
		goto e
	}
	Fn2144(m, aa)
	a = m.M
	n = ax
	goto e
}
func Fn5336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = Fn2358(m, 12)
	a = m.M
	if c != 0 {
		goto C
	}
	bQ = Fn4137(m)
	a = m.M
D:
	if c == 0 {
		F = U
		goto e
	}
	e = Fn2359(m, 1, 32)
	a = m.M
	if e != 0 {
		goto E
	}
	bR = Fn4137(m)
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
	Fn2361(m, V)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn2361(m, c)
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
	bT = Fn4059(m, e, l1, l4, d+48)
	a = m.M
	if W < bT {
		goto G
	}
	Fn2361(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if X == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bU == 0 {
		goto s
	}
	Fn2361(m, X)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn2361(m, c)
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
	bX = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, bX, 16908315)
	a = m.M
	q = bW
J:
	if q == 0 {
		goto a
	}
	j = Fn4044(m, l2)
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
	B = Fn4074(m, e, c, d+48)
	a = m.M
	Fn2361(m, e)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bC == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if cF == 0 {
		goto t
	}
	Fn2361(m, bC)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn2361(m, c)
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
	Fn2144(m, D)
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
	Fn2144(m, E)
	a = m.M
h:
	F = C
	goto e
H:
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto O
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Y = 0
	bY = Fn4063(m, e, c)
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
	r = Fn3726(m, j, q, q)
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
	Fn2144(m, j)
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
	Fn2144(m, r)
	a = m.M
	goto a
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = Fn4044(m, b2)
	a = m.M
	if f != 0 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ag != -5524 {
		goto R
	}
	Fn4127(m)
	a = m.M
	G = 0
S:
	ah = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if ah != 0 {
		goto T
	}
	b4 = Fn4118(m, 0, G)
	a = m.M
	ai = b4
U:
	if ai == 0 {
		goto b
	}
	aj = b + 88
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 16959225
	b8 = m.G0
	H = b8 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d
	k = Fn3064(m, 16928386, d)
	a = m.M
	if k == 0 {
		goto i
	}
	b9 = Fn4110(m, b)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ak != -5524 {
		goto V
	}
	Fn4127(m)
	a = m.M
W:
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	am = ca
X:
	Fn4107(m, b, am, k)
	a = m.M
	Fn4130(m, b, b9)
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
	Fn2144(m, k)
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
	Fn2144(m, s)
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
	Fn2144(m, t)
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
	Fn4127(m)
	a = m.M
	bh = 0
Z:
	bi = -1
	cw = Fn4121(m, b, bh)
	a = m.M
	if cw == 0 {
		Q = bi
		goto v
	}
	h = Fn4110(m, b)
	a = m.M
	if c == 0 {
		goto aa
	}
	cx = Fn4015(m, c, -9, h)
	a = m.M
	if cx < 0 {
		Q = bi
		goto v
	}
aa:
	y = Fn1101(m, h)
	a = m.M
	if y != 0 {
		goto ab
	}
	z = h
k:
	Fn4100(m, b, z)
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
	Fn2144(m, A)
	a = m.M
l:
	goto a
w:
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Fn860(m, cy, f, g, i)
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
	Fn2144(m, f)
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
	Fn2144(m, g)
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
	Fn2144(m, i)
	a = m.M
m:
	if o == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz == 1 {
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, cA, 16908315)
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
	Fn2144(m, o)
	a = m.M
	goto a
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aw != 0 {
		goto ae
	}
	g = 20309452
af:
	aR = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if aR != 0 {
		goto ag
	}
	i = 0
	goto w
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	G = b3
	goto S
T:
	b5 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	b6 = Fn4118(m, b5, G)
	a = m.M
	ai = b6
	goto U
V:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[75])))
	if al != 0 {
		am = al
		goto X
	}
	goto W
ae:
	ax = Fn4044(m, aw)
	a = m.M
	if ax != 0 {
		g = ax
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ay != -5524 {
		goto ah
	}
	Fn4127(m)
	a = m.M
	J = 0
ai:
	az = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if az != 0 {
		goto aj
	}
	cd = Fn4118(m, 0, J)
	a = m.M
	aA = cd
ak:
	if aA == 0 {
		goto c
	}
	aB = b + 88
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16838803
	aC = d + 32
	ch = m.G0
	K = ch - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aC
	l = Fn3064(m, 16928386, aC)
	a = m.M
	if l == 0 {
		goto n
	}
	ci = Fn4110(m, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aD != -5524 {
		goto al
	}
	Fn4127(m)
	a = m.M
am:
	cj = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = cj
an:
	Fn4107(m, b, aF, l)
	a = m.M
	Fn4130(m, b, ci)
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
	Fn2144(m, l)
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
	Fn2144(m, u)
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
	Fn2144(m, v)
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
	Fn2144(m, f)
	a = m.M
	goto b
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[75])))
	J = cc
	goto ai
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(az+4)))
	cf = Fn4118(m, ce, J)
	a = m.M
	aA = cf
	goto ak
al:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
	if aE != 0 {
		aF = aE
		goto an
	}
	goto am
ag:
	aS = Fn4044(m, aR)
	a = m.M
	if aS != 0 {
		i = aS
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aT != -5524 {
		goto ao
	}
	Fn4127(m)
	a = m.M
	N = 0
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if aU != 0 {
		goto aq
	}
	cm = Fn4118(m, 0, N)
	a = m.M
	aV = cm
ar:
	if aV == 0 {
		goto d
	}
	aW = b + 88
	cp = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16838701
	aX = 16
	aY = d + aX
	cq = m.G0
	O = cq - aX
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aY
	n = Fn3064(m, 16928386, aY)
	a = m.M
	if n == 0 {
		goto p
	}
	cr = Fn4110(m, b)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aZ != -5524 {
		goto as
	}
	Fn4127(m)
	a = m.M
at:
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	a1 = cs
au:
	Fn4107(m, b, a1, n)
	a = m.M
	Fn4130(m, b, cr)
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
	Fn2144(m, n)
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
	Fn2144(m, w)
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
	Fn2144(m, x)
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
	Fn2144(m, f)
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
	Fn2144(m, g)
	a = m.M
	goto b
ao:
	cl = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
	N = cl
	goto ap
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	co = Fn4118(m, cn, N)
	a = m.M
	aV = co
	goto ar
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[75])))
	if a0 != 0 {
		a1 = a0
		goto au
	}
	goto at
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[75])))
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
	Fn2144(m, h)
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
	R = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv))) = R
	if R != 0 {
		bx = R
		goto A
	}
	by = 16808586
av:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[74]))
	cE = Fn4125(m)
	a = m.M
	Fn4116(m, cD, by)
	a = m.M
	bz = Fn4125(m)
	a = m.M
	Fn1102(m, bz, cE)
	a = m.M
	Fn4105(m, bz)
	a = m.M
	if c == cC {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = -7
B:
	goto ad
A:
	cB = Fn1870(m, bx, 16897622, o)
	a = m.M
	if -1 < cB {
		goto B
	}
	by = 16800189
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
	cI = Fn1869(m, bF, 16897622, p+12)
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
func Fn5732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a1, b, w, O, P, D, d, j, k, Q, a2, R, E, a3, a4, a5 int32
	var a6, a7, S, T, U, g, F, a8, n, G, a9, ba, bb, V, W, y int32
	var q, bc, X, Y, bd, Z, be, aa, ab, bf, ac, ad, ae, bg, bh, e int32
	var af, ag, ah, ai, bi, bj, bk, bl, bm, bn, aj, ak, al, am, an, ao int32
	var bo, bp, ap, bq, br, bs, bt, bu, aq, bv, ar, bw, as, H, bx, o int32
	var I, by, bz, bA, at, au, z, r, bB, av, aw, bC, ax, bD, ay, az int32
	var bE, aA, aB, aC, bF, bG, l, aD, bH, bI, bJ, bK, bL, aE, bM, aF int32
	var bN, aG, h, s, f, bO, aH, bP, t, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, i, A, aI, aJ, x, J, aK, b1, b2, K, aL, aM int32
	var aN, b3, b4, b5, aO, B, aP, b6, b7, L, aQ, p, b8, N, aR, C int32
	var aS, aT, aU, aV, u, aW, aX, b9, v, aY, aZ, a0, c int32
	_, _, _, _, _, _, _, _, _, _ = bf, bg, bn, bu, bE, bF, bL, bU, bZ, b7
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	if l2 == 0 {
		goto j
	}
	if l3 != 2 {
		goto j
	}
	if l4 == 0 {
		D = l2
		goto r
	}
j:
	w = 0
	O = 2
	P = Fn4244(m, l2, l3, w, l4, 20441476, O, O, w, w, b+72)
	a = m.M
	if P == w {
		c = w
		goto a
	}
	D = P
r:
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	j = *(*int32)(unsafe.Add(a, uint32(D+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = 0
	Q = b + 64
	a2 = m.G0
	R = 16
	E = a2 - R
	m.G0 = E
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	a4 = Fn5018(m, a3, 16809205, 16984738, Q)
	a = m.M
	m.G0 = E + R
	if a4 < 0 {
		c = k
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if a5 <= 2 {
		goto s
	}
	h = j
	s = d
e:
	f = Fn4396(m, s)
	a = m.M
	if f == 0 {
		c = k
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if bO < 4 {
		goto t
	}
	aH = 20303380
	bP = m.G0
	t = bP - 32
	m.G0 = t
	bQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+87))))
	if bR&16 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = Fn4103(m, bT, 16974082, t)
	a = m.M
	i = bS
k:
	m.G0 = t + 32
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if i != 0 {
		goto v
	}
	if 1073741823 < A {
		c = k
		goto a
	}
	aI = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI == 0 {
		a0 = k
		goto l
	}
	c = k
a:
	m.G0 = b + 80
	return c
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	if a6 == 0 {
		h = j
		s = d
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	S = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
w:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
x:
	g = Fn2574(m, d, j)
	a = m.M
	if g == 0 {
		c = k
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(S+28)))
	a8 = m.G0
	n = a8 - 16
	m.G0 = n
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if G == 20193232 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if a9&536870912 != 0 {
		goto h
	}
	ba = Fn2627(m, G, 20193232)
	a = m.M
	if ba != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	e = 0
c:
	m.G0 = n + 16
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	if e == 0 {
		goto y
	}
	ah = 4
	ai = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if bi&ah == 0 {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bj == 2 {
		goto A
	}
z:
	bk = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[74]))
	bn = Fn4103(m, bm, 16849554, b+32)
	a = m.M
	c = bl
	goto a
h:
	bb = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bb != 20225472 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if V != -1 {
		ae = V
		goto n
	}
B:
	W = Fn2165(m, g)
	a = m.M
	if W != -1 {
		ae = W
		goto n
	}
	y = 0
	q = Fn4125(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(q+4)))
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	if bc == X {
		goto C
	}
	Fn4105(m, q)
	a = m.M
	e = y
	goto c
n:
	bg = Fn1781(m, F, g, ae, n+12)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = bh
	goto c
C:
	Y = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if Y != 20193232 {
		goto D
	}
	aa = 17036955
	ab = X
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	bf = Fn4103(m, ab, aa, n)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		e = y
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		e = y
		goto c
	}
	Fn2144(m, q)
	a = m.M
	e = y
	goto c
D:
	bd = Fn2627(m, Y, 20193232)
	a = m.M
	if bd != 0 {
		goto F
	}
	Z = 17036996
G:
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = Z
	ab = be
	goto E
F:
	Z = 17036955
	goto G
y:
	aq = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(bv+88)))
	if ar == aq {
		as = aq
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = bw
H:
	if as != 0 {
		c = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(S+32)))
	bx = m.G0
	o = bx - 16
	m.G0 = o
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if I == 20193232 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if by&536870912 != 0 {
		goto i
	}
	bz = Fn2627(m, I, 20193232)
	a = m.M
	if bz != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	l = 0
d:
	m.G0 = o + 16
	if l == 0 {
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if bH&16 != 0 {
		h = j
		s = l
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[74]))
	bL = Fn4103(m, bK, 16849305, b+16)
	a = m.M
	c = bJ
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak)))
	am = 16
	an = *(*int32)(unsafe.Add(a, uint32(e+am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+ak)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if bo&am == 0 {
		goto J
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if bp&16 != 0 {
		h = aj
		s = an
		goto e
	}
J:
	ap = 12
	bq = *(*int32)(unsafe.Add(a, uint32(al+ap)))
	br = *(*int32)(unsafe.Add(a, uint32(ao+ap)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[74]))
	bu = Fn4103(m, bt, 17027055, b+48)
	a = m.M
	c = bs
	goto a
I:
	aE = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if aF == aE {
		aG = aE
		goto K
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aG = bN
K:
	if aG != 0 {
		c = k
		goto a
	}
	h = j
	s = d
	goto e
i:
	bA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bA != 20225472 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at != -1 {
		aC = at
		goto o
	}
L:
	au = Fn2165(m, d)
	a = m.M
	if au != -1 {
		aC = au
		goto o
	}
	z = 0
	r = Fn4125(m)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(r+4)))
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	if bB == av {
		goto M
	}
	Fn4105(m, r)
	a = m.M
	l = z
	goto d
o:
	bF = Fn1781(m, H, d, aC, o+12)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	l = bG
	goto d
M:
	aw = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if aw != 20193232 {
		goto N
	}
	ay = 17036955
	az = av
O:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	bE = Fn4103(m, az, ay, o)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		l = z
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		l = z
		goto d
	}
	Fn2144(m, r)
	a = m.M
	l = z
	goto d
N:
	bC = Fn2627(m, aw, 20193232)
	a = m.M
	if bC != 0 {
		goto P
	}
	ax = 17036996
Q:
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = ax
	az = bD
	goto O
P:
	ax = 17036955
	goto Q
l:
	Fn2144(m, f)
	a = m.M
	c = a0
	goto a
f:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		c = v
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		c = v
		goto a
	}
	a0 = v
	goto l
t:
	b9 = Fn2167(m, f, h)
	a = m.M
	v = b9
	goto f
u:
	bV = *(*int32)(unsafe.Add(a, _consts[83]))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if bW&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+16)) = aH
		bX = 0
		bY = *(*int32)(unsafe.Add(a, _consts[5]))
		bZ = Fn4103(m, bY, 16974082, t+16)
		a = m.M
		i = bX
		goto k
	}
	b0 = Fn3190(m, h, aH, -1)
	a = m.M
	i = b0
	goto k
v:
	if 1073741823 < A {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aJ < 1 {
		u = f
		goto g
	}
	x = f
	J = 0
	aK = aJ
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+J)))
	K = Fn2167(m, x, b2)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto p
	}
	Fn2144(m, x)
	a = m.M
p:
	if K == 0 {
		goto T
	}
	aN = aK + -1
	if aN == 0 {
		u = K
		goto g
	}
	x = K
	J = J + 4
	aK = aN
	goto S
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		v = u
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		v = u
		goto f
	}
	Fn2144(m, i)
	a = m.M
	v = u
	goto f
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if b3 < 2 {
		u = 0
		goto g
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = b5 + 88
	B = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b4
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	aP = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[84]))
	b7 = Fn4103(m, b6, 16982975, b)
	a = m.M
	if B == aP {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = L + 88
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if p != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
q:
	u = aP
	goto g
b:
	goto q
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b8 == 0 {
		goto V
	}
	N = L + 88
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = aR
	Fn1104(m, p, B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	if C == aR {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto b
	}
	Fn2144(m, C)
	a = m.M
	goto q
V:
	*(*int32)(unsafe.Add(a, uint32(L+88))) = B
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
}
func Fn6487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var W, X, Y, j, k, aJ, aK, aL, b, aM, Z, aN, d, l, aa, B int32
	var ab, aO, ac, ad, ae, C, f, D, o, af, p, q, ag, r, ah, aP int32
	var aQ, ai, aj, E, aR, aS, ak, s, F, G, g, t, al, u, v, am int32
	var w, an, aT, ao, aU, ap, H, h, I, x, aq, y, z, ar, A, as int32
	var aV, aW, at, au, av, J, aw, aX, ax, ay, aY, aZ, az, a0, a1, K int32
	var n, a2, L, aA, N, aB, a3, O, aC, e, i, aD, aE, aF, aG, a4 int32
	var a5, a6, a7, a8, P, Q, R, a9, aH, ba, bb, bc, aI, S, T, U int32
	var bd, V, be, c int32
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= W {
		goto k
	}
	X = l2 + -1
	Y = l1 + 4
	j = l7
	k = W
u:
	switch X {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3+k<<2)))
	b = aL
l:
	if 127 < uint32(b) {
		goto x
	}
	if 1 <= j {
		goto y
	}
	return -1
a:
	return c
k:
	c = 0
	goto a
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l3+k<<1))))
	b = aK
	goto l
v:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+k))))
	b = aJ
	goto l
e:
	bd = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = bd + T
	*(*int32)(unsafe.Add(a, uint32(l4))) = V
	be = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = be + S
	if V < l5 {
		j = j + U
		k = V
		goto u
	}
	goto k
x:
	if 65535 < uint32(b) {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aN != 2000 {
		goto m
	}
	d = 1
	if 23642 < b {
		goto A
	}
	if 21533 < b {
		goto B
	}
	if b == 20465 {
		c = d
		goto a
	}
	if b != 21085 {
		goto c
	}
	c = d
	goto a
y:
	aM = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(b)
	Z = 1
	S = Z
	T = Z
	U = -1
	goto e
n:
	S = 2
	T = aI
	U = -2
	goto e
f:
	if 2 <= j {
		goto C
	}
	return -1
o:
	if 3 <= j {
		goto D
	}
	return -1
b:
	aD = int32(uint32(e&65280) >> 8)
	if -1 < base.I32_extend16_s(e) {
		P = e
		Q = i
		R = aD
		goto f
	}
	aE = e
	aF = i
	aG = aD
	goto o
z:
	n = 1
	if b&-65536 != 131072 {
		c = n
		goto a
	}
	if b != 134047 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a2 == 2000 {
		c = n
		goto a
	}
E:
	L = int32(uint32(b)>>5) & 2040
	aA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85])))
	if aA == 0 {
		c = n
		goto a
	}
	N = b & 255
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[86]))))
	if uint32(N) < uint32(aB) {
		c = n
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[87]))))
	if uint32(a3) < uint32(N) {
		c = n
		goto a
	}
	O = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aA+(N-aB)<<(uint(O)%32)))))
	if aC == 65535 {
		c = O
		goto a
	}
	e = aC
	i = O
	goto b
m:
	l = int32(uint32(b)>>8) << 3
	aa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	if aa == 0 {
		goto d
	}
	B = b & 255
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[89]))))
	if uint32(B) < uint32(ab) {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[90]))))
	if uint32(aO) < uint32(B) {
		goto d
	}
	ac = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(aa+(B-ab)<<(uint(ac)%32)))))
	switch ad + -65534 {
	case 0:
		goto F
	case 1:
		goto d
	default:
		e = ad
		i = ac
		goto b
	}
c:
	if b != 39709 {
		goto m
	}
	aE = 59
	aF = 1
	aG = 253
	goto o
A:
	if 30245 < b {
		goto G
	}
	if b == 23643 {
		c = d
		goto a
	}
	if b != 24183 {
		goto c
	}
	c = d
	goto a
B:
	if b == 21534 {
		c = d
		goto a
	}
	if b == 22099 {
		c = d
		goto a
	}
	if b != 23032 {
		goto c
	}
	c = d
	goto a
G:
	if b == 30246 {
		c = d
		goto a
	}
	if b == 32363 {
		c = d
		goto a
	}
	if b == 39708 {
		c = d
		goto a
	}
	goto c
d:
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	if av == 0 {
		goto g
	}
	J = b & 255
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[92]))))
	if uint32(J) < uint32(aw) {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[93]))))
	if uint32(aX) < uint32(J) {
		goto g
	}
	ax = 1
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(av+(J-aw)<<(uint(ax)%32)))))
	if ay != 65535 {
		e = ay
		i = ax
		goto b
	}
g:
	if 62 < uint32(b+-65377) {
		goto H
	}
	if 2 <= j {
		goto I
	}
	return -1
F:
	if 1 < l5-k {
		goto J
	}
	if l8&1 != 0 {
		goto K
	}
	return -2
J:
	E = k + 1
	switch X {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+E<<2)))
	if 65535 < uint32(ak) {
		goto p
	}
	s = ak
q:
	F = s + b<<16
	G = 0
	g = 23
	t = 46
N:
	al = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[94])))
	if uint32(al) <= uint32(F) {
		goto O
	}
	if base.B2i32(t == g) == 0 {
		u = G
		v = g
		goto r
	}
	w = t
h:
	an = w << 3
	aT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	if F != aT {
		goto p
	}
	if s != 0 {
		goto P
	}
	ao = 1
Q:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[95]))))
	e = aU
	i = ao
	goto b
K:
	ae = 1
	C = b<<16 | 0
	f = 23
	D = 0
	o = 46
R:
	af = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[94])))
	if uint32(af) <= uint32(C) {
		goto S
	}
	if base.B2i32(o == f) == 0 {
		p = f
		q = D
		goto s
	}
	r = o
i:
	ah = r << 3
	aP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[94])))
	if C != aP {
		ai = 65533
		goto T
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+uint32(_consts[95]))))
	ai = aQ
T:
	aj = ai & 65535
	if aj != 65533 {
		e = aj
		i = ae
		goto b
	}
	c = ae
	goto a
U:
	r = ag
	goto i
s:
	ag = (p + q) >> 1
	if q != p {
		f = ag
		D = q
		o = p
		goto R
	}
	goto U
S:
	if uint32(C) <= uint32(af) {
		r = f
		goto i
	}
	if D == f {
		r = f
		goto i
	}
	p = o
	q = f
	goto s
p:
	ap = 1
	H = b&65535<<16 | 0
	h = 23
	I = 0
	x = 46
V:
	aq = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[94])))
	if uint32(aq) <= uint32(H) {
		goto W
	}
	if base.B2i32(x == h) == 0 {
		y = h
		z = I
		goto t
	}
	A = x
j:
	as = A << 3
	aV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	if H != aV {
		at = 65533
		goto X
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(as)+uint32(_consts[95]))))
	at = aW
X:
	au = at & 65535
	if au != 65533 {
		e = au
		i = ap
		goto b
	}
	c = ap
	goto a
M:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l3+E<<1))))
	s = aS
	goto q
L:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3+E))))
	s = aR
	goto q
Y:
	w = am
	goto h
r:
	am = (v + u) >> 1
	if u != v {
		G = u
		g = am
		t = v
		goto N
	}
	goto Y
O:
	if G == g {
		w = g
		goto h
	}
	if uint32(F) <= uint32(al) {
		w = g
		goto h
	}
	u = g
	v = t
	goto r
P:
	ao = 2
	goto Q
Z:
	A = ar
	goto j
t:
	ar = (y + z) >> 1
	if z != y {
		h = ar
		I = z
		x = y
		goto V
	}
	goto Z
W:
	if uint32(H) <= uint32(aq) {
		A = h
		goto j
	}
	if I == h {
		A = h
		goto j
	}
	y = x
	z = h
	goto t
H:
	K = 1
	if b != 65340 {
		goto aa
	}
	P = 64
	Q = K
	R = 33
	goto f
I:
	aY = *(*int32)(unsafe.Add(a, uint32(l6)))
	aZ = 142
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	az = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a1 = b + 64
	*(*uint8)(unsafe.Add(a, uint32(a0+az))) = uint8(a1)
	aI = az
	goto n
aa:
	if b != 65374 {
		c = K
		goto a
	}
	P = 50
	Q = K
	R = 34
	goto f
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a5 = 143
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(a6+1))) = uint8(aG)
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a8 = aE | 128
	*(*uint8)(unsafe.Add(a, uint32(a7+2))) = uint8(a8)
	S = 3
	T = aF
	U = -3
	goto e
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	aH = 128
	ba = R | aH
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l6)))
	bc = P | aH
	*(*uint8)(unsafe.Add(a, uint32(bb+1))) = uint8(bc)
	aI = Q
	goto n
}
func Fn6615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bw = Fn4245(m, 16892875, l2, E, 1)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, bJ, 16886342)
	a = m.M
	c = bI
a:
	m.G0 = b + 48
	return c
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -1
	if F == 20198636 {
		goto A
	}
	bx = Fn4873(m, b+24, F, 3, 1000000)
	a = m.M
	if -1 < bx {
		goto C
	}
	G = 0
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if ap == G {
		aq = G
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bA
D:
	bB = Fn4118(m, aq, by)
	a = m.M
	if bB == 0 {
		c = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = Fn4103(m, bD, 16975949, b)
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
	bG = Fn12324(m, 20130272, l)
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
	at = Fn2364(m, as, I<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = at
	if at != 0 {
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, uint32(J))) = as
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = Fn1132(m, bM)
	a = m.M
	c = 0
	goto a
l:
	ax = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, K)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = ay
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	L = Fn12438(m, b4, b5, q, ay)
	a = m.M
	if K != 0 {
		goto K
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	av = l0 + 8
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	bP = Fn1785(m, bO, b+44, b+40, b+36, au)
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
	bS = Fn1653(m, bQ, s+12)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bT == 0 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, bU, 16900847)
	a = m.M
N:
	m.G0 = s + 16
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(bV+r+-4))) = bS
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bX = m.G0
	t = bX - 16
	m.G0 = t
	bY = Fn1653(m, bW, t+12)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bZ == 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, b0, 16900847)
	a = m.M
O:
	m.G0 = t + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*uint16)(unsafe.Add(a, uint32(b1+r))) = uint16(bY)
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	b3 = Fn1785(m, b2, b+44, b+40, b+36, 0)
	a = m.M
	if b3 != 0 {
		r = r + 8
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	goto l
P:
	b6 = *(*int32)(unsafe.Add(a, _consts[81]))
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
	Fn4219(m, n)
	a = m.M
R:
	if az&8 == 0 {
		goto m
	}
	b9 = Fn4282(m, n)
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
	cf = Fn12324(m, 20130272, o)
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
	Fn4764(m, Q)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = aA
	cg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = Fn12438(m, cg, ch, q, aA)
	a = m.M
	if Q != 0 {
		goto Y
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn4781(m, K)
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
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
	if z == cD {
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96]))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97]))) = cF + -1
	Fn2197(m, z)
	a = m.M
	i = z
ad:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	base.MemoryFill(m, i+16, int32(0), int32(8))
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	a8 = Fn1648(m, cJ)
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
	Fn2144(m, g)
	a = m.M
	c = ag
	goto a
X:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = Y
	aP = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if x == aP {
		goto ag
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))) = cy + -1
	Fn2197(m, x)
	a = m.M
	h = x
ah:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn4147(m, 16960581, 265)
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
	cq = *(*int32)(unsafe.Add(a, _consts[79]))
	cr = Fn4139(m, cq, U, U)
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
	cb = Fn4829(m)
	a = m.M
	if cb == 0 {
		goto s
	}
	cc = Fn4809(m)
	a = m.M
	if ca != cc {
		goto s
	}
	cd = Fn6924(m, n)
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
	ci = *(*int32)(unsafe.Add(a, _consts[81]))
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
	Fn4219(m, p)
	a = m.M
am:
	if aB&8 == 0 {
		goto t
	}
	cl = Fn4282(m, p)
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
	Fn4781(m, Q)
	a = m.M
	goto al
t:
	cm = *(*int32)(unsafe.Add(a, uint32(p+8)))
	cn = Fn4829(m)
	a = m.M
	if cn == 0 {
		goto v
	}
	co = Fn4809(m)
	a = m.M
	if cm != co {
		goto v
	}
	cp = Fn6924(m, p)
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
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if v == aD {
		goto an
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7]))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = ct + -1
	Fn2197(m, v)
	a = m.M
	d = v
ao:
	if f != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
aq:
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aE = Fn4220(m, 20187664)
	a = m.M
	if aE == 0 {
		aI = aD
		goto w
	}
	d = aE
	goto ao
ap:
	aF = Fn2363(m, f, 4)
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
	Fn2144(m, d)
	a = m.M
x:
	cu = Fn4137(m)
	a = m.M
	aI = cu
	goto w
ar:
	aX = aP
	goto ai
ag:
	aQ = Fn4220(m, 20187664)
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
	a1 = Fn4222(m, 20216096, 2)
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
	Fn2144(m, e)
	a = m.M
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a8
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK+ae+-2))))
	bb = Fn1648(m, cL)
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
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aJ = Fn4244(m, l2, l3, x, l4, 20466060, aI, aI, x, x, al+12)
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
	ci = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, ci, 17016601)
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
	z = b<<4 + 20252432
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
	cj = Fn2162(m, l, am, 2)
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
	Fn2144(m, l)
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
	Fn2144(m, N)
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
	Fn2144(m, P)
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
	Fn4147(m, 16960581, 265)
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
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[98])))
	if R == ck {
		goto M
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[98]))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99]))) = cm + -1
	Fn2197(m, R)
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
	p = Fn2372(m, 20)
	a = m.M
	if p != 0 {
		goto O
	}
	co = Fn4137(m)
	a = m.M
	z = 0
	goto c
M:
	y = Fn2372(m, 16)
	a = m.M
	if y == 0 {
		cn = Fn4137(m)
		a = m.M
		z = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20189268
	aV = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < aV {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = aV + 1
P:
	Fn2197(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 1
	S = y
	goto N
O:
	aY = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	aZ = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < aZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = aZ + 1
Q:
	Fn2197(m, p)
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
	cw = Fn2162(m, cv, am, 2)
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
	Fn2144(m, r)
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
	F = b<<4 + 20252432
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
	Fn2144(m, o)
	a = m.M
r:
	if 1029 < uint32(b+5) {
		goto V
	}
	B = b<<4 + 20252432
e:
	e = B
	goto a
V:
	if 2147483646 < uint32(b+1073741823) {
		goto W
	}
	cp = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[98])))
	if U == cp {
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[98]))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99]))) = cr + -1
	Fn2197(m, U)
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
	q = Fn2372(m, 20)
	a = m.M
	if q != 0 {
		goto Z
	}
	ct = Fn4137(m)
	a = m.M
	B = 0
	goto e
X:
	A = Fn2372(m, 16)
	a = m.M
	if A == 0 {
		cs = Fn4137(m)
		a = m.M
		B = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20189268
	a3 = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < a3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = a3 + 1
aa:
	Fn2197(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+8))) = 1
	V = A
	goto Y
Z:
	a6 = b >> 31
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20189268
	a7 = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < a7 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = a7 + 1
ab:
	Fn2197(m, q)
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
	Fn2144(m, W)
	a = m.M
l:
	n = b + 1
	if 1029 < uint32(b+6) {
		goto ad
	}
	D = n<<4 + 20252432
f:
	e = D
	goto a
ad:
	if 2147483646 < uint32(b+1073741824) {
		goto ae
	}
	cx = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	if Y == cx {
		goto af
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[98]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99]))) = cz + -1
	Fn2197(m, Y)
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
	s = Fn2372(m, 20)
	a = m.M
	if s != 0 {
		goto ah
	}
	cB = Fn4137(m)
	a = m.M
	D = 0
	goto f
af:
	C = Fn2372(m, 16)
	a = m.M
	if C == 0 {
		cA = Fn4137(m)
		a = m.M
		D = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 20189268
	bf = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < bf {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bf + 1
ai:
	Fn2197(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = 1
	Z = C
	goto ag
ah:
	bi = n >> 31
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20189268
	bj = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < bj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bj + 1
aj:
	Fn2197(m, s)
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
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98])))
	if ab == cC {
		goto am
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98]))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99]))) = cE + -1
	Fn2197(m, ab)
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
	t = Fn2372(m, 20)
	a = m.M
	if t != 0 {
		goto ao
	}
	cG = Fn4137(m)
	a = m.M
	F = 0
	goto d
am:
	E = Fn2372(m, 16)
	a = m.M
	if E == 0 {
		cF = Fn4137(m)
		a = m.M
		F = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 20189268
	bl = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < bl {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bl + 1
ap:
	Fn2197(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 1
	ac = E
	goto an
ao:
	bo = b >> 31
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20189268
	bp = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < bp {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bp + 1
aq:
	Fn2197(m, t)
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
	bK = Fn2162(m, cN, am, 2)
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
	Fn2144(m, c)
	a = m.M
t:
	j = h + b
	if 1029 < uint32(j+5) {
		goto ax
	}
	H = j<<4 + 20252432
h:
	e = H
	goto a
J:
	br = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	if ae == br {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7]))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8]))) = cI + -1
	Fn2197(m, ae)
	a = m.M
	g = ae
az:
	if h != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
aB:
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bs = Fn4220(m, 20187664)
	a = m.M
	if bs == 0 {
		bw = br
		goto u
	}
	g = bs
	goto az
aA:
	bt = Fn2363(m, h, 4)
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
	Fn2144(m, g)
	a = m.M
v:
	cJ = Fn4137(m)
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
	Fn2144(m, c)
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
	Fn4147(m, 16960581, 1095)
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
	Fn2144(m, c)
	a = m.M
x:
	k = v + b - aB
	if 1029 < uint32(k+5) {
		goto aH
	}
	L = k<<4 + 20252432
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
	Fn2144(m, d)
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
	Fn2144(m, f)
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
	Fn4147(m, 16960581, 569)
	a = m.M
	ay = -1
	goto A
aJ:
	cT = Fn1566(m, c, f)
	a = m.M
	ay = cT
	goto A
ax:
	if 2147483646 < uint32(j+1073741823) {
		goto aK
	}
	cU = 0
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[98])))
	if ag == cU {
		goto aL
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[98]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[99]))) = cW + -1
	Fn2197(m, ag)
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
	u = Fn2372(m, 20)
	a = m.M
	if u != 0 {
		goto aN
	}
	cY = Fn4137(m)
	a = m.M
	H = 0
	goto h
aL:
	G = Fn2372(m, 16)
	a = m.M
	if G == 0 {
		cX = Fn4137(m)
		a = m.M
		H = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20189268
	bW = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < bW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bW + 1
aO:
	Fn2197(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 1
	ah = G
	goto aM
aN:
	bZ = j >> 31
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	b0 = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < b0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = b0 + 1
aP:
	Fn2197(m, u)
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
	I = Fn1569(m, d, 0, c3)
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
	c4 = Fn1574(m, d, aC, v, 0)
	a = m.M
	J = c4
	goto i
aS:
	aD = Fn1574(m, d, aC, v, I)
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
	Fn2144(m, I)
	a = m.M
	J = aD
	goto i
aT:
	c5 = Fn1574(m, d, aC, v, c)
	a = m.M
	aE = c5
	goto m
aH:
	if 2147483646 < uint32(k+1073741823) {
		goto aU
	}
	c6 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[98])))
	if aj == c6 {
		goto aV
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[98]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99]))) = c8 + -1
	Fn2197(m, aj)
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
	w = Fn2372(m, 20)
	a = m.M
	if w != 0 {
		goto aX
	}
	da = Fn4137(m)
	a = m.M
	L = 0
	goto j
aV:
	K = Fn2372(m, 16)
	a = m.M
	if K == 0 {
		c9 = Fn4137(m)
		a = m.M
		L = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 20189268
	b7 = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < b7 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = b7 + 1
aY:
	Fn2197(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K+8))) = 1
	ak = K
	goto aW
aX:
	ca = k >> 31
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20189268
	cb = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < cb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = cb + 1
aZ:
	Fn2197(m, w)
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
func Fn6821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	bM = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	aD = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	bT = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[116]))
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
	J = Fn4244(m, l1, l2, l, l3, 20469656, I, I, l, l, b+208)
	a = m.M
	if J == l {
		d = l
		goto a
	}
	g = J
r:
	B = 0
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = Fn6812(m, aE, b+144)
	a = m.M
	if aF == B {
		d = B
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aH = Fn6812(m, aG, b+80)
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
	if h != 20198636 {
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
	if i != 20198636 {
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
	bf = Fn2163(m, be)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16895832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17053073
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16946568
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[117]))
	bk = Fn4103(m, bj, 16891180, b)
	a = m.M
	d = bi
a:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2365(m, bK)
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
	Fn2144(m, x)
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
	Fn2144(m, y)
	a = m.M
g:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn2365(m, bL)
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
	Fn2144(m, z)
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
	Fn2144(m, A)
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
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = *(*int32)(unsafe.Add(a, uint32(h+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	Q = Fn12692(m, P, 46)
	a = m.M
	if Q != 0 {
		goto D
	}
	R = P
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aN = Fn4103(m, aL, 16850624, b+64)
	a = m.M
	d = aK
	goto a
C:
	aO = m.G0
	s = aO - 16
	m.G0 = s
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 20150792 {
		goto F
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[118]))
	aS = Fn3418(m, aR, 16860708, 1)
	a = m.M
	if aS != 0 {
		o = aQ
		goto c
	}
F:
	n = Fn507(m, h)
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
	aT = Fn1653(m, n, s+12)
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
	Fn2144(m, n)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if !(U < 1) {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[64]))
		Fn4116(m, aV, 16890969)
		a = m.M
		o = aU
		goto c
	}
	if !(-1 < U) {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[64]))
		Fn4116(m, aX, 16891150)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	aa = Fn12692(m, Z, 46)
	a = m.M
	if aa != 0 {
		goto K
	}
	ab = Z
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	a3 = Fn4103(m, a1, 16850624, b+48)
	a = m.M
	d = a0
	goto a
J:
	a4 = m.G0
	t = a4 - 16
	m.G0 = t
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 20150792 {
		goto M
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[118]))
	a8 = Fn3418(m, a7, 16860708, 1)
	a = m.M
	if a8 != 0 {
		q = a6
		goto d
	}
M:
	p = Fn507(m, i)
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
	a9 = Fn1653(m, p, t+12)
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
	Fn2144(m, p)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if !(ae < 1) {
		ba = 0
		bb = *(*int32)(unsafe.Add(a, _consts[64]))
		Fn4116(m, bb, 16890969)
		a = m.M
		q = ba
		goto d
	}
	if !(-1 < ae) {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[64]))
		Fn4116(m, bd, 16891150)
		a = m.M
		q = bc
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+72))) = a9
	q = 1
	goto d
z:
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16895832
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17053073
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16837780
		bl = 0
		bm = *(*int32)(unsafe.Add(a, _consts[117]))
		bn = Fn4103(m, bm, 16891180, b+16)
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
	bt = Fn5018(m, bs, 16895829, 16897996, ag)
	a = m.M
	m.G0 = D + ah
	if bt < 0 {
		d = bq
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, E)
	a = m.M
	bu = m.G0
	w = bu - 16
	m.G0 = w
	ai = Fn12405(m, bp, w+8, 20539876, 20539880, 1)
	a = m.M
	if ai == -1 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, _consts[119]))
	bw = 20539868
	aj = Fn12405(m, bo, w+12, bw, 20539872, 1)
	a = m.M
	if aj == -1 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, _consts[120]))
	by = Fn12390(m, ai, bv, aj, bx, 0)
	a = m.M
	ak = by
O:
	m.G0 = w + 16
	if E != 0 {
		goto P
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[81])) = 44
	ak = -1
	goto O
Q:
	if ak != 0 {
		goto R
	}
	d = 20198636
	goto a
P:
	Fn4781(m, E)
	a = m.M
	goto Q
R:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[79]))
	bB = m.G0
	c = bB - 64
	m.G0 = c
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	if j == bz {
		goto S
	}
	if j != 27 {
		goto T
	}
	bD = Fn6923(m)
	a = m.M
	if bD != 0 {
		goto b
	}
T:
	bE = Fn5259(m, j)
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
	bG = Fn4647(m, 17037596, c+32)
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
	Fn2144(m, e)
	a = m.M
o:
	if f == 0 {
		goto b
	}
	k = Fn861(m, bA, f, 0)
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
	Fn2144(m, f)
	a = m.M
p:
	if k == 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Fn4107(m, bC, bJ, k)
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
	Fn2144(m, k)
	a = m.M
b:
	m.G0 = c + 64
	d = 0
	goto a
S:
	bF = Fn3052(m, 16864160)
	a = m.M
	e = bF
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bI = Fn4647(m, 17037604, c)
	a = m.M
	f = bI
	goto n
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	bH = Fn4647(m, 17037609, c+16)
	a = m.M
	f = bH
	goto n
}
func Fn7403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, bB, an, bC, bD, ao, bE, bF, r, S, ap, aq, s, ar, bG, bH int32
	var bI, T, bJ, F, t, bK, as, at, U, au, d, bL, G, H, bM, bN int32
	var u, bO, av, I, aw, ax, j, bP, ay, az, V, W, aA, v, aB, k int32
	var w, bQ, bR, bS, l, bT, bU, bV, bW, bX, bY, bZ, aC, aD, aE, b0 int32
	var b1, aF, aG, b2, aH, X, b3, Y, b4, b5, b6, Z, b7, b8, aI, b9 int32
	var aa, ca, n, cb, aJ, aK, ab, cc, aL, ac, cd, ce, x, ad, cf, aM int32
	var aN, aO, cg, c, aP, aQ, ch, ci, cj, f, g, y, aR, aS, ck, z int32
	var aT, aU, aV, aW, cl, aX, aY, cm, cn, co, aZ, a0, J, ae, cp, a1 int32
	var a2, e, o, a3, cq, cr, cs, a4, K, ct, A, B, cu, cv, cw, i int32
	var a5, a6, af, a7, a8, b, cx, L, N, cy, cz, C, cA, a9, O, ba int32
	var bb, p, cB, bc, bd, ag, ah, be, D, q, bf, ai, P, cC, bg, aj int32
	var bh, cD, bi, bj, bk, cE, cF, cG, bl, bm, bn, bo, bp, bq, ak, br int64
	var cH, cI, bs, al, cJ, bt, cK, bu, cL, bv, bw, cM, Q, E, R, am int64
	var h, bx, by, bz, cN int64
	_, _, _, _, _, _, _, _, _ = bO, bP, bX, b0, b7, co, cA, cB, cC
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < bA {
		goto v
	}
	bB = 0
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bC == bB {
		goto w
	}
	Fn4116(m, an, 16954067)
	a = m.M
	return 0
v:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bD == 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bE == 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	s = int32(uint32(bF) >> 31)
h:
	ar = 0
	if s < ar {
		aj = ar
		goto m
	}
	if s == 0 {
		goto z
	}
x:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bG == 0 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bh == -1 {
		goto i
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(bh-cD) == 0 {
		goto i
	}
	F = l0 + 20
A:
	bi = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bi != -1 {
		goto B
	}
	k = 0
	w = F
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	cG = Fn4870(m, 0)
	a = m.M
	bR = Fn4595(m, bQ, cG, 0)
	a = m.M
	if bR != 0 {
		goto C
	}
	bS = m.G0
	l = bS - 32
	m.G0 = l
	bT = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	bU = Fn5115(m)
	a = m.M
	if bT != bU {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[74]))
	bX = Fn4103(m, bW, 16983070, l)
	a = m.M
	X = bV
n:
	m.G0 = l + 32
	if X == 0 {
		aj = 0
		goto m
	}
C:
	b3 = m.G0
	Y = b3 - 16
	m.G0 = Y
	b4 = *(*int32)(unsafe.Add(a, _consts[121]))
	if b4 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if b5 != 0 {
		goto E
	}
	b6 = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(b6)
E:
	Z = 20244208
	b7 = Fn12477(m, Z)
	a = m.M
	b8 = Fn12478(m, Z, 20130272)
	a = m.M
	if b8 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = Z
o:
	aI = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aI
	m.G0 = Y + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aI
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b9 == 0 {
		goto k
	}
	aa = 0
	ca = m.G0
	n = ca - 16
	m.G0 = n
	cb = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if cb == aa {
		goto e
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if bl == -1 {
		goto e
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if bm == bl {
		goto e
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	bo = 0
	aJ = l0 + 64
	bp = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if bp < bo {
		goto F
	}
	bq = bp - bn
G:
	ak = bn - bm + bq
	if ak == 0 {
		goto p
	}
	br = 0
	cH = Fn7388(m, l0, br-ak, 1)
	a = m.M
	if br <= cH {
		goto H
	}
	c = 0
a:
	m.G0 = n + 16
	if c == 0 {
		q = aa
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if ch == 0 {
		goto I
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cK != -1 {
		goto J
	}
	bu = 0
	ci = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ci == 0 {
		Q = bu
		goto l
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if cL == -1 {
		Q = bu
		goto l
	}
J:
	bv = 0
	bw = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if bw < bv {
		Q = bv
		goto l
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	Q = cM - bw
l:
	cj = m.G0
	f = cj - 32
	m.G0 = f
	E = -1
	g = Fn1669(m, Q)
	a = m.M
	if g == 0 {
		h = E
		goto b
	}
	y = Fn1648(m, 1)
	a = m.M
	if y != 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		h = E
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		h = E
		goto b
	}
	Fn2144(m, g)
	a = m.M
	h = E
b:
	m.G0 = f + 32
	bx = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = bx
	if h == bx {
		q = aa
		goto d
	}
I:
	aZ = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = a0
	if a0 != 0 {
		goto k
	}
	Fn2144(m, 20198636)
	a = m.M
k:
	J = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	ae = l0 + 72
	*(*int64)(unsafe.Add(a, uint32(ae))) = -1
	cp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a1 = cp - k
	if a1 < 1 {
		b = k
		goto c
	}
	a2 = l0 + 48
	e = k
	o = a1
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if o <= a3 {
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = Fn7386(m, l0, cq+e, o)
	a = m.M
	i = cr
N:
	if i == 0 {
		b = e
		goto c
	}
	if i != -2 {
		goto O
	}
	if 0 < e {
		b = e
		goto c
	}
O:
	if -1 < i {
		goto P
	}
	if i != -2 {
		q = 0
		goto d
	}
	a5 = 20198636
	a6 = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < a6 {
		q = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = a6 + 1
	q = a5
d:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = bf
	ai = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cC = base.B2i32(P == 1)
	if P == 1 {
		goto Q
	}
	bg = P
R:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bg)
	if P == 1 {
		goto S
	}
	Fn4611(m, ai)
	a = m.M
S:
	aj = q
m:
	return aj
w:
	Fn4116(m, an, 16801249)
	a = m.M
	return 0
z:
	T = l0 + 20
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if bJ != 0 {
		F = T
		goto A
	}
	k = 0
	w = T
	goto j
y:
	r = Fn2167(m, ao, 20286236)
	a = m.M
	if r == 0 {
		return 0
	}
	S = Fn2163(m, r)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		s = S
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		s = S
		goto h
	}
	Fn2144(m, r)
	a = m.M
	s = S
	goto h
i:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bI, 16925740)
	a = m.M
	return bH
B:
	bj = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	bk = bi - bj
	t = base.I32_wrap_i64(bk)
	if !(1 <= t) {
		k = 0
		w = F
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	as = bK + base.I32_wrap_i64(bj)
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t < U {
		goto T
	}
	if U == 0 {
		goto U
	}
	base.MemoryCopy(m, at, as, U)
U:
	au = l0 + 56
	cE = *(*int64)(unsafe.Add(a, uint32(au)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(au))) = cE + base.I64_extend_i32_s(d)
	if 1029 < uint32(d+5) {
		goto V
	}
	v = d<<4 + 20252432
f:
	return v
T:
	if t == 0 {
		goto W
	}
	base.MemoryCopy(m, at, as, t)
W:
	aB = l0 + 56
	cF = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = cF + bk&2147483647
	k = t
	w = F
	goto j
V:
	if 2147483646 < uint32(d+1073741823) {
		goto X
	}
	bL = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
	if H == bL {
		goto Y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99]))) = bN + -1
	Fn2197(m, H)
	a = m.M
	I = H
Z:
	aw = d >> 31
	*(*int32)(unsafe.Add(a, uint32(I+12))) = d ^ aw - aw
	ax = 8
	*(*int32)(unsafe.Add(a, uint32(I+ax))) = int32(uint32(d)>>30)&2 | ax
	v = I
	goto f
X:
	j = Fn2372(m, 20)
	a = m.M
	if j != 0 {
		goto aa
	}
	bP = Fn4137(m)
	a = m.M
	v = 0
	goto f
Y:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		bO = Fn4137(m)
		a = m.M
		v = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	av = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = av + 1
ab:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	I = u
	goto Z
aa:
	ay = d >> 31
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	az = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = az + 1
ac:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = int32(uint32(d)>>30)&2 | 16
	V = j + 12
	W = d ^ ay - ay
ad:
	*(*int32)(unsafe.Add(a, uint32(V))) = W & 1073741823
	aA = int32(uint32(W) >> 30)
	if aA != 0 {
		V = V + 4
		W = aA
		goto ad
	}
	v = j
	goto f
D:
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = Fn4735(m, bY)
	a = m.M
	aC = Fn4272(m)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if bZ == 0 {
		aE = 1
		b0 = Fn5125(m, aD, aE)
		a = m.M
		Fn4273(m, aC)
		a = m.M
		X = aE
		goto n
	}
	b1 = Fn5123(m, aD, 1000000, 0)
	a = m.M
	Fn4273(m, aC)
	a = m.M
	aF = 1
	if b1 == aF {
		X = aF
		goto n
	}
	aG = Fn2154(m, l0)
	a = m.M
	if aG == 0 {
		aH = 16998440
		goto ae
	}
	b2 = Fn3115(m, aG)
	a = m.M
	aH = b2
ae:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aH
	Fn4738(m, 16782082, 16846685, l+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	c = 20198636
	goto a
p:
	ab = l0 + 80
af:
	bs = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	al = *(*int64)(unsafe.Add(a, uint32(ab)))
	if bs <= al {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aL = Fn7389(m, l0, cc+base.I32_wrap_i64(al), base.I32_wrap_i64(bs-al))
	a = m.M
	switch aL + 2 {
	case 0:
		goto ag
	case 1:
		c = 0
		goto a
	default:
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(ab)))
	bt = cJ + base.I64_extend_i32_u(aL)
	*(*int64)(unsafe.Add(a, uint32(aJ))) = bt
	*(*int64)(unsafe.Add(a, uint32(ab))) = bt
	aO = 0
	cg = Fn6923(m)
	a = m.M
	if aO <= cg {
		goto af
	}
	c = aO
	goto a
F:
	bq = bo
	goto G
H:
	aK = l0 + 64
	cI = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = cI - ak
	goto p
ag:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16904159
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ac
	cd = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	ce = *(*int32)(unsafe.Add(a, _consts[124]))
	x = Fn867(m, ce, 16876901, n)
	a = m.M
	if x == ac {
		c = ac
		goto a
	}
	ad = 0
	cf = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn4111(m, cf, x)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		c = ad
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		c = ad
		goto a
	}
	Fn2144(m, x)
	a = m.M
	c = ad
	goto a
K:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	z = Fn874(m, ck, 20298564, f+16)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto r
	}
	Fn2144(m, g)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto s
	}
	Fn2144(m, y)
	a = m.M
s:
	if z == 0 {
		h = E
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[12]))
	R = Fn7260(m, z, cl)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto t
	}
	Fn2144(m, z)
	a = m.M
t:
	am = -1
	if am < R {
		goto ah
	}
	cm = Fn4117(m)
	a = m.M
	if cm != 0 {
		h = am
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = R
	cn = *(*int32)(unsafe.Add(a, _consts[79]))
	co = Fn4103(m, cn, 16945270, f)
	a = m.M
	h = am
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = R
	h = R
	goto b
c:
	if 1029 < uint32(b+5) {
		goto ai
	}
	D = b<<4 + 20252432
g:
	q = D
	goto d
aj:
	b = a7
	goto c
u:
	a7 = af + e
	a8 = o - af
	if 0 < a8 {
		e = a7
		o = a8
		goto L
	}
	goto aj
M:
	if l2 == 0 {
		goto ak
	}
	if e != 0 {
		b = e
		goto c
	}
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if cs != 0 {
		goto al
	}
	K = 0
am:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	A = Fn7386(m, l0, ct+K, a3-K)
	a = m.M
	if A < 1 {
		i = A
		goto N
	}
	bz = base.I64_extend_i32_s(A + K)
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = bz
	*(*int64)(unsafe.Add(a, uint32(ae))) = bz
	if uint32(A) < uint32(o) {
		goto an
	}
	B = o
ao:
	if B == 0 {
		goto ap
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	base.MemoryCopy(m, cu+e, cv+cw, B)
ap:
	cN = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = cN + base.I64_extend_i32_u(B)
	af = B
	goto u
al:
	by = *(*int64)(unsafe.Add(a, uint32(ae)))
	if by == -1 {
		goto aq
	}
	a4 = base.I32_wrap_i64(by)
ar:
	K = a4
	goto am
aq:
	a4 = 0
	goto ar
an:
	B = A
	goto ao
P:
	if l2 == 0 {
		af = i
		goto u
	}
	b = i + e
	goto c
ai:
	if 2147483646 < uint32(b+1073741823) {
		goto as
	}
	cx = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	if N == cx {
		goto at
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99]))) = cz + -1
	Fn2197(m, N)
	a = m.M
	O = N
au:
	ba = b >> 31
	*(*int32)(unsafe.Add(a, uint32(O+12))) = b ^ ba - ba
	bb = 8
	*(*int32)(unsafe.Add(a, uint32(O+bb))) = int32(uint32(b)>>30)&2 | bb
	D = O
	goto g
as:
	p = Fn2372(m, 20)
	a = m.M
	if p != 0 {
		goto av
	}
	cB = Fn4137(m)
	a = m.M
	D = 0
	goto g
at:
	C = Fn2372(m, 16)
	a = m.M
	if C == 0 {
		cA = Fn4137(m)
		a = m.M
		D = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 20189268
	a9 = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < a9 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = a9 + 1
aw:
	Fn2197(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = 1
	O = C
	goto au
av:
	bc = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	bd = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bd + 1
ax:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = int32(uint32(b)>>30)&2 | 16
	ag = p + 12
	ah = b ^ bc - bc
ay:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah & 1073741823
	be = int32(uint32(ah) >> 30)
	if be != 0 {
		ag = ag + 4
		ah = be
		goto ay
	}
	D = p
	goto g
Q:
	bg = bf
	goto R
}
func Fn8032(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, co, al, am, f, cp, an, ao, g, cq, ap, aq, h, cr, ar int32
	var as, i, cs, at, au, j, ct, av, aw, k, cu, ax, ay, az, l, cv int32
	var aA, aB, aC, n, cw, aD, aE, aF, o, cx, aG, aH, p, cy, aI, aJ int32
	var q, cz, aK, aL, r, cA, aM, aN, s, cB, aO, aP, t, cC, aQ, aR int32
	var u, cD, aS, aT, v, cE, aU, aV, w, cF, aW, aX, x, cG, aY, aZ int32
	var y, cH, a0, a1, z, cI, a2, a3, A, cJ, a4, a5, B, cK, a6, a7 int32
	var C, cL, a8, a9, D, cM, ba, bb, E, cN, bc, bd, F, cO, be, bf int32
	var G, cP, bg, bh, H, cQ, bi, bj, I, cR, bk, bl, J, cS, bm, bn int32
	var K, cT, bo, bp, L, cU, bq, br, N, cV, bs, bt, O, cW, bu, bv int32
	var P, cX, bw, bx, Q, cY, by, bz, R, cZ, bA, bB, S, c0, bC, bD int32
	var T, c1, bE, bF, U, c2, bG, bH, V, c3, bI, bJ, W, c4, bK, bL int32
	var X, c5, bM, bN, Y, c6, bO, bP, Z, c7, bQ, bR, aa, c8, bS, bT int32
	var bU, ab, bV, bW, bX, ac, bY, bZ, b0, ad, b1, b2, b3, ae, b4, b5 int32
	var b6, af, b7, b8, b9, ag, ca, cb, cc, ah, cd, ce, cf, ai, cg, ch int32
	var ci, aj, cj, ck, cl, ak, c9, cm, cn, d, b int32
	c = -1
	e = Fn1648(m, 16384)
	a = m.M
	co = Fn4654(m, l0, 16979295, e)
	a = m.M
	if e == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = am
			if am != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	if co < 0 {
		b = c
	} else {
		f = Fn1648(m, 8192)
		a = m.M
		cp = Fn4654(m, l0, 16979353, f)
		a = m.M
		if f == 0 {
		} else {
			an = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < an {
			} else {
				ao = an + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = ao
				if ao != 0 {
				} else {
					Fn2144(m, f)
					a = m.M
				}
			}
		}
		if cp < 0 {
			b = c
		} else {
			g = Fn1648(m, 24576)
			a = m.M
			cq = Fn4654(m, l0, 16987289, g)
			a = m.M
			if g == 0 {
			} else {
				ap = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < ap {
				} else {
					aq = ap + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = aq
					if aq != 0 {
					} else {
						Fn2144(m, g)
						a = m.M
					}
				}
			}
			if cq < 0 {
				b = c
			} else {
				h = Fn1648(m, 32768)
				a = m.M
				cr = Fn4654(m, l0, 16988897, h)
				a = m.M
				if h == 0 {
				} else {
					ar = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < ar {
					} else {
						as = ar + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = as
						if as != 0 {
						} else {
							Fn2144(m, h)
							a = m.M
						}
					}
				}
				if cr < 0 {
					b = c
				} else {
					i = Fn1648(m, 4096)
					a = m.M
					cs = Fn4654(m, l0, 16984969, i)
					a = m.M
					if i == 0 {
					} else {
						at = *(*int32)(unsafe.Add(a, uint32(i)))
						if 1073741823 < at {
						} else {
							au = at + -1
							*(*int32)(unsafe.Add(a, uint32(i))) = au
							if au != 0 {
							} else {
								Fn2144(m, i)
								a = m.M
							}
						}
					}
					if cs < 0 {
						b = c
					} else {
						j = Fn1648(m, 40960)
						a = m.M
						ct = Fn4654(m, l0, 16987205, j)
						a = m.M
						if j == 0 {
						} else {
							av = *(*int32)(unsafe.Add(a, uint32(j)))
							if 1073741823 < av {
							} else {
								aw = av + -1
								*(*int32)(unsafe.Add(a, uint32(j))) = aw
								if aw != 0 {
								} else {
									Fn2144(m, j)
									a = m.M
								}
							}
						}
						if ct < 0 {
							b = c
						} else {
							k = Fn1648(m, 49152)
							a = m.M
							cu = Fn4654(m, l0, 16987335, k)
							a = m.M
							if k == 0 {
							} else {
								ax = *(*int32)(unsafe.Add(a, uint32(k)))
								if 1073741823 < ax {
								} else {
									ay = ax + -1
									*(*int32)(unsafe.Add(a, uint32(k))) = ay
									if ay != 0 {
									} else {
										Fn2144(m, k)
										a = m.M
									}
								}
							}
							if cu < 0 {
								b = c
							} else {
								az = 0
								l = Fn1648(m, az)
								a = m.M
								cv = Fn4654(m, l0, 16979214, l)
								a = m.M
								if l == az {
								} else {
									aA = *(*int32)(unsafe.Add(a, uint32(l)))
									if 1073741823 < aA {
									} else {
										aB = aA + -1
										*(*int32)(unsafe.Add(a, uint32(l))) = aB
										if aB != 0 {
										} else {
											Fn2144(m, l)
											a = m.M
										}
									}
								}
								if cv < 0 {
									b = c
								} else {
									aC = 0
									n = Fn1648(m, aC)
									a = m.M
									cw = Fn4654(m, l0, 16971475, n)
									a = m.M
									if n == aC {
									} else {
										aD = *(*int32)(unsafe.Add(a, uint32(n)))
										if 1073741823 < aD {
										} else {
											aE = aD + -1
											*(*int32)(unsafe.Add(a, uint32(n))) = aE
											if aE != 0 {
											} else {
												Fn2144(m, n)
												a = m.M
											}
										}
									}
									if cw < 0 {
										b = c
									} else {
										aF = 0
										o = Fn1648(m, aF)
										a = m.M
										cx = Fn4654(m, l0, 16972020, o)
										a = m.M
										if o == aF {
										} else {
											aG = *(*int32)(unsafe.Add(a, uint32(o)))
											if 1073741823 < aG {
											} else {
												aH = aG + -1
												*(*int32)(unsafe.Add(a, uint32(o))) = aH
												if aH != 0 {
												} else {
													Fn2144(m, o)
													a = m.M
												}
											}
										}
										if cx < 0 {
											b = c
										} else {
											p = Fn1648(m, 2048)
											a = m.M
											cy = Fn4654(m, l0, 16992019, p)
											a = m.M
											if p == 0 {
											} else {
												aI = *(*int32)(unsafe.Add(a, uint32(p)))
												if 1073741823 < aI {
												} else {
													aJ = aI + -1
													*(*int32)(unsafe.Add(a, uint32(p))) = aJ
													if aJ != 0 {
													} else {
														Fn2144(m, p)
														a = m.M
													}
												}
											}
											if cy < 0 {
												b = c
											} else {
												q = Fn1648(m, 1024)
												a = m.M
												cz = Fn4654(m, l0, 16992074, q)
												a = m.M
												if q == 0 {
												} else {
													aK = *(*int32)(unsafe.Add(a, uint32(q)))
													if 1073741823 < aK {
													} else {
														aL = aK + -1
														*(*int32)(unsafe.Add(a, uint32(q))) = aL
														if aL != 0 {
														} else {
															Fn2144(m, q)
															a = m.M
														}
													}
												}
												if cz < 0 {
													b = c
												} else {
													r = Fn1648(m, 512)
													a = m.M
													cA = Fn4654(m, l0, 16968940, r)
													a = m.M
													if r == 0 {
													} else {
														aM = *(*int32)(unsafe.Add(a, uint32(r)))
														if 1073741823 < aM {
														} else {
															aN = aM + -1
															*(*int32)(unsafe.Add(a, uint32(r))) = aN
															if aN != 0 {
															} else {
																Fn2144(m, r)
																a = m.M
															}
														}
													}
													if cA < 0 {
														b = c
													} else {
														s = Fn1648(m, 1024)
														a = m.M
														cB = Fn4654(m, l0, 16971798, s)
														a = m.M
														if s == 0 {
														} else {
															aO = *(*int32)(unsafe.Add(a, uint32(s)))
															if 1073741823 < aO {
															} else {
																aP = aO + -1
																*(*int32)(unsafe.Add(a, uint32(s))) = aP
																if aP != 0 {
																} else {
																	Fn2144(m, s)
																	a = m.M
																}
															}
														}
														if cB < 0 {
															b = c
														} else {
															t = Fn1648(m, 256)
															a = m.M
															cC = Fn4654(m, l0, 16992806, t)
															a = m.M
															if t == 0 {
															} else {
																aQ = *(*int32)(unsafe.Add(a, uint32(t)))
																if 1073741823 < aQ {
																} else {
																	aR = aQ + -1
																	*(*int32)(unsafe.Add(a, uint32(t))) = aR
																	if aR != 0 {
																	} else {
																		Fn2144(m, t)
																		a = m.M
																	}
																}
															}
															if cC < 0 {
																b = c
															} else {
																u = Fn1648(m, 128)
																a = m.M
																cD = Fn4654(m, l0, 16990186, u)
																a = m.M
																if u == 0 {
																} else {
																	aS = *(*int32)(unsafe.Add(a, uint32(u)))
																	if 1073741823 < aS {
																	} else {
																		aT = aS + -1
																		*(*int32)(unsafe.Add(a, uint32(u))) = aT
																		if aT != 0 {
																		} else {
																			Fn2144(m, u)
																			a = m.M
																		}
																	}
																}
																if cD < 0 {
																	b = c
																} else {
																	v = Fn1648(m, 64)
																	a = m.M
																	cE = Fn4654(m, l0, 16993402, v)
																	a = m.M
																	if v == 0 {
																	} else {
																		aU = *(*int32)(unsafe.Add(a, uint32(v)))
																		if 1073741823 < aU {
																		} else {
																			aV = aU + -1
																			*(*int32)(unsafe.Add(a, uint32(v))) = aV
																			if aV != 0 {
																			} else {
																				Fn2144(m, v)
																				a = m.M
																			}
																		}
																	}
																	if cE < 0 {
																		b = c
																	} else {
																		w = Fn1648(m, 448)
																		a = m.M
																		cF = Fn4654(m, l0, 16970157, w)
																		a = m.M
																		if w == 0 {
																		} else {
																			aW = *(*int32)(unsafe.Add(a, uint32(w)))
																			if 1073741823 < aW {
																			} else {
																				aX = aW + -1
																				*(*int32)(unsafe.Add(a, uint32(w))) = aX
																				if aX != 0 {
																				} else {
																					Fn2144(m, w)
																					a = m.M
																				}
																			}
																		}
																		if cF < 0 {
																			b = c
																		} else {
																			x = Fn1648(m, 256)
																			a = m.M
																			cG = Fn4654(m, l0, 16979049, x)
																			a = m.M
																			if x == 0 {
																			} else {
																				aY = *(*int32)(unsafe.Add(a, uint32(x)))
																				if 1073741823 < aY {
																				} else {
																					aZ = aY + -1
																					*(*int32)(unsafe.Add(a, uint32(x))) = aZ
																					if aZ != 0 {
																					} else {
																						Fn2144(m, x)
																						a = m.M
																					}
																				}
																			}
																			if cG < 0 {
																				b = c
																			} else {
																				y = Fn1648(m, 128)
																				a = m.M
																				cH = Fn4654(m, l0, 16979041, y)
																				a = m.M
																				if y == 0 {
																				} else {
																					a0 = *(*int32)(unsafe.Add(a, uint32(y)))
																					if 1073741823 < a0 {
																					} else {
																						a1 = a0 + -1
																						*(*int32)(unsafe.Add(a, uint32(y))) = a1
																						if a1 != 0 {
																						} else {
																							Fn2144(m, y)
																							a = m.M
																						}
																					}
																				}
																				if cH < 0 {
																					b = c
																				} else {
																					z = Fn1648(m, 64)
																					a = m.M
																					cI = Fn4654(m, l0, 16979033, z)
																					a = m.M
																					if z == 0 {
																					} else {
																						a2 = *(*int32)(unsafe.Add(a, uint32(z)))
																						if 1073741823 < a2 {
																						} else {
																							a3 = a2 + -1
																							*(*int32)(unsafe.Add(a, uint32(z))) = a3
																							if a3 != 0 {
																							} else {
																								Fn2144(m, z)
																								a = m.M
																							}
																						}
																					}
																					if cI < 0 {
																						b = c
																					} else {
																						A = Fn1648(m, 56)
																						a = m.M
																						cJ = Fn4654(m, l0, 16988176, A)
																						a = m.M
																						if A == 0 {
																						} else {
																							a4 = *(*int32)(unsafe.Add(a, uint32(A)))
																							if 1073741823 < a4 {
																							} else {
																								a5 = a4 + -1
																								*(*int32)(unsafe.Add(a, uint32(A))) = a5
																								if a5 != 0 {
																								} else {
																									Fn2144(m, A)
																									a = m.M
																								}
																							}
																						}
																						if cJ < 0 {
																							b = c
																						} else {
																							B = Fn1648(m, 32)
																							a = m.M
																							cK = Fn4654(m, l0, 16984162, B)
																							a = m.M
																							if B == 0 {
																							} else {
																								a6 = *(*int32)(unsafe.Add(a, uint32(B)))
																								if 1073741823 < a6 {
																								} else {
																									a7 = a6 + -1
																									*(*int32)(unsafe.Add(a, uint32(B))) = a7
																									if a7 != 0 {
																									} else {
																										Fn2144(m, B)
																										a = m.M
																									}
																								}
																							}
																							if cK < 0 {
																								b = c
																							} else {
																								C = Fn1648(m, 16)
																								a = m.M
																								cL = Fn4654(m, l0, 16984154, C)
																								a = m.M
																								if C == 0 {
																								} else {
																									a8 = *(*int32)(unsafe.Add(a, uint32(C)))
																									if 1073741823 < a8 {
																									} else {
																										a9 = a8 + -1
																										*(*int32)(unsafe.Add(a, uint32(C))) = a9
																										if a9 != 0 {
																										} else {
																											Fn2144(m, C)
																											a = m.M
																										}
																									}
																								}
																								if cL < 0 {
																									b = c
																								} else {
																									D = Fn1648(m, 8)
																									a = m.M
																									cM = Fn4654(m, l0, 16984146, D)
																									a = m.M
																									if D == 0 {
																									} else {
																										ba = *(*int32)(unsafe.Add(a, uint32(D)))
																										if 1073741823 < ba {
																										} else {
																											bb = ba + -1
																											*(*int32)(unsafe.Add(a, uint32(D))) = bb
																											if bb != 0 {
																											} else {
																												Fn2144(m, D)
																												a = m.M
																											}
																										}
																									}
																									if cM < 0 {
																										b = c
																									} else {
																										E = Fn1648(m, 7)
																										a = m.M
																										cN = Fn4654(m, l0, 16984621, E)
																										a = m.M
																										if E == 0 {
																										} else {
																											bc = *(*int32)(unsafe.Add(a, uint32(E)))
																											if 1073741823 < bc {
																											} else {
																												bd = bc + -1
																												*(*int32)(unsafe.Add(a, uint32(E))) = bd
																												if bd != 0 {
																												} else {
																													Fn2144(m, E)
																													a = m.M
																												}
																											}
																										}
																										if cN < 0 {
																											b = c
																										} else {
																											F = Fn1648(m, 4)
																											a = m.M
																											cO = Fn4654(m, l0, 16987869, F)
																											a = m.M
																											if F == 0 {
																											} else {
																												be = *(*int32)(unsafe.Add(a, uint32(F)))
																												if 1073741823 < be {
																												} else {
																													bf = be + -1
																													*(*int32)(unsafe.Add(a, uint32(F))) = bf
																													if bf != 0 {
																													} else {
																														Fn2144(m, F)
																														a = m.M
																													}
																												}
																											}
																											if cO < 0 {
																												b = c
																											} else {
																												G = Fn1648(m, 2)
																												a = m.M
																												cP = Fn4654(m, l0, 16987861, G)
																												a = m.M
																												if G == 0 {
																												} else {
																													bg = *(*int32)(unsafe.Add(a, uint32(G)))
																													if 1073741823 < bg {
																													} else {
																														bh = bg + -1
																														*(*int32)(unsafe.Add(a, uint32(G))) = bh
																														if bh != 0 {
																														} else {
																															Fn2144(m, G)
																															a = m.M
																														}
																													}
																												}
																												if cP < 0 {
																													b = c
																												} else {
																													H = Fn1648(m, 1)
																													a = m.M
																													cQ = Fn4654(m, l0, 16987853, H)
																													a = m.M
																													if H == 0 {
																													} else {
																														bi = *(*int32)(unsafe.Add(a, uint32(H)))
																														if 1073741823 < bi {
																														} else {
																															bj = bi + -1
																															*(*int32)(unsafe.Add(a, uint32(H))) = bj
																															if bj != 0 {
																															} else {
																																Fn2144(m, H)
																																a = m.M
																															}
																														}
																													}
																													if cQ < 0 {
																														b = c
																													} else {
																														I = Fn1648(m, 65535)
																														a = m.M
																														cR = Fn4654(m, l0, 16991084, I)
																														a = m.M
																														if I == 0 {
																														} else {
																															bk = *(*int32)(unsafe.Add(a, uint32(I)))
																															if 1073741823 < bk {
																															} else {
																																bl = bk + -1
																																*(*int32)(unsafe.Add(a, uint32(I))) = bl
																																if bl != 0 {
																																} else {
																																	Fn2144(m, I)
																																	a = m.M
																																}
																															}
																														}
																														if cR < 0 {
																															b = c
																														} else {
																															J = Fn1648(m, 1)
																															a = m.M
																															cS = Fn4654(m, l0, 16984287, J)
																															a = m.M
																															if J == 0 {
																															} else {
																																bm = *(*int32)(unsafe.Add(a, uint32(J)))
																																if 1073741823 < bm {
																																} else {
																																	bn = bm + -1
																																	*(*int32)(unsafe.Add(a, uint32(J))) = bn
																																	if bn != 0 {
																																	} else {
																																		Fn2144(m, J)
																																		a = m.M
																																	}
																																}
																															}
																															if cS < 0 {
																																b = c
																															} else {
																																K = Fn1648(m, 2)
																																a = m.M
																																cT = Fn4654(m, l0, 16991037, K)
																																a = m.M
																																if K == 0 {
																																} else {
																																	bo = *(*int32)(unsafe.Add(a, uint32(K)))
																																	if 1073741823 < bo {
																																	} else {
																																		bp = bo + -1
																																		*(*int32)(unsafe.Add(a, uint32(K))) = bp
																																		if bp != 0 {
																																		} else {
																																			Fn2144(m, K)
																																			a = m.M
																																		}
																																	}
																																}
																																if cT < 0 {
																																	b = c
																																} else {
																																	L = Fn1648(m, 4)
																																	a = m.M
																																	cU = Fn4654(m, l0, 16991892, L)
																																	a = m.M
																																	if L == 0 {
																																	} else {
																																		bq = *(*int32)(unsafe.Add(a, uint32(L)))
																																		if 1073741823 < bq {
																																		} else {
																																			br = bq + -1
																																			*(*int32)(unsafe.Add(a, uint32(L))) = br
																																			if br != 0 {
																																			} else {
																																				Fn2144(m, L)
																																				a = m.M
																																			}
																																		}
																																	}
																																	if cU < 0 {
																																		b = c
																																	} else {
																																		N = Fn1648(m, 8)
																																		a = m.M
																																		cV = Fn4654(m, l0, 16990006, N)
																																		a = m.M
																																		if N == 0 {
																																		} else {
																																			bs = *(*int32)(unsafe.Add(a, uint32(N)))
																																			if 1073741823 < bs {
																																			} else {
																																				bt = bs + -1
																																				*(*int32)(unsafe.Add(a, uint32(N))) = bt
																																				if bt != 0 {
																																				} else {
																																					Fn2144(m, N)
																																					a = m.M
																																				}
																																			}
																																		}
																																		if cV < 0 {
																																			b = c
																																		} else {
																																			O = Fn1648(m, 16)
																																			a = m.M
																																			cW = Fn4654(m, l0, 16987230, O)
																																			a = m.M
																																			if O == 0 {
																																			} else {
																																				bu = *(*int32)(unsafe.Add(a, uint32(O)))
																																				if 1073741823 < bu {
																																				} else {
																																					bv = bu + -1
																																					*(*int32)(unsafe.Add(a, uint32(O))) = bv
																																					if bv != 0 {
																																					} else {
																																						Fn2144(m, O)
																																						a = m.M
																																					}
																																				}
																																			}
																																			if cW < 0 {
																																				b = c
																																			} else {
																																				P = Fn1648(m, 32)
																																				a = m.M
																																				cX = Fn4654(m, l0, 16992369, P)
																																				a = m.M
																																				if P == 0 {
																																				} else {
																																					bw = *(*int32)(unsafe.Add(a, uint32(P)))
																																					if 1073741823 < bw {
																																					} else {
																																						bx = bw + -1
																																						*(*int32)(unsafe.Add(a, uint32(P))) = bx
																																						if bx != 0 {
																																						} else {
																																							Fn2144(m, P)
																																							a = m.M
																																						}
																																					}
																																				}
																																				if cX < 0 {
																																					b = c
																																				} else {
																																					Q = Fn1648(m, 64)
																																					a = m.M
																																					cY = Fn4654(m, l0, 16992533, Q)
																																					a = m.M
																																					if Q == 0 {
																																					} else {
																																						by = *(*int32)(unsafe.Add(a, uint32(Q)))
																																						if 1073741823 < by {
																																						} else {
																																							bz = by + -1
																																							*(*int32)(unsafe.Add(a, uint32(Q))) = bz
																																							if bz != 0 {
																																							} else {
																																								Fn2144(m, Q)
																																								a = m.M
																																							}
																																						}
																																					}
																																					if cY < 0 {
																																						b = c
																																					} else {
																																						R = Fn1648(m, 128)
																																						a = m.M
																																						cZ = Fn4654(m, l0, 16971813, R)
																																						a = m.M
																																						if R == 0 {
																																						} else {
																																							bA = *(*int32)(unsafe.Add(a, uint32(R)))
																																							if 1073741823 < bA {
																																							} else {
																																								bB = bA + -1
																																								*(*int32)(unsafe.Add(a, uint32(R))) = bB
																																								if bB != 0 {
																																								} else {
																																									Fn2144(m, R)
																																									a = m.M
																																								}
																																							}
																																						}
																																						if cZ < 0 {
																																							b = c
																																						} else {
																																							S = Fn1648(m, 32768)
																																							a = m.M
																																							c0 = Fn4654(m, l0, 16985771, S)
																																							a = m.M
																																							if S == 0 {
																																							} else {
																																								bC = *(*int32)(unsafe.Add(a, uint32(S)))
																																								if 1073741823 < bC {
																																								} else {
																																									bD = bC + -1
																																									*(*int32)(unsafe.Add(a, uint32(S))) = bD
																																									if bD != 0 {
																																									} else {
																																										Fn2144(m, S)
																																										a = m.M
																																									}
																																								}
																																							}
																																							if c0 < 0 {
																																								b = c
																																							} else {
																																								T = Fn1648(m, -65536)
																																								a = m.M
																																								c1 = Fn4654(m, l0, 16991096, T)
																																								a = m.M
																																								if T == 0 {
																																								} else {
																																									bE = *(*int32)(unsafe.Add(a, uint32(T)))
																																									if 1073741823 < bE {
																																									} else {
																																										bF = bE + -1
																																										*(*int32)(unsafe.Add(a, uint32(T))) = bF
																																										if bF != 0 {
																																										} else {
																																											Fn2144(m, T)
																																											a = m.M
																																										}
																																									}
																																								}
																																								if c1 < 0 {
																																									b = c
																																								} else {
																																									U = Fn1648(m, 65536)
																																									a = m.M
																																									c2 = Fn4654(m, l0, 16992216, U)
																																									a = m.M
																																									if U == 0 {
																																									} else {
																																										bG = *(*int32)(unsafe.Add(a, uint32(U)))
																																										if 1073741823 < bG {
																																										} else {
																																											bH = bG + -1
																																											*(*int32)(unsafe.Add(a, uint32(U))) = bH
																																											if bH != 0 {
																																											} else {
																																												Fn2144(m, U)
																																												a = m.M
																																											}
																																										}
																																									}
																																									if c2 < 0 {
																																										b = c
																																									} else {
																																										V = Fn1648(m, 131072)
																																										a = m.M
																																										c3 = Fn4654(m, l0, 16991050, V)
																																										a = m.M
																																										if V == 0 {
																																										} else {
																																											bI = *(*int32)(unsafe.Add(a, uint32(V)))
																																											if 1073741823 < bI {
																																											} else {
																																												bJ = bI + -1
																																												*(*int32)(unsafe.Add(a, uint32(V))) = bJ
																																												if bJ != 0 {
																																												} else {
																																													Fn2144(m, V)
																																													a = m.M
																																												}
																																											}
																																										}
																																										if c3 < 0 {
																																											b = c
																																										} else {
																																											W = Fn1648(m, 262144)
																																											a = m.M
																																											c4 = Fn4654(m, l0, 16991902, W)
																																											a = m.M
																																											if W == 0 {
																																											} else {
																																												bK = *(*int32)(unsafe.Add(a, uint32(W)))
																																												if 1073741823 < bK {
																																												} else {
																																													bL = bK + -1
																																													*(*int32)(unsafe.Add(a, uint32(W))) = bL
																																													if bL != 0 {
																																													} else {
																																														Fn2144(m, W)
																																														a = m.M
																																													}
																																												}
																																											}
																																											if c4 < 0 {
																																												b = c
																																											} else {
																																												X = Fn1648(m, 1048576)
																																												a = m.M
																																												c5 = Fn4654(m, l0, 16987242, X)
																																												a = m.M
																																												if X == 0 {
																																												} else {
																																													bM = *(*int32)(unsafe.Add(a, uint32(X)))
																																													if 1073741823 < bM {
																																													} else {
																																														bN = bM + -1
																																														*(*int32)(unsafe.Add(a, uint32(X))) = bN
																																														if bN != 0 {
																																														} else {
																																															Fn2144(m, X)
																																															a = m.M
																																														}
																																													}
																																												}
																																												if c5 < 0 {
																																													b = c
																																												} else {
																																													Y = Fn1648(m, 2097152)
																																													a = m.M
																																													c6 = Fn4654(m, l0, 16971584, Y)
																																													a = m.M
																																													if Y == 0 {
																																													} else {
																																														bO = *(*int32)(unsafe.Add(a, uint32(Y)))
																																														if 1073741823 < bO {
																																														} else {
																																															bP = bO + -1
																																															*(*int32)(unsafe.Add(a, uint32(Y))) = bP
																																															if bP != 0 {
																																															} else {
																																																Fn2144(m, Y)
																																																a = m.M
																																															}
																																														}
																																													}
																																													if c6 < 0 {
																																														b = c
																																													} else {
																																														Z = Fn1648(m, 8388608)
																																														a = m.M
																																														c7 = Fn4654(m, l0, 16987254, Z)
																																														a = m.M
																																														if Z == 0 {
																																														} else {
																																															bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
																																															if 1073741823 < bQ {
																																															} else {
																																																bR = bQ + -1
																																																*(*int32)(unsafe.Add(a, uint32(Z))) = bR
																																																if bR != 0 {
																																																} else {
																																																	Fn2144(m, Z)
																																																	a = m.M
																																																}
																																															}
																																														}
																																														if c7 < 0 {
																																															b = c
																																														} else {
																																															aa = Fn1648(m, 1073741824)
																																															a = m.M
																																															c8 = Fn4654(m, l0, 16977810, aa)
																																															a = m.M
																																															if aa == 0 {
																																															} else {
																																																bS = *(*int32)(unsafe.Add(a, uint32(aa)))
																																																if 1073741823 < bS {
																																																} else {
																																																	bT = bS + -1
																																																	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
																																																	if bT != 0 {
																																																	} else {
																																																		Fn2144(m, aa)
																																																		a = m.M
																																																	}
																																																}
																																															}
																																															if c8 < 0 {
																																																b = c
																																															} else {
																																																bU = 0
																																																ab = Fn1648(m, bU)
																																																a = m.M
																																																bV = Fn4654(m, l0, 16991349, ab)
																																																a = m.M
																																																if ab == bU {
																																																} else {
																																																	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
																																																	if 1073741823 < bW {
																																																	} else {
																																																		bX = bW + -1
																																																		*(*int32)(unsafe.Add(a, uint32(ab))) = bX
																																																		if bX != 0 {
																																																		} else {
																																																			Fn2144(m, ab)
																																																			a = m.M
																																																		}
																																																	}
																																																}
																																																if bV < 0 {
																																																	d = bV
																																																} else {
																																																	ac = Fn1648(m, 1)
																																																	a = m.M
																																																	bY = Fn4654(m, l0, 16984745, ac)
																																																	a = m.M
																																																	if ac == 0 {
																																																	} else {
																																																		bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
																																																		if 1073741823 < bZ {
																																																		} else {
																																																			b0 = bZ + -1
																																																			*(*int32)(unsafe.Add(a, uint32(ac))) = b0
																																																			if b0 != 0 {
																																																			} else {
																																																				Fn2144(m, ac)
																																																				a = m.M
																																																			}
																																																		}
																																																	}
																																																	if bY < 0 {
																																																		d = bY
																																																	} else {
																																																		ad = Fn1648(m, 2)
																																																		a = m.M
																																																		b1 = Fn4654(m, l0, 16970030, ad)
																																																		a = m.M
																																																		if ad == 0 {
																																																		} else {
																																																			b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
																																																			if 1073741823 < b2 {
																																																			} else {
																																																				b3 = b2 + -1
																																																				*(*int32)(unsafe.Add(a, uint32(ad))) = b3
																																																				if b3 != 0 {
																																																				} else {
																																																					Fn2144(m, ad)
																																																					a = m.M
																																																				}
																																																			}
																																																		}
																																																		if b1 < 0 {
																																																			d = b1
																																																		} else {
																																																			ae = Fn1648(m, 3)
																																																			a = m.M
																																																			b4 = Fn4654(m, l0, 16987221, ae)
																																																			a = m.M
																																																			if ae == 0 {
																																																			} else {
																																																				b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
																																																				if 1073741823 < b5 {
																																																				} else {
																																																					b6 = b5 + -1
																																																					*(*int32)(unsafe.Add(a, uint32(ae))) = b6
																																																					if b6 != 0 {
																																																					} else {
																																																						Fn2144(m, ae)
																																																						a = m.M
																																																					}
																																																				}
																																																			}
																																																			if b4 < 0 {
																																																				d = b4
																																																			} else {
																																																				af = Fn1648(m, 4)
																																																				a = m.M
																																																				b7 = Fn4654(m, l0, 16992012, af)
																																																				a = m.M
																																																				if af == 0 {
																																																				} else {
																																																					b8 = *(*int32)(unsafe.Add(a, uint32(af)))
																																																					if 1073741823 < b8 {
																																																					} else {
																																																						b9 = b8 + -1
																																																						*(*int32)(unsafe.Add(a, uint32(af))) = b9
																																																						if b9 != 0 {
																																																						} else {
																																																							Fn2144(m, af)
																																																							a = m.M
																																																						}
																																																					}
																																																				}
																																																				if b7 < 0 {
																																																					d = b7
																																																				} else {
																																																					ag = Fn1648(m, 5)
																																																					a = m.M
																																																					ca = Fn4654(m, l0, 16992067, ag)
																																																					a = m.M
																																																					if ag == 0 {
																																																					} else {
																																																						cb = *(*int32)(unsafe.Add(a, uint32(ag)))
																																																						if 1073741823 < cb {
																																																						} else {
																																																							cc = cb + -1
																																																							*(*int32)(unsafe.Add(a, uint32(ag))) = cc
																																																							if cc != 0 {
																																																							} else {
																																																								Fn2144(m, ag)
																																																								a = m.M
																																																							}
																																																						}
																																																					}
																																																					if ca < 0 {
																																																						d = ca
																																																					} else {
																																																						ah = Fn1648(m, 6)
																																																						a = m.M
																																																						cd = Fn4654(m, l0, 16989628, ah)
																																																						a = m.M
																																																						if ah == 0 {
																																																						} else {
																																																							ce = *(*int32)(unsafe.Add(a, uint32(ah)))
																																																							if 1073741823 < ce {
																																																							} else {
																																																								cf = ce + -1
																																																								*(*int32)(unsafe.Add(a, uint32(ah))) = cf
																																																								if cf != 0 {
																																																								} else {
																																																									Fn2144(m, ah)
																																																									a = m.M
																																																								}
																																																							}
																																																						}
																																																						if cd < 0 {
																																																							d = cd
																																																						} else {
																																																							ai = Fn1648(m, 7)
																																																							a = m.M
																																																							cg = Fn4654(m, l0, 16990821, ai)
																																																							a = m.M
																																																							if ai == 0 {
																																																							} else {
																																																								ch = *(*int32)(unsafe.Add(a, uint32(ai)))
																																																								if 1073741823 < ch {
																																																								} else {
																																																									ci = ch + -1
																																																									*(*int32)(unsafe.Add(a, uint32(ai))) = ci
																																																									if ci != 0 {
																																																									} else {
																																																										Fn2144(m, ai)
																																																										a = m.M
																																																									}
																																																								}
																																																							}
																																																							if cg < 0 {
																																																								d = cg
																																																							} else {
																																																								aj = Fn1648(m, 8)
																																																								a = m.M
																																																								cj = Fn4654(m, l0, 16990770, aj)
																																																								a = m.M
																																																								if aj == 0 {
																																																								} else {
																																																									ck = *(*int32)(unsafe.Add(a, uint32(aj)))
																																																									if 1073741823 < ck {
																																																									} else {
																																																										cl = ck + -1
																																																										*(*int32)(unsafe.Add(a, uint32(aj))) = cl
																																																										if cl != 0 {
																																																										} else {
																																																											Fn2144(m, aj)
																																																											a = m.M
																																																										}
																																																									}
																																																								}
																																																								if cj < 0 {
																																																									d = cj
																																																								} else {
																																																									ak = Fn1648(m, 9)
																																																									a = m.M
																																																									c9 = Fn4654(m, l0, 16990812, ak)
																																																									a = m.M
																																																									if ak == 0 {
																																																									} else {
																																																										cm = *(*int32)(unsafe.Add(a, uint32(ak)))
																																																										if 1073741823 < cm {
																																																										} else {
																																																											cn = cm + -1
																																																											*(*int32)(unsafe.Add(a, uint32(ak))) = cn
																																																											if cn != 0 {
																																																											} else {
																																																												Fn2144(m, ak)
																																																												a = m.M
																																																											}
																																																										}
																																																									}
																																																									d = c9
																																																								}
																																																							}
																																																						}
																																																					}
																																																				}
																																																			}
																																																		}
																																																	}
																																																}
																																																b = d >> 31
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
func Fn8232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))))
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
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))))
	aL = base.I64_rem_u_s(q, aK)
	n = base.I32_wrap_i64(aL)
g:
	g = Fn8228(m, h)
	a = m.M
	if g != 0 {
		goto h
	}
	J = 4
i:
	m.G0 = d + 64
	return J
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1152
	*(*int32)(unsafe.Add(a, uint32(d))) = 16961410
	aF = *(*int32)(unsafe.Add(a, _consts[80]))
	aG = m.G0
	Q = 16
	z = aG - Q
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	aH = Fn12717(m, aF, 17054609, d)
	a = m.M
	m.G0 = z + Q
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1152
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16961410
	aC = *(*int32)(unsafe.Add(a, _consts[80]))
	x = 16
	P = d + x
	aD = m.G0
	y = aD - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	aE = Fn12717(m, aC, 17054609, P)
	a = m.M
	m.G0 = y + x
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 175
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16961410
	az = *(*int32)(unsafe.Add(a, _consts[80]))
	N = d + 32
	aA = m.G0
	O = 16
	w = aA - O
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	aB = Fn12717(m, az, 17054609, N)
	a = m.M
	m.G0 = w + O
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 175
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 16961410
	aw = *(*int32)(unsafe.Add(a, _consts[80]))
	K = d + 48
	ax = m.G0
	L = 16
	v = ax - L
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	ay = Fn12717(m, aw, 17054609, K)
	a = m.M
	m.G0 = v + L
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))))
	n = T
	goto g
h:
	k = Fn8228(m, h)
	a = m.M
	if k != 0 {
		goto m
	}
	H = g
	I = 4
n:
	Fn12726(m, H)
	a = m.M
	J = I
	goto i
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = 4
	V = *(*int32)(unsafe.Add(a, uint32(s+B)))
	Fn8233(m, U, V, g)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	X = *(*int32)(unsafe.Add(a, uint32(A+B)))
	Fn8233(m, W, X, k)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))))
	Z = base.I32_rem_u_s(n, Y)
	r = q - base.I64_extend_i32_u(n)
	if n == 0 {
		goto o
	}
	if Z == 0 {
		goto p
	}
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(c))) = 16961410
	aj = *(*int32)(unsafe.Add(a, _consts[80]))
	ak = Fn12634(m, aj, 17054609, c)
	a = m.M
	Fn12462(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))))
	C = ac
	goto q
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn8234(m, al, am, r, e+n-C&255, n)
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
	Fn8235(m, 0, b, l1)
	a = m.M
	i = 16
	j = 64
b:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = k + 4
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn8234(m, ao, ap, j, l1, i)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn8235(m, aq, ar, l1)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 14 <= uint32(as) {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn12726(m, at)
	a = m.M
	Fn12726(m, g)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 14 <= uint32(au) {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Fn12726(m, av)
	a = m.M
	H = k
	I = 0
	goto n
a:
	m.G0 = c + 176
	goto D
r:
	Fn8114(m, f, e, 0)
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
	Fn8202(m, u, E, f, c+16, e, u)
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
	Fn8189(m, D, c+48, f, r, e, D)
	a = m.M
	goto a
A:
	ai = base.I32_div_u_s(o, int32(72))
	Fn8169(m, 11, f, e, ai)
	a = m.M
	goto a
z:
	ah = base.I32_div_u_s(o, int32(104))
	Fn8169(m, 10, f, e, ah)
	a = m.M
	goto a
y:
	ag = base.I32_div_u_s(o, int32(136))
	Fn8169(m, 8, f, e, ag)
	a = m.M
	goto a
x:
	af = base.I32_div_u_s(o, int32(144))
	Fn8169(m, 9, f, e, af)
	a = m.M
	goto a
w:
	Fn8142(m, 0, e, f)
	a = m.M
	goto a
v:
	Fn8147(m, 0, e, f)
	a = m.M
	goto a
u:
	Fn8133(m, 0, e, f)
	a = m.M
	goto a
t:
	Fn8138(m, 0, e, f)
	a = m.M
	goto a
s:
	Fn8124(m, f, e, 0)
	a = m.M
	goto a
c:
	i = F
	j = 128
	goto b
I:
	Fn8235(m, p, b, l1)
	a = m.M
	F = 64
	goto c
H:
	Fn8235(m, 4, b, l1)
	a = m.M
	F = 48
	goto c
G:
	Fn8235(m, p, b, l1)
	a = m.M
	i = 32
	j = 64
	goto b
F:
	Fn8235(m, 2, b, l1)
	a = m.M
	i = 28
	j = 64
	goto b
E:
	Fn8235(m, 1, b, l1)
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
func Fn8634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	Fn11158(m, l0, l1, l2, l3, l4)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aO, e, f, ac, s, ad, aP, ae, aQ, K, b, L, af, ag, aR, t int32
	var ah, A, N, B, ai, aS, r, O, aj, ak, aT, al, am, P, Q, aU int32
	var aV, aW, aX, aY, aZ, C, D, R, S, an, c, u, ao, E, F, T int32
	var a0, v, a1, a2, ap, aq, ar, as, at, G, U, V, a3, w, a4, au int32
	var av, aw, ax, ay, H, W, X, a5, x, a6, az, aA, aB, aC, aD, I int32
	var Y, Z, aE, a7, y, a8, aF, aG, aH, aI, J, aJ, aa, ab, a9, z int32
	var aK, aL, aM, aN, ba, g, bb, bc, h, bd, be, i, bf, bg, j, bh int32
	var bi, k, bj, bk, l, bl, bm, n, bn, bo, o, bp, bq, p, br, bs int32
	var q, bt, d int32
	var bu int64
	aO = m.G0
	e = aO - 16
	m.G0 = e
	if l2 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ac = 12
	s = l2 * ac
	ad = s + -12
	aP = base.I32_div_u_s(ad, ac)
	ae = f + aP*l4
	if uint32(ae) < uint32(f) {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = ad
	b = ae
	L = l1 + 12
g:
	if K == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(L+8)))
	ag = af + b
	if uint32(af) <= uint32(ag) {
		K = K + -12
		b = ag
		L = L + 12
		goto g
	}
f:
	aR = m.G0
	t = aR - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(t))) = 19778660
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(t)
	Fn8594(m, 16780778, t+8, 19778716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 16
	return
a:
	bu = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - d
	goto c
i:
	bs = m.G0
	q = bs - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19778828
	bt = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn11145(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bq = m.G0
	p = bq - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19778828
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11145(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G0
	o = bo - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19778828
	bp = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn11145(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bm = m.G0
	n = bm - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19778828
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bk = m.G0
	l = bk - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19778828
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bi = m.G0
	k = bi - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19778828
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bg = m.G0
	j = bg - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19778828
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	be = m.G0
	i = be - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19778828
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bc = m.G0
	h = bc - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19778828
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ba = m.G0
	g = ba - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19778828
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
h:
	if b <= -1 {
		goto t
	}
	if b != 0 {
		goto u
	}
	A = 1
v:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	if uint32(f) <= uint32(b) {
		goto w
	}
	B = e + 4
	ai = 1
	aS = m.G0
	r = aS - 16
	m.G0 = r
	O = f + 0
	if uint32(f) <= uint32(O) {
		goto x
	}
	aj = 0
	Fn8633(m, aj, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ah = Fn12723(m, b)
	a = m.M
	if ah == 0 {
		goto s
	}
	A = ah
	goto v
b:
	an = S + f
	c = b - an
	u = R + an
	switch l4 + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
	}
	if l2 == 1 {
		d = c
		goto a
	}
	J = l1 + 20
	aJ = s + -12
	aa = u
	ab = c
C:
	if uint32(ab) < uint32(l4) {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	z = *(*int32)(unsafe.Add(a, uint32(J)))
	if l4 == 0 {
		goto D
	}
	base.MemoryCopy(m, aa, l3, l4)
D:
	aK = ab - l4
	if uint32(aK) < uint32(z) {
		goto i
	}
	aL = aa + l4
	if z == 0 {
		goto E
	}
	base.MemoryCopy(m, aL, a9, z)
E:
	aM = aK - z
	aN = aJ + -12
	if aN == 0 {
		d = aM
		goto a
	}
	J = J + 12
	aJ = aN
	aa = aL + z
	ab = aM
	goto C
d:
	if f == 0 {
		R = C
		S = D
		goto b
	}
	base.MemoryCopy(m, C+D, aQ, f)
	R = C
	S = D
	goto b
w:
	if f == 0 {
		R = A
		S = N
		goto b
	}
	C = A
	D = N
	goto d
F:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = aY
	D = aZ
	goto d
x:
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	al = 8
	am = ak << 1
	if uint32(O) < uint32(am) {
		goto G
	}
	P = O
H:
	if uint32(P) < uint32(al) {
		goto I
	}
	Q = P
J:
	Fn8635(m, r+4, ak, aT, Q, ai, ai)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aU != 1 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	P = am
	goto H
I:
	Q = al
	goto J
K:
	aX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aX
	m.G0 = r + 16
	goto F
B:
	if l2 == 1 {
		d = c
		goto a
	}
	aD = s + -12
	I = l1 + 20
	Y = u
	Z = c
L:
	if uint32(Z) <= 3 {
		goto l
	}
	aE = -4
	a7 = *(*int32)(unsafe.Add(a, uint32(I+aE)))
	y = *(*int32)(unsafe.Add(a, uint32(I)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8
	aF = Z + aE
	if uint32(aF) < uint32(y) {
		goto k
	}
	aG = Y + 4
	if y == 0 {
		goto M
	}
	base.MemoryCopy(m, aG, a7, y)
M:
	aH = aF - y
	aI = aD + -12
	if aI == 0 {
		d = aH
		goto a
	}
	aD = aI
	I = I + 12
	Y = aG + y
	Z = aH
	goto L
y:
	if l2 == 1 {
		d = c
		goto a
	}
	ay = s + -12
	H = l1 + 20
	W = u
	X = c
N:
	if X == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H+-4)))
	x = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(a6)
	az = X + -1
	if uint32(az) < uint32(x) {
		goto q
	}
	aA = W + 1
	if x == 0 {
		goto O
	}
	base.MemoryCopy(m, aA, a5, x)
O:
	aB = az - x
	aC = ay + -12
	if aC != 0 {
		ay = aC
		H = H + 12
		W = aA + x
		X = aB
		goto N
	}
	d = aB
	goto a
z:
	if l2 == 1 {
		d = c
		goto a
	}
	at = s + -12
	G = l1 + 20
	U = u
	V = c
P:
	if uint32(V) <= 1 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G+-4)))
	w = *(*int32)(unsafe.Add(a, uint32(G)))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(a4)
	au = V + -2
	if uint32(au) < uint32(w) {
		goto o
	}
	av = U + 2
	if w == 0 {
		goto Q
	}
	base.MemoryCopy(m, av, a3, w)
Q:
	aw = au - w
	ax = at + -12
	if ax != 0 {
		at = ax
		G = G + 12
		U = av + w
		V = aw
		goto P
	}
	d = aw
	goto a
A:
	if l2 == 1 {
		d = c
		goto a
	}
	ao = s + -12
	E = l1 + 20
	F = u
	T = c
R:
	if uint32(T) <= 2 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E+-4)))
	v = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(a1)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(a2)
	ap = T + -3
	if uint32(ap) < uint32(v) {
		goto m
	}
	aq = F + 3
	if v == 0 {
		goto S
	}
	base.MemoryCopy(m, aq, a0, v)
S:
	ar = ap - v
	as = ao + -12
	if as != 0 {
		ao = as
		E = E + 12
		F = aq + v
		T = ar
		goto R
	}
	d = ar
	goto a
}
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, a8, b, P, a9, ba, bb, bc, F, Q, ag, bd, ah, ai, aj, ak int32
	var al, am, be, R, S, an, ao, ap, bf, bg, bh, bi, j, c, bj, h int32
	var bk, bl, aq, ar, G, as, at, au, T, k, H, U, V, bm, bn, W int32
	var bo, bp, bq, av, I, aw, X, Y, f, br, bs, ax, s, ay, J, az int32
	var bt, bu, bv, aA, g, l, d, bw, i, bx, by, aB, aC, K, aD, aE int32
	var aF, Z, n, L, aa, ab, bz, bA, aG, aH, aI, aJ, aK, w, aL, ac int32
	var aM, bB, bC, t, bD, x, y, z, bE, bF, aN, aO, o, p, q, bG int32
	var bH, bI, e, aP, bJ, bK, aQ, aR, ad, aS, N, bL, bM, aT, aU, aV int32
	var bN, aW, A, bO, bP, aX, aY, bQ, bR, B, bS, bT, aZ, a0, C, u int32
	var r, bU, bV, a1, O, a2, a3, bW, v, bX, bY, a4, bZ, b0, b1, ae int32
	var a5, a6, b2, b3, b4, b5, b6, b7, D, b8, b9, ca, cb, a7, cc, cd int64
	var ce, cf, cg, af, ch, ci, cj, ck, cl, cm, cn, co int64
	_, _ = bd, bZ
	E = 0
	a5 = 0
	a8 = m.G0
	b = a8 - 224
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[126]))
	if P <= -1 {
		goto p
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = P + 1
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if ba == a9 {
		goto q
	}
	bb = 0
	bc = m.G0
	F = bc - 16
	m.G0 = F
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if Q == 1 {
		goto r
	}
	ag = Q
s:
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(ag)
	if Q != 1 {
		goto f
	}
	bd = 0
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	ai = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(F)+15)) = uint8(ah)
	if ah == ai {
		goto t
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[129]))
	if ak == aj {
		goto u
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[130]))
	be = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, _consts[131])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[129])) = al
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(al)
	R = aj
v:
	S = *(*int32)(unsafe.Add(a, uint32(am+R)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ao
	if ao != 0 {
		goto j
	}
	Fn2144(m, S)
	a = m.M
j:
	ap = R + 4
	if ak<<2 != ap {
		R = ap
		goto v
	}
	if be == 0 {
		goto f
	}
	Fn12725(m, am)
	a = m.M
f:
	m.G0 = F + 16
q:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn8609(m, b+184, 19592612, l1, l2, b+8, 4)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if b2 != 1 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	C = bi
	u = bh
	r = bg
b:
	if C != 1 {
		goto x
	}
	if u != 0 {
		goto y
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = bV + 88
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = r
	if O == bU {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	if a3 != 0 {
		goto c
	}
	Fn2144(m, O)
	a = m.M
c:
	a4 = 0
z:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = b0 + -1
	m.G0 = b + 224
	return a4
p:
	b1 = m.G0
	ae = b1 - 16
	m.G0 = ae
	if P != -1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, ae+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ag = bb
	goto s
u:
	bf = 0
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(bf)
	goto f
t:
	Fn10203(m, F+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto B
	}
	if j != 20198636 {
		goto C
	}
	W = -1
	D = a5
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	I = W
	a7 = D
	aw = base.I32_wrap_i64(int64(uint64(D) >> 32))
	X = base.I32_wrap_i64(D)
E:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == Y {
		g = Y
		goto g
	}
	if f == 20198636 {
		g = 0
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if bs&16 != 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = ax + 1
G:
	s = b + 184
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
H:
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto I
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	av = -1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	I = av
	a7 = a5
	aw = E
	X = E
	goto E
J:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	Fn8641(m, b+72, 20110394, 7, b+24)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C = bq
	u = bp
	r = bo
	goto b
C:
	c = b + 184
	bj = m.G0
	h = bj - 48
	m.G0 = h
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl&16 != 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = aq + 1
L:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
M:
	G = Fn12722(m, 8)
	a = m.M
	if G == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	at = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(as)
	V = at
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	m.G0 = h + 48
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm != 0 {
		goto J
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	W = bn
	D = b7
	goto D
O:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	au = Fn3114(m, j, h+44)
	a = m.M
	if au == 0 {
		Fn8616(m, h+8)
		a = m.M
		b3 = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = b3
		T = h + 16
		b4 = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = b4
		b5 = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(T)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = b6
		V = 1
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if k != 0 {
		goto P
	}
	U = 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	V = 0
	goto k
P:
	H = Fn12722(m, k)
	a = m.M
	if H == 0 {
		goto O
	}
	if k == 0 {
		U = H
		goto l
	}
	base.MemoryCopy(m, H, au, k)
	U = H
	goto l
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	e = b + 24
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if aP == 2 {
		goto h
	}
	if aP != 0 {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bJ == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = bK
S:
	Fn12725(m, aW)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if A == 0 {
		goto d
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[126]))
	if bO < bP {
		goto T
	}
	Fn8601(m, A)
	a = m.M
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bQ < 1 {
		goto U
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, bR)
	a = m.M
U:
	B = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if B == 0 {
		goto e
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[126]))
	if bS < bT {
		goto V
	}
	Fn8601(m, B)
	a = m.M
W:
	C = bI
	u = bH
	r = bG
	goto b
a:
	if 4294967293 < uint32(I+-1) {
		C = o
		u = p
		r = q
		goto b
	}
	Fn12726(m, X)
	a = m.M
	C = o
	u = p
	r = q
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 0 {
		goto X
	}
	aH = -1
	aI = E
	aJ = E
Y:
	aK = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == aK {
		ac = aK
		goto m
	}
	if w == 20198636 {
		ac = 0
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
Z:
	ac = w
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if I == -1 {
		goto aa
	}
	aM = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn8599(m, b+184, bB, l0)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bC != 0 {
		goto Q
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = bD
	ch = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(t)+60)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+52)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+44)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+36)) = ck
	a4 = t
	goto z
F:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
ac:
	g = f
	goto g
ad:
	Fn8641(m, b+112, 19592556, 10, b+184)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	o = bv
	p = bu
	q = bt
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(az)
	goto ad
ae:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+192))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	Fn8641(m, b+152, 19591396, 10, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)+176))
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	z = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if g == 0 {
		o = z
		p = y
		q = x
		goto a
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[126]))
	if bE < bF {
		goto af
	}
	Fn8601(m, g)
	a = m.M
	o = z
	p = y
	q = x
	goto a
X:
	if l != 20198636 {
		goto ag
	}
	af = a7
	aG = -1
ah:
	aH = aG
	aI = base.I32_wrap_i64(int64(uint64(af) >> 32))
	aJ = base.I32_wrap_i64(af)
	goto Y
ag:
	d = b + 184
	bw = m.G0
	i = bw - 48
	m.G0 = i
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+87)))
	if by&16 != 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = aB + 1
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
ak:
	K = Fn12722(m, 8)
	a = m.M
	if K == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aD)
	ab = aE
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	m.G0 = i + 48
	bz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bz != 0 {
		goto ae
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	af = cg
	aG = bA
	goto ah
am:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	aF = Fn3114(m, l, i+44)
	a = m.M
	if aF == 0 {
		Fn8616(m, i+8)
		a = m.M
		cc = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = cc
		Z = i + 16
		cd = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(Z)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cf
		ab = 1
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if n != 0 {
		goto an
	}
	aa = 1
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	ab = 0
	goto n
an:
	L = Fn12722(m, n)
	a = m.M
	if L == 0 {
		goto am
	}
	if n == 0 {
		aa = L
		goto o
	}
	base.MemoryCopy(m, L, aF, n)
	aa = L
	goto o
aa:
	aM = 2
	goto ab
af:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		o = z
		p = y
		q = x
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		o = z
		p = y
		q = x
		goto a
	}
	Fn2144(m, g)
	a = m.M
	o = z
	p = y
	q = x
	goto a
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aR == 0 {
		goto ao
	}
	ad = aQ
	aS = aR
ap:
	N = *(*int32)(unsafe.Add(a, uint32(ad)))
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[126]))
	if bL < bM {
		goto aq
	}
	Fn8601(m, N)
	a = m.M
i:
	aV = aS + -1
	if aV != 0 {
		ad = ad + 4
		aS = aV
		goto ap
	}
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bN == 0 {
		goto h
	}
	aW = aQ
	goto S
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aU
	if aU != 0 {
		goto i
	}
	Fn2144(m, N)
	a = m.M
	goto i
T:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto d
	}
	Fn2144(m, A)
	a = m.M
	goto d
e:
	goto W
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
	goto e
y:
	bX = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Fn8567(m, u, bX, bY)
	a = m.M
	goto c
x:
	bW = m.G0
	v = bW - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(v))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(v)
	Fn8594(m, 16780778, v+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, h, aX, aY, aZ, P, a0, a1, p, Q, R, a2, a3, a4 int32
	var a5, S, k, v, T, U, a6, e, V, w, a7, x, a8, a9, ba, bb int32
	var y, bc, bd, W, X, Y, be, N, l, bf, Z, bg, f, aa, z, bh int32
	var A, bi, bj, bk, bl, B, bm, bn, ab, ac, ad, bo, bp, C, bq, br int32
	var bs, ae, bt, bu, q, af, ag, bv, bw, bx, by, ah, i, bz, ai, bA int32
	var c, aj, D, bB, bC, bD, E, bE, bF, bG, F, bH, ak, al, am, an int32
	var bI, bJ, bK, ao, bL, bM, bN, bO, bP, ap, bQ, bR, r, aq, ar, bS int32
	var bT, bU, bV, as, j, bW, at, bX, d, au, G, bY, bZ, b0, H, b1 int32
	var b2, b3, I, b4, av, aw, ax, ay, b5, b6, b7, az, b8, b9, ca, cb int32
	var cc, aA, cd, ce, s, aB, aC, cf, cg, ch, ci, aD, aE, n, cj, aF int32
	var ck, g, aG, J, cl, K, cm, cn, co, cp, L, cq, cr, aH, aI, aJ int32
	var cs, aK, t, aL, aM, o, aN, O, aO, aP, u, aQ int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var aR, aS, aT, aU int64
	_, _, _, _ = aX, bq, bN, ca
	aV = m.G0
	b = aV - 224
	m.G0 = b
	Fn10105(m, b+176, l1, l2, l3)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aW != 1 {
		goto o
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	aX = 0
	cx = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cx
	aY = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 223
	if aY == 2 {
		S = 20506260
		goto p
	}
	aZ = 20506256
	P = b + 176
	a0 = 0
	a1 = m.G0
	p = a1 - 32
	m.G0 = p
	Q = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = a0
	R = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a2
	cy = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cy
	a3 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a3 != 2 {
		goto q
	}
	Fn4273(m, R)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = Q
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if a5 == a4 {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = p + 32
	S = 20506260
p:
	k = b + 176
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = 0
	a6 = m.G0
	e = a6 - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = U
	V = Fn1799(m, v, T, e+44)
	a = m.M
	if V < U {
		goto r
	}
	if V == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, w)
	a = m.M
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a7 == 0 {
		goto t
	}
	cz = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cC
	W = 1
u:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto b
	}
	Fn2144(m, w)
	a = m.M
b:
	m.G0 = e + 96
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if be != 1 {
		goto v
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
w:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if h == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + -1
	if aP != 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn9752(m, u+8)
	a = m.M
	if u == -1 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aQ + -1
	if aQ != 1 {
		goto i
	}
	Fn12725(m, u)
	a = m.M
i:
	goto a
q:
	Fn8670(m, aZ, p+8)
	a = m.M
	goto h
x:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(bd)
	W = 0
	goto u
s:
	bc = 512
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bc)
	goto b
r:
	x = Fn4125(m)
	a = m.M
	if x == 0 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = *(*int32)(unsafe.Add(a, _consts[141]))
	if a9 == 2 {
		goto z
	}
	Fn8564(m, e+95)
	a = m.M
z:
	ba = *(*int32)(unsafe.Add(a, _consts[142]))
	if a8 == ba {
		goto x
	}
	Fn8565(m, e+56, x)
	a = m.M
A:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bb)
	y = e + 56
	cD = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cG
	goto b
y:
	Fn8566(m, e+56)
	a = m.M
	goto A
v:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if l2 == 0 {
		C = N
		goto j
	}
	if N&255 != 2 {
		C = N
		goto j
	}
	l = b + 136
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = 0
	bg = m.G0
	f = bg - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Z
	aa = Fn1799(m, bf, T, f+44)
	a = m.M
	if aa < Z {
		goto B
	}
	if aa == 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, z)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bh == 0 {
		goto D
	}
	cL = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cO
	ab = 1
E:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	if ad != 0 {
		goto c
	}
	Fn2144(m, z)
	a = m.M
c:
	m.G0 = f + 96
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bo != 0 {
		goto w
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	C = bp
j:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bq = 0
	cT = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cT
	br = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 223
	if br == 2 {
		ah = 20509524
		goto F
	}
	bs = 20509520
	ae = b + 136
	bt = 0
	bu = m.G0
	q = bu - 32
	m.G0 = q
	af = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = bt
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = af
	bv = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bv
	cU = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cU
	bw = *(*int32)(unsafe.Add(a, _consts[136]))
	if bw != 2 {
		goto G
	}
	Fn4273(m, ag)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = af
	by = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if by == bx {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = q + 32
	ah = 20509524
F:
	i = b + 176
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	bA = m.G0
	c = bA - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = Fn1799(m, v, bz, c+8)
	a = m.M
	if aj < ai {
		goto H
	}
	if aj == 0 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8860(m, c+8, D)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB == 0 {
		goto J
	}
	cV = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = cX
	bC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = bD
	al = 1
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	if an != 0 {
		goto d
	}
	Fn2144(m, D)
	a = m.M
d:
	m.G0 = c + 96
	bI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bI != 1 {
		goto L
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c4
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bK
	if h == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao + -1
	if ao == 1 {
		goto g
	}
	goto a
M:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(bn)
	ab = 0
	goto E
C:
	bm = 512
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bm)
	goto c
B:
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bj = *(*int32)(unsafe.Add(a, _consts[141]))
	if bj == 2 {
		goto O
	}
	Fn8564(m, f+95)
	a = m.M
O:
	bk = *(*int32)(unsafe.Add(a, _consts[142]))
	if bi == bk {
		goto M
	}
	Fn8565(m, f+56, A)
	a = m.M
P:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bl)
	B = f + 56
	cP = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cS
	goto c
N:
	Fn8566(m, f+56)
	a = m.M
	goto P
G:
	Fn8670(m, bs, q+8)
	a = m.M
	goto k
Q:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	ak = bH
	al = 0
	goto K
I:
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto d
H:
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bF = *(*int32)(unsafe.Add(a, _consts[141]))
	if bF == 2 {
		goto S
	}
	Fn8564(m, c+95)
	a = m.M
S:
	bG = *(*int32)(unsafe.Add(a, _consts[142]))
	if bE == bG {
		goto Q
	}
	Fn8565(m, c+56, E)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	F = c + 56
	cY = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c1
	goto d
R:
	Fn8566(m, c+56)
	a = m.M
	goto T
U:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	o = Fn12723(m, 112)
	a = m.M
	if o == 0 {
		goto V
	}
	if C&255 == 2 {
		goto W
	}
	aN = C
X:
	*(*uint8)(unsafe.Add(a, uint32(o)+48)) = uint8(aN)
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+44)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = b8
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = b9
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 21
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if aM&255 == 2 {
		goto Y
	}
	aO = aM
Z:
	*(*uint8)(unsafe.Add(a, uint32(o)+49)) = uint8(aO)
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(b+56)))
	Fn9752(m, t+8)
	a = m.M
	if t == -1 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aL + -1
	if aL != 1 {
		goto l
	}
	Fn12725(m, t)
	a = m.M
l:
	goto a
L:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bN = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = c5
	bO = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 223
	if bO == 2 {
		as = 20509556
		goto aa
	}
	bP = 20509552
	ap = b + 136
	bQ = 0
	bR = m.G0
	r = bR - 32
	m.G0 = r
	aq = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = bQ
	ar = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aq
	bS = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bS
	c6 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = c6
	bT = *(*int32)(unsafe.Add(a, _consts[138]))
	if bT != 2 {
		goto ab
	}
	Fn4273(m, ar)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = aq
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if bV == bU {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = r + 32
	as = 20509556
aa:
	j = b + 176
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	at = 0
	bX = m.G0
	d = bX - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	au = Fn1799(m, v, bW, d+8)
	a = m.M
	if au < at {
		goto ac
	}
	if au == 0 {
		goto ad
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8860(m, d+8, G)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY == 0 {
		goto ae
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = c9
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = b0
	aw = 1
af:
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ay
	if ay != 0 {
		goto e
	}
	Fn2144(m, G)
	a = m.M
e:
	m.G0 = d + 96
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b5 != 1 {
		goto ag
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dg
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b7
	if h == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az + -1
	if az == 1 {
		goto g
	}
	goto a
ab:
	Fn8670(m, bP, r+8)
	a = m.M
	goto m
ah:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	av = b4
	aw = 0
	goto af
ad:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto e
ac:
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto ai
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b2 = *(*int32)(unsafe.Add(a, _consts[141]))
	if b2 == 2 {
		goto aj
	}
	Fn8564(m, d+95)
	a = m.M
aj:
	b3 = *(*int32)(unsafe.Add(a, _consts[142]))
	if b1 == b3 {
		goto ah
	}
	Fn8565(m, d+56, H)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	I = d + 56
	da = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dd
	goto e
ai:
	Fn8566(m, d+56)
	a = m.M
	goto ak
ag:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ca = 0
	dh = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = dh
	cb = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 223
	if cb == 2 {
		aD = 20509540
		goto al
	}
	cc = 20509536
	aA = b + 176
	cd = 0
	ce = m.G0
	s = ce - 32
	m.G0 = s
	aB = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = cd
	aC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aB
	cf = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cf
	di = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = di
	cg = *(*int32)(unsafe.Add(a, _consts[140]))
	if cg != 2 {
		goto am
	}
	Fn4273(m, aC)
	a = m.M
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = aB
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if ci == ch {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = s + 32
	aD = 20509540
al:
	aE = 96
	n = b + aE
	cj = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = 0
	ck = m.G0
	g = ck - aE
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aF
	aG = Fn1799(m, v, cj, g+44)
	a = m.M
	if aG < aF {
		goto an
	}
	if aG == 0 {
		goto ao
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, J)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cl == 0 {
		goto ap
	}
	dj = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dm
	aH = 1
aq:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ
	if aJ != 0 {
		goto f
	}
	Fn2144(m, J)
	a = m.M
f:
	m.G0 = g + 96
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if cs != 1 {
		goto U
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if h == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + -1
	if aK != 1 {
		goto a
	}
	goto g
am:
	Fn8670(m, cc, s+8)
	a = m.M
	goto n
ar:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(cr)
	aH = 0
	goto aq
ao:
	cq = 512
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cq)
	goto f
an:
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto as
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cn = *(*int32)(unsafe.Add(a, _consts[141]))
	if cn == 2 {
		goto at
	}
	Fn8564(m, g+95)
	a = m.M
at:
	co = *(*int32)(unsafe.Add(a, _consts[142]))
	if cm == co {
		goto ar
	}
	Fn8565(m, g+56, K)
	a = m.M
au:
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cp)
	L = g + 56
	dn = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dq
	goto f
as:
	Fn8566(m, g+56)
	a = m.M
	goto au
V:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aN = 0
	goto X
Y:
	aO = O
	goto Z
}
func Fn10033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, ap, b, aq, ar, A, as, at, h, B, C, au, av, aw, ax, D int32
	var f, p, E, F, ay, c, G, q, az, r, aA, aB, aC, aD, s, aE int32
	var aF, H, I, J, aG, y, g, aH, K, aI, d, L, t, aJ, u, aK int32
	var aL, aM, aN, v, aO, aP, N, O, P, aQ, aR, w, aS, aT, aU, Q int32
	var aV, aW, i, R, S, aX, aY, aZ, a0, T, a1, a2, U, a3, a4, a5 int32
	var V, a6, a7, j, W, X, a8, a9, ba, bb, Y, bc, bd, Z, be, bf int32
	var bg, aa, bh, bi, k, ab, ac, bj, bk, bl, bm, ad, bn, bo, ae, bp int32
	var bq, br, af, bs, bt, l, ag, ah, bu, bv, bw, bx, ai, by, bz, aj int32
	var bA, n, o, bB, bC, e, ak, bD, bE, bF, bG, bH, bI, bJ, bK, x int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, z, al, am, an int64
	_, _, _, _, _ = ao, aS, a3, be, bp
	ao = 0
	ap = m.G0
	b = ap - 176
	m.G0 = b
	bL = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bL
	aq = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if aq == 2 {
		D = 20506260
		goto l
	}
	ar = 20506256
	A = b + 128
	as = 0
	at = m.G0
	h = at - 32
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = as
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	au = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = au
	bM = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bM
	av = *(*int32)(unsafe.Add(a, _consts[134]))
	if av != 2 {
		goto m
	}
	Fn4273(m, C)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = B
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if ax == aw {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 32
	D = 20506260
l:
	f = b + 128
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 0
	ay = m.G0
	c = ay - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	G = Fn1799(m, p, E, c+44)
	a = m.M
	if G < F {
		goto n
	}
	if G == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, q)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az == 0 {
		goto p
	}
	bN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bQ
	H = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
c:
	m.G0 = c + 96
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if aG != 1 {
		goto r
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
s:
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	al = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+134)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+142)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+150)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+158)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	x = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 176
	return
m:
	Fn8670(m, ar, h+8)
	a = m.M
	goto f
t:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aF)
	H = 0
	goto q
o:
	aE = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aE)
	goto c
n:
	r = Fn4125(m)
	a = m.M
	if r == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aB = *(*int32)(unsafe.Add(a, _consts[141]))
	if aB == 2 {
		goto v
	}
	Fn8564(m, c+95)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, _consts[142]))
	if aA == aC {
		goto t
	}
	Fn8565(m, c+56, r)
	a = m.M
w:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aD)
	s = c + 56
	bR = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bU
	goto c
u:
	Fn8566(m, c+56)
	a = m.M
	goto w
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if l2 == 0 {
		w = y
		goto g
	}
	if y&255 != 2 {
		w = y
		goto g
	}
	g = b + 88
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = 0
	aI = m.G0
	d = aI - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = K
	L = Fn1799(m, aH, E, d+44)
	a = m.M
	if L < K {
		goto x
	}
	if L == 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, t)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aJ == 0 {
		goto z
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b2
	N = 1
A:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	if P != 0 {
		goto d
	}
	Fn2144(m, t)
	a = m.M
d:
	m.G0 = d + 96
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if aQ != 0 {
		goto s
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	w = aR
g:
	aS = 0
	b7 = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = b7
	aT = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 175
	if aT == 2 {
		T = 20505092
		goto B
	}
	aU = 20505088
	Q = b + 88
	aV = 0
	aW = m.G0
	i = aW - 32
	m.G0 = i
	R = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = aV
	S = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = R
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aX
	b8 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b8
	aY = *(*int32)(unsafe.Add(a, _consts[144]))
	if aY != 2 {
		goto C
	}
	Fn4273(m, S)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = R
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if a0 == aZ {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 32
	T = 20505092
B:
	Fn10116(m, b+128, p, T)
	a = m.M
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if a1 == 1 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+130)))
	a3 = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = b9
	a4 = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 175
	if a4 == 2 {
		Y = 20505140
		goto D
	}
	a5 = 20505136
	V = b + 88
	a6 = 0
	a7 = m.G0
	j = a7 - 32
	m.G0 = j
	W = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = a6
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	a8 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a8
	ca = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ca
	a9 = *(*int32)(unsafe.Add(a, _consts[146]))
	if a9 != 2 {
		goto E
	}
	Fn4273(m, X)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = W
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if bb == ba {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 32
	Y = 20505140
D:
	Fn10116(m, b+128, p, Y)
	a = m.M
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if bc == 1 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+130)))
	be = 0
	cb = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cb
	bf = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 175
	if bf == 2 {
		ad = 20505108
		goto F
	}
	bg = 20505104
	aa = b + 88
	bh = 0
	bi = m.G0
	k = bi - 32
	m.G0 = k
	ab = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = bh
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	bj = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bj
	cc = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cc
	bk = *(*int32)(unsafe.Add(a, _consts[148]))
	if bk != 2 {
		goto G
	}
	Fn4273(m, ac)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = ab
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if bm == bl {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 32
	ad = 20505108
F:
	Fn10116(m, b+128, p, ad)
	a = m.M
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if bn == 1 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+130)))
	bp = 0
	cd = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cd
	bq = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 175
	if bq == 2 {
		ai = 20505124
		goto H
	}
	br = 20505120
	af = b + 88
	bs = 0
	bt = m.G0
	l = bt - 32
	m.G0 = l
	ag = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = bs
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ag
	bu = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bu
	ce = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ce
	bv = *(*int32)(unsafe.Add(a, _consts[150]))
	if bv != 2 {
		goto I
	}
	Fn4273(m, ah)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = ag
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if bx == bw {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = l + 32
	ai = 20505124
H:
	Fn10116(m, b+128, p, ai)
	a = m.M
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if by == 1 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+130)))
	Fn10117(m, b+128, l1)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bA == 1 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U&65535 == 1 {
		o = n
		goto b
	}
	if Z&65535 == 1 {
		o = n
		goto b
	}
	if ae&65535 == 1 {
		o = n
		goto b
	}
	if aj&65535 == 1 {
		o = n
		goto b
	}
	if n != 2 {
		o = n
		goto b
	}
	o = -1
b:
	Fn10118(m, b+48, l2)
	a = m.M
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bB != 1 {
		goto J
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	x = 1
	goto e
K:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aP)
	N = 0
	goto A
y:
	aO = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aO)
	goto d
x:
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = *(*int32)(unsafe.Add(a, _consts[141]))
	if aL == 2 {
		goto M
	}
	Fn8564(m, d+95)
	a = m.M
M:
	aM = *(*int32)(unsafe.Add(a, _consts[142]))
	if aK == aM {
		goto K
	}
	Fn8565(m, d+56, u)
	a = m.M
N:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aN)
	v = d + 56
	b3 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b6
	goto d
L:
	Fn8566(m, d+56)
	a = m.M
	goto N
C:
	Fn8670(m, aU, i+8)
	a = m.M
	goto h
a:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+162)))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+158))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+156)))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+146))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bK
	*(*uint16)(unsafe.Add(a, uint32(l0)+34)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(l0)+30)) = bE
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bG
	*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(l0)+18)) = bI
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bJ)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	x = 1
	goto e
E:
	Fn8670(m, a5, j+8)
	a = m.M
	goto i
G:
	Fn8670(m, bg, k+8)
	a = m.M
	goto j
I:
	Fn8670(m, br, l+8)
	a = m.M
	goto k
J:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	e = Fn12723(m, 112)
	a = m.M
	if e == 0 {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+49)) = uint8(bC)
	if w&255 == 2 {
		goto P
	}
	ak = w
Q:
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bz
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(e)+38)) = bo
	*(*uint16)(unsafe.Add(a, uint32(e)+36)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bd
	*(*uint16)(unsafe.Add(a, uint32(e)+30)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(e)+26)) = a2
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 45
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	x = 0
	goto e
O:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ak = 0
	goto Q
}
func Fn10283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, ax, y, z, A, ay, az, B, u, aA, C, l, aB, aC, D int32
	var aD, aE, aF, aG, aH, o, v, aI, aJ, p, aK, E, n, w, c, F int32
	var G, aL, f, H, I, g, J, K, h, L, N, O, aM, i, d, P int32
	var Q, R, aN, j, e, S, T, U, V, W int32
	var aO, aP, aQ, X, aR, Y, Z, aa, ab, ac, aS, ad, ae, af, ag, ah int64
	var aT, ai, aj, ak, al, am int64
	var aU, an, aV, k, x, q, r, s, ao, t, ap, aq, ar, as, at, au float64
	var av float64
	_ = aL
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if y == 2 {
		goto i
	}
	z = y
j:
	Fn10385(m, b, l2, z&3)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A == -1 {
		goto k
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
b:
	m.G0 = b + 48
	return
i:
	z = ax
	goto j
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch aA {
	default:
	case 1:
		goto l
	case 2:
		C = B
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if u&1 == 0 {
		k = an
		goto m
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l)+8))
	k = aV
m:
	if uint64(base.I64_reinterpret_f64(k)<<1) < 18437736874454810624 {
		goto n
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if aB&1 == 0 {
		goto o
	}
n:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aC == 0 {
		goto p
	}
	x = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	q = base.F64_div(k, x)
	X = base.I64_reinterpret_f64(q)
	D = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if 1074 < uint32(D) {
		aq = q
		goto e
	}
	if 1021 < uint32(D) {
		goto q
	}
	ar = base.F64_mul(q, float64(0))
r:
	if base.F64_gt(base.F64_abs(base.F64_sub(k, base.F64_mul(x, ar))), float64(1e-09)) != 0 {
		goto s
	}
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aD == 0 {
		goto t
	}
	as = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_le(k, as) == 0 {
		goto u
	}
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aE == 0 {
		goto v
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	if base.F64_lt(k, at) == 0 {
		goto w
	}
v:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aF == 0 {
		goto x
	}
	au = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.F64_ge(k, au) == 0 {
		goto y
	}
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aG == 0 {
		goto z
	}
	av = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_gt(k, av) == 0 {
		goto A
	}
z:
	if u&1 != 0 {
		U = l
		goto f
	}
	aH = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	if v == aH {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152]))) = aJ + -1
	n = v
g:
	Fn2197(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = an
	w = n
C:
	if w != 0 {
		U = w
		goto f
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(C)
	goto d
l:
	if B&255 != 0 {
		goto d
	}
	C = 0
	goto c
a:
	if u == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
D:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto b
A:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483646
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483629
	aN = m.G0
	j = aN - 48
	m.G0 = j
	e = Fn12722(m, 72)
	a = m.M
	if e == R {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	T = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	aT = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aT
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = j + 48
	goto a
y:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483646
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483628
	aM = m.G0
	i = aM - 48
	m.G0 = i
	d = Fn12722(m, 72)
	a = m.M
	if d == O {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	Q = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aS
	ad = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = i + 48
	goto a
w:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
L:
	N = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
u:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
M:
	K = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
s:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 1
N:
	I = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
o:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < F {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = F + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	G = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	aR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	aL = 0
	Y = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
e:
	ar = aq
	goto r
q:
	r = base.F64_abs(q)
	s = base.F64_sub(base.F64_add(base.F64_add(r, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), r)
	if base.F64_gt(s, float64(0.5)) == 0 {
		goto P
	}
	t = base.F64_add(base.F64_add(r, s), float64(-1))
h:
	if X < 0 {
		goto Q
	}
	ap = t
R:
	aq = ap
	goto e
P:
	ao = base.F64_add(r, s)
	if base.F64_le(s, float64(-0.5)) == 0 {
		t = ao
		goto h
	}
	t = base.F64_add(ao, float64(1))
	goto h
Q:
	ap = base.F64_neg(t)
	goto R
B:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		aK = Fn4137(m)
		a = m.M
		w = aK
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20182860
	E = *(*int32)(unsafe.Add(a, _consts[158]))
	if 1073741823 < E {
		n = p
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = E + 1
	n = p
	goto g
J:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, ac, d, H, ad, ae, p, u, n, o, af, ag, b, c, f, ah int32
	var ai, aj, ak, I, al, am, an, ao, J, ap, K, aq, ar, as, q, r int32
	var at, z, au, A, av, aw, L, j, e, g, N, O, B, P, Q, ax int32
	var ay, az, aA, aB, C, R, aC, aD, aE, aF, h, v, w, s, aG, S int32
	var T, aH, aI, i, U, k, aJ, aK, aL, aM, aN, V, x, W, aO, l int32
	var D, X, Y, aP, Z, aa, E, F, aQ, aR, aS, aT, aU, G, aV, y int32
	var ab int64
	_ = ah
	t = l1
	ac = m.G0
	d = ac - 32
	m.G0 = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if H != 0 {
		goto w
	}
	y = 1
e:
	m.G0 = d + 32
	return y
k:
	Fn11158(m, c, b, 0, f, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if H == 1 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = ad
	c = ae
y:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	ah = base.B2i32(uint32(f) < uint32(b))
	if uint32(f) < uint32(b) {
		goto z
	}
	if f == b {
		goto l
	}
	goto k
x:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(o) < uint32(n) {
		goto b
	}
	if uint32(p) < uint32(o) {
		goto b
	}
	if n == p {
		goto m
	}
	if n == 0 {
		goto A
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(u+n))))
	if af <= -65 {
		goto b
	}
A:
	if o == p {
		goto m
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(u+o))))
	if ag <= -65 {
		goto b
	}
m:
	if o != n {
		b = p
		c = u
		goto y
	}
	y = 1
	goto e
b:
	Fn11158(m, u, p, n, o, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = d + 8
	switch f + -2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
c:
	q = c
	r = 0
d:
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(r)
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	z = 1
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	A = (at ^ z | base.B2i32(t&65535 != au)) & z
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if av != z {
		goto F
	}
	if A == 0 {
		goto G
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	L = 65535
	if aw&L != t&L {
		goto n
	}
a:
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(A)
	y = 0
	goto e
l:
	if f != 4 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj != 1701603686 {
		goto o
	}
	y = 1
	goto e
z:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if ai < -64 {
		goto k
	}
	goto l
o:
	if uint32(f) < uint32(b) {
		goto H
	}
	if f == b {
		goto f
	}
I:
	Fn11158(m, c, b, 0, f, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if -65 < ak {
		goto f
	}
	goto I
p:
	q = 80
	r = 1
	goto d
C:
	J = 1
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	K = c + 2
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if (ap^29559|(aq^115))&65535 != 0 {
		goto J
	}
	q = 443
	r = J
	goto d
E:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if an^1886680168|(ao^115) != 0 {
		goto c
	}
	q = 443
	r = 1
	goto d
B:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if am == 29559 {
		goto p
	}
	goto c
D:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al != 1886680168 {
		goto c
	}
	goto p
J:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if (ar^29798|(as^112))&65535 != 0 {
		goto c
	}
	q = 21
	r = J
	goto d
g:
	h = b - j
	if b == j {
		w = 1
		goto q
	}
	v = Fn12723(m, h)
	a = m.M
	if v == 0 {
		goto K
	}
	if h == 0 {
		w = v
		goto q
	}
	base.MemoryCopy(m, v, c+j, h)
	w = v
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(b) < uint32(s) {
		goto r
	}
	if s == 0 {
		goto h
	}
	if uint32(b) <= uint32(s) {
		goto h
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c+s))))
	if -65 < aG {
		goto h
	}
	Fn8594(m, 20105404, 97, 20106424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if e == 0 {
		goto j
	}
	if uint32(b) <= uint32(e) {
		goto j
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(c+e))))
	if -65 < aB {
		goto j
	}
	Fn8594(m, 20105147, 89, 20106408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11158(m, c, b, j, b, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c+j))))
	if -65 < aA {
		goto g
	}
	goto s
G:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(e) <= uint32(b) {
		goto M
	}
	N = 0
	O = e
N:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	B = d + 16
	P = 20106408
	Q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax != 1 {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn8618(m, Q, ay, b, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(t)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == 0 {
		goto g
	}
	if uint32(j) < uint32(b) {
		goto L
	}
	if b != j {
		goto s
	}
	goto g
F:
	if A == 0 {
		goto a
	}
	goto n
P:
	if g == 0 {
		goto i
	}
	if uint32(b) <= uint32(g) {
		goto i
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(c+g))))
	if -65 < az {
		goto i
	}
	Fn8594(m, 20105101, 93, 20106408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(g) <= uint32(e) {
		goto P
	}
	N = 1
	O = g
	goto N
O:
	Fn8618(m, 0, Q, b, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	C = b - e
	if e == g {
		goto Q
	}
	if b == e {
		goto t
	}
	if C == 0 {
		goto u
	}
	base.MemoryCopy(m, c+g, c+e, C)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C + g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	R = e - g
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC != 1 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD - R
R:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aE != 1 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF - R
	goto a
Q:
	if b == e {
		goto t
	}
	goto u
r:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4900))<<32 | base.I64_extend_i32_u(d+14)
	S = 16
	T = l0 + S
	aH = Fn8682(m, T, 20107028, 16777337, d+S)
	a = m.M
	if aH == 0 {
		goto S
	}
	aI = m.G0
	i = aI - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 20105892
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + 31
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ab)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ab)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 20106440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	goto r
K:
	Fn8571(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ != 1 {
		goto T
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k - U + aK
T:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL != 1 {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k - U + aM
U:
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(aN-k) < uint32(h) {
		goto V
	}
	if b != j {
		G = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + h
	goto a
v:
	if h == 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, aV+G, w, h)
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G + h
	Fn12726(m, w)
	a = m.M
	goto a
V:
	V = 16
	x = l0 + V
	W = 1
	aO = m.G0
	l = aO - V
	m.G0 = l
	D = h + k
	if uint32(h) <= uint32(D) {
		goto X
	}
	X = 0
	Fn8633(m, X, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = aU
	goto v
X:
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Z = 8
	aa = Y << 1
	if uint32(D) < uint32(aa) {
		goto Z
	}
	E = D
aa:
	if uint32(E) < uint32(Z) {
		goto ab
	}
	F = E
ac:
	Fn12274(m, l+4, Y, aP, F, W, W)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aQ != 1 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	E = aa
	goto aa
ab:
	F = Z
	goto ac
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aT
	m.G0 = l + 16
	goto Y
}
func Fn10497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a0, b, o, a1, a2, a3, a4, F, c, Z, aa, a5, a6, t, a7, u int32
	var v, G, ab, k, ac, a8, H, I, J, K, ad, L, ae, af, a9, ag int32
	var ba, bb, ah, N, ai, p, aj, ak, bc, al, O, bd, am, P, Q, be int32
	var bf, bg, an, ao, ap, aq, h, R, i, q, ar, as, bh, bi, at, bj int32
	var bk, au, S, T, bl, bm, bn, av, aw, bo, bp, ax, ay, bq, w, az int32
	var e, U, aA, aB, br, f, bs, l, bt, x, V, W, aC, aD, bu, bv int32
	var y, aE, aF, bw, z, j, bx, by, aG, A, bz, bA, bB, bC, r, aH int32
	var aI, bD, bE, bF, bG, B, aJ, bH, aK, d, bI, s, C, aL, aM, aN int32
	var D, bJ, bK, g, bL, n, bM, E, X, Y, aO, aP, bN, bO, aQ, aR int32
	var aS, aT, aU, aV, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, aW, aX, aY, aZ, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci int64
	var cj float64
	_ = a9
	a0 = m.G0
	b = a0 - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a1 != 2 {
		goto m
	}
	Fn10563(m, b+40, l2)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a2 == 0 {
		goto n
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aV
	bP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aU
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aT
	bR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aS
	bS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bS
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a3
a:
	m.G0 = b + 160
	return
d:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto f
	}
	Fn2144(m, z)
	a = m.M
f:
	if j != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	D = b + 120
	cb = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ci
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
	goto a
p:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	s = b + 120
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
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
n:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = Fn862(m, bw, z)
	a = m.M
	if j != 0 {
		goto d
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = by + 88
	A = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bx
	if A == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bA = *(*int32)(unsafe.Add(a, _consts[141]))
	if bA == 2 {
		goto t
	}
	bB = 0
	bC = m.G0
	r = bC - 16
	m.G0 = r
	aH = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = bB
	aI = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b + 159
	bD = *(*int32)(unsafe.Add(a, _consts[141]))
	if bD != 2 {
		goto u
	}
	Fn4273(m, aI)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = aH
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if bF == bE {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = r + 16
t:
	bG = *(*int32)(unsafe.Add(a, _consts[142]))
	if bz == bG {
		goto p
	}
	B = b + 120
	aJ = 0
	bH = m.G0
	aK = 48
	d = bH - aK
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aJ)
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bI)
	Fn11411(m, d+36, d+47)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = ca
	m.G0 = d + aK
	goto d
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a4 == -2147483641 {
		goto v
	}
	F = Fn12723(m, 72)
	a = m.M
	if F == 0 {
		goto s
	}
	c = b + 8
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z < 0 {
		goto w
	}
	aa = 3
x:
	switch aa {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
c:
	af = b + 40
	Fn10560(m, af, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	a9 = 0
	bU = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	base.MemoryCopy(m, F, af, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
v:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if uint32(ag) < 2 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = bb
	N = ba
G:
	if N == 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = ah
	aj = N * 24
I:
	ak = b + 40
	bc = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	al = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	O = 0
	if al == O {
		e = O
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)+16))
	am = *(*int32)(unsafe.Add(a, uint32(p)+20))
	P = al << 5
J:
	Q = bc + P
	be = *(*int32)(unsafe.Add(a, uint32(Q+-24)))
	if be != am {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q+-28)))
	bg = Fn12675(m, bf, bd, am)
	a = m.M
	if bg == 0 {
		goto L
	}
K:
	an = P + -32
	if an != 0 {
		P = an
		goto J
	}
	e = O
b:
	*(*int32)(unsafe.Add(a, uint32(ak))) = -1
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = e
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA != -1 {
		goto M
	}
	if U != 0 {
		goto N
	}
	aB = aj + -24
	if aB != 0 {
		p = p + 24
		aj = aB
		goto I
	}
H:
	br = m.G0
	f = br - 96
	m.G0 = f
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bs == -2 {
		goto O
	}
	Fn10607(m, l0, l1, l2)
	a = m.M
P:
	m.G0 = f + 96
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	goto c
h:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8633(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
	if ae < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	goto c
D:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
	if 0 <= ad {
		goto Q
	}
	goto h
C:
	ab = -1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if a8 != ab {
		goto T
	}
	I = ac
	J = ab
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	cj = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cj
	goto c
A:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t != 0 {
		goto U
	}
	G = 4
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bT
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(a5)
	goto c
w:
	aa = Z ^ -2147483648
	goto x
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = t << 2
	v = Fn12722(m, u)
	a = m.M
	if v == 0 {
		goto S
	}
	if u == 0 {
		G = v
		goto j
	}
	base.MemoryCopy(m, v, a7, u)
	G = v
	goto j
T:
	if k == 0 {
		I = 1
		J = 0
		goto i
	}
	H = Fn12722(m, k)
	a = m.M
	if H == 0 {
		goto R
	}
	if k == 0 {
		goto V
	}
	base.MemoryCopy(m, H, ac, k)
V:
	I = H
	J = k
	goto i
F:
	ah = o + 4
	N = ag
	goto G
N:
	Fn10563(m, b+40, U)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bu != 1 {
		goto W
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aZ
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aY
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aX
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aW
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b6
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bv
	goto a
M:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	goto a
L:
	ao = Q + -16
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ap == 0 {
		e = ao
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aq
	R = ao
X:
	i = 0
	q = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if ar < i {
		goto Y
	}
	as = 3
Z:
	switch as + -6 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		e = i
		goto b
	}
ac:
	e = w
	goto b
e:
	az = h + 16
	if az != aq+ap<<4 {
		h = az
		R = w
		goto X
	}
	goto ac
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if uint32(ay) <= uint32(ax+-1) {
		e = i
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = bq + (ay-ax)<<4
	goto e
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if uint32(bo) <= uint32(aw) {
		e = i
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = bp + aw<<4
	goto e
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if bi != 0 {
		e = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if at == 0 {
		e = i
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = at << 5
af:
	T = bj + S
	bl = *(*int32)(unsafe.Add(a, uint32(T+-24)))
	if bl != au {
		goto ag
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T+-28)))
	bn = Fn12675(m, bm, bk, au)
	a = m.M
	if bn == 0 {
		goto ah
	}
ag:
	av = S + -32
	if av != 0 {
		S = av
		goto af
	}
	e = i
	goto b
aa:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bh {
	default:
		e = i
		goto b
	case 1:
		goto ae
	case 2:
		goto ad
	}
Y:
	as = ar ^ -2147483648
	goto Z
ah:
	w = T + -16
	goto e
ai:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if l != 0 {
		goto ak
	}
	V = 1
k:
	W = Fn12722(m, 72)
	a = m.M
	if W == 0 {
		goto ai
	}
	aC = f + 80
	Fn10559(m, aC, l2)
	a = m.M
	aD = f + 8
	Fn10560(m, aD, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -2147483560
	base.MemoryCopy(m, W, aD, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto P
ak:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	x = Fn12722(m, l)
	a = m.M
	if x == 0 {
		goto aj
	}
	if l == 0 {
		V = x
		goto k
	}
	base.MemoryCopy(m, x, bt, l)
	V = x
	goto k
W:
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	Fn10567(m, l0, l1, b+4, l2, l3)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
	goto a
u:
	Fn11406(m, r+4)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aL)
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j == 20198636 {
		goto al
	}
	Fn10567(m, l0, l1, b+4, l2, l3)
	a = m.M
am:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[126]))
	if bN < bO {
		goto an
	}
	Fn8601(m, j)
	a = m.M
	goto a
al:
	bK = m.G0
	g = bK - 96
	m.G0 = g
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bL == -2 {
		goto ao
	}
	Fn10607(m, l0, l1, l2)
	a = m.M
ap:
	m.G0 = g + 96
	goto am
aq:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if n != 0 {
		goto as
	}
	X = 1
l:
	Y = Fn12722(m, 72)
	a = m.M
	if Y == 0 {
		goto aq
	}
	aO = g + 80
	Fn10559(m, aO, l2)
	a = m.M
	aP = g + 8
	Fn10560(m, aP, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -2147483560
	base.MemoryCopy(m, Y, aP, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto ap
as:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	E = Fn12722(m, n)
	a = m.M
	if E == 0 {
		goto ar
	}
	if n == 0 {
		X = E
		goto l
	}
	base.MemoryCopy(m, E, bM, n)
	X = E
	goto l
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
}
func Fn10510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bj, b, bk, at, au, av, bl, bm, aw, K, bn, ax, o, bo, bp, ay int32
	var bq, br, bs, bt, bu, s, L, bv, bw, t, bx, az, p, N, O, c int32
	var aA, aB, by, bz, u, bA, v, w, P, aC, j, aD, bB, Q, R, S int32
	var T, aE, U, aF, aG, bC, V, d, aH, aI, bD, bE, x, bF, y, z int32
	var W, aJ, k, aK, bG, X, Y, Z, aa, aL, ab, aM, aN, ac, e, aO int32
	var aP, bH, bI, A, bJ, B, C, ad, aQ, l, aR, bK, ae, af, ag, ah int32
	var aS, ai, aT, aU, aj, f, aV, aW, bL, bM, D, bN, E, F, ak, aX int32
	var n, aY, bO, al, am, an, ao, aZ, ap, a0, a1, q, bP, g, aq, a2 int32
	var a3, r, bQ, h, ar, a4, a5, a6, a7, a8 int32
	var bR, bS, bT, a9, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc int64
	var cd, ba, ce, i, as, G, H, I, bb, J, bc, bd, be, bf, bg, bh float64
	var bi, cf, cg, ch, ci float64
	_ = bC
	bj = m.G0
	b = bj - 96
	m.G0 = b
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if at == 2 {
		goto y
	}
	au = at
z:
	Fn10583(m, b+8, l2, au&3)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av == -1 {
		goto A
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bm)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
f:
	m.G0 = b + 96
	return
y:
	au = bk
	goto z
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bn {
	default:
	case 1:
		goto B
	case 2:
		ax = aw
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if K&1 == 0 {
		i = ba
		goto C
	}
	ce = *(*float64)(unsafe.Add(a, uint32(o)+8))
	i = ce
C:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto D
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if bo&1 == 0 {
		goto E
	}
D:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bp == 0 {
		goto F
	}
	as = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	G = base.F64_div(i, as)
	a9 = base.I64_reinterpret_f64(G)
	ay = base.I32_wrap_i64(int64(uint64(a9)>>52)) & 2047
	if 1074 < uint32(ay) {
		bd = G
		goto i
	}
	if 1021 < uint32(ay) {
		goto G
	}
	be = base.F64_mul(G, float64(0))
H:
	if base.F64_gt(base.F64_abs(base.F64_sub(i, base.F64_mul(as, be))), float64(1e-09)) != 0 {
		goto I
	}
F:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bq == 0 {
		goto J
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_le(i, bf) == 0 {
		goto K
	}
J:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if br == 0 {
		goto L
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	if base.F64_lt(i, bg) == 0 {
		goto M
	}
L:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bs == 0 {
		goto N
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.F64_ge(i, bh) == 0 {
		goto O
	}
N:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bt == 0 {
		goto P
	}
	bi = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_gt(i, bi) == 0 {
		goto Q
	}
P:
	if K&1 != 0 {
		a6 = o
		goto j
	}
	bu = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	L = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	if L == bu {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152]))) = bw + -1
	p = L
k:
	Fn2197(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = ba
	N = p
S:
	if N != 0 {
		a6 = N
		goto j
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ax)
	goto h
B:
	if aw&255 != 0 {
		goto h
	}
	ax = 0
	goto g
e:
	if K == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
	goto f
T:
	Fn11121(m, 72, 8)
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
	Fn11121(m, 72, 8)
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
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	goto f
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483629
	r = b + 8
	bQ = m.G0
	h = bQ - 96
	m.G0 = h
	ar = Fn12722(m, 72)
	a = m.M
	if ar != 0 {
		goto X
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483628
	q = b + 8
	bP = m.G0
	g = bP - 96
	m.G0 = g
	aq = Fn12722(m, 72)
	a = m.M
	if aq != 0 {
		goto Y
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aj = Fn12723(m, 72)
	a = m.M
	if aj == 0 {
		goto T
	}
	f = b + 80
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aV < 0 {
		goto Z
	}
	aW = 3
aa:
	switch aW {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
a:
	a1 = b + 8
	Fn10560(m, a1, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483627
	base.MemoryCopy(m, aj, a1, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
K:
	ac = Fn12723(m, 72)
	a = m.M
	if ac == 0 {
		goto U
	}
	e = b + 80
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO < 0 {
		goto ai
	}
	aP = 3
aj:
	switch aP {
	default:
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
b:
	aU = b + 8
	Fn10560(m, aU, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483626
	base.MemoryCopy(m, ac, aU, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
I:
	V = Fn12723(m, 72)
	a = m.M
	if V == 0 {
		goto V
	}
	d = b + 80
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aH < 0 {
		goto ar
	}
	aI = 3
as:
	switch aI {
	default:
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	aN = b + 8
	Fn10560(m, aN, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483625
	base.MemoryCopy(m, V, aN, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
E:
	O = Fn12723(m, 72)
	a = m.M
	if O == 0 {
		goto W
	}
	c = b + 80
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aA < 0 {
		goto aA
	}
	aB = 3
aB:
	switch aB {
	default:
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	case 4:
		goto aF
	case 5:
		goto aG
	case 6:
		goto aH
	case 7:
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
d:
	aG = b + 8
	Fn10560(m, aG, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	bC = 0
	bV = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	base.MemoryCopy(m, O, aG, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
i:
	be = bd
	goto H
G:
	H = base.F64_abs(G)
	I = base.F64_sub(base.F64_add(base.F64_add(H, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), H)
	if base.F64_gt(I, float64(0.5)) == 0 {
		goto aJ
	}
	J = base.F64_add(base.F64_add(H, I), float64(-1))
l:
	if a9 < 0 {
		goto aK
	}
	bc = J
aL:
	bd = bc
	goto i
aJ:
	bb = base.F64_add(H, I)
	if base.F64_le(I, float64(-0.5)) == 0 {
		J = bb
		goto l
	}
	J = base.F64_add(bb, float64(1))
	goto l
aK:
	bc = base.F64_neg(J)
	goto aL
R:
	t = Fn2372(m, 16)
	a = m.M
	if t == 0 {
		bx = Fn4137(m)
		a = m.M
		N = bx
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20182860
	az = *(*int32)(unsafe.Add(a, _consts[158]))
	if 1073741823 < az {
		p = t
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = az + 1
	p = t
	goto k
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	goto d
m:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn8633(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aF + 1
	if aF < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	goto d
aH:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
	if 0 <= aE {
		goto aM
	}
	goto m
aG:
	aC = -1
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bB != aC {
		goto aP
	}
	R = aD
	S = aC
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto d
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	cf = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cf
	goto d
aE:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 0 {
		goto aQ
	}
	P = 4
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bU
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(by)
	goto d
aA:
	aB = aA ^ -2147483648
	goto aB
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = u << 2
	w = Fn12722(m, v)
	a = m.M
	if w == 0 {
		goto aO
	}
	if v == 0 {
		P = w
		goto o
	}
	base.MemoryCopy(m, w, bA, v)
	P = w
	goto o
aP:
	if j == 0 {
		R = 1
		S = 0
		goto n
	}
	Q = Fn12722(m, j)
	a = m.M
	if Q == 0 {
		goto aN
	}
	if j == 0 {
		goto aR
	}
	base.MemoryCopy(m, Q, aD, j)
aR:
	R = Q
	S = j
	goto n
aS:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	goto c
p:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8633(m, 4, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
	if aM < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	goto c
ay:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
	if 0 <= aL {
		goto aS
	}
	goto p
ax:
	aJ = -1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bG != aJ {
		goto aV
	}
	Y = aK
	Z = aJ
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	cg = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = cg
	goto c
av:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 0 {
		goto aW
	}
	W = 4
r:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b0
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bD)
	goto c
ar:
	aI = aH ^ -2147483648
	goto as
aW:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = x << 2
	z = Fn12722(m, y)
	a = m.M
	if z == 0 {
		goto aU
	}
	if y == 0 {
		W = z
		goto r
	}
	base.MemoryCopy(m, z, bF, y)
	W = z
	goto r
aV:
	if k == 0 {
		Y = 1
		Z = 0
		goto q
	}
	X = Fn12722(m, k)
	a = m.M
	if X == 0 {
		goto aT
	}
	if k == 0 {
		goto aX
	}
	base.MemoryCopy(m, X, aK, k)
aX:
	Y = X
	Z = k
	goto q
aY:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	goto b
s:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn8633(m, 4, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aT + 1
	if aT < 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	goto b
ap:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aS + 1
	if 0 <= aS {
		goto aY
	}
	goto s
ao:
	aQ = -1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bK != aQ {
		goto a1
	}
	af = aR
	ag = aQ
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	ch = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ch
	goto b
am:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		goto a2
	}
	ad = 4
u:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b1
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bH)
	goto b
ai:
	aP = aO ^ -2147483648
	goto aj
a2:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = A << 2
	C = Fn12722(m, B)
	a = m.M
	if C == 0 {
		goto a0
	}
	if B == 0 {
		ad = C
		goto u
	}
	base.MemoryCopy(m, C, bJ, B)
	ad = C
	goto u
a1:
	if l == 0 {
		af = 1
		ag = 0
		goto t
	}
	ae = Fn12722(m, l)
	a = m.M
	if ae == 0 {
		goto aZ
	}
	if l == 0 {
		goto a3
	}
	base.MemoryCopy(m, ae, aR, l)
a3:
	af = ae
	ag = l
	goto t
a4:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao
	goto a
v:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8633(m, 4, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0 + 1
	if a0 < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	goto a
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ + 1
	if 0 <= aZ {
		goto a4
	}
	goto v
af:
	aX = -1
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bO != aX {
		goto a7
	}
	am = aY
	an = aX
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	ci = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ci
	goto a
ad:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D != 0 {
		goto a8
	}
	ak = 4
x:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b2
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(bL)
	goto a
Z:
	aW = aV ^ -2147483648
	goto aa
a8:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = D << 2
	F = Fn12722(m, E)
	a = m.M
	if F == 0 {
		goto a6
	}
	if E == 0 {
		ak = F
		goto x
	}
	base.MemoryCopy(m, F, bN, E)
	ak = F
	goto x
a7:
	if n == 0 {
		am = 1
		an = 0
		goto w
	}
	al = Fn12722(m, n)
	a = m.M
	if al == 0 {
		goto a5
	}
	if n == 0 {
		goto a9
	}
	base.MemoryCopy(m, al, aY, n)
a9:
	am = al
	an = n
	goto w
Y:
	a2 = g + 80
	Fn10559(m, a2, l2)
	a = m.M
	a3 = g + 8
	Fn10560(m, a3, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = -1
	b3 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = b7
	base.MemoryCopy(m, aq, a3, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = g + 96
	goto e
X:
	a4 = h + 80
	Fn10559(m, a4, l2)
	a = m.M
	a5 = h + 8
	Fn10560(m, a5, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = -1
	b8 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = cc
	base.MemoryCopy(m, ar, a5, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = h + 96
	goto e
}
func Fn10513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, b, at, s, c, P, Q, au, av, i, aw, j, k, t, R, e int32
	var S, ax, u, v, w, x, T, y, U, V, ay, z, l, W, g, X int32
	var h, az, A, aA, aB, Y, B, C, aC, Z, aa, D, aD, aE, n, ab int32
	var aF, aG, E, F, d, ac, ad, aH, aI, o, aJ, p, q, G, ae, f int32
	var af, aK, H, I, J, K, ag, L, ah, ai, aj, N, ak, r, aL, aM int32
	var al, am, an, aN, aO, O, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, ao, ap, aq, ar, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi float64
	_ = ay
	as = m.G0
	b = as - 208
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at == -2147483642 {
		goto l
	}
	s = Fn12723(m, 72)
	a = m.M
	if s == 0 {
		goto m
	}
	c = b + 64
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P < 0 {
		goto n
	}
	Q = 3
o:
	switch Q {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	V = b + 136
	Fn10560(m, V, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	ay = 0
	aR = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	base.MemoryCopy(m, s, V, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 208
	return
w:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(z+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W != 0 {
		goto y
	}
	g = b + 24
	X = 12
	h = b + X
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 19580944
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	az = *(*int32)(unsafe.Add(a, uint32(z+X)))
	Fn10586(m, b, az, l, b+136)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(b)))
	if aX != 1 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	aY = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8633(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	if U < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	goto a
u:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
	if 0 <= T {
		goto A
	}
	goto e
t:
	R = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ax != R {
		goto D
	}
	v = S
	w = R
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	bh = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bh
	goto a
r:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto E
	}
	t = 4
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(au)
	goto a
n:
	Q = P ^ -2147483648
	goto o
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = i << 2
	k = Fn12722(m, j)
	a = m.M
	if k == 0 {
		goto C
	}
	if j == 0 {
		t = k
		goto g
	}
	base.MemoryCopy(m, k, aw, j)
	t = k
	goto g
D:
	if e == 0 {
		v = 1
		w = 0
		goto f
	}
	u = Fn12722(m, e)
	a = m.M
	if u == 0 {
		goto B
	}
	if e == 0 {
		goto F
	}
	base.MemoryCopy(m, u, S, e)
F:
	v = u
	w = e
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	O = b + 112
	bd = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bg
	aP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
	goto b
h:
	aD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	a7 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == 0 {
		goto H
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(n) < uint32(ab) {
		goto I
	}
H:
	Fn8744(m, b+136, b+48, 19581292)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aF == 0 {
		goto J
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ar
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aq
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ap
	ba = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = ao
	bb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bb
	aG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aG
	goto b
y:
	Y = b + 96
	B = 4
	C = Y | B
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 19580944
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W + 8
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = B
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn10587(m, Y, b+136, Z, Z+l<<(uint(B)%32))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aa != -1 {
		goto G
	}
	D = C
	goto h
z:
	if A == -1 {
		D = h
		goto h
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a5
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	goto b
J:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	goto b
I:
	E = Fn12723(m, 4)
	a = m.M
	if E == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1953720652
	F = Fn12723(m, 72)
	a = m.M
	if F == 0 {
		goto w
	}
	d = b + 64
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac < 0 {
		goto K
	}
	ad = 3
L:
	switch ad {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	ai = b + 136
	Fn10560(m, ai, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 19327352857
	base.MemoryCopy(m, F, ai, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		goto T
	}
	N = aj
	ak = n
U:
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[126]))
	if aL < aM {
		goto V
	}
	Fn8601(m, r)
	a = m.M
d:
	an = ak + -1
	if an != 0 {
		N = N + 4
		ak = an
		goto U
	}
T:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aN == 0 {
		goto b
	}
	Fn12726(m, aj)
	a = m.M
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	goto c
i:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8633(m, 4, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
	if ah < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	goto c
R:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
	if 0 <= ag {
		goto W
	}
	goto i
Q:
	ae = -1
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aK != ae {
		goto Z
	}
	I = af
	J = ae
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	bi = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bi
	goto c
O:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != 0 {
		goto aa
	}
	G = 4
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aH)
	goto c
K:
	ad = ac ^ -2147483648
	goto L
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = o << 2
	q = Fn12722(m, p)
	a = m.M
	if q == 0 {
		goto Y
	}
	if p == 0 {
		G = q
		goto k
	}
	base.MemoryCopy(m, q, aJ, p)
	G = q
	goto k
Z:
	if f == 0 {
		I = 1
		J = 0
		goto j
	}
	H = Fn12722(m, f)
	a = m.M
	if H == 0 {
		goto X
	}
	if f == 0 {
		goto ab
	}
	base.MemoryCopy(m, H, af, f)
ab:
	I = H
	J = f
	goto j
V:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
	goto d
}
func Fn10589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var aU, b, aV, aW, aX, aY, aZ, l, p, q, k, B, n, ag, a0, r int32
	var C, ah, a1, a2, D, a3, E, ai, F, a4, a5, f, G, aj, a6, ak int32
	var H, al, a7, a8, a9, ba, bb, c, am, an, bc, bd, s, be, t, u int32
	var I, ao, g, ap, bf, J, K, L, N, aq, O, ar, as, v, bg, P int32
	var bh, bi, h, Q, at, bj, au, R, bk, bl, bm, bn, bo, e, av, w int32
	var bp, bq, d, S, br, aw, ax, bs, x, bt, bu, bv, T, ay, az, bw int32
	var bx, aA, o, by, y, bz, i, U, aB, V, aC, bA, aD, W, X, bB int32
	var bC, bD, bE, bF, Y, aE, bG, Z, aa, aF, aG, aH, ab, bH, j, ac int32
	var aI, bI, aJ, ad, bJ, bK, bL, bM, bN, aK, z, aL, A, aM, aN, aO int32
	var aP, aQ, aR, bO, ae, af, aS int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aT int64
	var ci float64
	_ = bg
	aU = m.G0
	b = aU - 192
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l9)))
	aX = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(l9)+20))
	l = b + 136
	p = b + 176
	q = l7
	k = aX
	B = aY
	n = aZ
r:
	ag = n + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+20)) = ag
	a0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if a0 != -1 {
		D = B
		goto f
	}
	r = B + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = r
	if k == aV {
		D = r
		goto f
	}
	C = k + 16
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = C
	ah = 8
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn10249(m, b+ah, a1+ah, k, l4)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch a2 + 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	case 3:
		goto u
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
b:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
c:
	aS = q + 4
	if aS != l7+l8<<2 {
		q = aS
		k = ae
		B = af
		n = ag
		goto r
	}
	goto e
g:
	bO = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bO == 0 {
		ae = aQ
		af = aR
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
h:
	if l11 == 0 {
		ae = k
		af = D
		goto c
	}
	aQ = k
	aR = D
	goto g
d:
	if l11 != 0 {
		aQ = C
		aR = r
		goto g
	}
	ae = C
	af = r
	goto c
u:
	Fn9637(m, b+8)
	a = m.M
	goto d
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
t:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = *(*int32)(unsafe.Add(a, uint32(l6)))
	y = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(o) <= uint32(by-y) {
		goto x
	}
	bz = m.G0
	i = bz - 16
	m.G0 = i
	U = o + y
	if uint32(o) <= uint32(U) {
		goto y
	}
	aB = 0
	Fn8633(m, aB, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	w = b + 120
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = m.G0
	d = bq - 96
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l5)))
	if S != br {
		goto z
	}
	Fn8791(m, l5)
	a = m.M
z:
	aw = 1
	ax = S + aw
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(bs+S<<2))) = bp
	if l1 != aw {
		goto A
	}
	if uint32(l2) < uint32(ax) {
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(w))) = -1
C:
	m.G0 = d + 96
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == -1 {
		goto d
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	goto b
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn10591(m, b+120, a3+8, 1, n, l4)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai != -1 {
		bP = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bP
		bQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bQ
		bR = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bR
		bS = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
		*(*int32)(unsafe.Add(a, uint32(l0))) = ai
		goto b
	}
	if E == 0 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if F != a4 {
		goto i
	}
	a5 = m.G0
	f = a5 - 16
	m.G0 = f
	G = 4
	aj = *(*int32)(unsafe.Add(a, uint32(l5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ak = aj << 1
	if uint32(G) < uint32(ak) {
		goto E
	}
	H = G
F:
	al = 4
	Fn11412(m, f+G, aj, a6, H, al, al)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a7 != 1 {
		goto G
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, a8, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c = b + 48
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	if am < 0 {
		goto H
	}
	an = 3
I:
	switch an {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	as = 48
	Fn10560(m, b+8, b+as)
	a = m.M
	v = Fn12723(m, as)
	a = m.M
	if v == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(n)
	bg = 0
	bU = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(l))) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	P = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l6)))
	if P != bh {
		goto j
	}
	bi = m.G0
	h = bi - 16
	m.G0 = h
	Q = 4
	at = *(*int32)(unsafe.Add(a, uint32(l6)))
	bj = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	au = at << 1
	if uint32(Q) < uint32(au) {
		goto Q
	}
	R = Q
R:
	Fn8635(m, h+Q, at, bj, R, 8, 72)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bk != 1 {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bl, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = F + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(bb+F<<2))) = E
	goto h
E:
	H = ak
	goto F
G:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = H
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ba
	m.G0 = f + 16
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8633(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8633(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
	if ar < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	goto a
O:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
	if 0 <= aq {
		goto T
	}
	goto k
N:
	ao = -1
	g = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if bf != ao {
		goto W
	}
	K = ap
	L = ao
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	ci = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ci
	goto a
L:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s != 0 {
		goto X
	}
	I = 4
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bT
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bc)
	goto a
H:
	an = am ^ -2147483648
	goto I
X:
	be = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = s << 2
	u = Fn12722(m, t)
	a = m.M
	if u == 0 {
		goto V
	}
	if t == 0 {
		I = u
		goto m
	}
	base.MemoryCopy(m, u, be, t)
	I = u
	goto m
W:
	if g == 0 {
		K = 1
		L = 0
		goto l
	}
	J = Fn12722(m, g)
	a = m.M
	if J == 0 {
		goto U
	}
	if g == 0 {
		goto Y
	}
	base.MemoryCopy(m, J, ap, g)
Y:
	K = J
	L = g
	goto l
j:
	bo = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	e = bo + P*72
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = b7
	av = 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = P + av
	goto h
Q:
	R = au
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = R
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bn
	m.G0 = h + 16
	goto j
Z:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x = Fn12722(m, 5)
	a = m.M
	if x == 0 {
		goto aa
	}
	bt = 0
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	T = Fn12722(m, 72)
	a = m.M
	if T == bt {
		goto Z
	}
	ay = d + 80
	Fn10559(m, ay, l3)
	a = m.M
	az = d + 8
	Fn10560(m, az, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l10
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 6442450970
	base.MemoryCopy(m, T, az, int32(72))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967296
	goto C
n:
	if bx != 0 {
		Fn12726(m, aA)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = aP
	goto d
o:
	aE = 72
	bG = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aT = base.I64_extend_i32_u(n)
	Z = aA
	aa = bG + Y*aE
	aF = Y
	aG = o * aE
ab:
	base.MemoryCopy(m, b+120, Z, int32(72))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aH == -1 {
		goto ac
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ab != aH {
		goto p
	}
	bH = m.G0
	j = bH - 16
	m.G0 = j
	ac = 4
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = aI << 1
	if uint32(ac) < uint32(aJ) {
		goto ad
	}
	ad = ac
ae:
	Fn8635(m, j+ac, aI, bI, ad, 8, 16)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bJ != 1 {
		goto af
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bK, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if o == 0 {
		aP = y
		goto n
	}
	Y = y
	goto o
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Y = bF
	goto o
y:
	V = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l6)))
	bA = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aD = aC << 1
	if uint32(U) < uint32(aD) {
		goto ah
	}
	W = U
ai:
	if uint32(W) < uint32(V) {
		goto aj
	}
	X = W
ak:
	Fn8635(m, i+V, aC, bA, X, 8, 72)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bB != 1 {
		goto al
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bC, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	W = aD
	goto ai
aj:
	X = V
	goto ak
al:
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = X
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bE
	m.G0 = i + 16
	goto ag
am:
	aP = aN
	goto n
q:
	A = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = b + 48
	base.MemoryCopy(m, aM, b+120, A)
	base.MemoryCopy(m, aa, aM, A)
	aN = aF + 1
	aO = aG + -72
	if aO != 0 {
		Z = Z + A
		aa = aa + A
		aF = aN
		aG = aO
		goto ab
	}
	goto am
ac:
	z = Fn12723(m, 48)
	a = m.M
	if z == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	aL = 1
	goto q
p:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aK = bN + ab<<4
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aK))) = 2
	aL = ab + 1
	goto q
ad:
	ad = aJ
	goto ae
af:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bM
	m.G0 = j + 16
	goto p
}
func Fn10848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, b, y, av, aw, z, u, ax, A, l, ay, az, B, aA, aB, aC int32
	var aD, aE, o, v, aF, aG, p, aH, C, n, w, c, D, E, aI, f int32
	var F, G, g, H, I, h, J, K, L, aJ, i, d, N, O, P, aK int32
	var j, e, Q, R, S, T, U int32
	var aL, aM, aN, V, aO, W, X, Y, Z, aa, aP, ab, ac, ad, ae, af int64
	var aQ, ag, ah, ai, aj, ak int64
	var aR, al, aS, k, x, q, r, s, am, t, an, ao, ap, aq, ar, as float64
	var at float64
	_ = aI
	au = m.G0
	b = au - 48
	m.G0 = b
	Fn10906(m, b, l2, l3)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == -1 {
		goto i
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
b:
	m.G0 = b + 48
	return
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch ax {
	default:
	case 1:
		goto j
	case 2:
		A = z
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if u&1 == 0 {
		k = al
		goto k
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l)+8))
	k = aS
k:
	if uint64(base.I64_reinterpret_f64(k)<<1) < 18437736874454810624 {
		goto l
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if ay&1 == 0 {
		goto m
	}
l:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if az == 0 {
		goto n
	}
	x = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	q = base.F64_div(k, x)
	V = base.I64_reinterpret_f64(q)
	B = base.I32_wrap_i64(int64(uint64(V)>>52)) & 2047
	if 1074 < uint32(B) {
		ao = q
		goto e
	}
	if 1021 < uint32(B) {
		goto o
	}
	ap = base.F64_mul(q, float64(0))
p:
	if base.F64_gt(base.F64_abs(base.F64_sub(k, base.F64_mul(x, ap))), float64(1e-09)) != 0 {
		goto q
	}
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aA == 0 {
		goto r
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_le(k, aq) == 0 {
		goto s
	}
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aB == 0 {
		goto t
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	if base.F64_lt(k, ar) == 0 {
		goto u
	}
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aC == 0 {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.F64_ge(k, as) == 0 {
		goto w
	}
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aD == 0 {
		goto x
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_gt(k, at) == 0 {
		goto y
	}
x:
	if u&1 != 0 {
		S = l
		goto f
	}
	aE = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	if v == aE {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152]))) = aG + -1
	n = v
g:
	Fn2197(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = al
	w = n
A:
	if w != 0 {
		S = w
		goto f
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(A)
	goto d
j:
	if z&255 != 0 {
		goto d
	}
	A = 0
	goto c
a:
	if u == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
B:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	goto b
y:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483646
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483629
	aK = m.G0
	j = aK - 48
	m.G0 = j
	e = Fn12722(m, 72)
	a = m.M
	if e == P {
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	R = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	aQ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aQ
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = j + 48
	goto a
w:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483646
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483628
	aJ = m.G0
	i = aJ - 48
	m.G0 = i
	d = Fn12722(m, 72)
	a = m.M
	if d == L {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	O = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	aP = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aP
	ab = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = i + 48
	goto a
u:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J + 1
J:
	K = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
s:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = H + 1
K:
	I = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
q:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + 1
L:
	G = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
m:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto E
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < D {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = D + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	E = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	aO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aO
	aI = 0
	W = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = W
	X = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
e:
	ap = ao
	goto p
o:
	r = base.F64_abs(q)
	s = base.F64_sub(base.F64_add(base.F64_add(r, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), r)
	if base.F64_gt(s, float64(0.5)) == 0 {
		goto N
	}
	t = base.F64_add(base.F64_add(r, s), float64(-1))
h:
	if V < 0 {
		goto O
	}
	an = t
P:
	ao = an
	goto e
N:
	am = base.F64_add(r, s)
	if base.F64_le(s, float64(-0.5)) == 0 {
		t = am
		goto h
	}
	t = base.F64_add(am, float64(1))
	goto h
O:
	an = base.F64_neg(t)
	goto P
z:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		aH = Fn4137(m)
		a = m.M
		w = aH
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20182860
	C = *(*int32)(unsafe.Add(a, _consts[158]))
	if 1073741823 < C {
		n = p
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = C + 1
	n = p
	goto g
H:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bG, c, j, U, V, bH, o, f, W, bI, v, X, w, bJ, Y, bK int32
	var Z, aa, ab, bL, ac, bM, ad, ae, af, ag, ah, bN, ai, aj, ak, al int32
	var am, an, ao, C, ap, D, aq, ar, bO, bP, as, at, E, au, av, g int32
	var h, i, bQ, bR, F, x, bS, aw, ax, ay, az, aA, aB, aC, p, aD int32
	var s, G, bT, aE, bU, H, I, aF, bV, aG, aH, aI, aJ, aK, J, K int32
	var bW, aL, aM, aN, aO, aP, aQ, y, t, bX, aR, z, aS, bY, bZ, aT int32
	var aU, aV, aW, A, aX, b0, b1, L, aY, N, b2, b3, b4, b5, aZ, a0 int32
	var b, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, d, e, b6, b7 int32
	var b8, b9, ca, k, bc, cb, cc, n, bd, be, O, cd, bf int32
	var ce, bg, bh, bi, bj, bk, cf, cg, ch, bl, bm, bn, bo, q, B, bp int64
	var u, bq, P, br, bs, bt, bu, ci, bv, bw, l, Q, cj, bx, by, bz int64
	var R, r, bA, bB, ck, bC, S, cl, cm, bD, bE, T, bF int64
	_, _ = bH, bU
	bG = m.G0
	c = bG - 64
	m.G0 = c
	if l1 != 1 {
		goto p
	}
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = U + 1
r:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	V = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	ce = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ce
	bH = 0
	bg = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = c + 64
	return
f:
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bf = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32(O) >> (uint(bf) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O << (uint(bf) % 32)
	goto d
c:
	bc = k & 255
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[181]))))
	cc = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[182])))
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bd {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bd + 1
t:
	be = -1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = be
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cb
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cc
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
g:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = bT + -48
	if 9 < uint32(aE&255) {
		k = p
		goto c
	}
	bl = base.I64_extend_i32_u(aE) & 255
	bU = base.B2i32(17 < uint32(s))
	if 17 < uint32(s) {
		goto u
	}
	H = s
v:
	if H == 0 {
		bo = bl
		goto w
	}
	I = G
	aF = H
	bm = bl
x:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aG = bV + -48
	if 9 < uint32(aG&255) {
		k = p
		goto c
	}
	bn = bm*10 + base.I64_extend_i32_u(aG)&255
	aH = aF + -1
	if aH != 0 {
		I = I + 1
		aF = aH
		bm = bn
		goto x
	}
	bo = bn
w:
	if 17 < uint32(s) {
		goto y
	}
	aI = 1
z:
	aJ = s + -18
	if uint32(s) < uint32(aJ) {
		goto A
	}
	aK = aJ
B:
	J = aK
	K = aI
	q = bo
C:
	if J == 0 {
		goto D
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aL = bW + -48
	if 9 < uint32(aL&255) {
		k = p
		goto c
	}
	B = 0
	bp = 10
	u = 32
	bq = int64(uint64(q) >> (uint(u) % 64))
	P = 4294967295
	br = q & P
	bs = bp * br
	bt = int64(uint64(bs)>>(uint(u)%64)) + bp*bq
	bu = bt&P + B*br
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B*q + B + B*bq + int64(uint64(bt)>>(uint(u)%64)) + int64(uint64(bu)>>(uint(u)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bu<<(uint(u)%64) | bs&P
	ci = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ci != 0 {
		k = p
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(c)))
	bw = bv + base.I64_extend_i32_u(aL)&255
	if uint64(bv) <= uint64(bw) {
		J = J + -1
		K = K + 1
		q = bw
		goto C
	}
	k = p
	goto c
h:
	aC = ay
	p = az
	aD = 0
	s = aA
	G = aB
	goto g
i:
	ay = f
	az = ax
	aA = o + -1
	aB = f + 1
	goto h
q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn9641(m, c+16, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W != -1 {
		bI = *(*int32)(unsafe.Add(a, uint32(c)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bI
		cf = *(*int64)(unsafe.Add(a, uint32(c)+44))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(c)+36))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(c)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ch
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l0))) = W
		goto d
	}
	v = c + 16
	if 10 <= uint32(o) {
		goto E
	}
	X = 1
	g = X
	h = 0
	i = X
b:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(v+g))) = uint8(h)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bQ != 0 {
		goto F
	}
	if 10 < uint32(o) {
		x = 1
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+18))
	O = bR
	goto f
E:
	w = 5
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = (bJ + -48) & 255
	if !(uint32(Y) <= 9) {
		g = 1
		h = w
		i = 1
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	Z = bK + -48
	if !(uint32(Z&255) <= 9) {
		g = 1
		h = w
		i = 1
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if !(uint32((aa+-48)&255) <= 9) {
		g = 1
		h = w
		i = 1
		goto b
	}
	ab = 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ac = bL + -48
	if 9 < uint32(ac&255) {
		g = ab
		h = w
		i = ab
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bM != 45 {
		g = 1
		h = 3
		i = 1
		goto b
	}
	ad = 6
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if !(uint32((ae+-48)&255) <= 9) {
		g = 1
		h = ad
		i = 1
		goto b
	}
	af = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if 9 < uint32((ag+-48)&255) {
		g = af
		h = ad
		i = af
		goto b
	}
	ah = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if bN != 45 {
		g = ah
		h = 3
		i = ah
		goto b
	}
	ai = 7
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if !(uint32((aj+-48)&255) <= 9) {
		g = 1
		h = ai
		i = 1
		goto b
	}
	ak = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if 9 < uint32((al+-48)&255) {
		g = ak
		h = ai
		i = ak
		goto b
	}
	am = 1
	an = 20
	ao = ae*10 + ag + -16
	C = ao & 255
	if !(uint32(C) <= 12) {
		g = am
		h = an
		i = 1
		goto b
	}
	ap = 255
	D = Z&ap*100 + Y*1000 + (aa*10+32)&254 + ac&ap
	aq = int32(1) << (uint(C) % 32)
	if aq&5546 != 0 {
		E = 31
		goto k
	}
	if aq&2640 != 0 {
		goto G
	}
	if C != 2 {
		g = am
		h = an
		i = 1
		goto b
	}
	ar = D & 65535
	bO = base.I32_rem_u_s(ar, int32(100))
	if bO == 0 {
		goto H
	}
	as = D & 3
I:
	if as != 0 {
		goto J
	}
	at = 29
K:
	E = at
k:
	au = al + aj*10
	if uint32((au+-17)&255) < uint32(E) {
		goto L
	}
	av = 1
	g = av
	h = 21
	i = av
	goto b
H:
	bP = base.I32_rem_u_s(ar, int32(400))
	as = bP
	goto I
G:
	E = 30
	goto k
J:
	at = 28
	goto K
L:
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(ao)
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(D)
	g = 5
	h = au + -16
	i = 0
	goto b
j:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bS + -43 {
	case 0:
		goto M
	default:
		ax = x
		goto i
	case 2:
		goto N
	}
F:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if 1 < uint32(o) {
		x = F
		goto j
	}
	if o == 0 {
		k = F
		goto c
	}
	ax = F
	goto i
M:
	ay = f + 1
	az = x
	aA = o + -2
	aB = f + 2
	goto h
N:
	aw = 1
	aC = f + aw
	p = x
	aD = aw
	s = o + -2
	G = f + 2
	goto g
u:
	H = 18
	goto v
y:
	aI = G + 18
	goto z
A:
	aK = 0
	goto B
D:
	if aD != 0 {
		goto O
	}
	if 0 <= q {
		l = q
		goto l
	}
	k = p
	goto c
l:
	aM = l3 & 255
	switch aM {
	default:
		y = aM
		r = l
	case 1:
		goto P
	case 2:
		goto Q
	}
e:
	t = c + 16
	if r < -62167219200 {
		goto R
	}
	if 253402300799 < r {
		goto S
	}
	bA = r + 62167219200
	bB = base.I64_div_u_s(bA, int64(31536000))
	ck = base.I64_div_u_s(bA, int64(86400))
	if r < -62135683200 {
		bD = 0
		goto T
	}
	bC = -1
	S = bB + bC
	cl = base.I64_div_u_s(S, int64(100))
	cm = base.I64_div_u_s(S, int64(400))
	bD = int64(uint64(S)>>2) - cl + cm ^ bC
T:
	bX = base.I32_rem_u_s(base.I32_wrap_i64(ck), int32(365))
	aR = base.I32_wrap_i64(bD + base.I64_extend_i32_u(bX))
	z = base.I32_wrap_i64(bB)
	aS = z & 65535
	bY = base.I32_rem_u_s(aS, int32(100))
	if bY == 0 {
		goto U
	}
	aT = z & 3
V:
	aU = aR + 1
	if 32767 <= uint32(aR&65535) {
		goto W
	}
	aZ = base.B2i32(aT == 0)
	a0 = z
	b = aU
X:
	if aZ != 0 {
		goto Y
	}
	a1 = b & 65535
	if uint32(a1) < 32 {
		goto Z
	}
	if uint32(a1) < 60 {
		goto aa
	}
	a2 = b & 65535
	if uint32(a2) < 91 {
		goto ab
	}
	if uint32(a2) < 121 {
		goto ac
	}
	a3 = b & 65535
	if uint32(a3) < 152 {
		goto ad
	}
	if uint32(a3) < 182 {
		goto ae
	}
	a4 = b & 65535
	if uint32(a4) < 213 {
		goto af
	}
	if uint32(a4) < 244 {
		goto ag
	}
	a5 = b & 65535
	if uint32(a5) < 274 {
		goto ah
	}
	if uint32(a5) < 305 {
		goto ai
	}
	if uint32(b&65535) < 335 {
		goto aj
	}
	d = 786432
	e = b + -78
a:
	bE = 86400
	T = base.I64_rem_s(r, bE)
	if T < 0 {
		goto ak
	}
	bF = T
al:
	*(*uint32)(unsafe.Add(a, uint32(t)+8)) = uint32(bF)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e<<24 | d | a0&65535
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b6)
m:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if b7 != 1 {
		goto am
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	k = b8
	goto c
O:
	if 9223372036854775808 < uint64(q) {
		k = p
		goto c
	}
	l = 0 - q
	goto l
Q:
	if -1 < l {
		bx = l
		goto n
	}
	if l != int64(-9223372036854775807-1) {
		goto an
	}
	k = 37
	goto c
P:
	Q = base.I64_rem_s(l, int64(1000))
	aN = base.I32_wrap_i64(Q) * 1000
	if Q < 0 {
		goto ao
	}
	aO = aN
ap:
	cj = base.I64_div_s(l, int64(1000))
	y = aO
	r = Q>>63 + cj
	goto e
ao:
	aO = aN + 1000000
	goto ap
n:
	if uint64(bx) < 20000000001 {
		y = 0
		r = l
		goto e
	}
	by = 1000
	bz = base.I64_div_s(l, by)
	R = l - bz*by
	aP = base.I32_wrap_i64(R) * 1000
	if R < 0 {
		goto aq
	}
	aQ = aP
ar:
	y = aQ
	r = R>>63 + bz
	goto e
an:
	bx = 0 - l
	goto n
aq:
	aQ = aP + 1000000
	goto ar
S:
	b4 = 38
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(b4)
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b5)
	goto m
R:
	b2 = 37
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(b2)
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b3)
	goto m
U:
	bZ = base.I32_rem_u_s(aS, int32(400))
	aT = bZ
	goto V
W:
	aV = z
	aW = aU
as:
	A = aV + -1
	aX = A & 65535
	b0 = base.I32_rem_u_s(aX, int32(100))
	if b0 == 0 {
		goto at
	}
	L = A & 3
au:
	if L != 0 {
		goto av
	}
	aY = 366
aw:
	N = base.I32_extend16_s(aY + aW)
	if N < 1 {
		aV = A
		aW = N
		goto as
	}
	aZ = base.B2i32(L == 0)
	a0 = A
	b = N
	goto X
at:
	b1 = base.I32_rem_u_s(aX, int32(400))
	L = b1
	goto au
av:
	aY = 365
	goto aw
ax:
	d = 655360
	e = b + -18
	goto a
ay:
	d = 589824
	e = b + 12
	goto a
az:
	d = 524288
	e = b + 43
	goto a
aA:
	d = 458752
	e = b + 74
	goto a
aB:
	d = 393216
	e = b + 104
	goto a
aC:
	d = 327680
	e = b + -121
	goto a
aD:
	d = 262144
	e = b + -91
	goto a
aE:
	d = 196608
	e = b + -60
	goto a
aF:
	d = 131072
	e = b + -31
	goto a
aG:
	d = 65536
	e = b
	goto a
ai:
	d = 655360
	e = b + -17
	goto a
ah:
	d = 589824
	e = b + 13
	goto a
ag:
	d = 524288
	e = b + 44
	goto a
af:
	d = 458752
	e = b + 75
	goto a
ae:
	d = 393216
	e = b + 105
	goto a
ad:
	d = 327680
	e = b + -120
	goto a
ac:
	d = 262144
	e = b + -90
	goto a
ab:
	d = 196608
	e = b + -59
	goto a
aa:
	d = 131072
	e = b + -31
	goto a
Z:
	d = 65536
	e = b
	goto a
o:
	d = 720896
	e = bb
	goto a
Y:
	a6 = b & 65535
	if uint32(a6) < 32 {
		goto aG
	}
	if uint32(a6) < 61 {
		goto aF
	}
	a7 = b & 65535
	if uint32(a7) < 92 {
		goto aE
	}
	if uint32(a7) < 122 {
		goto aD
	}
	a8 = b & 65535
	if uint32(a8) < 153 {
		goto aC
	}
	if uint32(a8) < 183 {
		goto aB
	}
	a9 = b & 65535
	if uint32(a9) < 214 {
		goto aA
	}
	if uint32(a9) < 245 {
		goto az
	}
	ba = b & 65535
	if uint32(ba) < 275 {
		goto ay
	}
	if uint32(ba) < 306 {
		goto ax
	}
	if uint32(b&65535) < 336 {
		goto aH
	}
	d = 786432
	e = b + -79
	goto a
aj:
	bb = b + -48
	goto o
aH:
	bb = b + -49
	goto o
ak:
	bF = T + bE
	goto al
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b9|y == 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(c)+20))
		O = ca
		goto f
	}
	k = 4
	goto c
s:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bM, b, bN, bO, d, k, o, bP, bQ, q, bR, bS, Y, Z, bT, aa int32
	var au, av, aw, ax, G, bU, g, bV, bW, r, v, w, bX, ay, az, aA int32
	var ab, ac, x, y, bY, aB, aC, aD, aE, aF, aG, aH, bZ, aI, b0, aJ int32
	var b1, aK, aL, H, I, J, aM, aN, z, ad, aO, K, b2, h, b3, b4 int32
	var s, A, B, b5, aP, aQ, aR, ae, af, C, D, b6, aS, aT, aU, aV int32
	var aW, aX, aY, b7, aZ, b8, a0, b9, a1, a2, L, N, ca, O, a3, a4 int32
	var cb, p, ag, a5, ah, a6, cc, a7, ai, aj, cd, ce, cf, cg, ch, ak int32
	var a8, ci, cj, c, P, j, ck, cl, a9, al, am, ba, bb, bc, bd, Q int32
	var R, cm, cn, be, i, bf, bg, bh, co, bi, bj, bk, bl, bm, an, bn int32
	var cp, bo, cq, f, bp, S, E, cr, cs, bq, br, T, ao, l, ap, U int32
	var n, ct, cu, bs, cv, bt, aq, cw, cx, V, cy, cz, bu, W, cA, cB int32
	var cC, cD, t, bv, bw, cE, cF, cG, cH, bx, cI, by, e, cJ, u, X int32
	var bz, bA, bB, ar, bC, bD, as, bE, at, bF, bG, bH, cK, F, bI, bJ int32
	var bK, cL, cM, bL, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bN == 1 {
		goto v
	}
	Y = 0
	Z = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	au = 0
	if aa != 0 {
		goto w
	}
	av = au
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	aw = 1
	if aa != 0 {
		goto y
	}
	ax = aw
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 143
	G = b + 36
	bU = m.G0
	g = bU - 48
	m.G0 = g
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	r = bV
	v = bW
A:
	if v != 0 {
		goto B
	}
	I = 0
e:
	m.G0 = g + 48
	if I != 0 {
		goto C
	}
	c = au
	P = aw
	j = 4
D:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if cN != 1 {
		goto E
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	ck = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c == 0 {
		goto F
	}
	a9 = c
	al = j
G:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bb
	if bb != 0 {
		goto f
	}
	Fn2144(m, am)
	a = m.M
f:
	bc = a9 + -1
	if bc != 0 {
		a9 = bc
		al = al + 4
		goto G
	}
F:
	if P == 0 {
		Fn12726(m, j)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cl
	cR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
H:
	m.G0 = b + 144
	return
v:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = bO + 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bP != 0 {
		goto I
	}
	if d == 0 {
		goto b
	}
	if uint32(d) < uint32(k) {
		goto J
	}
	if k == d {
		goto b
	}
K:
	Fn8634(m, o, k, d, k, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(q) < uint32(d) {
		goto a
	}
	if uint32(k) < uint32(q) {
		goto a
	}
	if k == d {
		goto g
	}
	if d == 0 {
		goto L
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(o+d))))
	if bR <= -65 {
		goto a
	}
L:
	if q == k {
		goto g
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(o+q))))
	if bS <= -65 {
		goto a
	}
g:
	Y = o + d
	Z = q - d
	goto d
b:
	Y = o + d
	Z = k - d
	goto d
J:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(o+d))))
	if bQ < -64 {
		goto K
	}
	goto b
a:
	Fn8634(m, o, k, d, q, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = bT
	goto x
y:
	ax = aa
	goto z
M:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	goto H
c:
	if P == 0 {
		Fn12726(m, j)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	bJ = 0
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	if c == S {
		goto c
	}
	cK = m.G0
	F = cK - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b + 52
	bI = 20102848
	Fn9160(m, 0, F+8, bI, F+12, bI, 19759108, 205, 19581292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	J = Fn12723(m, 16)
	a = m.M
	if J == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	cL = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	z = aM
	ad = aN
	aO = J
Q:
	K = b + 64
	b2 = m.G0
	h = b2 - 48
	m.G0 = h
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	s = b3
	A = b4
R:
	if A != 0 {
		goto S
	}
	N = 0
i:
	m.G0 = h + 48
	if N == 0 {
		goto T
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z != ca {
		ak = aO
		goto j
	}
	O = b + 52
	a3 = 1
	a4 = 4
	cb = m.G0
	p = cb - 16
	m.G0 = p
	ag = a3 + z
	if uint32(a3) <= uint32(ag) {
		goto U
	}
	a5 = 0
	Fn8633(m, a5, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	y = 0
Z:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(r+y))))
	if bY == 61 {
		goto aa
	}
	aB = 1
	aC = y + aB
	if x != aC {
		y = aC
		goto Z
	}
	aE = 0
	aF = aB
	aG = x
ab:
	Fn10973(m, g+36, r, aG)
	a = m.M
	Fn10973(m, g+20, aF, aE)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(g)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bK
	aH = base.I32_wrap_i64(bK)
	if aH != -2 {
		goto ac
	}
	I = 0
	goto e
B:
	w = 0
ad:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r+w))))
	if bX == 38 {
		goto ae
	}
	ay = 1
	az = w + ay
	if v != az {
		w = az
		goto ad
	}
	ab = ay
	ac = 0
	x = v
af:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(G))) = ab
	if x == 0 {
		r = ab
		v = ac
		goto A
	}
	goto Y
ae:
	aA = w + 1
	ab = r + aA
	ac = v - aA
	x = w
	goto af
aa:
	aD = y + 1
	aE = x - aD
	aF = r + aD
	aG = y
	goto ab
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aK = Fn3049(m, aJ, b1)
	a = m.M
	if aK == 0 {
		goto X
	}
	if aH < 1 {
		goto ag
	}
	Fn12725(m, aJ)
	a = m.M
ag:
	aL = Fn3049(m, aI, b0)
	a = m.M
	if aL == 0 {
		goto W
	}
	if bZ < 1 {
		goto ah
	}
	Fn12725(m, aI)
	a = m.M
ah:
	H = Fn2567(m, 2)
	a = m.M
	if H == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aK
	I = H
	goto e
T:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = z
	P = base.B2i32(ci == 0)
	j = cj
	goto D
ai:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	D = 0
am:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+D))))
	if b6 == 61 {
		goto an
	}
	aS = 1
	aT = D + aS
	if C != aT {
		D = aT
		goto am
	}
	aV = 0
	aW = aS
	aX = C
ao:
	Fn10973(m, h+36, s, aX)
	a = m.M
	Fn10973(m, h+20, aW, aV)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(h)+36))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bL
	aY = base.I32_wrap_i64(bL)
	if aY != -2 {
		goto ap
	}
	N = 0
	goto i
S:
	B = 0
aq:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+B))))
	if b5 == 38 {
		goto ar
	}
	aP = 1
	aQ = B + aP
	if A != aQ {
		B = aQ
		goto aq
	}
	ae = aP
	af = 0
	C = A
as:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K))) = ae
	if C == 0 {
		s = ae
		A = af
		goto R
	}
	goto al
ar:
	aR = B + 1
	ae = s + aR
	af = A - aR
	C = B
	goto as
an:
	aU = D + 1
	aV = C - aU
	aW = s + aU
	aX = D
	goto ao
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	a1 = Fn3049(m, a0, b9)
	a = m.M
	if a1 == 0 {
		goto ak
	}
	if aY < 1 {
		goto at
	}
	Fn12725(m, a0)
	a = m.M
at:
	a2 = Fn3049(m, aZ, b8)
	a = m.M
	if a2 == 0 {
		goto aj
	}
	if b7 < 1 {
		goto au
	}
	Fn12725(m, aZ)
	a = m.M
au:
	L = Fn2567(m, 2)
	a = m.M
	if L == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = a1
	N = L
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(ak+ad))) = N
	a8 = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	z = a8
	ad = ad + 4
	aO = ak
	goto Q
av:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = ch
	goto j
U:
	ah = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a7 = a6 << 1
	if uint32(ag) < uint32(a7) {
		goto aw
	}
	ai = ag
ax:
	if uint32(ai) < uint32(ah) {
		goto ay
	}
	aj = ai
az:
	Fn8635(m, p+ah, a6, cc, aj, a4, a4)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cd != 1 {
		goto aA
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, ce, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ai = a7
	goto ax
ay:
	aj = ah
	goto az
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cg
	m.G0 = p + 16
	goto av
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	if -1 < c {
		goto aB
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	f = 0
k:
	if f == 0 {
		goto M
	}
	if c == 0 {
		T = j
		goto aC
	}
	bp = 0
	S = bp
	E = bp
aD:
	if c<<2 == E {
		goto N
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(j+E)))
	*(*int32)(unsafe.Add(a, uint32(cr+E))) = cs
	bq = E + 4
	br = S + 1
	if c != br {
		S = br
		E = bq
		goto aD
	}
	T = j + bq
aC:
	ao = j + c<<2
	if T == ao {
		goto c
	}
	l = b + 104
	ap = j + c<<2 - T + -4
	U = T
aE:
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	if n == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+84)))
	if cu&33554432 == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bs + 1
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bt = f + 8
	aq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cv <= aq {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq + 1
	cw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(cw+aq<<2))) = n
	V = 0
m:
	if -1 < V {
		goto n
	}
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = cz + 88
	W = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cy
	if W == 0 {
		goto aH
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cB = *(*int32)(unsafe.Add(a, _consts[141]))
	if cB == 2 {
		goto aI
	}
	cC = 0
	cD = m.G0
	t = cD - 16
	m.G0 = t
	bv = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = cC
	bw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 143
	cE = *(*int32)(unsafe.Add(a, _consts[141]))
	if cE != 2 {
		goto aJ
	}
	Fn4273(m, bw)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = bv
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if cG == cF {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = t + 16
aI:
	cH = *(*int32)(unsafe.Add(a, _consts[142]))
	if cA == cH {
		goto O
	}
	bx = 0
	cI = m.G0
	by = 48
	e = cI - by
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bx)
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cJ)
	Fn11411(m, e+36, e+47)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = cX
	m.G0 = e + by
	cY = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
n:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto p
	}
	Fn2144(m, n)
	a = m.M
p:
	ar = U + 4
	if V < 0 {
		goto q
	}
	if ar != ao {
		ap = ap + -4
		U = ar
		goto aE
	}
	goto c
aB:
	bd = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if R == bd {
		goto aK
	}
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7]))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8]))) = cn + -1
	Fn2197(m, R)
	a = m.M
	i = R
aL:
	if c != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
aN:
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+3836)))
	bl = bk + 4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	an = i + -8
	*(*int32)(unsafe.Add(a, uint32(bm))) = an
	bn = i + -4
	cp = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm | cp&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = c
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	bo = bj + 3824
	cq = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cq + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bk
	*(*int32)(unsafe.Add(a, uint32(bl))) = an
	f = i
	goto k
r:
	f = bi
	goto k
aK:
	be = Fn4220(m, 20187664)
	a = m.M
	if be == 0 {
		bi = bd
		goto r
	}
	i = be
	goto aL
aM:
	bf = Fn2363(m, c, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bf
	if bf != 0 {
		goto aN
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto s
	}
	Fn2144(m, i)
	a = m.M
s:
	co = Fn4137(m)
	a = m.M
	bi = co
	goto r
q:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c5
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto t
	}
	Fn2144(m, f)
	a = m.M
t:
	if ao == ar {
		goto aO
	}
	as = U + 4
	bE = int32(uint32(ap) >> 2)
aP:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	bF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bG
	if bG != 0 {
		goto u
	}
	Fn2144(m, at)
	a = m.M
u:
	bH = bE + -1
	if bH != 0 {
		as = as + 4
		bE = bH
		goto aP
	}
aO:
	if P == 0 {
		Fn12726(m, j)
		a = m.M
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	bJ = 1
	goto h
l:
	Fn4147(m, 16960581, 569)
	a = m.M
	V = -1
	goto m
aG:
	cx = Fn1566(m, f, n)
	a = m.M
	V = cx
	goto m
aH:
	u = b + 64
	X = Fn12722(m, 8)
	a = m.M
	if X != 0 {
		goto aQ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn11406(m, t+4)
	a = m.M
	goto o
aQ:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(X))) = 19765396
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bz)
	goto n
	goto q
}
func Fn10986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bj, b, bk, c, f, X, Y, Z, bl, az, bm, bn, A, aa, g, bo int32
	var aA, I, J, q, h, bp, bq, aB, aC, br, bs, bt, aD, aE, bu, aF int32
	var bv, bw, r, aG, aH, bx, by, bz, B, C, bA, bB, bC, ab, ac, bD int32
	var aI, bE, bF, D, ad, i, bG, aJ, K, L, s, j, bH, bI, aK, aL int32
	var bJ, bK, bL, aM, aN, bM, aO, bN, bO, t, aP, aQ, bP, bQ, bR, E int32
	var F, bS, bT, bU, bV, k, bW, N, ae, af, bX, bY, bZ, b0, b1, aR int32
	var b2, b3, b4, b5, aS, l, aT, aU, b6, u, G, aV, ag, aW, b7, aX int32
	var b8, O, H, b9, v, aY, ah, ca, d, w, cb, cc, x, ai, P, aZ int32
	var cd, n, aj, a0, a1, ce, a2, a3, ak, al, cf, cg, ch, ci, cj, ck int32
	var cl, Q, R, am, an, ao, S, T, U, V, cm, o, ap, a4, a5, cn int32
	var a6, a7, aq, ar, co, cp, cq, cr, cs, as, ct, a8, at, a9, cu, au int32
	var e, y, ba, z, cv, cw, W, bb, cx, p, av, bc, bd, cy, be, bf int32
	var aw, ax, cz, cA, cB, cC, cD, bg, ay, bh, bi, cE int32
	var cF, cG int64
	bj = m.G0
	b = bj - 64
	m.G0 = b
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if bk == -1 {
		goto z
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(f) < uint32(X) {
		goto A
	}
	if f != X {
		goto l
	}
k:
	ab = 24
	ac = 20
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if bD != 1 {
		E = ab
		F = ac
		goto b
	}
	aI = b + 16
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bE != 1 {
		goto B
	}
	aJ = l1 + 4
C:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(s) < uint32(j) {
		goto c
	}
	if uint32(K) < uint32(s) {
		goto c
	}
	if j == K {
		goto m
	}
	if j == 0 {
		goto D
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(L+j))))
	if bH <= -65 {
		goto c
	}
D:
	if s == K {
		goto m
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(L+s))))
	if bI <= -65 {
		goto c
	}
m:
	aK = s - j
	aL = L + j
E:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aI))) = aL
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bJ != 1 {
		E = ab
		F = ac
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if bL != 47 {
		E = ab
		F = ac
		goto b
	}
	aM = 80
	aN = 76
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if bM == 3 {
		E = aM
		F = aN
		goto b
	}
	aO = l1 + 72
	bN = 0
	bO = m.G0
	t = bO - 16
	m.G0 = t
	aP = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = bN
	aQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+12)))
	if bP == 3 {
		goto F
	}
	Fn9157(m, aO, t+4)
	a = m.M
n:
	m.G0 = t + 16
	E = aM
	F = aN
b:
	bS = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	Fn10961(m, b+52, bS, bT, l1)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bU == -1 {
		goto G
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV
	cF = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
H:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	switch f + -2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	default:
		aS = af
	}
M:
	l = aS
a:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if aT != 0 {
		goto N
	}
	au = 1
	e = af
O:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = f + 3
	if z == 0 {
		goto o
	}
	if uint32(z) < uint32(y) {
		goto P
	}
	if y != z {
		goto p
	}
o:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e) <= uint32(cw-y) {
		bg = ba
		goto q
	}
	W = b + 24
	bb = 1
	cx = m.G0
	p = cx - 16
	m.G0 = p
	av = e + y
	if uint32(e) <= uint32(av) {
		goto Q
	}
	bc = 0
	Fn8633(m, bc, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 64
	return
l:
	Fn11158(m, c, X, 0, f, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if -65 < bC {
		goto k
	}
	goto l
z:
	Y = 24
	Z = 20
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if bl != 1 {
		B = Y
		C = Z
		goto d
	}
	az = b + 8
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bm != 1 {
		goto R
	}
	aA = l1 + 4
S:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = *(*int32)(unsafe.Add(a, uint32(aA)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(q) < uint32(h) {
		goto e
	}
	if uint32(I) < uint32(q) {
		goto e
	}
	if h == I {
		goto r
	}
	if h == 0 {
		goto T
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(J+h))))
	if bp <= -65 {
		goto e
	}
T:
	if q == I {
		goto r
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(J+q))))
	if bq <= -65 {
		goto e
	}
r:
	aB = q - h
	aC = J + h
U:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(az))) = aC
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if br != 1 {
		B = Y
		C = Z
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bt != 47 {
		B = Y
		C = Z
		goto d
	}
	aD = 80
	aE = 76
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if bu == 3 {
		B = aD
		C = aE
		goto d
	}
	aF = l1 + 72
	bv = 0
	bw = m.G0
	r = bw - 16
	m.G0 = r
	aG = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = bv
	aH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+12)))
	if bx == 3 {
		goto V
	}
	Fn9157(m, aF, r+4)
	a = m.M
s:
	m.G0 = r + 16
	B = aD
	C = aE
d:
	bA = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	Fn10961(m, l0, bA, bB, l1)
	a = m.M
	goto g
e:
	Fn8634(m, J, I, h, q, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bn != 0 {
		aA = l1 + 12
		goto S
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if g == 0 {
		goto h
	}
	if uint32(g) < uint32(A) {
		goto W
	}
	if A == g {
		goto h
	}
X:
	Fn8634(m, aa, A, g, A, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = A - g
	aC = aa + g
	goto U
W:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(aa+g))))
	if bo < -64 {
		goto X
	}
	goto h
V:
	Fn4273(m, aH)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = aG
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if bz == by {
		goto s
	}
	Fn8563(m)
	a = m.M
	goto s
c:
	Fn8634(m, L, K, j, s, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bF != 0 {
		aJ = l1 + 12
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if i == 0 {
		goto i
	}
	if uint32(i) < uint32(D) {
		goto Y
	}
	if D == i {
		goto i
	}
Z:
	Fn8634(m, ad, D, i, D, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aK = D - i
	aL = ad + i
	goto E
Y:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(ad+i))))
	if bG < -64 {
		goto Z
	}
	goto i
F:
	Fn4273(m, aQ)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = aP
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if bR == bQ {
		goto n
	}
	Fn8563(m)
	a = m.M
	goto n
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = cu
	e = at
	goto O
ab:
	Fn8571(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		goto ac
	}
	ae = 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	goto H
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = Fn12723(m, k)
	a = m.M
	if N == 0 {
		goto ab
	}
	if k == 0 {
		ae = N
		goto t
	}
	base.MemoryCopy(m, N, bW, k)
	ae = N
	goto t
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = base.B2i32(b5 == 1701603686)
	goto M
J:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aR = c + 2
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if (b1^29559|(b2^115))&65535 != 0 {
		goto ae
	}
	l = 1
	goto a
I:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	l = base.B2i32(b0 == 29559)
	goto a
L:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	l = base.B2i32(bY^1886680168|(bZ^115) == 0)
	goto a
K:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX != 1886680168 {
		goto ad
	}
	l = 1
	goto a
ae:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	l = base.B2i32((b3^29798|(b4^112))&65535 == 0)
	goto a
N:
	aU = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	u = b6
	G = aU
	aV = aT * 72
	ag = 1
af:
	aW = u + 20
	b7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = u + 24
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	Fn10961(m, b+52, b7, b8, u)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = *(*int32)(unsafe.Add(a, uint32(u+32)))
	if v == 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aW)))
	ah = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(v) < uint32(ah) {
		goto ag
	}
	if v != ah {
		goto v
	}
u:
	d = v + 3
	w = O + (aU - l)
	if uint32(O) < uint32(w) {
		goto f
	}
	if uint32(w) < uint32(d) {
		goto f
	}
	if d == O {
		goto w
	}
	if d == 0 {
		goto ah
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(H+d))))
	if cb <= -65 {
		goto f
	}
ah:
	if l == 0 {
		goto w
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(H+w))))
	if cc <= -65 {
		goto f
	}
w:
	x = w - d
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(x) <= uint32(ai-G) {
		goto ai
	}
	P = b + 40
	aZ = 1
	cd = m.G0
	n = cd - 16
	m.G0 = n
	aj = x + G
	if uint32(x) <= uint32(aj) {
		goto aj
	}
	a0 = 0
	Fn8633(m, a0, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11158(m, aY, ah, 0, v, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(aY+v))))
	if -65 < ca {
		goto u
	}
	goto v
j:
	T = an + x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	if S != T {
		as = ao
		goto x
	}
	U = b + 40
	V = 1
	cm = m.G0
	o = cm - 16
	m.G0 = o
	ap = V + S
	if uint32(V) <= uint32(ap) {
		goto ak
	}
	a4 = 0
	Fn8633(m, a4, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if x == 0 {
		an = Q
		ao = R
		S = am
		goto j
	}
	base.MemoryCopy(m, R+Q, H+d, x)
	an = Q
	ao = R
	S = am
	goto j
ai:
	if w == d {
		an = G
		ao = ag
		S = ai
		goto j
	}
	Q = G
	R = ag
	am = ai
	goto y
f:
	Fn11158(m, H, O, d, w, 19596720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = cl
	R = ck
	am = cj
	goto y
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	ce = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a2 = 8
	a3 = a1 << 1
	if uint32(aj) < uint32(a3) {
		goto am
	}
	ak = aj
an:
	if uint32(ak) < uint32(a2) {
		goto ao
	}
	al = ak
ap:
	Fn8635(m, n+4, a1, ce, al, aZ, aZ)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cf != 1 {
		goto aq
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, cg, ch)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ak = a3
	goto an
ao:
	al = a2
	goto ap
aq:
	ci = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = al
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ci
	m.G0 = n + 16
	goto al
x:
	ct = 44
	*(*uint8)(unsafe.Add(a, uint32(as+T))) = uint8(ct)
	a8 = 1
	at = T + a8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	if !(b9 < a8) {
		Fn12726(m, H)
		a = m.M
	}
	a9 = aV + -72
	if a9 == 0 {
		goto aa
	}
	u = u + 72
	G = at
	aV = a9
	ag = as
	goto af
ar:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = cs
	goto x
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	cn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a6 = 8
	a7 = a5 << 1
	if uint32(ap) < uint32(a7) {
		goto as
	}
	aq = ap
at:
	if uint32(aq) < uint32(a6) {
		goto au
	}
	ar = aq
av:
	Fn8635(m, o+4, a5, cn, ar, V, V)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if co != 1 {
		goto aw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, cp, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aq = a7
	goto at
au:
	ar = a6
	goto av
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = ar
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cr
	m.G0 = o + 16
	goto ar
p:
	Fn8594(m, 20105360, 89, 19596736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(ba+z))))
	if -65 < cv {
		goto o
	}
	goto p
q:
	ay = bg + z
	bh = y - z
	if bh == 0 {
		goto ax
	}
	base.MemoryCopy(m, ay+e, ay, bh)
ax:
	if e == 0 {
		goto ay
	}
	base.MemoryCopy(m, ay, au, e)
ay:
	bi = y + e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	cG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cE == 0 {
		goto g
	}
	Fn12726(m, au)
	a = m.M
	goto g
az:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = cD
	goto q
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	cy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	be = 8
	bf = bd << 1
	if uint32(av) < uint32(bf) {
		goto aA
	}
	aw = av
aB:
	if uint32(aw) < uint32(be) {
		goto aC
	}
	ax = aw
aD:
	Fn8635(m, p+4, bd, cy, ax, bb, bb)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cz != 1 {
		goto aE
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, cA, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aw = bf
	goto aB
aC:
	ax = be
	goto aD
aE:
	cC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cC
	m.G0 = p + 16
	goto az
}
func Fn11158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, B, aa, C, ab, D, c, p, ac, ad, e, E, ae, f int32
	var af, ag, g, ah, ai, h, aj, i, ak, al, t, q, am, F, x, an int32
	var G, ao, u, H, I, ap, j, aq, ar, J, as, K, at, L, d, r int32
	var au, av, k, N, l, aw, ax, v, s, ay, O, y, az, P, aA, w int32
	var Q, R, aB, n, aC, aD, o, aE int32
	var S, T, U, V, z, W, A, X int64
	Y = m.G0
	b = Y - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if uint32(l1) < uint32(l2) {
		goto j
	}
	if uint32(l1) < uint32(l3) {
		goto k
	}
	if uint32(l3) < uint32(l2) {
		goto l
	}
	if l2 == 0 {
		goto c
	}
	if uint32(l1) <= uint32(l2) {
		goto c
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l0+l2))))
	if -65 < Z {
		goto c
	}
	B = l2 + -1
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l0+B))))
	if -65 < aa {
		c = B
		goto m
	}
	C = l2 + -2
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l0+C))))
	if -65 < ab {
		goto n
	}
	D = l2 + -3
o:
	c = D
m:
	p = l2
p:
	if l1 == p {
		goto q
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l0+p))))
	if ac <= -65 {
		goto r
	}
	i = p
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if uint32(i) < uint32(c) {
		goto a
	}
	if uint32(l1) < uint32(i) {
		goto a
	}
	if c == l1 {
		goto g
	}
	if c == 0 {
		goto t
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l0+c))))
	if ak <= -65 {
		goto a
	}
t:
	if i == l1 {
		goto g
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(l0+i))))
	if al <= -65 {
		goto a
	}
g:
	if c == i {
		goto h
	}
	t = l0 + c
	q = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if q <= -1 {
		goto u
	}
	u = q & 255
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	z = 32
	H = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4937))<<(uint(z)%64) | base.I64_extend_i32_u(b+H)
	I = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4746))<<(uint(z)%64) | base.I64_extend_i32_u(b+I)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(z)%64) | base.I64_extend_i32_u(b)
	ap = m.G0
	j = ap - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 17030449
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + H
	Fn11145(m, j+I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X | base.I64_extend_i32_u(b+4)
	aD = m.G0
	o = aD - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 16778626
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn11145(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11158(m, l0, l1, d, l, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8672(m, 19631636, 43, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 == 0 {
		goto e
	}
	if uint32(l1) <= uint32(l3) {
		goto e
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(l0+l3))))
	if -65 < ar {
		goto e
	}
	J = l3 + -1
	as = int32(*(*int8)(unsafe.Add(a, uint32(l0+J))))
	if -65 < as {
		d = J
		goto v
	}
	K = l3 + -2
	at = int32(*(*int8)(unsafe.Add(a, uint32(l0+K))))
	if -65 < at {
		goto w
	}
	L = l3 + -3
x:
	d = L
v:
	r = l3
y:
	if l1 == r {
		goto z
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(l0+r))))
	if au <= -65 {
		goto A
	}
	l = r
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if uint32(l) < uint32(d) {
		goto b
	}
	if uint32(l1) < uint32(l) {
		goto b
	}
	if d == l1 {
		goto i
	}
	if d == 0 {
		goto C
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l0+d))))
	if aw <= -65 {
		goto b
	}
C:
	if l == l1 {
		goto i
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l0+l))))
	if ax <= -65 {
		goto b
	}
i:
	if d == l {
		goto h
	}
	v = l0 + d
	s = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if s <= -1 {
		goto D
	}
	w = s & 255
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	A = 32
	Q = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4937))<<(uint(A)%64) | base.I64_extend_i32_u(b+Q)
	R = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4746))<<(uint(A)%64) | base.I64_extend_i32_u(b+R)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(A)%64) | base.I64_extend_i32_u(b+4)
	aB = m.G0
	n = aB - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 17030531
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + Q
	Fn11145(m, n+R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	V = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V | base.I64_extend_i32_u(b)
	ai = m.G0
	h = ai - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 16778163
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	U = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U | base.I64_extend_i32_u(b+4)
	ag = m.G0
	g = ag - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 16778626
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T | base.I64_extend_i32_u(b)
	ae = m.G0
	f = ae - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 16778565
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = C
	goto o
E:
	i = l1
	goto s
r:
	E = p + 1
	if uint32(E) < uint32(l1) {
		p = E
		goto p
	}
	goto E
q:
	ad = m.G0
	e = ad - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	S = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19631620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn11158(m, l0, l1, c, i, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	F = am & 63
	x = q & 31
	if !(4294967263 < uint32(q)) {
		u = x<<6 | F
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	G = F<<6 | an&63
	if !(4294967280 <= uint32(q)) {
		u = G | x<<12
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	u = G<<6 | ao&63 | x<<18&1835008
	goto d
w:
	L = K
	goto x
F:
	l = l1
	goto B
A:
	N = r + 1
	if uint32(N) < uint32(l1) {
		r = N
		goto y
	}
	goto F
z:
	av = m.G0
	k = av - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	W = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = W | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = W | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19631620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	O = ay & 63
	y = s & 31
	if !(4294967263 < uint32(s)) {
		w = y<<6 | O
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	P = O<<6 | az&63
	if !(4294967280 <= uint32(s)) {
		w = P | y<<12
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	w = P<<6 | aA&63 | y<<18&1835008
	goto f
}
func Fn11175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, B, R, S, T, U, bk, k, V, W, X, Y, Z, aa, ab int32
	var q, ac, ad, ae, f, C, af, ag, ah, ai, l, aj, ak, al, am, an int32
	var ao, ap, r, aq, ar, as, at, D, E, bl, b, au, bm, h, av, F int32
	var G, bn, c, aw, bo, i, g, ax, ay, az, aA, aB, n, aC, aD, aE int32
	var aF, aG, aH, aI, s, aJ, aK, H, bp, bq, br, bs, bt, bu, aL, I int32
	var J, bv, d, aM, bw, j int32
	var o, aN, bx, aO, by, t, aP, bz, aQ, bA, aR, K, aS, aT, bB, aU int64
	var aV, L, p, aW, bC, aX, bD, u, aY, bE, aZ, bF, a0, N, a1, a2 int64
	var bG, a3, a4, O, v, a5, a6, w, a7, a8, a9, bH, x, ba, bI, y int64
	var bb, bJ, bc, bK, bd, P, be, bf, bL, bg, bh, Q, z, bi, bj int64
	_, _, _, _, _, _ = bp, bq, br, bs, bt, bu
	if uint32(l1) < 8 {
		goto c
	}
	A = l1 & 7
	if A == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 41 <= uint32(e) {
		goto d
	}
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
a:
	if l1&8 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 41 <= uint32(g) {
		goto g
	}
	if g != 0 {
		goto h
	}
	H = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = H
f:
	if l1&16 == 0 {
		goto i
	}
	bp = Fn11153(m, l0, 19641744, 2)
	a = m.M
i:
	if l1&32 == 0 {
		goto j
	}
	bq = Fn11153(m, l0, 19641752, 3)
	a = m.M
j:
	if l1&64 == 0 {
		goto k
	}
	br = Fn11153(m, l0, 19641764, 5)
	a = m.M
k:
	if l1&128 == 0 {
		goto l
	}
	bs = Fn11153(m, l0, 19641784, 10)
	a = m.M
l:
	if l1&256 == 0 {
		goto m
	}
	bt = Fn11153(m, l0, 19641824, 19)
	a = m.M
m:
	bu = Fn11154(m, l0, l1)
	a = m.M
	return l0
n:
	aw = 40
	bo = m.G0
	i = bo - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	a8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a8 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a8 | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	av = 0
	F = 40
	G = 19630536
	bn = m.G0
	c = bn - 32
	m.G0 = c
	if uint32(F) < uint32(f) {
		goto p
	}
	w = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(av) <= uint32(f) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	au = 40
	bm = m.G0
	h = bm - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au
	a6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a6 | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a6 | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 0
	D = 40
	E = 19630536
	bl = m.G0
	b = bl - 32
	m.G0 = b
	if uint32(D) < uint32(e) {
		goto s
	}
	v = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(at) <= uint32(e) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 41 <= uint32(f) {
		goto o
	}
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	return l0
e:
	B = 2
	R = e << (uint(B) % 32)
	S = R + -4
	T = int32(uint32(S)>>(uint(B)%32)) + 1
	U = T & 3
	bk = *(*int32)(unsafe.Add(a, uint32(A<<(uint(B)%32))+uint32(_consts[183])))
	o = base.I64_extend_i32_u(int32(uint32(bk) >> (uint(A) % 32)))
	if uint32(S) < 12 {
		ab = l0
		aS = 0
		goto v
	}
	k = l0
	V = T & 2147483644
	aN = 0
w:
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	aO = bx*o + aN
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(aO)
	W = k + 4
	by = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	t = 32
	aP = by*o + int64(uint64(aO)>>(uint(t)%64))
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(aP)
	X = k + 8
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	aQ = bz*o + int64(uint64(aP)>>(uint(t)%64))
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(aQ)
	Y = k + 12
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	aR = bA*o + int64(uint64(aQ)>>(uint(t)%64))
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(aR)
	K = int64(uint64(aR) >> (uint(t) % 64))
	Z = k + 16
	aa = V + -4
	if aa != 0 {
		k = Z
		V = aa
		aN = K
		goto w
	}
	if U == 0 {
		L = K
		goto x
	}
	ab = Z
	aS = K
v:
	q = ab
	ac = U << 2
	aT = aS
y:
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	aU = bB*o + aT
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(aU)
	aV = int64(uint64(aU) >> 32)
	ad = ac + -4
	if ad != 0 {
		q = q + 4
		ac = ad
		aT = aV
		goto y
	}
	L = aV
x:
	if L == 0 {
		ae = e
		goto z
	}
	if e == 40 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+R))) = base.I32_wrap_i64(L)
	ae = e + 1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ae
	goto a
u:
	C = 2
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l1<<(uint(C)%32))+uint32(_consts[183]))))
	af = f << (uint(C) % 32)
	ag = af + -4
	ah = int32(uint32(ag)>>(uint(C)%32)) + 1
	ai = ah & 3
	if uint32(ag) < 12 {
		ap = l0
		a1 = 0
		goto A
	}
	l = l0
	aj = ah & 2147483644
	aW = 0
B:
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	aX = bC*p + aW
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aX)
	ak = l + 4
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	u = 32
	aY = bD*p + int64(uint64(aX)>>(uint(u)%64))
	*(*uint32)(unsafe.Add(a, uint32(ak))) = uint32(aY)
	al = l + 8
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	aZ = bE*p + int64(uint64(aY)>>(uint(u)%64))
	*(*uint32)(unsafe.Add(a, uint32(al))) = uint32(aZ)
	am = l + 12
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	a0 = bF*p + int64(uint64(aZ)>>(uint(u)%64))
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(a0)
	N = int64(uint64(a0) >> (uint(u) % 64))
	an = l + 16
	ao = aj + -4
	if ao != 0 {
		l = an
		aj = ao
		aW = N
		goto B
	}
	if ai == 0 {
		O = N
		goto C
	}
	ap = an
	a1 = N
A:
	r = ap
	aq = ai << 2
	a2 = a1
D:
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	a3 = bG*p + a2
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(a3)
	a4 = int64(uint64(a3) >> 32)
	ar = aq + -4
	if ar != 0 {
		r = r + 4
		aq = ar
		a2 = a4
		goto D
	}
	O = a4
C:
	if O == 0 {
		as = f
		goto E
	}
	if f == 40 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+af))) = base.I32_wrap_i64(O)
	as = f + 1
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = as
	return l0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	a5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5 | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	a7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aM = 40
	bw = m.G0
	j = bw - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aM
	bj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bj | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bj | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = 0
	I = 40
	J = 19630536
	bv = m.G0
	d = bv - 32
	m.G0 = d
	if uint32(I) < uint32(g) {
		goto G
	}
	z = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aL) <= uint32(g) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = 2
	ay = g << (uint(ax) % 32)
	az = ay + -4
	aA = int32(uint32(az)>>(uint(ax)%32)) + 1
	aB = aA & 3
	if uint32(az) < 12 {
		aI = l0
		be = 0
		goto I
	}
	n = l0
	aC = aA & 2147483644
	a9 = 0
J:
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	x = 390625
	ba = bH*x + a9
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(ba)
	aD = n + 4
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(aD))))
	y = 32
	bb = bI*x + int64(uint64(ba)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(aD))) = uint32(bb)
	aE = n + 8
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	bc = bJ*x + int64(uint64(bb)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(aE))) = uint32(bc)
	aF = n + 12
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	bd = bK*x + int64(uint64(bc)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(aF))) = uint32(bd)
	P = int64(uint64(bd) >> (uint(y) % 64))
	aG = n + 16
	aH = aC + -4
	if aH != 0 {
		n = aG
		aC = aH
		a9 = P
		goto J
	}
	if aB == 0 {
		Q = P
		goto K
	}
	aI = aG
	be = P
I:
	s = aI
	aJ = aB << 2
	bf = be
L:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	bg = bL*390625 + bf
	*(*uint32)(unsafe.Add(a, uint32(s))) = uint32(bg)
	bh = int64(uint64(bg) >> 32)
	aK = aJ + -4
	if aK != 0 {
		s = s + 4
		aJ = aK
		bf = bh
		goto L
	}
	Q = bh
K:
	if Q == 0 {
		H = g
		goto b
	}
	if g == 40 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+ay))) = base.I32_wrap_i64(Q)
	H = g + 1
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	bi = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bi | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, n, aq, h, W, X, o, ar, Y, p, as, Z, q, at, aa, r int32
	var au, ab, s, av, ac, t, aw, ad, u, ax, ae, v, ay, af, w, az int32
	var ag, x, aA, ah, y, aB, ai, z, aC, aj, A, aD, ak, B, aE, al int32
	var C, aF, am, D, aG, an, ao, aH, aI, i, aJ, e, b, f, j int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var ap, c, V, g, k, l int64
	if uint32(l2) < uint32(l3) {
		goto d
	}
	d = l2
e:
	if uint32(l3) < uint32(l2) {
		goto f
	}
	f = d
	g = 0
a:
	j = f
	k = g
	l = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	return
d:
	d = l3
	goto e
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[184]))))
	if aq == 0 {
		e = n
		b = l3
		c = 0
		goto b
	}
	E = base.I64_extend_i32_u(n) & 15
	h = d - l3
	if h != 1 {
		goto g
	}
	f = d
	g = E
	goto a
b:
	V = 1
	if e != 46 {
		goto h
	}
	j = b
	k = c
	l = V
	goto c
g:
	W = 1
	X = l3 + W
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+X))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[184]))))
	if ar != W {
		e = o
		b = X
		c = E
		goto b
	}
	F = E*10 + base.I64_extend_i32_u(o)&15
	if h == 2 {
		f = d
		g = F
		goto a
	}
	Y = l3 + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Y))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[184]))))
	if as != 1 {
		e = p
		b = Y
		c = F
		goto b
	}
	G = F*10 + base.I64_extend_i32_u(p)&15
	if h == 3 {
		f = d
		g = G
		goto a
	}
	Z = l3 + 3
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Z))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[184]))))
	if at != 1 {
		e = q
		b = Z
		c = G
		goto b
	}
	H = G*10 + base.I64_extend_i32_u(q)&15
	if h == 4 {
		f = d
		g = H
		goto a
	}
	aa = l3 + 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[184]))))
	if au != 1 {
		e = r
		b = aa
		c = H
		goto b
	}
	I = H*10 + base.I64_extend_i32_u(r)&15
	if h == 5 {
		f = d
		g = I
		goto a
	}
	ab = l3 + 5
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ab))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[184]))))
	if av != 1 {
		e = s
		b = ab
		c = I
		goto b
	}
	J = I*10 + base.I64_extend_i32_u(s)&15
	if h == 6 {
		f = d
		g = J
		goto a
	}
	ac = l3 + 6
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ac))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[184]))))
	if aw != 1 {
		e = t
		b = ac
		c = J
		goto b
	}
	K = J*10 + base.I64_extend_i32_u(t)&15
	if h == 7 {
		f = d
		g = K
		goto a
	}
	ad = l3 + 7
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ad))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[184]))))
	if ax != 1 {
		e = u
		b = ad
		c = K
		goto b
	}
	L = K*10 + base.I64_extend_i32_u(u)&15
	if h == 8 {
		f = d
		g = L
		goto a
	}
	ae = l3 + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ae))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[184]))))
	if ay != 1 {
		e = v
		b = ae
		c = L
		goto b
	}
	N = L*10 + base.I64_extend_i32_u(v)&15
	if h == 9 {
		f = d
		g = N
		goto a
	}
	af = l3 + 9
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+af))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[184]))))
	if az != 1 {
		e = w
		b = af
		c = N
		goto b
	}
	O = N*10 + base.I64_extend_i32_u(w)&15
	if h == 10 {
		f = d
		g = O
		goto a
	}
	ag = l3 + 10
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ag))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[184]))))
	if aA != 1 {
		e = x
		b = ag
		c = O
		goto b
	}
	P = O*10 + base.I64_extend_i32_u(x)&15
	if h == 11 {
		f = d
		g = P
		goto a
	}
	ah = l3 + 11
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ah))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[184]))))
	if aB != 1 {
		e = y
		b = ah
		c = P
		goto b
	}
	Q = P*10 + base.I64_extend_i32_u(y)&15
	if h == 12 {
		f = d
		g = Q
		goto a
	}
	ai = l3 + 12
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ai))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[184]))))
	if aC != 1 {
		e = z
		b = ai
		c = Q
		goto b
	}
	R = Q*10 + base.I64_extend_i32_u(z)&15
	if h == 13 {
		f = d
		g = R
		goto a
	}
	aj = l3 + 13
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aj))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[184]))))
	if aD != 1 {
		e = A
		b = aj
		c = R
		goto b
	}
	S = R*10 + base.I64_extend_i32_u(A)&15
	if h == 14 {
		f = d
		g = S
		goto a
	}
	ak = l3 + 14
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ak))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[184]))))
	if aE != 1 {
		e = B
		b = ak
		c = S
		goto b
	}
	T = S*10 + base.I64_extend_i32_u(B)&15
	if h == 15 {
		f = d
		g = T
		goto a
	}
	al = l3 + 15
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+al))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[184]))))
	if aF != 1 {
		e = C
		b = al
		c = T
		goto b
	}
	U = T*10 + base.I64_extend_i32_u(C)&15
	if h == 16 {
		f = d
		g = U
		goto a
	}
	am = l3 + 16
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+am))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[184]))))
	if aG != 1 {
		e = D
		b = am
		c = U
		goto b
	}
	ap = U*10 + base.I64_extend_i32_u(D)&15
	if h == 17 {
		f = d
		g = ap
		goto a
	}
	an = l3 + 17
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+an))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[184]))))
	if aH != 1 {
		e = ao
		b = an
		c = ap
		goto b
	}
	aI = m.G0
	i = aI - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 147
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19760466
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19760540
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if e == 69 {
		j = b
		k = c
		l = V
		goto c
	}
	if e == 101 {
		j = b
		k = c
		l = V
		goto c
	}
	f = b
	g = c
	goto a
}
func Fn11499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, b, c, f, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, g, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, d int32
	h = m.G0
	e = h - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	switch i {
	default:
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(int32(20087304))
		j = Fn8682(m, c, b, 17041486, e+8)
		a = m.M
		d = j
	case 1:
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087308, 48)
		a = m.M
		d = l
	case 2:
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087356, 59)
		a = m.M
		d = o
	case 3:
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087415, 41)
		a = m.M
		d = q
	case 4:
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087456, 24)
		a = m.M
		d = s
	case 5:
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087480, 21)
		a = m.M
		d = u
	case 6:
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087501, 23)
		a = m.M
		d = w
	case 7:
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087524, 25)
		a = m.M
		d = y
	case 8:
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087549, 49)
		a = m.M
		d = A
	case 9:
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087598, 25)
		a = m.M
		d = C
	case 10:
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087623, 62)
		a = m.M
		d = E
	case 11:
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087685, 28)
		a = m.M
		d = G
	case 12:
		H = *(*int32)(unsafe.Add(a, uint32(b)+12))
		I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087713, 31)
		a = m.M
		d = I
	case 13:
		J = *(*int32)(unsafe.Add(a, uint32(b)+12))
		K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087744, 14)
		a = m.M
		d = K
	case 14:
		L = *(*int32)(unsafe.Add(a, uint32(b)+12))
		N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087758, 31)
		a = m.M
		d = N
	case 15:
		O = *(*int32)(unsafe.Add(a, uint32(b)+12))
		P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087789, 34)
		a = m.M
		d = P
	case 16:
		Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087823, 17)
		a = m.M
		d = R
	case 17:
		S = *(*int32)(unsafe.Add(a, uint32(b)+12))
		T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087840, 28)
		a = m.M
		d = T
	case 18:
		U = *(*int32)(unsafe.Add(a, uint32(b)+12))
		V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087868, 24)
		a = m.M
		d = V
	case 19:
		W = *(*int32)(unsafe.Add(a, uint32(b)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087892, 31)
		a = m.M
		d = X
	case 20:
		Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087923, 27)
		a = m.M
		d = Z
	case 21:
		aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087950, 14)
		a = m.M
		d = ab
	case 22:
		ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087964, 14)
		a = m.M
		d = ad
	case 23:
		g = 4
		ae = *(*int32)(unsafe.Add(a, uint32(f+g)))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(e+g)
		af = Fn8682(m, c, b, 17041423, e+8)
		a = m.M
		d = af
	case 24:
		ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, 20087978, 60)
		a = m.M
		d = ah
	case 25:
		ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, 20088038, 45)
		a = m.M
		d = aj
	case 26:
		ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
		al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, 20088083, 27)
		a = m.M
		d = al
	case 27:
		am = *(*int32)(unsafe.Add(a, uint32(b)+12))
		an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, 20088110, 38)
		a = m.M
		d = an
	case 28:
		ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, 20088148, 83)
		a = m.M
		d = ap
	case 29:
		aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, 20088231, 99)
		a = m.M
		d = ar
	case 30:
		as = *(*int32)(unsafe.Add(a, uint32(b)+12))
		at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, 20088330, 129)
		a = m.M
		d = at
	case 31:
		au = *(*int32)(unsafe.Add(a, uint32(b)+12))
		av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, c, 20088459, 31)
		a = m.M
		d = av
	case 32:
		aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, 20088490, 32)
		a = m.M
		d = ax
	case 33:
		ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
		az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, 20088522, 67)
		a = m.M
		d = az
	}
	m.G0 = e + 16
	return d
}
func Fn12057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bt, bu, ae, af, J, ag, n, bv, bw, ah, ai, K, aj, b, ak, c int32
	var L, bx, o, by, al, am, p, an, ao, bz, bA, ap, aq, q, d, bB int32
	var ar, e, bC, as, at, au, av, N, aw, bD, ax, bE, O, ay, bF, r int32
	var bG, bH, az, aA, P, aB, s, bI, bJ, aC, aD, Q, aE, f, aF, g int32
	var R, bK, t, bL, aG, aH, u, aI, aJ, bM, bN, aK, aL, v, h, bO int32
	var aM, i, bP, aN, aO, S, aP, T, U, aQ, bQ, aR, bR, aS, aT, V int32
	var bS, aU, aV, aW, w, aX, bT, j, x, y, bU, bV, aY, aZ, z, a0 int32
	var bW, bX, a1, a2, W, a3, bY, a4, a5, A, a6, X, bZ, b0, a7, a8 int32
	var Y, a9, b1, k, B, C, b2, b3, ba, bb, D, bc, b4, bd, be, E int32
	var bf, Z, b5, b6, bg, bh, aa, bi, b7, l, F, G, b8, b9, bj, bk int32
	var H, bl, ca, bm, bn, I, bo, ab, cb, cc, bp, bq, ac, br, cd, ad int32
	var bs int32
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+7))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ae == af {
		goto a
	}
	J = base.B2i32(uint32(ae) < uint32(af))
b:
	if J != 0 {
		goto c
	}
	ag = 6
d:
	n = l0 + ag
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah == ai {
		goto e
	}
	K = base.B2i32(uint32(ah) < uint32(ai))
f:
	aj = 1
	b = l0 + (K^aj)<<(uint(aj)%32)
	if J != 0 {
		goto g
	}
	ak = 4
h:
	c = l0 + ak
	L = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	o = l0 + K<<(uint(L)%32)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o+L))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if al == am {
		goto i
	}
	p = base.B2i32(uint32(al) < uint32(am))
j:
	if p != 0 {
		goto k
	}
	an = c
l:
	ao = 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(n+ao))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+ao))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ap == aq {
		goto m
	}
	q = base.B2i32(uint32(ap) < uint32(aq))
n:
	if q != 0 {
		goto o
	}
	d = an
p:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if q != 0 {
		goto q
	}
	ar = b
r:
	if p != 0 {
		goto s
	}
	e = ar
t:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p != 0 {
		goto u
	}
	au = o
v:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(av)
	if as == at {
		goto w
	}
	N = base.B2i32(uint32(as) < uint32(at))
x:
	if N != 0 {
		goto y
	}
	aw = e
z:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(bD)
	if N != 0 {
		goto A
	}
	ax = d
B:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bE)
	O = l2 + 6
	if q != 0 {
		goto C
	}
	ay = n
D:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(bF)
	r = l0 + 8
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if az == aA {
		goto E
	}
	P = base.B2i32(uint32(az) < uint32(aA))
F:
	if P != 0 {
		goto G
	}
	aB = 6
H:
	s = r + aB
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+11))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+9))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aC == aD {
		goto I
	}
	Q = base.B2i32(uint32(aC) < uint32(aD))
J:
	aE = 1
	f = r + (Q^aE)<<(uint(aE)%32)
	if P != 0 {
		goto K
	}
	aF = 4
L:
	g = r + aF
	R = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(g+R))))
	t = r + Q<<(uint(R)%32)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(t+R))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aG == aH {
		goto M
	}
	u = base.B2i32(uint32(aG) < uint32(aH))
N:
	if u != 0 {
		goto O
	}
	aI = g
P:
	aJ = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s+aJ))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f+aJ))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aK == aL {
		goto Q
	}
	v = base.B2i32(uint32(aK) < uint32(aL))
R:
	if v != 0 {
		goto S
	}
	h = aI
T:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if v != 0 {
		goto U
	}
	aM = f
V:
	if u != 0 {
		goto W
	}
	i = aM
X:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	S = l2 + 8
	if u != 0 {
		goto Y
	}
	aP = t
Z:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	if aN == aO {
		goto aa
	}
	U = base.B2i32(uint32(aN) < uint32(aO))
ab:
	if U != 0 {
		goto ac
	}
	aQ = i
ad:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	*(*uint16)(unsafe.Add(a, uint32(l2+10))) = uint16(bQ)
	if U != 0 {
		goto ae
	}
	aR = h
af:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	*(*uint16)(unsafe.Add(a, uint32(l2+12))) = uint16(bR)
	aS = l2 + 14
	if v != 0 {
		goto ag
	}
	aT = s
ah:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(V)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	aU = 255
	aV = T & aU
	aW = av & aU
	if aV == aW {
		goto ai
	}
	w = base.B2i32(uint32(aV) < uint32(aW))
aj:
	if w != 0 {
		goto ak
	}
	aX = l2
al:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bT)
	j = 1
	x = S + w<<(uint(j)%32)
	y = l2 + (w^j)<<(uint(j)%32)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(x+j))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(y+j))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aY == aZ {
		goto am
	}
	z = base.B2i32(uint32(aY) < uint32(aZ))
an:
	if z != 0 {
		goto ao
	}
	a0 = y
ap:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bW)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	a2 = V & 255
	if a1 == a2 {
		goto aq
	}
	W = base.B2i32(uint32(a2) < uint32(a1))
ar:
	if W != 0 {
		goto as
	}
	a3 = 14
at:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l2+a3))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+14)) = uint16(bY)
	a4 = 1
	a5 = W << (uint(a4) % 32)
	A = O - a5
	a6 = a5 + aS
	X = a6 + -2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6+-1))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(A+a4))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a7 == a8 {
		goto au
	}
	Y = base.B2i32(uint32(a7) < uint32(a8))
av:
	if Y != 0 {
		goto aw
	}
	a9 = X
ax:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(b1)
	k = 1
	B = x + z<<(uint(k)%32)
	C = y + (z^k)<<(uint(k)%32)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(B+k))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(C+k))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ba == bb {
		goto ay
	}
	D = base.B2i32(uint32(ba) < uint32(bb))
az:
	if D != 0 {
		goto aA
	}
	bc = C
aB:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(b4)
	bd = 1
	be = Y << (uint(bd) % 32)
	E = A - be
	bf = be + X
	Z = bf + -2
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+-1))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(E+bd))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bg == bh {
		goto aC
	}
	aa = base.B2i32(uint32(bg) < uint32(bh))
aD:
	if aa != 0 {
		goto aE
	}
	bi = Z
aF:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(b7)
	l = 1
	F = B + D<<(uint(l)%32)
	G = C + (D^l)<<(uint(l)%32)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(F+l))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G+l))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bj == bk {
		goto aG
	}
	H = base.B2i32(uint32(bj) < uint32(bk))
aH:
	if H != 0 {
		goto aI
	}
	bl = G
aJ:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(ca)
	bm = 1
	bn = aa << (uint(bm) % 32)
	I = E - bn
	bo = bn + Z
	ab = bo + -2
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(bo+-1))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(I+bm))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bp == bq {
		goto aK
	}
	ac = base.B2i32(uint32(bp) < uint32(bq))
aL:
	if ac != 0 {
		goto aM
	}
	br = ab
aN:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(cd)
	ad = 1
	bs = ac << (uint(ad) % 32)
	if G+(H^ad)<<(uint(ad)%32) != I-bs+2 {
		goto aO
	}
	if F+H<<1 == bs+ab {
		goto aP
	}
aO:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = base.B2i32(uint32(bt) < uint32(bu))
	goto b
c:
	ag = 4
	goto d
e:
	K = base.B2i32(uint32(bv) < uint32(bw))
	goto f
g:
	ak = 6
	goto h
i:
	p = base.B2i32(uint32(bx) < uint32(by))
	goto j
k:
	an = b
	goto l
m:
	q = base.B2i32(uint32(bz) < uint32(bA))
	goto n
o:
	d = n
	goto p
q:
	ar = c
	goto r
s:
	e = o
	goto t
u:
	au = c
	goto v
w:
	N = base.B2i32(uint32(bB) < uint32(bC))
	goto x
y:
	aw = d
	goto z
A:
	ax = e
	goto B
C:
	ay = b
	goto D
E:
	P = base.B2i32(uint32(bG) < uint32(bH))
	goto F
G:
	aB = 4
	goto H
I:
	Q = base.B2i32(uint32(bI) < uint32(bJ))
	goto J
K:
	aF = 6
	goto L
M:
	u = base.B2i32(uint32(bK) < uint32(bL))
	goto N
O:
	aI = f
	goto P
Q:
	v = base.B2i32(uint32(bM) < uint32(bN))
	goto R
S:
	h = s
	goto T
U:
	aM = g
	goto V
W:
	i = t
	goto X
Y:
	aP = g
	goto Z
aa:
	U = base.B2i32(uint32(bO) < uint32(bP))
	goto ab
ac:
	aQ = h
	goto ad
ae:
	aR = i
	goto af
ag:
	aT = f
	goto ah
ai:
	w = base.B2i32(uint32(int32(uint32(T)>>8)) < uint32(bS))
	goto aj
ak:
	aX = S
	goto al
am:
	z = base.B2i32(uint32(bU) < uint32(bV))
	goto an
ao:
	a0 = x
	goto ap
aq:
	W = base.B2i32(uint32(int32(uint32(V)>>8)) < uint32(bX))
	goto ar
as:
	a3 = 6
	goto at
au:
	Y = base.B2i32(uint32(bZ) < uint32(b0))
	goto av
aw:
	a9 = A
	goto ax
ay:
	D = base.B2i32(uint32(b2) < uint32(b3))
	goto az
aA:
	bc = B
	goto aB
aC:
	aa = base.B2i32(uint32(b5) < uint32(b6))
	goto aD
aE:
	bi = E
	goto aF
aG:
	H = base.B2i32(uint32(b8) < uint32(b9))
	goto aH
aI:
	bl = F
	goto aJ
aK:
	ac = base.B2i32(uint32(cb) < uint32(cc))
	goto aL
aM:
	br = I
	goto aN
aP:
	return
}
func Fn12062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bq, br, Y, Z, G, aa, j, bs, bt, ab, ac, H, b, ad, c, ae int32
	var bu, k, bv, af, ag, l, ah, ai, bw, bx, aj, ak, n, d, by, al int32
	var e, bz, am, an, ao, I, ap, aq, J, ar, o, bA, bB, as, at, K int32
	var au, p, bC, bD, av, aw, L, f, ax, g, ay, bE, q, bF, az, aA int32
	var r, aB, aC, bG, bH, aD, aE, s, h, bI, aF, i, bJ, aG, aH, N int32
	var aI, O, aJ, aK, aL, aM, bK, aN, aO, t, aP, aQ, u, v, aR, bL int32
	var bM, aS, aT, w, aU, bN, aV, aW, P, aX, aY, x, aZ, Q, bO, bP int32
	var a0, a1, R, a2, a3, y, z, a4, bQ, bR, a5, a6, A, a7, a8, B int32
	var a9, S, bS, bT, ba, bb, T, bc, bd, C, D, be, bU, bV, bf, bg int32
	var E, bh, bi, F, bj, U, bW, bX, bk, bl, V, bm, bn, bo int32
	var bp, bY, bZ, b0, W, b1, b2, X, b3, b4, b5, b6, b7, b8, b9, ca int64
	bq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == Z {
		goto a
	}
	G = base.B2i32(uint32(Y) < uint32(Z))
b:
	if G != 0 {
		goto c
	}
	aa = 24
d:
	j = l0 + aa
	bs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == ac {
		goto e
	}
	H = base.B2i32(uint32(ab) < uint32(ac))
f:
	b = l0 + (H^1)<<3
	if G != 0 {
		goto g
	}
	ad = 16
h:
	c = l0 + ad
	ae = 4
	bu = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	k = l0 + H<<3
	bv = *(*int32)(unsafe.Add(a, uint32(k+ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if af == ag {
		goto i
	}
	l = base.B2i32(uint32(af) < uint32(ag))
j:
	if l != 0 {
		goto k
	}
	ah = c
l:
	ai = 4
	bw = *(*int32)(unsafe.Add(a, uint32(j+ai)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj == ak {
		goto m
	}
	n = base.B2i32(uint32(aj) < uint32(ak))
n:
	if n != 0 {
		goto o
	}
	d = ah
p:
	by = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if n != 0 {
		goto q
	}
	al = b
r:
	if l != 0 {
		goto s
	}
	e = al
t:
	bz = *(*int32)(unsafe.Add(a, uint32(e+4)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto u
	}
	ao = k
v:
	bp = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bp
	if am == an {
		goto w
	}
	I = base.B2i32(uint32(am) < uint32(an))
x:
	if I != 0 {
		goto y
	}
	ap = e
z:
	bY = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bY
	if I != 0 {
		goto A
	}
	aq = d
B:
	bZ = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bZ
	J = l2 + 24
	if n != 0 {
		goto C
	}
	ar = j
D:
	b0 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(J))) = b0
	o = l0 + 32
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if as == at {
		goto E
	}
	K = base.B2i32(uint32(as) < uint32(at))
F:
	if K != 0 {
		goto G
	}
	au = 24
H:
	p = o + au
	bC = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if av == aw {
		goto I
	}
	L = base.B2i32(uint32(av) < uint32(aw))
J:
	f = o + (L^1)<<3
	if K != 0 {
		goto K
	}
	ax = 16
L:
	g = o + ax
	ay = 4
	bE = *(*int32)(unsafe.Add(a, uint32(g+ay)))
	q = o + L<<3
	bF = *(*int32)(unsafe.Add(a, uint32(q+ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if az == aA {
		goto M
	}
	r = base.B2i32(uint32(az) < uint32(aA))
N:
	if r != 0 {
		goto O
	}
	aB = g
P:
	aC = 4
	bG = *(*int32)(unsafe.Add(a, uint32(p+aC)))
	bH = *(*int32)(unsafe.Add(a, uint32(f+aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == aE {
		goto Q
	}
	s = base.B2i32(uint32(aD) < uint32(aE))
R:
	if s != 0 {
		goto S
	}
	h = aB
T:
	bI = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if s != 0 {
		goto U
	}
	aF = f
V:
	if r != 0 {
		goto W
	}
	i = aF
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	N = l2 + 32
	if r != 0 {
		goto Y
	}
	aI = q
Z:
	W = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(N))) = W
	if aG == aH {
		goto aa
	}
	O = base.B2i32(uint32(aG) < uint32(aH))
ab:
	if O != 0 {
		goto ac
	}
	aJ = i
ad:
	b1 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b1
	if O != 0 {
		goto ae
	}
	aK = h
af:
	b2 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b2
	aL = l2 + 56
	if s != 0 {
		goto ag
	}
	aM = p
ah:
	X = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = X
	bK = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aN = base.I32_wrap_i64(W)
	aO = base.I32_wrap_i64(bp)
	if aN == aO {
		goto ai
	}
	t = base.B2i32(uint32(aN) < uint32(aO))
aj:
	if t != 0 {
		goto ak
	}
	aP = l2
al:
	b3 = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b3
	aQ = 3
	u = N + t<<(uint(aQ)%32)
	v = l2 + (t^1)<<(uint(aQ)%32)
	aR = 4
	bL = *(*int32)(unsafe.Add(a, uint32(u+aR)))
	bM = *(*int32)(unsafe.Add(a, uint32(v+aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if aS == aT {
		goto am
	}
	w = base.B2i32(uint32(aS) < uint32(aT))
an:
	if w != 0 {
		goto ao
	}
	aU = v
ap:
	b4 = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b4
	bN = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	aW = base.I32_wrap_i64(X)
	if aV == aW {
		goto aq
	}
	P = base.B2i32(uint32(aW) < uint32(aV))
ar:
	if P != 0 {
		goto as
	}
	aX = 56
at:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2+aX)))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = b5
	aY = P << 3
	x = J - aY
	aZ = aY + aL
	Q = aZ + -8
	bO = *(*int32)(unsafe.Add(a, uint32(aZ+-4)))
	bP = *(*int32)(unsafe.Add(a, uint32(x+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a0 == a1 {
		goto au
	}
	R = base.B2i32(uint32(a0) < uint32(a1))
av:
	if R != 0 {
		goto aw
	}
	a2 = Q
ax:
	b6 = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = b6
	a3 = 3
	y = u + w<<(uint(a3)%32)
	z = v + (w^1)<<(uint(a3)%32)
	a4 = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(y+a4)))
	bR = *(*int32)(unsafe.Add(a, uint32(z+a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a5 == a6 {
		goto ay
	}
	A = base.B2i32(uint32(a5) < uint32(a6))
az:
	if A != 0 {
		goto aA
	}
	a7 = z
aB:
	b7 = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = b7
	a8 = R << 3
	B = x - a8
	a9 = a8 + Q
	S = a9 + -8
	bS = *(*int32)(unsafe.Add(a, uint32(a9+-4)))
	bT = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if ba == bb {
		goto aC
	}
	T = base.B2i32(uint32(ba) < uint32(bb))
aD:
	if T != 0 {
		goto aE
	}
	bc = S
aF:
	b8 = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = b8
	bd = 3
	C = y + A<<(uint(bd)%32)
	D = z + (A^1)<<(uint(bd)%32)
	be = 4
	bU = *(*int32)(unsafe.Add(a, uint32(C+be)))
	bV = *(*int32)(unsafe.Add(a, uint32(D+be)))
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if bf == bg {
		goto aG
	}
	E = base.B2i32(uint32(bf) < uint32(bg))
aH:
	if E != 0 {
		goto aI
	}
	bh = D
aJ:
	b9 = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = b9
	bi = T << 3
	F = B - bi
	bj = bi + S
	U = bj + -8
	bW = *(*int32)(unsafe.Add(a, uint32(bj+-4)))
	bX = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(U)))
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if bk == bl {
		goto aK
	}
	V = base.B2i32(uint32(bk) < uint32(bl))
aL:
	if V != 0 {
		goto aM
	}
	bm = U
aN:
	ca = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = ca
	bn = 3
	bo = V << (uint(bn) % 32)
	if D+(E^1)<<(uint(bn)%32) != F-bo+8 {
		goto aO
	}
	if C+E<<3 == bo+U {
		goto aP
	}
aO:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = base.B2i32(uint32(bq) < uint32(br))
	goto b
c:
	aa = 16
	goto d
e:
	H = base.B2i32(uint32(bs) < uint32(bt))
	goto f
g:
	ad = 24
	goto h
i:
	l = base.B2i32(uint32(bu) < uint32(bv))
	goto j
k:
	ah = b
	goto l
m:
	n = base.B2i32(uint32(bw) < uint32(bx))
	goto n
o:
	d = j
	goto p
q:
	al = c
	goto r
s:
	e = k
	goto t
u:
	ao = c
	goto v
w:
	I = base.B2i32(uint32(by) < uint32(bz))
	goto x
y:
	ap = d
	goto z
A:
	aq = e
	goto B
C:
	ar = b
	goto D
E:
	K = base.B2i32(uint32(bA) < uint32(bB))
	goto F
G:
	au = 16
	goto H
I:
	L = base.B2i32(uint32(bC) < uint32(bD))
	goto J
K:
	ax = 24
	goto L
M:
	r = base.B2i32(uint32(bE) < uint32(bF))
	goto N
O:
	aB = f
	goto P
Q:
	s = base.B2i32(uint32(bG) < uint32(bH))
	goto R
S:
	h = p
	goto T
U:
	aF = g
	goto V
W:
	i = q
	goto X
Y:
	aI = g
	goto Z
aa:
	O = base.B2i32(uint32(bI) < uint32(bJ))
	goto ab
ac:
	aJ = h
	goto ad
ae:
	aK = i
	goto af
ag:
	aM = f
	goto ah
ai:
	t = base.B2i32(uint32(base.I32_wrap_i64(int64(uint64(W)>>32))) < uint32(bK))
	goto aj
ak:
	aP = N
	goto al
am:
	w = base.B2i32(uint32(bL) < uint32(bM))
	goto an
ao:
	aU = u
	goto ap
aq:
	P = base.B2i32(uint32(base.I32_wrap_i64(int64(uint64(X)>>32))) < uint32(bN))
	goto ar
as:
	aX = 24
	goto at
au:
	R = base.B2i32(uint32(bO) < uint32(bP))
	goto av
aw:
	a2 = x
	goto ax
ay:
	A = base.B2i32(uint32(bQ) < uint32(bR))
	goto az
aA:
	a7 = y
	goto aB
aC:
	T = base.B2i32(uint32(bS) < uint32(bT))
	goto aD
aE:
	bc = B
	goto aF
aG:
	E = base.B2i32(uint32(bU) < uint32(bV))
	goto aH
aI:
	bh = C
	goto aJ
aK:
	V = base.B2i32(uint32(bW) < uint32(bX))
	goto aL
aM:
	bm = F
	goto aN
aP:
	return
}
func Fn12080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bG, o, e, b, aa, ab, ac, aJ, aK, aL, bH, aM, aN, aO, aP, ad int32
	var aQ, ae, aR, aS, aT, aU, aV, af, ag, ah, t, aW, aX, aY, aZ, J int32
	var K, a0, L, N, a1, u, v, a2, a3, w, x, h, d, ai, aj, O int32
	var ak, P, Q, a4, R, S, a5, y, z, al, am, a6, a7, a8, A, B int32
	var C, c, a9, ba, bb, an, bc, bd, bI, bJ, bK, ao, bL, i, ap, be int32
	var aq, bf, bM, bg, ar, as, bN, bO, bP, bQ, bR, bS, bh, at, bi, bj int32
	var D, au, av, bk, bl, bT, aw, bU, j, ax, bm, ay, bn, bV, bo, az int32
	var aA, bW, bX, bY, bZ, b0, b1, k, p, bp, T, bq, br, aB, aC, bs int32
	var bt, bu, U, aD, V, W, X, f, aE, q, bv, Y, b2, bw, b3, l int32
	var aF, bx, aG, by, b4, bz, aH, aI, b5, b6, b7, b8, b9, ca, g, r int32
	var n, bA, bB, bC, Z, cb, cc, E, F, G, H, s, I, bD, bE, bF int32
	var cd int32
	bG = m.G0
	o = bG - 16
	m.G0 = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch b {
	case 0:
		w = l1
		x = l2
		h = b
		d = b
		goto b
	case 1:
		ae = 0
		goto l
	default:
	}
	aa = 0
	ab = b
m:
	ac = 1
	aJ = int32(uint32(ab) >> (uint(ac) % 32))
	aK = aJ + aa
	aL = e + aK<<(uint(ac)%32)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ac))))
	aM = 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aO = l1 & aM
	if aN == aO {
		goto n
	}
	aP = base.B2i32(uint32(aO) < uint32(aN))
o:
	if aP != 0 {
		goto p
	}
	ad = aK
q:
	aQ = ab - aJ
	if 1 < uint32(aQ) {
		aa = ad
		ab = aQ
		goto m
	}
	ae = ad
l:
	aR = 1
	aS = e + ae<<(uint(aR)%32)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR))))
	aU = 255
	aV = l2 & aU
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ag = l1 & aU
	if af == ag {
		goto r
	}
	ah = base.B2i32(uint32(ag) < uint32(af)) - base.B2i32(uint32(af) < uint32(ag))
s:
	if ah&255 == 0 {
		goto e
	}
	t = ae + base.B2i32(ah == -1)
	if t != 0 {
		goto t
	}
	aW = 0
	w = l1
	x = l2
	h = aW
	d = aW
b:
	if uint32(b) <= uint32(h) {
		a7 = w
		a8 = x
		A = h
		goto f
	}
	ai = w
	aj = x
	O = e + h<<1
	ak = h
u:
	P = aj & 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if uint32(P) < uint32(Q) {
		goto v
	}
	a4 = Q
w:
	R = ai & 255
	S = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(S) < uint32(R) {
		goto x
	}
	a5 = S
y:
	if uint32(a4+1) < uint32(a5) {
		a7 = ai
		a8 = aj
		A = ak
		goto f
	}
	if uint32(R) < uint32(S) {
		goto z
	}
	y = S
A:
	if uint32(Q) < uint32(P) {
		goto B
	}
	z = Q
C:
	if uint32(z) < uint32(y) {
		goto D
	}
	al = z
E:
	if uint32(y) < uint32(z) {
		goto F
	}
	am = z
G:
	a6 = ak + 1
	if b != a6 {
		ai = am
		aj = al
		O = O + 2
		ak = a6
		goto u
	}
	B = am
	C = al
	c = b
H:
	if uint32(d) <= uint32(c) {
		goto I
	}
	a9 = 1
	ba = c
	bb = d
J:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a9
	an = o + 4
	bc = 19778612
	bd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(an)))
	if bI != 1 {
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	Fn8618(m, bd, bJ, b, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = o + 16
	return
n:
	aP = base.B2i32(uint32(l2&aM) < uint32(bH))
	goto o
p:
	ad = aa
	goto q
r:
	ah = base.B2i32(uint32(aV) < uint32(aT)) - base.B2i32(uint32(aT) < uint32(aV))
	goto s
t:
	aX = t + -1
	aY = 1
	aZ = e + aX<<(uint(aY)%32)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+aY))))
	K = l2 & 255
	if uint32(J) < uint32(K) {
		goto L
	}
	a0 = K
M:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	N = l1 & 255
	if uint32(N) < uint32(L) {
		goto N
	}
	a1 = N
O:
	if !(uint32(a1) <= uint32(a0+1)) {
		w = l1
		x = l2
		h = t
		d = t
		goto b
	}
	if uint32(L) < uint32(N) {
		goto P
	}
	u = N
Q:
	if uint32(K) < uint32(J) {
		goto R
	}
	v = K
S:
	if uint32(v) < uint32(u) {
		goto T
	}
	a2 = v
U:
	if uint32(u) < uint32(v) {
		goto V
	}
	a3 = v
W:
	w = a3
	x = a2
	h = t
	d = aX
	goto b
L:
	a0 = J
	goto M
N:
	a1 = L
	goto O
P:
	u = L
	goto Q
R:
	v = J
	goto S
T:
	a2 = u
	goto U
V:
	a3 = u
	goto W
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if b != c {
		goto X
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bK != d {
		bh = e
		at = d
		goto g
	}
	ao = 1
	bL = m.G0
	i = bL - 16
	m.G0 = i
	ap = ao + d
	if uint32(ao) <= uint32(ap) {
		goto Y
	}
	be = 0
	Fn8633(m, be, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if uint32(A) <= uint32(b) {
		B = a7
		C = a8
		c = A
		goto H
	}
	a9 = 0
	ba = A
	bb = A
	goto J
v:
	a4 = P
	goto w
x:
	a5 = R
	goto y
z:
	y = R
	goto A
B:
	z = P
	goto C
D:
	al = y
	goto E
F:
	am = y
	goto G
K:
	Fn8618(m, 0, bd, b, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	goto e
X:
	D = b - c
	if uint32(c) <= uint32(d) {
		goto Z
	}
	au = 1
	av = d + au
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	bk = e + d<<(uint(au)%32)
	*(*uint8)(unsafe.Add(a, uint32(bk)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(B)
	if av == c {
		goto aa
	}
	H = e
	s = av
	I = c
c:
	if I == s {
		goto i
	}
	bD = D << 1
	if bD == 0 {
		goto i
	}
	bE = 1
	base.MemoryCopy(m, H+s<<(uint(bE)%32), H+I<<(uint(bE)%32), bD)
i:
	bF = s + D
	goto h
g:
	bi = 1
	bj = bh + at<<(uint(bi)%32)
	*(*uint8)(unsafe.Add(a, uint32(bj)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(B)
	bF = at + bi
	goto h
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = bR
	at = bS
	goto g
Y:
	aq = 4
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = bf << 1
	if uint32(ap) < uint32(bg) {
		goto ac
	}
	ar = ap
ad:
	if uint32(ar) < uint32(aq) {
		goto ae
	}
	as = ar
af:
	Fn12063(m, i+aq, bf, bM, as, ao, 2)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bN != 1 {
		goto ag
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bO, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ar = bg
	goto ad
ae:
	as = aq
	goto af
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	m.G0 = i + 16
	goto ab
a:
	if W != 0 {
		H = E
		s = F
		I = G
		goto c
	}
	Fn12726(m, f)
	a = m.M
	H = E
	s = F
	I = G
	goto c
ah:
	Fn8571(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = f + aE
	if bv != f {
		goto ai
	}
	E = V
	F = X
	G = q
	goto a
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bT != b {
		k = e
		p = d
		goto j
	}
	aw = 1
	bU = m.G0
	j = bU - 16
	m.G0 = j
	ax = aw + b
	if uint32(aw) <= uint32(ax) {
		goto aj
	}
	bm = 0
	Fn8633(m, bm, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bl = 0
	aD = bl
	V = e
	W = 1
	X = c
	f = au
	aE = bl
	q = c
	goto d
j:
	bp = 1
	T = c + bp
	bq = D << (uint(bp) % 32)
	if bq == 0 {
		goto ak
	}
	br = 1
	base.MemoryCopy(m, k+T<<(uint(br)%32), k+c<<(uint(br)%32), bq)
ak:
	if uint32(c) < uint32(p) {
		goto al
	}
	aB = 1
	aC = p + aB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	bs = k + p<<(uint(aB)%32)
	*(*uint8)(unsafe.Add(a, uint32(bs)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(B)
	if p == c {
		goto am
	}
	H = k
	s = aC
	I = T
	goto c
an:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = b1
	p = b0
	goto j
aj:
	ay = 4
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = bn << 1
	if uint32(ax) < uint32(bo) {
		goto ao
	}
	az = ax
ap:
	if uint32(az) < uint32(ay) {
		goto aq
	}
	aA = az
ar:
	Fn12063(m, j+ay, bn, bV, aA, aw, 2)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bW != 1 {
		goto as
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bX, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	az = bo
	goto ap
aq:
	aA = ay
	goto ar
as:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	m.G0 = j + 16
	goto an
al:
	bu = 2
	U = Fn12723(m, bu)
	a = m.M
	if U == 0 {
		goto ah
	}
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(B)
	aD = 1
	V = k
	W = 0
	X = p
	f = U
	aE = bu
	q = T
	goto d
am:
	bt = 0
	aD = bt
	V = k
	W = aB
	X = aC
	f = 1
	aE = bt
	q = T
	goto d
ai:
	Y = int32(uint32(bv-f) >> 1)
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = q + D
	if uint32(Y) <= uint32(b2-bw) {
		g = V
		r = X
		goto k
	}
	b3 = m.G0
	l = b3 - 16
	m.G0 = l
	aF = Y + bw
	if uint32(Y) <= uint32(aF) {
		goto at
	}
	bx = 0
	Fn8633(m, bx, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = Y + q
	bA = D << 1
	if bA == 0 {
		goto au
	}
	bB = 1
	base.MemoryCopy(m, g+n<<(uint(bB)%32), g+q<<(uint(bB)%32), bA)
au:
	if base.B2i32(uint32(n) <= uint32(r))|W == 0 {
		goto av
	}
	E = g
	F = r
	G = n
	goto a
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = ca
	r = b9
	goto k
at:
	aG = 4
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = by << 1
	if uint32(aF) < uint32(bz) {
		goto ax
	}
	aH = aF
ay:
	if uint32(aH) < uint32(aG) {
		goto az
	}
	aI = aH
aA:
	Fn12063(m, l+aG, by, b4, aI, 1, 2)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b5 != 1 {
		goto aB
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, b6, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aH = bz
	goto ay
az:
	aI = aG
	goto aA
aB:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b8
	m.G0 = l + 16
	goto aw
av:
	bC = 1
	Z = r + bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g+r<<(uint(bC)%32)))) = uint16(cb)
	if base.B2i32(Z == n)|aD != 0 {
		E = g
		F = Z
		G = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + 2
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	*(*uint16)(unsafe.Add(a, uint32(g+Z<<1))) = uint16(cc)
	E = g
	F = n
	G = n
	goto a
}
func Fn12124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var by, b, bz, bA, w, bB, ao, bC, bD, x, bE, ap, aq, y, z, A int32
	var B, ar, as, at, au, av, c, aw, C, ax, ay, bF, D, E, F, G int32
	var H, az, aA, aB, aC, aD, d, aE, I, aF, aG, bG, J, K, L, N int32
	var O, aH, aI, aJ, aK, aL, e, aM, P, aN, aO, bH, Q, R, S, T int32
	var U, aP, aQ, aR, aS, aT, f, aU, V, aV, aW, bI, W, X, Y, Z int32
	var aa, aX, aY, aZ, a0, a1, g, a2, ab, a3, a4, bJ, ac, ad, ae, af int32
	var ag, a5, a6, a7, a8, a9, h, ba, i, j, bK, ah, ai, aj, ak, al int32
	var bb, bc, bd, be, bf, am, bg, k, bh, l, bi, n, bj, o, bk, p int32
	var q, r, bl, bm, bn, s, t, bo, bp, an, bq, br, bs, bt, u, v int32
	var bu, bv, bL, bM, bw, bx, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	by = m.G0
	b = by - 80
	m.G0 = b
	switch l2 + -3 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 5:
		goto m
	}
b:
	aq = 15
	if uint32(l2) < uint32(aq) {
		goto n
	}
	y = aq
o:
	z = 0
	if y == z {
		c = z
		goto c
	}
	A = 19938543
	B = l1
	ar = y
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if as != at {
		goto q
	}
	au = 1
	av = ar + -1
	if av != 0 {
		A = A + au
		B = B + au
		ar = av
		goto p
	}
	c = z
c:
	if c != 0 {
		goto r
	}
	aw = 15 - l2
s:
	if 0 < aw {
		goto t
	}
	C = 18
u:
	ax = C | 9
	ay = ax << 4
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[185])))
	D = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[186])))
	if uint32(D) < uint32(l2) {
		goto v
	}
	E = l2
w:
	F = 0
	if E == F {
		d = F
		goto d
	}
	G = bF
	H = l1
	az = E
x:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aA != aB {
		goto y
	}
	aC = 1
	aD = az + -1
	if aD != 0 {
		G = G + aC
		H = H + aC
		az = aD
		goto x
	}
	d = F
d:
	if d != 0 {
		goto z
	}
	aE = D - l2
A:
	if 0 < aE {
		goto B
	}
	I = ax
C:
	aF = I + 5
	aG = aF << 4
	bG = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[185])))
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[186])))
	if uint32(J) < uint32(l2) {
		goto D
	}
	K = l2
E:
	L = 0
	if K == L {
		e = L
		goto e
	}
	N = bG
	O = l1
	aH = K
F:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aI != aJ {
		goto G
	}
	aK = 1
	aL = aH + -1
	if aL != 0 {
		N = N + aK
		O = O + aK
		aH = aL
		goto F
	}
	e = L
e:
	if e != 0 {
		goto H
	}
	aM = J - l2
I:
	if 0 < aM {
		goto J
	}
	P = aF
K:
	aN = P + 2
	aO = aN << 4
	bH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[185])))
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[186])))
	if uint32(Q) < uint32(l2) {
		goto L
	}
	R = l2
M:
	S = 0
	if R == S {
		f = S
		goto f
	}
	T = bH
	U = l1
	aP = R
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aQ != aR {
		goto O
	}
	aS = 1
	aT = aP + -1
	if aT != 0 {
		T = T + aS
		U = U + aS
		aP = aT
		goto N
	}
	f = S
f:
	if f != 0 {
		goto P
	}
	aU = Q - l2
Q:
	if 0 < aU {
		goto R
	}
	V = aN
S:
	aV = V + 1
	aW = aV << 4
	bI = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[185])))
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[186])))
	if uint32(W) < uint32(l2) {
		goto T
	}
	X = l2
U:
	Y = 0
	if X == Y {
		g = Y
		goto g
	}
	Z = bI
	aa = l1
	aX = X
V:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aY != aZ {
		goto W
	}
	a0 = 1
	a1 = aX + -1
	if a1 != 0 {
		Z = Z + a0
		aa = aa + a0
		aX = a1
		goto V
	}
	g = Y
g:
	if g != 0 {
		goto X
	}
	a2 = W - l2
Y:
	if 0 < a2 {
		goto Z
	}
	ab = aV
aa:
	a3 = ab + 1
	a4 = a3 << 4
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[185])))
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[186])))
	if uint32(ac) < uint32(l2) {
		goto ab
	}
	ad = l2
ac:
	ae = 0
	if ad == ae {
		h = ae
		goto h
	}
	af = bJ
	ag = l1
	a5 = ad
ad:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a6 != a7 {
		goto ae
	}
	a8 = 1
	a9 = a5 + -1
	if a9 != 0 {
		af = af + a8
		ag = ag + a8
		a5 = a9
		goto ad
	}
	h = ae
h:
	if h != 0 {
		goto af
	}
	ba = ac - l2
ag:
	if 0 < ba {
		goto ah
	}
	i = a3
ai:
	j = i << 4
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	if uint32(ah) < uint32(l2) {
		goto aj
	}
	ai = l2
ak:
	aj = 0
	if ai == aj {
		am = aj
		goto i
	}
	ak = bK
	al = l1
	bb = ai
al:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bc != bd {
		goto am
	}
	be = 1
	bf = bb + -1
	if bf != 0 {
		ak = ak + be
		al = al + be
		bb = bf
		goto al
	}
	am = aj
i:
	if am != 0 {
		goto j
	}
	if ah != l2 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	bh = k << 3
	l = Fn12723(m, bh)
	a = m.M
	if l == 0 {
		goto an
	}
	switch i + -13 {
	case 0, 14:
		bq = 0
		goto ao
	default:
	}
	bi = 0
	n = bi
	bj = bi
ap:
	o = l + n
	bk = 4
	p = bg + n
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(p+bk)))
	if uint32(r) < uint32(q) {
		goto aq
	}
	bl = r
ar:
	*(*int32)(unsafe.Add(a, uint32(o+bk))) = bl
	if uint32(q) < uint32(r) {
		goto as
	}
	bm = r
at:
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	bn = 12
	s = *(*int32)(unsafe.Add(a, uint32(p+8)))
	t = *(*int32)(unsafe.Add(a, uint32(p+bn)))
	if uint32(t) < uint32(s) {
		goto au
	}
	bo = t
av:
	*(*int32)(unsafe.Add(a, uint32(o+bn))) = bo
	if uint32(s) < uint32(t) {
		goto aw
	}
	bp = t
ax:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bp
	an = bj + 2
	if k&-2 != an {
		n = n + 16
		bj = an
		goto ap
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(i))%64)&31705813294 != 0 {
		goto ay
	}
	bq = an
ao:
	br = bq << 3
	bs = l + br
	bt = bg + br
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	v = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if uint32(v) < uint32(u) {
		goto az
	}
	bu = v
aA:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bu
	if uint32(u) < uint32(v) {
		goto aB
	}
	bv = v
aC:
	*(*int32)(unsafe.Add(a, uint32(bs))) = bv
ay:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	Fn11583(m, b+64)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
a:
	m.G0 = b + 80
	return
aD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bw)
	goto a
aE:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn12124(m, b, 19936939, 10)
	a = m.M
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if bx == -1 {
		goto aD
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bN
	bV = *(*int64)(unsafe.Add(a, uint32(b)+5))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = bV
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	Fn12082(m, b+16)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto a
m:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bS == 7234309766870430529 {
		goto aG
	}
	goto b
k:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if (bC^28225|(bD^121))&65535 != 0 {
		goto b
	}
	x = Fn12723(m, 8)
	a = m.M
	if x == 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 4785070309113856
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bE)
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn11583(m, b+48)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto a
l:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if bz^1229148993|(bA^73) != 0 {
		goto b
	}
	w = Fn12723(m, 8)
	a = m.M
	if w == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 545460846592
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bB)
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn11583(m, b+32)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto a
n:
	y = l2
	goto o
q:
	c = as - at
	goto c
r:
	aw = c
	goto s
t:
	C = 0
	goto u
v:
	E = D
	goto w
y:
	d = aA - aB
	goto d
z:
	aE = d
	goto A
B:
	I = C
	goto C
D:
	K = J
	goto E
G:
	e = aI - aJ
	goto e
H:
	aM = e
	goto I
J:
	P = I
	goto K
L:
	R = Q
	goto M
O:
	f = aQ - aR
	goto f
P:
	aU = f
	goto Q
R:
	V = P
	goto S
T:
	X = W
	goto U
W:
	g = aY - aZ
	goto g
X:
	a2 = g
	goto Y
Z:
	ab = V
	goto aa
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bM)
	goto a
ab:
	ad = ac
	goto ac
ae:
	h = a6 - a7
	goto h
af:
	ba = h
	goto ag
ah:
	i = ab
	goto ai
aj:
	ai = ah
	goto ak
am:
	am = bc - bd
	goto i
an:
	Fn8571(m, 4, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bl = q
	goto ar
as:
	bm = q
	goto at
au:
	bo = s
	goto av
aw:
	bp = s
	goto ax
az:
	bu = u
	goto aA
aB:
	bv = u
	goto aC
}
